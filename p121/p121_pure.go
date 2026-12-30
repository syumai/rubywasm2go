package p121

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p111"
	"math"
	"unsafe"
)

func Fn57(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bI, bJ, bK, bL, bM, s, bN, bO, bP, bQ, bR, aD, c, d, f int32
	var e, bS, bT, bU, bV, bW, bX, bY, g, bZ, O, b0, aE, aF, b1, b2 int32
	var P, b3, aG, b4, b5, Q, b6, b7, aH, b8, b9, aI, aJ, ca, cb, aK int32
	var aL, cc, aM, aN, ab, cd, aO, ce, cf, cg, ch, ci, aP, cj, ck, n int32
	var aQ, cl, cm, cn, co, cp, cq, cr, aR, cs, ct, ac, cu, cv, ad, cw int32
	var aS, aT, cx, cy, aU, aV, cz, cA, cB, cC, cD, cE, cF, aW, cG, cH int32
	var cI, aX, aY, cJ, t, cK, u, cL, cM, cN, cO, cP, v, cQ, cR, cS int32
	var cT, cU, ae, af, w, aZ, a0, cV, cW, cX, cY, cZ, c0, c1, ag, c2 int32
	var c3, ah, a1, c4, ai, a2, R, c5, c6, S, c7, a3, a4, c8, c9, aj int32
	var da, db, dc, dd, ak, de, df, a5, dg, a6, dh, a7, a8, a9, di, dj int32
	var dk, dl, dm, dn, x, do, dp, dq, ba, dr, y, ds, bb, o, T, dt int32
	var bc, du, dv, p, dw, bd, dx, dy, be, z, q, A, B, dz, bf, bg int32
	var dA, dB, dC, dD, dE, al, dF, dG, dH, C, am, bh, dI, dJ, dK, dL int32
	var dM, dN, dO, an, dP, dQ, U, bi, dR, bj, bk, dS, dT, dU, dV, ao int32
	var dW, bl, dX, dY, bm, bn, dZ, d0, d1, d2, d3, d4, ap, d5, d6, d7 int32
	var d8, d9, aq, V, W, X, ea, eb, Y, ec, ed, ee, D, E, r, F int32
	var ef, bo, eg, eh, ei, ej, ek, ar, el, em, en, G, as, bp, eo, ep int32
	var eq, er, es, et, eu, at, ev, ew, Z, bq, ex, br, bs, ey, ez, eA int32
	var eB, au, eC, bt, eD, eE, bu, bv, eF, eG, eH, eI, eJ, eK, av, eL int32
	var eM, eN, eO, eP, H, I, J, K, eQ, bw, eR, eS, eT, eU, eV, aw int32
	var eW, eX, eY, L, ax, bx, eZ, e0, e1, e2, e3, e4, e5, ay, e6, e7 int32
	var aa, by, e8, bz, bA, e9, fa, fb, fc, az, fd, bB, fe, ff, bC, bD int32
	var fg, fh, fi, fj, fk, fl, aA, fm, fn, fo, fp, fq, bE, bF, bG, bH int32
	var fr, fs, aB, ft, fu, fv, h, i, j, k, l, fw, fx, fy, fz, fA int32
	var fB, N, fC, fD, fE int32
	aC = 0
	bI = m.G1
	if bI == 2 {
		goto l
	}
	aD = l0
	c = l1
	d = l2
	f = l3
	e = aC
m:
	bS = m.G1
	if bS == 2 {
		goto n
	}
	g = aC
o:
	bZ = m.G1
	if bZ != 0 {
		goto p
	}
	O = base.B2i32(c == 0)
q:
	b0 = m.G1
	if b0 == 0 {
		goto r
	}
	P = O
s:
	b3 = m.G1
	aG = 0
	if base.B2i32(b3 == aG)|base.B2i32(g == aG) != 0 {
		goto t
	}
	Q = P
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	ab = Q
w:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	t = ab
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	y = e
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	o = c
	T = d
C:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	p = T
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	z = t
	q = o
	A = p
	B = y
b:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	aq = z
	V = q
	W = A
	X = B
e:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	Y = aq
K:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	ee = m.G1
	if ee == 0 {
		goto N
	}
	D = Y
	E = V
	r = W
	F = X
c:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 6) != 0 {
		goto O
	}
P:
	eP = m.G1
	if eP == 0 {
		goto Q
	}
	H = D
	I = E
	J = r
	K = F
d:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 7) != 0 {
		goto R
	}
S:
	fq = m.G1
	if fq == 0 {
		goto T
	}
	bE = H
	bF = I
	bG = J
	bH = K
U:
	fr = m.G1
	if fr == 0 {
		goto V
	}
	aB = bE
W:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 8) != 0 {
		goto X
	}
Y:
	fv = m.G1
	if fv == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = bN
	c = bR
	d = bO
	f = bP
	e = bQ
	goto m
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = l
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = k
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 20
	m.StepsLeft = b
	return 0
n:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	g = bY
	goto o
p:
	O = aD
	goto q
r:
	if O != 0 {
		z = O
		q = c
		A = d
		B = e
		goto b
	}
	aE = c & 3
	if aE != 0 {
		z = aE
		q = c
		A = d
		B = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = base.B2i32(aF&31 != 2)
	if aF&31 != 2 {
		z = b1
		q = c
		A = d
		B = e
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	P = b2
	goto s
t:
	m.StepsLeft = b - 1
	b4 = Fn7524(m, c, P)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = P
		i = c
		j = d
		k = e
		l = 0
		goto a
	}
	Q = b4
	goto u
v:
	b7 = base.B2i32(Q != 6)
	if Q != 6 {
		aq = b7
		V = c
		W = d
		X = e
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = base.B2i32(c == aH)
	if c == aH {
		aq = b8
		V = c
		W = d
		X = e
		goto e
	}
	b9 = base.B2i32(d == 0)
	if d == 0 {
		D = b9
		E = c
		r = d
		F = e
		goto c
	}
	aI = d & 3
	if aI != 0 {
		D = aI
		E = c
		r = d
		F = e
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = base.B2i32(aJ&31 != 5)
	if aJ&31 != 5 {
		D = ca
		E = c
		r = d
		F = e
		goto c
	}
	cb = base.B2i32(f == 0)
	if f == 0 {
		H = cb
		I = c
		J = d
		K = e
		goto d
	}
	aK = f & 3
	if aK != 0 {
		H = aK
		I = c
		J = d
		K = e
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = base.B2i32(aL&31 != 5)
	if aL&31 != 5 {
		H = cc
		I = c
		J = d
		K = e
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = base.B2i32(65537 <= aM)
	if 65537 <= aM {
		bE = aN
		bF = c
		bG = d
		bH = e
		goto U
	}
	ab = aN
	goto w
x:
	aO = 0
	ce = m.G1
	if ce == 2 {
		goto aa
	}
	n = d
	aQ = aO
ab:
	cl = m.G1
	if cl == 2 {
		goto ac
	}
	aR = aO
ad:
	cs = m.G1
	if cs == 0 {
		goto ae
	}
	ac = aQ
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	ad = ac
ah:
	cw = m.G1
	aS = 0
	if base.B2i32(cw == aS)|base.B2i32(aR == aS) != 0 {
		goto ai
	}
	aU = n
aj:
	aV = aU
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = 1
	cJ = m.G1
	if cJ == aY {
		h = ab
		i = c
		j = d
		k = e
		l = aY
		goto a
	}
	t = aX
	goto y
aa:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	n = cj
	aQ = ck
	goto ab
am:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = n
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ad
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	aX = 0
	goto f
ac:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aR = cr
	goto ad
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = base.B2i32(ct&18432 == 2048)
	goto af
ag:
	if ac != 0 {
		aV = n
		goto ak
	}
	m.StepsLeft = b - 1
	cv = Fn7494(m, n)
	a = m.M
	b = m.StepsLeft
	ad = cv
	goto ah
ai:
	aT = 1
	m.StepsLeft = b - 1
	cx = Fn9395(m, ad, n, aT)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == aT {
		goto am
	}
	aU = cx
	goto aj
al:
	aX = aV
	goto f
z:
	u = 0
	cL = m.G1
	if cL == 2 {
		goto an
	}
	ae = c
	af = u
	w = 17014560
	aZ = u
	a0 = u
ao:
	cV = m.G1
	if cV == 2 {
		goto ap
	}
	ag = u
aq:
	c2 = m.G1
	if c2 == 0 {
		goto ar
	}
	ai = aZ
	a2 = u
	R = a0
as:
	c5 = m.G1
	if c5 == 0 {
		goto at
	}
	S = ae
au:
	c7 = m.G1
	a3 = 0
	if base.B2i32(c7 == a3)|base.B2i32(ag == a3) != 0 {
		goto av
	}
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
	aj = S
ay:
	da = m.G1
	if da == 0 {
		goto az
	}
	ak = R
aA:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ag == 1) != 0 {
		goto aB
	}
	a6 = w
aC:
	dh = m.G1
	if dh == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = m.G1
	if dr == 1 {
		h = t
		i = c
		j = d
		k = e
		l = 2
		goto a
	}
	y = ba
	goto A
an:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ae = cQ
	af = cR
	w = cS
	aZ = cU
	a0 = cT
	goto ao
h:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a9
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ai
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	ba = 0
	goto g
ap:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	ag = c1
	goto aq
ar:
	c3 = m.G0
	ah = c3 - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	a1 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+60))))
	ai = ah
	a2 = base.B2i32(c4&2 == 0)
	R = a1
	goto as
at:
	if a2 != 0 {
		aj = ae
		goto ay
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = c6
	goto au
av:
	a4 = 0
	m.StepsLeft = b - 1
	Fn4959(m, S, 16910768, a4)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		a7 = S
		a8 = R
		a9 = a4
		goto h
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	db = *(*int32)(unsafe.Add(a, uint32(R+28)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+12)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+328)))
	ak = dd
	goto aA
aB:
	m.StepsLeft = b - 1
	df = Fn5530(m, ak, aj, 0, af, w, 24)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dg = m.G1
	if dg == a5 {
		a7 = aj
		a8 = ak
		a9 = a5
		goto h
	}
	a6 = df
	goto aC
aD:
	m.G0 = ai + 16
	ba = a6
	goto g
B:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = bb
	T = bb + 17
	goto C
D:
	bc = 1
	m.StepsLeft = b - 1
	du = Fn5534(m, bc, T)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bc {
		h = t
		i = o
		j = T
		k = y
		l = 3
		goto a
	}
	p = du
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	bd = f + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dx&32 != 0 {
		goto aE
	}
	be = bd
aF:
	if o != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	m.StepsLeft = b
	return y
aE:
	dy = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = dy
	goto aF
aG:
	base.MemoryCopy(m, p+16, be, o)
	goto aH
G:
	bf = 2
	bg = 0
	dA = m.G1
	if dA == bf {
		goto aI
	}
	C = q
	am = bf
	bh = bg
aJ:
	dI = m.G1
	if dI == 2 {
		goto aK
	}
	an = bg
aL:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto aM
	}
	U = base.B2i32(C != 10)
aN:
	if U != 0 {
		goto aO
	}
	bi = 1
aP:
	if bi != 0 {
		goto aQ
	}
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
	ao = U
aT:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(an == 1) != 0 {
		goto aU
	}
aV:
	dY = m.G1
	if dY == 0 {
		goto aW
	}
aX:
	d8 = m.G1
	if d8 == 1 {
		h = z
		i = q
		j = A
		k = B
		l = 4
		goto a
	}
	goto H
aI:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	C = dF
	am = dG
	bh = dH
	goto aJ
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bn
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bm
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	goto aX
aK:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	an = dO
	goto aL
aM:
	U = bh
	goto aN
aO:
	bi = dP
	goto aP
aQ:
	dR = m.G1
	bj = 0
	if base.B2i32(dR == bj)|base.B2i32(an == bj) != 0 {
		goto aY
	}
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
	goto aR
aY:
	bk = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, bk)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bm = U
		bn = bk
		goto i
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	dV = Fn5003(m, C)
	a = m.M
	b = m.StepsLeft
	ao = dV
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5002(m, C, ao, am)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dX = m.G1
	if dX == bl {
		bm = ao
		bn = bl
		goto i
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = eb
	goto K
L:
	m.StepsLeft = b - 1
	Fn4959(m, Y, 16803982, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = Y
		i = V
		j = W
		k = X
		l = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bo = 0
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	G = r
	as = 5
	bp = bo
a2:
	eo = m.G1
	if eo == 2 {
		goto a3
	}
	at = bo
a4:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto a5
	}
	Z = base.B2i32(G != 10)
a6:
	if Z != 0 {
		goto a7
	}
	bq = 1
a8:
	if bq != 0 {
		goto a9
	}
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
	au = Z
bc:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(at == 1) != 0 {
		goto bd
	}
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
bg:
	eO = m.G1
	if eO == 1 {
		h = D
		i = E
		j = r
		k = F
		l = 6
		goto a
	}
	goto P
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ar)))
	em = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	G = el
	as = em
	bp = en
	goto a2
j:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bv
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(av))) = G
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bu
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	goto bg
a3:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	at = eu
	goto a4
a5:
	Z = bp
	goto a6
a7:
	bq = ev
	goto a8
a9:
	ex = m.G1
	br = 0
	if base.B2i32(ex == br)|base.B2i32(at == br) != 0 {
		goto bh
	}
bi:
	ez = m.G1
	if ez == 0 {
		goto bj
	}
	goto ba
bh:
	bs = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, bs)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bu = Z
		bv = bs
		goto j
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	eB = Fn5003(m, G)
	a = m.M
	b = m.StepsLeft
	au = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5002(m, G, au, as)
	a = m.M
	b = m.StepsLeft
	bt = 1
	eD = m.G1
	if eD == bt {
		bu = au
		bv = bt
		goto j
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bw = 0
	eR = m.G1
	if eR == 2 {
		goto bk
	}
	L = f
	ax = 5
	bx = bw
bl:
	eZ = m.G1
	if eZ == 2 {
		goto bm
	}
	ay = bw
bn:
	e6 = m.G1
	e7 = m.G1
	if e7 != 0 {
		goto bo
	}
	aa = base.B2i32(L != 10)
bp:
	if aa != 0 {
		goto bq
	}
	by = 1
br:
	if by != 0 {
		goto bs
	}
bt:
	fb = m.G1
	if fb == 0 {
		goto bu
	}
	az = aa
bv:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ay == 1) != 0 {
		goto bw
	}
bx:
	ff = m.G1
	if ff == 0 {
		goto by
	}
bz:
	fp = m.G1
	if fp == 1 {
		h = H
		i = I
		j = J
		k = K
		l = 7
		goto a
	}
	goto S
bk:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 12
	eV = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	eX = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	L = eW
	ax = eX
	bx = eY
	goto bl
k:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bD
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = L
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bC
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 12
	goto bz
bm:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	ay = e5
	goto bn
bo:
	aa = bx
	goto bp
bq:
	by = e6
	goto br
bs:
	e8 = m.G1
	bz = 0
	if base.B2i32(e8 == bz)|base.B2i32(ay == bz) != 0 {
		goto bA
	}
bB:
	fa = m.G1
	if fa == 0 {
		goto bC
	}
	goto bt
bA:
	bA = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, bA)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		bC = aa
		bD = bA
		goto k
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	m.StepsLeft = b - 1
	fc = Fn5003(m, L)
	a = m.M
	b = m.StepsLeft
	az = fc
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5002(m, L, az, ax)
	a = m.M
	b = m.StepsLeft
	bB = 1
	fe = m.G1
	if fe == bB {
		bC = az
		bD = bB
		goto k
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	fs = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = fs
	goto W
X:
	m.StepsLeft = b - 1
	Fn4959(m, aB, 16884084, 0)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		h = aB
		i = bF
		j = bG
		k = bH
		l = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, by, bz, bA, bB, bC, c, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var d, i, S, aI, aJ, F, G, T, j, bM, bN, bO, bP, bQ, bR, bS int32
	var k, bT, bU, aK, U, f, bV, V, bW, bX, aL, W, aM, bY, bZ, X int32
	var aN, H, Y, b0, aO, Z, b1, b2, b3, b4, b5, aP, b6, b7, l, aQ int32
	var b8, b9, ca, cb, cc, cd, ce, aa, cf, aR, I, aS, cg, J, ch, aT int32
	var ci, cj, ab, ck, q, aU, cl, cm, ac, cn, co, aV, cp, aW, cq, aX int32
	var aY, aZ, cr, cs, ct, cu, cv, cw, a0, cx, cy, cz, ad, cA, ae, cB int32
	var a1, a2, a3, af, ag, ah, a4, cC, ai, aj, ak, cD, cE, a5, a6, g int32
	var al, am, n, cF, cG, an, r, cH, ao, ap, cI, a7, a8, a9, K, aq int32
	var ar, as, at, au, cJ, ba, cK, cL, cM, cN, cO, av, cP, cQ, cR, L int32
	var aw, ax, cS, cT, cU, cV, cW, cX, cY, ay, cZ, bb, c0, c1, az, c2 int32
	var bc, c3, c4, bd, be, c5, c6, c7, c8, c9, da, aA, db, dc, dd, bf int32
	var de, df, aB, N, s, t, o, p, dg, O, P, dh, bg, di, dj, dk int32
	var dl, dm, aC, dn, do, dp, Q, aD, bh, dq, dr, ds, dt, du, dv, dw int32
	var bi, dx, dy, aE, dz, bj, bk, dA, dB, bl, dC, dD, dE, dF, dG, dH int32
	var dI, aF, dJ, dK, dL, bm, dM, aG, dN, bn, bo, bp, dO, bq, br, bs int32
	var bt, dP, bu, u, v, w, dQ, bv, bw, R, x, dR, dS, dT, aH, dU int32
	var dV, dW, bx, dX, y, z, A, B, C, D, E, dY, dZ, d0, d1, d2 int32
	var d3, e, d4, d5, d6 int32
	h = 0
	by = m.G1
	if by == 2 {
		goto h
	}
	d = l0
	i = l1
	S = l2
	aI = h
	aJ = h
	F = h
	G = h
	T = h
	j = h
i:
	bM = m.G1
	if bM == 2 {
		goto j
	}
	k = h
k:
	bT = m.G1
	if bT == 0 {
		goto l
	}
	U = aI
	f = aJ
m:
	bV = m.G1
	if bV == 0 {
		goto n
	}
	H = U
	Y = T
o:
	b0 = m.G1
	aO = 0
	if base.B2i32(b0 == aO)|base.B2i32(k == aO) != 0 {
		goto p
	}
	ae = Y
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	a2 = H
	a3 = j
s:
	af = a2
	ag = ae
	ah = a3
t:
	a4 = 0
	cC = m.G1
	if cC == a4 {
		g = af
		al = ag
		am = ah
		n = a4
		goto u
	}
	ai = af
	aj = ag
	ak = ah
c:
	cD = m.G1
	if cD != 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = cE
	a6 = 1
w:
	g = ai
	al = aj
	am = a5
	n = a6
u:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	a7 = n
	a8 = F
	a9 = G
y:
	K = a7
	aq = g
	ar = a8
	as = a9
	at = al
	au = am
z:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
B:
	df = m.G1
	if df == 0 {
		goto C
	}
	aB = K
	N = aq
	s = ar
	t = as
	o = at
	p = au
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	O = s
	P = t
F:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	aG = p
H:
	dN = m.G1
	if dN == 0 {
		u = O
		v = P
		w = aG
		goto d
	}
	bn = O
	bo = P
	bp = aG
I:
	dO = m.G1
	if dO != 0 {
		goto J
	}
	bq = 6
K:
	br = bn
	bs = bq
	bt = bp
L:
	dP = m.G1
	if dP != 0 {
		goto M
	}
	bu = 4598323
N:
	u = bu
	v = bs
	w = bt
d:
	dQ = m.G1
	if dQ == 0 {
		goto O
	}
	R = aB
	x = N
P:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 3) != 0 {
		goto Q
	}
	aH = R
R:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
	bx = x
T:
	dX = m.G1
	if dX == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 36
	bC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bD
	i = bL
	S = bE
	aI = bF
	aJ = bG
	F = bH
	G = bI
	T = bJ
	j = bK
	goto i
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = E
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 36
	m.StepsLeft = b
	return 0
j:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	k = bS
	goto k
l:
	bU = m.G0
	aK = bU - 16
	m.G0 = aK
	U = base.B2i32(d <= 0)
	f = aK
	goto m
n:
	if U == 0 {
		goto V
	}
	X = 0
	if d < X {
		K = d
		aq = X
		ar = F
		as = G
		at = T
		au = j
		goto z
	}
	aN = 2
	af = X
	ag = aN
	ah = aN
	goto t
W:
	H = bW
	Y = V
	goto o
V:
	V = 2
	bW = *(*int32)(unsafe.Add(a, uint32(d<<(uint(V)%32)+i-4)))
	bX = m.G0
	aL = 16
	W = bX - aL
	m.G0 = W
	m.StepsLeft = b - 1
	aM = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aM
	bY = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	bZ = Fn10683(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + aL
	if bZ != 0 {
		goto W
	}
	ai = d
	aj = V
	ak = j
	goto c
p:
	Z = 0
	b1 = m.G1
	if b1 == 2 {
		goto X
	}
	l = H
	aQ = Z
Y:
	b8 = m.G1
	if b8 == 2 {
		goto Z
	}
	aa = Z
aa:
	cf = m.G1
	if cf == 0 {
		goto ab
	}
	I = aQ
	aS = Z
ac:
	cg = m.G1
	if cg == 0 {
		goto ad
	}
	J = I
ae:
	ch = m.G1
	aT = 0
	if base.B2i32(ch == aT)|base.B2i32(aa == aT) != 0 {
		goto af
	}
	ab = l
ag:
	ck = m.G1
	if ck == 0 {
		goto ah
	}
	q = ab
	aU = J
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	ac = aU
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(aa == 1) != 0 {
		goto al
	}
	aW = q
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cA = m.G1
	if cA == 1 {
		y = d
		z = H
		A = F
		B = G
		C = Y
		D = j
		E = 0
		goto a
	}
	ae = ad
	goto q
X:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	l = b6
	aQ = b7
	goto Y
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aZ
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aX
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	ad = 0
	goto b
Z:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aa = ce
	goto aa
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	I = aR
	aS = aR & 32768
	goto ac
ad:
	if aS != 0 {
		q = l
		aU = I
		goto ai
	}
	J = int32(uint32(I)>>16) & 15
	goto ae
af:
	m.StepsLeft = b - 1
	ci = Fn5876(m, l, J)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aX = l
		aY = J
		aZ = 0
		goto e
	}
	ab = ci
	goto ag
ah:
	ad = ab
	goto b
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ac = cm
	goto ak
al:
	m.StepsLeft = b - 1
	co = Fn5876(m, q, ac)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cp = m.G1
	if cp == aV {
		aX = q
		aY = ac
		aZ = aV
		goto e
	}
	aW = co
	goto am
an:
	ad = aW
	goto b
r:
	a1 = d - 1
	if a1 != 0 {
		ai = a1
		aj = ae
		ak = j
		goto c
	}
	a2 = 0
	a3 = 2
	goto s
v:
	a5 = ak
	a6 = d
	goto w
x:
	if uint32(g) <= uint32(n) {
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i+n<<2)))
	an = cG
	r = n + 1
ap:
	if uint32(g) <= uint32(r) {
		goto aq
	}
	cH = *(*int32)(unsafe.Add(a, uint32(r<<2+i)))
	ao = cH
	ap = r + 1
ar:
	cI = base.B2i32(ap == g)
	if ap == g {
		aB = cI
		N = g
		s = ao
		t = an
		o = al
		p = am
		goto D
	}
	a7 = g
	a8 = ao
	a9 = an
	goto y
ao:
	an = 2
	r = n
	goto ap
aq:
	ao = 2
	ap = r
	goto ar
A:
	ba = 0
	cK = m.G1
	if cK == 2 {
		goto as
	}
	L = K
	aw = ba
	ax = 3
at:
	cS = m.G1
	if cS == 2 {
		goto au
	}
	ay = ba
av:
	cZ = m.G1
	bb = 0
	if base.B2i32(cZ == bb)|base.B2i32(ay == bb) != 0 {
		goto aw
	}
	az = L
ax:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ay == 1) != 0 {
		goto ay
	}
az:
	c4 = m.G1
	if c4 == 0 {
		goto aA
	}
aB:
	bf = 1
	de = m.G1
	if de == bf {
		y = K
		z = aq
		A = ar
		B = as
		C = at
		D = au
		E = bf
		goto a
	}
	goto B
as:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	L = cP
	aw = cQ
	ax = cR
	goto at
f:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = be
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bd
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	goto aB
au:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	ay = cY
	goto av
aw:
	m.StepsLeft = b - 1
	c0 = Fn10703(m, L, aw, ax)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bd = L
		be = 0
		goto f
	}
	az = c0
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5130(m, az)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c3 = m.G1
	if c3 == bc {
		bd = az
		be = bc
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	switch N {
	case 0:
	case 1:
		bn = s
		bo = t
		bp = p
		goto I
	case 2:
		br = s
		bs = t
		bt = p
		goto L
	default:
		u = s
		v = t
		w = p
		goto d
	}
	O = 4598323
	P = 6
	goto F
G:
	bg = 0
	di = m.G1
	if di == 2 {
		goto aC
	}
	Q = 16950586
	aD = 11
	bh = bg
aD:
	dq = m.G1
	if dq == 2 {
		goto aE
	}
	bi = bg
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	aE = bh
aH:
	dz = m.G1
	bj = 0
	if base.B2i32(dz == bj)|base.B2i32(bi == bj) != 0 {
		goto aI
	}
	bl = Q
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
		y = aB
		z = N
		A = O
		B = P
		C = o
		D = p
		E = 2
		goto a
	}
	aG = bm
	goto H
aC:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	do = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = dn
	aD = do
	bh = dp
	goto aD
aL:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bk
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	bm = 0
	goto g
aE:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bi = dw
	goto aF
aG:
	dy = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = dy
	goto aH
aI:
	bk = 0
	m.StepsLeft = b - 1
	dA = Fn9419(m, aE, Q, aD, bk)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aL
	}
	bl = dA
	goto aJ
aK:
	bm = bl
	goto g
J:
	bq = bo
	goto K
M:
	bu = br
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	bv = 2
	if o != bv {
		goto aM
	}
	bw = bv
aN:
	R = f + 4
	x = bw
	goto P
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	bw = 3
	goto aN
Q:
	m.StepsLeft = b - 1
	dS = Fn317(m, x, R, f)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		y = R
		z = x
		A = u
		B = v
		C = o
		D = w
		E = 3
		goto a
	}
	aH = dS
	goto R
S:
	m.StepsLeft = b - 1
	dV = Fn440(m, S, aH, u)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		y = aH
		z = x
		A = u
		B = v
		C = o
		D = w
		E = 4
		goto a
	}
	bx = dV
	goto T
U:
	m.G0 = f + 16
	m.StepsLeft = b
	return bx
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bE, bF, bG, bH, bI, c, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var d, e, T, aM, aN, G, H, U, j, bS, bT, bU, bV, bW, bX, bY int32
	var k, bZ, b0, aO, V, g, b1, W, b2, b3, aP, X, aQ, b4, b5, Y int32
	var aR, I, Z, b6, aS, aa, b7, b8, b9, ca, cb, aT, cc, cd, l, aU int32
	var ce, cf, cg, ch, ci, cj, ck, ab, cl, aV, J, aW, cm, K, cn, aX int32
	var co, cp, ac, cq, r, aY, cr, cs, ad, ct, cu, aZ, cv, a0, cw, a1 int32
	var a2, a3, cx, cy, cz, cA, cB, cC, a4, cD, cE, cF, ae, cG, af, cH int32
	var a5, a6, a7, ag, ah, ai, a8, cI, aj, ak, al, cJ, cK, a9, ba, h int32
	var am, an, n, cL, cM, ao, s, bb, cN, ap, aq, ar, cO, bc, bd, be int32
	var bf, L, as, at, au, av, aw, ax, cP, bg, cQ, cR, cS, cT, cU, ay int32
	var cV, cW, cX, N, az, aA, cY, cZ, c0, c1, c2, c3, c4, aB, c5, bh int32
	var c6, c7, aC, c8, bi, c9, da, bj, bk, db, dc, dd, de, df, dg, aD int32
	var dh, di, dj, bl, dk, dl, aE, aF, o, t, u, p, q, dm, O, P int32
	var dn, bm, do, dp, dq, dr, ds, aG, dt, du, dv, Q, aH, bn, dw, dx int32
	var dy, dz, dA, dB, dC, bo, dD, dE, aI, dF, bp, bq, dG, dH, br, dI int32
	var dJ, dK, dL, dM, dN, dO, aJ, dP, dQ, dR, bs, dS, aK, dT, bt, bu int32
	var bv, dU, bw, bx, by, bz, dV, bA, v, w, x, dW, bB, bC, R, S int32
	var dX, dY, dZ, aL, d0, d1, d2, bD, d3, y, z, A, B, C, D, E int32
	var F, d4, d5, d6, d7, d8, d9, f, ea, eb, ec int32
	i = 0
	bE = m.G1
	if bE == 2 {
		goto h
	}
	d = l0
	e = l1
	T = l2
	aM = i
	aN = i
	G = i
	H = i
	U = i
	j = i
i:
	bS = m.G1
	if bS == 2 {
		goto j
	}
	k = i
k:
	bZ = m.G1
	if bZ == 0 {
		goto l
	}
	V = aM
	g = aN
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	I = V
	Z = U
o:
	b6 = m.G1
	aS = 0
	if base.B2i32(b6 == aS)|base.B2i32(k == aS) != 0 {
		goto p
	}
	af = Z
q:
	cH = m.G1
	if cH == 0 {
		goto r
	}
	a6 = I
	a7 = j
s:
	ag = a6
	ah = af
	ai = a7
t:
	a8 = 0
	cI = m.G1
	if cI == a8 {
		h = ag
		am = ah
		an = ai
		n = a8
		goto u
	}
	aj = ag
	ak = ah
	al = ai
c:
	cJ = m.G1
	if cJ != 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = cK
	ba = 1
w:
	h = aj
	am = ak
	an = a9
	n = ba
u:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	bc = n
	bd = e
	be = G
	bf = H
y:
	L = bc
	as = bd
	at = h
	au = be
	av = bf
	aw = am
	ax = an
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	aE = L
	aF = as
	o = at
	t = au
	u = av
	p = aw
	q = ax
D:
	dm = m.G1
	if dm == 0 {
		goto E
	}
	O = t
	P = u
F:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	aK = q
H:
	dT = m.G1
	if dT == 0 {
		v = O
		w = P
		x = aK
		goto d
	}
	bt = O
	bu = P
	bv = aK
I:
	dU = m.G1
	if dU != 0 {
		goto J
	}
	bw = 6
K:
	bx = bt
	by = bw
	bz = bv
L:
	dV = m.G1
	if dV != 0 {
		goto M
	}
	bA = 4598323
N:
	v = bA
	w = by
	x = bz
d:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	R = aE
	S = aF
P:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(k == 3) != 0 {
		goto Q
	}
	aL = R
R:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
	bD = o
T:
	d3 = m.G1
	if d3 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 36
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
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bJ
	e = bR
	T = bK
	aM = bL
	aN = bM
	G = bN
	H = bO
	U = bP
	j = bQ
	goto i
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = F
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 36
	m.StepsLeft = b
	return 0
j:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	k = bY
	goto k
l:
	b0 = m.G0
	aO = b0 - 16
	m.G0 = aO
	V = base.B2i32(d <= 0)
	g = aO
	goto m
n:
	if V == 0 {
		goto V
	}
	Y = 0
	if d < Y {
		L = d
		as = e
		at = Y
		au = G
		av = H
		aw = U
		ax = j
		goto z
	}
	aR = 2
	ag = Y
	ah = aR
	ai = aR
	goto t
W:
	I = b2
	Z = W
	goto o
V:
	W = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(d<<(uint(W)%32)+e-4)))
	b3 = m.G0
	aP = 16
	X = b3 - aP
	m.G0 = X
	m.StepsLeft = b - 1
	aQ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aQ
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	b5 = Fn10683(m, b4)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aP
	if b5 != 0 {
		goto W
	}
	aj = d
	ak = W
	al = j
	goto c
p:
	aa = 0
	b7 = m.G1
	if b7 == 2 {
		goto X
	}
	l = I
	aU = aa
Y:
	ce = m.G1
	if ce == 2 {
		goto Z
	}
	ab = aa
aa:
	cl = m.G1
	if cl == 0 {
		goto ab
	}
	J = aU
	aW = aa
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	K = J
ae:
	cn = m.G1
	aX = 0
	if base.B2i32(cn == aX)|base.B2i32(ab == aX) != 0 {
		goto af
	}
	ac = l
ag:
	cq = m.G1
	if cq == 0 {
		goto ah
	}
	r = ac
	aY = K
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	ad = aY
ak:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ab == 1) != 0 {
		goto al
	}
	a0 = r
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cG = m.G1
	if cG == 1 {
		y = d
		z = e
		A = I
		B = G
		C = H
		D = Z
		E = j
		F = 0
		goto a
	}
	af = ae
	goto q
X:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aT)))
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	l = cc
	aU = cd
	goto Y
e:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a3
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	ae = 0
	goto b
Z:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ab = ck
	goto aa
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	J = aV
	aW = aV & 32768
	goto ac
ad:
	if aW != 0 {
		r = l
		aY = J
		goto ai
	}
	K = int32(uint32(J)>>16) & 15
	goto ae
af:
	m.StepsLeft = b - 1
	co = Fn5876(m, l, K)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		a1 = l
		a2 = K
		a3 = 0
		goto e
	}
	ac = co
	goto ag
ah:
	ae = ac
	goto b
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(r+28)))
	ad = cs
	goto ak
al:
	m.StepsLeft = b - 1
	cu = Fn5876(m, r, ad)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cv = m.G1
	if cv == aZ {
		a1 = r
		a2 = ad
		a3 = aZ
		goto e
	}
	a0 = cu
	goto am
an:
	ae = a0
	goto b
r:
	a5 = d - 1
	if a5 != 0 {
		aj = a5
		ak = af
		al = j
		goto c
	}
	a6 = 0
	a7 = 2
	goto s
v:
	a9 = al
	ba = d
	goto w
x:
	if uint32(h) <= uint32(n) {
		goto ao
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e+n<<2)))
	ao = cM
	s = n + 1
ap:
	if uint32(h) <= uint32(s) {
		goto aq
	}
	bb = s<<2 + e
	cN = *(*int32)(unsafe.Add(a, uint32(bb)))
	ap = bb
	aq = cN
	ar = s + 1
ar:
	cO = base.B2i32(ar == h)
	if ar == h {
		aE = cO
		aF = ap
		o = h
		t = aq
		u = ao
		p = am
		q = an
		goto D
	}
	bc = h
	bd = ap
	be = aq
	bf = ao
	goto y
ao:
	ao = 2
	s = n
	goto ap
aq:
	ap = e
	aq = 2
	ar = s
	goto ar
A:
	bg = 0
	cQ = m.G1
	if cQ == 2 {
		goto as
	}
	N = L
	az = bg
	aA = 3
at:
	cY = m.G1
	if cY == 2 {
		goto au
	}
	aB = bg
av:
	c5 = m.G1
	bh = 0
	if base.B2i32(c5 == bh)|base.B2i32(aB == bh) != 0 {
		goto aw
	}
	aC = N
ax:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(aB == 1) != 0 {
		goto ay
	}
az:
	da = m.G1
	if da == 0 {
		goto aA
	}
aB:
	bl = 1
	dk = m.G1
	if dk == bl {
		y = L
		z = as
		A = at
		B = au
		C = av
		D = aw
		E = ax
		F = bl
		goto a
	}
	goto B
as:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ay)))
	cW = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	N = cV
	az = cW
	aA = cX
	goto at
f:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bk
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bj
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	goto aB
au:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aB = c4
	goto av
aw:
	m.StepsLeft = b - 1
	c6 = Fn10703(m, N, az, aA)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bj = N
		bk = 0
		goto f
	}
	aC = c6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5130(m, aC)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c9 = m.G1
	if c9 == bi {
		bj = aC
		bk = bi
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	switch o {
	case 0:
	case 1:
		bt = t
		bu = u
		bv = q
		goto I
	case 2:
		bx = t
		by = u
		bz = q
		goto L
	default:
		v = t
		w = u
		x = q
		goto d
	}
	O = 4598323
	P = 6
	goto F
G:
	bm = 0
	do = m.G1
	if do == 2 {
		goto aC
	}
	Q = 16951840
	aH = 26
	bn = bm
aD:
	dw = m.G1
	if dw == 2 {
		goto aE
	}
	bo = bm
aF:
	dD = m.G1
	if dD == 0 {
		goto aG
	}
	aI = bn
aH:
	dF = m.G1
	bp = 0
	if base.B2i32(dF == bp)|base.B2i32(bo == bp) != 0 {
		goto aI
	}
	br = Q
aJ:
	dI = m.G1
	if dI == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dS = m.G1
	if dS == 1 {
		y = aE
		z = aF
		A = o
		B = O
		C = P
		D = p
		E = q
		F = 2
		goto a
	}
	aK = bs
	goto H
aC:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(aG)))
	du = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	Q = dt
	aH = du
	bn = dv
	goto aD
aL:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bq
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Q
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aI
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bs = 0
	goto g
aE:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bo = dC
	goto aF
aG:
	dE = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = dE
	goto aH
aI:
	bq = 0
	m.StepsLeft = b - 1
	dG = Fn9419(m, aI, Q, aH, bq)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aL
	}
	br = dG
	goto aJ
aK:
	bs = br
	goto g
J:
	bw = bu
	goto K
M:
	bA = bx
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	bB = 2
	if p == bB {
		goto aM
	}
	bC = 3
aN:
	R = bC
	S = g + 4
	goto P
aM:
	bC = bB
	goto aN
Q:
	m.StepsLeft = b - 1
	dY = Fn317(m, R, S, g)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		y = R
		z = S
		A = o
		B = v
		C = w
		D = p
		E = x
		F = 3
		goto a
	}
	aL = dY
	goto R
S:
	m.StepsLeft = b - 1
	d1 = Fn470(m, T, aL, v)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		y = aL
		z = S
		A = o
		B = v
		C = w
		D = p
		E = x
		F = 4
		goto a
	}
	bD = d1
	goto T
U:
	m.G0 = g + 16
	m.StepsLeft = b
	return bD
}
func Fn467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ar, as, at, au, av, o, aw, ax, ay, az, aA, c, x, T, U int32
	var V, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, W, X, I, j, d int32
	var aK, y, aL, Y, aM, Z, aa, ab, ac, J, p, aN, K, q, aO, ad int32
	var aP, ae, aQ, aR, L, aS, z, aT, A, aU, N, aV, aW, k, aX, B int32
	var aY, af, aZ, a0, l, a1, a2, r, a3, ag, a4, ah, a5, a6, O, a7 int32
	var C, a8, a9, ai, ba, bb, P, bc, n, Q, s, bd, be, t, bf, aj int32
	var bg, bh, bi, R, bj, S, bk, ak, bl, bm, al, D, E, bn, f, g int32
	var h, i, bo, bp, bq, br, bs, bt, u, bu, bv, bw int32
	var v, F, G, am, H, an, ao, ap float64
	var aq int64
	w = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	x = l1
	T = w
	U = w
	V = w
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = w
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	I = T
	j = U
	d = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	y = I
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	K = y
	q = j
o:
	aO = m.G1
	if q != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	z = q
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	A = K
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	k = A
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	B = z
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	l = B
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	r = c
C:
	a3 = m.G1
	if r != 0 {
		goto D
	}
	ag = 1
E:
	if ag != 0 {
		goto F
	}
	C = r
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
I:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	P = l
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	n = C
	Q = k
	s = P
d:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	t = Q
N:
	bf = m.G1
	if t != 0 {
		goto O
	}
	aj = 1
P:
	if aj != 0 {
		goto Q
	}
	S = t
R:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	al = n
T:
	D = al
	E = s
c:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aw
	x = aA
	T = ax
	U = ay
	V = az
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = i
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 48
	m.G0 = W
	X = 1
	I = c & X
	j = X
	d = W
	goto k
l:
	if I != 0 {
		D = c
		E = j
		goto c
	}
	y = base.B2i32(c == 0)
	goto m
n:
	if y != 0 {
		p = y
		goto b
	}
	Y = c & 2
	if Y != 0 {
		p = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aM&31 - 4
	switch Z {
	case 0:
		goto V
	default:
		p = Z
	case 6:
		D = c
		E = j
		goto c
	case 11:
		goto W
	}
b:
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	K = p
	q = aN
	goto o
V:
	v = *(*float64)(unsafe.Add(a, uint32(c+12)))
	aq = base.I64_reinterpret_f64(v)
	ac = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if uint32(ac) <= 1074 {
		goto X
	}
	ao = v
Y:
	ap = ao
Z:
	J = base.F64_eq(v, ap)
	if J != 0 {
		n = c
		Q = J
		s = j
		goto d
	}
	p = J
	goto b
W:
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = base.B2i32(aa != 3)
	if aa != 3 {
		p = ab
		goto b
	}
	n = c
	Q = ab
	s = j
	goto d
X:
	if uint32(ac) <= 1021 {
		goto aa
	}
	F = base.F64_abs(v)
	G = base.F64_sub(base.F64_add(base.F64_add(F, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), F)
	if base.F64_gt(G, float64(0.5)) != 0 {
		goto ab
	}
	am = base.F64_add(F, G)
	if base.F64_le(G, float64(-0.5)) == 0 {
		H = am
		goto e
	}
	H = base.F64_add(am, float64(1))
e:
	if aq < 0 {
		goto ac
	}
	an = H
ad:
	ao = an
	goto Y
aa:
	ap = base.F64_mul(v, float64(0))
	goto Z
ab:
	H = base.F64_add(base.F64_add(F, G), float64(-1))
	goto e
ac:
	an = base.F64_neg(H)
	goto ad
p:
	ad = aO
	goto q
r:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(e == ae) != 0 {
		goto ae
	}
	L = q
af:
	aS = m.G1
	if aS == 0 {
		goto ag
	}
ah:
	z = L
	goto s
ae:
	m.StepsLeft = b - 1
	aQ = Fn9860(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		f = c
		g = K
		h = q
		i = 0
		goto a
	}
	L = aQ
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[4])) = L
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	A = d + 32
	goto u
v:
	N = 1
	m.StepsLeft = b - 1
	aV = Fn10737(m, c, z, N, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == N {
		f = c
		g = A
		h = z
		i = N
		goto a
	}
	k = aV
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	B = d + 16
	goto y
z:
	af = 1
	m.StepsLeft = b - 1
	aZ = Fn10737(m, c, 37, af, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == af {
		f = c
		g = k
		h = B
		i = 2
		goto a
	}
	l = aZ
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	r = a2
	goto C
D:
	ag = a3
	goto E
F:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	O = r
aj:
	a7 = m.G1
	if a7 == 0 {
		goto ak
	}
al:
	C = O
	goto G
ai:
	ah = 3
	m.StepsLeft = b - 1
	a5 = Fn9860(m, 16835386, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = r
		g = k
		h = l
		i = ah
		goto a
	}
	O = a5
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[5])) = O
	goto al
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 172801
	goto I
J:
	ai = 1
	m.StepsLeft = b - 1
	ba = Fn10737(m, l, C, ai, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ai {
		f = C
		g = k
		h = l
		i = 4
		goto a
	}
	P = ba
	goto K
L:
	D = k
	E = P
	goto c
M:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	t = be
	goto N
O:
	aj = bf
	goto P
Q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	R = t
an:
	bj = m.G1
	if bj == 0 {
		goto ao
	}
ap:
	S = R
	goto R
am:
	m.StepsLeft = b - 1
	bh = Fn9860(m, 16856516, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		f = n
		g = t
		h = s
		i = 5
		goto a
	}
	R = bh
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	goto ap
S:
	ak = 0
	m.StepsLeft = b - 1
	bl = Fn10737(m, n, S, ak, ak)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = n
		g = S
		h = s
		i = 6
		goto a
	}
	al = bl
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	m.G0 = d + 48
	m.StepsLeft = b
	return D
}
func Fn468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ar, as, at, au, av, o, aw, ax, ay, az, aA, c, x, T, U int32
	var V, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, W, X, I, j, d int32
	var aK, y, aL, Y, aM, Z, aa, ab, ac, J, p, aN, K, q, aO, ad int32
	var aP, ae, aQ, aR, L, aS, z, aT, A, aU, N, aV, aW, k, aX, B int32
	var aY, af, aZ, a0, l, a1, a2, r, a3, ag, a4, ah, a5, a6, O, a7 int32
	var C, a8, a9, ai, ba, bb, P, bc, n, Q, s, bd, be, t, bf, aj int32
	var bg, bh, bi, R, bj, S, bk, ak, bl, bm, al, D, E, bn, f, g int32
	var h, i, bo, bp, bq, br, bs, bt, u, bu, bv, bw int32
	var v, F, G, am, H, an, ao, ap float64
	var aq int64
	w = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	x = l1
	T = w
	U = w
	V = w
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = w
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	I = T
	j = U
	d = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	y = I
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	K = y
	q = j
o:
	aO = m.G1
	if q != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	z = q
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	A = K
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	k = A
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	B = z
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	l = B
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	r = c
C:
	a3 = m.G1
	if r != 0 {
		goto D
	}
	ag = 1
E:
	if ag != 0 {
		goto F
	}
	C = r
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
I:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	P = l
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	n = C
	Q = k
	s = P
d:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	t = Q
N:
	bf = m.G1
	if t != 0 {
		goto O
	}
	aj = 1
P:
	if aj != 0 {
		goto Q
	}
	S = t
R:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	al = n
T:
	D = al
	E = s
c:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aw
	x = aA
	T = ax
	U = ay
	V = az
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = i
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 48
	m.G0 = W
	X = 1
	I = c & X
	j = X
	d = W
	goto k
l:
	if I != 0 {
		D = c
		E = j
		goto c
	}
	y = base.B2i32(c == 0)
	goto m
n:
	if y != 0 {
		p = y
		goto b
	}
	Y = c & 2
	if Y != 0 {
		p = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aM&31 - 4
	switch Z {
	case 0:
		goto V
	default:
		p = Z
	case 6:
		D = c
		E = j
		goto c
	case 11:
		goto W
	}
b:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	K = p
	q = aN
	goto o
V:
	v = *(*float64)(unsafe.Add(a, uint32(c+12)))
	aq = base.I64_reinterpret_f64(v)
	ac = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if uint32(ac) <= 1074 {
		goto X
	}
	ao = v
Y:
	ap = ao
Z:
	J = base.F64_eq(v, ap)
	if J != 0 {
		n = c
		Q = J
		s = j
		goto d
	}
	p = J
	goto b
W:
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = base.B2i32(aa != 3)
	if aa != 3 {
		p = ab
		goto b
	}
	n = c
	Q = ab
	s = j
	goto d
X:
	if uint32(ac) <= 1021 {
		goto aa
	}
	F = base.F64_abs(v)
	G = base.F64_sub(base.F64_add(base.F64_add(F, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), F)
	if base.F64_gt(G, float64(0.5)) != 0 {
		goto ab
	}
	am = base.F64_add(F, G)
	if base.F64_le(G, float64(-0.5)) == 0 {
		H = am
		goto e
	}
	H = base.F64_add(am, float64(1))
e:
	if aq < 0 {
		goto ac
	}
	an = H
ad:
	ao = an
	goto Y
aa:
	ap = base.F64_mul(v, float64(0))
	goto Z
ab:
	H = base.F64_add(base.F64_add(F, G), float64(-1))
	goto e
ac:
	an = base.F64_neg(H)
	goto ad
p:
	ad = aO
	goto q
r:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(e == ae) != 0 {
		goto ae
	}
	L = q
af:
	aS = m.G1
	if aS == 0 {
		goto ag
	}
ah:
	z = L
	goto s
ae:
	m.StepsLeft = b - 1
	aQ = Fn9860(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		f = c
		g = K
		h = q
		i = 0
		goto a
	}
	L = aQ
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[7])) = L
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	A = d + 32
	goto u
v:
	N = 1
	m.StepsLeft = b - 1
	aV = Fn10737(m, c, z, N, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == N {
		f = c
		g = A
		h = z
		i = N
		goto a
	}
	k = aV
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	B = d + 16
	goto y
z:
	af = 1
	m.StepsLeft = b - 1
	aZ = Fn10737(m, c, 37, af, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == af {
		f = c
		g = k
		h = B
		i = 2
		goto a
	}
	l = aZ
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	r = a2
	goto C
D:
	ag = a3
	goto E
F:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	O = r
aj:
	a7 = m.G1
	if a7 == 0 {
		goto ak
	}
al:
	C = O
	goto G
ai:
	ah = 3
	m.StepsLeft = b - 1
	a5 = Fn9860(m, 16835386, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = r
		g = k
		h = l
		i = ah
		goto a
	}
	O = a5
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[8])) = O
	goto al
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2881
	goto I
J:
	ai = 1
	m.StepsLeft = b - 1
	ba = Fn10737(m, l, C, ai, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ai {
		f = C
		g = k
		h = l
		i = 4
		goto a
	}
	P = ba
	goto K
L:
	D = k
	E = P
	goto c
M:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	t = be
	goto N
O:
	aj = bf
	goto P
Q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	R = t
an:
	bj = m.G1
	if bj == 0 {
		goto ao
	}
ap:
	S = R
	goto R
am:
	m.StepsLeft = b - 1
	bh = Fn9860(m, 16856516, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		f = n
		g = t
		h = s
		i = 5
		goto a
	}
	R = bh
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	goto ap
S:
	ak = 0
	m.StepsLeft = b - 1
	bl = Fn10737(m, n, S, ak, ak)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = n
		g = S
		h = s
		i = 6
		goto a
	}
	al = bl
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	m.G0 = d + 48
	m.StepsLeft = b
	return D
}
func Fn469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ar, as, at, au, av, o, aw, ax, ay, az, aA, c, x, T, U int32
	var V, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, W, X, I, j, d int32
	var aK, y, aL, Y, aM, Z, aa, ab, ac, J, p, aN, K, q, aO, ad int32
	var aP, ae, aQ, aR, L, aS, z, aT, A, aU, N, aV, aW, k, aX, B int32
	var aY, af, aZ, a0, l, a1, a2, r, a3, ag, a4, ah, a5, a6, O, a7 int32
	var C, a8, a9, ai, ba, bb, P, bc, n, Q, s, bd, be, t, bf, aj int32
	var bg, bh, bi, R, bj, S, bk, ak, bl, bm, al, D, E, bn, f, g int32
	var h, i, bo, bp, bq, br, bs, bt, u, bu, bv, bw int32
	var v, F, G, am, H, an, ao, ap float64
	var aq int64
	w = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	x = l1
	T = w
	U = w
	V = w
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = w
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	I = T
	j = U
	d = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	y = I
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	K = y
	q = j
o:
	aO = m.G1
	if q != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	z = q
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	A = K
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	k = A
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	B = z
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	l = B
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	r = c
C:
	a3 = m.G1
	if r != 0 {
		goto D
	}
	ag = 1
E:
	if ag != 0 {
		goto F
	}
	C = r
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
I:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	P = l
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	n = C
	Q = k
	s = P
d:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	t = Q
N:
	bf = m.G1
	if t != 0 {
		goto O
	}
	aj = 1
P:
	if aj != 0 {
		goto Q
	}
	S = t
R:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	al = n
T:
	D = al
	E = s
c:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aw
	x = aA
	T = ax
	U = ay
	V = az
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = i
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 48
	m.G0 = W
	X = 1
	I = c & X
	j = X
	d = W
	goto k
l:
	if I != 0 {
		D = c
		E = j
		goto c
	}
	y = base.B2i32(c == 0)
	goto m
n:
	if y != 0 {
		p = y
		goto b
	}
	Y = c & 2
	if Y != 0 {
		p = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aM&31 - 4
	switch Z {
	case 0:
		goto V
	default:
		p = Z
	case 6:
		D = c
		E = j
		goto c
	case 11:
		goto W
	}
b:
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	K = p
	q = aN
	goto o
V:
	v = *(*float64)(unsafe.Add(a, uint32(c+12)))
	aq = base.I64_reinterpret_f64(v)
	ac = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if uint32(ac) <= 1074 {
		goto X
	}
	ao = v
Y:
	ap = ao
Z:
	J = base.F64_eq(v, ap)
	if J != 0 {
		n = c
		Q = J
		s = j
		goto d
	}
	p = J
	goto b
W:
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = base.B2i32(aa != 3)
	if aa != 3 {
		p = ab
		goto b
	}
	n = c
	Q = ab
	s = j
	goto d
X:
	if uint32(ac) <= 1021 {
		goto aa
	}
	F = base.F64_abs(v)
	G = base.F64_sub(base.F64_add(base.F64_add(F, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), F)
	if base.F64_gt(G, float64(0.5)) != 0 {
		goto ab
	}
	am = base.F64_add(F, G)
	if base.F64_le(G, float64(-0.5)) == 0 {
		H = am
		goto e
	}
	H = base.F64_add(am, float64(1))
e:
	if aq < 0 {
		goto ac
	}
	an = H
ad:
	ao = an
	goto Y
aa:
	ap = base.F64_mul(v, float64(0))
	goto Z
ab:
	H = base.F64_add(base.F64_add(F, G), float64(-1))
	goto e
ac:
	an = base.F64_neg(H)
	goto ad
p:
	ad = aO
	goto q
r:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(e == ae) != 0 {
		goto ae
	}
	L = q
af:
	aS = m.G1
	if aS == 0 {
		goto ag
	}
ah:
	z = L
	goto s
ae:
	m.StepsLeft = b - 1
	aQ = Fn9860(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		f = c
		g = K
		h = q
		i = 0
		goto a
	}
	L = aQ
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[9])) = L
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	A = d + 32
	goto u
v:
	N = 1
	m.StepsLeft = b - 1
	aV = Fn10737(m, c, z, N, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == N {
		f = c
		g = A
		h = z
		i = N
		goto a
	}
	k = aV
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	B = d + 16
	goto y
z:
	af = 1
	m.StepsLeft = b - 1
	aZ = Fn10737(m, c, 37, af, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == af {
		f = c
		g = k
		h = B
		i = 2
		goto a
	}
	l = aZ
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	r = a2
	goto C
D:
	ag = a3
	goto E
F:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	O = r
aj:
	a7 = m.G1
	if a7 == 0 {
		goto ak
	}
al:
	C = O
	goto G
ai:
	ah = 3
	m.StepsLeft = b - 1
	a5 = Fn9860(m, 16835386, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = r
		g = k
		h = l
		i = ah
		goto a
	}
	O = a5
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[10])) = O
	goto al
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 49
	goto I
J:
	ai = 1
	m.StepsLeft = b - 1
	ba = Fn10737(m, l, C, ai, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ai {
		f = C
		g = k
		h = l
		i = 4
		goto a
	}
	P = ba
	goto K
L:
	D = k
	E = P
	goto c
M:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	t = be
	goto N
O:
	aj = bf
	goto P
Q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	R = t
an:
	bj = m.G1
	if bj == 0 {
		goto ao
	}
ap:
	S = R
	goto R
am:
	m.StepsLeft = b - 1
	bh = Fn9860(m, 16856516, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		f = n
		g = t
		h = s
		i = 5
		goto a
	}
	R = bh
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	goto ap
S:
	ak = 0
	m.StepsLeft = b - 1
	bl = Fn10737(m, n, S, ak, ak)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = n
		g = S
		h = s
		i = 6
		goto a
	}
	al = bl
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	m.G0 = d + 48
	m.StepsLeft = b
	return D
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cu, dP, dQ, dR, dS, dT, O, dU, dV, dW, dX, dY, bv, bw, aB, bx int32
	var cv, dZ, d0, d1, d2, d3, d4, d5, d, d6, d7, y, d8, cw, by, cx int32
	var d9, ea, eb, aC, P, z, o, ec, cy, cz, ed, ee, ef, eg, eh, bz int32
	var ei, ej, ek, aD, aE, cA, el, em, en, eo, ep, eq, er, cB, es, et int32
	var cC, Q, eu, cD, ev, ew, bA, ex, ey, ez, eA, cE, eB, eC, cF, bB int32
	var eD, eE, eF, eG, eH, eI, bC, eJ, eK, eL, cG, eM, c, eN, aF, eO int32
	var eP, cH, bD, cI, eQ, eR, eS, aG, R, eT, bE, eU, eV, eW, eX, eY int32
	var S, eZ, e0, e1, e2, e3, e, T, p, cJ, A, e4, e5, e6, e7, e8 int32
	var e9, fa, U, fb, V, fc, fd, bF, bG, fe, cK, ff, fg, B, fh, cL int32
	var fi, q, W, fj, fk, fl, cM, fm, fn, cN, fo, bH, fp, fq, aH, fr int32
	var fs, ft, cO, cP, fu, X, aI, aJ, fv, fw, fx, aK, aL, aM, aN, fy int32
	var fz, fA, fB, fC, fD, Y, fE, fF, fG, aO, cQ, fH, bI, fI, cR, aP int32
	var fJ, cS, bJ, bK, fK, fL, fM, fN, fO, fP, fQ, fR, aQ, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, cT, cU, f0, f1, cV, f2, f3, f4, f5, f6, f7 int32
	var cW, f8, f9, ga, gb, gc, cX, gd, cY, bL, bM, Z, ge, gf, cZ, bN int32
	var c0, gg, gh, gi, aR, aa, gj, c1, gk, gl, gm, gn, gp, bO, gq, gr int32
	var gs, aS, aT, c2, gt, gu, gv, gw, gx, gy, gz, c3, gA, gB, c4, ab int32
	var gC, c5, gD, gE, bP, gF, gG, gH, gI, c6, gJ, gK, c7, bQ, gL, gM int32
	var gN, gO, gP, gQ, bR, gR, gS, gT, c8, gU, C, gV, aU, gW, gX, c9 int32
	var bS, da, gY, gZ, g0, aV, ac, g1, bT, g2, g3, g4, g5, g6, ad, g7 int32
	var g8, g9, ha, hb, f, ae, r, db, D, hc, hd, he, hf, hg, hh, hi int32
	var af, hj, ag, hk, hl, bU, bV, hm, dc, hn, ho, E, hp, dd, hq, s int32
	var ah, hr, hs, ht, de, hu, hv, df, hw, bW, hx, hy, aW, hz, hA, hB int32
	var dg, dh, hC, ai, aX, aY, hD, hE, hF, aZ, a0, a1, a2, hG, hH, hI int32
	var hJ, hK, hL, aj, hM, hN, hO, a3, hP, bX, hQ, bY, bZ, hR, b0, hS int32
	var hT, hU, hV, hW, b1, hX, hY, hZ, a4, di, dj, h0, h1, h2, h3, h4 int32
	var h5, h6, a5, h7, h8, b2, t, a6, h9, dk, ia, ib, F, ic, id, a7 int32
	var ie, ig, a8, a9, ih, dl, ii, ij, ak, G, ik, il, ba, im, in, io int32
	var b3, b4, ip, b5, b6, b7, b8, iq, ir, is, it, iu, iv, b9, iw, ix int32
	var iy, dm, iz, dn, do, dp, al, iA, iB, iC, dq, ca, dr, iD, iE, iF int32
	var bb, bc, iG, cb, iH, iI, iJ, iK, iL, am, iM, iN, iO, iP, iQ, g int32
	var an, u, ds, H, iR, iS, iT, iU, iV, iW, iX, ao, iY, ap, iZ, i0 int32
	var cc, cd, i1, dt, i2, i3, I, i4, du, i5, v, aq, i6, i7, i8, dv int32
	var i9, ja, dw, jb, ce, jc, jd, bd, je, jf, jg, dx, dy, jh, ar, be int32
	var bf, ji, jj, jk, bg, bh, bi, bj, jl, jm, jn, jo, jp, jq, as, jr int32
	var js, jt, bk, ju, dz, jv, jw, dA, cf, dB, jx, jy, jz, bl, bm, jA int32
	var cg, jB, jC, jD, jE, jF, at, jG, jH, jI, jJ, jK, h, au, w, dC int32
	var J, jL, jM, jN, jO, jP, jQ, jR, av, jS, aw, jT, jU, ch, ci, jV int32
	var dD, jW, jX, K, jY, dE, jZ, x, ax, j0, j1, j2, dF, j3, j4, dG int32
	var j5, cj, j6, j7, bn, j8, j9, ka, dH, dI, kb, ay, bo, bp, kc, kd int32
	var ke, bq, br, bs, bt, kf, kg, kh, ki, kj, kk, az, kl, km, kn, bu int32
	var ko, dJ, kp, ck, cl, kq, cm, kr, ks, kt, ku, kv, L, kw, kx, ky int32
	var kz, kA, kB, cn, co, cp, cq, dK, dL, kC, kD, kE, kF, kG, kH, kI int32
	var dM, kJ, kK, cr, dN, cs, ct, kL, dO, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, N, kV, kW, kX, kY, kZ, i, j, k, l, n, k0, k1, k2 int32
	var k3, k4, k5, aA, k6, k7, k8 int32
	_, _, _, _, _ = fk, hs, i7, j1, kM
	cu = 0
	dP = m.G1
	if dP == 2 {
		goto x
	}
	bv = l0
	bw = l1
	aB = l2
	bx = l3
	cv = cu
y:
	dZ = m.G1
	if dZ == 2 {
		goto z
	}
	d = cu
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	aC = bv
	P = bw
	z = bx
	o = cv
C:
	ec = m.G1
	cy = 0
	if base.B2i32(ec == cy)|base.B2i32(d == cy) != 0 {
		goto D
	}
	c = aB
E:
	eN = m.G1
	if eN != 0 {
		goto F
	}
	aF = base.B2i32(c != 2)
G:
	eO = m.G1
	if eO == 0 {
		goto H
	}
	aG = aF
	R = P
I:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	bI = aG
K:
	fI = m.G1
	if fI == 0 {
		bL = bI
		bM = R
		Z = z
		goto o
	}
	cR = bI
	aP = R
L:
	fJ = m.G1
	if fJ == 0 {
		goto M
	}
	bK = cR
N:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	cY = z
P:
	bL = bK
	bM = aP
	Z = cY
o:
	ge = m.G1
	if ge == 0 {
		goto Q
	}
	aR = bL
	aa = bM
R:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	C = Z
T:
	gV = m.G1
	if gV != 0 {
		goto U
	}
	aU = base.B2i32(C != 2)
V:
	gW = m.G1
	if gW == 0 {
		goto W
	}
	aV = aU
	ac = aa
X:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
	bX = aV
Z:
	hQ = m.G1
	if hQ == 0 {
		do = bX
		dp = ac
		al = 3
		goto aa
	}
	bY = bX
	bZ = ac
ab:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
	dn = C
ad:
	do = bY
	dp = bZ
	al = dn
aa:
	iA = m.G1
	if iA == 0 {
		goto ae
	}
	bb = do
	bc = dp
af:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	dz = bb
ah:
	jv = m.G1
	if jv == 0 {
		goto ai
	}
	bl = dz
	bm = bc
aj:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(d == 7) != 0 {
		goto ak
	}
	dJ = bl
al:
	kp = m.G1
	if kp == 0 {
		goto am
	}
	ck = dJ
	cl = bm
an:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(d == 8) != 0 {
		goto ao
	}
ap:
	kZ = m.G1
	if kZ == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
x:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 20
	dT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bv = dU
	bw = dY
	aB = dV
	bx = dW
	cv = dX
	goto y
a:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = n
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = i
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = o
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 20
	m.StepsLeft = b
	return
z:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d = d5
	goto A
B:
	d7 = m.G0
	y = d7 - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bx
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bv
	d8 = m.G0
	cw = 16
	by = d8 - cw
	m.G0 = by
	m.StepsLeft = b - 1
	cx = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cx
	d9 = *(*int32)(unsafe.Add(a, uint32(cx+28)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+8)))
	m.G0 = by + cw
	eb = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = ea
	P = eb
	z = 0
	o = y
	goto C
D:
	cz = 0
	ed = m.G1
	if ed == 2 {
		goto as
	}
	aD = aC
	aE = P
	cA = cz
at:
	el = m.G1
	if el == 2 {
		goto au
	}
	cB = cz
av:
	es = m.G1
	if es == 0 {
		goto aw
	}
	Q = cA
ax:
	eu = m.G1
	cD = 0
	if base.B2i32(eu == cD)|base.B2i32(cB == cD) != 0 {
		goto ay
	}
	bA = aD
az:
	ex = m.G1
	if ex == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eM = m.G1
	if eM == 1 {
		i = aC
		j = P
		k = aB
		l = z
		n = 0
		goto a
	}
	c = cG
	goto E
as:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 12
	eh = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bz)))
	ej = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	aD = ei
	aE = ej
	cA = ek
	goto at
aB:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aD
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = Q
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 12
	cG = 0
	goto p
au:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	cB = er
	goto av
aw:
	et = m.G0
	cC = et - 16
	m.G0 = cC
	Q = cC
	goto ax
ay:
	m.StepsLeft = b - 1
	ev = Fn5004(m, aD, 19480624)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto aB
	}
	bA = ev
	goto az
aA:
	if aE == 3249 {
		goto aC
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bA+24)))
	cE = *(*int32)(unsafe.Add(a, uint32(eA+48)))
	if cE == 0 {
		bB = 2
		goto q
	}
	m.StepsLeft = b - 1
	eB = Fn9902(m, cE, aE, Q+12)
	a = m.M
	b = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if eB != 0 {
		goto aD
	}
	cF = 2
aE:
	bB = cF
q:
	m.G0 = Q + 16
	cG = bB
	goto p
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(bA+24)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+52)))
	bB = ez
	goto q
aD:
	cF = eC
	goto aE
F:
	aF = aC
	goto G
H:
	if aF != 0 {
		cR = aF
		aP = P
		goto L
	}
	eP = m.G0
	cH = 16
	bD = eP - cH
	m.G0 = bD
	m.StepsLeft = b - 1
	cI = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cI
	eQ = *(*int32)(unsafe.Add(a, uint32(cI+28)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+8)))
	m.G0 = bD + cH
	eS = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = eR
	R = eS
	goto I
J:
	bE = 0
	eU = m.G1
	if eU == 2 {
		goto aF
	}
	e = aG
	T = R
	p = 1
	cJ = bE
	A = bE
aG:
	e4 = m.G1
	if e4 == 2 {
		goto aH
	}
	U = bE
aI:
	fb = m.G1
	if fb != 0 {
		goto aJ
	}
	V = base.B2i32(e == 0)
aK:
	fc = m.G1
	if fc == 0 {
		goto aL
	}
	bG = V
aM:
	fe = m.G1
	cK = 0
	if base.B2i32(fe == cK)|base.B2i32(U == cK) != 0 {
		goto aN
	}
	B = bG
aO:
	fh = m.G1
	if fh == 0 {
		goto aP
	}
	q = e
	W = A
aQ:
	fj = m.G1
	if fj|W == 0 {
		goto aR
	}
	fl = m.G1
	if q != 0 {
		goto aS
	}
	cM = 1
aT:
	if cM != 0 {
		goto aU
	}
	aH = q
aV:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(U == 2) != 0 {
		goto aW
	}
	cO = aH
aX:
	cP = cO
aY:
	fu = m.G1
	if fu == 0 {
		goto aZ
	}
	X = cP
	aI = B
	aJ = W
j:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(U == 3) != 0 {
		goto a0
	}
a1:
	fx = m.G1
	if fx == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cQ = 1
	fH = m.G1
	if fH == cQ {
		i = aG
		j = R
		k = c
		l = z
		n = cQ
		goto a
	}
	bI = aO
	goto K
aF:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 20
	eY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(S)))
	e0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e = eZ
	T = e3
	p = e0
	cJ = e1
	A = e2
	goto aG
c:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aN
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aM
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 20
	aO = 0
	goto b
aH:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	U = fa
	goto aI
aJ:
	V = cJ
	goto aK
aL:
	if V != 0 {
		X = e
		aI = V
		aJ = A
		goto j
	}
	if e&3 != 0 {
		X = e
		aI = V
		aJ = A
		goto j
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bF = fd & 8
	if bF != 0 {
		X = e
		aI = bF
		aJ = A
		goto j
	}
	bG = bF
	goto aM
aN:
	m.StepsLeft = b - 1
	ff = Fn5004(m, e, 19480624)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		aK = e
		aL = bG
		aM = A
		aN = 0
		goto c
	}
	B = ff
	goto aO
aP:
	cL = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if T != 3249 {
		fi = *(*int32)(unsafe.Add(a, uint32(cL+48)))
		q = fi
		W = base.B2i32(p != 2)
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cL+52))) = p
	aO = p
	goto b
aR:
	if q == 0 {
		cP = q
		goto aY
	}
	m.StepsLeft = b - 1
	fk = Fn9905(m, q, T)
	a = m.M
	b = m.StepsLeft
	aO = p
	goto b
aS:
	cM = fl
	goto aT
aU:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(U == 1) != 0 {
		goto a3
	}
	bH = q
a4:
	fp = m.G1
	if fp == 0 {
		goto a5
	}
a6:
	aH = bH
	goto aV
a3:
	m.StepsLeft = b - 1
	fn = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fo = m.G1
	if fo == cN {
		aK = q
		aL = B
		aM = W
		aN = cN
		goto c
	}
	bH = fn
	goto a4
a5:
	fq = *(*int32)(unsafe.Add(a, uint32(B+24)))
	*(*int32)(unsafe.Add(a, uint32(fq+48))) = bH
	goto a6
aW:
	m.StepsLeft = b - 1
	fs = Fn9903(m, aH, T, p)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		aK = aH
		aL = B
		aM = W
		aN = 2
		goto c
	}
	cO = fs
	goto aX
aZ:
	aO = p
	goto b
a0:
	m.StepsLeft = b - 1
	Fn5099(m, X, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		aK = X
		aL = aI
		aM = aJ
		aN = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cS = 0
	bJ = base.B2i32(c&1 == cS)
	if bJ != cS {
		bK = bJ
		goto N
	}
	bL = bJ
	bM = aP
	Z = c >> 1
	goto o
O:
	fL = m.G1
	if fL == 2 {
		goto a7
	}
	aQ = c
a8:
	fS = m.G1
	fT = m.G1
	if fT == 2 {
		goto a9
	}
	cT = 0
ba:
	if base.B2i32(fS == 0)|base.B2i32(cT == 0) != 0 {
		goto bb
	}
	cV = aQ
bc:
	f2 = m.G1
	if f2 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gd = m.G1
	if gd == 1 {
		i = bK
		j = aP
		k = c
		l = z
		n = 2
		goto a
	}
	cY = cX
	goto P
a7:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	aQ = fR
	goto a8
be:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cU
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cW = 4
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + cW
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = aQ
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + cW
	cX = 0
	goto r
a9:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cT = fZ
	goto ba
bb:
	cU = 0
	m.StepsLeft = b - 1
	f0 = Fn7348(m, aQ, cU)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto be
	}
	cV = f0
	goto bc
bd:
	cX = cV
	goto r
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	gf = m.G0
	cZ = 16
	bN = gf - cZ
	m.G0 = bN
	m.StepsLeft = b - 1
	c0 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = c0
	gg = *(*int32)(unsafe.Add(a, uint32(c0+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	m.G0 = bN + cZ
	gi = *(*int32)(unsafe.Add(a, _consts[12]))
	aR = gh
	aa = gi
	goto R
S:
	c1 = 0
	gk = m.G1
	if gk == 2 {
		goto bf
	}
	aS = aR
	aT = aa
	c2 = c1
bg:
	gt = m.G1
	if gt == 2 {
		goto bh
	}
	c3 = c1
bi:
	gA = m.G1
	if gA == 0 {
		goto bj
	}
	ab = c2
bk:
	gC = m.G1
	c5 = 0
	if base.B2i32(gC == c5)|base.B2i32(c3 == c5) != 0 {
		goto bl
	}
	bP = aS
bm:
	gF = m.G1
	if gF == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gU = m.G1
	if gU == 1 {
		i = aR
		j = aa
		k = c
		l = Z
		n = 3
		goto a
	}
	C = c8
	goto T
bf:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 12
	gp = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(bO)))
	gr = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	aS = gq
	aT = gr
	c2 = gs
	goto bg
bo:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aS
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = ab
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	c8 = 0
	goto s
bh:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	c3 = gz
	goto bi
bj:
	gB = m.G0
	c4 = gB - 16
	m.G0 = c4
	ab = c4
	goto bk
bl:
	m.StepsLeft = b - 1
	gD = Fn5004(m, aS, 19480624)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bo
	}
	bP = gD
	goto bm
bn:
	if aT == 3249 {
		goto bp
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bP+24)))
	c6 = *(*int32)(unsafe.Add(a, uint32(gI+48)))
	if c6 == 0 {
		bQ = 2
		goto t
	}
	m.StepsLeft = b - 1
	gJ = Fn9902(m, c6, aT, ab+12)
	a = m.M
	b = m.StepsLeft
	gK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if gJ != 0 {
		goto bq
	}
	c7 = 2
br:
	bQ = c7
t:
	m.G0 = ab + 16
	c8 = bQ
	goto s
bp:
	gG = *(*int32)(unsafe.Add(a, uint32(bP+24)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+52)))
	bQ = gH
	goto t
bq:
	c7 = gK
	goto br
U:
	aU = aR
	goto V
W:
	if aU != 0 {
		bY = aU
		bZ = aa
		goto ab
	}
	gX = m.G0
	c9 = 16
	bS = gX - c9
	m.G0 = bS
	m.StepsLeft = b - 1
	da = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = da
	gY = *(*int32)(unsafe.Add(a, uint32(da+28)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+8)))
	m.G0 = bS + c9
	g0 = *(*int32)(unsafe.Add(a, _consts[12]))
	aV = gZ
	ac = g0
	goto X
Y:
	bT = 0
	g2 = m.G1
	if g2 == 2 {
		goto bs
	}
	f = aV
	ae = ac
	r = 7
	db = bT
	D = bT
bt:
	hc = m.G1
	if hc == 2 {
		goto bu
	}
	af = bT
bv:
	hj = m.G1
	if hj != 0 {
		goto bw
	}
	ag = base.B2i32(f == 0)
bx:
	hk = m.G1
	if hk == 0 {
		goto by
	}
	bV = ag
bz:
	hm = m.G1
	dc = 0
	if base.B2i32(hm == dc)|base.B2i32(af == dc) != 0 {
		goto bA
	}
	E = bV
bB:
	hp = m.G1
	if hp == 0 {
		goto bC
	}
	s = f
	ah = D
bD:
	hr = m.G1
	if hr|ah == 0 {
		goto bE
	}
	ht = m.G1
	if s != 0 {
		goto bF
	}
	de = 1
bG:
	if de != 0 {
		goto bH
	}
	aW = s
bI:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(af == 2) != 0 {
		goto bJ
	}
	dg = aW
bK:
	dh = dg
bL:
	hC = m.G1
	if hC == 0 {
		goto bM
	}
	ai = dh
	aX = E
	aY = ah
k:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(af == 3) != 0 {
		goto bN
	}
bO:
	hF = m.G1
	if hF == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hP = m.G1
	if hP == 1 {
		i = aV
		j = ac
		k = c
		l = C
		n = 4
		goto a
	}
	bX = a3
	goto Z
bs:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 20
	g6 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f = g7
	ae = hb
	r = g8
	db = g9
	D = ha
	goto bt
e:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = a2
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = a1
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	a3 = 0
	goto d
bu:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	af = hi
	goto bv
bw:
	ag = db
	goto bx
by:
	if ag != 0 {
		ai = f
		aX = ag
		aY = D
		goto k
	}
	if f&3 != 0 {
		ai = f
		aX = ag
		aY = D
		goto k
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bU = hl & 8
	if bU != 0 {
		ai = f
		aX = bU
		aY = D
		goto k
	}
	bV = bU
	goto bz
bA:
	m.StepsLeft = b - 1
	hn = Fn5004(m, f, 19480624)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		aZ = f
		a0 = bV
		a1 = D
		a2 = 0
		goto e
	}
	E = hn
	goto bB
bC:
	dd = *(*int32)(unsafe.Add(a, uint32(E+24)))
	if ae != 3249 {
		hq = *(*int32)(unsafe.Add(a, uint32(dd+48)))
		s = hq
		ah = base.B2i32(r != 2)
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dd+52))) = r
	a3 = r
	goto d
bE:
	if s == 0 {
		dh = s
		goto bL
	}
	m.StepsLeft = b - 1
	hs = Fn9905(m, s, ae)
	a = m.M
	b = m.StepsLeft
	a3 = r
	goto d
bF:
	de = ht
	goto bG
bH:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(af == 1) != 0 {
		goto bQ
	}
	bW = s
bR:
	hx = m.G1
	if hx == 0 {
		goto bS
	}
bT:
	aW = bW
	goto bI
bQ:
	m.StepsLeft = b - 1
	hv = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	df = 1
	hw = m.G1
	if hw == df {
		aZ = s
		a0 = E
		a1 = ah
		a2 = df
		goto e
	}
	bW = hv
	goto bR
bS:
	hy = *(*int32)(unsafe.Add(a, uint32(E+24)))
	*(*int32)(unsafe.Add(a, uint32(hy+48))) = bW
	goto bT
bJ:
	m.StepsLeft = b - 1
	hA = Fn9903(m, aW, ae, r)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aZ = aW
		a0 = E
		a1 = ah
		a2 = 2
		goto e
	}
	dg = hA
	goto bK
bM:
	a3 = r
	goto d
bN:
	m.StepsLeft = b - 1
	Fn5099(m, ai, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		aZ = ai
		a0 = aX
		a1 = aY
		a2 = 3
		goto e
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b0 = 0
	hS = m.G1
	if hS == 2 {
		goto bU
	}
	a4 = C
	di = b0
	dj = b0
bV:
	h0 = m.G1
	if h0 == 2 {
		goto bW
	}
	a5 = b0
bX:
	h7 = m.G1
	if h7 == 0 {
		goto bY
	}
	t = di
	a6 = dj
bZ:
	h9 = m.G1
	dk = 0
	if base.B2i32(h9 == dk)|base.B2i32(a5 == dk) != 0 {
		goto b0
	}
	F = a4
b1:
	ic = m.G1
	if ic == 0 {
		goto b2
	}
	a7 = a6
b3:
	ie = m.G1
	if ie == 0 {
		goto b4
	}
	a8 = F
	a9 = t
b5:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(a5 == 1) != 0 {
		goto b6
	}
b7:
	ij = m.G1
	if ij == 0 {
		goto b8
	}
	ak = a8
	G = a9
b9:
	ik = m.G1
	if ik == 0 {
		goto ca
	}
	ba = ak
cb:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(a5 == 2) != 0 {
		goto cc
	}
cd:
	io = m.G1
	if io == 0 {
		goto ce
	}
	b3 = ba
	b4 = G
u:
	ip = m.G1
	if ip == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iz = m.G1
	if iz == 1 {
		i = bY
		j = bZ
		k = c
		l = C
		n = 5
		goto a
	}
	dn = dm
	goto ad
bU:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 12
	hW = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(b1)))
	hY = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	a4 = hX
	di = hZ
	dj = hY
	goto bV
l:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = b8
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b5
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b7
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 12
	dm = 0
	goto v
bW:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	a5 = h6
	goto bX
bY:
	h8 = m.G0
	b2 = h8 - 32
	m.G0 = b2
	t = b2
	a6 = b2 + 28
	goto bZ
b0:
	m.StepsLeft = b - 1
	ia = Fn7348(m, a4, a6)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		b5 = a4
		b6 = t
		b7 = a6
		b8 = 0
		goto l
	}
	F = ia
	goto b1
b2:
	id = *(*int32)(unsafe.Add(a, uint32(t)+28))
	a7 = base.B2i32(id == 0)
	goto b3
b4:
	if a7 != 0 {
		ak = F
		G = t
		goto b9
	}
	if 4294934527 < uint32(F) {
		b3 = F
		b4 = t
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = F
	ig = *(*int32)(unsafe.Add(a, _consts[13]))
	a8 = ig
	a9 = t + 16
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4959(m, a8, 16977963, a9)
	a = m.M
	b = m.StepsLeft
	dl = 1
	ii = m.G1
	if ii == dl {
		b5 = a8
		b6 = a9
		b7 = a7
		b8 = dl
		goto l
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	if uint32(ak) < 65536 {
		b3 = ak
		b4 = G
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	il = *(*int32)(unsafe.Add(a, _consts[13]))
	ba = il
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4959(m, ba, 16978016, G)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		b5 = ba
		b6 = G
		b7 = a7
		b8 = 2
		goto l
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.G0 = b4 + 32
	dm = b3 & 65535
	goto v
ae:
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(al)
	iB = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+14)) = uint16(iB)
	iC = m.G0
	dq = 16
	ca = iC - dq
	m.G0 = ca
	m.StepsLeft = b - 1
	dr = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = dr
	iD = *(*int32)(unsafe.Add(a, uint32(dr+28)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD+8)))
	m.G0 = ca + dq
	iF = *(*int32)(unsafe.Add(a, _consts[11]))
	bb = iE
	bc = iF
	goto af
ag:
	cb = 0
	iH = m.G1
	if iH == 2 {
		goto cg
	}
	g = bb
	an = bc
	u = 1
	ds = cb
	H = cb
ch:
	iR = m.G1
	if iR == 2 {
		goto ci
	}
	ao = cb
cj:
	iY = m.G1
	if iY != 0 {
		goto ck
	}
	ap = base.B2i32(g == 0)
cl:
	iZ = m.G1
	if iZ == 0 {
		goto cm
	}
	cd = ap
cn:
	i1 = m.G1
	dt = 0
	if base.B2i32(i1 == dt)|base.B2i32(ao == dt) != 0 {
		goto co
	}
	I = cd
cp:
	i4 = m.G1
	if i4 == 0 {
		goto cq
	}
	v = g
	aq = H
cr:
	i6 = m.G1
	if i6|aq == 0 {
		goto cs
	}
	i8 = m.G1
	if v != 0 {
		goto ct
	}
	dv = 1
cu:
	if dv != 0 {
		goto cv
	}
	bd = v
cw:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(ao == 2) != 0 {
		goto cx
	}
	dx = bd
cy:
	dy = dx
cz:
	jh = m.G1
	if jh == 0 {
		goto cA
	}
	ar = dy
	be = I
	bf = aq
m:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(ao == 3) != 0 {
		goto cB
	}
cC:
	jk = m.G1
	if jk == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ju = m.G1
	if ju == 1 {
		i = bb
		j = bc
		k = c
		l = al
		n = 6
		goto a
	}
	dz = bk
	goto ah
cg:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 20
	iL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(am)))
	iN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(am)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(am)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	g = iM
	an = iQ
	u = iN
	ds = iO
	H = iP
	goto ch
g:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = bj
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bg
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bi
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 20
	bk = 0
	goto f
ci:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	ao = iX
	goto cj
ck:
	ap = ds
	goto cl
cm:
	if ap != 0 {
		ar = g
		be = ap
		bf = H
		goto m
	}
	if g&3 != 0 {
		ar = g
		be = ap
		bf = H
		goto m
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cc = i0 & 8
	if cc != 0 {
		ar = g
		be = cc
		bf = H
		goto m
	}
	cd = cc
	goto cn
co:
	m.StepsLeft = b - 1
	i2 = Fn5004(m, g, 19480624)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		bg = g
		bh = cd
		bi = H
		bj = 0
		goto g
	}
	I = i2
	goto cp
cq:
	du = *(*int32)(unsafe.Add(a, uint32(I+24)))
	if an != 3249 {
		i5 = *(*int32)(unsafe.Add(a, uint32(du+48)))
		v = i5
		aq = base.B2i32(u != 2)
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(du+52))) = u
	bk = u
	goto f
cs:
	if v == 0 {
		dy = v
		goto cz
	}
	m.StepsLeft = b - 1
	i7 = Fn9905(m, v, an)
	a = m.M
	b = m.StepsLeft
	bk = u
	goto f
ct:
	dv = i8
	goto cu
cv:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(ao == 1) != 0 {
		goto cE
	}
	ce = v
cF:
	jc = m.G1
	if jc == 0 {
		goto cG
	}
cH:
	bd = ce
	goto cw
cE:
	m.StepsLeft = b - 1
	ja = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	dw = 1
	jb = m.G1
	if jb == dw {
		bg = v
		bh = I
		bi = aq
		bj = dw
		goto g
	}
	ce = ja
	goto cF
cG:
	jd = *(*int32)(unsafe.Add(a, uint32(I+24)))
	*(*int32)(unsafe.Add(a, uint32(jd+48))) = ce
	goto cH
cx:
	m.StepsLeft = b - 1
	jf = Fn9903(m, bd, an, u)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		bg = bd
		bh = I
		bi = aq
		bj = 2
		goto g
	}
	dx = jf
	goto cy
cA:
	bk = u
	goto f
cB:
	m.StepsLeft = b - 1
	Fn5099(m, ar, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		bg = ar
		bh = be
		bi = bf
		bj = 3
		goto g
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	jw = m.G0
	dA = 16
	cf = jw - dA
	m.G0 = cf
	m.StepsLeft = b - 1
	dB = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dB
	jx = *(*int32)(unsafe.Add(a, uint32(dB+28)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx+8)))
	m.G0 = cf + dA
	jz = *(*int32)(unsafe.Add(a, _consts[12]))
	bl = jy
	bm = jz
	goto aj
ak:
	cg = 0
	jB = m.G1
	if jB == 2 {
		goto cI
	}
	h = bl
	au = bm
	w = 7
	dC = cg
	J = cg
cJ:
	jL = m.G1
	if jL == 2 {
		goto cK
	}
	av = cg
cL:
	jS = m.G1
	if jS != 0 {
		goto cM
	}
	aw = base.B2i32(h == 0)
cN:
	jT = m.G1
	if jT == 0 {
		goto cO
	}
	ci = aw
cP:
	jV = m.G1
	dD = 0
	if base.B2i32(jV == dD)|base.B2i32(av == dD) != 0 {
		goto cQ
	}
	K = ci
cR:
	jY = m.G1
	if jY == 0 {
		goto cS
	}
	x = h
	ax = J
cT:
	j0 = m.G1
	if j0|ax == 0 {
		goto cU
	}
	j2 = m.G1
	if x != 0 {
		goto cV
	}
	dF = 1
cW:
	if dF != 0 {
		goto cX
	}
	bn = x
cY:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(av == 2) != 0 {
		goto cZ
	}
	dH = bn
c0:
	dI = dH
c1:
	kb = m.G1
	if kb == 0 {
		goto c2
	}
	ay = dI
	bo = K
	bp = ax
n:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(av == 3) != 0 {
		goto c3
	}
c4:
	ke = m.G1
	if ke == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ko = m.G1
	if ko == 1 {
		i = bl
		j = bm
		k = c
		l = al
		n = 7
		goto a
	}
	dJ = bu
	goto al
cI:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 20
	jF = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(at)))
	jH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(at)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	jK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	h = jG
	au = jK
	w = jH
	dC = jI
	J = jJ
	goto cJ
i:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = bt
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bq
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = bs
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 20
	bu = 0
	goto h
cK:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	av = jR
	goto cL
cM:
	aw = dC
	goto cN
cO:
	if aw != 0 {
		ay = h
		bo = aw
		bp = J
		goto n
	}
	if h&3 != 0 {
		ay = h
		bo = aw
		bp = J
		goto n
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ch = jU & 8
	if ch != 0 {
		ay = h
		bo = ch
		bp = J
		goto n
	}
	ci = ch
	goto cP
cQ:
	m.StepsLeft = b - 1
	jW = Fn5004(m, h, 19480624)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		bq = h
		br = ci
		bs = J
		bt = 0
		goto i
	}
	K = jW
	goto cR
cS:
	dE = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if au != 3249 {
		jZ = *(*int32)(unsafe.Add(a, uint32(dE+48)))
		x = jZ
		ax = base.B2i32(w != 2)
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(dE+52))) = w
	bu = w
	goto h
cU:
	if x == 0 {
		dI = x
		goto c1
	}
	m.StepsLeft = b - 1
	j1 = Fn9905(m, x, au)
	a = m.M
	b = m.StepsLeft
	bu = w
	goto h
cV:
	dF = j2
	goto cW
cX:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(av == 1) != 0 {
		goto c6
	}
	cj = x
c7:
	j6 = m.G1
	if j6 == 0 {
		goto c8
	}
c9:
	bn = cj
	goto cY
c6:
	m.StepsLeft = b - 1
	j4 = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	dG = 1
	j5 = m.G1
	if j5 == dG {
		bq = x
		br = K
		bs = ax
		bt = dG
		goto i
	}
	cj = j4
	goto c7
c8:
	j7 = *(*int32)(unsafe.Add(a, uint32(K+24)))
	*(*int32)(unsafe.Add(a, uint32(j7+48))) = cj
	goto c9
cZ:
	m.StepsLeft = b - 1
	j9 = Fn9903(m, bn, au, w)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		bq = bn
		br = K
		bs = ax
		bt = 2
		goto i
	}
	dH = j9
	goto c0
c2:
	bu = w
	goto h
c3:
	m.StepsLeft = b - 1
	Fn5099(m, ay, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		bq = ay
		br = bo
		bs = bp
		bt = 3
		goto i
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ck = o + 16
	cl = o + 8
	goto an
ao:
	cm = 0
	kr = m.G1
	if kr == 2 {
		goto da
	}
	cn = 395
	co = ck
	cp = 396
	cq = cl
	dK = cm
	dL = cm
db:
	kC = m.G1
	if kC == 2 {
		goto dc
	}
	dM = cm
dd:
	kJ = m.G1
	if kJ == 0 {
		goto de
	}
	cs = dK
	ct = dL
df:
	kL = m.G1
	dO = 0
	if base.B2i32(kL == dO)|base.B2i32(dM == dO) != 0 {
		goto dg
	}
dh:
	kO = m.G1
	if kO == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kY = m.G1
	if kY == 1 {
		i = ck
		j = cl
		k = c
		l = al
		n = 8
		goto a
	}
	goto ap
da:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 24
	kv = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(L)))
	kx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(L)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(L)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(L)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(L)+20))
	cn = kw
	co = kx
	cp = ky
	cq = kz
	dK = kB
	dL = kA
	goto db
dj:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = 0
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cs
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 24
	goto w
dc:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	dM = kI
	goto dd
de:
	kK = m.G0
	cr = kK - 16
	m.G0 = cr
	m.StepsLeft = b - 1
	dN = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = dN
	cs = dN
	ct = cr
	goto df
dg:
	m.StepsLeft = b - 1
	kM = Fn5173(m, cs, cn, co, cp, cq)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		goto dj
	}
	goto dh
di:
	m.G0 = ct + 16
	goto w
aq:
	m.G0 = o + 32
	goto ar
}
func Fn656(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cU, cV, cW, cX, cY, W, cZ, c0, c1, c2, l, bx, X, by, c3 int32
	var c4, c5, c6, c7, c8, c9, j, da, db, bz, Y, D, dc, dd, de, n int32
	var df, bA, aL, dg, dh, di, dj, dk, E, dl, dm, dn, do, dp, aM, Z int32
	var aN, bB, bC, dq, dr, ds, dt, du, dv, dw, bD, dx, dy, aO, aP, aa int32
	var dz, bE, dA, dB, bF, dC, dD, bG, dE, dF, dG, dH, dI, dJ, F, dK int32
	var dL, dM, bH, dN, c, dO, bI, ab, dP, dQ, bJ, bK, dR, bL, G, dS int32
	var aQ, dT, dU, bM, ac, dV, aR, bN, dW, dX, aS, bO, dY, dZ, aT, bP int32
	var d0, d1, bQ, ad, d2, aU, aV, bR, bS, aW, aX, d3, bT, d4, d5, d6 int32
	var d7, d8, d9, ea, f, eb, ec, ed, ee, ef, eg, eh, bU, ei, bV, ej int32
	var ek, el, bW, em, en, bX, bY, eo, ep, eq, er, es, et, bZ, eu, ev int32
	var ew, ex, ey, b0, b1, ez, H, eA, b2, b3, aY, d, eB, b4, eC, eD int32
	var k, eE, b5, b6, b7, b8, aZ, o, a0, p, a1, eF, eG, a2, b9, ca int32
	var cb, ae, af, eH, eI, eJ, cc, cd, ce, cf, a3, q, a4, r, a5, eK int32
	var eL, a6, cg, ch, ci, ag, ah, eM, eN, eO, cj, ck, a7, s, a8, t int32
	var a9, eP, eQ, ba, cl, cm, cn, ai, aj, co, eR, cp, eS, cq, cr, cs int32
	var ak, I, u, eT, eU, al, eV, eW, eX, bb, bc, J, eY, eZ, ct, bd int32
	var cu, e0, e1, e2, am, an, e3, cv, e4, e5, e6, e7, e8, be, e9, fa int32
	var fb, ao, ap, cw, fc, fd, fe, ff, fg, fh, fi, cx, fj, fk, cy, K int32
	var fl, cz, fm, fn, bf, fo, fp, fq, fr, cA, fs, ft, cB, bg, fu, fv int32
	var fw, fx, fy, fz, bh, fA, fB, fC, cC, fD, aq, fE, ar, fF, fG, cD int32
	var bi, cE, fH, fI, fJ, as, at, fK, bj, fL, fM, fN, fO, fP, L, fQ int32
	var fR, fS, fT, fU, e, N, g, cF, v, fV, fW, fX, fY, fZ, f0, f1 int32
	var O, f2, P, f3, f4, bk, bl, f5, cG, f6, f7, w, f8, cH, f9, h int32
	var Q, ga, gb, gc, cI, gd, ge, cJ, gf, bm, gg, gh, au, gi, gj, gk int32
	var cK, cL, gl, R, av, aw, gm, gn, gp, ax, ay, az, aA, gq, gr, gs int32
	var gt, gu, gv, S, gw, gx, gy, aB, gz, cM, gA, aC, cN, gB, bn, gC int32
	var gD, gE, gF, gG, bo, gH, gI, gJ, aD, cO, cP, gK, gL, gM, gN, gO int32
	var gP, gQ, aE, gR, gS, bp, i, aF, gT, cQ, gU, gV, x, gW, gX, aG int32
	var gY, gZ, aH, aI, g0, cR, g1, g2, T, y, g3, g4, aJ, g5, g6, g7 int32
	var bq, br, g8, bs, bt, bu, bv, g9, ha, hb, hc, hd, he, bw, hf, hg int32
	var hh, cS, hi, cT, U, hj, z, A, B, C, hk, hl, hm, hn, ho, hp int32
	var aK, hq, hr, hs int32
	_ = gb
	V = 0
	cU = m.G1
	if cU == 2 {
		goto y
	}
	l = l0
	bx = V
	X = V
	by = V
z:
	c3 = m.G1
	if c3 == 2 {
		goto A
	}
	j = V
B:
	da = m.G1
	if da == 0 {
		goto C
	}
	Y = bx
	D = by
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	n = Y
F:
	df = m.G1
	bA = 0
	if base.B2i32(df == bA)|base.B2i32(j == bA) != 0 {
		goto G
	}
	c = X
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	ab = l
J:
	dP = m.G1
	if dP == 0 {
		goto K
	}
	aX = ab
L:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 1) != 0 {
		goto M
	}
	H = n
N:
	eA = m.G1
	if eA == 0 {
		goto O
	}
	b3 = aX
P:
	aY = b3
	d = H
m:
	eB = m.G1
	if eB == 0 {
		goto Q
	}
	cq = aY
	cr = d
	cs = c
R:
	ak = cq
	I = cr
	u = cs
e:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	al = ak
T:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
V:
	eX = m.G1
	if eX == 0 {
		goto W
	}
	bb = al
	bc = I
	J = u
n:
	eY = m.G1
	if eY == 0 {
		goto X
	}
	am = bb
	an = bc
Y:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(j == 3) != 0 {
		goto Z
	}
	aq = am
aa:
	fE = m.G1
	if fE != 0 {
		goto ab
	}
	ar = base.B2i32(aq != 2)
ac:
	fF = m.G1
	if fF == 0 {
		goto ad
	}
	as = aq
	at = ar
ae:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(j == 4) != 0 {
		goto af
	}
	cM = as
ag:
	gA = m.G1
	if gA == 0 {
		goto ah
	}
	aC = cM
	cN = at
ai:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(j == 5) != 0 {
		goto aj
	}
	cT = aC
ak:
	U = cT
b:
	hj = m.G1
	if hj == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)))
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	l = cZ
	bx = c2
	X = c1
	by = c0
	goto z
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = C
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = z
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = D
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	m.StepsLeft = b
	return 0
A:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	j = c9
	goto B
C:
	db = m.G0
	bz = db - 16
	m.G0 = bz
	Y = base.B2i32(l == 2)
	D = bz
	goto D
E:
	if Y != 0 {
		bb = l
		bc = Y
		J = X
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	de = Fn9868(m, dd)
	a = m.M
	b = m.StepsLeft
	n = de
	goto F
G:
	aL = 0
	dg = m.G1
	if dg == 2 {
		goto am
	}
	aM = l
	Z = n
	aN = 10
	bB = aL
	bC = aL
an:
	dq = m.G1
	if dq == 2 {
		goto ao
	}
	bD = aL
ap:
	dx = m.G1
	if dx == 0 {
		goto aq
	}
	aP = bB
	aa = bC
ar:
	dz = m.G1
	bE = 0
	if base.B2i32(dz == bE)|base.B2i32(bD == bE) != 0 {
		goto as
	}
	bF = Z
at:
	dC = m.G1
	if dC == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dN = m.G1
	if dN == 1 {
		z = l
		A = n
		B = X
		C = 0
		goto a
	}
	c = bH
	goto H
am:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 20
	dk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	do = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aM = dl
	Z = dm
	aN = dn
	bB = dp
	bC = do
	goto an
av:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aP
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	bH = 0
	goto o
ao:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bD = dw
	goto ap
aq:
	dy = m.G0
	aO = dy - 16
	m.G0 = aO
	aP = aO + 12
	aa = aO
	goto ar
as:
	m.StepsLeft = b - 1
	dA = Fn5893(m, aM, Z, aP)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto av
	}
	bF = dA
	goto at
au:
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m.G0 = aa + 16
	if bF != 0 {
		goto aw
	}
	bG = aN
ax:
	bH = bG
	goto o
aw:
	bG = dD
	goto ax
I:
	bI = c - 2
	switch bI {
	case 0, 8:
		bb = bI
		bc = n
		J = c
		goto n
	default:
	}
	ab = base.B2i32(c&255 == 14)
	goto J
K:
	if ab == 0 {
		goto ay
	}
	bL = ab
az:
	G = 0
	dS = m.G0
	aQ = dS - 16
	if c == G {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if dT&31 != 20 {
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aV = dU
p:
	aY = bL
	d = aV
	goto m
g:
	aX = aW
	goto L
aA:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = base.B2i32(bR&31 != 5)
	if bR&31 != 5 {
		aW = bS
		goto g
	}
	aY = bS
	d = c
	goto m
ay:
	dQ = base.B2i32(c == 0)
	if c == 0 {
		aW = dQ
		goto g
	}
	bJ = c & 3
	if bJ != 0 {
		aW = bJ
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	dR = base.B2i32(bK&31 != 20)
	if bK&31 != 20 {
		goto aA
	}
	bL = dR
	goto az
f:
	if 44799 < uint32(c) {
		goto aB
	}
	bM = 8
aC:
	ac = int32(uint32(c) >> (uint(bM) % 32))
	if ac == 0 {
		aU = G
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(dV) <= uint32(ac) {
		aU = G
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	bN = aR + 20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	if dW&1 == 0 {
		goto aD
	}
	aS = bN
aE:
	bO = int32(uint32(ac) >> 9)
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(dY) <= uint32(bO) {
		ad = G
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(dZ+bO<<2)))
	if aT == 0 {
		ad = G
		goto r
	}
	bP = aT + 20
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if d0&1 == 0 {
		goto aF
	}
	bQ = bP
aG:
	ad = bQ + ac&511<<3 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aQ + 12
	if ad == 0 {
		goto aH
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	aU = d2
q:
	aV = aU
	goto p
aB:
	bM = 12
	goto aC
aD:
	dX = *(*int32)(unsafe.Add(a, uint32(bN)))
	aS = dX
	goto aE
aF:
	d1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = d1
	goto aG
aH:
	aV = 0
	goto p
M:
	bT = 0
	d4 = m.G1
	if d4 == 2 {
		goto aI
	}
	f = c
aJ:
	eb = m.G1
	if eb == 2 {
		goto aK
	}
	bU = bT
aL:
	ei = m.G1
	if ei != 0 {
		goto aM
	}
	bV = base.B2i32(f == 0)
aN:
	ej = m.G1
	if ej == 0 {
		goto aO
	}
aP:
	el = m.G1
	bW = 0
	if base.B2i32(el == bW)|base.B2i32(bU == bW) != 0 {
		goto aQ
	}
	bX = f
aR:
	bY = bX
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b1 = 1
	ez = m.G1
	if ez == b1 {
		z = aX
		A = n
		B = c
		C = b1
		goto a
	}
	H = b0
	goto N
aI:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	f = ea
	goto aJ
aU:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bZ
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = f
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bZ
	b0 = 0
	goto s
aK:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bU = eh
	goto aL
aM:
	bV = bT
	goto aN
aO:
	if bV != 0 {
		goto t
	}
	if f&3 != 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if ek&31 == 5 {
		bY = f
		goto aS
	}
t:
	goto aP
aQ:
	m.StepsLeft = b - 1
	em = Fn7540(m, f, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto aU
	}
	bX = em
	goto aR
aT:
	b0 = bY
	goto s
O:
	b2 = base.B2i32(H == 2)
	if H == 2 {
		ak = b2
		I = H
		u = c
		goto e
	}
	b3 = b2
	goto P
Q:
	b4 = d + 16
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eC&32 != 0 {
		goto aV
	}
	k = b4
aW:
	eE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b5 = eE - 2
	switch b5 {
	case 0:
		goto aX
	default:
		ak = b5
		I = d
		u = d
		goto e
	case 2:
		goto aY
	}
aV:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	k = eD
	goto aW
aY:
	cd = 4
	ce = 16846704
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cf != 0 {
		goto aZ
	}
	ci = ce
a0:
	ag = ci
	ah = 0
h:
	m.StepsLeft = b - 1
	eM = Fn12565(m, ah)
	a = m.M
	b = m.StepsLeft
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	m.StepsLeft = b - 1
	eO = Fn12565(m, eN)
	a = m.M
	b = m.StepsLeft
	if eM-eO == 0 {
		goto a1
	}
	cj = 16837837
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ck != 0 {
		goto a2
	}
	cn = cj
a3:
	ai = cn
	aj = 0
i:
	m.StepsLeft = b - 1
	co = Fn12565(m, aj)
	a = m.M
	b = m.StepsLeft
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	m.StepsLeft = b - 1
	cp = Fn12565(m, eR)
	a = m.M
	b = m.StepsLeft
	eS = base.B2i32(co-cp == 0)
	if co-cp == 0 {
		U = cd
		goto b
	}
	cq = cd
	cr = eS
	cs = d
	goto R
aX:
	b6 = 16832904
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if b7 != 0 {
		goto a4
	}
	cb = b6
a5:
	ae = cb
	af = 0
j:
	m.StepsLeft = b - 1
	eH = Fn12565(m, af)
	a = m.M
	b = m.StepsLeft
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	m.StepsLeft = b - 1
	eJ = Fn12565(m, eI)
	a = m.M
	b = m.StepsLeft
	cc = eH - eJ
	if cc != 0 {
		ak = cc
		I = d
		u = d
		goto e
	}
	U = 3
	goto b
a4:
	b8 = 1
	aZ = k + b8
	o = b6
	a0 = b8
	p = b7
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a1 == 0 {
		ae = o
		af = p
		goto j
	}
	if a0 == 0 {
		ae = o
		af = p
		goto j
	}
	if p != a1 {
		goto a7
	}
a8:
	a2 = 1
	b9 = o + a2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if ca != 0 {
		aZ = aZ + a2
		o = b9
		a0 = a0 - a2
		p = ca
		goto a6
	}
	cb = b9
	goto a5
a7:
	m.StepsLeft = b - 1
	eF = Fn12565(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eG = Fn12565(m, a1)
	a = m.M
	b = m.StepsLeft
	if eF != eG {
		ae = o
		af = p
		goto j
	}
	goto a8
aZ:
	a3 = k + 1
	q = ce
	a4 = 3
	r = cf
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a5 == 0 {
		ag = q
		ah = r
		goto h
	}
	if a4 == 0 {
		ag = q
		ah = r
		goto h
	}
	if r != a5 {
		goto ba
	}
bb:
	a6 = 1
	cg = q + a6
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ch != 0 {
		a3 = a3 + a6
		q = cg
		a4 = a4 - a6
		r = ch
		goto a9
	}
	ci = cg
	goto a0
ba:
	m.StepsLeft = b - 1
	eK = Fn12565(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eL = Fn12565(m, a5)
	a = m.M
	b = m.StepsLeft
	if eK != eL {
		ag = q
		ah = r
		goto h
	}
	goto bb
a1:
	U = 7
	goto b
a2:
	a7 = k + 1
	s = cj
	a8 = 3
	t = ck
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a9 == 0 {
		ai = s
		aj = t
		goto i
	}
	if a8 == 0 {
		ai = s
		aj = t
		goto i
	}
	if t != a9 {
		goto bd
	}
be:
	ba = 1
	cl = s + ba
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cm != 0 {
		a7 = a7 + ba
		s = cl
		a8 = a8 - ba
		t = cm
		goto bc
	}
	cn = cl
	goto a3
bd:
	m.StepsLeft = b - 1
	eP = Fn12565(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eQ = Fn12565(m, a9)
	a = m.M
	b = m.StepsLeft
	if eP != eQ {
		ai = s
		aj = t
		goto i
	}
	goto be
S:
	*(*int32)(unsafe.Add(a, uint32(D))) = u
	eU = *(*int32)(unsafe.Add(a, _consts[2]))
	al = eU
	goto T
U:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16976844, D)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		z = al
		A = I
		B = u
		C = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eZ = m.G0
	ct = 16
	bd = eZ - ct
	m.G0 = bd
	m.StepsLeft = b - 1
	cu = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cu
	e0 = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+8)))
	m.G0 = bd + ct
	e2 = *(*int32)(unsafe.Add(a, _consts[12]))
	am = e2
	an = e1
	goto Y
Z:
	cv = 0
	e4 = m.G1
	if e4 == 2 {
		goto bf
	}
	ao = an
	ap = am
	cw = cv
bg:
	fc = m.G1
	if fc == 2 {
		goto bh
	}
	cx = cv
bi:
	fj = m.G1
	if fj == 0 {
		goto bj
	}
	K = cw
bk:
	fl = m.G1
	cz = 0
	if base.B2i32(fl == cz)|base.B2i32(cx == cz) != 0 {
		goto bl
	}
	bf = ao
bm:
	fo = m.G1
	if fo == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fD = m.G1
	if fD == 1 {
		z = am
		A = an
		B = J
		C = 3
		goto a
	}
	aq = cC
	goto aa
bf:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 12
	e8 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	fa = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ao = e9
	ap = fa
	cw = fb
	goto bg
bo:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = K
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	cC = 0
	goto u
bh:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cx = fi
	goto bi
bj:
	fk = m.G0
	cy = fk - 16
	m.G0 = cy
	K = cy
	goto bk
bl:
	m.StepsLeft = b - 1
	fm = Fn5004(m, ao, 19480624)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bo
	}
	bf = fm
	goto bm
bn:
	if ap == 3249 {
		goto bp
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	cA = *(*int32)(unsafe.Add(a, uint32(fr+48)))
	if cA == 0 {
		bg = 2
		goto v
	}
	m.StepsLeft = b - 1
	fs = Fn9902(m, cA, ap, K+12)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if fs != 0 {
		goto bq
	}
	cB = 2
br:
	bg = cB
v:
	m.G0 = K + 16
	cC = bg
	goto u
bp:
	fp = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+52)))
	bg = fq
	goto v
bq:
	cB = ft
	goto br
ab:
	ar = an
	goto ac
ad:
	if ar != 0 {
		aC = aq
		cN = ar
		goto ai
	}
	fG = m.G0
	cD = 16
	bi = fG - cD
	m.G0 = bi
	m.StepsLeft = b - 1
	cE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cE
	fH = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH+8)))
	m.G0 = bi + cD
	fJ = *(*int32)(unsafe.Add(a, _consts[12]))
	as = fJ
	at = fI
	goto ae
af:
	bj = 0
	fL = m.G1
	if fL == 2 {
		goto bs
	}
	e = at
	N = as
	g = 7
	cF = bj
	v = bj
bt:
	fV = m.G1
	if fV == 2 {
		goto bu
	}
	O = bj
bv:
	f2 = m.G1
	if f2 != 0 {
		goto bw
	}
	P = base.B2i32(e == 0)
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	bl = P
bz:
	f5 = m.G1
	cG = 0
	if base.B2i32(f5 == cG)|base.B2i32(O == cG) != 0 {
		goto bA
	}
	w = bl
bB:
	f8 = m.G1
	if f8 == 0 {
		goto bC
	}
	h = e
	Q = v
bD:
	ga = m.G1
	if ga|Q == 0 {
		goto bE
	}
	gc = m.G1
	if h != 0 {
		goto bF
	}
	cI = 1
bG:
	if cI != 0 {
		goto bH
	}
	au = h
bI:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(O == 2) != 0 {
		goto bJ
	}
	cK = au
bK:
	cL = cK
bL:
	gl = m.G1
	if gl == 0 {
		goto bM
	}
	R = cL
	av = w
	aw = Q
k:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(O == 3) != 0 {
		goto bN
	}
bO:
	gp = m.G1
	if gp == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gz = m.G1
	if gz == 1 {
		z = as
		A = at
		B = J
		C = 4
		goto a
	}
	cM = aB
	goto ag
bs:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 20
	fP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	fR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e = fQ
	N = fU
	g = fR
	cF = fS
	v = fT
	goto bt
d:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = aA
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = az
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 20
	aB = 0
	goto c
bu:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	O = f1
	goto bv
bw:
	P = cF
	goto bx
by:
	if P != 0 {
		R = e
		av = P
		aw = v
		goto k
	}
	if e&3 != 0 {
		R = e
		av = P
		aw = v
		goto k
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bk = f4 & 8
	if bk != 0 {
		R = e
		av = bk
		aw = v
		goto k
	}
	bl = bk
	goto bz
bA:
	m.StepsLeft = b - 1
	f6 = Fn5004(m, e, 19480624)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		ax = e
		ay = bl
		az = v
		aA = 0
		goto d
	}
	w = f6
	goto bB
bC:
	cH = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if N != 3249 {
		f9 = *(*int32)(unsafe.Add(a, uint32(cH+48)))
		h = f9
		Q = base.B2i32(g != 2)
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cH+52))) = g
	aB = g
	goto c
bE:
	if h == 0 {
		cL = h
		goto bL
	}
	m.StepsLeft = b - 1
	gb = Fn9905(m, h, N)
	a = m.M
	b = m.StepsLeft
	aB = g
	goto c
bF:
	cI = gc
	goto bG
bH:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(O == 1) != 0 {
		goto bQ
	}
	bm = h
bR:
	gg = m.G1
	if gg == 0 {
		goto bS
	}
bT:
	au = bm
	goto bI
bQ:
	m.StepsLeft = b - 1
	ge = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gf = m.G1
	if gf == cJ {
		ax = h
		ay = w
		az = Q
		aA = cJ
		goto d
	}
	bm = ge
	goto bR
bS:
	gh = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*int32)(unsafe.Add(a, uint32(gh+48))) = bm
	goto bT
bJ:
	m.StepsLeft = b - 1
	gj = Fn9903(m, au, N, g)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		ax = au
		ay = w
		az = Q
		aA = 2
		goto d
	}
	cK = gj
	goto bK
bM:
	aB = g
	goto c
bN:
	m.StepsLeft = b - 1
	Fn5099(m, R, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		ax = R
		ay = av
		az = aw
		aA = 3
		goto d
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	U = 3
	goto b
aj:
	bn = 0
	gC = m.G1
	if gC == 2 {
		goto bU
	}
	aD = aC
	cO = bn
	cP = bn
bV:
	gK = m.G1
	if gK == 2 {
		goto bW
	}
	aE = bn
bX:
	gR = m.G1
	if gR == 0 {
		goto bY
	}
	i = cO
	aF = cP
bZ:
	gT = m.G1
	cQ = 0
	if base.B2i32(gT == cQ)|base.B2i32(aE == cQ) != 0 {
		goto b0
	}
	x = aD
b1:
	gW = m.G1
	if gW == 0 {
		goto b2
	}
	aG = aF
b3:
	gY = m.G1
	if gY == 0 {
		goto b4
	}
	aH = x
	aI = i
b5:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(aE == 1) != 0 {
		goto b6
	}
b7:
	g2 = m.G1
	if g2 == 0 {
		goto b8
	}
	T = aH
	y = aI
b9:
	g3 = m.G1
	if g3 == 0 {
		goto ca
	}
	aJ = T
cb:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aE == 2) != 0 {
		goto cc
	}
cd:
	g7 = m.G1
	if g7 == 0 {
		goto ce
	}
	bq = aJ
	br = y
w:
	g8 = m.G1
	if g8 == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hi = m.G1
	if hi == 1 {
		z = aC
		A = cN
		B = J
		C = 5
		goto a
	}
	cT = cS
	goto ak
bU:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 12
	gG = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(bo)))
	gI = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aD = gH
	cO = gJ
	cP = gI
	goto bV
l:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bv
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bu
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	cS = 0
	goto x
bW:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	aE = gQ
	goto bX
bY:
	gS = m.G0
	bp = gS - 32
	m.G0 = bp
	i = bp
	aF = bp + 28
	goto bZ
b0:
	m.StepsLeft = b - 1
	gU = Fn7348(m, aD, aF)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		bs = aD
		bt = i
		bu = aF
		bv = 0
		goto l
	}
	x = gU
	goto b1
b2:
	gX = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aG = base.B2i32(gX == 0)
	goto b3
b4:
	if aG != 0 {
		T = x
		y = i
		goto b9
	}
	if 4294934527 < uint32(x) {
		bq = x
		br = i
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	gZ = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = gZ
	aI = i + 16
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4959(m, aH, 16977963, aI)
	a = m.M
	b = m.StepsLeft
	cR = 1
	g1 = m.G1
	if g1 == cR {
		bs = aH
		bt = aI
		bu = aG
		bv = cR
		goto l
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	if uint32(T) < 65536 {
		bq = T
		br = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	g4 = *(*int32)(unsafe.Add(a, _consts[13]))
	aJ = g4
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16978016, y)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		bs = aJ
		bt = y
		bu = aG
		bv = 2
		goto l
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.G0 = br + 32
	cS = bq & 65535
	goto x
al:
	m.G0 = D + 16
	m.StepsLeft = b
	return U
}
func Fn935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, K int32
	var B, aA, aB, L, N, ai, O, bE, bF, bG, bH, bI, bJ, bK, d, bL int32
	var bM, aC, e, P, bN, aD, aE, bO, bP, bQ, bR, bS, aF, bT, bU, g int32
	var x, bV, bW, bX, bY, bZ, b0, b1, C, b2, aj, b3, aG, b4, D, b5 int32
	var aH, aI, aJ, ak, b6, Q, al, b7, aK, aL, b8, b9, am, an, ca, cb int32
	var aM, cc, ao, cd, h, ap, ce, cf, aq, cg, aN, ar, aO, aP, ch, ci int32
	var cj, R, as, ck, aQ, cl, cm, S, T, U, cn, co, cp, cq, cr, cs int32
	var aR, ct, cu, cv, at, cw, c, cx, V, cy, aS, cz, cA, aT, aU, u int32
	var i, y, aV, W, X, cB, cC, E, cD, aW, cE, cF, cG, F, cH, aX int32
	var v, Y, aY, cI, cJ, aZ, cK, cL, cM, cN, cO, a0, cP, cQ, Z, a1 int32
	var cR, cS, cT, cU, cV, cW, cX, a2, cY, cZ, aa, c0, a3, au, c1, c2 int32
	var z, c3, a4, c4, a5, c5, c6, c7, c8, c9, da, a6, db, dc, dd, a7 int32
	var de, a8, ab, df, av, dg, dh, di, j, a9, G, H, dj, ba, ac, bb int32
	var aw, bc, ad, dk, dl, I, dm, bd, dn, be, do, dp, ax, dq, J, dr int32
	var ds, bf, ae, af, dt, du, bg, dv, dw, dx, dy, dz, bh, dA, dB, ag int32
	var bi, dC, dD, dE, dF, dG, dH, dI, bj, dJ, dK, ah, dL, bk, ay, dM int32
	var dN, A, dO, bl, dP, bm, dQ, dR, dS, dT, dU, dV, bn, dW, dX, dY int32
	var bo, dZ, bp, bq, az, d0, d1, d2, d3, k, l, n, o, p, q, r int32
	var s, d4, d5, d6, d7, d8, d9, t, ea, eb, ec int32
	_, _ = dh, d1
	w = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	K = l0
	B = l1
	aA = l2
	aB = w
	L = w
	N = w
	ai = w
	O = w
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	d = w
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	e = aA
	P = aB
m:
	bN = m.G1
	aD = 0
	if base.B2i32(bN == aD)|base.B2i32(d == aD) != 0 {
		goto n
	}
	c = ai
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	V = K
q:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	aT = V
	aU = B
u:
	u = aT
	i = aU
	y = P
	aV = L
	W = N
	X = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto w
	}
	E = aV
x:
	cD = m.G1
	if E != 0 {
		goto y
	}
	aW = 1
z:
	if aW != 0 {
		goto A
	}
	j = y
	a9 = E
	G = W
	H = X
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	aw = u
	bc = i
	ad = a9
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	I = bc
F:
	dm = m.G1
	if I != 0 {
		goto G
	}
	bd = 1
H:
	if bd != 0 {
		goto I
	}
	J = I
J:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	ae = aw
	af = J
L:
	dt = m.G1
	if dt|ae != 0 {
		goto M
	}
	bq = 1
	az = j<<(uint(bq)%32) | bq
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 7) != 0 {
		goto O
	}
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = bw
	B = bD
	aA = bx
	aB = by
	L = bz
	N = bA
	ai = bB
	O = bC
	goto i
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = s
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 32
	m.StepsLeft = b
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d = bK
	goto k
l:
	bM = m.G0
	aC = bM - 144
	m.G0 = aC
	e = aC
	P = 0
	goto m
n:
	aE = 0
	bO = m.G1
	if bO == 2 {
		goto R
	}
	g = K
	x = B
S:
	bV = m.G1
	if bV == 2 {
		goto T
	}
	C = aE
U:
	b2 = m.G1
	if b2 != 0 {
		goto V
	}
	aj = base.B2i32(g < 0)
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	aG = aj
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	Q = g
	al = x
aa:
	b7 = m.G1
	aK = 0
	if base.B2i32(b7 == aK)|base.B2i32(C == aK) != 0 {
		goto ab
	}
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	am = Q
	an = al
ae:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
	ao = am
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	h = ao
	ap = an
ai:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto aj
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq&32768 == 0 {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aN = cg
al:
	ar = aq
	aO = base.B2i32(aN == 0)
am:
	if aO != 0 {
		goto an
	}
	aP = 1
ao:
	if aP != 0 {
		goto ap
	}
aq:
	cj = m.G1
	if cj == 0 {
		goto ar
	}
	R = h
	as = ar
d:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(C == 3) != 0 {
		goto as
	}
at:
	cm = m.G1
	if cm == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		k = K
		l = B
		n = P
		o = L
		p = N
		q = ai
		r = O
		s = 0
		goto a
	}
	c = at
	goto o
R:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	g = bT
	x = bU
	goto S
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = S
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = T
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	at = 0
	goto c
T:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	C = b1
	goto U
V:
	aj = aE
	goto W
X:
	if aj != 0 {
		R = g
		as = x
		goto d
	}
	aG = base.B2i32(g == 0)
	goto Y
Z:
	if aG != 0 {
		am = g
		an = x
		goto ae
	}
	if g != 1 {
		R = g
		as = x
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	b5 = base.B2i32(D == 0)
	if D == 0 {
		ak = b5
		goto e
	}
	aH = D & 3
	if aH != 0 {
		ak = aH
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	aJ = base.B2i32(aI&31 == 8)
	if aI&31 == 8 {
		h = D
		ap = aJ
		goto ai
	}
	ak = aJ
e:
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = b6
	al = ak
	goto aa
ab:
	aL = 0
	m.StepsLeft = b - 1
	Fn4959(m, Q, 16846222, aL)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		S = Q
		T = al
		U = aL
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	cb = Fn5873(m)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cc = m.G1
	if cc == aM {
		S = am
		T = an
		U = aM
		goto b
	}
	ao = cb
	goto ag
ah:
	at = ao
	goto c
aj:
	ar = ap
	aO = ap
	goto am
ak:
	aN = int32(uint32(aq)>>16) & 15
	goto al
an:
	aP = ce
	goto ao
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 2) != 0 {
		goto av
	}
aw:
	goto aq
av:
	m.StepsLeft = b - 1
	Fn5864(m, h, 682, h)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		S = h
		T = ar
		U = 2
		goto b
	}
	goto aw
ar:
	at = h
	goto c
as:
	aQ = 1
	m.StepsLeft = b - 1
	Fn10702(m, R, 0, aQ)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == aQ {
		S = R
		T = as
		U = 3
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.MemoryFill(m, e, int32(0), int32(128))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 675
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = e
	V = e + 136
	goto q
r:
	m.StepsLeft = b - 1
	Fn5646(m, 674, V)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cz = m.G1
	if cz == aS {
		k = V
		l = B
		n = P
		o = L
		p = N
		q = c
		r = O
		s = aS
		goto a
	}
	goto s
t:
	aT = 0
	aU = e
	goto u
w:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	E = base.B2i32(cC == 0)
	goto x
y:
	aW = cD
	goto z
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 2) != 0 {
		goto ax
	}
	F = X
ay:
	cH = m.G1
	if cH == 0 {
		goto az
	}
	v = E
	Y = W
aA:
	aY = 1
	cI = m.G1
	if cI|Y == 0 {
		ab = v<<(uint(aY)%32) | aY
		goto aB
	}
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
	a8 = Y
aD:
	ab = a8
aB:
	df = m.G1
	if df != 0 {
		goto aE
	}
	av = y + v
aF:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto aG
	}
aH:
	j = av
	a9 = v
	G = ab
	H = F
	goto B
ax:
	m.StepsLeft = b - 1
	cF = Fn950(m, u)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = u
		l = i
		n = y
		o = E
		p = W
		q = c
		r = X
		s = 2
		goto a
	}
	F = cF
	goto ay
az:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	v = aX
	Y = base.B2i32(1073741823 < uint32(aX))
	goto aA
aC:
	aZ = 0
	cK = m.G1
	if cK == 2 {
		goto aI
	}
	Z = v
	a1 = aZ
aJ:
	cR = m.G1
	if cR == 2 {
		goto aK
	}
	a2 = aZ
aL:
	cY = m.G1
	if cY == 0 {
		goto aM
	}
	aa = a1
aN:
	c0 = m.G1
	a3 = 0
	if base.B2i32(c0 == a3)|base.B2i32(a2 == a3) != 0 {
		goto aO
	}
	z = aa
aP:
	c3 = m.G1
	if c3 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	de = m.G1
	if de == 1 {
		k = u
		l = i
		n = y
		o = v
		p = Y
		q = c
		r = F
		s = 3
		goto a
	}
	a8 = a7
	goto aD
aI:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = cP
	a1 = cQ
	goto aJ
aR:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aa
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	a7 = 0
	goto f
aK:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a2 = cX
	goto aL
aM:
	cZ = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = cZ
	goto aN
aO:
	au = 1
	m.StepsLeft = b - 1
	c1 = Fn4097(m, aa, au, au)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == au {
		goto aR
	}
	z = c1
	goto aP
aQ:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a4&16384 != 0 {
		goto aS
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Z
	a5 = 1
aT:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = a5
	a7 = z
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(z))) = a4&-16744449 | 32768
	a5 = Z
	goto aT
aE:
	av = y
	goto aF
aG:
	m.StepsLeft = b - 1
	dh = Fn5910(m, c, F, ab)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		k = u
		l = i
		n = av
		o = v
		p = ab
		q = c
		r = F
		s = 4
		goto a
	}
	goto aH
C:
	ba = i + 4
	ac = u + 1
	bb = base.B2i32(ac != 32)
	if ac != 32 {
		u = ac
		i = ba
		y = j
		aV = bb
		W = G
		X = H
		goto v
	}
	aw = ac
	bc = ba
	ad = bb
	goto D
E:
	dl = *(*int32)(unsafe.Add(a, _consts[18]))
	I = dl
	goto F
G:
	bd = dm
	goto H
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 5) != 0 {
		goto aU
	}
	ax = I
aV:
	dq = m.G1
	if dq == 0 {
		goto aW
	}
aX:
	J = ax
	goto J
aU:
	be = 5
	m.StepsLeft = b - 1
	do = Fn9860(m, 16927292, be)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		k = aw
		l = I
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = be
		goto a
	}
	ax = do
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[18])) = ax
	goto aX
K:
	if J&1 != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	ds = Fn9868(m, J)
	a = m.M
	b = m.StepsLeft
	bf = ds
aZ:
	ae = base.B2i32(1073741823 < uint32(j))
	af = bf
	goto L
aY:
	bf = J<<8 | 14
	goto aZ
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 6) != 0 {
		goto a0
	}
	bp = ae
a1:
	az = bp
	goto N
a0:
	bg = 0
	dv = m.G1
	if dv == 2 {
		goto a2
	}
	ag = j
	bi = bg
a3:
	dC = m.G1
	if dC == 2 {
		goto a4
	}
	bj = bg
a5:
	dJ = m.G1
	if dJ == 0 {
		goto a6
	}
	ah = bi
a7:
	dL = m.G1
	bk = 0
	if base.B2i32(dL == bk)|base.B2i32(bj == bk) != 0 {
		goto a8
	}
	A = ah
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dZ = m.G1
	if dZ == 1 {
		k = ae
		l = af
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = 6
		goto a
	}
	bp = bo
	goto a1
a2:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bh)))
	dB = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ag = dA
	bi = dB
	goto a3
bb:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ag
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ah
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bo = 0
	goto g
a4:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bj = dI
	goto a5
a6:
	dK = *(*int32)(unsafe.Add(a, _consts[17]))
	ah = dK
	goto a7
a8:
	ay = 1
	m.StepsLeft = b - 1
	dM = Fn4097(m, ah, ay, ay)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == ay {
		goto bb
	}
	A = dM
	goto a9
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if bl&16384 != 0 {
		goto bc
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ag
	bm = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = bm
	bo = A
	goto g
bc:
	*(*int32)(unsafe.Add(a, uint32(A))) = bl&-16744449 | 32768
	bm = ag
	goto bd
O:
	m.StepsLeft = b - 1
	d1 = Fn5910(m, c, af, az)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = az
		l = af
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = 7
		goto a
	}
	goto P
Q:
	m.G0 = e + 144
	m.StepsLeft = b
	return c
}
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, b, g, r, L, s, t, u, v, w, x, aF, aG, aH, aI, aJ int32
	var aK, aL, y, aM, aN, h, aO, N, aP, O, P, aQ, aR, j, aS, z int32
	var aT, Q, R, A, S, T, aU, U, k, V, W, l, n, B, C, X int32
	var aV, Y, aW, aX, aY, o, aZ, a0, Z, aa, D, ab, i, ac, E, p int32
	var F, q, a1, ad, a2, G, a3, a4, ae, a5, a6, af, H, a7, I, J int32
	var ag, K, a8, ah, a9, ba, bb, bc, ai, aj, ak, al, am, an, ao, ap int32
	var bd, be, bf, bg, bh, bi, e, bj, bk, bl int32
	var bm, bn, bo, bp int64
	f = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	b = l0
	g = l1
	r = l2
	L = f
	s = f
	t = f
	u = f
	v = f
	w = f
	x = f
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	y = f
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	h = L
i:
	aO = m.G1
	if h != 0 {
		goto j
	}
	N = 1
k:
	if N == 0 {
		z = h
		goto b
	}
	aP = m.G1
	O = 0
	if base.B2i32(aP == O)|base.B2i32(y == O) != 0 {
		goto l
	}
	j = h
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	z = j
b:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	A = z
	S = s
	T = u
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	U = t
	k = v
	V = w
r:
	W = A
	l = S
	n = U
	B = T
	C = V
	X = x
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = m.G1
	if aV == 0 {
		goto t
	}
	E = W
	p = l
	F = C
	q = X
u:
	a1 = m.G1
	if q != 0 {
		goto v
	}
	ad = 1
w:
	if ad != 0 {
		goto x
	}
	H = p
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	ah = n
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 40
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = av
	g = aE
	r = aw
	L = ax
	s = ay
	t = az
	u = aA
	v = aB
	w = aC
	x = aD
	goto e
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ap
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 40
	m.StepsLeft = c
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto g
h:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = aN
	goto i
j:
	N = aO
	goto k
l:
	P = 1
	m.StepsLeft = c - 1
	aQ = Fn1047(m, b, P)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == P {
		ai = h
		aj = s
		ak = t
		al = u
		am = v
		an = w
		ao = x
		ap = 0
		goto c
	}
	j = aQ
	goto m
n:
	if j != 0 {
		z = j
		goto b
	}
	m.StepsLeft = c
	return 0
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	A = base.B2i32(uint32((R-58)&255) < 246)
	S = Q
	T = R
	goto p
q:
	if A != 0 {
		goto C
	}
	U = 0
	k = b + 112
	V = 10
	goto r
t:
	Y = C - 1
	if Y == 0 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY + o
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ + o
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = a0 - o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= aa {
		i = o
		goto a
	}
	D = aa & 255
	if D&224 == 192 {
		i = 2
		goto a
	}
	if D&240 == 224 {
		i = 3
		goto a
	}
	if D&248 == 240 {
		goto F
	}
	ab = 0
G:
	i = ab
a:
	ac = l + i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	E = i
	p = ac
	F = Y
	q = Z
	goto u
E:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16866312
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16830544
	bm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	bn = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	m.StepsLeft = c
	return 0
F:
	ab = 4
	goto G
v:
	ad = a1
	goto w
x:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto H
	}
	ae = E
I:
	a5 = m.G1
	if a5 != 0 {
		goto J
	}
	if ae == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = a6
L:
	H = af
	goto y
H:
	G = 1
	m.StepsLeft = c - 1
	a3 = Fn1047(m, b, G)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == G {
		ai = E
		aj = p
		ak = n
		al = B
		am = k
		an = F
		ao = q
		ap = G
		goto c
	}
	ae = a3
	goto I
J:
	af = p
	goto L
K:
	m.StepsLeft = c
	return 0
z:
	I = 10
	J = 48
	ag = B + n*I - J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a8 = base.B2i32(uint32((K-J)&255) < uint32(I))
	if uint32((K-J)&255) < uint32(I) {
		W = a8
		l = H
		n = ag
		B = K
		C = F
		X = q
		goto s
	}
	ah = ag
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	m.StepsLeft = c
	return 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16866312
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16830580
	bo = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	bp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	m.StepsLeft = c
	return 0
}
func Fn1382(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b9, ca, cb, cc, cd, u, ce, cf, cg, ch, ci, o, s, A, n int32
	var ae, cj, ck, cl, cm, cn, co, cp, d, cq, aX, cr, cs, c, ct, B int32
	var cu, cv, cw, cx, cy, C, cz, cA, cB, cC, v, aY, aZ, a0, cD, cE int32
	var cF, cG, cH, cI, cJ, af, cK, cL, t, cM, ag, ah, ai, cN, a1, a2 int32
	var cO, cP, D, cQ, aj, cR, cS, a3, cT, a4, a5, cU, cV, cW, cX, cY int32
	var cZ, E, c0, c1, c2, a6, a7, c3, ak, c4, c5, c6, c7, c8, c9, da int32
	var db, F, dc, dd, de, df, dg, dh, di, al, dj, a8, dk, dl, G, dm int32
	var dn, a9, do, ba, dp, bb, bc, dq, dr, ds, dt, du, bd, dv, dw, dx int32
	var dy, dz, be, dA, e, dB, dC, dD, H, dE, dF, dG, dH, dI, dJ, bf int32
	var dK, dL, I, am, dM, dN, dO, dP, dQ, dR, dS, dT, bg, an, bh, dU int32
	var dV, bi, dW, dX, dY, dZ, d0, d1, d2, bj, d3, d4, d5, bk, d6, l int32
	var d7, d8, d9, J, ea, eb, ec, ed, ee, ef, ao, eg, eh, ei, ap, aq int32
	var K, ej, ek, el, em, en, eo, ep, ar, eq, bl, er, es, L, et, bm int32
	var eu, ev, bn, bo, ew, ex, ey, ez, eA, eB, as, eC, eD, eE, bp, eF int32
	var w, eG, eH, eI, eJ, eK, eL, eM, eN, N, eO, eP, eQ, eR, eS, eT int32
	var eU, at, eV, bq, br, eW, eX, O, eY, eZ, bs, e0, bt, e1, bu, bv int32
	var e2, e3, e4, e5, e6, bw, e7, e8, e9, fa, fb, bx, fc, p, fd, fe int32
	var ff, fg, fh, fi, au, fj, fk, fl, P, av, Q, fm, fn, fo, fp, fq int32
	var fr, fs, aw, ft, by, fu, fv, fw, bz, fx, fy, bA, fz, fA, fB, fC int32
	var fD, fE, ax, fF, fG, fH, bB, fI, ay, fJ, fK, fL, R, fM, fN, fO int32
	var fP, fQ, fR, az, fS, fT, fU, aA, aB, S, fV, fW, fX, fY, fZ, f0 int32
	var f1, aC, f2, bC, f3, f4, T, f5, bD, f6, f7, bE, bF, f8, f9, ga int32
	var gb, gc, gd, aD, ge, gf, gg, bG, gh, x, gi, gj, gk, gl, gm, gn int32
	var gp, gq, U, gr, gs, gt, gu, gv, gw, gx, aE, gy, bH, bI, gz, gA int32
	var V, gB, gC, bJ, gD, bK, gE, bL, bM, gF, gG, gH, gI, gJ, bN, gK int32
	var gL, gM, gN, gO, bO, gP, q, gQ, gR, gS, gT, gU, gV, aF, gW, gX int32
	var gY, W, aG, X, gZ, g0, g1, g2, g3, g4, g5, aH, g6, bP, g7, g8 int32
	var g9, bQ, ha, hb, bR, hc, hd, he, hf, hg, hh, aI, hi, hj, hk, bS int32
	var hl, aJ, hm, hn, ho, y, hp, hq, hr, hs, ht, hu, aK, hv, hw, hx int32
	var aL, aM, Y, hy, hz, hA, hB, hC, hD, hE, aN, hF, bT, hG, hH, Z int32
	var hI, bU, hJ, hK, bV, bW, hL, hM, hN, hO, hP, hQ, aO, hR, hS, hT int32
	var bX, hU, aa, hV, hW, hX, hY, hZ, h0, h1, h2, ab, h3, h4, h5, h6 int32
	var h7, h8, h9, aP, ia, bY, bZ, ib, ic, ac, id, ie, b0, ig, b1, ih int32
	var b2, b3, ii, ij, ik, il, im, b4, in, io, ip, iq, ir, b5, is, aQ int32
	var it, iu, iv, iw, ix, iy, aR, iz, iA, iB, ad, aS, aT, iC, iD, iE int32
	var iF, iG, iH, iI, aU, iJ, b6, iK, iL, iM, b7, iN, iO, b8, iP, iQ int32
	var iR, iS, iT, iU, aV, iV, iW, iX, iY, f, g, h, i, j, k, iZ int32
	var i0, i1, i2, i3, i4, z, i5, i6, i7 int32
	var aW int64
	_, _, _ = fw, g9, iM
	r = 0
	b9 = m.G1
	if b9 == 2 {
		goto y
	}
	o = r
	s = r
	A = r
	n = r
	ae = r
z:
	cj = m.G1
	if cj == 2 {
		goto A
	}
	d = r
B:
	cq = m.G1
	aX = 0
	if base.B2i32(cq == aX)|base.B2i32(d == aX) != 0 {
		goto C
	}
	c = ae
D:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	ak = A
F:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	e = ak
H:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	H = s
J:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	l = H
L:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	J = o
N:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
	w = J
P:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 7) != 0 {
		goto Q
	}
	p = n
R:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 8) != 0 {
		goto S
	}
	ay = w
T:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 9) != 0 {
		goto U
	}
	R = ay
V:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 10) != 0 {
		goto W
	}
	x = R
X:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 11) != 0 {
		goto Y
	}
	q = p
Z:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(d == 12) != 0 {
		goto aa
	}
	aJ = x
ab:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(d == 13) != 0 {
		goto ac
	}
	y = aJ
ad:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 14) != 0 {
		goto ae
	}
	aa = e
af:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 15) != 0 {
		goto ag
	}
	aQ = l
ah:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 16) != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
y:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = ce
	s = ci
	A = ch
	n = cg
	ae = cf
	goto z
a:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = k
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = i
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 20
	m.StepsLeft = b
	return
A:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	d = cp
	goto B
C:
	m.StepsLeft = b - 1
	cr = Fn9860(m, 16910595, 8)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = o
		g = s
		h = A
		i = n
		j = ae
		k = 0
		goto a
	}
	c = cr
	goto D
E:
	B = 0
	cu = m.G1
	if cu == 2 {
		goto ak
	}
	v = 16787299
	aY = B
	aZ = B
	a0 = B
al:
	cD = m.G1
	if cD == 2 {
		goto am
	}
	af = B
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	ag = aY
	ah = aZ
	ai = a0
ap:
	cN = m.G1
	a1 = 0
	if base.B2i32(cN == a1)|base.B2i32(af == a1) != 0 {
		goto aq
	}
	D = v
ar:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(af == 1) != 0 {
		goto as
	}
	a3 = D
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = 1
	c3 = m.G1
	if c3 == a7 {
		f = o
		g = s
		h = A
		i = n
		j = c
		k = a7
		goto a
	}
	ak = a6
	goto F
ak:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = cz
	aY = cC
	aZ = cA
	a0 = cB
	goto al
d:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a5
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	a6 = 0
	goto c
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	af = cJ
	goto an
ao:
	cL = m.G0
	t = cL - 32
	m.G0 = t
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aW
	m.StepsLeft = b - 1
	cM = Fn12576(m, v)
	a = m.M
	b = m.StepsLeft
	ag = t
	ah = t + 8
	ai = cM
	goto ap
aq:
	a2 = 0
	m.StepsLeft = b - 1
	cO = Fn9401(m, ah, v, ai, a2)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		a4 = v
		a5 = a2
		goto d
	}
	D = cO
	goto ar
as:
	aj = 1
	m.StepsLeft = b - 1
	cR = Fn7128(m, D, aj)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == aj {
		a4 = D
		a5 = aj
		goto d
	}
	a3 = cR
	goto at
au:
	m.G0 = ag + 32
	a6 = a3
	goto c
G:
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	F = 16787306
aw:
	dc = m.G1
	if dc == 2 {
		goto ax
	}
	al = 0
ay:
	dj = m.G1
	a8 = 0
	if base.B2i32(dj == a8)|base.B2i32(al == a8) != 0 {
		goto az
	}
	G = F
aA:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(al == 1) != 0 {
		goto aB
	}
	ba = G
aC:
	dp = m.G1
	if dp == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		f = o
		g = s
		h = ak
		i = n
		j = c
		k = 2
		goto a
	}
	e = be
	goto H
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	F = db
	goto aw
f:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bc
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bd
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bd
	be = 0
	goto e
ax:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	al = di
	goto ay
az:
	m.StepsLeft = b - 1
	dk = Fn9414(m, F)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		bb = F
		bc = 0
		goto f
	}
	G = dk
	goto aA
aB:
	m.StepsLeft = b - 1
	dn = Fn10469(m, G)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	do = m.G1
	if do == a9 {
		bb = G
		bc = a9
		goto f
	}
	ba = dn
	goto aC
aD:
	be = ba
	goto e
I:
	m.StepsLeft = b - 1
	dC = Fn9860(m, 16874547, 4)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = o
		g = s
		h = e
		i = n
		j = c
		k = 3
		goto a
	}
	H = dC
	goto J
K:
	dF = m.G1
	if dF == 2 {
		goto aE
	}
	I = e
	am = H
aF:
	dM = m.G1
	dN = m.G1
	if dN == 2 {
		goto aG
	}
	bg = 0
aH:
	if base.B2i32(dM == 0)|base.B2i32(bg == 0) != 0 {
		goto aI
	}
	bi = I
aJ:
	dW = m.G1
	if dW == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d6 = m.G1
	if d6 == 1 {
		f = o
		g = H
		h = e
		i = n
		j = c
		k = 4
		goto a
	}
	l = bk
	goto L
aE:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bf)))
	dL = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	I = dK
	am = dL
	goto aF
aL:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = an
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = I
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = am
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bk = 0
	goto g
aG:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bg = dT
	goto aH
aI:
	an = 0
	bh = 1
	m.StepsLeft = b - 1
	dU = Fn10614(m, I, am, an, bh, an)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == bh {
		goto aL
	}
	bi = dU
	goto aJ
aK:
	bk = bi
	goto g
M:
	m.StepsLeft = b - 1
	d8 = Fn9860(m, 16947717, 6)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = o
		g = l
		h = e
		i = n
		j = c
		k = 5
		goto a
	}
	J = d8
	goto N
O:
	eb = m.G1
	if eb == 2 {
		goto aM
	}
	ap = e
	aq = J
	K = l
aN:
	ej = m.G1
	if ej == 2 {
		goto aO
	}
	ar = 0
aP:
	eq = m.G1
	bl = 0
	if base.B2i32(eq == bl)|base.B2i32(ar == bl) != 0 {
		goto aQ
	}
	L = K
aR:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(ar == 1) != 0 {
		goto aS
	}
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eF = m.G1
	if eF == 1 {
		f = J
		g = l
		h = e
		i = n
		j = c
		k = 6
		goto a
	}
	w = bp
	goto P
aM:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ao)))
	eh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = eg
	aq = eh
	K = ei
	goto aN
i:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bo
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bn
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	bp = 0
	goto h
aO:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	ar = ep
	goto aP
aQ:
	m.StepsLeft = b - 1
	er = Fn4314(m, ap, aq, K)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bn = K
		bo = 0
		goto i
	}
	L = er
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10974(m, L)
	a = m.M
	b = m.StepsLeft
	bm = 1
	eu = m.G1
	if eu == bm {
		bn = L
		bo = bm
		goto i
	}
	goto aT
aU:
	bp = L
	goto h
Q:
	eH = m.G1
	if eH == 2 {
		goto aV
	}
	N = 17350672
aW:
	eO = m.G1
	if eO == 2 {
		goto aX
	}
	at = 0
aY:
	eV = m.G1
	bq = 0
	if base.B2i32(eV == bq)|base.B2i32(at == bq) != 0 {
		goto aZ
	}
	O = N
a0:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(at == 1) != 0 {
		goto a1
	}
	bt = O
a2:
	e1 = m.G1
	if e1 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fc = m.G1
	if fc == 1 {
		f = w
		g = l
		h = e
		i = n
		j = c
		k = 7
		goto a
	}
	p = bx
	goto R
aV:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	N = eN
	goto aW
k:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bv
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + bw
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bu
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bw
	bx = 0
	goto j
aX:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	at = eU
	goto aY
aZ:
	br = 0
	m.StepsLeft = b - 1
	eW = Fn5529(m, br, N, 17223064)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bu = N
		bv = br
		goto k
	}
	O = eW
	goto a0
a1:
	m.StepsLeft = b - 1
	eZ = Fn7517(m, O)
	a = m.M
	b = m.StepsLeft
	bs = 1
	e0 = m.G1
	if e0 == bs {
		bu = O
		bv = bs
		goto k
	}
	bt = eZ
	goto a2
a3:
	bx = bt
	goto j
S:
	fe = m.G1
	if fe == 2 {
		goto a4
	}
	P = w
	av = c
	Q = p
a5:
	fm = m.G1
	if fm == 2 {
		goto a6
	}
	aw = 0
a7:
	ft = m.G1
	by = 0
	if base.B2i32(ft == by)|base.B2i32(aw == by) != 0 {
		goto a8
	}
a9:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aw == 1) != 0 {
		goto ba
	}
bb:
	fy = m.G1
	if fy == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fI = m.G1
	if fI == 1 {
		f = w
		g = l
		h = e
		i = p
		j = c
		k = 8
		goto a
	}
	ay = bB
	goto T
a4:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(au)))
	fk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(au)+8))
	P = fj
	av = fk
	Q = fl
	goto a5
m:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bA
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = P
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = Q
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	bB = 0
	goto l
a6:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	aw = fs
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn10561(m, P)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		bA = 0
		goto m
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	fw = Fn10565(m, P, av, Q)
	a = m.M
	b = m.StepsLeft
	bz = 1
	fx = m.G1
	if fx == bz {
		bA = bz
		goto m
	}
	goto bb
bc:
	bB = Q
	goto l
U:
	m.StepsLeft = b - 1
	fK = Fn9860(m, 16948460, 6)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = ay
		g = l
		h = e
		i = p
		j = c
		k = 9
		goto a
	}
	R = fK
	goto V
W:
	fN = m.G1
	if fN == 2 {
		goto bd
	}
	aA = e
	aB = R
	S = l
be:
	fV = m.G1
	if fV == 2 {
		goto bf
	}
	aC = 0
bg:
	f2 = m.G1
	bC = 0
	if base.B2i32(f2 == bC)|base.B2i32(aC == bC) != 0 {
		goto bh
	}
	T = S
bi:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(aC == 1) != 0 {
		goto bj
	}
bk:
	f7 = m.G1
	if f7 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gh = m.G1
	if gh == 1 {
		f = R
		g = l
		h = e
		i = p
		j = c
		k = 10
		goto a
	}
	x = bG
	goto X
bd:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(az)))
	fT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = fS
	aB = fT
	S = fU
	goto be
o:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = bF
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bE
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	bG = 0
	goto n
bf:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	aC = f1
	goto bg
bh:
	m.StepsLeft = b - 1
	f3 = Fn4314(m, aA, aB, S)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		bE = S
		bF = 0
		goto o
	}
	T = f3
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn10974(m, T)
	a = m.M
	b = m.StepsLeft
	bD = 1
	f6 = m.G1
	if f6 == bD {
		bE = T
		bF = bD
		goto o
	}
	goto bk
bl:
	bG = T
	goto n
Y:
	gj = m.G1
	if gj == 2 {
		goto bm
	}
	U = 17350700
bn:
	gr = m.G1
	if gr == 2 {
		goto bo
	}
	aE = 0
bp:
	gy = m.G1
	bH = 0
	if base.B2i32(gy == bH)|base.B2i32(aE == bH) != 0 {
		goto bq
	}
	V = U
br:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(aE == 1) != 0 {
		goto bs
	}
	bK = V
bt:
	gE = m.G1
	if gE == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gP = m.G1
	if gP == 1 {
		f = x
		g = l
		h = e
		i = p
		j = c
		k = 11
		goto a
	}
	q = bO
	goto Z
bm:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	U = gq
	goto bn
q:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bM
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + bN
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = bL
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + bN
	bO = 0
	goto p
bo:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	aE = gx
	goto bp
bq:
	bI = 0
	m.StepsLeft = b - 1
	gz = Fn5529(m, bI, U, 17223064)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		bL = U
		bM = bI
		goto q
	}
	V = gz
	goto br
bs:
	m.StepsLeft = b - 1
	gC = Fn7517(m, V)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	gD = m.G1
	if gD == bJ {
		bL = V
		bM = bJ
		goto q
	}
	bK = gC
	goto bt
bu:
	bO = bK
	goto p
aa:
	gR = m.G1
	if gR == 2 {
		goto bv
	}
	W = x
	aG = c
	X = q
bw:
	gZ = m.G1
	if gZ == 2 {
		goto bx
	}
	aH = 0
by:
	g6 = m.G1
	bP = 0
	if base.B2i32(g6 == bP)|base.B2i32(aH == bP) != 0 {
		goto bz
	}
bA:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(aH == 1) != 0 {
		goto bB
	}
bC:
	hb = m.G1
	if hb == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hl = m.G1
	if hl == 1 {
		f = x
		g = l
		h = e
		i = q
		j = c
		k = 12
		goto a
	}
	aJ = bS
	goto ab
bv:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(aF)))
	gX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	W = gW
	aG = gX
	X = gY
	goto bw
s:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = bR
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = X
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	bS = 0
	goto r
bx:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	aH = g5
	goto by
bz:
	m.StepsLeft = b - 1
	Fn10561(m, W)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		bR = 0
		goto s
	}
	goto bA
bB:
	m.StepsLeft = b - 1
	g9 = Fn10565(m, W, aG, X)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ha = m.G1
	if ha == bQ {
		bR = bQ
		goto s
	}
	goto bC
bD:
	bS = X
	goto r
ac:
	m.StepsLeft = b - 1
	hn = Fn9860(m, 16949950, 6)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = aJ
		g = l
		h = e
		i = q
		j = c
		k = 13
		goto a
	}
	y = hn
	goto ad
ae:
	hq = m.G1
	if hq == 2 {
		goto bE
	}
	aL = e
	aM = y
	Y = l
bF:
	hy = m.G1
	if hy == 2 {
		goto bG
	}
	aN = 0
bH:
	hF = m.G1
	bT = 0
	if base.B2i32(hF == bT)|base.B2i32(aN == bT) != 0 {
		goto bI
	}
	Z = Y
bJ:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(aN == 1) != 0 {
		goto bK
	}
bL:
	hK = m.G1
	if hK == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hU = m.G1
	if hU == 1 {
		f = y
		g = l
		h = e
		i = q
		j = c
		k = 14
		goto a
	}
	aa = bX
	goto af
bE:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(aK)))
	hw = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = hv
	aM = hw
	Y = hx
	goto bF
u:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = bW
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bV
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	bX = 0
	goto t
bG:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	aN = hE
	goto bH
bI:
	m.StepsLeft = b - 1
	hG = Fn4314(m, aL, aM, Y)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		bV = Y
		bW = 0
		goto u
	}
	Z = hG
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn10974(m, Z)
	a = m.M
	b = m.StepsLeft
	bU = 1
	hJ = m.G1
	if hJ == bU {
		bV = Z
		bW = bU
		goto u
	}
	goto bL
bM:
	bX = Z
	goto t
ag:
	hW = m.G1
	if hW == 2 {
		goto bN
	}
	ab = 17350728
bO:
	h3 = m.G1
	if h3 == 2 {
		goto bP
	}
	aP = 0
bQ:
	ia = m.G1
	bY = 0
	if base.B2i32(ia == bY)|base.B2i32(aP == bY) != 0 {
		goto bR
	}
	ac = ab
bS:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(aP == 1) != 0 {
		goto bT
	}
	b1 = ac
bU:
	ih = m.G1
	if ih == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	is = m.G1
	if is == 1 {
		f = y
		g = l
		h = aa
		i = q
		j = c
		k = 15
		goto a
	}
	aQ = b5
	goto ah
bN:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ab = h2
	goto bO
w:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = b3
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + b4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = b2
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + b4
	b5 = 0
	goto v
bP:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	aP = h9
	goto bQ
bR:
	bZ = 0
	m.StepsLeft = b - 1
	ib = Fn5529(m, bZ, ab, 17223064)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		b2 = ab
		b3 = bZ
		goto w
	}
	ac = ib
	goto bS
bT:
	m.StepsLeft = b - 1
	ie = Fn7517(m, ac)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	ig = m.G1
	if ig == b0 {
		b2 = ac
		b3 = b0
		goto w
	}
	b1 = ie
	goto bU
bV:
	b5 = b1
	goto v
ai:
	iu = m.G1
	if iu == 2 {
		goto bW
	}
	ad = aa
	aS = c
	aT = aQ
bX:
	iC = m.G1
	if iC == 2 {
		goto bY
	}
	aU = 0
bZ:
	iJ = m.G1
	b6 = 0
	if base.B2i32(iJ == b6)|base.B2i32(aU == b6) != 0 {
		goto b0
	}
b1:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(aU == 1) != 0 {
		goto b2
	}
b3:
	iO = m.G1
	if iO == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	iY = m.G1
	if iY == 1 {
		f = y
		g = aQ
		h = aa
		i = q
		j = c
		k = 16
		goto a
	}
	goto aj
bW:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 12
	iy = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(aR)))
	iA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ad = iz
	aS = iA
	aT = iB
	goto bX
x:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = b8
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ad
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aT
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 12
	goto b
bY:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	aU = iI
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn10561(m, ad)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		b8 = 0
		goto x
	}
	goto b1
b2:
	m.StepsLeft = b - 1
	iM = Fn10565(m, ad, aS, aT)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	iN = m.G1
	if iN == b7 {
		b8 = b7
		goto x
	}
	goto b3
	goto b
}
func Fn1507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bh, bi, bj, bk, bl, g, bm, bn, bo, bp, bq, br, bs, d, e int32
	var J, aJ, z, A, aK, bt, bu, bv, bw, bx, by, bz, h, bA, aL, aM int32
	var ah, K, bB, aN, L, bC, bD, bE, bF, bG, N, bH, bI, bJ, bK, f int32
	var l, B, aO, bL, bM, bN, bO, bP, bQ, bR, ai, bS, n, bT, bU, aP int32
	var aQ, aR, O, P, bV, aj, aS, bW, aT, bX, bY, bZ, aU, b0, aV, Q int32
	var R, b1, b2, ak, b3, aW, b4, b5, aX, aY, aZ, a0, b6, b7, b8, b9 int32
	var ca, cb, S, cc, cd, ce, a1, cf, c, cg, ch, C, ci, cj, o, i int32
	var D, ck, T, a2, al, U, am, cl, cm, a3, cn, a4, V, W, p, co int32
	var cp, cq, j, cr, X, cs, Y, ct, Z, cu, an, a5, cv, cw, a6, ao int32
	var ap, a7, cx, cy, E, aq, F, ar, aa, a8, cz, cA, a9, ab, ac, ad int32
	var as, cB, cC, cD, ba, G, q, H, I, cE, bb, at, au, av, aw, ax int32
	var cF, cG, ae, cH, cI, cJ, af, ay, az, aA, aB, aC, cK, bc, cL, cM int32
	var cN, cO, cP, aD, cQ, cR, cS, ag, aE, aF, cT, cU, cV, cW, cX, cY int32
	var cZ, aG, c0, bd, c1, c2, aH, c3, be, c4, c5, bf, bg, c6, c7, c8 int32
	var c9, da, db, aI, dc, dd, de, df, dg, r, s, t, u, v, w, x int32
	var dh, di, dj, dk, dl, dm, k, dn, do, dp int32
	y = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	d = l0
	e = l1
	J = l2
	aJ = y
	z = y
	A = y
	aK = y
j:
	bt = m.G1
	if bt == 2 {
		goto k
	}
	h = y
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	ah = aJ
	K = aK
n:
	bB = m.G1
	aN = 0
	if base.B2i32(bB == aN)|base.B2i32(h == aN) != 0 {
		goto o
	}
	c = J
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	C = ah
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	o = C
	i = z
	D = A
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	U = d
	am = e
v:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	a4 = D
x:
	V = U
	W = am
	p = a4
d:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	j = o
z:
	cr = m.G1
	if cr != 0 {
		goto A
	}
	X = base.B2i32(0 <= j)
B:
	cs = m.G1
	if cs == 0 {
		goto C
	}
	ab = X
	ac = W
	ad = c
	as = i
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	ba = ac
F:
	G = ab
	q = ba
	H = ad
	I = as
b:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	bb = G
	at = q
	au = H
	av = j
	aw = I
	ax = p
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	ae = bb
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	af = ae
	ay = at
	az = au
	aA = av
	aB = aw
	aC = ax
e:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
O:
	dg = m.G1
	if dg == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 28
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	br = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bm
	e = bs
	J = bn
	aJ = bo
	z = bp
	A = bq
	aK = br
	goto j
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = x
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = K
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 28
	m.StepsLeft = b
	return 0
k:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto l
m:
	aL = m.G0
	aM = aL - 16
	m.G0 = aM
	ah = aL
	K = aM
	goto n
o:
	L = 0
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	f = J
	l = 17353820
	B = L
	aO = L
R:
	bL = m.G1
	if bL == 2 {
		goto S
	}
	ai = L
T:
	bS = m.G1
	if bS != 0 {
		goto U
	}
	n = base.B2i32(f == 0)
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	aR = L
	O = B
	P = n
X:
	bV = m.G1
	if bV == 0 {
		goto Y
	}
Z:
	bW = m.G1
	aT = 0
	if base.B2i32(bW == aT)|base.B2i32(ai == aT) != 0 {
		goto aa
	}
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	Q = O
	R = P
c:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	ak = l
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(ai == 1) != 0 {
		goto ah
	}
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		r = d
		s = e
		t = J
		u = ah
		v = z
		w = A
		x = 0
		goto a
	}
	c = a1
	goto p
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	bI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f = bH
	l = bI
	B = bK
	aO = bJ
	goto R
g:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = a0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aY
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	a1 = 0
	goto f
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ai = bR
	goto T
U:
	n = aO
	goto V
W:
	if n != 0 {
		Q = B
		R = n
		goto c
	}
	if f&3 != 0 {
		Q = B
		R = n
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU&31 != 12 {
		Q = B
		R = n
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aQ = aP & -2
	aR = aQ
	O = aP
	P = aQ
	goto X
Y:
	aj = aR
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == aj {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aS != 0 {
		aj = aS
		goto ak
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4999(m, P, l)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aX = l
		aY = O
		aZ = P
		a0 = 0
		goto g
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aU = f + 20
	if O&1 != 0 {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = b0
am:
	a1 = aV
	goto f
al:
	aV = aU
	goto am
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = b2
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5000(m, f, ak)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b4 = m.G1
	if b4 == aW {
		aX = ak
		aY = Q
		aZ = R
		a0 = aW
		goto g
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = base.B2i32(ch == 2)
	goto r
s:
	if C != 0 {
		bb = d
		at = e
		au = c
		av = C
		aw = z
		ax = A
		goto H
	}
	if d <= 0 {
		af = d
		ay = e
		az = c
		aA = C
		aB = z
		aC = A
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	o = cj
	i = base.B2i32(d == 1)
	D = 10
	goto t
u:
	if i != 0 {
		V = d
		W = e
		p = D
		goto d
	}
	if d != 2 {
		af = d
		ay = e
		az = c
		aA = o
		aB = i
		aC = D
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = 0
	al = base.B2i32(T&1 == a2)
	if al != a2 {
		U = T
		am = al
		goto v
	}
	V = T
	W = al
	p = T >> 1
	goto d
w:
	m.StepsLeft = b - 1
	cm = Fn7322(m, U)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cn = m.G1
	if cn == a3 {
		r = U
		s = am
		t = c
		u = o
		v = i
		w = D
		x = a3
		goto a
	}
	a4 = cm
	goto x
y:
	m.StepsLeft = b - 1
	cp = Fn1520(m, c, o)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		r = V
		s = W
		t = c
		u = o
		v = i
		w = p
		x = 2
		goto a
	}
	j = cp
	goto z
A:
	X = V
	goto B
C:
	if X == 0 {
		goto an
	}
	Y = 2
	ct = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(ct+j<<(uint(Y)%32))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cu == 1 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = a6 + Z
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if a7 < ao {
		G = ao
		q = Y
		H = c
		I = ap
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+j<<2)))
	E = ao
	aq = a7
	F = ap
	ar = a6 + cy
ap:
	if ar < aq {
		goto aq
	}
	aa = aq
ar:
	if aa == E {
		G = E
		q = Y
		H = aa
		I = F
		goto b
	}
	a8 = F + 16
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if cz&32 != 0 {
		goto as
	}
	a9 = a8
at:
	ab = a9 + E
	ac = K + 12
	ad = aa - E
	as = F
	goto D
an:
	G = X
	q = 2
	H = c
	I = i
	goto b
ao:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if a5 < Z {
		G = Z
		q = Y
		H = c
		I = an
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+j<<2)))
	E = Z
	aq = a5
	F = an
	ar = cw
	goto ap
aq:
	aa = ar
	goto ar
as:
	cA = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cA
	goto at
E:
	m.StepsLeft = b - 1
	cC = Fn4131(m, ab, ad, ac, 0, p, 7)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		r = ab
		s = ac
		t = ad
		u = j
		v = as
		w = p
		x = 3
		goto a
	}
	ba = cC
	goto F
G:
	m.G0 = K + 16
	m.StepsLeft = b
	return q
I:
	cG = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = cG
	goto J
K:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16797776, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		r = ae
		s = at
		t = au
		u = av
		v = aw
		w = ax
		x = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bc = 2
	cL = m.G1
	if cL == bc {
		goto au
	}
	ag = af
	aE = 1
	aF = bc
av:
	cT = m.G1
	if cT == 2 {
		goto aw
	}
	aG = 0
ax:
	c0 = m.G1
	bd = 0
	if base.B2i32(c0 == bd)|base.B2i32(aG == bd) != 0 {
		goto ay
	}
	aH = ag
az:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(aG == 1) != 0 {
		goto aA
	}
aB:
	c5 = m.G1
	if c5 == 0 {
		goto aC
	}
aD:
	df = m.G1
	if df == 1 {
		r = af
		s = ay
		t = az
		u = aA
		v = aB
		w = aC
		x = 5
		goto a
	}
	goto O
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	cR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ag = cQ
	aE = cR
	aF = cS
	goto av
h:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bg
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bf
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	goto aD
aw:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aG = cZ
	goto ax
ay:
	m.StepsLeft = b - 1
	c1 = Fn10703(m, ag, aE, aF)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		bf = ag
		bg = 0
		goto h
	}
	aH = c1
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5130(m, aH)
	a = m.M
	b = m.StepsLeft
	be = 1
	c4 = m.G1
	if c4 == be {
		bf = aH
		bg = be
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1753(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bc, bd, be, bf, bg, s, bh, bi, bj, bk, bl, bm, c, K, z int32
	var ax, ay, A, bn, bo, bp, bq, br, bs, bt, d, bu, bv, az, t, e int32
	var bw, bx, aA, aB, Z, B, j, by, L, aa, ab, bz, aC, bA, bB, C int32
	var bC, aD, bD, N, bE, f, O, bF, ac, bG, bH, bI, bJ, bK, aE, bL int32
	var bM, P, aF, bN, bO, bP, bQ, bR, bS, bT, aG, bU, aH, q, aI, bV int32
	var bW, bX, aJ, bY, bZ, ad, b0, aK, b1, b2, b3, b4, b5, b6, b7, aL int32
	var b8, b9, ca, aM, aN, cb, ae, cc, cd, ce, Q, u, cf, af, cg, ch int32
	var ci, cj, ck, aO, cl, cm, R, aP, cn, co, cp, cq, cr, cs, ct, aQ int32
	var cu, aR, r, aS, cv, cw, cx, aT, cy, cz, ag, cA, aU, cB, cC, cD int32
	var cE, cF, cG, cH, aV, cI, cJ, cK, aW, cL, aX, cM, ah, aY, cN, cO int32
	var aZ, cP, S, D, cQ, ai, cR, cS, cT, cU, cV, E, cW, cX, cY, cZ int32
	var c0, g, T, F, a0, a1, c1, c2, c3, c4, c5, c6, c7, a2, c8, aj int32
	var h, c9, da, db, v, dc, U, dd, de, a3, ak, df, dg, dh, a4, al int32
	var V, am, di, a5, dj, dk, a6, dl, a7, i, dm, dn, do, dp, dq, dr int32
	var ds, G, dt, du, dv, an, dw, W, dx, w, H, I, J, dy, dz, dA int32
	var a8, ao, ap, aq, dB, dC, X, dD, dE, dF, a9, ar, as, at, dG, dH int32
	var Y, dI, dJ, dK, au, av, ba, bb, dL, dM, aw, dN, dO, dP, k, l int32
	var n, o, p, dQ, dR, dS, dT, dU, dV, x, dW, dX, dY int32
	y = 0
	bc = m.G1
	if bc == 2 {
		goto i
	}
	c = l0
	K = l1
	z = y
	ax = y
	ay = y
	A = y
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	d = y
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	t = ax
	e = ay
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	Z = z
	B = t
	j = A
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	ab = Z
r:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(d == aC) != 0 {
		goto s
	}
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	C = ab
v:
	bC = m.G1
	if bC == 0 {
		goto w
	}
	f = c
	O = B
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ae = O
z:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	Q = C
	u = ae
B:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aX = Q
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	S = aX
	D = j
F:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	W = S
H:
	dx = m.G1
	if dx == 0 {
		goto I
	}
	w = f
	H = W
	I = u
	J = D
c:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	dA = m.G1
	if dA == 0 {
		goto L
	}
	a8 = w
	ao = H
	ap = I
	aq = J
M:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	X = a8
O:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	dF = m.G1
	if dF == 0 {
		goto R
	}
	a9 = X
	ar = ao
	as = ap
	at = aq
S:
	dG = m.G1
	if dG == 0 {
		goto T
	}
	Y = a9
U:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	dK = m.G1
	if dK == 0 {
		goto X
	}
	au = Y
	av = ar
	ba = as
	bb = at
Y:
	dL = m.G1
	if dL == 0 {
		goto Z
	}
	aw = au
aa:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
ac:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bh
	K = bm
	z = bi
	ax = bj
	ay = bk
	A = bl
	goto j
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = p
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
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
	d = bt
	goto l
m:
	bv = m.G0
	az = bv - 16
	m.G0 = az
	t = base.B2i32(c == 0)
	e = az
	goto n
o:
	if t != 0 {
		w = c
		H = z
		I = t
		J = A
		goto c
	}
	if c&3 != 0 {
		w = c
		H = z
		I = t
		J = A
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		w = c
		H = z
		I = t
		J = A
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = aA & -2
	Z = aB
	B = aB
	j = aA
	goto p
q:
	L = Z
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 19315800 {
		C = L
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if aa != 0 {
		L = aa
		goto ae
	}
	ab = aa
	goto r
s:
	m.StepsLeft = b - 1
	Fn4999(m, B, 19315800)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = c
		l = ab
		n = B
		o = j
		p = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aD = c + 20
	if j&1 == 0 {
		goto af
	}
	N = aD
ag:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bE&1 == 0 {
		a8 = N
		ao = C
		ap = B
		aq = j
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	f = N
	O = e + 8
	goto x
af:
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	N = bD
	goto ag
y:
	ac = 0
	bG = m.G1
	if bG == 2 {
		goto ah
	}
	P = O
	aF = ac
ai:
	bN = m.G1
	if bN == 2 {
		goto aj
	}
	aG = ac
ak:
	bU = m.G1
	if bU == 0 {
		goto al
	}
	q = aF
	aI = ac
am:
	bV = m.G1
	if bV == 0 {
		goto an
	}
ao:
	bX = m.G1
	aJ = 0
	if base.B2i32(bX == aJ)|base.B2i32(aG == aJ) != 0 {
		goto ap
	}
	ad = q
aq:
	b0 = m.G1
	if b0 == 0 {
		goto ar
	}
as:
	aK = ad
at:
	b1 = m.G1
	if b1 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cb = m.G1
	if cb == aN {
		k = f
		l = C
		n = O
		o = j
		p = aN
		goto a
	}
	ae = aM
	goto z
ah:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aE)))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	P = bL
	aF = bM
	goto ai
av:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = P
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	aM = 0
	goto e
aj:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aG = bT
	goto ak
al:
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	q = aH
	aI = base.B2i32(aH == 0)
	goto am
an:
	if aI != 0 {
		goto f
	}
	if q&3 != 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW&31 == 5 {
		aK = q
		goto at
	}
f:
	goto ao
ap:
	m.StepsLeft = b - 1
	bY = Fn7537(m, q, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto av
	}
	ad = bY
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(P))) = ad
	goto as
au:
	aM = aK
	goto e
A:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cd&64 != 0 {
		a9 = f
		ar = C
		as = ae
		at = j
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ce
	Q = e + 12
	u = f + 20
	goto B
C:
	af = 0
	cg = m.G1
	if cg == 2 {
		goto aw
	}
	R = Q
	aP = af
ax:
	cn = m.G1
	if cn == 2 {
		goto ay
	}
	aQ = af
az:
	cu = m.G1
	if cu == 0 {
		goto aA
	}
	r = aP
	aS = af
aB:
	cv = m.G1
	if cv == 0 {
		goto aC
	}
aD:
	cx = m.G1
	aT = 0
	if base.B2i32(cx == aT)|base.B2i32(aQ == aT) != 0 {
		goto aE
	}
	ag = r
aF:
	cA = m.G1
	if cA == 0 {
		goto aG
	}
aH:
	aU = ag
aI:
	cB = m.G1
	if cB == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cL = m.G1
	if cL == 1 {
		k = f
		l = Q
		n = u
		o = j
		p = 2
		goto a
	}
	aX = aW
	goto D
aw:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	R = cl
	aP = cm
	goto ax
aK:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = R
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = r
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aW = 0
	goto g
ay:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aQ = ct
	goto az
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	r = aR
	aS = base.B2i32(aR == 0)
	goto aB
aC:
	if aS != 0 {
		goto h
	}
	if r&3 != 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if cw&31 == 5 {
		aU = r
		goto aI
	}
h:
	goto aD
aE:
	m.StepsLeft = b - 1
	cy = Fn7537(m, r, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aK
	}
	ag = cy
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(R))) = ag
	goto aH
aJ:
	aW = aU
	goto g
E:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = ah + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if cN&32 != 0 {
		goto aL
	}
	aZ = aY
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	S = cP
	D = aZ
	goto F
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cO
	goto aM
G:
	ai = 0
	cR = m.G1
	if cR == 2 {
		goto aN
	}
	g = u
	T = D
	F = S
	a0 = ai
	a1 = ai
aO:
	c1 = m.G1
	if c1 == 2 {
		goto aP
	}
	a2 = ai
aQ:
	c8 = m.G1
	if c8 == 0 {
		goto aR
	}
	aj = a0
	h = a1
aS:
	c9 = m.G1
	if c9 == 0 {
		goto aT
	}
	al = T
	V = aj
	am = h
aU:
	di = m.G1
	a5 = 0
	if base.B2i32(di == a5)|base.B2i32(a2 == a5) != 0 {
		goto aV
	}
	a6 = g
aW:
	dl = m.G1
	if dl == 0 {
		goto aX
	}
	a7 = am
aY:
	i = a7
b:
	dm = m.G1
	if dm == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dw = m.G1
	if dw == 1 {
		k = f
		l = S
		n = u
		o = D
		p = 3
		goto a
	}
	W = an
	goto H
aN:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	cX = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g = cW
	T = c0
	F = cX
	a0 = cY
	a1 = cZ
	goto aO
a0:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = am
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	an = 0
	goto d
aP:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a2 = c7
	goto aQ
aR:
	aj = base.B2i32(g == 0)
	h = -2
	goto aS
aT:
	if aj != 0 {
		i = h
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if da == 0 {
		i = h
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if db == 0 {
		i = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if v == 0 {
		i = h
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if dc != g {
		i = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 31 < uint32(U-16180) {
		i = h
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if dd != 0 {
		goto a1
	}
	de = base.B2i32(U != 16190)
	if U != 16190 {
		a4 = de
		goto a2
	}
a3:
	a3 = -3
	ak = 0
	m.StepsLeft = b - 1
	df = Fn1666(m, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn1666(m, df, T, F)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if dg != dh {
		i = a3
		goto b
	}
	a4 = a3
a2:
	al = T + F
	V = v
	am = a4
	goto aU
a1:
	if U == 16190 {
		goto a3
	}
	i = h
	goto b
aV:
	m.StepsLeft = b - 1
	dj = Fn1696(m, g, al, F)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto a0
	}
	a6 = dj
	goto aW
aX:
	if a6 == 0 {
		*(*int32)(unsafe.Add(a, uint32(V)+16)) = 1
		a7 = 0
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 16210
	an = -4
	goto d
aZ:
	an = i
	goto d
I:
	if W != 0 {
		au = f
		av = W
		ba = u
		bb = D
		goto Y
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return K
J:
	m.StepsLeft = b - 1
	Fn5000(m, w, 16849033)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		k = w
		l = H
		n = I
		o = J
		p = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dC = *(*int32)(unsafe.Add(a, _consts[19]))
	X = dC
	goto O
P:
	m.StepsLeft = b - 1
	Fn4959(m, X, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = X
		l = ao
		n = ap
		o = aq
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dH = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = dH
	goto U
V:
	m.StepsLeft = b - 1
	Fn4959(m, Y, 16802718, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		k = Y
		l = ar
		n = as
		o = at
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dM = *(*int32)(unsafe.Add(a, uint32(au)+44))
	aw = dM
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1806(m, av, aw)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = aw
		l = av
		n = ba
		o = bb
		p = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cn, co, cp, cq, cr, g, cs, ct, cu, cv, cw, cx, cy, cz, q int32
	var P, Q, a3, R, am, an, S, cA, cB, cC, cD, cE, cF, cG, i, cH int32
	var cI, a4, c, cJ, a5, T, cK, cL, cM, cN, cO, ao, cP, cQ, cR, d int32
	var F, a6, cS, cT, cU, cV, cW, cX, cY, G, cZ, r, c0, c1, a7, a8 int32
	var a9, s, t, c2, ap, ba, c3, bb, c4, c5, c6, bc, c7, H, bd, I int32
	var J, c8, be, c9, da, bf, aq, ar, db, dc, U, dd, de, df, bg, bh int32
	var bi, dg, dh, as, di, dj, dk, V, W, X, Y, dl, dm, dn, do, dp int32
	var dq, at, dr, ds, dt, bj, du, e, dv, Z, dw, bk, bl, bm, j, bn int32
	var au, k, l, dx, av, n, aa, dy, bo, bp, bq, aw, ax, dz, ay, dA int32
	var dB, dC, dD, dE, az, dF, dG, dH, f, br, aA, dI, dJ, dK, dL, dM int32
	var dN, dO, aB, dP, dQ, bs, bt, dR, aC, aD, dS, bu, aE, dT, dU, o int32
	var dV, aF, dW, dX, dY, dZ, bv, d0, bw, bx, d1, by, bz, bA, d2, d3 int32
	var d4, d5, d6, d7, aG, d8, d9, ea, aH, bB, eb, aI, ec, aJ, bC, ed int32
	var bD, K, ab, ee, ac, bE, bF, u, aK, aL, ef, bG, eg, eh, ei, ej int32
	var ek, bH, el, em, ad, bI, en, aM, eo, ep, eq, er, es, et, eu, ev int32
	var bJ, ew, ex, aN, ey, bK, ez, eA, aO, eB, eC, eD, eE, eF, eG, bL int32
	var eH, eI, eJ, bM, eK, ae, eL, eM, af, eN, eO, eP, eQ, eR, eS, aP int32
	var eT, eU, eV, ag, aQ, aR, eW, eX, eY, eZ, e0, e1, e2, e3, bN, bO int32
	var e4, e5, bP, e6, e7, e8, e9, fa, fb, fc, aS, fd, fe, ff, bQ, fg int32
	var aT, fh, v, aU, aV, fi, bR, fj, bS, bT, fk, bU, fl, ah, L, ai int32
	var N, fm, fn, fo, fp, fq, bV, bW, bX, aW, aj, bY, bZ, aX, O, aY int32
	var fr, b0, b1, b2, b3, b4, b5, aZ, b6, b7, fs, a0, b8, b9, ca, a1 int32
	var cb, ft, cc, fu, fv, fw, fx, fy, cd, fz, fA, ak, ce, fB, fC, fD int32
	var fE, fF, fG, fH, cf, fI, fJ, al, fK, cg, a2, fL, fM, w, fN, ch int32
	var fO, ci, fP, fQ, fR, fS, fT, fU, cj, fV, fW, fX, ck, fY, cl, cm int32
	var fZ, x, y, z, A, B, C, D, E, f0, f1, f2, f3, f4, f5, h int32
	var f6, f7, f8 int32
	p = 0
	cn = m.G1
	if cn == 2 {
		goto o
	}
	q = l0
	P = l1
	Q = l2
	a3 = p
	R = p
	am = p
	an = p
	S = p
p:
	cA = m.G1
	if cA == 2 {
		goto q
	}
	i = p
r:
	cH = m.G1
	if cH == 0 {
		goto s
	}
	c = a3
t:
	cJ = m.G1
	a5 = 0
	if base.B2i32(cJ == a5)|base.B2i32(i == a5) != 0 {
		goto u
	}
	e = an
v:
	dv = m.G1
	if dv != 0 {
		goto w
	}
	Z = base.B2i32(0 < q)
x:
	dw = m.G1
	if dw == 0 {
		goto y
	}
	bk = am
	bl = S
z:
	bm = q
	j = P
	bn = Z
	au = R
	k = bk
	l = bl
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx == 0 {
		goto B
	}
	n = bm
	aa = bn
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	ax = aa
E:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	aI = n
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
I:
	aJ = aI
	bC = ax
J:
	ed = m.G1
	if ed == 0 {
		goto K
	}
	K = bC
	ab = au
L:
	ee = m.G1
	if ee == 0 {
		goto M
	}
	u = aJ
	aK = K
	aL = ab
N:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
	ae = aK
P:
	eL = m.G1
	if eL == 0 {
		goto Q
	}
	af = aL
R:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	aT = u
T:
	fh = m.G1
	if fh == 0 {
		goto U
	}
V:
	v = aT
	aU = ae
	aV = af
f:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	ah = v
	L = j
	ai = aU
	N = aV
X:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
Z:
	fo = m.G1
	if fo == 0 {
		goto aa
	}
	bZ = ah
	aX = ai
	O = k
	aY = l
ab:
	fr = m.G1
	if fr == 0 {
		goto ac
	}
	b1 = bZ
ad:
	b2 = b1
	b3 = L
	b4 = aX
	b5 = N
	aZ = O
	b6 = aY
ae:
	b7 = 1
	fs = m.G1
	if fs == 0 {
		cm = aZ<<(uint(b7)%32) | b7
		goto af
	}
	a0 = b2
	b8 = b3
	b9 = b4
	ca = b5
	a1 = aZ
	cb = b6
ag:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(i == 5) != 0 {
		goto ah
	}
	cl = a0
ai:
	cm = cl
af:
	fZ = m.G1
	if fZ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 32
	cr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = cs
	P = cz
	Q = ct
	a3 = cu
	R = cv
	am = cw
	an = cx
	S = cy
	goto p
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = E
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 32
	m.StepsLeft = b
	return 0
q:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	i = cG
	goto r
s:
	cI = m.G0
	a4 = cI - 16
	m.G0 = a4
	c = a4
	goto t
u:
	T = 0
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	d = Q
	F = T
	a6 = T
al:
	cS = m.G1
	if cS == 2 {
		goto am
	}
	G = T
an:
	cZ = m.G1
	if cZ != 0 {
		goto ao
	}
	r = base.B2i32(d == 0)
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	a9 = T
	s = F
	t = r
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
at:
	c3 = m.G1
	bb = 0
	if base.B2i32(c3 == bb)|base.B2i32(G == bb) != 0 {
		goto au
	}
av:
	c5 = m.G1
	if c5 == 0 {
		goto aw
	}
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
	I = s
	J = t
c:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(G == 1) != 0 {
		goto az
	}
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	bf = d
	aq = I
	ar = J
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	U = bf
aE:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(G == 2) != 0 {
		goto aF
	}
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	bg = U
	bh = aq
	bi = ar
aI:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	as = bg
aK:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(G == 3) != 0 {
		goto aL
	}
aM:
	dk = m.G1
	if dk == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		x = q
		y = P
		z = Q
		A = R
		B = am
		C = an
		D = S
		E = 0
		goto a
	}
	e = bj
	goto v
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	d = cP
	F = cR
	a6 = cQ
	goto al
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = Y
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(at))) = V
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = W
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bj = 0
	goto g
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	G = cY
	goto an
ao:
	r = a6
	goto ap
aq:
	if r != 0 {
		I = F
		J = r
		goto c
	}
	if d&3 != 0 {
		I = F
		J = r
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1&31 != 12 {
		I = F
		J = r
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = a7 & -2
	a9 = a8
	s = a7
	t = a8
	goto ar
as:
	ap = a9
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 19315888 {
		goto ax
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if ba != 0 {
		ap = ba
		goto aO
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4999(m, t, 19315888)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		V = d
		W = s
		X = t
		Y = 0
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bc = d + 20
	if s&1 == 0 {
		goto aP
	}
	H = bc
aQ:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd&1 == 0 {
		bf = H
		aq = s
		ar = t
		goto aC
	}
	if bd&64 != 0 {
		bg = H
		bh = s
		bi = t
		goto aI
	}
	bj = H
	goto g
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	H = c7
	goto aQ
az:
	m.StepsLeft = b - 1
	Fn5000(m, d, 16879990)
	a = m.M
	b = m.StepsLeft
	be = 1
	c9 = m.G1
	if c9 == be {
		V = d
		W = I
		X = J
		Y = be
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dc = *(*int32)(unsafe.Add(a, _consts[21]))
	U = dc
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4959(m, U, 16849090, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		V = U
		W = aq
		X = ar
		Y = 2
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dh = *(*int32)(unsafe.Add(a, _consts[20]))
	as = dh
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4959(m, as, 16802718, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		V = as
		W = bh
		X = bi
		Y = 3
		goto b
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Z = Q
	goto x
y:
	if Z != 0 {
		bk = 0
		bl = q + 1
		goto z
	}
	b2 = q
	b3 = P
	b4 = Z
	b5 = R
	aZ = 0
	b6 = S
	goto ae
B:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	n = av
	aa = base.B2i32(av == 0)
	goto C
D:
	if aa != 0 {
		aw = aa
		goto h
	}
	bo = n & 3
	if bo != 0 {
		aw = bo
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = base.B2i32(bp&31 == 5)
	if bp&31 == 5 {
		aJ = n
		bC = bq
		goto J
	}
	aw = bq
h:
	ax = aw
	goto E
F:
	ay = 0
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	f = n
	br = ay
	aA = ay
aS:
	dI = m.G1
	if dI == 2 {
		goto aT
	}
	aB = ay
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	aD = br
aW:
	dS = m.G1
	bu = 0
	if base.B2i32(dS == bu)|base.B2i32(aB == bu) != 0 {
		goto aX
	}
	o = aD
aY:
	dV = m.G1
	if dV != 0 {
		goto aZ
	}
	aF = base.B2i32(o == 0)
a0:
	dW = m.G1
	if dW == 0 {
		goto a1
	}
a2:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aB == 1) != 0 {
		goto a3
	}
	bw = o
a4:
	bx = bw
a5:
	d1 = m.G1
	if d1 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = 1
	eb = m.G1
	if eb == bB {
		x = n
		y = j
		z = ax
		A = au
		B = k
		C = e
		D = l
		E = bB
		goto a
	}
	aI = aH
	goto G
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	dG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f = dF
	br = dH
	aA = dG
	goto aS
i:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = f
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bz
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	aH = 0
	goto d
aT:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aB = dO
	goto aU
aV:
	dQ = base.B2i32(f == 0)
	if f == 0 {
		aC = dQ
		goto e
	}
	bs = f & 3
	if bs != 0 {
		aC = bs
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = base.B2i32(bt&31 != 5)
	if bt&31 != 5 {
		aC = dR
		goto e
	}
	aH = f
	goto d
e:
	aD = aC
	goto aW
aX:
	aE = 0
	m.StepsLeft = b - 1
	dT = Fn10737(m, f, 3473, aE, aE)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		by = aD
		bz = aA
		bA = aE
		goto i
	}
	o = dT
	goto aY
aZ:
	aF = aA
	goto a0
a1:
	if aF != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if dX&31 == 5 {
		bx = o
		goto a5
	}
j:
	goto a2
a3:
	m.StepsLeft = b - 1
	dZ = Fn7510(m, f)
	a = m.M
	b = m.StepsLeft
	bv = 1
	d0 = m.G1
	if d0 == bv {
		by = o
		bz = aF
		bA = bv
		goto i
	}
	bw = dZ
	goto a4
a6:
	aH = bx
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	goto I
K:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+136))
	K = bD
	ab = base.B2i32(bD == 0)
	goto L
M:
	if ab != 0 {
		v = aJ
		aU = K
		aV = ab
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[22]))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = base.B2i32(K == ac)
	if K == ac {
		v = bE
		aU = bF
		aV = ac
		goto f
	}
	u = bE
	aK = bF
	aL = ac
	goto N
O:
	bG = 0
	eg = m.G1
	if eg == 2 {
		goto a7
	}
	ad = u
	bI = bG
a8:
	en = m.G1
	if en != 0 {
		goto a9
	}
	aM = 0
ba:
	eo = m.G1
	ep = m.G1
	if ep == 2 {
		goto bb
	}
	bJ = bG
bc:
	if base.B2i32(eo == 0)|base.B2i32(bJ == 0) != 0 {
		goto bd
	}
	aN = ad
be:
	ey = m.G1
	if ey == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eK = m.G1
	if eK == 1 {
		x = u
		y = j
		z = aK
		A = aL
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	ae = bM
	goto P
bg:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aM
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	bM = 0
	goto k
a7:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bH)))
	em = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ad = el
	bI = em
	goto a8
a9:
	aM = bI
	goto ba
bb:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bJ = ev
	goto bc
bd:
	m.StepsLeft = b - 1
	ew = Fn4484(m, ad)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bg
	}
	aN = ew
	goto be
bf:
	if aN < 0 {
		aO = aM
		goto l
	}
	bK = aN & 16777215
	ez = *(*int32)(unsafe.Add(a, _consts[23]))
	if ez <= bK {
		aO = 0
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[24])))
	aO = eA
l:
	bM = aO
	goto k
Q:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+136))
	af = eM
	goto R
S:
	eO = m.G1
	if eO == 2 {
		goto bh
	}
	ag = u
	aQ = ae
	aR = af
bi:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bj
	}
	bN = 0
bk:
	if base.B2i32(eW == 0)|base.B2i32(bN == 0) != 0 {
		goto bl
	}
	bP = ag
bm:
	e6 = m.G1
	if e6 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fg = m.G1
	if fg == 1 {
		x = u
		y = j
		z = ae
		A = af
		B = k
		C = e
		D = l
		E = 3
		goto a
	}
	aT = bQ
	goto T
bh:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ag = eT
	aQ = eU
	aR = eV
	goto bi
bo:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bO
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ag
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	bQ = 0
	goto m
bj:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bN = e3
	goto bk
bl:
	bO = 0
	m.StepsLeft = b - 1
	e4 = Fn9424(m, ag, aQ, aR, bO, 2)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bo
	}
	bP = e4
	goto bm
bn:
	bQ = bP
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	goto V
W:
	bR = v + 16
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bS = 0
	bT = base.B2i32(fj&32 == bS)
	if bT == bS {
		goto bp
	}
	bU = bR
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ah = fl
	L = j + 4
	ai = bU
	N = bT
	goto X
bp:
	fk = *(*int32)(unsafe.Add(a, uint32(bR)))
	bU = fk
	goto bq
Y:
	m.StepsLeft = b - 1
	Fn1830(m, e, ai, ah)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		x = ah
		y = L
		z = ai
		A = N
		B = k
		C = e
		D = l
		E = 4
		goto a
	}
	goto Z
aa:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	bV = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = fq + k
	aW = 1
	aj = l - aW
	bY = base.B2i32(uint32(aW) < uint32(aj))
	if uint32(aW) < uint32(aj) {
		bm = bY
		j = L
		bn = bW
		au = N
		k = bX
		l = aj
		goto A
	}
	bZ = bY
	aX = bW
	O = bX
	aY = aj
	goto ab
ac:
	b0 = base.B2i32(1073741823 < uint32(O))
	if 1073741823 < uint32(O) {
		a0 = b0
		b8 = L
		b9 = aX
		ca = N
		a1 = O
		cb = aY
		goto ag
	}
	b1 = b0
	goto ad
ah:
	cc = 0
	fu = m.G1
	if fu == 2 {
		goto br
	}
	ak = a1
	ce = cc
bs:
	fB = m.G1
	if fB == 2 {
		goto bt
	}
	cf = cc
bu:
	fI = m.G1
	if fI == 0 {
		goto bv
	}
	al = ce
bw:
	fK = m.G1
	cg = 0
	if base.B2i32(fK == cg)|base.B2i32(cf == cg) != 0 {
		goto bx
	}
	w = al
by:
	fN = m.G1
	if fN == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		x = a0
		y = b8
		z = b9
		A = ca
		B = a1
		C = e
		D = cb
		E = 5
		goto a
	}
	cl = ck
	goto ai
br:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 8
	fy = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(cd)))
	fA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ak = fz
	ce = fA
	goto bs
bA:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ak
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = al
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	ck = 0
	goto n
bt:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cf = fH
	goto bu
bv:
	fJ = *(*int32)(unsafe.Add(a, _consts[17]))
	al = fJ
	goto bw
bx:
	a2 = 1
	m.StepsLeft = b - 1
	fL = Fn4097(m, al, a2, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == a2 {
		goto bA
	}
	w = fL
	goto by
bz:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if ch&16384 != 0 {
		goto bB
	}
	fO = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ak
	ci = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ci
	ck = w
	goto n
bB:
	*(*int32)(unsafe.Add(a, uint32(w))) = ch&-16744449 | 32768
	ci = ak
	goto bC
aj:
	m.G0 = c + 16
	m.StepsLeft = b
	return cm
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aQ, aR, aS, aT, aU, n, aV, aW, aX, aY, aZ, a0, k, C, X int32
	var ah, ai, aj, a1, a2, a3, a4, a5, a6, a7, e, a8, a9, ak, al, am int32
	var d, q, r, ba, D, bb, E, F, bc, an, G, bd, be, bf, bg, bh int32
	var H, bi, bj, bk, bl, ao, s, Y, ap, bm, bn, bo, bp, bq, br, bs int32
	var I, c, aq, bt, J, bu, ar, bv, bw, t, bx, by, as, bz, Z, bA int32
	var at, bB, bC, u, bD, au, bE, av, bF, bG, bH, bI, aw, bJ, bK, bL int32
	var aa, bM, bN, K, bO, ax, bP, ab, ac, bQ, bR, bS, bT, bU, bV, L int32
	var bW, bX, bY, N, bZ, v, b0, ay, az, O, P, ad, b1, b2, aA, b3 int32
	var aB, ae, w, x, b4, b5, Q, b6, b7, R, b8, b9, ca, aC, cb, aD int32
	var cc, S, y, z, cd, aE, ce, cf, T, cg, af, f, ch, ci, cj, aF int32
	var aG, aH, aI, aJ, aK, ck, cl, aL, aM, cm, l, o, A, cn, co, cp int32
	var cq, cr, cs, ag, U, V, ct, cu, cv, W, cw, cx, cy, aN, aO, aP int32
	var cz, cA, cB, g, h, i, j, cC, cD, cE, cF, cG, cH, p, cI, cJ int32
	var cK int32
	var cL int64
	B = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	k = l0
	C = l1
	X = l2
	ah = B
	ai = B
	aj = B
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	e = B
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	d = ah
	q = ai
	r = aj
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	E = C
	F = X
n:
	bc = m.G1
	an = 0
	if base.B2i32(bc == an)|base.B2i32(e == an) != 0 {
		goto o
	}
	v = E
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	az = q
r:
	O = v
	P = F
	ad = az
s:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	aB = O
u:
	ae = aB
	w = P
	x = ad
e:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	Q = ae
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	R = Q
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	aC = R
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	S = aC
	y = w
	z = x
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	T = S
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	l = T
	o = y
	A = z
G:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
K:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	ag = l
	U = o
	V = A
f:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	W = ag
O:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	cy = m.G1
	if cy == 0 {
		goto R
	}
S:
	aN = W
	aO = U
	aP = V
T:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
V:
	cB = m.G1
	if cB == 0 {
		goto W
	}
X:
	m.StepsLeft = b
	return
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = aV
	C = a0
	X = aW
	ah = aX
	ai = aY
	aj = aZ
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = j
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = r
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	e = a7
	goto j
k:
	a9 = m.G0
	ak = a9 - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = am
	d = al
	q = am
	r = ak
	goto l
m:
	if C != 0 {
		O = C
		P = X
		ad = q
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = base.B2i32(D == 0)
	if D == 0 {
		ae = D
		w = bb
		x = q
		goto e
	}
	E = D
	F = 0
	goto n
o:
	G = 0
	bd = m.G1
	if bd == 2 {
		goto Y
	}
	ao = E
	s = G
	Y = G
	ap = G
Z:
	bm = m.G1
	if bm == 2 {
		goto aa
	}
	I = G
ab:
	c = ao
	aq = ap
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt != 0 {
		goto ad
	}
	J = base.B2i32(c == Y)
ae:
	bu = m.G1
	if bu == 0 {
		goto af
	}
	t = J
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
	Z = t
ai:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(I == at) != 0 {
		goto aj
	}
	u = Z
ak:
	bD = m.G1
	if u != 0 {
		goto al
	}
	au = 1
am:
	if au != 0 {
		goto an
	}
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	aa = u
aq:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(I == 2) != 0 {
		goto ar
	}
as:
	K = aa
c:
	bO = m.G1
	if bO == 0 {
		goto at
	}
au:
	bP = m.G1
	if bP == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bZ = m.G1
	if bZ == 1 {
		g = E
		h = F
		i = q
		j = 0
		goto a
	}
	v = N
	goto p
Y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = bi
	s = bl
	Y = bj
	ap = bk
	goto Z
d:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ac
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ab
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	N = 0
	goto b
aa:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	I = bs
	goto ab
ad:
	J = aq
	goto ae
af:
	if J != 0 {
		K = J
		goto c
	}
	if s != 0 {
		goto aw
	}
ax:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = bw
	goto ag
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = base.B2i32(ar != s)
	if ar != s {
		K = bv
		goto c
	}
	goto ax
ah:
	switch t {
	case 0, 2:
	default:
		aa = t
		goto aq
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if by&64 != 0 {
		goto ay
	}
	as = base.B2i32(t != 2)
	if as == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
aA:
	Z = as
	goto ai
ay:
	N = 2835
	goto b
az:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bz)
	goto aA
aj:
	m.StepsLeft = b - 1
	bB = Fn2611(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ab = Z
		ac = 0
		goto d
	}
	u = bB
	goto ak
al:
	au = bD
	goto am
an:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(I == 1) != 0 {
		goto aB
	}
aC:
	bG = m.G1
	if bG == 0 {
		goto aD
	}
	goto ao
aB:
	m.StepsLeft = b - 1
	Fn2612(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bF = m.G1
	if bF == av {
		ab = u
		ac = av
		goto d
	}
	goto aC
aD:
	bH = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = bI & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aw)
	K = aw
	goto c
ap:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bL = bK & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bL)
	N = u
	goto b
ar:
	m.StepsLeft = b - 1
	Fn2612(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		ab = aa
		ac = 2
		goto d
	}
	goto as
at:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ax != 0 {
		c = ax
		aq = K
		goto ac
	}
	goto au
av:
	N = 0
	goto b
q:
	ay = base.B2i32(v == 0)
	if v == 0 {
		ae = v
		w = F
		x = ay
		goto e
	}
	az = ay
	goto r
t:
	m.StepsLeft = b - 1
	b2 = Fn2295(m, k, O, P)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b3 = m.G1
	if b3 == aA {
		g = O
		h = P
		i = ad
		j = aA
		goto a
	}
	aB = b2
	goto u
v:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	Q = base.B2i32(b5 != 2)
	goto w
x:
	if Q != 0 {
		aN = Q
		aO = w
		aP = x
		goto T
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	R = b7
	goto y
z:
	m.StepsLeft = b - 1
	b9 = Fn2292(m, R)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		g = R
		h = w
		i = x
		j = 2
		goto a
	}
	aC = b9
	goto A
B:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+220))
	S = aD
	y = r + 12
	z = cc
	goto C
D:
	aE = 1
	m.StepsLeft = b - 1
	ce = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, aE, y, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aE {
		g = S
		h = y
		i = z
		j = 3
		goto a
	}
	T = ce
	goto E
F:
	if T != 0 {
		ag = T
		U = y
		V = z
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ch == 1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = d
	cj = 100
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aF
	aG = aF
aF:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	aI = 16711935
	aJ = base.I32_rotr(aH&aI, int32(8))
	aK = aJ | base.I32_rotr(aH, int32(24))&aI
	if aK != 0 {
		goto aG
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+28))
	aL = cl
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	l = cm
	o = aM
	A = aJ
	goto G
aE:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aG = ci
	goto aF
aG:
	aL = aK
	goto aH
H:
	m.StepsLeft = b - 1
	Fn2227(m, o)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = l
		h = o
		i = A
		j = 4
		goto a
	}
	goto I
J:
	cq = *(*int32)(unsafe.Add(a, uint32(l)+228))
	cL = *(*int64)(unsafe.Add(a, uint32(cq)+16))
	if cL != 0 {
		ag = l
		U = o
		V = A
		goto f
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn2296(m, l)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = l
		h = o
		i = A
		j = 5
		goto a
	}
	goto M
N:
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+64))
	W = cv
	goto O
P:
	m.StepsLeft = b - 1
	Fn2288(m, W)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = W
		h = U
		i = V
		j = 6
		goto a
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	goto S
U:
	m.StepsLeft = b - 1
	Fn2289(m, k)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		g = aN
		h = aO
		i = aP
		j = 7
		goto a
	}
	goto V
W:
	m.G0 = r + 16
	goto X
}
func Fn2625(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, N, O, P, Q, R, n, S, T, U, V, b, d, y, z, W int32
	var X, Y, Z, aa, ab, ac, f, ad, A, ae, h, e, af, ag, ah, ai int32
	var aj, ak, al, l, am, B, an, C, ao, ap, aq, ar, o, as, at, p int32
	var au, av, D, aw, v, ax, ay, az, aA, aB, E, F, G, aC, aD, q int32
	var aE, aF, g, aG, aH, aI, aJ, aK, aL, aM, aN, H, I, aO, aP, aQ int32
	var aR, aS, r, aT, aU, s, aV, aW, aX, w, aY, aZ, a0, a1, a2, J int32
	var K, L, a3, a4, x, a5, a6, i, j, k, a7, a8, a9, ba, bb, bc int32
	var t, bd, be, bf int32
	_, _, _, _ = ay, aA, aZ, a1
	u = 0
	N = m.G1
	if N == 2 {
		goto e
	}
	b = l0
	d = l1
	y = u
	z = u
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	f = u
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	h = y
	e = z
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	l = h
l:
	am = m.G1
	if l != 0 {
		goto m
	}
	B = 1
n:
	if B != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	o = l
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	p = o
t:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	v = p
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	F = v
x:
	G = F
y:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	q = G
A:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	g = q
b:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aI) <= uint32(d) {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aJ) <= uint32(d) {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(d) < uint32(aL) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	m.StepsLeft = c
	return
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = S
	d = V
	y = T
	z = U
	goto f
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = k
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = c
	return
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	f = ac
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	h = base.B2i32(ae&16 == 0)
	e = A
	goto j
k:
	if h != 0 {
		g = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ag) <= uint32(e) {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(ah) <= uint32(e) {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aj)) {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		g = h
		goto b
	}
F:
	al = *(*int32)(unsafe.Add(a, uint32(b)+552))
	l = base.B2i32(al == 0)
	goto l
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	g = h
	goto b
m:
	B = am
	goto n
o:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(f == C) != 0 {
		goto H
	}
I:
	ap = m.G1
	if ap == 0 {
		g = l
		goto b
	}
	goto p
H:
	m.StepsLeft = c - 1
	Fn2165(m, b, e)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		i = b
		j = l
		k = 0
		goto a
	}
	goto I
q:
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	o = base.B2i32(ar == 0)
	goto r
s:
	if o != 0 {
		G = o
		goto y
	}
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	p = at
	goto t
u:
	m.StepsLeft = c - 1
	av = m.T0[p].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	D = 1
	aw = m.G1
	if aw == D {
		i = b
		j = p
		k = D
		goto a
	}
	v = av
	goto v
w:
	ay = 20090600
	az = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = az - v
	aA = 20090636
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	E = aB - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = E
	F = E
	goto x
z:
	aD = *(*int32)(unsafe.Add(a, _consts[26]))
	q = aD
	goto A
B:
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = b
		j = q
		k = 2
		goto a
	}
	goto C
D:
	H = e
J:
	if H != 0 {
		goto K
	}
	I = 1
L:
	if I != 0 {
		goto M
	}
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
	r = b
P:
	aT = m.G1
	if aT == 0 {
		goto Q
	}
	s = r
R:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	w = s
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
	K = w
V:
	L = K
W:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
	x = L
Y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
d:
	m.StepsLeft = c
	return
c:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+552))
	H = base.B2i32(aN == 0)
	goto J
E:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
K:
	I = aG
	goto L
M:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 3) != 0 {
		goto aa
	}
ab:
	aQ = m.G1
	if aQ == 0 {
		goto ac
	}
	goto N
aa:
	m.StepsLeft = c - 1
	Fn2165(m, b, d)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = b
		j = g
		k = 3
		goto a
	}
	goto ab
ac:
	m.StepsLeft = c
	return
O:
	aS = *(*int32)(unsafe.Add(a, _consts[25]))
	r = base.B2i32(aS == 0)
	goto P
Q:
	if r != 0 {
		L = r
		goto W
	}
	aU = *(*int32)(unsafe.Add(a, _consts[27]))
	s = aU
	goto R
S:
	m.StepsLeft = c - 1
	aW = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = s
		j = g
		k = 4
		goto a
	}
	w = aW
	goto T
U:
	aZ = 20090600
	a0 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = a0 - w
	a1 = 20090636
	a2 = *(*int32)(unsafe.Add(a, _consts[29]))
	J = a2 - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = J
	K = J
	goto V
X:
	a4 = *(*int32)(unsafe.Add(a, _consts[26]))
	x = a4
	goto Y
Z:
	m.StepsLeft = c - 1
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		i = x
		j = g
		k = 5
		goto a
	}
	goto d
	goto d
}
func Fn2864(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aw, ax, ay, az, aA, v, aB, aC, aD, aE, aF, f, G, S, T int32
	var w, aG, aH, aI, aJ, aK, aL, aM, j, aN, aO, e, aP, aQ, aR, U int32
	var i, H, aS, V, W, aT, aU, X, aV, aW, aX, A, c, aY, B, aZ int32
	var Y, d, h, a0, a1, a2, a3, a4, a5, a6, a7, Z, a8, a9, ba, bb int32
	var C, bc, bd, D, be, bf, bg, I, bh, bi, bj, bk, bl, aa, ab, ac int32
	var bm, bn, E, bo, bp, l, n, bq, br, F, bs, ad, bt, bu, bv, bw int32
	var bx, ae, by, bz, o, J, bA, bB, bC, bD, bE, bF, bG, K, bH, bI int32
	var af, bJ, x, ag, ah, bK, ai, bL, bM, bN, bO, bP, L, bQ, aj, bR int32
	var g, N, bS, bT, bU, bV, ak, bW, al, O, bX, am, bY, bZ, an, ao int32
	var y, b0, ap, aq, ar, as, b1, b2, b3, b4, b5, b6, at, b7, b8, b9 int32
	var ca, cb, P, au, av, cc, cd, ce, Q, R, cf, cg, ch, p, q, r int32
	var s, t, ci, cj, ck, cl, cm, cn, z, co, cp, cq int32
	var k, cr int64
	_, _ = bi, bk
	u = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	f = l0
	G = u
	S = u
	T = u
	w = u
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	j = u
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	i = S
	H = T
l:
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(j == V) != 0 {
		goto m
	}
	X = H
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	A = G
	c = X
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	B = A
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	d = B
	h = w
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
x:
	a9 = m.G1
	if a9 == 0 {
		l = d
		n = h
		goto c
	}
d:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	C = d
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	D = C
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	I = D
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	ab = I
F:
	ac = ab
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	E = ac
I:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	l = E
	n = h
c:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	F = f
M:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
O:
	cb = m.G1
	if cb == 0 {
		goto e
	}
	P = F
	au = l
	av = n
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	Q = P
	R = au
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
e:
	ch = m.G1
	if ch == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = aB
	G = aF
	S = aC
	T = aD
	w = aE
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = t
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = s
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto j
k:
	aO = m.G0
	e = aO + -64
	m.G0 = e
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aP
	cr = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*uint32)(unsafe.Add(a, uint32(e)+20)) = uint32(cr)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	U = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	i = e
	H = U
	goto l
m:
	W = 0
	m.StepsLeft = b - 1
	aT = Fn2823(m, i, W)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		p = f
		q = G
		r = H
		s = w
		t = W
		goto a
	}
	X = aT
	goto n
o:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+35)))
	A = base.B2i32(aX == 0)
	c = aW
	goto p
q:
	if A != 0 {
		P = f
		au = A
		av = w
		goto P
	}
	B = base.B2i32(c == 0)
	goto r
s:
	if B != 0 {
		l = B
		n = w
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = Y
	h = base.B2i32(Y == 0)
	goto t
u:
	if h != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(a1) <= uint32(c) {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(a2) <= uint32(c) {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(a4)) {
		a5 = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = a5
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		l = d
		n = h
		goto c
	}
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if a6 == 0 {
		goto d
	}
	goto v
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	l = d
	n = h
	goto c
w:
	m.StepsLeft = b - 1
	Fn2165(m, d, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a8 = m.G1
	if a8 == Z {
		p = f
		q = d
		r = c
		s = h
		t = Z
		goto a
	}
	goto x
y:
	bb = *(*int32)(unsafe.Add(a, _consts[25]))
	C = base.B2i32(bb == 0)
	goto z
A:
	if C != 0 {
		ac = C
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	D = bd
	goto B
C:
	m.StepsLeft = b - 1
	bf = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = f
		q = D
		r = c
		s = h
		t = 2
		goto a
	}
	I = bf
	goto D
E:
	bi = 20090600
	bj = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bj - I
	bk = 20090636
	bl = *(*int32)(unsafe.Add(a, _consts[29]))
	aa = bl - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aa
	ab = aa
	goto F
H:
	bn = *(*int32)(unsafe.Add(a, _consts[26]))
	E = bn
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		p = f
		q = E
		r = c
		s = h
		t = 3
		goto a
	}
	goto K
L:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	F = br
	goto M
N:
	ad = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	o = F
	J = ad
Y:
	bA = m.G1
	if bA == 2 {
		goto Z
	}
	K = ad
aa:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto ab
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	x = af
	ag = base.B2i32(bJ&144 == 0)
ac:
	if ag != 0 {
		goto ad
	}
	ah = 1
ae:
	if ah != 0 {
		goto af
	}
ag:
	bO = m.G1
	if bO == 0 {
		goto ah
	}
ai:
	L = x
aj:
	bQ = m.G1
	if bQ == 0 {
		goto ak
	}
	g = o
	N = L
al:
	bS = m.G1
	if bS == 0 {
		goto am
	}
	O = N
an:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(K == 1) != 0 {
		goto ao
	}
ap:
	bZ = m.G1
	if bZ == 0 {
		goto aq
	}
b:
	ca = m.G1
	if ca == 1 {
		p = F
		q = l
		r = c
		s = n
		t = 4
		goto a
	}
	goto O
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	o = by
	J = bz
	goto Y
f:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = as
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	goto b
Z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = bG
	goto aa
ab:
	x = J
	ag = J
	goto ac
ad:
	ah = bH
	goto ae
af:
	bK = m.G1
	ai = 0
	if base.B2i32(bK == ai)|base.B2i32(K == ai) != 0 {
		goto ar
	}
as:
	bM = m.G1
	if bM == 0 {
		goto at
	}
	goto ag
ar:
	m.StepsLeft = b - 1
	Fn2239(m, x)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aq = o
		ar = x
		as = 0
		goto f
	}
	goto as
at:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	L = bN
	goto aj
ah:
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bP)
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 7
	aj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+83)))
	g = aj
	N = bR
	goto al
am:
	if N != 0 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if bT != 0 {
		goto b
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < bV {
		goto au
	}
av:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(ak)
	bW = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = bW + 1
	al = *(*int32)(unsafe.Add(a, uint32(g)+288))
	if al == ak {
		goto b
	}
	O = al
	goto an
au:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto av
ao:
	m.StepsLeft = b - 1
	Fn2234(m, O, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bY = m.G1
	if bY == am {
		aq = g
		ar = O
		as = am
		goto f
	}
	goto ap
aq:
	an = *(*int32)(unsafe.Add(a, uint32(g)+288))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 7
	ao = *(*int32)(unsafe.Add(a, uint32(an)+164))
	if ao == 0 {
		goto b
	}
	y = ao
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = b0 + 1
	ap = *(*int32)(unsafe.Add(a, uint32(y)+164))
	if ap != 0 {
		y = ap
		goto aw
	}
	goto b
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ce
	R = cd
	goto R
S:
	m.StepsLeft = b - 1
	Fn2323(m, Q, c, R, 0, 1355)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		p = Q
		q = R
		r = c
		s = av
		t = 5
		goto a
	}
	goto e
T:
	m.G0 = i - -64
	goto U
}
func Fn2997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, aK, f int32
	var c, S, T, U, V, l, W, aL, aM, aN, aO, aP, aQ, aR, n, aS int32
	var aT, X, aU, aV, Y, Z, aa, z, ab, ac, ad, ae, af, A, aW, aX int32
	var o, B, j, p, q, k, aY, ag, ah, aZ, a0, d, a1, ai, r, i int32
	var a2, C, aj, D, ak, al, E, s, a3, am, a4, F, t, a5, a6, a7 int32
	var G, a8, a9, ba, H, bb, I, an, u, bc, v, w, x, ao, bd, be int32
	var ap, aq, ar, as, at, au, av, y, aw, bf, bg, bh, bi, bj, J, bk int32
	var ax, K, bl, L, N, O, P, Q, R, bm, bn, bo, bp, bq, br, g int32
	var bs, bt, bu int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	f = l0
	c = l1
	S = h
	T = h
	U = h
	V = h
	l = h
	W = h
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	n = h
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	o = S
	B = T
	j = U
	p = V
	q = l
	k = W
j:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(n == ag) != 0 {
		goto k
	}
	d = p
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	r = o
	i = B
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	E = r
	s = q
p:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	F = E
	t = s
b:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	G = F
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	H = G
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	au = H
	av = i
	y = j
	aw = t
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	J = y
c:
	bk = m.G1
	if bk != 0 {
		goto B
	}
	ax = d
C:
	K = ax
d:
	bl = m.G1
	if bl == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 32
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aD
	c = aK
	S = aE
	T = aF
	U = aG
	V = aH
	l = aI
	W = aJ
	goto f
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = R
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = k
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 32
	m.StepsLeft = b
	return 0
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	n = aR
	goto h
i:
	aT = m.G0
	X = aT - 16
	m.G0 = X
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if aU&1 != 0 {
		goto E
	}
	af = l
	A = c + 52
F:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aX
	B = A
	j = 0
	p = aW
	q = af
	k = X
	goto j
E:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Z == 0 {
		goto G
	}
	aa = -1
	z = Y + 12
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aa + 1
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z != ac {
		aa = ab
		z = z + 16
		goto H
	}
	ad = ab
	ae = ac
I:
	af = ae
	A = Y + ad<<4
	goto F
G:
	ad = -32768
	ae = l
	goto I
k:
	ah = 0
	m.StepsLeft = b - 1
	aZ = Fn2385(m, f, ah, p, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		L = o
		N = B
		O = j
		P = p
		Q = q
		R = ah
		goto a
	}
	d = aZ
	goto l
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = base.B2i32(ai == 0)
	i = ai
	goto n
o:
	if r != 0 {
		F = r
		t = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+552))
	if aj == 0 {
		goto J
	}
	al = aj
K:
	E = al
	s = C
	goto p
J:
	D = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ak = D - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ak
	if ak != 0 {
		F = D
		t = C
		goto b
	}
	al = D
	goto K
q:
	m.StepsLeft = b - 1
	Fn2162(m, s, i)
	a = m.M
	b = m.StepsLeft
	am = 1
	a4 = m.G1
	if a4 == am {
		L = E
		N = i
		O = j
		P = d
		Q = s
		R = am
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+21)))
	a7 = a6 | 1024
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(a7)
	G = base.B2i32(d == 0)
	goto t
u:
	if G != 0 {
		K = j
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a9 + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	H = base.B2i32(ba&2 == 0)
	goto v
w:
	if H != 0 {
		J = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an != 0 {
		goto L
	}
	ar = i
	as = t
M:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	au = I
	av = ar
	y = at
	aw = as
	goto x
L:
	u = an
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	v = I
	w = bc
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if x == ao {
		goto P
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[30]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[30]))))
	if bd != be {
		goto Q
	}
R:
	ap = 1
	v = v + ap
	w = w + ap
	goto O
S:
	ar = v
	as = x
	goto M
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aq != 0 {
		u = aq
		goto N
	}
	goto S
P:
	if x != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	J = w
	goto c
y:
	m.StepsLeft = b - 1
	Fn2234(m, f, 16815244, k)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		L = au
		N = av
		O = y
		P = d
		Q = aw
		R = 2
		goto a
	}
	goto z
A:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	bj = bi | 256
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(bj)
	K = y
	goto d
B:
	ax = J
	goto C
D:
	m.G0 = k + 16
	m.StepsLeft = b
	return K
}
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var o, c, u, p, ae, af, ag, ah, ai, a4, a5, a6, a7, a8, a9, ba int32
	var v, bb, aj, w, ak, al, j, bc, bd, H, be, am, I, bf, an, bg int32
	var ao, bh, x, y, J, K, L, bi, ap, bj, bk, N, bl, f, bm, z int32
	var bn, A, bo, aq, B, bp, O, l, ar, as, at, au, P, av, aw, ax int32
	var Q, ay, az, bq, q, aA, R, C, D, r, br, aB, bs, bt, aC, bu int32
	var S, bv, T, bw, bx, by, aD, d, bz, aE, g, bA, E, bB, F, bC int32
	var aF, G, bD, U, n, aG, aH, aI, aJ, V, aK, aL, aM, W, aN, aO int32
	var bE, s, aP, X, bF, bG, bH, i, bI, Y, Z, aa, ab, bJ, bK, bL int32
	var bM, bN, bO, h, bP, bQ, bR int32
	var bS, ac, t, bT, bU, bV, bW, bX, ad int64
	k = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	o = l0
	c = l1
	u = l2
	p = l3
	ae = k
	af = k
	ag = k
	ac = 0
	ah = k
	ai = k
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	v = k
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	al = ae
	j = af
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	x = p
	y = al
	J = ag
	K = ah
	L = ai
n:
	bi = m.G1
	ap = 0
	if base.B2i32(bi == ap)|base.B2i32(v == ap) != 0 {
		goto o
	}
	N = u
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	C = N
	D = x
	r = y
	t = ac
r:
	br = m.G1
	if C != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	T = D
v:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(v == 2) != 0 {
		goto w
	}
	aD = T
x:
	d = aD
y:
	bz = m.G1
	if bz == 0 {
		goto z
	}
A:
	i = d
a:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 44
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bS = *(*int64)(unsafe.Add(a, uint32(e)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = aV
	c = a3
	u = aW
	p = aX
	ae = aY
	af = aZ
	ag = a0
	ac = bS
	ah = a1
	ai = a2
	goto h
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = L
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 44
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	v = ba
	goto j
k:
	aj = m.G0
	w = aj - 16
	m.G0 = w
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	al = aj
	j = w
	goto l
m:
	if p == 0 {
		goto C
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bd != 168 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if H == 0 {
		goto E
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(H)+43)))
	if be != 1 {
		goto F
	}
	am = H + 52
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(am)))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if bf != o {
		am = I + 24
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ao == 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	x = an
	y = ao
	J = bh
	K = j + 12
	L = j + 8
	goto n
C:
	i = c
	goto a
D:
	i = c
	goto a
E:
	i = c
	goto a
F:
	i = c
	goto a
H:
	i = c
	goto a
o:
	m.StepsLeft = b - 1
	bj = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, x, u, J, K, L)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		Y = u
		Z = x
		aa = y
		ad = ac
		ab = 0
		goto f
	}
	N = bj
	goto p
q:
	if N == 0 {
		goto I
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f != 0 {
		goto J
	}
	R = 41
K:
	C = base.B2i32(o == 0)
	D = f
	r = R
	t = base.I64_extend_i32_u(R)
	goto r
I:
	i = c
	goto a
J:
	if f&3 == 0 {
		l = f
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bm == 0 {
		goto L
	}
	z = f + 1
	if z&3 == 0 {
		l = z
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bn == 0 {
		q = z
		goto c
	}
	A = f + 2
	if A&3 == 0 {
		l = A
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bo == 0 {
		q = A
		goto c
	}
	aq = 3
	B = f + aq
	if B&aq == 0 {
		l = B
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bp == 0 {
		q = B
		goto c
	}
	O = f + 4
	if O&3 != 0 {
		q = O
		goto c
	}
	l = O
b:
	ar = l - 5
	as = l - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	au = ar + at
	P = as + at
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = -2139062144
	if (16843008-av|av)&aw == aw {
		ar = au
		as = P
		goto M
	}
	ax = au
	Q = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	az = ax + ay
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bq != 0 {
		ax = az
		Q = Q + ay
		goto N
	}
	q = az
c:
	aA = q - f
O:
	R = aA&1073741823 + 41
	goto K
L:
	aA = 0
	goto O
s:
	aB = br
	goto t
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(v == 1) != 0 {
		goto P
	}
	S = D
Q:
	bv = m.G1
	if bv == 0 {
		d = S
		goto y
	}
	T = S
	goto v
P:
	m.StepsLeft = b - 1
	bt = Fn2190(m, o, t)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bu = m.G1
	if bu == aC {
		Y = C
		Z = D
		aa = r
		ad = t
		ab = aC
		goto f
	}
	S = bt
	goto Q
w:
	m.StepsLeft = b - 1
	bx = Fn2174(m, t)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		Y = C
		Z = T
		aa = r
		ad = t
		ab = 2
		goto f
	}
	aD = bx
	goto x
z:
	if d == 0 {
		goto R
	}
	if r != 0 {
		goto S
	}
T:
	bT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bX
	aE = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aE
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if g != 0 {
		goto U
	}
	X = 1
V:
	if X != 0 {
		goto W
	}
X:
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH | 16
	goto A
R:
	i = c
	goto a
S:
	base.MemoryFill(m, d, int32(0), r)
	goto T
U:
	if g&3 == 0 {
		n = g
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bA == 0 {
		goto Y
	}
	E = g + 1
	if E&3 == 0 {
		n = E
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bB == 0 {
		s = E
		goto e
	}
	F = g + 2
	if F&3 == 0 {
		n = F
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bC == 0 {
		s = F
		goto e
	}
	aF = 3
	G = g + aF
	if G&aF == 0 {
		n = G
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bD == 0 {
		s = G
		goto e
	}
	U = g + 4
	if U&3 != 0 {
		s = U
		goto e
	}
	n = U
d:
	aG = n - 5
	aH = n - 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 4
	aJ = aG + aI
	V = aH + aI
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	aL = -2139062144
	if (16843008-aK|aK)&aL == aL {
		aG = aJ
		aH = V
		goto Z
	}
	aM = aJ
	W = V
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 1
	aO = aM + aN
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bE != 0 {
		aM = aO
		W = W + aN
		goto aa
	}
	s = aO
e:
	aP = s - g
ab:
	X = aP&1073741823 + 1
	goto V
Y:
	aP = 0
	goto ab
W:
	base.MemoryCopy(m, aE, g, X)
	goto X
B:
	m.G0 = j + 16
	m.StepsLeft = b
	return i
}
func Fn3216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, av, e, s int32
	var k, R, S, T, U, aw, ax, ay, az, aA, aB, aC, l, aD, aE, V int32
	var W, X, n, G, aF, H, aG, aH, o, aI, aJ, aK, t, u, d, c int32
	var I, Y, aL, J, aM, v, aN, Z, aO, aP, aa, K, aQ, aR, ab, L int32
	var N, aS, ac, w, p, x, aT, aU, ad, aV, y, aW, g, O, ae, aX int32
	var af, aY, z, q, j, aZ, a0, r, a1, ag, a2, a3, a4, a5, a6, a7 int32
	var P, a8, a9, ba, ah, bb, bc, A, B, C, D, E, F, bd, be, bf int32
	var bg, bh, bi, h, bj, bk, bl int32
	var ai, Q int64
	var aj float64
	i = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	e = l0
	s = l1
	k = l2
	R = i
	S = i
	T = i
	U = i
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	l = i
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	t = s
	u = R
	d = S
	c = T
	I = U
	Y = i
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	v = u
n:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(l == Z) != 0 {
		goto o
	}
	aa = v
p:
	K = aa
f:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	L = k
	N = K
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	w = t
	p = L
	x = N
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	y = x
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	z = w
	q = p
	j = d
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	r = e
z:
	a1 = m.G1
	if r != 0 {
		goto A
	}
	ag = 1
B:
	if ag != 0 {
		goto C
	}
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	a7 = m.G1
	if a7 == 0 {
		goto a
	}
	P = r
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
a:
	bc = m.G1
	if bc == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+24))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ap
	s = av
	k = aq
	R = as
	S = ar
	T = at
	U = au
	goto h
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = I
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
	m.StepsLeft = b
	return
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	l = aC
	goto j
k:
	aE = m.G0
	V = aE - 32
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 0
	G = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	if G == n {
		o = n
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+43)))
	if aF != 0 {
		o = n
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if H == 0 {
		o = n
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if aG < G {
		o = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(G<<4+H-8)))
	o = aH
c:
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+388))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+80)))
	t = aK
	u = W
	d = o
	c = V
	I = X
	Y = base.B2i32(aJ == 0)
	goto l
m:
	if Y != 0 {
		K = u
		goto f
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1393
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	aM = base.B2i32(d == J)
	if d == J {
		K = aM
		goto f
	}
	v = c + 4
	goto n
o:
	m.StepsLeft = b - 1
	aO = Fn2389(m, v, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		A = e
		B = t
		C = k
		D = v
		E = d
		F = 0
		goto b
	}
	aa = aO
	goto p
q:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	L = aR
	N = base.B2i32(d == ab)
	goto r
s:
	if N != 0 {
		goto a
	}
	ac = 255
	w = t & ac
	p = L & ac
	x = c + 4
	goto t
u:
	m.StepsLeft = b - 1
	aU = Fn2438(m, I, d, w, p, x)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aV = m.G1
	if aV == ad {
		A = e
		B = w
		C = p
		D = x
		E = d
		F = ad
		goto b
	}
	y = aU
	goto v
w:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 69 {
		goto d
	}
	if y != 0 {
		goto d
	}
	if g == 0 {
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if O&4 == 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)))
	if 18446462598732840959 < uint64(Q-140737488355328) {
		goto e
	}
	ae = 8
	aX = O&62016 | ae
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aX)
	if O&ae != 0 {
		goto K
	}
	aj = base.F64_convert_i64_s(Q)
L:
	*(*float64)(unsafe.Add(a, uint32(g))) = aj
e:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	z = base.B2i32(aY == 0)
	q = af
	j = g
	goto x
d:
	if g == 0 {
		goto a
	}
	goto e
K:
	aj = base.F64_reinterpret_i64(Q)
	goto L
y:
	if z != 0 {
		P = e
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+552))
	r = a0
	goto z
A:
	ag = a1
	goto B
C:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
N:
	a4 = m.G1
	if a4 == 0 {
		goto a
	}
	goto D
M:
	m.StepsLeft = b - 1
	Fn2302(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		A = r
		B = z
		C = q
		D = y
		E = j
		F = 2
		goto b
	}
	goto N
E:
	m.StepsLeft = b - 1
	Fn2626(m, q, j)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		A = r
		B = z
		C = q
		D = y
		E = j
		F = 3
		goto b
	}
	goto F
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+108))
	ah = a9 + ba*20
	*(*int32)(unsafe.Add(a, uint32(ah-4))) = j
	bb = 245
	*(*uint8)(unsafe.Add(a, uint32(ah-19))) = uint8(bb)
	goto a
I:
	m.G0 = c + 32
	goto J
}
func Fn3397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bJ, bK, bL, bM, bN, o, bO, bP, bQ, bR, bS, g, aE, W, aF int32
	var X, bT, bU, bV, bW, bX, bY, bZ, l, b0, b1, aG, b2, h, z, A int32
	var b3, aH, b4, aI, Y, b5, b6, b7, b8, b9, B, ca, cb, cc, cd, C int32
	var i, aJ, aK, ce, cf, cg, ch, ci, cj, ck, Z, cl, cm, D, f, cn int32
	var co, E, cp, aL, cq, aM, cr, cs, ct, cu, cv, aN, aa, cw, cx, p int32
	var cy, aO, cz, cA, aP, cB, aQ, cC, cD, aR, cE, aS, aT, ab, cF, cG int32
	var cH, cI, aU, aV, aW, cJ, cK, cL, cM, cN, cO, F, cP, cQ, cR, G int32
	var cS, ac, cT, ad, cU, cV, aX, c, cW, ae, cX, aY, aZ, cY, H, af int32
	var cZ, c0, c1, c2, c3, c4, c5, I, J, c6, c7, a0, c8, n, c9, a1 int32
	var a2, q, da, db, K, dc, a3, dd, de, df, ag, ah, dg, a4, ai, aj int32
	var dh, ak, di, dj, dk, dl, dm, al, dn, do, dp, d, a5, a6, dq, dr int32
	var ds, dt, du, dv, dw, am, dx, a7, j, an, dy, L, dz, dA, dB, a8 int32
	var a9, ba, N, O, dC, bb, bc, dD, dE, ao, dF, bd, dG, dH, dI, dJ int32
	var dK, be, bf, r, ap, dL, dM, dN, dO, dP, dQ, bg, dR, P, dS, dT int32
	var bh, Q, dU, dV, bi, aq, dW, bj, bk, bl, dX, dY, dZ, d0, d1, d2 int32
	var ar, d3, d4, d5, bm, d6, bn, d7, R, bo, d8, d9, as, bp, bq, ea int32
	var eb, ec, S, at, ed, ee, br, bs, ef, au, eg, eh, ei, ej, ek, av int32
	var el, em, en, e, bt, bu, eo, ep, eq, er, es, et, eu, aw, ev, bv int32
	var k, ax, ew, T, ex, ey, ez, bw, bx, by, ay, U, eA, bz, bA, eB int32
	var eC, az, eD, bB, eE, eF, eG, eH, eI, bC, bD, s, aA, eJ, eK, eL int32
	var eM, eN, eO, bE, eP, aB, eQ, eR, bF, aC, eS, eT, eU, bG, bH, bI int32
	var eV, eW, eX, eY, eZ, e0, aD, e1, e2, e3, e4, t, u, v, w, x int32
	var e5, e6, e7, e8, e9, fa, y, fb, fc, fd int32
	var fe, ff, fg, fh, fi int64
	V = 0
	bJ = m.G1
	if bJ == 2 {
		goto p
	}
	g = l0
	aE = l1
	W = l2
	aF = V
	X = V
q:
	bT = m.G1
	if bT == 2 {
		goto r
	}
	l = V
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	h = aE
	z = W
	A = aF
u:
	b3 = m.G1
	if A != 0 {
		goto v
	}
	aH = 1
w:
	if aH != 0 {
		goto x
	}
	ad = z
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	aX = ad
A:
	c = aX
B:
	cW = m.G1
	if cW != 0 {
		goto C
	}
	ae = base.B2i32(c == 0)
D:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	H = ae
	af = X
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	I = H
	J = af
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
	n = J
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	q = I
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	K = g
N:
	dc = m.G1
	if K != 0 {
		goto O
	}
	a3 = 1
P:
	if a3 != 0 {
		goto Q
	}
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	ai = K
	aj = q
T:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(l == 3) != 0 {
		goto U
	}
	bn = ai
V:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	R = bn
	bo = aj
X:
	d8 = m.G1
	if d8 == 0 {
		goto Y
	}
	as = R
	bp = bo
	bq = n
Z:
	ea = m.G1
	if ea == 0 {
		goto aa
	}
	br = as
	bs = bp
ab:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 4) != 0 {
		goto ac
	}
a:
	m.StepsLeft = b
	return
p:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 20
	bN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = bO
	aE = bS
	W = bP
	aF = bQ
	X = bR
	goto q
b:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = x
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 20
	m.StepsLeft = b
	return
r:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	l = bZ
	goto s
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(aG)+16)))
	h = b1
	z = aG
	A = base.B2i32(b2 < 0)
	goto u
v:
	aH = b3
	goto w
x:
	b4 = m.G1
	aI = 0
	if base.B2i32(b4 == aI)|base.B2i32(l == aI) != 0 {
		goto ad
	}
	ac = z
ae:
	cT = m.G1
	if cT == 0 {
		c = ac
		goto B
	}
	ad = ac
	goto y
ad:
	Y = 0
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	C = g
	i = 40
	aJ = Y
	aK = Y
ag:
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	Z = Y
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	D = aJ
	f = aK
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
	E = C
am:
	cp = m.G1
	if E != 0 {
		goto an
	}
	aL = 1
ao:
	if aL != 0 {
		goto ap
	}
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
f:
	cv = m.G1
	if cv == 0 {
		goto as
	}
	aa = E
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
	p = D
av:
	cy = m.G1
	if p != 0 {
		goto aw
	}
	aO = 1
ax:
	if aO != 0 {
		goto ay
	}
	aR = p
az:
	cE = m.G1
	if cE == 0 {
		goto aA
	}
	aT = aR
aB:
	ab = aT
aC:
	cF = m.G1
	if cF == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = m.G1
	if cS == 1 {
		t = g
		u = z
		v = A
		w = X
		x = 0
		goto b
	}
	ac = G
	goto ae
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = ca
	i = cb
	aJ = cd
	aK = cc
	goto ag
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aW
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aV
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	G = 0
	goto c
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	Z = ck
	goto ai
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(0 < i)
	f = cm
	goto ak
al:
	if D != 0 {
		aa = C
		goto at
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	E = base.B2i32(co&144 == 0)
	goto am
an:
	aL = cp
	goto ao
ap:
	cq = m.G1
	aM = 0
	if base.B2i32(cq == aM)|base.B2i32(Z == aM) != 0 {
		goto aE
	}
aF:
	cs = m.G1
	if cs == 0 {
		goto f
	}
	goto aq
aE:
	m.StepsLeft = b - 1
	Fn2239(m, f)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aU = E
		aV = D
		aW = 0
		goto g
	}
	goto aF
ar:
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cu)
	goto f
as:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
	G = aN
	goto c
au:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+24))
	p = base.B2i32(i <= cx)
	goto av
aw:
	aO = cy
	goto ax
ay:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(Z == 1) != 0 {
		goto aG
	}
	aQ = p
aH:
	cC = m.G1
	if cC == 0 {
		goto aI
	}
	aR = aQ
	goto az
aG:
	m.StepsLeft = b - 1
	cA = Fn2235(m, f, i, 0)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cB = m.G1
	if cB == aP {
		aU = aa
		aV = p
		aW = aP
		goto g
	}
	aQ = cA
	goto aH
aI:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = cD
	goto aC
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS
	aT = aS
	goto aB
aD:
	cG = 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if ab == 0 {
		goto aJ
	}
	if i != 0 {
		goto aK
	}
aL:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = cI
	goto c
aJ:
	G = 0
	goto c
aK:
	base.MemoryFill(m, ab, int32(0), i)
	goto aL
z:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aX = cV
	goto A
C:
	ae = A
	goto D
E:
	if ae != 0 {
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	fe = int64(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	aZ = base.B2i32(int64(1)<<(uint(fe)%64)&-6148914691236517206 == 0)
	if aZ != 0 {
		H = base.B2i32(aY&65535 == 0)
		af = aZ
		goto F
	}
	if aY&65535 == 0 {
		goto a
	}
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = -1
	m.StepsLeft = b
	return
G:
	if H != 0 {
		as = g
		bp = H
		bq = af
		goto Z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+104))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(c1+c2*20-4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	I = c5
	J = c3
	goto H
I:
	m.StepsLeft = b - 1
	c7 = Fn2656(m, c, h, J)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c8 = m.G1
	if c8 == a0 {
		t = g
		u = c
		v = I
		w = J
		x = a0
		goto b
	}
	n = c7
	goto J
K:
	a1 = 0
	if I != 0 {
		goto aM
	}
	a2 = base.B2i32(n <= a1)
aN:
	q = a2
	goto L
aM:
	a2 = base.B2i32(a1 <= n)
	goto aN
M:
	if q != 0 {
		R = g
		bo = q
		goto X
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	K = base.B2i32(db&144 == 0)
	goto N
O:
	a3 = dc
	goto P
Q:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(l == 2) != 0 {
		goto aO
	}
aP:
	goto R
aO:
	m.StepsLeft = b - 1
	Fn2239(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		t = K
		u = c
		v = q
		w = n
		x = 2
		goto b
	}
	goto aP
S:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	ff = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fg
	ah = ag & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ah)
	if ag&18 == 0 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if dg&32 != 0 {
		goto a
	}
	a4 = ah | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a4)
	ai = a4
	aj = ah
	goto T
U:
	ak = 0
	di = m.G1
	if di == 2 {
		goto aQ
	}
	d = c
	a5 = ak
	a6 = ak
aR:
	dq = m.G1
	if dq == 2 {
		goto aS
	}
	am = ak
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	j = a5
	an = a6
aV:
	dy = m.G1
	if dy == 0 {
		goto aW
	}
	L = an
aX:
	dz = m.G1
	if dz == 0 {
		goto aY
	}
	N = j
	O = L
aZ:
	dC = m.G1
	bb = 0
	if base.B2i32(dC == bb)|base.B2i32(am == bb) != 0 {
		goto a0
	}
	ao = O
a1:
	dF = m.G1
	if dF == 0 {
		goto a2
	}
	bf = N
a3:
	r = bf
	ap = ao
h:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
a5:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(am == 1) != 0 {
		goto a6
	}
	P = r
a7:
	dS = m.G1
	if dS == 0 {
		goto a8
	}
	bh = P
a9:
	Q = bh
i:
	dU = m.G1
	if dU == 0 {
		goto ba
	}
	bi = Q
bb:
	aq = bi
j:
	dW = m.G1
	if dW == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d6 = m.G1
	if d6 == 1 {
		t = ai
		u = c
		v = aj
		w = n
		x = 3
		goto b
	}
	bn = bm
	goto V
aQ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	do = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = dn
	a5 = dp
	a6 = do
	goto aR
l:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bl
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = d
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bk
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bm = 0
	goto k
aS:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	am = dw
	goto aT
aU:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	j = a7
	an = base.B2i32(a7&18 == 0)
	goto aV
aW:
	if an != 0 {
		Q = j
		goto i
	}
	L = base.B2i32(j&1024 == 0)
	goto aX
aY:
	if L != 0 {
		r = j
		ap = L
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = dA + dB
	if a8 <= 0 {
		goto bd
	}
	ba = a8
be:
	N = 7
	O = ba
	goto aZ
bd:
	a9 = 1
	if j&16 == 0 {
		r = j
		ap = a9
		goto h
	}
	ba = a9
	goto be
a0:
	bc = 1
	m.StepsLeft = b - 1
	dD = Fn2235(m, d, O, bc)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bc {
		bj = N
		bk = O
		bl = 0
		goto l
	}
	ao = dD
	goto a1
a2:
	if ao != 0 {
		aq = N
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd != 0 {
		goto bf
	}
bg:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dI + dJ
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	be = dK & -1537
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(be)
	bf = be
	goto a3
bf:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, dG+dH, int32(0), bd)
	goto bg
a4:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dM != 0 {
		goto bh
	}
bi:
	goto a5
bh:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dN == dO {
		Q = r
		goto i
	}
	goto bi
a6:
	m.StepsLeft = b - 1
	dQ = Fn2321(m, d)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dR = m.G1
	if dR == bg {
		bj = r
		bk = ap
		bl = bg
		goto l
	}
	P = dQ
	goto a7
a8:
	if P != 0 {
		aq = P
		goto j
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bh = dT
	goto a9
ba:
	dV = Q & 49151
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dV)
	bi = 0
	goto bb
bc:
	bm = aq
	goto k
W:
	m.StepsLeft = b
	return
Y:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+25)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = -1
	m.StepsLeft = b
	return
aa:
	eb = *(*int32)(unsafe.Add(a, uint32(as)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ec
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	fh = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fi
	at = S & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(at)
	if S&18 == 0 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ed&32 != 0 {
		goto a
	}
	ee = at | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ee)
	br = S
	bs = at
	goto ab
ac:
	au = 0
	eg = m.G1
	if eg == 2 {
		goto bj
	}
	e = c
	bt = au
	bu = au
bk:
	eo = m.G1
	if eo == 2 {
		goto bl
	}
	aw = au
bm:
	ev = m.G1
	if ev == 0 {
		goto bn
	}
	k = bt
	ax = bu
bo:
	ew = m.G1
	if ew == 0 {
		goto bp
	}
	T = ax
bq:
	ex = m.G1
	if ex == 0 {
		goto br
	}
	ay = k
	U = T
bs:
	eA = m.G1
	bz = 0
	if base.B2i32(eA == bz)|base.B2i32(aw == bz) != 0 {
		goto bt
	}
	az = U
bu:
	eD = m.G1
	if eD == 0 {
		goto bv
	}
	bD = ay
bw:
	s = bD
	aA = az
m:
	eJ = m.G1
	if eJ == 0 {
		goto bx
	}
by:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aw == 1) != 0 {
		goto bz
	}
	aB = s
bA:
	eQ = m.G1
	if eQ == 0 {
		goto bB
	}
	bF = aB
bC:
	aC = bF
n:
	eS = m.G1
	if eS == 0 {
		goto bD
	}
d:
	eU = m.G1
	if eU == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e4 = m.G1
	if e4 == 1 {
		t = br
		u = c
		v = bs
		w = bq
		x = 4
		goto b
	}
	goto a
bj:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	em = *(*int32)(unsafe.Add(a, uint32(av)+8))
	en = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e = el
	bt = en
	bu = em
	goto bk
o:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bI
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bH
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	goto e
bl:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aw = eu
	goto bm
bn:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	k = bv
	ax = base.B2i32(bv&18 == 0)
	goto bo
bp:
	if ax != 0 {
		aC = k
		goto n
	}
	T = base.B2i32(k&1024 == 0)
	goto bq
br:
	if T != 0 {
		s = k
		aA = T
		goto m
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	ez = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = ey + ez
	if bw <= 0 {
		goto bE
	}
	by = bw
bF:
	ay = 7
	U = by
	goto bs
bE:
	bx = 1
	if k&16 == 0 {
		s = k
		aA = bx
		goto m
	}
	by = bx
	goto bF
bt:
	bA = 1
	m.StepsLeft = b - 1
	eB = Fn2235(m, e, U, bA)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bA {
		bG = ay
		bH = U
		bI = 0
		goto o
	}
	az = eB
	goto bu
bv:
	if az != 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB != 0 {
		goto bG
	}
bH:
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eG + eH
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	bC = eI & -1537
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bC)
	bD = bC
	goto bw
bG:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryFill(m, eE+eF, int32(0), bB)
	goto bH
bx:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if eK != 0 {
		goto bI
	}
bJ:
	goto by
bI:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if eL == eM {
		aC = s
		goto n
	}
	goto bJ
bz:
	m.StepsLeft = b - 1
	eO = Fn2321(m, e)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eP = m.G1
	if eP == bE {
		bG = s
		bH = aA
		bI = bE
		goto o
	}
	aB = eO
	goto bA
bB:
	if aB != 0 {
		goto d
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	bF = eR
	goto bC
bD:
	eT = aC & 49151
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(eT)
	goto d
	goto e
}
func Fn3432(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a2, a3, a4, a5, a6, i, a7, a8, a9, e, ak, al, ba, bb, bc int32
	var bd, be, bf, bg, j, bh, am, bi, C, D, bj, an, bk, ao, E, bl int32
	var bm, bn, bo, bp, F, bq, br, bs, bt, G, f, ap, aq, bu, bv, bw int32
	var bx, by, bz, bA, Y, bB, bC, H, c, bD, bE, I, bF, ar, bG, as int32
	var bH, bI, bJ, bK, bL, at, Z, bM, bN, q, bO, au, bP, bQ, av, bR int32
	var aw, bS, bT, ax, bU, ay, az, aa, bV, bW, bX, bY, aA, aB, aC, bZ int32
	var b0, b1, b2, b3, b4, J, b5, b6, b7, K, b8, ab, b9, ac, ca, cb int32
	var aD, d, cc, ad, cd, ce, L, cf, cg, k, ch, ci, N, cj, ae, ck int32
	var cl, aE, cm, O, cn, P, co, aF, cp, Q, g, cq, aG, cr, cs, ct int32
	var cu, cv, cw, cx, af, aH, cy, aI, cz, R, h, cA, aJ, cB, cC, cD int32
	var cE, cF, cG, cH, S, ag, aK, cI, cJ, aL, cK, r, aM, aN, cL, aO int32
	var cM, cN, cO, cP, cQ, aP, cR, l, cS, cT, cU, cV, cW, cX, cY, aQ int32
	var cZ, c0, c1, aR, aS, ah, c2, aT, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, aU, dc, dd, de, df, dg, dh, di, s, t, u, v, dj, dk, dl int32
	var dm, dn, do, n, dp, dq, dr int32
	var aV, ds, dt, w, x, du, aW, T, y, o, p, aX, aY, z, A float64
	var dv, ai, aZ, U, a0, V, a1, dw, W, dx, aj, B int64
	X = 0
	aV = float64(0)
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	e = l0
	ak = X
	al = X
	w = aV
	ai = 0
	x = aV
j:
	ba = m.G1
	if ba == 2 {
		goto k
	}
	j = X
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	C = ak
	D = al
n:
	bj = m.G1
	if D != 0 {
		goto o
	}
	an = 1
p:
	if an != 0 {
		goto q
	}
	ac = C
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	aD = ac
t:
	d = aD
u:
	cc = m.G1
	if cc != 0 {
		goto v
	}
	ad = base.B2i32(d == 0)
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	L = ad
	U = ai
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	k = L
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	N = e
C:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
	aE = N
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
	O = aE
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	P = d
	T = w
	V = U
	y = x
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	Q = O
	g = P
	o = T
K:
	cq = m.G1
	if Q != 0 {
		goto L
	}
	aG = 1
M:
	if aG != 0 {
		goto N
	}
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
d:
	cw = m.G1
	if cw == 0 {
		goto Q
	}
	af = Q
	aH = g
	p = o
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	R = af
	h = aH
T:
	cA = m.G1
	if R != 0 {
		goto U
	}
	aJ = 1
V:
	if aJ != 0 {
		goto W
	}
X:
	cE = m.G1
	if cE == 0 {
		goto Y
	}
e:
	cG = m.G1
	if cG == 0 {
		goto Z
	}
	S = R
	ag = h
	aK = k
	aX = p
	a1 = V
	aY = y
aa:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto ab
	}
	dw = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+17)))
	r = aL
	W = dw
	aM = base.B2i32(cK&144 == 0)
ac:
	if aM != 0 {
		goto ad
	}
	aN = 1
ae:
	if aN != 0 {
		goto af
	}
ag:
	dh = m.G1
	if dh == 0 {
		goto ah
	}
a:
	m.StepsLeft = b
	return
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 36
	a6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(i)+12))
	dv = *(*int64)(unsafe.Add(a, uint32(i)+20))
	dt = *(*float64)(unsafe.Add(a, uint32(i)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = a7
	ak = a9
	al = a8
	w = ds
	ai = dv
	x = dt
	goto j
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = v
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = B
	*(*float64)(unsafe.Add(a, uint32(n)+28)) = A
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	j = bg
	goto l
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(am)+16)))
	C = am
	D = base.B2i32(bi < 0)
	goto n
o:
	an = bj
	goto p
q:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(j == ao) != 0 {
		goto ai
	}
	ab = C
aj:
	b9 = m.G1
	if b9 == 0 {
		d = ab
		goto u
	}
	ac = ab
	goto r
ai:
	E = 0
	bl = m.G1
	if bl == 2 {
		goto ak
	}
	G = e
	f = E
	ap = E
	aq = E
al:
	bu = m.G1
	if bu == 2 {
		goto am
	}
	Y = E
an:
	bB = m.G1
	if bB == 0 {
		goto ao
	}
	H = ap
	c = aq
ap:
	bD = m.G1
	if bD == 0 {
		goto aq
	}
	I = G
ar:
	bF = m.G1
	if I != 0 {
		goto as
	}
	ar = 1
at:
	if ar != 0 {
		goto au
	}
av:
	bJ = m.G1
	if bJ == 0 {
		goto aw
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ax
	}
	Z = I
ay:
	bM = m.G1
	if bM == 0 {
		goto az
	}
	q = H
aA:
	bO = m.G1
	if q != 0 {
		goto aB
	}
	au = 1
aC:
	if au != 0 {
		goto aD
	}
	ax = q
aE:
	bU = m.G1
	if bU == 0 {
		goto aF
	}
	az = ax
aG:
	aa = az
aH:
	bV = m.G1
	if bV == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		s = e
		t = C
		u = D
		z = w
		B = ai
		A = x
		v = 0
		goto b
	}
	ab = K
	goto aj
ak:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	br = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bq
	f = br
	ap = bt
	aq = bs
	goto al
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aC
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aB
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	K = 0
	goto c
am:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Y = bA
	goto an
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(0 < f)
	c = bC
	goto ap
aq:
	if H != 0 {
		Z = G
		goto ay
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	I = base.B2i32(bE&144 == 0)
	goto ar
as:
	ar = bF
	goto at
au:
	bG = m.G1
	as = 0
	if base.B2i32(bG == as)|base.B2i32(Y == as) != 0 {
		goto aJ
	}
aK:
	bI = m.G1
	if bI == 0 {
		goto f
	}
	goto av
aJ:
	m.StepsLeft = b - 1
	Fn2239(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aA = I
		aB = H
		aC = 0
		goto g
	}
	goto aK
aw:
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bK)
	goto f
ax:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	K = at
	goto c
az:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = base.B2i32(f <= bN)
	goto aA
aB:
	au = bO
	goto aC
aD:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(Y == 1) != 0 {
		goto aL
	}
	aw = q
aM:
	bS = m.G1
	if bS == 0 {
		goto aN
	}
	ax = aw
	goto aE
aL:
	m.StepsLeft = b - 1
	bQ = Fn2235(m, c, f, 0)
	a = m.M
	b = m.StepsLeft
	av = 1
	bR = m.G1
	if bR == av {
		aA = Z
		aB = q
		aC = av
		goto g
	}
	aw = bQ
	goto aM
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = bT
	goto aH
aF:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	az = ay
	goto aG
aI:
	bW = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if aa == 0 {
		goto aO
	}
	if f != 0 {
		goto aP
	}
aQ:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = bY
	goto c
aO:
	K = 0
	goto c
aP:
	base.MemoryFill(m, aa, int32(0), f)
	goto aQ
s:
	cb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aD = cb
	goto t
v:
	ad = D
	goto w
x:
	if ad != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aZ <= 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	L = base.B2i32(ce == 0)
	U = aZ
	goto y
z:
	if L != 0 {
		S = e
		ag = d
		aK = L
		aX = w
		a1 = U
		aY = x
		goto aa
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	k = base.B2i32(cg == 0)
	goto A
B:
	if k != 0 {
		O = e
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	N = ci
	goto C
D:
	ae = 1
	m.StepsLeft = b - 1
	ck = Fn2238(m, N, 16783311, -1, ae, -1)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == ae {
		s = N
		t = d
		u = k
		z = w
		B = U
		A = x
		v = ae
		goto b
	}
	aE = ck
	goto E
F:
	m.StepsLeft = b
	return
H:
	du = *(*float64)(unsafe.Add(a, uint32(d)))
	aW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a0 = base.I64_reinterpret_f64(aW) & 9223372036854775807
	P = base.B2i32(9218868437227405311 < uint64(a0))
	T = du
	V = a0
	y = aW
	goto I
J:
	if P != 0 {
		af = O
		aH = P
		p = T
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+17)))
	Q = base.B2i32(cp&144 == 0)
	g = aF
	o = base.F64_add(y, T)
	goto K
L:
	aG = cq
	goto M
N:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 2) != 0 {
		goto aR
	}
aS:
	ct = m.G1
	if ct == 0 {
		goto d
	}
	goto O
aR:
	m.StepsLeft = b - 1
	Fn2239(m, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		s = Q
		t = g
		u = k
		z = o
		B = V
		A = y
		v = 2
		goto b
	}
	goto aS
P:
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(cv)
	goto d
Q:
	if base.F64_ne(o, o) != 0 {
		goto a
	}
	cx = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(cx)
	*(*float64)(unsafe.Add(a, uint32(g))) = o
	m.StepsLeft = b
	return
S:
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+17)))
	R = base.B2i32(cz&144 == 0)
	h = aI
	goto T
U:
	aJ = cA
	goto V
W:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto aT
	}
aU:
	cD = m.G1
	if cD == 0 {
		goto e
	}
	goto X
aT:
	m.StepsLeft = b - 1
	Fn2239(m, h)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		s = R
		t = h
		u = k
		z = p
		B = V
		A = y
		v = 3
		goto b
	}
	goto aU
Y:
	cF = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cF)
	goto e
Z:
	if base.F64_ne(p, p) != 0 {
		goto a
	}
	cH = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cH)
	*(*float64)(unsafe.Add(a, uint32(h))) = p
	m.StepsLeft = b
	return
ab:
	r = ag
	W = a1
	aM = S
	goto ac
ad:
	aN = cI
	goto ae
af:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 4) != 0 {
		goto aV
	}
aW:
	dg = m.G1
	if dg == 0 {
		goto aX
	}
	goto ag
aV:
	aO = 0
	cM = m.G1
	if cM == 2 {
		goto aY
	}
	l = r
	aj = W
aZ:
	cS = m.G1
	if cS == 2 {
		goto a0
	}
	aQ = aO
a1:
	cZ = m.G1
	c0 = m.G1
	if c0 != 0 {
		goto a2
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	aR = base.B2i32(c1&144 == 0)
a3:
	if aR != 0 {
		goto a4
	}
	aS = 1
a5:
	ah = 0
	c2 = m.G1
	if base.B2i32(c2 == ah)|base.B2i32(aQ == ah) != 0 {
		goto a6
	}
	aT = ah
a7:
	if aT != 0 {
		goto a8
	}
a9:
	c4 = m.G1
	if c4 == 0 {
		goto ba
	}
h:
	df = m.G1
	if df == 1 {
		s = S
		t = r
		u = aK
		z = aX
		B = W
		A = aY
		v = 4
		goto b
	}
	goto aW
aY:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aP)))
	dx = *(*int64)(unsafe.Add(a, uint32(aP)+4))
	l = cR
	aj = dx
	goto aZ
bb:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = l
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = aj
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	goto h
a0:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aQ = cY
	goto a1
a2:
	aR = aO
	goto a3
a4:
	aS = cZ
	goto a5
a6:
	aT = aS
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2239(m, l)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto bb
	}
	goto a9
ba:
	c5 = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(c5)
	*(*int64)(unsafe.Add(a, uint32(l))) = aj
	goto h
aX:
	m.StepsLeft = b
	return
ah:
	di = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(di)
	*(*int64)(unsafe.Add(a, uint32(r))) = W
	goto a
}
func Fn3550(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, e, ab, L int32
	var x, k, l, aG, aH, aI, aJ, aK, aL, aM, j, aN, y, aO, z, ac int32
	var N, A, aP, ad, aQ, B, n, aR, aS, aT, ae, aU, c, aV, C, O int32
	var aW, D, P, aX, E, af, Q, F, aY, aZ, R, G, a0, S, a1, a2 int32
	var ag, T, g, H, a3, U, V, o, W, a4, ah, a5, ai, aj, ak, a6 int32
	var I, J, a7, a8, K, a9, ba, bb, X, bc, bd, be, bf, bg, al, am int32
	var an, ao, bh, bi, Y, bj, bk, bl, p, q, r, s, t, u, bm, bn int32
	var bo, bp, bq, br, f, bs, bt, bu int32
	var ap, bv, bw, aq, ar, Z, as, at, au, aa, v, h, w int64
	_, _ = bd, bf
	i = 0
	ap = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	e = l0
	ab = i
	L = i
	x = i
	aq = ap
	ar = ap
	k = i
	l = i
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	j = i
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	y = ab
	aa = aq
	v = ar
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	N = y
	A = L
n:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(j == ad) != 0 {
		goto o
	}
p:
	B = N
	n = A
b:
	aR = m.G1
	if aR != 0 {
		goto q
	}
	h = v << 2
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	c = x
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	D = B
	P = n
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	Q = D
	F = P
x:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	R = Q
	G = F
c:
	a0 = m.G1
	if a0 != 0 {
		goto A
	}
	S = base.B2i32(c == 0)
B:
	a1 = m.G1
	if a1 == 0 {
		goto C
	}
	T = S
	g = k
	H = l
D:
	a3 = m.G1
	if a3 == 0 {
		goto E
	}
	I = T
	J = G
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	K = I
H:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	X = J
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
	am = K
L:
	an = am
	ao = X
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	Y = an
O:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
d:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
e:
	m.StepsLeft = b
	return
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 40
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int64)(unsafe.Add(a, uint32(d)+12))
	bw = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aA
	ab = aF
	L = aE
	x = aB
	aq = bv
	ar = bw
	k = aC
	l = aD
	goto h
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = u
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 40
	m.StepsLeft = b
	return
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto j
k:
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(e)+52)))
	as = Z << 1
	at = 256
	if uint64(at) < uint64(as) {
		goto R
	}
	au = at
S:
	y = base.B2i32(Z == 0)
	aa = Z
	v = au
	goto l
R:
	au = as
	goto S
m:
	if y != 0 {
		B = y
		n = L
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[31]))
	ac = base.B2i32(z == 0)
	if z == 0 {
		B = ac
		n = z
		goto b
	}
	N = ac
	A = z
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		p = N
		q = A
		r = x
		w = aa
		s = k
		t = l
		u = 0
		goto a
	}
	goto p
q:
	h = aa
	goto r
s:
	m.StepsLeft = b - 1
	aT = Fn2174(m, h)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aU = m.G1
	if aU == ae {
		p = B
		q = n
		r = x
		w = h
		s = k
		t = l
		u = ae
		goto a
	}
	c = aT
	goto t
u:
	if c == 0 {
		O = n
		goto f
	}
	C = base.I32_wrap_i64(h)
	if C == 0 {
		O = C
		goto f
	}
	base.MemoryFill(m, c, int32(0), C)
	O = C
f:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	D = base.B2i32(aW == 0)
	P = O
	goto v
w:
	if D != 0 {
		R = D
		G = P
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	af = base.B2i32(E == 0)
	if E == 0 {
		R = af
		G = E
		goto c
	}
	Q = af
	F = E
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		p = Q
		q = F
		r = c
		w = h
		s = k
		t = l
		u = 2
		goto a
	}
	goto z
A:
	S = R
	goto B
C:
	if S != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+52))
	T = base.B2i32(ag == 0)
	g = a2
	H = ag
	goto D
E:
	if T == 0 {
		goto T
	}
	if g == 0 {
		goto d
	}
	ak = G
U:
	a6 = *(*int32)(unsafe.Add(a, _consts[25]))
	I = base.B2i32(a6 == 0)
	J = ak
	goto F
T:
	U = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+U<<2)))
	if V != 0 {
		goto W
	}
	ai = V
X:
	aj = U + 1
	if H != aj {
		U = aj
		goto V
	}
	ak = ai
	goto U
W:
	o = V
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = c + (base.I32_wrap_i64(v)-1)&a4<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	if W != 0 {
		o = W
		goto Y
	}
	ai = W
	goto X
G:
	if I != 0 {
		an = I
		ao = J
		goto M
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[27]))
	K = a8
	goto H
I:
	m.StepsLeft = b - 1
	ba = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = K
		q = J
		r = c
		w = h
		s = g
		t = H
		u = 3
		goto a
	}
	X = ba
	goto J
K:
	bd = 20090600
	be = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = be - X
	bf = 20090636
	bg = *(*int32)(unsafe.Add(a, _consts[29]))
	al = bg - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = al
	am = al
	goto L
N:
	bi = *(*int32)(unsafe.Add(a, _consts[26]))
	Y = bi
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		p = Y
		q = ao
		r = c
		w = h
		s = g
		t = H
		u = 4
		goto a
	}
	goto d
Q:
	*(*uint32)(unsafe.Add(a, uint32(e)+52)) = uint32(v)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = c
	goto e
}
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, n, K, o, p, aa, ab, ac, L, ad, N, ae, af, aY int32
	var aZ, a0, a1, a2, a3, a4, O, a5, ag, P, ah, y, Q, ai, a6, a7 int32
	var R, a8, aj, a9, S, z, f, T, A, u, B, C, ba, ak, bb, bc int32
	var v, bd, al, U, am, be, an, ao, ap, V, aq, w, i, bf, bg, ar int32
	var W, g, bh, j, x, X, D, bi, bj, E, bk, as, q, at, bl, Y int32
	var F, G, Z, bm, bn, au, bo, av, bp, bq, aw, r, s, e, k, br int32
	var ax, bs, H, bt, ay, az, aA, aB, aC, aD, aE, bu, bv, bw, bx, by int32
	var bz, d, bA, bB, bC int32
	var bD, aF, bE, I, l, bF, J, t, aG int64
	h = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	n = l0
	K = l1
	o = l2
	p = l3
	aa = l4
	ab = h
	ac = h
	L = h
	ad = h
	aF = 0
	N = h
	ae = h
	af = h
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	O = h
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	S = n
	z = K
	f = aa
	T = ab
	A = ac
	u = ad
	I = aF
	B = ae
	C = af
j:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(O == ak) != 0 {
		goto k
	}
	v = T
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	U = S
	am = N
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	an = L
p:
	ao = U
	ap = z
	V = p
	aq = v
	w = an
	l = I
	i = am
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto r
	}
	W = ao
	g = ap
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	Y = W
	F = g
	G = V
	Z = aq
	J = l
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(O == 1) != 0 {
		goto v
	}
	av = Z
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	aw = i
y:
	r = F
	s = G
	e = av
	t = J
	k = aw
a:
	br = m.G1
	if br == 0 {
		goto z
	}
A:
	H = e
b:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 56
	aL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bD = *(*int64)(unsafe.Add(a, uint32(c)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = aM
	K = aX
	o = aN
	p = aO
	aa = aP
	ab = aQ
	ac = aR
	L = aS
	ad = aT
	aF = bD
	N = aU
	ae = aV
	af = aW
	goto f
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aE
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 56
	m.StepsLeft = b
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = a4
	goto h
i:
	ag = 1
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if K&ag == 0 {
		goto C
	}
	if P != 0 {
		ai = P
		goto D
	}
	Q = ag
E:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	ai = Q
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	bE = *(*int64)(unsafe.Add(a, uint32(y)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = 32768
	a8 = base.B2i32(p < R)
	if p < R {
		goto F
	}
	aj = R
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	S = a8
	z = a9
	f = aj
	T = ah
	A = y
	u = a6
	I = bE
	B = a7
	C = ai - 1
	goto j
C:
	Q = P + 1
	goto E
F:
	aj = p
	goto G
k:
	m.StepsLeft = b - 1
	bb = Fn3801(m, z, I, B, C, 48, o, f)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ay = S
		az = z
		aA = p
		aB = T
		aC = L
		aG = I
		aD = N
		aE = 0
		goto c
	}
	v = bb
	goto l
m:
	al = *(*int32)(unsafe.Add(a, uint32(u)+28))
	U = base.B2i32(al <= 0)
	am = al
	goto n
o:
	if U != 0 {
		H = v
		goto b
	}
	if v != 0 {
		H = v
		goto b
	}
	an = 0
	goto p
r:
	bg = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(bg+w<<2)))
	W = base.B2i32(0 < ar)
	g = ar
	goto s
t:
	if W == 0 {
		goto H
	}
	j = 0
	x = j
	X = j
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= x {
		r = g
		s = x
		e = j
		t = l
		k = i
		goto a
	}
	D = x + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o+x))))
	if uint32(bi) < 192 {
		goto J
	}
	bj = base.B2i32(f <= D)
	if f <= D {
		r = g
		s = bj
		e = j
		t = l
		k = i
		goto a
	}
	E = D
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(E+o))))
	if -65 < bk {
		goto L
	}
	as = E + 1
	if f != as {
		E = as
		goto K
	}
	if g != X+1 {
		r = g
		s = f
		e = j
		t = l
		k = i
		goto a
	}
	q = f
d:
	at = X + 1
	if at != g {
		x = q
		X = at
		goto I
	}
	if q == 0 {
		r = g
		s = q
		e = j
		t = l
		k = i
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(A)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Y = bl
	F = base.I32_extend8_s(w + 49)
	G = q
	Z = j
	J = bF
	goto u
H:
	r = g
	s = V
	e = 0
	t = l
	k = i
	goto a
J:
	q = D
	goto d
L:
	q = E
	goto d
v:
	m.StepsLeft = b - 1
	bn = Fn3801(m, Y, J, B, C, F, o, G)
	a = m.M
	b = m.StepsLeft
	au = 1
	bo = m.G1
	if bo == au {
		ay = Y
		az = F
		aA = G
		aB = Z
		aC = w
		aG = J
		aD = i
		aE = au
		goto c
	}
	av = bn
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aw = bq
	goto y
z:
	ax = w + 1
	if k <= ax {
		H = e
		goto b
	}
	bs = base.B2i32(e == 0)
	if e == 0 {
		ao = bs
		ap = r
		V = s
		aq = e
		w = ax
		l = t
		i = k
		goto q
	}
	goto A
B:
	m.StepsLeft = b
	return H
}
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, an, ao, ap, aq, ar, c, as, at, au, av, aw, ax, ay, d, l int32
	var g, V, W, X, Y, az, aA, aB, aC, aD, aE, aF, t, aG, aH, Z int32
	var aI, aa, h, R, aJ, aK, ab, u, aL, aM, aN, aO, aP, ac, z, n int32
	var i, v, aQ, e, S, aR, aS, aT, o, p, w, j, q, aU, ad, aV int32
	var aW, ae, af, A, r, aX, aY, B, aZ, a0, C, a1, a2, ag, a3, T int32
	var a4, a5, a6, a7, a8, ah, ai, aj, a9, ba, D, bb, bc, ak, bd, x int32
	var E, F, y, G, H, be, bf, bg, bh, I, J, K, L, N, O, P int32
	var bi, bj, bk, bl, bm, bn, f, bo, bp, bq int32
	var br, al, bs, am, bt, k, Q, bu int64
	var U float64
	_, _, _ = aO, a5, a7
	s = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	d = l0
	l = l1
	g = l2
	V = s
	W = s
	al = 0
	X = s
	Y = s
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	t = s
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	z = V
	n = W
	Q = al
	i = X
	v = Y
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	o = l
	p = g
	w = z
	j = n
	q = i
l:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(t == ad) != 0 {
		goto m
	}
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	A = d
	r = w
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	B = A
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	C = B
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	T = C
v:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	ai = T
x:
	aj = ai
y:
	a9 = m.G1
	if a9 == 0 {
		goto z
	}
	D = aj
A:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(t == 2) != 0 {
		goto B
	}
C:
	ak = D
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	x = ak
	E = o
	F = p
	y = r
	G = j
	H = q
c:
	be = m.G1
	if be == 0 {
		goto F
	}
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(t == 3) != 0 {
		goto H
	}
d:
	bh = m.G1
	if bh == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 36
	ar = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int64)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = as
	l = ay
	g = at
	V = au
	W = av
	al = br
	X = aw
	Y = ax
	goto f
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = P
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 36
	m.StepsLeft = b
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	t = aF
	goto h
i:
	aH = m.G0
	Z = aH - 16
	m.G0 = Z
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if R&36 != 0 {
		goto K
	}
	if R&8 != 0 {
		goto L
	}
	am = 0
	if R&18 == 0 {
		k = am
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aJ == 0 {
		k = am
		goto a
	}
	aK = m.G0
	ab = 16
	u = aK - ab
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	aO = Fn2383(m, aL, u+8, aM, aN)
	a = m.M
	b = m.StepsLeft
	bt = *(*int64)(unsafe.Add(a, uint32(u)+8))
	m.G0 = u + ab
	k = bt
a:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	z = ac
	n = base.B2i32(ac == 0)
	Q = k
	i = aa
	v = Z
	goto j
K:
	bs = *(*int64)(unsafe.Add(a, uint32(h)))
	k = bs
	goto a
L:
	U = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(U, float64(-9.223372036854775e+18)) != 0 {
		goto M
	}
	if base.F64_gt(U, float64(9.223372036854775e+18)) != 0 {
		goto N
	}
	k = base.I64_trunc_sat_f64_s(U)
	goto a
M:
	k = int64(-9223372036854775807 - 1)
	goto a
N:
	k = 9223372036854775807
	goto a
k:
	if n != 0 {
		x = d
		E = l
		F = g
		y = z
		G = n
		H = i
		goto c
	}
	e = z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if bu == Q {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 0 {
		e = S
		goto O
	}
	x = d
	E = l
	F = g
	y = S
	G = n
	H = i
	goto c
P:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	switch aR {
	case 0, 3:
		x = d
		E = l
		F = g
		y = e
		G = n
		H = i
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = l - 1
	p = g + 4
	w = e
	j = aS
	q = aT
	goto l
m:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32))(m, 19342052, w, d, o, p)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		I = d
		J = o
		K = p
		L = w
		N = j
		O = q
		P = 0
		goto b
	}
	goto n
o:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	A = base.B2i32(af == ae)
	r = af
	goto p
q:
	if A != 0 {
		ak = A
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, _consts[25]))
	B = base.B2i32(aY == 0)
	goto r
s:
	if B != 0 {
		aj = B
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[27]))
	C = a0
	goto t
u:
	m.StepsLeft = b - 1
	a2 = m.T0[C].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a3 = m.G1
	if a3 == ag {
		I = C
		J = o
		K = p
		L = r
		N = j
		O = q
		P = ag
		goto b
	}
	T = a2
	goto v
w:
	a5 = 20090600
	a6 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = a6 - T
	a7 = 20090636
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	ah = a8 - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = ah
	ai = ah
	goto x
z:
	ba = *(*int32)(unsafe.Add(a, _consts[26]))
	D = ba
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		I = D
		J = o
		K = p
		L = r
		N = j
		O = q
		P = 2
		goto b
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	goto d
F:
	*(*int64)(unsafe.Add(a, uint32(v))) = Q
	goto G
H:
	m.StepsLeft = b - 1
	Fn3803(m, x, y, v)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		I = x
		J = E
		K = F
		L = y
		N = G
		O = H
		P = 3
		goto b
	}
	goto d
I:
	m.G0 = v + 16
	goto J
}
func Fn3734(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, bR, d int32
	var c, ai, aF, aj, aG, ak, al, bS, bT, bU, bV, bW, bX, bY, l, bZ int32
	var aH, K, am, b0, n, aI, aJ, aK, L, N, b1, t, aL, aM, O, b2 int32
	var aN, aO, aP, aQ, b3, b4, u, P, b5, aR, o, b6, j, b7, an, ao int32
	var ap, b8, b9, aS, aT, ca, cb, aU, aq, aV, aW, cc, cd, ce, cf, cg int32
	var Q, R, p, q, e, ch, ci, S, cj, aX, ck, T, U, cl, aY, aZ int32
	var cm, a0, ar, cn, co, V, a1, a2, a3, a4, g, as, cp, a5, a6, a7 int32
	var W, cq, a8, a9, ba, bb, cr, cs, v, X, ct, bc, r, cu, k, cv int32
	var at, au, av, cw, cx, bd, be, cy, cz, bf, aw, bg, bh, cA, cB, cC int32
	var cD, cE, Y, w, Z, cF, bi, cG, aa, ab, cH, bj, cI, cJ, cK, bk int32
	var ax, ay, cL, ac, bl, bm, bn, x, y, z, cM, bo, bp, bq, br, bs int32
	var bt, ad, ae, cN, bu, cO, cP, az, bv, bw, cQ, s, af, A, B, cR int32
	var bx, cS, by, bz, ag, aA, cT, cU, cV, ah, cW, aB, cX, cY, cZ, bA int32
	var c0, c1, aC, c2, c3, c4, c5, aD, aE, c6, c7, C, D, E, F, G int32
	var H, I, J, c8, c9, da, db, dc, dd, h, de, df, dg int32
	var bB, bC, bD, bE, dh int64
	i = 0
	bF = m.G1
	if bF == 2 {
		goto i
	}
	d = l0
	c = l1
	ai = i
	aF = i
	aj = i
	aG = i
	ak = i
	al = i
j:
	bS = m.G1
	if bS == 2 {
		goto k
	}
	l = i
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	K = aF
	am = aG
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	n = al
p:
	aI = ai
	aJ = K
	aK = aj
	L = am
	N = ak
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	R = aI
	p = aJ
	q = aK
	e = L
s:
	ch = m.G1
	if ch == 0 {
		goto t
	}
	S = R
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	T = S
	U = N
w:
	cl = m.G1
	aY = 0
	if base.B2i32(cl == aY)|base.B2i32(l == aY) != 0 {
		goto x
	}
y:
	a0 = T
	ar = U
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	a2 = a0
	a3 = q
B:
	a4 = a2
	g = a3
	as = ar
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp == 0 {
		goto D
	}
	w = a4
	Z = as
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	aa = g
	ab = Z
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(l == 1) != 0 {
		goto H
	}
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	bk = aa
K:
	ax = bk
	ay = ab
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
	bm = w
	bn = ax
N:
	x = bm
	y = bn
	z = ay
b:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	bp = p
P:
	bq = x
	br = bp
	bs = y
	bt = e
	ad = z
	ae = n
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	s = bq
	af = br
	A = bs
	B = bt
S:
	cR = m.G1
	if cR == 0 {
		goto T
	}
	aA = af
U:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(l == 2) != 0 {
		goto V
	}
	ah = aA
W:
	cW = m.G1
	if cW|ah == 0 {
		bA = ah
		goto X
	}
	aB = ah
Y:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
aa:
	cZ = m.G1
	if cZ == 0 {
		goto ab
	}
	bA = aB
X:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	aC = d
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	aD = aC
	aE = B
af:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 4) != 0 {
		goto ag
	}
c:
	m.StepsLeft = b
	return
i:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 32
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bK
	c = bR
	ai = bL
	aF = bM
	aj = bN
	aG = bO
	ak = bP
	al = bQ
	goto j
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = J
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 32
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
	l = bY
	goto l
m:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K = base.B2i32(aH < 2)
	am = aH
	goto n
o:
	if K != 0 {
		bq = ai
		br = K
		bs = aj
		bt = am
		ad = ak
		ae = al
		goto Q
	}
	n = c + 80
	goto p
r:
	t = L - 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aM = 2
	O = aL + t<<(uint(aM)%32)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aN = base.I32_div_s(b2, aM)
	if aN <= t {
		goto ah
	}
	aQ = aL + t<<3
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+4)))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	u = b3
	P = b4
ai:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(b5)
	aR = c + 80
	o = aR + P*104
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if b6 != 0 {
		goto aj
	}
	aW = u
ak:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aW)
	Q = 0
e:
	R = base.B2i32(Q == 0)
	p = L
	q = Q
	e = t
	goto s
ah:
	aO = 1
	aP = (t - aN) << (uint(aO) % 32)
	u = aP | aO
	P = aP
	goto ai
al:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+101)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+101)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j)+100)))
	cf = cc | (cd | ce)
	*(*uint8)(unsafe.Add(a, uint32(o)+101)) = uint8(cf)
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+101)) = uint8(cg)
	Q = u
	goto e
aj:
	j = aR + u*104
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if b7 == 0 {
		goto am
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+76))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if an < ao {
		goto an
	}
	ap = ao
ao:
	if 0 < ap {
		goto ap
	}
aq:
	aT = an - ao
	if aT != 0 {
		aq = aT
		goto f
	}
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(ca)
	bB = *(*int64)(unsafe.Add(a, uint32(o)+88))
	bC = *(*int64)(unsafe.Add(a, uint32(j)+88))
	if bB == bC {
		goto al
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cb == base.B2i32(bC < bB) {
		goto ar
	}
	aU = 1
as:
	aq = aU
f:
	if aq < 0 {
		goto at
	}
	aV = u
au:
	aW = aV
	goto ak
am:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(P)
	Q = 0
	goto e
an:
	ap = an
	goto ao
ap:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+72))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	m.StepsLeft = b - 1
	aS = Fn12226(m, b8, b9, ap)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		aq = aS
		goto f
	}
	goto aq
ar:
	aU = -1
	goto as
at:
	aV = P
	goto au
t:
	if R != 0 {
		x = R
		y = q
		z = N
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+44))
	S = ci
	goto u
v:
	if S != 0 {
		a0 = S
		ar = N
		goto z
	}
	aX = n + q*104
	ck = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	T = aX
	U = ck
	goto w
x:
	aZ = 0
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32, int32))(m, d, T, aZ)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		C = d
		D = T
		E = p
		F = q
		G = e
		H = U
		I = n
		J = aZ
		goto a
	}
	goto y
A:
	co = *(*int32)(unsafe.Add(a, uint32(c)+52))
	V = base.I32_div_s(co+q, int32(2))
	a1 = base.B2i32(V < e)
	if V < e {
		x = a1
		y = V
		z = ar
		goto b
	}
	a2 = a1
	a3 = V
	goto B
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if a5 != 0 {
		x = a5
		y = g
		z = as
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a7 = 2
	W = a6 + g<<(uint(a7)%32)
	cq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a8 = base.I32_div_s(cq, a7)
	if a8 <= g {
		goto av
	}
	bb = a6 + g<<3
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+4)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	v = cr
	X = cs
aw:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(ct)
	bc = c + 80
	r = bc + X*104
	cu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cu != 0 {
		goto ax
	}
	bh = v
ay:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bh)
	Y = 0
g:
	w = Y
	Z = base.B2i32(Y == 0)
	goto E
av:
	a9 = 1
	ba = (g - a8) << (uint(a9) % 32)
	v = ba | a9
	X = ba
	goto aw
az:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+101)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+101)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+100)))
	cD = cA | (cB | cC)
	*(*uint8)(unsafe.Add(a, uint32(r)+101)) = uint8(cD)
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+101)) = uint8(cE)
	Y = v
	goto g
ax:
	k = bc + v*104
	cv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cv == 0 {
		goto aA
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+76))
	au = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if at < au {
		goto aB
	}
	av = au
aC:
	if 0 < av {
		goto aD
	}
aE:
	be = at - au
	if be != 0 {
		aw = be
		goto h
	}
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(cy)
	bD = *(*int64)(unsafe.Add(a, uint32(r)+88))
	bE = *(*int64)(unsafe.Add(a, uint32(k)+88))
	if bD == bE {
		goto az
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cz == base.B2i32(bE < bD) {
		goto aF
	}
	bf = 1
aG:
	aw = bf
h:
	if aw < 0 {
		goto aH
	}
	bg = v
aI:
	bh = bg
	goto ay
aA:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(X)
	Y = 0
	goto g
aB:
	av = at
	goto aC
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(r)+72))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+72))
	m.StepsLeft = b - 1
	bd = Fn12226(m, cw, cx, av)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		aw = bd
		goto h
	}
	goto aE
aF:
	bf = -1
	goto aG
aH:
	bg = X
	goto aI
F:
	if Z != 0 {
		ax = g
		ay = Z
		goto L
	}
	bi = n + w*104
	cG = *(*int32)(unsafe.Add(a, uint32(bi)+36))
	aa = bi
	ab = cG
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, d, aa, 0)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cI = m.G1
	if cI == bj {
		C = d
		D = w
		E = p
		F = aa
		G = e
		H = ab
		I = n
		J = bj
		goto a
	}
	goto I
J:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bk = w + cK
	goto K
M:
	ac = base.I32_div_s(ax, int32(2))
	bl = base.B2i32(e <= ac)
	if e <= ac {
		a4 = bl
		g = ac
		as = ay
		goto C
	}
	bm = bl
	bn = ac
	goto N
O:
	bo = base.B2i32(2 < p)
	if 2 < p {
		aI = x
		aJ = bo
		aK = y
		L = e
		N = z
		goto q
	}
	bp = bo
	goto P
R:
	bu = c + 80
	cO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+4)))
	az = bu + cP*104
	dh = *(*int64)(unsafe.Add(a, uint32(az)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dh
	bv = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(bv == bw))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	s = bv
	af = base.B2i32(cQ == bw)
	A = az
	B = bu
	goto S
T:
	if af != 0 {
		ag = af
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bx != 0 {
		ag = bx
		goto d
	}
	cS = base.B2i32(s == 0)
	if s == 0 {
		ag = cS
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)+96))
	bz = base.B2i32(by == 0)
	if by == 0 {
		aB = bz
		goto Y
	}
	ag = bz
d:
	aA = ag
	goto U
V:
	m.StepsLeft = b - 1
	cU = Fn3706(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		C = d
		D = s
		E = aA
		F = A
		G = B
		H = ad
		I = ae
		J = 2
		goto a
	}
	ah = cU
	goto W
Z:
	m.StepsLeft = b - 1
	Fn3693(m, d, c, 0, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		C = d
		D = s
		E = aB
		F = A
		G = B
		H = ad
		I = ae
		J = 3
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return
ac:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aC = c1
	goto ad
ae:
	if aC != 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c3)+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = B + c4*104
	aE = c5
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, c, aD)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		C = aD
		D = s
		E = bA
		F = A
		G = aE
		H = ad
		I = ae
		J = 4
		goto a
	}
	goto c
	goto c
}
func Fn3941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, cl, cm, cn, co, cp, y, cq, cr, cs, ct, cu, cv, cw, ap, bm int32
	var P, i, Q, R, j, cx, cy, cz, cA, cB, cC, cD, h, cE, cF, aq int32
	var bn, cG, bo, bp, cH, cI, cJ, cK, cL, aO, cM, cN, cO, ar, aP, bq int32
	var cP, cQ, cR, cS, cT, cU, cV, br, cW, cX, aQ, cY, bs, cZ, c0, bt int32
	var c1, c2, c3, c4, c5, c6, c7, aR, c8, c9, da, bu, db, aS, dc, c int32
	var dd, d, de, S, df, dg, dh, di, dj, T, dk, dl, dm, dn, do, as int32
	var bv, bw, bx, by, dp, dq, dr, ds, dt, du, dv, at, dw, dx, bz, bA int32
	var bB, aT, dy, dz, U, V, W, au, dA, bC, av, dB, bD, dC, dD, X int32
	var dE, bE, I, bF, dF, bG, aw, dG, dH, bH, dI, J, dJ, aU, dK, ax int32
	var dL, dM, aV, dN, dO, bI, dP, aW, aX, aY, aZ, dQ, dR, dS, dT, dU int32
	var dV, Y, dW, dX, dY, bJ, bK, dZ, ay, d0, bL, d1, d2, e, d3, bM int32
	var Z, aa, d4, d5, d6, a0, d7, az, ab, d8, a1, d9, ea, eb, ec, ed int32
	var a2, ee, ef, eg, aA, aB, ac, eh, ei, ej, ek, el, em, en, v, eo int32
	var bN, a3, ep, eq, aC, er, es, bO, et, f, eu, ev, ad, ew, bP, ex int32
	var ey, ez, bQ, K, eA, eB, a4, eC, bR, bS, aD, eD, eE, eF, aE, eG int32
	var ae, a5, eH, eI, eJ, af, eK, eL, a6, eM, eN, eO, a7, eP, bT, bU int32
	var bV, eQ, eR, eS, bW, aF, eT, z, A, B, C, eU, eV, eW, eX, eY int32
	var eZ, a8, e0, e1, e2, bX, e3, L, e4, e5, e6, e7, e8, e9, bY, fa int32
	var fb, a9, aG, fc, fd, fe, ff, fg, fh, fi, ba, fj, bZ, fk, fl, bb int32
	var fm, fn, b0, fo, b1, b2, fp, fq, fr, fs, ft, fu, b3, fv, fw, fx int32
	var fy, fz, fA, fB, b4, fC, b5, b6, w, k, bc, u, fD, b7, fE, fF int32
	var b8, fG, aH, fH, bd, fI, fJ, fK, fL, fM, be, fN, fO, fP, aI, aJ int32
	var ag, fQ, fR, fS, fT, fU, fV, fW, x, fX, b9, bf, fY, fZ, aK, f0 int32
	var f1, ca, f2, g, f3, f4, ah, f5, cb, f6, f7, f8, cc, N, f9, ga int32
	var bg, gb, cd, ce, aL, gc, gd, ge, aM, gf, ai, bh, gg, gh, gi, aj int32
	var gj, gk, bi, gl, gm, gn, bj, gp, cf, cg, ch, gq, gr, gs, ci, aN int32
	var gt, D, E, F, G, gu, gv, gw, gx, gy, gz, bk, gA, gB, gC, cj int32
	var gD, ak, gE, gF, gG, gH, gI, gJ, bl, gK, al, am, an, ao, gL, ck int32
	var gM, gN, gO, l, n, o, p, q, r, s, t, gP, gQ, gR, gS, gT int32
	var gU, H, gV, gW, gX int32
	_, _, _ = fn, gF, gM
	O = 0
	cl = m.G1
	if cl == 2 {
		goto n
	}
	ap = l0
	bm = l1
	P = l2
	i = O
	Q = O
	R = O
	j = O
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	h = O
q:
	cE = m.G1
	cF = m.G1
	if cF != 0 {
		goto r
	}
	aq = base.B2i32(P == 0)
s:
	if aq != 0 {
		goto t
	}
	bn = 1
u:
	if bn != 0 {
		goto v
	}
	c = ap
w:
	dd = m.G1
	if dd != 0 {
		goto x
	}
	d = c + 12
y:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	ay = P
A:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	e = R
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	Z = ay
	aa = Q
E:
	d4 = m.G1
	if d4 == 0 {
		goto F
	}
	az = Z
	ab = aa
G:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	L = az
I:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	b4 = L
M:
	fC = m.G1
	if fC == 0 {
		goto N
	}
	b5 = b4
	b6 = ab
	w = j
O:
	k = b5
	bc = i
	u = b6
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto Q
	}
	aH = bc
R:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	ak = aH
T:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(h == 7) != 0 {
		goto U
	}
V:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 8) != 0 {
		goto W
	}
	bl = ak
X:
	gK = m.G1
	if gK == 0 {
		goto Y
	}
	al = k
	am = bl
	an = u
	ao = w
d:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(h == 9) != 0 {
		goto Z
	}
aa:
	gO = m.G1
	if gO == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ap = cq
	bm = cw
	P = cr
	i = cs
	Q = ct
	R = cu
	j = cv
	goto o
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = t
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = s
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 28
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
	h = cD
	goto q
r:
	aq = bm
	goto s
t:
	bn = cE
	goto u
v:
	cG = m.G1
	bo = 0
	if base.B2i32(cG == bo)|base.B2i32(h == bo) != 0 {
		goto ac
	}
	aS = ap
ad:
	dc = m.G1
	if dc == 0 {
		goto ae
	}
	c = aS
	goto w
ac:
	bp = 0
	cH = m.G1
	if cH == 2 {
		goto af
	}
	ar = 16913993
	aP = 5
	bq = bp
ag:
	cP = m.G1
	if cP == 2 {
		goto ah
	}
	br = bp
ai:
	cW = m.G1
	if cW == 0 {
		goto aj
	}
	aQ = bq
ak:
	cY = m.G1
	bs = 0
	if base.B2i32(cY == bs)|base.B2i32(br == bs) != 0 {
		goto al
	}
	bt = ar
am:
	c1 = m.G1
	if c1 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	db = m.G1
	if db == 1 {
		l = ap
		n = aq
		o = P
		p = i
		q = Q
		r = R
		s = j
		t = 0
		goto a
	}
	aS = bu
	goto ad
af:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aO)))
	cN = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ar = cM
	aP = cN
	bq = cO
	goto ag
ao:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ar
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	bu = 0
	goto h
ah:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	br = cV
	goto ai
aj:
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = cX
	goto ak
al:
	m.StepsLeft = b - 1
	cZ = Fn9419(m, aQ, ar, aP, 2)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto ao
	}
	bt = cZ
	goto am
an:
	bu = bt
	goto h
ae:
	m.StepsLeft = b
	return aS
x:
	d = aq
	goto y
z:
	S = 0
	df = m.G1
	if df == 2 {
		goto ap
	}
	as = 1
	bv = S
	bw = S
	bx = S
	by = S
aq:
	dp = m.G1
	if dp == 2 {
		goto ar
	}
	at = S
as:
	dw = m.G1
	if dw == 0 {
		goto at
	}
	U = bv
	V = bw
	W = bx
	au = by
au:
	dA = m.G1
	if dA == 0 {
		goto av
	}
	av = as
aw:
	dB = m.G1
	bD = 0
	if base.B2i32(dB == bD)|base.B2i32(at == bD) != 0 {
		goto ax
	}
	X = U
ay:
	dE = m.G1
	if dE == 0 {
		goto az
	}
	I = av
	bF = X
aA:
	dF = m.G1
	if dF == 0 {
		goto aB
	}
	aw = bF
aC:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(at == 1) != 0 {
		goto aD
	}
	J = aw
aE:
	dJ = m.G1
	if dJ == 0 {
		goto aF
	}
	aU = V
aG:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(at == 2) != 0 {
		goto aH
	}
	aV = I
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
aK:
	bI = J
aL:
	dP = m.G1
	if dP == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bK = 1
	dZ = m.G1
	if dZ == bK {
		l = c
		n = d
		o = P
		p = i
		q = Q
		r = R
		s = j
		t = bK
		goto a
	}
	ay = bJ
	goto A
ap:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(T)))
	dl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(T)+16))
	do = *(*int32)(unsafe.Add(a, uint32(T)+4))
	as = dk
	bv = do
	bw = dl
	bx = dm
	by = dn
	goto aq
e:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aZ
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = au
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	bJ = 0
	goto i
ar:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	at = dv
	goto as
at:
	dx = m.G0
	bz = dx - 16
	m.G0 = bz
	bA = as + 17
	bB = 24
	if uint32(bB) < uint32(bA) {
		goto aN
	}
	aT = bB
aO:
	m.StepsLeft = b - 1
	dy = Fn5675(m, aT)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, _consts[3]))
	U = base.B2i32(dy == 0)
	V = aT
	W = bz
	au = dz
	goto au
aN:
	aT = bA
	goto aO
av:
	if U != 0 {
		I = as
		bF = U
		goto aA
	}
	m.StepsLeft = b - 1
	bC = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bC
	av = bC
	goto aw
ax:
	m.StepsLeft = b - 1
	dC = Fn5521(m, av, au, 5, V)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aW = av
		aX = U
		aY = V
		aZ = 0
		goto e
	}
	X = dC
	goto ay
az:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(X+16))) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(X+12))) = bE
	bI = X
	goto aL
aB:
	m.StepsLeft = b - 1
	bG = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bG
	aw = bG
	goto aC
aD:
	m.StepsLeft = b - 1
	dH = Fn5521(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dI = m.G1
	if dI == bH {
		aW = I
		aX = aw
		aY = V
		aZ = bH
		goto e
	}
	J = dH
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	aU = J + 16
	goto aG
aH:
	ax = 1
	m.StepsLeft = b - 1
	dL = Fn5723(m, ax, I, ax, ax)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == ax {
		aW = I
		aX = J
		aY = aU
		aZ = 2
		goto e
	}
	aV = dL
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(dO)
	goto aK
aM:
	m.G0 = W + 16
	bJ = bI
	goto i
B:
	bL = 1
	m.StepsLeft = b - 1
	d1 = Fn9433(m, ay, 16914050, bL)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bL {
		l = c
		n = d
		o = ay
		p = i
		q = Q
		r = R
		s = j
		t = 2
		goto a
	}
	e = d1
	goto C
D:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = bM
	aa = base.B2i32(bM&8192 == 0)
	goto E
F:
	if aa == 0 {
		goto aP
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 <= 0 {
		al = Z
		am = i
		an = aa
		ao = j
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a0 = d6
aQ:
	d7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	az = d7
	ab = a0
	goto G
aP:
	if Z&4161536 != 0 {
		a0 = d
		goto aQ
	}
	al = Z
	am = i
	an = aa
	ao = j
	goto d
H:
	a1 = 0
	d9 = m.G1
	if d9 == 2 {
		goto aR
	}
	aA = az
	aB = a1
	ac = a1
aS:
	eh = m.G1
	if eh == 2 {
		goto aT
	}
	v = a1
aU:
	eo = m.G1
	bN = 0
	if base.B2i32(eo == bN)|base.B2i32(v == bN) != 0 {
		goto aV
	}
	aC = aA
aW:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(v == 1) != 0 {
		goto aX
	}
	f = aC
aY:
	eu = m.G1
	if eu == 0 {
		goto aZ
	}
	ad = aB
a0:
	ew = m.G1
	if ad != 0 {
		goto a1
	}
	bP = 1
a2:
	if bP != 0 {
		goto a3
	}
	K = ad
a4:
	eA = m.G1
	if eA == 0 {
		goto a5
	}
	a4 = ac
a6:
	eC = m.G1
	if eC|a4 == 0 {
		goto a7
	}
	aD = a4
a8:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(v == 3) != 0 {
		goto a9
	}
	aE = K
ba:
	eG = m.G1
	if eG == 0 {
		goto bb
	}
	ae = aE
	a5 = aD
bc:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(v == 4) != 0 {
		goto bd
	}
	af = a5
be:
	eK = m.G1
	if eK == 0 {
		goto bf
	}
	a6 = ae
bg:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(v == 5) != 0 {
		goto bh
	}
	a7 = a6
bi:
	eP = m.G1
	if a7 != 0 {
		goto bj
	}
	bT = 1
bk:
	if bT == 0 {
		aF = f
		goto f
	}
	bU = a7
	bV = af
bl:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(v == 6) != 0 {
		goto bm
	}
	bW = f
bn:
	aF = bW
f:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e3 = m.G1
	if e3 == 1 {
		l = c
		n = d
		o = az
		p = i
		q = ab
		r = e
		s = j
		t = 3
		goto a
	}
	L = bX
	goto I
aR:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(a2)))
	ef = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	aA = ee
	aB = eg
	ac = ef
	goto aS
b:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = C
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = z
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = B
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	bX = 0
	goto j
aT:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	v = en
	goto aU
aV:
	a3 = 0
	m.StepsLeft = b - 1
	ep = Fn10856(m, aA, 2865, a3, a3)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		z = aA
		A = aB
		B = ac
		C = a3
		goto b
	}
	aC = ep
	goto aW
aX:
	m.StepsLeft = b - 1
	es = Fn9460(m, aC)
	a = m.M
	b = m.StepsLeft
	bO = 1
	et = m.G1
	if et == bO {
		z = aC
		A = aB
		B = ac
		C = bO
		goto b
	}
	f = es
	goto aY
aZ:
	m.StepsLeft = b - 1
	ev = Fn4546(m)
	a = m.M
	b = m.StepsLeft
	ad = ev
	goto a0
a1:
	bP = ew
	goto a2
a3:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(v == 2) != 0 {
		goto bp
	}
	bQ = ad
bq:
	K = bQ
	goto a4
bp:
	m.StepsLeft = b - 1
	ey = Fn4542(m)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		z = f
		A = ad
		B = ac
		C = 2
		goto b
	}
	bQ = ey
	goto bq
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(K+12)))
	a4 = base.B2i32(eB != 1)
	goto a6
a7:
	m.StepsLeft = b - 1
	bR = Fn4481(m, K)
	a = m.M
	b = m.StepsLeft
	bS = base.B2i32(bR == 0)
	if bR == 0 {
		ae = K
		a5 = bS
		goto bc
	}
	aD = bS
	goto a8
a9:
	m.StepsLeft = b - 1
	eE = Fn9409(m, f)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		z = f
		A = K
		B = aD
		C = 3
		goto b
	}
	aE = eE
	goto ba
bb:
	if aE == 0 {
		bU = aE
		bV = aD
		goto bl
	}
	aF = f
	goto f
bd:
	m.StepsLeft = b - 1
	eI = Fn4486(m, f)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		z = f
		A = ae
		B = a5
		C = 4
		goto b
	}
	af = eI
	goto be
bf:
	eL = base.B2i32(ae == af)
	if ae == af {
		aF = f
		goto f
	}
	a6 = eL
	goto bg
bh:
	m.StepsLeft = b - 1
	eN = Fn9409(m, f)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		z = f
		A = a6
		B = af
		C = 5
		goto b
	}
	a7 = eN
	goto bi
bj:
	bT = eP
	goto bk
bm:
	m.StepsLeft = b - 1
	eR = Fn9554(m, f)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		z = f
		A = bU
		B = bV
		C = 6
		goto b
	}
	bW = eR
	goto bn
bo:
	bX = aF
	goto j
J:
	e5 = m.G1
	if e5 == 2 {
		goto br
	}
	a9 = e
	aG = L
bs:
	fc = m.G1
	if fc == 2 {
		goto bt
	}
	ba = 0
bu:
	fj = m.G1
	bZ = 0
	if base.B2i32(fj == bZ)|base.B2i32(ba == bZ) != 0 {
		goto bv
	}
	bb = aG
bw:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(ba == 1) != 0 {
		goto bx
	}
k:
	fy = m.G1
	if fy == 1 {
		l = c
		n = d
		o = L
		p = i
		q = ab
		r = e
		s = j
		t = 4
		goto a
	}
	goto K
br:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(bY)))
	fb = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	a9 = fa
	aG = fb
	goto bs
l:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b2
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = a9
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 8
	goto k
bt:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	ba = fi
	goto bu
bv:
	m.StepsLeft = b - 1
	fk = Fn4484(m, aG)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		b1 = aG
		b2 = 0
		goto l
	}
	bb = fk
	goto bw
bx:
	m.StepsLeft = b - 1
	fn = Fn4516(m, a9, bb)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	fo = m.G1
	if fo == b0 {
		b1 = bb
		b2 = b0
		goto l
	}
	goto k
L:
	m.StepsLeft = b - 1
	fA = Fn9521(m, e, L)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		l = c
		n = d
		o = L
		p = i
		q = ab
		r = e
		s = j
		t = 5
		goto a
	}
	b4 = fA
	goto M
N:
	b5 = 1
	b6 = 4
	w = c + 20
	goto O
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7&8192 == 0 {
		goto by
	}
	if uint32(int32(uint32(b7)>>15)&127) <= uint32(k) {
		al = k
		am = d
		an = u
		ao = w
		goto d
	}
	b8 = d
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(b8+u)))
	aH = fG
	goto R
by:
	fE = *(*int32)(unsafe.Add(a, uint32(d)))
	if fE <= k {
		al = k
		am = bc
		an = u
		ao = w
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(w)))
	b8 = fF
	goto bz
S:
	bd = 0
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	aI = aH
	aJ = bd
	ag = bd
bB:
	fQ = m.G1
	if fQ == 2 {
		goto bC
	}
	x = bd
bD:
	fX = m.G1
	b9 = 0
	if base.B2i32(fX == b9)|base.B2i32(x == b9) != 0 {
		goto bE
	}
	aK = aI
bF:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(x == 1) != 0 {
		goto bG
	}
	g = aK
bH:
	f3 = m.G1
	if f3 == 0 {
		goto bI
	}
	ah = aJ
bJ:
	f5 = m.G1
	if ah != 0 {
		goto bK
	}
	cb = 1
bL:
	if cb != 0 {
		goto bM
	}
	N = ah
bN:
	f9 = m.G1
	if f9 == 0 {
		goto bO
	}
	bg = ag
bP:
	gb = m.G1
	if gb|bg == 0 {
		goto bQ
	}
	aL = bg
bR:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(x == 3) != 0 {
		goto bS
	}
	aM = N
bT:
	gf = m.G1
	if gf == 0 {
		goto bU
	}
	ai = aM
	bh = aL
bV:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(x == 4) != 0 {
		goto bW
	}
	aj = bh
bX:
	gj = m.G1
	if gj == 0 {
		goto bY
	}
	bi = ai
bZ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(x == 5) != 0 {
		goto b0
	}
	bj = bi
b1:
	gp = m.G1
	if bj != 0 {
		goto b2
	}
	cf = 1
b3:
	if cf == 0 {
		aN = g
		goto g
	}
	cg = bj
	ch = aj
b4:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(x == 6) != 0 {
		goto b5
	}
	ci = g
b6:
	aN = ci
g:
	gt = m.G1
	if gt == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gD = m.G1
	if gD == 1 {
		l = c
		n = d
		o = k
		p = aH
		q = u
		r = e
		s = w
		t = 6
		goto a
	}
	ak = cj
	goto T
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(be)))
	fO = *(*int32)(unsafe.Add(a, uint32(be)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(be)+4))
	aI = fN
	aJ = fP
	ag = fO
	goto bB
c:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = G
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = D
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = F
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	cj = 0
	goto m
bC:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	x = fW
	goto bD
bE:
	bf = 0
	m.StepsLeft = b - 1
	fY = Fn10856(m, aI, 2865, bf, bf)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		D = aI
		E = aJ
		F = ag
		G = bf
		goto c
	}
	aK = fY
	goto bF
bG:
	m.StepsLeft = b - 1
	f1 = Fn9460(m, aK)
	a = m.M
	b = m.StepsLeft
	ca = 1
	f2 = m.G1
	if f2 == ca {
		D = aK
		E = aJ
		F = ag
		G = ca
		goto c
	}
	g = f1
	goto bH
bI:
	m.StepsLeft = b - 1
	f4 = Fn4546(m)
	a = m.M
	b = m.StepsLeft
	ah = f4
	goto bJ
bK:
	cb = f5
	goto bL
bM:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(x == 2) != 0 {
		goto b8
	}
	cc = ah
b9:
	N = cc
	goto bN
b8:
	m.StepsLeft = b - 1
	f7 = Fn4542(m)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		D = g
		E = ah
		F = ag
		G = 2
		goto c
	}
	cc = f7
	goto b9
bO:
	ga = *(*int32)(unsafe.Add(a, uint32(N+12)))
	bg = base.B2i32(ga != 1)
	goto bP
bQ:
	m.StepsLeft = b - 1
	cd = Fn4481(m, N)
	a = m.M
	b = m.StepsLeft
	ce = base.B2i32(cd == 0)
	if cd == 0 {
		ai = N
		bh = ce
		goto bV
	}
	aL = ce
	goto bR
bS:
	m.StepsLeft = b - 1
	gd = Fn9409(m, g)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		D = g
		E = N
		F = aL
		G = 3
		goto c
	}
	aM = gd
	goto bT
bU:
	if aM == 0 {
		cg = aM
		ch = aL
		goto b4
	}
	aN = g
	goto g
bW:
	m.StepsLeft = b - 1
	gh = Fn4486(m, g)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		D = g
		E = ai
		F = bh
		G = 4
		goto c
	}
	aj = gh
	goto bX
bY:
	gk = base.B2i32(ai == aj)
	if ai == aj {
		aN = g
		goto g
	}
	bi = gk
	goto bZ
b0:
	m.StepsLeft = b - 1
	gm = Fn9409(m, g)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		D = g
		E = bi
		F = aj
		G = 5
		goto c
	}
	bj = gm
	goto b1
b2:
	cf = gp
	goto b3
b5:
	m.StepsLeft = b - 1
	gr = Fn9554(m, g)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		D = g
		E = cg
		F = ch
		G = 6
		goto c
	}
	ci = gr
	goto b6
b7:
	cj = aN
	goto m
U:
	m.StepsLeft = b - 1
	gF = Fn9433(m, e, 16994869, 2)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		l = c
		n = d
		o = k
		p = ak
		q = u
		r = e
		s = w
		t = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	gI = Fn9521(m, e, ak)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		l = c
		n = d
		o = k
		p = ak
		q = u
		r = e
		s = w
		t = 8
		goto a
	}
	bl = gI
	goto X
Y:
	k = k + 1
	bc = bl
	u = u + 4
	goto P
Z:
	ck = 1
	m.StepsLeft = b - 1
	gM = Fn9433(m, e, 16914010, ck)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == ck {
		l = c
		n = d
		o = al
		p = am
		q = an
		r = e
		s = ao
		t = 9
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return e
}
func Fn4062(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aL, aM, aN, aO, aP, c, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, f, D, ac, ad, ae, af, ag, ah, ai, aj, ak, a1, a2, a3 int32
	var a4, a5, a6, a7, t, a8, a9, al, E, ba, F, am, G, i, l, bb int32
	var an, n, ao, H, o, ap, aq, p, u, ar, bc, as, bd, at, au, h int32
	var v, w, be, av, aw, bf, ax, ay, az, I, bg, aA, bh, bi, x, bj int32
	var bk, J, K, bl, q, bm, y, g, aB, L, r, j, k, bn, bo, bp int32
	var bq, aC, aD, br, z, N, bs, bt, bu, bv, bw, bx, A, by, bz, bA int32
	var bB, B, O, P, Q, bC, bD, bE, bF, bG, bH, bI, bJ, aE, aF, bK int32
	var bL, aG, bM, bN, bO, bP, bQ, bR, bS, C, bT, bU, bV, aH, aI, bW int32
	var R, bX, bY, S, bZ, b0, b1, T, b2, aJ, b3, aK, b4, s, b5, U int32
	var V, W, X, Y, Z, aa, ab, b6, b7, b8, b9, ca, cb, d, cc, cd int32
	var ce int32
	e = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	f = l0
	D = l1
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	ah = e
	ai = e
	aj = e
	ak = e
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	t = e
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	am = ae
	G = af
	i = ai
	l = aj
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	an = am
	n = G
	ao = ag
	H = ak
l:
	o = D
	ap = ac
	aq = ad
	p = an
	u = ao
	ar = ah
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto n
	}
	h = ap
	v = aq
	w = ar
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	I = v
q:
	bg = m.G1
	aA = 0
	if base.B2i32(bg == aA)|base.B2i32(t == aA) != 0 {
		goto r
	}
	x = I
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	q = x
a:
	bm = m.G1
	if bm != 0 {
		goto u
	}
	y = f + 20
v:
	g = o
	aB = h
	L = q
	r = p
	j = u
	k = w
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto x
	}
	z = aB
	N = L
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	R = N
A:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	S = z
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
	T = k
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	s = g
b:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 44
	aP = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aQ
	D = a0
	ac = aR
	ad = aS
	ae = aT
	af = aU
	ag = aV
	ah = aX
	ai = aW
	aj = aY
	ak = aZ
	goto f
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ab
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = H
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 44
	m.StepsLeft = b
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	t = a7
	goto h
i:
	a9 = m.G0
	al = a9 - 16
	m.G0 = al
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E&8192 != 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f+12)))
	F = ba
I:
	am = E
	G = base.B2i32(F < 2)
	i = al
	l = F
	goto j
H:
	F = int32(uint32(E)>>15) & 127
	goto I
k:
	if G != 0 {
		s = D
		goto b
	}
	an = 4
	n = f + 12
	ao = 1
	H = f + 20
	goto l
n:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&8192 != 0 {
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	at = bd
K:
	au = *(*int32)(unsafe.Add(a, uint32(at+p)))
	h = au
	v = base.B2i32(au == 0)
	w = as
	goto o
J:
	at = n
	goto K
p:
	if v != 0 {
		q = v
		goto a
	}
	av = h & 3
	if av != 0 {
		q = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = base.B2i32(aw&31 != 5)
	if aw&31 != 5 {
		q = bf
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	az = base.B2i32(ax != ay)
	if ax != ay {
		q = az
		goto a
	}
	I = az
	goto q
r:
	m.StepsLeft = b - 1
	bh = Fn9531(m, o, h)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		U = o
		V = h
		W = I
		X = p
		Y = u
		Z = w
		aa = l
		ab = 0
		goto c
	}
	x = bh
	goto s
t:
	bk = base.B2i32(x < 0)
	if x < 0 {
		goto L
	}
	J = o
M:
	K = u + 1
	bl = base.B2i32(l != K)
	if l != K {
		o = J
		ap = bl
		aq = bk
		p = p + 4
		u = K
		ar = w
		goto m
	}
	s = J
	goto b
L:
	J = h
	goto M
u:
	y = l
	goto v
x:
	if k&8192 == 0 {
		goto N
	}
	bq = base.B2i32(uint32(int32(uint32(k)>>15)&127) <= uint32(j))
	if uint32(int32(uint32(k)>>15)&127) <= uint32(j) {
		s = g
		goto b
	}
	aC = n
	aD = bq
O:
	br = *(*int32)(unsafe.Add(a, uint32(aC+r)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = br
	z = i + 12
	N = aD
	goto y
N:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if bo <= j {
		s = g
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	aC = bp
	aD = L
	goto O
z:
	bt = m.G1
	if bt == 2 {
		goto P
	}
	B = g
	O = 135
	P = 1
	Q = z
Q:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto R
	}
	aE = 0
S:
	if base.B2i32(bC == 0)|base.B2i32(aE == 0) != 0 {
		goto T
	}
	aG = B
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = 1
	bW = m.G1
	if bW == aI {
		U = g
		V = z
		W = N
		X = r
		Y = j
		Z = k
		aa = y
		ab = aI
		goto c
	}
	R = aH
	goto A
P:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = by
	O = bz
	P = bA
	Q = bB
	goto Q
W:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	aH = 0
	goto d
R:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aE = bJ
	goto S
T:
	aF = 1
	m.StepsLeft = b - 1
	bK = Fn10770(m, B, O, P, Q, aF)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aF {
		goto W
	}
	aG = bK
	goto U
V:
	aH = aG
	goto d
B:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = bY
	goto C
D:
	m.StepsLeft = b - 1
	b0 = Fn4112(m, R, g, S)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		U = g
		V = S
		W = R
		X = r
		Y = j
		Z = k
		aa = y
		ab = 2
		goto c
	}
	T = b0
	goto E
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b3 = base.B2i32(T < 0)
	if T < 0 {
		goto X
	}
	aK = g
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	g = aK
	aB = b3
	L = aJ
	r = r + 4
	j = j + 1
	k = b4
	goto w
X:
	aK = aJ
	goto Y
G:
	m.G0 = i + 16
	m.StepsLeft = b
	return s
}
func Fn4065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aL, aM, aN, aO, aP, c, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, f, D, ac, ad, ae, af, ag, ah, ai, aj, ak, a1, a2, a3 int32
	var a4, a5, a6, a7, t, a8, a9, al, E, ba, F, am, G, i, l, bb int32
	var an, n, ao, H, o, ap, aq, p, u, ar, bc, as, bd, at, au, h int32
	var v, w, be, av, aw, bf, ax, ay, az, I, bg, aA, bh, bi, x, bj int32
	var bk, J, K, bl, q, bm, y, g, aB, L, r, j, k, bn, bo, bp int32
	var bq, aC, aD, br, z, N, bs, bt, bu, bv, bw, bx, A, by, bz, bA int32
	var bB, B, O, P, Q, bC, bD, bE, bF, bG, bH, bI, bJ, aE, aF, bK int32
	var bL, aG, bM, bN, bO, bP, bQ, bR, bS, C, bT, bU, bV, aH, aI, bW int32
	var R, bX, bY, S, bZ, b0, b1, T, b2, aJ, b3, aK, b4, s, b5, U int32
	var V, W, X, Y, Z, aa, ab, b6, b7, b8, b9, ca, cb, d, cc, cd int32
	var ce int32
	e = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	f = l0
	D = l1
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	ah = e
	ai = e
	aj = e
	ak = e
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	t = e
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	am = ae
	G = af
	i = ai
	l = aj
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	an = am
	n = G
	ao = ag
	H = ak
l:
	o = D
	ap = ac
	aq = ad
	p = an
	u = ao
	ar = ah
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto n
	}
	h = ap
	v = aq
	w = ar
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	I = v
q:
	bg = m.G1
	aA = 0
	if base.B2i32(bg == aA)|base.B2i32(t == aA) != 0 {
		goto r
	}
	x = I
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	q = x
a:
	bm = m.G1
	if bm != 0 {
		goto u
	}
	y = f + 20
v:
	g = o
	aB = h
	L = q
	r = p
	j = u
	k = w
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto x
	}
	z = aB
	N = L
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	R = N
A:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	S = z
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
	T = k
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	s = g
b:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 44
	aP = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aQ
	D = a0
	ac = aR
	ad = aS
	ae = aT
	af = aU
	ag = aV
	ah = aX
	ai = aW
	aj = aY
	ak = aZ
	goto f
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ab
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = H
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 44
	m.StepsLeft = b
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	t = a7
	goto h
i:
	a9 = m.G0
	al = a9 - 16
	m.G0 = al
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E&8192 != 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f+12)))
	F = ba
I:
	am = E
	G = base.B2i32(F < 2)
	i = al
	l = F
	goto j
H:
	F = int32(uint32(E)>>15) & 127
	goto I
k:
	if G != 0 {
		s = D
		goto b
	}
	an = 4
	n = f + 12
	ao = 1
	H = f + 20
	goto l
n:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&8192 != 0 {
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	at = bd
K:
	au = *(*int32)(unsafe.Add(a, uint32(at+p)))
	h = au
	v = base.B2i32(au == 0)
	w = as
	goto o
J:
	at = n
	goto K
p:
	if v != 0 {
		q = v
		goto a
	}
	av = h & 3
	if av != 0 {
		q = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = base.B2i32(aw&31 != 5)
	if aw&31 != 5 {
		q = bf
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	az = base.B2i32(ax != ay)
	if ax != ay {
		q = az
		goto a
	}
	I = az
	goto q
r:
	m.StepsLeft = b - 1
	bh = Fn9531(m, o, h)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		U = o
		V = h
		W = I
		X = p
		Y = u
		Z = w
		aa = l
		ab = 0
		goto c
	}
	x = bh
	goto s
t:
	bk = base.B2i32(0 < x)
	if 0 < x {
		goto L
	}
	J = o
M:
	K = u + 1
	bl = base.B2i32(l != K)
	if l != K {
		o = J
		ap = bl
		aq = bk
		p = p + 4
		u = K
		ar = w
		goto m
	}
	s = J
	goto b
L:
	J = h
	goto M
u:
	y = l
	goto v
x:
	if k&8192 == 0 {
		goto N
	}
	bq = base.B2i32(uint32(int32(uint32(k)>>15)&127) <= uint32(j))
	if uint32(int32(uint32(k)>>15)&127) <= uint32(j) {
		s = g
		goto b
	}
	aC = n
	aD = bq
O:
	br = *(*int32)(unsafe.Add(a, uint32(aC+r)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = br
	z = i + 12
	N = aD
	goto y
N:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if bo <= j {
		s = g
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	aC = bp
	aD = L
	goto O
z:
	bt = m.G1
	if bt == 2 {
		goto P
	}
	B = g
	O = 135
	P = 1
	Q = z
Q:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto R
	}
	aE = 0
S:
	if base.B2i32(bC == 0)|base.B2i32(aE == 0) != 0 {
		goto T
	}
	aG = B
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = 1
	bW = m.G1
	if bW == aI {
		U = g
		V = z
		W = N
		X = r
		Y = j
		Z = k
		aa = y
		ab = aI
		goto c
	}
	R = aH
	goto A
P:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = by
	O = bz
	P = bA
	Q = bB
	goto Q
W:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	aH = 0
	goto d
R:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aE = bJ
	goto S
T:
	aF = 1
	m.StepsLeft = b - 1
	bK = Fn10770(m, B, O, P, Q, aF)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aF {
		goto W
	}
	aG = bK
	goto U
V:
	aH = aG
	goto d
B:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = bY
	goto C
D:
	m.StepsLeft = b - 1
	b0 = Fn4112(m, R, g, S)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		U = g
		V = S
		W = R
		X = r
		Y = j
		Z = k
		aa = y
		ab = 2
		goto c
	}
	T = b0
	goto E
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b3 = base.B2i32(0 < T)
	if 0 < T {
		goto X
	}
	aK = g
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	g = aK
	aB = b3
	L = aJ
	r = r + 4
	j = j + 1
	k = b4
	goto w
X:
	aK = aJ
	goto Y
G:
	m.G0 = i + 16
	m.StepsLeft = b
	return s
}
func Fn4108(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, b, c, J, K int32
	var L, ak, al, am, an, ao, ap, aq, k, ar, s, N, as, t, O, at int32
	var au, u, P, l, v, g, Q, av, aw, h, w, ax, R, ay, az, n int32
	var aA, x, y, aB, S, o, z, aC, A, T, B, aD, U, aE, p, q int32
	var aF, r, aG, aH, V, aI, C, aJ, i, W, aK, X, aL, D, E, aM int32
	var aN, aO, Y, aP, aQ, Z, F, G, H, I, aR, aS, aT, aU, aV, aW int32
	var j, aX, aY, aZ int32
	e = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	b = l0
	c = l1
	J = e
	K = e
	L = e
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	k = e
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	l = J
	v = K
	g = L
	Q = e
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	h = v
	w = g
m:
	ax = m.G1
	R = 0
	if base.B2i32(ax == R)|base.B2i32(k == R) != 0 {
		goto n
	}
	n = w
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	o = h
	z = n
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	p = l
	q = z
s:
	aF = m.G1
	if aF == 0 {
		goto t
	}
	r = p
u:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	C = q
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	i = r
	W = C
y:
	aK = m.G1
	if aK == 0 {
		goto z
	}
	D = o
	E = W
A:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	Y = i
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
a:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
F:
	m.StepsLeft = d
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = af
	c = ag
	J = ah
	K = aj
	L = ai
	goto g
c:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = I
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 20
	m.StepsLeft = d
	return
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto i
j:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&31 != 26 {
		goto b
	}
	if s&127002 == 53274 {
		goto b
	}
	if s&131072 != 0 {
		goto G
	}
	N = 1610612736
H:
	t = N
I:
	O = 66584576
	if t&O != O {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at+16))))
	u = au - 12
K:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	l = u
	v = P
	g = int32(uint32(u) >> 2)
	Q = base.B2i32(P&16384 == 0)
	goto k
b:
	as = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = as
	goto I
G:
	N = 1879048193
	goto H
J:
	u = int32(uint32(t)>>17) & 508
	goto K
l:
	if Q != 0 {
		o = v
		z = g
		goto q
	}
	aw = base.B2i32(uint32(c) <= uint32(g))
	if uint32(c) <= uint32(g) {
		goto a
	}
	h = b + 12
	w = aw
	goto m
n:
	m.StepsLeft = d - 1
	ay = Fn5619(m, c, 4)
	a = m.M
	d = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = l
		G = h
		H = w
		I = 0
		goto c
	}
	n = ay
	goto o
p:
	x = l & -4
	if x == 0 {
		goto d
	}
	if x == 0 {
		goto d
	}
	base.MemoryCopy(m, n, h, x)
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y&16384 == 0 {
		goto L
	}
	S = int32(uint32(y)>>15) & 511
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b+12))) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = y & -16385
	goto a
L:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	S = aB
	goto M
r:
	A = b + 12
	T = base.B2i32(uint32(z) < uint32(c))
	if T != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(A)))
		p = aE
		q = T
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o&-16760833 | c<<15 | 16384
	B = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if B == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if c == 0 {
		goto e
	}
	U = c << 2
	if U == 0 {
		goto e
	}
	base.MemoryCopy(m, A, B, U)
e:
	m.StepsLeft = d - 1
	Fn5720(m, B, aD<<2)
	a = m.M
	d = m.StepsLeft
	goto a
t:
	if p != 0 {
		i = p
		W = q
		goto y
	}
	r = b + 16
	goto u
v:
	m.StepsLeft = d - 1
	aH = Fn5619(m, c, 4)
	a = m.M
	d = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		F = r
		G = o
		H = q
		I = V
		goto c
	}
	C = aH
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	goto a
z:
	if c == i {
		goto a
	}
	X = b + 16
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	D = aL
	E = X
	goto A
B:
	m.StepsLeft = d - 1
	aN = Fn5718(m, D, c, 4, i)
	a = m.M
	d = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		F = i
		G = D
		H = E
		I = 2
		goto c
	}
	Y = aN
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	goto a
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&16384 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = c
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z&-16744449 | c<<15
	m.StepsLeft = d
	return
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aL, aM, aN, aO, aP, d, aQ, aR, aS, aT, aU, aV, aW, g, l int32
	var ac, ad, ae, af, y, aX, aY, aZ, a0, a1, a2, a3, p, a4, a5, z int32
	var A, ag, a6, a7, ah, ai, aj, ak, n, B, al, h, e, a8, am, a9 int32
	var q, r, ba, an, bb, bc, c, bd, ao, be, ap, s, i, t, bf, aq int32
	var bg, u, bh, ar, v, C, w, D, as, E, bi, at, au, av, F, aw int32
	var ax, G, H, I, ay, J, K, L, bj, az, bk, bl, bm, aA, aB, N int32
	var O, P, bn, aC, bo, aD, aE, aF, Q, bp, bq, br, aG, aH, bs, R int32
	var S, T, U, V, W, bt, bu, bv, bw, bx, by, f, bz, bA, bB int32
	var bC, X, bD, j, x, Y, bE, aI, aJ, o, Z, aa, aK, ab int64
	k = 0
	aL = m.G1
	if aL == 2 {
		goto c
	}
	g = l0
	l = l1
	ac = k
	ad = k
	X = 0
	ae = k
	af = k
	y = k
d:
	aX = m.G1
	if aX == 2 {
		goto e
	}
	p = k
f:
	a4 = m.G1
	if a4 == 0 {
		goto g
	}
	n = g
	B = ac
	al = ad
	h = ae
	e = af
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	q = B
	r = al
j:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(p == an) != 0 {
		goto k
	}
	c = r
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	s = l
	i = q
	j = X
	t = y
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	u = s
	x = j
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	J = n
	K = u
	L = i
	Z = x
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	aB = J
v:
	N = aB
	O = K
	P = L
	aa = Z
b:
	bn = m.G1
	if bn != 0 {
		goto w
	}
	aC = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aC
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bo
x:
	aE = O
	aF = P
	aK = aa
	Q = aD
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	aG = Q
A:
	aH = aG
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 36
	aP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aQ
	l = aW
	ac = aR
	ad = aS
	X = bC
	ae = aT
	af = aU
	y = aV
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = W
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 36
	m.StepsLeft = b
	return 0
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	p = a3
	goto f
g:
	a5 = m.G0
	z = a5 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A&16384 == 0 {
		goto D
	}
	ah = int32(uint32(A) >> 15)
	ai = ah
	aj = ah & 511
	ak = g + 12
E:
	n = ak
	B = A
	al = ai
	h = z
	e = aj
	goto h
D:
	ag = g + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ai = ag
	aj = a6
	ak = a7
	goto E
i:
	am = 1
	if e == 0 {
		aH = am - l<<(uint(am)%32)
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[17]))
	q = int32(uint32(B)>>13) & 1
	r = a9
	goto j
k:
	m.StepsLeft = b - 1
	bb = Fn4097(m, r, e, q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		R = n
		S = l
		T = q
		U = r
		ab = X
		V = y
		W = 0
		goto a
	}
	c = bb
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&16384 != 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ap = be
G:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(e != 1)
	i = ap
	j = bD - base.I64_extend_i32_u(l)
	t = ao
	goto n
F:
	ap = c + 12
	goto G
o:
	if s != 0 {
		goto H
	}
	if !(0 <= j) {
		*(*int32)(unsafe.Add(a, uint32(c))) = t ^ 8192
		*(*int32)(unsafe.Add(a, uint32(i))) = 0 - base.I32_wrap_i64(j)
		aq = h + 12
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
		bg = *(*int32)(unsafe.Add(a, uint32(aq)))
		aE = s
		aF = i
		aK = j
		Q = bg
		goto y
	}
H:
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(j)
	u = base.B2i32(e < 2)
	x = j >> 32
	goto p
q:
	if u == 0 {
		goto I
	}
	H = u
	I = i
	o = x
J:
	ay = base.B2i32(0 <= o)
	if 0 <= o {
		N = ay
		O = H
		P = I
		aa = o
		goto b
	}
	J = ay
	K = H
	L = I
	Z = o
	goto r
I:
	ar = 4
	v = n + ar
	C = 1
	w = i + ar
	Y = x
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto L
	}
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	aI = bE - 1
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(aI)
	aw = 4
	ax = w + aw
	aJ = aI >> 32
	G = C + 1
	if e != G {
		v = v + aw
		C = G
		w = ax
		Y = aJ
		goto K
	}
	H = G
	I = ax
	o = aJ
	goto J
L:
	D = v
	as = C
	E = w
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	at = 4
	au = D + at
	av = E + at
	F = as + 1
	if F < e {
		D = au
		as = F
		E = av
		goto M
	}
	N = au
	O = F
	P = av
	aa = Y
	goto b
s:
	m.StepsLeft = b - 1
	Fn4114(m, c)
	a = m.M
	b = m.StepsLeft
	az = 1
	bk = m.G1
	if bk == az {
		R = J
		S = K
		T = L
		U = c
		ab = Z
		V = t
		W = az
		goto a
	}
	goto t
u:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bm ^ 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = aA
	goto v
w:
	aD = N
	goto x
z:
	m.StepsLeft = b - 1
	bq = Fn4116(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		R = Q
		S = aE
		T = aF
		U = c
		ab = aK
		V = t
		W = 2
		goto a
	}
	aG = bq
	goto A
C:
	m.G0 = h + 16
	m.StepsLeft = b
	return aH
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, at, au, av, aw, ax, d, ay, az, aA, aB, aC, aD, aE, aF, c int32
	var E, F, Y, Z, aa, ab, ac, aG, aH, aI, aJ, aK, aL, aM, k, aN int32
	var aO, ad, G, ae, aP, aQ, af, H, l, p, q, i, n, ag, aR, h int32
	var I, aS, aT, o, ah, J, K, r, aU, ai, aV, aW, aX, aj, L, N int32
	var O, j, aY, aZ, a0, P, ak, a1, al, Q, am, R, s, f, S, a2 int32
	var T, an, ao, t, u, v, a3, a4, ap, a5, aq, w, ar, U, V, a6 int32
	var x, a7, a8, a9, ba, W, bb, bc, bd, y, z, A, B, C, D, be int32
	var bf, bg, bh, bi, bj, e, bk, bl, bm int32
	var bn, X, bo, as, bp float64
	g = 0
	at = m.G1
	if at == 2 {
		goto c
	}
	c = l0
	E = l1
	F = l2
	Y = g
	Z = g
	aa = g
	ab = g
	X = float64(0)
	ac = g
d:
	aG = m.G1
	if aG == 2 {
		goto e
	}
	k = g
f:
	aN = m.G1
	if aN == 0 {
		goto g
	}
	l = Y
	p = Z
	q = aa
	i = ab
	n = ac
	ag = g
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	J = l
	K = p
	r = q
j:
	aU = m.G1
	ai = 0
	if base.B2i32(aU == ai)|base.B2i32(k == ai) != 0 {
		goto k
	}
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	aj = i
n:
	L = J
	N = K
	O = r
	j = aj
b:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	s = L
	f = N
	S = O
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	t = s
	u = S
	v = j
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aq = c
t:
	w = aq
	ar = t
	U = u
	V = v
u:
	a6 = m.G1
	if a6 != 0 {
		goto v
	}
	x = n + 12
w:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a9 = m.G1
	if a9 == 0 {
		goto z
	}
	W = w
A:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	as = X
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 40
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = *(*float64)(unsafe.Add(a, uint32(d)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ay
	E = aF
	F = az
	Y = aA
	Z = aB
	aa = aC
	ab = aD
	X = bn
	ac = aE
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = D
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = X
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 40
	m.StepsLeft = b
	return float64(0)
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = aM
	goto f
g:
	aO = m.G0
	ad = aO - 16
	m.G0 = ad
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = G & 16384
	if ae != 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = aP
	H = aQ
F:
	l = H
	p = af
	q = base.B2i32(H == 0)
	i = G
	n = ad
	ag = ae
	goto h
E:
	af = c + 12
	H = int32(uint32(G)>>15) & 511
	goto F
i:
	if q != 0 {
		L = l
		N = p
		O = q
		j = i
		goto b
	}
	h = l
	I = l<<2 + p - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 1 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if aS == 0 {
		h = h - 1
		I = I - 4
		goto G
	}
H:
	if ag == 0 {
		goto I
	}
	o = int32(uint32(i)>>15) & 511
J:
	ah = base.B2i32(uint32(o) <= uint32(h))
	if uint32(o) <= uint32(h) {
		L = ah
		N = o
		O = h
		j = i
		goto b
	}
	J = ah
	K = o
	r = h
	goto j
I:
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = aT
	goto J
k:
	m.StepsLeft = b - 1
	Fn4108(m, c, r)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		y = c
		z = J
		A = K
		B = r
		C = i
		D = 0
		goto a
	}
	goto l
m:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = aX
	goto n
o:
	if j&16384 != 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	P = aZ
	ak = a0
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(P<<2+ak-4)))
	al = P<<5 - base.I32_clz(a1)
	Q = al - 128
	am = Q & (Q >> 31)
	if 32 < Q {
		goto M
	}
	R = am
N:
	s = base.B2i32(R == 0)
	f = R
	S = am
	goto p
K:
	P = int32(uint32(j)>>15) & 511
	ak = c + 12
	goto L
M:
	R = al - 160
	goto N
q:
	if s != 0 {
		w = c
		ar = s
		U = S
		V = j
		goto u
	}
	T = 31
	an = f >> (uint(T) % 32)
	ao = f ^ an - an
	t = ao & T
	u = int32(uint32(f) >> (uint(T) % 32))
	v = int32(uint32(ao) >> 5)
	goto r
s:
	m.StepsLeft = b - 1
	a4 = Fn4191(m, c, u, v, t)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a5 = m.G1
	if a5 == ap {
		y = c
		z = t
		A = f
		B = u
		C = v
		D = ap
		goto a
	}
	aq = a4
	goto t
v:
	x = ar
	goto w
x:
	m.StepsLeft = b - 1
	Fn4185(m, w, E, x, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		y = w
		z = x
		A = f
		B = U
		C = V
		D = 2
		goto a
	}
	goto y
z:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	W = ba
	goto A
B:
	m.StepsLeft = b - 1
	bo = Fn4157(m, W)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		y = W
		z = x
		A = f
		B = U
		C = V
		D = 3
		goto a
	}
	as = bo
	goto C
D:
	m.StepsLeft = b - 1
	bp = Fn12506(m, as, f-F)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 16
	m.StepsLeft = b
	return bp
}
func Fn4573(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, A, B, C, D, E, F, G, n, H, I, J, K, L, N, O int32
	var c, P, Q, g, R, o, S, p, T, U, V, W, X, Y, Z, h int32
	var aa, ab, ac, ad, ae, af, ag, ah, q, ai, aj, r, ak, al, am, an int32
	var ao, ap, s, aq, ar, as, at, au, t, av, k, aw, u, ax, ay, i int32
	var az, aA, v, aB, w, aC, aD, j, aE, x, aF, aG, y, aH, aI, f int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, d, e, bi, bj, bk, bl, bm, z, bn, bo, bp, bq, br int32
	_, _, _, _, _, _, _, _, _, _ = aK, aR, aU, aX, a0, a3, a6, a9, bc, bf
	l = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	n = l
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	c = l
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	g = n
h:
	R = m.G1
	if g != 0 {
		goto i
	}
	o = 1
j:
	if o != 0 {
		goto k
	}
	u = g
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	i = u
n:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(c == 1) != 0 {
		goto o
	}
	w = i
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	j = w
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(c == 2) != 0 {
		goto s
	}
	y = j
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	f = y
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(c == 4) != 0 {
		goto A
	}
B:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(c == 5) != 0 {
		goto C
	}
D:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(c == 6) != 0 {
		goto E
	}
F:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(c == 7) != 0 {
		goto G
	}
H:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(c == 8) != 0 {
		goto I
	}
J:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(c == 9) != 0 {
		goto K
	}
L:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(c == 10) != 0 {
		goto M
	}
N:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(c == 11) != 0 {
		goto O
	}
P:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(c == 12) != 0 {
		goto Q
	}
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto d
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = e
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + z
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = d
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + z
	m.StepsLeft = b
	return
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	c = O
	goto f
g:
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
	g = Q
	goto h
i:
	o = R
	goto j
k:
	S = m.G1
	p = 0
	if base.B2i32(S == p)|base.B2i32(c == p) != 0 {
		goto U
	}
	k = g
V:
	aw = m.G1
	if aw == 0 {
		goto W
	}
X:
	u = k
	goto l
U:
	T = m.G1
	if T == 2 {
		goto Y
	}
	h = 256
Z:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto aa
	}
	q = 0
ab:
	if base.B2i32(aa == 0)|base.B2i32(q == 0) != 0 {
		goto ac
	}
	r = h
ad:
	ak = m.G1
	if ak == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = m.G1
	if av == 1 {
		d = g
		e = 0
		goto a
	}
	k = t
	goto V
Y:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	h = Z
	goto Z
af:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + s
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = h
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + s
	t = 0
	goto b
aa:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = ah
	goto ab
ac:
	m.StepsLeft = b - 1
	ai = Fn9284(m, 19474048, h)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto af
	}
	r = ai
	goto ad
ae:
	t = r
	goto b
W:
	*(*int32)(unsafe.Add(a, _consts[33])) = k
	goto X
m:
	ay = *(*int32)(unsafe.Add(a, _consts[34]))
	i = ay
	goto n
o:
	m.StepsLeft = b - 1
	aA = Fn4493(m, 20104764, 0, i, 19500144)
	a = m.M
	b = m.StepsLeft
	v = 1
	aB = m.G1
	if aB == v {
		d = i
		e = v
		goto a
	}
	w = aA
	goto p
q:
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	j = aD
	goto r
s:
	x = 1
	m.StepsLeft = b - 1
	aF = Fn4493(m, 20104764, x, j, 19969568)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == x {
		d = j
		e = 2
		goto a
	}
	y = aF
	goto t
u:
	aI = *(*int32)(unsafe.Add(a, _consts[36]))
	f = aI
	goto v
w:
	m.StepsLeft = b - 1
	aK = Fn4493(m, 20104764, 2, f, 19500220)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		d = f
		e = 3
		goto a
	}
	goto x
y:
	aN = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[22])) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[38])) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[40])) = aP
	goto z
A:
	m.StepsLeft = b - 1
	aR = Fn4493(m, 20104764, 3, 16936027, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		d = f
		e = 4
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	aU = Fn4493(m, 20104764, 4, 16931531, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		d = f
		e = 5
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	aX = Fn4493(m, 20104764, 5, 16936044, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		d = f
		e = 6
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	a0 = Fn4493(m, 20104764, 6, 16931548, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		d = f
		e = 7
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	a3 = Fn4493(m, 20104764, 7, 16947843, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		d = f
		e = 8
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	a6 = Fn4493(m, 20104764, 8, 16949901, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		d = f
		e = 9
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	a9 = Fn4493(m, 20104764, 9, 16938462, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		d = f
		e = 10
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	bc = Fn4493(m, 20104764, 10, 16923466, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		d = f
		e = 11
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	bf = Fn4493(m, 20104764, 11, 16927874, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		d = f
		e = 12
		goto a
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[23])) = 12
	goto T
}
func Fn4772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bm, bn, bo, bp, bq, t, br, bs, bt, bu, bv, bw, c, h, aQ int32
	var q, e, d, bx, by, bz, bA, bB, bC, bD, f, bE, bF, F, bG, aR int32
	var au, bH, aS, aT, G, bI, bJ, bK, bL, bM, u, bN, bO, bP, bQ, bR int32
	var bS, r, H, ac, aU, aV, av, bT, bU, bV, bW, bX, bY, bZ, I, b0 int32
	var b1, aW, b2, b3, aw, v, b4, b5, ad, b6, aX, b7, b8, J, b9, ca int32
	var K, cb, cc, aY, cd, ae, ce, cf, cg, ax, ch, ci, cj, af, ag, ah int32
	var ai, aj, ck, cl, cm, cn, co, cp, w, cq, cr, cs, ct, cu, ak, cv int32
	var cw, cx, cy, cz, ay, cA, cB, cC, g, L, aZ, cD, cE, cF, cG, cH int32
	var cI, cJ, N, cK, x, cL, cM, a0, a1, y, z, a2, cN, az, a3, cO int32
	var a4, cP, cQ, cR, a5, cS, O, cT, a6, cU, P, Q, cV, a7, cW, cX int32
	var a8, aA, aB, cY, cZ, al, c0, c1, c2, a9, ba, bb, c3, c4, aC, c5 int32
	var c6, c7, am, an, ao, ap, c8, c9, da, db, dc, dd, aD, de, df, dg int32
	var bc, dh, di, s, dj, R, aE, aF, aG, dk, dl, A, B, dm, dn, do int32
	var p, dp, dq, bd, be, S, aH, T, dr, aq, aI, aJ, ds, dt, du, aK int32
	var dv, bf, dw, ar, U, V, W, X, dx, dy, as, dz, dA, dB, bg, aL int32
	var aM, aN, aO, dC, dD, at, dE, dF, dG, C, Y, Z, aa, ab, dH, dI int32
	var dJ, bh, bi, bj, bk, bl, dK, dL, aP, dM, dN, dO, i, j, k, l int32
	var n, o, dP, dQ, dR, dS, dT, dU, D, dV, dW, dX int32
	E = 0
	bm = m.G1
	if bm == 2 {
		goto j
	}
	c = l0
	h = l1
	aQ = E
	q = E
	e = E
	d = E
k:
	bx = m.G1
	if bx == 2 {
		goto l
	}
	f = E
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	F = aQ
o:
	bG = m.G1
	if F != 0 {
		goto p
	}
	aR = 1
q:
	au = 0
	bH = m.G1
	if base.B2i32(bH == au)|base.B2i32(f == au) != 0 {
		goto r
	}
	aS = au
s:
	if aS != 0 {
		goto t
	}
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	di = m.G1
	if di != 0 {
		goto x
	}
	s = base.B2i32(h == 2)
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	aF = s
	aG = q
A:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	A = aF
	B = aG
D:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	p = e
F:
	dp = m.G1
	if dp == 0 {
		goto G
	}
	S = A
	aH = B
	T = d
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	aJ = aH
J:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	du = m.G1
	if du == 0 {
		goto M
	}
	aK = aJ
N:
	dv = m.G1
	if dv == 0 {
		goto O
	}
	U = S
	V = aK
	W = p
	X = T
d:
	dx = m.G1
	if dx == 0 {
		goto P
	}
	as = c
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	dB = m.G1
	if dB == 0 {
		goto T
	}
	bg = as
	aL = U
	aM = V
	aN = W
	aO = X
U:
	dC = m.G1
	if dC == 0 {
		goto V
	}
	at = bg
W:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	C = at
	Y = aL
	Z = aM
	aa = aN
	ab = aO
e:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	dJ = m.G1
	if dJ == 0 {
		goto ac
	}
	bh = C
	bi = Y
	bj = Z
	bk = aa
	bl = ab
ad:
	dK = m.G1
	if dK == 0 {
		goto ae
	}
	aP = bh
af:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
ah:
	dO = m.G1
	if dO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = br
	h = bw
	aQ = bs
	q = bt
	e = bu
	d = bv
	goto k
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = o
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	m.StepsLeft = b
	return 0
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	f = bD
	goto m
n:
	bF = *(*int32)(unsafe.Add(a, _consts[41]))
	F = base.B2i32(base.B2i32(int32(uint32(bF)>>2)&1 == 0) == 0)
	goto o
p:
	aR = bG
	goto q
r:
	aS = aR
	goto s
t:
	aT = 2
	G = 0
	bI = m.G1
	if bI == aT {
		goto aj
	}
	r = aT
	H = 16986826
	ac = G
	aU = G
	aV = G
	av = G
ak:
	bT = m.G1
	if bT == 2 {
		goto al
	}
	I = G
am:
	b0 = m.G1
	if b0 == 0 {
		goto an
	}
	aw = aU
	v = aV
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	ad = aw
aq:
	b6 = m.G1
	aX = 0
	if base.B2i32(b6 == aX)|base.B2i32(I == aX) != 0 {
		goto ar
	}
	J = ad
as:
	b9 = m.G1
	if b9 == 0 {
		goto at
	}
	K = av
au:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(I == 1) != 0 {
		goto av
	}
	ae = H
aw:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(I == 2) != 0 {
		goto ax
	}
	ax = r
ay:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(I == 3) != 0 {
		goto az
	}
f:
	cj = m.G1
	if cj == 0 {
		goto aA
	}
h:
	ct = m.G1
	if ct == 1 {
		i = c
		j = F
		k = q
		l = e
		n = d
		o = 0
		goto a
	}
	goto u
aj:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	r = bN
	H = bS
	ac = bO
	aU = bP
	aV = bQ
	av = bR
	goto ak
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aj
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ai
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	goto h
al:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	I = bZ
	goto am
an:
	b1 = m.G0
	aW = b1 - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	b2 = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aw = base.B2i32(b3 == 2)
	v = aW
	goto ao
ap:
	if aw != 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[41]))
	if int32(uint32(b5)>>(uint(r)%32))&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ac
	ad = v + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	b7 = Fn11001(m, ad)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		af = r
		ag = H
		ah = ad
		ai = av
		aj = 0
		goto b
	}
	J = b7
	goto as
at:
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	K = ca
	goto au
av:
	m.StepsLeft = b - 1
	cc = Fn4967(m, 0, J, K, H, ac)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cd = m.G1
	if cd == aY {
		af = r
		ag = H
		ah = J
		ai = K
		aj = aY
		goto b
	}
	ae = cc
	goto aw
ax:
	m.StepsLeft = b - 1
	cf = Fn4973(m, r)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		af = r
		ag = ae
		ah = J
		ai = K
		aj = 2
		goto b
	}
	ax = cf
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4972(m, ae, ax)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		af = ax
		ag = ae
		ah = J
		ai = K
		aj = 3
		goto b
	}
	goto f
aA:
	m.G0 = v + 16
	goto h
v:
	ak = 0
	cv = m.G1
	if cv == 2 {
		goto aB
	}
	g = c
	L = ak
	aZ = ak
aC:
	cD = m.G1
	if cD == 2 {
		goto aD
	}
	N = ak
aE:
	cK = m.G1
	if cK != 0 {
		goto aF
	}
	x = base.B2i32(g == 0)
aG:
	cL = m.G1
	if cL == 0 {
		goto aH
	}
	y = L
	z = x
	a2 = ak
aI:
	cN = m.G1
	if cN == 0 {
		goto aJ
	}
aK:
	cO = m.G1
	a4 = 0
	if base.B2i32(cO == a4)|base.B2i32(N == a4) != 0 {
		goto aL
	}
aM:
	cQ = m.G1
	if cQ == 0 {
		goto aN
	}
aO:
	cR = m.G1
	if cR == 0 {
		goto aP
	}
	P = y
	Q = z
g:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(N == 1) != 0 {
		goto aQ
	}
aR:
	cX = m.G1
	if cX == 0 {
		goto aS
	}
	a8 = g
	aA = P
	aB = Q
aT:
	cY = m.G1
	if cY == 0 {
		goto aU
	}
	al = a8
aV:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(N == 2) != 0 {
		goto aW
	}
aX:
	c2 = m.G1
	if c2 == 0 {
		goto aY
	}
	a9 = al
	ba = aA
	bb = aB
aZ:
	c3 = m.G1
	if c3 == 0 {
		goto a0
	}
	aC = a9
a1:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(N == 3) != 0 {
		goto a2
	}
a3:
	c7 = m.G1
	if c7 == 0 {
		goto a4
	}
i:
	bc = 1
	dh = m.G1
	if dh == bc {
		i = c
		j = F
		k = q
		l = e
		n = d
		o = bc
		goto a
	}
	goto w
aB:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	g = cA
	L = cC
	aZ = cB
	goto aC
c:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ap
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = am
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = an
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	goto i
aD:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	N = cJ
	goto aE
aF:
	x = aZ
	goto aG
aH:
	if x != 0 {
		P = L
		Q = x
		goto g
	}
	if g&3 != 0 {
		P = L
		Q = x
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if cM&31 != 12 {
		P = L
		Q = x
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	a1 = a0 & -2
	y = a0
	z = a1
	a2 = a1
	goto aI
aJ:
	az = a2
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 19357236 {
		goto aO
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(az+52)))
	if a3 != 0 {
		az = a3
		goto a5
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4999(m, z, 19357236)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		am = g
		an = y
		ao = z
		ap = 0
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	a5 = g + 20
	if y&1 == 0 {
		goto a6
	}
	O = a5
a7:
	if O == 0 {
		a8 = O
		aA = y
		aB = z
		goto aT
	}
	m.StepsLeft = b - 1
	cT = Fn10994(m)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(cT+24)))
	cU = base.B2i32(a6 != O)
	if a6 != O {
		a9 = cU
		ba = y
		bb = z
		goto aZ
	}
	goto i
a6:
	cS = *(*int32)(unsafe.Add(a, uint32(a5)))
	O = cS
	goto a7
aQ:
	m.StepsLeft = b - 1
	Fn5000(m, g, 16831297)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cW = m.G1
	if cW == a7 {
		am = g
		an = P
		ao = Q
		ap = a7
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cZ = *(*int32)(unsafe.Add(a, _consts[42]))
	al = cZ
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16831206, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		am = al
		an = aA
		ao = aB
		ap = 2
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = c4
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4959(m, aC, 16835426, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		am = aC
		an = ba
		ao = bb
		ap = 3
		goto c
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	s = F
	goto y
z:
	if s != 0 {
		A = s
		B = q
		goto D
	}
	if h == 0 {
		U = s
		V = q
		W = e
		X = d
		goto d
	}
	if h&3 != 0 {
		U = s
		V = q
		W = e
		X = d
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R&31 != 8 {
		U = s
		V = R
		W = e
		X = d
		goto d
	}
	aE = R & 2048
	if aE != 0 {
		bg = c
		aL = aE
		aM = R
		aN = e
		aO = d
		goto U
	}
	aF = aE
	aG = R
	goto A
B:
	m.StepsLeft = b - 1
	Fn5864(m, h, 2260, 10)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = c
		j = aF
		k = aG
		l = e
		n = d
		o = 2
		goto a
	}
	goto C
E:
	m.StepsLeft = b - 1
	dn = Fn7505(m, h)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = c
		j = A
		k = B
		l = e
		n = d
		o = 3
		goto a
	}
	p = dn
	goto F
G:
	if c == 0 {
		C = c
		Y = A
		Z = B
		aa = p
		ab = d
		goto e
	}
	if c&3 != 0 {
		C = c
		Y = A
		Z = B
		aa = p
		ab = d
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&31 != 12 {
		C = c
		Y = A
		Z = B
		aa = p
		ab = d
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	be = bd & -2
	S = be
	aH = be
	T = bd
	goto H
I:
	aq = aH
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 19357236 {
		aK = aq
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aq+52)))
	if aI != 0 {
		aq = aI
		goto a8
	}
	aJ = aI
	goto J
K:
	m.StepsLeft = b - 1
	Fn4999(m, S, 19357236)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		i = c
		j = S
		k = aJ
		l = p
		n = T
		o = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bf = c + 20
	if T&1 == 0 {
		goto a9
	}
	ar = bf
ba:
	if ar == 0 {
		bh = ar
		bi = S
		bj = aK
		bk = p
		bl = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ar+108))) = p
	m.StepsLeft = b
	return h
a9:
	dw = *(*int32)(unsafe.Add(a, uint32(bf)))
	ar = dw
	goto ba
P:
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	as = dy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4959(m, as, 16858207, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = as
		j = U
		k = V
		l = W
		n = X
		o = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dD = *(*int32)(unsafe.Add(a, _consts[43]))
	at = dD
	goto W
X:
	m.StepsLeft = b - 1
	Fn4959(m, at, 16845902, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		i = at
		j = aL
		k = aM
		l = aN
		n = aO
		o = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn5000(m, C, 16831297)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = C
		j = Y
		k = Z
		l = aa
		n = ab
		o = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dL = *(*int32)(unsafe.Add(a, _consts[42]))
	aP = dL
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, aP, 16831206, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aP
		j = bi
		k = bj
		l = bk
		n = bl
		o = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bK, bL, bM, bN, bO, e, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var f, F, am, aF, w, G, aG, Q, x, bY, bZ, b0, b1, b2, b3, b4 int32
	var g, b5, b6, an, aH, b7, ao, aI, b8, b9, y, H, ca, aJ, cb, aK int32
	var cc, cd, ce, cf, cg, aL, ch, ci, R, ap, cj, ck, cl, cm, cn, co int32
	var cp, cq, aM, aN, cr, cs, aO, ct, cu, cv, cw, cx, cy, cz, aP, cA int32
	var cB, cC, aQ, cD, aq, cE, S, cF, T, cG, aR, cH, cI, cJ, cK, cL int32
	var aS, cM, cN, U, aT, cO, cP, cQ, cR, cS, cT, cU, aU, cV, cW, ar int32
	var cX, aV, cY, cZ, aW, c0, c1, c2, c3, c4, c5, c6, aX, c7, c8, c9 int32
	var aY, aZ, da, c, db, V, dc, a0, i, z, j, a1, W, as, dd, de int32
	var X, df, a2, dg, dh, di, dj, dk, dl, dm, k, dn, do, dp, dq, dr int32
	var ds, dt, a3, du, a4, dv, dw, dx, a5, dy, dz, a6, a7, dA, dB, dC int32
	var dD, dE, dF, a8, dG, dH, dI, dJ, dK, a9, dL, Y, dM, d, dN, ba int32
	var bb, bc, A, B, bd, l, C, dO, dP, Z, dQ, at, dR, dS, dT, dU int32
	var dV, aa, dW, dX, dY, dZ, au, ab, be, bf, d0, d1, d2, d3, d4, d5 int32
	var d6, bg, d7, d8, av, bh, aw, ax, d9, bi, bj, ea, eb, bk, ec, ed int32
	var ee, ef, eg, eh, ei, ac, ej, ek, el, bl, em, ad, en, eo, ae, ep int32
	var eq, er, af, es, bm, ay, az, aA, et, D, ag, ah, ai, aj, eu, ev int32
	var ew, ex, bn, ak, bo, bp, bq, br, I, J, K, L, E, N, ey, bs int32
	var ez, eA, bt, bu, aB, bv, bw, bx, by, bz, eB, bA, aC, bB, bC, bD int32
	var bE, bF, eC, eD, O, bG, P, al, eE, bH, aD, eF, bI, bJ, aE, eG int32
	var eH, eI, n, o, p, q, r, s, t, u, eJ, eK, eL, eM, eN, eO int32
	var h, eP, eQ, eR int32
	_ = ev
	v = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	f = l0
	F = l1
	am = l2
	aF = v
	w = v
	G = v
	aG = v
	Q = v
	x = v
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	g = v
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	y = aF
	H = aG
o:
	ca = m.G1
	if y != 0 {
		goto p
	}
	aJ = 1
q:
	if aJ != 0 {
		goto r
	}
	S = F
s:
	cF = m.G1
	if cF != 0 {
		goto t
	}
	T = 19357820
u:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	c = G
w:
	db = m.G1
	if db != 0 {
		goto x
	}
	V = base.B2i32(f <= 0)
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	a0 = V
A:
	i = f
	z = S
	j = a0
	a1 = w
	W = T
	as = x
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = m.G1
	if dd == 0 {
		goto C
	}
	X = a1
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	Y = X
F:
	dM = m.G1
	if dM != 0 {
		goto G
	}
	d = base.B2i32(Y != 2)
H:
	dN = m.G1
	if dN == 0 {
		goto I
	}
	bc = j
	A = Y
	B = W
J:
	bd = i
	l = z
	C = bc
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto L
	}
	Z = bd
M:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	ad = Z
O:
	en = m.G1
	if en == 0 {
		goto P
	}
	ae = ad
Q:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	af = ae
S:
	es = m.G1
	if es == 0 {
		goto T
	}
	az = l
	aA = C
U:
	et = m.G1
	if et == 0 {
		I = af
		J = az
		K = aA
		L = A
		E = B
		N = d
		goto c
	}
	D = af
	ag = az
	ah = aA
	ai = A
	aj = B
V:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	ex = m.G1
	if ex == 0 {
		goto Y
	}
	bp = ag
	bq = ah
	br = ai
Z:
	I = D
	J = bp
	K = bq
	L = br
	E = aj
	N = d
c:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	bt = J
ab:
	bu = I
	aB = bt
	bv = K
	bw = L
	bx = c
	by = E
	bz = N
ac:
	eB = m.G1
	if eB == 0 {
		goto ad
	}
	bA = bu
	aC = aB
	bB = bv
	bC = bw
	bD = bx
	bE = by
	bF = bz
ae:
	eC = m.G1
	if eC == 0 {
		goto af
	}
	aE = bB
ag:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 7) != 0 {
		goto ah
	}
ai:
	eI = m.G1
	if eI == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 36
	bO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bP
	F = bX
	am = bQ
	aF = bR
	w = bS
	G = bT
	aG = bU
	Q = bV
	x = bW
	goto k
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = u
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 36
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	g = b4
	goto m
n:
	b6 = m.G0
	an = 16
	aH = b6 - an
	m.G0 = aH
	b7 = m.G0
	ao = b7 - an
	m.G0 = ao
	m.StepsLeft = b - 1
	aI = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aI
	b8 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	b9 = Fn10684(m, b8)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + an
	y = base.B2i32(base.B2i32(b9 != 0) == 0)
	H = aH
	goto o
p:
	aJ = ca
	goto q
r:
	cb = m.G1
	aK = 0
	if base.B2i32(cb == aK)|base.B2i32(g == aK) != 0 {
		goto ak
	}
	aq = F
al:
	cE = m.G1
	if cE == 0 {
		bu = f
		aB = aq
		bv = y
		bw = w
		bx = G
		by = Q
		bz = x
		goto ac
	}
	S = aq
	goto s
ak:
	cc = m.G1
	if cc == 2 {
		goto am
	}
	R = f
	ap = F
an:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	aM = 0
ap:
	if base.B2i32(cj == 0)|base.B2i32(aM == 0) != 0 {
		goto aq
	}
	aO = R
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		n = f
		o = F
		p = y
		q = w
		r = G
		s = Q
		t = x
		u = 0
		goto a
	}
	aq = aQ
	goto al
am:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aL)))
	ci = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	R = ch
	ap = ci
	goto an
at:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aN
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = R
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ap
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aQ = 0
	goto d
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = cq
	goto ap
aq:
	aN = 0
	m.StepsLeft = b - 1
	cr = Fn10839(m, R, ap, aN)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto at
	}
	aO = cr
	goto ar
as:
	aQ = aO
	goto d
t:
	T = Q
	goto u
v:
	aR = 0
	cH = m.G1
	if cH == 2 {
		goto au
	}
	U = f
	aT = aR
av:
	cO = m.G1
	if cO == 2 {
		goto aw
	}
	aU = aR
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	ar = aT
az:
	cX = m.G1
	aV = 0
	if base.B2i32(cX == aV)|base.B2i32(aU == aV) != 0 {
		goto aA
	}
	aW = U
aB:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = 1
	da = m.G1
	if da == aZ {
		n = f
		o = S
		p = y
		q = w
		r = G
		s = T
		t = x
		u = aZ
		goto a
	}
	c = aY
	goto w
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aS)))
	cN = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	U = cM
	aT = cN
	goto av
aD:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ar
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	aY = 0
	goto e
aw:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aU = cU
	goto ax
ay:
	cW = *(*int32)(unsafe.Add(a, _consts[44]))
	ar = cW
	goto az
aA:
	m.StepsLeft = b - 1
	cY = Fn3887(m, ar, U)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aD
	}
	aW = cY
	goto aB
aC:
	aY = aW
	goto e
x:
	V = y
	goto y
z:
	if V != 0 {
		I = f
		J = S
		K = V
		L = w
		E = T
		N = x
		goto c
	}
	a0 = 0
	goto A
C:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	X = de
	goto D
E:
	a2 = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	k = X
aF:
	dn = m.G1
	if dn == 2 {
		goto aG
	}
	a3 = a2
aH:
	du = m.G1
	if du != 0 {
		goto aI
	}
	a4 = base.B2i32(k == 0)
aJ:
	dv = m.G1
	if dv == 0 {
		goto aK
	}
aL:
	dx = m.G1
	a5 = 0
	if base.B2i32(dx == a5)|base.B2i32(a3 == a5) != 0 {
		goto aM
	}
	a6 = k
aN:
	a7 = a6
aO:
	dA = m.G1
	if dA == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		n = i
		o = z
		p = j
		q = X
		r = c
		s = W
		t = as
		u = 2
		goto a
	}
	Y = a9
	goto F
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	k = dm
	goto aF
aQ:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + a8
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = k
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + a8
	a9 = 0
	goto f
aG:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a3 = dt
	goto aH
aI:
	a4 = a2
	goto aJ
aK:
	if a4 != 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if dw&31 == 7 {
		a7 = k
		goto aO
	}
g:
	goto aL
aM:
	m.StepsLeft = b - 1
	dy = Fn7540(m, k, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aQ
	}
	a6 = dy
	goto aN
aP:
	a9 = a7
	goto f
G:
	d = as
	goto H
I:
	if d != 0 {
		D = i
		ag = z
		ah = j
		ai = Y
		aj = W
		goto V
	}
	ba = 19357808
	bb = base.B2i32(i <= j)
	if i <= j {
		I = i
		J = z
		K = j
		L = bb
		E = ba
		N = d
		goto c
	}
	bc = i - j
	A = bb
	B = ba
	goto J
L:
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = dP
	goto M
N:
	at = 0
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	au = Z
	ab = 3169
	be = at
	bf = at
aS:
	d0 = m.G1
	if d0 == 2 {
		goto aT
	}
	bg = at
aU:
	d7 = m.G1
	if d7 == 0 {
		goto aV
	}
	aw = be
	ax = bf
aW:
	d9 = m.G1
	bi = 0
	if base.B2i32(d9 == bi)|base.B2i32(bg == bi) != 0 {
		goto aX
	}
	bk = ab
aY:
	ec = m.G1
	if ec == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	em = m.G1
	if em == 1 {
		n = Z
		o = l
		p = C
		q = A
		r = c
		s = B
		t = d
		u = 3
		goto a
	}
	ad = bl
	goto O
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aa)))
	dX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	au = dW
	ab = dX
	be = dZ
	bf = dY
	goto aS
a0:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bj
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = au
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aw
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	bl = 0
	goto h
aT:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bg = d6
	goto aU
aV:
	d8 = m.G0
	av = d8 - 16
	m.G0 = av
	bh = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bh
	aw = bh
	ax = av
	goto aW
aX:
	bj = 0
	m.StepsLeft = b - 1
	ea = Fn10750(m, aw, au, ab, bj)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto a0
	}
	bk = ea
	goto aY
aZ:
	m.G0 = ax + 16
	bl = bk
	goto h
P:
	if ad == 0 {
		bA = ad
		aC = l
		bB = C
		bC = A
		bD = c
		bE = B
		bF = d
		goto ae
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = eo
	goto Q
R:
	m.StepsLeft = b - 1
	eq = Fn3907(m, c, ae)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		n = ae
		o = l
		p = C
		q = A
		r = c
		s = B
		t = d
		u = 4
		goto a
	}
	af = eq
	goto S
T:
	bm = l + 4
	ay = C - 1
	if ay != 0 {
		bd = af
		l = bm
		C = ay
		goto K
	}
	az = bm
	aA = ay
	goto U
W:
	m.StepsLeft = b - 1
	ev = Fn3907(m, c, ai)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		n = D
		o = ag
		p = ah
		q = ai
		r = c
		s = aj
		t = d
		u = 5
		goto a
	}
	goto X
Y:
	bn = ag + 4
	ak = ah + 1
	bo = base.B2i32(ak != D)
	if ak != D {
		i = D
		z = bn
		j = ak
		a1 = bo
		W = aj
		as = d
		goto B
	}
	bp = bn
	bq = ak
	br = bo
	goto Z
aa:
	bs = 0
	m.StepsLeft = b - 1
	ez = Fn4892(m, am, bs, bs, c, c, E)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		n = I
		o = J
		p = K
		q = L
		r = c
		s = E
		t = N
		u = 6
		goto a
	}
	bt = ez
	goto ab
ad:
	m.G0 = H + 16
	m.StepsLeft = b
	return aB
af:
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(aC)))
	if O == 0 {
		goto i
	}
	if O&3 != 0 {
		goto i
	}
	P = O + 4
b:
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if al == 0 {
		goto a1
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if eE&8220 != 0 {
		goto a2
	}
	bI = al
a3:
	bJ = bI
a4:
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	aE = eD
	goto ag
i:
	switch O {
	case 0:
		P = 20116356
		goto b
	default:
	case 2:
		goto a5
	case 6:
		goto a6
	}
	if O&1 != 0 {
		goto a7
	}
	bG = 20117852
a8:
	P = bG
	goto b
a6:
	P = 20116352
	goto b
a5:
	P = 20116348
	goto b
a7:
	bG = 20116284
	goto a8
a1:
	bJ = 0
	goto a4
a2:
	bH = al
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bH+20)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if eF&8220 != 0 {
		bH = aD
		goto a9
	}
	bI = aD
	goto a3
ah:
	m.StepsLeft = b - 1
	Fn4959(m, aE, 16966702, H)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		n = bA
		o = aC
		p = aE
		q = bC
		r = bD
		s = bE
		t = bF
		u = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, bK, bL, bM, bN, bO, q, bP, bQ, bR, bS, bT, bU, aT, c, y int32
	var z, aU, A, bV, bW, bX, bY, bZ, b0, b1, d, b2, b3, aV, O, B int32
	var b4, aW, aX, b5, aY, aZ, ag, C, n, b6, D, a0, ah, ai, aj, b7 int32
	var a1, b8, b9, a2, E, ca, a3, cb, r, a4, a5, e, ak, cc, P, cd int32
	var ce, cf, cg, ch, s, ci, cj, ck, cl, cm, cn, al, Q, am, F, an int32
	var a6, co, cp, cq, cr, cs, ct, cu, ao, cv, cw, o, ap, R, aq, G int32
	var cx, a7, ar, cy, a8, a9, cz, cA, as, cB, ba, at, au, cC, cD, bb int32
	var cE, bc, cF, bd, be, bf, bg, cG, cH, cI, cJ, cK, cL, t, cM, cN int32
	var cO, bh, bi, cP, p, cQ, cR, S, T, cS, bj, cT, cU, cV, cW, cX int32
	var U, cY, cZ, c0, c1, av, V, W, bk, c2, c3, c4, c5, c6, c7, c8 int32
	var aw, c9, da, bl, H, db, bm, dc, dd, ax, de, ay, df, az, dg, dh int32
	var bn, di, bo, bp, dj, dk, dl, dm, dn, do, X, dp, dq, dr, bq, ds int32
	var f, dt, u, du, dv, dw, dx, br, dy, bs, bt, aA, v, dz, dA, Y int32
	var dB, dC, dD, dE, dF, dG, aB, dH, dI, dJ, Z, aC, aa, dK, dL, dM int32
	var dN, dO, dP, dQ, aD, dR, bu, dS, dT, dU, bv, dV, dW, bw, dX, dY int32
	var dZ, d0, d1, d2, aE, d3, d4, d5, bx, d6, by, d7, ab, d8, aF, d9 int32
	var ea, eb, ec, ed, ac, ee, ef, eg, eh, aG, aH, bz, bA, ei, ej, ek int32
	var el, em, en, eo, aI, ep, eq, bB, er, aJ, I, es, et, ad, eu, bC int32
	var bD, ev, ew, ae, ex, bE, ey, bF, aK, ez, eA, bG, eB, bH, bI, eC int32
	var eD, eE, eF, eG, eH, af, eI, eJ, eK, bJ, eL, aL, eM, J, w, K int32
	var L, N, eN, eO, eP, aM, aN, aO, aP, aQ, eQ, eR, aR, eS, eT, eU int32
	var g, h, i, j, k, l, eV, eW, eX, eY, eZ, e0, x, e1, e2, e3 int32
	_ = dU
	aS = 0
	bK = m.G1
	if bK == 2 {
		goto m
	}
	aT = l0
	c = l1
	y = l2
	z = l3
	aU = l4
	A = aS
n:
	bV = m.G1
	if bV == 2 {
		goto o
	}
	d = aS
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	O = aT
	B = aU
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	ag = O
	C = y
	n = z
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	ai = ag
	aj = A
v:
	b7 = m.G1
	a1 = 0
	if base.B2i32(b7 == a1)|base.B2i32(d == a1) != 0 {
		goto w
	}
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	a2 = ai
	E = aj
z:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	e = a2
	ak = C
B:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	p = ak
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	S = n
	T = E
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	f = S
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	u = T
J:
	du = m.G1
	if du == 0 {
		goto K
	}
L:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	dx = m.G1
	if dx == 0 {
		goto O
	}
	bs = e
	bt = f
P:
	aA = bs
	v = bt
c:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	Y = aA
R:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	by = Y
T:
	d7 = m.G1
	if d7 != 0 {
		goto U
	}
	ab = B + 12
V:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	aL = c
X:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
	J = ab
	w = aL
	K = p
	L = v
	N = u
b:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
aa:
	eP = m.G1
	if eP == 0 {
		goto ab
	}
	aM = J
	aN = w
	aO = K
	aP = L
	aQ = N
d:
	eQ = m.G1
	if eQ == 0 {
		goto ac
	}
	aR = aM
ad:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	eU = m.G1
	if eU == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = bP
	c = bU
	y = bQ
	z = bR
	aU = bS
	A = bT
	goto n
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = l
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = k
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 24
	m.StepsLeft = b
	return 0
o:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	d = b1
	goto p
q:
	b3 = m.G0
	aV = b3 - 16
	m.G0 = aV
	O = base.B2i32(c == 0)
	B = aV
	goto r
s:
	if O != 0 {
		J = O
		w = c
		K = y
		L = z
		N = A
		goto b
	}
	aW = c & 3
	if aW != 0 {
		J = aW
		w = c
		K = y
		L = z
		N = A
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = base.B2i32(aX&31 != 12)
	if aX&31 != 12 {
		J = b5
		w = c
		K = y
		L = z
		N = A
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aZ = aY & -2
	ag = aZ
	C = aZ
	n = aY
	goto t
u:
	D = ag
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.B2i32(D == 19357328)
	if D == 19357328 {
		a2 = D
		E = a0
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ah != 0 {
		D = ah
		goto ah
	}
	ai = ah
	aj = a0
	goto v
w:
	m.StepsLeft = b - 1
	Fn4999(m, C, 19357328)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = ai
		h = c
		i = C
		j = n
		k = aj
		l = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a3 = c + 20
	if n&1 == 0 {
		goto ai
	}
	r = a3
aj:
	if r == 0 {
		aM = r
		aN = c
		aO = C
		aP = n
		aQ = E
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = base.B2i32(a4 == 10)
	if a4 == 10 {
		aM = r
		aN = c
		aO = a5
		aP = n
		aQ = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 2
	e = r
	ak = a5
	goto B
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	r = cb
	goto aj
C:
	P = 0
	cd = m.G1
	if cd == 2 {
		goto ak
	}
	al = c
	Q = 3169
	am = P
	F = 2394
	an = c
	a6 = P
al:
	co = m.G1
	if co == 2 {
		goto am
	}
	ao = P
an:
	cv = m.G1
	if cv == 0 {
		goto ao
	}
	R = al
	aq = am
	G = a6
ap:
	cx = m.G1
	if R != 0 {
		goto aq
	}
	a7 = 1
ar:
	ar = 0
	cy = m.G1
	if base.B2i32(cy == ar)|base.B2i32(ao == ar) != 0 {
		goto as
	}
	a8 = ar
at:
	if a8 != 0 {
		goto au
	}
	as = aq
av:
	cB = m.G1
	if cB == 0 {
		goto aw
	}
	at = R
	au = Q
ax:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ao == 1) != 0 {
		goto ay
	}
	bc = F
az:
	cF = m.G1
	if cF == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bi = 1
	cP = m.G1
	if cP == bi {
		g = e
		h = c
		i = ak
		j = n
		k = E
		l = bi
		goto a
	}
	p = bh
	goto D
ak:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	al = ci
	Q = cj
	am = ck
	F = cl
	an = cm
	a6 = cn
	goto al
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bg
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = G
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	bh = 0
	goto e
am:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ao = cu
	goto an
ao:
	cw = m.G0
	o = cw - 32
	m.G0 = o
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = al
	R = base.B2i32(F == ap)
	aq = ap
	G = o
	goto ap
aq:
	a7 = cx
	goto ar
as:
	a8 = a7
	goto at
au:
	a9 = 0
	m.StepsLeft = b - 1
	cz = Fn7965(m, F, an, a9, -1)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		bd = R
		be = Q
		bf = aq
		bg = a9
		goto f
	}
	as = cz
	goto av
aw:
	ba = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ba
	at = G + 8
	au = ba
	goto ax
ay:
	m.StepsLeft = b - 1
	cD = Fn10944(m, 4949, at, as, au)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cE = m.G1
	if cE == bb {
		bd = at
		be = au
		bf = as
		bg = bb
		goto f
	}
	bc = cD
	goto az
aA:
	m.G0 = G + 32
	bh = bc
	goto e
E:
	cR = *(*int32)(unsafe.Add(a, _consts[46]))
	S = cR
	T = e + 28
	goto F
G:
	bj = 0
	cT = m.G1
	if cT == 2 {
		goto aB
	}
	av = S
	V = 16893882
	W = 24
	bk = bj
aC:
	c2 = m.G1
	if c2 == 2 {
		goto aD
	}
	aw = bj
aE:
	c9 = m.G1
	if c9 == 0 {
		goto aF
	}
	H = bk
aG:
	db = m.G1
	bm = 0
	if base.B2i32(db == bm)|base.B2i32(aw == bm) != 0 {
		goto aH
	}
	ax = V
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	ay = ax
aK:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aw == 1) != 0 {
		goto aL
	}
	bn = W
aM:
	di = m.G1
	if di == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		g = e
		h = c
		i = p
		j = S
		k = T
		l = 2
		goto a
	}
	f = bq
	goto H
aB:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	av = cY
	V = c1
	W = cZ
	bk = c0
	goto aC
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bp
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(X))) = av
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = H
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bq = 0
	goto g
aD:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aw = c8
	goto aE
aF:
	da = m.G0
	bl = da - 16
	m.G0 = bl
	H = bl
	goto aG
aH:
	m.StepsLeft = b - 1
	dc = Fn9410(m, V, W)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bo = V
		bp = 0
		goto h
	}
	ax = dc
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	ay = H + 12
	goto aK
aL:
	az = 1
	m.StepsLeft = b - 1
	dg = Fn7528(m, az, ay, av)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == az {
		bo = ay
		bp = az
		goto h
	}
	bn = dg
	goto aM
aN:
	m.G0 = H + 16
	bq = bn
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	u = base.B2i32(f == 0)
	goto J
K:
	if u != 0 {
		aA = e
		v = f
		goto c
	}
	if f&3 != 0 {
		aA = e
		v = f
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn5526(m, c, f)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = e
		h = c
		i = p
		j = f
		k = u
		l = 3
		goto a
	}
	goto N
O:
	br = e + 28
	dy = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = br
	bt = dy
	goto P
Q:
	dA = *(*int32)(unsafe.Add(a, _consts[47]))
	Y = dA
	goto R
S:
	dC = m.G1
	if dC == 2 {
		goto aO
	}
	Z = v
	aC = Y
	aa = p
aP:
	dK = m.G1
	if dK == 2 {
		goto aQ
	}
	aD = 0
aR:
	dR = m.G1
	bu = 0
	if base.B2i32(dR == bu)|base.B2i32(aD == bu) != 0 {
		goto aS
	}
aT:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aD == 1) != 0 {
		goto aU
	}
aV:
	dW = m.G1
	if dW == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d6 = m.G1
	if d6 == 1 {
		g = Y
		h = c
		i = p
		j = v
		k = u
		l = 4
		goto a
	}
	by = bx
	goto T
aO:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 12
	dG = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	dI = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	Z = dH
	aC = dI
	aa = dJ
	goto aP
j:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bw
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = Z
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aa
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bx = 0
	goto i
aQ:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aD = dQ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10561(m, Z)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bw = 0
		goto j
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	dU = Fn10565(m, Z, aC, aa)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dV = m.G1
	if dV == bv {
		bw = bv
		goto j
	}
	goto aV
aW:
	bx = aa
	goto i
U:
	ab = by
	goto V
W:
	aF = 0
	d9 = m.G1
	if d9 == 2 {
		goto aX
	}
	aG = 1
	aH = ab
	bz = aF
	bA = aF
aY:
	ei = m.G1
	if ei == 2 {
		goto aZ
	}
	aI = aF
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	aJ = bz
	I = bA
a2:
	es = m.G1
	if es == 0 {
		goto a3
	}
	ad = aG
a4:
	eu = m.G1
	bC = 0
	if base.B2i32(eu == bC)|base.B2i32(aI == bC) != 0 {
		goto a5
	}
a6:
	ew = m.G1
	if ew == 0 {
		goto a7
	}
	ae = ad
a8:
	ex = m.G1
	if ex == 0 {
		goto a9
	}
ba:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aI == 1) != 0 {
		goto bb
	}
	bG = ae
bc:
	eB = m.G1
	if eB == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eL = m.G1
	if eL == 1 {
		g = ab
		h = c
		i = p
		j = v
		k = u
		l = 5
		goto a
	}
	aL = bJ
	goto X
aX:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(ac)))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aG = ee
	aH = ef
	bz = eh
	bA = eg
	goto aY
l:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bI
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bH
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aJ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	bJ = 0
	goto k
aZ:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aI = eo
	goto a0
a1:
	m.StepsLeft = b - 1
	eq = Fn10994(m)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(eq+24)))
	er = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[48])))
	aJ = bB + 98524
	I = er
	goto a2
a3:
	if I != 0 {
		ae = aG
		goto a8
	}
	et = *(*int32)(unsafe.Add(a, _consts[42]))
	ad = et
	goto a4
a5:
	bD = 0
	m.StepsLeft = b - 1
	Fn4959(m, ad, 16831263, bD)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bH = ad
		bI = bD
		goto l
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49]))) = bE
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bE
	goto ba
bb:
	bF = 0
	aK = 1
	m.StepsLeft = b - 1
	ez = Fn4743(m, I, ae, aH, bF, bF, aK)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == aK {
		bH = ae
		bI = aK
		goto l
	}
	bG = ez
	goto bc
bd:
	bJ = bG
	goto k
Y:
	m.G0 = B + 16
	m.StepsLeft = b
	return aL
Z:
	m.StepsLeft = b - 1
	Fn5000(m, w, 16823659)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		g = J
		h = w
		i = K
		j = L
		k = N
		l = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eR = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = eR
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4959(m, aR, 16823622, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		g = aR
		h = aN
		i = aO
		j = aP
		k = aQ
		l = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bv, bw, bx, by, bz, p, bA, bB, bC, bD, bE, bF, bG, t, u int32
	var q, an, v, w, ao, bH, bI, bJ, bK, bL, bM, bN, x, bO, aN, y int32
	var bP, bQ, bR, bS, bT, aO, bU, bV, aP, aQ, bW, bX, bY, bZ, b0, b1 int32
	var b2, aR, b3, b4, ap, W, b5, b6, aS, aT, aU, X, aq, aV, aW, b7 int32
	var ar, aX, b8, aY, as, at, b9, aZ, a0, ca, cb, Y, cc, cd, ce, cf int32
	var cg, ch, ci, a1, cj, ck, cl, a2, cm, z, cn, H, co, cp, a3, Z int32
	var au, cq, a4, a5, a6, a7, h, a8, i, A, cr, a9, ba, cs, c, I int32
	var j, B, ct, bb, d, bc, k, cu, f, bd, be, bf, bg, C, D, r int32
	var E, bh, cv, aa, av, aw, ax, ay, cw, cx, bi, cy, bj, J, l, n int32
	var g, o, e, cz, az, aA, bk, ab, cA, bl, aB, cB, cC, cD, bm, ac int32
	var ad, ae, K, af, ag, ah, cE, bn, cF, cG, cH, cI, cJ, bo, cK, cL int32
	var L, aC, cM, cN, cO, cP, cQ, cR, cS, ai, cT, bp, cU, bq, br, cV int32
	var cW, aD, cX, F, cY, cZ, aj, c0, c1, bs, c2, ak, c3, c4, c5, aE int32
	var aF, aG, c6, c7, c8, c9, da, db, bt, dc, dd, de, aH, df, aI, dg int32
	var N, al, am, aJ, aK, aL, aM, dh, di, dj, bu, dk, O, P, Q, R int32
	var S, T, U, V, dl, dm, dn, do, dp, dq, s, dr, ds, dt int32
	G = 0
	bv = m.G1
	if bv == 2 {
		goto m
	}
	t = l0
	u = l1
	q = l2
	an = G
	v = G
	w = G
	ao = G
n:
	bH = m.G1
	if bH == 2 {
		goto o
	}
	x = G
p:
	bO = m.G1
	aN = 0
	if base.B2i32(bO == aN)|base.B2i32(x == aN) != 0 {
		goto q
	}
	z = ao
r:
	cn = m.G1
	if cn != 0 {
		goto s
	}
	H = base.B2i32(0 < t)
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	Z = t
	au = H
v:
	cq = m.G1
	if cq == 0 {
		goto w
	}
	a4 = w
x:
	a5 = Z
	a6 = u
	a7 = q
	h = au
	a8 = v
	i = a4
	A = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m.G1
	if cr == 0 {
		goto z
	}
	c = a5
	I = a6
	j = a7
	B = a8
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	aa = c
	av = I
	aw = j
	ax = B
	ay = i
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(x == 1) != 0 {
		goto D
	}
	bj = h
E:
	J = aa
	l = av
	n = aw
	g = bj
	o = ax
	e = ay
c:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	bk = J
	ab = A
G:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	aB = bk
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(x == 2) != 0 {
		goto J
	}
	bm = g
K:
	ac = aB
	ad = l
	ae = n
	K = bm
	af = o
	ag = e
	ah = ab
h:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(x == 3) != 0 {
		goto L
	}
	aI = ac
M:
	dg = m.G1
	if dg == 0 {
		goto N
	}
	N = aI
	al = ad
	am = ae
	aJ = K
	aK = af
	aL = ag
	aM = ah
i:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(x == 4) != 0 {
		goto O
	}
	bu = N
P:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t = bA
	u = bG
	q = bB
	an = bC
	v = bD
	w = bE
	ao = bF
	goto n
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = V
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = U
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 28
	m.StepsLeft = b
	return 0
o:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	x = bN
	goto p
q:
	y = 0
	bP = m.G1
	if bP == 2 {
		goto R
	}
	aP = y
	aQ = y
S:
	bW = m.G1
	if bW == 2 {
		goto T
	}
	aR = y
U:
	b3 = m.G1
	if b3 == 0 {
		goto V
	}
	aU = y
	X = aP
	aq = aQ
	aV = y
	aW = y
W:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
	at = X
Y:
	b9 = m.G1
	aZ = 0
	if base.B2i32(b9 == aZ)|base.B2i32(aR == aZ) != 0 {
		goto Z
	}
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	Y = at
e:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cm = m.G1
	if cm == 1 {
		O = t
		P = u
		Q = q
		R = an
		S = v
		T = w
		U = ao
		V = 0
		goto b
	}
	z = a2
	goto r
R:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = bV
	aQ = bU
	goto S
ad:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = a0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aq
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = at
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	a2 = 0
	goto j
T:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aR = b2
	goto U
V:
	b4 = m.G0
	ap = b4 - 16
	m.G0 = ap
	W = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = W
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	b6 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	aS = b5 + b6<<2
	aT = *(*int32)(unsafe.Add(a, uint32(W+8)))
	aU = aT
	X = 0
	aq = ap
	aV = aS
	aW = base.B2i32(uint32(aS) <= uint32(aT))
	goto W
X:
	if aW != 0 {
		Y = X
		goto e
	}
	ar = aU
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if b8&128 == 0 {
		goto af
	}
	aY = ar + 28
	if uint32(aY) < uint32(aV) {
		ar = aY
		goto ae
	}
	Y = X
	goto e
af:
	m.StepsLeft = b - 1
	as = Fn10711(m, aX)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		Y = as
		goto e
	}
	at = as
	goto Y
Z:
	a0 = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16883234, a0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.G0 = aq + 16
	a2 = Y
	goto j
s:
	H = an
	goto t
u:
	if H != 0 {
		N = t
		al = u
		am = q
		aJ = H
		aK = v
		aL = w
		aM = z
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, _consts[50]))
	if cp != q {
		N = t
		al = u
		am = q
		aJ = H
		aK = v
		aL = w
		aM = z
		goto i
	}
	a3 = 0
	Z = base.B2i32(z == a3)
	au = a3
	goto v
w:
	if Z != 0 {
		ac = Z
		ad = u
		ae = q
		K = au
		af = v
		ag = w
		ah = z
		goto h
	}
	a4 = 0
	goto x
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = A + 8
	cs = *(*int32)(unsafe.Add(a, uint32(ba)))
	c = cs
	I = a9
	j = ba
	B = base.B2i32(a9&2097152 == 0)
	goto A
B:
	if B == 0 {
		goto ag
	}
	bd = I & 524288
	if bd != 0 {
		J = c
		l = bd
		n = j
		g = h
		o = B
		e = i
		goto c
	}
	be = base.B2i32(c != 2)
	if c != 2 {
		C = c
		D = be
		r = j
		E = B
		goto a
	}
	J = c
	l = be
	n = j
	g = h
	o = B
	e = i
	goto c
a:
	if i != 0 {
		goto ah
	}
	bh = C
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = cv
	av = D
	aw = r
	ax = E
	ay = bh
	goto C
k:
	switch f {
	case 0:
		C = k
		D = f
		r = 20116356
		E = d
		goto a
	default:
	case 2:
		goto aj
	case 6:
		goto ak
	}
	bf = f & 1
	if bf != 0 {
		goto al
	}
	bg = 20117852
am:
	C = k
	D = bf
	r = bg
	E = d
	goto a
ag:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	d = c + 4
d:
	bc = I & 524288
	if bc != 0 {
		J = bc
		l = I
		n = j
		g = h
		o = d
		e = i
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = base.B2i32(k == 2)
	if k == 2 {
		J = k
		l = cu
		n = j
		g = h
		o = d
		e = i
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	C = k
	D = f
	r = f + 4
	E = d
	goto a
l:
	switch c {
	case 0:
		d = 20116356
		goto d
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if c&1 != 0 {
		goto ap
	}
	bb = 20117852
aq:
	d = bb
	goto d
ao:
	d = 20116352
	goto d
an:
	d = 20116348
	goto d
ap:
	bb = 20116284
	goto aq
ak:
	C = k
	D = f
	r = 20116352
	E = d
	goto a
aj:
	C = k
	D = f
	r = 20116348
	E = d
	goto a
al:
	bg = 20116284
	goto am
ah:
	bh = i
	goto ai
D:
	m.StepsLeft = b - 1
	cx = Fn10626(m, aa, h)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cy = m.G1
	if cy == bi {
		O = aa
		P = av
		Q = aw
		R = h
		S = ax
		T = ay
		U = A
		V = bi
		goto b
	}
	bj = cx
	goto E
F:
	az = A + 12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		a5 = az
		a6 = l
		a7 = n
		h = g
		a8 = o
		i = e
		A = aA
		goto y
	}
	bk = az
	ab = aA
	goto G
H:
	bl = base.B2i32(e == 0)
	if e == 0 {
		ac = bl
		ad = l
		ae = n
		K = g
		af = o
		ag = e
		ah = ab
		goto h
	}
	aB = bl
	goto I
J:
	m.StepsLeft = b - 1
	cC = Fn10629(m, e, g)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		O = aB
		P = l
		Q = n
		R = g
		S = o
		T = e
		U = ab
		V = 2
		goto b
	}
	bm = cC
	goto K
L:
	bn = 0
	cF = m.G1
	if cF == 2 {
		goto ar
	}
	L = K
	aC = bn
as:
	cM = m.G1
	if cM == 2 {
		goto at
	}
	ai = bn
au:
	cT = m.G1
	if L != 0 {
		goto av
	}
	bp = 1
aw:
	if bp != 0 {
		goto ax
	}
	F = L
ay:
	cY = m.G1
	if cY == 0 {
		goto az
	}
	aj = aC
aA:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ai == 1) != 0 {
		goto aB
	}
	ak = aj
aC:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ai == 2) != 0 {
		goto aD
	}
aE:
	c5 = m.G1
	if c5 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	df = m.G1
	if df == 1 {
		O = ac
		P = ad
		Q = ae
		R = K
		S = af
		T = ag
		U = ah
		V = 3
		goto b
	}
	aI = aH
	goto M
ar:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(bo)))
	cL = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	L = cK
	aC = cL
	goto as
g:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aG
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aE
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aF
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	aH = 0
	goto f
at:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ai = cS
	goto au
av:
	bp = cT
	goto aw
ax:
	cU = m.G1
	bq = 0
	if base.B2i32(cU == bq)|base.B2i32(ai == bq) != 0 {
		goto aG
	}
	aD = L
aH:
	cX = m.G1
	if cX == 0 {
		goto aI
	}
	F = aD
	goto ay
aG:
	br = 0
	m.StepsLeft = b - 1
	cV = Fn3886(m, br)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aE = L
		aF = aC
		aG = br
		goto g
	}
	aD = cV
	goto aH
aI:
	aH = aD
	goto f
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(F+12)))
	aj = cZ
	goto aA
aB:
	m.StepsLeft = b - 1
	c1 = Fn3886(m, aj)
	a = m.M
	b = m.StepsLeft
	bs = 1
	c2 = m.G1
	if c2 == bs {
		aE = F
		aF = aj
		aG = bs
		goto g
	}
	ak = c1
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5860(m, F, 4886, ak)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aE = F
		aF = ak
		aG = 2
		goto g
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn9295(m, F)
	a = m.M
	b = m.StepsLeft
	aH = ak
	goto f
N:
	m.StepsLeft = b
	return aI
O:
	m.StepsLeft = b - 1
	di = Fn10632(m, N, al, am)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		O = N
		P = al
		Q = am
		R = aJ
		S = aK
		T = aL
		U = aM
		V = 4
		goto b
	}
	bu = di
	goto P
Q:
	m.StepsLeft = b
	return bu
}
func Fn5229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bd, be, bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, h, p, k, l, w, x, q, ay, az, aA, S, T int32
	var U, bv, bw, bx, by, bz, bA, bB, y, bC, bD, aB, aC, r, e, z int32
	var bE, aD, A, V, W, bF, aE, aF, bG, bH, X, bI, aG, aH, aI, aJ int32
	var bJ, aK, B, g, aL, c, bK, Y, C, bL, D, bM, E, bN, aM, F int32
	var bO, Z, n, aN, aO, aP, aQ, aa, aR, aS, aT, ab, aU, aV, bP, s int32
	var ac, ad, i, ae, af, aW, G, aX, bQ, H, bR, I, bS, aY, J, bT int32
	var ag, o, aZ, a0, a1, a2, ah, a3, a4, a5, ai, a6, a7, bU, t, a8 int32
	var K, L, N, u, v, O, bV, bW, a9, bX, P, bY, aj, bZ, ak, Q int32
	var al, b0, b1, b2, am, b3, ba, R, bb, bc, an, b4, ao, b5, ap, aq int32
	var ar, as, at, au, av, aw, ax, b6, b7, b8, b9, ca, cb, f, cc, cd int32
	var ce int32
	j = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	h = l0
	p = l1
	k = l2
	l = l3
	w = l4
	x = l5
	q = l6
	ay = j
	az = j
	aA = j
	S = j
	T = j
	U = j
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	y = j
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	r = ay
	e = az
	z = aA
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	A = p
	V = r
	W = z
q:
	bF = m.G1
	aE = 0
	if base.B2i32(bF == aE)|base.B2i32(y == aE) != 0 {
		goto r
	}
	X = k
s:
	bI = m.G1
	if bI == 0 {
		ao = X
		goto f
	}
	aG = A
	aH = X
	aI = V
	aJ = W
t:
	bJ = m.G1
	if bJ != 0 {
		goto u
	}
	aK = h + 1
v:
	B = aG
	g = aH
	aL = aI
	c = aK
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	K = h
	L = g
	N = aL
	u = S
	v = T
	O = U
y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(y == 1) != 0 {
		goto z
	}
	P = K
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	aj = P
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	ak = aj
	Q = L
	al = N
E:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(y == 2) != 0 {
		goto F
	}
	am = Q
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
I:
	an = am
g:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
K:
	ao = an
f:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 52
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bi
	p = bu
	k = bj
	l = bk
	w = bl
	x = bm
	q = bn
	ay = bo
	az = bp
	aA = bq
	S = br
	T = bs
	U = bt
	goto k
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ax
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aw
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 52
	m.StepsLeft = b
	return 0
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto m
n:
	bD = m.G0
	aB = bD - 32
	m.G0 = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = aC
	e = aB
	z = base.B2i32(aC == 47)
	goto o
p:
	if z != 0 {
		aG = p
		aH = k
		aI = r
		aJ = z
		goto t
	}
	aD = base.B2i32(r != 123)
	if r != 123 {
		B = p
		g = k
		aL = aD
		c = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	A = e + 12
	V = aD
	W = h
	goto q
r:
	aF = 0
	m.StepsLeft = b - 1
	bG = Fn5231(m, h, l, 2529, A, q, aF)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ap = h
		aq = A
		ar = k
		as = V
		at = W
		au = S
		av = T
		aw = U
		ax = aF
		goto e
	}
	X = bG
	goto s
u:
	aK = aJ
	goto v
x:
	Y = c - h
	C = 0
	if g == C {
		ad = h
		i = Y
		ae = C
		af = C
		goto h
	}
	if Y != 0 {
		ad = h
		i = Y
		ae = C
		af = 0
		goto h
	}
	if g&3 == 0 {
		n = g
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bL == 0 {
		goto M
	}
	D = g + 1
	if D&3 == 0 {
		n = D
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bM == 0 {
		s = D
		goto b
	}
	E = g + 2
	if E&3 == 0 {
		n = E
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bN == 0 {
		s = E
		goto b
	}
	aM = 3
	F = g + aM
	if F&aM == 0 {
		n = F
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bO == 0 {
		s = F
		goto b
	}
	Z = g + 4
	if Z&3 != 0 {
		s = Z
		goto b
	}
	n = Z
a:
	aN = n - 5
	aO = n - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 4
	aQ = aN + aP
	aa = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = aa
		goto N
	}
	aT = aQ
	ab = aa
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	aV = aT + aU
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bP != 0 {
		aT = aV
		ab = ab + aU
		goto O
	}
	s = aV
b:
	ac = s - g
P:
	ad = g
	i = ac
	ae = ac
	af = 1
h:
	aW = -1
	m.StepsLeft = b - 1
	G = Fn12590(m, i+1)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		ao = aW
		goto f
	}
	if i == 0 {
		goto i
	}
	if i == 0 {
		goto i
	}
	base.MemoryCopy(m, G, ad, i)
i:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(i+G))) = uint8(aX)
	if c&3 == aX {
		o = c
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bQ == 0 {
		goto Q
	}
	H = c + 1
	if H&3 == 0 {
		o = H
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bR == 0 {
		t = H
		goto d
	}
	I = c + 2
	if I&3 == 0 {
		o = I
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bS == 0 {
		t = I
		goto d
	}
	aY = 3
	J = c + aY
	if J&aY == 0 {
		o = J
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bT == 0 {
		t = J
		goto d
	}
	ag = c + 4
	if ag&3 != 0 {
		t = ag
		goto d
	}
	o = ag
c:
	aZ = o - 5
	a0 = o - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 4
	a2 = aZ + a1
	ah = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ah
		goto R
	}
	a5 = a2
	ai = ah
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = a5 + a6
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bU != 0 {
		a5 = a7
		ai = ai + a6
		goto S
	}
	t = a7
d:
	a8 = t - c
T:
	K = a8 + c
	L = aW
	N = i
	u = G
	v = ae
	O = af
	goto y
M:
	ac = 0
	goto P
Q:
	a8 = 0
	goto T
z:
	m.StepsLeft = b - 1
	bW = Fn5232(m, c, K, l, q)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	bX = m.G1
	if bX == a9 {
		ap = K
		aq = B
		ar = L
		as = N
		at = c
		au = u
		av = v
		aw = O
		ax = a9
		goto e
	}
	P = bW
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	aj = base.B2i32(P == 0)
	goto C
D:
	if aj != 0 {
		an = L
		goto g
	}
	ak = N - v
	Q = e + 12
	al = e + 16
	goto E
F:
	m.StepsLeft = b - 1
	b1 = Fn5233(m, B, u, v, ak, O, -2, Q, al, 0, l, w, x, q)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ap = ak
		aq = B
		ar = Q
		as = al
		at = c
		au = u
		av = v
		aw = O
		ax = 2
		goto e
	}
	am = b1
	goto G
H:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ba == 0 {
		an = am
		goto g
	}
	R = ba
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if bc != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn12593(m, R)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		R = bb
		goto U
	}
	goto I
V:
	m.StepsLeft = b - 1
	Fn12593(m, bc)
	a = m.M
	b = m.StepsLeft
	goto W
J:
	m.StepsLeft = b - 1
	Fn12593(m, u)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.G0 = e + 32
	m.StepsLeft = b
	return ao
}
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, aU, aV, aW, B int32
	var q, u, ag, ah, ai, U, V, aX, aY, aZ, a0, a1, a2, a3, y, a4 int32
	var a5, aj, a6, a7, n, ak, a8, v, o, C, a9, ba, bb, bc, bd, al int32
	var am, an, be, bf, W, D, d, e, f, bg, ao, X, bh, bi, bj, bk int32
	var bl, w, bm, bn, bo, bp, bq, br, Y, E, F, Z, aa, ap, bs, bt int32
	var bu, bv, bw, bx, by, ab, bz, bA, r, G, s, bB, aq, ar, bC, bD int32
	var H, bE, ac, bF, bG, bH, ad, bI, bJ, as, bK, bL, at, au, av, bM int32
	var bN, bO, bP, bQ, bR, x, bS, bT, bU, aw, bV, I, bW, bX, k, bY int32
	var bZ, b0, b1, b2, b3, b4, ax, ay, j, c, g, h, i, b5, z, b6 int32
	var b7, b8, az, b9, ae, ca, A, cb, aA, cc, cd, ce, cf, cg, aB, ch int32
	var ci, J, aC, cj, ck, cl, cm, cn, co, cp, aD, cq, cr, K, L, cs int32
	var aE, ct, cu, aF, cv, cw, cx, cy, cz, cA, cB, aG, cC, cD, cE, aH int32
	var cF, af, cG, cH, cI, aI, aJ, cJ, N, O, P, Q, R, S, T, cK int32
	var cL, cM, cN, cO, cP, p, cQ, cR, cS int32
	_ = bJ
	t = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	B = l0
	q = l1
	u = l2
	ag = t
	ah = t
	ai = t
	U = t
	V = t
j:
	aX = m.G1
	if aX == 2 {
		goto k
	}
	y = t
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	v = ag
	o = ah
	C = ai
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	D = u
	d = C
	e = U
	f = V
p:
	bg = m.G1
	ao = 0
	if base.B2i32(bg == ao)|base.B2i32(y == ao) != 0 {
		goto q
	}
	I = D
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	ax = I
	ay = v
t:
	j = ax
	c = ay
	g = d
	h = e
	i = f
a:
	b5 = m.G1
	if b5 != 0 {
		goto u
	}
	z = base.B2i32(B != 2)
v:
	b6 = m.G1
	if b6 == 0 {
		goto w
	}
x:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(y == 1) != 0 {
		goto y
	}
	ae = c
z:
	ca = m.G1
	if ca == 0 {
		aJ = ae
		goto A
	}
	A = ae
B:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(y == 2) != 0 {
		goto C
	}
	af = q
D:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(y == 3) != 0 {
		goto E
	}
	aI = A
F:
	aJ = aI
A:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = aP
	q = aW
	u = aQ
	ag = aR
	ah = aS
	ai = aT
	U = aU
	V = aV
	goto j
c:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = T
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = S
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 32
	m.StepsLeft = b
	return 0
k:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	y = a3
	goto l
m:
	a5 = m.G0
	aj = a5 - 160
	m.G0 = aj
	a6 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	switch a7 - 1 {
	case 0:
		n = 20111656
		goto b
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	case 5:
		goto K
	case 6:
		goto L
	case 19:
		goto M
	}
	n = 20111648
b:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	a8 = *(*int32)(unsafe.Add(a, _consts[51]))
	v = ak
	o = aj
	C = base.B2i32(ak != a8)
	goto n
M:
	n = 20111680
	goto b
J:
	n = 20111640
	goto b
L:
	n = 20111632
	goto b
K:
	n = 20111672
	goto b
I:
	n = 20111624
	goto b
H:
	n = 20111664
	goto b
o:
	if C != 0 {
		j = u
		c = v
		g = C
		h = U
		i = V
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(u+4)))
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	if am < al {
		W = al
		goto e
	}
	an = am & 16777215
	be = *(*int32)(unsafe.Add(a, _consts[23]))
	if be <= an {
		W = 0
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[24])))
	W = bf
e:
	D = bd + 9
	d = bc
	e = o + 16
	f = W
	goto p
q:
	X = 0
	bh = m.G1
	if bh == 2 {
		goto N
	}
	Y = d
	E = D
	F = e
	Z = X
	aa = f
	ap = X
O:
	bs = m.G1
	if bs == 2 {
		goto P
	}
	ab = X
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	G = Y
	s = ap
S:
	bB = m.G1
	aq = 0
	if base.B2i32(bB == aq)|base.B2i32(ab == aq) != 0 {
		goto T
	}
	H = F
U:
	bE = m.G1
	if bE != 0 {
		goto V
	}
	ac = base.B2i32(0 <= H)
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	ad = ac
Y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(ab == 1) != 0 {
		goto Z
	}
d:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G1
	if bV == 1 {
		N = q
		O = D
		P = v
		Q = d
		R = e
		S = f
		T = 0
		goto c
	}
	I = aw
	goto r
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Y = bm
	E = br
	F = bn
	Z = bo
	aa = bp
	ap = bq
	goto O
g:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	aw = 0
	goto f
P:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto Q
R:
	bA = m.G0
	r = bA - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	G = r + 4
	s = r
	goto S
T:
	ar = 0
	m.StepsLeft = b - 1
	bC = Fn10065(m, 2584, G, -1, ar, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		at = G
		au = F
		av = ar
		goto g
	}
	H = bC
	goto U
V:
	ac = G
	goto W
X:
	if ac != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bG = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	if 0 <= Z {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	switch bH - 44 {
	case 0, 10:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 16798667
	ad = s + 20
	goto Y
Z:
	m.StepsLeft = b - 1
	bJ = Fn5172(m, 2532, ad, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bK = m.G1
	if bK == as {
		at = ad
		au = H
		av = as
		goto g
	}
	goto d
aa:
	m.G0 = s + 32
	aw = H
	goto f
s:
	if I != 0 {
		j = I
		c = v
		g = d
		h = e
		i = f
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)+40))
	k = int32(uint32(bX&61440-4096) >> 12)
	switch k {
	case 0:
		goto ab
	case 1:
	default:
		j = k
		c = v
		g = d
		h = e
		i = f
		goto a
	case 3:
		goto ac
	case 5:
		goto ad
	case 7:
		goto ae
	case 9:
		goto af
	case 11:
		goto ag
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[53]))
	ax = k
	ay = b4
	goto t
ad:
	b3 = *(*int32)(unsafe.Add(a, _consts[54]))
	j = k
	c = b3
	g = d
	h = e
	i = f
	goto a
ab:
	b2 = *(*int32)(unsafe.Add(a, _consts[55]))
	j = k
	c = b2
	g = d
	h = e
	i = f
	goto a
ag:
	b1 = *(*int32)(unsafe.Add(a, _consts[56]))
	j = k
	c = b1
	g = d
	h = e
	i = f
	goto a
ae:
	b0 = *(*int32)(unsafe.Add(a, _consts[57]))
	j = k
	c = b0
	g = d
	h = e
	i = f
	goto a
af:
	bZ = *(*int32)(unsafe.Add(a, _consts[58]))
	j = k
	c = bZ
	g = d
	h = e
	i = f
	goto a
ac:
	bY = *(*int32)(unsafe.Add(a, _consts[59]))
	j = k
	c = bY
	g = d
	h = e
	i = f
	goto a
u:
	z = j
	goto v
w:
	if z != 0 {
		A = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	goto x
y:
	m.StepsLeft = b - 1
	b8 = Fn10938(m, 2, o)
	a = m.M
	b = m.StepsLeft
	az = 1
	b9 = m.G1
	if b9 == az {
		N = q
		O = z
		P = c
		Q = g
		R = h
		S = i
		T = az
		goto c
	}
	ae = b8
	goto z
C:
	aA = 0
	cc = m.G1
	if cc == 2 {
		goto ah
	}
	J = A
	aC = aA
ai:
	cj = m.G1
	if cj == 2 {
		goto aj
	}
	aD = aA
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	L = aC
am:
	cs = m.G1
	aE = 0
	if base.B2i32(cs == aE)|base.B2i32(aD == aE) != 0 {
		goto an
	}
	aF = J
ao:
	cv = m.G1
	if cv == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cF = m.G1
	if cF == 1 {
		N = q
		O = z
		P = A
		Q = g
		R = h
		S = i
		T = 2
		goto c
	}
	af = aH
	goto D
ah:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aB)))
	ci = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	J = ch
	aC = ci
	goto ai
aq:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = J
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = L
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	aH = 0
	goto h
aj:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aD = cp
	goto ak
al:
	cr = m.G0
	K = cr - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	L = K
	goto am
an:
	m.StepsLeft = b - 1
	ct = Fn3889(m, 2, L)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aq
	}
	aF = ct
	goto ao
ap:
	m.G0 = L + 16
	aH = aF
	goto h
E:
	m.StepsLeft = b - 1
	cH = Fn3907(m, B, af)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		N = af
		O = z
		P = A
		Q = g
		R = h
		S = i
		T = 3
		goto c
	}
	aI = cH
	goto F
G:
	m.G0 = o + 160
	m.StepsLeft = b
	return aJ
}
func Fn5401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, J, K int32
	var aD, r, aE, aF, s, bH, bI, bJ, bK, bL, bM, bN, e, bO, bP, ah int32
	var bQ, bR, aG, ai, aH, bS, bT, aj, L, c, bU, aI, bV, d, N, bW int32
	var aJ, ak, bX, bY, bZ, b0, b1, aK, b2, b3, t, aL, b4, b5, b6, b7 int32
	var b8, b9, ca, al, cb, aM, O, aN, cc, P, cd, aO, ce, cf, am, cg int32
	var z, aP, ch, ci, an, cj, ck, aQ, cl, aR, cm, aS, aT, aU, cn, co int32
	var cp, cq, cr, cs, aV, ct, cu, cv, ao, cw, u, cx, cy, A, cz, aW int32
	var cA, cB, aX, cC, ap, cD, aq, cE, cF, B, cG, aY, cH, cI, cJ, ar int32
	var cK, as, cL, C, Q, R, cM, cN, cO, aZ, cP, a0, S, T, g, cQ int32
	var a1, cR, at, cS, cT, cU, cV, cW, U, cX, cY, cZ, c0, v, V, a2 int32
	var a3, c1, c2, c3, c4, c5, c6, c7, au, c8, c9, a4, D, h, da, db int32
	var a5, dc, dd, a6, W, de, a7, df, dg, av, aw, dh, a8, di, dj, a9 int32
	var ba, bb, bc, dk, dl, dm, dn, do, dp, X, dq, dr, ds, bd, dt, Y int32
	var du, be, bf, bg, bh, E, F, dv, ax, Z, dw, ay, dx, dy, dz, dA int32
	var dB, aa, dC, dD, dE, dF, w, ab, bi, bj, dG, dH, dI, dJ, dK, dL int32
	var dM, az, dN, dO, bk, G, i, dP, dQ, bl, dR, dS, bm, ac, dT, bn int32
	var dU, dV, aA, aB, dW, bo, dX, dY, bp, bq, br, bs, dZ, d0, d1, d2 int32
	var d3, d4, ad, d5, d6, d7, bt, d8, ae, d9, ea, x, H, af, I, ag int32
	var eb, aC, ec, ed, ee, bu, ef, j, k, l, n, o, p, eg, eh, ei int32
	var ej, ek, el, q, em, en, eo int32
	y = 0
	bv = m.G1
	if bv == 2 {
		goto k
	}
	J = l0
	K = l1
	aD = l2
	r = y
	aE = y
	aF = y
	s = y
l:
	bH = m.G1
	if bH == 2 {
		goto m
	}
	e = y
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	aj = aD
	L = aE
	c = aF
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	d = J
	N = aj
r:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(e == aJ) != 0 {
		goto s
	}
	u = L
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	A = N
v:
	cz = m.G1
	if A != 0 {
		goto w
	}
	aW = 1
x:
	if aW != 0 {
		goto y
	}
	aq = A
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	B = aq
B:
	cG = m.G1
	if B != 0 {
		goto C
	}
	aY = 1
D:
	if aY != 0 {
		goto E
	}
	as = B
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	C = as
	Q = r
	R = s
H:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	aZ = u
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	S = Q
	T = aZ
	g = R
L:
	cQ = m.G1
	if g != 0 {
		goto M
	}
	a1 = 1
N:
	if a1 != 0 {
		goto O
	}
	E = C
	F = T
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	Z = S
R:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	ae = Z
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
V:
	x = d
	H = E
	af = ae
	I = F
	ag = g
b:
	eb = m.G1
	if eb != 0 {
		goto W
	}
	aC = c + 30
X:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	bu = x
Z:
	ef = m.G1
	if ef == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = bA
	K = bG
	aD = bB
	r = bD
	aE = bE
	aF = bC
	s = bF
	goto l
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = p
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 28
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
	e = bN
	goto n
o:
	bP = m.G0
	ah = bP - 32
	m.G0 = ah
	bQ = 0
	*(*uint16)(unsafe.Add(a, uint32(ah)+30)) = uint16(bQ)
	bR = m.G0
	aG = 16
	ai = bR - aG
	m.G0 = ai
	m.StepsLeft = b - 1
	aH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aH
	bS = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	bT = Fn10683(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aG
	aj = 0
	L = bT
	c = ah
	goto p
q:
	if L != 0 {
		aI = J - 1
		bV = *(*int32)(unsafe.Add(a, uint32(aI<<2+K)))
		d = aI
		N = bV
		goto r
	}
	x = J
	H = aj
	af = r
	I = 2713
	ag = s
	goto b
s:
	ak = 0
	bX = m.G1
	if bX == 2 {
		goto ab
	}
	t = N
	aL = ak
ac:
	b4 = m.G1
	if b4 == 2 {
		goto ad
	}
	al = ak
ae:
	cb = m.G1
	if cb == 0 {
		goto af
	}
	O = aL
	aN = ak
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	P = O
ai:
	cd = m.G1
	aO = 0
	if base.B2i32(cd == aO)|base.B2i32(al == aO) != 0 {
		goto aj
	}
	am = t
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	z = am
	aP = P
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
	an = aP
ao:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(al == 1) != 0 {
		goto ap
	}
	aR = z
aq:
	cm = m.G1
	if cm == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		j = d
		k = N
		l = r
		n = L
		o = s
		p = 0
		goto a
	}
	u = ao
	goto t
ab:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	t = b2
	aL = b3
	goto ac
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aU
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	ao = 0
	goto c
ad:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	al = ca
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	O = aM
	aN = aM & 32768
	goto ag
ah:
	if aN != 0 {
		z = t
		aP = O
		goto am
	}
	P = int32(uint32(O)>>16) & 15
	goto ai
aj:
	m.StepsLeft = b - 1
	ce = Fn5876(m, t, P)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aS = t
		aT = P
		aU = 0
		goto d
	}
	am = ce
	goto ak
al:
	ao = am
	goto c
an:
	ci = *(*int32)(unsafe.Add(a, uint32(z+28)))
	an = ci
	goto ao
ap:
	m.StepsLeft = b - 1
	ck = Fn5876(m, z, an)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cl = m.G1
	if cl == aQ {
		aS = z
		aT = an
		aU = aQ
		goto d
	}
	aR = ck
	goto aq
ar:
	ao = aR
	goto c
u:
	cy = *(*int32)(unsafe.Add(a, _consts[60]))
	A = cy
	goto v
w:
	aW = cz
	goto x
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto as
	}
	ap = A
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
av:
	aq = ap
	goto z
as:
	m.StepsLeft = b - 1
	cB = Fn9860(m, 16866964, 9)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cC = m.G1
	if cC == aX {
		j = d
		k = A
		l = r
		n = u
		o = s
		p = aX
		goto a
	}
	ap = cB
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[60])) = ap
	goto av
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	cF = *(*int32)(unsafe.Add(a, _consts[61]))
	B = cF
	goto B
C:
	aY = cG
	goto D
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto aw
	}
	ar = B
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
az:
	as = ar
	goto F
aw:
	m.StepsLeft = b - 1
	cI = Fn9860(m, 16848727, 15)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = d
		k = B
		l = r
		n = u
		o = s
		p = 2
		goto a
	}
	ar = cI
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[61])) = ar
	goto az
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	C = 0
	Q = c + 20
	R = c + 12
	goto H
I:
	m.StepsLeft = b - 1
	cN = Fn4375(m, u, Q, 0, 2, R)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = d
		k = C
		l = Q
		n = u
		o = R
		p = 3
		goto a
	}
	aZ = cN
	goto J
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = a0
	T = 2713
	g = base.B2i32(a0 == 10)
	goto L
M:
	a1 = cQ
	goto N
O:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 4) != 0 {
		goto aA
	}
	Y = C
aB:
	du = m.G1
	if du != 0 {
		goto aC
	}
	if Y != 0 {
		goto aD
	}
	be = 2713
aE:
	if Y != 0 {
		goto aF
	}
	bf = 0
aG:
	bg = be
	bh = bf
aH:
	E = bh
	F = bg
	goto P
aA:
	at = 0
	cS = m.G1
	if cS == 2 {
		goto aI
	}
	v = S
	V = 16866964
	a2 = at
	a3 = at
aJ:
	c1 = m.G1
	if c1 == 2 {
		goto aK
	}
	au = at
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
	D = a2
	h = a3
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
	db = m.G1
	a5 = 0
	if base.B2i32(db == a5)|base.B2i32(au == a5) != 0 {
		goto aP
	}
aQ:
	dd = m.G1
	if dd != 0 {
		goto aR
	}
	a6 = base.B2i32(v != 2)
aS:
	W = a6
e:
	de = m.G1
	if de == 0 {
		goto aT
	}
	a7 = W
aU:
	df = m.G1
	if df == 0 {
		goto aV
	}
	av = v
	aw = V
aW:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(au == 1) != 0 {
		goto aX
	}
aY:
	dj = m.G1
	if dj == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		j = d
		k = C
		l = S
		n = T
		o = g
		p = 4
		goto a
	}
	Y = bd
	goto aB
aI:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = cX
	V = cY
	a2 = c0
	a3 = cZ
	goto aJ
g:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bc
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a9
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bb
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	bd = 0
	goto f
aK:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	au = c7
	goto aL
aM:
	c9 = m.G0
	a4 = c9 - 32
	m.G0 = a4
	D = 1
	h = a4
	goto aN
aO:
	switch v {
	case 0:
		goto a0
	default:
	case 6:
		W = D
		goto e
	}
	a7 = D
	goto aU
a0:
	W = 0
	goto e
aP:
	m.StepsLeft = b - 1
	Fn4977(m, 19368736, h)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		a9 = v
		ba = V
		bb = D
		bc = 0
		goto g
	}
	goto aQ
aR:
	a6 = D
	goto aS
aT:
	m.G0 = h + 32
	bd = W
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	av = dg
	aw = h + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4959(m, av, 19368736, aw)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	di = m.G1
	if di == a8 {
		a9 = av
		ba = aw
		bb = a7
		bc = a8
		goto g
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bg = T
	bh = Y
	goto aH
aD:
	be = 2714
	goto aE
aF:
	bf = 2715
	goto aG
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax == 10 {
		x = d
		H = E
		af = ax
		I = F
		ag = g
		goto b
	}
	Z = ax
	goto R
S:
	ay = 0
	dx = m.G1
	if dx == 2 {
		goto a1
	}
	w = Z
	ab = 16848727
	bi = ay
	bj = ay
a2:
	dG = m.G1
	if dG == 2 {
		goto a3
	}
	az = ay
a4:
	dN = m.G1
	if dN == 0 {
		goto a5
	}
	G = bi
	i = bj
a6:
	dP = m.G1
	if dP == 0 {
		goto a7
	}
	dQ = m.G1
	bl = 0
	if base.B2i32(dQ == bl)|base.B2i32(az == bl) != 0 {
		goto a8
	}
a9:
	dS = m.G1
	if dS != 0 {
		goto ba
	}
	bm = base.B2i32(w != 2)
bb:
	ac = bm
h:
	dT = m.G1
	if dT == 0 {
		goto bc
	}
	bn = ac
bd:
	dU = m.G1
	if dU == 0 {
		goto be
	}
	aA = w
	aB = ab
bf:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(az == 1) != 0 {
		goto bg
	}
bh:
	dY = m.G1
	if dY == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		j = d
		k = E
		l = Z
		n = F
		o = g
		p = 5
		goto a
	}
	ae = bt
	goto T
a1:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = dC
	ab = dD
	bi = dF
	bj = dE
	goto a2
j:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bs
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bp
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = br
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bt = 0
	goto i
a3:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	az = dM
	goto a4
a5:
	dO = m.G0
	bk = dO - 32
	m.G0 = bk
	G = 1
	i = bk
	goto a6
a7:
	switch w {
	case 0:
		goto bj
	default:
	case 6:
		ac = G
		goto h
	}
	bn = G
	goto bd
bj:
	ac = 0
	goto h
a8:
	m.StepsLeft = b - 1
	Fn4977(m, 19368736, i)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		bp = w
		bq = ab
		br = G
		bs = 0
		goto j
	}
	goto a9
ba:
	bm = G
	goto bb
bc:
	m.G0 = i + 32
	bt = ac
	goto i
be:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = dV
	aB = i + 16
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn4959(m, aA, 19368736, aB)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dX = m.G1
	if dX == bo {
		bp = aA
		bq = aB
		br = bn
		bs = bo
		goto j
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if ae != 0 {
		x = d
		H = E
		af = ae
		I = F
		ag = g
		goto b
	}
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ea)
	goto V
W:
	aC = af
	goto X
Y:
	m.StepsLeft = b - 1
	ed = Fn5477(m, I, x, K, aC, H)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = x
		k = H
		l = aC
		n = I
		o = ag
		p = 6
		goto a
	}
	bu = ed
	goto Z
aa:
	m.G0 = c + 32
	m.StepsLeft = b
	return bu
}
func Fn5451(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, av, u, v int32
	var w, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, aw, ax, T int32
	var d, g, bn, x, ay, U, V, W, bo, az, bp, bq, h, L, br, X int32
	var bs, Y, bt, bu, N, bv, bw, bx, by, bz, Z, bA, bB, bC, e, aA int32
	var y, bD, bE, bF, bG, bH, bI, bJ, O, bK, q, bL, bM, aB, aC, z int32
	var A, aD, bN, aa, aE, bO, aF, bP, bQ, bR, aG, bS, P, bT, bU, bV int32
	var aH, B, C, bW, aI, bX, bY, aJ, aK, aL, bZ, b0, ab, b1, b2, b3 int32
	var ac, ad, ae, af, b4, b5, b6, b7, b8, b9, ag, ca, cb, cc, aM, aN int32
	var cd, ah, ce, D, cf, cg, aO, aP, ai, E, F, ch, Q, aj, ak, ci int32
	var cj, ck, aQ, cl, cm, aR, aS, cn, aT, aU, aV, al, co, cp, aW, r int32
	var G, H, I, J, cq, cr, cs, aX, am, an, ao, ap, ct, cu, R, cv int32
	var cw, cx, S, aq, ar, as, at, cy, cz, cA, aY, aZ, a0, a1, a2, cB int32
	var cC, au, cD, cE, cF, i, j, k, l, n, o, cG, cH, cI, cJ, cK int32
	var cL, K, cM, cN, cO int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	av = s
	u = s
	v = s
	w = s
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	f = s
i:
	bk = m.G1
	if bk != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	T = p
	d = v
	g = w
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	V = T
	W = u
o:
	bo = m.G1
	az = 0
	if base.B2i32(bo == az)|base.B2i32(f == az) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	h = V
	L = W
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ah = L
v:
	ce = m.G1
	if ce != 0 {
		goto w
	}
	D = base.B2i32(ah == 0)
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	ai = c
	E = D
	F = g
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	ak = ai
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	aQ = ak
F:
	cl = m.G1
	if cl != 0 {
		goto G
	}
	if F&1 != 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cm
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+144))))
	cn = base.B2i32(aS == 0)
	if aS == 0 {
		aY = cn
		aZ = h
		a0 = E
		a1 = d
		a2 = F
		goto J
	}
	aT = 4
K:
	aU = E
	aV = F
	al = aT
L:
	co = m.G1
	if co == 0 {
		goto M
	}
	r = al
	G = h
	H = aU
	I = d
	J = aV
b:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	aX = r
	am = G
	an = H
	ao = I
	ap = J
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
	R = aX
S:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	S = R
	aq = am
	ar = an
	as = ao
	at = ap
W:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	aY = S
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
J:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	au = aY
ab:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a8
	av = bc
	u = bb
	v = a9
	w = ba
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = o
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto i
j:
	p = av
	goto k
l:
	if p != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	if c&3 != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	T = ax
	d = ax
	g = aw
	goto m
n:
	x = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 19359240)
	if x == 19359240 {
		h = x
		L = ay
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto af
	}
	V = U
	W = ay
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, d, 19359240)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = c
		j = V
		k = W
		l = d
		n = g
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if g&1 == 0 {
		goto ag
	}
	Y = X
ah:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y+144))))
	if bt == 0 {
		aX = c
		am = Y
		an = L
		ao = X
		ap = g
		goto Q
	}
	m.StepsLeft = b
	return 6
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bs
	goto ah
u:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto ai
	}
	e = c
	aA = N
	y = N
aj:
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	O = N
al:
	bK = m.G1
	if bK != 0 {
		goto am
	}
	q = base.B2i32(e == 0)
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	z = q
	A = y
	aD = N
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
ar:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(O == aF) != 0 {
		goto as
	}
at:
	bQ = m.G1
	if bQ == 0 {
		goto au
	}
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
	B = z
	C = A
c:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(O == 1) != 0 {
		goto ax
	}
ay:
	bY = m.G1
	if bY == 0 {
		goto az
	}
	aJ = e
	aK = B
	aL = C
aA:
	bZ = m.G1
	if bZ == 0 {
		goto aB
	}
	ab = aJ
aC:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(O == 2) != 0 {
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
e:
	aN = 1
	cd = m.G1
	if cd == aN {
		i = c
		j = h
		k = L
		l = d
		n = g
		o = aN
		goto a
	}
	ah = aM
	goto v
ai:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e = bA
	aA = bB
	y = bC
	goto aj
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = af
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aM = 0
	goto e
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto al
am:
	q = aA
	goto an
ao:
	if q != 0 {
		B = q
		C = y
		goto c
	}
	if e&3 != 0 {
		B = q
		C = y
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&31 != 12 {
		B = q
		C = y
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = aB & -2
	z = aC
	A = aB
	aD = aC
	goto ap
aq:
	aa = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 19359240 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aE != 0 {
		aa = aE
		goto aG
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4999(m, z, 19359240)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ac = e
		ad = z
		ae = A
		af = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aG = e + 20
	if A&1 == 0 {
		goto aH
	}
	P = aG
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bT == 0 {
		aJ = P
		aK = z
		aL = A
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	m.StepsLeft = b - 1
	bV = Fn12238(m)
	a = m.M
	b = m.StepsLeft
	if bV == bU {
		goto aJ
	}
	aH = 0
aK:
	aM = aH
	goto e
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = bS
	goto aI
aJ:
	aH = 6
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn5000(m, e, 16798746)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bX = m.G1
	if bX == aI {
		ac = e
		ad = B
		ae = C
		af = aI
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = b0
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ac = ab
		ad = aK
		ae = aL
		af = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = ah
	goto x
y:
	if D == 0 {
		aU = D
		aV = g
		al = 256
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&31 != 12 {
		S = c
		aq = h
		ar = D
		as = d
		at = g
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ai = aP
	E = aP
	F = aO
	goto z
A:
	Q = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 19359240 {
		aQ = Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aj != 0 {
		Q = aj
		goto aL
	}
	ak = aj
	goto B
C:
	m.StepsLeft = b - 1
	Fn4999(m, E, 19359240)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = ak
		j = h
		k = E
		l = d
		n = F
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = aQ
	goto K
H:
	aR = d
	goto I
M:
	cp = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cp&al != 0 {
		goto aM
	}
	aW = 0
aN:
	m.StepsLeft = b
	return aW
aM:
	aW = 6
	goto aN
N:
	m.StepsLeft = b - 1
	Fn5000(m, r, 16798746)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		i = r
		j = G
		k = H
		l = I
		n = J
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cu
	goto S
T:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = R
		j = am
		k = an
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn5000(m, S, 16798746)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = S
		j = aq
		k = ar
		l = as
		n = at
		o = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cC
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, au, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = au
		j = aZ
		k = a0
		l = a1
		n = a2
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5452(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, av, u, v int32
	var w, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, aw, ax, T int32
	var d, g, bn, x, ay, U, V, W, bo, az, bp, bq, h, L, br, X int32
	var bs, Y, bt, bu, N, bv, bw, bx, by, bz, Z, bA, bB, bC, e, aA int32
	var y, bD, bE, bF, bG, bH, bI, bJ, O, bK, q, bL, bM, aB, aC, z int32
	var A, aD, bN, aa, aE, bO, aF, bP, bQ, bR, aG, bS, P, bT, bU, bV int32
	var aH, B, C, bW, aI, bX, bY, aJ, aK, aL, bZ, b0, ab, b1, b2, b3 int32
	var ac, ad, ae, af, b4, b5, b6, b7, b8, b9, ag, ca, cb, cc, aM, aN int32
	var cd, ah, ce, D, cf, cg, aO, aP, ai, E, F, ch, Q, aj, ak, ci int32
	var cj, ck, aQ, cl, cm, aR, aS, cn, aT, aU, aV, al, co, cp, aW, r int32
	var G, H, I, J, cq, cr, cs, aX, am, an, ao, ap, ct, cu, R, cv int32
	var cw, cx, S, aq, ar, as, at, cy, cz, cA, aY, aZ, a0, a1, a2, cB int32
	var cC, au, cD, cE, cF, i, j, k, l, n, o, cG, cH, cI, cJ, cK int32
	var cL, K, cM, cN, cO int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	av = s
	u = s
	v = s
	w = s
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	f = s
i:
	bk = m.G1
	if bk != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	T = p
	d = v
	g = w
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	V = T
	W = u
o:
	bo = m.G1
	az = 0
	if base.B2i32(bo == az)|base.B2i32(f == az) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	h = V
	L = W
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ah = L
v:
	ce = m.G1
	if ce != 0 {
		goto w
	}
	D = base.B2i32(ah == 0)
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	ai = c
	E = D
	F = g
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	ak = ai
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	aQ = ak
F:
	cl = m.G1
	if cl != 0 {
		goto G
	}
	if F&1 != 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cm
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+144))))
	cn = base.B2i32(aS == 0)
	if aS == 0 {
		aY = cn
		aZ = h
		a0 = E
		a1 = d
		a2 = F
		goto J
	}
	aT = 4
K:
	aU = E
	aV = F
	al = aT
L:
	co = m.G1
	if co == 0 {
		goto M
	}
	r = al
	G = h
	H = aU
	I = d
	J = aV
b:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	aX = r
	am = G
	an = H
	ao = I
	ap = J
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
	R = aX
S:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	S = R
	aq = am
	ar = an
	as = ao
	at = ap
W:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	aY = S
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
J:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	au = aY
ab:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a8
	av = bc
	u = bb
	v = a9
	w = ba
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = o
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto i
j:
	p = av
	goto k
l:
	if p != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	if c&3 != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	T = ax
	d = ax
	g = aw
	goto m
n:
	x = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 19359240)
	if x == 19359240 {
		h = x
		L = ay
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto af
	}
	V = U
	W = ay
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, d, 19359240)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = c
		j = V
		k = W
		l = d
		n = g
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if g&1 == 0 {
		goto ag
	}
	Y = X
ah:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y+144))))
	if bt == 0 {
		aX = c
		am = Y
		an = L
		ao = X
		ap = g
		goto Q
	}
	m.StepsLeft = b
	return 6
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bs
	goto ah
u:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto ai
	}
	e = c
	aA = N
	y = N
aj:
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	O = N
al:
	bK = m.G1
	if bK != 0 {
		goto am
	}
	q = base.B2i32(e == 0)
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	z = q
	A = y
	aD = N
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
ar:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(O == aF) != 0 {
		goto as
	}
at:
	bQ = m.G1
	if bQ == 0 {
		goto au
	}
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
	B = z
	C = A
c:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(O == 1) != 0 {
		goto ax
	}
ay:
	bY = m.G1
	if bY == 0 {
		goto az
	}
	aJ = e
	aK = B
	aL = C
aA:
	bZ = m.G1
	if bZ == 0 {
		goto aB
	}
	ab = aJ
aC:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(O == 2) != 0 {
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
e:
	aN = 1
	cd = m.G1
	if cd == aN {
		i = c
		j = h
		k = L
		l = d
		n = g
		o = aN
		goto a
	}
	ah = aM
	goto v
ai:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e = bA
	aA = bB
	y = bC
	goto aj
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = af
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aM = 0
	goto e
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto al
am:
	q = aA
	goto an
ao:
	if q != 0 {
		B = q
		C = y
		goto c
	}
	if e&3 != 0 {
		B = q
		C = y
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&31 != 12 {
		B = q
		C = y
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = aB & -2
	z = aC
	A = aB
	aD = aC
	goto ap
aq:
	aa = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 19359240 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aE != 0 {
		aa = aE
		goto aG
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4999(m, z, 19359240)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ac = e
		ad = z
		ae = A
		af = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aG = e + 20
	if A&1 == 0 {
		goto aH
	}
	P = aG
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bT == 0 {
		aJ = P
		aK = z
		aL = A
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	m.StepsLeft = b - 1
	bV = Fn12239(m)
	a = m.M
	b = m.StepsLeft
	if bV == bU {
		goto aJ
	}
	aH = 0
aK:
	aM = aH
	goto e
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = bS
	goto aI
aJ:
	aH = 6
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn5000(m, e, 16798746)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bX = m.G1
	if bX == aI {
		ac = e
		ad = B
		ae = C
		af = aI
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = b0
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ac = ab
		ad = aK
		ae = aL
		af = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = ah
	goto x
y:
	if D == 0 {
		aU = D
		aV = g
		al = 256
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&31 != 12 {
		S = c
		aq = h
		ar = D
		as = d
		at = g
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ai = aP
	E = aP
	F = aO
	goto z
A:
	Q = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 19359240 {
		aQ = Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aj != 0 {
		Q = aj
		goto aL
	}
	ak = aj
	goto B
C:
	m.StepsLeft = b - 1
	Fn4999(m, E, 19359240)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = ak
		j = h
		k = E
		l = d
		n = F
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = aQ
	goto K
H:
	aR = d
	goto I
M:
	cp = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cp&al != 0 {
		goto aM
	}
	aW = 0
aN:
	m.StepsLeft = b
	return aW
aM:
	aW = 6
	goto aN
N:
	m.StepsLeft = b - 1
	Fn5000(m, r, 16798746)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		i = r
		j = G
		k = H
		l = I
		n = J
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cu
	goto S
T:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = R
		j = am
		k = an
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn5000(m, S, 16798746)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = S
		j = aq
		k = ar
		l = as
		n = at
		o = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cC
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, au, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = au
		j = aZ
		k = a0
		l = a1
		n = a2
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5454(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, av, u, v int32
	var w, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, aw, ax, T int32
	var d, g, bn, x, ay, U, V, W, bo, az, bp, bq, h, L, br, X int32
	var bs, Y, bt, bu, N, bv, bw, bx, by, bz, Z, bA, bB, bC, e, aA int32
	var y, bD, bE, bF, bG, bH, bI, bJ, O, bK, q, bL, bM, aB, aC, z int32
	var A, aD, bN, aa, aE, bO, aF, bP, bQ, bR, aG, bS, P, bT, bU, bV int32
	var aH, B, C, bW, aI, bX, bY, aJ, aK, aL, bZ, b0, ab, b1, b2, b3 int32
	var ac, ad, ae, af, b4, b5, b6, b7, b8, b9, ag, ca, cb, cc, aM, aN int32
	var cd, ah, ce, D, cf, cg, aO, aP, ai, E, F, ch, Q, aj, ak, ci int32
	var cj, ck, aQ, cl, cm, aR, aS, cn, aT, aU, aV, al, co, cp, aW, r int32
	var G, H, I, J, cq, cr, cs, aX, am, an, ao, ap, ct, cu, R, cv int32
	var cw, cx, S, aq, ar, as, at, cy, cz, cA, aY, aZ, a0, a1, a2, cB int32
	var cC, au, cD, cE, cF, i, j, k, l, n, o, cG, cH, cI, cJ, cK int32
	var cL, K, cM, cN, cO int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	av = s
	u = s
	v = s
	w = s
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	f = s
i:
	bk = m.G1
	if bk != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	T = p
	d = v
	g = w
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	V = T
	W = u
o:
	bo = m.G1
	az = 0
	if base.B2i32(bo == az)|base.B2i32(f == az) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	h = V
	L = W
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ah = L
v:
	ce = m.G1
	if ce != 0 {
		goto w
	}
	D = base.B2i32(ah == 0)
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	ai = c
	E = D
	F = g
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	ak = ai
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	aQ = ak
F:
	cl = m.G1
	if cl != 0 {
		goto G
	}
	if F&1 != 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cm
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+144))))
	cn = base.B2i32(aS == 0)
	if aS == 0 {
		aY = cn
		aZ = h
		a0 = E
		a1 = d
		a2 = F
		goto J
	}
	aT = 2
K:
	aU = E
	aV = F
	al = aT
L:
	co = m.G1
	if co == 0 {
		goto M
	}
	r = al
	G = h
	H = aU
	I = d
	J = aV
b:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	aX = r
	am = G
	an = H
	ao = I
	ap = J
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
	R = aX
S:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	S = R
	aq = am
	ar = an
	as = ao
	at = ap
W:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	aY = S
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
J:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	au = aY
ab:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a8
	av = bc
	u = bb
	v = a9
	w = ba
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = o
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto i
j:
	p = av
	goto k
l:
	if p != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	if c&3 != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	T = ax
	d = ax
	g = aw
	goto m
n:
	x = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 19359240)
	if x == 19359240 {
		h = x
		L = ay
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto af
	}
	V = U
	W = ay
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, d, 19359240)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = c
		j = V
		k = W
		l = d
		n = g
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if g&1 == 0 {
		goto ag
	}
	Y = X
ah:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y+144))))
	if bt == 0 {
		aX = c
		am = Y
		an = L
		ao = X
		ap = g
		goto Q
	}
	m.StepsLeft = b
	return 6
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bs
	goto ah
u:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto ai
	}
	e = c
	aA = N
	y = N
aj:
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	O = N
al:
	bK = m.G1
	if bK != 0 {
		goto am
	}
	q = base.B2i32(e == 0)
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	z = q
	A = y
	aD = N
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
ar:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(O == aF) != 0 {
		goto as
	}
at:
	bQ = m.G1
	if bQ == 0 {
		goto au
	}
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
	B = z
	C = A
c:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(O == 1) != 0 {
		goto ax
	}
ay:
	bY = m.G1
	if bY == 0 {
		goto az
	}
	aJ = e
	aK = B
	aL = C
aA:
	bZ = m.G1
	if bZ == 0 {
		goto aB
	}
	ab = aJ
aC:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(O == 2) != 0 {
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
e:
	aN = 1
	cd = m.G1
	if cd == aN {
		i = c
		j = h
		k = L
		l = d
		n = g
		o = aN
		goto a
	}
	ah = aM
	goto v
ai:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e = bA
	aA = bB
	y = bC
	goto aj
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = af
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aM = 0
	goto e
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto al
am:
	q = aA
	goto an
ao:
	if q != 0 {
		B = q
		C = y
		goto c
	}
	if e&3 != 0 {
		B = q
		C = y
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&31 != 12 {
		B = q
		C = y
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = aB & -2
	z = aC
	A = aB
	aD = aC
	goto ap
aq:
	aa = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 19359240 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aE != 0 {
		aa = aE
		goto aG
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4999(m, z, 19359240)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ac = e
		ad = z
		ae = A
		af = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aG = e + 20
	if A&1 == 0 {
		goto aH
	}
	P = aG
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bT == 0 {
		aJ = P
		aK = z
		aL = A
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	m.StepsLeft = b - 1
	bV = Fn12238(m)
	a = m.M
	b = m.StepsLeft
	if bV == bU {
		goto aJ
	}
	aH = 0
aK:
	aM = aH
	goto e
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = bS
	goto aI
aJ:
	aH = 6
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn5000(m, e, 16798746)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bX = m.G1
	if bX == aI {
		ac = e
		ad = B
		ae = C
		af = aI
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = b0
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ac = ab
		ad = aK
		ae = aL
		af = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = ah
	goto x
y:
	if D == 0 {
		aU = D
		aV = g
		al = 128
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&31 != 12 {
		S = c
		aq = h
		ar = D
		as = d
		at = g
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ai = aP
	E = aP
	F = aO
	goto z
A:
	Q = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 19359240 {
		aQ = Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aj != 0 {
		Q = aj
		goto aL
	}
	ak = aj
	goto B
C:
	m.StepsLeft = b - 1
	Fn4999(m, E, 19359240)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = ak
		j = h
		k = E
		l = d
		n = F
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = aQ
	goto K
H:
	aR = d
	goto I
M:
	cp = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cp&al != 0 {
		goto aM
	}
	aW = 0
aN:
	m.StepsLeft = b
	return aW
aM:
	aW = 6
	goto aN
N:
	m.StepsLeft = b - 1
	Fn5000(m, r, 16798746)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		i = r
		j = G
		k = H
		l = I
		n = J
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cu
	goto S
T:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = R
		j = am
		k = an
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn5000(m, S, 16798746)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = S
		j = aq
		k = ar
		l = as
		n = at
		o = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cC
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, au, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = au
		j = aZ
		k = a0
		l = a1
		n = a2
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5455(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, av, u, v int32
	var w, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, aw, ax, T int32
	var d, g, bn, x, ay, U, V, W, bo, az, bp, bq, h, L, br, X int32
	var bs, Y, bt, bu, N, bv, bw, bx, by, bz, Z, bA, bB, bC, e, aA int32
	var y, bD, bE, bF, bG, bH, bI, bJ, O, bK, q, bL, bM, aB, aC, z int32
	var A, aD, bN, aa, aE, bO, aF, bP, bQ, bR, aG, bS, P, bT, bU, bV int32
	var aH, B, C, bW, aI, bX, bY, aJ, aK, aL, bZ, b0, ab, b1, b2, b3 int32
	var ac, ad, ae, af, b4, b5, b6, b7, b8, b9, ag, ca, cb, cc, aM, aN int32
	var cd, ah, ce, D, cf, cg, aO, aP, ai, E, F, ch, Q, aj, ak, ci int32
	var cj, ck, aQ, cl, cm, aR, aS, cn, aT, aU, aV, al, co, cp, aW, r int32
	var G, H, I, J, cq, cr, cs, aX, am, an, ao, ap, ct, cu, R, cv int32
	var cw, cx, S, aq, ar, as, at, cy, cz, cA, aY, aZ, a0, a1, a2, cB int32
	var cC, au, cD, cE, cF, i, j, k, l, n, o, cG, cH, cI, cJ, cK int32
	var cL, K, cM, cN, cO int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	av = s
	u = s
	v = s
	w = s
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	f = s
i:
	bk = m.G1
	if bk != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	T = p
	d = v
	g = w
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	V = T
	W = u
o:
	bo = m.G1
	az = 0
	if base.B2i32(bo == az)|base.B2i32(f == az) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	h = V
	L = W
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ah = L
v:
	ce = m.G1
	if ce != 0 {
		goto w
	}
	D = base.B2i32(ah == 0)
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	ai = c
	E = D
	F = g
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	ak = ai
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	aQ = ak
F:
	cl = m.G1
	if cl != 0 {
		goto G
	}
	if F&1 != 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cm
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+144))))
	cn = base.B2i32(aS == 0)
	if aS == 0 {
		aY = cn
		aZ = h
		a0 = E
		a1 = d
		a2 = F
		goto J
	}
	aT = 2
K:
	aU = E
	aV = F
	al = aT
L:
	co = m.G1
	if co == 0 {
		goto M
	}
	r = al
	G = h
	H = aU
	I = d
	J = aV
b:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	aX = r
	am = G
	an = H
	ao = I
	ap = J
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
	R = aX
S:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	S = R
	aq = am
	ar = an
	as = ao
	at = ap
W:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	aY = S
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
J:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	au = aY
ab:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a8
	av = bc
	u = bb
	v = a9
	w = ba
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = o
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto i
j:
	p = av
	goto k
l:
	if p != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	if c&3 != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	T = ax
	d = ax
	g = aw
	goto m
n:
	x = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 19359240)
	if x == 19359240 {
		h = x
		L = ay
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto af
	}
	V = U
	W = ay
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, d, 19359240)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = c
		j = V
		k = W
		l = d
		n = g
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if g&1 == 0 {
		goto ag
	}
	Y = X
ah:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y+144))))
	if bt == 0 {
		aX = c
		am = Y
		an = L
		ao = X
		ap = g
		goto Q
	}
	m.StepsLeft = b
	return 6
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bs
	goto ah
u:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto ai
	}
	e = c
	aA = N
	y = N
aj:
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	O = N
al:
	bK = m.G1
	if bK != 0 {
		goto am
	}
	q = base.B2i32(e == 0)
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	z = q
	A = y
	aD = N
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
ar:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(O == aF) != 0 {
		goto as
	}
at:
	bQ = m.G1
	if bQ == 0 {
		goto au
	}
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
	B = z
	C = A
c:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(O == 1) != 0 {
		goto ax
	}
ay:
	bY = m.G1
	if bY == 0 {
		goto az
	}
	aJ = e
	aK = B
	aL = C
aA:
	bZ = m.G1
	if bZ == 0 {
		goto aB
	}
	ab = aJ
aC:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(O == 2) != 0 {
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
e:
	aN = 1
	cd = m.G1
	if cd == aN {
		i = c
		j = h
		k = L
		l = d
		n = g
		o = aN
		goto a
	}
	ah = aM
	goto v
ai:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e = bA
	aA = bB
	y = bC
	goto aj
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = af
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aM = 0
	goto e
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto al
am:
	q = aA
	goto an
ao:
	if q != 0 {
		B = q
		C = y
		goto c
	}
	if e&3 != 0 {
		B = q
		C = y
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&31 != 12 {
		B = q
		C = y
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = aB & -2
	z = aC
	A = aB
	aD = aC
	goto ap
aq:
	aa = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 19359240 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aE != 0 {
		aa = aE
		goto aG
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4999(m, z, 19359240)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ac = e
		ad = z
		ae = A
		af = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aG = e + 20
	if A&1 == 0 {
		goto aH
	}
	P = aG
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bT == 0 {
		aJ = P
		aK = z
		aL = A
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	m.StepsLeft = b - 1
	bV = Fn12239(m)
	a = m.M
	b = m.StepsLeft
	if bV == bU {
		goto aJ
	}
	aH = 0
aK:
	aM = aH
	goto e
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = bS
	goto aI
aJ:
	aH = 6
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn5000(m, e, 16798746)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bX = m.G1
	if bX == aI {
		ac = e
		ad = B
		ae = C
		af = aI
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = b0
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ac = ab
		ad = aK
		ae = aL
		af = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = ah
	goto x
y:
	if D == 0 {
		aU = D
		aV = g
		al = 128
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&31 != 12 {
		S = c
		aq = h
		ar = D
		as = d
		at = g
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ai = aP
	E = aP
	F = aO
	goto z
A:
	Q = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 19359240 {
		aQ = Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aj != 0 {
		Q = aj
		goto aL
	}
	ak = aj
	goto B
C:
	m.StepsLeft = b - 1
	Fn4999(m, E, 19359240)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = ak
		j = h
		k = E
		l = d
		n = F
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = aQ
	goto K
H:
	aR = d
	goto I
M:
	cp = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cp&al != 0 {
		goto aM
	}
	aW = 0
aN:
	m.StepsLeft = b
	return aW
aM:
	aW = 6
	goto aN
N:
	m.StepsLeft = b - 1
	Fn5000(m, r, 16798746)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		i = r
		j = G
		k = H
		l = I
		n = J
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cu
	goto S
T:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = R
		j = am
		k = an
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn5000(m, S, 16798746)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = S
		j = aq
		k = ar
		l = as
		n = at
		o = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cC
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, au, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = au
		j = aZ
		k = a0
		l = a1
		n = a2
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5457(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a5, a6, a7, a8, a9, t, ba, bb, bc, bd, be, c, az, u, v int32
	var w, bf, bg, bh, bi, bj, bk, bl, f, bm, p, bn, bo, aA, aB, X int32
	var N, e, bp, x, aC, Y, Z, aa, bq, aD, br, bs, aE, ab, bt, O int32
	var bu, P, bv, h, y, g, bw, bx, Q, by, bz, bA, bB, bC, ac, bD int32
	var bE, bF, d, aF, z, bG, bH, bI, bJ, bK, bL, bM, R, bN, q, bO int32
	var bP, aG, aH, A, B, aI, bQ, ad, aJ, bR, aK, bS, bT, bU, aL, bV int32
	var S, bW, bX, bY, aM, C, D, bZ, aN, b0, b1, aO, aP, aQ, b2, b3 int32
	var ae, b4, b5, b6, af, ag, ah, ai, b7, b8, b9, ca, cb, cc, aj, cd int32
	var ce, cf, aR, aS, cg, E, ch, ci, aT, aU, ak, F, G, cj, T, al int32
	var am, ck, cl, cm, aV, cn, an, co, aW, cp, aX, U, ao, ap, cq, cr int32
	var aY, r, H, I, J, K, cs, ct, cu, aZ, aq, ar, as, at, cv, cw int32
	var V, cx, cy, cz, W, au, av, aw, ax, cA, cB, cC, a0, a1, a2, a3 int32
	var a4, cD, cE, ay, cF, cG, cH, i, j, k, l, n, o, cI, cJ, cK int32
	var cL, cM, cN, L, cO, cP, cQ int32
	s = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	c = l0
	az = s
	u = s
	v = s
	w = s
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	f = s
j:
	bm = m.G1
	if bm != 0 {
		goto k
	}
	p = base.B2i32(c == 0)
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	X = p
	N = v
	e = w
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	Z = X
	aa = u
p:
	bq = m.G1
	aD = 0
	if base.B2i32(bq == aD)|base.B2i32(f == aD) != 0 {
		goto q
	}
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	aE = Z
	ab = aa
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	h = aE
	y = ab
	g = N
v:
	bw = m.G1
	if bw|y == 0 {
		goto w
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	E = y
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	ak = c
	F = E
	G = e
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	am = ak
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
	aV = am
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	aX = aV
I:
	U = aX
	ao = F
	ap = G
e:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	r = U
	H = h
	I = ao
	J = g
	K = ap
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	cu = m.G1
	if cu == 0 {
		goto M
	}
	aZ = r
	aq = H
	ar = I
	as = J
	at = K
N:
	cv = m.G1
	if cv == 0 {
		goto O
	}
	V = aZ
P:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	W = V
	au = aq
	av = ar
	aw = as
	ax = at
T:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	cC = m.G1
	if cC == 0 {
		goto W
	}
	a0 = W
	a1 = au
	a2 = av
	a3 = aw
	a4 = ax
X:
	cD = m.G1
	if cD == 0 {
		goto Y
	}
	ay = a0
Z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	cH = m.G1
	if cH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = ba
	az = be
	u = bd
	v = bb
	w = bc
	goto h
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = o
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = n
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	m.StepsLeft = b
	return 0
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto j
k:
	p = az
	goto l
m:
	if p != 0 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	if c&3 != 0 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&31 != 12 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	X = aB
	N = aB
	e = aA
	goto n
o:
	x = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(x == 19359240)
	if x == 19359240 {
		aE = x
		ab = aC
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto ad
	}
	Z = Y
	aa = aC
	goto p
q:
	m.StepsLeft = b - 1
	Fn4999(m, N, 19359240)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		i = c
		j = Z
		k = aa
		l = N
		n = e
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = c + 20
	if e&1 == 0 {
		goto ae
	}
	P = O
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bv == 0 {
		aZ = c
		aq = P
		ar = ab
		as = O
		at = e
		goto N
	}
	h = P
	y = 0
	g = O
	goto v
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bu
	goto af
w:
	U = 73
	ao = y
	ap = e
	goto e
x:
	Q = 0
	by = m.G1
	if by == 2 {
		goto ag
	}
	d = c
	aF = Q
	z = Q
ah:
	bG = m.G1
	if bG == 2 {
		goto ai
	}
	R = Q
aj:
	bN = m.G1
	if bN != 0 {
		goto ak
	}
	q = base.B2i32(d == 0)
al:
	bO = m.G1
	if bO == 0 {
		goto am
	}
	A = q
	B = z
	aI = Q
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
ap:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(R == aK) != 0 {
		goto aq
	}
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
at:
	bU = m.G1
	if bU == 0 {
		goto au
	}
	C = A
	D = B
c:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(R == 1) != 0 {
		goto av
	}
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	aO = d
	aP = C
	aQ = D
ay:
	b2 = m.G1
	if b2 == 0 {
		goto az
	}
	ae = aO
aA:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(R == 2) != 0 {
		goto aB
	}
aC:
	b6 = m.G1
	if b6 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cg = m.G1
	if cg == aS {
		i = c
		j = h
		k = y
		l = g
		n = e
		o = aS
		goto a
	}
	E = aR
	goto y
ag:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	bE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = bD
	aF = bE
	z = bF
	goto ah
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ai
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aR = 0
	goto f
ai:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = bM
	goto aj
ak:
	q = aF
	goto al
am:
	if q != 0 {
		C = q
		D = z
		goto c
	}
	if d&3 != 0 {
		C = q
		D = z
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP&31 != 12 {
		C = q
		D = z
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	A = aH
	B = aG
	aI = aH
	goto an
ao:
	ad = aI
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 19359240 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aJ != 0 {
		ad = aJ
		goto aE
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4999(m, A, 19359240)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		af = d
		ag = A
		ah = B
		ai = 0
		goto d
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aL = d + 20
	if B&1 == 0 {
		goto aF
	}
	S = aL
aG:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(S+144))))
	if bW == 0 {
		aO = S
		aP = A
		aQ = B
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S+28)))
	m.StepsLeft = b - 1
	bY = Fn12238(m)
	a = m.M
	b = m.StepsLeft
	if bY == bX {
		goto aH
	}
	aM = 0
aI:
	aR = aM
	goto f
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = bV
	goto aG
aH:
	aM = 6
	goto aI
av:
	m.StepsLeft = b - 1
	Fn5000(m, d, 16798746)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b0 = m.G1
	if b0 == aN {
		af = d
		ag = C
		ah = D
		ai = aN
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = b3
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		af = ae
		ag = aP
		ah = aQ
		ai = 2
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if E != 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if ci&31 != 12 {
		W = c
		au = h
		av = E
		aw = g
		ax = e
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = aT & -2
	ak = aU
	F = aU
	G = aT
	goto A
aJ:
	U = 64
	ao = E
	ap = e
	goto e
B:
	T = ak
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 19359240 {
		aV = T
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if al != 0 {
		T = al
		goto aK
	}
	am = al
	goto C
D:
	m.StepsLeft = b - 1
	Fn4999(m, F, 19359240)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = am
		j = h
		k = F
		l = g
		n = G
		o = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	an = 1
	if G&an != 0 {
		goto aL
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = co
aM:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aW+144))))
	if cp == 0 {
		a0 = an
		a1 = h
		a2 = F
		a3 = g
		a4 = G
		goto X
	}
	aX = an
	goto I
aL:
	aW = g
	goto aM
J:
	cr = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cr&U != 0 {
		goto aN
	}
	aY = 0
aO:
	m.StepsLeft = b
	return aY
aN:
	aY = 6
	goto aO
K:
	m.StepsLeft = b - 1
	Fn5000(m, r, 16798746)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = r
		j = H
		k = I
		l = J
		n = K
		o = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cw
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4959(m, V, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = V
		j = aq
		k = ar
		l = as
		n = at
		o = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn5000(m, W, 16798746)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		i = W
		j = au
		k = av
		l = aw
		n = ax
		o = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = cE
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4959(m, ay, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		i = ay
		j = a1
		k = a2
		l = a3
		n = a4
		o = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5458(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a5, a6, a7, a8, a9, t, ba, bb, bc, bd, be, c, az, u, v int32
	var w, bf, bg, bh, bi, bj, bk, bl, f, bm, p, bn, bo, aA, aB, X int32
	var N, e, bp, x, aC, Y, Z, aa, bq, aD, br, bs, aE, ab, bt, O int32
	var bu, P, bv, h, y, g, bw, bx, Q, by, bz, bA, bB, bC, ac, bD int32
	var bE, bF, d, aF, z, bG, bH, bI, bJ, bK, bL, bM, R, bN, q, bO int32
	var bP, aG, aH, A, B, aI, bQ, ad, aJ, bR, aK, bS, bT, bU, aL, bV int32
	var S, bW, bX, bY, aM, C, D, bZ, aN, b0, b1, aO, aP, aQ, b2, b3 int32
	var ae, b4, b5, b6, af, ag, ah, ai, b7, b8, b9, ca, cb, cc, aj, cd int32
	var ce, cf, aR, aS, cg, E, ch, ci, aT, aU, ak, F, G, cj, T, al int32
	var am, ck, cl, cm, aV, cn, an, co, aW, cp, aX, U, ao, ap, cq, cr int32
	var aY, r, H, I, J, K, cs, ct, cu, aZ, aq, ar, as, at, cv, cw int32
	var V, cx, cy, cz, W, au, av, aw, ax, cA, cB, cC, a0, a1, a2, a3 int32
	var a4, cD, cE, ay, cF, cG, cH, i, j, k, l, n, o, cI, cJ, cK int32
	var cL, cM, cN, L, cO, cP, cQ int32
	s = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	c = l0
	az = s
	u = s
	v = s
	w = s
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	f = s
j:
	bm = m.G1
	if bm != 0 {
		goto k
	}
	p = base.B2i32(c == 0)
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	X = p
	N = v
	e = w
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	Z = X
	aa = u
p:
	bq = m.G1
	aD = 0
	if base.B2i32(bq == aD)|base.B2i32(f == aD) != 0 {
		goto q
	}
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	aE = Z
	ab = aa
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	h = aE
	y = ab
	g = N
v:
	bw = m.G1
	if bw|y == 0 {
		goto w
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	E = y
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	ak = c
	F = E
	G = e
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	am = ak
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
	aV = am
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	aX = aV
I:
	U = aX
	ao = F
	ap = G
e:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	r = U
	H = h
	I = ao
	J = g
	K = ap
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	cu = m.G1
	if cu == 0 {
		goto M
	}
	aZ = r
	aq = H
	ar = I
	as = J
	at = K
N:
	cv = m.G1
	if cv == 0 {
		goto O
	}
	V = aZ
P:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	W = V
	au = aq
	av = ar
	aw = as
	ax = at
T:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	cC = m.G1
	if cC == 0 {
		goto W
	}
	a0 = W
	a1 = au
	a2 = av
	a3 = aw
	a4 = ax
X:
	cD = m.G1
	if cD == 0 {
		goto Y
	}
	ay = a0
Z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	cH = m.G1
	if cH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = ba
	az = be
	u = bd
	v = bb
	w = bc
	goto h
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = o
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = n
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	m.StepsLeft = b
	return 0
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto j
k:
	p = az
	goto l
m:
	if p != 0 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	if c&3 != 0 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&31 != 12 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	X = aB
	N = aB
	e = aA
	goto n
o:
	x = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(x == 19359240)
	if x == 19359240 {
		aE = x
		ab = aC
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto ad
	}
	Z = Y
	aa = aC
	goto p
q:
	m.StepsLeft = b - 1
	Fn4999(m, N, 19359240)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		i = c
		j = Z
		k = aa
		l = N
		n = e
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = c + 20
	if e&1 == 0 {
		goto ae
	}
	P = O
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bv == 0 {
		aZ = c
		aq = P
		ar = ab
		as = O
		at = e
		goto N
	}
	h = P
	y = 0
	g = O
	goto v
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bu
	goto af
w:
	U = 73
	ao = y
	ap = e
	goto e
x:
	Q = 0
	by = m.G1
	if by == 2 {
		goto ag
	}
	d = c
	aF = Q
	z = Q
ah:
	bG = m.G1
	if bG == 2 {
		goto ai
	}
	R = Q
aj:
	bN = m.G1
	if bN != 0 {
		goto ak
	}
	q = base.B2i32(d == 0)
al:
	bO = m.G1
	if bO == 0 {
		goto am
	}
	A = q
	B = z
	aI = Q
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
ap:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(R == aK) != 0 {
		goto aq
	}
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
at:
	bU = m.G1
	if bU == 0 {
		goto au
	}
	C = A
	D = B
c:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(R == 1) != 0 {
		goto av
	}
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	aO = d
	aP = C
	aQ = D
ay:
	b2 = m.G1
	if b2 == 0 {
		goto az
	}
	ae = aO
aA:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(R == 2) != 0 {
		goto aB
	}
aC:
	b6 = m.G1
	if b6 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cg = m.G1
	if cg == aS {
		i = c
		j = h
		k = y
		l = g
		n = e
		o = aS
		goto a
	}
	E = aR
	goto y
ag:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	bE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = bD
	aF = bE
	z = bF
	goto ah
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ai
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aR = 0
	goto f
ai:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = bM
	goto aj
ak:
	q = aF
	goto al
am:
	if q != 0 {
		C = q
		D = z
		goto c
	}
	if d&3 != 0 {
		C = q
		D = z
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP&31 != 12 {
		C = q
		D = z
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	A = aH
	B = aG
	aI = aH
	goto an
ao:
	ad = aI
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 19359240 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aJ != 0 {
		ad = aJ
		goto aE
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4999(m, A, 19359240)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		af = d
		ag = A
		ah = B
		ai = 0
		goto d
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aL = d + 20
	if B&1 == 0 {
		goto aF
	}
	S = aL
aG:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(S+144))))
	if bW == 0 {
		aO = S
		aP = A
		aQ = B
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S+28)))
	m.StepsLeft = b - 1
	bY = Fn12239(m)
	a = m.M
	b = m.StepsLeft
	if bY == bX {
		goto aH
	}
	aM = 0
aI:
	aR = aM
	goto f
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = bV
	goto aG
aH:
	aM = 6
	goto aI
av:
	m.StepsLeft = b - 1
	Fn5000(m, d, 16798746)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b0 = m.G1
	if b0 == aN {
		af = d
		ag = C
		ah = D
		ai = aN
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = b3
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		af = ae
		ag = aP
		ah = aQ
		ai = 2
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if E != 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if ci&31 != 12 {
		W = c
		au = h
		av = E
		aw = g
		ax = e
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = aT & -2
	ak = aU
	F = aU
	G = aT
	goto A
aJ:
	U = 64
	ao = E
	ap = e
	goto e
B:
	T = ak
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 19359240 {
		aV = T
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if al != 0 {
		T = al
		goto aK
	}
	am = al
	goto C
D:
	m.StepsLeft = b - 1
	Fn4999(m, F, 19359240)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = am
		j = h
		k = F
		l = g
		n = G
		o = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	an = 1
	if G&an != 0 {
		goto aL
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = co
aM:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aW+144))))
	if cp == 0 {
		a0 = an
		a1 = h
		a2 = F
		a3 = g
		a4 = G
		goto X
	}
	aX = an
	goto I
aL:
	aW = g
	goto aM
J:
	cr = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cr&U != 0 {
		goto aN
	}
	aY = 0
aO:
	m.StepsLeft = b
	return aY
aN:
	aY = 6
	goto aO
K:
	m.StepsLeft = b - 1
	Fn5000(m, r, 16798746)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = r
		j = H
		k = I
		l = J
		n = K
		o = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cw
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4959(m, V, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = V
		j = aq
		k = ar
		l = as
		n = at
		o = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn5000(m, W, 16798746)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		i = W
		j = au
		k = av
		l = aw
		n = ax
		o = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = cE
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4959(m, ay, 16798751, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		i = ay
		j = a1
		k = a2
		l = a3
		n = a4
		o = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5544(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a7, a8, a9, ba, bb, i, bc, bd, be, bf, bg, c, ak, w, al int32
	var j, bh, bi, bj, bk, bl, bm, bn, f, bo, bp, am, x, d, bq, an int32
	var y, ao, z, Q, br, ap, R, bs, aq, bt, bu, S, ar, A, bv, T int32
	var as, bw, B, U, at, bx, k, V, by, bz, au, bA, bB, bC, bD, av int32
	var bE, aw, l, n, bF, ax, bG, bH, ay, W, az, bI, aA, bJ, aB, aC int32
	var aD, X, g, bK, bL, bM, C, bN, aE, bO, Y, D, bP, E, bQ, o int32
	var bR, bS, bT, bU, bV, F, bW, bX, bY, bZ, G, aF, aG, aH, b0, b1 int32
	var b2, b3, b4, b5, b6, aI, b7, b8, Z, aJ, aK, aL, aM, aN, b9, H int32
	var ca, aO, I, aP, J, cb, aQ, cc, aR, aS, aT, aU, aV, cd, aa, ab int32
	var ce, aW, ac, cf, cg, ch, ci, cj, ck, cl, cm, K, cn, co, cp, cq int32
	var cr, cs, aX, L, ct, cu, N, O, cv, aY, cw, cx, cy, cz, cA, ad int32
	var cB, cC, cD, ae, af, ag, cE, cF, cG, cH, cI, cJ, cK, cL, aZ, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, ah, cV, cW, cX, cY, cZ, c0, e int32
	var c1, a0, c2, c3, ai, c4, a1, c5, c6, p, a2, P, a3, a4, a5, a6 int32
	var c7, c8, aj, c9, da, db, q, r, s, t, u, dc, dd, de, df, dg int32
	var dh, v, di, dj, dk int32
	_ = cM
	h = 0
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	c = l0
	ak = h
	w = h
	al = h
	j = h
k:
	bh = m.G1
	if bh == 2 {
		goto l
	}
	f = h
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	x = ak
	d = al
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	z = x
	Q = w
q:
	br = m.G1
	if z != 0 {
		goto r
	}
	ap = 1
s:
	R = 0
	bs = m.G1
	if base.B2i32(bs == R)|base.B2i32(f == R) != 0 {
		goto t
	}
	aq = R
u:
	if aq != 0 {
		goto v
	}
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	l = z
	n = Q
b:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	ay = l
	W = n
	az = j
B:
	bI = m.G1
	if bI != 0 {
		goto C
	}
	aA = W + 328
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = aA
	aC = bJ
D:
	aD = aB
	X = az
	g = aC
E:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	C = aD
G:
	bN = m.G1
	if bN == 0 {
		goto H
	}
	Y = C
	D = X
I:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	E = Y
K:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
M:
	cr = m.G1
	if cr == 0 {
		goto N
	}
	aX = E
O:
	L = aX
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	N = g
	O = D
R:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
T:
	cZ = m.G1
	if cZ == 0 {
		goto U
	}
	a4 = L
	a5 = N
	a6 = O
V:
	c7 = m.G1
	if c7 == 0 {
		goto W
	}
	aj = c
X:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	db = m.G1
	if db == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = bc
	ak = bf
	w = bg
	al = bd
	j = be
	goto k
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = u
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	m.StepsLeft = b
	return 0
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	f = bn
	goto m
n:
	bp = m.G0
	am = bp - 16
	m.G0 = am
	x = base.B2i32(c == 0)
	d = am
	goto o
p:
	if x != 0 {
		l = x
		n = w
		goto b
	}
	an = c & 3
	if an != 0 {
		l = an
		n = w
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = y & 2048
	if ao != 0 {
		l = ao
		n = y
		goto b
	}
	z = base.B2i32(y&16415 != 16389)
	Q = y
	goto q
r:
	ap = br
	goto s
t:
	aq = ap
	goto u
v:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		q = c
		r = z
		s = Q
		t = j
		u = 0
		goto a
	}
	goto w
x:
	S = 0
	ar = *(*int32)(unsafe.Add(a, _consts[62]))
	if ar == S {
		goto ab
	}
	B = ar
	U = j
ac:
	if B != 0 {
		goto ad
	}
ae:
	k = B
	V = U
c:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if by == 1 {
		goto af
	}
ag:
	if k == 0 {
		goto ah
	}
	av = k + 328
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bE
aj:
	aD = k
	X = V
	g = aw
	goto E
ab:
	A = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	bv = base.B2i32(A == 0)
	if A == 0 {
		k = S
		V = bv
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+28)))
	as = base.B2i32(T == 0)
	if T == 0 {
		k = S
		V = as
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T+12)))
	B = bw
	U = as
	goto ac
ad:
	at = *(*int32)(unsafe.Add(a, _consts[64]))
	bx = base.B2i32(at == 0)
	if at == 0 {
		ay = bx
		W = B
		az = U
		goto B
	}
	goto ae
af:
	bz = *(*int32)(unsafe.Add(a, _consts[65]))
	au = bz + 616
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	if bA != 0 {
		av = au
		goto ai
	}
	goto ag
ah:
	bB = *(*int32)(unsafe.Add(a, _consts[65]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+32)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+328)))
	aw = bD
	goto aj
y:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bG = m.G1
	if bG == ax {
		q = c
		r = l
		s = n
		t = j
		u = ax
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aB = ay
	aC = W
	goto D
F:
	bL = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+36)))
	C = base.B2i32(g != bM)
	goto G
H:
	if C != 0 {
		a4 = C
		a5 = g
		a6 = X
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE
	bO = *(*int32)(unsafe.Add(a, _consts[62]))
	Y = aE
	D = bO
	goto I
J:
	if D != 0 {
		L = Y
		goto P
	}
	E = d + 12
	goto K
L:
	o = 0
	bR = m.G1
	if bR == 2 {
		goto ak
	}
	G = E
	aF = o
	aG = o
	aH = o
al:
	b0 = m.G1
	if b0 == 2 {
		goto am
	}
	aI = o
an:
	b7 = m.G1
	if b7 == 0 {
		goto ao
	}
	aO = o
	I = aF
	aP = aG
	J = aH
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	ab = aP
ar:
	ce = m.G1
	aW = 0
	if base.B2i32(ce == aW)|base.B2i32(aI == aW) != 0 {
		goto as
	}
d:
	cg = m.G1
	if cg == 0 {
		goto at
	}
e:
	cq = m.G1
	if cq == 1 {
		q = c
		r = E
		s = g
		t = D
		u = 2
		goto a
	}
	goto M
ak:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	bX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bW
	aF = bZ
	aG = bX
	aH = bY
	goto al
au:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ac
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
	goto e
am:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aI = b6
	goto an
ao:
	b8 = m.G0
	Z = b8 - 16
	m.G0 = Z
	aJ = *(*int32)(unsafe.Add(a, _consts[65]))
	aK = *(*int32)(unsafe.Add(a, _consts[62]))
	if aK != 0 {
		H = aK
		goto f
	}
	m.StepsLeft = b - 1
	aL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if aN == aM {
		H = aM
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	H = b9
f:
	ca = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	aO = base.B2i32(H != ca)
	I = Z
	aP = H
	J = aJ
	goto ap
aq:
	if aO == 0 {
		goto av
	}
	aS = *(*int32)(unsafe.Add(a, _consts[62]))
	if aS != 0 {
		aa = aS
		goto g
	}
	m.StepsLeft = b - 1
	aT = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if aV == aU {
		aa = aU
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	aa = cd
g:
	ab = aa
	goto ar
av:
	aQ = J + 48
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cc + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
	goto d
as:
	ac = 0
	m.StepsLeft = b - 1
	Fn11339(m, ab, J, ac, ac, G)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto au
	}
	goto d
at:
	m.G0 = I + 16
	goto e
N:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = cs
	goto O
Q:
	cu = *(*int32)(unsafe.Add(a, uint32(g+556)))
	N = d + 8
	O = cu
	goto R
S:
	aY = 0
	cw = m.G1
	if cw == 2 {
		goto aw
	}
	ae = O
	af = N
	ag = aY
ax:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto ay
	}
	aZ = aY
az:
	if base.B2i32(cE == 0)|base.B2i32(aZ == 0) != 0 {
		goto aA
	}
aB:
	cO = m.G1
	if cO == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cY = m.G1
	if cY == 1 {
		q = c
		r = L
		s = N
		t = O
		u = 3
		goto a
	}
	goto T
aw:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = cB
	af = cC
	ag = cD
	goto ax
aC:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	goto h
ay:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aZ = cL
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn9312(m, ae, af, ag)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aC
	}
	goto aB
U:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	c0 = *(*int32)(unsafe.Add(a, _consts[62]))
	if c0 == 0 {
		goto aD
	}
aE:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	p = c6
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = p & -129
	if p != a2 {
		goto aG
	}
aH:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
aD:
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	c1 = *(*int32)(unsafe.Add(a, uint32(e+184)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if c1 != a0 {
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e+188)))
	c3 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if c2 != c3 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9966(m, e, a0)
	a = m.M
	b = m.StepsLeft
i:
	ai = e + 48
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a1 = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = a1
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if c5 == 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto aJ
aG:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == P {
		goto aK
	}
	a3 = P
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if P != p {
		p = P
		goto aF
	}
	goto aH
aK:
	a3 = a2
	goto aL
W:
	c8 = *(*int32)(unsafe.Add(a, _consts[66]))
	aj = c8
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4959(m, aj, 16821595, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		q = aj
		r = a4
		s = a5
		t = a6
		u = 4
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bb, bc, bd, be, bf, o, bg, bh, bi, bj, bk, bl, bm, c, j int32
	var e, an, ao, p, z, bn, bo, bp, bq, br, bs, bt, k, bu, bv, ap int32
	var q, d, bw, bx, by, bz, aq, bA, K, L, bB, N, bC, ar, I, bD int32
	var bE, bF, bG, bH, O, bI, bJ, bK, bL, P, as, at, au, bM, bN, bO int32
	var bP, bQ, bR, bS, av, bT, bU, aa, aw, ax, ay, az, aA, bV, Q, bW int32
	var aB, R, aC, S, bX, aD, bY, aE, aF, aG, aH, aI, bZ, ab, ac, b0 int32
	var aJ, ad, b1, b2, b3, b4, b5, b6, b7, b8, T, b9, ca, cb, cc, cd int32
	var ce, aK, aL, g, cf, cg, U, r, ch, ci, aM, cj, V, ck, aN, cl int32
	var W, X, cm, ae, cn, co, cp, cq, cr, af, cs, ct, cu, l, aO, aP int32
	var cv, cw, cx, cy, cz, cA, cB, ag, cC, aQ, cD, aR, cE, Y, A, cF int32
	var aS, cG, cH, h, cI, cJ, cK, aT, ah, cL, aU, cM, cN, aV, aW, aX int32
	var aY, cO, cP, cQ, cR, cS, cT, ai, cU, cV, cW, aj, cX, f, cY, cZ int32
	var c0, i, c1, c2, c3, aZ, B, c4, c5, c6, c7, c8, J, c9, da, db int32
	var dc, dd, de, n, df, a0, dg, dh, ak, di, a1, dj, C, D, E, F int32
	var G, dk, a2, al, a3, a4, a5, dl, dm, dn, do, dp, dq, dr, ds, a6 int32
	var dt, du, am, Z, dv, dw, dx, dy, dz, dA, dB, a7, dC, dD, a8, dE int32
	var a9, dF, dG, dH, dI, dJ, dK, dL, dM, ba, dN, dO, dP, dQ, dR, s int32
	var t, u, v, w, x, dS, dT, dU, dV, dW, dX, y, dY, dZ, d0 int32
	_ = da
	H = 0
	bb = m.G1
	if bb == 2 {
		goto l
	}
	c = l0
	j = l1
	e = l2
	an = H
	ao = H
	p = H
	z = H
m:
	bn = m.G1
	if bn == 2 {
		goto n
	}
	k = H
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	q = an
	d = ao
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	K = q
	L = z
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	N = K
u:
	bC = m.G1
	ar = 0
	if base.B2i32(bC == ar)|base.B2i32(k == ar) != 0 {
		goto v
	}
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	aK = L
y:
	aL = N
	g = aK
z:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	U = aL
	r = p
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	V = U
D:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	W = e
	X = V
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	f = W
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	i = X
J:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
	B = r
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
N:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
c:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	J = c
Q:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
S:
	dc = m.G1
	if dc == 0 {
		goto T
	}
U:
	C = J
	D = f
	E = i
	F = B
	G = g
b:
	dk = m.G1
	if dk == 0 {
		goto V
	}
	a2 = C
	al = D
	a3 = E
	a4 = F
	a5 = G
W:
	dl = m.G1
	if dl == 0 {
		goto X
	}
Y:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 6) != 0 {
		goto Z
	}
aa:
	dR = m.G1
	if dR == 0 {
		goto ab
	}
	m.StepsLeft = b
	return
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bg
	j = bm
	e = bh
	an = bi
	ao = bj
	p = bk
	z = bl
	goto m
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = x
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(y))) = s
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = w
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 28
	m.StepsLeft = b
	return
n:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	k = bt
	goto o
p:
	bv = m.G0
	ap = bv - 16
	m.G0 = ap
	q = base.B2i32(e == 0)
	d = ap
	goto q
r:
	if q != 0 {
		C = c
		D = e
		E = q
		F = p
		G = z
		goto b
	}
	if e&3 != 0 {
		C = c
		D = e
		E = q
		F = p
		G = z
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bx&128 == 0 {
		C = c
		D = e
		E = q
		F = p
		G = z
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+36)))
	if bz != c {
		C = c
		D = e
		E = q
		F = p
		G = z
		goto b
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	bA = *(*int32)(unsafe.Add(a, _consts[62]))
	K = bA
	L = aq
	goto s
t:
	if K != 0 {
		aL = K
		g = L
		goto z
	}
	N = d + 12
	goto u
v:
	I = 0
	bD = m.G1
	if bD == 2 {
		goto ac
	}
	P = N
	as = I
	at = I
	au = I
ad:
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	av = I
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	aB = I
	R = as
	aC = at
	S = au
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	ac = aC
aj:
	b0 = m.G1
	aJ = 0
	if base.B2i32(b0 == aJ)|base.B2i32(av == aJ) != 0 {
		goto ak
	}
e:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
f:
	cc = m.G1
	if cc == 1 {
		s = c
		t = e
		u = N
		v = p
		w = L
		x = 0
		goto a
	}
	goto w
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = bI
	as = bL
	at = bJ
	au = bK
	goto ad
am:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ad
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	goto f
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	av = bS
	goto af
ag:
	bU = m.G0
	aa = bU - 16
	m.G0 = aa
	aw = *(*int32)(unsafe.Add(a, _consts[65]))
	ax = *(*int32)(unsafe.Add(a, _consts[62]))
	if ax != 0 {
		Q = ax
		goto g
	}
	m.StepsLeft = b - 1
	ay = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		Q = az
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	Q = bV
g:
	bW = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	aB = base.B2i32(Q != bW)
	R = aa
	aC = Q
	S = aw
	goto ah
ai:
	if aB == 0 {
		goto an
	}
	aF = *(*int32)(unsafe.Add(a, _consts[62]))
	if aF != 0 {
		ab = aF
		goto h
	}
	m.StepsLeft = b - 1
	aG = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		ab = aH
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	ab = bZ
h:
	ac = ab
	goto aj
an:
	aD = S + 48
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bY + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	goto e
ak:
	ad = 0
	m.StepsLeft = b - 1
	Fn11339(m, ac, S, ad, ad, P)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto am
	}
	goto e
al:
	m.G0 = R + 16
	goto f
x:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = ce
	goto y
A:
	cg = *(*int32)(unsafe.Add(a, uint32(c+556)))
	U = cg
	r = d + 4
	goto B
C:
	m.StepsLeft = b - 1
	ci = Fn9298(m, U, e, r)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cj = m.G1
	if cj == aM {
		s = c
		t = e
		u = U
		v = r
		w = g
		x = aM
		goto a
	}
	V = ci
	goto D
E:
	aN = base.B2i32(V == 0)
	if V == 0 {
		a2 = c
		al = e
		a3 = aN
		a4 = r
		a5 = g
		goto W
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = cl
	X = aN
	goto F
G:
	ae = 0
	cn = m.G1
	if cn == 2 {
		goto ao
	}
	l = W
	aO = ae
	aP = ae
ap:
	cv = m.G1
	if cv == 2 {
		goto aq
	}
	ag = ae
ar:
	cC = m.G1
	if cC == 0 {
		goto as
	}
	Y = aO
	A = aP
at:
	cF = m.G1
	aS = 0
	if base.B2i32(cF == aS)|base.B2i32(ag == aS) != 0 {
		goto au
	}
	h = Y
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	ah = l
ax:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ag == 1) != 0 {
		goto ay
	}
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cX = m.G1
	if cX == 1 {
		s = c
		t = W
		u = X
		v = r
		w = g
		x = 2
		goto a
	}
	f = aj
	goto H
ao:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	ct = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	l = cs
	aO = cu
	aP = ct
	goto ap
i:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aY
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = A
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	aj = 0
	goto d
aq:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ag = cB
	goto ar
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ&8192 != 0 {
		goto aB
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aR = cD
aC:
	cE = *(*int32)(unsafe.Add(a, _consts[44]))
	Y = cE
	A = aR
	goto at
aB:
	aR = int32(uint32(aQ)>>15) & 127
	goto aC
au:
	m.StepsLeft = b - 1
	cG = Fn3887(m, Y, A)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aW = l
		aX = Y
		aY = 0
		goto i
	}
	h = cG
	goto av
aw:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cJ&32 != 0 {
		goto aD
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l+20)))
	aT = cK
aE:
	ah = aT
	goto ax
aD:
	aT = l + 12
	goto aE
ay:
	m.StepsLeft = b - 1
	Fn3891(m, h, 0, A, ah, h)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cM = m.G1
	if cM == aU {
		aW = ah
		aX = h
		aY = aU
		goto i
	}
	goto az
aA:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if aV&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h+12))) = A
		aj = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV&-4161537 | A<<15
	aj = h
	goto d
I:
	m.StepsLeft = b - 1
	cZ = Fn5546(m, j)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		s = c
		t = f
		u = X
		v = r
		w = g
		x = 3
		goto a
	}
	i = cZ
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if c2&32 != 0 {
		goto aF
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aZ = c3
aG:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i
	B = base.B2i32(i == 0)
	goto L
aF:
	aZ = f + 12
	goto aG
M:
	if B != 0 {
		goto c
	}
	if i&3 != 0 {
		goto c
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn5526(m, f, i)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		s = c
		t = f
		u = i
		v = B
		w = g
		x = 4
		goto a
	}
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	c8 = *(*int32)(unsafe.Add(a, uint32(c+556)))
	J = c8
	goto Q
R:
	m.StepsLeft = b - 1
	da = Fn9301(m, J, j, f)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		s = J
		t = f
		u = i
		v = B
		w = g
		x = 5
		goto a
	}
	goto S
T:
	if j == 0 {
		goto j
	}
	if j&3 != 0 {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dd | 128
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	de = *(*int32)(unsafe.Add(a, _consts[62]))
	if de != 0 {
		C = J
		D = f
		E = i
		F = B
		G = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	df = *(*int32)(unsafe.Add(a, uint32(n+184)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if df != a0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n+188)))
	dh = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if dg != dh {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9966(m, n, a0)
	a = m.M
	b = m.StepsLeft
k:
	ak = n + 48
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	a1 = di - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = a1
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if dj == 0 {
		goto aH
	}
aI:
	goto U
aH:
	*(*int32)(unsafe.Add(a, uint32(n+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, n+40)
	a = m.M
	b = m.StepsLeft
	goto aI
V:
	m.G0 = d + 16
	m.StepsLeft = b
	return
X:
	m.StepsLeft = b - 1
	dm = Fn5700(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	goto Y
Z:
	do = m.G1
	if do == 2 {
		goto aJ
	}
	am = 16817704
	Z = d
aK:
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	a7 = 0
aM:
	dC = m.G1
	if dC == 0 {
		goto aN
	}
aO:
	dE = m.G1
	a9 = 0
	if base.B2i32(dE == a9)|base.B2i32(a7 == a9) != 0 {
		goto aP
	}
aQ:
	dG = m.G1
	if dG == 0 {
		goto aR
	}
aS:
	dQ = m.G1
	if dQ == 1 {
		s = a2
		t = al
		u = a3
		v = a4
		w = a5
		x = 6
		goto a
	}
	goto aa
aJ:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(a6)))
	du = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	am = dt
	Z = du
	goto aK
aT:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = am
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = Z
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	goto aS
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	a7 = dB
	goto aM
aN:
	dD = m.G0
	a8 = dD - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = Z
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4987(m, am, Z)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5575(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cy, cz, cA, cB, cC, j, cD, cE, cF, cG, cH, c, a7, a8, a9 int32
	var I, cI, cJ, cK, cL, cM, cN, cO, g, cP, cQ, ba, at, d, cR, au int32
	var J, bb, av, cS, K, aw, ax, bc, ay, az, aA, aB, aC, L, aD, aE int32
	var cT, bd, z, cU, cV, cW, cX, cY, A, cZ, c0, c1, c2, c3, k, be int32
	var bf, bg, bh, c4, c5, c6, c7, c8, c9, da, bi, db, dc, bj, bk, bl int32
	var dd, bm, de, bn, B, aF, N, df, dg, aG, aH, dh, bo, bp, di, dj int32
	var O, dk, bq, br, dl, bs, dm, dn, do, bt, bu, dp, dq, dr, ds, dt int32
	var du, dv, C, dw, dx, dy, bv, dz, l, dA, bw, dB, P, Q, dC, R int32
	var dD, D, dE, dF, dG, dH, dI, S, dJ, dK, dL, dM, T, bx, by, bz int32
	var dN, dO, dP, dQ, dR, dS, dT, bA, dU, dV, aI, bB, bC, bD, bE, bF int32
	var dW, U, dX, bG, V, bH, W, dY, bI, dZ, bJ, bK, bL, bM, bN, d0 int32
	var aJ, aK, d1, bO, aL, d2, d3, d4, d5, d6, d7, d8, d9, X, ea, eb int32
	var ec, bP, ed, ee, ef, bQ, bR, Y, eg, eh, Z, bS, ei, ej, ek, el int32
	var bT, E, em, bU, bV, e, en, bW, eo, ep, aM, eq, bX, er, bY, aN int32
	var es, aO, et, eu, ev, ew, ex, aa, ey, ez, eA, eB, h, ab, ac, ad int32
	var eC, eD, eE, eF, eG, eH, eI, ae, eJ, eK, bZ, eL, eM, b0, eN, eO int32
	var aP, eP, aQ, eQ, b1, eR, eS, af, eT, eU, eV, b2, eW, aR, aS, eX int32
	var eY, eZ, e0, e1, e2, ag, e3, e4, e5, aT, e6, b3, e7, n, f, ah int32
	var ai, e8, aj, ak, e9, b4, fa, al, fb, fc, fd, fe, ff, b5, fg, fh int32
	var am, b6, fi, fj, fk, fl, fm, fn, fo, b7, fp, fq, b8, b9, fr, ca int32
	var cb, cc, fs, aU, ft, aV, fu, cd, ce, fv, fw, cf, fx, fy, fz, fA int32
	var fB, fC, fD, cg, fE, fF, fG, ch, fH, ci, aW, fI, aX, fJ, fK, fL int32
	var fM, fN, an, fO, fP, fQ, fR, ao, o, aY, cj, fS, fT, fU, fV, fW int32
	var fX, fY, ap, fZ, f0, ck, p, f1, cl, f2, f3, F, f4, aZ, f5, cm int32
	var f6, cn, G, aq, a0, f7, f8, co, f9, ar, ga, a1, gb, gc, gd, cp int32
	var ge, gf, cq, a2, gg, gh, gi, gj, cr, cs, gk, a3, a4, a5, a6, gl int32
	var gm, gn, gp, gq, gr, as, gs, gt, gu, ct, gv, cu, cv, gw, q, r int32
	var s, t, u, gx, gy, gz, gA, gB, gC, v, gD, gE, gF int32
	var gG, i, gH, cw, cx, w, H, x int64
	_ = eh
	y = 0
	cy = m.G1
	if cy == 2 {
		goto p
	}
	c = l0
	a7 = y
	a8 = y
	a9 = y
	I = y
	i = 0
q:
	cI = m.G1
	if cI == 2 {
		goto r
	}
	g = y
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	at = a7
	d = a9
u:
	cR = m.G1
	if cR == 0 {
		goto v
	}
	L = at
	aD = a8
	aE = I
w:
	cT = m.G1
	bd = 0
	if base.B2i32(cT == bd)|base.B2i32(g == bd) != 0 {
		goto x
	}
	l = aE
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	P = L
	Q = aD
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	R = P
C:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	ee = m.G1
	if ee == 0 {
		goto F
	}
	bQ = Q
G:
	bR = R
	Y = bQ
H:
	eg = m.G1
	if eg == 0 {
		goto I
	}
	Z = bR
	w = i
J:
	bS = 1
	ei = m.G1
	if ei|Z == 0 {
		E = base.I32_wrap_i64(w)<<(uint(bS)%32) | bS
		goto K
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	bT = Z
M:
	E = bT
K:
	em = m.G1
	if em == 0 {
		goto N
	}
	aN = Y
O:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
	b3 = c
Q:
	e7 = m.G1
	if e7 == 0 {
		cv = E
		goto R
	}
	n = b3
	f = E
	ah = aN
	ai = l
	H = w
b:
	e8 = m.G1
	if e8 == 0 {
		goto S
	}
	aj = ah
	ak = ai
T:
	e9 = m.G1
	if ak != 0 {
		goto U
	}
	b4 = 1
V:
	if b4 != 0 {
		goto W
	}
	aW = aj
X:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	cu = f
Z:
	cv = cu
R:
	gw = m.G1
	if gw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 28
	cC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gG = *(*int64)(unsafe.Add(a, uint32(j)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cD
	a7 = cH
	a8 = cE
	a9 = cF
	I = cG
	i = gG
	goto q
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = u
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = x
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 28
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
	cQ = m.G0
	ba = cQ - 16
	m.G0 = ba
	at = base.B2i32(c == 0)
	d = ba
	goto u
v:
	if at != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(au&31 == 26)&base.B2i32(au&127002 != 53274) == 0 {
		goto ab
	}
	K = au & 131072
	if K != 0 {
		goto ac
	}
	aw = 1610612736
ad:
	ax = aw & 268435456
	if ax != 0 {
		n = c
		f = aw
		ah = K
		ai = ax
		H = i
		goto b
	}
	if K != 0 {
		goto ae
	}
	bc = 1610612736
af:
	aA = bc
	aB = K
	aC = ax
g:
	L = aA
	aD = aB
	aE = aC
	goto w
f:
	ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = ay & 268435456
	if az != 0 {
		n = c
		f = ay
		ah = az
		ai = I
		H = i
		goto b
	}
	aA = ay
	aB = az
	aC = I
	goto g
ab:
	J = c + 8
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	av = bb & 268435456
	if av != 0 {
		n = c
		f = bb
		ah = J
		ai = av
		H = i
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = cS
	aB = J
	aC = av
	goto g
ac:
	aw = 1879048193
	goto ad
ae:
	bc = 1879048193
	goto af
x:
	z = 0
	cU = m.G1
	if cU == 2 {
		goto ag
	}
	k = L
	be = z
	bf = z
	bg = z
	bh = z
ah:
	c4 = m.G1
	if c4 == 2 {
		goto ai
	}
	bi = z
aj:
	db = m.G1
	if db == 0 {
		goto ak
	}
	bn = be
	B = bf
	aF = bg
	N = bh
al:
	df = m.G1
	if df == 0 {
		goto am
	}
	aG = bn
	aH = aF
an:
	dh = m.G1
	bo = 0
	if base.B2i32(dh == bo)|base.B2i32(bi == bo) != 0 {
		goto ao
	}
	O = B
ap:
	dk = m.G1
	if O != 0 {
		goto aq
	}
	bq = 1
ar:
	if bq == 0 {
		bs = O
		goto as
	}
	br = O
at:
	dl = m.G1
	if dl == 0 {
		bu = k&1811415040 | 335544321
		goto au
	}
	bs = br
as:
	dm = m.G1
	if dm != 0 {
		goto av
	}
	dn = *(*int32)(unsafe.Add(a, _consts[67]))
	do = base.I32_div_s(bs-dn, int32(20))
	bt = do | k&1878523904 | 268435456
aw:
	bu = bt
au:
	dp = m.G1
	if dp == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dz = m.G1
	if dz == 1 {
		q = c
		r = L
		s = aD
		t = aE
		x = i
		u = 0
		goto a
	}
	l = bv
	goto y
ag:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	k = cZ
	be = c3
	bf = c1
	bg = c0
	bh = c2
	goto ah
ay:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aG
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	bv = 0
	goto h
ai:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bi = da
	goto aj
ak:
	dc = m.G0
	bj = 16
	bk = dc - bj
	m.G0 = bk
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	dd = *(*int32)(unsafe.Add(a, _consts[67]))
	bm = dd + k&524287*20
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bm+bj))))
	bn = bl
	B = bm
	aF = base.B2i32(uint32(bl) <= uint32(de))
	N = bk
	goto al
am:
	if aF != 0 {
		br = B
		goto at
	}
	dg = *(*int32)(unsafe.Add(a, _consts[69]))
	aG = N + 15
	aH = dg
	goto an
ao:
	bp = 1
	m.StepsLeft = b - 1
	di = Fn9213(m, B, aH, 2, aG, bp)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == bp {
		goto ay
	}
	O = di
	goto ap
aq:
	bq = dk
	goto ar
av:
	bt = k
	goto aw
ax:
	m.G0 = N + 16
	bv = bu
	goto h
z:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	dB = *(*int32)(unsafe.Add(a, _consts[62]))
	P = dB
	Q = bw
	goto A
B:
	if P != 0 {
		bR = P
		Y = Q
		goto H
	}
	R = d + 8
	goto C
D:
	D = 0
	dE = m.G1
	if dE == 2 {
		goto az
	}
	T = R
	bx = D
	by = D
	bz = D
aA:
	dN = m.G1
	if dN == 2 {
		goto aB
	}
	bA = D
aC:
	dU = m.G1
	if dU == 0 {
		goto aD
	}
	bG = D
	V = bx
	bH = by
	W = bz
aE:
	dY = m.G1
	if dY == 0 {
		goto aF
	}
	aK = bH
aG:
	d1 = m.G1
	bO = 0
	if base.B2i32(d1 == bO)|base.B2i32(bA == bO) != 0 {
		goto aH
	}
i:
	d3 = m.G1
	if d3 == 0 {
		goto aI
	}
j:
	bP = 1
	ed = m.G1
	if ed == bP {
		q = c
		r = R
		s = Q
		t = l
		x = i
		u = bP
		goto a
	}
	goto E
az:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	dK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = dJ
	bx = dM
	by = dK
	bz = dL
	goto aA
aJ:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aL
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	goto j
aB:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bA = dT
	goto aC
aD:
	dV = m.G0
	aI = dV - 16
	m.G0 = aI
	bB = *(*int32)(unsafe.Add(a, _consts[65]))
	bC = *(*int32)(unsafe.Add(a, _consts[62]))
	if bC != 0 {
		U = bC
		goto k
	}
	m.StepsLeft = b - 1
	bD = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bD
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if bF == bE {
		U = bE
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	U = dW
k:
	dX = *(*int32)(unsafe.Add(a, uint32(bB+44)))
	bG = base.B2i32(U != dX)
	V = aI
	bH = U
	W = bB
	goto aE
aF:
	if bG == 0 {
		goto aK
	}
	bK = *(*int32)(unsafe.Add(a, _consts[62]))
	if bK != 0 {
		aJ = bK
		goto l
	}
	m.StepsLeft = b - 1
	bL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bL
	bM = 0
	bN = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	if bN == bM {
		aJ = bM
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	aJ = d0
l:
	aK = aJ
	goto aG
aK:
	bI = W + 48
	dZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	goto i
aH:
	aL = 0
	m.StepsLeft = b - 1
	Fn11339(m, aK, W, aL, aL, T)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto aJ
	}
	goto i
aI:
	m.G0 = V + 16
	goto j
F:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = ef
	goto G
I:
	eh = 20082576
	gH = *(*int64)(unsafe.Add(a, _consts[70]))
	cw = gH + 1
	*(*int64)(unsafe.Add(a, _consts[70])) = cw
	cx = cw << 2
	Z = base.B2i32(1073741823 < uint64(cx))
	w = cx
	goto J
L:
	m.StepsLeft = b - 1
	ek = Fn4140(m, w)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		q = c
		r = Z
		s = Y
		t = l
		x = w
		u = 2
		goto a
	}
	bT = ek
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	bU = *(*int32)(unsafe.Add(a, _consts[62]))
	if bU == 0 {
		goto aL
	}
	bY = bU
aM:
	aN = bY
	goto O
aL:
	bV = d + 12
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	en = *(*int32)(unsafe.Add(a, uint32(e+184)))
	bW = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if en != bW {
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(e+188)))
	ep = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if eo != ep {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9966(m, e, bW)
	a = m.M
	b = m.StepsLeft
m:
	aM = e + 48
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	bX = eq - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bX
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX
	er = *(*int32)(unsafe.Add(a, uint32(aM)))
	if er == 0 {
		goto aN
	}
aO:
	bY = bV
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto aO
P:
	aO = 0
	et = m.G1
	if et == 2 {
		goto aP
	}
	h = c
	ab = l
	ac = aO
	ad = E
aQ:
	eC = m.G1
	if eC == 2 {
		goto aR
	}
	ae = aO
aS:
	eJ = m.G1
	if eJ == 0 {
		goto aT
	}
	bZ = aO
aU:
	eL = m.G1
	if eL == 0 {
		goto aV
	}
aW:
	eM = m.G1
	b0 = 0
	if base.B2i32(eM == b0)|base.B2i32(ae == b0) != 0 {
		goto aX
	}
	aP = h
aY:
	eP = m.G1
	if eP == 0 {
		goto aZ
	}
	aQ = aP
a0:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ae == 1) != 0 {
		goto a1
	}
a2:
	eS = m.G1
	if eS == 0 {
		goto a3
	}
	af = aQ
a4:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(ae == 2) != 0 {
		goto a5
	}
	b2 = af
a6:
	eW = m.G1
	if eW == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e6 = m.G1
	if e6 == 1 {
		q = c
		r = E
		s = aN
		t = l
		x = w
		u = 3
		goto a
	}
	b3 = aT
	goto Q
aP:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aa)))
	ez = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	h = ey
	ab = ez
	ac = eA
	ad = eB
	goto aQ
d:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = aS
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aR
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ad
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	aT = 0
	goto c
aR:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	ae = eI
	goto aS
aT:
	eK = *(*int32)(unsafe.Add(a, uint32(h)))
	bZ = eK&31 - 1
	goto aU
aV:
	switch bZ {
	case 0:
	case 1, 2:
		aQ = h
		goto a0
	default:
		af = h
		goto a4
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	eN = Fn10563(m, h, ab, ac, ad)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		aR = h
		aS = 0
		goto d
	}
	aP = eN
	goto aY
aZ:
	aT = aP
	goto c
a1:
	m.StepsLeft = b - 1
	Fn4989(m, 16883401, 0)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eR = m.G1
	if eR == b1 {
		aR = aQ
		aS = b1
		goto d
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	eU = Fn10567(m, af, ab, ac, ad)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		aR = af
		aS = 2
		goto d
	}
	b2 = eU
	goto a6
a7:
	aT = b2
	goto c
S:
	aj = 335544321
	ak = f & 67108864
	goto T
U:
	b4 = e9
	goto V
W:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(g == 4) != 0 {
		goto a8
	}
	ci = aj
a9:
	aW = ci
	goto X
a8:
	al = 0
	fb = m.G1
	if fb == 2 {
		goto ba
	}
	am = f
	b6 = al
bb:
	fi = m.G1
	if fi == 2 {
		goto bc
	}
	b7 = al
bd:
	fp = m.G1
	if fp == 0 {
		goto be
	}
	b8 = al
	b9 = al
bf:
	fr = m.G1
	if fr == 0 {
		goto bg
	}
	aV = b6
bh:
	fu = m.G1
	cd = 0
	if base.B2i32(fu == cd)|base.B2i32(b7 == cd) != 0 {
		goto bi
	}
bj:
	fw = m.G1
	if fw == 0 {
		goto bk
	}
	cf = aV
bl:
	fx = m.G1
	if fx == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fH = m.G1
	if fH == 1 {
		q = n
		r = f
		s = aj
		t = ak
		x = H
		u = 4
		goto a
	}
	ci = ch
	goto a9
ba:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 8
	ff = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(b5)))
	fh = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	am = fg
	b6 = fh
	goto bb
bn:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = ce
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = am
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = aV
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 8
	ch = 0
	goto n
bc:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	b7 = fo
	goto bd
be:
	fq = *(*int32)(unsafe.Add(a, _consts[67]))
	b8 = am
	b9 = fq
	goto bf
bg:
	ca = b8
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = ca & 524287
	cc = b9 + cb*20
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cc+18))))
	if fs == 2 {
		cf = cb
		goto bl
	}
	aU = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	ft = base.B2i32(aU != 524287)
	if aU != 524287 {
		ca = aU
		goto bo
	}
	aV = ft
	goto bh
bi:
	ce = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16885754, ce)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bn
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	ch = cf | am&1878523904 | 268435456
	goto n
Y:
	aX = 0
	fJ = m.G1
	if fJ == 2 {
		goto bp
	}
	ao = n
	o = aW
	aY = aX
	cj = aX
bq:
	fS = m.G1
	if fS == 2 {
		goto br
	}
	ap = aX
bs:
	fZ = m.G1
	if fZ == 0 {
		goto bt
	}
	p = cj
bu:
	f1 = m.G1
	cl = 0
	if base.B2i32(f1 == cl)|base.B2i32(ap == cl) != 0 {
		goto bv
	}
	F = ao
bw:
	f4 = m.G1
	if f4 != 0 {
		goto bx
	}
	aZ = base.B2i32(o&67108864 == 0)
by:
	f5 = m.G1
	if f5 == 0 {
		goto bz
	}
	G = F
	aq = o
	a0 = aZ
bA:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(ap == 1) != 0 {
		goto bB
	}
	ar = aq
bC:
	ga = m.G1
	if ga != 0 {
		goto bD
	}
	a1 = p + 12
bE:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(ap == 2) != 0 {
		goto bF
	}
	cp = G
bG:
	ge = m.G1
	if ge == 0 {
		goto bH
	}
	cq = cp
	a2 = ar
bI:
	gg = m.G1
	if gg != 0 {
		goto bJ
	}
	gh = *(*int32)(unsafe.Add(a, _consts[67]))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh+a2&524287*20+16))))
	gj = *(*int32)(unsafe.Add(a, uint32((gi-1)&255<<2+cq+12)))
	cr = gj
bK:
	cs = cr
bL:
	gk = m.G1
	if gk == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gv = m.G1
	if gv == 1 {
		q = n
		r = f
		s = aW
		t = ak
		x = H
		u = 5
		goto a
	}
	cu = ct
	goto Z
bp:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(an)))
	fP = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = fO
	o = fR
	aY = fP
	cj = fQ
	goto bq
e:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = a6
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a3
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = p
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	ct = 0
	goto o
br:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	ap = fY
	goto bs
bt:
	f0 = m.G0
	ck = f0 - 16
	m.G0 = ck
	p = ck
	goto bu
bv:
	m.StepsLeft = b - 1
	f2 = Fn10532(m, ao)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		a3 = ao
		a4 = o
		a5 = aY
		a6 = 0
		goto e
	}
	F = f2
	goto bw
bx:
	aZ = aY
	goto by
bz:
	if aZ != 0 {
		cq = F
		a2 = o
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 10
	cm = *(*int32)(unsafe.Add(a, _consts[67]))
	f6 = *(*int32)(unsafe.Add(a, uint32(cm+o&524287*20+4)))
	if F != 0 {
		goto bN
	}
	cn = 0
bO:
	G = cn
	aq = f6
	a0 = cm
	goto bA
bN:
	cn = F + 12
	goto bO
bB:
	m.StepsLeft = b - 1
	f8 = Fn9857(m, aq)
	a = m.M
	b = m.StepsLeft
	co = 1
	f9 = m.G1
	if f9 == co {
		a3 = G
		a4 = aq
		a5 = a0
		a6 = co
		goto e
	}
	ar = f8
	goto bC
bD:
	a1 = a0
	goto bE
bF:
	m.StepsLeft = b - 1
	gc = Fn9298(m, G, ar, a1)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		a3 = G
		a4 = ar
		a5 = a1
		a6 = 2
		goto e
	}
	cp = gc
	goto bG
bH:
	gf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cs = gf
	goto bL
bJ:
	cr = a2
	goto bK
bM:
	m.G0 = p + 16
	ct = cs
	goto o
aa:
	m.G0 = d + 16
	m.StepsLeft = b
	return cv
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, D int32
	var E, c, j, aa, ab, ac, ad, aV, aW, aX, aY, aZ, a0, a1, k, a2 int32
	var a3, ae, af, ag, a4, o, p, h, F, a5, e, a6, L, q, ah, ai int32
	var a7, N, aj, O, P, Q, a8, ak, al, a9, ba, bb, bc, bd, am, be int32
	var bf, R, G, bg, bh, bi, bj, bk, bl, bm, an, bn, bo, ao, bp, ap int32
	var bq, br, bs, bt, bu, bv, bw, bx, aq, by, bz, bA, bB, bC, r, s int32
	var H, bD, ar, I, bE, as, bF, bG, bH, t, l, S, T, bI, U, at int32
	var bJ, V, i, u, bK, au, J, v, K, bL, bM, W, X, Y, Z, bN int32
	var bO, bP, av, f, aw, bQ, w, ax, bR, bS, bT, ay, az, bU, aA, bV int32
	var aB, bW, bX, aC, bY, aD, aE, aF, aG, aH, bZ, b0, b1, x, y, z int32
	var A, B, C, b2, b3, b4, b5, b6, b7, g, b8, b9, ca int32
	var cb, cc int64
	n = 0
	aI = m.G1
	if aI == 2 {
		goto d
	}
	D = l0
	E = l1
	c = l2
	j = l3
	aa = n
	ab = n
	ac = n
	ad = n
e:
	aV = m.G1
	if aV == 2 {
		goto f
	}
	k = n
g:
	a2 = m.G1
	if a2 == 0 {
		goto h
	}
	o = aa
	p = ab
	h = ac
	F = ad
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	e = p
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	O = D
	P = E
	Q = o
m:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(k == ak) != 0 {
		goto n
	}
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	r = O
	s = P
	H = Q
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	I = H
s:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	t = r
	l = s
	S = I
	T = e
b:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	V = S
	i = T
	u = h
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	Y = V
	Z = u
A:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	av = Y
C:
	f = av
	aw = Z
D:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	aD = t
	aE = l
	aF = f
	aG = i
	aH = aw
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = aN
	E = aU
	c = aO
	j = aP
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	goto e
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = C
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 32
	m.StepsLeft = b
	return 0
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = a1
	goto g
h:
	a3 = m.G0
	ae = 16
	af = a3 - ae
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae))))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	o = a4
	p = ag & 64
	h = ag
	F = af
	goto i
j:
	if p|o&1 == 0 {
		t = D
		l = E
		S = o
		T = p
		goto b
	}
	e = base.B2i32(p == 0)
	goto k
l:
	if e != 0 {
		r = D
		s = E
		H = o
		goto q
	}
	L = h&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(c+16))) = uint16(L)
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	ah = 0
	ai = base.B2i32(q == ah)
	if ai == ah {
		goto J
	}
	aj = ai
K:
	O = aj
	P = L
	Q = q
	goto m
J:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q+84))))
	N = a7 & 4
	if N != 0 {
		aD = N
		aE = L
		aF = q
		aG = e
		aH = h
		goto F
	}
	aj = N
	goto K
n:
	al = 0
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	R = 16873604
	G = al
M:
	bg = m.G1
	if bg == 2 {
		goto N
	}
	an = al
O:
	bn = m.G1
	if bn == 0 {
		goto P
	}
Q:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(an == ap) != 0 {
		goto R
	}
S:
	br = m.G1
	if br == 0 {
		goto T
	}
U:
	bB = m.G1
	if bB == 1 {
		x = O
		y = P
		z = Q
		A = e
		B = h
		C = 0
		goto a
	}
	goto o
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	bf = *(*int32)(unsafe.Add(a, uint32(am)+4))
	R = be
	G = bf
	goto M
V:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = R
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = G
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	goto U
N:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	an = bm
	goto O
P:
	bo = m.G0
	ao = bo - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = G
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4987(m, R, G)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto V
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		t = r
		l = s
		S = ar
		T = e
		goto b
	}
	I = ar
	goto s
t:
	m.StepsLeft = b - 1
	Fn5568(m, c)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		x = r
		y = s
		z = I
		A = e
		B = h
		C = as
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5647(m, c, 256)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		x = r
		y = s
		z = I
		A = e
		B = h
		C = 2
		goto a
	}
	goto w
x:
	U = j*88 + c
	at = *(*int32)(unsafe.Add(a, uint32(U+60)))
	bJ = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	V = at
	i = U + 24
	u = base.B2i32(uint32(at) < uint32(bJ))
	goto y
z:
	if u == 0 {
		goto W
	}
	v = V
X:
	K = i + 16
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
	bM = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(i+36))) = bM + v
	if v != 0 {
		f = v
		aw = K
		goto D
	}
	W = v
	X = K
c:
	Y = W
	Z = X
	goto A
W:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	if au != 0 {
		W = au
		X = u
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if J == 0 {
		W = J
		X = u
		goto c
	}
	cb = *(*int64)(unsafe.Add(a, uint32(J+4)))
	*(*int64)(unsafe.Add(a, uint32(i+40))) = cb
	v = J
	goto X
B:
	m.StepsLeft = b - 1
	bO = Fn5777(m, c, j)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		x = t
		y = l
		z = Y
		A = i
		B = Z
		C = 3
		goto a
	}
	av = bO
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = t
	if l&256 != 0 {
		goto Y
	}
Z:
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bX == 1 {
		goto aa
	}
ab:
	m.G0 = F + 16
	m.StepsLeft = b
	return f
Y:
	w = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ax = w + 28
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bS = bR | 16
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bS)
	cc = *(*int64)(unsafe.Add(a, uint32(w+8)))
	bT = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ay = base.I32_wrap_i64(int64(uint64(cc*base.I64_extend_i32_u(f-bT)) >> 48))
	az = w + int32(uint32(ay)>>3)&8188 + 1340
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = int32(int64(bU) | int64(aA<<(uint(ay)%32)))
	bV = *(*int32)(unsafe.Add(a, uint32(w+36)))
	aB = bV + 512
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bW + aA
	goto Z
aa:
	aC = c + j*88
	bY = *(*int32)(unsafe.Add(a, uint32(aC+60)))
	*(*int32)(unsafe.Add(a, uint32(aC - -64))) = bY
	goto ab
G:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		x = aD
		y = aE
		z = aF
		A = aG
		B = aH
		C = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bt, bu, bv, bw, bx, u, by, bz, bA, bB, bC, bD, c, e, ay int32
	var az, aA, f, bE, bF, bG, bH, bI, bJ, bK, h, bL, bM, Y, aB, Z int32
	var aa, r, bN, bO, aC, ab, aD, aE, bP, bQ, ac, ad, v, d, bR, bS int32
	var aF, bT, bU, K, bV, aG, aH, aI, bW, ae, bX, aJ, L, bY, bZ, b0 int32
	var b1, b2, b3, aK, b4, b5, D, E, b6, b7, b8, b9, ca, cb, cc, af int32
	var cd, aL, ce, aM, aN, cf, cg, ag, ch, N, ci, cj, ah, ck, cl, aO int32
	var cm, aP, cn, aQ, aR, aS, co, cp, cq, cr, cs, ct, aT, cu, cv, cw int32
	var ai, aU, cx, aj, cy, i, aV, cz, cA, O, cB, cC, ak, al, cD, cE int32
	var cF, P, cG, aW, Q, cH, cI, cJ, cK, cL, cM, aX, cN, cO, F, G int32
	var cP, cQ, cR, cS, cT, cU, cV, am, cW, aY, cX, aZ, a0, cY, cZ, an int32
	var c0, R, c1, c2, ao, c3, c4, a1, c5, a2, c6, a3, a4, a5, c7, c8 int32
	var c9, da, db, dc, a6, dd, de, df, ap, dg, aq, dh, g, S, di, H int32
	var dj, T, dk, dl, dm, dn, do, U, dp, dq, dr, ds, V, ar, as, a7 int32
	var dt, du, dv, dw, dx, dy, dz, a8, dA, dB, dC, at, au, dD, a9, dE int32
	var dF, ba, dG, dH, dI, dJ, dK, dL, dM, W, dN, dO, dP, bb, dQ, j int32
	var dR, dS, dT, dU, bc, X, w, dV, bd, dW, dX, x, dY, dZ, be, bf int32
	var d0, d1, d2, d3, d4, d5, bg, d6, d7, I, J, d8, d9, ea, eb, ec int32
	var ed, ee, av, ef, bh, eg, bi, bj, eh, ei, bk, ej, aw, ek, el, ax int32
	var em, en, bl, eo, ep, bm, bn, bo, eq, er, es, et, eu, ev, bp, ew int32
	var ex, ey, ez, eA, eB, bq, s, y, z, t, A, eC, eD, eE, eF, eG int32
	var br, bs, eH, k, l, n, o, p, q, eI, eJ, eK, eL, eM, eN, B int32
	var eO, eP, eQ int32
	_, _ = en, eD
	C = 0
	bt = m.G1
	if bt == 2 {
		goto l
	}
	c = l0
	e = l1
	ay = C
	az = C
	aA = C
	f = C
m:
	bE = m.G1
	if bE == 2 {
		goto n
	}
	h = C
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	Z = ay
	aa = az
	r = aA
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	v = Z
	d = aa
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
u:
	bS = m.G1
	aF = 0
	if base.B2i32(bS == aF)|base.B2i32(h == aF) != 0 {
		goto v
	}
	K = v
w:
	bV = m.G1
	if bV == 0 {
		goto x
	}
	aH = K
y:
	aI = aH
z:
	bW = m.G1
	if bW != 0 {
		goto A
	}
	ae = base.B2i32(d == 0)
B:
	bX = m.G1
	if ae|bX == 0 {
		goto C
	}
	L = ae
D:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aj = e
F:
	cy = m.G1
	if cy == 0 {
		s = c
		y = aj
		z = L
		t = d
		A = f
		goto b
	}
	i = aj
	aV = L
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	O = aV
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
	al = O
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	P = al
M:
	cG = m.G1
	if cG == 0 {
		goto N
	}
	Q = P
O:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	aq = i
Q:
	dh = m.G1
	if dh == 0 {
		s = c
		y = aq
		z = Q
		t = d
		A = f
		goto b
	}
	g = aq
	S = Q
c:
	di = m.G1
	if di != 0 {
		goto R
	}
	H = c + 16
S:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	j = d
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	X = H
	w = f
W:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	x = X
Y:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto Z
	}
	be = base.B2i32(x != 2)
aa:
	if be != 0 {
		goto ab
	}
	bf = 1
ac:
	if bf != 0 {
		goto ad
	}
ae:
	eB = m.G1
	if eB == 0 {
		goto af
	}
	bq = c
ag:
	s = bq
	y = g
	z = x
	t = j
	A = w
b:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	eF = m.G1
	if eF == 0 {
		goto aj
	}
	br = t
ak:
	bs = br
al:
	eH = m.G1
	if eH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = by
	e = bD
	ay = bz
	az = bA
	aA = bB
	f = bC
	goto m
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = q
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	m.StepsLeft = b
	return 0
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h = bK
	goto o
p:
	bM = m.G0
	Y = bM - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c
	aB = 2
	Z = base.B2i32(c == aB)
	aa = aB
	r = Y
	goto q
r:
	if Z != 0 {
		bs = aa
		goto al
	}
	if e == 0 {
		goto an
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e+68)))
	aC = bO & 16777215
ao:
	ab = *(*int32)(unsafe.Add(a, _consts[73]))
	if ab != 0 {
		ad = ab
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[74]))
	if aD < 0 {
		ad = ab
		goto g
	}
	aE = aD & 16777215
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	if aE < bP {
		goto ap
	}
	ac = 0
aq:
	*(*int32)(unsafe.Add(a, _consts[73])) = ac
	ad = ac
g:
	v = aC
	d = ad
	goto s
an:
	aC = 0
	goto ao
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[24])))
	ac = bQ
	goto aq
t:
	switch v {
	case 0:
		s = c
		y = e
		z = v
		t = d
		A = f
		goto b
	default:
		aI = v
		goto z
	case 2:
	}
	goto u
v:
	m.StepsLeft = b - 1
	bT = Fn9409(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		k = c
		l = e
		n = v
		o = d
		p = f
		q = 0
		goto a
	}
	K = bT
	goto w
x:
	aG = base.B2i32(K == 0)
	if K == 0 {
		s = c
		y = e
		z = aG
		t = d
		A = f
		goto b
	}
	aH = aG
	goto y
A:
	ae = aI
	goto B
C:
	aJ = base.B2i32(e != d)
	if e != d {
		i = e
		aV = aJ
		goto G
	}
	L = aJ
	goto D
E:
	bZ = m.G1
	if bZ == 2 {
		goto ar
	}
	D = c
	E = e
as:
	b6 = m.G1
	if b6 == 2 {
		goto at
	}
	af = 0
au:
	cd = m.G1
	if E != 0 {
		goto av
	}
	aL = 1
aw:
	if aL != 0 {
		goto ax
	}
	N = D
ay:
	ci = m.G1
	if ci == 0 {
		goto az
	}
	ah = E
aA:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(af == 1) != 0 {
		goto aB
	}
	aP = N
aC:
	cn = m.G1
	if cn == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cx = m.G1
	if cx == aU {
		k = c
		l = e
		n = L
		o = d
		p = f
		q = aU
		goto a
	}
	aj = ai
	goto F
ar:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	D = b4
	E = b5
	goto as
h:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aS
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	ai = 0
	goto d
at:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	af = cc
	goto au
av:
	aL = cd
	goto aw
ax:
	ce = m.G1
	aM = 0
	if base.B2i32(ce == aM)|base.B2i32(af == aM) != 0 {
		goto aE
	}
	ag = D
aF:
	ch = m.G1
	if ch == 0 {
		goto aG
	}
	N = ag
	goto ay
aE:
	aN = 0
	m.StepsLeft = b - 1
	cf = Fn4516(m, D, aN)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aQ = D
		aR = E
		aS = aN
		goto h
	}
	ag = cf
	goto aF
aG:
	ai = ag
	goto d
az:
	cj = *(*int32)(unsafe.Add(a, uint32(E+68)))
	ah = cj & 16777215
	goto aA
aB:
	m.StepsLeft = b - 1
	cl = Fn4516(m, N, ah)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cm = m.G1
	if cm == aO {
		aQ = N
		aR = ah
		aS = aO
		goto h
	}
	aP = cl
	goto aC
aD:
	ai = aP
	goto d
H:
	cA = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = base.B2i32(cA != 1)
	goto I
J:
	if O != 0 {
		g = i
		S = O
		goto c
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	ak = cC & 1
	if ak != 0 {
		g = i
		S = ak
		goto c
	}
	al = ak
	goto K
L:
	m.StepsLeft = b - 1
	cE = Fn9409(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		k = c
		l = i
		n = al
		o = d
		p = f
		q = 2
		goto a
	}
	P = cE
	goto M
N:
	aW = base.B2i32(P == 0)
	if P == 0 {
		g = i
		S = aW
		goto c
	}
	Q = aW
	goto O
P:
	cI = m.G1
	if cI == 2 {
		goto aH
	}
	F = c
	G = d
aI:
	cP = m.G1
	if cP == 2 {
		goto aJ
	}
	am = 0
aK:
	cW = m.G1
	if G != 0 {
		goto aL
	}
	aY = 1
aM:
	if aY != 0 {
		goto aN
	}
	R = F
aO:
	c1 = m.G1
	if c1 == 0 {
		goto aP
	}
	ao = G
aQ:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(am == 1) != 0 {
		goto aR
	}
	a2 = R
aS:
	c6 = m.G1
	if c6 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dg = m.G1
	if dg == 1 {
		k = c
		l = i
		n = Q
		o = d
		p = f
		q = 3
		goto a
	}
	aq = ap
	goto Q
aH:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	cO = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	F = cN
	G = cO
	goto aI
i:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a5
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	ap = 0
	goto e
aJ:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	am = cV
	goto aK
aL:
	aY = cW
	goto aM
aN:
	cX = m.G1
	aZ = 0
	if base.B2i32(cX == aZ)|base.B2i32(am == aZ) != 0 {
		goto aU
	}
	an = F
aV:
	c0 = m.G1
	if c0 == 0 {
		goto aW
	}
	R = an
	goto aO
aU:
	a0 = 0
	m.StepsLeft = b - 1
	cY = Fn4516(m, F, a0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		a3 = F
		a4 = G
		a5 = a0
		goto i
	}
	an = cY
	goto aV
aW:
	ap = an
	goto e
aP:
	c2 = *(*int32)(unsafe.Add(a, uint32(G+68)))
	ao = c2 & 16777215
	goto aQ
aR:
	m.StepsLeft = b - 1
	c4 = Fn4516(m, R, ao)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c5 = m.G1
	if c5 == a1 {
		a3 = R
		a4 = ao
		a5 = a1
		goto i
	}
	a2 = c4
	goto aS
aT:
	ap = a2
	goto e
R:
	H = S
	goto S
T:
	T = 0
	dk = m.G1
	if dk == 2 {
		goto aX
	}
	V = T
	ar = T
	as = d
	a7 = T
aY:
	dt = m.G1
	if dt == 2 {
		goto aZ
	}
	a8 = T
a0:
	dA = m.G1
	if dA == 0 {
		goto a1
	}
	at = as
	au = a7
a2:
	dD = m.G1
	a9 = 0
	if base.B2i32(dD == a9)|base.B2i32(a8 == a9) != 0 {
		goto a3
	}
	ba = V
a4:
	dG = m.G1
	if dG == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dQ = m.G1
	if dQ == 1 {
		k = c
		l = g
		n = H
		o = d
		p = f
		q = 4
		goto a
	}
	j = bb
	goto U
aX:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(U)))
	dq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dp
	ar = dq
	as = dr
	a7 = ds
	goto aY
a6:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = au
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	bb = 0
	goto j
aZ:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a8 = dz
	goto a0
a1:
	dB = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	dC = Fn4480(m, as)
	a = m.M
	b = m.StepsLeft
	at = dC
	au = dB
	goto a2
a3:
	m.StepsLeft = b - 1
	dE = Fn9419(m, au, V, ar, at)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto a6
	}
	ba = dE
	goto a4
a5:
	bb = ba
	goto j
V:
	dS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dT&32 != 0 {
		goto a7
	}
	bc = H
a8:
	X = bc
	w = dS
	goto W
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(H)))
	bc = dU
	goto a8
X:
	bd = 0
	m.StepsLeft = b - 1
	dW = Fn9430(m, j, bd, X, w, g, bd, 2)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		k = c
		l = g
		n = X
		o = j
		p = w
		q = 5
		goto a
	}
	x = dW
	goto Y
Z:
	be = x
	goto aa
ab:
	bf = dY
	goto ac
ad:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 6) != 0 {
		goto a9
	}
ba:
	eA = m.G1
	if eA == 0 {
		s = c
		y = g
		z = x
		t = j
		A = w
		goto b
	}
	goto ae
a9:
	d1 = m.G1
	if d1 == 2 {
		goto bb
	}
	I = c
	J = g
bc:
	d8 = m.G1
	if d8 == 2 {
		goto bd
	}
	av = 0
be:
	ef = m.G1
	if J != 0 {
		goto bf
	}
	bh = 1
bg:
	if bh != 0 {
		goto bh
	}
	aw = I
bi:
	ek = m.G1
	if ek == 0 {
		goto bj
	}
	ax = J
bk:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(av == 1) != 0 {
		goto bl
	}
bm:
	ep = m.G1
	if ep == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ez = m.G1
	if ez == 1 {
		k = c
		l = g
		n = x
		o = j
		p = w
		q = 6
		goto a
	}
	goto ba
bb:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	I = d6
	J = d7
	goto bc
k:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bo
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 8
	goto f
bd:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	av = ee
	goto be
bf:
	bh = ef
	goto bg
bh:
	eg = m.G1
	bi = 0
	if base.B2i32(eg == bi)|base.B2i32(av == bi) != 0 {
		goto bn
	}
	bk = I
bo:
	ej = m.G1
	if ej == 0 {
		goto f
	}
	aw = bk
	goto bi
bn:
	bj = 0
	m.StepsLeft = b - 1
	eh = Fn4516(m, I, bj)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bm = I
		bn = J
		bo = bj
		goto k
	}
	bk = eh
	goto bo
bj:
	el = *(*int32)(unsafe.Add(a, uint32(J+68)))
	ax = el & 16777215
	goto bk
bl:
	m.StepsLeft = b - 1
	en = Fn4516(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	bl = 1
	eo = m.G1
	if eo == bl {
		bm = aw
		bn = ax
		bo = bl
		goto k
	}
	goto bm
af:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	bq = j
	goto ag
ah:
	m.StepsLeft = b - 1
	eD = Fn7517(m, s)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		k = s
		l = y
		n = z
		o = t
		p = A
		q = 7
		goto a
	}
	goto ai
aj:
	eG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	br = eG
	goto ak
am:
	m.G0 = r + 16
	m.StepsLeft = b
	return bs
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bI, bJ, bK, bL, bM, e, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var K, L, N, am, aI, aJ, an, aK, aL, bW, bX, bY, bZ, b0, b1, b2 int32
	var l, b3, b4, aM, b5, b6, aN, b7, h, O, i, d, n, ao, b8, aO int32
	var b9, ap, j, x, ca, cb, P, cc, aP, cd, ce, cf, cg, ch, aQ, ci int32
	var cj, Q, aq, ck, cl, cm, cn, co, cp, cq, cr, aR, cs, ct, aS, cu int32
	var cv, cw, cx, cy, cz, cA, aT, cB, cC, cD, aU, cE, ar, cF, aV, R int32
	var cG, cH, S, as, cI, aW, cJ, cK, y, aX, cL, aY, aZ, a0, a1, a2 int32
	var at, cM, a3, cN, T, U, cO, cP, cQ, cR, cS, cT, au, cU, cV, cW int32
	var av, aw, ax, cX, cY, cZ, c0, c1, c2, c3, c4, a4, c5, c6, c7, c8 int32
	var c9, da, db, dc, ay, dd, de, df, dg, a5, V, dh, a6, di, z, dj int32
	var a7, dk, dl, W, dm, A, dn, do, dp, dq, dr, B, ds, dt, du, dv int32
	var dw, C, a8, a9, ba, X, dx, dy, dz, dA, dB, dC, dD, D, dE, bb int32
	var bc, Y, E, r, dF, dG, Z, dH, bd, be, dI, dJ, f, dK, dL, aa int32
	var dM, dN, bf, dO, F, dP, bg, dQ, G, ab, ac, dR, ad, dS, dT, dU int32
	var az, dV, dW, dX, bh, dY, dZ, bi, bj, bk, bl, d0, ae, af, ag, ah int32
	var ai, aj, d1, d2, d3, d4, d5, d6, H, d7, d8, d9, ea, eb, ec, aA int32
	var k, bm, bn, ed, ee, bo, I, ak, ef, bp, aB, eg, bq, br, eh, ei int32
	var bs, aC, ej, bt, ek, el, em, en, eo, ep, eq, c, er, es, et, eu int32
	var ev, ew, ex, aD, ey, bu, al, ez, eA, bv, bw, aE, J, bx, eB, by int32
	var aF, bz, eC, bA, eD, eE, eF, bB, eG, eH, aG, eI, o, eJ, eK, bC int32
	var eL, bD, eM, bE, bF, eN, eO, eP, eQ, eR, bG, eS, eT, eU, eV, eW int32
	var aH, eX, bH, eY, p, eZ, s, t, u, v, w, e0, e1, e2, e3, e4 int32
	var e5, g, e6, e7, e8 int32
	_ = c5
	q = 0
	bI = m.G1
	if bI == 2 {
		goto o
	}
	K = l0
	L = l1
	N = l2
	am = l3
	aI = q
	aJ = q
	an = q
	aK = q
	aL = q
p:
	bW = m.G1
	if bW == 2 {
		goto q
	}
	l = q
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	h = N
	O = am
	i = aI
	d = aJ
	n = aK
	ao = aL
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	ap = K
	j = O
	x = an
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	P = ap
x:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(l == aP) != 0 {
		goto y
	}
	ar = P
z:
	cF = m.G1
	if cF == 0 {
		goto A
	}
	S = ar
	as = x
B:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	y = S
	aX = as
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	a0 = y
	a1 = aX
H:
	a2 = a0
	at = a1
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	T = a2
	U = at
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
M:
	a5 = T
	V = U
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	z = a5
P:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	W = h
R:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(l == 4) != 0 {
		goto S
	}
T:
	eb = m.G1
	if eb == 0 {
		goto U
	}
	aA = z
	k = W
	bm = j
	bn = V
V:
	ed = m.G1
	if ed == 0 {
		goto W
	}
	aC = bm
X:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	bH = aC
Z:
	eY = m.G1
	if eY == 0 {
		goto aa
	}
ab:
	p = k
a:
	eZ = m.G1
	if eZ == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
o:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = bN
	L = bV
	N = bO
	am = bP
	aI = bQ
	aJ = bR
	an = bS
	aK = bT
	aL = bU
	goto p
b:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = w
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ao
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 36
	m.StepsLeft = b
	return
q:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	l = b2
	goto r
s:
	b4 = m.G0
	aM = b4 - 16
	m.G0 = aM
	b5 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	h = b7
	O = base.B2i32(am == 0)
	i = b5
	d = b6
	n = aM
	ao = aN
	goto t
u:
	if O != 0 {
		aA = K
		k = h
		bm = O
		bn = an
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ap = aO
	j = b9
	x = base.B2i32(uint32(aO) < 4261412864)
	goto v
w:
	if x != 0 {
		y = ap
		aX = x
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, _consts[75]))
	P = cb
	goto x
y:
	cd = m.G1
	if cd == 2 {
		goto ae
	}
	Q = i
	aq = P
af:
	ck = m.G1
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	aR = 0
ah:
	if base.B2i32(ck == 0)|base.B2i32(aR == 0) != 0 {
		goto ai
	}
	aS = Q
aj:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cE = m.G1
	if cE == 1 {
		s = P
		t = h
		u = j
		v = x
		w = 0
		goto b
	}
	ar = aU
	goto z
ae:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Q = ci
	aq = cj
	goto af
al:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aq
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aU = 0
	goto k
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aR = cr
	goto ah
ai:
	m.StepsLeft = b - 1
	cs = Fn10545(m, Q, aq, 2)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto al
	}
	aS = cs
	goto aj
ak:
	aU = aS
	goto k
A:
	aV = 1
	R = ar>>(uint(aV)%32) + aV
	cG = base.B2i32(uint32(R) < 1073741824)
	if uint32(R) < 1073741824 {
		a2 = cG
		at = R
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, _consts[76]))
	S = cH
	as = R
	goto B
C:
	m.StepsLeft = b - 1
	Fn4959(m, S, 16806127, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cJ = m.G1
	if cJ == aW {
		s = S
		t = h
		u = j
		v = as
		w = aW
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 33554432
	aY = 127
	aZ = base.B2i32(uint32(y) < 4227858432)
	if uint32(y) < 4227858432 {
		a5 = aZ
		V = aY
		goto N
	}
	a0 = aZ
	a1 = aY
	goto H
J:
	a3 = 1
	cN = *(*int32)(unsafe.Add(a, _consts[75]))
	T = cN
	U = at<<(uint(a3)%32) | a3
	goto K
L:
	cP = m.G1
	if cP == 2 {
		goto am
	}
	av = i
	aw = T
	ax = U
an:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto ao
	}
	a4 = 0
ap:
	if base.B2i32(cX == 0)|base.B2i32(a4 == 0) != 0 {
		goto aq
	}
l:
	dg = m.G1
	if dg == 1 {
		s = T
		t = h
		u = j
		v = U
		w = 2
		goto b
	}
	goto M
am:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(au)))
	cV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = cU
	aw = cV
	ax = cW
	goto an
ar:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto l
ao:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a4 = c4
	goto ap
aq:
	m.StepsLeft = b - 1
	c5 = Fn10565(m, av, aw, ax)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ar
	}
	goto l
O:
	a6 = ao + 17
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	z = a6
	goto P
Q:
	a7 = 3
	m.StepsLeft = b - 1
	dk = Fn10938(m, a7, n)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		s = z
		t = h
		u = j
		v = V
		w = a7
		goto b
	}
	W = dk
	goto R
S:
	A = 0
	dn = m.G1
	if dn == 2 {
		goto as
	}
	C = i
	a8 = A
	a9 = A
	ba = A
	X = A
at:
	dx = m.G1
	if dx == 2 {
		goto au
	}
	D = A
av:
	dE = m.G1
	if dE == 0 {
		goto aw
	}
	Y = a8
	E = a9
	r = ba
ax:
	dF = m.G1
	if dF == 0 {
		goto ay
	}
	Z = C
az:
	dH = m.G1
	bd = 0
	if base.B2i32(dH == bd)|base.B2i32(D == bd) != 0 {
		goto aA
	}
aB:
	dJ = m.G1
	if dJ == 0 {
		goto aC
	}
	f = Z
aD:
	dK = m.G1
	if dK == 0 {
		goto aE
	}
	aa = Y
aF:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(D == 1) != 0 {
		goto aG
	}
	F = aa
aH:
	dP = m.G1
	if dP == 0 {
		goto aI
	}
	G = E
	ab = r
	ac = X
aJ:
	dR = m.G1
	if dR == 0 {
		goto aK
	}
	ad = F
aL:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(D == 2) != 0 {
		goto aM
	}
aN:
	dU = m.G1
	if dU == 0 {
		goto g
	}
	az = ad
aO:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(D == 3) != 0 {
		goto aP
	}
	bh = az
aQ:
	dY = m.G1
	if dY == 0 {
		goto aR
	}
	bi = bh
aS:
	bj = f
	bk = bi
	bl = ab
aT:
	d0 = m.G1
	if d0 == 0 {
		goto aU
	}
g:
	ea = m.G1
	if ea == 1 {
		s = z
		t = W
		u = j
		v = V
		w = 4
		goto b
	}
	goto T
as:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(B)))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+8))
	du = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = ds
	a8 = dw
	a9 = dt
	ba = du
	X = dv
	goto at
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aj
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ai
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto g
au:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	D = dD
	goto av
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	bc = int32(uint32(bb) >> 25)
	Y = bb
	E = base.B2i32(bc == 127)
	r = bc
	goto ax
ay:
	if E != 0 {
		f = C
		goto aD
	}
	if r != 0 {
		bj = C
		bk = Y
		bl = r
		goto aT
	}
	dG = *(*int32)(unsafe.Add(a, _consts[76]))
	Z = dG
	goto az
aA:
	be = 0
	m.StepsLeft = b - 1
	Fn4959(m, Z, 16783468, be)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		ae = Z
		af = Y
		ag = E
		ah = r
		ai = X
		aj = be
		goto c
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dL = *(*int32)(unsafe.Add(a, _consts[75]))
	aa = dL
	goto aF
aG:
	m.StepsLeft = b - 1
	dN = Fn10548(m, f, aa)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dO = m.G1
	if dO == bf {
		ae = f
		af = aa
		ag = E
		ah = r
		ai = X
		aj = bf
		goto c
	}
	F = dN
	goto aH
aI:
	bg = F >> 1
	dQ = *(*int32)(unsafe.Add(a, _consts[75]))
	G = dQ
	ab = bg
	ac = base.B2i32(uint32(bg) < 128)
	goto aJ
aK:
	if ac != 0 {
		az = F
		goto aO
	}
	ad = F | 1 - 2
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10569(m, f, G, ad)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ae = f
		af = ad
		ag = G
		ah = ab
		ai = ac
		aj = 2
		goto c
	}
	goto aN
aP:
	m.StepsLeft = b - 1
	dW = Fn10550(m, f, G)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		ae = f
		af = az
		ag = G
		ah = ab
		ai = ac
		aj = 3
		goto c
	}
	bh = dW
	goto aQ
aR:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = dZ
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk&33554431 | bl<<25 - 33554432
	goto g
U:
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ec)
	p = W
	goto a
W:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if ee&1 != 0 {
		p = k
		goto a
	}
	if d == 0 {
		goto m
	}
	if d&3 != 0 {
		goto m
	}
	I = d + 4
d:
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak == 0 {
		goto aV
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if ef&8220 != 0 {
		goto aW
	}
	bq = ak
aX:
	br = bq
aY:
	eh = *(*int32)(unsafe.Add(a, _consts[3]))
	if br != eh {
		p = k
		goto a
	}
	if d == 0 {
		p = k
		goto a
	}
	if d&3 != 0 {
		p = k
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bs = ei & 8
	if bs != 0 {
		p = k
		goto a
	}
	aC = bs
	goto X
m:
	switch d {
	case 0:
		I = 20116356
		goto d
	default:
	case 2:
		goto aZ
	case 6:
		goto a0
	}
	if d&1 != 0 {
		goto a1
	}
	bo = 20117852
a2:
	I = bo
	goto d
a0:
	I = 20116352
	goto d
aZ:
	I = 20116348
	goto d
a1:
	bo = 20116284
	goto a2
aV:
	br = 0
	goto aY
aW:
	bp = ak
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if eg&8220 != 0 {
		bp = aB
		goto a3
	}
	bq = aB
	goto aX
Y:
	bt = 0
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	c = d
a5:
	er = m.G1
	if er == 2 {
		goto a6
	}
	aD = bt
a7:
	ey = m.G1
	if ey == 0 {
		goto a8
	}
	al = bt
a9:
	ez = m.G1
	if ez == 0 {
		goto ba
	}
bb:
	eF = m.G1
	bB = 0
	if base.B2i32(eF == bB)|base.B2i32(aD == bB) != 0 {
		goto bc
	}
	aG = c
bd:
	eI = m.G1
	if eI == 0 {
		goto be
	}
	o = aG
e:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aD == 1) != 0 {
		goto bf
	}
	bD = o
bg:
	eM = m.G1
	if eM == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eX = m.G1
	if eX == 1 {
		s = aA
		t = k
		u = aC
		v = bn
		w = 5
		goto b
	}
	bH = aH
	goto Z
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	c = eq
	goto a5
n:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bF
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bG
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bE
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + bG
	aH = 0
	goto h
a6:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aD = ex
	goto a7
a8:
	bu = 0
	al = base.B2i32(c == bu) | base.B2i32(c&3 != bu)
	goto a9
ba:
	if al == 0 {
		goto bi
	}
	bv = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(bv)%32)&43 != 0 {
		goto bj
	}
	bw = 0
bk:
	if bw != 0 {
		goto f
	}
	aE = c&1 | 20
bl:
	if uint32(aE) < 4 {
		goto i
	}
	if aE == 26 {
		goto bm
	}
	if al != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 26 {
		goto f
	}
	if aF&127002 == 53274 {
		goto f
	}
	if aF&131072 != 0 {
		goto bn
	}
	bz = 1610612736
bo:
	bA = bz
bp:
	if bA&67633151 != 0 {
		o = c
		goto e
	}
i:
	eD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eE = *(*int32)(unsafe.Add(a, _consts[3]))
	if eD != eE {
		o = c
		goto e
	}
	goto bb
bq:
	if J&131072 != 0 {
		o = c
		goto e
	}
	goto i
f:
	eC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bA = eC
	goto bp
bi:
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = eA & 31
	goto bl
bj:
	bw = base.B2i32(uint32(bv) <= 5)
	goto bk
bm:
	if al != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&127007 == 53274 {
		goto bq
	}
	if J&31 != 26 {
		goto j
	}
	if J&127002 == 53274 {
		goto j
	}
	if J&131072 != 0 {
		goto br
	}
	bx = 1610612736
bs:
	by = bx
bt:
	if by&67633151 == 0 {
		goto i
	}
	o = c
	goto e
j:
	eB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	by = eB
	goto bt
br:
	bx = 1879048193
	goto bs
bn:
	bz = 1879048193
	goto bo
bc:
	m.StepsLeft = b - 1
	eG = Fn9387(m, c)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bE = c
		bF = 0
		goto n
	}
	aG = eG
	goto bd
be:
	aH = aG
	goto h
bf:
	m.StepsLeft = b - 1
	eK = Fn9441(m, o)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eL = m.G1
	if eL == bC {
		bE = o
		bF = bC
		goto n
	}
	bD = eK
	goto bg
bh:
	aH = bD
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bH
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	m.G0 = n + 16
	goto ad
}
func Fn6481(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bF, bG, bH, bI, bJ, e, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var f, aN, aO, aP, aQ, al, aR, y, z, bT, bU, bV, bW, bX, bY, bZ int32
	var p, b0, b1, aS, aT, b2, l, A, h, c, k, b3, n, b4, b5, B int32
	var C, D, q, aU, am, aV, an, ao, aW, aX, b6, aY, aZ, a0, a1, b7 int32
	var ap, aq, a2, a3, ar, b8, as, a4, a5, a6, a7, a8, a9, at, au, av int32
	var aw, ax, ay, az, E, b9, ba, ca, cb, aA, cc, bb, F, G, H, I int32
	var J, K, L, N, cd, bc, bd, O, aB, be, bf, aC, aD, bg, ce, bh int32
	var bi, i, aE, P, r, bj, Q, R, S, cf, bk, cg, T, s, ch, t int32
	var ci, cj, ck, cl, cm, u, cn, co, cp, cq, j, v, bl, bm, cr, cs int32
	var ct, cu, cv, cw, cx, aF, cy, cz, aG, bn, aH, o, aI, cA, cB, bo int32
	var bp, bq, U, V, cC, aJ, br, cD, bs, cE, cF, cG, bt, cH, bu, bv int32
	var W, X, cI, bw, cJ, cK, bx, by, bz, cL, cM, cN, cO, cP, cQ, w int32
	var cR, cS, cT, bA, bB, cU, aK, cV, cW, Y, bC, cX, cY, cZ, aL, c0 int32
	var Z, c1, c2, aM, c3, c4, c5, bD, c6, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, c7, c8, c9, da, db, dc, g, dd, de, df int32
	var dg, x, dh, aj, di, ak, bE int64
	d = 0
	bF = m.G1
	if bF == 2 {
		goto f
	}
	f = l0
	aN = d
	aO = d
	aP = d
	aQ = d
	al = d
	aR = d
	y = d
	z = d
g:
	bT = m.G1
	if bT == 2 {
		goto h
	}
	p = d
i:
	b0 = m.G1
	if b0 == 0 {
		goto j
	}
	l = aN
	A = aO
	h = aP
	c = aQ
	k = aR
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	at = f
	au = l
	av = A
	aw = h
	ax = al
	ay = k
	az = y
	E = z
m:
	b9 = m.G1
	ba = 0
	if base.B2i32(b9 == ba)|base.B2i32(p == ba) != 0 {
		goto n
	}
	aA = at
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	F = aA
	G = au
	H = av
	I = aw
	J = ax
	K = ay
	L = az
	N = E
c:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	bd = F
	O = G
	aB = H
	be = I
	bf = J
	aC = K
	aD = L
	bg = N
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	bi = bf
t:
	i = bd
	aE = O
	P = aB
	r = be
	bj = bi
	Q = aC
	R = aD
	S = bg
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	T = aE
	s = bj
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	aK = T
y:
	cV = m.G1
	cW = m.G1
	if cW != 0 {
		goto z
	}
	Y = base.B2i32(aK == 0)
A:
	if Y != 0 {
		goto B
	}
	bC = 1
C:
	if bC != 0 {
		goto D
	}
	Z = i
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	aM = Y
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(p == 3) != 0 {
		goto H
	}
	bD = Z
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bK
	aN = bS
	aO = bL
	aP = bM
	aQ = bN
	al = bO
	aR = bP
	y = bQ
	z = bR
	goto g
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ai
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ah
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	m.StepsLeft = b
	return 0
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	p = bZ
	goto i
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	l = b2
	A = base.B2i32(aT == 0)
	h = b1
	c = aS
	k = aT
	goto k
l:
	if A != 0 {
		F = f
		G = l
		H = A
		I = h
		J = al
		K = k
		L = y
		N = z
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b4 = base.B2i32(n == 0)
	if n == 0 {
		F = f
		G = l
		H = n
		I = h
		J = b4
		K = k
		L = y
		N = z
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	B = *(*int32)(unsafe.Add(a, uint32(c+36)))
	C = B + n
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if uint32(b5) < uint32(C+D) {
		bd = f
		O = l
		aB = n
		be = h
		bf = C
		aC = k
		aD = B
		bg = D
		goto r
	}
	if 2 <= h {
		goto K
	}
	as = n
	a4 = h
	a5 = C
	a6 = k
	a7 = B
L:
	a8 = c + 40
	a9 = as + D
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	at = a8
	au = a9
	av = as
	aw = a4
	ax = a5
	ay = a6
	az = a7
	E = D
	goto m
K:
	q = l + 12
	aU = h - 1
	am = C
	aV = k
	an = B
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao != 0 {
		goto N
	}
	ap = aV
	aq = an
	a2 = 0
O:
	a3 = a2 + am
	ar = aU - 1
	if ar != 0 {
		q = q + 8
		aU = ar
		am = a3
		aV = ap
		an = aq
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	as = b8
	a4 = ar
	a5 = a3
	a6 = ap
	a7 = aq
	goto L
N:
	aW = 0
	aX = base.B2i32(ao == aW)
	if aX == aW {
		goto P
	}
	a0 = aX
	a1 = an
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = a0
	aq = a1
	a2 = b7
	goto O
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aY = b6 + am
	aZ = *(*int32)(unsafe.Add(a, uint32(q-4)))
	base.MemoryCopy(m, aY, aZ, ao)
	a0 = aY
	a1 = aZ
	goto Q
n:
	m.StepsLeft = b - 1
	ca = Fn6182(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aa = at
		ab = au
		ac = av
		ad = aw
		ae = ax
		af = ay
		ag = az
		ah = E
		ai = 0
		goto a
	}
	aA = ca
	goto o
p:
	if aA < 0 {
		goto R
	}
	bb = E
S:
	m.StepsLeft = b
	return bb
R:
	bb = -1
	goto S
q:
	bc = I - 1
	if bc == 0 {
		m.StepsLeft = b
		return 0
	}
	i = F
	aE = G + 8
	P = H
	r = bc
	bj = J
	Q = K
	R = L
	S = N
	goto u
s:
	bh = O + 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = aB
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + aD
	bi = bh
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = r
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aE
	bk = c + 124
	cg = *(*int32)(unsafe.Add(a, uint32(bk)))
	T = cg
	s = bk
	goto w
x:
	t = 0
	ci = m.G1
	if ci == 2 {
		goto T
	}
	j = T
	v = t
	bl = t
	bm = t
	x = 0
U:
	cr = m.G1
	if cr == 2 {
		goto V
	}
	aF = t
W:
	cy = m.G1
	if cy == 0 {
		goto X
	}
	aH = t
	o = bl
	aI = bm
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	bq = aH
	U = v
	V = o
	aj = x
aa:
	cC = m.G1
	if cC == 0 {
		goto ab
	}
ac:
	cD = m.G1
	bs = 0
	if base.B2i32(cD == bs)|base.B2i32(aF == bs) != 0 {
		goto ad
	}
ae:
	cF = m.G1
	if cF == 0 {
		goto af
	}
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	W = U
	X = V
	ak = aj
b:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aF == 1) != 0 {
		goto ai
	}
aj:
	cK = m.G1
	if cK == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = 1
	cU = m.G1
	if cU == bB {
		aa = i
		ab = T
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = bB
		goto a
	}
	aK = bA
	goto y
T:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 24
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(u)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	j = cn
	v = cq
	bl = co
	bm = cp
	x = dg
	goto U
e:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bz
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bx
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 24
	bA = 0
	goto d
V:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aF = cx
	goto W
X:
	cz = m.G0
	aG = cz - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bn
	aH = bn
	o = base.B2i32(j == 0)
	aI = aG
	goto Y
Z:
	if o != 0 {
		W = v
		X = o
		ak = x
		goto b
	}
	if j&3 != 0 {
		W = v
		X = o
		ak = x
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if cB&31 != 12 {
		W = v
		X = o
		ak = x
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(aH+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bp = bo & -2
	bq = bp
	U = bo
	V = bp
	aj = dh
	goto aa
ab:
	aJ = bq
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 19475808 {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	if br != 0 {
		aJ = br
		goto al
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4999(m, V, 19475808)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		bx = U
		by = V
		bE = aj
		bz = 0
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bt = j + 20
	if U&1 != 0 {
		goto am
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = cH
an:
	di = *(*int64)(unsafe.Add(a, uint32(bu)))
	m.G0 = aI + 16
	if aj == di {
		goto ao
	}
	bv = 0
ap:
	bA = bv
	goto d
am:
	bu = bt
	goto an
ao:
	bv = 6
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn5000(m, j, 16782526)
	a = m.M
	b = m.StepsLeft
	bw = 1
	cJ = m.G1
	if cJ == bw {
		bx = W
		by = X
		bE = ak
		bz = bw
		goto e
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Y = aK
	goto A
B:
	bC = cV
	goto C
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(p == 2) != 0 {
		goto aq
	}
	aL = i
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
	Z = aL
	goto E
aq:
	m.StepsLeft = b - 1
	cY = Fn6482(m, i)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aa = i
		ab = Y
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = 2
		goto a
	}
	aL = cY
	goto ar
as:
	m.StepsLeft = b
	return aL
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = c2
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn9993(m, aM, 3230, Z)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aa = Z
		ab = aM
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = 3
		goto a
	}
	bD = c4
	goto I
J:
	m.StepsLeft = b
	return bD
}
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bB, bC, bD, bE, bF, e, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, Z, n, o, aq, ar, as, at, au, av, aw, ax, bR, bS, bT int32
	var bU, bV, bW, bX, aa, bY, ay, bZ, p, az, aA, d, aB, aC, aD, q int32
	var j, f, r, b0, b1, ab, C, b2, c, t, s, b3, b4, aE, aF, ac int32
	var D, v, b5, w, aG, ad, ae, af, b6, aH, b7, b8, aI, ag, b9, aJ int32
	var aK, ca, ah, aL, aM, aN, aO, cb, aP, cc, aQ, aR, cd, aS, aT, aU int32
	var aV, aW, i, ai, aX, aY, k, aZ, ce, a0, l, E, cf, a1, a2, u int32
	var a3, aj, ak, a4, al, F, am, a5, cg, G, an, H, a6, a7, ao, I int32
	var a8, ch, x, ap, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, ci, bm, bn, J, K, L, y, N, O, z, A, cj, P, Q, R int32
	var B, S, T, U, V, W, X, Y, ck, bo, cl, cm, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, cn, co, cp, cq, cr, cs, g, ct int32
	var cu, cv int32
	h = 0
	bB = m.G1
	if bB == 2 {
		goto d
	}
	Z = l0
	n = l1
	o = l2
	aq = h
	ar = h
	as = h
	at = h
	au = h
	av = h
	aw = h
	ax = h
e:
	bR = m.G1
	if bR == 2 {
		goto f
	}
	aa = h
g:
	bY = m.G1
	if bY == 0 {
		goto h
	}
	p = ar
	az = av
	aA = aw
i:
	d = Z
	aB = aq
	aC = as
	aD = at
	q = au
	j = az
	f = aA
	r = ax
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto k
	}
	c = aB
	t = aC
	s = aD
l:
	b3 = m.G1
	if b3 == 0 {
		goto m
	}
	ac = t
	D = s
	v = q
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	ae = ac
	af = r
p:
	b6 = m.G1
	aH = 0
	if base.B2i32(b6 == aH)|base.B2i32(aa == aH) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	aI = ae
	ag = af
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	aL = aI
	aM = D
	aN = v
	aO = ag
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	aT = c
	aU = aL
	aV = aM
	aW = j
x:
	i = aT
	ai = aU
	aX = aV
	aY = aN
	k = aW
	aZ = aO
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	aj = d
	ak = ai
	a4 = aX
	al = aY
	F = f
	am = aZ
A:
	if k != 0 {
		goto B
	}
	a5 = 0
C:
	cg = m.G1
	if cg == 0 {
		be = aj
		bf = i
		bg = ak
		bh = al
		bi = k
		bj = F
		bk = am
		bl = a5
		goto D
	}
	G = aj
	an = i
	H = ak
	a6 = a4
	a7 = al
	ao = k
	I = F
	a8 = am
E:
	ch = m.G1
	if ch != 0 {
		goto F
	}
	x = 0
	if H != 0 {
		J = G
		K = an
		L = H
		y = x
		N = ao
		O = I
		z = x
		A = x
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if ap != 0 {
		goto G
	}
	a9 = 0
H:
	ba = ap
	bb = x
	bc = x
	bd = a9
I:
	be = ba
	bf = an
	bg = H
	bh = bb
	bi = ao
	bj = I
	bk = bc
	bl = bd
D:
	ci = m.G1
	if ci != 0 {
		goto J
	}
	bm = 1
	bn = p
K:
	J = be
	K = bf
	L = bg
	y = bl
	N = bi
	O = bj
	z = bm
	A = bn
a:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	P = J
	Q = n
	R = o
	B = K
	S = p
	T = L
	U = y
	V = A
	W = N
	X = O
	Y = z
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(aa == 1) != 0 {
		goto M
	}
N:
	cm = m.G1
	if cm == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 44
	bF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Z = bG
	n = bH
	o = bI
	aq = bJ
	ar = bQ
	as = bK
	at = bL
	au = bM
	av = bN
	aw = bO
	ax = bP
	goto e
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = bA
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bx
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bt
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 44
	m.StepsLeft = b
	return 0
f:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aa = bX
	goto g
h:
	ay = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	p = bZ
	az = ay
	aA = ay
	goto i
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ab = b1 & 512
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	b2 = base.B2i32(C == 2)
	if C == 2 {
		G = d
		an = C
		H = ab
		a6 = b2
		a7 = q
		ao = j
		I = f
		a8 = r
		goto E
	}
	c = C
	t = ab
	s = base.B2i32(ab == 0)
	goto l
m:
	if s != 0 {
		aL = t
		aM = s
		aN = q
		aO = r
		goto v
	}
	if c == 0 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	if c&3 != 0 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&31 != 12 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = aE & -2
	ac = aF
	D = aF
	v = aE
	goto n
o:
	w = ac
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(w == 19360848)
	if w == 19360848 {
		aI = w
		ag = aG
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if ad != 0 {
		w = ad
		goto P
	}
	ae = ad
	af = aG
	goto p
q:
	m.StepsLeft = b - 1
	Fn4999(m, D, 19360848)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		bp = d
		bq = n
		br = o
		bs = c
		bt = p
		bu = ae
		bv = D
		bw = v
		bx = j
		by = f
		bz = af
		bA = 0
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aJ = c + 20
	aK = v & 1
	if aK == 0 {
		goto Q
	}
	ah = aJ
R:
	i = ah
	ai = ah + 4
	aX = aK
	aY = v
	k = j
	aZ = ag
	goto y
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ah = ca
	goto R
w:
	aP = c + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aQ = 0
	aR = base.B2i32(cc&32 == aQ)
	if aR == aQ {
		goto S
	}
	aS = aP
T:
	aT = 0
	aU = c + 12
	aV = aR
	aW = aS
	goto x
S:
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = cd
	goto T
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a0) < uint32(l) {
		goto U
	}
	E = 0
	cf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(cf) <= uint32(a0-l) {
		goto V
	}
	a1 = E
W:
	a2 = 0
	J = d
	K = i
	L = l
	y = a1
	N = k
	O = f
	z = a2
	A = a2
	goto a
V:
	u = 0
	if uint32(f^-1) < uint32(l) {
		J = d
		K = i
		L = l
		y = E
		N = k
		O = f
		z = u
		A = u
		goto a
	}
	a3 = l + f
	if i != 0 {
		d = i
		aB = i
		aC = l
		aD = E
		q = u
		j = k
		f = a3
		r = u
		goto j
	}
	aj = i
	ak = l
	a4 = E
	al = u
	F = a3
	am = u
	goto A
U:
	a1 = 0
	goto W
B:
	a5 = k + F
	goto C
F:
	ba = G
	bb = a7
	bc = a8
	bd = a6
	goto I
G:
	a9 = I + ap
	goto H
J:
	bm = bk
	bn = bh
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	m.StepsLeft = b
	return z
M:
	m.StepsLeft = b - 1
	Fn5000(m, B, 16829921)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cl = m.G1
	if cl == bo {
		bp = P
		bq = Q
		br = R
		bs = B
		bt = S
		bu = T
		bv = U
		bw = V
		bx = W
		by = X
		bz = Y
		bA = bo
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a7, a8, a9, ba, bb, r, bc, bd, be, bf, bg, c, aw, B, ax int32
	var l, bh, bi, bj, bk, bl, bm, bn, e, bo, bp, ay, o, n, bq, C int32
	var s, D, br, az, bs, aA, bt, bu, bv, aB, E, bw, aC, aD, F, Y int32
	var f, bx, G, Z, aa, by, aE, bz, bA, H, bB, aF, aG, bC, aH, d int32
	var ab, bD, I, bE, bF, bG, bH, bI, J, bJ, bK, bL, bM, ac, aI, aJ int32
	var aK, bN, bO, bP, bQ, bR, bS, bT, ad, bU, bV, ae, af, bW, aL, ag int32
	var aM, aN, aO, bX, aP, t, ah, u, K, ai, L, bY, bZ, aQ, b0, b1 int32
	var b2, aR, aS, aj, N, ak, b3, O, al, am, b4, aT, b5, b6, aU, b7 int32
	var aV, an, b8, ao, aW, b9, aX, P, ca, aY, aZ, a0, a1, cb, cc, cd int32
	var ce, cf, cg, Q, ch, ci, cj, v, ck, R, cl, S, w, cm, cn, co int32
	var T, cp, U, V, cq, cr, cs, ct, p, x, y, z, cu, cv, cw, W int32
	var ap, aq, ar, cx, cy, cz, a2, as, at, au, cA, cB, X, cC, cD, cE int32
	var a3, a4, a5, a6, cF, cG, av, cH, cI, cJ, g, h, i, j, k, cK int32
	var cL, cM, cN, cO, cP, A, cQ, cR, cS int32
	_ = cr
	q = 0
	a7 = m.G1
	if a7 == 2 {
		goto f
	}
	c = l0
	aw = q
	B = q
	ax = q
	l = q
g:
	bh = m.G1
	if bh == 2 {
		goto h
	}
	e = q
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	o = aw
	n = ax
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	s = o
	D = B
m:
	br = m.G1
	if s != 0 {
		goto n
	}
	az = 1
o:
	if az != 0 {
		goto p
	}
	E = D
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	F = s
	Y = E
	f = l
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	aa = Y
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	H = aa
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	d = c
	ab = F
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	R = ab
C:
	cl = m.G1
	if cl == 0 {
		goto D
	}
	S = R
	w = H
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	T = S
G:
	cp = m.G1
	if cp == 0 {
		goto H
	}
	U = T
	V = w
I:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	ct = m.G1
	if ct == 0 {
		goto L
	}
	p = d
	x = U
	y = V
	z = f
c:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	W = p
	ap = x
	aq = y
	ar = z
P:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	a2 = W
	as = ap
	at = aq
	au = ar
T:
	cA = m.G1
	if cA == 0 {
		goto U
	}
	X = a2
V:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
X:
	cE = m.G1
	if cE == 0 {
		goto Y
	}
	a3 = X
	a4 = as
	a5 = at
	a6 = au
Z:
	cF = m.G1
	if cF == 0 {
		goto aa
	}
	av = a3
ab:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	cJ = m.G1
	if cJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bc
	aw = bg
	B = bd
	ax = be
	l = bf
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = k
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	m.StepsLeft = b
	return 0
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	e = bn
	goto i
j:
	bp = m.G0
	ay = bp - 16
	m.G0 = ay
	o = base.B2i32(c == 0)
	n = ay
	goto k
l:
	if o != 0 {
		p = c
		x = o
		y = B
		z = l
		goto c
	}
	if c&3 != 0 {
		p = c
		x = o
		y = B
		z = l
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&2048 != 0 {
		p = c
		x = o
		y = C
		z = l
		goto c
	}
	s = base.B2i32(C&16415 != 16389)
	D = C
	goto m
n:
	az = br
	goto o
p:
	bs = m.G1
	aA = 0
	if base.B2i32(bs == aA)|base.B2i32(e == aA) != 0 {
		goto af
	}
ag:
	bu = m.G1
	if bu != 0 {
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = bv
ai:
	E = aB
	goto q
af:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		g = c
		h = s
		i = D
		j = l
		k = 0
		goto a
	}
	goto ag
ah:
	aB = D
	goto ai
r:
	if E&31 != 12 {
		W = c
		ap = s
		aq = E
		ar = l
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = aC & -2
	F = aD
	Y = aD
	f = aC
	goto s
t:
	G = Y
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 19360848 {
		H = G
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if Z != 0 {
		G = Z
		goto aj
	}
	aa = Z
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, F, 19360848)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bz = m.G1
	if bz == aE {
		g = c
		h = F
		i = aa
		j = f
		k = aE
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aF = c + 20
	aG = f & 1
	if aG != 0 {
		goto ak
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = bC
al:
	d = aH
	ab = aG
	goto A
ak:
	aH = aF
	goto al
B:
	I = 0
	bE = m.G1
	if bE == 2 {
		goto am
	}
	ac = d
	aI = I
	aJ = I
	aK = I
an:
	bN = m.G1
	if bN == 2 {
		goto ao
	}
	ad = I
ap:
	bU = m.G1
	if bU == 0 {
		goto aq
	}
	ae = aI
	af = aK
ar:
	bW = m.G1
	if af != 0 {
		goto as
	}
	aL = 1
at:
	if aL == 0 {
		P = ae
		goto d
	}
	ag = ac
	aM = ae
	aN = aJ
	aO = af
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = m.G1
	if bX == 0 {
		goto av
	}
	u = ag
	K = aM
	ai = aN
	L = aO
aw:
	bY = m.G1
	if bY == 0 {
		goto ax
	}
ay:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(ad == aQ) != 0 {
		goto az
	}
aA:
	b1 = m.G1
	if b1 == 0 {
		goto aB
	}
aC:
	b2 = m.G1
	if b2 == 0 {
		goto aD
	}
	aj = K
	N = ai
	ak = L
aE:
	b3 = m.G1
	if b3 == 0 {
		goto aF
	}
	am = aj
aG:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(ad == 1) != 0 {
		goto aH
	}
aI:
	b6 = m.G1
	if b6 == 0 {
		goto aJ
	}
	aU = am
aK:
	b7 = m.G1
	if b7 == 0 {
		goto aL
	}
	aX = aU
aM:
	P = aX
d:
	ca = m.G1
	if ca == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ck = m.G1
	if ck == 1 {
		g = d
		h = ab
		i = H
		j = f
		k = 2
		goto a
	}
	R = v
	goto C
am:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ac = bJ
	aI = bK
	aJ = bM
	aK = bL
	goto an
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a1
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aZ
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	v = 0
	goto b
ao:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ad = bT
	goto ap
aq:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac+8))))
	ae = 1
	af = bV & 128
	goto ar
as:
	aL = bW
	goto at
av:
	aP = 0
	t = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if t == 2 {
		P = aP
		goto d
	}
	if t == 0 {
		goto aO
	}
	if t&3 != 0 {
		goto aP
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah&2048 != 0 {
		goto aQ
	}
	u = t
	K = aP
	ai = ah
	L = ah&31 - 5
	goto aw
aO:
	v = 1
	goto b
aP:
	v = 1
	goto b
aQ:
	v = 1
	goto b
ax:
	switch L {
	case 0:
		P = K
		goto d
	default:
	case 7:
		goto aC
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5000(m, u, 16829921)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aY = K
		aZ = ai
		a0 = L
		a1 = 0
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	aR = *(*int32)(unsafe.Add(a, uint32(u+16)))
	aS = aR & -2
	aj = aS
	N = aR
	ak = aS
	goto aE
aF:
	O = aj
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 19360848 {
		aU = O
		goto aK
	}
	al = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if al != 0 {
		O = al
		goto aR
	}
	am = al
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4999(m, ak, 19360848)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b5 = m.G1
	if b5 == aT {
		aY = am
		aZ = N
		a0 = ak
		a1 = aT
		goto e
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	aV = u + 20
	an = 1
	if N&an == 0 {
		goto aS
	}
	ao = aV
aT:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+8))))
	b9 = base.B2i32(aW&128 == 0)
	if aW&128 == 0 {
		ag = ao
		aM = an
		aN = N
		aO = b9
		goto au
	}
	aX = an
	goto aM
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	ao = b8
	goto aT
aN:
	v = P
	goto b
D:
	if R != 0 {
		a2 = d
		as = R
		at = H
		au = f
		goto T
	}
	S = n + 8
	w = n + 12
	goto E
F:
	m.StepsLeft = b - 1
	cn = Fn6516(m, d, w, S)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = d
		h = S
		i = w
		j = f
		k = 3
		goto a
	}
	T = cn
	goto G
H:
	if T == 0 {
		a3 = d
		a4 = T
		a5 = w
		a6 = f
		goto Z
	}
	U = n + 8
	V = n + 12
	goto I
J:
	m.StepsLeft = b - 1
	cr = Fn6516(m, d, V, U)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = d
		h = U
		i = V
		j = f
		k = 4
		goto a
	}
	goto K
L:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
M:
	m.StepsLeft = b - 1
	Fn5100(m, p)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		g = p
		h = x
		i = y
		j = z
		k = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn5000(m, W, 16829921)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = W
		h = ap
		i = aq
		j = ar
		k = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cB = *(*int32)(unsafe.Add(a, _consts[77]))
	X = cB
	goto V
W:
	m.StepsLeft = b - 1
	Fn4959(m, X, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = X
		h = as
		i = at
		j = au
		k = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cG = *(*int32)(unsafe.Add(a, _consts[78]))
	av = cG
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		g = av
		h = a4
		i = a5
		j = a6
		k = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bd, be, bf, bg, bh, w, bi, bj, bk, bl, bm, d, c, aA, aB int32
	var aC, bn, bo, bp, bq, br, bs, bt, f, bu, Z, aa, bv, aD, ab, bw int32
	var ac, ad, aE, bx, g, h, p, by, bz, aF, s, bA, bB, bC, bD, bE int32
	var t, bF, bG, bH, bI, bJ, bK, q, u, aG, aH, aI, aJ, bL, bM, bN int32
	var bO, bP, bQ, bR, aK, bS, aL, bT, bU, aM, aN, aO, bV, bW, aP, bX int32
	var ae, af, ag, x, aQ, bY, bZ, aR, b0, b1, aS, b2, b3, aT, ah, b4 int32
	var b5, b6, b7, b8, b9, ca, v, cb, cc, cd, aU, ce, ai, cf, I, cg int32
	var ch, aV, ci, aj, cj, J, ck, ak, cl, cm, cn, co, cp, K, cq, cr int32
	var cs, ct, y, L, al, am, cu, cv, cw, cx, cy, cz, cA, N, cB, aW int32
	var cC, cD, r, cE, O, cF, aX, aY, an, cG, cH, aZ, cI, ao, cJ, ap int32
	var cK, cL, cM, aq, ar, as, at, cN, cO, cP, cQ, cR, cS, P, cT, cU int32
	var cV, au, cW, av, cX, z, cY, a0, cZ, c0, Q, A, B, c1, c2, c3 int32
	var R, c4, a1, c5, c6, S, T, c7, c8, c9, aw, da, C, D, a2, a3 int32
	var a4, db, a5, dc, dd, U, E, F, de, df, dg, V, dh, a6, di, dj int32
	var W, X, dk, dl, dm, ax, dn, Y, ay, a7, az, a8, a9, do, dp, dq int32
	var ba, bb, dr, bc, e, ds, i, j, k, l, n, o, dt, du, dv, dw int32
	var dx, dy, G, dz, dA, dB int32
	H = 0
	bd = m.G1
	if bd == 2 {
		goto g
	}
	d = l0
	c = l1
	aA = H
	aB = H
	aC = H
h:
	bn = m.G1
	if bn == 2 {
		goto i
	}
	f = H
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	Z = aA
	aa = aB
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	g = Z
	h = aa
	p = aC
n:
	by = m.G1
	if by == 0 {
		goto o
	}
p:
	bz = m.G1
	aF = 0
	if base.B2i32(bz == aF)|base.B2i32(f == aF) != 0 {
		goto q
	}
	ai = d
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	I = ai
t:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	aj = I
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	J = aj
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	av = J
z:
	cX = m.G1
	if cX == 0 {
		goto A
	}
	z = av
B:
	cY = m.G1
	if cY == 0 {
		goto C
	}
	Q = g
	A = h
	B = p
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	R = Q
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	S = z
	T = c
H:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	aw = S
J:
	da = m.G1
	if da == 0 {
		goto K
	}
	C = aw
	D = T
	a2 = R
	a3 = A
	a4 = B
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	U = a2
	E = a3
	F = a4
N:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	V = U
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	W = C
	X = D
R:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	ax = W
T:
	dn = m.G1
	if dn == 0 {
		goto U
	}
	Y = ax
	ay = X
	a7 = V
	az = E
	a8 = F
V:
	a9 = 0
	do = m.G1
	if base.B2i32(do == a9)|base.B2i32(f == 7) != 0 {
		goto W
	}
	ba = Y
X:
	if ba != 0 {
		goto Y
	}
	bb = -1
Z:
	dr = m.G1
	if dr != 0 {
		goto aa
	}
	bc = bb
ab:
	e = bc
a:
	ds = m.G1
	if ds == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bi
	c = bm
	aA = bj
	aB = bk
	aC = bl
	goto h
b:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = o
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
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
	f = bt
	goto j
k:
	Z = base.B2i32(d == c)
	aa = 0
	goto l
m:
	if Z != 0 {
		e = aa
		goto a
	}
	aD = 1
	if c == 0 {
		e = aD
		goto a
	}
	if c&3 != 0 {
		e = aD
		goto a
	}
	ab = -1
	if d == 0 {
		e = ab
		goto a
	}
	if d&3 != 0 {
		e = ab
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = 31
	ad = bw & ac
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = base.B2i32(ad != aE&ac)
	if ad != aE&ac {
		e = ab
		goto a
	}
	g = ad - 4
	h = 1
	p = bx
	goto n
o:
	switch g {
	case 0:
		J = d
		goto x
	case 1:
	default:
		Y = d
		ay = c
		a7 = g
		az = h
		a8 = p
		goto V
	case 6:
		I = d
		goto t
	case 10:
		C = d
		D = c
		a2 = g
		a3 = h
		a4 = p
		goto L
	case 11:
		z = d
		goto B
	case 16:
		e = h
		goto a
	}
	goto p
q:
	s = 0
	bA = m.G1
	if bA == 2 {
		goto ad
	}
	q = c
	u = d
	aG = s
	aH = s
	aI = s
	aJ = s
ae:
	bL = m.G1
	if bL == 2 {
		goto af
	}
	aK = s
ag:
	bS = m.G1
	if bS != 0 {
		goto ah
	}
	aL = q + 16
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bT&32 != 0 {
		goto ai
	}
	aM = aL
aj:
	aN = u + 16
	aO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if bV&32 != 0 {
		goto ak
	}
	aP = aN
al:
	bX = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ae = aO
	af = aM
	ag = aP
	x = 1
	aQ = base.B2i32(aO != bX)
am:
	bY = m.G1
	if aQ&base.B2i32(bY == 0) != 0 {
		ah = x
		goto e
	}
	bZ = m.G1
	aR = 0
	if base.B2i32(bZ == aR)|base.B2i32(aK == aR) != 0 {
		goto an
	}
	aS = q
ao:
	b2 = m.G1
	if b2 == 0 {
		goto ap
	}
	aT = x
aq:
	ah = aT
e:
	b4 = m.G1
	if b4 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		i = d
		j = c
		k = g
		l = h
		n = p
		o = 0
		goto b
	}
	ai = aU
	goto r
ad:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	q = bF
	u = bG
	aG = bK
	aH = bH
	aI = bI
	aJ = bJ
	goto ae
as:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	aU = 0
	goto f
af:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aK = bR
	goto ag
ah:
	ae = aG
	af = aH
	ag = aI
	x = aJ
	aQ = s
	goto am
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bU
	goto aj
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = bW
	goto al
an:
	m.StepsLeft = b - 1
	b0 = Fn9530(m, q, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto as
	}
	aS = b0
	goto ao
ap:
	if aS == 0 {
		ah = x
		goto e
	}
	m.StepsLeft = b - 1
	b3 = Fn12226(m, af, ag, ae)
	a = m.M
	b = m.StepsLeft
	aT = base.B2i32(b3 != 0)
	goto aq
ar:
	aU = ah
	goto f
s:
	m.StepsLeft = b
	return ai
u:
	m.StepsLeft = b - 1
	ch = Fn4159(m, c, I)
	a = m.M
	b = m.StepsLeft
	aV = 1
	ci = m.G1
	if ci == aV {
		i = I
		j = c
		k = g
		l = h
		n = p
		o = aV
		goto b
	}
	aj = ch
	goto v
w:
	m.StepsLeft = b
	return aj >> 1
y:
	ak = 0
	cl = m.G1
	if cl == 2 {
		goto at
	}
	y = c
	L = J
	al = ak
	am = ak
au:
	cu = m.G1
	if cu == 2 {
		goto av
	}
	N = ak
aw:
	cB = m.G1
	aW = 0
	if base.B2i32(cB == aW)|base.B2i32(N == aW) != 0 {
		goto ax
	}
	r = al
ay:
	cE = m.G1
	if cE != 0 {
		goto az
	}
	O = base.B2i32(r == 2)
aA:
	cF = m.G1
	if cF == 0 {
		goto aB
	}
	an = y
aC:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(N == 1) != 0 {
		goto aD
	}
	ao = an
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	ap = ao
aG:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(N == 2) != 0 {
		goto aH
	}
aI:
	cM = m.G1
	if cM == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cW = m.G1
	if cW == 1 {
		i = J
		j = c
		k = g
		l = h
		n = p
		o = 2
		goto b
	}
	av = au
	goto z
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(K)+4))
	y = cq
	L = ct
	al = cr
	am = cs
	goto au
d:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = at
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	au = 0
	goto c
av:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	N = cA
	goto aw
ax:
	m.StepsLeft = b - 1
	cC = Fn7321(m, y, L)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aq = y
		ar = al
		as = am
		at = 0
		goto d
	}
	r = cC
	goto ay
az:
	O = am
	goto aA
aB:
	if O != 0 {
		ap = y
		goto aG
	}
	aX = 0
	aY = base.B2i32(r&1 == aX)
	if aY != aX {
		an = aY
		goto aC
	}
	au = r >> 1
	goto c
aD:
	m.StepsLeft = b - 1
	cH = Fn7322(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cI = m.G1
	if cI == aZ {
		aq = an
		ar = r
		as = O
		at = aZ
		goto d
	}
	ao = cH
	goto aE
aF:
	au = ao
	goto c
aH:
	m.StepsLeft = b - 1
	Fn4379(m, ap, L, 16850887)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aq = ap
		ar = r
		as = O
		at = 2
		goto d
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return av
C:
	a0 = 12
	cZ = *(*int32)(unsafe.Add(a, uint32(c+a0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z+a0)))
	Q = c0
	A = 1
	B = cZ
	goto D
E:
	m.StepsLeft = b - 1
	c2 = Fn6670(m, Q, B)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = z
		j = c
		k = Q
		l = A
		n = B
		o = 3
		goto b
	}
	R = c2
	goto F
G:
	if R != 0 {
		e = A
		goto a
	}
	a1 = 16
	c5 = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(z+a1)))
	S = c6
	T = c5
	goto H
I:
	m.StepsLeft = b - 1
	c8 = Fn6670(m, S, T)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = S
		j = T
		k = R
		l = A
		n = B
		o = 4
		goto b
	}
	aw = c8
	goto J
K:
	m.StepsLeft = b
	return base.B2i32(aw != 0)
M:
	a5 = 12
	dc = *(*int32)(unsafe.Add(a, uint32(D+a5)))
	dd = *(*int32)(unsafe.Add(a, uint32(C+a5)))
	U = dd
	E = 1
	F = dc
	goto N
O:
	m.StepsLeft = b - 1
	df = Fn6670(m, U, F)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = C
		j = D
		k = U
		l = E
		n = F
		o = 5
		goto b
	}
	V = df
	goto P
Q:
	if V != 0 {
		e = E
		goto a
	}
	a6 = 16
	di = *(*int32)(unsafe.Add(a, uint32(D+a6)))
	dj = *(*int32)(unsafe.Add(a, uint32(C+a6)))
	W = dj
	X = di
	goto R
S:
	m.StepsLeft = b - 1
	dl = Fn6670(m, W, X)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = W
		j = X
		k = V
		l = E
		n = F
		o = 6
		goto b
	}
	ax = dl
	goto T
U:
	m.StepsLeft = b
	return base.B2i32(ax != 0)
W:
	m.StepsLeft = b - 1
	dp = Fn8684(m, Y, ay)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = Y
		j = ay
		k = a7
		l = az
		n = a8
		o = 7
		goto b
	}
	ba = dp
	goto X
Y:
	bb = a9
	goto Z
aa:
	bc = az
	goto ab
ac:
	m.StepsLeft = b
	return e
}
func Fn6877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, at, au int32
	var g, q, r, h, k, D, E, F, G, av, aw, ax, ay, az, aA, aB int32
	var s, aC, aD, H, i, t, aE, aF, u, v, o, f, w, aG, I, aH int32
	var aI, c, aJ, aK, J, K, L, aL, aM, N, O, P, x, y, aN, aO int32
	var Q, aP, R, aQ, l, z, aR, p, A, aS, S, T, U, B, V, W int32
	var C, aT, aU, aV, aW, X, Y, Z, aa, ab, aX, n, ac, ad, ae, af int32
	var aY, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	var ag int64
	j = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	g = l0
	q = l1
	r = l2
	h = l3
	k = l4
	D = j
	E = j
	F = j
	G = j
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	s = j
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	v = D
	o = E
	f = F
	w = G
i:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(s == I) != 0 {
		goto j
	}
	c = v
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = h
	y = o
m:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
	R = g
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 36
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	at = *(*int32)(unsafe.Add(a, uint32(d)+32))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = am
	q = au
	r = an
	h = ao
	k = ap
	D = aq
	E = ar
	F = as
	G = at
	goto e
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 36
	m.StepsLeft = b
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	s = aB
	goto g
h:
	aD = m.G0
	H = 16
	i = aD - H
	m.G0 = i
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i
	if aE&H != 0 {
		goto q
	}
	u = t
r:
	v = u
	o = u + 44
	f = i
	w = t
	goto i
q:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	u = aF
	goto r
j:
	m.StepsLeft = b - 1
	aH = Fn6656(m, o, 36)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		ac = h
		ad = v
		ae = o
		af = 0
		goto c
	}
	c = aH
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = aK + 68
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	ag = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = ag
	*(*int64)(unsafe.Add(a, uint32(c+16))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	L = c + 32
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aM = aL & 192
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aM)
	if h != 0 {
		goto s
	}
	N = c
t:
	if k != 0 {
		goto u
	}
	O = c
v:
	if h != 0 {
		goto w
	}
	P = k
x:
	x = P
	y = N
	goto m
s:
	N = h
	goto t
u:
	O = k
	goto v
w:
	P = O
	goto x
n:
	m.StepsLeft = b - 1
	aO = Fn6851(m, g, f, r, y, x)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aP = m.G1
	if aP == Q {
		ac = x
		ad = c
		ae = y
		af = Q
		goto c
	}
	R = aO
	goto o
p:
	if R == 0 {
		n = w
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l == 0 {
		goto a
	}
	z = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	p = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aR&-2 == 2 {
		goto z
	}
	if p != 0 {
		z = p
		goto y
	}
a:
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aW == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = X
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z == 0 {
		n = Y
		goto b
	}
	aa = q + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = ab
	n = Y
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
z:
	if p != 0 {
		goto B
	}
C:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T&-2 != 2 {
		goto D
	}
	W = T
	C = l
E:
	if W != 2 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if aT != 23 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C+24)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if c != aV {
		goto a
	}
	n = 1
	goto b
B:
	A = p
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if aS&-2 == 2 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if S != 0 {
		A = S
		goto F
	}
	goto C
D:
	U = l
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V&-2 != 2 {
		U = B
		goto G
	}
	W = V
	C = B
	goto E
A:
	n = 2
	goto b
}
func Fn7010(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bq, br, bs, bt, bu, t, bv, bw, bx, by, bz, d, av, aw, ax int32
	var ay, bA, bB, bC, bD, bE, bF, bG, e, bH, bI, az, aA, bJ, i, aB int32
	var bK, aC, A, aD, bL, aE, B, aF, bM, C, bN, W, D, j, u, aG int32
	var bO, k, X, bP, aH, bQ, Y, E, l, F, bR, bS, G, bT, aI, aJ int32
	var bU, bV, bW, bX, bY, H, bZ, b0, b1, b2, Z, I, J, aK, b3, b4 int32
	var b5, b6, b7, b8, b9, aa, ca, cb, aL, v, cc, aM, cd, ce, ab, cf int32
	var ac, cg, ad, ch, ci, aN, cj, aO, aP, ck, cl, cm, cn, co, cp, K int32
	var cq, cr, cs, aQ, ct, aR, ae, f, cu, aS, cv, cw, cx, cy, cz, af int32
	var cA, cB, cC, L, N, aT, cD, cE, cF, cG, cH, cI, cJ, aU, cK, cL int32
	var O, cM, cN, P, cO, aV, cP, cQ, ag, cR, aW, cS, cT, cU, cV, cW int32
	var cX, cY, ah, cZ, c0, c1, aX, aY, c2, w, c3, Q, c4, c5, c6, c7 int32
	var c8, c9, R, da, db, dc, dd, S, ai, aj, ak, de, df, dg, dh, di int32
	var dj, dk, dl, aZ, a0, dm, dn, a1, do, dp, dq, dr, ds, dt, du, T int32
	var dv, dw, dx, a2, dy, al, dz, dA, dB, dC, dD, dE, dF, dG, am, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, a3, dP, dQ, dR, dS, dT, dU, dV, a4 int32
	var dW, dX, dY, dZ, d0, d1, d2, n, an, a5, ao, d3, d4, x, d5, ap int32
	var d6, d7, d8, d9, ea, aq, eb, ec, ed, g, a6, a7, ee, ef, eg, eh int32
	var ei, ej, ek, a8, el, c, a9, ba, bb, bc, y, em, bd, be, ar, en int32
	var bf, bg, eo, bh, bi, ep, as, eq, bj, U, V, er, bk, es, et, bl int32
	var eu, ev, ew, ex, ey, ez, at, eA, eB, eC, eD, eE, eF, bm, eG, bn int32
	var au, bo, bp, eH, eI, eJ, o, p, q, r, s, eK, eL, eM, eN, eO int32
	var eP, z, eQ, eR, eS int32
	var eT int64
	h = 0
	bq = m.G1
	if bq == 2 {
		goto i
	}
	d = l0
	av = h
	aw = h
	ax = h
	ay = h
j:
	bA = m.G1
	if bA == 2 {
		goto k
	}
	e = h
l:
	bH = m.G1
	if bH == 0 {
		goto m
	}
	W = av
	D = aw
	j = ax
	u = ay
	aG = h
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	E = d
	l = W
	F = D
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	G = E
r:
	bT = m.G1
	aI = 0
	if base.B2i32(bT == aI)|base.B2i32(e == aI) != 0 {
		goto s
	}
	aR = j
t:
	ae = G
	f = aR
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	w = F
w:
	c3 = m.G1
	if c3 != 0 {
		goto x
	}
	Q = u + 12
y:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	al = Q
A:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	d2 = m.G1
	if d2 == 0 {
		goto D
	}
	n = al
	an = l
	a5 = w
	ao = f
E:
	d3 = m.G1
	if d3 == 0 {
		goto F
	}
	x = a5
G:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	eE = m.G1
	eF = m.G1
	if eF != 0 {
		goto J
	}
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(n+12))) = uint16(bm)
	eG = *(*int32)(unsafe.Add(a, _consts[79]))
	bn = eG & 20351
	au = bn
	bo = base.B2i32(bn == bm)
K:
	if bo != 0 {
		goto L
	}
	bp = 1
M:
	if bp != 0 {
		goto N
	}
O:
	eJ = m.G1
	if eJ == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
i:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	by = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bv
	av = bz
	aw = by
	ax = bw
	ay = bx
	goto j
b:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = s
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 20
	m.StepsLeft = b
	return
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	e = bG
	goto l
m:
	bI = m.G0
	az = bI - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&1048576 != 0 {
		goto R
	}
	i = 0
S:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aA & -1048577
	bK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if aC != 0 {
		goto T
	}
U:
	aE = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if aE != 0 {
		goto V
	}
W:
	C = *(*int32)(unsafe.Add(a, uint32(i+104)))
	if C != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn5720(m, i, 120)
	a = m.M
	b = m.StepsLeft
	W = C
	D = base.B2i32(aB&-3 == 0)
	j = aB
	u = az
	aG = bK
	goto n
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	i = bJ
	goto S
T:
	A = aC
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	Fn5720(m, A, bL+12)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		A = aD
		goto Z
	}
	goto U
V:
	B = aE
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	bM = *(*int32)(unsafe.Add(a, uint32(B+8)))
	m.StepsLeft = b - 1
	Fn5720(m, B, bM+12)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		B = aF
		goto aa
	}
	goto W
X:
	bN = *(*int32)(unsafe.Add(a, uint32(C+12)))
	m.StepsLeft = b - 1
	Fn5623(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5623(m, C)
	a = m.M
	b = m.StepsLeft
	goto Y
o:
	if D != 0 {
		n = d
		an = W
		a5 = D
		ao = j
		goto E
	}
	k = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if k == 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	if X&31 == 5 {
		Y = k
		goto ab
	}
d:
	if X&8192 != 0 {
		goto ac
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+20)))
	aH = bP
ad:
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	Y = bQ
ab:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Y
	E = base.B2i32(j != 6)
	l = Y
	F = X
	goto p
ac:
	aH = k + 12
	goto ad
q:
	if E != 0 {
		ae = E
		f = j
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, _consts[80]))
	G = bS
	goto r
s:
	aJ = 0
	bU = m.G1
	if bU == 2 {
		goto ae
	}
	Z = G
	I = 16824429
	J = 13
	aK = aJ
af:
	b3 = m.G1
	if b3 == 2 {
		goto ag
	}
	aa = aJ
ah:
	ca = m.G1
	if ca == 0 {
		goto ai
	}
	v = aK
aj:
	cc = m.G1
	aM = 0
	if base.B2i32(cc == aM)|base.B2i32(aa == aM) != 0 {
		goto ak
	}
	ab = I
al:
	cf = m.G1
	if cf == 0 {
		goto am
	}
	ac = ab
an:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aa == 1) != 0 {
		goto ao
	}
	aN = J
ap:
	cj = m.G1
	if cj == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = m.G1
	if ct == 1 {
		o = G
		p = l
		q = F
		r = j
		s = 0
		goto b
	}
	aR = aQ
	goto t
ae:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Z = bZ
	I = b2
	J = b0
	aK = b1
	goto af
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aP
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(K))) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	aQ = 0
	goto e
ag:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aa = b9
	goto ah
ai:
	cb = m.G0
	aL = cb - 16
	m.G0 = aL
	v = aL
	goto aj
ak:
	m.StepsLeft = b - 1
	cd = Fn9410(m, I, J)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aO = I
		aP = 0
		goto f
	}
	ab = cd
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ab
	ac = v + 12
	goto an
ao:
	ad = 1
	m.StepsLeft = b - 1
	ch = Fn7528(m, ad, ac, Z)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == ad {
		aO = ac
		aP = ad
		goto f
	}
	aN = ch
	goto ap
aq:
	m.G0 = v + 16
	aQ = aN
	goto e
v:
	aS = 0
	cv = m.G1
	if cv == 2 {
		goto ar
	}
	L = 20115328
	N = 16891288
	aT = aS
as:
	cD = m.G1
	if cD == 2 {
		goto at
	}
	aU = aS
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	O = aT
aw:
	cM = m.G1
	if cM == 0 {
		goto ax
	}
	P = O
ay:
	cO = m.G1
	aV = 0
	if base.B2i32(cO == aV)|base.B2i32(aU == aV) != 0 {
		goto az
	}
	ag = P
aA:
	cR = m.G1
	if cR == 0 {
		goto aB
	}
aC:
	aW = ag
aD:
	cS = m.G1
	if cS == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = 1
	c2 = m.G1
	if c2 == aY {
		o = ae
		p = l
		q = F
		r = f
		s = aY
		goto b
	}
	w = aX
	goto w
ar:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	cB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	L = cA
	N = cB
	aT = cC
	goto as
aF:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = L
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = P
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aX = 0
	goto g
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aU = cJ
	goto au
av:
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	O = cL
	goto aw
ax:
	if O != 0 {
		aW = O
		goto aD
	}
	m.StepsLeft = b - 1
	cN = Fn12576(m, N)
	a = m.M
	b = m.StepsLeft
	P = cN
	goto ay
az:
	m.StepsLeft = b - 1
	cP = Fn9860(m, N, P)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aF
	}
	ag = cP
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	goto aC
aE:
	aX = aW
	goto g
x:
	Q = ae
	goto y
z:
	c5 = m.G1
	if c5 == 2 {
		goto aG
	}
	S = f
	ai = w
	aj = 1
	ak = Q
aH:
	de = m.G1
	df = m.G1
	if df == 2 {
		goto aI
	}
	aZ = 0
aJ:
	if base.B2i32(de == 0)|base.B2i32(aZ == 0) != 0 {
		goto aK
	}
	a1 = S
aL:
	do = m.G1
	if do == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dy = m.G1
	if dy == 1 {
		o = Q
		p = l
		q = w
		r = f
		s = 2
		goto b
	}
	al = a2
	goto A
aG:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	db = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = da
	ai = db
	aj = dc
	ak = dd
	goto aH
aN:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ak
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	a2 = 0
	goto h
aI:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aZ = dl
	goto aJ
aK:
	a0 = 1
	m.StepsLeft = b - 1
	dm = Fn10770(m, S, ai, aj, ak, a0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == a0 {
		goto aN
	}
	a1 = dm
	goto aL
aM:
	a2 = a1
	goto h
B:
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	am = f
aP:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aQ
	}
	a3 = 0
aR:
	if base.B2i32(dH == 0)|base.B2i32(a3 == 0) != 0 {
		goto aS
	}
aT:
	dQ = m.G1
	if dQ == 0 {
		goto aU
	}
aV:
	d1 = m.G1
	if d1 == 1 {
		o = al
		p = l
		q = w
		r = f
		s = 3
		goto b
	}
	goto C
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	am = dG
	goto aP
aW:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + a4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = am
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + a4
	goto aV
aQ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a3 = dO
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5154(m, am, 6, 10)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aW
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	d4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	x = d4
	goto G
H:
	ap = 0
	d6 = m.G1
	if d6 == 2 {
		goto aX
	}
	g = x
	a6 = ap
	a7 = ap
aY:
	ee = m.G1
	if ee == 2 {
		goto aZ
	}
	a8 = ap
a0:
	el = m.G1
	if el == 0 {
		goto a1
	}
	U = a6
	V = a7
a2:
	er = m.G1
	bk = 0
	if base.B2i32(er == bk)|base.B2i32(a8 == bk) != 0 {
		goto a3
	}
a4:
	et = m.G1
	if et == 0 {
		goto a5
	}
a:
	eD = m.G1
	if eD == 1 {
		o = n
		p = an
		q = x
		r = ao
		s = 4
		goto b
	}
	goto I
aX:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 12
	ea = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aq)))
	ec = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	g = eb
	a6 = ed
	a7 = ec
	goto aY
a6:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(at))) = g
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = U
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	goto a
aZ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	a8 = ek
	goto a0
a1:
	eT = *(*int64)(unsafe.Add(a, uint32(g+16)))
	c = base.I32_wrap_i64(eT)
	if c&1 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 255 < uint32(a9) {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 255 < uint32(ba) {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if 255 < uint32(bb) {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 255 < uint32(bc) {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if y&64 != 0 {
		goto a7
	}
a8:
	bd = c + 24
	be = y & 48
	if be == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 255 < uint32(ar) {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if 127 < uint32(en) {
		goto a
	}
	bf = y & 32
	bg = bb + (a9 + ba) + int32(uint32(y)>>2)&1
	if y&16 != 0 {
		goto a9
	}
	bh = 0
	if bf == bh {
		goto c
	}
	bi = bh
ba:
	ep = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if ep != bg+bi {
		goto a
	}
c:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(g+17))) = as
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(g+16))) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(g+20))) = as
	if be != 0 {
		goto bb
	}
	bj = as
bc:
	U = bj
	V = c
	goto a2
a7:
	em = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if em != bc-1 {
		goto a
	}
	goto a8
a9:
	eo = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if eo != bg+ar {
		goto a
	}
	if bf == 0 {
		goto c
	}
	bi = ar + 1
	goto ba
bb:
	bj = bd
	goto bc
a3:
	m.StepsLeft = b - 1
	Fn6994(m, g, V, U)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto a6
	}
	goto a4
a5:
	if U != 0 {
		goto bd
	}
	bl = 24
be:
	m.StepsLeft = b - 1
	Fn5720(m, V, bl)
	a = m.M
	b = m.StepsLeft
	goto a
bd:
	bl = 40
	goto be
J:
	au = an
	bo = x
	goto K
L:
	bp = eE
	goto M
N:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 5) != 0 {
		goto bf
	}
bg:
	goto O
bf:
	m.StepsLeft = b - 1
	Fn7004(m, n, au)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = n
		p = au
		q = x
		r = ao
		s = 5
		goto b
	}
	goto bg
P:
	m.G0 = u + 16
	goto Q
}
func Fn7233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bJ, bK, bL, bM, bN, j, bO, bP, bQ, bR, k, w, aR, aS, bS int32
	var bT, bU, bV, bW, bX, bY, f, bZ, b0, aT, d, F, b1, al, aU, am int32
	var b2, aV, aW, b3, b4, b5, b6, b7, an, b8, b9, ca, G, ao, ap, cb int32
	var cc, cd, ce, cf, cg, ch, aq, ci, aX, cj, ck, ar, cl, aY, cm, cn int32
	var aZ, a0, co, cp, cq, cr, cs, ct, as, cu, cv, cw, cx, cy, e, cz int32
	var cA, z, H, cB, a1, cC, cD, x, cE, cF, cG, a2, a3, I, J, a4 int32
	var K, A, cH, L, cI, cJ, cK, cL, B, a5, cM, N, cN, cO, cP, cQ int32
	var cR, O, cS, cT, cU, a6, a7, a8, cV, cW, cX, cY, cZ, c0, c1, at int32
	var c2, c3, au, a9, c4, P, Q, av, c5, ba, c6, c7, g, c8, aw, c9 int32
	var da, db, bb, dc, dd, bc, bd, be, de, df, dg, dh, di, dj, R, dk int32
	var dl, dm, bf, dn, ax, do, bg, dp, bh, bi, S, T, U, dq, V, dr int32
	var ds, dt, du, dv, W, dw, dx, dy, bj, bk, bl, dz, dA, dB, dC, dD int32
	var dE, dF, ay, dG, dH, az, bm, dI, X, Y, aA, dJ, bn, dK, dL, h int32
	var dM, aB, dN, dO, dP, bo, dQ, dR, bp, bq, br, dS, dT, dU, dV, dW int32
	var dX, Z, dY, dZ, d0, bs, d1, aC, d2, aa, aD, aE, d3, ab, d4, d5 int32
	var d6, d7, d8, ac, d9, ea, eb, bt, bu, bv, ec, ed, ee, ef, eg, eh int32
	var ei, aF, ej, ek, aG, bw, el, ad, ae, aH, em, bx, en, eo, i, ep int32
	var aI, eq, er, es, by, et, eu, bz, bA, bB, ev, ew, ex, ey, ez, eA int32
	var af, eB, eC, eD, bC, eE, bD, aJ, eF, l, n, o, p, eG, eH, eI int32
	var eJ, eK, eL, q, eM, eN, eO int32
	var aK, eP, eQ, eR, C, y, r, eS, s, eT, c, bE, bF, bG, eU, bH float64
	var eV, aL, ag, eW, D, eX, aM, eY, bI, ah, ai, E, eZ, aN, aO, aP float64
	var aj, e0, aQ, t, u, v float64
	ak = 0
	aK = float64(0)
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	k = l0
	w = l1
	C = aK
	aR = ak
	aS = ak
	y = aK
	r = aK
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	f = ak
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	d = aR
	F = aS
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	am = F
v:
	b2 = m.G1
	aV = 0
	if base.B2i32(b2 == aV)|base.B2i32(f == aV) != 0 {
		goto w
	}
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	e = am
z:
	cz = m.G1
	if cz == 0 {
		goto A
	}
	z = k
	H = w
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	s = C
D:
	cD = m.G1
	if cD != 0 {
		goto E
	}
	x = d + 8
F:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	c = y
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	a4 = z
	K = x
	aL = s
	A = e
	ag = c
J:
	cH = m.G1
	if cH != 0 {
		goto K
	}
	L = d + 12
L:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	D = aL
N:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto O
	}
	B = base.F64_ne(D, float64(0))
P:
	if B != 0 {
		goto Q
	}
	a5 = 1
R:
	if a5 != 0 {
		goto S
	}
	bg = B
T:
	dp = m.G1
	if dp != 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	eY = Fn12496(m, D)
	a = m.M
	b = m.StepsLeft
	bi = bh
	bI = base.F64_add(base.F64_mul(base.F64_convert_i32_u(bh), float64(0.6931471805599453)), eY)
V:
	S = bi
	T = K
	U = A
	ah = ag
	ai = r
	E = bI
e:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	aC = S
X:
	d2 = m.G1
	if d2 == 0 {
		aJ = aC
		goto f
	}
	aa = aC
	aD = T
	aO = E
	aE = U
	aP = ah
	aj = ai
g:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
	bD = aa
Z:
	aJ = bD
f:
	eF = m.G1
	if eF == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 40
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	eP = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eQ = *(*float64)(unsafe.Add(a, uint32(j)+24))
	eR = *(*float64)(unsafe.Add(a, uint32(j)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = bO
	w = bR
	C = eP
	aR = bP
	aS = bQ
	y = eQ
	r = eR
	goto p
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = p
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = v
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 40
	m.StepsLeft = b
	return 0
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	f = bY
	goto r
s:
	b0 = m.G0
	aT = b0 - 16
	m.G0 = aT
	d = aT
	F = base.B2i32(k <= 0)
	goto t
u:
	if F != 0 {
		aU = F
		goto ab
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	switch k - 1 {
	case 0:
		a4 = k
		K = w
		aL = C
		A = al
		ag = y
		goto J
	case 1:
		e = al
		goto z
	default:
		aU = al
	}
ab:
	am = aU
	goto v
w:
	aW = 2
	b3 = m.G1
	if b3 == aW {
		goto ac
	}
	G = k
	ao = 1
	ap = aW
ad:
	cb = m.G1
	if cb == 2 {
		goto ae
	}
	aq = 0
af:
	ci = m.G1
	aX = 0
	if base.B2i32(ci == aX)|base.B2i32(aq == aX) != 0 {
		goto ag
	}
	ar = G
ah:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(aq == 1) != 0 {
		goto ai
	}
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		l = k
		n = w
		t = C
		o = am
		u = y
		v = r
		p = 0
		goto a
	}
	goto x
ac:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(an)+8))
	G = b8
	ao = b9
	ap = ca
	goto ad
h:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = a0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	goto al
ae:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aq = ch
	goto af
ag:
	m.StepsLeft = b - 1
	cj = Fn10703(m, G, ao, ap)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aZ = G
		a0 = 0
		goto h
	}
	ar = cj
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5130(m, ar)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cm = m.G1
	if cm == aY {
		aZ = ar
		a0 = aY
		goto h
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cA = *(*int32)(unsafe.Add(a, uint32(w+4)))
	z = cA
	H = d + 12
	goto B
C:
	m.StepsLeft = b - 1
	eS = Fn7234(m, e, H)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cC = m.G1
	if cC == a1 {
		l = z
		n = H
		t = C
		o = e
		u = y
		v = r
		p = a1
		goto a
	}
	s = eS
	goto D
E:
	x = H
	goto F
G:
	m.StepsLeft = b - 1
	eT = Fn7234(m, z, x)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = z
		n = x
		t = s
		o = e
		u = y
		v = r
		p = 2
		goto a
	}
	c = eT
	goto H
I:
	if base.F64_eq(s, float64(0)) != 0 {
		goto am
	}
	bF = math.Float64frombits(uint64(0x8000000000000000))
	a3 = base.F64_eq(c, float64(0))
	if a3 != 0 {
		aa = a3
		aD = x
		aO = s
		aE = e
		aP = c
		aj = bF
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bG = Fn12499(m, s)
	a = m.M
	b = m.StepsLeft
	if I|J != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	eV = Fn12499(m, c)
	a = m.M
	b = m.StepsLeft
	S = I
	T = J
	U = e
	ah = c
	ai = bF
	E = base.F64_div(bG, eV)
	goto e
am:
	a2 = base.F64_ne(c, float64(0))
	if a2 != 0 {
		goto ao
	}
	bE = math.Float64frombits(uint64(0x7ff8000000000000))
ap:
	aa = a2
	aD = x
	aO = s
	aE = e
	aP = c
	aj = bE
	goto g
ao:
	bE = math.Float64frombits(uint64(0xfff0000000000000))
	goto ap
an:
	m.StepsLeft = b - 1
	eU = Fn12499(m, c)
	a = m.M
	b = m.StepsLeft
	bH = base.F64_convert_i32_u(I)
	S = I
	T = J
	U = e
	ah = c
	ai = bH
	E = base.F64_div(base.F64_add(bG, base.F64_convert_i32_u(J)), base.F64_add(eU, bH))
	goto e
K:
	L = a4
	goto L
M:
	m.StepsLeft = b - 1
	eW = Fn7234(m, A, L)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		l = L
		n = K
		t = aL
		o = A
		u = ag
		v = r
		p = 3
		goto a
	}
	D = eW
	goto N
O:
	B = L
	goto P
Q:
	a5 = cK
	goto R
S:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 4) != 0 {
		goto aq
	}
	ax = B
ar:
	do = m.G1
	if do == 0 {
		aJ = ax
		goto f
	}
	bg = ax
	goto T
aq:
	N = 0
	cN = m.G1
	if cN == 2 {
		goto as
	}
	aM = math.Float64frombits(uint64(0xfff0000000000000))
	a6 = N
	a7 = N
	a8 = N
at:
	cV = m.G1
	if cV == 2 {
		goto au
	}
	at = N
av:
	c2 = m.G1
	if c2 == 0 {
		goto aw
	}
	P = a6
	Q = a7
	av = a8
ax:
	c5 = m.G1
	ba = 0
	if base.B2i32(c5 == ba)|base.B2i32(at == ba) != 0 {
		goto ay
	}
	g = P
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	aw = Q
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
aD:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(at == 1) != 0 {
		goto aE
	}
b:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		l = B
		n = K
		t = D
		o = A
		u = ag
		v = r
		p = 4
		goto a
	}
	ax = bf
	goto ar
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cR)))
	eX = *(*float64)(unsafe.Add(a, uint32(O)))
	cS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aM = eX
	a6 = cU
	a7 = cS
	a8 = cT
	goto at
j:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = be
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*float64)(unsafe.Add(a, uint32(R))) = aM
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = av
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	bf = 0
	goto i
au:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	at = c1
	goto av
aw:
	c3 = m.G0
	au = c3 - 16
	m.G0 = au
	m.StepsLeft = b - 1
	a9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a9
	c4 = *(*int32)(unsafe.Add(a, _consts[81]))
	P = a9
	Q = c4
	av = au
	goto ax
ay:
	m.StepsLeft = b - 1
	c6 = Fn5521(m, P, Q, 4, 20)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bc = P
		bd = Q
		be = 0
		goto j
	}
	g = c6
	goto az
aA:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = aM
	aw = base.B2i32(g == 0)
	goto aB
aC:
	if aw != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if da&8 != 0 {
		goto b
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn10463(m, g)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dc = m.G1
	if dc == bb {
		bc = g
		bd = aw
		be = bb
		goto j
	}
	goto b
aF:
	m.G0 = av + 16
	bf = g
	goto i
U:
	bi = bg
	bI = D
	goto V
W:
	V = 0
	dr = m.G1
	if dr == 2 {
		goto aG
	}
	aN = E
	bj = V
	bk = V
	bl = V
aH:
	dz = m.G1
	if dz == 2 {
		goto aI
	}
	ay = V
aJ:
	dG = m.G1
	if dG == 0 {
		goto aK
	}
	X = bj
	Y = bk
	aA = bl
aL:
	dJ = m.G1
	bn = 0
	if base.B2i32(dJ == bn)|base.B2i32(ay == bn) != 0 {
		goto aM
	}
	h = X
aN:
	dM = m.G1
	if dM == 0 {
		goto aO
	}
	aB = Y
aP:
	dN = m.G1
	if dN == 0 {
		goto aQ
	}
aR:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(ay == 1) != 0 {
		goto aS
	}
c:
	dR = m.G1
	if dR == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		l = S
		n = T
		t = E
		o = U
		u = ah
		v = ai
		p = 5
		goto a
	}
	aC = bs
	goto X
aG:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 20
	dv = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dv)))
	eZ = *(*float64)(unsafe.Add(a, uint32(W)))
	dw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(W)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aN = eZ
	bj = dy
	bk = dw
	bl = dx
	goto aH
l:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = br
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*float64)(unsafe.Add(a, uint32(Z))) = aN
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = aA
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	bs = 0
	goto k
aI:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ay = dF
	goto aJ
aK:
	dH = m.G0
	az = dH - 16
	m.G0 = az
	m.StepsLeft = b - 1
	bm = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bm
	dI = *(*int32)(unsafe.Add(a, _consts[81]))
	X = bm
	Y = dI
	aA = az
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn5521(m, X, Y, 4, 20)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bp = X
		bq = Y
		br = 0
		goto l
	}
	h = dK
	goto aN
aO:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aN
	aB = base.B2i32(h == 0)
	goto aP
aQ:
	if aB != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dO&8 != 0 {
		goto c
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10463(m, h)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dQ = m.G1
	if dQ == bo {
		bp = h
		bq = aB
		br = bo
		goto l
	}
	goto c
aT:
	m.G0 = aA + 16
	bs = h
	goto k
Y:
	ab = 0
	d4 = m.G1
	if d4 == 2 {
		goto aU
	}
	aQ = aj
	bt = ab
	bu = ab
	bv = ab
aV:
	ec = m.G1
	if ec == 2 {
		goto aW
	}
	aF = ab
aX:
	ej = m.G1
	if ej == 0 {
		goto aY
	}
	ad = bt
	ae = bu
	aH = bv
aZ:
	em = m.G1
	bx = 0
	if base.B2i32(em == bx)|base.B2i32(aF == bx) != 0 {
		goto a0
	}
	i = ad
a1:
	ep = m.G1
	if ep == 0 {
		goto a2
	}
	aI = ae
a3:
	eq = m.G1
	if eq == 0 {
		goto a4
	}
a5:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aF == 1) != 0 {
		goto a6
	}
d:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eE = m.G1
	if eE == 1 {
		l = aa
		n = aD
		t = aO
		o = aE
		u = aP
		v = aj
		p = 6
		goto a
	}
	bD = bC
	goto Z
aU:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d8)))
	e0 = *(*float64)(unsafe.Add(a, uint32(ac)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aQ = e0
	bt = eb
	bu = d9
	bv = ea
	goto aV
n:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bB
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*float64)(unsafe.Add(a, uint32(af))) = aQ
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aH
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	bC = 0
	goto m
aW:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aF = ei
	goto aX
aY:
	ek = m.G0
	aG = ek - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bw = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bw
	el = *(*int32)(unsafe.Add(a, _consts[81]))
	ad = bw
	ae = el
	aH = aG
	goto aZ
a0:
	m.StepsLeft = b - 1
	en = Fn5521(m, ad, ae, 4, 20)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bz = ad
		bA = ae
		bB = 0
		goto n
	}
	i = en
	goto a1
a2:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aQ
	aI = base.B2i32(i == 0)
	goto a3
a4:
	if aI != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if er&8 != 0 {
		goto d
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn10463(m, i)
	a = m.M
	b = m.StepsLeft
	by = 1
	et = m.G1
	if et == by {
		bz = i
		bA = aI
		bB = by
		goto n
	}
	goto d
a7:
	m.G0 = aH + 16
	bC = i
	goto m
aa:
	m.G0 = d + 16
	m.StepsLeft = b
	return aJ
}
func Fn8006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bj, bk, bl, bm, bn, e, bo, bp, bq, br, bs, bt, bu, bv, I int32
	var J, ag, ah, ai, aD, aE, aj, bw, bx, by, bz, bA, bB, bC, j, bD int32
	var bE, aF, h, q, bF, aG, bG, bH, bI, bJ, bK, aH, bL, bM, ak, K int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, aI, al, bV, bW, L, bX, aJ, bY int32
	var aK, bZ, b0, b1, b2, b3, b4, aL, b5, b6, b7, aM, b8, am, b9, ca int32
	var an, aN, aO, k, N, r, l, i, cb, s, cc, cd, aP, ce, t, c int32
	var O, cf, ao, ap, aQ, aR, n, aq, cg, ar, ch, ci, cj, ck, cl, aS int32
	var cm, cn, aT, aU, co, cp, cq, cr, cs, ct, cu, aV, cv, cw, aW, cx int32
	var P, Q, cy, cz, aX, R, cA, aY, cB, cC, aZ, as, cD, cE, cF, cG int32
	var cH, cI, cJ, a0, cK, cL, cM, a1, a2, cN, d, cO, cP, a3, cQ, a4 int32
	var o, S, cR, T, cS, cT, U, u, v, cU, cV, cW, V, cX, a5, cY int32
	var a6, a7, W, X, p, Y, a8, cZ, a9, w, x, y, z, Z, c0, c1 int32
	var c2, A, aa, c3, c4, c5, c6, c7, c8, ba, c9, da, at, ab, db, dc int32
	var dd, de, df, dg, dh, di, bb, au, dj, dk, ac, dl, bc, dm, bd, dn int32
	var do, dp, dq, dr, ds, be, dt, du, dv, bf, dw, ad, dx, bg, dy, av int32
	var ae, aw, ax, ay, az, dz, dA, aA, af, dB, dC, dD, aB, dE, dF, bh int32
	var bi, aC, dG, B, C, D, E, F, G, H, dH, dI, dJ, dK, dL, dM int32
	var f, dN, dO, dP int32
	g = 0
	bj = m.G1
	if bj == 2 {
		goto m
	}
	I = l0
	J = l1
	ag = g
	ah = g
	ai = g
	aD = g
	aE = g
	aj = g
n:
	bw = m.G1
	if bw == 2 {
		goto o
	}
	j = g
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	h = aD
	q = aE
r:
	bF = m.G1
	aG = 0
	if base.B2i32(bF == aG)|base.B2i32(j == aG) != 0 {
		goto s
	}
	am = J
t:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto u
	}
	an = base.B2i32(am == 0)
v:
	if an != 0 {
		goto w
	}
	aN = 1
x:
	if aN == 0 {
		aC = q
		goto c
	}
	aO = an
	k = am
	N = ag
	r = ah
	l = ai
	i = aj
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto z
	}
	t = aO
	c = k
	O = N
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	n = O
	aq = r
C:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
	d = aq
E:
	cO = m.G1
	if cO == 0 {
		goto F
	}
	o = l
	S = i
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	U = n
	u = d
	v = S
I:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	V = U
K:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	a6 = V
	a7 = o
M:
	W = a6
	X = u
	p = a7
	Y = v
b:
	if p != 0 {
		goto N
	}
	a8 = c + 16
O:
	cZ = m.G1
	if cZ != 0 {
		goto P
	}
	a9 = a8
Q:
	w = W
	x = X
	y = p
	z = Y
	Z = a9
d:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	A = t
	aa = Z
S:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
	ad = aa
U:
	dx = m.G1
	if ad != 0 {
		goto V
	}
	bg = 1
W:
	if bg == 0 {
		aO = A
		k = ad
		N = w
		r = x
		l = y
		i = z
		goto y
	}
	dy = m.G1
	if dy == 0 {
		aC = q
		goto c
	}
	av = A
	ae = ad
	aw = w
	ax = x
	ay = y
	az = z
e:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	aA = av
	af = ae
Y:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(j == 4) != 0 {
		goto Z
	}
	aB = af
aa:
	dE = m.G1
	if dE == 0 {
		goto ab
	}
	bi = q
ac:
	aC = bi
c:
	dG = m.G1
	if dG == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = bo
	J = bv
	ag = bp
	ah = bq
	ai = br
	aD = bs
	aE = bt
	aj = bu
	goto n
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = H
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 32
	m.StepsLeft = b
	return 0
o:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = bC
	goto p
q:
	bE = m.G0
	aF = bE - 16
	m.G0 = aF
	h = aF
	q = 0
	goto r
s:
	bG = m.G1
	if bG == 2 {
		goto ae
	}
	ak = I
	K = J
af:
	bN = m.G1
	bO = m.G1
	if bO == 2 {
		goto ag
	}
	aI = 0
ah:
	if base.B2i32(bN == 0)|base.B2i32(aI == 0) != 0 {
		goto ai
	}
	L = K
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G1
	if b8 == 1 {
		B = I
		C = J
		D = ag
		E = ah
		F = ai
		G = aj
		H = 0
		goto a
	}
	am = aM
	goto t
ae:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	bM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ak = bL
	K = bM
	goto af
al:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = al
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ak
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	aM = 0
	goto f
ag:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = bU
	goto ah
ai:
	al = 0
	m.StepsLeft = b - 1
	bV = Fn10800(m, ak, K, al, al)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto al
	}
	L = bV
	goto aj
ak:
	if L == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aJ == 0 {
		goto g
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bY&15 != 7 {
		aK = L
		goto am
	}
g:
	aK = 0
am:
	aM = aK
	goto f
u:
	an = I
	goto v
w:
	aN = b9
	goto x
z:
	s = *(*int32)(unsafe.Add(a, uint32(k+8)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch cc&15 - 1 {
	case 0:
		goto an
	default:
		av = s
		ae = k
		aw = N
		ax = r
		ay = l
		az = i
		goto e
	case 4:
	}
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	t = s
	c = aP
	O = base.B2i32(ce&1 == 0)
	goto A
an:
	cd = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cd != 3752 {
		av = s
		ae = k
		aw = N
		ax = r
		ay = l
		az = i
		goto e
	}
	goto ao
B:
	if O == 0 {
		goto ap
	}
	aQ = O
	aR = r
aq:
	w = aQ
	x = aR
	y = l
	z = i
	Z = c + 16
	goto d
ar:
	n = ao
	aq = ap
	goto C
ap:
	ao = c + 96
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		goto ar
	}
	aQ = ao
	aR = ap
	goto aq
D:
	ar = 0
	ch = m.G1
	if ch == 2 {
		goto as
	}
	aT = ar
	aU = ar
at:
	co = m.G1
	if co == 2 {
		goto au
	}
	aV = ar
av:
	cv = m.G1
	if cv == 0 {
		goto aw
	}
	P = aT
	Q = aU
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
	R = P
az:
	cA = m.G1
	aY = 0
	if base.B2i32(cA == aY)|base.B2i32(aV == aY) != 0 {
		goto aA
	}
	aZ = R
aB:
	as = aZ
h:
	cD = m.G1
	if cD == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = 1
	cN = m.G1
	if cN == a2 {
		B = t
		C = c
		D = n
		E = aq
		F = l
		G = i
		H = a2
		goto a
	}
	d = a1
	goto E
as:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aS)))
	cn = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = cm
	aU = cn
	goto at
aD:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = R
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = Q
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	a1 = 0
	goto i
au:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aV = cu
	goto av
aw:
	cw = m.G0
	aW = cw - 16
	m.G0 = aW
	cx = *(*int32)(unsafe.Add(a, _consts[82]))
	P = cx
	Q = aW
	goto ax
ay:
	if P == 0 {
		goto aE
	}
	cz = *(*int32)(unsafe.Add(a, _consts[83]))
	if cz == 0 {
		as = P
		goto h
	}
	m.StepsLeft = b - 1
	aX = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aX
	R = aX
	goto az
aE:
	as = 20100480
	goto h
aA:
	m.StepsLeft = b - 1
	cB = Fn11049(m, R)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aD
	}
	aZ = cB
	goto aB
aC:
	m.G0 = Q + 16
	a1 = as
	goto i
F:
	if d == 0 {
		goto j
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if cP != 0 {
		goto j
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if a3 == 0 {
		w = n
		x = d
		y = a3
		z = i
		Z = c + 16
		goto d
	}
j:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a4 = 0
	o = a4
	S = base.B2i32(cQ&1 == a4)
	goto G
H:
	if S != 0 {
		W = n
		X = d
		p = o
		Y = S
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	cS = base.B2i32(T == 0)
	if T == 0 {
		W = T
		X = d
		p = o
		Y = cS
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	U = T
	u = cT
	v = h + 8
	goto I
J:
	m.StepsLeft = b - 1
	cV = Fn9298(m, U, u, v)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		B = t
		C = c
		D = U
		E = u
		F = o
		G = v
		H = 2
		goto a
	}
	V = cV
	goto K
L:
	a5 = base.B2i32(V == 0)
	if V == 0 {
		W = a5
		X = u
		p = o
		Y = v
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = a5
	a7 = cY
	goto M
N:
	a8 = p
	goto O
P:
	a9 = c
	goto Q
R:
	c1 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(t+32)))
	A = c2
	aa = c1
	goto S
T:
	c4 = m.G1
	if c4 == 2 {
		goto aF
	}
	at = aa
	ab = A
aG:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aH
	}
	bb = 0
aI:
	if base.B2i32(db == 0)|base.B2i32(bb == 0) != 0 {
		goto aJ
	}
	ac = ab
aK:
	dl = m.G1
	if dl == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dw = m.G1
	if dw == 1 {
		B = A
		C = aa
		D = w
		E = x
		F = y
		G = z
		H = 3
		goto a
	}
	ad = bf
	goto U
aF:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	da = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	at = c9
	ab = da
	goto aG
aM:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(be))) = at
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ab
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	bf = 0
	goto k
aH:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bb = di
	goto aI
aJ:
	au = 0
	m.StepsLeft = b - 1
	dj = Fn10800(m, at, ab, au, au)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aM
	}
	ac = dj
	goto aK
aL:
	if ac == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if bc == 0 {
		goto l
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if dm&15 != 7 {
		bd = ac
		goto aN
	}
l:
	bd = 0
aN:
	bf = bd
	goto k
V:
	bg = dx
	goto W
X:
	dA = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	aA = dA
	af = h + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	dC = Fn7978(m, aA, af)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		B = aA
		C = af
		D = aw
		E = ax
		F = ay
		G = az
		H = 4
		goto a
	}
	aB = dC
	goto aa
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aB != dF {
		goto aO
	}
	bh = 0
aP:
	bi = aB ^ bh
	goto ac
aO:
	bh = -1
	goto aP
ad:
	m.G0 = h + 16
	m.StepsLeft = b
	return aC
}
func Fn8637(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, bn, bo, bp, bq, br, h, bs, bt, bu, bv, bw, bx, by, i, b int32
	var aE, s, aF, o, aG, bz, bA, bB, bC, bD, bE, bF, t, bG, bH, aH int32
	var aI, aJ, E, u, p, bI, bJ, aK, bK, v, bL, aa, bM, bN, aL, F int32
	var bO, ab, aM, bP, bQ, ac, aN, bR, bS, ad, aO, bT, bU, aP, G, bV int32
	var ae, af, aQ, bW, aR, aS, ag, aT, aU, ah, ai, bX, aV, bY, bZ, aj int32
	var b0, aW, ak, al, b1, b2, H, b3, aX, b4, b5, d, f, am, q, I int32
	var b6, J, b7, aY, b8, b9, an, ca, j, K, k, r, cb, aZ, cc, cd int32
	var ce, cf, cg, w, ch, ci, cj, ck, cl, ao, ap, aq, x, a0, cm, cn int32
	var co, cp, cq, cr, cs, a1, ct, cu, ar, cv, y, g, cw, as, at, cx int32
	var a2, cy, cz, a3, cA, L, a4, a5, cB, a6, z, cC, cD, cE, cF, cG int32
	var cH, cI, A, cJ, cK, cL, a7, cM, e, cN, B, cO, a8, au, N, cP int32
	var a9, ba, cQ, bb, av, cR, cS, cT, aw, ax, ay, az, C, bc, bd, be int32
	var bf, bg, O, P, Q, R, D, cU, bh, cV, cW, cX, cY, cZ, bi, c0 int32
	var c1, aA, bj, c2, c3, c4, c5, c6, c7, c8, bk, c9, da, aB, db, aC int32
	var aD, dc, bl, dd, de, df, dg, dh, di, dj, dk, bm, dl, dm, dn, do int32
	var dp, S, dq, T, U, V, W, X, Y, Z, dr, ds, dt, du, dv, dw int32
	var l, dx, dy, dz int32
	n = 0
	bn = m.G1
	if bn == 2 {
		goto m
	}
	i = l0
	b = l1
	aE = n
	s = n
	aF = n
	o = n
	aG = n
n:
	bz = m.G1
	if bz == 2 {
		goto o
	}
	t = n
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	E = aE
	u = aF
	p = aG
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	ah = i
	ai = E
t:
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(t == aV) != 0 {
		goto u
	}
	aj = o
v:
	b0 = m.G1
	if b0 == 0 {
		S = aj
		goto c
	}
	aW = ah
	ak = ai
	al = aj
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	H = aW
y:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	d = H
	f = b
	am = ak
	q = u
	I = al
g:
	b6 = m.G1
	if b6 != 0 {
		goto C
	}
	J = base.B2i32(q == 2)
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	j = J
	K = s
	k = q
	r = I
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 2) != 0 {
		goto G
	}
	e = K
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bc = d
	bd = j
	be = e
	bf = k
	bg = r
J:
	O = bc
	P = bd
	Q = be
	R = bf
	D = bg
d:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
L:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	S = D
c:
	dq = m.G1
	if dq == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 28
	br = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bs
	b = by
	aE = bt
	s = bu
	aF = bv
	o = bw
	aG = bx
	goto n
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = Z
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 28
	m.StepsLeft = c
	return 0
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	t = bF
	goto p
q:
	bH = m.G0
	aH = 16
	aI = bH - aH
	m.G0 = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i+aH)))
	E = base.B2i32(aJ == 0)
	u = aJ
	p = aI
	goto r
s:
	if E != 0 {
		aW = i
		ak = E
		al = o
		goto w
	}
	if b&255 != 14 {
		goto O
	}
P:
	v = 0
	bL = m.G0
	aa = bL - 16
	if b == v {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	if bM&31 != 20 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = bN
h:
	aQ = i + 16
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d = i
	f = af
	am = aQ
	q = bW
	I = o
	goto g
f:
	aT = 0
	aU = base.B2i32(b&1 == aT)
	if aU == aT {
		goto Q
	}
	ah = aU
	ai = ag
	goto t
R:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = base.B2i32(aR&31 == 5)
	if aR&31 == 5 {
		d = i
		f = b
		am = aS
		q = u
		I = o
		goto g
	}
	ag = aS
	goto f
O:
	bJ = base.B2i32(b == 0)
	if b == 0 {
		ag = bJ
		goto f
	}
	aK = b & 3
	if aK != 0 {
		ag = aK
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if bK&31 != 20 {
		goto R
	}
	goto P
e:
	if 44799 < uint32(b) {
		goto S
	}
	aL = 8
T:
	F = int32(uint32(b) >> (uint(aL) % 32))
	if F == 0 {
		ae = v
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(bO) <= uint32(F) {
		ae = v
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ab
	aM = ab + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bP&1 == 0 {
		goto U
	}
	ac = aM
V:
	aN = int32(uint32(F) >> 9)
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bR) <= uint32(aN) {
		G = v
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bS+aN<<2)))
	if ad == 0 {
		G = v
		goto j
	}
	aO = ad + 20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if bT&1 == 0 {
		goto W
	}
	aP = aO
X:
	G = aP + F&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	if G == 0 {
		goto Y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ae = bV
i:
	af = ae
	goto h
S:
	aL = 12
	goto T
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	ac = bQ
	goto V
W:
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bU
	goto X
Y:
	af = 0
	goto h
Q:
	S = b >> 1
	goto c
u:
	m.StepsLeft = c - 1
	bY = Fn7322(m, b)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		T = ah
		U = b
		V = ai
		W = s
		X = u
		Y = o
		Z = 0
		goto a
	}
	aj = bY
	goto v
x:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = b2
	goto y
z:
	m.StepsLeft = c - 1
	Fn4959(m, H, 16910744, 0)
	a = m.M
	c = m.StepsLeft
	aX = 1
	b4 = m.G1
	if b4 == aX {
		T = H
		U = b
		V = ak
		W = s
		X = u
		Y = al
		Z = aX
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	J = am
	goto D
E:
	if J != 0 {
		O = d
		P = J
		Q = s
		R = q
		D = I
		goto d
	}
	aY = f + 16
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b8&32 != 0 {
		goto Z
	}
	an = aY
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(f+12)))
	j = an + ca
	K = an
	k = q + 20
	r = p + 12
	goto F
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	an = b9
	goto aa
G:
	aZ = 0
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	ao = k
	ap = K
	aq = j
	x = r
	a0 = aZ
ac:
	cm = m.G1
	if cm == 2 {
		goto ad
	}
	a1 = aZ
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	y = ao
	g = a0
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	as = ap
	at = aq
ai:
	cx = m.G1
	a2 = 0
	if base.B2i32(cx == a2)|base.B2i32(a1 == a2) != 0 {
		goto aj
	}
	a3 = y
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	a6 = a3
am:
	z = a6
b:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cM = m.G1
	if cM == 1 {
		T = d
		U = f
		V = j
		W = K
		X = k
		Y = r
		Z = 2
		goto a
	}
	e = a7
	goto H
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ao = ch
	ap = ci
	aq = cj
	x = ck
	a0 = cl
	goto ac
ao:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	a7 = 0
	goto k
ad:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a1 = cs
	goto ae
af:
	cu = m.G0
	ar = cu - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	y = cv
	g = ar
	goto ag
ah:
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
		as = g + 8
		at = g + 4
		goto ai
	}
	z = -217
	goto b
aj:
	m.StepsLeft = c - 1
	cy = Fn9298(m, y, as, at)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ao
	}
	a3 = cy
	goto ak
al:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L == 0 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	switch a4 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L+20)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	a6 = a4
	goto am
ap:
	z = -217
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 16
	z = 1
	goto b
aq:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	z = a5
	goto b
an:
	m.G0 = g + 16
	a7 = z
	goto k
I:
	if e < 0 {
		O = d
		P = j
		Q = e
		R = k
		D = r
		goto d
	}
	switch e {
	case 0:
		O = d
		P = j
		Q = e
		R = k
		D = r
		goto d
	case 1:
		goto as
	default:
	}
	B = d + 36
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = e
	N = a8 + e<<2 - 4
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cO&8192 != 0 {
		goto au
	}
	a9 = B
av:
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a9+ba<<2)))
	if cQ != -1 {
		aw = B
		ax = B
		ay = au
		az = N
		C = ba
		goto l
	}
	bb = N - 4
	av = au - 1
	if 0 < av {
		au = av
		N = bb
		goto at
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a8+(e-1)<<2)))
	aw = B
	ax = B
	ay = av
	az = bb
	C = cR
l:
	if 0 < C {
		S = C
		goto c
	}
	bc = aw
	bd = ax
	be = ay
	bf = az
	bg = C
	goto J
as:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aw = d
	ax = j
	ay = e
	az = k
	C = cT
	goto l
au:
	cP = *(*int32)(unsafe.Add(a, uint32(d+44)))
	a9 = cP
	goto av
K:
	bh = 0
	cV = m.G1
	if cV == 2 {
		goto aw
	}
	aA = f
	bj = bh
ax:
	c2 = m.G1
	if c2 == 2 {
		goto ay
	}
	bk = bh
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	aC = aA
	aD = bj
aB:
	dc = m.G1
	bl = 0
	if base.B2i32(dc == bl)|base.B2i32(bk == bl) != 0 {
		goto aC
	}
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
aF:
	do = m.G1
	if do == 1 {
		T = O
		U = f
		V = P
		W = Q
		X = R
		Y = D
		Z = 3
		goto a
	}
	goto L
aw:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aA = c0
	bj = c1
	goto ax
aG:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aC
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = aD
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	goto aF
ay:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bk = c8
	goto az
aA:
	da = m.G0
	aB = da - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	db = *(*int32)(unsafe.Add(a, _consts[84]))
	aC = db
	aD = aB
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn4959(m, aC, 16998698, aD)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = p + 16
	m.StepsLeft = c
	return S
}
func Fn8692(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, ar, as, at, au, av, n, aw, ax, ay, az, aA, c, e, T, o int32
	var U, aB, aC, aD, aE, aF, aG, aH, f, aI, aJ, V, y, p, aK, W int32
	var z, A, q, aL, X, aM, Y, aN, aO, aP, Z, I, aQ, aa, ab, B int32
	var r, aR, aS, ac, aT, C, aU, aV, ad, J, s, l, aW, aX, aY, aZ int32
	var ae, af, K, a0, a1, a2, a3, a4, a5, ag, a6, a7, L, D, a8, a9 int32
	var ba, bb, bc, bd, be, N, bf, ah, bg, bh, O, bi, bj, ai, bk, aj int32
	var ak, bl, bm, bn, bo, bp, bq, al, br, bs, bt, bu, bv, am, bw, bx int32
	var by, E, F, bz, bA, bB, bC, t, u, v, bD, bE, bF, P, Q, R int32
	var bG, bH, G, bI, bJ, bK, an, ao, H, ap, bL, bM, aq, b, S, bN int32
	var bO, bP, g, h, i, j, k, bQ, bR, bS, bT, bU, bV, w, bW, bX int32
	var bY int32
	var bZ int64
	_ = bj
	x = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	c = l0
	e = l1
	T = x
	o = x
	U = x
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	f = x
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	y = T
	p = U
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	A = y
	q = o
o:
	aL = m.G1
	if q != 0 {
		goto p
	}
	X = 1
q:
	if X != 0 {
		goto r
	}
	I = A
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	B = I
	r = q
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	C = B
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	s = C
	l = r
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
c:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	K = s
D:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	E = e
	F = K
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
d:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	t = E
	u = F
	v = l
e:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	P = t
	Q = u
	R = v
P:
	bG = m.G1
	if bG == 0 {
		goto Q
	}
	G = c
R:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	an = G
	ao = P
	H = Q
	ap = R
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	S = an
X:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aw
	e = aA
	T = ax
	o = ay
	U = az
	goto i
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = k
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	m.StepsLeft = d
	return 0
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	f = aH
	goto k
l:
	aJ = m.G0
	V = aJ - 16
	m.G0 = V
	y = base.B2i32(c == 0)
	p = V
	goto m
n:
	if y != 0 {
		t = e
		u = y
		v = o
		goto e
	}
	W = c & 3
	if W != 0 {
		t = e
		u = W
		v = o
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		t = e
		u = z
		v = o
		goto e
	}
	A = z
	q = base.B2i32(z&16415 != 16389)
	goto o
p:
	X = aL
	goto q
r:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(f == Y) != 0 {
		goto ab
	}
ac:
	aO = m.G1
	if aO != 0 {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aP
ae:
	I = Z
	goto s
ab:
	m.StepsLeft = d - 1
	Fn9432(m, c)
	a = m.M
	d = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = c
		h = e
		i = A
		j = q
		k = 0
		goto b
	}
	goto ac
ad:
	Z = A
	goto ae
t:
	aa = I & 131072
	if aa != 0 {
		P = e
		Q = aa
		R = q
		goto P
	}
	ab = 20
	B = c + ab
	r = e + ab
	goto u
v:
	m.StepsLeft = d - 1
	aS = Fn8774(m, B, r)
	a = m.M
	d = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		g = c
		h = e
		i = B
		j = r
		k = ac
		goto b
	}
	C = aS
	goto w
x:
	if C != 0 {
		an = c
		ao = e
		H = C
		ap = r
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV | 131072
	ad = 12
	J = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	*(*int32)(unsafe.Add(a, uint32(c+ad))) = J
	s = J
	l = base.B2i32(J == 0)
	goto y
z:
	if l != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	goto A
B:
	m.StepsLeft = d - 1
	Fn5526(m, c, s)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = c
		h = e
		i = s
		j = l
		k = 2
		goto b
	}
	goto c
C:
	ae = 404
	af = c + ae
	bZ = *(*int64)(unsafe.Add(a, uint32(e+ae)))
	*(*int64)(unsafe.Add(a, uint32(af))) = bZ
	K = af
	goto D
E:
	a1 = m.G1
	if a1 == 2 {
		goto af
	}
	L = c
	D = e
ag:
	a8 = m.G1
	if a8 == 2 {
		goto ah
	}
	N = 0
ai:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(N == ah) != 0 {
		goto aj
	}
	O = D
ak:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
f:
	bu = m.G1
	if bu == 1 {
		g = c
		h = e
		i = K
		j = l
		k = 3
		goto b
	}
	goto F
af:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	L = a6
	D = a7
	goto ag
g:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(al))) = L
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	goto f
ah:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	N = be
	goto ai
aj:
	m.StepsLeft = d - 1
	bg = Fn4484(m, D)
	a = m.M
	d = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		aj = D
		ak = 0
		goto g
	}
	O = bg
	goto ak
al:
	m.StepsLeft = d - 1
	bj = Fn4516(m, L, O)
	a = m.M
	d = m.StepsLeft
	ai = 1
	bk = m.G1
	if bk == ai {
		aj = O
		ak = ai
		goto g
	}
	goto f
G:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am | bw&327680
	bx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	by = *(*int32)(unsafe.Add(a, _consts[85]))
	E = base.B2i32(bx != by)
	F = am
	goto H
I:
	if E != 0 {
		goto d
	}
	if F&2048 != 0 {
		goto d
	}
	goto J
K:
	m.StepsLeft = d - 1
	Fn10463(m, c)
	a = m.M
	d = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = c
		h = E
		i = F
		j = l
		k = 4
		goto b
	}
	goto d
L:
	m.G0 = p + 16
	m.StepsLeft = d
	return c
M:
	m.StepsLeft = d - 1
	Fn5100(m, c)
	a = m.M
	d = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = c
		h = t
		i = u
		j = v
		k = 5
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bH
	goto R
S:
	m.StepsLeft = d - 1
	Fn4959(m, G, 16832386, 0)
	a = m.M
	d = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = G
		h = P
		i = Q
		j = R
		k = 6
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bM = *(*int32)(unsafe.Add(a, _consts[86]))
	if 0 <= H {
		goto am
	}
	switch H + 403 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	default:
	case 177:
		goto ar
	case 178:
		goto as
	case 179:
		goto at
	case 180:
		goto au
	case 182:
		goto av
	case 183:
		goto aw
	case 184:
		goto ax
	case 185:
		goto ay
	case 186:
		goto az
	case 187:
		goto aA
	case 188:
		goto aB
	case 189:
		goto aC
	case 191:
		goto aD
	case 192:
		goto aE
	case 193:
		goto aF
	case 194:
		goto aG
	case 195:
		goto aH
	case 197:
		goto aI
	case 198:
		goto aJ
	case 200:
		goto aK
	case 201:
		goto aL
	case 202:
		goto aM
	case 203:
		goto aN
	case 279:
		goto aO
	case 280:
		goto aP
	case 281:
		goto aQ
	case 282:
		goto aR
	case 284:
		goto aS
	case 285:
		goto aT
	case 286:
		goto aU
	case 287:
		goto aV
	case 289:
		goto aW
	case 290:
		goto aX
	case 291:
		goto aY
	case 293:
		goto aZ
	case 294:
		goto a0
	case 295:
		goto a1
	case 297:
		goto a2
	case 298:
		goto a3
	case 299:
		goto a4
	case 300:
		goto a5
	case 301:
		goto a6
	case 303:
		goto a7
	case 373:
		goto a8
	case 382:
		goto a9
	case 387:
		goto ba
	case 388:
		goto bb
	case 389:
		goto bc
	case 390:
		goto bd
	case 391:
		goto be
	case 392:
		goto bf
	case 397:
		goto bg
	case 398:
		goto bh
	case 401:
		goto bi
	case 402:
		aq = 16858618
		goto bj
	}
	aq = 16886592
bj:
	b = aq
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	S = bM
	goto X
am:
	b = 0
	goto a
an:
	b = 16805814
	goto a
ao:
	b = 16842731
	goto a
ap:
	b = 16868089
	goto a
aq:
	b = 16867898
	goto a
aF:
	b = 16902800
	goto a
ar:
	b = 16848884
	goto a
as:
	b = 16855664
	goto a
at:
	b = 16799360
	goto a
au:
	b = 16777279
	goto a
av:
	b = 16844219
	goto a
aw:
	b = 16850393
	goto a
ax:
	b = 16941869
	goto a
ay:
	b = 16890474
	goto a
az:
	b = 16890505
	goto a
aA:
	b = 16941813
	goto a
aB:
	b = 16941845
	goto a
aC:
	b = 16777635
	goto a
aD:
	b = 16868064
	goto a
aE:
	b = 16801926
	goto a
aG:
	b = 16968117
	goto a
aH:
	b = 16878373
	goto a
aI:
	b = 16860963
	goto a
aJ:
	b = 16902883
	goto a
aK:
	b = 16803575
	goto a
aL:
	b = 16884308
	goto a
aM:
	b = 16884276
	goto a
aN:
	b = 16830743
	goto a
aO:
	b = 16838273
	goto a
aP:
	b = 16777244
	goto a
aQ:
	b = 16893313
	goto a
aR:
	b = 16875897
	goto a
aS:
	b = 16838978
	goto a
aT:
	b = 16832604
	goto a
aU:
	b = 16807760
	goto a
aV:
	b = 16807732
	goto a
aW:
	b = 16895757
	goto a
aX:
	b = 16902513
	goto a
aY:
	b = 16803338
	goto a
aZ:
	b = 16885009
	goto a
a0:
	b = 16782899
	goto a
a1:
	b = 16782927
	goto a
a2:
	b = 16849383
	goto a
a3:
	b = 16910558
	goto a
a4:
	b = 16876412
	goto a
a5:
	b = 16803378
	goto a
a6:
	b = 16803321
	goto a
a7:
	b = 16891422
	goto a
a8:
	b = 16791000
	goto a
a9:
	b = 16795936
	goto a
ba:
	b = 16825938
	goto a
bb:
	b = 16825915
	goto a
bc:
	b = 16966818
	goto a
bd:
	b = 16966844
	goto a
be:
	b = 16966779
	goto a
bf:
	b = 16966751
	goto a
bg:
	b = 16966797
	goto a
bh:
	b = 16779170
	goto a
bi:
	b = 16842012
	goto a
Y:
	m.StepsLeft = d - 1
	Fn4959(m, S, 16819720, p)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = S
		h = ao
		i = H
		j = ap
		k = 7
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bo, bp, bq, br, bs, q, bt, bu, bv, bw, bx, by, d, B, at int32
	var au, r, s, bz, bA, bB, bC, bD, bE, bF, e, bG, av, aw, Z, w int32
	var bH, ax, bI, bJ, c, bK, bL, C, bM, bN, ay, bO, D, E, az, bP int32
	var F, aA, aB, aC, aa, ab, ac, bQ, ad, aD, bR, bS, bT, bU, bV, aE int32
	var bW, bX, G, aF, bY, bZ, b0, b1, b2, b3, b4, aG, b5, b6, H, I int32
	var b7, aH, b8, b9, aI, ca, cb, cc, cd, ce, cf, cg, aJ, ch, ci, cj int32
	var aK, aL, ck, ae, cl, aM, af, ag, ah, cm, cn, J, co, cp, cq, ai int32
	var K, L, N, cr, cs, O, ct, cu, cv, f, g, x, t, cw, cx, aN int32
	var aO, cy, aj, cz, cA, cB, cC, cD, ak, cE, cF, cG, y, aP, aQ, cH int32
	var cI, cJ, cK, cL, cM, cN, aR, cO, aS, cP, P, Q, cQ, aT, al, cR int32
	var cS, h, cT, am, aU, cU, aV, aW, cV, cW, cX, cY, cZ, c0, an, c1 int32
	var c2, c3, aX, c4, aY, c5, c6, aZ, R, S, c7, c8, c9, a0, a1, z int32
	var a2, da, a3, db, ao, dc, dd, de, df, dg, ap, dh, di, dj, A, a4 int32
	var a5, dk, dl, dm, dn, do, dp, dq, a6, dr, a7, ds, T, U, dt, a8 int32
	var aq, du, dv, i, dw, ar, a9, dx, ba, bb, dy, dz, dA, dB, dC, dD int32
	var as, dE, dF, dG, bc, dH, bd, V, dI, be, dJ, dK, dL, dM, dN, bf int32
	var dO, dP, W, bg, dQ, dR, dS, dT, dU, dV, dW, bh, dX, dY, X, Y int32
	var dZ, bi, d0, d1, bj, d2, d3, d4, d5, d6, d7, d8, bk, d9, ea, eb int32
	var bl, ec, bm, bn, ed, j, k, l, n, o, p, ee, ef, eg, eh, ei int32
	var ej, u, ek, el, em int32
	v = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	d = l0
	B = l1
	at = v
	au = v
	r = v
	s = v
i:
	bz = m.G1
	if bz == 2 {
		goto j
	}
	e = v
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	Z = at
	w = au
m:
	bH = m.G1
	ax = 0
	if base.B2i32(bH == ax)|base.B2i32(e == ax) != 0 {
		goto n
	}
	c = B
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	C = Z
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	aa = C
	ab = r
	ac = s
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ae = d
u:
	cl = m.G1
	if cl == 0 {
		bn = ae
		goto v
	}
	aM = ae
	af = aa
	ag = ab
	ah = ac
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	J = aM
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	ai = J
	K = af
	L = ag
	N = ah
b:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	O = ai
D:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	f = O
	g = K
	x = L
	t = N
c:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto H
	}
	aN = base.B2i32(1073741823 < uint32(g))
I:
	if cw|aN == 0 {
		goto J
	}
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	aY = g
L:
	c5 = m.G1
	if c5 == 0 {
		goto M
	}
	aZ = x
N:
	R = aY
	S = aZ
O:
	c7 = m.G1
	if c7 != 0 {
		goto P
	}
	if S&8192 != 0 {
		goto Q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	a0 = c9<<2 + f + 36
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+c<<2)))
	z = a1
	a2 = base.B2i32(a1+1073741824 < 0)
S:
	da = m.G1
	if a2|da == 0 {
		goto T
	}
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	bd = z
V:
	V = bd
W:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	bm = V
Y:
	bn = bm
v:
	ed = m.G1
	if ed == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+20))
	by = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bt
	B = by
	at = bu
	au = bv
	r = bw
	s = bx
	goto i
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = p
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 24
	m.StepsLeft = b
	return 0
j:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	e = bF
	goto k
l:
	av = m.G0
	aw = av - 16
	m.G0 = aw
	Z = av
	w = aw
	goto m
n:
	m.StepsLeft = b - 1
	bI = Fn8637(m, d, B)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		j = d
		k = B
		l = Z
		n = r
		o = s
		p = 0
		goto a
	}
	c = bI
	goto o
p:
	bL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	C = base.B2i32(bL == 0)
	goto q
r:
	if C != 0 {
		aM = d
		af = C
		ag = r
		ah = s
		goto w
	}
	bN = base.B2i32(c < 0)
	if c < 0 {
		ai = d
		K = bN
		L = r
		N = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bO = base.B2i32(ay <= c)
	if ay <= c {
		ai = d
		K = bO
		L = r
		N = s
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&8192 == 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+44)))
	F = *(*int32)(unsafe.Add(a, uint32(bP+c<<2)))
	aA = base.B2i32(0 <= F)
	if 0 <= F {
		f = d
		g = F
		x = D
		t = aA
		goto c
	}
	aB = F
	aC = aA
ab:
	aa = aB
	ab = D
	ac = aC
	goto s
aa:
	E = *(*int32)(unsafe.Add(a, uint32(c<<2+d+36)))
	az = base.B2i32(E < 0)
	if E < 0 {
		aB = E
		aC = az
		goto ab
	}
	f = d
	g = E
	x = D
	t = az
	goto c
t:
	ad = 2
	aD = 0
	bR = m.G1
	if bR == ad {
		goto ac
	}
	G = ad
	aF = aD
ad:
	bY = m.G1
	if bY == 2 {
		goto ae
	}
	aG = aD
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
	I = aF
ah:
	b7 = m.G1
	aH = 0
	if base.B2i32(b7 == aH)|base.B2i32(aG == aH) != 0 {
		goto ai
	}
	aI = G
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = 1
	ck = m.G1
	if ck == aL {
		j = d
		k = c
		l = aa
		n = ab
		o = ac
		p = aL
		goto a
	}
	ae = aK
	goto u
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	G = bW
	aF = bX
	goto ad
al:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = I
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	aK = 0
	goto d
ae:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aG = b4
	goto af
ag:
	b6 = m.G0
	H = b6 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	I = H
	goto ah
ai:
	m.StepsLeft = b - 1
	b8 = Fn3889(m, 2, I)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto al
	}
	aI = b8
	goto aj
ak:
	m.G0 = I + 16
	aK = aI
	goto d
x:
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	J = cn
	goto y
z:
	m.StepsLeft = b - 1
	Fn4959(m, J, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = J
		k = c
		l = af
		n = ag
		o = ah
		p = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	cs = *(*int32)(unsafe.Add(a, _consts[84]))
	O = cs
	goto D
E:
	m.StepsLeft = b - 1
	Fn4959(m, O, 16810036, w)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = O
		k = c
		l = K
		n = L
		o = N
		p = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aN = t
	goto I
J:
	aO = 1
	R = g<<(uint(aO)%32) | aO
	S = x
	goto O
K:
	aj = 0
	cz = m.G1
	if cz == 2 {
		goto am
	}
	y = g
	aP = aj
	aQ = aj
an:
	cH = m.G1
	if cH == 2 {
		goto ao
	}
	aR = aj
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	P = aP
	Q = aQ
ar:
	cQ = m.G1
	aT = 0
	if base.B2i32(cQ == aT)|base.B2i32(aR == aT) != 0 {
		goto as
	}
	h = P
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c4 = m.G1
	if c4 == 1 {
		j = f
		k = c
		l = g
		n = x
		o = t
		p = 4
		goto a
	}
	aY = aX
	goto L
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	y = cE
	aP = cF
	aQ = cG
	goto an
av:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = Q
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	aX = 0
	goto e
ao:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aR = cN
	goto ap
aq:
	aS = y >> 31
	cP = *(*int32)(unsafe.Add(a, _consts[17]))
	P = cP
	Q = aS ^ y - aS
	goto ar
as:
	al = 1
	m.StepsLeft = b - 1
	cR = Fn4097(m, P, al, al)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == al {
		goto av
	}
	h = cR
	goto at
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am&16384 != 0 {
		goto aw
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = Q
	aV = am
	aW = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aW
	if y < 0 {
		goto ay
	}
az:
	aX = h
	goto e
aw:
	aU = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	aV = aU
	aW = Q
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(h))) = aV & -8193
	goto az
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = c6
	goto N
P:
	z = f
	a2 = c
	goto S
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	a0 = c8
	goto R
T:
	a3 = 1
	V = z<<(uint(a3)%32) | a3
	goto W
U:
	ao = 0
	dc = m.G1
	if dc == 2 {
		goto aA
	}
	A = z
	a4 = ao
	a5 = ao
aB:
	dk = m.G1
	if dk == 2 {
		goto aC
	}
	a6 = ao
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	T = a4
	U = a5
aF:
	dt = m.G1
	a8 = 0
	if base.B2i32(dt == a8)|base.B2i32(a6 == a8) != 0 {
		goto aG
	}
	i = T
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dH = m.G1
	if dH == 1 {
		j = z
		k = c
		l = R
		n = S
		o = t
		p = 5
		goto a
	}
	bd = bc
	goto V
aA:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	di = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	A = dh
	a4 = di
	a5 = dj
	goto aB
aJ:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = U
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	bc = 0
	goto f
aC:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a6 = dq
	goto aD
aE:
	a7 = A >> 31
	ds = *(*int32)(unsafe.Add(a, _consts[17]))
	T = ds
	U = a7 ^ A - a7
	goto aF
aG:
	aq = 1
	m.StepsLeft = b - 1
	du = Fn4097(m, T, aq, aq)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == aq {
		goto aJ
	}
	i = du
	goto aH
aI:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar&16384 != 0 {
		goto aK
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = U
	ba = ar
	bb = 1
aL:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bb
	if A < 0 {
		goto aM
	}
aN:
	bc = i
	goto f
aK:
	a9 = ar&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	ba = a9
	bb = U
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(i))) = ba & -8193
	goto aN
X:
	be = 0
	dJ = m.G1
	if dJ == 2 {
		goto aO
	}
	W = V
	bg = be
aP:
	dQ = m.G1
	if dQ == 2 {
		goto aQ
	}
	bh = be
aR:
	dX = m.G1
	if dX == 0 {
		goto aS
	}
	Y = bg
aT:
	dZ = m.G1
	bi = 0
	if base.B2i32(dZ == bi)|base.B2i32(bh == bi) != 0 {
		goto aU
	}
	bj = W
aV:
	d2 = m.G1
	if d2 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		j = V
		k = c
		l = R
		n = S
		o = t
		p = 6
		goto a
	}
	bm = bl
	goto Y
aO:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bf)))
	dP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	W = dO
	bg = dP
	goto aP
aX:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = W
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = Y
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	bl = 0
	goto g
aQ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bh = dW
	goto aR
aS:
	dY = m.G0
	X = dY - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = R
	Y = X
	goto aT
aU:
	m.StepsLeft = b - 1
	d0 = Fn3889(m, 2, Y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aX
	}
	bj = d0
	goto aV
aW:
	m.G0 = Y + 16
	bl = bj
	goto g
Z:
	m.G0 = w + 16
	m.StepsLeft = b
	return bn
}
func Fn8877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, ap, aq, s, ar, as, at, au, av, aw, e, h, p, d int32
	var Q, q, ax, ay, az, aA, aB, aC, aD, g, aE, y, aF, aG, z, aH int32
	var Y, aI, aJ, R, aK, A, aL, Z, aM, t, B, aN, aO, aa, aP, w int32
	var aQ, aR, C, aS, aT, aU, S, aV, c, f, ab, ac, D, aW, ad, aX int32
	var E, F, aY, aZ, ae, a0, a1, a2, af, ag, T, a3, ah, G, u, a4 int32
	var ai, a5, H, r, a6, a7, a8, I, a9, ba, bb, J, bc, bd, be, K int32
	var bf, bg, L, x, bh, bi, N, bj, bk, bl, U, bm, O, V, aj, W int32
	var ak, bn, bo, X, bp, bq, br, al, P, bs, i, j, k, l, n, o int32
	var bt, bu, bv, bw, bx, by, v, bz, bA, bB int32
	am = m.G1
	if am == 2 {
		goto d
	}
	e = l0
	h = l1
	p = l2
	d = l3
	Q = l4
	q = l5
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	g = 0
g:
	aE = m.G1
	if aE != 0 {
		goto h
	}
	y = base.B2i32(Q&65536 == 0)
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	z = y
k:
	aH = m.G1
	Y = 0
	if base.B2i32(aH == Y)|base.B2i32(g == Y) != 0 {
		goto l
	}
	R = z
m:
	aK = m.G1
	if aK != 0 {
		goto n
	}
	A = base.B2i32(R != 10)
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	t = A
	B = q
q:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	w = h
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	C = p
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	S = e
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	c = S
	f = w
	ab = C
	ac = t
	D = B
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	E = ab
	F = ac
A:
	aY = m.G1
	if aY|E == 0 {
		goto B
	}
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	af = F
D:
	ag = E
	T = af
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	G = ag
	u = T
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	H = G
	r = D
I:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	I = H
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	J = I
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	K = J
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	L = K
	x = r
b:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	N = L
R:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
	U = c
T:
	bm = m.G1
	if bm == 0 {
		goto U
	}
	O = U
	V = f
	aj = N
	W = u
	ak = x
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
	X = aj
X:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
	al = W
Z:
	P = al
c:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	e = ar
	h = as
	p = at
	d = au
	Q = av
	q = aw
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = o
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = aD
	goto g
h:
	y = Q
	goto i
j:
	if y != 0 {
		O = e
		V = h
		aj = p
		W = y
		ak = q
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+20)))
	z = aG
	goto k
l:
	m.StepsLeft = b - 1
	aI = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, h, d, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		i = e
		j = h
		k = p
		l = z
		n = q
		o = 0
		goto a
	}
	R = aI
	goto m
n:
	A = R
	goto o
p:
	if A != 0 {
		c = e
		f = h
		ab = p
		ac = A
		D = q
		goto y
	}
	Z = 1
	aM = base.B2i32(q == 0)
	if q == 0 {
		P = Z
		goto c
	}
	t = Z
	B = aM
	goto q
r:
	m.StepsLeft = b - 1
	aO = Fn8826(m, e, p, h, d)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		i = e
		j = h
		k = p
		l = t
		n = B
		o = aa
		goto a
	}
	w = aO
	goto s
t:
	if w == 0 {
		P = t
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+20)))
	C = aR
	goto u
v:
	m.StepsLeft = b - 1
	aT = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, w, d, e)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		i = e
		j = w
		k = C
		l = t
		n = B
		o = 2
		goto a
	}
	S = aT
	goto w
x:
	if S != 13 {
		P = t
		goto c
	}
	m.StepsLeft = b
	return 0
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	E = base.B2i32(ad != aX)
	F = ad
	goto A
B:
	aZ = base.B2i32(uint32(f) < uint32(d))
	if uint32(f) < uint32(d) {
		goto ab
	}
	ae = 0
ac:
	ag = aZ
	T = ae
	goto E
ab:
	ae = F
	goto ac
C:
	m.StepsLeft = b - 1
	a1 = Fn8822(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		i = c
		j = f
		k = E
		l = F
		n = D
		o = 3
		goto a
	}
	af = a1
	goto D
F:
	ah = f + T
	G = base.B2i32(uint32(d) <= uint32(ah))
	u = ah
	goto G
H:
	if G != 0 {
		L = G
		x = D
		goto b
	}
	ai = c + 20
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = a5
	r = ai
	goto I
J:
	m.StepsLeft = b - 1
	a7 = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = c
		j = f
		k = H
		l = u
		n = r
		o = 4
		goto a
	}
	I = a7
	goto K
L:
	ba = base.B2i32(I != 13)
	if I != 13 {
		L = ba
		x = r
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	J = bb
	goto M
N:
	m.StepsLeft = b - 1
	bd = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, u, d, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		i = c
		j = f
		k = J
		l = u
		n = r
		o = 5
		goto a
	}
	K = bd
	goto O
P:
	bg = base.B2i32(K != 10)
	if K != 10 {
		L = bg
		x = r
		goto b
	}
	m.StepsLeft = b
	return 1
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = bi
	goto R
S:
	m.StepsLeft = b - 1
	bk = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = c
		j = f
		k = N
		l = u
		n = x
		o = 6
		goto a
	}
	U = bk
	goto T
U:
	m.StepsLeft = b
	return base.B2i32(U != 0)
W:
	bo = *(*int32)(unsafe.Add(a, uint32(O+16)))
	X = bo
	goto X
Y:
	m.StepsLeft = b - 1
	bq = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, d, O)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		i = O
		j = V
		k = X
		l = W
		n = ak
		o = 7
		goto a
	}
	al = bq
	goto Z
aa:
	m.StepsLeft = b
	return P
}
func Fn8983(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aN, aO, aP, aQ, aR, o, aS, aT, aU, aV, aW, H, v, ah, ai int32
	var aj, aX, aY, aZ, a0, a1, a2, a3, d, a4, a5, I, J, K, a6, p int32
	var ak, L, N, w, O, x, c, P, a7, al, am, a8, a9, Q, ba, bb int32
	var an, ao, q, y, r, z, bc, R, bd, be, S, bf, bg, ap, e, A int32
	var bh, aq, bi, bj, l, bk, bl, ar, f, n, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, B, bv, bw, bx, by, bz, bA, bB, T, bC, as, bD, bE int32
	var bF, at, bG, U, bH, au, bI, bJ, bK, bL, bM, av, bN, bO, bP, bQ int32
	var bR, V, bS, aw, bT, ax, bU, C, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var D, b3, b4, b5, b6, b7, b8, b9, W, ca, ay, cb, cc, cd, az, ce int32
	var X, cf, aA, cg, ch, ci, cj, ck, aB, cl, cm, cn, co, cp, Y, cq int32
	var aC, E, cr, s, cs, ct, cu, cv, cw, cx, cy, cz, cA, F, cB, cC int32
	var cD, cE, cF, cG, cH, Z, cI, aD, cJ, cK, cL, aE, cM, aa, cN, aF int32
	var cO, cP, cQ, cR, cS, aG, cT, cU, cV, cW, cX, ab, cY, aH, cZ, aI int32
	var c0, ac, c1, ad, ae, c2, c3, c4, c5, c6, c7, c8, c9, G, da, db int32
	var dc, dd, de, df, dg, af, dh, aJ, di, dj, dk, aK, dl, ag, dm, aL int32
	var dn, do, dp, dq, dr, aM, ds, dt, du, dv, dw, dx, dy, g, h, i int32
	var j, k, dz, dA, dB, dC, dD, dE, t, dF, dG, dH int32
	u = 0
	aN = m.G1
	if aN == 2 {
		goto m
	}
	H = l0
	v = l1
	ah = u
	ai = u
	aj = u
n:
	aX = m.G1
	if aX == 2 {
		goto o
	}
	d = u
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	w = H
	O = v
	x = ah
	c = ai
	P = aj
r:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(d == al) != 0 {
		goto s
	}
	Q = w
t:
	ba = m.G1
	if ba == 0 {
		goto u
	}
	q = Q
	y = O
	r = x
	z = P
v:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	S = z
x:
	bf = m.G1
	if bf == 0 {
		goto y
	}
	e = y
	A = S
z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	l = A
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	f = q
	n = r
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	aw = n
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	C = aw
I:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	aC = C
K:
	E = aC
c:
	cr = m.G1
	if cr != 0 {
		goto L
	}
	s = base.B2i32((f|e)&1 == 0)
M:
	cs = m.G1
	if cs == 0 {
		goto N
	}
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	aH = s
P:
	cZ = m.G1
	if cZ == 0 {
		goto Q
	}
	ae = aH
R:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
b:
	dy = m.G1
	if dy == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
m:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	H = aS
	v = aW
	ah = aT
	ai = aU
	aj = aV
	goto n
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = k
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	m.StepsLeft = b
	return
o:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	d = a3
	goto p
q:
	a5 = m.G0
	I = a5 - 160
	m.G0 = I
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = base.B2i32(K < J)
	if K < J {
		L = v
		N = a6
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = base.B2i32(p == 0)
	if p == 0 {
		L = p
		N = ak
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = p
	*(*int32)(unsafe.Add(a, _consts[88])) = K
	L = p
	N = ak
h:
	w = I + 8
	O = L
	x = J
	c = I
	P = N
	goto r
s:
	am = 0
	m.StepsLeft = b - 1
	a8 = Fn12327(m, am, w)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		g = w
		h = O
		i = x
		j = P
		k = am
		goto a
	}
	Q = a8
	goto t
u:
	if Q == -1 {
		goto V
	}
	an = x
W:
	ao = 0
	q = ao
	y = ao
	r = an
	z = c + 8
	goto v
V:
	bb = *(*int32)(unsafe.Add(a, _consts[89]))
	an = base.B2i32(bb == 8)
	goto W
w:
	R = 1
	m.StepsLeft = b - 1
	bd = Fn12327(m, R, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == R {
		g = q
		h = y
		i = r
		j = z
		k = R
		goto a
	}
	S = bd
	goto x
y:
	if S == -1 {
		goto X
	}
	ap = y
Y:
	e = ap
	A = c + 8
	goto z
X:
	bg = *(*int32)(unsafe.Add(a, _consts[89]))
	ap = base.B2i32(bg == 8)
	goto Y
A:
	aq = 2
	m.StepsLeft = b - 1
	bi = Fn12327(m, aq, A)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		g = q
		h = e
		i = r
		j = A
		k = aq
		goto a
	}
	l = bi
	goto B
C:
	if l == -1 {
		goto Z
	}
	ar = q
aa:
	f = ar
	n = base.B2i32(r == 0)
	goto D
Z:
	bl = *(*int32)(unsafe.Add(a, _consts[89]))
	ar = base.B2i32(bl == 8)
	goto aa
E:
	if n != 0 {
		E = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 58
	E = -1
	goto c
F:
	bo = m.G1
	if bo == 2 {
		goto ab
	}
	B = n
ac:
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	T = 0
ae:
	bC = m.G1
	as = 0
	if base.B2i32(bC == as)|base.B2i32(T == as) != 0 {
		goto af
	}
ag:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(T == 1) != 0 {
		goto ah
	}
	U = B
ai:
	bH = m.G1
	if bH == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		g = f
		h = e
		i = n
		j = l
		k = 3
		goto a
	}
	aw = V
	goto G
ab:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	B = bu
	goto ac
i:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = au
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + av
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = B
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + av
	V = 0
	goto d
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	T = bB
	goto ae
af:
	m.StepsLeft = b - 1
	Fn12429(m)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		au = 0
		goto i
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	bF = Fn12353(m, B)
	a = m.M
	b = m.StepsLeft
	at = 1
	bG = m.G1
	if bG == at {
		au = at
		goto i
	}
	U = bF
	goto ai
aj:
	if U != 0 {
		*(*int32)(unsafe.Add(a, _consts[89])) = U
		V = -1
		goto d
	}
	V = 0
	goto d
H:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if ax == 0 {
		E = ax
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 58
	bU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	C = bU
	goto I
J:
	bW = m.G1
	if bW == 2 {
		goto ak
	}
	D = C
al:
	b3 = m.G1
	if b3 == 2 {
		goto am
	}
	W = 0
an:
	ca = m.G1
	ay = 0
	if base.B2i32(ca == ay)|base.B2i32(W == ay) != 0 {
		goto ao
	}
ap:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	X = D
ar:
	cf = m.G1
	if cf == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		g = f
		h = e
		i = C
		j = l
		k = 4
		goto a
	}
	aC = Y
	goto K
ak:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	D = b2
	goto al
j:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aA
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aB
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = D
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aB
	Y = 0
	goto e
am:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	W = b9
	goto an
ao:
	m.StepsLeft = b - 1
	Fn12429(m)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aA = 0
		goto j
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cd = Fn12353(m, D)
	a = m.M
	b = m.StepsLeft
	az = 1
	ce = m.G1
	if ce == az {
		aA = az
		goto j
	}
	X = cd
	goto ar
as:
	if X != 0 {
		*(*int32)(unsafe.Add(a, _consts[89])) = X
		Y = -1
		goto e
	}
	Y = 0
	goto e
L:
	s = E
	goto M
N:
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 58
	goto b
O:
	cu = m.G1
	if cu == 2 {
		goto at
	}
	F = s
au:
	cB = m.G1
	if cB == 2 {
		goto av
	}
	Z = 0
aw:
	cI = m.G1
	aD = 0
	if base.B2i32(cI == aD)|base.B2i32(Z == aD) != 0 {
		goto ax
	}
ay:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(Z == 1) != 0 {
		goto az
	}
	aa = F
aA:
	cN = m.G1
	if cN == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cY = m.G1
	if cY == 1 {
		g = f
		h = e
		i = s
		j = l
		k = 5
		goto a
	}
	aH = ab
	goto P
at:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	F = cA
	goto au
k:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aF
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + aG
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = F
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aG
	ab = 0
	goto f
av:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	Z = cH
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn12429(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aF = 0
		goto k
	}
	goto ay
az:
	m.StepsLeft = b - 1
	cL = Fn12353(m, F)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cM = m.G1
	if cM == aE {
		aF = aE
		goto k
	}
	aa = cL
	goto aA
aB:
	if aa != 0 {
		*(*int32)(unsafe.Add(a, _consts[89])) = aa
		ab = -1
		goto f
	}
	ab = 0
	goto f
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if e&base.B2i32(aI != 1) != 0 {
		goto aC
	}
	ac = aI
aD:
	if f&base.B2i32(ac != 2) != 0 {
		goto aE
	}
	ad = ac
aF:
	if 4294967293 < uint32(ad-3) {
		goto b
	}
	ae = ad
	goto R
aC:
	*(*int32)(unsafe.Add(a, _consts[89])) = 58
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ac = c0
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[89])) = 58
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ad = c1
	goto aF
S:
	c3 = m.G1
	if c3 == 2 {
		goto aG
	}
	G = ae
aH:
	da = m.G1
	if da == 2 {
		goto aI
	}
	af = 0
aJ:
	dh = m.G1
	aJ = 0
	if base.B2i32(dh == aJ)|base.B2i32(af == aJ) != 0 {
		goto aK
	}
aL:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(af == 1) != 0 {
		goto aM
	}
	ag = G
aN:
	dm = m.G1
	if dm == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		g = f
		h = e
		i = ae
		j = l
		k = 6
		goto a
	}
	goto b
aG:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	G = c9
	goto aH
l:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aL
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aM
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = G
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + aM
	goto g
aI:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	af = dg
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn12429(m)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aL = 0
		goto l
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	dk = Fn12353(m, G)
	a = m.M
	b = m.StepsLeft
	aK = 1
	dl = m.G1
	if dl == aK {
		aL = aK
		goto l
	}
	ag = dk
	goto aN
aO:
	if ag == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = ag
	goto g
T:
	m.G0 = c + 160
	goto U
}
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var c, R, d, S, w, au, av, T, x, bm, bn, bo, bp, bq, br, bs int32
	var k, bt, aw, U, V, B, bu, ax, y, bv, bw, bx, by, bz, C, bA int32
	var bB, bC, bD, bE, W, X, D, ay, az, bF, bG, bH, bI, bJ, bK, bL int32
	var Y, bM, bN, Z, aA, bO, aa, aB, J, bP, bQ, K, bR, aC, aD, bS int32
	var bT, ab, bU, bV, bW, bX, ac, bY, bZ, aE, b0, aF, b1, aG, aH, aI int32
	var b2, b3, b4, b5, b6, b7, E, b8, b9, ca, aJ, cb, g, cc, z, cd int32
	var ce, aK, aL, ad, h, i, cf, L, ae, af, cg, aM, ch, ci, ag, cj int32
	var aN, ck, aO, e, cl, aP, cm, cn, co, cp, cq, aQ, cr, cs, N, aR int32
	var ct, ah, cu, cv, cw, cx, cy, cz, cA, cB, aS, cC, cD, ai, cE, aT int32
	var cF, cG, aj, cH, cI, cJ, cK, cL, cM, aU, cN, cO, cP, aV, cQ, l int32
	var cR, cS, cT, cU, aW, cV, cW, cX, cY, cZ, aX, c0, c1, n, aY, c2 int32
	var c3, c4, c5, c6, c7, c8, aZ, c9, da, ak, db, dc, al, dd, a0, a1 int32
	var de, df, a2, a3, dg, dh, di, dj, dk, dl, dm, a4, dn, do, dp, a5 int32
	var dq, am, dr, a6, a7, ds, O, P, Q, dt, du, dv, an, dw, A, F int32
	var G, H, I, dx, dy, dz, ao, ap, aq, ar, as, dA, dB, at, dC, dD int32
	var dE, o, p, q, r, s, t, u, dF, dG, dH, dI, dJ, dK, j, dL int32
	var dM, dN int32
	v = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	c = l0
	R = l1
	d = l2
	S = l3
	w = v
	au = v
	av = v
	T = v
	x = v
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	k = v
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	V = au
	B = av
n:
	bu = m.G1
	ax = 0
	if base.B2i32(bu == ax)|base.B2i32(k == ax) != 0 {
		goto o
	}
	g = T
p:
	cc = m.G1
	if cc != 0 {
		goto q
	}
	z = base.B2i32(c == 0)
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	ad = w
	h = z
	i = x
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	af = ad
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	ag = af
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	e = c
B:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	l = ag
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	am = d
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	O = e
	P = am
	Q = l
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	an = O
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	A = an
	F = P
	G = Q
	H = h
	I = i
b:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(k == 5) != 0 {
		goto N
	}
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	ao = A
	ap = F
	aq = G
	ar = H
	as = I
c:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
	at = ao
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 6) != 0 {
		goto S
	}
T:
	dE = m.G1
	if dE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bd
	R = bl
	d = be
	S = bf
	w = bg
	au = bh
	av = bi
	T = bj
	x = bk
	goto j
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = u
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 36
	m.StepsLeft = b
	return 0
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	k = bs
	goto l
m:
	aw = m.G0
	U = aw - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = c
	V = aw
	B = U
	goto n
o:
	y = 0
	bv = m.G1
	if bv == 2 {
		goto V
	}
	W = y
	X = y
	D = 19472284
	ay = y
	az = y
W:
	bF = m.G1
	if bF == 2 {
		goto X
	}
	Y = y
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	aa = ay
	aB = y
	J = az
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	K = W
ac:
	bR = m.G1
	aC = 0
	if base.B2i32(bR == aC)|base.B2i32(Y == aC) != 0 {
		goto ad
	}
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	ab = K
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	ac = J
ai:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(Y == 1) != 0 {
		goto aj
	}
	aF = D
ak:
	b1 = m.G1
	if b1 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		o = c
		p = d
		q = w
		r = V
		s = T
		t = x
		u = 0
		goto a
	}
	g = aJ
	goto p
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	W = bA
	X = bB
	D = bC
	ay = bE
	az = bD
	goto W
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aI
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aa
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	aJ = 0
	goto d
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	Y = bL
	goto Y
Z:
	bN = m.G0
	Z = bN - 16
	m.G0 = Z
	m.StepsLeft = b - 1
	aA = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aA
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D+60))))
	aa = Z
	aB = base.B2i32(bO&2 == 0)
	J = aA
	goto aa
ab:
	if aB != 0 {
		ab = W
		goto ag
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bQ
	goto ac
ad:
	aD = 0
	m.StepsLeft = b - 1
	Fn4959(m, K, 16910768, aD)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aG = K
		aH = J
		aI = aD
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(J+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+328)))
	ac = bX
	goto ai
aj:
	m.StepsLeft = b - 1
	bZ = Fn5530(m, ac, ab, 0, X, D, 24)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b0 = m.G1
	if b0 == aE {
		aG = ab
		aH = ac
		aI = aE
		goto e
	}
	aF = bZ
	goto ak
al:
	m.G0 = aa + 16
	aJ = aF
	goto d
q:
	z = V
	goto r
s:
	if z != 0 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	if c&3 != 0 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce&31 != 12 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	ad = aL
	h = aL
	i = aK
	goto t
u:
	L = ad
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 19472220 {
		ag = L
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ae != 0 {
		L = ae
		goto am
	}
	af = ae
	goto v
w:
	m.StepsLeft = b - 1
	Fn4999(m, h, 19472220)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		o = c
		p = d
		q = af
		r = h
		s = g
		t = i
		u = aM
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aN = c + 20
	if i&1 != 0 {
		goto an
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = ck
ao:
	e = aO
	goto B
an:
	aO = aN
	goto ao
C:
	aP = 0
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	N = d
	aR = aP
aq:
	ct = m.G1
	if ct != 0 {
		goto ar
	}
	ah = 0
as:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto at
	}
	aS = aP
au:
	if base.B2i32(cu == 0)|base.B2i32(aS == 0) != 0 {
		goto av
	}
	ai = N
aw:
	cE = m.G1
	if cE == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G1
	if cQ == 1 {
		o = e
		p = d
		q = ag
		r = h
		s = g
		t = i
		u = 2
		goto a
	}
	l = aV
	goto D
ay:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = N
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ah
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	aV = 0
	goto f
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	N = cr
	aR = cs
	goto aq
ar:
	ah = aR
	goto as
at:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aS = cB
	goto au
av:
	m.StepsLeft = b - 1
	cC = Fn4484(m, N)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ay
	}
	ai = cC
	goto aw
ax:
	if ai < 0 {
		aj = ah
		goto g
	}
	aT = ai & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[23]))
	if cF <= aT {
		aj = 0
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[24])))
	aj = cG
g:
	aV = aj
	goto f
E:
	cS = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cS != 1 {
		ao = e
		ap = d
		aq = l
		ar = h
		as = i
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l+71))))
	if cT&1 != 0 {
		ao = e
		ap = d
		aq = l
		ar = h
		as = i
		goto c
	}
	goto F
G:
	aW = 0
	cV = m.G1
	if cV == 2 {
		goto az
	}
	n = d
	aY = aW
aA:
	c2 = m.G1
	if c2 == 2 {
		goto aB
	}
	aZ = aW
aC:
	c9 = m.G1
	if c9 == 0 {
		goto aD
	}
	ak = aY
aE:
	db = m.G1
	if db == 0 {
		goto aF
	}
	al = ak
aG:
	dd = m.G1
	a0 = 0
	if base.B2i32(dd == a0)|base.B2i32(aZ == a0) != 0 {
		goto aH
	}
	a2 = n
aI:
	a3 = a2
aJ:
	dg = m.G1
	if dg == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = m.G1
	if dq == 1 {
		o = e
		p = d
		q = l
		r = h
		s = g
		t = i
		u = 3
		goto a
	}
	am = a5
	goto H
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	n = c0
	aY = c1
	goto aA
aL:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = n
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = al
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	a5 = 0
	goto h
aB:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aZ = c8
	goto aC
aD:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.B2i32(da&18432 == 2048)
	goto aE
aF:
	if ak != 0 {
		a3 = n
		goto aJ
	}
	m.StepsLeft = b - 1
	dc = Fn7494(m, n)
	a = m.M
	b = m.StepsLeft
	al = dc
	goto aG
aH:
	a1 = 1
	m.StepsLeft = b - 1
	de = Fn9395(m, al, n, a1)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == a1 {
		goto aL
	}
	a2 = de
	goto aI
aK:
	a5 = a3
	goto h
I:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a6
	a7 = e + 8
	*(*int32)(unsafe.Add(a, uint32(a7))) = am
	*(*int32)(unsafe.Add(a, uint32(e+4))) = a6
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	O = ds
	P = g + 20
	Q = a7
	goto J
K:
	m.StepsLeft = b - 1
	du = Fn9011(m, O, 4232, R, Q, S)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		o = O
		p = P
		q = Q
		r = h
		s = g
		t = i
		u = 4
		goto a
	}
	an = du
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	m.G0 = B + 16
	m.StepsLeft = b
	return g
N:
	m.StepsLeft = b - 1
	Fn5000(m, A, 16828291)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = A
		p = F
		q = G
		r = H
		s = g
		t = I
		u = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	at = dB
	goto R
S:
	m.StepsLeft = b - 1
	Fn4959(m, at, 16862781, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		o = at
		p = ap
		q = aq
		r = ar
		s = g
		t = as
		u = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bl, bm, bn, bo, bp, k, bq, br, bs, bt, bu, bv, bw, g, h int32
	var N, ac, ad, ae, l, bx, by, bz, bA, bB, bC, bD, j, bE, aB, af int32
	var bF, bG, bH, bI, bJ, F, bK, bL, bM, bN, bO, ag, ah, O, aC, aD int32
	var bP, bQ, bR, bS, bT, bU, bV, aE, bW, bX, ai, aF, bY, bZ, b0, aj int32
	var ak, b1, aG, b2, b3, aH, b4, b5, b6, b7, b8, b9, ca, G, cb, cc int32
	var cd, aI, ce, e, cf, al, cg, aJ, ch, aK, P, A, i, ci, cj, aL int32
	var ck, aM, cl, B, cm, cn, aN, aO, am, H, I, co, Q, an, ao, cp int32
	var cq, cr, aP, cs, ct, aQ, R, n, cu, C, D, o, aR, aS, cv, cw int32
	var cx, c, S, cy, aT, J, T, cz, aU, ap, cA, aV, aq, aW, cB, cC int32
	var aX, cD, ar, as, cE, aY, cF, cG, cH, cI, cJ, cK, cL, d, cM, cN int32
	var cO, cP, cQ, cR, cS, at, cT, aZ, U, cU, cV, a0, a1, au, K, a2 int32
	var cW, a3, av, a4, cX, a5, cY, cZ, c0, a6, c1, c2, aw, c3, p, c4 int32
	var c5, a7, c6, a8, c7, a9, ba, c8, c9, da, db, dc, bb, dd, de, df int32
	var dg, dh, ax, di, bc, f, q, dj, dk, dl, V, dm, dn, ay, az, do int32
	var dp, L, dq, bd, aA, be, bf, bg, bh, bi, bj, bk, dr, W, X, Y int32
	var Z, aa, ab, ds, dt, du, r, s, t, u, v, w, x, y, dv, dw int32
	var dx, dy, dz, dA, z, dB, dC, dD int32
	E = 0
	bl = m.G1
	if bl == 2 {
		goto n
	}
	g = l0
	h = l1
	N = l2
	ac = E
	ad = E
	ae = E
	l = E
o:
	bx = m.G1
	if bx == 2 {
		goto p
	}
	j = E
q:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(j == aB) != 0 {
		goto r
	}
	e = ad
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	P = N
	A = ac
	i = ae
u:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	aM = P
w:
	cl = m.G1
	if cl != 0 {
		goto x
	}
	B = base.B2i32(e == 0)
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	am = B
	H = A
	I = l
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	ao = am
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	aP = ao
G:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	R = aP
	n = i
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	C = I
K:
	D = g
	o = h
	aR = R
	aS = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto M
	}
	c = aR
	S = aS
N:
	cy = m.G1
	if cy == 0 {
		goto O
	}
	as = S
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	bc = c
R:
	f = bc
	q = as
b:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
	V = q
T:
	dm = m.G1
	if dm == 0 {
		goto U
	}
	az = V
V:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	L = az
f:
	dq = m.G1
	if dq == 0 {
		goto Y
	}
	be = D
	bf = o
Z:
	bg = be
	bh = bf
	bi = f
	bj = L
	bk = C
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
	W = bg
	X = bh
	Y = bi
	Z = bj
	aa = n
	ab = bk
g:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	du = m.G1
	if du == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = bq
	h = bw
	N = br
	ac = bs
	ad = bt
	ae = bu
	l = bv
	goto o
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = y
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = x
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 28
	m.StepsLeft = b
	return 0
p:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = bD
	goto q
r:
	af = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	ag = N
	ah = 24
	O = 19472476
	aC = af
	aD = af
ag:
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	aE = af
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	aj = aC
	ak = aD
ak:
	b1 = m.G1
	aG = 0
	if base.B2i32(b1 == aG)|base.B2i32(aE == aG) != 0 {
		goto al
	}
	aH = O
am:
	b4 = m.G1
	if b4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = m.G1
	if ce == 1 {
		r = g
		s = h
		t = N
		u = ac
		v = ad
		w = ae
		x = l
		y = 0
		goto a
	}
	e = aI
	goto s
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ag = bK
	ah = bL
	O = bM
	aC = bO
	aD = bN
	goto ag
ao:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aj
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aI = 0
	goto k
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aE = bV
	goto ai
aj:
	bX = m.G0
	ai = bX - 16
	m.G0 = ai
	m.StepsLeft = b - 1
	aF = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aF
	bY = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+328)))
	aj = b0
	ak = ai
	goto ak
al:
	m.StepsLeft = b - 1
	b2 = Fn5533(m, aj, ag, ah, O)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ao
	}
	aH = b2
	goto am
an:
	m.G0 = ak + 16
	aI = aH
	goto k
t:
	al = e + 20
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	aJ = cg & 1
	if aJ != 0 {
		goto ap
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	aK = ch
aq:
	P = aK
	A = aJ
	i = al
	goto u
ap:
	aK = al
	goto aq
v:
	m.StepsLeft = b - 1
	cj = Fn9337(m, P, 19472548, g)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ck = m.G1
	if ck == aL {
		r = g
		s = h
		t = P
		u = A
		v = e
		w = i
		x = l
		y = aL
		goto a
	}
	aM = cj
	goto w
x:
	B = aM
	goto y
z:
	if B != 0 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	if e&3 != 0 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn&31 != 12 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aO = aN & -2
	am = aO
	H = aO
	I = aN
	goto A
B:
	Q = am
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 19472476 {
		aP = Q
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto ar
	}
	ao = an
	goto C
D:
	m.StepsLeft = b - 1
	Fn4999(m, H, 19472476)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		r = g
		s = h
		t = ao
		u = H
		v = e
		w = i
		x = I
		y = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if I&1 == 0 {
		goto as
	}
	aQ = i
at:
	R = base.B2i32(g <= 0)
	n = aQ
	goto I
as:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = ct
	goto at
J:
	if R != 0 {
		bg = g
		bh = h
		bi = R
		bj = H
		bk = I
		goto aa
	}
	C = n + 8
	goto K
M:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	c = cx
	S = base.B2i32(cw == 19472540)
	goto N
O:
	if S != 0 {
		f = c
		q = S
		goto b
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	J = c + 4
c:
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if T == 0 {
		goto au
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cz&8220 != 0 {
		goto av
	}
	aV = T
aw:
	aq = aV
ax:
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	cB = base.B2i32(aq != aW)
	if aq != aW {
		f = c
		q = cB
		goto b
	}
	cC = base.B2i32(c == 0)
	if c == 0 {
		f = c
		q = cC
		goto b
	}
	aX = c & 3
	if aX != 0 {
		f = c
		q = aX
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ar = cD & 8
	if ar != 0 {
		f = c
		q = ar
		goto b
	}
	as = ar
	goto P
l:
	switch c {
	case 0:
		J = 20116356
		goto c
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if c&1 != 0 {
		goto aA
	}
	aT = 20117852
aB:
	J = aT
	goto c
az:
	J = 20116352
	goto c
ay:
	J = 20116348
	goto c
aA:
	aT = 20116284
	goto aB
au:
	aq = 0
	goto ax
av:
	aU = T
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if cA&8220 != 0 {
		aU = ap
		goto aC
	}
	aV = ap
	goto aw
Q:
	aY = 0
	cF = m.G1
	if cF == 2 {
		goto aD
	}
	d = c
aE:
	cM = m.G1
	if cM == 2 {
		goto aF
	}
	at = aY
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	U = aY
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
aK:
	c0 = m.G1
	a6 = 0
	if base.B2i32(c0 == a6)|base.B2i32(at == a6) != 0 {
		goto aL
	}
	aw = d
aM:
	c3 = m.G1
	if c3 == 0 {
		goto aN
	}
	p = aw
d:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(at == 1) != 0 {
		goto aO
	}
	a8 = p
aP:
	c7 = m.G1
	if c7 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		r = D
		s = o
		t = c
		u = as
		v = e
		w = n
		x = C
		y = 3
		goto a
	}
	bc = ax
	goto R
aD:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	d = cL
	goto aE
m:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + bb
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a9
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bb
	ax = 0
	goto h
aF:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	at = cS
	goto aG
aH:
	aZ = 0
	U = base.B2i32(d == aZ) | base.B2i32(d&3 != aZ)
	goto aI
aJ:
	if U == 0 {
		goto aR
	}
	a0 = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(a0)%32)&43 != 0 {
		goto aS
	}
	a1 = 0
aT:
	if a1 != 0 {
		goto e
	}
	au = d&1 | 20
aU:
	if uint32(au) < 4 {
		goto i
	}
	if au == 26 {
		goto aV
	}
	if U != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&31 != 26 {
		goto e
	}
	if av&127002 == 53274 {
		goto e
	}
	if av&131072 != 0 {
		goto aW
	}
	a4 = 1610612736
aX:
	a5 = a4
aY:
	if a5&67633151 != 0 {
		p = d
		goto d
	}
i:
	cY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if cY != cZ {
		p = d
		goto d
	}
	goto aK
aZ:
	if K&131072 != 0 {
		p = d
		goto d
	}
	goto i
e:
	cX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a5 = cX
	goto aY
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	au = cV & 31
	goto aU
aS:
	a1 = base.B2i32(uint32(a0) <= 5)
	goto aT
aV:
	if U != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&127007 == 53274 {
		goto aZ
	}
	if K&31 != 26 {
		goto j
	}
	if K&127002 == 53274 {
		goto j
	}
	if K&131072 != 0 {
		goto a0
	}
	a2 = 1610612736
a1:
	a3 = a2
a2:
	if a3&67633151 == 0 {
		goto i
	}
	p = d
	goto d
j:
	cW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a3 = cW
	goto a2
a0:
	a2 = 1879048193
	goto a1
aW:
	a4 = 1879048193
	goto aX
aL:
	m.StepsLeft = b - 1
	c1 = Fn9387(m, d)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		a9 = d
		ba = 0
		goto m
	}
	aw = c1
	goto aM
aN:
	ax = aw
	goto h
aO:
	m.StepsLeft = b - 1
	c5 = Fn9441(m, p)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c6 = m.G1
	if c6 == a7 {
		a9 = p
		ba = a7
		goto m
	}
	a8 = c5
	goto aP
aQ:
	ax = a8
	goto h
S:
	m.StepsLeft = b - 1
	dk = Fn9347(m, n, f)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		r = D
		s = o
		t = f
		u = q
		v = e
		w = n
		x = C
		y = 4
		goto a
	}
	V = dk
	goto T
U:
	if V != 0 {
		L = V
		goto f
	}
	dn = base.B2i32(f == 0)
	if f == 0 {
		L = dn
		goto f
	}
	ay = f & 3
	if ay != 0 {
		L = ay
		goto f
	}
	az = ay
	goto V
W:
	m.StepsLeft = b - 1
	Fn5526(m, e, f)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		r = D
		s = o
		t = f
		u = az
		v = e
		w = n
		x = C
		y = 5
		goto a
	}
	goto X
Y:
	bd = o + 4
	aA = D - 1
	if aA != 0 {
		D = aA
		o = bd
		aR = f
		aS = L
		goto L
	}
	be = aA
	bf = bd
	goto Z
ab:
	m.StepsLeft = b
	return e
ac:
	m.StepsLeft = b - 1
	Fn5000(m, e, 16796398)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		r = W
		s = X
		t = Y
		u = Z
		v = e
		w = aa
		x = ab
		y = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, c int32
	var y, Y, Z, aa, ab, ac, H, aM, aN, aO, aP, aQ, aR, aS, j, aT int32
	var z, I, aU, ad, aV, ae, k, l, A, f, i, aW, af, p, d, aX int32
	var aY, aZ, J, n, a0, B, K, a1, C, L, a2, ag, ah, a3, a4, q int32
	var r, a5, a6, ai, a7, a8, aj, a9, ak, ba, D, N, al, o, bb, am int32
	var E, O, bc, bd, an, F, P, Q, R, S, be, bf, ao, ap, aq, ar int32
	var as, bg, at, T, U, V, W, bh, bi, G, bj, bk, bl, au, av, aw int32
	var ax, ay, bm, bn, X, bo, bp, bq, s, t, u, v, w, x, br, bs int32
	var bt, bu, bv, bw, g, bx, by, bz int32
	_ = a6
	h = 0
	az = m.G1
	if az == 2 {
		goto c
	}
	c = l0
	y = l1
	Y = h
	Z = h
	aa = h
	ab = h
	ac = h
	H = h
d:
	aM = m.G1
	if aM == 2 {
		goto e
	}
	j = h
f:
	aT = m.G1
	if aT == 0 {
		goto g
	}
	k = Y
	l = Z
	A = aa
	f = ab
	i = ac
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	p = A
	d = H
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	J = k
	n = p
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	C = c
	L = J
n:
	a2 = m.G1
	ag = 0
	if base.B2i32(a2 == ag)|base.B2i32(j == ag) != 0 {
		goto o
	}
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	q = C
	r = L
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	F = q
	P = r
	Q = n
	R = f
	S = d
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	ao = F
	ap = P
	aq = Q
	ar = R
	as = S
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	at = ao
	T = ap
	U = aq
	V = ar
	W = as
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	G = at
C:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	bl = m.G1
	if bl == 0 {
		goto F
	}
	au = G
	av = T
	aw = U
	ax = V
	ay = W
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	X = au
I:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = aE
	y = aF
	Y = aG
	Z = aL
	aa = aH
	ab = aI
	ac = aJ
	H = aK
	goto d
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = x
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 32
	m.StepsLeft = b
	return 0
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	j = aS
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = z + 16
	aU = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad&8192 != 0 {
		goto M
	}
	ae = I
N:
	k = ae
	l = I
	A = aU
	f = ad
	i = z
	goto h
M:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	ae = aV
	goto N
i:
	if A != 0 {
		at = c
		T = k
		U = A
		V = f
		W = H
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(y+8)))
	p = base.B2i32(af == 0)
	d = af
	goto j
k:
	if p != 0 {
		ao = c
		ap = k
		aq = p
		ar = f
		as = d
		goto y
	}
	if 2147483646 < uint32(d) {
		au = c
		av = k
		aw = p
		ax = f
		ay = d
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = aZ
	n = aY - k
	goto l
m:
	B = J
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d <= B-n {
		q = c
		r = B
		goto r
	}
	K = B << 1
	if 0 <= K {
		B = K
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	C = a1
	L = K
	goto n
o:
	ah = 0
	m.StepsLeft = b - 1
	Fn4959(m, C, 16829068, ah)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		s = C
		t = L
		u = n
		v = f
		w = d
		x = ah
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	a6 = Fn9391(m, i, r)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a7 = m.G1
	if a7 == ai {
		s = q
		t = r
		u = n
		v = f
		w = d
		x = ai
		goto a
	}
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f&3145728 | aj&-3145729
	if aj&8192 != 0 {
		goto P
	}
	ak = l
Q:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = r
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	D = ba
	N = n + ak
	al = d
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if o == 0 {
		goto b
	}
	if o == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, N, bb, o)
b:
	am = D + 8
	E = o + N
	O = al - o
	if 0 < O {
		D = am
		N = E
		al = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if bc&8192 != 0 {
		goto S
	}
	an = l
T:
	F = E - an
	P = o
	Q = am
	R = E
	S = O
	goto v
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = a9
	goto Q
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	an = bd
	goto T
w:
	m.StepsLeft = b - 1
	Fn9429(m, i, F)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = F
		t = P
		u = Q
		v = R
		w = S
		x = 2
		goto a
	}
	goto x
z:
	m.StepsLeft = b
	return 0
B:
	bi = *(*int32)(unsafe.Add(a, _consts[76]))
	G = bi
	goto C
D:
	m.StepsLeft = b - 1
	Fn4959(m, G, 16900604, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		s = G
		t = T
		u = U
		v = V
		w = W
		x = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bn = *(*int32)(unsafe.Add(a, _consts[76]))
	X = bn
	goto I
J:
	m.StepsLeft = b - 1
	Fn4959(m, X, 16860611, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = X
		t = av
		u = aw
		v = ax
		w = ay
		x = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, e, g, c int32
	var w, Z, x, aJ, aK, aL, aM, aN, aO, aP, h, aQ, u, aR, aa, ab int32
	var f, d, y, aS, aT, ac, aU, z, G, aV, ad, ae, aW, aX, A, i int32
	var aY, aZ, j, a0, a1, a2, B, a3, af, a4, a5, C, a6, a7, a8, ag int32
	var a9, ah, ai, aj, ak, al, H, am, an, ao, ba, ap, I, J, K, L int32
	var N, bb, bc, D, bd, be, bf, aq, O, P, Q, R, S, bg, bh, E int32
	var bi, bj, bk, ar, T, U, V, W, X, bl, bm, F, bn, bo, bp, as int32
	var at, au, av, aw, ax, bq, br, Y, bs, bt, bu, l, n, o, p, q int32
	var r, s, bv, bw, bx, by, bz, bA, t, bB, bC, bD int32
	v = 0
	ay = m.G1
	if ay == 2 {
		goto b
	}
	e = l0
	g = l1
	c = l2
	w = v
	Z = v
	x = v
c:
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	h = v
e:
	aQ = m.G1
	if aQ != 0 {
		goto f
	}
	u = base.B2i32(e == 0)
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	f = w
	d = u
	y = x
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	z = e
	G = g
k:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(h == ad) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	A = z
	i = G
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	j = y
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	B = A
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	C = B
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	ai = C
	aj = c
y:
	ak = ai
	al = i
	H = aj
	am = f
	an = d
	ao = j
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	ap = ak
	I = al
	J = H
	K = am
	L = an
	N = ao
B:
	bb = m.G1
	if bb == 0 {
		goto C
	}
	D = ap
D:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	aq = D
	O = I
	P = J
	Q = K
	R = L
	S = N
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	E = aq
J:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	ar = E
	T = O
	U = P
	V = Q
	W = R
	X = S
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	F = ar
P:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
R:
	bp = m.G1
	if bp == 0 {
		goto S
	}
	as = F
	at = T
	au = U
	av = V
	aw = W
	ax = X
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	Y = as
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	e = aD
	g = aE
	c = aF
	w = aI
	Z = aG
	x = aH
	goto c
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = s
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
	m.StepsLeft = b
	return 0
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	h = aP
	goto e
f:
	u = Z
	goto g
h:
	if u != 0 {
		ak = e
		al = g
		H = c
		am = w
		an = u
		ao = x
		goto z
	}
	if 3 <= e {
		ar = e
		T = g
		U = c
		V = w
		W = u
		X = x
		goto N
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, _consts[90]))
	f = ab
	d = aa
	y = base.B2i32(aa != ab)
	goto i
j:
	if y != 0 {
		A = e
		i = g
		goto o
	}
	if e != 2 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ac = *(*int32)(unsafe.Add(a, _consts[91]))
	if aT == ac {
		goto aa
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	z = aU
	G = ac
	goto k
Z:
	m.StepsLeft = b
	return c | 1048576
aa:
	m.StepsLeft = b
	return c | 3145728
l:
	ae = 0
	m.StepsLeft = b - 1
	Fn4959(m, z, 16839069, ae)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		l = z
		n = G
		o = c
		p = f
		q = d
		r = y
		s = ae
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aZ = *(*int32)(unsafe.Add(a, _consts[91]))
	j = base.B2i32(aZ != d)
	goto q
r:
	if j != 0 {
		C = A
		goto w
	}
	if A != 2 {
		goto ab
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 == f {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	B = a2
	goto s
ab:
	m.StepsLeft = b
	return c | 2097152
ac:
	m.StepsLeft = b
	return c | 3145728
t:
	m.StepsLeft = b - 1
	Fn4959(m, B, 16839069, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	a4 = m.G1
	if a4 == af {
		l = B
		n = i
		o = c
		p = f
		q = d
		r = j
		s = af
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a7 = base.B2i32(C == 2)
	if C == 2 {
		as = a7
		at = i
		au = c
		av = f
		aw = d
		ax = j
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[92]))
	if a8 == d {
		goto ad
	}
	ag = *(*int32)(unsafe.Add(a, _consts[93]))
	a9 = base.B2i32(d != ag)
	if d != ag {
		aq = a9
		O = i
		P = c
		Q = f
		R = d
		S = j
		goto H
	}
	ah = base.B2i32(c&24576 != 16384)
	if c&24576 != 16384 {
		ap = ah
		I = i
		J = c
		K = f
		L = d
		N = j
		goto B
	}
	ai = ah
	aj = c ^ 540672
	goto y
ad:
	m.StepsLeft = b
	return c | 4194304
A:
	m.StepsLeft = b
	return H
C:
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	D = bc
	goto D
E:
	m.StepsLeft = b - 1
	Fn4959(m, D, 16860011, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		l = D
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	E = bh
	goto J
K:
	m.StepsLeft = b - 1
	Fn4959(m, E, 16839091, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = E
		n = O
		o = P
		p = Q
		q = R
		r = S
		s = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	F = bm
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4959(m, F, 16805797, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = F
		n = T
		o = U
		p = V
		q = W
		r = X
		s = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = br
	goto V
W:
	m.StepsLeft = b - 1
	Fn4959(m, Y, 16805797, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = Y
		n = at
		o = au
		p = av
		q = aw
		r = ax
		s = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, aV, aW, h, q, af int32
	var ag, ah, Q, aX, aY, aZ, a0, a1, a2, a3, g, a4, a5, ai, a6, aj int32
	var ak, R, w, c, a7, al, S, a8, am, a9, ba, C, bb, an, ao, bc int32
	var bd, D, be, E, d, bf, ap, bg, bh, aq, bi, T, bj, e, bk, bl int32
	var f, F, bm, ar, x, G, bn, as, U, bo, at, au, H, bp, av, bq int32
	var br, aw, I, y, bs, bt, ax, J, bu, bv, z, bw, ay, bx, by, bz int32
	var o, bA, bB, K, az, V, bC, bD, bE, bF, bG, bH, bI, bJ, A, bK int32
	var bL, bM, bN, bO, bP, bQ, aA, bR, bS, aB, bT, bU, bV, bW, bX, bY int32
	var bZ, aC, b0, b1, b2, b3, b4, b5, r, B, b6, b7, L, b8, b9, ca int32
	var aD, cb, N, O, cc, cd, ce, P, cf, W, cg, X, ch, ci, cj, ck int32
	var cl, s, cm, cn, co, cp, cq, cr, Y, Z, aa, ab, aE, aF, cs, ct int32
	var cu, cv, cw, cx, cy, aG, cz, cA, ac, aH, ad, ae, cB, aI, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, t, cL, cM, cN, cO, cP, aJ, aK, aL int32
	var cQ, i, j, k, l, n, cR, cS, cT, cU, cV, cW, u, cX, cY, cZ int32
	_, _ = bB, cC
	v = 0
	aM = m.G1
	if aM == 2 {
		goto j
	}
	h = l0
	q = l1
	af = v
	ag = v
	ah = v
	Q = v
k:
	aX = m.G1
	if aX == 2 {
		goto l
	}
	g = v
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	R = af
	w = ag
	c = ah
o:
	a7 = m.G1
	if w != 0 {
		goto p
	}
	al = 1
q:
	S = 0
	a8 = m.G1
	if base.B2i32(a8 == S)|base.B2i32(g == S) != 0 {
		goto r
	}
	am = S
s:
	if am != 0 {
		goto t
	}
	C = R
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	E = C
	d = Q
w:
	bf = m.G1
	if E != 0 {
		goto x
	}
	ap = 1
y:
	if ap != 0 {
		goto z
	}
	e = h
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	f = E
	F = w
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	H = F
E:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	aw = f
G:
	I = aw
	y = H
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	J = I
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	z = J
L:
	bw = m.G1
	if z != 0 {
		goto M
	}
	ay = 1
N:
	if ay == 0 {
		r = z
		B = y
		goto c
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	o = y
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	V = z
R:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
T:
	r = V
	B = o
c:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	L = r
V:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	aD = L
X:
	cb = m.G1
	if cb == 0 {
		goto d
	}
	N = aD
	O = B
e:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
	P = N
Z:
	cf = m.G1
	if cf == 0 {
		goto aa
	}
	W = O
ab:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
d:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
	aK = e
ae:
	aL = aK
af:
	cQ = m.G1
	if cQ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aR
	q = aW
	af = aS
	ag = aT
	ah = aU
	Q = aV
	goto k
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = n
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return 0
l:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	g = a3
	goto m
n:
	a5 = m.G0
	ai = a5 - 32
	m.G0 = ai
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = 127
	ak = int32(uint32(a6)>>22) & aj
	R = ak
	w = base.B2i32(ak != aj)
	c = ai
	goto o
p:
	al = a7
	goto q
r:
	am = al
	goto s
t:
	m.StepsLeft = b - 1
	a9 = Fn4484(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = h
		j = R
		k = w
		l = Q
		n = 0
		goto a
	}
	C = a9
	goto u
v:
	an = 0
	if C < an {
		D = an
		goto f
	}
	ao = C & 16777215
	bc = *(*int32)(unsafe.Add(a, _consts[23]))
	if bc <= ao {
		D = 0
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[24])))
	D = bd
f:
	be = *(*int32)(unsafe.Add(a, uint32(D+72)))
	E = be & 1
	d = D
	goto w
x:
	ap = bf
	goto y
z:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 1) != 0 {
		goto ah
	}
	T = h
ai:
	bj = m.G1
	if bj == 0 {
		aL = T
		goto af
	}
	e = T
	goto A
ah:
	m.StepsLeft = b - 1
	bh = Fn9735(m, h, q)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bi = m.G1
	if bi == aq {
		i = h
		j = E
		k = w
		l = d
		n = aq
		goto a
	}
	T = bh
	goto ai
B:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	f = e
	F = base.B2i32(bl&18432 == 2048)
	goto C
D:
	if F != 0 {
		I = f
		y = F
		goto H
	}
	if f == 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	x = f + 4
b:
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if G == 0 {
		goto aj
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if bn&8220 != 0 {
		goto ak
	}
	at = G
al:
	au = at
am:
	H = au
	goto E
g:
	switch f {
	case 0:
		x = 20116356
		goto b
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if f&1 != 0 {
		goto ap
	}
	ar = 20117852
aq:
	x = ar
	goto b
ao:
	x = 20116352
	goto b
an:
	x = 20116348
	goto b
ap:
	ar = 20116284
	goto aq
aj:
	au = 0
	goto am
ak:
	as = G
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(as+20)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bo&8220 != 0 {
		as = U
		goto ar
	}
	at = U
	goto al
F:
	av = 1
	m.StepsLeft = b - 1
	bq = Fn9395(m, H, f, av)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == av {
		i = e
		j = f
		k = H
		l = d
		n = 2
		goto a
	}
	aw = bq
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	if d == 0 {
		goto as
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+68)))
	ax = bt & 16777215
at:
	J = base.B2i32(ax != 1)
	goto J
as:
	ax = 0
	goto at
K:
	if J != 0 {
		N = J
		O = y
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, _consts[94]))
	z = bv
	goto L
M:
	ay = bw
	goto N
O:
	m.StepsLeft = b - 1
	by = Fn9766(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		i = e
		j = z
		k = y
		l = d
		n = 3
		goto a
	}
	o = by
	goto P
Q:
	bB = 20117872
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	if K != 0 {
		goto au
	}
	az = o
av:
	*(*int32)(unsafe.Add(a, _consts[94])) = az
	if K == 0 {
		goto aw
	}
	V = K
	goto R
au:
	az = K
	goto av
aw:
	r = o
	B = o
	goto c
S:
	bD = m.G1
	if bD == 2 {
		goto ax
	}
	A = o
ay:
	bK = m.G1
	if bK == 2 {
		goto az
	}
	aA = 0
aA:
	bR = m.G1
	if bR|A != 0 {
		goto aB
	}
h:
	b5 = m.G1
	if b5 == 1 {
		i = e
		j = V
		k = o
		l = d
		n = 4
		goto a
	}
	goto T
ax:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	A = bJ
	goto ay
aC:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aC
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aC
	goto h
az:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aA = bQ
	goto aA
aB:
	bS = m.G1
	aB = 0
	if base.B2i32(bS == aB)|base.B2i32(aA == aB) != 0 {
		goto aD
	}
aE:
	bU = m.G1
	if bU == 0 {
		goto aF
	}
aG:
	goto h
aD:
	m.StepsLeft = b - 1
	Fn8772(m, A)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aC
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn12592(m, A)
	a = m.M
	b = m.StepsLeft
	goto aG
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	b7 = base.B2i32(r == 0)
	if r == 0 {
		N = b7
		O = B
		goto e
	}
	L = c + 16
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn9767(m, L)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		i = e
		j = L
		k = B
		l = d
		n = 5
		goto a
	}
	aD = b9
	goto X
Y:
	m.StepsLeft = b - 1
	cd = Fn9766(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = e
		j = N
		k = O
		l = d
		n = 6
		goto a
	}
	P = cd
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	W = c + 16
	goto ab
ac:
	X = 0
	ch = m.G1
	if ch == 2 {
		goto aH
	}
	Y = 4537
	Z = W
	aa = 4538
	ab = P
	aE = X
	aF = X
aI:
	cs = m.G1
	if cs == 2 {
		goto aJ
	}
	aG = X
aK:
	cz = m.G1
	if cz == 0 {
		goto aL
	}
	ad = aE
	ae = aF
aM:
	cB = m.G1
	aI = 0
	if base.B2i32(cB == aI)|base.B2i32(aG == aI) != 0 {
		goto aN
	}
aO:
	cE = m.G1
	if cE == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cO = m.G1
	if cO == 1 {
		i = e
		j = P
		k = W
		l = d
		n = 7
		goto a
	}
	goto d
aH:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 24
	cl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Y = cm
	Z = cn
	aa = co
	ab = cp
	aE = cr
	aF = cq
	goto aI
aQ:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ad
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	goto i
aJ:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aG = cy
	goto aK
aL:
	cA = m.G0
	ac = cA - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aH
	ad = aH
	ae = ac
	goto aM
aN:
	m.StepsLeft = b - 1
	cC = Fn5173(m, ad, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = ae + 16
	goto i
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	if q != 0 {
		goto aR
	}
	aJ = e
aS:
	aK = aJ
	goto ae
aR:
	aJ = q
	goto aS
ag:
	m.G0 = c + 32
	m.StepsLeft = b
	return aL
}
func Fn10011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ai, aj, ak, al, am, p, an, ao, ap, aq, ar, R, e, f, i int32
	var D, as, at, au, av, aw, ax, ay, h, az, u, aA, aB, S, aC, aD int32
	var T, g, aE, v, aF, U, V, aG, W, X, w, E, x, aH, y, F int32
	var G, aI, Y, aJ, aK, Z, aL, aa, aM, c, aN, H, z, ab, ac, aO int32
	var I, J, K, d, A, aP, aQ, aR, L, aS, N, q, r, s, aT, aU int32
	var aV, ad, O, P, aW, aX, B, aY, aZ, a0, ae, af, ag, a1, a2, Q int32
	var a3, a4, a5, j, k, l, n, o, a6, a7, a8, a9, ba, bb, t, bc int32
	var bd, be int32
	var ah, bf int64
	C = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	R = l0
	e = l1
	f = l2
	i = C
	D = C
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	h = C
f:
	az = m.G1
	if az != 0 {
		goto g
	}
	u = base.B2i32(f&1 == 0)
h:
	aA = m.G1
	if u|aA != 0 {
		goto i
	}
	g = f >> 1
j:
	aE = m.G1
	if aE != 0 {
		goto k
	}
	v = base.B2i32(e == 0)
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	w = v
	E = f
	x = i
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	G = E
p:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	Z = G
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	K = w
	d = Z
	A = x
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	L = K
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	q = L
	r = d
	s = A
b:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	ad = q
	O = r
	P = s
C:
	aW = m.G1
	if aW == 0 {
		goto D
	}
	B = ad
E:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	ae = B
	af = O
	ag = P
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
	Q = ae
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = an
	e = ar
	f = ao
	i = ap
	D = aq
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = o
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	m.StepsLeft = b
	return 0
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto f
g:
	u = R
	goto h
i:
	aB = m.G1
	S = 0
	if base.B2i32(aB == S)|base.B2i32(h == S) != 0 {
		goto O
	}
	T = D
P:
	g = T
	goto j
O:
	m.StepsLeft = b - 1
	aC = Fn7322(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = u
		k = f
		l = i
		n = D
		o = 0
		goto a
	}
	T = aC
	goto P
k:
	v = u
	goto l
m:
	if v != 0 {
		q = v
		r = f
		s = i
		goto b
	}
	U = e & 3
	if U != 0 {
		q = U
		r = f
		s = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(V&31 != 12)
	if V&31 != 12 {
		q = aG
		r = f
		s = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+16)))
	X = W & -2
	w = X
	E = X
	x = W
	goto n
o:
	y = E
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 19476576 {
		Z = y
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if F != 0 {
		y = F
		goto Q
	}
	G = F
	goto p
q:
	m.StepsLeft = b - 1
	Fn4999(m, w, 19476576)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aJ = m.G1
	if aJ == Y {
		j = w
		k = G
		l = x
		n = g
		o = Y
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aa = e + 20
	if x&1 == 0 {
		goto R
	}
	c = aa
S:
	aN = *(*int32)(unsafe.Add(a, _consts[65]))
	ah = *(*int64)(unsafe.Add(a, uint32(aN+192)))
	H = c + 8
	bf = *(*int64)(unsafe.Add(a, uint32(H)))
	if ah != bf {
		goto T
	}
	ac = H
U:
	aO = base.B2i32(g <= 0)
	if g <= 0 {
		ad = aO
		O = c
		P = ac
		goto C
	}
	I = c + 28
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		ae = J
		af = c
		ag = I
		goto I
	}
	K = J
	d = c
	A = I
	goto v
R:
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	c = aM
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(H))) = ah
	z = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = z
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	ac = z
	goto U
w:
	m.StepsLeft = b - 1
	aQ = Fn5619(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = K
		k = d
		l = A
		n = g
		o = 2
		goto a
	}
	L = aQ
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 8
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	N = d + 44
	*(*int32)(unsafe.Add(a, uint32(d+48))) = N
	*(*int32)(unsafe.Add(a, uint32(d+52))) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = N
	m.StepsLeft = b
	return e
z:
	m.StepsLeft = b - 1
	Fn5000(m, e, 16868420)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		j = q
		k = r
		l = s
		n = g
		o = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	B = aX
	goto E
F:
	m.StepsLeft = b - 1
	Fn4959(m, B, 16866053, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		j = B
		k = O
		l = P
		n = g
		o = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[76]))
	Q = a2
	goto K
L:
	m.StepsLeft = b - 1
	Fn4959(m, Q, 16890811, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		j = Q
		k = af
		l = ag
		n = g
		o = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, az, aA, aB, aC, aD, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, e, j, s, t, k, N, O, P, Q, R, aO, aP, aQ, aR, aS int32
	var aT, aU, u, aV, aW, S, T, aX, U, V, v, w, x, c, W, X int32
	var aY, y, aZ, a0, a1, z, Y, Z, a2, aa, a3, a4, ab, ac, a5, a6 int32
	var A, a7, ad, B, h, a8, ae, af, a9, ba, C, bb, bc, bd, be, bf int32
	var D, E, bg, l, bh, bi, bj, bk, bl, n, bm, bn, bo, bp, o, ag int32
	var ah, F, bq, br, bs, bt, bu, bv, bw, G, bx, by, ai, bz, p, i int32
	var bA, aj, H, bB, bC, I, bD, J, bE, bF, K, bG, L, bH, bI, bJ int32
	var ak, al, am, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS, an, bT, bU int32
	var ao, ap, bV, aq, r, bW, ar, bX, as, bY, at, bZ, au, b0, b1, av int32
	var b2, aw, ax, ay, b3, b4, b5, b6, b7, b8, f, b9, ca, cb int32
	_ = bH
	g = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	e = l0
	j = l1
	s = l2
	t = l3
	k = l4
	N = g
	O = g
	P = g
	Q = g
	R = g
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	u = g
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	U = k
	V = N
	v = P
	w = Q
	x = R
k:
	c = U
	W = V
	X = O
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY != 0 {
		goto m
	}
	y = base.B2i32(w == 0)
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	B = y
	h = X
p:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(u == ae) != 0 {
		goto q
	}
	C = B
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	E = c
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
a:
	bU = m.G1
	if bU == 0 {
		goto v
	}
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 40
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aE
	j = aN
	s = aF
	t = aG
	k = aH
	N = aI
	O = aJ
	P = aK
	Q = aL
	R = aM
	goto g
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ay
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	u = aU
	goto i
j:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	S = aW & 3
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	T = e + 24
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aX
	V = S
	v = k & 8
	w = k & 1
	x = T
	goto k
m:
	y = W
	goto n
o:
	if y == 0 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(z+180)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z&8192 != 0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	aa = a2
A:
	if aa == 0 {
		goto B
	}
	ac = z + 160
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a6 = a5 & 127
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a6)
	A = c + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 | 2
	ad = A
C:
	B = ad
	h = z
	goto p
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if a0&(a1^-1) == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
z:
	aa = int32(uint32(Z)>>15) & 127
	goto A
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ab = a3 & (a4 ^ -1)
	if ab != 0 {
		ad = ab
		goto C
	}
	goto a
q:
	af = 1
	m.StepsLeft = b - 1
	a9 = Fn9944(m, h, af)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == af {
		aw = c
		ax = B
		ay = 0
		goto b
	}
	C = a9
	goto r
s:
	if C == 0 {
		goto D
	}
E:
	be = *(*int32)(unsafe.Add(a, uint32(h+248)))
	if be == 0 {
		goto F
	}
	D = 2
G:
	if D == 2 {
		goto a
	}
	E = D
	goto t
D:
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bc&(bd^-1)&10 == 0 {
		goto a
	}
	goto E
F:
	bf = *(*int32)(unsafe.Add(a, uint32(h+244)))
	D = bf
	goto G
u:
	l = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	o = E
	ag = l
	ah = l
	F = l
I:
	bq = m.G1
	if bq == 2 {
		goto J
	}
	G = l
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	p = ag
	i = ah
M:
	bA = m.G1
	aj = 0
	if base.B2i32(bA == aj)|base.B2i32(G == aj) != 0 {
		goto N
	}
	I = p
O:
	bD = m.G1
	if bD != 0 {
		goto P
	}
	J = base.B2i32(I != 10)
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	K = I
S:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(G == 1) != 0 {
		goto T
	}
c:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bT = m.G1
	if bT == an {
		aw = E
		ax = C
		ay = an
		goto b
	}
	goto a
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = bm
	ag = bp
	ah = bn
	F = bo
	goto I
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto d
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	G = bw
	goto K
L:
	by = m.G0
	ai = by - 16
	m.G0 = ai
	bz = *(*int32)(unsafe.Add(a, _consts[95]))
	p = bz
	i = ai
	goto M
N:
	H = 0
	m.StepsLeft = b - 1
	bB = Fn10917(m, o, p, H, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ak = p
		al = F
		am = H
		goto e
	}
	I = bB
	goto O
P:
	J = F
	goto Q
R:
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	bF = *(*int32)(unsafe.Add(a, _consts[96]))
	K = bF
	goto S
T:
	L = 1
	m.StepsLeft = b - 1
	bH = Fn10737(m, o, K, L, i)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == L {
		ak = K
		al = J
		am = L
		goto e
	}
	goto c
U:
	m.G0 = i + 16
	goto d
v:
	if v == 0 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+180)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap&8192 != 0 {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	aq = bV
X:
	if aq != 0 {
		m.StepsLeft = b
		return 0
	}
V:
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r+84))))
	if bW == 0 {
		goto Y
	}
Z:
	goto w
W:
	aq = int32(uint32(ap)>>15) & 127
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(r+20)))
	as = ar & (bX ^ -1)
	if as != 0 {
		c = r
		W = as
		X = ar
		goto l
	}
	goto Z
x:
	*(*int32)(unsafe.Add(a, uint32(e+196))) = t
	*(*int32)(unsafe.Add(a, uint32(e+192))) = s
	*(*int32)(unsafe.Add(a, uint32(e+168))) = j
	at = e + 160
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = 1
	b0 = bZ&252 | au
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	av = b1 + 172
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b2 + au
	m.StepsLeft = b
	return 1
}
func Fn10309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cv, cw, cx, ba, bb, bc, cy, bd, be, d, t, aw, bf, ax, ay int64
	var bg, bh, e, az, bi, U, bj, aA, cz, cA, l, bk, bl, i, aB, V int64
	var n, W, bm, bn, bo, bp, bq, X, Y, G, aC, Z, aa, H, o, u int64
	var v, ab, I, cB, cC, p, br, bs, j, ac, aD, aE, cD, cE, q, bt int64
	var bu, k, aF, ad, aG, ae, af, ag, w, x, y int64
	var cF, cG, cH, cI, cJ, z, cK, cL, cM, J, aH, r, cN, cO, cP, cQ int32
	var cR, cS, cT, s, cU, ah, cV, ai, cW, aj, cX, K, cY, cZ, bv, bw int32
	var c0, c1, c2, c3, c4, c5, c6, bx, c7, c8, c9, da, db, dc, dd, by int32
	var de, df, aI, dg, bz, bA, dh, di, dj, dk, dl, dm, dn, bB, do, dp int32
	var dq, dr, ds, dt, du, dv, bC, aJ, dw, bD, dx, dy, dz, dA, dB, aK int32
	var dC, bE, dD, dE, dF, dG, dH, dI, dJ, bF, dK, bG, dL, ak, dM, bH int32
	var bI, dN, dO, f, dP, bJ, bK, bL, dQ, bM, dR, dS, dT, dU, dV, dW int32
	var dX, aL, dY, dZ, d0, aM, bN, d1, bO, d2, bP, d3, d4, bQ, bR, bS int32
	var aN, bT, al, d5, bU, d6, d7, bV, bW, d8, aO, d9, bX, bY, am, aP int32
	var ea, bZ, eb, ec, ed, ee, ef, aQ, eg, b0, eh, ei, ej, ek, el, em int32
	var en, b1, eo, b2, ep, an, eq, b3, b4, er, es, g, et, b5, b6, b7 int32
	var eu, b8, ev, ew, ex, ey, ez, eA, eB, aR, eC, eD, eE, aS, eF, aT int32
	var eG, aU, aV, eH, b9, eI, eJ, eK, eL, eM, aW, eN, ca, eO, eP, eQ int32
	var eR, eS, eT, eU, cb, eV, cc, eW, ao, eX, cd, ce, eY, eZ, h, e0 int32
	var cf, cg, ch, e1, ci, e2, e3, e4, e5, e6, e7, e8, aX, e9, fa, fb int32
	var aY, fc, cj, aZ, a0, fd, ck, L, N, fe, ap, ff, fg, fh, fi, fj int32
	var aq, fk, fl, fm, fn, c, A, cl, ar, fo, fp, fq, fr, fs, ft, fu int32
	var as, fv, fw, cm, a1, O, fx, P, a2, a3, Q, at, cn, co, cp, B int32
	var fy, fz, fA, cq, fB, fC, a4, fD, R, fE, fF, a5, fG, fH, cr, au int32
	var S, fI, cs, ct, fJ, fK, fL, a6, a7, a8, fM, fN, fO, fP, fQ, fR int32
	var av, fS, fT, fU, cu, fV, a9, fW, fX, C, D, E, fY, fZ, f0, f1 int32
	var f2, f3, F, f4, f5, f6 int32
	T = 0
	cF = m.G1
	if cF == 2 {
		goto p
	}
	J = l0
	aH = l1
	r = l2
	ba = T
	bb = T
	bc = T
q:
	cN = m.G1
	if cN == 2 {
		goto r
	}
	s = 0
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	ah = aH
	d = ba
	t = bb
	aw = bc
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	ai = ah
	ax = aw
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
	aj = ai
	e = t
	az = ax
	bi = T
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	K = aj
	U = az
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
C:
	cZ = m.G1
	bv = 0
	if base.B2i32(cZ == bv)|base.B2i32(s == bv) != 0 {
		goto D
	}
E:
	du = m.G1
	if du == 0 {
		goto F
	}
G:
	dv = m.G1
	if dv == 0 {
		goto H
	}
	aJ = K
	aA = U
I:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(s == 1) != 0 {
		goto J
	}
	bO = aJ
K:
	d2 = m.G1
	if d2 == 0 {
		goto L
	}
	bP = bO
	aB = aA
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
	bT = bP
	bo = d
	bp = e
	bq = aB
O:
	al = bT
	X = bo
	Y = bp
	G = bq
b:
	d5 = m.G1
	if d5 == 0 {
		goto P
	}
	bU = al
	aC = X
	Z = Y
	aa = G
Q:
	d6 = m.G1
	if d6 == 0 {
		goto R
	}
	bW = bU
	o = aC
	u = Z
	v = aa
S:
	d8 = m.G1
	if d8 == 0 {
		goto T
	}
	am = bW
	aP = r
	I = u
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(s == 2) != 0 {
		goto V
	}
	aT = aP
W:
	eG = m.G1
	if eG == 0 {
		L = am
		N = aT
		ae = o
		af = I
		ag = v
		goto i
	}
	aU = am
	aV = aT
	ac = o
	aD = I
	aE = v
X:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(s == 3) != 0 {
		goto Y
	}
	cj = aU
Z:
	aZ = aV
	aF = ac
	ad = aD
	aG = aE
	a0 = cj
j:
	fd = m.G1
	if fd != 0 {
		goto aa
	}
	ck = base.I32_wrap_i64(ad)
ab:
	L = a0
	N = ck
	ae = aF
	af = ad
	ag = aG
i:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(s == 4) != 0 {
		goto ac
	}
	a9 = L
ad:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(s == 5) != 0 {
		goto ae
	}
k:
	m.StepsLeft = b
	return
p:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 36
	cJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(z)+12))
	cw = *(*int64)(unsafe.Add(a, uint32(z)+20))
	cx = *(*int64)(unsafe.Add(a, uint32(z)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	J = cK
	aH = cM
	r = cL
	ba = cv
	bb = cw
	bc = cx
	goto q
a:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = E
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = J
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = y
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 36
	m.StepsLeft = b
	return
r:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	s = cT
	goto s
t:
	cy = *(*int64)(unsafe.Add(a, uint32(r)))
	bd = *(*int64)(unsafe.Add(a, uint32(aH)))
	be = bd & 1
	ah = base.B2i32(be == 0)
	d = bd
	t = cy
	aw = be
	goto u
v:
	if ah != 0 {
		bW = ah
		o = d
		u = t
		v = aw
		goto S
	}
	bf = t & 1
	ai = base.B2i32(bf == 0)
	ax = bf
	goto w
x:
	if ai != 0 {
		bU = ai
		aC = d
		Z = t
		aa = ax
		goto Q
	}
	ay = 1
	bg = t >> (uint(ay) % 64)
	bh = bg + ay
	aj = base.B2i32(2 < uint64(bh))
	e = bg
	az = ay
	bi = bh
	goto y
z:
	if aj != 0 {
		bP = aj
		aB = az
		goto M
	}
	K = base.I32_wrap_i64(bi)
	U = e
	goto A
B:
	switch K - 1 {
	case 0:
	case 1:
		al = K
		X = d
		Y = e
		G = U
		goto b
	default:
		goto G
	}
	goto C
D:
	bw = 0
	c0 = m.G1
	if c0 == 2 {
		goto af
	}
	bx = bw
ag:
	c7 = m.G1
	if c7 == 2 {
		goto ah
	}
	by = bw
ai:
	de = m.G1
	if de == 0 {
		goto aj
	}
	aI = bx
ak:
	dg = m.G1
	bz = 0
	if base.B2i32(dg == bz)|base.B2i32(by == bz) != 0 {
		goto al
	}
am:
	di = m.G1
	if di == 0 {
		goto an
	}
ao:
	dt = m.G1
	if dt == 1 {
		C = K
		D = r
		w = d
		x = e
		y = U
		E = 0
		goto a
	}
	goto E
af:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bx = c6
	goto ag
ap:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bA
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bB
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aI
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bB
	goto ao
ah:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	by = dd
	goto ai
aj:
	df = *(*int32)(unsafe.Add(a, _consts[97]))
	aI = df
	goto ak
al:
	bA = 0
	m.StepsLeft = b - 1
	Fn4959(m, aI, 16952362, bA)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bj = 1
	bC = base.B2i32(-9223372036854775807 < d)
	if -9223372036854775807 < d {
		al = bC
		X = d
		Y = e
		G = bj
		goto b
	}
	aJ = bC
	aA = bj
	goto I
J:
	bD = 0
	dx = m.G1
	if dx == 2 {
		goto aq
	}
	l = 4611686018427387904
	bE = bD
	bk = 0
ar:
	dD = m.G1
	if dD == 2 {
		goto as
	}
	bF = bD
at:
	dK = m.G1
	if dK == 0 {
		goto au
	}
	ak = bE
	i = bk
av:
	dM = m.G1
	bH = 0
	if base.B2i32(dM == bH)|base.B2i32(bF == bH) != 0 {
		goto aw
	}
	f = ak
ax:
	dP = m.G1
	if dP == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = 1
	d1 = m.G1
	if d1 == bN {
		C = aJ
		D = r
		w = d
		x = e
		y = aA
		E = bN
		goto a
	}
	bO = aM
	goto K
aq:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dB)))
	cz = *(*int64)(unsafe.Add(a, uint32(aK)))
	cA = *(*int64)(unsafe.Add(a, uint32(aK)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	l = cz
	bE = dC
	bk = cA
	goto ar
az:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = l
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(aL)+12)) = i
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	aM = 0
	goto c
as:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bF = dJ
	goto at
au:
	if !(uint64(l+1073741824) <= 2147483647) {
		bl = l >> 63
		dL = *(*int32)(unsafe.Add(a, _consts[17]))
		ak = dL
		i = bl ^ l - bl
		goto av
	}
	bG = 1
	aM = base.I32_wrap_i64(l)<<(uint(bG)%32) | bG
	goto c
aw:
	bI = 1
	m.StepsLeft = b - 1
	dN = Fn4097(m, ak, 2, bI)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bI {
		goto az
	}
	f = dN
	goto ax
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bJ&16384 != 0 {
		goto aA
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = i
	if 4294967296 <= uint64(i) {
		goto aB
	}
	bM = base.B2i32(base.I32_wrap_i64(i) != 0)
aC:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bM
aD:
	if l < 0 {
		goto aE
	}
aF:
	aM = f
	goto c
aA:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto aG
	}
	bK = 0
aH:
	if 4294967296 <= uint64(i) {
		goto aI
	}
	bL = bK
aJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ&-16744449 | bL
	goto aD
aG:
	bK = 32768
	goto aH
aI:
	bL = 65536
	goto aJ
aB:
	bM = 2
	goto aC
aE:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dR & -8193
	goto aF
L:
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	m.StepsLeft = b
	return
N:
	V = d >> 1
	d4 = base.B2i32(V == 0)
	if V == 0 {
		al = d4
		X = V
		Y = e
		G = aB
		goto b
	}
	n = base.I64_rem_s(V, e)
	if 0 < e {
		goto aK
	}
	bR = base.B2i32(n <= 0)
	if n <= 0 {
		aN = bR
		W = n
		goto l
	}
	bS = bR
aL:
	aN = bS
	W = n + e
l:
	bm = 1
	bn = W << (uint(bm) % 64)
	bT = aN
	bo = W
	bp = bn
	bq = bn | bm
	goto O
aK:
	bQ = base.B2i32(n < 0)
	if n < 0 {
		bS = bQ
		goto aL
	}
	aN = bQ
	W = n
	goto l
P:
	*(*int64)(unsafe.Add(a, uint32(J))) = G
	m.StepsLeft = b
	return
R:
	H = aC >> 1
	d7 = base.B2i32(2147483647 < uint64(H+1073741824))
	if 2147483647 < uint64(H+1073741824) {
		aU = d7
		aV = r
		ac = H
		aD = Z
		aE = aa
		goto X
	}
	bV = 1
	aZ = r
	aF = H
	ad = Z
	aG = aa
	a0 = base.I32_wrap_i64(H)<<(uint(bV)%32) | bV
	goto j
T:
	aO = base.I32_wrap_i64(o)
	d9 = base.B2i32(u&1 == 0)
	if u&1 == 0 {
		aZ = d9
		aF = o
		ad = u
		aG = v
		a0 = aO
		goto j
	}
	ab = u >> 1
	bX = base.B2i32(2147483647 < uint64(ab+1073741824))
	if bX != 0 {
		am = aO
		aP = bX
		I = ab
		goto U
	}
	bY = 1
	L = aO
	N = base.I32_wrap_i64(ab)<<(uint(bY)%32) | bY
	ae = o
	af = ab
	ag = v
	goto i
V:
	bZ = 0
	eb = m.G1
	if eb == 2 {
		goto aM
	}
	p = I
	b0 = bZ
	br = 0
aN:
	eh = m.G1
	if eh == 2 {
		goto aO
	}
	b1 = bZ
aP:
	eo = m.G1
	if eo == 0 {
		goto aQ
	}
	an = b0
	j = br
aR:
	eq = m.G1
	b3 = 0
	if base.B2i32(eq == b3)|base.B2i32(b1 == b3) != 0 {
		goto aS
	}
	g = an
aT:
	et = m.G1
	if et == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eF = m.G1
	if eF == 1 {
		C = am
		D = aP
		w = o
		x = I
		y = v
		E = 2
		goto a
	}
	aT = aS
	goto W
aM:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 20
	ef = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	cB = *(*int64)(unsafe.Add(a, uint32(aQ)))
	cC = *(*int64)(unsafe.Add(a, uint32(aQ)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	p = cB
	b0 = eg
	br = cC
	goto aN
aV:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = p
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = j
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 20
	aS = 0
	goto d
aO:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	b1 = en
	goto aP
aQ:
	if !(uint64(p+1073741824) <= 2147483647) {
		bs = p >> 63
		ep = *(*int32)(unsafe.Add(a, _consts[17]))
		an = ep
		j = bs ^ p - bs
		goto aR
	}
	b2 = 1
	aS = base.I32_wrap_i64(p)<<(uint(b2)%32) | b2
	goto d
aS:
	b4 = 1
	m.StepsLeft = b - 1
	er = Fn4097(m, an, 2, b4)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == b4 {
		goto aV
	}
	g = er
	goto aT
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b5&16384 != 0 {
		goto aW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(eu))) = j
	if 4294967296 <= uint64(j) {
		goto aX
	}
	b8 = base.B2i32(base.I32_wrap_i64(j) != 0)
aY:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = b8
aZ:
	if p < 0 {
		goto a0
	}
a1:
	aS = g
	goto d
aW:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto a2
	}
	b6 = 0
a3:
	if 4294967296 <= uint64(j) {
		goto a4
	}
	b7 = b6
a5:
	*(*int32)(unsafe.Add(a, uint32(g))) = b5&-16744449 | b7
	goto aZ
a2:
	b6 = 32768
	goto a3
a4:
	b7 = 65536
	goto a5
aX:
	b8 = 2
	goto aY
a0:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ev & -8193
	goto a1
Y:
	b9 = 0
	eI = m.G1
	if eI == 2 {
		goto a6
	}
	q = ac
	ca = b9
	bt = 0
a7:
	eO = m.G1
	if eO == 2 {
		goto a8
	}
	cb = b9
a9:
	eV = m.G1
	if eV == 0 {
		goto ba
	}
	ao = ca
	k = bt
bb:
	eX = m.G1
	cd = 0
	if base.B2i32(eX == cd)|base.B2i32(cb == cd) != 0 {
		goto bc
	}
	h = ao
bd:
	e0 = m.G1
	if e0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		C = aU
		D = aV
		w = ac
		x = aD
		y = aE
		E = 3
		goto a
	}
	cj = aY
	goto Z
a6:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eM)))
	cD = *(*int64)(unsafe.Add(a, uint32(aW)))
	cE = *(*int64)(unsafe.Add(a, uint32(aW)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	q = cD
	ca = eN
	bt = cE
	goto a7
bf:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = q
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(aX)+12)) = k
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	aY = 0
	goto e
a8:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cb = eU
	goto a9
ba:
	if !(uint64(q+1073741824) <= 2147483647) {
		bu = q >> 63
		eW = *(*int32)(unsafe.Add(a, _consts[17]))
		ao = eW
		k = bu ^ q - bu
		goto bb
	}
	cc = 1
	aY = base.I32_wrap_i64(q)<<(uint(cc)%32) | cc
	goto e
bc:
	ce = 1
	m.StepsLeft = b - 1
	eY = Fn4097(m, ao, 2, ce)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == ce {
		goto bf
	}
	h = eY
	goto bd
be:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if cf&16384 != 0 {
		goto bg
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(e1))) = k
	if 4294967296 <= uint64(k) {
		goto bh
	}
	ci = base.B2i32(base.I32_wrap_i64(k) != 0)
bi:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ci
bj:
	if q < 0 {
		goto bk
	}
bl:
	aY = h
	goto e
bg:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bm
	}
	cg = 0
bn:
	if 4294967296 <= uint64(k) {
		goto bo
	}
	ch = cg
bp:
	*(*int32)(unsafe.Add(a, uint32(h))) = cf&-16744449 | ch
	goto bj
bm:
	cg = 32768
	goto bn
bo:
	ch = 65536
	goto bp
bh:
	ci = 2
	goto bi
bk:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e2 & -8193
	goto bl
aa:
	ck = aZ
	goto ab
ac:
	ap = 0
	ff = m.G1
	if ff == 2 {
		goto bq
	}
	c = L
	A = N
	cl = ap
	ar = ap
br:
	fo = m.G1
	if fo == 2 {
		goto bs
	}
	as = ap
bt:
	fv = m.G1
	if fv == 0 {
		goto bu
	}
	a1 = ap
	O = cl
bv:
	fx = m.G1
	if fx == 0 {
		goto bw
	}
	cp = a1
	B = ar
bx:
	fy = m.G1
	if fy == 0 {
		goto by
	}
bz:
	fA = m.G1
	cq = 0
	if base.B2i32(fA == cq)|base.B2i32(as == cq) != 0 {
		goto bA
	}
	a4 = B
bB:
	fD = m.G1
	if fD == 0 {
		au = c
		S = a4
		goto f
	}
	R = a4
g:
	fE = m.G1
	if fE == 0 {
		goto bC
	}
bD:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(as == 1) != 0 {
		goto bE
	}
	cr = R
bF:
	au = c
	S = cr
f:
	fI = m.G1
	if fI == 0 {
		goto bG
	}
	cs = au
	ct = S
bH:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(as == 2) != 0 {
		goto bI
	}
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fV = m.G1
	if fV == 1 {
		C = L
		D = N
		w = ae
		x = af
		y = ag
		E = 4
		goto a
	}
	a9 = cu
	goto ad
bq:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 16
	fj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(aq)))
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	c = fk
	A = fl
	cl = fn
	ar = fm
	goto br
h:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = a8
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = O
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	cu = 0
	goto m
bs:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	as = fu
	goto bt
bu:
	fw = m.G0
	cm = fw - 16
	m.G0 = cm
	a1 = base.B2i32(A&1 == 0)
	O = cm
	goto bv
bw:
	if a1 != 0 {
		co = ar
		goto n
	}
	P = A >> 1
	if P == 0 {
		cs = c
		ct = ar
		goto bH
	}
	a2 = 1
	if c&a2 == 0 {
		co = a2
		goto n
	}
	a3 = c >> 1
	if base.B2i32(a3 == -1073741824)&base.B2i32(P == -1) != 0 {
		au = a3
		S = a2
		goto f
	}
	Q = base.I32_rem_s(a3, P)
	if 0 < P {
		goto bL
	}
	if Q <= 0 {
		at = Q
		goto o
	}
bM:
	at = Q + P
o:
	cn = 1
	au = at
	S = at<<(uint(cn)%32) | cn
	goto f
n:
	cp = base.B2i32(c == 0)
	B = co
	goto bx
bL:
	if Q < 0 {
		goto bM
	}
	at = Q
	goto o
by:
	if cp != 0 {
		R = B
		goto g
	}
	if c&3 != 0 {
		R = B
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if fz&31 != 10 {
		R = B
		goto g
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	fB = Fn4184(m, c, A)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		a6 = c
		a7 = B
		a8 = 0
		goto h
	}
	a4 = fB
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(O))) = A
	goto bD
bE:
	a5 = 1
	m.StepsLeft = b - 1
	fG = Fn10737(m, c, 37, a5, O)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == a5 {
		a6 = c
		a7 = R
		a8 = a5
		goto h
	}
	cr = fG
	goto bF
bG:
	m.G0 = O + 16
	cu = S
	goto m
bI:
	m.StepsLeft = b - 1
	Fn7294(m)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		a6 = cs
		a7 = ct
		a8 = 2
		goto h
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn10231(m, J, a9)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		C = a9
		D = N
		w = ae
		x = af
		y = ag
		E = 5
		goto a
	}
	goto k
	goto k
}
func Fn10442(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	b := m.M
	var d, T, ap, a, x, c, U, y, V, z, n, W, A, o, X, B int32
	var p, Y, q, e, Z, aa, k, C, ab, D, ac, E, r, ad, F, s int32
	var ae, G, t, af, H, f, ag, ah, u, v, ai, aj, ak, I, J, w int32
	var K, l, aq, L, g, ar, N, h, as, O, i, at, P, Q, al, am int32
	var an, ao int32
	var R, S int64
	_, _, _, _ = aq, ar, as, at
	m.StepsLeft = j - 1
	d = Fn12590(m, 28)
	b = m.M
	j = m.StepsLeft
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = j
	return d
e:
	*(*int32)(unsafe.Add(b, uint32(d+12))) = 0
	*(*int64)(unsafe.Add(b, uint32(d+4))) = 8589934593
	R = base.I64_reinterpret_f64(l0)
	T = base.I32_wrap_i64(int64(uint64(R)>>32)) & 1048575
	S = int64(uint64(R&9218868437227405312) >> 52)
	ap = base.B2i32(S == 0)
	if S == 0 {
		goto g
	}
	a = T | 1048576
h:
	x = d + 20
	c = base.I32_wrap_i64(R)
	if c != 0 {
		goto i
	}
	if a&7 != 0 {
		goto j
	}
	ac = a & 65528
	if ac != 0 {
		goto k
	}
	E = 16
l:
	if ac != 0 {
		goto m
	}
	r = int32(uint32(a) >> 16)
n:
	ad = r & 255
	if ad != 0 {
		goto o
	}
	F = E | 8
p:
	if ad != 0 {
		goto q
	}
	s = int32(uint32(r) >> 8)
r:
	ae = s & 15
	if ae != 0 {
		goto s
	}
	G = F | 4
t:
	if ae != 0 {
		goto u
	}
	t = int32(uint32(s) >> 4)
v:
	af = t & 3
	if af != 0 {
		goto w
	}
	H = G | 2
x:
	if af != 0 {
		goto y
	}
	f = int32(uint32(t) >> 2)
z:
	if f&1 != 0 {
		goto A
	}
	if f != 0 {
		goto B
	}
	ag = 32
C:
	if f != 0 {
		goto D
	}
	ah = a
E:
	u = ag
	v = ah
a:
	ai = 1
	*(*int32)(unsafe.Add(b, uint32(d+16))) = ai
	*(*int32)(unsafe.Add(b, uint32(d+20))) = v
	w = u + 32
	K = ai
F:
	if ap == 0 {
		goto G
	}
	l = *(*int32)(unsafe.Add(b, uint32(x+K<<2-4)))
	aq = base.B2i32(uint32(l) < 65536)
	if uint32(l) < 65536 {
		goto H
	}
	L = 0
I:
	if uint32(l) < 65536 {
		goto J
	}
	g = l
K:
	ar = base.B2i32(uint32(g) < 16777216)
	if uint32(g) < 16777216 {
		goto L
	}
	N = L
M:
	if uint32(g) < 16777216 {
		goto N
	}
	h = g
O:
	as = base.B2i32(uint32(h) < 268435456)
	if uint32(h) < 268435456 {
		goto P
	}
	O = N
Q:
	if uint32(h) < 268435456 {
		goto R
	}
	i = h
S:
	at = base.B2i32(uint32(i) < 1073741824)
	if uint32(i) < 1073741824 {
		goto T
	}
	P = O
U:
	if uint32(i) < 1073741824 {
		goto V
	}
	Q = i
W:
	if uint32(Q) < 1073741824 {
		goto X
	}
	al = P + 1
Y:
	if Q < 0 {
		goto Z
	}
	am = al
aa:
	an = K<<5 - am
	ao = w - 1074
ab:
	*(*int32)(unsafe.Add(b, uint32(l1))) = ao
	*(*int32)(unsafe.Add(b, uint32(l2))) = an
	goto f
g:
	a = T
	goto h
b:
	if I != 0 {
		goto ac
	}
	J = 1
ad:
	*(*int32)(unsafe.Add(b, uint32(d+16))) = J
	*(*int32)(unsafe.Add(b, uint32(d+24))) = I
	w = ak
	K = J
	goto F
c:
	*(*int32)(unsafe.Add(b, uint32(x))) = aj
	ak = 0
	I = a
	goto b
i:
	if c&7 != 0 {
		goto ae
	}
	V = c & 65528
	if V != 0 {
		goto af
	}
	z = 16
ag:
	if V != 0 {
		goto ah
	}
	n = int32(uint32(c) >> 16)
ai:
	W = n & 255
	if W != 0 {
		goto aj
	}
	A = z | 8
ak:
	if W != 0 {
		goto al
	}
	o = int32(uint32(n) >> 8)
am:
	X = o & 15
	if X != 0 {
		goto an
	}
	B = A | 4
ao:
	if X != 0 {
		goto ap
	}
	p = int32(uint32(o) >> 4)
aq:
	Y = p & 3
	if Y != 0 {
		goto ar
	}
	q = B | 2
as:
	if Y != 0 {
		goto at
	}
	e = int32(uint32(p) >> 2)
au:
	if e&1 == 0 {
		goto av
	}
	if q == 0 {
		aj = e
		goto c
	}
	k = q
	C = e
d:
	*(*int32)(unsafe.Add(b, uint32(x))) = int32(int64(a<<(uint(32-k)%32)) | int64(C))
	ak = k
	I = int32(uint32(a) >> (uint(k) % 32))
	goto b
ae:
	if c&1 != 0 {
		goto aw
	}
	U = 2
	if c&U != 0 {
		goto ax
	}
	y = U
ay:
	k = y
	C = int32(uint32(c) >> (uint(y) % 32))
	goto d
aw:
	aj = c
	goto c
ax:
	y = 1
	goto ay
af:
	z = 0
	goto ag
ah:
	n = c
	goto ai
aj:
	A = z
	goto ak
al:
	o = n
	goto am
an:
	B = A
	goto ao
ap:
	p = o
	goto aq
ar:
	q = B
	goto as
at:
	e = p
	goto au
av:
	if e != 0 {
		goto az
	}
	Z = 32
aA:
	if e != 0 {
		goto aB
	}
	aa = c
aC:
	k = Z
	C = aa
	goto d
az:
	Z = q + 1
	goto aA
aB:
	aa = int32(uint32(e) >> 1)
	goto aC
j:
	if a&1 != 0 {
		u = 0
		v = a
		goto a
	}
	ab = 2
	if a&ab != 0 {
		goto aD
	}
	D = ab
aE:
	u = D
	v = int32(uint32(a) >> (uint(D) % 32))
	goto a
aD:
	D = 1
	goto aE
k:
	E = 0
	goto l
m:
	r = a
	goto n
o:
	F = E
	goto p
q:
	s = r
	goto r
s:
	G = F
	goto t
u:
	t = s
	goto v
w:
	H = G
	goto x
y:
	f = t
	goto z
A:
	u = H
	v = f
	goto a
B:
	ag = H + 1
	goto C
D:
	ah = int32(uint32(f) >> 1)
	goto E
ac:
	J = 2
	goto ad
G:
	an = 53 - w
	ao = base.I32_wrap_i64(S) + w - 1075
	goto ab
H:
	L = 16
	goto I
J:
	g = l << 16
	goto K
L:
	N = L | 8
	goto M
N:
	h = g << 8
	goto O
P:
	O = N | 4
	goto Q
R:
	i = h << 4
	goto S
T:
	P = O | 2
	goto U
V:
	Q = i << 2
	goto W
X:
	al = 32
	goto Y
Z:
	am = P
	goto aa
}
func Fn10450(m *base.Module, l0 int32) int32 {
	var k, d, a, l, e, b, n, f, c, o, g, h, i, j int32
	_, _, _, _ = k, l, n, o
	k = base.B2i32(uint32(l0) < 65536)
	if uint32(l0) < 65536 {
		d = 16
	} else {
		d = 0
	}
	if uint32(l0) < 65536 {
		a = l0 << 16
	} else {
		a = l0
	}
	l = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		e = d | 8
	} else {
		e = d
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	n = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		f = e | 4
	} else {
		f = e
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	o = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		g = f | 2
	} else {
		g = f
	}
	if uint32(c) < 1073741824 {
		h = c << 2
	} else {
		h = c
	}
	if uint32(h) < 1073741824 {
		i = 32
	} else {
		i = g + 1
	}
	if h < 0 {
		j = g
	} else {
		j = i
	}
	return j
}
func Fn10538(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bA, bB, bC, bD, bE, c, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, f, q, au, av, aw, ax, ay, az, aA, aB, bP, bQ, bR, bS, bT int32
	var bU, bV, k, bW, bX, g, S, bY, T, aC, U, aD, bZ, H, b0, V int32
	var b1, b2, aE, aF, aG, aH, b3, r, aI, b4, aJ, aK, aL, aM, aN, aO int32
	var b5, aP, b6, W, h, X, s, l, I, J, j, n, b7, aQ, b8, b9 int32
	var i, ca, cb, aR, cc, cd, ce, cf, cg, aS, ch, ci, K, aT, cj, ck int32
	var Y, cl, cm, cn, co, cp, cq, cr, cs, aU, ct, cu, aV, cv, cw, cx int32
	var cy, cz, cA, cB, aW, cC, cD, cE, aX, aY, cF, o, cG, t, cH, cI int32
	var u, cJ, v, cK, cL, cM, cN, cO, L, cP, cQ, cR, cS, w, aZ, a0 int32
	var a1, cT, cU, cV, cW, cX, cY, cZ, a2, c0, c1, a3, a4, a5, a6, c2 int32
	var a7, a8, a9, c3, c4, c5, Z, ba, aa, ab, ac, bb, bc, ad, c6, bd int32
	var c7, c8, c9, da, db, dc, dd, de, N, df, dg, dh, be, di, ae, dj int32
	var O, af, dk, bf, dl, P, ag, dm, dn, do, bg, dp, dq, dr, bh, bi int32
	var bj, bk, ah, p, ai, aj, ds, bl, dt, ak, du, bm, al, am, bn, dv int32
	var x, dw, dx, Q, dy, dz, an, dA, ao, bo, ap, bp, dB, R, dC, aq int32
	var dD, dE, bq, br, bs, dF, dG, ar, bt, dH, bu, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, as, dQ, dR, dS, dT, dU, dV, dW, bv, dX, bw, dY, at int32
	var dZ, bx, by, d0, d1, d2, d3, d4, d5, d6, bz, d7, d8, d9, ea, eb int32
	var ec, ed, ee, y, z, A, B, C, D, E, F, G, ef, eg, eh, ei int32
	var ej, ek, d, el, em, en int32
	e = 0
	bA = m.G1
	if bA == 2 {
		goto h
	}
	f = l0
	q = l1
	au = e
	av = e
	aw = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
i:
	bP = m.G1
	if bP == 2 {
		goto j
	}
	k = e
k:
	bW = m.G1
	if bW == 0 {
		goto l
	}
	h = au
	X = av
	s = aw
	l = ax
	I = ay
	J = az
	j = aA
	n = aB
m:
	b7 = m.G1
	aQ = 0
	if base.B2i32(b7 == aQ)|base.B2i32(k == aQ) != 0 {
		goto n
	}
	i = X
o:
	ca = m.G1
	if ca == 0 {
		goto p
	}
q:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	o = I
s:
	cG = m.G1
	if cG != 0 {
		goto t
	}
	t = base.B2i32(o == 0)
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
	u = q
w:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	ae = l
y:
	dj = m.G1
	if dj == 0 {
		bk = f
		ah = u
		p = i
		ai = ae
		aj = n
		goto z
	}
	O = u
	af = ae
A:
	dk = m.G1
	if dk == 0 {
		goto B
	}
	P = i
	ag = n
C:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	bg = f
E:
	dp = m.G1
	if dp == 0 {
		goto F
	}
	bh = O
	bi = P
	bj = ag
G:
	bk = bg
	ah = bh
	p = bi
	ai = af
	aj = bj
z:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	ar = bk
	bt = j
I:
	dH = m.G1
	if ar != 0 {
		goto J
	}
	bu = 1
K:
	if bu != 0 {
		goto L
	}
M:
	ee = m.G1
	if ee == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
h:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 40
	bE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = bF
	q = bO
	au = bG
	av = bH
	aw = bI
	ax = bK
	ay = bJ
	az = bL
	aA = bM
	aB = bN
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = G
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 40
	m.StepsLeft = b
	return
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	k = bV
	goto k
l:
	bX = m.G0
	g = bX - 32
	m.G0 = g
	S = 0
	bY = m.G0
	T = bY - 16
	m.G0 = T
	aC = *(*int32)(unsafe.Add(a, _consts[62]))
	if aC == S {
		goto P
	}
	H = aC
Q:
	if H != 0 {
		goto R
	}
S:
	V = H
d:
	m.StepsLeft = b - 1
	b1 = Fn5502(m, V)
	a = m.M
	b = m.StepsLeft
	aE = b1
T:
	aF = 16
	aG = aE + aF
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	b3 = aH | 8
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(b3)
	m.G0 = T + aF
	r = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	aI = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[62]))
	if b4 != aI {
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 10
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aJ
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(r+aK)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aM+aK)))
	aP = base.B2i32(aO != b5)
	if aP == aJ {
		goto U
	}
	W = aI
V:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	h = g
	X = W
	s = r
	l = 0
	I = aP
	J = aO
	j = aH << 28 >> 31 & 6
	n = aL
	goto m
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(H+328)))
	aE = b2
	goto T
P:
	m.StepsLeft = b - 1
	U = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	if U == 0 {
		V = S
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if aD == 0 {
		V = S
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	H = bZ
	goto Q
R:
	b0 = *(*int32)(unsafe.Add(a, _consts[64]))
	if b0 == 0 {
		goto W
	}
	goto S
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(aN+48)))
	W = b6
	goto V
n:
	m.StepsLeft = b - 1
	b8 = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		y = f
		z = q
		A = X
		B = l
		C = I
		D = J
		E = j
		F = n
		G = 0
		goto a
	}
	i = b8
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98]))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	goto q
r:
	aR = 0
	cc = m.G1
	if cc == 2 {
		goto X
	}
	K = i
	aT = aR
Y:
	cj = m.G0
	ck = m.G1
	if ck != 0 {
		goto Z
	}
	Y = cj
aa:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto ab
	}
	aU = aR
ac:
	if base.B2i32(cl == 0)|base.B2i32(aU == 0) != 0 {
		goto ad
	}
	aV = K
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 1
	cF = m.G1
	if cF == aY {
		y = f
		z = q
		A = i
		B = l
		C = I
		D = J
		E = j
		F = n
		G = aY
		goto a
	}
	o = aX
	goto s
ag:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = K
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = Y
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	aX = 0
	goto e
X:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	K = ch
	aT = ci
	goto Y
Z:
	Y = aT
	goto aa
ab:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aU = cs
	goto ac
ad:
	m.StepsLeft = b - 1
	ct = Fn12260(m, K)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ag
	}
	aV = ct
	goto ae
af:
	m.G0 = Y
	aX = aV
	goto e
t:
	t = J
	goto u
v:
	if t != 0 {
		O = q
		af = l
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	u = cI
	goto w
x:
	v = 0
	cK = m.G1
	if cK == 2 {
		goto ah
	}
	w = u
	aZ = v
	a0 = v
	a1 = v
ai:
	cT = m.G1
	if cT == 2 {
		goto aj
	}
	a2 = v
ak:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto al
	}
	a3 = 12
	a4 = *(*int32)(unsafe.Add(a, uint32(w+a3)))
	a5 = 16
	a6 = a4 + a5
	c2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(w+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+a5)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a9+44)))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8+a3)))
	if c3 == c4 {
		goto am
	}
	Z = a7
an:
	ba = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	aa = c2
	ab = ba
	ac = Z
	bb = base.B2i32(Z == ba)
ao:
	if bb != 0 {
		goto ap
	}
	bc = 1
aq:
	ad = 0
	c6 = m.G1
	if base.B2i32(c6 == ad)|base.B2i32(a2 == ad) != 0 {
		goto ar
	}
	bd = ad
as:
	if bd != 0 {
		goto at
	}
au:
	c8 = m.G1
	if c8 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	di = m.G1
	if di == 1 {
		y = f
		z = u
		A = i
		B = l
		C = o
		D = t
		E = j
		F = n
		G = 2
		goto a
	}
	ae = be
	goto y
ah:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = cP
	aZ = cS
	a0 = cQ
	a1 = cR
	goto ai
aw:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(N))) = w
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aa
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	be = 0
	goto f
aj:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a2 = cZ
	goto ak
al:
	aa = aZ
	ab = a0
	ac = a1
	bb = v
	goto ao
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(a9+48)))
	Z = c5
	goto an
ap:
	bc = c0
	goto aq
ar:
	bd = bc
	goto as
at:
	m.StepsLeft = b - 1
	Fn11346(m, w, ab, ac)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aw
	}
	goto au
av:
	be = aa
	goto f
B:
	bf = h + 4
	*(*int32)(unsafe.Add(a, uint32(s+12))) = bf
	dl = *(*int32)(unsafe.Add(a, _consts[99]))
	P = dl
	ag = bf
	goto C
D:
	m.StepsLeft = b - 1
	dn = Fn9301(m, P, f, O)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		y = f
		z = O
		A = P
		B = af
		C = o
		D = t
		E = j
		F = ag
		G = 3
		goto a
	}
	bg = dn
	goto E
F:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bh = s
	bi = dq
	bj = dr
	goto G
H:
	bl = j & -3
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = aj
	dt = m.G0
	ak = dt - 16
	m.G0 = ak
	if p == 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, _consts[65]))
	if du != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn12592(m, p)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = ak + 16
	dz = *(*int32)(unsafe.Add(a, _consts[62]))
	if dz != 0 {
	}
	if bl == 0 {
		goto ay
	}
az:
	ar = base.B2i32(o == 0)
	bt = bl
	goto I
ax:
	bm = *(*int32)(unsafe.Add(a, _consts[62]))
	if bm == 0 {
		goto aA
	}
	x = bm
aB:
	if x == 0 {
		Q = x
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, _consts[64]))
	if dw != 0 {
		Q = x
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn5620(m, dx, p)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	dy = Fn5502(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, dy, p)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	m.StepsLeft = b - 1
	al = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	am = 0
	if al == am {
		Q = am
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if bn == 0 {
		Q = am
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	x = dv
	goto aB
ay:
	an = 0
	dA = m.G0
	ao = dA - 16
	m.G0 = ao
	bo = *(*int32)(unsafe.Add(a, _consts[62]))
	if bo == an {
		goto aC
	}
	R = bo
aD:
	if R != 0 {
		goto aE
	}
aF:
	aq = R
g:
	m.StepsLeft = b - 1
	dD = Fn5502(m, aq)
	a = m.M
	b = m.StepsLeft
	bq = dD
aG:
	br = 16
	bs = bq + br
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	dG = dF & 65527
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(dG)
	m.G0 = ao + br
	goto az
aH:
	dE = *(*int32)(unsafe.Add(a, uint32(R+328)))
	bq = dE
	goto aG
aC:
	m.StepsLeft = b - 1
	ap = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ap
	if ap == 0 {
		aq = an
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if bp == 0 {
		aq = an
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	R = dB
	goto aD
aE:
	dC = *(*int32)(unsafe.Add(a, _consts[64]))
	if dC == 0 {
		goto aH
	}
	goto aF
J:
	bu = dH
	goto K
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(k == 4) != 0 {
		goto aI
	}
aJ:
	ed = m.G1
	if ed == 0 {
		goto aK
	}
	goto M
aI:
	dJ = m.G1
	if dJ == 2 {
		goto aL
	}
	as = s
aM:
	dQ = m.G1
	if dQ == 2 {
		goto aN
	}
	bv = 0
aO:
	dX = m.G1
	if dX == 0 {
		goto aP
	}
	at = as
aQ:
	dZ = m.G1
	bx = 0
	if base.B2i32(dZ == bx)|base.B2i32(bv == bx) != 0 {
		goto aR
	}
aS:
	d1 = m.G1
	if d1 == 0 {
		goto aT
	}
aU:
	ec = m.G1
	if ec == 1 {
		y = ar
		z = ah
		A = p
		B = ai
		C = o
		D = t
		E = bt
		F = aj
		G = 4
		goto a
	}
	goto aJ
aL:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	as = dP
	goto aM
aV:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + bz
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = at
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + bz
	goto aU
aN:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bv = dW
	goto aO
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(bw+16))) = ai
	dY = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	at = dY
	goto aQ
aR:
	by = 1
	m.StepsLeft = b - 1
	Fn12261(m, at, by)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == by {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = h + 32
	goto O
}
func Fn10845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ao, ap, aq, ar, as, i, at, au, av, aw, ax, o, p, F, G int32
	var H, ay, az, aA, aB, aC, aD, aE, w, aF, aG, I, J, g, aH, K int32
	var aI, L, aJ, aK, x, j, h, aL, N, aM, O, aN, aO, y, q, f int32
	var d, e, z, k, aP, aQ, P, Q, aR, r, aS, R, aT, aU, S, aV int32
	var aW, T, aX, aY, U, aZ, a0, s, t, a1, V, a2, a3, A, a4, W int32
	var B, a5, X, a6, a7, Y, u, a8, Z, a9, ba, aa, bb, bc, C, D int32
	var bd, be, bf, bg, bh, bi, bj, ab, bk, bl, E, v, bm, bn, bo, bp int32
	var bq, br, bs, ac, bt, bu, ad, bv, ae, bw, bx, by, bz, bA, bB, bC int32
	var bD, af, bE, bF, bG, ag, bH, bI, ah, ai, bJ, aj, bK, bL, ak, c int32
	var bM, al, am, an, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV int32
	n = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	o = l0
	p = l1
	F = n
	G = n
	H = n
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	w = n
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	f = o
	d = p
	e = F
	z = G
	k = H
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	r = z
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	s = f
	t = d
p:
	a1 = m.G1
	V = 0
	if base.B2i32(a1 == V)|base.B2i32(w == V) != 0 {
		goto q
	}
	A = s
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	W = A
	B = t
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	Y = W
	u = B
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	C = Y
	D = u
x:
	bd = m.G1
	if bd == 0 {
		goto y
	}
z:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(w == 1) != 0 {
		goto A
	}
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	ah = C
	ai = D
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	ak = ah
F:
	c = ak
a:
	bM = m.G1
	if bM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	o = at
	p = ax
	F = au
	G = av
	H = aw
	goto h
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = an
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	w = aE
	goto j
k:
	aG = m.G0
	I = aG - 16
	m.G0 = I
	J = 0
	if o == J {
		j = J
		goto b
	}
	g = o
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aH&15 - 6 {
	case 0:
		goto I
	default:
		j = g
	case 5:
		goto J
	}
b:
	if p != 0 {
		goto K
	}
L:
	q = 0
d:
	f = 1
	d = q
	e = j
	z = base.B2i32(q == j)
	k = I
	goto l
M:
	j = 0
	goto b
e:
	if x != 0 {
		g = x
		goto H
	}
	goto M
I:
	L = 8
	aJ = *(*int32)(unsafe.Add(a, uint32(g+L)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+L)))
	x = aK
	goto e
J:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if K == 0 {
		j = g
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K+8)))
	x = aI
	goto e
K:
	h = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aL&15 - 6 {
	case 0:
		goto O
	default:
		q = h
		goto d
	case 5:
		goto P
	}
Q:
	goto L
f:
	if y != 0 {
		h = y
		goto N
	}
	goto Q
O:
	O = 8
	aN = *(*int32)(unsafe.Add(a, uint32(h+O)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+O)))
	y = aO
	goto f
P:
	N = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if N == 0 {
		q = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N+8)))
	y = aM
	goto f
m:
	if z != 0 {
		c = f
		goto a
	}
	if e == 0 {
		goto R
	}
	if d == 0 {
		goto S
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = 15
	Q = aQ & P
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Q != aR&P {
		goto T
	}
	r = Q
	goto n
R:
	c = 0
	goto a
S:
	c = 0
	goto a
T:
	c = 0
	goto a
o:
	switch r {
	case 0:
		ah = f
		ai = d
		goto D
	case 1:
		goto U
	case 2, 3:
		goto V
	case 4:
	case 5, 7, 8:
		c = f
		goto a
	default:
		C = f
		D = d
		goto x
	case 9:
		Y = f
		u = d
		goto v
	case 10:
		W = f
		B = d
		goto t
	}
	U = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(d+U)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e+U)))
	s = a0
	t = aZ
	goto p
V:
	T = 8
	aX = *(*int32)(unsafe.Add(a, uint32(e+T)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+T)))
	c = base.B2i32(aX == aY)
	goto a
U:
	R = 8
	aT = *(*int32)(unsafe.Add(a, uint32(e+R)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+R)))
	if aT != aU {
		c = 0
		goto a
	}
	S = 16
	aV = *(*int32)(unsafe.Add(a, uint32(e+S)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+S)))
	c = base.B2i32(aV == aW)
	goto a
q:
	m.StepsLeft = b - 1
	a2 = Fn7985(m, s, t)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		al = s
		am = t
		an = 0
		goto c
	}
	A = a2
	goto r
s:
	c = base.B2i32(A&-3 != 0)
	goto a
u:
	X = 32
	a6 = *(*int32)(unsafe.Add(a, uint32(e+X)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B+X)))
	c = base.B2i32(a6 == a7)
	goto a
w:
	Z = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	ba = *(*int32)(unsafe.Add(a, uint32(u+Z)))
	if a9 != ba {
		c = 0
		goto a
	}
	aa = 12
	bb = *(*int32)(unsafe.Add(a, uint32(e+aa)))
	bc = *(*int32)(unsafe.Add(a, uint32(u+aa)))
	c = base.B2i32(bb == bc)
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	goto z
A:
	bf = m.G1
	if bf == 2 {
		goto W
	}
	E = 16907557
	v = k
X:
	bm = m.G1
	if bm == 2 {
		goto Y
	}
	ac = 0
Z:
	bt = m.G1
	if bt == 0 {
		goto aa
	}
ab:
	bv = m.G1
	ae = 0
	if base.B2i32(bv == ae)|base.B2i32(ac == ae) != 0 {
		goto ac
	}
ad:
	bx = m.G1
	if bx == 0 {
		goto ae
	}
af:
	ag = 1
	bH = m.G1
	if bH == ag {
		al = C
		am = D
		an = ag
		goto c
	}
	goto B
W:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	bl = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	E = bk
	v = bl
	goto X
ag:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	goto af
Y:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ac = bs
	goto Z
aa:
	bu = m.G0
	ad = bu - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = v
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4987(m, E, v)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ag
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aj = 8
	bK = *(*int32)(unsafe.Add(a, uint32(e+aj)))
	bL = *(*int32)(unsafe.Add(a, uint32(ai+aj)))
	ak = base.B2i32(bK == bL)
	goto F
G:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn10926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, x int32
	var y, f, ad, ae, af, ag, j, aZ, a0, a1, a2, a3, a4, a5, k, a6 int32
	var a7, L, ah, l, z, N, n, a8, ai, o, d, a9, aj, ba, ak, al int32
	var bb, bc, c, bd, am, be, h, A, bf, an, O, P, bg, ao, bh, bi int32
	var bj, ap, p, B, bk, bl, aq, Q, bm, bn, C, D, E, bo, ar, bp int32
	var bq, R, br, F, G, H, bs, bt, as, bu, bv, bw, bx, by, at, bz int32
	var bA, S, au, bB, bC, bD, bE, bF, bG, bH, av, bI, bJ, I, bK, T int32
	var U, bL, aw, bM, bN, bO, bP, bQ, bR, bS, bT, ax, bU, bV, bW, bX int32
	var bY, V, W, X, Y, bZ, ay, az, aA, aB, Z, aa, aC, ab, b0, aD int32
	var aE, b1, aF, aG, aH, J, aI, ac, q, K, b2, b3, aJ, b4, b5, aK int32
	var aL, b6, r, s, t, u, v, w, b7, b8, b9, ca, cb, cc, g, cd int32
	var ce, cf int32
	i = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	x = l0
	y = l1
	f = l2
	ad = i
	ae = i
	af = i
	ag = i
	j = i
e:
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	k = i
g:
	a6 = m.G1
	if a6 == 0 {
		goto h
	}
	l = ad
	z = ae
	N = af
	n = ag
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	o = z
	d = N
k:
	a9 = m.G1
	if o != 0 {
		goto l
	}
	aj = 1
m:
	if aj != 0 {
		goto n
	}
	F = f
	G = l
	H = o
o:
	bs = m.G1
	if base.B2i32(bs == 0)&base.B2i32(uint32(d) < 1073741824) != 0 {
		Z = F
		aa = G
		aC = H
		ab = d
		goto p
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 3) != 0 {
		goto q
	}
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	V = F
	W = G
	X = H
	Y = d
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	Z = V
	aa = W
	aC = X
	ab = Y
p:
	b0 = m.G1
	if b0 != 0 {
		goto v
	}
	aD = ab << 2
	aE = aa - (aD+15)&-16
	m.G0 = aE
	b1 = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	aF = aE
	aG = aD
	aH = b1
w:
	J = aF
	aI = aC
	ac = ab
	q = aG
	K = aH
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
z:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(k == 4) != 0 {
		goto A
	}
	aK = K
B:
	aL = aK
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 32
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aR
	y = aY
	f = aS
	ad = aT
	ae = aU
	af = aV
	ag = aW
	j = aX
	goto e
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = w
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 32
	m.StepsLeft = b
	return 0
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto g
h:
	a7 = m.G0
	L = a7 - 16
	m.G0 = L
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	l = L
	z = ah & 8192
	N = ah
	n = L
	goto i
j:
	if z != 0 {
		V = f
		W = l
		X = z
		Y = N
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+12)))
	o = base.B2i32(ai < 256)
	d = ai
	goto k
l:
	aj = a9
	goto m
n:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(k == ak) != 0 {
		goto E
	}
	c = f
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	h = l
	A = o
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
	P = A
J:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	ap = h
N:
	p = ap
	B = P
b:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	C = c
	D = p
	E = B
P:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 2) != 0 {
		goto Q
	}
	R = C
R:
	br = m.G1
	if br == 0 {
		goto S
	}
	F = R
	G = D
	H = E
	goto o
E:
	al = 0
	m.StepsLeft = b - 1
	bb = Fn3918(m, f, al, d)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		r = f
		s = l
		t = o
		u = d
		v = j
		w = al
		goto a
	}
	c = bb
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = am
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	h = be
	A = base.B2i32(c == am)
	goto H
I:
	if A != 0 {
		p = h
		B = A
		goto b
	}
	an = c & 3
	if an != 0 {
		p = h
		B = an
		goto b
	}
	O = h & 2048
	if O != 0 {
		p = h
		B = O
		goto b
	}
	P = O
	goto J
K:
	m.StepsLeft = b - 1
	Fn10463(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bh = m.G1
	if bh == ao {
		r = c
		s = h
		t = P
		u = d
		v = j
		w = ao
		goto a
	}
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bj
	goto N
O:
	if p&8192 != 0 {
		goto T
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aq = bl
U:
	Q = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	bm = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	C = aq
	D = Q
	E = bn
	goto P
T:
	aq = c + 12
	goto U
Q:
	ar = 1
	m.StepsLeft = b - 1
	bp = Fn10924(m, D, x, y, d, C, ar, E)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == ar {
		r = C
		s = D
		t = E
		u = d
		v = j
		w = 2
		goto a
	}
	R = bp
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 8
	aL = R
	goto C
q:
	as = 0
	bu = m.G1
	if bu == 2 {
		goto V
	}
	S = 4
	au = as
W:
	bB = m.G1
	if bB == 2 {
		goto X
	}
	av = as
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	T = S
	U = au
aa:
	bL = m.G1
	aw = 0
	if base.B2i32(bL == aw)|base.B2i32(av == aw) != 0 {
		goto ab
	}
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
ae:
	bX = m.G1
	if bX == 1 {
		r = F
		s = G
		t = H
		u = d
		v = j
		w = 3
		goto a
	}
	goto r
V:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	S = bz
	au = bA
	goto W
af:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = T
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = U
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto ae
X:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	av = bH
	goto Y
Z:
	bJ = m.G0
	I = bJ - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I))) = S
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	T = bK
	U = I
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4959(m, T, 16960390, U)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ay = 15
	az = int32(uint32(Y)>>(uint(ay)%32)) & 127
	aA = az << 2
	aB = W - (aA+ay)&1008
	m.G0 = aB
	J = aB
	aI = X
	ac = az
	q = aA
	K = V + 12
	goto x
v:
	aF = aa
	aG = j
	aH = Z
	goto w
y:
	if q == 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	base.MemoryCopy(m, J, K, q)
c:
	goto z
A:
	aJ = 1
	m.StepsLeft = b - 1
	b4 = Fn10770(m, x, y, ac, J, aJ)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aJ {
		r = K
		s = J
		t = aI
		u = ac
		v = q
		w = 4
		goto a
	}
	aK = b4
	goto B
D:
	m.G0 = n + 16
	m.StepsLeft = b
	return aL
}
func Fn11034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, n, G, o, ao, aT int32
	var aU, aV, aW, aX, aY, aZ, e, a0, a1, H, a2, ap, I, a3, a4, a5 int32
	var a6, a7, p, a8, a9, ba, bb, J, j, aq, ar, bc, bd, be, bf, bg int32
	var bh, bi, K, bj, bk, as, bl, k, L, bm, at, bn, bo, N, bp, q int32
	var bq, O, br, bs, au, bt, av, aw, bu, bv, bw, bx, by, bz, r, bA int32
	var bB, bC, ax, bD, d, bE, i, bF, P, Q, bG, bH, ay, bI, s, bJ int32
	var az, bK, R, S, bL, bM, bN, t, bO, aA, bP, T, U, bQ, bR, bS int32
	var u, bT, aB, bU, V, W, bV, aC, bW, bX, v, bY, aD, bZ, X, Y int32
	var b0, b1, b2, w, b3, aE, b4, Z, aa, b5, b6, b7, ab, b8, c, b9 int32
	var ca, cb, cc, cd, ce, ac, cf, cg, ch, x, y, ad, ci, cj, ck, cl int32
	var cm, cn, co, z, cp, aF, cq, cr, A, cs, aG, ct, cu, cv, cw, cx int32
	var ae, af, cy, cz, cA, cB, cC, cD, ag, cE, cF, cG, cH, cI, cJ, aH int32
	var ah, cK, cL, cM, cN, cO, cP, ai, cQ, cR, cS, B, C, aj, cT, cU int32
	var cV, cW, cX, cY, cZ, D, c0, aI, c1, c2, E, c3, aJ, c4, c5, c6 int32
	var c7, c8, ak, al, c9, da, db, dc, dd, de, am, df, dg, dh, di, dj int32
	var f, g, h, dk, dl, dm, dn, do, dp, F, dq, dr, ds int32
	_, _ = cv, c6
	an = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	n = l0
	G = l1
	o = l2
	ao = an
j:
	aT = m.G1
	if aT == 2 {
		goto k
	}
	e = an
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	H = ao
n:
	a2 = m.G1
	ap = 0
	if base.B2i32(a2 == ap)|base.B2i32(e == ap) != 0 {
		goto o
	}
	d = n
p:
	bE = m.G1
	if bE != 0 {
		goto q
	}
	i = o - 1
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	Q = i
t:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	s = Q
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	az = s
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	S = az
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	t = S
B:
	bO = m.G1
	if bO == 0 {
		goto C
	}
	aA = t
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	U = aA
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	u = U
H:
	bT = m.G1
	if bT == 0 {
		goto I
	}
	aB = u
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	W = aB
L:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	v = W
N:
	bY = m.G1
	if bY == 0 {
		goto O
	}
	aD = v
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	Y = aD
R:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	w = Y
T:
	b3 = m.G1
	if b3 == 0 {
		goto U
	}
	aE = w
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	aa = aE
X:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	ab = aa
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
ab:
	c = ab
a:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	cI = m.G1
	if cI == 0 {
		goto ae
	}
	ah = c
af:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	dj = m.G1
	if dj == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aP
	G = aS
	o = aQ
	ao = aR
	goto j
b:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = h
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = H
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	m.StepsLeft = b
	return 0
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	e = aZ
	goto l
m:
	a1 = *(*int32)(unsafe.Add(a, _consts[100]))
	H = a1
	goto n
o:
	I = 0
	a3 = m.G1
	if a3 == 2 {
		goto aj
	}
	J = H
	j = n
	aq = I
	ar = I
ak:
	bc = m.G1
	if bc == 2 {
		goto al
	}
	K = I
am:
	bj = m.G1
	if bj == 0 {
		goto an
	}
	k = aq
	L = ar
ao:
	bm = m.G1
	at = 0
	if base.B2i32(bm == at)|base.B2i32(K == at) != 0 {
		goto ap
	}
	N = j
aq:
	bp = m.G1
	if bp == 0 {
		goto ar
	}
	q = N
as:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(K == 1) != 0 {
		goto at
	}
	au = q
au:
	bt = m.G1
	if bt == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bD = m.G1
	if bD == 1 {
		f = n
		g = o
		h = 0
		goto b
	}
	d = ax
	goto p
aj:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = a8
	j = bb
	aq = a9
	ar = ba
	goto ak
f:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	ax = 0
	goto e
al:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	K = bi
	goto am
an:
	bk = m.G0
	as = bk - 16
	m.G0 = as
	m.StepsLeft = b - 1
	bl = Fn12576(m, j)
	a = m.M
	b = m.StepsLeft
	k = as
	L = bl
	goto ao
ap:
	m.StepsLeft = b - 1
	bn = Fn9410(m, j, L)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		av = j
		aw = 0
		goto f
	}
	N = bn
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	q = k + 12
	goto as
at:
	O = 1
	m.StepsLeft = b - 1
	br = Fn7528(m, O, q, J)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == O {
		av = q
		aw = O
		goto f
	}
	au = br
	goto au
av:
	m.G0 = k + 16
	ax = au
	goto e
q:
	i = o
	goto r
s:
	switch i {
	case 0:
		aD = i
		goto P
	case 1:
	case 2:
		aB = i
		goto J
	case 3:
		aA = i
		goto D
	case 4:
		az = i
		goto x
	default:
		aE = i
		goto V
	}
	P = *(*int32)(unsafe.Add(a, _consts[102]))
	if P != 0 {
		c = P
		goto a
	}
	Q = P
	goto t
u:
	m.StepsLeft = b - 1
	bH = Fn9860(m, 16856247, 5)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bI = m.G1
	if bI == ay {
		f = d
		g = Q
		h = ay
		goto b
	}
	s = bH
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[102])) = s
	c = s
	goto a
y:
	R = *(*int32)(unsafe.Add(a, _consts[103]))
	if R != 0 {
		c = R
		goto a
	}
	S = R
	goto z
A:
	m.StepsLeft = b - 1
	bM = Fn9860(m, 16837728, 4)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = d
		g = S
		h = 2
		goto b
	}
	t = bM
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[103])) = t
	c = t
	goto a
E:
	T = *(*int32)(unsafe.Add(a, _consts[104]))
	if T != 0 {
		c = T
		goto a
	}
	U = T
	goto F
G:
	m.StepsLeft = b - 1
	bR = Fn9860(m, 16778505, 5)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = d
		g = U
		h = 3
		goto b
	}
	u = bR
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[104])) = u
	c = u
	goto a
K:
	V = *(*int32)(unsafe.Add(a, _consts[105]))
	if V != 0 {
		c = V
		goto a
	}
	W = V
	goto L
M:
	aC = 4
	m.StepsLeft = b - 1
	bW = Fn9860(m, 16785617, aC)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = d
		g = W
		h = aC
		goto b
	}
	v = bW
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[105])) = v
	c = v
	goto a
Q:
	X = *(*int32)(unsafe.Add(a, _consts[101]))
	if X != 0 {
		c = X
		goto a
	}
	Y = X
	goto R
S:
	m.StepsLeft = b - 1
	b1 = Fn9860(m, 16838122, 6)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = d
		g = Y
		h = 5
		goto b
	}
	w = b1
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[101])) = w
	c = w
	goto a
W:
	Z = *(*int32)(unsafe.Add(a, _consts[106]))
	if Z != 0 {
		c = Z
		goto a
	}
	aa = Z
	goto X
Y:
	m.StepsLeft = b - 1
	b6 = Fn9860(m, 16838679, 8)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		f = d
		g = aa
		h = 6
		goto b
	}
	ab = b6
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[106])) = ab
	goto ab
ac:
	ca = m.G1
	if ca == 2 {
		goto aw
	}
	x = d
	y = 16867555
	ad = G
ax:
	ci = m.G1
	if ci == 2 {
		goto ay
	}
	z = 0
az:
	cp = m.G1
	aF = 0
	if base.B2i32(cp == aF)|base.B2i32(z == aF) != 0 {
		goto aA
	}
	A = y
aB:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(z == 1) != 0 {
		goto aC
	}
aD:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(z == 2) != 0 {
		goto aE
	}
aF:
	cx = m.G1
	if cx == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		f = d
		g = c
		h = 7
		goto b
	}
	goto ad
aw:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	x = cf
	y = cg
	ad = ch
	goto ax
c:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = af
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	goto g
ay:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	z = co
	goto az
aA:
	m.StepsLeft = b - 1
	cq = Fn9861(m, y)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ae = y
		af = 0
		goto c
	}
	A = cq
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn10561(m, x)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		ae = A
		af = aG
		goto c
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	cv = Fn10565(m, x, A, ad)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		ae = A
		af = 2
		goto c
	}
	goto aF
ae:
	if c&1 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cJ = Fn9868(m, c)
	a = m.M
	b = m.StepsLeft
	aH = cJ
aH:
	ah = aH
	goto af
aG:
	aH = c<<8 | 14
	goto aH
ag:
	cL = m.G1
	if cL == 2 {
		goto aI
	}
	B = d
	C = 16838688
	aj = ah
aJ:
	cT = m.G1
	if cT == 2 {
		goto aK
	}
	D = 0
aL:
	c0 = m.G1
	aI = 0
	if base.B2i32(c0 == aI)|base.B2i32(D == aI) != 0 {
		goto aM
	}
	E = C
aN:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(D == 1) != 0 {
		goto aO
	}
aP:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(D == 2) != 0 {
		goto aQ
	}
aR:
	c8 = m.G1
	if c8 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		f = d
		g = ah
		h = 8
		goto b
	}
	goto ah
aI:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	B = cQ
	C = cR
	aj = cS
	goto aJ
d:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = al
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	goto h
aK:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	D = cZ
	goto aL
aM:
	m.StepsLeft = b - 1
	c1 = Fn9861(m, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ak = C
		al = 0
		goto d
	}
	E = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn10561(m, B)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	c4 = m.G1
	if c4 == aJ {
		ak = E
		al = aJ
		goto d
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	c6 = Fn10565(m, B, E, aj)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ak = E
		al = 2
		goto d
	}
	goto aR
ai:
	m.StepsLeft = b
	return d
}
func Fn11120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aK, aL, aM, aN, aO, d, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var g, h, b, ah, L, ai, p, j, aj, aY, aZ, a0, a1, a2, a3, a4 int32
	var k, a5, ak, a6, a7, q, l, N, a8, al, a9, ba, am, i, n, bb int32
	var an, bc, ao, bd, ap, aq, be, o, r, O, P, ar, as, Q, bf, R int32
	var S, T, s, bg, at, bh, bi, au, bj, U, av, bk, bl, V, bm, bn int32
	var t, u, v, w, x, y, z, bo, bp, aw, bq, W, br, X, Y, A int32
	var Z, aa, ab, ac, bs, ax, bt, bu, bv, bw, bx, ay, by, bz, ad, az int32
	var bA, bB, bC, bD, bE, bF, bG, aA, bH, bI, B, bJ, ae, af, bK, aB int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, aC, bT, bU, bV, bW, bX, aD, aE int32
	var aF, aG, aH, aI, aJ, bY, bZ, ag, b0, b1, b2, C, D, E, F, G int32
	var H, I, J, K, b3, b4, b5, b6, b7, b8, e, b9, ca, cb int32
	var cc, cd int64
	f = 0
	aK = m.G1
	if aK == 2 {
		goto d
	}
	g = l0
	h = l1
	b = l2
	ah = f
	L = f
	ai = f
	p = f
	j = f
	aj = f
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	k = f
g:
	a5 = m.G1
	if a5 == 0 {
		goto h
	}
	q = ah
	l = ai
	N = aj
i:
	a8 = m.G1
	al = 0
	if base.B2i32(a8 == al)|base.B2i32(k == al) != 0 {
		goto j
	}
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	i = q
	n = L
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	t = h
	u = b
	v = i
	w = n
	x = l
	y = p
	z = j
o:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	W = u
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	X = t
	Y = W
	A = v
	Z = w
	aa = x
	ab = y
	ac = z
s:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	aD = X
	aE = Y
	aF = A
	aG = Z
	aH = aa
	aI = ab
	aJ = ac
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	ag = g
y:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aP
	h = aX
	b = aQ
	ah = aR
	L = aS
	ai = aT
	p = aU
	j = aV
	aj = aW
	goto e
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = N
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 36
	m.StepsLeft = c
	return 0
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	k = a4
	goto g
h:
	ak = m.G0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	q = a7
	l = ak
	N = ak
	goto i
j:
	m.StepsLeft = c - 1
	Fn11114(m, h, b, q, -2)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		C = g
		D = h
		E = b
		F = q
		G = L
		H = l
		I = p
		J = j
		K = 0
		goto a
	}
	goto k
l:
	am = *(*int32)(unsafe.Add(a, uint32(b+24)))
	i = am
	n = base.B2i32(am == 0)
	goto m
n:
	if n == 0 {
		goto C
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if 1073741824 <= uint32(o) {
		X = h
		Y = b
		A = o
		Z = n
		aa = l
		ab = p
		ac = j
		goto s
	}
	r = o << 2
	O = l - (r+15)&-16
	m.G0 = O
	P = h + 4
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if o == 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	base.MemoryCopy(m, O, ar-r, r)
b:
	*(*int32)(unsafe.Add(a, uint32(P))) = (o^-1)<<2 + ar
	as = P
	Q = O
D:
	bf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = 8
	S = *(*int32)(unsafe.Add(a, uint32(bf+R)))
	T = *(*int32)(unsafe.Add(a, uint32(S+R)))
	s = *(*int32)(unsafe.Add(a, uint32(T+R)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if bg&1 == 0 {
		goto E
	}
F:
	at = s + 20
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if bh&1 == 0 {
		goto G
	}
	au = at
H:
	bj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if U != 0 {
		goto I
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+16)))
	V = bl
c:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	bn = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = au
	u = bn
	v = bj
	w = V
	x = Q
	y = S
	z = bm
	goto o
C:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if an&2048 == 0 {
		goto J
	}
	ao = an
K:
	if ao&8192 != 0 {
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+20)))
	ap = bd
M:
	aq = h + 4
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = be - 8
	as = n
	Q = ap
	goto D
J:
	m.StepsLeft = c - 1
	Fn5626(m, i)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = bc
	goto K
L:
	ap = i + 12
	goto M
E:
	cc = *(*int64)(unsafe.Add(a, uint32(T+16)))
	cd = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if cc != cd {
		aD = T
		aE = b
		aF = s
		aG = as
		aH = Q
		aI = S
		aJ = j
		goto w
	}
	goto F
G:
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bi
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if av&8192 == 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(U+12)))
		V = bk
		goto c
	}
	V = int32(uint32(av)>>15) & 127
	goto c
p:
	m.StepsLeft = c - 1
	bp = Fn11018(m, g, t, v, w, x, z, u, y)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bq = m.G1
	if bq == aw {
		C = g
		D = t
		E = u
		F = v
		G = w
		H = x
		I = y
		J = z
		K = aw
		goto a
	}
	W = bp
	goto q
r:
	m.G0 = N
	m.StepsLeft = c
	return W
t:
	ax = 0
	bt = m.G1
	if bt == 2 {
		goto N
	}
	ad = 4
	az = ax
O:
	bA = m.G1
	if bA == 2 {
		goto P
	}
	aA = ax
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	ae = ad
	af = az
S:
	bK = m.G1
	aB = 0
	if base.B2i32(bK == aB)|base.B2i32(aA == aB) != 0 {
		goto T
	}
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
W:
	bW = m.G1
	if bW == 1 {
		C = g
		D = X
		E = Y
		F = A
		G = Z
		H = aa
		I = ab
		J = ac
		K = 2
		goto a
	}
	goto u
N:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	bz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ad = by
	az = bz
	goto O
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ae
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	goto W
P:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aA = bG
	goto Q
R:
	bI = m.G0
	B = bI - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = bJ
	af = B
	goto S
T:
	m.StepsLeft = c - 1
	Fn4959(m, ae, 16960390, af)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bZ = *(*int32)(unsafe.Add(a, _consts[76]))
	ag = bZ
	goto y
z:
	m.StepsLeft = c - 1
	Fn4959(m, ag, 16820862, 0)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		C = ag
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11912(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bN, bO, bP, bQ, bR, d, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, g, h, D, aU, aV, ad, ae, af, ag, ah, b2, b3, b4, b5, b6 int32
	var b7, b8, r, b9, ca, aW, cb, E, c, cc, aX, cd, aY, ai, aZ, s int32
	var aj, ak, al, am, ce, a0, t, a1, a2, l, a3, u, v, w, F, a4 int32
	var i, an, G, cf, a5, cg, ao, a6, H, x, a7, ap, a8, ch, a9, aq int32
	var ba, y, I, z, A, B, ci, bb, cj, ck, ar, as, at, C, au, cl int32
	var J, cm, bc, cn, bd, av, K, aw, ax, ay, co, cp, L, cq, cr, cs int32
	var ct, cu, n, cv, cw, cx, cy, cz, cA, N, az, aA, aB, aC, be, cB int32
	var cC, cD, cE, cF, cG, cH, bf, cI, bg, j, bh, cJ, cK, aD, bi, bj int32
	var O, cL, bk, cM, cN, bl, k, cO, cP, cQ, cR, cS, cT, cU, cV, o int32
	var cW, cX, cY, bm, bn, cZ, aE, c0, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, c1, bo, c2, c3, c4, c5, c6, c7, c8, bp, c9, da, db, dc, dd int32
	var de, df, bq, dg, dh, p, aO, di, br, dj, dk, dl, dm, dn, do, dp int32
	var dq, bs, dr, ds, dt, du, dv, dw, dx, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, dy, bC, dz, dA, dB, dC, dD, dE, dF, bD, dG, dH, dI, dJ int32
	var dK, dL, dM, bE, dN, dO, q, aP, dP, bF, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, bG, dY, dZ, d0, d1, d2, d3, d4, P, Q, R, S, T, U int32
	var V, W, X, Y, d5, d6, d7, d8, d9, ea, e, eb, ec, ed int32
	var ee, Z, bH, aQ, ef, bI, aR, eg, bJ, bK, bL, aa, ab, aS, eh, ei int64
	var aT, bM, ac int64
	_, _ = dj, dQ
	f = 0
	bN = m.G1
	if bN == 2 {
		goto d
	}
	g = l0
	h = l1
	D = f
	aU = f
	aV = f
	ad = f
	ae = f
	Z = 0
	af = f
	ag = f
	ah = f
e:
	b2 = m.G1
	if b2 == 2 {
		goto f
	}
	r = f
g:
	b9 = m.G1
	if b9 == 0 {
		goto h
	}
	E = aU
	c = aV
i:
	cc = m.G1
	if cc == 0 {
		goto j
	}
	a0 = h
	t = D
	a1 = E
	a2 = ad
	l = ae
	bH = Z
	a3 = af
	u = ag
	v = ah
k:
	w = g
	F = a0
	a4 = f
	i = a1
	an = a2
	aQ = bH
	G = a3
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto m
	}
	a5 = a4
	aR = aQ
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	y = w
	I = F
	z = i
	A = an
	aa = aR
	B = G
p:
	ci = m.G1
	bb = 0
	if base.B2i32(ci == bb)|base.B2i32(r == bb) != 0 {
		goto q
	}
r:
	ck = m.G1
	if ck == 0 {
		av = y
		K = I
		aw = z
		ax = A
		aS = aa
		ay = B
		goto s
	}
	ar = y
	as = I
	at = z
	C = A
	ab = aa
	au = B
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	bc = as
v:
	cn = m.G1
	if cn != 0 {
		goto w
	}
	bd = base.I32_wrap_i64(ab)
x:
	av = ar
	K = bd
	aw = at
	ax = C
	aS = ab
	ay = au
s:
	co = m.G1
	if co == 0 {
		goto y
	}
z:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	aE = K
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	aF = av
	aG = aE
	aH = t
	aI = aw
	aJ = ax
	aK = l
	aT = aS
	aL = ay
	aM = u
	aN = v
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	bt = aF
	bu = aG
	bv = aH
	bw = aI
	bx = aJ
	by = aK
	bM = aT
	bz = aL
	bA = aM
	bB = aN
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	d4 = m.G1
	if d4 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 48
	bR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ee = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g = bS
	h = bT
	D = b1
	aU = bU
	aV = bV
	ad = bW
	ae = bX
	Z = ee
	af = bY
	ag = bZ
	ah = b0
	goto e
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = Y
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = R
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 48
	m.StepsLeft = b
	return 0
f:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	r = b8
	goto g
h:
	ca = m.G0
	aW = ca - 32
	m.G0 = aW
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	E = base.B2i32(cb != 128)
	c = aW
	goto i
j:
	if E != 0 {
		aF = g
		aG = h
		aH = D
		aI = E
		aJ = ad
		aK = ae
		aT = Z
		aL = af
		aM = ag
		aN = ah
		goto D
	}
	aX = g + 28
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 1
	ai = cd + aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = ai
	aZ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aj = aZ - s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s - ak
	al = s + aY
	am = aZ - al
	if am <= 0 {
		bt = g
		bu = h
		bv = D
		bw = s
		bx = aj
		by = am
		bM = Z
		bz = ak
		bA = ai
		bB = al
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = 1
	t = ce
	a1 = s
	a2 = aj
	l = am
	bH = 0
	a3 = ak
	u = ai
	v = al
	goto k
m:
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(F+i))))
	bI = ef + aQ*10 - 48
	a5 = base.B2i32(uint64(bI) < 1073741824)
	aR = bI
	goto n
o:
	if a5 != 0 {
		ar = w
		as = F
		at = i
		C = an
		ab = aR
		au = G
		goto t
	}
	ao = 0
	a6 = l + 1
	H = i
	x = a6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < 8 {
		goto M
	}
	a7 = 8
	eg = *(*int64)(unsafe.Add(a, uint32(H)))
	bJ = eg ^ base.I64_extend_i32_u(ao)*72340172838076673
	bK = -9187201950435737472
	if (72340172838076672-bJ|bJ)&bK == bK {
		H = H + a7
		x = x - a7
		goto L
	}
N:
	ap = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = ap + H
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ch == ao {
		aq = a8
		goto P
	}
	a9 = ap + 1
	if x != a9 {
		ap = a9
		goto O
	}
Q:
	aq = 0
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	if aq != 0 {
		goto R
	}
	ba = a6
S:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ba
	bL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	y = w + 264
	I = ao
	z = w + 4
	A = v - G
	aa = bL
	B = c + 8
	goto p
M:
	if x == 0 {
		goto Q
	}
	goto N
R:
	ba = aq - i
	goto S
q:
	m.StepsLeft = b - 1
	Fn11537(m, z, y, A, l, 321, B)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		P = y
		Q = I
		R = t
		S = z
		T = A
		U = l
		ac = aa
		V = B
		W = u
		X = v
		Y = 0
		goto a
	}
	goto r
u:
	J = as + 1
	cm = base.B2i32(C != J)
	if C != J {
		w = ar
		F = J
		a4 = cm
		i = at
		an = C
		aQ = ab
		G = au
		goto l
	}
	bc = J
	goto v
w:
	bd = bc
	goto x
y:
	eh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = eh
	goto z
A:
	L = 0
	cq = m.G1
	if cq == 2 {
		goto T
	}
	N = t
	az = u
	aA = L
	aB = c
	aC = K
	be = L
U:
	cB = m.G1
	if cB == 2 {
		goto V
	}
	bf = L
W:
	cI = m.G1
	if cI == 0 {
		goto X
	}
	j = be
	bh = L
Y:
	cJ = m.G1
	if cJ == 0 {
		goto Z
	}
aa:
	cL = m.G1
	bk = 0
	if base.B2i32(cL == bk)|base.B2i32(bf == bk) != 0 {
		goto ab
	}
	bl = j
ac:
	k = bl
ad:
	cO = m.G1
	if cO == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bn = 1
	cZ = m.G1
	if cZ == bn {
		P = av
		Q = K
		R = t
		S = aw
		T = ax
		U = l
		ac = aS
		V = ay
		W = u
		X = v
		Y = bn
		goto a
	}
	aE = bm
	goto B
T:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 24
	cu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = cv
	az = cA
	aA = cw
	aB = cx
	aC = cy
	be = cz
	goto U
af:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = j
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 24
	bm = 0
	goto b
V:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bf = cH
	goto W
X:
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	j = bg
	bh = base.B2i32(bg == 0)
	goto Y
Z:
	if bh != 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bi = cK - aD
	bj = j + aD
	O = (-12 - bj) & 3
	if uint32(bi) < uint32(O) {
		goto c
	}
	if !(uint32(bi-O) < 20) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = O + aD + 20
		k = O + (bj + 12)
		goto ad
	}
c:
	goto aa
ab:
	m.StepsLeft = b - 1
	cM = Fn11465(m, N, 20, 4)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto af
	}
	bl = cM
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = az
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aA)
	cP = 112
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cP)
	ei = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ei
	bm = k
	goto b
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return aE
E:
	bo = 0
	c2 = m.G1
	if c2 == 2 {
		goto ag
	}
	bp = bo
ah:
	c9 = m.G1
	if c9 == 2 {
		goto ai
	}
	bq = bo
aj:
	dg = m.G1
	if dg == 0 {
		goto ak
	}
	aO = bp
al:
	di = m.G1
	br = 0
	if base.B2i32(di == br)|base.B2i32(bq == br) != 0 {
		goto am
	}
an:
	dl = m.G1
	if dl == 0 {
		goto ao
	}
ap:
	dw = m.G1
	if dw == 1 {
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		ac = aT
		V = aL
		W = aM
		X = aN
		Y = 2
		goto a
	}
	goto F
ag:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bp = c8
	goto ah
aq:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bs
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aO
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + bs
	goto ap
ai:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bq = df
	goto aj
ak:
	dh = m.G0
	p = dh - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5891
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16871603
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16909505
	*(*int32)(unsafe.Add(a, uint32(p))) = 16935892
	aO = p
	goto al
am:
	m.StepsLeft = b - 1
	dj = Fn12531(m, 20085344, 17012581, aO)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aq
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bC = 0
	dz = m.G1
	if dz == 2 {
		goto ar
	}
	bD = bC
as:
	dG = m.G1
	if dG == 2 {
		goto at
	}
	bE = bC
au:
	dN = m.G1
	if dN == 0 {
		goto av
	}
	aP = bD
aw:
	dP = m.G1
	bF = 0
	if base.B2i32(dP == bF)|base.B2i32(bE == bF) != 0 {
		goto ax
	}
ay:
	dS = m.G1
	if dS == 0 {
		goto az
	}
aA:
	d3 = m.G1
	if d3 == 1 {
		P = bt
		Q = bu
		R = bv
		S = bw
		T = bx
		U = by
		ac = bM
		V = bz
		W = bA
		X = bB
		Y = 3
		goto a
	}
	goto J
ar:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bD = dF
	goto as
aB:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + bG
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aP
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bG
	goto aA
at:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bE = dM
	goto au
av:
	dO = m.G0
	q = dO - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5859
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16830430
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16909505
	*(*int32)(unsafe.Add(a, uint32(q))) = 16952579
	aP = q
	goto aw
ax:
	m.StepsLeft = b - 1
	dQ = Fn12531(m, 20085344, 17012581, aP)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var c, k, n, ae, af, ag, ah, ai, aj, a9, ba, bb, bc, bd, be, bf int32
	var r, bg, bh, b, ak, al, bi, am, an, ao, ap, aq, B, ar, bj, as int32
	var at, au, bk, av, aw, ax, s, t, u, v, p, C, D, bl, ay, az int32
	var E, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var w, F, G, H, I, J, K, L, aA, bA, bB, bC, bD, bE, bF, bG int32
	var aB, bH, aC, l, aD, bI, bJ, N, aE, aF, x, bK, aG, bL, bM, aH int32
	var e, bN, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX, aI, bY, o int32
	var bZ, O, P, Q, aJ, b0, aK, aL, aM, aN, R, y, S, b1, aO, b2 int32
	var b3, b4, T, U, b5, aP, b6, b7, b8, b9, ca, V, cb, cc, cd, z int32
	var q, A, ce, cf, cg, ch, ci, cj, ck, aQ, cl, cm, aR, cn, aS, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, W, cx, cy, cz, cA, cB, aT, cC int32
	var cD, X, Y, Z, aa, ab, ac, ad, cE, cF, cG, cH, cI, cJ, i, cK int32
	var cL, cM int32
	var aU, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	j = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	c = l0
	k = l1
	n = l2
	ae = j
	af = j
	ag = j
	ah = j
	ai = j
	aj = j
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	r = j
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	s = k
	t = ae
	u = af
	v = ag
	p = ah
	C = ai
	D = aj
j:
	bl = m.G1
	ay = 0
	if base.B2i32(bl == ay)|base.B2i32(r == ay) != 0 {
		goto k
	}
	o = s
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	R = u
	y = v
	S = p
n:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	T = c
	U = n
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto s
	}
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 36
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = a0
	k = a8
	n = a1
	ae = a2
	af = a3
	ag = a4
	ah = a5
	ai = a6
	aj = a7
	goto f
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ad
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 36
	m.StepsLeft = d
	return 0
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	r = bf
	goto h
i:
	bh = m.G0
	b = bh - 80
	m.G0 = b
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19498024
	al = c + 28
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bi + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(c+204)))
	ao = c + 196
	if k != 0 {
		goto v
	}
	ap = ao
w:
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an - aq
	B = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq - B
	ar = 0
	if k != 0 {
		goto x
	}
	at = ar
	au = ar
y:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if ao != 0 {
		goto z
	}
	aw = 0
	ax = ak
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	cN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	s = b + 32
	t = b
	u = b + 24
	v = b + 16
	p = b + 8
	C = am
	D = bk
	goto j
v:
	ap = k
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = bj - as
	au = as - B
	goto y
z:
	av = *(*int32)(unsafe.Add(a, uint32(c+200)))
	aw = an - av
	ax = av - B
	goto A
k:
	az = 2
	E = 0
	bm = m.G1
	if bm == az {
		goto B
	}
	w = D
	F = C
	G = az
	H = s
	I = u
	J = v
	K = p
	L = t
	aA = E
C:
	bA = m.G1
	if bA == 2 {
		goto D
	}
	aB = E
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	l = aA
	aD = E
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
I:
	bK = m.G1
	aG = 0
	if base.B2i32(bK == aG)|base.B2i32(aB == aG) != 0 {
		goto J
	}
	aH = l
K:
	e = aH
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bY = m.G1
	if bY == 1 {
		X = c
		Y = s
		Z = n
		aa = u
		ab = v
		ac = p
		ad = 0
		goto a
	}
	o = aI
	goto l
B:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 36
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	by = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = br
	F = bz
	G = bs
	H = bt
	I = bu
	J = bv
	K = bw
	L = bx
	aA = by
	goto C
N:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 36
	aI = 0
	goto b
D:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aB = bG
	goto E
F:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	l = aC
	aD = base.B2i32(aC == 0)
	goto G
H:
	if aD != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aE = bJ - N
	aF = l + N
	x = (-12 - aF) & 3
	if uint32(aE) < uint32(x) {
		goto c
	}
	if !(uint32(aE-x) < 48) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = x + N + 48
		e = x + (aF + 12)
		goto L
	}
c:
	goto I
J:
	m.StepsLeft = d - 1
	bL = Fn11465(m, w, 48, 4)
	a = m.M
	d = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto N
	}
	aH = bL
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(G)
	bO = 144
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bO)
	cR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cV
	aI = e
	goto b
m:
	O = *(*int32)(unsafe.Add(a, uint32(c+204)))
	P = *(*int32)(unsafe.Add(a, uint32(c+196)))
	if base.B2i32(P != 157)&base.B2i32(P != 27) == 0 {
		goto O
	}
	aL = P
	aM = O
	aN = p
P:
	if n != 0 {
		goto Q
	}
R:
	R = aL
	y = aM
	S = aN
	goto n
O:
	Q = O - 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	b0 = base.B2i32(aJ == 64)
	if aJ == 64 {
		goto S
	}
	aK = O
T:
	aL = Q
	aM = aK
	aN = b0
	goto P
S:
	aK = Q
	goto T
Q:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = n
	goto R
o:
	m.StepsLeft = d - 1
	Fn11836(m, c)
	a = m.M
	d = m.StepsLeft
	aO = 1
	b2 = m.G1
	if b2 == aO {
		X = c
		Y = o
		Z = n
		aa = R
		ab = y
		ac = S
		ad = aO
		goto a
	}
	goto p
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+188)))
	T = b4
	U = o + 40
	goto r
s:
	aP = 0
	b6 = m.G1
	if b6 == 2 {
		goto U
	}
	z = U
	q = T
	A = y
V:
	ce = m.G1
	if ce == 2 {
		goto W
	}
	aQ = aP
X:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto Y
	}
	aR = base.B2i32(uint32(q) <= uint32(A))
Z:
	if base.B2i32(cl == 0)&aR == 0 {
		goto aa
	}
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
d:
	cA = m.G1
	if cA == 1 {
		X = T
		Y = o
		Z = U
		aa = R
		ab = y
		ac = S
		ad = 2
		goto a
	}
	goto t
U:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	z = cb
	q = cc
	A = cd
	goto V
ad:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	goto d
W:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aQ = ck
	goto X
Y:
	aR = aP
	goto Z
aa:
	cn = m.G1
	aS = 0
	if base.B2i32(cn == aS)|base.B2i32(aQ == aS) != 0 {
		goto ae
	}
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	goto ab
ae:
	m.StepsLeft = d - 1
	Fn12441(m, 16893918, 16909234, 10, 16794263)
	a = m.M
	d = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ad
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A - q
	goto d
u:
	aT = o + 2
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	cD = cC | 16
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(cD)
	m.G0 = t + 80
	m.StepsLeft = d
	return o
}
