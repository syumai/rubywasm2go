package p121

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p111"
	"math"
	"unsafe"
)

func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = Fn7623(m, c, P)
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
	cv = Fn7593(m, n)
	a = m.M
	b = m.StepsLeft
	ad = cv
	goto ah
ai:
	aT = 1
	m.StepsLeft = b - 1
	cx = Fn9494(m, ad, n, aT)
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
	w = 25404288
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
	a1 = Fn11107(m)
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
	Fn5050(m, S, 25300160, a4)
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
	df = Fn5624(m, ak, aj, 0, af, w, 24)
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
	du = Fn5628(m, bc, T)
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
	Fn5080(m, 25280699, bk)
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
	dV = Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	ao = dV
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5093(m, C, ao, am)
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
	Fn5050(m, Y, 25192808, 0)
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
	Fn5080(m, 25280699, bs)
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
	eB = Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	au = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5093(m, G, au, as)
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
	Fn5080(m, 25280699, bA)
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
	fc = Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	az = fc
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5093(m, L, az, ax)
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
	Fn5050(m, aB, 25273287, 0)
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
func Fn179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG, c, d int32
	var Z, H, i, aa, j, aH, aI, aJ, aK, aL, aM, aN, e, aO, aP, ab int32
	var v, w, aQ, I, D, J, aR, ac, aS, ad, aT, aU, aV, ae, f, aW int32
	var af, ag, K, P, g, aX, L, Q, R, aY, ah, aZ, a0, ai, a1, aj int32
	var a2, ak, N, k, a3, O, a4, a5, a6, a7, al, E, a8, am, a9, an int32
	var ao, F, G, x, ba, bb, ap, aq, bc, bd, be, y, z, A, B, C int32
	var bf, bg, bh, S, T, U, V, W, bi, bj, bk, X, ar, as, at, au int32
	var bl, bm, Y, bn, bo, bp, l, n, o, p, q, r, s, bq, br, bs int32
	var bt, bu, bv, t, bw, bx, by int32
	u = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	c = l0
	d = l1
	Z = u
	H = u
	i = u
	aa = u
	j = u
d:
	aH = m.G1
	if aH == 2 {
		goto e
	}
	e = u
f:
	aO = m.G1
	if aO == 0 {
		goto g
	}
	v = Z
	w = aa
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	D = v
	J = H
j:
	aR = m.G1
	if D != 0 {
		goto k
	}
	ac = 1
l:
	if ac != 0 {
		goto m
	}
	f = J
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	K = D
	P = i
	g = j
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	R = P
r:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
	ai = R
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	N = K
	k = ai
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	O = N
z:
	a4 = m.G1
	if a4|O == 0 {
		E = d >> 1
		goto A
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	al = d
C:
	E = al
A:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
	an = O
	ao = f
E:
	F = E
	G = an
	x = ao
F:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto G
	}
	if x&2048 != 0 {
		y = F
		z = G
		A = x
		B = k
		C = g
		goto b
	}
	ap = base.B2i32(x&16415 != 16389)
H:
	if ap != 0 {
		goto I
	}
	aq = 1
J:
	if aq != 0 {
		goto K
	}
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	y = F
	z = G
	A = x
	B = k
	C = g
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	S = y
	T = z
	U = A
	V = B
	W = C
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	X = S
	ar = T
	as = U
	at = V
	au = W
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	Y = c
W:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aA
	d = aG
	Z = aB
	H = aC
	i = aD
	aa = aE
	j = aF
	goto d
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 28
	m.StepsLeft = b
	return 0
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto f
g:
	aP = m.G0
	ab = aP - 16
	m.G0 = ab
	v = base.B2i32(c == 0)
	w = ab
	goto h
i:
	if v != 0 {
		y = d
		z = v
		A = H
		B = i
		C = j
		goto b
	}
	if c&3 != 0 {
		y = d
		z = v
		A = H
		B = i
		C = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		y = d
		z = v
		A = I
		B = i
		C = j
		goto b
	}
	D = base.B2i32(I&16415 != 16389)
	J = I
	goto j
k:
	ac = aR
	goto l
m:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(e == ad) != 0 {
		goto aa
	}
ab:
	aU = m.G1
	if aU != 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aV
ad:
	f = ae
	goto n
aa:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = c
		n = d
		o = D
		p = J
		q = i
		r = j
		s = 0
		goto a
	}
	goto ab
ac:
	ae = J
	goto ad
o:
	if f&31 != 12 {
		S = d
		T = D
		U = f
		V = i
		W = j
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = af & -2
	K = ag
	P = ag
	g = af
	goto p
q:
	L = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 25588944 {
		ai = L
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if Q != 0 {
		L = Q
		goto ae
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn5090(m, K, 25588944)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aZ = m.G1
	if aZ == ah {
		l = c
		n = d
		o = K
		p = f
		q = R
		r = g
		s = ah
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = c + 20
	if g&1 == 0 {
		goto af
	}
	ak = aj
ag:
	N = d & -3
	k = ak
	goto x
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a2
	goto ag
y:
	if N != 0 {
		O = base.B2i32(d&1 == 0)
		goto z
	}
	F = 0
	G = N
	x = f
	goto F
B:
	m.StepsLeft = b - 1
	a6 = Fn7421(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		l = c
		n = d
		o = O
		p = f
		q = k
		r = g
		s = 2
		goto a
	}
	al = a6
	goto C
D:
	am = base.B2i32(E < 0)
	if E < 0 {
		X = E
		ar = am
		as = f
		at = k
		au = g
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	an = am
	ao = a9
	goto E
G:
	ap = G
	goto H
I:
	aq = ba
	goto J
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
ai:
	goto L
ah:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = c
		n = F
		o = G
		p = x
		q = k
		r = g
		s = 3
		goto a
	}
	goto ai
M:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = F
	m.G0 = w + 16
	m.StepsLeft = b
	return 2
N:
	m.StepsLeft = b - 1
	Fn5194(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = c
		n = y
		o = z
		p = A
		q = B
		r = C
		s = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn5091(m, c, 25258620)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = c
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(w))) = 25248798
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = bm
	goto W
X:
	m.StepsLeft = b - 1
	Fn5050(m, Y, 25360026, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = Y
		n = X
		o = ar
		p = as
		q = at
		r = au
		s = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG, c, d int32
	var Z, H, i, aa, j, aH, aI, aJ, aK, aL, aM, aN, e, aO, aP, ab int32
	var v, w, aQ, I, D, J, aR, ac, aS, ad, aT, aU, aV, ae, f, aW int32
	var af, ag, K, P, g, aX, L, Q, R, aY, ah, aZ, a0, ai, a1, aj int32
	var a2, ak, N, k, a3, O, a4, a5, a6, a7, al, E, a8, am, a9, an int32
	var ao, F, G, x, ba, bb, ap, aq, bc, bd, be, y, z, A, B, C int32
	var bf, bg, bh, S, T, U, V, W, bi, bj, bk, X, ar, as, at, au int32
	var bl, bm, Y, bn, bo, bp, l, n, o, p, q, r, s, bq, br, bs int32
	var bt, bu, bv, t, bw, bx, by int32
	u = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	c = l0
	d = l1
	Z = u
	H = u
	i = u
	aa = u
	j = u
d:
	aH = m.G1
	if aH == 2 {
		goto e
	}
	e = u
f:
	aO = m.G1
	if aO == 0 {
		goto g
	}
	v = Z
	w = aa
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	D = v
	J = H
j:
	aR = m.G1
	if D != 0 {
		goto k
	}
	ac = 1
l:
	if ac != 0 {
		goto m
	}
	f = J
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	K = D
	P = i
	g = j
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	R = P
r:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
	ai = R
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	N = K
	k = ai
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	O = N
z:
	a4 = m.G1
	if a4|O == 0 {
		E = d >> 1
		goto A
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	al = d
C:
	E = al
A:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
	an = O
	ao = f
E:
	F = E
	G = an
	x = ao
F:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto G
	}
	if x&2048 != 0 {
		y = F
		z = G
		A = x
		B = k
		C = g
		goto b
	}
	ap = base.B2i32(x&16415 != 16389)
H:
	if ap != 0 {
		goto I
	}
	aq = 1
J:
	if aq != 0 {
		goto K
	}
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	y = F
	z = G
	A = x
	B = k
	C = g
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	S = y
	T = z
	U = A
	V = B
	W = C
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	X = S
	ar = T
	as = U
	at = V
	au = W
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	Y = c
W:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aA
	d = aG
	Z = aB
	H = aC
	i = aD
	aa = aE
	j = aF
	goto d
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 28
	m.StepsLeft = b
	return 0
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto f
g:
	aP = m.G0
	ab = aP - 16
	m.G0 = ab
	v = base.B2i32(c == 0)
	w = ab
	goto h
i:
	if v != 0 {
		y = d
		z = v
		A = H
		B = i
		C = j
		goto b
	}
	if c&3 != 0 {
		y = d
		z = v
		A = H
		B = i
		C = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		y = d
		z = v
		A = I
		B = i
		C = j
		goto b
	}
	D = base.B2i32(I&16415 != 16389)
	J = I
	goto j
k:
	ac = aR
	goto l
m:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(e == ad) != 0 {
		goto aa
	}
ab:
	aU = m.G1
	if aU != 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aV
ad:
	f = ae
	goto n
aa:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = c
		n = d
		o = D
		p = J
		q = i
		r = j
		s = 0
		goto a
	}
	goto ab
ac:
	ae = J
	goto ad
o:
	if f&31 != 12 {
		S = d
		T = D
		U = f
		V = i
		W = j
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = af & -2
	K = ag
	P = ag
	g = af
	goto p
q:
	L = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 25588944 {
		ai = L
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if Q != 0 {
		L = Q
		goto ae
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn5090(m, K, 25588944)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aZ = m.G1
	if aZ == ah {
		l = c
		n = d
		o = K
		p = f
		q = R
		r = g
		s = ah
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = c + 20
	if g&1 == 0 {
		goto af
	}
	ak = aj
ag:
	N = d & -3
	k = ak
	goto x
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a2
	goto ag
y:
	if N != 0 {
		O = base.B2i32(d&1 == 0)
		goto z
	}
	F = 0
	G = N
	x = f
	goto F
B:
	m.StepsLeft = b - 1
	a6 = Fn7421(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		l = c
		n = d
		o = O
		p = f
		q = k
		r = g
		s = 2
		goto a
	}
	al = a6
	goto C
D:
	am = base.B2i32(E < 0)
	if E < 0 {
		X = E
		ar = am
		as = f
		at = k
		au = g
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	an = am
	ao = a9
	goto E
G:
	ap = G
	goto H
I:
	aq = ba
	goto J
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
ai:
	goto L
ah:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = c
		n = F
		o = G
		p = x
		q = k
		r = g
		s = 3
		goto a
	}
	goto ai
M:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = F
	m.G0 = w + 16
	m.StepsLeft = b
	return 2
N:
	m.StepsLeft = b - 1
	Fn5194(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = c
		n = y
		o = z
		p = A
		q = B
		r = C
		s = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn5091(m, c, 25258620)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = c
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(w))) = 25245797
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = bm
	goto W
X:
	m.StepsLeft = b - 1
	Fn5050(m, Y, 25360026, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = Y
		n = X
		o = ar
		p = as
		q = at
		r = au
		s = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn736(m *base.Module, l0 int32) int32 {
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
	dd = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	de = Fn9968(m, dd)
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
	dA = Fn5987(m, aM, Z, aP)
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
	dV = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(dV) <= uint32(ac) {
		aU = G
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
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
	em = Fn7639(m, f, 5, 25250488, 3377)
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
	ce = 25235746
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
	eM = Fn12680(m, ah)
	a = m.M
	b = m.StepsLeft
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	m.StepsLeft = b - 1
	eO = Fn12680(m, eN)
	a = m.M
	b = m.StepsLeft
	if eM-eO == 0 {
		goto a1
	}
	cj = 25226879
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
	co = Fn12680(m, aj)
	a = m.M
	b = m.StepsLeft
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	m.StepsLeft = b - 1
	cp = Fn12680(m, eR)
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
	b6 = 25221863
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
	eH = Fn12680(m, af)
	a = m.M
	b = m.StepsLeft
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	m.StepsLeft = b - 1
	eJ = Fn12680(m, eI)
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
	eF = Fn12680(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eG = Fn12680(m, a1)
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
	eK = Fn12680(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eL = Fn12680(m, a5)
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
	eP = Fn12680(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eQ = Fn12680(m, a9)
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
	Fn5050(m, al, 25366464, D)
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
	cu = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cu
	e0 = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+8)))
	m.G0 = bd + ct
	e2 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	fm = Fn5095(m, ao, 27870608)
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
	fs = Fn10002(m, cA, ap, K+12)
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
	cE = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cE
	fH = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH+8)))
	m.G0 = bi + cD
	fJ = *(*int32)(unsafe.Add(a, _consts[6]))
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
	f6 = Fn5095(m, e, 27870608)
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
	gb = Fn10005(m, h, N)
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
	ge = Fn9997(m, 0)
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
	gj = Fn10003(m, au, N, g)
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
	Fn5193(m, R, 25196362, 0)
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
	gU = Fn7447(m, aD, aF)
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
	gZ = *(*int32)(unsafe.Add(a, _consts[7]))
	aH = gZ
	aI = i + 16
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5050(m, aH, 25367583, aI)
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
	g4 = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = g4
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5050(m, aJ, 25367636, y)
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
func Fn781(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, aV, i, W, X int32
	var H, n, e, aW, aX, aY, aZ, a0, a1, a2, j, a3, a4, Y, a5, x int32
	var c, a6, Z, I, a7, a8, o, a9, ba, k, bb, aa, bc, ab, bd, ac int32
	var be, y, bf, J, bg, bh, bi, bj, bk, ad, bl, bm, z, ae, bn, bo int32
	var bp, bq, br, bs, bt, af, bu, ag, f, ah, bv, bw, bx, ai, by, bz int32
	var K, bA, aj, bB, bC, bD, bE, bF, bG, bH, ak, bI, bJ, bK, al, bL int32
	var am, bM, L, an, bN, bO, ao, ap, d, A, p, bP, B, bQ, C, bR int32
	var bS, bT, bU, bV, D, bW, bX, bY, bZ, E, N, aq, ar, b0, b1, b2 int32
	var b3, b4, b5, b6, as, b7, b8, b9, O, P, ca, at, cb, cc, au, cd int32
	var ce, cf, cg, ch, ci, cj, F, ck, cl, cm, av, cn, q, co, aw, cp int32
	var cq, Q, ax, ay, R, S, G, az, aA, aB, aC, cr, T, cs, aD, ct int32
	var aE, cu, aF, aG, U, aH, aI, cv, cw, aJ, aK, cx, cy, V, cz, cA int32
	var cB, r, s, t, u, v, w, cC, cD, cE, cF, cG, cH, l, cI, cJ int32
	var cK int32
	g = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	i = l0
	W = g
	X = g
	H = g
	n = g
	e = g
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	j = g
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	x = W
	c = X
k:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
	o = x
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	k = H
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	ac = i
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	y = ac
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	am = y
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	d = am
	A = o
	p = n
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	B = A
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	q = e
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	aJ = B
	aK = q
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	V = d
E:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(j == 4) != 0 {
		goto F
	}
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aQ
	W = aV
	X = aR
	H = aS
	n = aT
	e = aU
	goto g
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = w
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return 0
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	j = a2
	goto i
j:
	a4 = m.G0
	Y = a4 - 16
	m.G0 = Y
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	x = a5
	c = Y
	goto k
l:
	I = 0
	m.StepsLeft = b - 1
	a7 = Fn10848(m, i, x, I, I)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = i
		s = x
		t = H
		u = n
		v = e
		w = I
		goto a
	}
	o = a7
	goto m
n:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	k = ba
	goto o
p:
	aa = 0
	m.StepsLeft = b - 1
	bc = Fn10848(m, i, k, aa, aa)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bd = m.G1
	if bd == ab {
		r = i
		s = o
		t = k
		u = n
		v = e
		w = ab
		goto a
	}
	ac = bc
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	y = c + 12
	goto s
t:
	J = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	z = y
	ae = J
J:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	af = J
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	f = ae
	ah = J
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
P:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(af == ai) != 0 {
		goto Q
	}
	K = f
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
T:
	aj = K
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		r = y
		s = o
		t = k
		u = n
		v = e
		w = 2
		goto a
	}
	am = al
	goto u
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	z = bl
	ae = bm
	goto J
W:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	al = 0
	goto b
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	af = bt
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	f = ag
	ah = base.B2i32(ag == 0)
	goto N
O:
	if ah != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if bw&31 == 5 {
		aj = f
		goto U
	}
c:
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn7636(m, f, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto W
	}
	K = by
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	goto T
V:
	al = aj
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = L + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if bN&32 != 0 {
		goto X
	}
	ao = an
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d = ap
	A = base.B2i32(1073741824 <= uint32(ap))
	p = ao
	goto w
X:
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bO
	goto Y
x:
	if A != 0 {
		aJ = A
		aK = e
		goto C
	}
	B = d << 1
	goto y
z:
	C = 0
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	E = C
	N = B
	aq = C
	ar = C
aa:
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	as = C
ac:
	b7 = m.G1
	if b7 == 0 {
		goto ad
	}
	O = aq
	P = ar
ae:
	ca = m.G1
	at = 0
	if base.B2i32(ca == at)|base.B2i32(as == at) != 0 {
		goto af
	}
	au = E
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		r = d
		s = B
		t = k
		u = p
		v = e
		w = 3
		goto a
	}
	q = av
	goto A
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bW
	N = bX
	aq = bZ
	ar = bY
	goto aa
ai:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = O
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	av = 0
	goto d
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	as = b6
	goto ac
ad:
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	b9 = Fn4627(m)
	a = m.M
	b = m.StepsLeft
	O = b8
	P = b9
	goto ae
af:
	m.StepsLeft = b - 1
	cb = Fn9487(m, O, E, N, P)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ai
	}
	au = cb
	goto ag
ah:
	av = au
	goto d
B:
	aw = q + 16
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cp&32 != 0 {
		goto aj
	}
	Q = aw
ak:
	if d == 0 {
		goto e
	}
	ax = 0
	if d != 1 {
		goto al
	}
	U = ax
am:
	aH = Q + U<<1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI&15)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(aH)+1)) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>4))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cw)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return q
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	Q = cq
	goto ak
al:
	ay = 1
	R = ax
	S = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = Q + S
	az = 1
	aA = R + p
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aC = 15
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB&aC)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(G+az))) = uint8(cr)
	T = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(T)%32)))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cs)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+az))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aD&aC)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(ct)
	aE = 2
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(T)%32)))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(G+aE))) = uint8(cu)
	aF = R + aE
	aG = S + T
	if d<<(uint(ay)%32)&2147483644 != aG {
		R = aF
		S = aG
		goto an
	}
	if d&ay == 0 {
		goto e
	}
	U = aF
	goto am
D:
	cy = *(*int32)(unsafe.Add(a, _consts[12]))
	V = cy
	goto E
F:
	m.StepsLeft = b - 1
	Fn5050(m, V, 25248574, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		r = V
		s = aJ
		t = k
		u = p
		v = aK
		w = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1144(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aZ, a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9, l, g, ah int32
	var ai, aj, D, ba, bb, bc, bd, be, bf, bg, p, bh, bi, ak, al, bj int32
	var am, an, ao, ap, bk, E, F, G, h, bl, bm, aq, H, bn, ar, as int32
	var at, q, r, bo, I, n, bp, J, au, bq, br, K, av, bs, bt, L int32
	var aw, bu, bv, ax, s, N, O, ay, bw, bx, e, c, by, P, d, Q int32
	var bz, az, aA, bA, bB, bC, bD, bE, R, bF, bG, bH, t, S, aB, bI int32
	var bJ, bK, bL, bM, bN, bO, aC, bP, bQ, T, bR, aD, bS, bT, aE, bU int32
	var bV, bW, bX, bY, bZ, b0, U, b1, b2, b3, aF, b4, u, b5, b6, v int32
	var b7, w, b8, aG, x, b9, V, i, aH, aI, aJ, aK, W, aL, aM, aN int32
	var X, aO, aP, ca, o, aQ, cb, y, z, cc, aR, cd, ce, cf, cg, ch int32
	var A, ci, cj, ck, cl, B, Y, Z, aS, cm, cn, co, cp, cq, cr, cs int32
	var aT, ct, cu, aa, cv, aU, cw, cx, aV, cy, cz, cA, cB, cC, cD, cE int32
	var C, cF, cG, cH, aW, aX, cI, ab, cJ, cK, ac, cL, aY, cM, cN, cO int32
	var ad, ae, af, ag, cP, cQ, cR, cS, cT, cU, j, cV, cW, cX int32
	_ = cM
	k = 0
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	l = l0
	g = l1
	ah = k
	ai = k
	aj = k
	D = k
l:
	ba = m.G1
	if ba == 2 {
		goto m
	}
	p = k
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	F = ah
	G = ai
	h = aj
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	P = g
	d = F
	Q = G
r:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(p == az) != 0 {
		goto s
	}
	u = Q
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	y = l
	z = D
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	ab = y
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	ac = ab
z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
b:
	cO = m.G1
	if cO == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
k:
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
	l = a4
	g = a9
	ah = a5
	ai = a6
	aj = a7
	D = a8
	goto l
f:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ag
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = af
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	m.StepsLeft = b
	return
m:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	p = bg
	goto n
o:
	bi = m.G0
	ak = 16
	al = bi - ak
	m.G0 = al
	bj = m.G0
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	if am != 0 {
		E = am
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bj-ak)+12)) = an
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if ap == ao {
		E = ao
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	E = bk
g:
	F = E + 312
	G = base.B2i32(g == 0)
	h = al
	goto p
q:
	if G != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if bm&-3 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aq&32512 == 17920 {
		goto D
	}
	ar = g
	as = aq
E:
	at = int32(uint32(as)>>8)&127 - 37
	switch at {
	case 0:
		goto F
	default:
		goto b
	case 11, 12, 13, 14, 16, 17, 18:
		c = 25272160
		goto a
	case 15:
		goto G
	case 22, 23, 24, 25, 26, 27, 31, 32, 64, 72, 73, 74:
		goto H
	case 51, 52:
		goto I
	case 53:
		goto J
	case 54:
		goto K
	case 57:
		goto L
	case 58:
		goto M
	case 59:
		goto N
	case 60:
		goto O
	case 62:
		goto P
	}
D:
	H = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if H == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = H
	as = bn
	goto E
a:
	by = *(*int32)(unsafe.Add(a, uint32(l)+256))
	P = by
	d = c
	Q = at
	goto r
Q:
	r = 0
	bo = m.G0
	I = bo - 16
	if 174 < uint32(q) {
		goto R
	}
	n = q
S:
	if n == 0 {
		e = r
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(bp) <= uint32(n) {
		e = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	au = J + 20
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if bq&1 == 0 {
		goto T
	}
	K = au
U:
	av = int32(uint32(n) >> 9)
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bs) <= uint32(av) {
		s = r
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = *(*int32)(unsafe.Add(a, uint32(bt+av<<2)))
	if L == 0 {
		s = r
		goto h
	}
	aw = L + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if bu&1 == 0 {
		goto V
	}
	ax = aw
W:
	s = ax + n&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = I + 12
	N = 0
	if s == N {
		e = N
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if O == 0 {
		e = N
		goto c
	}
	ay = O + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if bw&32 == 0 {
		e = ay
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = bx
c:
	if e == 0 {
		goto b
	}
	c = e
	goto a
P:
	c = 25330647
	goto a
O:
	c = 25262696
	goto a
N:
	c = 25256504
	goto a
M:
	c = 25239959
	goto a
L:
	c = 25253261
	goto a
K:
	c = 25348025
	goto a
J:
	c = 25348026
	goto a
I:
	c = 25335648
	goto a
H:
	c = 25241245
	goto a
G:
	c = 25182490
	goto a
F:
	q = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	switch q - 37 {
	case 0, 1, 5, 6, 8, 10, 23, 25, 57, 87, 95, 96, 97, 98, 101, 102, 103, 105:
		goto Q
	default:
		goto b
	}
R:
	n = int32(uint32(q) >> 4)
	goto S
T:
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	K = br
	goto U
V:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bv
	goto W
s:
	aA = 0
	bA = m.G1
	if bA == 2 {
		goto X
	}
	t = 25174093
	S = 42
	aB = aA
Y:
	bI = m.G1
	if bI == 2 {
		goto Z
	}
	aC = aA
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	T = aB
ac:
	bR = m.G1
	aD = 0
	if base.B2i32(bR == aD)|base.B2i32(aC == aD) != 0 {
		goto ad
	}
	aE = t
ae:
	bU = m.G1
	if bU == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b4 = m.G1
	if b4 == 1 {
		ad = l
		ae = Q
		af = D
		ag = 0
		goto f
	}
	u = aF
	goto t
X:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	t = bF
	S = bG
	aB = bH
	goto Y
ag:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	aF = 0
	goto i
Z:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto aa
ab:
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	T = bQ
	goto ac
ad:
	m.StepsLeft = b - 1
	bS = Fn9518(m, T, t, S, 2)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ag
	}
	aE = bS
	goto ae
af:
	aF = aE
	goto i
u:
	if d&3 == 0 {
		i = d
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b6 == 0 {
		goto ah
	}
	v = d + 1
	if v&3 == 0 {
		i = v
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b7 == 0 {
		o = v
		goto e
	}
	w = d + 2
	if w&3 == 0 {
		i = w
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b8 == 0 {
		o = w
		goto e
	}
	aG = 3
	x = d + aG
	if x&aG == 0 {
		i = x
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b9 == 0 {
		o = x
		goto e
	}
	V = d + 4
	if V&3 != 0 {
		o = V
		goto e
	}
	i = V
d:
	aH = i - 5
	aI = i - 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 4
	aK = aH + aJ
	W = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = W
		goto ai
	}
	aN = aK
	X = W
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	aP = aN + aO
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ca != 0 {
		aN = aP
		X = X + aO
		goto aj
	}
	o = aP
e:
	aQ = o - d
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+156))
	y = cb
	z = aQ
	goto v
ah:
	aQ = 0
	goto ak
w:
	aR = 0
	cd = m.G1
	if cd == 2 {
		goto al
	}
	B = d
	Y = z
	Z = y
	aS = aR
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	aT = aR
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	aa = aS
aq:
	cv = m.G1
	aU = 0
	if base.B2i32(cv == aU)|base.B2i32(aT == aU) != 0 {
		goto ar
	}
	aV = B
as:
	cy = m.G1
	if cy == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = 1
	cI = m.G1
	if cI == aX {
		ad = y
		ae = u
		af = z
		ag = aX
		goto f
	}
	ab = aW
	goto x
al:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 16
	ch = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = ci
	Y = cj
	Z = ck
	aS = cl
	goto am
au:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	aW = 0
	goto j
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aT = cs
	goto ao
ap:
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = cu
	goto aq
ar:
	m.StepsLeft = b - 1
	cw = Fn9487(m, aa, B, Y, Z)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto au
	}
	aV = cw
	goto as
at:
	aW = aV
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	cK = *(*int32)(unsafe.Add(a, _consts[15]))
	ac = cK
	goto z
A:
	aY = 2
	m.StepsLeft = b - 1
	cM = Fn10848(m, P, ac, aY, h)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ad = ac
		ae = u
		af = z
		ag = aY
		goto f
	}
	goto b
B:
	m.G0 = h + 16
	goto C
}
func Fn1310(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, a4, d, h int32
	var as, G, o, at, p, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, au int32
	var H, f, be, av, I, aw, J, X, bf, ax, Y, bg, bh, bi, bj, bk int32
	var q, bl, bm, bn, bo, bp, K, L, r, ay, Z, bq, br, bs, bt, bu int32
	var bv, bw, N, bx, by, aa, s, bz, az, bA, bB, O, bC, bD, bE, t int32
	var P, bF, aA, bG, bH, aB, bI, ab, bJ, ac, bK, bL, aC, bM, bN, bO int32
	var ad, ae, af, ag, bP, bQ, bR, bS, bT, bU, u, bV, bW, bX, bY, Q int32
	var R, bZ, b0, aD, c, v, b1, w, b2, aE, b3, b4, S, b5, aF, b6 int32
	var b7, l, x, T, b8, aG, U, b9, ca, cb, ah, cc, cd, aH, V, ai int32
	var aI, ce, aJ, aK, aL, aM, aj, ak, al, cf, cg, aN, am, e, ch, W int32
	var ci, cj, ck, cl, cm, cn, aO, co, cp, n, y, an, ao, cq, aP, ap int32
	var cr, aQ, cs, ct, aq, cu, cv, aR, ar, aS, cw, cx, z, A, B, C int32
	var D, E, F, cy, cz, cA, cB, cC, cD, i, cE, cF, cG int32
	_ = bM
	j = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	d = l0
	h = l1
	as = j
	G = j
	o = j
	at = j
	p = j
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	k = j
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	H = as
	f = at
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	J = H
	X = G
m:
	bf = m.G1
	ax = 0
	if base.B2i32(bf == ax)|base.B2i32(k == ax) != 0 {
		goto n
	}
o:
	Q = J
	R = X
b:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	c = Q
	v = R
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	w = h
s:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	b4 = m.G1
	if b4 == 0 {
		aL = w
		aM = c
		aj = v
		ak = o
		al = p
		goto v
	}
	S = w
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	l = v
	x = o
	T = p
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	U = T
A:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	ah = x
C:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	aH = l
E:
	V = aH
	ai = ah
	aI = U
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	aK = c
H:
	aL = S
	aM = aK
	aj = V
	ak = ai
	al = aI
v:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	am = aL
	e = aM
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	W = am
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
N:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
P:
	cl = m.G1
	if cl == 0 {
		goto c
	}
Q:
	cm = m.G1
	if cm == 0 {
		goto R
	}
	n = d
	y = W
	an = aj
	ao = ak
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	ap = ao
U:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(k == 4) != 0 {
		goto V
	}
	aq = y
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	aR = n
Y:
	ar = aR
	aS = aq
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
c:
	cx = m.G1
	if cx == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aY
	h = a4
	as = aZ
	G = a0
	o = a1
	at = a2
	p = a3
	goto g
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = F
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 28
	m.StepsLeft = b
	return
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto i
j:
	bd = m.G0
	au = bd - 48
	m.G0 = au
	H = base.B2i32(uint32(h) < 3904)
	f = au
	goto k
l:
	if H != 0 {
		Q = H
		R = G
		goto b
	}
	av = h & 14
	if av != 0 {
		Q = av
		R = G
		goto b
	}
	I = int32(uint32(h)>>4) - 243
	aw = base.B2i32(9 < uint32(I))
	if 9 < uint32(I) {
		Q = I
		R = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	J = f + 32
	X = aw
	goto m
n:
	Y = 0
	bg = m.G1
	if bg == 2 {
		goto ad
	}
	K = d
	L = 25216488
	r = J
	ay = Y
	Z = Y
ae:
	bq = m.G1
	if bq == 2 {
		goto af
	}
	N = Y
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
	s = ay
ai:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(N == az) != 0 {
		goto aj
	}
	O = L
ak:
	bC = m.G1
	if bC == 0 {
		goto al
	}
	t = r
	P = Z
am:
	bF = m.G1
	if t != 0 {
		goto an
	}
	aA = 1
ao:
	if aA != 0 {
		goto ap
	}
	ac = t
aq:
	bK = m.G1
	if bK == 0 {
		goto ar
	}
as:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(N == 2) != 0 {
		goto at
	}
au:
	bO = m.G1
	if bO == 0 {
		goto av
	}
e:
	bY = m.G1
	if bY == 1 {
		z = d
		A = h
		B = J
		C = X
		D = o
		E = p
		F = 0
		goto a
	}
	goto o
ad:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = bl
	L = bp
	r = bm
	ay = bn
	Z = bo
	goto ae
d:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ag
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = af
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	goto e
af:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	N = bw
	goto ag
ah:
	by = m.G0
	aa = by - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = r
	s = aa
	goto ai
aj:
	m.StepsLeft = b - 1
	bA = Fn9379(m, L, r)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ad = L
		ae = r
		af = Z
		ag = 0
		goto d
	}
	O = bA
	goto ak
al:
	m.StepsLeft = b - 1
	bD = Fn1353(m, K)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	t = bE
	P = bD
	goto am
an:
	aA = bF
	goto ao
ap:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(N == 1) != 0 {
		goto aw
	}
	ab = t
ax:
	bJ = m.G1
	if bJ == 0 {
		goto ay
	}
az:
	ac = ab
	goto aq
aw:
	m.StepsLeft = b - 1
	bH = Fn9960(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		ad = O
		ae = t
		af = P
		ag = aB
		goto d
	}
	ab = bH
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[16])) = ab
	goto az
ar:
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	goto as
at:
	aC = 1
	m.StepsLeft = b - 1
	bM = Fn10848(m, P, ac, aC, s)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aC {
		ad = O
		ae = ac
		af = P
		ag = 2
		goto d
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn1304(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + 16
	goto e
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	c = aD
	v = base.B2i32(1 < uint32(aD))
	goto q
r:
	if v != 0 {
		S = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	w = f + 16
	goto s
t:
	m.StepsLeft = b - 1
	Fn7956(m, d, 25354737, w)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b3 = m.G1
	if b3 == aE {
		z = d
		A = w
		B = c
		C = v
		D = o
		E = p
		F = aE
		goto a
	}
	goto u
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aF
	x = b7
	T = base.B2i32(aF != b6)
	goto y
z:
	if T != 0 {
		V = l
		ai = x
		aI = T
		goto F
	}
	aG = l << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	U = aG
	goto A
B:
	m.StepsLeft = b - 1
	ca = Fn5812(m, x, U, 4, l)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		z = d
		A = S
		B = c
		C = l
		D = x
		E = U
		F = 2
		goto a
	}
	ah = ca
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = cd
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 1
	aJ = ai + V<<2
	*(*int32)(unsafe.Add(a, uint32(aJ))) = S
	aK = aJ
	goto H
I:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	am = base.B2i32(aN == 0)
	e = aN
	goto J
K:
	if am != 0 {
		goto c
	}
	W = base.B2i32(1 < uint32(e))
	goto L
M:
	if W != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto N
O:
	m.StepsLeft = b - 1
	Fn7956(m, d, 25354737, f)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		z = d
		A = W
		B = e
		C = aj
		D = ak
		E = al
		F = 3
		goto a
	}
	goto P
R:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aO
	y = cp
	an = cn
	ao = base.B2i32(aO != co)
	goto S
T:
	if ao != 0 {
		ar = n
		aS = y
		goto Z
	}
	aP = n << 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	ap = aP
	goto U
V:
	aQ = 4
	m.StepsLeft = b - 1
	cs = Fn5812(m, y, ap, aQ, n)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		z = n
		A = y
		B = e
		C = an
		D = ap
		E = al
		F = aQ
		goto a
	}
	aq = cs
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = cv
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(aS+ar<<2))) = an
	goto c
ab:
	m.G0 = f + 48
	goto ac
}
func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aQ = Fn1133(m, b, P)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25255464
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25219446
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
	a3 = Fn1133(m, b, G)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25255464
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25219482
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
func Fn1473(m *base.Module) {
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
	cr = Fn9960(m, 25299987, 8)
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
	v = 25175997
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
	cM = Fn12691(m, v)
	a = m.M
	b = m.StepsLeft
	ag = t
	ah = t + 8
	ai = cM
	goto ap
aq:
	a2 = 0
	m.StepsLeft = b - 1
	cO = Fn9500(m, ah, v, ai, a2)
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
	cR = Fn7227(m, D, aj)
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
	F = 25176004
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
	dk = Fn9513(m, F)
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
	dn = Fn10580(m, G)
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
	dC = Fn9960(m, 25263699, 4)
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
	dU = Fn10725(m, I, am, an, bh, an)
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
	d8 = Fn9960(m, 25337276, 6)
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
	er = Fn4405(m, ap, aq, K)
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
	Fn11085(m, L)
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
	N = 25740656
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
	eW = Fn5623(m, br, N, 25613016)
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
	eZ = Fn7616(m, O)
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
	Fn10672(m, P)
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
	fw = Fn10676(m, P, av, Q)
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
	fK = Fn9960(m, 25338019, 6)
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
	f3 = Fn4405(m, aA, aB, S)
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
	Fn11085(m, T)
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
	U = 25740684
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
	gz = Fn5623(m, bI, U, 25613016)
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
	gC = Fn7616(m, V)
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
	Fn10672(m, W)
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
	g9 = Fn10676(m, W, aG, X)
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
	hn = Fn9960(m, 25339509, 6)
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
	hG = Fn4405(m, aL, aM, Y)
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
	Fn11085(m, Z)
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
	ab = 25740712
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
	ib = Fn5623(m, bZ, ab, 25613016)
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
	ie = Fn7616(m, ac)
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
	Fn10672(m, ad)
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
	iM = Fn10676(m, ad, aS, aT)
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
func Fn1844(m *base.Module, l0 int32, l1 int32) int32 {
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
	if L == 27705784 {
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
	Fn5090(m, B, 27705784)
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
	bY = Fn7636(m, q, 5, 25250488, 3377)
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
	cy = Fn7636(m, r, 5, 25250488, 3377)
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
	df = Fn1757(m, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn1757(m, df, T, F)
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
	dj = Fn1787(m, g, al, F)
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
	Fn5091(m, w, 25238079)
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
	dC = *(*int32)(unsafe.Add(a, _consts[17]))
	X = dC
	goto O
P:
	m.StepsLeft = b - 1
	Fn5050(m, X, 25169620, 0)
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
	dH = *(*int32)(unsafe.Add(a, _consts[18]))
	Y = dH
	goto U
V:
	m.StepsLeft = b - 1
	Fn5050(m, Y, 25191544, 0)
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
	Fn1897(m, av, aw)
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
func Fn1871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if ap == 27705872 {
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
	Fn5090(m, t, 27705872)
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
	Fn5091(m, d, 25269142)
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
	dc = *(*int32)(unsafe.Add(a, _consts[19]))
	U = dc
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5050(m, U, 25238136, 0)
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
	dh = *(*int32)(unsafe.Add(a, _consts[18]))
	as = dh
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5050(m, as, 25191544, 0)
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
	dT = Fn10848(m, f, 3473, aE, aE)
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
	dZ = Fn7609(m, f)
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
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ew = Fn4575(m, ad)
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
	ez = *(*int32)(unsafe.Add(a, _consts[21]))
	if ez <= bK {
		aO = 0
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[22])))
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
	e4 = Fn9523(m, ag, aQ, aR, bO, 2)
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
	Fn1921(m, e, ai, ah)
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
	fJ = *(*int32)(unsafe.Add(a, _consts[23]))
	al = fJ
	goto bw
bx:
	a2 = 1
	m.StepsLeft = b - 1
	fL = Fn4188(m, al, a2, a2)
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
func Fn1922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, dk, dl, dm, dn, do, L, dp, dq, dr, ds, dt, f, h, bB, aT int32
	var af, du, dv, dw, dx, dy, dz, dA, j, dB, dC, ag, bC, aU, dD, bD int32
	var dE, dF, bE, aV, ah, dG, bF, aW, aX, dH, bG, dI, dJ, ai, bH, bI int32
	var bJ, aj, bK, dK, bL, ak, al, dL, am, bM, bN, bO, bP, an, G, H int32
	var dM, bQ, dN, dO, dP, dQ, N, bR, dR, dS, dT, aY, dU, dV, ao, dW int32
	var dX, dY, dZ, d0, d1, bS, d2, d3, O, P, d4, d5, d6, d7, d8, d9 int32
	var ea, aZ, eb, bT, ec, bU, bV, ed, ee, a0, ef, ap, eg, eh, a1, ei int32
	var ej, bW, ek, bX, el, bY, bZ, b0, em, en, eo, ep, eq, er, b1, es int32
	var et, eu, a2, ev, b2, ew, a3, a4, ex, ey, aq, ez, ar, eA, eB, eC int32
	var eD, eE, as, eF, eG, eH, eI, at, a5, a6, b3, eJ, eK, eL, eM, eN int32
	var eO, eP, b4, eQ, eR, eS, a7, a8, eT, b5, eU, eV, b6, eW, eX, eY int32
	var eZ, e0, e1, e2, au, e3, e4, e5, b7, e6, a9, e7, k, b8, ba, bb int32
	var e8, av, e9, fa, fb, w, fc, bc, fd, aw, ax, b9, fe, ff, fg, ca int32
	var i, B, o, ay, fh, fi, bd, cb, cc, cd, fj, be, fk, bf, ce, cf int32
	var fl, fm, bg, cg, ch, ci, fn, fo, cj, I, C, J, bh, ck, cl, D int32
	var cm, cn, co, cp, cq, fp, az, Q, g, fq, R, fr, S, fs, T, U int32
	var ft, cr, fu, aA, fv, fw, fx, fy, cs, fz, aB, fA, fB, fC, fD, ct int32
	var fE, aC, fF, fG, fH, fI, cu, fJ, aD, fK, fL, fM, fN, cv, cw, cx int32
	var cy, E, cz, cA, cB, cC, fO, fP, fQ, fR, fS, cD, c, d, e, fT int32
	var cE, fU, cF, fV, cG, fW, cH, fX, cI, fY, cJ, fZ, cK, f0, cL, f1 int32
	var cM, f2, cN, f3, cO, f4, cP, f5, cQ, f6, cR, f7, cS, f8, cT, f9 int32
	var cU, ga, cV, gb, cW, gc, bi, bj, aE, bk, l, cX, gd, x, p, ge int32
	var n, cY, gf, gg, cZ, gh, gi, c0, gj, gk, c1, gl, gm, c2, gn, gp int32
	var c3, gq, gr, c4, c5, gs, gt, c6, c7, bl, aF, y, z, gu, gv, bm int32
	var gw, c8, gx, bn, gy, gz, bo, gA, gB, bp, gC, gD, bq, gE, gF, br int32
	var gG, gH, A, c9, bs, bt, bu, gI, aG, gJ, gK, gL, gM, gN, V, gO int32
	var gP, gQ, gR, gS, W, q, bv, da, bw, gT, gU, gV, gW, gX, gY, gZ int32
	var X, g0, g1, Y, g2, g3, aH, g4, db, g5, g6, dc, g7, F, g8, dd int32
	var aI, Z, g9, de, df, aJ, ha, hb, dg, hc, aa, hd, he, aK, hf, hg int32
	var hh, dh, hi, K, aL, bx, hj, hk, hl, hm, aM, by, bz, hn, ho, hp int32
	var di, hq, aN, aO, aP, aQ, aR, hr, hs, ht, hu, hv, hw, ab, hx, hy int32
	var hz, aS, hA, ac, hB, hC, hD, hE, dj, bA, hF, r, s, t, u, v int32
	var hG, hH, hI, hJ, hK, hL, ad, hM, hN, hO int32
	ae = 0
	dk = m.G1
	if dk == 2 {
		goto n
	}
	f = l0
	h = l1
	bB = ae
	aT = ae
	af = ae
o:
	du = m.G1
	if du == 2 {
		goto p
	}
	j = ae
q:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto r
	}
	ag = base.B2i32(h == 2)
s:
	if ag != 0 {
		goto t
	}
	bC = 1
u:
	aU = 0
	dD = m.G1
	if base.B2i32(dD == aU)|base.B2i32(j == aU) != 0 {
		goto v
	}
	bD = aU
w:
	if bD != 0 {
		goto x
	}
y:
	dF = m.G1
	if dF == 0 {
		goto z
	}
	aV = ag
	ah = aT
A:
	dG = m.G1
	if ah != 0 {
		goto B
	}
	bF = 1
C:
	if bF != 0 {
		goto D
	}
	aj = aV
	bK = ah
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	ak = bK
	al = af
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	an = aj
	G = ak
	H = al
I:
	dM = m.G1
	if an != 0 {
		goto J
	}
	bQ = 1
K:
	if bQ != 0 {
		goto L
	}
M:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto N
	}
	N = base.B2i32(h == 2)
O:
	if N != 0 {
		goto P
	}
	bR = 1
Q:
	if bR != 0 {
		goto R
	}
	a3 = f
	a4 = N
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	aq = a3
U:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
	a9 = aq
W:
	e7 = m.G1
	if e7 == 0 {
		goto X
	}
	k = a9
	b8 = a4
	ba = G
	bb = H
Y:
	e8 = m.G1
	if e8 != 0 {
		goto Z
	}
	av = 2
aa:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
	w = ba
ac:
	fc = m.G1
	if fc != 0 {
		goto ad
	}
	bc = base.B2i32(w == 2)
ae:
	fd = m.G1
	if fd == 0 {
		goto af
	}
	bt = av
	bu = bc
ag:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 7) != 0 {
		goto ah
	}
	ac = bt
ai:
	hB = m.G1
	if base.B2i32(hB == 0)&base.B2i32(h == 2) != 0 {
		bA = ac
		goto g
	}
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 8) != 0 {
		goto aj
	}
	dj = ac
ak:
	bA = dj
g:
	hF = m.G1
	if hF == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	dq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = dp
	h = dt
	bB = dq
	aT = dr
	af = ds
	goto o
a:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = v
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = u
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	m.StepsLeft = b
	return 0
p:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	j = dA
	goto q
r:
	ag = bB
	goto s
t:
	bC = dB
	goto u
v:
	bD = bC
	goto w
x:
	m.StepsLeft = b - 1
	Fn9531(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		r = f
		s = ag
		t = aT
		u = af
		v = 0
		goto a
	}
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = bE
	ah = bE & 4
	goto A
B:
	bF = dG
	goto C
D:
	aW = aV
	aX = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(j == 1) != 0 {
		goto an
	}
ao:
	dJ = m.G1
	if dJ == 0 {
		goto ap
	}
	bI = aW
	bJ = aX
aq:
	aj = bI
	bK = bJ
	goto E
an:
	m.StepsLeft = b - 1
	Fn1915(m, f, h)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dI = m.G1
	if dI == bG {
		r = f
		s = aW
		t = aX
		u = af
		v = bG
		goto a
	}
	goto ao
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = base.B2i32(ai&4 == 0)
	if ai&4 == 0 {
		aW = ai
		aX = bH
		goto am
	}
	bI = ai
	bJ = bH
	goto aq
F:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = bL
	al = base.B2i32(bL == 2)
	goto G
H:
	if al == 0 {
		goto ar
	}
	bO = ak
	bP = al
as:
	an = aj & 512
	G = bO
	H = bP
	goto I
ar:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bN = base.B2i32(am != bM)
	if am != bM {
		k = f
		b8 = aj
		ba = bN
		bb = am
		goto Y
	}
	bO = bN
	bP = am
	goto as
J:
	bQ = dM
	goto K
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 2) != 0 {
		goto at
	}
au:
	goto M
at:
	m.StepsLeft = b - 1
	Fn1925(m, f, h)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		r = f
		s = an
		t = G
		u = H
		v = 2
		goto a
	}
	goto au
N:
	N = an
	goto O
P:
	bR = dP
	goto Q
R:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 3) != 0 {
		goto av
	}
	aY = N
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	ao = f
ay:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 4) != 0 {
		goto az
	}
	b2 = ao
aA:
	ew = m.G1
	if ew == 0 {
		goto aB
	}
	a3 = b2
	a4 = aY
	goto S
av:
	m.StepsLeft = b - 1
	dS = Fn9490(m, h, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		r = f
		s = N
		t = G
		u = H
		v = 3
		goto a
	}
	aY = dS
	goto aw
ax:
	dV = *(*int32)(unsafe.Add(a, uint32(f)+132))
	ao = dV
	goto ay
az:
	dX = m.G1
	if dX == 2 {
		goto aC
	}
	O = h
	P = ao
aD:
	d4 = m.G1
	if d4 == 2 {
		goto aE
	}
	aZ = 0
aF:
	eb = m.G1
	if P != 0 {
		goto aG
	}
	bT = 1
aH:
	if bT != 0 {
		goto aI
	}
	ap = O
aJ:
	eg = m.G1
	if eg == 0 {
		goto aK
	}
	a1 = P
aL:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aZ == 1) != 0 {
		goto aM
	}
	bX = ap
aN:
	el = m.G1
	if el == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ev = m.G1
	if ev == 1 {
		r = ao
		s = aY
		t = G
		u = H
		v = 4
		goto a
	}
	b2 = a2
	goto aA
aC:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	O = d2
	P = d3
	goto aD
h:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = b0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = bY
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = bZ
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	a2 = 0
	goto f
aE:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aZ = ea
	goto aF
aG:
	bT = eb
	goto aH
aI:
	ec = m.G1
	bU = 0
	if base.B2i32(ec == bU)|base.B2i32(aZ == bU) != 0 {
		goto aP
	}
	a0 = O
aQ:
	ef = m.G1
	if ef == 0 {
		goto aR
	}
	ap = a0
	goto aJ
aP:
	bV = 0
	m.StepsLeft = b - 1
	ed = Fn4607(m, O, bV)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bY = O
		bZ = P
		b0 = bV
		goto h
	}
	a0 = ed
	goto aQ
aR:
	a2 = a0
	goto f
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(P+68)))
	a1 = eh & 16777215
	goto aL
aM:
	m.StepsLeft = b - 1
	ej = Fn4607(m, ap, a1)
	a = m.M
	b = m.StepsLeft
	bW = 1
	ek = m.G1
	if ek == bW {
		bY = ap
		bZ = a1
		b0 = bW
		goto h
	}
	bX = ej
	goto aN
aO:
	a2 = bX
	goto f
aB:
	m.StepsLeft = b
	return h
T:
	ey = *(*int32)(unsafe.Add(a, uint32(a3)+132))
	aq = ey
	goto U
V:
	ar = 0
	eA = m.G1
	if eA == 2 {
		goto aS
	}
	at = ar
	a5 = ar
	a6 = aq
	b3 = ar
aT:
	eJ = m.G1
	if eJ == 2 {
		goto aU
	}
	b4 = ar
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
	a7 = a6
	a8 = b3
aX:
	eT = m.G1
	b5 = 0
	if base.B2i32(eT == b5)|base.B2i32(b4 == b5) != 0 {
		goto aY
	}
	b6 = at
aZ:
	eW = m.G1
	if eW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e6 = m.G1
	if e6 == 1 {
		r = aq
		s = a4
		t = G
		u = H
		v = 5
		goto a
	}
	a9 = b7
	goto W
aS:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	eG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eF
	a5 = eG
	a6 = eH
	b3 = eI
	goto aT
a1:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a8
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	b7 = 0
	goto i
aU:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b4 = eP
	goto aV
aW:
	eR = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	eS = Fn4571(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = eS
	a8 = eR
	goto aX
aY:
	m.StepsLeft = b - 1
	eU = Fn9518(m, a8, at, a5, a7)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto a1
	}
	b6 = eU
	goto aZ
a0:
	b7 = b6
	goto i
X:
	m.StepsLeft = b
	return a9
Z:
	av = b8
	goto aa
ab:
	m.StepsLeft = b - 1
	fa = Fn1900(m, k)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		r = k
		s = av
		t = ba
		u = bb
		v = 6
		goto a
	}
	w = fa
	goto ac
ad:
	bc = bb
	goto ae
af:
	if bc != 0 {
		bA = av
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ax <= aw {
		goto a2
	}
	b9 = w + 16
	fe = *(*int32)(unsafe.Add(a, uint32(k)+112))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ff&32 != 0 {
		goto a3
	}
	ca = b9
a4:
	i = ca + aw
	B = ax - aw
	o = 0
	if i == o {
		goto a5
	}
	ay = fe ^ -1
	if 23 <= uint32(B) {
		goto a6
	}
	bi = ay
	bj = i
	aE = B
a7:
	if 8 <= uint32(aE) {
		goto a8
	}
	aF = bi
	y = bj
	z = aE
a9:
	if z == 0 {
		A = aF
		goto b
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	gv = *(*int32)(unsafe.Add(a, uint32((gu^aF)&255<<2)+uint32(_consts[24])))
	bm = gv ^ int32(uint32(aF)>>8)
	if z == 1 {
		A = bm
		goto b
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	c8 = 2
	gx = *(*int32)(unsafe.Add(a, uint32((gw^bm)&255<<(uint(c8)%32))+uint32(_consts[24])))
	bn = gx ^ int32(uint32(bm)>>8)
	if z == c8 {
		A = bn
		goto b
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gz = *(*int32)(unsafe.Add(a, uint32((gy^bn)&255<<2)+uint32(_consts[24])))
	bo = gz ^ int32(uint32(bn)>>8)
	if z == 3 {
		A = bo
		goto b
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	gB = *(*int32)(unsafe.Add(a, uint32((gA^bo)&255<<2)+uint32(_consts[24])))
	bp = gB ^ int32(uint32(bo)>>8)
	if z == 4 {
		A = bp
		goto b
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	gD = *(*int32)(unsafe.Add(a, uint32((gC^bp)&255<<2)+uint32(_consts[24])))
	bq = gD ^ int32(uint32(bp)>>8)
	if z == 5 {
		A = bq
		goto b
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32((gE^bq)&255<<2)+uint32(_consts[24])))
	br = gF ^ int32(uint32(bq)>>8)
	if z == 6 {
		A = br
		goto b
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	gH = *(*int32)(unsafe.Add(a, uint32((gG^br)&255<<2)+uint32(_consts[24])))
	A = gH ^ int32(uint32(br)>>8)
b:
	c9 = A ^ -1
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = c9
	bs = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(k)+124)) = bs
	bt = bs
	bu = ax
	goto ag
a2:
	bs = aw - ax
	goto bb
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = fg
	goto a4
a5:
	c9 = 0
	goto ba
a6:
	if i&3 == 0 {
		I = ay
		C = i
		J = B
		goto c
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fi = *(*int32)(unsafe.Add(a, uint32((fh^ay)&255<<2)+uint32(_consts[24])))
	bd = fi ^ int32(uint32(ay)>>8)
	cb = 1
	cc = i + cb
	cd = B - cb
	if cd == 0 {
		goto j
	}
	if cc&3 == 0 {
		goto j
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	be = 2
	fk = *(*int32)(unsafe.Add(a, uint32((fj^bd)&255<<(uint(be)%32))+uint32(_consts[24])))
	bf = fk ^ int32(uint32(bd)>>8)
	ce = i + be
	cf = B - be
	if cf == 0 {
		goto k
	}
	if ce&3 == 0 {
		goto k
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	fm = *(*int32)(unsafe.Add(a, uint32((fl^bf)&255<<2)+uint32(_consts[24])))
	bg = fm ^ int32(uint32(bf)>>8)
	cg = 3
	ch = i + cg
	ci = B - cg
	if ci == 0 {
		goto l
	}
	if ch&3 == 0 {
		goto l
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	fo = *(*int32)(unsafe.Add(a, uint32((fn^bg)&255<<2)+uint32(_consts[24])))
	cj = 4
	I = fo ^ int32(uint32(bg)>>8)
	C = i + cj
	J = B - cj
c:
	bh = base.I32_div_u_s(J, int32(20))
	ck = bh - 1
	if ck == 0 {
		goto bc
	}
	cl = I
	D = C
	cm = o
	cn = o
	co = o
	cp = o
	cq = ck
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	az = fp ^ cl
	Q = 22
	g = 1020
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(Q)%32))&g)+uint32(_consts[25])))
	R = 14
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(R)%32))&g)+uint32(_consts[26])))
	S = 6
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(S)%32))&g)+uint32(_consts[27])))
	T = 255
	U = 2
	ft = *(*int32)(unsafe.Add(a, uint32(az&T<<(uint(U)%32))+uint32(_consts[28])))
	cr = fq ^ (fr ^ (fs ^ ft))
	fu = *(*int32)(unsafe.Add(a, uint32(D+16)))
	aA = fu ^ cp
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(Q)%32))&g)+uint32(_consts[25])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(R)%32))&g)+uint32(_consts[26])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(S)%32))&g)+uint32(_consts[27])))
	fy = *(*int32)(unsafe.Add(a, uint32(aA&T<<(uint(U)%32))+uint32(_consts[28])))
	cs = fv ^ (fw ^ (fx ^ fy))
	fz = *(*int32)(unsafe.Add(a, uint32(D+12)))
	aB = fz ^ co
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(Q)%32))&g)+uint32(_consts[25])))
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(R)%32))&g)+uint32(_consts[26])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(S)%32))&g)+uint32(_consts[27])))
	fD = *(*int32)(unsafe.Add(a, uint32(aB&T<<(uint(U)%32))+uint32(_consts[28])))
	ct = fA ^ (fB ^ (fC ^ fD))
	fE = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aC = fE ^ cm
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(Q)%32))&g)+uint32(_consts[25])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(R)%32))&g)+uint32(_consts[26])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(S)%32))&g)+uint32(_consts[27])))
	fI = *(*int32)(unsafe.Add(a, uint32(aC&T<<(uint(U)%32))+uint32(_consts[28])))
	cu = fF ^ (fG ^ (fH ^ fI))
	fJ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aD = fJ ^ cn
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(Q)%32))&g)+uint32(_consts[25])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(R)%32))&g)+uint32(_consts[26])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(S)%32))&g)+uint32(_consts[27])))
	fN = *(*int32)(unsafe.Add(a, uint32(aD&T<<(uint(U)%32))+uint32(_consts[28])))
	cv = fK ^ (fL ^ (fM ^ fN))
	cw = cq - 1
	if cw != 0 {
		cl = cr
		D = D + 20
		cm = cu
		cn = cv
		co = ct
		cp = cs
		cq = cw
		goto bd
	}
	cx = 20
	cy = cr
	E = C + bh*cx - cx
	cz = cu
	cA = cv
	cB = ct
	cC = cs
be:
	fO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(E)))
	cD = fS ^ cy
	c = 8
	d = 255
	e = 2
	fT = *(*int32)(unsafe.Add(a, uint32(cD&d<<(uint(e)%32))+uint32(_consts[24])))
	cE = int32(uint32(cD)>>(uint(c)%32)) ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(cE&d<<(uint(e)%32))+uint32(_consts[24])))
	cF = int32(uint32(cE)>>(uint(c)%32)) ^ fU
	fV = *(*int32)(unsafe.Add(a, uint32(cF&d<<(uint(e)%32))+uint32(_consts[24])))
	cG = int32(uint32(cF)>>(uint(c)%32)) ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(cG&d<<(uint(e)%32))+uint32(_consts[24])))
	cH = fR ^ (fW ^ cA) ^ int32(uint32(cG)>>(uint(c)%32))
	fX = *(*int32)(unsafe.Add(a, uint32(cH&d<<(uint(e)%32))+uint32(_consts[24])))
	cI = int32(uint32(cH)>>(uint(c)%32)) ^ fX
	fY = *(*int32)(unsafe.Add(a, uint32(cI&d<<(uint(e)%32))+uint32(_consts[24])))
	cJ = int32(uint32(cI)>>(uint(c)%32)) ^ fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ&d<<(uint(e)%32))+uint32(_consts[24])))
	cK = int32(uint32(cJ)>>(uint(c)%32)) ^ fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cK&d<<(uint(e)%32))+uint32(_consts[24])))
	cL = fQ ^ (f0 ^ cz) ^ int32(uint32(cK)>>(uint(c)%32))
	f1 = *(*int32)(unsafe.Add(a, uint32(cL&d<<(uint(e)%32))+uint32(_consts[24])))
	cM = int32(uint32(cL)>>(uint(c)%32)) ^ f1
	f2 = *(*int32)(unsafe.Add(a, uint32(cM&d<<(uint(e)%32))+uint32(_consts[24])))
	cN = int32(uint32(cM)>>(uint(c)%32)) ^ f2
	f3 = *(*int32)(unsafe.Add(a, uint32(cN&d<<(uint(e)%32))+uint32(_consts[24])))
	cO = int32(uint32(cN)>>(uint(c)%32)) ^ f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cO&d<<(uint(e)%32))+uint32(_consts[24])))
	cP = fP ^ (f4 ^ cB) ^ int32(uint32(cO)>>(uint(c)%32))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP&d<<(uint(e)%32))+uint32(_consts[24])))
	cQ = int32(uint32(cP)>>(uint(c)%32)) ^ f5
	f6 = *(*int32)(unsafe.Add(a, uint32(cQ&d<<(uint(e)%32))+uint32(_consts[24])))
	cR = int32(uint32(cQ)>>(uint(c)%32)) ^ f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cR&d<<(uint(e)%32))+uint32(_consts[24])))
	cS = int32(uint32(cR)>>(uint(c)%32)) ^ f7
	f8 = *(*int32)(unsafe.Add(a, uint32(cS&d<<(uint(e)%32))+uint32(_consts[24])))
	cT = fO ^ (f8 ^ cC) ^ int32(uint32(cS)>>(uint(c)%32))
	f9 = *(*int32)(unsafe.Add(a, uint32(cT&d<<(uint(e)%32))+uint32(_consts[24])))
	cU = int32(uint32(cT)>>(uint(c)%32)) ^ f9
	ga = *(*int32)(unsafe.Add(a, uint32(cU&d<<(uint(e)%32))+uint32(_consts[24])))
	cV = int32(uint32(cU)>>(uint(c)%32)) ^ ga
	gb = *(*int32)(unsafe.Add(a, uint32(cV&d<<(uint(e)%32))+uint32(_consts[24])))
	cW = int32(uint32(cV)>>(uint(c)%32)) ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(cW&d<<(uint(e)%32))+uint32(_consts[24])))
	bi = int32(uint32(cW)>>(uint(c)%32)) ^ gc
	bj = E + 20
	aE = J + bh*-20
	goto a7
j:
	I = bd
	C = cc
	J = cd
	goto c
k:
	I = bf
	C = ce
	J = cf
	goto c
l:
	I = bg
	C = ch
	J = ci
	goto c
bc:
	cy = I
	E = C
	cz = o
	cA = o
	cB = o
	cC = o
	goto be
a8:
	bk = bi
	l = bj
	cX = aE
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = 255
	p = 2
	ge = *(*int32)(unsafe.Add(a, uint32((gd^bk)&x<<(uint(p)%32))+uint32(_consts[24])))
	n = 8
	cY = ge ^ int32(uint32(bk)>>(uint(n)%32))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	gg = *(*int32)(unsafe.Add(a, uint32((gf^cY)&x<<(uint(p)%32))+uint32(_consts[24])))
	cZ = int32(uint32(cY)>>(uint(n)%32)) ^ gg
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	gi = *(*int32)(unsafe.Add(a, uint32((gh^cZ)&x<<(uint(p)%32))+uint32(_consts[24])))
	c0 = int32(uint32(cZ)>>(uint(n)%32)) ^ gi
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	gk = *(*int32)(unsafe.Add(a, uint32((gj^c0)&x<<(uint(p)%32))+uint32(_consts[24])))
	c1 = int32(uint32(c0)>>(uint(n)%32)) ^ gk
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	gm = *(*int32)(unsafe.Add(a, uint32((gl^c1)&x<<(uint(p)%32))+uint32(_consts[24])))
	c2 = int32(uint32(c1)>>(uint(n)%32)) ^ gm
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	gp = *(*int32)(unsafe.Add(a, uint32((gn^c2)&x<<(uint(p)%32))+uint32(_consts[24])))
	c3 = int32(uint32(c2)>>(uint(n)%32)) ^ gp
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	gr = *(*int32)(unsafe.Add(a, uint32((gq^c3)&x<<(uint(p)%32))+uint32(_consts[24])))
	c4 = int32(uint32(c3)>>(uint(n)%32)) ^ gr
	c5 = 7
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l+c5))))
	gt = *(*int32)(unsafe.Add(a, uint32((gs^c4)&x<<(uint(p)%32))+uint32(_consts[24])))
	c6 = int32(uint32(c4)>>(uint(n)%32)) ^ gt
	c7 = l + n
	bl = cX - n
	if uint32(c5) < uint32(bl) {
		bk = c6
		l = c7
		cX = bl
		goto bf
	}
	aF = c6
	y = c7
	z = bl
	goto a9
ah:
	aG = 0
	gJ = m.G1
	if gJ == 2 {
		goto bg
	}
	W = k
	q = w
	bv = aG
	da = aG
	bw = aG
bh:
	gT = m.G1
	if gT == 2 {
		goto bi
	}
	X = aG
bj:
	g0 = m.G1
	if g0 == 0 {
		goto bk
	}
	Y = da
bl:
	g2 = m.G1
	if g2 == 0 {
		goto bm
	}
	aH = W
bn:
	g4 = m.G1
	db = 0
	if base.B2i32(g4 == db)|base.B2i32(X == db) != 0 {
		goto bo
	}
	dc = aH
bp:
	g7 = m.G1
	if g7 == 0 {
		goto bq
	}
	F = dc
br:
	g8 = m.G1
	if g8 == 0 {
		goto bs
	}
	aI = bv
	Z = bw
bt:
	g9 = m.G1
	if g9 == 0 {
		goto bu
	}
	aJ = aI
bv:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(X == 1) != 0 {
		goto bw
	}
	aa = q
bx:
	hd = m.G1
	if hd == 0 {
		goto by
	}
	aK = F
bz:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(X == 2) != 0 {
		goto bA
	}
	dh = aK
bB:
	hi = m.G1
	if hi == 0 {
		goto bC
	}
	K = dh
	aL = aa
	bx = aJ
m:
	hj = m.G1
	if hj == 0 {
		goto bD
	}
	aM = K
	by = bx
	bz = Z
bE:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(X == 3) != 0 {
		goto bF
	}
	di = aM
bG:
	hq = m.G1
	if hq == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hA = m.G1
	if hA == 1 {
		r = k
		s = bt
		t = w
		u = bu
		v = 7
		goto a
	}
	ac = aS
	goto ai
bg:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 20
	gN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(V)))
	gP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(V)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = gO
	q = gS
	bv = gP
	da = gQ
	bw = gR
	goto bh
e:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = aR
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aQ
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 20
	aS = 0
	goto d
bi:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	X = gZ
	goto bj
bk:
	g1 = *(*int32)(unsafe.Add(a, uint32(W)+136))
	Y = g1
	goto bl
bm:
	if Y != 0 {
		F = W
		goto br
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(W)+132))
	aH = g3
	goto bn
bo:
	m.StepsLeft = b - 1
	g5 = Fn4608(m, q, aH)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		aN = aH
		aO = q
		aP = bv
		aQ = bw
		aR = 0
		goto e
	}
	dc = g5
	goto bp
bq:
	aS = q
	goto d
bs:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+140))
	aI = base.B2i32(dd == 0)
	Z = dd
	goto bt
bu:
	if aI != 0 {
		K = F
		aL = q
		bx = aI
		goto m
	}
	m.StepsLeft = b - 1
	de = Fn4572(m, Y)
	a = m.M
	b = m.StepsLeft
	df = base.B2i32(de == 0)
	if de == 0 {
		K = F
		aL = q
		bx = df
		goto m
	}
	aJ = df
	goto bv
bw:
	m.StepsLeft = b - 1
	hb = Fn10487(m, Z, q, 131072)
	a = m.M
	b = m.StepsLeft
	dg = 1
	hc = m.G1
	if hc == dg {
		aN = F
		aO = q
		aP = aJ
		aQ = Z
		aR = dg
		goto e
	}
	aa = hb
	goto bx
by:
	he = *(*int32)(unsafe.Add(a, uint32(F)+132))
	aK = he
	goto bz
bA:
	m.StepsLeft = b - 1
	hg = Fn4608(m, aa, aK)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aN = aK
		aO = aa
		aP = aJ
		aQ = Z
		aR = 2
		goto e
	}
	dh = hg
	goto bB
bC:
	aS = aa
	goto d
bD:
	hk = *(*int32)(unsafe.Add(a, uint32(K)+132))
	hl = *(*int32)(unsafe.Add(a, uint32(K)+116))
	hm = *(*int32)(unsafe.Add(a, uint32(K)+144))
	aM = hm
	by = hl
	bz = hk
	goto bE
bF:
	m.StepsLeft = b - 1
	ho = Fn9523(m, aL, Y, bz, by, aM)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		aN = aM
		aO = aL
		aP = by
		aQ = bz
		aR = 3
		goto e
	}
	di = ho
	goto bG
bH:
	aS = di
	goto d
aj:
	m.StepsLeft = b - 1
	hD = Fn9573(m, h, ac)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		r = k
		s = ac
		t = w
		u = bu
		v = 8
		goto a
	}
	dj = hD
	goto ak
al:
	m.StepsLeft = b
	return bA
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bt, bu, bv, bw, bx, e, by, bz, bA, bB, bC, bD, bE, bF, i int32
	var j, k, aE, aF, ak, al, y, bG, bH, bI, bJ, bK, bL, bM, g, bN int32
	var bO, aG, bP, P, d, bQ, bR, bS, am, bT, an, z, A, B, C, Q int32
	var aH, bU, bV, aI, aJ, bW, bX, bY, bZ, b0, aK, b1, b2, R, aL, b3 int32
	var b4, b5, b6, b7, b8, b9, aM, ca, cb, S, cc, aN, ao, cd, ce, l int32
	var cf, aO, cg, aP, ch, ci, cj, ck, cl, cm, aQ, cn, co, cp, aR, cq int32
	var aS, T, cr, cs, ct, aT, cu, ap, cv, cw, c, D, aU, aV, aq, cx int32
	var aW, U, V, cy, aX, cz, n, cA, cB, cC, cD, cE, E, cF, cG, cH int32
	var cI, cJ, W, aY, aZ, a0, a1, cK, cL, cM, cN, cO, cP, cQ, X, cR int32
	var cS, a2, a3, a4, ar, cT, cU, F, G, H, Y, cV, a5, Z, cW, a6 int32
	var cX, cY, I, cZ, a7, o, a8, c0, a9, aa, c1, c2, ba, c3, p, c4 int32
	var as, c5, ab, c6, c7, at, c8, c9, bb, da, au, av, aw, ax, db, dc int32
	var dd, de, df, dg, J, dh, di, dj, bc, dk, ay, dl, ac, dm, dn, bd int32
	var az, do, K, L, N, O, dp, be, dq, bf, dr, ds, dt, du, dv, bg int32
	var dw, dx, ad, bh, dy, dz, dA, dB, dC, dD, dE, bi, dF, dG, ae, dH int32
	var bj, aA, dI, dJ, q, dK, bk, dL, bl, dM, dN, dO, dP, dQ, dR, bm int32
	var dS, dT, dU, bn, dV, bo, dW, dX, bp, aB, af, dY, ag, dZ, d0, d1 int32
	var aC, d2, ah, bq, d3, d4, d5, br, ai, bs, aD, d6, d7, d8, aj, d9 int32
	var r, s, t, u, v, w, x, ea, eb, ec, ed, ee, ef, f, eg, eh int32
	var ei int32
	_ = d7
	h = 0
	bt = m.G1
	if bt == 2 {
		goto g
	}
	i = l0
	j = l1
	k = l2
	aE = h
	aF = h
	ak = h
	al = h
	y = h
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	g = h
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	P = aE
	d = aF
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	z = i
	A = k
	B = P
	C = ak
	Q = al
n:
	aH = 1
	bU = m.G1
	if bU|A == 0 {
		T = z<<(uint(aH)%32) | aH
		goto o
	}
	bV = m.G1
	aI = 0
	if base.B2i32(bV == aI)|base.B2i32(g == aI) != 0 {
		goto p
	}
	aS = z
q:
	T = aS
o:
	cr = m.G1
	if cr == 0 {
		goto r
	}
s:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	ap = T
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	c = ap
	D = A
	aU = B
	aV = C
	aq = Q
w:
	cx = m.G1
	if cx == 0 {
		goto x
	}
	U = aU
	V = aV
y:
	cy = m.G1
	if V != 0 {
		goto z
	}
	aX = 1
A:
	if aX != 0 {
		goto B
	}
	ac = U
C:
	dm = m.G1
	if dm == 0 {
		goto D
	}
	K = D
	L = V
	N = aq
	O = y
E:
	dp = m.G1
	if dp|N == 0 {
		goto F
	}
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	bo = K
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	bp = ac
J:
	aB = bo
	af = bp
K:
	dY = m.G1
	if dY == 0 {
		goto L
	}
	ag = aB
M:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	aC = ag
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	ai = c
	bs = aC
	aD = af
Q:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	aj = ai
b:
	d9 = m.G1
	if d9 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = by
	j = bF
	k = bz
	aE = bA
	aF = bB
	ak = bC
	al = bD
	y = bE
	goto h
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = x
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 32
	m.StepsLeft = b
	return 0
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	g = bM
	goto j
k:
	bO = m.G0
	aG = bO - 32
	m.G0 = aG
	bP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = bP
	d = aG
	goto l
m:
	if P != 0 {
		c = i
		D = k
		aU = P
		aV = ak
		aq = al
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+64))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+52))
	am = *(*int32)(unsafe.Add(a, uint32(i)+76))
	bT = base.B2i32(uint32(am) < uint32(k))
	if uint32(am) < uint32(k) {
		goto U
	}
	an = k
V:
	z = an
	A = base.B2i32(1073741823 < uint32(an))
	B = bR
	C = bS
	Q = bT
	goto n
U:
	an = am
	goto V
p:
	aJ = 0
	bW = m.G1
	if bW == 2 {
		goto W
	}
	R = z
	aL = aJ
X:
	b3 = m.G1
	if b3 == 2 {
		goto Y
	}
	aM = aJ
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	S = aL
ab:
	cc = m.G1
	aN = 0
	if base.B2i32(cc == aN)|base.B2i32(aM == aN) != 0 {
		goto ac
	}
	l = S
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		r = z
		s = A
		t = B
		u = C
		v = Q
		w = y
		x = 0
		goto a
	}
	aS = aR
	goto q
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	R = b1
	aL = b2
	goto X
af:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = R
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = S
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aR = 0
	goto d
Y:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aM = b9
	goto Z
aa:
	cb = *(*int32)(unsafe.Add(a, _consts[23]))
	S = cb
	goto ab
ac:
	ao = 1
	m.StepsLeft = b - 1
	cd = Fn4188(m, S, ao, ao)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == ao {
		goto af
	}
	l = cd
	goto ad
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aO&16384 != 0 {
		goto ag
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = R
	aP = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aP
	aR = l
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = aO&-16744449 | 32768
	aP = R
	goto ah
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	goto s
t:
	m.StepsLeft = b - 1
	ct = Fn10848(m, C, B, 2, d)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cu = m.G1
	if cu == aT {
		r = T
		s = A
		t = B
		u = C
		v = Q
		w = y
		x = aT
		goto a
	}
	ap = ct
	goto u
v:
	if ap != 2 {
		cw = *(*int32)(unsafe.Add(a, uint32(j)+12))
		aj = cw
		goto b
	}
	aj = 0
	goto b
x:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	U = aW
	V = base.B2i32(aW != 2)
	goto y
z:
	aX = cy
	goto A
B:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 2) != 0 {
		goto ai
	}
	ay = U
aj:
	dl = m.G1
	if dl == 0 {
		goto ak
	}
al:
	ac = ay
	goto C
ai:
	n = 0
	cA = m.G1
	if cA == 2 {
		goto am
	}
	W = n
	aY = n
	aZ = n
	a0 = n
	a1 = n
an:
	cK = m.G1
	if cK == 2 {
		goto ao
	}
	X = n
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	F = aY
	G = aZ
	H = a0
	Y = a1
ar:
	cV = m.G1
	if cV == 0 {
		goto as
	}
	Z = W
at:
	cW = m.G1
	a6 = 0
	if base.B2i32(cW == a6)|base.B2i32(X == a6) != 0 {
		goto au
	}
	I = F
av:
	cZ = m.G1
	if cZ == 0 {
		goto aw
	}
	o = Z
	a8 = I
ax:
	c0 = m.G1
	if c0 == 0 {
		goto ay
	}
	aa = a8
az:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(X == 1) != 0 {
		goto aA
	}
	p = aa
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
	as = G
aD:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(X == 2) != 0 {
		goto aE
	}
	at = o
aF:
	c8 = m.G1
	if c8 == 0 {
		goto aG
	}
aH:
	bb = p
aI:
	da = m.G1
	if da == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dk = m.G1
	if dk == 1 {
		r = c
		s = D
		t = U
		u = V
		v = aq
		w = y
		x = 2
		goto a
	}
	ay = bc
	goto aj
am:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	cG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	W = cF
	aY = cJ
	aZ = cG
	a0 = cH
	a1 = cI
	goto an
c:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ax
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = Y
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bc = 0
	goto e
ao:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	X = cQ
	goto ap
aq:
	cS = m.G0
	a2 = cS - 16
	m.G0 = a2
	a3 = W + 17
	a4 = 24
	if uint32(a4) < uint32(a3) {
		goto aK
	}
	ar = a4
aL:
	m.StepsLeft = b - 1
	cT = Fn5769(m, ar)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[10]))
	F = base.B2i32(cT == 0)
	G = ar
	H = a2
	Y = cU
	goto ar
aK:
	ar = a3
	goto aL
as:
	if F != 0 {
		o = W
		a8 = F
		goto ax
	}
	m.StepsLeft = b - 1
	a5 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a5
	Z = a5
	goto at
au:
	m.StepsLeft = b - 1
	cX = Fn5615(m, Z, Y, 5, G)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		au = Z
		av = F
		aw = G
		ax = 0
		goto c
	}
	I = cX
	goto av
aw:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(I+16))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(I+12))) = a7
	bb = I
	goto aI
ay:
	m.StepsLeft = b - 1
	a9 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a9
	aa = a9
	goto az
aA:
	m.StepsLeft = b - 1
	c2 = Fn5615(m, aa, Y, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c3 = m.G1
	if c3 == ba {
		au = o
		av = aa
		aw = G
		ax = ba
		goto c
	}
	p = c2
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = o
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	as = p + 16
	goto aD
aE:
	ab = 1
	m.StepsLeft = b - 1
	c6 = Fn5817(m, ab, o, ab, ab)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == ab {
		au = o
		av = p
		aw = as
		ax = 2
		goto c
	}
	at = c6
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(c9)
	goto aH
aJ:
	m.G0 = H + 16
	bc = bb
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ay
	goto al
D:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(bd) < uint32(D) {
		goto aM
	}
	az = D
aN:
	do = *(*int32)(unsafe.Add(a, uint32(c)+64))
	K = az
	L = do
	N = base.B2i32(1073741823 < uint32(az))
	O = dn
	goto E
aM:
	az = bd
	goto aN
F:
	be = 1
	aB = K<<(uint(be)%32) | be
	af = ac
	goto K
G:
	bf = 0
	dr = m.G1
	if dr == 2 {
		goto aO
	}
	ad = K
	bh = bf
aP:
	dy = m.G1
	if dy == 2 {
		goto aQ
	}
	bi = bf
aR:
	dF = m.G1
	if dF == 0 {
		goto aS
	}
	ae = bh
aT:
	dH = m.G1
	bj = 0
	if base.B2i32(dH == bj)|base.B2i32(bi == bj) != 0 {
		goto aU
	}
	q = ae
aV:
	dK = m.G1
	if dK == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		r = c
		s = K
		t = ac
		u = L
		v = N
		w = O
		x = 3
		goto a
	}
	bo = bn
	goto H
aO:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 8
	dv = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(bg)))
	dx = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ad = dw
	bh = dx
	goto aP
aX:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ae
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	bn = 0
	goto f
aQ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bi = dE
	goto aR
aS:
	dG = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = dG
	goto aT
aU:
	aA = 1
	m.StepsLeft = b - 1
	dI = Fn4188(m, ae, aA, aA)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == aA {
		goto aX
	}
	q = dI
	goto aV
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if bk&16384 != 0 {
		goto aY
	}
	dL = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = ad
	bl = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bl
	bn = q
	goto f
aY:
	*(*int32)(unsafe.Add(a, uint32(q))) = bk&-16744449 | 32768
	bl = ad
	goto aZ
I:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = dX
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
	ag = d + 16
	goto M
N:
	m.StepsLeft = b - 1
	d0 = Fn10848(m, O, L, 2, ag)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		r = c
		s = ag
		t = af
		u = L
		v = N
		w = O
		x = 4
		goto a
	}
	aC = d0
	goto O
P:
	if aC == 2 {
		goto a0
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bq = ah + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if d4&32 != 0 {
		goto a1
	}
	br = bq
a2:
	ai = d3
	bs = ah
	aD = br
	goto Q
a0:
	aj = 0
	goto b
a1:
	d5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = d5
	goto a2
R:
	m.StepsLeft = b - 1
	d7 = Fn9532(m, j, aD, ai)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		r = ai
		s = bs
		t = aD
		u = L
		v = N
		w = O
		x = 5
		goto a
	}
	goto S
T:
	m.G0 = d + 32
	m.StepsLeft = b
	return aj
}
func Fn2097(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bo, bp, bq, br, bs, t, bt, bu, bv, bw, bx, c, ay, az, ae int32
	var af, by, bz, bA, bB, bC, bD, bE, d, bF, bG, bH, N, n, bI, ag int32
	var bJ, bK, aA, aB, aC, aD, O, bL, bM, aE, P, bN, aF, Q, ah, bO int32
	var aG, u, bP, bQ, bR, bS, bT, v, bU, bV, bW, bX, bY, R, aH, aI int32
	var aJ, aK, bZ, b0, b1, b2, b3, b4, b5, S, b6, b7, aL, aM, aN, ai int32
	var b8, b9, w, x, y, T, ca, aO, U, cb, aP, cc, cd, z, ce, aQ int32
	var o, aR, cf, aS, V, cg, ch, aT, ci, p, cj, aj, ck, W, cl, cm int32
	var ak, cn, co, aU, cp, al, am, an, ao, cq, cr, cs, ct, cu, cv, A int32
	var cw, cx, cy, aV, cz, ap, cA, aW, aX, aY, e, aZ, a0, cB, a1, cC int32
	var cD, cE, cF, B, g, C, cG, a2, cH, cI, a3, cJ, aq, cK, X, cL int32
	var cM, cN, cO, cP, a4, q, cQ, a5, Y, a6, D, cR, a7, cS, Z, r int32
	var E, cT, cU, aa, F, cV, a8, cW, cX, cY, cZ, c0, a9, c1, c2, f int32
	var ab, c3, c4, c5, c6, c7, c8, c9, G, da, ar, db, dc, ba, bb, bc int32
	var as, dd, bd, de, df, dg, be, dh, di, dj, dk, dl, dm, dn, ac, do int32
	var dp, dq, dr, ds, dt, bf, du, dv, dw, dx, dy, dz, dA, H, I, dB int32
	var bg, dC, dD, dE, bh, bi, dF, bj, J, at, dG, dH, K, dI, bk, dJ int32
	var dK, dL, bl, bm, dM, au, av, aw, dN, dO, dP, bn, ax, dQ, ad, dR int32
	var h, i, j, k, l, dS, dT, dU, dV, dW, dX, L, dY, dZ, d0 int32
	_ = dg
	s = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	c = l0
	ay = s
	az = s
	ae = s
	af = s
j:
	by = m.G1
	if by == 2 {
		goto k
	}
	d = s
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	N = ay
	n = az
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	Q = N
	ah = ae
p:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(d == aG) != 0 {
		goto q
	}
	ap = Q
r:
	cA = m.G1
	if cA == 0 {
		goto s
	}
t:
	aW = ap
	aX = ah
u:
	aY = aW
	e = n
	aZ = aX
	a0 = af
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto w
	}
	B = aY
	g = aZ
	C = a0
x:
	cG = m.G1
	a2 = 0
	if C&base.B2i32(cG == a2) == a2 {
		goto y
	}
	X = B
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
B:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	a4 = X
D:
	q = a4
E:
	cQ = m.G1
	if cQ == 0 {
		goto F
	}
	a6 = e
	D = C
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	Z = q
	r = a6
	E = g
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	aa = Z
	F = E
K:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	H = aa
	I = r
O:
	dB = m.G1
	if H != 0 {
		goto P
	}
	bg = 1
Q:
	if bg != 0 {
		goto R
	}
	bi = H
S:
	dF = m.G1
	if dF == 0 {
		goto T
	}
	bj = bi
	J = I
	at = F
U:
	dG = m.G1
	if dG == 0 {
		goto V
	}
	K = bj
W:
	dI = m.G1
	if K != 0 {
		goto X
	}
	bk = 1
Y:
	if bk != 0 {
		goto Z
	}
	bm = K
aa:
	dM = m.G1
	if dM == 0 {
		goto ab
	}
	au = bm
	av = J
	aw = at
ac:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	bn = aw
ae:
	ax = bn
f:
	dQ = m.G1
	if dQ == 0 {
		goto af
	}
ag:
	ad = ax
c:
	dR = m.G1
	if dR == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bt
	ay = bx
	az = bu
	ae = bv
	af = bw
	goto j
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = l
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = k
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	m.StepsLeft = b
	return 0
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	d = bE
	goto l
m:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+360))
	N = base.B2i32(bH != 2)
	n = bG
	goto n
o:
	if N != 0 {
		aW = N
		aX = ae
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bJ - bK
	aB = c + 8
	if aB != ag {
		goto ai
	}
	P = aA
aj:
	bN = base.B2i32(uint32(n) < uint32(P))
	if uint32(n) < uint32(P) {
		goto ak
	}
	aF = P
al:
	Q = aF
	ah = bN
	goto p
ai:
	aC = ag
	aD = aA
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	aE = bL - bM + aD
	if aB != O {
		aC = O
		aD = aE
		goto am
	}
	P = aE
	goto aj
ak:
	aF = n
	goto al
q:
	u = 0
	bP = m.G1
	if bP == 2 {
		goto an
	}
	R = Q
	aH = u
	aI = u
	aJ = u
	aK = u
ao:
	bZ = m.G1
	if bZ == 2 {
		goto ap
	}
	S = u
aq:
	b6 = m.G1
	if b6 == 0 {
		goto ar
	}
	w = aH
	x = aI
	y = aJ
	T = aK
as:
	ca = m.G1
	if ca == 0 {
		goto at
	}
	U = R
au:
	cb = m.G1
	aP = 0
	if base.B2i32(cb == aP)|base.B2i32(S == aP) != 0 {
		goto av
	}
	z = w
aw:
	ce = m.G1
	if ce == 0 {
		goto ax
	}
	o = U
	aR = z
ay:
	cf = m.G1
	if cf == 0 {
		goto az
	}
	V = aR
aA:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(S == 1) != 0 {
		goto aB
	}
	p = V
aC:
	cj = m.G1
	if cj == 0 {
		goto aD
	}
	aj = x
aE:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(S == 2) != 0 {
		goto aF
	}
	ak = o
aG:
	cn = m.G1
	if cn == 0 {
		goto aH
	}
aI:
	aU = p
aJ:
	cp = m.G1
	if cp == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cz = m.G1
	if cz == 1 {
		h = Q
		i = n
		j = ah
		k = af
		l = 0
		goto a
	}
	ap = aV
	goto r
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	R = bU
	aH = bY
	aI = bV
	aJ = bW
	aK = bX
	goto ao
d:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ao
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = T
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aV = 0
	goto g
ap:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	S = b5
	goto aq
ar:
	b7 = m.G0
	aL = b7 - 16
	m.G0 = aL
	aM = R + 17
	aN = 24
	if uint32(aN) < uint32(aM) {
		goto aL
	}
	ai = aN
aM:
	m.StepsLeft = b - 1
	b8 = Fn5769(m, ai)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.B2i32(b8 == 0)
	x = ai
	y = aL
	T = b9
	goto as
aL:
	ai = aM
	goto aM
at:
	if w != 0 {
		o = R
		aR = w
		goto ay
	}
	m.StepsLeft = b - 1
	aO = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aO
	U = aO
	goto au
av:
	m.StepsLeft = b - 1
	cc = Fn5615(m, U, T, 5, x)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		al = U
		am = w
		an = x
		ao = 0
		goto d
	}
	z = cc
	goto aw
ax:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(z+16))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(z+12))) = aQ
	aU = z
	goto aJ
az:
	m.StepsLeft = b - 1
	aS = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aS
	V = aS
	goto aA
aB:
	m.StepsLeft = b - 1
	ch = Fn5615(m, V, T, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ci = m.G1
	if ci == aT {
		al = o
		am = V
		an = x
		ao = aT
		goto d
	}
	p = ch
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = o
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	aj = p + 16
	goto aE
aF:
	W = 1
	m.StepsLeft = b - 1
	cl = Fn5817(m, W, o, W, W)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == W {
		al = o
		am = p
		an = aj
		ao = 2
		goto d
	}
	ak = cl
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(co)
	goto aI
aK:
	m.G0 = y + 16
	aV = aU
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = ap
	goto t
w:
	a1 = -1
	if e == 0 {
		ad = a1
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+360))
	B = cF
	g = a1
	C = base.B2i32(cD == cE)
	goto x
y:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 1) != 0 {
		goto aN
	}
	aq = B
aO:
	cK = m.G1
	if cK == 0 {
		q = aq
		goto E
	}
	X = aq
	goto z
aN:
	m.StepsLeft = b - 1
	cI = Fn1969(m, c, B, e)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cJ = m.G1
	if cJ == a3 {
		h = B
		i = e
		j = g
		k = C
		l = a3
		goto a
	}
	aq = cI
	goto aO
A:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cM == 2 {
		ad = g
		goto c
	}
	goto B
C:
	m.StepsLeft = b - 1
	cO = Fn1979(m, c, X, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		h = X
		i = e
		j = g
		k = C
		l = 2
		goto a
	}
	a4 = cO
	goto D
F:
	a5 = base.B2i32(q == 0)
	if q == 0 {
		ad = g
		goto c
	}
	Y = e - q
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = Y
	if Y != 0 {
		aY = q
		e = Y
		aZ = g
		a0 = a5
		goto v
	}
	a6 = Y
	D = a5
	goto G
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+360))
	Z = a7
	r = cS
	E = a7 - 256
	goto I
J:
	switch E {
	case 0:
	case 1:
		bj = Z
		J = r
		at = E
		goto U
	default:
		au = Z
		av = r
		aw = E
		goto ac
	}
	cU = *(*int32)(unsafe.Add(a, _consts[29]))
	aa = cU
	F = 0
	goto K
L:
	a8 = 0
	cW = m.G1
	if cW == 2 {
		goto aP
	}
	f = r
	ab = aa
aQ:
	c3 = m.G1
	if c3 == 2 {
		goto aR
	}
	G = a8
aS:
	da = m.G1
	if da != 0 {
		goto aT
	}
	ar = base.B2i32(f == 0)
aU:
	db = m.G1
	dc = m.G1
	if dc != 0 {
		goto aV
	}
	if ar != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba&2048 != 0 {
		goto e
	}
	bb = base.B2i32(ba&16415 != 16389)
aW:
	if bb != 0 {
		goto aX
	}
	bc = 1
aY:
	as = 0
	dd = m.G1
	if base.B2i32(dd == as)|base.B2i32(G == as) != 0 {
		goto aZ
	}
	bd = as
a0:
	if bd != 0 {
		goto a1
	}
a2:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(G == 1) != 0 {
		goto a3
	}
a4:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(G == 2) != 0 {
		goto a5
	}
a6:
	dk = m.G1
	if dk == 0 {
		goto h
	}
e:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(G == 3) != 0 {
		goto a7
	}
a8:
	dn = m.G1
	if dn == 0 {
		goto a9
	}
h:
	dx = m.G1
	if dx == 1 {
		h = aa
		i = r
		j = F
		k = D
		l = 3
		goto a
	}
	goto M
aP:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	f = c1
	ab = c2
	goto aQ
b:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = ac
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = f
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ab
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 8
	goto h
aR:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	G = c9
	goto aS
aT:
	ar = a8
	goto aU
aV:
	bb = ar
	goto aW
aX:
	bc = db
	goto aY
aZ:
	bd = bc
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn9531(m, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ac = 0
		goto b
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	dg = Fn4599(m, ab)
	a = m.M
	b = m.StepsLeft
	be = 1
	dh = m.G1
	if dh == be {
		ac = be
		goto b
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4606(m, f, ab)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ac = 2
		goto b
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5194(m, f)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ac = 3
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	H = base.B2i32(dA&4 == 0)
	I = dz
	goto O
P:
	bg = dB
	goto Q
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 4) != 0 {
		goto ba
	}
	bh = H
bb:
	bi = bh
	goto S
ba:
	m.StepsLeft = b - 1
	dD = Fn7616(m, I)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		h = H
		i = I
		j = F
		k = D
		l = 4
		goto a
	}
	bh = dD
	goto bb
T:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = I
	ax = F
	goto f
V:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	K = base.B2i32(dH&4 == 0)
	goto W
X:
	bk = dI
	goto Y
Z:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 5) != 0 {
		goto bc
	}
	bl = K
bd:
	bm = bl
	goto aa
bc:
	m.StepsLeft = b - 1
	dK = Fn7616(m, J)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		h = K
		i = J
		j = at
		k = D
		l = 5
		goto a
	}
	bl = dK
	goto bd
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = J
	ax = 0
	goto f
ad:
	m.StepsLeft = b - 1
	dO = Fn2099(m, c, au, av)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = au
		i = av
		j = aw
		k = D
		l = 6
		goto a
	}
	bn = dO
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 2
	goto ag
ah:
	m.StepsLeft = b
	return ad
}
func Fn2355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aB, aC, aD, aE, aF, i, aG, aH, aI, aJ, aK, aL, c, g, ac int32
	var ad, ae, F, aM, aN, aO, aP, aQ, aR, aS, h, aT, G, H, aU, aV int32
	var aW, I, J, j, aX, K, L, aY, af, N, aZ, a0, x, a1, ag, ah int32
	var a2, ai, O, a3, a4, a5, P, k, d, a6, aj, ak, Q, a7, a8, al int32
	var a9, R, ba, am, bb, bc, y, bd, v, be, bf, z, A, bg, bh, bi int32
	var an, ao, B, bj, bk, ap, S, T, C, bl, U, bm, bn, l, D, e int32
	var bo, aq, ar, V, as, bp, W, X, bq, br, bs, Y, bt, f, Z, bu int32
	var bv, at, au, bw, E, av, aw, bx, by, bz, aa, bA, ab, bB, bC, bD int32
	var ax, w, bE, ay, az, bF, aA, n, bG, bH, bI, o, p, q, r, s int32
	var bJ, bK, bL, bM, bN, bO, t, bP, bQ, bR int32
	u = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	g = l1
	ac = u
	ad = u
	ae = u
	F = u
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	h = u
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	I = ac
	J = ad
	j = ae
k:
	aX = m.G1
	if aX|I == 0 {
		goto l
	}
	L = I
m:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(h == af) != 0 {
		goto n
	}
	x = L
o:
	a1 = m.G1
	if x != 0 {
		goto p
	}
	ag = 1
q:
	if ag == 0 {
		n = x
		goto b
	}
	ah = x
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	P = ah
	k = J
	d = F
t:
	a6 = m.G1
	if a6|P == 0 {
		goto u
	}
	Q = P
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	R = Q
x:
	ba = m.G1
	if ba == 0 {
		ao = c
		B = R
		goto y
	}
	am = R
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	z = c
	A = am
B:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	an = A
D:
	ao = z
	B = an
y:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	ap = k
F:
	S = ao
	T = B
	C = ap
c:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	l = S
	D = T
	e = C
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	W = l
	X = D
J:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	Y = X
L:
	bt = m.G1
	if bt == 0 {
		w = Y
		goto d
	}
	f = W
	Z = Y
e:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if at != 0 {
		n = at
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+156))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+168))
	E = au
	av = base.B2i32(uint32(au) <= uint32(bw))
N:
	if av != 0 {
		goto O
	}
	aw = 1
P:
	if aw != 0 {
		goto Q
	}
	ab = E
R:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	ax = ab
T:
	w = ax
d:
	bE = m.G1
	if w != 0 {
		goto U
	}
	ay = 1
V:
	if ay == 0 {
		n = w
		goto b
	}
	az = w
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	aA = az
Y:
	n = aA
b:
	bG = m.G1
	if bG == 0 {
		goto Z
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
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aG
	g = aL
	ac = aH
	ad = aI
	ae = aJ
	F = aK
	goto g
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = s
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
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
	h = aS
	goto i
j:
	if g == 1 {
		goto aa
	}
	G = 0
ab:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(H)+24)))
	aV = G | aU&65503
	*(*uint16)(unsafe.Add(a, uint32(H)+24)) = uint16(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	I = aW
	J = G
	j = H
	goto k
aa:
	G = 32
	goto ab
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K != 0 {
		ah = K
		goto r
	}
	L = K
	goto m
n:
	N = 0
	m.StepsLeft = b - 1
	aZ = Fn2348(m, c, N, N)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		o = c
		p = L
		q = J
		r = F
		s = N
		goto a
	}
	x = aZ
	goto o
p:
	ag = a1
	goto q
s:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+18)))
	if g == a3 {
		goto ac
	}
ad:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	P = a5
	k = ai
	d = O
	goto t
ac:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+19)))
	if a4 == g {
		n = 0
		goto b
	}
	goto ad
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ak = base.B2i32(1 < uint32(aj))
	if 1 < uint32(aj) {
		am = ak
		goto z
	}
	Q = ak
	goto v
w:
	m.StepsLeft = b - 1
	a8 = Fn2348(m, c, 2, 0)
	a = m.M
	b = m.StepsLeft
	al = 1
	a9 = m.G1
	if a9 == al {
		o = c
		p = Q
		q = k
		r = d
		s = al
		goto a
	}
	R = a8
	goto x
A:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(bc)+528))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if y <= be {
		S = v
		T = y
		C = k
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if bf == 0 {
		S = v
		T = y
		C = k
		goto c
	}
	z = v
	A = y
	goto B
C:
	m.StepsLeft = b - 1
	bh = Fn2350(m, z, A)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		o = z
		p = A
		q = k
		r = d
		s = 2
		goto a
	}
	an = bh
	goto D
E:
	if B != 0 {
		n = B
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = bk
	goto F
G:
	U = *(*int32)(unsafe.Add(a, uint32(C)+72))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+20))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+28)))
	l = bm
	D = base.B2i32(bn&4 == 0)
	e = U
	goto H
I:
	if D != 0 {
		f = l
		Z = D
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+24))
	V = base.B2i32(uint32(aq) < uint32(ar))
	if uint32(aq) < uint32(ar) {
		f = l
		Z = V
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+104))
	bp = base.B2i32(as == 0)
	if as == 0 {
		az = V
		goto W
	}
	W = bp
	X = V
	goto J
K:
	m.StepsLeft = b - 1
	br = Fn2356(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		o = W
		p = X
		q = e
		r = d
		s = 3
		goto a
	}
	Y = br
	goto L
M:
	E = Z
	av = f
	goto N
O:
	aw = bu
	goto P
Q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
	aa = E
af:
	bA = m.G1
	if bA == 0 {
		w = aa
		goto d
	}
	ab = aa
	goto R
ae:
	m.StepsLeft = b - 1
	by = Fn2357(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = f
		p = E
		q = e
		r = d
		s = 4
		goto a
	}
	aa = by
	goto af
S:
	m.StepsLeft = b - 1
	bC = Fn2358(m, e)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		o = f
		p = ab
		q = e
		r = d
		s = 5
		goto a
	}
	ax = bC
	goto T
U:
	ay = bE
	goto V
X:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(g)
	aA = 0
	goto Y
Z:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+24)))
	bI = bH & 65503
	*(*uint16)(unsafe.Add(a, uint32(j)+24)) = uint16(bI)
	m.StepsLeft = b
	return n
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bB = Fn2702(m, c)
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
	Fn2703(m, c)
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
	Fn2703(m, c)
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
	b2 = Fn2386(m, k, O, P)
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
	b9 = Fn2383(m, R)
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
	Fn2318(m, o)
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
	Fn2387(m, l)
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
	Fn2379(m, W)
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
	Fn2380(m, k)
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
func Fn2483(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aA, aB, aC, aD, aE, i, aF, aG, aH, aI, aJ, o, X, Y, L int32
	var Z, aK, aL, aM, aN, aO, aP, aQ, p, aR, aa, ab, b, t, u, aS int32
	var v, aT, aU, aV, aW, N, aX, O, aY, w, P, Q, aZ, ac, ad, a0 int32
	var a1, R, ae, af, q, a2, ag, h, ah, x, a3, a4, r, a5, ai, a6 int32
	var a7, aj, a8, S, a9, e, ba, ak, bb, bc, al, am, bd, an, y, T int32
	var be, bf, bg, ao, z, ap, bh, A, aq, ar, as, g, d, U, bi, at int32
	var bj, bk, au, bl, bm, B, j, s, bn, bo, V, bp, bq, br, av, C int32
	var D, bs, bt, aw, k, bu, E, F, G, H, I, bv, bw, bx, by, bz int32
	var bA, l, bB, bC, bD int32
	var bE, ax, ay, W, bF, J, f, az, K int64
	n = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	o = l0
	X = n
	Y = n
	L = n
	ax = 0
	Z = n
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	p = n
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	b = X
	t = Y
	J = ax
	u = Z
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	w = o
	P = t
	Q = L
n:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(p == ac) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	h = w
	ah = P
	x = Q
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	r = ah
	f = J
t:
	a5 = m.G1
	if r != 0 {
		goto u
	}
	ai = 1
v:
	if ai != 0 {
		goto w
	}
	e = r
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	T = x
z:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	ao = e
B:
	z = ao
	ap = T
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	ar = b
	as = ap
E:
	g = ar
	d = z
	U = as
e:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	B = g
	j = d
	s = U
c:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	V = B
H:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
	av = s
J:
	C = j
	D = av
f:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	aw = C
L:
	k = aw
a:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int64)(unsafe.Add(a, uint32(i)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = aF
	X = aJ
	Y = aI
	L = aG
	ax = bE
	Z = aH
	goto h
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = u
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = c
	return 0
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	p = aQ
	goto j
k:
	ay = int64(*(*int32)(unsafe.Add(a, uint32(o)+112)))
	if ay == 0 {
		goto N
	}
	W = ay << 1
O:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	bF = int64(*(*int32)(unsafe.Add(a, uint32(ab)+148)))
	b = ab
	t = base.B2i32(W <= bF)
	J = W
	u = aa
	goto l
N:
	W = 51
	goto O
m:
	if t != 0 {
		h = o
		ah = t
		x = L
		goto r
	}
	v = 7
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if aT != 0 {
		k = v
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aU != 0 {
		k = v
		goto a
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aW {
		goto P
	}
Q:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(N)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aX + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aY = base.B2i32(O == N)
	if O == N {
		k = v
		goto a
	}
	w = O
	P = v
	Q = aY
	goto n
P:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto Q
o:
	ad = 0
	m.StepsLeft = c - 1
	Fn2325(m, w, 25167726, ad)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		E = w
		F = b
		G = P
		H = Q
		K = J
		I = ad
		goto b
	}
	goto p
q:
	R = 7
	ae = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = R
	af = *(*int32)(unsafe.Add(a, uint32(ae)+164))
	if af == 0 {
		k = R
		goto a
	}
	q = af
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 7
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = a2 + 1
	ag = *(*int32)(unsafe.Add(a, uint32(q)+164))
	if ag != 0 {
		q = ag
		goto R
	}
	k = R
	goto a
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	r = a4
	f = J * 20
	goto t
u:
	ai = a5
	goto v
w:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(p == 1) != 0 {
		goto S
	}
	S = r
T:
	a9 = m.G1
	if a9 == 0 {
		z = S
		ap = x
		goto C
	}
	e = S
	goto x
S:
	m.StepsLeft = c - 1
	a7 = Fn2281(m, b, f)
	a = m.M
	c = m.StepsLeft
	aj = 1
	a8 = m.G1
	if a8 == aj {
		E = h
		F = b
		G = r
		H = x
		K = f
		I = aj
		goto b
	}
	S = a7
	goto T
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bb = base.B2i32(uint32(ak) <= uint32(e))
	if uint32(ak) <= uint32(e) {
		y = bb
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bc) <= uint32(e) {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bd = base.B2i32(uint32(e) < uint32(am))
	if uint32(e) < uint32(am) {
		y = bd
		goto d
	}
	az = int64(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	an = base.B2i32(uint64(f) <= uint64(az))
	if uint64(f) <= uint64(az) {
		g = b
		d = e
		U = an
		goto e
	}
	y = an
d:
	T = y
	goto z
U:
	al = base.B2i32(129 <= uint64(f))
	if 129 <= uint64(f) {
		y = al
		goto d
	}
	g = b
	d = e
	U = al
	goto e
A:
	m.StepsLeft = c - 1
	bf = Fn2282(m, b, e, f)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		E = h
		F = b
		G = e
		H = T
		K = f
		I = 2
		goto b
	}
	ao = bf
	goto B
D:
	if z == 0 {
		goto V
	}
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = base.B2i32(A == 0)
	if A == 0 {
		B = A
		j = z
		s = aq
		goto c
	}
	ar = A
	as = aq
	goto E
V:
	m.StepsLeft = c
	return 7
F:
	at = *(*int32)(unsafe.Add(a, uint32(g)+384))
	bj = base.B2i32(uint32(at) <= uint32(d))
	if uint32(at) <= uint32(d) {
		B = g
		j = d
		s = bj
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(bk) <= uint32(d) {
		C = d
		D = 128
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+376))
	bl = base.B2i32(uint32(d) < uint32(au))
	if uint32(d) < uint32(au) {
		B = g
		j = d
		s = bl
		goto c
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	C = d
	D = bm
	goto f
G:
	bo = *(*int32)(unsafe.Add(a, _consts[30]))
	V = bo
	goto H
I:
	m.StepsLeft = c - 1
	bq = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		E = h
		F = V
		G = j
		H = s
		K = f
		I = 3
		goto b
	}
	av = bq
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = C
	bt = base.I32_div_u_s(D, int32(20))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = bt
	aw = 0
	goto L
M:
	m.StepsLeft = c
	return k
}
func Fn2669(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, c, P, q, G int32
	var r, aF, aG, aH, aI, aJ, aK, aL, l, aM, H, aN, s, aO, Q, t int32
	var I, aP, R, S, T, e, u, aQ, aR, aS, d, v, aT, aU, w, aV int32
	var U, aW, aX, J, aY, aZ, V, a0, a1, W, X, Y, Z, x, a2, a3 int32
	var n, a4, aa, a5, a6, ab, ac, ad, ae, af, a7, ag, ah, ai, aj, ak int32
	var a8, al, o, am, an, K, p, a9, ao, g, ap, aq, ba, bb, bc, h int32
	var y, bd, be, z, bf, bg, bh, L, bi, bj, bk, bl, bm, ar, as, at int32
	var bn, bo, A, bp, bq, br, bs, N, bt, bu, B, C, D, E, F, bv int32
	var bw, bx, by, bz, bA, i, bB, bC, bD int32
	var bE, j, bF, au, O int64
	_, _, _, _ = aZ, a0, bj, bl
	k = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	c = l0
	j = l1
	P = k
	q = k
	G = k
	r = k
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	l = k
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	H = P
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	s = H
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	t = s
	I = G
m:
	aP = m.G1
	if t != 0 {
		goto n
	}
	R = 1
o:
	if R != 0 {
		goto p
	}
	ac = t
	ad = q
	ae = I
	af = r
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	ah = ac
	ai = ad
	aj = ae
	ak = af
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	an = ah
	K = ai
	p = aj
u:
	a9 = m.G1
	if K != 0 {
		goto v
	}
	ao = 1
w:
	if ao != 0 {
		goto x
	}
y:
	bs = m.G1
	if bs == 0 {
		goto z
	}
A:
	N = p
b:
	bt = m.G1
	if bt == 0 {
		goto B
	}
c:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bE = *(*int64)(unsafe.Add(a, uint32(f)+4))
	c = aA
	j = bE
	P = aB
	q = aC
	G = aD
	r = aE
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = F
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = b
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	l = aL
	goto g
h:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	H = base.B2i32(bF <= j)
	goto i
j:
	if H != 0 {
		goto c
	}
	s = base.B2i32(j != 0)
	goto k
l:
	if s != 0 {
		ah = s
		ai = q
		aj = G
		ak = r
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = base.B2i32(Q == 0)
	I = Q
	goto m
n:
	R = aP
	goto o
p:
	S = t
	T = q
	e = I
	u = r
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	d = S
	v = T
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	w = v
H:
	aV = m.G1
	U = 0
	if base.B2i32(aV == U)|base.B2i32(l == U) != 0 {
		goto I
	}
	J = w
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	X = J
	Y = u
L:
	Z = X
	x = Y
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	n = Z
O:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(l == 1) != 0 {
		goto P
	}
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	ab = e
S:
	ac = d
	ad = n
	ae = ab
	af = x
	goto q
E:
	aR = *(*int32)(unsafe.Add(a, _consts[31]))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	d = aS
	v = base.B2i32(aR == 0)
	goto F
G:
	if v != 0 {
		Z = v
		x = u
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, _consts[30]))
	w = aU
	goto H
I:
	m.StepsLeft = b - 1
	aW = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		B = d
		C = w
		D = e
		E = u
		F = 0
		goto a
	}
	J = aW
	goto J
K:
	aZ = 28480744
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = V - J
	a0 = 28480780
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	W = a1 - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = W
	X = W
	Y = V
	goto L
N:
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	n = a3
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a5 = m.G1
	if a5 == aa {
		B = d
		C = n
		D = e
		E = x
		F = aa
		goto a
	}
	goto Q
R:
	if d != 0 {
		S = d
		T = n
		e = d
		u = x
		goto D
	}
	ab = d
	goto S
r:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	N = ag
	goto b
t:
	au = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	al = c + 12
	O = au
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	if o != 0 {
		goto U
	}
V:
	if o == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	an = am
	K = base.B2i32(am == 0)
	p = o
	goto u
U:
	if O < j {
		al = o
		O = O + au
		goto T
	}
	goto V
W:
	N = 0
	goto b
v:
	ao = a9
	goto w
x:
	g = an
	ap = K
	aq = ak
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = m.G1
	if ba == 0 {
		goto Y
	}
	h = ap
	y = aq
Z:
	bd = m.G1
	if bd == 0 {
		goto aa
	}
	z = y
ab:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 2) != 0 {
		goto ac
	}
	L = z
ad:
	bi = m.G1
	if bi == 0 {
		goto ae
	}
	as = L
af:
	at = as
ag:
	bn = m.G1
	if bn == 0 {
		goto ah
	}
	A = at
ai:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 3) != 0 {
		goto aj
	}
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
am:
	goto y
Y:
	bb = *(*int32)(unsafe.Add(a, _consts[31]))
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	h = bc
	y = base.B2i32(bb == 0)
	goto Z
aa:
	if y != 0 {
		at = y
		goto ag
	}
	be = *(*int32)(unsafe.Add(a, _consts[30]))
	z = be
	goto ab
ac:
	m.StepsLeft = b - 1
	bg = m.T0[z].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		B = g
		C = h
		D = p
		E = z
		F = 2
		goto a
	}
	L = bg
	goto ad
ae:
	bj = 28480744
	bk = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bk - L
	bl = 28480780
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	ar = bm - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = ar
	as = ar
	goto af
ah:
	bo = *(*int32)(unsafe.Add(a, _consts[34]))
	A = bo
	goto ai
aj:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		B = g
		C = h
		D = p
		E = A
		F = 3
		goto a
	}
	goto ak
al:
	if h != 0 {
		g = h
		ap = h
		aq = A
		goto X
	}
	goto am
z:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	goto c
C:
	m.StepsLeft = b
	return 0
}
func Fn2698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ar, as, at, au, av, d, aw, ax, ay, az, aA, aB, aC, aD, j int32
	var g, o, p, K, L, N, O, aE, aF, aG, aH, aI, aJ, aK, k, aL int32
	var aM, z, P, Q, aN, aO, R, aP, S, aQ, aR, aS, T, U, V, aT int32
	var q, l, e, A, B, aU, W, X, aV, aW, r, aX, Y, aY, b, C int32
	var h, aZ, a0, Z, aa, s, ab, a1, ac, D, a2, ad, a3, a4, E, a5 int32
	var a6, ae, a7, af, ag, ah, ai, a8, t, F, a9, n, aj, ba, ak, bb int32
	var bc, al, am, an, bd, ao, be, ap, aq, G, u, H, bf, I, bg, bh int32
	var J, bi, v, w, x, y, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	i = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	j = l0
	g = l1
	o = l2
	p = l3
	K = i
	L = i
	N = i
	O = i
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	k = i
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	q = j
	l = K
	e = L
	A = N
	B = O
i:
	aU = m.G1
	W = 0
	if base.B2i32(aU == W)|base.B2i32(k == W) != 0 {
		goto j
	}
	r = q
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	b = r
	C = g
	h = l
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	D = C
o:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	E = D
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	t = E
	F = h
u:
	a9 = m.G1
	if a9|t == 0 {
		goto v
	}
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	al = b
	am = t
	an = F
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	ap = al
	aq = am
A:
	G = ap
	u = aq
	H = an
b:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	I = G
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	J = I
c:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 32
	av = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = aw
	g = aD
	o = ax
	p = ay
	K = az
	L = aA
	N = aB
	O = aC
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 32
	m.StepsLeft = c
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	k = aK
	goto g
h:
	aM = m.G0
	z = aM - 16
	m.G0 = z
	if 2 <= uint32(g) {
		goto G
	}
	U = 0
H:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+220))
	q = V
	l = U
	e = z
	A = z + 12
	B = aT
	goto i
G:
	P = 2
	Q = g - P
	aN = *(*int32)(unsafe.Add(a, uint32(j)+40))
	aO = base.I32_div_u_s(aN, int32(5))
	R = 1
	aP = base.I32_rem_u_s(Q, aO+R)
	S = Q - aP
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+36))
	aS = base.I32_div_u_s(aQ, aR)
	if S+R == aS {
		goto I
	}
	T = P
J:
	U = S + T
	goto H
I:
	T = 3
	goto J
j:
	X = 0
	m.StepsLeft = c - 1
	aV = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l, A, X)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = q
		w = g
		x = l
		y = X
		goto a
	}
	r = aV
	goto k
l:
	if r != 0 {
		J = r
		goto c
	}
	Y = (l ^ -1 + g) * 5
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = aY
	C = Y
	h = base.B2i32(0 <= Y)
	goto m
n:
	if h != 0 {
		E = C
		goto s
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	Z = 0
	aa = base.B2i32(a0&32 == Z)
	if aa != Z {
		D = aa
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(s)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+128))
	ac = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(s)+128)) = ac
	G = ac
	u = 75295
	H = ab
	goto b
p:
	m.StepsLeft = c - 1
	Fn2318(m, b)
	a = m.M
	c = m.StepsLeft
	ad = 1
	a3 = m.G1
	if a3 == ad {
		v = b
		w = D
		x = h
		y = ad
		goto a
	}
	goto q
r:
	G = b
	u = 75295
	H = h
	goto b
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = a6 + E
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(a7)
	if p != 0 {
		goto K
	}
	ai = h
L:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	t = base.B2i32(a8&32 == 0)
	F = ai
	goto u
K:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+1))
	ag = 16711935
	ah = base.I32_rotr(af&ag, int32(8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ah | base.I32_rotr(af, int32(24))&ag
	ai = ah
	goto L
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ba = *(*int32)(unsafe.Add(a, uint32(n)+128))
	ak = ba - 1
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = ak
	al = ak
	am = n
	an = aj
	goto y
w:
	m.StepsLeft = c - 1
	Fn2318(m, b)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		v = b
		w = t
		x = F
		y = 2
		goto a
	}
	goto x
z:
	ao = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 250 < uint32((be-6)&255) {
		J = ao
		goto c
	}
	ap = ao
	aq = 75303
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25337541
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 25227875
	I = 11
	goto C
D:
	m.StepsLeft = c - 1
	Fn2250(m, 11, 25303120, e)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = I
		w = u
		x = H
		y = 3
		goto a
	}
	goto E
F:
	m.G0 = e + 16
	m.StepsLeft = c
	return J
}
func Fn2717(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, S, T, U, V, W, o, X, Y, Z, aa, b, e, p, E, ab int32
	var ac, ad, ae, af, ag, ah, h, ai, aj, q, ak, z, i, d, al, am int32
	var an, ao, ap, aq, F, G, r, ar, H, as, at, A, au, av, s, aw int32
	var ax, t, ay, az, I, aA, B, aB, aC, aD, aE, aF, J, K, L, aG int32
	var aH, u, aI, aJ, g, f, aK, aL, aM, aN, aO, aP, aQ, aR, N, O int32
	var aS, aT, aU, aV, aW, v, aX, aY, w, aZ, a0, a1, C, a2, a3, a4 int32
	var a5, a6, P, Q, R, a7, a8, D, a9, ba, j, k, l, n, bb, bc int32
	var bd, be, bf, bg, x, bh, bi, bj int32
	_, _, _, _ = aC, aE, a3, a5
	y = 0
	S = m.G1
	if S == 2 {
		goto f
	}
	b = l0
	e = l1
	p = y
	E = y
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	h = y
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	q = E
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	i = p
	d = q
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	r = i
o:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(h == H) != 0 {
		goto p
	}
q:
	at = m.G1
	if at == 0 {
		g = r
		f = d
		goto b
	}
	A = r
c:
	au = m.G1
	if au == 0 {
		goto r
	}
	s = A
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	t = s
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	B = t
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	K = B
y:
	L = K
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	u = L
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	g = u
	f = d
b:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aM) <= uint32(e) {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aN) <= uint32(e) {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(e) < uint32(aP) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	m.StepsLeft = c
	return
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = X
	e = aa
	p = Y
	E = Z
	goto g
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	m.StepsLeft = c
	return
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	h = ah
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	q = base.B2i32(aj == 0)
	goto k
l:
	if q != 0 {
		g = p
		f = q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if z == 0 {
		g = p
		f = z
		goto b
	}
	i = base.B2i32(b == 0)
	d = z
	goto m
n:
	if i != 0 {
		A = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(am) <= uint32(d) {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(an) <= uint32(d) {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(ap)) {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		g = i
		f = d
		goto b
	}
G:
	F = *(*int32)(unsafe.Add(a, uint32(b)+552))
	G = base.B2i32(F == 0)
	if F == 0 {
		A = G
		goto c
	}
	r = G
	goto o
H:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	g = i
	f = d
	goto b
p:
	m.StepsLeft = c - 1
	Fn2256(m, b, d)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		j = b
		k = r
		l = d
		n = 0
		goto a
	}
	goto q
r:
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	s = base.B2i32(av == 0)
	goto s
t:
	if s != 0 {
		L = s
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	t = ax
	goto u
v:
	m.StepsLeft = c - 1
	az = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	I = 1
	aA = m.G1
	if aA == I {
		j = b
		k = t
		l = d
		n = I
		goto a
	}
	B = az
	goto w
x:
	aC = 28480744
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = aD - B
	aE = 28480780
	aF = *(*int32)(unsafe.Add(a, _consts[33]))
	J = aF - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = J
	K = J
	goto y
A:
	aH = *(*int32)(unsafe.Add(a, _consts[34]))
	u = aH
	goto B
C:
	m.StepsLeft = c - 1
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		j = b
		k = u
		l = d
		n = 2
		goto a
	}
	goto D
E:
	N = f
I:
	if N != 0 {
		goto J
	}
	O = 1
K:
	if O != 0 {
		goto L
	}
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
	v = b
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
	w = v
Q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	C = w
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
	Q = C
U:
	R = Q
V:
	a7 = m.G1
	if a7 == 0 {
		goto W
	}
	D = R
X:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
e:
	m.StepsLeft = c
	return
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+552))
	N = base.B2i32(aR == 0)
	goto I
F:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	m.StepsLeft = c
	return
J:
	O = aK
	goto K
L:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 3) != 0 {
		goto Z
	}
aa:
	aU = m.G1
	if aU == 0 {
		goto ab
	}
	goto M
Z:
	m.StepsLeft = c - 1
	Fn2256(m, b, e)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		j = b
		k = g
		l = f
		n = 3
		goto a
	}
	goto aa
ab:
	m.StepsLeft = c
	return
N:
	aW = *(*int32)(unsafe.Add(a, _consts[31]))
	v = base.B2i32(aW == 0)
	goto O
P:
	if v != 0 {
		R = v
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, _consts[30]))
	w = aY
	goto Q
R:
	m.StepsLeft = c - 1
	a0 = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		j = w
		k = g
		l = f
		n = 4
		goto a
	}
	C = a0
	goto S
T:
	a3 = 28480744
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = a4 - C
	a5 = 28480780
	a6 = *(*int32)(unsafe.Add(a, _consts[33]))
	P = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = P
	Q = P
	goto U
W:
	a8 = *(*int32)(unsafe.Add(a, _consts[34]))
	D = a8
	goto X
Y:
	m.StepsLeft = c - 1
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = D
		k = g
		l = f
		n = 5
		goto a
	}
	goto e
	goto e
}
func Fn2916(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ac, ad, ae, af, ag, p, ah, ai, aj, ak, d, y, G, g, al int32
	var am, an, ao, ap, aq, ar, h, as, at, q, au, av, H, r, f, aw int32
	var ax, s, ay, az, t, aA, I, aB, aC, z, aD, aE, J, aF, aG, K int32
	var L, N, O, A, aH, aI, u, aJ, P, aK, Q, R, aL, B, S, T int32
	var U, aM, aN, C, aO, V, D, c, aP, W, e, i, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, v, a2, a3, w, a4, a5, a6, E int32
	var a7, a8, a9, ba, bb, X, Y, Z, bc, bd, F, be, bf, bg, j, k int32
	var l, n, bh, bi, bj, bk, bl, bm, x, bn, bo, bp int32
	var aa, ab int64
	_, _, _, _ = aE, aF, a8, ba
	o = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	d = l0
	y = o
	G = o
	g = o
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	h = o
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	q = G
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	r = y
	f = q
	ab = 0
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	s = r
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	t = s
p:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(h == I) != 0 {
		goto q
	}
	z = t
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	L = z
	N = g
t:
	O = L
	A = N
u:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	u = O
w:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	Q = u
	R = A
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
B:
	S = Q
	T = f
	U = R
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	C = T
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	D = S
	c = C
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	e = D
	i = U
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto a
	}
c:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	v = e
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	w = v
Q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	E = w
S:
	a7 = m.G1
	if a7 == 0 {
		goto T
	}
	Y = E
U:
	Z = Y
V:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	F = Z
X:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
a:
	bg = m.G1
	if bg == 0 {
		goto Z
	}
d:
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = ah
	y = ak
	G = ai
	g = aj
	goto f
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	m.StepsLeft = b
	return
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	h = ar
	goto h
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	q = base.B2i32(at == 0)
	goto j
k:
	if q != 0 {
		S = y
		T = q
		U = g
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = av - 8
	aa = *(*int64)(unsafe.Add(a, uint32(H)))
	r = base.B2i32(uint64(aa) < 2)
	f = H
	ab = aa
	goto l
m:
	if r != 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[31]))
		s = base.B2i32(ax == 0)
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = ab - 1
	Q = r
	R = g
	goto z
o:
	if s != 0 {
		O = s
		A = g
		goto u
	}
	az = *(*int32)(unsafe.Add(a, _consts[30]))
	t = az
	goto p
q:
	m.StepsLeft = b - 1
	aB = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		j = t
		k = f
		l = g
		n = 0
		goto b
	}
	z = aB
	goto r
s:
	aE = 28480744
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = J - z
	aF = 28480780
	aG = *(*int32)(unsafe.Add(a, _consts[33]))
	K = aG - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = K
	L = K
	N = J
	goto t
v:
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	u = aI
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	P = 1
	aK = m.G1
	if aK == P {
		j = u
		k = f
		l = A
		n = P
		goto b
	}
	goto y
A:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	goto B
D:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = base.B2i32(aN == 0)
	goto E
F:
	if C != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	D = base.B2i32(V == 0)
	c = V
	goto G
H:
	if D != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = W
	i = base.B2i32(W == 0)
	goto I
J:
	if i != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(aR) <= uint32(c) {
		goto aa
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(aS) <= uint32(c) {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(c) < uint32(aU)) {
		aV = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aV
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = c
		goto a
	}
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+552))
	if aW == 0 {
		goto c
	}
	goto K
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = c
	goto a
L:
	m.StepsLeft = b - 1
	Fn2256(m, e, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = e
		k = c
		l = i
		n = 2
		goto b
	}
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	v = base.B2i32(a1 == 0)
	goto O
P:
	if v != 0 {
		Z = v
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[30]))
	w = a3
	goto Q
R:
	m.StepsLeft = b - 1
	a5 = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = w
		k = c
		l = i
		n = 3
		goto b
	}
	E = a5
	goto S
T:
	a8 = 28480744
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = a9 - E
	ba = 28480780
	bb = *(*int32)(unsafe.Add(a, _consts[33]))
	X = bb - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = X
	Y = X
	goto U
W:
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	F = bd
	goto X
Y:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = F
		k = c
		l = i
		n = 4
		goto b
	}
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
}
func Fn2955(m *base.Module, l0 int32) {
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
	aT = Fn2914(m, i, W)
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
	Fn2256(m, d, c)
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
	bb = *(*int32)(unsafe.Add(a, _consts[31]))
	C = base.B2i32(bb == 0)
	goto z
A:
	if C != 0 {
		ac = C
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bi = 28480744
	bj = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bj - I
	bk = 28480780
	bl = *(*int32)(unsafe.Add(a, _consts[33]))
	aa = bl - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = aa
	ab = aa
	goto F
H:
	bn = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn2330(m, x)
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
	Fn2325(m, O, 25167726, 0)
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
	Fn2414(m, Q, c, R, 0, 1431)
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
func Fn2977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bf, bg, bh, bi, bj, e, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, j, f, g, N, aC, aD, aE, aF, O, ad, bu, bv, bw, bx, by int32
	var bz, bA, r, bB, bC, aG, bD, aH, s, c, t, h, bE, bF, bG, ae int32
	var bH, bI, bJ, bK, bL, x, P, bM, aI, bN, aJ, aK, bO, bP, bQ, bR int32
	var bS, af, bT, bU, bV, Q, y, ag, bW, bX, bY, bZ, b0, b1, b2, ah int32
	var b3, aL, b4, b5, k, b6, b7, aM, b8, b9, ca, cb, aN, aO, cc, cd int32
	var ce, cf, cg, ch, ai, ci, cj, ck, aj, cl, ak, cm, q, cn, co, aP int32
	var cp, u, aQ, aR, cq, al, cr, cs, ct, cu, cv, z, cw, cx, cy, cz int32
	var l, d, A, aS, cA, cB, cC, cD, cE, cF, cG, R, cH, aT, cI, n int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, cP, v, cQ, aW, cR, aX, cS, cT int32
	var cU, S, aY, cV, cW, cX, am, an, cY, aZ, B, cZ, a0, ao, ap, aq int32
	var ar, c0, c1, c2, c3, c4, c5, C, c6, c7, c8, as, a1, c9, at, da int32
	var T, db, au, a2, a3, o, U, D, dc, dd, V, de, W, df, a4, dg int32
	var dh, a5, di, a6, a7, av, a8, X, dj, dk, a9, aw, ax, ba, bb, bc int32
	var dl, Y, ay, az, aA, dm, bd, dn, do, w, Z, aa, E, ab, ac, dp int32
	var dq, dr, ds, F, G, H, I, J, K, L, dt, du, dv, dw, dx, dy int32
	var i, dz, dA, dB int32
	var dC, be, aB int64
	p = 0
	bf = m.G1
	if bf == 2 {
		goto l
	}
	j = l0
	f = l1
	g = l2
	N = l3
	aC = p
	aD = p
	aE = p
	aF = p
	O = p
	ad = p
m:
	bu = m.G1
	if bu == 2 {
		goto n
	}
	r = p
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	s = aC
	c = aD
	t = aE
	h = aF
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	x = s
	P = O
s:
	bM = m.G1
	if x != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	q = x
w:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	u = aP
	aQ = base.B2i32(aP < cp)
y:
	if aQ != 0 {
		goto z
	}
	aR = 1
A:
	if aR != 0 {
		goto B
	}
	T = q
C:
	db = m.G1
	if db == 0 {
		goto D
	}
	a3 = c
E:
	o = T
	U = a3
	D = u
h:
	dc = m.G1
	if dc == 0 {
		goto F
	}
	V = f
G:
	de = m.G1
	if de == 0 {
		goto H
	}
	W = V
I:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(r == 2) != 0 {
		goto J
	}
K:
	dh = m.G1
	if dh == 0 {
		goto b
	}
	a5 = W
L:
	di = m.G1
	if di == 0 {
		goto M
	}
	Y = a5
	ay = g
	az = U
	aA = h
N:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
P:
	do = m.G1
	if do == 0 {
		goto b
	}
	w = Y
	Z = ay
	aa = o
	E = az
	ab = aA
	ac = D
c:
	dp = m.G1
	if dp|w == 0 {
		goto b
	}
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(r == 4) != 0 {
		goto Q
	}
b:
	ds = m.G1
	if ds == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
l:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 40
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	br = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bk
	f = bt
	g = bl
	N = bm
	aC = bn
	aD = bo
	aE = bp
	aF = bq
	O = br
	ad = bs
	goto m
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = L
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ad
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 40
	m.StepsLeft = b
	return
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	r = bA
	goto o
p:
	bC = m.G0
	aG = bC - 16
	m.G0 = aG
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+268))
	s = base.B2i32(aH == 0)
	c = bD
	t = aG
	h = aH
	goto q
r:
	if s != 0 {
		w = f
		Z = g
		aa = s
		E = c
		ab = h
		ac = O
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+242)))
	if bF == 1 {
		w = f
		Z = g
		aa = s
		E = c
		ab = h
		ac = O
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	ae = bG << 4
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ae+bH)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+24)))
	if bK&1 != 0 {
		w = f
		Z = g
		aa = s
		E = c
		ab = h
		ac = ae
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = bL
	P = ae
	goto s
t:
	aI = bM
	goto u
v:
	bN = m.G1
	aJ = 0
	if base.B2i32(bN == aJ)|base.B2i32(r == aJ) != 0 {
		goto T
	}
	ak = x
U:
	cm = m.G1
	if cm == 0 {
		o = ak
		U = c
		D = P
		goto h
	}
	q = ak
	goto w
T:
	aK = 0
	bO = m.G1
	if bO == 2 {
		goto V
	}
	Q = c
	y = f
	ag = aK
W:
	bW = m.G1
	if bW == 2 {
		goto X
	}
	ah = aK
Y:
	b3 = m.G1
	aL = 0
	if base.B2i32(b3 == aL)|base.B2i32(ah == aL) != 0 {
		goto Z
	}
	k = ag
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
ac:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(ah == 1) != 0 {
		goto ad
	}
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
i:
	cb = m.G1
	if cb == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cl = m.G1
	if cl == 1 {
		F = f
		G = g
		H = x
		I = c
		J = h
		K = P
		L = 0
		goto a
	}
	ak = aj
	goto U
V:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	bU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Q = bT
	y = bV
	ag = bU
	goto W
j:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aO
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = Q
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aN
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aj = 0
	goto d
X:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ah = b2
	goto Y
Z:
	m.StepsLeft = b - 1
	b4 = Fn2281(m, Q, 72)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aN = ag
		aO = 0
		goto j
	}
	k = b4
	goto aa
ab:
	if k != 0 {
		goto ag
	}
	if y == 0 {
		goto i
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2257(m, Q, y)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b8 = m.G1
	if b8 == aM {
		aN = k
		aO = aM
		goto j
	}
	goto ae
af:
	aj = k
	goto d
ah:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	goto i
ai:
	aj = k
	goto d
x:
	u = P
	aQ = ad
	goto y
z:
	aR = cn
	goto A
B:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(r == 1) != 0 {
		goto aj
	}
	at = q
ak:
	da = m.G1
	if da == 0 {
		o = at
		U = c
		D = u
		goto h
	}
	T = at
	goto C
aj:
	al = 0
	cr = m.G1
	if cr == 2 {
		goto al
	}
	l = c
	d = q
	A = f
	aS = al
	be = 0
am:
	cA = m.G1
	if cA == 2 {
		goto an
	}
	R = al
ao:
	cH = m.G1
	if cH == 0 {
		goto ap
	}
	n = aS
	aU = al
aq:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	aB = be
as:
	cN = m.G1
	aV = 0
	if base.B2i32(cN == aV)|base.B2i32(R == aV) != 0 {
		goto at
	}
	v = n
au:
	cQ = m.G1
	if v != 0 {
		goto av
	}
	aW = 1
aw:
	if aW == 0 {
		B = v
		goto ax
	}
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(R == 1) != 0 {
		goto ay
	}
az:
	cT = m.G1
	cU = m.G1
	if cU != 0 {
		goto aA
	}
	S = base.B2i32(A == 0)
aB:
	if S != 0 {
		goto aC
	}
	aY = 1
aD:
	if aY != 0 {
		goto aE
	}
aF:
	cX = m.G1
	if cX == 0 {
		goto aG
	}
	am = S
	an = v
k:
	cY = m.G1
	if cY != 0 {
		goto aH
	}
	aZ = am
aI:
	B = aZ
ax:
	cZ = m.G1
	if cZ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = 1
	c9 = m.G1
	if c9 == a1 {
		F = f
		G = g
		H = q
		I = c
		J = h
		K = u
		L = a1
		goto a
	}
	at = as
	goto ak
al:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dC = *(*int64)(unsafe.Add(a, uint32(z)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = cw
	d = cz
	A = cx
	aS = cy
	be = dC
	goto am
f:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ar
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = aB
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	as = 0
	goto e
an:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	R = cG
	goto ao
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT << 1
	cI = *(*int32)(unsafe.Add(a, uint32(l)+380))
	n = aT<<5 | 8
	aU = base.B2i32(uint32(cI) <= uint32(d))
	goto aq
ar:
	if aU != 0 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+372))
	if uint32(cK) <= uint32(d) {
		goto aK
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+376))
	if uint32(d) < uint32(cL) {
		goto g
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(l)+334)))
	if uint32(n) <= uint32(cM) {
		am = d
		an = n
		goto k
	}
g:
	aB = base.I64_extend_i32_u(n)
	goto as
aK:
	if 129 <= uint32(n) {
		goto g
	}
	am = d
	an = n
	goto k
at:
	m.StepsLeft = b - 1
	cO = Fn2282(m, l, d, aB)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		ap = d
		aq = n
		ar = 0
		goto f
	}
	v = cO
	goto au
av:
	aW = cQ
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn2502(m, l, d)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cS = m.G1
	if cS == aX {
		ap = d
		aq = v
		ar = aX
		goto f
	}
	goto az
aA:
	S = d
	goto aB
aC:
	aY = cT
	goto aD
aE:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(R == 2) != 0 {
		goto aL
	}
aM:
	goto aF
aL:
	m.StepsLeft = b - 1
	Fn2257(m, l, A)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ap = S
		aq = v
		ar = 2
		goto f
	}
	goto aM
aG:
	as = 0
	goto e
aH:
	aZ = an
	goto aI
aJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
	ao = B + a0<<4
	*(*int32)(unsafe.Add(a, uint32(ao+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ao+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = A
	as = B
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(T))) = u + 1
	au = u<<4 + T
	*(*int32)(unsafe.Add(a, uint32(au+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(au+12))) = 0
	a2 = au + 8
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	a3 = a2
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	dd = *(*int32)(unsafe.Add(a, uint32(j)+192))
	V = base.B2i32(dd == 0)
	goto G
H:
	if V != 0 {
		a5 = V
		goto L
	}
	W = j + 188
	goto I
J:
	a4 = 1
	m.StepsLeft = b - 1
	Fn2991(m, j, o, W, a4)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == a4 {
		F = W
		G = g
		H = o
		I = U
		J = h
		K = D
		L = 2
		goto a
	}
	goto K
M:
	a6 = N - g + 1
	a7 = g
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	a8 = a6 - av
	X = a7 + av
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[36]))))
	if dk&av != 0 {
		a6 = a8
		a7 = X
		goto aN
	}
	a9 = a8
	aw = N - 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	ba = a9 - ax
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bc = aw - ax
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[36]))))
	if dl&ax != 0 {
		a9 = ba
		aw = bc
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	Y = t + 8
	ay = X
	az = bc
	aA = bb
	goto N
O:
	bd = 1
	m.StepsLeft = b - 1
	Fn2991(m, j, o, Y, bd)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bd {
		F = Y
		G = ay
		H = o
		I = az
		J = aA
		K = D
		L = 3
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2257(m, E, w)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		F = w
		G = Z
		H = aa
		I = E
		J = ab
		K = ac
		L = 4
		goto a
	}
	goto b
R:
	m.G0 = t + 16
	goto S
}
func Fn3073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aC, aD, aE, aF, aG, c, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, g, j, J, K, L, N, O, P, Q, R, S, T, aT int32
	var aU, aV, aW, aX, aY, aZ, v, a0, U, V, W, d, a1, X, Y, w int32
	var Z, aa, ab, x, ac, y, z, A, a2, ad, ae, B, af, h, ag, C int32
	var l, k, D, a3, ah, i, n, a4, a5, a6, ai, aj, ak, o, p, E int32
	var a7, a8, al, a9, ba, bb, q, bc, bd, am, be, an, bf, r, bg, bh int32
	var s, F, ao, bi, ap, aq, bj, bk, ar, as, at, au, av, t, aw, ax int32
	var G, H, bl, I, bm, ay, az, bn, u, bo, aA, aB, bp, bq, br, bs int32
	var bt, bu, e, bv, bw, bx int32
	f = 0
	aC = m.G1
	if aC == 2 {
		goto c
	}
	g = l0
	j = l1
	J = f
	K = f
	L = f
	N = f
	O = f
	P = f
	Q = f
	R = f
	S = f
	T = f
d:
	aT = m.G1
	if aT == 2 {
		goto e
	}
	v = f
f:
	a0 = m.G1
	if a0 == 0 {
		goto g
	}
	W = J
	d = L
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	ab = W
	x = K
	ac = N
	y = P
	z = Q
	A = S
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	ad = R
	ae = T
l:
	B = ab
	af = x
	h = ac
	ag = O
	C = z
	l = ad
	k = A
	D = ae
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	i = af
	n = ag
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	o = B
	p = n
	E = C
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
s:
	a8 = m.G1
	al = 0
	if base.B2i32(a8 == al)|base.B2i32(v == al) != 0 {
		goto t
	}
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
w:
	bb = m.G1
	if bb != 0 {
		goto x
	}
	q = d + 4
y:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
	an = q
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	ar = an
	as = h
	at = p
	au = E
	av = k
C:
	t = ar
	aw = as
	ax = at
	G = au
	H = av
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
F:
	ay = G
	az = H
G:
	bn = m.G1
	if bn == 0 {
		goto H
	}
I:
	u = y
a:
	bo = m.G1
	if bo == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 48
	aG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aH
	j = aS
	J = aI
	K = aK
	L = aJ
	N = aL
	O = aM
	P = aN
	Q = aO
	R = aQ
	S = aP
	T = aR
	goto d
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aB
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = D
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 48
	m.StepsLeft = b
	return 0
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	v = aZ
	goto f
g:
	U = m.G0
	V = U - 32
	m.G0 = V
	W = U
	d = V
	goto h
i:
	if j != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(g)+24))
		Y = X & -134254609
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = Y
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
		w = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1494
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1495
		Z = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(j)))
		ab = aa
		x = base.B2i32(aa <= w)
		ac = Z
		y = w
		z = Y
		A = X & 134254608
		goto j
	}
	u = 0
	goto a
k:
	if x != 0 {
		ay = z
		az = A
		goto G
	}
	ad = j + 8
	ae = 0
	goto l
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	i = ah
	n = base.B2i32(ah == 0)
	goto o
p:
	if n != 0 {
		t = B
		aw = h
		ax = n
		G = C
		H = k
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+248))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ai = a5 + a6
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+140))
	o = base.B2i32(ai <= ak)
	p = ak
	E = aj
	goto q
r:
	if o != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	goto s
t:
	m.StepsLeft = b - 1
	Fn2325(m, h, 25360356, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		aA = o
		aB = 0
		goto b
	}
	goto u
v:
	u = 1
	goto a
x:
	q = o
	goto y
z:
	m.StepsLeft = b - 1
	bd = Fn2480(m, q, i)
	a = m.M
	b = m.StepsLeft
	am = 1
	be = m.G1
	if be == am {
		aA = q
		aB = am
		goto b
	}
	an = bd
	goto A
B:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+248))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+248)) = bg - bh
	s = *(*int32)(unsafe.Add(a, uint32(g)+24))
	F = s & 134254608
	if F == 0 {
		goto K
	}
	ao = s & -134254609
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ao
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bi | s&32784
	ap = ao
	aq = F | k
L:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if 0 < bj {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = bk
	as = r
	at = F
	au = ap
	av = aq
	goto C
K:
	ap = s
	aq = k
	goto L
M:
	u = 1
	goto a
E:
	I = D + 1
	bm = base.B2i32(I < t)
	if I < t {
		B = t
		af = bm
		h = aw
		ag = ax
		C = G
		l = l + 16
		k = H
		D = I
		goto m
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ay | az
	goto I
J:
	m.G0 = d + 32
	m.StepsLeft = b
	return u
}
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = Fn2281(m, o, t)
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
	bx = Fn2265(m, t)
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
func Fn3825(m *base.Module, l0 int32, l1 int32) {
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
	aS = Fn12340(m, b8, b9, ap)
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
	bd = Fn12340(m, cw, cx, av)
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
	cU = Fn3797(m, c)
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
	Fn3784(m, d, c, 0, 0)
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
func Fn3893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, aO, o int32
	var j, g, c, P, Q, R, S, aP, aQ, aR, aS, aT, aU, aV, v, aW int32
	var w, p, x, aX, y, T, z, A, U, q, k, aY, V, aZ, W, a0 int32
	var X, a1, B, Y, Z, aa, a2, ab, ac, C, D, ad, a3, ae, af, ag int32
	var ah, r, E, ai, F, l, a4, a5, a6, G, H, aj, a7, a8, ak, I int32
	var al, am, J, an, a9, n, s, K, h, t, ba, ao, bb, ap, bc, bd int32
	var L, be, aq, ar, bf, bg, bh, as, bi, u, bj, at, au, bk, av, f int32
	var bl, aw, bm, ax, ay, bn, az, aA, bo, bp, bq, br, bs, bt, e, bu int32
	var bv, bw int32
	var bx, N, O, aB int64
	i = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	o = l0
	j = l1
	g = l2
	c = l3
	P = i
	Q = i
	R = i
	S = i
	N = 0
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	v = i
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	p = Q
	x = S
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	n = o
	s = P
	K = p
	h = R
	t = x
k:
	ba = m.G1
	if n != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	ar = n
o:
	bf = m.G1
	if bf != 0 {
		goto p
	}
	O = base.I64_extend_i32_u(h)
q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	u = s
s:
	bj = m.G1
	if u != 0 {
		goto t
	}
	at = 1
u:
	if at == 0 {
		f = u
		goto v
	}
	au = u
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	f = au
v:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	ax = K
z:
	ay = ax
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 40
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = aH
	j = aO
	g = aI
	c = aJ
	P = aK
	Q = aL
	R = aN
	S = aM
	N = bx
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aA
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aB
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 40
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
	v = aV
	goto g
h:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = w
	p = w
	x = base.B2i32(o == w)
	goto i
j:
	if x != 0 {
		ay = p
		goto A
	}
	if c <= 0 {
		goto C
	}
	y = c & 3
	T = 13
	if 4 <= uint32(c) {
		goto D
	}
	ab = T
	ac = c
E:
	C = ab
	D = g + ac - 1
	ad = y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ae = a3 ^ C<<3 ^ C
	af = 1
	ag = D - af
	ah = ad - af
	if ah != 0 {
		C = ae
		D = ag
		ad = ah
		goto F
	}
	r = ae
	E = ag
c:
	ai = (r<<3^j^r)&511<<2 + o
	F = *(*int32)(unsafe.Add(a, uint32(ai)))
	if F != 0 {
		goto G
	}
	an = F
H:
	a9 = *(*int32)(unsafe.Add(a, _consts[37]))
	n = a9
	s = an
	K = E
	h = c + 16
	t = ai
	goto k
C:
	r = 13
	E = p
	goto c
D:
	z = T
	A = c
	U = c & 2147483644
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = A + (g - 4)
	k = 3
	aY = int32(*(*int8)(unsafe.Add(a, uint32(q+k))))
	V = aY ^ z<<(uint(k)%32) ^ z
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	W = aZ ^ V<<(uint(k)%32) ^ V
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	X = a0 ^ W<<(uint(k)%32) ^ W
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = X<<(uint(k)%32) ^ a1 ^ X
	Y = 4
	Z = A - Y
	aa = U - Y
	if aa != 0 {
		z = B
		A = Z
		U = aa
		goto I
	}
	a2 = base.B2i32(y == 0)
	if y == 0 {
		r = B
		E = a2
		goto c
	}
	ab = B
	ac = Z
	goto E
G:
	l = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if j != a4 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if c != a5 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c != 0 {
		goto K
	}
L:
	am = 0
M:
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return 0
N:
	an = J
	goto H
a:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J != 0 {
		l = J
		goto J
	}
	goto N
K:
	G = a6
	H = g
	aj = c
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ak = a7 - a8
	if ak != 0 {
		am = ak
		goto M
	}
	I = 1
	al = aj - I
	if al != 0 {
		G = G + I
		H = H + I
		aj = al
		goto O
	}
	goto L
l:
	ao = ba
	goto m
n:
	bb = m.G1
	ap = 0
	if base.B2i32(bb == ap)|base.B2i32(v == ap) != 0 {
		goto P
	}
	L = n
Q:
	be = m.G1
	if L != 0 {
		goto R
	}
	aq = 1
S:
	if aq == 0 {
		au = s
		goto w
	}
	ar = L
	goto o
P:
	m.StepsLeft = b - 1
	bc = Fn2261(m)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		az = n
		aB = N
		aA = 0
		goto b
	}
	L = bc
	goto Q
R:
	aq = be
	goto S
p:
	O = N
	goto q
r:
	m.StepsLeft = b - 1
	bh = Fn2265(m, O)
	a = m.M
	b = m.StepsLeft
	as = 1
	bi = m.G1
	if bi == as {
		az = ar
		aB = O
		aA = as
		goto b
	}
	u = bh
	goto s
t:
	at = bj
	goto u
x:
	if h != 0 {
		goto T
	}
	av = 0
U:
	m.StepsLeft = b
	return av
T:
	av = 7
	goto U
y:
	if h != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	aw = f + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if c != 0 {
		goto X
	}
Y:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	ax = 0
	goto z
V:
	base.MemoryFill(m, f, int32(0), h)
	goto W
X:
	base.MemoryCopy(m, aw, g, c)
	goto Y
B:
	m.StepsLeft = b
	return ay
}
func Fn3916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, ap, w, x, y, z, k, f, A, B, C, D, E, F, G, l int32
	var g, q, H, I, J, K, L, N, O, n, aq, P, Q, R, h, S int32
	var T, i, U, V, W, o, r, p, X, Y, Z, aa, ab, s, ac, t int32
	var d, j, ad, ae, af, ag, ah, ai, aj, ak, u, al, ar, am, an, v int32
	var ao, e int32
	c = 0
	if l1 <= c {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	w = ap - 97
	x = 1
	y = (w<<7 | int32(uint32(w&254)>>(uint(x)%32))) & 255
	if x<<(uint(y)%32)&1173 != 0 {
		goto j
	}
	z = 0
k:
	if z != 0 {
		l = c
		goto b
	}
	k = 1
	if l1 == k {
		g = k
		q = k
		goto e
	}
	f = k
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	B = A - 97
	C = 1
	D = (B<<7 | int32(uint32(B&254)>>(uint(C)%32))) & 255
	if C<<(uint(D)%32)&1173 != 0 {
		goto m
	}
	E = 0
n:
	if E != 0 {
		l = f
		goto b
	}
	if A&255 == 121 {
		l = f
		goto b
	}
	F = 1
	G = f + F
	if l1 != G {
		f = G
		goto l
	}
	g = l1
	q = F
e:
	H = g + 1
	if l1 <= H {
		e = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H))))
	J = I - 97
	K = 1
	L = (J<<7 | int32(uint32(J&254)>>(uint(K)%32))) & 255
	if K<<(uint(L)%32)&1173 != 0 {
		goto o
	}
	N = 0
p:
	if N == 0 {
		goto q
	}
r:
	O = g + 2
	if O == l1 {
		e = c
		goto a
	}
	n = O
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0+n))))
	P = aq - 97
	Q = (P<<7 | int32(uint32(P&254)>>1)) & 255
	if 10 < uint32(Q) {
		goto f
	}
	if int32(1)<<(uint(Q)%32)&1173 == 0 {
		goto f
	}
	R = n + 1
	if l1 != R {
		n = R
		goto s
	}
	e = c
a:
	m.StepsLeft = a
	return e
b:
	g = l
	q = 0
	goto e
i:
	l = c
	goto b
j:
	z = base.B2i32(uint32(y) <= 10)
	goto k
m:
	E = base.B2i32(uint32(D) <= 10)
	goto n
g:
	S = h + 2
	T = l0 + S
	i = l1 - S
	if i <= 0 {
		goto t
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	V = U - 97
	W = (V<<7 | int32(uint32(V&254)>>1)) & 255
	if uint32(W) <= 10 {
		goto u
	}
v:
	if U == 121 {
		t = 0
		goto d
	}
	o = 1
	if i == o {
		d = o
		j = o
		goto c
	}
	r = o
	p = 3
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p+(l0+h)))))
	Y = X - 97
	Z = 1
	aa = (Y<<7 | int32(uint32(Y&254)>>(uint(Z)%32))) & 255
	if Z<<(uint(aa)%32)&1173 != 0 {
		goto x
	}
	ab = 0
y:
	if ab != 0 {
		goto z
	}
	if X == 121 {
		t = r
		goto d
	}
	s = 1
	ac = p + s
	if l1-h != ac {
		r = r + s
		p = ac
		goto w
	}
	d = i
	j = s
c:
	ad = d + 1
	if i <= ad {
		e = 1
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad+T))))
	af = ae - 97
	ag = 1
	ah = (af<<7 | int32(uint32(af&254)>>(uint(ag)%32))) & 255
	if ag<<(uint(ah)%32)&1173 != 0 {
		goto A
	}
	ai = 0
B:
	if ai != 0 {
		goto h
	}
	if j^1|base.B2i32(ae&255 != 121) == 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
o:
	N = base.B2i32(uint32(L) <= 10)
	goto p
q:
	if q^1|base.B2i32(I&255 != 121) != 0 {
		h = g
		goto g
	}
	goto r
C:
	h = n - 1
	goto g
f:
	goto C
t:
	d = 0
	j = 1
	goto c
u:
	if int32(1)<<(uint(W)%32)&1173 != 0 {
		d = 0
		j = c
		goto c
	}
	goto v
d:
	d = t
	j = 0
	goto c
z:
	t = p - 2
	goto d
x:
	ab = base.B2i32(uint32(aa) <= 10)
	goto y
h:
	if i == d+2 {
		goto D
	}
	aj = d + h + 4
	ak = aj - l1
	u = l0 + aj
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 0
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	am = ar - 97
	an = (am<<7 | int32(uint32(am&254)>>1)) & 255
	if 10 < uint32(an) {
		e = al
		goto a
	}
	if int32(1)<<(uint(an)%32)&1173 == 0 {
		e = al
		goto a
	}
	v = 1
	ao = ak + v
	if ao != 0 {
		ak = ao
		u = u + v
		goto E
	}
	e = v
	goto a
A:
	ai = base.B2i32(uint32(ah) <= 10)
	goto B
D:
	m.StepsLeft = a
	return 1
}
func Fn3918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, aq, w, x, y, z, l, f, A, B, C, D, E, F, G, n int32
	var g, r, H, I, J, K, L, N, O, o, ar, P, Q, R, h, S int32
	var T, U, i, V, W, X, Y, p, s, q, Z, aa, ab, ac, ad, t int32
	var ae, u, c, j, af, k, ag, ah, ai, aj, ak, al, v, as, am, an int32
	var ao, ap, d int32
	e = 0
	if l1 <= e {
		goto j
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	w = aq - 97
	x = 1
	y = (w<<7 | int32(uint32(w&254)>>(uint(x)%32))) & 255
	if x<<(uint(y)%32)&1173 != 0 {
		goto k
	}
	z = 0
l:
	if z != 0 {
		n = e
		goto b
	}
	l = 1
	if l1 == l {
		g = l
		r = l
		goto e
	}
	f = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	B = A - 97
	C = 1
	D = (B<<7 | int32(uint32(B&254)>>(uint(C)%32))) & 255
	if C<<(uint(D)%32)&1173 != 0 {
		goto n
	}
	E = 0
o:
	if E != 0 {
		n = f
		goto b
	}
	if A&255 == 121 {
		n = f
		goto b
	}
	F = 1
	G = f + F
	if l1 != G {
		f = G
		goto m
	}
	g = l1
	r = F
e:
	H = g + 1
	if l1 <= H {
		d = e
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H))))
	J = I - 97
	K = 1
	L = (J<<7 | int32(uint32(J&254)>>(uint(K)%32))) & 255
	if K<<(uint(L)%32)&1173 != 0 {
		goto p
	}
	N = 0
q:
	if N == 0 {
		goto r
	}
s:
	O = g + 2
	if O == l1 {
		d = e
		goto a
	}
	o = O
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0+o))))
	P = ar - 97
	Q = (P<<7 | int32(uint32(P&254)>>1)) & 255
	if 10 < uint32(Q) {
		goto f
	}
	if int32(1)<<(uint(Q)%32)&1173 == 0 {
		goto f
	}
	R = o + 1
	if l1 != R {
		o = R
		goto t
	}
	d = e
a:
	m.StepsLeft = a
	return d
b:
	g = n
	r = 0
	goto e
j:
	n = e
	goto b
k:
	z = base.B2i32(uint32(y) <= 10)
	goto l
n:
	E = base.B2i32(uint32(D) <= 10)
	goto o
g:
	S = h + 2
	T = l0 + S
	U = 0
	i = l1 - S
	if i <= U {
		c = U
		j = 1
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	W = V - 97
	X = (W<<7 | int32(uint32(W&254)>>1)) & 255
	if uint32(X) <= 10 {
		goto u
	}
v:
	if V&255 == 121 {
		u = 0
		goto d
	}
	p = 1
	if i == p {
		c = p
		j = p
		goto c
	}
	s = p
	q = 3
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q+(l0+h)))))
	aa = Z - 97
	ab = 1
	ac = (aa<<7 | int32(uint32(aa&254)>>(uint(ab)%32))) & 255
	if ab<<(uint(ac)%32)&1173 != 0 {
		goto x
	}
	ad = 0
y:
	if ad != 0 {
		goto z
	}
	if Z&255 == 121 {
		u = s
		goto d
	}
	t = 1
	ae = q + t
	if l1-h != ae {
		s = s + t
		q = ae
		goto w
	}
	c = i
	j = t
c:
	af = c + 1
	if i <= af {
		goto h
	}
	k = 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(T+af))))
	ah = ag - 97
	ai = (ah<<7 | int32(uint32(ah&254)>>(uint(k)%32))) & 255
	if k<<(uint(ai)%32)&1173 != 0 {
		goto A
	}
	aj = 0
B:
	if aj == 0 {
		goto C
	}
i:
	if c+2 == i {
		goto h
	}
	ak = c + h + 4
	al = ak - l1
	v = l0 + ak
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	am = as - 97
	an = (am<<7 | int32(uint32(am&254)>>1)) & 255
	if 10 < uint32(an) {
		d = k
		goto a
	}
	if int32(1)<<(uint(an)%32)&1173 == 0 {
		d = k
		goto a
	}
	ao = 1
	ap = al + ao
	if ap != 0 {
		al = ap
		v = v + ao
		goto D
	}
h:
	d = 0
	goto a
p:
	N = base.B2i32(uint32(L) <= 10)
	goto q
r:
	if r^1|base.B2i32(I&255 != 121) != 0 {
		h = g
		goto g
	}
	goto s
E:
	h = o - 1
	goto g
f:
	goto E
u:
	Y = 0
	if int32(1)<<(uint(X)%32)&1173 != 0 {
		c = Y
		j = Y
		goto c
	}
	goto v
d:
	c = u
	j = 0
	goto c
z:
	u = q - 2
	goto d
x:
	ad = base.B2i32(uint32(ac) <= 10)
	goto y
A:
	aj = base.B2i32(uint32(ai) <= 10)
	goto B
C:
	if j^1|base.B2i32(ag&255 != 121) != 0 {
		d = k
		goto a
	}
	goto i
	goto i
}
func Fn3996(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, b, d, P int32
	var Q, R, S, aF, aG, aH, aI, aJ, aK, aL, l, aM, T, z, U, aN int32
	var A, V, aO, aP, W, X, n, g, h, o, aQ, p, aR, Y, aS, Z int32
	var aT, aU, k, aV, q, r, B, aW, aa, aX, ab, aY, aZ, s, t, u int32
	var a0, a1, ac, a2, C, a3, ad, ae, af, a4, ag, D, ah, a5, v, w int32
	var a6, e, ai, a7, aj, E, ak, x, F, al, am, an, a8, ao, a9, ba int32
	var bb, bc, bd, ap, be, bf, G, aq, bg, bh, bi, bj, bk, bl, bm, ar int32
	var bn, bo, y, bp, H, I, bq, as, br, bs, bt, bu, bv, bw, bx, by int32
	var at, bz, bA, bB, bC, bD, J, K, L, N, O, bE, bF, bG, bH, bI int32
	var bJ, i, bK, bL, bM int32
	j = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	b = l0
	d = l1
	P = j
	Q = j
	R = j
	S = j
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	l = j
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	n = P
	g = Q
	h = R
	o = S
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	p = n
n:
	aR = m.G1
	if p != 0 {
		goto o
	}
	Y = 1
p:
	if Y != 0 {
		goto q
	}
	aa = g
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	s = p
	t = aa
	u = h
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	C = u
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
x:
	ad = s
	ae = t
	af = C
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	ag = ad
	D = ae
	ah = af
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	F = d
	al = ag
	am = D
	an = ah
C:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	m.StepsLeft = c
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = az
	d = aE
	P = aA
	Q = aC
	R = aB
	S = aD
	goto h
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = O
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	m.StepsLeft = c
	return
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	l = aL
	goto j
k:
	T = b & 3
	if b == 0 {
		goto a
	}
	if T != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z&31 != 26 {
		goto a
	}
	if z&127002 == 53274 {
		goto a
	}
	if z&131072 != 0 {
		goto G
	}
	U = 1610612736
H:
	A = U
I:
	V = 66584576
	if A&V != V {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+16))))
	W = aP - 12
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	n = base.B2i32(d <= int32(uint32(W)>>2))
	g = X & 8192
	h = X
	o = T
	goto l
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = aN
	goto I
G:
	U = 1879048193
	goto H
J:
	W = int32(uint32(A)>>17) & 508
	goto K
m:
	if n != 0 {
		ag = n
		D = g
		ah = h
		goto A
	}
	p = base.B2i32(g == 0)
	goto n
o:
	Y = aR
	goto p
q:
	aS = m.G1
	Z = 0
	if base.B2i32(aS == Z)|base.B2i32(l == Z) != 0 {
		goto L
	}
	k = g
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
	aa = k
	goto r
L:
	m.StepsLeft = c - 1
	aT = Fn5713(m, d, 4)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		J = d
		K = p
		L = g
		N = h
		O = 0
		goto b
	}
	k = aT
	goto M
N:
	q = int32(uint32(h)>>15) & 127
	if q == 0 {
		B = h
		goto c
	}
	r = q << 2
	if r == 0 {
		B = r
		goto c
	}
	base.MemoryCopy(m, k, b+12, r)
	B = r
c:
	if b == 0 {
		goto d
	}
	if o != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW & -4169729
d:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	ad = q
	ae = k
	af = B
	goto y
s:
	ab = b + 20
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = ab
	t = aZ
	u = aY
	goto t
u:
	m.StepsLeft = c - 1
	a1 = Fn5812(m, u, d, 4, t)
	a = m.M
	c = m.StepsLeft
	ac = 1
	a2 = m.G1
	if a2 == ac {
		J = d
		K = s
		L = t
		N = u
		O = ac
		goto b
	}
	C = a1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	m.StepsLeft = c
	return
B:
	if D == 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
Q:
	F = e
	al = w
	am = a6
	an = v
	goto C
O:
	v = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = base.B2i32(w < d)
	if w < d {
		goto R
	}
	e = d
S:
	if 1073741824 <= uint32(e) {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e == 0 {
		goto e
	}
	aj = e << 2
	if aj == 0 {
		goto e
	}
	base.MemoryCopy(m, v, ai, aj)
e:
	m.StepsLeft = c - 1
	Fn5814(m, ai, a7<<2)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if b == 0 {
		x = E
		goto f
	}
	if o != 0 {
		x = E
		goto f
	}
	ak = E | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	x = ak
f:
	if x&8192 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	goto P
R:
	e = w
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = x&-4161537 | e<<15
	m.StepsLeft = c
	return
D:
	ao = 0
	a9 = m.G1
	if a9 == 2 {
		goto U
	}
	G = 4
	aq = ao
V:
	bg = m.G1
	if bg == 2 {
		goto W
	}
	ar = ao
X:
	bn = m.G1
	if bn == 0 {
		goto Y
	}
	H = G
	I = aq
Z:
	bq = m.G1
	as = 0
	if base.B2i32(bq == as)|base.B2i32(ar == as) != 0 {
		goto aa
	}
ab:
	bs = m.G1
	if bs == 0 {
		goto ac
	}
ad:
	bC = m.G1
	if bC == 1 {
		J = F
		K = al
		L = am
		N = an
		O = 2
		goto b
	}
	goto E
U:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = be
	aq = bf
	goto V
ae:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = I
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto ad
W:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ar = bm
	goto X
Y:
	bo = m.G0
	y = bo - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y))) = G
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = F
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	H = bp
	I = y
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn5050(m, H, 25349995, I)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4001(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ae, af, ag, ah, ai, j, aj, ak, al, am, an, b, R, e, k int32
	var f, ao, ap, aq, ar, as, at, au, o, av, l, aw, p, q, r, ax int32
	var S, ay, T, az, aA, aB, U, d, aC, V, aD, F, s, g, t, aE int32
	var u, W, aF, v, X, aG, aH, Y, aI, aJ, G, H, h, Z, aK, w int32
	var aa, aL, aM, ab, aN, aO, I, J, x, K, aP, ac, aQ, y, z, aR int32
	var A, ad, aS, aT, aU, B, C, D, E, aV, aW, aX, L, N, O, P int32
	var Q, aY, aZ, a0, a1, a2, a3, n, a4, a5, a6 int32
	i = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	b = l0
	R = i
	e = i
	k = i
	f = i
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	o = i
j:
	av = m.G1
	if av != 0 {
		goto k
	}
	l = base.B2i32(b == 0)
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	q = l
	r = k
n:
	ax = m.G1
	if r != 0 {
		goto o
	}
	S = 1
p:
	if S != 0 {
		goto q
	}
	d = q
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	s = e
	g = r
	t = f
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	x = d
	K = t
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
x:
	y = x
	z = K
a:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	B = y
	C = s
	D = g
	E = z
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = aj
	R = ak
	e = an
	k = al
	f = am
	goto h
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Q
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = N
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	m.StepsLeft = c
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	o = au
	goto j
k:
	l = R
	goto l
m:
	if l != 0 {
		B = l
		C = e
		D = k
		E = f
		goto b
	}
	if b&3 != 0 {
		B = l
		C = e
		D = k
		E = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&2048 != 0 {
		B = p
		C = e
		D = k
		E = f
		goto b
	}
	q = p
	r = base.B2i32(p&16415 != 16389)
	goto n
o:
	S = ax
	goto p
q:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(o == T) != 0 {
		goto C
	}
D:
	aA = m.G1
	if aA != 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	U = aB
F:
	d = U
	goto r
C:
	m.StepsLeft = c - 1
	Fn9531(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		L = q
		N = e
		O = r
		P = f
		Q = 0
		goto c
	}
	goto D
E:
	U = q
	goto F
s:
	V = d & 8192
	if V != 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = aD
H:
	if F == 0 {
		goto I
	}
	s = V
	g = F
	t = d & 12288
	goto t
G:
	F = int32(uint32(d)>>15) & 127
	goto H
I:
	m.StepsLeft = c
	return 2
u:
	if t != 0 {
		y = d
		z = t
		goto a
	}
	u = g * 3
	if s != 0 {
		goto J
	}
	if d&16777216 != 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	G = d
	H = aJ
d:
	if H <= u {
		y = G
		z = u
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&8192 != 0 {
		goto L
	}
	if h&16777216 != 0 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = h
	J = aO
e:
	if J < 17 {
		y = I
		z = u
		goto a
	}
	x = g << 1
	K = u
	goto v
J:
	if d&31 != 26 {
		goto f
	}
	if d&127002 == 53274 {
		goto f
	}
	if d&131072 != 0 {
		goto N
	}
	W = 1610612736
O:
	v = W
P:
	X = 66584576
	if v&X != X {
		goto Q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG+16))))
	Y = aH - 12
R:
	G = v
	H = int32(uint32(Y) >> 2)
	goto d
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = aF
	goto P
N:
	W = 1879048193
	goto O
Q:
	Y = int32(uint32(v)>>17) & 508
	goto R
K:
	aI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	G = d
	H = aI
	goto d
L:
	if h&31 == 26 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	w = aK
T:
	aa = 66584576
	if w&aa != aa {
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL+16))))
	ab = aM - 12
V:
	I = w
	J = int32(uint32(ab) >> 2)
	goto e
S:
	if h&131072 != 0 {
		goto W
	}
	Z = 1610612736
X:
	w = Z
	goto T
W:
	Z = 1879048193
	goto X
U:
	ab = int32(uint32(w)>>17) & 508
	goto V
M:
	aN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = h
	J = aN
	goto e
w:
	m.StepsLeft = c - 1
	Fn3996(m, b, x)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aQ = m.G1
	if aQ == ac {
		L = x
		N = s
		O = g
		P = K
		Q = ac
		goto c
	}
	goto x
y:
	A = g - 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad&8192 == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(b+20)))
		aU = *(*int32)(unsafe.Add(a, uint32(aT+A<<2)))
		*(*int32)(unsafe.Add(a, uint32(b+12))) = A
		m.StepsLeft = c
		return aU
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A<<2+b+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad&-4161537 | A<<15
	m.StepsLeft = c
	return aS
z:
	m.StepsLeft = c - 1
	Fn5194(m, b)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		L = B
		N = C
		O = D
		P = E
		Q = 2
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4199(m *base.Module, l0 int32, l1 int32) {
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
	ay = Fn5713(m, c, 4)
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
	Fn5814(m, B, aD<<2)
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
	aH = Fn5713(m, c, 4)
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
	aN = Fn5812(m, D, c, 4, i)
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
func Fn4427(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB, bC, v int32
	var av, aw, Y, Z, w, ax, x, bD, bE, bF, bG, bH, bI, bJ, n, bK int32
	var bL, i, ay, bM, az, bN, c, d, j, bO, aA, bP, bQ, aa, y, bR int32
	var aB, aC, aD, o, z, A, aE, aF, bS, aG, B, p, bT, aH, bU, aI int32
	var bV, bW, bX, aJ, q, bY, aK, C, aL, aM, aN, aO, ab, r, k, l int32
	var D, bZ, b0, E, b1, aP, b2, b3, b4, b5, b6, aQ, b7, b8, F, aR int32
	var b9, ca, cb, cc, cd, ce, cf, aS, cg, ch, ac, ci, aT, cj, ck, aU int32
	var cl, cm, cn, co, cp, cq, cr, aV, cs, ct, cu, aW, aX, cv, ad, cw int32
	var aY, G, cx, ae, aZ, af, a0, cy, H, cz, ag, cA, cB, a1, cC, cD int32
	var ah, g, I, cE, a2, cF, cG, ai, aj, a3, a4, a5, s, J, K, a6 int32
	var a7, cH, a8, L, t, cI, a9, cJ, cK, cL, cM, ba, u, cN, bb, N int32
	var bc, bd, be, bf, ak, al, am, an, ao, cO, ap, cP, aq, bg, ar, bh int32
	var cQ, O, cR, as, cS, cT, bi, cU, at, cV, bj, cW, bk, cX, cY, cZ int32
	var c0, c1, bl, c2, c3, au, P, c4, c5, c6, c7, c8, c9, da, bm, db int32
	var dc, bn, dd, bo, de, df, dg, dh, di, dj, dk, dl, bp, dm, dn, do int32
	var dp, dq, dr, ds, Q, R, S, T, U, V, W, X, dt, du, dv, dw int32
	var dx, dy, h, dz, dA, dB int32
	e = 0
	bq = m.G1
	if bq == 2 {
		goto g
	}
	v = l0
	av = e
	aw = e
	Y = e
	Z = e
	w = e
	ax = e
	x = e
h:
	bD = m.G1
	if bD == 2 {
		goto i
	}
	n = e
j:
	bK = m.G1
	if bK == 0 {
		goto k
	}
	c = av
	d = aw
	j = ax
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	aB = v
	aC = Y
	aD = Z
n:
	o = aB
	z = aC
	A = aD
	aE = w
	aF = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto p
	}
	B = aE
	p = aF
q:
	bT = m.G1
	if p != 0 {
		goto r
	}
	aH = 1
s:
	if aH != 0 {
		goto t
	}
	q = z
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	aM = o
	aN = A
	aO = B
w:
	ab = aM
	r = q
	k = aN
	l = aO
	D = p
b:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	E = ab
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	ad = E
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	ah = ad
	g = d
	I = D
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	a3 = ah
	a4 = r
	a5 = k
E:
	s = a3
	J = a4
	K = a5
	a6 = l
	a7 = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto G
	}
	L = a6
	t = a7
H:
	cI = m.G1
	if t != 0 {
		goto I
	}
	a9 = 1
J:
	if a9 != 0 {
		goto K
	}
	u = J
L:
	cN = m.G1
	if cN == 0 {
		goto M
	}
	bd = s
	be = K
	bf = L
N:
	ak = bd
	al = u
	am = be
	an = bf
	ao = t
c:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	at = ak
P:
	cV = m.G1
	if at != 0 {
		goto Q
	}
	bj = 1
R:
	if bj != 0 {
		goto S
	}
T:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 32
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = bv
	av = bC
	aw = bw
	Y = bx
	Z = by
	w = bz
	ax = bA
	x = bB
	goto h
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = X
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = W
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 32
	m.StepsLeft = b
	return 0
i:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	n = bJ
	goto j
k:
	bL = m.G0
	i = bL - 16
	m.G0 = i
	ay = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+13)) = uint16(ay)
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(ay)
	az = v + 56
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	c = i
	d = bN
	j = az
	goto l
m:
	switch d {
	case 0, 6:
		ab = v
		r = Y
		k = Z
		l = w
		D = x
		goto b
	default:
	}
	aA = d + 12
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bP&4 != 0 {
		goto V
	}
	aa = aA
W:
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bR = base.B2i32(y == 0)
	if y == 0 {
		ab = aa
		r = y
		k = bR
		l = w
		D = x
		goto b
	}
	aB = aa
	aC = y
	aD = 0
	goto n
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	aa = bQ
	goto W
p:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aG
	p = base.B2i32(aG == 0)
	goto q
r:
	aH = bT
	goto s
t:
	bU = m.G1
	aI = 0
	if base.B2i32(bU == aI)|base.B2i32(n == aI) != 0 {
		goto X
	}
Y:
	bW = m.G1
	if bW != 0 {
		goto Z
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aJ = bX
aa:
	q = aJ
	goto u
X:
	m.StepsLeft = b - 1
	Fn4428(m, B, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		Q = o
		R = d
		S = z
		T = A
		U = B
		V = j
		W = p
		X = 0
		goto a
	}
	goto Y
Z:
	aJ = z
	goto aa
v:
	aK = o + 4
	C = A + 1
	aL = base.B2i32(uint32(C) < uint32(q))
	if uint32(C) < uint32(q) {
		o = aK
		z = q
		A = C
		aE = aL
		aF = p
		goto o
	}
	aM = aK
	aN = C
	aO = aL
	goto w
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = b0
	goto y
z:
	aP = 0
	b2 = m.G1
	if b2 == 2 {
		goto ab
	}
	F = E
	aR = aP
ac:
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	aS = aP
ae:
	cg = m.G1
	if cg == 0 {
		goto af
	}
	ac = aR
ag:
	ci = m.G1
	aT = 0
	if base.B2i32(ci == aT)|base.B2i32(aS == aT) != 0 {
		goto ah
	}
	aU = F
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = 1
	cv = m.G1
	if cv == aX {
		Q = E
		R = d
		S = r
		T = k
		U = l
		V = j
		W = D
		X = aX
		goto a
	}
	ad = aW
	goto A
ab:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	F = b7
	aR = b8
	goto ac
ak:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = F
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ac
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	aW = 0
	goto d
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aS = cf
	goto ae
af:
	ch = *(*int32)(unsafe.Add(a, _consts[38]))
	ac = ch
	goto ag
ah:
	m.StepsLeft = b - 1
	cj = Fn3978(m, ac, F)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ak
	}
	aU = cj
	goto ai
aj:
	aW = aU
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	cx = m.G0
	ae = cx - 16
	m.G0 = ae
	aZ = *(*int32)(unsafe.Add(a, _consts[13]))
	if aZ == G {
		goto al
	}
	H = aZ
am:
	if H != 0 {
		goto an
	}
ao:
	ag = H
e:
	m.StepsLeft = b - 1
	cA = Fn5596(m, ag)
	a = m.M
	b = m.StepsLeft
	a1 = cA
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(a1+712)))
	m.G0 = ae + 16
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = aY
	g = cD
	I = cC
	goto C
aq:
	cB = *(*int32)(unsafe.Add(a, uint32(H+328)))
	a1 = cB
	goto ap
al:
	m.StepsLeft = b - 1
	af = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	if af == 0 {
		ag = G
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if a0 == 0 {
		ag = G
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	H = cy
	goto am
an:
	cz = *(*int32)(unsafe.Add(a, _consts[39]))
	if cz == 0 {
		goto aq
	}
	goto ao
D:
	switch g {
	case 0, 6:
		ak = ah
		al = r
		am = k
		an = l
		ao = j
		goto c
	default:
	}
	a2 = g + 12
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cF&4 != 0 {
		goto ar
	}
	ai = a2
as:
	aj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aj == 0 {
		ak = ai
		al = aj
		am = k
		an = l
		ao = j
		goto c
	}
	a3 = ai
	a4 = aj
	a5 = 0
	goto E
ar:
	cG = *(*int32)(unsafe.Add(a, uint32(a2)))
	ai = cG
	goto as
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	L = a8
	t = base.B2i32(a8 == 0)
	goto H
I:
	a9 = cI
	goto J
K:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 2) != 0 {
		goto at
	}
au:
	cL = m.G1
	if cL != 0 {
		goto av
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ba = cM
aw:
	u = ba
	goto L
at:
	m.StepsLeft = b - 1
	Fn4428(m, L, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		Q = s
		R = g
		S = J
		T = K
		U = L
		V = t
		W = I
		X = 2
		goto a
	}
	goto au
av:
	ba = J
	goto aw
M:
	bb = s + 4
	N = K + 1
	bc = base.B2i32(uint32(N) < uint32(u))
	if uint32(N) < uint32(u) {
		s = bb
		J = u
		K = N
		a6 = bc
		a7 = t
		goto F
	}
	bd = bb
	be = N
	bf = bc
	goto N
O:
	ap = 0
	cP = m.G0
	aq = cP - 16
	m.G0 = aq
	bg = *(*int32)(unsafe.Add(a, _consts[13]))
	if bg == ap {
		goto ax
	}
	O = bg
ay:
	if O != 0 {
		goto az
	}
aA:
	as = O
f:
	m.StepsLeft = b - 1
	cS = Fn5596(m, as)
	a = m.M
	b = m.StepsLeft
	bi = cS
aB:
	cU = *(*int32)(unsafe.Add(a, uint32(bi+712)))
	m.G0 = aq + 16
	at = base.B2i32(cU == I)
	goto P
aC:
	cT = *(*int32)(unsafe.Add(a, uint32(O+328)))
	bi = cT
	goto aB
ax:
	m.StepsLeft = b - 1
	ar = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ar
	if ar == 0 {
		as = ap
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if bh == 0 {
		as = ap
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	O = cQ
	goto ay
az:
	cR = *(*int32)(unsafe.Add(a, _consts[39]))
	if cR == 0 {
		goto aC
	}
	goto aA
Q:
	bj = cV
	goto R
S:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(n == 3) != 0 {
		goto aD
	}
aE:
	dq = m.G1
	if dq == 0 {
		goto aF
	}
	goto T
aD:
	bk = 0
	cX = m.G1
	if cX == 2 {
		goto aG
	}
	au = 25190275
	P = bk
aH:
	c4 = m.G1
	if c4 == 2 {
		goto aI
	}
	bm = bk
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
aL:
	dd = m.G1
	bo = 0
	if base.B2i32(dd == bo)|base.B2i32(bm == bo) != 0 {
		goto aM
	}
aN:
	df = m.G1
	if df == 0 {
		goto aO
	}
aP:
	dp = m.G1
	if dp == 1 {
		Q = at
		R = g
		S = al
		T = am
		U = an
		V = ao
		W = I
		X = 3
		goto a
	}
	goto aE
aG:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	au = c2
	P = c3
	goto aH
aQ:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = au
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = P
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	goto aP
aI:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bm = da
	goto aJ
aK:
	dc = m.G0
	bn = dc - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = P
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5078(m, au, P)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5081(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ds
}
func Fn4923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = 27747804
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
	aI = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aI
	b8 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	b9 = Fn10795(m, b8)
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
	cr = Fn10950(m, R, ap, aN)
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
	cW = *(*int32)(unsafe.Add(a, _consts[38]))
	ar = cW
	goto az
aA:
	m.StepsLeft = b - 1
	cY = Fn3978(m, ar, U)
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
	dy = Fn7639(m, k, 7, 25170098, 3361)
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
	ba = 27747792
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
	bh = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bh
	aw = bh
	ax = av
	goto aW
aX:
	bj = 0
	m.StepsLeft = b - 1
	ea = Fn10861(m, aw, au, ab, bj)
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
	eq = Fn3998(m, c, ae)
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
	ev = Fn3998(m, c, ai)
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
	ez = Fn4983(m, am, bs, bs, c, c, E)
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
		P = 28506500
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
	bG = 28507996
a8:
	P = bG
	goto b
a6:
	P = 28506496
	goto b
a5:
	P = 28506492
	goto b
a7:
	bG = 28506428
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
	Fn5050(m, aE, 25356322, H)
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
func Fn4938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, av, aw, ax, ay, az, y, aA, aB, aC, aD, aE, c, d, r, af int32
	var s, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, z, ag, aO, ah, aP int32
	var aQ, A, aR, aS, ai, aj, X, g, h, aT, K, Y, Z, aU, ak, aV int32
	var aW, t, aX, al, aY, L, v, aZ, am, an, e, aa, i, j, a0, N int32
	var ab, ac, a1, a2, a3, ao, a4, ap, a5, u, ad, a6, a7, O, P, Q int32
	var R, a8, w, B, C, D, a9, ba, bb, S, T, U, V, bc, bd, W int32
	var be, bf, bg, x, E, F, G, H, bh, bi, bj, aq, ar, as, at, au int32
	var bk, bl, ae, bm, bn, bo, k, l, n, o, p, q, bp, bq, br, bs int32
	var bt, bu, I, bv, bw, bx int32
	J = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	d = l1
	r = J
	af = J
	s = J
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	f = J
i:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto j
	}
	z = base.B2i32(c == d)
k:
	if z != 0 {
		goto l
	}
	ag = 1
m:
	if ag == 0 {
		O = d
		P = r
		Q = z
		R = s
		goto b
	}
	aO = m.G1
	ah = 0
	if base.B2i32(aO == ah)|base.B2i32(f == ah) != 0 {
		goto n
	}
	A = z
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	X = r
	g = A
	h = s
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	Z = X
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	t = Z
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	e = d
	aa = t
	i = g
	j = h
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	ac = aa
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	ao = ac
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	ad = ao
G:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	O = e
	P = ad
	Q = i
	R = j
b:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	w = O
	B = P
	C = Q
	D = R
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	S = w
	T = B
	U = C
	V = D
e:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	W = c
O:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	x = W
	E = S
	F = T
	G = U
	H = V
d:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
	aq = x
	ar = E
	as = F
	at = G
	au = H
V:
	bk = m.G1
	if bk == 0 {
		goto W
	}
	ae = aq
X:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aA
	d = aE
	r = aB
	af = aC
	s = aD
	goto g
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	m.StepsLeft = b
	return 0
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	f = aL
	goto i
j:
	z = af
	goto k
l:
	ag = aM
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn7607(m, c, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		k = c
		l = d
		n = r
		o = z
		p = s
		q = 0
		goto a
	}
	A = aP
	goto o
p:
	if d == 0 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	if d&3 != 0 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aj = ai & -2
	X = aj
	g = aj
	h = ai
	goto q
r:
	K = X
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27747544 {
		t = K
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if Y != 0 {
		K = Y
		goto ab
	}
	Z = Y
	goto s
t:
	m.StepsLeft = b - 1
	Fn5090(m, g, 27747544)
	a = m.M
	b = m.StepsLeft
	ak = 1
	aV = m.G1
	if aV == ak {
		k = c
		l = d
		n = Z
		o = g
		p = h
		q = ak
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	al = d + 20
	if h&1 == 0 {
		goto ac
	}
	L = al
ad:
	if L == 0 {
		S = L
		T = t
		U = g
		V = h
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	if v == 10 {
		S = v
		T = t
		U = g
		V = h
		goto e
	}
	if c == 0 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	if c&3 != 0 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	e = v
	aa = an
	i = an
	j = am
	goto y
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	L = aY
	goto ad
z:
	N = aa
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27747544 {
		ao = N
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ab != 0 {
		N = ab
		goto ae
	}
	ac = ab
	goto A
B:
	m.StepsLeft = b - 1
	Fn5090(m, i, 27747544)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		k = c
		l = e
		n = ac
		o = i
		p = j
		q = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = c + 20
	if j&1 == 0 {
		goto af
	}
	u = ap
ag:
	if u == 0 {
		aq = c
		ar = e
		as = u
		at = i
		au = j
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	if e == 0 {
		O = e
		P = u
		Q = i
		R = j
		goto b
	}
	if e&3 != 0 {
		O = e
		P = u
		Q = i
		R = j
		goto b
	}
	ad = u
	goto G
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	u = a5
	goto ag
H:
	m.StepsLeft = b - 1
	Fn5620(m, c, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = c
		l = e
		n = ad
		o = i
		p = j
		q = 3
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return c
K:
	m.StepsLeft = b - 1
	Fn5091(m, w, 25212490)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = c
		l = w
		n = B
		o = C
		p = D
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	W = bd
	goto O
P:
	m.StepsLeft = b - 1
	Fn5050(m, W, 25212454, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = W
		l = S
		n = T
		o = U
		p = V
		q = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5091(m, x, 25212490)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		k = x
		l = E
		n = F
		o = G
		p = H
		q = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = bl
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5050(m, ae, 25212478, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		k = ae
		l = ar
		n = as
		o = at
		p = au
		q = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4957(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, av, aw, ax, ay, az, y, aA, aB, aC, aD, aE, c, d, r, af int32
	var s, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, z, ag, aO, ah, aP int32
	var aQ, A, aR, aS, ai, aj, X, g, h, aT, K, Y, Z, aU, ak, aV int32
	var aW, t, aX, al, aY, L, v, aZ, am, an, e, aa, i, j, a0, N int32
	var ab, ac, a1, a2, a3, ao, a4, ap, a5, u, ad, a6, a7, O, P, Q int32
	var R, a8, w, B, C, D, a9, ba, bb, S, T, U, V, bc, bd, W int32
	var be, bf, bg, x, E, F, G, H, bh, bi, bj, aq, ar, as, at, au int32
	var bk, bl, ae, bm, bn, bo, k, l, n, o, p, q, bp, bq, br, bs int32
	var bt, bu, I, bv, bw, bx int32
	J = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	d = l1
	r = J
	af = J
	s = J
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	f = J
i:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto j
	}
	z = base.B2i32(c == d)
k:
	if z != 0 {
		goto l
	}
	ag = 1
m:
	if ag == 0 {
		O = d
		P = r
		Q = z
		R = s
		goto b
	}
	aO = m.G1
	ah = 0
	if base.B2i32(aO == ah)|base.B2i32(f == ah) != 0 {
		goto n
	}
	A = z
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	X = r
	g = A
	h = s
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	Z = X
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	t = Z
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	e = d
	aa = t
	i = g
	j = h
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	ac = aa
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	ao = ac
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	ad = ao
G:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	O = e
	P = ad
	Q = i
	R = j
b:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	w = O
	B = P
	C = Q
	D = R
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	S = w
	T = B
	U = C
	V = D
e:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	W = c
O:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	x = W
	E = S
	F = T
	G = U
	H = V
d:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
	aq = x
	ar = E
	as = F
	at = G
	au = H
V:
	bk = m.G1
	if bk == 0 {
		goto W
	}
	ae = aq
X:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aA
	d = aE
	r = aB
	af = aC
	s = aD
	goto g
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	m.StepsLeft = b
	return 0
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	f = aL
	goto i
j:
	z = af
	goto k
l:
	ag = aM
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn7607(m, c, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		k = c
		l = d
		n = r
		o = z
		p = s
		q = 0
		goto a
	}
	A = aP
	goto o
p:
	if d == 0 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	if d&3 != 0 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aj = ai & -2
	X = aj
	g = aj
	h = ai
	goto q
r:
	K = X
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27748116 {
		t = K
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if Y != 0 {
		K = Y
		goto ab
	}
	Z = Y
	goto s
t:
	m.StepsLeft = b - 1
	Fn5090(m, g, 27748116)
	a = m.M
	b = m.StepsLeft
	ak = 1
	aV = m.G1
	if aV == ak {
		k = c
		l = d
		n = Z
		o = g
		p = h
		q = ak
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	al = d + 20
	if h&1 == 0 {
		goto ac
	}
	L = al
ad:
	if L == 0 {
		S = L
		T = t
		U = g
		V = h
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	if v == 10 {
		S = v
		T = t
		U = g
		V = h
		goto e
	}
	if c == 0 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	if c&3 != 0 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	e = v
	aa = an
	i = an
	j = am
	goto y
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	L = aY
	goto ad
z:
	N = aa
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27748116 {
		ao = N
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ab != 0 {
		N = ab
		goto ae
	}
	ac = ab
	goto A
B:
	m.StepsLeft = b - 1
	Fn5090(m, i, 27748116)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		k = c
		l = e
		n = ac
		o = i
		p = j
		q = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = c + 20
	if j&1 == 0 {
		goto af
	}
	u = ap
ag:
	if u == 0 {
		aq = c
		ar = e
		as = u
		at = i
		au = j
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	if e == 0 {
		O = e
		P = u
		Q = i
		R = j
		goto b
	}
	if e&3 != 0 {
		O = e
		P = u
		Q = i
		R = j
		goto b
	}
	ad = u
	goto G
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	u = a5
	goto ag
H:
	m.StepsLeft = b - 1
	Fn5620(m, c, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = c
		l = e
		n = ad
		o = i
		p = j
		q = 3
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return c
K:
	m.StepsLeft = b - 1
	Fn5091(m, w, 25185996)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = c
		l = w
		n = B
		o = C
		p = D
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	W = bd
	goto O
P:
	m.StepsLeft = b - 1
	Fn5050(m, W, 25185962, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = W
		l = S
		n = T
		o = U
		p = V
		q = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5091(m, x, 25185996)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		k = x
		l = E
		n = F
		o = G
		p = H
		q = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = bl
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5050(m, ae, 25185984, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		k = ae
		l = ar
		n = as
		o = at
		p = au
		q = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4966(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a6, a7, a8, a9, ba, t, bb, bc, bd, be, bf, c, ar, u, v int32
	var as, bg, bh, bi, bj, bk, bl, bm, d, bn, bo, at, o, n, bp, bq int32
	var au, av, U, D, p, br, E, V, W, bs, aw, bt, bu, ax, bv, ay int32
	var bw, bx, az, e, F, by, bz, bA, bB, bC, bD, aA, bE, bF, G, X int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, aB, bO, bP, aC, bQ, bR, bS, bT int32
	var bU, bV, bW, aD, bX, bY, bZ, aE, aF, b0, H, b1, b2, b3, aG, f int32
	var I, b4, b5, b6, Y, b7, Z, aH, aa, ab, ac, b8, J, b9, ca, cb int32
	var cc, cd, w, ce, cf, cg, ch, ci, ad, K, aI, ae, aJ, cj, ck, cl int32
	var cm, cn, co, cp, af, cq, aK, ag, ah, ai, cr, aL, cs, ct, q, cu int32
	var aM, cv, cw, aN, aj, cx, aO, cy, cz, aP, aQ, aR, cA, cB, cC, cD int32
	var cE, cF, x, cG, cH, cI, aS, cJ, l, cK, aT, ak, L, cL, al, y int32
	var cM, am, aU, cN, cO, an, aV, cP, cQ, ao, aW, cR, cS, aX, N, cT int32
	var ap, aY, O, cU, cV, cW, aZ, cX, cY, r, cZ, c0, c1, c2, c3, c4 int32
	var a0, c5, c6, P, aq, c7, c8, c9, da, db, dc, dd, de, a1, df, dg int32
	var a2, dh, di, dj, dk, dl, dm, dn, a3, do, dp, dq, a4, dr, Q, ds int32
	var dt, z, du, dv, dw, A, dx, a5, dy, dz, dA, B, R, S, T, dB int32
	var dC, dD, g, h, i, j, k, dE, dF, dG, dH, dI, dJ, C, dK, dL int32
	var dM int32
	_ = dy
	s = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	c = l0
	ar = s
	u = s
	v = s
	as = s
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	d = s
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	o = ar
	n = as
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	U = o
	D = u
	p = v
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	W = U
r:
	bs = m.G1
	aw = 0
	if base.B2i32(bs == aw)|base.B2i32(d == aw) != 0 {
		goto s
	}
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	ax = W
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	e = ax
	F = D
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	H = c
z:
	b1 = m.G1
	if b1 == 0 {
		goto A
	}
	f = H
	I = F
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	Y = p
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	ab = I
	ac = Y
F:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	l = ac
H:
	cK = m.G1
	if cK == 0 {
		goto I
	}
	O = ab
J:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	aZ = O
L:
	cX = m.G1
	if cX == 0 {
		goto M
	}
	r = aZ
N:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	Q = f
P:
	ds = m.G1
	if ds == 0 {
		goto Q
	}
	z = e
R:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	A = Q
T:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 7) != 0 {
		goto U
	}
V:
	dA = m.G1
	if dA == 0 {
		goto W
	}
	B = A
	R = z
	S = r
	T = l
b:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
Y:
	dD = m.G1
	if dD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 20
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	be = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bb
	ar = bf
	u = bc
	v = be
	as = bd
	goto j
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = k
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	m.StepsLeft = b
	return 0
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	d = bm
	goto l
m:
	bo = m.G0
	at = bo - 16
	m.G0 = at
	o = base.B2i32(c == 0)
	n = at
	goto n
o:
	if o != 0 {
		B = c
		R = o
		S = u
		T = v
		goto b
	}
	if c&3 != 0 {
		B = c
		R = o
		S = u
		T = v
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		R = o
		S = u
		T = v
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	U = av
	D = av
	p = au
	goto p
q:
	E = U
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27747312 {
		ax = E
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if V != 0 {
		E = V
		goto aa
	}
	W = V
	goto r
s:
	m.StepsLeft = b - 1
	Fn5090(m, D, 27747312)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		g = c
		h = W
		i = D
		j = p
		k = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ay = c + 20
	bw = *(*int32)(unsafe.Add(a, _consts[40]))
	if p&1 != 0 {
		goto ab
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bx
ac:
	e = az
	F = bw
	goto x
ab:
	az = ay
	goto ac
y:
	bz = m.G1
	if bz == 2 {
		goto ad
	}
	G = c
	X = F
ae:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto af
	}
	aB = 0
ag:
	if base.B2i32(bG == 0)|base.B2i32(aB == 0) != 0 {
		goto ah
	}
	aC = G
ai:
	bQ = m.G1
	if bQ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = 1
	b0 = m.G1
	if b0 == aF {
		g = c
		h = e
		i = F
		j = p
		k = aF
		goto a
	}
	H = aE
	goto z
ad:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	bF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	G = bE
	X = bF
	goto ae
ak:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	aE = 0
	goto c
af:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aB = bN
	goto ag
ah:
	m.StepsLeft = b - 1
	bO = Fn10656(m, G, X, 2)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ak
	}
	aC = bO
	goto ai
aj:
	aE = aC
	goto c
A:
	b2 = *(*int32)(unsafe.Add(a, _consts[41]))
	if H == 2 {
		goto al
	}
	aG = H
am:
	f = aG
	I = b2
	goto B
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = b3
	goto am
C:
	m.StepsLeft = b - 1
	b5 = Fn7612(m, f, I)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = f
		h = e
		i = I
		j = p
		k = 2
		goto a
	}
	Y = b5
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	Z = Y & -3
	if Z != 0 {
		goto an
	}
	aH = 25404223
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	if Z != 0 {
		goto ap
	}
	aa = 25404223
aq:
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	ab = aa
	ac = Z
	goto F
an:
	aH = 25367127
	goto ao
ap:
	aa = 25367213
	goto aq
G:
	J = 0
	b9 = m.G1
	if b9 == 2 {
		goto ar
	}
	ad = 25344756
	K = n
	aI = J
	ae = J
	aJ = J
as:
	cj = m.G1
	if cj == 2 {
		goto at
	}
	af = J
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	ah = aI
	ai = aJ
aw:
	cr = m.G1
	aL = 0
	if base.B2i32(cr == aL)|base.B2i32(af == aL) != 0 {
		goto ax
	}
	q = ah
ay:
	cu = m.G1
	if cu == 0 {
		goto az
	}
	aj = ae
aA:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(af == 1) != 0 {
		goto aB
	}
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		g = f
		h = e
		i = ab
		j = ac
		k = 3
		goto a
	}
	l = aS
	goto H
ar:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ad = ce
	K = ci
	aI = cf
	ae = cg
	aJ = ch
	goto as
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aR
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ai
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	aS = 0
	goto d
at:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	af = cp
	goto au
av:
	aK = m.G0
	ag = aK - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = K
	ah = aK
	ai = ag
	goto aw
ax:
	m.StepsLeft = b - 1
	cs = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aP = ah
		aQ = ae
		aR = 0
		goto e
	}
	q = cs
	goto ay
az:
	aM = q + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cv&32 != 0 {
		goto aE
	}
	aN = aM
aF:
	aj = aN
	goto aA
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cw
	goto aF
aB:
	m.StepsLeft = b - 1
	Fn9376(m, q, aj, ad, K)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cy = m.G1
	if cy == aO {
		aP = q
		aQ = aj
		aR = aO
		goto e
	}
	goto aC
aD:
	m.G0 = ai + 16
	aS = q
	goto d
I:
	aT = 4
	ak = *(*int32)(unsafe.Add(a, uint32(e+aT)))
	L = 0
	cL = m.G0
	al = cL - 16
	if 174 < uint32(ak) {
		goto aG
	}
	y = ak
aH:
	if y == 0 {
		ap = L
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(cM) <= uint32(y) {
		ap = L
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	aU = am + 20
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cN&1 == 0 {
		goto aI
	}
	an = aU
aJ:
	aV = int32(uint32(y) >> 9)
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(cP) <= uint32(aV) {
		N = L
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(cQ+aV<<2)))
	if ao == 0 {
		N = L
		goto g
	}
	aW = ao + 20
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cR&1 == 0 {
		goto aK
	}
	aX = aW
aL:
	N = aX + y&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = al + 12
	if N == 0 {
		goto aM
	}
	cT = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ap = cT
f:
	aY = ap
aN:
	O = aY
	goto J
aG:
	y = int32(uint32(ak) >> (uint(aT) % 32))
	goto aH
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(aU)))
	an = cO
	goto aJ
aK:
	cS = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cS
	goto aL
aM:
	aY = 0
	goto aN
K:
	m.StepsLeft = b - 1
	cV = Fn9621(m, l, O)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		g = f
		h = e
		i = O
		j = l
		k = 4
		goto a
	}
	aZ = cV
	goto L
M:
	cY = *(*int32)(unsafe.Add(a, _consts[42]))
	r = cY
	goto N
O:
	c0 = m.G1
	if c0 == 2 {
		goto aO
	}
	P = f
	aq = r
aP:
	c7 = m.G1
	c8 = m.G1
	if c8 == 2 {
		goto aQ
	}
	a1 = 0
aR:
	if base.B2i32(c7 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aS
	}
	a2 = P
aT:
	dh = m.G1
	if dh == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		g = f
		h = e
		i = r
		j = l
		k = 5
		goto a
	}
	Q = a4
	goto P
aO:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	P = c5
	aq = c6
	goto aP
aV:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = P
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aq
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	a4 = 0
	goto h
aQ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a1 = de
	goto aR
aS:
	m.StepsLeft = b - 1
	df = Fn10656(m, P, aq, 2)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aV
	}
	a2 = df
	goto aT
aU:
	a4 = a2
	goto h
Q:
	dt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = dt
	goto R
S:
	m.StepsLeft = b - 1
	dv = Fn4997(m, Q, l, z)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = Q
		h = z
		i = r
		j = l
		k = 6
		goto a
	}
	A = dv
	goto T
U:
	a5 = 1
	m.StepsLeft = b - 1
	dy = Fn9532(m, A, 25367127, a5)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == a5 {
		g = A
		h = z
		i = r
		j = l
		k = 7
		goto a
	}
	goto V
W:
	m.G0 = n + 16
	m.StepsLeft = b
	return A
X:
	m.StepsLeft = b - 1
	Fn5091(m, B, 25212547)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = B
		h = R
		i = S
		j = T
		k = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5405(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cf, cg, ch, ci, cj, F, ck, cl, cm, cn, c, aV, aW, aX, co int32
	var cp, cq, cr, cs, ct, cu, d, cv, ag, aY, aZ, cw, cx, a0, G, l int32
	var ah, cy, a1, a2, cz, cA, ai, cB, H, cC, cD, I, cE, t, cF, n int32
	var cG, cH, cI, cJ, cK, J, cL, cM, cN, cO, o, a3, a4, a5, cP, cQ int32
	var cR, cS, cT, cU, cV, a6, cW, cX, aj, K, cY, cZ, a7, a8, a9, ba int32
	var L, ak, al, bb, c0, N, c1, c2, bc, u, O, c3, bd, c4, be, c5 int32
	var c6, am, c7, bf, c8, c9, da, bg, an, db, dc, dd, de, df, dg, dh int32
	var P, di, dj, dk, bh, bi, dl, p, dm, dn, bj, bk, do, bl, dp, dq int32
	var dr, ds, dt, bm, du, dv, v, bn, dw, dx, dy, dz, dA, dB, dC, bo int32
	var dD, dE, ao, dF, bp, dG, dH, bq, dI, dJ, dK, dL, dM, dN, dO, br int32
	var dP, dQ, dR, bs, dS, e, dT, Q, dU, bt, dV, ap, aq, dW, dX, w int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, R, d6, d7, d8, d9, ea, eb, ec int32
	var ed, bu, ee, ef, eg, eh, ei, ej, ek, bv, el, em, en, eo, ep, bw int32
	var eq, bx, ar, by, er, es, bz, as, x, et, eu, S, ev, ew, bA, at int32
	var bB, ex, ey, T, ez, U, eA, eB, eC, eD, eE, V, eF, eG, eH, eI int32
	var k, q, y, bC, eJ, eK, eL, eM, eN, eO, eP, au, eQ, r, eR, eS int32
	var bD, bE, bF, W, X, eT, av, bG, eU, bH, eV, eW, eX, bI, eY, bJ int32
	var Y, Z, eZ, e0, aw, e1, bK, e2, e3, bL, bM, bN, bO, e4, e5, e6 int32
	var e7, e8, e9, aa, fa, fb, fc, bP, fd, ax, fe, bQ, ff, fg, z, fh int32
	var fi, ab, fj, fk, fl, ay, fm, az, fn, f, fo, fp, fq, fr, fs, A int32
	var ft, fu, fv, fw, fx, aA, aB, bR, bS, bT, fy, fz, fA, fB, fC, fD int32
	var fE, aC, fF, fG, bU, aD, aE, fH, bV, bW, bX, bY, s, aF, aG, aH int32
	var bZ, fI, b0, fJ, aI, b1, ac, aJ, aK, B, aL, fK, b2, b3, fL, fM int32
	var ad, fN, C, fO, b4, fP, b5, fQ, b6, b7, fR, fS, fT, fU, fV, fW int32
	var D, fX, fY, fZ, b8, f0, aM, f1, b9, ca, aN, f2, f3, aO, f4, f5 int32
	var f6, f7, f8, f9, aP, ga, gb, gc, ae, aQ, aR, gd, ge, gf, gg, gh int32
	var gi, gj, aS, gk, cb, gl, gm, aT, gn, cc, gp, gq, cd, ce, gr, gs int32
	var gt, gu, gv, gw, aU, gx, gy, gz, gA, gB, g, h, i, j, gC, gD int32
	var gE, gF, gG, gH, af, gI, gJ, gK int32
	E = 0
	cf = m.G1
	if cf == 2 {
		goto n
	}
	c = l0
	aV = E
	aW = E
	aX = E
o:
	co = m.G1
	if co == 2 {
		goto p
	}
	d = E
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	G = aV
	l = aW
	ah = aX
s:
	cy = m.G1
	a1 = 0
	if base.B2i32(cy == a1)|base.B2i32(d == a1) != 0 {
		goto t
	}
	ai = G
u:
	cB = m.G1
	if cB != 0 {
		goto v
	}
	H = base.B2i32(ai < 0)
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	I = H
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	t = I
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	p = l
C:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto D
	}
	bj = base.B2i32(p == 2)
E:
	if bj != 0 {
		goto F
	}
	bk = 1
G:
	if bk != 0 {
		goto H
	}
	ar = t
	by = p
I:
	er = m.G1
	if er == 0 {
		goto J
	}
	bz = ar
K:
	as = bz
	x = by
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	S = as
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	T = S
P:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	ax = T
R:
	fe = m.G1
	if fe == 0 {
		goto S
	}
T:
	bQ = ax
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	z = bQ
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	ab = c
Y:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	ay = ab
aa:
	fm = m.G1
	if fm == 0 {
		goto ab
	}
	az = ay
ac:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
	aM = az
ae:
	f1 = m.G1
	if f1 == 0 {
		goto af
	}
	b9 = aM
	ca = z
	aN = x
ag:
	f2 = m.G1
	if f2 == 0 {
		goto ah
	}
	aO = b9
ai:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = ck
	aV = cn
	aW = cl
	aX = cm
	goto o
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = j
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(af))) = g
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ah
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	m.StepsLeft = b
	return 0
p:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	d = cu
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = ag + 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	cw = base.B2i32(aZ&32 == 0)
	if aZ&32 == 0 {
		goto am
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = cx
an:
	G = a0
	l = ag
	ah = cw
	goto s
am:
	a0 = aY
	goto an
t:
	a2 = 0
	m.StepsLeft = b - 1
	cz = Fn10165(m, 2653, G, -1, a2, 4)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		g = c
		h = G
		i = l
		j = a2
		goto a
	}
	ai = cz
	goto u
v:
	H = ai
	goto w
x:
	if H != 0 {
		b9 = c
		ca = H
		aN = l
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	cD = *(*int32)(unsafe.Add(a, _consts[43]))
	I = cD
	goto y
z:
	if I != 0 {
		as = I
		x = l
		goto L
	}
	t = 2
	goto A
B:
	n = 0
	cG = m.G1
	if cG == 2 {
		goto ao
	}
	o = 28472464
	a3 = n
	a4 = n
	a5 = n
ap:
	cP = m.G1
	if cP == 2 {
		goto aq
	}
	a6 = n
ar:
	cW = m.G1
	if cW == 0 {
		goto as
	}
	ba = n
	L = a3
	ak = a4
	al = a5
	bb = n
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
	u = L
	O = al
av:
	c3 = m.G1
	if u != 0 {
		goto aw
	}
	bd = 1
ax:
	if bd != 0 {
		goto ay
	}
	bf = u
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	bg = bf
aB:
	an = bg
e:
	db = m.G1
	if db == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dl = m.G1
	if dl == bi {
		g = c
		h = t
		i = l
		j = bi
		goto a
	}
	p = bh
	goto C
ao:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = cL
	a3 = cN
	a4 = cO
	a5 = cM
	goto ap
aD:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ak
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bh = 0
	goto f
aq:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = cV
	goto ar
as:
	cX = m.G0
	aj = cX - 16
	m.G0 = aj
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = K
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	cZ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	a7 = 2
	a8 = cY + cZ<<(uint(a7)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	ba = a8
	L = a7
	ak = aj
	al = a9
	bb = base.B2i32(uint32(a8) <= uint32(a9))
	goto at
au:
	if bb == 0 {
		goto aE
	}
aF:
	if o == 0 {
		an = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	an = L
	goto e
aG:
	u = base.B2i32(o == 0)
	O = N
	goto av
aE:
	N = al
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(N+16)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if c2&128 == 0 {
		goto aG
	}
	bc = N + 28
	if uint32(bc) < uint32(ba) {
		N = bc
		goto aH
	}
	goto aF
aw:
	bd = c3
	goto ax
ay:
	c4 = m.G1
	be = 0
	if base.B2i32(c4 == be)|base.B2i32(a6 == be) != 0 {
		goto aI
	}
	am = u
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
aL:
	bf = am
	goto az
aI:
	m.StepsLeft = b - 1
	c5 = Fn11390(m, O)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aD
	}
	am = c5
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	goto aL
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	da = Fn7123(m, c9)
	a = m.M
	b = m.StepsLeft
	bg = da
	goto aB
aC:
	m.G0 = ak + 16
	bh = an
	goto f
D:
	bj = ah
	goto E
F:
	bk = dm
	goto G
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 2) != 0 {
		goto aM
	}
	e = t
aN:
	dT = m.G1
	if dT != 0 {
		goto aO
	}
	Q = base.B2i32(e == 0)
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	aq = Q
aR:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 3) != 0 {
		goto aS
	}
aT:
	w = aq
c:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 4) != 0 {
		goto aU
	}
	bx = w
aV:
	ar = e
	by = bx
	goto I
aM:
	bl = 0
	dp = m.G1
	if dp == 2 {
		goto aW
	}
	v = p
	bn = bl
aX:
	dw = m.G1
	if dw == 2 {
		goto aY
	}
	bo = bl
aZ:
	dD = m.G1
	if dD == 0 {
		goto a0
	}
	ao = bn
a1:
	dF = m.G1
	bp = 0
	if base.B2i32(dF == bp)|base.B2i32(bo == bp) != 0 {
		goto a2
	}
	bq = v
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dS = m.G1
	if dS == 1 {
		g = c
		h = t
		i = p
		j = 2
		goto a
	}
	e = bs
	goto aN
aW:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bm)))
	dv = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	v = du
	bn = dv
	goto aX
a5:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(br))) = v
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ao
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	bs = 0
	goto g
aY:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bo = dC
	goto aZ
a0:
	m.StepsLeft = b - 1
	dE = Fn7593(m, v)
	a = m.M
	b = m.StepsLeft
	ao = dE
	goto a1
a2:
	m.StepsLeft = b - 1
	dG = Fn9524(m, ao, v)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto a5
	}
	bq = dG
	goto a3
a4:
	bs = bq
	goto g
aO:
	Q = p
	goto aP
aQ:
	if Q != 0 {
		w = Q
		goto c
	}
	bt = e & 3
	if bt != 0 {
		w = bt
		goto c
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ap = dV & 8
	if ap != 0 {
		w = ap
		goto c
	}
	aq = ap
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10574(m, e)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		g = c
		h = e
		i = aq
		j = 3
		goto a
	}
	goto aT
aU:
	dZ = m.G1
	if dZ == 2 {
		goto a6
	}
	R = e
a7:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto a8
	}
	bu = 0
a9:
	if base.B2i32(d6 == 0)|base.B2i32(bu == 0) != 0 {
		goto ba
	}
bb:
	ef = m.G1
	if ef == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		g = c
		h = e
		i = w
		j = 4
		goto a
	}
	bx = bw
	goto aV
a6:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	R = d5
	goto a7
bd:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bv
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = R
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bv
	bw = 0
	goto h
a8:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bu = ed
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn8330(m, R)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bd
	}
	goto bb
bc:
	bw = R
	goto h
J:
	*(*int32)(unsafe.Add(a, _consts[44])) = ar
	es = *(*int32)(unsafe.Add(a, _consts[43]))
	bz = es
	goto K
M:
	*(*int32)(unsafe.Add(a, _consts[43])) = as + 1
	eu = *(*int32)(unsafe.Add(a, _consts[45]))
	S = eu
	goto N
O:
	if S != 0 {
		bQ = S
		goto U
	}
	ew = m.G0
	bA = 16
	at = ew - bA
	m.G0 = at
	m.StepsLeft = b - 1
	bB = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bB
	ex = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+8)))
	m.G0 = at + bA
	T = ey
	goto P
Q:
	U = 0
	eA = m.G1
	if eA == 2 {
		goto be
	}
	k = T
	q = 27870608
	y = U
	bC = U
bf:
	eJ = m.G1
	if eJ == 2 {
		goto bg
	}
	au = U
bh:
	eQ = m.G1
	if eQ != 0 {
		goto bi
	}
	r = base.B2i32(k == 0)
bj:
	eR = m.G1
	if eR == 0 {
		goto bk
	}
	bF = U
	W = y
	X = r
bl:
	eT = m.G1
	if eT == 0 {
		goto bm
	}
bn:
	eU = m.G1
	bH = 0
	if base.B2i32(eU == bH)|base.B2i32(au == bH) != 0 {
		goto bo
	}
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
br:
	eX = m.G1
	if eX == 0 {
		goto bs
	}
	Y = W
	Z = X
d:
	eZ = m.G1
	if eZ == 0 {
		goto bt
	}
	aw = q
bu:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(au == 1) != 0 {
		goto bv
	}
bw:
	e3 = m.G1
	if e3 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fd = m.G1
	if fd == 1 {
		g = c
		h = T
		i = x
		j = 5
		goto a
	}
	ax = bP
	goto R
be:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	eG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	k = eF
	q = eG
	y = eI
	bC = eH
	goto bf
j:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bO
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bM
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bP = 0
	goto i
bg:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	au = eP
	goto bh
bi:
	r = bC
	goto bj
bk:
	if r != 0 {
		Y = y
		Z = r
		goto d
	}
	if k&3 != 0 {
		Y = y
		Z = r
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if eS&31 != 12 {
		Y = y
		Z = r
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k+16)))
	bE = bD & -2
	bF = bE
	W = bD
	X = bE
	goto bl
bm:
	av = bF
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == av {
		goto br
	}
	bG = *(*int32)(unsafe.Add(a, uint32(av+52)))
	if bG != 0 {
		av = bG
		goto by
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5090(m, X, q)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bL = q
		bM = W
		bN = X
		bO = 0
		goto j
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	bI = k + 20
	if W&1 != 0 {
		goto bz
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = eY
bA:
	bP = bJ
	goto i
bz:
	bJ = bI
	goto bA
bt:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = e0
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5091(m, k, aw)
	a = m.M
	b = m.StepsLeft
	bK = 1
	e2 = m.G1
	if e2 == bK {
		bL = aw
		bM = Y
		bN = Z
		bO = bK
		goto j
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[45])) = ax
	goto T
V:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	z = base.B2i32(fg != 1)
	goto W
X:
	if z != 0 {
		az = c
		goto ac
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = fi
	goto Y
Z:
	m.StepsLeft = b - 1
	fk = Fn11047(m, ab)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = ab
		h = z
		i = x
		j = 6
		goto a
	}
	ay = fk
	goto aa
ab:
	m.StepsLeft = b
	return ay
ad:
	f = 0
	fo = m.G1
	if fo == 2 {
		goto bB
	}
	aA = f
	aB = f
	bR = f
	bS = f
	bT = f
bC:
	fy = m.G1
	if fy == 2 {
		goto bD
	}
	aC = f
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
	bY = f
	s = bR
	aF = bS
	aG = f
	aH = bT
	bZ = f
bG:
	fI = m.G1
	if fI == 0 {
		goto bH
	}
	aL = s
bI:
	fK = m.G1
	b2 = 0
	if base.B2i32(fK == b2)|base.B2i32(aC == b2) != 0 {
		goto bJ
	}
bK:
	fM = m.G1
	if fM == 0 {
		goto bL
	}
	ad = aL
bM:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aC == 1) != 0 {
		goto bN
	}
	b5 = ad
bO:
	fQ = m.G1
	if fQ == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f0 = m.G1
	if f0 == 1 {
		g = az
		h = z
		i = x
		j = 7
		goto a
	}
	aM = b8
	goto ae
bB:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 20
	fs = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	fu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aA = ft
	aB = fu
	bR = fv
	bS = fx
	bT = fw
	goto bC
l:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = b7
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aF
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 20
	b8 = 0
	goto k
bD:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aC = fE
	goto bE
bF:
	fG = m.G0
	bU = 16
	aD = fG - bU
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	fH = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(fH+bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = bW & 2147418113
	bY = base.B2i32(bX == 858980353)
	s = bV
	aF = aE
	aG = bX
	aH = aD
	bZ = bW
	goto bG
bH:
	if bY != 0 {
		B = s
		goto b
	}
	if aG == 1145307137 {
		B = s
		goto b
	}
	if bZ&2 == 0 {
		goto bQ
	}
	ac = s
	aJ = aG
bR:
	if aJ == 858980353 {
		B = ac
		goto b
	}
	if aJ == 1145307137 {
		B = ac
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ac-4)))
	if aK != 0 {
		ad = aK
		goto bM
	}
	B = aK
b:
	aL = B
	goto bI
bQ:
	b0 = s
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b0-4)))
	aI = fJ & -4
	b1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b1&2 == 0 {
		b0 = aI
		goto bS
	}
	ac = aI
	aJ = b1 & 2147418113
	goto bR
bJ:
	b3 = 0
	m.StepsLeft = b - 1
	Fn10835(m, 25235191, 2, b3)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		b6 = aL
		b7 = b3
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	C = 0
	m.StepsLeft = b - 1
	fO = Fn11046(m, aF, ad, aA, aB, C, C, C, C, C)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fP = m.G1
	if fP == b4 {
		b6 = ad
		b7 = b4
		goto l
	}
	b5 = fO
	goto bO
bP:
	m.G0 = aH + 16
	b8 = b5
	goto k
af:
	m.StepsLeft = b
	return aM
ah:
	f3 = *(*int32)(unsafe.Add(a, _consts[46]))
	aO = f3
	goto ai
aj:
	f5 = m.G1
	if f5 == 2 {
		goto bT
	}
	ae = 25340607
	aQ = aO
	aR = aN
bU:
	gd = m.G1
	if gd == 2 {
		goto bV
	}
	aS = 0
bW:
	gk = m.G1
	cb = 0
	if base.B2i32(gk == cb)|base.B2i32(aS == cb) != 0 {
		goto bX
	}
	aT = ae
bY:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aS == 1) != 0 {
		goto bZ
	}
b0:
	gq = m.G1
	if gq == 0 {
		goto b1
	}
b2:
	gA = m.G1
	if gA == 1 {
		g = aO
		h = ca
		i = aN
		j = 8
		goto a
	}
	goto ak
bT:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aP)))
	gb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ae = ga
	aQ = gb
	aR = gc
	goto bU
m:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ce
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cd
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	goto b2
bV:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	aS = gj
	goto bW
bX:
	m.StepsLeft = b - 1
	gl = Fn5186(m, ae, aQ, aR)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		cd = ae
		ce = 0
		goto m
	}
	aT = gl
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5224(m, aT)
	a = m.M
	b = m.StepsLeft
	cc = 1
	gp = m.G1
	if gp == cc {
		cd = aT
		ce = cc
		goto m
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bd, be, bf, bg, bh, f, bi, bj, bk, bl, bm, bn, bo, bp, y int32
	var d, c, h, as, O, P, Q, bq, br, bs, bt, bu, bv, bw, i, bx int32
	var by, at, e, bz, au, av, bA, bB, bC, bD, bE, aw, bF, bG, z, ax int32
	var bH, R, bI, bJ, bK, bL, bM, bN, bO, bP, ay, bQ, bR, S, bS, az int32
	var bT, bU, T, bV, bW, bX, bY, bZ, b0, aA, b1, b2, b3, aB, b4, v int32
	var b5, b6, aC, aD, aE, aF, b7, b8, U, A, b9, aG, ca, V, aH, W int32
	var j, B, k, cb, C, cc, aI, aJ, aK, X, cd, ce, aL, cf, D, cg int32
	var aM, w, ch, aN, ci, cj, x, Y, Z, aO, ck, aP, aQ, aR, aS, E int32
	var aT, cl, aU, cm, aV, aW, cn, aa, aX, aY, F, aZ, G, co, a0, cp int32
	var cq, a1, H, I, J, cr, cs, ct, ab, cu, ac, ad, ae, af, ag, cv int32
	var a2, cw, cx, cy, cz, cA, cB, cC, a3, cD, cE, cF, cG, cH, cI, cJ int32
	var a4, cK, cL, ah, cM, a5, a6, cN, cO, cP, cQ, cR, cS, cT, a7, cU int32
	var cV, cW, cX, cY, cZ, c0, a8, ai, K, aj, ak, c1, c2, L, c3, c4 int32
	var c5, al, c6, c7, c8, c9, da, db, am, dc, dd, de, N, an, ao, df int32
	var dg, dh, di, dj, dk, dl, ap, dm, a9, dn, do, aq, dp, ba, dq, dr int32
	var bb, bc, ds, dt, du, dv, dw, dx, ar, dy, dz, dA, dB, dC, l, n int32
	var o, p, q, r, s, t, dD, dE, dF, dG, dH, dI, g, dJ, dK, dL int32
	u = 0
	bd = m.G1
	if bd == 2 {
		goto g
	}
	y = l0
	d = l1
	c = l2
	h = l3
	as = u
	O = u
	P = u
	Q = u
h:
	bq = m.G1
	if bq == 2 {
		goto i
	}
	i = u
j:
	bx = m.G1
	if bx == 0 {
		goto k
	}
	e = as
l:
	bz = m.G1
	au = 0
	if base.B2i32(bz == au)|base.B2i32(i == au) != 0 {
		goto m
	}
	v = O
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	W = y
	j = v
	B = P
	k = Q
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	C = W
r:
	cc = m.G1
	if cc == 0 {
		goto s
	}
	X = C
t:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	D = X
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	w = D
b:
	ch = m.G1
	if ch == 0 {
		goto x
	}
	aP = w
	aQ = c
	aR = B
y:
	aS = aP
	E = aQ
	aT = aR
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	aX = aS
	aY = E
B:
	F = aX
	aZ = aY
	G = aT
C:
	co = m.G1
	if co == 0 {
		goto D
	}
	H = d
	I = aZ
	J = h
E:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	ab = I
G:
	cu = m.G1
	if cu == 0 {
		goto H
	}
	ac = F
	ad = H
	ae = ab
	af = J
	ag = G
I:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	a8 = ac
	ai = ad
	K = ae
	aj = af
	ak = ag
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	L = a8
O:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	al = ai
Q:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	dC = m.G1
	if dC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 32
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = bi
	d = bp
	c = bj
	h = bk
	as = bl
	O = bm
	P = bn
	Q = bo
	goto h
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = t
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 32
	m.StepsLeft = b
	return 0
i:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto j
k:
	by = m.G0
	at = by - 32
	m.G0 = at
	e = at
	goto l
m:
	av = 0
	bA = m.G1
	if bA == 2 {
		goto U
	}
	z = d
	ax = av
V:
	bH = m.G1
	if bH != 0 {
		goto W
	}
	R = 0
X:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	ay = av
Z:
	if base.B2i32(bI == 0)|base.B2i32(ay == 0) != 0 {
		goto aa
	}
	S = z
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		l = y
		n = d
		o = c
		p = h
		q = O
		r = P
		s = Q
		t = 0
		goto a
	}
	v = aB
	goto n
ad:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = R
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	aB = 0
	goto c
U:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	bG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	z = bF
	ax = bG
	goto V
W:
	R = ax
	goto X
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ay = bP
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn4575(m, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ad
	}
	S = bQ
	goto ab
ac:
	if S < 0 {
		T = R
		goto d
	}
	az = S & 16777215
	bT = *(*int32)(unsafe.Add(a, _consts[21]))
	if bT <= az {
		T = 0
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(az<<4)+uint32(_consts[22])))
	T = bU
d:
	aB = T
	goto c
o:
	if v == 0 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v+68)))
	aC = b6 & 16777215
af:
	if aC == 2 {
		goto ag
	}
	A = v
ah:
	if A == 0 {
		goto ai
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(A+68)))
	aG = b9 & 16777215
aj:
	if aG == 2 {
		goto ak
	}
	V = A
al:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2664
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aH
	W = aH
	j = V
	B = -2
	k = base.B2i32(c == 2)
	goto p
ae:
	aC = 0
	goto af
ag:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[47]))
	if aE < aD {
		U = aD
		goto e
	}
	aF = aE & 16777215
	b7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if b7 <= aF {
		U = 0
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[22])))
	U = b8
e:
	A = U
	goto ah
ai:
	aG = 0
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, _consts[20]))
	V = ca
	goto al
q:
	if k != 0 {
		F = W
		aZ = c
		G = B
		goto C
	}
	C = base.B2i32(c == 0)
	goto r
s:
	if C != 0 {
		w = C
		goto b
	}
	aI = c & 3
	if aI != 0 {
		w = aI
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = base.B2i32(aJ&31 != 5)
	if aJ&31 != 5 {
		w = aK
		goto b
	}
	X = aK
	goto t
u:
	m.StepsLeft = b - 1
	ce = Fn4612(m, d, c)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cf = m.G1
	if cf == aL {
		l = X
		n = d
		o = c
		p = h
		q = j
		r = B
		s = k
		t = aL
		goto a
	}
	D = ce
	goto v
w:
	aM = base.B2i32(D == 0)
	if D == 0 {
		w = aM
		goto b
	}
	aS = aM
	E = c
	aT = -2
	goto z
x:
	aN = c + 20
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if ci&1 == 0 {
		goto am
	}
	x = aN
an:
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y == 0 {
		ac = x
		ad = d
		ae = c
		af = h
		ag = Y
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		a8 = x
		ai = d
		K = c
		aj = h
		ak = Z
		goto M
	}
	aO = x + 4
	ck = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = aO
	aQ = ck
	aR = Z
	goto y
am:
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = cj
	goto an
A:
	aU = E + 16
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	aV = 0
	aW = base.B2i32(cm&32 == aV)
	if aW == aV {
		goto ao
	}
	aa = aU
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	aX = aa
	aY = aW
	goto B
ao:
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	aa = cn
	goto ap
D:
	a0 = d + 16
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cp&32 != 0 {
		goto aq
	}
	a1 = a0
ar:
	H = h | -2147483648
	I = a1
	J = e + 8
	goto E
aq:
	cq = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cq
	goto ar
F:
	m.StepsLeft = b - 1
	cs = Fn5323(m, I, G, F, H, 27748996, J, j)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		l = F
		n = H
		o = I
		p = J
		q = j
		r = G
		s = k
		t = 2
		goto a
	}
	ab = cs
	goto G
H:
	m.G0 = e + 32
	m.StepsLeft = b
	return ab
J:
	a2 = 0
	cw = m.G1
	if cw == 2 {
		goto as
	}
	a3 = a2
at:
	cD = m.G1
	if cD == 2 {
		goto au
	}
	a4 = a2
av:
	cK = m.G1
	if cK == 0 {
		goto aw
	}
	ah = a3
ax:
	cM = m.G1
	a5 = 0
	if base.B2i32(cM == a5)|base.B2i32(a4 == a5) != 0 {
		goto ay
	}
az:
	cO = m.G1
	if cO == 0 {
		goto aA
	}
aB:
	cZ = m.G1
	if cZ == 1 {
		l = ac
		n = ad
		o = ae
		p = af
		q = j
		r = ag
		s = k
		t = 3
		goto a
	}
	goto K
as:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a3 = cC
	goto at
aC:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a6
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + a7
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ah
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + a7
	goto aB
au:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a4 = cJ
	goto av
aw:
	cL = *(*int32)(unsafe.Add(a, _consts[48]))
	ah = cL
	goto ax
ay:
	a6 = 0
	m.StepsLeft = b - 1
	Fn5050(m, ah, 25167197, a6)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c2 = *(*int32)(unsafe.Add(a, _consts[46]))
	L = c2
	goto O
P:
	m.StepsLeft = b - 1
	c4 = Fn5338(m, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		l = L
		n = ai
		o = K
		p = aj
		q = j
		r = ak
		s = k
		t = 4
		goto a
	}
	al = c4
	goto Q
R:
	c7 = m.G1
	if c7 == 2 {
		goto aD
	}
	N = 25299806
	an = L
	ao = al
aE:
	df = m.G1
	if df == 2 {
		goto aF
	}
	ap = 0
aG:
	dm = m.G1
	a9 = 0
	if base.B2i32(dm == a9)|base.B2i32(ap == a9) != 0 {
		goto aH
	}
	aq = N
aI:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ap == 1) != 0 {
		goto aJ
	}
aK:
	dr = m.G1
	if dr == 0 {
		goto aL
	}
aM:
	dB = m.G1
	if dB == 1 {
		l = L
		n = al
		o = K
		p = aj
		q = j
		r = ak
		s = k
		t = 5
		goto a
	}
	goto S
aD:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	dd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	de = *(*int32)(unsafe.Add(a, uint32(am)+8))
	N = dc
	an = dd
	ao = de
	goto aE
f:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bc
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	goto aM
aF:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ap = dl
	goto aG
aH:
	m.StepsLeft = b - 1
	dn = Fn5186(m, N, an, ao)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bb = N
		bc = 0
		goto f
	}
	aq = dn
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5224(m, aq)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dq = m.G1
	if dq == ba {
		bb = aq
		bc = ba
		goto f
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5639(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bA = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[49]))
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	if ax != 0 {
		Q = ax
		goto g
	}
	m.StepsLeft = b - 1
	ay = Fn11107(m)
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
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	if aF != 0 {
		ab = aF
		goto h
	}
	m.StepsLeft = b - 1
	aG = Fn11107(m)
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
	Fn11451(m, ac, S, ad, ad, P)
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
	ci = Fn9397(m, U, e, r)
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
	cE = *(*int32)(unsafe.Add(a, _consts[38]))
	Y = cE
	A = aR
	goto at
aB:
	aR = int32(uint32(aQ)>>15) & 127
	goto aC
au:
	m.StepsLeft = b - 1
	cG = Fn3978(m, Y, A)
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
	Fn3982(m, h, 0, A, ah, h)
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
	cZ = Fn5640(m, j)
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
	Fn5620(m, f, i)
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
	da = Fn9400(m, J, j, f)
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
	de = *(*int32)(unsafe.Add(a, _consts[13]))
	if de != 0 {
		C = J
		D = f
		E = i
		F = B
		G = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn10066(m, n, a0)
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
	Fn10048(m, n+40)
	a = m.M
	b = m.StepsLeft
	goto aI
V:
	m.G0 = d + 16
	m.StepsLeft = b
	return
X:
	m.StepsLeft = b - 1
	dm = Fn5794(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	goto Y
Z:
	do = m.G1
	if do == 2 {
		goto aJ
	}
	am = 25206592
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
	Fn5078(m, am, Z)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5081(m)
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
func Fn5767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, at, au, av, aw, ax, q, ay, az, aA, aB, e, r, c, S, aC int32
	var aD, aE, aF, aG, aH, aI, i, aJ, T, aK, aL, z, aM, aN, j, aO int32
	var aP, aQ, U, aR, A, B, V, f, g, d, W, C, aS, X, D, aT int32
	var aU, aV, aW, aX, Y, aY, aZ, Z, aa, a0, a1, E, a2, h, a3, ab int32
	var a4, a5, a6, F, a7, s, a8, a9, ba, bb, bc, t, bd, be, bf, bg int32
	var ac, ad, ae, af, bh, bi, bj, bk, bl, bm, bn, ag, bo, bp, G, H int32
	var ah, I, ai, bq, u, br, J, bs, bt, K, L, bu, aj, N, k, l int32
	var bv, ak, al, bw, am, bx, an, v, w, by, ao, bz, ap, bA, bB, bC int32
	var bD, aq, ar, bE, bF, bG, bH, bI, bJ, bK, bL, x, bM, bN, bO, bP int32
	var bQ, bR, O, bS, P, bT, bU, bV, bW, bX, Q, bY, as, bZ, b0, b1 int32
	var n, o, p, b2, b3, b4, b5, b6, b7, y, b8, b9, ca int32
	R = 0
	at = m.G1
	if at == 2 {
		goto i
	}
	e = l0
	r = l1
	c = l4
	S = R
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	i = R
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	d = r
	W = l2
	C = S
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
p:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(i == Z) != 0 {
		goto q
	}
	E = d
r:
	a2 = m.G1
	if a2 == 0 {
		F = E
		goto s
	}
	h = E
d:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	F = h
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	O = F
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	as = c
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
a:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
i:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = ay
	r = az
	c = aA
	S = aB
	goto j
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	m.StepsLeft = b
	return
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	i = aI
	goto l
m:
	T = e + 12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if r|c != 0 {
		goto G
	}
H:
	if c != 0 {
		goto I
	}
	if r != 0 {
		goto J
	}
	A = 41984
K:
	if l2 != 0 {
		goto L
	}
	B = A & 74752
M:
	if l3 != 0 {
		goto N
	}
	V = B & 99328
O:
	f = V
	g = l5
b:
	d = f
	W = base.B2i32(g == 0)
	C = aK
	goto n
G:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aL)
	goto H
I:
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	if aM != 0 {
		goto P
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if aN != 1 {
		f = 238592
		g = 1
		goto b
	}
P:
	j = 238592
	aO = *(*int32)(unsafe.Add(a, uint32(z+584)))
	if aO != 0 {
		goto Q
	}
	aP = *(*int32)(unsafe.Add(a, _consts[50]))
	if aP != 0 {
		goto R
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aQ&1 != 0 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(z+32)))
	if U == 0 {
		f = j
		g = l5
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U+332)))
	if aR == 0 {
		f = j
		g = l5
		goto b
	}
	f = j
	g = 1
	goto b
Q:
	f = j
	g = 1
	goto b
R:
	f = j
	g = 1
	goto b
S:
	f = j
	g = 1
	goto b
J:
	A = 107520
	goto K
L:
	B = A
	goto M
N:
	V = B
	goto O
o:
	if W != 0 {
		h = d
		goto d
	}
	X = 106496
	if d&X != X {
		h = d
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	if aT == 0 {
		goto T
	}
U:
	aV = *(*int32)(unsafe.Add(a, uint32(D+584)))
	if aV != 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, _consts[50]))
	if aW != 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aX&1 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D+32)))
	if Y == 0 {
		h = d
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y+332)))
	if aY == 0 {
		h = d
		goto d
	}
e:
	goto p
T:
	aU = *(*int32)(unsafe.Add(a, uint32(D+24)))
	if aU != 1 {
		goto e
	}
	goto U
q:
	aa = 0
	m.StepsLeft = b - 1
	a0 = Fn5772(m, e, d, c, aa)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		n = d
		o = c
		p = aa
		goto c
	}
	E = a0
	goto r
t:
	m.StepsLeft = b - 1
	Fn5662(m, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a4 = m.G1
	if a4 == ab {
		n = h
		o = c
		p = ab
		goto c
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5741(m, e, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		n = h
		o = c
		p = 2
		goto c
	}
	goto w
x:
	s = 0
	a8 = m.G1
	if a8 == 2 {
		goto V
	}
	ac = e
	ad = s
	ae = s
	af = s
W:
	bh = m.G1
	if bh == 2 {
		goto X
	}
	ag = s
Y:
	bo = m.G1
	if bo == 0 {
		goto Z
	}
	aj = ac
	N = ad
	k = ae
	l = af
aa:
	bv = m.G1
	if bv == 0 {
		goto ab
	}
	an = aj
	v = N
ac:
	w = an
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto ae
	}
af:
	bz = m.G1
	ap = 0
	if base.B2i32(bz == ap)|base.B2i32(ag == ap) != 0 {
		goto ag
	}
ah:
	bB = m.G1
	if bB == 0 {
		goto ai
	}
aj:
	bD = m.G1
	if bD == 0 {
		goto ak
	}
f:
	bF = m.G1
	if bF == 0 {
		goto al
	}
g:
	bP = m.G1
	if bP == 1 {
		n = F
		o = c
		p = 3
		goto c
	}
	goto y
V:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ac = bd
	ad = be
	ae = bg
	af = bf
	goto W
am:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	goto g
X:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ag = bn
	goto Y
Z:
	bp = m.G0
	G = bp - 16
	m.G0 = G
	H = 0
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	if ah == H {
		goto an
	}
	u = ah
ao:
	if u != 0 {
		goto ap
	}
aq:
	J = u
h:
	m.StepsLeft = b - 1
	bs = Fn5596(m, J)
	a = m.M
	b = m.StepsLeft
	K = bs
ar:
	L = K + 476
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	aj = L
	N = bu
	k = K
	l = G
	goto aa
as:
	bt = *(*int32)(unsafe.Add(a, uint32(u+328)))
	K = bt
	goto ar
an:
	m.StepsLeft = b - 1
	I = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = I
	if I == 0 {
		J = H
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if ai == 0 {
		J = H
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	u = bq
	goto ao
ap:
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	if br == 0 {
		goto as
	}
	goto aq
ab:
	if N != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ak = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	al = ak + 20
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bw | 2
	am = k + 552
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bx
	v = am
	goto ac
ae:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if w == ao {
		goto aj
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5645(m, k, w)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto am
	}
	goto ah
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	w = bC
	goto ad
ak:
	m.StepsLeft = b - 1
	aq = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aq
	ar = aq + 20
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE & -3
	*(*int32)(unsafe.Add(a, uint32(k+476))) = 0
	goto f
al:
	m.G0 = l + 16
	goto g
z:
	bR = *(*int32)(unsafe.Add(a, _consts[52]))
	O = base.B2i32(bR == 0)
	goto A
B:
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	if bT == 0 {
		goto at
	}
au:
	bV = *(*int32)(unsafe.Add(a, uint32(P+584)))
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[50]))
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bX&1 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if Q != 0 {
		goto av
	}
aw:
	as = Q
	goto C
at:
	bU = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if bU != 1 {
		goto a
	}
	goto au
av:
	bY = *(*int32)(unsafe.Add(a, uint32(Q+332)))
	if bY != 0 {
		goto a
	}
	goto aw
D:
	m.StepsLeft = b - 1
	Fn5773(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		n = O
		o = as
		p = 4
		goto c
	}
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(e+12))) = uint8(C)
	goto F
}
func Fn5870(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aO, aP, aQ, aR, aS, P, aT, aU, Q, R, aV, aW, aX, aY, aZ int32
	var a0, a1, h, a2, S, T, s, U, V, t, W, d, X, a3, u, a4 int32
	var e, i, Y, Z, a5, j, v, a6, w, aa, ab, f, ac, ad, a7, k int32
	var x, a8, y, ae, af, z, ag, A, a9, ah, ai, ba, bb, bc, bd, be int32
	var aj, bf, bg, B, l, bh, bi, bj, bk, bl, bm, bn, ak, bo, bp, al int32
	var bq, am, br, bs, bt, bu, bv, bw, bx, by, an, bz, bA, bB, bC, bD int32
	var C, bE, ao, bF, bG, bH, bI, bJ, ap, bK, bL, D, n, bM, bN, bO int32
	var bP, bQ, bR, bS, aq, bT, bU, ar, bV, as, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, at, b4, b5, b6, au, b7, b8, o, b9, av, aw, ca, cb, ax int32
	var g, p, E, F, ay, az, cc, aA, q, G, cd, ce, aB, H, I, J int32
	var aC, aD, aE, aF, aG, cf, aH, cg, ch, ci, cj, ck, aI, cl, cm, K int32
	var r, cn, co, cp, cq, cr, cs, ct, aJ, cu, cv, aK, cw, aL, cx, cy int32
	var cz, cA, cB, cC, cD, cE, aM, cF, cG, cH, cI, cJ, L, N, O, cK int32
	var cL, cM, cN, cO, cP, aN, cQ, cR, cS int32
	c = 0
	aO = m.G1
	if aO == 2 {
		goto c
	}
	Q = c
	R = c
d:
	aV = m.G1
	if aV == 2 {
		goto e
	}
	h = c
f:
	a2 = m.G1
	if a2 == 0 {
		goto g
	}
	V = c
	t = Q
	W = c
	d = R
	X = c
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	u = t
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	A = u
l:
	a9 = m.G1
	ah = 0
	if base.B2i32(a9 == ah)|base.B2i32(h == ah) != 0 {
		goto m
	}
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	C = A
p:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	o = C
b:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	aF = o
	aG = d
u:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	m.StepsLeft = b
	return
c:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = aT
	R = aU
	goto d
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = O
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = L
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = N
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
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
	h = a1
	goto f
g:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = S
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	s = T + 8
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = base.B2i32(U == s)
	t = S
	W = U
	d = T
	X = s
	goto h
i:
	if V != 0 {
		o = t
		goto b
	}
	u = 0
	goto j
k:
	e = u
	i = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+60)))
	if Y == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	a5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if a5 == e {
		goto A
	}
	w = e
	aa = Z
B:
	ab = w + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = ab
	*(*int32)(unsafe.Add(a, uint32(aa+w<<2))) = Y
	f = ab
C:
	ac = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	if ac == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, _consts[54]))
	a7 = *(*int32)(unsafe.Add(a, _consts[55]))
	if f == a7 {
		goto E
	}
	y = f
	ae = ad
F:
	af = y + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = af
	*(*int32)(unsafe.Add(a, uint32(ae+y<<2))) = ac
	z = af
G:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if X != ag {
		e = z
		i = ag
		goto y
	}
	o = z
	goto b
H:
	A = j
	goto l
z:
	f = e
	goto C
A:
	if e != 0 {
		goto I
	}
	j = 16
J:
	m.StepsLeft = b - 1
	v = Fn12710(m, Z, j<<2)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = j
	*(*int32)(unsafe.Add(a, _consts[54])) = v
	a6 = *(*int32)(unsafe.Add(a, _consts[53]))
	w = a6
	aa = v
	goto B
I:
	j = e << 1
	goto J
D:
	z = f
	goto G
E:
	if f != 0 {
		goto K
	}
	k = 16
L:
	m.StepsLeft = b - 1
	x = Fn12710(m, ad, k<<2)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		C = k
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = k
	*(*int32)(unsafe.Add(a, _consts[54])) = x
	a8 = *(*int32)(unsafe.Add(a, _consts[53]))
	y = a8
	ae = x
	goto F
K:
	k = f << 1
	goto L
m:
	ai = 0
	ba = m.G1
	if ba == 2 {
		goto M
	}
	B = 25291286
	l = ai
N:
	bh = m.G1
	if bh == 2 {
		goto O
	}
	ak = ai
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
R:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(ak == am) != 0 {
		goto S
	}
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
V:
	bC = m.G1
	if bC == 1 {
		L = A
		N = d
		O = 0
		goto a
	}
	goto n
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	B = bf
	l = bg
	goto N
W:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto V
O:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = bn
	goto P
Q:
	bp = m.G0
	al = bp - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = l
	goto R
S:
	m.StepsLeft = b - 1
	Fn5078(m, B, l)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto W
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5081(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ao = 0
	bF = m.G1
	if bF == 2 {
		goto X
	}
	D = 25291286
	n = ao
Y:
	bM = m.G1
	if bM == 2 {
		goto Z
	}
	aq = ao
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
ac:
	bV = m.G1
	as = 0
	if base.B2i32(bV == as)|base.B2i32(aq == as) != 0 {
		goto ad
	}
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
ag:
	au = 1
	b7 = m.G1
	if b7 == au {
		L = C
		N = d
		O = au
		goto a
	}
	goto r
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	D = bK
	n = bL
	goto Y
ah:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = n
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto ag
Z:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aq = bS
	goto aa
ab:
	bU = m.G0
	ar = bU - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = n
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5078(m, D, n)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ah
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5081(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	av = d + 584
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
ak:
	aF = p
	aG = aA
	goto u
ai:
	ca = *(*int32)(unsafe.Add(a, _consts[54]))
	cb = *(*int32)(unsafe.Add(a, _consts[55]))
	ax = 0
	g = cb
	p = o
	E = ax
	F = ca
	ay = ax
	az = aw
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+580)))
	aA = *(*int32)(unsafe.Add(a, uint32(E+cc)))
	if g != p {
		goto am
	}
	if g != 0 {
		goto an
	}
	q = 16
ao:
	m.StepsLeft = b - 1
	G = Fn12710(m, F, q<<2)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = q
	*(*int32)(unsafe.Add(a, _consts[54])) = G
	cd = *(*int32)(unsafe.Add(a, uint32(av)))
	ce = *(*int32)(unsafe.Add(a, _consts[53]))
	aB = q
	H = G
	I = cd
	J = ce
ap:
	aC = 1
	aD = J + aC
	*(*int32)(unsafe.Add(a, _consts[53])) = aD
	*(*int32)(unsafe.Add(a, uint32(H+J<<2))) = aA
	aE = ay + aC
	if uint32(aE) < uint32(I) {
		g = aB
		p = aD
		E = E + 12
		F = H
		ay = aE
		az = I
		goto al
	}
	goto aj
am:
	aB = g
	H = F
	I = az
	J = p
	goto ap
an:
	q = g << 1
	goto ao
v:
	aH = 0
	cg = m.G1
	if cg == 2 {
		goto aq
	}
	K = 25291286
	r = aH
ar:
	cn = m.G1
	if cn == 2 {
		goto as
	}
	aJ = aH
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
av:
	cw = m.G1
	aL = 0
	if base.B2i32(cw == aL)|base.B2i32(aJ == aL) != 0 {
		goto aw
	}
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
az:
	cI = m.G1
	if cI == 1 {
		L = aF
		N = aG
		O = 2
		goto a
	}
	goto w
aq:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)))
	cm = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	K = cl
	r = cm
	goto ar
aA:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = r
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	goto az
as:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aJ = ct
	goto at
au:
	cv = m.G0
	aK = cv - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = r
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5078(m, K, r)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aA
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5081(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6112(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cI, cJ, cK, cL, cM, w, cN, cO, cP, cQ, cR, a5, ap, aq, G int32
	var a6, cS, cT, cU, cV, cW, cX, cY, c, cZ, c0, a7, c1, H, n, c2 int32
	var I, c3, a8, x, c4, c5, c6, c7, c8, J, c9, da, db, dc, K, a9 int32
	var ba, bb, dd, de, df, dg, dh, di, dj, bc, dk, dl, ar, bd, be, bf int32
	var bg, bh, dm, L, dn, bi, N, bj, O, do, bk, dp, bl, bm, bn, bo int32
	var bp, dq, as, at, dr, bq, au, ds, dt, du, dv, dw, dx, dy, dz, P int32
	var dA, dB, dC, dD, br, dE, dF, bs, q, Q, R, dG, bt, bu, dH, r int32
	var bv, S, av, aw, dI, ax, dJ, dK, dL, dM, dN, T, dO, dP, dQ, dR int32
	var U, ay, bw, bx, dS, dT, dU, dV, dW, dX, dY, by, dZ, d0, d1, az int32
	var aA, d2, bz, d3, d4, bA, d5, d6, d7, d8, d9, ea, eb, V, ec, ed int32
	var ee, bB, bC, ef, bD, o, aB, s, eg, eh, j, ei, bE, ej, ek, aC int32
	var el, bF, em, bG, W, y, en, bH, eo, aD, ep, eq, er, es, et, bI int32
	var eu, ev, aE, bJ, ew, aF, ex, ey, ez, eA, eB, eC, eD, eE, bK, eF int32
	var eG, aG, eH, bL, eI, eJ, aH, eK, eL, eM, eN, eO, eP, bM, eQ, eR int32
	var eS, bN, eT, X, eU, eV, eW, d, eX, bO, bP, eY, eZ, bQ, t, aI int32
	var e0, aJ, e1, e2, e3, e4, e5, bR, e6, e7, aK, bS, e8, aL, e9, fa int32
	var fb, fc, fd, fe, ff, fg, bT, fh, fi, aM, fj, bU, fk, fl, aN, fm int32
	var fn, fo, fp, fq, fr, bV, fs, ft, fu, bW, fv, k, fw, fx, Y, fy int32
	var Z, fz, z, fA, fB, fC, fD, fE, aa, fF, fG, fH, fI, ab, bX, bY int32
	var bZ, fJ, fK, fL, fM, fN, fO, fP, b0, fQ, fR, aO, b1, b2, b3, b4 int32
	var b5, fS, ac, fT, b6, ad, b7, ae, fU, b8, fV, b9, ca, cb, cc, cd int32
	var fW, aP, aQ, fX, ce, aR, fY, fZ, f0, f1, f2, f3, f4, f5, af, f6 int32
	var f7, f8, f9, u, ga, A, gb, gc, gd, ge, gf, gg, gh, p, gi, gj int32
	var gk, gl, gm, gn, gp, gq, cf, gr, gs, cg, aS, gt, aT, ch, aU, aV int32
	var gu, ci, gv, cj, B, gw, gx, gy, gz, gA, ck, gB, gC, gD, gE, gF int32
	var aW, gG, C, gH, gI, ag, gJ, gK, gL, gM, gN, ah, gO, gP, gQ, gR int32
	var ai, aX, aY, aZ, gS, gT, gU, gV, gW, gX, gY, a0, gZ, g0, aj, g1 int32
	var cl, cm, g2, g3, D, g4, g5, g6, g7, a1, a2, a3, g8, g9, cn, ha int32
	var co, hb, cp, cq, cr, cs, ct, hc, hd, he, hf, hg, hh, ak, hi, hj int32
	var hk, cu, hl, cv, al, hm, hn, l, ho, cw, hp, hq, a4, hr, cx, hs int32
	var ht, hu, hv, E, hw, hx, hy, hz, cy, hA, hB, hC, hD, hE, cz, hF int32
	var hG, am, cA, hH, hI, hJ, hK, hL, hM, hN, cB, hO, hP, an, ao, hQ int32
	var cC, hR, hS, cD, hT, hU, hV, hW, hX, hY, hZ, cE, h0, h1, h2, cF int32
	var h3, cG, cH, h4, e, f, g, h, i, h5, h6, h7, h8, h9, ia, F int32
	var ib, ic, id int32
	_ = hx
	v = 0
	cI = m.G1
	if cI == 2 {
		goto w
	}
	a5 = l0
	ap = v
	aq = v
	G = v
	a6 = v
x:
	cS = m.G1
	if cS == 2 {
		goto y
	}
	c = v
z:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	H = a5
	n = a6
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	I = H
D:
	c3 = m.G1
	a8 = 0
	if base.B2i32(c3 == a8)|base.B2i32(c == a8) != 0 {
		goto E
	}
F:
	br = I
G:
	dE = m.G1
	if dE == 0 {
		goto H
	}
	q = br
	Q = ap
	R = aq
I:
	dG = m.G1
	if dG == 0 {
		goto J
	}
	S = Q
	av = R
	aw = G
K:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	bD = S
M:
	o = bD
	aB = av
	s = aw
d:
	eg = m.G1
	if eg == 0 {
		goto N
	}
	W = q
	y = aB
O:
	en = m.G1
	if y != 0 {
		goto P
	}
	bH = 1
Q:
	if bH != 0 {
		goto R
	}
	cH = W
S:
	h4 = m.G1
	if h4 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 20
	cM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = cN
	ap = cR
	aq = cO
	G = cP
	a6 = cQ
	goto x
a:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = i
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 20
	m.StepsLeft = b
	return 0
y:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	c = cY
	goto z
A:
	c0 = m.G0
	a7 = c0 - 16
	m.G0 = a7
	c1 = *(*int32)(unsafe.Add(a, _consts[13]))
	H = c1
	n = a7
	goto B
C:
	if H != 0 {
		br = H
		goto G
	}
	I = n + 8
	goto D
E:
	x = 0
	c4 = m.G1
	if c4 == 2 {
		goto U
	}
	K = I
	a9 = x
	ba = x
	bb = x
V:
	dd = m.G1
	if dd == 2 {
		goto W
	}
	bc = x
X:
	dk = m.G1
	if dk == 0 {
		goto Y
	}
	bi = x
	N = a9
	bj = ba
	O = bb
Z:
	do = m.G1
	if do == 0 {
		goto aa
	}
	at = bj
ab:
	dr = m.G1
	bq = 0
	if base.B2i32(dr == bq)|base.B2i32(bc == bq) != 0 {
		goto ac
	}
e:
	dt = m.G1
	if dt == 0 {
		goto ad
	}
f:
	dD = m.G1
	if dD == 1 {
		e = I
		f = ap
		g = aq
		h = G
		i = 0
		goto a
	}
	goto F
U:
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
	a9 = dc
	ba = da
	bb = db
	goto V
ae:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = au
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	goto f
W:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bc = dj
	goto X
Y:
	dl = m.G0
	ar = dl - 16
	m.G0 = ar
	bd = *(*int32)(unsafe.Add(a, _consts[49]))
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	if be != 0 {
		L = be
		goto g
	}
	m.StepsLeft = b - 1
	bf = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bf
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if bh == bg {
		L = bg
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	L = dm
g:
	dn = *(*int32)(unsafe.Add(a, uint32(bd+44)))
	bi = base.B2i32(L != dn)
	N = ar
	bj = L
	O = bd
	goto Z
aa:
	if bi == 0 {
		goto af
	}
	bm = *(*int32)(unsafe.Add(a, _consts[13]))
	if bm != 0 {
		as = bm
		goto h
	}
	m.StepsLeft = b - 1
	bn = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bn
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	if bp == bo {
		as = bo
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	as = dq
h:
	at = as
	goto ab
af:
	bk = O + 48
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dp + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	goto e
ac:
	au = 0
	m.StepsLeft = b - 1
	Fn11451(m, at, O, au, au, K)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto ae
	}
	goto e
ad:
	m.G0 = N + 16
	goto f
H:
	dF = *(*int32)(unsafe.Add(a, _consts[56]))
	bs = *(*int32)(unsafe.Add(a, uint32(dF)))
	q = bs
	Q = 2
	R = base.B2i32(bs == 0)
	goto I
J:
	if R != 0 {
		o = Q
		aB = R
		s = G
		goto d
	}
	bt = 61
	m.StepsLeft = b - 1
	bu = Fn12683(m, q, bt)
	a = m.M
	b = m.StepsLeft
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dH == bt {
		goto ag
	}
	r = 0
ah:
	bv = base.B2i32(r == 0)
	if r == 0 {
		o = Q
		aB = r
		s = bv
		goto d
	}
	S = r - q
	av = r
	aw = bv
	goto K
ag:
	r = bu
	goto ah
L:
	ax = 0
	dJ = m.G1
	if dJ == 2 {
		goto ai
	}
	U = q
	ay = S
	bw = ax
	bx = ax
aj:
	dS = m.G1
	if dS == 2 {
		goto ak
	}
	by = ax
al:
	dZ = m.G1
	if dZ == 0 {
		goto am
	}
	az = bw
	aA = bx
an:
	d2 = m.G1
	bz = 0
	if base.B2i32(d2 == bz)|base.B2i32(by == bz) != 0 {
		goto ao
	}
	bA = U
ap:
	d5 = m.G1
	if d5 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bC = 1
	ef = m.G1
	if ef == bC {
		e = q
		f = S
		g = av
		h = aw
		i = bC
		goto a
	}
	bD = bB
	goto M
ai:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(T)))
	dP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = dO
	ay = dP
	bw = dR
	bx = dQ
	goto aj
ar:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 16
	bB = 0
	goto i
ak:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	by = dY
	goto al
am:
	d0 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	d1 = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	az = d0
	aA = d1
	goto an
ao:
	m.StepsLeft = b - 1
	d3 = Fn9487(m, az, U, ay, aA)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto ar
	}
	bA = d3
	goto ap
aq:
	bB = bA
	goto i
N:
	eh = *(*int32)(unsafe.Add(a, _consts[13]))
	if eh == 0 {
		goto as
	}
at:
	bG = 2
	W = bG
	y = base.B2i32(o == bG)
	goto O
as:
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	ei = *(*int32)(unsafe.Add(a, uint32(j+184)))
	bE = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if ei != bE {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j+188)))
	ek = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if ej != ek {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10066(m, j, bE)
	a = m.M
	b = m.StepsLeft
j:
	aC = j + 48
	el = *(*int32)(unsafe.Add(a, uint32(aC)))
	bF = el - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bF
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bF
	em = *(*int32)(unsafe.Add(a, uint32(aC)))
	if em == 0 {
		goto au
	}
av:
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto av
P:
	bH = en
	goto Q
R:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(c == 2) != 0 {
		goto aw
	}
	X = W
ax:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(c == 3) != 0 {
		goto ay
	}
	d = o
az:
	eX = m.G1
	if eX == 0 {
		goto aA
	}
	t = X
	aI = y
aB:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(c == 4) != 0 {
		goto aC
	}
	k = aI
aD:
	fw = m.G1
	if fw == 0 {
		goto aE
	}
	Y = s
aF:
	fy = m.G1
	if fy == 0 {
		goto aG
	}
	Z = Y
aH:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(c == 5) != 0 {
		goto aI
	}
aJ:
	u = Z
aK:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(c == 6) != 0 {
		goto aL
	}
	C = t
aM:
	gH = m.G1
	if gH|C != 0 {
		goto aN
	}
	al = 2
aO:
	hm = m.G1
	if hm == 0 {
		goto aP
	}
aQ:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(c == 8) != 0 {
		goto aR
	}
	E = al
aS:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(c == 9) != 0 {
		goto aT
	}
aU:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(c == 10) != 0 {
		goto aV
	}
	cG = E
aW:
	cH = cG
	goto S
aw:
	aD = 0
	ep = m.G1
	if ep == 2 {
		goto aX
	}
	aE = aD
	bJ = aD
aY:
	ew = m.G1
	if ew != 0 {
		goto aZ
	}
	aF = 0
a0:
	ex = m.G1
	ey = m.G1
	if ey == 2 {
		goto a1
	}
	bK = aD
a2:
	if base.B2i32(ex == 0)|base.B2i32(bK == 0) != 0 {
		goto a3
	}
	aG = aE
a4:
	eH = m.G1
	if eH == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eT = m.G1
	if eT == 1 {
		e = W
		f = o
		g = y
		h = s
		i = 2
		goto a
	}
	X = bN
	goto ax
aX:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bI)))
	ev = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aE = ev
	bJ = eu
	goto aY
a6:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aF
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aE
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 8
	bN = 0
	goto k
aZ:
	aF = bJ
	goto a0
a1:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bK = eE
	goto a2
a3:
	m.StepsLeft = b - 1
	eF = Fn4629(m)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a6
	}
	aG = eF
	goto a4
a5:
	if aG < 0 {
		aH = aF
		goto l
	}
	bL = aG & 16777215
	eI = *(*int32)(unsafe.Add(a, _consts[21]))
	if eI <= bL {
		aH = 0
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bL<<4)+uint32(_consts[22])))
	aH = eJ
l:
	bN = aH
	goto k
ay:
	m.StepsLeft = b - 1
	eV = Fn6039(m, o, X)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		e = X
		f = o
		g = y
		h = s
		i = 3
		goto a
	}
	d = eV
	goto az
aA:
	bO = d + 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eY = base.B2i32(bP&32 == 0)
	if bP&32 == 0 {
		goto a7
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = eZ
a8:
	t = bQ
	aI = eY
	goto aB
a7:
	bQ = bO
	goto a8
aC:
	aJ = 0
	e1 = m.G1
	if e1 == 2 {
		goto a9
	}
	aK = aJ
	bS = aJ
ba:
	e8 = m.G1
	if e8 != 0 {
		goto bb
	}
	aL = 0
bc:
	e9 = m.G1
	fa = m.G1
	if fa == 2 {
		goto bd
	}
	bT = aJ
be:
	if base.B2i32(e9 == 0)|base.B2i32(bT == 0) != 0 {
		goto bf
	}
	aM = aK
bg:
	fj = m.G1
	if fj == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fv = m.G1
	if fv == 1 {
		e = t
		f = d
		g = aI
		h = s
		i = 4
		goto a
	}
	k = bW
	goto aD
a9:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 8
	e5 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aK = e7
	bS = e6
	goto ba
bi:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aL
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aK
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	bW = 0
	goto m
bb:
	aL = bS
	goto bc
bd:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bT = fg
	goto be
bf:
	m.StepsLeft = b - 1
	fh = Fn4629(m)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bi
	}
	aM = fh
	goto bg
bh:
	if aM < 0 {
		aN = aL
		goto n
	}
	bU = aM & 16777215
	fk = *(*int32)(unsafe.Add(a, _consts[21]))
	if fk <= bU {
		aN = 0
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bU<<4)+uint32(_consts[22])))
	aN = fl
n:
	bW = aN
	goto m
aE:
	fx = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = fx
	goto aF
aG:
	if Y != 0 {
		u = Y
		goto aK
	}
	Z = n + 12
	goto aH
aI:
	z = 0
	fA = m.G1
	if fA == 2 {
		goto bj
	}
	ab = Z
	bX = z
	bY = z
	bZ = z
bk:
	fJ = m.G1
	if fJ == 2 {
		goto bl
	}
	b0 = z
bm:
	fQ = m.G1
	if fQ == 0 {
		goto bn
	}
	b6 = z
	ad = bX
	b7 = bY
	ae = bZ
bo:
	fU = m.G1
	if fU == 0 {
		goto bp
	}
	aQ = b7
bq:
	fX = m.G1
	ce = 0
	if base.B2i32(fX == ce)|base.B2i32(b0 == ce) != 0 {
		goto br
	}
o:
	fZ = m.G1
	if fZ == 0 {
		goto bs
	}
p:
	f9 = m.G1
	if f9 == 1 {
		e = t
		f = d
		g = k
		h = Z
		i = 5
		goto a
	}
	goto aJ
bj:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	fG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = fF
	bX = fI
	bY = fG
	bZ = fH
	goto bk
bt:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = aR
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	goto p
bl:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	b0 = fP
	goto bm
bn:
	fR = m.G0
	aO = fR - 16
	m.G0 = aO
	b1 = *(*int32)(unsafe.Add(a, _consts[49]))
	b2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if b2 != 0 {
		ac = b2
		goto q
	}
	m.StepsLeft = b - 1
	b3 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = b3
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	if b5 == b4 {
		ac = b4
		goto q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	ac = fS
q:
	fT = *(*int32)(unsafe.Add(a, uint32(b1+44)))
	b6 = base.B2i32(ac != fT)
	ad = aO
	b7 = ac
	ae = b1
	goto bo
bp:
	if b6 == 0 {
		goto bu
	}
	ca = *(*int32)(unsafe.Add(a, _consts[13]))
	if ca != 0 {
		aP = ca
		goto r
	}
	m.StepsLeft = b - 1
	cb = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	if cd == cc {
		aP = cc
		goto r
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	aP = fW
r:
	aQ = aP
	goto bq
bu:
	b8 = ae + 48
	fV = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = fV + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	goto o
br:
	aR = 0
	m.StepsLeft = b - 1
	Fn11451(m, aQ, ae, aR, aR, ab)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bt
	}
	goto o
bs:
	m.G0 = ad + 16
	goto p
aL:
	A = 0
	gb = m.G1
	if gb == 2 {
		goto bv
	}
	p = t
bw:
	gi = m.G1
	gj = m.G1
	if gj == 2 {
		goto bx
	}
	cf = A
by:
	if base.B2i32(gi == 0)|base.B2i32(cf == 0) != 0 {
		goto bz
	}
bA:
	gs = m.G1
	if gs == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gG = m.G1
	if gG == 1 {
		e = t
		f = d
		g = k
		h = u
		i = 6
		goto a
	}
	C = aW
	goto aM
bv:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	p = gh
	goto bw
bC:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + ck
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = p
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + ck
	aW = 0
	goto c
bx:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cf = gq
	goto by
bz:
	m.StepsLeft = b - 1
	Fn12517(m)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bC
	}
	goto bA
bB:
	m.StepsLeft = b - 1
	cg = Fn12683(m, p, 61)
	a = m.M
	b = m.StepsLeft
	if p == cg {
		goto bD
	}
	aS = cg - p
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aS+p))))
	if gt != 0 {
		B = A
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	if aT == 0 {
		B = A
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ch == 0 {
		B = A
		goto b
	}
	aU = ch
	aV = aT + 4
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gu = Fn12693(m, p, aU, aS)
	a = m.M
	b = m.StepsLeft
	if gu == 0 {
		goto bF
	}
bG:
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cj != 0 {
		aU = cj
		aV = aV + 4
		goto bE
	}
	B = A
b:
	aW = B
	goto c
bD:
	aW = 0
	goto c
bH:
	B = ci + 1
	goto b
bF:
	ci = aU + aS
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if gv == 61 {
		goto bH
	}
	goto bG
aN:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(c == 7) != 0 {
		goto bI
	}
	cv = C
bJ:
	al = cv
	goto aO
bI:
	ag = 0
	gJ = m.G1
	if gJ == 2 {
		goto bK
	}
	ai = C
	aX = ag
	aY = ag
	aZ = ag
bL:
	gS = m.G1
	if gS == 2 {
		goto bM
	}
	a0 = ag
bN:
	gZ = m.G1
	if gZ == 0 {
		goto bO
	}
	aj = ai
bP:
	g1 = m.G1
	cl = 0
	if base.B2i32(g1 == cl)|base.B2i32(a0 == cl) != 0 {
		goto bQ
	}
bR:
	g3 = m.G1
	if g3 == 0 {
		goto bS
	}
	D = aj
bT:
	g4 = m.G1
	if g4 == 0 {
		goto bU
	}
	a1 = aX
	a2 = aY
	a3 = aZ
bV:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(a0 == 1) != 0 {
		goto bW
	}
	co = D
bX:
	hb = m.G1
	if hb == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hl = m.G1
	if hl == 1 {
		e = C
		f = d
		g = k
		h = u
		i = 7
		goto a
	}
	cv = cu
	goto bJ
bK:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 16
	gN = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(ah)))
	gP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = gO
	aX = gR
	aY = gP
	aZ = gQ
	goto bL
t:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = ct
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cp
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cq
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 16
	cu = 0
	goto s
bM:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	a0 = gY
	goto bN
bO:
	if ai != 0 {
		D = ai
		goto bT
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = g0
	goto bP
bQ:
	cm = 0
	m.StepsLeft = b - 1
	Fn5050(m, aj, 25235114, cm)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		cp = aj
		cq = aX
		cr = aY
		cs = aZ
		ct = cm
		goto t
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	g5 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	g6 = Fn12691(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g7 = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	a1 = g6
	a2 = g7
	a3 = g5
	goto bV
bW:
	m.StepsLeft = b - 1
	g9 = Fn9487(m, a3, D, a1, a2)
	a = m.M
	b = m.StepsLeft
	cn = 1
	ha = m.G1
	if ha == cn {
		cp = D
		cq = a1
		cr = a2
		cs = a3
		ct = cn
		goto t
	}
	co = g9
	goto bX
bY:
	cu = co
	goto s
aP:
	hn = *(*int32)(unsafe.Add(a, _consts[13]))
	if hn == 0 {
		goto bZ
	}
b0:
	goto aQ
bZ:
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	ho = *(*int32)(unsafe.Add(a, uint32(l+184)))
	cw = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if ho != cw {
		goto u
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l+188)))
	hq = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if hp != hq {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10066(m, l, cw)
	a = m.M
	b = m.StepsLeft
u:
	a4 = l + 48
	hr = *(*int32)(unsafe.Add(a, uint32(a4)))
	cx = hr - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cx
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cx
	hs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hs == 0 {
		goto b1
	}
b2:
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(l+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, l+40)
	a = m.M
	b = m.StepsLeft
	goto b2
aR:
	m.StepsLeft = b - 1
	hu = Fn6039(m, al, k)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		e = al
		f = d
		g = k
		h = u
		i = 8
		goto a
	}
	E = hu
	goto aS
aT:
	m.StepsLeft = b - 1
	hx = Fn6169(m, d)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		e = E
		f = d
		g = k
		h = u
		i = 9
		goto a
	}
	goto aU
aV:
	cy = 0
	hA = m.G1
	if hA == 2 {
		goto b3
	}
	am = E
	cA = cy
b4:
	hH = m.G1
	if hH == 2 {
		goto b5
	}
	cB = cy
b6:
	hO = m.G1
	if hO == 0 {
		goto b7
	}
	ao = cA
b8:
	hQ = m.G1
	cC = 0
	if base.B2i32(hQ == cC)|base.B2i32(cB == cC) != 0 {
		goto b9
	}
	cD = am
ca:
	hT = m.G1
	if hT == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h3 = m.G1
	if h3 == 1 {
		e = E
		f = d
		g = k
		h = u
		i = 10
		goto a
	}
	cG = cF
	goto aW
b3:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(cz)))
	hG = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	am = hF
	cA = hG
	goto b4
cc:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = am
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = ao
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 8
	cF = 0
	goto v
b5:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cB = hN
	goto b6
b7:
	hP = m.G0
	an = hP - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	ao = an
	goto b8
b9:
	m.StepsLeft = b - 1
	hR = Fn3980(m, 2, ao)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cc
	}
	cD = hR
	goto ca
cb:
	m.G0 = ao + 16
	cF = cD
	goto v
T:
	m.G0 = n + 16
	m.StepsLeft = b
	return cH
}
func Fn6436(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, bx, by, bz, bA, bB, Q, bC, bD, e, aK, bE, bF, bG, bH, bI int32
	var bJ, bK, c, bL, w, bM, aL, R, x, bN, aM, S, bO, aN, bP, bQ int32
	var p, bR, aO, aP, f, T, bS, bT, aQ, bU, y, bV, aR, U, bW, bX int32
	var bY, bZ, z, b0, V, b1, b2, b3, b4, b5, W, b6, b7, b8, A, aS int32
	var aT, b9, ca, cb, cc, cd, ce, cf, aU, cg, ch, X, Y, B, ci, aV int32
	var cj, ck, C, cl, aW, cm, cn, co, cp, cq, cr, Z, cs, ct, cu, cv int32
	var cw, aX, aa, aY, aZ, a0, ab, ac, cx, a1, cy, cz, cA, cB, cC, ad int32
	var cD, a2, cE, cF, cG, cH, cI, cJ, cK, a3, cL, a4, cM, D, cN, a5 int32
	var a6, cO, cP, k, cQ, a7, a8, a9, cR, ba, cS, cT, cU, cV, cW, cX int32
	var cY, ae, cZ, c0, c1, af, c2, ag, c3, q, r, c4, c5, c6, bb, ah int32
	var c7, c8, E, c9, da, db, ai, F, dc, aj, dd, de, df, dg, dh, bc int32
	var di, dj, bd, be, dk, dl, dm, dn, do, dp, dq, bf, dr, ds, ak, bg int32
	var al, am, dt, bh, du, dv, dw, dx, dy, dz, dA, dB, bi, dC, dD, dE int32
	var dF, dG, dH, G, dI, dJ, dK, H, an, dL, ao, dM, dN, dO, dP, dQ int32
	var ap, dR, dS, dT, n, bj, bk, dU, dV, dW, dX, dY, dZ, d0, I, d1 int32
	var d2, d3, d4, J, s, d5, bl, d6, d7, t, d8, K, d9, ea, eb, L int32
	var ec, ed, bm, ee, aq, ef, eg, eh, ar, as, at, au, ei, ej, ek, el int32
	var em, en, av, eo, ep, eq, er, es, aw, bn, et, eu, ev, ax, ay, ew int32
	var ex, ey, ez, eA, eB, az, eC, eD, eE, N, aA, aB, eF, eG, eH, eI int32
	var eJ, eK, eL, aC, eM, bo, eN, eO, aD, eP, bp, eQ, eR, bq, br, eS int32
	var eT, eU, eV, eW, eX, aE, eY, eZ, e0, e1, e2, g, h, i, e3, e4 int32
	var e5, e6, e7, e8, aF, e9, fa, fb int32
	var fc, d, fd, bs, bt, u, fe, aG, O, ff, fg, o, bu, bv, l, v int64
	var aH, P, aI, bw, j int64
	_ = ed
	aJ = 0
	bx = m.G1
	if bx == 2 {
		goto i
	}
	e = l0
	aK = aJ
	d = 0
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	c = aJ
l:
	bL = m.G1
	if bL != 0 {
		goto m
	}
	w = base.B2i32(e == 0)
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	x = w
p:
	bN = m.G1
	if x != 0 {
		goto q
	}
	aM = 1
r:
	S = 0
	bO = m.G1
	if base.B2i32(bO == S)|base.B2i32(c == S) != 0 {
		goto s
	}
	aN = S
t:
	if aN != 0 {
		goto u
	}
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	f = e
	T = x
x:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(c == 1) != 0 {
		goto y
	}
	y = T
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	U = y
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(c == 2) != 0 {
		goto C
	}
D:
	bY = m.G1
	if bY == 0 {
		goto E
	}
	z = U
F:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(c == 3) != 0 {
		goto G
	}
	u = d
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	ab = f
	ac = z
	O = u
J:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(c == 4) != 0 {
		goto K
	}
	ag = ab
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	q = ag
	r = ac
	v = O
b:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
O:
	c6 = m.G1
	if c6 == 0 {
		goto P
	}
	bb = q
	ah = r
	aH = v
Q:
	c7 = m.G1
	if c7 == 0 {
		goto R
	}
	E = bb
S:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(c == 6) != 0 {
		goto T
	}
U:
	db = m.G1
	if db == 0 {
		goto V
	}
	ai = E
	F = ah
	P = aH
W:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 7) != 0 {
		goto X
	}
Y:
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	G = ai
aa:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(c == 8) != 0 {
		goto ab
	}
ac:
	dK = m.G1
	if dK == 0 {
		goto ad
	}
	H = G
	an = F
	aI = P
ae:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(c == 9) != 0 {
		goto af
	}
ag:
	es = m.G1
	if es == 0 {
		goto ah
	}
	aw = H
	bn = an
	bw = aI
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	ax = aw
	ay = bn
ak:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 10) != 0 {
		goto al
	}
am:
	e2 = m.G1
	if e2 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	fc = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e = bC
	aK = bD
	d = fc
	goto j
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = i
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = g
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = j
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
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
	c = bK
	goto l
m:
	w = aK
	goto n
o:
	if w != 0 {
		q = e
		r = w
		v = d
		goto b
	}
	aL = e & 3
	if aL != 0 {
		q = e
		r = aL
		v = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&2048 != 0 {
		q = e
		r = R
		v = d
		goto b
	}
	x = base.B2i32(R&16415 != 16389)
	goto p
q:
	aM = bN
	goto r
s:
	aN = aM
	goto t
u:
	m.StepsLeft = b - 1
	Fn9531(m, e)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = e
		h = x
		j = d
		i = 0
		goto a
	}
	goto v
w:
	p = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bR = base.B2i32(p == 0)
	if p == 0 {
		bb = p
		ah = bR
		aH = d
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p+8)))
	aP = base.B2i32(aO < 0)
	if aO < 0 {
		ai = p
		F = aP
		P = d
		goto W
	}
	f = p
	T = aP
	goto x
y:
	m.StepsLeft = b - 1
	bT = Fn6276(m, f)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bU = m.G1
	if bU == aQ {
		g = f
		h = T
		j = d
		i = aQ
		goto a
	}
	y = bT
	goto z
A:
	aR = base.B2i32(y < 0)
	if y < 0 {
		H = f
		an = aR
		aI = d
		goto ae
	}
	U = aR
	goto B
C:
	m.StepsLeft = b - 1
	Fn6281(m, f, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		g = f
		h = U
		j = d
		i = 2
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	z = bZ
	goto F
G:
	V = 0
	b1 = m.G1
	if b1 == 2 {
		goto ao
	}
	A = z
	aS = V
	aT = V
ap:
	b9 = m.G1
	if b9 == 2 {
		goto aq
	}
	aU = V
ar:
	cg = m.G1
	if cg == 0 {
		goto as
	}
	Y = aS
	B = aT
at:
	ci = m.G1
	aV = 0
	if base.B2i32(ci == aV)|base.B2i32(aU == aV) != 0 {
		goto au
	}
	C = A
av:
	cl = m.G1
	if cl == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		g = f
		h = z
		j = d
		i = 3
		goto a
	}
	u = bt
	goto H
ao:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	A = b6
	aS = b8
	aT = b7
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
	Z = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	bt = 0
	goto e
aq:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aU = cf
	goto ar
as:
	ch = m.G0
	X = ch - 16
	m.G0 = X
	Y = X + 8
	B = X
	goto at
au:
	m.StepsLeft = b - 1
	cj = Fn12480(m, A, Y)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ax
	}
	C = cj
	goto av
aw:
	if C != 0 {
		goto ay
	}
	fd = *(*int64)(unsafe.Add(a, uint32(B)+8))
	bs = fd
az:
	m.G0 = B + 16
	bt = bs
	goto e
ay:
	if C == 76 {
		goto aA
	}
	aW = C
aB:
	*(*int32)(unsafe.Add(a, _consts[46])) = aW
	bs = -1
	goto az
aA:
	aW = 70
	goto aB
I:
	aX = base.B2i32(0 <= u)
	if aX == 0 {
		goto aC
	}
	aY = aX
aD:
	fe = int64(*(*int32)(unsafe.Add(a, uint32(f+56))))
	aG = u - fe
	aZ = base.B2i32(2147483647 < uint64(aG+1073741824))
	if aZ == 0 {
		goto aE
	}
	ab = aZ
	ac = aY
	O = aG
	goto J
aC:
	aa = *(*int32)(unsafe.Add(a, _consts[46]))
	if aa != 0 {
		aw = f
		bn = aa
		bw = u
		goto ai
	}
	aY = aa
	goto aD
aE:
	a0 = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(aG)<<(uint(a0)%32) | a0
K:
	a1 = 0
	cy = m.G1
	if cy == 2 {
		goto aF
	}
	o = O
	a2 = a1
	bu = 0
aG:
	cE = m.G1
	if cE == 2 {
		goto aH
	}
	a3 = a1
aI:
	cL = m.G1
	if cL == 0 {
		goto aJ
	}
	D = a2
	l = bu
aK:
	cN = m.G1
	a5 = 0
	if base.B2i32(cN == a5)|base.B2i32(a3 == a5) != 0 {
		goto aL
	}
	k = D
aM:
	cQ = m.G1
	if cQ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c2 = m.G1
	if c2 == 1 {
		g = ab
		h = ac
		j = O
		i = 4
		goto a
	}
	ag = af
	goto L
aF:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 20
	cC = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cC)))
	ff = *(*int64)(unsafe.Add(a, uint32(ad)))
	fg = *(*int64)(unsafe.Add(a, uint32(ad)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	o = ff
	a2 = cD
	bu = fg
	goto aG
aO:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = l
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	af = 0
	goto c
aH:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a3 = cK
	goto aI
aJ:
	if !(uint64(o+1073741824) <= 2147483647) {
		bv = o >> 63
		cM = *(*int32)(unsafe.Add(a, _consts[23]))
		D = cM
		l = bv ^ o - bv
		goto aK
	}
	a4 = 1
	af = base.I32_wrap_i64(o)<<(uint(a4)%32) | a4
	goto c
aL:
	a6 = 1
	m.StepsLeft = b - 1
	cO = Fn4188(m, D, 2, a6)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == a6 {
		goto aO
	}
	k = cO
	goto aM
aN:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7&16384 != 0 {
		goto aP
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = l
	if 4294967296 <= uint64(l) {
		goto aQ
	}
	ba = base.B2i32(base.I32_wrap_i64(l) != 0)
aR:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = ba
aS:
	if o < 0 {
		goto aT
	}
aU:
	af = k
	goto c
aP:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = l
	if base.I32_wrap_i64(l) != 0 {
		goto aV
	}
	a8 = 0
aW:
	if 4294967296 <= uint64(l) {
		goto aX
	}
	a9 = a8
aY:
	*(*int32)(unsafe.Add(a, uint32(k))) = a7&-16744449 | a9
	goto aS
aV:
	a8 = 32768
	goto aW
aX:
	a9 = 65536
	goto aY
aQ:
	ba = 2
	goto aR
aT:
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cS & -8193
	goto aU
M:
	m.StepsLeft = b
	return ag
N:
	m.StepsLeft = b - 1
	Fn5194(m, q)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = q
		h = r
		j = v
		i = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c8 = *(*int32)(unsafe.Add(a, _consts[48]))
	E = c8
	goto S
T:
	m.StepsLeft = b - 1
	Fn5050(m, E, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = E
		h = ah
		j = aH
		i = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aj = 0
	dd = m.G1
	if dd == 2 {
		goto aZ
	}
	bd = aj
	be = aj
a0:
	dk = m.G1
	if dk == 2 {
		goto a1
	}
	bf = aj
a2:
	dr = m.G1
	if dr == 0 {
		goto a3
	}
	al = bd
	am = be
a4:
	dt = m.G1
	bh = 0
	if base.B2i32(dt == bh)|base.B2i32(bf == bh) != 0 {
		goto a5
	}
a6:
	dv = m.G1
	if dv == 0 {
		goto a7
	}
f:
	dF = m.G1
	if dF == 1 {
		g = ai
		h = F
		j = P
		i = 7
		goto a
	}
	goto Y
aZ:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bc)))
	dj = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = dj
	be = di
	goto a0
a8:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = am
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = al
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	goto f
a1:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bf = dq
	goto a2
a3:
	ds = m.G0
	ak = ds - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	bg = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bg
	al = bg
	am = ak
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn10159(m, al)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto a8
	}
	goto a6
a7:
	m.G0 = am + 16
	goto f
Z:
	dH = *(*int32)(unsafe.Add(a, _consts[48]))
	G = dH
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5050(m, G, 27750608, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = G
		h = F
		j = P
		i = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ao = 0
	dM = m.G1
	if dM == 2 {
		goto a9
	}
	n = H
	bj = ao
	bk = ao
ba:
	dU = m.G1
	if dU == 2 {
		goto bb
	}
	I = ao
bc:
	d1 = m.G1
	if d1 == 0 {
		goto bd
	}
	J = bj
	s = bk
be:
	d5 = m.G1
	bl = 0
	if base.B2i32(d5 == bl)|base.B2i32(I == bl) != 0 {
		goto bf
	}
	t = J
bg:
	d8 = m.G1
	if d8 != 0 {
		goto bh
	}
	K = base.B2i32(s != 64)
bi:
	d9 = m.G1
	if d9 == 0 {
		goto bj
	}
	L = n
bk:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(I == 1) != 0 {
		goto bl
	}
bm:
	aq = L
g:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(I == 2) != 0 {
		goto bn
	}
bo:
	eh = m.G1
	if eh == 0 {
		goto bp
	}
bq:
	er = m.G1
	if er == 1 {
		g = H
		h = an
		j = aI
		i = 9
		goto a
	}
	goto ag
a9:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	dS = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	n = dR
	bj = dT
	bk = dS
	goto ba
d:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = au
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = as
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	goto bq
bb:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	I = d0
	goto bc
bd:
	m.StepsLeft = b - 1
	d2 = Fn5316(m)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	J = d4
	s = d3
	goto be
bf:
	m.StepsLeft = b - 1
	d6 = Fn5186(m, 25258106, s, J)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		ar = n
		as = J
		at = s
		au = 0
		goto d
	}
	t = d6
	goto bg
bh:
	K = s
	goto bi
bj:
	if K != 0 {
		aq = n
		goto g
	}
	ea = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ea&131072 == 0 {
		aq = n
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, _consts[57]))
	L = eb
	goto bk
bl:
	m.StepsLeft = b - 1
	ed = Fn10675(m, t, L, 27)
	a = m.M
	b = m.StepsLeft
	bm = 1
	ee = m.G1
	if ee == bm {
		ar = L
		as = t
		at = K
		au = bm
		goto d
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5224(m, t)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ar = aq
		as = t
		at = K
		au = 2
		goto d
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eu = *(*int32)(unsafe.Add(a, _consts[46]))
	ev = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	ax = ev
	ay = eu
	goto ak
al:
	ex = m.G1
	if ex == 2 {
		goto br
	}
	N = 25239158
	aA = ay
	aB = ax
bs:
	eF = m.G1
	if eF == 2 {
		goto bt
	}
	aC = 0
bu:
	eM = m.G1
	bo = 0
	if base.B2i32(eM == bo)|base.B2i32(aC == bo) != 0 {
		goto bv
	}
	aD = N
bw:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aC == 1) != 0 {
		goto bx
	}
by:
	eR = m.G1
	if eR == 0 {
		goto bz
	}
bA:
	e1 = m.G1
	if e1 == 1 {
		g = ax
		h = ay
		j = bw
		i = 10
		goto a
	}
	goto am
br:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	eD = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(az)+8))
	N = eC
	aA = eD
	aB = eE
	goto bs
h:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = br
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	goto bA
bt:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aC = eL
	goto bu
bv:
	m.StepsLeft = b - 1
	eN = Fn5186(m, N, aA, aB)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bq = N
		br = 0
		goto h
	}
	aD = eN
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5224(m, aD)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eQ = m.G1
	if eQ == bp {
		bq = aD
		br = bp
		goto h
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aG = base.B2i32(w == 27750832)
	if w == 27750832 {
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
	Fn5090(m, D, 27750832)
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
	Fn5091(m, B, 25218823)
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
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aH = Fn6751(m, o, 36)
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
	aO = Fn6946(m, g, f, r, y, x)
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
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, ak, al, am, an, ao, h, ap, aq, ar, as, at, au, av, i, c int32
	var l, Q, R, S, r, aw, ax, ay, az, aA, aB, aC, p, aD, aE, T int32
	var aF, U, aG, F, b, j, aH, V, aI, aJ, G, aK, H, aL, I, W int32
	var X, aM, s, J, aN, aO, Y, aP, Z, aa, e, ab, aQ, ac, ad, ae int32
	var q, f, K, aR, af, aS, aT, t, u, v, w, x, aU, aV, aW, aX int32
	var ag, ah, ai, g, n, L, aY, aZ, a0, N, O, P, aj, a1, a2, a3 int32
	var a4, y, z, A, B, C, D, E, a5, a6, a7, a8, a9, ba, k, bb int32
	var bc, bd int32
	_, _ = aV, a2
	o = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	i = l0
	c = l1
	l = l2
	Q = o
	R = o
	S = o
	r = o
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	p = o
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	F = Q
	b = R
	j = S
i:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(p == V) != 0 {
		goto j
	}
	G = F
k:
	aK = m.G1
	if aK != 0 {
		goto l
	}
	H = base.B2i32(G == 0)
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	s = H
	J = r
o:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	Z = i
q:
	aa = Z
	e = s
	ab = J
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	t = aa
	u = l
	v = e
	w = j
	x = ab
t:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	N = t
	O = c
	P = u
	aj = v
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(p == 3) != 0 {
		goto y
	}
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = *(*int32)(unsafe.Add(a, uint32(h)+20))
	au = *(*int32)(unsafe.Add(a, uint32(h)+24))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = ap
	c = av
	l = aq
	Q = ar
	R = as
	S = at
	r = au
	goto e
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = E
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = d
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	p = aC
	goto g
h:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	aF = *(*int32)(unsafe.Add(a, uint32(l+12)))
	U = aF + 4
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	F = U
	b = T
	j = aG
	goto i
j:
	m.StepsLeft = d - 1
	aI = Fn9397(m, j, i, b)
	a = m.M
	d = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		y = i
		z = c
		A = l
		B = F
		C = j
		D = r
		E = 0
		goto a
	}
	G = aI
	goto k
l:
	H = G
	goto m
n:
	if H == 0 {
		goto B
	}
	X = r
C:
	aM = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = aM
	J = X
	goto o
B:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	W = base.B2i32(0 <= I)
	if 0 <= I {
		aa = i
		e = I
		ab = W
		goto r
	}
	X = W
	goto C
p:
	m.StepsLeft = d - 1
	aO = Fn9400(m, j, i, s)
	a = m.M
	d = m.StepsLeft
	Y = 1
	aP = m.G1
	if aP == Y {
		y = i
		z = c
		A = l
		B = s
		C = j
		D = J
		E = Y
		goto a
	}
	Z = aO
	goto q
s:
	if uint32(e) < 128 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(e)
	ac = int32(uint32(e) >> 8)
	if uint32(e) < 16384 {
		q = ac
		f = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ac)
	ad = int32(uint32(e) >> 16)
	if uint32(e) < 2097152 {
		q = ad
		f = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ad)
	ae = int32(uint32(e) >> 24)
	if uint32(e) < 268435456 {
		q = ae
		f = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ae)
	q = 0
	f = 4
b:
	K = 1
	aR = (q<<(uint(K)%32) | K) << (uint(f) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-f+10))) = uint8(aR)
	af = l + 12
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = 0
	u = af
	v = f + K
	w = aT
	x = b + (f ^ -1) + 11
	goto t
D:
	q = e
	f = 0
	goto b
u:
	m.StepsLeft = d - 1
	aV = Fn9532(m, w, x, v)
	a = m.M
	d = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		y = t
		z = c
		A = u
		B = v
		C = w
		D = x
		E = 2
		goto a
	}
	goto v
w:
	if uint32(c) < 128 {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(c)
	ag = int32(uint32(c) >> 8)
	if uint32(c) < 16384 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(ag)
	ah = int32(uint32(c) >> 16)
	if uint32(c) < 2097152 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ah)
	ai = int32(uint32(c) >> 24)
	if uint32(c) < 268435456 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ai)
	g = 4
	n = 0
c:
	L = 1
	aY = (n<<(uint(L)%32) | L) << (uint(g) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-g+15))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	N = g + L
	O = a0
	P = b + (g ^ -1) + 16
	aj = n
	goto x
E:
	g = t
	n = c
	goto c
F:
	g = 1
	n = ag
	goto c
G:
	g = 2
	n = ah
	goto c
H:
	g = 3
	n = ai
	goto c
y:
	m.StepsLeft = d - 1
	a2 = Fn9532(m, O, P, N)
	a = m.M
	d = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		y = N
		z = O
		A = P
		B = aj
		C = w
		D = x
		E = 3
		goto a
	}
	goto z
A:
	m.G0 = b + 16
	m.StepsLeft = d
	return 0
}
func Fn7105(m *base.Module, l0 int32) {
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
	eG = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn5814(m, i, 120)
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
	Fn5814(m, A, bL+12)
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
	Fn5814(m, B, bM+12)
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
	Fn5717(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5717(m, C)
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
	bS = *(*int32)(unsafe.Add(a, _consts[59]))
	G = bS
	goto r
s:
	aJ = 0
	bU = m.G1
	if bU == 2 {
		goto ae
	}
	Z = G
	I = 25213317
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
	cd = Fn9509(m, I, J)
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
	ch = Fn7627(m, ad, ac, Z)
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
	L = 28505472
	N = 25280500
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
	cN = Fn12691(m, N)
	a = m.M
	b = m.StepsLeft
	P = cN
	goto ay
az:
	m.StepsLeft = b - 1
	cP = Fn9960(m, N, P)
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
	dm = Fn10881(m, S, ai, aj, ak, a0)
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
	Fn5248(m, am, 6, 10)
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
	Fn7089(m, g, V, U)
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
	Fn5814(m, V, bl)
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
	Fn7099(m, n, au)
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
func Fn7332(m *base.Module, l0 int32, l1 int32) int32 {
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
	eY = Fn12608(m, D)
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
	cj = Fn10814(m, G, ao, ap)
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
	Fn5224(m, ar)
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
	eS = Fn7333(m, e, H)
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
	eT = Fn7333(m, z, x)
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
	bG = Fn12611(m, s)
	a = m.M
	b = m.StepsLeft
	if I|J != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	eV = Fn12611(m, c)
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
	eU = Fn12611(m, c)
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
	eW = Fn7333(m, A, L)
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
	a9 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a9
	c4 = *(*int32)(unsafe.Add(a, _consts[60]))
	P = a9
	Q = c4
	av = au
	goto ax
ay:
	m.StepsLeft = b - 1
	c6 = Fn5615(m, P, Q, 4, 20)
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
	Fn10574(m, g)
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
	bm = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bm
	dI = *(*int32)(unsafe.Add(a, _consts[60]))
	X = bm
	Y = dI
	aA = az
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn5615(m, X, Y, 4, 20)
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
	Fn10574(m, h)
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
	bw = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bw
	el = *(*int32)(unsafe.Add(a, _consts[60]))
	ad = bw
	ae = el
	aH = aG
	goto aZ
a0:
	m.StepsLeft = b - 1
	en = Fn5615(m, ad, ae, 4, 20)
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
	Fn10574(m, i)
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
func Fn7604(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bn, bo, bp, bq, br, z, bs, bt, bu, bv, c, au, A, av, bw int32
	var bx, by, bz, bA, bB, bC, f, bD, aw, ax, ay, d, bE, bF, az, o int32
	var B, bG, aA, C, bH, bI, q, D, bJ, aB, bK, aC, aD, bL, bM, bN int32
	var bO, bP, aE, bQ, bR, Y, E, bS, bT, bU, bV, bW, bX, bY, aF, bZ int32
	var aG, b0, F, aH, G, b1, aI, b2, b3, Z, b4, b5, b6, b7, b8, b9 int32
	var ca, aJ, cb, cc, cd, aK, ce, aa, cf, r, cg, ch, aL, aM, aN, ab int32
	var ci, aO, aP, aQ, H, I, cj, ck, cl, cm, cn, co, aR, cp, cq, ac int32
	var J, cr, cs, ct, cu, cv, cw, cx, aS, cy, aT, cz, K, aU, L, cA int32
	var aV, cB, cC, ad, cD, cE, cF, cG, cH, cI, cJ, aW, cK, cL, cM, aX int32
	var aY, cN, ae, cO, af, N, cP, O, aZ, a0, ag, a1, e, l, a2, a3 int32
	var P, Q, R, cQ, cR, cS, a4, n, s, cT, cU, cV, cW, a5, cX, cY int32
	var a6, S, t, T, cZ, a7, ah, ai, c0, c1, U, c2, c3, c4, aj, V int32
	var ak, c5, a8, c6, c7, c8, c9, da, a9, db, dc, al, ba, dd, de, df int32
	var dg, dh, di, dj, bb, dk, dl, am, dm, an, ao, dn, bc, do, dp, dq int32
	var dr, ds, dt, du, dv, bd, dw, dx, dy, dz, dA, u, p, v, w, dB int32
	var be, bf, dC, dD, dE, dF, dG, ap, dH, dI, dJ, x, aq, bg, dK, dL int32
	var dM, dN, dO, dP, dQ, ar, dR, dS, W, bh, dT, bi, bj, dU, dV, dW int32
	var dX, as, dY, bk, dZ, d0, bl, bm, d1, d2, d3, d4, d5, d6, at, d7 int32
	var d8, d9, ea, eb, g, h, i, j, k, ec, ed, ee, ef, eg, eh, X int32
	var ei, ej, ek int32
	y = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	c = l0
	au = y
	A = y
	av = y
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	f = y
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	ay = au
	d = av
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	o = ay
	B = A
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	q = o
	D = B
t:
	bJ = m.G1
	if q != 0 {
		goto u
	}
	aB = 1
v:
	if aB != 0 {
		goto w
	}
	r = q
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	H = r
	I = D
z:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	ae = H
B:
	cO = m.G1
	if cO == 0 {
		n = ae
		s = I
		goto d
	}
	af = ae
	N = I
e:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	Q = af
	R = N
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	a4 = Q
F:
	n = a4
	s = R
d:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	cV = m.G1
	if cV == 0 {
		goto I
	}
J:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	a6 = c
L:
	S = a6
	t = n
	T = s
c:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	a7 = S
	ah = t
	ai = T
N:
	c0 = m.G1
	if c0 == 0 {
		goto O
	}
	U = a7
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	c4 = m.G1
	if c4 == 0 {
		goto S
	}
	aj = U
	V = ah
	ak = ai
T:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	dA = m.G1
	if dA == 0 {
		goto W
	}
	u = aj
	p = V
	v = ak
	w = d
b:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bs
	au = bv
	A = bt
	av = bu
	goto l
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = k
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = j
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	m.StepsLeft = b
	return 0
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto n
o:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ay = aw
	d = ax
	goto p
q:
	if c == 0 {
		goto aa
	}
	if c&3 != 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bF & 31
	o = az
	B = base.B2i32(20 < uint32(az))
	goto r
aa:
	S = c
	t = c
	T = A
	goto c
ab:
	S = c
	t = c
	T = A
	goto c
s:
	if B != 0 {
		af = o
		N = B
		goto e
	}
	aA = 0
	C = base.B2i32(int32(1)<<(uint(o)%32)&1098768 == aA)
	if C == aA {
		goto ac
	}
	bH = base.B2i32(o != 8)
	if o != 8 {
		af = bH
		N = C
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = bI
	D = C
	goto t
ac:
	S = c
	t = c
	T = C
	goto c
u:
	aB = bJ
	goto v
w:
	bK = m.G1
	aC = 0
	if base.B2i32(bK == aC)|base.B2i32(f == aC) != 0 {
		goto ad
	}
	aa = q
ae:
	cf = m.G1
	if cf == 0 {
		n = aa
		s = D
		goto d
	}
	r = aa
	goto x
ad:
	aD = 0
	bL = m.G1
	if bL == 2 {
		goto af
	}
	Y = aD
	E = c
ag:
	bS = m.G1
	if bS == 2 {
		goto ah
	}
	aF = aD
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
	G = E
ak:
	b1 = m.G1
	aI = 0
	if base.B2i32(b1 == aI)|base.B2i32(aF == aI) != 0 {
		goto al
	}
	Z = G
am:
	b4 = m.G1
	if b4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		g = c
		h = q
		i = D
		j = d
		k = 0
		goto a
	}
	aa = aK
	goto ae
af:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Y = bQ
	E = bR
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
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Y
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = G
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	aK = 0
	goto f
ah:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aF = bY
	goto ai
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if aG&32768 == 0 {
		goto ap
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	F = b0
aq:
	if 4 < uint32(F) {
		goto g
	}
	if uint32(F) <= 2 {
		goto g
	}
	aH = F<<3 + 20
ar:
	G = aH
	goto ak
g:
	aH = 40
	goto ar
ap:
	F = int32(uint32(aG)>>16) & 15
	goto aq
al:
	m.StepsLeft = b - 1
	b2 = Fn5616(m, Y, 8, G)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ao
	}
	Z = b2
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(Z+12))) = 2
	aK = Z
	goto f
y:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aL = 0
	aM = base.B2i32(ch&8220 == aL)
	if aM == aL {
		goto as
	}
	aP = r
	aQ = aM
at:
	H = aP
	I = aQ
	goto z
as:
	aN = r
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	aO = ci & 8220
	if aO != 0 {
		aN = ab
		goto au
	}
	aP = ab
	aQ = aO
	goto at
A:
	ck = m.G1
	if ck == 2 {
		goto av
	}
	ac = H
	J = c
aw:
	cr = m.G1
	if cr == 2 {
		goto ax
	}
	aS = 0
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	L = J
aA:
	cA = m.G1
	aV = 0
	if base.B2i32(cA == aV)|base.B2i32(aS == aV) != 0 {
		goto aB
	}
	ad = L
aC:
	cD = m.G1
	if cD == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = 1
	cN = m.G1
	if cN == aY {
		g = c
		h = H
		i = I
		j = d
		k = aY
		goto a
	}
	ae = aX
	goto B
av:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aR)))
	cq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ac = cp
	J = cq
	goto aw
aE:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ac
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = L
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aX = 0
	goto h
ax:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto ay
az:
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if aT&32768 == 0 {
		goto aF
	}
	cz = *(*int32)(unsafe.Add(a, uint32(J+28)))
	K = cz
aG:
	if 4 < uint32(K) {
		goto i
	}
	if uint32(K) <= 2 {
		goto i
	}
	aU = K<<3 + 20
aH:
	L = aU
	goto aA
i:
	aU = 40
	goto aH
aF:
	K = int32(uint32(aT)>>16) & 15
	goto aG
aB:
	m.StepsLeft = b - 1
	cB = Fn5616(m, ac, 8, L)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aE
	}
	ad = cB
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(ad+12))) = 2
	aX = ad
	goto h
C:
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if O == 0 {
		goto aI
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aZ&8220 != 0 {
		goto aJ
	}
	e = O
	l = aZ
aK:
	if e == 0 {
		u = c
		p = e
		v = l
		w = d
		goto b
	}
	if e&3 != 0 {
		u = c
		p = e
		v = l
		w = d
		goto b
	}
	if l&31 != 2 {
		u = c
		p = e
		v = l
		w = d
		goto b
	}
	a2 = 8194
	if l&a2 == a2 {
		a7 = c
		ah = e
		ai = l
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+68)))
	if a3 != -1 {
		goto aL
	}
	P = 0
aM:
	if P == 0 {
		aj = c
		V = e
		ak = P
		goto T
	}
	Q = e
	R = P
	goto D
aI:
	u = c
	p = 0
	v = N
	w = d
	goto b
aJ:
	a0 = O
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a1&8220 != 0 {
		a0 = ag
		goto aN
	}
	e = ag
	l = a1
	goto aK
aL:
	P = a3
	goto aM
E:
	m.StepsLeft = b - 1
	cR = m.T0[R].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = c
		h = Q
		i = R
		j = d
		k = 2
		goto a
	}
	a4 = cR
	goto F
G:
	m.StepsLeft = b - 1
	Fn7599(m, n, c)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = c
		h = n
		i = s
		j = d
		k = 3
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto J
K:
	a5 = 1
	m.StepsLeft = b - 1
	cX = Fn10848(m, n, 3329, a5, d)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == a5 {
		g = c
		h = n
		i = s
		j = d
		k = 4
		goto a
	}
	a6 = cX
	goto L
M:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
O:
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = c1
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5050(m, U, 25192562, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = U
		h = ah
		i = ai
		j = d
		k = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a8 = 0
	c6 = m.G1
	if c6 == 2 {
		goto aO
	}
	al = V
	ba = a8
aP:
	dd = m.G1
	if dd == 2 {
		goto aQ
	}
	bb = a8
aR:
	dk = m.G1
	if dk == 0 {
		goto aS
	}
	an = al
	ao = ba
aT:
	dn = m.G1
	bc = 0
	if base.B2i32(dn == bc)|base.B2i32(bb == bc) != 0 {
		goto aU
	}
aV:
	dp = m.G1
	if dp == 0 {
		goto aW
	}
aX:
	dz = m.G1
	if dz == 1 {
		g = aj
		h = V
		i = ak
		j = d
		k = 6
		goto a
	}
	goto V
aO:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 8
	da = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(a9)))
	dc = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	al = db
	ba = dc
	goto aP
aY:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = an
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ao
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	goto aX
aQ:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bb = dj
	goto aR
aS:
	dl = m.G0
	am = dl - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	an = dm
	ao = am
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5050(m, an, 25385896, ao)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aY
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	be = 2
	bf = 0
	dC = m.G1
	if dC == be {
		goto aZ
	}
	x = p
	aq = be
	bg = bf
a0:
	dK = m.G1
	if dK == 2 {
		goto a1
	}
	ar = bf
a2:
	dR = m.G1
	dS = m.G1
	if dS != 0 {
		goto a3
	}
	W = base.B2i32(x != 10)
a4:
	if W != 0 {
		goto a5
	}
	bh = 1
a6:
	if bh != 0 {
		goto a7
	}
a8:
	dW = m.G1
	if dW == 0 {
		goto a9
	}
	as = W
ba:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(ar == 1) != 0 {
		goto bb
	}
bc:
	d0 = m.G1
	if d0 == 0 {
		goto bd
	}
be:
	ea = m.G1
	if ea == 1 {
		g = u
		h = p
		i = v
		j = w
		k = 7
		goto a
	}
	goto Y
aZ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 12
	dG = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(ap)))
	dI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	x = dH
	aq = dI
	bg = dJ
	goto a0
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bm
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bl
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto be
a1:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	ar = dQ
	goto a2
a3:
	W = bg
	goto a4
a5:
	bh = dR
	goto a6
a7:
	dT = m.G1
	bi = 0
	if base.B2i32(dT == bi)|base.B2i32(ar == bi) != 0 {
		goto bf
	}
bg:
	dV = m.G1
	if dV == 0 {
		goto bh
	}
	goto a8
bf:
	bj = 0
	m.StepsLeft = b - 1
	Fn5080(m, 25280699, bj)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		bl = W
		bm = bj
		goto j
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	dX = Fn5094(m, x)
	a = m.M
	b = m.StepsLeft
	as = dX
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5093(m, x, as, aq)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dZ = m.G1
	if dZ == bk {
		bl = as
		bm = bk
		goto j
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7753(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, q, r, W int32
	var e, E, F, aL, aM, aN, aO, aP, aQ, aR, f, aS, aT, t, aU, X int32
	var aV, aW, G, aX, aY, u, aZ, a0, a1, a2, a3, a4, Y, a5, a6, v int32
	var H, a7, a8, a9, ba, bb, bc, bd, be, Z, bf, bg, aa, bh, bi, bj int32
	var bk, bl, bm, bn, ab, bo, bp, bq, ac, ad, br, d, bs, w, bt, ae int32
	var af, ag, I, bu, bv, bw, ah, bx, by, x, bz, bA, bB, bC, bD, bE int32
	var ai, bF, bG, y, J, bH, bI, bJ, bK, bL, bM, bN, bO, aj, bP, bQ int32
	var ak, bR, bS, bT, bU, bV, bW, bX, al, bY, bZ, b0, am, b1, c, b2 int32
	var b3, an, ao, ap, K, b4, b5, b6, aq, b7, ar, b8, b9, L, as, ca int32
	var cb, N, at, cc, O, cd, P, l, n, au, av, aw, Q, R, ax, z int32
	var s, ce, cf, A, cg, ch, ci, B, C, cj, ck, D, cl, cm, cn, S int32
	var T, U, V, co, ay, az, g, h, i, j, cp, cq, cr, cs, ct, cu int32
	var o, cv, cw, cx int32
	p = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	q = l0
	r = l1
	W = p
	e = p
	E = p
	F = p
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	f = p
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	t = W
l:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(f == X) != 0 {
		goto m
	}
	G = t
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	u = G
p:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	d = u
r:
	bs = m.G1
	if bs != 0 {
		goto s
	}
	w = base.B2i32(d == 0)
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	I = w
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	ah = I
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	x = ah
z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	c = e
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	K = x
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	aq = K
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	z = aq
	s = c
b:
	ce = m.G1
	if ce == 0 {
		goto H
	}
	A = z
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	B = A
	C = s
c:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	D = B
N:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	cn = m.G1
	if cn == 0 {
		goto Q
	}
	S = D
	T = r
	U = E
	V = F
d:
	co = m.G1
	if co == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = aF
	r = aK
	W = aG
	e = aH
	E = aI
	F = aJ
	goto h
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = j
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
	m.StepsLeft = b
	return 0
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto j
k:
	aT = *(*int32)(unsafe.Add(a, _consts[61]))
	t = aT
	goto l
m:
	m.StepsLeft = b - 1
	aV = Fn7612(m, r, t)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = q
		h = t
		i = e
		j = 0
		goto a
	}
	G = aV
	goto n
o:
	if G != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[62]))
		u = aY
		goto p
	}
	m.StepsLeft = b
	return 2
q:
	a0 = m.G1
	if a0 == 2 {
		goto S
	}
	v = q
	H = u
T:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto U
	}
	Z = 0
V:
	if base.B2i32(a7 == 0)|base.B2i32(Z == 0) != 0 {
		goto W
	}
	aa = v
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = 1
	br = m.G1
	if br == ad {
		g = q
		h = u
		i = e
		j = ad
		goto a
	}
	d = ac
	goto r
S:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	v = a5
	H = a6
	goto T
Z:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	ac = 0
	goto e
U:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = be
	goto V
W:
	m.StepsLeft = b - 1
	bf = Fn10656(m, v, H, 2)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto Z
	}
	aa = bf
	goto X
Y:
	ac = aa
	goto e
s:
	w = q
	goto t
u:
	if w != 0 {
		z = w
		s = e
		goto b
	}
	ae = d & 3
	if ae != 0 {
		z = ae
		s = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = base.B2i32(af&31 != 5)
	if af&31 != 5 {
		z = ag
		s = e
		goto b
	}
	I = ag
	goto v
w:
	m.StepsLeft = b - 1
	bv = Fn5412(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		g = I
		h = d
		i = e
		j = 2
		goto a
	}
	ah = bv
	goto x
y:
	by = *(*int32)(unsafe.Add(a, _consts[62]))
	x = by
	goto z
A:
	bA = m.G1
	if bA == 2 {
		goto aa
	}
	y = r
	J = x
ab:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto ac
	}
	aj = 0
ad:
	if base.B2i32(bH == 0)|base.B2i32(aj == 0) != 0 {
		goto ae
	}
	ak = y
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b1 = m.G1
	if b1 == 1 {
		g = x
		h = d
		i = e
		j = 3
		goto a
	}
	c = am
	goto B
aa:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	bG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = bF
	J = bG
	goto ab
ah:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(al))) = y
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	am = 0
	goto f
ac:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aj = bO
	goto ad
ae:
	m.StepsLeft = b - 1
	bP = Fn10656(m, y, J, 2)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ah
	}
	ak = bP
	goto af
ag:
	am = ak
	goto f
C:
	b3 = base.B2i32(c == 0)
	if c == 0 {
		B = b3
		C = c
		goto c
	}
	an = c & 3
	if an != 0 {
		B = an
		C = c
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = base.B2i32(ao&31 != 5)
	if ao&31 != 5 {
		B = ap
		C = c
		goto c
	}
	K = ap
	goto D
E:
	m.StepsLeft = b - 1
	b5 = Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = K
		h = d
		i = c
		j = 4
		goto a
	}
	aq = b5
	goto F
G:
	ar = d + 16
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b8&32 != 0 {
		goto ai
	}
	L = ar
aj:
	as = c + 16
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ca&32 != 0 {
		goto ak
	}
	N = as
al:
	at = 12
	cc = *(*int32)(unsafe.Add(a, uint32(c+at)))
	O = cc + N
	cd = *(*int32)(unsafe.Add(a, uint32(d+at)))
	P = cd + L
	l = N
	n = L
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(n) {
		S = l
		T = n
		U = O
		V = P
		goto d
	}
	if uint32(O) <= uint32(l) {
		S = l
		T = n
		U = O
		V = P
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aw = 1
	if au != 47 {
		goto an
	}
	Q = 0
ao:
	if av != 47 {
		goto ap
	}
	R = 0
aq:
	if Q == R {
		l = l + aw
		n = n + aw
		goto am
	}
	if uint32(R) < uint32(Q) {
		goto ar
	}
	ax = 3
as:
	m.StepsLeft = b
	return ax
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	L = b9
	goto aj
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(as)))
	N = cb
	goto al
an:
	Q = au
	goto ao
ap:
	R = av
	goto aq
ar:
	ax = -1
	goto as
H:
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	A = cf
	goto I
J:
	m.StepsLeft = b - 1
	Fn5050(m, A, 25246430, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		g = A
		h = d
		i = s
		j = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ck
	goto N
O:
	m.StepsLeft = b - 1
	Fn5050(m, D, 25246430, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = D
		h = d
		i = C
		j = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if uint32(S) < uint32(U) {
		goto at
	}
	ay = 1
au:
	if uint32(T) < uint32(V) {
		goto av
	}
	az = ay
aw:
	m.StepsLeft = b
	return az
at:
	ay = -1
	goto au
av:
	az = 3
	goto aw
}
func Fn7761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cu, cv, cw, cx, cy, j, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var bm, d, f, G, C, g, D, k, y, cI, cJ, cK, cL, cM, cN, cO int32
	var h, cP, K, cQ, bn, bo, aH, cR, bp, cS, cT, aI, cU, L, cV, bq int32
	var cW, cX, cY, cZ, c0, br, c1, c2, W, bs, c3, aJ, c4, c5, c6, c7 int32
	var c8, c9, da, db, bt, dc, dd, aK, de, bu, df, dg, aL, dh, di, dj int32
	var dk, dl, dm, bv, dn, do, dp, bw, bx, dq, l, dr, ds, dt, E, du int32
	var X, Y, dv, by, aM, N, e, c, dw, bz, dx, dy, dz, dA, dB, aN int32
	var dC, dD, dE, Z, aO, aa, dF, dG, dH, dI, dJ, dK, dL, aP, dM, bA int32
	var dN, dO, ab, dP, bB, dQ, dR, bC, bD, dS, dT, dU, dV, dW, dX, aQ int32
	var dY, dZ, d0, bE, d1, z, d2, H, d3, d4, d5, d6, d7, O, d8, d9 int32
	var ea, eb, ec, bF, bG, bH, aR, ac, ed, ee, ef, eg, eh, ei, ej, ad int32
	var ek, el, bI, em, en, P, ae, af, eo, bJ, ep, bK, eq, er, aS, es int32
	var ag, et, bL, ah, eu, ev, bM, ew, Q, ex, bN, bO, aT, aU, ey, ez int32
	var eA, bP, eB, bQ, eC, aV, aW, aX, aY, eD, eE, eF, eG, eH, eI, R int32
	var eJ, eK, eL, bR, eM, A, eN, ai, eO, bS, B, aZ, a0, eP, a1, eQ int32
	var eR, eS, eT, eU, S, eV, eW, eX, eY, eZ, aj, I, ak, bT, bU, e0 int32
	var e1, e2, e3, e4, e5, e6, bV, e7, e8, a2, a3, e9, a4, F, bW, fa int32
	var fb, a5, fc, al, fd, fe, ff, bX, fg, am, fh, bY, a6, fi, fj, fk int32
	var fl, fm, fn, fo, T, fp, fq, fr, bZ, fs, i, ft, an, fu, ao, U int32
	var fv, fw, fx, fy, fz, fA, a7, fB, fC, fD, ap, a8, aq, fE, fF, fG int32
	var fH, fI, fJ, fK, a9, fL, b0, fM, fN, ar, fO, b1, fP, fQ, b2, b3 int32
	var fR, fS, fT, fU, fV, fW, ba, fX, fY, fZ, b4, f0, as, f1, f2, f3 int32
	var b5, b6, bb, f4, b7, at, f5, bc, b8, b9, au, J, ca, cb, cc, cd int32
	var bd, be, bf, f6, ce, f7, f8, f9, ga, gb, cf, gc, gd, av, cg, ge int32
	var gf, gg, gh, gi, gj, gk, ch, gl, gm, aw, ax, gn, ci, gp, gq, cj int32
	var gr, gs, gt, gu, gv, gw, gx, ck, gy, gz, gA, cl, gB, bg, gC, ay int32
	var az, aA, aB, aC, aD, aE, aF, gD, cm, gE, gF, gG, gH, gI, bh, gJ int32
	var gK, gL, V, bi, cn, gM, gN, gO, gP, gQ, gR, gS, bj, gT, gU, aG int32
	var co, gV, cp, cq, gW, gX, gY, gZ, bk, g0, cr, g1, g2, cs, ct, g3 int32
	var g4, g5, g6, g7, g8, bl, g9, ha, hb, hc, hd, n, o, p, q, r int32
	var s, t, u, v, he, hf, hg, hh, hi, hj, w, hk, hl, hm int32
	x = 0
	cu = m.G1
	if cu == 2 {
		goto q
	}
	bm = l0
	d = l1
	f = x
	G = x
	C = x
	g = x
	D = x
	k = x
	y = x
r:
	cI = m.G1
	if cI == 2 {
		goto s
	}
	h = x
t:
	cP = m.G1
	if cP != 0 {
		goto u
	}
	K = base.B2i32(d == 0)
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	aH = K
x:
	cR = m.G1
	bp = 0
	if base.B2i32(cR == bp)|base.B2i32(h == bp) != 0 {
		goto y
	}
	aI = aH
z:
	cU = m.G1
	if cU != 0 {
		goto A
	}
	L = d + 16
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	l = D
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
	N = aI
	e = L
	c = C
F:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	z = y
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	A = k
J:
	eN = m.G1
	if eN != 0 {
		goto K
	}
	ai = base.B2i32(uint32(c) <= uint32(e))
L:
	eO = m.G1
	if eO == 0 {
		goto M
	}
	bS = ai
N:
	B = bS
	aZ = f
	a0 = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	i = aZ
Q:
	ft = m.G1
	if ft != 0 {
		goto R
	}
	an = base.B2i32(uint32(i) <= uint32(B))
S:
	fu = m.G1
	if fu == 0 {
		goto T
	}
	ao = B
	U = an
U:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	as = ao
W:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
	b5 = as
Y:
	b6 = b5
	bb = U
Z:
	f4 = m.G1
	if f4 == 0 {
		goto aa
	}
	cb = b6
	cc = i
	cd = bb
ab:
	bd = cb
	be = cc
	bf = cd
ac:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
	bg = bd
ae:
	gC = m.G1
	if gC == 0 {
		goto af
	}
	ay = bg
	az = be
	aA = e
	aB = c
	aC = bf
	aD = l
	aE = A
	aF = z
b:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
ah:
	hd = m.G1
	if hd == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 36
	cy = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bm = cz
	d = cH
	f = cA
	G = cB
	C = cC
	g = cD
	D = cE
	k = cF
	y = cG
	goto r
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = v
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 36
	m.StepsLeft = b
	return 0
s:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	h = cO
	goto t
u:
	K = bm
	goto v
w:
	if K != 0 {
		ay = K
		az = f
		aA = G
		aB = C
		aC = g
		aD = D
		aE = k
		aF = y
		goto b
	}
	if d&3 != 0 {
		ay = K
		az = f
		aA = G
		aB = C
		aC = g
		aD = D
		aE = k
		aF = y
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = base.B2i32(bn&31 != 5)
	if bn&31 != 5 {
		ay = bo
		az = f
		aA = G
		aB = C
		aC = g
		aD = D
		aE = k
		aF = y
		goto b
	}
	aH = bo
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn5412(m, d)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		n = aH
		o = f
		p = G
		q = C
		r = g
		s = D
		t = k
		u = y
		v = 0
		goto a
	}
	aI = cS
	goto z
A:
	L = G
	goto B
C:
	bq = 0
	cW = m.G1
	if cW == 2 {
		goto aj
	}
	W = d
	bs = bq
ak:
	c3 = m.G1
	if c3 != 0 {
		goto al
	}
	aJ = 0
am:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto an
	}
	bt = bq
ao:
	if base.B2i32(c4 == 0)|base.B2i32(bt == 0) != 0 {
		goto ap
	}
	aK = W
aq:
	de = m.G1
	if de == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = 1
	dq = m.G1
	if dq == bx {
		n = aI
		o = f
		p = L
		q = C
		r = g
		s = D
		t = k
		u = y
		v = bx
		goto a
	}
	l = bw
	goto D
as:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = W
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aJ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	bw = 0
	goto d
aj:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(br)))
	c2 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	W = c1
	bs = c2
	goto ak
al:
	aJ = bs
	goto am
an:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bt = db
	goto ao
ap:
	m.StepsLeft = b - 1
	dc = Fn4575(m, W)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto as
	}
	aK = dc
	goto aq
ar:
	if aK < 0 {
		aL = aJ
		goto e
	}
	bu = aK & 16777215
	df = *(*int32)(unsafe.Add(a, _consts[21]))
	if df <= bu {
		aL = 0
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bu<<4)+uint32(_consts[22])))
	aL = dg
e:
	bw = aL
	goto d
E:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ds&32 != 0 {
		goto at
	}
	E = L
au:
	du = *(*int32)(unsafe.Add(a, uint32(d+12)))
	X = E + du
	if uint32(X) <= uint32(E) {
		aM = E
		goto f
	}
	Y = E
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dv != 47 {
		aM = Y
		goto f
	}
	by = Y + 1
	if by != X {
		Y = by
		goto av
	}
	aM = X
f:
	N = aM - E
	e = E
	c = X
	goto F
at:
	dt = *(*int32)(unsafe.Add(a, uint32(L)))
	E = dt
	goto au
G:
	bz = 0
	dx = m.G1
	if dx == 2 {
		goto aw
	}
	Z = d
	aO = bz
	aa = N
ax:
	dF = m.G1
	if dF == 2 {
		goto ay
	}
	aP = bz
az:
	dM = m.G1
	bA = 0
	if base.B2i32(dM == bA)|base.B2i32(aP == bA) != 0 {
		goto aA
	}
	ab = aa
aB:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aP == 1) != 0 {
		goto aC
	}
aD:
	dR = m.G1
	if dR == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d1 = m.G1
	if d1 == 1 {
		n = N
		o = f
		p = e
		q = c
		r = g
		s = l
		t = k
		u = y
		v = 2
		goto a
	}
	z = bE
	goto H
aw:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aN)))
	dD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	Z = dC
	aO = dD
	aa = dE
	goto ax
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bD
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Z
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bC
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	bE = 0
	goto g
ay:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aP = dL
	goto az
aA:
	m.StepsLeft = b - 1
	dN = Fn9605(m, Z, aO, aa)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bC = aa
		bD = 0
		goto h
	}
	ab = dN
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9585(m, ab, Z)
	a = m.M
	b = m.StepsLeft
	bB = 1
	dQ = m.G1
	if dQ == bB {
		bC = ab
		bD = bB
		goto h
	}
	goto aD
aE:
	bE = ab
	goto g
I:
	H = 0
	d3 = m.G1
	if d3 == 2 {
		goto aF
	}
	bF = H
	bG = H
	bH = H
	aR = H
	ac = H
aG:
	ed = m.G1
	if ed == 2 {
		goto aH
	}
	ad = H
aI:
	ek = m.G1
	if ek == 0 {
		goto aJ
	}
	P = bF
	ae = bG
	af = bH
aK:
	eo = m.G1
	if ae != 0 {
		goto aL
	}
	bJ = 1
aM:
	if bJ != 0 {
		goto aN
	}
	ag = P
aO:
	et = m.G1
	if et == 0 {
		goto aP
	}
	ah = ae
aQ:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(ad == 1) != 0 {
		goto aR
	}
	Q = ag
aS:
	ex = m.G1
	if ex == 0 {
		goto aT
	}
	aT = ah
	aU = ac
aU:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(ad == 2) != 0 {
		goto aV
	}
	bP = aR
aW:
	eB = m.G1
	if eB == 0 {
		goto aX
	}
aY:
	bQ = Q
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		n = N
		o = f
		p = e
		q = c
		r = g
		s = l
		t = k
		u = z
		v = 3
		goto a
	}
	A = bR
	goto J
aF:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 20
	d7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(O)))
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bF = d8
	bG = ec
	bH = d9
	aR = eb
	ac = ea
	goto aG
c:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aY
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aV
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aR
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	bR = 0
	goto i
aH:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ad = ej
	goto aI
aJ:
	el = m.G0
	bI = el - 16
	m.G0 = bI
	em = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	en = Fn5769(m, 24)
	a = m.M
	b = m.StepsLeft
	P = em
	ae = base.B2i32(en == 0)
	af = bI
	goto aK
aL:
	bJ = eo
	goto aM
aN:
	ep = m.G1
	bK = 0
	if base.B2i32(ep == bK)|base.B2i32(ad == bK) != 0 {
		goto a1
	}
	aS = P
a2:
	es = m.G1
	if es == 0 {
		bQ = aS
		goto aZ
	}
	ag = aS
	goto aO
a1:
	m.StepsLeft = b - 1
	eq = Fn5616(m, P, 8199, 24)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		aV = P
		aW = ae
		aX = ac
		aY = 0
		goto c
	}
	aS = eq
	goto a2
aP:
	m.StepsLeft = b - 1
	bL = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bL
	ah = bL
	goto aQ
aR:
	m.StepsLeft = b - 1
	ev = Fn5615(m, ah, ag, 7, 24)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ew = m.G1
	if ew == bM {
		aV = ag
		aW = ah
		aX = ac
		aY = bM
		goto c
	}
	Q = ev
	goto aS
aT:
	bN = Q + 20
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = Q + 12
	*(*int64)(unsafe.Add(a, uint32(bO))) = 0
	aT = bN
	aU = bO
	goto aU
aV:
	m.StepsLeft = b - 1
	ez = Fn5713(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		aV = Q
		aW = aT
		aX = aU
		aY = 2
		goto c
	}
	bP = ez
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP
	goto aY
a0:
	m.G0 = af + 16
	bR = bQ
	goto i
K:
	ai = N
	goto L
M:
	if ai != 0 {
		bd = ai
		be = f
		bf = g
		goto ac
	}
	bS = e
	goto N
P:
	a1 = 0
	eQ = m.G1
	if eQ == 2 {
		goto a3
	}
	aj = B
	I = c
	ak = l
	bT = a1
	bU = a1
a4:
	e0 = m.G1
	if e0 == 2 {
		goto a5
	}
	bV = a1
a6:
	e7 = m.G1
	if e7 == 0 {
		goto a7
	}
	a2 = bT
	a3 = bU
a8:
	e9 = m.G1
	if e9 == 0 {
		goto a9
	}
	a4 = a3
ba:
	F = aj
	bW = a2
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = m.G1
	if fa == 0 {
		goto bc
	}
	a5 = bW
bd:
	fc = m.G1
	al = 0
	fd = m.G1
	if base.B2i32(a4&base.B2i32(fc == al) == al)&(base.B2i32(fd == al)|base.B2i32(bV == al)) != 0 {
		goto be
	}
	bX = a5
bf:
	fg = m.G1
	if fg == 0 {
		goto bg
	}
	bY = F
bh:
	a6 = bY
j:
	fi = m.G1
	if fi == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fs = m.G1
	if fs == 1 {
		n = B
		o = aZ
		p = e
		q = c
		r = a0
		s = l
		t = A
		u = z
		v = 4
		goto a
	}
	i = bZ
	goto Q
a3:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	eW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(S)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aj = eV
	I = eZ
	ak = eW
	bT = eX
	bU = eY
	goto a4
bj:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(T))) = F
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a4
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
	bZ = 0
	goto k
a5:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bV = e6
	goto a6
a7:
	m.StepsLeft = b - 1
	e8 = Fn4571(m, ak)
	a = m.M
	b = m.StepsLeft
	a2 = e8
	a3 = base.B2i32(uint32(I) <= uint32(aj))
	goto a8
a9:
	if a3 != 0 {
		a6 = aj
		goto j
	}
	a4 = base.B2i32(uint32(a2) < 3)
	goto ba
bc:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if fb == 47 {
		a6 = F
		goto j
	}
	a5 = 1
	goto bd
be:
	m.StepsLeft = b - 1
	fe = Fn4618(m, F, I, ak)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto bj
	}
	bX = fe
	goto bf
bg:
	am = F + bX
	fh = base.B2i32(uint32(am) < uint32(I))
	if uint32(am) < uint32(I) {
		F = am
		bW = fh
		goto bb
	}
	bY = am
	goto bh
bi:
	bZ = a6
	goto k
R:
	an = a0
	goto S
T:
	if an != 0 {
		b6 = B
		bb = an
		goto Z
	}
	ao = i - B
	U = B - e
	goto U
V:
	fw = m.G1
	if fw == 2 {
		goto bk
	}
	ap = d
	a8 = U
	aq = ao
bl:
	fE = m.G1
	if fE == 2 {
		goto bm
	}
	a9 = 0
bn:
	fL = m.G1
	b0 = 0
	if base.B2i32(fL == b0)|base.B2i32(a9 == b0) != 0 {
		goto bo
	}
	ar = aq
bp:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(a9 == 1) != 0 {
		goto bq
	}
br:
	fQ = m.G1
	if fQ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f0 = m.G1
	if f0 == 1 {
		n = ao
		o = i
		p = e
		q = c
		r = U
		s = l
		t = A
		u = z
		v = 5
		goto a
	}
	as = b4
	goto W
bk:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(a7)))
	fC = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ap = fB
	a8 = fC
	aq = fD
	goto bl
m:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = b3
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ap
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = b2
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 12
	b4 = 0
	goto l
bm:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	a9 = fK
	goto bn
bo:
	m.StepsLeft = b - 1
	fM = Fn9605(m, ap, a8, aq)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		b2 = aq
		b3 = 0
		goto m
	}
	ar = fM
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn9585(m, ar, ap)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fP = m.G1
	if fP == b1 {
		b2 = ar
		b3 = b1
		goto m
	}
	goto br
bs:
	b4 = ar
	goto l
X:
	m.StepsLeft = b - 1
	f2 = Fn3998(m, A, as)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		n = as
		o = i
		p = e
		q = c
		r = U
		s = l
		t = A
		u = z
		v = 6
		goto a
	}
	b5 = f2
	goto Y
aa:
	if uint32(c) <= uint32(i) {
		au = bb
		J = i
		goto n
	}
	b7 = c - i
	at = i
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bc = base.B2i32(f5 == 47)
	if bc == 0 {
		au = bc
		J = at
		goto n
	}
	b8 = 1
	b9 = b7 - b8
	if b9 != 0 {
		b7 = b9
		at = at + b8
		goto bt
	}
	au = bc
	J = c
n:
	ca = base.B2i32(uint32(J) < uint32(c))
	if uint32(J) < uint32(c) {
		B = J
		aZ = ca
		a0 = au
		goto O
	}
	cb = J
	cc = ca
	cd = au
	goto ab
ad:
	ce = 0
	f7 = m.G1
	if f7 == 2 {
		goto bu
	}
	av = A
	cg = ce
bv:
	ge = m.G1
	if ge == 2 {
		goto bw
	}
	ch = ce
bx:
	gl = m.G1
	if gl == 0 {
		goto by
	}
	ax = cg
bz:
	gn = m.G1
	ci = 0
	if base.B2i32(gn == ci)|base.B2i32(ch == ci) != 0 {
		goto bA
	}
	cj = av
bB:
	gr = m.G1
	if gr == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gB = m.G1
	if gB == 1 {
		n = bd
		o = be
		p = e
		q = c
		r = bf
		s = l
		t = A
		u = z
		v = 7
		goto a
	}
	bg = cl
	goto ae
bu:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 8
	gb = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cf)))
	gd = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	av = gc
	cg = gd
	goto bv
bD:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = av
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ax
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 8
	cl = 0
	goto o
bw:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ch = gk
	goto bx
by:
	gm = m.G0
	aw = gm - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	ax = aw
	goto bz
bA:
	m.StepsLeft = b - 1
	gp = Fn3980(m, 2, ax)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bD
	}
	cj = gp
	goto bB
bC:
	m.G0 = ax + 16
	cl = cj
	goto o
af:
	m.StepsLeft = b
	return bg
ag:
	cm = 0
	gE = m.G1
	if gE == 2 {
		goto bE
	}
	V = d
	bi = 5
	cn = cm
bF:
	gM = m.G1
	if gM == 2 {
		goto bG
	}
	bj = cm
bH:
	gT = m.G1
	gU = m.G1
	if gU != 0 {
		goto bI
	}
	aG = base.B2i32(V != 10)
bJ:
	if aG != 0 {
		goto bK
	}
	co = 1
bL:
	if co != 0 {
		goto bM
	}
bN:
	gY = m.G1
	if gY == 0 {
		goto bO
	}
	bk = aG
bP:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(bj == 1) != 0 {
		goto bQ
	}
bR:
	g2 = m.G1
	if g2 == 0 {
		goto bS
	}
bT:
	hc = m.G1
	if hc == 1 {
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aD
		t = aE
		u = aF
		v = 8
		goto a
	}
	goto ah
bE:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	gK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	V = gJ
	bi = gK
	cn = gL
	goto bF
p:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = ct
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = V
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cs
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 12
	goto bT
bG:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	bj = gS
	goto bH
bI:
	aG = cn
	goto bJ
bK:
	co = gT
	goto bL
bM:
	gV = m.G1
	cp = 0
	if base.B2i32(gV == cp)|base.B2i32(bj == cp) != 0 {
		goto bU
	}
bV:
	gX = m.G1
	if gX == 0 {
		goto bW
	}
	goto bN
bU:
	cq = 0
	m.StepsLeft = b - 1
	Fn5080(m, 25280699, cq)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		cs = aG
		ct = cq
		goto p
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	gZ = Fn5094(m, V)
	a = m.M
	b = m.StepsLeft
	bk = gZ
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5093(m, V, bk, bi)
	a = m.M
	b = m.StepsLeft
	cr = 1
	g1 = m.G1
	if g1 == cr {
		cs = bk
		ct = cr
		goto p
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, e, x, F, j, G, y, H, I, h, k, aq, ar, as, at, au int32
	var av, aw, i, ax, L, ay, az, t, aA, u, aB, z, aC, N, aD, J int32
	var aE, aF, aG, v, aH, w, aI, A, aJ, aK, O, aL, P, aM, B, C int32
	var aN, Q, aO, aP, c, aQ, R, S, T, K, U, V, W, aR, aS, D int32
	var X, E, aT, aU, aV, d, aW, Y, aX, aY, l, n, o, p, q, r int32
	var aZ, a0, a1, a2, a3, a4, g, a5, a6, a7 int32
	var Z, a8, a9, aa, ba, bb int64
	s = 0
	ab = m.G1
	if ab == 2 {
		goto b
	}
	e = l0
	x = l1
	F = l2
	j = l3
	G = l4
	y = l5
	H = s
	I = s
	h = s
	k = s
c:
	aq = m.G1
	if aq == 2 {
		goto d
	}
	i = s
e:
	ax = m.G1
	L = 0
	if base.B2i32(ax == L)|base.B2i32(i == L) != 0 {
		goto f
	}
	t = H
g:
	aA = m.G1
	if aA != 0 {
		goto h
	}
	u = base.B2i32(t == 0)
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	z = t
k:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
m:
	J = z
n:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto o
	}
	v = J
p:
	aH = m.G1
	if aH != 0 {
		goto q
	}
	w = base.B2i32(v == 0)
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	A = v
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(i == 3) != 0 {
		goto u
	}
v:
	O = A
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	B = O
	C = k
y:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 4) != 0 {
		goto z
	}
	c = B
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	D = e
	X = w
	E = h
C:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 5) != 0 {
		goto D
	}
	d = D
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 40
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = *(*int32)(unsafe.Add(a, uint32(f)+28))
	an = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ag
	x = ap
	F = ah
	j = ai
	G = aj
	y = ak
	H = al
	I = am
	h = an
	k = ao
	goto c
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = r
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = q
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 40
	m.StepsLeft = b
	return 0
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	i = aw
	goto e
f:
	m.StepsLeft = b - 1
	ay = Fn7948(m, e, x)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		l = e
		n = H
		o = I
		p = h
		q = k
		r = 0
		goto a
	}
	t = ay
	goto g
h:
	u = I
	goto i
j:
	if u != 0 {
		J = t
		goto n
	}
	z = t + 4
	goto k
l:
	m.StepsLeft = b - 1
	Fn7788(m, e, z, 25232984)
	a = m.M
	b = m.StepsLeft
	N = 1
	aD = m.G1
	if aD == N {
		l = e
		n = z
		o = u
		p = h
		q = k
		r = N
		goto a
	}
	goto m
o:
	m.StepsLeft = b - 1
	aF = Fn7948(m, e, j)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		l = e
		n = J
		o = u
		p = h
		q = k
		r = 2
		goto a
	}
	v = aF
	goto p
q:
	w = u
	goto r
s:
	if w != 0 {
		O = v
		goto w
	}
	A = v + 4
	goto t
u:
	m.StepsLeft = b - 1
	Fn7788(m, e, A, 25232984)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = e
		n = A
		o = w
		p = h
		q = k
		r = 3
		goto a
	}
	goto v
x:
	P = e + 204
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	B = aM
	C = P
	goto y
z:
	Q = 4
	m.StepsLeft = b - 1
	aO = Fn7380(m, B, 43, 36, Q)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		l = e
		n = B
		o = w
		p = h
		q = C
		r = Q
		goto a
	}
	c = aO
	goto A
B:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(c+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	R = 12
	a8 = *(*int64)(unsafe.Add(a, uint32(j+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = a8
	S = 4
	T = j + S
	a9 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(c+S))) = a9
	K = e + 208
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = U + V
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = V
	*(*int32)(unsafe.Add(a, uint32(c+24))) = j
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = U
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aR&32767 | W<<15
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aS
	X = W
	E = K
	goto C
D:
	m.StepsLeft = b - 1
	aU = Fn7380(m, D, 37, 36, 4)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		l = D
		n = c
		o = X
		p = E
		q = C
		r = 5
		goto a
	}
	d = aU
	goto E
F:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aa
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 9472
	ba = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bb
	*(*int32)(unsafe.Add(a, uint32(d+32))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = F
	*(*int32)(unsafe.Add(a, uint32(d+24))) = x
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = Y
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aX&32767 | aY<<15
	m.StepsLeft = b
	return d
}
func Fn8000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, d, e, b, i, j, f, k int32
	if l1 == -1 {
	} else {
		c = l0 + 240
		g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
		h = g & 65471
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
		d = l0 + 40
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		b = e - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		if uint32(b) <= uint32(i) {
		} else {
			j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if j != 10 {
			} else {
				f = e - 2
				k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				if k != 13 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+40))) = f
				}
			}
		}
	}
	return
}
func Fn8078(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aD, aE, aF, aG, aH, l, aI, aJ, aK, aL, aM, ac, ad, ae, N int32
	var h, aN, aO, aP, aQ, aR, aS, aT, i, aU, aV, O, af, aW, x, P int32
	var ag, Q, ah, aX, R, ai, aj, S, aY, j, d, b, y, aZ, ak, k int32
	var n, a0, z, a1, al, a2, a3, A, B, a4, am, a5, a6, an, a7, f int32
	var T, a8, a9, o, C, D, ba, bb, ao, bc, E, bd, be, bf, ap, bg int32
	var bh, U, aq, ar, V, bi, as, at, bj, F, p, G, bk, bl, bm, W int32
	var bn, bo, bp, X, Y, Z, aa, bq, br, H, bs, bt, bu, ab, e, au int32
	var av, aw, bv, bw, ax, bx, I, J, by, bz, bA, ay, az, aA, aB, bB int32
	var aC, K, L, bC, q, r, s, t, u, v, bD, bE, bF, bG, bH, bI int32
	var w, bJ, bK, bL int32
	var bM, bN int64
	g = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	ac = g
	ad = g
	ae = g
	N = g
	h = g
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	i = g
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	d = ac
	b = ad
	y = ae
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	k = y
	n = N
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	z = n
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	A = d
	B = k
p:
	a4 = m.G1
	am = 0
	if base.B2i32(a4 == am)|base.B2i32(i == am) != 0 {
		goto q
	}
	an = A
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	f = an
	T = B
d:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	o = T
	C = z
	D = h
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	E = C
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	U = f
	aq = o
	ar = E
	V = D
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	F = U
	p = aq
	G = ar
A:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	W = F
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	X = W
	Y = p
	Z = G
	aa = V
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	H = b
G:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	ab = X
	e = H
	au = Y
	av = Z
	aw = aa
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	I = ab
	J = au
M:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	ay = I
O:
	az = ay
	aA = e
	aB = J
P:
	bB = m.G1
	if bB != 0 {
		goto Q
	}
	aC = base.B2i32(1 < az)
R:
	K = aA
	L = aC
c:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = aM
	ad = aI
	ae = aJ
	N = aK
	h = aL
	goto f
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = v
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	m.StepsLeft = c
	return 0
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto h
i:
	aV = m.G0
	O = aV - 32
	m.G0 = O
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = af
	aW = *(*int32)(unsafe.Add(a, uint32(af+8)))
	x = 0
	P = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ag & 2147418113
	if Q == 858980353 {
		j = x
		goto b
	}
	if Q == 1145307137 {
		j = x
		goto b
	}
	if ag&2 == 0 {
		goto T
	}
	aj = P
	S = Q
U:
	if S == 858980353 {
		j = x
		goto b
	}
	if S == 1145307137 {
		j = x
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	j = aY
b:
	d = j
	b = O
	y = base.B2i32(j == 0)
	goto j
T:
	ah = P
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	R = aX & -4
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if ai&2 == 0 {
		ah = R
		goto V
	}
	aj = R
	S = ai & 2147418113
	goto U
k:
	if y != 0 {
		X = d
		Y = y
		Z = N
		aa = h
		goto E
	}
	ak = d & 3
	k = ak
	n = ak - 1
	goto l
m:
	switch n {
	case 0:
		ab = d
		e = b
		au = k
		av = n
		aw = h
		goto K
	default:
	case 2:
		U = d
		aq = k
		ar = n
		V = h
		goto y
	}
	z = base.B2i32(d&255 == 14)
	goto n
o:
	if z == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a3)
	A = b + 12
	B = b + 28
	goto p
W:
	if k != 0 {
		f = d
		T = k
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = base.B2i32(al&31 != 20)
	if al&31 != 20 {
		f = d
		T = a2
		goto d
	}
	goto X
q:
	m.StepsLeft = c - 1
	a5 = Fn8075(m, A, B)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		q = A
		r = b
		s = B
		t = z
		u = h
		v = 0
		goto a
	}
	an = a5
	goto r
s:
	K = b
	L = 0
	goto c
t:
	a9 = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	o = f + 20
	C = b + 12
	D = b + 28
	goto u
v:
	m.StepsLeft = c - 1
	bb = Fn8075(m, C, D)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bc = m.G1
	if bc == ao {
		q = f
		r = b
		s = o
		t = C
		u = D
		v = ao
		goto a
	}
	E = bb
	goto w
x:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if be&1 != 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = bf
Z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = b
	L = base.B2i32(bg&2 == 0) & base.B2i32(E == bh) & base.B2i32(1 < E)
	goto c
Y:
	ap = o
	goto Z
z:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(as)
	at = U & -4
	bM = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bj = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	F = b + 12
	p = as
	G = b + 28
	goto A
B:
	m.StepsLeft = c - 1
	bl = Fn8075(m, F, G)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		q = F
		r = b
		s = p
		t = G
		u = V
		v = 2
		goto a
	}
	W = bl
	goto C
D:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	if bp&4 != 0 {
		K = b
		L = p
		goto c
	}
	az = W
	aA = b
	aB = p
	goto P
F:
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	H = br
	goto G
H:
	m.StepsLeft = c - 1
	Fn5050(m, H, 25235191, 0)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		q = X
		r = H
		s = Y
		t = Z
		u = aa
		v = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bw)
	ax = ab & -4
	bN = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bN
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bx
	I = e + 12
	J = e + 28
	goto M
N:
	m.StepsLeft = c - 1
	bz = Fn8075(m, I, J)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = I
		r = e
		s = J
		t = av
		u = aw
		v = 4
		goto a
	}
	ay = bz
	goto O
Q:
	aC = aB
	goto R
S:
	m.G0 = K + 32
	m.StepsLeft = c
	return L
}
func Fn8087(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aA, aB, aC, aD, aE, r, aF, aG, aH, aI, aJ, aK, aL, c, U int32
	var V, z, W, I, A, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, X int32
	var Y, Z, B, C, s, aV, aa, ab, aW, aX, aY, aZ, a0, ac, a1, a2 int32
	var D, ad, a3, a4, a5, a6, a7, a8, a9, ae, ba, bb, J, bc, af, bd int32
	var be, ag, bf, bg, bh, bi, bj, bk, bl, ah, bm, bn, bo, ai, bp, d int32
	var bq, br, w, bs, aj, bt, bu, ak, bv, K, bw, x, bx, al, by, L int32
	var am, u, E, N, g, bz, an, bA, bB, e, bC, F, bD, ao, bE, O int32
	var P, bF, bG, h, bH, bI, ap, aq, G, bJ, bK, bL, bM, Q, ar, as int32
	var bN, H, bO, bP, y, bQ, at, bR, bS, bT, R, bU, v, bV, au, av int32
	var aw, bW, ax, ay, S, bX, az, bY, bZ, T, b0, b1, b2, i, j, k int32
	var l, n, o, p, b3, b4, b5, b6, b7, b8, t, b9, ca, cb int32
	_ = bK
	q = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	c = l0
	U = q
	V = q
	z = q
	W = q
	I = q
	A = q
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	f = q
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	B = U
	C = V
	s = W
j:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(f == aa) != 0 {
		goto k
	}
	d = I
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	w = B
n:
	bs = m.G1
	if w != 0 {
		goto o
	}
	aj = 1
p:
	if aj != 0 {
		goto q
	}
	x = w
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	u = x
	E = C
	N = z
	g = A
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	e = E
v:
	bC = m.G1
	if bC != 0 {
		goto w
	}
	F = base.B2i32(e == 0)
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	P = F
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	h = P
b:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto C
	}
	ap = base.B2i32(u == 0)
D:
	if ap != 0 {
		goto E
	}
	aq = 1
F:
	if aq != 0 {
		goto G
	}
	as = u
H:
	bN = m.G1
	if bN != 0 {
		goto I
	}
	H = base.B2i32(0 <= c)
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	y = as
L:
	bQ = m.G1
	if y != 0 {
		goto M
	}
	at = 1
N:
	if at != 0 {
		goto O
	}
	v = y
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	S = H
R:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	T = S
T:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 7) != 0 {
		goto U
	}
c:
	b2 = m.G1
	if b2 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aF
	U = aL
	V = aG
	z = aH
	W = aI
	I = aJ
	A = aK
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = p
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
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
	f = aS
	goto h
i:
	aU = m.G0
	X = aU - 32
	m.G0 = X
	Y = c >> 31
	Z = Y ^ c
	B = Z - Y
	C = Z
	s = X
	goto j
k:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto W
	}
	D = B
	ad = ab
X:
	a3 = m.G1
	if a3 == 2 {
		goto Y
	}
	ae = ab
Z:
	ba = m.G1
	if ba == 0 {
		goto aa
	}
	J = ad
ab:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(ae == af) != 0 {
		goto ac
	}
	ag = D
ad:
	bf = m.G1
	if bf == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		i = c
		j = B
		k = C
		l = z
		n = I
		o = A
		p = 0
		goto a
	}
	d = ai
	goto l
W:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	D = a1
	ad = a2
	goto X
af:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = J
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	ai = 0
	goto d
Y:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = a9
	goto Z
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[38]))
	J = bb
	goto ab
ac:
	m.StepsLeft = b - 1
	bd = Fn3978(m, J, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto af
	}
	ag = bd
	goto ad
ae:
	ai = ag
	goto d
m:
	br = *(*int32)(unsafe.Add(a, _consts[63]))
	w = br
	goto n
o:
	aj = bs
	goto p
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	K = w
ah:
	bw = m.G1
	if bw == 0 {
		goto ai
	}
aj:
	x = K
	goto r
ag:
	m.StepsLeft = b - 1
	bu = Fn9960(m, 25221143, 3)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bv = m.G1
	if bv == ak {
		i = c
		j = w
		k = C
		l = z
		n = d
		o = A
		p = ak
		goto a
	}
	K = bu
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[63])) = K
	goto aj
s:
	al = c ^ -1
	if x&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	by = Fn9968(m, x)
	a = m.M
	b = m.StepsLeft
	L = by
al:
	if c < 0 {
		goto am
	}
	am = c
an:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	u = am
	E = s + 16
	N = L
	g = al
	goto t
ak:
	L = x<<8 | 14
	goto al
am:
	am = al
	goto an
u:
	an = 1
	m.StepsLeft = b - 1
	bA = Fn3980(m, an, E)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == an {
		i = c
		j = u
		k = E
		l = N
		n = d
		o = g
		p = 2
		goto a
	}
	e = bA
	goto v
w:
	F = N
	goto x
y:
	if F != 0 {
		h = F
		goto b
	}
	ao = e & 3
	if ao != 0 {
		h = ao
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	O = bE & 8
	if O != 0 {
		h = O
		goto b
	}
	P = O
	goto z
A:
	m.StepsLeft = b - 1
	Fn10574(m, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		i = c
		j = u
		k = e
		l = P
		n = d
		o = g
		p = 3
		goto a
	}
	goto B
C:
	ap = h
	goto D
E:
	aq = bH
	goto F
G:
	G = u
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
aq:
	bM = m.G1
	if bM == 0 {
		goto ar
	}
	ar = G
as:
	as = ar
	goto H
ap:
	m.StepsLeft = b - 1
	bK = Fn3998(m, d, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = c
		j = G
		k = e
		l = h
		n = d
		o = g
		p = 4
		goto a
	}
	goto aq
ar:
	Q = G - 1
	if Q != 0 {
		G = Q
		goto ao
	}
	ar = Q
	goto as
I:
	H = c
	goto J
K:
	if H != 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, _consts[64]))
	y = bP
	goto L
M:
	at = bQ
	goto N
O:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
	R = y
au:
	bU = m.G1
	if bU == 0 {
		goto av
	}
aw:
	v = R
	goto P
at:
	m.StepsLeft = b - 1
	bS = Fn9960(m, 25175989, 4)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		i = H
		j = y
		k = e
		l = h
		n = d
		o = g
		p = 5
		goto a
	}
	R = bS
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[64])) = R
	goto aw
Q:
	au = 0
	av = base.B2i32(v&1 == au)
	if av == au {
		goto ax
	}
	m.StepsLeft = b - 1
	bW = Fn9968(m, v)
	a = m.M
	b = m.StepsLeft
	ax = av
	ay = bW
ay:
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	S = ax
	goto R
ax:
	aw = v << 8
	ax = aw
	ay = aw | 14
	goto ay
S:
	az = 1
	m.StepsLeft = b - 1
	bY = Fn3980(m, az, s)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == az {
		i = S
		j = v
		k = e
		l = h
		n = d
		o = g
		p = 6
		goto a
	}
	T = bY
	goto T
U:
	m.StepsLeft = b - 1
	Fn3995(m, d, g, T)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = T
		j = v
		k = e
		l = h
		n = d
		o = g
		p = 7
		goto a
	}
	goto c
V:
	m.G0 = s + 32
	m.StepsLeft = b
	return d
}
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, bp, bq, t, e, aC int32
	var W, aD, X, br, bs, bt, bu, bv, bw, bx, f, by, bz, Y, aE, Z int32
	var g, bA, aF, D, bB, bC, bD, bE, bF, u, bG, bH, bI, bJ, bK, aa int32
	var ab, E, aG, aH, bL, bM, bN, bO, bP, bQ, bR, aI, bS, bT, ac, aJ int32
	var bU, bV, bW, ad, ae, bX, aK, bY, bZ, aL, b0, b1, b2, b3, b4, b5 int32
	var b6, v, b7, b8, b9, aM, ca, c, cb, af, cc, cd, aN, h, d, ce int32
	var ag, cf, cg, ch, F, ci, cj, aO, aP, ck, aQ, aR, G, q, ah, cl int32
	var H, ai, aj, cm, cn, co, aS, cp, cq, ak, cr, I, J, K, cs, aT int32
	var ct, cu, cv, cw, cx, al, cy, cz, cA, w, am, aU, cB, cC, cD, cE int32
	var cF, cG, cH, aV, cI, cJ, r, an, ao, cK, aW, cL, cM, aX, cN, cO int32
	var cP, cQ, cR, cS, cT, ap, cU, cV, cW, aY, cX, L, cY, cZ, aZ, aq int32
	var ar, as, c0, c1, N, c2, c3, c4, x, y, z, A, c5, c6, c7, a0 int32
	var at, O, P, c8, c9, Q, R, da, a1, db, dc, dd, de, df, au, dg int32
	var dh, di, S, B, a2, dj, dk, dl, dm, dn, do, dp, av, dq, dr, T int32
	var ds, dt, du, a3, U, dv, a4, dw, dx, a5, dy, aw, dz, dA, ax, dB int32
	var a6, dC, dD, a7, a8, a9, dE, dF, dG, dH, dI, dJ, ay, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, ba, dV, dW, V, az, dX, dY, dZ int32
	var d0, d1, d2, d3, aA, d4, bb, d5, d6, aB, d7, bc, d8, d9, bd, be int32
	var ea, eb, ec, ed, ee, ef, bf, eg, eh, ei, ej, ek, i, j, k, l int32
	var n, o, el, em, en, eo, ep, eq, s, er, es, et int32
	C = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	t = l0
	e = l1
	aC = l2
	W = C
	aD = C
	X = C
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	f = C
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	Z = aC
	g = aD
m:
	bA = m.G1
	aF = 0
	if base.B2i32(bA == aF)|base.B2i32(f == aF) != 0 {
		goto n
	}
	c = W
o:
	cb = m.G1
	if cb == 0 {
		goto p
	}
	h = Z
	d = X
q:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	F = t
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	G = F
	q = e
	ah = h
w:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	aj = ah
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	aS = aj
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	I = G
	J = aS
	K = d
E:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	L = I
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	aZ = L
	aq = q
	ar = J
	as = K
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
	N = aZ
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	x = N
	y = aq
	z = ar
	A = as
b:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	a0 = x
	at = y
	O = z
	P = A
R:
	c8 = m.G1
	if c8 == 0 {
		goto S
	}
	Q = a0
	R = c
T:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	dO = m.G1
	if dO == 0 {
		goto W
	}
X:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	ek = m.G1
	if ek == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t = bl
	e = bq
	aC = bm
	W = bn
	aD = bo
	X = bp
	goto i
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = o
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 24
	m.StepsLeft = b
	return 0
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	f = bx
	goto k
l:
	bz = m.G0
	Y = bz - 96
	m.G0 = Y
	aE = Y + 16
	base.MemoryFill(m, aE, int32(0), int32(80))
	Z = aE
	g = Y
	goto m
n:
	D = 0
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	aa = D
	ab = 96
	E = 27856172
	aG = D
	aH = D
ac:
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	aI = D
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	ad = aG
	ae = aH
ag:
	bX = m.G1
	aK = 0
	if base.B2i32(bX == aK)|base.B2i32(aI == aK) != 0 {
		goto ah
	}
	aL = E
ai:
	b0 = m.G1
	if b0 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ca = m.G1
	if ca == 1 {
		i = t
		j = e
		k = Z
		l = W
		n = X
		o = 0
		goto a
	}
	c = aM
	goto o
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aa = bG
	ab = bH
	E = bI
	aG = bK
	aH = bJ
	goto ac
ak:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ad
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	aM = 0
	goto c
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aI = bR
	goto ae
af:
	bT = m.G0
	ac = bT - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aJ = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aJ
	bU = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+328)))
	ad = bW
	ae = ac
	goto ag
ah:
	m.StepsLeft = b - 1
	bY = Fn5627(m, ad, aa, ab, E)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ak
	}
	aL = bY
	goto ai
aj:
	m.G0 = ae + 16
	aM = aL
	goto c
p:
	af = c + 20
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if cc&1 != 0 {
		goto al
	}
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	aN = cd
am:
	h = aN
	d = af
	goto q
al:
	aN = af
	goto am
r:
	ag = 1
	m.StepsLeft = b - 1
	Fn8219(m, t, e, ag, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == ag {
		i = t
		j = e
		k = h
		l = c
		n = d
		o = ag
		goto a
	}
	goto s
t:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h+33))))
	F = ch & 32
	goto u
v:
	if F != 0 {
		aZ = F
		aq = e
		ar = h
		as = d
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	cj = base.B2i32(c == 0)
	if c == 0 {
		x = cj
		y = e
		z = h
		A = d
		goto b
	}
	aO = c & 3
	if aO != 0 {
		x = aO
		y = e
		z = h
		A = d
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = base.B2i32(aP&31 != 12)
	if aP&31 != 12 {
		x = ck
		y = e
		z = h
		A = d
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aR = aQ & -2
	G = aR
	q = aQ
	ah = aR
	goto w
x:
	H = ah
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27856172 {
		aS = H
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ai != 0 {
		H = ai
		goto an
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn5090(m, G, 27856172)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = G
		j = q
		k = aj
		l = c
		n = d
		o = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if q&1 == 0 {
		goto ao
	}
	ak = d
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	I = g + 16
	J = cr
	K = ak
	goto E
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = cq
	goto ap
F:
	aT = 0
	ct = m.G1
	if ct == 2 {
		goto aq
	}
	w = c
	am = I
	aU = aT
ar:
	cB = m.G1
	if cB == 2 {
		goto as
	}
	aV = aT
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	an = am
	ao = aU
av:
	cK = m.G1
	aW = 0
	if base.B2i32(cK == aW)|base.B2i32(aV == aW) != 0 {
		goto aw
	}
	aX = w
ax:
	cN = m.G1
	if cN == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cX = m.G1
	if cX == 1 {
		i = I
		j = q
		k = J
		l = c
		n = K
		o = 3
		goto a
	}
	L = aY
	goto G
aq:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	cz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(al)+8))
	w = cy
	am = cz
	aU = cA
	goto ar
az:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	aY = 0
	goto d
as:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aV = cH
	goto at
au:
	cJ = m.G0
	r = cJ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 80
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	an = r + 4
	ao = r
	goto av
aw:
	m.StepsLeft = b - 1
	cL = Fn5268(m, 3925, an, 3926, w)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto az
	}
	aX = cL
	goto ax
ay:
	m.G0 = ao + 16
	aY = aX
	goto d
H:
	cZ = base.B2i32(L == -1)
	if L == -1 {
		a0 = cZ
		at = q
		O = J
		P = K
		goto R
	}
	m.G0 = g + 96
	m.StepsLeft = b
	return 2
J:
	c1 = *(*int32)(unsafe.Add(a, _consts[2]))
	N = c1
	goto K
L:
	m.StepsLeft = b - 1
	Fn5050(m, N, 25286330, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = N
		j = aq
		k = ar
		l = c
		n = as
		o = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5091(m, c, 25248434)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = x
		j = y
		k = z
		l = c
		n = A
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c9 = *(*int32)(unsafe.Add(a, _consts[46]))
	Q = g + 16
	R = c9
	goto T
U:
	a1 = 0
	db = m.G1
	if db == 2 {
		goto aA
	}
	S = P
	B = Q
	a2 = a1
aB:
	dj = m.G1
	if dj == 2 {
		goto aC
	}
	av = a1
aD:
	dq = m.G1
	if dq == 0 {
		goto aE
	}
	T = a2
aF:
	ds = m.G1
	if ds == 0 {
		goto aG
	}
	U = T
aH:
	dv = m.G1
	a4 = 0
	if base.B2i32(dv == a4)|base.B2i32(av == a4) != 0 {
		goto aI
	}
aJ:
	dx = m.G1
	if dx == 0 {
		goto aK
	}
	a5 = U
aL:
	dy = m.G1
	if dy == 0 {
		goto aM
	}
	aw = a5
aN:
	dz = m.G1
	if dz == 0 {
		goto aO
	}
	ax = S
aP:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(av == 1) != 0 {
		goto aQ
	}
aR:
	dD = m.G1
	if dD == 0 {
		goto aS
	}
e:
	dN = m.G1
	if dN == 1 {
		i = Q
		j = at
		k = O
		l = R
		n = P
		o = 6
		goto a
	}
	goto V
aA:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	di = *(*int32)(unsafe.Add(a, uint32(au)+8))
	S = dg
	B = dh
	a2 = di
	goto aB
f:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = a9
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = a8
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	goto e
aC:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	av = dp
	goto aD
aE:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	T = base.B2i32(dr == 0)
	goto aF
aG:
	if T != 0 {
		a5 = T
		goto aL
	}
	m.StepsLeft = b - 1
	dt = Fn12684(m, B, 25214665)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	du = Fn5316(m)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(du)))
	if dt == 0 {
		aw = a3
		goto aN
	}
	U = a3
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5179(m, U, B)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		a7 = S
		a8 = U
		a9 = 0
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	goto e
aO:
	dA = *(*int32)(unsafe.Add(a, uint32(S+92)))
	ax = dA
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5180(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dC = m.G1
	if dC == a6 {
		a7 = ax
		a8 = aw
		a9 = a6
		goto f
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	goto X
Y:
	dQ = m.G1
	if dQ == 2 {
		goto aT
	}
	V = R
	az = O
aU:
	dX = m.G1
	if dX == 2 {
		goto aV
	}
	aA = 0
aW:
	d4 = m.G1
	bb = 0
	if base.B2i32(d4 == bb)|base.B2i32(aA == bb) != 0 {
		goto aX
	}
	aB = V
aY:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aA == 1) != 0 {
		goto aZ
	}
a0:
	d9 = m.G1
	if d9 == 0 {
		goto a1
	}
a2:
	ej = m.G1
	if ej == 1 {
		i = Q
		j = at
		k = O
		l = R
		n = P
		o = 7
		goto a
	}
	goto Z
aT:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ba)))
	dW = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	V = dV
	az = dW
	goto aU
g:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = be
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = az
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	goto a2
aV:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aA = d3
	goto aW
aX:
	m.StepsLeft = b - 1
	d5 = Fn5178(m, V, az)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bd = V
		be = 0
		goto g
	}
	aB = d5
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5224(m, aB)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d8 = m.G1
	if d8 == bc {
		bd = aB
		be = bc
		goto g
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bd, be, bf, bg, bh, h, bi, bj, bk, bl, bm, bn, bo, e, Q int32
	var d, ap, aq, ar, as, bp, bq, br, bs, bt, bu, bv, f, bw, bx, at int32
	var au, by, av, bz, aw, ax, c, r, B, R, S, bA, bB, C, D, bC int32
	var ay, az, bD, bE, bF, bG, bH, E, bI, bJ, bK, bL, T, U, F, aA int32
	var bM, bN, bO, bP, bQ, bR, bS, aB, bT, bU, x, V, W, bV, aC, X int32
	var bW, bX, aD, bY, bZ, b0, b1, b2, b3, b4, G, b5, b6, b7, aE, b8 int32
	var aF, b9, aG, y, u, ca, aH, cb, cc, aI, cd, Y, ce, cf, H, cg int32
	var aJ, ch, ci, z, cj, ck, aK, Z, i, cl, cm, cn, aa, co, aL, ab int32
	var cp, ac, cq, cr, cs, ct, cu, aM, cv, cw, aN, aO, cx, cy, cz, cA int32
	var cB, cC, cD, ad, cE, cF, ae, I, g, cG, aP, cH, cI, af, cJ, ag int32
	var cK, ah, cL, aQ, cM, cN, aR, aS, cO, cP, cQ, cR, cS, cT, aT, cU int32
	var cV, cW, cX, cY, aU, aV, cZ, c0, J, v, c1, aW, c2, c3, c4, c5 int32
	var c6, K, c7, c8, c9, da, ai, aj, L, aX, db, dc, dd, de, df, dg int32
	var dh, aY, di, dj, A, ak, al, dk, aZ, am, dl, dm, a0, dn, do, dp int32
	var dq, dr, ds, dt, N, du, dv, dw, a1, dx, an, dy, a2, O, dz, dA int32
	var dB, ao, dC, dD, dE, dF, dG, a3, P, dH, j, k, l, n, o, dI int32
	var dJ, dK, dL, dM, dN, p, dO, dP, dQ int32
	var dR, a4, s, dS, a5, dT, a6, dU, a7, a8, a9, ba, bb, t, bc, q int64
	w = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	e = l0
	Q = l1
	d = l2
	ap = w
	aq = w
	ar = w
	as = w
	a4 = 0
j:
	bp = m.G1
	if bp == 2 {
		goto k
	}
	f = w
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	ax = Q
	c = ap
	r = aq
	B = as
n:
	R = ax
	S = ar
	s = a4
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto o
	}
	C = R
	D = S
p:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(f == ay) != 0 {
		goto q
	}
	aF = C
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	y = aF
	u = D
t:
	ca = m.G1
	if u != 0 {
		goto u
	}
	aH = 1
v:
	if aH != 0 {
		goto w
	}
	Z = y
	i = u
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	aa = Z
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	ab = aa
B:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
	t = s
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	aV = ab
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	J = e
	v = aV
H:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	an = J
J:
	dy = m.G1
	if dy == 0 {
		goto K
	}
	O = d
L:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	ao = an
N:
	dC = m.G1
	if dC == 0 {
		goto O
	}
P:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 7) != 0 {
		goto Q
	}
	a3 = v
R:
	P = a3
b:
	dH = m.G1
	if dH == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dR = *(*int64)(unsafe.Add(a, uint32(h)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bi
	Q = bo
	d = bj
	ap = bk
	aq = bl
	ar = bm
	as = bn
	a4 = dR
	goto j
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = o
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = q
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 36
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
	f = bv
	goto l
m:
	bx = m.G0
	at = bx - 48
	m.G0 = at
	au = Q + 20
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if av != 0 {
		goto T
	}
	aw = 0
U:
	ax = au
	c = at
	r = aw
	B = by
	goto n
T:
	bz = *(*int32)(unsafe.Add(a, uint32(av+12)))
	aw = bz
	goto U
o:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	C = bB
	D = c + 36
	goto p
q:
	az = 0
	bD = m.G1
	if bD == 2 {
		goto V
	}
	T = C
	U = 3992
	F = D
	aA = az
W:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	aB = az
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	V = U
	W = aA
aa:
	bV = m.G1
	aC = 0
	if base.B2i32(bV == aC)|base.B2i32(aB == aC) != 0 {
		goto ab
	}
	aD = F
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		j = e
		k = C
		l = d
		n = D
		q = s
		o = 0
		goto a
	}
	aF = aE
	goto r
V:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	T = bI
	U = bJ
	F = bK
	aA = bL
	goto W
ae:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = X
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = T
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = W
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aE = 0
	goto d
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aB = bS
	goto Y
Z:
	bU = m.G0
	x = bU - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = U
	V = x + 8
	W = x
	goto aa
ab:
	X = 0
	m.StepsLeft = b - 1
	bW = Fn9417(m, T, 4441, X, V, X)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ae
	}
	aD = bW
	goto ac
ad:
	m.G0 = W + 16
	aE = aD
	goto d
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	y = aG
	u = base.B2i32(aG == 0)
	goto t
u:
	aH = ca
	goto v
w:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 1) != 0 {
		goto af
	}
	Y = y
ag:
	ce = m.G1
	if ce == 0 {
		goto ah
	}
	H = Y
ai:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 2) != 0 {
		goto aj
	}
	z = H
ak:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	aK = u
am:
	Z = z
	i = aK
	goto x
af:
	m.StepsLeft = b - 1
	cc = Fn8339(m, r, y)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cd = m.G1
	if cd == aI {
		j = e
		k = y
		l = d
		n = u
		q = s
		o = aI
		goto a
	}
	Y = cc
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	cf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf
	H = c + 16
	goto ai
aj:
	aJ = 2
	m.StepsLeft = b - 1
	ch = Fn3980(m, aJ, H)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = e
		k = H
		l = d
		n = u
		q = s
		o = aJ
		goto a
	}
	z = ch
	goto ak
al:
	ck = base.B2i32(z != 2)
	if z != 2 {
		P = z
		goto b
	}
	aK = ck
	goto am
y:
	m.StepsLeft = b - 1
	cm = Fn8340(m, e, r, d)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		j = e
		k = Z
		l = d
		n = i
		q = s
		o = 3
		goto a
	}
	aa = cm
	goto z
A:
	if aa == 0 {
		goto an
	}
	aL = base.B2i32(d == 0)
	if d == 0 {
		R = aL
		S = i
		goto c
	}
	ab = aL
	goto B
an:
	P = 2
	goto b
C:
	ac = 0
	cq = m.G1
	if cq == 2 {
		goto ao
	}
	aN = ac
	aO = ac
ap:
	cx = m.G1
	if cx == 2 {
		goto aq
	}
	ad = ac
ar:
	cE = m.G1
	if cE == 0 {
		goto as
	}
	I = aN
	g = aO
at:
	cG = m.G1
	aP = 0
	if base.B2i32(cG == aP)|base.B2i32(ad == aP) != 0 {
		goto au
	}
	af = I
av:
	cJ = m.G1
	if cJ != 0 {
		goto aw
	}
	ag = base.B2i32(af == 0)
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	ah = ag
az:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ad == 1) != 0 {
		goto aA
	}
e:
	cN = m.G1
	if cN == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		j = e
		k = ab
		l = d
		n = i
		q = s
		o = 4
		goto a
	}
	t = bb
	goto D
ao:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	cw = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = cw
	aO = cv
	goto ap
g:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aS
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = g
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	bb = 0
	goto f
aq:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ad = cD
	goto ar
as:
	cF = m.G0
	ae = cF - 32
	m.G0 = ae
	I = ae + 16
	g = ae
	goto at
au:
	m.StepsLeft = b - 1
	cH = Fn12443(m, 28446080, I)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aR = I
		aS = 0
		goto g
	}
	af = cH
	goto av
aw:
	ag = af
	goto ax
ay:
	if ag != 0 {
		goto e
	}
	ah = g + 16
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10330(m, ah)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cM = m.G1
	if cM == aQ {
		aR = ah
		aS = aQ
		goto g
	}
	goto e
aB:
	dS = *(*int64)(unsafe.Add(a, uint32(g)+16))
	a5 = 0
	m.StepsLeft = b - 1
	Fn12729(m, g, dS, a5, 1000000000, a5)
	a = m.M
	b = m.StepsLeft
	dT = int64(*(*int32)(unsafe.Add(a, uint32(g)+24)))
	a6 = *(*int64)(unsafe.Add(a, uint32(g)))
	dU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 32
	a7 = dT + a6
	a8 = -1
	if uint64(a7) < uint64(a6) {
		goto aC
	}
	a9 = a7
aD:
	if dU != 0 {
		goto aE
	}
	ba = a9
aF:
	bb = ba
	goto f
aC:
	a9 = a8
	goto aD
aE:
	ba = a8
	goto aF
E:
	bc = *(*int64)(unsafe.Add(a, uint32(d)))
	aU = base.B2i32(uint64(t) < uint64(bc))
	if uint64(t) < uint64(bc) {
		R = aU
		S = i
		s = t
		goto c
	}
	aV = aU
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	J = c0
	v = c + 36
	goto H
I:
	aW = 0
	c2 = m.G1
	if c2 == 2 {
		goto aG
	}
	ai = J
	aj = 3992
	L = v
	aX = aW
aH:
	db = m.G1
	if db == 2 {
		goto aI
	}
	aY = aW
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	ak = aj
	al = aX
aL:
	dk = m.G1
	aZ = 0
	if base.B2i32(dk == aZ)|base.B2i32(aY == aZ) != 0 {
		goto aM
	}
	a0 = L
aN:
	dn = m.G1
	if dn == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dx = m.G1
	if dx == 1 {
		j = J
		k = v
		l = d
		n = i
		q = t
		o = 5
		goto a
	}
	an = a1
	goto J
aG:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	da = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ai = c7
	aj = c8
	L = c9
	aX = da
	goto aH
aP:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = am
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = al
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	a1 = 0
	goto h
aI:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aY = dh
	goto aJ
aK:
	dj = m.G0
	A = dj - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aj
	ak = A + 8
	al = A
	goto aL
aM:
	am = 0
	m.StepsLeft = b - 1
	dl = Fn9417(m, ai, 4441, am, ak, am)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aP
	}
	a0 = dl
	goto aN
aO:
	m.G0 = al + 16
	a1 = a0
	goto h
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a2 != 0 {
		O = a2
		goto L
	}
	P = 2
	goto b
M:
	m.StepsLeft = b - 1
	dA = Fn8339(m, r, O)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = an
		k = v
		l = O
		n = i
		q = t
		o = 6
		goto a
	}
	ao = dA
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	dD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	goto P
Q:
	m.StepsLeft = b - 1
	dF = Fn3980(m, 2, c)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		j = ao
		k = v
		l = O
		n = i
		q = t
		o = 7
		goto a
	}
	a3 = dF
	goto R
S:
	m.G0 = c + 48
	m.StepsLeft = b
	return P
}
func Fn8903(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, d, am, t, u, H, I, J, k, K, v, w, an, L, N int32
	var O, x, P, Q, e, g, R, y, h, ao, S, T, U, l, ap, z int32
	var aq, V, W, X, Y, f, n, o, ar, A, i, as, Z, aa, ab, p int32
	var at, B, au, ac, ad, C, ae, af, j, q, D, r, av, ag, ah, ai int32
	var s, aw, E, ax, aj, ak, al, ay, c int32
	F = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	d = G + F
	if d < 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(u) < uint32(d) {
		goto e
	}
	L = G
	N = t
f:
	O = 3
	x = (d + t) & O
	*(*int32)(unsafe.Add(a, uint32(L+N))) = am + O
	P = l1 + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(Q) < uint32(d) {
		goto g
	}
	e = Q
h:
	g = 4 - x
	if x == 0 {
		f = e
		goto b
	}
	R = -226
	if 536870911 < uint32(e) {
		c = R
		goto a
	}
	if uint32(536870911-e) < uint32(g) {
		c = R
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = e + g
	if uint32(h) <= uint32(y) {
		goto i
	}
	S = 1
	if uint32(y) <= uint32(S) {
		goto j
	}
	T = y
k:
	U = T
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = U << 1
	if uint32(l) < uint32(h) {
		U = l
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	z = Fn12710(m, ap, l)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = l
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = aq
	W = z
n:
	if g != 0 {
		goto o
	}
p:
	X = l1 + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(h) <= uint32(Y) {
		f = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	f = h
b:
	n = -226
	if 536870911 < uint32(f) {
		c = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(536870911-f) < uint32(o) {
		c = n
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = f + o
	if uint32(i) <= uint32(A) {
		goto q
	}
	Z = 1
	if uint32(A) <= uint32(Z) {
		goto r
	}
	aa = A
s:
	ab = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ab << 1
	if uint32(p) < uint32(i) {
		ab = p
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn12710(m, at, p)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = p
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = B
	ad = au
v:
	if o != 0 {
		goto w
	}
x:
	if x != 0 {
		goto y
	}
	C = 0
z:
	ae = l1 + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(af) < uint32(i) {
		goto A
	}
	j = af
B:
	if C == 3 {
		goto c
	}
	if 536870911 < uint32(j) {
		c = n
		goto a
	}
	q = 3 - C
	if uint32(536870911-j) < uint32(q) {
		c = n
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = q + j
	if uint32(r) <= uint32(D) {
		goto C
	}
	ag = 1
	if uint32(D) <= uint32(ag) {
		goto D
	}
	ah = D
E:
	ai = ah
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ai << 1
	if uint32(s) < uint32(r) {
		ai = s
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn12710(m, aw, s)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		c = -5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = s
	ax = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aj = ax
	ak = E
G:
	if q != 0 {
		goto H
	}
I:
	al = l1 + 4
	ay = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(r) <= uint32(ay) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = r
c:
	c = 0
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return -5
e:
	H = 1
	if uint32(u) <= uint32(H) {
		goto J
	}
	I = u
K:
	J = I
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = J << 1
	if uint32(k) < uint32(d) {
		J = k
		goto L
	}
	K = 2147483647
	if uint32(K) <= uint32(k) {
		goto M
	}
	v = k
N:
	m.StepsLeft = b - 1
	w = Fn12710(m, t, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = v
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = an
	N = w
	goto f
J:
	I = H
	goto K
M:
	v = K
	goto N
O:
	m.StepsLeft = b
	return -5
g:
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	e = d
	goto h
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = e
	W = ao
	goto n
j:
	T = S
	goto k
m:
	m.StepsLeft = b
	return -5
o:
	base.MemoryCopy(m, V+W, int32(27858208), g)
	goto p
q:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = as
	ad = f
	goto v
r:
	aa = Z
	goto s
u:
	m.StepsLeft = b
	return -5
w:
	base.MemoryCopy(m, ac+ad, ar, o)
	goto x
y:
	C = g
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	j = i
	goto B
C:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = j
	ak = av
	goto G
D:
	ah = ag
	goto E
H:
	base.MemoryCopy(m, aj+ak, int32(27858208), q)
	goto I
}
func Fn8976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aO = Fn8925(m, e, p, h, d)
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
	a1 = Fn8921(m, f, d, c)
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
func Fn9201(m *base.Module, l0 int32) int32 {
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
	var aI, b5, b6, T, ak, aJ, aK, b7, U, al, V, b8, aL, b9, G, W int32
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
	as = base.B2i32(E == 27862460)
	if E == 27862460 {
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
	Fn5090(m, P, 27862460)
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
	bH = *(*int32)(unsafe.Add(a, _consts[38]))
	af = bH
	goto ad
ae:
	m.StepsLeft = b - 1
	bJ = Fn3978(m, af, R)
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
	if S == 27862460 {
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
	Fn5090(m, y, 27862460)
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
	U = b7 + ak<<3
	al = ak + 1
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
		U = U + 8
		al = al + 1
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
	Fn5722(m, d)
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
	Fn4016(m, d, H)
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
	Fn5091(m, A, 25185224)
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
	Fn5091(m, am, 25185224)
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
func Fn9229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, d int32
	var c, au, g, h, i, ad, av, a8, a9, ba, bb, bc, bd, be, o, bf int32
	var bg, aw, bh, S, F, bi, ax, bj, bk, j, bl, G, bm, ay, az, aA int32
	var aB, p, ae, q, k, bn, H, bo, aC, af, ag, ah, bp, aD, bq, br int32
	var I, aE, bs, aF, bt, J, bu, aG, aH, r, ai, e, T, bv, U, aj int32
	var ak, bw, bx, by, aI, bz, aJ, bA, s, u, bB, aK, aL, bC, bD, V int32
	var al, am, an, bE, aM, bF, bG, bH, bI, bJ, K, bK, bL, bM, bN, bO int32
	var W, ao, X, ap, aq, bP, bQ, bR, bS, bT, bU, bV, ar, bW, aN, bX int32
	var bY, as, bZ, b0, at, b1, b2, aO, b3, aP, b4, aQ, aR, aS, b5, b6 int32
	var b7, b8, b9, ca, L, cb, cc, cd, aT, ce, aU, v, w, x, y, t int32
	var cf, N, O, P, Q, R, cg, ch, ci, Y, Z, aa, ab, ac, cj, ck int32
	var cl, z, A, B, C, D, E, cm, cn, co, cp, cq, cr, l, cs, ct int32
	var cu int32
	n = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	d = l0
	c = l1
	au = n
	g = n
	h = n
	i = n
	ad = n
	av = n
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	o = n
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	S = au
	F = av
l:
	bi = m.G1
	ax = 0
	if base.B2i32(bi == ax)|base.B2i32(o == ax) != 0 {
		goto m
	}
	j = S
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	aB = j
	p = g
	ae = h
	q = i
	k = ad
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	ag = aB
	ah = ae
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	I = ag
	aE = ah
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	r = I
	ai = p
	e = aE
	T = q
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	ak = ai
z:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	aI = ak
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
	V = r
	al = aI
	am = T
	an = k
F:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	aU = an
H:
	v = V
	w = al
	x = e
	y = am
	t = aU
b:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	N = v
	O = w
	P = x
	Q = y
	R = t
c:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	Y = N
	Z = O
	aa = P
	ab = Q
	ac = R
d:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 5) != 0 {
		goto M
	}
N:
	cl = m.G1
	if cl == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = a0
	c = a7
	au = a1
	g = a2
	h = a3
	i = a4
	ad = a5
	av = a6
	goto h
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = E
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = F
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 32
	m.StepsLeft = b
	return 0
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	o = be
	goto j
k:
	bg = m.G0
	aw = bg - 16
	m.G0 = aw
	bh = *(*int32)(unsafe.Add(a, _consts[65]))
	S = bh
	F = aw
	goto l
m:
	m.StepsLeft = b - 1
	bj = Fn7612(m, c, S)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		z = S
		A = g
		B = h
		C = i
		D = ad
		E = 0
		goto a
	}
	j = bj
	goto n
o:
	if j == 0 {
		goto P
	}
	G = 6
	if d == c {
		v = j
		w = g
		x = h
		y = i
		t = G
		goto b
	}
	if d == 0 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	if d&3 != 0 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm&31 != 12 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	ay = d + 16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = az & -2
	aB = ay
	p = az
	ae = aA
	q = aA
	k = G
	goto p
P:
	v = j
	w = g
	x = h
	y = i
	t = 0
	goto b
q:
	H = ae
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = base.B2i32(H == 27862460)
	if H == 27862460 {
		I = bo
		aE = H
		goto v
	}
	aC = H + 52
	af = *(*int32)(unsafe.Add(a, uint32(aC)))
	if af != 0 {
		H = af
		goto Q
	}
	ag = aC
	ah = af
	goto r
s:
	m.StepsLeft = b - 1
	Fn5090(m, q, 27862460)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bq = m.G1
	if bq == aD {
		z = ag
		A = p
		B = ah
		C = q
		D = k
		E = aD
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aF = d + 20
	if p&1 == 0 {
		goto R
	}
	J = aF
S:
	if c == 0 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	if c&3 != 0 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	r = aH
	ai = aH
	e = J
	T = aG
	goto x
R:
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	J = bt
	goto S
y:
	U = ai
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27862460 {
		aI = U
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aj != 0 {
		U = aj
		goto T
	}
	ak = aj
	goto z
A:
	m.StepsLeft = b - 1
	Fn5090(m, r, 27862460)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		z = r
		A = ak
		B = e
		C = T
		D = k
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aJ = c + 20
	if T&1 == 0 {
		goto U
	}
	s = aJ
V:
	u = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bB != u {
		goto W
	}
	if u == 0 {
		v = r
		w = s
		x = e
		y = u
		t = k
		goto b
	}
	aK = 0
	aL = 8
	bC = *(*int32)(unsafe.Add(a, uint32(s+aL)))
	bD = *(*int32)(unsafe.Add(a, uint32(e+aL)))
	if bC != bD {
		v = r
		w = s
		x = e
		y = u
		t = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	V = F + 8
	al = s
	am = u
	an = aK
	goto F
U:
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = bA
	goto V
W:
	v = r
	w = s
	x = e
	y = u
	t = 0
	goto b
G:
	aM = 0
	bF = m.G1
	if bF == 2 {
		goto X
	}
	W = 4393
	ao = d
	X = c
	ap = V
	aq = aM
Y:
	bP = m.G1
	if bP == 2 {
		goto Z
	}
	ar = aM
aa:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(ar == aN) != 0 {
		goto ab
	}
	as = X
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	at = aq
ae:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(ar == 1) != 0 {
		goto af
	}
	aP = W
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		z = V
		A = al
		B = e
		C = am
		D = an
		E = 3
		goto a
	}
	aU = aT
	goto H
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	W = bK
	ao = bO
	X = bL
	ap = bM
	aq = bN
	goto Y
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aS
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(L))) = W
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aR
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aT = 0
	goto e
Z:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ar = bV
	goto aa
ab:
	m.StepsLeft = b - 1
	bX = Fn5665(m, X)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aQ = X
		aR = aq
		aS = 0
		goto f
	}
	as = bX
	goto ac
ad:
	m.StepsLeft = b - 1
	b0 = Fn5271(m)
	a = m.M
	b = m.StepsLeft
	at = b0
	goto ae
af:
	m.StepsLeft = b - 1
	b2 = Fn10220(m, W, ao, as, ap, 0, at)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b3 = m.G1
	if b3 == aO {
		aQ = as
		aR = at
		aS = aO
		goto f
	}
	aP = b2
	goto ag
ah:
	aT = aP
	goto e
I:
	m.G0 = F + 16
	m.StepsLeft = b
	return t
J:
	m.StepsLeft = b - 1
	Fn5091(m, d, 25185224)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		z = N
		A = O
		B = P
		C = Q
		D = R
		E = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5091(m, c, 25185224)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		z = Y
		A = Z
		B = aa
		C = ab
		D = ac
		E = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bk, bl, bm, bn, bo, k, bp, bq, br, bs, bt, bu, d, e, w int32
	var as, V, at, bv, bw, bx, by, bz, bA, bB, f, bC, bD, au, E, c int32
	var bE, av, bF, bG, aw, W, ax, bH, bI, ay, F, x, bJ, bK, az, X int32
	var bL, bM, bN, bO, bP, aA, bQ, bR, l, aB, bS, bT, bU, bV, bW, bX int32
	var bY, Y, bZ, aC, G, aD, b0, H, b1, aE, b2, b3, Z, b4, y, aF int32
	var b5, b6, aa, b7, b8, aG, b9, aH, ca, aI, aJ, aK, cb, cc, cd, ce int32
	var cf, cg, aL, ch, ci, cj, ab, ck, I, cl, aM, n, g, cm, aN, cn int32
	var co, h, z, ac, cp, aO, cq, cr, aP, cs, ad, ct, aQ, cu, A, i int32
	var cv, aR, cw, cx, aS, cy, cz, aT, J, aU, aV, cA, ae, cB, cC, cD int32
	var cE, cF, K, cG, cH, cI, cJ, o, L, aW, aX, cK, cL, cM, cN, cO int32
	var cP, cQ, af, cR, cS, aY, B, j, cT, cU, aZ, cV, cW, a0, N, cX int32
	var a1, cY, cZ, ag, ah, c0, a2, c1, c2, a3, a4, a5, a6, c3, c4, c5 int32
	var c6, c7, c8, O, c9, da, db, a7, dc, ai, dd, a8, C, de, P, df int32
	var dg, dh, Q, di, a9, dj, dk, ba, bb, aj, dl, dm, dn, bc, do, bd int32
	var be, D, R, S, T, dp, bf, dq, dr, ds, dt, du, ak, dv, dw, dx int32
	var U, al, am, dy, dz, dA, dB, dC, dD, dE, an, dF, bg, dG, dH, ao int32
	var dI, bh, dJ, dK, bi, bj, dL, dM, dN, dO, dP, dQ, ap, dR, dS, dT int32
	var dU, dV, p, q, r, s, t, dW, dX, dY, dZ, d0, d1, u, d2, d3 int32
	var d4 int32
	var d5, aq, ar int64
	v = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	d = l0
	e = l1
	w = l2
	as = v
	V = v
	at = v
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	f = v
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	E = as
	c = at
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	ay = v
	F = E
	x = V
q:
	bJ = m.G1
	if ay&base.B2i32(bJ == 0) != 0 {
		n = d
		g = F
		goto d
	}
	bK = m.G1
	az = 0
	if base.B2i32(bK == az)|base.B2i32(f == az) != 0 {
		goto r
	}
	I = F
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	n = d
	g = I
d:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	h = n
	z = e
	ac = x
v:
	cp = m.G1
	if z != 0 {
		goto w
	}
	aO = 1
x:
	if aO != 0 {
		goto y
	}
	aQ = z
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	A = aQ
	i = ac
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	aS = g
D:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = aT
	aU = base.B2i32(aT == 10)
F:
	if aU != 0 {
		goto G
	}
	aV = 1
H:
	if aV != 0 {
		goto I
	}
	C = A
J:
	de = m.G1
	if de != 0 {
		goto K
	}
	P = c + 8
L:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	D = h
	R = C
	S = P
	T = i
b:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	dV = m.G1
	if dV == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	d = bp
	e = bq
	w = br
	as = bs
	V = bu
	at = bt
	goto k
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = t
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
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
	f = bB
	goto m
n:
	bD = m.G0
	au = bD - 32
	m.G0 = au
	E = base.B2i32(d <= 0)
	c = au
	goto o
p:
	if E != 0 {
		D = d
		R = e
		S = E
		T = V
		goto b
	}
	av = 2
	bF = *(*int32)(unsafe.Add(a, uint32(d<<(uint(av)%32)+e-4)))
	bG = m.G0
	aw = 16
	W = bG - aw
	m.G0 = W
	m.StepsLeft = b - 1
	ax = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ax
	bH = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bI = Fn10794(m, bH)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + aw
	ay = base.B2i32(bI == 0)
	F = av
	x = bF
	goto q
r:
	X = 0
	bL = m.G1
	if bL == 2 {
		goto S
	}
	l = x
	aB = X
T:
	bS = m.G1
	if bS == 2 {
		goto U
	}
	Y = X
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
	G = aB
	aD = X
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	H = G
Z:
	b1 = m.G1
	aE = 0
	if base.B2i32(b1 == aE)|base.B2i32(Y == aE) != 0 {
		goto aa
	}
	Z = l
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	y = Z
	aF = H
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
	aa = aF
af:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(Y == 1) != 0 {
		goto ag
	}
	aH = y
ah:
	ca = m.G1
	if ca == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		p = d
		q = e
		r = F
		s = x
		t = 0
		goto a
	}
	I = ab
	goto s
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	l = bQ
	aB = bR
	goto T
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aK
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	ab = 0
	goto c
U:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Y = bY
	goto V
W:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	G = aC
	aD = aC & 32768
	goto X
Y:
	if aD != 0 {
		y = l
		aF = G
		goto ad
	}
	H = int32(uint32(G)>>16) & 15
	goto Z
aa:
	m.StepsLeft = b - 1
	b2 = Fn5970(m, l, H)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aI = l
		aJ = H
		aK = 0
		goto e
	}
	Z = b2
	goto ab
ac:
	ab = Z
	goto c
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aa = b6
	goto af
ag:
	m.StepsLeft = b - 1
	b8 = Fn5970(m, y, aa)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b9 = m.G1
	if b9 == aG {
		aI = y
		aJ = aa
		aK = aG
		goto e
	}
	aH = b8
	goto ah
ai:
	ab = aH
	goto c
t:
	aM = d - 1
	if aM != 0 {
		n = aM
		g = I
		goto d
	}
	D = 0
	R = e
	S = I
	T = x
	goto b
u:
	aN = base.B2i32(n != 1)
	if n != 1 {
		D = n
		R = e
		S = g
		T = aN
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	co = *(*int32)(unsafe.Add(a, _consts[66]))
	h = cn
	z = co
	ac = aN
	goto v
w:
	aO = cp
	goto x
y:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 1) != 0 {
		goto aj
	}
	ad = z
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
am:
	aQ = ad
	goto z
aj:
	m.StepsLeft = b - 1
	cr = Fn9960(m, 25174782, 9)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cs = m.G1
	if cs == aP {
		p = h
		q = z
		r = g
		s = ac
		t = aP
		goto a
	}
	ad = cr
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[66])) = ad
	goto am
A:
	A = 1
	i = c + 28
	goto B
C:
	aR = 1
	m.StepsLeft = b - 1
	cw = Fn4466(m, g, 28508004, 0, aR, i)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aR {
		p = h
		q = A
		r = g
		s = i
		t = 2
		goto a
	}
	aS = cw
	goto D
E:
	J = aS
	aU = i
	goto F
G:
	aV = cy
	goto H
I:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto an
	}
	ai = A
ao:
	dd = m.G1
	if dd != 0 {
		goto ap
	}
	a8 = base.B2i32(ai != 0)
aq:
	C = a8
	goto J
an:
	ae = 0
	cB = m.G1
	if cB == 2 {
		goto ar
	}
	o = J
	L = 25174782
	aW = ae
	aX = ae
as:
	cK = m.G1
	if cK == 2 {
		goto at
	}
	af = ae
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	B = aW
	j = aX
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	cU = m.G1
	aZ = 0
	if base.B2i32(cU == aZ)|base.B2i32(af == aZ) != 0 {
		goto ay
	}
az:
	cW = m.G1
	if cW != 0 {
		goto aA
	}
	a0 = base.B2i32(o != 2)
aB:
	N = a0
f:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	a1 = N
aD:
	cY = m.G1
	if cY == 0 {
		goto aE
	}
	ag = o
	ah = L
aF:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(af == 1) != 0 {
		goto aG
	}
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dc = m.G1
	if dc == 1 {
		p = h
		q = A
		r = J
		s = i
		t = 3
		goto a
	}
	ai = a7
	goto ao
ar:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	cH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = cG
	L = cH
	aW = cJ
	aX = cI
	goto as
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = a6
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a5
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	a7 = 0
	goto g
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	af = cQ
	goto au
av:
	cS = m.G0
	aY = cS - 32
	m.G0 = aY
	B = 1
	j = aY
	goto aw
ax:
	switch o {
	case 0:
		goto aJ
	default:
	case 6:
		N = B
		goto f
	}
	a1 = B
	goto aD
aJ:
	N = 0
	goto f
ay:
	m.StepsLeft = b - 1
	Fn5068(m, 27758720, j)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		a3 = o
		a4 = L
		a5 = B
		a6 = 0
		goto h
	}
	goto az
aA:
	a0 = B
	goto aB
aC:
	m.G0 = j + 32
	a7 = N
	goto g
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = cZ
	ah = j + 16
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5050(m, ag, 27758720, ah)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		a3 = ag
		a4 = ah
		a5 = a1
		a6 = a2
		goto h
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	a8 = ai
	goto aq
K:
	P = J
	goto L
M:
	m.StepsLeft = b - 1
	Fn9824(m, P, h, 10)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		p = h
		q = C
		r = P
		s = i
		t = 4
		goto a
	}
	goto N
O:
	d5 = int64(*(*int32)(unsafe.Add(a, uint32(w+12))))
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(d5) <= uint64(int64(uint64(aq)>>3)) {
		goto aK
	}
	Q = w + 16
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	a9 = di & 8192
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if dj == 1 {
		goto aL
	}
	if a9 != 0 {
		goto aM
	}
	bc = Q
aN:
	if C != 0 {
		goto aO
	}
	ar = aq ^ 7
aP:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bc+base.I32_wrap_i64(int64(uint64(ar)>>3))))))
	bd = int32(uint32(do) >> (uint(base.I32_wrap_i64(ar)&7) % 32))
aQ:
	be = (0 - bd&1) & 6
aR:
	m.G0 = c + 32
	m.StepsLeft = b
	return be
aK:
	be = 2
	goto aR
aL:
	if a9 != 0 {
		goto aS
	}
	ba = Q
aT:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C != 0 {
		goto aU
	}
	aj = bb ^ 7
aV:
	dl = base.I32_div_s(aj, int32(8))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl+ba))))
	bd = int32(uint32(dm) >> (uint(aj&7) % 32))
	goto aQ
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	ba = dk
	goto aT
aU:
	aj = bb
	goto aV
aM:
	dn = *(*int32)(unsafe.Add(a, uint32(Q)))
	bc = dn
	goto aN
aO:
	ar = aq
	goto aP
P:
	bf = 1
	dq = m.G1
	if dq == 2 {
		goto aW
	}
	U = D
	al = bf
	am = bf
aX:
	dy = m.G1
	if dy == 2 {
		goto aY
	}
	an = 0
aZ:
	dF = m.G1
	bg = 0
	if base.B2i32(dF == bg)|base.B2i32(an == bg) != 0 {
		goto a0
	}
	ao = U
a1:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(an == 1) != 0 {
		goto a2
	}
a3:
	dK = m.G1
	if dK == 0 {
		goto a4
	}
a5:
	dU = m.G1
	if dU == 1 {
		p = D
		q = R
		r = S
		s = T
		t = 5
		goto a
	}
	goto Q
aW:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	dw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	U = dv
	al = dw
	am = dx
	goto aX
i:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bj
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = am
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	goto a5
aY:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	an = dE
	goto aZ
a0:
	m.StepsLeft = b - 1
	dG = Fn10814(m, U, al, am)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bi = U
		bj = 0
		goto i
	}
	ao = dG
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5224(m, ao)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dJ = m.G1
	if dJ == bh {
		bi = ao
		bj = bh
		goto i
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9795(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bP, bQ, bR, bS, bT, g, bU, bV, bW, bX, bY, bZ, b0, c, aH int32
	var aI, aJ, aK, ad, ae, b1, b2, b3, b4, b5, b6, b7, i, b8, b9, aL int32
	var aM, ca, j, k, B, r, cb, cc, af, C, l, cd, aN, aO, ag, D int32
	var ce, aP, ah, cf, aQ, cg, ch, E, ci, aR, aS, cj, ck, ai, aT, cl int32
	var aU, aV, aW, aj, cm, aX, ak, al, cn, aY, F, G, s, co, am, cp int32
	var cq, cr, cs, ct, n, cu, cv, cw, cx, cy, cz, an, H, I, J, aZ int32
	var a0, cA, cB, cC, cD, cE, cF, cG, ao, cH, cI, ap, a1, cJ, cK, cL int32
	var K, L, aq, cM, a2, a3, cN, cO, d, cP, cQ, a4, N, O, ar, cR int32
	var a5, a6, a7, cS, a8, a9, ba, bb, cT, bc, cU, cV, bd, be, bf, bg int32
	var cW, cX, cY, cZ, c0, c1, o, c2, c3, c4, bh, bi, c5, t, c6, bj int32
	var bk, P, bl, as, at, au, c7, bm, Q, c8, av, c9, da, db, dc, dd int32
	var p, de, df, dg, dh, di, dj, aw, R, S, T, bn, bo, dk, dl, dm int32
	var dn, do, dp, dq, ax, dr, ds, ay, bp, dt, du, dv, U, V, az, dw int32
	var bq, br, dx, dy, e, dz, dA, bs, W, X, aA, dB, bt, bu, bv, dC int32
	var bw, bx, by, bz, dD, bA, dE, dF, bB, bC, bD, bE, dG, dH, dI, dJ int32
	var dK, dL, q, dM, dN, dO, bF, dP, Y, dQ, bG, bH, Z, aB, aa, aC int32
	var aD, dR, dS, dT, u, dU, dV, dW, bI, bJ, ab, bK, bL, dX, dY, dZ int32
	var bM, aE, d0, bN, bO, d1, d2, ac, d3, d4, d5, aF, d6, aG, v, w int32
	var x, y, z, A, d7, d8, d9, ea, eb, ec, h, ed, ee, ef int32
	f = 0
	bP = m.G1
	if bP == 2 {
		goto l
	}
	c = l0
	aH = f
	aI = f
	aJ = f
	aK = f
	ad = f
	ae = f
m:
	b1 = m.G1
	if b1 == 2 {
		goto n
	}
	i = f
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	j = aH
	k = aI
	B = aJ
	r = aK
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	af = B
	C = ad
	l = ae
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	ag = k
	D = af
u:
	ce = m.G1
	if D != 0 {
		goto v
	}
	aP = 1
w:
	ah = 0
	cf = m.G1
	if base.B2i32(cf == ah)|base.B2i32(i == ah) != 0 {
		goto x
	}
	aQ = ah
y:
	if aQ != 0 {
		goto z
	}
	E = ag
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	aU = E
	aV = D
C:
	aW = aU
	aj = aV
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	F = aW
	G = aj
	s = C
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	t = j
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	P = t
	bl = F
	as = G
	at = s
	au = l
J:
	c7 = m.G1
	if c7 == 0 {
		goto K
	}
	Q = bl
L:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	Y = P
N:
	dQ = m.G1
	if dQ == 0 {
		goto O
	}
	bH = Q
P:
	Z = Y
	aB = bH
	aa = as
	aC = at
	aD = au
Q:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	u = aB
S:
	dU = m.G1
	dV = m.G1
	if dV != 0 {
		goto T
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = 127
	bJ = int32(uint32(dW)>>22) & bI
	ab = bJ
	bK = base.B2i32(bJ != bI)
U:
	if bK != 0 {
		goto V
	}
	bL = 1
W:
	if bL != 0 {
		goto X
	}
	aE = ab
Y:
	d0 = m.G1
	if d0 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bU
	aH = b0
	aI = bV
	aJ = bW
	aK = bX
	ad = bY
	ae = bZ
	goto m
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = A
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
n:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	i = b7
	goto o
p:
	b9 = m.G0
	aL = b9 - 16
	m.G0 = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, _consts[10]))
	j = ca
	k = aM
	B = aM & 8192
	r = aL
	goto q
r:
	if B != 0 {
		P = j
		bl = k
		as = B
		at = ad
		au = ae
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = 1
	C = base.B2i32(uint32(k&532676608) < 12582912)
	l = cc
	goto s
t:
	if C != 0 {
		aW = k
		aj = af
		goto D
	}
	aN = 127
	aO = int32(uint32(k)>>22) & aN
	ag = aO
	D = base.B2i32(aO != aN)
	goto u
v:
	aP = ce
	goto w
x:
	aQ = aP
	goto y
z:
	m.StepsLeft = b - 1
	cg = Fn4575(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		v = j
		w = ag
		x = D
		y = C
		z = l
		A = 0
		goto a
	}
	E = cg
	goto A
B:
	aR = 0
	if E < aR {
		ai = aR
		goto d
	}
	aS = E & 16777215
	cj = *(*int32)(unsafe.Add(a, _consts[21]))
	if cj <= aS {
		ai = 0
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS<<4)+uint32(_consts[22])))
	ai = ck
d:
	aT = ai + 12
	cl = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = aT
	aV = cl
	goto C
E:
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aX
	ak = aj + l + 16
	al = 24
	cn = base.B2i32(uint32(al) < uint32(ak))
	if uint32(al) < uint32(ak) {
		goto aa
	}
	aY = al
ab:
	F = aY
	G = cn
	s = aX
	goto F
aa:
	aY = ak
	goto ab
G:
	am = 0
	cp = m.G1
	if cp == 2 {
		goto ac
	}
	an = s
	H = j
	I = 5
	J = F
	aZ = am
	a0 = am
ad:
	cA = m.G1
	if cA == 2 {
		goto ae
	}
	ao = am
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	K = an
	L = aZ
	aq = a0
ah:
	cM = m.G1
	a2 = 0
	if base.B2i32(cM == a2)|base.B2i32(ao == a2) != 0 {
		goto ai
	}
	d = K
aj:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if d&3 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&31 != 26 {
		goto b
	}
	if N&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N & -131078
	a6 = N
	a7 = a4
al:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	a8 = a6
	a9 = a7
	ba = base.B2i32(cS&64 == 0)
am:
	if ba != 0 {
		goto an
	}
	bb = 1
ao:
	if bb != 0 {
		goto ap
	}
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bi = 1
	c5 = m.G1
	if c5 == bi {
		v = j
		w = F
		x = G
		y = s
		z = l
		A = bi
		goto a
	}
	t = bh
	goto H
ac:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = cu
	H = cz
	I = cv
	J = cw
	aZ = cx
	a0 = cy
	goto ad
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bg
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aq
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	bh = 0
	goto e
ae:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ao = cG
	goto af
ag:
	cI = m.G0
	ap = cI - 16
	m.G0 = ap
	a1 = 12
	cJ = *(*int32)(unsafe.Add(a, uint32(an+28)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+a1)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+328)))
	K = cL
	L = ap
	aq = ap + a1
	goto ah
ai:
	a3 = 1
	m.StepsLeft = b - 1
	cN = Fn5613(m, K, H, I, a3, J, aq)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a3 {
		bd = K
		be = I
		bf = J
		bg = 0
		goto f
	}
	d = cN
	goto aj
ak:
	a8 = I
	a9 = J
	ba = H
	goto am
b:
	O = int32(uint32(a4-12) >> 2)
	ar = 127
	cR = base.B2i32(uint32(O) < uint32(ar))
	if uint32(O) < uint32(ar) {
		goto as
	}
	a5 = ar
at:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a5<<19 | 1610612736
	a6 = cR
	a7 = O
	goto al
as:
	a5 = O
	goto at
an:
	bb = cP
	goto ao
ap:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ao == 1) != 0 {
		goto au
	}
av:
	goto aq
au:
	m.StepsLeft = b - 1
	Fn5614(m, d)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cU = m.G1
	if cU == bc {
		bd = d
		be = a8
		bf = a9
		bg = bc
		goto f
	}
	goto av
ar:
	m.G0 = L + 16
	bh = d
	goto e
I:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(t+16))) = uint8(bj)
	bk = t + 12
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	Z = t
	aB = bk
	aa = G
	aC = s
	aD = l
	goto Q
K:
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bm
	Q = bm
	goto L
M:
	av = 0
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	aw = Q
	R = P
	S = 8197
	T = 24
	bn = av
	bo = av
ax:
	dk = m.G1
	if dk == 2 {
		goto ay
	}
	ax = av
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	U = aw
	V = bn
	az = bo
aB:
	dw = m.G1
	bq = 0
	if base.B2i32(dw == bq)|base.B2i32(ax == bq) != 0 {
		goto aC
	}
	e = U
aD:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if e&3 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W&31 != 26 {
		goto c
	}
	if W&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W & -131078
	bu = W
	bv = bs
aF:
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	bw = bu
	bx = bv
	by = base.B2i32(dC&64 == 0)
aG:
	if by != 0 {
		goto aH
	}
	bz = 1
aI:
	if bz != 0 {
		goto aJ
	}
aK:
	dF = m.G1
	if dF == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dP = m.G1
	if dP == 1 {
		v = P
		w = Q
		x = as
		y = at
		z = au
		A = 2
		goto a
	}
	Y = bF
	goto N
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 24
	dd = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	df = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	di = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aw = de
	R = dj
	S = df
	T = dg
	bn = dh
	bo = di
	goto ax
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bE
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = az
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	bF = 0
	goto g
ay:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ax = dq
	goto az
aA:
	ds = m.G0
	ay = ds - 16
	m.G0 = ay
	bp = 12
	dt = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+bp)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+328)))
	U = dv
	V = ay
	az = ay + bp
	goto aB
aC:
	br = 1
	m.StepsLeft = b - 1
	dx = Fn5613(m, U, R, S, br, T, az)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == br {
		bB = U
		bC = S
		bD = T
		bE = 0
		goto h
	}
	e = dx
	goto aD
aE:
	bw = S
	bx = T
	by = R
	goto aG
c:
	X = int32(uint32(bs-12) >> 2)
	aA = 127
	dB = base.B2i32(uint32(X) < uint32(aA))
	if uint32(X) < uint32(aA) {
		goto aM
	}
	bt = aA
aN:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bt<<19 | 1610612736
	bu = dB
	bv = X
	goto aF
aM:
	bt = X
	goto aN
aH:
	bz = dz
	goto aI
aJ:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ax == 1) != 0 {
		goto aO
	}
aP:
	goto aK
aO:
	m.StepsLeft = b - 1
	Fn5614(m, e)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dE = m.G1
	if dE == bA {
		bB = e
		bC = bw
		bD = bx
		bE = bA
		goto h
	}
	goto aP
aL:
	m.G0 = V + 16
	bF = e
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(Y+20))) = 0
	bG = Y + 12
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
	bH = bG
	goto P
R:
	m.StepsLeft = b - 1
	dS = Fn9492(m, Z, c)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		v = Z
		w = aB
		x = aa
		y = aC
		z = aD
		A = 3
		goto a
	}
	u = dS
	goto S
T:
	ab = Z
	bK = aa
	goto U
V:
	bL = dU
	goto W
X:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 4) != 0 {
		goto aQ
	}
	bM = ab
aR:
	aE = bM
	goto Y
aQ:
	m.StepsLeft = b - 1
	dY = Fn4575(m, c)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		v = ab
		w = u
		x = aa
		y = aC
		z = aD
		A = 4
		goto a
	}
	bM = dY
	goto aR
Z:
	bN = 0
	if aE < bN {
		ac = bN
		goto i
	}
	bO = aE & 16777215
	d1 = *(*int32)(unsafe.Add(a, _consts[21]))
	if d1 <= bO {
		ac = 0
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[22])))
	ac = d2
i:
	d3 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if d3 != 1 {
		goto j
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+71))))
	if d4&1 != 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = d5 & -3145729
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch int32(uint32(d6)>>20)&3 - 1 {
	case 0:
		goto aS
	case 1, 2:
		goto aT
	default:
		aG = aF
	}
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
j:
	m.G0 = r + 16
	m.StepsLeft = b
	return u
aT:
	aG = aF | 2097152
	goto k
aS:
	aG = aF | 1048576
	goto k
}
func Fn9837(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = Fn4575(m, h)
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
	bc = *(*int32)(unsafe.Add(a, _consts[21]))
	if bc <= ao {
		D = 0
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[22])))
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
	bh = Fn9835(m, h, q)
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
		x = 28506500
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
	ar = 28507996
aq:
	x = ar
	goto b
ao:
	x = 28506496
	goto b
an:
	x = 28506492
	goto b
ap:
	ar = 28506428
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
	bq = Fn9494(m, H, f, av)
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
	bv = *(*int32)(unsafe.Add(a, _consts[68]))
	z = bv
	goto L
M:
	ay = bw
	goto N
O:
	m.StepsLeft = b - 1
	by = Fn9866(m, d)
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
	bB = 28508016
	K = *(*int32)(unsafe.Add(a, _consts[68]))
	if K != 0 {
		goto au
	}
	az = o
av:
	*(*int32)(unsafe.Add(a, _consts[68])) = az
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
	Fn8871(m, A)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aC
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn12707(m, A)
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
	b9 = Fn9867(m, L)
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
	cd = Fn9866(m, d)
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
	Y = 4614
	Z = W
	aa = 4615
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
	aH = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aH
	ad = aH
	ae = ac
	goto aM
aN:
	m.StepsLeft = b - 1
	cC = Fn5267(m, ad, Y, Z, aa, ab)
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
func Fn10089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bC, bD, bE, bF, bG, r, bH, bI, bJ, bK, bL, c, B, d, aC int32
	var aD, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, aE, s, t, bV, aF int32
	var ab, bW, aG, aH, bX, bY, bZ, b0, b1, ac, b2, b3, b4, G, ad, aI int32
	var b5, b6, b7, b8, b9, ca, cb, aJ, cc, cd, aK, x, ce, aL, aM, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, ae, cp, cq, cr, cs, ct, cu int32
	var aN, cv, y, cw, H, cx, cy, cz, cA, cB, af, cC, cD, cE, I, aO int32
	var aP, cF, cG, cH, cI, cJ, cK, cL, aQ, cM, cN, J, ag, K, cO, aR int32
	var aS, cP, cQ, cR, cS, cT, cU, cV, cW, cX, ah, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, z, c6, aT, aU, aV, c7, aW, ai, f, c8, c9, da, aj int32
	var aX, db, dc, ak, dd, aY, al, de, aZ, df, dg, A, dh, a0, a1, di int32
	var dj, dk, L, N, dl, O, dm, dn, do, dp, dq, P, dr, ds, dt, du int32
	var Q, a2, a3, am, dv, dw, dx, dy, dz, dA, dB, an, dC, dD, a4, dE int32
	var R, C, dF, a5, ao, dG, dH, S, dI, ap, dJ, dK, T, dL, aq, dM int32
	var dN, a6, a7, dO, a8, a9, ba, dP, dQ, dR, dS, dT, dU, U, dV, dW int32
	var dX, bb, dY, bc, D, E, dZ, d0, V, d1, d2, d3, d4, d5, ar, d6 int32
	var d7, d8, W, bd, be, d9, ea, eb, ec, ed, ee, ef, bf, eg, eh, X int32
	var as, Y, ei, bg, bh, ej, ek, el, em, en, eo, ep, eq, er, at, es int32
	var et, eu, ev, ew, bi, bj, au, ex, bk, ey, ez, eA, eB, eC, av, eD int32
	var bl, eE, eF, eG, eH, eI, eJ, eK, bm, eL, bn, eM, Z, eN, bo, bp int32
	var eO, eP, g, eQ, bq, br, bs, eR, bt, eS, eT, eU, eV, eW, eX, eY int32
	var aw, eZ, e0, e1, ax, e2, bu, ay, e3, i, j, k, l, n, e4, e5 int32
	var e6, e7, e8, e9, u, fa, fb, fc int32
	var bv, fd, fe, F, h, ff, fg, bw, bx, v, fh, by, bz, az, aA, aB int64
	var fi, fj, w, bA, bB, o, p, q int64
	_, _ = cP, ej
	aa = 0
	bv = 0
	bC = m.G1
	if bC == 2 {
		goto j
	}
	c = l0
	B = l1
	d = l2
	aC = aa
	aD = aa
	F = bv
	h = bv
k:
	bM = m.G1
	if bM == 2 {
		goto l
	}
	e = aa
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	s = aC
	t = aD
o:
	bV = m.G1
	if t != 0 {
		goto p
	}
	aF = 1
q:
	ab = 0
	bW = m.G1
	if base.B2i32(bW == ab)|base.B2i32(e == ab) != 0 {
		goto r
	}
	aG = ab
s:
	if aG != 0 {
		goto t
	}
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	y = B
w:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	v = F
y:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
A:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	z = d
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
	ai = y
	f = t
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	al = ai
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	A = al
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	N = c
K:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	bc = N
M:
	D = bc
	E = A
b:
	dZ = m.G1
	if dZ|z == 0 {
		ay = 2
		goto d
	}
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	az = h
O:
	ew = m.G1
	if ew == 0 {
		goto P
	}
	au = D
	aB = v
Q:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	bu = au
S:
	ay = bu
d:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 36
	bG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fd = *(*int64)(unsafe.Add(a, uint32(r)+20))
	fe = *(*int64)(unsafe.Add(a, uint32(r)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bH
	B = bL
	d = bI
	aC = bJ
	aD = bK
	F = fd
	h = fe
	goto k
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = n
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = q
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 36
	m.StepsLeft = b
	return 0
l:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto m
n:
	bU = m.G0
	aE = bU - 16
	m.G0 = aE
	s = aE
	t = base.B2i32(d == 2)
	goto o
p:
	aF = bV
	goto q
r:
	aG = aF
	goto s
t:
	aH = 0
	bX = m.G1
	if bX == 2 {
		goto U
	}
	G = s
	ad = d
	aI = aH
V:
	b5 = m.G1
	if b5 == 2 {
		goto W
	}
	aJ = aH
X:
	cc = m.G1
	if cc == 0 {
		goto Y
	}
	x = aI
Z:
	ce = m.G1
	aL = 0
	if base.B2i32(ce == aL)|base.B2i32(aJ == aL) != 0 {
		goto aa
	}
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
e:
	cs = m.G1
	if cs == 1 {
		i = c
		j = B
		k = d
		l = t
		p = F
		q = h
		n = 0
		goto a
	}
	goto u
U:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	G = b2
	ad = b3
	aI = b4
	goto V
ad:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = x
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto e
W:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aJ = cb
	goto X
Y:
	cd = m.G0
	aK = cd - 16
	m.G0 = aK
	x = aK
	goto Z
aa:
	aM = 1
	m.StepsLeft = b - 1
	Fn10349(m, x, ad, aM)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aM {
		goto ad
	}
	goto ab
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(G))) = ff
	ci = base.I32_div_s(ch, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_s(ci)
	m.G0 = x + 16
	goto e
v:
	m.StepsLeft = b - 1
	cu = Fn10090(m, c, B)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cv = m.G1
	if cv == aN {
		i = c
		j = B
		k = d
		l = t
		p = F
		q = h
		n = aN
		goto a
	}
	y = cu
	goto w
x:
	H = 0
	cx = m.G1
	if cx == 2 {
		goto ae
	}
	I = H
	aO = H
	aP = H
af:
	cF = m.G1
	if cF == 2 {
		goto ag
	}
	aQ = H
ah:
	cM = m.G1
	if cM == 0 {
		goto ai
	}
	ag = aO
	K = aP
aj:
	cO = m.G1
	aR = 0
	if base.B2i32(cO == aR)|base.B2i32(aQ == aR) != 0 {
		goto ak
	}
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c1 = m.G1
	if c1 == 1 {
		i = c
		j = y
		k = d
		l = t
		p = F
		q = h
		n = 2
		goto a
	}
	v = bx
	goto y
ae:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	I = cC
	aO = cE
	aP = cD
	goto af
an:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bx = 0
	goto f
ag:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aQ = cL
	goto ah
ai:
	cN = m.G0
	J = cN - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	ag = J + 8
	K = J
	goto aj
ak:
	aS = 0
	m.StepsLeft = b - 1
	cP = Fn12463(m, aS, 1000000000, ag)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto an
	}
	goto al
am:
	fg = *(*int64)(unsafe.Add(a, uint32(K)+8))
	bw = base.I64_div_u_s(fg, int64(1000000000))
	if I != 0 {
		goto ao
	}
ap:
	m.G0 = K + 16
	bx = bw
	goto f
ao:
	*(*int64)(unsafe.Add(a, uint32(I))) = bw
	goto ap
z:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	goto A
B:
	m.StepsLeft = b - 1
	c4 = Fn5267(m, c, 4688, s, 4689, y)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = c
		j = y
		k = d
		l = t
		p = v
		q = h
		n = 3
		goto a
	}
	z = c4
	goto C
D:
	aT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+180)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV&8192 != 0 {
		goto aq
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = c7
ar:
	ai = aW
	f = aT
	goto E
aq:
	aW = int32(uint32(aV)>>15) & 127
	goto ar
F:
	if ai == 0 {
		goto as
	}
	aX = f + 160
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dc = db & 127
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(dc)
	ak = c + 16
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd | 2
	aY = ak
at:
	al = aY
	goto G
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	da = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aj = c9 & (da ^ -1)
	if aj != 0 {
		aY = aj
		goto at
	}
	D = c
	E = aj
	goto b
H:
	aZ = 1
	m.StepsLeft = b - 1
	df = Fn10044(m, f, aZ)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == aZ {
		i = c
		j = al
		k = z
		l = f
		p = v
		q = h
		n = 4
		goto a
	}
	A = df
	goto I
J:
	if A == 0 {
		goto au
	}
av:
	dj = *(*int32)(unsafe.Add(a, uint32(f+248)))
	if dj == 0 {
		goto aw
	}
	L = 2
ax:
	if L == 2 {
		D = L
		E = A
		goto b
	}
	N = L
	goto K
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	di = base.B2i32(a0&(a1^-1)&10 == 0)
	if a0&(a1^-1)&10 == 0 {
		D = di
		E = A
		goto b
	}
	goto av
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(f+244)))
	L = dk
	goto ax
L:
	O = 0
	dm = m.G1
	if dm == 2 {
		goto ay
	}
	Q = N
	a2 = O
	a3 = O
	am = O
az:
	dv = m.G1
	if dv == 2 {
		goto aA
	}
	an = O
aB:
	dC = m.G1
	if dC == 0 {
		goto aC
	}
	R = a2
	C = a3
aD:
	dF = m.G1
	a5 = 0
	if base.B2i32(dF == a5)|base.B2i32(an == a5) != 0 {
		goto aE
	}
	S = R
aF:
	dI = m.G1
	if dI != 0 {
		goto aG
	}
	ap = base.B2i32(S != 10)
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	T = S
aJ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(an == 1) != 0 {
		goto aK
	}
	a6 = T
aL:
	a7 = a6
aM:
	dO = m.G1
	if dO == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dY = m.G1
	if dY == 1 {
		i = N
		j = A
		k = z
		l = f
		p = v
		q = h
		n = 5
		goto a
	}
	bc = bb
	goto M
ay:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	du = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = dr
	a2 = du
	a3 = ds
	am = dt
	goto az
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ba
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a9
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bb = 0
	goto g
aA:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	an = dB
	goto aB
aC:
	dD = m.G0
	a4 = dD - 16
	m.G0 = a4
	dE = *(*int32)(unsafe.Add(a, _consts[69]))
	R = dE
	C = a4
	goto aD
aE:
	ao = 0
	m.StepsLeft = b - 1
	dG = Fn11028(m, Q, R, ao, ao)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		a8 = R
		a9 = am
		ba = ao
		goto h
	}
	S = dG
	goto aF
aG:
	ap = am
	goto aH
aI:
	if ap != 0 {
		a7 = S
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	dK = *(*int32)(unsafe.Add(a, _consts[70]))
	T = dK
	goto aJ
aK:
	aq = 1
	m.StepsLeft = b - 1
	dM = Fn10848(m, Q, T, aq, C)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == aq {
		a8 = T
		a9 = ap
		ba = aq
		goto h
	}
	a6 = dM
	goto aL
aN:
	m.G0 = C + 16
	bb = a7
	goto g
N:
	V = 0
	d1 = m.G1
	if d1 == 2 {
		goto aO
	}
	W = V
	bd = V
	be = V
aP:
	d9 = m.G1
	if d9 == 2 {
		goto aQ
	}
	bf = V
aR:
	eg = m.G1
	if eg == 0 {
		goto aS
	}
	as = bd
	Y = be
aT:
	ei = m.G1
	bg = 0
	if base.B2i32(ei == bg)|base.B2i32(bf == bg) != 0 {
		goto aU
	}
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ev = m.G1
	if ev == 1 {
		i = D
		j = E
		k = z
		l = f
		p = v
		q = h
		n = 6
		goto a
	}
	az = bz
	goto O
aO:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 12
	d5 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	W = d6
	bd = d8
	be = d7
	goto aP
aX:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bh
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(at))) = W
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	bz = 0
	goto i
aQ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bf = ef
	goto aR
aS:
	eh = m.G0
	X = eh - 16
	m.G0 = X
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	as = X + 8
	Y = X
	goto aT
aU:
	bh = 0
	m.StepsLeft = b - 1
	ej = Fn12463(m, bh, 1000000000, as)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aX
	}
	goto aV
aW:
	fh = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	by = base.I64_div_u_s(fh, int64(1000000000))
	if W != 0 {
		goto aY
	}
aZ:
	m.G0 = Y + 16
	bz = by
	goto i
aY:
	*(*int64)(unsafe.Add(a, uint32(W))) = by
	goto aZ
P:
	aA = az - v
	bi = base.B2i32(2147483647 < uint64(aA+1073741824))
	if bi != 0 {
		au = bi
		aB = aA
		goto Q
	}
	bj = 1
	ay = base.I32_wrap_i64(aA)<<(uint(bj)%32) | bj
	goto d
R:
	bk = 0
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	w = aB
	bl = bk
	bA = 0
a1:
	eE = m.G1
	if eE == 2 {
		goto a2
	}
	bm = bk
a3:
	eL = m.G1
	if eL == 0 {
		goto a4
	}
	Z = bl
	o = bA
a5:
	eN = m.G1
	bo = 0
	if base.B2i32(eN == bo)|base.B2i32(bm == bo) != 0 {
		goto a6
	}
	g = Z
a7:
	eQ = m.G1
	if eQ == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e2 = m.G1
	if e2 == 1 {
		i = au
		j = E
		k = z
		l = f
		p = aB
		q = az
		n = 7
		goto a
	}
	bu = ax
	goto S
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 20
	eC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eC)))
	fi = *(*int64)(unsafe.Add(a, uint32(av)))
	fj = *(*int64)(unsafe.Add(a, uint32(av)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	w = fi
	bl = eD
	bA = fj
	goto a1
a9:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = w
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = o
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 20
	ax = 0
	goto c
a2:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bm = eK
	goto a3
a4:
	if !(uint64(w+1073741824) <= 2147483647) {
		bB = w >> 63
		eM = *(*int32)(unsafe.Add(a, _consts[23]))
		Z = eM
		o = bB ^ w - bB
		goto a5
	}
	bn = 1
	ax = base.I32_wrap_i64(w)<<(uint(bn)%32) | bn
	goto c
a6:
	bp = 1
	m.StepsLeft = b - 1
	eO = Fn4188(m, Z, 2, bp)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == bp {
		goto a9
	}
	g = eO
	goto a7
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if bq&16384 != 0 {
		goto ba
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(eR))) = o
	if 4294967296 <= uint64(o) {
		goto bb
	}
	bt = base.B2i32(base.I32_wrap_i64(o) != 0)
bc:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bt
bd:
	if w < 0 {
		goto be
	}
bf:
	ax = g
	goto c
ba:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = o
	if base.I32_wrap_i64(o) != 0 {
		goto bg
	}
	br = 0
bh:
	if 4294967296 <= uint64(o) {
		goto bi
	}
	bs = br
bj:
	*(*int32)(unsafe.Add(a, uint32(g))) = bq&-16744449 | bs
	goto bd
bg:
	br = 32768
	goto bh
bi:
	bs = 65536
	goto bj
bb:
	bt = 2
	goto bc
be:
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eS & -8193
	goto bf
T:
	m.G0 = s + 16
	m.StepsLeft = b
	return ay
}
func Fn10179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aG, aH, aI, aJ, aK, r, aL, aM, aN, aO, aP, aQ, s, f, V int32
	var x, K, y, aR, aS, aT, aU, aV, aW, aX, e, aY, W, X, c, aZ int32
	var a0, d, a1, Y, a2, Z, a3, a4, L, a5, v, a6, aa, a7, ab, ac int32
	var ad, a8, a9, ba, bb, ae, bc, bd, af, be, ag, ah, bf, bg, g, h int32
	var bh, bi, ai, bj, t, bk, bl, bm, z, bn, aj, ak, A, B, bo, al int32
	var bp, bq, br, bs, bt, am, bu, bv, C, an, bw, bx, N, by, bz, bA int32
	var bB, bC, bD, bE, bF, ao, bG, bH, ap, bI, bJ, bK, bL, bM, bN, bO int32
	var aq, bP, bQ, bR, ar, bS, as, bT, bU, bV, at, D, E, F, G, H int32
	var bW, bX, w, bY, au, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, O int32
	var b9, ca, cb, cc, cd, ce, cf, P, cg, ch, av, ci, cj, aw, ck, cl int32
	var ax, cm, cn, co, cp, cq, ay, cr, cs, ct, cu, cv, cw, cx, az, aA int32
	var aB, aC, aD, aE, cy, cz, cA, cB, cC, cD, I, cE, cF, cG, cH, Q int32
	var R, S, T, cI, cJ, cK, cL, cM, cN, cO, cP, aF, U, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, J, cY, cZ, c0, c1, c2, i, j, k, l, n int32
	var o, p, c3, c4, c5, c6, c7, c8, u, c9, da, db int32
	_ = bZ
	q = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	s = l0
	f = l1
	V = q
	x = q
	K = q
	y = q
e:
	aR = m.G1
	if aR == 2 {
		goto f
	}
	e = q
g:
	aY = m.G1
	if aY == 0 {
		goto h
	}
	X = q
	c = V
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	d = K
k:
	a1 = m.G1
	if d != 0 {
		goto l
	}
	Y = 1
m:
	if Y != 0 {
		goto n
	}
	v = s
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	g = x
	h = y
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	t = f
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	z = v
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	A = z
	B = c
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	as = A
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	at = as
	D = t
	E = B
	F = g
	G = d
	H = h
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	w = at
C:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	az = w
	aA = D
	aB = E
	aC = F
	aD = G
	aE = H
I:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 6) != 0 {
		goto J
	}
K:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = aL
	f = aQ
	V = aM
	x = aN
	K = aO
	y = aP
	goto e
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = p
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	m.StepsLeft = b
	return 0
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	e = aX
	goto g
h:
	W = *(*int32)(unsafe.Add(a, _consts[71]))
	X = base.B2i32(W == 0)
	c = W
	goto i
j:
	if X != 0 {
		at = s
		D = f
		E = c
		F = x
		G = K
		H = y
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+168)))
	d = a0
	goto k
l:
	Y = a1
	goto m
n:
	a2 = m.G1
	Z = 0
	if base.B2i32(a2 == Z)|base.B2i32(e == Z) != 0 {
		goto M
	}
	L = s
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	v = L
	goto o
M:
	m.StepsLeft = b - 1
	a3 = m.T0[s].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = s
		j = f
		k = c
		l = x
		n = d
		o = y
		p = 0
		goto a
	}
	L = a3
	goto N
O:
	m.StepsLeft = b
	return L
p:
	aa = c + 192
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = ac + 228
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ab != a8 {
		goto P
	}
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	ba = *(*int32)(unsafe.Add(a, uint32(ac+244)))
	if ba != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = bd + 172
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = be - 1
	ag = c + 160
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah&3 == 1 {
		goto T
	}
U:
	g = a9
	h = a7
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(c+164))) = 0
	goto Q
R:
	bb = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ae = bb + 16
	bc = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bc | 4
	goto S
T:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bg = ah&252 | bf&3
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bg)
	goto U
r:
	m.StepsLeft = b - 1
	bi = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bj = m.G1
	if bj == ai {
		i = v
		j = f
		k = c
		l = g
		n = d
		o = h
		p = ai
		goto a
	}
	t = bi
	goto s
t:
	m.StepsLeft = b - 1
	bl = Fn10166(m, c, d, h, g, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		i = v
		j = t
		k = c
		l = g
		n = d
		o = h
		p = 2
		goto a
	}
	z = bl
	goto u
v:
	if z == 0 {
		az = z
		aA = t
		aB = c
		aC = g
		aD = d
		aE = h
		goto I
	}
	aj = c + 24
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[73]))) = 0
	A = ak + 112
	B = aj
	goto w
x:
	al = 0
	bp = m.G1
	if bp == 2 {
		goto V
	}
	C = A
	an = al
W:
	bw = m.G0
	bx = m.G1
	if bx != 0 {
		goto X
	}
	N = bw
Y:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto Z
	}
	ao = al
aa:
	if base.B2i32(by == 0)|base.B2i32(ao == 0) != 0 {
		goto ab
	}
	ap = C
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bS = m.G1
	if bS == 1 {
		i = A
		j = t
		k = B
		l = g
		n = d
		o = h
		p = 3
		goto a
	}
	as = ar
	goto y
ae:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = C
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = N
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	ar = 0
	goto b
V:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+4))
	C = bu
	an = bv
	goto W
X:
	N = an
	goto Y
Z:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ao = bF
	goto aa
ab:
	m.StepsLeft = b - 1
	bG = Fn12372(m, C)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ae
	}
	ap = bG
	goto ac
ad:
	m.G0 = N
	ar = ap
	goto b
z:
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	bV = m.G0
	*(*int32)(unsafe.Add(a, uint32(bU+104))) = bV - 4
	m.StepsLeft = b
	return t
B:
	bX = *(*int32)(unsafe.Add(a, _consts[72]))
	w = bX
	goto C
D:
	au = 1
	m.StepsLeft = b - 1
	bZ = Fn12649(m, 25396432, 61, au, w)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == au {
		i = w
		j = D
		k = E
		l = F
		n = G
		o = H
		p = 4
		goto a
	}
	goto E
F:
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	O = 1
ag:
	b9 = m.G1
	if b9 == 2 {
		goto ah
	}
	P = 0
ai:
	cg = m.G1
	if cg == 0 {
		goto aj
	}
ak:
	ch = m.G1
	av = 0
	if base.B2i32(ch == av)|base.B2i32(P == av) != 0 {
		goto al
	}
am:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto an
	}
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
aq:
	cw = m.G1
	if cw == 1 {
		i = w
		j = D
		k = E
		l = F
		n = G
		o = H
		p = 5
		goto a
	}
	goto G
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	O = b8
	goto ag
c:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + ay
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + ay
	goto aq
ah:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	P = cf
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn12554(m)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	Fn12633(m)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		ax = 0
		goto c
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn12432(m, O)
	a = m.M
	b = m.StepsLeft
	aw = 1
	ck = m.G1
	if ck == aw {
		ax = aw
		goto c
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	Q = 25299024
	R = 2360
	S = 25238338
	T = 25288923
as:
	cI = m.G1
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	aF = 0
au:
	if base.B2i32(cI == 0)|base.B2i32(aF == 0) != 0 {
		goto av
	}
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
ay:
	c1 = m.G1
	if c1 == 1 {
		i = az
		j = aA
		k = aB
		l = aC
		n = aD
		o = aE
		p = 6
		goto a
	}
	goto K
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Q = cE
	R = cF
	S = cG
	T = cH
	goto as
az:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = U
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = T
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	goto ay
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aF = cP
	goto au
av:
	U = 0
	m.StepsLeft = b - 1
	Fn5087(m, Q, R, S, T, U, U)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aV, aW, aX, aY, aZ, o, a0, a1, a2, a3, a4, a5, d, c, ar int32
	var J, as, p, a6, a7, a8, a9, ba, bb, bc, e, bd, be, at, K, v int32
	var bf, au, bg, av, bh, U, V, W, bi, aw, bj, bk, X, bl, ax, w int32
	var bm, bn, ay, bo, x, bp, y, bq, az, z, br, bs, L, n, q, bt int32
	var aA, bu, bv, bw, bx, by, A, bz, bA, bB, bC, bD, N, Y, Z, aa int32
	var ab, bE, bF, bG, bH, bI, bJ, bK, bL, aB, aC, bM, bN, aD, bO, bP int32
	var bQ, bR, bS, bT, bU, B, bV, bW, bX, aE, bY, r, bZ, b0, aF, aG int32
	var b1, b2, b3, ac, b4, aH, ad, b5, aI, b6, b7, b8, b9, ca, aJ, cb int32
	var cc, ae, aK, cd, ce, cf, cg, ch, ci, cj, aL, ck, cl, af, cm, ag int32
	var ah, cn, aM, co, cp, cq, cr, cs, ct, cu, cv, aN, cw, cx, cy, cz int32
	var cA, ai, aj, ak, cB, cC, cD, aO, cE, al, C, O, P, cF, cG, cH int32
	var Q, cI, aP, cJ, cK, cL, cM, cN, am, cO, cP, cQ, f, R, an, cR int32
	var cS, cT, cU, cV, cW, cX, s, cY, aQ, cZ, c0, g, c1, D, c2, ao int32
	var E, c3, aR, c4, aS, c5, c6, c7, c8, F, c9, aT, da, db, S, dc int32
	var dd, de, df, T, dg, dh, di, G, H, I, dj, dk, dl, dm, dn, do int32
	var ap, dp, dq, dr, aU, ds, aq, dt, du, dv, dw, h, i, j, k, l int32
	var dx, dy, dz, dA, dB, dC, t, dD, dE, dF int32
	_ = du
	u = 0
	aV = m.G1
	if aV == 2 {
		goto l
	}
	d = l0
	c = l1
	ar = u
	J = u
	as = u
	p = u
m:
	a6 = m.G1
	if a6 == 2 {
		goto n
	}
	e = u
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	K = ar
	v = as
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	W = K
s:
	bi = m.G1
	aw = 0
	if base.B2i32(bi == aw)|base.B2i32(e == aw) != 0 {
		goto t
	}
	X = W
u:
	bl = m.G1
	if X != 0 {
		goto v
	}
	ax = 1
w:
	if ax == 0 {
		goto c
	}
	w = X
e:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	x = w
y:
	bp = m.G1
	if bp != 0 {
		goto z
	}
	y = x - 2
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	L = x
	n = y
	q = p
C:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	r = L
E:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto F
	}
	aF = base.B2i32(r == 2)
G:
	if aF != 0 {
		goto H
	}
	aG = 1
I:
	if aG != 0 {
		goto J
	}
	ad = r
K:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	cA = m.G1
	if cA == 0 {
		goto N
	}
	ai = ad
	aj = n
	ak = q
O:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	aO = c
Q:
	cE = m.G1
	if cE == 0 {
		goto c
	}
	al = aO
	C = ai
	O = aj
	P = ak
R:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	Q = al
T:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	aq = Q
V:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
c:
	dw = m.G1
	if dw == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = a0
	c = a5
	ar = a1
	J = a2
	as = a3
	p = a4
	goto m
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = l
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	m.StepsLeft = b
	return 0
n:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = bc
	goto o
p:
	be = m.G0
	at = be - 16
	m.G0 = at
	K = base.B2i32(c == 2)
	v = at
	goto q
r:
	if K != 0 {
		w = K
		goto e
	}
	au = c & 1
	if au != 0 {
		w = au
		goto e
	}
	bg = base.B2i32(c == 0)
	if c == 0 {
		V = bg
		goto h
	}
	av = c & 2
	if av != 0 {
		V = av
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	U = bh&31 - 5
	switch U {
	case 0, 5:
		w = U
		goto e
	default:
		V = U
	}
h:
	W = V
	goto s
t:
	m.StepsLeft = b - 1
	bj = Fn10418(m, c, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = c
		i = W
		j = J
		k = p
		l = 0
		goto a
	}
	X = bj
	goto u
v:
	ax = bl
	goto w
x:
	m.StepsLeft = b - 1
	bn = Fn10338(m, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bo = m.G1
	if bo == ay {
		h = c
		i = w
		j = J
		k = p
		l = ay
		goto a
	}
	x = bn
	goto y
z:
	y = J
	goto A
B:
	switch y {
	case 0:
	default:
		al = c
		C = x
		O = y
		P = p
		goto R
	case 8:
		ai = x
		aj = y
		ak = p
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	if d == 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	z = d + 4
d:
	br = *(*int32)(unsafe.Add(a, _consts[74]))
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	L = bs
	n = br
	q = v + 12
	goto C
i:
	switch d {
	case 0:
		z = 28506500
		goto d
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	az = 28507996
ab:
	z = az
	goto d
Z:
	z = 28506496
	goto d
Y:
	z = 28506492
	goto d
aa:
	az = 28506428
	goto ab
D:
	aA = 2
	bu = m.G1
	if bu == aA {
		goto ac
	}
	N = L
	Y = n
	Z = 1
	aa = q
	ab = aA
ad:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto ae
	}
	aB = 0
af:
	if base.B2i32(bE == 0)|base.B2i32(aB == 0) != 0 {
		goto ag
	}
	aD = N
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G1
	if bY == 1 {
		h = c
		i = L
		j = n
		k = q
		l = 2
		goto a
	}
	r = aE
	goto E
ac:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	N = bz
	Y = bA
	Z = bB
	aa = bC
	ab = bD
	goto ad
aj:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aC
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ab
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	aE = 0
	goto j
ae:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aB = bL
	goto af
ag:
	aC = 0
	m.StepsLeft = b - 1
	bM = Fn10863(m, N, Y, Z, aa, ab, aC)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto aj
	}
	aD = bM
	goto ah
ai:
	aE = aD
	goto j
F:
	aF = n
	goto G
H:
	aG = bZ
	goto I
J:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 3) != 0 {
		goto ak
	}
	ac = r
al:
	b4 = m.G1
	if ac != 0 {
		goto am
	}
	aH = 1
an:
	if aH == 0 {
		goto c
	}
	ad = ac
	goto K
ak:
	m.StepsLeft = b - 1
	b2 = Fn10418(m, r, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		h = c
		i = r
		j = n
		k = q
		l = 3
		goto a
	}
	ac = b2
	goto al
am:
	aH = b4
	goto an
L:
	aI = 0
	b6 = m.G1
	if b6 == 2 {
		goto ao
	}
	ae = c
	aK = aI
ap:
	cd = m.G1
	if cd == 2 {
		goto aq
	}
	aL = aI
ar:
	ck = m.G1
	if ck == 0 {
		goto as
	}
	ag = ae
	ah = aK
at:
	cn = m.G1
	aM = 0
	if base.B2i32(cn == aM)|base.B2i32(aL == aM) != 0 {
		goto au
	}
av:
	cp = m.G1
	if cp == 0 {
		goto aw
	}
ax:
	cz = m.G1
	if cz == 1 {
		h = c
		i = ad
		j = n
		k = q
		l = 4
		goto a
	}
	goto M
ao:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ae = cb
	aK = cc
	goto ap
ay:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ag
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ah
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	goto ax
aq:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aL = cj
	goto ar
as:
	cl = m.G0
	af = cl - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = cm
	ah = af
	goto at
au:
	m.StepsLeft = b - 1
	Fn5050(m, ag, 25386819, ah)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ay
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	cC = Fn10336(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = c
		i = ai
		j = aj
		k = ak
		l = 5
		goto a
	}
	aO = cC
	goto Q
S:
	m.StepsLeft = b - 1
	cG = Fn10340(m, C)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		h = al
		i = C
		j = O
		k = P
		l = 6
		goto a
	}
	Q = cG
	goto T
U:
	aP = 0
	cJ = m.G1
	if cJ == 2 {
		goto az
	}
	f = d
	R = Q
	an = aP
aA:
	cR = m.G1
	if cR == 2 {
		goto aB
	}
	s = aP
aC:
	cY = m.G1
	aQ = 0
	if base.B2i32(cY == aQ)|base.B2i32(s == aQ) != 0 {
		goto aD
	}
	g = R
aE:
	c1 = m.G1
	if c1 != 0 {
		goto aF
	}
	D = base.B2i32(f == 0)
aG:
	c2 = m.G1
	if c2 == 0 {
		goto aH
	}
	E = D
aI:
	c3 = m.G1
	if E != 0 {
		goto aJ
	}
	aR = 1
aK:
	if aR != 0 {
		goto aL
	}
aM:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(s == 2) != 0 {
		goto aN
	}
	F = E
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	S = F
aQ:
	dc = m.G1
	if dc == 0 {
		goto aR
	}
aS:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(s == 3) != 0 {
		goto aT
	}
f:
	df = m.G1
	if df == 0 {
		goto aU
	}
	T = S
g:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(s == 4) != 0 {
		goto aV
	}
aW:
	di = m.G1
	if di == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ds = m.G1
	if ds == 1 {
		h = Q
		i = C
		j = O
		k = P
		l = 7
		goto a
	}
	aq = aU
	goto V
az:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	cP = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f = cO
	R = cQ
	an = cP
	goto aA
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = I
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = f
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = H
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	aU = 0
	goto k
aB:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	s = cX
	goto aC
aD:
	m.StepsLeft = b - 1
	cZ = Fn10347(m, R)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		G = R
		H = an
		I = 0
		goto b
	}
	g = cZ
	goto aE
aF:
	D = an
	goto aG
aH:
	if D != 0 {
		T = D
		goto g
	}
	if f&3 != 0 {
		T = D
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao&2048 != 0 {
		T = ao
		goto g
	}
	E = base.B2i32(ao&16415 != 16389)
	goto aI
aJ:
	aR = c3
	goto aK
aL:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(s == 1) != 0 {
		goto aY
	}
aZ:
	goto aM
aY:
	m.StepsLeft = b - 1
	Fn9531(m, f)
	a = m.M
	b = m.StepsLeft
	aS = 1
	c5 = m.G1
	if c5 == aS {
		G = g
		H = E
		I = aS
		goto b
	}
	goto aZ
aN:
	m.StepsLeft = b - 1
	c7 = Fn10335(m, f)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		G = g
		H = E
		I = 2
		goto b
	}
	F = c7
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(F+16))) = g
	aT = F + 28
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	db = da&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(db)
	S = base.B2i32(g == 0)
	goto aQ
aR:
	if S != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5620(m, f, g)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		G = g
		H = S
		I = 3
		goto b
	}
	goto f
aU:
	aU = f
	goto k
aV:
	m.StepsLeft = b - 1
	Fn5194(m, f)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		G = g
		H = T
		I = 4
		goto b
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	du = Fn10354(m, aq)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = aq
		i = C
		j = O
		k = P
		l = 8
		goto a
	}
	goto c
X:
	m.G0 = v + 16
	m.StepsLeft = b
	return d
}
func Fn10629(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bI, bJ, bK, bL, bM, l, bN, bO, bP, bQ, bR, bS, c, n, az int32
	var aA, aB, y, bT, bU, bV, bW, bX, bY, bZ, i, b0, b1, aC, b2, b3 int32
	var z, d, f, b4, b5, V, W, aD, aE, b6, b7, b8, aF, H, b9, aG int32
	var A, ca, cb, cc, cd, ce, I, cf, cg, ch, ci, J, aH, aI, aJ, cj int32
	var ck, cl, cm, cn, co, cp, aK, cq, cr, X, aL, aM, aN, aO, aP, cs int32
	var K, ct, aQ, L, aR, N, cu, aS, cv, aT, aU, aV, aW, aX, cw, Y int32
	var Z, cx, aY, aa, cy, cz, cA, cB, cC, cD, cE, cF, O, cG, cH, cI int32
	var cJ, ab, cK, j, cL, ac, cM, cN, g, cO, ad, ae, P, aZ, a0, a1 int32
	var a2, a3, af, a4, a5, ag, a6, a7, ah, a8, a9, cP, ai, B, cQ, ba int32
	var cR, bb, cS, cT, o, cU, cV, cW, cX, cY, cZ, c0, aj, c1, c2, c3 int32
	var ak, C, al, c4, c5, c6, c7, c8, c9, da, bc, db, bd, am, dc, be int32
	var dd, de, df, dg, dh, di, dj, dk, an, dl, dm, dn, bf, do, ao, dp int32
	var bg, bh, dq, D, e, bi, dr, ds, bj, bk, dt, ap, aq, bl, bm, ar int32
	var Q, bn, bo, bp, bq, br, bs, R, k, E, S, du, bt, p, dv, dw int32
	var bu, bv, as, F, T, G, dx, bw, dy, bx, by, h, dz, bz, dA, dB int32
	var at, dC, bA, dD, bB, bC, au, av, aw, ax, dE, dF, U, dG, dH, dI int32
	var bD, bE, bF, bG, bH, dJ, dK, ay, dL, dM, dN, q, r, s, t, u int32
	var v, dO, dP, dQ, dR, dS, dT, w, dU, dV, dW int32
	x = 0
	bI = m.G1
	if bI == 2 {
		goto l
	}
	c = l0
	n = l1
	az = x
	aA = x
	aB = x
	y = x
m:
	bT = m.G1
	if bT == 2 {
		goto n
	}
	i = x
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	z = az
	d = aA
	f = aB
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	H = z
s:
	b9 = m.G1
	aG = 0
	if base.B2i32(b9 == aG)|base.B2i32(i == aG) != 0 {
		goto t
	}
u:
	ab = H
c:
	cK = m.G1
	if cK != 0 {
		goto v
	}
	j = f + 7
w:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	g = y
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	B = n
A:
	cQ = m.G1
	if B != 0 {
		goto B
	}
	ba = 1
C:
	if ba != 0 {
		goto D
	}
	bg = c
	bh = B
E:
	dq = m.G1
	if dq == 0 {
		goto F
	}
	bp = bg
	bq = bh
	br = j
	bs = d
G:
	R = bp
	k = bq
	E = br
	S = bs
b:
	du = m.G1
	if du == 0 {
		goto H
	}
	bu = R
	bv = S
I:
	as = bu
	F = k
	T = E
	G = bv
d:
	dx = m.G1
	if dx == 0 {
		goto J
	}
	bC = as
	au = F
	av = T
	aw = G
	ax = g
K:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	U = bC
M:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	dI = m.G1
	if dI == 0 {
		goto P
	}
	bD = U
	bE = au
	bF = av
	bG = aw
	bH = ax
Q:
	dJ = m.G1
	if dJ == 0 {
		goto R
	}
	ay = bD
S:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	m.StepsLeft = b
	return
l:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = bN
	n = bS
	az = bO
	aA = bP
	aB = bQ
	y = bR
	goto m
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = v
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	m.StepsLeft = b
	return
n:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	i = bZ
	goto o
p:
	b1 = m.G0
	aC = b1 - 16
	m.G0 = aC
	b2 = *(*int32)(unsafe.Add(a, _consts[75]))
	b3 = *(*int32)(unsafe.Add(a, _consts[13]))
	z = b3
	d = b2
	f = aC
	goto q
r:
	if z != 0 {
		ab = z
		goto c
	}
	b5 = m.G0
	V = 16
	W = b5 - V
	m.G0 = W
	m.StepsLeft = b - 1
	aD = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aE+V)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+32)))
	m.G0 = W + V
	if base.B2i32(b8 == b6) == 0 {
		bC = c
		au = n
		av = z
		aw = d
		ax = y
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	if aF != 0 {
		ab = aF
		goto c
	}
	H = f + 8
	goto s
t:
	A = 0
	ca = m.G1
	if ca == 2 {
		goto W
	}
	J = H
	aH = A
	aI = A
	aJ = A
X:
	cj = m.G1
	if cj == 2 {
		goto Y
	}
	aK = A
Z:
	cq = m.G1
	if cq == 0 {
		goto aa
	}
	aQ = A
	L = aH
	aR = aI
	N = aJ
ab:
	cu = m.G1
	if cu == 0 {
		goto ac
	}
	Z = aR
ad:
	cx = m.G1
	aY = 0
	if base.B2i32(cx == aY)|base.B2i32(aK == aY) != 0 {
		goto ae
	}
e:
	cz = m.G1
	if cz == 0 {
		goto af
	}
f:
	cJ = m.G1
	if cJ == 1 {
		q = c
		r = n
		s = H
		t = d
		u = y
		v = 0
		goto a
	}
	goto u
W:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	cg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cf
	aH = ci
	aI = cg
	aJ = ch
	goto X
ag:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aa
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	goto f
Y:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aK = cp
	goto Z
aa:
	cr = m.G0
	X = cr - 16
	m.G0 = X
	aL = *(*int32)(unsafe.Add(a, _consts[49]))
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	if aM != 0 {
		K = aM
		goto g
	}
	m.StepsLeft = b - 1
	aN = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aN
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if aP == aO {
		K = aO
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	K = cs
g:
	ct = *(*int32)(unsafe.Add(a, uint32(aL+44)))
	aQ = base.B2i32(K != ct)
	L = X
	aR = K
	N = aL
	goto ab
ac:
	if aQ == 0 {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	if aU != 0 {
		Y = aU
		goto h
	}
	m.StepsLeft = b - 1
	aV = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aV
	aW = 0
	aX = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if aX == aW {
		Y = aW
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	Y = cw
h:
	Z = Y
	goto ad
ah:
	aS = N + 48
	cv = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cv + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	goto e
ae:
	aa = 0
	m.StepsLeft = b - 1
	Fn11451(m, Z, N, aa, aa, J)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto ag
	}
	goto e
af:
	m.G0 = L + 16
	goto f
v:
	j = ab
	goto w
x:
	ac = 1
	m.StepsLeft = b - 1
	cM = Fn10598(m, n, ac, j)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == ac {
		q = c
		r = n
		s = j
		t = d
		u = y
		v = ac
		goto a
	}
	g = cM
	goto y
z:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae <= ad {
		ai = ad
		goto i
	}
	if 174 < uint32(c) {
		goto ai
	}
	P = c
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a0 = 2
	a1 = aZ + ae<<(uint(a0)%32)
	a2 = 1
	a3 = ae - a2
	af = P & a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a1+af<<(uint(a0)%32))))
	if P != int32(uint32(a4)>>(uint(a2)%32)) {
		goto ak
	}
	a9 = af
al:
	cP = *(*int32)(unsafe.Add(a, uint32(aZ+a9<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = cP
	ai = 1
i:
	B = ai
	goto A
ai:
	P = int32(uint32(c) >> 4)
	goto aj
ak:
	a5 = af
	ag = 1
	a6 = a4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6&1 == 0 {
		ai = ad
		goto i
	}
	a7 = 1
	ah = (a5 + ag) & a3
	a8 = *(*int32)(unsafe.Add(a, uint32(a1+ah<<2)))
	if P != int32(uint32(a8)>>(uint(a7)%32)) {
		a5 = ah
		ag = ag + a7
		a6 = a8
		goto am
	}
	a9 = ah
	goto al
B:
	ba = cQ
	goto C
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 2) != 0 {
		goto an
	}
	o = B
ao:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
aq:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 3) != 0 {
		goto ar
	}
	ao = c
as:
	dp = m.G1
	if dp == 0 {
		R = ao
		k = o
		E = j
		S = d
		goto b
	}
	bg = ao
	bh = o
	goto E
an:
	bb = 1
	m.StepsLeft = b - 1
	cS = Fn5628(m, bb, 12)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == bb {
		q = c
		r = B
		s = j
		t = d
		u = g
		v = 2
		goto a
	}
	o = cS
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	goto aq
ar:
	cW = m.G1
	if cW == 2 {
		goto at
	}
	ak = d
	C = c
	al = o
au:
	c4 = m.G1
	if c4 == 2 {
		goto av
	}
	bc = 0
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	am = C
ay:
	dc = m.G1
	be = 0
	if base.B2i32(dc == be)|base.B2i32(bc == be) != 0 {
		goto az
	}
aA:
	de = m.G1
	if de == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	do = m.G1
	if do == 1 {
		q = c
		r = o
		s = j
		t = d
		u = g
		v = 3
		goto a
	}
	ao = bf
	goto as
at:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = c1
	C = c2
	al = c3
	goto au
aC:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	bf = 0
	goto j
av:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bc = da
	goto aw
ax:
	if 174 < uint32(C) {
		goto aD
	}
	bd = C
aE:
	am = bd
	goto ay
aD:
	bd = int32(uint32(C) >> 4)
	goto aE
az:
	m.StepsLeft = b - 1
	Fn10004(m, ak, am, al)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aC
	}
	goto aA
aB:
	bf = 1
	goto j
F:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	dr = base.B2i32(e == bi)
	if e == bi {
		R = dr
		k = D
		E = e
		S = d
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bj = 0
	bk = base.B2i32(ds == bj)
	if bk == bj {
		goto aF
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = dt - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		R = ap
		k = D
		E = e
		S = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bl = 0
	bm = base.B2i32(aq == bl)
	if bm == bl {
		goto aG
	}
	bn = aq
	bo = bm
aH:
	m.StepsLeft = b - 1
	Fn5814(m, e, 40)
	a = m.M
	b = m.StepsLeft
	bp = bn
	bq = D
	br = e
	bs = bo
	goto G
aF:
	as = bk
	F = D
	T = e
	G = 1
	goto d
aG:
	ar = aq
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	m.StepsLeft = b - 1
	Fn5814(m, ar, 16)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		ar = Q
		goto aI
	}
	bn = Q
	bo = Q
	goto aH
H:
	bt = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if p == dv {
		as = p
		F = k
		T = E
		G = bt
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dw + 1
	bu = p
	bv = bt
	goto I
J:
	bw = 8
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g+bw))))
	*(*uint8)(unsafe.Add(a, uint32(F+bw))) = uint8(dy)
	bx = *(*int32)(unsafe.Add(a, _consts[13]))
	if bx == 0 {
		goto aJ
	}
	bB = bx
aK:
	if G != 0 {
		bD = bB
		bE = F
		bF = T
		bG = G
		bH = g
		goto Q
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return
aJ:
	by = f + 8
	h = *(*int32)(unsafe.Add(a, _consts[49]))
	dz = *(*int32)(unsafe.Add(a, uint32(h+184)))
	bz = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if dz != bz {
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h+188)))
	dB = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if dA != dB {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10066(m, h, bz)
	a = m.M
	b = m.StepsLeft
k:
	at = h + 48
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	bA = dC - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bA
	*(*int32)(unsafe.Add(a, uint32(by))) = bA
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if dD == 0 {
		goto aL
	}
aM:
	bB = by
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, h+40)
	a = m.M
	b = m.StepsLeft
	goto aM
L:
	dF = *(*int32)(unsafe.Add(a, _consts[76]))
	U = dF
	goto M
N:
	m.StepsLeft = b - 1
	Fn5050(m, U, 25193047, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		q = U
		r = au
		s = av
		t = aw
		u = ax
		v = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dK = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = dK
	goto S
T:
	m.StepsLeft = b - 1
	Fn5050(m, ay, 25219288, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		q = ay
		r = bE
		s = bF
		t = bG
		u = bH
		v = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10649(m *base.Module, l0 int32, l1 int32) {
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
	aC = *(*int32)(unsafe.Add(a, _consts[13]))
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
	b1 = Fn5596(m, V)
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
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	aI = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	U = Fn11107(m)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	b8 = Fn5789(m, 98328)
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
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77]))) = 0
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
	ct = Fn12372(m, K)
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
	Fn11458(m, w, ab, ac)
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
	dl = *(*int32)(unsafe.Add(a, _consts[78]))
	P = dl
	ag = bf
	goto C
D:
	m.StepsLeft = b - 1
	dn = Fn9400(m, P, f, O)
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
	du = *(*int32)(unsafe.Add(a, _consts[49]))
	if du != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn12707(m, p)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = ak + 16
	dz = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[13]))
	if bm == 0 {
		goto aA
	}
	x = bm
aB:
	if x == 0 {
		Q = x
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, _consts[39]))
	if dw != 0 {
		Q = x
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn5714(m, dx, p)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	dy = Fn5596(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5714(m, dy, p)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	m.StepsLeft = b - 1
	al = Fn11107(m)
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
	bo = *(*int32)(unsafe.Add(a, _consts[13]))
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
	dD = Fn5596(m, aq)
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
	ap = Fn11107(m)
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
	dC = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn12373(m, at, by)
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
func Fn10719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bb, bc, bd, be, bf, k, bg, bh, bi, bj, bk, bl, bm, z, h int32
	var av, ab, aw, ac, x, bn, bo, bp, bq, br, bs, bt, i, bu, bv, ax int32
	var bw, A, e, bx, ay, by, az, bz, bA, ad, bB, B, bC, aA, bD, aB int32
	var C, ae, bE, af, bF, bG, G, bH, H, bI, aC, ag, ah, I, aD, aE int32
	var aF, aG, g, f, ai, aH, c, aI, bJ, bK, bL, d, y, bM, l, aj int32
	var J, n, bN, aJ, bO, bP, bQ, bR, K, bS, L, bT, D, bU, bV, bW int32
	var bX, bY, N, bZ, b0, b1, b2, O, aK, aL, aM, b3, b4, b5, b6, b7 int32
	var b8, b9, aN, ca, cb, ak, aO, aP, aQ, aR, aS, cc, P, cd, aT, Q int32
	var aU, R, ce, aV, cf, aW, aX, aY, aZ, a0, cg, al, am, ch, a1, an int32
	var ci, cj, ck, cl, cm, cn, co, cp, S, cq, cr, cs, ct, a2, cu, T int32
	var cv, a3, cw, cx, cy, j, cz, a4, cA, cB, ao, cC, a5, cD, U, cE int32
	var cF, cG, cH, a6, E, ap, cI, a7, a8, a9, aq, ar, as, at, V, au int32
	var cJ, F, W, X, Y, Z, aa, cK, cL, cM, o, p, q, r, s, t int32
	var u, cN, cO, cP, cQ, cR, cS, v, cT, cU, cV int32
	var ba int64
	w = 0
	bb = m.G1
	if bb == 2 {
		goto i
	}
	z = l0
	h = l1
	av = w
	ab = w
	aw = w
	ac = w
	x = w
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	i = w
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	A = av
	e = aw
n:
	bx = m.G1
	if A != 0 {
		goto o
	}
	ay = 1
p:
	if ay != 0 {
		goto q
	}
	B = A
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	C = ab
	ae = ac
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	G = ae
v:
	bH = m.G1
	if bH != 0 {
		goto w
	}
	H = base.B2i32(G&-3 == 0)
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	aE = H
	aF = B
	aG = C
	g = G
	f = x
z:
	ai = aE
	aH = h
	c = aF
	aI = aG
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	d = aH
	y = aI
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	J = ai
	n = y
E:
	bN = m.G1
	if n != 0 {
		goto F
	}
	aJ = 1
G:
	if aJ != 0 {
		goto H
	}
I:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
	K = J
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	L = K
M:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	a2 = L
P:
	cu = m.G1
	if cu != 0 {
		goto Q
	}
	T = e + 16
R:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
T:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	U = T
V:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	cG = m.G1
	if cG == 0 {
		goto Y
	}
	a6 = U
Z:
	E = a6
	ap = n
aa:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	a8 = d
	a9 = c
ac:
	aq = E
	ar = a8
	as = a9
	at = ap
	V = g
	au = f
c:
	cJ = m.G1
	if cJ == 0 {
		goto ad
	}
	F = aq
	W = ar
	X = as
	Y = at
	Z = V
	aa = au
b:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
af:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = bg
	h = bm
	av = bh
	ab = bi
	aw = bj
	ac = bk
	x = bl
	goto j
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = u
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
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
	i = bt
	goto l
m:
	bv = m.G0
	ax = bv - 32
	m.G0 = ax
	bw = *(*int32)(unsafe.Add(a, _consts[79]))
	A = bw
	e = ax
	goto n
o:
	ay = bx
	goto p
q:
	by = m.G1
	az = 0
	if base.B2i32(by == az)|base.B2i32(i == az) != 0 {
		goto ah
	}
	ad = A
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
ak:
	B = ad
	goto r
ah:
	m.StepsLeft = b - 1
	bz = Fn9960(m, 25264202, 7)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		o = z
		p = h
		q = A
		r = ab
		s = ac
		t = x
		u = 0
		goto a
	}
	ad = bz
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[79])) = ad
	goto ak
s:
	aA = h + 20
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	C = aA
	ae = aB
	goto t
u:
	af = 1
	m.StepsLeft = b - 1
	bF = Fn10848(m, z, B, af, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == af {
		o = z
		p = h
		q = B
		r = C
		s = ae
		t = x
		u = af
		goto a
	}
	G = bF
	goto v
w:
	H = z
	goto x
y:
	if H != 0 {
		aq = H
		ar = h
		as = B
		at = C
		V = G
		au = x
		goto c
	}
	aC = 6
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = ag + 16
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	aD = base.B2i32(I == ah)
	if I == ah {
		aq = ag
		ar = h
		as = I
		at = aD
		V = aC
		au = x
		goto c
	}
	aE = ag
	aF = I
	aG = aD
	g = aC
	f = h + 20
	goto z
B:
	bK = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	d = bL
	y = base.B2i32(bK == 10)
	goto C
D:
	if y != 0 {
		E = ai
		ap = y
		goto aa
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l == 0 {
		F = l
		W = d
		X = c
		Y = y
		Z = g
		aa = f
		goto b
	}
	if l&3 != 0 {
		F = l
		W = d
		X = c
		Y = y
		Z = g
		aa = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj&2048 != 0 {
		F = l
		W = d
		X = c
		Y = aj
		Z = g
		aa = f
		goto b
	}
	J = l
	n = base.B2i32(aj&16415 != 16389)
	goto E
F:
	aJ = bN
	goto G
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 2) != 0 {
		goto al
	}
am:
	goto I
al:
	m.StepsLeft = b - 1
	Fn9531(m, J)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		o = J
		p = d
		q = c
		r = n
		s = g
		t = f
		u = 2
		goto a
	}
	goto am
J:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ba
	bR = *(*int32)(unsafe.Add(a, _consts[13]))
	K = bR
	goto K
L:
	if K != 0 {
		a2 = K
		goto P
	}
	L = e + 12
	goto M
N:
	D = 0
	bU = m.G1
	if bU == 2 {
		goto an
	}
	O = L
	aK = D
	aL = D
	aM = D
ao:
	b3 = m.G1
	if b3 == 2 {
		goto ap
	}
	aN = D
aq:
	ca = m.G1
	if ca == 0 {
		goto ar
	}
	aT = D
	Q = aK
	aU = aL
	R = aM
as:
	ce = m.G1
	if ce == 0 {
		goto at
	}
	am = aU
au:
	ch = m.G1
	a1 = 0
	if base.B2i32(ch == a1)|base.B2i32(aN == a1) != 0 {
		goto av
	}
d:
	cj = m.G1
	if cj == 0 {
		goto aw
	}
e:
	ct = m.G1
	if ct == 1 {
		o = L
		p = d
		q = c
		r = n
		s = g
		t = f
		u = 3
		goto a
	}
	goto O
an:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bZ
	aK = b2
	aL = b0
	aM = b1
	goto ao
ax:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = an
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	goto e
ap:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aN = b9
	goto aq
ar:
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	aO = *(*int32)(unsafe.Add(a, _consts[49]))
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	if aP != 0 {
		P = aP
		goto f
	}
	m.StepsLeft = b - 1
	aQ = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if aS == aR {
		P = aR
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	P = cc
f:
	cd = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	aT = base.B2i32(P != cd)
	Q = ak
	aU = P
	R = aO
	goto as
at:
	if aT == 0 {
		goto ay
	}
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	if aX != 0 {
		al = aX
		goto g
	}
	m.StepsLeft = b - 1
	aY = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if a0 == aZ {
		al = aZ
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	al = cg
g:
	am = al
	goto au
ay:
	aV = R + 48
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cf + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	goto d
av:
	an = 0
	m.StepsLeft = b - 1
	Fn11451(m, am, R, an, an, O)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ax
	}
	goto d
aw:
	m.G0 = Q + 16
	goto e
Q:
	T = a2
	goto R
S:
	a3 = 1
	m.StepsLeft = b - 1
	Fn10709(m, c, a3, T)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == a3 {
		o = T
		p = d
		q = c
		r = n
		s = g
		t = f
		u = 4
		goto a
	}
	goto T
U:
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	if cy == 0 {
		goto az
	}
aA:
	U = e + 16
	goto V
az:
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	cz = *(*int32)(unsafe.Add(a, uint32(j+184)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if cz != a4 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j+188)))
	cB = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if cA != cB {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10066(m, j, a4)
	a = m.M
	b = m.StepsLeft
h:
	ao = j + 48
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	a5 = cC - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a5
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cD == 0 {
		goto aB
	}
aC:
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto aC
W:
	m.StepsLeft = b - 1
	Fn10710(m, U)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		o = U
		p = d
		q = c
		r = n
		s = g
		t = f
		u = 5
		goto a
	}
	goto X
Y:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = cH
	goto Z
ab:
	a7 = base.B2i32(d != E+16)
	if d != E+16 {
		ai = E
		aH = a7
		c = d
		aI = ap
		goto A
	}
	a8 = a7
	a9 = d
	goto ac
ad:
	m.G0 = e + 32
	m.StepsLeft = b
	return V
ae:
	m.StepsLeft = b - 1
	Fn5194(m, F)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		o = F
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10773(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, aH, aI, j, b int32
	var Z, aa, r, n, g, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, ab int32
	var aS, O, d, aT, ac, P, aU, ad, Q, aV, aW, aX, aY, aZ, ae, a0 int32
	var a1, af, ag, a2, a3, a4, a5, a6, a7, a8, ah, a9, ba, ai, bb, s int32
	var t, bc, bd, aj, u, be, ak, bf, bg, al, R, bh, bi, bj, bk, bl int32
	var bm, bn, am, bo, bp, bq, an, br, e, bs, bt, bu, bv, ao, k, v int32
	var bw, S, bx, w, p, q, by, bz, ap, bA, x, bB, bC, aq, l, y int32
	var z, A, ar, bD, as, B, C, D, E, bE, at, F, bF, bG, bH, au int32
	var T, av, bI, G, bJ, aw, bK, U, V, bL, bM, bN, W, bO, X, bP int32
	var Y, bQ, bR, bS, bT, H, I, J, K, L, N, bU, bV, bW, bX, bY int32
	var bZ, h, b0, b1, b2 int32
	i = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	j = l0
	b = l1
	Z = i
	aa = i
	r = i
	n = i
	g = i
l:
	aJ = m.G1
	if aJ == 2 {
		goto m
	}
	o = i
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	O = Z
	d = aa
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	P = O
r:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(o == ad) != 0 {
		goto s
	}
	e = r
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	k = P
	v = n
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	w = e
	p = v
	q = g
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	x = w
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	aq = k
B:
	l = aq
	y = x
	z = p
	A = q
c:
	if l != 0 {
		goto C
	}
	ar = b + 16
D:
	bD = m.G1
	if bD != 0 {
		goto E
	}
	as = ar
F:
	B = y
	C = z
	D = A
	E = as
d:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	F = E
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
	V = F
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	W = V
L:
	bO = m.G1
	if bO == 0 {
		goto M
	}
N:
	X = W
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	Y = j
Q:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 3) != 0 {
		goto R
	}
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
e:
	bT = m.G1
	if bT == 0 {
		goto U
	}
V:
	m.StepsLeft = c
	return
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aC
	b = aI
	Z = aD
	aa = aE
	r = aF
	n = aG
	g = aH
	goto l
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 28
	m.StepsLeft = c
	return
m:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto n
o:
	aR = m.G0
	ab = aR - 16
	m.G0 = ab
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	O = base.B2i32(aS&1 == 0)
	d = ab
	goto p
q:
	if O == 0 {
		goto W
	}
X:
	B = r
	C = n
	D = g
	E = b + 16
	goto d
Y:
	P = ac
	goto r
W:
	ac = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if ac != 0 {
		goto Y
	}
	goto X
s:
	Q = 0
	aV = m.G1
	if aV == 2 {
		goto Z
	}
	af = Q
	ag = Q
aa:
	a2 = m.G1
	if a2 == 2 {
		goto ab
	}
	ah = Q
ac:
	a9 = m.G1
	if a9 == 0 {
		goto ad
	}
	s = af
	t = ag
ae:
	bc = m.G1
	if bc == 0 {
		goto af
	}
	u = s
ag:
	be = m.G1
	ak = 0
	if base.B2i32(be == ak)|base.B2i32(ah == ak) != 0 {
		goto ah
	}
	al = u
ai:
	R = al
f:
	bh = m.G1
	if bh == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G1
	if br == 1 {
		H = j
		I = P
		J = r
		K = n
		L = g
		N = 0
		goto a
	}
	e = an
	goto t
Z:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = a0
	ag = a1
	goto aa
ak:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	an = 0
	goto g
ab:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ah = a8
	goto ac
ad:
	ba = m.G0
	ai = ba - 16
	m.G0 = ai
	bb = *(*int32)(unsafe.Add(a, _consts[80]))
	s = bb
	t = ai
	goto ae
af:
	if s == 0 {
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, _consts[81]))
	if bd == 0 {
		R = s
		goto f
	}
	m.StepsLeft = c - 1
	aj = Fn11107(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aj
	u = aj
	goto ag
al:
	R = 28490624
	goto f
ah:
	m.StepsLeft = c - 1
	bf = Fn11161(m, u)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ak
	}
	al = bf
	goto ai
aj:
	m.G0 = t + 16
	an = R
	goto g
u:
	if e == 0 {
		goto h
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if bt != 0 {
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if bu == 0 {
		B = e
		C = n
		D = g
		E = b + 16
		goto d
	}
h:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ao = 0
	k = ao
	v = base.B2i32(bv&1 == ao)
	goto v
w:
	if v != 0 {
		l = k
		y = e
		z = v
		A = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if S == 0 {
		l = k
		y = e
		z = S
		A = g
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bx
	p = S
	q = d + 4
	goto x
y:
	m.StepsLeft = c - 1
	bz = Fn9397(m, p, w, q)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bA = m.G1
	if bA == ap {
		H = j
		I = k
		J = w
		K = p
		L = q
		N = ap
		goto a
	}
	x = bz
	goto z
A:
	if x == 0 {
		l = k
		y = x
		z = p
		A = q
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = bC
	goto B
C:
	ar = l
	goto D
E:
	as = l
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	F = at
	goto H
I:
	if F != 0 {
		X = F
		goto O
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if bG != 1 {
		goto i
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bH&1 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if au != 0 {
		U = au
		goto j
	}
i:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T&31 != 26 {
		goto b
	}
	if T&127002 == 53274 {
		goto b
	}
	if T&131072 != 0 {
		goto am
	}
	av = 1610612736
an:
	G = av
ao:
	if G&67108864 != 0 {
		U = G
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[83]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+G&524287*20+16))))
	bK = base.B2i32(aw == 0)
	if aw == 0 {
		goto e
	}
	U = bK
j:
	V = U
	goto J
b:
	bI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	G = bI
	goto ao
am:
	av = 1879048193
	goto an
K:
	m.StepsLeft = c - 1
	bM = Fn10644(m, b)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		H = j
		I = V
		J = B
		K = C
		L = D
		N = 2
		goto a
	}
	W = bM
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	Y = d + 4
	goto Q
R:
	m.StepsLeft = c - 1
	Fn10667(m, X, 4971, Y, 0)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		H = Y
		I = X
		J = B
		K = C
		L = D
		N = 3
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	goto e
U:
	m.G0 = d + 16
	goto V
}
func Fn10852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX, aY, aZ, a0, e, z int32
	var d, ai, aj, P, A, a1, a2, a3, a4, a5, a6, a7, h, a8, ak, a9 int32
	var x, B, ba, C, al, y, D, Q, bb, am, an, bc, bd, k, be, E int32
	var bf, R, S, bg, ao, bh, T, bi, bj, F, U, V, bk, bl, ap, bm int32
	var aq, ar, as, at, G, H, l, n, bn, bo, bp, bq, br, bs, W, bt int32
	var bu, bv, X, Y, Z, bw, bx, by, bz, bA, bB, bC, au, bD, I, bE int32
	var av, bF, bG, aw, bH, bI, bJ, bK, bL, bM, bN, aa, bO, bP, bQ, ax int32
	var bR, c, bS, bT, ab, bU, bV, bW, bX, i, ac, o, ay, bY, az, aA int32
	var bZ, J, ad, K, b0, aB, b1, aC, b2, b3, f, b4, b5, aD, b6, aE int32
	var ae, b7, af, b8, b9, ca, cb, cc, aF, cd, ce, aG, aH, cf, cg, ch int32
	var ci, cj, ck, cl, aI, cm, cn, aJ, co, L, N, cp, cq, aK, O, cr int32
	var aL, cs, ct, aM, ag, cu, cv, cw, cx, cy, cz, cA, aN, cB, cC, cD int32
	var aO, cE, ah, cF, cG, cH, cI, p, q, r, s, t, u, v, cJ, cK int32
	var cL, cM, cN, cO, j, cP, cQ, cR int32
	_ = b5
	w = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	e = l0
	z = l1
	d = l2
	ai = w
	aj = w
	P = w
	A = w
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	h = w
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	x = ai
	B = aj
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	y = x
	D = B
	Q = P
n:
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(h == am) != 0 {
		goto o
	}
	k = Q
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	E = D
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	S = E
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	T = S
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	F = y
	U = T
	V = k
c:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	ar = U
	as = V
	at = A
y:
	G = F
	H = ar
	l = as
	n = at
z:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	c = d
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	J = e
	ad = G
	K = H
D:
	b0 = m.G1
	if J != 0 {
		goto E
	}
	aB = 1
F:
	if aB != 0 {
		goto G
	}
H:
	cI = m.G1
	if cI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 28
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aU
	z = a0
	d = aV
	ai = aW
	aj = aX
	P = aY
	A = aZ
	goto h
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = v
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto j
k:
	ak = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	x = ak
	B = base.B2i32(a9&15 != 11)
	goto l
m:
	if B != 0 {
		F = x
		U = B
		V = P
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(x+8)))
	al = base.B2i32(C == 0)
	if C == 0 {
		F = x
		U = C
		V = al
		goto c
	}
	y = 0
	D = C
	Q = al
	goto n
o:
	an = 0
	m.StepsLeft = b - 1
	bc = Fn10912(m, D, an)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		p = e
		q = d
		r = y
		s = D
		t = Q
		u = A
		v = an
		goto a
	}
	k = bc
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = d
	E = base.B2i32(d == 0)
	goto r
s:
	if E != 0 {
		T = E
		goto b
	}
	R = d & 3
	if R != 0 {
		T = R
		goto b
	}
	S = R
	goto t
u:
	m.StepsLeft = b - 1
	Fn5620(m, k, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bh = m.G1
	if bh == ao {
		p = e
		q = d
		r = y
		s = S
		t = k
		u = A
		v = ao
		goto a
	}
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	G = y
	H = bj
	l = k
	n = 1
	goto z
x:
	bl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ap = F + 4
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm + 1
	aq = 0
	ar = bl
	as = aq
	at = aq
	goto y
A:
	bo = m.G1
	if bo == 2 {
		goto J
	}
	X = 6
	Y = d
	Z = 20
K:
	bw = m.G1
	if bw == 2 {
		goto L
	}
	au = 0
M:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	I = X
O:
	bE = m.G1
	av = 0
	if base.B2i32(bE == av)|base.B2i32(au == av) != 0 {
		goto P
	}
	aw = I
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		p = e
		q = d
		r = G
		s = H
		t = l
		u = n
		v = 2
		goto a
	}
	c = ax
	goto B
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	bu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = bt
	Y = bu
	Z = bv
	goto K
S:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	ax = 0
	goto d
L:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	au = bC
	goto M
N:
	I = X<<12 | 256 | 26
	goto O
P:
	m.StepsLeft = b - 1
	bF = Fn5616(m, Y, I, Z)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto S
	}
	aw = bF
	goto Q
R:
	ax = aw
	goto d
C:
	bT = m.G0
	ab = bT - 16
	m.G0 = ab
	bU = *(*int32)(unsafe.Add(a, _consts[13]))
	if bU == 0 {
		goto T
	}
U:
	m.G0 = ab + 16
	*(*int32)(unsafe.Add(a, uint32(c+16))) = H
	*(*int32)(unsafe.Add(a, uint32(c+12))) = z
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	i = bW
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = bX&3932160 | i&-3932161
	if ac != i {
		goto W
	}
	az = i
	aA = ac
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ | 2097152
	J = base.B2i32(n == 0)
	ad = az
	K = aA
	goto D
T:
	m.StepsLeft = b - 1
	bV = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bV
	goto U
W:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == i {
		goto Y
	}
	ay = o
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	bY = base.B2i32(o != i)
	if o != i {
		i = o
		goto V
	}
	az = o
	aA = bY
	goto X
Y:
	ay = ac
	goto Z
E:
	aB = b0
	goto F
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
	f = ad
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	ae = J
ad:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
	ah = ae
af:
	cF = m.G1
	if cF == 0 {
		goto ag
	}
ah:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
aj:
	goto H
aa:
	aC = 1
	m.StepsLeft = b - 1
	b2 = Fn5628(m, aC, 48)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == aC {
		p = J
		q = c
		r = ad
		s = K
		t = l
		u = n
		v = 3
		goto a
	}
	f = b2
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	b5 = 28473004
	aD = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aD
	*(*int32)(unsafe.Add(a, _consts[84])) = aD + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aE = b6&240 | 11
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aE)
	ae = aE
	goto ad
ae:
	af = 0
	b8 = m.G1
	if b8 == 2 {
		goto ak
	}
	aG = af
	aH = af
al:
	cf = m.G1
	if cf == 2 {
		goto am
	}
	aI = af
an:
	cm = m.G1
	if cm == 0 {
		goto ao
	}
	L = aG
	N = aH
ap:
	cp = m.G1
	if cp == 0 {
		goto aq
	}
	O = L
ar:
	cr = m.G1
	aL = 0
	if base.B2i32(cr == aL)|base.B2i32(aI == aL) != 0 {
		goto as
	}
	aM = O
at:
	ag = aM
e:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cE = m.G1
	if cE == 1 {
		p = ae
		q = c
		r = f
		s = K
		t = l
		u = n
		v = 4
		goto a
	}
	ah = aO
	goto af
ak:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = cd
	aH = ce
	goto al
av:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = O
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = N
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aO = 0
	goto f
am:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aI = cl
	goto an
ao:
	cn = m.G0
	aJ = cn - 16
	m.G0 = aJ
	co = *(*int32)(unsafe.Add(a, _consts[80]))
	L = co
	N = aJ
	goto ap
aq:
	if L == 0 {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, _consts[81]))
	if cq == 0 {
		ag = L
		goto e
	}
	m.StepsLeft = b - 1
	aK = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	O = aK
	goto ar
aw:
	ag = 28490624
	goto e
as:
	m.StepsLeft = b - 1
	cs = Fn11161(m, O)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto av
	}
	aM = cs
	goto at
au:
	m.G0 = N + 16
	aO = ag
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ah
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn10853(m, c, f, l)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		p = ah
		q = c
		r = f
		s = K
		t = l
		u = n
		v = 5
		goto a
	}
	goto aj
I:
	m.StepsLeft = b
	return c
}
func Fn11037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bb = Fn4009(m, f, al, d)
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
	Fn10574(m, c)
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
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bp = Fn11035(m, D, x, y, d, C, ar, E)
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
	Fn5050(m, T, 25349995, U)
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
	b4 = Fn10881(m, x, y, ac, J, aJ)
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
func Fn11146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, _consts[85]))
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
	bl = Fn12691(m, j)
	a = m.M
	b = m.StepsLeft
	k = as
	L = bl
	goto ao
ap:
	m.StepsLeft = b - 1
	bn = Fn9509(m, j, L)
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
	br = Fn7627(m, O, q, J)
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
	P = *(*int32)(unsafe.Add(a, _consts[87]))
	if P != 0 {
		c = P
		goto a
	}
	Q = P
	goto t
u:
	m.StepsLeft = b - 1
	bH = Fn9960(m, 25245318, 5)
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
	*(*int32)(unsafe.Add(a, _consts[87])) = s
	c = s
	goto a
y:
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	if R != 0 {
		c = R
		goto a
	}
	S = R
	goto z
A:
	m.StepsLeft = b - 1
	bM = Fn9960(m, 25226770, 4)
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
	*(*int32)(unsafe.Add(a, _consts[88])) = t
	c = t
	goto a
E:
	T = *(*int32)(unsafe.Add(a, _consts[89]))
	if T != 0 {
		c = T
		goto a
	}
	U = T
	goto F
G:
	m.StepsLeft = b - 1
	bR = Fn9960(m, 25167113, 5)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = u
	c = u
	goto a
K:
	V = *(*int32)(unsafe.Add(a, _consts[90]))
	if V != 0 {
		c = V
		goto a
	}
	W = V
	goto L
M:
	aC = 4
	m.StepsLeft = b - 1
	bW = Fn9960(m, 25174315, aC)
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
	*(*int32)(unsafe.Add(a, _consts[90])) = v
	c = v
	goto a
Q:
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	if X != 0 {
		c = X
		goto a
	}
	Y = X
	goto R
S:
	m.StepsLeft = b - 1
	b1 = Fn9960(m, 25227164, 6)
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
	*(*int32)(unsafe.Add(a, _consts[86])) = w
	c = w
	goto a
W:
	Z = *(*int32)(unsafe.Add(a, _consts[91]))
	if Z != 0 {
		c = Z
		goto a
	}
	aa = Z
	goto X
Y:
	m.StepsLeft = b - 1
	b6 = Fn9960(m, 25227721, 8)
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
	*(*int32)(unsafe.Add(a, _consts[91])) = ab
	goto ab
ac:
	ca = m.G1
	if ca == 2 {
		goto aw
	}
	x = d
	y = 25256707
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
	cq = Fn9961(m, y)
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
	Fn10672(m, x)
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
	cv = Fn10676(m, x, A, ad)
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
	cJ = Fn9968(m, c)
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
	C = 25227730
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
	c1 = Fn9961(m, C)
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
	Fn10672(m, B)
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
	c6 = Fn10676(m, B, E, aj)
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
func Fn11176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ac, ad, ae, af, ag, z, ah, ai, aj, d, c, O, ak, al, am int32
	var an, ao, ap, aq, e, ar, as, h, at, au, k, av, P, aw, ax, ay int32
	var i, az, Q, aA, aB, R, aC, aD, l, aE, aF, aG, aH, aI, aJ, S int32
	var aK, aL, A, B, aM, aN, aO, aP, aQ, aR, aS, aT, T, aU, aV, aW int32
	var aX, aY, aZ, a0, U, a1, a2, a3, a4, C, a5, a6, n, a7, a8, a9 int32
	var ba, o, bb, bc, bd, be, p, bf, bg, bh, bi, q, bj, bk, bl, bm int32
	var r, bn, bo, bp, bq, s, br, bs, bt, bu, t, bv, bw, bx, by, u int32
	var bz, bA, bB, bC, v, bD, bE, bF, bG, w, bH, bI, bJ, D, bK, bL int32
	var bM, bN, bO, E, bP, bQ, bR, F, V, W, bS, bT, bU, bV, bW, bX int32
	var bY, X, bZ, x, G, b0, Y, Z, y, j, aa, b1, b2, H, b3, b4 int32
	var I, b5, ab, b6, b7, J, b8, b9, ca, cb, cc, cd, ce, K, cf, cg int32
	var ch, ci, f, g, cj, ck, cl, cm, cn, co, L, cp, cq, cr int32
	N = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	d = l0
	c = l1
	O = N
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	e = N
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	h = O
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	k = h
m:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(e == P) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	i = k
q:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	aB = m.G1
	if aB == 0 {
		C = i
		goto c
	}
	R = i
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	l = R
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	C = l
c:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	n = C
z:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	o = n
D:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	p = o
H:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	q = p
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	r = q
P:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
R:
	bp = m.G1
	if bp == 0 {
		goto S
	}
	s = r
T:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
V:
	bt = m.G1
	if bt == 0 {
		goto W
	}
	t = s
X:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 9) != 0 {
		goto Y
	}
Z:
	bx = m.G1
	if bx == 0 {
		goto aa
	}
	u = t
ab:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
ad:
	bB = m.G1
	if bB == 0 {
		goto ae
	}
	v = u
af:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 11) != 0 {
		goto ag
	}
ah:
	bF = m.G1
	if bF == 0 {
		goto ai
	}
	w = v
aj:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 12) != 0 {
		goto ak
	}
al:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 13) != 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d = ah
	c = ai
	O = aj
	goto g
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = g
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	m.StepsLeft = b
	return
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto i
j:
	as = *(*int32)(unsafe.Add(a, uint32(c+236)))
	h = as - 1
	goto k
l:
	switch h {
	case 0, 1:
	case 2:
		R = h
		goto t
	default:
		C = h
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+224)))
	k = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn5685(m, d, k)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		f = k
		g = 0
		goto a
	}
	goto o
p:
	ay = *(*int32)(unsafe.Add(a, uint32(c+228)))
	i = ay
	goto q
r:
	m.StepsLeft = b - 1
	Fn5685(m, d, i)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aA = m.G1
	if aA == Q {
		f = i
		g = Q
		goto a
	}
	goto s
u:
	aD = *(*int32)(unsafe.Add(a, uint32(c+228)))
	l = aD
	goto v
w:
	aF = m.G1
	if aF == 2 {
		goto ao
	}
	A = d
	B = l
ap:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto aq
	}
	T = 0
ar:
	if base.B2i32(aM == 0)|base.B2i32(T == 0) != 0 {
		goto as
	}
d:
	a4 = m.G1
	if a4 == 1 {
		f = l
		g = 2
		goto a
	}
	goto x
ao:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	aL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	A = aK
	B = aL
	goto ap
at:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(U))) = A
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = B
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	goto d
aq:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	T = aT
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5687(m, A, B)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto at
	}
	goto d
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	n = a6
	goto z
A:
	m.StepsLeft = b - 1
	Fn5685(m, d, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		f = n
		g = 3
		goto a
	}
	goto B
C:
	ba = *(*int32)(unsafe.Add(a, uint32(c+176)))
	o = ba
	goto D
E:
	m.StepsLeft = b - 1
	Fn5685(m, d, o)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		f = o
		g = 4
		goto a
	}
	goto F
G:
	be = *(*int32)(unsafe.Add(a, uint32(c+180)))
	p = be
	goto H
I:
	m.StepsLeft = b - 1
	Fn5685(m, d, p)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		f = p
		g = 5
		goto a
	}
	goto J
K:
	bi = *(*int32)(unsafe.Add(a, uint32(c+184)))
	q = bi
	goto L
M:
	m.StepsLeft = b - 1
	Fn5685(m, d, q)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = q
		g = 6
		goto a
	}
	goto N
O:
	bm = *(*int32)(unsafe.Add(a, uint32(c+152)))
	r = bm
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5685(m, d, r)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		f = r
		g = 7
		goto a
	}
	goto R
S:
	bq = *(*int32)(unsafe.Add(a, uint32(c+156)))
	s = bq
	goto T
U:
	m.StepsLeft = b - 1
	Fn5685(m, d, s)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		f = s
		g = 8
		goto a
	}
	goto V
W:
	bu = *(*int32)(unsafe.Add(a, uint32(c+144)))
	t = bu
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5685(m, d, t)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		f = t
		g = 9
		goto a
	}
	goto Z
aa:
	by = *(*int32)(unsafe.Add(a, uint32(c+204)))
	u = by
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5685(m, d, u)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		f = u
		g = 10
		goto a
	}
	goto ad
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(c+252)))
	v = bC
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5685(m, d, v)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = v
		g = 11
		goto a
	}
	goto ah
ai:
	bG = *(*int32)(unsafe.Add(a, uint32(c+244)))
	w = bG
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5685(m, d, w)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		f = w
		g = 12
		goto a
	}
	goto al
am:
	D = 0
	bK = m.G1
	if bK == 2 {
		goto au
	}
	F = c
	V = D
	W = D
av:
	bS = m.G1
	if bS == 2 {
		goto aw
	}
	X = D
ax:
	bZ = m.G1
	if bZ == 0 {
		goto ay
	}
	Y = F
	Z = V
	y = W
az:
	j = Y
	aa = Z
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto aB
	}
	H = aa
aC:
	b3 = m.G1
	if b3 == 0 {
		goto aD
	}
	I = H
aE:
	b5 = m.G1
	ab = 0
	if base.B2i32(b5 == ab)|base.B2i32(X == ab) != 0 {
		goto aF
	}
e:
	b7 = m.G1
	if b7 == 0 {
		goto aG
	}
b:
	ci = m.G1
	if ci == 1 {
		f = w
		g = 13
		goto a
	}
	goto an
au:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = bP
	V = bQ
	W = bR
	goto av
aH:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(K))) = j
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto b
aw:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	X = bY
	goto ax
ay:
	x = F + 212
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	b0 = base.B2i32(G == x)
	if G == x {
		goto b
	}
	Y = G
	Z = b0
	y = x
	goto az
aB:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	H = base.B2i32(b2&1 == 0)
	goto aC
aD:
	if H != 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	I = b4
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5683(m, I)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aH
	}
	goto e
aG:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = base.B2i32(y != J)
	if y != J {
		j = J
		aa = b8
		goto aA
	}
	goto b
	goto b
}
func Fn11227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, ao, I, s int32
	var d, P, Q, R, g, ap, aq, ar, as, at, au, av, h, aw, ax, i int32
	var S, T, U, V, W, ay, J, X, k, t, b, u, az, K, L, aA int32
	var aB, aC, y, e, aD, Y, N, aE, Z, aF, aG, aH, z, aI, aJ, aa int32
	var aK, A, aL, l, aM, aN, v, aO, aP, B, aQ, aR, aS, w, aT, ab int32
	var aU, aV, C, aW, aX, aY, D, aZ, E, a0, a1, a2, ac, x, a3, F int32
	var G, H, a4, a5, a6, n, o, p, q, a7, a8, a9, ba, bb, bc, j int32
	var bd, be, bf int32
	var O, bg, bh, bi int64
	r = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	I = l0
	s = l1
	d = l2
	P = r
	Q = r
	R = r
	g = r
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	h = r
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	k = I
	t = P
	b = Q
	u = R
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	y = t
	e = u
l:
	aD = m.G1
	if y != 0 {
		goto m
	}
	Y = 1
n:
	N = 0
	aE = m.G1
	if base.B2i32(aE == N)|base.B2i32(h == N) != 0 {
		goto o
	}
	Z = N
p:
	if Z != 0 {
		goto q
	}
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	z = y
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	A = z
v:
	aL = m.G1
	if aL != 0 {
		goto w
	}
	l = base.B2i32(A != 10)
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	v = A
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	B = v
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	w = B
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	ab = w
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	C = ab
H:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	D = C
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)&base.B2i32(D != 10) != 0 {
		x = D
		goto b
	}
	E = D
d:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	ac = E
L:
	x = ac
b:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	F = x
	G = e
	H = l
c:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
O:
	a6 = m.G1
	if a6 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	an = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = ai
	s = ao
	d = aj
	P = ak
	Q = al
	R = am
	g = an
	goto f
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = q
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 28
	m.StepsLeft = c
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	h = av
	goto h
i:
	ax = m.G0
	i = ax + -64
	m.G0 = i
	S = 4
	T = I + S
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 8
	W = U - V
	*(*int32)(unsafe.Add(a, uint32(T))) = W
	ay = *(*int32)(unsafe.Add(a, uint32(U-S)))
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+53)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(i)+55)) = uint8(J)
	O = *(*int64)(unsafe.Add(a, uint32(s+16)))
	*(*uint8)(unsafe.Add(a, uint32(i)+52)) = uint8(O)
	X = 524287
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = base.I32_wrap_i64(int64(uint64(O)>>27)) & X
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = int32(uint32(base.I32_wrap_i64(O))>>(uint(V)%32)) & X
	k = ay
	t = base.B2i32(d == J)
	b = i
	u = W
	goto j
k:
	if t != 0 {
		F = t
		G = u
		H = g
		goto c
	}
	if d&3 != 0 {
		F = t
		G = u
		H = g
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&2048 != 0 {
		F = K
		G = u
		H = g
		goto c
	}
	L = 8
	aA = *(*int32)(unsafe.Add(a, uint32(s+L)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+L)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+L)))
	y = base.B2i32(K&16415 != 16389)
	e = aC
	goto l
m:
	Y = aD
	goto n
o:
	Z = Y
	goto p
q:
	m.StepsLeft = c - 1
	Fn9531(m, d)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		n = y
		o = e
		p = g
		q = 0
		goto a
	}
	goto r
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	bg = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	z = b + 40
	goto t
u:
	m.StepsLeft = c - 1
	aJ = Fn10829(m, d, k, z)
	a = m.M
	c = m.StepsLeft
	aa = 1
	aK = m.G1
	if aK == aa {
		n = z
		o = e
		p = g
		q = aa
		goto a
	}
	A = aJ
	goto v
w:
	l = g
	goto x
y:
	if l != 0 {
		x = A
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aN&31 - 1
	goto z
A:
	switch v {
	case 0:
		E = v
		goto d
	case 1, 2:
	default:
		ab = v
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	bh = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	B = b + 24
	goto B
C:
	m.StepsLeft = c - 1
	aR = Fn10830(m, d, k, B)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		n = B
		o = e
		p = l
		q = 2
		goto a
	}
	w = aR
	goto D
E:
	if w == 10 {
		E = w
		goto d
	}
	x = w
	goto b
G:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	bi = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	C = b + 8
	goto H
I:
	m.StepsLeft = c - 1
	aX = Fn10831(m, d, e, k, C)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		n = C
		o = e
		p = l
		q = 3
		goto a
	}
	D = aX
	goto J
K:
	m.StepsLeft = c - 1
	a1 = Fn11246(m, d, e, k, s)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		n = E
		o = e
		p = l
		q = 4
		goto a
	}
	ac = a1
	goto L
M:
	m.G0 = b - -64
	m.StepsLeft = c
	return x
N:
	m.StepsLeft = c - 1
	Fn5194(m, d)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		n = F
		o = G
		p = H
		q = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, f int32
	var l, n, aJ, aK, ae, aL, aM, bE, bF, bG, bH, bI, bJ, bK, g, bL int32
	var bM, aN, bN, bO, bP, h, c, J, K, bQ, bR, L, bS, aO, bT, bU int32
	var af, bV, aP, aQ, bW, aR, aS, aT, aU, N, ag, o, bX, bY, aV, bZ int32
	var ah, b0, aW, aX, b1, b2, aY, b3, aZ, a0, z, ai, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, O, cc, cd, ce, cf, cg, ch, ci, a1, cj, ck, P int32
	var cl, a2, cm, cn, a3, co, cp, cq, cr, cs, ct, a4, cu, cv, cw, cx int32
	var cy, aj, cz, d, cA, cB, A, cC, ak, cD, cE, cF, cG, cH, a5, cI int32
	var cJ, w, a6, cK, cL, cM, cN, cO, cP, cQ, a7, cR, cS, al, cT, Q int32
	var cU, cV, am, a8, a9, cW, ba, cX, cY, bb, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, bc, c9, da, db, R, dc, B, dd, de, df, C, dg int32
	var S, dh, di, dj, bd, T, dk, U, dl, dm, dn, do, dp, D, dq, dr int32
	var ds, dt, du, E, x, be, bf, an, dv, dw, dx, dy, dz, dA, dB, V int32
	var dC, dD, bg, dE, dF, ao, i, dG, W, dH, bh, dI, dJ, X, dK, dL int32
	var Y, dM, dN, bi, dO, ap, dP, dQ, dR, aq, ar, as, dS, bj, dT, dU int32
	var dV, at, au, av, aw, ax, dW, dX, dY, dZ, d0, d1, F, d2, d3, d4 int32
	var d5, d6, bk, d7, d8, Z, d9, ea, eb, ec, ed, G, ee, ef, eg, eh int32
	var ei, H, y, bl, bm, ay, ej, ek, el, em, en, eo, ep, aa, eq, er int32
	var bn, es, et, az, j, eu, ab, ev, bo, ew, ex, ac, ey, ez, ad, eA int32
	var eB, bp, eC, aA, eD, eE, eF, aB, aC, aD, eG, bq, eH, eI, eJ, aE int32
	var aF, aG, aH, aI, eK, eL, eM, eN, eO, eP, I, eQ, eR, eS, eT, eU int32
	var p, q, r, s, t, u, eV, eW, eX, eY, eZ, e0, k, e1, e2, e3 int32
	var e4 int64
	_, _ = dT, eH
	v = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	f = l0
	l = l1
	n = l2
	aJ = v
	aK = v
	ae = v
	aL = v
	aM = v
m:
	bE = m.G1
	if bE == 2 {
		goto n
	}
	g = v
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	h = aJ
	c = aK
	J = aL
	K = aM
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	L = ae
s:
	bS = m.G1
	aO = 0
	if base.B2i32(bS == aO)|base.B2i32(g == aO) != 0 {
		goto t
	}
	af = L
u:
	bV = m.G1
	if af != 0 {
		goto v
	}
	aP = 1
w:
	if aP == 0 {
		goto b
	}
	aQ = af
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	N = n
	ag = h
	o = aQ
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ah = N
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	z = ah
	ai = ag
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	d = ai
F:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	A = f
H:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	B = l
J:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	C = z
L:
	dg = m.G1
	if dg != 0 {
		goto M
	}
	S = base.B2i32(d == 2)
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	T = S
P:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	d6 = m.G1
	if d6 == 0 {
		goto b
	}
	bk = T
S:
	d7 = m.G1
	if d7 == 0 {
		goto T
	}
U:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
b:
	eU = m.G1
	if eU == 0 {
		goto W
	}
X:
	m.StepsLeft = b
	return
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bw
	l = bD
	n = bx
	aJ = by
	aK = bz
	ae = bA
	aL = bB
	aM = bC
	goto m
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = u
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = K
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 32
	m.StepsLeft = b
	return
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g = bK
	goto o
p:
	bM = m.G0
	aN = bM - 32
	m.G0 = aN
	bN = *(*int32)(unsafe.Add(a, _consts[49]))
	bO = *(*int32)(unsafe.Add(a, _consts[92]))
	bP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	h = bP
	c = aN
	J = bN + 692
	K = base.B2i32(int32(uint32(bO)>>4)&1 == 0)
	goto q
r:
	if K != 0 {
		aQ = ae
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h+32)))
	L = bR
	goto s
t:
	m.StepsLeft = b - 1
	bT = Fn9444(m, J, L)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		p = f
		q = l
		r = n
		s = h
		t = L
		u = 0
		goto a
	}
	af = bT
	goto u
v:
	aP = bV
	goto w
y:
	aR = 24
	aS = n&-16777216 ^ h<<(uint(aR)%32)
	aT = 8
	aU = int32(uint32(h) >> (uint(aR) % 32))
	N = aS | ((h<<(uint(aT)%32)^n)&16711680 | ((int32(uint32(h)>>(uint(aT)%32))^n)&65280 | (aU ^ n&255)))
	ag = aU
	o = aS
	goto z
A:
	m.StepsLeft = b - 1
	bY = Fn9446(m, J, N)
	a = m.M
	b = m.StepsLeft
	aV = 1
	bZ = m.G1
	if bZ == aV {
		p = f
		q = l
		r = N
		s = ag
		t = o
		u = aV
		goto a
	}
	ah = bY
	goto B
C:
	if ah != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	if aW != 0 {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX
	b1 = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	aY = b2
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(aY+312)))
	aZ = base.B2i32(b3&-3 == 0)
	a0 = aZ & (K ^ -1)
	if a0 != 0 {
		goto b
	}
	z = a0
	ai = aZ
	goto D
Y:
	aY = aW
	goto Z
E:
	b5 = m.G1
	if b5 == 2 {
		goto aa
	}
	O = f
ab:
	cc = m.G1
	if cc == 2 {
		goto ac
	}
	a1 = 0
ad:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	P = O
af:
	cl = m.G1
	a2 = 0
	if base.B2i32(cl == a2)|base.B2i32(a1 == a2) != 0 {
		goto ag
	}
	a3 = P
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cz = m.G1
	if cz == 1 {
		p = f
		q = l
		r = z
		s = ai
		t = o
		u = 2
		goto a
	}
	d = aj
	goto F
aa:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	O = cb
	goto ab
aj:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + a4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = P
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + a4
	aj = 0
	goto c
ac:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	a1 = ci
	goto ad
ae:
	if O != 0 {
		ck = *(*int32)(unsafe.Add(a, uint32(O+8)))
		P = ck
		goto af
	}
	aj = 2
	goto c
ag:
	m.StepsLeft = b - 1
	cm = Fn8112(m, P)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aj
	}
	a3 = cm
	goto ah
ai:
	aj = a3
	goto c
G:
	cB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = cB
	goto H
I:
	ak = 0
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	w = l
	a6 = ak
al:
	cK = m.G1
	if cK == 2 {
		goto am
	}
	a7 = ak
an:
	cR = m.G1
	cS = m.G1
	if cS != 0 {
		goto ao
	}
	al = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(al+86))))
	if cT&32 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(al+108)))
	if Q == 0 {
		goto g
	}
	if w != Q {
		goto ap
	}
g:
	cU = *(*int32)(unsafe.Add(a, uint32(al+32)))
	R = cU
d:
	dc = m.G1
	if dc == 1 {
		p = A
		q = l
		r = z
		s = d
		t = o
		u = 3
		goto a
	}
	B = R
	goto J
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a5)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	w = cI
	a6 = cJ
	goto al
aq:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = w
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = am
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	R = 0
	goto d
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a7 = cQ
	goto an
ao:
	am = a6
	a8 = ak
ar:
	if a8 != 0 {
		goto as
	}
	a9 = 1
at:
	if a9 != 0 {
		goto au
	}
av:
	c0 = m.G1
	if c0 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cV = *(*int32)(unsafe.Add(a, _consts[93]))
	am = Q
	a8 = base.B2i32(cV != Q)
	goto ar
as:
	a9 = cR
	goto at
au:
	cW = m.G1
	ba = 0
	if base.B2i32(cW == ba)|base.B2i32(a7 == ba) != 0 {
		goto ax
	}
	bb = w
ay:
	cZ = m.G1
	if cZ == 0 {
		goto az
	}
	goto av
ax:
	m.StepsLeft = b - 1
	cX = Fn7127(m, w)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aq
	}
	bb = cX
	goto ay
az:
	R = bb
	goto d
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+32)))
	R = c2
	goto d
K:
	m.StepsLeft = b - 1
	de = Fn11392(m, A, B)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		p = A
		q = B
		r = z
		s = d
		t = o
		u = 4
		goto a
	}
	C = de
	goto L
M:
	S = A
	goto N
O:
	if S != 0 {
		bk = S
		goto S
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if di&32 != 0 {
		goto aA
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bd = dj
aB:
	e4 = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	T = c + 16
	goto P
aA:
	bd = d + 12
	goto aB
Q:
	U = 0
	dl = m.G1
	if dl == 2 {
		goto aC
	}
	E = 25289429
	x = T
	be = U
	bf = U
	an = U
aD:
	dv = m.G1
	if dv == 2 {
		goto aE
	}
	V = U
aF:
	dC = m.G1
	if dC == 0 {
		goto aG
	}
	ao = be
	i = bf
aH:
	dG = m.G1
	if dG == 0 {
		goto aI
	}
	W = ao
aJ:
	dH = m.G1
	bh = 0
	if base.B2i32(dH == bh)|base.B2i32(V == bh) != 0 {
		goto aK
	}
	X = W
aL:
	dK = m.G1
	if dK == 0 {
		goto aM
	}
	Y = an
aN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(V == 1) != 0 {
		goto aO
	}
	ap = x
aP:
	dP = m.G1
	if dP == 0 {
		goto aQ
	}
	aq = E
	ar = ap
	as = X
aR:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(V == 2) != 0 {
		goto aS
	}
h:
	dV = m.G1
	if dV == 0 {
		goto aT
	}
i:
	d5 = m.G1
	if d5 == 1 {
		p = T
		q = B
		r = C
		s = d
		t = o
		u = 5
		goto a
	}
	goto R
aC:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 20
	dp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(D)+16))
	du = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = dq
	x = du
	be = dr
	bf = ds
	an = dt
	goto aD
e:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ax
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aw
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	goto i
aE:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	V = dB
	goto aF
aG:
	dD = m.G0
	bg = dD - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	dE = Fn10990(m)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ao = base.B2i32(dF == 2)
	i = bg
	goto aH
aI:
	if ao != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	W = i + 8
	goto aJ
aK:
	m.StepsLeft = b - 1
	dI = Fn11112(m, W)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		at = E
		au = x
		av = W
		aw = an
		ax = 0
		goto e
	}
	X = dI
	goto aL
aM:
	dL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = dL
	goto aN
aO:
	m.StepsLeft = b - 1
	dN = Fn5058(m, 0, X, Y, E, x)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dO = m.G1
	if dO == bi {
		at = E
		au = x
		av = X
		aw = Y
		ax = bi
		goto e
	}
	ap = dN
	goto aP
aQ:
	dQ = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	dR = *(*int32)(unsafe.Add(a, _consts[95]))
	aq = dQ
	ar = dR
	as = i + 12
	goto aR
aS:
	bj = 1
	m.StepsLeft = b - 1
	dT = Fn10967(m, aq, ar, bj, as)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bj {
		at = aq
		au = ar
		av = as
		aw = Y
		ax = 2
		goto e
	}
	goto h
aT:
	m.G0 = i + 16
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto U
V:
	Z = 0
	d9 = m.G1
	if d9 == 2 {
		goto aU
	}
	H = 25244423
	y = c
	bl = Z
	bm = Z
	ay = Z
aV:
	ej = m.G1
	if ej == 2 {
		goto aW
	}
	aa = Z
aX:
	eq = m.G1
	if eq == 0 {
		goto aY
	}
	az = bl
	j = bm
aZ:
	eu = m.G1
	if eu == 0 {
		goto a0
	}
	ab = az
a1:
	ev = m.G1
	bo = 0
	if base.B2i32(ev == bo)|base.B2i32(aa == bo) != 0 {
		goto a2
	}
	ac = ab
a3:
	ey = m.G1
	if ey == 0 {
		goto a4
	}
	ad = ay
a5:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aa == 1) != 0 {
		goto a6
	}
	aA = y
a7:
	eD = m.G1
	if eD == 0 {
		goto a8
	}
	aB = H
	aC = aA
	aD = ac
a9:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aa == 2) != 0 {
		goto ba
	}
j:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
k:
	eT = m.G1
	if eT == 1 {
		p = bk
		q = B
		r = C
		s = d
		t = o
		u = 6
		goto a
	}
	goto b
aU:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	ef = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = ee
	y = ei
	bl = ef
	bm = eg
	ay = eh
	goto aV
f:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aI
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aH
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 20
	goto k
aW:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aa = ep
	goto aX
aY:
	er = m.G0
	bn = er - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	es = Fn10990(m)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	az = base.B2i32(et == 2)
	j = bn
	goto aZ
a0:
	if az != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	ab = j + 8
	goto a1
a2:
	m.StepsLeft = b - 1
	ew = Fn11112(m, ab)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aE = H
		aF = y
		aG = ab
		aH = ay
		aI = 0
		goto f
	}
	ac = ew
	goto a3
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = ez
	goto a5
a6:
	m.StepsLeft = b - 1
	eB = Fn5058(m, 0, ac, ad, H, y)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eC = m.G1
	if eC == bp {
		aE = H
		aF = y
		aG = ac
		aH = ad
		aI = bp
		goto f
	}
	aA = eB
	goto a7
a8:
	eE = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aA
	eF = *(*int32)(unsafe.Add(a, _consts[95]))
	aB = eE
	aC = eF
	aD = j + 12
	goto a9
ba:
	bq = 1
	m.StepsLeft = b - 1
	eH = Fn10967(m, aB, aC, bq, aD)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == bq {
		aE = aB
		aF = aC
		aG = aD
		aH = ad
		aI = 2
		goto f
	}
	goto j
bb:
	m.G0 = j + 16
	goto k
W:
	m.G0 = c + 32
	goto X
}
func Fn11465(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ba, bb, bc, bd, be, j, bf, bg, bh, bi, bj, d, c, ai, aj int32
	var ak, bk, bl, bm, bn, bo, bp, bq, k, br, bs, al, am, S, g, h int32
	var bt, an, s, bu, bv, ao, bw, t, bx, ap, u, v, aq, by, ar, w int32
	var T, bz, as, l, bA, bB, bC, bD, bE, x, bF, bG, bH, bI, y, at int32
	var au, av, bJ, bK, bL, bM, bN, bO, bP, aw, bQ, bR, U, ax, ay, az int32
	var aA, aB, bS, z, bT, aC, A, aD, B, bU, aE, bV, aF, aG, aH, aI int32
	var aJ, bW, V, W, bX, aK, X, bY, bZ, b0, b1, b2, b3, b4, b5, C int32
	var b6, b7, b8, b9, Y, Z, ca, aL, cb, aM, aN, cc, aO, aa, aP, aQ int32
	var aR, D, E, F, G, cd, aS, ce, cf, cg, e, ch, aT, ci, cj, ab int32
	var ck, aU, cl, i, f, n, o, cm, aV, cn, aW, aX, co, aY, ac, aZ int32
	var a0, a1, H, I, J, K, cp, cq, cr, ad, L, p, a2, cs, a3, ct int32
	var a4, a5, cu, a6, a7, a8, a9, ae, af, ag, ah, cv, cw, cx, N, O int32
	var P, Q, R, cy, cz, cA, cB, cC, cD, q, cE, cF, cG int32
	r = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	d = l0
	c = l1
	ai = r
	aj = r
	ak = r
k:
	bk = m.G1
	if bk == 2 {
		goto l
	}
	k = r
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	S = ai
	g = aj
	h = ak
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	s = S
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	t = s
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	w = t
	T = h
u:
	bz = m.G1
	as = 0
	if base.B2i32(bz == as)|base.B2i32(k == as) != 0 {
		goto v
	}
w:
	Y = w
	Z = T
d:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	D = d
	E = c
	F = Y
	G = Z
y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	i = D
	f = E
	n = F
	o = G
a:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	H = i
	I = f
	J = n
	K = o
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
F:
	cr = m.G1
	if cr == 0 {
		goto b
	}
	ad = H
	L = I
	p = J
	a2 = K
G:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	ae = ad
	af = L
	ag = p
	ah = a2
I:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
b:
	cx = m.G1
	if cx == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = bf
	c = bg
	ai = bh
	aj = bj
	ak = bi
	goto k
c:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = R
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	m.StepsLeft = b
	return
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	k = bq
	goto m
n:
	bs = m.G0
	al = bs - 16
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = am
	g = al
	h = base.B2i32(am&532676608 == 0)
	goto o
p:
	if h != 0 {
		ad = d
		L = c
		p = S
		a2 = h
		goto G
	}
	an = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an
	s = base.B2i32(an == 0)
	goto q
r:
	if s != 0 {
		i = d
		f = c
		n = s
		o = h
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	ao = bv & 1
	if ao != 0 {
		i = d
		f = c
		n = ao
		o = h
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[13]))
	t = bw
	goto s
t:
	if t != 0 {
		Y = t
		Z = h
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	u = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	v = base.B2i32(u == 0)
	if u == 0 {
		i = d
		f = c
		n = u
		o = v
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u+12)))
	by = base.B2i32(aq == 0)
	if aq == 0 {
		i = d
		f = c
		n = by
		o = v
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	if ar != 0 {
		Y = ar
		Z = v
		goto d
	}
	w = g + 4
	T = v
	goto u
v:
	l = 0
	bA = m.G1
	if bA == 2 {
		goto M
	}
	y = w
	at = l
	au = l
	av = l
N:
	bJ = m.G1
	if bJ == 2 {
		goto O
	}
	aw = l
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
	aC = l
	A = at
	aD = au
	B = av
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	W = aD
T:
	bX = m.G1
	aK = 0
	if base.B2i32(bX == aK)|base.B2i32(aw == aK) != 0 {
		goto U
	}
e:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
f:
	b9 = m.G1
	if b9 == 1 {
		N = d
		O = c
		P = w
		Q = T
		R = 0
		goto c
	}
	goto w
M:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bF
	at = bI
	au = bG
	av = bH
	goto N
W:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = X
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	goto f
O:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aw = bP
	goto P
Q:
	bR = m.G0
	U = bR - 16
	m.G0 = U
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	if ay != 0 {
		z = ay
		goto g
	}
	m.StepsLeft = b - 1
	az = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if aB == aA {
		z = aA
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	z = bS
g:
	bT = *(*int32)(unsafe.Add(a, uint32(ax+44)))
	aC = base.B2i32(z != bT)
	A = U
	aD = z
	B = ax
	goto R
S:
	if aC == 0 {
		goto X
	}
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	if aG != 0 {
		V = aG
		goto h
	}
	m.StepsLeft = b - 1
	aH = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if aJ == aI {
		V = aI
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	V = bW
h:
	W = V
	goto T
X:
	aE = B + 48
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bV + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	goto e
U:
	X = 0
	m.StepsLeft = b - 1
	Fn11451(m, W, B, X, X, y)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto W
	}
	goto e
V:
	m.G0 = A + 16
	goto f
x:
	aL = 16
	cb = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(cb+aL)))
	aN = aM + 520
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(c+aL))) = cc
	*(*int32)(unsafe.Add(a, uint32(aN))) = c
	aO = aM + 524
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = aa | aP
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ
	aR = 0
	D = aQ
	E = base.B2i32(aa&96 != aR)
	F = aP
	G = base.B2i32(aa&20351 != aR)
	goto y
z:
	m.StepsLeft = b - 1
	Fn11463(m, F, D, G, E)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ce = m.G1
	if ce == aS {
		N = D
		O = E
		P = F
		Q = G
		R = aS
		goto c
	}
	goto A
B:
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	if cg != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	ch = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ch != aT {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cj = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if ci != cj {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10066(m, e, aT)
	a = m.M
	b = m.StepsLeft
i:
	ab = e + 48
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	aU = ck - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU
	*(*int32)(unsafe.Add(a, uint32(g+4))) = aU
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cl == 0 {
		goto Y
	}
Z:
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto Z
C:
	aV = 16
	cn = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(cn+aV)))
	aX = aW + 520
	co = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(f+aV))) = co
	*(*int32)(unsafe.Add(a, uint32(aX))) = f
	aY = aW + 524
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = ac | aZ
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0
	a1 = 0
	H = a0
	I = base.B2i32(ac&96 != a1)
	J = aZ
	K = base.B2i32(ac&20351 != a1)
	goto D
E:
	m.StepsLeft = b - 1
	Fn11463(m, J, H, K, I)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		N = H
		O = I
		P = J
		Q = K
		R = 2
		goto c
	}
	goto F
H:
	a3 = 16
	ct = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	a5 = a4 + a3
	cu = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(L+a3))) = cu
	*(*int32)(unsafe.Add(a, uint32(a5))) = L
	a6 = a4 + 20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = p | a7
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8
	a9 = 0
	ae = a8
	af = a7
	ag = base.B2i32(p&96 != a9)
	ah = base.B2i32(p&20351 != a9)
	goto I
J:
	m.StepsLeft = b - 1
	Fn11463(m, af, ae, ah, ag)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		N = ae
		O = af
		P = ag
		Q = ah
		R = 3
		goto c
	}
	goto b
K:
	m.G0 = g + 16
	goto L
}
func Fn11646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var g, j, G, H, k, h, Y, Z, B, aQ, aR, aS, aT, aU, aV, aW int32
	var n, aX, aY, I, C, c, aZ, J, a0, a1, a2, aa, ab, D, E, r int32
	var a3, ac, ad, a4, a5, ae, i, F, a6, a7, o, af, ag, l, K, L int32
	var N, O, a8, a9, ah, ba, ai, P, Q, d, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, aj, bk, ak, al, bl, bm, bn, am, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, R, S, T, U, bx, an, by, bz, bA, bB, bC, bD int32
	var bE, ao, bF, bG, bH, bI, bJ, bK, bL, ap, bM, bN, p, V, bO, aq int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, ar, bX, bY, bZ, b0, b1, b2, b3 int32
	var as, at, au, av, b4, aw, b5, b6, b7, b8, b9, ca, cb, ax, cc, cd int32
	var ce, cf, cg, ch, ci, ay, cj, ck, q, W, cl, az, cm, cn, co, cp int32
	var cq, cr, cs, ct, aA, cu, cv, cw, cx, cy, cz, cA, s, t, u, v int32
	var w, cB, cC, cD, cE, cF, cG, f, cH, cI, cJ int32
	var cK, x, cL, y, X, aB, z int64
	_, _ = bP, cm
	A = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	g = l0
	j = l1
	G = l2
	H = l3
	k = l4
	h = l5
	Y = A
	Z = A
	B = A
	x = 0
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	n = A
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	C = Y
	c = Z
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	D = h
	E = C
	r = B
k:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(n == ac) != 0 {
		goto l
	}
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	i = D
	F = E
	y = x
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	N = F
	O = r
q:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	ai = g
s:
	P = N
	Q = O
	d = ai
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
v:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	R = d
	S = i
	T = P
	U = Q
	X = y
z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	as = R
	at = S
	au = T
	av = U
	aB = X
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(n == 4) != 0 {
		goto E
	}
F:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 44
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cK = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aH
	j = aP
	G = aI
	H = aJ
	k = aK
	h = aL
	Y = aM
	Z = aN
	B = aO
	x = cK
	goto e
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = w
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = z
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 44
	m.StepsLeft = b
	return
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto g
h:
	aY = m.G0
	I = aY - 32
	m.G0 = I
	*(*uint8)(unsafe.Add(a, uint32(I)+31)) = uint8(h)
	C = base.B2i32(331 <= uint32(k))
	c = I
	goto i
j:
	if C != 0 {
		R = g
		S = h
		T = C
		U = B
		X = x
		goto z
	}
	J = k * 12
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[97]))))
	if a0 != 1 {
		as = g
		at = h
		au = J
		av = B
		aB = x
		goto D
	}
	switch k - 145 {
	case 0, 9:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 31
I:
	D = c + 8
	E = J + 27873584
	r = c + 20
	goto k
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(c+30))) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(a2)
	aa = base.B2i32(k == 154) & base.B2i32(uint32(h) < 16)
	if aa != 0 {
		goto J
	}
	ab = 2
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 29 + aa
	goto I
J:
	ab = 1
	goto K
l:
	ad = 1
	m.StepsLeft = b - 1
	Fn11647(m, D, g, E, r, ad)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ad {
		s = g
		t = D
		u = E
		v = r
		z = x
		w = 0
		goto a
	}
	goto m
n:
	cL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	i = ae
	F = base.B2i32(ae == 0)
	y = cL
	goto o
p:
	if F != 0 {
		K = F
		L = r
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	o = *(*int32)(unsafe.Add(a, uint32(i+8)))
	af = a7 - o
	ag = i + o
	l = (-12 - ag) & 3
	if uint32(af) < uint32(l) {
		K = l
		L = o
		goto b
	}
	if uint32(af-l) < 24 {
		K = l
		L = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l + o + 24
	P = l
	Q = o
	d = l + (ag + 12)
	goto t
b:
	N = K
	O = L
	goto q
r:
	m.StepsLeft = b - 1
	a9 = Fn11579(m, g, 24, 4)
	a = m.M
	b = m.StepsLeft
	ah = 1
	ba = m.G1
	if ba == ah {
		s = g
		t = i
		u = N
		v = O
		z = y
		w = ah
		goto a
	}
	ai = a9
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto v
w:
	bd = m.G1
	if bd == 2 {
		goto L
	}
	aj = 0
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	bn = m.G1
	am = 0
	if base.B2i32(bn == am)|base.B2i32(aj == am) != 0 {
		goto P
	}
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
c:
	bv = m.G1
	if bv == 1 {
		s = d
		t = i
		u = P
		v = Q
		z = y
		w = 2
		goto a
	}
	goto x
S:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	goto c
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto M
N:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak == -1 {
		goto O
	}
	al = j + 4
	bl = *(*int32)(unsafe.Add(a, uint32(al)))
	if bl == 0 {
		goto T
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = d
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = d
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	goto U
P:
	m.StepsLeft = b - 1
	Fn11679(m)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto S
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = c + 32
	m.StepsLeft = b
	return
A:
	an = 0
	by = m.G1
	if by == 2 {
		goto V
	}
	ao = an
W:
	bF = m.G1
	if bF == 2 {
		goto X
	}
	ap = an
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	V = ao
aa:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(ap == aq) != 0 {
		goto ab
	}
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
ae:
	b2 = m.G1
	if b2 == 1 {
		s = R
		t = S
		u = T
		v = U
		z = X
		w = 3
		goto a
	}
	goto B
V:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ao = bE
	goto W
af:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ar
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = V
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ar
	goto ae
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ap = bL
	goto Y
Z:
	bN = m.G0
	p = bN - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25229245
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25299033
	*(*int32)(unsafe.Add(a, uint32(p))) = 25340042
	V = p
	goto aa
ab:
	m.StepsLeft = b - 1
	bP = Fn12643(m, 28475344, 25402246, V)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn12496(m)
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
	aw = 0
	b5 = m.G1
	if b5 == 2 {
		goto ag
	}
	ax = aw
ah:
	cc = m.G1
	if cc == 2 {
		goto ai
	}
	ay = aw
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	W = ax
al:
	cl = m.G1
	az = 0
	if base.B2i32(cl == az)|base.B2i32(ay == az) != 0 {
		goto am
	}
an:
	co = m.G1
	if co == 0 {
		goto ao
	}
ap:
	cz = m.G1
	if cz == 1 {
		s = as
		t = at
		u = au
		v = av
		z = aB
		w = 4
		goto a
	}
	goto F
ag:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ax = cb
	goto ah
aq:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aA
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = W
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aA
	goto ap
ai:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ay = ci
	goto aj
ak:
	ck = m.G0
	q = ck - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25229245
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25299033
	*(*int32)(unsafe.Add(a, uint32(q))) = 25263823
	W = q
	goto al
am:
	m.StepsLeft = b - 1
	cm = Fn12643(m, 28475344, 25402246, W)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aq
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bs, bt, bu, bv, bw, q, bx, by, bz, bA, bB, bC, bD, c, D int32
	var r, s, t, aK, y, bE, bF, bG, bH, bI, bJ, bK, E, bL, F, bM int32
	var P, bN, at, bO, G, bP, Q, aL, aM, i, aN, aO, e, aP, R, au int32
	var bQ, f, bR, aQ, bS, bT, bU, bV, bW, bX, bY, aR, bZ, aS, aT, b0 int32
	var b1, aU, b2, b3, aV, b4, b5, aW, aX, b6, b7, b8, av, b9, aY, ca int32
	var cb, cc, cd, ce, cf, cg, H, ch, u, ci, aZ, S, a0, aw, ax, ay int32
	var cj, a1, z, d, a2, a3, ck, v, az, cl, cm, I, cn, T, a4, a5 int32
	var a6, j, A, B, a7, co, U, cp, cq, a8, cr, J, cs, V, a9, aA int32
	var aB, ct, ba, k, g, bb, W, cu, bc, bd, cv, aC, aD, be, bf, bg int32
	var X, aE, cw, bh, K, cx, Y, bi, bj, bk, w, L, C, bl, cy, Z int32
	var cz, cA, cB, N, cC, aa, bm, bn, bo, ab, ac, ad, ae, af, cD, bp int32
	var l, n, o, h, p, cE, O, ag, ah, ai, aj, cF, bq, aF, cG, cH int32
	var aG, aH, aI, aJ, br, cI, cJ, cK, ak, al, am, an, ao, ap, aq, ar int32
	var cL, cM, cN, cO, cP, cQ, x, cR, cS, cT int32
	as = 0
	bs = m.G1
	if bs == 2 {
		goto h
	}
	c = l0
	D = l1
	r = l2
	s = l3
	t = l4
	aK = as
	y = as
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	E = as
k:
	bL = m.G1
	if bL != 0 {
		goto l
	}
	F = base.B2i32(D == 0)
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	P = D
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	aM = P
	i = s
	aN = t
	aO = F
q:
	e = aM
	aP = aN
	R = aO
	au = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ != 0 {
		goto s
	}
	f = i - e
t:
	bR = m.G1
	aQ = 0
	if base.B2i32(bR == aQ)|base.B2i32(E == aQ) != 0 {
		goto u
	}
	u = au
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aw = e
	ax = f
	ay = R
x:
	cj = m.G1
	if cj == 0 {
		l = aw
		n = i
		o = ax
		h = ay
		p = u
		goto a
	}
	a1 = aw
	z = i
	d = ax
	a2 = ay
	a3 = u
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	a5 = a1
	a6 = z
	j = a2
	A = a3
A:
	B = a5
	a7 = a6
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co != 0 {
		goto C
	}
	U = j - B
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(E == 1) != 0 {
		goto E
	}
	J = U
F:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	aA = B
	aB = J
H:
	ct = m.G1
	if ct == 0 {
		ab = aA
		ac = aB
		ad = d
		ae = j
		af = A
		goto d
	}
	ba = aA
	k = aB
	g = d
	bb = j
	W = A
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	bj = ba
	bk = k
	w = bb
	L = W
K:
	C = bj
	bl = bk
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy != 0 {
		goto M
	}
	Z = w - C
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(E == 2) != 0 {
		goto O
	}
	N = Z
P:
	cC = m.G1
	if cC == 0 {
		goto Q
	}
	bn = C
	bo = N
R:
	ab = bn
	ac = bo
	ad = g
	ae = w
	af = L
d:
	cD = m.G1
	if cD != 0 {
		goto S
	}
	bp = 0
T:
	l = ab
	n = ac
	o = ad
	h = bp
	p = af
a:
	cE = m.G1
	if cE == 0 {
		goto U
	}
	O = l
	ag = n
	ah = o
	ai = h
	aj = p
e:
	cF = m.G1
	if cF == 0 {
		goto V
	}
	aG = c
	aH = r
	aI = ag
	aJ = ah
	br = ai
W:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(E == 3) != 0 {
		goto X
	}
Y:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bx
	D = bD
	r = by
	s = bz
	t = bA
	aK = bB
	y = bC
	goto i
c:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ar
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aq
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 28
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
	E = bK
	goto k
l:
	F = aK
	goto m
n:
	if F != 0 {
		ba = D
		k = s
		g = t
		bb = F
		W = y
		goto I
	}
	P = base.B2i32(D != 27879824)
	goto o
p:
	if P != 0 {
		a1 = P
		z = s
		d = t
		a2 = F
		a3 = y
		goto y
	}
	at = 4
	bO = base.B2i32(t == 0)
	if t == 0 {
		l = bO
		n = s
		o = t
		h = at
		p = y
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	Q = bP + G
	aL = base.B2i32(uint32(Q) <= uint32(G))
	if uint32(Q) <= uint32(G) {
		l = G
		n = Q
		o = aL
		h = at
		p = y
		goto a
	}
	aM = G
	i = Q
	aN = aL
	aO = at
	goto q
s:
	f = aP
	goto t
u:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	aR = 0
ab:
	bZ = m.G1
	aS = 0
	if base.B2i32(bZ == aS)&base.B2i32(aS <= f) != 0 {
		goto ac
	}
	b9 = m.G1
	aY = 0
	if base.B2i32(b9 == aY)|base.B2i32(aR == aY) != 0 {
		goto ad
	}
ae:
	cb = m.G1
	if cb == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ch = m.G1
	if ch == 1 {
		ak = c
		al = e
		am = r
		an = i
		ao = f
		ap = R
		aq = au
		ar = 0
		goto c
	}
	u = H
	goto v
ag:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	H = 0
	goto b
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aR = bY
	goto ab
ac:
	aT = 0
	if f == aT {
		av = aT
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[99]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[100]))))
	if aU == 0 {
		goto ah
	}
	if f == 1 {
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[99]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aU<<4)+uint32(_consts[100]))))
	if aV == 0 {
		goto ai
	}
	if f == 2 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[99]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b5+aV<<4)+uint32(_consts[100]))))
	if aW == 0 {
		goto aj
	}
	if f == 3 {
		goto f
	}
	aX = 4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[99]))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+aW<<(uint(aX)%32))+uint32(_consts[100]))))
	if b8 == 0 {
		av = aX
		goto g
	}
f:
	av = 0
g:
	H = av
	goto b
ah:
	H = 1
	goto b
ai:
	H = 2
	goto b
aj:
	H = 3
	goto b
ad:
	m.StepsLeft = b - 1
	Fn12553(m, 25342243, 25298978, 365, 25246120)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ag
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if u == 0 {
		goto ak
	}
	aZ = 4
	S = e + u
	a0 = base.B2i32(uint32(S) < uint32(i))
	if uint32(S) < uint32(i) {
		e = S
		aP = a0
		R = aZ
		au = u
		goto r
	}
	aw = S
	ax = a0
	ay = aZ
	goto x
ak:
	O = 4
	ag = i
	ah = f
	ai = R
	aj = u
	goto e
z:
	v = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if v == 27879836 {
		goto al
	}
	az = 0
am:
	cl = base.B2i32(d == 0)
	if d == 0 {
		l = cl
		n = z
		o = d
		h = az
		p = v
		goto a
	}
	cm = base.B2i32(v == 27879836)
	if v == 27879836 {
		l = cm
		n = z
		o = d
		h = az
		p = v
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	cn = *(*int32)(unsafe.Add(a, uint32(z+4)))
	T = cn + I
	a4 = base.B2i32(uint32(T) <= uint32(I))
	if uint32(T) <= uint32(I) {
		ab = I
		ac = a4
		ad = d
		ae = T
		af = v
		goto d
	}
	a5 = I
	a6 = a4
	j = T
	A = v
	goto A
al:
	az = 8
	goto am
C:
	U = a7
	goto D
E:
	m.StepsLeft = b - 1
	cq = Fn11661(m, A, B, U)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cr = m.G1
	if cr == a8 {
		ak = c
		al = B
		am = r
		an = U
		ao = d
		ap = j
		aq = A
		ar = a8
		goto c
	}
	J = cq
	goto F
G:
	if J == 0 {
		goto an
	}
	V = B + J
	a9 = base.B2i32(uint32(V) < uint32(j))
	if uint32(V) < uint32(j) {
		B = V
		a7 = a9
		goto B
	}
	aA = V
	aB = a9
	goto H
an:
	O = 0
	ag = J
	ah = d
	ai = j
	aj = A
	goto e
J:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd == bc {
		goto ao
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	aC = cv
	aD = bd - 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bf = 0
	if be < bf {
		goto aq
	}
	bg = 1
	if aD != 0 {
		aC = aC + bg
		aD = aD - bg
		goto ap
	}
aq:
	X = base.B2i32(bf <= be)
ar:
	if X != 0 {
		goto as
	}
	aE = bc
at:
	if X != 0 {
		l = X
		n = k
		o = g
		h = aE
		p = W
		goto a
	}
	cw = base.B2i32(g == 0)
	if g == 0 {
		l = cw
		n = k
		o = g
		h = aE
		p = W
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+336)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	cx = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Y = cx + K
	bi = base.B2i32(uint32(Y) <= uint32(K))
	if uint32(Y) <= uint32(K) {
		ab = K
		ac = bi
		ad = g
		ae = Y
		af = bh
		goto d
	}
	bj = K
	bk = bi
	w = Y
	L = bh
	goto K
ao:
	X = 1
	goto ar
as:
	aE = 16
	goto at
M:
	Z = bl
	goto N
O:
	m.StepsLeft = b - 1
	cA = Fn11661(m, L, C, Z)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ak = c
		al = C
		am = r
		an = Z
		ao = g
		ap = w
		aq = L
		ar = 2
		goto c
	}
	N = cA
	goto P
Q:
	if N == 0 {
		goto au
	}
	aa = C + N
	bm = base.B2i32(uint32(aa) < uint32(w))
	if uint32(aa) < uint32(w) {
		C = aa
		bl = bm
		goto L
	}
	bn = aa
	bo = bm
	goto R
au:
	O = 0
	ag = N
	ah = g
	ai = w
	aj = L
	goto e
S:
	bp = ae
	goto T
U:
	m.StepsLeft = b
	return h
V:
	bq = 4
	aF = *(*int32)(unsafe.Add(a, uint32(r+bq)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+172)))
	cH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aG = aF - cG
	aH = cH - aF
	aI = c + bq
	aJ = c + 276
	br = aF
	goto W
X:
	m.StepsLeft = b - 1
	Fn11645(m, aI, aJ, aG, aH, 169)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ak = aG
		al = O
		am = aH
		an = aI
		ao = aJ
		ap = br
		aq = aj
		ar = 3
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b
	return O
}
