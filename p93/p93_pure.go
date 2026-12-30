package p93

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p83"
	"math"
	"unsafe"
)

func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cB, cC, cD, cE, cF, p, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, i, K, bU, aM, aN, bV, aO, be, d, e, cQ, cR, cS, cT, cU int32
	var cV, cW, q, cX, cY, bW, an, j, cZ, c0, bf, bX, c1, c2, c3, c4 int32
	var c, aP, l, aQ, f, g, c5, bY, c6, c7, bg, c8, aR, c9, da, aS int32
	var aT, db, dc, bZ, dd, aU, de, df, aV, aW, dg, dh, di, aX, dj, b0 int32
	var aY, aZ, r, dk, dl, dm, dn, b1, s, do, b2, a0, ao, dp, dq, dr int32
	var ds, b3, n, dt, b4, du, dv, dw, dx, dy, bh, dz, dA, h, b5, dB int32
	var dC, dD, dE, dF, dG, dH, Q, dI, bi, dJ, dK, b6, b7, bj, dL, b8 int32
	var dM, dN, b9, dO, dP, R, dQ, dR, ca, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, cb, d1, d2, cc, d3, ap, aq, d4, d5, d6, d7, d8, d9, bk int32
	var ea, eb, ec, ed, ee, a1, ef, cd, ce, cf, bl, bm, eg, ar, eh, ei int32
	var ej, ek, el, as, em, en, eo, ep, eq, at, S, cg, ch, bn, er, es int32
	var et, eu, ev, ew, ex, a2, ey, ez, ci, eA, eB, bo, L, eC, a3, eD int32
	var cj, eE, eF, a4, eG, eH, a5, eI, eJ, ck, eK, bp, eL, eM, eN, bq int32
	var br, bs, eO, cl, eP, eQ, eR, bt, bu, bv, bw, bx, eS, eT, eU, eV int32
	var eW, eX, au, eY, eZ, e0, e1, e2, by, e3, a6, e4, av, e5, e6, cm int32
	var e7, e8, bz, e9, bA, cn, fa, a7, a8, co, cp, cq, a9, aw, fb, fc int32
	var N, ax, fd, fe, ff, ba, ay, bb, fg, fh, cr, cs, T, U, ct, cu int32
	var bB, bC, fi, V, W, X, Y, Z, aa, fj, fk, fl, bc, fm, cv, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, fn, cw, ab, ac, O, ad, ae, af int32
	var ag, ah, ai, fo, bd, bD, bE, bF, bG, bH, bI, bJ, bK, fp, fq, fr int32
	var v, w, x, y, z, A, B, C, D, E, fs, ft, fu, fv, fw, fx int32
	var t, fy, fz, fA int32
	var cx, fB, fC, o, k, fD, P, fE, fF, bL, bM, fG, bN, bO, cy, fH float64
	var aI, aj, F, aJ, bP, bQ, cz, G, bR, aK, fI, fJ, fK, cA, u, ak float64
	var aL, al, am, bS, bT, H, I float64
	_ = eP
	J = 0
	cx = float64(0)
	cB = m.G1
	if cB == 2 {
		goto n
	}
	i = l0
	K = l1
	bU = l2
	aM = J
	aN = J
	bV = J
	aO = J
	be = J
	d = J
	e = J
	o = cx
	k = cx
o:
	cQ = m.G1
	if cQ == 2 {
		goto p
	}
	q = J
q:
	cX = m.G1
	if cX == 0 {
		goto r
	}
	an = bU
	j = bV
s:
	cZ = m.G1
	if cZ == 0 {
		goto t
	}
	c = K
	aP = an
	l = aM
	aQ = aN
	f = aO
	g = be
u:
	c5 = m.G1
	bY = 0
	if base.B2i32(c5 == bY)|base.B2i32(q == bY) != 0 {
		goto v
	}
	bg = aQ
w:
	c8 = m.G1
	if c8 != 0 {
		goto x
	}
	aR = base.B2i32(bg&-3 == 0)
y:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	aS = aP
	aT = aR
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
	aU = aT
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	aV = aS
	aW = aU
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(q == 2) != 0 {
		goto F
	}
	aX = aW
G:
	dj = m.G1
	if dj == 0 {
		goto H
	}
	aY = i
	aZ = aV
	r = aX
I:
	dk = m.G1
	if dk|aY != 0 {
		goto J
	}
	s = l >> 1
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	a0 = aZ
	ao = l
M:
	dp = m.G1
	if dp|a0 != 0 {
		goto N
	}
	n = f >> 1
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(q == 5) != 0 {
		goto P
	}
	F = o
Q:
	ee = m.G1
	if ee != 0 {
		goto R
	}
	a1 = base.F64_ne(F, F)
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bm = a1
	bQ = k
U:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(q == 6) != 0 {
		goto V
	}
W:
	e2 = m.G1
	if e2 != 0 {
		goto X
	}
	cz = float64(0)
Y:
	by = bm
	G = cz
	bR = bQ
h:
	e3 = m.G1
	if e3 == 0 {
		goto Z
	}
	a6 = by
	aK = bR
aa:
	e4 = m.G1
	if e4 == 0 {
		goto ab
	}
	av = a6
ac:
	e5 = m.G1
	if e5 == 0 {
		goto ad
	}
ae:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(q == 7) != 0 {
		goto af
	}
	bz = av
ag:
	e9 = m.G1
	if e9 == 0 {
		goto ah
	}
	cn = bz
ai:
	fa = m.G1
	if fa == 0 {
		goto aj
	}
	cp = cn
	cq = f
	cA = aK
ak:
	a9 = cp
	aw = cq
	u = cA
f:
	fb = m.G1
	if fb == 0 {
		goto al
	}
	N = a9
	ax = aw
am:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(q == 8) != 0 {
		goto an
	}
ao:
	ff = m.G1
	if ff == 0 {
		goto ap
	}
	bB = N
	bC = ax
	ak = u
i:
	fi = m.G1
	if fi == 0 {
		goto aq
	}
	V = bB
	W = r
	X = bC
	Y = g
	Z = d
	aa = e
ar:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(q == 9) != 0 {
		goto as
	}
	bc = s
at:
	fm = m.G1
	if fm == 0 {
		goto au
	}
	az = bc
	aA = c
	aB = n
	aC = V
	aD = W
	aE = X
	aF = Y
	aG = Z
	aH = aa
	aL = ak
e:
	fn = m.G1
	if fn != 0 {
		goto av
	}
	cw = 0
aw:
	ab = az
	ac = aA
	O = cw
	ad = aC
	ae = aD
	af = aE
	ag = aF
	ah = aG
	ai = aH
	al = G
	am = aL
c:
	fo = m.G1
	if fo == 0 {
		goto ax
	}
	bd = ab
	bD = ac
	bE = O
	bF = ad
	bG = ae
	bH = af
	bI = ag
	bJ = ah
	bK = ai
	bS = al
	bT = am
j:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(q == 10) != 0 {
		goto ay
	}
az:
	fr = m.G1
	if fr == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 56
	cF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fB = *(*float64)(unsafe.Add(a, uint32(p)+28))
	fC = *(*float64)(unsafe.Add(a, uint32(p)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+44))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = cG
	K = cP
	bU = cH
	aM = cI
	aN = cJ
	bV = cK
	aO = cL
	be = cM
	d = cN
	e = cO
	o = fB
	k = fC
	goto o
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = E
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(t)+28)) = H
	*(*float64)(unsafe.Add(a, uint32(t)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = D
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 56
	m.StepsLeft = b
	return 0
p:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	q = cW
	goto q
r:
	cY = m.G0
	bW = cY - 32
	m.G0 = bW
	an = base.B2i32(i < 3)
	j = bW
	goto s
t:
	if an != 0 {
		bd = i
		bD = K
		bE = an
		bF = aM
		bG = aN
		bH = aO
		bI = be
		bJ = d
		bK = e
		bS = o
		bT = k
		goto j
	}
	if i == 3 {
		goto aB
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bf = c0
	bX = base.B2i32(i == 4)
aC:
	if bX == 0 {
		bd = i
		bD = K
		bE = an
		bF = aM
		bG = aN
		bH = aO
		bI = bf
		bJ = d
		bK = e
		bS = o
		bT = k
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	c = c4
	aP = 0
	l = c2
	aQ = c3
	f = c1
	g = bf
	goto u
aB:
	bf = 2
	bX = 1
	goto aC
v:
	m.StepsLeft = b - 1
	c6 = Fn6075(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		v = i
		w = c
		x = aP
		y = l
		z = aQ
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 0
		goto a
	}
	bg = c6
	goto w
x:
	aR = bg
	goto y
z:
	if aR != 0 {
		ab = i
		ac = c
		O = aP
		ad = l
		ae = aR
		af = f
		ag = g
		ah = d
		ai = e
		al = o
		am = k
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = 0
	aT = da
	goto A
B:
	m.StepsLeft = b - 1
	dc = Fn6075(m, l, aT)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	dd = m.G1
	if dd == bZ {
		v = i
		w = c
		x = aS
		y = l
		z = aT
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = bZ
		goto a
	}
	aU = dc
	goto C
D:
	if aU&-3 == 0 {
		ab = i
		ac = c
		O = aS
		ad = l
		ae = aU
		af = f
		ag = g
		ah = d
		ai = e
		al = o
		am = k
		goto c
	}
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = 0
	aW = df
	goto E
F:
	m.StepsLeft = b - 1
	dh = Fn6075(m, f, aW)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		v = i
		w = c
		x = aV
		y = l
		z = aW
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 2
		goto a
	}
	aX = dh
	goto G
H:
	b0 = base.B2i32(aX&-3 == 0)
	if aX&-3 == 0 {
		ab = i
		ac = c
		O = aV
		ad = l
		ae = b0
		af = f
		ag = g
		ah = d
		ai = e
		al = o
		am = k
		goto c
	}
	aY = base.B2i32(l&1 == 0)
	aZ = base.B2i32(i == 3)
	r = b0
	goto I
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(q == 3) != 0 {
		goto aD
	}
	b1 = aY
aE:
	s = b1
	goto K
aD:
	m.StepsLeft = b - 1
	dm = Fn5901(m, l)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		v = aY
		w = c
		x = aZ
		y = l
		z = r
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 3
		goto a
	}
	b1 = dm
	goto aE
L:
	if aZ != 0 {
		goto aF
	}
	b2 = g
aG:
	a0 = base.B2i32(f&1 == 0)
	ao = b2
	goto M
aF:
	b2 = 4598323
	goto aG
N:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(q == 4) != 0 {
		goto aH
	}
	b3 = a0
aI:
	n = b3
	goto O
aH:
	m.StepsLeft = b - 1
	dr = Fn5901(m, f)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		v = s
		w = c
		x = a0
		y = ao
		z = r
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 4
		goto a
	}
	b3 = dr
	goto aI
P:
	b4 = 0
	du = m.G1
	if du == 2 {
		goto aJ
	}
	h = ao
	b5 = b4
	P = float64(0)
aK:
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	Q = b4
aM:
	dI = m.G1
	if dI != 0 {
		goto aN
	}
	bi = base.B2i32(h == 0)
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	bj = bi
aQ:
	dL = m.G1
	b8 = 0
	if base.B2i32(dL == b8)|base.B2i32(Q == b8) != 0 {
		goto aR
	}
aS:
	dN = m.G1
	if dN == 0 {
		goto aT
	}
	b9 = bj
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
	R = b9
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
aY:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(Q == 1) != 0 {
		goto aZ
	}
	bL = P
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	bM = bL
a2:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(Q == 2) != 0 {
		goto a3
	}
	bN = bM
a4:
	dW = m.G1
	if dW == 0 {
		goto a5
	}
	bO = bN
a6:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(Q == 3) != 0 {
		goto a7
	}
a8:
	dZ = m.G1
	if dZ == 0 {
		goto a9
	}
	cy = bO
ba:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(Q == 4) != 0 {
		goto bb
	}
	cc = h
bc:
	d3 = m.G1
	if d3 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ed = m.G1
	if ed == 1 {
		v = s
		w = c
		x = n
		y = ao
		z = r
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 5
		goto a
	}
	F = aj
	goto Q
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bh)))
	dA = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fD = *(*float64)(unsafe.Add(a, uint32(bh)+8))
	h = dz
	b5 = dA
	P = fD
	goto aK
d:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aq
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = h
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ap
	*(*float64)(unsafe.Add(a, uint32(bk)+8)) = aI
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	aj = float64(0)
	goto b
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	Q = dH
	goto aM
aN:
	bi = b5
	goto aO
aP:
	if bi == 0 {
		goto be
	}
bf:
	b6 = 0
	b7 = base.B2i32(h&1 == b6)
	if b7 == b6 {
		goto bg
	}
	bj = b7
	goto aQ
be:
	dK = base.B2i32(h&3 == 0)
	if h&3 == 0 {
		b9 = dK
		goto aU
	}
	goto bf
bg:
	aj = base.F64_convert_i32_s(h >> 1)
	goto b
aR:
	m.StepsLeft = b - 1
	Fn4036(m, h, 16798879)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		ap = bj
		aI = P
		aq = 0
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	R = dP&31 - 4
	goto aW
aX:
	switch R {
	case 0:
		goto bh
	case 1:
		bO = P
		goto a6
	default:
		cy = P
		goto ba
	case 6:
	case 11:
		bM = P
		goto a2
	}
	goto aY
bh:
	fE = *(*float64)(unsafe.Add(a, uint32(h+12)))
	aj = fE
	goto b
aZ:
	m.StepsLeft = b - 1
	fF = Fn3300(m, h)
	a = m.M
	b = m.StepsLeft
	ca = 1
	dS = m.G1
	if dS == ca {
		ap = R
		aI = P
		aq = ca
		goto d
	}
	bL = fF
	goto a0
a1:
	aj = bL
	goto b
a3:
	m.StepsLeft = b - 1
	fG = Fn6115(m, h)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		ap = R
		aI = bM
		aq = 2
		goto d
	}
	bN = fG
	goto a4
a5:
	aj = bN
	goto b
a7:
	m.StepsLeft = b - 1
	Fn4036(m, h, 16798879)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		ap = R
		aI = bO
		aq = 3
		goto d
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	cb = 4
	m.StepsLeft = b - 1
	d1 = Fn6094(m, h, cb, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		ap = R
		aI = cy
		aq = cb
		goto d
	}
	cc = d1
	goto bc
bd:
	fH = *(*float64)(unsafe.Add(a, uint32(cc+12)))
	aj = fH
	goto b
R:
	a1 = ao
	goto S
T:
	if a1 != 0 {
		bl = a1
		bP = k
		goto k
	}
	aJ = base.F64_abs(F)
	cd = base.F64_eq(aJ, math.Float64frombits(uint64(0x7ff0000000000000)))
	if cd != 0 {
		by = cd
		G = F
		bR = aJ
		goto h
	}
	ce = base.F64_lt(F, float64(2.298874e+06))
	if ce != 0 {
		bl = ce
		bP = aJ
		goto k
	}
	cf = base.B2i32(base.F64_gt(F, float64(2.426355e+06)) == 0)
	if base.F64_gt(F, float64(2.426355e+06)) == 0 {
		by = cf
		G = F
		bR = aJ
		goto h
	}
	bl = cf
	bP = aJ
k:
	bm = bl
	bQ = bP
	goto U
V:
	ar = 0
	eh = m.G1
	if eh == 2 {
		goto bi
	}
	at = 16899092
	S = ar
	cg = ar
	ch = ar
	bn = ar
bj:
	er = m.G1
	if er == 2 {
		goto bk
	}
	a2 = ar
bl:
	ey = m.G1
	if ey == 0 {
		goto bm
	}
	bo = cg
	L = ch
bn:
	eC = m.G1
	if eC == 0 {
		goto bo
	}
	a3 = bo
bp:
	eD = m.G1
	cj = 0
	if base.B2i32(eD == cj)|base.B2i32(a2 == cj) != 0 {
		goto bq
	}
	a4 = a3
br:
	eG = m.G1
	if eG == 0 {
		goto bs
	}
	a5 = bn
bt:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(a2 == 1) != 0 {
		goto bu
	}
	bp = S
bv:
	eL = m.G1
	if eL == 0 {
		goto bw
	}
	bq = at
	br = bp
	bs = a4
bx:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(a2 == 2) != 0 {
		goto by
	}
l:
	eR = m.G1
	if eR == 0 {
		goto bz
	}
m:
	e1 = m.G1
	if e1 == 1 {
		v = s
		w = c
		x = n
		y = bm
		z = r
		A = f
		B = g
		C = d
		D = e
		H = F
		I = bQ
		E = 6
		goto a
	}
	goto W
bi:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 20
	el = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(as)))
	en = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(as)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(as)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = em
	S = eq
	cg = en
	ch = eo
	bn = ep
	goto bj
g:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bx
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bt
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bw
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 20
	goto m
bk:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a2 = ex
	goto bl
bm:
	ez = m.G0
	ci = ez - 16
	m.G0 = ci
	m.StepsLeft = b - 1
	eA = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bo = base.B2i32(eB&-3 == 0)
	L = ci
	goto bn
bo:
	if bo != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = S
	a3 = L + 8
	goto bp
bq:
	m.StepsLeft = b - 1
	eE = Fn8830(m, a3)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bt = at
		bu = S
		bv = a3
		bw = bn
		bx = 0
		goto g
	}
	a4 = eE
	goto br
bs:
	eH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a5 = eH
	goto bt
bu:
	m.StepsLeft = b - 1
	eJ = Fn4000(m, 0, a4, a5, at, S)
	a = m.M
	b = m.StepsLeft
	ck = 1
	eK = m.G1
	if eK == ck {
		bt = at
		bu = S
		bv = a4
		bw = a5
		bx = ck
		goto g
	}
	bp = eJ
	goto bv
bw:
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bp
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = eM
	br = eN
	bs = L + 12
	goto bx
by:
	cl = 1
	m.StepsLeft = b - 1
	eP = Fn8712(m, bq, br, cl, bs)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == cl {
		bt = bq
		bu = br
		bv = bs
		bw = a5
		bx = 2
		goto g
	}
	goto l
bz:
	m.G0 = L + 16
	goto m
X:
	cz = F
	goto Y
Z:
	a6 = base.F64_eq(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
	aK = G
	goto aa
ab:
	if a6 != 0 {
		a9 = a6
		aw = f
		u = aK
		goto f
	}
	av = c & 1
	goto ac
ad:
	if av != 0 {
		cn = av
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto ae
af:
	cm = 1
	m.StepsLeft = b - 1
	e7 = Fn8625(m, c, 60, cm, j)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == cm {
		v = s
		w = c
		x = n
		y = av
		z = r
		A = f
		B = g
		C = d
		D = e
		H = G
		I = aK
		E = 7
		goto a
	}
	bz = e7
	goto ag
ah:
	if bz != 0 {
		goto bA
	}
	bA = 18695088
bB:
	fI = *(*float64)(unsafe.Add(a, uint32(bA)))
	a9 = bA
	aw = f
	u = fI
	goto f
bA:
	bA = 18695080
	goto bB
aj:
	a7 = c >> 1
	a8 = base.B2i32(1581 < a7)
	if a8 == 0 {
		goto bC
	}
	co = base.B2i32(uint32(a7) < 1931)
	if uint32(a7) < 1931 {
		bB = co
		bC = a8
		ak = aK
		goto i
	}
	fK = *(*float64)(unsafe.Add(a, _consts[3]))
	cp = co
	cq = a8
	cA = fK
	goto ak
bC:
	fJ = *(*float64)(unsafe.Add(a, _consts[4]))
	a9 = a7
	aw = a8
	u = fJ
	goto f
al:
	fc = base.B2i32(base.F64_lt(u, float64(0)) == 0)
	if base.F64_lt(u, float64(0)) == 0 {
		bB = fc
		bC = aw
		ak = u
		goto i
	}
	N = j + 28
	ax = j + 24
	goto am
an:
	m.StepsLeft = b - 1
	Fn350(m, c, float64(-1), N, ax)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		v = s
		w = c
		x = n
		y = N
		z = r
		A = ax
		B = g
		C = d
		D = e
		H = G
		I = u
		E = 8
		goto a
	}
	goto ao
ap:
	if s < 0 {
		goto bD
	}
	ba = s
bE:
	if uint32(ba-13) < 4294967284 {
		az = ba
		aA = c
		aB = n
		aC = N
		aD = r
		aE = ax
		aF = g
		aG = d
		aH = e
		aL = u
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bb = base.I32_rem_s(ay, int32(100))
	if ay&3 == 0 {
		goto bF
	}
bG:
	if ay < 0 {
		goto bH
	}
	fh = base.I32_rem_u_s(ay, int32(400))
	cr = fh
bI:
	cs = base.B2i32(cr == 0)
bJ:
	T = *(*int32)(unsafe.Add(a, uint32(cs*52+ba<<2)+uint32(_consts[5])))
	if n < 0 {
		goto bK
	}
	U = n
bL:
	ct = base.B2i32(U <= 0)
	if U <= 0 {
		az = U
		aA = T
		aB = ct
		aC = N
		aD = r
		aE = bb
		aF = g
		aG = d
		aH = e
		aL = u
		goto e
	}
	cu = base.B2i32(T < U)
	if T < U {
		az = cu
		aA = T
		aB = ct
		aC = N
		aD = r
		aE = bb
		aF = g
		aG = d
		aH = e
		aL = u
		goto e
	}
	ab = cu
	ac = T
	O = 6
	ad = N
	ae = r
	af = bb
	ag = g
	ah = d
	ai = e
	al = G
	am = u
	goto c
bD:
	ba = s + 13
	goto bE
bF:
	if bb != 0 {
		cs = 1
		goto bJ
	}
	goto bG
bH:
	fg = base.I32_rem_u_s(ay^-1, int32(400))
	cr = 399 - fg
	goto bI
bK:
	U = n + T + 1
	goto bL
aq:
	V = j + 28
	W = j + 16
	X = j + 24
	Y = j + 20
	Z = j + 12
	aa = j + 8
	goto ar
as:
	m.StepsLeft = b - 1
	fk = Fn351(m, c, s, n, G, V, X, Y, W, Z, aa)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		v = s
		w = c
		x = n
		y = V
		z = W
		A = X
		B = Y
		C = Z
		D = aa
		H = G
		I = ak
		E = 9
		goto a
	}
	bc = fk
	goto at
au:
	cv = base.B2i32(bc == 0)
	if bc == 0 {
		az = cv
		aA = c
		aB = n
		aC = V
		aD = W
		aE = X
		aF = Y
		aG = Z
		aH = aa
		aL = ak
		goto e
	}
	ab = cv
	ac = c
	O = 6
	ad = V
	ae = W
	af = X
	ag = Y
	ah = Z
	ai = aa
	al = G
	am = ak
	goto c
av:
	cw = aB
	goto aw
ax:
	m.G0 = j + 32
	m.StepsLeft = b
	return O
ay:
	m.StepsLeft = b - 1
	Fn8601(m, bd, 3, 4)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		v = bd
		w = bD
		x = bE
		y = bF
		z = bG
		A = bH
		B = bI
		C = bJ
		D = bK
		H = bS
		I = bT
		E = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn372(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b4, b5, b6, b7, b8, w, b9, ca, cb, cc, cd, ce, cf, i, br int32
	var T, U, B, V, bs, cg, ch, ci, cj, ck, cl, cm, g, cn, co, bt int32
	var L, e, cp, cq, bu, bv, ax, aV, ay, cr, W, bw, aW, aX, aY, cs int32
	var bx, ct, cu, aZ, a0, cv, by, cw, a1, cx, bz, X, az, cy, bA, a2 int32
	var cz, bB, bC, aA, aB, d, cA, a3, cB, cC, cD, cE, cF, Y, cG, cH int32
	var cI, cJ, cK, a4, a5, aC, bD, bE, cL, cM, cN, cO, cP, cQ, cR, bF int32
	var cS, cT, a6, bG, cU, cV, cW, a7, a8, cX, bH, cY, cZ, bI, c0, c1 int32
	var c2, c3, c4, c5, c6, Z, c7, c8, c9, bJ, bK, da, c, db, bL, h int32
	var aD, C, N, dc, dd, D, de, bM, bN, a9, E, F, df, aE, ba, bb int32
	var dg, dh, di, bO, dj, dk, aF, G, dl, bP, bQ, O, aa, dm, dn, v int32
	var do, bR, bS, bc, H, I, dp, aG, bd, be, dq, dr, ds, bT, dt, du int32
	var J, dv, bU, aH, aI, K, dw, bf, bg, dx, dy, bh, dz, P, dA, bi int32
	var bV, bW, aJ, bj, bk, bl, bm, dB, dC, ab, x, y, t, u, dD, dE int32
	var bX, bY, aK, ac, bn, ad, dF, aL, bo, bp, dG, dH, dI, bq, dJ, bZ int32
	var dK, b0, aM, dL, dM, dN, dO, Q, ae, af, ag, ah, ai, dP, dQ, dR int32
	var aj, ak, R, al, am, an, dS, dT, dU, ao, ap, S, aq, ar, as, at int32
	var au, dV, dW, dX, av, aN, aO, aP, aQ, aR, aS, aT, dY, dZ, d0, j int32
	var k, l, n, o, p, q, r, d1, d2, d3, d4, d5, d6, z, d7, d8 int32
	var d9 int32
	var ea, f, aw, aU, s float64
	var eb, b1, ec, b2, ed, ee, b3, ef int64
	A = 0
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	i = l0
	f = l1
	br = A
	T = A
	U = A
	B = A
	V = A
	bs = A
l:
	cg = m.G1
	if cg == 2 {
		goto m
	}
	g = A
n:
	cn = m.G1
	if cn == 0 {
		goto o
	}
	L = br
	e = bs
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	ax = L
	aV = T
	ay = U
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	aX = aV
	aY = V
t:
	cs = m.G1
	bx = 0
	if base.B2i32(cs == bx)|base.B2i32(g == bx) != 0 {
		goto u
	}
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	aZ = aX
	a0 = aY
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	aA = i
	aB = ax
	d = ay
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	c = aZ
B:
	db = m.G1
	if db == 0 {
		goto C
	}
	h = aA
	aD = aB
	C = B
	N = a0
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	a9 = aD
	E = C
	F = N
F:
	df = m.G1
	if df == 0 {
		goto G
	}
	bb = a9
H:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	di = m.G1
	if di == 0 {
		goto K
	}
	bO = bb
L:
	dj = m.G1
	if dj == 0 {
		goto M
	}
	bQ = bO
	O = E
	aa = F
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	bc = bQ
	H = O
	I = aa
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	be = bc
R:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	bT = be
V:
	dt = m.G1
	if dt == 0 {
		goto W
	}
	aH = h
	aI = bT
	K = d
X:
	dw = m.G1
	if dw == 0 {
		goto Y
	}
	bg = aI
Z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
ab:
	bh = bg
h:
	dz = m.G1
	if dz == 0 {
		goto ac
	}
	bV = aH
	bW = bh
ad:
	aJ = bV
	bj = bW
	bk = K
	bl = H
	bm = I
ae:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	ab = aJ
	x = bj
	y = bk
	t = bl
	u = bm
b:
	dD = m.G1
	if dD == 0 {
		goto ah
	}
	aK = ab
	ac = x
	bn = c
	ad = y
ai:
	dF = m.G1
	if dF == 0 {
		goto aj
	}
	bp = bn
ak:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
am:
	dI = m.G1
	if dI == 0 {
		goto an
	}
	bq = bp
ao:
	dJ = m.G1
	if dJ == 0 {
		goto ap
	}
	aM = aK
aq:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	dN = m.G1
	if dN == 0 {
		goto at
	}
	Q = aM
	ae = ac
	af = bq
	ag = ad
	ah = t
	ai = u
d:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
av:
	dR = m.G1
	if dR == 0 {
		goto aw
	}
	aj = Q
	ak = ae
	R = af
	al = ag
	am = ah
	an = ai
e:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 9) != 0 {
		goto ax
	}
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	ao = aj
	aw = f
	ap = ak
	S = R
	aq = al
	ar = g
	as = am
	at = an
	au = e
f:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ar == 10) != 0 {
		goto aA
	}
aB:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	av = ao
	aU = aw
	aN = ap
	aO = S
	aP = aq
	aQ = ar
	aR = as
	aS = at
	aT = au
g:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aQ == 11) != 0 {
		goto aD
	}
aE:
	d0 = m.G1
	if d0 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 36
	b8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ea = *(*float64)(unsafe.Add(a, uint32(w)+4))
	i = b9
	f = ea
	br = ca
	T = cb
	U = cc
	B = cd
	V = ce
	bs = cf
	goto l
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = r
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*float64)(unsafe.Add(a, uint32(z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = q
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 36
	m.StepsLeft = b
	return 0
m:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	g = cm
	goto n
o:
	co = m.G0
	bt = co - 16
	m.G0 = bt
	L = base.B2i32(i == 0)
	e = bt
	goto p
q:
	if L != 0 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	if i&3 != 0 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq&31 != 12 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = bu & -2
	ax = bu
	aV = bv
	ay = bv
	goto r
s:
	W = aV
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = base.B2i32(W == 17201076)
	if W == 17201076 {
		aZ = W
		a0 = bw
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if aW != 0 {
		W = aW
		goto aG
	}
	aX = aW
	aY = bw
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, ay, 17201076)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		j = i
		s = f
		k = ax
		l = aX
		n = ay
		o = B
		p = aY
		q = e
		r = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	by = i + 20
	if ax&1 == 0 {
		goto aH
	}
	a1 = by
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if i == 0 {
		goto i
	}
	if i&3 != 0 {
		goto i
	}
	X = i + 4
c:
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if az == 0 {
		goto aJ
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if cy&8220 != 0 {
		goto aK
	}
	bB = az
aL:
	bC = bB
aM:
	aA = bC
	aB = cx
	d = a1
	goto z
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	a1 = cw
	goto aI
i:
	switch i {
	case 0:
		X = 18725124
		goto c
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if i&1 != 0 {
		goto aP
	}
	bz = 18726620
aQ:
	X = bz
	goto c
aO:
	X = 18725120
	goto c
aN:
	X = 18725116
	goto c
aP:
	bz = 18725052
	goto aQ
aJ:
	bC = 0
	goto aM
aK:
	bA = az
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(bA+20)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if cz&8220 != 0 {
		bA = a2
		goto aR
	}
	bB = a2
	goto aL
A:
	a3 = 0
	cB = m.G1
	if cB == 2 {
		goto aS
	}
	a4 = aA
	a5 = 36
	aC = 17201076
	bD = a3
	bE = a3
aT:
	cL = m.G1
	if cL == 2 {
		goto aU
	}
	bF = a3
aV:
	cS = m.G1
	if cS == 0 {
		goto aW
	}
	a7 = bD
	a8 = bE
aX:
	cX = m.G1
	bH = 0
	if base.B2i32(cX == bH)|base.B2i32(bF == bH) != 0 {
		goto aY
	}
	bI = aC
aZ:
	c0 = m.G1
	if c0 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bK = 1
	da = m.G1
	if da == bK {
		j = aA
		s = f
		k = aB
		l = aZ
		n = d
		o = B
		p = a0
		q = e
		r = bK
		goto a
	}
	c = bJ
	goto B
aS:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	a4 = cG
	a5 = cH
	aC = cI
	bD = cK
	bE = cJ
	goto aT
a1:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = a7
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	bJ = 0
	goto j
aU:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bF = cR
	goto aV
aW:
	cT = m.G0
	a6 = cT - 16
	m.G0 = a6
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bG
	cU = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+328)))
	a7 = cW
	a8 = a6
	goto aX
aY:
	m.StepsLeft = b - 1
	cY = Fn4474(m, a7, a4, a5, aC)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto a1
	}
	bI = cY
	goto aZ
a0:
	m.G0 = a8 + 16
	bJ = bI
	goto j
C:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = c + 20
	aD = aB & 128
	C = bL & 1
	N = bL
	goto D
E:
	if aD != 0 {
		bQ = aD
		O = C
		aa = N
		goto N
	}
	if C == 0 {
		goto a2
	}
	D = h
a3:
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(D))) = 1
	if c == 0 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	if c&3 != 0 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de&31 != 12 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = bM & -2
	a9 = bN
	E = bM
	F = bN
	goto F
a2:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	D = dd
	goto a3
G:
	aE = a9
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 17201076 {
		bO = aE
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if ba != 0 {
		aE = ba
		goto a4
	}
	bb = ba
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, F, 17201076)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = h
		s = f
		k = bb
		l = c
		n = d
		o = E
		p = F
		q = e
		r = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if E&1 == 0 {
		goto a5
	}
	aF = h
a6:
	eb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = eb
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = b1
	ec = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = ec
	G = base.I32_wrap_i64(b1)
	dl = base.B2i32(G == 0)
	if G == 0 {
		ab = G
		x = dl
		y = d
		t = E
		u = F
		goto b
	}
	bP = base.B2i32(G&3 == 0)
	if G&3 == 0 {
		aJ = G
		bj = bP
		bk = d
		bl = E
		bm = F
		goto ae
	}
	ab = G
	x = bP
	y = d
	t = E
	u = F
	goto b
a5:
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = dk
	goto a6
O:
	if O == 0 {
		goto a7
	}
	v = h
a8:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 5335732447000657921
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(v))) = 131
	if c == 0 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	if c&3 != 0 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if do&31 != 12 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = bR & -2
	bc = bS
	H = bR
	I = bS
	goto P
a7:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	v = dn
	goto a8
Q:
	aG = bc
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 17201076 {
		bT = aG
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if bd != 0 {
		aG = bd
		goto a9
	}
	be = bd
	goto R
S:
	m.StepsLeft = b - 1
	Fn4019(m, I, 17201076)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = h
		s = f
		k = be
		l = c
		n = d
		o = H
		p = I
		q = e
		r = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if H&1 == 0 {
		goto ba
	}
	J = h
bb:
	dv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = dv
	ed = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ee
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = b3
	ef = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ef
	bU = base.I32_wrap_i64(b3)
	aH = J
	aI = base.B2i32(bU == 0)
	K = bU
	goto X
ba:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	J = du
	goto bb
Y:
	if aI != 0 {
		bh = aI
		goto h
	}
	bf = K & 3
	if bf != 0 {
		bh = bf
		goto h
	}
	bg = bf
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4467(m, c, K)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = aH
		s = f
		k = bg
		l = c
		n = K
		o = H
		p = I
		q = e
		r = 4
		goto a
	}
	goto ab
ac:
	P = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	dA = base.B2i32(P == 0)
	if P == 0 {
		ab = P
		x = dA
		y = K
		t = H
		u = I
		goto b
	}
	bi = P & 3
	if bi != 0 {
		ab = P
		x = bi
		y = K
		t = H
		u = I
		goto b
	}
	bV = P
	bW = bi
	goto ad
af:
	m.StepsLeft = b - 1
	Fn4467(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = aJ
		s = f
		k = bj
		l = c
		n = bk
		o = bl
		p = bm
		q = e
		r = 5
		goto a
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if c == 0 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	if c&3 != 0 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if dE&31 != 12 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = bX & -2
	aK = c
	ac = bY
	bn = bY
	ad = bX
	goto ai
aj:
	aL = bn
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 17201076 {
		bq = aL
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	if bo != 0 {
		aL = bo
		goto bc
	}
	bp = bo
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4019(m, ac, 17201076)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		j = aK
		s = f
		k = ac
		l = bp
		n = ad
		o = t
		p = u
		q = e
		r = 6
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bZ = aK + 20
	if ad&1 != 0 {
		goto bd
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = dK
be:
	aM = b0
	goto aq
bd:
	b0 = bZ
	goto be
ar:
	m.StepsLeft = b - 1
	Fn355(m, aM, f)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		j = aM
		s = f
		k = ac
		l = bq
		n = ad
		o = t
		p = u
		q = e
		r = 7
		goto a
	}
	goto as
at:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	m.StepsLeft = b
	return dO
au:
	m.StepsLeft = b - 1
	Fn4020(m, Q, 16871513)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = Q
		s = f
		k = ae
		l = af
		n = ag
		o = ah
		p = ai
		q = e
		r = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4020(m, R, 16871513)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = aj
		s = f
		k = ak
		l = R
		n = al
		o = am
		p = an
		q = e
		r = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn4020(m, S, 16871513)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		j = ao
		s = aw
		k = ap
		l = S
		n = aq
		o = as
		p = at
		q = au
		r = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn4020(m, av, 16871513)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = av
		s = aU
		k = aN
		l = aO
		n = aP
		o = aR
		p = aS
		q = aT
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, gr, gs, gt, gu, gv, C, gw, gx, gy, gz, gA, gB, gC, gD, v int32
	var D, dS, G, cD, V, dT, bj, gE, gF, gG, gH, gI, gJ, gK, c, gL int32
	var dU, dV, aK, W, gM, dW, cE, gN, gO, gP, gQ, gR, bk, gS, gT, gU int32
	var gV, w, o, dX, dY, gW, gX, gY, gZ, g0, g1, g2, cF, g3, dZ, X int32
	var H, g4, g5, cG, cH, Y, g6, d0, d1, cI, d2, g7, cJ, g8, cK, cL int32
	var g9, ha, bl, bm, cM, bn, hb, d3, hc, hd, d4, Z, aa, I, ab, he int32
	var d5, d6, d7, d8, hf, hg, cN, hh, d9, hi, hj, ea, eb, ec, ed, ee int32
	var hk, hl, hm, hn, ho, hp, bo, hq, hr, hs, ef, ht, x, hu, eg, cO int32
	var hv, hw, hx, hy, hz, bp, hA, hB, hC, hD, y, p, eh, ei, hE, hF int32
	var hG, hH, hI, hJ, hK, cP, hL, ej, ac, J, hM, hN, cQ, cR, ad, hO int32
	var ek, el, cS, em, hP, cT, hQ, cU, cV, hR, hS, bq, br, cW, bs, hT int32
	var en, hU, hV, eo, ae, af, K, ag, hW, ep, eq, er, es, hX, hY, cX int32
	var hZ, et, h0, h1, eu, ev, ew, ex, ey, h2, h3, h4, h5, h6, h7, bt int32
	var h8, h9, ia, ez, eA, ib, d, ic, cY, id, ie, ig, ih, ii, bu, ij int32
	var ik, il, im, z, q, eB, eC, in, io, ip, iq, ir, is, it, cZ, iu int32
	var eD, ah, L, iv, iw, c0, c1, ai, ix, eE, eF, c2, eG, iy, c3, iz int32
	var c4, c5, iA, iB, bv, bw, c6, bx, iC, eH, iD, iE, eI, aj, ak, N int32
	var al, iF, eJ, eK, eL, eM, iG, iH, c7, iI, eN, iJ, iK, eO, eP, eQ int32
	var eR, eS, iL, iM, iN, iO, iP, iQ, by, iR, iS, iT, eT, iU, t, iV int32
	var c8, iW, iX, iY, iZ, i0, bz, i1, i2, i3, i4, A, r, eU, eV, i5 int32
	var i6, i7, i8, i9, ja, jb, c9, jc, eW, am, O, jd, je, da, db, an int32
	var jf, eX, eY, dc, eZ, jg, dd, jh, de, df, ji, jj, bA, bB, dg, bC int32
	var jk, e0, jl, jm, e1, ao, ap, P, aq, jn, e2, e3, e4, e5, jo, jp int32
	var dh, jq, e6, jr, js, e7, e8, e9, fa, fb, jt, ju, jv, jw, jx, jy int32
	var bD, jz, jA, jB, fc, jC, n, jD, di, jE, jF, jG, jH, jI, bE, jJ int32
	var jK, jL, jM, B, s, fd, fe, jN, jO, jP, jQ, jR, jS, jT, dj, jU int32
	var ff, ar, Q, jV, jW, dk, dl, as, jX, fg, fh, dm, fi, jY, dn, jZ int32
	var do, dp, j0, j1, bF, bG, dq, bH, j2, fj, j3, j4, fk, at, au, R int32
	var av, j5, fl, fm, fn, fo, j6, j7, dr, j8, fp, j9, ka, fq, fr, fs int32
	var ft, fu, kb, kc, kd, ke, kf, kg, bI, kh, ki, kj, fv, kk, l, kl int32
	var km, aL, kn, fw, ko, kp, kq, ds, kr, dt, ks, kt, aM, ku, aN, kv int32
	var kw, kx, ky, kz, aw, kA, kB, kC, kD, kE, kF, du, ax, bJ, fx, bK int32
	var bL, kG, kH, kI, kJ, kK, kL, kM, aO, kN, kO, bM, bN, S, kP, fy int32
	var kQ, kR, fz, kS, kT, bO, kU, fA, kV, kW, dv, fB, kX, kY, fC, fD int32
	var kZ, bP, bQ, bR, k0, k1, k2, aP, k3, dw, k4, k5, bS, k6, k7, k8 int32
	var bT, k9, fE, bU, bV, bW, bX, bY, la, lb, lc, ld, le, lf, ay, lg int32
	var lh, li, fF, lj, az, lk, ll, lm, fG, ln, lo, aQ, lp, fH, lq, lr int32
	var ls, dx, lt, dy, lu, lv, aR, lw, aS, lx, ly, lz, lA, lB, aA, lC int32
	var lD, lE, lF, lG, lH, dz, aB, bZ, fI, b0, b1, lI, lJ, lK, lL, lM int32
	var lN, lO, aT, lP, lQ, b2, b3, T, lR, fJ, lS, lT, fK, lU, lV, b4 int32
	var lW, fL, lX, lY, dA, fM, lZ, l2, fN, fO, l3, b5, b6, b7, l4, l5 int32
	var l6, aU, l7, dB, l8, l9, b8, ma, mb, mc, b9, md, fP, ca, cb, cc int32
	var cd, ce, me, mf, mg, mh, mi, mj, aC, mk, ml, mm, fQ, mn, u, mo int32
	var mp, mq, fR, mr, cf, ms, mt, aV, mu, fS, mv, mw, mx, dC, my, dD int32
	var mz, mA, aW, mB, aX, mC, mD, mE, mF, mG, aD, mH, mI, mJ, mK, mL int32
	var mM, dE, aE, cg, fT, ch, ci, mN, mO, mP, mQ, mR, mS, mT, aY, mU int32
	var mV, cj, ck, U, mW, fU, mX, mY, fV, mZ, m0, cl, m1, fW, m2, m3 int32
	var dF, fX, m4, m5, fY, fZ, m6, cm, cn, co, m7, m8, m9, aZ, na, dG int32
	var nb, nc, cp, nd, ne, nf, cq, ng, f0, cr, cs, ct, cu, cv, nh, ni int32
	var nj, nk, nl, nm, aF, nn, no, np, f1, nq, cw, nr, ns, nt, f2, f3 int32
	var a0, nu, cx, nv, nw, a1, nx, f4, ny, nz, nA, dH, nB, dI, nC, nD int32
	var a2, nE, a3, nF, nG, nH, nI, nJ, a4, nK, nL, nM, nN, nO, aG, dJ int32
	var f5, dK, dL, nP, nQ, nR, nS, nT, nU, nV, aH, nW, nX, f6, a5, nY int32
	var f7, f8, nZ, n0, aI, n1, n2, a6, n3, f9, n4, n5, ga, n6, dM, n7 int32
	var a7, n8, gb, a8, gc, n9, gd, oa, ob, oc, ge, cy, od, oe, gf, of int32
	var og, cz, oh, oi, oj, gg, ok, a9, ba, bb, bc, ol, om, on, oo, op int32
	var oq, bd, or, os, ot, gh, ou, cA, ov, ow, ox, gi, gj, be, oy, dN int32
	var oz, oA, bf, oB, gk, oC, oD, oE, dO, oF, dP, oG, oH, cB, oI, oJ int32
	var oK, gl, oL, oM, bg, oN, gm, oO, oP, oQ, dQ, oR, dR, oS, oT, bh int32
	var aJ, bi, oU, oV, oW, cC, oX, oY, oZ, gn, gp, o0, gq, o1, o2, o3 int32
	var o4, o5, e, f, g, h, i, j, k, o6, o7, o8, o9, pa, pb, E int32
	var pc, pd, pe int32
	_ = o3
	F = 0
	gr = m.G1
	if gr == 2 {
		goto C
	}
	v = l0
	D = l1
	dS = F
	G = F
	cD = F
	V = F
	dT = F
	bj = F
D:
	gE = m.G1
	if gE == 2 {
		goto E
	}
	c = F
F:
	gL = m.G1
	if gL == 0 {
		goto G
	}
	aK = dS
	W = dT
H:
	gM = m.G1
	dW = 0
	if base.B2i32(gM == dW)|base.B2i32(c == dW) != 0 {
		goto I
	}
	x = cD
J:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(c == 1) != 0 {
		goto K
	}
	d = bj
L:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(c == 2) != 0 {
		goto M
	}
	t = aK
N:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(c == 3) != 0 {
		goto O
	}
	n = V
P:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 4) != 0 {
		goto Q
	}
	l = v
R:
	kl = m.G1
	if kl == 0 {
		goto S
	}
	aL = G
T:
	kn = m.G1
	if aL != 0 {
		goto U
	}
	fw = 1
V:
	if fw != 0 {
		goto W
	}
	dt = aL
X:
	ks = m.G1
	if ks == 0 {
		goto Y
	}
	aM = dt
Z:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(c == 6) != 0 {
		goto aa
	}
	az = x
ab:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(c == 7) != 0 {
		goto ac
	}
	fG = aM
ad:
	ln = m.G1
	if ln == 0 {
		goto ae
	}
	aQ = fG
af:
	lp = m.G1
	if aQ != 0 {
		goto ag
	}
	fH = 1
ah:
	if fH != 0 {
		goto ai
	}
	dy = aQ
aj:
	lu = m.G1
	if lu == 0 {
		goto ak
	}
	aR = dy
al:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(c == 9) != 0 {
		goto am
	}
	u = az
an:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(c == 10) != 0 {
		goto ao
	}
	fR = aR
ap:
	mr = m.G1
	if mr != 0 {
		goto aq
	}
	cf = base.B2i32(t == 2)
ar:
	ms = m.G1
	if ms == 0 {
		goto as
	}
	aV = cf
at:
	mu = m.G1
	if aV != 0 {
		goto au
	}
	fS = 1
av:
	if fS != 0 {
		goto aw
	}
	dD = aV
ax:
	mz = m.G1
	if mz == 0 {
		goto ay
	}
	aW = dD
az:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(c == 12) != 0 {
		goto aA
	}
	cw = t
aB:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(c == 13) != 0 {
		goto aC
	}
	f2 = cw
aD:
	f3 = f2
	a0 = aW
aE:
	nu = m.G1
	if nu != 0 {
		goto aF
	}
	cx = base.B2i32(n == 2)
aG:
	nv = m.G1
	if nv == 0 {
		goto aH
	}
	a1 = cx
aI:
	nx = m.G1
	if a1 != 0 {
		goto aJ
	}
	f4 = 1
aK:
	if f4 != 0 {
		goto aL
	}
	dI = a1
aM:
	nC = m.G1
	if nC == 0 {
		goto aN
	}
	a2 = dI
aO:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(c == 15) != 0 {
		goto aP
	}
	cA = a0
aQ:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(c == 16) != 0 {
		goto aR
	}
	gi = a2
aS:
	gj = gi
	be = cA
aT:
	oy = m.G1
	if oy != 0 {
		goto aU
	}
	dN = base.B2i32(l == 2)
aV:
	oz = m.G1
	if oz == 0 {
		goto aW
	}
	bf = dN
aX:
	oB = m.G1
	if bf != 0 {
		goto aY
	}
	gk = 1
aZ:
	if gk != 0 {
		goto a0
	}
	dP = bf
a1:
	oG = m.G1
	if oG == 0 {
		goto a2
	}
	cB = dP
a3:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(c == 18) != 0 {
		goto a4
	}
	gl = cB
a5:
	oL = m.G1
	if oL == 0 {
		goto a6
	}
	bg = gl
a7:
	oN = m.G1
	if bg != 0 {
		goto a8
	}
	gm = 1
a9:
	if gm != 0 {
		goto ba
	}
	dR = bg
bb:
	oS = m.G1
	if oS == 0 {
		goto bc
	}
	bh = dR
	aJ = be
	bi = n
bd:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(c == 20) != 0 {
		goto be
	}
	cC = l
bf:
	oX = m.G1
	oY = m.G1
	if oY != 0 {
		goto bg
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gn = base.B2i32(oZ == 0)
bh:
	if gn != 0 {
		goto bi
	}
	gp = 1
bj:
	if gp != 0 {
		goto bk
	}
bl:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(c == 22) != 0 {
		goto bm
	}
k:
	o5 = m.G1
	if o5 == 0 {
		goto bn
	}
bo:
	m.StepsLeft = b
	return
C:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 32
	gv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(C)))
	gx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = gw
	D = gD
	dS = gx
	G = gy
	cD = gz
	V = gB
	dT = gA
	bj = gC
	goto D
a:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = k
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = j
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 32
	m.StepsLeft = b
	return
E:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	c = gK
	goto F
G:
	dU = m.G0
	dV = dU - 16
	m.G0 = dV
	aK = dU
	W = dV
	goto H
I:
	cE = 0
	gN = m.G1
	if gN == 2 {
		goto bp
	}
	w = 1
	o = v
	dX = cE
	dY = cE
bq:
	gW = m.G1
	if gW == 2 {
		goto br
	}
	cF = cE
bs:
	g3 = m.G1
	if g3 == 0 {
		goto bt
	}
	X = dX
	H = dY
bu:
	g4 = m.G1
	if g4 == 0 {
		goto bv
	}
	bl = w
	bm = o
	cM = X
	bn = H
bw:
	hb = m.G1
	d3 = 0
	if base.B2i32(hb == d3)|base.B2i32(cF == d3) != 0 {
		goto bx
	}
	d4 = cM
by:
	Z = bl
	aa = bm
	I = d4
	ab = bn
b:
	he = m.G1
	if he == 0 {
		goto bz
	}
	d5 = Z
	d6 = aa
	d7 = I
	d8 = ab
bA:
	hf = m.G1
	if hf == 0 {
		goto bB
	}
	cN = d5
bC:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(cF == 1) != 0 {
		goto bD
	}
bE:
	hj = m.G1
	if hj == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ht = m.G1
	if ht == 1 {
		e = v
		f = aK
		g = G
		h = cD
		i = V
		j = bj
		k = 0
		goto a
	}
	x = ef
	goto J
bp:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 16
	gR = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bk)))
	gT = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	w = gS
	o = gV
	dX = gT
	dY = gU
	goto bq
m:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ee
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ea
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ed
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	ef = 0
	goto l
br:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cF = g2
	goto bs
bt:
	dZ = 2
	X = dZ
	H = base.B2i32(o == dZ)
	goto bu
bv:
	if H != 0 {
		Z = w
		aa = o
		I = X
		ab = H
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if g5 == 0 {
		d5 = w
		d6 = o
		d7 = X
		d8 = H
		goto bA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if cG <= w {
		Z = w
		aa = o
		I = X
		ab = H
		goto b
	}
	if w < 0 {
		goto bG
	}
	Y = w
bH:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if g6&32 == 0 {
		goto bI
	}
	d2 = 2
	g7 = *(*int32)(unsafe.Add(a, uint32(o+44)))
	cJ = *(*int32)(unsafe.Add(a, uint32(g7+Y<<(uint(d2)%32))))
	if cJ == -1 {
		Z = Y
		aa = o
		I = d2
		ab = cJ
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o+48)))
	cK = cJ
	cL = g8
bJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ha = *(*int32)(unsafe.Add(a, uint32(cL+Y<<2)))
	bl = ha - cK
	bm = g9
	cM = cL
	bn = cK
	goto bw
bG:
	cH = w + cG
	if cH <= 0 {
		Z = cH
		aa = o
		I = X
		ab = H
		goto b
	}
	Y = cH
	goto bH
bI:
	d0 = 2
	d1 = o + 36
	cI = *(*int32)(unsafe.Add(a, uint32(d1+Y<<(uint(d0)%32))))
	if cI == -1 {
		Z = Y
		aa = o
		I = d0
		ab = cI
		goto b
	}
	cK = cI
	cL = d1 + cG<<2
	goto bJ
bx:
	m.StepsLeft = b - 1
	hc = Fn7621(m, bm, bn, bl)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		ea = bl
		eb = bm
		ec = cM
		ed = bn
		ee = 0
		goto m
	}
	d4 = hc
	goto by
bz:
	ef = I
	goto l
bB:
	hg = *(*int32)(unsafe.Add(a, _consts[7]))
	cN = hg
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn3993(m, cN, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	hi = m.G1
	if hi == d9 {
		ea = cN
		eb = d6
		ec = d7
		ed = d8
		ee = d9
		goto m
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eg = 2
	cO = 0
	hv = m.G1
	if hv == eg {
		goto bK
	}
	y = eg
	p = v
	eh = cO
	ei = cO
bL:
	hE = m.G1
	if hE == 2 {
		goto bM
	}
	cP = cO
bN:
	hL = m.G1
	if hL == 0 {
		goto bO
	}
	ac = eh
	J = ei
bP:
	hM = m.G1
	if hM == 0 {
		goto bQ
	}
	bq = y
	br = p
	cW = ac
	bs = J
bR:
	hT = m.G1
	en = 0
	if base.B2i32(hT == en)|base.B2i32(cP == en) != 0 {
		goto bS
	}
	eo = cW
bT:
	ae = bq
	af = br
	K = eo
	ag = bs
c:
	hW = m.G1
	if hW == 0 {
		goto bU
	}
	ep = ae
	eq = af
	er = K
	es = ag
bV:
	hX = m.G1
	if hX == 0 {
		goto bW
	}
	cX = ep
bX:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(cP == 1) != 0 {
		goto bY
	}
bZ:
	h1 = m.G1
	if h1 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = 1
	ib = m.G1
	if ib == eA {
		e = v
		f = aK
		g = G
		h = x
		i = V
		j = bj
		k = eA
		goto a
	}
	d = ez
	goto L
bK:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 16
	hz = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bp)))
	hB = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	y = hA
	p = hD
	eh = hB
	ei = hC
	goto bL
o:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = ey
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = eu
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ex
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	ez = 0
	goto n
bM:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	cP = hK
	goto bN
bO:
	ej = 2
	ac = ej
	J = base.B2i32(p == ej)
	goto bP
bQ:
	if J != 0 {
		ae = y
		af = p
		K = ac
		ag = J
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if hN == 0 {
		ep = y
		eq = p
		er = ac
		es = J
		goto bV
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if cQ <= y {
		ae = y
		af = p
		K = ac
		ag = J
		goto c
	}
	if y < 0 {
		goto b1
	}
	ad = y
b2:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if hO&32 == 0 {
		goto b3
	}
	em = 2
	hP = *(*int32)(unsafe.Add(a, uint32(p+44)))
	cT = *(*int32)(unsafe.Add(a, uint32(hP+ad<<(uint(em)%32))))
	if cT == -1 {
		ae = ad
		af = p
		K = em
		ag = cT
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(p+48)))
	cU = cT
	cV = hQ
b4:
	hR = *(*int32)(unsafe.Add(a, uint32(p+12)))
	hS = *(*int32)(unsafe.Add(a, uint32(cV+ad<<2)))
	bq = hS - cU
	br = hR
	cW = cV
	bs = cU
	goto bR
b1:
	cR = y + cQ
	if cR <= 0 {
		ae = cR
		af = p
		K = ac
		ag = J
		goto c
	}
	ad = cR
	goto b2
b3:
	ek = 2
	el = p + 36
	cS = *(*int32)(unsafe.Add(a, uint32(el+ad<<(uint(ek)%32))))
	if cS == -1 {
		ae = ad
		af = p
		K = ek
		ag = cS
		goto c
	}
	cU = cS
	cV = el + cQ<<2
	goto b4
bS:
	m.StepsLeft = b - 1
	hU = Fn7621(m, br, bs, bq)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		eu = bq
		ev = br
		ew = cW
		ex = bs
		ey = 0
		goto o
	}
	eo = hU
	goto bT
bU:
	ez = K
	goto n
bW:
	hY = *(*int32)(unsafe.Add(a, _consts[7]))
	cX = hY
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3993(m, cX, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	et = 1
	h0 = m.G1
	if h0 == et {
		eu = cX
		ev = eq
		ew = er
		ex = es
		ey = et
		goto o
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cY = 0
	id = m.G1
	if id == 2 {
		goto b5
	}
	z = 3
	q = v
	eB = cY
	eC = cY
b6:
	in = m.G1
	if in == 2 {
		goto b7
	}
	cZ = cY
b8:
	iu = m.G1
	if iu == 0 {
		goto b9
	}
	ah = eB
	L = eC
ca:
	iv = m.G1
	if iv == 0 {
		goto cb
	}
	bv = z
	bw = q
	c6 = ah
	bx = L
cc:
	iC = m.G1
	eH = 0
	if base.B2i32(iC == eH)|base.B2i32(cZ == eH) != 0 {
		goto cd
	}
	eI = c6
ce:
	aj = bv
	ak = bw
	N = eI
	al = bx
d:
	iF = m.G1
	if iF == 0 {
		goto cf
	}
	eJ = aj
	eK = ak
	eL = N
	eM = al
cg:
	iG = m.G1
	if iG == 0 {
		goto ch
	}
	c7 = eJ
ci:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(cZ == 1) != 0 {
		goto cj
	}
ck:
	iK = m.G1
	if iK == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iU = m.G1
	if iU == 1 {
		e = v
		f = aK
		g = G
		h = x
		i = V
		j = d
		k = 2
		goto a
	}
	t = eT
	goto N
b5:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 16
	ii = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(bu)))
	ik = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	im = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	z = ij
	q = im
	eB = ik
	eC = il
	goto b6
q:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = eS
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(by))) = eO
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = eR
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 16
	eT = 0
	goto p
b7:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	cZ = it
	goto b8
b9:
	eD = 2
	ah = eD
	L = base.B2i32(q == eD)
	goto ca
cb:
	if L != 0 {
		aj = z
		ak = q
		N = ah
		al = L
		goto d
	}
	iw = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if iw == 0 {
		eJ = z
		eK = q
		eL = ah
		eM = L
		goto cg
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if c0 <= z {
		aj = z
		ak = q
		N = ah
		al = L
		goto d
	}
	if z < 0 {
		goto cm
	}
	ai = z
cn:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ix&32 == 0 {
		goto co
	}
	eG = 2
	iy = *(*int32)(unsafe.Add(a, uint32(q+44)))
	c3 = *(*int32)(unsafe.Add(a, uint32(iy+ai<<(uint(eG)%32))))
	if c3 == -1 {
		aj = ai
		ak = q
		N = eG
		al = c3
		goto d
	}
	iz = *(*int32)(unsafe.Add(a, uint32(q+48)))
	c4 = c3
	c5 = iz
cp:
	iA = *(*int32)(unsafe.Add(a, uint32(q+12)))
	iB = *(*int32)(unsafe.Add(a, uint32(c5+ai<<2)))
	bv = iB - c4
	bw = iA
	c6 = c5
	bx = c4
	goto cc
cm:
	c1 = z + c0
	if c1 <= 0 {
		aj = c1
		ak = q
		N = ah
		al = L
		goto d
	}
	ai = c1
	goto cn
co:
	eE = 2
	eF = q + 36
	c2 = *(*int32)(unsafe.Add(a, uint32(eF+ai<<(uint(eE)%32))))
	if c2 == -1 {
		aj = ai
		ak = q
		N = eE
		al = c2
		goto d
	}
	c4 = c2
	c5 = eF + c0<<2
	goto cp
cd:
	m.StepsLeft = b - 1
	iD = Fn7621(m, bw, bx, bv)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		eO = bv
		eP = bw
		eQ = c6
		eR = bx
		eS = 0
		goto q
	}
	eI = iD
	goto ce
cf:
	eT = N
	goto p
ch:
	iH = *(*int32)(unsafe.Add(a, _consts[7]))
	c7 = iH
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3993(m, c7, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	eN = 1
	iJ = m.G1
	if iJ == eN {
		eO = c7
		eP = eK
		eQ = eL
		eR = eM
		eS = eN
		goto q
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	c8 = 0
	iW = m.G1
	if iW == 2 {
		goto cq
	}
	A = 4
	r = v
	eU = c8
	eV = c8
cr:
	i5 = m.G1
	if i5 == 2 {
		goto cs
	}
	c9 = c8
ct:
	jc = m.G1
	if jc == 0 {
		goto cu
	}
	am = eU
	O = eV
cv:
	jd = m.G1
	if jd == 0 {
		goto cw
	}
	bA = A
	bB = r
	dg = am
	bC = O
cx:
	jk = m.G1
	e0 = 0
	if base.B2i32(jk == e0)|base.B2i32(c9 == e0) != 0 {
		goto cy
	}
	e1 = dg
cz:
	ao = bA
	ap = bB
	P = e1
	aq = bC
e:
	jn = m.G1
	if jn == 0 {
		goto cA
	}
	e2 = ao
	e3 = ap
	e4 = P
	e5 = aq
cB:
	jo = m.G1
	if jo == 0 {
		goto cC
	}
	dh = e2
cD:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(c9 == 1) != 0 {
		goto cE
	}
cF:
	js = m.G1
	if js == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jC = m.G1
	if jC == 1 {
		e = v
		f = t
		g = G
		h = x
		i = V
		j = d
		k = 3
		goto a
	}
	n = fc
	goto P
cq:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 16
	i0 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	i2 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	A = i1
	r = i4
	eU = i2
	eV = i3
	goto cr
s:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = fb
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = e7
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = fa
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 16
	fc = 0
	goto r
cs:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	c9 = jb
	goto ct
cu:
	eW = 2
	am = eW
	O = base.B2i32(r == eW)
	goto cv
cw:
	if O != 0 {
		ao = A
		ap = r
		P = am
		aq = O
		goto e
	}
	je = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if je == 0 {
		e2 = A
		e3 = r
		e4 = am
		e5 = O
		goto cB
	}
	da = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if da <= A {
		ao = A
		ap = r
		P = am
		aq = O
		goto e
	}
	if A < 0 {
		goto cH
	}
	an = A
cI:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if jf&32 == 0 {
		goto cJ
	}
	eZ = 2
	jg = *(*int32)(unsafe.Add(a, uint32(r+44)))
	dd = *(*int32)(unsafe.Add(a, uint32(jg+an<<(uint(eZ)%32))))
	if dd == -1 {
		ao = an
		ap = r
		P = eZ
		aq = dd
		goto e
	}
	jh = *(*int32)(unsafe.Add(a, uint32(r+48)))
	de = dd
	df = jh
cK:
	ji = *(*int32)(unsafe.Add(a, uint32(r+12)))
	jj = *(*int32)(unsafe.Add(a, uint32(df+an<<2)))
	bA = jj - de
	bB = ji
	dg = df
	bC = de
	goto cx
cH:
	db = A + da
	if db <= 0 {
		ao = db
		ap = r
		P = am
		aq = O
		goto e
	}
	an = db
	goto cI
cJ:
	eX = 2
	eY = r + 36
	dc = *(*int32)(unsafe.Add(a, uint32(eY+an<<(uint(eX)%32))))
	if dc == -1 {
		ao = an
		ap = r
		P = eX
		aq = dc
		goto e
	}
	de = dc
	df = eY + da<<2
	goto cK
cy:
	m.StepsLeft = b - 1
	jl = Fn7621(m, bB, bC, bA)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		e7 = bA
		e8 = bB
		e9 = dg
		fa = bC
		fb = 0
		goto s
	}
	e1 = jl
	goto cz
cA:
	fc = P
	goto r
cC:
	jp = *(*int32)(unsafe.Add(a, _consts[7]))
	dh = jp
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3993(m, dh, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	jr = m.G1
	if jr == e6 {
		e7 = dh
		e8 = e3
		e9 = e4
		fa = e5
		fb = e6
		goto s
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	di = 0
	jE = m.G1
	if jE == 2 {
		goto cL
	}
	B = 5
	s = v
	fd = di
	fe = di
cM:
	jN = m.G1
	if jN == 2 {
		goto cN
	}
	dj = di
cO:
	jU = m.G1
	if jU == 0 {
		goto cP
	}
	ar = fd
	Q = fe
cQ:
	jV = m.G1
	if jV == 0 {
		goto cR
	}
	bF = B
	bG = s
	dq = ar
	bH = Q
cS:
	j2 = m.G1
	fj = 0
	if base.B2i32(j2 == fj)|base.B2i32(dj == fj) != 0 {
		goto cT
	}
	fk = dq
cU:
	at = bF
	au = bG
	R = fk
	av = bH
f:
	j5 = m.G1
	if j5 == 0 {
		goto cV
	}
	fl = at
	fm = au
	fn = R
	fo = av
cW:
	j6 = m.G1
	if j6 == 0 {
		goto cX
	}
	dr = fl
cY:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(dj == 1) != 0 {
		goto cZ
	}
c0:
	ka = m.G1
	if ka == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kk = m.G1
	if kk == 1 {
		e = v
		f = t
		g = G
		h = x
		i = n
		j = d
		k = 4
		goto a
	}
	l = fv
	goto R
cL:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 16
	jI = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	jK = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	B = jJ
	s = jM
	fd = jK
	fe = jL
	goto cM
u:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = fu
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fq
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = ft
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 16
	fv = 0
	goto t
cN:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dj = jT
	goto cO
cP:
	ff = 2
	ar = ff
	Q = base.B2i32(s == ff)
	goto cQ
cR:
	if Q != 0 {
		at = B
		au = s
		R = ar
		av = Q
		goto f
	}
	jW = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if jW == 0 {
		fl = B
		fm = s
		fn = ar
		fo = Q
		goto cW
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if dk <= B {
		at = B
		au = s
		R = ar
		av = Q
		goto f
	}
	if B < 0 {
		goto c2
	}
	as = B
c3:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if jX&32 == 0 {
		goto c4
	}
	fi = 2
	jY = *(*int32)(unsafe.Add(a, uint32(s+44)))
	dn = *(*int32)(unsafe.Add(a, uint32(jY+as<<(uint(fi)%32))))
	if dn == -1 {
		at = as
		au = s
		R = fi
		av = dn
		goto f
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(s+48)))
	do = dn
	dp = jZ
c5:
	j0 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	j1 = *(*int32)(unsafe.Add(a, uint32(dp+as<<2)))
	bF = j1 - do
	bG = j0
	dq = dp
	bH = do
	goto cS
c2:
	dl = B + dk
	if dl <= 0 {
		at = dl
		au = s
		R = ar
		av = Q
		goto f
	}
	as = dl
	goto c3
c4:
	fg = 2
	fh = s + 36
	dm = *(*int32)(unsafe.Add(a, uint32(fh+as<<(uint(fg)%32))))
	if dm == -1 {
		at = as
		au = s
		R = fg
		av = dm
		goto f
	}
	do = dm
	dp = fh + dk<<2
	goto c5
cT:
	m.StepsLeft = b - 1
	j3 = Fn7621(m, bG, bH, bF)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		fq = bF
		fr = bG
		fs = dq
		ft = bH
		fu = 0
		goto u
	}
	fk = j3
	goto cU
cV:
	fv = R
	goto t
cX:
	j7 = *(*int32)(unsafe.Add(a, _consts[7]))
	dr = j7
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3993(m, dr, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	fp = 1
	j9 = m.G1
	if j9 == fp {
		fq = dr
		fr = fm
		fs = fn
		ft = fo
		fu = fp
		goto u
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	km = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = km
	goto T
U:
	fw = kn
	goto V
W:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(c == 5) != 0 {
		goto c6
	}
	ds = aL
c7:
	kr = m.G1
	if kr == 0 {
		goto c8
	}
c9:
	dt = ds
	goto X
c6:
	m.StepsLeft = b - 1
	kp = Fn7939(m, 16820343, 4)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		e = l
		f = t
		g = aL
		h = x
		i = n
		j = d
		k = 5
		goto a
	}
	ds = kp
	goto c7
c8:
	*(*int32)(unsafe.Add(a, _consts[8])) = ds
	goto c9
Y:
	m.StepsLeft = b - 1
	kt = Fn7945(m, dt)
	a = m.M
	b = m.StepsLeft
	aM = kt
	goto Z
aa:
	aN = 0
	kv = m.G1
	if kv == 2 {
		goto da
	}
	du = x
	ax = 10
	bJ = aN
	fx = aN
	bK = aN
	bL = aN
db:
	kG = m.G1
	if kG == 2 {
		goto dc
	}
	aO = aN
dd:
	kN = m.G1
	if kN == 0 {
		goto de
	}
	bN = du
	S = fx
df:
	kP = m.G1
	fy = 0
	if base.B2i32(kP == fy)|base.B2i32(aO == fy) != 0 {
		goto dg
	}
	fz = bN
dh:
	kS = m.G1
	if kS == 0 {
		goto di
	}
	bO = fz
dj:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(aO == 1) != 0 {
		goto dk
	}
dl:
	kW = m.G1
	if kW == 0 {
		goto dm
	}
	bP = bO
	bQ = bK
	bR = bL
dn:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(aO == 2) != 0 {
		goto do
	}
	aP = bP
dp:
	k3 = m.G1
	if k3 != 0 {
		goto dq
	}
	dw = base.B2i32(bJ == 0)
dr:
	k4 = m.G1
	if k4 == 0 {
		goto ds
	}
	bS = aP
dt:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(aO == 3) != 0 {
		goto du
	}
dv:
	k8 = m.G1
	if k8 == 0 {
		goto dw
	}
	bT = bS
v:
	k9 = m.G1
	if k9 == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lj = m.G1
	if lj == 1 {
		e = l
		f = t
		g = aM
		h = x
		i = n
		j = d
		k = 6
		goto a
	}
	az = fF
	goto ab
da:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 24
	kz = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(aw)))
	kB = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	kF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	du = kA
	ax = kF
	bJ = kB
	fx = kC
	bK = kD
	bL = kE
	goto db
h:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = bY
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = bX
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 24
	fF = 0
	goto w
dc:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	aO = kM
	goto dd
de:
	kO = m.G0
	bM = kO - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = du
	bN = bM + 12
	S = bM
	goto df
dg:
	m.StepsLeft = b - 1
	kQ = Fn7606(m, bN)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		bU = bN
		bV = ax
		bW = bK
		bX = bL
		bY = 0
		goto h
	}
	fz = kQ
	goto dh
di:
	kT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bO = kT
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn7610(m, bO)
	a = m.M
	b = m.StepsLeft
	fA = 1
	kV = m.G1
	if kV == fA {
		bU = bO
		bV = ax
		bW = bK
		bX = bL
		bY = fA
		goto h
	}
	goto dl
dm:
	dv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fB = dv + 16
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+1)))
	if kX&32 != 0 {
		goto dy
	}
	fC = fB
dz:
	if bJ != 0 {
		goto dA
	}
	fD = S + 8
dB:
	kZ = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	bP = kZ
	bQ = fC
	bR = fD
	goto dn
dy:
	kY = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = kY
	goto dz
dA:
	fD = 0
	goto dB
do:
	m.StepsLeft = b - 1
	k1 = Fn3281(m, bQ, bP, bR, 0, ax, 7)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		bU = bP
		bV = ax
		bW = bQ
		bX = bR
		bY = 2
		goto h
	}
	aP = k1
	goto dp
dq:
	dw = ax
	goto dr
ds:
	if dw != 0 {
		bT = aP
		goto v
	}
	if aP != 2 {
		bT = aP
		goto v
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bS = k5
	goto dt
du:
	m.StepsLeft = b - 1
	Fn3286(m, bS)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		bU = bS
		bV = dw
		bW = bQ
		bX = bR
		bY = 3
		goto h
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.G0 = S + 16
	if bT == 2 {
		goto dC
	}
	fE = bT
dD:
	fF = fE
	goto w
dC:
	fE = 1
	goto dD
ac:
	m.StepsLeft = b - 1
	ll = Fn4775(m, D, aM, az)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		e = l
		f = t
		g = aM
		h = az
		i = n
		j = d
		k = 7
		goto a
	}
	fG = ll
	goto ad
ae:
	lo = *(*int32)(unsafe.Add(a, _consts[9]))
	aQ = lo
	goto af
ag:
	fH = lp
	goto ah
ai:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(c == 8) != 0 {
		goto dE
	}
	dx = aQ
dF:
	lt = m.G1
	if lt == 0 {
		goto dG
	}
dH:
	dy = dx
	goto aj
dE:
	m.StepsLeft = b - 1
	lr = Fn7939(m, 16844650, 3)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		e = l
		f = t
		g = aQ
		h = az
		i = n
		j = d
		k = 8
		goto a
	}
	dx = lr
	goto dF
dG:
	*(*int32)(unsafe.Add(a, _consts[9])) = dx
	goto dH
ak:
	m.StepsLeft = b - 1
	lv = Fn7945(m, dy)
	a = m.M
	b = m.StepsLeft
	aR = lv
	goto al
am:
	aS = 0
	lx = m.G1
	if lx == 2 {
		goto dI
	}
	dz = d
	aB = 10
	bZ = aS
	fI = aS
	b0 = aS
	b1 = aS
dJ:
	lI = m.G1
	if lI == 2 {
		goto dK
	}
	aT = aS
dL:
	lP = m.G1
	if lP == 0 {
		goto dM
	}
	b3 = dz
	T = fI
dN:
	lR = m.G1
	fJ = 0
	if base.B2i32(lR == fJ)|base.B2i32(aT == fJ) != 0 {
		goto dO
	}
	fK = b3
dP:
	lU = m.G1
	if lU == 0 {
		goto dQ
	}
	b4 = fK
dR:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(aT == 1) != 0 {
		goto dS
	}
dT:
	lY = m.G1
	if lY == 0 {
		goto dU
	}
	b5 = b4
	b6 = b0
	b7 = b1
dV:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(aT == 2) != 0 {
		goto dW
	}
	aU = b5
dX:
	l7 = m.G1
	if l7 != 0 {
		goto dY
	}
	dB = base.B2i32(bZ == 0)
dZ:
	l8 = m.G1
	if l8 == 0 {
		goto d0
	}
	b8 = aU
d1:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(aT == 3) != 0 {
		goto d2
	}
d3:
	mc = m.G1
	if mc == 0 {
		goto d4
	}
	b9 = b8
x:
	md = m.G1
	if md == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mn = m.G1
	if mn == 1 {
		e = l
		f = t
		g = aR
		h = az
		i = n
		j = d
		k = 9
		goto a
	}
	u = fQ
	goto an
dI:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 24
	lB = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(lB)))
	lC = *(*int32)(unsafe.Add(a, uint32(aA)))
	lD = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	lF = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dz = lC
	aB = lH
	bZ = lD
	fI = lE
	b0 = lF
	b1 = lG
	goto dJ
i:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = ce
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ca
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = cd
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 24
	fQ = 0
	goto y
dK:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	aT = lO
	goto dL
dM:
	lQ = m.G0
	b2 = lQ - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = dz
	b3 = b2 + 12
	T = b2
	goto dN
dO:
	m.StepsLeft = b - 1
	lS = Fn7606(m, b3)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		ca = b3
		cb = aB
		cc = b0
		cd = b1
		ce = 0
		goto i
	}
	fK = lS
	goto dP
dQ:
	lV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	b4 = lV
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn7610(m, b4)
	a = m.M
	b = m.StepsLeft
	fL = 1
	lX = m.G1
	if lX == fL {
		ca = b4
		cb = aB
		cc = b0
		cd = b1
		ce = fL
		goto i
	}
	goto dT
dU:
	dA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fM = dA + 16
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+1)))
	if lZ&32 != 0 {
		goto d6
	}
	fN = fM
d7:
	if bZ != 0 {
		goto d8
	}
	fO = T + 8
d9:
	l3 = *(*int32)(unsafe.Add(a, uint32(dA+12)))
	b5 = l3
	b6 = fN
	b7 = fO
	goto dV
d6:
	l2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = l2
	goto d7
d8:
	fO = 0
	goto d9
dW:
	m.StepsLeft = b - 1
	l5 = Fn3281(m, b6, b5, b7, 0, aB, 7)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		ca = b5
		cb = aB
		cc = b6
		cd = b7
		ce = 2
		goto i
	}
	aU = l5
	goto dX
dY:
	dB = aB
	goto dZ
d0:
	if dB != 0 {
		b9 = aU
		goto x
	}
	if aU != 2 {
		b9 = aU
		goto x
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	b8 = l9
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn3286(m, b8)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		ca = b8
		cb = dB
		cc = b6
		cd = b7
		ce = 3
		goto i
	}
	goto d3
d4:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	m.G0 = T + 16
	if b9 == 2 {
		goto ea
	}
	fP = b9
eb:
	fQ = fP
	goto y
ea:
	fP = 1
	goto eb
ao:
	m.StepsLeft = b - 1
	mp = Fn4775(m, D, aR, u)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		e = l
		f = t
		g = aR
		h = u
		i = n
		j = d
		k = 10
		goto a
	}
	fR = mp
	goto ap
aq:
	cf = fR
	goto ar
as:
	if cf != 0 {
		f3 = t
		a0 = cf
		goto aE
	}
	mt = *(*int32)(unsafe.Add(a, _consts[10]))
	aV = mt
	goto at
au:
	fS = mu
	goto av
aw:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(c == 11) != 0 {
		goto ec
	}
	dC = aV
ed:
	my = m.G1
	if my == 0 {
		goto ee
	}
ef:
	dD = dC
	goto ax
ec:
	m.StepsLeft = b - 1
	mw = Fn7939(m, 16908399, 3)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		e = l
		f = t
		g = aV
		h = u
		i = n
		j = d
		k = 11
		goto a
	}
	dC = mw
	goto ed
ee:
	*(*int32)(unsafe.Add(a, _consts[10])) = dC
	goto ef
ay:
	m.StepsLeft = b - 1
	mA = Fn7945(m, dD)
	a = m.M
	b = m.StepsLeft
	aW = mA
	goto az
aA:
	aX = 0
	mC = m.G1
	if mC == 2 {
		goto eg
	}
	dE = t
	aE = 10
	cg = aX
	fT = aX
	ch = aX
	ci = aX
eh:
	mN = m.G1
	if mN == 2 {
		goto ei
	}
	aY = aX
ej:
	mU = m.G1
	if mU == 0 {
		goto ek
	}
	ck = dE
	U = fT
el:
	mW = m.G1
	fU = 0
	if base.B2i32(mW == fU)|base.B2i32(aY == fU) != 0 {
		goto em
	}
	fV = ck
en:
	mZ = m.G1
	if mZ == 0 {
		goto eo
	}
	cl = fV
ep:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(aY == 1) != 0 {
		goto eq
	}
er:
	m3 = m.G1
	if m3 == 0 {
		goto es
	}
	cm = cl
	cn = ch
	co = ci
et:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(aY == 2) != 0 {
		goto eu
	}
	aZ = cm
ev:
	na = m.G1
	if na != 0 {
		goto ew
	}
	dG = base.B2i32(cg == 0)
ex:
	nb = m.G1
	if nb == 0 {
		goto ey
	}
	cp = aZ
ez:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(aY == 3) != 0 {
		goto eA
	}
eB:
	nf = m.G1
	if nf == 0 {
		goto eC
	}
	cq = cp
z:
	ng = m.G1
	if ng == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nq = m.G1
	if nq == 1 {
		e = l
		f = t
		g = aW
		h = u
		i = n
		j = d
		k = 12
		goto a
	}
	cw = f1
	goto aB
eg:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 24
	mG = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(aD)))
	mI = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dE = mH
	aE = mM
	cg = mI
	fT = mJ
	ch = mK
	ci = mL
	goto eh
j:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = cv
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cr
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = cu
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 24
	f1 = 0
	goto A
ei:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	aY = mT
	goto ej
ek:
	mV = m.G0
	cj = mV - 16
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = dE
	ck = cj + 12
	U = cj
	goto el
em:
	m.StepsLeft = b - 1
	mX = Fn7606(m, ck)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		cr = ck
		cs = aE
		ct = ch
		cu = ci
		cv = 0
		goto j
	}
	fV = mX
	goto en
eo:
	m0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cl = m0
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn7610(m, cl)
	a = m.M
	b = m.StepsLeft
	fW = 1
	m2 = m.G1
	if m2 == fW {
		cr = cl
		cs = aE
		ct = ch
		cu = ci
		cv = fW
		goto j
	}
	goto er
es:
	dF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fX = dF + 16
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+1)))
	if m4&32 != 0 {
		goto eE
	}
	fY = fX
eF:
	if cg != 0 {
		goto eG
	}
	fZ = U + 8
eH:
	m6 = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	cm = m6
	cn = fY
	co = fZ
	goto et
eE:
	m5 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = m5
	goto eF
eG:
	fZ = 0
	goto eH
eu:
	m.StepsLeft = b - 1
	m8 = Fn3281(m, cn, cm, co, 0, aE, 7)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		cr = cm
		cs = aE
		ct = cn
		cu = co
		cv = 2
		goto j
	}
	aZ = m8
	goto ev
ew:
	dG = aE
	goto ex
ey:
	if dG != 0 {
		cq = aZ
		goto z
	}
	if aZ != 2 {
		cq = aZ
		goto z
	}
	nc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cp = nc
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn3286(m, cp)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		cr = cp
		cs = dG
		ct = cn
		cu = co
		cv = 3
		goto j
	}
	goto eB
eC:
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	m.G0 = U + 16
	if cq == 2 {
		goto eI
	}
	f0 = cq
eJ:
	f1 = f0
	goto A
eI:
	f0 = 1
	goto eJ
aC:
	m.StepsLeft = b - 1
	ns = Fn4775(m, D, aW, cw)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		e = l
		f = cw
		g = aW
		h = u
		i = n
		j = d
		k = 13
		goto a
	}
	f2 = ns
	goto aD
aF:
	cx = f3
	goto aG
aH:
	if cx != 0 {
		gj = cx
		be = a0
		goto aT
	}
	nw = *(*int32)(unsafe.Add(a, _consts[11]))
	a1 = nw
	goto aI
aJ:
	f4 = nx
	goto aK
aL:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(c == 14) != 0 {
		goto eK
	}
	dH = a1
eL:
	nB = m.G1
	if nB == 0 {
		goto eM
	}
eN:
	dI = dH
	goto aM
eK:
	m.StepsLeft = b - 1
	nz = Fn7939(m, 16840937, 12)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		e = l
		f = a1
		g = a0
		h = u
		i = n
		j = d
		k = 14
		goto a
	}
	dH = nz
	goto eL
eM:
	*(*int32)(unsafe.Add(a, _consts[11])) = dH
	goto eN
aN:
	m.StepsLeft = b - 1
	nD = Fn7945(m, dI)
	a = m.M
	b = m.StepsLeft
	a2 = nD
	goto aO
aP:
	a3 = 0
	nF = m.G1
	if nF == 2 {
		goto eO
	}
	aG = n
	dJ = a3
	f5 = a3
	dK = a3
	dL = a3
eP:
	nP = m.G1
	if nP == 2 {
		goto eQ
	}
	aH = a3
eR:
	nW = m.G1
	if nW == 0 {
		goto eS
	}
	a5 = f5
eT:
	nY = m.G1
	f7 = 0
	if base.B2i32(nY == f7)|base.B2i32(aH == f7) != 0 {
		goto eU
	}
	aI = dK
eV:
	n1 = m.G1
	if n1 == 0 {
		goto eW
	}
	a6 = dJ
eX:
	n3 = m.G1
	if a6 != 0 {
		goto eY
	}
	f9 = 1
eZ:
	if f9 != 0 {
		goto e0
	}
	a7 = a6
e1:
	n8 = m.G1
	if n8 != 0 {
		goto e2
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	a8 = gb
	gc = base.B2i32(gb+1073741824 < 0)
e3:
	n9 = m.G1
	if gc|n9 == 0 {
		goto e4
	}
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(aH == 2) != 0 {
		goto e5
	}
	ge = a8
e6:
	cy = ge
e7:
	od = m.G1
	if od == 0 {
		goto e8
	}
e9:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(aH == 3) != 0 {
		goto fa
	}
	cz = cy
fb:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(aH == 4) != 0 {
		goto fc
	}
	gg = cz
fd:
	ok = m.G1
	if ok == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ou = m.G1
	if ou == 1 {
		e = l
		f = a2
		g = a0
		h = u
		i = n
		j = d
		k = 15
		goto a
	}
	cA = gh
	goto aQ
eO:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 20
	nJ = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(a4)))
	nL = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aG = nK
	dJ = nO
	f5 = nL
	dK = nM
	dL = nN
	goto eP
g:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = bc
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = dL
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 20
	gh = 0
	goto B
eQ:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	aH = nV
	goto eR
eS:
	nX = m.G0
	f6 = nX - 16
	m.G0 = f6
	a5 = f6
	goto eT
eU:
	f8 = 0
	m.StepsLeft = b - 1
	nZ = Fn3287(m, aG, 10, f8)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		a9 = aG
		ba = dJ
		bb = dK
		bc = f8
		goto g
	}
	aI = nZ
	goto eV
eW:
	n2 = *(*int32)(unsafe.Add(a, _consts[12]))
	a6 = n2
	goto eX
eY:
	f9 = n3
	goto eZ
e0:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(aH == 1) != 0 {
		goto ff
	}
	dM = a6
fg:
	n7 = m.G1
	if n7 == 0 {
		goto fh
	}
fi:
	a7 = dM
	goto e1
ff:
	m.StepsLeft = b - 1
	n5 = Fn7939(m, 16958802, 2)
	a = m.M
	b = m.StepsLeft
	ga = 1
	n6 = m.G1
	if n6 == ga {
		a9 = aG
		ba = a6
		bb = aI
		bc = ga
		goto g
	}
	dM = n5
	goto fg
fh:
	*(*int32)(unsafe.Add(a, _consts[12])) = dM
	goto fi
e2:
	a8 = aG
	gc = dL
	goto e3
e4:
	gd = 1
	cy = a8<<(uint(gd)%32) | gd
	goto e7
e5:
	m.StepsLeft = b - 1
	ob = Fn3269(m, a8)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		a9 = a8
		ba = a7
		bb = aI
		bc = 2
		goto g
	}
	ge = ob
	goto e6
e8:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cy
	goto e9
fa:
	gf = 1
	m.StepsLeft = b - 1
	of = Fn8625(m, 21, a7, gf, a5)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == gf {
		a9 = cy
		ba = a7
		bb = aI
		bc = 3
		goto g
	}
	cz = of
	goto fb
fc:
	m.StepsLeft = b - 1
	oi = Fn6903(m, aI, cz)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		a9 = cz
		ba = a7
		bb = aI
		bc = 4
		goto g
	}
	gg = oi
	goto fd
fe:
	m.G0 = a5 + 16
	gh = gg
	goto B
aR:
	m.StepsLeft = b - 1
	ow = Fn4775(m, D, a2, cA)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		e = l
		f = a2
		g = cA
		h = u
		i = n
		j = d
		k = 16
		goto a
	}
	gi = ow
	goto aS
aU:
	dN = gj
	goto aV
aW:
	if dN != 0 {
		goto k
	}
	oA = *(*int32)(unsafe.Add(a, _consts[13]))
	bf = oA
	goto aX
aY:
	gk = oB
	goto aZ
a0:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(c == 17) != 0 {
		goto fj
	}
	dO = bf
fk:
	oF = m.G1
	if oF == 0 {
		goto fl
	}
fm:
	dP = dO
	goto a1
fj:
	m.StepsLeft = b - 1
	oD = Fn7939(m, 16875958, 4)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		e = l
		f = bf
		g = be
		h = u
		i = n
		j = d
		k = 17
		goto a
	}
	dO = oD
	goto fk
fl:
	*(*int32)(unsafe.Add(a, _consts[13])) = dO
	goto fm
a2:
	m.StepsLeft = b - 1
	oH = Fn7945(m, dP)
	a = m.M
	b = m.StepsLeft
	cB = oH
	goto a3
a4:
	m.StepsLeft = b - 1
	oJ = Fn4775(m, D, cB, l)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		e = l
		f = cB
		g = be
		h = u
		i = n
		j = d
		k = 18
		goto a
	}
	gl = oJ
	goto a5
a6:
	oM = *(*int32)(unsafe.Add(a, _consts[14]))
	bg = oM
	goto a7
a8:
	gm = oN
	goto a9
ba:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(c == 19) != 0 {
		goto fn
	}
	dQ = bg
fo:
	oR = m.G1
	if oR == 0 {
		goto fp
	}
fq:
	dR = dQ
	goto bb
fn:
	m.StepsLeft = b - 1
	oP = Fn7939(m, 16795616, 6)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		e = l
		f = bg
		g = be
		h = u
		i = n
		j = d
		k = 19
		goto a
	}
	dQ = oP
	goto fo
fp:
	*(*int32)(unsafe.Add(a, _consts[14])) = dQ
	goto fq
bc:
	m.StepsLeft = b - 1
	oT = Fn7945(m, dR)
	a = m.M
	b = m.StepsLeft
	bh = oT
	aJ = W + 12
	bi = W + 8
	goto bd
be:
	m.StepsLeft = b - 1
	oV = Fn416(m, l, aJ, bi)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		e = l
		f = bh
		g = aJ
		h = u
		i = bi
		j = d
		k = 20
		goto a
	}
	cC = oV
	goto bf
bg:
	gn = aJ
	goto bh
bi:
	gp = oX
	goto bj
bk:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(c == 21) != 0 {
		goto fr
	}
fs:
	goto bl
fr:
	gq = 1
	m.StepsLeft = b - 1
	Fn4004(m, gq, 16843777, 0)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == gq {
		e = cC
		f = bh
		g = aJ
		h = u
		i = bi
		j = d
		k = 21
		goto a
	}
	goto fs
bm:
	m.StepsLeft = b - 1
	o3 = Fn4775(m, D, bh, cC)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		e = cC
		f = bh
		g = aJ
		h = u
		i = bi
		j = d
		k = 22
		goto a
	}
	goto k
bn:
	m.G0 = W + 16
	goto bo
}
func Fn464(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, az, aA, aB, aC, aD, w, aE, aF, aG, l, P, Q, aH, aI, aJ int32
	var aK, aL, aM, aN, x, aO, aP, y, c, n, aQ, R, S, T, aR, aS int32
	var d, aT, g, h, z, f, A, o, aU, U, p, V, W, B, X, Y int32
	var aV, Z, aa, C, aW, D, ab, E, F, ac, aX, q, i, ad, ae, r int32
	var af, s, ag, ah, G, ai, j, H, aj, aY, aZ, I, a0, a1, a2, a3 int32
	var a4, J, a5, a6, a7, k, ak, al, a8, a9, ba, bb, bc, bd, be, am int32
	var bf, an, bg, t, u, bh, ao, K, bi, bj, e, bk, L, ap, bl, aq int32
	var ar, bm, bn, bo, bp, bq, br, N, bs, bt, bu, as, at, bv, au, av int32
	var bw, aw, ax, ay, bx, by, bz, bA, bB, bC, O, bD, bE, bF int32
	v = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	l = l0
	P = v
	Q = v
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	x = v
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	c = P
	n = Q
l:
	aQ = m.G1
	R = 0
	if base.B2i32(aQ == R)|base.B2i32(x == R) != 0 {
		goto m
	}
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	j = l
	H = n
p:
	aj = 1
	aY = m.G1
	if aY|H == 0 {
		av = j<<(uint(aj)%32) | aj
		goto q
	}
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(x == 1) != 0 {
		goto r
	}
	au = j
s:
	av = au
q:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	l = aE
	P = aF
	Q = aG
	goto h
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ay
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aw
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ax
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	m.StepsLeft = b
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	x = aN
	goto j
k:
	aP = m.G0
	y = aP - 32
	m.G0 = y
	c = y
	n = y + 24
	goto l
m:
	S = 0
	T = 1
	m.StepsLeft = b - 1
	Fn520(m, n, l, S, T)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == T {
		aw = l
		ax = n
		ay = S
		goto d
	}
	goto n
o:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT
	g = c + 12
	h = 0
	if g|h == h {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if base.B2i32(uint32(z) <= 3)&base.B2i32(z != 2) != 0 {
		goto a
	}
	switch z - 65533 {
	case 0, 2:
		goto a
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < f {
		goto u
	}
	if f == 0 {
		goto a
	}
	p = f
v:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W != 0 {
		goto w
	}
	Z = V
x:
	aa = p - 1
	C = *(*int32)(unsafe.Add(a, uint32(d+16+aa<<2)))
	aW = base.I32_rem_u_s(C, int32(10))
	if C == 0 {
		q = h
		goto c
	}
	if aW != 0 {
		q = h
		goto c
	}
	D = C
	ab = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = ab + 1
	F = 10
	ac = base.I32_div_u_s(D, F)
	aX = base.I32_rem_u_s(ac, F)
	if uint32(D) < uint32(F) {
		q = E
		goto c
	}
	if aX == 0 {
		D = ac
		ab = E
		goto y
	}
	q = E
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = 9
	if i != 0 {
		goto z
	}
	ae = ad
A:
	if i < 0 {
		goto B
	}
	r = ae
C:
	if g != 0 {
		goto D
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ai
	H = base.B2i32(ai+1073741824 < 0)
	goto p
a:
	if g != 0 {
		goto E
	}
F:
	goto b
u:
	A = f<<2 + d + 12
	o = f
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if aU != 0 {
		p = o
		goto v
	}
	U = 1
	if U < o {
		A = A - 4
		o = o - U
		goto G
	}
	goto a
w:
	B = W
	X = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X + 1
	aV = base.I32_div_u_s(B, int32(10))
	if 9 < uint32(B) {
		B = aV
		X = Y
		goto H
	}
	Z = Y
	goto x
z:
	ae = Z
	goto A
B:
	r = i*-9 + ad
	goto C
D:
	af = 0
	if af < i {
		goto I
	}
	s = af
J:
	if p < s {
		goto K
	}
	if f <= 0 {
		G = r
		goto e
	}
	if uint32(s) < uint32(p) {
		goto L
	}
	ah = 0
M:
	G = r + aa*9 - ah
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	goto b
I:
	s = i
	goto J
K:
	ag = 9
	G = s*ag + r - ag
	goto e
L:
	ah = q
	goto M
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto F
r:
	I = 0
	a0 = m.G1
	if a0 == 2 {
		goto N
	}
	k = j
	ak = I
	al = I
O:
	a8 = m.G1
	if a8 == 2 {
		goto P
	}
	am = I
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	t = ak
	u = al
S:
	bh = m.G1
	ao = 0
	if base.B2i32(bh == ao)|base.B2i32(am == ao) != 0 {
		goto T
	}
	e = t
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = 1
	bv = m.G1
	if bv == at {
		aw = j
		ax = H
		ay = at
		goto d
	}
	au = as
	goto s
N:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	k = a5
	ak = a6
	al = a7
	goto O
W:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = u
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	as = 0
	goto f
P:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	am = be
	goto Q
R:
	an = k >> 31
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	t = bg
	u = an ^ k - an
	goto S
T:
	K = 1
	m.StepsLeft = b - 1
	bi = Fn3252(m, t, K, K)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == K {
		goto W
	}
	e = bi
	goto U
V:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L&16384 != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = u
	aq = L
	ar = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ar
	if k < 0 {
		goto Z
	}
aa:
	as = e
	goto f
X:
	ap = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	aq = ap
	ar = u
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq & -8193
	goto aa
t:
	m.G0 = c + 32
	m.StepsLeft = b
	return av
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ez, eA, eB, eC, eD, H, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var c, n, e, g, f, cm, cn, co, cp, eN, eO, eP, eQ, eR, eS, eT int32
	var k, eU, eV, aK, cq, eW, cr, j, y, z, ae, eX, cs, ct, bn, eY int32
	var cu, cv, eZ, e0, e1, e2, e3, bo, e4, e5, e6, T, bp, bq, e7, e8 int32
	var e9, fa, fb, fc, fd, br, fe, ff, fg, cw, cx, bs, cy, cz, bt, fh int32
	var cA, fi, fj, bu, fk, fl, bv, fm, fn, cB, fo, cC, fp, cD, cE, fq int32
	var fr, fs, ft, fu, fv, bw, fw, fx, fy, cF, fz, aL, fA, cG, cH, o int32
	var fB, aM, fC, fD, cI, cJ, cK, bx, fE, cL, fF, fG, fH, fI, fJ, by int32
	var fK, fL, fM, U, bz, bA, fN, fO, fP, fQ, fR, fS, fT, bB, fU, fV int32
	var fW, cM, cN, bC, cO, cP, bD, fX, cQ, fY, fZ, bE, f0, f1, bF, f2 int32
	var f3, cR, f4, cS, f5, cT, cU, f6, f7, f8, f9, ga, gb, bG, gc, gd int32
	var ge, cV, cW, gf, aN, gg, cX, cY, l, gh, gi, cZ, c0, gj, c1, c2 int32
	var bH, aO, aP, gk, aQ, bI, bJ, gl, gm, gn, c3, gp, c4, gq, c5, c6 int32
	var A, aR, bK, gr, aS, gs, aT, gt, gu, gv, gw, gx, bL, gy, gz, gA int32
	var af, c7, c8, gB, gC, gD, gE, gF, gG, gH, ag, gI, gJ, c9, da, Q int32
	var db, ah, gK, gL, gM, dc, gN, gO, bM, gP, aU, gQ, ai, gR, gS, dd int32
	var gT, aV, gU, de, gV, aW, gW, gX, gY, bN, gZ, bO, g0, g1, g2, aX int32
	var aY, aZ, g3, g4, g5, g6, g7, g8, bP, g9, ha, hb, df, hc, dg, d int32
	var hd, a0, he, a1, hf, hg, hh, hi, hj, bQ, hk, hl, hm, aj, dh, di int32
	var hn, ho, hp, hq, hr, hs, ht, ak, hu, hv, dj, dk, R, dl, al, hw int32
	var hx, hy, dm, hz, hA, bR, hB, a2, hC, am, hD, hE, dn, hF, a3, hG int32
	var do, hH, a4, hI, hJ, hK, bS, hL, bT, hM, hN, hO, a5, a6, a7, hP int32
	var hQ, hR, hS, hT, hU, bU, hV, hW, hX, dp, hY, dq, h, hZ, dr, a8 int32
	var P, h0, h1, h2, h3, ds, S, h4, i, h5, h6, h7, h8, h9, ia, ib int32
	var ic, dt, id, du, ie, a9, ig, ba, ih, dv, bb, ii, bV, V, dw, dx int32
	var dy, dz, bW, dA, dB, dC, bX, dD, dE, ij, an, bY, bZ, B, dF, C int32
	var ik, dG, il, b0, dH, dI, I, dJ, J, ao, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, im, dT, dU, W, X, D, b1, in, b2, bc, bd, io, be int32
	var ip, bf, iq, dV, bg, ir, b3, Y, dW, dX, dY, dZ, b4, d0, d1, d2 int32
	var b5, d3, d4, is, ap, b6, b7, E, d5, F, it, d6, iu, b8, d7, d8 int32
	var K, d9, L, aq, ea, eb, ec, ed, ee, ef, eg, eh, ei, iv, ej, ek int32
	var Z, aa, G, b9, iw, ca, bh, el, ix, em, en, iy, iz, iA, iB, iC int32
	var iD, iE, eo, iF, iG, iH, iI, iJ, iK, iL, ep, iM, iN, ab, cb, iO int32
	var eq, iP, iQ, iR, iS, iT, iU, iV, iW, er, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, i7, i8, cc, i9, bi, ja, bj, jb, jc, jd, bk, je int32
	var ac, ar, as, at, au, av, aw, jf, jg, jh, ax, ad, ay, az, aA, aB int32
	var aC, ji, jj, jk, aD, aE, aF, aG, aH, aI, aJ, jl, jm, jn, cd, ce int32
	var cf, cg, ch, ci, cj, jo, jp, bl, jq, jr, js, es, ck, et, eu, ev int32
	var ew, ex, ey, jt, ju, jv, cl, jw, jx, jy, p, q, r, s, t, u int32
	var v, w, x, jz, jA, jB, jC, jD, jE, N, jF, jG, jH int32
	var bm int64
	_, _, _, _, _ = ik, il, it, iu, iP
	O = 0
	ez = m.G1
	if ez == 2 {
		goto H
	}
	c = l0
	n = l1
	e = l2
	g = l3
	f = l4
	cm = O
	cn = O
	co = O
	cp = O
I:
	eN = m.G1
	if eN == 2 {
		goto J
	}
	k = O
K:
	eU = m.G1
	if eU == 0 {
		goto L
	}
	cr = O
	j = cm
	y = cn
	z = co
	ae = cp
M:
	eX = m.G1
	if eX == 0 {
		goto N
	}
	bn = ae
O:
	eY = m.G1
	cu = 0
	if base.B2i32(eY == cu)|base.B2i32(k == cu) != 0 {
		goto P
	}
	aL = n
Q:
	fA = m.G1
	if fA == 0 {
		goto R
	}
	cG = bn
S:
	cH = aL
	o = cG
T:
	fB = m.G1
	if fB != 0 {
		goto U
	}
	aM = base.B2i32(e == 2)
V:
	fC = m.G1
	if fC == 0 {
		goto W
	}
	bx = aM
X:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(k == 1) != 0 {
		goto Y
	}
	aN = bx
Z:
	gg = m.G1
	if gg == 0 {
		goto aa
	}
	cX = y
ab:
	cY = aN
	l = cX
ac:
	gh = m.G1
	if gh == 0 {
		goto ad
	}
	bH = cY
	aO = e
	aP = j
ae:
	gk = m.G1
	if gk == 0 {
		goto af
	}
	bJ = bH
ag:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(k == 2) != 0 {
		goto ah
	}
ai:
	gn = m.G1
	if gn == 0 {
		goto aj
	}
	c3 = bJ
ak:
	gp = m.G1
	if gp == 0 {
		goto al
	}
	A = c3
	aR = aO
	bK = aP
am:
	gr = m.G1
	if gr == 0 {
		goto an
	}
	aS = bK
ao:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(k == 3) != 0 {
		goto ap
	}
	dg = aS
aq:
	d = dg
ar:
	hd = m.G1
	if hd == 0 {
		goto as
	}
	a0 = aR
at:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(k == 4) != 0 {
		goto au
	}
	dq = a0
av:
	h = dq
aw:
	hZ = m.G1
	if hZ == 0 {
		goto ax
	}
	a8 = g
	P = o
ay:
	h0 = m.G1
	if h0|a8 != 0 {
		goto az
	}
	S = f >> 1
aA:
	h4 = m.G1
	if h4 != 0 {
		goto aB
	}
	i = z + 16
aC:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(k == 6) != 0 {
		goto aD
	}
	bi = h
aE:
	ja = m.G1
	if ja == 0 {
		goto aF
	}
	bj = bi
aG:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(k == 7) != 0 {
		goto aH
	}
	bk = bj
aI:
	je = m.G1
	if je == 0 {
		goto aJ
	}
	ac = A
	ar = bk
	as = i
	at = S
	au = d
	av = l
	aw = P
m:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(k == 8) != 0 {
		goto aK
	}
aL:
	jh = m.G1
	if jh == 0 {
		goto aM
	}
	ax = ac
	ad = ar
	ay = as
	az = at
	aA = au
	aB = av
	aC = aw
n:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(k == 9) != 0 {
		goto aN
	}
aO:
	jk = m.G1
	if jk == 0 {
		goto aP
	}
	aD = ax
	aE = ad
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
o:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(k == 10) != 0 {
		goto aQ
	}
aR:
	jn = m.G1
	if jn == 0 {
		goto aS
	}
	cd = aD
	ce = aE
	cf = aF
	cg = aG
	ch = aH
	ci = aI
	cj = aJ
aT:
	jo = m.G1
	if jo == 0 {
		goto aU
	}
	bl = c
aV:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(k == 11) != 0 {
		goto aW
	}
aX:
	js = m.G1
	if js == 0 {
		goto aY
	}
	es = bl
	ck = cd
	et = ce
	eu = cf
	ev = cg
	ew = ch
	ex = ci
	ey = cj
aZ:
	jt = m.G1
	if jt == 0 {
		goto a0
	}
	cl = es
a1:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(k == 12) != 0 {
		goto a2
	}
a3:
	jy = m.G1
	if jy == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 36
	eD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(H)))
	eF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(H)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(H)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(H)+32))
	c = eE
	n = eF
	e = eG
	g = eH
	f = eI
	cm = eK
	cn = eM
	co = eJ
	cp = eL
	goto I
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = x
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = v
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 36
	m.StepsLeft = b
	return 0
J:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	k = eT
	goto K
L:
	eV = m.G0
	aK = eV - 80
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = n
	cq = 1
	eW = *(*int32)(unsafe.Add(a, _consts[16]))
	cr = base.B2i32(n == 2)
	j = eW
	y = cq
	z = aK
	ae = cq
	goto M
N:
	if cr != 0 {
		cH = n
		o = ae
		goto T
	}
	if n == 0 {
		ac = n
		ar = e
		as = g
		at = f
		au = j
		av = y
		aw = ae
		goto m
	}
	if n&3 != 0 {
		ac = n
		ar = e
		as = g
		at = f
		au = j
		av = y
		aw = ae
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	ct = base.B2i32(cs&31 != 5)
	if cs&31 != 5 {
		ac = n
		ar = e
		as = g
		at = f
		au = j
		av = y
		aw = ct
		goto m
	}
	bn = ct
	goto O
P:
	cv = 0
	eZ = m.G1
	if eZ == 2 {
		goto a5
	}
	T = n
	bp = j
	bq = cv
a6:
	e7 = m.G1
	if e7 == 2 {
		goto a7
	}
	br = cv
a8:
	fe = m.G1
	ff = m.G1
	if ff != 0 {
		goto a9
	}
	fg = *(*int32)(unsafe.Add(a, uint32(T)))
	cw = 127
	cx = int32(uint32(fg)>>22) & cw
	bs = cx
	cy = base.B2i32(cx != cw)
ba:
	if cy != 0 {
		goto bb
	}
	cz = 1
bc:
	bt = 0
	fh = m.G1
	if base.B2i32(fh == bt)|base.B2i32(br == bt) != 0 {
		goto bd
	}
	cA = bt
be:
	if cA != 0 {
		goto bf
	}
	bu = bs
bg:
	fk = m.G1
	if fk == 0 {
		goto bh
	}
	bv = bu
bi:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(br == 1) != 0 {
		goto bj
	}
	cC = T
bk:
	fp = m.G1
	if fp == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fz = m.G1
	if fz == 1 {
		p = c
		q = n
		r = e
		s = g
		t = f
		u = j
		v = y
		w = bn
		x = 0
		goto a
	}
	aL = cF
	goto Q
a5:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 12
	e3 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	T = e4
	bp = e6
	bq = e5
	goto a6
t:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = cE
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = T
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = cD
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 12
	cF = 0
	goto s
a7:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	br = fd
	goto a8
a9:
	bs = bq
	cy = bq
	goto ba
bb:
	cz = fe
	goto bc
bd:
	cA = cz
	goto be
bf:
	m.StepsLeft = b - 1
	fi = Fn3568(m, T)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		cD = bs
		cE = 0
		goto t
	}
	bu = fi
	goto bg
bh:
	m.StepsLeft = b - 1
	fl = Fn3575(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = fl
	goto bi
bj:
	m.StepsLeft = b - 1
	fn = Fn7556(m, T, bv, bp, 0, 2)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fo = m.G1
	if fo == cB {
		cD = bv
		cE = cB
		goto t
	}
	cC = fn
	goto bk
bl:
	cF = cC
	goto s
R:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = aL
	cG = base.B2i32(aL == 2)
	goto S
U:
	aM = cH
	goto V
W:
	if aM != 0 {
		cY = aM
		l = y
		goto ac
	}
	fD = base.B2i32(e == 0)
	if e == 0 {
		ax = fD
		ad = e
		ay = g
		az = f
		aA = j
		aB = y
		aC = o
		goto n
	}
	cI = e & 3
	if cI != 0 {
		ax = cI
		ad = e
		ay = g
		az = f
		aA = j
		aB = y
		aC = o
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = base.B2i32(cJ&31 != 5)
	if cJ&31 != 5 {
		ax = cK
		ad = e
		ay = g
		az = f
		aA = j
		aB = y
		aC = o
		goto n
	}
	bx = cK
	goto X
Y:
	cL = 0
	fF = m.G1
	if fF == 2 {
		goto bm
	}
	U = e
	bz = j
	bA = cL
bn:
	fN = m.G1
	if fN == 2 {
		goto bo
	}
	bB = cL
bp:
	fU = m.G1
	fV = m.G1
	if fV != 0 {
		goto bq
	}
	fW = *(*int32)(unsafe.Add(a, uint32(U)))
	cM = 127
	cN = int32(uint32(fW)>>22) & cM
	bC = cN
	cO = base.B2i32(cN != cM)
br:
	if cO != 0 {
		goto bs
	}
	cP = 1
bt:
	bD = 0
	fX = m.G1
	if base.B2i32(fX == bD)|base.B2i32(bB == bD) != 0 {
		goto bu
	}
	cQ = bD
bv:
	if cQ != 0 {
		goto bw
	}
	bE = bC
bx:
	f0 = m.G1
	if f0 == 0 {
		goto by
	}
	bF = bE
bz:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bB == 1) != 0 {
		goto bA
	}
	cS = U
bB:
	f5 = m.G1
	if f5 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cW = 1
	gf = m.G1
	if gf == cW {
		p = c
		q = bx
		r = e
		s = g
		t = f
		u = j
		v = y
		w = o
		x = cW
		goto a
	}
	aN = cV
	goto Z
bm:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(by)))
	fL = *(*int32)(unsafe.Add(a, uint32(by)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(by)+4))
	U = fK
	bz = fM
	bA = fL
	goto bn
v:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = cU
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = U
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cT
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 12
	cV = 0
	goto u
bo:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bB = fT
	goto bp
bq:
	bC = bA
	cO = bA
	goto br
bs:
	cP = fU
	goto bt
bu:
	cQ = cP
	goto bv
bw:
	m.StepsLeft = b - 1
	fY = Fn3568(m, U)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		cT = bC
		cU = 0
		goto v
	}
	bE = fY
	goto bx
by:
	m.StepsLeft = b - 1
	f1 = Fn3575(m, bE)
	a = m.M
	b = m.StepsLeft
	bF = f1
	goto bz
bA:
	m.StepsLeft = b - 1
	f3 = Fn7556(m, U, bF, bz, 0, 2)
	a = m.M
	b = m.StepsLeft
	cR = 1
	f4 = m.G1
	if f4 == cR {
		cT = bF
		cU = cR
		goto v
	}
	cS = f3
	goto bB
bC:
	cV = cS
	goto u
aa:
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = aN
	cX = base.B2i32(aN == 2)
	goto ab
ad:
	gi = base.B2i32(c == 0)
	if c == 0 {
		aD = gi
		aE = e
		aF = g
		aG = f
		aH = j
		aI = l
		aJ = o
		goto o
	}
	cZ = c & 3
	if cZ != 0 {
		aD = cZ
		aE = e
		aF = g
		aG = f
		aH = j
		aI = l
		aJ = o
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	gj = base.B2i32(c0&31 != 12)
	if c0&31 != 12 {
		aD = gj
		aE = e
		aF = g
		aG = f
		aH = j
		aI = l
		aJ = o
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c2 = c1 & -2
	bH = c2
	aO = c1
	aP = c2
	goto ae
af:
	aQ = bH
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 17218296 {
		c3 = aQ
		goto ak
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	if bI != 0 {
		aQ = bI
		goto bD
	}
	bJ = bI
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4019(m, aP, 17218296)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		p = c
		q = bJ
		r = aO
		s = g
		t = f
		u = aP
		v = l
		w = o
		x = 2
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	c4 = c + 20
	if aO&1 == 0 {
		goto bE
	}
	c5 = c4
bF:
	c6 = 0
	A = c5
	aR = c6
	bK = c6
	goto am
bE:
	gq = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gq
	goto bF
an:
	if o != 0 {
		d = bK
		goto ar
	}
	aS = z + 76
	goto ao
ap:
	aT = 0
	gt = m.G1
	if gt == 2 {
		goto bG
	}
	af = aS
	c7 = aT
	c8 = aT
bH:
	gB = m.G1
	if gB == 2 {
		goto bI
	}
	ag = aT
bJ:
	gI = m.G1
	if gI == 0 {
		goto bK
	}
	Q = c7
	db = aT
	ah = c8
bL:
	gK = m.G1
	if gK == 0 {
		goto bM
	}
bN:
	gM = m.G1
	dc = 0
	if base.B2i32(gM == dc)|base.B2i32(ag == dc) != 0 {
		goto bO
	}
	bM = Q
bP:
	gP = m.G1
	if gP == 0 {
		goto bQ
	}
bR:
	aU = bM
bS:
	gQ = m.G1
	if gQ != 0 {
		goto bT
	}
	ai = ah + 12
bU:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(ag == 1) != 0 {
		goto bV
	}
	aV = aU
bW:
	gU = m.G1
	if gU == 0 {
		goto bX
	}
	aW = aV
bY:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(ag == 2) != 0 {
		goto bZ
	}
b0:
	gY = m.G1
	if gY == 0 {
		goto b1
	}
	bN = aW
b2:
	gZ = m.G1
	if gZ == 0 {
		goto b3
	}
	bO = bN
b4:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(ag == 3) != 0 {
		goto b5
	}
b6:
	g2 = m.G1
	if g2 == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hc = m.G1
	if hc == 1 {
		p = c
		q = A
		r = aR
		s = g
		t = f
		u = aS
		v = l
		w = o
		x = 3
		goto a
	}
	dg = df
	goto aq
bG:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	gz = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	af = gy
	c7 = gz
	c8 = gA
	goto bH
f:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = aZ
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aX
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = ah
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 12
	df = 0
	goto w
bI:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	ag = gH
	goto bJ
bK:
	gJ = m.G0
	c9 = gJ - 16
	m.G0 = c9
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	Q = da
	db = base.B2i32(da == 0)
	ah = c9
	goto bL
bM:
	if db != 0 {
		goto x
	}
	if Q&3 != 0 {
		goto x
	}
	gL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gL&31 == 5 {
		aU = Q
		goto bS
	}
x:
	goto bN
bO:
	m.StepsLeft = b - 1
	gN = Fn6094(m, Q, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		aX = af
		aY = Q
		aZ = 0
		goto f
	}
	bM = gN
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(af))) = bM
	goto bR
bT:
	ai = af
	goto bU
bV:
	m.StepsLeft = b - 1
	gS = Fn7614(m, aU, ai)
	a = m.M
	b = m.StepsLeft
	dd = 1
	gT = m.G1
	if gT == dd {
		aX = ai
		aY = aU
		aZ = dd
		goto f
	}
	aV = gS
	goto bW
bX:
	if aV != 0 {
		bN = aV
		goto b2
	}
	de = *(*int32)(unsafe.Add(a, _consts[17]))
	gV = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if gV != 0 {
		bO = de
		goto b4
	}
	aW = de
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn3993(m, aW, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		aX = ai
		aY = aW
		aZ = 2
		goto f
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.G0 = ah + 16
	df = bN
	goto w
b5:
	m.StepsLeft = b - 1
	Fn3993(m, bO, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		aX = ai
		aY = bO
		aZ = 3
		goto f
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if l != 0 {
		h = aR
		goto aw
	}
	a0 = z + 72
	goto at
au:
	a1 = 0
	hf = m.G1
	if hf == 2 {
		goto b8
	}
	aj = a0
	dh = a1
	di = a1
b9:
	hn = m.G1
	if hn == 2 {
		goto ca
	}
	ak = a1
cb:
	hu = m.G1
	if hu == 0 {
		goto cc
	}
	R = dh
	dl = a1
	al = di
cd:
	hw = m.G1
	if hw == 0 {
		goto ce
	}
cf:
	hy = m.G1
	dm = 0
	if base.B2i32(hy == dm)|base.B2i32(ak == dm) != 0 {
		goto cg
	}
	bR = R
ch:
	hB = m.G1
	if hB == 0 {
		goto ci
	}
cj:
	a2 = bR
ck:
	hC = m.G1
	if hC != 0 {
		goto cl
	}
	am = al + 12
cm:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(ak == 1) != 0 {
		goto cn
	}
	a3 = a2
co:
	hG = m.G1
	if hG == 0 {
		goto cp
	}
	a4 = a3
cq:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ak == 2) != 0 {
		goto cr
	}
cs:
	hK = m.G1
	if hK == 0 {
		goto ct
	}
	bS = a4
cu:
	hL = m.G1
	if hL == 0 {
		goto cv
	}
	bT = bS
cw:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ak == 3) != 0 {
		goto cx
	}
cy:
	hO = m.G1
	if hO == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	hY = m.G1
	if hY == 1 {
		p = c
		q = A
		r = a0
		s = g
		t = f
		u = d
		v = l
		w = o
		x = 4
		goto a
	}
	dq = dp
	goto av
b8:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 12
	hj = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	hl = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	aj = hk
	dh = hl
	di = hm
	goto b9
g:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = a7
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = a5
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = al
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 12
	dp = 0
	goto y
ca:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	ak = ht
	goto cb
cc:
	hv = m.G0
	dj = hv - 16
	m.G0 = dj
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	R = dk
	dl = base.B2i32(dk == 0)
	al = dj
	goto cd
ce:
	if dl != 0 {
		goto z
	}
	if R&3 != 0 {
		goto z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(R)))
	if hx&31 == 5 {
		a2 = R
		goto ck
	}
z:
	goto cf
cg:
	m.StepsLeft = b - 1
	hz = Fn6094(m, R, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		a5 = aj
		a6 = R
		a7 = 0
		goto g
	}
	bR = hz
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bR
	goto cj
cl:
	am = aj
	goto cm
cn:
	m.StepsLeft = b - 1
	hE = Fn7614(m, a2, am)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hF = m.G1
	if hF == dn {
		a5 = am
		a6 = a2
		a7 = dn
		goto g
	}
	a3 = hE
	goto co
cp:
	if a3 != 0 {
		bS = a3
		goto cu
	}
	do = *(*int32)(unsafe.Add(a, _consts[17]))
	hH = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if hH != 0 {
		bT = do
		goto cw
	}
	a4 = do
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn3993(m, a4, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		a5 = am
		a6 = a4
		a7 = 2
		goto g
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.G0 = al + 16
	dp = bS
	goto y
cx:
	m.StepsLeft = b - 1
	Fn3993(m, bT, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		a5 = am
		a6 = bT
		a7 = 3
		goto g
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dr = 0
	a8 = base.B2i32(f&1 == dr)
	P = base.B2i32(g != dr)
	goto ay
az:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(k == 5) != 0 {
		goto cA
	}
	ds = f
cB:
	S = ds
	goto aA
cA:
	m.StepsLeft = b - 1
	h2 = Fn5901(m, f)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		p = c
		q = A
		r = h
		s = a8
		t = f
		u = d
		v = l
		w = P
		x = 5
		goto a
	}
	ds = h2
	goto cB
aB:
	i = a8
	goto aC
aD:
	h6 = m.G1
	if h6 == 2 {
		goto cC
	}
	dt = O
cD:
	id = m.G1
	if i != 0 {
		goto cE
	}
	du = 1
cF:
	if du == 0 {
		goto cG
	}
	ix = m.G1
	em = 0
	if base.B2i32(ix == em)|base.B2i32(dt == em) != 0 {
		goto cH
	}
cI:
	i3 = m.G1
	if i3 == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i9 = m.G1
	if i9 == 1 {
		p = c
		q = A
		r = h
		s = i
		t = S
		u = d
		v = l
		w = P
		x = 6
		goto a
	}
	bi = cc
	goto aE
cK:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	cc = 0
	goto p
cC:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dt = ic
	goto cD
cE:
	du = id
	goto cF
cG:
	if d != 0 {
		goto cL
	}
	bd = 0
cM:
	if h != 0 {
		goto cN
	}
	el = O
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = bm
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bm
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bm
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bd
	cc = 1
	goto p
h:
	cc = 0
	goto p
cL:
	if d&3 == 0 {
		V = d
		goto i
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ie == 0 {
		goto cP
	}
	a9 = d + 1
	if a9&3 == 0 {
		V = a9
		goto i
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ig == 0 {
		an = a9
		goto j
	}
	ba = d + 2
	if ba&3 == 0 {
		V = ba
		goto i
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if ih == 0 {
		an = ba
		goto j
	}
	dv = 3
	bb = d + dv
	if bb&dv == 0 {
		V = bb
		goto i
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if ii == 0 {
		an = bb
		goto j
	}
	bV = d + 4
	if bV&3 != 0 {
		an = bV
		goto j
	}
	V = bV
i:
	dw = V - 5
	dx = V - 4
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 4
	dz = dw + dy
	bW = dx + dy
	dA = *(*int32)(unsafe.Add(a, uint32(bW)))
	dB = -2139062144
	if (16843008-dA|dA)&dB == dB {
		dw = dz
		dx = bW
		goto cQ
	}
	dC = dz
	bX = bW
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = 1
	dE = dC + dD
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if ij != 0 {
		dC = dE
		bX = bX + dD
		goto cR
	}
	an = dE
j:
	bY = an - d
cS:
	if bY != 0 {
		goto cT
	}
cU:
	D = 1
b:
	b1 = D
A:
	if b1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	in = Fn9840(m, d)
	a = m.M
	b = m.StepsLeft
	b2 = in + 1
	m.StepsLeft = b - 1
	bc = Fn9848(m, b2)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto B
	}
	if b2 == 0 {
		goto B
	}
	base.MemoryCopy(m, bc, d, b2)
B:
	if bc == 0 {
		goto h
	}
	bd = bc
	goto cM
cP:
	bY = 0
	goto cS
cT:
	bZ = d + bY
	B = d
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if dF < 0 {
		goto cW
	}
	dK = B + 1
	if uint32(dK) <= uint32(bZ) {
		X = dK
		goto d
	}
	b1 = 0
	goto A
d:
	if uint32(X) < uint32(bZ) {
		B = X
		goto cV
	}
	goto cU
cX:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if dL&192 != 128 {
		D = J
		goto b
	}
	dM = dJ << 6
	if I == 2 {
		W = dM
		goto q
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if dN&192 != 128 {
		D = J
		goto b
	}
	dO = (dL&63 | dM) << 6
	if I == 3 {
		W = dO
		goto q
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	if dP&192 != 128 {
		D = J
		goto b
	}
	dQ = (dN&63 | dO) << 6
	if I == 4 {
		W = dQ
		goto q
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dR&192 != 128 {
		D = J
		goto b
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if dS&192 != 128 {
		D = J
		goto b
	}
	im = int32(*(*int8)(unsafe.Add(a, uint32(B)+6)))
	if -65 < im {
		D = J
		goto b
	}
	dT = 63
	dU = 6
	W = (dS&dT | (dR<<(uint(dU)%32)&4032 | (dP&dT|dQ)<<12)) << (uint(dU) % 32)
q:
	if I != 2 {
		goto C
	}
	if uint32(W) <= 127 {
		goto C
	}
	X = ao
	goto d
cW:
	C = dF & 255
	if C&224 != 192 {
		goto cY
	}
	I = 2
	dJ = C & 31
cZ:
	J = 0
	ao = B + I
	if uint32(bZ) < uint32(ao) {
		D = J
		goto b
	}
	if 2 <= uint32(I) {
		goto cX
	}
	X = ao
	goto d
cY:
	ik = base.B2i32(C&248 == 240)
	if C&248 == 240 {
		goto c0
	}
	dG = 0
c1:
	il = base.B2i32(C&240 == 224)
	if C&240 == 224 {
		goto c2
	}
	b0 = dG
c3:
	if C&240 == 224 {
		goto c4
	}
	if C&248 == 240 {
		goto c5
	}
	dH = 0
c6:
	dI = dH
c7:
	if b0 != 0 {
		I = b0
		dJ = dI
		goto cZ
	}
	b1 = 0
	goto A
c0:
	dG = 4
	goto c1
c2:
	b0 = 3
	goto c3
c4:
	dI = C & 15
	goto c7
c5:
	dH = C & 7
	goto c6
C:
	if I != 3 {
		goto c8
	}
	if !(uint32(W) <= 2047) {
		X = ao
		goto d
	}
c8:
	if I != 4 {
		D = J
		goto b
	}
	if uint32(W) < 65536 {
		D = J
		goto b
	}
	X = ao
	goto d
D:
	if bd == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9849(m, bd)
	a = m.M
	b = m.StepsLeft
	goto h
cN:
	if h&3 == 0 {
		Y = h
		goto k
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if io == 0 {
		goto c9
	}
	be = h + 1
	if be&3 == 0 {
		Y = be
		goto k
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ip == 0 {
		ap = be
		goto l
	}
	bf = h + 2
	if bf&3 == 0 {
		Y = bf
		goto k
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if iq == 0 {
		ap = bf
		goto l
	}
	dV = 3
	bg = h + dV
	if bg&dV == 0 {
		Y = bg
		goto k
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ir == 0 {
		ap = bg
		goto l
	}
	b3 = h + 4
	if b3&3 != 0 {
		ap = b3
		goto l
	}
	Y = b3
k:
	dW = Y - 5
	dX = Y - 4
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 4
	dZ = dW + dY
	b4 = dX + dY
	d0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	d1 = -2139062144
	if (16843008-d0|d0)&d1 == d1 {
		dW = dZ
		dX = b4
		goto da
	}
	d2 = dZ
	b5 = b4
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = 1
	d4 = d2 + d3
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if is != 0 {
		d2 = d4
		b5 = b5 + d3
		goto db
	}
	ap = d4
l:
	b6 = ap - h
dc:
	if b6 != 0 {
		goto dd
	}
de:
	G = 1
c:
	b9 = G
E:
	if b9 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	iw = Fn9840(m, h)
	a = m.M
	b = m.StepsLeft
	ca = iw + 1
	m.StepsLeft = b - 1
	bh = Fn9848(m, ca)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto F
	}
	if ca == 0 {
		goto F
	}
	base.MemoryCopy(m, bh, h, ca)
F:
	if bh == 0 {
		goto D
	}
	el = bh
	goto cO
c9:
	b6 = 0
	goto dc
dd:
	b7 = h + b6
	E = h
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if d5 < 0 {
		goto dg
	}
	ea = E + 1
	if uint32(ea) <= uint32(b7) {
		aa = ea
		goto e
	}
	b9 = 0
	goto E
e:
	if uint32(aa) < uint32(b7) {
		E = aa
		goto df
	}
	goto de
dh:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if eb&192 != 128 {
		G = L
		goto c
	}
	ec = d9 << 6
	if K == 2 {
		Z = ec
		goto r
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if ed&192 != 128 {
		G = L
		goto c
	}
	ee = (eb&63 | ec) << 6
	if K == 3 {
		Z = ee
		goto r
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if ef&192 != 128 {
		G = L
		goto c
	}
	eg = (ed&63 | ee) << 6
	if K == 4 {
		Z = eg
		goto r
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if eh&192 != 128 {
		G = L
		goto c
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if ei&192 != 128 {
		G = L
		goto c
	}
	iv = int32(*(*int8)(unsafe.Add(a, uint32(E)+6)))
	if -65 < iv {
		G = L
		goto c
	}
	ej = 63
	ek = 6
	Z = (ei&ej | (eh<<(uint(ek)%32)&4032 | (ef&ej|eg)<<12)) << (uint(ek) % 32)
r:
	if K != 2 {
		goto G
	}
	if uint32(Z) <= 127 {
		goto G
	}
	aa = aq
	goto e
dg:
	F = d5 & 255
	if F&224 != 192 {
		goto di
	}
	K = 2
	d9 = F & 31
dj:
	L = 0
	aq = E + K
	if uint32(b7) < uint32(aq) {
		G = L
		goto c
	}
	if 2 <= uint32(K) {
		goto dh
	}
	aa = aq
	goto e
di:
	it = base.B2i32(F&248 == 240)
	if F&248 == 240 {
		goto dk
	}
	d6 = 0
dl:
	iu = base.B2i32(F&240 == 224)
	if F&240 == 224 {
		goto dm
	}
	b8 = d6
dn:
	if F&240 == 224 {
		goto do
	}
	if F&248 == 240 {
		goto dp
	}
	d7 = 0
dq:
	d8 = d7
dr:
	if b8 != 0 {
		K = b8
		d9 = d8
		goto dj
	}
	b9 = 0
	goto E
dk:
	d6 = 4
	goto dl
dm:
	b8 = 3
	goto dn
do:
	d8 = F & 15
	goto dr
dp:
	d7 = F & 7
	goto dq
G:
	if K != 3 {
		goto ds
	}
	if !(uint32(Z) <= 2047) {
		aa = aq
		goto e
	}
ds:
	if K != 4 {
		G = L
		goto c
	}
	if uint32(Z) < 65536 {
		G = L
		goto c
	}
	aa = aq
	goto e
cH:
	en = 0
	iy = m.G1
	if iy == 2 {
		goto dt
	}
	eo = en
du:
	iF = m.G1
	if iF == 2 {
		goto dv
	}
	ep = en
dw:
	iM = m.G1
	if iM == 0 {
		goto dx
	}
	cb = eo
dy:
	iO = m.G1
	eq = 0
	if base.B2i32(iO == eq)|base.B2i32(ep == eq) != 0 {
		goto dz
	}
dA:
	iR = m.G1
	if iR == 0 {
		goto dB
	}
dC:
	i2 = m.G1
	if i2 == 1 {
		goto cK
	}
	goto cI
dt:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	eo = iE
	goto du
dD:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = 0
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	er = 4
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + er
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = cb
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + er
	goto dC
dv:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	ep = iL
	goto dw
dx:
	iN = m.G0
	ab = iN - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 883
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 16864912
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(ab))) = 16789877
	cb = ab
	goto dy
dz:
	m.StepsLeft = b - 1
	iP = Fn9809(m, 18694048, 17011899, cb)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto dD
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if bi == 0 {
		cd = A
		ce = bi
		cf = i
		cg = S
		ch = d
		ci = l
		cj = P
		goto aT
	}
	bj = z + 16
	goto aG
aH:
	m.StepsLeft = b - 1
	jc = Fn587(m, A, bj)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		p = c
		q = A
		r = bj
		s = i
		t = S
		u = d
		v = l
		w = P
		x = 7
		goto a
	}
	bk = jc
	goto aI
aJ:
	if bk == 0 {
		es = c
		ck = A
		et = bk
		eu = i
		ev = S
		ew = d
		ex = l
		ey = P
		goto aZ
	}
	m.G0 = z + 80
	m.StepsLeft = b
	return c
aK:
	m.StepsLeft = b - 1
	Fn3996(m, ac, 5)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		p = c
		q = ac
		r = ar
		s = as
		t = at
		u = au
		v = av
		w = aw
		x = 8
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn3996(m, ad, 5)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		p = c
		q = ax
		r = ad
		s = ay
		t = az
		u = aA
		v = aB
		w = aC
		x = 9
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16826116)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		p = c
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		w = aJ
		x = 10
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	jp = *(*int32)(unsafe.Add(a, _consts[18]))
	bl = jp
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3993(m, bl, 16789589, 0)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		p = bl
		q = cd
		r = ce
		s = cf
		t = cg
		u = ch
		v = ci
		w = cj
		x = 11
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ju = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = ju
	jv = *(*int32)(unsafe.Add(a, _consts[18]))
	cl = jv
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn3993(m, cl, 16819710, z)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		p = cl
		q = ck
		r = et
		s = eu
		t = ev
		u = ew
		v = ex
		w = ey
		x = 12
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, eK, eL, eM, eN, eO, A, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, c, i, e, j, f, cy, af, cz, ag, ah, eZ, e0, e1, e2, e3 int32
	var e4, e5, l, e6, e7, aW, aX, z, e8, cA, cB, e9, cC, cD, by, aY int32
	var aZ, fa, ai, cE, bz, bA, bB, fb, cF, fc, fd, cG, cH, fe, cI, cJ int32
	var ff, cK, fg, h, y, aj, Q, fh, cL, cM, bC, fi, cN, fj, fk, fl int32
	var fm, fn, bD, fo, fp, fq, U, bE, bF, fr, fs, ft, fu, fv, fw, fx int32
	var bG, fy, fz, fA, cO, cP, bH, cQ, cR, bI, fB, cS, fC, fD, bJ, fE int32
	var fF, bK, fG, fH, cT, fI, cU, fJ, cV, cW, fK, fL, fM, fN, fO, fP int32
	var bL, fQ, fR, fS, cX, cY, fT, a0, fU, cZ, c0, O, fV, ak, n, fW int32
	var c1, c2, bM, fX, c3, fY, fZ, f0, f1, f2, bN, f3, f4, f5, V, bO int32
	var bP, f6, f7, f8, f9, ga, gb, gc, bQ, gd, ge, gf, c4, c5, bR, c6 int32
	var c7, bS, gg, c8, gh, gi, bT, gj, gk, bU, gl, gm, c9, gn, da, gp int32
	var db, dc, gq, gr, gs, gt, gu, gv, bV, gw, gx, gy, dd, gz, a1, gA int32
	var de, al, gB, df, am, a2, gC, a3, gD, a4, gE, gF, gG, gH, gI, bW int32
	var gJ, gK, gL, an, dg, dh, gM, gN, gO, gP, gQ, gR, gS, ao, gT, gU int32
	var di, dj, R, dk, ap, gV, gW, gX, dl, gY, gZ, bX, g0, a5, g1, aq int32
	var g2, g3, dm, g4, a6, g5, dn, g6, a7, g7, g8, g9, bY, ha, bZ, hb int32
	var hc, hd, a8, a9, ba, he, hf, hg, hh, hi, hj, b0, hk, hl, hm, do int32
	var hn, dp, d, P, ho, bb, hp, bc, hq, hr, hs, ht, hu, b1, hv, hw int32
	var hx, ar, dq, dr, hy, hz, hA, hB, hC, hD, hE, as, hF, hG, ds, dt int32
	var S, du, at, hH, hI, hJ, dv, hK, hL, b2, hM, bd, hN, au, hO, hP int32
	var dw, hQ, be, hR, dx, hS, bf, hT, hU, hV, b3, hW, b4, hX, hY, hZ int32
	var bg, bh, bi, h0, h1, h2, h3, h4, h5, b5, h6, h7, h8, dy, h9, dz int32
	var dA, g, ia, dB, av, bj, ib, ic, id, ie, dC, T, ig, k, ih, ii int32
	var ij, ik, il, im, in, io, dD, ip, dE, iq, bk, ir, bl, is, dF, bm int32
	var it, b6, W, dG, dH, dI, dJ, b7, dK, dL, dM, b8, dN, dO, iu, aw int32
	var b9, ca, B, dP, C, iv, dQ, iw, cb, dR, dS, I, dT, J, ax, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, ix, d3, d4, X, Y, D, cc, iy int32
	var cd, bn, bo, iz, bp, iA, bq, iB, d5, br, iC, ce, Z, d6, d7, d8 int32
	var d9, cf, ea, eb, ec, cg, ed, ee, iD, ay, ch, ci, E, ef, F, iE int32
	var eg, iF, cj, eh, ei, K, ej, L, az, ek, el, em, en, eo, ep, eq int32
	var er, es, iG, et, eu, aa, ab, G, ck, iH, cl, bs, ev, iI, ew, ex int32
	var iJ, iK, iL, iM, iN, iO, iP, ey, iQ, iR, iS, iT, iU, iV, iW, ez int32
	var iX, iY, ac, cm, iZ, eA, i0, i1, i2, i3, i4, i5, i6, i7, eB, i8 int32
	var i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, cn, jk, bt, jl, bu int32
	var jm, jn, jo, bv, jp, aA, aB, aC, aD, aE, aF, aG, aH, jq, jr, js int32
	var ad, aI, aJ, aK, aL, aM, aN, aO, jt, ju, jv, aP, ae, aQ, aR, aS int32
	var aT, aU, aV, jw, jx, jy, co, cp, cq, cr, cs, ct, cu, cv, jz, jA int32
	var bw, jB, jC, jD, eC, eD, eE, eF, eG, cw, eH, eI, eJ, jE, jF, jG int32
	var cx, jH, jI, jJ, o, p, q, r, s, t, u, v, w, x, jK, jL int32
	var jM, jN, jO, jP, H, jQ, jR, jS int32
	var bx int64
	_, _, _, _, _ = iv, iw, iE, iF, i0
	N = 0
	eK = m.G1
	if eK == 2 {
		goto H
	}
	c = l0
	i = l1
	e = l2
	j = l3
	f = l4
	cy = N
	af = N
	cz = N
	ag = N
	ah = N
I:
	eZ = m.G1
	if eZ == 2 {
		goto J
	}
	l = N
K:
	e6 = m.G1
	if e6 == 0 {
		goto L
	}
	aX = cy
	z = cz
M:
	e8 = m.G1
	if e8 == 0 {
		goto N
	}
	by = aX
	aY = af
	aZ = ag
O:
	fa = m.G1
	if fa == 0 {
		goto P
	}
	bA = by
	bB = ah
Q:
	fb = m.G1
	cF = 0
	if base.B2i32(fb == cF)|base.B2i32(l == cF) != 0 {
		goto R
	}
S:
	fd = m.G1
	if fd == 0 {
		goto T
	}
	cG = bA
	cH = bB
U:
	fe = m.G1
	if fe == 0 {
		goto V
	}
	h = cG
	y = aY
	aj = aZ
	Q = cH
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	bC = aj
Y:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(l == 1) != 0 {
		goto Z
	}
	a0 = i
aa:
	fU = m.G1
	if fU == 0 {
		goto ab
	}
	cZ = bC
ac:
	c0 = a0
	O = cZ
ad:
	fV = m.G1
	if fV == 0 {
		goto ae
	}
	ak = c0
	n = Q
af:
	fW = m.G1
	if fW == 0 {
		goto ag
	}
	bM = ak
ah:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(l == 2) != 0 {
		goto ai
	}
	a1 = bM
aj:
	gA = m.G1
	if gA == 0 {
		goto ak
	}
	de = a1
al:
	al = de
am:
	gB = m.G1
	if gB == 0 {
		goto an
	}
	am = e
	a2 = y
ao:
	gC = m.G1
	if gC == 0 {
		goto ap
	}
	a3 = O
aq:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(l == 3) != 0 {
		goto ar
	}
	dp = a2
as:
	d = dp
	P = a3
at:
	ho = m.G1
	if ho == 0 {
		goto au
	}
	bb = al
av:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(l == 4) != 0 {
		goto aw
	}
	dz = am
ax:
	dA = bb
	g = dz
ay:
	ia = m.G1
	if ia == 0 {
		goto az
	}
	av = dA
	bj = j
aA:
	ib = m.G1
	if ib|bj != 0 {
		goto aB
	}
	T = f >> 1
aC:
	ig = m.G1
	if ig != 0 {
		goto aD
	}
	k = z + 16
aE:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(l == 6) != 0 {
		goto aF
	}
	bt = av
aG:
	jl = m.G1
	if jl == 0 {
		goto aH
	}
	bu = bt
aI:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(l == 7) != 0 {
		goto aJ
	}
	bv = bu
aK:
	jp = m.G1
	if jp == 0 {
		goto aL
	}
	aA = bv
	aB = g
	aC = k
	aD = T
	aE = h
	aF = d
	aG = P
	aH = n
m:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(l == 8) != 0 {
		goto aM
	}
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	ad = aA
	aI = aB
	aJ = aC
	aK = aD
	aL = aE
	aM = aF
	aN = aG
	aO = aH
n:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(l == 9) != 0 {
		goto aP
	}
aQ:
	jv = m.G1
	if jv == 0 {
		goto aR
	}
	aP = ad
	ae = aI
	aQ = aJ
	aR = aK
	aS = aL
	aT = aM
	aU = aN
	aV = aO
o:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(l == 10) != 0 {
		goto aS
	}
aT:
	jy = m.G1
	if jy == 0 {
		goto aU
	}
	co = aP
	cp = ae
	cq = aQ
	cr = aR
	cs = aS
	ct = aT
	cu = aU
	cv = aV
aV:
	jz = m.G1
	if jz == 0 {
		goto aW
	}
	bw = c
aX:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(l == 11) != 0 {
		goto aY
	}
aZ:
	jD = m.G1
	if jD == 0 {
		goto a0
	}
	eC = bw
	eD = co
	eE = cp
	eF = cq
	eG = cr
	cw = cs
	eH = ct
	eI = cu
	eJ = cv
a1:
	jE = m.G1
	if jE == 0 {
		goto a2
	}
	cx = eC
a3:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(l == 12) != 0 {
		goto a4
	}
a5:
	jJ = m.G1
	if jJ == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 40
	eO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(A)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(A)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(A)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(A)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(A)+36))
	eY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = eP
	i = eY
	e = eQ
	j = eR
	f = eS
	cy = eT
	af = eW
	cz = eU
	ag = eV
	ah = eX
	goto I
a:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = x
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = w
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 40
	m.StepsLeft = b
	return 0
J:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	l = e5
	goto K
L:
	e7 = m.G0
	aW = e7 - 80
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = i
	aX = base.B2i32(c == 0)
	z = aW
	goto M
N:
	if aX != 0 {
		aA = i
		aB = e
		aC = j
		aD = f
		aE = aX
		aF = af
		aG = ag
		aH = ah
		goto m
	}
	cA = c & 3
	if cA != 0 {
		aA = i
		aB = e
		aC = j
		aD = f
		aE = cA
		aF = af
		aG = ag
		aH = ah
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	e9 = base.B2i32(cB&31 != 12)
	if cB&31 != 12 {
		aA = i
		aB = e
		aC = j
		aD = f
		aE = e9
		aF = af
		aG = ag
		aH = ah
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = cC & -2
	by = cD
	aY = cC
	aZ = cD
	goto O
P:
	ai = by
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = base.B2i32(ai == 17218296)
	if ai == 17218296 {
		cG = ai
		cH = cE
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if bz != 0 {
		ai = bz
		goto a7
	}
	bA = bz
	bB = cE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4019(m, aZ, 17218296)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		o = c
		p = i
		q = e
		r = j
		s = f
		t = bA
		u = aY
		v = aZ
		w = bB
		x = 0
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cI = c + 20
	cJ = 1
	if aY&cJ == 0 {
		goto a8
	}
	cK = cI
a9:
	fg = *(*int32)(unsafe.Add(a, _consts[16]))
	h = cK
	y = fg
	aj = cJ
	Q = base.B2i32(i == 2)
	goto W
a8:
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = ff
	goto a9
X:
	if Q != 0 {
		c0 = i
		O = aj
		goto ad
	}
	if i == 0 {
		ad = i
		aI = e
		aJ = j
		aK = f
		aL = h
		aM = y
		aN = aj
		aO = Q
		goto n
	}
	if i&3 != 0 {
		ad = i
		aI = e
		aJ = j
		aK = f
		aL = h
		aM = y
		aN = aj
		aO = Q
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = base.B2i32(cL&31 != 5)
	if cL&31 != 5 {
		ad = i
		aI = e
		aJ = j
		aK = f
		aL = h
		aM = y
		aN = cM
		aO = Q
		goto n
	}
	bC = cM
	goto Y
Z:
	cN = 0
	fj = m.G1
	if fj == 2 {
		goto ba
	}
	U = i
	bE = y
	bF = cN
bb:
	fr = m.G1
	if fr == 2 {
		goto bc
	}
	bG = cN
bd:
	fy = m.G1
	fz = m.G1
	if fz != 0 {
		goto be
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	cO = 127
	cP = int32(uint32(fA)>>22) & cO
	bH = cP
	cQ = base.B2i32(cP != cO)
bf:
	if cQ != 0 {
		goto bg
	}
	cR = 1
bh:
	bI = 0
	fB = m.G1
	if base.B2i32(fB == bI)|base.B2i32(bG == bI) != 0 {
		goto bi
	}
	cS = bI
bj:
	if cS != 0 {
		goto bk
	}
	bJ = bH
bl:
	fE = m.G1
	if fE == 0 {
		goto bm
	}
	bK = bJ
bn:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(bG == 1) != 0 {
		goto bo
	}
	cU = U
bp:
	fJ = m.G1
	if fJ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cY = 1
	fT = m.G1
	if fT == cY {
		o = c
		p = i
		q = e
		r = j
		s = f
		t = h
		u = y
		v = bC
		w = Q
		x = cY
		goto a
	}
	a0 = cX
	goto aa
ba:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 12
	fn = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bD)))
	fp = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	U = fo
	bE = fq
	bF = fp
	goto bb
t:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = cW
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = U
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cV
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	cX = 0
	goto s
bc:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bG = fx
	goto bd
be:
	bH = bF
	cQ = bF
	goto bf
bg:
	cR = fy
	goto bh
bi:
	cS = cR
	goto bj
bk:
	m.StepsLeft = b - 1
	fC = Fn3568(m, U)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cV = bH
		cW = 0
		goto t
	}
	bJ = fC
	goto bl
bm:
	m.StepsLeft = b - 1
	fF = Fn3575(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = fF
	goto bn
bo:
	m.StepsLeft = b - 1
	fH = Fn7556(m, U, bK, bE, 0, 2)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fI = m.G1
	if fI == cT {
		cV = bK
		cW = cT
		goto t
	}
	cU = fH
	goto bp
bq:
	cX = cU
	goto s
ab:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = a0
	cZ = base.B2i32(a0 == 2)
	goto ac
ae:
	ak = 1
	n = base.B2i32(e == 2)
	goto af
ag:
	if n != 0 {
		al = ak
		goto am
	}
	if e == 0 {
		aP = ak
		ae = e
		aQ = j
		aR = f
		aS = h
		aT = y
		aU = O
		aV = n
		goto o
	}
	if e&3 != 0 {
		aP = ak
		ae = e
		aQ = j
		aR = f
		aS = h
		aT = y
		aU = O
		aV = n
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = base.B2i32(c1&31 != 5)
	if c1&31 != 5 {
		aP = c2
		ae = e
		aQ = j
		aR = f
		aS = h
		aT = y
		aU = O
		aV = n
		goto o
	}
	bM = c2
	goto ah
ai:
	c3 = 0
	fY = m.G1
	if fY == 2 {
		goto br
	}
	V = e
	bO = y
	bP = c3
bs:
	f6 = m.G1
	if f6 == 2 {
		goto bt
	}
	bQ = c3
bu:
	gd = m.G1
	ge = m.G1
	if ge != 0 {
		goto bv
	}
	gf = *(*int32)(unsafe.Add(a, uint32(V)))
	c4 = 127
	c5 = int32(uint32(gf)>>22) & c4
	bR = c5
	c6 = base.B2i32(c5 != c4)
bw:
	if c6 != 0 {
		goto bx
	}
	c7 = 1
by:
	bS = 0
	gg = m.G1
	if base.B2i32(gg == bS)|base.B2i32(bQ == bS) != 0 {
		goto bz
	}
	c8 = bS
bA:
	if c8 != 0 {
		goto bB
	}
	bT = bR
bC:
	gj = m.G1
	if gj == 0 {
		goto bD
	}
	bU = bT
bE:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bQ == 1) != 0 {
		goto bF
	}
	da = V
bG:
	gp = m.G1
	if gp == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gz = m.G1
	if gz == 1 {
		o = c
		p = bM
		q = e
		r = j
		s = f
		t = h
		u = y
		v = O
		w = n
		x = 2
		goto a
	}
	a1 = dd
	goto aj
br:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 12
	f2 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	V = f3
	bO = f5
	bP = f4
	goto bs
v:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = dc
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = V
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = db
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 12
	dd = 0
	goto u
bt:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bQ = gc
	goto bu
bv:
	bR = bP
	c6 = bP
	goto bw
bx:
	c7 = gd
	goto by
bz:
	c8 = c7
	goto bA
bB:
	m.StepsLeft = b - 1
	gh = Fn3568(m, V)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		db = bR
		dc = 0
		goto v
	}
	bT = gh
	goto bC
bD:
	m.StepsLeft = b - 1
	gk = Fn3575(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = gk
	goto bE
bF:
	m.StepsLeft = b - 1
	gm = Fn7556(m, V, bU, bO, 0, 2)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	gn = m.G1
	if gn == c9 {
		db = bU
		dc = c9
		goto v
	}
	da = gm
	goto bG
bH:
	dd = da
	goto u
ak:
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = a1
	de = base.B2i32(a1 == 2)
	goto al
an:
	df = 0
	am = df
	a2 = df
	goto ao
ap:
	if O != 0 {
		d = a2
		P = O
		goto at
	}
	a3 = z + 76
	goto aq
ar:
	a4 = 0
	gE = m.G1
	if gE == 2 {
		goto bI
	}
	an = a3
	dg = a4
	dh = a4
bJ:
	gM = m.G1
	if gM == 2 {
		goto bK
	}
	ao = a4
bL:
	gT = m.G1
	if gT == 0 {
		goto bM
	}
	R = dg
	dk = a4
	ap = dh
bN:
	gV = m.G1
	if gV == 0 {
		goto bO
	}
bP:
	gX = m.G1
	dl = 0
	if base.B2i32(gX == dl)|base.B2i32(ao == dl) != 0 {
		goto bQ
	}
	bX = R
bR:
	g0 = m.G1
	if g0 == 0 {
		goto bS
	}
bT:
	a5 = bX
bU:
	g1 = m.G1
	if g1 != 0 {
		goto bV
	}
	aq = ap + 12
bW:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(ao == 1) != 0 {
		goto bX
	}
	a6 = a5
bY:
	g5 = m.G1
	if g5 == 0 {
		goto bZ
	}
	a7 = a6
b0:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(ao == 2) != 0 {
		goto b1
	}
b2:
	g9 = m.G1
	if g9 == 0 {
		goto b3
	}
	bY = a7
b4:
	ha = m.G1
	if ha == 0 {
		goto b5
	}
	bZ = bY
b6:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(ao == 3) != 0 {
		goto b7
	}
b8:
	hd = m.G1
	if hd == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hn = m.G1
	if hn == 1 {
		o = c
		p = al
		q = am
		r = j
		s = f
		t = h
		u = a2
		v = a3
		w = n
		x = 3
		goto a
	}
	dp = do
	goto as
bI:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	gK = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	an = gJ
	dg = gK
	dh = gL
	goto bJ
f:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = ba
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = a8
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = ap
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	do = 0
	goto w
bK:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ao = gS
	goto bL
bM:
	gU = m.G0
	di = gU - 16
	m.G0 = di
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	R = dj
	dk = base.B2i32(dj == 0)
	ap = di
	goto bN
bO:
	if dk != 0 {
		goto x
	}
	if R&3 != 0 {
		goto x
	}
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if gW&31 == 5 {
		a5 = R
		goto bU
	}
x:
	goto bP
bQ:
	m.StepsLeft = b - 1
	gY = Fn6094(m, R, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		a8 = an
		a9 = R
		ba = 0
		goto f
	}
	bX = gY
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(an))) = bX
	goto bT
bV:
	aq = an
	goto bW
bX:
	m.StepsLeft = b - 1
	g3 = Fn7614(m, a5, aq)
	a = m.M
	b = m.StepsLeft
	dm = 1
	g4 = m.G1
	if g4 == dm {
		a8 = aq
		a9 = a5
		ba = dm
		goto f
	}
	a6 = g3
	goto bY
bZ:
	if a6 != 0 {
		bY = a6
		goto b4
	}
	dn = *(*int32)(unsafe.Add(a, _consts[17]))
	g6 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if g6 != 0 {
		bZ = dn
		goto b6
	}
	a7 = dn
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3993(m, a7, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		a8 = aq
		a9 = a7
		ba = 2
		goto f
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	m.G0 = ap + 16
	do = bY
	goto w
b7:
	m.StepsLeft = b - 1
	Fn3993(m, bZ, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		a8 = aq
		a9 = bZ
		ba = 3
		goto f
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if al != 0 {
		dA = al
		g = am
		goto ay
	}
	bb = z + 72
	goto av
aw:
	bc = 0
	hq = m.G1
	if hq == 2 {
		goto ca
	}
	ar = bb
	dq = bc
	dr = bc
cb:
	hy = m.G1
	if hy == 2 {
		goto cc
	}
	as = bc
cd:
	hF = m.G1
	if hF == 0 {
		goto ce
	}
	S = dq
	du = bc
	at = dr
cf:
	hH = m.G1
	if hH == 0 {
		goto cg
	}
ch:
	hJ = m.G1
	dv = 0
	if base.B2i32(hJ == dv)|base.B2i32(as == dv) != 0 {
		goto ci
	}
	b2 = S
cj:
	hM = m.G1
	if hM == 0 {
		goto ck
	}
cl:
	bd = b2
cm:
	hN = m.G1
	if hN != 0 {
		goto cn
	}
	au = at + 12
co:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(as == 1) != 0 {
		goto cp
	}
	be = bd
cq:
	hR = m.G1
	if hR == 0 {
		goto cr
	}
	bf = be
cs:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(as == 2) != 0 {
		goto ct
	}
cu:
	hV = m.G1
	if hV == 0 {
		goto cv
	}
	b3 = bf
cw:
	hW = m.G1
	if hW == 0 {
		goto cx
	}
	b4 = b3
cy:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(as == 3) != 0 {
		goto cz
	}
cA:
	hZ = m.G1
	if hZ == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	h9 = m.G1
	if h9 == 1 {
		o = c
		p = bb
		q = am
		r = j
		s = f
		t = h
		u = d
		v = P
		w = n
		x = 4
		goto a
	}
	dz = dy
	goto ax
ca:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(b1)))
	hw = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ar = hv
	dq = hw
	dr = hx
	goto cb
g:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = bi
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = bg
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = at
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	dy = 0
	goto y
cc:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	as = hE
	goto cd
ce:
	hG = m.G0
	ds = hG - 16
	m.G0 = ds
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	S = dt
	du = base.B2i32(dt == 0)
	at = ds
	goto cf
cg:
	if du != 0 {
		goto z
	}
	if S&3 != 0 {
		goto z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(S)))
	if hI&31 == 5 {
		bd = S
		goto cm
	}
z:
	goto ch
ci:
	m.StepsLeft = b - 1
	hK = Fn6094(m, S, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		bg = ar
		bh = S
		bi = 0
		goto g
	}
	b2 = hK
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2
	goto cl
cn:
	au = ar
	goto co
cp:
	m.StepsLeft = b - 1
	hP = Fn7614(m, bd, au)
	a = m.M
	b = m.StepsLeft
	dw = 1
	hQ = m.G1
	if hQ == dw {
		bg = au
		bh = bd
		bi = dw
		goto g
	}
	be = hP
	goto cq
cr:
	if be != 0 {
		b3 = be
		goto cw
	}
	dx = *(*int32)(unsafe.Add(a, _consts[17]))
	hS = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if hS != 0 {
		b4 = dx
		goto cy
	}
	bf = dx
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn3993(m, bf, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		bg = au
		bh = bf
		bi = 2
		goto g
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.G0 = at + 16
	dy = b3
	goto y
cz:
	m.StepsLeft = b - 1
	Fn3993(m, b4, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		bg = au
		bh = b4
		bi = 3
		goto g
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dB = 0
	av = base.B2i32(j != dB)
	bj = base.B2i32(f&1 == dB)
	goto aA
aB:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(l == 5) != 0 {
		goto cC
	}
	dC = f
cD:
	T = dC
	goto aC
cC:
	m.StepsLeft = b - 1
	id = Fn5901(m, f)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		o = c
		p = av
		q = g
		r = bj
		s = f
		t = h
		u = d
		v = P
		w = n
		x = 5
		goto a
	}
	dC = id
	goto cD
aD:
	k = bj
	goto aE
aF:
	ii = m.G1
	if ii == 2 {
		goto cE
	}
	dD = N
cF:
	ip = m.G1
	if k != 0 {
		goto cG
	}
	dE = 1
cH:
	if dE == 0 {
		goto cI
	}
	iI = m.G1
	ew = 0
	if base.B2i32(iI == ew)|base.B2i32(dD == ew) != 0 {
		goto cJ
	}
cK:
	je = m.G1
	if je == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jk = m.G1
	if jk == 1 {
		o = c
		p = av
		q = g
		r = k
		s = T
		t = h
		u = d
		v = P
		w = n
		x = 6
		goto a
	}
	bt = cn
	goto aG
cM:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	cn = 0
	goto p
cE:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dD = io
	goto cF
cG:
	dE = ip
	goto cH
cI:
	if d != 0 {
		goto cN
	}
	bo = 0
cO:
	if g != 0 {
		goto cP
	}
	ev = N
cQ:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = bx
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bx
	*(*int32)(unsafe.Add(a, uint32(k))) = 9
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bx
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bx
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bo
	cn = 1
	goto p
h:
	cn = 0
	goto p
cN:
	if d&3 == 0 {
		W = d
		goto i
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if iq == 0 {
		goto cR
	}
	bk = d + 1
	if bk&3 == 0 {
		W = bk
		goto i
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if ir == 0 {
		aw = bk
		goto j
	}
	bl = d + 2
	if bl&3 == 0 {
		W = bl
		goto i
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if is == 0 {
		aw = bl
		goto j
	}
	dF = 3
	bm = d + dF
	if bm&dF == 0 {
		W = bm
		goto i
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if it == 0 {
		aw = bm
		goto j
	}
	b6 = d + 4
	if b6&3 != 0 {
		aw = b6
		goto j
	}
	W = b6
i:
	dG = W - 5
	dH = W - 4
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 4
	dJ = dG + dI
	b7 = dH + dI
	dK = *(*int32)(unsafe.Add(a, uint32(b7)))
	dL = -2139062144
	if (16843008-dK|dK)&dL == dL {
		dG = dJ
		dH = b7
		goto cS
	}
	dM = dJ
	b8 = b7
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = 1
	dO = dM + dN
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if iu != 0 {
		dM = dO
		b8 = b8 + dN
		goto cT
	}
	aw = dO
j:
	b9 = aw - d
cU:
	if b9 != 0 {
		goto cV
	}
cW:
	D = 1
b:
	cc = D
A:
	if cc == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	iy = Fn9840(m, d)
	a = m.M
	b = m.StepsLeft
	cd = iy + 1
	m.StepsLeft = b - 1
	bn = Fn9848(m, cd)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto B
	}
	if cd == 0 {
		goto B
	}
	base.MemoryCopy(m, bn, d, cd)
B:
	if bn == 0 {
		goto h
	}
	bo = bn
	goto cO
cR:
	b9 = 0
	goto cU
cV:
	ca = d + b9
	B = d
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if dP < 0 {
		goto cY
	}
	dU = B + 1
	if uint32(dU) <= uint32(ca) {
		Y = dU
		goto d
	}
	cc = 0
	goto A
d:
	if uint32(Y) < uint32(ca) {
		B = Y
		goto cX
	}
	goto cW
cZ:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if dV&192 != 128 {
		D = J
		goto b
	}
	dW = dT << 6
	if I == 2 {
		X = dW
		goto q
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if dX&192 != 128 {
		D = J
		goto b
	}
	dY = (dV&63 | dW) << 6
	if I == 3 {
		X = dY
		goto q
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	if dZ&192 != 128 {
		D = J
		goto b
	}
	d0 = (dX&63 | dY) << 6
	if I == 4 {
		X = d0
		goto q
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if d1&192 != 128 {
		D = J
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if d2&192 != 128 {
		D = J
		goto b
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(B)+6)))
	if -65 < ix {
		D = J
		goto b
	}
	d3 = 63
	d4 = 6
	X = (d2&d3 | (d1<<(uint(d4)%32)&4032 | (dZ&d3|d0)<<12)) << (uint(d4) % 32)
q:
	if I != 2 {
		goto C
	}
	if uint32(X) <= 127 {
		goto C
	}
	Y = ax
	goto d
cY:
	C = dP & 255
	if C&224 != 192 {
		goto c0
	}
	I = 2
	dT = C & 31
c1:
	J = 0
	ax = B + I
	if uint32(ca) < uint32(ax) {
		D = J
		goto b
	}
	if 2 <= uint32(I) {
		goto cZ
	}
	Y = ax
	goto d
c0:
	iv = base.B2i32(C&248 == 240)
	if C&248 == 240 {
		goto c2
	}
	dQ = 0
c3:
	iw = base.B2i32(C&240 == 224)
	if C&240 == 224 {
		goto c4
	}
	cb = dQ
c5:
	if C&240 == 224 {
		goto c6
	}
	if C&248 == 240 {
		goto c7
	}
	dR = 0
c8:
	dS = dR
c9:
	if cb != 0 {
		I = cb
		dT = dS
		goto c1
	}
	cc = 0
	goto A
c2:
	dQ = 4
	goto c3
c4:
	cb = 3
	goto c5
c6:
	dS = C & 15
	goto c9
c7:
	dR = C & 7
	goto c8
C:
	if I != 3 {
		goto da
	}
	if !(uint32(X) <= 2047) {
		Y = ax
		goto d
	}
da:
	if I != 4 {
		D = J
		goto b
	}
	if uint32(X) < 65536 {
		D = J
		goto b
	}
	Y = ax
	goto d
D:
	if bo == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9849(m, bo)
	a = m.M
	b = m.StepsLeft
	goto h
cP:
	if g&3 == 0 {
		Z = g
		goto k
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if iz == 0 {
		goto db
	}
	bp = g + 1
	if bp&3 == 0 {
		Z = bp
		goto k
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if iA == 0 {
		ay = bp
		goto l
	}
	bq = g + 2
	if bq&3 == 0 {
		Z = bq
		goto k
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if iB == 0 {
		ay = bq
		goto l
	}
	d5 = 3
	br = g + d5
	if br&d5 == 0 {
		Z = br
		goto k
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if iC == 0 {
		ay = br
		goto l
	}
	ce = g + 4
	if ce&3 != 0 {
		ay = ce
		goto l
	}
	Z = ce
k:
	d6 = Z - 5
	d7 = Z - 4
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = 4
	d9 = d6 + d8
	cf = d7 + d8
	ea = *(*int32)(unsafe.Add(a, uint32(cf)))
	eb = -2139062144
	if (16843008-ea|ea)&eb == eb {
		d6 = d9
		d7 = cf
		goto dc
	}
	ec = d9
	cg = cf
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 1
	ee = ec + ed
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if iD != 0 {
		ec = ee
		cg = cg + ed
		goto dd
	}
	ay = ee
l:
	ch = ay - g
de:
	if ch != 0 {
		goto df
	}
dg:
	G = 1
c:
	ck = G
E:
	if ck == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	iH = Fn9840(m, g)
	a = m.M
	b = m.StepsLeft
	cl = iH + 1
	m.StepsLeft = b - 1
	bs = Fn9848(m, cl)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto F
	}
	if cl == 0 {
		goto F
	}
	base.MemoryCopy(m, bs, g, cl)
F:
	if bs == 0 {
		goto D
	}
	ev = bs
	goto cQ
db:
	ch = 0
	goto de
df:
	ci = g + ch
	E = g
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if ef < 0 {
		goto di
	}
	ek = E + 1
	if uint32(ek) <= uint32(ci) {
		ab = ek
		goto e
	}
	ck = 0
	goto E
e:
	if uint32(ab) < uint32(ci) {
		E = ab
		goto dh
	}
	goto dg
dj:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if el&192 != 128 {
		G = L
		goto c
	}
	em = ej << 6
	if K == 2 {
		aa = em
		goto r
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if en&192 != 128 {
		G = L
		goto c
	}
	eo = (el&63 | em) << 6
	if K == 3 {
		aa = eo
		goto r
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if ep&192 != 128 {
		G = L
		goto c
	}
	eq = (en&63 | eo) << 6
	if K == 4 {
		aa = eq
		goto r
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if er&192 != 128 {
		G = L
		goto c
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if es&192 != 128 {
		G = L
		goto c
	}
	iG = int32(*(*int8)(unsafe.Add(a, uint32(E)+6)))
	if -65 < iG {
		G = L
		goto c
	}
	et = 63
	eu = 6
	aa = (es&et | (er<<(uint(eu)%32)&4032 | (ep&et|eq)<<12)) << (uint(eu) % 32)
r:
	if K != 2 {
		goto G
	}
	if uint32(aa) <= 127 {
		goto G
	}
	ab = az
	goto e
di:
	F = ef & 255
	if F&224 != 192 {
		goto dk
	}
	K = 2
	ej = F & 31
dl:
	L = 0
	az = E + K
	if uint32(ci) < uint32(az) {
		G = L
		goto c
	}
	if 2 <= uint32(K) {
		goto dj
	}
	ab = az
	goto e
dk:
	iE = base.B2i32(F&248 == 240)
	if F&248 == 240 {
		goto dm
	}
	eg = 0
dn:
	iF = base.B2i32(F&240 == 224)
	if F&240 == 224 {
		goto do
	}
	cj = eg
dp:
	if F&240 == 224 {
		goto dq
	}
	if F&248 == 240 {
		goto dr
	}
	eh = 0
ds:
	ei = eh
dt:
	if cj != 0 {
		K = cj
		ej = ei
		goto dl
	}
	ck = 0
	goto E
dm:
	eg = 4
	goto dn
do:
	cj = 3
	goto dp
dq:
	ei = F & 15
	goto dt
dr:
	eh = F & 7
	goto ds
G:
	if K != 3 {
		goto du
	}
	if !(uint32(aa) <= 2047) {
		ab = az
		goto e
	}
du:
	if K != 4 {
		G = L
		goto c
	}
	if uint32(aa) < 65536 {
		G = L
		goto c
	}
	ab = az
	goto e
cJ:
	ex = 0
	iJ = m.G1
	if iJ == 2 {
		goto dv
	}
	ey = ex
dw:
	iQ = m.G1
	if iQ == 2 {
		goto dx
	}
	ez = ex
dy:
	iX = m.G1
	if iX == 0 {
		goto dz
	}
	cm = ey
dA:
	iZ = m.G1
	eA = 0
	if base.B2i32(iZ == eA)|base.B2i32(ez == eA) != 0 {
		goto dB
	}
dC:
	i2 = m.G1
	if i2 == 0 {
		goto dD
	}
dE:
	jd = m.G1
	if jd == 1 {
		goto cM
	}
	goto cK
dv:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	ey = iP
	goto dw
dF:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	eB = 4
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + eB
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = cm
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + eB
	goto dE
dx:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	ez = iW
	goto dy
dz:
	iY = m.G0
	ac = iY - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 938
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 16864876
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(ac))) = 16789877
	cm = ac
	goto dA
dB:
	m.StepsLeft = b - 1
	i0 = Fn9809(m, 18694048, 17011899, cm)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto dF
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if bt == 0 {
		co = bt
		cp = g
		cq = k
		cr = T
		cs = h
		ct = d
		cu = P
		cv = n
		goto aV
	}
	bu = z + 16
	goto aI
aJ:
	m.StepsLeft = b - 1
	jn = Fn587(m, h, bu)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		o = c
		p = bu
		q = g
		r = k
		s = T
		t = h
		u = d
		v = P
		w = n
		x = 7
		goto a
	}
	bv = jn
	goto aK
aL:
	if bv == 0 {
		eC = c
		eD = bv
		eE = g
		eF = k
		eG = T
		cw = h
		eH = d
		eI = P
		eJ = n
		goto a1
	}
	m.G0 = z + 80
	m.StepsLeft = b
	return c
aM:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16826116)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		o = c
		p = aA
		q = aB
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = 8
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn3996(m, ad, 5)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		o = c
		p = ad
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = aN
		w = aO
		x = 9
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn3996(m, ae, 5)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		o = c
		p = aP
		q = ae
		r = aQ
		s = aR
		t = aS
		u = aT
		v = aU
		w = aV
		x = 10
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	jA = *(*int32)(unsafe.Add(a, _consts[18]))
	bw = jA
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3993(m, bw, 16789548, 0)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		o = bw
		p = co
		q = cp
		r = cq
		s = cr
		t = cs
		u = ct
		v = cu
		w = cv
		x = 11
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	jF = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = jF
	jG = *(*int32)(unsafe.Add(a, _consts[18]))
	cx = jG
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3993(m, cx, 16819710, z)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		o = cx
		p = eD
		q = eE
		r = eF
		s = eG
		t = cw
		u = eH
		v = eI
		w = eJ
		x = 12
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dv, dw, dx, dy, dz, p, dA, dB, dC, dD, dE, dF, j, V, I int32
	var J, bf, bg, dG, dH, dI, dJ, dK, dL, dM, l, dN, dO, bh, q, r int32
	var dP, dQ, bi, bj, ah, n, K, dR, W, ai, aj, dS, bk, dT, dU, L int32
	var dV, bl, dW, X, dX, o, s, dY, ak, dZ, d0, d1, d2, d3, bm, d4 int32
	var d5, Y, bn, d6, d7, d8, d9, ea, eb, ec, bo, ed, bp, t, bq, ee int32
	var ef, eg, br, eh, ei, bs, ej, ek, el, em, en, eo, ep, eq, bt, er int32
	var es, et, bu, eu, ev, ew, al, am, h, ex, ey, k, f, i, ez, eA int32
	var c, eB, Z, an, eC, bv, u, v, bw, eD, ao, ap, bx, by, bz, aq int32
	var bA, bB, bC, bD, bE, ar, e, eE, bF, eF, bG, eG, bH, eH, bI, eI int32
	var bJ, eJ, bK, eK, bL, eL, bM, eM, bN, eN, bO, eO, bP, eP, bQ, eQ int32
	var bR, eR, bS, eS, bT, eT, as, bU, bV, bW, aa, ab, bX, at, w, bY int32
	var bZ, b0, b1, d, b2, b3, b4, eU, b5, eV, b6, eW, b7, eX, b8, eY int32
	var b9, eZ, ca, e0, cb, e1, cc, e2, cd, e3, ce, e4, cf, e5, cg, e6 int32
	var ch, e7, ci, e8, cj, ck, e9, ac, au, cl, cm, ad, av, N, aw, ax int32
	var cn, co, cp, ay, cq, cr, cs, az, ct, cu, fa, aA, cv, cw, cx, cy int32
	var aB, aC, cz, x, cA, cB, fb, cC, fc, cD, fd, cE, fe, aD, cF, cG int32
	var cH, O, aE, cI, ff, cJ, cK, aF, cL, cM, cN, aG, cO, cP, fg, aH int32
	var cQ, cR, cS, cT, aI, aJ, cU, y, cV, cW, fh, cX, fi, cY, fj, cZ int32
	var fk, aK, c0, c1, c2, aL, aM, c3, fl, fm, c4, c5, c6, aN, c7, fn int32
	var c8, fo, aO, c9, fp, aP, fq, ae, aQ, aR, fr, fs, aS, P, da, aT int32
	var aU, aV, aW, db, aX, Q, aY, ft, aZ, dc, fu, a0, dd, de, z, df int32
	var dg, R, dh, a1, fv, a2, di, fw, dj, fx, a3, dk, fy, dl, dm, dn int32
	var do, a4, a5, dp, fz, dq, g, A, S, T, U, fA, fB, fC, dr, a6 int32
	var a7, a8, fD, fE, af, fF, fG, fH, ds, a9, ba, bb, fI, fJ, ag, fK int32
	var fL, fM, bc, bd, dt, du, fN, fO, be, fP, fQ, fR, B, C, D, E int32
	var F, fS, fT, fU, fV, fW, fX, G, fY, fZ, f0 int32
	H = 0
	dv = m.G1
	if dv == 2 {
		goto o
	}
	j = l0
	V = l1
	I = H
	J = H
	bf = H
	bg = H
p:
	dG = m.G1
	if dG == 2 {
		goto q
	}
	l = H
r:
	dN = m.G1
	if dN == 0 {
		goto s
	}
	q = bf
	r = bg
t:
	dP = m.G1
	if dP == 0 {
		goto u
	}
	ah = I
	n = J
	K = q
v:
	dR = m.G1
	if dR == 0 {
		goto w
	}
	aj = ah
x:
	dS = m.G1
	bk = 0
	if base.B2i32(dS == bk)|base.B2i32(l == bk) != 0 {
		goto y
	}
z:
	dU = m.G1
	if dU == 0 {
		goto A
	}
	L = aj
B:
	dV = m.G1
	if dV == 0 {
		goto C
	}
	o = j
	s = K
D:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
F:
	ev = m.G1
	if ev == 0 {
		goto G
	}
	A = o
	S = L
	T = n
	U = s
c:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
I:
	fC = m.G1
	if fC == 0 {
		goto J
	}
	dr = A
	a6 = S
	a7 = T
	a8 = U
K:
	fD = m.G1
	if fD == 0 {
		goto L
	}
	af = dr
M:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
O:
	fH = m.G1
	if fH == 0 {
		goto P
	}
	ds = af
	a9 = a6
	ba = a7
	bb = a8
Q:
	fI = m.G1
	if fI == 0 {
		goto R
	}
	ag = ds
S:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
U:
	fM = m.G1
	if fM == 0 {
		goto V
	}
	bc = ag
	bd = a9
	dt = ba
	du = bb
W:
	fN = m.G1
	if fN == 0 {
		goto X
	}
	be = bc
Y:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
aa:
	fR = m.G1
	if fR == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 24
	dz = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	j = dA
	V = dB
	I = dC
	J = dF
	bf = dD
	bg = dE
	goto p
b:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = F
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = D
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	m.StepsLeft = b
	return 0
q:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	l = dM
	goto r
s:
	dO = m.G0
	bh = dO - 16
	m.G0 = bh
	q = base.B2i32(j == 0)
	r = bh
	goto t
u:
	if q != 0 {
		A = j
		S = I
		T = J
		U = q
		goto c
	}
	if j&3 != 0 {
		A = j
		S = I
		T = J
		U = q
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if dQ&31 != 12 {
		A = j
		S = I
		T = J
		U = q
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bj = bi & -2
	ah = bj
	n = bi
	K = bj
	goto v
w:
	W = ah
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17924504 {
		L = W
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if ai != 0 {
		W = ai
		goto ac
	}
	aj = ai
	goto x
y:
	m.StepsLeft = b - 1
	Fn4019(m, K, 17924504)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		B = j
		C = aj
		D = n
		E = K
		F = 0
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bl = j + 20
	if n&1 == 0 {
		goto ad
	}
	X = bl
ae:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dX&1 == 0 {
		dr = X
		a6 = L
		a7 = n
		a8 = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = V
	o = X
	s = r + 12
	goto D
ad:
	dW = *(*int32)(unsafe.Add(a, uint32(bl)))
	X = dW
	goto ae
E:
	ak = 0
	dZ = m.G1
	if dZ == 2 {
		goto af
	}
	Y = s
	bn = ak
ag:
	d6 = m.G1
	if d6 == 2 {
		goto ah
	}
	bo = ak
ai:
	ed = m.G1
	if ed == 0 {
		goto aj
	}
	t = bn
	bq = ak
ak:
	ee = m.G1
	if ee == 0 {
		goto al
	}
am:
	eg = m.G1
	br = 0
	if base.B2i32(eg == br)|base.B2i32(bo == br) != 0 {
		goto an
	}
	bs = t
ao:
	ej = m.G1
	if ej == 0 {
		goto ap
	}
e:
	ek = m.G1
	if ek == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bu = 1
	eu = m.G1
	if eu == bu {
		B = o
		C = L
		D = n
		E = s
		F = bu
		goto b
	}
	goto F
af:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Y = d4
	bn = d5
	goto ag
aq:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = Y
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = t
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	goto f
ah:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bo = ec
	goto ai
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	t = bp
	bq = base.B2i32(bp == 0)
	goto ak
al:
	if bq != 0 {
		goto g
	}
	if t&3 != 0 {
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if ef&31 == 5 {
		goto e
	}
g:
	goto am
an:
	m.StepsLeft = b - 1
	eh = Fn6094(m, t, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aq
	}
	bs = eh
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs
	goto e
G:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ew&64 != 0 {
		ds = o
		a9 = L
		ba = n
		bb = s
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	am = al + 16
	h = o + 20
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if ex&32 != 0 {
		goto ar
	}
	k = am
as:
	f = *(*int32)(unsafe.Add(a, uint32(al)+12))
	i = -2
	if h == 0 {
		g = i
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ez == 0 {
		g = i
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if eA == 0 {
		g = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if c == 0 {
		g = i
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if eB != h {
		g = i
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch Z - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		g = i
		goto a
	default:
	}
	if Z == 666 {
		goto h
	}
	if Z != 42 {
		g = i
		goto a
	}
h:
	if k == 0 {
		g = i
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch an - 1 {
	case 0:
		goto at
	case 1:
		g = i
		goto a
	default:
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if fn != 0 {
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(f) < uint32(c8) {
		goto au
	}
	if an != 0 {
		ae = c8
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aO = fo<<1 - 2
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fp = 0
	*(*uint16)(unsafe.Add(a, uint32(aO+c9))) = uint16(fp)
	if aO != 0 {
		goto av
	}
aw:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP
	fq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ae = fq
i:
	aQ = ae
	aR = k + (f - ae)
j:
	fr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aQ
	fs = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	m.StepsLeft = b - 1
	Fn1234(m, c)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 3 <= uint32(aS) {
		goto ax
	}
	a5 = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 8589934592
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dp
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(h))) = fs
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	fz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dq = fz + a5
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dq
	g = dp
a:
	if g != 0 {
		bc = o
		bd = g
		dt = am
		du = s
		goto W
	}
	m.G0 = r + 16
	m.StepsLeft = b
	return V
ar:
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	k = ey
	goto as
at:
	if Z != 42 {
		g = i
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if eC != 0 {
		g = i
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+48))
	u = bv & 65535
	v = int32(uint32(bv) >> 16)
	bw = 1
	if f == bw {
		goto az
	}
	if k != 0 {
		goto aA
	}
	c6 = bw
aB:
	aN = c6
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = aN
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(c7) <= uint32(f) {
		ae = c7
		goto i
	}
	aQ = f
	aR = k
	goto j
az:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ao = u + eD
	if 65520 < uint32(ao) {
		goto aC
	}
	ap = ao
aD:
	bx = ap + v
	by = bx << 16
	if 65520 < uint32(bx) {
		goto aE
	}
	bz = by
aF:
	aN = bz | ap
	goto k
aC:
	ap = ao - 65521
	goto aD
aE:
	bz = by + 983040
	goto aF
aA:
	if 16 <= uint32(f) {
		goto aG
	}
	if f == 0 {
		O = u
		aE = v
		goto l
	}
	co = f & 3
	if co == 0 {
		goto aH
	}
	cp = f
	ay = k
	cq = u
	cr = v
	cs = co
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	ct = ay + az
	cu = cp - az
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aA = cq + fa
	cv = aA + cr
	cw = cs - az
	if cw != 0 {
		cp = cu
		ay = ct
		cq = aA
		cr = cv
		cs = cw
		goto aI
	}
	cx = cu
	cy = ct
	aB = aA
	aC = cv
aJ:
	if uint32(f) < 4 {
		O = aB
		aE = aC
		goto l
	}
	cz = cx
	x = cy
	cA = aB
	cB = aC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	cC = cA + fb
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	cD = cC + fc
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	cE = cD + fd
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	aD = cE + fe
	cF = aD + (cE + (cD + (cB + cC)))
	cG = 4
	cH = cz - cG
	if cH != 0 {
		cz = cH
		x = x + cG
		cA = aD
		cB = cF
		goto aK
	}
	O = aD
	aE = cF
l:
	cI = 65521
	ff = base.I32_rem_u_s(aE, cI)
	if 65520 < uint32(O) {
		goto aL
	}
	cJ = O
aM:
	aN = ff<<16 | cJ
	goto k
m:
	c6 = c5<<16 | c4
	goto aB
d:
	c3 = 65521
	fl = base.I32_rem_u_s(aM, c3)
	fm = base.I32_rem_u_s(aL, c3)
	c4 = fm
	c5 = fl
	goto m
n:
	if uint32(N) < 4 {
		aL = aI
		aM = aJ
		goto d
	}
	cU = cS
	y = cT
	cV = aI
	cW = aJ
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cX = cV + fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	cY = cX + fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	cZ = cY + fj
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	aK = cZ + fk
	c0 = aK + (cZ + (cY + (cW + cX)))
	c1 = 4
	c2 = cU - c1
	if c2 != 0 {
		cU = c2
		y = y + c1
		cV = aK
		cW = c0
		goto aN
	}
	aL = aK
	aM = c0
	goto d
aO:
	cK = N
	aF = av
	cL = aw
	cM = ax
	cN = cn
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 1
	cO = aF + aG
	cP = cK - aG
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aH = cL + fg
	cQ = aH + cM
	cR = cN - aG
	if cR != 0 {
		cK = cP
		aF = cO
		cL = aH
		cM = cQ
		cN = cR
		goto aP
	}
	cS = cP
	cT = cO
	aI = aH
	aJ = cQ
	goto n
aG:
	if 5552 <= uint32(f) {
		goto aQ
	}
	bY = k
	bZ = f
	b0 = u
	b1 = v
aR:
	d = bY
	b2 = bZ
	b3 = b0
	b4 = b1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b5 = b3 + eU
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	b6 = b5 + eV
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	b7 = b6 + eW
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	b8 = b7 + eX
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	b9 = b8 + eY
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ca = b9 + eZ
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	cb = ca + e0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	cc = cb + e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	cd = cc + e2
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ce = cd + e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	cf = ce + e4
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	cg = cf + e5
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	ch = cg + e6
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	ci = ch + e7
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	cj = ci + e8
	ck = 15
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ck))))
	ac = cj + e9
	au = b5 + b4 + b6 + b7 + b8 + b9 + ca + cb + cc + cd + ce + cf + cg + ch + ci + cj + ac
	cl = 16
	cm = d + cl
	ad = b2 - cl
	if uint32(ck) < uint32(ad) {
		d = cm
		b2 = ad
		b3 = ac
		b4 = au
		goto aS
	}
	if ad == 0 {
		aL = ac
		aM = au
		goto d
	}
	av = cm
	N = ad
	aw = ac
	ax = au
aT:
	cn = N & 3
	if cn != 0 {
		goto aO
	}
	cS = N
	cT = av
	aI = aw
	aJ = ax
	goto n
aQ:
	aq = k
	bA = f
	bB = u
	bC = v
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = bB
	bE = bC
	ar = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aq + ar
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bF = bD + eE
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bG = bF + eF
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bH = bG + eG
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bI = bH + eH
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bJ = bI + eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bK = bJ + eJ
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bL = bK + eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bM = bL + eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bN = bM + eM
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bO = bN + eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bP = bO + eO
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	bQ = bP + eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bR = bQ + eQ
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bS = bR + eR
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	bT = bS + eS
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	as = bT + eT
	bU = bF + bE + bG + bH + bI + bJ + bK + bL + bM + bN + bO + bP + bQ + bR + bS + bT + as
	bV = ar + 16
	if bV != 5552 {
		bD = as
		bE = bU
		ar = bV
		goto aV
	}
	bW = 65521
	aa = base.I32_rem_u_s(bU, bW)
	ab = base.I32_rem_u_s(as, bW)
	bX = 5552
	at = aq + bX
	w = bA - bX
	if 5551 < uint32(w) {
		aq = at
		bA = w
		bB = ab
		bC = aa
		goto aU
	}
	if w == 0 {
		c4 = ab
		c5 = aa
		goto m
	}
	if uint32(w) < 16 {
		av = at
		N = w
		aw = ab
		ax = aa
		goto aT
	}
	bY = at
	bZ = w
	b0 = ab
	b1 = aa
	goto aR
aH:
	cx = f
	cy = k
	aB = u
	aC = v
	goto aJ
aL:
	cJ = O - cI
	goto aM
au:
	aQ = f
	aR = k
	goto j
av:
	base.MemoryFill(m, c9, int32(0), aO)
	goto aw
ax:
	P = aS
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	db = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if P&1 != 0 {
		goto aX
	}
	a0 = Q
	dd = da
	de = P - 2
aY:
	if P != 3 {
		goto aZ
	}
	dn = a0
a0:
	do = 2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dn
	m.StepsLeft = b - 1
	Fn1234(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(do) < uint32(a4) {
		P = a4
		goto aW
	}
	a5 = a4
	goto ay
aX:
	aY = 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(Q+db+2))))
	aZ = int32(int64(ft)^int64(da<<(uint(aX)%32))) & aW
	dc = aV + aZ<<(uint(aY)%32)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	*(*uint16)(unsafe.Add(a, uint32(aU+Q&aT<<(uint(aY)%32)))) = uint16(fu)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(dc))) = uint16(Q)
	a0 = Q + aY
	dd = aZ
	de = P - 3
	goto aY
aZ:
	z = a0
	df = dd
	dg = de
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	dh = z + db
	a1 = 2
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(dh+a1))))
	a2 = int32(int64(fv)^int64(df<<(uint(aX)%32))) & aW
	di = aV + a2<<(uint(R)%32)
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	*(*uint16)(unsafe.Add(a, uint32(aU+z&aT<<(uint(R)%32)))) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a2
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(z)
	dj = z + R
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(dh+3))))
	a3 = int32(int64(fx)^int64(a2<<(uint(aX)%32))) & aW
	dk = aV + a3<<(uint(R)%32)
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	*(*uint16)(unsafe.Add(a, uint32(aU+aT&dj<<(uint(R)%32)))) = uint16(fy)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a3
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(dj)
	dl = z + a1
	dm = dg - a1
	if dm != 0 {
		z = dl
		df = a3
		dg = dm
		goto a1
	}
	dn = dl
	goto a0
H:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16848381)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		B = A
		C = S
		D = T
		E = U
		F = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fE = *(*int32)(unsafe.Add(a, _consts[20]))
	af = fE
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		B = af
		C = a6
		D = a7
		E = a8
		F = 3
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fJ = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = fJ
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		B = ag
		C = a9
		D = ba
		E = bb
		F = 4
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fO = *(*int32)(unsafe.Add(a, uint32(bc)+44))
	be = fO
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1350(m, bd, be)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		B = be
		C = bd
		D = dt
		E = du
		F = 5
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1295(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, fX, fY, fZ, f0, f1, z, f2, f3, f4, f5, f6, f7, f8, f9, u int32
	var bY, an, dF, ao, w, dG, g, ga, gb, gc, gd, ge, gf, gg, i, gh int32
	var dH, bZ, V, ap, aq, gi, gj, dI, dJ, b0, L, N, gk, ar, dK, b1 int32
	var b2, b3, gl, dL, gm, gn, b4, as, gp, dM, gq, a2, gr, c, a3, gs int32
	var b5, gt, gu, gv, gw, gx, dN, gy, gz, a4, dO, gA, gB, gC, gD, gE int32
	var gF, gG, dP, gH, dQ, O, dR, gI, gJ, gK, dS, gL, gM, b6, gN, dT int32
	var gO, gP, gQ, gR, gS, gT, gU, dU, gV, gW, gX, dV, dW, gY, b7, gZ int32
	var g0, b8, dX, g1, g2, dY, dZ, g3, t, a5, W, j, g4, d0, g5, d1 int32
	var d2, g6, b9, g7, h, g8, ca, X, g9, ha, d, hb, d3, d4, hc, hd int32
	var he, cb, cc, d5, d6, d7, d8, d9, a6, cd, ce, ea, eb, cf, cg, ec int32
	var ed, ee, ef, eg, eh, ei, ch, a7, a8, ej, ek, el, at, em, a9, hf int32
	var au, ci, en, ba, bb, cj, eo, ep, eq, av, bc, aw, Y, hg, er, hh int32
	var es, hi, bd, ck, hj, cl, cm, P, cn, co, be, cp, hk, et, eu, ev int32
	var ew, hl, hm, ex, bf, bg, bh, hn, cq, ho, hp, hq, hr, hs, bi, ht int32
	var hu, hv, hw, A, ax, ey, ez, hx, hy, hz, hA, hB, hC, hD, bj, hE int32
	var cr, hF, bk, Q, hG, eA, hH, hI, cs, hJ, Z, hK, eB, ct, hL, eC int32
	var ay, aa, bl, hM, eD, hN, hO, cu, hP, hQ, bm, hR, eE, hS, hT, bn int32
	var ab, eF, bo, hU, eG, cv, hV, hW, hX, eH, hY, cw, cx, cy, cz, cA int32
	var hZ, h0, h1, h2, h3, h4, bp, h5, h6, h7, h8, h9, cB, bq, eI, cC int32
	var az, aA, ia, aB, ib, ic, id, ie, ig, aC, ih, ii, ij, ik, il, br int32
	var eJ, eK, eL, eM, im, in, io, ip, iq, ir, is, bs, it, iu, eN, eO int32
	var eP, cD, iv, iw, aD, aE, aF, bt, ix, eQ, bu, iy, eR, iz, iA, aG int32
	var iB, eS, ac, eT, iC, eU, bv, iD, iE, eV, iF, ad, iG, cE, iH, eW int32
	var iI, iJ, cF, iK, iL, eX, iM, cG, cH, cI, cJ, iN, iO, iP, iQ, iR int32
	var iS, aH, iT, iU, iV, eY, iW, ae, iX, iY, iZ, i0, cK, i1, bw, bx int32
	var eZ, af, e0, i2, e1, R, by, i3, cL, bz, i4, i5, i6, cM, i7, cN int32
	var cO, i8, e2, cP, i9, e3, e4, B, cQ, e5, cR, ja, cS, f, jb, cT int32
	var ag, jc, jd, e, je, e6, e7, jf, jg, jh, cU, cV, e8, e9, fa, fb int32
	var fc, bA, cW, cX, fd, fe, cY, cZ, ff, fg, fh, fi, fj, fk, fl, c0 int32
	var bB, bC, fm, fn, fo, aI, fp, bD, ji, aJ, c1, fq, bE, bF, c2, fr int32
	var fs, ft, aK, bG, aL, ah, jj, fu, jk, fv, jl, bH, c3, jm, c4, c5 int32
	var S, bI, ai, bJ, aM, v, jn, fw, c6, c7, fx, T, bK, U, x, C int32
	var jo, fy, jp, aN, jq, jr, js, jt, ju, aO, jv, jw, jx, jy, jz, bL int32
	var fz, fA, fB, fC, jA, jB, jC, jD, jE, jF, jG, bM, jH, jI, fD, fE int32
	var fF, c8, jJ, jK, aP, aQ, aR, bN, jL, fG, bO, jM, fH, jN, jO, aS int32
	var jP, fI, aj, fJ, jQ, fK, bP, jR, jS, fL, jT, ak, jU, c9, jV, fM int32
	var jW, jX, da, jY, jZ, fN, j0, db, dc, dd, de, j1, j2, j3, j4, j5 int32
	var j6, aT, j7, j8, j9, fO, ka, al, kb, kc, kd, ke, df, kf, bQ, aU int32
	var aV, kg, kh, ki, dg, kj, dh, di, dj, dk, dl, bR, kk, kl, bS, km int32
	var kn, ko, dm, bT, bU, dn, bV, do, dp, kp, kq, kr, fP, D, E, F int32
	var y, G, H, I, ks, am, aW, aX, aY, aZ, a0, a1, kt, ku, kv, fQ int32
	var dq, dr, ds, dt, du, dv, kw, kx, bW, ky, kz, kA, fR, dw, dx, dy int32
	var dz, dA, dB, kB, kC, bX, kD, kE, kF, dC, fS, fT, dD, fU, fV, fW int32
	var kG, kH, dE, kI, kJ, kK, k, l, n, o, p, q, r, s, kL, kM int32
	var kN, kO, kP, kQ, J, kR, kS, kT int32
	K = 0
	fX = m.G1
	if fX == 2 {
		goto y
	}
	u = l0
	bY = l1
	an = K
	dF = K
	ao = K
	w = K
	dG = K
	g = K
z:
	ga = m.G1
	if ga == 2 {
		goto A
	}
	i = K
B:
	gh = m.G1
	if gh == 0 {
		goto C
	}
	V = bY
	ap = dF
	aq = dG
D:
	gi = m.G1
	if gi == 0 {
		goto E
	}
	b0 = V
	L = ap
	N = ao
F:
	gk = m.G1
	if gk == 0 {
		goto G
	}
	b2 = b0
	b3 = an
H:
	gl = m.G1
	dL = 0
	if base.B2i32(gl == dL)|base.B2i32(i == dL) != 0 {
		goto I
	}
J:
	gn = m.G1
	if gn == 0 {
		goto K
	}
	b4 = b2
	as = b3
L:
	gp = m.G1
	if gp == 0 {
		goto M
	}
	c = u
	a3 = b4
N:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(i == 1) != 0 {
		goto O
	}
	b7 = a3
P:
	gZ = m.G1
	if gZ == 0 {
		goto Q
	}
	t = b7
	a5 = as
	W = L
	j = N
R:
	g4 = m.G1
	if g4 == 0 {
		goto S
	}
	co = a5
	be = W
	cp = w
T:
	hk = m.G1
	if hk == 0 {
		goto U
	}
	bf = co
	bg = be
	bh = cp
V:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(i == 2) != 0 {
		goto W
	}
X:
	h9 = m.G1
	if h9 == 0 {
		goto Y
	}
	cC = bf
	az = bg
	aA = bh
Z:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(i == 3) != 0 {
		goto aa
	}
	ae = cC
ab:
	iX = m.G1
	if iX == 0 {
		goto ac
	}
ad:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(i == 4) != 0 {
		goto ae
	}
	cK = t
af:
	i1 = m.G1
	if i1 == 0 {
		goto ag
	}
	bx = cK
	eZ = ae
	af = az
	e0 = aA
ah:
	i2 = m.G1
	if i2 == 0 {
		goto ai
	}
	R = eZ
	by = e0
aj:
	i3 = m.G1
	if i3 == 0 {
		goto ak
	}
	bz = by
al:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(i == 5) != 0 {
		goto am
	}
	cM = R
an:
	i7 = m.G1
	if i7 == 0 {
		e2 = cM
		cP = bz
		goto ao
	}
	cN = cM
	cO = bz
l:
	i8 = m.G1
	if i8 == 0 {
		goto ap
	}
aq:
	e2 = cN
	cP = cO
ao:
	i9 = m.G1
	if i9 == 0 {
		goto ar
	}
	e4 = e2
as:
	B = bx
	cQ = e4
	e5 = af
	cR = cP
at:
	ja = m.G1
	if ja == 0 {
		goto au
	}
	ai = cQ
	bJ = e5
	aM = cR
	v = g
av:
	jn = m.G1
	if jn == 0 {
		goto aw
	}
	T = B
	bK = ai
	U = bJ
	x = j
	C = aM
ax:
	jo = m.G1
	if C != 0 {
		goto ay
	}
	fy = 1
az:
	if fy != 0 {
		goto aA
	}
	aU = T
	aV = bK
aB:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(i == 8) != 0 {
		goto aC
	}
	dg = c
aD:
	kj = m.G1
	if kj == 0 {
		D = dg
		E = aU
		F = aV
		y = U
		G = x
		H = C
		I = v
		goto b
	}
	dh = dg
	di = aU
	dj = aV
	dk = U
	dl = x
	bR = C
aE:
	kk = m.G1
	if kk == 0 {
		goto aF
	}
	bS = dh
aG:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(i == 9) != 0 {
		goto aH
	}
aI:
	ko = m.G1
	if ko == 0 {
		goto aJ
	}
	dm = bS
	bT = di
	bU = dj
	dn = dk
	bV = dl
	do = bR
	dp = v
aK:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(i == 10) != 0 {
		goto aL
	}
	fP = dm
aM:
	D = fP
	E = bT
	F = bU
	y = dn
	G = bV
	H = do
	I = dp
b:
	ks = m.G1
	if ks == 0 {
		goto aN
	}
	am = D
	aW = E
	aX = F
	aY = y
	aZ = G
	a0 = H
	a1 = I
f:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(i == 11) != 0 {
		goto aO
	}
aP:
	kv = m.G1
	if kv == 0 {
		goto aQ
	}
	fQ = am
	dq = aW
	dr = aX
	ds = aY
	dt = aZ
	du = a0
	dv = a1
aR:
	kw = m.G1
	if kw == 0 {
		goto aS
	}
	bW = fQ
aT:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(i == 12) != 0 {
		goto aU
	}
aV:
	kA = m.G1
	if kA == 0 {
		goto aW
	}
	fR = bW
	dw = dq
	dx = dr
	dy = ds
	dz = dt
	dA = du
	dB = dv
aX:
	kB = m.G1
	if kB == 0 {
		goto aY
	}
	bX = fR
aZ:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(i == 13) != 0 {
		goto a0
	}
a1:
	kF = m.G1
	if kF == 0 {
		goto a2
	}
	dC = bX
	fS = dw
	fT = dx
	dD = dy
	fU = dz
	fV = dA
	fW = dB
a3:
	kG = m.G1
	if kG == 0 {
		goto a4
	}
	dE = dC
a5:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(i == 14) != 0 {
		goto a6
	}
a7:
	kK = m.G1
	if kK == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 32
	f1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)))
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	u = f2
	bY = f9
	an = f3
	dF = f4
	ao = f5
	w = f6
	dG = f7
	g = f8
	goto z
a:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = s
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = r
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 32
	m.StepsLeft = b
	return 0
A:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	i = gg
	goto B
C:
	dH = m.G0
	bZ = dH - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = bY
	V = base.B2i32(u == 0)
	ap = dH
	aq = bZ
	goto D
E:
	if V != 0 {
		am = u
		aW = V
		aX = an
		aY = ap
		aZ = ao
		a0 = w
		a1 = g
		goto f
	}
	if u&3 != 0 {
		am = u
		aW = V
		aX = an
		aY = ap
		aZ = ao
		a0 = w
		a1 = g
		goto f
	}
	gj = *(*int32)(unsafe.Add(a, uint32(u)))
	if gj&31 != 12 {
		am = u
		aW = V
		aX = an
		aY = ap
		aZ = ao
		a0 = w
		a1 = g
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dJ = dI & -2
	b0 = dJ
	L = dJ
	N = dI
	goto F
G:
	ar = b0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = base.B2i32(ar == 17924504)
	if ar == 17924504 {
		b4 = ar
		as = dK
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	if b1 != 0 {
		ar = b1
		goto a9
	}
	b2 = b1
	b3 = dK
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, L, 17924504)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		k = u
		l = b2
		n = b3
		o = L
		p = N
		q = w
		r = g
		s = 0
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dM = u + 20
	if N&1 == 0 {
		goto ba
	}
	a2 = dM
bb:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if gr&1 == 0 {
		fQ = a2
		dq = b4
		dr = as
		ds = L
		dt = N
		du = w
		dv = g
		goto aR
	}
	c = a2
	a3 = aq + 12
	goto N
ba:
	gq = *(*int32)(unsafe.Add(a, uint32(dM)))
	a2 = gq
	goto bb
O:
	b5 = 0
	gt = m.G1
	if gt == 2 {
		goto bc
	}
	a4 = a3
	dO = b5
bd:
	gA = m.G1
	if gA == 2 {
		goto be
	}
	dP = b5
bf:
	gH = m.G1
	if gH == 0 {
		goto bg
	}
	O = dO
	dR = b5
bh:
	gI = m.G1
	if gI == 0 {
		goto bi
	}
bj:
	gK = m.G1
	dS = 0
	if base.B2i32(gK == dS)|base.B2i32(dP == dS) != 0 {
		goto bk
	}
	b6 = O
bl:
	gN = m.G1
	if gN == 0 {
		goto bm
	}
bn:
	dT = b6
bo:
	gO = m.G1
	if gO == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dW = 1
	gY = m.G1
	if gY == dW {
		k = c
		l = a3
		n = as
		o = L
		p = N
		q = w
		r = g
		s = dW
		goto a
	}
	b7 = dV
	goto P
bc:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 8
	gx = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(dN)))
	gz = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	a4 = gy
	dO = gz
	goto bd
bq:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = a4
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = O
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 8
	dV = 0
	goto m
be:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	dP = gG
	goto bf
bg:
	dQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	O = dQ
	dR = base.B2i32(dQ == 0)
	goto bh
bi:
	if dR != 0 {
		goto n
	}
	if O&3 != 0 {
		goto n
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if gJ&31 == 5 {
		dT = O
		goto bo
	}
n:
	goto bj
bk:
	m.StepsLeft = b - 1
	gL = Fn6094(m, O, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto bq
	}
	b6 = gL
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(a4))) = b6
	goto bn
bp:
	dV = dT
	goto m
Q:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g0&64 != 0 {
		fR = c
		dw = b7
		dx = as
		dy = L
		dz = N
		dA = w
		dB = g
		goto aX
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	dX = b8 + 16
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	if g1&32 != 0 {
		goto br
	}
	dY = dX
bs:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	t = g3
	a5 = base.B2i32(dZ == 2)
	W = dZ
	j = dY
	goto R
br:
	g2 = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = g2
	goto bs
S:
	if a5 != 0 {
		B = t
		cQ = a5
		e5 = W
		cR = w
		goto at
	}
	d0 = W + 16
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	d1 = 0
	d2 = base.B2i32(g5&32 == d1)
	if d2 == d1 {
		goto bt
	}
	b9 = d0
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b9
	g7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g7
	h = c + 20
	g8 = m.G0
	ca = g8 - 16
	X = -2
	if h == 0 {
		P = X
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if g9 == 0 {
		P = X
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ha == 0 {
		P = X
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if d == 0 {
		P = X
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	if hb != h {
		P = X
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(d3-16180) {
		P = X
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d4 != 0 {
		goto o
	}
	hc = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if 8 <= uint32(hc) {
		goto o
	}
	cn = -5
p:
	co = b9
	be = cn
	cp = d2
	goto T
bt:
	g6 = *(*int32)(unsafe.Add(a, uint32(d0)))
	b9 = g6
	goto bu
c:
	cn = P
	goto p
o:
	if d3 == 16211 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16211
	he = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cc = int32(uint32(he) >> (uint(cb&7) % 32))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cc
	if 8 <= uint32(cb) {
		goto bw
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = em
	a9 = em
q:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = a9
	hf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = a9
	ci = hf
bx:
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = 0
	if ci == ba {
		aw = au
		Y = ba
		goto g
	}
	if 3 < uint32(au) {
		aw = au
		Y = ba
		goto g
	}
	bb = au
	cj = ba
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cj+en))))
	if eo != 0 {
		goto bz
	}
	ep = 4 - bb
bA:
	if 2 <= uint32(bb) {
		goto bB
	}
	eq = 0
bC:
	if eq == eo {
		goto bD
	}
	av = ep
bE:
	bc = cj + 1
	if uint32(ci) <= uint32(bc) {
		aw = av
		Y = bc
		goto g
	}
	if uint32(av) < 4 {
		bb = av
		cj = bc
		goto by
	}
	aw = av
	Y = bc
g:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + en
	hg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	er = hg + Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = er
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = hh - Y
	if aw != 4 {
		goto bF
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if es != -1 {
		goto bG
	}
	bd = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bd
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ck
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ck
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ck
	hj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bd != 0 {
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 16191
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cl
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 32768
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = es
	cm = d + 1332
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cm
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = hj
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = er
	P = cl
	goto c
bv:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	au = hd
	ci = d4
	goto bx
bw:
	d5 = cb - 8
	d6 = 3
	d7 = int32(uint32(d5)>>(uint(d6)%32)) + 1
	d8 = d7 & d6
	if 24 <= uint32(d5) {
		goto bK
	}
	ea = cc
	eb = 0
bL:
	cf = ea
	cg = eb
	ec = d8
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(ca+12+cg))) = uint8(cf)
	ed = int32(uint32(cf) >> 8)
	ee = 1
	ef = cg + ee
	eg = ec - ee
	if eg != 0 {
		cf = ed
		cg = ef
		ec = eg
		goto bM
	}
	eh = ed
	ei = ef - 1
bN:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = eh
	a7 = ch
	a8 = ch
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ca+12+a8))))
	if ej != 0 {
		goto bP
	}
	ek = 4 - a7
bQ:
	if 2 <= uint32(a7) {
		goto bR
	}
	el = 0
bS:
	if el == ej {
		goto bT
	}
	at = ek
bU:
	if uint32(ei) <= uint32(a8) {
		a9 = at
		goto q
	}
	if uint32(at) < 4 {
		a7 = at
		a8 = a8 + 1
		goto bO
	}
	a9 = at
	goto q
bK:
	d9 = cc
	a6 = -1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ca+a6+13))) = d9
	cd = 0
	ce = a6 + 4
	if 0-d7&1073741820+ce != -1 {
		d9 = cd
		a6 = ce
		goto bV
	}
	if d8 == 0 {
		eh = cd
		ei = ce
		goto bN
	}
	ea = cd
	eb = a6 + 5
	goto bL
bP:
	ek = 0
	goto bQ
bR:
	el = 255
	goto bS
bT:
	at = a7 + 1
	goto bU
bz:
	ep = 0
	goto bA
bB:
	eq = 255
	goto bC
bD:
	av = bb + 1
	goto bE
bF:
	cn = -3
	goto p
bG:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = hi & -5
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bd & 1
	goto bJ
U:
	if be != 0 {
		bx = t
		eZ = co
		af = be
		e0 = cp
		goto ah
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eu = et + 16
	ev = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(et)+1)))
	hl = base.B2i32(ew&32 == 0)
	if ew&32 == 0 {
		goto bW
	}
	hm = *(*int32)(unsafe.Add(a, uint32(eu)))
	ex = hm
bX:
	bf = hl
	bg = ev - ex
	bh = ev
	goto V
bW:
	ex = eu
	goto bX
W:
	cq = 0
	ho = m.G1
	if ho == 2 {
		goto bY
	}
	A = c
	ax = bg
	ey = cq
	ez = cq
bZ:
	hx = m.G1
	if hx == 2 {
		goto b0
	}
	bj = cq
b1:
	hE = m.G1
	if hE == 0 {
		goto b2
	}
	bk = ey
	Q = ez
b3:
	hG = m.G1
	if hG == 0 {
		goto b4
	}
	ay = ax
	aa = bk
	bl = Q
b5:
	hM = m.G1
	eD = 0
	if base.B2i32(hM == eD)|base.B2i32(bj == eD) != 0 {
		goto b6
	}
	cu = bl
b7:
	hP = m.G1
	if hP == 0 {
		goto b8
	}
	bm = A
b9:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(bj == 1) != 0 {
		goto ca
	}
cb:
	hT = m.G1
	if hT == 0 {
		goto e
	}
	bn = bm
	ab = ay
	eF = aa
	bo = cu
cc:
	hU = m.G1
	if hU == 0 {
		goto cd
	}
	cv = eF
ce:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(bj == 2) != 0 {
		goto cf
	}
	eH = ab
cg:
	hY = m.G1
	if hY == 0 {
		goto ch
	}
e:
	h8 = m.G1
	if h8 == 1 {
		k = c
		l = t
		n = bf
		o = bg
		p = j
		q = bh
		r = g
		s = 2
		goto a
	}
	goto X
bY:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(bi)))
	hu = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	A = ht
	ax = hw
	ey = hu
	ez = hv
	goto bZ
h:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = cA
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cw
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cz
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 16
	goto e
b0:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	bj = hD
	goto b1
b2:
	cr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cr == 2 {
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	bk = hF
	Q = cr
	goto b3
b4:
	if bk != 0 {
		bn = A
		ab = ax
		eF = bk
		bo = Q
		goto cc
	}
	eA = Q + 16
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if hH&32 != 0 {
		goto ci
	}
	cs = eA
cj:
	hJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Z = hJ - ax
	if 0 < Z {
		goto ck
	}
	eB = Q
cl:
	ct = 0
	hL = base.B2i32(ct < Z)
	if ct < Z {
		goto cm
	}
	eC = ct
cn:
	ay = hL
	aa = eC
	bl = eB
	goto b5
ci:
	hI = *(*int32)(unsafe.Add(a, uint32(eA)))
	cs = hI
	goto cj
ck:
	if Z != 0 {
		goto co
	}
cp:
	hK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eB = hK
	goto cl
co:
	base.MemoryCopy(m, cs, ax+cs, Z)
	goto cp
cm:
	eC = Z
	goto cn
b6:
	m.StepsLeft = b - 1
	hN = Fn7528(m, bl, aa)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		cw = A
		cx = ay
		cy = aa
		cz = bl
		cA = 0
		goto h
	}
	cu = hN
	goto b7
b8:
	if ay != 0 {
		hQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
		bm = hQ
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 2
	goto e
ca:
	m.StepsLeft = b - 1
	Fn7561(m, bm, aa)
	a = m.M
	b = m.StepsLeft
	eE = 1
	hS = m.G1
	if hS == eE {
		cw = bm
		cx = ay
		cy = aa
		cz = cu
		cA = eE
		goto h
	}
	goto cb
cd:
	eG = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if !(eG <= ab) {
		cv = eG - ab
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 2
	goto e
cf:
	m.StepsLeft = b - 1
	hW = Fn7621(m, bo, ab, cv)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		cw = bn
		cx = ab
		cy = cv
		cz = bo
		cA = 2
		goto h
	}
	eH = hW
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = eH
	goto e
Y:
	cB = 6
	if t <= 0 {
		D = c
		E = t
		F = bf
		y = cB
		G = j
		H = bh
		I = g
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = base.B2i32(bq != 2)
	if bq != 2 {
		dm = c
		bT = t
		bU = bq
		dn = cB
		bV = j
		do = eI
		dp = g
		goto aK
	}
	cC = bq
	az = cB
	aA = eI
	goto Z
aa:
	aB = 0
	ib = m.G1
	if ib == 2 {
		goto cq
	}
	br = t
	eJ = aB
	eK = aB
	eL = aB
	eM = aB
cr:
	im = m.G1
	if im == 2 {
		goto cs
	}
	bs = aB
ct:
	it = m.G1
	if it == 0 {
		goto cu
	}
	aD = eJ
	aE = eK
	aF = eL
	bt = eM
cv:
	ix = m.G1
	if ix == 0 {
		goto cw
	}
	bu = br
cx:
	iy = m.G1
	eR = 0
	if base.B2i32(iy == eR)|base.B2i32(bs == eR) != 0 {
		goto cy
	}
	aG = aD
cz:
	iB = m.G1
	if iB == 0 {
		goto cA
	}
	ac = bu
	eT = aG
cB:
	iC = m.G1
	if iC == 0 {
		goto cC
	}
	bv = eT
cD:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bs == 1) != 0 {
		goto cE
	}
	ad = bv
cF:
	iG = m.G1
	if iG == 0 {
		goto cG
	}
	cE = aE
cH:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bs == 2) != 0 {
		goto cI
	}
	cF = ac
cJ:
	iK = m.G1
	if iK == 0 {
		goto cK
	}
cL:
	eX = ad
cM:
	iM = m.G1
	if iM == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iW = m.G1
	if iW == 1 {
		k = c
		l = t
		n = cC
		o = az
		p = j
		q = aA
		r = g
		s = 3
		goto a
	}
	ae = eY
	goto ab
cq:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 20
	ig = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(aC)))
	ii = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	il = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	br = ih
	eJ = il
	eK = ii
	eL = ij
	eM = ik
	goto cr
i:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = cJ
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = bt
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 20
	eY = 0
	goto r
cs:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bs = is
	goto ct
cu:
	iu = m.G0
	eN = iu - 16
	m.G0 = eN
	eO = br + 17
	eP = 24
	if uint32(eP) < uint32(eO) {
		goto cO
	}
	cD = eP
cP:
	m.StepsLeft = b - 1
	iv = Fn4579(m, cD)
	a = m.M
	b = m.StepsLeft
	iw = *(*int32)(unsafe.Add(a, _consts[23]))
	aD = base.B2i32(iv == 0)
	aE = cD
	aF = eN
	bt = iw
	goto cv
cO:
	cD = eO
	goto cP
cw:
	if aD != 0 {
		ac = br
		eT = aD
		goto cB
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = eQ
	bu = eQ
	goto cx
cy:
	m.StepsLeft = b - 1
	iz = Fn4462(m, bu, bt, 5, aE)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		cG = bu
		cH = aD
		cI = aE
		cJ = 0
		goto i
	}
	aG = iz
	goto cz
cA:
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+16))) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(aG+12))) = eS
	eX = aG
	goto cM
cC:
	eU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = eU
	bv = eU
	goto cD
cE:
	m.StepsLeft = b - 1
	iE = Fn4462(m, bv, bt, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eV = 1
	iF = m.G1
	if iF == eV {
		cG = ac
		cH = bv
		cI = aE
		cJ = eV
		goto i
	}
	ad = iE
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(ad+20))) = ac
	*(*int64)(unsafe.Add(a, uint32(ad+12))) = 0
	cE = ad + 16
	goto cH
cI:
	eW = 1
	m.StepsLeft = b - 1
	iI = Fn4617(m, ac, eW)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == eW {
		cG = ac
		cH = ad
		cI = cE
		cJ = 2
		goto i
	}
	cF = iI
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(iL)
	goto cL
cN:
	m.G0 = aF + 16
	eY = eX
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	goto ad
ae:
	m.StepsLeft = b - 1
	iZ = Fn7565(m, ae, j, t)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		k = c
		l = t
		n = ae
		o = az
		p = j
		q = aA
		r = g
		s = 4
		goto a
	}
	cK = iZ
	goto af
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw == 0 {
		goto s
	}
	if bw&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = 0
s:
	D = bw
	E = cK
	F = ae
	y = az
	G = j
	H = aA
	I = g
	goto b
ai:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = e1
	by = base.B2i32(e1 == 2)
	goto aj
ak:
	if by != 0 {
		cN = R
		cO = by
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if cL != 0 {
		cN = R
		cO = cL
		goto l
	}
	bz = cL
	goto al
am:
	m.StepsLeft = b - 1
	i5 = Fn7528(m, R, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		k = c
		l = bx
		n = R
		o = af
		p = j
		q = bz
		r = g
		s = 5
		goto a
	}
	cM = i5
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto aq
ar:
	e3 = base.B2i32(af != -3)
	if af != -3 {
		dC = c
		fS = bx
		fT = e3
		dD = af
		fU = j
		fV = cP
		fW = g
		goto a3
	}
	e4 = e3
	goto as
au:
	cS = 0
	if B <= cS {
		D = c
		E = B
		F = cQ
		y = cS
		G = j
		H = cR
		I = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	f = c + 20
	jb = m.G0
	cT = jb - 16
	ag = -2
	if f == 0 {
		S = ag
		goto d
	}
	jc = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if jc == 0 {
		S = ag
		goto d
	}
	jd = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if jd == 0 {
		S = ag
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if e == 0 {
		S = ag
		goto d
	}
	je = *(*int32)(unsafe.Add(a, uint32(e)))
	if je != f {
		S = ag
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 31 < uint32(e6-16180) {
		S = ag
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e7 != 0 {
		goto t
	}
	jf = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if 8 <= uint32(jf) {
		goto t
	}
	bI = -5
u:
	ai = f
	bJ = cS
	aM = bI
	v = bI + 3
	goto av
d:
	bI = S
	goto u
t:
	if e6 == 16211 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16211
	jh = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cV = int32(uint32(jh) >> (uint(cU&7) % 32))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cV
	if 8 <= uint32(cU) {
		goto cR
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = fp
	bD = fp
v:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bD
	ji = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = bD
	c1 = ji
cS:
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = 0
	if c1 == bE {
		aL = aJ
		ah = bE
		goto j
	}
	if 3 < uint32(aJ) {
		aL = aJ
		ah = bE
		goto j
	}
	bF = aJ
	c2 = bE
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c2+fq))))
	if fr != 0 {
		goto cU
	}
	fs = 4 - bF
cV:
	if 2 <= uint32(bF) {
		goto cW
	}
	ft = 0
cX:
	if ft == fr {
		goto cY
	}
	aK = fs
cZ:
	bG = c2 + 1
	if uint32(c1) <= uint32(bG) {
		aL = aK
		ah = bG
		goto j
	}
	if uint32(aK) < 4 {
		bF = aK
		c2 = bG
		goto cT
	}
	aL = aK
	ah = bG
j:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + fq
	jj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fu = jj + ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fu
	jk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jk - ah
	if aL != 4 {
		goto c0
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fv != -1 {
		goto c1
	}
	bH = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bH
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c3
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c3
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = c3
	jm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bH != 0 {
		goto c3
	}
c4:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 16191
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = 0
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c4
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 32768
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fv
	c5 = e + 1332
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = c5
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = c5
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = jm
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fu
	S = c4
	goto d
cQ:
	jg = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aJ = jg
	c1 = e7
	goto cS
cR:
	e8 = cU - 8
	e9 = 3
	fa = int32(uint32(e8)>>(uint(e9)%32)) + 1
	fb = fa & e9
	if 24 <= uint32(e8) {
		goto c5
	}
	fd = cV
	fe = 0
c6:
	cY = fd
	cZ = fe
	ff = fb
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(cT+12+cZ))) = uint8(cY)
	fg = int32(uint32(cY) >> 8)
	fh = 1
	fi = cZ + fh
	fj = ff - fh
	if fj != 0 {
		cY = fg
		cZ = fi
		ff = fj
		goto c7
	}
	fk = fg
	fl = fi - 1
c8:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = c0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = fk
	bB = c0
	bC = c0
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cT+12+bC))))
	if fm != 0 {
		goto da
	}
	fn = 4 - bB
db:
	if 2 <= uint32(bB) {
		goto dc
	}
	fo = 0
dd:
	if fo == fm {
		goto de
	}
	aI = fn
df:
	if uint32(fl) <= uint32(bC) {
		bD = aI
		goto v
	}
	if uint32(aI) < 4 {
		bB = aI
		bC = bC + 1
		goto c9
	}
	bD = aI
	goto v
c5:
	fc = cV
	bA = -1
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cT+bA+13))) = fc
	cW = 0
	cX = bA + 4
	if 0-fa&1073741820+cX != -1 {
		fc = cW
		bA = cX
		goto dg
	}
	if fb == 0 {
		fk = cW
		fl = cX
		goto c8
	}
	fd = cW
	fe = bA + 5
	goto c6
da:
	fn = 0
	goto db
dc:
	fo = 255
	goto dd
de:
	aI = bB + 1
	goto df
cU:
	fs = 0
	goto cV
cW:
	ft = 255
	goto cX
cY:
	aK = bF + 1
	goto cZ
c0:
	bI = -3
	goto u
c1:
	jl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = jl & -5
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bH & 1
	goto c4
aw:
	switch v {
	case 0:
		D = c
		E = B
		F = ai
		y = bJ
		G = j
		H = aM
		I = v
		goto b
	default:
		dh = c
		di = B
		dj = ai
		dk = bJ
		dl = j
		bR = aM
		goto aE
	case 3:
	}
	fw = 6
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c7 = B + j - c6
	if c7 <= 0 {
		D = c
		E = c7
		F = ai
		y = fw
		G = c6
		H = aM
		I = v
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = c7
	bK = fx
	U = fw
	x = c6
	C = base.B2i32(fx != 2)
	goto ax
ay:
	fy = jo
	goto az
aA:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(i == 6) != 0 {
		goto dh
	}
	al = bK
di:
	kb = m.G1
	if kb == 0 {
		goto dj
	}
dk:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(i == 7) != 0 {
		goto dl
	}
	df = T
dm:
	kf = m.G1
	if kf == 0 {
		goto dn
	}
	aU = df
	aV = al
	goto aB
dh:
	aN = 0
	jq = m.G1
	if jq == 2 {
		goto do
	}
	bL = T
	fz = aN
	fA = aN
	fB = aN
	fC = aN
dp:
	jA = m.G1
	if jA == 2 {
		goto dq
	}
	bM = aN
dr:
	jH = m.G1
	if jH == 0 {
		goto ds
	}
	aP = fz
	aQ = fA
	aR = fB
	bN = fC
dt:
	jL = m.G1
	if jL == 0 {
		goto du
	}
	bO = bL
dv:
	jM = m.G1
	fH = 0
	if base.B2i32(jM == fH)|base.B2i32(bM == fH) != 0 {
		goto dw
	}
	aS = aP
dx:
	jP = m.G1
	if jP == 0 {
		goto dy
	}
	aj = bO
	fJ = aS
dz:
	jQ = m.G1
	if jQ == 0 {
		goto dA
	}
	bP = fJ
dB:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(bM == 1) != 0 {
		goto dC
	}
	ak = bP
dD:
	jU = m.G1
	if jU == 0 {
		goto dE
	}
	c9 = aQ
dF:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(bM == 2) != 0 {
		goto dG
	}
	da = aj
dH:
	jY = m.G1
	if jY == 0 {
		goto dI
	}
dJ:
	fN = ak
dK:
	j0 = m.G1
	if j0 == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ka = m.G1
	if ka == 1 {
		k = c
		l = T
		n = bK
		o = U
		p = x
		q = C
		r = v
		s = 6
		goto a
	}
	al = fO
	goto di
do:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 20
	ju = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(aO)))
	jw = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bL = jv
	fz = jz
	fA = jw
	fB = jx
	fC = jy
	goto dp
k:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = de
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = db
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = bN
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 20
	fO = 0
	goto w
dq:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	bM = jG
	goto dr
ds:
	jI = m.G0
	fD = jI - 16
	m.G0 = fD
	fE = bL + 17
	fF = 24
	if uint32(fF) < uint32(fE) {
		goto dM
	}
	c8 = fF
dN:
	m.StepsLeft = b - 1
	jJ = Fn4579(m, c8)
	a = m.M
	b = m.StepsLeft
	jK = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = base.B2i32(jJ == 0)
	aQ = c8
	aR = fD
	bN = jK
	goto dt
dM:
	c8 = fE
	goto dN
du:
	if aP != 0 {
		aj = bL
		fJ = aP
		goto dz
	}
	fG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = fG
	bO = fG
	goto dv
dw:
	m.StepsLeft = b - 1
	jN = Fn4462(m, bO, bN, 5, aQ)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		db = bO
		dc = aP
		dd = aQ
		de = 0
		goto k
	}
	aS = jN
	goto dx
dy:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+16))) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = fI
	fN = aS
	goto dK
dA:
	fK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = fK
	bP = fK
	goto dB
dC:
	m.StepsLeft = b - 1
	jS = Fn4462(m, bP, bN, 8197, 24)
	a = m.M
	b = m.StepsLeft
	fL = 1
	jT = m.G1
	if jT == fL {
		db = aj
		dc = bP
		dd = aQ
		de = fL
		goto k
	}
	ak = jS
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(ak+20))) = aj
	*(*int64)(unsafe.Add(a, uint32(ak+12))) = 0
	c9 = ak + 16
	goto dF
dG:
	fM = 1
	m.StepsLeft = b - 1
	jW = Fn4617(m, aj, fM)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == fM {
		db = aj
		dc = ak
		dd = c9
		de = 2
		goto k
	}
	da = jW
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	jZ = 0
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(jZ)
	goto dJ
dL:
	m.G0 = aR + 16
	fO = fN
	goto w
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	goto dk
dl:
	m.StepsLeft = b - 1
	kd = Fn7565(m, al, x, T)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		k = c
		l = T
		n = al
		o = U
		p = x
		q = C
		r = v
		s = 7
		goto a
	}
	df = kd
	goto dm
dn:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bQ == 0 {
		goto x
	}
	if bQ&3 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bQ+4))) = 0
x:
	D = bQ
	E = df
	F = al
	y = U
	G = x
	H = C
	I = v
	goto b
aC:
	m.StepsLeft = b - 1
	kh = Fn7565(m, aV, x, aU)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		k = c
		l = aU
		n = aV
		o = U
		p = x
		q = C
		r = v
		s = 8
		goto a
	}
	dg = kh
	goto aD
aF:
	kl = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	bS = kl
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1350(m, bR, bS)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		k = bS
		l = di
		n = dj
		o = dk
		p = dl
		q = bR
		r = v
		s = 9
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	kq = Fn7565(m, bU, bV, bT)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		k = dm
		l = bT
		n = bU
		o = dn
		p = bV
		q = do
		r = dp
		s = 10
		goto a
	}
	fP = kq
	goto aM
aN:
	m.G0 = aq + 16
	m.StepsLeft = b
	return y
aO:
	m.StepsLeft = b - 1
	Fn4020(m, am, 16848381)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		k = am
		l = aW
		n = aX
		o = aY
		p = aZ
		q = a0
		r = a1
		s = 11
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	kx = *(*int32)(unsafe.Add(a, _consts[20]))
	bW = kx
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3993(m, bW, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		k = bW
		l = dq
		n = dr
		o = ds
		p = dt
		q = du
		r = dv
		s = 12
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	kC = *(*int32)(unsafe.Add(a, _consts[21]))
	bX = kC
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3993(m, bX, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		k = bX
		l = dw
		n = dx
		o = dy
		p = dz
		q = dA
		r = dB
		s = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	kH = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	dE = kH
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1350(m, dD, dE)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		k = dE
		l = fS
		n = fT
		o = dD
		p = fU
		q = fV
		r = fW
		s = 14
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, aW, aX, aY, aZ, a0, H, a1, a2, a3, a4, g, v, az, s, a5 int32
	var a6, a7, a8, a9, ba, bb, e, bc, I, bd, A, be, aA, aB, bf, bg int32
	var J, h, bh, aC, bi, bj, w, bk, bl, bm, p, bn, bo, aD, bp, q int32
	var bq, br, K, bs, bt, bu, ak, bv, bw, bx, al, by, bz, bA, B, bB int32
	var t, aE, L, f, bC, bD, N, bE, bF, O, bG, bH, bI, x, bJ, bK int32
	var bL, bM, P, bN, bO, bP, i, bQ, aF, bR, Q, am, bS, bT, bU, an int32
	var bV, bW, bX, ao, bY, bZ, b0, y, aG, aH, R, aI, ap, b1, b2, S int32
	var b3, b4, b5, C, b6, aJ, aK, T, D, U, b7, V, aL, W, X, b8 int32
	var b9, Y, ca, cb, cc, Z, cd, aq, E, F, ar, ce, as, c, at, au int32
	var cf, cg, ch, aa, ab, z, ac, ci, d, ad, ae, af, cj, ag, ck, cl int32
	var cm, cn, aM, co, aN, ah, av, cp, cq, cr, aO, aP, G, cs, aQ, u int32
	var ct, j, k, l, n, o, cu, cv, cw, cx, cy, cz, ai, cA, cB, cC int32
	var aR, aS, aT, aU, aV, aw, ax, ay, r int64
	_, _, _, _ = bw, bz, bW, bZ
	aj = 0
	aW = m.G1
	if aW == 2 {
		goto j
	}
	g = l0
	v = l1
	az = aj
	s = aj
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	e = aj
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	I = base.B2i32(v == 0)
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	J = v
	h = I
q:
	bh = m.G1
	aC = 0
	if base.B2i32(bh == aC)|base.B2i32(e == aC) != 0 {
		goto r
	}
	w = J
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	p = s
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	q = w
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	K = g
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	ak = K
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	t = ak
	aE = q
	L = h
	f = p
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	N = aE
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	O = N
G:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	x = O
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	P = L
K:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	i = x
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	Q = t
	am = P
O:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	an = Q
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	R = an
	aI = i
	ap = am
S:
	b1 = m.G1
	if b1 == 0 {
		goto T
	}
	S = aI
U:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
	C = S
W:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
	aK = ap
Y:
	T = R
	D = C
	U = aK
g:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	V = T
	aL = D
	W = U
	X = f
aa:
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	Y = aL
ac:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	Z = Y
ae:
	cd = m.G1
	if cd|Z == 0 {
		aa = V
		ab = Z
		z = W
		ac = X
		goto c
	}
	aq = V
	E = Z
	F = W
	ar = X
h:
	ce = m.G1
	if ce == 0 {
		goto af
	}
ag:
	as = aq
	c = E
	at = F
	au = ar
i:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	aa = as
	ab = c
	z = at
	ac = au
c:
	ci = m.G1
	if ci == 0 {
		goto ai
	}
aj:
	d = aa
	ad = ab
	ae = z
	af = ac
d:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	ah = ad
	av = ae
al:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
ap:
	u = ah
b:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g = a1
	v = a4
	az = a2
	s = a3
	goto k
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = j
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	m.StepsLeft = b
	return 0
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	e = bb
	goto m
n:
	I = az
	goto o
p:
	if I != 0 {
		t = g
		aE = v
		L = I
		f = s
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(v)+4))
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = be
	aA = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if aA != 0 {
		as = g
		c = aA
		at = A
		au = s
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, _consts[24]))
	bf = base.B2i32(aB == 0)
	if aB == 0 {
		V = g
		aL = bf
		W = A
		X = s
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, _consts[26]))
	J = bg
	h = A
	goto q
r:
	m.StepsLeft = b - 1
	bi = m.T0[J].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		j = g
		k = J
		l = h
		n = s
		o = 0
		goto a
	}
	w = bi
	goto s
t:
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(bl) <= 83 {
		goto ar
	}
as:
	aR = *(*int64)(unsafe.Add(a, _consts[28]))
	if aR <= 0 {
		goto e
	}
	aS = base.I64_extend_i32_s(w)
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if aR-aS <= aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
e:
	bm = *(*int32)(unsafe.Add(a, _consts[25]))
	p = bm
	goto u
ar:
	*(*int32)(unsafe.Add(a, _consts[27])) = 84
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	aU = *(*int64)(unsafe.Add(a, _consts[31]))
	if aU == 0 {
		goto e
	}
	if aT < aU-aS {
		goto e
	}
	aa = g
	ab = w
	z = h
	ac = s
	goto c
v:
	m.StepsLeft = b - 1
	bo = m.T0[p].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bp = m.G1
	if bp == aD {
		j = g
		k = w
		l = h
		n = p
		o = aD
		goto a
	}
	q = bo
	goto w
x:
	if q == 0 {
		aa = g
		ab = q
		z = h
		ac = p
		goto c
	}
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	K = br
	goto y
z:
	m.StepsLeft = b - 1
	bt = m.T0[K].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		j = K
		k = q
		l = h
		n = p
		o = 2
		goto a
	}
	ak = bt
	goto A
B:
	bw = 18699368
	bx = *(*int32)(unsafe.Add(a, _consts[29]))
	al = bx + ak
	*(*int32)(unsafe.Add(a, _consts[29])) = al
	by = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(by) < uint32(al) {
		goto au
	}
av:
	bz = 18699404
	bA = *(*int32)(unsafe.Add(a, _consts[34]))
	B = bA + 1
	*(*int32)(unsafe.Add(a, _consts[34])) = B
	bB = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(B) <= uint32(bB) {
		aq = B
		E = q
		F = h
		ar = p
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = B
	aq = B
	E = q
	F = h
	ar = p
	goto h
au:
	*(*int32)(unsafe.Add(a, _consts[33])) = al
	goto av
D:
	bD = *(*int32)(unsafe.Add(a, _consts[24]))
	N = base.B2i32(bD == 0)
	goto E
F:
	if N != 0 {
		R = t
		aI = N
		ap = L
		goto S
	}
	bF = *(*int32)(unsafe.Add(a, _consts[26]))
	O = bF
	goto G
H:
	m.StepsLeft = b - 1
	bH = m.T0[O].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = t
		k = O
		l = L
		n = f
		o = 3
		goto a
	}
	x = bH
	goto I
J:
	bK = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(bK) <= 83 {
		goto aw
	}
ax:
	aV = *(*int64)(unsafe.Add(a, _consts[28]))
	if aV <= 0 {
		goto f
	}
	aw = base.I64_extend_i32_s(x)
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if aV-aw <= ax {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
f:
	bM = *(*int32)(unsafe.Add(a, _consts[25]))
	P = bM
	goto K
aw:
	*(*int32)(unsafe.Add(a, _consts[27])) = 84
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	ay = *(*int64)(unsafe.Add(a, _consts[31]))
	if ay == 0 {
		goto f
	}
	bL = base.B2i32(ay-aw <= ax)
	if ay-aw <= ax {
		d = t
		ad = x
		ae = bL
		af = f
		goto d
	}
	goto f
L:
	m.StepsLeft = b - 1
	bO = m.T0[P].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		j = t
		k = x
		l = P
		n = f
		o = 4
		goto a
	}
	i = bO
	goto M
N:
	aF = base.B2i32(i == 0)
	if i == 0 {
		d = t
		ad = i
		ae = aF
		af = f
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = bR
	am = aF
	goto O
P:
	m.StepsLeft = b - 1
	bT = m.T0[Q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = Q
		k = i
		l = am
		n = f
		o = 5
		goto a
	}
	an = bT
	goto Q
R:
	bW = 18699368
	bX = *(*int32)(unsafe.Add(a, _consts[29]))
	ao = bX + an
	*(*int32)(unsafe.Add(a, _consts[29])) = ao
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(bY) < uint32(ao) {
		goto az
	}
aA:
	bZ = 18699404
	b0 = *(*int32)(unsafe.Add(a, _consts[34]))
	y = b0 + 1
	*(*int32)(unsafe.Add(a, _consts[34])) = y
	aG = *(*int32)(unsafe.Add(a, _consts[35]))
	aH = base.B2i32(uint32(y) <= uint32(aG))
	if uint32(y) <= uint32(aG) {
		T = aH
		D = i
		U = y
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = y
	T = aH
	D = i
	U = y
	goto g
az:
	*(*int32)(unsafe.Add(a, _consts[33])) = ao
	goto aA
T:
	b2 = *(*int32)(unsafe.Add(a, _consts[25]))
	S = b2
	goto U
V:
	m.StepsLeft = b - 1
	b4 = m.T0[S].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = R
		k = S
		l = ap
		n = f
		o = 6
		goto a
	}
	C = b4
	goto W
X:
	aJ = base.B2i32(C == 0)
	if C == 0 {
		d = R
		ad = C
		ae = aJ
		af = f
		goto d
	}
	aK = aJ
	goto Y
Z:
	base.MemoryFill(m, D, int32(0), int32(84))
	as = T
	c = D
	at = U
	au = f
	goto i
ab:
	b9 = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = b9
	goto ac
ad:
	m.StepsLeft = b - 1
	cb = m.T0[Y].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = V
		k = Y
		l = W
		n = X
		o = 7
		goto a
	}
	Z = cb
	goto ae
af:
	base.MemoryFill(m, E, int32(0), int32(84))
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = 1168
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = E
	goto ag
ah:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if cg != 0 {
		u = c
		goto b
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(ch)
	u = c
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = 1168
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = 0
	goto aj
ak:
	ag = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if ck != 0 {
		u = ag
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if cl != 0 {
		u = ag
		goto b
	}
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cn {
		goto aB
	}
aC:
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aM)
	co = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = co + 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if aN == aM {
		u = ag
		goto b
	}
	ah = ag
	av = aN
	goto al
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aC
am:
	m.StepsLeft = b - 1
	Fn1725(m, av, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		j = d
		k = ah
		l = av
		n = af
		o = 8
		goto a
	}
	goto an
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 7
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+164))
	if aP == 0 {
		u = ah
		goto b
	}
	G = aP
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 7
	cs = *(*int32)(unsafe.Add(a, uint32(G)+40))
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = cs + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+164))
	if aQ != 0 {
		G = aQ
		goto aD
	}
	goto ap
aq:
	m.StepsLeft = b
	return u
}
func Fn2073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dn, do, dp, dq, dr, d, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, g, A, bD, bE, aE, bF, B, C, D, E int32
	var F, G, H, I, J, dH, dI, dJ, dK, dL, dM, dN, K, dO, dP, bG int32
	var dQ, dR, V, W, c, dS, aF, bH, L, t, N, dT, bI, dU, bJ, dV int32
	var dW, aG, dX, aH, dY, dZ, bK, d0, bL, h, d1, d2, d3, d4, bM, d5 int32
	var bN, bO, bP, bQ, aI, bR, d6, bS, aJ, bT, bU, bV, aK, bW, aL, aM int32
	var bX, aN, X, aO, d7, bY, n, bZ, b0, aP, b1, aQ, aR, aS, aT, aU int32
	var aV, aW, d8, Y, d9, ea, aX, eb, b2, Z, o, ec, b3, b4, b5, b6 int32
	var O, b7, b8, b9, ca, cb, cc, cd, ed, ce, cf, P, cg, ch, i, ci int32
	var cj, ck, cl, cm, cn, ee, u, k, Q, co, cp, cq, cr, cs, ef, eg int32
	var eh, ei, aa, p, q, r, s, ej, ek, el, ab, em, aY, ct, aZ, a0 int32
	var ac, a1, en, ad, a2, a3, eo, cu, a4, a5, cv, ep, cw, cx, cy, a6 int32
	var eq, cz, a7, a8, a9, cA, cB, cC, cD, ba, ae, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, er, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, es, cR, cS, cT, af, cU, cV, ag, ah, ai, aj, ak, al, am int32
	var et, cW, bk, R, eu, cX, cY, cZ, c0, j, c1, c2, c3, c4, c5, c6 int32
	var ev, S, l, T, c7, c8, c9, da, db, ew, ex, ey, ez, an, v, w int32
	var x, y, eA, eB, eC, ao, eD, bl, dc, bm, bn, bo, bp, eE, ap, bq int32
	var br, eF, dd, bs, de, df, eG, dg, dh, di, eH, eI, dj, U, bt, bu int32
	var bv, bw, bx, by, bz, eJ, bA, eK, eL, eM, eN, dk, eO, dl, dm, eP int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, eQ, eR, eS int32
	var eT, eU, eV, e, eW, eX, eY int32
	var eZ, bB, e0, z, bC, aD int64
	f = 0
	dn = m.G1
	if dn == 2 {
		goto e
	}
	g = l0
	A = l1
	bD = f
	bE = f
	aE = f
	bF = f
	B = f
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
	I = f
	J = f
	bB = 0
f:
	dH = m.G1
	if dH == 2 {
		goto g
	}
	K = f
h:
	dO = m.G1
	if dO == 0 {
		goto i
	}
	V = bD
	W = bE
	c = bF
j:
	dS = m.G1
	if dS == 0 {
		goto k
	}
	L = V
	t = W
	N = aE
	z = bB
l:
	dT = m.G1
	if N != 0 {
		goto m
	}
	bI = 1
n:
	if bI != 0 {
		goto o
	}
	aH = L
p:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(K == 1) != 0 {
		goto q
	}
	bL = aH
r:
	h = bL
s:
	d1 = m.G1
	if d1 == 0 {
		goto t
	}
	bO = t
	bP = N
u:
	bQ = h
	aI = bO
	bR = bP
	bC = z
v:
	d6 = m.G1
	if d6 == 0 {
		goto w
	}
	aN = bQ
	X = aI
	aO = bR
x:
	d7 = m.G1
	if X != 0 {
		goto y
	}
	bY = 1
z:
	if bY != 0 {
		goto A
	}
	cF = aN
	cG = X
	cH = aO
	cI = B
	cJ = C
	cK = D
	cL = E
	cM = F
	cN = G
	cO = H
	cP = I
	cQ = J
B:
	es = m.G1
	if es == 0 {
		goto C
	}
	cS = cF
	cT = cI
D:
	af = cS
	cU = cG
	cV = cH
	ag = cT
	ah = cJ
	ai = cK
	aj = cL
	ak = cM
	al = cN
	am = cO
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = m.G1
	if et == 0 {
		goto F
	}
	bk = cU
	R = cV
G:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	cY = bk
I:
	cZ = af
	c0 = cY
	j = R
	c1 = ah
	c2 = ai
	c3 = aj
	c4 = ak
	c5 = al
	c6 = am
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = m.G1
	if ev != 0 {
		goto K
	}
	S = j + 8
L:
	l = cZ
	T = c0
	c7 = c1
	c8 = c2
	c9 = c4
	da = c5
	db = c6
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = m.G1
	if ew == 0 {
		goto N
	}
	an = c7
	v = c8
	w = c9
	x = da
	y = db
O:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(K == 3) != 0 {
		goto P
	}
	ao = an
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	bn = l
	bo = T
	bp = ao
S:
	eE = m.G1
	if eE == 0 {
		goto T
	}
	ap = bn
	bq = bo
	br = bp
U:
	eF = m.G1
	if eF == 0 {
		goto V
	}
	de = bq
	df = j
W:
	eG = m.G1
	if eG == 0 {
		goto X
	}
Y:
	dg = ap
	dh = df
	di = br
Z:
	eH = m.G1
	if eH == 0 {
		goto aa
	}
	dj = dg
ab:
	U = dj
	bt = dh
	bu = di
	bv = v
	bw = S
	bx = w
	by = x
	bz = y
b:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
ad:
	eL = m.G1
	if eL == 0 {
		goto ae
	}
	dk = U
af:
	eO = m.G1
	if eO != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	dl = 7
ah:
	dm = dl
ai:
	eP = m.G1
	if eP == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 68
	dr = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eZ = *(*int64)(unsafe.Add(a, uint32(d)+52))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ds
	A = dG
	bD = dt
	bE = du
	aE = dv
	bF = dw
	B = dx
	C = dy
	D = dz
	E = dA
	F = dB
	G = dC
	H = dD
	I = dE
	J = dF
	bB = eZ
	goto f
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aC
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aB
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 68
	m.StepsLeft = b
	return 0
g:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	K = dN
	goto h
i:
	dP = m.G0
	bG = dP - 272
	m.G0 = bG
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = dR
	W = dQ
	c = bG
	goto j
k:
	if V != 0 {
		bQ = V
		aI = W
		bR = aE
		bC = bB
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W)+28))
	e0 = int64(*(*uint16)(unsafe.Add(a, uint32(aF)+6)))
	bH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = bH
	t = aF
	N = base.B2i32(bH == 0)
	z = e0*40 + 72
	goto l
m:
	bI = dT
	goto n
o:
	dU = m.G1
	bJ = 0
	if base.B2i32(dU == bJ)|base.B2i32(K == bJ) != 0 {
		goto ak
	}
	aG = L
al:
	dX = m.G1
	if dX == 0 {
		h = aG
		goto s
	}
	aH = aG
	goto p
ak:
	m.StepsLeft = b - 1
	dV = Fn1684(m, L, z)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		aq = L
		ar = t
		as = N
		at = B
		au = C
		av = D
		aw = E
		ax = F
		ay = G
		az = H
		aA = I
		aB = J
		aD = z
		aC = 0
		goto a
	}
	aG = dV
	goto al
q:
	m.StepsLeft = b - 1
	dZ = Fn1669(m, z)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d0 = m.G1
	if d0 == bK {
		aq = aH
		ar = t
		as = N
		at = B
		au = C
		av = D
		aw = E
		ax = F
		ay = G
		az = H
		aA = I
		aB = J
		aD = z
		aC = bK
		goto a
	}
	bL = dZ
	goto r
t:
	if h == 0 {
		dk = h
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	d3 = d2 + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 32
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+6)))
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(bN)
	bO = bM
	bP = bN
	goto u
w:
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+68)))
	bT = 0
	bU = base.B2i32(aJ&1 == bT)
	if bU == bT {
		aL = bU
		aM = 1180
		goto c
	}
	bV = 0
	aK = base.B2i32(aJ&2 == bV)
	if aK == bV {
		aL = aK
		aM = 1181
		goto c
	}
	if aJ&4 != 0 {
		goto am
	}
	bW = 1183
an:
	aL = aK
	aM = bW
c:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aM
	bX = 0
	base.MemoryFill(m, c, bX, int32(256))
	aN = bS
	X = base.B2i32(bS == bX)
	aO = aL
	goto x
am:
	bW = 1182
	goto an
y:
	bY = d7
	goto z
A:
	n = aN
	bZ = X
	b0 = aO
	aP = B
	b1 = C
	aQ = D
	aR = E
	aS = F
	aT = G
	aU = H
	aV = I
	aW = J
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = m.G1
	if d8 == 0 {
		goto ap
	}
	b2 = bZ
	Z = b0
	o = b1
aq:
	ec = m.G1
	if ec == 0 {
		goto ar
	}
	b3 = aP
as:
	b4 = n
	b5 = b2
	b6 = Z
	O = b3
	b7 = aQ
	b8 = aR
	b9 = aS
	ca = aT
	cb = aU
	cc = aV
	cd = aW
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = m.G1
	if ed == 0 {
		goto au
	}
	cf = b5
	P = b9
av:
	cg = b4
	ch = cf
	i = b6
	ci = b7
	cj = b8
	ck = ca
	cl = cb
	cm = cc
	cn = cd
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = m.G1
	if ee != 0 {
		goto ax
	}
	u = i + 8
ay:
	k = cg
	Q = ch
	co = ci
	cp = ck
	cq = cl
	cr = cm
	cs = cn
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto aA
	}
	aa = co
	p = cp
	q = cq
	r = cr
	s = cs
aB:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(K == 2) != 0 {
		goto aC
	}
	ab = aa
aD:
	em = m.G1
	if em == 0 {
		goto aE
	}
	a0 = k
	ac = Q
	a1 = ab
aF:
	en = m.G1
	if en == 0 {
		goto aG
	}
	ad = a0
	a2 = ac
	a3 = a1
aH:
	eo = m.G1
	if eo == 0 {
		goto aI
	}
	a5 = a2
	cv = i
aJ:
	ep = m.G1
	if ep == 0 {
		goto aK
	}
aL:
	cw = ad
	cx = a5
	cy = cv
	a6 = a3
aM:
	eq = m.G1
	if eq == 0 {
		goto aN
	}
	cA = cw
	cB = cx
	cC = cy
	cD = O
aO:
	ba = cA
	ae = cB
	bb = cC
	bc = cD
	bd = a6
	be = u
	bf = P
	bg = p
	bh = q
	bi = r
	bj = s
aP:
	er = m.G1
	if er == 0 {
		goto aQ
	}
	cE = ba
aR:
	cF = cE
	cG = ae
	cH = bb
	cI = bc
	cJ = o
	cK = bd
	cL = be
	cM = bf
	cN = bg
	cO = bh
	cP = bi
	cQ = bj
	goto B
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Y != 0 {
		goto aS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aX = ea
d:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = Y
	Z = eb
	o = aX
	goto aq
aS:
	if n == Y {
		aX = 0
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aX = d9 + Y
	goto d
ar:
	if Z != 0 {
		b3 = 0
		goto as
	}
	ba = n
	ae = c
	bb = Z
	bc = aP
	bd = aQ
	be = aR
	bf = aS
	bg = aT
	bh = aU
	bi = aV
	bj = aW
	goto aP
au:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = ce
	cf = c + 268
	P = c + O<<2
	goto av
ax:
	u = cj
	goto ay
aA:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aa = c + 264
	p = k + 8
	q = eg
	r = ei
	s = eh
	goto aB
aC:
	m.StepsLeft = b - 1
	ek = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, aa, p, q, u, s)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aq = k
		ar = Q
		as = i
		at = O
		au = o
		av = aa
		aw = u
		ax = P
		ay = p
		az = q
		aA = r
		aB = s
		aD = bC
		aC = 2
		goto a
	}
	ab = ek
	goto aD
aE:
	aY = base.B2i32(0 < ab)
	if 0 < ab {
		ad = k
		a2 = Q
		a3 = aY
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	ct = k + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aZ != 0 {
		k = aZ
		Q = ct
		co = aY
		cp = p
		cq = q
		cr = r
		cs = s
		goto az
	}
	a0 = aZ
	ac = ct
	a1 = aY
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(ac))) = i
	cw = a0
	cx = ac
	cy = i
	a6 = a1
	goto aM
aI:
	*(*int32)(unsafe.Add(a, uint32(a2))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	cu = i + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a4 != 0 {
		cg = ad
		ch = cu
		i = a4
		ci = a3
		cj = u
		ck = p
		cl = q
		cm = r
		cn = s
		goto aw
	}
	a5 = cu
	cv = a4
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(a5))) = ad
	goto aL
aN:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	a7 = O + 1
	a8 = c + a7<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != 0 {
		b4 = cz
		b5 = a8
		b6 = a9
		O = a7
		b7 = a6
		b8 = u
		b9 = P
		ca = p
		cb = q
		cc = r
		cd = s
		goto at
	}
	cA = cz
	cB = a8
	cC = a9
	cD = a7
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	if o != 0 {
		n = o
		bZ = ae
		b0 = bb
		aP = bc
		b1 = o
		aQ = bd
		aR = be
		aS = bf
		aT = bg
		aU = bh
		aV = bi
		aW = bj
		goto ao
	}
	cE = o
	goto aR
C:
	cR = 0
	cS = cR
	cT = cR
	goto D
F:
	cW = *(*int32)(unsafe.Add(a, uint32(c+ag<<2)))
	bk = base.B2i32(cW == 0)
	R = cW
	goto G
H:
	if bk != 0 {
		U = af
		bt = R
		bu = ah
		bv = ai
		bw = aj
		bx = ak
		by = al
		bz = am
		goto b
	}
	if af != 0 {
		cX = 0
		*(*int32)(unsafe.Add(a, uint32(c)+268)) = cX
		*(*int32)(unsafe.Add(a, uint32(c)+264)) = cX
		cY = c + 268
		goto I
	}
	U = R
	bt = R
	bu = ah
	bv = ai
	bw = aj
	bx = ak
	by = al
	bz = am
	goto b
K:
	S = c3
	goto L
N:
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+40))
	an = c + 264
	v = ex
	w = l + 8
	x = ey
	y = ez
	goto O
P:
	m.StepsLeft = b - 1
	eB = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, an, w, v, S, x)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		aq = l
		ar = T
		as = j
		at = ag
		au = an
		av = v
		aw = S
		ax = w
		ay = x
		az = y
		aA = cP
		aB = cQ
		aD = bC
		aC = 3
		goto a
	}
	ao = eB
	goto Q
R:
	bl = base.B2i32(0 < ao)
	if 0 < ao {
		ap = l
		bq = T
		br = bl
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = l
	dc = l + 4
	bm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bm != 0 {
		l = bm
		T = dc
		c7 = bl
		c8 = v
		c9 = w
		da = x
		db = y
		goto M
	}
	bn = bm
	bo = dc
	bp = bl
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(bo))) = j
	dg = bn
	dh = j
	di = bp
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(bq))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	dd = j + 4
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs != 0 {
		cZ = ap
		c0 = dd
		j = bs
		c1 = br
		c2 = v
		c3 = S
		c4 = w
		c5 = x
		c6 = y
		goto J
	}
	de = dd
	df = bs
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(de))) = ap
	goto Y
aa:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+268))
	dj = eI
	goto ab
ac:
	bA = ag + 1
	eK = base.B2i32(bA != 64)
	if bA != 64 {
		af = U
		cU = eK
		cV = bt
		ag = bA
		ah = bu
		ai = bv
		aj = bw
		ak = bx
		al = by
		am = bz
		goto E
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	eM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+23)))
	dm = eN
	goto ai
ag:
	dl = dk
	goto ah
aj:
	m.G0 = c + 272
	m.StepsLeft = b
	return dm
}
func Fn2374(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, d, B, bk, bl, bm, bn, bo, aH, aI, aJ, bp int32
	var aK, aL, aM, cY, cZ, c0, c1, c2, c3, c4, i, c5, c6, bq, br, c7 int32
	var bs, aN, aO, aP, G, c8, c9, aQ, bt, aR, da, db, bu, dc, bv, U int32
	var Q, V, W, H, dd, bw, de, bx, by, df, dg, aS, dh, aT, di, bz int32
	var X, bA, bB, bC, bD, bE, dj, bF, dk, dl, bG, bH, bI, bJ, aU, c int32
	var R, C, z, j, D, k, E, dm, dn, ai, do, dp, bK, l, aV, dq int32
	var bL, bM, aj, dr, bN, ds, dt, bO, du, dv, ak, dw, aW, dx, dy, A int32
	var dz, al, dA, dB, am, dC, dD, dE, an, dF, dG, dH, bP, bQ, bR, bS int32
	var bT, bU, ao, dI, dJ, ap, dK, bV, dL, dM, aX, dN, dO, dP, aq, dQ int32
	var Y, dR, dS, dT, dU, dV, I, dW, dX, dY, dZ, d0, d1, d2, J, aY int32
	var ar, Z, bW, bX, aZ, d3, d4, d5, d6, d7, d8, d9, a0, ea, eb, bY int32
	var ec, a1, as, ed, ee, at, ef, bZ, eg, eh, a2, ei, ej, b0, ek, au int32
	var a3, a4, el, em, b1, en, eo, ep, b2, b3, b4, b5, b6, eq, er, es int32
	var et, eu, ev, K, ew, ex, ey, ez, a5, av, aw, eA, eB, a6, eC, eD int32
	var b7, a7, b8, eE, eF, eG, a8, b9, eH, eI, eJ, eK, a9, eL, ax, S int32
	var aa, L, n, F, eM, eN, eO, h, eP, ay, eQ, eR, ca, cb, cc, T int32
	var ab, ac, cd, eS, eT, az, eU, eV, eW, aA, eX, eY, eZ, ce, e0, e1 int32
	var cf, cg, aB, ch, ci, cj, ck, cl, ba, bb, ad, ae, e2, e3, e4, e5 int32
	var e6, e7, e8, aC, af, e9, fa, fb, fc, fd, fe, ff, ag, fg, fh, fi int32
	var fj, fk, N, fl, fm, fn, fo, fp, fq, fr, O, bc, aD, ah, cm, cn int32
	var bd, fs, ft, fu, fv, fw, fx, fy, be, fz, fA, co, fB, bf, aE, fC int32
	var fD, aF, fE, cp, fF, fG, bg, fH, fI, cq, fJ, aG, bh, bi, fK, fL int32
	var cr, fM, fN, fO, cs, ct, cu, cv, cw, fP, fQ, fR, fS, fT, fU, P int32
	var fV, fW, fX, fY, cx, cy, cz, cA, cB, cC, cD, fZ, bj, cE, f0, f1 int32
	var o, p, q, r, s, t, u, v, w, x, y, f2, f3, f4, f5, f6 int32
	var f7, f, f8, f9, ga int32
	_, _, _ = em, fa, fL
	g = 0
	cF = m.G1
	if cF == 2 {
		goto l
	}
	d = l0
	B = l1
	bk = g
	bl = g
	bm = g
	bn = g
	bo = g
	aH = g
	aI = g
	aJ = g
	bp = g
	aK = g
	aL = g
	aM = g
m:
	cY = m.G1
	if cY == 2 {
		goto n
	}
	i = g
o:
	c5 = m.G1
	if c5 == 0 {
		goto p
	}
	aN = bk
	aO = bl
	aP = bn
	G = bp
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	U = aN
	Q = aO
	V = bm
	W = aP
	H = bo
s:
	dd = m.G1
	if V != 0 {
		goto t
	}
	bw = 1
u:
	if bw != 0 {
		goto v
	}
	aT = U
w:
	di = m.G1
	if di == 0 {
		goto x
	}
	bA = Q
	bB = V
y:
	bC = aT
	bD = bA
	bE = bB
z:
	dj = m.G1
	if dj == 0 {
		goto A
	}
	bG = bC
	bH = bE
	bI = aL
B:
	bJ = bG
	aU = bD
	c = bH
	R = W
	C = aH
	z = aI
	j = aJ
	D = aK
	k = bI
	E = aM
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if dm == 0 {
		goto D
	}
	ai = bJ
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	l = ai
	aV = aU
G:
	dq = m.G1
	if dq|aV == 0 {
		goto H
	}
	aj = aV
I:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	dt = m.G1
	if dt == 0 {
		goto L
	}
	bO = aj
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	ak = bO
O:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
	A = R
Q:
	dz = m.G1
	if dz != 0 {
		goto R
	}
	al = base.B2i32(A == 0)
S:
	dA = m.G1
	if dA == 0 {
		goto T
	}
	am = al
U:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 3) != 0 {
		goto V
	}
	an = am
W:
	dF = m.G1
	if dF == 0 {
		goto X
	}
	bS = l
	bT = an
Y:
	bU = bS
	ao = bT
Z:
	dI = m.G1
	if dI == 0 {
		goto aa
	}
	ap = bU
ab:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
	aX = ap
ad:
	dN = m.G1
	if dN == 0 {
		goto ae
	}
	aq = aX
af:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 5) != 0 {
		goto ag
	}
ah:
	a5 = aq
	av = ao
	aw = A
e:
	eA = m.G1
	if eA == 0 {
		goto ai
	}
	a6 = a5
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	ax = a6
	S = av
	aa = aw
	L = C
	n = D
	F = E
al:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
	h = z
an:
	eP = m.G1
	if eP != 0 {
		goto ao
	}
	ay = base.B2i32(n <= 0)
ap:
	eQ = m.G1
	if eQ == 0 {
		goto aq
	}
	ca = ay
	cb = S
	cc = aa
ar:
	T = ca
	ab = cb
	ac = cc
	cd = j
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto at
	}
	az = cd
au:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(i == 7) != 0 {
		goto av
	}
	aA = az
aw:
	eX = m.G1
	if eX == 0 {
		goto ax
	}
	ci = T
	cj = ab
	ck = ac
	cl = aA
ay:
	ba = ci
	bb = cj
	ad = ck
	ae = cl
f:
	e2 = m.G1
	if e2 == 0 {
		goto az
	}
	aC = ba
	af = bb
aA:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 8) != 0 {
		goto aB
	}
aC:
	fc = m.G1
	if fc == 0 {
		goto aD
	}
aE:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(i == 9) != 0 {
		goto aF
	}
aG:
	cx = af
	cy = ad
	cz = L
	cA = h
	cB = ae
	cC = n
	cD = F
aH:
	fZ = m.G1
	if fZ == 0 {
		goto aI
	}
b:
	f1 = m.G1
	if f1 == 0 {
		goto aJ
	}
aK:
	m.StepsLeft = b
	return
l:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 56
	cJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = cK
	B = cX
	bk = cL
	bl = cM
	bm = cN
	bn = cO
	bo = cP
	aH = cQ
	aI = cR
	aJ = cS
	bp = cT
	aK = cU
	aL = cV
	aM = cW
	goto m
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = y
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = x
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 56
	m.StepsLeft = b
	return
n:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	i = c4
	goto o
p:
	c6 = m.G0
	bq = c6 - 32
	m.G0 = bq
	br = *(*int32)(unsafe.Add(a, uint32(B)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bs = br + c7
	aN = br
	aO = base.B2i32(bs == 0)
	aP = bs
	G = bq
	goto q
r:
	if aO != 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if c9 != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 0 {
		goto aL
	}
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aQ)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	bv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	U = bv
	Q = bu
	V = base.B2i32(bu < dc)
	W = aP + bv - 1
	H = aQ
	goto s
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bt != 0 {
		goto aN
	}
	aR = d
aO:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+27)))
	db = da | 2
	*(*uint16)(unsafe.Add(a, uint32(aR)+27)) = uint16(db)
	goto aM
aN:
	aR = bt
	goto aO
t:
	bw = dd
	goto u
v:
	de = m.G1
	bx = 0
	if base.B2i32(de == bx)|base.B2i32(i == bx) != 0 {
		goto aP
	}
	aS = U
aQ:
	dh = m.G1
	if dh == 0 {
		bC = aS
		bD = Q
		bE = V
		goto z
	}
	aT = aS
	goto w
aP:
	by = 0
	m.StepsLeft = b - 1
	df = Fn1858(m, H, 76, by, U, W)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		o = U
		p = Q
		q = V
		r = W
		s = aH
		t = aI
		u = aJ
		v = aK
		w = aL
		x = aM
		y = by
		goto a
	}
	aS = df
	goto aQ
x:
	*(*int32)(unsafe.Add(a, uint32(H)+108)) = Q + 1
	bz = *(*int32)(unsafe.Add(a, uint32(H)+104))
	X = bz + Q*20
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(X))) = 76
	bA = X
	bB = bz
	goto y
A:
	bF = *(*int32)(unsafe.Add(a, uint32(B)+40))
	dk = base.B2i32(bF <= 0)
	if bF <= 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B)+36))
	bG = dk
	bH = dl
	bI = 0
	goto B
D:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = base.B2i32(dn < 0)
	goto E
F:
	if ai != 0 {
		a5 = ai
		av = aU
		aw = R
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	l = bK
	aV = base.B2i32(bK == 0)
	goto G
H:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	bM = base.B2i32(bL == 1)
	if bL == 1 {
		bO = bM
		goto M
	}
	aj = bM
	goto I
J:
	m.StepsLeft = b - 1
	Fn1725(m, d, 16790882, 0)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ds = m.G1
	if ds == bN {
		o = l
		p = aj
		q = c
		r = R
		s = C
		t = z
		u = j
		v = D
		w = k
		x = E
		y = bN
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	a5 = l
	av = aj
	aw = R
	goto e
N:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = dv
	goto O
P:
	aW = 1
	m.StepsLeft = b - 1
	dx = Fn2388(m, ak, aW, aW)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aW {
		o = l
		p = ak
		q = c
		r = R
		s = C
		t = z
		u = j
		v = D
		w = k
		x = E
		y = 2
		goto a
	}
	A = dx
	goto Q
R:
	al = ak
	goto S
T:
	if al != 0 {
		bU = l
		ao = al
		goto Z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = dB
	goto U
V:
	m.StepsLeft = b - 1
	dD = Fn1882(m, d, am)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		o = l
		p = am
		q = c
		r = A
		s = C
		t = z
		u = j
		v = D
		w = k
		x = E
		y = 3
		goto a
	}
	an = dD
	goto W
X:
	if an != 0 {
		goto aR
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	bP = dH
aS:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(bR)
	bS = bR
	bT = bQ
	goto Y
aR:
	bP = an
	goto aS
aa:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = dJ
	goto ab
ac:
	bV = 0
	m.StepsLeft = b - 1
	dL = Fn2289(m, H, 119, ap, bV, bV, A, -9)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		o = ap
		p = ao
		q = c
		r = A
		s = C
		t = z
		u = j
		v = D
		w = k
		x = E
		y = 4
		goto a
	}
	aX = dL
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dP
	aq = G + 16
	goto af
ag:
	Y = 0
	dR = m.G1
	if dR == 2 {
		goto aT
	}
	J = d
	aY = Y
	ar = 16970574
	Z = aq
	bW = Y
	bX = Y
	aZ = Y
aU:
	d3 = m.G1
	if d3 == 2 {
		goto aV
	}
	a0 = Y
aW:
	ea = m.G1
	if ea == 0 {
		goto aX
	}
	a1 = bW
	as = bX
aY:
	ed = m.G1
	if ed == 0 {
		goto aZ
	}
	at = a1
a0:
	ef = m.G1
	bZ = 0
	if base.B2i32(ef == bZ)|base.B2i32(a0 == bZ) != 0 {
		goto a1
	}
	a2 = Z
a2:
	ei = m.G1
	if ei == 0 {
		goto a3
	}
	au = ar
	a3 = at
	a4 = aZ
a4:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(a0 == 1) != 0 {
		goto a5
	}
a6:
	eo = m.G1
	if eo == 0 {
		goto a7
	}
c:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
g:
	ez = m.G1
	if ez == 1 {
		o = aq
		p = ao
		q = c
		r = A
		s = C
		t = z
		u = j
		v = D
		w = k
		x = E
		y = 5
		goto a
	}
	goto ah
aT:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 28
	dV = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(I)))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = dW
	aY = d2
	ar = dX
	Z = dY
	bW = dZ
	bX = d0
	aZ = d1
	goto aU
h:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = b6
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = b5
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 28
	goto g
aV:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	a0 = d9
	goto aW
aX:
	eb = m.G0
	bY = eb - 16
	m.G0 = bY
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(J)+241)))
	a1 = base.B2i32(ec != 2)
	as = bY
	goto aY
aZ:
	if a1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = Z
	ee = *(*int32)(unsafe.Add(a, uint32(J)))
	at = ee
	goto a0
a1:
	m.StepsLeft = b - 1
	eg = Fn1740(m, at, ar, Z)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		b2 = ar
		b3 = Z
		b4 = at
		b5 = aZ
		b6 = 0
		goto h
	}
	a2 = eg
	goto a2
a3:
	ej = *(*int32)(unsafe.Add(a, uint32(J)+252))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(b0)+108))
	au = ek
	a3 = b0
	a4 = ej
	goto a4
a5:
	m.StepsLeft = b - 1
	em = Fn2289(m, a3, 192, au, a4, 0, a2, -7)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	en = m.G1
	if en == b1 {
		b2 = au
		b3 = a2
		b4 = a3
		b5 = a4
		b6 = b1
		goto h
	}
	goto a6
a7:
	if aY == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J)+252)) = au
	goto c
a8:
	m.G0 = as + 16
	goto g
ai:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = base.B2i32(eB < 0)
	goto aj
ak:
	if a6 != 0 {
		cx = av
		cy = aw
		cz = C
		cA = z
		cB = j
		cC = D
		cD = E
		goto aH
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	b7 = base.B2i32(eD == 0)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if eE != 0 {
		goto a9
	}
	a8 = b7
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(b9)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if eI != 0 {
		goto bb
	}
	a9 = a8
bc:
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = eL
	S = a9 + 1
	aa = b8
	L = a9
	n = eH
	F = b9
	goto al
a9:
	eF = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	a8 = b7 + eG
	goto ba
bb:
	eJ = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	a9 = a8 + eK
	goto bc
am:
	m.StepsLeft = b - 1
	eN = Fn2388(m, ax, n, S)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		o = ax
		p = S
		q = c
		r = aa
		s = L
		t = z
		u = j
		v = n
		w = k
		x = F
		y = 6
		goto a
	}
	h = eN
	goto an
ao:
	ay = ax
	goto ap
aq:
	if ay != 0 {
		ba = ay
		bb = S
		ad = aa
		ae = j
		goto f
	}
	eR = base.B2i32(h == 0)
	if h == 0 {
		ba = eR
		bb = S
		ad = aa
		ae = j
		goto f
	}
	ca = F + 8
	cb = 0
	cc = h + 20
	goto ar
at:
	eT = *(*int32)(unsafe.Add(a, uint32(T)))
	az = eT
	goto au
av:
	m.StepsLeft = b - 1
	eV = Fn1882(m, d, az)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		o = T
		p = ab
		q = c
		r = ac
		s = L
		t = h
		u = az
		v = n
		w = k
		x = F
		y = 7
		goto a
	}
	aA = eV
	goto aw
ax:
	if aA != 0 {
		goto bd
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	ce = eZ
be:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ce
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	*(*uint8)(unsafe.Add(a, uint32(e0+ab))) = uint8(e1)
	cf = ac + 4
	cg = T + 16
	aB = ab + 1
	ch = base.B2i32(n != aB)
	if n != aB {
		T = cg
		ab = aB
		ac = cf
		cd = ch
		goto as
	}
	ci = cg
	cj = aB
	ck = cf
	cl = ch
	goto ay
bd:
	ce = aA
	goto be
az:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if e3 != 0 {
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if e4 != 0 {
		goto i
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	e6 = e5 + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(e6)
i:
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = e8
	af = L + e7
	goto aA
aB:
	m.StepsLeft = b - 1
	fa = Fn2289(m, H, 119, aC, af, 0, h, -9)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		o = aC
		p = af
		q = c
		r = ad
		s = L
		t = h
		u = ae
		v = n
		w = k
		x = F
		y = 8
		goto a
	}
	goto aC
aD:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+32))
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	goto aE
aF:
	ag = 0
	fg = m.G1
	if fg == 2 {
		goto bf
	}
	O = d
	bc = ag
	aD = 16970521
	ah = G
	cm = ag
	cn = ag
	bd = ag
bg:
	fs = m.G1
	if fs == 2 {
		goto bh
	}
	be = ag
bi:
	fz = m.G1
	if fz == 0 {
		goto bj
	}
	bf = cm
	aE = cn
bk:
	fC = m.G1
	if fC == 0 {
		goto bl
	}
	aF = bf
bm:
	fE = m.G1
	cp = 0
	if base.B2i32(fE == cp)|base.B2i32(be == cp) != 0 {
		goto bn
	}
	bg = ah
bo:
	fH = m.G1
	if fH == 0 {
		goto bp
	}
	aG = aD
	bh = aF
	bi = bd
bq:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(be == 1) != 0 {
		goto br
	}
bs:
	fN = m.G1
	if fN == 0 {
		goto bt
	}
d:
	fO = m.G1
	if fO == 0 {
		goto bu
	}
j:
	fY = m.G1
	if fY == 1 {
		o = aC
		p = af
		q = c
		r = ad
		s = L
		t = h
		u = ae
		v = n
		w = k
		x = F
		y = 9
		goto a
	}
	goto aG
bf:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 28
	fk = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	fm = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(N)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = fl
	bc = fr
	aD = fm
	ah = fn
	cm = fo
	cn = fp
	bd = fq
	goto bg
k:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cw
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = cv
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 28
	goto j
bh:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	be = fy
	goto bi
bj:
	fA = m.G0
	co = fA - 16
	m.G0 = co
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+241)))
	bf = base.B2i32(fB != 2)
	aE = co
	goto bk
bl:
	if bf != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = ah
	fD = *(*int32)(unsafe.Add(a, uint32(O)))
	aF = fD
	goto bm
bn:
	m.StepsLeft = b - 1
	fF = Fn1740(m, aF, aD, ah)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cs = aD
		ct = ah
		cu = aF
		cv = bd
		cw = 0
		goto k
	}
	bg = fF
	goto bo
bp:
	fI = *(*int32)(unsafe.Add(a, uint32(O)+252))
	cq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(cq)+108))
	aG = fJ
	bh = cq
	bi = fI
	goto bq
br:
	m.StepsLeft = b - 1
	fL = Fn2289(m, bh, 192, aG, bi, 0, bg, -7)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fM = m.G1
	if fM == cr {
		cs = aG
		ct = bg
		cu = bh
		cv = bi
		cw = cr
		goto k
	}
	goto bs
bt:
	if bc == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O)+252)) = aG
	goto d
bu:
	m.G0 = aE + 16
	goto j
aI:
	bj = k + 1
	cE = *(*int32)(unsafe.Add(a, uint32(B)+40))
	f0 = base.B2i32(bj < cE)
	if bj < cE {
		bJ = f0
		aU = cx
		c = c + 24
		R = cy
		C = cz
		z = cA
		j = cB
		D = cC
		k = bj
		E = cD
		goto C
	}
	goto b
aJ:
	m.G0 = G + 32
	goto aK
}
func Fn2412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, b6, b7, b8, b9, ca, e, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, k, y, c, P, aD, z, p, q, A, a4, a5, Q, cn int32
	var co, cp, cq, cr, cs, ct, B, cu, cv, a6, cw, h, R, cx, a7, cy int32
	var cz, cA, r, cB, cC, a8, cD, a9, S, C, cE, D, cF, ba, aE, aF int32
	var cG, aG, cH, T, bb, cI, E, F, G, s, H, I, bc, aH, J, bd int32
	var be, U, cJ, bf, cK, bg, V, bh, aI, aJ, W, X, cL, Y, Z, aa int32
	var ab, ac, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, aK, bs, bt, bu int32
	var bv, bw, bx, cM, ad, by, bz, bA, bB, aL, bC, bD, l, f, bE, K int32
	var t, cN, cO, bF, bG, j, ae, d, cP, cQ, bH, bI, n, aM, cR, cS int32
	var aN, cT, aO, L, bJ, u, af, cU, cV, bK, cW, bL, cX, cY, cZ, bM int32
	var bN, N, aP, c0, ag, c1, aQ, ah, bO, bP, bQ, v, c2, ai, aj, ak int32
	var c3, c4, c5, aR, bR, aS, bS, bT, bU, aT, bV, c6, bW, bX, bY, aU int32
	var w, al, am, c7, c8, an, ao, ap, aq, aV, aW, ar, aX, c9, da, db int32
	var dc, dd, bZ, O, aY, aZ, x, o, de, b0, b1, as, at, b2, a0, b3 int32
	var a1, a2, df, a3, b4, b5, dg, dh, di, dj, dk, au, av, aw, ax, ay int32
	var az, aA, aB, aC, dl, dm, dn, do, dp, dq, g, dr, ds, dt int32
	i = 0
	b6 = m.G1
	if b6 == 2 {
		goto j
	}
	k = l0
	y = l1
	c = l2
	P = i
	aD = i
	z = i
	p = i
	q = i
	A = i
	a4 = i
	a5 = i
	Q = i
k:
	cn = m.G1
	if cn == 2 {
		goto l
	}
	B = i
m:
	cu = m.G1
	if cu == 0 {
		goto n
	}
	h = a4
	R = a5
o:
	cx = m.G1
	a7 = 0
	if base.B2i32(cx == a7)|base.B2i32(B == a7) != 0 {
		goto p
	}
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	bj = P
	bk = aD
	bl = z
	bm = p
	bn = q
	bo = A
	bp = R
	bq = Q
s:
	br = bj
	aK = bk
	bs = bl
	bt = bm
	bu = bn
	bv = bo
	bw = bp
	bx = bq
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = m.G1
	if cM == 0 {
		goto u
	}
	by = bt
	bz = bu
	bA = bw
	bB = bx
v:
	aL = br
	bC = aK
	bD = bs
	l = by
	f = bz
	bE = bv
	K = bA
	t = bB
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto x
	}
	j = bC
	ae = bD
	d = bE
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	n = aL
	aM = ae
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	u = n
	af = aM
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(B == 1) != 0 {
		goto D
	}
	bL = af
E:
	cX = m.G1
	if cX == 0 {
		goto F
	}
	N = u
	aP = bL
g:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	aV = N
	aW = j
	ar = aP
	aX = l
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(B == 2) != 0 {
		goto I
	}
J:
	db = m.G1
	if db == 0 {
		goto K
	}
	bZ = aX
L:
	O = aV
	aY = aW
	aZ = ar
	x = bZ
	o = K
h:
	de = m.G1
	if de == 0 {
		goto M
	}
	a0 = aY
	b3 = aZ
	a1 = f
	a2 = t
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	b5 = b3
P:
	dg = m.G1
	if dg == 0 {
		goto Q
	}
R:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(B == 3) != 0 {
		goto S
	}
d:
	dk = m.G1
	if dk == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
j:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 48
	ca = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = cb
	y = cm
	c = cc
	P = cd
	aD = ce
	z = cf
	p = cg
	q = ch
	A = ci
	a4 = cj
	a5 = ck
	Q = cl
	goto k
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aC
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aB
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 48
	m.StepsLeft = b
	return
l:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	B = ct
	goto m
n:
	cv = m.G0
	a6 = cv - 32
	m.G0 = a6
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	h = a6
	R = cw
	goto o
p:
	m.StepsLeft = b - 1
	Fn2306(m, R, c, y)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		au = P
		av = aD
		aw = z
		ax = p
		ay = q
		az = A
		aA = R
		aB = Q
		aC = 0
		goto a
	}
	goto q
r:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cA&64 == 0 {
		E = P
		F = z
		G = p
		s = q
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+83)))
	if cC == 0 {
		goto V
	}
	S = 18699784
	C = z
W:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch cE - 96 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		E = r
		F = C
		G = p
		s = q
	}
b:
	H = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if H <= 0 {
		Y = E
		Z = G
		aa = s
		ab = A
		ac = Q
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = 0
	if H != 1 {
		goto Z
	}
	bh = bc
	aI = s
	aJ = A
aa:
	W = I + bh*12
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W)+10)))
	if X&96 == 0 {
		Y = W
		Z = X
		aa = aI
		ab = aJ
		ac = I
		goto e
	}
	cL = X | 128
	*(*uint16)(unsafe.Add(a, uint32(W)+10)) = uint16(cL)
	Y = W
	Z = X
	aa = aI
	ab = aJ
	ac = I
e:
	bi = 0 - y
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bi
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1230
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	bj = Y
	bk = H
	bl = F
	bm = Z
	bn = aa
	bo = ab
	bp = bi
	bq = ac
	goto s
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+104))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+108))
	a9 = 20
	S = a8 + cD*a9 - a9
	C = a8
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 1
	E = r
	F = C
	G = p
	s = q
	goto b
Y:
	D = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cF == 0 {
		E = r
		F = C
		G = p
		s = D
		goto b
	}
	ba = D
	aE = 0
	aF = 10
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+cG))))
	if aG&32 == 0 {
		goto ac
	}
	T = aE
ad:
	bb = T + D
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cI != 0 {
		ba = bb
		aE = T
		aF = aF + 12
		goto ab
	}
	E = T
	F = C
	G = aG
	s = D
	goto b
ac:
	if aG&64 != 0 {
		goto ae
	}
af:
	T = aE + 1
	goto ad
ae:
	cH = 64
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(cH)
	goto af
Z:
	aH = H & 32766
	J = I + 22
	bd = bc
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = J - 12
	U = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if U&96 != 0 {
		goto ah
	}
ai:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bf&96 != 0 {
		goto aj
	}
ak:
	bg = J + 24
	V = bd + 2
	if aH != V {
		J = bg
		bd = V
		goto ag
	}
	if H&1 == 0 {
		Y = bg
		Z = V
		aa = U
		ab = aH
		ac = I
		goto e
	}
	bh = V
	aI = U
	aJ = aH
	goto aa
ah:
	cJ = U | 128
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(cJ)
	goto ai
aj:
	cK = bf | 128
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(cK)
	goto ak
u:
	if base.I32_extend16_s(aK) <= 0 {
		goto d
	}
	ad = 0
	by = ad
	bz = ad
	bA = ad
	bB = ad
	goto v
x:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = cO + f*12
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+10)))
	j = bG
	ae = base.B2i32(bG&128 == 0)
	d = bF
	goto y
z:
	if ae != 0 {
		O = aL
		aY = j
		aZ = ae
		x = l
		o = K
		goto h
	}
	cQ = j | 256
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cQ)
	bH = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	n = bI
	aM = base.B2i32(bI == bH)
	goto A
B:
	if aM != 0 {
		L = n
		goto c
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if cS != 0 {
		L = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aN == 0 {
		L = n
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cT < n {
		L = n
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN+n<<4-8)))
	if aO != 0 {
		goto al
	}
	L = aO
c:
	bJ = j & 65279
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(bJ)
	N = L
	aP = bJ
	goto g
al:
	u = aO
	af = h + 4
	goto C
D:
	m.StepsLeft = b - 1
	cV = Fn1844(m, af, u)
	a = m.M
	b = m.StepsLeft
	bK = 1
	cW = m.G1
	if cW == bK {
		au = u
		av = j
		aw = af
		ax = l
		ay = f
		az = d
		aA = K
		aB = t
		aC = bK
		goto a
	}
	bL = cV
	goto E
F:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	cZ = cY & 65279
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cZ)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	bN = base.B2i32(bM&128 == 0)
	if bM&128 == 0 {
		N = u
		aP = bN
		goto g
	}
	O = u
	aY = j
	aZ = bN
	x = l
	o = d
	goto h
G:
	ag = base.I32_extend16_s(f)
	if ag < 0 {
		an = N
		ao = j
		ap = ag
		aq = l
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c1&32 == 0 {
		an = N
		ao = j
		ap = ag
		aq = l
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&65535 == 0 {
		goto am
	}
	ah = 0
	if 3 <= uint32(f-1) {
		goto an
	}
	bS = ah
	bT = ah
ao:
	bU = bT
	aT = aQ + bS*12 + 10
	bV = t & 3
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	bW = 1
	bX = bU + int32(uint32(c6^-1)>>5)&bW
	bY = aT + 12
	aU = bV - bW
	if aU != 0 {
		bU = bX
		aT = bY
		bV = aU
		goto ap
	}
	w = bX
	al = bY
	am = aU
i:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+ag*12)+10)))
	if c7&32 == 0 {
		goto aq
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	an = w
	ao = al
	ap = c8 + (f - w)
	aq = am
f:
	aV = an
	aW = ao
	ar = base.I32_extend16_s(ap) + y
	aX = aq
	goto H
am:
	w = 0
	al = j
	am = l
	goto i
an:
	bO = f & 2147450876
	bP = ah
	bQ = ah
	v = aQ + 46
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(v-36))))
	ai = -1
	aj = 5
	ak = 1
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(v-24))))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(v-12))))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	aR = bQ + int32(uint32(c2^ai)>>(uint(aj)%32))&ak + int32(uint32(c3^ai)>>(uint(aj)%32))&ak + int32(uint32(c4^ai)>>(uint(aj)%32))&ak + int32(uint32(c5^ai)>>(uint(aj)%32))&ak
	bR = v + 48
	aS = bP + 4
	if bO != aS {
		bP = aS
		bQ = aR
		v = bR
		goto ar
	}
	if f&3 == 0 {
		w = aR
		al = bR
		am = bO
		goto i
	}
	bS = aS
	bT = aR
	goto ao
aq:
	an = w
	ao = al
	ap = w
	aq = am
	goto f
I:
	m.StepsLeft = b - 1
	Fn2459(m, k, c, d, ar)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		au = aV
		av = aW
		aw = ar
		ax = aX
		ay = f
		az = d
		aA = K
		aB = t
		aC = 2
		goto a
	}
	goto J
K:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	dd = dc & 65407
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(dd)
	bZ = 1
	goto L
M:
	b0 = 1
	b1 = t + b0
	as = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	at = f + b0
	b2 = base.B2i32(at < as)
	if at < as {
		aL = O
		bC = as
		bD = b2
		l = x
		f = at
		bE = d
		K = o
		t = b1
		goto w
	}
	a0 = as
	b3 = b2
	a1 = at
	a2 = b1
	goto N
O:
	a3 = base.B2i32(o == 0)
	if x != 0 {
		goto as
	}
	b4 = 1
at:
	if b4 == 0 {
		br = O
		aK = a0
		bs = a3
		bt = x
		bu = a1
		bv = d
		bw = o
		bx = a2
		goto t
	}
	b5 = a3
	goto P
as:
	b4 = a3
	goto at
Q:
	if o == 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	goto R
S:
	m.StepsLeft = b - 1
	Fn1725(m, k, 16981697, h)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		au = O
		av = a0
		aw = b5
		ax = x
		ay = a1
		az = d
		aA = o
		aB = a2
		aC = 3
		goto a
	}
	goto d
T:
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 0
	m.G0 = h + 32
	goto U
}
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var c, e, D, ab, at, ac, ad, w, x, bA, bB, bC, bD, bE, bF, bG int32
	var i, bH, bI, E, bJ, au, bK, av, aw, ae, bL, ax, bM, bN, ay, az int32
	var b, bO, aA, bP, aB, aC, bQ, aD, aE, bR, L, F, f, bS, aF, bT int32
	var aG, bU, aH, bV, af, bW, N, bX, aI, G, aJ, aK, aL, aM, O, bY int32
	var P, bZ, aN, b0, aO, aP, b1, aQ, l, b2, aR, b3, b4, aS, b5, ag int32
	var b6, y, n, H, b7, aT, b8, b9, ca, ah, cb, ai, cc, aU, z, aV int32
	var aW, aX, aY, Q, cd, R, ce, aZ, a0, cf, a1, a2, a3, S, cg, aj int32
	var ch, T, A, I, ci, a4, cj, ck, cl, ak, cm, U, cn, a5, B, a6 int32
	var a7, a8, V, W, X, Y, co, al, a9, cp, cq, C, J, K, Z, cr int32
	var ba, cs, ct, cu, am, cv, an, cw, cx, j, ao, bb, ap, bc, cy, cz int32
	var bd, cA, cB, be, aq, cC, bf, bg, cD, bh, aa, bi, bj, cE, bk, cF int32
	var cG, cH, cI, cJ, ar, cK, cL, cM, cN, cO, bl, cP, cQ, as, cR, o int32
	var p, q, r, s, t, u, v, cS, cT, cU, cV, cW, cX, h, cY, cZ int32
	var c0 int32
	_ = cF
	k = 0
	bm = m.G1
	if bm == 2 {
		goto e
	}
	c = l0
	e = l1
	D = l2
	ab = k
	at = k
	ac = k
	ad = k
	w = k
	x = k
f:
	bA = m.G1
	if bA == 2 {
		goto g
	}
	i = k
h:
	bH = m.G1
	if bH == 0 {
		goto i
	}
	E = at
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	ae = ab
l:
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(i == ax) != 0 {
		goto m
	}
	ay = E
n:
	az = ae
	b = ay
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	L = az
	F = ac
	f = ad
q:
	bS = m.G1
	if F != 0 {
		goto r
	}
	aF = 1
s:
	if aF != 0 {
		goto t
	}
	N = L
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	aK = N
	aL = F
w:
	aM = aK
	O = aL
x:
	bY = m.G1
	if bY != 0 {
		goto y
	}
	P = base.B2i32(uint32(D) < 3)
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	l = P
B:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	aS = O
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	y = aS
	n = w
	H = x
F:
	b7 = m.G1
	if H != 0 {
		goto G
	}
	aT = 1
H:
	if aT != 0 {
		goto I
	}
	ai = l
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	aV = y
	aW = H
L:
	aX = ai
	aY = aV
	Q = aW
M:
	cd = m.G1
	if cd == 0 {
		goto N
	}
	a1 = aX
	a2 = aY
	a3 = n
	S = Q
O:
	cg = m.G1
	if cg == 0 {
		goto P
	}
	T = a1
	A = a2
	I = a3
Q:
	ci = m.G1
	if I != 0 {
		goto R
	}
	a4 = 1
S:
	if a4 != 0 {
		goto T
	}
	U = T
U:
	cn = m.G1
	if cn == 0 {
		goto V
	}
	a7 = U
	a8 = I
W:
	V = a7
	W = A
	X = a8
	Y = S
b:
	co = m.G1
	if co == 0 {
		goto X
	}
	C = V
	J = W
	K = X
	Z = Y
Y:
	cr = m.G1
	if Z != 0 {
		goto Z
	}
	ba = 1
aa:
	if ba != 0 {
		goto ab
	}
	an = e
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	bb = C
ae:
	ap = an
	bc = bb
af:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bd {
		goto ah
	}
ai:
	be = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if be != 0 {
		goto aj
	}
	aq = c
ak:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+27)))
	bf = cC | 2
	*(*uint16)(unsafe.Add(a, uint32(aq)+27)) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = bf
	aa = bg
	bi = base.B2i32(bg < cD)
al:
	if bi != 0 {
		goto am
	}
	bj = 1
an:
	if bj != 0 {
		goto ao
	}
ap:
	cI = m.G1
	if cI == 0 {
		goto aq
	}
c:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
as:
	m.StepsLeft = d
	return
e:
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
	c = br
	e = bz
	D = bs
	ab = bt
	at = bu
	ac = bv
	ad = bw
	w = bx
	x = by
	goto f
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = v
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 36
	m.StepsLeft = d
	return
g:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	i = bG
	goto h
i:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = bI
	goto j
k:
	if E != 0 {
		az = ab
		b = E
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if au == 0 {
		goto at
	}
	aw = au
au:
	ae = aw
	goto l
at:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	av = bK | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(av)
	aw = av
	goto au
m:
	m.StepsLeft = d - 1
	bM = Fn1845(m, c)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = e
		p = ae
		q = E
		r = ac
		s = ad
		t = w
		u = x
		v = 0
		goto a
	}
	ay = bM
	goto n
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aA == 0 {
		goto av
	}
	aC = aA - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aC)
	bQ = *(*int32)(unsafe.Add(a, uint32(aC&255<<2+c)+132))
	aD = bQ
aw:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	L = aE
	F = base.B2i32(aE < bR)
	f = aD
	goto q
av:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aB = bP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	aD = aB
	goto aw
r:
	aF = bS
	goto s
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 1) != 0 {
		goto ax
	}
	af = L
ay:
	bW = m.G1
	if bW == 0 {
		aM = af
		O = F
		goto x
	}
	N = af
	goto u
ax:
	aG = 0
	m.StepsLeft = d - 1
	bU = Fn1858(m, b, 72, aG, f, aG)
	a = m.M
	d = m.StepsLeft
	aH = 1
	bV = m.G1
	if bV == aH {
		o = e
		p = L
		q = b
		r = F
		s = f
		t = w
		u = x
		v = aH
		goto a
	}
	af = bU
	goto ay
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = aI + N*20
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(G))) = 72
	aK = G
	aL = aI
	goto w
y:
	P = aM
	goto z
A:
	if P != 0 {
		a1 = P
		a2 = O
		a3 = w
		S = x
		goto O
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aN == 0 {
		goto az
	}
	aP = aN - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aP)
	b1 = *(*int32)(unsafe.Add(a, uint32(aP&255<<2+c)+132))
	aQ = b1
aA:
	l = aQ
	goto B
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aO
	aQ = aO
	goto aA
C:
	aR = 0
	m.StepsLeft = d - 1
	b3 = Fn2289(m, b, 118, aR, l, aR, 17013876, -1)
	a = m.M
	d = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		o = e
		p = l
		q = b
		r = O
		s = f
		t = w
		u = x
		v = 2
		goto a
	}
	aS = b3
	goto D
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	y = ag
	n = ag + 2
	H = base.B2i32(ag < b6)
	goto F
G:
	aT = b7
	goto H
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto aB
	}
	ah = l
aC:
	cb = m.G1
	if cb == 0 {
		aX = ah
		aY = y
		Q = H
		goto M
	}
	ai = ah
	goto J
aB:
	m.StepsLeft = d - 1
	b9 = Fn1858(m, b, 58, l, n, e)
	a = m.M
	d = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		o = e
		p = l
		q = b
		r = y
		s = f
		t = n
		u = H
		v = 3
		goto a
	}
	ah = b9
	goto aC
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = aU + y*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(z))) = 58
	aV = z
	aW = aU
	goto L
N:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ce = base.B2i32(R <= 0)
	if R <= 0 {
		V = R
		W = ce
		X = n
		Y = Q
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = aZ + R*20 - 18
	cf = 83
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(cf)
	V = a0
	W = aZ
	X = n
	Y = Q
	goto b
P:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = aj
	A = aj + 2
	I = base.B2i32(aj < ch)
	goto Q
R:
	a4 = ci
	goto S
T:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 4) != 0 {
		goto aD
	}
	ak = T
aE:
	cm = m.G1
	if cm == 0 {
		V = ak
		W = A
		X = I
		Y = S
		goto b
	}
	U = ak
	goto U
aD:
	m.StepsLeft = d - 1
	ck = Fn1858(m, b, 13, e, A, 0)
	a = m.M
	d = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = e
		p = T
		q = b
		r = A
		s = f
		t = I
		u = S
		v = 4
		goto a
	}
	ak = ck
	goto aE
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = a5 + U*20
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B))) = 13
	a7 = B
	a8 = a5
	goto W
X:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a9 = 2
	cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cq = *(*int32)(unsafe.Add(a, uint32(D<<(uint(a9)%32))+uint32(_consts[36])))
	C = al
	J = al + a9
	K = cq
	Z = base.B2i32(al < cp)
	goto Y
Z:
	ba = cr
	goto aa
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 5) != 0 {
		goto aF
	}
	am = e
aG:
	cv = m.G1
	if cv == 0 {
		ap = am
		bc = C
		goto af
	}
	an = am
	goto ac
aF:
	m.StepsLeft = d - 1
	ct = Fn1858(m, b, K, f, J, e)
	a = m.M
	d = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		o = e
		p = C
		q = b
		r = J
		s = f
		t = K
		u = Z
		v = 5
		goto a
	}
	am = ct
	goto aG
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = cx + C*20
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ao)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ao)
	bb = j
	goto ae
ag:
	bh = ap
	aa = bc
	bi = ap
	goto al
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cB = 67
	*(*uint16)(unsafe.Add(a, uint32(cA+bd*20-18))) = uint16(cB)
	goto ai
aj:
	aq = be
	goto ak
am:
	bj = cy
	goto an
ao:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 6) != 0 {
		goto aH
	}
aI:
	cH = m.G1
	if cH == 0 {
		goto c
	}
	goto ap
aH:
	bk = 1
	m.StepsLeft = d - 1
	cF = Fn1858(m, b, 71, bk, 2, 0)
	a = m.M
	d = m.StepsLeft
	cG = m.G1
	if cG == bk {
		o = bh
		p = aa
		q = b
		r = J
		s = f
		t = K
		u = Z
		v = 6
		goto a
	}
	goto aI
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = cJ + aa*20
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967367
	goto c
ar:
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+83)))
	if cM == 0 {
		goto aJ
	}
aK:
	if f == 0 {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(as) {
		goto d
	}
	cR = as + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(as<<2+c)+132)) = f
d:
	goto as
aJ:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = cN + cO*20
	cP = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(bl-4))) = cP
	cQ = 255
	*(*uint8)(unsafe.Add(a, uint32(bl-19))) = uint8(cQ)
	goto aK
}
func Fn2823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b7, b8, b9, ca, cb, s, cc, cd, ce, cf, cg, ch, ci, cj, c int32
	var a3, ar, as, at, X, a4, a5, ck, cl, cm, cn, co, cp, cq, g, cr int32
	var cs, a6, ct, Y, x, D, cu, a7, cv, a8, cw, cx, a9, J, au, av int32
	var K, cy, ba, cz, cA, Z, cB, bb, bc, bd, be, bf, bg, cC, aw, cD int32
	var cE, bh, e, aa, t, d, cF, cG, u, L, cH, bi, cI, bj, cJ, cK int32
	var cL, cM, E, cN, ax, cO, cP, bk, bl, bm, ay, cQ, az, cR, cS, cT int32
	var cU, cV, bn, cW, cX, q, ab, cY, cZ, c0, c1, c2, c3, c4, bo, c5 int32
	var c6, ac, bp, c7, c8, bq, ad, c9, br, da, aA, aB, aC, db, bs, dc int32
	var dd, bt, de, df, dg, dh, di, dj, dk, dl, bu, dm, dn, do, aD, dp int32
	var bv, aE, aF, aG, dq, bw, dr, F, ae, G, ds, dt, N, du, bx, dv int32
	var dw, dx, dy, dz, by, bz, af, dA, bA, dB, dC, bB, dD, bC, dE, bD int32
	var dF, ag, aH, dG, dH, dI, aI, dJ, aJ, dK, bE, dL, bF, f, aK, ah int32
	var y, dM, dN, O, v, dO, bG, dP, dQ, dR, dS, dT, A, dU, aL, dV int32
	var dW, bH, bI, bJ, ai, dX, aM, dY, dZ, d0, d1, d2, bK, d3, d4, r int32
	var aj, d5, d6, d7, d8, d9, ea, eb, bL, ec, ed, ak, bM, ee, ef, bN int32
	var al, eg, bO, eh, aN, aO, aP, ei, bP, ej, ek, bQ, el, em, en, eo int32
	var ep, eq, er, es, bR, et, eu, ev, aQ, ew, am, ex, bS, aR, P, aS int32
	var ey, bT, an, Q, ez, eA, R, eB, eC, S, eD, eE, eF, aT, eG, eH int32
	var bU, bV, aU, ao, eI, eJ, bW, aV, eK, eL, eM, bX, aW, aX, T, eN int32
	var bY, eO, eP, ap, eQ, eR, eS, aY, eT, aZ, eU, eV, H, eW, h, i int32
	var j, k, l, n, o, eX, eY, eZ, e0, e1, e2, w, e3, e4, e5 int32
	var e6, aq, bZ, I, b0, U, e7, e8, a0, b1, e9, b2, B, b3, C, b4 int64
	var V, fa, fb, a1, b5, fc, b6, W, a2, p int64
	z = 0
	b7 = m.G1
	if b7 == 2 {
		goto k
	}
	c = l0
	a3 = l1
	ar = z
	as = z
	at = z
	X = z
	a4 = z
	a5 = z
	aq = 0
l:
	ck = m.G1
	if ck == 2 {
		goto m
	}
	g = z
n:
	cr = m.G1
	if cr == 0 {
		goto o
	}
	Y = a3
	x = a4
	D = a5
p:
	cu = m.G1
	if cu == 0 {
		goto q
	}
	J = Y
	au = ar
	av = as
	K = at
r:
	cy = m.G1
	ba = 0
	if base.B2i32(cy == ba)|base.B2i32(g == ba) != 0 {
		goto s
	}
	Z = av
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	bc = J
v:
	bd = bc
	be = au
	bf = Z
	bg = K
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	e = bd
	aa = be
	t = bf
	d = bg
y:
	cF = m.G1
	if cF == 0 {
		goto z
	}
	u = aa
	L = X
	I = aq
A:
	cH = m.G1
	if L != 0 {
		goto B
	}
	bi = 1
C:
	if bi != 0 {
		goto D
	}
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	E = L
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	ay = e
I:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	bv = ay
K:
	aE = bv
	aF = u
	aG = E
	U = I
e:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	F = aE
	ae = aF
	G = aG
M:
	ds = m.G1
	if ds == 0 {
		goto N
	}
	N = ae
O:
	du = m.G1
	if N != 0 {
		goto P
	}
	bx = 1
Q:
	if bx != 0 {
		goto R
	}
	b1 = U
S:
	dy = m.G1
	if dy == 0 {
		goto T
	}
	bz = N
	b2 = b1
U:
	af = bz
	B = b2
f:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	bB = F
W:
	dD = m.G1
	if dD == 0 {
		goto X
	}
	ag = bB
	aH = af
Y:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	aI = ag
aa:
	dJ = m.G1
	if dJ == 0 {
		goto ab
	}
	f = aI
	aK = aH
	ah = t
	y = G
ac:
	dM = m.G1
	if dM == 0 {
		goto ad
	}
	O = aK
	v = ah
	C = B
ae:
	dO = m.G1
	if O != 0 {
		goto af
	}
	bG = 1
ag:
	if bG != 0 {
		goto ah
	}
ai:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
	A = O
ak:
	dU = m.G1
	if dU == 0 {
		goto al
	}
	ai = f
am:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
	am = v
ao:
	ex = m.G1
	if am != 0 {
		goto ap
	}
	bS = 1
aq:
	if bS == 0 {
		bX = c
		aW = ai
		aX = A
		T = am
		a2 = C
		goto ar
	}
	aR = ai
	P = A
	aS = am
	V = C
g:
	ey = m.G1
	if ey == 0 {
		goto as
	}
	an = aR
	Q = aS
at:
	ez = m.G1
	if ez == 0 {
		goto au
	}
	R = an
av:
	eB = m.G1
	if eB == 0 {
		goto aw
	}
	S = c
ax:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 10) != 0 {
		goto ay
	}
	a1 = V
az:
	eF = m.G1
	if eF == 0 {
		aU = S
		ao = R
		W = a1
		goto h
	}
	aT = S
	b5 = a1
aA:
	eG = m.G1
	if eG == 0 {
		goto aB
	}
	bV = aT
	b6 = b5
aC:
	aU = bV
	ao = R
	W = b6
h:
	eI = m.G1
	if eI == 0 {
		goto aD
	}
	aV = aU
aE:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 11) != 0 {
		goto aF
	}
aG:
	eM = m.G1
	if eM == 0 {
		goto aH
	}
	bX = aV
	aW = ao
	aX = P
	T = Q
	a2 = W
ar:
	eN = m.G1
	if eN == 0 {
		goto aI
	}
	ap = bX
aJ:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 12) != 0 {
		goto aK
	}
	aY = ap
aL:
	eT = m.G1
	if eT == 0 {
		goto aM
	}
	aZ = aY
aN:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 13) != 0 {
		goto aO
	}
aP:
	H = T
b:
	eW = m.G1
	if eW == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 40
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e6 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cc
	a3 = cj
	ar = cd
	as = ce
	at = cf
	X = cg
	a4 = ch
	a5 = ci
	aq = e6
	goto l
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = o
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = D
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 40
	m.StepsLeft = b
	return 0
m:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	g = cq
	goto n
o:
	cs = m.G0
	a6 = cs - 32
	m.G0 = a6
	ct = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Y = ct
	x = a6
	D = c + 48
	goto p
q:
	if Y != 0 {
		bd = Y
		be = ar
		bf = as
		bg = at
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = base.B2i32(a8 != 5)
	if a8 != 5 {
		goto aR
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = base.B2i32(cx != 0)
aS:
	J = a9
	au = cw
	av = a7
	K = cv
	goto r
aR:
	a9 = 2
	goto aS
s:
	m.StepsLeft = b - 1
	cz = Fn2814(m, K, J, D)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = c
		i = J
		j = au
		k = av
		l = K
		n = X
		p = aq
		o = 0
		goto a
	}
	Z = cz
	goto t
u:
	if Z != 0 {
		H = Z
		goto b
	}
	bb = K + J<<2
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = 0
	bc = bb
	goto v
x:
	aw = 0
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if cD&2 == aw {
		H = aw
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e = bh
	aa = base.B2i32(bh == 0)
	t = aw
	d = cE
	goto y
z:
	if aa != 0 {
		aE = e
		aF = aa
		aG = X
		U = aq
		goto e
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+136))
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	u = cG
	L = base.B2i32(bZ <= 0)
	I = bZ
	goto A
B:
	bi = cH
	goto C
D:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 1) != 0 {
		goto aT
	}
aU:
	goto E
aT:
	m.StepsLeft = b - 1
	Fn1722(m, u, e)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cJ = m.G1
	if cJ == bj {
		h = c
		i = e
		j = u
		k = t
		l = d
		n = L
		p = I
		o = bj
		goto a
	}
	goto aU
F:
	m.StepsLeft = b - 1
	cL = Fn1723(m, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		h = c
		i = e
		j = u
		k = t
		l = d
		n = L
		p = I
		o = 2
		goto a
	}
	E = cL
	goto G
H:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ax
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+151)) = uint8(cO)
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b0
	cP = 65282
	*(*uint16)(unsafe.Add(a, uint32(e)+148)) = uint16(cP)
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = b0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ax
	if E == ax {
		goto aV
	}
	bm = e
aW:
	ay = bm
	goto I
aV:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	bl = base.B2i32(bk == 0)
	if bk == 0 {
		aE = bl
		aF = u
		aG = E
		U = I
		goto e
	}
	bm = bl
	goto aW
J:
	az = 0
	cR = m.G1
	if cR == 2 {
		goto aX
	}
	q = u
	ab = E
aY:
	cY = m.G1
	if cY == 2 {
		goto aZ
	}
	bo = az
a0:
	c5 = m.G1
	if c5 == 0 {
		goto a1
	}
	ac = az
	bp = az
a2:
	c7 = m.G1
	if c7 == 0 {
		goto a3
	}
	aC = ab
a4:
	db = m.G1
	bs = 0
	if base.B2i32(db == bs)|base.B2i32(bo == bs) != 0 {
		goto a5
	}
a6:
	dd = m.G1
	if dd == 0 {
		goto a7
	}
	bt = aC
a8:
	de = m.G1
	if de == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dp = m.G1
	if dp == 1 {
		h = c
		i = ay
		j = u
		k = t
		l = d
		n = E
		p = I
		o = 3
		goto a
	}
	bv = aD
	goto K
aX:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bn)))
	cX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	q = cW
	ab = cX
	goto aY
ba:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = q
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aC
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	aD = 0
	goto c
aZ:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bo = c4
	goto a0
a1:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	ac = c6
	bp = base.B2i32(ab == 3082)
	goto a2
a3:
	if bp|ac&255 == 0 {
		bt = ab
		goto a8
	}
	c8 = base.B2i32(ac&255 == 0)
	if ac&255 == 0 {
		aB = c8
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+220))
	if bq != 0 {
		aB = bq
		goto i
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(q)+320)) = ad
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(ad)
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+328))
	br = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(q)+328)) = br
	if br == ad {
		goto bb
	}
	aA = ad
bc:
	*(*uint16)(unsafe.Add(a, uint32(q)+332)) = uint16(aA)
	aB = aA
i:
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = 7
	aC = aB
	goto a4
bb:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(q)+334)))
	aA = da
	goto bc
a5:
	m.StepsLeft = b - 1
	Fn1732(m, q, 7)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto ba
	}
	goto a6
a7:
	aD = 7
	goto c
a9:
	df = *(*int32)(unsafe.Add(a, uint32(q)+72))
	aD = bt & df
	goto c
L:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	F = dr
	ae = bw
	G = base.B2i32(bw == 0)
	goto M
N:
	if G != 0 {
		dt = *(*int32)(unsafe.Add(a, uint32(c)+24))
		N = base.B2i32(dt < 5)
		goto O
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	af = ae
	B = e7
	goto f
P:
	bx = du
	goto Q
R:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 4) != 0 {
		goto bd
	}
	a0 = U
be:
	dx = m.G1
	if dx == 0 {
		af = N
		B = a0
		goto f
	}
	b1 = a0
	goto S
bd:
	m.StepsLeft = b - 1
	e8 = Fn1715(m, F, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		h = c
		i = F
		j = N
		k = t
		l = d
		n = G
		p = U
		o = 4
		goto a
	}
	a0 = e8
	goto be
T:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	by = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	e9 = *(*int64)(unsafe.Add(a, uint32(by)+24))
	bz = by
	b2 = e9
	goto U
V:
	bA = 1
	m.StepsLeft = b - 1
	dB = Fn1827(m, F, bA, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bA {
		h = c
		i = F
		j = af
		k = t
		l = d
		n = G
		p = B
		o = 5
		goto a
	}
	bB = dB
	goto W
X:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(bC)+108))
	bD = dE + 1
	*(*int32)(unsafe.Add(a, uint32(bC)+108)) = bD
	dF = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = dF
	aH = bD
	goto Y
Z:
	m.StepsLeft = b - 1
	dH = Fn1714(m, ag)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = c
		i = ag
		j = aH
		k = t
		l = d
		n = G
		p = B
		o = 6
		goto a
	}
	aI = dH
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+108))
	bE = dK - 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+108)) = bE
	if aI != 100 {
		bF = *(*int32)(unsafe.Add(a, uint32(D)))
		f = bF
		aK = aJ
		ah = base.B2i32(bF == 0)
		y = bE
		goto ac
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dL & -3
	H = t
	goto b
ad:
	if ah != 0 {
		aR = f
		P = aK
		aS = ah
		V = B
		goto g
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(f)+136))
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	O = base.B2i32(b3 <= 0)
	v = dN
	C = b3
	goto ae
af:
	bG = dO
	goto ag
ah:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 7) != 0 {
		goto bf
	}
bg:
	goto ai
bf:
	m.StepsLeft = b - 1
	Fn1722(m, v, f)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = c
		i = f
		j = O
		k = v
		l = d
		n = y
		p = C
		o = 7
		goto a
	}
	goto bg
aj:
	m.StepsLeft = b - 1
	dS = Fn1723(m, f)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = c
		i = f
		j = O
		k = v
		l = d
		n = y
		p = C
		o = 8
		goto a
	}
	A = dS
	goto ak
al:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aL
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+151)) = uint8(dV)
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = b4
	dW = 65282
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(dW)
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = b4
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aL
	if A == aL {
		goto bh
	}
	bJ = f
bi:
	ai = bJ
	goto am
bh:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		aR = bI
		P = A
		aS = v
		V = C
		goto g
	}
	bJ = bI
	goto bi
an:
	aM = 0
	dY = m.G1
	if dY == 2 {
		goto bj
	}
	r = v
	aj = A
bk:
	d5 = m.G1
	if d5 == 2 {
		goto bl
	}
	bL = aM
bm:
	ec = m.G1
	if ec == 0 {
		goto bn
	}
	ak = aM
	bM = aM
bo:
	ee = m.G1
	if ee == 0 {
		goto bp
	}
	aP = aj
bq:
	ei = m.G1
	bP = 0
	if base.B2i32(ei == bP)|base.B2i32(bL == bP) != 0 {
		goto br
	}
bs:
	ek = m.G1
	if ek == 0 {
		goto bt
	}
	bQ = aP
bu:
	el = m.G1
	if el == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ew = m.G1
	if ew == 1 {
		h = c
		i = ai
		j = A
		k = v
		l = d
		n = y
		p = C
		o = 9
		goto a
	}
	am = aQ
	goto ao
bj:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 8
	d2 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	r = d3
	aj = d4
	goto bk
bw:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = r
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aP
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	aQ = 0
	goto d
bl:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bL = eb
	goto bm
bn:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	ak = ed
	bM = base.B2i32(aj == 3082)
	goto bo
bp:
	if bM|ak&255 == 0 {
		bQ = aj
		goto bu
	}
	ef = base.B2i32(ak&255 == 0)
	if ak&255 == 0 {
		aO = ef
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if bN != 0 {
		aO = bN
		goto j
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(r)+320)) = al
	*(*uint8)(unsafe.Add(a, uint32(r)+83)) = uint8(al)
	eg = *(*int32)(unsafe.Add(a, uint32(r)+328))
	bO = eg - 1
	*(*int32)(unsafe.Add(a, uint32(r)+328)) = bO
	if bO == al {
		goto bx
	}
	aN = al
by:
	*(*uint16)(unsafe.Add(a, uint32(r)+332)) = uint16(aN)
	aO = aN
j:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 7
	aP = aO
	goto bq
bx:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(r)+334)))
	aN = eh
	goto by
br:
	m.StepsLeft = b - 1
	Fn1732(m, r, 7)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto bw
	}
	goto bs
bt:
	aQ = 7
	goto d
bv:
	em = *(*int32)(unsafe.Add(a, uint32(r)+72))
	aQ = bQ & em
	goto d
ap:
	bS = ex
	goto aq
as:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	an = bT
	Q = base.B2i32(bT == 0)
	goto at
au:
	if Q != 0 {
		eA = *(*int32)(unsafe.Add(a, uint32(c)+24))
		R = base.B2i32(eA < 5)
		goto av
	}
	fa = *(*int64)(unsafe.Add(a, uint32(an)+8))
	aU = c
	ao = an
	W = fa
	goto h
aw:
	if R != 0 {
		aT = c
		b5 = V
		goto aA
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	S = eC
	goto ax
ay:
	m.StepsLeft = b - 1
	fb = Fn1715(m, S, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = S
		i = R
		j = P
		k = Q
		l = d
		n = y
		p = V
		o = 10
		goto a
	}
	a1 = fb
	goto az
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(bU)+24))
	bV = bU
	b6 = fc
	goto aC
aD:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(eJ)+48))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(x))) = W
	aV = bW
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2806(m, d, 16814574, x)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		h = aV
		i = ao
		j = P
		k = Q
		l = d
		n = y
		p = W
		o = 11
		goto a
	}
	goto aG
aH:
	H = 267
	goto b
aI:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bY)+164))
	if eO == 0 {
		H = T
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bY)))
	ap = eP
	goto aJ
aK:
	m.StepsLeft = b - 1
	eR = Fn1735(m, ap)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = ap
		i = aW
		j = aX
		k = T
		l = d
		n = y
		p = a2
		o = 12
		goto a
	}
	aY = eR
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aY
	aZ = x + 16
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2806(m, d, 16819710, aZ)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		h = aZ
		i = aW
		j = aX
		k = T
		l = d
		n = y
		p = a2
		o = 13
		goto a
	}
	goto aP
aQ:
	m.G0 = x + 32
	m.StepsLeft = b
	return H
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ct, cu, cv, cw, cx, g, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, u, ac, a8, r, ad, ae, a9, ba, bb, bc int32
	var bd, be, af, bf, bg, cN, cO, cP, cQ, cR, cS, cT, bh, cU, cV, ag int32
	var bi, ah, ai, aj, k, p, ak, al, cW, bj, h, am, bk, v, an, E int32
	var ao, bl, bm, bn, F, ap, bo, aq, bp, bq, br, s, ar, as, at, bs int32
	var cX, bt, bu, G, c, bv, H, cY, bw, bx, au, by, av, I, J, cZ int32
	var aw, ax, ay, az, c0, bz, bA, c1, n, bB, aA, bC, aB, K, L, c2 int32
	var w, aC, aD, c3, bD, c4, bE, bF, N, aE, f, c5, c6, bG, bH, c7 int32
	var c8, c9, aF, aG, da, db, dc, dd, x, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, aH, bQ, aI, q, aJ, aK, y, O, z, bR, de, P, aL, bS, Q int32
	var aM, bT, aN, bU, bV, bW, bX, aO, t, aP, aQ, bY, df, bZ, b0, aR int32
	var d, b1, b2, dg, b3, b4, aS, b5, aT, R, S, dh, aU, aV, aW, aX int32
	var di, b6, b7, dj, o, b8, aY, b9, aZ, T, U, dk, A, a0, a1, dl int32
	var ca, dm, cb, cc, V, a2, B, dn, cd, ce, cf, do, a3, e, W, C int32
	var a4, X, dp, cg, ch, dq, dr, D, ds, dt, ci, a5, du, Y, cj, ck int32
	var cl, cm, cn, i, dv, co, cp, cq, dw, dx, cr, a6, a7, dy, dz, dA int32
	var cs, Z, aa, ab, dB, dC, dD, dE, dF, dG, dH, j, dI, dJ, dK int32
	var dL int64
	_, _, _, _ = cZ, c2, dh, dk
	l = 0
	ct = m.G1
	if ct == 2 {
		goto m
	}
	u = l0
	ac = l1
	a8 = l2
	r = l3
	ad = l4
	ae = l5
	a9 = l
	ba = l
	bb = l
	bc = l
	bd = l
	be = l
	af = l
	bf = l
	bg = l
n:
	cN = m.G1
	if cN == 2 {
		goto o
	}
	bh = l
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	ai = a8
	aj = ba
	k = bb
	p = bd
	ak = be
	al = bf
r:
	cW = m.G1
	if cW == 0 {
		goto s
	}
	bL = ai
	bM = ad
	bN = a9
	bO = aj
	bP = bc
	aH = ak
	bQ = af
	aI = al
t:
	q = bL
	aJ = bM
	aK = bN
	y = bO
	O = bP
	z = bQ
	bR = bg
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto u
	}
	a3 = q
	e = aJ
	W = aK
	C = O
	a4 = z
	X = bR
v:
	dp = m.G1
	cg = 0
	if base.B2i32(dp == cg)|base.B2i32(bh == cg) != 0 {
		goto w
	}
	D = W
x:
	ds = m.G1
	if ds == 0 {
		goto y
	}
	ab = D
a:
	dB = m.G1
	if dB == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 60
	cx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = cy
	ac = cM
	a8 = cz
	r = cA
	ad = cB
	ae = cC
	a9 = cD
	ba = cE
	bb = cF
	bc = cG
	bd = cH
	be = cI
	af = cJ
	bf = cK
	bg = cL
	goto n
A:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ch
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = X
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 60
	m.StepsLeft = b
	return 0
o:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bh = cT
	goto p
q:
	cV = m.G0
	ag = cV - 48
	m.G0 = ag
	bi = 0
	if r != 0 {
		goto B
	}
	ah = bi
C:
	ai = r
	aj = ag + 16
	k = ag
	p = ah
	ak = bi
	al = ah - 1
	goto r
B:
	ah = r + ad
	goto C
s:
	bj = ai
	h = aj
	am = ak
	bk = af
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = bj
	an = bk
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k+4+am<<2))) = v - r
	if uint32(p) <= uint32(v) {
		goto F
	}
	E = v + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bl = base.B2i32(192 <= uint32(ao))
	if bl == 0 {
		goto G
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[38]))))
	if uint32(p) <= uint32(E) {
		s = bm
		ar = an
		as = E
		goto g
	}
	bn = al - v
	F = E
	ap = bm
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aq = base.B2i32(bo&192 == 128)
	if aq == 0 {
		s = ap
		ar = aq
		as = F
		goto g
	}
	bp = bo&63 | ap<<6
	bq = 1
	br = bn - bq
	if br != 0 {
		bn = br
		F = F + bq
		ap = bp
		goto H
	}
	s = bp
	ar = aq
	as = p
g:
	at = 65533
	if s&-2048 == 55296 {
		goto I
	}
	bs = s
J:
	cX = base.B2i32(uint32(s) < 128)
	if uint32(s) < 128 {
		goto K
	}
	bt = bs
L:
	if s&-2 == 65534 {
		goto M
	}
	bu = bt
N:
	G = as
	c = bu
	bv = cX
	H = ar
O:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if cY != 0 {
		goto P
	}
	f = c
Q:
	if f == 0 {
		v = G
		an = H
		goto E
	}
	if uint32(f) <= 127 {
		goto R
	}
	if uint32(f) <= 2047 {
		goto S
	}
	if uint32(f) <= 65535 {
		goto T
	}
	aF = 63
	aG = 128
	da = f&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(da)
	db = int32(uint32(f)>>6)&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(db)
	dc = int32(uint32(f)>>12)&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(dc)
	dd = int32(uint32(f)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dd)
	x = h + 4
b:
	bI = am + 1
	if bI != 3 {
		bj = G
		h = x
		am = bI
		bk = H
		goto D
	}
	bJ = 1
	bK = k + 16
	bL = G
	bM = bK
	bN = f
	bO = x
	bP = bv
	aH = bK | bJ
	bQ = H
	aI = p - bJ
	goto t
F:
	ab = 0
	goto a
G:
	G = E
	c = ao
	bv = bl
	H = an
	goto O
I:
	bs = at
	goto J
K:
	bt = at
	goto L
M:
	bu = at
	goto N
P:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if c <= 127 {
		goto U
	}
	if uint32(c) <= 65535 {
		goto V
	}
	bE = 40
	if uint32(c-66560) < uint32(bE) {
		goto W
	}
	bF = c
X:
	N = bF
c:
	aE = N
h:
	f = aE
	goto Q
U:
	if uint32(c-65) < 26 {
		goto Y
	}
	bx = c
Z:
	aE = bx
	goto h
Y:
	bx = c | 32
	goto Z
V:
	au = 0
	by = -1
	av = 162
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(uint32(au+av) >> 1)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[39]))))
	cZ = base.B2i32(uint32(c) < uint32(J))
	if uint32(c) < uint32(J) {
		goto ab
	}
	aw = I
ac:
	if uint32(c) < uint32(J) {
		goto ad
	}
	ax = av
ae:
	if uint32(c) < uint32(J) {
		goto af
	}
	ay = I + 1
ag:
	if ay <= ax {
		au = ay
		by = aw
		av = ax
		goto aa
	}
	az = aw << 2
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[40]))))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(az)+uint32(_consts[39]))))
	if uint32(c0+bz) <= uint32(c) {
		n = c
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[41]))))
	if bA&(c^bz)&1 != 0 {
		n = c
		goto i
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bA&254)+uint32(_consts[42]))))
	n = (c1 + c) & 65535
i:
	if bw == 0 {
		N = n
		goto c
	}
	bB = 0
	aA = 125
	bC = bB
	aB = bB
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = base.I32_div_s(aA+aB, int32(2))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[43]))))
	c2 = base.B2i32(uint32(n<<3|7) < uint32(L))
	if uint32(n<<3|7) < uint32(L) {
		goto ai
	}
	w = K
aj:
	if uint32(n<<3|7) < uint32(L) {
		goto ak
	}
	aC = aA
al:
	if uint32(n<<3|7) < uint32(L) {
		goto am
	}
	aD = K + 1
an:
	if aD <= aC {
		aA = aC
		bC = w
		aB = aD
		goto ah
	}
	if bw != 2 {
		goto ao
	}
ap:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[43]))))
	if uint32(int32(uint32(bD)>>3)+bD&7) < uint32(n) {
		N = n
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[44]))))
	aE = c4 & 127
	goto h
ab:
	aw = by
	goto ac
ad:
	ax = I - 1
	goto ae
af:
	ay = au
	goto ag
ai:
	w = bC
	goto aj
ak:
	aC = K - 1
	goto al
am:
	aD = aB
	goto an
ao:
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[44]))))
	if c3 < 0 {
		N = n
		goto c
	}
	goto ap
W:
	bF = c + bE
	goto X
R:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	x = h + 1
	goto b
S:
	c5 = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(c5)
	c6 = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c6)
	x = h + 2
	goto b
T:
	bG = 63
	bH = 128
	c7 = f&bG | bH
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(c7)
	c8 = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c8)
	c9 = int32(uint32(f)>>6)&bG | bH
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(c9)
	x = h + 3
	goto b
u:
	if uint32(p) <= uint32(q) {
		goto aq
	}
	P = q + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 192 <= uint32(aL) {
		goto ar
	}
	aR = P
	d = aL
	b1 = O
	b2 = z
as:
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if dg != 0 {
		goto at
	}
	B = d
au:
	dn = base.B2i32(B == 0)
	if B == 0 {
		q = aR
		aJ = B
		aK = dn
		O = b1
		z = b2
		goto f
	}
	cd = aR
	ce = B
av:
	cf = k + 16
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = cd
	e = ce
	W = cf
	C = q - r
	a4 = y - cf
	X = do
	goto v
aq:
	cd = q
	ce = 0
	goto av
ar:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[38]))))
	if uint32(p) <= uint32(P) {
		aO = P
		t = bS
		aP = z
		goto j
	}
	Q = P
	aM = bS
	bT = aI - q
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bU = base.B2i32(aN&192 != 128)
	if aN&192 != 128 {
		aO = Q
		t = aM
		aP = bU
		goto j
	}
	bV = aN&63 | aM<<6
	bW = 1
	bX = bT - bW
	if bX != 0 {
		Q = Q + bW
		aM = bV
		bT = bX
		goto aw
	}
	aO = p
	t = bV
	aP = bU
j:
	aQ = 65533
	if t&-2048 == 55296 {
		goto ax
	}
	bY = t
ay:
	df = base.B2i32(uint32(t) < 128)
	if uint32(t) < 128 {
		goto az
	}
	bZ = bY
aA:
	if t&-2 == 65534 {
		goto aB
	}
	b0 = bZ
aC:
	aR = aO
	d = b0
	b1 = df
	b2 = aP
	goto as
ax:
	bY = aQ
	goto ay
az:
	bZ = aQ
	goto aA
aB:
	b0 = aQ
	goto aC
at:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if d <= 127 {
		goto aD
	}
	if uint32(d) <= 65535 {
		goto aE
	}
	cb = 40
	if uint32(d-66560) < uint32(cb) {
		goto aF
	}
	cc = d
aG:
	V = cc
d:
	a2 = V
k:
	B = a2
	goto au
aD:
	if uint32(d-65) < 26 {
		goto aH
	}
	b4 = d
aI:
	a2 = b4
	goto k
aH:
	b4 = d | 32
	goto aI
aE:
	aS = 0
	b5 = -1
	aT = 162
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(uint32(aS+aT) >> 1)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[39]))))
	dh = base.B2i32(uint32(d) < uint32(S))
	if uint32(d) < uint32(S) {
		goto aK
	}
	aU = R
aL:
	if uint32(d) < uint32(S) {
		goto aM
	}
	aV = aT
aN:
	if uint32(d) < uint32(S) {
		goto aO
	}
	aW = R + 1
aP:
	if aW <= aV {
		aS = aW
		b5 = aU
		aT = aV
		goto aJ
	}
	aX = aU << 2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[40]))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+uint32(_consts[39]))))
	if uint32(di+b6) <= uint32(d) {
		o = d
		goto l
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[41]))))
	if b7&(d^b6)&1 != 0 {
		o = d
		goto l
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b7&254)+uint32(_consts[42]))))
	o = (dj + d) & 65535
l:
	if b3 == 0 {
		V = o
		goto d
	}
	b8 = 0
	aY = 125
	b9 = b8
	aZ = b8
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = base.I32_div_s(aY+aZ, int32(2))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[43]))))
	dk = base.B2i32(uint32(o<<3|7) < uint32(U))
	if uint32(o<<3|7) < uint32(U) {
		goto aR
	}
	A = T
aS:
	if uint32(o<<3|7) < uint32(U) {
		goto aT
	}
	a0 = aY
aU:
	if uint32(o<<3|7) < uint32(U) {
		goto aV
	}
	a1 = T + 1
aW:
	if a1 <= a0 {
		aY = a0
		b9 = A
		aZ = a1
		goto aQ
	}
	if b3 != 2 {
		goto aX
	}
aY:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[43]))))
	if uint32(int32(uint32(ca)>>3)+ca&7) < uint32(o) {
		V = o
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[44]))))
	a2 = dm & 127
	goto k
aK:
	aU = b5
	goto aL
aM:
	aV = R - 1
	goto aN
aO:
	aW = aS
	goto aP
aR:
	A = b9
	goto aS
aT:
	a0 = T - 1
	goto aU
aV:
	a1 = aZ
	goto aW
aX:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[44]))))
	if dl < 0 {
		V = o
		goto d
	}
	goto aY
aF:
	cc = d + cb
	goto aG
w:
	ch = 0
	m.StepsLeft = b - 1
	dq = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ac, ch, W, a4, X, C)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto A
	}
	D = dq
	goto x
y:
	if e == 0 {
		ab = D
		goto a
	}
	if D != 0 {
		ab = D
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if 192 <= uint32(dt) {
		goto aZ
	}
	Y = aH
a0:
	cj = y - Y
	ck = 0
	cl = base.B2i32(cj == ck)
	if cl == ck {
		goto a1
	}
	cn = cl
a2:
	i = y + (k + 16 - Y)
	if uint32(e) <= 127 {
		goto a3
	}
	if uint32(e) <= 2047 {
		goto a4
	}
	if uint32(e) <= 65535 {
		goto a5
	}
	a6 = 63
	a7 = 128
	dy = e&a6 | a7
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(dy)
	dz = int32(uint32(e)>>6)&a6 | a7
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(dz)
	dA = int32(uint32(e)>>12)&a6 | a7
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(dA)
	cs = int32(uint32(e)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cs)
	Z = cs
	aa = i + 4
e:
	dL = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = dL
	q = a3
	aJ = Z
	aK = i
	y = aa
	O = C
	z = cn
	bR = X
	goto f
aZ:
	ci = k + 16
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = ci + 1
	du = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if du < -64 {
		ci = a5
		goto a6
	}
	Y = a5
	goto a0
a1:
	cm = k + 16
	base.MemoryCopy(m, cm, Y, cj)
	cn = cm
	goto a2
a3:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e)
	Z = e
	aa = i + 1
	goto e
a4:
	dv = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(dv)
	co = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(co)
	Z = co
	aa = i + 2
	goto e
a5:
	cp = 63
	cq = 128
	dw = e&cp | cq
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(dw)
	dx = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dx)
	cr = int32(uint32(e)>>6)&cp | cq
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(cr)
	Z = cr
	aa = i + 3
	goto e
z:
	m.G0 = k + 48
	m.StepsLeft = b
	return ab
}
func Fn3793(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cG, cH, cI, cJ, cK, u, cL, cM, cN, cO, cP, cQ, cR, aa, c int32
	var ab, bt, ac, s, bu, cS, cT, cU, cV, cW, cX, cY, d, cZ, c0, bv int32
	var c1, ad, z, c2, bw, aK, c3, bx, c4, c5, G, c6, c7, ae, c8, by int32
	var c9, bz, da, db, dc, bA, aL, q, dd, de, bB, bC, bD, Q, aM, aN int32
	var aO, aP, af, aQ, aR, df, dg, dh, di, dj, dk, ag, dl, dm, dn, do int32
	var ah, aS, aT, aU, dp, dq, dr, ds, dt, du, dv, dw, bE, bF, dx, dy int32
	var bG, dz, dA, dB, dC, dD, dE, dF, ai, dG, dH, dI, bH, dJ, aV, dK int32
	var r, bI, aW, dL, aX, dM, dN, bJ, aY, bK, bL, bM, A, B, dO, aZ int32
	var dP, aj, dQ, ak, a0, R, dR, a1, dS, dT, dU, dV, dW, a2, dX, dY int32
	var dZ, S, bN, bO, d0, d1, d2, d3, d4, d5, d6, bP, d7, bQ, d8, al int32
	var am, d9, bR, a3, ea, eb, C, ec, a4, bS, ed, bT, bU, ee, ef, eg int32
	var eh, ei, ej, a5, ek, el, em, bV, en, an, eo, ep, ao, eq, er, es int32
	var a6, et, ap, a7, aq, eu, ev, ew, a8, ex, T, bW, bX, ey, bY, bZ int32
	var ar, as, at, ez, b0, eA, eB, eC, b1, a9, eD, D, f, b2, au, eE int32
	var b3, eF, b4, av, aw, eG, eH, eI, eJ, eK, eL, b5, eM, eN, ax, ba int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, b6, eW, eX, b7, eY, eZ, e0, e1 int32
	var e2, e3, e4, b8, e5, e6, e7, b9, e8, v, e9, ca, cb, cc, w, H int32
	var ay, fa, cd, ce, cf, bb, fb, fc, fd, bc, fe, I, J, ff, fg, cg int32
	var fh, fi, fj, fk, fl, bd, fm, fn, e, ch, fo, fp, fq, fr, fs, ft int32
	var fu, K, fv, be, fw, fx, ci, cj, bf, fy, ck, fz, fA, cl, fB, fC int32
	var L, fD, fE, cm, fF, fG, fH, fI, fJ, fK, fL, fM, fN, cn, fO, fP int32
	var co, fQ, U, V, fR, fS, fT, fU, fV, fW, bg, fX, fY, fZ, f0, f1 int32
	var cp, bh, f2, f3, f4, N, t, bi, W, bj, az, f5, cq, f6, cr, aA int32
	var aB, f7, f8, f9, ga, gb, gc, cs, gd, ge, aC, bk, gf, gg, gh, gi int32
	var gj, gk, gl, gm, ct, gn, gp, cu, gq, gr, gs, gt, gu, gv, gw, cv int32
	var gx, gy, gz, cw, gA, x, gB, cx, cy, cz, O, aD, aE, gC, gD, gE int32
	var gF, gG, bl, gH, X, gI, aF, gJ, gK, gL, gM, gN, gO, aG, gP, gQ int32
	var gR, gS, aH, bm, bn, bo, gT, gU, gV, gW, gX, gY, gZ, g0, cA, cB int32
	var g1, g2, cC, g3, g4, g5, g6, g7, g8, g9, aI, ha, hb, hc, cD, hd int32
	var cE, he, hf, g, h, i, j, k, l, n, hg, hh, hi, hj, hk, hl int32
	var y, hm, hn, ho int32
	var hp, o, hq, E, hr, hs, bp, bq, ht, br, bs, cF, hu, Y, P, aJ float64
	var Z, p float64
	F = 0
	cG = m.G1
	if cG == 2 {
		goto p
	}
	aa = l0
	c = l1
	ab = F
	bt = F
	ac = F
	s = F
	bu = F
	o = float64(0)
q:
	cS = m.G1
	if cS == 2 {
		goto r
	}
	d = F
s:
	cZ = m.G1
	if cZ == 0 {
		goto t
	}
	ad = bt
	z = bu
u:
	c2 = m.G1
	if ad != 0 {
		goto v
	}
	bw = 1
w:
	aK = 0
	c3 = m.G1
	if base.B2i32(c3 == aK)|base.B2i32(d == aK) != 0 {
		goto x
	}
	bx = aK
y:
	if bx != 0 {
		goto z
	}
	G = aa
A:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
	ae = ad
C:
	c8 = m.G1
	if ae != 0 {
		goto D
	}
	by = 1
E:
	if by != 0 {
		goto F
	}
G:
	dc = m.G1
	if dc == 0 {
		goto H
	}
	aL = ab
	q = ae
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	af = G
	aQ = aL
	aR = ac
K:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	aV = af
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	r = aV
	bI = aQ
	aW = aR
O:
	dL = m.G1
	if dL != 0 {
		goto P
	}
	aX = base.B2i32(r == 0)
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	A = aX
	B = aW
S:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	ak = r
	a0 = A
	R = q
U:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	an = ak
W:
	eo = m.G1
	if eo == 0 {
		goto X
	}
	ao = a0
Y:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
	a6 = an
aa:
	et = m.G1
	if et == 0 {
		goto ab
	}
	ap = a6
	a7 = ao
	aq = R
ac:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	a8 = ap
ae:
	ex = m.G1
	if ex == 0 {
		goto af
	}
	T = a8
	bW = a7
	bX = aq
ag:
	ey = m.G1
	if ey == 0 {
		goto ah
	}
	ar = c
	as = bW
	at = bX
ai:
	ez = m.G1
	if as != 0 {
		goto aj
	}
	b0 = 1
ak:
	if b0 != 0 {
		goto al
	}
	a9 = T
am:
	eD = m.G1
	if eD == 0 {
		goto an
	}
	D = a9
	f = ar
	b2 = as
	au = at
ao:
	eE = m.G1
	if eE == 0 {
		goto ap
	}
	av = b2
	aw = B
aq:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 7) != 0 {
		goto ar
	}
	v = au
as:
	e9 = m.G1
	if e9 == 0 {
		goto at
	}
	w = av
	H = aw
	ay = s
au:
	fa = m.G1
	if fa == 0 {
		goto av
	}
	bb = ay
aw:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 8) != 0 {
		goto ax
	}
	bc = v
ay:
	fe = m.G1
	if fe == 0 {
		goto az
	}
aA:
	I = bc
	J = bb
e:
	ff = m.G1
	if ff == 0 {
		goto aB
	}
aC:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
	aJ = o
aE:
	f1 = m.G1
	if f1 == 0 {
		goto aF
	}
	bh = I
aG:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	f4 = m.G1
	if f4 == 0 {
		goto b
	}
	N = D
	t = f
	bi = w
	W = bh
	bj = H
	az = J
	Z = aJ
g:
	f5 = m.G1
	if f5 == 0 {
		goto aJ
	}
	aA = bi
	aB = bj
aK:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
	x = W
aM:
	gB = m.G1
	if gB == 0 {
		goto aN
	}
	O = aA
	aD = aB
	aE = az
aO:
	gC = m.G1
	if gC == 0 {
		goto aP
	}
aQ:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 12) != 0 {
		goto aR
	}
	bl = x
aS:
	gH = m.G1
	if gH == 0 {
		goto aT
	}
aU:
	X = bl
f:
	gI = m.G1
	if gI == 0 {
		goto aV
	}
	aF = N
aW:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 13) != 0 {
		goto aX
	}
	cE = aF
aY:
	he = m.G1
	if he == 0 {
		goto aZ
	}
b:
	hf = m.G1
	if hf == 0 {
		goto a0
	}
a1:
	m.StepsLeft = b
	return
p:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 36
	cK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+24))
	hp = *(*float64)(unsafe.Add(a, uint32(u)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aa = cL
	c = cR
	ab = cM
	bt = cN
	ac = cO
	s = cP
	bu = cQ
	o = hp
	goto q
a:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = n
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(y)+28)) = p
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 36
	m.StepsLeft = b
	return
r:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	d = cY
	goto s
t:
	c0 = m.G0
	bv = c0 - 16
	m.G0 = bv
	c1 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ad = base.B2i32(c1 == 0)
	z = bv
	goto u
v:
	bw = c2
	goto w
x:
	bx = bw
	goto y
z:
	m.StepsLeft = b - 1
	c4 = Fn8777(m, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = aa
		h = c
		i = ab
		j = ad
		k = ac
		l = s
		p = o
		n = 0
		goto a
	}
	G = c4
	goto A
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ae = base.B2i32(c7 == 0)
	goto C
D:
	by = c8
	goto E
F:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 1) != 0 {
		goto a2
	}
a3:
	db = m.G1
	if db == 0 {
		goto b
	}
	goto G
a2:
	m.StepsLeft = b - 1
	Fn3794(m, G, c)
	a = m.M
	b = m.StepsLeft
	bz = 1
	da = m.G1
	if da == bz {
		g = G
		h = c
		i = ab
		j = ae
		k = ac
		l = s
		p = o
		n = bz
		goto a
	}
	goto a3
H:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = base.B2i32(bA == 0)
	q = bA
	goto I
J:
	if aL != 0 {
		goto h
	}
	if q&3 != 0 {
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = de & 31
a4:
	aM = base.B2i32(21 < uint32(Q))
	if 21 < uint32(Q) {
		aO = Q
		aP = aM
		goto i
	}
	aN = int32(1) << (uint(Q) % 32) & 2130960
	if aN != 0 {
		r = G
		bI = aN
		aW = aM
		goto O
	}
	aO = aN
	aP = aM
i:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = G
	af = z + 8
	aQ = aO
	aR = aP
	goto K
h:
	bB = base.I32_rotl(q, int32(31))
	bC = base.B2i32(5 < uint32(bB))
	if bC == 0 {
		goto a5
	}
a6:
	Q = q&1 | 20
	goto a4
a5:
	bD = int32(1) << (uint(bB) % 32) & 43
	if bD != 0 {
		aO = bD
		aP = bC
		goto i
	}
	goto a6
L:
	dg = m.G1
	if dg == 2 {
		goto a7
	}
	ah = q
	aS = 43
	aT = 1
	aU = af
a8:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto a9
	}
	bE = 0
ba:
	if base.B2i32(dp == 0)|base.B2i32(bE == 0) != 0 {
		goto bb
	}
	bG = ah
bc:
	dz = m.G1
	if dz == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dJ = m.G1
	if dJ == 1 {
		g = af
		h = c
		i = aQ
		j = q
		k = aR
		l = s
		p = o
		n = 2
		goto a
	}
	aV = bH
	goto M
a7:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ag)))
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	do = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = dl
	aS = dm
	aT = dn
	aU = do
	goto a8
be:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aU
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	bH = 0
	goto j
a9:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bE = dw
	goto ba
bb:
	bF = 1
	m.StepsLeft = b - 1
	dx = Fn8649(m, ah, aS, aT, aU, bF)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bF {
		goto be
	}
	bG = dx
	goto bc
bd:
	bH = bG
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	goto b
P:
	aX = bI
	goto Q
R:
	if aX != 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = aW
	bM = dN & 31
bf:
	A = bM - 4
	B = bL
	goto S
k:
	bJ = base.I32_rotl(r, int32(31))
	aY = base.B2i32(5 < uint32(bJ))
	if aY == 0 {
		goto bg
	}
bh:
	bL = aY
	bM = r&1 | 20
	goto bf
bg:
	bK = int32(1) << (uint(bJ) % 32) & 43
	if bK != 0 {
		N = r
		t = c
		bi = bK
		W = q
		bj = aY
		az = s
		Z = o
		goto g
	}
	goto bh
T:
	switch A {
	case 0:
		D = r
		f = c
		b2 = A
		au = q
		goto ao
	default:
		N = r
		t = c
		bi = A
		W = q
		bj = B
		az = s
		Z = o
		goto g
	case 6:
		ap = r
		a7 = A
		aq = q
		goto ac
	case 11:
		T = r
		bW = A
		bX = q
		goto ag
	case 17:
	}
	aZ = c + 8
	dP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	aj = dP + r>>1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aj
	dQ = base.B2i32(0 <= aj+1073741824)
	if 0 <= aj+1073741824 {
		goto b
	}
	ak = aj
	a0 = dQ
	R = aZ
	goto U
V:
	a1 = 0
	dS = m.G1
	if dS == 2 {
		goto bi
	}
	S = ak
	bN = a1
	bO = a1
bj:
	d0 = m.G1
	if d0 == 2 {
		goto bk
	}
	bP = a1
bl:
	d7 = m.G1
	if d7 == 0 {
		goto bm
	}
	al = bN
	am = bO
bn:
	d9 = m.G1
	bR = 0
	if base.B2i32(d9 == bR)|base.B2i32(bP == bR) != 0 {
		goto bo
	}
	C = al
bp:
	ec = m.G1
	if ec == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	en = m.G1
	if en == 1 {
		g = ak
		h = c
		i = a0
		j = R
		k = B
		l = s
		p = o
		n = 3
		goto a
	}
	an = bV
	goto W
bi:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(a2)))
	dY = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	S = dX
	bN = dY
	bO = dZ
	goto bj
br:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = am
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bV = 0
	goto l
bk:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bP = d6
	goto bl
bm:
	bQ = S >> 31
	d8 = *(*int32)(unsafe.Add(a, _consts[15]))
	al = d8
	am = bQ ^ S - bQ
	goto bn
bo:
	a3 = 1
	m.StepsLeft = b - 1
	ea = Fn3252(m, al, a3, a3)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == a3 {
		goto br
	}
	C = ea
	goto bp
bq:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a4&16384 != 0 {
		goto bs
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = am
	bT = a4
	bU = 1
bt:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = bU
	if S < 0 {
		goto bu
	}
bv:
	bV = C
	goto l
bs:
	bS = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	bT = bS
	bU = am
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(C))) = bT & -8193
	goto bv
X:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = ep
	goto Y
Z:
	m.StepsLeft = b - 1
	er = Fn3309(m, an, ao)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = an
		h = c
		i = ao
		j = R
		k = B
		l = s
		p = o
		n = 4
		goto a
	}
	a6 = er
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	goto b
ad:
	m.StepsLeft = b - 1
	ev = Fn3309(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		g = ap
		h = c
		i = a7
		j = aq
		k = B
		l = s
		p = o
		n = 5
		goto a
	}
	a8 = ev
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	goto b
ah:
	bY = c + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ar = bY
	as = base.B2i32(bZ == 10)
	at = bZ
	goto ai
aj:
	b0 = ez
	goto ak
al:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 6) != 0 {
		goto bw
	}
	b1 = T
bx:
	a9 = b1
	goto am
bw:
	m.StepsLeft = b - 1
	eB = Fn6871(m, at, T)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		g = T
		h = ar
		i = as
		j = at
		k = B
		l = s
		p = o
		n = 6
		goto a
	}
	b1 = eB
	goto bx
an:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	goto b
ap:
	b3 = f + 8
	eF = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = 1
	av = b3
	aw = eF<<(uint(b4)%32) | b4
	goto aq
ar:
	eH = m.G1
	if eH == 2 {
		goto by
	}
	ax = aw
	ba = au
bz:
	eO = m.G1
	eP = m.G1
	if eP == 2 {
		goto bA
	}
	b6 = 0
bB:
	if base.B2i32(eO == 0)|base.B2i32(b6 == 0) != 0 {
		goto bC
	}
	b7 = ax
bD:
	eY = m.G1
	if eY == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e8 = m.G1
	if e8 == 1 {
		g = D
		h = f
		i = av
		j = au
		k = aw
		l = s
		p = o
		n = 7
		goto a
	}
	v = b9
	goto as
by:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(b5)))
	eN = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ax = eM
	ba = eN
	goto bz
bF:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = ba
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	b9 = 0
	goto m
bA:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	b6 = eV
	goto bB
bC:
	m.StepsLeft = b - 1
	eW = Fn5918(m, ax, ba)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bF
	}
	b7 = eW
	goto bD
bE:
	b9 = b7
	goto m
at:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = ca
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	cb = f + 4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	w = cc
	H = cb
	ay = base.B2i32(cc == ca)
	goto au
av:
	if ay != 0 {
		I = v
		J = ay
		goto e
	}
	cd = w & 3
	if cd != 0 {
		I = v
		J = cd
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = base.B2i32(ce&31 != 15)
	if ce&31 != 15 {
		I = v
		J = cf
		goto e
	}
	bb = cf
	goto aw
ax:
	m.StepsLeft = b - 1
	fc = Fn6871(m, w, v)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		g = D
		h = f
		i = w
		j = v
		k = H
		l = bb
		p = o
		n = 8
		goto a
	}
	bc = fc
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(H))) = 10
	goto aC
aD:
	cg = 0
	fh = m.G1
	if fh == 2 {
		goto bG
	}
	e = I
	ch = cg
	E = float64(0)
bH:
	fo = m.G1
	if fo == 2 {
		goto bI
	}
	K = cg
bJ:
	fv = m.G1
	if fv != 0 {
		goto bK
	}
	be = base.B2i32(e == 0)
bL:
	fw = m.G1
	if fw == 0 {
		goto bM
	}
	bf = be
bN:
	fy = m.G1
	ck = 0
	if base.B2i32(fy == ck)|base.B2i32(K == ck) != 0 {
		goto bO
	}
bP:
	fA = m.G1
	if fA == 0 {
		goto bQ
	}
	cl = bf
bR:
	fB = m.G1
	if fB == 0 {
		goto bS
	}
	L = cl
bT:
	fD = m.G1
	if fD == 0 {
		goto bU
	}
bV:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(K == 1) != 0 {
		goto bW
	}
	bp = E
bX:
	fG = m.G1
	if fG == 0 {
		goto bY
	}
	bq = bp
bZ:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(K == 2) != 0 {
		goto b0
	}
	br = bq
b1:
	fJ = m.G1
	if fJ == 0 {
		goto b2
	}
	bs = br
b3:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(K == 3) != 0 {
		goto b4
	}
b5:
	fM = m.G1
	if fM == 0 {
		goto b6
	}
	cF = bs
b7:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(K == 4) != 0 {
		goto b8
	}
	co = e
b9:
	fQ = m.G1
	if fQ == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f0 = m.G1
	if f0 == 1 {
		g = D
		h = f
		i = w
		j = I
		k = H
		l = J
		p = o
		n = 9
		goto a
	}
	aJ = P
	goto aE
bG:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 16
	fl = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)))
	fn = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hq = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	e = fm
	ch = fn
	E = hq
	goto bH
d:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = V
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = e
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = U
	*(*float64)(unsafe.Add(a, uint32(bg)+8)) = Y
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	P = float64(0)
	goto c
bI:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	K = fu
	goto bJ
bK:
	be = ch
	goto bL
bM:
	if be == 0 {
		goto cb
	}
cc:
	ci = 0
	cj = base.B2i32(e&1 == ci)
	if cj == ci {
		goto cd
	}
	bf = cj
	goto bN
cb:
	fx = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cl = fx
		goto bR
	}
	goto cc
cd:
	P = base.F64_convert_i32_s(e >> 1)
	goto c
bO:
	m.StepsLeft = b - 1
	Fn4036(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		U = bf
		Y = E
		V = 0
		goto d
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	L = fC&31 - 4
	goto bT
bU:
	switch L {
	case 0:
		goto ce
	case 1:
		bs = E
		goto b3
	default:
		cF = E
		goto b7
	case 6:
	case 11:
		bq = E
		goto bZ
	}
	goto bV
ce:
	hr = *(*float64)(unsafe.Add(a, uint32(e+12)))
	P = hr
	goto c
bW:
	m.StepsLeft = b - 1
	hs = Fn3300(m, e)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fF = m.G1
	if fF == cm {
		U = L
		Y = E
		V = cm
		goto d
	}
	bp = hs
	goto bX
bY:
	P = bp
	goto c
b0:
	m.StepsLeft = b - 1
	ht = Fn6115(m, e)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		U = L
		Y = bq
		V = 2
		goto d
	}
	br = ht
	goto b1
b2:
	P = br
	goto c
b4:
	m.StepsLeft = b - 1
	Fn4036(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		U = L
		Y = bs
		V = 3
		goto d
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	cn = 4
	m.StepsLeft = b - 1
	fO = Fn6094(m, e, cn, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		U = L
		Y = cF
		V = cn
		goto d
	}
	co = fO
	goto b9
ca:
	hu = *(*float64)(unsafe.Add(a, uint32(co+12)))
	P = hu
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(f+36))) = 1
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 0
	cp = f + 16
	*(*float64)(unsafe.Add(a, uint32(cp))) = aJ
	bh = cp
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3794(m, D, f)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		g = D
		h = f
		i = w
		j = bh
		k = H
		l = J
		p = aJ
		n = 10
		goto a
	}
	goto aI
aJ:
	cq = t + 8
	f6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = 1
	aA = cq
	aB = f6<<(uint(cr)%32) | cr
	goto aK
aL:
	f8 = m.G1
	if f8 == 2 {
		goto cf
	}
	aC = aB
	bk = W
cg:
	gf = m.G1
	gg = m.G1
	if gg == 2 {
		goto ch
	}
	ct = 0
ci:
	if base.B2i32(gf == 0)|base.B2i32(ct == 0) != 0 {
		goto cj
	}
	cu = aC
ck:
	gq = m.G1
	if gq == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gA = m.G1
	if gA == 1 {
		g = N
		h = t
		i = aA
		j = W
		k = aB
		l = az
		p = Z
		n = 11
		goto a
	}
	x = cw
	goto aM
cf:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(cs)))
	ge = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aC = gd
	bk = ge
	goto cg
cm:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aC
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = bk
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	cw = 0
	goto n
ch:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	ct = gm
	goto ci
cj:
	m.StepsLeft = b - 1
	gn = Fn5918(m, aC, bk)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto cm
	}
	cu = gn
	goto ck
cl:
	cw = cu
	goto n
aN:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = cx
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	cy = t + 4
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	O = cz
	aD = cy
	aE = base.B2i32(cz == cx)
	goto aO
aP:
	if aE != 0 {
		X = x
		goto f
	}
	if O&3 != 0 {
		X = x
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(O)))
	if gD&31 != 15 {
		X = x
		goto f
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	gF = Fn6871(m, O, x)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = N
		h = t
		i = O
		j = x
		k = aD
		l = aE
		p = Z
		n = 12
		goto a
	}
	bl = gF
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 10
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	aF = z + 12
	goto aW
aX:
	gK = m.G1
	if gK == 2 {
		goto cn
	}
	aH = X
	bm = 43
	bn = 1
	bo = aF
co:
	gT = m.G1
	gU = m.G1
	if gU == 2 {
		goto cp
	}
	cA = 0
cq:
	if base.B2i32(gT == 0)|base.B2i32(cA == 0) != 0 {
		goto cr
	}
	cC = aH
cs:
	g3 = m.G1
	if g3 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hd = m.G1
	if hd == 1 {
		g = aF
		h = t
		i = O
		j = X
		k = aD
		l = aE
		p = Z
		n = 13
		goto a
	}
	cE = cD
	goto aY
cn:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(aG)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = gP
	bm = gQ
	bn = gR
	bo = gS
	goto co
cu:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bo
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 16
	cD = 0
	goto o
cp:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cA = g0
	goto cq
cr:
	cB = 1
	m.StepsLeft = b - 1
	g1 = Fn8649(m, aH, bm, bn, bo, cB)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == cB {
		goto cu
	}
	cC = g1
	goto cs
ct:
	cD = cC
	goto o
aZ:
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	goto b
a0:
	m.G0 = z + 16
	goto a1
}
func Fn3963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dk, dl, dm, dn, do, c, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, aw, g, bK, ax, D, bL, E, F int32
	var bM, G, a0, H, I, J, K, L, N, dG, dH, dI, dJ, dK, dL, dM int32
	var i, dN, bN, bO, a1, Q, ay, dO, bP, dP, dQ, e, dR, bQ, a2, R int32
	var h, dS, bR, dT, dU, az, dV, a3, dW, dX, dY, dZ, d0, aA, d1, d2 int32
	var d3, d4, a4, aB, bS, bT, d5, d6, d7, d8, d9, ea, eb, bU, ec, ed int32
	var a5, bV, a6, a7, ee, bW, bX, ef, eg, bY, eh, ei, ej, ek, el, em int32
	var en, aC, eo, ep, eq, bZ, b0, er, a8, es, et, aj, b1, eu, a9, ev int32
	var ew, ex, ey, ez, aD, eA, eB, eC, eD, ba, aE, b2, b3, eE, eF, eG int32
	var eH, eI, eJ, eK, b4, eL, eM, bb, b5, bc, bd, eN, b6, b7, eO, eP int32
	var b8, eQ, eR, eS, eT, eU, eV, eW, aF, eX, eY, eZ, b9, e0, aG, e1 int32
	var ca, be, e2, cb, cc, e3, e4, e5, e6, e7, aH, e8, e9, fa, fb, bf int32
	var bg, bh, bi, fc, fd, fe, ff, fg, fh, fi, fj, cd, ce, fk, fl, ak int32
	var fm, fn, fo, fp, fq, fr, fs, aI, ft, fu, fv, cf, fw, al, fx, bj int32
	var fy, am, aJ, fz, aK, fA, fB, fC, fD, fE, ac, fF, fG, fH, fI, fJ int32
	var fK, bk, aL, bl, an, bm, cg, fL, fM, fN, fO, fP, fQ, fR, bn, fS int32
	var fT, W, bo, aM, bp, ao, fU, ch, bq, fV, ci, cj, fW, fX, br, fY int32
	var ck, bs, bt, fZ, f0, cl, f1, cm, f2, cn, co, cp, cq, f3, f4, f5 int32
	var f6, f7, f8, ad, f9, ga, gb, cr, gc, cs, gd, ge, aN, ae, af, ap int32
	var gf, ct, gg, gh, gi, gj, gk, gl, gm, S, gn, gp, gq, gr, gs, gt int32
	var gu, cu, gv, cv, gw, gx, gy, cw, gz, gA, cx, cy, gB, gC, gD, gE int32
	var gF, gG, cz, gH, gI, gJ, gK, gL, cA, gM, aq, gN, gO, cB, cC, cD int32
	var j, k, bu, gP, cE, cF, cG, cH, cI, cJ, C, cK, T, X, Y, Z int32
	var cL, ar, cM, O, ag, aO, as, gQ, at, aP, gR, gS, cN, gT, bv, gU int32
	var gV, bw, gW, gX, gY, U, aQ, V, P, gZ, g0, g1, g2, g3, g4, cO int32
	var g5, g6, aR, bx, g7, g8, g9, ha, hb, hc, hd, he, cP, hf, hg, cQ int32
	var hh, hi, hj, hk, hl, hm, hn, cR, ho, hp, hq, cS, hr, aa, hs, aS int32
	var ht, cT, hu, hv, hw, hx, hy, by, hz, hA, hB, aT, aU, cU, hC, hD int32
	var hE, hF, hG, hH, hI, cV, hJ, aV, hK, hL, hM, cW, hN, hO, cX, cY int32
	var hP, hQ, hR, hS, hT, hU, hV, bz, hW, hX, hY, bA, hZ, ab, h0, aW int32
	var h1, bB, bC, h2, h3, au, h4, h5, cZ, bD, h6, h7, h8, c0, h9, bE int32
	var av, aX, bF, bG, bH, ia, c1, ib, ic, aY, id, ie, bI, c2, ig, c3 int32
	var c4, c5, c6, c7, ah, ai, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, ih, bJ, ii, ij, ik, il, dj, im, aZ, in, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, io, ip, iq, ir, is int32
	var it, d, iu, iv, iw int32
	f = 0
	dk = m.G1
	if dk == 2 {
		goto r
	}
	aw = l0
	g = l1
	bK = l2
	ax = l3
	D = f
	bL = f
	E = f
	F = f
	bM = f
	G = f
	a0 = f
	H = f
	I = f
	J = f
	K = f
	L = f
	N = f
s:
	dG = m.G1
	if dG == 2 {
		goto t
	}
	i = f
u:
	dN = m.G1
	if dN == 0 {
		goto v
	}
	a1 = bK
	Q = bL
	ay = bM
w:
	dO = m.G1
	bP = 0
	if base.B2i32(dO == bP)|base.B2i32(i == bP) != 0 {
		goto x
	}
	e = a1
y:
	dR = m.G1
	if dR == 0 {
		goto z
	}
	a2 = aw
	R = ax
	h = a0
A:
	dS = m.G1
	if dS == 0 {
		goto B
	}
	az = a2
C:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	a8 = az
E:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto F
	}
	aj = base.B2i32(a8 == 0)
G:
	if aj != 0 {
		goto H
	}
	b1 = 1
I:
	if b1 == 0 {
		aN = aj
		ae = g
		af = e
		ap = R
		goto e
	}
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	aG = aj
K:
	e1 = m.G1
	if e1 == 0 {
		goto L
	}
	be = aG
M:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	al = R
O:
	fx = m.G1
	if fx == 0 {
		goto P
	}
	am = be
	aJ = g
Q:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	cs = e
S:
	gd = m.G1
	if gd == 0 {
		goto T
	}
	aN = am
	ae = aJ
	af = cs
	ap = al
e:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	aq = aN
V:
	gN = m.G1
	if gN == 0 {
		goto W
	}
	cB = af
	cC = ap
X:
	cD = aq
	j = ae
	k = cB
	bu = cC
Y:
	gP = m.G1
	if gP == 0 {
		goto Z
	}
	cI = cD
	cJ = bu
	C = E
	cK = F
	T = H
	X = K
	Y = L
	Z = N
aa:
	cL = cI
	ar = cJ
	cM = D
	O = cK
	ag = G
	aO = I
	as = J
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = m.G1
	if gQ == 0 {
		goto ac
	}
	U = cL
	aQ = ar
	V = cM
	P = aO
ad:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
	aa = as
af:
	hs = m.G1
	if hs != 0 {
		goto ag
	}
	aS = Q + 4
ah:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(i == 7) != 0 {
		goto ai
	}
	ab = aS
aj:
	h0 = m.G1
	if h0 == 0 {
		goto ak
	}
	aW = ag
al:
	h1 = m.G1
	if h1 == 0 {
		goto am
	}
	bC = aW
an:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
ap:
	au = bC
f:
	h4 = m.G1
	if h4 == 0 {
		goto aq
	}
	bD = ab
ar:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(i == 9) != 0 {
		goto as
	}
	c0 = bD
at:
	h9 = m.G1
	if h9 == 0 {
		goto au
	}
	bE = U
	av = c0
	aX = V
	bF = au
	bG = P
	bH = aa
g:
	ia = m.G1
	if ia == 0 {
		goto av
	}
	c3 = bE
	c4 = k
	c5 = aX
	c6 = C
aw:
	c7 = c3
	ah = j
	ai = c4
	c8 = av
	c9 = c5
	da = c6
	db = O
	dc = bF
	dd = T
	de = bG
	df = bH
	dg = X
	dh = Y
	di = Z
ax:
	ih = m.G1
	if ih == 0 {
		goto ay
	}
	bJ = c7
az:
	ii = m.G1
	if ii == 0 {
		goto aA
	}
aB:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(i == 10) != 0 {
		goto aC
	}
b:
	il = m.G1
	if il == 0 {
		goto aD
	}
aE:
	aZ = ah
c:
	in = m.G1
	if in == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 68
	do = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	du = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = dp
	g = dF
	bK = dq
	ax = dr
	D = ds
	bL = dt
	E = du
	F = dv
	bM = dw
	G = dx
	a0 = dy
	H = dz
	I = dA
	J = dE
	K = dB
	L = dC
	N = dD
	goto s
a:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = B
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = x
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 68
	m.StepsLeft = b
	return 0
t:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	i = dM
	goto u
v:
	bN = m.G0
	bO = bN - 16
	m.G0 = bO
	a1 = bN
	Q = bO
	ay = ax + 1
	goto w
x:
	m.StepsLeft = b - 1
	dP = Fn3962(m, aw, g)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		l = aw
		n = g
		o = a1
		p = ax
		q = D
		r = E
		s = F
		t = G
		u = a0
		v = H
		w = I
		x = J
		y = K
		z = L
		A = N
		B = 0
		goto a
	}
	e = dP
	goto y
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a2 = base.B2i32(e == 0)
	R = bQ
	h = bQ & 1
	goto A
B:
	if a2 != 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = base.B2i32(bR&31 == 7)
	if bR&31 == 7 {
		cD = dT
		j = g
		k = e
		bu = R
		goto Y
	}
h:
	dU = *(*int32)(unsafe.Add(a, _consts[45]))
	az = dU
	goto C
D:
	a3 = 0
	dW = m.G1
	if dW == 2 {
		goto aG
	}
	a4 = e
	aB = az
	bS = a3
	bT = a3
aH:
	d5 = m.G1
	if d5 == 2 {
		goto aI
	}
	bU = a3
aJ:
	ec = m.G1
	if ec == 0 {
		goto aK
	}
	a6 = bS
	a7 = bT
aL:
	ee = m.G1
	bW = 0
	if base.B2i32(ee == bW)|base.B2i32(bU == bW) != 0 {
		goto aM
	}
	bY = aB
aN:
	eh = m.G1
	if eh == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b0 = 1
	er = m.G1
	if er == b0 {
		l = az
		n = g
		o = e
		p = R
		q = D
		r = E
		s = F
		t = G
		u = h
		v = H
		w = I
		x = J
		y = K
		z = L
		A = N
		B = b0
		goto a
	}
	a8 = bZ
	goto E
aG:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	a4 = d1
	aB = d2
	bS = d4
	bT = d3
	goto aH
aP:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bX
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = a4
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a6
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	bZ = 0
	goto i
aI:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bU = eb
	goto aJ
aK:
	ed = m.G0
	a5 = ed - 16
	m.G0 = a5
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bV
	a6 = bV
	a7 = a5
	goto aL
aM:
	bX = 0
	m.StepsLeft = b - 1
	ef = Fn8635(m, a6, a4, aB, bX)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aP
	}
	bY = ef
	goto aN
aO:
	m.G0 = a7 + 16
	bZ = bY
	goto i
F:
	aj = a8
	goto G
H:
	b1 = es
	goto I
J:
	a9 = 0
	ev = m.G1
	if ev == 2 {
		goto aQ
	}
	ba = e
	aE = 3169
	b2 = a9
	b3 = a9
aR:
	eE = m.G1
	if eE == 2 {
		goto aS
	}
	b4 = a9
aT:
	eL = m.G1
	if eL == 0 {
		goto aU
	}
	bc = b2
	bd = b3
aV:
	eN = m.G1
	b6 = 0
	if base.B2i32(eN == b6)|base.B2i32(b4 == b6) != 0 {
		goto aW
	}
	b8 = aE
aX:
	eQ = m.G1
	if eQ == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e0 = m.G1
	if e0 == 1 {
		l = aj
		n = g
		o = e
		p = R
		q = D
		r = E
		s = F
		t = G
		u = h
		v = H
		w = I
		x = J
		y = K
		z = L
		A = N
		B = 2
		goto a
	}
	aG = b9
	goto K
aQ:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 16
	ez = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(aD)))
	eB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	ba = eA
	aE = eB
	b2 = eD
	b3 = eC
	goto aR
aZ:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = b7
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bc
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	b9 = 0
	goto j
aS:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	b4 = eK
	goto aT
aU:
	eM = m.G0
	bb = eM - 16
	m.G0 = bb
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b5
	bc = b5
	bd = bb
	goto aV
aW:
	b7 = 0
	m.StepsLeft = b - 1
	eO = Fn8635(m, bc, ba, aE, b7)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto aZ
	}
	b8 = eO
	goto aX
aY:
	m.G0 = bd + 16
	b9 = b8
	goto j
L:
	ca = base.B2i32(aG == 0)
	if aG == 0 {
		aN = ca
		ae = g
		af = e
		ap = R
		goto e
	}
	be = ca
	goto M
N:
	cb = 2
	cc = 0
	e3 = m.G1
	if e3 == cb {
		goto a0
	}
	bf = g
	bg = cb
	bh = ay
	bi = cc
a1:
	fc = m.G1
	fd = m.G1
	if fd == 2 {
		goto a2
	}
	cd = cc
a3:
	if base.B2i32(fc == 0)|base.B2i32(cd == 0) != 0 {
		goto a4
	}
	ak = bi
a5:
	fm = m.G1
	if fm == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fw = m.G1
	if fw == 1 {
		l = be
		n = g
		o = e
		p = R
		q = D
		r = E
		s = F
		t = G
		u = h
		v = H
		w = I
		x = J
		y = K
		z = L
		A = N
		B = 3
		goto a
	}
	al = cf
	goto O
a0:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 16
	e7 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	bf = e8
	bg = e9
	bh = fa
	bi = fb
	goto a1
a7:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = ce
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bf
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bi
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	cf = 0
	goto k
a2:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cd = fj
	goto a3
a4:
	ce = 0
	m.StepsLeft = b - 1
	fk = Fn4463(m, ce, 20506, 16)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto a7
	}
	ak = fk
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = bh
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = bf
	cf = ak
	goto k
P:
	bj = g + 12
	fy = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = fy & -2
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = al
	am = bj
	aJ = 0
	goto Q
R:
	aK = 0
	fA = m.G1
	if fA == 2 {
		goto a8
	}
	bk = e
	aL = 3169
	bl = aK
	an = 2190
	bm = al
	cg = aK
a9:
	fL = m.G1
	if fL == 2 {
		goto ba
	}
	bn = aK
bb:
	fS = m.G1
	if fS == 0 {
		goto bc
	}
	aM = bk
	bp = bl
	ao = cg
bd:
	fU = m.G1
	if aM != 0 {
		goto be
	}
	ch = 1
bf:
	bq = 0
	fV = m.G1
	if base.B2i32(fV == bq)|base.B2i32(bn == bq) != 0 {
		goto bg
	}
	ci = bq
bh:
	if ci != 0 {
		goto bi
	}
	br = bp
bj:
	fY = m.G1
	if fY == 0 {
		goto bk
	}
	bs = aM
	bt = aL
bl:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(bn == 1) != 0 {
		goto bm
	}
	cm = an
bn:
	f2 = m.G1
	if f2 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gc = m.G1
	if gc == 1 {
		l = am
		n = aJ
		o = e
		p = al
		q = D
		r = E
		s = F
		t = G
		u = h
		v = H
		w = I
		x = J
		y = K
		z = L
		A = N
		B = 4
		goto a
	}
	cs = cr
	goto S
a8:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 24
	fE = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(ac)))
	fG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	bk = fF
	aL = fG
	bl = fH
	an = fI
	bm = fJ
	cg = fK
	goto a9
m:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cq
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cn
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = ao
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 24
	cr = 0
	goto l
ba:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	bn = fR
	goto bb
bc:
	fT = m.G0
	W = fT - 32
	m.G0 = W
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bk
	aM = base.B2i32(an == bo)
	bp = bo
	ao = W
	goto bd
be:
	ch = fU
	goto bf
bg:
	ci = ch
	goto bh
bi:
	cj = 0
	m.StepsLeft = b - 1
	fW = Fn6413(m, an, bm, cj, -1)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		cn = aM
		co = aL
		cp = bp
		cq = cj
		goto m
	}
	br = fW
	goto bj
bk:
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = ck
	bs = ao + 8
	bt = ck
	goto bl
bm:
	m.StepsLeft = b - 1
	f0 = Fn8784(m, 4743, bs, br, bt)
	a = m.M
	b = m.StepsLeft
	cl = 1
	f1 = m.G1
	if f1 == cl {
		cn = bs
		co = bt
		cp = br
		cq = cl
		goto m
	}
	cm = f0
	goto bn
bo:
	m.G0 = ao + 32
	cr = cm
	goto l
T:
	if h != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 12
	aZ = aJ
	goto c
bp:
	ge = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ge | 1
	goto bq
U:
	ct = 0
	gg = m.G1
	if gg == 2 {
		goto br
	}
	S = af
bs:
	gn = m.G1
	if gn == 2 {
		goto bt
	}
	cu = ct
bu:
	gv = m.G1
	if gv != 0 {
		goto bv
	}
	cv = base.B2i32(S == 0)
bw:
	gw = m.G1
	if gw == 0 {
		goto bx
	}
by:
	gy = m.G1
	cw = 0
	if base.B2i32(gy == cw)|base.B2i32(cu == cw) != 0 {
		goto bz
	}
	cx = S
bA:
	cy = cx
bB:
	gB = m.G1
	if gB == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gM = m.G1
	if gM == 1 {
		l = aN
		n = ae
		o = af
		p = ap
		q = D
		r = E
		s = F
		t = G
		u = h
		v = H
		w = I
		x = J
		y = K
		z = L
		A = N
		B = 5
		goto a
	}
	aq = cA
	goto V
br:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	S = gm
	goto bs
bD:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cz = 4
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + cz
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = S
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + cz
	cA = 0
	goto n
bt:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cu = gu
	goto bu
bv:
	cv = ct
	goto bw
bx:
	if cv != 0 {
		goto o
	}
	if S&3 != 0 {
		goto o
	}
	gx = *(*int32)(unsafe.Add(a, uint32(S)))
	if gx&31 == 7 {
		cy = S
		goto bB
	}
o:
	goto by
bz:
	m.StepsLeft = b - 1
	gz = Fn6096(m, S, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bD
	}
	cx = gz
	goto bA
bC:
	cA = cy
	goto n
W:
	if aq == 2 {
		c7 = aq
		ah = ae
		ai = af
		c8 = ap
		c9 = D
		da = E
		db = F
		dc = G
		dd = H
		de = I
		df = J
		dg = K
		dh = L
		di = N
		goto ax
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	cB = aq
	cC = gO
	goto X
Z:
	cE = 12
	cF = j + cE
	cG = bu & -2
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	cH = 0
	cI = cG
	cJ = cH
	C = k + cE
	cK = cH
	T = cF
	X = k + 20
	Y = j + 4
	Z = j + 8
	goto aa
ac:
	at = ar + 1
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if aP&8192 == 0 {
		goto bE
	}
	if uint32(int32(uint32(aP)>>15)&127) <= uint32(at) {
		bE = at
		av = ar
		aX = aP
		bF = ag
		bG = aO
		bH = as
		goto g
	}
	cN = C
bF:
	gT = *(*int32)(unsafe.Add(a, uint32(cN+O)))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = gT
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	if gU&32 != 0 {
		goto bG
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bv+20)))
	bw = gV
bH:
	gW = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	gX = *(*int32)(unsafe.Add(a, uint32(bw)))
	gY = *(*int32)(unsafe.Add(a, _consts[46]))
	U = at
	aQ = gY
	V = gW
	P = gX
	goto ad
bE:
	gR = *(*int32)(unsafe.Add(a, uint32(C)))
	if gR <= at {
		bE = at
		av = ar
		aX = aP
		bF = ag
		bG = aO
		bH = as
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(X)))
	cN = gS
	goto bF
bG:
	bw = bv + 12
	goto bH
ae:
	g0 = m.G1
	if g0 == 2 {
		goto bI
	}
	aR = P
	bx = aQ
bJ:
	g7 = m.G1
	g8 = m.G1
	if g8 == 2 {
		goto bK
	}
	cP = 0
bL:
	if base.B2i32(g7 == 0)|base.B2i32(cP == 0) != 0 {
		goto bM
	}
	cQ = aR
bN:
	hh = m.G1
	if hh == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hr = m.G1
	if hr == 1 {
		l = U
		n = j
		o = k
		p = aQ
		q = V
		r = C
		s = O
		t = ag
		u = h
		v = T
		w = P
		x = as
		y = X
		z = Y
		A = Z
		B = 6
		goto a
	}
	aa = cS
	goto af
bI:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aR = g5
	bx = g6
	goto bJ
bP:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aR
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = bx
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 8
	cS = 0
	goto p
bK:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	cP = he
	goto bL
bM:
	m.StepsLeft = b - 1
	hf = Fn8485(m, aR, bx, 2)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto bP
	}
	cQ = hf
	goto bN
bO:
	cS = cQ
	goto p
ag:
	aS = aQ
	goto ah
ai:
	cT = 0
	hu = m.G1
	if hu == 2 {
		goto bQ
	}
	aT = 1
	aU = aS
	cU = cT
bR:
	hC = m.G1
	if hC == 2 {
		goto bS
	}
	cV = cT
bT:
	hJ = m.G1
	if hJ != 0 {
		goto bU
	}
	aV = 2
bV:
	hK = m.G1
	if hK == 0 {
		goto bW
	}
bX:
	hM = m.G1
	cW = 0
	if base.B2i32(hM == cW)|base.B2i32(cV == cW) != 0 {
		goto bY
	}
	cX = aV
bZ:
	cY = cX
b0:
	hP = m.G1
	if hP == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hZ = m.G1
	if hZ == 1 {
		l = U
		n = j
		o = k
		p = aS
		q = V
		r = C
		s = O
		t = ag
		u = h
		v = T
		w = P
		x = aa
		y = X
		z = Y
		A = Z
		B = 7
		goto a
	}
	ab = bA
	goto aj
bQ:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(by)))
	hA = *(*int32)(unsafe.Add(a, uint32(by)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aT = hz
	aU = hA
	cU = hB
	goto bR
b2:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = 0
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aT
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aV
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 12
	bA = 0
	goto d
bS:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	cV = hI
	goto bT
bU:
	aV = cU
	goto bV
bW:
	switch aT {
	case 0:
		cY = aV
		goto b0
	case 1:
		goto b3
	default:
	}
	goto bX
b3:
	hL = *(*int32)(unsafe.Add(a, uint32(aU)))
	bA = hL
	goto d
bY:
	m.StepsLeft = b - 1
	hN = Fn3068(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		goto b2
	}
	cX = hN
	goto bZ
b1:
	bA = cY
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	aW = base.B2i32(ab == 0)
	goto al
am:
	if aW != 0 {
		au = aW
		goto f
	}
	bB = ab & 3
	if bB != 0 {
		au = bB
		goto f
	}
	bC = bB
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4467(m, j, ab)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		l = U
		n = j
		o = k
		p = ab
		q = V
		r = C
		s = O
		t = bC
		u = h
		v = T
		w = P
		x = aa
		y = X
		z = Y
		A = Z
		B = 8
		goto a
	}
	goto ap
aq:
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	cZ = h5 & -3
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ
	bD = cZ
	goto ar
as:
	m.StepsLeft = b - 1
	h7 = Fn3960(m, j, P, V, aa, ay)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		l = U
		n = j
		o = k
		p = bD
		q = V
		r = C
		s = O
		t = au
		u = h
		v = T
		w = P
		x = aa
		y = X
		z = Y
		A = Z
		B = 9
		goto a
	}
	c0 = h7
	goto at
au:
	cL = U
	ar = U
	cM = V
	O = O + 4
	ag = au
	aO = P
	as = aa
	goto ab
av:
	if h != 0 {
		goto b4
	}
	aY = aX
b5:
	if aY&8192 == 0 {
		goto b6
	}
	if uint32(av) < uint32(int32(uint32(aY)>>15)&127) {
		bI = C
		goto q
	}
	aZ = 0
	goto c
b4:
	c1 = j + 12
	ib = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ib | 1
	ic = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = ic
	goto b5
q:
	c2 = bI + O
	ig = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = c2
	c4 = ig
	c5 = aY
	c6 = bI
	goto aw
b7:
	ie = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bI = ie
	goto q
b6:
	id = *(*int32)(unsafe.Add(a, uint32(C)))
	if av < id {
		goto b7
	}
	aZ = 0
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = ai
	bJ = base.B2i32(ai == 0)
	goto az
aA:
	if bJ != 0 {
		goto b
	}
	if ai&3 != 0 {
		goto b
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4467(m, ah, ai)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		l = bJ
		n = ah
		o = ai
		p = c8
		q = c9
		r = da
		s = db
		t = dc
		u = h
		v = dd
		w = de
		x = df
		y = dg
		z = dh
		A = di
		B = 10
		goto a
	}
	goto b
aD:
	dj = ah + 12
	im = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = im & -3
	goto aE
aF:
	m.G0 = Q + 16
	m.StepsLeft = b
	return aZ
}
func Fn4666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, dS, dT, dU, dV, dW, u, dX, dY, dZ, d0, d1, d2, d, K, b int32
	var bF, bG, l, d3, d4, d5, d6, d7, d8, d9, n, ea, eb, bH, e, aa int32
	var ec, bI, ed, ab, ee, bJ, ef, eg, F, eh, G, ei, bK, ej, aS, L int32
	var ek, ac, el, N, em, en, eo, ep, eq, ad, er, es, et, eu, ae, bL int32
	var bM, bN, ev, ew, ex, ey, ez, eA, eB, bO, eC, eD, aT, bP, bQ, bR int32
	var bS, bT, eE, af, eF, bU, ag, bV, ah, eG, bW, eH, bX, bY, bZ, b0 int32
	var b1, eI, aU, aV, eJ, b2, eK, eL, eM, eN, eO, eP, eQ, eR, ai, eS int32
	var eT, eU, b3, eV, eW, eX, b4, aj, eY, eZ, b5, b6, e0, aW, e1, aX int32
	var ak, e2, b7, e3, al, e4, O, e5, e6, e7, e8, e9, am, fa, fb, fc int32
	var fd, an, b8, b9, ca, fe, ff, fg, fh, fi, fj, fk, cb, fl, fm, aY int32
	var cc, cd, ce, cf, cg, fn, ao, fo, ch, ap, ci, aq, fp, cj, fq, ck int32
	var cl, cm, cn, co, fr, aZ, a0, fs, cp, ft, fu, fv, fw, fx, fy, fz int32
	var fA, ar, fB, fC, fD, fE, fF, fG, as, at, a1, fH, cq, cr, cs, o int32
	var p, q, fI, fJ, fK, fL, a2, ct, cu, cv, P, r, s, fM, fN, cw int32
	var cx, cy, fO, cz, fP, cA, a3, cB, cC, au, H, I, fQ, av, fR, fS int32
	var a4, fT, cD, fU, cE, aw, ax, ay, fV, fW, cF, a5, a6, fX, a7, fY int32
	var fZ, az, a8, cG, cH, cI, cJ, f0, a9, f1, cK, cL, cM, cN, f2, ba int32
	var cO, f3, cP, f4, bb, cQ, cR, k, f5, bc, cS, f6, aA, bd, f7, cT int32
	var f8, be, Q, f9, aB, ga, R, gb, gc, gd, ge, gf, aC, gg, gh, gi int32
	var gj, aD, cU, cV, cW, gk, gl, gm, gn, gp, gq, gr, cX, gs, gt, bf int32
	var cY, cZ, c0, c1, c2, gu, aE, gv, c3, aF, c4, aG, gw, c5, gx, c6 int32
	var c7, c8, c9, da, gy, bg, bh, gz, db, gA, gB, gC, gD, gE, gF, gG int32
	var gH, aH, gI, gJ, gK, gL, gM, gN, dc, bi, gO, gP, bj, gQ, dd, de int32
	var df, gR, v, t, gS, gT, gU, gV, dg, dh, bk, gW, aI, bl, di, dj int32
	var dk, dl, gX, bm, gY, dm, dn, do, dp, gZ, bn, dq, g0, dr, g1, bo int32
	var ds, dt, i, j, g, h, g2, du, aJ, S, g3, aK, g4, g5, g6, g7 int32
	var dv, dw, dx, bp, dy, g8, T, U, g9, dz, ha, bq, br, bs, hb, aL int32
	var hc, hd, he, hf, hg, aM, hh, hi, hj, hk, V, dA, dB, dC, hl, hm int32
	var hn, ho, hp, hq, hr, dD, hs, ht, W, bt, hu, hv, dE, hw, f, bu int32
	var bv, hx, aN, bw, hy, dF, hz, hA, bx, by, hB, dG, dH, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, aO, hL, hM, hN, hO, bz, aP, bA, bB, bC int32
	var hP, dI, dJ, dK, dL, dM, hQ, hR, hS, w, x, y, z, A, B, hT int32
	var hU, hV, hW, hX, hY, C, hZ, h0, h1 int32
	var h2, X, h3, bD, D, dN, aQ, h4, J, h5, aR, dO, dP, Y, dQ, bE int64
	var dR, E int64
	Z = 0
	dS = m.G1
	if dS == 2 {
		goto A
	}
	d = l0
	K = l1
	b = l2
	bF = Z
	bG = Z
	l = Z
	X = 0
B:
	d3 = m.G1
	if d3 == 2 {
		goto C
	}
	n = Z
D:
	ea = m.G1
	if ea == 0 {
		goto E
	}
	e = bF
	aa = bG
F:
	ec = m.G1
	if ec == 0 {
		goto G
	}
	ab = aa
H:
	ee = m.G1
	bJ = 0
	if base.B2i32(ee == bJ)|base.B2i32(n == bJ) != 0 {
		goto I
	}
	bD = X
J:
	eg = m.G1
	if eg == 0 {
		goto K
	}
L:
	F = ab
	D = bD
f:
	eh = m.G1
	if eh != 0 {
		goto M
	}
	G = K - 3
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	aS = G
	L = F
P:
	ek = m.G1
	if ek == 0 {
		goto Q
	}
	ac = aS
R:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 1) != 0 {
		goto S
	}
T:
	eW = m.G1
	if eW == 0 {
		goto U
	}
	b4 = ac
V:
	aj = b4
W:
	eY = m.G1
	if eY == 0 {
		goto X
	}
	b5 = aj
	b6 = L
Y:
	e0 = m.G1
	if e0 == 0 {
		goto Z
	}
	aX = b5
	ak = b6
aa:
	e2 = m.G1
	if e2 == 0 {
		goto ab
	}
	al = aX
ac:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(n == 2) != 0 {
		goto ad
	}
ae:
	fF = m.G1
	if fF == 0 {
		goto af
	}
	cq = al
	cr = ak
	cs = l
ag:
	o = cq
	p = cr
	q = cs
g:
	fI = m.G1
	if fI == 0 {
		goto ah
	}
	cv = o
ai:
	P = cv
	r = p
	s = q
c:
	fM = m.G1
	if fM == 0 {
		goto aj
	}
	cC = P
ak:
	au = cC
	H = r
	I = s
e:
	fQ = m.G1
	if fQ == 0 {
		goto al
	}
	aw = au
	ax = H
	ay = I
h:
	fV = m.G1
	if fV == 0 {
		goto am
	}
	cF = aw
	a5 = ax
	a6 = ay
an:
	fX = m.G1
	if fX == 0 {
		goto ao
	}
	cQ = cF
	cR = a5
	k = a6
ap:
	f5 = m.G1
	if f5 == 0 {
		goto aq
	}
	aA = cQ
	bd = cR
ar:
	f7 = m.G1
	if f7 == 0 {
		goto as
	}
	be = aA
	Q = bd
at:
	f9 = m.G1
	if f9 == 0 {
		goto au
	}
	aB = be
av:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(n == 3) != 0 {
		goto aw
	}
ax:
	gM = m.G1
	if gM == 0 {
		goto ay
	}
	dc = aB
az:
	bi = dc
aA:
	gO = m.G1
	if gO == 0 {
		goto aB
	}
	de = bi
	df = Q
aC:
	gR = m.G1
	if gR == 0 {
		goto aD
	}
	ds = de
	dt = df
aE:
	i = ds
	j = b
	g = dt
	h = k
a:
	g2 = m.G1
	if g2 == 0 {
		goto aF
	}
	aJ = i
	S = j
	aQ = D
aG:
	g3 = m.G1
	if g3 == 0 {
		goto aH
	}
	aK = aJ
aI:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(n == 4) != 0 {
		goto aJ
	}
	J = aQ
aK:
	g6 = m.G1
	if g6 == 0 {
		goto aL
	}
	dw = aK
	dx = S
	dP = J
aM:
	bp = dw
	dy = dx
	Y = dP
aN:
	g8 = m.G1
	if g8 == 0 {
		goto aO
	}
	bq = d
	br = bp
	bs = dy
aP:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(n == 5) != 0 {
		goto aQ
	}
aR:
	bz = bq
	aP = br
	bA = bs
	bB = g
	bC = h
	bE = Y
i:
	hP = m.G1
	if hP == 0 {
		goto aS
	}
	dI = bz
	dJ = aP
	dK = bA
	dL = bB
	dM = bC
	dR = bE
aT:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(n == 6) != 0 {
		goto aU
	}
aV:
	hS = m.G1
	if hS == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 32
	dW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	h2 = *(*int64)(unsafe.Add(a, uint32(u)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	d = dX
	K = dY
	b = dZ
	bF = d0
	bG = d1
	l = d2
	X = h2
	goto B
b:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = B
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = w
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(C)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = A
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 32
	m.StepsLeft = c
	return 0
C:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	n = d9
	goto D
E:
	eb = m.G0
	bH = eb - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = bH
	aa = base.B2i32(K == 3)
	goto F
G:
	if aa != 0 {
		F = aa
		D = X
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+560)))
	ed = base.B2i32(bI == 0)
	if bI == 0 {
		F = ed
		D = X
		goto f
	}
	ab = d + 672
	goto H
I:
	m.StepsLeft = c - 1
	h3 = Fn8053(m)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		w = d
		x = K
		y = b
		z = ab
		A = l
		E = X
		B = 0
		goto b
	}
	bD = h3
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(ab))) = bD
	goto L
M:
	G = K
	goto N
O:
	switch G {
	case 0:
		cF = G
		a5 = F
		a6 = l
		goto an
	case 1:
	case 2:
		b5 = G
		b6 = F
		goto Y
	default:
		cQ = G
		cR = F
		k = l
		goto ap
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bK
	ej = *(*int32)(unsafe.Add(a, _consts[47]))
	aS = bK
	L = ej
	goto P
Q:
	if L != 0 {
		aj = aS
		goto W
	}
	ac = e + 12
	goto R
S:
	N = 0
	em = m.G1
	if em == 2 {
		goto aX
	}
	ae = ac
	bL = N
	bM = N
	bN = N
aY:
	ev = m.G1
	if ev == 2 {
		goto aZ
	}
	bO = N
a0:
	eC = m.G1
	if eC == 0 {
		goto a1
	}
	bU = N
	ag = bL
	bV = bM
	ah = bN
a2:
	eG = m.G1
	if eG == 0 {
		goto a3
	}
	aV = bV
a4:
	eJ = m.G1
	b2 = 0
	if base.B2i32(eJ == b2)|base.B2i32(bO == b2) != 0 {
		goto a5
	}
j:
	eL = m.G1
	if eL == 0 {
		goto a6
	}
k:
	b3 = 1
	eV = m.G1
	if eV == b3 {
		w = d
		x = ac
		y = b
		z = L
		A = l
		E = D
		B = b3
		goto b
	}
	goto T
aX:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	es = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = er
	bL = eu
	bM = es
	bN = et
	goto aY
a7:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ae
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ag
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	goto k
aZ:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bO = eB
	goto a0
a1:
	eD = m.G0
	aT = eD - 16
	m.G0 = aT
	bP = *(*int32)(unsafe.Add(a, _consts[48]))
	bQ = *(*int32)(unsafe.Add(a, _consts[47]))
	if bQ != 0 {
		af = bQ
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bR
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	if bT == bS {
		af = bS
		goto l
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	af = eE
l:
	eF = *(*int32)(unsafe.Add(a, uint32(bP+44)))
	bU = base.B2i32(af != eF)
	ag = aT
	bV = af
	ah = bP
	goto a2
a3:
	if bU == 0 {
		goto a8
	}
	bY = *(*int32)(unsafe.Add(a, _consts[47]))
	if bY != 0 {
		aU = bY
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bZ
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if b1 == b0 {
		aU = b0
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	aU = eI
m:
	aV = aU
	goto a4
a8:
	bW = ah + 48
	eH = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = eH + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	*(*int32)(unsafe.Add(a, uint32(ae))) = bX
	goto j
a5:
	m.StepsLeft = c - 1
	Fn9086(m, aV, ah, ae)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto a7
	}
	goto j
a6:
	m.G0 = ag + 16
	goto k
U:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b4 = eX
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	eZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if eZ == 0 {
	}
	i = aj
	j = b
	g = L
	h = l
	goto a
Z:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	e1 = *(*int32)(unsafe.Add(a, _consts[47]))
	aX = base.B2i32(e1 == aW)
	ak = aW
	goto aa
ab:
	if aX != 0 {
		al = e + 12
		goto ac
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	e3 = *(*int32)(unsafe.Add(a, _consts[48]))
	o = e3
	p = ak
	q = b7
	goto g
ad:
	O = 0
	e5 = m.G1
	if e5 == 2 {
		goto a9
	}
	an = al
	b8 = O
	b9 = O
	ca = O
ba:
	fe = m.G1
	if fe == 2 {
		goto bb
	}
	cb = O
bc:
	fl = m.G1
	if fl == 0 {
		goto bd
	}
	ch = O
	ap = b8
	ci = b9
	aq = ca
be:
	fp = m.G1
	if fp == 0 {
		goto bf
	}
	a0 = ci
bg:
	fs = m.G1
	cp = 0
	if base.B2i32(fs == cp)|base.B2i32(cb == cp) != 0 {
		goto bh
	}
n:
	fu = m.G1
	if fu == 0 {
		goto bi
	}
o:
	fE = m.G1
	if fE == 1 {
		w = d
		x = al
		y = b
		z = ak
		A = l
		E = D
		B = 2
		goto b
	}
	goto ae
a9:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 16
	e9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(am)))
	fb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = fa
	b8 = fd
	b9 = fb
	ca = fc
	goto ba
bj:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ap
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 16
	goto o
bb:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cb = fk
	goto bc
bd:
	fm = m.G0
	aY = fm - 16
	m.G0 = aY
	cc = *(*int32)(unsafe.Add(a, _consts[48]))
	cd = *(*int32)(unsafe.Add(a, _consts[47]))
	if cd != 0 {
		ao = cd
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ce
	cf = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if cg == cf {
		ao = cf
		goto p
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	ao = fn
p:
	fo = *(*int32)(unsafe.Add(a, uint32(cc+44)))
	ch = base.B2i32(ao != fo)
	ap = aY
	ci = ao
	aq = cc
	goto be
bf:
	if ch == 0 {
		goto bk
	}
	cl = *(*int32)(unsafe.Add(a, _consts[47]))
	if cl != 0 {
		aZ = cl
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cm
	cn = 0
	co = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	if co == cn {
		aZ = cn
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(co+12)))
	aZ = fr
q:
	a0 = aZ
	goto bg
bk:
	cj = aq + 48
	fq = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = fq + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	*(*int32)(unsafe.Add(a, uint32(an))) = ck
	goto n
bh:
	m.StepsLeft = c - 1
	Fn9086(m, a0, aq, an)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bj
	}
	goto n
bi:
	m.G0 = ap + 16
	goto o
af:
	fG = *(*int32)(unsafe.Add(a, _consts[47]))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	if fG != 0 {
		o = at
		p = 0
		q = as
		goto g
	}
	a1 = 1
	fH = *(*int32)(unsafe.Add(a, uint32(at+24)))
	if fH != a1 {
		P = at
		r = a1
		s = as
		goto c
	}
	cq = at
	cr = a1
	cs = as
	goto ag
ah:
	fJ = *(*int32)(unsafe.Add(a, uint32(o+584)))
	if fJ != 0 {
		P = o
		r = p
		s = q
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, _consts[49]))
	if fK != 0 {
		P = o
		r = p
		s = q
		goto c
	}
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if fL&1 != 0 {
		P = o
		r = p
		s = q
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o+32)))
	if a2 == 0 {
		au = a2
		H = p
		I = q
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(a2+332)))
	cu = base.B2i32(ct == 0)
	if ct == 0 {
		au = cu
		H = p
		I = q
		goto e
	}
	cv = cu
	goto ai
aj:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	cw = fN & 16
	if cw != 0 {
		au = cw
		H = r
		I = s
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d+512)))
	cy = *(*int32)(unsafe.Add(a, uint32(d+516)))
	fO = base.B2i32(uint32(cy) < uint32(cx))
	if uint32(cy) < uint32(cx) {
		aw = fO
		ax = r
		ay = s
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, _consts[51]))
	fP = *(*int32)(unsafe.Add(a, _consts[52]))
	cA = cz - fP
	if uint32(cA) <= uint32(cz) {
		goto bl
	}
	a3 = 0
bm:
	cB = base.B2i32(255 < uint32(a3))
	if 255 < uint32(a3) {
		aw = cB
		ax = r
		ay = s
		goto h
	}
	cC = cB
	goto ak
bl:
	a3 = cA
	goto bm
al:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	if H != 0 {
		goto bn
	}
bo:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	*(*int64)(unsafe.Add(a, uint32(d+672))) = 0
	bz = d
	aP = cE
	bA = b
	bB = H
	bC = I
	bE = D
	goto i
bn:
	av = *(*int32)(unsafe.Add(a, _consts[48]))
	fR = *(*int32)(unsafe.Add(a, uint32(av+184)))
	fS = *(*int32)(unsafe.Add(a, uint32(av+44)))
	if fR == fS {
	}
	a4 = av + 48
	fT = *(*int32)(unsafe.Add(a, uint32(a4)))
	cD = fT - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cD
	fU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fU == 0 {
		goto bp
	}
bq:
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(av+44))) = 0
	goto bq
am:
	fW = *(*int32)(unsafe.Add(a, _consts[47]))
	if fW == 0 {
	}
	i = aw
	j = b
	g = ax
	h = ay
	goto a
ao:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	fY = *(*int32)(unsafe.Add(a, _consts[47]))
	if fY == a7 {
		goto br
	}
	bb = a7
bs:
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	i = bb
	j = b
	g = a5
	h = a6
	goto a
br:
	fZ = m.G0
	az = fZ - 16
	m.G0 = az
	a8 = *(*int32)(unsafe.Add(a, _consts[48]))
	cG = *(*int32)(unsafe.Add(a, _consts[47]))
	if cG != 0 {
		a9 = cG
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cH
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(cH+28)))
	if cJ == cI {
		a9 = cI
		goto r
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	a9 = f0
r:
	f1 = *(*int32)(unsafe.Add(a, uint32(a8+44)))
	if a9 != f1 {
		goto bt
	}
bu:
	cO = a8 + 48
	f3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cP
	m.G0 = az + 16
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bb = f4
	goto bs
bt:
	cK = *(*int32)(unsafe.Add(a, _consts[47]))
	if cK != 0 {
		ba = cK
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cL
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(cL+28)))
	if cN == cM {
		ba = cM
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	ba = f2
s:
	*(*int32)(unsafe.Add(a, uint32(a8+44))) = ba
	goto bu
aq:
	bc = d + 16
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	f6 = cS & 65023
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(f6)
	aA = base.B2i32(cS&256 == 0)
	bd = bc
	goto ar
as:
	if aA != 0 {
		de = aA
		df = bd
		goto aC
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cT
	f8 = *(*int32)(unsafe.Add(a, _consts[47]))
	be = cT
	Q = f8
	goto at
au:
	if Q != 0 {
		bi = be
		goto aA
	}
	aB = e + 12
	goto av
aw:
	R = 0
	gb = m.G1
	if gb == 2 {
		goto bv
	}
	aD = aB
	cU = R
	cV = R
	cW = R
bw:
	gk = m.G1
	if gk == 2 {
		goto bx
	}
	cX = R
by:
	gs = m.G1
	if gs == 0 {
		goto bz
	}
	c3 = R
	aF = cU
	c4 = cV
	aG = cW
bA:
	gw = m.G1
	if gw == 0 {
		goto bB
	}
	bh = c4
bC:
	gz = m.G1
	db = 0
	if base.B2i32(gz == db)|base.B2i32(cX == db) != 0 {
		goto bD
	}
t:
	gB = m.G1
	if gB == 0 {
		goto bE
	}
u:
	gL = m.G1
	if gL == 1 {
		w = d
		x = aB
		y = b
		z = Q
		A = k
		E = D
		B = 3
		goto b
	}
	goto ax
bv:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(aC)))
	gh = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = gg
	cU = gj
	cV = gh
	cW = gi
	goto bw
bF:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aF
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	goto u
bx:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cX = gr
	goto by
bz:
	gt = m.G0
	bf = gt - 16
	m.G0 = bf
	cY = *(*int32)(unsafe.Add(a, _consts[48]))
	cZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if cZ != 0 {
		aE = cZ
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = c0
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(c0+28)))
	if c2 == c1 {
		aE = c1
		goto v
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	aE = gu
v:
	gv = *(*int32)(unsafe.Add(a, uint32(cY+44)))
	c3 = base.B2i32(aE != gv)
	aF = bf
	c4 = aE
	aG = cY
	goto bA
bB:
	if c3 == 0 {
		goto bG
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[47]))
	if c7 != 0 {
		bg = c7
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = c8
	c9 = 0
	da = *(*int32)(unsafe.Add(a, uint32(c8+28)))
	if da == c9 {
		bg = c9
		goto w
	}
	gy = *(*int32)(unsafe.Add(a, uint32(da+12)))
	bg = gy
w:
	bh = bg
	goto bC
bG:
	c5 = aG + 48
	gx = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gx + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	*(*int32)(unsafe.Add(a, uint32(aD))) = c6
	goto t
bD:
	m.StepsLeft = c - 1
	Fn9086(m, bh, aG, aD)
	a = m.M
	c = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bF
	}
	goto t
bE:
	m.G0 = aF + 16
	goto u
ay:
	gN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = gN
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	gP = *(*int32)(unsafe.Add(a, _consts[47]))
	if gP == 0 {
	}
	bj = d + 16
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	dd = gQ | 512
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(dd)
	i = dd
	j = bj
	g = Q
	h = k
	goto a
aD:
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	if t == 0 {
		goto bH
	}
bI:
	gT = *(*int32)(unsafe.Add(a, uint32(v+584)))
	if gT != 0 {
		i = v
		j = b
		g = t
		h = k
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, _consts[49]))
	if gU != 0 {
		i = v
		j = b
		g = t
		h = k
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if gV&1 != 0 {
		i = v
		j = b
		g = t
		h = k
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v+32)))
	if dg != 0 {
		goto bJ
	}
bK:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bk
	if t == bk {
		goto bL
	}
	bo = bk
bM:
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	ds = bo
	dt = t
	goto aE
bH:
	gS = *(*int32)(unsafe.Add(a, uint32(v+24)))
	if gS != 1 {
		i = v
		j = b
		g = t
		h = k
		goto a
	}
	goto bI
bJ:
	dh = *(*int32)(unsafe.Add(a, uint32(dg+332)))
	if dh != 0 {
		i = dh
		j = b
		g = t
		h = k
		goto a
	}
	goto bK
bL:
	gW = m.G0
	aI = gW - 16
	m.G0 = aI
	bl = *(*int32)(unsafe.Add(a, _consts[48]))
	di = *(*int32)(unsafe.Add(a, _consts[47]))
	if di != 0 {
		bm = di
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dj
	dk = 0
	dl = *(*int32)(unsafe.Add(a, uint32(dj+28)))
	if dl == dk {
		bm = dk
		goto x
	}
	gX = *(*int32)(unsafe.Add(a, uint32(dl+12)))
	bm = gX
x:
	gY = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	if bm != gY {
		goto bN
	}
bO:
	dq = bl + 48
	g0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	*(*int32)(unsafe.Add(a, uint32(e+12))) = dr
	m.G0 = aI + 16
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = g1
	goto bM
bN:
	dm = *(*int32)(unsafe.Add(a, _consts[47]))
	if dm != 0 {
		bn = dm
		goto y
	}
	dn = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dn
	do = 0
	dp = *(*int32)(unsafe.Add(a, uint32(dn+28)))
	if dp == do {
		bn = do
		goto y
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(dp+12)))
	bn = gZ
y:
	*(*int32)(unsafe.Add(a, uint32(bl+44))) = bn
	goto bO
aF:
	du = d + 672
	dN = *(*int64)(unsafe.Add(a, uint32(du)))
	aJ = base.B2i32(dN == 0)
	S = du
	aQ = dN
	goto aG
aH:
	if aJ != 0 {
		bp = aJ
		dy = S
		Y = aQ
		goto aN
	}
	aK = d + 680
	goto aI
aJ:
	m.StepsLeft = c - 1
	h4 = Fn8053(m)
	a = m.M
	c = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		w = d
		x = aK
		y = S
		z = g
		A = h
		E = aQ
		B = 4
		goto b
	}
	J = h4
	goto aK
aL:
	*(*int64)(unsafe.Add(a, uint32(aK))) = J
	h5 = *(*int64)(unsafe.Add(a, uint32(S)))
	aR = J - h5
	g7 = base.B2i32(uint64(J) < uint64(aR))
	dv = d + 688
	if uint64(J) < uint64(aR) {
		goto bP
	}
	dO = aR
bQ:
	*(*int64)(unsafe.Add(a, uint32(dv))) = dO
	dw = dv
	dx = g7
	dP = aR
	goto aM
bP:
	dO = 0
	goto bQ
aO:
	T = d + 16
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if U&64 != 0 {
		dI = T
		dJ = bp
		dK = U
		dL = g
		dM = h
		dR = Y
		goto aT
	}
	g9 = U | 64
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(g9)
	dz = 1
	ha = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if ha&8 == 0 {
		bz = T
		aP = dz
		bA = U
		bB = g
		bC = h
		bE = Y
		goto i
	}
	bq = T
	br = dz
	bs = U
	goto aP
aQ:
	aL = 0
	hc = m.G1
	if hc == 2 {
		goto bR
	}
	V = 134217728
	dA = aL
	dB = aL
	dC = aL
bS:
	hl = m.G1
	if hl == 2 {
		goto bT
	}
	dD = aL
bU:
	hs = m.G1
	if hs == 0 {
		goto bV
	}
	f = dA
	bu = dB
	bv = dC
bW:
	hx = m.G1
	if hx == 0 {
		goto bX
	}
	bx = V
	by = bv
bY:
	hB = m.G1
	dG = 0
	if base.B2i32(hB == dG)|base.B2i32(dD == dG) != 0 {
		goto bZ
	}
d:
	hD = m.G1
	if hD == 0 {
		goto b0
	}
z:
	hO = m.G1
	if hO == 1 {
		w = bq
		x = br
		y = bs
		z = g
		A = h
		E = Y
		B = 5
		goto b
	}
	goto aR
bR:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 16
	hg = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aM)))
	hi = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	V = hh
	dA = hi
	dB = hk
	dC = hj
	goto bS
b1:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = dH
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bx
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bu
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 16
	goto z
bT:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	dD = hr
	goto bU
bV:
	ht = m.G0
	W = ht - 48
	m.G0 = W
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bt
	hu = *(*int32)(unsafe.Add(a, _consts[47]))
	if hu == bt {
		goto b2
	}
	dE = bt
b3:
	hw = *(*int32)(unsafe.Add(a, _consts[54]))
	f = W
	bu = dE
	bv = base.B2i32(hw&V == 0)
	goto bW
b2:
	m.StepsLeft = c - 1
	Fn9087(m, W+4)
	a = m.M
	c = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dE = hv
	goto b3
bX:
	if bv != 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aN
	bw = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if bw == 0 {
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	dF = *(*int32)(unsafe.Add(a, uint32(hy+16)))
	hz = *(*int32)(unsafe.Add(a, uint32(dF+524)))
	if hz&V == 0 {
		goto d
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = dQ
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = dQ
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	bx = f + 4
	by = dF + 520
	goto bY
bZ:
	dH = 0
	m.StepsLeft = c - 1
	Fn9101(m, bx, by, dH)
	a = m.M
	c = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto b1
	}
	goto d
b0:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bu
	hE = *(*int32)(unsafe.Add(a, _consts[47]))
	if hE == 0 {
		goto b4
	}
b5:
	m.G0 = f + 48
	goto z
b4:
	m.StepsLeft = c - 1
	Fn9088(m, f+4)
	a = m.M
	c = m.StepsLeft
	goto b5
aS:
	m.G0 = e + 16
	m.StepsLeft = c
	return aP
aU:
	m.StepsLeft = c - 1
	Fn4013(m, 16952588, 0)
	a = m.M
	c = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		w = dI
		x = dJ
		y = dK
		z = dL
		A = dM
		E = dR
		B = 6
		goto b
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4673(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, aU, aV, aW, aX, aY, aZ, a0, b, a1, a2, a3, a4, a5, a6, a7 int32
	var f, a8, a9, j, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, Q, R, S, T, U, V, W, X, Y, Z, bp, g, bq int32
	var aa, ab, q, ac, br, bs, r, bt, ad, ae, s, af, bu, bv, t, bw int32
	var ag, ah, u, ai, bx, by, v, bz, aj, ak, w, al, bA, bB, x, k int32
	var y, bC, e, am, an, ao, z, ap, bD, bE, aq, A, ar, bF, B, bG int32
	var bH, bI, bJ, bK, C, bL, as, bM, bN, D, at, bO, au, av, aw, ax int32
	var ay, bP, bQ, E, bR, bS, az, F, bT, aA, bU, bV, aB, aC, aD, aE int32
	var bW, bX, G, aF, aG, bY, aH, H, bZ, aI, l, b0, b1, b2, b3, b4 int32
	var n, b5, b6, b7, b8, h, aJ, aK, aL, b9, ca, cb, cc, cd, ce, cf int32
	var aM, cg, ch, i, I, ci, cj, aN, ck, d, J, K, cl, o, L, cm int32
	var aO, cn, co, N, O, cp, aP, aQ, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, p, cz, cA, cB, cC, cD, aR, cE, cF, cG, cH, cI, cJ, cK, aS int32
	var cL, cM, cN, cO, cP int32
	var aT int64
	_ = bR
	P = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	b = l0
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	f = P
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	G = b
	aF = P
	aG = f
o:
	bY = m.G1
	if aF != 0 {
		goto p
	}
	aH = 1
q:
	H = 0
	bZ = m.G1
	if base.B2i32(bZ == H)|base.B2i32(aG == H) != 0 {
		goto r
	}
	aI = H
s:
	if aI != 0 {
		goto t
	}
u:
	cD = m.G1
	if cD == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b = a0
	goto k
x:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aS
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = G
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + aS
	m.StepsLeft = c
	return
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	f = a7
	goto m
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+560)))
	if a9 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+572)))
	if j == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+392)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+400)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+396)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+304)))
	be = *(*int32)(unsafe.Add(a, uint32(b+312)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+308)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+216)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+224)))
	bi = *(*int32)(unsafe.Add(a, uint32(b+220)))
	bj = *(*int32)(unsafe.Add(a, uint32(b+128)))
	bk = *(*int32)(unsafe.Add(a, uint32(b+136)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+132)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(b+376))))
	R = int32(*(*int16)(unsafe.Add(a, uint32(b+288))))
	S = int32(*(*int16)(unsafe.Add(a, uint32(b+200))))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	U = int32(*(*int16)(unsafe.Add(a, uint32(b+24))))
	V = *(*int32)(unsafe.Add(a, uint32(b+460)))
	W = *(*int32)(unsafe.Add(a, uint32(b+372)))
	X = *(*int32)(unsafe.Add(a, uint32(b+284)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+196)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+108)))
	*(*int32)(unsafe.Add(a, uint32(j+88))) = V + (W + (X + (Y + Z)))
	*(*int32)(unsafe.Add(a, uint32(j+96))) = U*Z + T*Y + S*X + R*W + Q*V
	*(*int32)(unsafe.Add(a, uint32(j+92))) = U*(bm-(bn+bo)) + T*(bj-(bk+bl)) + S*(bg-(bh+bi)) + R*(bd-(be+bf)) + (ba-(bb+bc))*Q
c:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	if bp&16 == 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b+784)))
	if g == 0 {
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if bq != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b+140))) = 0
A:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if bt != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b+228))) = 0
B:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if bw != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b+316))) = 0
C:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if bz != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b+404))) = 0
	k = b
	y = f
D:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	if bC != 0 {
		A = k
		ar = y
		goto E
	}
	e = k
	am = y
F:
	an = e + 428
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e+452)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bE
H:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e+1320))) = aq
	*(*int32)(unsafe.Add(a, uint32(e+452))) = aq
	A = e
	ar = am
E:
	bF = *(*int32)(unsafe.Add(a, _consts[55]))
	if bF == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	bG = *(*int32)(unsafe.Add(a, _consts[47]))
	if bG == 0 {
		goto I
	}
J:
	bI = *(*int32)(unsafe.Add(a, uint32(B+584)))
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[49]))
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if bK&1 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(B+32)))
	if C != 0 {
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A+17))))
	if bM&16 != 0 {
		goto M
	}
	bQ = m.G0
	E = bQ - 16
	m.G0 = E
	bR = 18733508
	bS = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = int32(int64(bS) | int64(int32(1)<<(uint(as)%32)))
	az = *(*int32)(unsafe.Add(a, _consts[48]))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	if F != 0 {
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, uint32(az+32)))
	aA = *(*int32)(unsafe.Add(a, uint32(bT+228)))
	if aA != 0 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(az+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+24)))
	aB = bV
P:
	aC = aB
Q:
	aD = 16
	aE = aC + aD
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW | 4
	m.G0 = E + aD
a:
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	G = A
	aF = base.B2i32(bX&4 == 0)
	aG = ar
	goto o
y:
	m.StepsLeft = c - 1
	Fn4559(m, b)
	a = m.M
	c = m.StepsLeft
	goto z
g:
	aj = b + 340
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+364)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB
S:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b+1320))) = x
	*(*int32)(unsafe.Add(a, uint32(b+364))) = x
	*(*int64)(unsafe.Add(a, uint32(b+404))) = 0
	if g == x {
		e = b
		am = f
		goto F
	}
	k = b
	y = f
	goto D
f:
	ag = b + 252
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		goto T
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = by
U:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+1320))) = v
	*(*int32)(unsafe.Add(a, uint32(b+276))) = v
	*(*int64)(unsafe.Add(a, uint32(b+316))) = 0
	if g == v {
		goto g
	}
	goto C
e:
	ad = b + 164
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv
W:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b+1320))) = t
	*(*int32)(unsafe.Add(a, uint32(b+188))) = t
	*(*int64)(unsafe.Add(a, uint32(b+228))) = 0
	if g == t {
		goto f
	}
	goto B
d:
	aa = b + 76
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		goto X
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+100)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bs
Y:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b+1320))) = r
	*(*int32)(unsafe.Add(a, uint32(b+100))) = r
	*(*int64)(unsafe.Add(a, uint32(b+140))) = 0
	if g == r {
		goto e
	}
	goto A
X:
	q = ab
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q+40)))
	if ac != 0 {
		q = ac
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+100)))
	*(*int32)(unsafe.Add(a, uint32(q+40))) = br
	goto Y
V:
	s = ae
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(s+40)))
	if af != 0 {
		s = af
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(s+40))) = bu
	goto W
T:
	u = ah
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+40)))
	if ai != 0 {
		u = ai
		goto ab
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(u+40))) = bx
	goto U
R:
	w = ak
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	al = *(*int32)(unsafe.Add(a, uint32(w+40)))
	if al != 0 {
		w = al
		goto ac
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+364)))
	*(*int32)(unsafe.Add(a, uint32(w+40))) = bA
	goto S
G:
	z = ao
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z+40)))
	if ap != 0 {
		z = ap
		goto ad
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+452)))
	*(*int32)(unsafe.Add(a, uint32(z+40))) = bD
	goto H
I:
	bH = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if bH != 1 {
		goto a
	}
	goto J
K:
	bL = *(*int32)(unsafe.Add(a, uint32(C+332)))
	if bL != 0 {
		goto a
	}
	goto L
M:
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(bN+20)))
	at = D + 244
	bO = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = int32(int64(bO) | int64(int32(1)<<(uint(as)%32)))
	au = *(*int32)(unsafe.Add(a, uint32(D+228)))
	if au == 0 {
		goto ae
	}
	ax = au
af:
	ay = ax + 16
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP | 4
h:
	goto a
ae:
	av = *(*int32)(unsafe.Add(a, uint32(D+232)))
	if av == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av+24)))
	if aw == 0 {
		goto h
	}
	ax = aw
	goto af
N:
	aC = F
	goto Q
O:
	aB = aA
	goto P
p:
	aH = bY
	goto q
r:
	aI = aH
	goto s
t:
	l = 0
	b0 = m.G1
	if b0 == 2 {
		goto ag
	}
	h = 67108864
	aJ = l
	aK = l
	aL = l
ah:
	b9 = m.G1
	if b9 == 2 {
		goto ai
	}
	aM = l
aj:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
	d = aJ
	J = aK
	K = aL
al:
	cl = m.G1
	if cl == 0 {
		goto am
	}
	N = h
	O = K
an:
	cp = m.G1
	aP = 0
	if base.B2i32(cp == aP)|base.B2i32(aM == aP) != 0 {
		goto ao
	}
b:
	cr = m.G1
	if cr == 0 {
		goto ap
	}
i:
	cC = m.G1
	if cC == 1 {
		goto x
	}
	goto u
ag:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	h = b5
	aJ = b6
	aK = b8
	aL = b7
	goto ah
aq:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aQ
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	goto i
ai:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aM = cf
	goto aj
ak:
	ch = m.G0
	i = ch - 48
	m.G0 = i
	I = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	ci = *(*int32)(unsafe.Add(a, _consts[47]))
	if ci == I {
		goto ar
	}
	aN = I
as:
	ck = *(*int32)(unsafe.Add(a, _consts[54]))
	d = i
	J = aN
	K = base.B2i32(ck&h == 0)
	goto al
ar:
	m.StepsLeft = c - 1
	Fn9087(m, i+4)
	a = m.M
	c = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = cj
	goto as
am:
	if K != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	L = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if L == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	cn = *(*int32)(unsafe.Add(a, uint32(aO+524)))
	if cn&h == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(L+12)))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	N = d + 4
	O = aO + 520
	goto an
ao:
	aQ = 0
	m.StepsLeft = c - 1
	Fn9101(m, N, O, aQ)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aq
	}
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	cs = *(*int32)(unsafe.Add(a, _consts[47]))
	if cs == 0 {
		goto at
	}
au:
	m.G0 = d + 48
	goto i
at:
	m.StepsLeft = c - 1
	Fn9088(m, d+4)
	a = m.M
	c = m.StepsLeft
	goto au
v:
	aR = G + 16
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	cF = cE & 65532
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(cF)
	goto w
}
func Fn4704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, bd, be, bf, bg, bh, j, bi, bj, bk, bl, bm, bn, bo, bp, d int32
	var f, b, ay, az, aA, aB, v, bq, br, bs, bt, bu, bv, bw, h, bx int32
	var by, aC, bz, aD, bA, w, e, D, x, bB, aE, bC, bD, y, bE, bF int32
	var Z, aa, aF, aG, bG, bH, aH, bI, bJ, bK, bL, bM, E, F, G, bN int32
	var bO, bP, ab, bQ, bR, aI, aJ, aK, g, ac, bS, bT, H, bU, bV, aL int32
	var bW, z, I, A, bX, bY, bZ, B, b0, ad, aM, b1, J, b2, b3, b4 int32
	var ae, b5, b6, b7, K, L, N, b8, b9, ca, aN, O, af, P, Q, cb int32
	var aO, ag, R, cc, S, cd, ce, ah, cf, T, U, cg, ch, ai, aP, aQ int32
	var aR, ci, cj, aj, aS, V, ck, ak, aT, cl, W, al, aU, cm, C, am int32
	var cn, co, aV, cp, cq, cr, cs, aW, ct, aX, an, ao, ap, cu, cv, cw int32
	var aq, aY, aZ, cx, cy, a0, a1, a2, ar, cz, a3, a4, a5, cA, cB, cC int32
	var cD, as, at, au, av, cE, cF, cG, cH, aw, a6, ax, a7, cI, X, cJ int32
	var Y, cK, cL, a8, cM, cN, cO, cP, a9, cQ, ba, cR, bb, bc, cS, cT int32
	var i, cU, k, l, n, o, p, q, r, s, cV, cW, cX, cY, cZ, c0 int32
	var t, c1, c2, c3 int32
	_ = cF
	u = 0
	bd = m.G1
	if bd == 2 {
		goto h
	}
	d = l0
	f = l1
	b = l2
	ay = u
	az = u
	aA = u
	aB = u
	v = u
i:
	bq = m.G1
	if bq == 2 {
		goto j
	}
	h = u
k:
	bx = m.G1
	if bx == 0 {
		goto l
	}
	w = ay
	e = az
	D = aA
	x = aB
m:
	bB = m.G1
	aE = 0
	if base.B2i32(bB == aE)|base.B2i32(h == aE) != 0 {
		goto n
	}
	y = D
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
s:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	E = w
	F = y
	G = x
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	ab = E
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	aJ = F
C:
	aK = ab
	g = aJ
	ac = G
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
	H = aK
F:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	z = H
	I = ac
	A = v
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	B = I
J:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	J = d
L:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	b4 = m.G1
	if b4 == 0 {
		goto O
	}
	ae = J
P:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	K = z
	L = B
	N = A
R:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	aN = K
T:
	O = ae
	af = aN
	P = L
	Q = N
e:
	cb = m.G1
	if cb == 0 {
		goto U
	}
	ag = O
	R = af
V:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	an = ag
	ao = f
	ap = R
X:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
	aq = an
	aY = ao
	aZ = ap
ab:
	cx = m.G1
	if cx != 0 {
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq+328)))
	a0 = cy
ad:
	a1 = aY
	a2 = aZ
	ar = a0
ae:
	cz = m.G1
	if cz == 0 {
		goto af
	}
	as = ar
	at = a1
	au = b
	av = a2
ag:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	cH = m.G1
	if cH == 0 {
		goto aj
	}
ak:
	i = g
a:
	cU = m.G1
	if cU == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 32
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = bi
	f = bp
	b = bj
	ay = bk
	az = bl
	aA = bm
	aB = bn
	v = bo
	goto i
b:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = s
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 32
	m.StepsLeft = c
	return 0
j:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	h = bw
	goto k
l:
	by = m.G0
	aC = by - 32
	m.G0 = aC
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = b + 8
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	w = aD
	e = aC
	D = bA
	x = bz
	goto m
n:
	m.StepsLeft = c - 1
	bC = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		k = d
		l = f
		n = b
		o = w
		p = D
		q = x
		r = v
		s = 0
		goto b
	}
	y = bC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	goto q
r:
	switch y {
	case 0:
		aK = w
		g = y
		ac = x
		goto D
	default:
	case 2:
		goto am
	case 4:
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	goto s
am:
	Z = 2
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = aa & 31
	if aF == 0 {
		i = Z
		goto a
	}
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	if aF != 26 {
		goto c
	}
	if aa&127002 != 53274 {
		*(*int32)(unsafe.Add(a, uint32(d))) = aa & -131078
		i = Z
		goto a
	}
c:
	aG = d + 8
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG & 1677197312
	i = Z
	goto a
t:
	m.StepsLeft = c - 1
	Fn4013(m, 16897025, e)
	a = m.M
	c = m.StepsLeft
	aH = 1
	bI = m.G1
	if bI == aH {
		k = d
		l = f
		n = b
		o = w
		p = y
		q = x
		r = v
		s = aH
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bL = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	E = bM
	F = e + 20
	G = bL
	goto y
z:
	m.StepsLeft = c - 1
	bO = m.T0[G].(func(*base.Module, int32, int32) int32)(m, F, E)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		k = d
		l = f
		n = b
		o = E
		p = F
		q = G
		r = v
		s = 2
		goto b
	}
	ab = bO
	goto A
B:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bR != d {
		goto an
	}
	aI = ab
ao:
	aJ = aI
	goto C
an:
	aI = 2
	goto ao
E:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	H = bT
	goto F
G:
	if H != 0 {
		O = d
		af = H
		P = ac
		Q = v
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = b + 8
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	z = aL
	I = bW
	A = bV
	goto H
I:
	m.StepsLeft = c - 1
	bY = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		k = d
		l = f
		n = b
		o = z
		p = g
		q = I
		r = A
		s = 3
		goto b
	}
	B = bY
	goto J
K:
	switch B {
	case 0:
		O = d
		af = z
		P = B
		Q = A
		goto e
	default:
	case 2:
		goto ap
	case 4:
		ae = d
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	J = e + 16
	goto L
ap:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad&31 != 26 {
		goto d
	}
	if ad&127002 != 53274 {
		*(*int32)(unsafe.Add(a, uint32(d))) = ad & -131078
		i = 2
		goto a
	}
d:
	aM = d + 8
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b1 & 1677197312
	i = 2
	goto a
M:
	m.StepsLeft = c - 1
	Fn4013(m, 16897025, J)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = J
		l = f
		n = b
		o = z
		p = g
		q = B
		r = A
		s = 4
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	K = b7
	L = e + 24
	N = b6
	goto R
S:
	m.StepsLeft = c - 1
	b9 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, L, K)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = ae
		l = f
		n = b
		o = K
		p = g
		q = L
		r = N
		s = 5
		goto b
	}
	aN = b9
	goto T
U:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = base.B2i32(aO == O)
	R = aO
	goto V
W:
	if ag == 0 {
		goto aq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f == cj {
		i = g
		goto a
	}
	aj = 0
	aS = *(*int32)(unsafe.Add(a, _consts[47]))
	if aS == aj {
		goto ar
	}
	W = aS
	al = R
as:
	if W != 0 {
		goto at
	}
au:
	C = W
	am = al
f:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cn == 1 {
		goto av
	}
aw:
	if C == 0 {
		goto ax
	}
	aW = C + 328
ay:
	ct = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = ct
az:
	a1 = C
	a2 = am
	ar = aX
	goto ae
aA:
	an = T
	ao = U
	ap = ah
	goto X
aq:
	S = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cd = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if S != cd {
		goto aB
	}
	ah = b + 20
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if S != 0 {
		goto aC
	}
	T = 64
aD:
	m.StepsLeft = c - 1
	U = Fn9851(m, cf, T<<3)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = T
	*(*int32)(unsafe.Add(a, uint32(ah))) = U
	cg = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = cg
	aP = U
	aQ = ch
aE:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ai + 1
	aR = aP + ai<<3
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	i = g
	goto a
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ai = S
	aP = ce
	aQ = R
	goto aE
aC:
	T = S << 1
	goto aD
ar:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	ck = base.B2i32(V == 0)
	if V == 0 {
		C = aj
		am = ck
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aT = base.B2i32(ak == 0)
	if ak == 0 {
		C = aj
		am = aT
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	W = cl
	al = aT
	goto as
at:
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	cm = base.B2i32(aU == 0)
	if aU == 0 {
		aq = W
		aY = cm
		aZ = al
		goto ab
	}
	goto au
av:
	co = *(*int32)(unsafe.Add(a, _consts[48]))
	aV = co + 616
	cp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cp != 0 {
		aW = aV
		goto ay
	}
	goto aw
ax:
	cq = *(*int32)(unsafe.Add(a, _consts[48]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+328)))
	aX = cs
	goto az
Y:
	m.StepsLeft = c - 1
	Fn4013(m, 16778968, 0)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = an
		l = ao
		n = b
		o = ap
		p = g
		q = P
		r = Q
		s = 6
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	a0 = aq
	goto ad
af:
	a3 = 16
	a4 = ar + a3
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	cA = a5 | 8
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(b+a3)))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	as = a5
	at = cB
	au = cD
	av = cC
	goto ag
ah:
	m.StepsLeft = c - 1
	cF = Fn7467(m, at, au, av)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = as
		l = at
		n = au
		o = av
		p = g
		q = P
		r = Q
		s = 7
		goto b
	}
	goto ai
aj:
	if as&8 != 0 {
		i = g
		goto a
	}
	aw = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a6 == aw {
		goto aF
	}
	X = a6
aG:
	if X != 0 {
		goto aH
	}
aI:
	Y = X
g:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cK == 1 {
		goto aJ
	}
aK:
	if Y == 0 {
		goto aL
	}
	a9 = Y + 328
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cQ
aN:
	bb = ba
aO:
	bc = bb + 16
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	cT = cS & 65527
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(cT)
	goto ak
aP:
	cR = *(*int32)(unsafe.Add(a, uint32(X+328)))
	bb = cR
	goto aO
aF:
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ax
	if ax == 0 {
		Y = aw
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if a7 == 0 {
		Y = aw
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	X = cI
	goto aG
aH:
	cJ = *(*int32)(unsafe.Add(a, _consts[59]))
	if cJ == 0 {
		goto aP
	}
	goto aI
aJ:
	cL = *(*int32)(unsafe.Add(a, _consts[48]))
	a8 = cL + 616
	cM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cM != 0 {
		a9 = a8
		goto aM
	}
	goto aK
aL:
	cN = *(*int32)(unsafe.Add(a, _consts[48]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+32)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+328)))
	ba = cP
	goto aN
al:
	m.G0 = e + 32
	m.StepsLeft = c
	return i
}
func Fn4862(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d1, d2, d3, d4, d5, s, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, V, B, H, bY, I, a7, t, bZ, W, u, eg, eh, ei, ej, ek int32
	var el, em, e, en, eo, a8, b0, ep, a9, b1, eq, er, af, v, es, et int32
	var ba, b2, eu, b3, ev, ew, ag, b4, b5, b6, ex, b7, b8, bb, ah, ey int32
	var b9, ai, ez, eA, eB, eC, eD, J, eE, eF, eG, eH, eI, eJ, aj, bc int32
	var bd, be, bf, ca, eK, eL, eM, eN, eO, eP, eQ, cb, eR, eS, bg, eT int32
	var cc, eU, eV, cd, eW, eX, eY, eZ, e0, e1, e2, K, e3, e4, e5, ce int32
	var e6, bh, e7, d, ak, bi, e8, L, e9, fa, fb, fc, fd, X, fe, ff int32
	var fg, fh, fi, cf, cg, ch, bj, al, fj, fk, fl, fm, fn, fo, fp, am int32
	var fq, fr, ci, fs, ft, Y, an, ao, fu, cj, fv, ck, fw, fx, bk, fy int32
	var ap, fz, cl, aq, fA, fB, cm, fC, Z, fD, cn, co, bl, bm, fE, fF int32
	var fG, cp, fH, cq, fI, bn, bo, bp, bq, fJ, fK, fL, fM, fN, fO, aa int32
	var fP, fQ, fR, cr, cs, fS, c, fT, br, fU, fV, fW, fX, fY, ct, fZ int32
	var f0, bs, cu, f1, bt, f2, f3, f4, f5, f6, f7, f8, f9, cv, ga, gb int32
	var bu, gc, cw, gd, ge, bv, gf, gg, gh, gi, gj, gk, cx, gl, gm, gn int32
	var cy, gp, C, gq, gr, ar, gs, as, gt, ab, gu, gv, gw, gx, gy, at int32
	var gz, gA, gB, gC, au, cz, cA, cB, gD, gE, gF, gG, gH, gI, gJ, cC int32
	var gK, gL, bw, cD, cE, cF, cG, cH, gM, av, gN, cI, aw, cJ, ax, gO int32
	var cK, gP, cL, cM, cN, cO, cP, gQ, bx, by, gR, cQ, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, ay, g0, g1, g2, g3, cR, g4, cS, cT, bz, az, aA int32
	var g5, cU, cV, x, cW, A, g6, cX, cY, g7, bA, aB, D, g8, aC, g9 int32
	var bB, ha, hb, hc, hd, he, aD, hf, hg, hh, hi, aE, bC, cZ, c0, hj int32
	var hk, hl, hm, hn, ho, hp, c1, hq, hr, hs, bD, bE, ht, c2, hu, hv int32
	var c3, hw, hx, hy, hz, hA, hB, hC, aF, hD, hE, hF, c4, hG, aG, hH int32
	var hI, hJ, aH, hK, aI, hL, aJ, hM, hN, hO, hP, hQ, aK, hR, hS, hT int32
	var hU, aL, bF, bG, bH, hV, hW, hX, hY, hZ, h0, h1, bI, h2, h3, aM int32
	var h4, c5, c6, h5, h6, ac, h7, h8, h9, ia, bJ, bK, bL, ib, ic, c7 int32
	var id, c8, ie, c9, da, db, dc, dd, ig, ih, ii, ij, ik, il, aN, im int32
	var in, io, de, ip, aO, iq, ir, is, df, bM, bN, it, bO, dg, dh, di int32
	var dj, dk, dl, dm, iu, dn, iv, aP, iw, ix, bP, iy, do, iz, dp, f int32
	var dq, y, z, dr, N, ds, O, iA, dt, bQ, P, iB, du, iC, iD, dv int32
	var dw, dx, aQ, aR, iE, iF, iG, bR, iH, aS, iI, dy, dz, aT, dA, E int32
	var aU, dB, iJ, aV, iK, iL, iM, dC, dD, dE, bS, aW, aX, iN, iO, iP int32
	var bT, iQ, dF, dG, dH, dI, dJ, iR, dK, dL, ad, dM, F, Q, dN, iS int32
	var dO, iT, iU, dP, dQ, iV, iW, aY, R, iX, dR, iY, iZ, i0, i1, i2 int32
	var dS, i3, i4, aZ, dT, i5, i6, i7, i8, i9, ja, jb, dU, jc, jd, a0 int32
	var a1, je, dV, jf, jg, dW, jh, ji, jj, jk, jl, jm, jn, dX, jo, jp int32
	var jq, dY, jr, a2, js, jt, ju, bU, jv, ae, a3, G, a4, S, jw, jx int32
	var a5, jy, jz, jA, T, jB, jC, jD, dZ, a6, jE, bV, bW, jF, jG, bX int32
	var jH, d0, jI, U, jJ, g, h, i, j, k, l, n, o, p, q, jK int32
	var jL, jM, jN, jO, jP, w, jQ, jR, jS int32
	var jT int64
	r = 0
	d1 = m.G1
	if d1 == 2 {
		goto r
	}
	V = l0
	B = r
	H = r
	bY = r
	I = r
	a7 = r
	t = r
	bZ = r
	W = r
	u = r
s:
	eg = m.G1
	if eg == 2 {
		goto t
	}
	e = r
u:
	en = m.G1
	if en == 0 {
		goto v
	}
	af = bY
	v = bZ
w:
	es = m.G1
	if es == 0 {
		goto x
	}
	bb = af
	ah = a7
y:
	ey = m.G1
	b9 = 0
	if base.B2i32(ey == b9)|base.B2i32(e == b9) != 0 {
		goto z
	}
	bh = V
A:
	e7 = m.G1
	if e7 == 0 {
		U = bh
		goto b
	}
	d = bh
	ak = bb
	bi = ah
B:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	c = bi
D:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	C = W
F:
	gq = m.G1
	if gq == 0 {
		goto G
	}
	ar = ak
H:
	gs = m.G1
	if gs == 0 {
		goto I
	}
	as = ar
J:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	cR = as
M:
	g4 = m.G1
	if g4 == 0 {
		goto N
	}
	bz = H
	az = cR
	aA = I
O:
	g5 = m.G1
	if g5 == 0 {
		goto P
	}
	cU = aA
Q:
	cV = B
	x = bz
	cW = az
	A = cU
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = m.G1
	if g6 == 0 {
		goto S
	}
	aB = cV
	D = cW
T:
	g8 = m.G1
	if g8 == 0 {
		goto U
	}
	aC = aB
V:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	aG = aC
X:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	aH = aG
Z:
	hK = m.G1
	if hK != 0 {
		goto aa
	}
	aI = D + 1
ab:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	aO = aI
ad:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
	df = aO
af:
	bM = aH
	bN = df
ag:
	it = m.G1
	if it == 0 {
		goto ah
	}
	dh = x
	di = A
ai:
	dj = bM
	dk = dh
	dl = bN
	dm = di
aj:
	iu = m.G1
	if iu == 0 {
		goto ak
	}
	dp = dj
	f = dl
	dq = dm
	y = u
al:
	z = dp
	dr = dk
	N = dq
	ds = t
	O = C
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = m.G1
	if iA == 0 {
		goto an
	}
	bQ = dr
	P = ds
ao:
	iB = m.G1
	if iB == 0 {
		goto ap
	}
	aQ = bQ
	aR = P
aq:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	bR = z
as:
	iH = m.G1
	if iH != 0 {
		goto at
	}
	aS = base.B2i32(bR == 0)
au:
	iI = m.G1
	if iI == 0 {
		goto av
	}
	dy = aQ
	dz = N
	aT = O
aw:
	dA = aS
	E = dy
	aU = dz
	dB = aR
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = m.G1
	if iJ == 0 {
		goto ay
	}
	bS = dA
	aW = aU
	aX = dB
az:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
	bT = bS
aB:
	iQ = m.G1
	if iQ == 0 {
		goto aC
	}
	dF = bT
	dG = E
	dH = aW
	dI = aX
	dJ = aT
aD:
	iR = m.G1
	if iR == 0 {
		goto aE
	}
	dK = dG
	dL = dH
	ad = dJ
aF:
	dM = dF
	F = dK
	Q = dL
	dN = dI
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = m.G1
	if iS == 0 {
		goto aH
	}
	aY = dM
	R = dN
aI:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
	a2 = aY
aK:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
	bU = a2
aM:
	jv = m.G1
	if jv == 0 {
		goto aN
	}
	ae = bU
	a3 = F
	G = Q
	a4 = R
	S = ad
d:
	jw = m.G1
	if jw == 0 {
		goto aO
	}
	a5 = a3
aP:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
	T = a5
aR:
	jB = m.G1
	if jB == 0 {
		goto aS
	}
	a6 = a4
aT:
	jE = m.G1
	if jE == 0 {
		goto aU
	}
	bW = a6
aV:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 13) != 0 {
		goto aW
	}
aX:
	bX = bW
e:
	jH = m.G1
	if jH == 0 {
		goto aY
	}
	U = d
b:
	jJ = m.G1
	if jJ == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 40
	d5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ee = *(*int32)(unsafe.Add(a, uint32(s)+36))
	ef = *(*int32)(unsafe.Add(a, uint32(s)+4))
	V = d6
	B = ef
	H = d7
	bY = d8
	I = d9
	a7 = ea
	t = eb
	bZ = ec
	W = ed
	u = ee
	goto s
a:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = q
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = p
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 40
	m.StepsLeft = b
	return 0
t:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	e = em
	goto u
v:
	eo = m.G0
	a8 = 16
	b0 = eo - a8
	m.G0 = b0
	ep = m.G0
	a9 = ep - a8
	m.G0 = a9
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = b1
	eq = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	m.StepsLeft = b - 1
	er = Fn8588(m, eq)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + a8
	af = base.B2i32(er != 0)
	v = b0
	goto w
x:
	if af != 0 {
		d = V
		ak = af
		bi = a7
		goto B
	}
	et = m.G0
	ba = et - 16
	m.G0 = ba
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b2
	eu = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	m.StepsLeft = b - 1
	b3 = Fn8605(m, eu)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto a0
	}
	ag = 0
a1:
	m.G0 = ba + 16
	b4 = 0
	b5 = base.B2i32(ag&1 == b4)
	if b5 == b4 {
		goto a2
	}
	m.StepsLeft = b - 1
	ex = Fn7945(m, ag)
	a = m.M
	b = m.StepsLeft
	b7 = b5
	b8 = ex
a3:
	bb = b7
	ah = b8
	goto y
a0:
	ev = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+32)))
	ag = ew
	goto a1
a2:
	b6 = ag << 8
	b7 = b6
	b8 = b6 | 14
	goto a3
z:
	ai = 0
	ez = m.G1
	if ez == 2 {
		goto a4
	}
	aj = V
	bc = ah
	bd = ai
	be = ai
	bf = 2770
	ca = ai
a5:
	eK = m.G1
	if eK == 2 {
		goto a6
	}
	cb = ai
a7:
	eR = m.G1
	if eR == 0 {
		goto a8
	}
	bg = ca
a9:
	eT = m.G1
	cc = 0
	if base.B2i32(eT == cc)|base.B2i32(cb == cc) != 0 {
		goto ba
	}
	cd = aj
bb:
	eW = m.G1
	if eW == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e6 = m.G1
	if e6 == 1 {
		g = V
		h = B
		i = H
		j = bb
		k = I
		l = ah
		n = t
		o = W
		p = u
		q = 0
		goto a
	}
	bh = ce
	goto A
a4:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 24
	eD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(J)))
	eF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(J)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aj = eE
	bc = eF
	bd = eG
	be = eH
	bf = eI
	ca = eJ
	goto a5
bd:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bg
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 24
	ce = 0
	goto f
a6:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cb = eQ
	goto a7
a8:
	m.StepsLeft = b - 1
	eS = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	bg = eS
	goto a9
ba:
	m.StepsLeft = b - 1
	eU = Fn3843(m, aj, bc, bd, be, bf, bg)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bd
	}
	cd = eU
	goto bb
bc:
	ce = cd
	goto f
C:
	L = 0
	e9 = m.G1
	if e9 == 2 {
		goto be
	}
	cf = L
	cg = L
	ch = L
	bj = L
	al = L
bf:
	fj = m.G1
	if fj == 2 {
		goto bg
	}
	am = L
bh:
	fq = m.G1
	if fq == 0 {
		goto bi
	}
	Y = cf
	an = cg
	ao = ch
bj:
	fu = m.G1
	if an != 0 {
		goto bk
	}
	cj = 1
bl:
	if cj != 0 {
		goto bm
	}
	ap = Y
bn:
	fz = m.G1
	if fz == 0 {
		goto bo
	}
	aq = an
bp:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(am == 1) != 0 {
		goto bq
	}
	Z = ap
br:
	fD = m.G1
	if fD == 0 {
		goto bs
	}
	bl = aq
	bm = al
bt:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(am == 2) != 0 {
		goto bu
	}
	cp = bj
bv:
	fH = m.G1
	if fH == 0 {
		goto bw
	}
bx:
	cq = Z
by:
	fI = m.G1
	if fI == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cs = 1
	fS = m.G1
	if fS == cs {
		g = d
		h = B
		i = H
		j = ak
		k = I
		l = bi
		n = t
		o = W
		p = u
		q = cs
		goto a
	}
	c = cr
	goto D
be:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 20
	fd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(X)))
	ff = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cf = fe
	cg = ff
	ch = fg
	bj = fi
	al = fh
	goto bf
c:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = bq
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bn
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bj
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	cr = 0
	goto g
bg:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	am = fp
	goto bh
bi:
	fr = m.G0
	ci = fr - 16
	m.G0 = ci
	fs = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	ft = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	Y = fs
	an = base.B2i32(ft == 0)
	ao = ci
	goto bj
bk:
	cj = fu
	goto bl
bm:
	fv = m.G1
	ck = 0
	if base.B2i32(fv == ck)|base.B2i32(am == ck) != 0 {
		goto bA
	}
	bk = Y
bB:
	fy = m.G1
	if fy == 0 {
		cq = bk
		goto by
	}
	ap = bk
	goto bn
bA:
	m.StepsLeft = b - 1
	fw = Fn4463(m, Y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		bn = Y
		bo = an
		bp = al
		bq = 0
		goto c
	}
	bk = fw
	goto bB
bo:
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cl
	aq = cl
	goto bp
bq:
	m.StepsLeft = b - 1
	fB = Fn4462(m, aq, ap, 7, 24)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fC = m.G1
	if fC == cm {
		bn = ap
		bo = aq
		bp = al
		bq = cm
		goto c
	}
	Z = fB
	goto br
bs:
	cn = Z + 20
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = Z + 12
	*(*int64)(unsafe.Add(a, uint32(co))) = 0
	bl = cn
	bm = co
	goto bt
bu:
	m.StepsLeft = b - 1
	fF = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bn = Z
		bo = bl
		bp = bm
		bq = 2
		goto c
	}
	cp = fF
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = cp
	goto bx
bz:
	m.G0 = ao + 16
	cr = cq
	goto g
E:
	br = 0
	fU = m.G1
	if fU == 2 {
		goto bC
	}
	bs = br
	cu = br
bD:
	f1 = m.G1
	if f1 != 0 {
		goto bE
	}
	bt = 0
bF:
	f2 = m.G1
	f3 = m.G1
	if f3 == 2 {
		goto bG
	}
	cv = br
bH:
	if base.B2i32(f2 == 0)|base.B2i32(cv == 0) != 0 {
		goto bI
	}
	bu = bs
bJ:
	gc = m.G1
	if gc == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gp = m.G1
	if gp == 1 {
		g = d
		h = B
		i = H
		j = ak
		k = I
		l = c
		n = t
		o = W
		p = u
		q = 2
		goto a
	}
	C = cy
	goto F
bC:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 8
	fY = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	bs = f0
	cu = fZ
	goto bD
bL:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = bt
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bs
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 8
	cy = 0
	goto h
bE:
	bt = cu
	goto bF
bG:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	cv = f9
	goto bH
bI:
	m.StepsLeft = b - 1
	ga = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto bL
	}
	bu = ga
	goto bJ
bK:
	if bu < 0 {
		bv = bt
		goto i
	}
	cw = bu & 16777215
	gd = *(*int32)(unsafe.Add(a, _consts[61]))
	if gd <= cw {
		bv = 0
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cw<<4)+uint32(_consts[62])))
	bv = ge
i:
	cy = bv
	goto h
G:
	gr = *(*int32)(unsafe.Add(a, _consts[47]))
	ar = gr
	goto H
I:
	if ar != 0 {
		cR = ar
		goto M
	}
	as = v + 12
	goto J
K:
	ab = 0
	gu = m.G1
	if gu == 2 {
		goto bM
	}
	au = as
	cz = ab
	cA = ab
	cB = ab
bN:
	gD = m.G1
	if gD == 2 {
		goto bO
	}
	cC = ab
bP:
	gK = m.G1
	if gK == 0 {
		goto bQ
	}
	cI = ab
	aw = cz
	cJ = cA
	ax = cB
bR:
	gO = m.G1
	if gO == 0 {
		goto bS
	}
	by = cJ
bT:
	gR = m.G1
	cQ = 0
	if base.B2i32(gR == cQ)|base.B2i32(cC == cQ) != 0 {
		goto bU
	}
j:
	gT = m.G1
	if gT == 0 {
		goto bV
	}
k:
	g3 = m.G1
	if g3 == 1 {
		g = d
		h = B
		i = H
		j = as
		k = I
		l = c
		n = t
		o = C
		p = u
		q = 3
		goto a
	}
	goto L
bM:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 16
	gy = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(at)))
	gA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = gz
	cz = gC
	cA = gA
	cB = gB
	goto bN
bW:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aw
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	goto k
bO:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cC = gJ
	goto bP
bQ:
	gL = m.G0
	bw = gL - 16
	m.G0 = bw
	cD = *(*int32)(unsafe.Add(a, _consts[48]))
	cE = *(*int32)(unsafe.Add(a, _consts[47]))
	if cE != 0 {
		av = cE
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = cF
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	if cH == cG {
		av = cG
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	av = gM
l:
	gN = *(*int32)(unsafe.Add(a, uint32(cD+44)))
	cI = base.B2i32(av != gN)
	aw = bw
	cJ = av
	ax = cD
	goto bR
bS:
	if cI == 0 {
		goto bX
	}
	cM = *(*int32)(unsafe.Add(a, _consts[47]))
	if cM != 0 {
		bx = cM
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cN
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(cN+28)))
	if cP == cO {
		bx = cO
		goto m
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	bx = gQ
m:
	by = bx
	goto bT
bX:
	cK = ax + 48
	gP = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = gP + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	*(*int32)(unsafe.Add(a, uint32(au))) = cL
	goto j
bU:
	m.StepsLeft = b - 1
	Fn9086(m, by, ax, au)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto bW
	}
	goto j
bV:
	m.G0 = aw + 16
	goto k
N:
	cS = *(*int32)(unsafe.Add(a, _consts[63]))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bz = cT
	az = base.B2i32(cT == 0)
	aA = cS
	goto O
P:
	if az != 0 {
		dj = B
		dk = bz
		dl = az
		dm = aA
		goto aj
	}
	cU = aA + 4
	goto Q
S:
	cX = 61
	m.StepsLeft = b - 1
	cY = Fn9834(m, x, cX)
	a = m.M
	b = m.StepsLeft
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if g7 == cX {
		goto bY
	}
	bA = 0
bZ:
	aB = base.B2i32(bA == 0)
	D = bA
	goto T
bY:
	bA = cY
	goto bZ
U:
	if aB != 0 {
		bM = aB
		bN = D
		goto ag
	}
	aC = D - x
	goto V
W:
	bB = 0
	ha = m.G1
	if ha == 2 {
		goto b0
	}
	aE = x
	bC = aC
	cZ = bB
	c0 = bB
b1:
	hj = m.G1
	if hj == 2 {
		goto b2
	}
	c1 = bB
b3:
	hq = m.G1
	if hq == 0 {
		goto b4
	}
	bD = cZ
	bE = c0
b5:
	ht = m.G1
	c2 = 0
	if base.B2i32(ht == c2)|base.B2i32(c1 == c2) != 0 {
		goto b6
	}
	c3 = aE
b7:
	hw = m.G1
	if hw == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hG = m.G1
	if hG == 1 {
		g = d
		h = aC
		i = x
		j = D
		k = A
		l = c
		n = t
		o = C
		p = u
		q = 4
		goto a
	}
	aG = c4
	goto X
b0:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 16
	he = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(aD)))
	hg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = hf
	bC = hg
	cZ = hi
	c0 = hh
	goto b1
b9:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bD
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 16
	c4 = 0
	goto n
b2:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	c1 = hp
	goto b3
b4:
	hr = *(*int32)(unsafe.Add(a, _consts[64]))
	hs = *(*int32)(unsafe.Add(a, _consts[23]))
	bD = hs
	bE = hr
	goto b5
b6:
	m.StepsLeft = b - 1
	hu = Fn7527(m, bD, aE, bC, bE)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto b9
	}
	c3 = hu
	goto b7
b8:
	c4 = c3
	goto n
Y:
	m.StepsLeft = b - 1
	hI = Fn3077(m, c, aG)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		g = d
		h = aG
		i = x
		j = D
		k = A
		l = c
		n = t
		o = C
		p = u
		q = 5
		goto a
	}
	aH = hI
	goto Z
aa:
	aI = D
	goto ab
ac:
	aJ = 0
	hM = m.G1
	if hM == 2 {
		goto ca
	}
	aL = aI
	bF = aJ
	bG = aJ
	bH = aJ
cb:
	hV = m.G1
	if hV == 2 {
		goto cc
	}
	bI = aJ
cd:
	h2 = m.G1
	if h2 == 0 {
		goto ce
	}
	aM = aL
cf:
	h4 = m.G1
	c5 = 0
	if base.B2i32(h4 == c5)|base.B2i32(bI == c5) != 0 {
		goto cg
	}
ch:
	h6 = m.G1
	if h6 == 0 {
		goto ci
	}
	ac = aM
cj:
	h7 = m.G1
	if h7 == 0 {
		goto ck
	}
	bJ = bF
	bK = bG
	bL = bH
cl:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(bI == 1) != 0 {
		goto cm
	}
	c8 = ac
cn:
	ie = m.G1
	if ie == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ip = m.G1
	if ip == 1 {
		g = d
		h = aH
		i = x
		j = aI
		k = A
		l = c
		n = t
		o = C
		p = u
		q = 6
		goto a
	}
	aO = de
	goto ad
ca:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 16
	hQ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(aK)))
	hS = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = hR
	bF = hU
	bG = hS
	bH = hT
	goto cb
p:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = dd
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = c9
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = da
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 16
	de = 0
	goto o
cc:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	bI = h1
	goto cd
ce:
	if aL != 0 {
		ac = aL
		goto cj
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[17]))
	aM = h3
	goto cf
cg:
	c6 = 0
	m.StepsLeft = b - 1
	Fn3993(m, aM, 16845420, c6)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		c9 = aM
		da = bF
		db = bG
		dc = bH
		dd = c6
		goto p
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	h8 = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	h9 = Fn9840(m, ac)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, _consts[64]))
	bJ = h9
	bK = ia
	bL = h8
	goto cl
cm:
	m.StepsLeft = b - 1
	ic = Fn7527(m, bL, ac, bJ, bK)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	id = m.G1
	if id == c7 {
		c9 = ac
		da = bJ
		db = bK
		dc = bL
		dd = c7
		goto p
	}
	c8 = ic
	goto cn
co:
	de = c8
	goto o
ae:
	m.StepsLeft = b - 1
	ir = Fn3077(m, c, aO)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		g = d
		h = aH
		i = x
		j = aO
		k = A
		l = c
		n = t
		o = C
		p = u
		q = 7
		goto a
	}
	df = ir
	goto af
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	dg = A + 4
	if bO != 0 {
		cV = bM
		x = bO
		cW = bN
		A = dg
		goto R
	}
	dh = bO
	di = dg
	goto ai
ak:
	dn = 0
	iv = *(*int32)(unsafe.Add(a, _consts[47]))
	if iv == dn {
		goto cp
	}
cq:
	dp = 0
	f = c + 12
	dq = dn
	y = c + 20
	goto al
cp:
	aP = *(*int32)(unsafe.Add(a, _consts[48]))
	iw = *(*int32)(unsafe.Add(a, uint32(aP+184)))
	ix = *(*int32)(unsafe.Add(a, uint32(aP+44)))
	if iw == ix {
	}
	bP = aP + 48
	iy = *(*int32)(unsafe.Add(a, uint32(bP)))
	do = iy - 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = do
	*(*int32)(unsafe.Add(a, uint32(v+12))) = do
	iz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if iz == 0 {
		goto cr
	}
cs:
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(aP+44))) = 0
	goto cs
an:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = dt & 8192
	P = dt
	goto ao
ap:
	if bQ == 0 {
		goto ct
	}
	dv = base.B2i32(uint32(z) < uint32(int32(uint32(P)>>15)&127))
	if uint32(z) < uint32(int32(uint32(P)>>15)&127) {
		ae = z
		a3 = f
		G = N
		a4 = dv
		S = O
		goto d
	}
	dw = f
	dx = dv
cu:
	aQ = dw
	aR = dx
	goto aq
ct:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	iC = base.B2i32(du <= z)
	if du <= z {
		dw = iC
		dx = P
		goto cu
	}
	iD = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = z
	a3 = iD
	G = N
	a4 = P
	S = O
	goto d
ar:
	m.StepsLeft = b - 1
	iF = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		g = d
		h = z
		i = aQ
		j = f
		k = N
		l = c
		n = aR
		o = O
		p = y
		q = 8
		goto a
	}
	bR = iF
	goto as
at:
	aS = bR
	goto au
av:
	if aS != 0 {
		dF = aS
		dG = aQ
		dH = N
		dI = aR
		dJ = O
		goto aD
	}
	dy = 0
	dz = 4
	aT = c + 20
	goto aw
ay:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&8192 == 0 {
		goto cv
	}
	iM = base.B2i32(int32(uint32(aV)>>15)&127 <= E)
	if int32(uint32(aV)>>15)&127 <= E {
		U = d
		goto b
	}
	dC = f
	dD = iM
cw:
	dE = dC + aU - 4
	jT = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(v))) = jT
	bS = dE
	aW = aU + 8
	aX = dD
	goto az
cv:
	iK = *(*int32)(unsafe.Add(a, uint32(f)))
	if iK <= E {
		U = d
		goto b
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aT)))
	dC = iL
	dD = aV
	goto cw
aA:
	m.StepsLeft = b - 1
	iO = Fn8779(m, 2, v)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		g = d
		h = bS
		i = E
		j = f
		k = aW
		l = c
		n = aX
		o = aT
		p = y
		q = 9
		goto a
	}
	bT = iO
	goto aB
aC:
	dA = bT
	E = E + 2
	aU = aW
	dB = aX
	goto ax
aE:
	dK = 0
	dL = 4
	ad = c + 20
	goto aF
aH:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if dO&8192 == 0 {
		goto cx
	}
	if int32(uint32(dO)>>15)&127 <= F {
		U = d
		goto b
	}
	dP = f
cy:
	dQ = dP + Q
	iV = *(*int32)(unsafe.Add(a, uint32(dQ-4)))
	iW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aY = iW
	R = iV
	goto aI
cx:
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if iT <= F {
		U = d
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ad)))
	dP = iU
	goto cy
aJ:
	dR = 0
	iY = m.G1
	if iY == 2 {
		goto cz
	}
	aZ = aY
	dT = dR
cA:
	i5 = m.G1
	if i5 == 2 {
		goto cB
	}
	dU = dR
cC:
	jc = m.G1
	if jc == 0 {
		goto cD
	}
	a1 = dT
cE:
	je = m.G1
	dV = 0
	if base.B2i32(je == dV)|base.B2i32(dU == dV) != 0 {
		goto cF
	}
	dW = aZ
cG:
	jh = m.G1
	if jh == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jr = m.G1
	if jr == 1 {
		g = d
		h = aY
		i = F
		j = f
		k = Q
		l = c
		n = R
		o = ad
		p = y
		q = 10
		goto a
	}
	a2 = dY
	goto aK
cz:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 8
	i2 = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(dS)))
	i4 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	aZ = i3
	dT = i4
	goto cA
cI:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = 0
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = a1
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 8
	dY = 0
	goto q
cB:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	dU = jb
	goto cC
cD:
	jd = m.G0
	a0 = jd - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0))) = R
	a1 = a0
	goto cE
cF:
	m.StepsLeft = b - 1
	jf = Fn3065(m, 2, a1)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		goto cI
	}
	dW = jf
	goto cG
cH:
	m.G0 = a1 + 16
	dY = dW
	goto q
aL:
	m.StepsLeft = b - 1
	jt = Fn8777(m, a2)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		g = d
		h = a2
		i = F
		j = f
		k = Q
		l = c
		n = R
		o = ad
		p = y
		q = 11
		goto a
	}
	bU = jt
	goto aM
aN:
	dM = bU
	F = F + 2
	Q = Q + 8
	dN = R
	goto aG
aO:
	jx = *(*int32)(unsafe.Add(a, uint32(a3+G)))
	a5 = jx
	goto aP
aQ:
	m.StepsLeft = b - 1
	jz = Fn4806(m, a5, S)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		g = d
		h = ae
		i = a5
		j = f
		k = G
		l = c
		n = a4
		o = S
		p = y
		q = 12
		goto a
	}
	T = jz
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jC&32 != 0 {
		goto cJ
	}
	jD = *(*int32)(unsafe.Add(a, uint32(y)))
	dZ = jD
cK:
	*(*int32)(unsafe.Add(a, uint32(dZ+G))) = T
	a6 = base.B2i32(T == 0)
	goto aT
cJ:
	dZ = f
	goto cK
aU:
	if a6 != 0 {
		bX = a6
		goto e
	}
	bV = T & 3
	if bV != 0 {
		bX = bV
		goto e
	}
	bW = bV
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4467(m, c, T)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		g = d
		h = ae
		i = T
		j = f
		k = G
		l = c
		n = bW
		o = S
		p = y
		q = 13
		goto a
	}
	goto aX
aY:
	d0 = v + 12
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d0
	jI = *(*int32)(unsafe.Add(a, uint32(d0)))
	z = ae + 1
	dr = jI
	N = G + 4
	ds = bX
	O = S
	goto am
aZ:
	m.G0 = v + 16
	m.StepsLeft = b
	return U
}
func Fn5242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cJ, cK, cL, cM, cN, h, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, e, ai, Q, y, d, bk, bl, bm, w, f, cY, cZ, c0, c1, c2 int32
	var c3, c4, g, c5, bn, aR, bo, c, aj, aS, c6, bp, aT, c7, c8, c9 int32
	var da, db, aU, dc, dd, de, i, bq, br, df, dg, dh, di, dj, dk, dl int32
	var R, dm, dn, bs, ak, F, do, dp, dq, S, dr, bt, ds, bu, dt, du int32
	var aV, dv, T, dw, bv, dx, bw, dy, aW, dz, al, dA, dB, dC, bx, dD int32
	var dE, by, am, bz, dF, dG, dH, bA, dI, an, ao, ap, dJ, dK, dL, dM int32
	var dN, dO, aX, dP, dQ, dR, bB, dS, U, dT, bC, bD, bE, bF, bG, aY int32
	var aZ, aq, dU, dV, ar, dW, dX, bH, dY, z, dZ, G, bI, as, a0, A int32
	var d0, d1, d2, d3, d4, d5, d6, d7, at, d8, d9, ea, eb, ec, ed, ee int32
	var ef, bJ, eg, eh, bK, ei, ej, ek, el, em, en, bL, eo, ep, eq, er int32
	var es, bM, et, x, eu, V, a1, bN, ev, au, bO, bP, bQ, bR, bS, bT int32
	var j, B, ew, a2, bU, bV, av, H, I, ex, bW, bX, bY, aw, ey, a3 int32
	var ez, eA, eB, eC, eD, bZ, eE, eF, J, b0, eG, eH, eI, eJ, eK, eL int32
	var eM, a4, eN, b1, ax, b2, eO, ay, eP, b3, eQ, eR, a5, eS, W, b4 int32
	var eT, eU, a6, eV, eW, b5, eX, b6, eY, b7, b8, b9, eZ, e0, e1, e2 int32
	var e3, e4, ca, e5, e6, e7, a7, e8, az, e9, cb, cc, X, Y, Z, fa int32
	var fb, cd, ce, a8, K, L, a9, fc, fd, ba, aa, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, fe, cp, ff, cq, aA, aB, ab, bb, bc, bd, be int32
	var fg, fh, aC, aD, C, ac, N, D, fi, fj, fk, cr, aE, O, aF, fl int32
	var cs, bf, bg, fm, fn, fo, fp, fq, fr, fs, ft, aG, fu, fv, fw, fx int32
	var fy, fz, fA, fB, ct, cu, fC, fD, cv, fE, fF, fG, fH, fI, fJ, cw int32
	var fK, fL, fM, fN, fO, cx, fP, cy, bh, P, fQ, fR, fS, cz, ad, ae int32
	var af, fT, fU, fV, ag, fW, cA, aH, aI, fX, fY, fZ, bi, f0, aJ, aK int32
	var aL, aM, aN, ah, aO, aP, aQ, f1, f2, f3, cB, cC, cD, cE, cF, bj int32
	var cG, cH, cI, f4, f5, f6, k, l, n, o, p, q, r, s, t, u int32
	var f7, f8, f9, ga, gb, gc, v, gd, ge, gf int32
	E = 0
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	e = l0
	ai = l1
	Q = l2
	y = l3
	d = l4
	bk = E
	bl = E
	bm = E
	w = E
	f = E
n:
	cY = m.G1
	if cY == 2 {
		goto o
	}
	g = E
p:
	c5 = m.G1
	if c5 == 0 {
		goto q
	}
	c = bk
	aj = bl
	aS = bm
r:
	c6 = m.G1
	bp = 0
	if base.B2i32(c6 == bp)|base.B2i32(g == bp) != 0 {
		goto s
	}
	U = aj
t:
	dT = m.G1
	if dT == 0 {
		goto u
	}
	aY = ai
	aZ = Q
	aq = aS
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	ar = aY
x:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	z = U
z:
	dZ = m.G1
	if dZ == 0 {
		goto A
	}
	as = ar
	a0 = aZ
	A = aq
B:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	x = y
D:
	eu = m.G1
	if eu == 0 {
		goto E
	}
	bS = as
	bT = a0
	j = z
	B = w
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	av = bS
	H = bT
	I = x
H:
	ex = m.G1
	if ex == 0 {
		goto I
	}
	aw = av
J:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	az = I
L:
	e9 = m.G1
	if e9 == 0 {
		goto M
	}
	X = aw
	Y = az
	Z = j
b:
	fa = m.G1
	if fa != 0 {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(B)))
	cd = 1
	ce = fb
O:
	a8 = Y
	K = Z
	L = cd
	a9 = ce
P:
	fc = m.G1
	if fc == 0 {
		goto Q
	}
	cg = H
	ch = L
	ci = f
R:
	cj = a9
	ck = cg
	cl = a8
	cm = K
	cn = ch
	co = ci
S:
	fe = m.G1
	if fe == 0 {
		goto T
	}
	cq = cn
U:
	aA = cj
	aB = ck
	ab = cl
	bb = cm
	bc = cq
	bd = B
	be = co
e:
	fg = m.G1
	if fg == 0 {
		goto V
	}
	aC = aA
	aD = aB
	C = bb
	ac = bc
	N = bd
	D = be
W:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
Y:
	fk = m.G1
	if fk == 0 {
		goto Z
	}
	aE = aC
	O = aD
	aF = ab
aa:
	fl = m.G1
	if fl == 0 {
		goto ab
	}
	bg = aE
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	cy = aF
ae:
	bh = bg
	P = cy
f:
	fQ = m.G1
	if fQ == 0 {
		goto af
	}
	ad = bh
	ae = O
	af = ac
ag:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	ag = N
ai:
	fW = m.G1
	if fW == 0 {
		goto aj
	}
	aH = e
	aI = d
ak:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
	bi = ad
am:
	f0 = m.G1
	if f0 == 0 {
		goto an
	}
	aJ = aH
	aK = bi
	aL = ae
	aM = P
	aN = aI
	ah = C
	aO = af
	aP = ag
	aQ = D
g:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 8) != 0 {
		goto ao
	}
ap:
	f3 = m.G1
	if f3 == 0 {
		goto aq
	}
	cB = aJ
	cC = aK
	cD = aL
	cE = aM
	cF = aN
	bj = ah
	cG = aO
	cH = aP
	cI = aQ
ar:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(g == 9) != 0 {
		goto as
	}
at:
	f6 = m.G1
	if f6 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 40
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = cO
	ai = cX
	Q = cP
	y = cQ
	d = cR
	bk = cS
	bl = cT
	bm = cU
	w = cV
	f = cW
	goto n
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = u
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 40
	m.StepsLeft = b
	return
o:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	g = c4
	goto p
q:
	bn = m.G0
	aR = bn - 48
	m.G0 = aR
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bo
	c = aR
	aj = bo
	aS = bn
	goto r
s:
	aT = 0
	c7 = m.G1
	if c7 == 2 {
		goto av
	}
	i = aj
	bq = aT
	br = aT
aw:
	df = m.G1
	if df == 2 {
		goto ax
	}
	R = aT
ay:
	dm = m.G1
	if dm == 0 {
		goto az
	}
	ak = bq
	F = br
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	S = ak
aC:
	dr = m.G1
	if S != 0 {
		goto aD
	}
	bt = 1
aE:
	if bt != 0 {
		goto aF
	}
	T = S
aG:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(R == 1) != 0 {
		goto aH
	}
	aW = i
aI:
	dz = m.G1
	if dz == 0 {
		goto aJ
	}
	al = aW
aK:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(R == 2) != 0 {
		goto aL
	}
	bx = al
aM:
	dD = m.G1
	if dD == 0 {
		goto aN
	}
	by = bx
aO:
	am = by
	bz = T
aP:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(R == 3) != 0 {
		goto aQ
	}
	bA = am
aR:
	dI = m.G1
	if dI == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dS = m.G1
	if dS == 1 {
		k = e
		l = ai
		n = Q
		o = y
		p = d
		q = aj
		r = aS
		s = w
		t = f
		u = 0
		goto a
	}
	U = bB
	goto t
av:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(aU)))
	dd = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	i = dc
	bq = de
	br = dd
	goto aw
c:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = ap
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = an
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = F
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bB = 0
	goto h
ax:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	R = dl
	goto ay
az:
	dn = m.G0
	bs = dn - 16
	m.G0 = bs
	ak = base.B2i32(i == 0)
	F = bs
	goto aA
aB:
	if ak != 0 {
		goto i
	}
	if i&3 != 0 {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if dp&31 == 5 {
		am = i
		bz = ak
		goto aP
	}
i:
	dq = *(*int32)(unsafe.Add(a, _consts[65]))
	S = dq
	goto aC
aD:
	bt = dr
	goto aE
aF:
	ds = m.G1
	bu = 0
	if base.B2i32(ds == bu)|base.B2i32(R == bu) != 0 {
		goto aT
	}
	aV = S
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
aW:
	T = aV
	goto aG
aT:
	m.StepsLeft = b - 1
	dt = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		an = i
		ao = S
		ap = 0
		goto c
	}
	aV = dt
	goto aU
aV:
	*(*int32)(unsafe.Add(a, _consts[65])) = aV
	goto aW
aH:
	bv = 0
	m.StepsLeft = b - 1
	dx = Fn8763(m, i, T, bv, bv, i)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dy = m.G1
	if dy == bw {
		an = i
		ao = T
		ap = bw
		goto c
	}
	aW = dx
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aW
	al = F + 12
	goto aK
aL:
	m.StepsLeft = b - 1
	dB = Fn7606(m, al)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		an = al
		ao = T
		ap = 2
		goto c
	}
	bx = dB
	goto aM
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	by = dE
	goto aO
aQ:
	m.StepsLeft = b - 1
	dG = Fn4283(m, am)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		an = am
		ao = bz
		ap = 3
		goto c
	}
	bA = dG
	goto aR
aS:
	m.G0 = F + 16
	bB = bA
	goto h
u:
	bC = 8
	bD = c + bC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(bD))) = U
	bE = 4
	bF = d + bE
	bG = Q + bE
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	*(*int32)(unsafe.Add(a, uint32(d))) = ai - 1
	*(*int32)(unsafe.Add(a, uint32(d+bC))) = 0
	aY = base.B2i32(y != 2)
	aZ = bG
	aq = bF
	goto v
w:
	if aY != 0 {
		dV = *(*int32)(unsafe.Add(a, _consts[66]))
		ar = dV
		goto x
	}
	aA = 134217729
	aB = 877
	ab = 2
	bb = U
	bc = aq
	bd = w
	be = f
	goto e
y:
	m.StepsLeft = b - 1
	dX = Fn4760(m, y, ar)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dY = m.G1
	if dY == bH {
		k = e
		l = ar
		n = aZ
		o = y
		p = d
		q = U
		r = aq
		s = w
		t = f
		u = bH
		goto a
	}
	z = dX
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	G = 2
	bI = base.B2i32(z == G)
	if z == G {
		aA = G
		aB = G
		ab = y
		bb = z
		bc = bI
		bd = w
		be = f
		goto e
	}
	as = G
	a0 = G
	A = bI
	goto B
C:
	d1 = m.G1
	if d1 == 2 {
		goto aX
	}
	at = z
aY:
	d8 = m.G1
	d9 = m.G1
	if d9 == 2 {
		goto aZ
	}
	bJ = 0
a0:
	if base.B2i32(d8 == 0)|base.B2i32(bJ == 0) != 0 {
		goto a1
	}
	bK = at
a2:
	ei = m.G1
	if ei == 0 {
		bM = bK
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	et = m.G1
	if et == 1 {
		k = e
		l = as
		n = a0
		o = y
		p = d
		q = z
		r = A
		s = w
		t = f
		u = 2
		goto a
	}
	x = bM
	goto D
aX:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	at = d7
	goto aY
a3:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bL
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = at
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + bL
	bM = 0
	goto j
aZ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bJ = ef
	goto a0
a1:
	m.StepsLeft = b - 1
	eg = Fn6094(m, at, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto a3
	}
	bK = eg
	goto a2
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V&8192 == 0 {
		goto a4
	}
	au = int32(uint32(V)>>15) & 127
	bO = base.B2i32(4 <= uint32(au))
	if 4 <= uint32(au) {
		aJ = e
		aK = bO
		aL = V
		aM = x
		aN = d
		ah = au
		aO = A
		aP = w
		aQ = f
		goto g
	}
	bP = bO
	bQ = au
	bR = x + 12
a5:
	bS = bP
	bT = V
	j = bQ
	B = bR
	goto F
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if 3 < uint32(a1) {
		aJ = e
		aK = as
		aL = V
		aM = x
		aN = d
		ah = a1
		aO = A
		aP = w
		aQ = f
		goto g
	}
	bN = x + 20
	ev = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = bN
	bQ = a1
	bR = ev
	goto a5
G:
	if j != 0 {
		bU = 2
		bV = *(*int32)(unsafe.Add(a, uint32(B+j<<(uint(bU)%32)-4)))
		av = base.B2i32(bV == 0)
		H = bV
		I = bU
		goto H
	}
	a2 = 2
	cj = a2
	ck = a2
	cl = a2
	cm = j
	cn = A
	co = f
	goto S
I:
	if av != 0 {
		X = av
		Y = I
		Z = j
		goto b
	}
	bW = H & 3
	if bW != 0 {
		X = bW
		Y = I
		Z = j
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	bY = base.B2i32(bX&31 != 8)
	if bX&31 != 8 {
		X = bY
		Y = I
		Z = j
		goto b
	}
	aw = bY
	goto J
K:
	a3 = 0
	ez = m.G1
	if ez == 2 {
		goto a6
	}
	J = H
	b0 = a3
a7:
	eG = m.G1
	if eG == 2 {
		goto a8
	}
	a4 = a3
a9:
	eN = m.G1
	if eN == 0 {
		goto ba
	}
	ax = b0
	b2 = a3
bb:
	eO = m.G1
	if eO == 0 {
		goto bc
	}
	ay = ax
bd:
	eP = m.G1
	b3 = 0
	if base.B2i32(eP == b3)|base.B2i32(a4 == b3) != 0 {
		goto be
	}
	a5 = J
bf:
	eS = m.G1
	if eS == 0 {
		goto bg
	}
	W = a5
	b4 = ay
bh:
	eT = m.G1
	if eT == 0 {
		goto bi
	}
	a6 = b4
bj:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(a4 == 1) != 0 {
		goto bk
	}
	b6 = W
bl:
	eY = m.G1
	if eY == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e8 = m.G1
	if e8 == 1 {
		k = e
		l = aw
		n = H
		o = I
		p = d
		q = j
		r = A
		s = B
		t = f
		u = 3
		goto a
	}
	az = a7
	goto L
a6:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eF = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	J = eE
	b0 = eF
	goto a7
k:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = b9
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	a7 = 0
	goto d
a8:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a4 = eM
	goto a9
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = b1
	b2 = b1 & 32768
	goto bb
bc:
	if b2 != 0 {
		W = J
		b4 = ax
		goto bh
	}
	ay = int32(uint32(ax)>>16) & 15
	goto bd
be:
	m.StepsLeft = b - 1
	eQ = Fn4745(m, J, ay)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		b7 = J
		b8 = ay
		b9 = 0
		goto k
	}
	a5 = eQ
	goto bf
bg:
	a7 = a5
	goto d
bi:
	eU = *(*int32)(unsafe.Add(a, uint32(W+28)))
	a6 = eU
	goto bj
bk:
	m.StepsLeft = b - 1
	eW = Fn4745(m, W, a6)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eX = m.G1
	if eX == b5 {
		b7 = W
		b8 = a6
		b9 = b5
		goto k
	}
	b6 = eW
	goto bl
bm:
	a7 = b6
	goto d
M:
	cb = j - 1
	if cb != 0 {
		X = aw
		Y = az
		Z = cb
		goto b
	}
	cc = 0
	a8 = az
	K = cc
	L = cc
	a9 = 2
	goto P
N:
	cd = A
	ce = X
	goto O
Q:
	if uint32(K) <= uint32(L) {
		goto bn
	}
	fd = *(*int32)(unsafe.Add(a, uint32(B+L<<2)))
	ba = fd
	aa = L + 1
bo:
	cf = base.B2i32(aa != K)
	if aa != K {
		cB = e
		cC = a9
		cD = ba
		cE = a8
		cF = d
		bj = K
		cG = cf
		cH = B
		cI = aa
		goto ar
	}
	cg = ba
	ch = cf
	ci = aa
	goto R
bn:
	ba = 2
	aa = L
	goto bo
T:
	cp = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	ff = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = ff
	goto U
V:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	aC = c + 40
	aD = c + 36
	C = fh
	ac = c + 32
	N = c + 12
	D = c + 28
	goto W
X:
	m.StepsLeft = b - 1
	Fn5066(m, aC, aD, ab, ac, D, N)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = e
		l = aC
		n = aD
		o = ab
		p = d
		q = C
		r = ac
		s = N
		t = D
		u = 4
		goto a
	}
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = base.B2i32(cr == 2)
	O = cr
	aF = 438
	goto aa
ab:
	if aE != 0 {
		bh = aE
		P = aF
		goto f
	}
	cs = 0
	bf = base.B2i32(O&1 == cs)
	if bf != cs {
		bg = bf
		goto ac
	}
	bh = bf
	P = O >> 1
	goto f
ad:
	fn = m.G1
	if fn == 2 {
		goto bp
	}
	aG = O
bq:
	fu = m.G1
	fv = m.G1
	if fv == 2 {
		goto br
	}
	ct = 0
bs:
	if base.B2i32(fu == 0)|base.B2i32(ct == 0) != 0 {
		goto bt
	}
	cv = aG
bu:
	fE = m.G1
	if fE == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fP = m.G1
	if fP == 1 {
		k = e
		l = bg
		n = O
		o = aF
		p = d
		q = C
		r = ac
		s = N
		t = D
		u = 5
		goto a
	}
	cy = cx
	goto ae
bp:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aG = ft
	goto bq
bw:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = cu
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cw = 4
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + cw
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = aG
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + cw
	cx = 0
	goto l
br:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	ct = fB
	goto bs
bt:
	cu = 0
	m.StepsLeft = b - 1
	fC = Fn5926(m, aG, cu)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bw
	}
	cv = fC
	goto bu
bv:
	cx = cv
	goto l
af:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cz
	ad = fS
	ae = fR
	af = cz
	goto ag
ah:
	m.StepsLeft = b - 1
	fU = Fn4459(m, af, e, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		k = e
		l = ad
		n = ae
		o = P
		p = d
		q = C
		r = af
		s = N
		t = D
		u = 6
		goto a
	}
	ag = fU
	goto ai
aj:
	cA = 12
	*(*int32)(unsafe.Add(a, uint32(ag+cA))) = 0
	aH = d + 8
	aI = c + cA
	goto ak
al:
	m.StepsLeft = b - 1
	fY = Fn5070(m, ag, C, ad, ae, aI, P)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		k = aH
		l = ad
		n = ae
		o = P
		p = aI
		q = C
		r = af
		s = ag
		t = D
		u = 7
		goto a
	}
	bi = fY
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi
	m.G0 = c + 48
	m.StepsLeft = b
	return
ao:
	m.StepsLeft = b - 1
	Fn8601(m, ah, 0, 3)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		k = aJ
		l = aK
		n = aL
		o = aM
		p = aN
		q = ah
		r = aO
		s = aP
		t = aQ
		u = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn8601(m, bj, 0, 2)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		k = cB
		l = cC
		n = cD
		o = cE
		p = cF
		q = bj
		r = cG
		s = cH
		t = cI
		u = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5274(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cj, ck, cl, cm, cn, J, co, cp, cq, cr, cs, ct, d, bh, Y int32
	var s, bi, c, cu, cv, cw, cx, cy, cz, cA, f, cB, cC, bj, cD, O int32
	var e, cE, bk, cF, bl, cG, cH, q, cI, P, cJ, K, cK, cL, cM, Z int32
	var cN, cO, bm, cP, z, cQ, bn, ar, bo, as, aa, at, cR, cS, cT, t int32
	var cU, cV, bp, au, bq, av, br, aw, cW, cX, ab, cY, cZ, c0, A, c1 int32
	var bs, ax, bt, ay, bu, az, c2, c3, ac, c4, c5, c6, B, c7, bv, aA int32
	var bw, aB, u, aC, c8, c9, da, v, db, dc, Q, aD, bx, aE, ad, aF int32
	var dd, de, df, w, dg, aG, aH, dh, by, bz, aI, bA, aJ, r, di, dj int32
	var ae, dk, dl, dm, C, dn, bB, aK, aL, bC, aM, af, aN, do, dp, dq int32
	var x, dr, aO, ds, bD, bE, aP, ag, aQ, dt, du, dv, D, dw, aR, dx int32
	var aS, ah, aT, aU, aV, dy, bF, bG, bH, bI, p, g, h, i, dz, ai int32
	var dA, dB, aW, aX, aY, aZ, dC, bJ, aj, R, L, S, dD, ak, dE, dF int32
	var E, y, F, G, dG, bK, bL, dH, dI, a0, H, dJ, bM, dK, dL, dM int32
	var dN, dO, bN, dP, dQ, al, bO, dR, dS, dT, dU, dV, dW, dX, bP, dY int32
	var dZ, bQ, T, d0, d1, a1, bR, d2, a2, bS, a3, d3, bT, d4, d5, a4 int32
	var d6, d7, d8, d9, ea, eb, ec, bU, ed, ee, ef, bV, eg, U, eh, ei int32
	var a5, V, ej, ek, W, el, bW, em, a6, en, eo, ep, eq, er, bX, es int32
	var et, bY, bZ, eu, ev, ew, ex, ey, ez, eA, b0, eB, eC, am, eD, a7 int32
	var b1, eE, eF, a8, a9, an, eG, b2, eH, eI, ba, eJ, b3, eK, eL, b4 int32
	var ao, eM, eN, eO, eP, eQ, eR, eS, b5, eT, eU, eV, bb, eW, b6, ap int32
	var eX, b7, eY, eZ, e0, e1, e2, b8, e3, e4, aq, b9, e5, e6, e7, e8 int32
	var e9, fa, fb, ca, fc, fd, cb, X, fe, ff, bc, cc, fg, bd, cd, be int32
	var fh, ce, fi, fj, bf, fk, fl, fm, fn, fo, fp, fq, cf, fr, fs, ft int32
	var cg, fu, ch, bg, fv, fw, ci, fx, j, k, l, n, o, fy, fz, fA int32
	var fB, fC, fD, N, fE, fF, fG int32
	I = 0
	cj = m.G1
	if cj == 2 {
		goto n
	}
	d = l0
	bh = I
	Y = I
	s = I
	bi = I
	c = I
o:
	cu = m.G1
	if cu == 2 {
		goto p
	}
	f = I
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	O = bh
	e = bi
s:
	cE = m.G1
	if O != 0 {
		goto t
	}
	bk = 1
u:
	if bk == 0 {
		aW = O
		aX = Y
		aY = s
		aZ = c
		goto g
	}
	cF = m.G1
	bl = 0
	if base.B2i32(cF == bl)|base.B2i32(f == bl) != 0 {
		goto v
	}
	q = O
w:
	cI = m.G1
	if cI != 0 {
		goto x
	}
	P = q - 1
y:
	cJ = m.G1
	if cJ == 0 {
		goto z
	}
	K = P
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	Z = K
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	z = q
E:
	cQ = m.G1
	if cQ == 0 {
		goto F
	}
	as = z
	aa = Z
	at = s
G:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	t = as
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	av = t
	br = aa
	aw = at
K:
	cW = m.G1
	if cW == 0 {
		goto L
	}
	ab = br
M:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	A = av
O:
	c1 = m.G1
	if c1 == 0 {
		goto P
	}
	ay = A
	bu = ab
	az = aw
Q:
	c2 = m.G1
	if c2 == 0 {
		goto R
	}
	ac = bu
S:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	B = ay
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	aB = B
	u = ac
	aC = az
W:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	v = aB
Y:
	db = m.G1
	if db == 0 {
		goto Z
	}
	aE = v
	ad = aC
	aF = c
aa:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	w = aE
ac:
	dg = m.G1
	if dg == 0 {
		goto ad
	}
	aI = w
	bA = u
	aJ = ad
	r = aF
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	ae = bA
ag:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	C = aI
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	aM = C
	af = ae
	aN = aJ
ak:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	x = aM
am:
	dr = m.G1
	if dr == 0 {
		goto an
	}
	aP = x
	ag = af
	aQ = aN
ao:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	D = aP
aq:
	dw = m.G1
	if dw == 0 {
		goto ar
	}
	ah = D
	aT = ag
	aU = aQ
	aV = r
h:
	dy = m.G1
	if dy == 0 {
		goto as
	}
	bH = ah
	bI = aT
at:
	p = bH
	g = bI
	h = aU
	i = aV
b:
	dz = m.G1
	if dz != 0 {
		goto au
	}
	ai = e + 12
av:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	aW = ai
	aX = g
	aY = h
	aZ = i
g:
	dC = m.G1
	if dC == 0 {
		goto ay
	}
	aj = aW
	R = aX
	L = aY
	S = aZ
d:
	dD = m.G1
	if dD != 0 {
		goto az
	}
	ak = e + 12
aA:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 11) != 0 {
		goto aB
	}
aC:
	E = ak
	y = R
	F = L
	G = S
c:
	dG = m.G1
	if dG == 0 {
		goto aD
	}
	H = y
aE:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 12) != 0 {
		goto aF
	}
	U = F
aG:
	eh = m.G1
	if eh == 0 {
		goto aH
	}
	a5 = E
	V = G
aI:
	ej = m.G1
	if ej == 0 {
		goto aJ
	}
	W = a5
aK:
	el = m.G1
	if W != 0 {
		goto aL
	}
	bW = 1
aM:
	if bW != 0 {
		goto aN
	}
	ap = W
aO:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 14) != 0 {
		goto aP
	}
	ch = ap
aQ:
	bg = ch
aR:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(f == 15) != 0 {
		goto aS
	}
aT:
	ci = H
aU:
	fx = m.G1
	if fx == 0 {
		goto aV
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
	J = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(J)))
	cp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = co
	bh = ct
	Y = cp
	s = cr
	bi = cq
	c = cs
	goto o
a:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = o
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = n
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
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
	f = cA
	goto q
r:
	cC = m.G0
	bj = cC - 16
	m.G0 = bj
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	O = base.B2i32(cD&1 == 0)
	e = bj
	goto s
t:
	bk = cE
	goto u
v:
	m.StepsLeft = b - 1
	cG = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = O
		k = Y
		l = s
		n = c
		o = 0
		goto a
	}
	q = cG
	goto w
x:
	P = Y
	goto y
z:
	switch P {
	case 0:
		aI = q
		bA = P
		aJ = s
		r = c
		goto ae
	case 1:
		aW = q
		aX = P
		aY = s
		aZ = c
		goto g
	default:
	}
	K = q - 509
	goto A
B:
	switch K {
	case 0:
		av = q
		br = K
		aw = s
		goto K
	case 1:
		ah = q
		aT = K
		aU = s
		aV = c
		goto h
	case 2:
		ay = q
		bu = K
		az = s
		goto Q
	default:
	}
	cL = base.B2i32(q != 479)
	if q != 479 {
		ah = q
		aT = cL
		aU = s
		aV = c
		goto h
	}
	cM = 239
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cM)
	Z = 2
	goto C
D:
	m.StepsLeft = b - 1
	cO = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cP = m.G1
	if cP == bm {
		j = q
		k = Z
		l = s
		n = c
		o = bm
		goto a
	}
	z = cO
	goto E
F:
	bn = base.B2i32(z != 2)
	if bn == 0 {
		goto aW
	}
	ar = int32(uint32(z) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(ar)
	bo = base.B2i32(z != 375)
	if z != 375 {
		p = bo
		g = Z
		h = ar
		i = c
		goto b
	}
	as = bo
	aa = 2
	at = ar
	goto G
aW:
	p = z
	g = 1
	h = bn
	i = c
	goto b
H:
	m.StepsLeft = b - 1
	cS = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = as
		k = aa
		l = at
		n = c
		o = 2
		goto a
	}
	t = cS
	goto I
J:
	cV = base.B2i32(t == 2)
	if t == 2 {
		p = t
		g = aa
		h = cV
		i = c
		goto b
	}
	bp = 1
	au = int32(uint32(t) >> (uint(bp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(au)
	bq = base.B2i32(t == 383)
	if t == 383 {
		E = bq
		y = bp
		F = au
		G = c
		goto c
	}
	p = bq
	g = 3
	h = au
	i = c
	goto b
L:
	cX = 254
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cX)
	ab = 2
	goto M
N:
	m.StepsLeft = b - 1
	cZ = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		j = av
		k = ab
		l = aw
		n = c
		o = 3
		goto a
	}
	A = cZ
	goto O
P:
	bs = base.B2i32(A != 2)
	if bs == 0 {
		goto aX
	}
	ax = int32(uint32(A) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(ax)
	bt = base.B2i32(A != 511)
	if A != 511 {
		p = bt
		g = ab
		h = ax
		i = c
		goto b
	}
	E = bt
	y = 3
	F = ax
	G = c
	goto c
aX:
	p = A
	g = 1
	h = bs
	i = c
	goto b
R:
	c3 = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(c3)
	ac = 2
	goto S
T:
	m.StepsLeft = b - 1
	c5 = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		j = ay
		k = ac
		l = az
		n = c
		o = 4
		goto a
	}
	B = c5
	goto U
V:
	bv = base.B2i32(B != 2)
	if bv == 0 {
		goto aY
	}
	aA = int32(uint32(B) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aA)
	bw = base.B2i32(B != 509)
	if B != 509 {
		p = bw
		g = ac
		h = aA
		i = c
		goto b
	}
	aB = bw
	u = 4
	aC = aA
	goto W
aY:
	p = B
	g = 1
	h = bv
	i = c
	goto b
X:
	m.StepsLeft = b - 1
	c9 = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = aB
		k = u
		l = aC
		n = c
		o = 5
		goto a
	}
	v = c9
	goto Y
Z:
	dc = base.B2i32(v == 2)
	if v == 2 {
		E = v
		y = u
		F = dc
		G = c
		goto c
	}
	Q = 1
	aD = int32(uint32(v) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aD)
	bx = base.B2i32(v != Q)
	if v != Q {
		aj = bx
		R = u
		L = Q
		S = aD
		goto d
	}
	aE = bx
	ad = Q
	aF = aD
	goto aa
ab:
	m.StepsLeft = b - 1
	de = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = aE
		k = u
		l = ad
		n = aF
		o = 6
		goto a
	}
	w = de
	goto ac
ad:
	aG = base.B2i32(w == 2)
	if w == 2 {
		aj = w
		R = u
		L = ad
		S = aG
		goto d
	}
	aH = 1
	dh = int32(uint32(w) >> (uint(aH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(dh)
	by = 2
	bz = base.B2i32(w != aH)
	if w != aH {
		aj = bz
		R = u
		L = by
		S = aG
		goto d
	}
	E = bz
	y = 6
	F = by
	G = aG
	goto c
af:
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dj)
	ae = 2
	goto ag
ah:
	m.StepsLeft = b - 1
	dl = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		j = aI
		k = ae
		l = aJ
		n = r
		o = 7
		goto a
	}
	C = dl
	goto ai
aj:
	bB = base.B2i32(C != 2)
	if bB == 0 {
		goto aZ
	}
	aK = 1
	aL = int32(uint32(C) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aL)
	bC = base.B2i32(C != aK)
	if C != aK {
		p = bC
		g = ae
		h = aL
		i = r
		goto b
	}
	aM = bC
	af = 2
	aN = aL
	goto ak
aZ:
	p = C
	g = 1
	h = bB
	i = r
	goto b
al:
	m.StepsLeft = b - 1
	dp = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = aM
		k = af
		l = aN
		n = r
		o = 8
		goto a
	}
	x = dp
	goto am
an:
	aO = base.B2i32(x == 2)
	if x == 2 {
		p = x
		g = af
		h = aO
		i = r
		goto b
	}
	ds = int32(uint32(x) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(ds)
	bD = 3
	bE = base.B2i32(x != 509)
	if x != 509 {
		p = bE
		g = bD
		h = aO
		i = r
		goto b
	}
	aP = bE
	ag = bD
	aQ = aO
	goto ao
ap:
	m.StepsLeft = b - 1
	du = Fn5049(m, d)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		j = aP
		k = ag
		l = aQ
		n = r
		o = 9
		goto a
	}
	D = du
	goto aq
ar:
	aR = base.B2i32(D == 2)
	if D == 2 {
		p = D
		g = ag
		h = aR
		i = r
		goto b
	}
	dx = int32(uint32(D) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(dx)
	aS = base.B2i32(D == 511)
	if aS != 0 {
		E = aS
		y = 5
		F = aR
		G = r
		goto c
	}
	p = aS
	g = 4
	h = aR
	i = r
	goto b
as:
	bF = 1
	bG = int32(uint32(ah) >> (uint(bF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bG)
	bH = bG
	bI = bF
	goto at
au:
	ai = p
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5051(m, ai, g, d)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = ai
		k = g
		l = h
		n = i
		o = 10
		goto a
	}
	goto ax
ay:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(d+72))) = bJ
	ci = bJ
	goto aU
az:
	ak = aj
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5051(m, ak, L, d)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = ak
		k = R
		l = L
		n = S
		o = 11
		goto a
	}
	goto aC
aD:
	bK = 0
	if y < bK {
		a0 = bK
		goto i
	}
	bL = y & 16777215
	dH = *(*int32)(unsafe.Add(a, _consts[61]))
	if dH <= bL {
		a0 = 0
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bL<<4)+uint32(_consts[62])))
	a0 = dI
i:
	H = a0
	goto aE
aF:
	bM = 0
	dK = m.G1
	if dK == 2 {
		goto a0
	}
	al = H
	bO = bM
a1:
	dR = m.G1
	if dR == 2 {
		goto a2
	}
	bP = bM
a3:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	T = bO
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	a3 = al
a7:
	d3 = m.G1
	bT = 0
	if base.B2i32(d3 == bT)|base.B2i32(bP == bT) != 0 {
		goto a8
	}
a9:
	d5 = m.G1
	if d5 == 0 {
		goto ba
	}
	a4 = a3
j:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eg = m.G1
	if eg == 1 {
		j = E
		k = H
		l = F
		n = G
		o = 12
		goto a
	}
	U = bV
	goto aG
a0:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bN)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	al = dP
	bO = dQ
	goto a1
bc:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = a3
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = T
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	bV = 0
	goto k
a2:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bP = dX
	goto a3
a4:
	dZ = m.G0
	bQ = dZ - 16
	m.G0 = bQ
	T = bQ
	goto a5
a6:
	if al == 0 {
		goto bd
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(al+68)))
	a1 = d1 & 16777215
	bR = base.B2i32(255 < uint32(a1))
	if bR == 0 {
		goto be
	}
	bS = bR
bf:
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	a3 = bS
	goto a7
bd:
	a4 = 2
	goto j
be:
	d2 = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	a2 = Fn3087(m, d2, a1)
	a = m.M
	b = m.StepsLeft
	if a2 != 2 {
		a4 = a2
		goto j
	}
	bS = a2
	goto bf
a8:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, T)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.G0 = T + 16
	bV = a4
	goto k
aH:
	ei = *(*int32)(unsafe.Add(a, uint32(d+72)))
	a5 = 2
	V = base.B2i32(ei == 0)
	goto aI
aJ:
	if V != 0 {
		bg = a5
		goto aR
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d+68)))
	W = ek
	goto aK
aL:
	bW = el
	goto aM
aN:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 13) != 0 {
		goto bg
	}
	b6 = W
bh:
	ap = b6
	goto aO
bg:
	a6 = 0
	en = m.G1
	if en == 2 {
		goto bi
	}
	bY = a6
	bZ = a6
bj:
	eu = m.G1
	if eu == 2 {
		goto bk
	}
	b0 = a6
bl:
	eB = m.G1
	if eB == 0 {
		goto bm
	}
	am = bZ
bn:
	eD = m.G1
	if eD == 0 {
		goto bo
	}
	a9 = bY
	an = am
bp:
	eG = m.G1
	b2 = 0
	if base.B2i32(eG == b2)|base.B2i32(b0 == b2) != 0 {
		goto bq
	}
	ba = a9
br:
	eJ = m.G1
	if eJ == 0 {
		goto bs
	}
	b4 = an
bt:
	ao = b4
e:
	eM = m.G1
	if eM == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eW = m.G1
	if eW == 1 {
		j = W
		k = H
		l = U
		n = V
		o = 13
		goto a
	}
	b6 = bb
	goto bh
bi:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bX)))
	et = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = et
	bZ = es
	goto bj
bv:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = an
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = a9
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 8
	bb = 0
	goto f
bk:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	b0 = eA
	goto bl
bm:
	eC = *(*int32)(unsafe.Add(a, _consts[68]))
	am = eC
	goto bn
bo:
	if am != 0 {
		ao = am
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[69]))
	if !(0 <= a7) {
		a9 = a7
		an = 0
		goto bp
	}
	b1 = a7 & 16777215
	eE = *(*int32)(unsafe.Add(a, _consts[61]))
	if b1 < eE {
		goto bw
	}
	a8 = 0
bx:
	*(*int32)(unsafe.Add(a, _consts[68])) = a8
	bb = a8
	goto f
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(b1<<4)+uint32(_consts[62])))
	a8 = eF
	goto bx
bq:
	m.StepsLeft = b - 1
	eH = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bv
	}
	ba = eH
	goto br
bs:
	if ba < 0 {
		ao = an
		goto e
	}
	b3 = ba & 16777215
	eK = *(*int32)(unsafe.Add(a, _consts[61]))
	if eK <= b3 {
		ao = 0
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b3<<4)+uint32(_consts[62])))
	b4 = eL
	goto bt
bu:
	bb = ao
	goto f
aP:
	b7 = 0
	eY = m.G1
	if eY == 2 {
		goto by
	}
	aq = ap
	b9 = b7
bz:
	e5 = m.G1
	if e5 == 2 {
		goto bA
	}
	ca = b7
bB:
	fc = m.G1
	if fc == 0 {
		goto bC
	}
	X = b9
bD:
	fe = m.G1
	if fe == 0 {
		goto bE
	}
	be = aq
bF:
	fh = m.G1
	ce = 0
	if base.B2i32(fh == ce)|base.B2i32(ca == ce) != 0 {
		goto bG
	}
bH:
	fj = m.G1
	if fj == 0 {
		goto bI
	}
	bf = be
l:
	fk = m.G1
	if fk == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fu = m.G1
	if fu == 1 {
		j = ap
		k = H
		l = U
		n = V
		o = 14
		goto a
	}
	ch = cg
	goto aQ
by:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e4 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aq = e3
	b9 = e4
	goto bz
bK:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = be
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = X
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	cg = 0
	goto m
bA:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	ca = fb
	goto bB
bC:
	fd = m.G0
	cb = fd - 16
	m.G0 = cb
	X = cb
	goto bD
bE:
	if aq == 0 {
		goto bL
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aq+68)))
	bc = ff & 16777215
	cc = base.B2i32(255 < uint32(bc))
	if cc == 0 {
		goto bM
	}
	cd = cc
bN:
	*(*int32)(unsafe.Add(a, uint32(X))) = bc
	be = cd
	goto bF
bL:
	bf = 2
	goto l
bM:
	fg = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	bd = Fn3087(m, fg, bc)
	a = m.M
	b = m.StepsLeft
	if bd != 2 {
		bf = bd
		goto l
	}
	cd = bd
	goto bN
bG:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, X)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bK
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.G0 = X + 16
	cg = bf
	goto m
aS:
	m.StepsLeft = b - 1
	Fn5099(m, d, U, bg, 2)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		j = bg
		k = H
		l = U
		n = V
		o = 15
		goto a
	}
	goto aT
aV:
	m.G0 = e + 16
	m.StepsLeft = b
	return ci
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, d, p, I, J, c, S, w, ai, aj, ak, al, am int32
	var an, bc, bd, be, bf, bg, bh, bi, e, bj, bk, ao, ap, bl, aq, ar int32
	var bm, bn, bo, as, bp, T, bq, at, au, q, B, y, g, r, K, U int32
	var br, av, bs, aw, ax, bt, bu, bv, bw, L, bx, V, by, bz, C, bA int32
	var ay, az, aA, aB, W, X, bB, aC, bC, bD, D, bE, Y, aD, t, N int32
	var bF, aE, bG, bH, E, bI, aF, O, bJ, aG, bK, bL, F, bM, aH, bN int32
	var u, s, bO, bP, P, bQ, bR, bS, G, bT, aI, bU, bV, Z, bW, bX int32
	var aa, bY, aJ, bZ, b0, z, b1, ab, ac, ad, h, b2, aK, b3, b4, x int32
	var b5, aL, aM, ae, b6, Q, b7, aN, b8, b9, A, ca, af, ag, cb, aO int32
	var cc, cd, H, ce, ah, aP, aQ, aR, cf, cg, aS, ch, ci, R, cj, aT int32
	var i, j, k, l, n, ck, cl, cm, cn, co, cp, o, cq, cr, cs int32
	v = 0
	aU = m.G1
	if aU == 2 {
		goto b
	}
	d = l0
	p = l1
	I = l2
	J = l3
	c = l4
	S = l5
	w = l6
	ai = v
	aj = v
	ak = v
	al = v
	am = v
	an = v
c:
	bc = m.G1
	if bc == 2 {
		goto d
	}
	e = v
e:
	bj = m.G1
	if bj == 0 {
		goto f
	}
	q = J
	B = ai
	y = aj
	g = ak
	r = al
	K = am
	U = an
g:
	br = m.G1
	if y != 0 {
		goto h
	}
	av = 1
i:
	if av != 0 {
		goto j
	}
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	L = B
m:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	C = L
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	aB = y
q:
	W = C
	X = aB
r:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
	D = X
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	t = W
	N = D
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
	E = N
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	O = E
z:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
	F = O
B:
	bM = m.G1
	if bM == 0 {
		goto C
	}
	u = t
	s = F
D:
	bO = m.G1
	if bO == 0 {
		goto E
	}
	P = p
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
	G = P
H:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto I
	}
J:
	bV = m.G1
	if bV == 0 {
		aa = G
		goto K
	}
	Z = G
L:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 7) != 0 {
		goto M
	}
N:
	aa = Z
K:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 8) != 0 {
		goto O
	}
	z = aa
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	ad = c
	h = u
R:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 9) != 0 {
		goto S
	}
	x = ad
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	ae = z
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
	Q = ae
X:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 10) != 0 {
		goto Y
	}
	A = x
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	ag = Q
ab:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 11) != 0 {
		goto ac
	}
	H = A
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	aP = ag
af:
	aQ = aP
	aR = H
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
ai:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 12) != 0 {
		goto aj
	}
	R = d
ak:
	cj = m.G1
	if cj == 0 {
		goto al
	}
am:
	m.StepsLeft = b
	return
b:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 52
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aZ
	p = bb
	I = a0
	J = a1
	c = a2
	S = a3
	w = a4
	ai = a5
	aj = a6
	ak = a7
	al = a8
	am = a9
	an = ba
	goto c
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = n
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = U
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 52
	m.StepsLeft = b
	return
d:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	e = bi
	goto e
f:
	bk = m.G0
	ao = bk - 80
	m.G0 = ao
	ap = *(*int32)(unsafe.Add(a, uint32(w+84)))
	bl = *(*int32)(unsafe.Add(a, uint32(p+32)))
	aq = 2
	ar = 4
	bm = *(*int32)(unsafe.Add(a, uint32(ap+bl<<(uint(aq)%32)-ar)))
	bn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	as = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(as+20)))
	T = *(*int32)(unsafe.Add(a, uint32(bp<<(uint(aq)%32)+ap-ar)))
	if T&1 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bq = Fn7945(m, T)
	a = m.M
	b = m.StepsLeft
	at = bq
ao:
	au = *(*int32)(unsafe.Add(a, uint32(as+16)))
	q = bo
	B = au
	y = base.B2i32(au == 0)
	g = ao
	r = bn
	K = at
	U = bm
	goto g
an:
	at = T<<8 | 14
	goto ao
h:
	av = br
	goto i
j:
	bs = m.G1
	aw = 0
	if base.B2i32(bs == aw)|base.B2i32(e == aw) != 0 {
		goto ap
	}
aq:
	bu = m.G1
	if bu == 0 {
		W = B
		X = y
		goto r
	}
	goto k
ap:
	ax = 0
	m.StepsLeft = b - 1
	Fn5444(m, d, B, c, ax, w)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = p
		j = c
		k = B
		l = y
		n = ax
		goto a
	}
	goto aq
l:
	bw = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bw
	L = g - -64
	goto m
n:
	V = 1
	m.StepsLeft = b - 1
	by = Fn5417(m, d, q, r, 7, V, L)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == V {
		i = p
		j = c
		k = L
		l = y
		n = V
		goto a
	}
	C = by
	goto o
p:
	ay = c + 12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = az
	*(*int32)(unsafe.Add(a, uint32(ay))) = C
	aA = az + 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	aB = aA
	goto q
s:
	aC = 0
	m.StepsLeft = b - 1
	bC = Fn5414(m, d, q, r, 18, aC, aC)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = p
		j = c
		k = W
		l = X
		n = 2
		goto a
	}
	D = bC
	goto t
u:
	Y = c + 12
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aD
	*(*int32)(unsafe.Add(a, uint32(Y))) = D
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 6
	t = Y
	N = g + 48
	goto v
w:
	aE = 1
	m.StepsLeft = b - 1
	bG = Fn5417(m, d, q, r, 7, aE, N)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == aE {
		i = p
		j = c
		k = t
		l = N
		n = 3
		goto a
	}
	E = bG
	goto x
y:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	O = g + 32
	goto z
A:
	aG = 1
	m.StepsLeft = b - 1
	bK = Fn5417(m, d, q, r, 37, aG, O)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aG {
		i = p
		j = c
		k = t
		l = O
		n = 4
		goto a
	}
	F = bK
	goto B
C:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aH
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(aH+4))) = F
	bN = *(*int32)(unsafe.Add(a, uint32(p+28)))
	u = bN
	s = base.B2i32(I == 0)
	goto D
E:
	if s != 0 {
		Z = p
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p+16)))
	P = bP
	goto F
G:
	m.StepsLeft = b - 1
	bR = Fn5603(m, P, w)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = P
		j = c
		k = u
		l = s
		n = 5
		goto a
	}
	G = bR
	goto H
I:
	aI = 1
	m.StepsLeft = b - 1
	Fn5604(m, d, u, I, G, c, w, aI)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aI {
		i = G
		j = c
		k = u
		l = s
		n = 6
		goto a
	}
	goto J
M:
	m.StepsLeft = b - 1
	Fn5444(m, d, u, c, 0, w)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = Z
		j = c
		k = u
		l = s
		n = 7
		goto a
	}
	goto N
O:
	aJ = 0
	m.StepsLeft = b - 1
	bZ = Fn5455(m, d, q, r, U, 3, aJ, 9, aJ)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = aa
		j = c
		k = u
		l = s
		n = 8
		goto a
	}
	z = bZ
	goto P
Q:
	ab = c + 12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = z
	ad = ac
	h = ab
	goto R
S:
	aK = 0
	m.StepsLeft = b - 1
	b3 = Fn5414(m, d, q, r, 57, aK, aK)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = z
		j = ad
		k = h
		l = s
		n = 9
		goto a
	}
	x = b3
	goto T
U:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = aL
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	aM = aL + 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = x
	ae = aM
	goto V
W:
	if S != 0 {
		aQ = ae
		aR = x
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 3
	Q = g + 16
	goto X
Y:
	aN = 1
	m.StepsLeft = b - 1
	b8 = Fn5417(m, d, q, r, 59, aN, Q)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aN {
		i = Q
		j = x
		k = h
		l = s
		n = 10
		goto a
	}
	A = b8
	goto Z
aa:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = af
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(af+4))) = A
	ag = af
	goto ab
ac:
	aO = 0
	m.StepsLeft = b - 1
	cc = Fn5414(m, d, q, r, 57, aO, aO)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		i = ag
		j = A
		k = h
		l = s
		n = 11
		goto a
	}
	H = cc
	goto ad
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = H
	aP = ah
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	goto ai
aj:
	aS = 1
	m.StepsLeft = b - 1
	ch = Fn5417(m, d, q, r, 38, aS, g)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aS {
		i = aQ
		j = aR
		k = h
		l = s
		n = 12
		goto a
	}
	R = ch
	goto ak
al:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = R
	m.G0 = g + 80
	goto am
}
func Fn5462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bo, bp, bq, br, bs, g, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, e, k, R, S, d, h, f, aC, C, ac, aD int32
	var aE, aF, aG, bH, bI, bJ, bK, bL, bM, bN, j, bO, bP, aH, bQ, bR int32
	var bS, bT, ad, bU, aI, ae, aJ, bV, bW, aK, T, af, w, l, y, x int32
	var bX, aL, bY, bZ, c, b0, b1, aM, aN, ag, b2, b3, D, I, b4, aO int32
	var b5, b6, aP, b7, aQ, b8, b9, E, ca, ah, aR, U, z, cb, aS, cc int32
	var cd, J, ce, aT, ai, cf, aU, aj, ak, cg, aV, ch, ci, F, cj, aW int32
	var aX, aY, al, am, ck, V, cl, aZ, cm, cn, K, co, an, a0, ao, cp int32
	var a1, a2, a3, a4, a5, G, H, cq, cr, B, W, cs, L, ct, ap, cu int32
	var cv, a6, X, cw, aq, a7, cx, cy, ar, a8, cz, cA, as, a9, cB, cC int32
	var ba, Y, cD, at, au, N, cE, bb, cF, cG, av, cH, cI, Z, cJ, bc int32
	var cK, bd, cL, cM, O, cN, aw, ax, be, bf, bg, ay, az, cO, aa, cP int32
	var bh, cQ, cR, P, cS, aA, aB, ab, bi, cT, bj, cU, cV, Q, cW, bk int32
	var bl, bm, n, o, p, q, r, s, t, u, v, cX, cY, cZ, c0, c1 int32
	var c2, i, c3, c4, c5 int32
	var bn int64
	A = 0
	bo = m.G1
	if bo == 2 {
		goto f
	}
	e = l0
	k = l1
	R = l2
	S = l3
	d = l4
	h = l5
	f = l6
	aC = A
	C = A
	ac = A
	aD = A
	aE = A
	aF = A
	aG = A
g:
	bH = m.G1
	if bH == 2 {
		goto h
	}
	j = A
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	T = S
	af = aC
	w = aD
	l = aE
	y = aF
	x = aG
k:
	bX = m.G1
	aL = 0
	if base.B2i32(bX == aL)|base.B2i32(j == aL) != 0 {
		goto l
	}
	c = T
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	D = af
	I = ac
o:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	b6 = m.G1
	if h != 0 {
		goto r
	}
	aP = 1
s:
	if aP != 0 {
		goto t
	}
	aY = D
	al = C
	am = I
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	V = aY
w:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 5) != 0 {
		goto x
	}
	K = am
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	a2 = V
	a3 = al
	a4 = K
A:
	a5 = a2
	G = a3
	H = a4
B:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	B = k
	W = a5
D:
	cs = m.G1
	if cs == 0 {
		goto E
	}
	N = W
F:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 6) != 0 {
		goto G
	}
H:
	cG = m.G1
	if cG == 0 {
		Z = N
		goto I
	}
	av = N
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 7) != 0 {
		goto K
	}
L:
	Z = av
I:
	cJ = m.G1
	if h != 0 {
		goto M
	}
	bc = 1
N:
	if bc != 0 {
		goto O
	}
	bg = B
	ay = h
	az = f
P:
	cO = m.G1
	if cO == 0 {
		goto Q
	}
	aa = bg
R:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(j == 9) != 0 {
		goto S
	}
	P = aa
T:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	ab = d
	bi = az
V:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 10) != 0 {
		goto W
	}
	Q = e
X:
	cW = m.G1
	if cW == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
f:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 56
	bs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	by = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bt
	k = bG
	R = bu
	S = bv
	d = bw
	h = bx
	f = by
	aC = bz
	C = bB
	ac = bA
	aD = bC
	aE = bD
	aF = bE
	aG = bF
	goto g
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = v
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = x
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 56
	m.StepsLeft = b
	return
h:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	j = bN
	goto i
j:
	bP = m.G0
	aH = bP + -64
	m.G0 = aH
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	bS = *(*int32)(unsafe.Add(a, uint32(f+84)))
	bT = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(bS+bT<<2-4)))
	if ad&1 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bU = Fn7945(m, ad)
	a = m.M
	b = m.StepsLeft
	aI = bU
ab:
	ae = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bV = base.B2i32(aJ&16 == ae)
	if aJ&16 == ae {
		goto ac
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aK = bW
ad:
	T = aK + 44
	af = bV
	w = bQ
	l = aH
	y = bR
	x = aI
	goto k
aa:
	aI = ad<<8 | 14
	goto ab
ac:
	aK = ae
	goto ad
l:
	m.StepsLeft = b - 1
	bY = Fn5418(m, T, 36)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		n = k
		o = T
		p = d
		q = h
		r = f
		s = af
		t = C
		u = ac
		v = 0
		goto a
	}
	c = bY
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aM = b1 + 68
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + 1
	bn = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = bn
	*(*int64)(unsafe.Add(a, uint32(c+16))) = bn
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aN
	ag = c + 32
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	b3 = b2 & 192
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(b3)
	D = k + 20
	I = ag
	goto o
p:
	m.StepsLeft = b - 1
	Fn5461(m, e, x, D, w, d, f)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b5 = m.G1
	if b5 == aO {
		n = k
		o = c
		p = d
		q = h
		r = f
		s = D
		t = C
		u = I
		v = aO
		goto a
	}
	goto q
r:
	aP = b6
	goto s
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 2) != 0 {
		goto ae
	}
	E = C
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	U = D
	z = I
ah:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 3) != 0 {
		goto ai
	}
	J = E
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	aj = U
	ak = J
al:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 4) != 0 {
		goto am
	}
	F = ak
an:
	cj = m.G1
	if cj == 0 {
		goto ao
	}
	aY = aj
	al = F
	am = z
	goto u
ae:
	aQ = 0
	m.StepsLeft = b - 1
	b8 = Fn5414(m, e, y, w, 18, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		n = k
		o = c
		p = d
		q = h
		r = f
		s = D
		t = C
		u = I
		v = 2
		goto a
	}
	E = b8
	goto af
ag:
	ah = d + 12
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aR
	*(*int32)(unsafe.Add(a, uint32(ah))) = E
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = c
	U = l + 48
	z = ah
	goto ah
ai:
	aS = 1
	m.StepsLeft = b - 1
	cc = Fn5417(m, e, y, w, 15, aS, U)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aS {
		n = k
		o = c
		p = d
		q = h
		r = f
		s = U
		t = E
		u = z
		v = 3
		goto a
	}
	J = cc
	goto aj
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(z))) = J
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = J
	ai = c + 28
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	aU = cf + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
	aj = aU
	ak = ai
	goto al
am:
	aV = 0
	m.StepsLeft = b - 1
	ch = Fn5414(m, e, y, w, 9, aV, aV)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = k
		o = c
		p = d
		q = h
		r = f
		s = aj
		t = ak
		u = z
		v = 4
		goto a
	}
	F = ch
	goto an
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(z))) = F
	aX = aW + 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = F
	a5 = aX
	G = F
	H = z
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = c
	V = l + 32
	goto w
x:
	aZ = 1
	m.StepsLeft = b - 1
	cm = Fn5417(m, e, y, w, 15, aZ, V)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == aZ {
		n = k
		o = c
		p = d
		q = h
		r = f
		s = V
		t = al
		u = am
		v = 5
		goto a
	}
	K = cm
	goto y
z:
	an = d + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = a0
	*(*int32)(unsafe.Add(a, uint32(an))) = K
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = K
	ao = c + 28
	cp = *(*int32)(unsafe.Add(a, uint32(ao)))
	a1 = cp + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1
	a2 = a1
	a3 = an
	a4 = ao
	goto A
C:
	cr = *(*int32)(unsafe.Add(a, uint32(k+36)))
	B = cr
	W = base.B2i32(R == 0)
	goto D
E:
	if W != 0 {
		av = W
		goto J
	}
	L = 0
	ct = m.G0
	ap = ct - 16
	if x == L {
		goto b
	}
	if x&3 != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if cu&31 != 20 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x+16)))
	au = cv
c:
	N = au
	goto F
b:
	if 44799 < uint32(x) {
		goto ap
	}
	a6 = 8
aq:
	X = int32(uint32(x) >> (uint(a6) % 32))
	if X == 0 {
		at = L
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(cw) <= uint32(X) {
		at = L
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	a7 = aq + 20
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if cx&1 == 0 {
		goto ar
	}
	ar = a7
as:
	a8 = int32(uint32(X) >> 9)
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(cz) <= uint32(a8) {
		Y = L
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = *(*int32)(unsafe.Add(a, uint32(cA+a8<<2)))
	if as == 0 {
		Y = L
		goto e
	}
	a9 = as + 20
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if cB&1 != 0 {
		goto at
	}
	cC = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cC
au:
	Y = ba + X&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ap + 12
	if Y == 0 {
		goto av
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	at = cD
d:
	au = at
	goto c
ap:
	a6 = 12
	goto aq
ar:
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	ar = cy
	goto as
at:
	ba = a9
	goto au
av:
	au = 0
	goto c
G:
	bb = 1
	m.StepsLeft = b - 1
	Fn5604(m, e, B, R, N, d, f, bb)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == bb {
		n = B
		o = c
		p = d
		q = h
		r = f
		s = N
		t = G
		u = H
		v = 6
		goto a
	}
	goto H
K:
	m.StepsLeft = b - 1
	Fn5444(m, e, B, d, 0, f)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		n = B
		o = c
		p = d
		q = h
		r = f
		s = av
		t = G
		u = H
		v = 7
		goto a
	}
	goto L
M:
	bc = cJ
	goto N
O:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 8) != 0 {
		goto aw
	}
	O = B
ax:
	cN = m.G1
	if cN == 0 {
		goto ay
	}
	be = h
	bf = f
az:
	bg = O
	ay = be
	az = bf
	goto P
aw:
	bd = 0
	m.StepsLeft = b - 1
	cL = Fn5414(m, e, y, w, 18, bd, bd)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		n = B
		o = c
		p = d
		q = h
		r = f
		s = Z
		t = G
		u = H
		v = 8
		goto a
	}
	O = cL
	goto ax
ay:
	aw = d + 12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = ax
	*(*int32)(unsafe.Add(a, uint32(aw))) = O
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = O
	be = ax
	bf = aw
	goto az
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 7
	aa = l + 16
	goto R
S:
	bh = 1
	m.StepsLeft = b - 1
	cQ = Fn5417(m, e, y, w, 16, bh, aa)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == bh {
		n = aa
		o = c
		p = d
		q = ay
		r = az
		s = Z
		t = G
		u = H
		v = 9
		goto a
	}
	P = cQ
	goto T
U:
	aA = d + 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = aB
	*(*int32)(unsafe.Add(a, uint32(aA))) = P
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = P
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	ab = aA
	bi = aB
	goto V
W:
	bj = 1
	m.StepsLeft = b - 1
	cU = Fn5417(m, e, y, w, 38, bj, l)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == bj {
		n = P
		o = c
		p = ab
		q = ay
		r = bi
		s = Z
		t = G
		u = H
		v = 10
		goto a
	}
	Q = cU
	goto X
Y:
	bk = 8
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(Q+bk))) = bl
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(bl+bm))) = Q
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	*(*int32)(unsafe.Add(a, uint32(c+bk))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q+bm))) = c
	m.G0 = l - -64
	goto Z
}
func Fn5487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, db, dc, dd, de, df, z, dg, dh, di, dj, dk, dl, dm, dn, d int32
	var c, e, bT, bU, bV, bW, bX, do, dp, dq, dr, ds, dt, du, f, dv int32
	var dw, bY, aY, aZ, dx, dy, bZ, ah, ai, F, A, aj, dz, b0, dA, dB int32
	var dC, dD, dE, b1, dF, dG, ak, a0, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var b2, dP, dQ, b3, dR, dS, dT, dU, dV, dW, dX, b4, dY, dZ, d0, b5 int32
	var d1, a1, d2, d3, al, u, g, d4, b6, d5, d6, b7, a2, U, d7, V int32
	var d8, d9, ea, eb, ec, O, ed, ee, ef, eg, eh, ei, am, an, ao, b8 int32
	var a3, b9, ej, ek, el, em, en, eo, ep, W, eq, er, ap, aq, X, es int32
	var ca, et, eu, ar, ev, as, ew, cb, cc, Y, ex, a4, ey, a5, ez, eA int32
	var cd, eB, a6, eC, at, eD, eE, eF, au, eG, P, ce, eH, eI, eJ, av int32
	var eK, aw, ax, ay, eL, eM, eN, eO, eP, eQ, Q, eR, eS, eT, cf, cg int32
	var eU, Z, eV, ch, az, G, eW, a7, eX, eY, eZ, e0, e1, R, e2, e3 int32
	var e4, e5, e6, e7, a8, a9, ba, aA, ci, cj, e8, e9, fa, fb, fc, fd int32
	var fe, ck, ff, fg, bb, cl, bc, bd, fh, cm, fi, fj, cn, fk, fl, fm int32
	var fn, fo, fp, fq, S, fr, fs, ft, co, fu, h, fv, fw, be, aa, r int32
	var fx, fy, fz, ab, fA, fB, fC, bf, fD, cp, bg, aB, bh, bi, fE, fF int32
	var fG, fH, fI, fJ, bj, fK, fL, fM, bk, bl, bm, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, cq, fV, fW, B, fX, fY, fZ, f0, f1, f2, f3, bn, f4 int32
	var f5, f6, cr, f7, bo, f8, H, I, J, K, L, f9, ga, gb, cs, ct int32
	var cu, s, v, t, C, gc, aC, gd, ge, cv, gf, ac, gg, bp, gh, gi int32
	var gj, gk, gl, bq, gm, gn, gp, aD, br, cw, gq, gr, gs, gt, gu, gv int32
	var gw, bs, gx, gy, aE, gz, cx, gA, gB, aF, gC, gD, cy, gE, gF, cz int32
	var cA, gG, gH, gI, gJ, gK, gL, bt, gM, gN, gO, cB, gP, D, gQ, gR int32
	var gS, bu, gT, bv, gU, gV, gW, gX, gY, bw, gZ, g0, g1, bx, w, cC int32
	var g2, g3, g4, g5, g6, g7, g8, by, g9, ha, bz, cD, aG, hb, hc, hd int32
	var cE, he, hf, bA, hg, aH, hh, hi, cF, hj, cG, hk, cH, cI, hl, hm int32
	var hn, ho, hp, hq, bB, hr, hs, ht, cJ, hu, cK, hv, hw, ad, hx, cL int32
	var hy, hz, hA, hB, hC, bC, hD, hE, hF, bD, bE, cM, hG, hH, hI, hJ int32
	var hK, hL, hM, bF, hN, hO, ae, hP, aI, aJ, hQ, cN, hR, hS, cO, hT int32
	var aK, hU, bG, hV, hW, cP, hX, cQ, cR, hY, hZ, h0, h1, h2, h3, bH int32
	var h4, h5, h6, cS, h7, T, h8, h9, ia, aL, ib, ic, id, ie, ig, ih int32
	var bI, ii, ij, ik, aM, bJ, bK, il, im, in, io, ip, iq, ir, bL, is int32
	var cT, it, iu, iv, cU, iw, ix, cV, iy, iz, iA, iB, iC, iD, bM, iE int32
	var iF, iG, iH, iI, cW, bN, iJ, bO, iK, iL, iM, iN, iO, aN, iP, iQ int32
	var iR, iS, x, bP, cX, cY, iT, iU, iV, iW, iX, iY, iZ, af, i0, i1 int32
	var aO, i2, aP, y, bQ, i3, cZ, i4, i5, aQ, i6, aR, i7, i8, c0, i9 int32
	var c1, ja, ag, jb, jc, jd, bR, je, c2, c3, jf, jg, c4, aS, c5, jh int32
	var bS, ji, c6, jj, jk, c7, jl, aT, aU, aV, jm, jn, jo, jp, jq, jr int32
	var aW, js, jt, ju, c8, jv, c9, aX, jw, i, j, k, l, n, o, p int32
	var q, jx, jy, jz, jA, jB, jC, E, jD, jE, jF int32
	var da int64
	_, _ = gD, iv
	N = 0
	db = m.G1
	if db == 2 {
		goto v
	}
	d = l0
	c = l1
	e = l2
	bT = N
	bU = N
	bV = N
	bW = N
	bX = N
w:
	do = m.G1
	if do == 2 {
		goto x
	}
	f = N
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	ah = bT
	ai = bU
	F = bV
	A = bW
	aj = bX
A:
	dz = m.G1
	b0 = 0
	if base.B2i32(dz == b0)|base.B2i32(f == b0) != 0 {
		goto B
	}
	a1 = ai
C:
	d2 = m.G1
	if d2 == 0 {
		goto D
	}
	al = ah
	u = a1
	g = aj
E:
	d4 = m.G1
	if d4 == 0 {
		goto F
	}
	a2 = al
	U = F
G:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	Z = a2
I:
	eV = m.G1
	if eV == 0 {
		goto J
	}
	az = Z
	G = U
K:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	h = az
M:
	fv = m.G1
	if fv == 0 {
		goto N
	}
	aa = c
	r = G
O:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	ab = e
Q:
	fA = m.G1
	if fA == 0 {
		goto R
	}
	aB = d
	bh = aa
	bi = h
S:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	bo = bh
U:
	f8 = m.G1
	if f8 == 0 {
		goto V
	}
	H = aB
	I = bo
	J = ab
	K = bi
	L = r
b:
	f9 = m.G1
	if f9 == 0 {
		goto W
	}
	cs = H
	ct = K
X:
	cu = cs
	s = I
	v = J
	t = ct
	C = L
Y:
	gc = m.G1
	if gc != 0 {
		goto Z
	}
	aC = base.B2i32(v == 0)
aa:
	gd = m.G1
	if gd == 0 {
		goto ab
	}
	ac = aC
ac:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	D = u
ae:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	bu = ac
ag:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	cK = bu
ai:
	hv = m.G1
	if hv == 0 {
		goto aj
	}
	ad = cK
ak:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	T = D
am:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
	aL = ad
ao:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
aq:
	iI = m.G1
	if iI == 0 {
		aX = T
		goto e
	}
	cW = aL
	bN = T
ar:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
	c9 = bN
at:
	aX = c9
e:
	jw = m.G1
	if jw == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 32
	df = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	di = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = dg
	c = dn
	e = dh
	bT = di
	bU = dk
	bV = dj
	bW = dl
	bX = dm
	goto w
a:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = q
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 32
	m.StepsLeft = b
	return 0
x:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	f = du
	goto y
z:
	dw = m.G0
	bY = 32
	aY = dw - bY
	m.G0 = aY
	aZ = c + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dx&bY != 0 {
		goto av
	}
	bZ = aZ
aw:
	ah = d + 12
	ai = bZ
	F = aZ
	A = aY
	aj = aY + 28
	goto A
av:
	dy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bZ = dy
	goto aw
B:
	dA = m.G1
	if dA == 2 {
		goto ax
	}
	ak = ai
	a0 = aj
ay:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto az
	}
	b2 = 0
aA:
	if base.B2i32(dH == 0)|base.B2i32(b2 == 0) != 0 {
		goto aB
	}
	b3 = ak
aC:
	dR = m.G1
	if dR == 0 {
		b5 = b3
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d1 = m.G1
	if d1 == 1 {
		i = d
		j = c
		k = e
		l = ah
		n = ai
		o = F
		p = aj
		q = 0
		goto a
	}
	a1 = b5
	goto C
ax:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(b1)))
	dG = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ak = dF
	a0 = dG
	goto ay
aD:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ak
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = a0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	b5 = 0
	goto g
az:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	b2 = dO
	goto aA
aB:
	m.StepsLeft = b - 1
	dP = Fn9575(m, ak, a0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aD
	}
	b3 = dP
	goto aC
D:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	al = 31
	u = 2
	g = d3
	goto E
F:
	switch g {
	case 0:
		aX = u
		goto e
	default:
		H = d
		I = c
		J = e
		K = al
		L = F
		goto b
	case 2:
		cu = d
		s = c
		v = e
		t = al
		C = F
		goto Y
	case 3:
	}
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 288230393331580930
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	d5 = base.B2i32(b6&32 == 0)
	if b6&32 == 0 {
		goto aE
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	b7 = d6
aF:
	a2 = d5
	U = b7
	goto G
aE:
	b7 = F
	goto aF
H:
	V = 0
	d8 = m.G1
	if d8 == 2 {
		goto aG
	}
	am = U
	an = 67108868
	ao = V
	b8 = V
	a3 = V
	b9 = V
aH:
	ej = m.G1
	if ej == 2 {
		goto aI
	}
	W = V
aJ:
	eq = m.G1
	if eq == 0 {
		goto aK
	}
	aq = b8
	X = b9
aL:
	es = m.G1
	ca = 0
	if base.B2i32(es == ca)|base.B2i32(W == ca) != 0 {
		goto aM
	}
	ar = aq
aN:
	ev = m.G1
	if ev != 0 {
		goto aO
	}
	as = base.B2i32(ar != -1)
aP:
	ew = m.G1
	if ew == 0 {
		goto aQ
	}
	cb = as
aR:
	cc = ar
	Y = cb
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto aT
	}
	a5 = cc
aU:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(W == 1) != 0 {
		goto aV
	}
	a6 = a5
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	at = Y
aY:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(W == 2) != 0 {
		goto aZ
	}
	au = a6
a0:
	eG = m.G1
	if base.B2i32(eG == 0)&base.B2i32(au == -1) != 0 {
		cc = au
		Y = at
		goto aS
	}
	P = au
	ce = at
a1:
	eH = m.G1
	if base.B2i32(eH == 0)&base.B2i32(2 < uint32(P)) != 0 {
		av = P
		goto f
	}
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(W == 3) != 0 {
		goto a2
	}
a3:
	av = P
f:
	eK = m.G1
	if eK == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cg = 1
	eU = m.G1
	if eU == cg {
		i = d
		j = c
		k = e
		l = a2
		n = u
		o = U
		p = g
		q = cg
		goto a
	}
	Z = cf
	goto I
aG:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(O)))
	ee = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+4))
	am = ed
	an = ei
	ao = ee
	b8 = ef
	a3 = eg
	b9 = eh
	goto aH
c:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = ay
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = am
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = X
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 24
	cf = 0
	goto h
aI:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	W = ep
	goto aJ
aK:
	er = m.G0
	ap = er - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = ao
	aq = ap + 16
	X = ap
	goto aL
aM:
	m.StepsLeft = b - 1
	et = Fn9734(m, am, an, aq)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aw = aq
		ax = a3
		ay = 0
		goto c
	}
	ar = et
	goto aN
aO:
	as = a3
	goto aP
aQ:
	if as != 0 {
		P = ar
		ce = as
		goto a1
	}
	cb = 0
	goto aR
aT:
	a4 = -1
	ey = *(*int32)(unsafe.Add(a, _consts[73]))
	if ey != 6 {
		av = a4
		goto f
	}
	if 9999 < uint32(Y) {
		av = a4
		goto f
	}
	a5 = a4
	goto aU
aV:
	m.StepsLeft = b - 1
	eA = Fn9705(m)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eB = m.G1
	if eB == cd {
		aw = a5
		ax = Y
		ay = cd
		goto c
	}
	a6 = eA
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(X))) = ao
	at = Y + 1
	goto aY
aZ:
	m.StepsLeft = b - 1
	eE = Fn9734(m, am, an, X)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aw = a6
		ax = at
		ay = 2
		goto c
	}
	au = eE
	goto a0
a2:
	m.StepsLeft = b - 1
	Fn5004(m, P)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aw = P
		ax = ce
		ay = 3
		goto c
	}
	goto a3
a4:
	m.G0 = X + 32
	cf = av
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = Z
	if Z == -1 {
		H = d
		I = c
		J = e
		K = Z
		L = U
		goto b
	}
	ch = A + 12
	az = ch
	G = ch
	goto K
L:
	a7 = 0
	eX = m.G1
	if eX == 2 {
		goto a5
	}
	a8 = 3123
	a9 = G
	ba = 3124
	aA = az
	ci = a7
	cj = a7
a6:
	e8 = m.G1
	if e8 == 2 {
		goto a7
	}
	ck = a7
a8:
	ff = m.G1
	if ff == 0 {
		goto a9
	}
	bc = ci
	bd = cj
ba:
	fh = m.G1
	cm = 0
	if base.B2i32(fh == cm)|base.B2i32(ck == cm) != 0 {
		goto bb
	}
	cn = aA
bc:
	fk = m.G1
	if fk == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fu = m.G1
	if fu == 1 {
		i = d
		j = c
		k = e
		l = az
		n = u
		o = G
		p = g
		q = 2
		goto a
	}
	h = co
	goto M
a5:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 24
	e1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(R)))
	e3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	a8 = e2
	a9 = e3
	ba = e4
	aA = e5
	ci = e7
	cj = e6
	goto a6
be:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a8
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = bc
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 24
	co = 0
	goto i
a7:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ck = fe
	goto a8
a9:
	fg = m.G0
	bb = fg - 16
	m.G0 = bb
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cl
	bc = cl
	bd = bb
	goto ba
bb:
	m.StepsLeft = b - 1
	fi = Fn4149(m, bc, a8, a9, ba, aA)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto be
	}
	cn = fi
	goto bc
bd:
	m.G0 = bd + 16
	co = cn
	goto i
N:
	if h == 0 {
		H = d
		I = c
		J = e
		K = h
		L = G
		goto b
	}
	if h&3 != 0 {
		H = d
		I = c
		J = e
		K = h
		L = G
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	if fw&31 != 5 {
		H = d
		I = c
		J = e
		K = h
		L = G
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if be < 0 {
		H = d
		I = c
		J = e
		K = h
		L = be
		goto b
	}
	aa = h + 16
	r = be
	goto O
P:
	m.StepsLeft = b - 1
	fy = Fn4592(m, r)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		i = d
		j = aa
		k = e
		l = h
		n = u
		o = r
		p = g
		q = 3
		goto a
	}
	ab = fy
	goto Q
R:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fB&32 != 0 {
		goto bf
	}
	bf = aa
bg:
	fD = base.B2i32(r == 0)
	if r == 0 {
		bg = fD
		goto j
	}
	cp = base.B2i32(r == 0)
	if r == 0 {
		bg = cp
		goto j
	}
	base.MemoryCopy(m, ab, bf, r)
	bg = cp
j:
	aB = d + 12
	bh = bf
	bi = bg
	goto S
bf:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	bf = fC
	goto bg
T:
	fF = m.G1
	if fF == 2 {
		goto bh
	}
	bk = 0
	bl = ab
	bm = r
bi:
	fN = m.G1
	fO = m.G1
	if fO == 2 {
		goto bj
	}
	cq = 0
bk:
	if base.B2i32(fN == 0)|base.B2i32(cq == 0) != 0 {
		goto bl
	}
	B = bk
bm:
	fX = m.G1
	if fX == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f7 = m.G1
	if f7 == 1 {
		i = aB
		j = bh
		k = ab
		l = bi
		n = u
		o = r
		p = g
		q = 4
		goto a
	}
	bo = cr
	goto U
bh:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(bj)))
	fL = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bk = fM
	bl = fK
	bm = fL
	goto bi
bo:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bl
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bk
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	cr = 0
	goto k
bj:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	cq = fU
	goto bk
bl:
	m.StepsLeft = b - 1
	fV = Fn4592(m, 32)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto bo
	}
	B = fV
	goto bm
bn:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = 0
	cr = B
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo
	aX = u
	goto e
W:
	ga = 18890484
	gb = *(*int32)(unsafe.Add(a, _consts[73]))
	cs = ga
	ct = gb
	goto X
Z:
	aC = cu
	goto aa
ab:
	if aC != 0 {
		cW = aC
		bN = u
		goto ar
	}
	ge = *(*int32)(unsafe.Add(a, _consts[74]))
	if ge != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 18890564
bp:
	if uint32(t) <= 76 {
		goto bq
	}
	cv = 0
br:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[75]))))
	ac = gf + 18664880
	goto ac
bq:
	cv = t
	goto br
ad:
	bp = 0
	gh = m.G1
	if gh == 2 {
		goto bs
	}
	aD = ac
	br = bp
	cw = bp
bt:
	gq = m.G1
	if gq == 2 {
		goto bu
	}
	bs = bp
bv:
	gx = m.G1
	if gx == 0 {
		goto bw
	}
	aE = cw
bx:
	gz = m.G1
	cx = 0
	if base.B2i32(gz == cx)|base.B2i32(bs == cx) != 0 {
		goto by
	}
	aF = br
bz:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bs == 1) != 0 {
		goto bA
	}
bB:
	gF = m.G1
	if gF == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gP = m.G1
	if gP == 1 {
		i = ac
		j = s
		k = v
		l = t
		n = u
		o = C
		p = g
		q = 5
		goto a
	}
	D = cB
	goto ae
bs:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 12
	gl = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(bq)))
	gn = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	aD = gm
	br = gp
	cw = gn
	goto bt
m:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = cA
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = cz
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 12
	cB = 0
	goto l
bu:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bs = gw
	goto bv
bw:
	m.StepsLeft = b - 1
	gy = Fn9840(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = gy
	goto bx
by:
	m.StepsLeft = b - 1
	gA = Fn7558(m, aE)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		cz = br
		cA = 0
		goto m
	}
	aF = gA
	goto bz
bA:
	m.StepsLeft = b - 1
	gD = Fn7565(m, aF, aD, aE)
	a = m.M
	b = m.StepsLeft
	cy = 1
	gE = m.G1
	if gE == cy {
		cz = aF
		cA = cy
		goto m
	}
	goto bB
bC:
	cB = aF
	goto l
af:
	m.StepsLeft = b - 1
	gR = Fn7565(m, D, 16994035, 4)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		i = ac
		j = s
		k = v
		l = t
		n = D
		o = C
		p = g
		q = 6
		goto a
	}
	bu = gR
	goto ag
ah:
	bv = 0
	gU = m.G1
	if gU == 2 {
		goto bD
	}
	bx = D
	w = s
	cC = bv
bE:
	g2 = m.G1
	if g2 == 2 {
		goto bF
	}
	by = bv
bG:
	g9 = m.G1
	if g9 == 0 {
		goto bH
	}
	cD = bv
	aG = cC
bI:
	hb = m.G1
	if hb == 0 {
		goto bJ
	}
bK:
	hd = m.G1
	cE = 0
	if base.B2i32(hd == cE)|base.B2i32(by == cE) != 0 {
		goto bL
	}
	bA = w
bM:
	hg = m.G1
	if hg == 0 {
		goto bN
	}
bO:
	aH = bA
bP:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(by == 1) != 0 {
		goto bQ
	}
	cG = aH
bR:
	hk = m.G1
	if hk == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hu = m.G1
	if hu == 1 {
		i = bu
		j = s
		k = v
		l = t
		n = D
		o = C
		p = g
		q = 7
		goto a
	}
	cK = cJ
	goto ai
bD:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 12
	gY = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bx = gZ
	w = g0
	cC = g1
	goto bE
o:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = cI
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = aG
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	cJ = 0
	goto n
bF:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	by = g8
	goto bG
bH:
	ha = m.G0
	bz = ha - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = w
	cD = base.B2i32(w == 0)
	aG = bz
	goto bI
bJ:
	if cD != 0 {
		goto p
	}
	if w&3 != 0 {
		goto p
	}
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if hc&31 == 5 {
		aH = w
		goto bP
	}
p:
	goto bK
bL:
	m.StepsLeft = b - 1
	he = Fn6094(m, w, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		cH = w
		cI = 0
		goto o
	}
	bA = he
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bA
	goto bO
bQ:
	m.StepsLeft = b - 1
	hi = Fn7633(m, bx, aH)
	a = m.M
	b = m.StepsLeft
	cF = 1
	hj = m.G1
	if hj == cF {
		cH = aH
		cI = cF
		goto o
	}
	cG = hi
	goto bR
bS:
	m.G0 = aG + 16
	cJ = cG
	goto n
aj:
	hw = *(*int32)(unsafe.Add(a, _consts[76]))
	ad = hw
	goto ak
al:
	cL = 0
	hy = m.G1
	if hy == 2 {
		goto bT
	}
	bD = ad
	bE = D
	cM = cL
bU:
	hG = m.G1
	if hG == 2 {
		goto bV
	}
	bF = cL
bW:
	hN = m.G1
	if hN == 0 {
		goto bX
	}
	aI = bE
	aJ = cM
bY:
	hQ = m.G1
	cN = 0
	if base.B2i32(hQ == cN)|base.B2i32(bF == cN) != 0 {
		goto bZ
	}
	cO = aI
b0:
	hT = m.G1
	if hT != 0 {
		goto b1
	}
	aK = aJ + 8
b2:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(bF == 1) != 0 {
		goto b3
	}
	cP = aK
b4:
	hX = m.G1
	if hX == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h7 = m.G1
	if h7 == 1 {
		i = ad
		j = s
		k = v
		l = t
		n = D
		o = C
		p = g
		q = 8
		goto a
	}
	T = cS
	goto am
bT:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 12
	hC = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(bC)))
	hE = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = hD
	bE = hF
	cM = hE
	goto bU
r:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = cR
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bD
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = aJ
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 12
	cS = 0
	goto q
bV:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	bF = hM
	goto bW
bX:
	hO = m.G0
	ae = hO - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bE
	hP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = hP
	aI = ae + 8
	aJ = ae
	goto bY
bZ:
	m.StepsLeft = b - 1
	hR = Fn7606(m, aI)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		cQ = aI
		cR = 0
		goto r
	}
	cO = hR
	goto b0
b1:
	aK = cO
	goto b2
b3:
	bG = 1
	m.StepsLeft = b - 1
	hV = Fn6087(m, bG, aK, bD)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == bG {
		cQ = aK
		cR = bG
		goto r
	}
	cP = hV
	goto b4
b5:
	m.G0 = aJ + 16
	cS = cP
	goto q
an:
	m.StepsLeft = b - 1
	h9 = Fn7939(m, 16856718, 5)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		i = ad
		j = s
		k = v
		l = t
		n = T
		o = C
		p = g
		q = 9
		goto a
	}
	aL = h9
	goto ao
ap:
	ic = m.G1
	if ic == 2 {
		goto b6
	}
	aM = T
	bJ = aL
	bK = s
b7:
	il = m.G1
	if il == 2 {
		goto b8
	}
	bL = 0
b9:
	is = m.G1
	cT = 0
	if base.B2i32(is == cT)|base.B2i32(bL == cT) != 0 {
		goto ca
	}
cb:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(bL == 1) != 0 {
		goto cc
	}
cd:
	ix = m.G1
	if ix == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iH = m.G1
	if iH == 1 {
		i = aL
		j = s
		k = v
		l = t
		n = T
		o = C
		p = g
		q = 10
		goto a
	}
	goto aq
b6:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 12
	ih = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(bI)))
	ij = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	aM = ii
	bJ = ij
	bK = ik
	goto b7
t:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = cV
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aM
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bK
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 12
	goto s
b8:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	bL = ir
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn8498(m, aM)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		cV = 0
		goto t
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	iv = Fn8501(m, aM, bJ, bK)
	a = m.M
	b = m.StepsLeft
	cU = 1
	iw = m.G1
	if iw == cU {
		cV = cU
		goto t
	}
	goto cd
as:
	bO = 0
	iK = m.G1
	if iK == 2 {
		goto ce
	}
	x = t
	bP = s
	cX = bO
	cY = bO
cf:
	iT = m.G1
	if iT == 2 {
		goto cg
	}
	af = bO
ch:
	i0 = m.G1
	if i0 == 0 {
		goto ci
	}
	aP = bP
	y = cX
	bQ = cY
cj:
	i3 = m.G1
	cZ = 0
	if base.B2i32(i3 == cZ)|base.B2i32(af == cZ) != 0 {
		goto ck
	}
	aQ = aP
cl:
	i6 = m.G1
	if i6 == 0 {
		goto cm
	}
	aR = aQ
cn:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(af == 1) != 0 {
		goto co
	}
	c1 = aR
cp:
	ja = m.G1
	if ja != 0 {
		goto cq
	}
	ag = y + 15
cr:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(af == 2) != 0 {
		goto cs
	}
	bR = x
ct:
	je = m.G1
	if je == 0 {
		aS = bR
		c5 = ag
		goto cu
	}
	c2 = bR
	c3 = ag
cv:
	jf = m.G1
	if jf == 0 {
		goto cw
	}
	c4 = c2
cx:
	aS = c4
	c5 = c3
cu:
	jh = m.G1
	if jh != 0 {
		goto cy
	}
	bS = y + 8
cz:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(af == 3) != 0 {
		goto cA
	}
	c7 = aS
cB:
	jl = m.G1
	if jl == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jv = m.G1
	if jv == 1 {
		i = cW
		j = s
		k = v
		l = t
		n = bN
		o = C
		p = g
		q = 11
		goto a
	}
	c9 = c8
	goto at
ce:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 16
	iO = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(aN)))
	iQ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	x = iP
	bP = iS
	cX = iQ
	cY = iR
	goto cf
d:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = aV
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bQ
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 16
	c8 = 0
	goto u
cg:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	af = iZ
	goto ch
ci:
	i1 = m.G0
	aO = i1 - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bP
	i2 = *(*int32)(unsafe.Add(a, _consts[77]))
	aP = i2
	y = aO
	bQ = aO + 28
	goto cj
ck:
	m.StepsLeft = b - 1
	i4 = Fn7464(m, aP, x, bQ)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		aT = x
		aU = aP
		aV = 0
		goto d
	}
	aQ = i4
	goto cl
cm:
	if aQ != 0 {
		c2 = x
		c3 = aQ
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	aR = y + 15
	goto cn
co:
	m.StepsLeft = b - 1
	i8 = Fn7444(m, aR, 13, 16904115, y)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	i9 = m.G1
	if i9 == c0 {
		aT = x
		aU = aR
		aV = c0
		goto d
	}
	c1 = i8
	goto cp
cq:
	ag = c1
	goto cr
cs:
	m.StepsLeft = b - 1
	jc = Fn4093(m, x, ag)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		aT = x
		aU = ag
		aV = 2
		goto d
	}
	bR = jc
	goto ct
cw:
	jg = *(*int32)(unsafe.Add(a, uint32(y)+28))
	c4 = jg
	goto cx
cy:
	bS = c5
	goto cz
cA:
	c6 = 1
	m.StepsLeft = b - 1
	jj = Fn6087(m, c6, bS, aS)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == c6 {
		aT = aS
		aU = bS
		aV = 3
		goto d
	}
	c7 = jj
	goto cB
cC:
	m.G0 = y + 32
	c8 = c7
	goto u
au:
	m.G0 = A + 32
	m.StepsLeft = b
	return aX
}
func Fn6192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d8, d9, ea, eb, ec, y, ed, ee, ef, eg, eh, ei, ej, e, f int32
	var b3, a5, b4, u, z, ek, el, em, en, eo, ep, eq, i, er, es, b5 int32
	var et, aj, v, eu, b6, ev, ew, ex, ey, ez, b7, eA, eB, ak, a6, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, b8, eK, eL, b9, eM, eN, eO, eP, eQ int32
	var eR, eS, ca, eT, eU, eV, cb, eW, d, eX, S, eY, cc, cd, a7, eZ int32
	var al, e0, e1, e2, e3, e4, am, e5, e6, e7, e8, h, ce, cf, an, e9 int32
	var fa, fb, fc, fd, fe, ff, I, fg, fh, cg, fi, T, J, fj, ch, fk int32
	var ci, fl, fm, K, fn, cj, fo, a8, ck, a9, ao, fp, fq, cl, fr, ap int32
	var fs, aq, ba, ft, fu, fv, U, V, fw, fx, fy, ar, fz, fA, fB, fC int32
	var cm, cn, co, fD, fE, bb, fF, fG, fH, W, X, Y, Z, fI, fJ, fK int32
	var fL, fM, fN, as, fO, fP, fQ, cp, cq, fR, cr, fS, fT, cs, fU, fV int32
	var ct, A, aa, fW, cu, fX, fY, fZ, f0, f1, cv, f2, f3, at, cw, f4 int32
	var bc, f5, f6, f7, f8, f9, ga, gb, gc, cx, gd, ge, bd, gf, cy, gg int32
	var gh, be, gi, gj, gk, gl, gm, gn, cz, gp, gq, gr, cA, gs, au, gt int32
	var gu, gv, gw, gx, gy, j, gz, gA, gB, gC, gD, gE, gF, gG, gH, cB int32
	var ab, cC, c, bf, cD, L, cE, N, gI, gJ, gK, gL, gM, gN, gO, bg int32
	var gP, gQ, bh, gR, gS, av, gT, aw, gU, cF, ax, gV, bi, O, cG, cH int32
	var cI, cJ, bj, cK, cL, cM, bk, cN, cO, gW, ac, cP, bl, bm, ay, az int32
	var ad, gX, P, cQ, gY, gZ, aA, cR, Q, g0, cS, aB, bn, cT, bo, cU int32
	var g1, g2, cV, aC, g3, g4, g5, g6, g7, B, g8, g9, ha, hb, hc, hd int32
	var he, bp, C, bq, cW, cX, cY, br, hf, hg, hh, hi, hj, hk, hl, cZ int32
	var hm, bs, bt, hn, c0, w, c1, aD, c2, ho, hp, bu, hq, aE, c3, c4 int32
	var hr, bv, aF, hs, c5, bw, ht, c6, hu, hv, c7, hw, c8, bx, c9, aG int32
	var hx, hy, by, hz, hA, hB, hC, hD, hE, hF, D, hG, hH, hI, da, hJ int32
	var ae, hK, db, dc, aH, bz, bA, hL, dd, bB, de, hM, df, dg, aI, aJ int32
	var aK, R, hN, dh, bC, bD, hO, di, dj, dk, dl, bE, E, bF, dm, x int32
	var hP, dn, do, aL, aM, hQ, dp, hR, hS, dq, hT, dr, ds, hU, dt, hV int32
	var hW, bG, du, aN, dv, dw, dx, dy, dz, dA, dB, hX, hY, hZ, h0, h1 int32
	var h2, k, h3, h4, h5, dC, h6, F, h7, h8, G, h9, af, ia, dD, ib int32
	var ic, id, ie, ig, bH, ih, ii, ij, aO, bI, aP, ik, il, im, in, io int32
	var ip, iq, bJ, ir, dE, is, it, aQ, iu, dF, iv, iw, dG, dH, ix, iy int32
	var iz, iA, iB, iC, bK, iD, iE, iF, dI, iG, bL, iH, aR, bM, iI, dJ int32
	var iJ, iK, iL, iM, iN, dK, iO, iP, ag, dL, iQ, iR, iS, iT, iU, iV int32
	var iW, dM, iX, iY, bN, iZ, dN, i0, i1, dO, i2, i3, i4, i5, i6, i7 int32
	var i8, dP, i9, ja, jb, dQ, jc, dR, ah, aS, jd, bO, je, jf, jg, jh int32
	var ji, bP, jj, jk, jl, bQ, l, dS, jm, jn, jo, jp, jq, jr, js, bR int32
	var jt, ju, bS, dT, aT, jv, jw, jx, dU, jy, jz, bT, jA, aU, jB, jC int32
	var dV, jD, dW, jE, dX, dY, jF, jG, jH, jI, jJ, jK, bU, jL, jM, jN int32
	var dZ, jO, bV, jP, d0, ai, aV, jQ, d1, bW, jR, d2, d3, aW, aX, jS int32
	var jT, jU, jV, jW, jX, bX, jY, jZ, j0, aY, bY, bZ, j1, j2, j3, j4 int32
	var j5, j6, j7, j8, d4, d5, j9, ka, d6, kb, kc, kd, ke, kf, kg, kh int32
	var b0, ki, kj, kk, d7, kl, b1, km, aZ, a0, a1, a2, a3, a4, kn, ko int32
	var b2, kp, kq, kr, n, o, p, q, r, s, t, ks, kt, ku, kv, kw int32
	var kx, H, ky, kz, kA int32
	g = 0
	d8 = m.G1
	if d8 == 2 {
		goto B
	}
	e = l0
	f = l1
	b3 = g
	a5 = g
	b4 = g
	u = g
	z = g
C:
	ek = m.G1
	if ek == 2 {
		goto D
	}
	i = g
E:
	er = m.G1
	if er == 0 {
		goto F
	}
	aj = b3
	v = b4
G:
	eu = m.G1
	b6 = 0
	if base.B2i32(eu == b6)|base.B2i32(i == b6) != 0 {
		goto H
	}
	d = aj
I:
	eX = m.G1
	if eX != 0 {
		goto J
	}
	S = base.B2i32(d == 0)
K:
	eY = m.G1
	if eY == 0 {
		goto L
	}
	a7 = S
M:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(i == 1) != 0 {
		goto N
	}
	cr = a7
O:
	fS = m.G1
	if fS == 0 {
		goto P
	}
	A = cr
	aa = z
Q:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 2) != 0 {
		goto R
	}
	au = u
S:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(i == 3) != 0 {
		goto T
	}
	F = aa
U:
	h7 = m.G1
	if h7 == 0 {
		goto V
	}
	G = au
W:
	h9 = m.G1
	if h9 == 0 {
		goto X
	}
	af = A
Y:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	bL = d
aa:
	iH = m.G1
	if iH == 0 {
		ah = bL
		aS = af
		goto ab
	}
	aR = bL
	bM = af
ac:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(i == 5) != 0 {
		goto ad
	}
	dR = aR
ae:
	ah = dR
	aS = bM
ab:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(i == 6) != 0 {
		goto af
	}
	bV = f
ag:
	jP = m.G1
	if jP == 0 {
		goto ah
	}
	aW = e
	aX = bV
ai:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
	b1 = ah
ak:
	km = m.G1
	if km == 0 {
		goto al
	}
	aZ = aW
	a0 = aX
	a1 = b1
	a2 = aS
	a3 = G
	a4 = F
f:
	kn = m.G1
	if kn == 0 {
		goto am
	}
	b2 = aZ
an:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
ap:
	kr = m.G1
	if kr == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 28
	ec = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = ed
	f = ej
	b3 = ee
	a5 = ef
	b4 = eg
	u = eh
	z = ei
	goto C
a:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = t
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = s
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 28
	m.StepsLeft = b
	return 0
D:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	i = eq
	goto E
F:
	es = m.G0
	b5 = es - 16
	m.G0 = b5
	et = *(*int32)(unsafe.Add(a, _consts[78]))
	aj = et
	v = b5
	goto G
H:
	ev = m.G1
	if ev == 2 {
		goto ar
	}
	ak = e
	a6 = aj
as:
	eC = m.G1
	eD = m.G1
	if eD == 2 {
		goto at
	}
	b8 = 0
au:
	if base.B2i32(eC == 0)|base.B2i32(b8 == 0) != 0 {
		goto av
	}
	b9 = ak
aw:
	eM = m.G1
	if eM == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		n = e
		o = f
		p = aj
		q = a5
		r = u
		s = z
		t = 0
		goto a
	}
	d = cb
	goto I
ar:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(b7)))
	eB = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ak = eA
	a6 = eB
	goto as
ay:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ak
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = a6
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 8
	cb = 0
	goto i
at:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	b8 = eJ
	goto au
av:
	m.StepsLeft = b - 1
	eK = Fn8485(m, ak, a6, 2)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto ay
	}
	b9 = eK
	goto aw
ax:
	cb = b9
	goto i
J:
	S = a5
	goto K
L:
	if S != 0 {
		aZ = e
		a0 = f
		a1 = d
		a2 = S
		a3 = u
		a4 = z
		goto f
	}
	if d&3 != 0 {
		aZ = e
		a0 = f
		a1 = d
		a2 = S
		a3 = u
		a4 = z
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = base.B2i32(cc&31 != 5)
	if cc&31 != 5 {
		aZ = e
		a0 = f
		a1 = d
		a2 = cd
		a3 = u
		a4 = z
		goto f
	}
	a7 = cd
	goto M
N:
	al = 0
	e0 = m.G1
	if e0 == 2 {
		goto az
	}
	h = d
	ce = al
	cf = al
	an = al
aA:
	e9 = m.G1
	if e9 == 2 {
		goto aB
	}
	I = al
aC:
	fg = m.G1
	if fg == 0 {
		goto aD
	}
	T = ce
	J = cf
aE:
	fj = m.G1
	if T != 0 {
		goto aF
	}
	ch = 1
aG:
	if ch != 0 {
		goto aH
	}
	a9 = T
	ao = an
aI:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(I == 1) != 0 {
		goto aJ
	}
	ap = a9
aK:
	fs = m.G1
	if fs == 0 {
		goto aL
	}
	aq = ap
	ba = ao
j:
	ft = m.G1
	if ft == 0 {
		goto aM
	}
	U = aq
	V = ba
aN:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(I == 2) != 0 {
		goto aO
	}
	ar = h
aP:
	fz = m.G1
	if fz == 0 {
		goto aQ
	}
aR:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(I == 3) != 0 {
		goto aS
	}
aT:
	fC = m.G1
	if fC == 0 {
		goto aU
	}
	cm = ar
	cn = U
	co = V
aV:
	fD = m.G1
	if fD == 0 {
		goto aW
	}
	bb = cm
aX:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(I == 4) != 0 {
		goto aY
	}
aZ:
	fH = m.G1
	if fH == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cq = 1
	fR = m.G1
	if fR == cq {
		n = e
		o = f
		p = d
		q = a7
		r = u
		s = z
		t = cq
		goto a
	}
	cr = cp
	goto O
az:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 16
	e4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(am)))
	e6 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h = e5
	ce = e8
	cf = e6
	an = e7
	goto aA
b:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Z
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(as))) = W
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = Y
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	cp = 0
	goto k
aB:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	I = ff
	goto aC
aD:
	fh = m.G0
	cg = fh - 16
	m.G0 = cg
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	T = base.B2i32(uint32(fi&532676608) < 12582912)
	J = cg
	goto aE
aF:
	ch = fj
	goto aG
aH:
	fk = m.G1
	ci = 0
	if base.B2i32(fk == ci)|base.B2i32(I == ci) != 0 {
		goto a1
	}
	K = T
a2:
	fn = m.G1
	if fn == 0 {
		goto a3
	}
	ck = an
a4:
	a9 = K
	ao = ck
	goto aI
a1:
	m.StepsLeft = b - 1
	fl = Fn4285(m, h)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		W = h
		X = T
		Y = an
		Z = 0
		goto b
	}
	K = fl
	goto a2
a3:
	cj = *(*int32)(unsafe.Add(a, uint32(K+12)))
	fo = base.B2i32(cj != 1)
	if cj != 1 {
		aq = K
		ba = fo
		goto j
	}
	m.StepsLeft = b - 1
	a8 = Fn3565(m, K)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		aq = K
		ba = a8
		goto j
	}
	ck = a8
	goto a4
aJ:
	m.StepsLeft = b - 1
	fq = Fn7615(m, h)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fr = m.G1
	if fr == cl {
		W = h
		X = a9
		Y = ao
		Z = cl
		goto b
	}
	ap = fq
	goto aK
aL:
	if ap == 0 {
		cm = h
		cn = ap
		co = ao
		goto aV
	}
	m.G0 = J + 16
	cp = h
	goto k
aM:
	fu = *(*int32)(unsafe.Add(a, _consts[79]))
	fv = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	U = fv
	V = fu
	goto aN
aO:
	m.StepsLeft = b - 1
	fx = Fn7660(m, h)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		W = h
		X = U
		Y = V
		Z = 2
		goto b
	}
	ar = fx
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(J))) = U
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16997357, J)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		W = ar
		X = U
		Y = V
		Z = 3
		goto b
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	fE = *(*int32)(unsafe.Add(a, _consts[17]))
	bb = fE
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3993(m, bb, 16868077, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		W = bb
		X = cn
		Y = co
		Z = 4
		goto b
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fT
	cs = d + 16
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fU&32 != 0 {
		goto a5
	}
	ct = cs
a6:
	A = ct
	aa = v + 8
	goto Q
a5:
	fV = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = fV
	goto a6
R:
	cu = 0
	fX = m.G1
	if fX == 2 {
		goto a7
	}
	at = d
	cw = cu
a8:
	f4 = m.G1
	if f4 != 0 {
		goto a9
	}
	bc = 0
ba:
	f5 = m.G1
	f6 = m.G1
	if f6 == 2 {
		goto bb
	}
	cx = cu
bc:
	if base.B2i32(f5 == 0)|base.B2i32(cx == 0) != 0 {
		goto bd
	}
	bd = at
be:
	gf = m.G1
	if gf == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gs = m.G1
	if gs == 1 {
		n = e
		o = f
		p = d
		q = A
		r = u
		s = aa
		t = 2
		goto a
	}
	au = cA
	goto S
bg:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = at
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = bc
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 8
	cA = 0
	goto l
a7:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	at = f2
	cw = f3
	goto a8
a9:
	bc = cw
	goto ba
bb:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cx = gc
	goto bc
bd:
	m.StepsLeft = b - 1
	gd = Fn3568(m, at)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto bg
	}
	bd = gd
	goto be
bf:
	if bd < 0 {
		be = bc
		goto m
	}
	cy = bd & 16777215
	gg = *(*int32)(unsafe.Add(a, _consts[61]))
	if gg <= cy {
		be = 0
		goto m
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cy<<4)+uint32(_consts[62])))
	be = gh
m:
	cA = be
	goto l
T:
	gu = m.G1
	if gu == 2 {
		goto bh
	}
	cB = 0
	ab = g
	cC = g
	c = A
	bf = g
	cD = g
	L = aa
	cE = g
	N = au
bi:
	gI = m.G1
	if gI == 2 {
		goto bj
	}
	bg = g
bk:
	gP = m.G1
	if gP == 0 {
		goto bl
	}
	bm = cB
	ay = cC
	az = cD
	ad = cE
bm:
	gX = m.G1
	if gX|ay == 0 {
		goto bn
	}
	g2 = m.G1
	cV = 0
	if base.B2i32(g2 == cV)|base.B2i32(bg == cV) != 0 {
		goto bo
	}
	ae = bm
bp:
	hK = m.G1
	if hK == 0 {
		goto bq
	}
	dc = ay
br:
	aH = ae
	bz = ab
	bA = dc
n:
	hL = m.G1
	if hL == 0 {
		goto bs
	}
	df = bA
	dg = c
bt:
	aI = aH
	aJ = bz
	aK = df
	R = dg
g:
	hN = m.G1
	if hN == 0 {
		goto bu
	}
	di = aI
	dj = aJ
	dk = aK
	dl = bf
	bE = az
bv:
	E = di
	bF = dj
	dm = dk
	x = dl
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	if hP == 0 {
		goto bx
	}
	aL = bF
	aM = dm
by:
	hQ = m.G1
	if bE != 0 {
		goto bz
	}
	dp = 1
bA:
	if dp != 0 {
		goto bB
	}
	ds = aL
bC:
	hU = m.G1
	if hU == 0 {
		goto bD
	}
o:
	hW = m.G1
	if hW == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h6 = m.G1
	if h6 == 1 {
		n = e
		o = f
		p = d
		q = A
		r = au
		s = aa
		t = 3
		goto a
	}
	F = dC
	goto U
bh:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 36
	gy = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	gA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	gE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gF = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cB = gH
	ab = gB
	cC = gC
	c = gz
	bf = gD
	cD = gE
	L = gG
	cE = gF
	N = gA
	goto bi
q:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = dB
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dw
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = dz
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = dA
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ad
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 36
	dC = 0
	goto p
bj:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bg = gO
	goto bk
bl:
	if N == 0 {
		goto bF
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(N+68)))
	bh = gQ & 16777215
bG:
	if L != 0 {
		goto bH
	}
	if c&3 == 0 {
		O = c
		goto c
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gS == 0 {
		goto bI
	}
	av = c + 1
	if av&3 == 0 {
		O = av
		goto c
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gT == 0 {
		ac = av
		goto d
	}
	aw = c + 2
	if aw&3 == 0 {
		O = aw
		goto c
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if gU == 0 {
		ac = aw
		goto d
	}
	cF = 3
	ax = c + cF
	if ax&cF == 0 {
		O = ax
		goto c
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if gV == 0 {
		ac = ax
		goto d
	}
	bi = c + 4
	if bi&3 != 0 {
		ac = bi
		goto d
	}
	O = bi
c:
	cG = O - 5
	cH = O - 4
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 4
	cJ = cG + cI
	bj = cH + cI
	cK = *(*int32)(unsafe.Add(a, uint32(bj)))
	cL = -2139062144
	if (16843008-cK|cK)&cL == cL {
		cG = cJ
		cH = bj
		goto bJ
	}
	cM = cJ
	bk = bj
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 1
	cO = cM + cN
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if gW != 0 {
		cM = cO
		bk = bk + cN
		goto bK
	}
	ac = cO
d:
	cP = ac - c
bL:
	bl = cP
bM:
	bm = bl
	ay = base.B2i32(2 < uint32(bh))
	az = bh
	ad = bl + c
	goto bm
bF:
	bh = 0
	goto bG
bH:
	gR = *(*int32)(unsafe.Add(a, uint32(L)))
	bl = gR
	goto bM
bI:
	cP = 0
	goto bL
bn:
	P = ad - 1
	cQ = ab
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = base.B2i32(uint32(P) < uint32(c))
	if uint32(P) < uint32(c) {
		aI = P
		aJ = cQ
		aK = gY
		R = c
		goto g
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aA = P - 1
	if gZ == 47 {
		P = aA
		cQ = aA
		goto bN
	}
	cR = aA
	Q = aA
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = base.B2i32(uint32(Q) < uint32(c))
	if uint32(Q) < uint32(c) {
		aI = cR
		aJ = Q
		aK = g0
		R = c
		goto g
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aB = Q - 1
	if cS != 47 {
		cR = cS
		Q = aB
		goto bO
	}
	bn = aB + 1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = base.B2i32(uint32(c) < uint32(bn))
	if cT == 0 {
		goto bQ
	}
	bo = bn - 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	g1 = base.B2i32(cU == 47)
	if cU == 47 {
		bn = bo
		goto bP
	}
	aH = bo + 1
	bz = aB
	bA = g1
	goto n
bQ:
	aH = c
	bz = aB
	bA = cT
	goto n
bo:
	aC = 0
	g3 = m.G1
	if g3 == 2 {
		goto bR
	}
	bp = c
	C = ad
	bq = N
	cW = aC
	cX = aC
	cY = aC
	br = 1
bS:
	hf = m.G1
	if hf == 2 {
		goto bT
	}
	cZ = aC
bU:
	hm = m.G1
	if hm == 0 {
		goto bV
	}
	bs = cW
	bt = cX
bW:
	hn = m.G1
	if hn == 0 {
		goto bX
	}
	c0 = bt
bY:
	w = bp
	c1 = bs
	aD = c0
	c2 = cY
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = m.G1
	if ho == 0 {
		goto b0
	}
	bu = c1
b1:
	hq = m.G1
	if hq == 0 {
		goto b2
	}
	bv = bu
	aF = c2
b3:
	hs = m.G1
	if aF != 0 {
		goto b4
	}
	c5 = 1
b5:
	bw = 0
	ht = m.G1
	if base.B2i32(ht == bw)|base.B2i32(cZ == bw) != 0 {
		goto b6
	}
	c6 = bw
b7:
	if c6 != 0 {
		goto b8
	}
	c7 = bv
b9:
	hw = m.G1
	if hw != 0 {
		goto ca
	}
	c8 = c7 + w
cb:
	bx = aD
	c9 = aF
	aG = c8
cc:
	hx = m.G1
	if hx == 0 {
		goto cd
	}
ce:
	by = bx
r:
	hz = m.G1
	if hz == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hJ = m.G1
	if hJ == 1 {
		dv = bm
		dw = ab
		dx = ay
		dy = c
		dz = bf
		dA = az
		dB = 0
		goto q
	}
	ae = da
	goto bp
bR:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 28
	g7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(B)))
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(B)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(B)+20))
	hd = *(*int32)(unsafe.Add(a, uint32(B)+24))
	he = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = g8
	C = he
	bq = ha
	cW = hb
	cX = hc
	cY = hd
	br = g9
	goto bS
cg:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(D))) = w
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = aF
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 28
	da = 0
	goto s
bT:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	cZ = hl
	goto bU
bV:
	bs = base.B2i32(uint32(C) <= uint32(bp))
	bt = 0
	goto bW
bX:
	if bs != 0 {
		by = bt
		goto r
	}
	c0 = 0
	goto bY
b0:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bu = base.B2i32(hp != 47)
	goto b1
b2:
	if bu != 0 {
		bv = 1
		aF = base.B2i32(br == 0)
		goto b3
	}
	aE = w + 1
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) <= uint32(aE) {
		by = aD
		goto r
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	c4 = aE + 1
	hr = base.B2i32(c3 == 47)
	if c3 == 47 {
		aE = c4
		goto ch
	}
	bx = w
	c9 = hr
	aG = c4 - 1
	goto cc
b4:
	c5 = hs
	goto b5
b6:
	c6 = c5
	goto b7
b8:
	m.StepsLeft = b - 1
	hu = Fn3608(m, w, C, bq)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto cg
	}
	c7 = hu
	goto b9
ca:
	c8 = w
	goto cb
cd:
	hy = base.B2i32(uint32(aG) < uint32(C))
	if uint32(aG) < uint32(C) {
		w = aG
		c1 = hy
		aD = bx
		c2 = c9
		goto bZ
	}
	goto ce
cf:
	da = by
	goto s
bq:
	db = base.B2i32(ae == 0)
	if ae == 0 {
		aI = ae
		aJ = ab
		aK = db
		R = c
		goto g
	}
	dc = db
	goto br
bs:
	dd = aH
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = dd + 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	hM = base.B2i32(de == 47)
	if de == 47 {
		dd = bB
		goto ci
	}
	df = hM
	dg = bB
	goto bt
bu:
	dh = R - 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = dh + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	hO = base.B2i32(bD == 46)
	if bD == 46 {
		dh = bC
		goto cj
	}
	di = bC
	dj = bD
	dk = hO
	dl = 0
	bE = base.B2i32(uint32(az) < 3)
	goto bv
bx:
	dn = bF & 255
	switch dn - 46 {
	case 0:
		do = E
		goto ck
	case 1:
		goto o
	default:
	}
	if dn == 0 {
		goto o
	}
	do = x
ck:
	aL = 1
	aM = do
	goto by
bz:
	dp = hQ
	goto bA
bB:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(bg == 1) != 0 {
		goto cl
	}
	dr = aL
cm:
	ds = dr
	goto bC
cl:
	m.StepsLeft = b - 1
	hS = Fn3608(m, E, ad, N)
	a = m.M
	b = m.StepsLeft
	dq = 1
	hT = m.G1
	if hT == dq {
		dv = E
		dw = aL
		dx = aM
		dy = R
		dz = x
		dA = bE
		dB = dq
		goto q
	}
	dr = hS
	goto cm
bD:
	dt = E + ds
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	E = dt
	bF = hV
	dm = aM
	x = aM
	goto bw
bE:
	if L != 0 {
		goto cn
	}
co:
	dC = x
	goto p
cn:
	bG = 0
	if x == bG {
		aN = bG
		goto h
	}
	if R == x {
		aN = bG
		goto h
	}
	du = 1
	if E == x+du {
		aN = du
		goto h
	}
	aN = E - x
h:
	*(*int32)(unsafe.Add(a, uint32(L))) = aN
	goto co
V:
	h8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	G = base.B2i32(h8 <= 0)
	goto W
X:
	if G != 0 {
		aR = d
		bM = A
		goto ac
	}
	af = F - A
	goto Y
Z:
	dD = 0
	ib = m.G1
	if ib == 2 {
		goto cp
	}
	aO = d
	bI = dD
	aP = af
cq:
	ik = m.G1
	if ik == 2 {
		goto cr
	}
	bJ = dD
cs:
	ir = m.G1
	dE = 0
	if base.B2i32(ir == dE)|base.B2i32(bJ == dE) != 0 {
		goto ct
	}
	aQ = aP
cu:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(bJ == 1) != 0 {
		goto cv
	}
cw:
	iw = m.G1
	if iw == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iG = m.G1
	if iG == 1 {
		n = e
		o = f
		p = d
		q = af
		r = G
		s = F
		t = 4
		goto a
	}
	bL = dI
	goto aa
cp:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 12
	ig = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(bH)))
	ii = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aO = ih
	bI = ii
	aP = ij
	goto cq
u:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = dH
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aO
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = dG
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 12
	dI = 0
	goto t
cr:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	bJ = iq
	goto cs
ct:
	m.StepsLeft = b - 1
	is = Fn7622(m, aO, bI, aP)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		dG = aP
		dH = 0
		goto u
	}
	aQ = is
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn7608(m, aQ, aO)
	a = m.M
	b = m.StepsLeft
	dF = 1
	iv = m.G1
	if iv == dF {
		dG = aQ
		dH = dF
		goto u
	}
	goto cw
cx:
	dI = aQ
	goto t
ad:
	dJ = 0
	iJ = m.G1
	if iJ == 2 {
		goto cy
	}
	ag = aR
	dL = dJ
cz:
	iQ = m.G1
	if iQ == 2 {
		goto cA
	}
	dM = dJ
cB:
	iX = m.G1
	if iX == 0 {
		goto cC
	}
	bN = dL
cD:
	iZ = m.G1
	dN = 0
	if base.B2i32(iZ == dN)|base.B2i32(dM == dN) != 0 {
		goto cE
	}
	dO = ag
cF:
	i2 = m.G1
	if i2 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jc = m.G1
	if jc == 1 {
		n = e
		o = f
		p = aR
		q = bM
		r = G
		s = F
		t = 5
		goto a
	}
	dR = dQ
	goto ae
cy:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 8
	iN = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(dK)))
	iP = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ag = iO
	dL = iP
	goto cz
cH:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ag
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = bN
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 8
	dQ = 0
	goto v
cA:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	dM = iW
	goto cB
cC:
	m.StepsLeft = b - 1
	iY = Fn6057(m, ag)
	a = m.M
	b = m.StepsLeft
	bN = iY
	goto cD
cE:
	m.StepsLeft = b - 1
	i0 = Fn7557(m, bN, ag)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto cH
	}
	dO = i0
	goto cF
cG:
	dQ = dO
	goto v
af:
	bO = 0
	je = m.G1
	if je == 2 {
		goto cI
	}
	bQ = ah
	l = f
	dS = bO
cJ:
	jm = m.G1
	if jm == 2 {
		goto cK
	}
	bR = bO
cL:
	jt = m.G1
	if jt == 0 {
		goto cM
	}
	dT = bO
	aT = dS
cN:
	jv = m.G1
	if jv == 0 {
		goto cO
	}
cP:
	jx = m.G1
	dU = 0
	if base.B2i32(jx == dU)|base.B2i32(bR == dU) != 0 {
		goto cQ
	}
	bT = l
cR:
	jA = m.G1
	if jA == 0 {
		goto cS
	}
cT:
	aU = bT
cU:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(bR == 1) != 0 {
		goto cV
	}
	dW = aU
cW:
	jE = m.G1
	if jE == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jO = m.G1
	if jO == 1 {
		n = e
		o = f
		p = ah
		q = aS
		r = G
		s = F
		t = 6
		goto a
	}
	bV = dZ
	goto ag
cI:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 12
	ji = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(bP)))
	jk = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	bQ = jj
	l = jk
	dS = jl
	goto cJ
x:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = dY
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aT
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 12
	dZ = 0
	goto w
cK:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	bR = js
	goto cL
cM:
	ju = m.G0
	bS = ju - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = l
	dT = base.B2i32(l == 0)
	aT = bS
	goto cN
cO:
	if dT != 0 {
		goto y
	}
	if l&3 != 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l)))
	if jw&31 == 5 {
		aU = l
		goto cU
	}
y:
	goto cP
cQ:
	m.StepsLeft = b - 1
	jy = Fn6094(m, l, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		dX = l
		dY = 0
		goto x
	}
	bT = jy
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bT
	goto cT
cV:
	m.StepsLeft = b - 1
	jC = Fn7633(m, bQ, aU)
	a = m.M
	b = m.StepsLeft
	dV = 1
	jD = m.G1
	if jD == dV {
		dX = aU
		dY = dV
		goto x
	}
	dW = jC
	goto cW
cX:
	m.G0 = aT + 16
	dZ = dW
	goto w
ah:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bV
	if e == 0 {
		goto z
	}
	if e&3 != 0 {
		goto z
	}
	ai = e + 4
e:
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aV == 0 {
		goto cY
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if jQ&8220 != 0 {
		goto cZ
	}
	d2 = aV
c0:
	d3 = d2
c1:
	aW = d3
	aX = v + 12
	goto ai
z:
	switch e {
	case 0:
		ai = 18725124
		goto e
	default:
	case 2:
		goto c2
	case 6:
		goto c3
	}
	if e&1 != 0 {
		goto c4
	}
	d0 = 18726620
c5:
	ai = d0
	goto e
c3:
	ai = 18725120
	goto e
c2:
	ai = 18725116
	goto e
c4:
	d0 = 18725052
	goto c5
cY:
	d3 = 0
	goto c1
cZ:
	d1 = aV
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d1+20)))
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if jR&8220 != 0 {
		d1 = bW
		goto c6
	}
	d2 = bW
	goto c0
aj:
	jT = m.G1
	if jT == 2 {
		goto c7
	}
	aY = 1
	bY = aX
	bZ = aW
c8:
	j1 = m.G1
	j2 = m.G1
	if j2 == 2 {
		goto c9
	}
	d4 = 0
da:
	if base.B2i32(j1 == 0)|base.B2i32(d4 == 0) != 0 {
		goto db
	}
	d6 = aY
dc:
	kb = m.G1
	if kb == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kl = m.G1
	if kl == 1 {
		n = aW
		o = aX
		p = ah
		q = aS
		r = G
		s = F
		t = 7
		goto a
	}
	b1 = d7
	goto ak
c7:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 12
	jX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(bX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aY = jY
	bY = jZ
	bZ = j0
	goto c8
de:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = d5
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aY
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 12
	d7 = 0
	goto A
c9:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	d4 = j8
	goto da
db:
	d5 = 0
	m.StepsLeft = b - 1
	j9 = Fn6086(m, aY, bY, bZ, d5)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		goto de
	}
	d6 = j9
	goto dc
dd:
	d7 = d6
	goto A
al:
	m.G0 = v + 16
	m.StepsLeft = b
	return b1
am:
	ko = *(*int32)(unsafe.Add(a, _consts[7]))
	b2 = ko
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, b2, 16856707, 0)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		n = b2
		o = a0
		p = a1
		q = a2
		r = a3
		s = a4
		t = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dc, dd, de, df, dg, b2, dh, di, ag, aT, dj, dk, dl, dm, dn int32
	var do, dp, dq, b3, dr, ds, dt, du, dv, d, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, G, b4, aU, g, V, ah, H, b5 int32
	var ai, I, J, K, L, N, dK, dL, dM, dN, dO, dP, dQ, h, dR, dS int32
	var b6, aj, R, dT, b7, W, X, dU, ak, dV, b8, b9, aV, dW, dX, ca int32
	var cb, Y, dY, al, S, dZ, T, Z, aa, d0, cc, ab, ac, d1, d2, d3 int32
	var cd, d4, ce, am, d5, d6, O, cf, cg, ch, c, d7, ci, d8, d9, ea int32
	var aW, cj, aX, ck, cl, cm, cn, l, co, i, n, j, o, cp, cq, cr int32
	var aY, cs, k, eb, ct, D, cu, P, Q, cv, ec, cw, ad, an, ed, ee int32
	var ef, eg, cx, ao, eh, ae, ei, cy, ej, E, aZ, ek, el, a0, ap, a1 int32
	var em, cz, en, eo, ep, eq, er, cA, es, et, aq, a2, eu, ev, ew, ex int32
	var ey, ez, eA, a3, eB, cB, eC, eD, a4, eE, cC, eF, eG, cD, cE, eH int32
	var eI, eJ, eK, eL, eM, cF, eN, eO, eP, eQ, eR, cG, a5, a6, eS, a7 int32
	var F, U, eT, cH, ar, cI, as, at, au, eU, a8, a9, cJ, ba, bb, eV int32
	var eW, av, eX, cK, eY, eZ, e0, e1, e2, cL, e3, e4, aw, bc, e5, e6 int32
	var e7, e8, e9, fa, fb, bd, fc, cM, fd, fe, be, ff, cN, fg, fh, cO int32
	var cP, fi, fj, fk, fl, fm, fn, cQ, fo, fp, fq, fr, fs, cR, ax, ay int32
	var af, az, ft, fu, bf, aA, fv, fw, cS, cT, bg, bh, bi, fx, bj, bk int32
	var bl, cU, bm, bn, bo, bp, bq, br, bs, bt, bu, fy, fz, aB, fA, cV int32
	var fB, fC, fD, fE, fF, cW, fG, fH, aC, bv, fI, fJ, fK, fL, fM, fN int32
	var fO, bw, fP, cX, fQ, fR, bx, fS, cY, fT, fU, cZ, c0, fV, fW, fX int32
	var fY, fZ, f0, c1, f1, f2, f3, f4, f5, by, bz, bA, aD, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, f6, f7, f8, bK, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, f9, ga, gb, aQ, gc, gd, bL, bM, bN, aR int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, ge, gf, c2, bX, c3, gg, gh int32
	var bY, gi, gj, gk, gl, gm, gn, gp, gq, aS, gr, gs, gt, gu, gv, gw int32
	var gx, bZ, gy, c4, gz, gA, b0, gB, b1, gC, gD, c5, c6, gE, gF, gG int32
	var gH, gI, c7, gJ, gK, gL, gM, gN, gO, gP, c8, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, gQ, gR, gS, gT, gU, gV, e int32
	var gW, gX, gY, c9, gZ, da, g0, g1, g2, g3, g4, g5, g6, db, g7, g8 int32
	var g9 int32
	_, _ = fv, gC
	f = 0
	dc = m.G1
	if dc == 2 {
		goto m
	}
	ag = l0
	aT = l1
n:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto o
	}
	b3 = 0
p:
	if base.B2i32(dj == 0)|base.B2i32(b3 == 0) != 0 {
		goto q
	}
	da = ag
r:
	g0 = m.G1
	if g0 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(b2)))
	di = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ag = dh
	aT = di
	goto n
t:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(db))) = ag
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = aT
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	m.StepsLeft = b
	return 0
o:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	b3 = dq
	goto p
q:
	dr = m.G1
	if dr == 2 {
		goto u
	}
	G = aT
	b4 = f
	aU = f
	g = ag
	V = f
	ah = f
	H = f
	b5 = f
	ai = f
	I = f
	J = f
	K = f
	L = f
	N = f
v:
	dK = m.G1
	if dK == 2 {
		goto w
	}
	h = f
x:
	dR = m.G1
	if dR == 0 {
		goto y
	}
	aj = b4
	R = b5
z:
	dT = m.G1
	if dT == 0 {
		goto A
	}
	W = aj
	X = aU
B:
	dU = m.G1
	if dU == 0 {
		goto C
	}
	ak = W
D:
	dV = m.G1
	b8 = 0
	if base.B2i32(dV == b8)|base.B2i32(h == b8) != 0 {
		goto E
	}
	ca = ah
F:
	cb = ak
	Y = ca
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	al = cb
	S = ai
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	T = al
	Z = X
	aa = Y
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	ab = G
	ac = V
M:
	d1 = m.G1
	if d1|ab == 0 {
		am = ac >> 1
		goto N
	}
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 1) != 0 {
		goto O
	}
	ce = ac
P:
	am = ce
N:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
	d6 = m.G1
	if d6 == 0 {
		bL = ab
		bM = T
		bN = Z
		aR = g
		bO = am
		bP = aa
		bQ = H
		bR = S
		bS = I
		bT = J
		bU = K
		bV = L
		bW = N
		goto b
	}
	O = ab
	cf = T
	cg = Z
	ch = am
	c = aa
R:
	d7 = m.G1
	if d7 == 0 {
		goto S
	}
	cl = cf
	cm = cg
	cn = ch
	l = S
	co = I
	i = J
	n = K
	j = L
	o = N
T:
	cp = cl
	cq = cm
	cr = g
	aY = cn
	cs = H
	k = co
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb != 0 {
		goto V
	}
	ct = aY<<2 + O
W:
	D = ct
	cu = cq
	P = cr
	Q = aY
	cv = cs
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = m.G1
	if ec == 0 {
		goto Y
	}
	ad = cu
	an = cv
Z:
	ed = m.G1
	if ed|an == 0 {
		ao = ad >> 1
		goto aa
	}
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 2) != 0 {
		goto ab
	}
	cx = ad
ac:
	ao = cx
aa:
	eh = m.G1
	if eh != 0 {
		goto ad
	}
	ae = base.B2i32(n&base.B2i32(ao == l) == 0)
ae:
	ei = m.G1
	if ei == 0 {
		goto af
	}
	a0 = ao
	ap = P
	a1 = ae
ag:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 3) != 0 {
		goto ah
	}
ai:
	eR = m.G1
	if eR == 0 {
		goto aj
	}
	cG = a0
	a5 = ap
	a6 = a1
ak:
	eS = m.G1
	if eS == 0 {
		goto al
	}
	a7 = cG
	F = a5
	U = a6
c:
	eT = m.G1
	if eT == 0 {
		goto am
	}
	as = D
	at = a7
	au = Q
an:
	eU = m.G1
	if eU == 0 {
		goto ao
	}
	a8 = as
	a9 = at
	cJ = F
	ba = au
	bb = U
ap:
	eV = m.G1
	if eV == 0 {
		goto aq
	}
	av = cJ
ar:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 4) != 0 {
		goto as
	}
at:
	fs = m.G1
	if fs == 0 {
		goto au
	}
	cR = a8
	ax = a9
	ay = av
	af = ba
	az = bb
av:
	ft = m.G1
	if ft == 0 {
		goto aw
	}
	bg = cR
	bh = af
	bi = k
ax:
	fx = m.G1
	if fx == 0 {
		bK = O
		aE = bg
		aF = ax
		aG = ay
		aH = bh
		aI = c
		aJ = az
		aK = l
		aL = bi
		aM = i
		aN = n
		aO = j
		aP = o
		goto d
	}
	bj = O
	bk = bg
	bl = ax
	cU = ay
	bm = bh
	bn = c
	bo = az
	bp = l
	bq = bi
	br = i
	bs = n
	bt = j
	bu = o
ay:
	fy = m.G1
	if fy == 0 {
		goto az
	}
	aB = cU
aA:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 5) != 0 {
		goto aB
	}
aC:
	f5 = m.G1
	if f5 == 0 {
		goto aD
	}
	by = bj
	bz = bk
	bA = bl
	aD = aB
	bB = bm
	bC = bn
	bD = bo
	bE = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	bJ = bu
aE:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(h == 6) != 0 {
		goto aF
	}
aG:
	f8 = m.G1
	if f8 == 0 {
		goto aH
	}
	bK = by
	aE = bz
	aF = bA
	aG = aD
	aH = bB
	aI = bC
	aJ = bD
	aK = bE
	aL = bF
	aM = bG
	aN = bH
	aO = bI
	aP = bJ
d:
	f9 = m.G1
	if f9 == 0 {
		goto aI
	}
	aQ = bK
aJ:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(h == 7) != 0 {
		goto aK
	}
aL:
	bL = aQ
	bM = aE
	bN = aF
	aR = aG
	bO = aH
	bP = aI
	bQ = aJ
	bR = aK
	bS = aL
	bT = aM
	bU = aN
	bV = aO
	bW = aP
b:
	ge = m.G1
	if ge == 0 {
		goto aM
	}
	bY = bL
aN:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 8) != 0 {
		goto aO
	}
aP:
	gP = m.G1
	if gP == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gZ = m.G1
	if gZ == 1 {
		goto t
	}
	da = c9
	goto r
u:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 56
	dv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = dJ
	b4 = dx
	aU = dy
	g = dw
	V = dA
	ah = dz
	H = dD
	b5 = dB
	ai = dC
	I = dE
	J = dF
	K = dG
	L = dH
	N = dI
	goto v
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = C
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = B
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 56
	c9 = 0
	goto e
w:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	h = dQ
	goto x
y:
	dS = m.G0
	b6 = dS - 16
	m.G0 = b6
	aj = base.B2i32(g <= 1)
	R = b6
	goto z
A:
	if aj != 0 {
		by = G
		bz = aj
		bA = aU
		aD = g
		bB = V
		bC = ah
		bD = H
		bE = ai
		bF = I
		bG = J
		bH = K
		bI = L
		bJ = N
		goto aE
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	W = b7
	X = base.B2i32(b7&1 == 0)
	goto B
C:
	if X == 0 {
		cb = W
		Y = W >> 1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = W
	ak = R + 8
	goto D
E:
	b9 = 1
	aV = 0
	m.StepsLeft = b - 1
	dW = Fn7419(m, ak, b9, aV, aV)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == b9 {
		p = G
		q = ak
		r = X
		s = g
		t = V
		u = ah
		v = H
		w = ai
		x = I
		y = J
		z = K
		A = L
		B = N
		C = aV
		goto a
	}
	ca = dW
	goto F
H:
	al = base.B2i32(0 <= Y)
	S = -1
	goto I
J:
	if al != 0 {
		O = G
		cf = al
		cg = X
		ch = V
		c = Y
		goto R
	}
	T = G + 4
	Z = g - 1
	aa = 0 - Y
	goto K
L:
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	ab = base.B2i32(cc&1 == 0)
	ac = cc
	goto M
O:
	m.StepsLeft = b - 1
	d3 = Fn5901(m, ac)
	a = m.M
	b = m.StepsLeft
	cd = 1
	d4 = m.G1
	if d4 == cd {
		p = ab
		q = T
		r = Z
		s = g
		t = ac
		u = aa
		v = H
		w = S
		x = I
		y = J
		z = K
		A = L
		B = N
		C = cd
		goto a
	}
	ce = d3
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[73])) = 58
	bj = 1
	bk = T
	bl = Z
	cU = g
	bm = am
	bn = aa
	bo = H
	bp = S
	bq = I
	br = J
	bs = K
	bt = L
	bu = N
	goto ay
S:
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ci
	d8 = *(*int32)(unsafe.Add(a, _consts[48]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+36)))
	ea = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	if d9 == ea {
		goto aR
	}
	aW = S
aS:
	cj = base.B2i32(aW != -1)
	aX = 1
	ck = c << 2
	cl = ck
	cm = cj
	cn = aX
	l = aW
	co = aX
	i = ck + 18726280
	n = cj & base.B2i32(c != 0)
	j = g - aX
	o = base.B2i32(19 < uint32(c))
	goto T
aR:
	aW = 42
	goto aS
V:
	ct = cp
	goto W
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = cw
	an = base.B2i32(cw&1 == 0)
	goto Z
ab:
	m.StepsLeft = b - 1
	ef = Fn5901(m, ad)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		p = O
		q = D
		r = ad
		s = P
		t = Q
		u = c
		v = an
		w = l
		x = k
		y = i
		z = n
		A = j
		B = o
		C = 2
		goto a
	}
	cx = ef
	goto ac
ad:
	ae = an
	goto ae
af:
	if ae != 0 {
		cG = ao
		a5 = P
		a6 = ae
		goto ak
	}
	if o != 0 {
		goto aT
	}
	if int32(1)<<(uint(c)%32)&527248 != 0 {
		*(*int32)(unsafe.Add(a, _consts[73])) = 58
		a7 = -1
		F = P
		U = ae
		goto c
	}
aT:
	if 65 <= uint32(c) {
		goto aU
	}
	switch c - 9 {
	case 0, 10:
		goto aV
	default:
	}
	cy = c << 2
	ej = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[80]))) = 0
	E = ej
f:
	if 65 <= uint32(c) {
		goto aW
	}
	switch c - 9 {
	case 0, 10:
		goto aX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[80]))) = E
g:
	aZ = base.B2i32(E == 4141)
	if E == 4141 {
		cR = D
		ax = E
		ay = P
		af = Q
		az = aZ
		goto av
	}
	ek = base.B2i32(E == 4142)
	if E == 4142 {
		a7 = ek
		F = P
		U = aZ
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 58
	el = *(*int32)(unsafe.Add(a, _consts[73]))
	a0 = 0
	ap = el
	a1 = aZ
	goto ag
aU:
	*(*int32)(unsafe.Add(a, _consts[73])) = 28
	E = 4149
	goto f
aV:
	*(*int32)(unsafe.Add(a, _consts[73])) = 28
	E = 4149
	goto f
aW:
	*(*int32)(unsafe.Add(a, _consts[73])) = 28
	goto g
aX:
	*(*int32)(unsafe.Add(a, _consts[73])) = 28
	goto g
ah:
	cz = 0
	en = m.G1
	if en == 2 {
		goto aY
	}
	aq = ap
	a2 = cz
aZ:
	eu = m.G1
	if eu == 2 {
		goto a0
	}
	a3 = cz
a1:
	eB = m.G1
	cB = 0
	if base.B2i32(eB == cB)|base.B2i32(a3 == cB) != 0 {
		goto a2
	}
	a4 = aq
a3:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(a3 == 1) != 0 {
		goto a4
	}
a5:
	eG = m.G1
	if eG == 0 {
		goto a6
	}
a7:
	eQ = m.G1
	if eQ == 1 {
		p = O
		q = D
		r = a0
		s = ap
		t = Q
		u = c
		v = a1
		w = l
		x = k
		y = i
		z = n
		A = j
		B = o
		C = 3
		goto a
	}
	goto ai
aY:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(cA)))
	et = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aq = es
	a2 = et
	goto aZ
h:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = cE
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cD
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = a2
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	goto a7
a0:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a3 = eA
	goto a1
a2:
	m.StepsLeft = b - 1
	eC = Fn4092(m, aq, a2)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		cD = aq
		cE = 0
		goto h
	}
	a4 = eC
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4122(m, a4)
	a = m.M
	b = m.StepsLeft
	cC = 1
	eF = m.G1
	if eF == cC {
		cD = a4
		cE = cC
		goto h
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[73])) = 58
	a8 = D
	a9 = 1
	cJ = a5
	ba = Q
	bb = a6
	goto ap
am:
	cH = D + 4
	ar = Q + 1
	cI = base.B2i32(ar != F)
	if ar != F {
		D = cH
		cu = cI
		P = F
		Q = ar
		cv = U
		goto X
	}
	as = cH
	at = cI
	au = ar
	goto an
ao:
	if k != 0 {
		bL = k
		bM = as
		bN = at
		aR = F
		bO = au
		bP = c
		bQ = U
		bR = l
		bS = k
		bT = i
		bU = n
		bV = j
		bW = o
		goto b
	}
	bK = k
	aE = as
	aF = at
	aG = F
	aH = au
	aI = c
	aJ = U
	aK = l
	aL = k
	aM = i
	aN = n
	aO = j
	aP = o
	goto d
aq:
	eW = *(*int32)(unsafe.Add(a, _consts[73]))
	av = eW
	goto ar
as:
	cK = 0
	eY = m.G1
	if eY == 2 {
		goto a8
	}
	aw = av
	bc = cK
a9:
	e5 = m.G1
	if e5 == 2 {
		goto ba
	}
	bd = cK
bb:
	fc = m.G1
	cM = 0
	if base.B2i32(fc == cM)|base.B2i32(bd == cM) != 0 {
		goto bc
	}
	be = aw
bd:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(bd == 1) != 0 {
		goto be
	}
bf:
	fh = m.G1
	if fh == 0 {
		goto bg
	}
bh:
	fr = m.G1
	if fr == 1 {
		p = O
		q = a8
		r = a9
		s = av
		t = ba
		u = c
		v = bb
		w = l
		x = k
		y = i
		z = n
		A = j
		B = o
		C = 4
		goto a
	}
	goto at
a8:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aw = e3
	bc = e4
	goto a9
i:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cP
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = bc
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	goto bh
ba:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bd = fb
	goto bb
bc:
	m.StepsLeft = b - 1
	fd = Fn4092(m, aw, bc)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		cO = aw
		cP = 0
		goto i
	}
	be = fd
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4122(m, be)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fg = m.G1
	if fg == cN {
		cO = be
		cP = cN
		goto i
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fu + bf
	aA = 0
	fv = 18726540
	fw = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fw + bf
	cS = af + bf
	cT = base.B2i32(base.B2i32(af == j) == aA)
	if base.B2i32(af == j) == aA {
		cp = cT
		cq = ax
		cr = ay
		aY = cS
		cs = az
		k = aA
		goto U
	}
	bg = cT
	bh = cS
	bi = aA
	goto ax
az:
	fz = *(*int32)(unsafe.Add(a, _consts[73]))
	aB = fz
	goto aA
aB:
	cV = 0
	fB = m.G1
	if fB == 2 {
		goto bi
	}
	aC = aB
	bv = cV
bj:
	fI = m.G1
	if fI == 2 {
		goto bk
	}
	bw = cV
bl:
	fP = m.G1
	cX = 0
	if base.B2i32(fP == cX)|base.B2i32(bw == cX) != 0 {
		goto bm
	}
	bx = aC
bn:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(bw == 1) != 0 {
		goto bo
	}
bp:
	fU = m.G1
	if fU == 0 {
		goto bq
	}
br:
	f4 = m.G1
	if f4 == 1 {
		p = bj
		q = bk
		r = bl
		s = aB
		t = bm
		u = bn
		v = bo
		w = bp
		x = bq
		y = br
		z = bs
		A = bt
		B = bu
		C = 5
		goto a
	}
	goto aC
bi:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(cW)))
	fH = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aC = fG
	bv = fH
	goto bj
j:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = c0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bv
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	goto br
bk:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bw = fO
	goto bl
bm:
	m.StepsLeft = b - 1
	fQ = Fn4092(m, aC, bv)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		cZ = aC
		c0 = 0
		goto j
	}
	bx = fQ
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4122(m, bx)
	a = m.M
	b = m.StepsLeft
	cY = 1
	fT = m.G1
	if fT == cY {
		cZ = bx
		c0 = cY
		goto j
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn8601(m, aD, 2, -1)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		p = by
		q = bz
		r = bA
		s = aD
		t = bB
		u = bC
		v = bD
		w = bE
		x = bF
		y = bG
		z = bH
		A = bI
		B = bJ
		C = 6
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ga = *(*int32)(unsafe.Add(a, _consts[48]))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+36)))
	aQ = gb
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn8124(m, aQ)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		p = aQ
		q = aE
		r = aF
		s = aG
		t = aH
		u = aI
		v = aJ
		w = aK
		x = aL
		y = aM
		z = aN
		A = aO
		B = aP
		C = 7
		goto a
	}
	goto aL
aM:
	gf = m.G0
	c2 = 16
	bX = gf - c2
	m.G0 = bX
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = c3
	gg = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	m.G0 = bX + c2
	bY = gh
	goto aN
aO:
	gj = m.G1
	if gj == 2 {
		goto bs
	}
	aS = bY
bt:
	gr = m.G1
	if gr == 2 {
		goto bu
	}
	bZ = 0
bv:
	gy = m.G1
	c4 = 0
	if base.B2i32(gy == c4)|base.B2i32(bZ == c4) != 0 {
		goto bw
	}
	b0 = aS
bx:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(bZ == 1) != 0 {
		goto by
	}
k:
	gO = m.G1
	if gO == 1 {
		p = bY
		q = bM
		r = bN
		s = aR
		t = bO
		u = bP
		v = bQ
		w = bR
		x = bS
		y = bT
		z = bU
		A = bV
		B = bW
		C = 8
		goto a
	}
	goto aP
bs:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	aS = gq
	goto bt
l:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = c6
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	c7 = 4
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + c7
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = c5
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + c7
	goto k
bu:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bZ = gx
	goto bv
bw:
	m.StepsLeft = b - 1
	gz = Fn4021(m, aS, 18089328)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		c5 = aS
		c6 = 0
		goto l
	}
	b0 = gz
	goto bx
by:
	b1 = 1
	m.StepsLeft = b - 1
	gC = Fn8013(m, b0, b1)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == b1 {
		c5 = b0
		c6 = b1
		goto l
	}
	goto k
aQ:
	m.G0 = R + 16
	c8 = 1
	c9 = aR<<(uint(c8)%32) - c8
	goto e
s:
	m.StepsLeft = b
	return da
}
func Fn6613(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cu, cv, cw, cx, cy, e, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, f, bt, aO, K, L, E, bu, N, F, G, h, cK, cL, cM int32
	var cN, cO, cP, cQ, j, cR, cS, bv, cT, ah, O, cU, bw, cV, cW, bx int32
	var cX, by, P, i, cY, cZ, bz, bA, aP, H, ai, c0, W, bB, aQ, aR int32
	var aS, c1, bC, c2, c3, bD, X, c4, bE, c5, aT, c6, bF, c7, bG, c8 int32
	var aU, aj, k, c, Q, l, n, c9, da, db, aV, dc, ak, dd, aW, de int32
	var bH, bI, df, bJ, dg, bK, bL, dh, di, bM, dj, aX, aY, aZ, al, a0 int32
	var a1, dk, dl, bN, bO, am, a2, a3, a4, bP, bQ, dm, bR, dn, do, dp int32
	var bS, R, Y, S, an, a5, I, o, dq, a6, dr, ds, dt, du, dv, ao int32
	var dw, dx, dy, dz, ap, a7, bT, bU, dA, dB, dC, dD, dE, dF, dG, bV int32
	var dH, dI, dJ, a8, a9, dK, bW, dL, dM, bX, dN, dO, dP, dQ, dR, dS int32
	var dT, aq, dU, dV, dW, bY, dX, ar, dY, bZ, dZ, b0, b1, d0, Z, d1 int32
	var J, ba, b2, T, bb, d2, as, d3, b3, d4, d5, bc, d6, bd, be, b4 int32
	var d7, d8, b5, bf, b6, bg, aa, bh, b7, bi, bj, d9, b8, b9, ca, ea int32
	var cb, cc, ab, U, V, ac, p, q, r, eb, ec, at, au, ed, bk, ee int32
	var ef, eg, eh, ei, ad, ej, ek, el, em, en, bl, bm, av, cd, ce, eo int32
	var ep, eq, er, es, et, eu, cf, ev, ew, bn, cg, ex, ey, ez, bo, bp int32
	var eA, ch, eB, eC, ci, eD, eE, eF, eG, eH, eI, eJ, ae, eK, eL, eM int32
	var cj, eN, s, eO, ck, cl, cm, eP, eQ, aw, cn, bq, ax, ay, eR, eS int32
	var eT, co, eU, cp, eV, br, cq, cr, cs, ct, bs, af, az, aA, aB, aC int32
	var aD, eW, aE, eX, eY, eZ, e0, aF, aG, ag, aH, aI, aJ, aK, aL, aM int32
	var aN, e1, e2, e3, t, u, v, w, x, y, z, A, B, C, D, e4 int32
	var e5, e6, e7, e8, e9, g, fa, fb, fc int32
	_ = eY
	d = 0
	cu = m.G1
	if cu == 2 {
		goto h
	}
	f = l0
	bt = d
	aO = d
	K = d
	L = d
	E = d
	bu = d
	N = d
	F = d
	G = d
	h = d
i:
	cK = m.G1
	if cK == 2 {
		goto j
	}
	j = d
k:
	cR = m.G1
	if cR == 0 {
		goto l
	}
	ah = bt
	O = bu
m:
	cU = m.G1
	bw = 0
	if base.B2i32(cU == bw)|base.B2i32(j == bw) != 0 {
		goto n
	}
	bx = ah
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	P = bx
	i = aO
q:
	cY = m.G1
	if cY == 0 {
		goto r
	}
	aP = P
	H = K
	ai = N
s:
	c0 = m.G1
	if c0 == 0 {
		goto t
	}
	aR = aP
	aS = L
u:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
	bD = aR
	X = aS
y:
	c4 = m.G1
	if c4 == 0 {
		goto z
	}
	aU = f
	aj = bD
	k = i
	c = E
	Q = ai
	l = F
	n = G
A:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	aV = aU
C:
	dc = m.G1
	if dc != 0 {
		goto D
	}
	ak = base.B2i32(0 <= aV)
E:
	dd = m.G1
	if dd == 0 {
		goto F
	}
	al = ak
	a0 = aj
	a1 = Q
G:
	dk = m.G1
	if dk == 0 {
		goto H
	}
	R = al
	Y = a0
	S = k
	an = H
	a5 = X
	I = a1
	o = h
I:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
	ar = an
K:
	dY = m.G1
	if dY == 0 {
		goto L
	}
	b6 = R
	bg = Y
	aa = S
	bh = ar
	b7 = a5
	bi = I
	bj = o
M:
	d9 = m.G1
	if d9 == 0 {
		goto N
	}
	cb = b6
	cc = b7
O:
	ab = cb
	U = bg
	V = aa
	ac = bh
	p = cc
	q = bi
	r = bj
b:
	eb = m.G1
	if eb == 0 {
		goto P
	}
	at = ab
	au = ac
Q:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
	s = V
S:
	eO = m.G1
	if eO == 0 {
		goto T
	}
	bq = at
	ax = U
	ay = au
U:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
	co = bq
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	cs = co
	ct = ax
Y:
	bs = cs
	af = ct
	az = s
	aA = ay
	aB = p
	aC = q
	aD = r
d:
	eW = m.G1
	if eW != 0 {
		goto Z
	}
	aE = O + 12
aa:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
ac:
	e0 = m.G1
	if e0 == 0 {
		goto ad
	}
	aF = aE
	aG = af
	ag = az
	aH = aA
	aI = aB
	aJ = c
	aK = aC
	aL = l
	aM = n
	aN = aD
c:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(j == 7) != 0 {
		goto ae
	}
af:
	e3 = m.G1
	if e3 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 44
	cy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = cz
	bt = cJ
	aO = cA
	K = cB
	L = cC
	E = cD
	bu = cE
	N = cF
	F = cG
	G = cH
	h = cI
	goto i
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = D
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 44
	m.StepsLeft = b
	return 0
j:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	j = cQ
	goto k
l:
	cS = m.G0
	bv = cS - 112
	m.G0 = bv
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = cT
	O = bv
	goto m
n:
	m.StepsLeft = b - 1
	cV = Fn6549(m, ah)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		t = f
		u = ah
		v = aO
		w = K
		x = L
		y = E
		z = N
		A = F
		B = G
		C = h
		D = 0
		goto a
	}
	bx = cV
	goto o
p:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	P = base.B2i32(by == 0)
	i = by
	goto q
r:
	if P != 0 {
		aF = f
		aG = P
		ag = i
		aH = K
		aI = L
		aJ = E
		aK = N
		aL = F
		aM = G
		aN = h
		goto c
	}
	if i&3 != 0 {
		aF = f
		aG = P
		ag = i
		aH = K
		aI = L
		aJ = E
		aK = N
		aL = F
		aM = G
		aN = h
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if cZ&31 != 12 {
		aF = f
		aG = P
		ag = i
		aH = K
		aI = L
		aJ = E
		aK = N
		aL = F
		aM = G
		aN = h
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bA = bz & -2
	aP = bA
	H = bz
	ai = bA
	goto s
t:
	W = aP
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = base.B2i32(W == 18074892)
	if W == 18074892 {
		bD = W
		X = bB
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aQ != 0 {
		W = aQ
		goto ah
	}
	aR = aQ
	aS = bB
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, ai, 18074892)
	a = m.M
	b = m.StepsLeft
	bC = 1
	c2 = m.G1
	if c2 == bC {
		t = f
		u = aR
		v = i
		w = H
		x = aS
		y = E
		z = ai
		A = F
		B = G
		C = h
		D = bC
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bE = i + 20
	if H&1 == 0 {
		goto ai
	}
	aT = bE
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	bF = f + 4
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = f + 8
	c8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	aU = bG
	aj = O + 12
	k = c6
	c = aT
	Q = bF
	l = c7
	n = c8
	goto A
ai:
	c5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	aT = c5
	goto aj
B:
	m.StepsLeft = b - 1
	da = Fn6556(m, c, aj, l, n)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		t = aU
		u = aj
		v = k
		w = H
		x = X
		y = c
		z = Q
		A = l
		B = n
		C = h
		D = 2
		goto a
	}
	aV = da
	goto C
D:
	ak = aV
	goto E
F:
	if ak == 0 {
		goto ak
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+32))))
	de = base.B2i32(k == 0)
	if k == 0 {
		aX = aW
		aY = de
		aZ = Q
		goto e
	}
	bH = aW & 1
	if bH != 0 {
		aX = aW
		aY = bH
		aZ = Q
		goto e
	}
	bI = k + 16
	df = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bJ = 4
	dg = *(*int32)(unsafe.Add(a, uint32(df+bJ)))
	bK = dg + bJ
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	dh = base.B2i32(bL&32 == 0)
	if bL&32 == 0 {
		goto al
	}
	di = *(*int32)(unsafe.Add(a, uint32(bI)))
	bM = di
am:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+32))))
	aX = dj
	aY = bK
	aZ = dh
e:
	al = aX & 1
	a0 = aY
	a1 = aZ
	goto G
ak:
	bs = ak
	af = -1
	az = k
	aA = H
	aB = X
	aC = Q
	aD = h
	goto d
al:
	bM = bI
	goto am
H:
	if al != 0 {
		b6 = al
		bg = a0
		aa = k
		bh = H
		b7 = X
		bi = a1
		bj = h
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bN = 4
	bO = *(*int32)(unsafe.Add(a, uint32(dl+bN)))
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a2 = bO + bN
	a3 = 3
	a4 = -3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = a4 + bP
	dm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dm != 0 {
		a2 = a2 + 4
		a3 = a3 + bP
		a4 = bQ
		goto an
	}
	bR = am + 16
	dn = *(*int32)(unsafe.Add(a, uint32(am+12)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if do&32 != 0 {
		goto ao
	}
	bS = bR
ap:
	R = bS
	Y = a4 + 3
	S = bQ
	an = dn
	a5 = am
	I = a3
	o = bO
	goto I
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = dp
	goto ap
J:
	a6 = 0
	dr = m.G1
	if dr == 2 {
		goto aq
	}
	ap = R
	a7 = an
	bT = a6
	bU = a6
ar:
	dA = m.G1
	if dA == 2 {
		goto as
	}
	bV = a6
at:
	dH = m.G1
	if dH == 0 {
		goto au
	}
	a8 = bT
	a9 = bU
av:
	dK = m.G1
	bW = 0
	if base.B2i32(dK == bW)|base.B2i32(bV == bW) != 0 {
		goto aw
	}
	bX = ap
ax:
	dN = m.G1
	if dN == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dX = m.G1
	if dX == 1 {
		t = R
		u = Y
		v = S
		w = an
		x = a5
		y = c
		z = I
		A = l
		B = n
		C = o
		D = 3
		goto a
	}
	ar = bY
	goto K
aq:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = dw
	a7 = dx
	bT = dz
	bU = dy
	goto ar
az:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a8
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	bY = 0
	goto f
as:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bV = dG
	goto at
au:
	dI = *(*int32)(unsafe.Add(a, _consts[64]))
	dJ = *(*int32)(unsafe.Add(a, _consts[23]))
	a8 = dJ
	a9 = dI
	goto av
aw:
	m.StepsLeft = b - 1
	dL = Fn7527(m, a8, ap, a7, a9)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto az
	}
	bX = dL
	goto ax
ay:
	bY = bX
	goto f
L:
	bZ = ar + 16
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	b0 = 0
	b1 = base.B2i32(dZ&32 == b0)
	if b1 == b0 {
		goto aA
	}
	Z = bZ
aB:
	d1 = base.B2i32(Y < 2)
	if Y < 2 {
		ab = R
		U = d1
		V = S
		ac = b1
		p = Z
		q = I
		r = o
		goto b
	}
	J = Z + (R ^ -1)
	if 3 <= uint32(S) {
		goto aC
	}
	bd = 1
aD:
	be = o + bd<<2 + 4
	b4 = I & 3
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(be)))
	d8 = 32
	*(*uint8)(unsafe.Add(a, uint32(d7+J))) = uint8(d8)
	b5 = be + 4
	bf = b4 - 1
	if bf != 0 {
		be = b5
		b4 = bf
		goto aE
	}
	ab = b5
	U = J
	V = bf
	ac = bd
	p = Z
	q = I
	r = o
	goto b
aA:
	d0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Z = d0
	goto aB
aC:
	ba = S + 1
	b2 = ba & -4
	T = o + 20
	bb = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T-12)))
	as = 32
	*(*uint8)(unsafe.Add(a, uint32(d2+J))) = uint8(as)
	d3 = *(*int32)(unsafe.Add(a, uint32(T-8)))
	*(*uint8)(unsafe.Add(a, uint32(d3+J))) = uint8(as)
	b3 = 4
	d4 = *(*int32)(unsafe.Add(a, uint32(T-b3)))
	*(*uint8)(unsafe.Add(a, uint32(d4+J))) = uint8(as)
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*uint8)(unsafe.Add(a, uint32(d5+J))) = uint8(as)
	bc = bb + b3
	if b2 != bc {
		T = T + 16
		bb = bc
		goto aF
	}
	d6 = base.B2i32(ba&3 == 0)
	if ba&3 == 0 {
		ab = d6
		U = J
		V = bc
		ac = b2
		p = Z
		q = I
		r = o
		goto b
	}
	bd = bb + 5
	goto aD
N:
	b8 = aa + 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	ca = base.B2i32(b9&32 == 0)
	if b9&32 == 0 {
		ab = ca
		U = bg
		V = aa
		ac = bh
		p = b8
		q = bi
		r = bj
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b8)))
	cb = ca
	cc = ea
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[73])) = 58
	ec = *(*int32)(unsafe.Add(a, _consts[82]))
	at = ec
	au = -1
	goto Q
R:
	bk = 0
	ee = m.G1
	if ee == 2 {
		goto aG
	}
	bl = at
	bm = 12
	av = 18074828
	cd = bk
	ce = bk
aH:
	eo = m.G1
	if eo == 2 {
		goto aI
	}
	cf = bk
aJ:
	ev = m.G1
	if ev == 0 {
		goto aK
	}
	bo = cd
	bp = ce
aL:
	eA = m.G1
	ch = 0
	if base.B2i32(eA == ch)|base.B2i32(cf == ch) != 0 {
		goto aM
	}
	ci = av
aN:
	eD = m.G1
	if eD == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eN = m.G1
	if eN == 1 {
		t = at
		u = U
		v = V
		w = au
		x = p
		y = c
		z = q
		A = l
		B = n
		C = r
		D = 4
		goto a
	}
	s = cj
	goto S
aG:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 20
	ei = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	en = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bl = ej
	bm = ek
	av = el
	cd = en
	ce = em
	goto aH
aP:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bl
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bo
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
	cj = 0
	goto g
aI:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	cf = eu
	goto aJ
aK:
	ew = m.G0
	bn = ew - 16
	m.G0 = bn
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cg
	ex = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+328)))
	bo = ez
	bp = bn
	goto aL
aM:
	m.StepsLeft = b - 1
	eB = Fn4474(m, bo, bl, bm, av)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto aP
	}
	ci = eB
	goto aN
aO:
	m.G0 = bp + 16
	cj = ci
	goto g
T:
	ck = s + 20
	cl = 1
	cm = au << 8 & 65280
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if eP&cl == 0 {
		goto aQ
	}
	aw = ck
aR:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = 0
	cn = aw + 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm
	bq = cn
	ax = cl
	ay = cm
	goto U
aQ:
	eQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	aw = eQ
	goto aR
V:
	m.StepsLeft = b - 1
	eS = Fn6077(m, s)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		t = bq
		u = ax
		v = s
		w = ay
		x = p
		y = c
		z = q
		A = l
		B = n
		C = r
		D = 5
		goto a
	}
	co = eS
	goto W
X:
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(O)+108)) = cp
	eV = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	*(*int32)(unsafe.Add(a, uint32(eV+144))) = s
	br = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if br == 0 {
		bs = br
		af = ax
		az = s
		aA = ay
		aB = p
		aC = q
		aD = r
		goto d
	}
	cq = br + 20
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = cq
	ct = cr
	goto Y
Z:
	aE = bs
	goto aa
ab:
	m.StepsLeft = b - 1
	eY = Fn6556(m, aE, 0, l, n)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		t = aE
		u = af
		v = az
		w = aA
		x = aB
		y = c
		z = aC
		A = l
		B = n
		C = aD
		D = 6
		goto a
	}
	goto ac
ad:
	m.G0 = O + 112
	m.StepsLeft = b
	return af
ae:
	m.StepsLeft = b - 1
	Fn4020(m, ag, 16858711)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		t = aF
		u = aG
		v = ag
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = aN
		D = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6617(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bQ, bR, bS, bT, bU, A, bV, bW, bX, bY, bZ, b0, b1, E, z int32
	var aT, O, P, aU, at, b2, b3, b4, b5, b6, b7, b8, Q, b9, aV, R int32
	var F, ca, aW, au, cb, aX, av, cc, cd, ce, cf, cg, aw, ch, ci, cj int32
	var S, aY, aZ, ck, cl, cm, cn, co, cp, cq, a0, cr, cs, a1, ax, y int32
	var ct, ay, a2, az, a3, a4, cu, G, a5, cv, aA, aB, cw, cx, aC, a6 int32
	var a7, cy, a8, a9, cz, aD, cA, ba, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, aE, cK, cL, cM, cN, cO, bb, cP, T, U, cQ, bc, bd, V, be int32
	var W, bf, H, cR, cS, cT, X, cU, bg, cV, cW, bh, Y, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, cX, br, bs, cY, bt, bu, bv, bw, c, d int32
	var bx, e, f, by, h, i, cZ, c0, bz, c1, s, g, c2, c3, Z, c4 int32
	var c5, c6, aF, c7, c8, aa, c9, da, db, aG, dc, dd, ab, de, df, dg int32
	var aH, dh, di, ac, dj, dk, dl, aI, dm, dn, ad, do, dp, dq, aJ, dr int32
	var ds, ae, dt, du, dv, af, dw, dx, dy, ag, I, dz, aK, dA, dB, dC int32
	var dD, dE, J, dF, dG, dH, dI, dJ, bA, bB, bC, ah, ai, dK, dL, dM int32
	var dN, dO, dP, dQ, aL, dR, dS, bD, bE, bF, K, aM, dT, bG, aj, ak int32
	var dU, al, dV, dW, dX, bH, am, an, dY, bI, dZ, bJ, d0, d1, bK, bL int32
	var bM, bN, d2, d3, d4, d5, d6, d7, L, d8, d9, ea, eb, ec, aN, ao int32
	var ed, ee, ap, ef, eg, eh, aO, aq, ei, ej, ar, ek, el, em, N, bO int32
	var en, eo, D, ep, eq, er, es, as, et, eu, ev, aP, aQ, ew, ex, aR int32
	var ey, ez, u, v, w, t, x, eA, aS, bP, eB, j, k, l, n, o int32
	var p, q, r, eC, eD, eE, eF, eG, eH, B, eI, eJ, eK int32
	_ = cB
	C = 0
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	E = l0
	z = l1
	aT = C
	O = C
	P = C
	aU = C
	at = C
j:
	b2 = m.G1
	if b2 == 2 {
		goto k
	}
	Q = C
l:
	b9 = m.G1
	if b9 == 0 {
		goto m
	}
	R = aT
	F = aU
n:
	ca = m.G1
	if R != 0 {
		goto o
	}
	aW = 1
p:
	au = 0
	cb = m.G1
	if base.B2i32(cb == au)|base.B2i32(Q == au) != 0 {
		goto q
	}
	aX = au
r:
	if aX != 0 {
		goto s
	}
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	T = R
	U = at
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	bd = T
	V = O
	be = F
x:
	W = bd
	bf = P
	H = be
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = m.G1
	if cR == 0 {
		goto z
	}
	X = bf
A:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(Q == 1) != 0 {
		goto B
	}
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	bk = W
	bl = X
	bm = H
E:
	bn = bk
	bo = V
	bp = bl
	bq = bm
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	bt = bn
	bu = bo
	bv = bq
	bw = U
H:
	c = E
	d = z
	bx = bt
	e = Q
	f = bu
	by = bp
	h = bv
	i = bw
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	s = bx
	g = by
K:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
	Z = s
M:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	c6 = m.G1
	if c6 == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aF = Z
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	aa = aF
R:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	db = m.G1
	if db == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aG = aa
U:
	dc = m.G1
	if dc == 0 {
		goto V
	}
	ab = aG
W:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	dg = m.G1
	if dg == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aH = ab
Z:
	dh = m.G1
	if dh == 0 {
		goto aa
	}
	ac = aH
ab:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	dl = m.G1
	if dl == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aI = ac
ae:
	dm = m.G1
	if dm == 0 {
		goto af
	}
	ad = aI
ag:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	dq = m.G1
	if dq == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aJ = ad
aj:
	dr = m.G1
	if dr == 0 {
		goto ak
	}
	ae = aJ
al:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
an:
	dv = m.G1
	if dv == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	af = ae
ao:
	dw = m.G1
	if dw == 0 {
		goto ap
	}
	ag = af
	I = g
aq:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	ec = m.G1
	if ec == 0 {
		u = c
		v = d
		w = e
		t = f
		x = I
		goto b
	}
	aN = ag
	ao = I
at:
	ed = m.G1
	if ed == 0 {
		goto au
	}
	ap = aN
av:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
ax:
	eh = m.G1
	if eh == 0 {
		u = c
		v = d
		w = e
		t = f
		x = ao
		goto b
	}
	aO = ap
	aq = ao
ay:
	ei = m.G1
	if ei == 0 {
		goto az
	}
	ar = aO
aA:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	em = m.G1
	if em == 0 {
		u = c
		v = d
		w = e
		t = f
		x = aq
		goto b
	}
	N = ar
	bO = aq
aD:
	en = m.G1
	if en == 0 {
		goto aE
	}
	D = bO
aF:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
aH:
	er = m.G1
	if er == 0 {
		goto aI
	}
	as = N
aJ:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
aL:
	ev = m.G1
	if ev == 0 {
		u = c
		v = d
		w = e
		t = f
		x = D
		goto b
	}
	aP = as
	aQ = D
aM:
	ew = m.G1
	if ew == 0 {
		goto aN
	}
	aR = aP
aO:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
aQ:
	u = c
	v = d
	w = e
	t = f
	x = aQ
b:
	eA = m.G1
	if eA == 0 {
		goto aR
	}
c:
	m.StepsLeft = b
	return
i:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 28
	bU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	E = bV
	z = bW
	aT = bX
	O = b1
	P = bY
	aU = bZ
	at = b0
	goto j
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = r
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 28
	m.StepsLeft = b
	return
k:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	Q = b8
	goto l
m:
	if z == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z+32)))
	R = base.B2i32(aV == 0)
	F = aV
	goto n
o:
	aW = ca
	goto p
q:
	aX = aW
	goto r
s:
	av = 0
	cc = m.G1
	if cc == 2 {
		goto aS
	}
	S = F
	aY = av
	aZ = av
aT:
	ck = m.G1
	if ck == 2 {
		goto aU
	}
	a0 = av
aV:
	cr = m.G1
	if cr == 0 {
		goto aW
	}
	ax = aY
	y = aZ
aX:
	ct = m.G1
	if ct == 0 {
		goto aY
	}
	aD = ax
aZ:
	cA = m.G1
	ba = 0
	if base.B2i32(cA == ba)|base.B2i32(a0 == ba) != 0 {
		goto a0
	}
e:
	cD = m.G1
	if cD == 0 {
		goto a1
	}
f:
	cN = m.G1
	if cN == 1 {
		j = E
		k = z
		l = R
		n = O
		o = P
		p = F
		q = at
		r = 0
		goto a
	}
	goto t
aS:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	ci = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	S = ch
	aY = cj
	aZ = ci
	goto aT
a2:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = S
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto f
aU:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	a0 = cq
	goto aV
aW:
	cs = m.G0
	a1 = cs - 16
	m.G0 = a1
	ax = base.B2i32(S == 0)
	y = a1
	goto aX
aY:
	if ax != 0 {
		goto e
	}
	ay = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a2 == ay {
		goto a3
	}
	G = a2
a4:
	a5 = G + 156
	if G != 0 {
		goto a5
	}
a6:
	aA = G
	aB = a5
g:
	m.StepsLeft = b - 1
	cw = Fn4448(m, aA)
	a = m.M
	b = m.StepsLeft
	aC = aB
	a6 = cw
a7:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aC
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if a7 != 0 {
		goto a8
	}
	a8 = 0
a9:
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+13)) = uint16(a9)
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(a9)
	cz = a8 & 1
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(cz)
	aD = y + 4
	goto aZ
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(G+328)))
	aC = a5
	a6 = cx
	goto a7
a3:
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = az
	a3 = 156
	if az == 0 {
		aA = ay
		aB = a3
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if a4 == 0 {
		aA = ay
		aB = a3
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	G = cu
	goto a4
a5:
	cv = *(*int32)(unsafe.Add(a, _consts[59]))
	if cv == 0 {
		goto ba
	}
	goto a6
a8:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a7+8))))
	a8 = cy
	goto a9
a0:
	m.StepsLeft = b - 1
	cB = Fn7480(m, S, 2534, aD)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto a2
	}
	goto e
a1:
	m.G0 = y + 16
	goto f
u:
	bb = z + 20
	cP = *(*int32)(unsafe.Add(a, uint32(bb)))
	T = base.B2i32(cP == 0)
	U = bb
	goto v
w:
	if T != 0 {
		bn = T
		bo = O
		bp = P
		bq = F
		goto F
	}
	bc = 0
	bd = bc
	V = z + 16
	be = bc
	goto x
z:
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	cT = *(*int32)(unsafe.Add(a, uint32(H+cS)))
	X = cT
	goto A
B:
	m.StepsLeft = b - 1
	Fn4515(m, E, X)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cV = m.G1
	if cV == bg {
		j = E
		k = z
		l = W
		n = V
		o = X
		p = H
		q = U
		r = bg
		goto a
	}
	goto C
D:
	bh = H + 4
	Y = W + 1
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	bj = base.B2i32(uint32(Y) < uint32(bi))
	if uint32(Y) < uint32(bi) {
		W = Y
		bf = bj
		H = bh
		goto y
	}
	bk = Y
	bl = bj
	bm = bh
	goto E
G:
	br = z + 8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	cY = base.B2i32(bs == 0)
	if bs == 0 {
		goto c
	}
	bt = cY
	bu = br
	bv = 24
	bw = 0
	goto H
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = h + c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bz-24)))
	s = bz
	g = c1
	goto K
L:
	switch g {
	case 0:
	case 1:
		af = s
		goto ao
	case 2:
		aJ = s
		goto aj
	case 3:
		aN = s
		ao = g
		goto at
	case 4:
		aO = s
		aq = g
		goto ay
	case 5:
		aF = s
		goto P
	case 6:
		aG = s
		goto U
	case 7:
		aH = s
		goto Z
	case 8:
		aI = s
		goto ae
	case 9:
		N = s
		bO = g
		goto aD
	case 10:
		aP = s
		aQ = g
		goto aM
	default:
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = c3
	goto M
N:
	m.StepsLeft = b - 1
	Fn4515(m, c, Z)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		j = c
		k = d
		l = Z
		n = f
		o = g
		p = h
		q = i
		r = 2
		goto a
	}
	goto O
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aa = c8
	goto R
S:
	m.StepsLeft = b - 1
	Fn4515(m, c, aa)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = c
		k = d
		l = aa
		n = f
		o = g
		p = h
		q = i
		r = 3
		goto a
	}
	goto T
V:
	dd = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	ab = dd
	goto W
X:
	m.StepsLeft = b - 1
	Fn4515(m, c, ab)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = c
		k = d
		l = ab
		n = f
		o = g
		p = h
		q = i
		r = 4
		goto a
	}
	goto Y
aa:
	di = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	ac = di
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4515(m, c, ac)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = c
		k = d
		l = ac
		n = f
		o = g
		p = h
		q = i
		r = 5
		goto a
	}
	goto ad
af:
	dn = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	ad = dn
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4515(m, c, ad)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = c
		k = d
		l = ad
		n = f
		o = g
		p = h
		q = i
		r = 6
		goto a
	}
	goto ai
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	ae = ds
	goto al
am:
	m.StepsLeft = b - 1
	Fn4515(m, c, ae)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		j = c
		k = d
		l = ae
		n = f
		o = g
		p = h
		q = i
		r = 7
		goto a
	}
	goto an
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(af)))
	dy = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = dy
	I = dx
	goto aq
ar:
	aK = 0
	dA = m.G1
	if dA == 2 {
		goto bb
	}
	bA = aK
	bB = aK
	bC = I
	ah = ag
	ai = c
bc:
	dK = m.G1
	if dK == 2 {
		goto bd
	}
	aL = aK
be:
	dR = m.G1
	if dR == 0 {
		goto bf
	}
	bD = bB
bg:
	bE = bA
	bF = bD
	K = bC
	aM = ah
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = m.G1
	if dT == 0 {
		goto bi
	}
	aj = bE
	ak = bF
bj:
	dU = m.G1
	al = 0
	dV = m.G1
	if base.B2i32(aj&base.B2i32(dU == al) == al)&(base.B2i32(dV == al)|base.B2i32(aL == al)) != 0 {
		goto bk
	}
bl:
	dX = m.G1
	if dX == 0 {
		goto bm
	}
	am = aj
	an = ak
bn:
	dY = m.G1
	bI = 0
	if am&base.B2i32(dY == bI) == bI {
		goto bo
	}
bp:
	d1 = m.G1
	if d1 == 0 {
		goto bq
	}
d:
	eb = m.G1
	if eb == 1 {
		j = c
		k = d
		l = ag
		n = f
		o = I
		p = h
		q = i
		r = 8
		goto a
	}
	goto as
bb:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	dG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bA = dJ
	bB = dI
	bC = dG
	ah = dH
	ai = dF
	goto bc
h:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bN
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bL
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	goto d
bd:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aL = dQ
	goto be
bf:
	dS = base.B2i32(ah <= 0)
	if ah <= 0 {
		goto d
	}
	bD = dS
	goto bg
bi:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = base.B2i32(bG == 0)
	ak = bG
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4515(m, ai, ak)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bL = aj
		bM = ak
		bN = 0
		goto h
	}
	goto bl
bm:
	bH = *(*int32)(unsafe.Add(a, uint32(K+4)))
	am = base.B2i32(bH == 0)
	an = bH
	goto bn
bo:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aL == 1) != 0 {
		goto br
	}
bs:
	goto bp
br:
	m.StepsLeft = b - 1
	Fn4515(m, ai, an)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	d0 = m.G1
	if d0 == bJ {
		bL = am
		bM = an
		bN = bJ
		goto h
	}
	goto bs
bq:
	bK = aM - 1
	if bK != 0 {
		bE = am
		bF = an
		K = K + 12
		aM = bK
		goto bh
	}
	goto d
au:
	ee = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	ap = ee
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4515(m, c, ap)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		j = c
		k = d
		l = ap
		n = f
		o = ao
		p = h
		q = i
		r = 9
		goto a
	}
	goto ax
az:
	ej = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	ar = ej
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4515(m, c, ar)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		j = c
		k = d
		l = ar
		n = f
		o = aq
		p = h
		q = i
		r = 10
		goto a
	}
	goto aC
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	D = eo
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4515(m, c, D)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = c
		k = d
		l = N
		n = f
		o = D
		p = h
		q = i
		r = 11
		goto a
	}
	goto aH
aI:
	es = *(*int32)(unsafe.Add(a, uint32(N+16)))
	as = es
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4515(m, c, as)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		j = c
		k = d
		l = as
		n = f
		o = D
		p = h
		q = i
		r = 12
		goto a
	}
	goto aL
aN:
	ex = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = ex
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4515(m, c, aR)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = c
		k = d
		l = aR
		n = f
		o = aQ
		p = h
		q = i
		r = 13
		goto a
	}
	goto aQ
aR:
	aS = i + 1
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	eB = base.B2i32(uint32(aS) < uint32(bP))
	if uint32(aS) < uint32(bP) {
		c = u
		d = v
		bx = eB
		e = w
		f = t
		by = x
		h = h + 56
		i = aS
		goto I
	}
	goto c
	goto c
}
func Fn6653(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, gC, gD, gE, gF, gG, aa, gH, gI, gJ, gK, gL, j, l, dr, ds int32
	var D, gM, gN, gO, gP, gQ, gR, gS, d, gT, gU, dt, aD, r, gV, gW int32
	var du, dv, dw, dx, ab, gX, bC, gY, gZ, dy, aE, g0, bD, dz, g1, g2 int32
	var bE, dA, g3, g4, bF, dB, g5, g6, dC, aF, g7, bG, bH, G, bI, g8 int32
	var dD, g9, ha, ac, hb, dE, hc, hd, dF, he, aG, hf, hg, aH, hh, hi int32
	var hj, hk, hl, ad, hm, hn, ho, hp, hq, bJ, aI, dG, bK, dH, hr, hs int32
	var ht, hu, hv, hw, hx, bL, hy, dI, bM, bN, bO, hz, dJ, hA, hB, P int32
	var hC, dK, hD, hE, dL, bP, hF, dM, hG, hH, dN, dO, dP, hI, hJ, hK int32
	var hL, hM, hN, ae, hO, hP, hQ, dQ, hR, bQ, hS, s, hT, dR, hU, hV int32
	var B, dS, C, hW, dT, af, dU, dV, ag, hX, dW, ah, dX, dY, ai, hY int32
	var bR, aj, dZ, d0, ak, hZ, d1, d2, u, v, E, h0, aJ, bS, h1, d3 int32
	var d4, d5, d6, bT, bU, aK, Q, R, aL, d7, h2, d8, d9, ea, aM, al int32
	var h3, h4, bV, h5, eb, ec, ed, ee, h6, bW, h7, ef, bX, eg, eh, ei int32
	var ej, bY, aN, h8, h9, ia, aO, ib, ek, bZ, b0, ic, id, ie, el, am int32
	var an, ao, ig, aP, ih, aQ, ii, ij, ik, il, im, ap, in, io, ip, iq int32
	var ir, b1, aR, em, b2, en, is, it, iu, iv, iw, ix, iy, b3, iz, eo int32
	var b4, b5, b6, iA, ep, iB, iC, S, iD, eq, iE, iF, er, b7, iG, es int32
	var iH, iI, et, eu, ev, iJ, iK, iL, iM, iN, iO, aq, iP, iQ, iR, ew int32
	var iS, b8, iT, F, c, aS, k, iU, ex, iV, H, ey, iW, iX, iY, b9 int32
	var iZ, I, i0, i1, ez, i2, i3, i4, i5, i6, ca, i7, i8, i9, aT, J int32
	var eA, ja, jb, jc, jd, je, jf, jg, aU, jh, ji, cb, n, jj, eB, cc int32
	var jk, eC, jl, jm, aV, jn, jo, jp, aW, jq, jr, eD, js, cd, jt, aX int32
	var ce, ju, jv, jw, eE, jx, cf, cg, ch, jy, jz, jA, jB, jC, jD, ci int32
	var jE, jF, jG, eF, jH, cj, jI, ck, jJ, eG, jK, jL, jM, jN, jO, cl int32
	var jP, jQ, jR, aY, K, eH, jS, jT, jU, jV, jW, jX, jY, aZ, jZ, j0 int32
	var cm, o, j1, eI, cn, j2, eJ, j3, j4, a0, j5, j6, j7, a1, j8, j9 int32
	var eK, ka, co, kb, a2, cp, kc, kd, ke, eL, kf, cq, cr, cs, kg, kh int32
	var ki, kj, kk, kl, ct, km, kn, ko, eM, kp, cu, kq, cv, kr, eN, ks int32
	var kt, ku, kv, kw, cw, kx, ky, kz, a3, L, eO, kA, kB, kC, kD, kE int32
	var kF, kG, a4, kH, kI, cx, p, kJ, eP, cy, kK, eQ, kL, kM, a5, kN int32
	var kO, kP, a6, kQ, kR, eR, kS, cz, kT, a7, cA, kU, kV, kW, eS, kX int32
	var cB, cC, cD, kY, kZ, k0, k1, k2, k3, cE, k4, k5, k6, eT, k7, cF int32
	var k8, w, k9, a8, la, lb, ar, lc, ld, cG, le, eU, eV, eW, eX, lf int32
	var cH, lg, cI, lh, li, eY, eZ, a9, lj, lk, ll, cJ, lm, ba, ln, bb int32
	var lo, lp, lq, lr, ls, as, lt, lu, lv, lw, lx, cK, bc, e0, cL, e1 int32
	var ly, lz, lA, lB, lC, lD, lE, cM, lF, e2, cN, cO, cP, lG, e3, lH int32
	var lI, T, lJ, e4, lK, lL, e5, cQ, lM, e6, lN, lO, e7, e8, e9, lP int32
	var lQ, lR, lS, lT, lU, at, lV, lW, lX, fa, lY, cR, lZ, au, av, l2 int32
	var l3, l4, bd, l5, fb, l6, l7, l8, l9, ma, fc, mb, mc, x, U, md int32
	var me, mf, mg, mh, mi, mj, cS, mk, fd, ml, mm, fe, mn, mo, ff, mp int32
	var mq, fg, mr, fh, cT, ms, fi, mt, mu, cU, mv, fj, fk, mw, mx, fl int32
	var my, fm, be, mz, fn, fo, mA, mB, mC, mD, mE, mF, fp, mG, mH, mI int32
	var fq, mJ, cV, mK, bf, bg, mL, bh, mM, mN, mO, mP, mQ, bi, mR, mS int32
	var mT, mU, cW, fr, fs, ft, mV, mW, mX, mY, mZ, m0, m1, cX, m2, m3 int32
	var cY, m4, bj, bk, cZ, bl, m5, fu, m6, m7, bm, m8, m9, fv, fw, na int32
	var nb, fx, nc, fy, fz, nd, fA, fB, ne, nf, ng, nh, ni, nj, bn, nk int32
	var nl, nm, fC, nn, bo, no, fD, np, nq, nr, ns, nt, fE, nu, nv, y int32
	var V, nw, nx, ny, nz, nA, nB, nC, c0, nD, fF, nE, nF, fG, nG, nH int32
	var fH, nI, nJ, fI, nK, fJ, c1, nL, fK, nM, nN, c2, nO, fL, fM, nP int32
	var nQ, fN, nR, fO, bp, nS, fP, fQ, nT, nU, nV, nW, nX, nY, fR, nZ int32
	var n0, n1, fS, n2, c3, n3, q, c4, n4, n5, n6, c5, fT, fU, bq, n7 int32
	var fV, n8, n9, aw, oa, ob, ax, ay, oc, od, oe, br, of, fW, og, oh int32
	var oi, oj, ok, fX, ol, om, z, W, on, oo, op, oq, or, os, ot, c6 int32
	var ou, fY, ov, ow, fZ, ox, oy, f0, oz, oA, f1, oB, f2, c7, oC, f3 int32
	var oD, oE, c8, oF, f4, f5, oG, oH, f6, oI, f7, bs, oJ, f8, f9, oK int32
	var oL, oM, oN, oO, oP, ga, oQ, oR, oS, gb, oT, c9, oU, X, bt, bu int32
	var oV, gc, oW, oX, oY, oZ, o0, da, o1, o2, o3, N, O, gd, o4, o5 int32
	var o6, o7, o8, o9, pa, bv, pb, ge, Y, pc, bw, db, pd, gf, pe, pf int32
	var t, pg, gg, ph, pi, gh, pj, pk, bx, pl, pm, gi, pn, gj, dc, po int32
	var pp, gk, pq, dd, pr, gl, gm, ps, pt, pu, gn, by, pv, de, df, dg int32
	var dh, pw, px, py, pz, pA, pB, di, pC, pD, pE, gp, pF, dj, pG, bz int32
	var pH, bA, pI, pJ, pK, pL, pM, az, pN, pO, pP, pQ, pR, dk, bB, gq int32
	var dl, gr, pS, pT, pU, pV, pW, pX, pY, dm, pZ, gs, dn, do, dp, p0 int32
	var gt, p1, p2, Z, p3, gu, p4, p5, gv, dq, p6, gw, p7, p8, gx, gy int32
	var gz, p9, qa, qb, qc, qd, qe, aA, qf, qg, qh, gA, qi, gB, A, qj int32
	var e, f, g, h, i, qk, ql, qm, qn, qo, qp, aB, qq, qr, qs int32
	aC = 0
	gC = m.G1
	if gC == 2 {
		goto aa
	}
	j = l0
	l = l1
	dr = aC
	ds = aC
	D = aC
ab:
	gM = m.G1
	if gM == 2 {
		goto ac
	}
	d = aC
ad:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	aD = dr
	r = ds
af:
	gV = m.G1
	if gV == 0 {
		goto ag
	}
	G = j
	bI = aD
ah:
	g8 = m.G1
	dD = 0
	if base.B2i32(g8 == dD)|base.B2i32(d == dD) != 0 {
		goto ai
	}
	ac = bI
aj:
	hb = m.G1
	if ac != 0 {
		goto ak
	}
	dE = 1
al:
	if dE != 0 {
		goto am
	}
	s = G
an:
	hT = m.G1
	if hT == 0 {
		goto ao
	}
	aM = ac
	al = D
ap:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	bY = l
	aN = aM
ar:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 3) != 0 {
		goto as
	}
	aO = bY
at:
	ib = m.G1
	if aO != 0 {
		goto au
	}
	ek = 1
av:
	if ek == 0 {
		am = s
		an = aO
		ao = aN
		goto f
	}
	bZ = aO
	b0 = aN
aw:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(d == 4) != 0 {
		goto ax
	}
	el = s
ay:
	am = el
	an = bZ
	ao = b0
f:
	ig = m.G1
	if ig == 0 {
		goto az
	}
	aP = am
aA:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 5) != 0 {
		goto aB
	}
	b8 = aP
aC:
	iT = m.G1
	if iT == 0 {
		A = b8
		goto b
	}
	F = b8
	c = an
	aS = ao
	k = al
g:
	iU = m.G1
	ex = 1
	iV = m.G1
	if iV != 0 {
		goto aD
	}
	H = base.B2i32(F&ex == 0)
aE:
	if H != 0 {
		goto aF
	}
	ey = ex
aG:
	if ey != 0 {
		goto aH
	}
	I = F
aI:
	i0 = m.G1
	if i0 == 0 {
		goto aJ
	}
aK:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 7) != 0 {
		goto aL
	}
	cj = I
aM:
	jI = m.G1
	if jI == 0 {
		A = cj
		goto b
	}
	ck = cj
aN:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
	cu = ck
aP:
	kq = m.G1
	if kq == 0 {
		A = cu
		goto b
	}
	cv = cu
aQ:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(d == 9) != 0 {
		goto aR
	}
	cF = cv
aS:
	k8 = m.G1
	if k8 == 0 {
		A = cF
		goto b
	}
	w = cF
aT:
	k9 = m.G1
	if k9 != 0 {
		goto aU
	}
	a8 = w & 2
aV:
	la = m.G1
	if la == 0 {
		goto aW
	}
	ar = a8
aX:
	lc = m.G1
	if lc == 0 {
		goto aY
	}
	cI = ar
aZ:
	lh = m.G1
	if lh|cI == 0 {
		goto a0
	}
	a9 = cI
a1:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 10) != 0 {
		goto a2
	}
	cJ = w
a3:
	lm = m.G1
	if lm == 0 {
		goto a4
	}
	ba = cJ
a5:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(d == 11) != 0 {
		goto a6
	}
	cR = ba
a7:
	lZ = m.G1
	if lZ == 0 {
		A = cR
		goto b
	}
	au = cR
	av = a9
r:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(d == 12) != 0 {
		goto a8
	}
	bd = au
a9:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(d == 13) != 0 {
		goto ba
	}
	cV = bd
bb:
	mK = m.G1
	if mK == 0 {
		A = cV
		goto b
	}
	bf = cV
	bg = av
bc:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(d == 14) != 0 {
		goto bd
	}
	bo = bf
be:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 15) != 0 {
		goto bf
	}
	c3 = bo
bg:
	n3 = m.G1
	if n3 == 0 {
		A = c3
		goto b
	}
	q = c3
	c4 = bg
s:
	n4 = m.G1
	if n4 == 0 {
		goto bh
	}
	bq = c4
bi:
	n7 = m.G1
	if n7 == 0 {
		goto bj
	}
	ax = bq
	ay = k
bk:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(d == 16) != 0 {
		goto bl
	}
	br = q
bm:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(d == 17) != 0 {
		goto bn
	}
	c9 = br
bo:
	oU = m.G1
	if oU == 0 {
		A = c9
		goto b
	}
	X = c9
	bt = ax
	bu = ay
t:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(d == 18) != 0 {
		goto bp
	}
	dj = bt
bq:
	pG = m.G1
	if pG == 0 {
		goto br
	}
	bz = X
bs:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(d == 19) != 0 {
		goto bt
	}
	gB = bz
bu:
	A = gB
b:
	qj = m.G1
	if qj == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 20
	gG = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(aa)))
	gI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	j = gH
	l = gL
	dr = gI
	ds = gJ
	D = gK
	goto ab
a:
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = i
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 4
	qp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = e
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = h
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 20
	m.StepsLeft = b
	return 0
ac:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	d = gS
	goto ad
ae:
	gU = m.G0
	dt = gU + -64
	m.G0 = dt
	aD = base.B2i32(j&255 == 14)
	r = dt
	goto af
ag:
	if aD == 0 {
		goto bw
	}
	dx = aD
bx:
	ab = 0
	gX = m.G0
	bC = gX - 16
	if j == ab {
		goto h
	}
	if j&3 != 0 {
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(j)))
	if gY&31 != 20 {
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bH = gZ
u:
	G = bH
	bI = dx
	goto ah
bw:
	gW = base.B2i32(j == 0)
	if j == 0 {
		F = j
		c = l
		aS = gW
		k = D
		goto g
	}
	du = j & 3
	if du != 0 {
		F = j
		c = l
		aS = du
		k = D
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	dw = base.B2i32(dv&31 != 20)
	if dv&31 != 20 {
		F = j
		c = l
		aS = dw
		k = D
		goto g
	}
	dx = dw
	goto bx
h:
	if 44799 < uint32(j) {
		goto by
	}
	dy = 8
bz:
	aE = int32(uint32(j) >> (uint(dy) % 32))
	if aE == 0 {
		bG = ab
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(g0) <= uint32(aE) {
		bG = ab
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = bD
	dz = bD + 20
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bD+16))))
	if g1&1 == 0 {
		goto bA
	}
	bE = dz
bB:
	dA = int32(uint32(aE) >> 9)
	g3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(g3) <= uint32(dA) {
		aF = ab
		goto w
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(g4+dA<<2)))
	if bF == 0 {
		aF = ab
		goto w
	}
	dB = bF + 20
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+16))))
	if g5&1 != 0 {
		goto bC
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = g6
bD:
	aF = dC + aE&511<<3 + 8
w:
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bC + 12
	if aF == 0 {
		goto bE
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bG = g7
v:
	bH = bG
	goto u
by:
	dy = 12
	goto bz
bA:
	g2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	bE = g2
	goto bB
bC:
	dC = dB
	goto bD
bE:
	bH = 0
	goto u
ai:
	m.StepsLeft = b - 1
	g9 = Fn7672(m, G)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		e = G
		f = l
		g = bI
		h = D
		i = 0
		goto a
	}
	ac = g9
	goto aj
ak:
	dE = hb
	goto al
am:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(d == 1) != 0 {
		goto bF
	}
	aG = G
bG:
	hf = m.G1
	if hf == 0 {
		goto bH
	}
bI:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(d == 2) != 0 {
		goto bJ
	}
	bQ = aG
bK:
	hS = m.G1
	if hS == 0 {
		A = bQ
		goto b
	}
	s = bQ
	goto an
bF:
	m.StepsLeft = b - 1
	hd = Fn7659(m, G)
	a = m.M
	b = m.StepsLeft
	dF = 1
	he = m.G1
	if he == dF {
		e = G
		f = l
		g = ac
		h = D
		i = dF
		goto a
	}
	aG = hd
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	goto bI
bJ:
	aH = 0
	hh = m.G1
	if hh == 2 {
		goto bL
	}
	bJ = 16984201
	aI = r
	dG = aH
	bK = aH
	dH = aH
bM:
	hr = m.G1
	if hr == 2 {
		goto bN
	}
	bL = aH
bO:
	hy = m.G1
	if hy == 0 {
		goto bP
	}
	bN = dG
	bO = dH
bQ:
	hz = m.G1
	dJ = 0
	if base.B2i32(hz == dJ)|base.B2i32(bL == dJ) != 0 {
		goto bR
	}
	P = bN
bS:
	hC = m.G1
	if hC == 0 {
		goto bT
	}
	bP = bK
bU:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(bL == 1) != 0 {
		goto bV
	}
bW:
	hH = m.G1
	if hH == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hR = m.G1
	if hR == 1 {
		e = aG
		f = l
		g = ac
		h = D
		i = 2
		goto a
	}
	bQ = dQ
	goto bK
bL:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 20
	hl = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)))
	hn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bJ = hm
	aI = hq
	dG = hn
	bK = ho
	dH = hp
	goto bM
y:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dP
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bO
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 20
	dQ = 0
	goto x
bN:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bL = hx
	goto bO
bP:
	dI = m.G0
	bM = dI - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aI
	bN = dI
	bO = bM
	goto bQ
bR:
	m.StepsLeft = b - 1
	hA = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		dN = bN
		dO = bK
		dP = 0
		goto y
	}
	P = hA
	goto bS
bT:
	dK = P + 16
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if hD&32 != 0 {
		goto bY
	}
	dL = dK
bZ:
	bP = dL
	goto bU
bY:
	hE = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = hE
	goto bZ
bV:
	m.StepsLeft = b - 1
	Fn7445(m, P, bP, bJ, aI)
	a = m.M
	b = m.StepsLeft
	dM = 1
	hG = m.G1
	if hG == dM {
		dN = P
		dO = bP
		dP = dM
		goto y
	}
	goto bW
bX:
	m.G0 = bO + 16
	dQ = P
	goto x
ao:
	dR = s + 16
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hU&32 != 0 {
		goto b0
	}
	B = dR
b1:
	dS = 0
	C = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if B&3 == dS {
		goto z
	}
	if C == 0 {
		goto z
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if hW == 0 {
		goto b2
	}
	dT = 1
	af = C - dT
	dU = 0
	dV = base.B2i32(af != dU)
	ag = B + dT
	if ag&3 == dU {
		u = ag
		v = af
		E = dV
		goto c
	}
	if af == 0 {
		u = ag
		v = af
		E = dV
		goto c
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if hX == 0 {
		Q = ag
		R = af
		goto d
	}
	dW = 2
	ah = C - dW
	dX = 0
	dY = base.B2i32(ah != dX)
	ai = B + dW
	if ai&3 == dX {
		u = ai
		v = ah
		E = dY
		goto c
	}
	if ah == 0 {
		u = ai
		v = ah
		E = dY
		goto c
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if hY == 0 {
		Q = ai
		R = ah
		goto d
	}
	bR = 3
	aj = C - bR
	dZ = 0
	d0 = base.B2i32(aj != dZ)
	ak = B + bR
	if ak&bR == dZ {
		u = ak
		v = aj
		E = d0
		goto c
	}
	if aj == 0 {
		u = ak
		v = aj
		E = d0
		goto c
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if hZ == 0 {
		Q = ak
		R = aj
		goto d
	}
	d1 = 4
	d2 = C - d1
	u = B + d1
	v = d2
	E = base.B2i32(d2 != 0)
c:
	if E == 0 {
		goto A
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if h0 == 0 {
		bU = u
		aK = v
		goto B
	}
	if uint32(v) < 4 {
		bU = u
		aK = v
		goto B
	}
	aJ = u
	bS = v
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d3 = h1 ^ 0
	d4 = -2139062144
	if (16843008-d3|d3)&d4 != d4 {
		Q = aJ
		R = bS
		goto d
	}
	d5 = 4
	d6 = aJ + d5
	bT = bS - d5
	if 3 < uint32(bT) {
		aJ = d6
		bS = bT
		goto b3
	}
	bU = d6
	aK = bT
B:
	if aK == 0 {
		goto A
	}
	Q = bU
	R = aK
d:
	aL = Q
	d7 = R
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if 0 == h2 {
		goto b5
	}
	d8 = 1
	d9 = d7 - d8
	if d9 != 0 {
		aL = aL + d8
		d7 = d9
		goto b4
	}
A:
	ea = 0
b6:
	aM = ea
	al = C
	goto ap
b0:
	hV = *(*int32)(unsafe.Add(a, uint32(dR)))
	B = hV
	goto b1
z:
	u = B
	v = C
	E = base.B2i32(C != dS)
	goto c
b2:
	Q = B
	R = C
	goto d
b5:
	ea = aL
	goto b6
aq:
	if aM != 0 {
		bZ = l
		b0 = aM
		goto aw
	}
	h4 = m.G0
	bV = h4 - 16
	m.G0 = bV
	h5 = *(*int32)(unsafe.Add(a, _consts[48]))
	eb = *(*int32)(unsafe.Add(a, _consts[47]))
	if eb != 0 {
		bW = eb
		goto C
	}
	ec = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = ec
	ed = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ec+28)))
	if ee == ed {
		bW = ed
		goto C
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ee+12)))
	bW = h6
C:
	h7 = *(*int32)(unsafe.Add(a, uint32(h5+44)))
	m.G0 = bV + 16
	ef = base.B2i32(h7 == bW)
	if ef == 0 {
		goto b7
	}
	ei = l
	ej = ef
b8:
	bY = ei
	aN = ej
	goto ar
b7:
	bX = base.B2i32(l == 0)
	if l == 0 {
		am = s
		an = l
		ao = bX
		goto f
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l+17))))
	eh = base.B2i32(eg != 1)
	if eg != 1 {
		am = s
		an = eh
		ao = bX
		goto f
	}
	ei = eh
	ej = bX
	goto b8
as:
	m.StepsLeft = b - 1
	h9 = Fn7542(m, s)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		e = s
		f = bY
		g = aN
		h = al
		i = 3
		goto a
	}
	aO = h9
	goto at
au:
	ek = ib
	goto av
ax:
	m.StepsLeft = b - 1
	id = Fn7659(m, s)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		e = s
		f = bZ
		g = b0
		h = al
		i = 4
		goto a
	}
	el = id
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = am
	aP = r + 16
	goto aA
aB:
	aQ = 0
	ii = m.G1
	if ii == 2 {
		goto b9
	}
	b1 = 16994873
	aR = aP
	em = aQ
	b2 = aQ
	en = aQ
ca:
	is = m.G1
	if is == 2 {
		goto cb
	}
	b3 = aQ
cc:
	iz = m.G1
	if iz == 0 {
		goto cd
	}
	b5 = em
	b6 = en
ce:
	iA = m.G1
	ep = 0
	if base.B2i32(iA == ep)|base.B2i32(b3 == ep) != 0 {
		goto cf
	}
	S = b5
cg:
	iD = m.G1
	if iD == 0 {
		goto ch
	}
	b7 = b2
ci:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(b3 == 1) != 0 {
		goto cj
	}
ck:
	iI = m.G1
	if iI == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iS = m.G1
	if iS == 1 {
		e = aP
		f = an
		g = ao
		h = al
		i = 5
		goto a
	}
	b8 = ew
	goto aC
b9:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 20
	im = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(ap)))
	io = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	b1 = in
	aR = ir
	em = io
	b2 = ip
	en = iq
	goto ca
E:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = ev
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = b1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = b6
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 20
	ew = 0
	goto D
cb:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	b3 = iy
	goto cc
cd:
	eo = m.G0
	b4 = eo - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = aR
	b5 = eo
	b6 = b4
	goto ce
cf:
	m.StepsLeft = b - 1
	iB = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		et = b5
		eu = b2
		ev = 0
		goto E
	}
	S = iB
	goto cg
ch:
	eq = S + 16
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if iE&32 != 0 {
		goto cm
	}
	er = eq
cn:
	b7 = er
	goto ci
cm:
	iF = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = iF
	goto cn
cj:
	m.StepsLeft = b - 1
	Fn7445(m, S, b7, b1, aR)
	a = m.M
	b = m.StepsLeft
	es = 1
	iH = m.G1
	if iH == es {
		et = S
		eu = b7
		ev = es
		goto E
	}
	goto ck
cl:
	m.G0 = b6 + 16
	ew = S
	goto D
aD:
	H = aS
	goto aE
aF:
	ey = iU
	goto aG
aH:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 6) != 0 {
		goto co
	}
	b9 = F
cp:
	iZ = m.G1
	if iZ == 0 {
		A = b9
		goto b
	}
	I = b9
	goto aI
co:
	m.StepsLeft = b - 1
	iX = Fn5938(m, F, 10)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e = F
		f = c
		g = H
		h = k
		i = 6
		goto a
	}
	b9 = iX
	goto cp
aJ:
	switch I {
	case 0:
		cv = I
		goto aQ
	default:
		w = I
		goto aT
	case 2:
	case 6:
		ck = I
		goto aN
	}
	goto aK
aL:
	ez = 0
	i2 = m.G1
	if i2 == 2 {
		goto cq
	}
	aT = 16850255
	J = 3
	eA = ez
cr:
	ja = m.G1
	if ja == 2 {
		goto cs
	}
	aU = ez
ct:
	jh = m.G1
	if jh == 0 {
		goto cu
	}
	n = eA
cv:
	jj = m.G1
	if jj == 0 {
		goto cw
	}
	cc = aT
cx:
	jk = m.G1
	eC = 0
	if base.B2i32(jk == eC)|base.B2i32(aU == eC) != 0 {
		goto cy
	}
cz:
	jm = m.G1
	if jm == 0 {
		goto cA
	}
	aV = cc
F:
	jn = m.G1
	if jn == 0 {
		goto cB
	}
	aW = aV
cC:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(aU == 1) != 0 {
		goto cD
	}
	cd = aW
cE:
	jt = m.G1
	if jt == 0 {
		goto cF
	}
	aX = cd
	ce = J
cG:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(aU == 2) != 0 {
		goto cH
	}
	eE = aX
cI:
	jx = m.G1
	if jx == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	jH = m.G1
	if jH == 1 {
		e = I
		f = c
		g = H
		h = k
		i = 7
		goto a
	}
	cj = eF
	goto aM
cq:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 12
	i6 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	aT = i7
	J = i9
	eA = i8
	goto cr
i:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = ch
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cf
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = n
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 12
	eF = 0
	goto G
cs:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	aU = jg
	goto ct
cu:
	ji = m.G0
	cb = ji - 32
	m.G0 = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = 1610612736
	n = cb
	goto cv
cw:
	if aT != 0 {
		aV = aT
		goto F
	}
	eB = 17013876
	if J == 0 {
		aV = eB
		goto F
	}
	cc = eB
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		cf = cc
		cg = J
		ch = 0
		goto i
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	jo = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = jo
	jp = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+30)) = uint16(jp)
	aW = n + 4
	goto cC
cD:
	m.StepsLeft = b - 1
	jr = Fn7529(m, aW)
	a = m.M
	b = m.StepsLeft
	eD = 1
	js = m.G1
	if js == eD {
		cf = aW
		cg = J
		ch = eD
		goto i
	}
	cd = jr
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cd
	aX = n + 4
	ce = n + 30
	goto cG
cH:
	m.StepsLeft = b - 1
	jv = Fn7513(m, 18726576, aX, ce)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		cf = aX
		cg = ce
		ch = 2
		goto i
	}
	eE = jv
	goto cI
cJ:
	m.G0 = n + 32
	eF = eE
	goto G
aO:
	eG = 0
	jK = m.G1
	if jK == 2 {
		goto cK
	}
	aY = 16866700
	K = 4
	eH = eG
cL:
	jS = m.G1
	if jS == 2 {
		goto cM
	}
	aZ = eG
cN:
	jZ = m.G1
	if jZ == 0 {
		goto cO
	}
	o = eH
cP:
	j1 = m.G1
	if j1 == 0 {
		goto cQ
	}
	cn = aY
cR:
	j2 = m.G1
	eJ = 0
	if base.B2i32(j2 == eJ)|base.B2i32(aZ == eJ) != 0 {
		goto cS
	}
cT:
	j4 = m.G1
	if j4 == 0 {
		goto cU
	}
	a0 = cn
H:
	j5 = m.G1
	if j5 == 0 {
		goto cV
	}
	a1 = a0
cW:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(aZ == 1) != 0 {
		goto cX
	}
	co = a1
cY:
	kb = m.G1
	if kb == 0 {
		goto cZ
	}
	a2 = co
	cp = K
c0:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aZ == 2) != 0 {
		goto c1
	}
	eL = a2
c2:
	kf = m.G1
	if kf == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kp = m.G1
	if kp == 1 {
		e = ck
		f = c
		g = H
		h = k
		i = 8
		goto a
	}
	cu = eM
	goto aP
cK:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 12
	jO = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(cl)))
	jQ = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aY = jP
	K = jR
	eH = jQ
	goto cL
j:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = cs
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cq
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = o
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 12
	eM = 0
	goto I
cM:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	aZ = jY
	goto cN
cO:
	j0 = m.G0
	cm = j0 - 32
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = 1610612736
	o = cm
	goto cP
cQ:
	if aY != 0 {
		a0 = aY
		goto H
	}
	eI = 17013876
	if K == 0 {
		a0 = eI
		goto H
	}
	cn = eI
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		cq = cn
		cr = K
		cs = 0
		goto j
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = K
	j6 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j6
	j7 = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+30)) = uint16(j7)
	a1 = o + 4
	goto cW
cX:
	m.StepsLeft = b - 1
	j9 = Fn7529(m, a1)
	a = m.M
	b = m.StepsLeft
	eK = 1
	ka = m.G1
	if ka == eK {
		cq = a1
		cr = K
		cs = eK
		goto j
	}
	co = j9
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = co
	a2 = o + 4
	cp = o + 30
	goto c0
c1:
	m.StepsLeft = b - 1
	kd = Fn7513(m, 18726576, a2, cp)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		cq = a2
		cr = cp
		cs = 2
		goto j
	}
	eL = kd
	goto c2
c3:
	m.G0 = o + 32
	eM = eL
	goto I
aR:
	eN = 0
	ks = m.G1
	if ks == 2 {
		goto c4
	}
	a3 = 16872869
	L = 5
	eO = eN
c5:
	kA = m.G1
	if kA == 2 {
		goto c6
	}
	a4 = eN
c7:
	kH = m.G1
	if kH == 0 {
		goto c8
	}
	p = eO
c9:
	kJ = m.G1
	if kJ == 0 {
		goto da
	}
	cy = a3
db:
	kK = m.G1
	eQ = 0
	if base.B2i32(kK == eQ)|base.B2i32(a4 == eQ) != 0 {
		goto dc
	}
dd:
	kM = m.G1
	if kM == 0 {
		goto de
	}
	a5 = cy
J:
	kN = m.G1
	if kN == 0 {
		goto df
	}
	a6 = a5
dg:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(a4 == 1) != 0 {
		goto dh
	}
	cz = a6
di:
	kT = m.G1
	if kT == 0 {
		goto dj
	}
	a7 = cz
	cA = L
dk:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(a4 == 2) != 0 {
		goto dl
	}
	eS = a7
dm:
	kX = m.G1
	if kX == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	k7 = m.G1
	if k7 == 1 {
		e = cv
		f = c
		g = H
		h = k
		i = 9
		goto a
	}
	cF = eT
	goto aS
c4:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 12
	kw = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ky = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	a3 = kx
	L = kz
	eO = ky
	goto c5
k:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = cD
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = p
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 12
	eT = 0
	goto K
c6:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	a4 = kG
	goto c7
c8:
	kI = m.G0
	cx = kI - 32
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = 1610612736
	p = cx
	goto c9
da:
	if a3 != 0 {
		a5 = a3
		goto J
	}
	eP = 17013876
	if L == 0 {
		a5 = eP
		goto J
	}
	cy = eP
	goto db
dc:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		cB = cy
		cC = L
		cD = 0
		goto k
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = L
	kO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = kO
	kP = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+30)) = uint16(kP)
	a6 = p + 4
	goto dg
dh:
	m.StepsLeft = b - 1
	kR = Fn7529(m, a6)
	a = m.M
	b = m.StepsLeft
	eR = 1
	kS = m.G1
	if kS == eR {
		cB = a6
		cC = L
		cD = eR
		goto k
	}
	cz = kR
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cz
	a7 = p + 4
	cA = p + 30
	goto dk
dl:
	m.StepsLeft = b - 1
	kV = Fn7513(m, 18726576, a7, cA)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		cB = a7
		cC = cA
		cD = 2
		goto k
	}
	eS = kV
	goto dm
dn:
	m.G0 = p + 32
	eT = eS
	goto K
aU:
	a8 = H
	goto aV
aW:
	if a8 != 0 {
		q = w
		c4 = a8
		goto s
	}
	lb = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = lb&31 - 2
	goto aX
aY:
	switch ar {
	case 0, 1:
		bf = w
		bg = ar
		goto bc
	default:
		q = w
		c4 = ar
		goto s
	case 3:
	}
	ld = m.G0
	cG = ld - 16
	m.G0 = cG
	le = *(*int32)(unsafe.Add(a, _consts[48]))
	eU = *(*int32)(unsafe.Add(a, _consts[47]))
	if eU != 0 {
		cH = eU
		goto L
	}
	eV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eV
	eW = 0
	eX = *(*int32)(unsafe.Add(a, uint32(eV+28)))
	if eX == eW {
		cH = eW
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(eX+12)))
	cH = lf
L:
	lg = *(*int32)(unsafe.Add(a, uint32(le+44)))
	m.G0 = cG + 16
	cI = base.B2i32(lg == cH)
	goto aZ
a0:
	li = base.B2i32(c == 0)
	if c == 0 {
		au = w
		av = li
		goto r
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	eZ = base.B2i32(eY != 1)
	if eY != 1 {
		au = w
		av = eZ
		goto r
	}
	a9 = eZ
	goto a1
a2:
	m.StepsLeft = b - 1
	lk = Fn7659(m, w)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		e = w
		f = c
		g = a9
		h = k
		i = 10
		goto a
	}
	cJ = lk
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = cJ
	ba = r + 48
	goto a5
a6:
	bb = 0
	lo = m.G1
	if lo == 2 {
		goto do
	}
	cK = 16984263
	bc = ba
	e0 = bb
	cL = bb
	e1 = bb
dp:
	ly = m.G1
	if ly == 2 {
		goto dq
	}
	cM = bb
dr:
	lF = m.G1
	if lF == 0 {
		goto ds
	}
	cO = e0
	cP = e1
dt:
	lG = m.G1
	e3 = 0
	if base.B2i32(lG == e3)|base.B2i32(cM == e3) != 0 {
		goto du
	}
	T = cO
dv:
	lJ = m.G1
	if lJ == 0 {
		goto dw
	}
	cQ = cL
dx:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(cM == 1) != 0 {
		goto dy
	}
dz:
	lO = m.G1
	if lO == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	lY = m.G1
	if lY == 1 {
		e = ba
		f = c
		g = a9
		h = k
		i = 11
		goto a
	}
	cR = fa
	goto a7
do:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 20
	ls = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(as)))
	lu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(as)+16))
	lx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cK = lt
	bc = lx
	e0 = lu
	cL = lv
	e1 = lw
	goto dp
N:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = e9
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = e8
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cP
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 20
	fa = 0
	goto M
dq:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	cM = lE
	goto dr
ds:
	e2 = m.G0
	cN = e2 - 16
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = bc
	cO = e2
	cP = cN
	goto dt
du:
	m.StepsLeft = b - 1
	lH = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		e7 = cO
		e8 = cL
		e9 = 0
		goto N
	}
	T = lH
	goto dv
dw:
	e4 = T + 16
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if lK&32 != 0 {
		goto dB
	}
	e5 = e4
dC:
	cQ = e5
	goto dx
dB:
	lL = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = lL
	goto dC
dy:
	m.StepsLeft = b - 1
	Fn7445(m, T, cQ, cK, bc)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	lN = m.G1
	if lN == e6 {
		e7 = T
		e8 = cQ
		e9 = e6
		goto N
	}
	goto dz
dA:
	m.G0 = cP + 16
	fa = T
	goto M
a8:
	m.StepsLeft = b - 1
	l3 = Fn7660(m, au)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		e = au
		f = c
		g = av
		h = k
		i = 12
		goto a
	}
	bd = l3
	goto a9
ba:
	fb = 0
	l6 = m.G1
	if l6 == 2 {
		goto dD
	}
	x = bd
	U = c
dE:
	md = m.G1
	if md == 2 {
		goto dF
	}
	cS = fb
dG:
	mk = m.G1
	if mk == 0 {
		goto dH
	}
	ff = fb
dI:
	mp = m.G1
	if mp == 0 {
		goto dJ
	}
	cT = U
dK:
	ms = m.G1
	fi = 0
	if base.B2i32(ms == fi)|base.B2i32(cS == fi) != 0 {
		goto dL
	}
	cU = cT
dM:
	mv = m.G1
	if cU != 0 {
		goto dN
	}
	fj = 1
dO:
	if fj == 0 {
		be = x
		goto l
	}
	fk = cU
dP:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(cS == 1) != 0 {
		goto dQ
	}
	fm = x
dR:
	be = fm
l:
	mz = m.G1
	if mz == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	mJ = m.G1
	if mJ == 1 {
		e = bd
		f = c
		g = av
		h = k
		i = 13
		goto a
	}
	cV = fq
	goto bb
dD:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fc)))
	mc = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	x = mb
	U = mc
	goto dE
P:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = fo
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = x
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fn
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 8
	fq = 0
	goto O
dF:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	cS = mj
	goto dG
dH:
	fd = x + 16
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if ml&32 != 0 {
		goto dT
	}
	fe = fd
dU:
	mn = *(*int32)(unsafe.Add(a, uint32(x+12)))
	m.StepsLeft = b - 1
	mo = Fn9830(m, fe, 0, mn)
	a = m.M
	b = m.StepsLeft
	ff = mo
	goto dI
dT:
	mm = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = mm
	goto dU
dJ:
	if ff != 0 {
		fk = U
		goto dP
	}
	m.StepsLeft = b - 1
	mq = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	if mq == 0 {
		goto dV
	}
	fh = U
dW:
	cT = fh
	goto dK
dV:
	if U == 0 {
		be = x
		goto l
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(U+17))))
	mr = base.B2i32(fg != 1)
	if fg != 1 {
		be = x
		goto l
	}
	fh = mr
	goto dW
dL:
	m.StepsLeft = b - 1
	mt = Fn7542(m, x)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		fn = cT
		fo = 0
		goto P
	}
	cU = mt
	goto dM
dN:
	fj = mv
	goto dO
dQ:
	m.StepsLeft = b - 1
	mx = Fn7659(m, x)
	a = m.M
	b = m.StepsLeft
	fl = 1
	my = m.G1
	if my == fl {
		fn = fk
		fo = fl
		goto P
	}
	fm = mx
	goto dR
dS:
	fq = be
	goto O
bd:
	bh = 0
	mM = m.G1
	if mM == 2 {
		goto dX
	}
	cW = bf
	fr = bh
	fs = bh
	ft = bh
dY:
	mV = m.G1
	if mV == 2 {
		goto dZ
	}
	cX = bh
d0:
	m2 = m.G1
	if m2 == 0 {
		goto d1
	}
	bj = cW
	bk = fr
	cZ = fs
	bl = ft
d2:
	m5 = m.G1
	fu = 0
	if base.B2i32(m5 == fu)|base.B2i32(cX == fu) != 0 {
		goto d3
	}
	bm = bj
d4:
	m8 = m.G1
	m9 = m.G1
	if m9 != 0 {
		goto d5
	}
	fv = base.B2i32(bm == 2)
d6:
	if fv != 0 {
		goto d7
	}
	fw = 1
d8:
	if fw != 0 {
		goto d9
	}
	fz = bk
ea:
	nd = m.G1
	if nd == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	nn = m.G1
	if nn == 1 {
		e = bf
		f = c
		g = bg
		h = k
		i = 14
		goto a
	}
	bo = fC
	goto be
dX:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 16
	mQ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(bi)))
	mS = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	cW = mR
	fr = mU
	fs = mS
	ft = mT
	goto dY
R:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = fB
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 4
	nj = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bl
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 16
	fC = 0
	goto Q
dZ:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	cX = m1
	goto d0
d1:
	m3 = m.G0
	cY = m3 - 16
	m.G0 = cY
	m.StepsLeft = b - 1
	m4 = Fn6056(m, cW)
	a = m.M
	b = m.StepsLeft
	bj = m4
	bk = 2
	cZ = cY
	bl = cY + 15
	goto d2
d3:
	m.StepsLeft = b - 1
	m6 = Fn8430(m, bj, bl, 4644)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		fA = bj
		fB = 0
		goto R
	}
	bm = m6
	goto d4
d5:
	fv = bl
	goto d6
d7:
	fw = m8
	goto d8
d9:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(cX == 1) != 0 {
		goto ec
	}
	fy = bk
ed:
	fz = fy
	goto ea
ec:
	m.StepsLeft = b - 1
	nb = Fn7560(m, bm)
	a = m.M
	b = m.StepsLeft
	fx = 1
	nc = m.G1
	if nc == fx {
		fA = bm
		fB = fx
		goto R
	}
	fy = nb
	goto ed
eb:
	m.G0 = cZ + 16
	fC = fz
	goto Q
bf:
	fD = 0
	np = m.G1
	if np == 2 {
		goto ee
	}
	y = bo
	V = c
ef:
	nw = m.G1
	if nw == 2 {
		goto eg
	}
	c0 = fD
eh:
	nD = m.G1
	if nD == 0 {
		goto ei
	}
	fH = fD
ej:
	nI = m.G1
	if nI == 0 {
		goto ek
	}
	c1 = V
el:
	nL = m.G1
	fK = 0
	if base.B2i32(nL == fK)|base.B2i32(c0 == fK) != 0 {
		goto em
	}
	c2 = c1
en:
	nO = m.G1
	if c2 != 0 {
		goto eo
	}
	fL = 1
ep:
	if fL == 0 {
		bp = y
		goto m
	}
	fM = c2
eq:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(c0 == 1) != 0 {
		goto er
	}
	fO = y
es:
	bp = fO
m:
	nS = m.G1
	if nS == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	n2 = m.G1
	if n2 == 1 {
		e = bo
		f = c
		g = bg
		h = k
		i = 15
		goto a
	}
	c3 = fS
	goto bg
ee:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 8
	nt = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = *(*int32)(unsafe.Add(a, uint32(fE)))
	nv = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	y = nu
	V = nv
	goto ef
T:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = fQ
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = y
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = fP
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 8
	fS = 0
	goto S
eg:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	c0 = nC
	goto eh
ei:
	fF = y + 16
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if nE&32 != 0 {
		goto eu
	}
	fG = fF
ev:
	nG = *(*int32)(unsafe.Add(a, uint32(y+12)))
	m.StepsLeft = b - 1
	nH = Fn9830(m, fG, 0, nG)
	a = m.M
	b = m.StepsLeft
	fH = nH
	goto ej
eu:
	nF = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = nF
	goto ev
ek:
	if fH != 0 {
		fM = V
		goto eq
	}
	m.StepsLeft = b - 1
	nJ = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	if nJ == 0 {
		goto ew
	}
	fJ = V
ex:
	c1 = fJ
	goto el
ew:
	if V == 0 {
		bp = y
		goto m
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(V+17))))
	nK = base.B2i32(fI != 1)
	if fI != 1 {
		bp = y
		goto m
	}
	fJ = nK
	goto ex
em:
	m.StepsLeft = b - 1
	nM = Fn7542(m, y)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		fP = c1
		fQ = 0
		goto T
	}
	c2 = nM
	goto en
eo:
	fL = nO
	goto ep
er:
	m.StepsLeft = b - 1
	nQ = Fn7659(m, y)
	a = m.M
	b = m.StepsLeft
	fN = 1
	nR = m.G1
	if nR == fN {
		fP = fM
		fQ = fN
		goto T
	}
	fO = nQ
	goto es
et:
	fS = bp
	goto S
bh:
	if q == 0 {
		goto n
	}
	if q&3 != 0 {
		goto n
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if n5&31 != 12 {
		goto n
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	c5 = n6 & -2
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c5 == 18074496 {
		fU = 6
		goto ez
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c5+52)))
	if fT != 0 {
		c5 = fT
		goto ey
	}
n:
	fU = 0
ez:
	bq = base.B2i32(fU == 0)
	goto bi
bj:
	if bq != 0 {
		X = q
		bt = bq
		bu = k
		goto t
	}
	fV = q + 20
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if n8&1 == 0 {
		goto eA
	}
	aw = fV
eB:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if oa == 2 {
		X = q
		bt = aw
		bu = k
		goto t
	}
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ax = aw
	ay = ob << 22 >> 31 & 16970479
	goto bk
eA:
	n9 = *(*int32)(unsafe.Add(a, uint32(fV)))
	aw = n9
	goto eB
bl:
	m.StepsLeft = b - 1
	od = Fn6436(m, q, ax, ay)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		e = q
		f = c
		g = ax
		h = ay
		i = 16
		goto a
	}
	br = od
	goto bm
bn:
	fW = 0
	og = m.G1
	if og == 2 {
		goto eC
	}
	z = br
	W = c
eD:
	on = m.G1
	if on == 2 {
		goto eE
	}
	c6 = fW
eF:
	ou = m.G1
	if ou == 0 {
		goto eG
	}
	f0 = fW
eH:
	oz = m.G1
	if oz == 0 {
		goto eI
	}
	c7 = W
eJ:
	oC = m.G1
	f3 = 0
	if base.B2i32(oC == f3)|base.B2i32(c6 == f3) != 0 {
		goto eK
	}
	c8 = c7
eL:
	oF = m.G1
	if c8 != 0 {
		goto eM
	}
	f4 = 1
eN:
	if f4 == 0 {
		bs = z
		goto o
	}
	f5 = c8
eO:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(c6 == 1) != 0 {
		goto eP
	}
	f7 = z
eQ:
	bs = f7
o:
	oJ = m.G1
	if oJ == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	oT = m.G1
	if oT == 1 {
		e = br
		f = c
		g = ax
		h = ay
		i = 17
		goto a
	}
	c9 = gb
	goto bo
eC:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 8
	ok = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(fX)))
	om = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	z = ol
	W = om
	goto eD
V:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = f9
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = z
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = f8
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 8
	gb = 0
	goto U
eE:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	c6 = ot
	goto eF
eG:
	fY = z + 16
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if ov&32 != 0 {
		goto eS
	}
	fZ = fY
eT:
	ox = *(*int32)(unsafe.Add(a, uint32(z+12)))
	m.StepsLeft = b - 1
	oy = Fn9830(m, fZ, 0, ox)
	a = m.M
	b = m.StepsLeft
	f0 = oy
	goto eH
eS:
	ow = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = ow
	goto eT
eI:
	if f0 != 0 {
		f5 = W
		goto eO
	}
	m.StepsLeft = b - 1
	oA = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	if oA == 0 {
		goto eU
	}
	f2 = W
eV:
	c7 = f2
	goto eJ
eU:
	if W == 0 {
		bs = z
		goto o
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(W+17))))
	oB = base.B2i32(f1 != 1)
	if f1 != 1 {
		bs = z
		goto o
	}
	f2 = oB
	goto eV
eK:
	m.StepsLeft = b - 1
	oD = Fn7542(m, z)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		f8 = c7
		f9 = 0
		goto V
	}
	c8 = oD
	goto eL
eM:
	f4 = oF
	goto eN
eP:
	m.StepsLeft = b - 1
	oH = Fn7659(m, z)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	oI = m.G1
	if oI == f6 {
		f8 = f5
		f9 = f6
		goto V
	}
	f7 = oH
	goto eQ
eR:
	gb = bs
	goto U
bp:
	gc = 0
	oW = m.G1
	if oW == 2 {
		goto eW
	}
	N = X
	O = c
	gd = gc
eX:
	o4 = m.G1
	if o4 == 2 {
		goto eY
	}
	bv = gc
eZ:
	pb = m.G1
	if pb == 0 {
		goto e0
	}
	bw = N
	db = gd
e1:
	pd = m.G1
	gf = 0
	if base.B2i32(pd == gf)|base.B2i32(bv == gf) != 0 {
		goto e2
	}
	t = bw
e3:
	pg = m.G1
	if pg == 0 {
		goto e4
	}
	bx = db
e5:
	pl = m.G1
	if pl == 0 {
		goto e6
	}
	dc = O
e7:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(bv == 1) != 0 {
		goto e8
	}
	dd = dc
e9:
	pr = m.G1
	if dd != 0 {
		goto fa
	}
	gl = 1
fb:
	if gl == 0 {
		by = t
		goto p
	}
	gm = dd
fc:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(bv == 2) != 0 {
		goto fd
	}
	gn = t
fe:
	by = gn
p:
	pv = m.G1
	if pv == 0 {
		goto ff
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	pF = m.G1
	if pF == 1 {
		e = X
		f = c
		g = bt
		h = bu
		i = 18
		goto a
	}
	dj = gp
	goto bq
eW:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 12
	o0 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, uint32(da)))
	o2 = *(*int32)(unsafe.Add(a, uint32(da)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	N = o1
	O = o3
	gd = o2
	goto eX
q:
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = dh
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 4
	pB = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(di))) = de
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = dg
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 12
	gp = 0
	goto W
eY:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	bv = pa
	goto eZ
e0:
	if N == 0 {
		goto X
	}
	if N&3 != 0 {
		goto X
	}
	Y = N + 4
e:
	pc = *(*int32)(unsafe.Add(a, uint32(Y)))
	bw = pc
	db = Y
	goto e1
X:
	switch N {
	case 0:
		Y = 18725124
		goto e
	default:
	case 2:
		goto fg
	case 6:
		goto fh
	}
	if N&1 != 0 {
		goto fi
	}
	ge = 18726620
fj:
	Y = ge
	goto e
fh:
	Y = 18725120
	goto e
fg:
	Y = 18725116
	goto e
fi:
	ge = 18725052
	goto fj
e2:
	m.StepsLeft = b - 1
	pe = Fn8438(m, bw)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		de = bw
		df = O
		dg = db
		dh = 0
		goto q
	}
	t = pe
	goto e3
e4:
	gg = t + 16
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ph&32 != 0 {
		goto fk
	}
	gh = gg
fl:
	pj = *(*int32)(unsafe.Add(a, uint32(t+12)))
	m.StepsLeft = b - 1
	pk = Fn9830(m, gh, 0, pj)
	a = m.M
	b = m.StepsLeft
	bx = pk
	goto e5
fk:
	pi = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = pi
	goto fl
e6:
	if bx != 0 {
		gm = O
		goto fc
	}
	m.StepsLeft = b - 1
	pm = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	if pm == 0 {
		goto fm
	}
	gj = O
fn:
	dc = gj
	goto e7
fm:
	if O == 0 {
		by = t
		goto p
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(O+17))))
	pn = base.B2i32(gi != 1)
	if gi != 1 {
		by = t
		goto p
	}
	gj = pn
	goto fn
e8:
	m.StepsLeft = b - 1
	pp = Fn7542(m, t)
	a = m.M
	b = m.StepsLeft
	gk = 1
	pq = m.G1
	if pq == gk {
		de = t
		df = dc
		dg = bx
		dh = gk
		goto q
	}
	dd = pp
	goto e9
fa:
	gl = pr
	goto fb
fd:
	m.StepsLeft = b - 1
	pt = Fn7659(m, t)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		de = t
		df = gm
		dg = bx
		dh = 2
		goto q
	}
	gn = pt
	goto fe
ff:
	gp = by
	goto W
br:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = dj
	bz = r + 32
	goto bs
bt:
	bA = 0
	pI = m.G1
	if pI == 2 {
		goto fo
	}
	dk = 16941092
	bB = bz
	gq = bA
	dl = bA
	gr = bA
fp:
	pS = m.G1
	if pS == 2 {
		goto fq
	}
	dm = bA
fr:
	pZ = m.G1
	if pZ == 0 {
		goto fs
	}
	do = gq
	dp = gr
ft:
	p0 = m.G1
	gt = 0
	if base.B2i32(p0 == gt)|base.B2i32(dm == gt) != 0 {
		goto fu
	}
	Z = do
fv:
	p3 = m.G1
	if p3 == 0 {
		goto fw
	}
	dq = dl
fx:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(dm == 1) != 0 {
		goto fy
	}
fz:
	p8 = m.G1
	if p8 == 0 {
		goto fA
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	qi = m.G1
	if qi == 1 {
		e = bz
		f = c
		g = dj
		h = bu
		i = 19
		goto a
	}
	gB = gA
	goto bu
fo:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 20
	pM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(az)))
	pO = *(*int32)(unsafe.Add(a, uint32(az)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	pR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dk = pN
	bB = pR
	gq = pO
	dl = pP
	gr = pQ
	goto fp
Z:
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = gz
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 4
	qe = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = dp
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 20
	gA = 0
	goto Y
fq:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	dm = pY
	goto fr
fs:
	gs = m.G0
	dn = gs - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = bB
	do = gs
	dp = dn
	goto ft
fu:
	m.StepsLeft = b - 1
	p1 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		gx = do
		gy = dl
		gz = 0
		goto Z
	}
	Z = p1
	goto fv
fw:
	gu = Z + 16
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if p4&32 != 0 {
		goto fB
	}
	gv = gu
fC:
	dq = gv
	goto fx
fB:
	p5 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = p5
	goto fC
fy:
	m.StepsLeft = b - 1
	Fn7445(m, Z, dq, dk, bB)
	a = m.M
	b = m.StepsLeft
	gw = 1
	p7 = m.G1
	if p7 == gw {
		gx = Z
		gy = dq
		gz = gw
		goto Z
	}
	goto fz
fA:
	m.G0 = dp + 16
	gA = Z
	goto Y
bv:
	m.G0 = r - -64
	m.StepsLeft = b
	return A
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c1, c2, c3, c4, c5, v, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, B, P, y, bS, bT, bU, bV, bW, a9, C, D, dh, di, dj int32
	var dk, dl, dm, dn, g, do, dp, ba, bX, dq, bb, dr, ds, bY, at, i int32
	var h, e, z, dt, au, du, bZ, b0, b1, bc, bd, dv, b2, b3, dw, dx int32
	var W, b4, dy, av, X, Y, dz, dA, b5, dB, aw, dC, dD, dE, b6, b7 int32
	var b8, d, b9, be, dF, bf, ca, dG, ax, Q, c, f, dH, Z, dI, cb int32
	var dJ, dK, dL, ay, dM, cc, cd, ce, dN, dO, aa, cf, dP, dQ, dR, az int32
	var dS, dT, bg, dU, cg, ch, ci, H, F, aA, dV, ab, ac, ad, dW, dX int32
	var dY, dZ, aB, d0, cj, ck, cl, cm, cn, bh, R, S, T, d1, co, cp int32
	var cq, cr, I, ae, bi, bj, aC, d2, cs, aD, ct, cu, cv, cw, cx, cy int32
	var cz, bk, bl, af, J, ag, ah, U, ai, d3, d4, d5, aE, d6, cA, bm int32
	var cB, bn, bo, cC, bp, bq, aj, br, d7, cD, cE, cF, cG, K, L, ak int32
	var G, E, aF, N, O, d8, d9, cH, cI, ea, eb, ec, aG, ed, cJ, bs int32
	var ee, ef, al, eg, cK, cL, bt, aH, cM, am, aI, aJ, aK, aL, aM, aN int32
	var eh, ei, an, ej, bu, ek, el, em, en, eo, cN, ep, eq, w, cO, er int32
	var es, et, eu, ev, ew, ex, cP, ey, aO, cQ, ez, eA, bv, bw, eB, cR int32
	var eC, eD, cS, aP, eE, eF, eG, eH, eI, eJ, eK, cT, eL, eM, eN, aQ int32
	var eO, aR, eP, eQ, eR, eS, cU, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var eT, eU, aS, eV, eW, eX, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var eY, cV, aT, aU, aV, aW, aX, ao, aY, aZ, a0, a1, eZ, cW, V, ap int32
	var aq, a2, a3, bQ, ar, as, a4, a5, e0, e1, a6, e2, e3, e4, a7, e5 int32
	var cX, a8, cY, cZ, bR, c0, e6, e7, e8, j, k, l, n, o, p, q int32
	var r, s, t, u, e9, fa, fb, fc, fd, fe, x, ff, fg, fh int32
	A = 0
	c1 = m.G1
	if c1 == 2 {
		goto l
	}
	B = l0
	P = l1
	y = l2
	bS = A
	bT = A
	bU = A
	bV = A
	bW = A
	a9 = A
	C = A
	D = A
m:
	dh = m.G1
	if dh == 2 {
		goto n
	}
	g = A
o:
	do = m.G1
	if do == 0 {
		goto p
	}
	at = bS
	i = bT
	h = bU
	e = bV
	z = bW
q:
	dt = m.G1
	if dt == 0 {
		goto r
	}
	bc = at
	bd = a9
s:
	dv = m.G1
	b2 = 0
	if base.B2i32(dv == b2)|base.B2i32(g == b2) != 0 {
		goto t
	}
u:
	dx = m.G1
	if dx == 0 {
		goto v
	}
	W = bc
	b4 = bd
w:
	dy = m.G1
	if dy == 0 {
		goto x
	}
	av = B
	X = P
	Y = b4
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aw = av
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	dD = base.B2i32(aw == 0)
	if aw == 0 {
		bt = dD
		aH = X
		cM = y
		am = W
		aI = i
		aJ = h
		aK = z
		aL = Y
		aM = C
		aN = D
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b6 = dE
	b7 = e + 8
D:
	b8 = X
	d = b6
	b9 = Y
	be = b7
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	ax = be
	Q = b8
	c = y
	f = b9
G:
	dH = m.G1
	if dH == 0 {
		goto H
	}
	Z = ax
I:
	dI = m.G1
	if Z != 0 {
		goto J
	}
	cb = 1
K:
	if cb != 0 {
		goto L
	}
	ce = Z
M:
	dN = m.G1
	dO = m.G1
	if dO != 0 {
		goto N
	}
	aa = base.B2i32(i == 2)
O:
	if aa != 0 {
		goto P
	}
	cf = 1
Q:
	if cf == 0 {
		bg = aa
		goto e
	}
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	az = aa
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	bg = az
e:
	dU = m.G1
	if dU != 0 {
		goto U
	}
	cg = d
	ch = 0
	ci = -1
V:
	H = cg
	F = ch
	aA = ci
W:
	dV = m.G1
	if dV == 0 {
		goto X
	}
	ab = i
	ac = z
	ad = C
Y:
	dW = m.G1
	if dW|ab == 0 {
		goto Z
	}
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
	aB = ab
ab:
	d0 = m.G1
	if d0 == 0 {
		goto ac
	}
	ck = aB
	cl = h
	cm = ac
	cn = ad
ad:
	bh = ck
	R = cl
	S = cm
	T = cn
f:
	d1 = m.G1
	if d1 == 0 {
		goto ae
	}
	cq = aA
	cr = H
	I = bh
	ae = R
	bi = S
	bj = T
	aC = F
af:
	d2 = m.G1
	if d2 == 0 {
		goto ag
	}
	cw = cq
	cx = cr
	cy = d
	cz = bj
ah:
	bk = cw
	bl = cx
	af = cy
	J = I
	ag = ae
	ah = bi
	U = cz
	ai = aC
ai:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 5) != 0 {
		goto aj
	}
	aE = bk
ak:
	d6 = m.G1
	if d6 == 0 {
		goto al
	}
	cB = aE
	bn = bl
	bo = af
	cC = J
	bp = ag
	bq = ah
	aj = U
	br = ai
am:
	d7 = m.G1
	if d7 == 0 {
		goto an
	}
	cF = cB
	cG = cC
ao:
	K = cF
	L = bn
	ak = bo
	G = cG
	E = bp
	aF = bq
	N = aj
	O = br
g:
	d8 = m.G1
	d9 = m.G1
	if d9 != 0 {
		goto ap
	}
	cH = base.B2i32(E == 2)
aq:
	if cH != 0 {
		goto ar
	}
	cI = 1
as:
	if cI != 0 {
		goto at
	}
	bs = ak
au:
	ee = m.G1
	if ee == 0 {
		goto av
	}
	al = bs
aw:
	eg = m.G1
	if eg == 0 {
		goto ax
	}
	bt = K
	aH = L
	cM = c
	am = al
	aI = G
	aJ = E
	aK = aF
	aL = f
	aM = N
	aN = O
C:
	eh = m.G1
	if eh == 0 {
		goto ay
	}
	an = cM
az:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 7) != 0 {
		goto aA
	}
	aR = bt
aB:
	eP = m.G1
	if eP == 0 {
		goto aC
	}
aD:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
aF:
	eS = m.G1
	if eS == 0 {
		goto aG
	}
	cU = aR
	bx = aH
	by = an
	bz = am
	bA = aI
	bB = aJ
	bC = aK
	bD = aL
	bE = aM
	bF = aN
aH:
	eT = m.G1
	if eT == 0 {
		goto aI
	}
	aS = cU
aJ:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 9) != 0 {
		goto aK
	}
aL:
	eX = m.G1
	if eX == 0 {
		goto aM
	}
	bG = aS
	bH = bx
	bI = by
	bJ = bz
	bK = bA
	bL = bB
	bM = bC
	bN = bD
	bO = bE
	bP = bF
h:
	eY = m.G1
	if eY != 0 {
		goto aN
	}
	cV = -1
aO:
	aT = bG
	aU = bH
	aV = bI
	aW = bJ
	aX = bK
	ao = bL
	aY = cV
	aZ = bN
	a0 = bO
	a1 = bP
c:
	eZ = m.G1
	if eZ != 0 {
		goto aP
	}
	cW = ao
aQ:
	V = aT
	ap = aU
	aq = cW
	a2 = aW
	a3 = aX
	bQ = ao
	ar = aY
	as = aZ
	a4 = a0
	a5 = a1
i:
	e0 = m.G1
	if e0 == 0 {
		goto aR
	}
	a6 = bQ
aS:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 10) != 0 {
		goto aT
	}
	a7 = a2
aU:
	e5 = m.G1
	if e5 == 0 {
		goto aV
	}
	bR = V
	c0 = a6
aW:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(g == 11) != 0 {
		goto aX
	}
aY:
	e8 = m.G1
	if e8 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 44
	c5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	da = *(*int32)(unsafe.Add(a, uint32(v)+20))
	db = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+32))
	de = *(*int32)(unsafe.Add(a, uint32(v)+36))
	df = *(*int32)(unsafe.Add(a, uint32(v)+40))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	B = c6
	P = dg
	y = c7
	bS = c8
	bT = c9
	bU = da
	bV = db
	bW = dc
	a9 = dd
	C = de
	D = df
	goto m
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = u
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = t
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 44
	m.StepsLeft = b
	return 0
n:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	g = dn
	goto o
p:
	dp = m.G0
	ba = dp - 16
	m.G0 = ba
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if bX&1040384 != 0 {
		goto a0
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+20)))
	bb = dq
a1:
	dr = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(bb)))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = bY
	at = base.B2i32(B <= bY)
	i = ds
	h = dr
	e = ba
	z = bX
	goto q
a0:
	bb = y + 16
	goto a1
r:
	if at != 0 {
		b0 = at
		b1 = a9
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	du = base.B2i32(B == 1)
	if B == 1 {
		W = au
		b4 = du
		goto w
	}
	bZ = base.B2i32(B != 2)
	if B != 2 {
		b0 = au
		b1 = bZ
		goto j
	}
	b8 = P
	d = au
	b9 = bZ
	be = P + 4
	goto E
j:
	bc = b0
	bd = b1
	goto s
t:
	b3 = 1
	m.StepsLeft = b - 1
	Fn8601(m, B, b3, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == b3 {
		j = B
		k = P
		l = y
		n = bc
		o = i
		p = h
		q = z
		r = bd
		s = C
		t = D
		u = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	av = e + 12
	X = e + 8
	Y = e + 4
	goto y
z:
	m.StepsLeft = b - 1
	dA = Fn6817(m, W, av, X, Y)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	dB = m.G1
	if dB == b5 {
		j = av
		k = X
		l = y
		n = W
		o = i
		p = h
		q = z
		r = Y
		s = C
		t = D
		u = b5
		goto a
	}
	aw = dA
	goto A
B:
	b6 = W
	b7 = aw
	goto D
F:
	bf = 0
	ca = base.B2i32(y&3 == bf) & base.B2i32(y != bf)
	dG = *(*int32)(unsafe.Add(a, uint32(be)))
	ax = base.B2i32(d == 2)
	Q = ca
	c = dG
	f = ca & base.B2i32(z < bf)
	goto G
H:
	if ax != 0 {
		cq = ax
		cr = Q
		I = i
		ae = h
		bi = z
		bj = C
		aC = D
		goto af
	}
	Z = base.B2i32(c == 2)
	goto I
J:
	cb = dI
	goto K
L:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 2) != 0 {
		goto a2
	}
	ay = Z
a3:
	dM = m.G1
	if dM == 0 {
		goto a4
	}
	cd = ay
a5:
	ce = cd
	goto M
a2:
	m.StepsLeft = b - 1
	dK = Fn6867(m, d, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		j = Z
		k = Q
		l = c
		n = d
		o = i
		p = h
		q = z
		r = f
		s = C
		t = D
		u = 2
		goto a
	}
	ay = dK
	goto a3
a4:
	cc = base.B2i32(0 < ay)
	if 0 < ay {
		cU = cc
		bx = Q
		by = c
		bz = d
		bA = i
		bB = h
		bC = z
		bD = f
		bE = C
		bF = D
		goto aH
	}
	cd = cc
	goto a5
N:
	aa = ce
	goto O
P:
	cf = dN
	goto Q
R:
	m.StepsLeft = b - 1
	dQ = Fn6867(m, i, d)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		j = aa
		k = Q
		l = c
		n = d
		o = i
		p = h
		q = z
		r = f
		s = C
		t = D
		u = 3
		goto a
	}
	az = dQ
	goto S
T:
	dT = base.B2i32(az < 0)
	if az < 0 {
		bg = dT
		goto e
	}
	H = i
	F = 1
	aA = 0
	goto W
U:
	cg = Q
	ch = D
	ci = bg
	goto V
X:
	ab = base.B2i32(h != 2)
	ac = 0
	ad = 1
	goto Y
Z:
	bh = ab
	R = 2
	S = ac
	T = ad
	goto f
aa:
	m.StepsLeft = b - 1
	dY = Fn6867(m, h, d)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = aA
		k = H
		l = c
		n = d
		o = ab
		p = h
		q = ac
		r = f
		s = ad
		t = F
		u = 4
		goto a
	}
	aB = dY
	goto ab
ac:
	cj = base.B2i32(0 <= aB)
	if 0 <= aB {
		bh = cj
		R = h
		S = ac
		T = ad
		goto f
	}
	ck = cj
	cl = d
	cm = -1
	cn = 0
	goto ad
ae:
	co = base.B2i32(c == 2)
	if c == 2 {
		aT = aA
		aU = H
		aV = c
		aW = d
		aX = co
		ao = R
		aY = S
		aZ = f
		a0 = T
		a1 = F
		goto c
	}
	cp = base.B2i32(F == 0)
	if F == 0 {
		cB = cp
		bn = H
		bo = d
		cC = co
		bp = R
		bq = S
		aj = T
		br = F
		goto am
	}
	bk = cp
	bl = H
	af = d
	J = H
	ag = R
	ah = S
	U = T
	ai = F
	goto ai
ag:
	if c == 2 {
		goto a6
	}
	aD = 2
	ct = 1
	cu = 0
	cv = base.B2i32(I == aD)
	if I == aD {
		K = cu
		L = aD
		ak = cv
		G = I
		E = ae
		aF = bi
		N = ct
		O = aC
		goto g
	}
	cw = cu
	cx = aD
	cy = cv
	cz = ct
	goto ah
a6:
	cs = 0
	V = cs
	ap = I
	aq = ae
	a2 = d
	a3 = I
	bQ = ae
	ar = cs
	as = f
	a4 = bj
	a5 = aC
	goto i
aj:
	m.StepsLeft = b - 1
	d4 = Fn6867(m, J, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = bk
		k = bl
		l = c
		n = af
		o = J
		p = ag
		q = ah
		r = f
		s = U
		t = ai
		u = 5
		goto a
	}
	aE = d4
	goto ak
al:
	cA = base.B2i32(0 < aE)
	if 0 < aE {
		goto a7
	}
	bm = J
a8:
	if U != 0 {
		K = cA
		L = bm
		ak = af
		G = J
		E = ag
		aF = ah
		N = U
		O = ai
		goto g
	}
	bG = cA
	bH = bm
	bI = c
	bJ = af
	bK = J
	bL = ag
	bM = ah
	bN = f
	bO = U
	bP = ai
	goto h
a7:
	bm = c
	goto a8
an:
	cD = -1
	cE = base.B2i32(aj == 0)
	if aj == 0 {
		bG = cD
		bH = bn
		bI = c
		bJ = bo
		bK = cE
		bL = bp
		bM = bq
		bN = f
		bO = aj
		bP = br
		goto h
	}
	cF = cD
	cG = cE
	goto ao
ap:
	cH = G
	goto aq
ar:
	cI = d8
	goto as
at:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 6) != 0 {
		goto a9
	}
	aG = ak
ba:
	ed = m.G1
	cJ = 0
	if base.B2i32(ed == cJ)&base.B2i32(aG <= cJ) != 0 {
		al = aG
		goto aw
	}
	bs = aG
	goto au
a9:
	m.StepsLeft = b - 1
	eb = Fn6867(m, E, c)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = K
		k = L
		l = c
		n = ak
		o = G
		p = E
		q = aF
		r = f
		s = N
		t = O
		u = 6
		goto a
	}
	aG = eb
	goto ba
av:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = K
	ap = L
	aq = c
	a2 = bs
	a3 = G
	bQ = E
	ar = 1
	as = ef
	a4 = N
	a5 = O
	goto i
ax:
	cK = 0
	if al != 0 {
		aT = K
		aU = L
		aV = c
		aW = al
		aX = G
		ao = E
		aY = cK
		aZ = f
		a0 = N
		a1 = O
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = K
	aU = L
	aV = cL
	aW = al
	aX = G
	ao = E
	aY = cK
	aZ = f | cL
	a0 = N
	a1 = O
	goto c
ay:
	ei = *(*int32)(unsafe.Add(a, _consts[7]))
	an = ei
	goto az
aA:
	bu = 0
	ek = m.G1
	if ek == 2 {
		goto bb
	}
	w = am
	cO = bu
bc:
	er = m.G1
	if er == 2 {
		goto bd
	}
	cP = bu
be:
	ey = m.G1
	if ey == 0 {
		goto bf
	}
	aO = cO
	cQ = bu
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	bw = aO
bi:
	eB = m.G1
	cR = 0
	if base.B2i32(eB == cR)|base.B2i32(cP == cR) != 0 {
		goto bj
	}
	cS = bw
bk:
	aP = cS
d:
	eE = m.G1
	if eE == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eO = m.G1
	if eO == 1 {
		j = bt
		k = aH
		l = an
		n = am
		o = aI
		p = aJ
		q = aK
		r = aL
		s = aM
		t = aN
		u = 7
		goto a
	}
	aR = aQ
	goto aB
bb:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(cN)))
	eq = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	w = ep
	cO = eq
	goto bc
bm:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = w
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bw
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	aQ = 0
	goto b
bd:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cP = ex
	goto be
bf:
	if w == 2 {
		goto bn
	}
	if w&1 != 0 {
		goto bo
	}
	aO = 16849216
	cQ = base.B2i32(w&254 == 14)
	goto bg
bn:
	aQ = 16850255
	goto b
bo:
	aQ = 16829761
	goto b
bh:
	if cQ != 0 {
		aP = aO
		goto d
	}
	if w == 0 {
		goto k
	}
	if w&2 != 0 {
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if eA&31 == 20 {
		aP = aO
		goto d
	}
k:
	if w == 6 {
		goto bp
	}
	bv = 16872869
bq:
	switch w {
	case 0, 6:
		aP = bv
		goto d
	default:
	}
	bw = bv
	goto bi
bp:
	bv = 16866700
	goto bq
bj:
	m.StepsLeft = b - 1
	eC = Fn8440(m, w)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bm
	}
	cS = eC
	goto bk
bl:
	aQ = aP
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16968014, e)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = aR
		k = aH
		l = an
		n = am
		o = aI
		p = aJ
		q = aK
		r = aL
		s = aM
		t = aN
		u = 8
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	eU = *(*int32)(unsafe.Add(a, _consts[17]))
	aS = eU
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3993(m, aS, 16790224, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		j = aS
		k = bx
		l = by
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = bF
		u = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cV = bM
	goto aO
aP:
	cW = aV
	goto aQ
aR:
	e1 = *(*int32)(unsafe.Add(a, _consts[83]))
	a6 = e1
	goto aS
aT:
	m.StepsLeft = b - 1
	e3 = Fn6068(m, a6)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = V
		k = ap
		l = aq
		n = a2
		o = a3
		p = a6
		q = ar
		r = as
		s = a4
		t = a5
		u = 10
		goto a
	}
	a7 = e3
	goto aU
aV:
	cX = 6
	if as != 0 {
		goto br
	}
	a8 = 0
bs:
	if V == ar {
		goto bt
	}
	cY = a8
bu:
	if V != 0 {
		goto bv
	}
	cZ = a8
bw:
	bR = cZ
	c0 = a8
	goto aW
br:
	a8 = cX
	goto bs
bt:
	cY = cX
	goto bu
bv:
	cZ = cY
	goto bw
aX:
	m.StepsLeft = b - 1
	Fn6816(m, a7, ap, aq, bR)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		j = bR
		k = ap
		l = aq
		n = a7
		o = a3
		p = c0
		q = ar
		r = as
		s = a4
		t = a5
		u = 11
		goto a
	}
	goto aY
aZ:
	m.G0 = e + 16
	m.StepsLeft = b
	return a7
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dt, du, dv, dw, dx, y, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, c, d, F, bJ, ae, bK, af, ag, ah, aY, dI, dJ, dK, dL, dM int32
	var dN, dO, f, dP, bL, bM, ai, W, dQ, bN, dR, dS, e, dT, dU, bO int32
	var dV, z, dW, bP, bQ, bR, aZ, a0, g, dX, dY, bS, dZ, bT, bU, bV int32
	var bW, X, d0, bX, aj, L, Y, d1, a1, d2, d3, d4, d5, d6, N, d7 int32
	var d8, d9, ea, eb, ec, a2, ak, al, am, bY, bZ, ed, ee, ef, eg, eh int32
	var ei, ej, a3, ek, el, a4, b0, em, en, eo, an, ao, a5, ep, b1, b2 int32
	var eq, er, I, es, et, b3, ap, aq, a6, eu, b4, b5, b6, ev, b7, b8 int32
	var b9, ca, ew, cb, ex, ey, cc, cd, ce, cf, ez, eA, eB, eC, eD, eE int32
	var O, eF, eG, eH, cg, eI, u, eJ, eK, ch, eL, eM, eN, ar, eO, ci int32
	var eP, a7, a8, eQ, eR, as, eS, cj, at, a9, w, v, eT, eU, eV, x int32
	var eW, ck, P, eX, cl, au, av, A, eY, ba, eZ, e0, e1, e2, e3, Q int32
	var e4, e5, e6, e7, e8, e9, bb, aw, ax, ay, cm, cn, fa, fb, fc, fd int32
	var fe, ff, fg, bc, fh, fi, bd, co, fj, fk, fl, az, aA, be, fm, cp int32
	var cq, fn, fo, J, fp, fq, cr, aB, aC, bf, fr, cs, ct, cu, fs, cv int32
	var cw, cx, cy, ft, cz, fu, fv, cA, cB, cC, cD, fw, fx, fy, fz, fA int32
	var fB, R, fC, fD, fE, cE, fF, t, fG, aD, fH, bg, bh, fI, fJ, bi int32
	var fK, G, fL, fM, fN, fO, fP, fQ, fR, h, fS, fT, fU, fV, fW, bj int32
	var fX, cF, bk, B, fY, cG, fZ, bl, cH, bm, f0, cI, f1, f2, f3, f4 int32
	var f5, cJ, f6, f7, Z, cK, f8, f9, ga, gb, gc, gd, ge, bn, gf, aE int32
	var gg, cL, cM, cN, cO, cP, bo, aF, gh, cQ, gi, gj, bp, gk, aG, cR int32
	var gl, gm, cS, gn, cT, gp, cU, cV, cW, gq, gr, gs, gt, gu, gv, cX int32
	var gw, gx, gy, aH, gz, aa, gA, gB, aI, gC, cY, gD, gE, gF, gG, gH int32
	var bq, gI, gJ, gK, S, ab, cZ, gL, gM, gN, gO, gP, gQ, gR, aJ, gS int32
	var c0, gT, aK, c1, gU, c2, gV, gW, br, gX, C, gY, aL, gZ, g0, g1 int32
	var g2, c3, g3, bs, g4, T, g5, g6, g7, c4, g8, bt, bu, bv, g9, ha int32
	var hb, hc, hd, he, bw, hf, hg, hh, aM, hi, aN, hj, c5, hk, hl, hm int32
	var hn, ho, c6, hp, hq, ac, c7, hr, hs, ht, hu, hv, hw, hx, bx, hy int32
	var aO, hz, c8, c9, da, db, dc, by, aP, hA, dd, hB, hC, bz, hD, aQ int32
	var de, hE, hF, df, hG, dg, hH, dh, di, dj, hI, hJ, hK, hL, hM, hN int32
	var dk, hO, hP, hQ, aR, hR, bA, hS, aS, bB, hT, hU, aT, hV, dl, hW int32
	var hX, hY, hZ, h0, bC, h1, h2, h3, U, ad, dm, h4, h5, h6, h7, h8 int32
	var h9, ia, aU, ib, dn, ic, aV, do, id, dp, ie, ig, bD, ih, D, ii int32
	var aW, ij, ik, il, im, dq, in, bE, io, V, ip, iq, ir, dr, is, bF int32
	var bG, bH, it, iu, iv, iw, ix, iy, bI, iz, iA, iB, aX, iC, ds, K int32
	var iD, i, j, k, l, n, o, p, q, r, s, iE, iF, iG, iH, iI int32
	var iJ, E, iK, iL, iM int32
	H = 0
	dt = m.G1
	if dt == 2 {
		goto A
	}
	c = l0
	d = l1
	F = l2
	bJ = H
	ae = H
	bK = H
	af = H
	ag = H
	ah = H
	aY = H
B:
	dI = m.G1
	if dI == 2 {
		goto C
	}
	f = H
D:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	ai = bJ
	W = bK
F:
	dQ = m.G1
	bN = 0
	if base.B2i32(dQ == bN)|base.B2i32(f == bN) != 0 {
		goto G
	}
	e = aY
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	z = ai
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	aZ = ae
	a0 = af
	g = ag
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	aj = aZ
	L = a0
	Y = ah
N:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	u = aj
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
R:
	eK = m.G1
	ch = 0
	if g&base.B2i32(eK == ch) == ch {
		goto S
	}
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	ar = z
V:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	a8 = ar
X:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	as = a8
j:
	eS = m.G1
	if eS != 0 {
		goto aa
	}
	cj = u
ab:
	at = cj
	a9 = u
	w = L
	v = Y
ac:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	x = at
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	au = c
	av = F
	A = a9
ag:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	t = au
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	aD = av
ak:
	fH = m.G1
	if fH == 0 {
		goto al
	}
	bh = aD
am:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	bi = bh
q:
	fK = m.G1
	if fK == 0 {
		goto ap
	}
	G = bi
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
as:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
c:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
	h = t
av:
	fS = m.G1
	if fS == 0 {
		goto aw
	}
ax:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
	bj = d
az:
	fX = m.G1
	if fX == 0 {
		goto aA
	}
	bk = bj
	B = x
aB:
	fY = m.G1
	if fY == 0 {
		goto aC
	}
	bm = bk
aD:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
	aa = bm
aF:
	gA = m.G1
	if gA == 0 {
		goto aG
	}
	aI = h
aH:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
	aN = aI
aJ:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	bA = aN
aL:
	hS = m.G1
	if hS == 0 {
		K = bA
		goto b
	}
	aS = bA
	bB = aa
r:
	hT = m.G1
	if hT == 0 {
		goto aM
	}
	aT = aS
aN:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 14) != 0 {
		goto aO
	}
	ds = aT
aP:
	K = ds
b:
	iD = m.G1
	if iD == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 40
	dx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dG = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dy
	d = dH
	F = dz
	bJ = dA
	ae = dB
	bK = dC
	af = dD
	ag = dE
	ah = dF
	aY = dG
	goto B
a:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = s
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 40
	m.StepsLeft = b
	return 0
C:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	f = dO
	goto D
E:
	bL = m.G0
	bM = bL - 16
	m.G0 = bM
	ai = bL
	W = bM
	goto F
G:
	m.StepsLeft = b - 1
	dR = Fn5950(m, 21, d)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		i = c
		j = d
		k = F
		l = ai
		n = ae
		o = af
		p = ag
		q = ah
		r = aY
		s = 0
		goto a
	}
	e = dR
	goto H
I:
	m.StepsLeft = b - 1
	dU = Fn6875(m, c, e)
	a = m.M
	b = m.StepsLeft
	bO = 1
	dV = m.G1
	if dV == bO {
		i = c
		j = d
		k = F
		l = ai
		n = ae
		o = af
		p = ag
		q = ah
		r = e
		s = bO
		goto a
	}
	z = dU
	goto J
K:
	bP = 0
	bQ = base.B2i32(z&3 != bP)
	bR = base.B2i32(z == bP)
	aZ = bQ
	a0 = bR
	g = bQ | bR
	goto L
M:
	if g != 0 {
		goto aR
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	switch dY&31 - 4 {
	case 0:
		goto aS
	default:
	case 11:
		goto aT
	}
aR:
	bV = c & 3
	if c == 0 {
		goto s
	}
	if bV != 0 {
		goto s
	}
	X = c + 4
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(X)))
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bX
	aj = d0
	L = bX
	Y = bV
	goto N
aT:
	at = z
	a9 = aZ
	w = a0
	v = c & 3
	goto ac
aS:
	bS = 1
	if d&bS != 0 {
		goto aU
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bT = base.B2i32(dZ&32 == 0)
aV:
	if bT != 0 {
		goto aW
	}
	bU = c
aX:
	K = bU
	goto b
aU:
	bT = int32(uint32(d) >> 31)
	goto aV
aW:
	bU = bS
	goto aX
s:
	switch c {
	case 0:
		X = 18725124
		goto d
	default:
	case 2:
		goto aY
	case 6:
		goto aZ
	}
	if c&1 != 0 {
		goto a0
	}
	bW = 18726620
a1:
	X = bW
	goto d
aZ:
	X = 18725120
	goto d
aY:
	X = 18725116
	goto d
a0:
	bW = 18725052
	goto a1
O:
	a1 = 0
	d2 = m.G1
	if d2 == 2 {
		goto a2
	}
	a2 = L
	ak = aj
	al = 15
	am = 20
	bY = a1
	bZ = a1
a3:
	ed = m.G1
	if ed == 2 {
		goto a4
	}
	a3 = a1
a5:
	ek = m.G1
	if ek == 0 {
		goto a6
	}
	an = a2
	ao = bY
	a5 = bZ
a7:
	ep = m.G1
	b1 = 0
	if base.B2i32(ep == b1)|base.B2i32(a3 == b1) != 0 {
		goto a8
	}
	I = an
a9:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto ba
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if I&3 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap&31 != 26 {
		goto k
	}
	if ap&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap & -131078
	b5 = ap
	b6 = b3
bb:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	b7 = b5
	b8 = b6
	b9 = base.B2i32(ev&64 == 0)
bc:
	if b9 != 0 {
		goto bd
	}
	ca = 1
be:
	if ca != 0 {
		goto bf
	}
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eI = m.G1
	if eI == 1 {
		i = c
		j = d
		k = F
		l = z
		n = aj
		o = L
		p = g
		q = Y
		r = e
		s = 2
		goto a
	}
	u = cg
	goto P
a2:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a2 = d7
	ak = ec
	al = d8
	am = d9
	bY = ea
	bZ = eb
	goto a3
u:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = cf
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = a5
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	cg = 0
	goto t
a4:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	a3 = ej
	goto a5
a6:
	el = m.G0
	a4 = el - 16
	m.G0 = a4
	b0 = 12
	em = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	en = *(*int32)(unsafe.Add(a, uint32(em+b0)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+328)))
	an = eo
	ao = a4
	a5 = a4 + b0
	goto a7
a8:
	b2 = 1
	m.StepsLeft = b - 1
	eq = Fn4460(m, an, ak, al, b2, am, a5)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == b2 {
		cc = an
		cd = al
		ce = am
		cf = 0
		goto u
	}
	I = eq
	goto a9
ba:
	b7 = al
	b8 = am
	b9 = ak
	goto bc
k:
	aq = int32(uint32(b3-12) >> 2)
	a6 = 127
	eu = base.B2i32(uint32(aq) < uint32(a6))
	if uint32(aq) < uint32(a6) {
		goto bi
	}
	b4 = a6
bj:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = b4<<19 | 1610612736
	b5 = eu
	b6 = aq
	goto bb
bi:
	b4 = aq
	goto bj
bd:
	ca = es
	goto be
bf:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(a3 == 1) != 0 {
		goto bk
	}
bl:
	goto bg
bk:
	m.StepsLeft = b - 1
	Fn4461(m, I)
	a = m.M
	b = m.StepsLeft
	cb = 1
	ex = m.G1
	if ex == cb {
		cc = I
		cd = b7
		ce = b8
		cf = cb
		goto u
	}
	goto bl
bh:
	m.G0 = ao + 16
	cg = I
	goto t
Q:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = z
	goto R
S:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 3) != 0 {
		goto bm
	}
bn:
	goto T
bm:
	m.StepsLeft = b - 1
	Fn4467(m, u, z)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		i = c
		j = d
		k = F
		l = z
		n = u
		o = L
		p = g
		q = Y
		r = e
		s = 3
		goto a
	}
	goto bn
U:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = 3
	ar = base.B2i32(u == 0)
	goto V
W:
	if ar != 0 {
		as = ar
		goto j
	}
	ci = u & 3
	if ci != 0 {
		as = ci
		goto j
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	a7 = eP & 8
	if a7 != 0 {
		as = a7
		goto j
	}
	a8 = a7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8431(m, u)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = c
		j = d
		k = F
		l = a8
		n = u
		o = L
		p = g
		q = Y
		r = e
		s = 4
		goto a
	}
	goto Z
aa:
	cj = as
	goto ab
ad:
	m.StepsLeft = b - 1
	eU = m.T0[F].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = c
		j = d
		k = F
		l = at
		n = a9
		o = w
		p = g
		q = v
		r = e
		s = 5
		goto a
	}
	x = eU
	goto ae
af:
	if c == 0 {
		goto v
	}
	if v != 0 {
		goto v
	}
	P = c + 4
e:
	eX = *(*int32)(unsafe.Add(a, uint32(P)))
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cl
	au = eX
	av = cl
	A = P
	goto ag
v:
	switch c {
	case 0:
		P = 18725124
		goto e
	default:
	case 2:
		goto bo
	case 6:
		goto bp
	}
	if c&1 != 0 {
		goto bq
	}
	ck = 18726620
br:
	P = ck
	goto e
bp:
	P = 18725120
	goto e
bo:
	P = 18725116
	goto e
bq:
	ck = 18725052
	goto br
ah:
	ba = 0
	eZ = m.G1
	if eZ == 2 {
		goto bs
	}
	bb = av
	aw = au
	ax = 15
	ay = 20
	cm = ba
	cn = ba
bt:
	fa = m.G1
	if fa == 2 {
		goto bu
	}
	bc = ba
bv:
	fh = m.G1
	if fh == 0 {
		goto bw
	}
	az = bb
	aA = cm
	be = cn
bx:
	fm = m.G1
	cp = 0
	if base.B2i32(fm == cp)|base.B2i32(bc == cp) != 0 {
		goto by
	}
	J = az
bz:
	fp = m.G1
	fq = m.G1
	if fq != 0 {
		goto bA
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if J&3 != 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if aB&31 != 26 {
		goto l
	}
	if aB&127002 == 53274 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB & -131078
	ct = aB
	cu = cr
bB:
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	cv = ct
	cw = cu
	cx = base.B2i32(fs&64 == 0)
bC:
	if cx != 0 {
		goto bD
	}
	cy = 1
bE:
	if cy != 0 {
		goto bF
	}
bG:
	fv = m.G1
	if fv == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fF = m.G1
	if fF == 1 {
		i = au
		j = d
		k = av
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 6
		goto a
	}
	t = cE
	goto ai
bs:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bb = e4
	aw = e9
	ax = e5
	ay = e6
	cm = e7
	cn = e8
	goto bt
x:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cD
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cA
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = be
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	cE = 0
	goto w
bu:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bc = fg
	goto bv
bw:
	fi = m.G0
	bd = fi - 16
	m.G0 = bd
	co = 12
	fj = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+co)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+328)))
	az = fl
	aA = bd
	be = bd + co
	goto bx
by:
	cq = 1
	m.StepsLeft = b - 1
	fn = Fn4460(m, az, aw, ax, cq, ay, be)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cq {
		cA = az
		cB = ax
		cC = ay
		cD = 0
		goto x
	}
	J = fn
	goto bz
bA:
	cv = ax
	cw = ay
	cx = aw
	goto bC
l:
	aC = int32(uint32(cr-12) >> 2)
	bf = 127
	fr = base.B2i32(uint32(aC) < uint32(bf))
	if uint32(aC) < uint32(bf) {
		goto bI
	}
	cs = bf
bJ:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cs<<19 | 1610612736
	ct = fr
	cu = aC
	goto bB
bI:
	cs = aC
	goto bJ
bD:
	cy = fp
	goto bE
bF:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bc == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn4461(m, J)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fu = m.G1
	if fu == cz {
		cA = J
		cB = cv
		cC = cw
		cD = cz
		goto x
	}
	goto bL
bH:
	m.G0 = aA + 16
	cE = J
	goto w
aj:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = x
	aD = base.B2i32(x == 0)
	goto ak
al:
	if aD != 0 {
		bi = aD
		goto q
	}
	bg = x & 3
	if bg != 0 {
		bi = bg
		goto q
	}
	bh = bg
	goto am
an:
	m.StepsLeft = b - 1
	Fn4467(m, t, x)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = t
		j = d
		k = bh
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 7
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 3
	G = base.B2i32(t == 0)
	goto aq
ar:
	if G != 0 {
		goto c
	}
	if t&3 != 0 {
		goto c
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if fM&8 != 0 {
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn8431(m, t)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = t
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 8
		goto a
	}
	goto c
au:
	m.StepsLeft = b - 1
	fQ = Fn6879(m, t, e)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = t
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 9
		goto a
	}
	h = fQ
	goto av
aw:
	if h == 0 {
		K = h
		goto b
	}
	if h&3 != 0 {
		K = h
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if fT&31 != 15 {
		K = h
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	fV = Fn5954(m, d, 3)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		i = h
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 10
		goto a
	}
	bj = fV
	goto az
aA:
	if 0 <= bj {
		K = h
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bk = base.B2i32(cF&1 == 0)
	B = cF
	goto aB
aC:
	if bk == 0 {
		goto bM
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	bl = fZ & 32
	if bl != 0 {
		aS = h
		bB = bl
		goto r
	}
	cH = bl
bN:
	bm = cH
	goto aD
bM:
	cG = base.B2i32(B < 0)
	if B < 0 {
		cH = cG
		goto bN
	}
	aS = h
	bB = cG
	goto r
aE:
	cI = 0
	f1 = m.G1
	if f1 == 2 {
		goto bO
	}
	Z = B
	cK = cI
bP:
	f8 = m.G1
	if f8 == 2 {
		goto bQ
	}
	bn = cI
bR:
	gf = m.G1
	if gf != 0 {
		goto bS
	}
	aE = base.B2i32(Z&1 == 0)
bT:
	gg = m.G1
	if gg == 0 {
		goto bU
	}
	bo = Z
	aF = aE
bV:
	gh = m.G1
	cQ = 0
	if base.B2i32(gh == cQ)|base.B2i32(bn == cQ) != 0 {
		goto bW
	}
	bp = bo
bX:
	gk = m.G1
	if gk == 0 {
		goto bY
	}
	aG = bp
	cR = aF
bZ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bn == 1) != 0 {
		goto b0
	}
	cT = aG
b1:
	gp = m.G1
	if gp == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gz = m.G1
	if gz == 1 {
		i = h
		j = bm
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 11
		goto a
	}
	aa = aH
	goto aF
bO:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	Z = f6
	cK = f7
	goto bP
y:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cW
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cU
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 8
	aH = 0
	goto f
bQ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bn = ge
	goto bR
bS:
	aE = cK
	goto bT
bU:
	if aE != 0 {
		aG = Z
		cR = aE
		goto bZ
	}
	cL = 0
	cM = Z >> 1
	cN = cL - cM
	cO = base.B2i32(cM == -1073741824)
	if cO != cL {
		bo = cO
		aF = cN
		goto bV
	}
	cP = 1
	aH = cN<<(uint(cP)%32) | cP
	goto f
bW:
	m.StepsLeft = b - 1
	gi = Fn3269(m, aF)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cU = bo
		cV = aF
		cW = 0
		goto y
	}
	bp = gi
	goto bX
bY:
	aH = bp
	goto f
b0:
	m.StepsLeft = b - 1
	gm = Fn3308(m, aG)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gn = m.G1
	if gn == cS {
		cU = aG
		cV = cR
		cW = cS
		goto y
	}
	cT = gm
	goto b1
b2:
	aH = cT
	goto f
aG:
	gB = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aI = gB
	goto aH
aI:
	cY = 0
	gD = m.G1
	if gD == 2 {
		goto b3
	}
	S = aa
	ab = aI
	cZ = cY
b4:
	gL = m.G1
	if gL == 2 {
		goto b5
	}
	aJ = cY
b6:
	gS = m.G1
	c0 = 1
	gT = m.G1
	if gT != 0 {
		goto b7
	}
	aK = base.B2i32(S&c0 == 0)
b8:
	if aK != 0 {
		goto b9
	}
	c1 = c0
ca:
	if c1 != 0 {
		goto cb
	}
	C = S
cc:
	gY = m.G1
	if gY != 0 {
		goto cd
	}
	aL = base.B2i32(C == 0)
ce:
	gZ = m.G1
	if gZ == 0 {
		goto cf
	}
cg:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aJ == 1) != 0 {
		goto ch
	}
	bs = C
ci:
	g4 = m.G1
	if g4 == 0 {
		goto cj
	}
	T = bs
m:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aJ == 2) != 0 {
		goto ck
	}
	c4 = T
cl:
	g8 = m.G1
	if g8 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hi = m.G1
	if hi == 1 {
		i = aI
		j = aa
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 12
		goto a
	}
	aN = aM
	goto aJ
b3:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bq)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	S = gI
	ab = gK
	cZ = gJ
	goto b4
n:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bv
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bu
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	aM = 0
	goto g
b5:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	aJ = gR
	goto b6
b7:
	aK = cZ
	goto b8
b9:
	c1 = gS
	goto ca
cb:
	gU = m.G1
	c2 = 0
	if base.B2i32(gU == c2)|base.B2i32(aJ == c2) != 0 {
		goto cn
	}
	br = S
co:
	gX = m.G1
	if gX == 0 {
		goto cp
	}
	C = br
	goto cc
cn:
	m.StepsLeft = b - 1
	gV = Fn5912(m, S, ab, 3697)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bt = S
		bu = aK
		bv = 0
		goto n
	}
	br = gV
	goto co
cp:
	aM = br
	goto g
cd:
	aL = aK
	goto ce
cf:
	if aL != 0 {
		T = C
		goto m
	}
	if C&2 != 0 {
		T = C
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if g0&31 != 10 {
		T = C
		goto m
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	g2 = Fn3321(m, C, ab)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	g3 = m.G1
	if g3 == c3 {
		bt = C
		bu = aL
		bv = c3
		goto n
	}
	bs = g2
	goto ci
cj:
	aM = bs
	goto g
ck:
	m.StepsLeft = b - 1
	g6 = Fn5943(m, T, ab)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		bt = T
		bu = aL
		bv = 2
		goto n
	}
	c4 = g6
	goto cl
cm:
	aM = c4
	goto g
aK:
	c5 = 0
	hk = m.G1
	if hk == 2 {
		goto cq
	}
	ac = aN
	c7 = c5
cr:
	hr = m.G1
	if hr == 2 {
		goto cs
	}
	bx = c5
ct:
	hy = m.G1
	if hy != 0 {
		goto cu
	}
	aO = base.B2i32(ac&1 == 0)
cv:
	hz = m.G1
	if hz == 0 {
		goto cw
	}
	by = ac
	aP = aO
cx:
	hA = m.G1
	dd = 0
	if base.B2i32(hA == dd)|base.B2i32(bx == dd) != 0 {
		goto cy
	}
	bz = by
cz:
	hD = m.G1
	if hD == 0 {
		goto cA
	}
	aQ = bz
	de = aP
cB:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(bx == 1) != 0 {
		goto cC
	}
	dg = aQ
cD:
	hH = m.G1
	if hH == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hR = m.G1
	if hR == 1 {
		i = aN
		j = aa
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 13
		goto a
	}
	bA = aR
	goto aL
cq:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(c6)))
	hq = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	ac = hp
	c7 = hq
	goto cr
z:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dj
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dh
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = di
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 8
	aR = 0
	goto h
cs:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bx = hx
	goto ct
cu:
	aO = c7
	goto cv
cw:
	if aO != 0 {
		aQ = ac
		de = aO
		goto cB
	}
	c8 = 0
	c9 = ac >> 1
	da = c8 - c9
	db = base.B2i32(c9 == -1073741824)
	if db != c8 {
		by = db
		aP = da
		goto cx
	}
	dc = 1
	aR = da<<(uint(dc)%32) | dc
	goto h
cy:
	m.StepsLeft = b - 1
	hB = Fn3269(m, aP)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		dh = by
		di = aP
		dj = 0
		goto z
	}
	bz = hB
	goto cz
cA:
	aR = bz
	goto h
cC:
	m.StepsLeft = b - 1
	hF = Fn3308(m, aQ)
	a = m.M
	b = m.StepsLeft
	df = 1
	hG = m.G1
	if hG == df {
		dh = aQ
		di = de
		dj = df
		goto z
	}
	dg = hF
	goto cD
cE:
	aR = dg
	goto h
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	aT = hU
	goto aN
aO:
	dl = 0
	hW = m.G1
	if hW == 2 {
		goto cF
	}
	U = B
	ad = aT
	dm = dl
cG:
	h4 = m.G1
	if h4 == 2 {
		goto cH
	}
	aU = dl
cI:
	ib = m.G1
	dn = 1
	ic = m.G1
	if ic != 0 {
		goto cJ
	}
	aV = base.B2i32(U&dn == 0)
cK:
	if aV != 0 {
		goto cL
	}
	do = dn
cM:
	if do != 0 {
		goto cN
	}
	D = U
cO:
	ii = m.G1
	if ii != 0 {
		goto cP
	}
	aW = base.B2i32(D == 0)
cQ:
	ij = m.G1
	if ij == 0 {
		goto cR
	}
cS:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aU == 1) != 0 {
		goto cT
	}
	bE = D
cU:
	io = m.G1
	if io == 0 {
		goto cV
	}
	V = bE
o:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aU == 2) != 0 {
		goto cW
	}
	dr = V
cX:
	is = m.G1
	if is == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iC = m.G1
	if iC == 1 {
		i = aT
		j = bB
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 14
		goto a
	}
	ds = aX
	goto aP
cF:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 12
	h0 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	U = h1
	ad = h3
	dm = h2
	goto cG
p:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = bH
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	aX = 0
	goto i
cH:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	aU = ia
	goto cI
cJ:
	aV = dm
	goto cK
cL:
	do = ib
	goto cM
cN:
	id = m.G1
	dp = 0
	if base.B2i32(id == dp)|base.B2i32(aU == dp) != 0 {
		goto cZ
	}
	bD = U
c0:
	ih = m.G1
	if ih == 0 {
		goto c1
	}
	D = bD
	goto cO
cZ:
	m.StepsLeft = b - 1
	ie = Fn5912(m, U, ad, 3697)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bF = U
		bG = aV
		bH = 0
		goto p
	}
	bD = ie
	goto c0
c1:
	aX = bD
	goto i
cP:
	aW = aV
	goto cQ
cR:
	if aW != 0 {
		V = D
		goto o
	}
	if D&2 != 0 {
		V = D
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(D)))
	if ik&31 != 10 {
		V = D
		goto o
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	im = Fn3321(m, D, ad)
	a = m.M
	b = m.StepsLeft
	dq = 1
	in = m.G1
	if in == dq {
		bF = D
		bG = aW
		bH = dq
		goto p
	}
	bE = im
	goto cU
cV:
	aX = bE
	goto i
cW:
	m.StepsLeft = b - 1
	iq = Fn5943(m, V, ad)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bF = V
		bG = aW
		bH = 2
		goto p
	}
	dr = iq
	goto cX
cY:
	aX = dr
	goto i
aQ:
	m.G0 = W + 16
	m.StepsLeft = b
	return K
}
func Fn7319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, dP, dQ, dR, dS, dT, B, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, C, g, c, ck, h, O, af, i, z, j, k, d5, d6, d7 int32
	var d8, d9, ea, eb, d, ec, aL, ed, cl, aM, aN, aO, ee, cm, ef, cn int32
	var eg, eh, ei, co, ag, ej, D, ek, K, el, em, E, en, eo, cp, cq int32
	var ep, eq, cr, bf, cs, er, es, et, aP, A, F, eu, ct, cu, aQ, aR int32
	var bg, ev, ah, cv, bh, bi, bj, ew, cw, ex, ey, cx, cy, ez, cz, cA int32
	var eA, bk, cB, cC, cD, G, P, Q, R, H, L, bl, cE, eB, aS, eC int32
	var eD, cF, eE, ai, aT, eF, cG, eG, eH, eI, cH, e, eJ, eK, aU, eL int32
	var cI, aj, aV, eM, cJ, bm, eN, cK, bn, cL, eO, eP, cM, eQ, bo, bp int32
	var eR, cN, eS, eT, eU, eV, eW, eX, eY, f, eZ, e0, e1, e2, e3, e4 int32
	var e5, bq, e6, cO, aW, e7, e8, cP, cQ, br, ak, cR, e9, cS, bs, cT int32
	var fa, cU, fb, fc, fd, cV, fe, ff, bt, fg, Z, fh, fi, cW, fj, cX int32
	var fk, cY, cZ, fl, fm, fn, fo, fp, c0, fq, fr, fs, ft, fu, bu, fv int32
	var c1, l, aa, fw, fx, fy, aX, fz, fA, bv, bw, fB, fC, al, fD, bx int32
	var by, bz, bA, bB, bC, bD, bE, fE, fF, fG, aY, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, fH, c2, fI, fJ, c3, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, fK, fL, aZ, fM, fN, fO, am, an, ao, ap, aq, ar, as, at int32
	var au, av, fP, fQ, fR, a0, S, aw, T, I, U, V, W, X, Y, fS int32
	var fT, a1, fU, bX, fV, fW, fX, fY, fZ, a2, f0, f1, f2, f3, bY, a3 int32
	var c4, c5, f4, f5, f6, f7, f8, f9, ga, c6, gb, gc, bZ, c7, b0, b1 int32
	var gd, c8, c9, ge, gf, da, gg, gh, gi, gj, gk, gl, gm, a4, gn, gp int32
	var gq, db, gr, b2, gs, ax, gt, gu, a5, gv, b3, gw, gx, gy, gz, gA int32
	var a6, gB, gC, gD, gE, b4, a7, dc, dd, gF, gG, gH, gI, gJ, gK, gL int32
	var de, gM, gN, b5, df, b6, b7, gO, dg, dh, gP, gQ, di, gR, gS, gT int32
	var gU, gV, gW, gX, a8, gY, gZ, g0, dj, g1, a9, g2, dk, dl, dm, ba int32
	var g3, g4, dn, b8, do, g5, g6, dp, bb, g7, bc, g8, g9, ha, hb, hc int32
	var ac, hd, he, hf, hg, hh, hi, b9, bd, ca, ay, cb, dq, hj, hk, hl int32
	var hm, hn, ho, hp, cc, hq, hr, ab, cd, be, ce, az, hs, dr, cf, ht int32
	var ds, dt, hu, hv, cg, hw, du, ch, ci, hx, hy, dv, hz, dw, hA, dx int32
	var dy, dz, dA, hB, hC, hD, hE, hF, hG, ad, hH, hI, hJ, dB, hK, dC int32
	var aA, aB, ae, aC, aD, aE, aF, aG, aH, aI, aJ, aK, hL, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, hM, hN, cj, hO, hP, hQ, n int32
	var o, p, q, r, s, t, u, v, w, x, y, hR, hS, hT, hU, hV int32
	var hW, J, hX, hY, hZ int32
	N = 0
	dP = m.G1
	if dP == 2 {
		goto s
	}
	C = l0
	g = l1
	c = l2
	ck = N
	h = N
	O = N
	af = N
	i = N
	z = N
	j = N
	k = N
t:
	d5 = m.G1
	if d5 == 2 {
		goto u
	}
	d = N
v:
	ec = m.G1
	if ec != 0 {
		goto w
	}
	aL = base.B2i32(c == 0)
x:
	ed = m.G1
	if ed == 0 {
		goto y
	}
	aN = aL
	aO = af
z:
	ee = m.G1
	if aO != 0 {
		goto A
	}
	cm = 1
B:
	if cm != 0 {
		goto C
	}
	ag = aN
D:
	ej = m.G1
	if ej != 0 {
		goto E
	}
	D = ag & 8192
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	K = ag
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	aP = C
	A = O
	F = z
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	aQ = aP
	aR = g
	bg = K
L:
	ev = m.G1
	if ev == 0 {
		goto M
	}
	bi = bg
	bj = D
N:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
P:
	ey = m.G1
	if ey == 0 {
		goto Q
	}
	cx = bi
	cy = bj
R:
	ez = m.G1
	if ez == 0 {
		goto S
	}
	cC = aQ
	cD = aR
	G = cy
	P = i
	Q = j
	R = k
T:
	H = cC
	L = cD
	bl = cx
	cE = h
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = m.G1
	if eB == 0 {
		goto V
	}
	ai = bl
	aT = cE
W:
	eF = m.G1
	if aT != 0 {
		goto X
	}
	cG = 1
Y:
	if cG != 0 {
		goto Z
	}
	e = ai
aa:
	eJ = m.G1
	if eJ == 0 {
		goto ab
	}
	aU = aT
ac:
	eL = m.G1
	if eL == 0 {
		goto ad
	}
	bp = aU
ae:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 3) != 0 {
		goto af
	}
	c1 = e
ag:
	l = c1
	aa = bp
b:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 4) != 0 {
		goto ah
	}
	aX = aa
ai:
	fz = m.G1
	if fz == 0 {
		goto aj
	}
	bw = aX
ak:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 5) != 0 {
		goto al
	}
am:
	al = bw
g:
	fD = m.G1
	if fD == 0 {
		goto an
	}
	bx = H
	by = L
	bz = l
	bA = al
	bB = G
	bC = P
	bD = Q
	bE = R
ao:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 6) != 0 {
		goto ap
	}
aq:
	fG = m.G1
	if fG == 0 {
		goto ar
	}
	aY = bx
	bF = by
	bG = bz
	bH = bA
	bI = A
	bJ = bB
	bK = bC
	bL = F
	bM = bD
	bN = bE
as:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(d == 7) != 0 {
		goto at
	}
au:
	fJ = m.G1
	if fJ == 0 {
		goto av
	}
	c3 = aY
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
	bW = bN
aw:
	fK = m.G1
	if fK == 0 {
		goto ax
	}
	aZ = c3
ay:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
aA:
	fO = m.G1
	if fO == 0 {
		goto aB
	}
	am = aZ
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	ar = bS
	as = bT
	at = bU
	au = bV
	av = bW
h:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
aD:
	fR = m.G1
	if fR == 0 {
		goto aE
	}
	a0 = am
	S = an
	aw = ao
	T = ap
	I = aq
	U = ar
	V = as
	W = at
	X = au
	Y = av
i:
	fS = m.G1
	if fS == 0 {
		goto aF
	}
	a1 = a0
aG:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
	b2 = a1
aI:
	gs = m.G1
	if gs != 0 {
		goto aJ
	}
	ax = base.B2i32(b2 == 0)
aK:
	gt = m.G1
	if gt == 0 {
		goto aL
	}
	a5 = aw
aM:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 11) != 0 {
		goto aN
	}
	a9 = ax
aO:
	g2 = m.G1
	if g2 == 0 {
		goto aP
	}
	dl = a9
aQ:
	dm = dl
	ba = a5
aR:
	g3 = m.G1
	if g3 == 0 {
		goto aS
	}
	bb = dm
aT:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(d == 12) != 0 {
		goto aU
	}
	dC = bb
aV:
	aA = dC
	aB = S
	ae = c
	aC = ba
	aD = T
	aE = d
	aF = I
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = Y
c:
	hL = m.G1
	if hL == 0 {
		goto aW
	}
	dD = aA
	dE = aB
	dF = ae
	dG = aC
	dH = aD
	dI = aE
	dJ = aF
	dK = aG
	dL = aH
	dM = aI
	dN = aJ
	dO = aK
aX:
	hM = m.G1
	if hM == 0 {
		goto aY
	}
	cj = dD
aZ:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(dI == 13) != 0 {
		goto a0
	}
a1:
	hQ = m.G1
	if hQ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 44
	dT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(B)))
	dV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(B)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = dU
	g = d4
	c = dV
	ck = dW
	h = dX
	O = dY
	af = dZ
	i = d0
	z = d1
	j = d2
	k = d3
	goto t
a:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = y
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = x
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 44
	m.StepsLeft = b
	return 0
u:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	d = eb
	goto v
w:
	aL = ck
	goto x
y:
	if aL != 0 {
		am = C
		an = g
		ao = aL
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	cl = c & 3
	if cl != 0 {
		am = C
		an = g
		ao = cl
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&2048 != 0 {
		am = C
		an = g
		ao = aM
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	aN = aM
	aO = base.B2i32(aM&16415 != 16389)
	goto z
A:
	cm = ee
	goto B
C:
	ef = m.G1
	cn = 0
	if base.B2i32(ef == cn)|base.B2i32(d == cn) != 0 {
		goto a3
	}
a4:
	eh = m.G1
	if eh != 0 {
		goto a5
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	co = ei
a6:
	ag = co
	goto D
a3:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		n = C
		o = g
		p = c
		q = aN
		r = h
		s = O
		t = aO
		u = i
		v = z
		w = j
		x = k
		y = 0
		goto a
	}
	goto a4
a5:
	co = aN
	goto a6
E:
	D = aO
	goto F
G:
	if D != 0 {
		c3 = C
		bO = g
		bP = ag
		bQ = h
		bR = O
		bS = D
		bT = i
		bU = z
		bV = j
		bW = k
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag | 8192
	K = base.B2i32(2 <= uint32(C))
	goto H
I:
	if K != 0 {
		aY = C
		bF = g
		bG = K
		bH = h
		bI = O
		bJ = D
		bK = i
		bL = z
		bM = j
		bN = k
		goto as
	}
	em = base.B2i32(C != 1)
	if C != 1 {
		aA = em
		aB = g
		ae = c
		aC = K
		aD = h
		aE = d
		aF = O
		aG = D
		aH = i
		aI = z
		aJ = j
		aK = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	en = base.B2i32(E == 2)
	if E == 2 {
		aA = en
		aB = g
		ae = c
		aC = K
		aD = h
		aE = d
		aF = E
		aG = D
		aH = i
		aI = z
		aJ = j
		aK = k
		goto c
	}
	eo = base.B2i32(E == 0)
	if E == 0 {
		a0 = eo
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	cp = E & 3
	if cp != 0 {
		a0 = cp
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	ep = base.B2i32(cq&31 != 7)
	if cq&31 != 7 {
		a0 = ep
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	eq = m.G0
	cr = 16
	bf = eq - cr
	m.G0 = bf
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cs
	er = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	m.StepsLeft = b - 1
	es = Fn8588(m, er)
	a = m.M
	b = m.StepsLeft
	m.G0 = bf + cr
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = base.B2i32(et&31 != 12)
	A = E
	F = base.B2i32(es != 0)
	goto J
K:
	if aP != 0 {
		bx = aP
		by = g
		bz = K
		bA = h
		bB = D
		bC = i
		bD = j
		bE = k
		goto ao
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cu = ct & -2
	aQ = ct
	aR = cu
	bg = cu
	goto L
M:
	ah = bg
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = base.B2i32(ah == 18081180)
	if ah == 18081180 {
		cx = ah
		cy = cv
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if bh != 0 {
		ah = bh
		goto a7
	}
	bi = bh
	bj = cv
	goto N
O:
	m.StepsLeft = b - 1
	Fn4019(m, aR, 18081180)
	a = m.M
	b = m.StepsLeft
	cw = 1
	ex = m.G1
	if ex == cw {
		n = aQ
		o = aR
		p = c
		q = bi
		r = h
		s = A
		t = bj
		u = i
		v = F
		w = j
		x = k
		y = cw
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cz = 20
	cA = c + cz
	if aQ&1 == 0 {
		goto a8
	}
	bk = cA
a9:
	cB = 0
	cC = cB
	cD = cB
	G = A + 12
	P = bk
	Q = A + cz
	R = bk + 8
	goto T
a8:
	eA = *(*int32)(unsafe.Add(a, uint32(cA)))
	bk = eA
	goto a9
V:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if aS&8192 == 0 {
		goto ba
	}
	if uint32(int32(uint32(aS)>>15)&127) <= uint32(H) {
		aA = H
		aB = L
		ae = c
		aC = G
		aD = aS
		aE = d
		aF = A
		aG = G
		aH = P
		aI = F
		aJ = Q
		aK = R
		goto c
	}
	cF = G
bb:
	eE = *(*int32)(unsafe.Add(a, uint32(L+cF)))
	ai = eE
	aT = base.B2i32(F == 0)
	goto W
ba:
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if eC <= H {
		aA = H
		aB = L
		ae = c
		aC = bl
		aD = aS
		aE = d
		aF = A
		aG = G
		aH = P
		aI = F
		aJ = Q
		aK = R
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Q)))
	cF = eD
	goto bb
X:
	cG = eF
	goto Y
Z:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 2) != 0 {
		goto bc
	}
	cH = ai
bd:
	e = cH
	goto aa
bc:
	m.StepsLeft = b - 1
	eH = Fn8777(m, ai)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		n = H
		o = L
		p = c
		q = ai
		r = aT
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 2
		goto a
	}
	cH = eH
	goto bd
ab:
	eK = *(*int32)(unsafe.Add(a, uint32(R)))
	aU = base.B2i32(eK == 18081244)
	goto ac
ad:
	if aU != 0 {
		l = e
		aa = aU
		goto b
	}
	if e == 0 {
		goto m
	}
	if e&3 != 0 {
		goto m
	}
	aj = e + 4
d:
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aV == 0 {
		goto be
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if eM&8220 != 0 {
		goto bf
	}
	cK = aV
bg:
	bn = cK
bh:
	cL = *(*int32)(unsafe.Add(a, _consts[23]))
	eO = base.B2i32(bn != cL)
	if bn != cL {
		l = e
		aa = eO
		goto b
	}
	eP = base.B2i32(e == 0)
	if e == 0 {
		l = e
		aa = eP
		goto b
	}
	cM = e & 3
	if cM != 0 {
		l = e
		aa = cM
		goto b
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bo = eQ & 8
	if bo != 0 {
		l = e
		aa = bo
		goto b
	}
	bp = bo
	goto ae
m:
	switch e {
	case 0:
		aj = 18725124
		goto d
	default:
	case 2:
		goto bi
	case 6:
		goto bj
	}
	if e&1 != 0 {
		goto bk
	}
	cI = 18726620
bl:
	aj = cI
	goto d
bj:
	aj = 18725120
	goto d
bi:
	aj = 18725116
	goto d
bk:
	cI = 18725052
	goto bl
be:
	bn = 0
	goto bh
bf:
	cJ = aV
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(cJ+20)))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if eN&8220 != 0 {
		cJ = bm
		goto bm
	}
	cK = bm
	goto bg
af:
	cN = 0
	eS = m.G1
	if eS == 2 {
		goto bn
	}
	f = e
bo:
	eZ = m.G1
	if eZ == 2 {
		goto bp
	}
	bq = cN
bq:
	e6 = m.G1
	if e6 == 0 {
		goto br
	}
	aW = cN
bs:
	e7 = m.G1
	if e7 == 0 {
		goto bt
	}
bu:
	fd = m.G1
	cV = 0
	if base.B2i32(fd == cV)|base.B2i32(bq == cV) != 0 {
		goto bv
	}
	bt = f
bw:
	fg = m.G1
	if fg == 0 {
		goto bx
	}
	Z = bt
e:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bq == 1) != 0 {
		goto by
	}
	cX = Z
bz:
	fk = m.G1
	if fk == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fv = m.G1
	if fv == 1 {
		n = H
		o = L
		p = c
		q = e
		r = bp
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 3
		goto a
	}
	c1 = bu
	goto ag
bn:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	f = eY
	goto bo
n:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cZ
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	c0 = 4
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + c0
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = cY
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + c0
	bu = 0
	goto j
bp:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bq = e5
	goto bq
br:
	cO = 0
	aW = base.B2i32(f == cO) | base.B2i32(f&3 != cO)
	goto bs
bt:
	if aW == 0 {
		goto bB
	}
	cP = base.I32_rotl(f, int32(31))
	if int32(1)<<(uint(cP)%32)&43 != 0 {
		goto bC
	}
	cQ = 0
bD:
	if cQ != 0 {
		goto f
	}
	br = f&1 | 20
bE:
	if uint32(br) < 4 {
		goto k
	}
	if br == 26 {
		goto bF
	}
	if aW != 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs&31 != 26 {
		goto f
	}
	if bs&127002 == 53274 {
		goto f
	}
	if bs&131072 != 0 {
		goto bG
	}
	cT = 1610612736
bH:
	cU = cT
bI:
	if cU&67633151 != 0 {
		Z = f
		goto e
	}
k:
	fb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fc = *(*int32)(unsafe.Add(a, _consts[23]))
	if fb != fc {
		Z = f
		goto e
	}
	goto bu
bJ:
	if ak&131072 != 0 {
		Z = f
		goto e
	}
	goto k
f:
	fa = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cU = fa
	goto bI
bB:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	br = e8 & 31
	goto bE
bC:
	cQ = base.B2i32(uint32(cP) <= 5)
	goto bD
bF:
	if aW != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak&127007 == 53274 {
		goto bJ
	}
	if ak&31 != 26 {
		goto l
	}
	if ak&127002 == 53274 {
		goto l
	}
	if ak&131072 != 0 {
		goto bK
	}
	cR = 1610612736
bL:
	cS = cR
bM:
	if cS&67633151 == 0 {
		goto k
	}
	Z = f
	goto e
l:
	e9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cS = e9
	goto bM
bK:
	cR = 1879048193
	goto bL
bG:
	cT = 1879048193
	goto bH
bv:
	m.StepsLeft = b - 1
	fe = Fn7526(m, f)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		cY = f
		cZ = 0
		goto n
	}
	bt = fe
	goto bw
bx:
	bu = bt
	goto j
by:
	m.StepsLeft = b - 1
	fi = Fn7572(m, Z)
	a = m.M
	b = m.StepsLeft
	cW = 1
	fj = m.G1
	if fj == cW {
		cY = Z
		cZ = cW
		goto n
	}
	cX = fi
	goto bz
bA:
	bu = cX
	goto j
ah:
	m.StepsLeft = b - 1
	fx = Fn7500(m, P, l)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		n = H
		o = L
		p = c
		q = l
		r = aa
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 4
		goto a
	}
	aX = fx
	goto ai
aj:
	if aX != 0 {
		al = aX
		goto g
	}
	fA = base.B2i32(l == 0)
	if l == 0 {
		al = fA
		goto g
	}
	bv = l & 3
	if bv != 0 {
		al = bv
		goto g
	}
	bw = bv
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4467(m, c, l)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		n = H
		o = L
		p = c
		q = l
		r = bw
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 5
		goto a
	}
	goto am
an:
	H = H + 1
	L = L + 4
	bl = l
	cE = al
	goto U
ap:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		n = bx
		o = by
		p = c
		q = bz
		r = bA
		s = A
		t = bB
		u = bC
		v = F
		w = bD
		x = bE
		y = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	c2 = 1
	m.StepsLeft = b - 1
	Fn8601(m, aY, 0, c2)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == c2 {
		n = aY
		o = bF
		p = c
		q = bG
		r = bH
		s = bI
		t = bJ
		u = bK
		v = bL
		w = bM
		x = bN
		y = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fL = *(*int32)(unsafe.Add(a, _consts[18]))
	aZ = fL
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3993(m, aZ, 16796282, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		n = aZ
		o = bO
		p = c
		q = bP
		r = bQ
		s = bR
		t = bS
		u = bT
		v = bU
		w = bV
		x = bW
		y = 8
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		n = am
		o = an
		p = c
		q = ao
		r = ap
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = av
		y = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	fT = *(*int32)(unsafe.Add(a, _consts[85]))
	a1 = fT
	goto aG
aH:
	bX = 0
	fV = m.G1
	if fV == 2 {
		goto bN
	}
	bY = I
	a3 = a1
	c4 = bX
	c5 = bX
bO:
	f4 = m.G1
	if f4 == 2 {
		goto bP
	}
	c6 = bX
bQ:
	gb = m.G1
	if gb == 0 {
		goto bR
	}
	b0 = c4
	b1 = c5
bS:
	gd = m.G1
	c8 = 0
	if base.B2i32(gd == c8)|base.B2i32(c6 == c8) != 0 {
		goto bT
	}
	da = a3
bU:
	gg = m.G1
	if gg == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gr = m.G1
	if gr == 1 {
		n = a1
		o = S
		p = c
		q = aw
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 10
		goto a
	}
	b2 = db
	goto aI
bN:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 16
	fZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	bY = f0
	a3 = f1
	c4 = f3
	c5 = f2
	goto bO
bW:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = c9
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bY
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	db = 0
	goto o
bP:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	c6 = ga
	goto bQ
bR:
	gc = m.G0
	bZ = gc - 16
	m.G0 = bZ
	c7 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = c7
	b0 = c7
	b1 = bZ
	goto bS
bT:
	c9 = 0
	m.StepsLeft = b - 1
	ge = Fn8635(m, b0, bY, a3, c9)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bW
	}
	da = ge
	goto bU
bV:
	m.G0 = b1 + 16
	db = da
	goto o
aJ:
	ax = b2
	goto aK
aL:
	if ax != 0 {
		a5 = 3169
		goto aM
	}
	gu = *(*int32)(unsafe.Add(a, _consts[85]))
	dm = ax
	ba = gu
	goto aR
aN:
	b3 = 0
	gw = m.G1
	if gw == 2 {
		goto bX
	}
	b4 = I
	a7 = 3169
	dc = b3
	dd = b3
bY:
	gF = m.G1
	if gF == 2 {
		goto bZ
	}
	de = b3
b0:
	gM = m.G1
	if gM == 0 {
		goto b1
	}
	b6 = dc
	b7 = dd
b2:
	gO = m.G1
	dg = 0
	if base.B2i32(gO == dg)|base.B2i32(de == dg) != 0 {
		goto b3
	}
	di = a7
b4:
	gR = m.G1
	if gR == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g1 = m.G1
	if g1 == 1 {
		n = ax
		o = S
		p = c
		q = a5
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 11
		goto a
	}
	a9 = dj
	goto aO
bX:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 16
	gA = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(a6)))
	gC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	b4 = gB
	a7 = gC
	dc = gE
	dd = gD
	goto bY
b6:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = dh
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = b4
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b6
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	dj = 0
	goto p
bZ:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	de = gL
	goto b0
b1:
	gN = m.G0
	b5 = gN - 16
	m.G0 = b5
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = df
	b6 = df
	b7 = b5
	goto b2
b3:
	dh = 0
	m.StepsLeft = b - 1
	gP = Fn8635(m, b6, b4, a7, dh)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto b6
	}
	di = gP
	goto b4
b5:
	m.G0 = b7 + 16
	dj = di
	goto p
aP:
	dk = base.B2i32(a9 == 0)
	if a9 == 0 {
		dD = dk
		dE = S
		dF = c
		dG = a5
		dH = T
		dI = d
		dJ = I
		dK = U
		dL = V
		dM = W
		dN = X
		dO = Y
		goto aX
	}
	dl = dk
	goto aQ
aS:
	g4 = m.G0
	dn = 16
	b8 = g4 - dn
	m.G0 = b8
	do = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = do
	g5 = *(*int32)(unsafe.Add(a, uint32(do+8)))
	m.StepsLeft = b - 1
	g6 = Fn8588(m, g5)
	a = m.M
	b = m.StepsLeft
	m.G0 = b8 + dn
	if g6 != 0 {
		goto b7
	}
	dp = 4105
b8:
	bb = dp
	goto aT
b7:
	dp = 4104
	goto b8
aU:
	bc = 0
	g8 = m.G1
	if g8 == 2 {
		goto b9
	}
	b9 = I
	bd = ba
	ca = bc
	ay = bb
	cb = c
	dq = bc
ca:
	hj = m.G1
	if hj == 2 {
		goto cb
	}
	cc = bc
cc:
	hq = m.G1
	if hq == 0 {
		goto cd
	}
	be = b9
	ce = ca
	az = dq
ce:
	hs = m.G1
	if be != 0 {
		goto cf
	}
	dr = 1
cg:
	cf = 0
	ht = m.G1
	if base.B2i32(ht == cf)|base.B2i32(cc == cf) != 0 {
		goto ch
	}
	ds = cf
ci:
	if ds != 0 {
		goto cj
	}
	cg = ce
ck:
	hw = m.G1
	if hw == 0 {
		goto cl
	}
	ch = be
	ci = bd
cm:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(cc == 1) != 0 {
		goto cn
	}
	dw = ay
co:
	hA = m.G1
	if hA == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hK = m.G1
	if hK == 1 {
		n = bb
		o = S
		p = c
		q = ba
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 12
		goto a
	}
	dC = dB
	goto aV
b9:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 24
	hc = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(ac)))
	he = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	b9 = hd
	bd = he
	ca = hf
	ay = hg
	cb = hh
	dq = hi
	goto ca
r:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = dA
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dx
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = az
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 24
	dB = 0
	goto q
cb:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	cc = hp
	goto cc
cd:
	hr = m.G0
	ab = hr - 32
	m.G0 = ab
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ca
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = b9
	be = base.B2i32(ay == cd)
	ce = cd
	az = ab
	goto ce
cf:
	dr = hs
	goto cg
ch:
	ds = dr
	goto ci
cj:
	dt = 0
	m.StepsLeft = b - 1
	hu = Fn6413(m, ay, cb, dt, -1)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		dx = be
		dy = bd
		dz = ce
		dA = dt
		goto r
	}
	cg = hu
	goto ck
cl:
	du = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = du
	ch = az + 8
	ci = du
	goto cm
cn:
	m.StepsLeft = b - 1
	hy = Fn8784(m, 4743, ch, cg, ci)
	a = m.M
	b = m.StepsLeft
	dv = 1
	hz = m.G1
	if hz == dv {
		dx = ch
		dy = ci
		dz = cg
		dA = dv
		goto r
	}
	dw = hy
	goto co
cp:
	m.G0 = az + 32
	dB = dw
	goto q
aW:
	m.StepsLeft = b
	return ae
aY:
	hN = *(*int32)(unsafe.Add(a, _consts[17]))
	cj = hN
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3993(m, cj, 16881286, 0)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		n = cj
		o = dE
		p = dF
		q = dG
		r = dH
		s = dJ
		t = dK
		u = dL
		v = dM
		w = dN
		x = dO
		y = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7325(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, u, cl, cm, cn, co, cp, cq, cr, cs, d int32
	var e, bs, bt, y, bu, z, s, ct, cu, cv, cw, cx, cy, cz, f, cA int32
	var cB, bv, cC, at, A, c, cD, bw, cE, cF, aH, cG, B, cH, cI, bx int32
	var by, C, aI, D, cJ, S, bz, aJ, aK, aL, cK, bA, cL, cM, bB, bC int32
	var cN, H, cO, bD, au, cP, bE, bF, av, I, aM, T, aw, cQ, ax, aN int32
	var aO, cR, cS, cT, bG, cU, aP, cV, bH, bI, ay, E, g, cW, cX, bJ int32
	var bK, aQ, F, J, cY, U, bL, aR, aS, aT, cZ, c0, c1, bM, V, c2 int32
	var c3, aU, K, W, c4, c5, c6, bN, bO, t, aV, X, az, r, c7, aA int32
	var c8, bP, bQ, bR, bS, aW, bT, L, G, c9, Y, bU, aX, aY, aZ, da int32
	var db, dc, bV, Z, dd, de, bW, aB, df, dg, dh, bX, bY, N, a0, a1 int32
	var v, di, dj, bZ, b0, a2, O, aC, dk, aD, a3, a4, dl, dm, dn, b1 int32
	var do, b2, dp, b3, aa, aE, dq, dr, ds, b4, b5, b6, a5, a6, a7, a8 int32
	var a9, ba, dt, b7, ab, ac, ad, P, ae, af, ag, du, Q, ah, ai, aj int32
	var ak, al, am, dv, dw, dx, an, R, ao, ap, aq, ar, as, dy, dz, dA int32
	var bb, aF, bc, bd, be, bf, bg, bh, bi, dB, dC, dD, aG, bj, bk, bl int32
	var bm, bn, bo, bp, bq, dE, dF, dG, b8, br, b9, ca, cb, cc, cd, ce int32
	var cf, dH, dI, dJ, h, i, j, k, l, n, o, p, q, dK, dL, dM int32
	var dN, dO, dP, w, dQ, dR, dS int32
	x = 0
	cg = m.G1
	if cg == 2 {
		goto f
	}
	d = l0
	e = l1
	bs = x
	bt = x
	y = x
	bu = x
	z = x
	s = x
g:
	ct = m.G1
	if ct == 2 {
		goto h
	}
	f = x
i:
	cA = m.G1
	if cA == 0 {
		goto j
	}
	at = bs
	A = bt
	c = bu
k:
	cD = m.G1
	bw = 0
	if base.B2i32(cD == bw)|base.B2i32(f == bw) != 0 {
		goto l
	}
	aH = at
m:
	cG = m.G1
	if cG != 0 {
		goto n
	}
	B = base.B2i32(aH == 0)
o:
	cH = m.G1
	if cH == 0 {
		goto p
	}
	C = B
	aI = A
	D = y
q:
	cJ = m.G1
	if cJ == 0 {
		goto r
	}
	aK = aI
	aL = z
s:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	bB = aK
	bC = aL
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	av = C
	I = bB
	aM = D
	T = bC
	aw = s
y:
	cQ = m.G1
	if cQ == 0 {
		goto z
	}
	aO = aM
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	bG = aO
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	ay = av
	E = bG
	g = aw
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	aQ = e
	F = ay
	J = I
I:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	aS = aQ
	aT = T
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	bM = aS
	V = aT
O:
	c2 = m.G1
	if c2 == 0 {
		goto P
	}
	K = bM
	W = E
Q:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	t = K
	aV = F
	X = J
	az = W
	r = V
U:
	c7 = m.G1
	if c7 != 0 {
		goto V
	}
	aA = base.B2i32(uint32(X) <= uint32(aV))
W:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
	aW = d
	bT = aA
	L = X
	G = az
Y:
	c9 = m.G1
	if c9 == 0 {
		goto Z
	}
	aY = aW
	aZ = bT
aa:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
ac:
	dc = m.G1
	if dc == 0 {
		goto ad
	}
	bV = aY
	Z = aZ
ae:
	dd = m.G1
	if dd == 0 {
		goto af
	}
	aB = bV
ag:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	N = aB
	a0 = Z
	a1 = L
	v = G
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
	a2 = t
	O = a0
	aC = a1
am:
	dk = m.G1
	if dk == 0 {
		goto an
	}
	a4 = a2
ao:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
aq:
	dn = m.G1
	if dn == 0 {
		goto ar
	}
	b1 = a4
as:
	do = m.G1
	if do == 0 {
		goto at
	}
	aa = b1
	aE = aC
au:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
aw:
	ds = m.G1
	if ds == 0 {
		goto ax
	}
	b6 = N
ay:
	a5 = b6
	a6 = aa
	a7 = O
	a8 = aE
	a9 = v
	ba = r
e:
	dt = m.G1
	if dt != 0 {
		goto az
	}
	b7 = 2
aA:
	ab = a5
	ac = a6
	ad = a7
	P = b7
	ae = a9
	af = ba
	ag = g
b:
	du = m.G1
	if du == 0 {
		goto aB
	}
	Q = ab
	ah = ac
	ai = ad
	aj = P
	ak = ae
	al = af
	am = ag
c:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	dx = m.G1
	if dx == 0 {
		goto aE
	}
	an = Q
	R = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
d:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 10) != 0 {
		goto aF
	}
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	bb = an
	aF = R
	bc = ao
	bd = ap
	be = aq
	bf = c
	bg = f
	bh = ar
	bi = as
aI:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(bg == 11) != 0 {
		goto aJ
	}
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	aG = bb
	bj = aF
	bk = bc
	bl = bd
	bm = be
	bn = bf
	bo = bg
	bp = bh
	bq = bi
aM:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(bo == 12) != 0 {
		goto aN
	}
aO:
	dG = m.G1
	if dG == 0 {
		goto aP
	}
	b8 = aG
	br = bj
	b9 = bk
	ca = bl
	cb = bm
	cc = bn
	cd = bo
	ce = bp
	cf = bq
aQ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(cd == 13) != 0 {
		goto aR
	}
aS:
	dJ = m.G1
	if dJ == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 32
	ck = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	co = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = cl
	e = cs
	bs = cm
	bt = cn
	y = co
	bu = cp
	z = cq
	s = cr
	goto g
a:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = q
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = p
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 32
	m.StepsLeft = b
	return 0
h:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	f = cz
	goto i
j:
	cB = m.G0
	bv = cB - 16
	m.G0 = bv
	cC = *(*int32)(unsafe.Add(a, _consts[86]))
	at = cC
	A = 2
	c = bv
	goto k
l:
	m.StepsLeft = b - 1
	cE = Fn6075(m, e, at)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = d
		i = e
		j = at
		k = A
		l = y
		n = c
		o = z
		p = s
		q = 0
		goto a
	}
	aH = cE
	goto m
n:
	B = aH
	goto o
p:
	if B != 0 {
		ab = d
		ac = e
		ad = B
		P = A
		ae = y
		af = z
		ag = s
		goto b
	}
	if d == 0 {
		Q = d
		ah = e
		ai = B
		aj = A
		ak = y
		al = z
		am = s
		goto c
	}
	if d&3 != 0 {
		Q = d
		ah = e
		ai = B
		aj = A
		ak = y
		al = z
		am = s
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if cI&31 != 12 {
		Q = d
		ah = e
		ai = B
		aj = A
		ak = y
		al = z
		am = s
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+16)))
	by = bx & -2
	C = by
	aI = by
	D = bx
	goto q
r:
	S = aI
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(S == 18081180)
	if S == 18081180 {
		bB = S
		bC = bz
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if aJ != 0 {
		S = aJ
		goto aU
	}
	aK = aJ
	aL = bz
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, C, 18081180)
	a = m.M
	b = m.StepsLeft
	bA = 1
	cL = m.G1
	if cL == bA {
		h = d
		i = e
		j = C
		k = aK
		l = D
		n = c
		o = aL
		p = s
		q = bA
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	H = d + 20
	if D&1 != 0 {
		goto aV
	}
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = cO
aW:
	au = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	if e == 0 {
		an = d
		R = e
		ao = C
		ap = au
		aq = D
		ar = H
		as = s
		goto d
	}
	if e&3 != 0 {
		an = d
		R = e
		ao = C
		ap = au
		aq = D
		ar = H
		as = s
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if cP&31 != 12 {
		an = d
		R = e
		ao = C
		ap = au
		aq = D
		ar = H
		as = s
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bF = bE & -2
	av = bF
	I = au
	aM = bF
	T = H
	aw = bE
	goto y
aV:
	bD = H
	goto aW
z:
	ax = aM
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 18081180 {
		bG = ax
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if aN != 0 {
		ax = aN
		goto aX
	}
	aO = aN
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, av, 18081180)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		h = d
		i = e
		j = av
		k = I
		l = aO
		n = c
		o = T
		p = aw
		q = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aP = e + 20
	if aw&1 != 0 {
		goto aY
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	bH = cV
aZ:
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	ay = bI
	E = aP
	g = base.B2i32(uint32(bI) <= uint32(I))
	goto G
aY:
	bH = aP
	goto aZ
H:
	if g != 0 {
		t = e
		aV = ay
		X = I
		az = E
		r = T
		goto U
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX&31 != 12 {
		bb = d
		aF = e
		bc = ay
		bd = I
		be = E
		bf = c
		bg = f
		bh = T
		bi = g
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bK = bJ & -2
	aQ = bK
	F = bK
	J = bJ
	goto I
J:
	U = aQ
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = base.B2i32(U == 18081180)
	if U == 18081180 {
		bM = U
		V = bL
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aR != 0 {
		U = aR
		goto a0
	}
	aS = aR
	aT = bL
	goto K
L:
	m.StepsLeft = b - 1
	Fn4019(m, F, 18081180)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		h = d
		i = aS
		j = F
		k = J
		l = E
		n = c
		o = aT
		p = g
		q = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if J&1 == 0 {
		goto a1
	}
	aU = E
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	K = c + 8
	W = aU
	goto Q
a1:
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	aU = c3
	goto a2
R:
	m.StepsLeft = b - 1
	Fn7304(m, d, 4109, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		h = d
		i = K
		j = F
		k = J
		l = W
		n = c
		o = V
		p = g
		q = 4
		goto a
	}
	goto S
T:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = base.B2i32(bN != 6)
	if bN != 6 {
		a5 = bO
		a6 = K
		a7 = F
		a8 = J
		a9 = W
		ba = V
		goto e
	}
	ab = bO
	ac = K
	ad = F
	P = -1
	ae = W
	af = V
	ag = g
	goto b
V:
	aA = aV
	goto W
X:
	if aA != 0 {
		N = d
		a0 = aA
		a1 = X
		v = az
		goto ak
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = base.B2i32(bP&31 != 12)
	if bP&31 != 12 {
		aG = d
		bj = t
		bk = bQ
		bl = X
		bm = az
		bn = c
		bo = f
		bp = r
		bq = g
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bS = bR & -2
	aW = bS
	bT = bQ
	L = bR
	G = bS
	goto Y
Z:
	Y = aW
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = base.B2i32(Y == 18081180)
	if Y == 18081180 {
		bV = Y
		Z = bU
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aX != 0 {
		Y = aX
		goto a3
	}
	aY = aX
	aZ = bU
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4019(m, G, 18081180)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = aY
		i = t
		j = aZ
		k = L
		l = G
		n = c
		o = r
		p = g
		q = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if L&1 != 0 {
		goto a4
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = de
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	aB = c + 8
	goto ag
a4:
	bW = r
	goto a5
ah:
	m.StepsLeft = b - 1
	Fn7304(m, t, 4109, aB)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		h = aB
		i = t
		j = Z
		k = L
		l = G
		n = c
		o = r
		p = g
		q = 6
		goto a
	}
	goto ai
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = base.B2i32(bX != 6)
	if bX != 6 {
		a5 = bY
		a6 = t
		a7 = Z
		a8 = L
		a9 = G
		ba = r
		goto e
	}
	ab = bY
	ac = t
	ad = Z
	P = 3
	ae = G
	af = r
	ag = g
	goto b
al:
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	if dj&31 != 12 {
		b8 = N
		br = t
		b9 = a0
		ca = a1
		cb = v
		cc = c
		cd = f
		ce = r
		cf = g
		goto aQ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t+16)))
	b0 = bZ & -2
	a2 = b0
	O = bZ
	aC = b0
	goto am
an:
	aD = a2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 18081180 {
		b1 = aD
		goto as
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aD+52)))
	if a3 != 0 {
		aD = a3
		goto a6
	}
	a4 = a3
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4019(m, aC, 18081180)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		h = N
		i = a4
		j = O
		k = aC
		l = v
		n = c
		o = r
		p = g
		q = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	b2 = 1
	if O&b2 != 0 {
		goto a7
	}
	dp = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = dp
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	aa = c + 8
	aE = b2
	goto au
a7:
	b3 = v
	goto a8
av:
	m.StepsLeft = b - 1
	Fn7304(m, N, 4109, aa)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = N
		i = aa
		j = O
		k = aE
		l = v
		n = c
		o = r
		p = g
		q = 8
		goto a
	}
	goto aw
ax:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = base.B2i32(b4 == 6)
	if b4 == 6 {
		ab = b5
		ac = aa
		ad = O
		P = aE
		ae = v
		af = r
		ag = g
		goto b
	}
	b6 = b5
	goto ay
az:
	b7 = a8
	goto aA
aB:
	m.G0 = c + 16
	m.StepsLeft = b
	return P
aC:
	m.StepsLeft = b - 1
	Fn4020(m, Q, 16796388)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		h = Q
		i = ah
		j = ai
		k = aj
		l = ak
		n = c
		o = al
		p = am
		q = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn4020(m, R, 16796388)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = an
		i = R
		j = ao
		k = ap
		l = aq
		n = c
		o = ar
		p = as
		q = 10
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn4020(m, aF, 16796388)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		h = bb
		i = aF
		j = bc
		k = bd
		l = be
		n = bf
		o = bh
		p = bi
		q = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn4020(m, aG, 16796388)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		h = aG
		i = bj
		j = bk
		k = bl
		l = bm
		n = bn
		o = bp
		p = bq
		q = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn4020(m, br, 16796388)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = b8
		i = br
		j = b9
		k = ca
		l = cb
		n = cc
		o = ce
		p = cf
		q = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7367(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ds, dt, du, dv, dw, y, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, i, j, b0, P, Q, b1, R, k, f, g, h, dI, dJ, dK int32
	var dL, dM, dN, dO, l, dP, dQ, a6, dR, aF, E, dS, b2, dT, dU, a7 int32
	var dV, aG, dW, dX, b3, b4, dY, b5, b6, b7, b8, a8, Y, Z, dZ, ae int32
	var d0, b9, a9, ba, bb, d1, ca, d2, d3, aH, cb, d4, cc, d5, bc, af int32
	var aI, d6, d7, d8, e, cd, aJ, F, G, d9, ea, ce, aK, eb, aL, aa int32
	var ec, cf, cg, ed, ch, ci, aM, bd, aN, ee, ag, cj, be, bf, bg, ef int32
	var eg, eh, ck, cl, ei, cm, cn, co, ej, bh, cp, cq, cr, cs, B, S int32
	var T, U, bi, ah, C, H, ek, el, em, ct, cu, en, cv, eo, ep, aO int32
	var c, eq, cw, ai, aP, er, cx, bj, es, cy, bk, cz, et, eu, cA, ev int32
	var bl, bm, ew, cB, ex, ey, ez, eA, eB, eC, eD, d, eE, eF, eG, eH int32
	var eI, eJ, eK, bn, eL, cC, aQ, eM, eN, cD, cE, bo, aj, cF, eO, cG int32
	var bp, cH, eP, cI, eQ, eR, eS, cJ, eT, eU, bq, eV, V, eW, eX, cK int32
	var eY, cL, eZ, cM, cN, e0, e1, e2, e3, e4, cO, e5, e6, e7, e8, e9 int32
	var br, fa, cP, W, n, fb, fc, fd, aR, fe, ff, bs, bt, fg, fh, ak int32
	var fi, fj, al, am, an, ao, ap, aq, ar, as, fk, fl, fm, ab, at, au int32
	var av, aw, ax, ay, az, aA, fn, fo, fp, D, aS, aB, I, J, K, L int32
	var N, O, fq, fr, aT, fs, bu, ft, fu, fv, fw, fx, aU, fy, fz, fA int32
	var fB, bv, aV, cQ, cR, fC, fD, fE, fF, fG, fH, fI, cS, fJ, fK, bw int32
	var cT, bx, by, fL, cU, cV, fM, fN, cW, fO, fP, fQ, fR, fS, fT, fU int32
	var aW, fV, fW, fX, cX, fY, bz, fZ, aC, f0, f1, aX, f2, bA, f3, f4 int32
	var f5, f6, f7, aY, f8, f9, ga, gb, bB, aZ, cY, cZ, gc, gd, ge, gf int32
	var gg, gh, gi, c0, gj, gk, bC, c1, bD, bE, gl, c2, c3, gm, gn, c4 int32
	var gp, gq, gr, gs, gt, gu, gv, a0, gw, gx, gy, c5, gz, a1, gA, bF int32
	var a2, gB, a3, gC, gD, gE, gF, gG, ac, gH, gI, gJ, gK, gL, gM, bG int32
	var a4, bH, aD, bI, c6, gN, gO, gP, gQ, gR, gS, gT, bJ, gU, gV, X int32
	var bK, a5, bL, aE, gW, c7, bM, gX, c8, c9, gY, gZ, bN, g0, da, bO int32
	var bP, g1, g2, db, g3, dc, g4, dd, de, df, dg, g5, g6, g7, g8, g9 int32
	var ha, ad, hb, hc, hd, dh, he, di, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, hf, dj, dk, dl, dm, dn, do, dp, dq, dr, hg, hh, bZ, hi, hj int32
	var hk, o, p, q, r, s, t, u, v, w, x, hl, hm, hn, ho, hp int32
	var hq, z, hr, hs, ht int32
	A = 0
	ds = m.G1
	if ds == 2 {
		goto u
	}
	i = l0
	j = l1
	b0 = A
	P = A
	Q = A
	b1 = A
	R = A
	k = A
	f = A
	g = A
	h = A
v:
	dI = m.G1
	if dI == 2 {
		goto w
	}
	l = A
x:
	dP = m.G1
	if dP == 0 {
		goto y
	}
	aF = b0
	E = b1
z:
	dS = m.G1
	b2 = 0
	if base.B2i32(dS == b2)|base.B2i32(l == b2) != 0 {
		goto A
	}
	a7 = aF
B:
	dV = m.G1
	if dV != 0 {
		goto C
	}
	aG = base.B2i32(a7 == 0)
D:
	dW = m.G1
	if dW == 0 {
		goto E
	}
	b8 = aG
	a8 = P
	Y = Q
	Z = R
F:
	dZ = m.G1
	if dZ == 0 {
		goto G
	}
	ba = b8
	bb = a8
H:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
J:
	d3 = m.G1
	if d3 == 0 {
		goto K
	}
	aH = ba
	cb = bb
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	af = i
	aI = cb
N:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
P:
	d8 = m.G1
	if d8 == 0 {
		bQ = af
		bR = aH
		bS = aI
		bT = Y
		bU = Z
		bV = k
		bW = f
		bX = g
		bY = h
		goto m
	}
	e = af
	cd = aH
	aJ = aI
	F = Y
	G = Z
Q:
	d9 = m.G1
	if d9 == 0 {
		goto R
	}
	aL = cd
	aa = aJ
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	aM = aL
	bd = F
	aN = G
U:
	ee = m.G1
	if ee == 0 {
		goto V
	}
	bf = bd
	bg = k
W:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 3) != 0 {
		goto X
	}
Y:
	eh = m.G1
	if eh == 0 {
		goto Z
	}
	ck = bf
	cl = bg
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
	cq = aM
	cr = ck
	cs = aN
	B = cl
	S = f
	T = g
	U = h
ac:
	bi = cq
	ah = aa
	C = cr
	H = cs
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = m.G1
	if ek == 0 {
		goto ae
	}
	aO = bi
	c = ah
af:
	eq = m.G1
	if eq == 0 {
		goto ag
	}
	bm = aO
ah:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(l == 4) != 0 {
		goto ai
	}
	cP = c
aj:
	W = bm
	n = cP
b:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
	aR = W
al:
	fe = m.G1
	if fe == 0 {
		goto am
	}
	bt = aR
an:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
ap:
	ak = bt
f:
	fi = m.G1
	if fi == 0 {
		goto aq
	}
	al = ak
	am = n
	an = C
	ao = H
	ap = B
	aq = S
	ar = T
	as = U
g:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(l == 7) != 0 {
		goto ar
	}
as:
	fm = m.G1
	if fm == 0 {
		goto at
	}
	ab = e
	at = al
	au = am
	av = an
	aw = ao
	ax = ap
	ay = aq
	az = ar
	aA = as
h:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(l == 8) != 0 {
		goto au
	}
av:
	fp = m.G1
	if fp == 0 {
		goto aw
	}
	D = ab
	aS = at
	aB = au
	I = av
	J = aw
	K = ax
	L = ay
	N = az
	O = aA
i:
	fq = m.G1
	if fq == 0 {
		goto ax
	}
	aT = aS
ay:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(l == 9) != 0 {
		goto az
	}
	bz = aT
aA:
	fZ = m.G1
	if fZ != 0 {
		goto aB
	}
	aC = base.B2i32(bz == 0)
aC:
	f0 = m.G1
	if f0 == 0 {
		goto aD
	}
	aX = aB
aE:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(l == 10) != 0 {
		goto aF
	}
	a1 = aC
aG:
	gA = m.G1
	if gA|a1 == 0 {
		dj = D
		dk = a1
		dl = aX
		dm = I
		dn = J
		do = K
		dp = L
		dq = N
		dr = O
		goto aH
	}
	bF = a1
	a2 = aX
aI:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(l == 11) != 0 {
		goto aJ
	}
	di = D
aK:
	bQ = di
	bR = bF
	bS = a2
	bT = I
	bU = J
	bV = K
	bW = L
	bX = N
	bY = O
m:
	hf = m.G1
	if hf == 0 {
		goto aL
	}
	dj = bQ
	dk = bR
	dl = bS
	dm = bT
	dn = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
aH:
	hg = m.G1
	if hg == 0 {
		goto aM
	}
	bZ = dj
aN:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(l == 12) != 0 {
		goto aO
	}
aP:
	hk = m.G1
	if hk == 0 {
		goto aQ
	}
	m.StepsLeft = b
	return
u:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 44
	dw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = dx
	j = dH
	b0 = dy
	P = dz
	Q = dA
	b1 = dB
	R = dC
	k = dD
	f = dE
	g = dF
	h = dG
	goto v
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = x
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = w
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 44
	m.StepsLeft = b
	return
w:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	l = dO
	goto x
y:
	dQ = m.G0
	a6 = dQ - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = j
	dR = *(*int32)(unsafe.Add(a, _consts[86]))
	aF = dR
	E = a6
	goto z
A:
	m.StepsLeft = b - 1
	dT = Fn6075(m, j, aF)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = i
		p = aF
		q = P
		r = Q
		s = R
		t = k
		u = f
		v = g
		w = h
		x = 0
		goto a
	}
	a7 = dT
	goto B
C:
	aG = a7
	goto D
E:
	if aG != 0 {
		e = i
		cd = aG
		aJ = P
		F = Q
		G = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	dX = base.B2i32(i == 0)
	if i == 0 {
		ab = i
		at = dX
		au = P
		av = Q
		aw = R
		ax = k
		ay = f
		az = g
		aA = h
		goto h
	}
	b3 = i & 3
	if b3 != 0 {
		ab = i
		at = b3
		au = P
		av = Q
		aw = R
		ax = k
		ay = f
		az = g
		aA = h
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	dY = base.B2i32(b4&31 != 12)
	if b4&31 != 12 {
		ab = i
		at = dY
		au = P
		av = Q
		aw = R
		ax = k
		ay = f
		az = g
		aA = h
		goto h
	}
	b5 = i + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = b6 & -2
	b8 = b5
	a8 = b7
	Y = b6
	Z = b7
	goto F
G:
	ae = a8
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = base.B2i32(ae == 18081180)
	if ae == 18081180 {
		aH = d0
		cb = ae
		goto L
	}
	b9 = ae + 52
	a9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if a9 != 0 {
		ae = a9
		goto aR
	}
	ba = b9
	bb = a9
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, Z, 18081180)
	a = m.M
	b = m.StepsLeft
	ca = 1
	d2 = m.G1
	if d2 == ca {
		o = i
		p = ba
		q = bb
		r = Y
		s = Z
		t = k
		u = f
		v = g
		w = h
		x = ca
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cc = i + 20
	if Y&1 == 0 {
		goto aS
	}
	bc = cc
aT:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bc
	af = E + 4
	aI = bc
	goto N
aS:
	d5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	bc = d5
	goto aT
O:
	m.StepsLeft = b - 1
	Fn7304(m, j, 4126, af)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		o = af
		p = aH
		q = aI
		r = Y
		s = Z
		t = k
		u = f
		v = g
		w = h
		x = 2
		goto a
	}
	goto P
R:
	ea = base.B2i32(j == 0)
	if j == 0 {
		D = e
		aS = ea
		aB = aJ
		I = F
		J = G
		K = k
		L = f
		N = g
		O = h
		goto i
	}
	ce = j & 3
	if ce != 0 {
		D = e
		aS = ce
		aB = aJ
		I = F
		J = G
		K = k
		L = f
		N = g
		O = h
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	eb = base.B2i32(aK&31 != 7)
	if aK&31 != 7 {
		D = e
		aS = eb
		aB = aK
		I = F
		J = G
		K = k
		L = f
		N = g
		O = h
		goto i
	}
	aL = base.B2i32(e == 0)
	aa = aK
	goto S
T:
	if aL != 0 {
		al = aL
		am = aa
		an = F
		ao = G
		ap = k
		aq = f
		ar = g
		as = h
		goto g
	}
	cf = e & 3
	if cf != 0 {
		al = cf
		am = aa
		an = F
		ao = G
		ap = k
		aq = f
		ar = g
		as = h
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = base.B2i32(cg&31 != 12)
	if cg&31 != 12 {
		al = ed
		am = aa
		an = F
		ao = G
		ap = k
		aq = f
		ar = g
		as = h
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ci = ch & -2
	aM = ci
	bd = ci
	aN = ch
	goto U
V:
	ag = bd
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = base.B2i32(ag == 18081180)
	if ag == 18081180 {
		ck = ag
		cl = cj
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if be != 0 {
		ag = be
		goto aU
	}
	bf = be
	bg = cj
	goto W
X:
	m.StepsLeft = b - 1
	Fn4019(m, aM, 18081180)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = e
		p = aM
		q = aa
		r = bf
		s = aN
		t = bg
		u = f
		v = g
		w = h
		x = 3
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cm = 20
	cn = e + cm
	co = aN & 1
	if co == 0 {
		goto aV
	}
	bh = cn
aW:
	cp = 0
	cq = co
	cr = cp
	cs = cp
	B = j + 12
	S = bh
	T = j + cm
	U = bh + 8
	goto ac
aV:
	ej = *(*int32)(unsafe.Add(a, uint32(cn)))
	bh = ej
	goto aW
ae:
	if ah&8192 == 0 {
		goto aX
	}
	if uint32(C) < uint32(int32(uint32(ah)>>15)&127) {
		cv = B
		goto n
	}
	ct = B
aY:
	cu = E + 12
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cu
	en = *(*int32)(unsafe.Add(a, uint32(cu)))
	bQ = en
	bR = ct
	bS = ah
	bT = C
	bU = H
	bV = B
	bW = S
	bX = T
	bY = U
	goto m
n:
	eo = *(*int32)(unsafe.Add(a, uint32(cv+H)))
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = base.B2i32(ep == 18081244)
	c = eo
	goto af
aX:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if el <= C {
		ct = bi
		goto aY
	}
	em = *(*int32)(unsafe.Add(a, uint32(T)))
	cv = em
	goto n
ag:
	if aO != 0 {
		W = aO
		n = c
		goto b
	}
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	ai = c + 4
c:
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aP == 0 {
		goto aZ
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if er&8220 != 0 {
		goto a0
	}
	cy = aP
a1:
	bk = cy
a2:
	cz = *(*int32)(unsafe.Add(a, _consts[23]))
	et = base.B2i32(bk != cz)
	if bk != cz {
		W = et
		n = c
		goto b
	}
	eu = base.B2i32(c == 0)
	if c == 0 {
		W = eu
		n = c
		goto b
	}
	cA = c & 3
	if cA != 0 {
		W = cA
		n = c
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bl = ev & 8
	if bl != 0 {
		W = bl
		n = c
		goto b
	}
	bm = bl
	goto ah
o:
	switch c {
	case 0:
		ai = 18725124
		goto c
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if c&1 != 0 {
		goto a5
	}
	cw = 18726620
a6:
	ai = cw
	goto c
a4:
	ai = 18725120
	goto c
a3:
	ai = 18725116
	goto c
a5:
	cw = 18725052
	goto a6
aZ:
	bk = 0
	goto a2
a0:
	cx = aP
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cx+20)))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if es&8220 != 0 {
		cx = bj
		goto a7
	}
	cy = bj
	goto a1
ai:
	cB = 0
	ex = m.G1
	if ex == 2 {
		goto a8
	}
	d = c
a9:
	eE = m.G1
	if eE == 2 {
		goto ba
	}
	bn = cB
bb:
	eL = m.G1
	if eL == 0 {
		goto bc
	}
	aQ = cB
bd:
	eM = m.G1
	if eM == 0 {
		goto be
	}
bf:
	eS = m.G1
	cJ = 0
	if base.B2i32(eS == cJ)|base.B2i32(bn == cJ) != 0 {
		goto bg
	}
	bq = d
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
	V = bq
d:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(bn == 1) != 0 {
		goto bj
	}
	cL = V
bk:
	eZ = m.G1
	if eZ == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fa = m.G1
	if fa == 1 {
		o = e
		p = bm
		q = c
		r = C
		s = H
		t = B
		u = S
		v = T
		w = U
		x = 4
		goto a
	}
	cP = br
	goto aj
a8:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	d = eD
	goto a9
p:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = cN
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + cO
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cM
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + cO
	br = 0
	goto j
ba:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bn = eK
	goto bb
bc:
	cC = 0
	aQ = base.B2i32(d == cC) | base.B2i32(d&3 != cC)
	goto bd
be:
	if aQ == 0 {
		goto bm
	}
	cD = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(cD)%32)&43 != 0 {
		goto bn
	}
	cE = 0
bo:
	if cE != 0 {
		goto e
	}
	bo = d&1 | 20
bp:
	if uint32(bo) < 4 {
		goto k
	}
	if bo == 26 {
		goto bq
	}
	if aQ != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if bp&31 != 26 {
		goto e
	}
	if bp&127002 == 53274 {
		goto e
	}
	if bp&131072 != 0 {
		goto br
	}
	cH = 1610612736
bs:
	cI = cH
bt:
	if cI&67633151 != 0 {
		V = d
		goto d
	}
k:
	eQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eR = *(*int32)(unsafe.Add(a, _consts[23]))
	if eQ != eR {
		V = d
		goto d
	}
	goto bf
bu:
	if aj&131072 != 0 {
		V = d
		goto d
	}
	goto k
e:
	eP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cI = eP
	goto bt
bm:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = eN & 31
	goto bp
bn:
	cE = base.B2i32(uint32(cD) <= 5)
	goto bo
bq:
	if aQ != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj&127007 == 53274 {
		goto bu
	}
	if aj&31 != 26 {
		goto l
	}
	if aj&127002 == 53274 {
		goto l
	}
	if aj&131072 != 0 {
		goto bv
	}
	cF = 1610612736
bw:
	cG = cF
bx:
	if cG&67633151 == 0 {
		goto k
	}
	V = d
	goto d
l:
	eO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cG = eO
	goto bx
bv:
	cF = 1879048193
	goto bw
br:
	cH = 1879048193
	goto bs
bg:
	m.StepsLeft = b - 1
	eT = Fn7526(m, d)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		cM = d
		cN = 0
		goto p
	}
	bq = eT
	goto bh
bi:
	br = bq
	goto j
bj:
	m.StepsLeft = b - 1
	eX = Fn7572(m, V)
	a = m.M
	b = m.StepsLeft
	cK = 1
	eY = m.G1
	if eY == cK {
		cM = V
		cN = cK
		goto p
	}
	cL = eX
	goto bk
bl:
	br = cL
	goto j
ak:
	m.StepsLeft = b - 1
	fc = Fn7500(m, S, n)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = e
		p = W
		q = n
		r = C
		s = H
		t = B
		u = S
		v = T
		w = U
		x = 5
		goto a
	}
	aR = fc
	goto al
am:
	if aR != 0 {
		ak = aR
		goto f
	}
	ff = base.B2i32(n == 0)
	if n == 0 {
		ak = ff
		goto f
	}
	bs = n & 3
	if bs != 0 {
		ak = bs
		goto f
	}
	bt = bs
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4467(m, e, n)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		o = e
		p = bt
		q = n
		r = C
		s = H
		t = B
		u = S
		v = T
		w = U
		x = 6
		goto a
	}
	goto ap
aq:
	fj = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = ak
	ah = fj
	C = C + 1
	H = H + 4
	goto ad
ar:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16796388)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		o = e
		p = al
		q = am
		r = an
		s = ao
		t = ap
		u = aq
		v = ar
		w = as
		x = 7
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn4020(m, ab, 16796388)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		o = ab
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = az
		w = aA
		x = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fr = *(*int32)(unsafe.Add(a, _consts[85]))
	aT = fr
	goto ay
az:
	bu = 0
	ft = m.G1
	if ft == 2 {
		goto by
	}
	bv = j
	aV = aT
	cQ = bu
	cR = bu
bz:
	fC = m.G1
	if fC == 2 {
		goto bA
	}
	cS = bu
bB:
	fJ = m.G1
	if fJ == 0 {
		goto bC
	}
	bx = cQ
	by = cR
bD:
	fL = m.G1
	cU = 0
	if base.B2i32(fL == cU)|base.B2i32(cS == cU) != 0 {
		goto bE
	}
	cW = aV
bF:
	fO = m.G1
	if fO == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fY = m.G1
	if fY == 1 {
		o = D
		p = aT
		q = aB
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 9
		goto a
	}
	bz = cX
	goto aA
by:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bv = fy
	aV = fz
	cQ = fB
	cR = fA
	goto bz
bH:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cV
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bv
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bx
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	cX = 0
	goto q
bA:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cS = fI
	goto bB
bC:
	fK = m.G0
	bw = fK - 16
	m.G0 = bw
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cT
	bx = cT
	by = bw
	goto bD
bE:
	cV = 0
	m.StepsLeft = b - 1
	fM = Fn8635(m, bx, bv, aV, cV)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bH
	}
	cW = fM
	goto bF
bG:
	m.G0 = by + 16
	cX = cW
	goto q
aB:
	aC = bz
	goto aC
aD:
	if aC != 0 {
		aX = 3169
		goto aE
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[85]))
	bF = aC
	a2 = f1
	goto aI
aF:
	bA = 0
	f3 = m.G1
	if f3 == 2 {
		goto bI
	}
	bB = j
	aZ = 3169
	cY = bA
	cZ = bA
bJ:
	gc = m.G1
	if gc == 2 {
		goto bK
	}
	c0 = bA
bL:
	gj = m.G1
	if gj == 0 {
		goto bM
	}
	bD = cY
	bE = cZ
bN:
	gl = m.G1
	c2 = 0
	if base.B2i32(gl == c2)|base.B2i32(c0 == c2) != 0 {
		goto bO
	}
	c4 = aZ
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gz = m.G1
	if gz == 1 {
		o = D
		p = aC
		q = aX
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 10
		goto a
	}
	a1 = c5
	goto aG
bI:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 16
	f7 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bB = f8
	aZ = f9
	cY = gb
	cZ = ga
	goto bJ
bR:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = c3
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bD
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 16
	c5 = 0
	goto r
bK:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	c0 = gi
	goto bL
bM:
	gk = m.G0
	bC = gk - 16
	m.G0 = bC
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c1
	bD = c1
	bE = bC
	goto bN
bO:
	c3 = 0
	m.StepsLeft = b - 1
	gm = Fn8635(m, bD, bB, aZ, c3)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto bR
	}
	c4 = gm
	goto bP
bQ:
	m.G0 = bE + 16
	c5 = c4
	goto r
aJ:
	a3 = 0
	gC = m.G1
	if gC == 2 {
		goto bS
	}
	bG = j
	a4 = a2
	bH = a3
	aD = 4127
	bI = D
	c6 = a3
bT:
	gN = m.G1
	if gN == 2 {
		goto bU
	}
	bJ = a3
bV:
	gU = m.G1
	if gU == 0 {
		goto bW
	}
	a5 = bG
	bL = bH
	aE = c6
bX:
	gW = m.G1
	if a5 != 0 {
		goto bY
	}
	c7 = 1
bZ:
	bM = 0
	gX = m.G1
	if base.B2i32(gX == bM)|base.B2i32(bJ == bM) != 0 {
		goto b0
	}
	c8 = bM
b1:
	if c8 != 0 {
		goto b2
	}
	bN = bL
b3:
	g0 = m.G1
	if g0 == 0 {
		goto b4
	}
	bO = a5
	bP = a4
b5:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bJ == 1) != 0 {
		goto b6
	}
	dc = aD
b7:
	g4 = m.G1
	if g4 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	he = m.G1
	if he == 1 {
		o = D
		p = bF
		q = a2
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 11
		goto a
	}
	di = dh
	goto aK
bS:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 24
	gG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ac)))
	gI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	bG = gH
	a4 = gI
	bH = gJ
	aD = gK
	bI = gL
	c6 = gM
	goto bT
t:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = dg
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = aE
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 24
	dh = 0
	goto s
bU:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bJ = gT
	goto bV
bW:
	gV = m.G0
	X = gV - 32
	m.G0 = X
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bG
	a5 = base.B2i32(aD == bK)
	bL = bK
	aE = X
	goto bX
bY:
	c7 = gW
	goto bZ
b0:
	c8 = c7
	goto b1
b2:
	c9 = 0
	m.StepsLeft = b - 1
	gY = Fn6413(m, aD, bI, c9, -1)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		dd = a5
		de = a4
		df = bL
		dg = c9
		goto t
	}
	bN = gY
	goto b3
b4:
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = da
	bO = aE + 8
	bP = da
	goto b5
b6:
	m.StepsLeft = b - 1
	g2 = Fn8784(m, 4743, bO, bN, bP)
	a = m.M
	b = m.StepsLeft
	db = 1
	g3 = m.G1
	if g3 == db {
		dd = bO
		de = bP
		df = bN
		dg = db
		goto t
	}
	dc = g2
	goto b7
b8:
	m.G0 = aE + 32
	dh = dc
	goto s
aL:
	m.G0 = E + 16
	m.StepsLeft = b
	return
aM:
	hh = *(*int32)(unsafe.Add(a, _consts[17]))
	bZ = hh
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3993(m, bZ, 16881286, 0)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		o = bZ
		p = dk
		q = dl
		r = dm
		s = dn
		t = do
		u = dp
		v = dq
		w = dr
		x = 12
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ba, bb, bc, bd, be, g, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var d, c, l, e, s, av, aw, O, h, bo, bp, bq, br, bs, bt, bu int32
	var ac, bv, ax, ad, n, bw, bx, ay, by, i, ae, P, bz, bA, bB, Q int32
	var az, R, bC, aA, aB, af, ag, bD, bE, bF, bG, E, bH, bI, S, bJ int32
	var bK, aC, F, ah, t, aD, bL, aE, bM, aF, bN, T, U, G, bO, V int32
	var ai, aj, o, u, aG, bP, aH, bQ, ak, bR, j, v, w, aI, aJ, aK int32
	var aL, x, H, I, J, p, bS, aM, bT, bU, K, bV, aN, f, bW, al int32
	var y, aO, bX, aP, bY, aQ, bZ, W, B, b0, aR, aS, am, X, aT, b1 int32
	var aU, b2, aV, aW, z, q, an, aX, b3, C, Y, L, Z, aa, b4, ab int32
	var ao, ap, aq, ar, b5, aY, D, as, b6, b7, aZ, b8, N, b9, a0, at int32
	var a1, r, ca, au, cb, a2, a3, cc, a4, a5, a6, a7, a8, a9, cd, ce int32
	var cf, cg, ch, ci, k, cj, ck, cl int32
	A = 0
	ba = m.G1
	if ba == 2 {
		goto w
	}
	d = l0
	c = l1
	l = l2
	e = l3
	s = A
	av = A
	aw = A
	O = A
	h = A
x:
	bo = m.G1
	if bo == 2 {
		goto y
	}
	ac = A
z:
	bv = m.G1
	if bv == 0 {
		goto A
	}
	ad = av
	n = aw
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	E = ad
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
	S = E
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	aK = s
	aL = S
	x = n
	H = O
	I = h
H:
	J = aK
	p = aL
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	aM = 0
	if base.B2i32(bS == aM)|base.B2i32(ac == aM) != 0 {
		goto I
	}
	K = J
J:
	bV = m.G1
	if bV == 0 {
		goto K
	}
	an = K
	aX = p
L:
	b3 = m.G1
	if b3 == 0 {
		r = an
		goto a
	}
	C = an
	Y = aX
	L = x
	Z = H
	aa = I
e:
	b4 = m.G1
	if b4 == 0 {
		goto M
	}
	ab = C
	ao = Y
	ap = L
	aq = Z
	ar = aa
g:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
	aY = ab
O:
	D = aY
	as = ap
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(ac == 1) != 0 {
		goto Q
	}
	N = as
R:
	b9 = m.G1
	if b9 == 0 {
		goto S
	}
	a1 = D
T:
	r = a1
a:
	ca = m.G1
	if ca == 0 {
		goto U
	}
V:
	au = r
h:
	cb = m.G1
	if cb != 0 {
		goto W
	}
	a2 = c - d
X:
	a3 = a2
Y:
	cc = m.G1
	if cc == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 36
	be = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bf
	c = bn
	l = bg
	e = bh
	s = bj
	av = bi
	aw = bk
	O = bl
	h = bm
	goto x
i:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = a9
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = a8
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 36
	m.StepsLeft = b
	return 0
y:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ac = bu
	goto z
A:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = base.B2i32(ax == 3145728)
	n = ax
	goto B
C:
	if ad != 0 {
		au = s
		goto h
	}
	if l == 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+68)))
	ay = bx & 16777215
ab:
	if ay == 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l+12)))
	E = base.B2i32(bG != 1)
	goto D
aa:
	ay = 0
	goto ab
ac:
	if n == 2097152 {
		au = s
		goto h
	}
	if uint32(c) <= uint32(d) {
		goto ad
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if !(0 <= by) {
		*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
		m.StepsLeft = b
		return c - d
	}
ad:
	i = c - d
	if i < 4 {
		ag = d
		goto f
	}
	ae = d & 3
	if ae == 0 {
		Q = d
		goto j
	}
	P = d - ae + 4
	switch ae - 2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(P-3))))
	if 0 <= bz {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
f:
	switch c - ag - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1048576
	m.StepsLeft = b
	return i
j:
	az = c - 3
	if uint32(az) <= uint32(Q) {
		ag = Q
		goto f
	}
	R = Q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	aA = bC & -2139062144
	if aA != 0 {
		goto ah
	}
	af = R + 4
	if uint32(af) < uint32(az) {
		R = af
		goto ag
	}
	ag = af
	goto f
l:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(P-1))))
	if 0 <= bB {
		Q = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
k:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(P-2))))
	if 0 <= bA {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
ah:
	if int32(uint32(base.I32_ctz(aA))>>3)+R != 0 {
		goto ai
	}
	aB = 1048576
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	m.StepsLeft = b
	return i
ai:
	aB = 2097152
	goto aj
m:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c-1))))
	if 0 <= bF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
n:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c-2))))
	if 0 <= bE {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
ae:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c-3))))
	if 0 <= bD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
E:
	if E != 0 {
		ab = s
		ao = E
		ap = n
		aq = O
		ar = h
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l+71))))
	if bI&1 != 0 {
		ab = s
		ao = E
		ap = n
		aq = O
		ar = h
		goto g
	}
	S = base.B2i32(uint32(c) <= uint32(d))
	goto F
G:
	if S == 0 {
		goto ak
	}
	aC = S
al:
	F = c - d
	if F < 4 {
		aj = aC
		o = d
		u = h
		goto o
	}
	ah = d & 3
	if ah != 0 {
		goto am
	}
	T = d
an:
	U = c - 3
	if uint32(U) <= uint32(T) {
		aj = U
		o = T
		u = h
		goto o
	}
	G = T
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	V = bO & -2139062144
	if V != 0 {
		goto ap
	}
	ai = G + 4
	if uint32(ai) < uint32(U) {
		G = ai
		goto ao
	}
	aj = U
	o = ai
	u = V
o:
	switch c - o - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto aq
	default:
		C = F
		Y = aj
		L = n
		Z = o
		aa = u
		goto e
	}
r:
	aK = aI
	aL = aJ
	x = c - 3
	H = c - 1
	I = c - 2
	goto H
ak:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if bK < 0 {
		aI = s
		aJ = d
		goto r
	}
	aC = d
	goto al
b:
	if j == 0 {
		C = F
		Y = j
		L = n
		Z = v
		aa = w
		goto e
	}
	aI = F
	aJ = j
	goto r
am:
	t = d - ah + 4
	switch ah - 2 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	aD = t - 3
	bL = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if bL < 0 {
		j = aD
		v = t
		w = h
		goto b
	}
ar:
	aE = t - 2
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if bM < 0 {
		j = aE
		v = t
		w = h
		goto b
	}
as:
	aF = t - 1
	bN = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if bN < 0 {
		j = aF
		v = t
		w = h
		goto b
	}
	T = t
	goto an
ap:
	j = G + int32(uint32(base.I32_ctz(V))>>3)
	v = G
	w = V
	goto b
p:
	ak = c - 1
	bR = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if 0 <= bR {
		C = F
		Y = ak
		L = n
		Z = o
		aa = u
		goto e
	}
	j = ak
	v = o
	w = u
	goto b
q:
	aH = c - 2
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if bQ < 0 {
		j = aH
		v = o
		w = u
		goto b
	}
	goto p
aq:
	aG = c - 3
	bP = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if bP < 0 {
		j = aG
		v = o
		w = u
		goto b
	}
	goto q
I:
	m.StepsLeft = b - 1
	bT = Fn3609(m, p, c, l)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		a4 = J
		a5 = p
		a6 = x
		a7 = H
		a8 = I
		a9 = 0
		goto i
	}
	K = bT
	goto J
K:
	if K <= 0 {
		goto at
	}
	f = K + p
	if f == c {
		r = f
		goto a
	}
	if uint32(c) <= uint32(f) {
		goto s
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= bW {
		goto s
	}
	if f != 0 {
		J = f
		p = f
		goto d
	}
	r = f
	goto a
at:
	if K == -1 {
		goto au
	}
	aN = 0
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	m.StepsLeft = b
	return p - d
au:
	aN = 3145728
	goto av
s:
	if c-f < 4 {
		X = f
		goto t
	}
	al = f & 3
	if al != 0 {
		goto aw
	}
	W = f
ax:
	if uint32(x) <= uint32(W) {
		X = W
		goto t
	}
	B = W
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = b0 & -2139062144
	if aR != 0 {
		goto az
	}
	am = B + 4
	if uint32(am) < uint32(x) {
		B = am
		goto ay
	}
	X = am
t:
	switch c - X - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto aA
	default:
		r = X
		goto a
	}
c:
	if q != 0 {
		J = z
		p = q
		goto d
	}
	an = z
	aX = q
	goto L
aw:
	y = f - al + 4
	switch al - 2 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	aO = y - 3
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if bX < 0 {
		z = y
		q = aO
		goto c
	}
aB:
	aP = y - 2
	bY = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if bY < 0 {
		z = y
		q = aP
		goto c
	}
aC:
	aQ = y - 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if bZ < 0 {
		z = y
		q = aQ
		goto c
	}
	W = y
	goto ax
az:
	aS = B + int32(uint32(base.I32_ctz(aR))>>3)
	if aS != 0 {
		J = B
		p = aS
		goto d
	}
	r = B
	goto a
u:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aW = base.B2i32(0 <= aV)
	if 0 <= aV {
		r = aW
		goto a
	}
	z = aW
	q = H
	goto c
v:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	b2 = base.B2i32(aU < 0)
	if aU < 0 {
		z = b2
		q = I
		goto c
	}
	goto u
aA:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	b1 = base.B2i32(aT < 0)
	if aT < 0 {
		z = b1
		q = x
		goto c
	}
	goto v
M:
	if L == 2097152 {
		a3 = C
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1048576
	m.StepsLeft = b
	return C
N:
	if uint32(c) <= uint32(d) {
		r = ab
		goto a
	}
	aY = d
	goto O
Q:
	m.StepsLeft = b - 1
	b7 = Fn3609(m, D, c, l)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	b8 = m.G1
	if b8 == aZ {
		a4 = D
		a5 = ao
		a6 = as
		a7 = aq
		a8 = ar
		a9 = aZ
		goto i
	}
	N = b7
	goto R
S:
	if N <= 0 {
		goto aD
	}
	at = D + N
	if uint32(at) < uint32(c) {
		D = at
		as = N
		goto P
	}
	a1 = at
	goto T
aD:
	if N == -1 {
		goto aE
	}
	a0 = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	m.StepsLeft = b
	return D - d
aE:
	a0 = 3145728
	goto aF
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	goto V
W:
	a2 = au
	goto X
Z:
	m.StepsLeft = b
	return a3
}
func Fn7614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b0, b1, b2, b3, b4, i, b5, b6, b7, b8, b9, ca, cb, cc, e int32
	var q, aR, aS, aT, aU, S, aV, cd, ce, cf, cg, ch, ci, cj, B, ck int32
	var as, aW, cl, aX, cm, c, C, d, T, U, cn, aY, co, aZ, a0, cp int32
	var cq, cr, cs, ct, a1, cu, cv, V, at, cw, cx, cy, cz, cA, cB, cC int32
	var a2, cD, cE, cF, a3, a4, au, a5, a6, av, cG, a7, cH, cI, a8, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, a9, cR, cS, cT, ba, cU, r, cV, W int32
	var cW, D, s, cX, cY, cZ, c0, c1, c2, t, c3, c4, c5, c6, c7, c8 int32
	var aw, u, X, bb, ax, bc, c9, da, db, dc, dd, de, df, bd, dg, be int32
	var ay, E, dh, az, bf, v, di, Y, bg, dj, bh, bi, aA, dk, bj, dl int32
	var dm, bk, dn, aB, do, bl, dp, dq, dr, ds, dt, du, dv, w, dw, dx int32
	var dy, aC, bm, dz, Z, dA, bn, dB, aD, dC, dD, dE, dF, dG, F, dH int32
	var dI, dJ, dK, dL, j, k, l, G, bo, dM, dN, dO, dP, dQ, dR, dS int32
	var bp, dT, bq, br, x, dU, aa, bs, dV, bt, bu, bv, bw, dW, aE, dX int32
	var bx, by, dY, dZ, d0, bz, aF, aG, d1, bA, d2, bB, ab, d3, d4, d5 int32
	var d6, d7, d8, d9, H, ea, eb, ec, aH, ed, aI, ee, n, ac, aJ, ad int32
	var aK, ef, ae, bC, eg, bD, I, bE, bF, J, eh, bG, K, bH, bI, L int32
	var ei, aL, N, bJ, bK, O, ej, bL, bM, f, g, o, ek, af, aM, el int32
	var bN, bO, bP, bQ, aN, aO, ag, y, z, ah, bR, em, bS, bT, bU, A int32
	var en, aP, ai, aj, aQ, eo, bV, ep, bW, eq, er, es, bX, bY, et, eu int32
	var bZ, ak, P, ev, Q, R, ew, ex, al, am, an, ao, ap, aq, ar, ey int32
	var ez, eA, eB, eC, eD, p, eE, eF, eG int32
	h = 0
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	e = l0
	q = l1
	aR = h
	aS = h
	aT = h
	aU = h
	S = h
	aV = h
r:
	cd = m.G1
	if cd == 2 {
		goto s
	}
	B = h
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	c = aR
	C = aS
	d = aT
	T = aU
	U = aV
v:
	cn = m.G1
	if C != 0 {
		goto w
	}
	aY = 1
x:
	if aY == 0 {
		n = e
		ac = q
		aJ = C
		ad = T
		aK = S
		goto j
	}
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(B == aZ) != 0 {
		goto y
	}
	r = S
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	D = C
	s = T
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
	Z = q
D:
	dA = m.G1
	if Z != 0 {
		goto E
	}
	bn = 1
F:
	if bn == 0 {
		ak = c
		P = D
		goto f
	}
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(B == 2) != 0 {
		goto G
	}
	aI = e
H:
	ee = m.G1
	if ee == 0 {
		goto I
	}
	n = aI
	ac = Z
	aJ = D
	ad = s
	aK = r
j:
	ef = m.G1
	if ef == 0 {
		goto J
	}
	ai = ac
	aj = c
	aQ = aJ
K:
	eo = m.G1
	if aj != 0 {
		goto L
	}
	bV = 1
M:
	if bV != 0 {
		goto N
	}
	bY = ai
O:
	et = m.G1
	if et == 0 {
		goto P
	}
	bZ = aQ
Q:
	ak = aj
	P = bZ
f:
	ev = m.G1
	if ev == 0 {
		goto R
	}
	Q = ak
	R = P
c:
	ew = m.G1
	if ew == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 32
	b4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = b5
	q = cc
	aR = b6
	aS = b7
	aT = b8
	aU = b9
	S = cb
	aV = ca
	goto r
d:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ar
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aq
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 32
	m.StepsLeft = b
	return 0
s:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	B = cj
	goto t
u:
	as = e + 16
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&8192 != 0 {
		goto T
	}
	aX = as
U:
	cm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c = aX
	C = base.B2i32(uint32(aW&532676608) < 12582912)
	d = cm
	T = 1
	U = as
	goto v
T:
	cl = *(*int32)(unsafe.Add(a, uint32(as)))
	aX = cl
	goto U
w:
	aY = cn
	goto x
y:
	a0 = 0
	cp = m.G1
	if cp == 2 {
		goto V
	}
	V = e
	at = a0
W:
	cw = m.G1
	if cw == 2 {
		goto X
	}
	a2 = a0
Y:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto Z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = 127
	a4 = int32(uint32(cF)>>22) & a3
	au = a4
	a5 = base.B2i32(a4 != a3)
aa:
	if a5 != 0 {
		goto ab
	}
	a6 = 1
ac:
	av = 0
	cG = m.G1
	if base.B2i32(cG == av)|base.B2i32(a2 == av) != 0 {
		goto ad
	}
	a7 = av
ae:
	if a7 != 0 {
		goto af
	}
	a8 = au
ag:
	cJ = m.G1
	if cJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cU = m.G1
	if cU == 1 {
		al = e
		am = q
		an = c
		ao = C
		ap = T
		aq = S
		ar = 0
		goto d
	}
	r = ba
	goto z
V:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a1)))
	cv = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	V = cu
	at = cv
	goto W
ai:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = V
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = au
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	ba = 0
	goto k
X:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a2 = cC
	goto Y
Z:
	au = at
	a5 = at
	goto aa
ab:
	a6 = cD
	goto ac
ad:
	a7 = a6
	goto ae
af:
	m.StepsLeft = b - 1
	cH = Fn3568(m, V)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto ai
	}
	a8 = cH
	goto ag
ah:
	m.StepsLeft = b - 1
	cK = Fn3575(m, a8)
	a = m.M
	b = m.StepsLeft
	ba = cK
	goto k
A:
	W = *(*int32)(unsafe.Add(a, uint32(r+12)))
	cW = base.B2i32(W < 2)
	if W < 2 {
		n = e
		ac = q
		aJ = cW
		ad = W
		aK = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	D = 0
	s = W
	goto B
C:
	cY = m.G1
	if cY == 2 {
		goto aj
	}
	aw = d
	u = s
	X = c
	bb = h
	ax = r
	bc = h
ak:
	c9 = m.G1
	if c9 == 2 {
		goto al
	}
	bd = h
am:
	dg = m.G1
	if dg == 0 {
		goto an
	}
	ay = aw
	E = bc
ao:
	dh = m.G1
	if dh == 0 {
		goto ap
	}
	az = bb
aq:
	bf = ay
	v = X
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di == 0 {
		goto as
	}
	aA = bf
at:
	dk = m.G1
	bj = 0
	if base.B2i32(dk == bj)|base.B2i32(bd == bj) != 0 {
		goto au
	}
	bk = aA
av:
	dn = m.G1
	if dn == 0 {
		goto aw
	}
l:
	bl = 0
	dp = m.G1
	if dp == bl {
		aC = bl
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bm = 1
	dz = m.G1
	if dz == bm {
		al = e
		am = q
		an = c
		ao = D
		ap = s
		aq = r
		ar = bm
		goto d
	}
	Z = aC
	goto D
aj:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 24
	c2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aw = c4
	u = c5
	X = c3
	bb = c8
	ax = c6
	bc = c7
	goto ak
ax:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = az
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	aC = 0
	goto g
al:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bd = df
	goto am
an:
	be = aw + X
	ay = base.B2i32(uint32(be) < uint32(u+X))
	E = be
	goto ao
ap:
	if ay != 0 {
		goto l
	}
	az = u + 1
	goto aq
as:
	Y = v
	bg = az
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dj != 0 {
		goto az
	}
	bh = 1
	bi = bg - bh
	if 2 <= bi {
		Y = Y + bh
		bg = bi
		goto ay
	}
	aC = v
	goto g
az:
	aA = Y
	goto at
au:
	m.StepsLeft = b - 1
	dl = Fn3608(m, v, E, ax)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto ax
	}
	bk = dl
	goto av
aw:
	aB = bk + v
	do = base.B2i32(uint32(u+aB) <= uint32(E))
	if uint32(u+aB) <= uint32(E) {
		bf = do
		v = aB
		goto ar
	}
	goto l
E:
	bn = dA
	goto F
G:
	aD = 0
	dC = m.G1
	if dC == 2 {
		goto aA
	}
	j = c
	k = e
	l = s
	G = d
	bo = aD
aB:
	dM = m.G1
	if dM == 2 {
		goto aC
	}
	bp = aD
aD:
	dT = m.G1
	if dT == 0 {
		goto aE
	}
	br = aD
	x = bo
aF:
	dU = m.G1
	if dU == 0 {
		goto aG
	}
	aE = j
aH:
	dX = m.G1
	bx = 0
	if base.B2i32(dX == bx)|base.B2i32(bp == bx) != 0 {
		goto aI
	}
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	bz = x
aL:
	aF = aE
	aG = bz
m:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	bB = aF
aN:
	ab = bB
h:
	d3 = m.G1
	if d3 == 0 {
		aH = ab
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ed = m.G1
	if ed == 1 {
		al = e
		am = Z
		an = c
		ao = D
		ap = s
		aq = r
		ar = 2
		goto d
	}
	aI = aH
	goto H
aA:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 20
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	j = dI
	k = dH
	l = dK
	G = dJ
	bo = dL
	goto aB
aO:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = by
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = x
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	aH = 0
	goto i
aC:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bp = dS
	goto aD
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = base.B2i32(bq&8192 == 0)
	x = bq
	goto aF
aG:
	if br != 0 {
		goto e
	}
	if k == 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	if x&1073745920 == 0 {
		goto e
	}
	if l <= 0 {
		aF = j
		aG = x
		goto m
	}
	aa = j + G
	bs = l + 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dV != 0 {
		goto aQ
	}
	bt = 1
	bu = aa + bt
	bv = bs - bt
	if 2 <= bv {
		aa = bu
		bs = bv
		goto aP
	}
	aF = bu
	aG = x
	goto m
aQ:
	aE = aa
	goto aH
e:
	bw = j + G
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dW)
	if l < 2 {
		ab = j
		goto h
	}
	if l == 0 {
		ab = j
		goto h
	}
	base.MemoryFill(m, bw, int32(0), l)
	aH = j
	goto i
aI:
	by = 0
	m.StepsLeft = b - 1
	Fn7521(m, k, G, by, l)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aO
	}
	goto aJ
aK:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = d0
	goto aL
aM:
	bA = k + 16
	if aG&8192 == 0 {
		ab = bA
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = d2
	goto aN
I:
	m.StepsLeft = b
	return aI
J:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	if c == ae {
		ak = c
		P = ae
		goto f
	}
	bC = 0
	if c&3 == bC {
		goto n
	}
	if d == 0 {
		goto n
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eg == 0 {
		goto aR
	}
	bD = 1
	I = d - bD
	bE = 0
	bF = base.B2i32(I != bE)
	J = c + bD
	if J&3 == bE {
		f = J
		g = I
		o = bF
		goto a
	}
	if I == 0 {
		f = J
		g = I
		o = bF
		goto a
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eh == 0 {
		y = J
		z = I
		goto b
	}
	bG = 2
	K = d - bG
	bH = 0
	bI = base.B2i32(K != bH)
	L = c + bG
	if L&3 == bH {
		f = L
		g = K
		o = bI
		goto a
	}
	if K == 0 {
		f = L
		g = K
		o = bI
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ei == 0 {
		y = L
		z = K
		goto b
	}
	aL = 3
	N = d - aL
	bJ = 0
	bK = base.B2i32(N != bJ)
	O = c + aL
	if O&aL == bJ {
		f = O
		g = N
		o = bK
		goto a
	}
	if N == 0 {
		f = O
		g = N
		o = bK
		goto a
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ej == 0 {
		y = O
		z = N
		goto b
	}
	bL = 4
	bM = d - bL
	f = c + bL
	g = bM
	o = base.B2i32(bM != 0)
a:
	if o == 0 {
		goto o
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ek == 0 {
		aO = f
		ag = g
		goto p
	}
	if uint32(g) < 4 {
		aO = f
		ag = g
		goto p
	}
	af = f
	aM = g
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	bN = el ^ 0
	bO = -2139062144
	if (16843008-bN|bN)&bO != bO {
		y = af
		z = aM
		goto b
	}
	bP = 4
	bQ = af + bP
	aN = aM - bP
	if 3 < uint32(aN) {
		af = bQ
		aM = aN
		goto aS
	}
	aO = bQ
	ag = aN
p:
	if ag == 0 {
		goto o
	}
	y = aO
	z = ag
b:
	ah = y
	bR = z
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 0 == em {
		goto aU
	}
	bS = 1
	bT = bR - bS
	if bT != 0 {
		ah = ah + bS
		bR = bT
		goto aT
	}
o:
	bU = 0
aV:
	if bU != 0 {
		ak = c
		P = ae
		goto f
	}
	A = c + d
	en = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if en == 0 {
		goto aW
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if aP&8192 == 0 {
		Q = c
		R = A
		goto c
	}
	if n == 0 {
		Q = c
		R = A
		goto c
	}
	if n&3 != 0 {
		Q = c
		R = A
		goto c
	}
	if aP&1073745920 == 0 {
		Q = c
		R = A
		goto c
	}
	ai = aP
	aj = base.B2i32(ad <= 0)
	aQ = A
	goto K
n:
	f = c
	g = d
	o = base.B2i32(d != bC)
	goto a
aR:
	y = c
	z = d
	goto b
aU:
	bU = ah
	goto aV
aW:
	m.StepsLeft = b
	return c
L:
	bV = eo
	goto M
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(B == 3) != 0 {
		goto aX
	}
aY:
	er = m.G1
	if er != 0 {
		goto aZ
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = es
a0:
	bY = bX
	goto O
aX:
	bW = 1
	m.StepsLeft = b - 1
	Fn7521(m, n, d, 0, bW)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == bW {
		al = n
		am = ai
		an = aj
		ao = aQ
		ap = ad
		aq = aK
		ar = 3
		goto d
	}
	goto aY
aZ:
	bX = ai
	goto a0
P:
	if bY&8192 != 0 {
		eu = *(*int32)(unsafe.Add(a, uint32(U)))
		bZ = eu
		goto Q
	}
	m.StepsLeft = b
	return U
R:
	m.StepsLeft = b
	return P
S:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ex)
	m.StepsLeft = b
	return Q
}
func Fn7849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, c, X, bc, U, Y, A, bd, B, aH, C, D, E, cB int32
	var cC, cD, cE, cF, cG, cH, e, cI, be, aI, aJ, G, cJ, bf, bg, cK int32
	var cL, cM, cN, cO, bh, cP, cQ, Z, bi, cR, aK, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, bj, c0, c1, aL, c2, bk, c3, c4, aM, c5, c6, c7, c8 int32
	var c9, da, bl, db, dc, dd, bm, de, x, df, bn, H, aa, dg, bo, ab int32
	var bp, aN, aO, aP, aQ, dh, di, bq, dj, ac, dk, dl, br, y, aR, K int32
	var dm, ad, dn, bs, bt, ae, af, do, bu, dp, dq, dr, bv, ag, ds, bw int32
	var bx, by, dt, du, aS, dv, dw, dx, bz, ah, ai, aj, dy, dz, dA, aT int32
	var dB, dC, bA, bB, L, N, V, dD, ak, dE, bC, dF, dG, bD, dH, O int32
	var dI, bE, dJ, dK, dL, dM, dN, bF, dO, dP, al, bG, dQ, aU, dR, dS int32
	var dT, dU, dV, dW, dX, dY, bH, dZ, d0, aV, d1, bI, d2, d3, aW, d4 int32
	var d5, d6, d7, d8, d9, bJ, ea, eb, ec, bK, ed, P, ee, bL, ef, bM int32
	var bN, bO, W, Q, R, eg, eh, am, ei, ej, ek, bP, f, bQ, bR, I int32
	var el, bS, bT, aX, g, j, em, bU, bV, aY, aZ, en, eo, a0, a1, ep int32
	var bW, a2, a3, bX, eq, er, bY, a4, bZ, b0, an, ao, z, F, S, J int32
	var es, b1, b2, ap, aq, et, b3, eu, ev, ew, b4, ar, ex, b5, b6, ey int32
	var ez, a5, eA, eB, b7, eC, as, at, au, eD, eE, eF, a6, eG, eH, a7 int32
	var av, aw, eI, a8, eJ, b8, ax, ay, eK, b9, ca, az, aA, eL, cb, eM int32
	var eN, eO, cc, aB, eP, cd, ce, eQ, eR, a9, eS, eT, cf, eU, aC, aD int32
	var aE, eV, eW, eX, ba, eY, eZ, bb, cg, ch, e0, aF, aG, e1, e2, e3 int32
	var ci, e4, e5, cj, T, e6, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e7, e8, e9, fa, fb, fc, h, fd, fe, ff int32
	i = 0
	ck = m.G1
	if ck == 2 {
		goto l
	}
	c = l0
	X = l1
	bc = i
	U = i
	Y = i
	A = i
	bd = i
	B = i
	aH = i
	C = i
	D = i
	E = i
m:
	cB = m.G1
	if cB == 2 {
		goto n
	}
	e = i
o:
	cI = m.G1
	if cI == 0 {
		goto p
	}
	aJ = bc
	G = bd
q:
	cJ = m.G1
	bf = 0
	if base.B2i32(cJ == bf)|base.B2i32(e == bf) != 0 {
		goto r
	}
	x = aH
s:
	df = m.G1
	if df == 0 {
		goto t
	}
	H = X
	aa = aJ
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aP = aa
	aQ = U
w:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	ac = H
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	br = aQ
A:
	y = ac
	aR = aP
	K = br
B:
	dm = m.G1
	if dm != 0 {
		goto C
	}
	ad = K & 3145728
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	ae = aR
	af = ad
F:
	do = m.G1
	if ae != 0 {
		goto G
	}
	bu = 1
H:
	if bu != 0 {
		goto I
	}
	ag = af
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	ah = ae
	ai = K
	aj = ag
L:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	aT = aj
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	bB = ah
P:
	L = bB
	N = ai
	V = aT
Q:
	dD = m.G1
	if dD != 0 {
		goto R
	}
	ak = base.B2i32(V != 3145728)
S:
	dE = m.G1
	if dE == 0 {
		goto T
	}
	O = ak
U:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	P = N
W:
	ee = m.G1
	if ee == 0 {
		goto X
	}
	bO = L
Y:
	W = O
	Q = bO
	R = P
c:
	eg = m.G1
	if eg == 0 {
		goto Z
	}
	am = W
aa:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bP = x
ac:
	f = am
	bQ = Q
	bR = R
	I = bP
ad:
	el = m.G1
	if el == 0 {
		goto ae
	}
	aX = bQ
	g = bR
	j = V
af:
	em = m.G1
	if em == 0 {
		goto ag
	}
	an = aX
	ao = A
	z = B
	F = C
	S = D
	J = E
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	ap = an
	aq = ao
aj:
	et = m.G1
	if aq != 0 {
		goto ak
	}
	b3 = 1
al:
	if b3 != 0 {
		goto am
	}
	ar = ap
an:
	ex = m.G1
	if ex == 0 {
		goto ao
	}
	as = ar
	at = aq
	au = S
ap:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	a6 = as
ar:
	eG = m.G1
	if eG == 0 {
		goto as
	}
at:
	a7 = a6
	av = at
	aw = au
au:
	eI = m.G1
	if eI != 0 {
		goto av
	}
	a8 = base.B2i32(a7 != 3145728)
aw:
	eJ = m.G1
	if eJ == 0 {
		goto ax
	}
	ax = a8
	ay = a7
ay:
	eK = m.G1
	if eK == 0 {
		goto az
	}
	az = ax
	aA = ay
aA:
	eL = m.G1
	if aA != 0 {
		goto aB
	}
	cb = 1
aC:
	if cb != 0 {
		goto aD
	}
	aB = az
aE:
	eP = m.G1
	if eP == 0 {
		goto aF
	}
	aC = aB
	aD = aA
	aE = F
aG:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	ba = aC
aI:
	eY = m.G1
	if eY == 0 {
		goto aJ
	}
aK:
	bb = ba
	cg = aD
	ch = aE
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	aF = c
	aG = bb
aN:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
	ci = aF
aP:
	e4 = m.G1
	if base.B2i32(e4 == 0)&base.B2i32(ci != aG) != 0 {
		T = g
		goto b
	}
aQ:
	e5 = m.G1
	if e5 != 0 {
		goto aR
	}
	cj = j
aS:
	T = cj
b:
	e6 = m.G1
	if e6 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 48
	co = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = cp
	X = cA
	bc = cq
	U = cr
	Y = cs
	A = ct
	bd = cu
	B = cv
	aH = cw
	C = cx
	D = cy
	E = cz
	goto m
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = w
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = v
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 48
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
	e = cH
	goto o
p:
	be = m.G0
	aI = be - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = X
	aJ = be
	G = aI
	goto q
r:
	bg = 0
	cK = m.G1
	if cK == 2 {
		goto aU
	}
	Z = c
	bi = bg
aV:
	cR = m.G1
	if cR != 0 {
		goto aW
	}
	aK = 0
aX:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aY
	}
	bj = bg
aZ:
	if base.B2i32(cS == 0)|base.B2i32(bj == 0) != 0 {
		goto a0
	}
	aL = Z
a1:
	c2 = m.G1
	if c2 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	de = m.G1
	if de == 1 {
		k = c
		l = X
		n = aJ
		o = U
		p = Y
		q = A
		r = B
		s = aH
		t = C
		u = D
		v = E
		w = 0
		goto a
	}
	x = bm
	goto s
a3:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aK
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bm = 0
	goto d
aU:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Z = cP
	bi = cQ
	goto aV
aW:
	aK = bi
	goto aX
aY:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bj = cZ
	goto aZ
a0:
	m.StepsLeft = b - 1
	c0 = Fn3568(m, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a3
	}
	aL = c0
	goto a1
a2:
	if aL < 0 {
		aM = aK
		goto e
	}
	bk = aL & 16777215
	c3 = *(*int32)(unsafe.Add(a, _consts[61]))
	if c3 <= bk {
		aM = 0
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[62])))
	aM = c4
e:
	bm = aM
	goto d
t:
	bn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bn
	aa = base.B2i32(bn == 0)
	goto u
v:
	if aa != 0 {
		aN = aa
		aO = U
		goto f
	}
	bo = H & 3
	if bo != 0 {
		aN = bo
		aO = U
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	bp = base.B2i32(ab&31 == 5)
	if ab&31 == 5 {
		y = H
		aR = bp
		K = ab
		goto B
	}
	aN = bp
	aO = ab
f:
	aP = aN
	aQ = aO
	goto w
x:
	m.StepsLeft = b - 1
	di = Fn6094(m, H, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dj = m.G1
	if dj == bq {
		k = c
		l = H
		n = aP
		o = aQ
		p = Y
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = bq
		goto a
	}
	ac = di
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ac
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	br = dl
	goto A
C:
	ad = Y
	goto D
E:
	if ad != 0 {
		L = aR
		N = K
		V = ad
		goto Q
	}
	bs = 127
	bt = int32(uint32(K)>>22) & bs
	ae = base.B2i32(bt != bs)
	af = bt
	goto F
G:
	bu = do
	goto H
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 2) != 0 {
		goto a4
	}
	bv = af
a5:
	ag = bv
	goto J
a4:
	m.StepsLeft = b - 1
	dq = Fn3568(m, y)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		k = c
		l = y
		n = ae
		o = K
		p = af
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 2
		goto a
	}
	bv = dq
	goto a5
K:
	bw = y + 16
	bx = 0
	if ag < bx {
		aS = bx
		goto g
	}
	by = ag & 16777215
	dt = *(*int32)(unsafe.Add(a, _consts[61]))
	if dt <= by {
		aS = 0
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[62])))
	aS = du
g:
	dv = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dw&32 != 0 {
		goto a6
	}
	bz = bw
a7:
	ah = dv
	ai = bz
	aj = aS
	goto L
a6:
	dx = *(*int32)(unsafe.Add(a, uint32(bw)))
	bz = dx
	goto a7
M:
	m.StepsLeft = b - 1
	dz = Fn7540(m, ai, ah, aj)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = c
		l = y
		n = ah
		o = ai
		p = aj
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 3
		goto a
	}
	aT = dz
	goto N
O:
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	bA = aT | dC&-3145729
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	bB = bA
	goto P
R:
	ak = y
	goto S
T:
	if ak != 0 {
		W = ak
		Q = L
		R = N
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x+12)))
	dF = base.B2i32(bC != 1)
	if bC != 1 {
		W = dF
		Q = L
		R = N
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(x+71))))
	bD = dG & 1
	if bD != 0 {
		W = bD
		Q = L
		R = N
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	O = dH
	goto U
V:
	bE = 0
	dJ = m.G1
	if dJ == 2 {
		goto a8
	}
	al = O
	bG = bE
a9:
	dQ = m.G1
	if dQ != 0 {
		goto ba
	}
	aU = 0
bb:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto bc
	}
	bH = bE
bd:
	if base.B2i32(dR == 0)|base.B2i32(bH == 0) != 0 {
		goto be
	}
	aV = al
bf:
	d1 = m.G1
	if d1 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ed = m.G1
	if ed == 1 {
		k = c
		l = O
		n = L
		o = N
		p = V
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 4
		goto a
	}
	P = bK
	goto W
bh:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = al
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aU
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	bK = 0
	goto h
a8:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bF)))
	dP = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	al = dO
	bG = dP
	goto a9
ba:
	aU = bG
	goto bb
bc:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bH = dY
	goto bd
be:
	m.StepsLeft = b - 1
	dZ = Fn3568(m, al)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto bh
	}
	aV = dZ
	goto bf
bg:
	if aV < 0 {
		aW = aU
		goto i
	}
	bI = aV & 16777215
	d2 = *(*int32)(unsafe.Add(a, _consts[61]))
	if d2 <= bI {
		aW = 0
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[62])))
	aW = d3
i:
	bK = aW
	goto h
X:
	bL = *(*int32)(unsafe.Add(a, uint32(P+12)))
	ef = base.B2i32(bL != 1)
	if bL != 1 {
		W = O
		Q = ef
		R = P
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(P+71))))
	bN = base.B2i32(bM&1 == 0)
	if bM&1 == 0 {
		f = O
		bQ = bN
		bR = P
		I = x
		goto ad
	}
	bO = bN
	goto Y
Z:
	eh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	am = eh
	goto aa
ab:
	m.StepsLeft = b - 1
	ej = Fn3602(m, c, am)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = c
		l = am
		n = Q
		o = R
		p = V
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 5
		goto a
	}
	bP = ej
	goto ac
ae:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aX = base.B2i32(bT <= bS)
	g = bS
	j = bT
	goto af
ag:
	if aX != 0 {
		T = g
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bU < j {
		T = g
		goto b
	}
	bV = 16
	aY = c + bV
	aZ = f + bV
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if en&32 != 0 {
		goto bi
	}
	a0 = aY
bj:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1&8192 != 0 {
		goto bk
	}
	bW = aZ
bl:
	if j != 0 {
		goto bm
	}
bn:
	b0 = 0
bo:
	if b0 != 0 {
		T = g
		goto b
	}
	an = a1 & 3145728
	ao = a1
	z = a0
	F = aY
	S = aZ
	J = bU
	goto ah
bi:
	eo = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = eo
	goto bj
bk:
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bW = ep
	goto bl
bm:
	a2 = a0
	a3 = bW
	bX = j
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	bY = eq - er
	if bY != 0 {
		b0 = bY
		goto bo
	}
	a4 = 1
	bZ = bX - a4
	if bZ != 0 {
		a2 = a2 + a4
		a3 = a3 + a4
		bX = bZ
		goto bp
	}
	goto bn
ai:
	if an != 0 {
		a7 = an
		av = ao
		aw = S
		goto au
	}
	b1 = 127
	b2 = int32(uint32(ao)>>22) & b1
	ap = b2
	aq = base.B2i32(b2 != b1)
	goto aj
ak:
	b3 = et
	goto al
am:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 6) != 0 {
		goto bq
	}
	b4 = ap
br:
	ar = b4
	goto an
bq:
	m.StepsLeft = b - 1
	ev = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		k = c
		l = f
		n = ap
		o = g
		p = j
		q = aq
		r = z
		s = I
		t = F
		u = S
		v = J
		w = 6
		goto a
	}
	b4 = ev
	goto br
ao:
	b5 = 0
	if ar < b5 {
		a5 = b5
		goto j
	}
	b6 = ar & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[61]))
	if ey <= b6 {
		a5 = 0
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[62])))
	a5 = ez
j:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eA&32 != 0 {
		goto bs
	}
	b7 = S
bt:
	eC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	as = a5
	at = eC
	au = b7
	goto ap
bs:
	eB = *(*int32)(unsafe.Add(a, uint32(S)))
	b7 = eB
	goto bt
aq:
	m.StepsLeft = b - 1
	eE = Fn7540(m, au, at, as)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		k = c
		l = f
		n = as
		o = g
		p = j
		q = at
		r = z
		s = I
		t = F
		u = au
		v = J
		w = 7
		goto a
	}
	a6 = eE
	goto ar
as:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eH&-3145729 | a6
	goto at
av:
	a8 = f
	goto aw
ax:
	if a8 != 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = b8 & 3145728
	ay = b8
	goto ay
az:
	if ax != 0 {
		bb = ax
		cg = ay
		ch = F
		goto aL
	}
	b9 = 127
	ca = int32(uint32(ay)>>22) & b9
	az = ca
	aA = base.B2i32(ca != b9)
	goto aA
aB:
	cb = eL
	goto aC
aD:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 8) != 0 {
		goto bu
	}
	cc = az
bv:
	aB = cc
	goto aE
bu:
	m.StepsLeft = b - 1
	eN = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		k = c
		l = az
		n = aA
		o = g
		p = j
		q = av
		r = z
		s = I
		t = F
		u = aw
		v = J
		w = 8
		goto a
	}
	cc = eN
	goto bv
aF:
	cd = 0
	if aB < cd {
		a9 = cd
		goto k
	}
	ce = aB & 16777215
	eQ = *(*int32)(unsafe.Add(a, _consts[61]))
	if eQ <= ce {
		a9 = 0
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[62])))
	a9 = eR
k:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eS&32 != 0 {
		goto bw
	}
	cf = F
bx:
	eU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = a9
	aD = eU
	aE = cf
	goto aG
bw:
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	cf = eT
	goto bx
aH:
	m.StepsLeft = b - 1
	eW = Fn7540(m, aE, aD, aC)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		k = c
		l = aC
		n = aD
		o = g
		p = j
		q = av
		r = z
		s = I
		t = aE
		u = aw
		v = J
		w = 9
		goto a
	}
	ba = eW
	goto aI
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ&-3145729 | ba
	goto aK
aM:
	if bb != 3145728 {
		T = g
		goto b
	}
	aF = z + J
	aG = j + z
	goto aN
aO:
	m.StepsLeft = b - 1
	e2 = Fn7104(m, I, z, aG, aF)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		k = aF
		l = aG
		n = cg
		o = g
		p = j
		q = av
		r = z
		s = I
		t = ch
		u = aw
		v = J
		w = 10
		goto a
	}
	ci = e2
	goto aP
aR:
	cj = g
	goto aS
aT:
	m.G0 = G + 16
	m.StepsLeft = b
	return T
}
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cm, dI, dJ, dK, dL, dM, s, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, cn, bN, t, y, f, e, d, al, bO, co, dX, dY, dZ, d0, d1 int32
	var d2, d3, g, d4, d5, U, d6, cp, d7, c, am, d8, cq, cr, cs, an int32
	var d9, ct, ao, ea, eb, ec, ed, ee, F, ef, eg, eh, ei, ej, ek, bP int32
	var G, ap, cu, aq, ar, el, em, en, eo, ep, eq, er, V, es, et, as int32
	var at, z, eu, cv, ev, ew, cw, ex, ey, au, ez, cx, eA, eB, bQ, cy int32
	var eC, eD, cz, cA, eE, av, aw, ax, eF, eG, eH, W, eI, bR, eJ, eK int32
	var ay, eL, eM, eN, az, eO, cB, aA, aB, aC, aD, aE, eP, eQ, eR, eS int32
	var eT, eU, H, eV, eW, eX, cC, eY, bS, eZ, I, X, e0, e1, cD, e2 int32
	var cE, bT, cF, e3, aF, aG, e4, cG, e5, e6, e7, bU, e8, cH, J, e9 int32
	var bV, q, fa, aH, fb, cI, cJ, cK, bW, fc, aI, fd, fe, ff, fg, fh int32
	var K, fi, fj, fk, fl, fm, fn, bX, L, aJ, cL, aK, aL, fo, fp, fq int32
	var fr, fs, ft, fu, Y, fv, fw, aM, aN, A, fx, cM, fy, fz, cN, fA int32
	var fB, aO, fC, cO, fD, fE, bY, cP, fF, fG, cQ, cR, fH, aP, aQ, aR int32
	var fI, fJ, fK, Z, fL, bZ, fM, fN, aS, fO, fP, fQ, aT, fR, cS, aU int32
	var aV, aW, aX, aY, fS, fT, fU, fV, fW, fX, N, fY, fZ, f0, cT, f1 int32
	var cU, aZ, w, f2, aa, f3, f4, f5, f6, cV, ab, f7, cW, r, cX, f8 int32
	var a0, B, f9, a1, ga, cY, cZ, c0, b0, gb, a2, gc, gd, ge, gf, gg int32
	var O, gh, gi, gj, gk, gl, gm, b1, P, a3, c1, a4, a5, gn, gp, gq int32
	var gr, gs, gt, gu, ac, gv, gw, a6, a7, C, gx, c2, gy, gz, c3, gA int32
	var gB, a8, gC, c4, gD, gE, b2, c5, gF, gG, c6, c7, gH, a9, ba, bb int32
	var gI, gJ, gK, ad, gL, b3, gM, gN, bc, gO, gP, gQ, bd, gR, c8, be int32
	var bf, bg, bh, bi, gS, gT, gU, gV, gW, gX, Q, gY, gZ, g0, c9, g1 int32
	var da, bj, x, g2, ae, g3, g4, g5, g6, db, af, g7, dc, dd, de, df int32
	var D, ag, g8, bk, g9, bl, ha, dg, dh, di, b4, hb, bm, hc, hd, he int32
	var hf, hg, R, hh, hi, hj, hk, hl, hm, b5, S, bn, dj, bo, bp, hn int32
	var ho, hp, hq, hr, hs, ht, ah, hu, hv, bq, br, E, hw, dk, hx, hy int32
	var dl, hz, hA, bs, hB, dm, hC, hD, b6, dn, hE, hF, do, dp, hG, bt int32
	var bu, bv, hH, hI, hJ, ai, hK, b7, hL, hM, bw, hN, hO, hP, bx, hQ int32
	var dq, by, bz, bA, bB, bC, hR, hS, hT, hU, hV, hW, T, hX, hY, hZ int32
	var dr, h0, ds, bD, v, h1, aj, h2, h3, h4, h5, dt, ak, h6, du, dv int32
	var dw, dx, bE, b8, bF, h7, bG, h8, bH, h9, ia, ib, b9, ic, id, dy int32
	var dz, dA, bI, bJ, ie, bK, ig, ih, ii, ca, ij, cb, cc, cd, ce, cf int32
	var ik, il, bL, im, in, io, dB, cg, ch, ci, cj, ck, ip, iq, bM, ir int32
	var is, it, dC, dD, dE, dF, dG, dH, iu, iv, cl, iw, ix, iy, h, i int32
	var j, k, l, n, o, p, iz, iA, iB, iC, iD, iE, u, iF, iG, iH int32
	var iI, iJ, iK int64
	cm = 0
	dI = m.G1
	if dI == 2 {
		goto r
	}
	cn = l0
	bN = l1
	t = l2
	y = l3
	f = l4
	e = l5
	d = l6
	al = l7
	bO = l8
	co = cm
s:
	dX = m.G1
	if dX == 2 {
		goto t
	}
	g = cm
u:
	d4 = m.G1
	if d4 == 0 {
		goto v
	}
	c = cn
	am = co
w:
	d8 = m.G1
	if d8 == 0 {
		goto x
	}
	an = am
y:
	d9 = m.G1
	ct = 0
	if base.B2i32(d9 == ct)|base.B2i32(g == ct) != 0 {
		goto z
	}
	bS = t
A:
	eZ = m.G1
	if eZ == 0 {
		bT = bS
		cF = an
		goto B
	}
	I = bS
	X = an
f:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	cE = I
D:
	bT = cE
	cF = X
B:
	e3 = m.G1
	if e3 == 0 {
		goto E
	}
	aF = bT
	aG = cF
F:
	e4 = m.G1
	if aG != 0 {
		goto G
	}
	cG = 1
H:
	if cG != 0 {
		goto I
	}
	J = aF
J:
	e9 = m.G1
	if e9 == 0 {
		goto K
	}
	bV = y
	q = aG
L:
	fa = m.G1
	if fa == 0 {
		goto M
	}
	aH = bV
N:
	fb = m.G1
	if fb == 0 {
		goto O
	}
	bW = aH
P:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	cU = f
R:
	aZ = bW
	w = cU
g:
	f2 = m.G1
	if f2 != 0 {
		goto S
	}
	aa = base.B2i32(w&1 == 0)
T:
	f3 = m.G1
	if aa|f3 != 0 {
		goto U
	}
	ab = w >> 1
V:
	f7 = m.G1
	if f7 == 0 {
		goto W
	}
	cW = aa
X:
	r = cW
	cX = ab
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	a0 = J
	B = cX
aa:
	f9 = m.G1
	if f9 == 0 {
		goto ab
	}
	a1 = a0
ac:
	ga = m.G1
	if ga == 0 {
		goto ad
	}
	b0 = a1
ae:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
	da = e
ag:
	bj = b0
	x = da
h:
	g2 = m.G1
	if g2 != 0 {
		goto ah
	}
	ae = base.B2i32(x&1 == 0)
ai:
	g3 = m.G1
	if ae|g3 != 0 {
		goto aj
	}
	af = x >> 1
ak:
	g7 = m.G1
	if g7 == 0 {
		goto al
	}
	dd = ae
	de = B
am:
	df = dd
	D = de
	ag = af
an:
	g8 = m.G1
	if g8 != 0 {
		goto ao
	}
	bk = base.B2i32(d == 2)
ap:
	g9 = m.G1
	if g9 == 0 {
		goto aq
	}
	bl = bk
ar:
	ha = m.G1
	if ha == 0 {
		goto as
	}
	b4 = bl
at:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
	ds = d
av:
	bD = b4
	v = ds
i:
	h1 = m.G1
	if h1 != 0 {
		goto aw
	}
	aj = base.B2i32(v&1 == 0)
ax:
	h2 = m.G1
	if aj|h2 != 0 {
		goto ay
	}
	ak = v >> 1
az:
	h6 = m.G1
	if h6 == 0 {
		goto aA
	}
	dv = aj
	dw = D
aB:
	dx = dv
	bE = dw
	b8 = ak
	bF = v
aC:
	h7 = m.G1
	if h7 == 0 {
		goto aD
	}
	bG = dx
aE:
	h8 = m.G1
	if h8 == 0 {
		goto aF
	}
	bH = bG
aG:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(g == 9) != 0 {
		goto aH
	}
	b9 = bH
aI:
	ic = m.G1
	if ic != 0 {
		goto aJ
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dy = b9 | 448
	dz = id
aK:
	dA = b9
	bI = dy
	bJ = dz
aL:
	ie = m.G1
	if ie == 0 {
		goto aM
	}
	bK = dA
aN:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(g == 10) != 0 {
		goto aO
	}
	ca = bJ
aP:
	ij = m.G1
	if ij == 0 {
		goto aQ
	}
	cb = bK
	cc = r
	cd = ca
	ce = bI
	cf = bF
aR:
	ik = m.G1
	if ik == 0 {
		goto aS
	}
	bL = c
aT:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(g == 11) != 0 {
		goto aU
	}
aV:
	io = m.G1
	if io == 0 {
		goto aW
	}
	dB = bL
	cg = cb
	ch = cc
	ci = cd
	cj = ce
	ck = cf
aX:
	ip = m.G1
	if ip == 0 {
		goto aY
	}
	bM = dB
aZ:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(g == 12) != 0 {
		goto a0
	}
a1:
	it = m.G1
	if it == 0 {
		goto a2
	}
	dC = bM
	dD = cg
	dE = ch
	dF = ci
	dG = cj
	dH = ck
a3:
	iu = m.G1
	if iu == 0 {
		goto a4
	}
	cl = dC
a5:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(g == 13) != 0 {
		goto a6
	}
a7:
	iy = m.G1
	if iy == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 40
	dM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cn = dN
	bN = dW
	t = dO
	y = dP
	f = dQ
	e = dR
	d = dS
	al = dT
	bO = dU
	co = dV
	goto s
a:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = p
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = o
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 40
	m.StepsLeft = b
	return 0
t:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	g = d3
	goto u
v:
	d5 = m.G0
	U = d5 + -64
	m.G0 = U
	d6 = 448
	*(*uint16)(unsafe.Add(a, uint32(U)+60)) = uint16(d6)
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = cp
	d7 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(U)+52)) = d7
	c = U
	am = base.B2i32(t == cp)
	goto w
x:
	if am != 0 {
		I = t
		X = am
		goto f
	}
	cq = t & 3
	if cq != 0 {
		I = t
		X = cq
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	cs = base.B2i32(cr&31 != 5)
	if cr&31 != 5 {
		I = t
		X = cs
		goto f
	}
	an = cs
	goto y
z:
	ao = 0
	ea = m.G1
	if ea == 2 {
		goto a9
	}
	bP = t
	G = 10
	ap = 1
	cu = ao
	aq = ao
	ar = ao
ba:
	el = m.G1
	if el == 2 {
		goto bb
	}
	V = ao
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	at = bP
	z = cu
be:
	eu = m.G1
	cv = 0
	if base.B2i32(eu == cv)|base.B2i32(V == cv) != 0 {
		goto bf
	}
	cw = at
bg:
	ex = m.G1
	if ex == 0 {
		goto bh
	}
	au = cw
bi:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(V == 1) != 0 {
		goto bj
	}
bk:
	eB = m.G1
	if eB == 0 {
		goto bl
	}
	av = au
	aw = aq
	ax = ar
bm:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(V == 2) != 0 {
		goto bn
	}
	W = av
bo:
	eI = m.G1
	if eI != 0 {
		goto bp
	}
	bR = base.B2i32(ap == 0)
bq:
	eJ = m.G1
	if eJ == 0 {
		goto br
	}
	ay = W
bs:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(V == 3) != 0 {
		goto bt
	}
bu:
	eN = m.G1
	if eN == 0 {
		goto bv
	}
	az = ay
j:
	eO = m.G1
	if eO == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eY = m.G1
	if eY == 1 {
		h = c
		i = t
		j = y
		k = f
		l = e
		n = d
		o = an
		p = 0
		goto a
	}
	bS = cC
	goto A
a9:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 24
	ee = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(F)))
	eg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bP = ef
	G = ek
	ap = eg
	cu = eh
	aq = ei
	ar = ej
	goto ba
b:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aE
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aD
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	cC = 0
	goto k
bb:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	V = er
	goto bc
bd:
	et = m.G0
	as = et - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bP
	at = as + 12
	z = as
	goto be
bf:
	m.StepsLeft = b - 1
	ev = Fn7606(m, at)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		aA = at
		aB = G
		aC = aq
		aD = ar
		aE = 0
		goto b
	}
	cw = ev
	goto bg
bh:
	ey = *(*int32)(unsafe.Add(a, uint32(z)+12))
	au = ey
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn7610(m, au)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eA = m.G1
	if eA == cx {
		aA = au
		aB = G
		aC = aq
		aD = ar
		aE = cx
		goto b
	}
	goto bk
bl:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = bQ + 16
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if eC&32 != 0 {
		goto bx
	}
	cz = cy
by:
	if ap != 0 {
		goto bz
	}
	cA = z + 8
bA:
	eE = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	av = eE
	aw = cz
	ax = cA
	goto bm
bx:
	eD = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = eD
	goto by
bz:
	cA = 0
	goto bA
bn:
	m.StepsLeft = b - 1
	eG = Fn3281(m, aw, av, ax, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aA = av
		aB = G
		aC = aw
		aD = ax
		aE = 2
		goto b
	}
	W = eG
	goto bo
bp:
	bR = G
	goto bq
br:
	if bR != 0 {
		az = W
		goto j
	}
	if W != 2 {
		az = W
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ay = eK
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3286(m, ay)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aA = ay
		aB = bR
		aC = aw
		aD = ax
		aE = 3
		goto b
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.G0 = z + 16
	if az == 2 {
		goto bB
	}
	cB = az
bC:
	cC = cB
	goto k
bB:
	cB = 1
	goto bC
C:
	m.StepsLeft = b - 1
	e1 = Fn6098(m, I)
	a = m.M
	b = m.StepsLeft
	cD = 1
	e2 = m.G1
	if e2 == cD {
		h = c
		i = I
		j = y
		k = f
		l = e
		n = d
		o = X
		p = cD
		goto a
	}
	cE = e1
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bT
	aF = 512
	aG = base.B2i32(y == 2)
	goto F
G:
	cG = e4
	goto H
I:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 2) != 0 {
		goto bD
	}
	bU = aF
bE:
	e8 = m.G1
	if e8 != 0 {
		goto bF
	}
	cH = bU << 9 & 7680
bG:
	J = cH
	goto J
bD:
	m.StepsLeft = b - 1
	e6 = Fn8312(m, y)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = c
		i = aF
		j = y
		k = f
		l = e
		n = d
		o = aG
		p = 2
		goto a
	}
	bU = e6
	goto bE
bF:
	cH = bU
	goto bG
K:
	bV = 8192
	q = base.B2i32(f == 2)
	goto L
M:
	if q != 0 {
		r = bV
		cX = f
		goto Y
	}
	aH = base.B2i32(f == 0)
	goto N
O:
	if aH != 0 {
		aZ = aH
		w = f
		goto g
	}
	cI = f & 3
	if cI != 0 {
		aZ = cI
		w = f
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	cK = base.B2i32(cJ&31 != 5)
	if cJ&31 != 5 {
		aZ = cK
		w = f
		goto g
	}
	bW = cK
	goto P
Q:
	aI = 0
	fd = m.G1
	if fd == 2 {
		goto bH
	}
	bX = f
	L = 10
	aJ = 1
	cL = aI
	aK = aI
	aL = aI
bI:
	fo = m.G1
	if fo == 2 {
		goto bJ
	}
	Y = aI
bK:
	fv = m.G1
	if fv == 0 {
		goto bL
	}
	aN = bX
	A = cL
bM:
	fx = m.G1
	cM = 0
	if base.B2i32(fx == cM)|base.B2i32(Y == cM) != 0 {
		goto bN
	}
	cN = aN
bO:
	fA = m.G1
	if fA == 0 {
		goto bP
	}
	aO = cN
bQ:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(Y == 1) != 0 {
		goto bR
	}
bS:
	fE = m.G1
	if fE == 0 {
		goto bT
	}
	aP = aO
	aQ = aK
	aR = aL
bU:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(Y == 2) != 0 {
		goto bV
	}
	Z = aP
bW:
	fL = m.G1
	if fL != 0 {
		goto bX
	}
	bZ = base.B2i32(aJ == 0)
bY:
	fM = m.G1
	if fM == 0 {
		goto bZ
	}
	aS = Z
b0:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(Y == 3) != 0 {
		goto b1
	}
b2:
	fQ = m.G1
	if fQ == 0 {
		goto b3
	}
	aT = aS
l:
	fR = m.G1
	if fR == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f1 = m.G1
	if f1 == 1 {
		h = c
		i = J
		j = bW
		k = f
		l = e
		n = d
		o = q
		p = 3
		goto a
	}
	cU = cT
	goto R
bH:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 24
	fh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(K)))
	fj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bX = fi
	L = fn
	aJ = fj
	cL = fk
	aK = fl
	aL = fm
	goto bI
c:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = aY
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aX
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	cT = 0
	goto m
bJ:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	Y = fu
	goto bK
bL:
	fw = m.G0
	aM = fw - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bX
	aN = aM + 12
	A = aM
	goto bM
bN:
	m.StepsLeft = b - 1
	fy = Fn7606(m, aN)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		aU = aN
		aV = L
		aW = aK
		aX = aL
		aY = 0
		goto c
	}
	cN = fy
	goto bO
bP:
	fB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aO = fB
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn7610(m, aO)
	a = m.M
	b = m.StepsLeft
	cO = 1
	fD = m.G1
	if fD == cO {
		aU = aO
		aV = L
		aW = aK
		aX = aL
		aY = cO
		goto c
	}
	goto bS
bT:
	bY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cP = bY + 16
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+1)))
	if fF&32 != 0 {
		goto b5
	}
	cQ = cP
b6:
	if aJ != 0 {
		goto b7
	}
	cR = A + 8
b8:
	fH = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	aP = fH
	aQ = cQ
	aR = cR
	goto bU
b5:
	fG = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fG
	goto b6
b7:
	cR = 0
	goto b8
bV:
	m.StepsLeft = b - 1
	fJ = Fn3281(m, aQ, aP, aR, 0, L, 7)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		aU = aP
		aV = L
		aW = aQ
		aX = aR
		aY = 2
		goto c
	}
	Z = fJ
	goto bW
bX:
	bZ = L
	goto bY
bZ:
	if bZ != 0 {
		aT = Z
		goto l
	}
	if Z != 2 {
		aT = Z
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aS = fN
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3286(m, aS)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aU = aS
		aV = bZ
		aW = aQ
		aX = aR
		aY = 3
		goto c
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.G0 = A + 16
	if aT == 2 {
		goto b9
	}
	cS = aT
ca:
	cT = cS
	goto m
b9:
	cS = 1
	goto ca
S:
	aa = aZ
	goto T
U:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(g == 4) != 0 {
		goto cb
	}
	cV = w
cc:
	ab = cV
	goto V
cb:
	m.StepsLeft = b - 1
	f5 = Fn5901(m, w)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		h = c
		i = J
		j = aa
		k = w
		l = e
		n = d
		o = q
		p = 4
		goto a
	}
	cV = f5
	goto cc
W:
	if 32 <= uint32(ab) {
		cb = J
		cc = aa
		cd = ab
		ce = e
		cf = d
		goto aR
	}
	cW = ab << 13
	goto X
Z:
	a0 = base.B2i32(e == 2)
	B = J | r
	goto aa
ab:
	if a0 != 0 {
		df = a0
		D = B
		ag = e
		goto an
	}
	a1 = base.B2i32(e == 0)
	goto ac
ad:
	if a1 != 0 {
		bj = a1
		x = e
		goto h
	}
	cY = e & 3
	if cY != 0 {
		bj = cY
		x = e
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = base.B2i32(cZ&31 != 5)
	if cZ&31 != 5 {
		bj = c0
		x = e
		goto h
	}
	b0 = c0
	goto ae
af:
	a2 = 0
	gc = m.G1
	if gc == 2 {
		goto cd
	}
	b1 = e
	P = 10
	a3 = 1
	c1 = a2
	a4 = a2
	a5 = a2
ce:
	gn = m.G1
	if gn == 2 {
		goto cf
	}
	ac = a2
cg:
	gv = m.G1
	if gv == 0 {
		goto ch
	}
	a7 = b1
	C = c1
ci:
	gx = m.G1
	c2 = 0
	if base.B2i32(gx == c2)|base.B2i32(ac == c2) != 0 {
		goto cj
	}
	c3 = a7
ck:
	gA = m.G1
	if gA == 0 {
		goto cl
	}
	a8 = c3
cm:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(ac == 1) != 0 {
		goto cn
	}
co:
	gE = m.G1
	if gE == 0 {
		goto cp
	}
	a9 = a8
	ba = a4
	bb = a5
cq:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(ac == 2) != 0 {
		goto cr
	}
	ad = a9
cs:
	gL = m.G1
	if gL != 0 {
		goto ct
	}
	b3 = base.B2i32(a3 == 0)
cu:
	gM = m.G1
	if gM == 0 {
		goto cv
	}
	bc = ad
cw:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(ac == 3) != 0 {
		goto cx
	}
cy:
	gQ = m.G1
	if gQ == 0 {
		goto cz
	}
	bd = bc
n:
	gR = m.G1
	if gR == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = m.G1
	if g1 == 1 {
		h = c
		i = b0
		j = r
		k = B
		l = e
		n = d
		o = q
		p = 5
		goto a
	}
	da = c9
	goto ag
cd:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 24
	gg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(O)))
	gi = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b1 = gh
	P = gm
	a3 = gi
	c1 = gj
	a4 = gk
	a5 = gl
	goto ce
d:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = bi
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bh
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 24
	c9 = 0
	goto o
cf:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	ac = gu
	goto cg
ch:
	gw = m.G0
	a6 = gw - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = b1
	a7 = a6 + 12
	C = a6
	goto ci
cj:
	m.StepsLeft = b - 1
	gy = Fn7606(m, a7)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		be = a7
		bf = P
		bg = a4
		bh = a5
		bi = 0
		goto d
	}
	c3 = gy
	goto ck
cl:
	gB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a8 = gB
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn7610(m, a8)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	gD = m.G1
	if gD == c4 {
		be = a8
		bf = P
		bg = a4
		bh = a5
		bi = c4
		goto d
	}
	goto co
cp:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c5 = b2 + 16
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+1)))
	if gF&32 != 0 {
		goto cB
	}
	c6 = c5
cC:
	if a3 != 0 {
		goto cD
	}
	c7 = C + 8
cE:
	gH = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	a9 = gH
	ba = c6
	bb = c7
	goto cq
cB:
	gG = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gG
	goto cC
cD:
	c7 = 0
	goto cE
cr:
	m.StepsLeft = b - 1
	gJ = Fn3281(m, ba, a9, bb, 0, P, 7)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		be = a9
		bf = P
		bg = ba
		bh = bb
		bi = 2
		goto d
	}
	ad = gJ
	goto cs
ct:
	b3 = P
	goto cu
cv:
	if b3 != 0 {
		bd = ad
		goto n
	}
	if ad != 2 {
		bd = ad
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bc = gN
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn3286(m, bc)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		be = bc
		bf = b3
		bg = ba
		bh = bb
		bi = 3
		goto d
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.G0 = C + 16
	if bd == 2 {
		goto cF
	}
	c8 = bd
cG:
	c9 = c8
	goto o
cF:
	c8 = 1
	goto cG
ah:
	ae = bj
	goto ai
aj:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(g == 6) != 0 {
		goto cH
	}
	db = x
cI:
	af = db
	goto ak
cH:
	m.StepsLeft = b - 1
	g5 = Fn5901(m, x)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		h = c
		i = ae
		j = r
		k = B
		l = x
		n = d
		o = q
		p = 6
		goto a
	}
	db = g5
	goto cI
al:
	if 32 <= uint32(af) {
		dB = c
		cg = ae
		ch = r
		ci = B
		cj = af
		ck = d
		goto aX
	}
	dc = af << 18
	dd = dc
	de = B | dc
	goto am
ao:
	bk = df
	goto ap
aq:
	if bk != 0 {
		dx = bk
		bE = D
		b8 = ag
		bF = d
		goto aC
	}
	bl = base.B2i32(d == 0)
	goto ar
as:
	if bl != 0 {
		bD = bl
		v = d
		goto i
	}
	dg = d & 3
	if dg != 0 {
		bD = dg
		v = d
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	di = base.B2i32(dh&31 != 5)
	if dh&31 != 5 {
		bD = di
		v = d
		goto i
	}
	b4 = di
	goto at
au:
	bm = 0
	hc = m.G1
	if hc == 2 {
		goto cJ
	}
	b5 = d
	S = 10
	bn = 1
	dj = bm
	bo = bm
	bp = bm
cK:
	hn = m.G1
	if hn == 2 {
		goto cL
	}
	ah = bm
cM:
	hu = m.G1
	if hu == 0 {
		goto cN
	}
	br = b5
	E = dj
cO:
	hw = m.G1
	dk = 0
	if base.B2i32(hw == dk)|base.B2i32(ah == dk) != 0 {
		goto cP
	}
	dl = br
cQ:
	hz = m.G1
	if hz == 0 {
		goto cR
	}
	bs = dl
cS:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(ah == 1) != 0 {
		goto cT
	}
cU:
	hD = m.G1
	if hD == 0 {
		goto cV
	}
	bt = bs
	bu = bo
	bv = bp
cW:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(ah == 2) != 0 {
		goto cX
	}
	ai = bt
cY:
	hK = m.G1
	if hK != 0 {
		goto cZ
	}
	b7 = base.B2i32(bn == 0)
c0:
	hL = m.G1
	if hL == 0 {
		goto c1
	}
	bw = ai
c2:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(ah == 3) != 0 {
		goto c3
	}
c4:
	hP = m.G1
	if hP == 0 {
		goto c5
	}
	bx = bw
p:
	hQ = m.G1
	if hQ == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h0 = m.G1
	if h0 == 1 {
		h = c
		i = b4
		j = r
		k = D
		l = ag
		n = d
		o = q
		p = 7
		goto a
	}
	ds = dr
	goto av
cJ:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 24
	hg = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	hi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b5 = hh
	S = hm
	bn = hi
	dj = hj
	bo = hk
	bp = hl
	goto cK
e:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = bC
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(T))) = by
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = bB
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 24
	dr = 0
	goto q
cL:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	ah = ht
	goto cM
cN:
	hv = m.G0
	bq = hv - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = b5
	br = bq + 12
	E = bq
	goto cO
cP:
	m.StepsLeft = b - 1
	hx = Fn7606(m, br)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		by = br
		bz = S
		bA = bo
		bB = bp
		bC = 0
		goto e
	}
	dl = hx
	goto cQ
cR:
	hA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bs = hA
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn7610(m, bs)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hC = m.G1
	if hC == dm {
		by = bs
		bz = S
		bA = bo
		bB = bp
		bC = dm
		goto e
	}
	goto cU
cV:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dn = b6 + 16
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+1)))
	if hE&32 != 0 {
		goto c7
	}
	do = dn
c8:
	if bn != 0 {
		goto c9
	}
	dp = E + 8
da:
	hG = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	bt = hG
	bu = do
	bv = dp
	goto cW
c7:
	hF = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = hF
	goto c8
c9:
	dp = 0
	goto da
cX:
	m.StepsLeft = b - 1
	hI = Fn3281(m, bu, bt, bv, 0, S, 7)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		by = bt
		bz = S
		bA = bu
		bB = bv
		bC = 2
		goto e
	}
	ai = hI
	goto cY
cZ:
	b7 = S
	goto c0
c1:
	if b7 != 0 {
		bx = ai
		goto p
	}
	if ai != 2 {
		bx = ai
		goto p
	}
	hM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bw = hM
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn3286(m, bw)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		by = bw
		bz = b7
		bA = bu
		bB = bv
		bC = 3
		goto e
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.G0 = E + 16
	if bx == 2 {
		goto db
	}
	dq = bx
dc:
	dr = dq
	goto q
db:
	dq = 1
	goto dc
aw:
	aj = bD
	goto ax
ay:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(g == 8) != 0 {
		goto dd
	}
	dt = ag
de:
	ak = dt
	goto az
dd:
	m.StepsLeft = b - 1
	h4 = Fn5901(m, v)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		h = c
		i = aj
		j = r
		k = D
		l = ag
		n = v
		o = q
		p = 8
		goto a
	}
	dt = h4
	goto de
aA:
	if 64 <= uint32(ak) {
		dC = c
		dD = aj
		dE = r
		dF = D
		dG = ak
		dH = v
		goto a3
	}
	du = ak << 23
	dv = du
	dw = D | du
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bE
	bG = base.B2i32(al != 2)
	goto aE
aF:
	if bG != 0 {
		bH = c + 36
		goto aG
	}
	dA = bG
	bI = 448
	bJ = 1
	goto aL
aH:
	m.StepsLeft = b - 1
	ia = Fn8313(m, al, bH)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		h = c
		i = bH
		j = r
		k = bE
		l = b8
		n = bF
		o = q
		p = 9
		goto a
	}
	b9 = ia
	goto aI
aJ:
	dy = b8
	dz = bE
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bJ
	*(*uint16)(unsafe.Add(a, uint32(c)+60)) = uint16(bI)
	iI = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = iK
	bK = c + 8
	goto aN
aO:
	m.StepsLeft = b - 1
	ih = Fn8310(m, bN, bK, bO)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		h = c
		i = bK
		j = r
		k = bJ
		l = bI
		n = bF
		o = q
		p = 10
		goto a
	}
	ca = ih
	goto aP
aQ:
	m.G0 = c - -64
	m.StepsLeft = b
	return ca
aS:
	il = *(*int32)(unsafe.Add(a, _consts[17]))
	bL = il
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3993(m, bL, 16884059, 0)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		h = bL
		i = cb
		j = cc
		k = cd
		l = ce
		n = cf
		o = q
		p = 11
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	iq = *(*int32)(unsafe.Add(a, _consts[17]))
	bM = iq
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3993(m, bM, 16884059, 0)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		h = bM
		i = cg
		j = ch
		k = ci
		l = cj
		n = ck
		o = q
		p = 12
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	iv = *(*int32)(unsafe.Add(a, _consts[17]))
	cl = iv
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3993(m, cl, 16884059, 0)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		h = cl
		i = dD
		j = dE
		k = dF
		l = dG
		n = dH
		o = q
		p = 13
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, db, dc, dd, de, df, P, dg, dh, di, dj, dk, i, Q, aT, ao int32
	var bH, dl, dm, dn, do, dp, dq, dr, j, ds, dt, bI, du, bJ, ap, aq int32
	var dv, bK, bL, dw, bM, R, S, dx, bN, T, A, U, bO, dy, aU, bP int32
	var V, W, bQ, dz, aV, c, X, dA, dB, bR, bS, dC, bT, Y, Z, dD int32
	var bU, dE, bV, bW, dF, dG, v, dH, dI, aW, bX, aX, bY, bZ, b0, b1 int32
	var b2, I, dJ, aY, dK, aZ, ar, dL, b3, dM, b4, dN, a0, dO, b5, B int32
	var aa, dP, b6, dQ, dR, as, dS, b7, dT, dU, w, ab, at, a1, dV, a2 int32
	var b8, a3, b9, dW, au, dX, a4, dY, dZ, ca, d0, d1, d2, cb, h, ac int32
	var d3, cc, d4, a5, d5, d6, d7, d8, d9, av, ea, eb, ec, ed, a6, aw int32
	var cd, ce, ee, ef, eg, eh, ei, ej, ek, cf, el, em, a7, a8, ax, en int32
	var cg, eo, ep, ch, eq, er, ci, es, et, eu, ev, ew, ex, ay, ey, ez int32
	var eA, cj, ck, eB, ad, eC, cl, cm, a9, az, eD, cn, eE, eF, eG, eH int32
	var eI, eJ, eK, aA, eL, eM, eN, eO, eP, eQ, eR, eS, co, cp, eT, eU int32
	var cq, eV, eW, eX, eY, eZ, e0, cr, e1, e2, e3, e4, e5, cs, e6, r int32
	var e7, e8, e9, ba, fa, fb, fc, C, fd, fe, ff, fg, fh, fi, fj, fk int32
	var J, fl, fm, fn, fo, fp, fq, fr, ct, fs, ft, fu, cu, fv, fw, fx int32
	var fy, fz, fA, cv, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var aB, fN, fO, fP, fQ, aC, ae, af, aD, fR, fS, fT, fU, fV, fW, fX int32
	var aE, fY, cw, fZ, f0, D, f1, f2, aF, f3, f4, cx, f5, K, f6, cy int32
	var f7, f8, E, f9, cz, bb, aG, ga, gb, gc, gd, ge, gf, bc, bd, be int32
	var bf, bg, gg, gh, gi, gj, gk, gl, aH, gm, gn, gp, cA, gq, x, gr int32
	var gs, bh, gt, bi, cB, bj, cC, gu, aI, gv, bk, gw, gx, cD, gy, gz int32
	var gA, aJ, aK, gB, gC, gD, bl, gE, y, z, q, gF, gG, gH, bm, cE int32
	var cF, gI, gJ, gK, cG, cH, gL, aL, aM, gM, cI, gN, gO, s, gP, aN int32
	var gQ, cJ, aO, gR, bn, gS, gT, bo, gU, bp, gV, bq, gW, gX, gY, gZ int32
	var g0, L, g1, g2, g3, g4, g5, g6, aP, aQ, br, aR, bs, cK, g7, ag int32
	var g8, g9, ha, hb, hc, hd, he, bt, hf, cL, bu, hg, hh, t, hi, hj int32
	var cM, ah, hk, bv, bw, cN, hl, bx, cO, hm, cP, hn, ho, cQ, cR, cS int32
	var cT, hp, hq, hr, hs, ht, hu, N, hv, hw, hx, cU, hy, cV, u, hz int32
	var cW, hA, hB, by, cX, aS, bz, bA, hC, hD, hE, hF, hG, hH, cY, hI int32
	var hJ, bB, bC, hK, hL, hM, hN, hO, hP, hQ, hR, cZ, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, c0, h0, h1, h2, h3, h4, F, c1, ai, O, h5, G int32
	var h6, aj, H, ak, c2, h7, bD, c3, al, am, c4, h8, c5, c6, c7, c8 int32
	var e, d, f, g, h9, c9, bE, bF, da, ia, ib, ic, k, l, n, o int32
	var p, id, ie, ig, ih, ii, ij, an, ik, il, im int32
	bG = 0
	db = m.G1
	if db == 2 {
		goto w
	}
	i = l0
	Q = l1
	aT = l2
	ao = l3
	bH = bG
x:
	dl = m.G1
	if dl == 2 {
		goto y
	}
	j = bG
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	ap = Q
	aq = bH
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	aV = ap
	c = aT
	X = ao
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	Y = aV
	Z = X
F:
	dD = m.G1
	if Z != 0 {
		goto G
	}
	bU = 1
H:
	if bU != 0 {
		goto I
	}
	b2 = Y
	I = Z
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	h = i
	ac = b2
L:
	d3 = m.G1
	if ac != 0 {
		goto M
	}
	cc = 1
N:
	if cc != 0 {
		goto O
	}
	a9 = ac
	az = I
P:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 2) != 0 {
		goto Q
	}
	r = a9
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
	ba = az
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(j == 4) != 0 {
		goto U
	}
	C = ba
V:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
	x = r
Z:
	gr = m.G1
	if gr == 0 {
		goto aa
	}
	aK = C
ab:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
	bl = h
ad:
	gE = m.G1
	if gE == 0 {
		e = bl
		d = x
		f = c
		g = aK
		goto a
	}
	y = bl
	z = x
	q = aK
d:
	gF = m.G1
	if gF == 0 {
		goto ae
	}
	aM = y
af:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(j == 8) != 0 {
		goto ag
	}
	s = aM
ah:
	gP = m.G1
	if gP != 0 {
		goto ai
	}
	aN = base.B2i32(s == 0)
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	aO = aN
al:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(j == 9) != 0 {
		goto am
	}
	bo = aO
an:
	gU = m.G1
	if gU == 0 {
		u = bo
		goto ao
	}
	bp = bo
ap:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(j == 10) != 0 {
		goto aq
	}
	cV = bp
ar:
	u = cV
ao:
	hz = m.G1
	if hz == 0 {
		goto as
	}
	bA = q
at:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 11) != 0 {
		goto au
	}
av:
	h4 = m.G1
	if h4 == 0 {
		goto aw
	}
	F = s
	c1 = u
	ai = c
	O = bA
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	c5 = F
	c6 = c1
	c7 = ai
	c8 = O
az:
	e = c5
	d = c6
	f = c7
	g = c8
a:
	h9 = m.G1
	if h9 == 0 {
		goto aA
	}
	c9 = e
	bE = d
	bF = f
	da = g
aB:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(j == 12) != 0 {
		goto aC
	}
aD:
	ic = m.G1
	if ic == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	di = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = dg
	Q = dk
	aT = dh
	ao = di
	bH = dj
	goto x
b:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = p
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aq
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 20
	m.StepsLeft = b
	return 0
y:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	j = dr
	goto z
A:
	dt = m.G0
	bI = dt - 16
	m.G0 = bI
	if Q&1 != 0 {
		goto aF
	}
	du = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bJ = du
aG:
	ap = base.B2i32(bJ&2 == 0)
	aq = bI
	goto B
aF:
	bJ = int32(uint32(Q) >> 4)
	goto aG
C:
	if ap != 0 {
		F = i
		c1 = ap
		ai = aT
		O = ao
		goto ax
	}
	bK = 4
	bL = i + bK
	dw = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dw - bK
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(bM)))
	if S == 2 {
		e = i
		d = R
		f = S
		g = ao
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[88]))
	bN = base.B2i32(dx != S)
	if bN != 0 {
		aV = base.B2i32(S&255 == 14)
		c = S
		X = bN
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+16)))
	A = *(*int32)(unsafe.Add(a, uint32(T)))
	U = A & 2147418113
	if U == 858980353 {
		e = T
		d = R
		f = U
		g = A
		goto a
	}
	if U == 1145307137 {
		e = T
		d = R
		f = U
		g = A
		goto a
	}
	if A&2 == 0 {
		goto aH
	}
	V = T
	W = U
aI:
	if W == 858980353 {
		e = V
		d = R
		f = W
		g = A
		goto a
	}
	bQ = base.B2i32(W == 1145307137)
	if W == 1145307137 {
		e = V
		d = R
		f = bQ
		g = A
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V-4)))
	e = V
	d = dz
	f = bQ
	g = A
	goto a
aH:
	bO = T
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bO-4)))
	aU = dy & -4
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bP&2 == 0 {
		bO = aU
		goto aJ
	}
	V = aU
	W = bP & 2147418113
	goto aI
E:
	if aV == 0 {
		goto aK
	}
aL:
	bT = *(*int32)(unsafe.Add(a, _consts[89]))
	Y = bT
	Z = base.B2i32(bT == 0)
	goto F
aK:
	dB = base.B2i32(c == 0)
	if c == 0 {
		y = i
		z = dB
		q = X
		goto d
	}
	bR = c & 3
	if bR != 0 {
		y = i
		z = bR
		q = X
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = base.B2i32(bS&31 != 20)
	if bS&31 != 20 {
		y = i
		z = dC
		q = X
		goto d
	}
	goto aL
G:
	bU = dD
	goto H
I:
	dE = m.G1
	bV = 0
	if base.B2i32(dE == bV)|base.B2i32(j == bV) != 0 {
		goto aM
	}
	v = Y
aN:
	dH = m.G1
	if dH == 0 {
		goto aO
	}
	b0 = v
	b1 = Z
aP:
	b2 = b0
	I = b1
	goto J
aM:
	bW = 0
	m.StepsLeft = b - 1
	dF = Fn8618(m, Y, 3425, bW)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		k = i
		l = Y
		n = c
		o = Z
		p = bW
		goto b
	}
	v = dF
	goto aN
aO:
	dI = base.B2i32(v == 0)
	if v == 0 {
		y = i
		z = v
		q = dI
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aW == 0 {
		y = i
		z = v
		q = aW
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = base.B2i32(bX&15 == 7)
	if bX&15 == 7 {
		y = i
		z = v
		q = aX
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bZ = base.B2i32(bY&16 == 0)
	if bY&16 == 0 {
		y = i
		z = bZ
		q = aX
		goto d
	}
	b0 = bZ
	b1 = aX
	goto aP
K:
	aY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dK&2 == 0 {
		goto aQ
	}
	b5 = aY
aR:
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b5-8)))
	if aa == B {
		w = B
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch int32(uint32(dP)>>12)&31 - 1 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
		w = B
	case 5:
		goto aU
	}
c:
	ab = w
f:
	if ab == 0 {
		goto aV
	}
	at = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if at == 2 {
		goto aW
	}
	a1 = 0
	dV = m.G0
	a2 = dV - 16
	m.G0 = a2
	b8 = *(*int32)(unsafe.Add(a, _consts[47]))
	if b8 == a1 {
		goto aX
	}
	au = b8
aY:
	if au != 0 {
		goto aZ
	}
a0:
	a4 = au
m:
	m.StepsLeft = b - 1
	dY = Fn4448(m, a4)
	a = m.M
	b = m.StepsLeft
	ca = dY
a1:
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if d0 != 0 {
		goto a2
	}
	cb = 0
a3:
	m.G0 = a2 + 16
	h = at
	ac = cb
	goto L
aQ:
	aZ = aY
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aZ-8)))
	if ar == 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch int32(uint32(dL)>>12)&31 - 1 {
	case 0:
		w = ar
		goto c
	default:
	case 5:
		goto a5
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(aZ-4)))
	a0 = dN & -4
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if dO&2 == 0 {
		aZ = a0
		goto a4
	}
	b5 = a0
	goto aR
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dM&15 != 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	if b4 != 0 {
		w = b4
		goto c
	}
	goto g
aT:
	as = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if as == 0 {
		w = B
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(as)))
	switch int32(uint32(dS)>>12)&31 - 1 {
	case 0:
		goto a6
	default:
		w = B
		goto c
	case 5:
		goto a7
	}
aS:
	ab = aa
	goto f
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if dQ&15 != 0 {
		w = B
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	ab = dR
	goto f
a6:
	w = as
	goto c
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(as+8)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if dT&15 != 0 {
		w = B
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	ab = dU
	goto f
aV:
	e = i
	d = c
	f = c
	g = I
	goto a
aW:
	e = at
	d = c
	f = c
	g = I
	goto a
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(au+328)))
	ca = dZ
	goto a1
aX:
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	if a3 == 0 {
		a4 = a1
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if b9 == 0 {
		a4 = a1
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	au = dW
	goto aY
aZ:
	dX = *(*int32)(unsafe.Add(a, _consts[59]))
	if dX == 0 {
		goto a8
	}
	goto a0
a2:
	d1 = *(*int32)(unsafe.Add(a, uint32(at&-65536)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+36)))
	cb = base.B2i32(ca != d2)
	goto a3
M:
	cc = d3
	goto N
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 1) != 0 {
		goto a9
	}
	ad = ac
ba:
	eC = m.G1
	if eC == 0 {
		goto bb
	}
	cm = I
bc:
	a9 = ad
	az = cm
	goto P
a9:
	a5 = 0
	d5 = m.G1
	if d5 == 2 {
		goto bd
	}
	a6 = h
	aw = c
	cd = a5
	ce = a5
be:
	ee = m.G1
	if ee == 2 {
		goto bf
	}
	cf = a5
bg:
	el = m.G1
	if el == 0 {
		goto bh
	}
	a8 = cd
	ax = ce
bi:
	en = m.G1
	cg = 0
	if base.B2i32(en == cg)|base.B2i32(cf == cg) != 0 {
		goto bj
	}
	ch = aw
bk:
	eq = m.G1
	if eq == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ck = 1
	eB = m.G1
	if eB == ck {
		k = h
		l = ac
		n = c
		o = I
		p = ck
		goto b
	}
	ad = cj
	goto ba
bd:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	eb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+12))
	a6 = ea
	aw = eb
	cd = ed
	ce = ec
	goto be
bm:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a8
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	cj = 0
	goto n
bf:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cf = ek
	goto bg
bh:
	em = m.G0
	a7 = em - 16
	m.G0 = a7
	a8 = a7 + 12
	ax = a7
	goto bi
bj:
	m.StepsLeft = b - 1
	eo = Fn4759(m, a6, aw, a8)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bm
	}
	ch = eo
	goto bk
bl:
	er = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.G0 = ax + 16
	if ch != 0 {
		goto bn
	}
	ci = 2
bo:
	cj = ci
	goto n
bn:
	ci = er
	goto bo
bb:
	cl = base.B2i32(ad != 2)
	if ad != 2 {
		e = h
		d = ad
		f = c
		g = cl
		goto a
	}
	cm = cl
	goto bc
Q:
	cn = 2
	eE = m.G1
	if eE == cn {
		goto bp
	}
	aA = cn
bq:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto br
	}
	co = 0
bs:
	if base.B2i32(eL == 0)|base.B2i32(co == 0) != 0 {
		goto bt
	}
	cq = aA
bu:
	eV = m.G1
	if eV == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e6 = m.G1
	if e6 == 1 {
		k = h
		l = a9
		n = c
		o = az
		p = 2
		goto b
	}
	r = cs
	goto R
bp:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aA = eK
	goto bq
bw:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cp
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + cr
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aA
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + cr
	cs = 0
	goto o
br:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	co = eS
	goto bs
bt:
	cp = 0
	m.StepsLeft = b - 1
	eT = Fn3063(m, cp, aA)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bw
	}
	cq = eT
	goto bu
bv:
	cs = cq
	goto o
S:
	m.StepsLeft = b - 1
	e8 = Fn3077(m, r, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		k = h
		l = r
		n = c
		o = az
		p = 3
		goto b
	}
	ba = e8
	goto T
U:
	m.StepsLeft = b - 1
	fb = Fn3077(m, r, h)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = h
		l = r
		n = c
		o = ba
		p = 4
		goto b
	}
	C = fb
	goto V
W:
	fe = m.G1
	if fe == 2 {
		goto bx
	}
	J = r
by:
	fl = m.G1
	if fl == 2 {
		goto bz
	}
	ct = 0
bA:
	fs = m.G1
	if fs == 0 {
		goto bB
	}
bC:
	fu = m.G1
	cu = 0
	if base.B2i32(fu == cu)|base.B2i32(ct == cu) != 0 {
		goto bD
	}
e:
	fG = m.G1
	if fG == 1 {
		k = h
		l = r
		n = c
		o = C
		p = 5
		goto b
	}
	goto X
bx:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	J = fk
	goto by
bE:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cv = 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + cv
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = J
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cv
	goto e
bz:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	ct = fr
	goto bA
bB:
	if J == 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ft&8 != 0 {
		goto e
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn8431(m, J)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bE
	}
	goto e
Y:
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	aC = 4701
	ae = r
	af = -1
	aD = 1
bG:
	fR = m.G1
	if fR == 2 {
		goto bH
	}
	aE = 0
bI:
	fY = m.G1
	cw = 0
	if base.B2i32(fY == cw)|base.B2i32(aE == cw) != 0 {
		goto bJ
	}
	D = aD
bK:
	f1 = m.G1
	if f1 == 0 {
		goto bL
	}
	aF = aC
bM:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aE == 1) != 0 {
		goto bN
	}
	K = ae
bO:
	f6 = m.G1
	if f6 == 0 {
		goto bP
	}
	bb = aF
	aG = af
bQ:
	ga = m.G1
	if ga == 0 {
		goto bR
	}
bS:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aE == 2) != 0 {
		goto bT
	}
h:
	gd = m.G1
	if gd == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gq = m.G1
	if gq == 1 {
		k = h
		l = r
		n = c
		o = C
		p = 6
		goto b
	}
	x = cA
	goto Z
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aB)))
	fO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = fN
	ae = fO
	af = fQ
	aD = fP
	goto bG
i:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bg
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bc
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = be
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	cA = 0
	goto p
bH:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aE = fX
	goto bI
bJ:
	m.StepsLeft = b - 1
	fZ = Fn6413(m, aC, ae, aD, af)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bc = aC
		bd = ae
		be = af
		bf = aD
		bg = 0
		goto i
	}
	D = fZ
	goto bK
bL:
	f2 = *(*int32)(unsafe.Add(a, _consts[91]))
	aF = f2
	goto bM
bN:
	m.StepsLeft = b - 1
	f4 = Fn4473(m, aF, 32, 18074496)
	a = m.M
	b = m.StepsLeft
	cx = 1
	f5 = m.G1
	if f5 == cx {
		bc = aF
		bd = ae
		be = af
		bf = D
		bg = cx
		goto i
	}
	K = f4
	goto bO
bP:
	cy = K + 20
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if f7&1 == 0 {
		goto bV
	}
	E = cy
bW:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(f9)
	cz = E + 24
	*(*int32)(unsafe.Add(a, uint32(E+8))) = cz
	*(*int64)(unsafe.Add(a, uint32(cz))) = 44667633799
	*(*int64)(unsafe.Add(a, uint32(E+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(E+12))) = D
	bb = base.B2i32(D == 0)
	aG = E
	goto bQ
bV:
	f8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	E = f8
	goto bW
bR:
	if bb != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4467(m, K, D)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bc = bb
		bd = K
		be = aG
		bf = D
		bg = 2
		goto i
	}
	goto h
bU:
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	gf = ge | 512
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(gf)
	cA = K
	goto p
aa:
	if h == 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	if h&3 != 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gs&8 != 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	bh = 0
	gt = m.G0
	bi = gt - 16
	m.G0 = bi
	cB = *(*int32)(unsafe.Add(a, _consts[47]))
	if cB == bh {
		goto bX
	}
	aI = cB
bY:
	if aI != 0 {
		goto bZ
	}
b0:
	bk = aI
q:
	m.StepsLeft = b - 1
	gw = Fn4448(m, bk)
	a = m.M
	b = m.StepsLeft
	cD = gw
b1:
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if gy != 0 {
		goto b2
	}
	aJ = 0
b3:
	m.G0 = bi + 16
	if aJ != 0 {
		e = h
		d = x
		f = c
		g = aJ
		goto a
	}
	aK = aJ
	goto ab
b4:
	gx = *(*int32)(unsafe.Add(a, uint32(aI+328)))
	cD = gx
	goto b1
bX:
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bj
	if bj == 0 {
		bk = bh
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if cC == 0 {
		bk = bh
		goto q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	aI = gu
	goto bY
bZ:
	gv = *(*int32)(unsafe.Add(a, _consts[59]))
	if gv == 0 {
		goto b4
	}
	goto b0
b2:
	gz = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+36)))
	aJ = base.B2i32(cD != gA)
	goto b3
ac:
	m.StepsLeft = b - 1
	gC = Fn4775(m, h, c, x)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = h
		l = x
		n = c
		o = aK
		p = 7
		goto b
	}
	bl = gC
	goto ad
ae:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	if gG&31 != 12 {
		goto j
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bm = gH & -2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 18074496 {
		cF = 6
		goto b6
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bm+52)))
	if cE != 0 {
		bm = cE
		goto b5
	}
j:
	cF = 0
b6:
	if cF != 0 {
		goto b7
	}
	if c == 0 {
		goto r
	}
	if c&3 != 0 {
		goto r
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aL = gI
k:
	aM = aL
	goto af
b7:
	e = y
	d = c
	f = c
	g = q
	goto a
r:
	switch c {
	case 0:
		cH = 18725124
		goto b8
	default:
	case 2:
		goto b9
	case 6:
		goto ca
	}
	if c&1 != 0 {
		goto cb
	}
	cG = 18726620
cc:
	cH = cG
b8:
	gL = *(*int32)(unsafe.Add(a, uint32(cH)))
	aL = gL
	goto k
ca:
	gK = *(*int32)(unsafe.Add(a, _consts[92]))
	aL = gK
	goto k
b9:
	gJ = *(*int32)(unsafe.Add(a, _consts[93]))
	aL = gJ
	goto k
cb:
	cG = 18725052
	goto cc
ag:
	cI = 1
	m.StepsLeft = b - 1
	gN = Fn8636(m, aM, 3425, 0, cI)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == cI {
		k = aM
		l = z
		n = c
		o = q
		p = 8
		goto b
	}
	s = gN
	goto ah
ai:
	aN = z
	goto aj
ak:
	if aN != 0 {
		bp = aN
		goto ap
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cJ
	aO = cJ
	goto al
am:
	bn = 0
	m.StepsLeft = b - 1
	gS = Fn8643(m, aO, c, 3425, bn, bn, s, bn)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		k = s
		l = aO
		n = c
		o = q
		p = 9
		goto b
	}
	bo = gS
	goto an
aq:
	bq = 0
	gW = m.G1
	if gW == 2 {
		goto cd
	}
	aP = c
	aQ = 12
	br = 16907774
	aR = 3425
	bs = bq
	cK = bq
ce:
	g7 = m.G1
	if g7 != 0 {
		goto cf
	}
	ag = 2
cg:
	g8 = m.G1
	if g8 == 2 {
		goto ch
	}
	bt = bq
ci:
	hf = m.G1
	cL = 0
	if base.B2i32(hf == cL)|base.B2i32(bt == cL) != 0 {
		goto cj
	}
	t = bs
ck:
	hi = m.G1
	if hi == 0 {
		goto cl
	}
	bx = aQ
	cO = ag
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(bt == 1) != 0 {
		goto cn
	}
co:
	ho = m.G1
	if ho == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hy = m.G1
	if hy == 1 {
		k = s
		l = bp
		n = c
		o = q
		p = 10
		goto b
	}
	cV = cU
	goto ar
t:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cR
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	cU = 0
	goto s
cd:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 24
	g0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(L)))
	g2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aP = g1
	aQ = g2
	br = g3
	aR = g4
	bs = g5
	cK = g6
	goto ce
cf:
	ag = cK
	goto cg
ch:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	bt = he
	goto ci
cj:
	bu = 0
	m.StepsLeft = b - 1
	hg = Fn8762(m, aP, aR, bu, bu)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		cQ = aQ
		cR = ag
		cS = bs
		cT = bu
		goto t
	}
	t = hg
	goto ck
cl:
	switch t - 2 {
	case 0, 8:
		cN = ag
		goto cq
	default:
	}
	if t == 0 {
		goto u
	}
	if t&3 != 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(t)))
	bv = ag
	bw = hj & 31
v:
	if bw != aQ {
		goto cr
	}
	cN = t
cq:
	cU = cN
	goto s
cr:
	m.StepsLeft = b - 1
	hl = Fn7947(m, aR)
	a = m.M
	b = m.StepsLeft
	bx = hl
	cO = bv
	goto cm
u:
	cM = 1
	ah = base.I32_rotl(t, int32(31))
	if base.B2i32(uint32(ah) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ah)%32))&cM) == 0 {
		bv = ah
		bw = t&cM | 20
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[94])))
	bv = ah
	bw = hk
	goto v
cn:
	m.StepsLeft = b - 1
	Fn4040(m, aP, br, bx, t)
	a = m.M
	b = m.StepsLeft
	cP = 1
	hn = m.G1
	if hn == cP {
		cQ = bx
		cR = cO
		cS = t
		cT = cP
		goto t
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cW = base.B2i32(u == 2)
	if cW == 0 {
		goto cs
	}
	bz = cW
ct:
	if s != 0 {
		c9 = s
		bE = u
		bF = c
		da = bz
		goto aB
	}
	bA = bz
	goto at
cs:
	if u == 0 {
		goto l
	}
	if u&3 != 0 {
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if hA&31 != 12 {
		goto l
	}
	hB = *(*int32)(unsafe.Add(a, uint32(u+16)))
	by = hB & -2
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == 18074496 {
		aS = 6
		goto cv
	}
	cX = *(*int32)(unsafe.Add(a, uint32(by+52)))
	if cX != 0 {
		by = cX
		goto cu
	}
l:
	aS = 0
cv:
	if aS != 0 {
		e = s
		d = u
		f = c
		g = aS
		goto a
	}
	bz = aS
	goto ct
au:
	hD = m.G1
	if hD == 2 {
		goto cw
	}
	bB = c
	bC = 16907774
cx:
	hK = m.G1
	hL = m.G1
	if hL == 2 {
		goto cy
	}
	cZ = 0
cz:
	if base.B2i32(hK == 0)|base.B2i32(cZ == 0) != 0 {
		goto cA
	}
cB:
	hT = m.G1
	if hT == 0 {
		goto cC
	}
cD:
	h3 = m.G1
	if h3 == 1 {
		k = s
		l = u
		n = c
		o = bA
		p = 11
		goto b
	}
	goto av
cw:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 8
	hH = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(cY)))
	hJ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	bB = hI
	bC = hJ
	goto cx
cE:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bB
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bC
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 8
	goto cD
cy:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	cZ = hR
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn4037(m, bB, bC, 16863268)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if ai != 0 {
		goto cF
	}
	G = 0
	h6 = base.B2i32(O == G)
	if O == G {
		e = F
		d = G
		f = h6
		g = O
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F+16)))
	H = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = H & 2147418113
	if ak == 858980353 {
		e = aj
		d = G
		f = ak
		g = H
		goto a
	}
	if ak == 1145307137 {
		e = aj
		d = G
		f = ak
		g = H
		goto a
	}
	if H&2 == 0 {
		goto cG
	}
	al = aj
	am = ak
cH:
	if am == 858980353 {
		e = al
		d = G
		f = am
		g = H
		goto a
	}
	c4 = base.B2i32(am == 1145307137)
	if am == 1145307137 {
		e = al
		d = G
		f = c4
		g = H
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(al-4)))
	c5 = al
	c6 = h8
	c7 = c4
	c8 = H
	goto az
cF:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = ai
	e = F
	d = F + 12 | 1
	f = ai
	g = O
	goto a
cG:
	c2 = aj
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c2-4)))
	bD = h7 & -4
	c3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c3&2 == 0 {
		c2 = bD
		goto cI
	}
	al = bD
	am = c3 & 2147418113
	goto cH
aA:
	m.G0 = aq + 16
	m.StepsLeft = b
	return d
aC:
	m.StepsLeft = b - 1
	Fn4040(m, bF, 16907774, 16907277, bE)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		k = c9
		l = bE
		n = bF
		o = da
		p = 12
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, eQ, eR, eS, eT, eU, q, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, N, X, C, c1, Y, v, c2, w, x, y, z, A, e7 int32
	var e8, e9, fa, fb, fc, fd, e, fe, ff, c3, al, D, fg, c4, c5, bR int32
	var fh, bS, c6, aK, Z, aL, fi, aa, fj, fk, c7, fl, fm, bT, c8, fn int32
	var c9, fo, fp, aM, aN, fq, bU, am, fr, bV, da, fs, ft, bW, db, fu int32
	var fv, bX, dc, fw, fx, dd, aO, bY, bZ, de, fy, fz, O, b0, b1, fA int32
	var df, aP, fB, fC, fD, fE, fF, an, fG, fH, fI, fJ, fK, ao, ab, dg int32
	var dh, b2, fL, fM, fN, fO, fP, fQ, fR, aQ, fS, fT, di, fU, fV, b3 int32
	var I, fW, aR, fX, dj, fY, fZ, aS, f0, f1, aT, f2, f3, dk, f4, b4 int32
	var f5, f6, f7, b5, b6, b7, f8, dl, f9, ga, gb, b8, b9, ca, cb, cc int32
	var gc, gd, ge, gf, gg, gh, ap, gi, gj, gk, gl, gm, gn, dm, aq, ac int32
	var aU, gp, dn, do, gq, cd, dp, gr, ad, gs, ce, aV, gt, dq, gu, dr int32
	var gv, cf, gw, ds, P, ar, gx, dt, gy, gz, aW, gA, du, gB, gC, E int32
	var ae, dv, gD, dw, c, cg, aX, gE, dx, gF, gG, aY, gH, dy, dz, ch int32
	var ci, cj, ck, cl, r, cm, gI, gJ, aZ, gK, cn, gL, gM, gN, gO, gP int32
	var co, gQ, gR, gS, s, dA, dB, gT, gU, gV, gW, gX, gY, gZ, as, g0 int32
	var g1, dC, cp, at, g2, g3, dD, dE, dF, a0, g4, dG, g5, g6, cq, g7 int32
	var af, dH, g8, dI, g9, Q, au, ha, hb, dJ, hc, a1, hd, cr, a2, he int32
	var hf, hg, dK, cs, dL, hh, ct, dM, hi, hj, cu, hk, hl, hm, a3, a4 int32
	var a5, hn, ho, hp, hq, hr, hs, cv, ht, hu, hv, dN, hw, d, hx, dO int32
	var J, cw, av, aw, K, F, hy, dP, hz, hA, a6, hB, hC, a7, hD, dQ int32
	var hE, hF, ax, hG, dR, dS, ag, dT, hH, a8, hI, hJ, R, cx, dU, dV int32
	var dW, dX, a9, ba, bb, bc, hK, cy, hL, hM, hN, hO, hP, bd, hQ, hR int32
	var hS, hT, ah, be, cz, dY, hU, hV, hW, hX, hY, hZ, h0, cA, h1, cB int32
	var h2, bf, bg, dZ, h3, d0, h4, bh, cC, h5, d1, h6, h7, cD, h8, h9 int32
	var cE, ia, d2, ib, ic, d3, d4, d5, id, ie, ig, ih, ii, ij, bi, ik int32
	var il, im, in, io, B, ay, d6, cF, ip, iq, bj, ir, cG, cH, d7, d8 int32
	var cI, ai, is, cJ, it, iu, iv, iw, ix, d9, iy, iz, ea, eb, iA, iB int32
	var iC, iD, iE, iF, iG, ec, iH, iI, ed, iJ, bk, bl, iK, iL, ee, bm int32
	var iM, ef, iN, iO, eg, cK, iP, iQ, iR, iS, iT, iU, iV, eh, iW, iX int32
	var iY, ei, iZ, G, i0, i1, ej, i2, ek, aj, bn, i3, bo, i4, i5, bp int32
	var az, aA, i6, i7, i8, bq, i9, el, ja, em, en, ak, br, bs, bt, eo int32
	var jb, ep, bu, bv, bw, bx, by, jc, cL, eq, cM, L, S, T, U, V int32
	var jd, je, jf, jg, jh, ji, jj, jk, bz, jl, jm, jn, jo, jp, jq, jr int32
	var js, er, es, jt, ju, et, jv, jw, jx, jy, jz, jA, eu, jB, jC, jD int32
	var jE, jF, ev, jG, aB, jH, ew, jI, jJ, ex, jK, bA, ey, cN, bB, jL int32
	var jM, bC, bD, bE, bF, bG, bH, bI, bJ, jN, cO, jO, jP, jQ, jR, jS int32
	var bK, jT, jU, jV, jW, W, bL, ez, cP, jX, jY, jZ, j0, j1, j2, j3 int32
	var cQ, j4, j5, bM, j6, eA, j7, j8, H, j9, cR, ka, kb, eB, kc, kd int32
	var eC, ke, eD, eE, eF, kf, kg, kh, ki, kj, kk, bN, kl, km, kn, cS int32
	var ko, eG, cT, cU, cV, cW, cX, cY, cZ, c0, bO, kp, bP, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, kq, kr, bQ, ks, kt, ku, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, kv, kw, kx, f, g, h, i, j, k, l, n, o int32
	var p, ky, kz, kA, kB, kC, kD, t, kE, kF, kG int32
	_ = f9
	u = 0
	eQ = m.G1
	if eQ == 2 {
		goto C
	}
	N = l0
	X = l1
	C = l2
	c1 = u
	Y = u
	v = u
	c2 = u
	w = u
	x = u
	y = u
	z = u
	A = u
D:
	e7 = m.G1
	if e7 == 2 {
		goto E
	}
	e = u
F:
	fe = m.G1
	if fe == 0 {
		goto G
	}
	al = c1
	D = c2
H:
	fg = m.G1
	if fg == 0 {
		goto I
	}
	bR = al
J:
	fh = m.G1
	if fh == 0 {
		goto K
	}
	aK = N
	Z = bR
	aL = Y
L:
	fi = m.G1
	if fi == 0 {
		goto M
	}
	b0 = aK
	b1 = aL
N:
	fA = m.G1
	df = 0
	if base.B2i32(fA == df)|base.B2i32(e == df) != 0 {
		goto O
	}
P:
	gm = m.G1
	if gm == 0 {
		goto Q
	}
	dm = Z
R:
	aq = b0
	ac = dm
	aU = b1
e:
	gp = m.G1
	if gp == 0 {
		goto S
	}
	c = aq
	cg = ac
	aX = aU
T:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	gG = m.G1
	if gG != 0 {
		goto W
	}
	aY = base.B2i32(c <= 0)
X:
	gH = m.G1
	if gH == 0 {
		goto Y
	}
	dy = z
Z:
	dz = aY
	ch = aX
	ci = v
	cj = w
	ck = x
	cl = y
	r = dy
	cm = A
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = m.G1
	if gI == 0 {
		goto ab
	}
	aZ = dz
ac:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 2) != 0 {
		goto ad
	}
	d = cl
ae:
	hx = m.G1
	if hx != 0 {
		goto af
	}
	dO = C
ag:
	J = dO
	cw = ch
	av = ci
	aw = cj
	K = ck
	F = cm
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	a6 = cw
aj:
	hB = m.G1
	if hB == 0 {
		goto ak
	}
	a7 = a6
al:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 4) != 0 {
		goto am
	}
	ax = a7
an:
	hG = m.G1
	if hG == 0 {
		goto ao
	}
	dS = av
ap:
	ag = ax
	dT = dS
aq:
	hH = m.G1
	if hH == 0 {
		goto ar
	}
	dV = J
	dW = dT
	dX = aw
as:
	a9 = dV
	ba = ag
	bb = dW
	bc = dX
n:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(e == 5) != 0 {
		goto at
	}
au:
	io = m.G1
	if io == 0 {
		goto av
	}
	B = a9
	ay = ba
	d6 = bb
	cF = bc
aw:
	ip = m.G1
	if ip == 0 {
		goto ax
	}
	bj = d6
ay:
	ir = m.G1
	if ir == 0 {
		goto az
	}
	cI = bj
	ai = cF
aA:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 6) != 0 {
		goto aB
	}
	G = K
aC:
	i0 = m.G1
	if i0 == 0 {
		goto aD
	}
	aj = cI
	bn = F
aE:
	i3 = m.G1
	if i3 == 0 {
		goto aF
	}
	bp = ai
	az = G
	aA = bn
aG:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(e == 7) != 0 {
		goto aH
	}
	bq = bp
aI:
	i9 = m.G1
	if i9 == 0 {
		goto aJ
	}
	em = aj
	en = bq
aK:
	ak = em
	br = en
	bs = az
	bt = aA
f:
	if ak != 0 {
		goto aL
	}
	eo = B + 16
aM:
	jb = m.G1
	if jb != 0 {
		goto aN
	}
	ep = eo
aO:
	bu = ak
	bv = br
	bw = bs
	bx = bt
	by = ep
o:
	jc = m.G1
	if jc == 0 {
		goto aP
	}
	eq = by
aQ:
	cM = eq
	L = ay
	S = bu
	T = bv
	U = bw
	V = bx
aR:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(e == 8) != 0 {
		goto aS
	}
	aB = cM
aT:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(e == 9) != 0 {
		goto aU
	}
	ex = aB
aV:
	jK = m.G1
	if jK == 0 {
		goto aW
	}
	cN = ex
	bB = r
aX:
	jL = m.G1
	if jL == 0 {
		goto aY
	}
	bC = cN
	bD = L
	bE = S
	bF = T
	bG = U
	bH = d
	bI = bB
	bJ = V
p:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(e == 10) != 0 {
		goto aZ
	}
	eG = bC
a0:
	cT = c
	cU = bD
	cV = bE
	cW = bF
	cX = bG
	cY = bH
	cZ = bI
	c0 = bJ
	bO = eG
q:
	kp = m.G1
	if kp == 0 {
		goto a1
	}
	bP = cT
	aC = bO
	aD = cU
	aE = cV
	aF = cW
	aG = cX
	aH = cY
	aI = cZ
	aJ = c0
g:
	kq = m.G1
	if kq == 0 {
		goto a2
	}
	bQ = bP
a3:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(e == 11) != 0 {
		goto a4
	}
a5:
	ku = m.G1
	if ku == 0 {
		goto a6
	}
	eH = bQ
	eI = aC
	eJ = aD
	eK = aE
	eL = aF
	eM = aG
	eN = aH
	eO = aI
	eP = aJ
a7:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(e == 12) != 0 {
		goto a8
	}
a9:
	kx = m.G1
	if kx == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 48
	eU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	eW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	N = eV
	X = e6
	C = eW
	c1 = eX
	Y = eY
	v = eZ
	c2 = e0
	w = e1
	x = e2
	y = e4
	z = e3
	A = e5
	goto D
a:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = p
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = o
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 48
	m.StepsLeft = b
	return 0
E:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	e = fd
	goto F
G:
	ff = m.G0
	c3 = ff - 16
	m.G0 = c3
	al = base.B2i32(C == 0)
	D = c3
	goto H
I:
	if al != 0 {
		bP = N
		aC = al
		aD = Y
		aE = v
		aF = w
		aG = x
		aH = y
		aI = z
		aJ = A
		goto g
	}
	if C&3 != 0 {
		bP = N
		aC = al
		aD = Y
		aE = v
		aF = w
		aG = x
		aH = y
		aI = z
		aJ = A
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	c5 = base.B2i32(c4&31 != 3)
	if c4&31 != 3 {
		bP = N
		aC = c5
		aD = Y
		aE = v
		aF = w
		aG = x
		aH = y
		aI = z
		aJ = A
		goto g
	}
	bR = c5
	goto J
K:
	if N != 0 {
		c = N
		cg = bR
		aX = Y
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bS
	c6 = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	aK = base.B2i32(c6 == -28)
	Z = bS
	aL = c6
	goto L
M:
	if aK != 0 {
		aq = aK
		ac = Z
		aU = aL
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aL+36)))
	fj = base.B2i32(aa == 0)
	if aa == 0 {
		aq = fj
		ac = Z
		aU = aa
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(fk+84))))
	fl = base.B2i32(c7&31 != 1)
	if c7&31 != 1 {
		aq = fl
		ac = Z
		aU = aa
		goto e
	}
	fm = m.G0
	bT = fm - 16
	m.G0 = bT
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = c8
	fn = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	m.StepsLeft = b - 1
	c9 = Fn8605(m, fn)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		goto bb
	}
	aM = 0
bc:
	m.G0 = bT + 16
	aN = 0
	fq = m.G0
	bU = fq - 16
	if 174 < uint32(aM) {
		goto bd
	}
	am = aM
be:
	if am == 0 {
		O = aN
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(fr) <= uint32(am) {
		O = aN
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = bV
	da = bV + 20
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bV+16))))
	if fs&1 == 0 {
		goto bf
	}
	bW = da
bg:
	db = int32(uint32(am) >> 9)
	fu = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(fu) <= uint32(db) {
		aO = aN
		goto r
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(fv+db<<2)))
	if bX == 0 {
		aO = aN
		goto r
	}
	dc = bX + 20
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bX+16))))
	if fw&1 != 0 {
		goto bh
	}
	fx = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = fx
bi:
	aO = dd + am&511<<3 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bU + 12
	bY = 0
	if aO == bY {
		O = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if bZ == 0 {
		O = bY
		goto c
	}
	de = bZ + 16
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+1)))
	if fy&32 == 0 {
		O = de
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(de)))
	O = fz
c:
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	b0 = O
	b1 = aa
	goto N
bb:
	fo = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+32)))
	aM = fp
	goto bc
bd:
	am = int32(uint32(aM) >> 4)
	goto be
bf:
	ft = *(*int32)(unsafe.Add(a, uint32(da)))
	bW = ft
	goto bg
bh:
	dd = dc
	goto bi
O:
	aP = 0
	fB = m.G1
	if fB == 2 {
		goto bj
	}
	ao = 16798468
	ab = D
	dg = aP
	dh = aP
	b2 = aP
bk:
	fL = m.G1
	if fL == 2 {
		goto bl
	}
	aQ = aP
bm:
	fS = m.G1
	if fS == 0 {
		goto bn
	}
	b3 = dg
	I = dh
bo:
	fW = m.G1
	if fW == 0 {
		goto bp
	}
	aR = b3
bq:
	fX = m.G1
	dj = 0
	if base.B2i32(fX == dj)|base.B2i32(aQ == dj) != 0 {
		goto br
	}
	aS = aR
bs:
	f0 = m.G1
	if f0 == 0 {
		goto bt
	}
	aT = b2
bu:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aQ == 1) != 0 {
		goto bv
	}
	b4 = ab
bw:
	f5 = m.G1
	if f5 == 0 {
		goto bx
	}
	b5 = ao
	b6 = b4
	b7 = aS
by:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(aQ == 2) != 0 {
		goto bz
	}
s:
	gb = m.G1
	if gb == 0 {
		goto bA
	}
t:
	gl = m.G1
	if gl == 1 {
		f = b0
		g = Z
		h = b1
		i = v
		j = w
		k = x
		l = y
		n = z
		o = A
		p = 0
		goto a
	}
	goto P
bj:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 20
	fF = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(an)))
	fH = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(an)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = fG
	ab = fK
	dg = fH
	dh = fI
	b2 = fJ
	goto bk
h:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = cc
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b8
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = cb
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 20
	goto t
bl:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	aQ = fR
	goto bm
bn:
	fT = m.G0
	di = fT - 16
	m.G0 = di
	m.StepsLeft = b - 1
	fU = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	b3 = base.B2i32(fV == 2)
	I = di
	goto bo
bp:
	if b3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab
	aR = I + 8
	goto bq
br:
	m.StepsLeft = b - 1
	fY = Fn8830(m, aR)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		b8 = ao
		b9 = ab
		ca = aR
		cb = b2
		cc = 0
		goto h
	}
	aS = fY
	goto bs
bt:
	f1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aT = f1
	goto bu
bv:
	m.StepsLeft = b - 1
	f3 = Fn4000(m, 0, aS, aT, ao, ab)
	a = m.M
	b = m.StepsLeft
	dk = 1
	f4 = m.G1
	if f4 == dk {
		b8 = ao
		b9 = ab
		ca = aS
		cb = aT
		cc = dk
		goto h
	}
	b4 = f3
	goto bw
bx:
	f6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b4
	f7 = *(*int32)(unsafe.Add(a, _consts[2]))
	b5 = f6
	b6 = f7
	b7 = I + 12
	goto by
bz:
	dl = 1
	m.StepsLeft = b - 1
	f9 = Fn8712(m, b5, b6, dl, b7)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == dl {
		b8 = b5
		b9 = b6
		ca = b7
		cb = aT
		cc = 2
		goto h
	}
	goto s
bA:
	m.G0 = I + 16
	goto t
Q:
	gn = *(*int32)(unsafe.Add(a, _consts[6]))
	dm = gn
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	dn = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+16)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if gq&128 != 0 {
		goto bB
	}
	ad = do
bC:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if gs&2 == 0 {
		goto bD
	}
	ds = ad
bE:
	P = 0
	ar = *(*int32)(unsafe.Add(a, uint32(ds-8)))
	if ar == P {
		E = P
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch int32(uint32(gx)>>12)&31 - 1 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
		E = P
	case 5:
		goto bH
	}
b:
	ae = E
i:
	if ae == 0 {
		eH = aq
		eI = ae
		eJ = ad
		eK = v
		eL = w
		eM = x
		eN = y
		eO = z
		eP = A
		goto a7
	}
	dv = ae + 16
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	dw = gD&240 | 10
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(dw)
	cT = dw
	cU = ad
	cV = v
	cW = w
	cX = x
	cY = y
	cZ = z
	c0 = A
	bO = 2
	goto q
bB:
	cd = dn + 44
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(cd)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if gr&128 != 0 {
		cd = cd + 28
		goto bI
	}
	ad = dp
	goto bC
bD:
	ce = ad
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ce-8)))
	if aV == 0 {
		goto j
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aV)))
	switch int32(uint32(gt)>>12)&31 - 1 {
	case 0:
		E = aV
		goto b
	default:
	case 5:
		goto bK
	}
j:
	gv = *(*int32)(unsafe.Add(a, uint32(ce-4)))
	cf = gv & -4
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if gw&2 == 0 {
		ce = cf
		goto bJ
	}
	ds = cf
	goto bE
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if gu&15 != 0 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	if dr != 0 {
		E = dr
		goto b
	}
	goto j
bG:
	aW = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if aW == 0 {
		E = P
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch int32(uint32(gA)>>12)&31 - 1 {
	case 0:
		goto bL
	default:
		E = P
		goto b
	case 5:
		goto bM
	}
bF:
	ae = ar
	goto i
bH:
	dt = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gy&15 != 0 {
		E = P
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(dt+12)))
	ae = gz
	goto i
bL:
	E = aW
	goto b
bM:
	du = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if gB&15 != 0 {
		E = P
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(du+12)))
	ae = gC
	goto i
U:
	m.StepsLeft = b - 1
	Fn8754(m, C, c, X, 2)
	a = m.M
	b = m.StepsLeft
	dx = 1
	gF = m.G1
	if gF == dx {
		f = c
		g = cg
		h = aX
		i = v
		j = w
		k = x
		l = y
		n = z
		o = A
		p = dx
		goto a
	}
	goto V
W:
	aY = cg
	goto X
Y:
	if aY != 0 {
		bC = aY
		bD = aX
		bE = v
		bF = w
		bG = x
		bH = y
		bI = z
		bJ = A
		goto p
	}
	dy = 0
	goto Z
ab:
	gJ = *(*int32)(unsafe.Add(a, uint32(r<<2+X)))
	aZ = gJ
	goto ac
ad:
	cn = 0
	gL = m.G1
	if gL == 2 {
		goto bN
	}
	s = aZ
	dA = cn
	dB = cn
bO:
	gT = m.G1
	if gT == 2 {
		goto bP
	}
	as = cn
bQ:
	g0 = m.G1
	if g0 == 0 {
		goto bR
	}
	cp = dA
	at = dB
bS:
	g2 = m.G1
	if g2|cp == 0 {
		goto bT
	}
	a0 = cp
bU:
	g4 = m.G1
	dG = 0
	if base.B2i32(g4 == dG)|base.B2i32(as == dG) != 0 {
		goto bV
	}
	cq = s
bW:
	g7 = m.G1
	if g7 == 0 {
		cs = cq
		dL = a0
		goto bX
	}
	af = cq
	dH = a0
bY:
	g8 = m.G1
	if g8 == 0 {
		goto bZ
	}
	Q = af
	au = dH
k:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(as == 1) != 0 {
		goto b0
	}
	a1 = au
b1:
	hd = m.G1
	if base.B2i32(hd == 0)&base.B2i32(a1 == 2) != 0 {
		ct = Q
		dM = a1
		goto b2
	}
	cr = Q
	a2 = a1
b3:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(as == 2) != 0 {
		goto b4
	}
	dK = cr
b5:
	cs = dK
	dL = a2
bX:
	hh = m.G1
	if hh == 0 {
		goto b6
	}
	ct = cs
	dM = dL
b2:
	hi = m.G1
	if hi == 0 {
		goto b7
	}
	cu = ct
b8:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(as == 3) != 0 {
		goto b9
	}
ca:
	hm = m.G1
	if hm == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hw = m.G1
	if hw == 1 {
		f = c
		g = aZ
		h = ch
		i = ci
		j = cj
		k = ck
		l = cl
		n = r
		o = cm
		p = 2
		goto a
	}
	d = dN
	goto ae
bN:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(co)))
	gR = *(*int32)(unsafe.Add(a, uint32(co)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(co)+4))
	s = gQ
	dA = gS
	dB = gR
	goto bO
d:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = a5
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = a3
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = at
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 12
	dN = 0
	goto u
bP:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	as = gZ
	goto bQ
bR:
	g1 = m.G0
	dC = g1 - 16
	m.G0 = dC
	cp = base.B2i32(s&255 == 14)
	at = dC
	goto bS
bT:
	g3 = base.B2i32(s == 0)
	if s == 0 {
		Q = s
		au = g3
		goto k
	}
	dD = s & 3
	if dD != 0 {
		Q = s
		au = dD
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	dF = base.B2i32(dE&31 != 20)
	if dE&31 != 20 {
		af = s
		dH = dF
		goto bY
	}
	a0 = dF
	goto bU
bV:
	m.StepsLeft = b - 1
	g5 = Fn7932(m, s)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		a3 = s
		a4 = a0
		a5 = 0
		goto d
	}
	cq = g5
	goto bW
bZ:
	dI = *(*int32)(unsafe.Add(a, uint32(af)))
	g9 = base.B2i32(dI&31 != 5)
	if dI&31 != 5 {
		Q = af
		au = g9
		goto k
	}
	cr = af
	a2 = af
	goto b3
b0:
	m.StepsLeft = b - 1
	hb = Fn6096(m, Q, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	hc = m.G1
	if hc == dJ {
		a3 = Q
		a4 = au
		a5 = dJ
		goto d
	}
	a1 = hb
	goto b1
b4:
	m.StepsLeft = b - 1
	hf = Fn7941(m, a2)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		a3 = cr
		a4 = a2
		a5 = 2
		goto d
	}
	dK = hf
	goto b5
b6:
	m.G0 = at + 16
	dN = cs
	goto u
b7:
	*(*int32)(unsafe.Add(a, uint32(at))) = ct
	hj = *(*int32)(unsafe.Add(a, _consts[7]))
	cu = hj
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn3993(m, cu, 16860708, at)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		a3 = cu
		a4 = dM
		a5 = 3
		goto d
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dO = aZ
	goto ag
ai:
	dP = 0
	m.StepsLeft = b - 1
	hz = Fn8669(m, J, d, dP, dP)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		f = c
		g = J
		h = cw
		i = av
		j = aw
		k = K
		l = d
		n = r
		o = F
		p = 3
		goto a
	}
	a6 = hz
	goto aj
ak:
	if a6 != 0 {
		ag = a6
		dT = av
		goto aq
	}
	hC = *(*int32)(unsafe.Add(a, _consts[70]))
	a7 = hC
	goto al
am:
	dQ = 0
	m.StepsLeft = b - 1
	hE = Fn8669(m, a7, d, dQ, dQ)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		f = c
		g = J
		h = a7
		i = av
		j = aw
		k = K
		l = d
		n = r
		o = F
		p = 4
		goto a
	}
	ax = hE
	goto an
ao:
	dR = base.B2i32(ax == 0)
	if ax == 0 {
		a9 = J
		ba = ax
		bb = dR
		bc = aw
		goto n
	}
	dS = dR
	goto ap
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	hI = base.B2i32(a8 == 0)
	if a8 == 0 {
		a9 = J
		ba = ag
		bb = a8
		bc = hI
		goto n
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	R = hJ & 15
	cx = base.B2i32(R == 5)
	if R == 5 {
		B = J
		ay = ag
		d6 = R
		cF = cx
		goto aw
	}
	dU = base.B2i32(R != 7)
	if R != 7 {
		cM = dU
		L = ag
		S = R
		T = cx
		U = K
		V = F
		goto aR
	}
	dV = dU
	dW = R
	dX = cx
	goto as
at:
	cy = 0
	hL = m.G1
	if hL == 2 {
		goto cc
	}
	ah = C
	be = d
	cz = cy
	dY = cy
cd:
	hU = m.G1
	if hU == 2 {
		goto ce
	}
	cA = cy
cf:
	h1 = m.G1
	if h1 == 0 {
		goto cg
	}
	bh = cz
	cC = dY
ch:
	h5 = m.G1
	d1 = 0
	if base.B2i32(h5 == d1)|base.B2i32(cA == d1) != 0 {
		goto ci
	}
	cD = bh
cj:
	h8 = m.G1
	if h8 == 0 {
		goto ck
	}
	cE = be
cl:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(cA == 1) != 0 {
		goto cm
	}
cn:
	ic = m.G1
	if ic == 0 {
		goto co
	}
cp:
	in = m.G1
	if in == 1 {
		f = c
		g = a9
		h = ba
		i = bb
		j = bc
		k = K
		l = d
		n = r
		o = F
		p = 5
		goto a
	}
	goto au
cc:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 16
	hP = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	hR = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ah = hQ
	be = hT
	cz = hR
	dY = hS
	goto cd
v:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = d5
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cC
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 16
	goto cp
ce:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	cA = h0
	goto cf
cg:
	cB = 0
	if ah == cB {
		bf = cB
		goto w
	}
	if ah&3 != 0 {
		bf = cB
		goto w
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = base.B2i32(h2&31 == 3)
w:
	bg = cz << 2 & 12
	if bf != 0 {
		goto cq
	}
	dZ = bg + 17967620
cr:
	h3 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if bf != 0 {
		goto cs
	}
	d0 = bg + 17967588
ct:
	h4 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bh = h4
	cC = h3
	goto ch
cq:
	dZ = bg + 17967636
	goto cr
cs:
	d0 = bg + 17967604
	goto ct
ci:
	m.StepsLeft = b - 1
	h6 = Fn7536(m, cC, bh)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		d3 = be
		d4 = bh
		d5 = 0
		goto v
	}
	cD = h6
	goto cj
ck:
	m.StepsLeft = b - 1
	h9 = Fn4010(m, be)
	a = m.M
	b = m.StepsLeft
	cE = h9
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn4121(m, cD, ah, cE)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	ib = m.G1
	if ib == d2 {
		d3 = cE
		d4 = cD
		d5 = d2
		goto v
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	bj = base.B2i32(iq&1 == 0)
	goto ay
az:
	if bj == 0 {
		goto cu
	}
	d7 = bj
	d8 = cF
cv:
	bu = d7
	bv = d8
	bw = K
	bx = F
	by = B + 16
	goto o
cw:
	cI = cH
	ai = cG
	goto aA
cu:
	cG = B + 96
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cH != 0 {
		goto cw
	}
	d7 = cH
	d8 = cG
	goto cv
aB:
	cJ = 0
	it = m.G1
	if it == 2 {
		goto cx
	}
	ea = cJ
	eb = cJ
cy:
	iA = m.G1
	if iA == 2 {
		goto cz
	}
	ec = cJ
cA:
	iH = m.G1
	if iH == 0 {
		goto cB
	}
	bk = ea
	bl = eb
cC:
	iK = m.G1
	if iK == 0 {
		goto cD
	}
	bm = bk
cE:
	iM = m.G1
	ef = 0
	if base.B2i32(iM == ef)|base.B2i32(ec == ef) != 0 {
		goto cF
	}
	eg = bm
cG:
	cK = eg
x:
	iP = m.G1
	if iP == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iZ = m.G1
	if iZ == 1 {
		f = c
		g = B
		h = ay
		i = cI
		j = ai
		k = K
		l = d
		n = r
		o = F
		p = 6
		goto a
	}
	G = ei
	goto aC
cx:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 8
	ix = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(d9)))
	iz = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ea = iy
	eb = iz
	goto cy
cI:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bm
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = bl
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	ei = 0
	goto y
cz:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	ec = iG
	goto cA
cB:
	iI = m.G0
	ed = iI - 16
	m.G0 = ed
	iJ = *(*int32)(unsafe.Add(a, _consts[95]))
	bk = iJ
	bl = ed
	goto cC
cD:
	if bk == 0 {
		goto cJ
	}
	iL = *(*int32)(unsafe.Add(a, _consts[96]))
	if iL == 0 {
		cK = bk
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = ee
	bm = ee
	goto cE
cJ:
	cK = 18709248
	goto x
cF:
	m.StepsLeft = b - 1
	iN = Fn8865(m, bm)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		goto cI
	}
	eg = iN
	goto cG
cH:
	m.G0 = bl + 16
	ei = cK
	goto y
aD:
	if G == 0 {
		goto z
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if i1 != 0 {
		goto z
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	if ej == 0 {
		bu = ej
		bv = ai
		bw = G
		bx = F
		by = B + 16
		goto o
	}
z:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ek = 0
	aj = ek
	bn = base.B2i32(i2&1 == ek)
	goto aE
aF:
	if bn != 0 {
		ak = aj
		br = ai
		bs = G
		bt = bn
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ai)))
	i4 = base.B2i32(bo == 0)
	if bo == 0 {
		ak = aj
		br = bo
		bs = G
		bt = i4
		goto f
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(G)))
	bp = bo
	az = i5
	aA = D + 12
	goto aG
aH:
	m.StepsLeft = b - 1
	i7 = Fn7464(m, bp, az, aA)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		f = c
		g = B
		h = ay
		i = aj
		j = bp
		k = az
		l = d
		n = r
		o = aA
		p = 7
		goto a
	}
	bq = i7
	goto aI
aJ:
	el = base.B2i32(bq == 0)
	if bq == 0 {
		ak = aj
		br = el
		bs = az
		bt = aA
		goto f
	}
	ja = *(*int32)(unsafe.Add(a, uint32(D)+12))
	em = ja
	en = el
	goto aK
aL:
	eo = ak
	goto aM
aN:
	ep = B
	goto aO
aP:
	cL = *(*int32)(unsafe.Add(a, uint32(by+4)))
	if cL != 0 {
		J = cL
		cw = ay
		av = bu
		aw = bv
		K = bw
		F = bx
		goto ah
	}
	eq = cL
	goto aQ
aS:
	je = m.G1
	if je == 2 {
		goto cK
	}
	bz = C
cL:
	jl = m.G1
	jm = m.G1
	if jm == 2 {
		goto cM
	}
	er = 0
cN:
	if base.B2i32(jl == 0)|base.B2i32(er == 0) != 0 {
		goto cO
	}
	et = bz
cP:
	jv = m.G1
	if jv == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jG = m.G1
	if jG == 1 {
		f = c
		g = cM
		h = L
		i = S
		j = T
		k = U
		l = d
		n = r
		o = V
		p = 8
		goto a
	}
	aB = ev
	goto aT
cK:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	bz = jk
	goto cL
cR:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = 0
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	eu = 4
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + eu
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = bz
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + eu
	ev = 0
	goto A
cM:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	er = js
	goto cN
cO:
	es = 1
	m.StepsLeft = b - 1
	jt = Fn3433(m, bz, es, 10)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == es {
		goto cR
	}
	et = jt
	goto cP
cQ:
	ev = et
	goto A
aU:
	ew = 1
	m.StepsLeft = b - 1
	jI = Fn8706(m, aB, d, L, ew, aB)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == ew {
		f = c
		g = aB
		h = L
		i = S
		j = T
		k = U
		l = d
		n = r
		o = V
		p = 9
		goto a
	}
	ex = jI
	goto aV
aW:
	bA = r + 1
	ey = base.B2i32(bA != c)
	if bA != c {
		dz = ey
		ch = L
		ci = S
		cj = T
		ck = U
		cl = d
		r = bA
		cm = V
		goto aa
	}
	cN = ey
	bB = bA
	goto aX
aY:
	if c != 1 {
		bC = cN
		bD = L
		bE = S
		bF = T
		bG = U
		bH = d
		bI = bB
		bJ = V
		goto p
	}
	jM = *(*int32)(unsafe.Add(a, uint32(X)))
	cT = c
	cU = L
	cV = S
	cW = T
	cX = U
	cY = d
	cZ = bB
	c0 = V
	bO = jM
	goto q
aZ:
	cO = 0
	jO = m.G1
	if jO == 2 {
		goto cS
	}
	W = c
	bL = X
	ez = cO
	cP = cO
cT:
	jX = m.G1
	if jX == 2 {
		goto cU
	}
	cQ = cO
cV:
	j4 = m.G1
	if j4 == 0 {
		goto cW
	}
	bM = ez
cX:
	j6 = m.G1
	eA = 0
	if base.B2i32(j6 == eA)|base.B2i32(cQ == eA) != 0 {
		goto cY
	}
	H = bM
cZ:
	j9 = m.G1
	if j9 != 0 {
		goto c0
	}
	cR = base.B2i32(W <= 0)
c1:
	ka = m.G1
	if ka == 0 {
		goto c2
	}
c3:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(cQ == 1) != 0 {
		goto c4
	}
c5:
	kd = m.G1
	if kd == 0 {
		goto c6
	}
l:
	ke = m.G1
	if ke == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ko = m.G1
	if ko == 1 {
		f = c
		g = bC
		h = bD
		i = bE
		j = bF
		k = bG
		l = bH
		n = bI
		o = bJ
		p = 10
		goto a
	}
	eG = cS
	goto a0
cS:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 16
	jS = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(bK)))
	jU = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	W = jT
	bL = jW
	ez = jU
	cP = jV
	goto cT
B:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = eF
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = W
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = eE
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 16
	cS = 0
	goto m
cU:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	cQ = j3
	goto cV
cW:
	j5 = *(*int32)(unsafe.Add(a, _consts[60]))
	bM = j5
	goto cX
cY:
	m.StepsLeft = b - 1
	j7 = Fn3063(m, bM, W)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		eD = bM
		eE = cP
		eF = 0
		goto B
	}
	H = j7
	goto cZ
c0:
	cR = cP
	goto c1
c2:
	if cR != 0 {
		goto l
	}
	if bL == 0 {
		goto l
	}
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn3067(m, H, 0, W, bL, H)
	a = m.M
	b = m.StepsLeft
	eB = 1
	kc = m.G1
	if kc == eB {
		eD = H
		eE = cR
		eF = eB
		goto B
	}
	goto c5
c6:
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	if eC&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(H+12))) = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eC&-4161537 | W<<15
	cS = H
	goto m
c7:
	cS = H
	goto m
a1:
	m.G0 = D + 16
	m.StepsLeft = b
	return bO
a2:
	kr = *(*int32)(unsafe.Add(a, _consts[7]))
	bQ = kr
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3993(m, bQ, 16809308, 0)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		f = bQ
		g = aC
		h = aD
		i = aE
		j = aF
		k = aG
		l = aH
		n = aI
		o = aJ
		p = 11
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		f = eH
		g = eI
		h = eJ
		i = eK
		j = eL
		k = eM
		l = eN
		n = eO
		o = eP
		p = 12
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bE, bF, bG, bH, bI, g, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var d, b, Y, Z, aq, aa, ar, as, t, bS, bT, bU, bV, bW, bX, bY int32
	var u, bZ, b0, ab, at, au, y, o, ac, b1, av, b2, aw, b3, z, v int32
	var b4, ax, A, B, ay, b5, az, C, ad, b6, aA, w, b7, b8, b9, ca int32
	var cb, D, cc, cd, ce, cf, E, aB, aC, aD, cg, ch, ci, cj, ck, cl int32
	var cm, aE, cn, co, ae, aF, aG, aH, aI, aJ, cp, F, cq, aK, G, aL int32
	var H, cr, aM, cs, aN, aO, aP, aQ, aR, ct, af, ag, cu, aS, cv, cw int32
	var cx, cy, cz, cA, cB, cC, I, cD, cE, cF, cG, ah, j, cH, cI, aT int32
	var aU, aV, aW, aX, p, aY, aZ, a0, a1, a2, a3, J, a4, q, r, cJ int32
	var a5, a6, a7, k, e, l, cK, cL, cM, a8, a9, ba, f, x, s, cN int32
	var K, cO, cP, cQ, cR, cS, cT, bb, cU, cV, ai, bc, cW, cX, cY, cZ int32
	var c0, c1, c2, bd, c3, c4, L, aj, ak, c5, be, c6, c7, c8, c9, da int32
	var db, dc, dd, bf, de, df, dg, bg, dh, di, n, dj, bh, bi, dk, bj int32
	var bk, dl, dm, dn, do, dp, dq, dr, ds, dt, bl, bm, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, bn, al, bo, dD, bp, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, bq, br, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, am, d0, N, bs, an, bt, bu, bv, d1, d2, bw, O, bx, ao int32
	var by, d3, P, d4, Q, d5, d6, bz, d7, d8, d9, ea, bA, eb, bB, ec int32
	var bC, ed, R, ee, ef, ap, eg, bD, eh, S, T, U, V, W, X, ei int32
	var ej, ek, el, em, en, h, eo, ep, eq int32
	_, _, _, _ = cL, dU, dW, dY
	i = 0
	bE = m.G1
	if bE == 2 {
		goto o
	}
	d = l0
	b = l1
	Y = l2
	Z = l3
	aq = i
	aa = i
	ar = i
	as = i
	t = i
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	u = i
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	y = aq
	o = ar
	ac = as
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	z = y
	v = ac
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	C = z
	ad = t
x:
	b6 = m.G1
	aA = 0
	if base.B2i32(b6 == aA)|base.B2i32(u == aA) != 0 {
		goto y
	}
z:
	ah = C
	j = ad
f:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	a5 = ah
	a6 = v
	a7 = j
B:
	k = a5
	e = a6
	l = a7
a:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	f = k
	x = aa
	s = l
D:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	K = d
F:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(u == 1) != 0 {
		goto G
	}
H:
	di = m.G1
	if di == 0 {
		goto c
	}
	n = K
I:
	dj = m.G1
	if dj != 0 {
		goto J
	}
	bh = 32
	bi = base.B2i32(n&bh == 0) & int32(uint32(b&bh)>>5)
K:
	dk = m.G1
	if bi|dk == 0 {
		goto L
	}
M:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(u == 2) != 0 {
		goto N
	}
O:
	dB = m.G1
	if dB == 0 {
		goto c
	}
P:
	dC = m.G1
	if dC == 0 {
		goto Q
	}
R:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(u == 3) != 0 {
		goto S
	}
c:
	dT = m.G1
	if dT == 0 {
		goto T
	}
U:
	m.StepsLeft = c
	return
o:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 36
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d = bJ
	b = bK
	Y = bL
	Z = bM
	aq = bN
	aa = bR
	ar = bO
	as = bP
	t = bQ
	goto p
d:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = X
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = U
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 36
	m.StepsLeft = c
	return
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	u = bY
	goto r
s:
	b0 = m.G0
	ab = b0 - 16
	m.G0 = ab
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = at
	au = 0
	y = base.B2i32(at == au)
	o = ab
	ac = au
	goto t
u:
	if y != 0 {
		k = y
		e = ac
		l = t
		goto a
	}
	av = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	aw = b2 & 1
	if aw != 0 {
		k = aw
		e = av
		l = t
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[47]))
	z = b3
	v = av
	goto v
w:
	if z != 0 {
		ah = z
		j = t
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ax
	A = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	B = base.B2i32(A == 0)
	if A == 0 {
		k = A
		e = v
		l = B
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A+12)))
	b5 = base.B2i32(ay == 0)
	if ay == 0 {
		k = b5
		e = v
		l = B
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[47]))
	if az != 0 {
		ah = az
		j = B
		goto f
	}
	C = o + 4
	ad = B
	goto x
y:
	w = 0
	b7 = m.G1
	if b7 == 2 {
		goto V
	}
	E = C
	aB = w
	aC = w
	aD = w
W:
	cg = m.G1
	if cg == 2 {
		goto X
	}
	aE = w
Y:
	cn = m.G1
	if cn == 0 {
		goto Z
	}
	aK = w
	G = aB
	aL = aC
	H = aD
aa:
	cr = m.G1
	if cr == 0 {
		goto ab
	}
	ag = aL
ac:
	cu = m.G1
	aS = 0
	if base.B2i32(cu == aS)|base.B2i32(aE == aS) != 0 {
		goto ad
	}
g:
	cw = m.G1
	if cw == 0 {
		goto ae
	}
h:
	cG = m.G1
	if cG == 1 {
		S = d
		T = C
		U = aa
		V = v
		W = ad
		X = 0
		goto d
	}
	goto z
V:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	cd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = cc
	aB = cf
	aC = cd
	aD = ce
	goto W
af:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	goto h
X:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aE = cm
	goto Y
Z:
	co = m.G0
	ae = co - 16
	m.G0 = ae
	aF = *(*int32)(unsafe.Add(a, _consts[48]))
	aG = *(*int32)(unsafe.Add(a, _consts[47]))
	if aG != 0 {
		F = aG
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if aJ == aI {
		F = aI
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	F = cp
i:
	cq = *(*int32)(unsafe.Add(a, uint32(aF+44)))
	aK = base.B2i32(F != cq)
	G = ae
	aL = F
	H = aF
	goto aa
ab:
	if aK == 0 {
		goto ag
	}
	aO = *(*int32)(unsafe.Add(a, _consts[47]))
	if aO != 0 {
		af = aO
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if aR == aQ {
		af = aQ
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	af = ct
j:
	ag = af
	goto ac
ag:
	aM = H + 48
	cs = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cs + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	goto g
ad:
	m.StepsLeft = c - 1
	Fn9086(m, ag, H, E)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto af
	}
	goto g
ae:
	m.G0 = G + 16
	goto h
A:
	cI = *(*int32)(unsafe.Add(a, _consts[97]))
	aT = (cI ^ -1) & b & 20351
	if aT != 0 {
		q = aT
		r = j
		goto b
	}
	aU = 32
	aV = base.B2i32(d&aU == 0) & int32(uint32(b&aU)>>5)
	if aV != 0 {
		q = aV
		r = j
		goto b
	}
	aW = 64
	aX = base.B2i32(d&aW == 0) & int32(uint32(b&aW)>>6)
	if aX != 0 {
		q = aX
		r = j
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	aY = 8
	if b&aY != 0 {
		goto ah
	}
	aZ = 1
ai:
	if aZ == 0 {
		q = p
		r = j
		goto b
	}
	a0 = 16
	if b&a0 != 0 {
		goto aj
	}
	a1 = 1
ak:
	if a1 == 0 {
		q = p
		r = j
		goto b
	}
	a2 = 1
	a3 = p & 4194304
	if a3 != 0 {
		k = p
		e = a2
		l = a3
		goto a
	}
	J = d ^ -1
	a4 = base.B2i32((J&p|b)&4194304 == 0)
	if (J&p|b)&4194304 == 0 {
		k = a4
		e = a2
		l = J
		goto a
	}
	q = a4
	r = J
b:
	cJ = *(*int32)(unsafe.Add(a, _consts[47]))
	if cJ == 0 {
	}
	a5 = q
	a6 = 1
	a7 = r
	goto B
ah:
	aZ = d & aY
	goto ai
aj:
	a1 = d & a0
	goto ak
C:
	cL = 18728180
	cM = *(*int32)(unsafe.Add(a, _consts[54]))
	a8 = -1
	a9 = cM&(d^a8) | b
	*(*int32)(unsafe.Add(a, _consts[54])) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[97]))
	f = a9
	x = base.B2i32((ba^a8)&b&20351 == 0)
	s = ba
	goto D
E:
	if x != 0 {
		n = d
		goto I
	}
	K = (b | s) & 20351
	goto F
G:
	cP = m.G1
	if cP == 2 {
		goto al
	}
	ai = K
	bc = i
am:
	cW = m.G1
	if cW == 2 {
		goto an
	}
	bd = i
ao:
	c3 = m.G1
	if c3 == 0 {
		goto ap
	}
	aj = ai
	ak = bc
aq:
	c5 = m.G1
	be = 0
	if base.B2i32(c5 == be)|base.B2i32(bd == be) != 0 {
		goto ar
	}
as:
	c7 = m.G1
	if c7 == 0 {
		goto at
	}
k:
	bg = 1
	dh = m.G1
	if dh == bg {
		S = K
		T = f
		U = x
		V = e
		W = s
		X = bg
		goto d
	}
	goto H
al:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(bb)))
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ai = cU
	bc = cV
	goto am
au:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aj
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ak
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	goto k
an:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bd = c2
	goto ao
ap:
	c4 = m.G0
	L = c4 - 16
	m.G0 = L
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(ai)
	aj = L + 14
	ak = L
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn4557(m, 3170, aj)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto au
	}
	goto as
at:
	m.G0 = ak + 16
	goto k
J:
	bi = s
	goto K
L:
	bj = 64
	bk = 0
	if base.B2i32(n&bj == bk)&int32(uint32(b&bj)>>6) == bk {
		goto P
	}
	goto M
N:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto av
	}
	bl = 0
aw:
	if base.B2i32(dm == 0)|base.B2i32(bl == 0) != 0 {
		goto ax
	}
l:
	dA = m.G1
	if dA == 1 {
		S = n
		T = f
		U = x
		V = e
		W = s
		X = 2
		goto d
	}
	goto O
ay:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bm
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	goto l
av:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bl = dt
	goto aw
ax:
	bm = 0
	m.StepsLeft = c - 1
	Fn4557(m, 3168, bm)
	a = m.M
	c = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto ay
	}
	goto l
Q:
	bn = 16
	al = 0
	bo = 8
	if base.B2i32(n&bn == al)&int32(uint32(b&bn)>>4)|base.B2i32(n&bo == al)&int32(uint32(b&bo)>>3) == al {
		goto c
	}
	goto R
S:
	bp = 0
	dE = m.G1
	dF = m.G1
	if dF == 2 {
		goto az
	}
	bq = bp
aA:
	if base.B2i32(dE == bp)|base.B2i32(bq == 0) != 0 {
		goto aB
	}
m:
	dS = m.G1
	if dS == 1 {
		S = n
		T = f
		U = x
		V = e
		W = s
		X = 3
		goto d
	}
	goto c
aC:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = br
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	goto m
az:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bq = dL
	goto aA
aB:
	br = 0
	m.StepsLeft = c - 1
	Fn4557(m, 3169, br)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aC
	}
	goto m
T:
	dU = 18728192
	dV = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = Y + dV
	dW = 18728188
	dX = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = Z + dX
	dY = 18728184
	dZ = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = b | dZ
	if 2097152 <= uint32(f) {
		goto aD
	}
aE:
	ed = *(*int32)(unsafe.Add(a, _consts[47]))
	if base.B2i32(ed == 0)&e != 0 {
		goto aF
	}
aG:
	m.G0 = o + 16
	goto U
aD:
	am = 0
	d0 = m.G0
	N = d0 - 16
	m.G0 = N
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	if bs == am {
		goto aH
	}
	bv = bs
aI:
	d1 = *(*int32)(unsafe.Add(a, _consts[48]))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+32)))
	if bv == d2 {
		goto aJ
	}
	bw = f & -8388609
aK:
	O = bw
e:
	bx = *(*int32)(unsafe.Add(a, _consts[47]))
	if bx == 0 {
		goto aL
	}
	P = bx
aM:
	if P != 0 {
		goto aN
	}
aO:
	Q = P
n:
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if d5 == 1 {
		goto aP
	}
aQ:
	if Q == 0 {
		goto aR
	}
	bA = Q + 328
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = eb
aT:
	bC = bB
aU:
	*(*int32)(unsafe.Add(a, uint32(bC+20))) = O & 532676608
	m.G0 = N + 16
	goto aE
aH:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = an
	if an == 0 {
		O = f
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if bt == 0 {
		O = f
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	if bu == 0 {
		O = f
		goto e
	}
	bv = bu
	goto aI
aJ:
	bw = f
	goto aK
aV:
	ec = *(*int32)(unsafe.Add(a, uint32(P+328)))
	bC = ec
	goto aU
aL:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	if ao == 0 {
		Q = am
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if by == 0 {
		Q = am
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(by+12)))
	P = d3
	goto aM
aN:
	d4 = *(*int32)(unsafe.Add(a, _consts[59]))
	if d4 == 0 {
		goto aV
	}
	goto aO
aP:
	d6 = *(*int32)(unsafe.Add(a, _consts[48]))
	bz = d6 + 616
	d7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if d7 != 0 {
		bA = bz
		goto aS
	}
	goto aQ
aR:
	d8 = *(*int32)(unsafe.Add(a, _consts[48]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+32)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+328)))
	bB = ea
	goto aT
aF:
	R = *(*int32)(unsafe.Add(a, _consts[48]))
	ee = *(*int32)(unsafe.Add(a, uint32(R+184)))
	ef = *(*int32)(unsafe.Add(a, uint32(R+44)))
	if ee == ef {
	}
	ap = R + 48
	eg = *(*int32)(unsafe.Add(a, uint32(ap)))
	bD = eg - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD
	*(*int32)(unsafe.Add(a, uint32(o+4))) = bD
	eh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if eh == 0 {
		goto aW
	}
aX:
	goto aG
aW:
	*(*int32)(unsafe.Add(a, uint32(R+44))) = 0
	goto aX
}
func Fn9497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cn, co, cp, cq, cr, p, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, c, t, u, bl, bm, v, w, x, y, z, cC, cD, cE, cF, cG int32
	var cH, cI, e, cJ, cK, bn, cL, d, q, cM, bo, O, cN, bp, bq, cO int32
	var cP, aJ, cQ, aK, cR, br, bs, bt, bu, aL, cS, bv, cT, cU, bw, bx int32
	var cV, by, bz, cW, bA, bB, bC, cX, bD, cY, bE, bF, cZ, P, Q, R int32
	var I, S, J, K, L, c0, bG, aM, c1, c2, c3, c4, c5, A, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, T, aN, aO, aP, aQ, aR, aS, aT, bH int32
	var df, dg, dh, di, dj, dk, dl, bI, dm, bJ, D, bK, dn, do, aU, bL int32
	var bM, U, dp, bN, dq, dr, bO, r, ds, dt, du, dv, dw, dx, dy, dz int32
	var B, dA, dB, dC, bP, dD, F, dE, dF, dG, V, G, W, dH, bQ, dI int32
	var dJ, dK, dL, dM, aV, dN, dO, dP, X, N, Y, dQ, dR, dS, dT, dU int32
	var dV, dW, bR, dX, dY, bS, dZ, bT, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, aW, d9, ea, eb, ec, ed, bU, ee, bV, bW, bX, ef, aX, aY, bY int32
	var bZ, b0, b1, b2, aZ, b3, eg, eh, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var ei, b4, Z, aa, ej, ek, el, a8, em, a9, ab, ac, ad, ae, af, ag int32
	var ah, en, eo, ep, ai, eq, er, es, ba, et, bb, aj, ak, al, am, an int32
	var ao, ap, eu, ev, ew, aq, ex, ey, ez, bc, eA, bd, ar, as, at, au int32
	var av, aw, ax, eB, eC, eD, ay, eE, eF, eG, be, eH, b5, b6, b7, b8 int32
	var b9, bf, bg, bh, eI, ca, cb, eJ, eK, az, aA, aB, aC, aD, eL, eM int32
	var eN, eO, eP, aE, eQ, aF, eR, eS, eT, eU, eV, bi, eW, eX, eY, aG int32
	var cc, cd, eZ, e0, e1, e2, e3, e4, e5, ce, e6, e7, H, cf, e8, cg int32
	var e9, aH, bj, aI, fa, ch, ci, fb, fc, cj, fd, fe, ff, fg, fh, fi int32
	var fj, bk, fk, fl, fm, ck, fn, cl, E, fo, f, g, h, i, j, k int32
	var l, n, o, fp, fq, fr, fs, ft, fu, s, fv, fw, fx int32
	var cm, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int64
	_ = cX
	C = 0
	cn = m.G1
	if cn == 2 {
		goto h
	}
	c = l0
	t = l1
	u = l2
	bl = C
	bm = C
	v = C
	w = C
	x = C
	y = C
	z = C
i:
	cC = m.G1
	if cC == 2 {
		goto j
	}
	e = C
k:
	cJ = m.G1
	if cJ == 0 {
		goto l
	}
	d = bl
	q = bm
m:
	cM = m.G1
	if cM == 0 {
		goto n
	}
	O = t
o:
	cN = m.G1
	bp = 0
	if base.B2i32(cN == bp)|base.B2i32(e == bp) != 0 {
		goto p
	}
	aJ = O
q:
	cQ = m.G1
	if cQ == 0 {
		E = aJ
		goto b
	}
	aK = aJ
r:
	cR = m.G1
	if cR == 0 {
		goto s
	}
	aL = aK
t:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	cU = m.G1
	if cU == 0 {
		goto w
	}
	P = aL
	Q = u
	R = q
	I = v
	S = w
	J = x
	K = y
	L = z
x:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	F = P
z:
	dE = m.G1
	if dE == 0 {
		goto A
	}
	V = Q
	G = R
	W = S
B:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	ed = m.G1
	if ed == 0 {
		goto E
	}
	a0 = F
	a1 = V
	a2 = G
	a3 = I
	a4 = W
	a5 = J
	a6 = K
	a7 = L
F:
	ei = m.G1
	if ei == 0 {
		goto G
	}
	Z = a0
	aa = a1
H:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	a8 = Z
J:
	em = m.G1
	if em == 0 {
		E = a8
		goto b
	}
	a9 = a8
	ab = aa
	ac = a2
	ad = a3
	ae = a4
	af = a5
	ag = a6
	ah = a7
K:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	ep = m.G1
	if ep != 0 {
		goto N
	}
	ai = c + 184
O:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	ba = ai
Q:
	et = m.G1
	if et == 0 {
		E = ba
		goto b
	}
	bb = ba
	aj = ab
	ak = ac
	al = ad
	am = ae
	an = af
	ao = ag
	ap = ah
R:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
T:
	ew = m.G1
	if ew != 0 {
		goto U
	}
	aq = c + 184
V:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
	bc = aq
X:
	eA = m.G1
	if eA == 0 {
		E = bc
		goto b
	}
	bd = bc
	ar = aj
	as = ak
	at = al
	au = am
	av = an
	aw = ao
	ax = ap
Y:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 9) != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD != 0 {
		goto ab
	}
	ay = c + 184
ac:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 10) != 0 {
		goto ad
	}
	be = ay
ae:
	eH = m.G1
	if eH == 0 {
		E = be
		goto b
	}
	b5 = be
	b6 = ar
	b7 = as
	b8 = at
	b9 = au
	bf = av
	bg = aw
	bh = ax
af:
	eI = m.G1
	if eI == 0 {
		goto ag
	}
	az = b5
	aA = b6
	aB = b7
	aC = b8
	aD = b9
ah:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(e == 11) != 0 {
		goto ai
	}
aj:
	eN = m.G1
	if eN == 0 {
		goto ak
	}
	aE = az
al:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 12) != 0 {
		goto am
	}
	cl = aE
an:
	E = cl
b:
	fo = m.G1
	if fo == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 40
	cr = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = cs
	t = cB
	u = ct
	bl = cu
	bm = cv
	v = cw
	w = cx
	x = cy
	y = cz
	z = cA
	goto i
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = o
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = n
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 40
	m.StepsLeft = b
	return 0
j:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	e = cI
	goto k
l:
	cK = m.G0
	bn = cK - 80
	m.G0 = bn
	cL = *(*int32)(unsafe.Add(a, uint32(c+196)))
	d = bn
	q = cL - 6
	goto m
n:
	switch q {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 39, 63, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118:
		aK = t
		goto r
	default:
		b5 = t
		b6 = u
		b7 = q
		b8 = v
		b9 = w
		bf = x
		bg = y
		bh = z
		goto af
	case 12, 14, 19, 21, 22, 23, 29, 30, 32, 49, 50, 52, 58, 59, 60, 113, 114, 115, 116, 119, 126, 136, 141, 143, 145, 151, 152, 156, 157, 158, 159, 160:
	case 20:
		a9 = t
		ab = u
		ac = q
		ad = v
		ae = w
		af = x
		ag = y
		ah = z
		goto K
	case 57:
		bd = t
		ar = u
		as = q
		at = v
		au = w
		av = x
		aw = y
		ax = z
		goto Y
	case 122:
		bb = t
		aj = u
		ak = q
		al = v
		am = w
		an = x
		ao = y
		ap = z
		goto R
	case 150:
		a0 = t
		a1 = u
		a2 = q
		a3 = v
		a4 = w
		a5 = x
		a6 = y
		a7 = z
		goto F
	}
	if t != 0 {
		goto ap
	}
	bo = 0
aq:
	O = bo
	goto o
ap:
	bo = 4224
	goto aq
p:
	bq = 0
	m.StepsLeft = b - 1
	cO = Fn9516(m, c, bq, O)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = O
		g = u
		h = q
		i = v
		j = w
		k = x
		l = y
		n = z
		o = bq
		goto a
	}
	aJ = cO
	goto q
s:
	br = 0
	bs = base.B2i32(aK == br)
	if bs == br {
		goto ar
	}
	bu = bs
as:
	aL = bu
	goto t
ar:
	bt = c + 44
	*(*int32)(unsafe.Add(a, uint32(bt))) = 4224
	bu = bt
	goto as
u:
	m.StepsLeft = b - 1
	Fn9371(m, c)
	a = m.M
	b = m.StepsLeft
	bv = 1
	cT = m.G1
	if cT == bv {
		f = aL
		g = u
		h = q
		i = v
		j = w
		k = x
		l = y
		n = z
		o = bv
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 18106728
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bw
	bx = c + 28
	cV = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = cV + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cm
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cm
	bz = c + 192
	cW = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = c + 188
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = cW - bB
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bC
	cX = base.B2i32(c == -184)
	if c == -184 {
		goto at
	}
	bD = bC
au:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bD
	cY = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bE = bB - cY
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bE
	if c == -184 {
		goto av
	}
	bF = bE
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bF
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	fy = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fC
	P = by
	Q = bz
	R = cZ
	I = d + 32
	S = bA
	J = d + 24
	K = d + 16
	L = d + 8
	goto x
at:
	bD = bw
	goto au
av:
	bF = 0
	goto aw
y:
	bG = 2
	aM = 0
	c1 = m.G1
	if c1 == bG {
		goto ax
	}
	T = R
	aN = P
	aO = bG
	aP = I
	aQ = J
	aR = K
	aS = L
	aT = d
	bH = aM
ay:
	df = m.G1
	if df == 2 {
		goto az
	}
	bI = aM
aA:
	dm = m.G1
	if dm == 0 {
		goto aB
	}
	D = bH
	bK = aM
aC:
	dn = m.G1
	if dn == 0 {
		goto aD
	}
aE:
	dp = m.G1
	bN = 0
	if base.B2i32(dp == bN)|base.B2i32(bI == bN) != 0 {
		goto aF
	}
	bO = D
aG:
	r = bO
aH:
	ds = m.G1
	if ds == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dD = m.G1
	if dD == 1 {
		f = P
		g = Q
		h = R
		i = I
		j = S
		k = J
		l = K
		n = L
		o = 2
		goto a
	}
	F = bP
	goto z
ax:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 36
	c5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	da = *(*int32)(unsafe.Add(a, uint32(A)+20))
	db = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+32))
	de = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = c6
	aN = de
	aO = c7
	aP = c8
	aQ = c9
	aR = da
	aS = db
	aT = dc
	bH = dd
	goto ay
aJ:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = D
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 36
	bP = 0
	goto c
az:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bI = dl
	goto aA
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	D = bJ
	bK = base.B2i32(bJ == 0)
	goto aC
aD:
	if bK != 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bL = do - aU
	bM = D + aU
	U = (-12 - bM) & 3
	if uint32(bL) < uint32(U) {
		goto d
	}
	if !(uint32(bL-U) < 48) {
		*(*int32)(unsafe.Add(a, uint32(D+8))) = U + aU + 48
		r = U + (bM + 12)
		goto aH
	}
d:
	goto aE
aF:
	m.StepsLeft = b - 1
	dq = Fn9182(m, T, 48, 4)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aJ
	}
	bO = dq
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aN
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aO)
	dt = 144
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dt)
	fD = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fH
	bP = r
	goto c
A:
	dF = *(*int32)(unsafe.Add(a, uint32(S)))
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	V = dG
	G = F + 40
	W = dF
	goto B
C:
	bQ = 0
	dI = m.G1
	if dI == 2 {
		goto aK
	}
	X = G
	N = W
	Y = V
aL:
	dQ = m.G1
	if dQ == 2 {
		goto aM
	}
	bR = bQ
aN:
	dX = m.G1
	dY = m.G1
	if dY != 0 {
		goto aO
	}
	bS = base.B2i32(uint32(N) <= uint32(Y))
aP:
	if base.B2i32(dX == 0)&bS == 0 {
		goto aQ
	}
aR:
	d2 = m.G1
	if d2 == 0 {
		goto aS
	}
e:
	ec = m.G1
	if ec == 1 {
		f = F
		g = V
		h = G
		i = I
		j = W
		k = J
		l = K
		n = L
		o = 3
		goto a
	}
	goto D
aK:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aV)))
	dO = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	X = dN
	N = dO
	Y = dP
	goto aL
aT:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = X
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = Y
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto e
aM:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bR = dW
	goto aN
aO:
	bS = bQ
	goto aP
aQ:
	dZ = m.G1
	bT = 0
	if base.B2i32(dZ == bT)|base.B2i32(bR == bT) != 0 {
		goto aU
	}
aV:
	d1 = m.G1
	if d1 == 0 {
		goto aW
	}
	goto aR
aU:
	m.StepsLeft = b - 1
	Fn9753(m, 16893236, 16908552, 10, 16794253)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aT
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(X))) = N
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Y - N
	goto e
E:
	bU = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if bU != 0 {
		goto aX
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if bX == bW {
		goto aY
	}
	ef = *(*int32)(unsafe.Add(a, uint32(G)))
	aX = ef
	aY = bX - 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	bZ = 0
	if bY < bZ {
		goto a0
	}
	b0 = 1
	if aY != 0 {
		aX = aX + b0
		aY = aY - b0
		goto aZ
	}
a0:
	b1 = base.B2i32(bZ <= bY)
a1:
	if b1 != 0 {
		goto a2
	}
	b2 = bW
a3:
	aZ = b2
f:
	b3 = F + 2
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	eh = aZ | eg
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(eh)
	E = F
	goto b
aX:
	if bU == 18098544 {
		aZ = 4
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if ee == 18098556 {
		goto a4
	}
	bV = 0
a5:
	aZ = bV
	goto f
a4:
	bV = 8
	goto a5
aY:
	b1 = 1
	goto a1
a2:
	b2 = 16
	goto a3
G:
	if a0 != 0 {
		goto a6
	}
	b4 = 0
a7:
	Z = b4
	aa = (a1 + 1) & 65535
	goto H
a6:
	b4 = 4224
	goto a7
I:
	m.StepsLeft = b - 1
	ek = Fn9450(m, c, Z, aa)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		f = Z
		g = aa
		h = a2
		i = a3
		j = a4
		k = a5
		l = a6
		n = a7
		o = 4
		goto a
	}
	a8 = ek
	goto J
L:
	m.StepsLeft = b - 1
	Fn9371(m, c)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = a9
		g = ab
		h = ac
		i = ad
		j = ae
		k = af
		l = ag
		n = ah
		o = 5
		goto a
	}
	goto M
N:
	ai = a9
	goto O
P:
	m.StepsLeft = b - 1
	er = Fn9430(m, c, ai)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = ai
		g = ab
		h = ac
		i = ad
		j = ae
		k = af
		l = ag
		n = ah
		o = 6
		goto a
	}
	ba = er
	goto Q
S:
	m.StepsLeft = b - 1
	Fn9371(m, c)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		f = bb
		g = aj
		h = ak
		i = al
		j = am
		k = an
		l = ao
		n = ap
		o = 7
		goto a
	}
	goto T
U:
	aq = bb
	goto V
W:
	m.StepsLeft = b - 1
	ey = Fn9428(m, c, aq)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		f = aq
		g = aj
		h = ak
		i = al
		j = am
		k = an
		l = ao
		n = ap
		o = 8
		goto a
	}
	bc = ey
	goto X
Z:
	m.StepsLeft = b - 1
	Fn9371(m, c)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = bd
		g = ar
		h = as
		i = at
		j = au
		k = av
		l = aw
		n = ax
		o = 9
		goto a
	}
	goto aa
ab:
	ay = bd
	goto ac
ad:
	m.StepsLeft = b - 1
	eF = Fn9429(m, c, ay)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		f = ay
		g = ar
		h = as
		i = at
		j = au
		k = av
		l = aw
		n = ax
		o = 10
		goto a
	}
	be = eF
	goto ae
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(c+200)))
	cb = c + 172
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	eK = *(*int32)(unsafe.Add(a, uint32(c+204)))
	az = eK - ca
	aA = cb
	aB = c + 4
	aC = ca - eJ
	aD = c + 276
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9227(m, aB, aD, aC, az, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = az
		g = aA
		h = aB
		i = aC
		j = aD
		k = bf
		l = bg
		n = bh
		o = 11
		goto a
	}
	goto aj
ak:
	eO = *(*int32)(unsafe.Add(a, uint32(c+192)))
	eP = *(*int32)(unsafe.Add(a, uint32(aA)))
	aE = eO - eP
	goto al
am:
	aF = 0
	eR = m.G1
	if eR == 2 {
		goto a8
	}
	aG = c
	cc = aF
	cd = aF
a9:
	eZ = m.G1
	if eZ == 2 {
		goto ba
	}
	ce = aF
bb:
	e6 = m.G1
	if e6 == 0 {
		goto bc
	}
	aH = aG
	bj = cc
	aI = cd
bd:
	fa = m.G1
	ch = 0
	if base.B2i32(fa == ch)|base.B2i32(ce == ch) != 0 {
		goto be
	}
	cj = aH
bf:
	fd = m.G1
	if fd == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fn = m.G1
	if fn == 1 {
		f = aE
		g = aA
		h = aB
		i = aC
		j = aD
		k = bf
		l = bg
		n = bh
		o = 12
		goto a
	}
	cl = ck
	goto an
a8:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 12
	eV = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(bi)))
	eX = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	aG = eW
	cc = eY
	cd = eX
	goto a9
bh:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = ci
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aH
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	ck = 0
	goto g
ba:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	ce = e5
	goto bb
bc:
	e7 = m.G0
	H = e7 - 16
	m.G0 = H
	cf = aG + 28
	e8 = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aE
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	fI = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = fI
	aH = e9
	bj = cg
	aI = H
	goto bd
be:
	ci = 0
	m.StepsLeft = b - 1
	fb = Fn9270(m, aH, bj, aI, ci)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bh
	}
	cj = fb
	goto bf
bg:
	m.G0 = aI + 16
	ck = cj
	goto g
ao:
	m.G0 = d + 80
	m.StepsLeft = b
	return E
}
func Fn9852(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var d, O, z, i, c, ax, k, B, ay, az, r, P, Q, R, S, T int32
	var l, s, C, t, U, V, W, X, g, Y, Z, aA, aB, aC, aD, D int32
	var E, b, f, u, aE, aF, aG, aa, aH, ab, ac, aI, aJ, A, v, n int32
	var F, aK, aL, w, ad, ae, af, ag, ah, o, x, G, y, ai, aj, h int32
	var ak, al, aM, aN, aO, aP, H, I, j, J, am, an, ao, aQ, K, ap int32
	var aq, q, L, ar, as, at, aR, N, p, aS, au, av, aw int32
	_, _, _, _, _, _ = ay, aB, aF, aI, aK, aN
	d = l0 + l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O&1 != 0 {
		b = l0
		f = l1
		goto a
	}
	if O&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z + l1
	c = l0 - z
	ax = *(*int32)(unsafe.Add(a, _consts[100]))
	if c != ax {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = 3
	if W&X != X {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W & -2
	*(*int32)(unsafe.Add(a, _consts[101])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
c:
	m.StepsLeft = e
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u & -2
	*(*int32)(unsafe.Add(a, uint32(b+f))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
j:
	if uint32(j) <= 255 {
		goto k
	}
	if uint32(j) <= 16777215 {
		goto l
	}
	q = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	L = q << 2
	ar = *(*int32)(unsafe.Add(a, _consts[102]))
	as = int32(1) << (uint(q) % 32)
	if ar&as == 0 {
		goto n
	}
	if q != 31 {
		goto o
	}
	at = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[103])))
	N = j << (uint(at) % 32)
	p = aR
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aS&-8 == j {
		goto r
	}
	au = p + int32(uint32(N)>>29)&4
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if av != 0 {
		N = N << 1
		p = av
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(au+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	m.StepsLeft = e
	return
d:
	if r == 0 {
		b = c
		f = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = Y << 2
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[103])))
	if aA == c {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if c == aD {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
u:
	if g == 0 {
		b = c
		f = i
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = g
	b = c
	f = i
	goto a
y:
	g = 0
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	b = c
	f = i
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) <= 255 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c != k {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		goto y
	}
	S = R
	T = c + 16
D:
	s = S
	t = T
	l = s
	C = t
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if U != 0 {
		s = U
		t = l + 20
		l = s
		C = t
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V != 0 {
		s = V
		t = l + 16
		l = s
		C = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	g = l
	goto d
A:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != B {
		goto z
	}
	ay = 18892840
	az = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = az & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	b = c
	f = i
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	g = k
	goto d
C:
	S = Q
	T = c + 20
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[103]))) = g
	if g != 0 {
		goto v
	}
	aB = 18892844
	aC = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aC & base.I32_rotl(int32(-2), Y)
	b = c
	f = i
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = g
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ac {
		j = v
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = ak << 2
	aM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[103])))
	if aM == d {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
G:
	if h == 0 {
		goto b
	}
H:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H != 0 {
		goto I
	}
J:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = h
	goto b
K:
	h = 0
	goto e
i:
	aE = *(*int32)(unsafe.Add(a, _consts[105]))
	if aE == d {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, _consts[100]))
	if ac == d {
		goto M
	}
	v = u&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(u) <= 255 {
		goto N
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ae != 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if af == 0 {
		goto K
	}
	ag = af
	ah = d + 16
Q:
	x = ag
	y = ah
	o = x
	G = y
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ai != 0 {
		x = ai
		y = o + 20
		o = x
		G = y
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aj != 0 {
		x = aj
		y = o + 16
		o = x
		G = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	h = o
	goto e
L:
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	aF = 18892852
	aG = *(*int32)(unsafe.Add(a, _consts[106]))
	aa = aG + f
	*(*int32)(unsafe.Add(a, _consts[106])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa | 1
	aH = *(*int32)(unsafe.Add(a, _consts[100]))
	if b != aH {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ab
	*(*int32)(unsafe.Add(a, _consts[100])) = ab
	m.StepsLeft = e
	return
M:
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	aI = 18892848
	aJ = *(*int32)(unsafe.Add(a, _consts[101]))
	A = aJ + f
	*(*int32)(unsafe.Add(a, _consts[101])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
	*(*int32)(unsafe.Add(a, uint32(b+A))) = A
	m.StepsLeft = e
	return
N:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
		goto b
	}
	aK = 18892840
	aL = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aL & base.I32_rotl(int32(-2), int32(uint32(u)>>3))
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	h = n
	goto e
P:
	ag = ae
	ah = d + 20
	goto Q
E:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[103]))) = h
	if h != 0 {
		goto H
	}
	aN = 18892844
	aO = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aO & base.I32_rotl(int32(-2), ak)
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = h
	goto J
k:
	J = j & 248
	am = J + 18892880
	an = *(*int32)(unsafe.Add(a, _consts[104]))
	ao = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if an&ao == 0 {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	K = aQ
S:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	m.StepsLeft = e
	return
R:
	*(*int32)(unsafe.Add(a, _consts[104])) = int32(int64(ao) | int64(an))
	K = am
	goto S
l:
	ap = base.I32_clz(int32(uint32(j) >> 8))
	aq = 1
	q = int32(uint32(j)>>(uint(38-ap)%32))&aq | ap<<(uint(aq)%32) ^ 62
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[103]))) = b
	*(*int32)(unsafe.Add(a, _consts[102])) = int32(int64(as) | int64(ar))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 18893144
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	m.StepsLeft = e
	return
o:
	at = 25 - int32(uint32(q)>>1)
	goto p
r:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto c
}
