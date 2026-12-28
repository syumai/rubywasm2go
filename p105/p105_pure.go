package p105

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p95"
	"math"
	"unsafe"
)

func Fn296(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, db, dc, dd, de, df, l, dg, dh, di, dj, dk, dl, dm, g, F int32
	var a6, a7, G, H, i, dn, do, dp, dq, dr, ds, dt, n, du, dv, a8 int32
	var C, d, dw, dx, a9, ba, at, U, I, dy, J, bb, au, av, aw, dz int32
	var bc, dA, dB, ax, D, dC, bd, dD, ay, dE, c, V, dF, be, dG, W int32
	var dH, dI, dJ, dK, dL, X, dM, dN, dO, e, bf, bg, dP, dQ, dR, dS int32
	var dT, dU, dV, bh, dW, dX, bi, bj, Y, bk, k, dY, dZ, d0, az, bl int32
	var bm, K, bn, bo, aA, bp, bq, d1, br, bs, aB, d2, bt, d3, d4, bu int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, Z, eh, ei, ej int32
	var bv, ek, el, bw, bx, L, N, aC, em, en, eo, ep, eq, er, es, et int32
	var eu, aa, ev, ew, ex, ey, ez, eA, eB, eC, by, eD, eE, bz, eF, bA int32
	var eG, eH, eI, eJ, eK, bB, eL, eM, eN, eO, eP, bC, eQ, aD, eR, bD int32
	var aE, bE, O, eS, bF, P, ab, eT, bG, eU, aF, bH, aG, aH, f, s int32
	var E, eV, eW, eX, bI, bJ, eY, j, bK, eZ, bL, bM, bN, bO, e0, e1 int32
	var aI, aJ, e2, bP, bQ, bR, bS, e3, e4, aK, bT, bU, bV, bW, bX, e5 int32
	var bY, bZ, aL, aM, aN, aO, aP, e6, e7, e8, e9, b0, t, aQ, ac, Q int32
	var ad, fa, fb, ae, fc, fd, aR, b1, fe, b2, R, b3, b4, aS, af, aT int32
	var aU, b5, b6, b7, ag, aV, aW, ff, fg, fh, fi, fj, fk, fl, fm, ah int32
	var fn, fo, fp, fq, fr, fs, ft, fu, b8, fv, fw, b9, fx, ca, fy, fz int32
	var fA, fB, fC, cb, fD, fE, fF, fG, fH, cc, fI, aX, fJ, cd, aY, ce int32
	var cf, fK, cg, ch, aZ, ci, cj, a0, S, ai, aj, ak, al, am, fL, fM int32
	var fN, u, v, w, x, y, z, A, fO, fP, fQ, fR, fS, fT, o, fU int32
	var fV, fW int32
	var fX, h, fY, a1, fZ, ck, f0, T, a2, an, ao, B float64
	var cl, cm, a3, cn, co, cp, cq, cr, cs, ct, cu, cv, a4, cw, cx, cy int64
	var cz, cA, cB, p, f1, cC, f2, cD, f3, cE, f4, cF, f5, cG, f6, cH int64
	var f7, a5, cI, ap, cJ, cK, aq, cL, q, cM, cN, ar, cO, cP, cQ, cR int64
	var as, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da int64
	r = 0
	db = m.G1
	if db == 2 {
		goto o
	}
	g = l0
	F = r
	a6 = r
	a7 = r
	G = r
	H = r
	i = r
	h = float64(0)
p:
	dn = m.G1
	if dn == 2 {
		goto q
	}
	n = r
r:
	du = m.G1
	if du == 0 {
		goto s
	}
	C = a6
	d = a7
t:
	dw = m.G1
	if dw == 0 {
		goto u
	}
	at = F
	U = C
	I = G
v:
	dy = m.G1
	if dy == 0 {
		goto w
	}
	av = at
	aw = H
x:
	dz = m.G1
	bc = 0
	if base.B2i32(dz == bc)|base.B2i32(n == bc) != 0 {
		goto y
	}
z:
	dB = m.G1
	if dB == 0 {
		goto A
	}
	ax = av
	D = aw
B:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	c = g
	V = U
D:
	dF = m.G1
	if V != 0 {
		goto E
	}
	be = 1
F:
	if be != 0 {
		goto G
	}
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	L = ax
	N = V
	aC = I
J:
	em = m.G1
	if em|N == 0 {
		goto K
	}
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
	aD = N
M:
	eR = m.G1
	if eR != 0 {
		goto N
	}
	bD = aD >> 1
O:
	aE = bD
	bE = aD
	O = aC
P:
	eS = m.G1
	if eS == 0 {
		goto Q
	}
	P = aE
	ab = bE
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	aG = P
	aH = ab
	f = O
	s = D
	E = i
T:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
	T = h
V:
	eX = m.G1
	if eX == 0 {
		goto W
	}
	aL = aG
	aM = aH
	aN = f
	aO = s
	aP = E
	a2 = T
X:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
Z:
	e8 = m.G1
	if e8 == 0 {
		goto aa
	}
	b0 = aL
ab:
	t = b0
	aQ = aM
	ac = aN
	Q = aO
	ad = aP
	an = a2
c:
	fa = m.G1
	if fa == 0 {
		goto ac
	}
	ae = aQ
ad:
	fc = m.G1
	if fc == 0 {
		goto ae
	}
	ag = c
	aV = t
	aW = Q
af:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 5) != 0 {
		goto ag
	}
	aX = ag
ah:
	fJ = m.G1
	if fJ != 0 {
		goto ai
	}
	cd = aX >> 1
aj:
	aY = cd
	ce = aV
	cf = aW
ak:
	fK = m.G1
	if fK == 0 {
		goto al
	}
	S = aY
	ai = ce
	aj = ae
	ak = ac
	al = cf
	am = ad
	ao = an
b:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(n == 6) != 0 {
		goto am
	}
an:
	fN = m.G1
	if fN == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 36
	df = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	di = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fX = *(*float64)(unsafe.Add(a, uint32(l)+28))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g = dg
	F = dh
	a6 = dm
	a7 = di
	G = dj
	H = dk
	i = dl
	h = fX
	goto p
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = A
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(o)+28)) = B
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 36
	m.StepsLeft = b
	return 0
q:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	n = dt
	goto r
s:
	dv = m.G0
	a8 = dv - 32
	m.G0 = a8
	C = base.B2i32(g == 0)
	d = a8
	goto t
u:
	if C != 0 {
		S = g
		ai = F
		aj = C
		ak = G
		al = H
		am = i
		ao = h
		goto b
	}
	if g&3 != 0 {
		S = g
		ai = F
		aj = C
		ak = G
		al = H
		am = i
		ao = h
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if dx&31 != 12 {
		S = g
		ai = F
		aj = C
		ak = G
		al = H
		am = i
		ao = h
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ba = a9 & -2
	at = ba
	U = ba
	I = a9
	goto v
w:
	J = at
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.B2i32(J == 17199780)
	if J == 17199780 {
		ax = J
		D = bb
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if au != 0 {
		J = au
		goto ap
	}
	av = au
	aw = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn4012(m, U, 17199780)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		u = g
		v = av
		w = U
		x = I
		y = aw
		z = i
		B = h
		A = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bd = g + 20
	if I&1 == 0 {
		goto aq
	}
	ay = bd
ar:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	c = ay
	V = base.B2i32(dE&128 == 0)
	goto D
aq:
	dD = *(*int32)(unsafe.Add(a, uint32(bd)))
	ay = dD
	goto ar
E:
	be = dF
	goto F
G:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(n == 1) != 0 {
		goto as
	}
at:
	goto H
as:
	W = 0
	dH = m.G1
	if dH == 2 {
		goto au
	}
	e = c
	bf = W
	bg = W
	a1 = float64(0)
av:
	dP = m.G1
	if dP == 2 {
		goto aw
	}
	bh = W
ax:
	dW = m.G1
	if dW == 0 {
		goto ay
	}
	Y = bf
	bk = W
	k = bg
az:
	dY = m.G1
	if dY == 0 {
		goto aA
	}
	aB = Y
aB:
	d2 = m.G1
	bt = 0
	if base.B2i32(d2 == bt)|base.B2i32(bh == bt) != 0 {
		goto aC
	}
	ck = a1
aD:
	d4 = m.G1
	if d4 == 0 {
		goto aE
	}
d:
	ea = m.G1
	if ea == 0 {
		goto aF
	}
e:
	bv = 1
	ek = m.G1
	if ek == bv {
		u = c
		v = ax
		w = V
		x = I
		y = D
		z = i
		B = h
		A = bv
		goto a
	}
	goto at
au:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	dN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fY = *(*float64)(unsafe.Add(a, uint32(X)+12))
	e = dM
	bf = dN
	bg = dO
	a1 = fY
	goto av
aG:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(Z)+12)) = a1
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	goto e
aw:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bh = dV
	goto ax
ay:
	dX = m.G0
	bi = dX - 16
	m.G0 = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = bj
	bk = bj & 4
	k = bi
	goto az
aA:
	if bk != 0 {
		goto d
	}
	if Y&2 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y | 2
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = 63
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	K = az&bl - bm + int32(uint32(az)>>12)&31*3600 + int32(uint32(az)>>6)&bl*60
	bn = 86400
	if 86399 < uint32(K) {
		goto aI
	}
	bo = K
aJ:
	if K < 0 {
		goto aK
	}
	aA = bo
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aA
	bp = aA
	bq = bm
aM:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = bp + bq
	if br < 0 {
		goto aN
	}
	bs = base.B2i32(86399 < uint32(br))
aO:
	aB = d1 + bs
	goto aB
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bp = d0
	bq = dZ
	goto aM
aI:
	bo = K - bn
	goto aJ
aK:
	aA = K + bn
	goto aL
aN:
	bs = -1
	goto aO
aC:
	m.StepsLeft = b - 1
	fZ = Fn360(m, e)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aG
	}
	ck = fZ
	goto aD
aE:
	bu = 4
	m.StepsLeft = b - 1
	Fn361(m, aB, ck, k+12, k+8, k+bu)
	a = m.M
	b = m.StepsLeft
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d6 | bu
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d7&131071 | d8<<22 | d9<<17
	goto d
aF:
	m.G0 = k + 16
	goto e
I:
	bw = 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = bx
	N = base.B2i32(bx&bw == 0)
	aC = bw
	goto J
K:
	aE = L
	bE = N
	O = 0
	goto P
L:
	eo = m.G1
	if eo == 2 {
		goto aP
	}
	aa = L
aQ:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto aR
	}
	by = 0
aS:
	if base.B2i32(ev == 0)|base.B2i32(by == 0) != 0 {
		goto aT
	}
	bz = aa
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		u = c
		v = L
		w = N
		x = aC
		y = D
		z = i
		B = h
		A = 2
		goto a
	}
	aD = bC
	goto M
aP:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aa = eu
	goto aQ
aW:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + bB
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aa
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + bB
	bC = 0
	goto f
aR:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	by = eC
	goto aS
aT:
	m.StepsLeft = b - 1
	eD = Fn4718(m, aa, 2605)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto aW
	}
	bz = eD
	goto aU
aV:
	bA = 1
	bC = bz<<(uint(bA)%32) | bA
	goto f
N:
	bD = L
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bF
	ab = bF & 128
	goto R
S:
	if ab != 0 {
		aL = P
		aM = ab
		aN = O
		aO = D
		aP = i
		a2 = h
		goto X
	}
	bG = P & 1
	if bG != 0 {
		t = P
		aQ = bG
		ac = O
		Q = D
		ad = i
		an = h
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = int32(uint32(aF) >> 17)
	aG = aF
	aH = bH
	f = int32(uint32(aF)>>22) & 15
	s = bH & 31
	E = eU
	goto T
U:
	m.StepsLeft = b - 1
	f0 = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		u = c
		v = aG
		w = aH
		x = f
		y = s
		z = E
		B = h
		A = 3
		goto a
	}
	T = f0
	goto V
W:
	bI = d + 28
	bJ = d + 24
	eY = base.B2i32(f < 3)
	j = E - eY
	if base.F64_eq(T, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aX
	}
	if f < 3 {
		goto aY
	}
	aJ = f
aZ:
	e2 = base.I32_div_s(aJ*979-2919, int32(32))
	bP = j * 1461
	bQ = 2
	if j < 0 {
		goto a0
	}
	bR = int32(uint32(bP) >> (uint(bQ) % 32))
a1:
	if j < 0 {
		goto a2
	}
	e4 = base.I32_div_u_s(j, int32(100))
	aK = e4
a3:
	bT = s + e2 + bR - aK + aK>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(bT), T) != 0 {
		goto a4
	}
	bW = bT
	bX = 1
a5:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bX
	*(*int32)(unsafe.Add(a, uint32(bI))) = bW
a6:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e5
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = bY | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	t = bZ
	aQ = bY
	ac = f
	Q = s
	ad = E
	an = T
	goto c
aX:
	if f < 3 {
		goto a7
	}
	bK = f
a8:
	eZ = base.I32_div_s(bK*979-2919, int32(32))
	bL = j * 1461
	bM = 2
	if j < 0 {
		goto a9
	}
	bN = int32(uint32(bL) >> (uint(bM) % 32))
ba:
	if j < 0 {
		goto bb
	}
	e1 = base.I32_div_u_s(j, int32(100))
	aI = e1
bc:
	*(*int32)(unsafe.Add(a, uint32(bI))) = s + eZ + bN - aI + aI>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 1
	goto a6
a7:
	bK = f + 12
	goto a8
a9:
	bN = bL >> (uint(bM) % 32)
	goto ba
bb:
	bO = -1
	e0 = base.I32_div_u_s(j^bO, int32(100))
	aI = e0 ^ bO
	goto bc
aY:
	aJ = f + 12
	goto aZ
a0:
	bR = bP >> (uint(bQ) % 32)
	goto a1
a2:
	bS = -1
	e3 = base.I32_div_u_s(j^bS, int32(100))
	aK = e3 ^ bS
	goto a3
a4:
	bU = 0
	if f < 3 {
		goto bd
	}
	bV = bU
be:
	bW = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(E+bV+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aJ+1), float64(30.6001)))), base.F64_convert_i32_s(s)), float64(-1524)))
	bX = bU
	goto a5
bd:
	bV = -1
	goto be
Y:
	m.StepsLeft = b - 1
	Fn365(m, c)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		u = c
		v = aL
		w = aM
		x = aN
		y = aO
		z = aP
		B = a2
		A = 4
		goto a
	}
	goto Z
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = e9
	goto ab
ac:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fb
	ae = base.B2i32(t&128 == 0)
	goto ad
ae:
	if ae == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	b5 = 1
	b6 = t
	b7 = Q
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	aY = b5
	ce = b6
	cf = b7
	goto ak
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	ag = aU
	aV = af
	aW = aT
	goto af
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aU&1 == 0 {
		goto bh
	}
	b5 = aU
	b6 = af
	b7 = aT
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = t | 2
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = 63
	fe = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = aR&b1 - fe
	R = b2 + int32(uint32(aR)>>12)&31*3600 + int32(uint32(aR)>>6)&b1*60
	b3 = 86400
	if 86399 < uint32(R) {
		goto bj
	}
	b4 = R
bk:
	if R < 0 {
		goto bl
	}
	aS = b4
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	af = aS
	aT = b2
	goto g
bf:
	if t&2 == 0 {
		goto bi
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = fd
	aT = Q
	goto g
bj:
	b4 = R - b3
	goto bk
bl:
	aS = R + b3
	goto bm
ag:
	fg = m.G1
	if fg == 2 {
		goto bn
	}
	ah = ag
bo:
	fn = m.G1
	fo = m.G1
	if fo == 2 {
		goto bp
	}
	b8 = 0
bq:
	if base.B2i32(fn == 0)|base.B2i32(b8 == 0) != 0 {
		goto br
	}
	b9 = ah
bs:
	fx = m.G1
	if fx == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fI = m.G1
	if fI == 1 {
		u = ag
		v = aV
		w = ae
		x = ac
		y = aW
		z = ad
		B = an
		A = 5
		goto a
	}
	aX = cc
	goto ah
bn:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	ah = fm
	goto bo
bu:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cb = 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cb
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = ah
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + cb
	cc = 0
	goto h
bp:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	b8 = fu
	goto bq
br:
	m.StepsLeft = b - 1
	fv = Fn4718(m, ah, 2605)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bu
	}
	b9 = fv
	goto bs
bt:
	ca = 1
	cc = b9<<(uint(ca)%32) | ca
	goto h
ai:
	cd = aX
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aY
	cg = 24
	cl = *(*int64)(unsafe.Add(a, _consts[0]))
	ch = d + cg
	cm = *(*int64)(unsafe.Add(a, _consts[1]))
	aZ = d
	a3 = cm ^ 7237128888997146477
	cn = cl ^ 7816392313619706465
	co = cl ^ 8317987319222330741
	cp = cm ^ 8387220255154660723
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int64)(unsafe.Add(a, uint32(aZ)))
	cr = cq ^ cp
	cs = cr + cn
	ct = a3 + co
	cu = ct ^ base.I64_rotl(a3, int64(13))
	cv = cs + cu
	a4 = cv ^ base.I64_rotl(cu, int64(17))
	cw = base.I64_rotl(cr, int64(16)) ^ cs
	cx = 32
	cy = cw + base.I64_rotl(ct, cx)
	cz = base.I64_rotl(cw, int64(21)) ^ cy
	cA = base.I64_rotl(cv, cx)
	cB = cq ^ cy
	ci = aZ + 8
	if ci != ch {
		aZ = ci
		a3 = a4
		cn = cA
		co = cB
		cp = cz
		goto bv
	}
	p = base.I64_extend_i32_u(cg) << 56
	switch int32(-1) {
	case 0:
		cH = p
		goto i
	case 1:
		cG = p
		goto j
	case 2:
		cF = p
		goto k
	case 3:
		cE = p
		goto l
	case 4:
		cD = p
		goto m
	case 5:
		cC = p
		goto n
	case 6:
		goto bw
	default:
		a5 = p
	}
bx:
	cI = a5 ^ cz
	ap = 16
	cJ = cA + cI
	cK = base.I64_rotl(cI, ap) ^ cJ
	aq = 21
	cL = a4 + cB
	q = 32
	cM = cK + base.I64_rotl(cL, q)
	cN = base.I64_rotl(cK, aq) ^ cM
	ar = 13
	cO = cL ^ base.I64_rotl(a4, ar)
	cP = cJ + cO
	cQ = base.I64_rotl(cP, q) ^ 255 + cN
	cR = base.I64_rotl(cN, ap) ^ cQ
	as = 17
	cS = cP ^ base.I64_rotl(cO, as)
	cT = cS + (a5 ^ cM)
	cU = base.I64_rotl(cT, q) + cR
	cV = base.I64_rotl(cR, aq) ^ cU
	cW = cT ^ base.I64_rotl(cS, ar)
	cX = cW + cQ
	cY = base.I64_rotl(cX, q) + cV
	cZ = base.I64_rotl(cV, ap) ^ cY
	c0 = base.I64_rotl(cW, as) ^ cX
	c1 = c0 + cU
	c2 = base.I64_rotl(c1, q) + cZ
	c3 = base.I64_rotl(cZ, aq) ^ c2
	c4 = base.I64_rotl(c0, ar) ^ c1
	c5 = c4 + cY
	c6 = base.I64_rotl(c5, q) + c3
	c7 = base.I64_rotl(c4, as) ^ c5
	c8 = base.I64_rotl(c7, ar) ^ (c7 + c2)
	c9 = c8 + c6
	da = base.I64_rotl(base.I64_rotl(c3, ap)^c6, aq) ^ base.I64_rotl(c8, as) ^ base.I64_rotl(c9, q) ^ c9
	cj = base.I32_wrap_i64(int64(uint64(da)>>(uint(q)%64)) ^ da)
	m.G0 = d + 32
	a0 = 1
	m.StepsLeft = b
	return (cj&1073741823|int32(uint32(cj)>>(uint(a0)%32))&1073741824)<<(uint(a0)%32) | a0
i:
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(ch))))
	a5 = cH | f7
	goto bx
j:
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(d+25))))
	cH = f6<<8 | cG
	goto i
k:
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(d+26))))
	cG = f5<<16 | cF
	goto j
l:
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	cF = f4<<24 | cE
	goto k
m:
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	cE = f3<<32 | cD
	goto l
n:
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	cD = f2<<40 | cC
	goto m
bw:
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(d+30))))
	cC = f1<<48 | p
	goto n
am:
	m.StepsLeft = b - 1
	Fn4013(m, S, 16871255)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		u = S
		v = ai
		w = aj
		x = ak
		y = al
		z = am
		B = ao
		A = 6
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn340(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, be, f, aG, C int32
	var D, j, E, bf, bg, bh, bi, bj, bk, bl, i, bm, w, bn, bo, aH int32
	var aI, V, an, W, bp, F, aJ, ao, ap, aq, bq, aK, br, bs, ar, as int32
	var bt, aL, bu, at, bv, bw, X, Y, d, bx, au, by, bz, bA, bB, bC int32
	var G, bD, bE, bF, bG, bH, av, aw, Z, aM, aN, bI, bJ, bK, bL, bM int32
	var bN, bO, aO, bP, bQ, ax, aP, bR, bS, bT, ay, az, bU, aQ, bV, bW int32
	var aR, bX, bY, bZ, b0, b1, b2, b3, H, b4, b5, b6, aS, aT, b7, c int32
	var b8, aU, e, aa, k, x, b9, ca, l, cb, aV, aW, aA, ab, ac, cc int32
	var ad, aB, aC, cd, ce, cf, aX, cg, ch, ae, aY, y, I, ci, cj, g int32
	var ck, aZ, a0, aD, af, ag, cl, ah, aE, aF, cm, cn, co, a1, cp, cq int32
	var h, cr, z, J, K, L, N, O, cs, ct, cu, P, Q, A, R, S int32
	var T, cv, cw, cx, ai, aj, U, ak, al, am, cy, cz, cA, n, o, p int32
	var q, r, s, t, cB, cC, cD, cE, cF, cG, B, cH, cI, cJ int32
	var cK, cL, cM, a2, cN, cO, cP, a3 int64
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	f = l0
	aG = u
	C = u
	D = u
	j = u
	E = u
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	i = u
i:
	bm = m.G1
	if bm != 0 {
		goto j
	}
	w = base.B2i32(f == 0)
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	V = w
	an = C
	W = D
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ap = an
	aq = E
o:
	bq = m.G1
	aK = 0
	if base.B2i32(bq == aK)|base.B2i32(i == aK) != 0 {
		goto p
	}
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ar = ap
	as = aq
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	X = f
	Y = V
	d = W
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	c = ar
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	e = X
	aa = Y
	k = j
	x = as
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	aA = aa
	ab = k
	ac = x
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	aC = aA
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	aX = aC
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	aY = aX
	y = ab
	I = ac
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aD = aY
	af = y
	ag = I
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
	aF = aD
M:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	a1 = aF
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	z = e
	J = a1
	K = c
	L = d
	N = af
	O = ag
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
T:
	cu = m.G1
	if cu == 0 {
		goto U
	}
	P = z
	Q = J
	A = K
	R = L
	S = N
	T = O
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	cx = m.G1
	if cx == 0 {
		goto X
	}
	ai = P
	aj = Q
	U = A
	ak = R
	al = S
	am = T
d:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = a9
	aG = be
	C = ba
	D = bb
	j = bc
	E = bd
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = t
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = s
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	m.StepsLeft = b
	return 0
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	i = bl
	goto i
j:
	w = aG
	goto k
l:
	if w != 0 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	if f&3 != 0 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&31 != 12 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = aH & -2
	V = aH
	an = aI
	W = aI
	goto m
n:
	F = an
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = base.B2i32(F == 17199780)
	if F == 17199780 {
		ar = F
		as = aJ
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ao != 0 {
		F = ao
		goto ab
	}
	ap = ao
	aq = aJ
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, W, 17199780)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		n = f
		o = V
		p = ap
		q = W
		r = j
		s = aq
		t = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aL = f + 20
	if V&1 == 0 {
		goto ac
	}
	at = aL
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(at)))
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	X = bw
	Y = bv
	d = at
	goto u
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(aL)))
	at = bu
	goto ad
v:
	au = 0
	by = m.G1
	if by == 2 {
		goto ae
	}
	av = X
	aw = 36
	Z = 17199780
	aM = au
	aN = au
af:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	aO = au
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	ay = aM
	az = aN
aj:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ak
	}
	aR = Z
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	b7 = m.G1
	if b7 == aT {
		n = X
		o = Y
		p = ar
		q = d
		r = j
		s = as
		t = aT
		goto a
	}
	c = aS
	goto w
ae:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+16))
	av = bD
	aw = bE
	Z = bF
	aM = bH
	aN = bG
	goto af
an:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	aS = 0
	goto e
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aO = bO
	goto ah
ai:
	bQ = m.G0
	ax = bQ - 16
	m.G0 = ax
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aP
	bR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+328)))
	ay = bT
	az = ax
	goto aj
ak:
	m.StepsLeft = b - 1
	bV = Fn4467(m, ay, av, aw, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto an
	}
	aR = bV
	goto al
am:
	m.G0 = az + 16
	aS = aR
	goto e
x:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = c + 20
	aa = Y & 128
	k = aU & 1
	x = aU
	goto y
z:
	if aa != 0 {
		aY = aa
		y = k
		I = x
		goto I
	}
	if k == 0 {
		goto ao
	}
	l = e
ap:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(l))) = 1
	if c == 0 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	if c&3 != 0 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = aV & -2
	aA = aW
	ab = aV
	ac = aW
	goto A
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ca
	goto ap
B:
	ad = aA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17199780 {
		aX = ad
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aB != 0 {
		ad = aB
		goto aq
	}
	aC = aB
	goto C
D:
	m.StepsLeft = b - 1
	Fn4012(m, ac, 17199780)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = e
		o = aC
		p = c
		q = d
		r = ab
		s = ac
		t = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ab&1 == 0 {
		goto ar
	}
	ae = e
as:
	cK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = cM
	m.StepsLeft = b
	return c
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = ch
	goto as
J:
	if y == 0 {
		goto at
	}
	g = e
au:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 5335732447000657921
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(g))) = 131
	if c == 0 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	if c&3 != 0 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck&31 != 12 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = aZ & -2
	aD = a0
	af = aZ
	ag = a0
	goto K
at:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	g = cj
	goto au
L:
	ah = aD
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 17199780 {
		a1 = ah
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if aE != 0 {
		ah = aE
		goto av
	}
	aF = aE
	goto M
N:
	m.StepsLeft = b - 1
	Fn4012(m, ag, 17199780)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = e
		o = aF
		p = c
		q = d
		r = af
		s = ag
		t = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if af&1 == 0 {
		goto aw
	}
	h = e
ax:
	cN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cP
	a3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(h))) = base.I32_wrap_i64(a3) | 10
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cr & 66977792
	m.StepsLeft = b
	return c
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	h = cq
	goto ax
S:
	m.StepsLeft = b - 1
	Fn4013(m, z, 16871255)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = z
		o = J
		p = K
		q = L
		r = N
		s = O
		t = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn4013(m, A, 16871255)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		n = P
		o = Q
		p = A
		q = R
		r = S
		s = T
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn4013(m, U, 16871255)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = ai
		o = aj
		p = U
		q = ak
		r = al
		s = am
		t = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aI, aJ, aK, aL, aM, n, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, E, S, w, T, U, ag, ah, V, ai, p, aX, aY, aZ, a0, a1 int32
	var a2, a3, e, a4, a5, aj, a6, x, f, y, a7, ak, a8, al, a9, ba int32
	var W, bb, F, bc, q, bd, X, be, bf, c, bg, G, bh, bi, z, bj int32
	var am, bk, bl, bm, Y, bn, H, bo, I, bp, an, bq, br, d, bs, bt int32
	var A, bu, ao, bv, bw, bx, Z, by, J, bz, K, bA, ap, bB, bC, r int32
	var bD, bE, B, bF, aq, bG, bH, bI, aa, bJ, s, bK, L, bL, bM, bN int32
	var bO, ar, N, bP, O, bQ, bR, bS, bT, as, v, bU, at, C, au, bV int32
	var av, bW, ab, bX, bY, bZ, b0, b1, ac, b2, b3, b4, D, aw, ax, b5 int32
	var b6, b7, b8, b9, ca, cb, ay, cc, az, cd, P, Q, ce, aA, ad, cf int32
	var cg, t, ch, ae, aB, ci, aC, aD, cj, ck, cl, cm, cn, co, af, cp int32
	var cq, cr, aE, cs, aF, R, ct, cu, cv, cw, cx, cy, cz, cA, aG, aH int32
	var cB, g, h, i, j, k, l, cC, cD, cE, cF, cG, cH, o, cI, cJ int32
	var cK int32
	_, _ = cv, cy
	u = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	E = l0
	S = l1
	w = l2
	T = l3
	U = l4
	ag = u
	ah = u
	V = u
	ai = u
	p = u
d:
	aX = m.G1
	if aX == 2 {
		goto e
	}
	e = u
f:
	a4 = m.G1
	if a4 == 0 {
		goto g
	}
	x = ag
	f = ah
	y = ai
h:
	a7 = m.G1
	if y != 0 {
		goto i
	}
	ak = 1
j:
	if ak != 0 {
		goto k
	}
	F = y
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	q = V
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	c = F
p:
	bg = m.G1
	if bg != 0 {
		goto q
	}
	G = base.B2i32(c == 2)
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	z = x
t:
	bj = m.G1
	if z != 0 {
		goto u
	}
	am = 1
v:
	if am != 0 {
		goto w
	}
	H = z
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	I = G
z:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	d = H
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	A = I
D:
	bu = m.G1
	if A != 0 {
		goto E
	}
	ao = 1
F:
	if ao != 0 {
		goto G
	}
	J = A
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	K = q
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	r = J
L:
	bD = m.G1
	if bD == 0 {
		goto M
	}
	B = K
N:
	bF = m.G1
	if B != 0 {
		goto O
	}
	aq = 1
P:
	if aq != 0 {
		goto Q
	}
	s = B
R:
	bK = m.G1
	if bK != 0 {
		goto S
	}
	L = base.B2i32(r&1 == 0)
T:
	bL = m.G1
	if L|bL != 0 {
		goto U
	}
	N = r >> 1
V:
	bP = m.G1
	if bP != 0 {
		goto W
	}
	O = base.B2i32(d&1 == 0)
X:
	bQ = m.G1
	if O|bQ != 0 {
		goto Y
	}
	v = d >> 1
Z:
	bU = m.G1
	if bU != 0 {
		goto aa
	}
	at = N - v
	C = at
	au = base.B2i32(at+1073741824 < 0)
ab:
	bV = m.G1
	if au|bV == 0 {
		goto ac
	}
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
	aF = C
ae:
	R = aF
af:
	ct = m.G1
	if ct == 0 {
		goto ag
	}
ah:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 10) != 0 {
		goto ai
	}
aj:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 11) != 0 {
		goto ak
	}
al:
	cA = m.G1
	if cA != 0 {
		goto am
	}
	aG = 1
an:
	aH = aG
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 40
	aM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	E = aN
	S = aW
	w = aO
	T = aP
	U = aQ
	ag = aR
	ah = aS
	V = aT
	ai = aU
	p = aV
	goto d
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = l
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = k
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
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
	e = a3
	goto f
g:
	a5 = m.G0
	aj = a5 + -64
	m.G0 = aj
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	x = 0
	f = aj
	y = a6
	goto h
i:
	ak = a7
	goto j
k:
	a8 = m.G1
	al = 0
	if base.B2i32(a8 == al)|base.B2i32(e == al) != 0 {
		goto aq
	}
	W = y
ar:
	bb = m.G1
	if bb == 0 {
		goto as
	}
at:
	F = W
	goto l
aq:
	m.StepsLeft = b - 1
	a9 = Fn7932(m, 16857779, 5)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = w
		h = x
		i = V
		j = y
		k = p
		l = 0
		goto a
	}
	W = a9
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[4])) = W
	goto at
m:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = E
	q = f + 48
	goto n
o:
	X = 1
	m.StepsLeft = b - 1
	be = Fn8618(m, w, F, X, q)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == X {
		g = w
		h = x
		i = q
		j = F
		k = p
		l = X
		goto a
	}
	c = be
	goto p
q:
	G = w
	goto r
s:
	if G != 0 {
		aH = x
		goto ao
	}
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	z = bi
	goto t
u:
	am = bj
	goto v
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 2) != 0 {
		goto au
	}
	Y = z
av:
	bn = m.G1
	if bn == 0 {
		goto aw
	}
ax:
	H = Y
	goto x
au:
	m.StepsLeft = b - 1
	bl = Fn7932(m, 16844631, 5)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = G
		h = z
		i = q
		j = c
		k = p
		l = 2
		goto a
	}
	Y = bl
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[5])) = Y
	goto ax
y:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 1
	I = f + 32
	goto z
A:
	an = 1
	m.StepsLeft = b - 1
	bq = Fn8618(m, c, H, an, I)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == an {
		g = I
		h = H
		i = q
		j = c
		k = p
		l = 3
		goto a
	}
	d = bq
	goto B
C:
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	A = bt
	goto D
E:
	ao = bu
	goto F
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 4) != 0 {
		goto ay
	}
	Z = A
az:
	by = m.G1
	if by == 0 {
		goto aA
	}
aB:
	J = Z
	goto H
ay:
	m.StepsLeft = b - 1
	bw = Fn7932(m, 16892930, 3)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		g = A
		h = d
		i = q
		j = c
		k = p
		l = 4
		goto a
	}
	Z = bw
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[6])) = Z
	goto aB
I:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	K = f + 16
	goto J
K:
	ap = 1
	m.StepsLeft = b - 1
	bB = Fn8618(m, c, J, ap, K)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ap {
		g = J
		h = d
		i = K
		j = c
		k = p
		l = 5
		goto a
	}
	r = bB
	goto L
M:
	bE = *(*int32)(unsafe.Add(a, _consts[7]))
	B = bE
	goto N
O:
	aq = bF
	goto P
Q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 6) != 0 {
		goto aC
	}
	aa = B
aD:
	bJ = m.G1
	if bJ == 0 {
		goto aE
	}
aF:
	s = aa
	goto R
aC:
	m.StepsLeft = b - 1
	bH = Fn7932(m, 16941515, 3)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = r
		h = d
		i = B
		j = c
		k = p
		l = 6
		goto a
	}
	aa = bH
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[7])) = aa
	goto aF
S:
	L = p
	goto T
U:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 7) != 0 {
		goto aG
	}
	ar = r
aH:
	N = ar
	goto V
aG:
	m.StepsLeft = b - 1
	bN = Fn5894(m, r)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = r
		h = d
		i = s
		j = c
		k = L
		l = 7
		goto a
	}
	ar = bN
	goto aH
W:
	O = L
	goto X
Y:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 8) != 0 {
		goto aI
	}
	as = O
aJ:
	v = as
	goto Z
aI:
	m.StepsLeft = b - 1
	bS = Fn5894(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		g = N
		h = d
		i = s
		j = c
		k = O
		l = 8
		goto a
	}
	as = bS
	goto aJ
aa:
	C = N
	au = v
	goto ab
ac:
	av = 1
	R = C<<(uint(av)%32) | av
	goto af
ad:
	ab = 0
	bX = m.G1
	if bX == 2 {
		goto aK
	}
	D = C
	aw = ab
	ax = ab
aL:
	b5 = m.G1
	if b5 == 2 {
		goto aM
	}
	ay = ab
aN:
	cc = m.G1
	if cc == 0 {
		goto aO
	}
	P = aw
	Q = ax
aP:
	ce = m.G1
	aA = 0
	if base.B2i32(ce == aA)|base.B2i32(ay == aA) != 0 {
		goto aQ
	}
	t = P
aR:
	ch = m.G1
	if ch == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cs = m.G1
	if cs == 1 {
		g = C
		h = d
		i = s
		j = c
		k = v
		l = 9
		goto a
	}
	aF = aE
	goto ae
aK:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	D = b2
	aw = b3
	ax = b4
	goto aL
aT:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(af))) = D
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = Q
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	aE = 0
	goto b
aM:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ay = cb
	goto aN
aO:
	az = D >> 31
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	P = cd
	Q = az ^ D - az
	goto aP
aQ:
	ad = 1
	m.StepsLeft = b - 1
	cf = Fn3245(m, P, ad, ad)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == ad {
		goto aT
	}
	t = cf
	goto aR
aS:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae&16384 != 0 {
		goto aU
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = Q
	aC = ae
	aD = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = aD
	if D < 0 {
		goto aW
	}
aX:
	aE = t
	goto b
aU:
	aB = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	aC = aB
	aD = Q
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(t))) = aC & -8193
	goto aX
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto ah
ai:
	m.StepsLeft = b - 1
	cv = Fn8618(m, E, s, 3, f)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = R
		h = d
		i = s
		j = c
		k = v
		l = 10
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	cy = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = R
		h = d
		i = s
		j = c
		k = v
		l = 11
		goto a
	}
	goto al
am:
	aG = d
	goto an
ap:
	m.G0 = f - -64
	m.StepsLeft = b
	return aH
}
func Fn417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, eM, eN, eO, eP, eQ, z, eR, eS, eT, eU, eV, eW, eX, eY, s int32
	var ax, cS, bW, cT, aN, ay, Q, eZ, e0, e1, e2, e3, e4, e5, g, e6 int32
	var cU, cV, bX, az, e7, cW, bY, e8, e9, fa, fb, fc, aO, fd, fe, ff int32
	var fg, u, c, cX, cY, fh, fi, fj, fk, fl, fm, fn, bZ, fo, cZ, R int32
	var D, fp, fq, b0, b1, S, fr, c0, c1, b2, c2, fs, b3, ft, b4, b5 int32
	var fu, fv, aP, aQ, b6, aR, fw, c3, fx, fy, c4, T, U, E, V, fz int32
	var c5, c6, c7, c8, fA, fB, b7, fC, c9, fD, fE, da, db, dc, dd, de int32
	var fF, fG, fH, fI, fJ, fK, aS, fL, fM, fN, df, fO, v, fP, F, fQ int32
	var dg, b8, fR, fS, fT, fU, fV, aT, fW, fX, fY, fZ, w, d, dh, di int32
	var f0, f1, f2, f3, f4, f5, f6, b9, f7, dj, W, G, f8, f9, ca, cb int32
	var X, ga, dk, dl, cc, dm, gb, cd, gc, ce, cf, gd, ge, aU, aV, cg int32
	var aW, gf, dn, gg, gh, do, Y, Z, H, aa, gi, dp, dq, dr, ds, gj int32
	var gk, ch, gl, dt, gm, gn, du, dv, dw, dx, dy, gp, gq, gr, gs, gt int32
	var gu, aX, gv, gw, gx, dz, dA, gy, h, gz, ci, gA, gB, gC, gD, gE int32
	var aY, gF, gG, gH, gI, x, e, dB, dC, gJ, gK, gL, gM, gN, gO, gP int32
	var cj, gQ, dD, ab, I, gR, gS, ck, cl, ac, gT, dE, dF, cm, dG, gU int32
	var cn, gV, co, cp, gW, gX, aZ, a0, cq, a1, gY, dH, gZ, g0, dI, ad int32
	var ae, J, af, g1, dJ, dK, dL, dM, g2, g3, cr, g4, dN, g5, g6, dO int32
	var dP, dQ, dR, dS, g7, g8, g9, ha, hb, hc, a2, hd, he, hf, dT, hg int32
	var q, hh, cs, hi, hj, hk, hl, hm, a3, hn, ho, hp, hq, y, f, dU int32
	var dV, hr, hs, ht, hu, hv, hw, hx, ct, hy, dW, ag, K, hz, hA, cu int32
	var cv, ah, hB, dX, dY, cw, dZ, hC, cx, hD, cy, cz, hE, hF, a4, a5 int32
	var cA, a6, hG, d0, hH, hI, d1, ai, aj, L, ak, hJ, d2, d3, d4, d5 int32
	var hK, hL, cB, hM, d6, hN, hO, d7, d8, d9, ea, eb, hP, hQ, hR, hS int32
	var hT, hU, a7, hV, hW, hX, ec, hY, r, hZ, h0, h1, ed, h2, al, h3 int32
	var am, aA, h4, ee, h5, ef, h6, h7, cC, h8, cD, h9, ia, A, ib, aB int32
	var ic, id, ie, ig, ih, an, ii, ij, ik, il, im, in, cE, ao, a8, eg int32
	var a9, ba, io, ip, iq, ir, is, it, iu, aC, iv, iw, bb, bc, N, ix int32
	var eh, iy, iz, ei, iA, iB, bd, iC, ej, iD, iE, cF, ek, iF, iG, el int32
	var em, iH, be, bf, bg, iI, iJ, iK, aD, iL, cG, iM, iN, bh, iO, iP int32
	var iQ, bi, iR, en, bj, bk, bl, bm, bn, iS, iT, iU, iV, iW, iX, ap int32
	var iY, iZ, i0, eo, i1, t, i2, i3, ep, i4, i5, bo, i6, i7, i8, eq int32
	var i9, ja, aE, jb, er, jc, jd, je, cH, jf, cI, jg, jh, aF, ji, aG int32
	var jj, jk, jl, jm, jn, aq, jo, jp, jq, jr, js, jt, cJ, ar, bp, es int32
	var bq, br, ju, jv, jw, jx, jy, jz, jA, aH, jB, jC, bs, bt, O, jD int32
	var et, jE, jF, eu, jG, jH, bu, jI, ev, jJ, jK, cK, ew, jL, jM, ex int32
	var ey, jN, bv, bw, bx, jO, jP, jQ, aI, jR, cL, jS, jT, by, jU, jV int32
	var jW, bz, jX, ez, bA, bB, bC, bD, bE, jY, jZ, j0, j1, j2, j3, as int32
	var j4, j5, j6, eA, j7, at, j8, j9, ka, eB, kb, kc, aJ, kd, eC, ke int32
	var kf, kg, cM, kh, cN, ki, kj, bF, kk, aK, kl, km, kn, ko, kp, au int32
	var kq, kr, ks, kt, ku, kv, cO, av, bG, eD, bH, bI, kw, kx, ky, kz int32
	var kA, kB, kC, aL, kD, kE, bJ, bK, P, kF, eE, kG, kH, eF, kI, kJ int32
	var bL, kK, eG, kL, kM, cP, eH, kN, kO, eI, eJ, kP, bM, bN, bO, kQ int32
	var kR, kS, aM, kT, cQ, kU, kV, bP, kW, kX, kY, bQ, kZ, eK, bR, bS int32
	var bT, bU, bV, k0, k1, k2, k3, k4, k5, aw, k6, k7, k8, eL, k9, cR int32
	var la, lb, lc, ld, i, j, k, l, n, o, p, le, lf, lg, lh, li int32
	var lj, B, lk, ll, lm int32
	_ = lb
	C = 0
	eM = m.G1
	if eM == 2 {
		goto x
	}
	s = l0
	ax = l1
	cS = C
	bW = C
	cT = C
	aN = C
	ay = C
	Q = C
y:
	eZ = m.G1
	if eZ == 2 {
		goto z
	}
	g = C
A:
	e6 = m.G1
	if e6 == 0 {
		goto B
	}
	bX = cS
	az = cT
C:
	e7 = m.G1
	cW = 0
	if base.B2i32(e7 == cW)|base.B2i32(g == cW) != 0 {
		goto D
	}
	v = bW
E:
	fP = m.G1
	if fP != 0 {
		goto F
	}
	F = v + 16
G:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	h = aN
I:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	q = ay
K:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	r = Q
M:
	hZ = m.G1
	if hZ == 0 {
		goto N
	}
	am = s
	aA = F
O:
	h4 = m.G1
	if aA != 0 {
		goto P
	}
	ee = 1
Q:
	if ee != 0 {
		goto R
	}
	cD = aA
S:
	h9 = m.G1
	if h9 == 0 {
		goto T
	}
	A = cD
U:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	t = v
W:
	i2 = m.G1
	if i2 == 0 {
		goto X
	}
Y:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	bo = am
aa:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	eq = bo
ac:
	i9 = m.G1
	if i9 == 0 {
		goto ad
	}
	aE = eq
ae:
	jb = m.G1
	if aE != 0 {
		goto af
	}
	er = 1
ag:
	if er != 0 {
		goto ah
	}
	cI = aE
ai:
	jg = m.G1
	if jg == 0 {
		goto aj
	}
	aF = cI
ak:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	at = A
am:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(g == 10) != 0 {
		goto an
	}
	eB = aF
ao:
	kb = m.G1
	if kb == 0 {
		goto ap
	}
	aJ = eB
aq:
	kd = m.G1
	if aJ != 0 {
		goto ar
	}
	eC = 1
as:
	if eC != 0 {
		goto at
	}
	cN = aJ
au:
	ki = m.G1
	if ki == 0 {
		goto av
	}
	bF = cN
aw:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(g == 12) != 0 {
		goto ax
	}
	cR = at
ay:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(g == 13) != 0 {
		goto az
	}
aA:
	ld = m.G1
	if ld == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 32
	eQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(z)))
	eS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	s = eR
	ax = eY
	cS = eS
	bW = eT
	cT = eU
	aN = eV
	ay = eW
	Q = eX
	goto y
a:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = p
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = o
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 32
	m.StepsLeft = b
	return 0
z:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	g = e5
	goto A
B:
	cU = m.G0
	cV = cU - 16
	m.G0 = cV
	bX = cU
	az = cV
	goto C
D:
	bY = 0
	e8 = m.G1
	if e8 == 2 {
		goto aC
	}
	u = 1
	c = s
	cX = bY
	cY = bY
aD:
	fh = m.G1
	if fh == 2 {
		goto aE
	}
	bZ = bY
aF:
	fo = m.G1
	if fo == 0 {
		goto aG
	}
	R = cX
	D = cY
aH:
	fp = m.G1
	if fp == 0 {
		goto aI
	}
	aP = u
	aQ = c
	b6 = R
	aR = D
aJ:
	fw = m.G1
	c3 = 0
	if base.B2i32(fw == c3)|base.B2i32(bZ == c3) != 0 {
		goto aK
	}
	c4 = b6
aL:
	T = aP
	U = aQ
	E = c4
	V = aR
b:
	fz = m.G1
	if fz == 0 {
		goto aM
	}
	c5 = T
	c6 = U
	c7 = E
	c8 = V
aN:
	fA = m.G1
	if fA == 0 {
		goto aO
	}
	b7 = c5
aP:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(bZ == 1) != 0 {
		goto aQ
	}
aR:
	fE = m.G1
	if fE == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fO = m.G1
	if fO == 1 {
		i = s
		j = bX
		k = bW
		l = aN
		n = ay
		o = Q
		p = 0
		goto a
	}
	v = df
	goto E
aC:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aO)))
	fe = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	u = fd
	c = fg
	cX = fe
	cY = ff
	goto aD
k:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = de
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = da
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 16
	df = 0
	goto j
aE:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bZ = fn
	goto aF
aG:
	cZ = 2
	R = cZ
	D = base.B2i32(c == cZ)
	goto aH
aI:
	if D != 0 {
		T = u
		U = c
		E = R
		V = D
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if fq == 0 {
		c5 = u
		c6 = c
		c7 = R
		c8 = D
		goto aN
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if b0 <= u {
		T = u
		U = c
		E = R
		V = D
		goto b
	}
	if u < 0 {
		goto aT
	}
	S = u
aU:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fr&32 == 0 {
		goto aV
	}
	c2 = 2
	fs = *(*int32)(unsafe.Add(a, uint32(c+44)))
	b3 = *(*int32)(unsafe.Add(a, uint32(fs+S<<(uint(c2)%32))))
	if b3 == -1 {
		T = S
		U = c
		E = c2
		V = b3
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+48)))
	b4 = b3
	b5 = ft
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fv = *(*int32)(unsafe.Add(a, uint32(b5+S<<2)))
	aP = fv - b4
	aQ = fu
	b6 = b5
	aR = b4
	goto aJ
aT:
	b1 = u + b0
	if b1 <= 0 {
		T = b1
		U = c
		E = R
		V = D
		goto b
	}
	S = b1
	goto aU
aV:
	c0 = 2
	c1 = c + 36
	b2 = *(*int32)(unsafe.Add(a, uint32(c1+S<<(uint(c0)%32))))
	if b2 == -1 {
		T = S
		U = c
		E = c0
		V = b2
		goto b
	}
	b4 = b2
	b5 = c1 + b0<<2
	goto aW
aK:
	m.StepsLeft = b - 1
	fx = Fn7614(m, aQ, aR, aP)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		da = aP
		db = aQ
		dc = b6
		dd = aR
		de = 0
		goto k
	}
	c4 = fx
	goto aL
aM:
	df = E
	goto j
aO:
	fB = *(*int32)(unsafe.Add(a, _consts[9]))
	b7 = fB
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3986(m, b7, 16909718, 0)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fD = m.G1
	if fD == c9 {
		da = b7
		db = c6
		dc = c7
		dd = c8
		de = c9
		goto k
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = bX
	goto G
H:
	dg = 2
	b8 = 0
	fR = m.G1
	if fR == dg {
		goto aX
	}
	w = dg
	d = s
	dh = b8
	di = b8
aY:
	f0 = m.G1
	if f0 == 2 {
		goto aZ
	}
	b9 = b8
a0:
	f7 = m.G1
	if f7 == 0 {
		goto a1
	}
	W = dh
	G = di
a2:
	f8 = m.G1
	if f8 == 0 {
		goto a3
	}
	aU = w
	aV = d
	cg = W
	aW = G
a4:
	gf = m.G1
	dn = 0
	if base.B2i32(gf == dn)|base.B2i32(b9 == dn) != 0 {
		goto a5
	}
	do = cg
a6:
	Y = aU
	Z = aV
	H = do
	aa = aW
c:
	gi = m.G1
	if gi == 0 {
		goto a7
	}
	dp = Y
	dq = Z
	dr = H
	ds = aa
a8:
	gj = m.G1
	if gj == 0 {
		goto a9
	}
	ch = dp
ba:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(b9 == 1) != 0 {
		goto bb
	}
bc:
	gn = m.G1
	if gn == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dA = 1
	gy = m.G1
	if gy == dA {
		i = s
		j = F
		k = v
		l = aN
		n = ay
		o = Q
		p = dA
		goto a
	}
	h = dz
	goto I
aX:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aT)))
	fX = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	w = fW
	d = fZ
	dh = fX
	di = fY
	goto aY
m:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = dy
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = du
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dx
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	dz = 0
	goto l
aZ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	b9 = f6
	goto a0
a1:
	dj = 2
	W = dj
	G = base.B2i32(d == dj)
	goto a2
a3:
	if G != 0 {
		Y = w
		Z = d
		H = W
		aa = G
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if f9 == 0 {
		dp = w
		dq = d
		dr = W
		ds = G
		goto a8
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if ca <= w {
		Y = w
		Z = d
		H = W
		aa = G
		goto c
	}
	if w < 0 {
		goto be
	}
	X = w
bf:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ga&32 == 0 {
		goto bg
	}
	dm = 2
	gb = *(*int32)(unsafe.Add(a, uint32(d+44)))
	cd = *(*int32)(unsafe.Add(a, uint32(gb+X<<(uint(dm)%32))))
	if cd == -1 {
		Y = X
		Z = d
		H = dm
		aa = cd
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ce = cd
	cf = gc
bh:
	gd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ge = *(*int32)(unsafe.Add(a, uint32(cf+X<<2)))
	aU = ge - ce
	aV = gd
	cg = cf
	aW = ce
	goto a4
be:
	cb = w + ca
	if cb <= 0 {
		Y = cb
		Z = d
		H = W
		aa = G
		goto c
	}
	X = cb
	goto bf
bg:
	dk = 2
	dl = d + 36
	cc = *(*int32)(unsafe.Add(a, uint32(dl+X<<(uint(dk)%32))))
	if cc == -1 {
		Y = X
		Z = d
		H = dk
		aa = cc
		goto c
	}
	ce = cc
	cf = dl + ca<<2
	goto bh
a5:
	m.StepsLeft = b - 1
	gg = Fn7614(m, aV, aW, aU)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		du = aU
		dv = aV
		dw = cg
		dx = aW
		dy = 0
		goto m
	}
	do = gg
	goto a6
a7:
	dz = H
	goto l
a9:
	gk = *(*int32)(unsafe.Add(a, _consts[9]))
	ch = gk
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3986(m, ch, 16909718, 0)
	a = m.M
	b = m.StepsLeft
	dt = 1
	gm = m.G1
	if gm == dt {
		du = ch
		dv = dq
		dw = dr
		dx = ds
		dy = dt
		goto m
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ci = 0
	gA = m.G1
	if gA == 2 {
		goto bi
	}
	x = 3
	e = s
	dB = ci
	dC = ci
bj:
	gJ = m.G1
	if gJ == 2 {
		goto bk
	}
	cj = ci
bl:
	gQ = m.G1
	if gQ == 0 {
		goto bm
	}
	ab = dB
	I = dC
bn:
	gR = m.G1
	if gR == 0 {
		goto bo
	}
	aZ = x
	a0 = e
	cq = ab
	a1 = I
bp:
	gY = m.G1
	dH = 0
	if base.B2i32(gY == dH)|base.B2i32(cj == dH) != 0 {
		goto bq
	}
	dI = cq
br:
	ad = aZ
	ae = a0
	J = dI
	af = a1
d:
	g1 = m.G1
	if g1 == 0 {
		goto bs
	}
	dJ = ad
	dK = ae
	dL = J
	dM = af
bt:
	g2 = m.G1
	if g2 == 0 {
		goto bu
	}
	cr = dJ
bv:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(cj == 1) != 0 {
		goto bw
	}
bx:
	g6 = m.G1
	if g6 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hg = m.G1
	if hg == 1 {
		i = s
		j = F
		k = v
		l = h
		n = ay
		o = Q
		p = 2
		goto a
	}
	q = dT
	goto K
bi:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aY)))
	gG = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	x = gF
	e = gI
	dB = gG
	dC = gH
	goto bj
o:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = dS
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = dO
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dR
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 16
	dT = 0
	goto n
bk:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cj = gP
	goto bl
bm:
	dD = 2
	ab = dD
	I = base.B2i32(e == dD)
	goto bn
bo:
	if I != 0 {
		ad = x
		ae = e
		J = ab
		af = I
		goto d
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if gS == 0 {
		dJ = x
		dK = e
		dL = ab
		dM = I
		goto bt
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if ck <= x {
		ad = x
		ae = e
		J = ab
		af = I
		goto d
	}
	if x < 0 {
		goto bz
	}
	ac = x
bA:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gT&32 == 0 {
		goto bB
	}
	dG = 2
	gU = *(*int32)(unsafe.Add(a, uint32(e+44)))
	cn = *(*int32)(unsafe.Add(a, uint32(gU+ac<<(uint(dG)%32))))
	if cn == -1 {
		ad = ac
		ae = e
		J = dG
		af = cn
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e+48)))
	co = cn
	cp = gV
bC:
	gW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	gX = *(*int32)(unsafe.Add(a, uint32(cp+ac<<2)))
	aZ = gX - co
	a0 = gW
	cq = cp
	a1 = co
	goto bp
bz:
	cl = x + ck
	if cl <= 0 {
		ad = cl
		ae = e
		J = ab
		af = I
		goto d
	}
	ac = cl
	goto bA
bB:
	dE = 2
	dF = e + 36
	cm = *(*int32)(unsafe.Add(a, uint32(dF+ac<<(uint(dE)%32))))
	if cm == -1 {
		ad = ac
		ae = e
		J = dE
		af = cm
		goto d
	}
	co = cm
	cp = dF + ck<<2
	goto bC
bq:
	m.StepsLeft = b - 1
	gZ = Fn7614(m, a0, a1, aZ)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		dO = aZ
		dP = a0
		dQ = cq
		dR = a1
		dS = 0
		goto o
	}
	dI = gZ
	goto br
bs:
	dT = J
	goto n
bu:
	g3 = *(*int32)(unsafe.Add(a, _consts[9]))
	cr = g3
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3986(m, cr, 16909718, 0)
	a = m.M
	b = m.StepsLeft
	dN = 1
	g5 = m.G1
	if g5 == dN {
		dO = cr
		dP = dK
		dQ = dL
		dR = dM
		dS = dN
		goto o
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = 0
	hi = m.G1
	if hi == 2 {
		goto bD
	}
	y = 4
	f = s
	dU = cs
	dV = cs
bE:
	hr = m.G1
	if hr == 2 {
		goto bF
	}
	ct = cs
bG:
	hy = m.G1
	if hy == 0 {
		goto bH
	}
	ag = dU
	K = dV
bI:
	hz = m.G1
	if hz == 0 {
		goto bJ
	}
	a4 = y
	a5 = f
	cA = ag
	a6 = K
bK:
	hG = m.G1
	d0 = 0
	if base.B2i32(hG == d0)|base.B2i32(ct == d0) != 0 {
		goto bL
	}
	d1 = cA
bM:
	ai = a4
	aj = a5
	L = d1
	ak = a6
e:
	hJ = m.G1
	if hJ == 0 {
		goto bN
	}
	d2 = ai
	d3 = aj
	d4 = L
	d5 = ak
bO:
	hK = m.G1
	if hK == 0 {
		goto bP
	}
	cB = d2
bQ:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ct == 1) != 0 {
		goto bR
	}
bS:
	hO = m.G1
	if hO == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hY = m.G1
	if hY == 1 {
		i = s
		j = F
		k = v
		l = h
		n = q
		o = Q
		p = 3
		goto a
	}
	r = ec
	goto M
bD:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(a3)))
	ho = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	y = hn
	f = hq
	dU = ho
	dV = hp
	goto bE
q:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = eb
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d7
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ea
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 16
	ec = 0
	goto p
bF:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ct = hx
	goto bG
bH:
	dW = 2
	ag = dW
	K = base.B2i32(f == dW)
	goto bI
bJ:
	if K != 0 {
		ai = y
		aj = f
		L = ag
		ak = K
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if hA == 0 {
		d2 = y
		d3 = f
		d4 = ag
		d5 = K
		goto bO
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if cu <= y {
		ai = y
		aj = f
		L = ag
		ak = K
		goto e
	}
	if y < 0 {
		goto bU
	}
	ah = y
bV:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hB&32 == 0 {
		goto bW
	}
	dZ = 2
	hC = *(*int32)(unsafe.Add(a, uint32(f+44)))
	cx = *(*int32)(unsafe.Add(a, uint32(hC+ah<<(uint(dZ)%32))))
	if cx == -1 {
		ai = ah
		aj = f
		L = dZ
		ak = cx
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f+48)))
	cy = cx
	cz = hD
bX:
	hE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	hF = *(*int32)(unsafe.Add(a, uint32(cz+ah<<2)))
	a4 = hF - cy
	a5 = hE
	cA = cz
	a6 = cy
	goto bK
bU:
	cv = y + cu
	if cv <= 0 {
		ai = cv
		aj = f
		L = ag
		ak = K
		goto e
	}
	ah = cv
	goto bV
bW:
	dX = 2
	dY = f + 36
	cw = *(*int32)(unsafe.Add(a, uint32(dY+ah<<(uint(dX)%32))))
	if cw == -1 {
		ai = ah
		aj = f
		L = dX
		ak = cw
		goto e
	}
	cy = cw
	cz = dY + cu<<2
	goto bX
bL:
	m.StepsLeft = b - 1
	hH = Fn7614(m, a5, a6, a4)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		d7 = a4
		d8 = a5
		d9 = cA
		ea = a6
		eb = 0
		goto q
	}
	d1 = hH
	goto bM
bN:
	ec = L
	goto p
bP:
	hL = *(*int32)(unsafe.Add(a, _consts[9]))
	cB = hL
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn3986(m, cB, 16909718, 0)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	hN = m.G1
	if hN == d6 {
		d7 = cB
		d8 = d3
		d9 = d4
		ea = d5
		eb = d6
		goto q
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if h0&32 != 0 {
		goto bY
	}
	ed = F
bZ:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	switch h2 - 72 {
	case 0, 32:
		goto b0
	default:
	case 5, 37:
		al = 3735
		goto f
	case 10, 42:
		goto b1
	case 11, 43:
		goto b2
	case 12, 44:
		goto b3
	}
	al = 1
f:
	h3 = *(*int32)(unsafe.Add(a, _consts[10]))
	am = al
	aA = h3
	goto O
b1:
	al = 4037
	goto f
b0:
	al = 3977
	goto f
b2:
	al = 3851
	goto f
b3:
	al = 3823
	goto f
bY:
	h1 = *(*int32)(unsafe.Add(a, uint32(F)))
	ed = h1
	goto bZ
P:
	ee = h4
	goto Q
R:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(g == 4) != 0 {
		goto b4
	}
	cC = aA
b5:
	h8 = m.G1
	if h8 == 0 {
		goto b6
	}
b7:
	cD = cC
	goto S
b4:
	ef = 4
	m.StepsLeft = b - 1
	h6 = Fn7932(m, 16831847, ef)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = am
		j = aA
		k = v
		l = h
		n = q
		o = r
		p = ef
		goto a
	}
	cC = h6
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[10])) = cC
	goto b7
T:
	m.StepsLeft = b - 1
	ia = Fn7938(m, cD)
	a = m.M
	b = m.StepsLeft
	A = ia
	goto U
V:
	aB = 0
	ic = m.G1
	if ic == 2 {
		goto b8
	}
	cE = h
	ao = 10
	a8 = aB
	eg = aB
	a9 = aB
	ba = aB
b9:
	io = m.G1
	if io == 2 {
		goto ca
	}
	aC = aB
cb:
	iv = m.G1
	if iv == 0 {
		goto cc
	}
	bc = cE
	N = eg
cd:
	ix = m.G1
	eh = 0
	if base.B2i32(ix == eh)|base.B2i32(aC == eh) != 0 {
		goto ce
	}
	ei = bc
cf:
	iA = m.G1
	if iA == 0 {
		goto cg
	}
	bd = ei
ch:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(aC == 1) != 0 {
		goto ci
	}
cj:
	iE = m.G1
	if iE == 0 {
		goto ck
	}
	be = bd
	bf = a9
	bg = ba
cl:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(aC == 2) != 0 {
		goto cm
	}
	aD = be
cn:
	iL = m.G1
	if iL != 0 {
		goto co
	}
	cG = base.B2i32(a8 == 0)
cp:
	iM = m.G1
	if iM == 0 {
		goto cq
	}
	bh = aD
cr:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(aC == 3) != 0 {
		goto cs
	}
ct:
	iQ = m.G1
	if iQ == 0 {
		goto cu
	}
	bi = bh
r:
	iR = m.G1
	if iR == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i1 = m.G1
	if i1 == 1 {
		i = am
		j = A
		k = v
		l = h
		n = q
		o = r
		p = 5
		goto a
	}
	t = eo
	goto W
b8:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 24
	ih = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(an)))
	ij = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(an)+12))
	il = *(*int32)(unsafe.Add(a, uint32(an)+16))
	im = *(*int32)(unsafe.Add(a, uint32(an)+20))
	in = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cE = ii
	ao = in
	a8 = ij
	eg = ik
	a9 = il
	ba = im
	goto b9
g:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = bn
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bm
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 24
	eo = 0
	goto s
ca:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	aC = iu
	goto cb
cc:
	iw = m.G0
	bb = iw - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cE
	bc = bb + 12
	N = bb
	goto cd
ce:
	m.StepsLeft = b - 1
	iy = Fn7599(m, bc)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		bj = bc
		bk = ao
		bl = a9
		bm = ba
		bn = 0
		goto g
	}
	ei = iy
	goto cf
cg:
	iB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bd = iB
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn7603(m, bd)
	a = m.M
	b = m.StepsLeft
	ej = 1
	iD = m.G1
	if iD == ej {
		bj = bd
		bk = ao
		bl = a9
		bm = ba
		bn = ej
		goto g
	}
	goto cj
ck:
	cF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ek = cF + 16
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	if iF&32 != 0 {
		goto cw
	}
	el = ek
cx:
	if a8 != 0 {
		goto cy
	}
	em = N + 8
cz:
	iH = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	be = iH
	bf = el
	bg = em
	goto cl
cw:
	iG = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = iG
	goto cx
cy:
	em = 0
	goto cz
cm:
	m.StepsLeft = b - 1
	iJ = Fn3274(m, bf, be, bg, 0, ao, 7)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		bj = be
		bk = ao
		bl = bf
		bm = bg
		bn = 2
		goto g
	}
	aD = iJ
	goto cn
co:
	cG = ao
	goto cp
cq:
	if cG != 0 {
		bi = aD
		goto r
	}
	if aD != 2 {
		bi = aD
		goto r
	}
	iN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bh = iN
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn3279(m, bh)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		bj = bh
		bk = cG
		bl = bf
		bm = bg
		bn = 3
		goto g
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.G0 = N + 16
	if bi == 2 {
		goto cA
	}
	en = bi
cB:
	eo = en
	goto s
cA:
	en = 1
	goto cB
X:
	*(*int32)(unsafe.Add(a, uint32(az))) = am
	goto Y
Z:
	ep = 1
	m.StepsLeft = b - 1
	i4 = Fn8618(m, t, 43, ep, az)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == ep {
		i = am
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 6
		goto a
	}
	bo = i4
	goto aa
ab:
	m.StepsLeft = b - 1
	i7 = Fn4768(m, ax, A, bo)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		i = bo
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 7
		goto a
	}
	eq = i7
	goto ac
ad:
	ja = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = ja
	goto ae
af:
	er = jb
	goto ag
ah:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(g == 8) != 0 {
		goto cC
	}
	cH = aE
cD:
	jf = m.G1
	if jf == 0 {
		goto cE
	}
cF:
	cI = cH
	goto ai
cC:
	m.StepsLeft = b - 1
	jd = Fn7932(m, 16837858, 3)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		i = aE
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 8
		goto a
	}
	cH = jd
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[11])) = cH
	goto cF
aj:
	m.StepsLeft = b - 1
	jh = Fn7938(m, cI)
	a = m.M
	b = m.StepsLeft
	aF = jh
	goto ak
al:
	aG = 0
	jj = m.G1
	if jj == 2 {
		goto cG
	}
	cJ = q
	ar = 10
	bp = aG
	es = aG
	bq = aG
	br = aG
cH:
	ju = m.G1
	if ju == 2 {
		goto cI
	}
	aH = aG
cJ:
	jB = m.G1
	if jB == 0 {
		goto cK
	}
	bt = cJ
	O = es
cL:
	jD = m.G1
	et = 0
	if base.B2i32(jD == et)|base.B2i32(aH == et) != 0 {
		goto cM
	}
	eu = bt
cN:
	jG = m.G1
	if jG == 0 {
		goto cO
	}
	bu = eu
cP:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(aH == 1) != 0 {
		goto cQ
	}
cR:
	jK = m.G1
	if jK == 0 {
		goto cS
	}
	bv = bu
	bw = bq
	bx = br
cT:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(aH == 2) != 0 {
		goto cU
	}
	aI = bv
cV:
	jR = m.G1
	if jR != 0 {
		goto cW
	}
	cL = base.B2i32(bp == 0)
cX:
	jS = m.G1
	if jS == 0 {
		goto cY
	}
	by = aI
cZ:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(aH == 3) != 0 {
		goto c0
	}
c1:
	jW = m.G1
	if jW == 0 {
		goto c2
	}
	bz = by
t:
	jX = m.G1
	if jX == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j7 = m.G1
	if j7 == 1 {
		i = aF
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 9
		goto a
	}
	at = eA
	goto am
cG:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 24
	jn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(aq)))
	jp = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	js = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cJ = jo
	ar = jt
	bp = jp
	es = jq
	bq = jr
	br = js
	goto cH
h:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = bE
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bD
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 24
	eA = 0
	goto u
cI:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	aH = jA
	goto cJ
cK:
	jC = m.G0
	bs = jC - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cJ
	bt = bs + 12
	O = bs
	goto cL
cM:
	m.StepsLeft = b - 1
	jE = Fn7599(m, bt)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		bA = bt
		bB = ar
		bC = bq
		bD = br
		bE = 0
		goto h
	}
	eu = jE
	goto cN
cO:
	jH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bu = jH
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn7603(m, bu)
	a = m.M
	b = m.StepsLeft
	ev = 1
	jJ = m.G1
	if jJ == ev {
		bA = bu
		bB = ar
		bC = bq
		bD = br
		bE = ev
		goto h
	}
	goto cR
cS:
	cK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ew = cK + 16
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+1)))
	if jL&32 != 0 {
		goto c4
	}
	ex = ew
c5:
	if bp != 0 {
		goto c6
	}
	ey = O + 8
c7:
	jN = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	bv = jN
	bw = ex
	bx = ey
	goto cT
c4:
	jM = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = jM
	goto c5
c6:
	ey = 0
	goto c7
cU:
	m.StepsLeft = b - 1
	jP = Fn3274(m, bw, bv, bx, 0, ar, 7)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		bA = bv
		bB = ar
		bC = bw
		bD = bx
		bE = 2
		goto h
	}
	aI = jP
	goto cV
cW:
	cL = ar
	goto cX
cY:
	if cL != 0 {
		bz = aI
		goto t
	}
	if aI != 2 {
		bz = aI
		goto t
	}
	jT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	by = jT
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn3279(m, by)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		bA = by
		bB = cL
		bC = bw
		bD = bx
		bE = 3
		goto h
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	m.G0 = O + 16
	if bz == 2 {
		goto c8
	}
	ez = bz
c9:
	eA = ez
	goto u
c8:
	ez = 1
	goto c9
an:
	m.StepsLeft = b - 1
	j9 = Fn4768(m, ax, aF, at)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		i = aF
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 10
		goto a
	}
	eB = j9
	goto ao
ap:
	kc = *(*int32)(unsafe.Add(a, _consts[12]))
	aJ = kc
	goto aq
ar:
	eC = kd
	goto as
at:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(g == 11) != 0 {
		goto da
	}
	cM = aJ
db:
	kh = m.G1
	if kh == 0 {
		goto dc
	}
dd:
	cN = cM
	goto au
da:
	m.StepsLeft = b - 1
	kf = Fn7932(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		i = aJ
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 11
		goto a
	}
	cM = kf
	goto db
dc:
	*(*int32)(unsafe.Add(a, _consts[12])) = cM
	goto dd
av:
	m.StepsLeft = b - 1
	kj = Fn7938(m, cN)
	a = m.M
	b = m.StepsLeft
	bF = kj
	goto aw
ax:
	aK = 0
	kl = m.G1
	if kl == 2 {
		goto de
	}
	cO = r
	av = 10
	bG = aK
	eD = aK
	bH = aK
	bI = aK
df:
	kw = m.G1
	if kw == 2 {
		goto dg
	}
	aL = aK
dh:
	kD = m.G1
	if kD == 0 {
		goto di
	}
	bK = cO
	P = eD
dj:
	kF = m.G1
	eE = 0
	if base.B2i32(kF == eE)|base.B2i32(aL == eE) != 0 {
		goto dk
	}
	eF = bK
dl:
	kI = m.G1
	if kI == 0 {
		goto dm
	}
	bL = eF
dn:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(aL == 1) != 0 {
		goto do
	}
dp:
	kM = m.G1
	if kM == 0 {
		goto dq
	}
	bM = bL
	bN = bH
	bO = bI
dr:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(aL == 2) != 0 {
		goto ds
	}
	aM = bM
dt:
	kT = m.G1
	if kT != 0 {
		goto du
	}
	cQ = base.B2i32(bG == 0)
dv:
	kU = m.G1
	if kU == 0 {
		goto dw
	}
	bP = aM
dx:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(aL == 3) != 0 {
		goto dy
	}
dz:
	kY = m.G1
	if kY == 0 {
		goto dA
	}
	bQ = bP
v:
	kZ = m.G1
	if kZ == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	k9 = m.G1
	if k9 == 1 {
		i = bF
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 12
		goto a
	}
	cR = eL
	goto ay
de:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 24
	kp = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(au)))
	kr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(au)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(au)+20))
	kv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cO = kq
	av = kv
	bG = kr
	eD = ks
	bH = kt
	bI = ku
	goto df
i:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = bV
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bR
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = bU
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 24
	eL = 0
	goto w
dg:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	aL = kC
	goto dh
di:
	kE = m.G0
	bJ = kE - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = cO
	bK = bJ + 12
	P = bJ
	goto dj
dk:
	m.StepsLeft = b - 1
	kG = Fn7599(m, bK)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		bR = bK
		bS = av
		bT = bH
		bU = bI
		bV = 0
		goto i
	}
	eF = kG
	goto dl
dm:
	kJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bL = kJ
	goto dn
do:
	m.StepsLeft = b - 1
	Fn7603(m, bL)
	a = m.M
	b = m.StepsLeft
	eG = 1
	kL = m.G1
	if kL == eG {
		bR = bL
		bS = av
		bT = bH
		bU = bI
		bV = eG
		goto i
	}
	goto dp
dq:
	cP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eH = cP + 16
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+1)))
	if kN&32 != 0 {
		goto dC
	}
	eI = eH
dD:
	if bG != 0 {
		goto dE
	}
	eJ = P + 8
dF:
	kP = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	bM = kP
	bN = eI
	bO = eJ
	goto dr
dC:
	kO = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = kO
	goto dD
dE:
	eJ = 0
	goto dF
ds:
	m.StepsLeft = b - 1
	kR = Fn3274(m, bN, bM, bO, 0, av, 7)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		bR = bM
		bS = av
		bT = bN
		bU = bO
		bV = 2
		goto i
	}
	aM = kR
	goto dt
du:
	cQ = av
	goto dv
dw:
	if cQ != 0 {
		bQ = aM
		goto v
	}
	if aM != 2 {
		bQ = aM
		goto v
	}
	kV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bP = kV
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn3279(m, bP)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		bR = bP
		bS = cQ
		bT = bN
		bU = bO
		bV = 3
		goto i
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	m.G0 = P + 16
	if bQ == 2 {
		goto dG
	}
	eK = bQ
dH:
	eL = eK
	goto w
dG:
	eK = 1
	goto dH
az:
	m.StepsLeft = b - 1
	lb = Fn4768(m, ax, bF, cR)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		i = bF
		j = cR
		k = t
		l = h
		n = q
		o = r
		p = 13
		goto a
	}
	goto aA
aB:
	m.G0 = az + 16
	m.StepsLeft = b
	return 1
}
func Fn528(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cU, cV, cW, cX, cY, n, cZ, c0, c1, c2, c3, c4, c5, bB, ar int32
	var q, r, bC, s, h, c6, c7, c8, c9, da, db, dc, o, dd, de, bD int32
	var as, t, df, dg, u, dh, bE, di, bF, R, dj, dk, dl, dm, dn, S int32
	var do, dp, dq, dr, ds, H, bG, a4, bH, I, dt, du, dv, dw, dx, dy int32
	var dz, T, dA, dB, bI, bJ, at, v, dC, bK, dD, dE, e, dF, J, dG int32
	var dH, bL, bM, a5, U, V, dI, au, a6, a7, dJ, bN, dK, dL, bO, dM int32
	var dN, a8, dO, bP, dP, a9, bQ, bR, dQ, dR, dS, av, aw, ax, dT, dU int32
	var dV, ay, az, aA, aB, aC, dW, dX, dY, dZ, d0, d1, W, d2, d3, d4 int32
	var bS, d5, i, d6, d7, bT, bU, ba, aD, X, d8, Y, bV, bb, bc, bd int32
	var d9, bW, ea, eb, bX, be, ec, bY, bZ, ed, Z, ee, b0, bf, b1, b2 int32
	var bg, ef, bh, b3, bi, b4, b5, b6, b7, bj, b8, bk, b9, ca, cb, cc int32
	var cd, aa, bl, c, K, ab, eg, ac, eh, ei, ej, ek, el, ad, em, en int32
	var eo, ep, eq, L, ce, bm, cf, N, er, es, et, eu, ev, ew, ex, ae int32
	var ey, ez, cg, ch, aE, w, eA, ci, eB, eC, f, eD, O, eE, eF, cj int32
	var ck, bn, af, ag, eG, aF, bo, bp, eH, cl, eI, eJ, cm, eK, eL, bq int32
	var eM, cn, eN, br, co, cp, eO, eP, eQ, aG, aH, aI, eR, eS, eT, aJ int32
	var aK, aL, aM, aN, eU, eV, eW, eX, eY, eZ, ah, e0, e1, e2, cq, e3 int32
	var g, e4, e5, cr, cs, bs, P, x, y, e6, aO, bt, bu, e7, e8, e9 int32
	var ct, fa, cu, fb, j, fc, aP, cv, cw, cx, cy, ai, Q, aj, ak, al int32
	var am, fd, aQ, an, aR, aS, aT, aU, fe, ff, fg, aV, ao, aW, aX, aY int32
	var aZ, fh, fi, fj, cz, cA, bv, cB, cC, cD, fk, cE, fl, fm, fn, fo int32
	var fp, cF, fq, fr, bw, cG, fs, ft, fu, fv, fw, fx, fy, cH, fz, fA int32
	var a0, fB, bx, by, fC, cI, fD, fE, fF, fG, fH, fI, fJ, fK, cJ, fL int32
	var fM, fN, fO, fP, z, A, B, C, D, E, F, fQ, fR, fS, fT, fU int32
	var fV, p, fW, fX, fY int32
	var fZ, d, cK, cL, ap, cM, a1, cN, cO, cP, bz, cQ, cR, bA, f0, cS int64
	var k, aq, a2, a3, cT, G int64
	l = 0
	cU = m.G1
	if cU == 2 {
		goto k
	}
	d = l0
	bB = l
	ar = l
	q = l
	r = l
	bC = l
	s = l
	h = l
l:
	c6 = m.G1
	if c6 == 2 {
		goto m
	}
	o = l
n:
	dd = m.G1
	if dd == 0 {
		goto o
	}
	as = bB
	t = bC
p:
	df = m.G1
	if df == 0 {
		goto q
	}
	u = as
r:
	dh = m.G1
	if u != 0 {
		goto s
	}
	bE = 1
t:
	if bE != 0 {
		goto u
	}
	b0 = u
	bf = ar
	b1 = q
	b2 = r
	bg = s
v:
	ef = m.G1
	if ef == 0 {
		goto w
	}
	k = d
	aa = b0
	bl = bf
	c = b1
	K = b2
	ab = bg
x:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	g = bl
z:
	e4 = m.G1
	if e4 == 0 {
		goto A
	}
	bs = aa
	P = K
	x = ab
	y = h
B:
	e6 = m.G1
	if e6 == 0 {
		goto C
	}
	bu = bs
D:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	ct = bu
H:
	fa = m.G1
	if fa == 0 {
		goto I
	}
	cw = ct
	cx = c
	cy = P
J:
	aq = k
	ai = cw
	Q = g
	aj = cx
	ak = cy
	al = x
	am = y
b:
	fd = m.G1
	if fd == 0 {
		goto K
	}
	a2 = aq
	aQ = ai
	an = Q
	aR = aj
	aS = ak
	aT = al
	aU = am
g:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(o == 4) != 0 {
		goto L
	}
M:
	fg = m.G1
	if fg == 0 {
		goto N
	}
	a3 = a2
	aV = aQ
	ao = an
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
h:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(o == 5) != 0 {
		goto O
	}
P:
	fj = m.G1
	if fj == 0 {
		goto Q
	}
	cT = a3
	cz = aV
	cA = ao
	bv = aW
	cB = aX
	cC = aY
	cD = aZ
R:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(o == 6) != 0 {
		goto S
	}
T:
	fP = m.G1
	if fP == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 36
	cY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cY)))
	fZ = *(*int64)(unsafe.Add(a, uint32(n)))
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = fZ
	bB = cZ
	ar = c5
	q = c0
	r = c1
	bC = c2
	s = c3
	h = c4
	goto l
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = F
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int64)(unsafe.Add(a, uint32(p))) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = E
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 36
	m.StepsLeft = b
	return 0
m:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	o = dc
	goto n
o:
	de = m.G0
	bD = de - 16
	m.G0 = bD
	as = base.B2i32(d != 0)
	t = bD
	goto p
q:
	if as != 0 {
		u = base.B2i32(999999999 < uint64(d))
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, _consts[13]))
	aq = d
	ai = as
	Q = dg
	aj = q
	ak = r
	al = s
	am = h
	goto b
s:
	bE = dh
	goto t
u:
	di = m.G1
	bF = 0
	if base.B2i32(di == bF)|base.B2i32(o == bF) != 0 {
		goto V
	}
	i = ar
W:
	d6 = m.G1
	if d6 == 0 {
		goto X
	}
	ba = u
	aD = q
	X = r
Y:
	d8 = m.G1
	if d8 == 0 {
		goto Z
	}
	bc = ba
	bd = s
aa:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(o == 1) != 0 {
		goto ab
	}
ac:
	eb = m.G1
	if eb == 0 {
		goto ad
	}
	bX = bc
	be = bd
ae:
	ec = m.G1
	if ec == 0 {
		goto af
	}
	b0 = bX
	bf = i
	b1 = aD
	b2 = X
	bg = be
	goto v
V:
	R = 0
	dj = m.G1
	if dj == 2 {
		goto ag
	}
	H = 1
	bG = R
	a4 = R
	bH = R
	I = R
ah:
	dt = m.G1
	if dt == 2 {
		goto ai
	}
	T = R
aj:
	dA = m.G1
	if dA == 0 {
		goto ak
	}
	at = bG
	v = bH
al:
	dC = m.G1
	bK = 0
	if base.B2i32(dC == bK)|base.B2i32(T == bK) != 0 {
		goto am
	}
	e = a4
an:
	dF = m.G1
	if dF != 0 {
		goto ao
	}
	J = base.B2i32(e == 0)
ap:
	dG = m.G1
	if dG == 0 {
		goto aq
	}
	a5 = J
	U = v
	V = I
ar:
	dI = m.G1
	if dI == 0 {
		goto as
	}
	a7 = a5
at:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(T == 1) != 0 {
		goto au
	}
av:
	dL = m.G1
	if dL == 0 {
		goto aw
	}
	bO = a7
ax:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto ay
	}
	a8 = e + 20
	if V&1 != 0 {
		goto az
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a8)))
	bP = dO
aA:
	*(*int32)(unsafe.Add(a, uint32(bP))) = H
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	a9 = a8
	bQ = dP & 8
aB:
	if bQ != 0 {
		goto aC
	}
	bR = 1
aD:
	if bR != 0 {
		goto aE
	}
aF:
	dS = m.G1
	if dS == 0 {
		goto aG
	}
	av = a9
	aw = U
	ax = V
e:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(T == 3) != 0 {
		goto aH
	}
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d5 = m.G1
	if d5 == 1 {
		G = d
		z = u
		A = ar
		B = q
		C = r
		D = s
		E = h
		F = 0
		goto a
	}
	i = bS
	goto W
ag:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 20
	dn = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	dp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(S)+8))
	H = do
	bG = dp
	a4 = ds
	bH = dq
	I = dr
	goto ah
c:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aC
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aB
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	bS = 0
	goto i
ai:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	T = dz
	goto aj
ak:
	dB = *(*int32)(unsafe.Add(a, _consts[14]))
	bI = 1
	if uint32(H) <= uint32(bI) {
		goto aK
	}
	bJ = H
aL:
	at = dB
	v = bJ<<2 + 16
	goto al
aK:
	bJ = bI
	goto aL
am:
	m.StepsLeft = b - 1
	dD = Fn4466(m, at, v, 17211488)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ay = at
		az = a4
		aA = v
		aB = I
		aC = 0
		goto c
	}
	e = dD
	goto an
ao:
	J = at
	goto ap
aq:
	if J != 0 {
		av = J
		aw = v
		ax = I
		goto e
	}
	if e&3 != 0 {
		av = J
		aw = v
		ax = I
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	if dH&31 != 12 {
		av = J
		aw = v
		ax = I
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bM = bL & -2
	a5 = bM
	U = bM
	V = bL
	goto ar
as:
	au = a5
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 17211488 {
		bO = au
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+52))
	if a6 != 0 {
		au = a6
		goto aM
	}
	a7 = a6
	goto at
au:
	m.StepsLeft = b - 1
	Fn4012(m, U, 17211488)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dK = m.G1
	if dK == bN {
		ay = a7
		az = e
		aA = U
		aB = V
		aC = bN
		goto c
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	a9 = bO
	bQ = H
	goto aB
az:
	bP = a8
	goto aA
aC:
	bR = dM
	goto aD
aE:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(T == 2) != 0 {
		goto aN
	}
aO:
	goto aF
aN:
	m.StepsLeft = b - 1
	Fn8424(m, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ay = a9
		az = e
		aA = U
		aB = V
		aC = 2
		goto c
	}
	goto aO
aG:
	bS = e
	goto i
aH:
	m.StepsLeft = b - 1
	Fn4013(m, e, 16851929)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ay = av
		az = e
		aA = aw
		aB = ax
		aC = 3
		goto c
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if i&3 != 0 {
		a2 = d
		aQ = u
		an = i
		aR = q
		aS = r
		aT = s
		aU = h
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d7&31 != 12 {
		a2 = d
		aQ = u
		an = i
		aR = q
		aS = r
		aT = s
		aU = h
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = bT & -2
	ba = bU
	aD = bT
	X = bU
	goto Y
Z:
	Y = ba
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = base.B2i32(Y == 17211488)
	if Y == 17211488 {
		bX = Y
		be = bV
		goto ae
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if bb != 0 {
		Y = bb
		goto aP
	}
	bc = bb
	bd = bV
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4012(m, X, 17211488)
	a = m.M
	b = m.StepsLeft
	bW = 1
	ea = m.G1
	if ea == bW {
		G = d
		z = bc
		A = i
		B = aD
		C = X
		D = bd
		E = h
		F = bW
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bY = i + 20
	bZ = aD & 1
	if bZ == 0 {
		goto aQ
	}
	Z = bY
aR:
	*(*uint32)(unsafe.Add(a, uint32(Z)+16)) = uint32(d)
	ee = 2
	*(*uint16)(unsafe.Add(a, uint32(Z)+12)) = uint16(ee)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 4294967297
	aq = d
	ai = Z
	Q = i
	aj = bZ
	ak = X
	al = be
	am = h
	goto b
aQ:
	ed = *(*int32)(unsafe.Add(a, uint32(bY)))
	Z = ed
	goto aR
w:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bh
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = cK
	cL = base.I64_rem_u_s(d, int64(1000000000))
	if cL != cK {
		goto aS
	}
	ap = d
	b3 = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = b3 + 1
	cM = 1000000000
	a1 = base.I64_div_u_s(ap, cM)
	cN = base.I64_rem_u_s(a1, cM)
	if cN != 0 {
		goto aU
	}
	if 999999999 < uint64(ap) {
		ap = a1
		b3 = bi
		goto aT
	}
aU:
	b4 = base.B2i32(uint64(ap) < 1000000000)
	if uint64(ap) < 1000000000 {
		cS = a1
		b9 = bh
		ca = bf
		cb = bi
		cc = b4
		cd = 0
		goto aV
	}
	cO = a1
	b5 = bi
	b6 = b4
	cP = cN
aW:
	bz = cO
	b7 = bh
	bj = t + 8
	cQ = cP
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint32)(unsafe.Add(a, uint32(bj))) = uint32(cQ)
	b8 = bj - 4
	bk = b7 + 1
	cR = 1000000000
	bA = base.I64_div_u_s(bz, cR)
	f0 = base.I64_rem_u_s(bA, cR)
	if 999999999 < uint64(bz) {
		bz = bA
		b7 = bk
		bj = b8
		cQ = f0
		goto aX
	}
	cS = bA
	b9 = bk
	ca = b8
	cb = b5
	cc = b6
	cd = bk
aV:
	k = cS
	aa = b9
	bl = ca
	c = cd
	K = cb
	ab = cc
	goto x
aS:
	cO = d
	b5 = 0
	b6 = bg
	cP = cL
	goto aW
y:
	ac = 0
	eh = m.G1
	if eh == 2 {
		goto aY
	}
	L = c
	ce = ac
	bm = ac
	cf = ac
	N = ac
aZ:
	er = m.G1
	if er == 2 {
		goto a0
	}
	ae = ac
a1:
	ey = m.G1
	if ey == 0 {
		goto a2
	}
	aE = ce
	w = cf
a3:
	eA = m.G1
	ci = 0
	if base.B2i32(eA == ci)|base.B2i32(ae == ci) != 0 {
		goto a4
	}
	f = bm
a5:
	eD = m.G1
	if eD != 0 {
		goto a6
	}
	O = base.B2i32(f == 0)
a7:
	eE = m.G1
	if eE == 0 {
		goto a8
	}
	bn = O
	af = w
	ag = N
a9:
	eG = m.G1
	if eG == 0 {
		goto ba
	}
	bp = bn
bb:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(ae == 1) != 0 {
		goto bc
	}
bd:
	eJ = m.G1
	if eJ == 0 {
		goto be
	}
	cm = bp
bf:
	eK = m.G1
	eL = m.G1
	if eL != 0 {
		goto bg
	}
	bq = f + 20
	if ag&1 != 0 {
		goto bh
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bq)))
	cn = eM
bi:
	*(*int32)(unsafe.Add(a, uint32(cn))) = L
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	br = bq
	co = eN & 8
bj:
	if co != 0 {
		goto bk
	}
	cp = 1
bl:
	if cp != 0 {
		goto bm
	}
bn:
	eQ = m.G1
	if eQ == 0 {
		goto bo
	}
	aG = br
	aH = af
	aI = ag
f:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(ae == 3) != 0 {
		goto bp
	}
bq:
	eT = m.G1
	if eT == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e3 = m.G1
	if e3 == 1 {
		G = k
		z = aa
		A = bl
		B = c
		C = K
		D = ab
		E = h
		F = 2
		goto a
	}
	g = cq
	goto z
aY:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 20
	el = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(ad)))
	en = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	L = em
	ce = en
	bm = eq
	cf = eo
	N = ep
	goto aZ
d:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = aN
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = L
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aM
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 20
	cq = 0
	goto j
a0:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ae = ex
	goto a1
a2:
	ez = *(*int32)(unsafe.Add(a, _consts[14]))
	cg = 1
	if uint32(L) <= uint32(cg) {
		goto bs
	}
	ch = L
bt:
	aE = ez
	w = ch<<2 + 16
	goto a3
bs:
	ch = cg
	goto bt
a4:
	m.StepsLeft = b - 1
	eB = Fn4466(m, aE, w, 17211488)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		aJ = aE
		aK = bm
		aL = w
		aM = N
		aN = 0
		goto d
	}
	f = eB
	goto a5
a6:
	O = aE
	goto a7
a8:
	if O != 0 {
		aG = O
		aH = w
		aI = N
		goto f
	}
	if f&3 != 0 {
		aG = O
		aH = w
		aI = N
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	if eF&31 != 12 {
		aG = O
		aH = w
		aI = N
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ck = cj & -2
	bn = ck
	af = ck
	ag = cj
	goto a9
ba:
	aF = bn
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 17211488 {
		cm = aF
		goto bf
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	if bo != 0 {
		aF = bo
		goto bu
	}
	bp = bo
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4012(m, af, 17211488)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eI = m.G1
	if eI == cl {
		aJ = bp
		aK = f
		aL = af
		aM = ag
		aN = cl
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	br = cm
	co = L
	goto bj
bh:
	cn = bq
	goto bi
bk:
	cp = eK
	goto bl
bm:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(ae == 2) != 0 {
		goto bv
	}
bw:
	goto bn
bv:
	m.StepsLeft = b - 1
	Fn8424(m, f)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aJ = br
		aK = f
		aL = af
		aM = ag
		aN = 2
		goto d
	}
	goto bw
bo:
	cq = f
	goto j
bp:
	m.StepsLeft = b - 1
	Fn4013(m, f, 16851929)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		aJ = aG
		aK = f
		aL = aH
		aM = aI
		aN = 3
		goto d
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if g&3 != 0 {
		a3 = k
		aV = aa
		ao = g
		aW = c
		aX = K
		aY = ab
		aZ = h
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e5&31 != 12 {
		a3 = k
		aV = aa
		ao = g
		aW = c
		aX = K
		aY = ab
		aZ = h
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cs = cr & -2
	bs = cs
	P = c + K
	x = cs
	y = cr
	goto B
C:
	aO = bs
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 17211488 {
		ct = aO
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	if bt != 0 {
		aO = bt
		goto bx
	}
	bu = bt
	goto D
E:
	m.StepsLeft = b - 1
	Fn4012(m, x, 17211488)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		G = k
		z = bu
		A = g
		B = c
		C = P
		D = x
		E = y
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cu = g + 20
	if y&1 == 0 {
		goto by
	}
	j = cu
bz:
	fc = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	if 1073741824 <= uint32(c) {
		cT = k
		cz = j
		cA = g
		bv = c
		cB = P
		cC = x
		cD = y
		goto R
	}
	if c == 0 {
		aq = k
		ai = j
		Q = g
		aj = c
		ak = P
		al = x
		am = y
		goto b
	}
	aP = c << 2
	if aP == 0 {
		aq = k
		ai = j
		Q = g
		aj = c
		ak = aP
		al = x
		am = y
		goto b
	}
	cv = t - c<<2 + 12
	base.MemoryCopy(m, j+16, cv, aP)
	cw = j
	cx = cv
	cy = aP
	goto J
by:
	fb = *(*int32)(unsafe.Add(a, uint32(cu)))
	j = fb
	goto bz
K:
	m.G0 = t + 16
	m.StepsLeft = b
	return Q
L:
	m.StepsLeft = b - 1
	Fn4013(m, an, 16851929)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		G = a2
		z = aQ
		A = an
		B = aR
		C = aS
		D = aT
		E = aU
		F = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn4013(m, ao, 16851929)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		G = a3
		z = aV
		A = ao
		B = aW
		C = aX
		D = aY
		E = aZ
		F = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cE = 0
	fl = m.G1
	if fl == 2 {
		goto bA
	}
	bw = 4
	cG = cE
bB:
	fs = m.G1
	if fs == 2 {
		goto bC
	}
	cH = cE
bD:
	fz = m.G1
	if fz == 0 {
		goto bE
	}
	bx = bw
	by = cG
bF:
	fC = m.G1
	cI = 0
	if base.B2i32(fC == cI)|base.B2i32(cH == cI) != 0 {
		goto bG
	}
bH:
	fE = m.G1
	if fE == 0 {
		goto bI
	}
bJ:
	fO = m.G1
	if fO == 1 {
		G = cT
		z = cz
		A = cA
		B = bv
		C = cB
		D = cC
		E = cD
		F = 6
		goto a
	}
	goto T
bA:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(cF)))
	fr = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	bw = fq
	cG = fr
	goto bB
bK:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bx
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = by
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	goto bJ
bC:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cH = fy
	goto bD
bE:
	fA = m.G0
	a0 = fA - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = bw
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bv
	fB = *(*int32)(unsafe.Add(a, _consts[15]))
	bx = fB
	by = a0
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3986(m, bx, 16958485, by)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bK
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dB, dC, dD, dE, dF, h, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var c, d, cd, ce, F, o, cf, G, p, dP, dQ, dR, dS, dT, dU, dV int32
	var i, dW, dX, cg, a6, ch, dY, dZ, d0, ap, aq, L, d1, ci, cj, d2 int32
	var d3, d4, d5, d6, a7, d7, d8, d9, ar, as, ck, ea, eb, ec, ed, ee int32
	var ef, eg, cl, eh, ei, cm, T, ej, cn, ek, el, a8, em, en, eo, ep int32
	var co, eq, er, cp, a9, es, et, eu, ev, ew, ex, ba, ey, ez, eA, cq int32
	var eB, at, eC, au, eD, eE, cr, bb, cs, eF, eG, eH, U, av, eI, bc int32
	var eJ, eK, eL, eM, eN, V, eO, eP, eQ, eR, eS, e, W, q, ct, N int32
	var eT, eU, eV, eW, eX, eY, eZ, X, e0, Y, e1, e2, bd, be, e3, cu int32
	var e4, e5, O, e6, cv, e7, r, Z, e8, e9, fa, cw, fb, fc, cx, fd int32
	var bf, fe, ff, aw, fg, fh, fi, cy, cz, fj, aa, ax, ay, fk, fl, fm int32
	var az, aA, aB, aC, fn, fo, fp, fq, fr, fs, ab, ft, fu, fv, aD, cA int32
	var fw, bg, fx, H, cB, fy, cC, bh, bi, fz, fA, fB, fC, fD, fE, fF int32
	var fG, aE, fH, fI, fJ, fK, fL, fM, fN, fO, cD, cE, fP, fQ, cF, fR int32
	var fS, fT, fU, fV, fW, cG, fX, fY, fZ, f0, f1, cH, f2, cI, bj, bk int32
	var f, f3, cJ, I, aF, f4, bl, f5, bm, cK, bn, j, f6, J, bo, f7 int32
	var cL, cM, bp, bq, f8, ac, br, k, aG, s, f9, cN, bs, ga, gb, gc int32
	var bt, gd, bu, aH, cO, cP, bv, aI, ge, aJ, cQ, cR, gf, cS, bw, cT int32
	var gg, gh, gi, aK, bx, ad, ae, gj, cU, gk, gl, gm, gn, gp, by, gq int32
	var gr, gs, aL, aM, cV, gt, gu, gv, gw, gx, gy, gz, cW, gA, gB, cX int32
	var af, gC, cY, gD, gE, bz, gF, gG, gH, gI, cZ, gJ, gK, c0, bA, gL int32
	var gM, gN, gO, gP, gQ, bB, gR, gS, gT, c1, gU, K, gV, gW, gX, c2 int32
	var bC, c3, gY, gZ, g0, aN, ag, g1, bD, g2, g3, g4, g5, g6, ah, g7 int32
	var g8, g9, ha, hb, g, ai, t, c4, P, hc, hd, he, hf, hg, hh, hi int32
	var aj, hj, ak, hk, hl, bE, bF, hm, c5, hn, ho, Q, hp, c6, hq, u int32
	var al, hr, hs, ht, c7, hu, hv, c8, hw, bG, hx, hy, aO, hz, hA, hB int32
	var c9, da, hC, am, aP, aQ, hD, hE, hF, aR, aS, aT, aU, hG, hH, hI int32
	var hJ, hK, hL, an, hM, hN, hO, aV, hP, bH, hQ, db, dc, dd, bI, de int32
	var df, hR, dg, dh, bJ, bK, bL, bM, bN, bO, bP, hS, bQ, aW, bR, bS int32
	var bT, bU, bV, hT, bW, hU, hV, hW, hX, hY, bX, hZ, h0, h1, aX, di int32
	var dj, h2, h3, h4, h5, h6, h7, h8, aY, h9, ia, bY, v, aZ, ib, dk int32
	var ic, id, R, ie, ig, a0, ih, ii, a1, a2, ij, dl, ik, il, ao, S int32
	var im, in, a3, io, ip, iq, bZ, b0, ir, b1, b2, b3, b4, is, it, iu int32
	var iv, iw, ix, b5, iy, iz, iA, dm, iB, dn, do, dp, b6, dq, b7, dr int32
	var b8, iC, a4, iD, ds, a5, dt, du, iE, dv, dw, dx, b9, ca, cb, dy int32
	var dz, iF, iG, iH, dA, cc, iI, w, x, y, z, A, B, C, D, E int32
	var iJ, iK, iL, iM, iN, iO, l, iP, iQ, iR int32
	_, _ = e9, hs
	n = 0
	dB = m.G1
	if dB == 2 {
		goto t
	}
	c = l0
	d = l1
	cd = n
	ce = n
	F = n
	o = n
	cf = n
	G = n
	p = n
u:
	dP = m.G1
	if dP == 2 {
		goto v
	}
	i = n
w:
	dW = m.G1
	if dW == 0 {
		goto x
	}
	ap = cd
	aq = ce
	L = cf
y:
	d1 = m.G1
	ci = 0
	if base.B2i32(d1 == ci)|base.B2i32(i == ci) != 0 {
		goto z
	}
	at = ap
A:
	eC = m.G1
	if eC != 0 {
		goto B
	}
	au = base.B2i32(at != 2)
C:
	eD = m.G1
	if eD == 0 {
		goto D
	}
	U = at
	av = au
E:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	bg = av
G:
	fx = m.G1
	if fx == 0 {
		bj = U
		bk = bg
		f = L
		goto i
	}
	H = U
	cB = bg
H:
	fy = m.G1
	if fy == 0 {
		goto I
	}
	bi = cB
J:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	cI = L
L:
	bj = H
	bk = bi
	f = cI
i:
	f3 = m.G1
	if f3 == 0 {
		goto M
	}
	I = bj
	aF = bk
N:
	f4 = m.G1
	if f4 == 0 {
		goto O
	}
	bm = I
	cK = aF
	bn = F
	j = G
P:
	f6 = m.G1
	if f6 == 0 {
		goto Q
	}
	ac = bm
	br = cK
	k = bn
	aG = o
	s = p
R:
	f9 = m.G1
	if f9 == 0 {
		goto S
	}
	bs = br
T:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
	bt = bs
V:
	gd = m.G1
	if gd == 0 {
		goto W
	}
	cO = ac
	cP = bt
X:
	bv = cO
	aI = cP
j:
	ge = m.G1
	if ge == 0 {
		goto Y
	}
	aK = d
	bx = bv
	ad = aI
	ae = aG
Z:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	K = bx
ab:
	gV = m.G1
	if gV == 0 {
		goto ac
	}
	aN = aK
	ag = ad
ad:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	bH = aN
af:
	hQ = m.G1
	if hQ == 0 {
		do = bH
		dp = K
		b6 = ag
		dq = k
		b7 = j
		dr = s
		b8 = 3
		goto ag
	}
	db = bH
	dc = K
	dd = ag
	bI = k
	de = ae
	df = s
ah:
	hR = m.G1
	if hR == 0 {
		goto ai
	}
	bJ = db
	bK = dc
	bL = dd
	bM = bI
	bN = de
	bO = j
	bP = df
k:
	hS = m.G1
	if hS == 0 {
		goto aj
	}
	bQ = bJ
	aW = bK
	bR = bL
	bS = bM
	bT = bN
	bU = bO
	bV = bP
ak:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(i == 6) != 0 {
		goto al
	}
	dn = bT
am:
	do = bQ
	dp = aW
	b6 = bR
	dq = bS
	b7 = bU
	dr = bV
	b8 = dn
ag:
	iC = m.G1
	if iC == 0 {
		goto an
	}
	ca = do
	cb = dp
	dy = b6
	dz = dq
ao:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
	dA = cb
aq:
	cc = dA
l:
	iI = m.G1
	if iI == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = dG
	d = dO
	cd = dH
	ce = dI
	F = dJ
	o = dK
	cf = dL
	G = dM
	p = dN
	goto u
a:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = E
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = D
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 36
	m.StepsLeft = b
	return 0
v:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	i = dV
	goto w
x:
	dX = m.G0
	cg = 16
	a6 = dX - cg
	m.G0 = a6
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ch
	dY = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	m.G0 = a6 + cg
	d0 = *(*int32)(unsafe.Add(a, _consts[16]))
	ap = dZ
	aq = d0
	L = 0
	goto y
z:
	cj = 0
	d2 = m.G1
	if d2 == 2 {
		goto as
	}
	ar = ap
	as = aq
	ck = cj
at:
	ea = m.G1
	if ea == 2 {
		goto au
	}
	cl = cj
av:
	eh = m.G1
	if eh == 0 {
		goto aw
	}
	T = ck
ax:
	ej = m.G1
	cn = 0
	if base.B2i32(ej == cn)|base.B2i32(cl == cn) != 0 {
		goto ay
	}
	a8 = ar
az:
	em = m.G1
	if em == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eB = m.G1
	if eB == 1 {
		w = d
		x = ap
		y = aq
		z = F
		A = o
		B = L
		C = G
		D = p
		E = 0
		goto a
	}
	at = cq
	goto A
as:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ar = d7
	as = d8
	ck = d9
	goto at
aB:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ar
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = T
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	cq = 0
	goto m
au:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	cl = eg
	goto av
aw:
	ei = m.G0
	cm = ei - 16
	m.G0 = cm
	T = cm
	goto ax
ay:
	m.StepsLeft = b - 1
	ek = Fn4014(m, ar, 18088032)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto aB
	}
	a8 = ek
	goto az
aA:
	if as == 3249 {
		goto aC
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	co = *(*int32)(unsafe.Add(a, uint32(ep+48)))
	if co == 0 {
		a9 = 2
		goto n
	}
	m.StepsLeft = b - 1
	eq = Fn7967(m, co, as, T+12)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if eq != 0 {
		goto aD
	}
	cp = 2
aE:
	a9 = cp
n:
	m.G0 = T + 16
	cq = a9
	goto m
aC:
	en = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+52)))
	a9 = eo
	goto n
aD:
	cp = er
	goto aE
B:
	au = aq
	goto C
D:
	if au != 0 {
		H = at
		cB = au
		goto H
	}
	eE = m.G0
	cr = 16
	bb = eE - cr
	m.G0 = bb
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cs
	eF = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+8)))
	m.G0 = bb + cr
	eH = *(*int32)(unsafe.Add(a, _consts[16]))
	U = eG
	av = eH
	goto E
F:
	bc = 0
	eJ = m.G1
	if eJ == 2 {
		goto aF
	}
	e = U
	W = av
	q = 1
	ct = bc
	N = bc
aG:
	eT = m.G1
	if eT == 2 {
		goto aH
	}
	X = bc
aI:
	e0 = m.G1
	if e0 != 0 {
		goto aJ
	}
	Y = base.B2i32(e == 0)
aK:
	e1 = m.G1
	if e1 == 0 {
		goto aL
	}
	be = Y
aM:
	e3 = m.G1
	cu = 0
	if base.B2i32(e3 == cu)|base.B2i32(X == cu) != 0 {
		goto aN
	}
	O = be
aO:
	e6 = m.G1
	if e6 == 0 {
		goto aP
	}
	r = e
	Z = N
aQ:
	e8 = m.G1
	if e8|Z == 0 {
		goto aR
	}
	fa = m.G1
	if r != 0 {
		goto aS
	}
	cw = 1
aT:
	if cw != 0 {
		goto aU
	}
	aw = r
aV:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(X == 2) != 0 {
		goto aW
	}
	cy = aw
aX:
	cz = cy
aY:
	fj = m.G1
	if fj == 0 {
		goto aZ
	}
	aa = cz
	ax = O
	ay = Z
f:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(X == 3) != 0 {
		goto a0
	}
a1:
	fm = m.G1
	if fm == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cA = 1
	fw = m.G1
	if fw == cA {
		w = d
		x = U
		y = av
		z = F
		A = o
		B = L
		C = G
		D = p
		E = cA
		goto a
	}
	bg = aD
	goto G
aF:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 20
	eN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	eP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = eO
	W = eS
	q = eP
	ct = eQ
	N = eR
	goto aG
c:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = aC
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aB
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	aD = 0
	goto b
aH:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	X = eZ
	goto aI
aJ:
	Y = ct
	goto aK
aL:
	if Y != 0 {
		aa = e
		ax = Y
		ay = N
		goto f
	}
	if e&3 != 0 {
		aa = e
		ax = Y
		ay = N
		goto f
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bd = e2 & 8
	if bd != 0 {
		aa = e
		ax = bd
		ay = N
		goto f
	}
	be = bd
	goto aM
aN:
	m.StepsLeft = b - 1
	e4 = Fn4014(m, e, 18088032)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		az = e
		aA = be
		aB = N
		aC = 0
		goto c
	}
	O = e4
	goto aO
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if W != 3249 {
		e7 = *(*int32)(unsafe.Add(a, uint32(cv+48)))
		r = e7
		Z = base.B2i32(q != 2)
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv+52))) = q
	aD = q
	goto b
aR:
	if r == 0 {
		cz = r
		goto aY
	}
	m.StepsLeft = b - 1
	e9 = Fn7970(m, r, W)
	a = m.M
	b = m.StepsLeft
	aD = q
	goto b
aS:
	cw = fa
	goto aT
aU:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(X == 1) != 0 {
		goto a3
	}
	bf = r
a4:
	fe = m.G1
	if fe == 0 {
		goto a5
	}
a6:
	aw = bf
	goto aV
a3:
	m.StepsLeft = b - 1
	fc = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fd = m.G1
	if fd == cx {
		az = r
		aA = O
		aB = Z
		aC = cx
		goto c
	}
	bf = fc
	goto a4
a5:
	ff = *(*int32)(unsafe.Add(a, uint32(O+24)))
	*(*int32)(unsafe.Add(a, uint32(ff+48))) = bf
	goto a6
aW:
	m.StepsLeft = b - 1
	fh = Fn7968(m, aw, W, q)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		az = aw
		aA = O
		aB = Z
		aC = 2
		goto c
	}
	cy = fh
	goto aX
aZ:
	aD = q
	goto b
a0:
	m.StepsLeft = b - 1
	Fn4095(m, aa)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		az = aa
		aA = ax
		aB = ay
		aC = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cC = 0
	bh = base.B2i32(H&1 == cC)
	if bh != cC {
		bi = bh
		goto J
	}
	bj = H
	bk = bh
	f = H >> 1
	goto i
K:
	fA = m.G1
	if fA == 2 {
		goto a7
	}
	aE = H
a8:
	fH = m.G1
	fI = m.G1
	if fI == 2 {
		goto a9
	}
	cD = 0
ba:
	if base.B2i32(fH == 0)|base.B2i32(cD == 0) != 0 {
		goto bb
	}
	cF = aE
bc:
	fR = m.G1
	if fR == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f2 = m.G1
	if f2 == 1 {
		w = d
		x = H
		y = bi
		z = F
		A = o
		B = L
		C = G
		D = p
		E = 2
		goto a
	}
	cI = cH
	goto L
a7:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	aE = fG
	goto a8
be:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cE
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cG = 4
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + cG
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = aE
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + cG
	cH = 0
	goto o
a9:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cD = fO
	goto ba
bb:
	cE = 0
	m.StepsLeft = b - 1
	fP = Fn5919(m, aE, cE)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto be
	}
	cF = fP
	goto bc
bd:
	cH = cF
	goto o
M:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	I = cJ
	aF = base.B2i32(3 < uint32(cJ))
	goto N
O:
	if base.B2i32(aF == 0)&base.B2i32(I != 2) != 0 {
		bJ = d
		bK = I
		bL = aF
		bM = F
		bN = o
		bO = G
		bP = p
		goto k
	}
	bl = I - 65533
	switch bl {
	case 0, 2:
		bJ = d
		bK = I
		bL = bl
		bM = F
		bN = o
		bO = G
		bP = p
		goto k
	default:
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = f5
	cK = bl
	bn = base.I32_extend16_s(I)
	j = c + 16
	goto P
Q:
	J = bm
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		db = d
		dc = J
		dd = J
		bI = bn
		de = o
		df = p
		goto ah
	}
	bo = J - 1
	f7 = *(*int32)(unsafe.Add(a, uint32(j+bo<<2)))
	if f7 == 0 {
		J = bo
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	cL = 1
	cM = c + 12
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = cL - 1
	bq = cM + 4
	f8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if f8 == 0 {
		cL = bp
		cM = bq
		goto bg
	}
	ac = bo
	br = J
	k = bp
	aG = bq
	s = base.B2i32(bp == 0)
	goto R
S:
	if s != 0 {
		bv = ac
		aI = br
		goto j
	}
	cN = ac + k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cN
	bs = cN
	goto T
U:
	m.StepsLeft = b - 1
	gb = Fn525(m, c, k)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		w = d
		x = ac
		y = bs
		z = k
		A = aG
		B = f
		C = j
		D = s
		E = 3
		goto a
	}
	bt = gb
	goto V
W:
	if bt == 0 {
		goto bh
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = bu << 2
	if aH == 0 {
		bv = aH
		aI = bu
		goto j
	}
	base.MemoryCopy(m, j, aG, aH)
	cO = aH
	cP = bu
	goto X
bh:
	m.StepsLeft = b
	return -1
Y:
	aJ = 0
	if f == aJ {
		cc = aJ
		goto l
	}
	cQ = base.I32_div_u_s(f+8, int32(9))
	if d != 0 {
		goto bi
	}
	cR = aI
bj:
	if uint32(cR) < uint32(cQ) {
		cc = aJ
		goto l
	}
	gf = m.G0
	cS = 16
	bw = gf - cS
	m.G0 = bw
	cT = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cT
	gg = *(*int32)(unsafe.Add(a, uint32(cT+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	m.G0 = bw + cS
	gi = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = gi
	bx = aJ
	ad = gh
	ae = cQ
	goto Z
bi:
	cR = d + 1
	goto bj
aa:
	cU = 0
	gk = m.G1
	if gk == 2 {
		goto bk
	}
	aL = ad
	aM = aK
	cV = cU
bl:
	gt = m.G1
	if gt == 2 {
		goto bm
	}
	cW = cU
bn:
	gA = m.G1
	if gA == 0 {
		goto bo
	}
	af = cV
bp:
	gC = m.G1
	cY = 0
	if base.B2i32(gC == cY)|base.B2i32(cW == cY) != 0 {
		goto bq
	}
	bz = aL
br:
	gF = m.G1
	if gF == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gU = m.G1
	if gU == 1 {
		w = aK
		x = bx
		y = ad
		z = k
		A = ae
		B = f
		C = j
		D = s
		E = 4
		goto a
	}
	K = c1
	goto ab
bk:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 12
	gp = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(by)))
	gr = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aL = gq
	aM = gr
	cV = gs
	goto bl
bt:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aL
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = af
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	c1 = 0
	goto p
bm:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cW = gz
	goto bn
bo:
	gB = m.G0
	cX = gB - 16
	m.G0 = cX
	af = cX
	goto bp
bq:
	m.StepsLeft = b - 1
	gD = Fn4014(m, aL, 18088032)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bt
	}
	bz = gD
	goto br
bs:
	if aM == 3249 {
		goto bu
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bz+24)))
	cZ = *(*int32)(unsafe.Add(a, uint32(gI+48)))
	if cZ == 0 {
		bA = 2
		goto q
	}
	m.StepsLeft = b - 1
	gJ = Fn7967(m, cZ, aM, af+12)
	a = m.M
	b = m.StepsLeft
	gK = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if gJ != 0 {
		goto bv
	}
	c0 = 2
bw:
	bA = c0
q:
	m.G0 = af + 16
	c1 = bA
	goto p
bu:
	gG = *(*int32)(unsafe.Add(a, uint32(bz+24)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+52)))
	bA = gH
	goto q
bv:
	c0 = gK
	goto bw
ac:
	gW = base.B2i32(K != 2)
	if K != 2 {
		bQ = gW
		aW = K
		bR = ad
		bS = k
		bT = ae
		bU = j
		bV = s
		goto ak
	}
	gX = m.G0
	c2 = 16
	bC = gX - c2
	m.G0 = bC
	c3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c3
	gY = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+8)))
	m.G0 = bC + c2
	g0 = *(*int32)(unsafe.Add(a, _consts[17]))
	aN = g0
	ag = gZ
	goto ad
ae:
	bD = 0
	g2 = m.G1
	if g2 == 2 {
		goto bx
	}
	g = ag
	ai = aN
	t = 7
	c4 = bD
	P = bD
by:
	hc = m.G1
	if hc == 2 {
		goto bz
	}
	aj = bD
bA:
	hj = m.G1
	if hj != 0 {
		goto bB
	}
	ak = base.B2i32(g == 0)
bC:
	hk = m.G1
	if hk == 0 {
		goto bD
	}
	bF = ak
bE:
	hm = m.G1
	c5 = 0
	if base.B2i32(hm == c5)|base.B2i32(aj == c5) != 0 {
		goto bF
	}
	Q = bF
bG:
	hp = m.G1
	if hp == 0 {
		goto bH
	}
	u = g
	al = P
bI:
	hr = m.G1
	if hr|al == 0 {
		goto bJ
	}
	ht = m.G1
	if u != 0 {
		goto bK
	}
	c7 = 1
bL:
	if c7 != 0 {
		goto bM
	}
	aO = u
bN:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(aj == 2) != 0 {
		goto bO
	}
	c9 = aO
bP:
	da = c9
bQ:
	hC = m.G1
	if hC == 0 {
		goto bR
	}
	am = da
	aP = Q
	aQ = al
g:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aj == 3) != 0 {
		goto bS
	}
bT:
	hF = m.G1
	if hF == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hP = m.G1
	if hP == 1 {
		w = aN
		x = K
		y = ag
		z = k
		A = ae
		B = f
		C = j
		D = s
		E = 5
		goto a
	}
	bH = aV
	goto af
bx:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 20
	g6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = g7
	ai = hb
	t = g8
	c4 = g9
	P = ha
	goto by
e:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aU
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aR
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aT
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	aV = 0
	goto d
bz:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	aj = hi
	goto bA
bB:
	ak = c4
	goto bC
bD:
	if ak != 0 {
		am = g
		aP = ak
		aQ = P
		goto g
	}
	if g&3 != 0 {
		am = g
		aP = ak
		aQ = P
		goto g
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bE = hl & 8
	if bE != 0 {
		am = g
		aP = bE
		aQ = P
		goto g
	}
	bF = bE
	goto bE
bF:
	m.StepsLeft = b - 1
	hn = Fn4014(m, g, 18088032)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		aR = g
		aS = bF
		aT = P
		aU = 0
		goto e
	}
	Q = hn
	goto bG
bH:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	if ai != 3249 {
		hq = *(*int32)(unsafe.Add(a, uint32(c6+48)))
		u = hq
		al = base.B2i32(t != 2)
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c6+52))) = t
	aV = t
	goto d
bJ:
	if u == 0 {
		da = u
		goto bQ
	}
	m.StepsLeft = b - 1
	hs = Fn7970(m, u, ai)
	a = m.M
	b = m.StepsLeft
	aV = t
	goto d
bK:
	c7 = ht
	goto bL
bM:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(aj == 1) != 0 {
		goto bV
	}
	bG = u
bW:
	hx = m.G1
	if hx == 0 {
		goto bX
	}
bY:
	aO = bG
	goto bN
bV:
	m.StepsLeft = b - 1
	hv = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	hw = m.G1
	if hw == c8 {
		aR = u
		aS = Q
		aT = al
		aU = c8
		goto e
	}
	bG = hv
	goto bW
bX:
	hy = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	*(*int32)(unsafe.Add(a, uint32(hy+48))) = bG
	goto bY
bO:
	m.StepsLeft = b - 1
	hA = Fn7968(m, aO, ai, t)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aR = aO
		aS = Q
		aT = al
		aU = 2
		goto e
	}
	c9 = hA
	goto bP
bR:
	aV = t
	goto d
bS:
	m.StepsLeft = b - 1
	Fn4095(m, am)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		aR = am
		aS = aP
		aT = aQ
		aU = 3
		goto e
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dg
	if bI <= dg {
		goto bZ
	}
	dh = 1
b0:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(dh)
	m.StepsLeft = b
	return -1
bZ:
	dh = -1
	goto b0
aj:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b
	return -1
al:
	bW = 0
	hU = m.G1
	if hU == 2 {
		goto b1
	}
	aX = aW
	di = bW
	dj = bW
b2:
	h2 = m.G1
	if h2 == 2 {
		goto b3
	}
	aY = bW
b4:
	h9 = m.G1
	if h9 == 0 {
		goto b5
	}
	v = di
	aZ = dj
b6:
	ib = m.G1
	dk = 0
	if base.B2i32(ib == dk)|base.B2i32(aY == dk) != 0 {
		goto b7
	}
	R = aX
b8:
	ie = m.G1
	if ie == 0 {
		goto b9
	}
	a0 = aZ
ca:
	ih = m.G1
	if ih == 0 {
		goto cb
	}
	a1 = R
	a2 = v
cc:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(aY == 1) != 0 {
		goto cd
	}
ce:
	il = m.G1
	if il == 0 {
		goto cf
	}
	ao = a1
	S = a2
cg:
	im = m.G1
	if im == 0 {
		goto ch
	}
	a3 = ao
ci:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(aY == 2) != 0 {
		goto cj
	}
ck:
	iq = m.G1
	if iq == 0 {
		goto cl
	}
	bZ = a3
	b0 = S
r:
	ir = m.G1
	if ir == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iB = m.G1
	if iB == 1 {
		w = bQ
		x = aW
		y = bR
		z = bS
		A = bT
		B = f
		C = bU
		D = bV
		E = 6
		goto a
	}
	dn = dm
	goto am
b1:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 12
	hY = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	h0 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	aX = hZ
	di = h1
	dj = h0
	goto b2
h:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = b4
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b1
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b3
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 12
	dm = 0
	goto s
b3:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	aY = h8
	goto b4
b5:
	ia = m.G0
	bY = ia - 32
	m.G0 = bY
	v = bY
	aZ = bY + 28
	goto b6
b7:
	m.StepsLeft = b - 1
	ic = Fn5919(m, aX, aZ)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		b1 = aX
		b2 = v
		b3 = aZ
		b4 = 0
		goto h
	}
	R = ic
	goto b8
b9:
	ig = *(*int32)(unsafe.Add(a, uint32(v)+28))
	a0 = base.B2i32(ig == 0)
	goto ca
cb:
	if a0 != 0 {
		ao = R
		S = v
		goto cg
	}
	if 4294934527 < uint32(R) {
		bZ = R
		b0 = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = R
	ii = *(*int32)(unsafe.Add(a, _consts[18]))
	a1 = ii
	a2 = v + 16
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn3986(m, a1, 16976058, a2)
	a = m.M
	b = m.StepsLeft
	dl = 1
	ik = m.G1
	if ik == dl {
		b1 = a1
		b2 = a2
		b3 = a0
		b4 = dl
		goto h
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	if uint32(ao) < 65536 {
		bZ = ao
		b0 = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao
	in = *(*int32)(unsafe.Add(a, _consts[18]))
	a3 = in
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3986(m, a3, 16976111, S)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		b1 = a3
		b2 = S
		b3 = a0
		b4 = 2
		goto h
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.G0 = b0 + 32
	dm = bZ & 65535
	goto s
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if a4 == 0 {
		goto cn
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = f + iD*-9
	if 10 <= uint32(a4) {
		goto co
	}
	dw = a4
	dx = b6
	b9 = ds
cp:
	ca = b9 + 8
	cb = dw
	dy = dx
	dz = b9
	goto ao
cn:
	m.StepsLeft = b
	return 0
co:
	a5 = a4
	dt = ds
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = dt - 1
	iE = base.B2i32(99 < uint32(a5))
	dv = base.I32_div_u_s(a5, int32(10))
	if 99 < uint32(a5) {
		a5 = dv
		dt = du
		goto cq
	}
	dw = dv
	dx = iE
	b9 = du
	goto cp
ap:
	m.StepsLeft = b - 1
	iG = Fn522(m, c, b8, ca)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		w = ca
		x = cb
		y = dy
		z = dz
		A = b8
		B = f
		C = b7
		D = dr
		E = 7
		goto a
	}
	dA = iG
	goto aq
ar:
	m.StepsLeft = b
	return cc
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, be, bf, bg, bh, bi, s, bj, bk, bl, bm, bn, bo, q, v, c int32
	var aj, f, d, bp, bq, br, bs, bt, bu, bv, e, bw, bx, ak, g, al int32
	var by, bz, am, an, ao, bA, bB, bC, bD, bE, y, z, bF, ap, bG, aq int32
	var bH, A, bI, bJ, B, bK, ar, bL, bM, as, bN, bO, C, bP, at, bQ int32
	var bR, D, bS, bT, E, bU, au, bV, bW, T, bX, U, V, bY, av, bZ int32
	var b0, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, aw, cd int32
	var ax, ce, cf, ay, az, cg, aA, ch, ci, aB, F, cj, ck, cl, cm, cn int32
	var co, aC, cp, cq, cr, cs, ct, aD, cu, G, cv, cw, H, cx, aE, cy int32
	var cz, aF, W, I, cA, J, cB, X, cC, cD, cE, cF, cG, aG, cH, cI int32
	var K, aH, cJ, cK, cL, cM, cN, cO, cP, aI, cQ, aJ, r, aK, cR, cS int32
	var cT, aL, cU, cV, Y, cW, aM, cX, cY, cZ, c0, c1, c2, c3, aN, c4 int32
	var c5, c6, aO, c7, aP, c8, Z, aQ, c9, da, aR, aS, L, p, w, db int32
	var N, dc, O, dd, de, df, dg, dh, P, di, dj, dk, dl, Q, aa, aT int32
	var aU, dm, dn, do, dp, dq, dr, ds, aV, dt, du, dv, ab, ac, dw, aW int32
	var dx, dy, aX, dz, dA, dB, dC, dD, dE, dF, R, dG, dH, dI, aY, dJ int32
	var x, dK, aZ, dL, dM, ad, a0, a1, ae, af, S, a2, a3, a4, a5, dN int32
	var ag, dO, a6, dP, a7, dQ, a8, a9, ah, ba, bb, dR, dS, bc, bd, dT int32
	var dU, ai, dV, dW, dX, i, j, k, l, n, o, dY, dZ, d0, d1, d2 int32
	var d3, t, d4, d5, d6 int32
	u = 0
	be = m.G1
	if be == 2 {
		goto h
	}
	q = l0
	v = l1
	c = l2
	aj = u
	f = u
	d = u
i:
	bp = m.G1
	if bp == 2 {
		goto j
	}
	e = u
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	g = aj
	al = u
m:
	by = m.G1
	if by == 0 {
		goto n
	}
o:
	bz = m.G1
	am = 0
	if base.B2i32(bz == am)|base.B2i32(e == am) != 0 {
		goto p
	}
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	y = q
	z = v
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	A = z
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	B = y
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	as = B
A:
	bN = m.G1
	if bN == 0 {
		goto B
	}
	C = as
C:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	D = C
E:
	bS = m.G1
	if bS == 0 {
		goto F
	}
	E = A
G:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	T = E
I:
	bX = m.G1
	if bX == 0 {
		W = D
		I = T
		goto J
	}
	U = D
	V = T
K:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	G = U
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	H = V
O:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	aF = G
Q:
	W = aF
	I = H
J:
	cA = m.G1
	if cA == 0 {
		goto R
	}
	J = W
S:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	aP = J
U:
	c8 = m.G1
	if c8 == 0 {
		goto V
	}
	L = aP
	p = c
	w = f
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	N = L
Y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
	x = d
aa:
	dK = m.G1
	if dK == 0 {
		goto ab
	}
	bc = N
	bd = x
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	ai = bc
ae:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 9) != 0 {
		goto af
	}
ag:
	dX = m.G1
	if dX == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	q = bj
	v = bo
	c = bk
	aj = bl
	f = bm
	d = bn
	goto i
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = o
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	m.StepsLeft = b
	return 0
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	e = bv
	goto k
l:
	bx = m.G0
	ak = bx - 16
	m.G0 = ak
	g = ak
	al = base.B2i32(q < 0)
	goto m
n:
	if al != 0 {
		goto ai
	}
	switch q {
	case 0:
		U = q
		V = v
		goto K
	case 1:
		goto s
	default:
	}
ai:
	goto o
p:
	an = 0
	ao = 1
	m.StepsLeft = b - 1
	Fn8594(m, q, an, ao)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ao {
		i = q
		j = v
		k = c
		l = f
		n = d
		o = an
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	bE = *(*int32)(unsafe.Add(a, _consts[19]))
	y = bD
	z = bE
	goto u
v:
	ap = 0
	m.StepsLeft = b - 1
	bG = Fn8618(m, c, z, ap, ap)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bH = m.G1
	if bH == aq {
		i = y
		j = z
		k = c
		l = f
		n = d
		o = aq
		goto a
	}
	A = bG
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	bJ = *(*int32)(unsafe.Add(a, _consts[20]))
	B = bJ
	goto y
z:
	ar = 1
	m.StepsLeft = b - 1
	bL = Fn8618(m, c, B, ar, g)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ar {
		i = B
		j = A
		k = c
		l = f
		n = d
		o = 2
		goto a
	}
	as = bL
	goto A
B:
	bO = *(*int32)(unsafe.Add(a, _consts[21]))
	C = bO
	goto C
D:
	at = 0
	m.StepsLeft = b - 1
	bQ = Fn8618(m, c, C, at, at)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = C
		j = A
		k = c
		l = f
		n = d
		o = 3
		goto a
	}
	D = bQ
	goto E
F:
	bT = *(*int32)(unsafe.Add(a, _consts[19]))
	E = bT
	goto G
H:
	au = 0
	m.StepsLeft = b - 1
	bV = Fn8618(m, c, E, au, au)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = D
		j = E
		k = c
		l = f
		n = d
		o = 4
		goto a
	}
	T = bV
	goto I
L:
	av = 0
	bZ = m.G1
	if bZ == 2 {
		goto aj
	}
	h = c
ak:
	b6 = m.G1
	if b6 == 2 {
		goto al
	}
	aw = av
am:
	cd = m.G1
	if cd != 0 {
		goto an
	}
	ax = base.B2i32(h == 0)
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
aq:
	cg = m.G1
	aA = 0
	if base.B2i32(cg == aA)|base.B2i32(aw == aA) != 0 {
		goto ar
	}
	aB = h
as:
	F = aB
b:
	cj = m.G1
	if cj == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = m.G1
	if cu == 1 {
		i = U
		j = V
		k = c
		l = f
		n = d
		o = 5
		goto a
	}
	G = aD
	goto M
aj:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	h = b5
	goto ak
au:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aC
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = h
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aC
	aD = 0
	goto c
al:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aw = cc
	goto am
an:
	ax = av
	goto ao
ap:
	if ax != 0 {
		F = h
		goto b
	}
	if h&3 != 0 {
		F = h
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = cf & 31
	if int32(1)<<(uint(ay)%32)&1098768 != 0 {
		goto av
	}
	az = 0
aw:
	if az != 0 {
		F = h
		goto b
	}
	goto aq
av:
	az = base.B2i32(uint32(ay) <= 20)
	goto aw
ar:
	m.StepsLeft = b - 1
	ch = Fn6057(m, h, 2)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto au
	}
	aB = ch
	goto as
at:
	aD = F
	goto c
N:
	cw = *(*int32)(unsafe.Add(a, _consts[21]))
	H = cw
	goto O
P:
	aE = 0
	m.StepsLeft = b - 1
	cy = Fn8618(m, G, H, aE, aE)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = G
		j = H
		k = c
		l = f
		n = d
		o = 6
		goto a
	}
	aF = cy
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	J = g + 12
	goto S
T:
	X = 0
	cC = m.G1
	if cC == 2 {
		goto ax
	}
	K = J
	aH = X
ay:
	cJ = m.G1
	if cJ == 2 {
		goto az
	}
	aI = X
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	r = aH
	aK = X
aC:
	cR = m.G1
	if cR == 0 {
		goto aD
	}
aE:
	cT = m.G1
	aL = 0
	if base.B2i32(cT == aL)|base.B2i32(aI == aL) != 0 {
		goto aF
	}
	Y = r
aG:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
aI:
	aM = Y
aJ:
	cX = m.G1
	if cX == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c7 = m.G1
	if c7 == 1 {
		i = J
		j = I
		k = c
		l = f
		n = d
		o = 7
		goto a
	}
	aP = aO
	goto U
ax:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 8
	cG = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aG)))
	cI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	K = cH
	aH = cI
	goto ay
aL:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = r
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 8
	aO = 0
	goto d
az:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aI = cP
	goto aA
aB:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	r = aJ
	aK = base.B2i32(aJ == 0)
	goto aC
aD:
	if aK != 0 {
		goto e
	}
	if r&3 != 0 {
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if cS&31 == 5 {
		aM = r
		goto aJ
	}
e:
	goto aE
aF:
	m.StepsLeft = b - 1
	cU = Fn6087(m, r, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aL
	}
	Y = cU
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(K))) = Y
	goto aI
aK:
	aO = aM
	goto d
V:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = Z + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if c9&32 != 0 {
		goto aM
	}
	aR = aQ
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	L = base.B2i32(1073741824 <= uint32(aS))
	p = aS
	w = aR
	goto W
aM:
	da = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = da
	goto aN
X:
	if L != 0 {
		bc = L
		bd = d
		goto ac
	}
	N = p << 1
	goto Y
Z:
	O = 0
	dd = m.G1
	if dd == 2 {
		goto aO
	}
	Q = O
	aa = N
	aT = O
	aU = O
aP:
	dm = m.G1
	if dm == 2 {
		goto aQ
	}
	aV = O
aR:
	dt = m.G1
	if dt == 0 {
		goto aS
	}
	ab = aT
	ac = aU
aT:
	dw = m.G1
	aW = 0
	if base.B2i32(dw == aW)|base.B2i32(aV == aW) != 0 {
		goto aU
	}
	aX = Q
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		i = N
		j = I
		k = p
		l = w
		n = d
		o = 8
		goto a
	}
	x = aY
	goto aa
aO:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = di
	aa = dj
	aT = dl
	aU = dk
	goto aP
aX:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ab
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	aY = 0
	goto f
aQ:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aV = ds
	goto aR
aS:
	du = *(*int32)(unsafe.Add(a, _consts[22]))
	dv = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = dv
	ac = du
	goto aT
aU:
	m.StepsLeft = b - 1
	dx = Fn7520(m, ab, Q, aa, ac)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aX
	}
	aX = dx
	goto aV
aW:
	aY = aX
	goto f
ab:
	aZ = x + 16
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if dL&32 != 0 {
		goto aY
	}
	ad = aZ
aZ:
	if p == 0 {
		goto g
	}
	a0 = 0
	if p != 1 {
		goto a0
	}
	ah = a0
a1:
	ba = ad + ah<<1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ah+w))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bb&15)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(ba)+1)) = uint8(dR)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>4))+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(dS)
g:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.G0 = g + 16
	m.StepsLeft = b
	return x
aY:
	dM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ad = dM
	goto aZ
a0:
	a1 = 1
	ae = a0
	af = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = af + ad
	a2 = 1
	a3 = ae + w
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = 15
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(a4&a5)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(S+a2))) = uint8(dN)
	ag = 4
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(ag)%32)))+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dO)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a2))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(a6&a5)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(S+3))) = uint8(dP)
	a7 = 2
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(ag)%32)))+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(S+a7))) = uint8(dQ)
	a8 = ae + a7
	a9 = af + ag
	if p<<(uint(a1)%32)&2147483644 != a9 {
		ae = a8
		af = a9
		goto a2
	}
	if p&a1 == 0 {
		goto g
	}
	ah = a8
	goto a1
ad:
	dU = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = dU
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3986(m, ai, 16858621, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = ai
		j = I
		k = p
		l = w
		n = bd
		o = 9
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bK, bL, bM, bN, bO, j, bP, bQ, bR, bS, e, d, aN, aO, bT int32
	var bU, bV, bW, bX, bY, bZ, k, b0, b1, L, l, b2, aP, aQ, N, b3 int32
	var aR, b4, b5, b6, b7, aS, aT, O, n, aU, P, Q, R, o, aV, p int32
	var q, S, T, r, b8, U, s, b9, ca, aW, V, t, aX, W, X, Y int32
	var u, aY, v, w, Z, cb, cc, cd, ce, cf, cg, aZ, a0, aa, x, a1 int32
	var ab, ac, ad, y, a2, z, A, B, ch, ci, cj, ck, cl, cm, cn, co int32
	var a3, a4, ae, C, a5, af, ag, ah, D, a6, E, F, a7, ai, aj, ak int32
	var cp, cq, cr, cs, ct, al, am, a8, cu, cv, a9, an, ba, bb, bc, ao int32
	var ap, aq, cw, cx, cy, cz, cA, ar, as, bd, cB, cC, be, at, bf, bg int32
	var au, cD, cE, av, aw, ax, cF, cG, cH, cI, cJ, ay, az, bh, cK, cL int32
	var bi, aA, bj, bk, cM, cN, bl, aB, aC, aD, cO, cP, cQ, cR, cS, aE int32
	var aF, bm, cT, cU, bn, aG, bo, bp, cV, cW, c, f, g, cX, bq, aH int32
	var cY, cZ, c0, c1, c2, br, c3, c4, bs, bt, c5, c6, c7, c8, c9, da int32
	var db, bu, dc, dd, bv, de, bw, G, h, df, dg, bx, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, by, dq, dr, ds, bz, dt, H, du, aI, dv, dw int32
	var dx, dy, dz, bA, dA, dB, bB, bC, dC, dD, dE, dF, dG, dH, dI, bD int32
	var dJ, dK, bE, dL, bF, I, i, dM, dN, bG, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, bH, dX, dY, dZ, bI, bJ, d0, aJ, d1, d2, d3, d4, aK int32
	var aL, aM, d5, d6, d7, d8, d9, ea, J, eb, ec, ed int32
	K = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	e = l0
	d = l1
	aN = K
	aO = K
k:
	bT = m.G1
	if bT == 2 {
		goto l
	}
	k = K
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	f = aN
	g = aO
o:
	cX = m.G1
	bq = 0
	if base.B2i32(cX == bq)|base.B2i32(k == bq) != 0 {
		goto p
	}
	H = e
q:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aJ = d
s:
	d1 = m.G1
	if d1 == 0 {
		goto t
	}
u:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	d4 = m.G1
	if d4 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bP
	d = bS
	aN = bQ
	aO = bR
	goto k
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aM
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	m.StepsLeft = b
	return 0
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	k = bZ
	goto m
n:
	b1 = m.G0
	L = b1 - 16
	m.G0 = L
	l = 0
	if e == d {
		c = l
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = 8
	aQ = 127
	N = int32(uint32(b2)>>(uint(aP)%32)) & aQ
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if N != int32(uint32(b3)>>(uint(aP)%32))&aQ {
		goto y
	}
	switch N - 59 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
	case 9:
		goto E
	case 42:
		goto F
	case 50:
		goto G
	case 51:
		goto H
	case 52:
		goto I
	}
	f = N
	g = L
	goto o
a:
	m.G0 = L + 16
	m.StepsLeft = b
	return c
y:
	c = -1
	goto a
I:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = base.B2i32(cV != cW)
	goto a
H:
	bl = 1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aC != cO {
		c = bl
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if cP != cQ {
		c = bl
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if aC != 0 {
		goto J
	}
K:
	bp = 0
L:
	c = base.B2i32(bp != 0)
	goto a
G:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = base.B2i32(cM != cN)
	goto a
E:
	au = 1
	cD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cD != cE {
		c = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if aw != cF {
		c = au
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if cG != cH {
		c = au
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(av)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if aw != 0 {
		goto M
	}
N:
	bk = 0
O:
	c = base.B2i32(bk != 0)
	goto a
F:
	bc = 1
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ap != cw {
		c = bc
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if cx != cy {
		c = bc
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if ap != 0 {
		goto P
	}
Q:
	bg = 0
R:
	c = base.B2i32(bg != 0)
	goto a
D:
	a7 = 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if aj != cp {
		c = a7
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cq != cr {
		c = a7
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if aj != 0 {
		goto S
	}
T:
	bb = 0
U:
	c = base.B2i32(bb != 0)
	goto a
C:
	B = 1
	ch = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ch != ci {
		c = B
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cj != ck {
		c = B
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cl != cm {
		c = B
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	co = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cn != co {
		c = B
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if C == 0 {
		E = ae
		F = C
		goto c
	}
	if ae != C {
		E = ae
		F = C
		goto c
	}
	a5 = 1
	af = a3 + a5
	ag = a4 + a5
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if D == 0 {
		E = ah
		F = D
		goto c
	}
	a6 = 1
	if ah == D {
		af = af + a6
		ag = ag + a6
		goto V
	}
	E = ah
	F = D
c:
	c = base.B2i32(F-E != 0)
	goto a
B:
	Z = 1
	cb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cb != cc {
		c = Z
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cd != ce {
		c = Z
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cf != cg {
		c = Z
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if x == 0 {
		z = aa
		A = x
		goto d
	}
	if aa != x {
		z = aa
		A = x
		goto d
	}
	a1 = 1
	ab = aZ + a1
	ac = a0 + a1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if y == 0 {
		z = ad
		A = y
		goto d
	}
	a2 = 1
	if ad == y {
		ab = ab + a2
		ac = ac + a2
		goto W
	}
	z = ad
	A = y
d:
	c = base.B2i32(A-z != 0)
	goto a
A:
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	T = S
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if r == 0 {
		goto e
	}
	if r == 69 {
		goto e
	}
	if r == 101 {
		goto e
	}
	if 9 <= uint32((r-49)&255) {
		T = T + 1
		goto X
	}
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b9 != ca {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if t == 0 {
		v = V
		w = t
		goto f
	}
	if V != t {
		v = V
		w = t
		goto f
	}
	aX = 1
	W = S + aX
	X = aW + aX
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if u == 0 {
		v = Y
		w = u
		goto f
	}
	aY = 1
	if Y == u {
		W = W + aY
		X = X + aY
		goto aa
	}
	v = Y
	w = u
f:
	c = base.B2i32(w-v != 0)
	goto a
z:
	aR = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b4 != b5 {
		c = aR
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if b6 != b7 {
		c = aR
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if n == 0 {
		p = O
		q = n
		goto g
	}
	if O != n {
		p = O
		q = n
		goto g
	}
	aU = 1
	P = aS + aU
	Q = aT + aU
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if o == 0 {
		p = R
		q = o
		goto g
	}
	aV = 1
	if R == o {
		P = P + aV
		Q = Q + aV
		goto ab
	}
	p = R
	q = o
g:
	c = base.B2i32(q-p != 0)
	goto a
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = b8
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if s == 0 {
		c = l
		goto a
	}
	if s == 69 {
		c = l
		goto a
	}
	if s == 101 {
		c = l
		goto a
	}
	if 8 < uint32((s-49)&255) {
		U = U + 1
		goto ac
	}
	goto Y
Z:
	c = 1
	goto a
S:
	al = cs
	am = ct
	a8 = aj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a9 = cu - cv
	if a9 != 0 {
		bb = a9
		goto U
	}
	an = 1
	ba = a8 - an
	if ba != 0 {
		al = al + an
		am = am + an
		a8 = ba
		goto ad
	}
	goto T
P:
	ar = cz
	as = cA
	bd = ap
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	be = cB - cC
	if be != 0 {
		bg = be
		goto R
	}
	at = 1
	bf = bd - at
	if bf != 0 {
		ar = ar + at
		as = as + at
		bd = bf
		goto ae
	}
	goto Q
M:
	ay = cI
	az = cJ
	bh = aw
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bi = cK - cL
	if bi != 0 {
		bk = bi
		goto O
	}
	aA = 1
	bj = bh - aA
	if bj != 0 {
		ay = ay + aA
		az = az + aA
		bh = bj
		goto af
	}
	goto N
J:
	aE = cR
	aF = cS
	bm = aC
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bn = cT - cU
	if bn != 0 {
		bp = bn
		goto L
	}
	aG = 1
	bo = bm - aG
	if bo != 0 {
		aE = aE + aG
		aF = aF + aG
		bm = bo
		goto ag
	}
	goto K
p:
	aH = 0
	cY = m.G1
	if cY == 2 {
		goto ah
	}
	bs = aH
	bt = aH
ai:
	c5 = m.G1
	if c5 == 2 {
		goto aj
	}
	bu = aH
ak:
	dc = m.G1
	if dc == 0 {
		goto al
	}
	G = bs
	h = bt
am:
	df = m.G1
	if df == 0 {
		goto an
	}
ao:
	dg = m.G1
	bx = 0
	if base.B2i32(dg == bx)|base.B2i32(bu == bx) != 0 {
		goto ap
	}
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
as:
	dj = m.G1
	if dj == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		aK = e
		aL = d
		aM = 0
		goto b
	}
	H = bz
	goto q
ah:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(br)))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bs = c4
	bt = c3
	goto ai
au:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(by))) = h
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = G
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bz = 0
	goto h
aj:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bu = db
	goto ak
al:
	dd = m.G0
	bv = dd - 16
	m.G0 = bv
	if uint32(f) <= 111 {
		goto av
	}
	bw = 0
aw:
	G = bw
	h = bv
	goto am
av:
	de = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[26])))
	bw = de
	goto aw
an:
	if G != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4006(m, 16906719, h)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto au
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = h + 16
	bz = G
	goto h
r:
	aI = 0
	dv = m.G1
	if dv == 2 {
		goto ax
	}
	bB = aI
	bC = aI
ay:
	dC = m.G1
	if dC == 2 {
		goto az
	}
	bD = aI
aA:
	dJ = m.G1
	if dJ == 0 {
		goto aB
	}
	I = bB
	i = bC
aC:
	dM = m.G1
	if dM == 0 {
		goto aD
	}
aE:
	dN = m.G1
	bG = 0
	if base.B2i32(dN == bG)|base.B2i32(bD == bG) != 0 {
		goto aF
	}
aG:
	dP = m.G1
	if dP == 0 {
		goto aH
	}
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = 1
	d0 = m.G1
	if d0 == bJ {
		aK = H
		aL = d
		aM = bJ
		goto b
	}
	aJ = bI
	goto s
ax:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = dB
	bC = dA
	goto ay
aK:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = i
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = I
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	bI = 0
	goto i
az:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bD = dI
	goto aA
aB:
	dK = m.G0
	bE = dK - 16
	m.G0 = bE
	if uint32(f) <= 111 {
		goto aL
	}
	bF = 0
aM:
	I = bF
	i = bE
	goto aC
aL:
	dL = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[26])))
	bF = dL
	goto aM
aD:
	if I != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4006(m, 16906719, i)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aK
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = i + 16
	bI = I
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto u
v:
	m.StepsLeft = b - 1
	Fn4006(m, 16819365, g)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		aK = H
		aL = aJ
		aM = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aH, aI, aJ, aK, aL, p, aM, aN, aO, aP, aQ, aR, q, B, Y int32
	var N, O, Z, aS, aT, aU, aV, aW, aX, aY, g, aZ, aa, a0, c, C int32
	var r, a1, ab, e, ac, w, D, a2, a3, x, a4, ad, a5, ae, a6, a7 int32
	var a8, P, af, a9, ag, ba, d, Q, s, bb, bc, ah, bd, ai, be, y int32
	var bf, aj, bg, ak, bh, bi, bj, bk, bl, E, bm, bn, F, bo, bp, bq int32
	var R, br, bs, bt, bu, bv, al, am, an, bw, bx, G, by, bz, z, bA int32
	var ao, ap, aq, bB, ar, bC, as, at, S, T, bD, H, au, av, aw, bE int32
	var ax, ay, I, az, h, aA, U, bF, bG, V, bH, f, bI, bJ, bK, aB int32
	var bL, aC, bM, i, A, bN, aD, bO, bP, bQ, bR, bS, J, bT, bU, K int32
	var bV, bW, bX, W, bY, bZ, b0, b1, b2, aE, aF, aG, b3, b4, L, b5 int32
	var b6, t, b7, X, b8, j, k, l, n, o, b9, ca, cb, cc, cd, ce int32
	var u, cf, cg, ch int32
	_, _, _, _ = bs, bu, bZ, b1
	v = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	q = l0
	B = l1
	Y = v
	N = v
	O = v
	Z = v
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	g = v
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	c = B
	C = Y
	r = Z
j:
	a1 = m.G1
	if C != 0 {
		goto k
	}
	ab = 1
l:
	if ab != 0 {
		goto m
	}
	ax = q
	ay = C
	I = N
	az = O
n:
	h = ax
	aA = ay
	U = az
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto p
	}
	V = aA
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	i = V
	A = U
s:
	bN = m.G1
	if A != 0 {
		goto t
	}
	aD = 1
u:
	if aD != 0 {
		goto v
	}
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	J = A
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	K = J
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 5) != 0 {
		goto B
	}
	W = K
C:
	bY = m.G1
	if bY == 0 {
		goto D
	}
	aF = W
E:
	aG = aF
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	L = aG
H:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 6) != 0 {
		goto I
	}
J:
	t = L
b:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
c:
	m.StepsLeft = b
	return
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aM
	B = aR
	Y = aN
	N = aO
	O = aP
	Z = aQ
	goto f
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = o
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	m.StepsLeft = b
	return
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	g = aY
	goto h
i:
	if q == 0 {
		goto c
	}
	if B == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+552))
	c = aa
	C = a0
	r = B*40 + q
	goto j
k:
	ab = a1
	goto l
m:
	e = q
	ac = C
	w = N
	D = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	x = ac
N:
	a4 = m.G1
	if x != 0 {
		goto O
	}
	ad = 1
P:
	if ad != 0 {
		goto Q
	}
R:
	a8 = m.G1
	if a8 == 0 {
		goto S
	}
	d = x
	Q = w
	s = D
T:
	bb = m.G1
	if bb == 0 {
		goto U
	}
	y = Q
V:
	bf = m.G1
	if y != 0 {
		goto W
	}
	aj = 1
X:
	if aj != 0 {
		goto Y
	}
Z:
	bj = m.G1
	if bj == 0 {
		goto aa
	}
	E = y
ab:
	bm = m.G1
	if bm == 0 {
		goto ac
	}
	F = E
ad:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 2) != 0 {
		goto ae
	}
	R = F
af:
	br = m.G1
	if br == 0 {
		goto ag
	}
	am = R
ah:
	an = am
ai:
	bw = m.G1
	if bw == 0 {
		goto aj
	}
	G = an
ak:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto al
	}
am:
	z = G
d:
	bA = m.G1
	if bA == 0 {
		goto an
	}
ao:
	ao = d
	ap = z
	aq = s
ap:
	bB = m.G1
	if bB == 0 {
		goto aq
	}
	as = ao
ar:
	at = as
	S = ap
	T = aq
as:
	bD = m.G1
	if bD == 0 {
		goto at
	}
	av = e
	aw = at
au:
	bE = m.G1
	if bE == 0 {
		goto c
	}
	ax = av
	ay = aw
	I = S
	az = T
	goto n
M:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	x = base.B2i32(a3&144 == 0)
	goto N
O:
	ad = a4
	goto P
Q:
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(g == ae) != 0 {
		goto av
	}
aw:
	a7 = m.G1
	if a7 == 0 {
		ao = x
		ap = w
		aq = D
		goto ap
	}
	goto R
av:
	m.StepsLeft = b - 1
	Fn1782(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = e
		k = x
		l = w
		n = D
		o = 0
		goto a
	}
	goto aw
S:
	P = e + 24
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	a9 = base.B2i32(af == 0)
	if af == 0 {
		at = a9
		S = w
		T = P
		goto as
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+32)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+380))
	d = ag
	Q = base.B2i32(uint32(ba) <= uint32(ag))
	s = P
	goto T
U:
	if Q != 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bc) <= uint32(d) {
		goto ay
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bd)) {
		ai = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ai
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		z = ai
		goto d
	}
ax:
	be = *(*int32)(unsafe.Add(a, uint32(c)+552))
	y = base.B2i32(be == 0)
	goto V
ay:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	z = ah
	goto d
W:
	aj = bf
	goto X
Y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 1) != 0 {
		goto az
	}
aA:
	bi = m.G1
	if bi == 0 {
		z = y
		goto d
	}
	goto Z
az:
	m.StepsLeft = b - 1
	Fn1656(m, c, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bh = m.G1
	if bh == ak {
		j = e
		k = d
		l = y
		n = s
		o = ak
		goto a
	}
	goto aA
aa:
	bk = base.B2i32(d == 0)
	if d == 0 {
		z = bk
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	E = base.B2i32(bl == 0)
	goto ab
ac:
	if E != 0 {
		an = E
		goto ai
	}
	bn = *(*int32)(unsafe.Add(a, _consts[28]))
	F = bn
	goto ad
ae:
	m.StepsLeft = b - 1
	bp = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = e
		k = d
		l = F
		n = s
		o = 2
		goto a
	}
	R = bp
	goto af
ag:
	bs = 18697960
	bt = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bt - R
	bu = 18697996
	bv = *(*int32)(unsafe.Add(a, _consts[30]))
	al = bv - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = al
	am = al
	goto ah
aj:
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	G = bx
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = e
		k = d
		l = G
		n = s
		o = 3
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto ao
aq:
	ar = e + 16
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(bC)
	as = ar
	goto ar
at:
	H = e + 40
	au = base.B2i32(uint32(H) < uint32(r))
	if uint32(H) < uint32(r) {
		e = H
		ac = au
		w = S
		D = T
		goto L
	}
	av = H
	aw = au
	goto au
p:
	bG = *(*int32)(unsafe.Add(a, uint32(h+24)))
	V = base.B2i32(bG == 0)
	goto q
r:
	if V != 0 {
		t = U
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h+32)))
	bI = base.B2i32(f == 0)
	if f == 0 {
		t = bI
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bJ) <= uint32(f) {
		goto aB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bK) <= uint32(f) {
		goto aC
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(f) < uint32(bL)) {
		aC = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = aC
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = f
		t = aC
		goto b
	}
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+552))
	i = f
	A = base.B2i32(bM == 0)
	goto s
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = f
	t = aB
	goto b
t:
	aD = bN
	goto u
v:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 4) != 0 {
		goto aD
	}
aE:
	bQ = m.G1
	if bQ == 0 {
		t = A
		goto b
	}
	goto w
aD:
	m.StepsLeft = b - 1
	Fn1656(m, c, i)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		j = h
		k = i
		l = I
		n = A
		o = 4
		goto a
	}
	goto aE
x:
	bS = *(*int32)(unsafe.Add(a, _consts[27]))
	J = base.B2i32(bS == 0)
	goto y
z:
	if J != 0 {
		aG = J
		goto F
	}
	bU = *(*int32)(unsafe.Add(a, _consts[28]))
	K = bU
	goto A
B:
	m.StepsLeft = b - 1
	bW = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		j = h
		k = i
		l = I
		n = K
		o = 5
		goto a
	}
	W = bW
	goto C
D:
	bZ = 18697960
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = b0 - W
	b1 = 18697996
	b2 = *(*int32)(unsafe.Add(a, _consts[30]))
	aE = b2 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aE
	aF = aE
	goto E
G:
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
	L = b4
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = h
		k = i
		l = I
		n = L
		o = 6
		goto a
	}
	goto J
K:
	X = h + 40
	b8 = base.B2i32(uint32(X) < uint32(r))
	if uint32(X) < uint32(r) {
		h = X
		aA = b8
		U = t
		goto o
	}
	goto c
	goto c
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aJ, aK, aL, aM, aN, p, aO, aP, aQ, aR, aS, aT, aU, v, G int32
	var d, S, an, ao, ap, aV, aW, aX, aY, aZ, a0, a1, f, a2, a3, T int32
	var H, I, J, a4, aq, U, a5, a6, w, a7, q, V, W, X, Y, Z int32
	var aa, ab, ac, ad, B, K, x, y, z, a8, r, s, t, a9, ar, ae int32
	var af, ag, ba, ah, ai, g, e, bb, bc, as, bd, L, be, bf, N, at int32
	var aj, ak, bg, bh, bi, c, au, bj, O, bk, bl, av, aw, bm, ax, ay int32
	var az, bn, aA, aB, aC, P, bo, bp, bq, Q, br, aD, h, i, bs, bt int32
	var bu, C, bv, aE, aF, D, al, bw, am, E, F, bx, aG, by, bz, bA int32
	var R, bB, bC, aH, bD, bE, bF, aI, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, u, bN, bO, bP int32
	_ = bE
	A = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	v = l0
	G = l1
	d = l2
	S = A
	an = A
	ao = A
	ap = A
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	f = A
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	H = an
	I = ao
	J = ap
m:
	a4 = m.G1
	aq = 0
	if base.B2i32(a4 == aq)|base.B2i32(f == aq) != 0 {
		goto n
	}
	w = S
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	ah = d
	ai = w
	g = H
	e = I
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	L = ah
s:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto t
	}
	N = base.B2i32(L != 100)
u:
	if N != 0 {
		goto v
	}
	at = 1
w:
	if at == 0 {
		D = L
		al = N
		goto e
	}
	aj = L
	ak = N
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	c = aj
z:
	au = 0
	bj = m.G1
	if bj != 0 {
		goto A
	}
	O = base.B2i32(g&base.B2i32(c != au) == au)
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	P = O
D:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	Q = c
F:
	br = m.G1
	if Q != 0 {
		goto G
	}
	aD = 1
H:
	if aD == 0 {
		D = Q
		al = P
		goto e
	}
	h = Q
	i = P
b:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	C = h
J:
	bv = m.G1
	if bv == 0 {
		goto K
	}
	aF = i
L:
	D = C
	al = aF
e:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	E = D
	F = al
N:
	bx = m.G1
	if E != 0 {
		goto O
	}
	aG = 1
P:
	if aG != 0 {
		goto Q
	}
	aH = E
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	aI = F
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = aO
	G = aU
	d = aP
	S = aR
	an = aQ
	ao = aS
	ap = aT
	goto i
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 28
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	f = a1
	goto k
l:
	a3 = m.G0
	T = a3 - 16
	m.G0 = T
	H = 0
	I = T + 12
	J = T
	goto m
n:
	U = 0
	m.StepsLeft = b - 1
	a5 = Fn1706(m, v, d, -1, 128, U, I, U)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = d
		k = S
		l = H
		n = I
		o = U
		goto a
	}
	w = a5
	goto o
p:
	if w != 0 {
		aI = w
		goto U
	}
	if d == 0 {
		ae = d
		af = w
		ag = H
		goto f
	}
	q = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if V == q {
		goto W
	}
	W = base.B2i32(V&223 == 83)
	if W == 0 {
		goto X
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if X == 0 {
		goto Y
	}
	Y = base.B2i32(X&223 == 69)
	if Y == 0 {
		goto Z
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if Z == 0 {
		goto aa
	}
	aa = base.B2i32(Z&223 == 76)
	if aa == 0 {
		goto ab
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ab == 0 {
		goto ac
	}
	ac = base.B2i32(ab&223 == 69)
	if ac == 0 {
		goto ad
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad == 0 {
		goto ae
	}
	B = base.B2i32(ad&223 == 67)
	if B == 0 {
		goto af
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K == 0 {
		goto ag
	}
	if K&223 == 84 {
		ae = K
		af = B
		ag = 1
		goto f
	}
	x = B
	y = K + 17924256
	z = 16916892
d:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	r = z
	s = x
	t = a8
c:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[32]))))
	ae = ar
	af = s
	ag = base.B2i32(t == ar)
f:
	ba = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ah = ae
	ai = af
	g = ag
	e = ba
	goto q
W:
	r = 16916887
	s = w
	t = q
	goto c
X:
	x = W
	y = V + 17924256
	z = 16916887
	goto d
Y:
	r = 16916888
	s = W
	t = q
	goto c
Z:
	x = Y
	y = X + 17924256
	z = 16916888
	goto d
aa:
	r = 16916889
	s = Y
	t = q
	goto c
ab:
	x = aa
	y = Z + 17924256
	z = 16916889
	goto d
ac:
	r = 16916890
	s = aa
	t = q
	goto c
ad:
	x = ac
	y = ab + 17924256
	z = 16916890
	goto d
ae:
	r = 16916891
	s = ac
	t = q
	goto c
af:
	x = B
	y = ad + 17924256
	z = 16916891
	goto d
ag:
	r = 16916892
	s = B
	t = q
	goto c
r:
	m.StepsLeft = b - 1
	bc = Fn1707(m, e)
	a = m.M
	b = m.StepsLeft
	as = 1
	bd = m.G1
	if bd == as {
		j = ah
		k = ai
		l = g
		n = e
		o = as
		goto a
	}
	L = bc
	goto s
t:
	N = ai
	goto u
v:
	at = be
	goto w
y:
	m.StepsLeft = b - 1
	bh = Fn1727(m, e, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = aj
		k = ak
		l = g
		n = e
		o = 2
		goto a
	}
	c = bh
	goto z
A:
	O = ak
	goto B
C:
	if O != 0 {
		h = c
		i = O
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	av = bl - 67
	switch av {
	case 0:
		goto ah
	default:
		h = c
		i = av
		goto b
	case 6:
		goto ai
	}
g:
	P = aC
	goto D
ai:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bn = base.B2i32(az != 78)
	if az != 78 {
		h = c
		i = bn
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = base.B2i32(aA != 83)
	if aA != 83 {
		h = c
		i = aB
		goto b
	}
	aC = aB
	goto g
ah:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bm = base.B2i32(aw != 82)
	if aw != 82 {
		h = c
		i = bm
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ay = base.B2i32(ax == 69)
	if ax == 69 {
		aC = ay
		goto g
	}
	h = c
	i = ay
	goto b
E:
	m.StepsLeft = b - 1
	bp = Fn2109(m, v, G, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = c
		k = P
		l = g
		n = e
		o = 3
		goto a
	}
	Q = bp
	goto F
G:
	aD = br
	goto H
I:
	m.StepsLeft = b - 1
	bt = Fn1707(m, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		j = h
		k = i
		l = g
		n = e
		o = 4
		goto a
	}
	C = bt
	goto J
K:
	aE = base.B2i32(C == 100)
	if C == 100 {
		aj = C
		ak = aE
		goto x
	}
	aF = aE
	goto L
M:
	if D != 101 {
		goto aj
	}
	am = 0
ak:
	E = base.B2i32(am == 0)
	F = am
	goto N
aj:
	am = D
	goto ak
O:
	aG = bx
	goto P
Q:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 5) != 0 {
		goto al
	}
	R = E
am:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
ao:
	aH = R
	goto R
al:
	m.StepsLeft = b - 1
	bz = Fn1728(m, v)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		j = E
		k = F
		l = g
		n = e
		o = 5
		goto a
	}
	R = bz
	goto am
an:
	m.StepsLeft = b - 1
	Fn2100(m, G, v, R)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = R
		k = F
		l = g
		n = e
		o = 6
		goto a
	}
	goto ao
S:
	m.StepsLeft = b - 1
	bE = Fn1713(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = aH
		k = F
		l = g
		n = e
		o = 7
		goto a
	}
	goto T
V:
	m.G0 = J + 16
	m.StepsLeft = b
	return aI
}
func Fn2216(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, aO, c, U, V, W int32
	var X, aP, aQ, aR, aS, aT, aU, aV, f, l, Y, Z, aa, aW, aX, ab int32
	var q, r, s, e, aY, ac, N, aZ, ad, a0, a1, ae, t, u, a2, af int32
	var a3, ag, a4, a5, ah, v, w, a6, ai, a7, a8, a9, aj, x, y, ba int32
	var ak, bb, bc, bd, al, d, z, be, A, bf, bg, bh, am, bi, an, ao int32
	var ap, B, bj, bk, bl, O, bm, bn, C, bo, bp, D, bq, br, bs, P int32
	var bt, bu, bv, bw, bx, aq, ar, as, by, bz, E, bA, bB, Q, bC, at int32
	var au, F, j, bD, bE, bF, av, bG, aw, ax, ay, G, bH, bI, bJ, R int32
	var n, bK, bL, H, bM, bN, I, bO, bP, bQ, S, bR, bS, az, bT, bU int32
	var aA, aB, aC, aD, T, bV, bW, J, bX, bY, K, L, bZ, aE, g, h int32
	var i, b0, b1, b2, b3, b4, b5, o, b6, b7, b8 int32
	_, _, _, _ = bu, bw, bS, bT
	p = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = l0
	U = l1
	V = p
	W = p
	X = p
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	f = p
i:
	l = U
	Y = V
	Z = W
	aa = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto k
	}
	q = l
	r = Y
	s = Z
	e = aa
l:
	aY = m.G1
	if s != 0 {
		goto m
	}
	ac = 1
n:
	N = 0
	aZ = m.G1
	if base.B2i32(aZ == N)|base.B2i32(f == N) != 0 {
		goto o
	}
	ad = N
p:
	if ad != 0 {
		goto q
	}
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	t = r
	u = s
t:
	a2 = m.G1
	if u != 0 {
		goto u
	}
	af = 1
v:
	if af != 0 {
		goto w
	}
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	v = t
	w = u
z:
	a6 = m.G1
	if w != 0 {
		goto A
	}
	ai = 1
B:
	if ai != 0 {
		goto C
	}
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	x = v
	y = w
F:
	ba = m.G1
	if y != 0 {
		goto G
	}
	ak = 1
H:
	if ak != 0 {
		goto I
	}
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	d = x
	z = y
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	A = z
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	B = A
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	bl = m.G1
	if bl == 0 {
		F = d
		j = B
		goto b
	}
	O = B
d:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	C = O
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	D = C
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	P = D
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	ar = P
Z:
	as = ar
aa:
	by = m.G1
	if by == 0 {
		goto ab
	}
	E = as
ac:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
ae:
	Q = E
af:
	bC = m.G1
	if bC == 0 {
		goto ag
	}
	au = d
ah:
	F = au
	j = Q
b:
	bD = m.G1
	if bD == 0 {
		goto ai
	}
	G = F
aj:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	bJ = m.G1
	if bJ == 0 {
		K = G
		L = j
		goto c
	}
	R = G
	n = j
e:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	H = R
an:
	bM = m.G1
	if bM == 0 {
		goto ao
	}
	I = H
ap:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
	S = I
ar:
	bR = m.G1
	if bR == 0 {
		goto as
	}
	aB = S
	aC = n
at:
	aD = aB
	T = aC
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
	J = aD
aw:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
ay:
	K = J
	L = T
c:
	bZ = m.G1
	if q != 0 {
		goto az
	}
	aE = 1
aA:
	if aE == 0 {
		l = q
		Y = K
		Z = L
		aa = e
		goto j
	}
	m.StepsLeft = b
	return
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aK
	U = aO
	V = aL
	W = aM
	X = aN
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = i
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto i
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	q = aX
	r = ab
	s = base.B2i32(ab == 0)
	e = l
	goto l
m:
	ac = aY
	goto n
o:
	ad = ac
	goto p
q:
	m.StepsLeft = b - 1
	Fn1857(m, c, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = r
		h = s
		i = 0
		goto a
	}
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = ae
	u = base.B2i32(ae == 0)
	goto t
u:
	af = a2
	goto v
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
aC:
	goto x
aB:
	m.StepsLeft = b - 1
	Fn1657(m, c, t)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a4 = m.G1
	if a4 == ag {
		g = t
		h = u
		i = ag
		goto a
	}
	goto aC
y:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = ah
	w = base.B2i32(ah == 0)
	goto z
A:
	ai = a6
	goto B
C:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 2) != 0 {
		goto aD
	}
aE:
	goto D
aD:
	m.StepsLeft = b - 1
	Fn1857(m, c, v)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = v
		h = w
		i = 2
		goto a
	}
	goto aE
E:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = aj
	y = base.B2i32(aj == 0)
	goto F
G:
	ak = ba
	goto H
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
aG:
	goto J
aF:
	m.StepsLeft = b - 1
	Fn1657(m, c, x)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = x
		h = y
		i = 3
		goto a
	}
	goto aG
K:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = al
	z = base.B2i32(al == 0)
	goto L
M:
	if z != 0 {
		Q = z
		goto af
	}
	A = base.B2i32(c == 0)
	goto N
O:
	if A != 0 {
		O = A
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bg) <= uint32(d) {
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bh) <= uint32(d) {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bi)) {
		an = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = an
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		F = d
		j = an
		goto b
	}
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ap = base.B2i32(ao == 0)
	if ao == 0 {
		O = ap
		goto d
	}
	B = ap
	goto P
aI:
	am = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	F = d
	j = am
	goto b
Q:
	m.StepsLeft = b - 1
	Fn1656(m, c, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = d
		h = B
		i = 4
		goto a
	}
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, _consts[27]))
	C = base.B2i32(bn == 0)
	goto T
U:
	if C != 0 {
		as = C
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, _consts[28]))
	D = bp
	goto V
W:
	m.StepsLeft = b - 1
	br = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		g = d
		h = D
		i = 5
		goto a
	}
	P = br
	goto X
Y:
	bu = 18697960
	bv = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bv - P
	bw = 18697996
	bx = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aq
	ar = aq
	goto Z
ab:
	bz = *(*int32)(unsafe.Add(a, _consts[31]))
	E = bz
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = d
		h = E
		i = 6
		goto a
	}
	goto ae
ag:
	at = base.B2i32(c == 0)
	if c == 0 {
		R = at
		n = Q
		goto e
	}
	au = at
	goto ah
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bE) <= uint32(e) {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bF) <= uint32(e) {
		goto aK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bG)) {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aw
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		K = aw
		L = j
		goto c
	}
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ay = base.B2i32(ax == 0)
	if ax == 0 {
		R = ay
		n = j
		goto e
	}
	G = ay
	goto aj
aK:
	av = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	K = av
	L = j
	goto c
ak:
	m.StepsLeft = b - 1
	Fn1656(m, c, e)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = G
		h = j
		i = 7
		goto a
	}
	goto al
am:
	bL = *(*int32)(unsafe.Add(a, _consts[27]))
	H = base.B2i32(bL == 0)
	goto an
ao:
	if H != 0 {
		aD = H
		T = n
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	I = bN
	goto ap
aq:
	m.StepsLeft = b - 1
	bP = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = I
		h = n
		i = 8
		goto a
	}
	S = bP
	goto ar
as:
	bS = 18697960
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = az - S
	bT = 18697996
	bU = *(*int32)(unsafe.Add(a, _consts[30]))
	aA = bU - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aA
	aB = aA
	aC = az
	goto at
av:
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	J = bW
	goto aw
ax:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = J
		h = T
		i = 9
		goto a
	}
	goto ay
az:
	aE = bZ
	goto aA
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, an, ao, ap, aq, ar, n, as, at, au, av, aw, ax, ay, az, f int32
	var d, x, t, y, z, U, r, aA, aB, aC, aD, aE, aF, aG, g, aH int32
	var aI, A, V, aJ, W, aK, aL, N, aM, X, aN, aO, B, aP, aQ, C int32
	var aR, aS, Y, aT, u, aU, aV, aW, v, aX, aY, aZ, o, a0, a1, D int32
	var a2, a3, a4, O, a5, a6, a7, P, a8, a9, ba, Q, bb, R, Z, S int32
	var bc, bd, E, be, bf, bg, aa, ab, F, ac, bh, ad, e, T, s, bi int32
	var bj, p, ae, bk, bl, bm, bn, G, af, bo, bp, bq, br, H, ag, bs int32
	var bt, bu, bv, I, ah, bw, bx, by, bz, J, ai, bA, bB, bC, K, c int32
	var bD, h, i, j, k, l, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int32
	var aj, ak, al, am, w int64
	_, _ = a6, a9
	L = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	f = l0
	d = l1
	x = l2
	t = l3
	y = l4
	z = l5
	U = L
	r = L
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = L
h:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto i
	}
	A = base.B2i32(f == 0)
j:
	if A != 0 {
		goto k
	}
	V = 1
l:
	if V != 0 {
		goto m
	}
	X = A
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	B = X
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	C = B
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	u = C
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	v = r
v:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	o = u
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	D = f
z:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	O = D
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	R = O
	Z = o
	S = v
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	E = Z
F:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	aa = E
H:
	ab = R
	F = aa
	ac = S
I:
	bh = m.G1
	if F != 0 {
		goto J
	}
	ad = 1
K:
	if ad == 0 {
		K = d
		c = F
		goto b
	}
	e = ab
	T = F
	s = ac
d:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto L
	}
	p = base.B2i32(d == 0)
M:
	if p != 0 {
		goto N
	}
	ae = 1
O:
	if ae != 0 {
		goto P
	}
Q:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto R
	}
	G = base.B2i32(x == 0)
S:
	if G != 0 {
		goto T
	}
	af = 1
U:
	if af != 0 {
		goto V
	}
W:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto X
	}
	H = base.B2i32(t == 0)
Y:
	if H != 0 {
		goto Z
	}
	ag = 1
aa:
	if ag != 0 {
		goto ab
	}
ac:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto ad
	}
	I = base.B2i32(y == 0)
ae:
	if I != 0 {
		goto af
	}
	ah = 1
ag:
	if ah != 0 {
		goto ah
	}
ai:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto aj
	}
	J = base.B2i32(z == 0)
ak:
	if J != 0 {
		goto al
	}
	ai = 1
am:
	if ai != 0 {
		goto an
	}
ao:
	bC = m.G1
	if bC == 0 {
		goto ap
	}
	K = J
	c = p
b:
	bD = m.G1
	if bD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+28))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = as
	d = az
	x = at
	t = au
	y = av
	z = aw
	U = ax
	r = ay
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = l
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 32
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto h
i:
	A = U
	goto j
k:
	V = aH
	goto l
m:
	aJ = m.G1
	W = 0
	if base.B2i32(aJ == W)|base.B2i32(g == W) != 0 {
		goto ar
	}
	N = A
as:
	aM = m.G1
	if aM == 0 {
		ab = f
		F = N
		ac = r
		goto I
	}
	X = N
	goto n
ar:
	m.StepsLeft = b - 1
	aK = Fn1677(m, f, 48)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		h = f
		i = d
		j = A
		k = r
		l = 0
		goto a
	}
	N = aK
	goto as
o:
	aO = *(*int32)(unsafe.Add(a, _consts[27]))
	B = base.B2i32(aO == 0)
	goto p
q:
	if B != 0 {
		R = f
		Z = B
		S = r
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[33]))
	C = aQ
	goto r
s:
	m.StepsLeft = b - 1
	aS = m.T0[C].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aT = m.G1
	if aT == Y {
		h = f
		i = d
		j = C
		k = r
		l = Y
		goto a
	}
	u = aS
	goto t
u:
	aV = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(aV) <= 47 {
		goto at
	}
au:
	aj = *(*int64)(unsafe.Add(a, _consts[35]))
	if aj <= 0 {
		goto c
	}
	ak = base.I64_extend_i32_s(u)
	al = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if aj-ak <= al {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
c:
	aW = *(*int32)(unsafe.Add(a, _consts[37]))
	v = aW
	goto v
at:
	*(*int32)(unsafe.Add(a, _consts[34])) = 48
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[36])) = 1
	am = *(*int64)(unsafe.Add(a, _consts[38]))
	if am == 0 {
		goto c
	}
	if al < am-ak {
		goto c
	}
	e = f
	T = u
	s = r
	goto d
w:
	m.StepsLeft = b - 1
	aY = m.T0[v].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = f
		i = d
		j = u
		k = v
		l = 2
		goto a
	}
	o = aY
	goto x
y:
	if o == 0 {
		e = f
		T = o
		s = v
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[28]))
	D = a1
	goto z
A:
	m.StepsLeft = b - 1
	a3 = m.T0[D].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = D
		i = d
		j = o
		k = v
		l = 3
		goto a
	}
	O = a3
	goto B
C:
	a6 = 18697960
	a7 = *(*int32)(unsafe.Add(a, _consts[29]))
	P = a7 + O
	*(*int32)(unsafe.Add(a, _consts[29])) = P
	a8 = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(a8) < uint32(P) {
		goto aw
	}
ax:
	a9 = 18697996
	ba = *(*int32)(unsafe.Add(a, _consts[30]))
	Q = ba + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = Q
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(Q) <= uint32(bb) {
		K = d
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = Q
	K = d
	c = o
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[39])) = P
	goto ax
E:
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	E = bd
	goto F
G:
	m.StepsLeft = b - 1
	bf = m.T0[E].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = R
		i = d
		j = E
		k = S
		l = 4
		goto a
	}
	aa = bf
	goto H
J:
	ad = bh
	goto K
L:
	p = T
	goto M
N:
	ae = bi
	goto O
P:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 5) != 0 {
		goto ay
	}
az:
	goto Q
ay:
	m.StepsLeft = b - 1
	Fn1857(m, e, d)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = e
		i = d
		j = p
		k = s
		l = 5
		goto a
	}
	goto az
R:
	G = d
	goto S
T:
	af = bm
	goto U
V:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 6) != 0 {
		goto aA
	}
aB:
	goto W
aA:
	m.StepsLeft = b - 1
	Fn1657(m, e, x)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = e
		i = G
		j = p
		k = s
		l = 6
		goto a
	}
	goto aB
X:
	H = G
	goto Y
Z:
	ag = bq
	goto aa
ab:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
aD:
	goto ac
aC:
	m.StepsLeft = b - 1
	Fn1857(m, e, t)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = e
		i = H
		j = p
		k = s
		l = 7
		goto a
	}
	goto aD
ad:
	I = H
	goto ae
af:
	ah = bu
	goto ag
ah:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
aF:
	goto ai
aE:
	m.StepsLeft = b - 1
	Fn1657(m, e, y)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = e
		i = I
		j = p
		k = s
		l = 8
		goto a
	}
	goto aF
aj:
	J = I
	goto ak
al:
	ai = by
	goto am
an:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 9) != 0 {
		goto aG
	}
aH:
	goto ao
aG:
	m.StepsLeft = b - 1
	Fn2216(m, e, z)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		h = e
		i = J
		j = p
		k = s
		l = 9
		goto a
	}
	goto aH
ap:
	m.StepsLeft = b
	return 0
aq:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(t != 0))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b
	return c
}
func Fn2393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	Fn2283(m, e, x, h, f, r)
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
	Fn2451(m, e, h, L, N, O)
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
	b5 = Fn1851(m, i, r, p, q, h)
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
	Fn2391(m, e, n)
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
func Fn2403(m *base.Module, l0 int32, l1 int32) int32 {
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
	aF = 18698356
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
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[32]))))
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
	bM = Fn2433(m, o, d, v, N, aR)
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
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cD, cE, cF, cG, cH, c, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, V, bJ, aT, bK, aU, ax, ay, bL, aV, az int32
	var aA, aW, aB, aC, aX, cX, cY, cZ, c0, c1, c2, c3, A, c4, c5, bM int32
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
	aA = e
	aW = e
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
		Q = p
		R = l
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
	ct = 16814120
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
	Q = p
	R = l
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
	aA = cS
	aW = cR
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
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ar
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
	da = Fn1670(m, u, bS)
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
		ar = aA
		as = aW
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
	bW = 17012653
aj:
	w = bW
	aF = base.B2i32(bV <= 0)
	a1 = 16817155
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
		Q = aA
		R = l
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
	a8 = 16901117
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
		Q = p
		R = l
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
		Q = p
		R = l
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
	Fn1777(m, i)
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
		ar = p
		as = l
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
	Fn1755(m, l)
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
		ar = p
		as = l
		at = r
		au = h
		av = n
		aw = 2
		goto a
	}
	goto K
N:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[32]))))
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
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[41]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(w+B))))
	bs = base.B2i32(ad != br)
	if bs == 0 {
		goto aq
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[32]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[32]))))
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
	Fn1666(m, bG, bF, aS)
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
	eg = Fn1722(m, bI, bH, -1, cB, -1)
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
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bU, bV, bW, bX, bY, y, bZ, b0, b1, b2, b3, b4, n, ak, e int32
	var aI, aJ, al, b5, b6, b7, b8, b9, ca, cb, j, cc, cd, aK, Y, c int32
	var am, ce, aL, aM, k, x, Z, cf, aN, D, aO, cg, aP, aQ, ch, aR int32
	var L, ci, cj, ck, cl, aa, ab, aS, cm, ac, an, ao, ap, cn, aT, aU int32
	var co, cp, aV, cq, E, N, O, P, cr, cs, ad, ct, aq, cu, cv, aW int32
	var cw, aX, aY, aZ, a0, cx, a1, f, a2, g, a3, cy, a4, cz, cA, Q int32
	var o, cB, cC, cD, cE, ae, cF, af, a5, cG, cH, ag, cI, cJ, ah, cK int32
	var cL, cM, d, cN, l, cO, cP, cQ, a6, a7, cR, a8, cS, cT, cU, cV int32
	var cW, a9, cX, cY, F, ar, cZ, c0, c1, c2, c3, c4, c5, as, c6, c7 int32
	var ba, c8, R, bb, bc, c9, bd, da, db, dc, dd, de, at, df, be, dg int32
	var h, au, dh, di, dj, dk, bf, dl, bg, av, dm, bh, dn, do, bi, bj int32
	var S, dp, bk, bl, bm, bn, dq, dr, ds, dt, du, dv, bo, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, bp, dL, dM, dN int32
	var dO, dP, bq, dQ, dR, G, aw, dS, dT, dU, dV, dW, dX, dY, ax, dZ int32
	var d0, br, d1, T, bs, bt, d2, bu, d3, d4, d5, d6, d7, ay, d8, bv int32
	var d9, i, az, ea, eb, ec, ed, bw, ee, bx, aA, ef, by, eg, eh, bz int32
	var bA, U, ei, bB, bC, bD, bE, ej, ek, el, em, en, eo, bF, ep, eq int32
	var er, es, z, A, et, eu, bG, ev, V, bH, bI, ew, bJ, ex, ey, ez int32
	var eA, eB, bK, eC, H, eD, eE, eF, eG, eH, eI, eJ, bL, eK, eL, eM int32
	var bM, bN, aB, eN, bO, eO, eP, eQ, eR, eS, eT, eU, eV, eW, bP, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, p, q, r, s, t, u, e5, e6, e7 int32
	var e8, e9, fa, B, fb, fc, fd int32
	var fe, I, ff, fg, J, aC, W, aD, aE, C, bQ, K, ai, bR, bS, aF int64
	var aj, aG, v, fh, aH, w int64
	var bT float64
	_ = cl
	X = 0
	bU = m.G1
	if bU == 2 {
		goto m
	}
	n = l0
	ak = l1
	e = l2
	aI = X
	aJ = X
	al = X
	I = 0
n:
	b5 = m.G1
	if b5 == 2 {
		goto o
	}
	j = X
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	Y = ak
	c = aI
	am = aJ
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	k = Y
	x = am
	Z = al
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	ac = n
	an = k
	ao = x
	ap = Z
	aC = I
v:
	cn = m.G1
	aT = 0
	if base.B2i32(cn == aT)|base.B2i32(j == aT) != 0 {
		goto w
	}
	aV = ac
x:
	cq = m.G1
	if cq == 0 {
		goto e
	}
	E = aV
	N = an
	O = ao
	P = ap
	W = aC
f:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	ad = E
z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	aW = ad
B:
	cw = m.G1
	if cw == 0 {
		goto e
	}
	aX = aW
	aY = N
	aZ = O
	a0 = P
	aD = W
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	a1 = base.I32_wrap_i64(aD)
E:
	f = aX
	a2 = aY
	g = a1
	a3 = a0
	aE = aD
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	Q = a2
	o = a3
H:
	cB = m.G1
	if cB == 0 {
		goto I
	}
J:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	ae = Q
L:
	cF = m.G1
	if cF == 0 {
		goto M
	}
	ag = ae
g:
	cI = m.G1
	if cI == 0 {
		goto N
	}
	ah = ag
	K = aE
O:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
	d = e
Q:
	cN = m.G1
	if cN != 0 {
		goto R
	}
	l = base.B2i32(d == 0)
S:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto T
	}
	if l != 0 {
		aG = K
		goto U
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	a6 = base.B2i32(cQ == 0)
V:
	if a6 != 0 {
		goto W
	}
	a7 = 1
X:
	if a7 != 0 {
		goto Y
	}
	bR = K
Z:
	dE = m.G1
	if dE == 0 {
		goto aa
	}
	aj = bR
ab:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	dJ = m.G1
	if dJ == 0 {
		z = l
		A = d
		v = aj
		goto b
	}
	aG = aj
U:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 7) != 0 {
		goto ae
	}
af:
	z = l
	A = d
	v = aG
b:
	et = m.G1
	eu = m.G1
	if eu != 0 {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+17)))
	V = bG
	bH = base.B2i32(ev&144 == 0)
ah:
	if bH != 0 {
		goto ai
	}
	bI = 1
aj:
	if bI != 0 {
		goto ak
	}
al:
	e2 = m.G1
	if e2 == 0 {
		goto am
	}
e:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 32
	bY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fe = *(*int64)(unsafe.Add(a, uint32(y)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bZ
	ak = b4
	e = b0
	aI = b1
	aJ = b2
	al = b3
	I = fe
	goto n
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = u
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = t
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 32
	m.StepsLeft = b
	return
o:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	j = cb
	goto p
q:
	cd = m.G0
	aK = cd + -64
	m.G0 = aK
	Y = base.B2i32(ak != 2)
	c = aK
	am = 1
	goto r
s:
	if Y != 0 {
		f = n
		a2 = Y
		g = am
		a3 = al
		aE = I
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+16)))
	k = aL
	x = aM
	Z = base.B2i32(aM&36 == 0)
	goto t
u:
	if Z == 0 {
		goto ap
	}
	aN = 0
	D = base.B2i32(x&8 == aN)
	if D == aN {
		goto aq
	}
	cg = base.B2i32(x&18 == 0)
	if x&18 == 0 {
		E = n
		N = k
		O = cg
		P = D
		W = I
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = base.B2i32(aP == 0)
	if aP == 0 {
		E = n
		N = k
		O = aQ
		P = D
		W = I
		goto f
	}
	ch = m.G0
	aR = 16
	L = ch - aR
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = b - 1
	cl = Fn1831(m, ci, L+8, cj, ck)
	a = m.M
	b = m.StepsLeft
	fg = *(*int64)(unsafe.Add(a, uint32(L)+8))
	m.G0 = L + aR
	aa = aQ
	ab = D
	J = fg
h:
	aS = base.B2i32(uint64(J-1) < 15)
	if uint64(J-1) < 15 {
		aX = n
		aY = aS
		aZ = aa
		a0 = ab
		aD = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 1
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = cm
	an = aS
	ao = aa
	ap = ab
	aC = J
	goto v
ap:
	ff = *(*int64)(unsafe.Add(a, uint32(k)))
	aa = x
	ab = Z
	J = ff
	goto h
aq:
	bT = *(*float64)(unsafe.Add(a, uint32(k)))
	aO = base.F64_gt(base.F64_abs(bT), float64(9.223372036854775e+18))
	if aO != 0 {
		E = n
		N = aO
		O = x
		P = D
		W = I
		goto f
	}
	aa = x
	ab = D
	J = base.I64_trunc_sat_f64_s(bT)
	goto h
w:
	aU = 1
	m.StepsLeft = b - 1
	co = Fn1722(m, ac, 16946431, -1, aU, -1)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aU {
		p = ac
		q = an
		r = e
		s = ao
		t = ap
		w = aC
		u = 0
		goto a
	}
	aV = co
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 1
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = cs
	goto z
A:
	aq = 1
	m.StepsLeft = b - 1
	cu = Fn1722(m, ad, 16946431, -1, aq, -1)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == aq {
		p = ad
		q = N
		r = e
		s = O
		t = P
		w = W
		u = aq
		goto a
	}
	aW = cu
	goto B
D:
	a1 = aZ
	goto E
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+16)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz&63)+uint32(_consts[42]))))
	Q = a4
	o = cA - 4
	goto H
I:
	switch o {
	case 0:
	case 1:
		goto e
	default:
		ag = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	goto J
K:
	m.StepsLeft = b - 1
	cD = Fn2175(m, Q, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		p = f
		q = Q
		r = e
		s = g
		t = o
		w = aE
		u = 2
		goto a
	}
	ae = cD
	goto L
M:
	af = base.B2i32(ae == 0)
	if ae == 0 {
		ag = af
		goto g
	}
	if g&4 != 0 {
		goto ar
	}
	if g&8 == 0 {
		goto as
	}
	a5 = 0
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	cH = Fn2188(m, c, a5, cG, 1)
	a = m.M
	b = m.StepsLeft
	z = af
	A = e
	v = base.I64_extend_i32_u(base.B2i32(cH == a5))
	goto b
ar:
	z = af
	A = e
	v = 1
	goto b
as:
	z = af
	A = e
	v = 0
	goto b
N:
	bQ = 0
	if g&3 == 0 {
		z = ag
		A = e
		v = bQ
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = cJ
	K = bQ
	goto O
P:
	m.StepsLeft = b - 1
	cL = Fn2722(m, f, ah, 6)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = f
		q = ah
		r = e
		s = g
		t = o
		w = K
		u = 3
		goto a
	}
	d = cL
	goto Q
R:
	l = ah
	goto S
T:
	a6 = l
	goto V
W:
	a7 = cO
	goto X
Y:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(j == 4) != 0 {
		goto at
	}
au:
	dA = m.G1
	if dA != 0 {
		goto av
	}
	ai = 0
aw:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(j == 5) != 0 {
		goto ax
	}
ay:
	dD = m.G1
	if dD == 0 {
		z = l
		A = d
		v = ai
		goto b
	}
	bR = ai
	goto Z
at:
	a8 = 0
	cS = m.G1
	if cS == 2 {
		goto az
	}
	F = f
	ar = a8
aA:
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	as = a8
aC:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto aD
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+17)))
	R = ba
	bb = base.B2i32(c8&144 == 0)
aE:
	if bb != 0 {
		goto aF
	}
	bc = 1
aG:
	if bc != 0 {
		goto aH
	}
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
aK:
	at = R
aL:
	df = m.G1
	if df == 0 {
		goto aM
	}
	h = F
	au = at
aN:
	dh = m.G1
	if dh == 0 {
		goto aO
	}
	av = au
aP:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(as == 1) != 0 {
		goto aQ
	}
aR:
	do = m.G1
	if do == 0 {
		goto aS
	}
c:
	dz = m.G1
	if dz == 1 {
		p = f
		q = l
		r = d
		s = g
		t = o
		w = K
		u = 4
		goto a
	}
	goto au
az:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(a9)))
	cY = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	F = cX
	ar = cY
	goto aA
i:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bn
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	goto c
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	as = c5
	goto aC
aD:
	R = ar
	bb = ar
	goto aE
aF:
	bc = c6
	goto aG
aH:
	c9 = m.G1
	bd = 0
	if base.B2i32(c9 == bd)|base.B2i32(as == bd) != 0 {
		goto aT
	}
aU:
	db = m.G1
	if db == 0 {
		goto aV
	}
	goto aI
aT:
	m.StepsLeft = b - 1
	Fn1723(m, R)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bl = F
		bm = R
		bn = 0
		goto i
	}
	goto aU
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	at = dc
	goto aL
aJ:
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(de)
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 7
	be = *(*int32)(unsafe.Add(a, uint32(at)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(be)+83)))
	h = be
	au = dg
	goto aN
aO:
	if au != 0 {
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if di != 0 {
		goto c
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < dk {
		goto aW
	}
aX:
	bf = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(bf)
	dl = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = dl + 1
	bg = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if bg == bf {
		goto c
	}
	av = bg
	goto aP
aW:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto aX
aQ:
	m.StepsLeft = b - 1
	Fn1718(m, av, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dn = m.G1
	if dn == bh {
		bl = h
		bm = av
		bn = bh
		goto i
	}
	goto aR
aS:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 7
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+164))
	if bj == 0 {
		goto c
	}
	S = bj
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	dp = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = dp + 1
	bk = *(*int32)(unsafe.Add(a, uint32(S)+164))
	if bk != 0 {
		S = bk
		goto aY
	}
	goto c
av:
	ai = K
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2215(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		p = f
		q = l
		r = d
		s = g
		t = o
		w = ai
		u = 5
		goto a
	}
	goto ay
aa:
	bS = 0
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	if dF != 0 {
		aF = bS
		goto j
	}
	if g&2 == 0 {
		goto aZ
	}
a0:
	aF = 1
j:
	aj = aF
	goto ab
aZ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	if dG != 0 {
		aF = bS
		goto j
	}
	goto a0
ac:
	m.StepsLeft = b - 1
	Fn2215(m, d)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		p = f
		q = l
		r = d
		s = g
		t = o
		w = aj
		u = 6
		goto a
	}
	goto ad
ae:
	bp = 0
	dL = m.G1
	if dL == 2 {
		goto a1
	}
	G = f
	aw = bp
a2:
	dS = m.G1
	if dS == 2 {
		goto a3
	}
	ax = bp
a4:
	dZ = m.G1
	d0 = m.G1
	if d0 != 0 {
		goto a5
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	T = br
	bs = base.B2i32(d1&144 == 0)
a6:
	if bs != 0 {
		goto a7
	}
	bt = 1
a8:
	if bt != 0 {
		goto a9
	}
ba:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
bc:
	ay = T
bd:
	d8 = m.G1
	if d8 == 0 {
		goto be
	}
	i = G
	az = ay
bf:
	ea = m.G1
	if ea == 0 {
		goto bg
	}
	aA = az
bh:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(ax == 1) != 0 {
		goto bi
	}
bj:
	eh = m.G1
	if eh == 0 {
		goto bk
	}
d:
	es = m.G1
	if es == 1 {
		p = f
		q = l
		r = d
		s = g
		t = o
		w = aG
		u = 7
		goto a
	}
	goto af
a1:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	dR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	G = dQ
	aw = dR
	goto a2
k:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bE
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bC
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	goto d
a3:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ax = dY
	goto a4
a5:
	T = aw
	bs = aw
	goto a6
a7:
	bt = dZ
	goto a8
a9:
	d2 = m.G1
	bu = 0
	if base.B2i32(d2 == bu)|base.B2i32(ax == bu) != 0 {
		goto bl
	}
bm:
	d4 = m.G1
	if d4 == 0 {
		goto bn
	}
	goto ba
bl:
	m.StepsLeft = b - 1
	Fn1723(m, T)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bC = G
		bD = T
		bE = 0
		goto k
	}
	goto bm
bn:
	d5 = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = d5
	goto bd
bb:
	d7 = 1
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(d7)
	goto bc
be:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+83)))
	i = bv
	az = d9
	goto bf
bg:
	if az != 0 {
		goto d
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if eb != 0 {
		goto d
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < ed {
		goto bo
	}
bp:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(bw)
	ee = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = ee + 1
	bx = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bx == bw {
		goto d
	}
	aA = bx
	goto bh
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bp
bi:
	m.StepsLeft = b - 1
	Fn1718(m, aA, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	eg = m.G1
	if eg == by {
		bC = i
		bD = aA
		bE = by
		goto k
	}
	goto bj
bk:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 7
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+164))
	if bA == 0 {
		goto d
	}
	U = bA
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 7
	ei = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = ei + 1
	bB = *(*int32)(unsafe.Add(a, uint32(U)+164))
	if bB != 0 {
		U = bB
		goto bq
	}
	goto d
ag:
	V = A
	bH = f
	goto ah
ai:
	bI = et
	goto aj
ak:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 8) != 0 {
		goto br
	}
bs:
	e1 = m.G1
	if e1 == 0 {
		goto e
	}
	goto al
br:
	bJ = 0
	ex = m.G1
	if ex == 2 {
		goto bt
	}
	H = V
	aH = v
bu:
	eD = m.G1
	if eD == 2 {
		goto bv
	}
	bL = bJ
bw:
	eK = m.G1
	eL = m.G1
	if eL != 0 {
		goto bx
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	bM = base.B2i32(eM&144 == 0)
by:
	if bM != 0 {
		goto bz
	}
	bN = 1
bA:
	aB = 0
	eN = m.G1
	if base.B2i32(eN == aB)|base.B2i32(bL == aB) != 0 {
		goto bB
	}
	bO = aB
bC:
	if bO != 0 {
		goto bD
	}
bE:
	eP = m.G1
	if eP == 0 {
		goto bF
	}
l:
	e0 = m.G1
	if e0 == 1 {
		p = f
		q = z
		r = V
		s = g
		t = o
		w = v
		u = 8
		goto a
	}
	goto bs
bt:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bK)))
	fh = *(*int64)(unsafe.Add(a, uint32(bK)+4))
	H = eC
	aH = fh
	goto bu
bG:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = H
	*(*int64)(unsafe.Add(a, uint32(bP)+4)) = aH
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	goto l
bv:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bL = eJ
	goto bw
bx:
	bM = bJ
	goto by
bz:
	bN = eK
	goto bA
bB:
	bO = bN
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1723(m, H)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bG
	}
	goto bE
bF:
	eQ = 4
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(eQ)
	*(*int64)(unsafe.Add(a, uint32(H))) = aH
	goto l
am:
	e3 = 4
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(e3)
	*(*int64)(unsafe.Add(a, uint32(V))) = v
	goto e
an:
	m.G0 = c - -64
	goto ao
}
func Fn2862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bE, bF, bG, bH, bI, h, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var g, e, B, o, aO, aP, C, D, E, bS, bT, bU, bV, bW, bX, bY int32
	var k, bZ, b0, aQ, b1, as, c, b2, b3, K, b4, aR, b5, aS, b6, b7 int32
	var R, b8, aT, aU, b9, at, F, ca, aV, cb, cc, aW, S, p, cd, ce int32
	var au, aX, cf, cg, aY, L, ch, av, ci, cj, ck, cl, cm, T, cn, co int32
	var cp, f, aZ, a0, cq, cr, cs, ct, cu, cv, cw, U, cx, a1, N, V int32
	var cy, a2, cz, a3, cA, cB, aw, cC, ax, cD, cE, a4, cF, a5, l, cG int32
	var cH, cI, a6, cJ, cK, cL, cM, cN, a7, a8, cO, cP, cQ, ay, az, cR int32
	var cS, cT, cU, cV, cW, W, cX, cY, cZ, aA, c0, aB, c1, X, Y, c2 int32
	var c3, a9, aC, Z, c4, ba, bb, bc, bd, c5, be, d, bf, c6, c7, aa int32
	var c8, ab, c9, bg, ac, da, aD, G, bh, bi, bj, bk, aE, bl, bm, bn int32
	var aF, bo, bp, db, O, bq, br, j, ad, dc, bs, bt, bu, ae, aG, H int32
	var I, dd, de, bv, df, dg, J, P, dh, bw, di, dj, dk, af, dl, bx int32
	var ag, dm, dn, do, Q, dp, dq, by, ah, ai, dr, ds, bz, aH, aI, dt int32
	var aJ, aj, ak, al, am, du, dv, dw, an, dx, dy, ao, dz, dA, dB, aK int32
	var dC, dD, dE, dF, dG, bA, bB, bC, dH, dI, aL, dJ, dK, dL, q, r int32
	var s, t, u, v, w, x, dM, dN, dO, dP, dQ, dR, i, dS, dT, dU int32
	var dV, y, dW, bD, dX, ap, aq, n, aM, aN, ar, z int64
	_, _ = dD, dF
	A = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	g = l0
	e = l1
	B = l2
	o = l3
	aO = A
	aP = A
	C = A
	D = A
	E = A
	y = 0
k:
	bS = m.G1
	if bS == 2 {
		goto l
	}
	k = A
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	as = aO
	c = aP
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	K = as
q:
	b4 = m.G1
	if K != 0 {
		goto r
	}
	aR = 1
s:
	if aR != 0 {
		goto t
	}
	aU = K
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	F = aU
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	S = B
	p = o
A:
	cd = m.G1
	if cd == 0 {
		goto B
	}
	L = S
C:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aB = p
E:
	c1 = m.G1
	if c1 == 0 {
		aC = L
		Z = aB
		goto F
	}
	X = L
	Y = aB
d:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
	a9 = Y
H:
	aC = X
	Z = a9
F:
	c4 = m.G1
	if Z != 0 {
		goto I
	}
	ba = 1
J:
	if ba == 0 {
		be = aC
		d = Z
		bf = F
		goto K
	}
	bb = aC
	bc = Z
	bd = F
L:
	c5 = m.G1
	if c5 == 0 {
		goto M
	}
	be = bb
	d = bc
	bf = bd
K:
	c6 = m.G1
	if c6 == 0 {
		goto N
	}
	j = be
	ad = bf
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	ae = ad
	aG = C
	H = D
	I = E
Q:
	dd = m.G1
	if dd == 0 {
		goto R
	}
	J = ae
	P = aG
	n = y
S:
	dh = m.G1
	if P != 0 {
		goto T
	}
	bw = 1
U:
	if bw != 0 {
		goto V
	}
	ag = P
W:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 4) != 0 {
		goto X
	}
	Q = J
Y:
	dp = m.G1
	if dp == 0 {
		goto Z
	}
	by = ag
aa:
	ah = Q
	ai = by
	aM = n
ab:
	dr = m.G1
	if dr == 0 {
		goto ac
	}
	aH = ah
	aI = ai
	aN = aM
h:
	dt = m.G1
	if dt == 0 {
		goto ad
	}
ae:
	aJ = g
	aj = aH
	ak = aI
	al = H
	am = I
	ar = aN
i:
	du = m.G1
	if du == 0 {
		goto af
	}
	an = aJ
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	ao = an
ai:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(k == 5) != 0 {
		goto aj
	}
	aK = ao
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	bB = aK
am:
	bC = bB
an:
	dH = m.G1
	if dH == 0 {
		goto ao
	}
	aL = bC
ap:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 6) != 0 {
		goto aq
	}
e:
	dL = m.G1
	if dL == 0 {
		goto ar
	}
as:
	m.StepsLeft = b
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 44
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dV = *(*int64)(unsafe.Add(a, uint32(h)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = bJ
	e = bR
	B = bK
	o = bL
	aO = bM
	aP = bN
	C = bO
	D = bP
	E = bQ
	y = dV
	goto k
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = x
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = w
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 44
	m.StepsLeft = b
	return
l:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	k = bY
	goto m
n:
	b0 = m.G0
	aQ = b0 - 112
	m.G0 = aQ
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	as = b1
	c = aQ
	goto o
p:
	if as != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	b3 = *(*int32)(unsafe.Add(a, _consts[43]))
	K = b3
	goto q
r:
	aR = b4
	goto s
t:
	b5 = m.G1
	aS = 0
	if base.B2i32(b5 == aS)|base.B2i32(k == aS) != 0 {
		goto at
	}
	R = K
au:
	b8 = m.G1
	if R != 0 {
		goto av
	}
	aT = 1
aw:
	if aT == 0 {
		bb = B
		bc = o
		bd = R
		goto L
	}
	aU = R
	goto u
at:
	m.StepsLeft = b - 1
	b6 = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = g
		r = B
		s = o
		t = K
		u = C
		v = D
		w = E
		z = y
		x = 0
		goto a
	}
	R = b6
	goto au
av:
	aT = b8
	goto aw
v:
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	F = c + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn1666(m, F, B, o)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cb = m.G1
	if cb == aV {
		q = g
		r = B
		s = o
		t = F
		u = C
		v = D
		w = E
		z = y
		x = aV
		goto a
	}
	goto y
z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = base.B2i32(aW == 0)
	p = aW
	goto A
B:
	if S != 0 {
		X = S
		Y = p
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ce))) = uint8(au)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cf = base.B2i32(aX == au)
	if aX == au {
		X = cf
		Y = p
		goto d
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	aY = cg & 4
	if aY != 0 {
		X = aY
		Y = p
		goto d
	}
	L = c + 8
	goto C
D:
	av = 0
	ci = m.G1
	if ci == 2 {
		goto ax
	}
	f = L
	aZ = av
	a0 = av
	bD = 0
ay:
	cq = m.G1
	if cq == 2 {
		goto az
	}
	U = av
aA:
	cx = m.G1
	if cx == 0 {
		goto aB
	}
	N = aZ
	V = a0
	ap = bD
aC:
	cy = m.G1
	if V != 0 {
		goto aD
	}
	a2 = 1
aE:
	if a2 != 0 {
		goto aF
	}
	ax = N
aG:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(U == 1) != 0 {
		goto aH
	}
	a5 = ax
aI:
	l = a5
aJ:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto aK
	}
	if l != 0 {
		goto aL
	}
	cM = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = base.B2i32(cN == 0)
aM:
	if a7 != 0 {
		goto aN
	}
	a8 = 1
aO:
	if a8 != 0 {
		goto aP
	}
aQ:
	cQ = m.G1
	if cQ == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c0 = m.G1
	if c0 == 1 {
		q = g
		r = L
		s = p
		t = F
		u = C
		v = D
		w = E
		z = y
		x = 2
		goto a
	}
	aB = aA
	goto E
ax:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	co = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(T)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f = cn
	aZ = cp
	a0 = co
	bD = dW
	goto ay
g:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = az
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = ap
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	aA = 0
	goto f
az:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	U = cw
	goto aA
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	N = a1
	V = base.B2i32(a1 == 0)
	ap = dX + 1
	goto aC
aD:
	a2 = cy
	goto aE
aF:
	cz = m.G1
	a3 = 0
	if base.B2i32(cz == a3)|base.B2i32(U == a3) != 0 {
		goto aS
	}
	aw = N
aT:
	cC = m.G1
	if cC == 0 {
		l = aw
		goto aJ
	}
	ax = aw
	goto aG
aS:
	m.StepsLeft = b - 1
	cA = Fn1677(m, N, ap)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ay = N
		az = 0
		goto g
	}
	aw = cA
	goto aT
aH:
	m.StepsLeft = b - 1
	cE = Fn1662(m, ap)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cF = m.G1
	if cF == a4 {
		ay = ax
		az = a4
		goto g
	}
	a5 = cE
	goto aI
aK:
	a7 = V
	goto aM
aL:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = cI + 1
	if a6 != 0 {
		goto aU
	}
aV:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	cL = cK | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	aA = l
	goto f
aU:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, l, cJ, a6)
	goto aV
aN:
	a8 = cG
	goto aO
aP:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(U == 2) != 0 {
		goto aW
	}
aX:
	goto aQ
aW:
	m.StepsLeft = b - 1
	Fn1673(m, f)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		ay = l
		az = 2
		goto g
	}
	goto aX
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	aA = l
	goto f
G:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = c3
	goto H
I:
	ba = c4
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto e
N:
	if d&3 == 0 {
		G = d
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c7 == 0 {
		goto aY
	}
	aa = d + 1
	if aa&3 == 0 {
		G = aa
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if c8 == 0 {
		O = aa
		goto c
	}
	ab = d + 2
	if ab&3 == 0 {
		G = ab
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c9 == 0 {
		O = ab
		goto c
	}
	bg = 3
	ac = d + bg
	if ac&bg == 0 {
		G = ac
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if da == 0 {
		O = ac
		goto c
	}
	aD = d + 4
	if aD&3 != 0 {
		O = aD
		goto c
	}
	G = aD
b:
	bh = G - 5
	bi = G - 4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 4
	bk = bh + bj
	aE = bi + bj
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = aE
		goto aZ
	}
	bn = bk
	aF = aE
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = bn + bo
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if db != 0 {
		bn = bp
		aF = aF + bo
		goto a0
	}
	O = bp
c:
	bq = O - d
a1:
	br = bq + 1
	j = br
	ad = base.B2i32(br == 0)
	goto O
aY:
	bq = 0
	goto a1
P:
	if ad != 0 {
		aJ = g
		aj = ad
		ak = C
		al = D
		am = E
		ar = y
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = bt + j
	ae = bs
	aG = bt
	H = base.B2i32(uint32(bs) < uint32(bu))
	I = bu
	goto Q
R:
	if H == 0 {
		goto a2
	}
	if ae != 0 {
		goto a3
	}
	bv = 64
a4:
	aq = base.I64_extend_i32_s(bv)
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aq) < uint64(base.I64_extend_i32_u(I)) {
		aq = aq << 1
		goto a5
	}
	df = *(*int32)(unsafe.Add(a, _consts[43]))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	J = dg
	P = df
	n = aq
	goto S
a2:
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = de
	ai = aG
	aM = y
	goto ab
a3:
	bv = ae
	goto a4
T:
	bw = dh
	goto U
V:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(k == 3) != 0 {
		goto a6
	}
	af = P
a7:
	dl = m.G1
	if af != 0 {
		goto a8
	}
	bx = 1
a9:
	if bx == 0 {
		aH = J
		aI = af
		aN = n
		goto h
	}
	ag = af
	goto W
a6:
	m.StepsLeft = b - 1
	dj = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		q = g
		r = j
		s = d
		t = J
		u = P
		v = H
		w = I
		z = n
		x = 3
		goto a
	}
	af = dj
	goto a7
a8:
	bx = dl
	goto a9
X:
	m.StepsLeft = b - 1
	dn = Fn1665(m, J, n)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = g
		r = j
		s = d
		t = J
		u = ag
		v = H
		w = I
		z = n
		x = 4
		goto a
	}
	Q = dn
	goto Y
Z:
	if Q == 0 {
		aH = Q
		aI = ag
		aN = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(n)
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = dq
	goto aa
ac:
	if j != 0 {
		goto ba
	}
bb:
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = j + ds
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bz
	aJ = bz
	aj = ah
	ak = ai
	al = H
	am = I
	ar = aM
	goto i
ba:
	base.MemoryCopy(m, ah+ai, d, j)
	goto bb
ad:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto ae
af:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dv - 1
	dw = *(*int32)(unsafe.Add(a, _consts[27]))
	an = base.B2i32(dw == 0)
	goto ag
ah:
	if an != 0 {
		bC = an
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, _consts[28]))
	ao = dy
	goto ai
aj:
	m.StepsLeft = b - 1
	dA = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		q = ao
		r = j
		s = d
		t = aj
		u = ak
		v = al
		w = am
		z = ar
		x = 5
		goto a
	}
	aK = dA
	goto ak
al:
	dD = 18697960
	dE = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = dE - aK
	dF = 18697996
	dG = *(*int32)(unsafe.Add(a, _consts[30]))
	bA = dG - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bA
	bB = bA
	goto am
ao:
	dI = *(*int32)(unsafe.Add(a, _consts[31]))
	aL = dI
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		q = aL
		r = j
		s = d
		t = aj
		u = ak
		v = al
		w = am
		z = ar
		x = 6
		goto a
	}
	goto e
ar:
	m.G0 = c + 112
	goto as
}
func Fn2865(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var d, e, g, aO, X, aP, aQ, aR, G, bJ, bK, bL, bM, bN, bO, bP int32
	var h, bQ, bR, aS, bS, ax, H, bT, bU, Y, y, D, bV, aT, ay, bW int32
	var aU, bX, bY, i, bZ, b0, Z, b1, aa, b2, b3, b4, ab, b5, aV, b6 int32
	var aW, b7, I, b8, b9, az, aX, ca, aY, cb, cc, aZ, a0, ac, ad, cd int32
	var ce, ae, cf, cg, af, ch, ci, cj, aA, ck, cl, a1, cm, cn, a2, a3 int32
	var a4, a5, aB, co, cp, ag, cq, cr, cs, a6, ct, a7, a8, aC, ah, E int32
	var F, cu, a9, cv, cw, aD, cx, cy, j, cz, ba, cA, cB, ai, cC, bb int32
	var J, z, A, cD, bc, cE, cF, w, cG, aj, cH, K, cI, cJ, cK, cL int32
	var ak, cM, aE, cN, cO, cP, cQ, cR, bd, cS, cT, f, al, cU, cV, cW int32
	var cX, cY, cZ, c0, be, c1, c2, am, bf, c3, c4, bg, an, c5, bh, c6 int32
	var aF, aG, aH, c7, bi, c8, c9, bj, da, db, dc, dd, de, df, dg, dh int32
	var bk, di, dj, dk, aI, dl, bl, L, N, O, P, Q, dm, dn, ao, do int32
	var ap, dp, dq, dr, ds, dt, R, du, dv, dw, dx, dy, aq, c, bm, aJ int32
	var S, dz, dA, dB, dC, dD, dE, dF, T, dG, bn, aK, dH, bo, dI, dJ int32
	var bp, dK, dL, ar, B, dM, bq, dN, br, dO, dP, U, dQ, dR, dS, as int32
	var dT, aL, dU, dV, dW, dX, dY, dZ, bs, aM, d0, at, au, av, aw, d1 int32
	var d2, d3, d4, d5, d6, V, d7, d8, d9, ea, eb, ec, aN, ed, bt, ee int32
	var ef, eg, k, l, n, o, p, q, r, eh, ei, ej, ek, el, em, v int32
	var en, eo, ep int32
	var eq, s, er, C, W, es, bu, t int64
	_, _, _ = cl, cm, ee
	x = 0
	bv = m.G1
	if bv == 2 {
		goto i
	}
	d = l0
	s = l1
	e = l2
	g = l3
	aO = x
	X = x
	aP = x
	aQ = x
	aR = x
	G = x
j:
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	h = x
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	ax = aO
	H = aR
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	Y = ax
	y = aP
	D = aQ
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	ay = Y
r:
	bW = m.G1
	aU = 0
	if base.B2i32(bW == aU)|base.B2i32(h == aU) != 0 {
		goto s
	}
	i = ay
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	Z = X
v:
	b1 = m.G1
	if b1 == 0 {
		goto w
	}
	aa = Z
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	ab = aa
z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	I = ab
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	aX = I
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	aY = aX
F:
	cb = m.G1
	if cb == 0 {
		goto G
	}
	aZ = d
H:
	a0 = aZ
	ac = aY
	ad = G
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	ae = a0
K:
	cf = m.G1
	if cf == 0 {
		goto L
	}
	af = ae
M:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	aA = af
O:
	ck = m.G1
	if ck == 0 {
		goto P
	}
	a3 = aA
	a4 = ac
Q:
	a5 = a3
	aB = a4
R:
	co = m.G1
	if co == 0 {
		goto S
	}
	ag = a5
T:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
V:
	cs = m.G1
	if cs == 0 {
		goto W
	}
	a7 = ag
	a8 = i
X:
	aC = a7
	ah = a8
	E = aB
	F = ad
Y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	aD = aC
aa:
	cx = m.G1
	if cx == 0 {
		goto ab
	}
	j = ah
ac:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
	ai = aD
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	J = ai
	C = s
	z = E
	A = F
ag:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	w = e
ai:
	cG = m.G1
	if cG == 0 {
		goto aj
	}
	K = g
ak:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 7) != 0 {
		goto al
	}
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	ak = J
ao:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
	bl = ak
aq:
	L = bl
	W = C
	N = w
	O = K
	P = z
	Q = A
d:
	dm = m.G1
	if dm == 0 {
		goto ar
	}
	ao = L
as:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 9) != 0 {
		goto at
	}
au:
	eb = m.G1
	if eb == 0 {
		goto av
	}
	aN = ao
aw:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 10) != 0 {
		goto ax
	}
b:
	eg = m.G1
	if eg == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 44
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+40))
	eq = *(*int64)(unsafe.Add(a, uint32(u)+4))
	d = bA
	s = eq
	e = bB
	g = bC
	aO = bD
	X = bE
	aP = bF
	aQ = bG
	aR = bH
	G = bI
	goto j
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = r
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = q
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 44
	m.StepsLeft = b
	return
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	h = bP
	goto l
m:
	bR = m.G0
	aS = bR - 16
	m.G0 = aS
	bS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ax = bS
	H = aS
	goto n
o:
	if ax != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Y = bU
	y = d + 60
	D = d + 44
	goto p
q:
	if Y != 0 {
		aC = d
		ah = Y
		E = X
		F = G
		goto Y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	er = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = er
	ay = aT
	goto r
s:
	m.StepsLeft = b - 1
	bX = Fn1682(m, 16970226, H)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		k = d
		t = s
		l = e
		n = g
		o = ay
		p = X
		q = G
		r = 0
		goto a
	}
	i = bX
	goto t
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Z = b0
	goto v
w:
	if Z != 0 {
		aY = Z
		goto F
	}
	aa = base.B2i32(i == 0)
	goto x
y:
	if aa != 0 {
		aX = aa
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ab = b4
	goto z
A:
	aV = 0
	m.StepsLeft = b - 1
	b6 = Fn1706(m, ab, i, -1, 165, aV, y, aV)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b7 = m.G1
	if b7 == aW {
		k = d
		t = s
		l = e
		n = g
		o = i
		p = ab
		q = G
		r = aW
		goto a
	}
	I = b6
	goto B
C:
	b9 = base.B2i32(I == 1)
	if I == 1 {
		goto aA
	}
	az = I
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = az
	a0 = d
	ac = az
	ad = b9
	goto I
aA:
	az = 11
	goto aB
E:
	*(*int32)(unsafe.Add(a, uint32(D))) = 7
	goto b
G:
	cc = base.B2i32(i == 0)
	if i == 0 {
		goto b
	}
	aZ = cc
	goto H
J:
	ce = *(*int32)(unsafe.Add(a, _consts[27]))
	ae = base.B2i32(ce == 0)
	goto K
L:
	if ae != 0 {
		a5 = ae
		aB = ac
		goto R
	}
	cg = *(*int32)(unsafe.Add(a, _consts[28]))
	af = cg
	goto M
N:
	m.StepsLeft = b - 1
	ci = m.T0[af].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		k = af
		t = s
		l = e
		n = g
		o = i
		p = ac
		q = ad
		r = 2
		goto a
	}
	aA = ci
	goto O
P:
	cl = 18697960
	a1 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = a1 - aA
	cm = 18697996
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
	a2 = cn - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = a2
	a3 = a2
	a4 = a1
	goto Q
S:
	cp = *(*int32)(unsafe.Add(a, _consts[31]))
	ag = cp
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = ag
		t = s
		l = e
		n = g
		o = i
		p = aB
		q = ad
		r = 3
		goto a
	}
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6 != 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = a6
	a8 = ct
	goto X
Z:
	a9 = 1
	m.StepsLeft = b - 1
	cv = Fn1820(m, ah, a9, s)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == a9 {
		k = aC
		t = s
		l = e
		n = g
		o = ah
		p = E
		q = F
		r = 4
		goto a
	}
	aD = cv
	goto aa
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	j = cy
	goto ac
ad:
	ba = 1
	m.StepsLeft = b - 1
	cA = Fn1818(m, j, ba)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == ba {
		k = aD
		t = s
		l = e
		n = g
		o = j
		p = E
		q = F
		r = 5
		goto a
	}
	ai = cA
	goto ae
af:
	if ai != 0 {
		L = ai
		W = s
		N = e
		O = g
		P = E
		Q = F
		goto d
	}
	if e != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(j)+100))
		J = 0
		C = base.I64_extend_i32_s(g)
		z = bb
		A = bb + 40
		goto ag
	}
	L = 0
	W = s
	N = e
	O = g
	P = E
	Q = F
	goto d
ah:
	bc = 0
	m.StepsLeft = b - 1
	cE = Fn1722(m, A, e, C, bc, bc)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		k = J
		t = C
		l = e
		n = g
		o = j
		p = z
		q = A
		r = 6
		goto a
	}
	w = cE
	goto ai
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+80)))
	*(*uint8)(unsafe.Add(a, uint32(z)+58)) = uint8(cH)
	if w == 0 {
		L = J
		W = C
		N = w
		O = aj
		P = z
		Q = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = w
	K = aj
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1725(m, K, w)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = J
		t = C
		l = w
		n = K
		o = j
		p = z
		q = A
		r = 7
		goto a
	}
	goto am
an:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = cL
	goto ao
ap:
	aE = 0
	cN = m.G1
	if cN == 2 {
		goto aC
	}
	f = ak
	al = w
aD:
	cU = m.G1
	if cU == 2 {
		goto aE
	}
	be = aE
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	am = aE
	bf = aE
aH:
	c3 = m.G1
	if c3 == 0 {
		goto aI
	}
	aH = al
aJ:
	c7 = m.G1
	bi = 0
	if base.B2i32(c7 == bi)|base.B2i32(be == bi) != 0 {
		goto aK
	}
aL:
	c9 = m.G1
	if c9 == 0 {
		goto aM
	}
	bj = aH
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		k = ak
		t = C
		l = w
		n = K
		o = j
		p = z
		q = A
		r = 8
		goto a
	}
	bl = aI
	goto aq
aC:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	f = cS
	al = cT
	goto aD
aP:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = f
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aH
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aI = 0
	goto e
aE:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	be = c0
	goto aF
aG:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	am = c2
	bf = base.B2i32(al == 3082)
	goto aH
aI:
	if bf|am&255 == 0 {
		bj = al
		goto aN
	}
	c4 = base.B2i32(am&255 == 0)
	if am&255 == 0 {
		aG = c4
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if bg != 0 {
		aG = bg
		goto g
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = an
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(an)
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+328))
	bh = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = bh
	if bh == an {
		goto aQ
	}
	aF = an
aR:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(aF)
	aG = aF
g:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	aH = aG
	goto aJ
aQ:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	aF = c6
	goto aR
aK:
	m.StepsLeft = b - 1
	Fn1725(m, f, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aP
	}
	goto aL
aM:
	aI = 7
	goto e
aO:
	db = *(*int32)(unsafe.Add(a, uint32(f)+72))
	aI = bj & db
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(D))) = L
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = dn
	goto as
at:
	ap = 0
	dp = m.G1
	if dp == 2 {
		goto aS
	}
	aq = D
	c = ao
	bm = ap
	aJ = ap
	S = ap
aT:
	dz = m.G1
	if dz == 2 {
		goto aU
	}
	T = ap
aV:
	dG = m.G1
	if dG == 0 {
		goto aW
	}
	aK = bm
aX:
	dH = m.G1
	bo = 0
	if base.B2i32(dH == bo)|base.B2i32(T == bo) != 0 {
		goto aY
	}
	bp = aK
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
	ar = bp
	B = aJ
a1:
	dM = m.G1
	if ar != 0 {
		goto a2
	}
	bq = 1
a3:
	if bq != 0 {
		goto a4
	}
a5:
	dP = m.G1
	if dP != 0 {
		goto a6
	}
	U = 0
a7:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(T == 2) != 0 {
		goto a8
	}
	as = S
a9:
	dT = m.G1
	if dT == 0 {
		goto ba
	}
bb:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(T == 3) != 0 {
		goto bc
	}
	bs = U
bd:
	aM = bs
h:
	d0 = m.G1
	if d0 == 0 {
		goto be
	}
f:
	ea = m.G1
	if ea == 1 {
		k = ao
		t = W
		l = N
		n = O
		o = j
		p = P
		q = Q
		r = 9
		goto a
	}
	goto au
aS:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(R)))
	dv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aq = du
	c = dy
	bm = dv
	aJ = dw
	S = dx
	goto aT
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aw
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aq
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = av
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto f
aU:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	T = dF
	goto aV
aW:
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bn != 0 {
		goto f
	}
	aK = bn
	goto aX
aY:
	m.StepsLeft = b - 1
	dI = Fn1707(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		at = aK
		au = aJ
		av = S
		aw = 0
		goto c
	}
	bp = dI
	goto aZ
a0:
	if c != 0 {
		dL = *(*int32)(unsafe.Add(a, uint32(c)))
		es = *(*int64)(unsafe.Add(a, uint32(c)+136))
		ar = base.B2i32(es <= 0)
		B = dL
		goto a1
	}
	aM = 0
	goto h
a2:
	bq = dM
	goto a3
a4:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(T == 1) != 0 {
		goto bf
	}
bg:
	goto a5
bf:
	m.StepsLeft = b - 1
	Fn1715(m, B, c)
	a = m.M
	b = m.StepsLeft
	br = 1
	dO = m.G1
	if dO == br {
		at = ar
		au = B
		av = S
		aw = br
		goto c
	}
	goto bg
a6:
	U = ar
	goto a7
a8:
	m.StepsLeft = b - 1
	dR = Fn1716(m, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		at = U
		au = B
		av = S
		aw = 2
		goto c
	}
	as = dR
	goto a9
ba:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aL
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(dU)
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bu
	dV = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(dV)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL
	if as == aL {
		goto bh
	}
bi:
	goto bb
bh:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(B)+83)))
	if dW == 0 {
		aM = U
		goto h
	}
	goto bi
bc:
	m.StepsLeft = b - 1
	dY = Fn1717(m, B, as)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		at = U
		au = B
		av = as
		aw = 3
		goto c
	}
	bs = dY
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM
	goto f
av:
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = ec
	goto aw
ax:
	bt = 1
	m.StepsLeft = b - 1
	ee = Fn1818(m, aN, bt)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == bt {
		k = aN
		t = W
		l = N
		n = O
		o = j
		p = P
		q = Q
		r = 10
		goto a
	}
	goto b
ay:
	m.G0 = H + 16
	goto az
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cC, cD, cE, cF, cG, c, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, k, e, h, av, aw int32
	var a9, p, q, r, s, t, u, v, w, x, y, z, A, ba, B, c1 int32
	var c2, c3, c4, c5, c6, c7, R, c8, c9, bb, da, S, ax, db, T, dc int32
	var bc, dd, de, U, df, ay, bd, g, i, be, bf, bg, bh, bi, G, bj int32
	var V, az, l, W, n, C, D, E, aA, aB, dg, bk, dh, X, aC, di int32
	var aD, dj, aE, j, dk, bl, dl, bm, bn, aF, aG, aH, Y, H, o, aI int32
	var F, I, dm, dn, do, J, K, dp, bo, dq, dr, ds, aJ, bp, bq, Z int32
	var dt, br, bs, bt, aK, aa, ab, ac, du, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, dv, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var dw, aL, ad, ae, aM, af, ag, ah, ai, aj, ak, al, am, an, ao, dx int32
	var dy, ap, aq, dz, b6, dA, dB, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, dC, dD, cl, aN, cm, cn, dE, dF, dG, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, dH, dI, dJ int32
	var dK, dL, dM, d, dN, dO, dP int32
	var co, dQ, dR, a3, a4, cp, cq, L, N, O, P, cr, cs, a5, a6, ar int64
	var as, ct, cu, dS, cv, cw, cx, cy, cz, at, Q, au, dT, cA, cB, a7 int64
	var a8 int64
	f = 0
	co = 0
	cC = m.G1
	if cC == 2 {
		goto e
	}
	k = l0
	e = l1
	h = l2
	av = l3
	aw = l4
	a9 = f
	p = f
	q = f
	r = f
	s = f
	t = f
	u = f
	v = f
	w = f
	x = f
	y = f
	z = f
	A = f
	ba = f
	B = f
	a3 = co
	a4 = co
f:
	c1 = m.G1
	if c1 == 2 {
		goto g
	}
	R = f
h:
	c8 = m.G1
	if c8 == 0 {
		goto i
	}
	S = a9
	ax = ba
j:
	db = m.G1
	if db == 0 {
		goto k
	}
	T = S
	L = a3
	N = a4
l:
	dc = m.G1
	if dc == 0 {
		goto m
	}
	U = T
n:
	df = m.G1
	if df == 0 {
		goto o
	}
	g = q
	i = s
	be = t
	bf = v
	bg = w
	bh = x
	bi = y
	G = A
p:
	bj = U
	V = p
	az = r
	l = be
	W = u
	n = bf
	C = bg
	D = bh
	E = bi
	aA = z
	aB = B
	O = L
	P = N
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto r
	}
	Y = bj
	H = V
	o = az
	aI = W
	F = aA
	I = aB
	ar = O
	as = P
s:
	dm = m.G1
	if dm == 0 {
		goto t
	}
	J = Y
	K = aI
u:
	dp = m.G1
	bo = 0
	if base.B2i32(dp == bo)|base.B2i32(R == bo) != 0 {
		goto v
	}
w:
	dr = m.G1
	if dr == 0 {
		goto x
	}
	br = J
	bs = H
	bt = o
y:
	aK = br
	aa = bs
	ab = bt
	ac = K
b:
	du = m.G1
	if du == 0 {
		goto z
	}
	bB = aK
	bC = l
	bD = n
	bE = C
	bF = D
	bG = E
A:
	bH = bB
	bI = aa
	bJ = ab
	bK = bC
	bL = ac
	bM = bD
	bN = bE
	bO = bF
	bP = bG
	bQ = F
	bR = I
	ct = ar
	cu = as
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	cv = cu
D:
	bS = bH
	bT = bI
	bU = g
	bV = bJ
	bW = i
	bX = bK
	bY = bL
	bZ = bM
	b0 = bN
	b1 = bO
	b2 = bP
	b3 = bQ
	b4 = G
	b5 = bR
	cw = ct
	cx = cv
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	cz = cw
G:
	aL = bS
	ad = bT
	ae = bU
	aM = bV
	af = bW
	ag = bX
	ah = bY
	ai = bZ
	aj = b0
	ak = b1
	al = b2
	am = b3
	an = b4
	ao = b5
	at = cz
	Q = cx
c:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	ap = aL
	aq = aM
	au = at
I:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(R == 1) != 0 {
		goto J
	}
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
M:
	b7 = ap
	b8 = ad
	b9 = ae
	ca = aq
	cb = af
	cc = ag
	cd = ah
	ce = ai
	cf = aj
	cg = ak
	ch = al
	ci = am
	cj = an
	ck = ao
	cA = au
	cB = Q
N:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto O
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aN = cl
	cm = base.B2i32(cl == 0)
P:
	if cm != 0 {
		goto Q
	}
	cn = 1
R:
	if cn != 0 {
		goto S
	}
T:
	dG = m.G1
	if dG == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
e:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 96
	cG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = cH
	e = c0
	h = cI
	av = cJ
	aw = cK
	a9 = cL
	p = cM
	q = cN
	r = cO
	s = cP
	t = cQ
	u = cR
	v = cS
	w = cT
	x = cU
	y = cV
	z = cW
	A = cX
	ba = cY
	B = cZ
	a3 = dQ
	a4 = dR
	goto f
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a2
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a1
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 96
	m.StepsLeft = b
	return
g:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	R = c7
	goto h
i:
	c9 = m.G0
	bb = c9 - 16
	m.G0 = bb
	da = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = base.B2i32(da <= 0)
	ax = bb
	goto j
k:
	if S != 0 {
		b7 = S
		b8 = p
		b9 = q
		ca = r
		cb = s
		cc = t
		cd = u
		ce = v
		cf = w
		cg = x
		ch = y
		ci = z
		cj = A
		ck = B
		cA = a3
		cB = a4
		goto N
	}
	cp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(h)))
	T = base.B2i32(cp < cq)
	L = cp
	N = cq
	goto l
m:
	if T != 0 {
		aL = T
		ad = p
		ae = q
		aM = r
		af = s
		ag = t
		ah = u
		ai = v
		aj = w
		ak = x
		al = y
		am = z
		an = A
		ao = B
		at = L
		Q = N
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dd = base.B2i32(bc <= 0)
	if bc <= 0 {
		aL = dd
		ad = p
		ae = q
		aM = r
		af = s
		ag = t
		ah = u
		ai = v
		aj = w
		ak = x
		al = y
		am = z
		an = A
		ao = B
		at = L
		Q = N
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)+44))
	U = de
	goto n
o:
	if U != 0 {
		bS = U
		bT = p
		bU = q
		bV = r
		bW = s
		bX = t
		bY = u
		bZ = v
		b0 = w
		b1 = x
		b2 = y
		b3 = z
		b4 = A
		b5 = B
		cw = L
		cx = N
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = 0
	g = ay
	i = e + 28
	be = ay
	bf = 1
	bg = 4
	bh = bd
	bi = bd
	G = ay * 12
	goto p
r:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dh = base.B2i32(bk == 0)
	if bk == 0 {
		bH = dh
		bI = V
		bJ = az
		bK = l
		bL = W
		bM = n
		bN = C
		bO = D
		bP = E
		bQ = aA
		bR = aB
		ct = O
		cu = P
		goto B
	}
	X = g * E
	aC = g + X
	di = base.B2i32(g <= 0)
	if g <= 0 {
		aF = X
		aG = V
		aH = W
		a5 = O
		a6 = P
		goto d
	}
	if n < l {
		goto W
	}
	aD = n
X:
	dj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = X
	j = D + dj
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if dk == 0 {
		goto Z
	}
	bm = j + 12
	bn = aE + 1
	if bn < aC {
		aE = bn
		j = bm
		goto Y
	}
	aF = aD
	aG = bm
	aH = aD
	a5 = O
	a6 = P
d:
	Y = base.B2i32(aF != aC)
	H = aG
	o = X
	aI = aH
	F = aC
	I = di
	ar = a5
	as = a6
	goto s
W:
	aD = l
	goto X
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dl
	cr = *(*int64)(unsafe.Add(a, uint32(i)))
	cs = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cs
	*(*int64)(unsafe.Add(a, uint32(j))) = cr
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	aF = aE
	aG = j
	aH = bl
	a5 = cr
	a6 = cs
	goto d
t:
	if Y != 0 {
		aK = Y
		aa = H
		ab = o
		ac = aI
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	do = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = do + o*12
	K = dn
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32, int32, int32))(m, k, i, g, J)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aO = J
		aP = H
		aQ = g
		aR = o
		aS = i
		aT = l
		aU = K
		aV = n
		aW = C
		aX = D
		aY = E
		aZ = F
		a0 = G
		a1 = I
		a7 = ar
		a8 = as
		a2 = 0
		goto a
	}
	goto w
x:
	if I != 0 {
		aK = J
		aa = H
		ab = o
		ac = K
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = C + ds
	bp = o
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	bq = aJ + 12
	Z = bp + 1
	dt = base.B2i32(Z < F)
	if Z < F {
		aJ = bq
		bp = Z
		goto aa
	}
	br = dt
	bs = bq
	bt = Z
	goto y
z:
	bu = C + G
	bv = D + G
	bw = g + n
	bx = g + l
	by = E + 1
	bz = *(*int32)(unsafe.Add(a, uint32(k)+44))
	bA = base.B2i32(bz == 0)
	if bz == 0 {
		bj = bA
		V = aa
		az = ab
		l = bx
		W = ac
		n = bw
		C = bu
		D = bv
		E = by
		aA = F
		aB = I
		O = ar
		P = as
		goto q
	}
	bB = bA
	bC = bx
	bD = bw
	bE = bu
	bF = bv
	bG = by
	goto A
C:
	dS = *(*int64)(unsafe.Add(a, uint32(h)))
	cv = dS
	goto D
F:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cy
	cz = cy
	goto G
H:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = e + 28
	aq = dy
	au = Q - at
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int64, int32, int32))(m, k, au, h, ap)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dA = m.G1
	if dA == b6 {
		aO = ap
		aP = ad
		aQ = ae
		aR = aq
		aS = af
		aT = ag
		aU = ah
		aV = ai
		aW = aj
		aX = ak
		aY = al
		aZ = am
		a0 = an
		a1 = ao
		a7 = au
		a8 = Q
		a2 = b6
		goto a
	}
	goto K
L:
	dT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dT
	goto M
O:
	aN = b8
	cm = e
	goto P
Q:
	cn = dC
	goto R
S:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(R == 2) != 0 {
		goto ab
	}
ac:
	goto T
ab:
	m.StepsLeft = b - 1
	Fn2950(m, k, aN, h, av, aw)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aO = b7
		aP = aN
		aQ = b9
		aR = ca
		aS = cb
		aT = cc
		aU = cd
		aV = ce
		aW = cf
		aX = cg
		aY = ch
		aZ = ci
		a0 = cj
		a1 = ck
		a7 = cA
		a8 = cB
		a2 = 2
		goto a
	}
	goto ac
U:
	m.G0 = ax + 16
	goto V
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX, aY, aZ, g, t int32
	var h, C, aj, ak, al, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, am int32
	var W, A, a9, ba, D, d, bb, an, X, bc, ao, bd, be, e, bf, bg int32
	var E, bh, F, bi, bj, bk, G, bl, ap, bm, aq, bn, H, bo, Y, Z int32
	var bp, ar, bq, as, at, au, br, bs, I, bt, bu, J, bv, bw, bx, aa int32
	var by, bz, bA, bB, bC, av, aw, ax, bD, bE, K, bF, bG, r, L, bH int32
	var bI, bJ, u, bK, ay, bL, bM, az, bN, bO, N, bP, bQ, bR, aA, bS int32
	var bT, O, bU, bV, bW, aB, bX, bY, c, bZ, b0, x, P, b1, aC, b2 int32
	var b3, b4, B, b5, b6, b7, Q, b8, ab, b9, ca, cb, cc, ac, cd, ce int32
	var cf, cg, ch, aD, ci, cj, f, R, ck, cl, cm, cn, co, cp, cq, aE int32
	var cr, cs, S, aF, ct, cu, aG, T, cv, aH, cw, ad, ae, af, cx, aI int32
	var cy, cz, aJ, cA, cB, cC, cD, cE, cF, cG, cH, aK, cI, cJ, cK, ag int32
	var cL, aL, ah, cM, cN, j, k, l, n, o, p, cO, cP, cQ, cR, cS int32
	var cT, v, cU, cV, cW int32
	var cX, ai, aM, w, U, V, y, cY, aN, q int64
	_, _ = bz, bB
	z = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	g = l0
	t = l1
	h = l2
	C = z
	aj = z
	ak = z
	al = z
	ai = 0
h:
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	i = z
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	W = ak
	A = al
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	D = aj
	d = W
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	X = D
	w = ai
p:
	bc = m.G1
	ao = 0
	if base.B2i32(bc == ao)|base.B2i32(i == ao) != 0 {
		goto q
	}
	e = X
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	E = C
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	F = E
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	G = F
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	H = G
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	Z = H
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
	ar = Z
D:
	bq = m.G1
	if bq == 0 {
		goto E
	}
	at = ar
F:
	au = at
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	I = au
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	J = I
K:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	aa = J
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	aw = aa
O:
	ax = aw
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	K = ax
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
T:
	r = K
	L = e
	U = w
b:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	u = L
	V = U
V:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 4) != 0 {
		goto W
	}
	az = t
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	N = az
	y = V
Z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
	aA = N
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	O = aA
ad:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
	aB = O
af:
	bX = m.G1
	if bX == 0 {
		goto ag
	}
	c = h
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	x = aB
	P = d
aj:
	b1 = m.G1
	if P != 0 {
		goto ak
	}
	aC = 1
al:
	if aC != 0 {
		goto am
	}
an:
	b4 = m.G1
	if b4 != 0 {
		goto ao
	}
	B = 0
ap:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
	Q = u
ar:
	b8 = m.G1
	if b8 == 0 {
		goto as
	}
at:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
	aL = B
av:
	ah = aL
e:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
c:
	cN = m.G1
	if cN == 0 {
		goto ax
	}
ay:
	m.StepsLeft = b
	return
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cX = *(*int64)(unsafe.Add(a, uint32(s)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = aT
	t = aZ
	h = aU
	C = aV
	aj = aX
	ak = aW
	al = aY
	ai = cX
	goto h
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = p
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = A
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 36
	m.StepsLeft = b
	return
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = a6
	goto j
k:
	a8 = m.G0
	am = a8 - 16
	m.G0 = am
	W = base.B2i32(h == 1)
	A = am
	goto l
m:
	if W != 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+88))
	D = ba
	d = g + 88
	goto n
o:
	if D != 0 {
		r = C
		L = D
		U = ai
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = aM
	X = an
	w = aM
	goto p
q:
	m.StepsLeft = b - 1
	bd = Fn1682(m, 16970565, A)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		j = t
		k = h
		l = C
		n = X
		o = d
		q = w
		p = 0
		goto a
	}
	e = bd
	goto r
s:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+44))
	E = bg
	goto t
u:
	if E != 0 {
		ar = E
		goto D
	}
	F = base.B2i32(e == 0)
	goto v
w:
	if F != 0 {
		Z = F
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	G = bk
	goto x
y:
	ap = 0
	m.StepsLeft = b - 1
	bm = Fn1706(m, G, e, -1, 165, ap, d, ap)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bn = m.G1
	if bn == aq {
		j = t
		k = h
		l = G
		n = e
		o = d
		q = w
		p = aq
		goto a
	}
	H = bm
	goto z
A:
	if H == 1 {
		goto az
	}
	Y = H
aA:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = Y
	au = Y
	goto G
az:
	Y = 11
	goto aA
C:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 7
	r = Z
	L = e
	U = w
	goto b
E:
	as = base.B2i32(e == 0)
	if e == 0 {
		r = as
		L = e
		U = w
		goto b
	}
	at = as
	goto F
H:
	bs = *(*int32)(unsafe.Add(a, _consts[27]))
	I = base.B2i32(bs == 0)
	goto I
J:
	if I != 0 {
		ax = I
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bu
	goto K
L:
	m.StepsLeft = b - 1
	bw = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		j = t
		k = h
		l = J
		n = e
		o = d
		q = w
		p = 2
		goto a
	}
	aa = bw
	goto M
N:
	bz = 18697960
	bA = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bA - aa
	bB = 18697996
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
	av = bC - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = av
	aw = av
	goto O
Q:
	bE = *(*int32)(unsafe.Add(a, _consts[31]))
	K = bE
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = t
		k = h
		l = K
		n = e
		o = d
		q = w
		p = 3
		goto a
	}
	goto T
U:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if bI != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = bJ
	V = base.I64_extend_i32_s(t)
	goto V
W:
	ay = 1
	m.StepsLeft = b - 1
	bL = Fn1820(m, u, ay, V)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ay {
		j = t
		k = h
		l = r
		n = u
		o = d
		q = V
		p = 4
		goto a
	}
	az = bL
	goto X
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	N = bO
	y = base.I64_extend_i32_s(h)
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn1820(m, N, 2, y)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = N
		k = h
		l = r
		n = u
		o = d
		q = y
		p = 5
		goto a
	}
	aA = bQ
	goto ab
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bT
	goto ad
ae:
	m.StepsLeft = b - 1
	bV = Fn1707(m, O)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = O
		k = h
		l = r
		n = u
		o = d
		q = y
		p = 6
		goto a
	}
	aB = bV
	goto af
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	c = bY
	goto ah
ai:
	if c != 0 {
		cY = *(*int64)(unsafe.Add(a, uint32(c)+136))
		b0 = *(*int32)(unsafe.Add(a, uint32(c)))
		x = b0
		P = base.B2i32(cY <= 0)
		goto aj
	}
	ah = 0
	goto e
ak:
	aC = b1
	goto al
am:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 7) != 0 {
		goto aB
	}
aC:
	goto an
aB:
	m.StepsLeft = b - 1
	Fn1715(m, x, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		j = x
		k = c
		l = r
		n = u
		o = P
		q = y
		p = 7
		goto a
	}
	goto aC
ao:
	B = P
	goto ap
aq:
	m.StepsLeft = b - 1
	b6 = Fn1716(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = x
		k = c
		l = r
		n = u
		o = B
		q = y
		p = 8
		goto a
	}
	Q = b6
	goto ar
as:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(b9)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	ca = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(ca)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	if Q == ab {
		goto aD
	}
aE:
	goto at
aD:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	if cb == 0 {
		ah = B
		goto e
	}
	goto aE
au:
	ac = 0
	cd = m.G1
	if cd == 2 {
		goto aF
	}
	f = x
	R = Q
aG:
	ck = m.G1
	if ck == 2 {
		goto aH
	}
	aE = ac
aI:
	cr = m.G1
	if cr == 0 {
		goto aJ
	}
	S = ac
	aF = ac
aK:
	ct = m.G1
	if ct == 0 {
		goto aL
	}
	af = R
aM:
	cx = m.G1
	aI = 0
	if base.B2i32(cx == aI)|base.B2i32(aE == aI) != 0 {
		goto aN
	}
aO:
	cz = m.G1
	if cz == 0 {
		goto aP
	}
	aJ = af
aQ:
	cA = m.G1
	if cA == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cL = m.G1
	if cL == 1 {
		j = x
		k = c
		l = r
		n = Q
		o = B
		q = y
		p = 9
		goto a
	}
	aL = ag
	goto av
aF:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aD)))
	cj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	f = ci
	R = cj
	goto aG
aS:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = f
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = af
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	ag = 0
	goto d
aH:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aE = cq
	goto aI
aJ:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	S = cs
	aF = base.B2i32(R == 3082)
	goto aK
aL:
	if aF|S&255 == 0 {
		aJ = R
		goto aQ
	}
	cu = base.B2i32(S&255 == 0)
	if S&255 == 0 {
		ae = cu
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if aG != 0 {
		ae = aG
		goto f
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = T
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(T)
	cv = *(*int32)(unsafe.Add(a, uint32(f)+328))
	aH = cv - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = aH
	if aH == T {
		goto aT
	}
	ad = T
aU:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(ad)
	ae = ad
f:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	af = ae
	goto aM
aT:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	ad = cw
	goto aU
aN:
	m.StepsLeft = b - 1
	Fn1725(m, f, 7)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aS
	}
	goto aO
aP:
	ag = 7
	goto d
aR:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+72))
	ag = aJ & cB
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ah
	goto c
ax:
	m.G0 = A + 16
	goto ay
}
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	at = n
	a3 = n
	C = ai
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
	q = au
	k = C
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
	S = be
	aI = k
	aJ = t
	aK = u
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
	aw = R
	ax = S
	aL = aI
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
	X = ax
	al = aL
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
	at = bS
	a3 = bT
	C = c2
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
		X = at
		al = C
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
		X = O
		al = C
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
	b9 = *(*int32)(unsafe.Add(a, _consts[43]))
	y = b9
	q = b8
	k = ak
	t = bC
	u = bB
	goto o
J:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = b7
	S = au
	aI = C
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
		ax = q
		aL = k
		aM = t
		aN = u
		goto c
	}
	av = Q
	goto s
N:
	m.StepsLeft = b - 1
	cc = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ac = h
		ad = j
		ae = e
		af = y
		ag = q
		ao = k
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
	cg = Fn1665(m, q, k)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ch = m.G1
	if ch == bd {
		ac = h
		ad = j
		ae = e
		af = av
		ag = q
		ao = k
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
		ax = cj
		aL = k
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
	X = bg
	al = aI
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
	cq = Fn2901(m, cp, bi, bj, i)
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
	az = X
	aO = al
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
	s = az
	l = aO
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
	aH = s
	aY = aW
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
		aH = az
		aY = aO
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
	s = cv
	l = bD
	F = c6
	v = c7
	G = bE
	goto X
Y:
	if aC != 0 {
		cz = *(*int32)(unsafe.Add(a, uint32(f)+16))
		cA = *(*int32)(unsafe.Add(a, _consts[43]))
		z = cz
		A = cA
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
	cD = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ac = Z
		ad = f
		ae = z
		af = A
		ag = s
		ao = l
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
	cJ = Fn1665(m, z, I)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ac = Z
		ad = f
		ae = z
		af = aD
		ag = s
		ao = H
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
	aH = s
	aY = aV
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
	bA = Fn2901(m, cQ, by, bz, i)
	a = m.M
	b = m.StepsLeft
	cR = base.B2i32(bA == 0)
	if bA == 0 {
		bn = cR
		bo = by
		bp = bz
		Y = aG
		az = aH
		aO = aY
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
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, b6, b7, b8, b9, ca, y, cb, cc, cd, ce, cf, n, l, E, aX int32
	var aY, cg, ch, ci, cj, ck, cl, cm, d, cn, aZ, c, af, co, cp, a0 int32
	var a1, cq, a2, z, a3, a4, ag, a5, a6, cr, a7, ah, ai, cs, a8, ct int32
	var cu, aj, cv, a9, A, o, cw, cx, F, cy, cz, ba, cA, f, cB, cC int32
	var cD, bb, cE, G, cF, bc, cG, cH, cI, cJ, cK, ak, cL, cM, cN, al int32
	var B, am, cO, cP, cQ, cR, cS, cT, cU, an, cV, cW, H, cX, bd, be int32
	var cY, cZ, I, c0, c1, ao, c2, c3, bf, c4, bg, c5, bh, bi, bj, c6 int32
	var c7, c8, c9, da, db, ap, dc, dd, de, bk, df, bl, dg, bm, J, e int32
	var dh, di, bn, dj, s, bo, K, dk, aq, dl, dm, dn, do, dp, ar, dq int32
	var dr, ds, t, bp, as, dt, du, dv, dw, dx, dy, dz, at, dA, L, dB int32
	var bq, au, br, bs, av, aw, dC, bt, dD, dE, ax, dF, u, bu, dG, v int32
	var ay, dH, dI, dJ, dK, bv, dL, bw, N, dM, bx, by, bz, bA, dN, dO int32
	var dP, dQ, dR, dS, az, dT, dU, dV, O, dW, aA, dX, P, Q, dY, aB int32
	var dZ, d0, d1, d2, d3, R, d4, d5, d6, aC, bB, bC, d7, d8, d9, ea int32
	var eb, ec, ed, aD, ee, ef, aE, bD, eg, S, T, aF, eh, bE, ei, ej int32
	var p, ek, aG, el, em, en, bF, eo, ep, bG, bH, bI, eq, er, es, et int32
	var eu, ev, U, ew, ex, ey, bJ, ez, aH, eA, V, W, eB, aI, eC, eD int32
	var eE, eF, eG, aJ, eH, eI, eJ, k, bK, bL, eK, eL, eM, eN, eO, eP int32
	var eQ, aK, eR, bM, r, aL, eS, eT, eU, bN, bO, aM, eV, bP, eW, eX int32
	var aN, eY, bQ, C, eZ, e0, X, aO, e1, e2, bR, e3, bS, aP, e4, bT int32
	var bU, bV, bW, e5, e6, e7, e8, e9, fa, aQ, fb, fc, fd, bX, fe, aR int32
	var ff, Y, Z, fg, fh, fi, aS, fj, aa, w, fk, fl, ab, fm, bY, fn int32
	var fo, bZ, x, q, fp, fq, fr, ac, fs, ft, fu, ad, fv, fw, aT, fx int32
	var fy, b0, fz, fA, aU, b1, b2, fB, b3, fC, fD, fE, b4, fF, fG, fH int32
	var g, h, i, j, fI, fJ, fK, fL, fM, fN, D, fO, fP, fQ int32
	var aV, fR, fS, b5, fT, aW float64
	_, _, _ = cC, fC, fF
	ae = 0
	b6 = m.G1
	if b6 == 2 {
		goto t
	}
	n = l0
	l = l1
	E = l2
	aX = ae
	aY = ae
u:
	cg = m.G1
	if cg == 2 {
		goto v
	}
	d = ae
w:
	cn = m.G1
	if cn == 0 {
		goto x
	}
	c = aX
	af = aY
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	ai = af
A:
	cs = m.G1
	a8 = 0
	if base.B2i32(cs == a8)|base.B2i32(d == a8) != 0 {
		goto B
	}
	aj = c
C:
	cv = m.G1
	if cv != 0 {
		goto D
	}
	a9 = base.B2i32(aj == 0)
E:
	A = ai
	o = a9
b:
	cw = m.G1
	if cw == 0 {
		goto F
	}
	F = A
G:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	f = F
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
K:
	if o != 0 {
		goto L
	}
	bb = 16957459
M:
	cE = m.G1
	if cE != 0 {
		goto N
	}
	G = bb
O:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
	bl = G
Q:
	dg = m.G1
	if dg == 0 {
		goto R
	}
	J = n
	e = bl
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	K = J
U:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	aA = e
W:
	dX = m.G1
	if dX == 0 {
		x = K
		q = aA
		goto c
	}
	P = K
	Q = aA
X:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	aH = Q
Z:
	eA = m.G1
	if eA == 0 {
		x = P
		q = aH
		goto c
	}
	V = P
	W = aH
aa:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
	aR = W
ac:
	ff = m.G1
	if ff == 0 {
		x = V
		q = aR
		goto c
	}
	Y = V
	Z = aR
ad:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	aS = Z
af:
	fj = m.G1
	if fj == 0 {
		x = Y
		q = aS
		goto c
	}
	aa = Y
	w = aS
g:
	fk = m.G1
	if fk == 0 {
		goto ag
	}
	ab = aa
ah:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
	bZ = w
aj:
	x = ab
	q = bZ
c:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 9) != 0 {
		goto ak
	}
	ac = x
al:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
	ad = ac
an:
	fv = m.G1
	fw = m.G1
	if fw != 0 {
		goto ao
	}
	aT = l + 16
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if fx&32 != 0 {
		goto ap
	}
	b0 = aT
aq:
	fz = *(*int32)(unsafe.Add(a, uint32(l+12)))
	fA = int32(*(*int8)(unsafe.Add(a, uint32(b0+fz-1))))
	aU = aT
	b1 = base.B2i32(4294967285 < uint32(fA-58))
ar:
	if b1 != 0 {
		goto as
	}
	b2 = 1
at:
	if b2 != 0 {
		goto au
	}
av:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 12) != 0 {
		goto aw
	}
ax:
	fH = m.G1
	if fH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = cb
	l = cf
	E = cc
	aX = cd
	aY = ce
	goto u
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = j
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	m.StepsLeft = b
	return 0
v:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	d = cm
	goto w
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	c = aZ
	af = base.B2i32(aZ == 0)
	goto y
z:
	if af != 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if cp&31 == 4 {
		aV = *(*float64)(unsafe.Add(a, uint32(c+12)))
		a0 = base.B2i32(0 <= base.I64_reinterpret_f64(aV))
		A = a0
		o = base.F64_ne(aV, aV) | a0
		goto b
	}
j:
	a1 = c & 1
	if a1 == 0 {
		goto az
	}
	a3 = a1
	a4 = int32(uint32(c) >> 31)
aA:
	A = a3
	o = a4 ^ 1
	goto b
h:
	ai = ah
	goto A
aB:
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a5 = 0
	a6 = base.B2i32(ag&1 == a5)
	if a6 == a5 {
		goto aC
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	a7 = base.B2i32(cr&32 == 0)
aD:
	A = a6
	o = a7 ^ 1
	goto b
aE:
	fR = *(*float64)(unsafe.Add(a, uint32(c+12)))
	A = z
	o = base.B2i32(base.F64_lt(fR, float64(0)) == 0)
	goto b
aF:
	a3 = z
	a4 = base.B2i32(z&8192 == 0)
	goto aA
az:
	cq = base.B2i32(c == 0)
	if c == 0 {
		ah = cq
		goto h
	}
	a2 = c & 2
	if a2 != 0 {
		ah = a2
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z&31 - 4 {
	case 0:
		goto aE
	default:
		ah = z
		goto h
	case 6:
		goto aF
	case 11:
		goto aB
	}
aC:
	a7 = int32(uint32(ag) >> 31)
	goto aD
B:
	m.StepsLeft = b - 1
	ct = Fn5874(m, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = n
		h = c
		i = ai
		j = 0
		goto a
	}
	aj = ct
	goto C
D:
	a9 = aj
	goto E
F:
	cx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	F = cx
	goto G
H:
	m.StepsLeft = b - 1
	cz = m.T0[E].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cA = m.G1
	if cA == ba {
		g = n
		h = o
		i = F
		j = ba
		goto a
	}
	f = cz
	goto I
J:
	m.StepsLeft = b - 1
	cC = Fn7629(m, l, f)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = n
		h = o
		i = f
		j = 2
		goto a
	}
	goto K
L:
	bb = 16957529
	goto M
N:
	G = o
	goto O
P:
	bc = 0
	cG = m.G1
	if cG == 2 {
		goto aG
	}
	al = l
	B = G
	am = bc
aH:
	cO = m.G1
	if cO == 2 {
		goto aI
	}
	an = bc
aJ:
	cV = m.G1
	if cV == 0 {
		goto aK
	}
	H = al
aL:
	cX = m.G1
	bd = 0
	if base.B2i32(cX == bd)|base.B2i32(an == bd) != 0 {
		goto aM
	}
aN:
	cZ = m.G1
	if cZ == 0 {
		goto aO
	}
	I = H
aP:
	c0 = m.G1
	if c0 == 0 {
		goto aQ
	}
	ao = am
aR:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(an == 1) != 0 {
		goto aS
	}
	bg = I
aT:
	c5 = m.G1
	if c5 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	df = m.G1
	if df == 1 {
		g = n
		h = G
		i = f
		j = 3
		goto a
	}
	bl = bk
	goto Q
aG:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = cL
	B = cM
	am = cN
	goto aH
l:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bj
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bh
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bi
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	bk = 0
	goto k
aI:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	an = cU
	goto aJ
aK:
	if B != 0 {
		I = al
		goto aP
	}
	cW = *(*int32)(unsafe.Add(a, _consts[15]))
	H = cW
	goto aL
aM:
	be = 0
	m.StepsLeft = b - 1
	Fn3986(m, H, 16845204, be)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bh = H
		bi = am
		bj = be
		goto l
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	c1 = Fn9833(m, B)
	a = m.M
	b = m.StepsLeft
	ao = c1
	goto aR
aS:
	m.StepsLeft = b - 1
	c3 = Fn7558(m, I, B, ao)
	a = m.M
	b = m.StepsLeft
	bf = 1
	c4 = m.G1
	if c4 == bf {
		bh = I
		bi = ao
		bj = bf
		goto l
	}
	bg = c3
	goto aT
aU:
	bk = bg
	goto k
R:
	bm = *(*int32)(unsafe.Add(a, uint32(n+16)))
	J = bm & 1
	e = bm
	goto S
T:
	if J != 0 {
		bo = J
		goto aV
	}
	di = base.B2i32(e == 0)
	if e == 0 {
		aa = di
		w = e
		goto g
	}
	bn = e & 2
	if bn != 0 {
		aa = bn
		w = e
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	s = dj&31 - 4
	switch s {
	case 0:
		P = s
		Q = e
		goto X
	default:
		aa = s
		w = e
		goto g
	case 6:
		bo = s
	case 10:
		Y = s
		Z = e
		goto ad
	case 11:
		V = s
		W = e
		goto aa
	}
aV:
	K = bo
	goto U
V:
	aq = 0
	dl = m.G1
	if dl == 2 {
		goto aW
	}
	t = e
	bp = aq
	as = aq
aX:
	dt = m.G1
	if dt == 2 {
		goto aY
	}
	at = aq
aZ:
	dA = m.G1
	if dA != 0 {
		goto a0
	}
	L = base.B2i32(t&1 == 0)
a1:
	dB = m.G1
	if dB == 0 {
		goto a2
	}
	av = t
	aw = L
a3:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(at == bt) != 0 {
		goto a4
	}
	ax = av
a5:
	dF = m.G1
	if dF == 0 {
		goto a6
	}
	u = ax
	bu = aw
a7:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	v = bu
	ay = as
a9:
	dH = m.G1
	if dH == 0 {
		goto ba
	}
bb:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(at == 1) != 0 {
		goto bc
	}
	bw = v
bd:
	N = bw
i:
	dM = m.G1
	if dM == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dW = m.G1
	if dW == 1 {
		g = K
		h = e
		i = f
		j = 4
		goto a
	}
	aA = O
	goto W
aW:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	dr = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	t = dq
	bp = ds
	as = dr
	goto aX
m:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bA
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bz
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 12
	O = 0
	goto d
aY:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	at = dz
	goto aZ
a0:
	L = bp
	goto a1
a2:
	if L != 0 {
		u = t
		bu = L
		goto a7
	}
	bq = t >> 31
	au = t>>1 ^ bq - bq
	br = base.B2i32(1073741823 < uint32(au))
	if br != 0 {
		av = au
		aw = br
		goto a3
	}
	bs = 1
	O = au<<(uint(bs)%32) | bs
	goto d
a4:
	m.StepsLeft = b - 1
	dD = Fn3262(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bx = av
		by = aw
		bz = as
		bA = 0
		goto m
	}
	ax = dD
	goto a5
a6:
	O = ax
	goto d
a8:
	v = 2
	ay = base.B2i32(u == 0)
	goto a9
ba:
	if ay != 0 {
		N = v
		goto i
	}
	if u&2 != 0 {
		N = v
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)))
	if dI&31 != 10 {
		N = v
		goto i
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	dK = Fn3332(m, u)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dL = m.G1
	if dL == bv {
		bx = u
		by = v
		bz = ay
		bA = bv
		goto m
	}
	bw = dK
	goto bd
be:
	O = N
	goto d
Y:
	aB = 0
	dZ = m.G1
	if dZ == 2 {
		goto bf
	}
	aC = Q
	bB = aB
	bC = aB
	b5 = float64(0)
bg:
	d7 = m.G1
	if d7 == 2 {
		goto bh
	}
	aD = aB
bi:
	ee = m.G1
	if ee == 0 {
		goto bj
	}
	S = aC
	T = bB
	aF = bC
	aW = b5
bk:
	eh = m.G1
	bE = 0
	if base.B2i32(eh == bE)|base.B2i32(aD == bE) != 0 {
		goto bl
	}
	p = S
bm:
	ek = m.G1
	if ek == 0 {
		goto bn
	}
	aG = T
bo:
	el = m.G1
	if el == 0 {
		goto bp
	}
bq:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(aD == 1) != 0 {
		goto br
	}
e:
	ep = m.G1
	if ep == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ez = m.G1
	if ez == 1 {
		g = P
		h = Q
		i = f
		j = 5
		goto a
	}
	aH = bJ
	goto Z
bf:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 20
	d3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	fS = *(*float64)(unsafe.Add(a, uint32(R)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aC = d4
	bB = d6
	bC = d5
	b5 = fS
	goto bg
o:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bI
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bG
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aF
	*(*float64)(unsafe.Add(a, uint32(U)+12)) = aW
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	bJ = 0
	goto n
bh:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aD = ed
	goto bi
bj:
	ef = m.G0
	aE = ef - 16
	m.G0 = aE
	fT = *(*float64)(unsafe.Add(a, uint32(aC+12)))
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bD
	eg = *(*int32)(unsafe.Add(a, _consts[44]))
	S = bD
	T = eg
	aF = aE
	aW = fT
	goto bk
bl:
	m.StepsLeft = b - 1
	ei = Fn4455(m, S, T, 4, 20)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bG = S
		bH = T
		bI = 0
		goto o
	}
	p = ei
	goto bm
bn:
	*(*float64)(unsafe.Add(a, uint32(p+12))) = base.F64_abs(aW)
	aG = base.B2i32(p == 0)
	goto bo
bp:
	if aG != 0 {
		goto e
	}
	if p&3 != 0 {
		goto e
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if em&8 != 0 {
		goto e
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn8424(m, p)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eo = m.G1
	if eo == bF {
		bG = p
		bH = aG
		bI = bF
		goto o
	}
	goto e
bs:
	m.G0 = aF + 16
	bJ = p
	goto n
ab:
	aI = 0
	eC = m.G1
	if eC == 2 {
		goto bt
	}
	k = W
	bK = aI
	bL = aI
bu:
	eK = m.G1
	if eK == 2 {
		goto bv
	}
	aK = aI
bw:
	eR = m.G1
	if eR == 0 {
		goto bx
	}
	r = bK
	aL = bL
by:
	eS = m.G1
	if eS == 0 {
		goto bz
	}
	aM = aL
bA:
	eV = m.G1
	bP = 0
	if base.B2i32(eV == bP)|base.B2i32(aK == bP) != 0 {
		goto bB
	}
	aN = aM
bC:
	eY = m.G1
	if eY == 0 {
		goto bD
	}
	X = k
	aO = r
bE:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aK == 1) != 0 {
		goto bF
	}
	bS = X
bG:
	aP = bS
p:
	e4 = m.G1
	if e4 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fe = m.G1
	if fe == 1 {
		g = V
		h = W
		i = f
		j = 6
		goto a
	}
	aR = bX
	goto ac
bt:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	k = eH
	bK = eI
	bL = eJ
	goto bu
r:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bW
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bT
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bV
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bX = 0
	goto q
bv:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aK = eQ
	goto bw
bx:
	bM = *(*int32)(unsafe.Add(a, uint32(k+12)))
	r = bM
	aL = base.B2i32(bM&1 == 0)
	goto by
bz:
	if aL == 0 {
		goto bI
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bN = eU & 32
	if bN != 0 {
		aP = k
		goto p
	}
	bO = bN
bJ:
	aM = bO
	goto bA
bI:
	eT = base.B2i32(r < 0)
	if r < 0 {
		bO = eT
		goto bJ
	}
	aP = k
	goto p
bB:
	m.StepsLeft = b - 1
	eW = Fn5957(m, r)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bT = k
		bU = r
		bV = aM
		bW = 0
		goto r
	}
	aN = eW
	goto bC
bD:
	if k == 0 {
		goto s
	}
	if k&3 != 0 {
		goto s
	}
	C = k + 4
f:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	e0 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	X = e0
	aO = eZ
	goto bE
s:
	switch k {
	case 0:
		C = 18723716
		goto f
	default:
	case 2:
		goto bK
	case 6:
		goto bL
	}
	if k&1 != 0 {
		goto bM
	}
	bQ = 18725212
bN:
	C = bQ
	goto f
bL:
	C = 18723712
	goto f
bK:
	C = 18723708
	goto f
bM:
	bQ = 18723644
	goto bN
bF:
	m.StepsLeft = b - 1
	e2 = Fn6865(m, aO, aN, X)
	a = m.M
	b = m.StepsLeft
	bR = 1
	e3 = m.G1
	if e3 == bR {
		bT = X
		bU = aO
		bV = aN
		bW = bR
		goto r
	}
	bS = e2
	goto bG
bH:
	bX = aP
	goto q
ae:
	m.StepsLeft = b - 1
	fh = Fn3501(m, Z)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		g = Y
		h = Z
		i = f
		j = 7
		goto a
	}
	aS = fh
	goto af
ag:
	fl = *(*int32)(unsafe.Add(a, _consts[45]))
	ab = fl
	goto ah
ai:
	bY = 0
	m.StepsLeft = b - 1
	fn = Fn8618(m, w, ab, bY, bY)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = ab
		h = w
		i = f
		j = 8
		goto a
	}
	bZ = fn
	goto aj
ak:
	m.StepsLeft = b - 1
	fq = m.T0[E].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = x
		h = q
		i = f
		j = 9
		goto a
	}
	ac = fq
	goto al
am:
	m.StepsLeft = b - 1
	ft = Fn7629(m, l, ac)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		g = ac
		h = q
		i = f
		j = 10
		goto a
	}
	ad = ft
	goto an
ao:
	aU = q
	b1 = ad
	goto ar
ap:
	fy = *(*int32)(unsafe.Add(a, uint32(aT)))
	b0 = fy
	goto aq
as:
	b2 = fv
	goto at
au:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 11) != 0 {
		goto bO
	}
bP:
	goto av
bO:
	b3 = 1
	m.StepsLeft = b - 1
	fC = Fn7558(m, l, 16957583, b3)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == b3 {
		g = ad
		h = aU
		i = f
		j = 11
		goto a
	}
	goto bP
aw:
	b4 = 1
	m.StepsLeft = b - 1
	fF = Fn7558(m, l, 16855644, b4)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == b4 {
		g = ad
		h = aU
		i = f
		j = 12
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b
	return l
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d9, ea, eb, ec, ed, d, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, A, B, h, ay, b8, N, C, D, E, F, G, H, eq int32
	var er, es, et, eu, ev, ew, i, ex, az, ey, ez, b9, a6, ca, eA, eB int32
	var aA, eC, eD, a7, cb, eE, cc, eF, eG, aB, cd, ce, cf, eH, cg, ch int32
	var aC, a8, eI, ci, cj, eJ, eK, eL, eM, eN, O, eO, eP, eQ, eR, eS int32
	var eT, aD, a9, ba, bb, bc, ck, eU, eV, eW, eX, eY, eZ, e0, cl, e1 int32
	var e2, bd, e3, cm, e4, e5, cn, e6, e7, e8, e9, fa, fb, fc, P, fd int32
	var fe, ff, co, fg, be, fh, bf, cp, ae, fi, aE, af, fj, ag, fk, ah int32
	var ai, fl, fm, fn, cq, fo, cr, aj, fp, fq, ak, Q, R, fr, S, fs int32
	var ft, fu, fv, fw, al, fx, fy, fz, fA, fB, cs, ct, cu, bg, aF, fC int32
	var fD, fE, fF, fG, fH, fI, aG, fJ, fK, cv, fL, fM, am, aH, aI, fN int32
	var cw, fO, cx, fP, fQ, bh, fR, aJ, fS, cy, aK, fT, fU, cz, fV, an int32
	var fW, cA, cB, bi, bj, fX, fY, fZ, cC, f0, cD, f1, bk, bl, bm, bn int32
	var f2, f3, f4, f5, f6, f7, ao, f8, f9, ga, cE, gb, c, gc, cF, bo int32
	var gd, aL, ge, gf, gg, gh, gi, T, gj, gk, gl, gm, gn, gp, bp, aM int32
	var bq, ap, br, cG, gq, gr, gs, gt, gu, gv, gw, bs, gx, gy, I, bt int32
	var aN, bu, aq, gz, cH, bv, gA, cI, cJ, gB, gC, bw, gD, cK, bx, by int32
	var gE, gF, cL, gG, cM, gH, cN, cO, cP, cQ, gI, gJ, gK, gL, gM, gN int32
	var U, gO, gP, gQ, cR, gR, cS, gS, cT, cU, cV, cW, cX, gT, cY, aO int32
	var cZ, c0, V, W, X, Y, bz, aP, c1, J, bA, c2, c3, gU, c4, c5 int32
	var aQ, gV, bB, c6, aR, c7, c8, c9, K, da, Z, db, L, dc, dd, gW int32
	var gX, gY, de, bC, df, dg, gZ, bD, aS, g, k, l, g0, dh, g1, aa int32
	var g2, g3, g4, g5, g6, aT, g7, g8, g9, ha, bE, di, dj, dk, hb, hc int32
	var hd, he, hf, hg, hh, bF, hi, hj, dl, aU, bG, hk, dm, dn, do, ab int32
	var ac, dp, bH, aV, dq, hl, dr, hm, bI, ds, aW, ar, bJ, bK, as, at int32
	var bL, bM, hn, dt, du, ho, hp, aX, dv, hq, bN, hr, aY, bO, hs, ht int32
	var dw, hu, dx, dy, dz, hv, hw, hx, hy, hz, hA, aZ, hB, hC, hD, dA int32
	var hE, bP, hF, bQ, hG, a0, hH, hI, dB, hJ, a1, hK, hL, hM, bR, hN int32
	var bS, hO, j, hP, hQ, hR, hS, hT, au, hU, hV, hW, hX, hY, bT, bU int32
	var dC, dD, dE, hZ, h0, h1, h2, h3, h4, h5, bV, h6, h7, dF, bW, bX int32
	var h8, dG, dH, dI, dJ, ad, bY, bZ, b0, dK, h9, dL, ia, b1, dM, a2 int32
	var b2, b3, av, b4, ib, dN, dO, ic, id, a3, ie, a4, ig, dP, ih, dQ int32
	var ii, dR, dS, ij, ik, il, im, in, io, aw, ip, iq, ir, dT, is, dU int32
	var ax, it, dV, b5, b6, dW, iu, a5, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, iv, d8, iw, ix, b7, iy, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, iz, iA, iB, iC, iD, iE, e, iF, iG, iH int32
	f = 0
	d9 = m.G1
	if d9 == 2 {
		goto q
	}
	A = l0
	B = l1
	h = l2
	ay = f
	b8 = f
	N = f
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
r:
	eq = m.G1
	if eq == 2 {
		goto s
	}
	i = f
t:
	ex = m.G1
	if ex != 0 {
		goto u
	}
	az = base.B2i32(2 <= uint32(A))
v:
	ey = m.G1
	if ey == 0 {
		goto w
	}
	aA = az
x:
	eC = m.G1
	if eC == 0 {
		goto y
	}
	aC = ay
	a8 = aA
z:
	eI = m.G1
	ci = 0
	if base.B2i32(eI == ci)|base.B2i32(i == ci) != 0 {
		goto A
	}
	be = A
B:
	fh = m.G1
	if fh == 0 {
		b7 = be
		goto f
	}
	bf = be
	cp = aC
	ae = a8
C:
	fi = m.G1
	if fi == 0 {
		goto D
	}
	aE = bf
	af = cp
E:
	fj = m.G1
	if fj == 0 {
		goto F
	}
	ah = aE
	ai = B
G:
	fl = m.G1
	if fl|ai == 0 {
		aj = ah >> 1
		goto H
	}
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	cr = af
J:
	aj = cr
H:
	fp = m.G1
	if fp == 0 {
		goto K
	}
	ak = ah
	Q = ai
	R = aj
d:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	c = N
M:
	gc = m.G1
	if gc == 0 {
		goto N
	}
	bo = ak
O:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	cS = bo
Q:
	gS = m.G1
	if gS == 0 {
		goto R
	}
	cZ = cS
	c0 = Q
	V = C
	W = D
	X = E
	Y = F
S:
	bz = cZ
	aP = c0
	c1 = h
	J = R
	bA = ae
	c2 = G
	c3 = H
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = m.G1
	if gU == 0 {
		goto T
	}
	c7 = bz
	c8 = aP
	c9 = J
	K = bA
U:
	da = c7
	Z = c8
	db = c1
	L = c9
	dc = c2
	dd = c3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = m.G1
	if gW == 0 {
		goto W
	}
	aS = da
	g = db
	k = dc
	l = dd
X:
	g0 = m.G1
	dh = 0
	if l&base.B2i32(g0 == dh) == dh {
		goto Y
	}
	bQ = aS
Z:
	hG = m.G1
	if hG != 0 {
		goto aa
	}
	a0 = base.B2i32(bQ != 1)
ab:
	hH = m.G1
	if hH == 0 {
		goto ac
	}
	a1 = a0
ad:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	bR = a1
af:
	hN = m.G1
	if hN == 0 {
		ax = bR
		goto h
	}
	bS = bR
ag:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(i == 6) != 0 {
		goto ah
	}
	dU = bS
ai:
	ax = dU
h:
	it = m.G1
	if it == 0 {
		goto aj
	}
	b6 = Z
	dW = L
ak:
	iu = m.G1
	if iu == 0 {
		goto al
	}
	a5 = ax
	dX = b6
	dY = g
	dZ = dW
	d0 = K
	d1 = c
	d2 = V
	d3 = W
	d4 = X
	d5 = Y
	d6 = k
	d7 = l
am:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(i == 7) != 0 {
		goto an
	}
ao:
	ix = m.G1
	if ix == 0 {
		goto ap
	}
	b7 = a5
f:
	iy = m.G1
	if iy == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 48
	ed = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+28))
	el = *(*int32)(unsafe.Add(a, uint32(d)+32))
	em = *(*int32)(unsafe.Add(a, uint32(d)+36))
	en = *(*int32)(unsafe.Add(a, uint32(d)+40))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = ee
	B = ep
	h = ef
	ay = eg
	b8 = eh
	N = ei
	C = ej
	D = ek
	E = el
	F = em
	G = en
	H = eo
	goto r
a:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = z
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iE)))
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
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 48
	m.StepsLeft = b
	return 0
s:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	i = ew
	goto t
u:
	az = b8
	goto v
w:
	if az != 0 {
		a5 = A
		dX = B
		dY = h
		dZ = ay
		d0 = az
		d1 = N
		d2 = C
		d3 = D
		d4 = E
		d5 = F
		d6 = G
		d7 = H
		goto am
	}
	ez = m.G0
	b9 = 16
	a6 = ez - b9
	m.G0 = a6
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ca
	eA = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	m.StepsLeft = b - 1
	eB = Fn8581(m, eA)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + b9
	aA = base.B2i32(eB != 0)
	goto x
y:
	if aA != 0 {
		bf = A
		cp = ay
		ae = aA
		goto C
	}
	eD = m.G0
	a7 = eD - 16
	m.G0 = a7
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cb
	eE = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	cc = Fn8598(m, eE)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto ar
	}
	aB = 0
as:
	m.G0 = a7 + 16
	cd = 0
	ce = base.B2i32(aB&1 == cd)
	if ce == cd {
		goto at
	}
	m.StepsLeft = b - 1
	eH = Fn7938(m, aB)
	a = m.M
	b = m.StepsLeft
	cg = ce
	ch = eH
au:
	aC = ch
	a8 = cg
	goto z
ar:
	eF = *(*int32)(unsafe.Add(a, uint32(cc+8)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+32)))
	aB = eG
	goto as
at:
	cf = aB << 8
	cg = cf
	ch = cf | 14
	goto au
A:
	cj = 0
	eJ = m.G1
	if eJ == 2 {
		goto av
	}
	aD = h
	a9 = aC
	ba = A
	bb = B
	bc = 2026
	ck = cj
aw:
	eU = m.G1
	if eU == 2 {
		goto ax
	}
	cl = cj
ay:
	e1 = m.G1
	if e1 == 0 {
		goto az
	}
	bd = ck
aA:
	e3 = m.G1
	cm = 0
	if base.B2i32(e3 == cm)|base.B2i32(cl == cm) != 0 {
		goto aB
	}
	cn = aD
aC:
	e6 = m.G1
	if e6 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fg = m.G1
	if fg == 1 {
		n = A
		o = B
		p = h
		q = aC
		r = a8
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
	be = co
	goto B
av:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 24
	eN = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	eP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(O)+20))
	aD = eO
	a9 = eP
	ba = eQ
	bb = eR
	bc = eS
	ck = eT
	goto aw
aE:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aD
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bd
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 24
	co = 0
	goto i
ax:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cl = e0
	goto ay
az:
	m.StepsLeft = b - 1
	e2 = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	bd = e2
	goto aA
aB:
	m.StepsLeft = b - 1
	e4 = Fn3836(m, aD, a9, ba, bb, bc, bd)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto aE
	}
	cn = e4
	goto aC
aD:
	co = cn
	goto i
D:
	aE = base.B2i32(bf == 0)
	af = -1
	goto E
F:
	if aE != 0 {
		ak = aE
		Q = B
		R = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	fk = base.B2i32(ag == 2)
	if ag == 2 {
		ak = ag
		Q = fk
		R = af
		goto d
	}
	ah = ag
	ai = base.B2i32(ag&1 == 0)
	goto G
I:
	m.StepsLeft = b - 1
	fn = Fn5894(m, ah)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fo = m.G1
	if fo == cq {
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
		z = cq
		goto a
	}
	cr = fn
	goto J
K:
	fq = base.B2i32(0 < aj)
	if 0 < aj {
		ak = fq
		Q = ai
		R = aj
		goto d
	}
	m.StepsLeft = b
	return 2
L:
	S = 0
	fs = m.G1
	if fs == 2 {
		goto aF
	}
	cs = S
	ct = S
	cu = S
	bg = S
	aF = S
aG:
	fC = m.G1
	if fC == 2 {
		goto aH
	}
	aG = S
aI:
	fJ = m.G1
	if fJ == 0 {
		goto aJ
	}
	am = cs
	aH = ct
	aI = cu
aK:
	fN = m.G1
	if aH != 0 {
		goto aL
	}
	cw = 1
aM:
	if cw != 0 {
		goto aN
	}
	aJ = am
aO:
	fS = m.G1
	if fS == 0 {
		goto aP
	}
	aK = aH
aQ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aG == 1) != 0 {
		goto aR
	}
	an = aJ
aS:
	fW = m.G1
	if fW == 0 {
		goto aT
	}
	bi = aK
	bj = aF
aU:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aG == 2) != 0 {
		goto aV
	}
	cC = bg
aW:
	f0 = m.G1
	if f0 == 0 {
		goto aX
	}
aY:
	cD = an
aZ:
	f1 = m.G1
	if f1 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gb = m.G1
	if gb == 1 {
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
	c = cE
	goto M
aF:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 20
	fw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(al)))
	fy = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(al)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(al)+16))
	cs = fx
	ct = fy
	cu = fz
	bg = fB
	aF = fA
	goto aG
e:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = bn
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bg
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 20
	cE = 0
	goto j
aH:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aG = fI
	goto aI
aJ:
	fK = m.G0
	cv = fK - 16
	m.G0 = cv
	fL = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	fM = Fn4572(m, 24)
	a = m.M
	b = m.StepsLeft
	am = fL
	aH = base.B2i32(fM == 0)
	aI = cv
	goto aK
aL:
	cw = fN
	goto aM
aN:
	fO = m.G1
	cx = 0
	if base.B2i32(fO == cx)|base.B2i32(aG == cx) != 0 {
		goto a1
	}
	bh = am
a2:
	fR = m.G1
	if fR == 0 {
		cD = bh
		goto aZ
	}
	aJ = bh
	goto aO
a1:
	m.StepsLeft = b - 1
	fP = Fn4456(m, am, 8199, 24)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bk = am
		bl = aH
		bm = aF
		bn = 0
		goto e
	}
	bh = fP
	goto a2
aP:
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cy
	aK = cy
	goto aQ
aR:
	m.StepsLeft = b - 1
	fU = Fn4455(m, aK, aJ, 7, 24)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fV = m.G1
	if fV == cz {
		bk = aJ
		bl = aK
		bm = aF
		bn = cz
		goto e
	}
	an = fU
	goto aS
aT:
	cA = an + 20
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = an + 12
	*(*int64)(unsafe.Add(a, uint32(cB))) = 0
	bi = cA
	bj = cB
	goto aU
aV:
	m.StepsLeft = b - 1
	fY = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		bk = an
		bl = bi
		bm = bj
		bn = 2
		goto e
	}
	cC = fY
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = cC
	goto aY
a0:
	m.G0 = aI + 16
	cE = cD
	goto j
N:
	cF = c + 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	bo = cF
	goto O
P:
	aL = 0
	ge = m.G1
	if ge == 2 {
		goto a3
	}
	bp = h
	aM = 3169
	bq = aL
	ap = 2027
	br = c
	cG = aL
a4:
	gq = m.G1
	if gq == 2 {
		goto a5
	}
	bs = aL
a6:
	gx = m.G1
	if gx == 0 {
		goto a7
	}
	aN = bp
	bu = bq
	aq = cG
a8:
	gz = m.G1
	if aN != 0 {
		goto a9
	}
	cH = 1
ba:
	bv = 0
	gA = m.G1
	if base.B2i32(gA == bv)|base.B2i32(bs == bv) != 0 {
		goto bb
	}
	cI = bv
bc:
	if cI != 0 {
		goto bd
	}
	bw = bu
be:
	gD = m.G1
	if gD == 0 {
		goto bf
	}
	bx = aN
	by = aM
bg:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(bs == 1) != 0 {
		goto bh
	}
	cM = ap
bi:
	gH = m.G1
	if gH == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gR = m.G1
	if gR == 1 {
		n = bo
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
	cS = cR
	goto Q
a3:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 24
	gi = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(T)))
	gk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(T)+20))
	bp = gj
	aM = gk
	bq = gl
	ap = gm
	br = gn
	cG = gp
	goto a4
l:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cQ
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cN
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = aq
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 24
	cR = 0
	goto k
a5:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bs = gw
	goto a6
a7:
	gy = m.G0
	I = gy - 32
	m.G0 = I
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bp
	aN = base.B2i32(ap == bt)
	bu = bt
	aq = I
	goto a8
a9:
	cH = gz
	goto ba
bb:
	cI = cH
	goto bc
bd:
	cJ = 0
	m.StepsLeft = b - 1
	gB = Fn6406(m, ap, br, cJ, -1)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cN = aN
		cO = aM
		cP = bu
		cQ = cJ
		goto l
	}
	bw = gB
	goto be
bf:
	cK = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = cK
	bx = aq + 8
	by = cK
	goto bg
bh:
	m.StepsLeft = b - 1
	gF = Fn8777(m, 4736, bx, bw, by)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gG = m.G1
	if gG == cL {
		cN = bx
		cO = by
		cP = bw
		cQ = cL
		goto l
	}
	cM = gF
	goto bi
bj:
	m.G0 = aq + 32
	cR = cM
	goto k
R:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = 0
	cV = base.B2i32(cT&8192 == cU)
	if cV == cU {
		goto bk
	}
	cX = c + 12
	gT = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = cX
	aO = gT
bl:
	if aO == 0 {
		goto bm
	}
	cZ = cY
	c0 = cV
	V = aO
	W = c + 12
	X = base.B2i32(aO <= 0)
	Y = c + 20
	goto S
bk:
	cW = int32(uint32(cT) >> 15)
	cY = cW
	aO = cW & 127
	goto bl
bm:
	m.StepsLeft = b
	return 2
T:
	c4 = 0
	c5 = base.B2i32(J < c4)
	if c5 == c4 {
		goto bn
	}
	bB = c5
	c6 = aP
	aR = -1
bo:
	if X != 0 {
		bz = bB
		aP = c6
		J = aR
		bA = aR
		goto g
	}
	c7 = bB
	c8 = V
	c9 = 0
	K = aR
	goto U
bn:
	aQ = 2
	gV = base.B2i32(uint32(J) < uint32(aQ))
	if uint32(J) < uint32(aQ) {
		b7 = aQ
		goto f
	}
	bB = aQ
	c6 = gV
	aR = J - 1
	goto bo
W:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gX&32 != 0 {
		goto bp
	}
	gY = *(*int32)(unsafe.Add(a, uint32(Y)))
	de = gY
bq:
	bC = *(*int32)(unsafe.Add(a, uint32(de+L)))
	df = *(*int32)(unsafe.Add(a, uint32(bC)))
	dg = df & 8192
	if dg != 0 {
		goto br
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	bD = gZ
bs:
	aS = bD
	g = bC
	k = dg
	l = base.B2i32(bD < 2)
	goto X
bp:
	de = W
	goto bq
br:
	bD = int32(uint32(df)>>15) & 127
	goto bs
Y:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 4) != 0 {
		goto bt
	}
	bP = aS
bu:
	hF = m.G1
	if hF == 0 {
		ax = bP
		goto h
	}
	bQ = bP
	goto Z
bt:
	aa = 0
	g2 = m.G1
	if g2 == 2 {
		goto bv
	}
	bE = g
	di = aa
	dj = aa
	dk = aa
bw:
	hb = m.G1
	if hb == 2 {
		goto bx
	}
	bF = aa
by:
	hi = m.G1
	if hi == 0 {
		goto bz
	}
	ab = bE
	ac = di
	dp = aa
	bH = dj
	aV = dk
	dq = aa
bA:
	hl = m.G1
	if hl == 0 {
		goto bB
	}
	bL = ab
	bM = ac
bC:
	hn = m.G1
	dt = 0
	if base.B2i32(hn == dt)|base.B2i32(bF == dt) != 0 {
		goto bD
	}
bE:
	hp = m.G1
	if hp == 0 {
		goto bF
	}
	aX = bL
	dv = bM
bG:
	hq = m.G1
	if hq != 0 {
		goto bH
	}
	bN = aV + 12
bI:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(bF == 1) != 0 {
		goto bJ
	}
	dw = aX
bK:
	hu = m.G1
	if hu == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hE = m.G1
	if hE == 1 {
		n = aS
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
	bP = dA
	goto bu
bv:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 16
	g6 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	g8 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bE = g7
	di = g8
	dj = ha
	dk = g9
	goto bw
n:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dz
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dx
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bH
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 16
	dA = 0
	goto m
bx:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bF = hh
	goto by
bz:
	hj = m.G0
	dl = 16
	aU = hj - dl
	m.G0 = aU
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bE
	hk = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(hk+dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = dn & 2147418113
	ab = dm
	ac = do
	dp = base.B2i32(do == 858980353)
	bH = bG
	aV = aU
	dq = dn
	goto bA
bB:
	if dp != 0 {
		as = ab
		at = ac
		goto b
	}
	if ac == 1145307137 {
		as = ab
		at = ac
		goto b
	}
	if dq&2 == 0 {
		goto bM
	}
	aW = ab
	ar = ac
bN:
	if ar == 858980353 {
		as = aW
		at = ar
		goto b
	}
	bJ = base.B2i32(ar == 1145307137)
	if ar == 1145307137 {
		as = aW
		at = bJ
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	if bK != 0 {
		aX = bK
		dv = bJ
		goto bG
	}
	as = bK
	at = bJ
b:
	bL = as
	bM = at
	goto bC
bM:
	dr = ab
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dr-4)))
	bI = hm & -4
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ds&2 == 0 {
		dr = bI
		goto bO
	}
	aW = bI
	ar = ds & 2147418113
	goto bN
bD:
	du = 0
	m.StepsLeft = b - 1
	Fn8607(m, 16845281, 2, du)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		dx = bL
		dy = bM
		dz = du
		goto n
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	bN = dv
	goto bI
bJ:
	aY = 1
	bO = 0
	m.StepsLeft = b - 1
	hs = Fn8769(m, bH, aX, aY, bN, bO, bO, bO, aY)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == aY {
		dx = aX
		dy = bN
		dz = aY
		goto n
	}
	dw = hs
	goto bK
bL:
	m.G0 = aV + 16
	dA = dw
	goto m
aa:
	a0 = bQ
	goto ab
ac:
	if a0 != 0 {
		bS = a0
		goto ag
	}
	if k != 0 {
		goto bP
	}
	hI = *(*int32)(unsafe.Add(a, uint32(g+20)))
	dB = hI
bQ:
	hJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	a1 = hJ
	goto ad
bP:
	dB = g + 12
	goto bQ
ae:
	m.StepsLeft = b - 1
	hL = Fn8770(m, a1)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		n = a1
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
	bR = hL
	goto af
ah:
	j = 0
	hP = m.G1
	if hP == 2 {
		goto bR
	}
	bT = j
	bU = j
	dC = j
	dD = j
	dE = j
bS:
	hZ = m.G1
	if hZ == 2 {
		goto bT
	}
	bV = j
bU:
	h6 = m.G1
	if h6 == 0 {
		goto bV
	}
	dJ = j
	ad = dC
	bY = dD
	bZ = j
	b0 = dE
	dK = j
bW:
	h9 = m.G1
	if h9 == 0 {
		goto bX
	}
	b4 = ad
bY:
	ib = m.G1
	dN = 0
	if base.B2i32(ib == dN)|base.B2i32(bV == dN) != 0 {
		goto bZ
	}
b0:
	id = m.G1
	if id == 0 {
		goto b1
	}
	a3 = b4
b2:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(bV == 1) != 0 {
		goto b3
	}
	dQ = a3
b4:
	ii = m.G1
	if ii == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	is = m.G1
	if is == 1 {
		n = bS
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
	dU = dT
	goto ai
bR:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 20
	hT = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(au)))
	hV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(au)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(au)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bT = hU
	bU = hV
	dC = hW
	dD = hY
	dE = hX
	goto bS
p:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = dS
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bT
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = bY
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 20
	dT = 0
	goto o
bT:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	bV = h5
	goto bU
bV:
	h7 = m.G0
	dF = 16
	bW = h7 - dF
	m.G0 = bW
	bX = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = bX
	h8 = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	dG = *(*int32)(unsafe.Add(a, uint32(h8+dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = dH & 2147418113
	dJ = base.B2i32(dI == 858980353)
	ad = dG
	bY = bX
	bZ = dI
	b0 = bW
	dK = dH
	goto bW
bX:
	if dJ != 0 {
		av = ad
		goto c
	}
	if bZ == 1145307137 {
		av = ad
		goto c
	}
	if dK&2 == 0 {
		goto b6
	}
	a2 = ad
	b2 = bZ
b7:
	if b2 == 858980353 {
		av = a2
		goto c
	}
	if b2 == 1145307137 {
		av = a2
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(a2-4)))
	if b3 != 0 {
		a3 = b3
		goto b2
	}
	av = b3
c:
	b4 = av
	goto bY
b6:
	dL = ad
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dL-4)))
	b1 = ia & -4
	dM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dM&2 == 0 {
		dL = b1
		goto b8
	}
	a2 = b1
	b2 = dM & 2147418113
	goto b7
bZ:
	dO = 0
	m.StepsLeft = b - 1
	Fn8607(m, 16845281, 2, dO)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		dR = b4
		dS = dO
		goto p
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	a4 = 0
	m.StepsLeft = b - 1
	ig = Fn8769(m, bY, a3, bT, bU, a4, a4, a4, a4)
	a = m.M
	b = m.StepsLeft
	dP = 1
	ih = m.G1
	if ih == dP {
		dR = a3
		dS = dP
		goto p
	}
	dQ = ig
	goto b4
b5:
	m.G0 = b0 + 16
	dT = dQ
	goto o
aj:
	dV = L + 4
	b5 = Z - 1
	if b5 != 0 {
		da = ax
		Z = b5
		db = g
		L = dV
		dc = k
		dd = l
		goto V
	}
	b6 = b5
	dW = dV
	goto ak
al:
	bz = ax
	aP = b6
	c1 = g
	J = K
	bA = K
	c2 = k
	c3 = l
	goto g
an:
	d8 = 1
	m.StepsLeft = b - 1
	Fn8594(m, a5, 0, d8)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == d8 {
		n = a5
		o = dX
		p = dY
		q = dZ
		r = d0
		s = d1
		t = d2
		u = d3
		v = d4
		w = d5
		x = d6
		y = d7
		z = 7
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b
	return b7
}
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, cC, cD, cE, cF, cG, z, cH, cI, cJ, cK, cL, cM, bv, u, r int32
	var v, A, B, cN, cO, cP, cQ, cR, cS, cT, h, cU, I, cV, cW, bw int32
	var aD, cX, cY, cZ, c0, c1, W, c2, c3, c4, c5, w, X, bx, aE, c6 int32
	var c7, c8, c9, da, db, dc, aF, dd, de, Y, df, by, dg, dh, s, di int32
	var aG, dj, dk, bz, dl, dm, bA, dn, bB, bC, bD, do, dp, dq, dr, ds int32
	var dt, Z, du, dv, dw, aH, dx, C, dy, bE, aI, dz, D, dA, dB, dC int32
	var dD, dE, aa, dF, dG, dH, dI, aJ, bF, bG, bH, dJ, dK, dL, dM, dN int32
	var dO, dP, aK, dQ, dR, bI, ab, aL, dS, bJ, bK, bL, E, F, bM, aM int32
	var ac, bN, dT, bO, dU, aN, bP, ad, J, aO, aP, K, L, aQ, aR, dV int32
	var bQ, bR, dW, dX, ae, bS, dY, aS, dZ, af, aT, d0, d1, bT, d2, bU int32
	var bV, bW, d3, d4, d5, d6, d7, d8, ag, d9, ea, eb, bX, bY, ec, aU int32
	var ed, bZ, aV, ee, ef, N, eg, eh, ei, aW, ej, ah, ai, ek, t, el int32
	var em, en, eo, ep, O, eq, er, es, et, eu, aX, aY, b0, b1, b2, ev int32
	var ew, ex, ey, ez, eA, eB, aZ, eC, eD, b3, a0, a1, eE, b4, b5, b6 int32
	var b7, G, a2, a3, a4, b8, eF, b9, eG, a5, ca, aj, a6, a7, P, a8 int32
	var eH, cb, cc, eI, eJ, ak, eK, al, eL, cd, eM, ce, eN, cf, cg, eO int32
	var eP, eQ, eR, eS, eT, Q, eU, eV, eW, ch, eX, ci, e, c, eY, cj int32
	var ck, a9, i, R, eZ, am, e0, ba, bb, e1, e2, an, e3, d, e4, ao int32
	var e5, e6, cl, ap, e7, cm, e8, S, e9, x, fa, fb, cn, fc, fd, bc int32
	var aq, fe, ff, fg, bd, fh, j, co, fi, fj, cp, cq, fk, fl, be, ar int32
	var fm, bf, fn, fo, fp, fq, fr, as, fs, ft, fu, fv, T, at, bg, bh int32
	var fw, fx, fy, fz, fA, fB, fC, au, fD, cr, fE, fF, y, fG, av, fH int32
	var cs, ct, bi, fI, fJ, cu, fK, bj, fL, bk, fM, fN, fO, bl, bm, bn int32
	var bo, fP, fQ, fR, fS, fT, fU, aw, fV, fW, fX, bp, fY, bq, fZ, f int32
	var g, f0, f1, f2, f3, f4, f5, ax, f6, f7, f8, f9, ay, br, bs, bt int32
	var ga, gb, gc, gd, ge, gf, gg, gh, cv, cw, gi, gj, cx, gk, gl, gm int32
	var gn, gp, gq, gr, az, gs, gt, gu, cy, gv, aA, gw, gx, aB, gy, gz int32
	var gA, cz, U, V, gB, aC, gC, gD, gE, gF, cA, cB, gG, gH, gI, k int32
	var l, n, o, p, q, gJ, gK, gL, gM, gN, gO, H, gP, gQ, gR int32
	bu = 0
	cC = m.G1
	if cC == 2 {
		goto v
	}
	bv = l0
	u = l1
	r = l2
	v = l3
	A = l4
	B = bu
w:
	cN = m.G1
	if cN == 2 {
		goto x
	}
	h = bu
y:
	cU = m.G1
	if cU != 0 {
		goto z
	}
	I = 2
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
C:
	cW = m.G1
	bw = 0
	if base.B2i32(cW == bw)|base.B2i32(h == bw) != 0 {
		goto D
	}
	C = I
E:
	dy = m.G1
	if dy == 0 {
		goto F
	}
	aI = r
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	aU = aI
I:
	ed = m.G1
	if ed == 0 {
		e = C
		c = aU
		goto l
	}
	bZ = C
	aV = aU
J:
	ee = m.G1
	if ee == 0 {
		goto K
	}
	N = bZ
L:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	aW = aV
N:
	ej = m.G1
	if ej == 0 {
		e = N
		c = aW
		goto l
	}
	ah = N
	ai = aW
m:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	ci = ai
P:
	e = ah
	c = ci
l:
	eY = m.G1
	if eY == 0 {
		goto Q
	}
	a9 = v
	i = A
	R = B
R:
	eZ = m.G1
	if eZ == 0 {
		goto S
	}
	am = a9
T:
	e0 = m.G1
	if e0 == 0 {
		goto U
	}
	bb = am
V:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	an = bb
n:
	e3 = m.G1
	if e3 == 0 {
		goto Y
	}
	d = an
Z:
	e4 = m.G1
	if e4 != 0 {
		goto aa
	}
	ao = base.B2i32(c&d&1 == 0)
ab:
	e5 = m.G1
	if e5 == 0 {
		goto ac
	}
	ap = ao
ad:
	e7 = m.G1
	if e7 == 0 {
		goto ae
	}
	S = ap
af:
	e9 = m.G1
	if e9 == 0 {
		goto ag
	}
	aq = S
ah:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	bd = d
aj:
	fh = m.G1
	if fh == 0 {
		U = bd
		V = aq
		goto f
	}
	j = bd
	co = aq
ak:
	fi = m.G1
	if fi == 0 {
		goto al
	}
	ar = co
am:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	bq = j
ao:
	fZ = m.G1
	if fZ == 0 {
		U = bq
		V = ar
		goto f
	}
	f = bq
	g = ar
a:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aA = f
aq:
	gw = m.G1
	if gw == 0 {
		goto ar
	}
	aB = g
as:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
	cz = aA
au:
	U = cz
	V = aB
f:
	gB = m.G1
	if gB == 0 {
		goto av
	}
	aC = U
aw:
	gC = m.G1
	if gC == 0 {
		goto ax
	}
ay:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
g:
	gF = m.G1
	if gF == 0 {
		goto aA
	}
aB:
	cA = aC
	cB = V
aC:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
c:
	gI = m.G1
	if gI == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 24
	cG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	cI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = cH
	u = cM
	r = cI
	v = cJ
	A = cK
	B = cL
	goto w
b:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = q
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = p
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 24
	m.StepsLeft = b
	return 0
x:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	h = cT
	goto y
z:
	I = bv
	goto A
B:
	switch r {
	case 0:
		ah = I
		ai = r
		goto m
	case 1:
		bZ = I
		aV = r
		goto J
	default:
	}
	goto C
D:
	aD = 0
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	w = r
	X = v
	bx = aD
	aE = aD
aG:
	c6 = m.G1
	if c6 == 2 {
		goto aH
	}
	aF = aD
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
	Y = bx
aK:
	df = m.G1
	by = 0
	if base.B2i32(df == by)|base.B2i32(aF == by) != 0 {
		goto aL
	}
	s = Y
aM:
	di = m.G1
	if di != 0 {
		goto aN
	}
	aG = base.B2i32(w <= 0)
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
aQ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(aF == 1) != 0 {
		goto aR
	}
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
h:
	dn = m.G1
	if dn == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dx = m.G1
	if dx == 1 {
		k = I
		l = r
		n = v
		o = A
		p = B
		q = 0
		goto b
	}
	C = aH
	goto E
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	c3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	w = c2
	X = c5
	bx = c3
	aE = c4
	goto aG
o:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bD
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bC
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	aH = 0
	goto i
aH:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aF = dc
	goto aI
aJ:
	de = *(*int32)(unsafe.Add(a, _consts[46]))
	Y = de
	goto aK
aL:
	m.StepsLeft = b - 1
	dg = Fn3056(m, Y, w)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bB = Y
		bC = aE
		bD = 0
		goto o
	}
	s = dg
	goto aM
aN:
	aG = aE
	goto aO
aP:
	if aG != 0 {
		goto h
	}
	if X == 0 {
		goto h
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3060(m, s, 0, w, X, s)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dl = m.G1
	if dl == bz {
		bB = s
		bC = aG
		bD = bz
		goto o
	}
	goto aS
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if bA&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(s+12))) = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bA&-4161537 | w<<15
	aH = s
	goto i
aU:
	aH = s
	goto i
F:
	bE = base.B2i32(r < 2)
	if r < 2 {
		ah = C
		ai = bE
		goto m
	}
	aI = bE
	goto G
H:
	D = 0
	dA = m.G1
	if dA == 2 {
		goto aV
	}
	aJ = C
	bF = D
	bG = D
	bH = D
aW:
	dJ = m.G1
	if dJ == 2 {
		goto aX
	}
	aK = D
aY:
	dQ = m.G1
	if dQ == 0 {
		goto aZ
	}
	E = aJ
	F = bF
	bM = D
	aM = bG
	ac = bH
	bN = D
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	aQ = E
	aR = F
a2:
	dV = m.G1
	bQ = 0
	if base.B2i32(dV == bQ)|base.B2i32(aK == bQ) != 0 {
		goto a3
	}
a4:
	dX = m.G1
	if dX == 0 {
		goto a5
	}
	ae = aQ
	bS = aR
a6:
	dY = m.G1
	if dY != 0 {
		goto a7
	}
	aS = ac + 12
a8:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aK == 1) != 0 {
		goto a9
	}
	bT = ae
ba:
	d2 = m.G1
	if d2 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bY = 1
	ec = m.G1
	if ec == bY {
		k = C
		l = aI
		n = v
		o = A
		p = B
		q = bY
		goto b
	}
	aU = bX
	goto I
aV:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 16
	dE = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aJ = dF
	bF = dG
	bG = dI
	bH = dH
	goto aW
q:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bW
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aM
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	bX = 0
	goto p
aX:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aK = dP
	goto aY
aZ:
	dR = m.G0
	bI = 16
	ab = dR - bI
	m.G0 = ab
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aJ
	dS = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dS+bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = bK & 2147418113
	E = bJ
	F = bL
	bM = base.B2i32(bL == 858980353)
	aM = aL
	ac = ab
	bN = bK
	goto a0
a1:
	if bM != 0 {
		K = E
		L = F
		goto d
	}
	if F == 1145307137 {
		K = E
		L = F
		goto d
	}
	if bN&2 == 0 {
		goto bc
	}
	ad = E
	J = F
bd:
	if J == 858980353 {
		K = ad
		L = J
		goto d
	}
	aO = base.B2i32(J == 1145307137)
	if J == 1145307137 {
		K = ad
		L = aO
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	if aP != 0 {
		ae = aP
		bS = aO
		goto a6
	}
	K = aP
	L = aO
d:
	aQ = K
	aR = L
	goto a2
bc:
	bO = E
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bO-4)))
	aN = dU & -4
	bP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bP&2 == 0 {
		bO = aN
		goto be
	}
	ad = aN
	J = bP & 2147418113
	goto bd
a3:
	bR = 0
	m.StepsLeft = b - 1
	Fn8607(m, 16845281, 2, bR)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bU = aQ
		bV = aR
		bW = bR
		goto q
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	aS = bS
	goto a8
a9:
	af = 1
	aT = 0
	m.StepsLeft = b - 1
	d0 = Fn8769(m, aM, ae, af, aS, aT, aT, aT, af)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == af {
		bU = ae
		bV = aS
		bW = af
		goto q
	}
	bT = d0
	goto ba
bb:
	m.G0 = ac + 16
	bX = bT
	goto p
K:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	N = ef
	goto L
M:
	m.StepsLeft = b - 1
	eh = Fn8770(m, N)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = N
		l = aV
		n = v
		o = A
		p = B
		q = 2
		goto b
	}
	aW = eh
	goto N
O:
	t = 0
	el = m.G1
	if el == 2 {
		goto bf
	}
	aX = t
	aY = t
	b0 = t
	b1 = t
	b2 = t
bg:
	ev = m.G1
	if ev == 2 {
		goto bh
	}
	aZ = t
bi:
	eC = m.G1
	if eC == 0 {
		goto bj
	}
	b7 = t
	G = b0
	a2 = b1
	a3 = t
	a4 = b2
	b8 = t
bk:
	eF = m.G1
	if eF == 0 {
		goto bl
	}
	a8 = G
bm:
	eH = m.G1
	cb = 0
	if base.B2i32(eH == cb)|base.B2i32(aZ == cb) != 0 {
		goto bn
	}
bo:
	eJ = m.G1
	if eJ == 0 {
		goto bp
	}
	ak = a8
bq:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aZ == 1) != 0 {
		goto br
	}
	ce = ak
bs:
	eN = m.G1
	if eN == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eX = m.G1
	if eX == 1 {
		k = ah
		l = ai
		n = v
		o = A
		p = B
		q = 3
		goto b
	}
	ci = ch
	goto P
bf:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	er = *(*int32)(unsafe.Add(a, uint32(O)+4))
	es = *(*int32)(unsafe.Add(a, uint32(O)+8))
	et = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aX = eq
	aY = er
	b0 = es
	b1 = eu
	b2 = et
	goto bg
s:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = cg
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a2
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	ch = 0
	goto r
bh:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aZ = eB
	goto bi
bj:
	eD = m.G0
	b3 = 16
	a0 = eD - b3
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	eE = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(eE+b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = b5 & 2147418113
	b7 = base.B2i32(b6 == 858980353)
	G = b4
	a2 = a1
	a3 = b6
	a4 = a0
	b8 = b5
	goto bk
bl:
	if b7 != 0 {
		P = G
		goto e
	}
	if a3 == 1145307137 {
		P = G
		goto e
	}
	if b8&2 == 0 {
		goto bu
	}
	aj = G
	a6 = a3
bv:
	if a6 == 858980353 {
		P = aj
		goto e
	}
	if a6 == 1145307137 {
		P = aj
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	if a7 != 0 {
		ak = a7
		goto bq
	}
	P = a7
e:
	a8 = P
	goto bm
bu:
	b9 = G
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b9-4)))
	a5 = eG & -4
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ca&2 == 0 {
		b9 = a5
		goto bw
	}
	aj = a5
	a6 = ca & 2147418113
	goto bv
bn:
	cc = 0
	m.StepsLeft = b - 1
	Fn8607(m, 16845281, 2, cc)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		cf = a8
		cg = cc
		goto s
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	al = 0
	m.StepsLeft = b - 1
	eL = Fn8769(m, a2, ak, aX, aY, al, al, al, al)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eM = m.G1
	if eM == cd {
		cf = ak
		cg = cd
		goto s
	}
	ce = eL
	goto bs
bt:
	m.G0 = a4 + 16
	ch = ce
	goto r
Q:
	cj = u + 4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a9 = ck
	i = cj
	R = base.B2i32(ck != 10)
	goto R
S:
	if R != 0 {
		d = a9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	am = base.B2i32(c == 0)
	goto T
U:
	if am != 0 {
		an = am
		goto n
	}
	ba = c & 3
	if ba != 0 {
		an = ba
		goto n
	}
	bb = ba
	goto V
W:
	m.StepsLeft = b - 1
	Fn4460(m, u, c)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		k = e
		l = c
		n = bb
		o = i
		p = R
		q = 4
		goto b
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = e
	if e == 0 {
		goto c
	}
	if e&3 == 0 {
		cA = an
		cB = R
		goto aC
	}
	goto c
aa:
	ao = R
	goto ab
ac:
	if ao != 0 {
		goto t
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if e6&1 != 0 {
		goto t
	}
	if d < c {
		goto c
	}
	if c < d {
		goto bx
	}
	cl = 0
by:
	U = cl
	V = ao
	goto f
t:
	ap = base.B2i32(c == 0)
	goto ad
bx:
	cl = -1
	goto by
ae:
	if ap != 0 {
		f = d
		g = ap
		goto a
	}
	cm = c & 3
	if cm != 0 {
		f = d
		g = cm
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	S = e8&31 - 4
	goto af
ag:
	switch S {
	case 0:
		j = d
		co = S
		goto ak
	case 1:
	default:
		f = d
		g = S
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fa = *(*int32)(unsafe.Add(a, _consts[23]))
	if x != fa {
		f = d
		g = x
		goto a
	}
	if d == 0 {
		f = d
		g = x
		goto a
	}
	if d&3 != 0 {
		f = d
		g = x
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	if fb&31 != 5 {
		f = d
		g = x
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fc = base.B2i32(cn != x)
	if cn != x {
		f = d
		g = fc
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	bc = fd & 4
	if bc != 0 {
		f = d
		g = bc
		goto a
	}
	aq = bc
	goto ah
ai:
	m.StepsLeft = b - 1
	ff = Fn7633(m, c, d)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		k = e
		l = c
		n = d
		o = i
		p = aq
		q = 5
		goto b
	}
	bd = ff
	goto aj
al:
	fj = base.B2i32(j == 0)
	if j == 0 {
		f = j
		g = fj
		goto a
	}
	cp = j & 3
	if cp != 0 {
		f = j
		g = cp
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	fk = base.B2i32(cq&31 != 4)
	if cq&31 != 4 {
		f = j
		g = fk
		goto a
	}
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	be = fl & 2
	if be != 0 {
		f = j
		g = be
		goto a
	}
	ar = be
	goto am
an:
	bf = 0
	fn = m.G1
	if fn == 2 {
		goto bz
	}
	T = c
	at = j
	bg = bf
	bh = bf
bA:
	fw = m.G1
	if fw == 2 {
		goto bB
	}
	au = bf
bC:
	fD = m.G1
	cr = 0
	if base.B2i32(fD == cr)|base.B2i32(au == cr) != 0 {
		goto bD
	}
	y = bg
bE:
	fG = m.G1
	if fG != 0 {
		goto bF
	}
	av = base.B2i32(y == 2)
bG:
	fH = m.G1
	if fH == 0 {
		goto bH
	}
	bi = T
bI:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(au == 1) != 0 {
		goto bJ
	}
	bj = bi
bK:
	fL = m.G1
	if fL == 0 {
		goto bL
	}
	bk = bj
bM:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(au == 2) != 0 {
		goto bN
	}
bO:
	fO = m.G1
	if fO == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fY = m.G1
	if fY == 1 {
		k = e
		l = c
		n = j
		o = i
		p = ar
		q = 6
		goto b
	}
	bq = bp
	goto ao
bz:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(as)))
	ft = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(as)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+4))
	T = fs
	at = fv
	bg = ft
	bh = fu
	goto bA
k:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bo
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bn
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	bp = 0
	goto j
bB:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	au = fC
	goto bC
bD:
	m.StepsLeft = b - 1
	fE = Fn5893(m, T, at)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bl = T
		bm = bg
		bn = bh
		bo = 0
		goto k
	}
	y = fE
	goto bE
bF:
	av = bh
	goto bG
bH:
	if av != 0 {
		bk = T
		goto bM
	}
	cs = 0
	ct = base.B2i32(y&1 == cs)
	if ct != cs {
		bi = ct
		goto bI
	}
	bp = y >> 1
	goto j
bJ:
	m.StepsLeft = b - 1
	fJ = Fn5894(m, y)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fK = m.G1
	if fK == cu {
		bl = bi
		bm = y
		bn = av
		bo = cu
		goto k
	}
	bj = fJ
	goto bK
bL:
	bp = bj
	goto j
bN:
	m.StepsLeft = b - 1
	Fn3472(m, bk, at, 16850005)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		bl = bk
		bm = y
		bn = av
		bo = 2
		goto k
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	f1 = m.G1
	if f1 == 2 {
		goto bQ
	}
	ay = c
	br = 135
	bs = 1
	bt = i
bR:
	ga = m.G1
	gb = m.G1
	if gb == 2 {
		goto bS
	}
	cv = 0
bT:
	if base.B2i32(ga == 0)|base.B2i32(cv == 0) != 0 {
		goto bU
	}
	cx = ay
bV:
	gk = m.G1
	if gk == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gv = m.G1
	if gv == 1 {
		k = e
		l = c
		n = f
		o = i
		p = g
		q = 7
		goto b
	}
	aA = cy
	goto aq
bQ:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 16
	f5 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = f6
	br = f7
	bs = f8
	bt = f9
	goto bR
bX:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bt
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	cy = 0
	goto u
bS:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	cv = gh
	goto bT
bU:
	cw = 1
	m.StepsLeft = b - 1
	gi = Fn8642(m, ay, br, bs, bt, cw)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == cw {
		goto bX
	}
	cx = gi
	goto bV
bW:
	cy = cx
	goto u
ar:
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = gx
	goto as
at:
	m.StepsLeft = b - 1
	gz = Fn3256(m, aA, c, aB)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		k = e
		l = c
		n = aA
		o = i
		p = aB
		q = 8
		goto b
	}
	cz = gz
	goto au
av:
	if 0 <= U {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	aC = base.B2i32(c == 0)
	goto aw
ax:
	if aC != 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4460(m, u, c)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		k = e
		l = c
		n = aC
		o = i
		p = V
		q = 9
		goto b
	}
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = e
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto aB
aD:
	m.StepsLeft = b - 1
	Fn4460(m, u, e)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		k = e
		l = c
		n = cA
		o = i
		p = cB
		q = 10
		goto b
	}
	goto c
aE:
	m.StepsLeft = b
	return 2
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cA, cB, cC, cD, cE, y, cF, cG, cH, cI, cJ, cK, t, H, bm int32
	var aI, bn, z, cL, cM, cN, cO, cP, cQ, cR, f, cS, cT, bo, cU, cV int32
	var bp, bq, I, J, u, cW, cX, br, cY, cZ, bs, d, c0, c1, K, c2 int32
	var bt, c3, c4, bu, c5, aJ, c6, s, c7, Z, c8, aa, c9, aK, bv, da int32
	var db, dc, dd, de, L, df, dg, dh, di, dj, ab, aL, aM, aN, aO, dk int32
	var dl, dm, dn, do, dp, dq, dr, bw, bx, ds, dt, by, du, dv, dw, dx int32
	var dy, dz, dA, N, dB, dC, dD, bz, dE, c, dF, p, dG, ac, dH, bA int32
	var bB, bC, aP, dI, bD, dJ, dK, ad, dL, dM, O, dN, P, g, dO, dP int32
	var aQ, dQ, dR, dS, dT, dU, aR, dV, dW, dX, Q, bE, bF, dY, dZ, d0 int32
	var d1, d2, d3, d4, bG, d5, bH, d6, ae, af, d7, bI, aS, d8, d9, v int32
	var ea, aT, bJ, eb, bK, bL, ec, ed, ee, ef, eg, eh, aU, ei, ej, ek int32
	var bM, el, bN, bO, A, em, bP, en, eo, ep, aV, eq, er, es, et, eu int32
	var ag, ev, ew, ex, ey, B, w, bQ, bR, ez, eA, eB, eC, eD, eE, eF int32
	var R, eG, eH, bS, h, ah, eI, bT, eJ, bU, eK, eL, aW, eM, q, eN int32
	var S, eO, eP, eQ, eR, bV, eS, aX, eT, T, eU, ai, aj, eV, eW, eX int32
	var eY, eZ, ak, e0, bW, e1, e2, bX, aY, e3, al, am, an, ao, e4, e5 int32
	var e6, e7, e8, e9, ap, fa, fb, fc, bY, fd, aZ, fe, C, ff, aq, fg int32
	var fh, fi, fj, fk, fl, ar, fm, fn, fo, fp, as, a0, a1, a2, fq, fr int32
	var fs, ft, fu, fv, fw, fx, bZ, b0, fy, fz, b1, fA, fB, fC, fD, fE int32
	var fF, fG, at, fH, fI, fJ, b2, fK, b3, e, b4, fL, au, fM, fN, a3 int32
	var fO, fP, fQ, fR, fS, a4, fT, fU, fV, U, b5, b6, fW, fX, fY, fZ int32
	var f0, f1, f2, b7, f3, b8, f4, av, aw, f5, b9, a5, f6, f7, x, f8 int32
	var a6, ca, f9, cb, cc, ga, gb, gc, gd, ge, gf, a7, gg, gh, gi, cd int32
	var gj, ce, cf, D, gk, a8, gl, gm, cg, ch, ci, a9, gn, cj, gp, gq int32
	var gr, gs, gt, ba, gu, gv, gw, E, V, ck, gx, gy, gz, gA, gB, gC int32
	var gD, ax, gE, cl, gF, ay, cm, gG, cn, gH, gI, bb, gJ, r, gK, az int32
	var gL, gM, gN, gO, co, gP, bc, gQ, F, gR, gS, gT, cp, gU, bd, be int32
	var bf, gV, gW, gX, gY, gZ, g0, bg, g1, g2, g3, aA, g4, bh, g5, W int32
	var g6, aB, g7, g8, g9, ha, hb, hc, aC, hd, he, hf, hg, aD, bi, bj int32
	var bk, hh, hi, hj, hk, hl, hm, hn, ho, cq, cr, hp, hq, cs, hr, hs int32
	var ht, hu, hv, hw, hx, aE, hy, hz, hA, ct, hB, cu, aF, aG, X, aH int32
	var hC, cv, cw, cx, cy, cz, hD, hE, bl, hF, hG, hH, i, j, k, l int32
	var n, o, hI, hJ, hK, hL, hM, hN, G, hO, hP, hQ int32
	Y = 0
	cA = m.G1
	if cA == 2 {
		goto r
	}
	t = l0
	H = l1
	bm = l2
	aI = Y
	bn = Y
	z = Y
s:
	cL = m.G1
	if cL == 2 {
		goto t
	}
	f = Y
u:
	cS = m.G1
	if cS == 0 {
		goto v
	}
	I = H
	J = bm
	u = bn
w:
	cW = m.G1
	if cW|J == 0 {
		d = I >> 1
		goto x
	}
	cX = m.G1
	br = 0
	if base.B2i32(cX == br)|base.B2i32(f == br) != 0 {
		goto y
	}
	bs = I
z:
	d = bs
x:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	K = aI
B:
	c2 = m.G1
	if K != 0 {
		goto C
	}
	bt = 1
D:
	if bt != 0 {
		goto E
	}
	s = K
F:
	c7 = m.G1
	if c7 != 0 {
		goto G
	}
	Z = base.B2i32(d <= 0)
H:
	c8 = m.G1
	if c8 == 0 {
		goto I
	}
	aa = Z
J:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	c = t
L:
	dF = m.G1
	if dF != 0 {
		goto M
	}
	p = base.B2i32(c == 2)
N:
	dG = m.G1
	if dG == 0 {
		goto O
	}
	ac = aa
P:
	dH = m.G1
	if dH == 0 {
		goto Q
	}
	aP = ac
R:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
	ad = aP
T:
	dL = m.G1
	if dL == 0 {
		goto U
	}
	O = ad
b:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	P = O
	g = s
W:
	dO = m.G1
	if dO|g != 0 {
		goto X
	}
	bO = 1
	A = P<<(uint(bO)%32) | bO
Y:
	em = m.G1
	if em != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = A
	bP = c & 1
aa:
	en = m.G1
	if bP|en == 0 {
		goto ab
	}
ac:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	aZ = c
ae:
	fe = m.G1
	if fe == 0 {
		e = aZ
		b4 = A
		goto af
	}
	C = aZ
e:
	ff = m.G1
	if ff != 0 {
		goto ag
	}
	aq = u + 8
ah:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	b3 = C
aj:
	e = b3
	b4 = aq
af:
	fL = m.G1
	if fL != 0 {
		goto ak
	}
	au = base.B2i32(1073741823 < uint32(d))
al:
	fM = m.G1
	if au|fM != 0 {
		goto am
	}
	cf = 1
	D = d<<(uint(cf)%32) | cf
an:
	gk = m.G1
	if gk == 0 {
		goto ao
	}
	a8 = au
ap:
	gl = m.G1
	if gl|a8 == 0 {
		goto aq
	}
	a9 = a8
ar:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
	bh = a9
at:
	g5 = m.G1
	if g5 == 0 {
		aF = e
		aG = D
		X = bh
		aH = g
		goto f
	}
	W = bh
g:
	g6 = m.G1
	if g6 != 0 {
		goto au
	}
	aB = u + 12
av:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	cu = W
ax:
	aF = e
	aG = aB
	X = cu
	aH = g
f:
	hC = m.G1
	if hC == 0 {
		goto ay
	}
	cv = aF
	cw = aG
	cx = X
	cy = aH
	cz = p
az:
	hD = m.G1
	if hD == 0 {
		goto aA
	}
	bl = cv
aB:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
aD:
	hH = m.G1
	if hH == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	cG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = cF
	H = cK
	bm = cG
	aI = cH
	bn = cI
	z = cJ
	goto s
a:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = o
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = n
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 24
	m.StepsLeft = b
	return 0
t:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	f = cR
	goto u
v:
	cT = m.G0
	bo = cT - 16
	m.G0 = bo
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cU&32 != 0 {
		goto aF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H+20)))
	bp = cV
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	I = bq
	J = base.B2i32(bq&1 == 0)
	u = bo
	goto w
aF:
	bp = H + 12
	goto aG
y:
	m.StepsLeft = b - 1
	cY = Fn5894(m, I)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		i = t
		j = I
		k = J
		l = aI
		n = z
		o = 0
		goto a
	}
	bs = cY
	goto z
A:
	c1 = *(*int32)(unsafe.Add(a, _consts[48]))
	K = c1
	goto B
C:
	bt = c2
	goto D
E:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 1) != 0 {
		goto aH
	}
	aJ = K
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
aK:
	s = aJ
	goto F
aH:
	m.StepsLeft = b - 1
	c4 = Fn7932(m, 16938473, 9)
	a = m.M
	b = m.StepsLeft
	bu = 1
	c5 = m.G1
	if c5 == bu {
		i = t
		j = d
		k = J
		l = K
		n = z
		o = bu
		goto a
	}
	aJ = c4
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[48])) = aJ
	goto aK
G:
	Z = J
	goto H
I:
	if Z != 0 {
		cv = t
		cw = d
		cx = Z
		cy = s
		cz = z
		goto az
	}
	aa = 2
	goto J
K:
	aK = 0
	bv = 2
	da = m.G1
	if da == bv {
		goto aL
	}
	ab = t
	aL = 3121
	aM = aK
	aN = aK
	aO = bv
aM:
	dk = m.G1
	dl = m.G1
	if dl == 2 {
		goto aN
	}
	bw = aK
aO:
	if base.B2i32(dk == 0)|base.B2i32(bw == 0) != 0 {
		goto aP
	}
	by = ab
aQ:
	du = m.G1
	if du == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dE = m.G1
	if dE == 1 {
		i = t
		j = d
		k = aa
		l = s
		n = z
		o = 2
		goto a
	}
	c = bz
	goto L
aL:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 20
	de = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ab = df
	aL = dg
	aM = dh
	aN = di
	aO = dj
	goto aM
aS:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bx
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ab
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aO
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	bz = 0
	goto k
aN:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bw = dr
	goto aO
aP:
	bx = 0
	m.StepsLeft = b - 1
	ds = Fn8630(m, ab, aL, aM, aN, aO, bx)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aS
	}
	by = ds
	goto aQ
aR:
	bz = by
	goto k
M:
	p = z
	goto N
O:
	if p != 0 {
		aF = c
		aG = d
		X = aa
		aH = s
		goto f
	}
	ac = base.B2i32(c == 0)
	goto P
Q:
	if ac != 0 {
		O = ac
		goto b
	}
	bA = c & 3
	if bA != 0 {
		O = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = base.B2i32(bB&31 != 4)
	if bB&31 != 4 {
		O = bC
		goto b
	}
	aP = bC
	goto R
S:
	bD = 0
	m.StepsLeft = b - 1
	dJ = Fn8618(m, c, s, bD, bD)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = c
		j = d
		k = aP
		l = s
		n = p
		o = 3
		goto a
	}
	ad = dJ
	goto T
U:
	dM = base.B2i32(ad&-3 == 0)
	if ad&-3 == 0 {
		O = dM
		goto b
	}
	aF = c
	aG = d
	X = c
	aH = s
	goto f
V:
	P = d - 1
	g = base.B2i32(1073741824 < uint32(d))
	goto W
X:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 4) != 0 {
		goto aT
	}
	bN = P
aU:
	A = bN
	goto Y
aT:
	aQ = 0
	dQ = m.G1
	if dQ == 2 {
		goto aV
	}
	Q = P
	bE = aQ
	bF = aQ
aW:
	dY = m.G1
	if dY == 2 {
		goto aX
	}
	bG = aQ
aY:
	d5 = m.G1
	if d5 == 0 {
		goto aZ
	}
	ae = bE
	af = bF
a0:
	d7 = m.G1
	bI = 0
	if base.B2i32(d7 == bI)|base.B2i32(bG == bI) != 0 {
		goto a1
	}
	v = ae
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	el = m.G1
	if el == 1 {
		i = c
		j = d
		k = P
		l = g
		n = p
		o = 4
		goto a
	}
	bN = bM
	goto aU
aV:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aR)))
	dW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	Q = dV
	bE = dW
	bF = dX
	goto aW
a4:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = af
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	bM = 0
	goto l
aX:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bG = d4
	goto aY
aZ:
	bH = Q >> 31
	d6 = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = d6
	af = bH ^ Q - bH
	goto a0
a1:
	aS = 1
	m.StepsLeft = b - 1
	d8 = Fn3245(m, ae, aS, aS)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == aS {
		goto a4
	}
	v = d8
	goto a2
a3:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if aT&16384 != 0 {
		goto a5
	}
	eb = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = af
	bK = aT
	bL = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bL
	if Q < 0 {
		goto a7
	}
a8:
	bM = v
	goto l
a5:
	bJ = aT&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	bK = bJ
	bL = af
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(v))) = bK & -8193
	goto a8
Z:
	bP = g
	goto aa
ab:
	if c == 0 {
		C = c
		goto e
	}
	if c&2 != 0 {
		C = c
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	if eo&31 != 10 {
		C = c
		goto e
	}
	goto ac
ad:
	aV = 0
	eq = m.G1
	if eq == 2 {
		goto a9
	}
	B = c
	w = A
	bQ = aV
	bR = aV
ba:
	ez = m.G1
	if ez == 2 {
		goto bb
	}
	R = aV
bc:
	eG = m.G1
	if eG == 0 {
		goto bd
	}
	h = bQ
	ah = bR
be:
	eI = m.G1
	if ah != 0 {
		goto bf
	}
	bT = 1
bg:
	if bT != 0 {
		goto bh
	}
	q = B
bi:
	eN = m.G1
	if eN != 0 {
		goto bj
	}
	S = base.B2i32(q == 0)
bk:
	eO = m.G1
	if eO == 0 {
		goto bl
	}
bm:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(R == 1) != 0 {
		goto bn
	}
	aX = q
bo:
	eT = m.G1
	if eT == 0 {
		aY = aX
		goto m
	}
	T = aX
h:
	eU = m.G1
	if eU == 0 {
		goto bp
	}
	ai = T
	aj = w
bq:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(R == 2) != 0 {
		goto br
	}
bs:
	eX = m.G1
	if eX == 0 {
		goto bt
	}
	ak = ai
bu:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(R == 3) != 0 {
		goto bv
	}
	bX = ak
bw:
	aY = bX
m:
	e3 = m.G1
	if e3 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fd = m.G1
	if fd == 1 {
		i = c
		j = d
		k = A
		l = g
		n = p
		o = 5
		goto a
	}
	aZ = bY
	goto ae
a9:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	ew = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	B = ev
	w = ey
	bQ = ew
	bR = ex
	goto ba
c:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = ao
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bY = 0
	goto n
bb:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	R = eF
	goto bc
bd:
	eH = m.G0
	bS = eH - 16
	m.G0 = bS
	h = bS
	ah = base.B2i32(B&1 == 0)
	goto be
bf:
	bT = eI
	goto bg
bh:
	eJ = m.G1
	bU = 0
	if base.B2i32(eJ == bU)|base.B2i32(R == bU) != 0 {
		goto by
	}
	aW = B
bz:
	eM = m.G1
	if eM == 0 {
		aY = aW
		goto m
	}
	q = aW
	goto bi
by:
	m.StepsLeft = b - 1
	eK = Fn5911(m, B, w)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		al = B
		am = w
		an = ah
		ao = 0
		goto c
	}
	aW = eK
	goto bz
bj:
	S = ah
	goto bk
bl:
	if S != 0 {
		T = q
		goto h
	}
	if q&2 != 0 {
		T = q
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if eP&31 != 10 {
		T = q
		goto h
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	eR = Fn3302(m, q, w)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eS = m.G1
	if eS == bV {
		al = q
		am = w
		an = S
		ao = bV
		goto c
	}
	aX = eR
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	ai = h + 12
	aj = h + 8
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5876(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		al = ai
		am = aj
		an = S
		ao = 2
		goto c
	}
	goto bs
bt:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = eZ
	goto bu
bv:
	bW = 1
	m.StepsLeft = b - 1
	e1 = Fn8618(m, ak, 43, bW, h)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == bW {
		al = ak
		am = aj
		an = S
		ao = 3
		goto c
	}
	bX = e1
	goto bw
bx:
	m.G0 = h + 16
	bY = aY
	goto n
ag:
	aq = A
	goto ah
ai:
	fh = m.G1
	if fh == 2 {
		goto bA
	}
	as = C
	a0 = 43
	a1 = 1
	a2 = aq
bB:
	fq = m.G1
	fr = m.G1
	if fr == 2 {
		goto bC
	}
	bZ = 0
bD:
	if base.B2i32(fq == 0)|base.B2i32(bZ == 0) != 0 {
		goto bE
	}
	b1 = as
bF:
	fA = m.G1
	if fA == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fK = m.G1
	if fK == 1 {
		i = C
		j = d
		k = aq
		l = g
		n = p
		o = 6
		goto a
	}
	b3 = b2
	goto aj
bA:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 16
	fl = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(ar)))
	fn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = fm
	a0 = fn
	a1 = fo
	a2 = fp
	goto bB
bH:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a2
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 16
	b2 = 0
	goto o
bC:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bZ = fx
	goto bD
bE:
	b0 = 1
	m.StepsLeft = b - 1
	fy = Fn8642(m, as, a0, a1, a2, b0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == b0 {
		goto bH
	}
	b1 = fy
	goto bF
bG:
	b2 = b1
	goto o
ak:
	au = b4
	goto al
am:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 7) != 0 {
		goto bI
	}
	ce = d
bJ:
	D = ce
	goto an
bI:
	a3 = 0
	fO = m.G1
	if fO == 2 {
		goto bK
	}
	U = d
	b5 = a3
	b6 = a3
bL:
	fW = m.G1
	if fW == 2 {
		goto bM
	}
	b7 = a3
bN:
	f3 = m.G1
	if f3 == 0 {
		goto bO
	}
	av = b5
	aw = b6
bP:
	f5 = m.G1
	b9 = 0
	if base.B2i32(f5 == b9)|base.B2i32(b7 == b9) != 0 {
		goto bQ
	}
	x = av
bR:
	f8 = m.G1
	if f8 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gj = m.G1
	if gj == 1 {
		i = e
		j = d
		k = au
		l = g
		n = p
		o = 7
		goto a
	}
	ce = cd
	goto bJ
bK:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 12
	fS = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(a4)))
	fU = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	U = fT
	b5 = fU
	b6 = fV
	goto bL
bT:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = aw
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 12
	cd = 0
	goto p
bM:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	b7 = f2
	goto bN
bO:
	b8 = U >> 31
	f4 = *(*int32)(unsafe.Add(a, _consts[8]))
	av = f4
	aw = b8 ^ U - b8
	goto bP
bQ:
	a5 = 1
	m.StepsLeft = b - 1
	f6 = Fn3245(m, av, a5, a5)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == a5 {
		goto bT
	}
	x = f6
	goto bR
bS:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a6&16384 != 0 {
		goto bU
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = aw
	cb = a6
	cc = 1
bV:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cc
	if U < 0 {
		goto bW
	}
bX:
	cd = x
	goto p
bU:
	ca = a6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	cb = ca
	cc = aw
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(x))) = cb & -8193
	goto bX
ao:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	a8 = e & 1
	goto ap
aq:
	gm = base.B2i32(e == 0)
	if e == 0 {
		W = gm
		goto g
	}
	cg = e & 2
	if cg != 0 {
		W = cg
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = base.B2i32(ch&31 != 10)
	if ch&31 != 10 {
		W = ci
		goto g
	}
	a9 = ci
	goto ar
as:
	cj = 0
	gp = m.G1
	if gp == 2 {
		goto bY
	}
	E = e
	V = D
	ck = cj
bZ:
	gx = m.G1
	if gx == 2 {
		goto b0
	}
	ax = cj
b1:
	gE = m.G1
	cl = 1
	gF = m.G1
	if gF != 0 {
		goto b2
	}
	ay = base.B2i32(E&cl == 0)
b3:
	if ay != 0 {
		goto b4
	}
	cm = cl
b5:
	if cm != 0 {
		goto b6
	}
	r = E
b7:
	gK = m.G1
	if gK != 0 {
		goto b8
	}
	az = base.B2i32(r == 0)
b9:
	gL = m.G1
	if gL == 0 {
		goto ca
	}
cb:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(ax == 1) != 0 {
		goto cc
	}
	bc = r
cd:
	gQ = m.G1
	if gQ == 0 {
		goto ce
	}
	F = bc
i:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(ax == 2) != 0 {
		goto cf
	}
	cp = F
cg:
	gU = m.G1
	if gU == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g4 = m.G1
	if g4 == 1 {
		i = e
		j = D
		k = a9
		l = g
		n = p
		o = 8
		goto a
	}
	bh = aA
	goto at
bY:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 12
	gt = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(ba)))
	gv = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	E = gu
	V = gw
	ck = gv
	goto bZ
j:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = bf
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bd
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = be
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	aA = 0
	goto d
b0:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	ax = gD
	goto b1
b2:
	ay = ck
	goto b3
b4:
	cm = gE
	goto b5
b6:
	gG = m.G1
	cn = 0
	if base.B2i32(gG == cn)|base.B2i32(ax == cn) != 0 {
		goto ci
	}
	bb = E
cj:
	gJ = m.G1
	if gJ == 0 {
		goto ck
	}
	r = bb
	goto b7
ci:
	m.StepsLeft = b - 1
	gH = Fn5905(m, E, V, 3697)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		bd = E
		be = ay
		bf = 0
		goto j
	}
	bb = gH
	goto cj
ck:
	aA = bb
	goto d
b8:
	az = ay
	goto b9
ca:
	if az != 0 {
		F = r
		goto i
	}
	if r&2 != 0 {
		F = r
		goto i
	}
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	if gM&31 != 10 {
		F = r
		goto i
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	gO = Fn3314(m, r, V)
	a = m.M
	b = m.StepsLeft
	co = 1
	gP = m.G1
	if gP == co {
		bd = r
		be = az
		bf = co
		goto j
	}
	bc = gO
	goto cd
ce:
	aA = bc
	goto d
cf:
	m.StepsLeft = b - 1
	gS = Fn5936(m, F, V)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		bd = F
		be = az
		bf = 2
		goto j
	}
	cp = gS
	goto cg
ch:
	aA = cp
	goto d
au:
	aB = D
	goto av
aw:
	g8 = m.G1
	if g8 == 2 {
		goto cl
	}
	aD = e
	bi = 3697
	bj = 1
	bk = aB
cm:
	hh = m.G1
	hi = m.G1
	if hi == 2 {
		goto cn
	}
	cq = 0
co:
	if base.B2i32(hh == 0)|base.B2i32(cq == 0) != 0 {
		goto cp
	}
	cs = aD
cq:
	hr = m.G1
	if hr == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hB = m.G1
	if hB == 1 {
		i = e
		j = aB
		k = W
		l = g
		n = p
		o = 9
		goto a
	}
	cu = ct
	goto ax
cl:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 16
	hc = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(aC)))
	he = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = hd
	bi = he
	bj = hf
	bk = hg
	goto cm
cs:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bk
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 16
	ct = 0
	goto q
cn:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	cq = ho
	goto co
cp:
	cr = 1
	m.StepsLeft = b - 1
	hp = Fn8642(m, aD, bi, bj, bk, cr)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == cr {
		goto cs
	}
	cs = hp
	goto cq
cr:
	ct = cs
	goto q
ay:
	m.G0 = u + 16
	m.StepsLeft = b
	return X
aA:
	hE = *(*int32)(unsafe.Add(a, _consts[15]))
	bl = hE
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3986(m, bl, 16864392, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		i = bl
		j = cw
		k = cx
		l = cy
		n = cz
		o = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, cR, cS, cT, cU, cV, B, cW, cX, cY, cZ, c0, o, p, d, bz int32
	var aE, c1, c2, c3, c4, c5, c6, c7, c, c8, V, c9, bA, da, db, bB int32
	var aF, bC, dc, dd, bD, C, W, de, bE, df, bF, aG, dg, dh, di, dj int32
	var dk, bG, dl, dm, t, bH, dn, do, dp, dq, dr, ds, dt, aH, du, bI int32
	var X, bJ, dv, Y, dw, bK, dx, dy, aI, dz, D, bL, dA, dB, aJ, dC int32
	var dD, bM, dE, bN, dF, bO, bP, bQ, dG, dH, dI, dJ, dK, dL, bR, dM int32
	var dN, dO, aK, dP, aL, dQ, Z, bS, bT, bU, E, aa, ab, dR, aM, dS int32
	var dT, dU, dV, dW, ac, dX, dY, dZ, d0, q, ad, bV, aN, d1, d2, d3 int32
	var d4, d5, d6, d7, aO, d8, d9, ae, ea, bW, eb, ec, n, ed, aP, ee int32
	var ef, bX, eg, eh, bY, ei, bZ, b0, b1, ej, ek, el, em, en, eo, af int32
	var ep, eq, er, aQ, b2, es, aR, et, F, b3, aS, b4, eu, b5, b6, b7 int32
	var b8, aT, aU, aV, aW, ev, u, ew, ex, ey, ez, eA, G, eB, eC, eD int32
	var eE, eF, b9, ca, cb, aX, ag, eG, eH, eI, eJ, eK, eL, eM, ah, eN int32
	var eO, cc, eP, eQ, H, ai, aj, eR, cd, eS, ce, eT, eU, aY, eV, ak int32
	var eW, cf, al, eX, eY, cg, eZ, I, e0, ch, ci, aZ, a0, e1, e2, e3 int32
	var cj, e4, ck, e5, a1, a2, a3, a4, e6, e7, e8, e9, fa, fb, J, fc int32
	var fd, fe, cl, ff, cm, cn, j, v, l, fg, co, fh, a5, fi, cp, am int32
	var an, K, fj, cq, fk, fl, fm, fn, cr, ao, fo, fp, cs, ct, a6, r int32
	var w, fq, ap, a7, a8, fr, fs, ft, cu, fu, cv, fv, aq, ar, fw, x int32
	var fx, fy, fz, fA, fB, y, fC, fD, fE, fF, fG, fH, k, cw, cx, as int32
	var a9, at, fI, fJ, fK, fL, fM, fN, fO, ba, fP, bb, fQ, cy, cz, au int32
	var bc, fR, bd, be, bf, cA, fS, L, av, aw, ax, ay, fT, cB, fU, fV int32
	var bg, fW, bh, bi, bj, bk, bl, fX, fY, cC, fZ, cD, az, f0, cE, cF int32
	var cG, cH, cI, cJ, f1, f2, f3, f4, f5, f6, z, f7, f8, f9, cK, ga int32
	var s, gb, aA, gc, bm, bn, gd, ge, bo, gf, aB, bp, bq, br, gg, gh int32
	var gi, bs, N, O, A, gj, gk, gl, aC, gm, gn, gp, aD, gq, gr, gs int32
	var gt, gu, gv, gw, gx, bt, gy, gz, gA, gB, gC, gD, gE, gF, cL, gG int32
	var gH, gI, gJ, gK, gL, gM, cM, gN, gO, gP, gQ, gR, gS, gT, P, Q int32
	var R, S, gU, gV, gW, bu, bv, bw, bx, gX, gY, gZ, cN, cO, cP, cQ int32
	var g0, g1, by, g2, g3, g4, e, f, g, h, i, g5, g6, g7, g8, g9 int32
	var ha, T, hb, hc, hd int32
	U = 0
	cR = m.G1
	if cR == 2 {
		goto o
	}
	o = l0
	p = l1
	d = l2
	bz = U
	aE = U
p:
	c1 = m.G1
	if c1 == 2 {
		goto q
	}
	c = U
r:
	c8 = m.G1
	if c8 != 0 {
		goto s
	}
	V = base.B2i32(o <= 0)
t:
	c9 = m.G1
	if c9 == 0 {
		goto u
	}
	bD = U
	C = V
	W = aE
v:
	de = m.G1
	bE = 0
	if bD&base.B2i32(de == bE) == bE {
		goto w
	}
	E = o
	aa = C
	ab = W
x:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 1) != 0 {
		goto y
	}
	aR = p
z:
	et = m.G1
	if et == 0 {
		cn = E
		j = aR
		v = aa
		l = ab
		goto A
	}
	F = E
	b3 = aR
	aS = aa
	b4 = ab
B:
	eu = m.G1
	if eu == 0 {
		goto C
	}
	b7 = b3
	b8 = b4
D:
	aT = F
	aU = b7
	aV = aS
	aW = b8
E:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(c == 2) != 0 {
		goto F
	}
	cm = aU
G:
	cn = aT
	j = cm
	v = aV
	l = aW
A:
	fg = m.G1
	if fg == 0 {
		goto H
	}
	an = cn
	K = v
I:
	fj = m.G1
	if K != 0 {
		goto J
	}
	cq = 1
K:
	if cq != 0 {
		goto L
	}
	ao = an
M:
	fo = m.G1
	if fo == 0 {
		goto N
	}
	a6 = ao
	r = K
	w = l
O:
	fq = m.G1
	if fq == 0 {
		goto P
	}
	a8 = a6
Q:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 4) != 0 {
		goto R
	}
S:
	ft = m.G1
	if ft == 0 {
		goto T
	}
	cu = a8
U:
	fu = m.G1
	if fu == 0 {
		goto V
	}
	ar = cu
W:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(c == 5) != 0 {
		goto X
	}
	s = w
Y:
	gb = m.G1
	if gb == 0 {
		goto Z
	}
	aA = ar
aa:
	gc = m.G1
	if gc == 0 {
		goto ab
	}
	bn = aA
ac:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 6) != 0 {
		goto ad
	}
ae:
	bo = bn
h:
	gf = m.G1
	if gf == 0 {
		goto af
	}
	aB = bo
	bp = j
	bq = r
	br = s
ag:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(c == 7) != 0 {
		goto ah
	}
ai:
	gi = m.G1
	if gi == 0 {
		goto aj
	}
	bs = aB
	N = bp
	O = bq
	A = br
ak:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	aC = bs
am:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
	aD = aC
ao:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 10) != 0 {
		goto ap
	}
aq:
	gT = m.G1
	if gT == 0 {
		goto ar
	}
	P = aD
	Q = N
	R = O
	S = A
b:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 11) != 0 {
		goto as
	}
at:
	gW = m.G1
	if gW == 0 {
		goto au
	}
	bu = P
	bv = Q
	bw = R
	bx = S
av:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(c == 12) != 0 {
		goto aw
	}
ax:
	gZ = m.G1
	if gZ == 0 {
		goto ay
	}
	cN = bu
	cO = bv
	cP = bw
	cQ = bx
az:
	g0 = m.G1
	if g0 == 0 {
		goto aA
	}
	by = cN
aB:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 13) != 0 {
		goto aC
	}
aD:
	g4 = m.G1
	if g4 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	o = cW
	p = cX
	d = cY
	bz = c0
	aE = cZ
	goto p
a:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = i
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = g
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 20
	m.StepsLeft = b
	return 0
q:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c = c7
	goto r
s:
	V = bz
	goto t
u:
	if V != 0 {
		F = o
		b3 = p
		aS = V
		b4 = aE
		goto B
	}
	bA = 2
	da = *(*int32)(unsafe.Add(a, uint32(o<<(uint(bA)%32)+p-4)))
	db = m.G0
	bB = 16
	aF = db - bB
	m.G0 = aF
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bC
	dc = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dd = Fn8580(m, dc)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + bB
	bD = base.B2i32(dd == 0)
	C = da
	W = bA
	goto v
w:
	df = m.G1
	bF = 0
	if base.B2i32(df == bF)|base.B2i32(c == bF) != 0 {
		goto aF
	}
	aL = W
aG:
	dQ = m.G1
	if dQ == 0 {
		goto aH
	}
	bT = o
	bU = C
aI:
	E = bT
	aa = bU
	ab = aL
	goto x
aF:
	aG = 0
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	t = C
	bH = aG
aK:
	dn = m.G1
	if dn == 2 {
		goto aL
	}
	aH = aG
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	X = bH
	bJ = aG
aO:
	dv = m.G1
	if dv == 0 {
		goto aP
	}
	Y = X
aQ:
	dw = m.G1
	bK = 0
	if base.B2i32(dw == bK)|base.B2i32(aH == bK) != 0 {
		goto aR
	}
	aI = t
aS:
	dz = m.G1
	if dz == 0 {
		goto aT
	}
	D = aI
	bL = Y
aU:
	dA = m.G1
	if dA == 0 {
		goto aV
	}
	aJ = bL
aW:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aH == 1) != 0 {
		goto aX
	}
	bN = D
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dP = m.G1
	if dP == 1 {
		e = o
		f = p
		g = C
		h = W
		i = 0
		goto a
	}
	aL = aK
	goto aG
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bG)))
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	t = dl
	bH = dm
	goto aK
i:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bQ
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bO
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	aK = 0
	goto c
aL:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aH = dt
	goto aM
aN:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	X = bI
	bJ = bI & 32768
	goto aO
aP:
	if bJ != 0 {
		D = t
		bL = X
		goto aU
	}
	Y = int32(uint32(X)>>16) & 15
	goto aQ
aR:
	m.StepsLeft = b - 1
	dx = Fn4738(m, t, Y)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bO = t
		bP = Y
		bQ = 0
		goto i
	}
	aI = dx
	goto aS
aT:
	aK = aI
	goto c
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aJ = dB
	goto aW
aX:
	m.StepsLeft = b - 1
	dD = Fn4738(m, D, aJ)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dE = m.G1
	if dE == bM {
		bO = D
		bP = aJ
		bQ = bM
		goto i
	}
	bN = dD
	goto aY
aZ:
	aK = bN
	goto c
aH:
	Z = o - 1
	bS = base.B2i32(Z == 0)
	if Z == 0 {
		aT = Z
		aU = p
		aV = bS
		aW = aL
		goto E
	}
	bT = Z
	bU = bS
	goto aI
y:
	aM = 0
	dS = m.G1
	if dS == 2 {
		goto a0
	}
	q = E
	ad = p
	bV = aM
	aN = aM
a1:
	d1 = m.G1
	if d1 == 2 {
		goto a2
	}
	aO = aM
a3:
	d8 = m.G1
	if d8 == 0 {
		goto a4
	}
	ae = bV
a5:
	ea = m.G1
	bW = 0
	if base.B2i32(ea == bW)|base.B2i32(aO == bW) != 0 {
		goto a6
	}
	n = ae
a7:
	ed = m.G1
	if ed != 0 {
		goto a8
	}
	aP = base.B2i32(q <= 0)
a9:
	ee = m.G1
	if ee == 0 {
		goto ba
	}
bb:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aO == 1) != 0 {
		goto bc
	}
bd:
	eh = m.G1
	if eh == 0 {
		goto be
	}
d:
	ei = m.G1
	if ei == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = 1
	es = m.G1
	if es == b2 {
		e = E
		f = p
		g = aa
		h = ab
		i = b2
		goto a
	}
	aR = aQ
	goto z
a0:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = dX
	ad = d0
	bV = dY
	aN = dZ
	goto a1
j:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = b1
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	aQ = 0
	goto e
a2:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aO = d7
	goto a3
a4:
	d9 = *(*int32)(unsafe.Add(a, _consts[46]))
	ae = d9
	goto a5
a6:
	m.StepsLeft = b - 1
	eb = Fn3056(m, ae, q)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bZ = ae
		b0 = aN
		b1 = 0
		goto j
	}
	n = eb
	goto a7
a8:
	aP = aN
	goto a9
ba:
	if aP != 0 {
		goto d
	}
	if ad == 0 {
		goto d
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3060(m, n, 0, q, ad, n)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eg = m.G1
	if eg == bX {
		bZ = n
		b0 = aP
		b1 = bX
		goto j
	}
	goto bd
be:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if bY&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(n+12))) = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bY&-4161537 | q<<15
	aQ = n
	goto e
bf:
	aQ = n
	goto e
C:
	b5 = 2
	b6 = base.B2i32(F < 0)
	if F < 0 {
		aB = F
		bp = b6
		bq = aS
		br = b5
		goto ag
	}
	b7 = b6
	b8 = b5
	goto D
F:
	u = 0
	ew = m.G1
	if ew == 2 {
		goto bg
	}
	b9 = u
	ca = u
	cb = u
	aX = u
	ag = u
bh:
	eG = m.G1
	if eG == 2 {
		goto bi
	}
	ah = u
bj:
	eN = m.G1
	if eN == 0 {
		goto bk
	}
	H = b9
	ai = ca
	aj = cb
bl:
	eR = m.G1
	if ai != 0 {
		goto bm
	}
	cd = 1
bn:
	if cd != 0 {
		goto bo
	}
	ak = H
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
	al = ai
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ah == 1) != 0 {
		goto bs
	}
	I = ak
bt:
	e0 = m.G1
	if e0 == 0 {
		goto bu
	}
	aZ = al
	a0 = ag
bv:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(ah == 2) != 0 {
		goto bw
	}
	cj = aX
bx:
	e4 = m.G1
	if e4 == 0 {
		goto by
	}
bz:
	ck = I
bA:
	e5 = m.G1
	if e5 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ff = m.G1
	if ff == 1 {
		e = aT
		f = aU
		g = aV
		h = aW
		i = 2
		goto a
	}
	cm = cl
	goto G
bg:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(G)+16))
	b9 = eB
	ca = eC
	cb = eD
	aX = eF
	ag = eE
	goto bh
f:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = a4
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aX
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 20
	cl = 0
	goto k
bi:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	ah = eM
	goto bj
bk:
	eO = m.G0
	cc = eO - 16
	m.G0 = cc
	eP = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	eQ = Fn4572(m, 24)
	a = m.M
	b = m.StepsLeft
	H = eP
	ai = base.B2i32(eQ == 0)
	aj = cc
	goto bl
bm:
	cd = eR
	goto bn
bo:
	eS = m.G1
	ce = 0
	if base.B2i32(eS == ce)|base.B2i32(ah == ce) != 0 {
		goto bC
	}
	aY = H
bD:
	eV = m.G1
	if eV == 0 {
		ck = aY
		goto bA
	}
	ak = aY
	goto bp
bC:
	m.StepsLeft = b - 1
	eT = Fn4456(m, H, 8199, 24)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		a1 = H
		a2 = ai
		a3 = ag
		a4 = 0
		goto f
	}
	aY = eT
	goto bD
bq:
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cf
	al = cf
	goto br
bs:
	m.StepsLeft = b - 1
	eY = Fn4455(m, al, ak, 7, 24)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eZ = m.G1
	if eZ == cg {
		a1 = ak
		a2 = al
		a3 = ag
		a4 = cg
		goto f
	}
	I = eY
	goto bt
bu:
	ch = I + 20
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = I + 12
	*(*int64)(unsafe.Add(a, uint32(ci))) = 0
	aZ = ch
	a0 = ci
	goto bv
bw:
	m.StepsLeft = b - 1
	e2 = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		a1 = I
		a2 = aZ
		a3 = a0
		a4 = 2
		goto f
	}
	cj = e2
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cj
	goto bz
bB:
	m.G0 = aj + 16
	cl = ck
	goto k
H:
	if l != 2 {
		goto bE
	}
bF:
	fi = base.B2i32(d == 0)
	if d == 0 {
		P = fi
		Q = j
		R = v
		S = l
		goto b
	}
	cp = d & 3
	if cp != 0 {
		P = cp
		Q = j
		R = v
		S = l
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am&2048 != 0 {
		P = am
		Q = j
		R = v
		S = l
		goto b
	}
	an = am
	K = base.B2i32(am&16415 != 16389)
	goto I
bE:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if co&32768 == 0 {
		goto bG
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l+28)))
	a5 = fh
bH:
	if a5 != 0 {
		bs = a5
		N = j
		O = v
		A = l
		goto ak
	}
	goto bF
bG:
	a5 = int32(uint32(co)>>16) & 15
	goto bH
J:
	cq = fj
	goto K
L:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 3) != 0 {
		goto bI
	}
bJ:
	fm = m.G1
	if fm != 0 {
		goto bK
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = fn
bL:
	ao = cr
	goto M
bI:
	m.StepsLeft = b - 1
	Fn7557(m, d)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		e = an
		f = j
		g = K
		h = l
		i = 3
		goto a
	}
	goto bJ
bK:
	cr = an
	goto bL
N:
	fp = base.B2i32(ao&31 != 12)
	if ao&31 != 12 {
		bu = fp
		bv = j
		bw = K
		bx = l
		goto av
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ct = cs & -2
	a6 = ct
	r = ct
	w = cs
	goto O
P:
	ap = a6
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17965540 {
		cu = ap
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if a7 != 0 {
		ap = a7
		goto bM
	}
	a8 = a7
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4012(m, r, 17965540)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		e = a8
		f = j
		g = r
		h = w
		i = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cv = d + 20
	if w&1 == 0 {
		goto bN
	}
	aq = cv
bO:
	if aq == 0 {
		cN = aq
		cO = j
		cP = r
		cQ = w
		goto az
	}
	ar = aq
	goto W
bN:
	fv = *(*int32)(unsafe.Add(a, uint32(cv)))
	aq = fv
	goto bO
X:
	x = 0
	fx = m.G1
	if fx == 2 {
		goto bP
	}
	k = j
	cw = x
	cx = x
	as = x
	a9 = x
	at = x
bQ:
	fI = m.G1
	if fI == 2 {
		goto bR
	}
	ba = x
bS:
	fP = m.G1
	if fP != 0 {
		goto bT
	}
	bb = base.B2i32(k == 0)
bU:
	fQ = m.G1
	if fQ == 0 {
		goto bV
	}
	au = bb
	bc = cx
bW:
	fR = m.G1
	if fR == 0 {
		goto bX
	}
	L = au
	av = bc
	aw = as
	ax = a9
	ay = at
bY:
	fT = m.G1
	cB = 0
	if base.B2i32(fT == cB)|base.B2i32(ba == cB) != 0 {
		goto bZ
	}
	bg = av
b0:
	fW = m.G1
	if fW == 0 {
		goto b1
	}
b2:
	bh = L
	bi = bg
	bj = aw
	bk = ax
	bl = ay
l:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ba == 1) != 0 {
		goto b3
	}
	cD = k
b4:
	az = cD
g:
	f0 = m.G1
	if f0 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ga = m.G1
	if ga == 1 {
		e = ar
		f = j
		g = r
		h = w
		i = 5
		goto a
	}
	s = cK
	goto Y
bP:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 24
	fB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k = fC
	cw = fD
	cx = fH
	as = fE
	a9 = fF
	at = fG
	goto bQ
n:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cJ
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cI
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 24
	cK = 0
	goto m
bR:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	ba = fO
	goto bS
bT:
	bb = cw
	goto bU
bV:
	if bb != 0 {
		az = k
		goto g
	}
	if k&3 != 0 {
		az = k
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	cz = cy & 2048
	if cz != 0 {
		az = k
		goto g
	}
	au = cy & 16789504
	bc = cz
	goto bW
bX:
	if au != 0 {
		bh = au
		bi = bc
		bj = as
		bk = a9
		bl = at
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	be = k + 16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf <= bd {
		bh = bd
		bi = bf
		bj = as
		bk = be
		bl = at
		goto l
	}
	cA = k + 20
	fS = *(*int32)(unsafe.Add(a, uint32(cA)))
	L = bd
	av = bf
	aw = fS
	ax = be
	ay = cA
	goto bY
bZ:
	m.StepsLeft = b - 1
	fU = Fn4606(m, aw, L, 4, av)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		cE = L
		cF = av
		cG = aw
		cH = ax
		cI = ay
		cJ = 0
		goto n
	}
	bg = fU
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(ax))) = L
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	goto b2
b3:
	m.StepsLeft = b - 1
	fY = Fn6070(m, k)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fZ = m.G1
	if fZ == cC {
		cE = bh
		cF = bi
		cG = bj
		cH = bk
		cI = bl
		cJ = cC
		goto n
	}
	cD = fY
	goto b4
b5:
	cK = az
	goto m
Z:
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	aA = base.B2i32(s == 0)
	goto aa
ab:
	if aA != 0 {
		bo = aA
		goto h
	}
	bm = s & 3
	if bm != 0 {
		bo = bm
		goto h
	}
	bn = bm
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4460(m, d, s)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		e = bn
		f = j
		g = r
		h = s
		i = 6
		goto a
	}
	goto ae
af:
	m.StepsLeft = b
	return d
ah:
	m.StepsLeft = b - 1
	Fn8594(m, aB, 0, -1)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		e = aB
		f = bp
		g = bq
		h = br
		i = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	gk = Fn4778(m, A)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		e = bs
		f = N
		g = O
		h = A
		i = 8
		goto a
	}
	aC = gk
	goto am
an:
	m.StepsLeft = b - 1
	gn = Fn3469(m, 16836957, aC)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		e = aC
		f = N
		g = O
		h = A
		i = 9
		goto a
	}
	aD = gn
	goto ao
ap:
	gr = m.G1
	if gr == 2 {
		goto b6
	}
	bt = aD
b7:
	gy = m.G1
	gz = m.G1
	if gz == 2 {
		goto b8
	}
	cL = 0
b9:
	if base.B2i32(gy == 0)|base.B2i32(cL == 0) != 0 {
		goto ca
	}
cb:
	gH = m.G1
	if gH == 0 {
		goto cc
	}
cd:
	gS = m.G1
	if gS == 1 {
		e = aD
		f = N
		g = O
		h = A
		i = 10
		goto a
	}
	goto aq
b6:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bt = gx
	goto b7
ce:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + cM
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bt
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cM
	goto cd
b8:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cL = gF
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4127(m, bt, 6, 10)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn4096(m, d)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = P
		f = Q
		g = R
		h = S
		i = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn4013(m, d, 16797160)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = bu
		f = bv
		g = bw
		h = bx
		i = 12
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	g1 = *(*int32)(unsafe.Add(a, _consts[15]))
	by = g1
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3986(m, by, 16797148, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		e = by
		f = cO
		g = cP
		h = cQ
		i = 13
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4058(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dc, dd, de, df, dg, aE, dh, di, dj, d, bv, aF, dk, dl, dm int32
	var dn, do, dp, dq, j, dr, ds, Q, dt, bw, du, dv, dw, dx, dy, bx int32
	var dz, dA, R, aG, dB, dC, dD, dE, dF, dG, dH, dI, by, dJ, dK, bz int32
	var dL, dM, dN, dO, dP, dQ, dR, bA, dS, dT, dU, bB, dV, S, dW, T int32
	var dX, dY, U, dZ, d0, d1, d2, d3, d4, bC, d5, d6, V, aH, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, bD, ef, eg, bE, eh, ei, ej, ek, el, em int32
	var en, bF, eo, ep, eq, bG, bH, er, k, es, et, v, bI, eu, ev, ew int32
	var ex, ey, ez, eA, eB, W, eC, eD, eE, eF, eG, eH, eI, aI, eJ, bJ int32
	var eK, eL, X, eM, eN, eO, eP, eQ, eR, Y, eS, eT, eU, eV, aJ, l int32
	var aK, bK, eW, eX, eY, eZ, e0, e1, e2, n, e3, e4, bL, o, e5, bM int32
	var aL, e6, e7, e8, e9, fa, bN, fb, fc, bO, aM, fd, fe, ff, fg, fh int32
	var fi, fj, aN, fk, fl, Z, fm, bP, fn, fo, e, fp, fq, aO, fr, fs int32
	var bQ, ft, fu, fv, bR, bS, bT, fw, fx, fy, fz, fA, fB, bU, fC, fD int32
	var fE, bV, fF, f, fG, aa, fH, w, fI, fJ, fK, fL, fM, p, fN, fO int32
	var fP, fQ, fR, fS, ab, aP, bW, bX, bY, bZ, fT, fU, fV, fW, fX, fY int32
	var fZ, b0, f0, b1, b2, f1, b3, b4, b5, aQ, b6, ac, aR, b7, aS, f2 int32
	var f3, b8, h, aT, f4, f5, f6, f7, f8, b9, aU, aV, f9, ca, cb, ga int32
	var gb, gc, aW, cc, cd, gd, ge, gf, gg, gh, gi, gj, gk, q, gl, gm int32
	var gn, ad, ce, gp, aX, gq, gr, ae, cf, cg, aY, gs, ch, gt, gu, ci int32
	var af, x, gv, y, gw, gx, gy, gz, gA, r, gB, gC, gD, gE, gF, gG int32
	var ag, aZ, cj, ck, cl, cm, gH, gI, gJ, gK, gL, gM, gN, cn, gO, co int32
	var cp, gP, cq, cr, cs, a0, ct, ah, a1, cu, a2, gQ, gR, cv, i, a3 int32
	var gS, gT, gU, gV, gW, cw, a4, a5, gX, cx, cy, gY, gZ, g0, a6, cz int32
	var cA, g1, g2, g3, g4, g5, g6, g7, g8, s, g9, ha, hb, ai, hc, aj int32
	var hd, cB, a7, a8, he, hf, hg, a9, hh, ba, hi, hj, hk, hl, hm, bb int32
	var hn, ho, hp, c, cC, z, hq, hr, hs, ht, hu, hv, hw, A, hx, B int32
	var hy, ak, al, am, hz, cD, hA, cE, hB, hC, hD, cF, t, hE, hF, an int32
	var cG, hG, cH, hH, hI, hJ, cI, hK, ao, ap, hL, cJ, hM, hN, hO, aq int32
	var ar, hP, hQ, hR, as, at, au, hS, hT, hU, hV, hW, hX, bc, hY, hZ int32
	var h0, h1, h2, C, D, E, F, h3, h4, h5, h6, h7, h8, av, h9, ia int32
	var ib, cK, cL, ic, cM, id, cN, cO, ie, ig, ih, ii, ij, cP, ik, il int32
	var im, in, io, cQ, ip, G, iq, cR, cS, bd, be, ir, u, is, it, iu int32
	var iv, iw, H, ix, iy, iz, iA, iB, cT, cU, cV, bf, aw, iC, iD, iE int32
	var iF, iG, iH, iI, ax, iJ, iK, cW, iL, iM, I, ay, az, iN, cX, iO int32
	var cY, iP, iQ, bg, iR, aA, iS, cZ, aB, iT, iU, c0, iV, J, iW, c1 int32
	var c2, bh, bi, iX, iY, iZ, c3, i0, c4, i1, bj, bk, bl, bm, i2, i3 int32
	var i4, i5, i6, i7, K, i8, i9, ja, c5, jb, c6, bn, aC, c7, jc, jd int32
	var bo, je, jf, jg, jh, ji, jj, bp, jk, jl, jm, aD, bq, br, jn, jo int32
	var jp, jq, jr, js, jt, bs, ju, c8, jv, jw, jx, c9, jy, jz, da, jA int32
	var jB, jC, jD, jE, jF, bt, jG, jH, jI, jJ, db, jK, L, N, O, P int32
	var jL, jM, jN, jO, jP, jQ, bu, jR, jS, jT int32
	_, _, _, _ = fs, ga, gY, jx
	g = 0
	dc = m.G1
	if dc == 2 {
		goto u
	}
	d = l0
	bv = g
	aF = g
v:
	dk = m.G1
	if dk == 2 {
		goto w
	}
	j = g
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	Q = bv
z:
	dt = m.G1
	bw = 0
	if base.B2i32(dt == bw)|base.B2i32(j == bw) != 0 {
		goto A
	}
	S = Q
B:
	dW = m.G1
	if dW != 0 {
		goto C
	}
	T = base.B2i32(S != 2)
D:
	dX = m.G1
	if dX == 0 {
		goto E
	}
	U = S
F:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(j == 1) != 0 {
		goto G
	}
	k = U
H:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto I
	}
	v = base.B2i32(k == 2)
J:
	if v != 0 {
		goto K
	}
	bI = 1
L:
	if bI != 0 {
		goto M
	}
	bd = k
	be = v
N:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(j == 3) != 0 {
		goto O
	}
	c6 = bd
P:
	bn = d
	aC = c6
	c7 = be
Q:
	jc = m.G1
	if jc == 0 {
		goto R
	}
	bo = c7
S:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
U:
	db = aC
V:
	jK = m.G1
	if jK == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aE)))
	di = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	d = dh
	bv = dj
	aF = di
	goto v
a:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = P
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = L
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = O
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 12
	m.StepsLeft = b
	return 0
w:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	j = dq
	goto x
y:
	ds = *(*int32)(unsafe.Add(a, _consts[49]))
	Q = ds
	goto z
A:
	du = m.G1
	if du == 2 {
		goto X
	}
	R = d
	aG = Q
Y:
	dB = m.G1
	dC = m.G1
	if dC == 2 {
		goto Z
	}
	by = 0
aa:
	if base.B2i32(dB == 0)|base.B2i32(by == 0) != 0 {
		goto ab
	}
	bz = R
ac:
	dL = m.G1
	if dL == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dV = m.G1
	if dV == 1 {
		L = d
		N = Q
		O = aF
		P = 0
		goto a
	}
	S = bB
	goto B
X:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bx)))
	dA = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	R = dz
	aG = dA
	goto Y
ae:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = R
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aG
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	bB = 0
	goto k
Z:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	by = dI
	goto aa
ab:
	m.StepsLeft = b - 1
	dJ = Fn8478(m, R, aG, 2)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto ae
	}
	bz = dJ
	goto ac
ad:
	bB = bz
	goto k
C:
	T = aF
	goto D
E:
	if T != 0 {
		db = S
		goto V
	}
	dY = *(*int32)(unsafe.Add(a, _consts[50]))
	U = dY
	goto F
G:
	d0 = m.G1
	if d0 == 2 {
		goto af
	}
	V = d
	aH = U
ag:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto ah
	}
	bD = 0
ai:
	if base.B2i32(d7 == 0)|base.B2i32(bD == 0) != 0 {
		goto aj
	}
	bE = V
ak:
	eh = m.G1
	if eh == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = 1
	er = m.G1
	if er == bH {
		L = d
		N = U
		O = T
		P = bH
		goto a
	}
	k = bG
	goto H
af:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	V = d5
	aH = d6
	goto ag
am:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = V
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aH
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 8
	bG = 0
	goto l
ah:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bD = ee
	goto ai
aj:
	m.StepsLeft = b - 1
	ef = Fn8478(m, V, aH, 2)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto am
	}
	bE = ef
	goto ak
al:
	bG = bE
	goto l
I:
	v = T
	goto J
K:
	bI = es
	goto L
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(j == 2) != 0 {
		goto an
	}
	G = k
ao:
	iq = m.G1
	if iq == 0 {
		goto ap
	}
	cS = v
aq:
	bd = G
	be = cS
	goto N
an:
	ev = m.G1
	if ev == 2 {
		goto ar
	}
	W = k
as:
	eC = m.G1
	if eC == 2 {
		goto at
	}
	aI = g
au:
	eJ = m.G1
	bJ = 0
	if base.B2i32(eJ == bJ)|base.B2i32(aI == bJ) != 0 {
		goto av
	}
	X = W
aw:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(aI == 1) != 0 {
		goto ax
	}
	cM = X
ay:
	id = m.G1
	if id == 0 {
		cQ = cM
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ip = m.G1
	if ip == 1 {
		L = d
		N = k
		O = v
		P = 2
		goto a
	}
	G = cQ
	goto ao
ar:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	W = eB
	goto as
n:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = cO
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	cP = 4
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + cP
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = cN
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + cP
	cQ = 0
	goto m
at:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aI = eI
	goto au
av:
	m.StepsLeft = b - 1
	eK = Fn5656(m, W)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		cN = W
		cO = 0
		goto n
	}
	X = eK
	goto aw
ax:
	eN = m.G1
	if eN == 2 {
		goto az
	}
	aJ = 0
	l = X
	aK = g
	bK = g
aA:
	eW = m.G1
	if eW == 2 {
		goto aB
	}
	n = g
aC:
	e3 = m.G1
	if e3 == 0 {
		goto aD
	}
	o = bK
aE:
	e5 = m.G1
	bM = 0
	if base.B2i32(e5 == bM)|base.B2i32(n == bM) != 0 {
		goto aF
	}
	f = aK
aG:
	fG = m.G1
	if fG == 0 {
		goto aH
	}
	aa = aJ
aI:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(n == 1) != 0 {
		goto aJ
	}
	aX = aa
aK:
	gq = m.G1
	gr = m.G1
	if gr != 0 {
		goto aL
	}
	ae = base.B2i32(aX == 0)
aM:
	if ae != 0 {
		goto aN
	}
	cf = 1
aO:
	if cf != 0 {
		goto aP
	}
	a7 = ae
	a8 = l
aQ:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(n == 3) != 0 {
		goto aR
	}
	a9 = a8
aS:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(n == 4) != 0 {
		goto aT
	}
aU:
	h2 = m.G1
	if h2 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cL = 1
	ic = m.G1
	if ic == cL {
		cN = X
		cO = cL
		goto n
	}
	cM = cK
	goto ay
az:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	eT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aJ = eV
	l = eS
	aK = eU
	bK = eT
	goto aA
b:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = F
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(av))) = D
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = E
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 16
	cK = 0
	goto o
aB:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	n = e2
	goto aC
aD:
	e4 = m.G0
	bL = e4 - 16
	m.G0 = bL
	o = bL
	goto aE
aF:
	aL = 0
	e6 = m.G1
	if e6 == 2 {
		goto aW
	}
	bO = aL
	aM = aL
aX:
	fd = m.G1
	if fd == 2 {
		goto aY
	}
	aN = aL
aZ:
	fk = m.G1
	if fk == 0 {
		goto a0
	}
	Z = bO
a1:
	fm = m.G1
	bP = 0
	if base.B2i32(fm == bP)|base.B2i32(aN == bP) != 0 {
		goto a2
	}
	e = Z
a3:
	fp = m.G1
	if fp == 0 {
		goto a4
	}
	aO = aM
a5:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aN == 1) != 0 {
		goto a6
	}
a7:
	fu = m.G1
	if fu == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fF = m.G1
	if fF == 1 {
		C = aJ
		D = l
		E = aK
		F = 0
		goto b
	}
	f = bV
	goto aG
aW:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(bN)))
	fc = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = fb
	aM = fc
	goto aX
q:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bT
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 8
	bV = 0
	goto p
aY:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aN = fj
	goto aZ
a0:
	fl = *(*int32)(unsafe.Add(a, _consts[51]))
	Z = fl
	goto a1
a2:
	m.StepsLeft = b - 1
	fn = Fn4456(m, Z, 8, 40)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bR = Z
		bS = aM
		bT = 0
		goto q
	}
	e = fn
	goto a3
a4:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fq | 16777216
	aO = e + 16
	goto a5
a6:
	m.StepsLeft = b - 1
	fs = Fn7443(m, aO, 17967296, 0)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ft = m.G1
	if ft == bQ {
		bR = e
		bS = aO
		bT = bQ
		goto q
	}
	goto a7
a8:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fv | 32768
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	bV = e
	goto p
aH:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	aa = o + 12
	goto aI
aJ:
	w = 0
	fI = m.G1
	if fI == 2 {
		goto a9
	}
	ab = l
	aP = aa
	bW = w
	bX = w
	bY = w
	bZ = w
ba:
	fT = m.G1
	if fT == 2 {
		goto bb
	}
	b0 = w
bc:
	f0 = m.G1
	if f0 == 0 {
		goto bd
	}
	b4 = ab
	b5 = bW
	aQ = bX
	b6 = bZ
be:
	ac = b4
	aR = b5
	b7 = bY
	aS = b6
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = m.G1
	if f2 == 0 {
		goto bg
	}
	h = aR
	aT = b7
bh:
	f4 = m.G1
	if f4 == 0 {
		goto bi
	}
	aU = h
	aV = aT
bj:
	f9 = m.G1
	ca = 0
	if base.B2i32(f9 == ca)|base.B2i32(b0 == ca) != 0 {
		goto bk
	}
c:
	gc = m.G1
	if gc == 0 {
		goto bl
	}
bm:
	ge = m.G1
	if ge == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = 1
	gp = m.G1
	if gp == ce {
		C = aa
		D = l
		E = f
		F = ce
		goto b
	}
	aX = ad
	goto aK
a9:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 24
	fM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	fO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ab = fN
	aP = fO
	bW = fP
	bX = fS
	bY = fQ
	bZ = fR
	goto ba
bo:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = cb
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 24
	ad = 0
	goto d
bb:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	b0 = fZ
	goto bc
bd:
	if ab == 0 {
		goto bp
	}
	b1 = ab + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f1 = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	if f1 == 0 {
		goto bq
	}
	b3 = 0
	b4 = b3
	b5 = b2
	aQ = b1
	b6 = b3
	goto be
bp:
	ad = 0
	goto d
bq:
	ad = 1
	goto d
bg:
	f3 = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	b8 = *(*int32)(unsafe.Add(a, uint32(f3+ac)))
	h = b8
	aT = base.B2i32(b8 == 0)
	goto bh
bi:
	if aT != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f5 = Fn7947(m, h)
	a = m.M
	b = m.StepsLeft
	if f5 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f6 = Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	if f6 != 0 {
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if h&1 != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	f8 = Fn7938(m, h)
	a = m.M
	b = m.StepsLeft
	b9 = f8
bs:
	aU = b9
	aV = f7
	goto bj
br:
	b9 = h<<8 | 14
	goto bs
bk:
	cb = 0
	m.StepsLeft = b - 1
	ga = Fn4742(m, aV, aU, 4754, cb)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto bo
	}
	goto c
bl:
	aW = aS + 1
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+8)))
	gd = base.B2i32(uint32(aW) < uint32(cd))
	if uint32(aW) < uint32(cd) {
		ac = ac + 4
		aR = cc
		b7 = gd
		aS = aW
		goto bf
	}
	goto bm
bn:
	ad = 1
	goto d
aL:
	ae = aX
	goto aM
aN:
	cf = gq
	goto aO
aP:
	cg = ae
	aY = l
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto bu
	}
	af = cg
	x = aY
bv:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(n == 2) != 0 {
		goto bw
	}
	aj = af
bx:
	hd = m.G1
	if aj != 0 {
		goto by
	}
	cB = 1
bz:
	if cB == 0 {
		cg = aj
		aY = x
		goto bt
	}
	a7 = aj
	a8 = x
	goto aQ
bu:
	ch = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(ch+86))))
	if gt&32 != 0 {
		goto bA
	}
	ci = 0
bB:
	af = o + 12
	x = ci
	goto bv
bA:
	gu = *(*int32)(unsafe.Add(a, uint32(ch+104)))
	ci = gu
	goto bB
bw:
	y = 0
	gw = m.G1
	if gw == 2 {
		goto bC
	}
	ag = x
	aZ = af
	cj = y
	ck = y
	cl = y
	cm = y
bD:
	gH = m.G1
	if gH == 2 {
		goto bE
	}
	cn = y
bF:
	gO = m.G1
	if gO == 0 {
		goto bG
	}
	cr = ag
	cs = cj
	a0 = ck
	ct = cm
bH:
	ah = cr
	a1 = cs
	cu = cl
	a2 = ct
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = m.G1
	if gQ == 0 {
		goto bJ
	}
	i = a1
	a3 = cu
bK:
	gS = m.G1
	if gS == 0 {
		goto bL
	}
	a4 = i
	a5 = a3
bM:
	gX = m.G1
	cx = 0
	if base.B2i32(gX == cx)|base.B2i32(cn == cx) != 0 {
		goto bN
	}
e:
	g0 = m.G1
	if g0 == 0 {
		goto bO
	}
bP:
	g2 = m.G1
	if g2 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hc = m.G1
	if hc == 1 {
		C = af
		D = x
		E = f
		F = 2
		goto b
	}
	aj = ai
	goto bx
bC:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 24
	gA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(r)))
	gC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ag = gB
	aZ = gC
	cj = gD
	ck = gG
	cl = gE
	cm = gF
	goto bD
bR:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cy
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 24
	ai = 0
	goto f
bE:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cn = gN
	goto bF
bG:
	if ag == 0 {
		goto bS
	}
	co = ag + 4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	gP = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if gP == 0 {
		goto bT
	}
	cq = 0
	cr = cq
	cs = cp
	a0 = co
	ct = cq
	goto bH
bS:
	ai = 0
	goto f
bT:
	ai = 1
	goto f
bJ:
	gR = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	cv = *(*int32)(unsafe.Add(a, uint32(gR+ah)))
	i = cv
	a3 = base.B2i32(cv == 0)
	goto bK
bL:
	if a3 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	gT = Fn7947(m, i)
	a = m.M
	b = m.StepsLeft
	if gT == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	gU = Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	if gU != 0 {
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if i&1 != 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	gW = Fn7938(m, i)
	a = m.M
	b = m.StepsLeft
	cw = gW
bV:
	a4 = cw
	a5 = gV
	goto bM
bU:
	cw = i<<8 | 14
	goto bV
bN:
	cy = 0
	m.StepsLeft = b - 1
	gY = Fn4742(m, a5, a4, 4754, cy)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bR
	}
	goto e
bO:
	a6 = a2 + 1
	cz = *(*int32)(unsafe.Add(a, uint32(a0)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+8)))
	g1 = base.B2i32(uint32(a6) < uint32(cA))
	if uint32(a6) < uint32(cA) {
		ah = ah + 4
		a1 = cz
		cu = g1
		a2 = a6
		goto bI
	}
	goto bP
bQ:
	ai = 1
	goto f
by:
	cB = hd
	goto bz
aR:
	m.StepsLeft = b - 1
	hf = Fn4778(m, f)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		C = a7
		D = a8
		E = f
		F = 3
		goto b
	}
	a9 = hf
	goto aS
aT:
	ba = 0
	hi = m.G1
	if hi == 2 {
		goto bW
	}
	c = f
	cC = ba
	z = ba
bX:
	hq = m.G1
	if hq == 2 {
		goto bY
	}
	A = ba
bZ:
	hx = m.G1
	if hx != 0 {
		goto b0
	}
	B = base.B2i32(c == 0)
b1:
	hy = m.G1
	if hy == 0 {
		goto b2
	}
	al = B
	am = z
b3:
	hz = m.G1
	if am != 0 {
		goto b4
	}
	cD = 1
b5:
	if cD != 0 {
		goto b6
	}
	t = al
b7:
	hE = m.G1
	hF = m.G1
	if hF != 0 {
		goto b8
	}
	an = base.B2i32(uint32(t) < 33554432)
b9:
	if an != 0 {
		goto ca
	}
	cG = 1
cb:
	if cG != 0 {
		goto cc
	}
cd:
	hJ = m.G1
	if hJ == 0 {
		goto ce
	}
	ao = t
	ap = an
cf:
	hL = m.G1
	if ap != 0 {
		goto cg
	}
	cJ = 1
ch:
	if cJ != 0 {
		goto ci
	}
cj:
	hO = m.G1
	if hO == 0 {
		goto g
	}
	aq = ao
	ar = ap
i:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(A == 3) != 0 {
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
g:
	h1 = m.G1
	if h1 == 1 {
		C = a7
		D = a9
		E = f
		F = 4
		goto b
	}
	goto aU
bW:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 12
	hm = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(bb)))
	ho = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	c = hn
	cC = ho
	z = hp
	goto bX
h:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = au
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = c
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = at
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 12
	goto g
bY:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	A = hw
	goto bZ
b0:
	B = cC
	goto b1
b2:
	if B != 0 {
		aq = B
		ar = z
		goto i
	}
	if c&3 != 0 {
		aq = B
		ar = z
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&2048 != 0 {
		aq = ak
		ar = z
		goto i
	}
	al = ak
	am = base.B2i32(ak&16415 != 16389)
	goto b3
b4:
	cD = hz
	goto b5
b6:
	hA = m.G1
	cE = 0
	if base.B2i32(hA == cE)|base.B2i32(A == cE) != 0 {
		goto cn
	}
co:
	hC = m.G1
	if hC != 0 {
		goto cp
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = hD
cq:
	t = cF
	goto b7
cn:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		as = al
		at = am
		au = 0
		goto h
	}
	goto co
cp:
	cF = al
	goto cq
b8:
	an = am
	goto b9
ca:
	cG = hE
	goto cb
cc:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(A == 1) != 0 {
		goto cr
	}
cs:
	hI = m.G1
	if hI == 0 {
		goto g
	}
	goto cd
cr:
	m.StepsLeft = b - 1
	Fn4727(m, c, 2617, 0)
	a = m.M
	b = m.StepsLeft
	cH = 1
	hH = m.G1
	if hH == cH {
		as = t
		at = an
		au = cH
		goto h
	}
	goto cs
ce:
	if t&32768 != 0 {
		cI = c + 16
		m.StepsLeft = b - 1
		Fn7452(m, cI)
		a = m.M
		b = m.StepsLeft
		hK = *(*int32)(unsafe.Add(a, uint32(c)))
		ao = cI
		ap = base.B2i32(hK&-33521664 != 32768)
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t & 16809983
	goto g
cg:
	cJ = hL
	goto ch
ci:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(A == 2) != 0 {
		goto ct
	}
cu:
	goto cj
ct:
	m.StepsLeft = b - 1
	Fn7484(m, ao)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		as = ao
		at = ap
		au = 2
		goto h
	}
	goto cu
ck:
	m.StepsLeft = b - 1
	Fn4096(m, c)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		as = aq
		at = ar
		au = 3
		goto h
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.G0 = o + 16
	cK = a9
	goto o
ap:
	cR = base.B2i32(G != 2)
	if G != 2 {
		bn = d
		aC = G
		c7 = cR
		goto Q
	}
	cS = cR
	goto aq
O:
	u = 0
	is = m.G1
	if is == 2 {
		goto cv
	}
	cT = u
	cU = u
	cV = u
	bf = u
	aw = u
cw:
	iC = m.G1
	if iC == 2 {
		goto cx
	}
	ax = u
cy:
	iJ = m.G1
	if iJ == 0 {
		goto cz
	}
	I = cT
	ay = cU
	az = cV
cA:
	iN = m.G1
	if ay != 0 {
		goto cB
	}
	cX = 1
cC:
	if cX != 0 {
		goto cD
	}
	aA = I
cE:
	iS = m.G1
	if iS == 0 {
		goto cF
	}
	aB = ay
cG:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(ax == 1) != 0 {
		goto cH
	}
	J = aA
cI:
	iW = m.G1
	if iW == 0 {
		goto cJ
	}
	bh = aB
	bi = aw
cK:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(ax == 2) != 0 {
		goto cL
	}
	c3 = bf
cM:
	i0 = m.G1
	if i0 == 0 {
		goto cN
	}
cO:
	c4 = J
cP:
	i1 = m.G1
	if i1 == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jb = m.G1
	if jb == 1 {
		L = d
		N = bd
		O = be
		P = 3
		goto a
	}
	c6 = c5
	goto P
cv:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 20
	iw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(H)))
	iy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cT = ix
	cU = iy
	cV = iz
	bf = iB
	aw = iA
	goto cw
j:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = bm
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bf
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 20
	c5 = 0
	goto r
cx:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	ax = iI
	goto cy
cz:
	iK = m.G0
	cW = iK - 16
	m.G0 = cW
	iL = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	iM = Fn4572(m, 24)
	a = m.M
	b = m.StepsLeft
	I = iL
	ay = base.B2i32(iM == 0)
	az = cW
	goto cA
cB:
	cX = iN
	goto cC
cD:
	iO = m.G1
	cY = 0
	if base.B2i32(iO == cY)|base.B2i32(ax == cY) != 0 {
		goto cR
	}
	bg = I
cS:
	iR = m.G1
	if iR == 0 {
		c4 = bg
		goto cP
	}
	aA = bg
	goto cE
cR:
	m.StepsLeft = b - 1
	iP = Fn4456(m, I, 8199, 24)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		bj = I
		bk = ay
		bl = aw
		bm = 0
		goto j
	}
	bg = iP
	goto cS
cF:
	cZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cZ
	aB = cZ
	goto cG
cH:
	m.StepsLeft = b - 1
	iU = Fn4455(m, aB, aA, 7, 24)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	iV = m.G1
	if iV == c0 {
		bj = aA
		bk = aB
		bl = aw
		bm = c0
		goto j
	}
	J = iU
	goto cI
cJ:
	c1 = J + 20
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = J + 12
	*(*int64)(unsafe.Add(a, uint32(c2))) = 0
	bh = c1
	bi = c2
	goto cK
cL:
	m.StepsLeft = b - 1
	iY = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		bj = J
		bk = bh
		bl = bi
		bm = 2
		goto j
	}
	c3 = iY
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = c3
	goto cO
cQ:
	m.G0 = az + 16
	c5 = c4
	goto r
R:
	jd = *(*int32)(unsafe.Add(a, _consts[49]))
	bo = jd
	goto S
T:
	jf = m.G1
	if jf == 2 {
		goto cT
	}
	aD = bn
	bq = bo
	br = aC
cU:
	jn = m.G1
	if jn == 2 {
		goto cV
	}
	bs = 0
cW:
	ju = m.G1
	c8 = 0
	if base.B2i32(ju == c8)|base.B2i32(bs == c8) != 0 {
		goto cX
	}
cY:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(bs == 1) != 0 {
		goto cZ
	}
c0:
	jz = m.G1
	if jz == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jJ = m.G1
	if jJ == 1 {
		L = bn
		N = aC
		O = bo
		P = 4
		goto a
	}
	goto U
cT:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 12
	jj = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(bp)))
	jl = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	aD = jk
	bq = jl
	br = jm
	goto cU
t:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = da
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = br
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 12
	goto s
cV:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	bs = jt
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn8491(m, aD)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		da = 0
		goto t
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	jx = Fn8494(m, aD, bq, br)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	jy = m.G1
	if jy == c9 {
		da = c9
		goto t
	}
	goto c0
W:
	m.StepsLeft = b
	return db
}
func Fn4175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b4, b5, b6, b7, b8, r, b9, ca, cb, cc, cd, ce, cf, v, w int32
	var s, ar, x, y, as, cg, ch, ci, cj, ck, cl, cm, z, cn, a3, A int32
	var co, cp, cq, cr, cs, a4, ct, cu, a5, a6, cv, cw, cx, cy, cz, cA int32
	var cB, a7, cC, cD, at, Y, cE, cF, a8, a9, ba, Z, au, bb, bc, cG int32
	var av, bd, cH, be, aw, ax, cI, bf, bg, cJ, cK, aa, cL, cM, cN, cO int32
	var cP, cQ, cR, bh, cS, cT, cU, bi, cV, B, cW, I, cX, cY, bj, ab int32
	var ay, cZ, bk, bl, bm, bn, h, bo, i, C, c0, bp, bq, c1, c, J int32
	var j, D, c2, br, d, bs, k, c3, f, bt, bu, bv, bw, E, F, t int32
	var G, bx, c4, ac, az, aA, aB, aC, c5, c6, by, c7, bz, K, l, n int32
	var g, o, e, c8, aD, aE, bA, ad, c9, bB, aF, da, db, dc, bC, ae int32
	var af, ag, L, ah, ai, aj, dd, de, df, dg, dh, di, bD, dj, dk, aG int32
	var N, dl, dm, dn, do, dp, dq, dr, ak, ds, bE, dt, bF, aH, du, dv int32
	var dw, dx, dy, bG, dz, dA, al, bH, dB, dC, dD, dE, dF, dG, dH, bI int32
	var dI, dJ, aI, dK, bJ, dL, dM, bK, dN, dO, dP, dQ, dR, dS, dT, bL int32
	var dU, dV, dW, bM, dX, aJ, dY, p, dZ, d0, am, d1, bN, d2, d3, d4 int32
	var d5, d6, bO, d7, d8, an, bP, d9, ea, eb, ec, ed, ee, ef, bQ, eg int32
	var eh, aK, ei, bR, ej, ek, bS, el, em, en, eo, ep, eq, er, bT, es int32
	var et, eu, bU, bV, ev, ao, ew, bW, ex, ey, ez, eA, eB, aL, eC, eD int32
	var eE, O, aM, bX, eF, eG, eH, eI, eJ, eK, eL, aN, eM, eN, H, aO int32
	var aP, eO, bY, eP, eQ, aQ, eR, aR, eS, eT, aS, eU, bZ, eV, eW, eX int32
	var b0, b1, eY, eZ, e0, e1, e2, e3, aT, e4, e5, e6, e7, e8, e9, fa int32
	var aU, aV, aW, fb, fc, fd, fe, ff, fg, b2, fh, fi, fj, aX, fk, aY int32
	var fl, P, ap, aq, aZ, a0, a1, a2, fm, fn, fo, b3, fp, Q, R, S int32
	var T, U, V, W, X, fq, fr, fs, ft, fu, fv, u, fw, fx, fy int32
	q = 0
	b4 = m.G1
	if b4 == 2 {
		goto q
	}
	v = l0
	w = l1
	s = l2
	ar = q
	x = q
	y = q
	as = q
r:
	cg = m.G1
	if cg == 2 {
		goto s
	}
	z = q
t:
	cn = m.G1
	a3 = 0
	if base.B2i32(cn == a3)|base.B2i32(z == a3) != 0 {
		goto u
	}
	B = as
v:
	cW = m.G1
	if cW != 0 {
		goto w
	}
	I = base.B2i32(0 < v)
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	ab = v
	ay = I
z:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	bk = y
B:
	bl = ab
	bm = w
	bn = s
	h = ay
	bo = x
	i = bk
	C = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto D
	}
	c = bl
	J = bm
	j = bn
	D = bo
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	ac = c
	az = J
	aA = j
	aB = D
	aC = i
G:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(z == 1) != 0 {
		goto H
	}
	bz = h
I:
	K = ac
	l = az
	n = aA
	g = bz
	o = aB
	e = aC
c:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	bA = K
	ad = C
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	aF = bA
M:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	bC = g
O:
	ae = aF
	af = l
	ag = n
	L = bC
	ah = o
	ai = e
	aj = ad
h:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(z == 3) != 0 {
		goto P
	}
	aY = ae
Q:
	fl = m.G1
	if fl == 0 {
		goto R
	}
	P = aY
	ap = af
	aq = ag
	aZ = L
	a0 = ah
	a1 = ai
	a2 = aj
i:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(z == 4) != 0 {
		goto S
	}
	b3 = P
T:
	fp = m.G1
	if fp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	v = b9
	w = cf
	s = ca
	ar = cb
	x = cc
	y = cd
	as = ce
	goto r
b:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = X
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = W
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 28
	m.StepsLeft = b
	return 0
s:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	z = cm
	goto t
u:
	A = 0
	co = m.G1
	if co == 2 {
		goto V
	}
	a5 = A
	a6 = A
W:
	cv = m.G1
	if cv == 2 {
		goto X
	}
	a7 = A
Y:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	ba = A
	Z = a5
	au = a6
	bb = A
	bc = A
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	ax = Z
ac:
	cI = m.G1
	bf = 0
	if base.B2i32(cI == bf)|base.B2i32(a7 == bf) != 0 {
		goto ad
	}
ae:
	cK = m.G1
	if cK == 0 {
		goto af
	}
	aa = ax
e:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cV = m.G1
	if cV == 1 {
		Q = v
		R = w
		S = s
		T = ar
		U = x
		V = y
		W = as
		X = 0
		goto b
	}
	B = bi
	goto v
V:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = cu
	a6 = ct
	goto W
ah:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bg
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ax
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	bi = 0
	goto j
X:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a7 = cB
	goto Y
Z:
	cD = m.G0
	at = cD - 16
	m.G0 = at
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	cF = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	a8 = cE + cF<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	ba = a9
	Z = 0
	au = at
	bb = a8
	bc = base.B2i32(uint32(a8) <= uint32(a9))
	goto aa
ab:
	if bc != 0 {
		aa = Z
		goto e
	}
	av = ba
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(av+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cH&128 == 0 {
		goto aj
	}
	be = av + 28
	if uint32(be) < uint32(bb) {
		av = be
		goto ai
	}
	aa = Z
	goto e
aj:
	m.StepsLeft = b - 1
	aw = Fn8600(m, bd)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		aa = aw
		goto e
	}
	ax = aw
	goto ac
ad:
	bg = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16882294, bg)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = au + 16
	bi = aa
	goto j
w:
	I = ar
	goto x
y:
	if I != 0 {
		P = v
		ap = w
		aq = s
		aZ = I
		a0 = x
		a1 = y
		a2 = B
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, _consts[52]))
	if cY != s {
		P = v
		ap = w
		aq = s
		aZ = I
		a0 = x
		a1 = y
		a2 = B
		goto i
	}
	bj = 0
	ab = base.B2i32(B == bj)
	ay = bj
	goto z
A:
	if ab != 0 {
		ae = ab
		af = w
		ag = s
		L = ay
		ah = x
		ai = y
		aj = B
		goto h
	}
	bk = 0
	goto B
D:
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = C + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = c1
	J = bp
	j = bq
	D = base.B2i32(bp&2097152 == 0)
	goto E
F:
	if D == 0 {
		goto ak
	}
	bt = J & 524288
	if bt != 0 {
		K = c
		l = bt
		n = j
		g = h
		o = D
		e = i
		goto c
	}
	bu = base.B2i32(c != 2)
	if c != 2 {
		E = c
		F = bu
		t = j
		G = D
		goto a
	}
	K = c
	l = bu
	n = j
	g = h
	o = D
	e = i
	goto c
a:
	if i != 0 {
		goto al
	}
	bx = E
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = c4
	az = F
	aA = t
	aB = G
	aC = bx
	goto G
k:
	switch f {
	case 0:
		E = k
		F = f
		t = 18723716
		G = d
		goto a
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	bv = f & 1
	if bv != 0 {
		goto ap
	}
	bw = 18725212
aq:
	E = k
	F = bv
	t = bw
	G = d
	goto a
ak:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	d = c + 4
d:
	bs = J & 524288
	if bs != 0 {
		K = bs
		l = J
		n = j
		g = h
		o = d
		e = i
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = base.B2i32(k == 2)
	if k == 2 {
		K = k
		l = c3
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
	E = k
	F = f
	t = f + 4
	G = d
	goto a
l:
	switch c {
	case 0:
		d = 18723716
		goto d
	default:
	case 2:
		goto ar
	case 6:
		goto as
	}
	if c&1 != 0 {
		goto at
	}
	br = 18725212
au:
	d = br
	goto d
as:
	d = 18723712
	goto d
ar:
	d = 18723708
	goto d
at:
	br = 18723644
	goto au
ao:
	E = k
	F = f
	t = 18723712
	G = d
	goto a
an:
	E = k
	F = f
	t = 18723708
	G = d
	goto a
ap:
	bw = 18723644
	goto aq
al:
	bx = i
	goto am
H:
	m.StepsLeft = b - 1
	c6 = Fn8542(m, ac, h)
	a = m.M
	b = m.StepsLeft
	by = 1
	c7 = m.G1
	if c7 == by {
		Q = ac
		R = az
		S = aA
		T = h
		U = aB
		V = aC
		W = C
		X = by
		goto b
	}
	bz = c6
	goto I
J:
	aD = C + 12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		bl = aD
		bm = l
		bn = n
		h = g
		bo = o
		i = e
		C = aE
		goto C
	}
	bA = aD
	ad = aE
	goto K
L:
	bB = base.B2i32(e == 0)
	if e == 0 {
		ae = bB
		af = l
		ag = n
		L = g
		ah = o
		ai = e
		aj = ad
		goto h
	}
	aF = bB
	goto M
N:
	m.StepsLeft = b - 1
	db = Fn8544(m, e, g)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		Q = aF
		R = l
		S = n
		T = g
		U = o
		V = e
		W = ad
		X = 2
		goto b
	}
	bC = db
	goto O
P:
	de = m.G1
	if de == 2 {
		goto av
	}
	aG = q
	N = L
aw:
	dl = m.G1
	if dl == 2 {
		goto ax
	}
	ak = q
ay:
	ds = m.G1
	if N != 0 {
		goto az
	}
	bE = 1
aA:
	if bE != 0 {
		goto aB
	}
	p = N
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
	am = aG
aE:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ak == 1) != 0 {
		goto aF
	}
	ao = am
aG:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ak == 2) != 0 {
		goto aH
	}
aI:
	e8 = m.G1
	if e8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fk = m.G1
	if fk == 1 {
		Q = ae
		R = af
		S = ag
		T = L
		U = ah
		V = ai
		W = aj
		X = 3
		goto b
	}
	aY = aX
	goto Q
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bD)))
	dk = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aG = dk
	N = dj
	goto aw
g:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = aW
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aV
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = aU
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 8
	aX = 0
	goto f
ax:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ak = dr
	goto ay
az:
	bE = ds
	goto aA
aB:
	dt = m.G1
	bF = 0
	if base.B2i32(dt == bF)|base.B2i32(ak == bF) != 0 {
		goto aK
	}
	aJ = N
aL:
	dY = m.G1
	if dY == 0 {
		aX = aJ
		goto f
	}
	p = aJ
	goto aC
aK:
	aH = 0
	du = m.G1
	if du == 2 {
		goto aM
	}
	al = aH
	bH = aH
aN:
	dB = m.G1
	if dB == 2 {
		goto aO
	}
	bI = aH
aP:
	dI = m.G1
	if dI == 0 {
		goto aQ
	}
	aI = bH
aR:
	dK = m.G1
	bJ = 0
	if base.B2i32(dK == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aS
	}
	bK = al
aT:
	dN = m.G1
	if dN == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dX = m.G1
	if dX == 1 {
		aU = aG
		aV = N
		aW = 0
		goto g
	}
	aJ = bM
	goto aL
aM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	al = dz
	bH = dA
	goto aN
aV:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = al
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aI
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	bM = 0
	goto m
aO:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bI = dH
	goto aP
aQ:
	dJ = *(*int32)(unsafe.Add(a, _consts[46]))
	aI = dJ
	goto aR
aS:
	m.StepsLeft = b - 1
	dL = Fn3056(m, aI, al)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aV
	}
	bK = dL
	goto aT
aU:
	bM = bK
	goto m
aD:
	d0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	am = d0
	goto aE
aF:
	bN = 0
	d2 = m.G1
	if d2 == 2 {
		goto aW
	}
	an = am
	bP = bN
aX:
	d9 = m.G1
	if d9 == 2 {
		goto aY
	}
	bQ = bN
aZ:
	eg = m.G1
	if eg == 0 {
		goto a0
	}
	aK = bP
a1:
	ei = m.G1
	bR = 0
	if base.B2i32(ei == bR)|base.B2i32(bQ == bR) != 0 {
		goto a2
	}
	bS = an
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = 1
	ev = m.G1
	if ev == bV {
		aU = am
		aV = p
		aW = bV
		goto g
	}
	ao = bU
	goto aG
aW:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 8
	d6 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	an = d7
	bP = d8
	goto aX
a5:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = an
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aK
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bU = 0
	goto n
aY:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bQ = ef
	goto aZ
a0:
	eh = *(*int32)(unsafe.Add(a, _consts[46]))
	aK = eh
	goto a1
a2:
	m.StepsLeft = b - 1
	ej = Fn3056(m, aK, an)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto a5
	}
	bS = ej
	goto a3
a4:
	bU = bS
	goto n
aH:
	bW = 0
	ex = m.G1
	if ex == 2 {
		goto a6
	}
	O = p
	aM = 4673
	bX = bW
a7:
	eF = m.G1
	if eF == 2 {
		goto a8
	}
	aN = bW
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
	aO = aM
	aP = bX
bb:
	eO = m.G1
	bY = 0
	if base.B2i32(eO == bY)|base.B2i32(aN == bY) != 0 {
		goto bc
	}
	aQ = O
bd:
	eR = m.G1
	if eR != 0 {
		goto be
	}
	aR = base.B2i32(aQ == 0)
bf:
	eS = m.G1
	if eS == 0 {
		goto bg
	}
	aS = aR
bh:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aN == 1) != 0 {
		goto bi
	}
bj:
	eW = m.G1
	if eW == 0 {
		goto bk
	}
bl:
	eX = m.G1
	if eX == 0 {
		goto bm
	}
o:
	e7 = m.G1
	if e7 == 1 {
		aU = ao
		aV = p
		aW = 2
		goto g
	}
	goto aI
a6:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	eD = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	O = eC
	aM = eD
	bX = eE
	goto a7
p:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b1
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b0
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aP
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	goto o
a8:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aN = eL
	goto a9
ba:
	eN = m.G0
	H = eN - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = O
	aO = H + 4
	aP = H
	goto bb
bc:
	m.StepsLeft = b - 1
	eP = Fn7475(m, O, 2609, aO)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		b0 = O
		b1 = 0
		goto p
	}
	aQ = eP
	goto bd
be:
	aR = aQ
	goto bf
bg:
	if aR != 0 {
		goto bl
	}
	eT = *(*int32)(unsafe.Add(a, _consts[25]))
	aS = eT
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3986(m, aS, 16841645, 0)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eV = m.G1
	if eV == bZ {
		b0 = aS
		b1 = bZ
		goto p
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.G0 = aP + 16
	goto o
aJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if !(5 <= uint32(fa)) {
	}
	m.StepsLeft = b - 1
	Fn4608(m, e9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, p)
	a = m.M
	b = m.StepsLeft
	aX = ao
	goto f
R:
	m.StepsLeft = b
	return aY
S:
	m.StepsLeft = b - 1
	fn = Fn8546(m, P, ap, aq)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		Q = P
		R = ap
		S = aq
		T = aZ
		U = a0
		V = a1
		W = a2
		X = 4
		goto b
	}
	b3 = fn
	goto T
U:
	m.StepsLeft = b
	return b3
}
func Fn4305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, co, cp, cq, cr, cs, g, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, d, I, s, x, y, a9, ba, J, aq, bb, K, L, cF int32
	var cG, cH, cI, cJ, cK, cL, N, cM, cN, cO, O, cP, P, cQ, bc, Q int32
	var cR, ar, t, bd, be, bf, bg, as, bh, bi, bj, at, bk, bl, cS, z int32
	var bm, au, R, av, cT, bn, S, e, cU, T, bo, bp, cV, bq, br, U int32
	var bs, cW, bt, f, aw, ax, cX, u, bu, cY, bv, ay, cZ, bw, v, c0 int32
	var c1, A, B, c2, az, bx, c3, c4, by, V, c5, c6, c7, c8, c9, l int32
	var da, db, dc, dd, de, df, dg, aA, n, aB, bz, bA, bB, aC, dh, di int32
	var dj, dk, dl, dm, dn, bC, do, aD, aE, dp, bD, j, bE, W, bF, dq int32
	var dr, aF, ds, X, bG, bH, dt, aG, Y, du, bI, aH, dv, bJ, dw, dx int32
	var bK, dy, bL, aI, bM, Z, dz, dA, aJ, dB, dC, dD, dE, dF, dG, dH int32
	var o, dI, dJ, dK, bN, dL, bO, C, bP, aK, dM, bQ, bR, aL, bS, bT int32
	var dN, bU, aM, bV, dO, bW, bX, c, aa, D, E, dP, ab, aN, dQ, bY int32
	var bZ, b0, ac, k, dR, dS, aO, dT, w, b1, dU, ad, aP, dV, ae, af int32
	var dW, b2, dX, dY, b3, dZ, b4, aQ, d0, b5, b6, aR, aS, F, d1, b7 int32
	var b8, aT, aU, ag, G, d2, p, ah, b9, ca, cb, aV, ai, aW, aX, cc int32
	var cd, ce, cf, q, r, aj, cg, ch, ci, d3, d4, ak, al, am, d5, cj int32
	var d6, d7, d8, ck, cl, d9, aY, an, ea, cm, aZ, eb, cn, H, ao, ap int32
	var ec, a0, ed, a1, a2, a3, a4, a5, a6, a7, a8, ee, ef, eg, eh, ei int32
	var ej, h, ek, el, em int32
	i = 0
	co = m.G1
	if co == 2 {
		goto l
	}
	d = l0
	I = l1
	s = l2
	x = l3
	y = l4
	a9 = i
	ba = i
	J = i
	aq = i
	bb = i
	K = i
	L = i
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	N = i
o:
	cM = m.G1
	if cM == 0 {
		goto p
	}
	R = a9
	av = ba
q:
	cT = m.G1
	if cT == 0 {
		goto r
	}
	S = av
	e = bb
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	f = d
	aw = R
	ax = S
u:
	cX = m.G1
	if cX|x == 0 {
		goto v
	}
	c4 = m.G1
	by = 0
	if base.B2i32(c4 == by)|base.B2i32(N == by) != 0 {
		goto w
	}
	bO = aw
x:
	C = bO
	bP = ax
	aK = J
y:
	dM = m.G1
	if dM == 0 {
		goto z
	}
	bR = bP
A:
	aL = C
	bS = bR
	bT = aK
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	bW = f
	bX = aL
D:
	c = bW
	aa = bX
	D = bS
	E = bT
c:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	ab = aa
	aN = aq
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	bY = aN
H:
	bZ = ab
	b0 = D
	ac = E
	k = bY
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto J
	}
	aO = bZ
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
	ae = aO
	af = b0
M:
	dW = m.G1
	if af != 0 {
		goto N
	}
	b2 = 1
O:
	if b2 != 0 {
		goto P
	}
	aQ = ae
Q:
	d0 = m.G1
	if d0 != 0 {
		goto R
	}
	b5 = aQ + k
S:
	b6 = aQ
	aR = af
	aS = ac
	F = b5
T:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	b8 = b6
V:
	aT = b8
	aU = aR
	ag = aS
	G = F
f:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	cc = aT
	cd = aU
	ce = ag
	cf = G
	q = K
X:
	r = cc
	aj = cd
	cg = ce
	ch = cf
	ci = L
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = m.G1
	if d3 == 0 {
		goto Z
	}
	ak = cg
	al = ch
	am = ci
aa:
	d5 = m.G1
	cj = 0
	if am&base.B2i32(d5 == cj) == cj {
		goto ab
	}
	cl = ak
ac:
	d9 = m.G1
	if d9 == 0 {
		goto ad
	}
	cm = r
	aZ = aj
ae:
	eb = m.G1
	if eb != 0 {
		goto af
	}
	if aZ == 0 {
		H = c
		ao = q
		ap = q
		goto d
	}
	cn = aZ - c
ag:
	H = c
	ao = q
	ap = cn
d:
	ec = m.G1
	if ec == 0 {
		goto ah
	}
ai:
	a0 = H
g:
	ed = m.G1
	if ed == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 48
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ct
	I = cE
	s = cu
	x = cv
	y = cw
	a9 = cx
	ba = cy
	J = cz
	aq = cA
	bb = cB
	K = cC
	L = cD
	goto m
e:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = a8
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = a7
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 48
	m.StepsLeft = b
	return 0
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	N = cL
	goto o
p:
	if s != 0 {
		goto ak
	}
	if d&3 == 0 {
		t = d
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cO == 0 {
		goto al
	}
	O = d + 1
	if O&3 == 0 {
		t = O
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cP == 0 {
		z = O
		goto b
	}
	P = d + 2
	if P&3 == 0 {
		t = P
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cQ == 0 {
		z = P
		goto b
	}
	bc = 3
	Q = d + bc
	if Q&bc == 0 {
		t = Q
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cR == 0 {
		z = Q
		goto b
	}
	ar = d + 4
	if ar&3 != 0 {
		z = ar
		goto b
	}
	t = ar
a:
	bd = t - 5
	be = t - 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 4
	bg = bd + bf
	as = be + bf
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	bi = -2139062144
	if (16843008-bh|bh)&bi == bi {
		bd = bg
		be = as
		goto am
	}
	bj = bg
	at = as
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bj + bk
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cS != 0 {
		bj = bl
		at = at + bk
		goto an
	}
	z = bl
b:
	bm = z - d
ao:
	au = bm
ap:
	R = au
	av = base.B2i32(au <= 0)
	goto q
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	au = cN
	goto ap
al:
	bm = 0
	goto ao
r:
	if av != 0 {
		a0 = d
		goto g
	}
	bn = d + R
	S = base.B2i32(uint32(bn) <= uint32(d))
	e = bn
	goto s
t:
	if S != 0 {
		U = d
		bs = S
		goto h
	}
	T = d
	bo = R
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cV = base.B2i32(bp != 47)
	if bp != 47 {
		U = T
		bs = cV
		goto h
	}
	bq = 1
	br = bo - bq
	if br != 0 {
		T = T + bq
		bo = br
		goto aq
	}
ar:
	bt = 1
	H = e - bt
	ao = -1
	ap = bt
	goto d
as:
	f = U
	aw = cW
	ax = bs
	goto u
h:
	cW = base.B2i32(U != e)
	if U != e {
		goto as
	}
	goto ar
v:
	u = e - 1
	bu = J
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = base.B2i32(uint32(u) < uint32(f))
	if uint32(u) < uint32(f) {
		c = f
		aa = u
		D = cY
		E = bu
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ay = u - 1
	cZ = base.B2i32(bv == 47)
	if bv == 47 {
		u = ay
		bu = ay
		goto at
	}
	bw = cZ
	v = ay
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = base.B2i32(uint32(v) < uint32(f))
	if uint32(v) < uint32(f) {
		c = f
		aa = c0
		D = bw
		E = v
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	A = v - 1
	if c1 != 47 {
		bw = A
		v = A
		goto au
	}
	B = A + 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = base.B2i32(uint32(B) <= uint32(f))
	if uint32(B) <= uint32(f) {
		C = B
		bP = c2
		aK = A
		goto y
	}
	az = B - 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	c3 = base.B2i32(bx == 47)
	if bx == 47 {
		B = az
		goto av
	}
	aL = az + 1
	bS = c3
	bT = A
	goto B
w:
	V = 0
	c5 = m.G1
	if c5 == 2 {
		goto aw
	}
	aA = f
	n = e
	aB = y
	bz = V
	bA = V
	bB = V
	aC = 1
ax:
	dh = m.G1
	if dh == 2 {
		goto ay
	}
	bC = V
az:
	do = m.G1
	if do == 0 {
		goto aA
	}
	aD = bz
	aE = bA
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
	bD = aE
aD:
	j = aA
	bE = aD
	W = bD
	bF = bB
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = m.G1
	if dq == 0 {
		goto aF
	}
	aF = bE
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
	aG = aF
	Y = bF
aI:
	du = m.G1
	if Y != 0 {
		goto aJ
	}
	bI = 1
aK:
	aH = 0
	dv = m.G1
	if base.B2i32(dv == aH)|base.B2i32(bC == aH) != 0 {
		goto aL
	}
	bJ = aH
aM:
	if bJ != 0 {
		goto aN
	}
	bK = aG
aO:
	dy = m.G1
	if dy != 0 {
		goto aP
	}
	bL = bK + j
aQ:
	aI = W
	bM = Y
	Z = bL
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
aT:
	aJ = aI
i:
	dB = m.G1
	if dB == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dL = m.G1
	if dL == 1 {
		a1 = f
		a2 = aw
		a3 = ax
		a4 = J
		a5 = aq
		a6 = K
		a7 = L
		a8 = 0
		goto e
	}
	bO = bN
	goto x
aw:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 28
	c9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	de = *(*int32)(unsafe.Add(a, uint32(l)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = da
	n = dg
	aB = dc
	bz = dd
	bA = de
	bB = df
	aC = db
	goto ax
aV:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = Y
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 28
	bN = 0
	goto j
ay:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bC = dn
	goto az
aA:
	aD = base.B2i32(uint32(n) <= uint32(aA))
	aE = 0
	goto aB
aC:
	if aD != 0 {
		aJ = aE
		goto i
	}
	bD = 0
	goto aD
aF:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aF = base.B2i32(dr != 47)
	goto aG
aH:
	if aF != 0 {
		aG = 1
		Y = base.B2i32(aC == 0)
		goto aI
	}
	X = j + 1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(X) {
		aJ = W
		goto i
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bH = X + 1
	dt = base.B2i32(bG == 47)
	if bG == 47 {
		X = bH
		goto aW
	}
	aI = j
	bM = dt
	Z = bH - 1
	goto aR
aJ:
	bI = du
	goto aK
aL:
	bJ = bI
	goto aM
aN:
	m.StepsLeft = b - 1
	dw = Fn3601(m, j, n, aB)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aV
	}
	bK = dw
	goto aO
aP:
	bL = j
	goto aQ
aS:
	dA = base.B2i32(uint32(Z) < uint32(n))
	if uint32(Z) < uint32(n) {
		j = Z
		bE = dA
		W = aI
		bF = bM
		goto aE
	}
	goto aT
aU:
	bN = aJ
	goto j
z:
	bQ = base.B2i32(C == 0)
	if C == 0 {
		c = f
		aa = C
		D = bQ
		E = aK
		goto c
	}
	bR = bQ
	goto A
C:
	bU = aL - 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = bU + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dO = base.B2i32(bV == 47)
	if bV == 47 {
		bU = aM
		goto aX
	}
	bW = aM
	bX = dO
	goto D
E:
	ab = base.B2i32(uint32(e) <= uint32(c))
	aN = c
	goto F
G:
	if ab != 0 {
		aT = ab
		aU = D
		ag = E
		G = aN
		goto f
	}
	bY = c
	goto H
J:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aO = base.B2i32(dS != 47)
	goto K
L:
	if aO != 0 {
		ae = 1
		af = base.B2i32(x == 0)
		goto M
	}
	w = k + 1
	b1 = ac
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = base.B2i32(uint32(e) <= uint32(w))
	if uint32(e) <= uint32(w) {
		aT = w
		aU = dU
		ag = b1
		G = k
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aP = w + 1
	dV = base.B2i32(ad == 47)
	if ad == 47 {
		w = aP
		b1 = ad
		goto aY
	}
	b6 = aP
	aR = dV
	aS = ad
	F = aP - 1
	goto T
N:
	b2 = dW
	goto O
P:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(N == 1) != 0 {
		goto aZ
	}
	b4 = ae
a0:
	aQ = b4
	goto Q
aZ:
	m.StepsLeft = b - 1
	dY = Fn3601(m, k, e, y)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dZ = m.G1
	if dZ == b3 {
		a1 = c
		a2 = ae
		a3 = af
		a4 = ac
		a5 = k
		a6 = K
		a7 = L
		a8 = b3
		goto e
	}
	b4 = dY
	goto a0
R:
	b5 = k
	goto S
U:
	b7 = base.B2i32(uint32(F) < uint32(e))
	if uint32(F) < uint32(e) {
		bZ = b7
		b0 = aR
		ac = aS
		k = F
		goto I
	}
	b8 = b7
	goto V
W:
	p = G - c
	if p <= 0 {
		goto a1
	}
	ah = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = c + ah
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	cb = base.B2i32(ca != 46)
	if ca != 46 {
		ai = b9
		aW = ah
		aX = cb
		goto k
	}
	aV = ah + 1
	if aV < p {
		ah = aV
		goto a2
	}
	ai = c + p
	aW = aV
	aX = cb
k:
	if p <= ai-c {
		H = c
		ao = p
		ap = p
		goto d
	}
	cc = ai
	cd = 0
	ce = aW
	cf = aX
	q = p
	goto X
a1:
	ai = c
	aW = ag
	aX = G
	goto k
Z:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ak = 1
	al = base.B2i32(d4 == 46)
	am = base.B2i32(x == 0)
	goto aa
ab:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(N == 2) != 0 {
		goto a3
	}
	ck = ak
a4:
	cl = ck
	goto ac
a3:
	m.StepsLeft = b - 1
	d7 = Fn3601(m, r, e, y)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		a1 = c
		a2 = r
		a3 = aj
		a4 = ak
		a5 = al
		a6 = q
		a7 = am
		a8 = 2
		goto e
	}
	ck = d7
	goto a4
ad:
	if al != 0 {
		goto a5
	}
	aY = aj
a6:
	an = r + cl
	ea = base.B2i32(an-c < q)
	if an-c < q {
		r = an
		aj = aY
		cg = ea
		ch = al
		ci = am
		goto Y
	}
	cm = an
	aZ = aY
	goto ae
a5:
	aY = r
	goto a6
af:
	cn = cm
	goto ag
ah:
	if I != 0 {
		goto a7
	}
a8:
	if s == 0 {
		a0 = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	goto ai
a7:
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	goto a8
aj:
	m.StepsLeft = b
	return a0
}
func Fn4874(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, db, dc, dd, de, df, e, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, bm, N, O, bn, J, i, aK, j, k, l, Z, n, ds int32
	var dt, du, dv, dw, dx, dy, g, dz, bo, bp, aa, D, dA, bq, K, dB int32
	var dC, dD, dE, dF, P, dG, dH, dI, dJ, dK, br, bs, bt, aL, ab, dL int32
	var dM, dN, dO, dP, dQ, dR, ac, dS, dT, bu, dU, dV, Q, ad, ae, dW int32
	var bv, dX, bw, dY, dZ, aM, d0, af, d1, bx, ag, d2, d3, by, d4, R int32
	var d5, bz, bA, aN, aO, d6, d7, d8, bB, d9, bC, ea, aP, aQ, aR, aS int32
	var eb, ec, ed, ee, ef, eg, S, eh, ei, ej, bD, ek, c, el, aT, em int32
	var en, eo, ep, eq, bE, er, es, aU, bF, et, aV, eu, ev, ew, ex, ey int32
	var ez, eA, eB, bG, eC, eD, aW, eE, bH, eF, eG, aX, eH, eI, eJ, eK int32
	var eL, eM, bI, eN, eO, eP, bJ, bK, eQ, o, eR, eS, ah, eT, ai, eU int32
	var T, eV, eW, eX, eY, eZ, aj, e0, e1, e2, e3, ak, bL, bM, bN, e4 int32
	var e5, e6, e7, e8, e9, fa, bO, fb, fc, aY, bP, bQ, bR, bS, bT, fd int32
	var al, fe, bU, am, bV, an, ff, bW, fg, bX, bY, bZ, b0, b1, fh, aZ int32
	var a0, fi, b2, fj, fk, fl, fm, fn, fo, fp, fq, ao, fr, fs, ft, fu int32
	var b3, fv, b4, b5, ap, aq, a1, fw, b6, b7, E, G, b8, fx, b9, ca int32
	var fy, a2, ar, p, fz, as, fA, a3, fB, fC, fD, fE, fF, at, fG, fH int32
	var fI, fJ, au, a4, cb, cc, fK, fL, fM, fN, fO, fP, fQ, cd, fR, fS int32
	var fT, a5, a6, fU, ce, fV, fW, cf, fX, fY, fZ, f0, f1, f2, f3, av int32
	var f4, f5, f6, cg, f7, U, f8, aw, f9, ax, ga, gb, gc, gd, ge, ay int32
	var gf, gg, gh, gi, az, a7, a8, a9, gj, gk, gl, gm, gn, gp, gq, ba int32
	var gr, gs, aA, gt, ch, ci, gu, gv, V, gw, gx, gy, gz, bb, bc, bd int32
	var gA, gB, cj, gC, ck, gD, cl, cm, cn, co, cp, gE, gF, gG, gH, gI int32
	var gJ, aB, gK, gL, gM, cq, gN, W, gO, cr, gP, gQ, gR, gS, gT, cs int32
	var gU, gV, aC, ct, gW, gX, gY, gZ, g0, g1, g2, cu, g3, g4, aD, aE int32
	var g5, cv, g6, g7, cw, g8, g9, ha, hb, hc, hd, he, cx, hf, hg, hh int32
	var cy, hi, aF, hj, hk, hl, cz, be, cA, hm, bf, cB, cC, cD, cE, cF int32
	var cG, cH, hn, cI, cJ, cK, aG, ho, hp, bg, hq, cL, hr, cM, cN, cO int32
	var X, aH, cP, cQ, cR, cS, cT, H, cU, hs, bh, ht, hu, cV, cW, cX int32
	var F, cY, h, cZ, c0, c1, I, c2, q, hv, Y, c3, hw, hx, c4, c5 int32
	var c6, c7, c8, hy, aI, bi, hz, hA, hB, L, hC, hD, hE, c9, aJ, hF int32
	var bj, bk, hG, hH, bl, hI, da, hJ, r, s, t, u, v, w, x, y int32
	var z, A, B, C, hK, hL, hM, hN, hO, hP, f, hQ, hR, hS int32
	d = 0
	db = m.G1
	if db == 2 {
		goto q
	}
	bm = l0
	N = d
	O = d
	bn = d
	J = d
	i = d
	aK = d
	j = d
	k = d
	l = d
	Z = d
	n = d
r:
	ds = m.G1
	if ds == 2 {
		goto s
	}
	g = d
t:
	dz = m.G1
	if dz == 0 {
		goto u
	}
	aa = bm
	D = bn
v:
	dA = m.G1
	bq = 0
	if base.B2i32(dA == bq)|base.B2i32(g == bq) != 0 {
		goto w
	}
	c = aK
x:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	o = Z
z:
	eR = m.G1
	if eR == 0 {
		goto A
	}
	ah = aa
B:
	eT = m.G1
	if eT == 0 {
		goto C
	}
	ai = ah
D:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	b3 = ai
G:
	fv = m.G1
	if fv == 0 {
		goto H
	}
	ap = b3
	aq = N
	a1 = O
I:
	fw = m.G1
	if fw == 0 {
		goto J
	}
	b6 = aq
K:
	b7 = ap
	E = b6
	G = a1
	b8 = J
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = m.G1
	if fx == 0 {
		goto M
	}
	ar = b7
	p = b8
N:
	fz = m.G1
	if fz == 0 {
		goto O
	}
	as = ar
P:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	U = as
R:
	f8 = m.G1
	if f8 != 0 {
		goto S
	}
	aw = p + 1
T:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	W = aw
V:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	aF = U
X:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
	cz = aF
Z:
	be = cz
	cA = W
aa:
	hm = m.G1
	if hm == 0 {
		goto ab
	}
	cC = E
	cD = cA
ac:
	cE = be
	cF = cC
	cG = cD
	cH = p
ad:
	hn = m.G1
	if hn == 0 {
		goto ae
	}
	cN = cE
	cO = j
	X = l
	aH = n
af:
	cP = cN
	cQ = cF
	cR = cG
	cS = cH
	cT = i
	H = cO
	cU = k
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs == 0 {
		goto ah
	}
	F = cP
	cY = cQ
	h = cR
	cZ = cS
	c0 = cU
ai:
	c1 = cY
	I = cZ
	c2 = cT
	q = c0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = m.G1
	if hv == 0 {
		goto ak
	}
	aI = c1
	bi = c2
al:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	L = aI
an:
	hC = m.G1
	if hC == 0 {
		goto ao
	}
	aJ = bi
ap:
	hF = m.G1
	if hF == 0 {
		goto aq
	}
	bk = aJ
ar:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
at:
	bl = bk
c:
	hI = m.G1
	if hI == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 48
	df = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	di = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	do = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = dg
	N = dh
	O = dr
	bn = dj
	J = dk
	i = di
	aK = dl
	j = dm
	k = dn
	l = do
	Z = dp
	n = dq
	goto r
a:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = C
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hP)))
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
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 48
	m.StepsLeft = b
	return 0
s:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	g = dy
	goto t
u:
	bo = m.G0
	bp = bo - 16
	m.G0 = bp
	aa = bo
	D = bp
	goto v
w:
	K = 0
	dB = m.G1
	if dB == 2 {
		goto av
	}
	br = K
	bs = K
	bt = K
	aL = K
	ab = K
aw:
	dL = m.G1
	if dL == 2 {
		goto ax
	}
	ac = K
ay:
	dS = m.G1
	if dS == 0 {
		goto az
	}
	Q = br
	ad = bs
	ae = bt
aA:
	dW = m.G1
	if ad != 0 {
		goto aB
	}
	bv = 1
aC:
	if bv != 0 {
		goto aD
	}
	af = Q
aE:
	d1 = m.G1
	if d1 == 0 {
		goto aF
	}
	ag = ad
aG:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ac == 1) != 0 {
		goto aH
	}
	R = af
aI:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
	aN = ag
	aO = ab
aK:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ac == 2) != 0 {
		goto aL
	}
	bB = aL
aM:
	d9 = m.G1
	if d9 == 0 {
		goto aN
	}
aO:
	bC = R
aP:
	ea = m.G1
	if ea == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ek = m.G1
	if ek == 1 {
		r = aa
		s = N
		t = O
		u = J
		v = i
		w = aK
		x = j
		y = k
		z = l
		A = Z
		B = n
		C = 0
		goto a
	}
	c = bD
	goto x
av:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(P)))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(P)+16))
	br = dG
	bs = dH
	bt = dI
	aL = dK
	ab = dJ
	goto aw
b:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aS
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aL
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	bD = 0
	goto d
ax:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ac = dR
	goto ay
az:
	dT = m.G0
	bu = dT - 16
	m.G0 = bu
	dU = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	dV = Fn4572(m, 24)
	a = m.M
	b = m.StepsLeft
	Q = dU
	ad = base.B2i32(dV == 0)
	ae = bu
	goto aA
aB:
	bv = dW
	goto aC
aD:
	dX = m.G1
	bw = 0
	if base.B2i32(dX == bw)|base.B2i32(ac == bw) != 0 {
		goto aR
	}
	aM = Q
aS:
	d0 = m.G1
	if d0 == 0 {
		bC = aM
		goto aP
	}
	af = aM
	goto aE
aR:
	m.StepsLeft = b - 1
	dY = Fn4456(m, Q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aP = Q
		aQ = ad
		aR = ab
		aS = 0
		goto b
	}
	aM = dY
	goto aS
aF:
	bx = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bx
	ag = bx
	goto aG
aH:
	m.StepsLeft = b - 1
	d3 = Fn4455(m, ag, af, 7, 24)
	a = m.M
	b = m.StepsLeft
	by = 1
	d4 = m.G1
	if d4 == by {
		aP = af
		aQ = ag
		aR = ab
		aS = by
		goto b
	}
	R = d3
	goto aI
aJ:
	bz = R + 20
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = R + 12
	*(*int64)(unsafe.Add(a, uint32(bA))) = 0
	aN = bz
	aO = bA
	goto aK
aL:
	m.StepsLeft = b - 1
	d7 = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aP = R
		aQ = aN
		aR = aO
		aS = 2
		goto b
	}
	bB = d7
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = bB
	goto aO
aQ:
	m.G0 = ae + 16
	bD = bC
	goto d
y:
	aT = 0
	em = m.G1
	if em == 2 {
		goto aT
	}
	aU = aT
	bF = aT
aU:
	et = m.G1
	if et != 0 {
		goto aV
	}
	aV = 0
aW:
	eu = m.G1
	ev = m.G1
	if ev == 2 {
		goto aX
	}
	bG = aT
aY:
	if base.B2i32(eu == 0)|base.B2i32(bG == 0) != 0 {
		goto aZ
	}
	aW = aU
a0:
	eE = m.G1
	if eE == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bK = 1
	eQ = m.G1
	if eQ == bK {
		r = aa
		s = N
		t = O
		u = J
		v = i
		w = c
		x = j
		y = k
		z = l
		A = Z
		B = n
		C = bK
		goto a
	}
	o = bJ
	goto z
aT:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bE)))
	es = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	aU = es
	bF = er
	goto aU
a2:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aV
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aU
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	bJ = 0
	goto e
aV:
	aV = bF
	goto aW
aX:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bG = eB
	goto aY
aZ:
	m.StepsLeft = b - 1
	eC = Fn3607(m)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto a2
	}
	aW = eC
	goto a0
a1:
	if aW < 0 {
		aX = aV
		goto f
	}
	bH = aW & 16777215
	eF = *(*int32)(unsafe.Add(a, _consts[53]))
	if eF <= bH {
		aX = 0
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bH<<4)+uint32(_consts[54])))
	aX = eG
f:
	bJ = aX
	goto e
A:
	eS = *(*int32)(unsafe.Add(a, _consts[55]))
	ah = eS
	goto B
C:
	if ah != 0 {
		b3 = ah
		goto G
	}
	ai = D + 4
	goto D
E:
	T = 0
	eV = m.G1
	if eV == 2 {
		goto a3
	}
	ak = ai
	bL = T
	bM = T
	bN = T
a4:
	e4 = m.G1
	if e4 == 2 {
		goto a5
	}
	bO = T
a6:
	fb = m.G1
	if fb == 0 {
		goto a7
	}
	bU = T
	am = bL
	bV = bM
	an = bN
a8:
	ff = m.G1
	if ff == 0 {
		goto a9
	}
	a0 = bV
ba:
	fi = m.G1
	b2 = 0
	if base.B2i32(fi == b2)|base.B2i32(bO == b2) != 0 {
		goto bb
	}
g:
	fk = m.G1
	if fk == 0 {
		goto bc
	}
h:
	fu = m.G1
	if fu == 1 {
		r = ai
		s = N
		t = O
		u = J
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
	goto F
a3:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = e0
	bL = e3
	bM = e1
	bN = e2
	goto a4
bd:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	goto h
a5:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bO = fa
	goto a6
a7:
	fc = m.G0
	aY = fc - 16
	m.G0 = aY
	bP = *(*int32)(unsafe.Add(a, _consts[56]))
	bQ = *(*int32)(unsafe.Add(a, _consts[55]))
	if bQ != 0 {
		al = bQ
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bR
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	if bT == bS {
		al = bS
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	al = fd
i:
	fe = *(*int32)(unsafe.Add(a, uint32(bP+44)))
	bU = base.B2i32(al != fe)
	am = aY
	bV = al
	an = bP
	goto a8
a9:
	if bU == 0 {
		goto be
	}
	bY = *(*int32)(unsafe.Add(a, _consts[55]))
	if bY != 0 {
		aZ = bY
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bZ
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if b1 == b0 {
		aZ = b0
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	aZ = fh
j:
	a0 = aZ
	goto ba
be:
	bW = an + 48
	fg = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = fg + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	*(*int32)(unsafe.Add(a, uint32(ak))) = bX
	goto g
bb:
	m.StepsLeft = b - 1
	Fn9079(m, a0, an, ak)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bd
	}
	goto g
bc:
	m.G0 = am + 16
	goto h
H:
	b4 = *(*int32)(unsafe.Add(a, _consts[57]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ap = base.B2i32(b5 == 0)
	aq = b4
	a1 = b5
	goto I
J:
	if ap != 0 {
		cE = ap
		cF = aq
		cG = a1
		cH = J
		goto ad
	}
	b6 = aq + 4
	goto K
M:
	b9 = 61
	m.StepsLeft = b - 1
	ca = Fn9827(m, G, b9)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if fy == b9 {
		goto bf
	}
	a2 = 0
bg:
	ar = base.B2i32(a2 == 0)
	p = a2
	goto N
bf:
	a2 = ca
	goto bg
O:
	if ar != 0 {
		be = ar
		cA = G
		goto aa
	}
	as = p - G
	goto P
Q:
	a3 = 0
	fB = m.G1
	if fB == 2 {
		goto bh
	}
	au = G
	a4 = as
	cb = a3
	cc = a3
bi:
	fK = m.G1
	if fK == 2 {
		goto bj
	}
	cd = a3
bk:
	fR = m.G1
	if fR == 0 {
		goto bl
	}
	a5 = cb
	a6 = cc
bm:
	fU = m.G1
	ce = 0
	if base.B2i32(fU == ce)|base.B2i32(cd == ce) != 0 {
		goto bn
	}
	cf = au
bo:
	fX = m.G1
	if fX == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f7 = m.G1
	if f7 == 1 {
		r = as
		s = E
		t = G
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
	U = cg
	goto R
bh:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 16
	fF = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(at)))
	fH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = fG
	a4 = fH
	cb = fJ
	cc = fI
	goto bi
bq:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a5
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	cg = 0
	goto k
bj:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cd = fQ
	goto bk
bl:
	fS = *(*int32)(unsafe.Add(a, _consts[58]))
	fT = *(*int32)(unsafe.Add(a, _consts[23]))
	a5 = fT
	a6 = fS
	goto bm
bn:
	m.StepsLeft = b - 1
	fV = Fn7520(m, a5, au, a4, a6)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto bq
	}
	cf = fV
	goto bo
bp:
	cg = cf
	goto k
S:
	aw = G
	goto T
U:
	ax = 0
	ga = m.G1
	if ga == 2 {
		goto br
	}
	az = aw
	a7 = ax
	a8 = ax
	a9 = ax
bs:
	gj = m.G1
	if gj == 2 {
		goto bt
	}
	ba = ax
bu:
	gr = m.G1
	if gr == 0 {
		goto bv
	}
	aA = az
bw:
	gt = m.G1
	ch = 0
	if base.B2i32(gt == ch)|base.B2i32(ba == ch) != 0 {
		goto bx
	}
by:
	gv = m.G1
	if gv == 0 {
		goto bz
	}
	V = aA
bA:
	gw = m.G1
	if gw == 0 {
		goto bB
	}
	bb = a7
	bc = a8
	bd = a9
bC:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(ba == 1) != 0 {
		goto bD
	}
	ck = V
bE:
	gD = m.G1
	if gD == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gN = m.G1
	if gN == 1 {
		r = U
		s = E
		t = aw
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
	W = cq
	goto V
br:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 16
	ge = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(ay)))
	gg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = gf
	a7 = gi
	a8 = gg
	a9 = gh
	goto bs
m:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = cp
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cl
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cm
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 16
	cq = 0
	goto l
bt:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ba = gq
	goto bu
bv:
	if az != 0 {
		V = az
		goto bA
	}
	gs = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = gs
	goto bw
bx:
	ci = 0
	m.StepsLeft = b - 1
	Fn3986(m, aA, 16845204, ci)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		cl = aA
		cm = a7
		cn = a8
		co = a9
		cp = ci
		goto m
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	gx = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	gy = Fn9833(m, V)
	a = m.M
	b = m.StepsLeft
	gz = *(*int32)(unsafe.Add(a, _consts[58]))
	bb = gy
	bc = gz
	bd = gx
	goto bC
bD:
	m.StepsLeft = b - 1
	gB = Fn7520(m, bd, V, bb, bc)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gC = m.G1
	if gC == cj {
		cl = V
		cm = bb
		cn = bc
		co = bd
		cp = cj
		goto m
	}
	ck = gB
	goto bE
bF:
	cq = ck
	goto l
W:
	cr = 0
	gP = m.G1
	if gP == 2 {
		goto bG
	}
	aC = W
	ct = cr
bH:
	gW = m.G1
	if gW == 2 {
		goto bI
	}
	cu = cr
bJ:
	g3 = m.G1
	if g3 == 0 {
		goto bK
	}
	aE = ct
bL:
	g5 = m.G1
	cv = 0
	if base.B2i32(g5 == cv)|base.B2i32(cu == cv) != 0 {
		goto bM
	}
	cw = aC
bN:
	g8 = m.G1
	if g8 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hi = m.G1
	if hi == 1 {
		r = U
		s = E
		t = W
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
	aF = cy
	goto X
bG:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 8
	gT = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(cs)))
	gV = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aC = gU
	ct = gV
	goto bH
bP:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aC
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = aE
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 8
	cy = 0
	goto n
bI:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cu = g2
	goto bJ
bK:
	g4 = m.G0
	aD = g4 - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = U
	aE = aD
	goto bL
bM:
	m.StepsLeft = b - 1
	g6 = Fn3058(m, 2, aE)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		goto bP
	}
	cw = g6
	goto bN
bO:
	m.G0 = aE + 16
	cy = cw
	goto n
Y:
	m.StepsLeft = b - 1
	hk = Fn3070(m, c, aF)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		r = aF
		s = E
		t = W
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
	cz = hk
	goto Z
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	cB = E + 4
	if bf != 0 {
		b7 = be
		E = cB
		G = bf
		b8 = p
		goto L
	}
	cC = cB
	cD = bf
	goto ac
ae:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[55]))
	if cJ == cI {
		goto bQ
	}
	cM = cJ
bR:
	cN = cM
	cO = cI
	X = c + 12
	aH = c + 20
	goto af
bQ:
	cK = D + 4
	aG = *(*int32)(unsafe.Add(a, _consts[56]))
	ho = *(*int32)(unsafe.Add(a, uint32(aG+184)))
	hp = *(*int32)(unsafe.Add(a, uint32(aG+44)))
	if ho == hp {
	}
	bg = aG + 48
	hq = *(*int32)(unsafe.Add(a, uint32(bg)))
	cL = hq - 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cL
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	hr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if hr == 0 {
		goto bS
	}
bT:
	cM = cK
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(aG+44))) = 0
	goto bT
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&8192 == 0 {
		goto bU
	}
	if H < int32(uint32(bh)>>15)&127 {
		cV = X
		goto o
	}
bV:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
o:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, uint32(cV+H<<2)))
	F = cX + 12
	cY = bh
	h = cX
	cZ = cW
	c0 = cW
	goto ai
bU:
	ht = *(*int32)(unsafe.Add(a, uint32(X)))
	if ht <= H {
		goto bV
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aH)))
	cV = hu
	goto o
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y&8192 == 0 {
		goto bW
	}
	c4 = base.B2i32(uint32(q) < uint32(int32(uint32(Y)>>15)&127))
	if uint32(q) < uint32(int32(uint32(Y)>>15)&127) {
		c7 = F
		c8 = c4
		goto p
	}
	c5 = F
	c6 = c4
bX:
	cP = F
	cQ = c5
	cR = h
	cS = I
	cT = c6
	H = H + 1
	cU = q
	goto ag
p:
	hy = *(*int32)(unsafe.Add(a, uint32(c7+I)))
	aI = hy
	bi = c8
	goto al
bW:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	hw = base.B2i32(c3 <= q)
	if c3 <= q {
		c5 = hw
		c6 = Y
		goto bX
	}
	hx = *(*int32)(unsafe.Add(a, uint32(h+20)))
	c7 = hx
	c8 = Y
	goto p
am:
	m.StepsLeft = b - 1
	hA = Fn4799(m, aI, o)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		r = F
		s = aI
		t = h
		u = I
		v = bi
		w = c
		x = H
		y = q
		z = X
		A = o
		B = aH
		C = 7
		goto a
	}
	L = hA
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if hD&32 != 0 {
		goto bY
	}
	hE = *(*int32)(unsafe.Add(a, uint32(h+20)))
	c9 = hE
bZ:
	*(*int32)(unsafe.Add(a, uint32(c9+I))) = L
	aJ = base.B2i32(L == 0)
	goto ap
bY:
	c9 = F
	goto bZ
aq:
	if aJ != 0 {
		bl = aJ
		goto c
	}
	bj = L & 3
	if bj != 0 {
		bl = bj
		goto c
	}
	bk = bj
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4460(m, h, L)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		r = F
		s = L
		t = h
		u = I
		v = bk
		w = c
		x = H
		y = q
		z = X
		A = o
		B = aH
		C = 8
		goto a
	}
	goto at
au:
	da = D + 12
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = da
	hJ = *(*int32)(unsafe.Add(a, uint32(da)))
	c1 = hJ
	I = I + 4
	c2 = bl
	q = q + 1
	goto aj
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dB, dC, dD, dE, dF, e, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, c, U, aQ, aR, n, b5, b6, b7, b8, b9, aS, dR, dS, dT int32
	var dU, dV, dW, dX, t, dY, dZ, ca, d0, ak, d1, aT, d2, al, d3, am int32
	var d4, cb, an, d5, aU, y, cc, cd, ce, cf, aV, cg, ch, ci, aW, cj int32
	var ck, d6, V, cl, W, cm, aX, aY, cn, X, Y, co, cp, cq, aZ, a0 int32
	var a1, cr, cs, ct, ao, cu, cv, cw, cx, cy, cz, a2, cA, j, h, ap int32
	var z, f, k, a3, d7, a4, a5, cB, Z, aa, cC, cD, cE, a6, a7, a8 int32
	var cF, cG, cH, a9, d8, aq, d9, cI, ar, ea, eb, ec, ed, ee, A, ef int32
	var eg, eh, ei, ej, ek, ab, ac, B, cJ, cK, ba, el, em, en, eo, ep int32
	var eq, er, as, es, et, cL, eu, ev, bb, o, ew, at, ex, cM, ey, ez int32
	var au, eA, eB, av, eC, eD, cN, eE, bc, eF, eG, eH, bd, be, bf, eI int32
	var cO, eJ, eK, eL, bg, bh, bi, bj, bk, bl, eM, eN, eO, eP, eQ, eR int32
	var C, eS, eT, eU, eV, eW, cP, bm, i, eX, aw, ax, eY, cQ, eZ, cR int32
	var cS, cT, cU, cV, e0, cW, cX, ay, bn, bo, e1, e2, cY, e3, cZ, D int32
	var d, u, e4, c0, az, aA, e5, c1, c2, e6, e7, bp, c3, aB, bq, e8 int32
	var aC, e9, fa, fb, fc, fd, E, fe, ff, fg, fh, fi, fj, ad, ae, F int32
	var c4, c5, br, fk, fl, fm, fn, fo, fp, fq, aD, fr, fs, c6, ft, fu int32
	var bs, p, fv, aE, fw, c7, fx, fy, aF, fz, fA, aG, fB, fC, c8, fD int32
	var bt, fE, fF, fG, bu, bv, bw, fH, c9, fI, fJ, fK, bx, by, bz, bA int32
	var bB, bC, fL, fM, fN, fO, fP, fQ, G, fR, fS, fT, fU, bD, v, bE int32
	var fV, da, H, aH, fW, db, fX, bF, dc, bG, fY, fZ, f0, l, f1, I int32
	var f2, f3, aI, f4, f5, f6, f7, f8, J, f9, ga, gb, gc, gd, ge, af int32
	var ag, K, dd, de, bH, gf, gg, gh, gi, gj, gk, gl, aJ, gm, gn, df int32
	var gp, gq, bI, q, gr, aK, gs, dg, gt, gu, aL, gv, gw, aM, gx, gy int32
	var dh, gz, bJ, gA, gB, gC, bK, bL, bM, gD, di, gE, gF, gG, bN, bO int32
	var bP, bQ, bR, bS, gH, gI, gJ, gK, gL, gM, L, gN, gO, gP, gQ, gR int32
	var gS, dj, dk, gT, gU, bT, dl, w, ah, ai, gV, gW, aj, dm, gX, bU int32
	var gY, gZ, g0, g1, g2, dn, g3, g4, do, dp, g5, g6, g7, g8, g9, ha int32
	var hb, dq, hc, hd, aN, he, bV, dr, hf, hg, bW, bX, aO, hh, ds, hi int32
	var hj, bY, hk, dt, hl, hm, du, aP, hn, ho, hp, hq, hr, hs, ht, dv int32
	var hu, hv, hw, bZ, hx, dw, r, hy, hz, b0, dx, dy, hA, hB, b1, b2 int32
	var x, dz, dA, b3, b4, N, O, P, Q, R, S, T, hC, hD, hE, hF int32
	var hG, hH, g, hI, hJ, hK int32
	_, _, _ = eJ, fI, gE
	s = 0
	dB = m.G1
	if dB == 2 {
		goto z
	}
	c = l0
	U = l1
	aQ = l2
	aR = l3
	n = l4
	b5 = s
	b6 = s
	b7 = s
	b8 = s
	b9 = s
	aS = s
A:
	dR = m.G1
	if dR == 2 {
		goto B
	}
	t = s
C:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	j = c
	h = b5
	ap = b6
	z = b7
	f = b8
	k = b9
	a3 = aS
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	aq = ap
G:
	d9 = m.G1
	cI = 0
	if base.B2i32(d9 == cI)|base.B2i32(t == cI) != 0 {
		goto H
	}
I:
	eW = m.G1
	if eW != 0 {
		goto J
	}
	cP = z & -1048577
K:
	bm = aq
	i = cP
j:
	eX = m.G1
	if eX == 0 {
		goto L
	}
	aw = bm
	ax = a3
M:
	eY = m.G1
	if eY == 0 {
		goto N
	}
	ay = j
	bn = aw
	bo = ax
O:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(t == 1) != 0 {
		goto P
	}
	cZ = bn
Q:
	D = ay
	d = cZ
	u = bo
k:
	e4 = m.G1
	if e4 == 0 {
		goto R
	}
	az = n
	aA = h
S:
	e5 = m.G1
	if e5 == 0 {
		goto T
	}
	aB = D
	bq = aA
U:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(t == 2) != 0 {
		goto V
	}
W:
	bD = aB
	v = az
	bE = bq
l:
	fV = m.G1
	if fV == 0 {
		goto X
	}
	H = bD
	aH = bE
Y:
	fW = m.G1
	if fW == 0 {
		goto Z
	}
	bG = aH
aa:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(t == 3) != 0 {
		goto ab
	}
	l = bG
ac:
	f1 = m.G1
	if f1 != 0 {
		goto ad
	}
	I = base.B2i32(0 <= l)
ae:
	f2 = m.G1
	if f2 == 0 {
		goto af
	}
ag:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(t == 4) != 0 {
		goto ah
	}
ai:
	gR = m.G1
	if gR == 0 {
		w = H
		ah = l
		ai = I
		goto b
	}
aj:
	gS = m.G1
	if gS == 0 {
		goto ak
	}
	dl = H
al:
	w = dl
	ah = l
	ai = I
b:
	gV = m.G1
	gW = m.G1
	if gW != 0 {
		goto am
	}
	aj = v
an:
	if aj != 0 {
		goto ao
	}
	dm = 1
ap:
	if dm != 0 {
		goto aq
	}
	r = aj
ar:
	hy = m.G1
	if hy == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
z:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 44
	dF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = dG
	U = dQ
	aQ = dH
	aR = dI
	n = dJ
	b5 = dK
	b6 = dL
	b7 = dM
	b8 = dN
	b9 = dO
	aS = dP
	goto A
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = T
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = S
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 44
	m.StepsLeft = b
	return
B:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	t = dX
	goto C
D:
	dZ = m.G0
	ca = dZ - 96
	m.G0 = ca
	if n != 0 {
		goto au
	}
	ak = 0
av:
	m.StepsLeft = b - 1
	d1 = Fn9833(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aT = Fn9824(m, c, 58, d1+1)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto aw
	}
	if c&3 == 0 {
		y = c
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d2 == 0 {
		goto ax
	}
	al = c + 1
	if al&3 == 0 {
		y = al
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if d3 == 0 {
		V = al
		goto d
	}
	am = c + 2
	if am&3 == 0 {
		y = am
		goto c
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if d4 == 0 {
		V = am
		goto d
	}
	cb = 3
	an = c + cb
	if an&cb == 0 {
		y = an
		goto c
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if d5 == 0 {
		V = an
		goto d
	}
	aU = c + 4
	if aU&3 != 0 {
		V = aU
		goto d
	}
	y = aU
c:
	cc = y - 5
	cd = y - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 4
	cf = cc + ce
	aV = cd + ce
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = -2139062144
	if (16843008-cg|cg)&ch == ch {
		cc = cf
		cd = aV
		goto ay
	}
	ci = cf
	aW = aV
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	ck = ci + cj
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if d6 != 0 {
		ci = ck
		aW = aW + cj
		goto az
	}
	V = ck
d:
	cl = V - c
aA:
	W = cl
	cm = 0
aB:
	if 5 <= W {
		goto aC
	}
	cy = c
	cz = W
	a2 = ak
	cA = aS
aD:
	j = cy
	h = cz
	ap = base.B2i32(a2&1048576 == 0)
	z = a2
	f = ca
	k = cm
	a3 = cA
	goto E
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = d0
	goto av
aw:
	W = aT - c
	cm = aT + 1
	goto aB
ax:
	cl = 0
	goto aA
aC:
	aX = c
	aY = 17968046
	cn = 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if Y != 0 {
		goto aF
	}
	co = 0
aG:
	if co == 0 {
		goto aH
	}
	if uint32((X-65)&255) < 26 {
		goto aI
	}
	aZ = X
aJ:
	if uint32((Y-65)&255) < 26 {
		goto aK
	}
	a0 = Y
aL:
	if aZ == a0&255 {
		goto aM
	}
	if base.I32_extend8_s(a0) < base.I32_extend8_s(aZ) {
		goto aN
	}
	cs = -1
aO:
	ct = cs
aP:
	ao = ct
aQ:
	if ao != 0 {
		goto aR
	}
	cu = ak | 1048576
aS:
	cv = W - 4
	if ao != 0 {
		goto aT
	}
	cw = cv
aU:
	if ao != 0 {
		goto aV
	}
	cx = 4
aW:
	cy = cx + c
	cz = cw
	a2 = cu
	cA = cv
	goto aD
aF:
	co = X
	goto aG
aH:
	if Y&255 != 0 {
		goto aX
	}
	cp = 0
aY:
	if X != 0 {
		goto aZ
	}
	cq = cp
a0:
	ao = cq
	goto aQ
aX:
	cp = -1
	goto aY
aZ:
	cq = 1
	goto a0
aI:
	aZ = X | 32
	goto aJ
aK:
	a0 = Y | 32
	goto aL
aM:
	a1 = 1
	cr = cn - a1
	if cr == 0 {
		ct = 0
		goto aP
	}
	aX = aX + a1
	aY = aY + a1
	cn = cr
	goto aE
aN:
	cs = 1
	goto aO
aR:
	cu = ak
	goto aS
aT:
	cw = W
	goto aU
aV:
	cx = 0
	goto aW
F:
	if ap != 0 {
		bm = ap
		i = z
		goto j
	}
	a4 = j
	a5 = 17968051
	cB = 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if aa != 0 {
		goto a2
	}
	cC = 0
a3:
	if cC == 0 {
		goto a4
	}
	if uint32((Z-65)&255) < 26 {
		goto a5
	}
	a6 = Z
a6:
	if uint32((aa-65)&255) < 26 {
		goto a7
	}
	a7 = aa
a8:
	if a6 == a7&255 {
		goto a9
	}
	if base.I32_extend8_s(a7) < base.I32_extend8_s(a6) {
		goto ba
	}
	cG = -1
bb:
	cH = cG
bc:
	a9 = cH
bd:
	d8 = base.B2i32(a9 == 0)
	if a9 == 0 {
		bm = d8
		i = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	aq = f + 32
	goto G
a2:
	cC = Z
	goto a3
a4:
	if aa&255 != 0 {
		goto be
	}
	cD = 0
bf:
	if Z != 0 {
		goto bg
	}
	cE = cD
bh:
	a9 = cE
	goto bd
be:
	cD = -1
	goto bf
bg:
	cE = 1
	goto bh
a5:
	a6 = Z | 32
	goto a6
a7:
	a7 = aa | 32
	goto a8
a9:
	a8 = 1
	cF = cB - a8
	if cF == 0 {
		cH = 0
		goto bc
	}
	a4 = a4 + a8
	a5 = a5 + a8
	cB = cF
	goto a1
ba:
	cG = 1
	goto bb
H:
	ar = 0
	ea = m.G1
	if ea == 2 {
		goto bi
	}
	ab = U
	ac = 16872281
	B = aq
	cJ = ar
	cK = ar
	ba = ar
bj:
	el = m.G1
	if el == 2 {
		goto bk
	}
	as = ar
bl:
	es = m.G1
	if es == 0 {
		goto bm
	}
	bb = cJ
	o = cK
bn:
	ew = m.G1
	if ew == 0 {
		goto bo
	}
	at = bb
bp:
	ex = m.G1
	cM = 0
	if base.B2i32(ex == cM)|base.B2i32(as == cM) != 0 {
		goto bq
	}
	au = at
br:
	eA = m.G1
	if eA == 0 {
		goto bs
	}
	av = ba
bt:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(as == 1) != 0 {
		goto bu
	}
	bc = B
bv:
	eF = m.G1
	if eF == 0 {
		goto bw
	}
	bd = ab
	be = ac
	bf = bc
bx:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(as == 2) != 0 {
		goto by
	}
m:
	eL = m.G1
	if eL == 0 {
		goto bz
	}
n:
	eV = m.G1
	if eV == 1 {
		N = j
		O = n
		P = h
		Q = aq
		R = z
		S = a3
		T = 0
		goto a
	}
	goto I
bi:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 24
	ee = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(A)))
	eg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ab = ef
	ac = ek
	B = eg
	cJ = eh
	cK = ei
	ba = ej
	goto bj
e:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bl
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bk
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	goto n
bk:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	as = er
	goto bl
bm:
	et = m.G0
	cL = et - 16
	m.G0 = cL
	m.StepsLeft = b - 1
	eu = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bb = base.B2i32(ev == 2)
	o = cL
	goto bn
bo:
	if bb != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	at = o + 8
	goto bp
bq:
	m.StepsLeft = b - 1
	ey = Fn8823(m, at)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bg = ab
		bh = ac
		bi = B
		bj = at
		bk = ba
		bl = 0
		goto e
	}
	au = ey
	goto br
bs:
	eB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = eB
	goto bt
bu:
	m.StepsLeft = b - 1
	eD = Fn3993(m, ab, au, av, ac, B)
	a = m.M
	b = m.StepsLeft
	cN = 1
	eE = m.G1
	if eE == cN {
		bg = ab
		bh = ac
		bi = B
		bj = au
		bk = av
		bl = cN
		goto e
	}
	bc = eD
	goto bv
bw:
	eG = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc
	eH = *(*int32)(unsafe.Add(a, _consts[60]))
	bd = eH
	be = eG
	bf = o + 12
	goto bx
by:
	cO = 1
	m.StepsLeft = b - 1
	eJ = Fn8705(m, be, bd, cO, bf)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == cO {
		bg = bd
		bh = be
		bi = bf
		bj = au
		bk = av
		bl = 2
		goto e
	}
	goto m
bz:
	m.G0 = o + 16
	goto n
J:
	cP = z
	goto K
L:
	aw = -1
	ax = base.B2i32(h == 0)
	goto M
N:
	if ax != 0 {
		D = j
		d = aw
		u = ax
		goto k
	}
	cQ = base.B2i32(42 < h)
	if 42 < h {
		D = j
		d = aw
		u = cQ
		goto k
	}
	eZ = base.B2i32(k == 0)
	if k == 0 {
		goto bA
	}
	cR = 0
	cS = base.B2i32(h == cR)
	if cS == cR {
		goto bB
	}
	cU = cS
bC:
	cV = f + 48
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(h+cV))) = uint8(e0)
	cW = cU
	cX = cV
bD:
	ay = cX
	bn = cW
	bo = cQ
	goto O
bA:
	cW = eZ
	cX = j
	goto bD
bB:
	cT = f + 48
	base.MemoryCopy(m, cT, j, h)
	cU = cT
	goto bC
P:
	m.StepsLeft = b - 1
	e2 = Fn3562(m, ay)
	a = m.M
	b = m.StepsLeft
	cY = 1
	e3 = m.G1
	if e3 == cY {
		N = ay
		O = n
		P = h
		Q = bn
		R = i
		S = bo
		T = cY
		goto a
	}
	cZ = e2
	goto Q
R:
	if n != 0 {
		goto bE
	}
bF:
	c0 = 0
	az = c0
	aA = base.B2i32(d < c0)
	goto S
bE:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	goto bF
T:
	if aA == 0 {
		goto bG
	}
	c3 = base.B2i32(d == -2)
	if d == -2 {
		bD = D
		v = az
		bE = c3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	aB = f + 16
	bq = c3
	goto U
bG:
	c1 = 0
	if d < c1 {
		bp = c1
		goto o
	}
	c2 = d & 16777215
	e6 = *(*int32)(unsafe.Add(a, _consts[53]))
	if e6 <= c2 {
		bp = 0
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c2<<4)+uint32(_consts[54])))
	bp = e7
o:
	bD = D
	v = bp
	bE = aA
	goto l
V:
	aC = 0
	e9 = m.G1
	if e9 == 2 {
		goto bH
	}
	ad = U
	ae = 16899090
	F = aB
	c4 = aC
	c5 = aC
	br = aC
bI:
	fk = m.G1
	if fk == 2 {
		goto bJ
	}
	aD = aC
bK:
	fr = m.G1
	if fr == 0 {
		goto bL
	}
	bs = c4
	p = c5
bM:
	fv = m.G1
	if fv == 0 {
		goto bN
	}
	aE = bs
bO:
	fw = m.G1
	c7 = 0
	if base.B2i32(fw == c7)|base.B2i32(aD == c7) != 0 {
		goto bP
	}
	aF = aE
bQ:
	fz = m.G1
	if fz == 0 {
		goto bR
	}
	aG = br
bS:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(aD == 1) != 0 {
		goto bT
	}
	bt = F
bU:
	fE = m.G1
	if fE == 0 {
		goto bV
	}
	bu = ad
	bv = ae
	bw = bt
bW:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aD == 2) != 0 {
		goto bX
	}
p:
	fK = m.G1
	if fK == 0 {
		goto bY
	}
q:
	fU = m.G1
	if fU == 1 {
		N = aB
		O = az
		P = bq
		Q = d
		R = i
		S = u
		T = 2
		goto a
	}
	goto W
bH:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 24
	fd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	ff = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = fe
	ae = fj
	F = ff
	c4 = fg
	c5 = fh
	br = fi
	goto bI
f:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bC
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bB
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 24
	goto q
bJ:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aD = fq
	goto bK
bL:
	fs = m.G0
	c6 = fs - 16
	m.G0 = c6
	m.StepsLeft = b - 1
	ft = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bs = base.B2i32(fu == 2)
	p = c6
	goto bM
bN:
	if bs != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	aE = p + 8
	goto bO
bP:
	m.StepsLeft = b - 1
	fx = Fn8823(m, aE)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bx = ad
		by = ae
		bz = F
		bA = aE
		bB = br
		bC = 0
		goto f
	}
	aF = fx
	goto bQ
bR:
	fA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aG = fA
	goto bS
bT:
	m.StepsLeft = b - 1
	fC = Fn3993(m, ad, aF, aG, ae, F)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	fD = m.G1
	if fD == c8 {
		bx = ad
		by = ae
		bz = F
		bA = aF
		bB = aG
		bC = c8
		goto f
	}
	bt = fC
	goto bU
bV:
	fF = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bt
	fG = *(*int32)(unsafe.Add(a, _consts[60]))
	bu = fG
	bv = fF
	bw = p + 12
	goto bW
bX:
	c9 = 1
	m.StepsLeft = b - 1
	fI = Fn8705(m, bv, bu, c9, bw)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == c9 {
		bx = bu
		by = bv
		bz = bw
		bA = aF
		bB = aG
		bC = 2
		goto f
	}
	goto p
bY:
	m.G0 = p + 16
	goto q
X:
	da = 0
	H = da
	aH = base.B2i32(k == da)
	goto Y
Z:
	if aH != 0 {
		w = H
		ah = aH
		ai = u
		goto b
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	fX = base.B2i32(db != 45)
	if db != 45 {
		dc = fX
		goto r
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if bF != 0 {
		dc = bF
		goto r
	}
	w = 2
	ah = bF
	ai = u
	goto b
r:
	bG = dc
	goto aa
ab:
	m.StepsLeft = b - 1
	fZ = Fn3562(m, k)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		N = H
		O = v
		P = bG
		Q = d
		R = i
		S = u
		T = 3
		goto a
	}
	l = fZ
	goto ac
ad:
	I = u
	goto ae
af:
	if I != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto ag
ah:
	aI = 0
	f4 = m.G1
	if f4 == 2 {
		goto bZ
	}
	af = U
	ag = 16899090
	K = f
	dd = aI
	de = aI
	bH = aI
b0:
	gf = m.G1
	if gf == 2 {
		goto b1
	}
	aJ = aI
b2:
	gm = m.G1
	if gm == 0 {
		goto b3
	}
	bI = dd
	q = de
b4:
	gr = m.G1
	if gr == 0 {
		goto b5
	}
	aK = bI
b6:
	gs = m.G1
	dg = 0
	if base.B2i32(gs == dg)|base.B2i32(aJ == dg) != 0 {
		goto b7
	}
	aL = aK
b8:
	gv = m.G1
	if gv == 0 {
		goto b9
	}
	aM = bH
ca:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aJ == 1) != 0 {
		goto cb
	}
	bJ = K
cc:
	gA = m.G1
	if gA == 0 {
		goto cd
	}
	bK = af
	bL = ag
	bM = bJ
ce:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(aJ == 2) != 0 {
		goto cf
	}
s:
	gG = m.G1
	if gG == 0 {
		goto cg
	}
t:
	gQ = m.G1
	if gQ == 1 {
		N = H
		O = v
		P = l
		Q = d
		R = i
		S = I
		T = 4
		goto a
	}
	goto ai
bZ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 24
	f8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ga = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(J)+4))
	af = f9
	ag = ge
	K = ga
	dd = gb
	de = gc
	bH = gd
	goto b0
g:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = bS
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bR
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 24
	goto t
b1:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	aJ = gl
	goto b2
b3:
	gn = m.G0
	df = gn - 16
	m.G0 = df
	m.StepsLeft = b - 1
	gp = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	bI = base.B2i32(gq == 2)
	q = df
	goto b4
b5:
	if bI != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	aK = q + 8
	goto b6
b7:
	m.StepsLeft = b - 1
	gt = Fn8823(m, aK)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		bN = af
		bO = ag
		bP = K
		bQ = aK
		bR = bH
		bS = 0
		goto g
	}
	aL = gt
	goto b8
b9:
	gw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = gw
	goto ca
cb:
	m.StepsLeft = b - 1
	gy = Fn3993(m, af, aL, aM, ag, K)
	a = m.M
	b = m.StepsLeft
	dh = 1
	gz = m.G1
	if gz == dh {
		bN = af
		bO = ag
		bP = K
		bQ = aL
		bR = aM
		bS = dh
		goto g
	}
	bJ = gy
	goto cc
cd:
	gB = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bJ
	gC = *(*int32)(unsafe.Add(a, _consts[60]))
	bK = gC
	bL = gB
	bM = q + 12
	goto ce
cf:
	di = 1
	m.StepsLeft = b - 1
	gE = Fn8705(m, bL, bK, di, bM)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == di {
		bN = bK
		bO = bL
		bP = bM
		bQ = aL
		bR = aM
		bS = 2
		goto g
	}
	goto s
cg:
	m.G0 = q + 16
	goto t
ak:
	if i&1048576 != 0 {
		goto ch
	}
	if l == d {
		w = 2
		ah = l
		ai = I
		goto b
	}
ch:
	dj = 0
	if l < dj {
		bT = dj
		goto u
	}
	dk = l & 16777215
	gT = *(*int32)(unsafe.Add(a, _consts[53]))
	if gT <= dk {
		bT = 0
		goto u
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dk<<4)+uint32(_consts[54])))
	bT = gU
u:
	dl = bT
	goto al
am:
	aj = ah
	goto an
ao:
	dm = gV
	goto ap
aq:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(t == 5) != 0 {
		goto ci
	}
	dw = aj
cj:
	r = dw
	goto ar
ci:
	bU = 0
	gY = m.G1
	if gY == 2 {
		goto ck
	}
	do = bU
	dp = bU
cl:
	g5 = m.G1
	if g5 == 2 {
		goto cm
	}
	dq = bU
cn:
	hc = m.G1
	if hc == 0 {
		goto co
	}
	aN = dp
cp:
	he = m.G1
	if he == 0 {
		goto cq
	}
	bX = do
	aO = aN
cr:
	hh = m.G1
	ds = 0
	if base.B2i32(hh == ds)|base.B2i32(dq == ds) != 0 {
		goto cs
	}
	bY = bX
ct:
	hk = m.G1
	if hk == 0 {
		goto cu
	}
	du = aO
cv:
	aP = du
h:
	hn = m.G1
	if hn == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hx = m.G1
	if hx == 1 {
		N = w
		O = v
		P = aj
		Q = d
		R = i
		S = ai
		T = 5
		goto a
	}
	dw = bZ
	goto cj
ck:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 8
	g2 = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	g4 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	do = g4
	dp = g3
	goto cl
cx:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aO
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = bX
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 8
	bZ = 0
	goto i
cm:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	dq = hb
	goto cn
co:
	hd = *(*int32)(unsafe.Add(a, _consts[61]))
	aN = hd
	goto cp
cq:
	if aN != 0 {
		aP = aN
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, _consts[62]))
	if !(0 <= bV) {
		bX = bV
		aO = 0
		goto cr
	}
	dr = bV & 16777215
	hf = *(*int32)(unsafe.Add(a, _consts[53]))
	if dr < hf {
		goto cy
	}
	bW = 0
cz:
	*(*int32)(unsafe.Add(a, _consts[61])) = bW
	bZ = bW
	goto i
cy:
	hg = *(*int32)(unsafe.Add(a, uint32(dr<<4)+uint32(_consts[54])))
	bW = hg
	goto cz
cs:
	m.StepsLeft = b - 1
	hi = Fn3607(m)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		goto cx
	}
	bY = hi
	goto ct
cu:
	if bY < 0 {
		aP = aO
		goto h
	}
	dt = bY & 16777215
	hl = *(*int32)(unsafe.Add(a, _consts[53]))
	if hl <= dt {
		aP = 0
		goto h
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dt<<4)+uint32(_consts[54])))
	du = hm
	goto cv
cw:
	bZ = aP
	goto i
as:
	hz = *(*int32)(unsafe.Add(a, _consts[58]))
	if r == hz {
		goto cA
	}
	if w != 0 {
		x = w
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[63]))
	if b0 != 0 {
		b2 = b0
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, _consts[64]))
	if dx < 0 {
		b2 = b0
		goto w
	}
	dy = dx & 16777215
	hA = *(*int32)(unsafe.Add(a, _consts[53]))
	if dy < hA {
		goto cB
	}
	b1 = 0
cC:
	*(*int32)(unsafe.Add(a, _consts[63])) = b1
	b2 = b1
w:
	x = b2
v:
	switch x {
	case 0, 2:
		goto x
	default:
	}
	if i&1048576 != 0 {
		b3 = x
		b4 = r
		goto y
	}
	if x == r {
		goto x
	}
	b3 = x
	b4 = r
y:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b3
	*(*int32)(unsafe.Add(a, uint32(aR))) = b4
	m.G0 = f + 96
	goto at
cA:
	x = 0
	goto v
cB:
	hB = *(*int32)(unsafe.Add(a, uint32(dy<<4)+uint32(_consts[54])))
	b1 = hB
	goto cC
x:
	if x == r {
		goto cD
	}
	dz = 0
cE:
	if v != 0 {
		goto cF
	}
	dA = dz
cG:
	b3 = dA
	b4 = 0
	goto y
cD:
	dz = r
	goto cE
cF:
	dA = r
	goto cG
}
func Fn5127(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b7, b8, b9, ca, cb, r, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var H, bk, as, s, t, u, B, v, w, cl, cm, cn, co, cp, cq, cr int32
	var d, cs, ct, bl, at, bm, cu, cv, W, cw, cx, au, bn, cy, bo, cz int32
	var cA, X, bp, bq, cB, br, Y, av, cC, bs, I, cD, cE, cF, cG, cH int32
	var F, cI, cJ, cK, cL, cM, cN, Z, aw, ax, ay, az, bt, cO, cP, cQ int32
	var cR, cS, cT, cU, bu, cV, cW, aA, cX, bv, cY, cZ, bw, c0, c1, c2 int32
	var c3, c4, c5, c6, G, c7, c8, c9, bx, da, aB, db, c, by, aa, dc int32
	var J, dd, aC, aD, K, aE, de, bz, df, bA, dg, dh, x, aF, bB, bC int32
	var bD, y, p, z, C, D, E, bE, bF, di, bG, aG, ab, dj, bH, aH int32
	var bI, dk, ac, bJ, bK, dl, ad, L, dm, dn, do, ae, dp, dq, dr, ds int32
	var aI, af, bL, bM, bN, aJ, N, dt, bO, bP, aK, du, dv, dw, ag, dx int32
	var bQ, bR, dy, O, P, Q, R, S, T, U, V, dz, dA, dB, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, dC, dD, ah, dE, dF, dG, aT, ai, aj, ak int32
	var al, am, an, ao, ap, dH, aU, dI, dJ, dK, dL, dM, bS, dN, dO, bT int32
	var bU, dP, dQ, dR, dS, dT, dU, dV, bV, dW, dX, aV, bW, aW, aX, dY int32
	var bX, dZ, d0, d1, d2, d3, d4, d5, d6, bY, d7, d8, d9, ea, eb, ec int32
	var aq, ed, ee, ef, bZ, aY, aZ, a0, a1, a2, a3, a4, a5, eg, eh, ar int32
	var ei, ej, ek, a6, a7, a8, a9, ba, bb, bc, bd, be, el, bf, em, en int32
	var eo, ep, eq, b0, er, es, b1, b2, et, eu, ev, ew, ex, ey, ez, b3 int32
	var eA, eB, bg, b4, bh, bi, eC, b5, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var b6, eL, eM, eN, eO, eP, eQ, bj, eR, eS, eT, e, f, g, h, i int32
	var j, k, l, n, o, eU, eV, eW, eX, eY, eZ, A, e0, e1, e2 int32
	q = 0
	b7 = m.G1
	if b7 == 2 {
		goto f
	}
	H = l0
	bk = q
	as = q
	s = q
	t = q
	u = q
	B = q
	v = q
	w = q
g:
	cl = m.G1
	if cl == 2 {
		goto h
	}
	d = q
i:
	cs = m.G1
	if cs == 0 {
		goto j
	}
	W = bk
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	Y = W
	av = as
m:
	cC = m.G1
	bs = 0
	if base.B2i32(cC == bs)|base.B2i32(d == bs) != 0 {
		goto n
	}
	aB = H
o:
	db = m.G1
	if db == 0 {
		goto p
	}
	c = aB
	by = Y
	aa = av
q:
	dc = m.G1
	if dc != 0 {
		goto r
	}
	J = base.B2i32(c == 0)
s:
	dd = m.G1
	if dd == 0 {
		goto t
	}
	K = J
	aE = aa
u:
	de = m.G1
	if K != 0 {
		goto v
	}
	bz = 1
w:
	if bz != 0 {
		goto x
	}
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	bD = K
	y = aE
	p = s
	z = u
	C = B
	D = v
	E = w
A:
	bE = bD
	bF = t
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di == 0 {
		goto C
	}
	aG = bE
	ab = bF
D:
	dj = m.G1
	if ab != 0 {
		goto E
	}
	bH = 1
F:
	if bH != 0 {
		goto G
	}
	aJ = aG
	N = ab
H:
	dt = m.G1
	if dt|aJ == 0 {
		goto I
	}
	aK = aJ
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	ag = aK
L:
	dx = m.G1
	if dx == 0 {
		goto M
	}
	bR = ag
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	O = bR
	P = y
	Q = p
	R = N
	S = z
	T = C
	U = D
	V = E
b:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	aL = O
	aM = P
	aN = Q
	aO = R
	aP = S
	aQ = T
	aR = U
	aS = V
S:
	dC = m.G1
	if dC == 0 {
		goto T
	}
	ah = c
U:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	dG = m.G1
	if dG == 0 {
		goto X
	}
	aT = ah
	ai = aL
	aj = aM
	ak = aN
	al = aO
	am = aP
	an = aQ
	ao = aR
	ap = aS
Y:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
aa:
	eb = m.G1
	if eb == 0 {
		goto ab
	}
	aq = aT
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
ae:
	ef = m.G1
	if ef == 0 {
		goto af
	}
	bZ = aq
	aY = ai
	aZ = aj
	a0 = ak
	a1 = al
	a2 = am
	a3 = an
	a4 = ao
	a5 = ap
ag:
	eg = m.G1
	if eg == 0 {
		goto ah
	}
	ar = bZ
ai:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(d == 9) != 0 {
		goto aj
	}
ak:
	ek = m.G1
	if ek == 0 {
		goto al
	}
	a6 = ar
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
am:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 10) != 0 {
		goto an
	}
ao:
	eP = m.G1
	if eP == 0 {
		goto ap
	}
	bj = a6
aq:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 11) != 0 {
		goto ar
	}
as:
	eT = m.G1
	if eT == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 36
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = cc
	bk = ck
	as = cd
	s = ce
	t = cf
	u = cg
	B = ch
	v = ci
	w = cj
	goto g
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = o
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = n
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	m.StepsLeft = b
	return 0
h:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	d = cr
	goto i
j:
	ct = m.G0
	bl = 16
	at = ct - bl
	m.G0 = at
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bm
	cu = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	cv = Fn8581(m, cu)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + bl
	W = base.B2i32(cv != 0)
	goto k
l:
	if W != 0 {
		c = H
		by = W
		aa = as
		goto q
	}
	cx = m.G0
	au = cx - 16
	m.G0 = au
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bn
	cy = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	bo = Fn8598(m, cy)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto au
	}
	X = 0
av:
	m.G0 = au + 16
	bp = 0
	bq = base.B2i32(X&1 == bp)
	if bq == bp {
		goto aw
	}
	m.StepsLeft = b - 1
	cB = Fn7938(m, X)
	a = m.M
	b = m.StepsLeft
	br = cB
ax:
	Y = br
	av = bq
	goto m
au:
	cz = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+32)))
	X = cA
	goto av
aw:
	br = X<<8 | 14
	goto ax
n:
	I = 0
	cD = m.G1
	if cD == 2 {
		goto ay
	}
	Z = H
	aw = Y
	ax = I
	ay = I
	az = I
	bt = I
az:
	cO = m.G1
	if cO == 2 {
		goto aA
	}
	bu = I
aB:
	cV = m.G1
	if cV == 0 {
		goto aC
	}
	aA = bt
aD:
	cX = m.G1
	bv = 0
	if base.B2i32(cX == bv)|base.B2i32(bu == bv) != 0 {
		goto aE
	}
	bw = Z
aF:
	c0 = m.G1
	if c0 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	da = m.G1
	if da == 1 {
		e = H
		f = Y
		g = av
		h = s
		i = t
		j = u
		k = B
		l = v
		n = w
		o = 0
		goto a
	}
	aB = bx
	goto o
ay:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 24
	cH = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(F)+20))
	Z = cI
	aw = cJ
	ax = cK
	ay = cL
	az = cM
	bt = cN
	goto az
aH:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aA
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	bx = 0
	goto c
aA:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bu = cU
	goto aB
aC:
	m.StepsLeft = b - 1
	cW = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	aA = cW
	goto aD
aE:
	m.StepsLeft = b - 1
	cY = Fn3836(m, Z, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aH
	}
	bw = cY
	goto aF
aG:
	bx = bw
	goto c
p:
	m.StepsLeft = b
	return aB
r:
	J = by
	goto s
t:
	if J != 0 {
		O = J
		P = aa
		Q = s
		R = t
		S = u
		T = B
		U = v
		V = w
		goto b
	}
	if c&3 != 0 {
		O = J
		P = aa
		Q = s
		R = t
		S = u
		T = B
		U = v
		V = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = aC & 2048
	if aD != 0 {
		O = aC
		P = aD
		Q = s
		R = t
		S = u
		T = B
		U = v
		V = w
		goto b
	}
	K = base.B2i32(aC&16415 != 16389)
	aE = aD
	goto u
v:
	bz = de
	goto w
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 1) != 0 {
		goto aI
	}
aJ:
	goto y
aI:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dg = m.G1
	if dg == bA {
		e = c
		f = K
		g = aE
		h = s
		i = t
		j = u
		k = B
		l = v
		n = w
		o = bA
		goto a
	}
	goto aJ
z:
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if x == 0 {
		aL = K
		aM = x
		aN = s
		aO = t
		aP = u
		aQ = B
		aR = v
		aS = w
		goto S
	}
	aF = x + 8
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	bC = base.B2i32(bB < 0)
	if bB < 0 {
		aT = c
		ai = bC
		aj = x
		ak = s
		al = t
		am = u
		an = aF
		ao = v
		ap = w
		goto Y
	}
	bD = bC
	y = x
	p = x + 56
	z = x + 52
	C = aF
	D = x + 48
	E = x + 96
	goto A
C:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = bG
	ab = base.B2i32(bG <= 0)
	goto D
E:
	bH = dj
	goto F
G:
	aH = aG
	bI = ab
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if dk == 0 {
		goto aL
	}
	ad = aH
	L = bI
aM:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 2) != 0 {
		goto aN
	}
	ae = ad
aO:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 3) != 0 {
		goto aP
	}
aQ:
	dr = m.G1
	if dr == 0 {
		goto aR
	}
	bM = ae
	bN = L
aS:
	aJ = bM
	N = bN
	goto H
aL:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH - ac
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ + ac
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bK+bJ))))
	ad = dl<<(uint(ac)%32) | ac
	L = bK
	goto aM
aN:
	m.StepsLeft = b - 1
	dn = Fn8770(m, ad)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		e = c
		f = ad
		g = y
		h = p
		i = L
		j = z
		k = C
		l = D
		n = E
		o = 2
		goto a
	}
	ae = dn
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5009(m, y)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		e = c
		f = ae
		g = y
		h = p
		i = L
		j = z
		k = C
		l = D
		n = E
		o = 3
		goto a
	}
	goto aQ
aR:
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if ds != 0 {
		bZ = c
		aY = ae
		aZ = y
		a0 = p
		a1 = L
		a2 = z
		a3 = C
		a4 = D
		a5 = E
		goto ag
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = aI
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	bL = base.B2i32(aI < af)
	if aI < af {
		aH = af
		bI = bL
		goto aK
	}
	bM = af
	bN = bL
	goto aS
I:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	bP = base.B2i32(bO < 0)
	if bO < 0 {
		a6 = c
		a7 = bP
		a8 = y
		a9 = p
		ba = N
		bb = z
		bc = C
		bd = D
		be = E
		goto am
	}
	aK = bP
	goto J
K:
	m.StepsLeft = b - 1
	dv = Fn5027(m, y)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		e = c
		f = aK
		g = y
		h = p
		i = N
		j = z
		k = C
		l = D
		n = E
		o = 4
		goto a
	}
	ag = dv
	goto L
M:
	bQ = base.B2i32(0 <= ag)
	if 0 <= ag {
		bE = bQ
		bF = N
		goto B
	}
	bR = bQ
	goto N
O:
	m.StepsLeft = b
	return c
P:
	m.StepsLeft = b - 1
	Fn4096(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		e = c
		f = O
		g = P
		h = Q
		i = R
		j = S
		k = T
		l = U
		n = V
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dD = *(*int32)(unsafe.Add(a, _consts[66]))
	ah = dD
	goto U
V:
	m.StepsLeft = b - 1
	Fn3986(m, ah, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		e = ah
		f = aL
		g = aM
		h = aN
		i = aO
		j = aP
		k = aQ
		l = aR
		n = aS
		o = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aU = 0
	dI = m.G1
	if dI == 2 {
		goto aT
	}
	bT = aU
	bU = aU
aU:
	dP = m.G1
	if dP == 2 {
		goto aV
	}
	bV = aU
aW:
	dW = m.G1
	if dW == 0 {
		goto aX
	}
	aW = bT
	aX = bU
aY:
	dY = m.G1
	bX = 0
	if base.B2i32(dY == bX)|base.B2i32(bV == bX) != 0 {
		goto aZ
	}
a0:
	d0 = m.G1
	if d0 == 0 {
		goto a1
	}
d:
	ea = m.G1
	if ea == 1 {
		e = aT
		f = ai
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
	goto aa
aT:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bS)))
	dO = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = dO
	bU = dN
	goto aU
a2:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aX
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = aW
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	goto d
aV:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bV = dV
	goto aW
aX:
	dX = m.G0
	aV = dX - 16
	m.G0 = aV
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bW
	aW = bW
	aX = aV
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn8080(m, aW)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a2
	}
	goto a0
a1:
	m.G0 = aX + 16
	goto d
ab:
	ec = *(*int32)(unsafe.Add(a, _consts[66]))
	aq = ec
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3986(m, aq, 17968032, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		e = aq
		f = ai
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
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eh = *(*int32)(unsafe.Add(a, _consts[66]))
	ar = eh
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3986(m, ar, 16922644, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		e = ar
		f = aY
		g = aZ
		h = a0
		i = a1
		j = a2
		k = a3
		l = a4
		n = a5
		o = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bf = 0
	em = m.G1
	if em == 2 {
		goto a3
	}
	b1 = bf
	b2 = bf
a4:
	et = m.G1
	if et == 2 {
		goto a5
	}
	b3 = bf
a6:
	eA = m.G1
	if eA == 0 {
		goto a7
	}
	bh = b1
	bi = b2
a8:
	eC = m.G1
	b5 = 0
	if base.B2i32(eC == b5)|base.B2i32(b3 == b5) != 0 {
		goto a9
	}
ba:
	eE = m.G1
	if eE == 0 {
		goto bb
	}
e:
	eO = m.G1
	if eO == 1 {
		e = a6
		f = a7
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = be
		o = 10
		goto a
	}
	goto ao
a3:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(b0)))
	es = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b1 = es
	b2 = er
	goto a4
bc:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = bi
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = bh
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	goto e
a5:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b3 = ez
	goto a6
a7:
	eB = m.G0
	bg = eB - 16
	m.G0 = bg
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = b4
	bh = b4
	bi = bg
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn8080(m, bh)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bc
	}
	goto ba
bb:
	m.G0 = bi + 16
	goto e
ap:
	eQ = *(*int32)(unsafe.Add(a, _consts[66]))
	bj = eQ
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3986(m, bj, 17968032, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = bj
		f = a7
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = be
		o = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bJ, bK, bL, bM, bN, k, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, y, e, c, z, aq, aU, aV, aW, aX, ar, bY, bZ, b0, b1, b2 int32
	var b3, b4, h, b5, b6, aY, aZ, a0, f, A, W, as, b7, b8, X, B int32
	var b9, G, ca, Y, at, cb, a1, au, cc, cd, ce, cf, cg, a2, ch, ci int32
	var Z, a3, cj, ck, cl, cm, cn, co, cp, a4, cq, a5, C, a6, cr, cs int32
	var ct, a7, cu, cv, av, cw, a8, cx, cy, cz, cA, cB, cC, cD, a9, cE int32
	var cF, cG, ba, cH, bb, cI, bc, bd, aw, ax, cJ, K, aa, ab, cK, ay int32
	var cL, cM, L, w, g, cN, az, cO, cP, cQ, cR, cS, ac, cT, cU, cV int32
	var cW, ad, be, ae, bf, cX, cY, cZ, c0, c1, c2, c3, aA, c4, c5, aB int32
	var D, aC, c6, bg, bh, c7, c8, aD, c9, aE, da, db, af, ag, dc, dd int32
	var aF, de, bi, df, dg, dh, bj, aG, di, bk, bl, bm, dj, dk, dl, dm int32
	var dn, do, ah, dp, dq, dr, bn, ds, i, dt, du, dv, H, dw, ai, bo int32
	var aH, N, dx, dy, dz, aI, dA, aj, d, dB, dC, bp, j, x, dD, dE int32
	var dF, O, dG, dH, dI, aJ, dJ, bq, br, dK, dL, ak, al, dM, dN, dO int32
	var bs, bt, am, dP, E, dQ, aK, dR, dS, an, dT, dU, dV, bu, dW, I int32
	var aL, dX, bv, aM, aN, aO, dY, ao, dZ, d0, d1, d2, d3, aP, d4, d5 int32
	var d6, ap, aQ, bw, d7, d8, d9, ea, eb, ec, ed, bx, ee, ef, aR, eg int32
	var by, bz, eh, ei, bA, ej, ek, el, em, en, eo, ep, aS, eq, er, es int32
	var bB, et, bC, J, P, eu, Q, R, S, T, U, V, ev, bD, ew, ex int32
	var ey, ez, eA, eB, eC, bE, eD, eE, eF, eG, eH, eI, eJ, bF, eK, eL int32
	var aT, eM, bG, bH, eN, eO, eP, eQ, eR, eS, eT, bI, eU, eV, eW, eX int32
	var eY, eZ, e0, l, n, o, p, q, r, s, t, u, e1, e2, e3, e4 int32
	var e5, e6, v, e7, e8, e9 int32
	F = 0
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	y = l0
	e = l1
	c = l2
	z = l3
	aq = l4
	aU = F
	aV = F
	aW = F
	aX = F
	ar = F
n:
	bY = m.G1
	if bY == 2 {
		goto o
	}
	h = F
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	f = aU
	A = aV
	W = aW
	as = aX
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	X = W
	B = ar
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	Y = A
	at = X
v:
	cb = m.G1
	a1 = 0
	if base.B2i32(cb == a1)|base.B2i32(h == a1) != 0 {
		goto w
	}
	bb = Y
x:
	cI = m.G1
	if cI == 0 {
		goto y
	}
	aw = bb
	ax = at
z:
	cJ = m.G1
	if cJ == 0 {
		goto A
	}
	K = aw
	aa = ax
	ab = B
e:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
C:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	L = K
	w = aa
	g = ab
d:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	i = L
F:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	H = z
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	aH = y
	N = f
J:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	aI = aH
L:
	dA = m.G1
	if dA == 0 {
		Q = aI
		R = e
		S = c
		T = H
		U = N
		V = w
		goto b
	}
	aj = aI
	d = N
M:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	j = H
	x = w
O:
	dD = m.G1
	if dD == 0 {
		goto P
	}
	O = aj
Q:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
	aJ = e
S:
	dJ = m.G1
	if dJ == 0 {
		bt = O
		am = aJ
		goto T
	}
	bq = O
	br = aJ
U:
	dK = m.G1
	if dK == 0 {
		goto V
	}
	ak = bq
	al = br
W:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
	bs = al
Y:
	bt = ak
	am = bs
T:
	dP = m.G1
	if dP != 0 {
		goto Z
	}
	E = base.B2i32(am != 2)
aa:
	dQ = m.G1
	if dQ == 0 {
		goto ab
	}
	an = am
ac:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
ae:
	dV = m.G1
	if dV == 0 {
		goto af
	}
	aN = an
	aO = c
ag:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
	bC = aN
ai:
	J = bC
	P = aO
c:
	eu = m.G1
	if eu == 0 {
		goto aj
	}
	Q = E
	R = J
	S = P
	T = j
	U = d
	V = x
b:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
al:
	e0 = m.G1
	if e0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 40
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+36))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = bO
	e = bX
	c = bP
	z = bQ
	aq = bR
	aU = bS
	aV = bT
	aW = bU
	aX = bV
	ar = bW
	goto n
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = u
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 40
	m.StepsLeft = b
	return 0
o:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	h = b4
	goto p
q:
	b6 = m.G0
	aY = b6 - 32
	m.G0 = aY
	aZ = base.B2i32(z != 2)
	a0 = y - aZ
	f = aY
	A = a0
	W = base.B2i32(a0 <= 0)
	as = aZ
	goto r
s:
	if W != 0 {
		K = A
		aa = W
		ab = ar
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	X = base.B2i32(A == 1)
	B = b8
	goto t
u:
	if X != 0 {
		aw = A
		ax = X
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	if A != 2 {
		K = A
		aa = G
		ab = B
		goto e
	}
	ca = base.B2i32(G == 2)
	if G == 2 {
		L = ca
		w = G
		g = B
		goto d
	}
	Y = f + 28
	at = G
	goto v
w:
	au = 0
	cc = m.G1
	if cc == 2 {
		goto an
	}
	Z = Y
	a3 = au
ao:
	cj = m.G1
	if cj == 2 {
		goto ap
	}
	a4 = au
aq:
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	C = a3
	a6 = au
as:
	cr = m.G1
	if cr == 0 {
		goto at
	}
au:
	ct = m.G1
	a7 = 0
	if base.B2i32(ct == a7)|base.B2i32(a4 == a7) != 0 {
		goto av
	}
	av = C
aw:
	cw = m.G1
	if cw == 0 {
		goto ax
	}
ay:
	a8 = av
az:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = m.G1
	if cH == 1 {
		l = y
		n = e
		o = c
		p = z
		q = f
		r = Y
		s = at
		t = B
		u = 0
		goto a
	}
	bb = ba
	goto x
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	ci = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Z = ch
	a3 = ci
	goto ao
aB:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = Z
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = C
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	ba = 0
	goto f
ap:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a4 = cp
	goto aq
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	C = a5
	a6 = base.B2i32(a5 == 0)
	goto as
at:
	if a6 != 0 {
		goto g
	}
	if C&3 != 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if cs&31 == 5 {
		a8 = C
		goto az
	}
g:
	goto au
av:
	m.StepsLeft = b - 1
	cu = Fn6087(m, C, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aB
	}
	av = cu
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(Z))) = av
	goto ay
aA:
	ba = a8
	goto f
y:
	bc = e + 4
	bd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	L = bc
	w = bd
	g = B
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 2
	L = aw
	w = ax
	g = B
	goto d
B:
	ay = 1
	m.StepsLeft = b - 1
	Fn8594(m, K, ay, 2)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == ay {
		l = y
		n = e
		o = c
		p = z
		q = f
		r = K
		s = aa
		t = ab
		u = ay
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	az = 0
	cO = m.G1
	if cO == 2 {
		goto aC
	}
	ad = z
	be = az
	ae = 1
	bf = az
aD:
	cX = m.G1
	if cX == 2 {
		goto aE
	}
	aA = az
aF:
	c4 = m.G1
	if c4 == 0 {
		goto aG
	}
	D = be
	aC = bf
aH:
	c6 = m.G1
	bg = 0
	if base.B2i32(c6 == bg)|base.B2i32(aA == bg) != 0 {
		goto aI
	}
	aD = ad
aJ:
	c9 = m.G1
	if c9 != 0 {
		goto aK
	}
	aE = base.B2i32(aD == 0)
aL:
	da = m.G1
	if da == 0 {
		goto aM
	}
	af = aE
	ag = ae
aN:
	dc = m.G1
	if dc == 0 {
		goto aO
	}
	aF = af
aP:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(aA == 1) != 0 {
		goto aQ
	}
aR:
	dg = m.G1
	if dg == 0 {
		goto aS
	}
aT:
	dh = m.G1
	if dh != 0 {
		goto aU
	}
	bj = 0
aV:
	aG = bj
h:
	di = m.G1
	if di == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ds = m.G1
	if ds == 1 {
		l = y
		n = e
		o = c
		p = z
		q = f
		r = L
		s = w
		t = g
		u = 2
		goto a
	}
	i = bn
	goto F
aC:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = cT
	be = cW
	ae = cV
	bf = cU
	goto aD
j:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bm
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bk
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aC
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bn = 0
	goto i
aE:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aA = c3
	goto aF
aG:
	c5 = m.G0
	aB = c5 - 16
	m.G0 = aB
	D = aB
	aC = aB + 12
	goto aH
aI:
	bh = 1
	m.StepsLeft = b - 1
	c7 = Fn3470(m, ad, 17976180, bh, aC)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == bh {
		bk = ad
		bl = ae
		bm = 0
		goto j
	}
	aD = c7
	goto aJ
aK:
	aE = aD
	goto aL
aM:
	if aE != 0 {
		aG = ae
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)+12))
	af = db
	ag = 1
	goto aN
aO:
	switch af {
	case 0:
		goto aT
	default:
	case 6:
		aG = ag
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 16838366
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = af
	dd = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = dd
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3986(m, aF, 17976144, D)
	a = m.M
	b = m.StepsLeft
	bi = 1
	df = m.G1
	if df == bi {
		bk = aF
		bl = ag
		bm = bi
		goto j
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bj = ag
	goto aV
aW:
	m.G0 = D + 16
	bn = aG
	goto i
G:
	m.StepsLeft = b - 1
	du = Fn5086(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		l = y
		n = e
		o = c
		p = z
		q = f
		r = i
		s = w
		t = g
		u = 3
		goto a
	}
	H = du
	goto H
I:
	if H != 0 {
		aj = y
		d = f
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bo = base.B2i32(ai == 2)
	if ai == 2 {
		Q = bo
		R = e
		S = c
		T = H
		U = ai
		V = w
		goto b
	}
	aH = bo
	N = ai
	goto J
K:
	m.StepsLeft = b - 1
	dy = Fn7521(m, N, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		l = aH
		n = e
		o = c
		p = H
		q = N
		r = i
		s = w
		t = g
		u = 4
		goto a
	}
	aI = dy
	goto L
N:
	dC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bp = *(*int32)(unsafe.Add(a, uint32(dC+4)))
	j = bp
	x = base.B2i32(bp == 0)
	goto O
P:
	if x != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if dE&31 == 11 {
		bq = aj
		br = e
		goto U
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	dF = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	O = d + 12
	goto Q
R:
	m.StepsLeft = b - 1
	dH = Fn4139(m, 3013, O, 0, 2, d)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		l = O
		n = e
		o = c
		p = j
		q = d
		r = i
		s = x
		t = g
		u = 5
		goto a
	}
	aJ = dH
	goto S
V:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = dL
	al = base.B2i32(i == 0)
	goto W
X:
	m.StepsLeft = b - 1
	dN = Fn5257(m, j, g, ak, al, aq)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		l = ak
		n = al
		o = c
		p = j
		q = d
		r = i
		s = x
		t = g
		u = 6
		goto a
	}
	bs = dN
	goto Y
Z:
	E = bt
	goto aa
ab:
	if E != 0 {
		J = am
		P = c
		goto c
	}
	aK = c + 20
	dR = *(*int32)(unsafe.Add(a, uint32(aK)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+41))))
	if dS != 255 {
		an = aK
		goto ac
	}
	if i != 0 {
		Q = E
		R = aK
		S = c
		T = j
		U = d
		V = x
		goto b
	}
	J = 2
	P = c
	goto c
ad:
	m.StepsLeft = b - 1
	Fn5089(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		l = E
		n = an
		o = c
		p = j
		q = d
		r = i
		s = x
		t = g
		u = 7
		goto a
	}
	goto ae
af:
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+41))) = uint8(dW)
	I = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if aL&8192 != 0 {
		goto aX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(I+12)))
	bv = dX
aY:
	if bv == 0 {
		goto aZ
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aM != 2 {
		J = aM
		P = I
		goto c
	}
	aN = aM
	aO = I
	goto ag
aX:
	bv = int32(uint32(aL)>>15) & 127
	goto aY
aZ:
	if i != 0 {
		Q = E
		R = aL
		S = I
		T = j
		U = d
		V = x
		goto b
	}
	J = 2
	P = I
	goto c
ah:
	ao = 0
	dZ = m.G1
	if dZ == 2 {
		goto a0
	}
	ap = ao
	aQ = ao
	bw = ao
a1:
	d7 = m.G1
	if d7 == 2 {
		goto a2
	}
	bx = ao
a3:
	ee = m.G1
	if ee == 0 {
		goto a4
	}
	aR = bw
a5:
	eg = m.G1
	by = 0
	if base.B2i32(eg == by)|base.B2i32(bx == by) != 0 {
		goto a6
	}
	bA = ap
a7:
	ej = m.G1
	if ej == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	et = m.G1
	if et == 1 {
		l = E
		n = aN
		o = aO
		p = j
		q = d
		r = i
		s = x
		t = g
		u = 8
		goto a
	}
	bC = bB
	goto ai
a0:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ap = d4
	aQ = d5
	bw = d6
	goto a1
a9:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bz
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ap
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bB = 0
	goto l
a2:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bx = ed
	goto a3
a4:
	ef = *(*int32)(unsafe.Add(a, _consts[23]))
	aR = ef
	goto a5
a6:
	bz = 0
	m.StepsLeft = b - 1
	eh = Fn7545(m, aR, ap, aQ, bz)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto a9
	}
	bA = eh
	goto a7
a8:
	bB = bA
	goto l
aj:
	m.G0 = d + 32
	m.StepsLeft = b
	return J
ak:
	bD = 0
	ew = m.G1
	if ew == 2 {
		goto ba
	}
	bE = bD
bb:
	eD = m.G1
	if eD == 2 {
		goto bc
	}
	bF = bD
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
	aT = bE
bf:
	eM = m.G1
	bG = 0
	if base.B2i32(eM == bG)|base.B2i32(bF == bG) != 0 {
		goto bg
	}
bh:
	eO = m.G1
	if eO == 0 {
		goto bi
	}
bj:
	eZ = m.G1
	if eZ == 1 {
		l = Q
		n = R
		o = S
		p = T
		q = U
		r = i
		s = V
		t = g
		u = 9
		goto a
	}
	goto al
ba:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bE = eC
	goto bb
bk:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bH
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + bI
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = aT
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + bI
	goto bj
bc:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bF = eJ
	goto bd
be:
	eL = *(*int32)(unsafe.Add(a, _consts[67]))
	aT = eL
	goto bf
bg:
	bH = 0
	m.StepsLeft = b - 1
	Fn3986(m, aT, 16902226, bH)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bk
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cp, cq, cr, cs, ct, t, cu, cv, cw, cx, cy, cz, r, s, n int32
	var bh, bi, R, cA, cB, cC, cD, cE, cF, cG, f, cH, cI, bj, c, z int32
	var cJ, bk, cK, bl, cL, cM, e, cN, cO, S, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, T, cX, cY, cZ, c0, c1, c2, c3, c4, bm, c5, c6, bn, c7 int32
	var c8, c9, da, db, dc, bo, dd, de, df, dg, dh, bp, bq, di, d, dj int32
	var br, dk, dl, bs, bt, bu, A, B, dm, bv, dn, U, do, dp, dq, dr int32
	var ds, V, dt, du, dv, dw, ay, bw, bx, by, dx, dy, dz, dA, dB, dC int32
	var dD, az, dE, dF, aA, aB, dG, bz, aC, bA, bB, bC, dH, bD, C, aD int32
	var D, W, aE, X, dI, dJ, bE, dK, dL, dM, bF, bG, aF, Y, aG, dN int32
	var Z, aH, aI, dO, bH, dP, dQ, bI, dR, bJ, aJ, dS, aK, bK, dT, bL int32
	var aa, dU, bM, bN, bO, bP, dV, dW, dX, dY, dZ, d0, ab, d1, d2, d3 int32
	var E, d4, ac, d5, ad, F, d6, d7, d8, ae, d9, ea, af, ag, eb, ec int32
	var ed, bQ, ee, ef, eg, G, H, ah, eh, ei, ej, aL, ek, aM, aN, q int32
	var el, em, en, p, eo, bR, ep, eq, aO, aP, er, es, et, bS, eu, u int32
	var ev, ai, ew, ex, ey, ez, eA, aj, eB, eC, eD, eE, o, I, bT, J int32
	var eF, eG, eH, eI, eJ, eK, eL, K, eM, v, eN, eO, bU, bV, aQ, ak int32
	var L, eP, al, aR, aS, eQ, bW, eR, eS, bX, eT, bY, bZ, eU, b0, am int32
	var aT, eV, eW, b1, eX, an, eY, aU, aV, N, O, P, eZ, e0, e1, b2 int32
	var b3, b4, e2, e3, aW, e4, e5, e6, ao, ap, aq, ar, as, e7, e8, e9 int32
	var fa, fb, fc, at, fd, fe, ff, b5, fg, au, fh, aX, fi, fj, fk, fl int32
	var fm, w, fn, fo, fp, fq, fr, fs, aY, aZ, a0, av, b6, b7, ft, fu int32
	var fv, fw, fx, fy, fz, b8, fA, fB, a1, b9, a2, a3, fC, ca, fD, fE int32
	var cb, fF, fG, fH, fI, fJ, fK, fL, x, fM, fN, fO, cc, fP, a4, fQ int32
	var fR, fS, fT, fU, fV, cd, fW, fX, a5, a6, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, ce, f6, f7, f8, f9, ga, gb, gc, cf, gd, ge, gf, gg, cg int32
	var ch, a7, gh, aw, a8, a9, ba, bb, gi, ci, gj, gk, cj, bc, bd, be int32
	var bf, gl, gm, ax, gn, gp, gq, ck, cl, cm, cn, co, gr, gs, bg, gt int32
	var gu, gv, g, h, i, j, k, l, gw, gx, gy, gz, gA, gB, y, gC int32
	var gD, gE int32
	Q = 0
	cp = m.G1
	if cp == 2 {
		goto k
	}
	r = l0
	s = l1
	n = l2
	bh = Q
	bi = Q
	R = Q
l:
	cA = m.G1
	if cA == 2 {
		goto m
	}
	f = Q
n:
	cH = m.G1
	if cH == 0 {
		goto o
	}
	c = bh
	z = bi
p:
	cJ = m.G1
	if z != 0 {
		goto q
	}
	bk = 1
r:
	if bk != 0 {
		goto s
	}
	aw = r
	a8 = s
	a9 = n
	ba = z
	bb = R
t:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 11) != 0 {
		goto u
	}
v:
	gk = m.G1
	if gk == 0 {
		goto w
	}
	cj = aw
	bc = a8
	bd = a9
	be = ba
	bf = bb
x:
	gl = m.G1
	if gl == 0 {
		goto y
	}
	ax = cj
z:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 12) != 0 {
		goto A
	}
B:
	gq = m.G1
	if gq == 0 {
		goto C
	}
	ck = ax
	cl = bc
	cm = bd
	cn = be
	co = bf
D:
	gr = m.G1
	if gr == 0 {
		goto E
	}
	bg = ck
F:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 13) != 0 {
		goto G
	}
H:
	gv = m.G1
	if gv == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = cu
	s = cz
	n = cv
	bh = cw
	bi = cx
	R = cy
	goto l
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = l
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 24
	m.StepsLeft = b
	return 0
m:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	f = cG
	goto n
o:
	cI = m.G0
	bj = cI - 48
	m.G0 = bj
	c = bj
	z = base.B2i32(uint32(r-5) <= 4294967291)
	goto p
q:
	bk = cJ
	goto r
s:
	cK = m.G1
	bl = 0
	if base.B2i32(cK == bl)|base.B2i32(f == bl) != 0 {
		goto J
	}
	e = R
K:
	cN = m.G1
	if cN == 0 {
		goto L
	}
	S = z
M:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
	d = S
O:
	dj = m.G1
	if dj == 0 {
		goto P
	}
	A = r
	B = s
Q:
	dm = m.G1
	if A != 0 {
		goto R
	}
	bv = 1
S:
	if bv != 0 {
		goto T
	}
	aM = A
	aN = B
	q = n
U:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	p = aM
W:
	eo = m.G1
	if eo == 0 {
		goto X
	}
	aP = aN
Y:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
	bS = aP
aa:
	eu = m.G1
	if eu == 0 {
		goto ab
	}
	u = bS
ac:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
	au = q
ae:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	a4 = au
ag:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(f == 10) != 0 {
		goto ah
	}
ai:
	cg = p
	ch = u
	a7 = a4
aj:
	gh = m.G1
	if gh == 0 {
		goto ak
	}
	aw = cg
	a8 = ch
	a9 = a7
	ba = d
	bb = e
	goto t
J:
	m.StepsLeft = b - 1
	cL = Fn5326(m, n)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		g = r
		h = s
		i = n
		j = z
		k = R
		l = 0
		goto a
	}
	e = cL
	goto K
L:
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	S = cO
	goto M
N:
	cQ = m.G1
	if cQ == 2 {
		goto al
	}
	T = S
am:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto an
	}
	bm = 0
ao:
	if base.B2i32(cX == 0)|base.B2i32(bm == 0) != 0 {
		goto ap
	}
	bn = T
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bq = 1
	di = m.G1
	if di == bq {
		g = r
		h = s
		i = n
		j = S
		k = e
		l = bq
		goto a
	}
	d = bp
	goto O
al:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	T = cW
	goto am
as:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + bo
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = T
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bo
	bp = 0
	goto f
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bm = c4
	goto ao
ap:
	m.StepsLeft = b - 1
	c5 = Fn6087(m, T, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto as
	}
	bn = c5
	goto aq
ar:
	bp = bn
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	br = d + 16
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dk&32 != 0 {
		goto at
	}
	bs = br
au:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = s + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r - 1
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	A = base.B2i32(1048575 < uint32(bu))
	B = bt
	goto Q
at:
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dl
	goto au
R:
	bv = dm
	goto S
T:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto av
	}
	ac = A
aw:
	d5 = m.G1
	if d5 == 0 {
		goto ax
	}
	ad = ac
	F = B
ay:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 3) != 0 {
		goto az
	}
	ae = ad
aA:
	d9 = m.G1
	if d9 == 0 {
		goto aB
	}
	af = ae
	ag = F
aC:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 4) != 0 {
		goto aD
	}
	bQ = af
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
	G = bQ
	H = ag
	ah = n
aG:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 5) != 0 {
		goto aH
	}
	aL = ah
aI:
	ek = m.G1
	if ek == 0 {
		cg = G
		ch = H
		a7 = aL
		goto aj
	}
	aM = G
	aN = H
	q = aL
	goto U
av:
	U = 0
	do = m.G1
	if do == 2 {
		goto aJ
	}
	ay = e
	bw = U
	bx = U
	by = U
aK:
	dx = m.G1
	if dx == 2 {
		goto aL
	}
	az = U
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
	aA = bw
	aB = by
aO:
	dG = m.G1
	if aB != 0 {
		goto aP
	}
	bz = 1
aQ:
	if bz == 0 {
		aa = aA
		goto d
	}
	aC = ay
	bA = aA
	bB = bx
	bC = aB
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if dH == 0 {
		goto aS
	}
	D = aC
	W = bA
	aE = bB
	X = bC
aT:
	dI = m.G1
	if dI == 0 {
		goto aU
	}
aV:
	dJ = m.G1
	bE = 0
	if base.B2i32(dJ == bE)|base.B2i32(az == bE) != 0 {
		goto aW
	}
aX:
	dL = m.G1
	if dL == 0 {
		goto aY
	}
aZ:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
	aF = W
	Y = aE
	aG = X
a1:
	dN = m.G1
	if dN == 0 {
		goto a2
	}
	aI = aF
a3:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(az == 1) != 0 {
		goto a4
	}
a5:
	dQ = m.G1
	if dQ == 0 {
		goto a6
	}
	bI = aI
a7:
	dR = m.G1
	if dR == 0 {
		goto a8
	}
	bL = bI
a9:
	aa = bL
d:
	dU = m.G1
	if dU == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d4 = m.G1
	if d4 == 1 {
		g = A
		h = B
		i = n
		j = d
		k = e
		l = 2
		goto a
	}
	ac = E
	goto aw
aJ:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	du = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ay = dt
	bw = du
	bx = dw
	by = dv
	goto aK
g:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bP
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bN
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	E = 0
	goto b
aL:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	az = dD
	goto aM
aN:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ay+8))))
	aA = 1
	aB = dF & 128
	goto aO
aP:
	bz = dG
	goto aQ
aS:
	bD = 0
	C = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	if C == 2 {
		aa = bD
		goto d
	}
	if C == 0 {
		goto bb
	}
	if C&3 != 0 {
		goto bc
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD&2048 != 0 {
		goto bd
	}
	D = C
	W = bD
	aE = aD
	X = aD&31 - 5
	goto aT
bb:
	E = 1
	goto b
bc:
	E = 1
	goto b
bd:
	E = 1
	goto b
aU:
	switch X {
	case 0:
		aa = W
		goto d
	default:
	case 7:
		goto aZ
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4013(m, D, 16829731)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bM = W
		bN = aE
		bO = X
		bP = 0
		goto g
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bF = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bG = bF & -2
	aF = bG
	Y = bF
	aG = bG
	goto a1
a2:
	Z = aF
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 17968256 {
		bI = Z
		goto a7
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aH != 0 {
		Z = aH
		goto be
	}
	aI = aH
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4012(m, aG, 17968256)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dP = m.G1
	if dP == bH {
		bM = aI
		bN = Y
		bO = aG
		bP = bH
		goto g
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bJ = D + 20
	aJ = 1
	if Y&aJ == 0 {
		goto bf
	}
	aK = bJ
bg:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aK+8))))
	dT = base.B2i32(bK&128 == 0)
	if bK&128 == 0 {
		aC = aK
		bA = aJ
		bB = Y
		bC = dT
		goto aR
	}
	bL = aJ
	goto a9
bf:
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aK = dS
	goto bg
ba:
	E = aa
	goto b
ax:
	if ac != 0 {
		cj = ac
		bc = B
		bd = n
		be = d
		bf = e
		goto x
	}
	ad = c + 36
	F = c + 32
	goto ay
az:
	m.StepsLeft = b - 1
	d7 = Fn5317(m, e, ad, F)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = ad
		h = F
		i = n
		j = d
		k = e
		l = 3
		goto a
	}
	ae = d7
	goto aA
aB:
	ea = base.B2i32(ae == 0)
	if ae == 0 {
		ck = ea
		cl = F
		cm = n
		cn = d
		co = e
		goto D
	}
	af = c + 36
	ag = c + 32
	goto aC
aD:
	m.StepsLeft = b - 1
	ec = Fn5317(m, e, af, ag)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		g = af
		h = ag
		i = n
		j = d
		k = e
		l = 4
		goto a
	}
	bQ = ec
	goto aE
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = eg
	H = ef
	ah = c + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	ei = Fn5398(m, G, H, ah)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		g = G
		h = H
		i = ah
		j = d
		k = e
		l = 5
		goto a
	}
	aL = ei
	goto aI
V:
	m.StepsLeft = b - 1
	em = Fn7569(m, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = aM
		h = aN
		i = q
		j = d
		k = e
		l = 6
		goto a
	}
	p = em
	goto W
X:
	bR = p + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ep&32 != 0 {
		goto bh
	}
	aO = bR
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	aP = aO
	goto Y
bh:
	eq = *(*int32)(unsafe.Add(a, uint32(bR)))
	aO = eq
	goto bi
Z:
	m.StepsLeft = b - 1
	es = Fn5326(m, q)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		g = p
		h = aP
		i = q
		j = d
		k = e
		l = 7
		goto a
	}
	bS = es
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3098
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 8
	u = c + 36
	goto ac
ad:
	ai = 0
	ew = m.G1
	if ew == 2 {
		goto bj
	}
	o = q
	I = ai
	bT = ai
	J = ai
bk:
	eF = m.G1
	if eF == 2 {
		goto bl
	}
	K = ai
bm:
	eM = m.G1
	if eM != 0 {
		goto bn
	}
	v = base.B2i32(o == 0)
bo:
	eN = m.G1
	if eN == 0 {
		goto bp
	}
	aQ = I
	ak = v
	L = J
bq:
	eP = m.G1
	if eP == 0 {
		goto br
	}
	aS = aQ
bs:
	eQ = m.G1
	bW = 0
	if base.B2i32(eQ == bW)|base.B2i32(K == bW) != 0 {
		goto bt
	}
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	bX = aS
bw:
	eT = m.G1
	if eT == 0 {
		goto bx
	}
	am = bX
	aT = ak
by:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(K == 1) != 0 {
		goto bz
	}
	an = aT
bA:
	eY = m.G1
	if eY == 0 {
		goto bB
	}
	N = am
	O = an
	P = L
e:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(K == 2) != 0 {
		goto bC
	}
bD:
	e1 = m.G1
	if e1 == 0 {
		goto bE
	}
	b2 = N
	b3 = O
	b4 = P
bF:
	e2 = m.G1
	if e2 == 0 {
		goto bG
	}
	aW = o
bH:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(K == 3) != 0 {
		goto bI
	}
bJ:
	e6 = m.G1
	if e6 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fg = m.G1
	if fg == 1 {
		g = p
		h = u
		i = q
		j = d
		k = e
		l = 8
		goto a
	}
	au = b5
	goto ae
bj:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aj)))
	eC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	o = eB
	I = eC
	bT = eE
	J = eD
	goto bk
c:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = as
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	b5 = 0
	goto h
bl:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	K = eL
	goto bm
bn:
	v = bT
	goto bo
bp:
	if v != 0 {
		N = I
		O = v
		P = J
		goto e
	}
	if o&3 != 0 {
		N = I
		O = v
		P = J
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if eO&31 != 12 {
		N = I
		O = v
		P = J
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bV = bU & -2
	aQ = bV
	ak = bV
	L = bU
	goto bq
br:
	al = aQ
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 17968256 {
		bX = al
		goto bw
	}
	aR = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aR != 0 {
		al = aR
		goto bL
	}
	aS = aR
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4012(m, ak, 17968256)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ao = o
		ap = aS
		aq = ak
		ar = L
		as = 0
		goto c
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	bY = o + 20
	bZ = L & 1
	if bZ != 0 {
		goto bM
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = eU
bN:
	am = b0
	aT = bZ
	goto by
bM:
	b0 = bY
	goto bN
bz:
	m.StepsLeft = b - 1
	eW = Fn5314(m, am)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eX = m.G1
	if eX == b1 {
		ao = o
		ap = am
		aq = aT
		ar = L
		as = b1
		goto c
	}
	an = eW
	goto bA
bB:
	aU = an + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == -1 {
		b2 = aU
		b3 = an
		b4 = aV
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + 1
	b5 = o
	goto h
bC:
	m.StepsLeft = b - 1
	Fn4013(m, o, 16829731)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		ao = o
		ap = N
		aq = O
		ar = P
		as = 2
		goto c
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	e3 = *(*int32)(unsafe.Add(a, _consts[68]))
	aW = e3
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3986(m, aW, 16984115, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		ao = aW
		ap = b2
		aq = b3
		ar = b4
		as = 3
		goto c
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aX = 0
	fi = m.G1
	if fi == 2 {
		goto bO
	}
	aY = 3099
	aZ = u
	a0 = 3028
	av = au
	b6 = aX
	b7 = aX
bP:
	ft = m.G1
	if ft == 2 {
		goto bQ
	}
	b8 = aX
bR:
	fA = m.G1
	if fA == 0 {
		goto bS
	}
	a2 = b6
	a3 = b7
bT:
	fC = m.G1
	ca = 0
	if base.B2i32(fC == ca)|base.B2i32(b8 == ca) != 0 {
		goto bU
	}
	cb = av
bV:
	fF = m.G1
	if fF == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fP = m.G1
	if fP == 1 {
		g = p
		h = u
		i = au
		j = d
		k = e
		l = 9
		goto a
	}
	a4 = cc
	goto ag
bO:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 24
	fm = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(w)))
	fo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aY = fn
	aZ = fo
	a0 = fp
	av = fq
	b6 = fs
	b7 = fr
	goto bP
bX:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = a2
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
	cc = 0
	goto i
bQ:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	b8 = fz
	goto bR
bS:
	fB = m.G0
	a1 = fB - 16
	m.G0 = a1
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = b9
	a2 = b9
	a3 = a1
	goto bT
bU:
	m.StepsLeft = b - 1
	fD = Fn4142(m, a2, aY, aZ, a0, av)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bX
	}
	cb = fD
	goto bV
bW:
	m.G0 = a3 + 16
	cc = cb
	goto i
ah:
	fR = m.G1
	if fR == 2 {
		goto bY
	}
	a5 = d
	a6 = p
bZ:
	fY = m.G1
	fZ = m.G1
	if fZ == 2 {
		goto b0
	}
	ce = 0
b1:
	if base.B2i32(fY == 0)|base.B2i32(ce == 0) != 0 {
		goto b2
	}
j:
	gg = m.G1
	if gg == 1 {
		g = p
		h = u
		i = a4
		j = d
		k = e
		l = 10
		goto a
	}
	goto ai
bY:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 8
	fV = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(cd)))
	fX = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	a5 = fW
	a6 = fX
	goto bZ
b3:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = a5
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = a6
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	goto j
b0:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	ce = f5
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn7571(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto b3
	}
	goto j
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 28
	m.G0 = c + 48
	m.StepsLeft = b
	return a7
u:
	ci = 1
	m.StepsLeft = b - 1
	Fn8594(m, aw, ci, 4)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == ci {
		g = aw
		h = a8
		i = a9
		j = ba
		k = bb
		l = 11
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gm = *(*int32)(unsafe.Add(a, _consts[69]))
	ax = gm
	goto z
A:
	m.StepsLeft = b - 1
	Fn3986(m, ax, 16985005, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = ax
		h = bc
		i = bd
		j = be
		k = bf
		l = 12
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gs = *(*int32)(unsafe.Add(a, _consts[70]))
	bg = gs
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, bg, 16985301, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		g = bg
		h = cl
		i = cm
		j = cn
		k = co
		l = 13
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, g, u, h, G, c, O, d, ac, ad, ae, af, ag, aU int32
	var aV, aW, aX, aY, aZ, a0, i, a1, a2, ah, a3, a4, a5, ai, a6, P int32
	var a7, aj, ak, v, z, k, w, y, Q, a8, al, a9, am, an, ba, bb int32
	var bc, bd, H, be, R, bf, bg, A, bh, ao, ap, aq, ar, as, at, bi int32
	var bj, j, l, bk, bl, I, bm, bn, bo, B, bp, au, bq, br, S, bs int32
	var bt, J, bu, av, bv, aw, bw, bx, C, by, T, U, K, V, D, bz int32
	var ax, bA, bB, E, bC, W, ay, X, Y, Z, bD, az, bE, bF, F, bG int32
	var aa, ab, aA, L, bH, aB, bI, bJ, N, bK, aC, n, o, p, q, r int32
	var s, t, bL, bM, bN, bO, bP, bQ, f, bR, bS, bT int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto b
	}
	g = l0
	u = l1
	h = l2
	G = l3
	c = l4
	O = l5
	d = l6
	ac = x
	ad = x
	ae = x
	af = x
	ag = x
c:
	aU = m.G1
	if aU == 2 {
		goto d
	}
	i = x
e:
	a1 = m.G1
	if a1 == 0 {
		goto f
	}
	v = G
	z = ac
	k = ad
	w = ae
	y = af
	Q = ag
g:
	a8 = m.G1
	if y != 0 {
		goto h
	}
	al = 1
i:
	if al != 0 {
		goto j
	}
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	H = z
m:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	A = H
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	ar = y
q:
	as = A
	at = ar
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	j = as
	l = at
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	I = u
v:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	B = I
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	br = m.G1
	if br == 0 {
		J = B
		goto A
	}
	S = B
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	J = S
A:
	bu = m.G1
	if O != 0 {
		goto E
	}
	av = 1
F:
	if av != 0 {
		goto G
	}
	X = J
	Y = h
	Z = d
H:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 7) != 0 {
		goto I
	}
	F = Z
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	aA = X
	L = c
L:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 8) != 0 {
		goto M
	}
	N = g
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
b:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 48
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aI
	u = aT
	h = aJ
	G = aK
	c = aL
	O = aM
	d = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
	ag = aS
	goto c
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = t
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 48
	m.StepsLeft = b
	return
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto e
f:
	a2 = m.G0
	ah = a2 - 48
	m.G0 = ah
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+84)))
	ai = *(*int32)(unsafe.Add(a, uint32(u+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	P = *(*int32)(unsafe.Add(a, uint32(a5+a6<<2-4)))
	if P&1 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a7 = Fn7938(m, P)
	a = m.M
	b = m.StepsLeft
	aj = a7
R:
	ak = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	v = a4
	z = ak
	k = ah
	w = a3
	y = base.B2i32(ak == 0)
	Q = aj
	goto g
Q:
	aj = P<<8 | 14
	goto R
h:
	al = a8
	goto i
j:
	a9 = m.G1
	am = 0
	if base.B2i32(a9 == am)|base.B2i32(i == am) != 0 {
		goto S
	}
T:
	bb = m.G1
	if bb == 0 {
		as = z
		at = y
		goto r
	}
	goto k
S:
	an = 0
	m.StepsLeft = b - 1
	Fn5437(m, g, z, c, an, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		n = u
		o = h
		p = c
		q = d
		r = z
		s = y
		t = an
		goto a
	}
	goto T
l:
	bd = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bd
	H = k + 32
	goto m
n:
	R = 1
	m.StepsLeft = b - 1
	bf = Fn5410(m, g, v, w, 7, R, H)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == R {
		n = u
		o = h
		p = c
		q = d
		r = H
		s = y
		t = R
		goto a
	}
	A = bf
	goto o
p:
	ao = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	aq = ap + 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	ar = aq
	goto q
s:
	bj = *(*int32)(unsafe.Add(a, uint32(u+28)))
	j = bj
	l = base.B2i32(h == 0)
	goto t
u:
	if l != 0 {
		S = u
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u+16)))
	I = bl
	goto v
w:
	m.StepsLeft = b - 1
	bn = Fn5596(m, I, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = I
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 2
		goto a
	}
	B = bn
	goto x
y:
	au = 1
	m.StepsLeft = b - 1
	Fn5597(m, g, j, h, B, c, d, au)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == au {
		n = B
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 3
		goto a
	}
	goto z
C:
	m.StepsLeft = b - 1
	Fn5437(m, g, j, c, 0, d)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = S
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 4
		goto a
	}
	goto D
E:
	av = bu
	goto F
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	C = J
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	K = C
	V = h
	D = d
X:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	E = K
Z:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
	ay = V
ab:
	X = E
	Y = ay
	Z = D
	goto H
U:
	aw = 0
	m.StepsLeft = b - 1
	bw = Fn5407(m, g, v, w, 57, aw, aw)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = J
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 5
		goto a
	}
	C = bw
	goto V
W:
	T = c + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = U
	*(*int32)(unsafe.Add(a, uint32(T))) = C
	*(*int32)(unsafe.Add(a, uint32(U+4))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3
	K = k + 16
	V = U
	D = T
	goto X
Y:
	ax = 1
	m.StepsLeft = b - 1
	bA = Fn5410(m, g, v, w, 59, ax, K)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == ax {
		n = K
		o = V
		p = c
		q = D
		r = j
		s = l
		t = 6
		goto a
	}
	E = bA
	goto Z
aa:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = W
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(W+4))) = E
	ay = W
	goto ab
I:
	az = 0
	m.StepsLeft = b - 1
	bE = Fn5407(m, g, v, w, 57, az, az)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		n = X
		o = Y
		p = c
		q = Z
		r = j
		s = l
		t = 7
		goto a
	}
	F = bE
	goto J
K:
	aa = c + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(aa))) = F
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = F
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	aA = ab
	L = aa
	goto L
M:
	aB = 1
	m.StepsLeft = b - 1
	bI = Fn5410(m, g, v, w, 38, aB, k)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aB {
		n = aA
		o = Y
		p = L
		q = F
		r = j
		s = l
		t = 8
		goto a
	}
	N = bI
	goto N
O:
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aC
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = N
	m.G0 = k + 48
	goto P
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var k, F, r, l, p, i, ab, ac, ad, aV, aW, aX, aY, aZ, a0, a1 int32
	var G, a2, a3, d, H, ae, e, s, n, j, af, a4, t, I, a5, ag int32
	var u, J, v, K, ah, L, a6, ai, N, w, O, a7, aj, ak, a8, P int32
	var a9, al, x, Q, y, z, ba, A, R, am, bb, bc, B, C, S, an int32
	var bd, be, ao, D, T, f, bf, ap, bg, bh, c, bi, bj, aq, ar, as int32
	var bk, bl, at, au, av, U, V, bm, aw, bn, bo, o, W, bp, E, X int32
	var bq, ax, br, ay, Y, bs, Z, bt, bu, bv, bw, az, bx, aa, aA, aB int32
	var by, bz, aC, aD, aE, aF, bA, bB, bC, bD, bE, bF, h, bG, bH, bI int32
	var aG int64
	_ = ba
	q = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	k = l0
	F = l1
	r = l2
	l = l3
	p = l4
	i = l5
	ab = q
	ac = q
	ad = q
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	G = q
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	D = ab
	T = ac
	f = ad
l:
	bf = m.G1
	ap = 0
	if base.B2i32(bf == ap)|base.B2i32(G == ap) != 0 {
		goto m
	}
	c = T
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
	U = l
	V = D
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(G == 1) != 0 {
		goto q
	}
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = aM
	F = aU
	r = aN
	l = aO
	p = aP
	i = aQ
	ab = aR
	ac = aS
	ad = aT
	goto h
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aF
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 36
	m.StepsLeft = b
	return
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = a1
	goto j
k:
	a3 = m.G0
	d = a3 - 16
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	ae = 8
	e = *(*int32)(unsafe.Add(a, uint32(r+ae)))
	s = *(*int32)(unsafe.Add(a, uint32(i+60)))
	n = *(*int32)(unsafe.Add(a, uint32(s+ae)))
	j = *(*int32)(unsafe.Add(a, uint32(i+112)))
	af = n + j<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(a4) <= uint32(e) {
		goto u
	}
	ai = j - 8
	if uint32(j) < uint32(ai) {
		goto v
	}
	N = ai
w:
	w = j
	O = af - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = base.B2i32(uint32(w) <= uint32(N))
	if uint32(w) <= uint32(N) {
		P = a7
		goto b
	}
	aj = w - 1
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	a8 = base.B2i32(uint32(e) < uint32(ak))
	if uint32(e) < uint32(ak) {
		w = aj
		O = O - 4
		goto x
	}
	B = aj
	C = a8
c:
	*(*int32)(unsafe.Add(a, uint32(i+112))) = B
	S = C
e:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	if bd&16 != 0 {
		goto y
	}
	ao = an
z:
	D = ao + 44
	T = S
	f = d
	goto l
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(s+8)))
	x = 0
	Q = a9 - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(Q-x)>>1) + x
	z = *(*int32)(unsafe.Add(a, uint32(al+y<<2)))
	if e == z {
		goto B
	}
	ba = base.B2i32(uint32(z) < uint32(e))
	if uint32(z) < uint32(e) {
		goto C
	}
	A = x
D:
	if uint32(z) < uint32(e) {
		goto E
	}
	R = y - 1
F:
	if uint32(A) <= uint32(R) {
		x = A
		Q = R
		goto A
	}
	am = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am + H
	bb = *(*int32)(unsafe.Add(a, uint32(al+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e - bb
G:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	B = bc - H
	C = P
	goto c
u:
	t = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(I) <= uint32(t) {
		S = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t<<2+n)))
	if uint32(e) < uint32(a5) {
		S = n
		goto e
	}
	ag = j + 9
	if uint32(ag) < uint32(I) {
		goto H
	}
	u = I
I:
	if uint32(u) <= uint32(t) {
		P = n
		goto b
	}
	J = n + j<<2 + 4
	v = t
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(e) < uint32(K) {
		goto K
	}
	ah = base.B2i32(e != K)
	if ah == 0 {
		goto L
	}
	L = v + 1
	a6 = base.B2i32(u != L)
	if u != L {
		J = J + 4
		v = L
		goto J
	}
	P = a6
	goto b
H:
	u = ag
	goto I
K:
	B = v - 1
	C = K
	goto c
L:
	B = v
	C = ah
	goto c
v:
	N = 0
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H + y
	goto G
C:
	A = y + 1
	goto D
E:
	R = Q
	goto F
y:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ao = be
	goto z
m:
	m.StepsLeft = b - 1
	bg = Fn5411(m, D, 36)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		aC = l
		aD = D
		aE = T
		aF = 0
		goto d
	}
	c = bg
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aq = bj + 68
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	aG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = aG
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ar
	as = c + 32
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bl = bk & 192
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bl)
	if l != 0 {
		goto M
	}
	at = c
N:
	if p != 0 {
		goto O
	}
	au = c
P:
	if l != 0 {
		goto Q
	}
	av = p
R:
	U = av
	V = at
	goto p
M:
	at = l
	goto N
O:
	au = p
	goto P
Q:
	av = au
	goto R
q:
	m.StepsLeft = b - 1
	Fn5594(m, k, f, r, V, U, i)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bn = m.G1
	if bn == aw {
		aC = U
		aD = V
		aE = c
		aF = aw
		goto d
	}
	goto r
s:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == 0 {
		goto a
	}
	W = o
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	E = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if bp&-2 == 2 {
		goto T
	}
	if E != 0 {
		W = E
		goto S
	}
a:
	bw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bw != 0 {
		goto U
	}
	aa = o
V:
	if aa == 0 {
		goto f
	}
	aA = F + 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = aa
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aA))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = aB
f:
	m.G0 = f + 16
	goto t
T:
	if E != 0 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if br&-2 != 2 {
		goto Y
	}
	Z = o
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if bt != 23 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if c == bv {
		goto f
	}
	goto a
W:
	X = E
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if bq&-2 == 2 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if ax != 0 {
		X = ax
		goto aa
	}
	goto X
Y:
	ay = o
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bs&-2 != 2 {
		ay = Y
		goto ab
	}
	Z = Y
	goto Z
U:
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(az+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = bx
	goto V
}
func Fn5658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aD, aE, aF, aG, aH, c, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, J, K, L, N, O, j, P, l, Q, R, S, aT, aU, aV int32
	var aW, aX, aY, aZ, n, a0, ac, ad, a1, a2, a3, a4, a5, T, a6, a7 int32
	var a8, U, V, W, a9, ba, bb, bc, bd, be, bf, ae, bg, A, bh, af int32
	var bi, bj, ag, bk, bl, bm, bn, bo, bp, bq, X, br, bs, bt, ah, bu int32
	var d, bv, ai, aj, B, k, bw, Y, bx, by, f, bz, Z, bA, ak, bB int32
	var al, bC, am, q, bD, an, ao, bE, bF, ap, bG, aq, bH, bI, bJ, bK int32
	var bL, bM, bN, r, bO, bP, bQ, bR, bS, C, ar, h, as, at, bT, bU int32
	var bV, bW, bX, bY, bZ, s, b0, b1, o, au, b2, b3, D, i, t, av int32
	var b4, aw, b5, b6, b7, ax, b8, b9, ay, E, ca, az, cb, aA, cc, p int32
	var cd, aa, ab, ce, cf, cg, F, ch, ci, aB, aC, cj, ck, cl, cm, G int32
	var H, I, cn, co, cp, cq, cr, cs, u, ct, cu, cv, cw, cx, cy, cz int32
	var v, w, x, y, z, cA, cB, cC, cD, cE, cF, e, cG, cH, cI int32
	var cJ int64
	_ = ck
	g = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	J = l0
	K = l1
	L = l2
	N = l3
	O = l4
	j = l5
	P = l6
	l = l7
	Q = g
	R = g
	S = g
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	n = g
h:
	a0 = m.G1
	ac = 0
	if base.B2i32(a0 == ac)|base.B2i32(n == ac) != 0 {
		goto i
	}
	d = R
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	B = Q
	k = S
l:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	f = B
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	q = l
p:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 2) != 0 {
		goto q
	}
r:
	bF = m.G1
	if j != 0 {
		goto s
	}
	ap = 1
t:
	if ap == 0 {
		goto u
	}
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
x:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 4) != 0 {
		goto y
	}
z:
	cz = m.G1
	if cz == 0 {
		goto A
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
	c = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = aI
	K = aS
	L = aJ
	N = aK
	O = aL
	j = aM
	P = aN
	l = aO
	Q = aP
	R = aQ
	S = aR
	goto f
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = z
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 44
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
	n = aZ
	goto h
i:
	ad = 0
	a1 = m.G1
	if a1 == 2 {
		goto B
	}
	U = 7
	V = ad
	W = 16
C:
	a9 = m.G1
	if a9 == 2 {
		goto D
	}
	ae = ad
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	A = U
G:
	bh = m.G1
	af = 0
	if base.B2i32(bh == af)|base.B2i32(ae == af) != 0 {
		goto H
	}
	ag = A
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		v = l
		w = Q
		x = R
		y = S
		z = 0
		goto a
	}
	d = ah
	goto j
B:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = a6
	V = a7
	W = a8
	goto C
K:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	ah = 0
	goto c
D:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ae = bf
	goto E
F:
	A = U<<12 | 256 | 26
	goto G
H:
	m.StepsLeft = b - 1
	bi = Fn4456(m, V, A, W)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto K
	}
	ag = bi
	goto I
J:
	ah = ag
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	ai = d + 4
	*(*int64)(unsafe.Add(a, uint32(ai))) = 0
	if j != 0 {
		goto L
	}
	aj = 104
M:
	B = aj
	k = ai
	goto l
L:
	aj = 112
	goto M
m:
	Y = 1
	m.StepsLeft = b - 1
	bx = Fn4468(m, Y, B)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == Y {
		v = l
		w = B
		x = d
		y = k
		z = Y
		goto a
	}
	f = bx
	goto n
o:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f+17))) = Z
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(f+16))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(f+20))) = Z
	ak = f + 86
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if j != 0 {
		goto N
	}
	al = Z
O:
	bC = bB&65503 | al
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	if l != 0 {
		goto P
	}
	am = 18690000
Q:
	q = am
	goto p
N:
	al = 32
	goto O
P:
	am = l
	goto Q
q:
	an = 0
	ao = 2
	m.StepsLeft = b - 1
	Fn5650(m, d, K, L, N, O, an, -1, j, an, P, ao, q)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		v = q
		w = f
		x = d
		y = k
		z = ao
		goto a
	}
	goto r
s:
	ap = bF
	goto t
u:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = 96
	bH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cJ = *(*int64)(unsafe.Add(a, uint32(bH+aq)))
	*(*int64)(unsafe.Add(a, uint32(bG+aq))) = cJ
	goto v
w:
	bJ = m.G1
	if bJ == 2 {
		goto R
	}
	C = J
	ar = g
	h = d
	as = g
	at = g
S:
	bT = m.G1
	if bT == 2 {
		goto T
	}
	s = g
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	D = C
	i = ar
	t = as
	av = at
W:
	b4 = m.G1
	aw = 0
	if base.B2i32(b4 == aw)|base.B2i32(s == aw) != 0 {
		goto X
	}
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
	E = D
aa:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(s == 1) != 0 {
		goto ab
	}
	p = E
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	ab = t
ae:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(s == 2) != 0 {
		goto af
	}
	F = p
ag:
	ch = m.G1
	ci = m.G1
	if ci != 0 {
		goto ah
	}
	aB = base.B2i32(F == 0)
ai:
	if aB != 0 {
		goto aj
	}
	aC = 1
ak:
	if aC != 0 {
		goto al
	}
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 20
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = bS
	ar = bP
	h = bO
	as = bQ
	at = bR
	goto S
d:
	cw = m.G1
	if cw == 1 {
		v = q
		w = f
		x = d
		y = k
		z = 3
		goto a
	}
	goto x
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = I
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = av
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	goto d
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = bZ
	goto U
V:
	b1 = m.G0
	o = b1 - 16
	m.G0 = o
	au = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	b3 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	D = b3
	i = o
	t = b2
	av = au
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, h, i, D)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		G = D
		H = t
		I = 0
		goto b
	}
	goto Y
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(b7 - -64)))
	if ax == 0 {
		goto ao
	}
	ay = ax
ap:
	E = ay
	goto aa
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+36)))
	ay = b9
	goto ap
ab:
	az = 0
	m.StepsLeft = b - 1
	cb = Fn5407(m, h, E, -1, 10, az, az)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cc = m.G1
	if cc == aA {
		G = E
		H = t
		I = aA
		goto b
	}
	p = cb
	goto ac
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	ab = aa
	goto ae
af:
	m.StepsLeft = b - 1
	cf = Fn5408(m, h, i)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		G = p
		H = ab
		I = 2
		goto b
	}
	F = cf
	goto ag
ah:
	aB = F
	goto ai
aj:
	aC = ch
	goto ak
al:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(s == 3) != 0 {
		goto aq
	}
ar:
	goto am
aq:
	m.StepsLeft = b - 1
	ck = Fn5409(m, h, i)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		G = F
		H = ab
		I = 3
		goto b
	}
	goto ar
an:
	m.G0 = i + 16
	goto d
y:
	m.StepsLeft = b - 1
	Fn5651(m, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		v = q
		w = f
		x = d
		y = k
		z = 4
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return d
}
func Fn5906(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bz, bA, bB, bC, bD, w, bE, bF, bG, bH, x, y, aK, aL, bI int32
	var bJ, bK, bL, bM, bN, bO, g, bP, bQ, aM, c, L, bR, N, bS, aN int32
	var aO, aP, aQ, ao, ap, bT, aR, aS, bU, bV, bW, bX, bY, aq, bZ, aT int32
	var b0, b1, b2, b3, b4, b5, b6, aU, b7, aV, b8, O, b9, aW, aX, ca int32
	var cb, q, cc, aY, aZ, a0, cd, a1, ce, cf, cg, ch, ci, cj, ck, ar int32
	var cl, cm, cn, as, co, at, cp, h, d, cq, P, cr, a2, cs, z, ct int32
	var a3, au, cu, cv, a4, cw, av, cx, Q, a5, cy, a6, cz, R, S, cA int32
	var aw, cB, cC, cD, cE, cF, A, cG, cH, cI, cJ, cK, cL, ax, T, U int32
	var V, a7, a8, cM, cN, cO, cP, cQ, cR, cS, ay, cT, cU, az, a9, cV int32
	var cW, cX, W, X, aA, cY, ba, bb, cZ, c0, s, c1, c2, bc, Y, Z int32
	var aB, c3, bd, be, bf, c4, bg, bh, bi, bj, c5, bk, c6, c7, bl, bm int32
	var bn, bo, c8, c9, da, db, dc, dd, B, de, df, dg, bp, dh, f, di int32
	var bq, dj, br, bs, aC, aD, dk, dl, dm, aa, ab, aE, dn, do, dp, aF int32
	var dq, F, G, C, dr, ac, ad, ds, dt, du, dv, dw, ae, af, dx, bt int32
	var dy, dz, aG, dA, i, H, bu, dB, I, dC, dD, dE, dF, dG, aH, dH int32
	var J, dI, ag, ah, dJ, dK, dL, dM, dN, ai, dO, bv, dP, dQ, bw, e int32
	var dR, j, k, l, n, dS, dT, dU, dV, dW, dX, D, dY, dZ, d0 int32
	var d1, aj, aI, ak, d2, d3, v, bx, by, t, u, al, o int64
	var d4, r, d5, K, aJ, E, am, p float64
	an = 0
	bz = m.G1
	if bz == 2 {
		goto i
	}
	x = l0
	y = l1
	aK = an
	aL = an
	aj = 0
	r = float64(0)
j:
	bI = m.G1
	if bI == 2 {
		goto k
	}
	g = an
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	c = aK
	L = aL
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	N = L
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	ao = x
	ap = y
	ak = aj
r:
	bT = m.G1
	aR = 0
	if base.B2i32(bT == aR)|base.B2i32(g == aR) != 0 {
		goto s
	}
	at = ao
t:
	cp = m.G1
	if cp == 0 {
		e = at
		goto a
	}
	h = at
	d = ap
	u = ak
u:
	cq = m.G1
	if cq != 0 {
		goto v
	}
	P = base.B2i32(d == 0)
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	z = P
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	au = z
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	av = h
C:
	cx = m.G1
	if cx == 0 {
		e = av
		goto a
	}
	Q = av
	a5 = au
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	R = d
	S = a5
	K = r
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	f = R
H:
	di = m.G1
	if di == 0 {
		goto I
	}
	aC = Q
	aD = S
J:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	dm = m.G1
	if dm == 0 {
		goto M
	}
	aa = aC
	ab = f
	aE = aD
	aJ = K
N:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	aF = aa
P:
	dq = m.G1
	if dq == 0 {
		e = aF
		goto a
	}
	F = aF
	G = ab
	C = aE
	E = aJ
c:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	ac = F
	ad = G
R:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	du = m.G1
	if du == 0 {
		goto U
	}
	ae = ac
	af = ad
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	aG = ae
X:
	dA = m.G1
	if dA == 0 {
		e = aG
		goto a
	}
	i = aG
	H = af
	bu = C
	al = u
	am = E
Y:
	dB = m.G1
	if dB != 0 {
		goto Z
	}
	I = base.B2i32(i == 0)
aa:
	dC = m.G1
	if dC == 0 {
		goto ab
	}
ac:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	aH = i
ae:
	dH = m.G1
	if dH == 0 {
		e = aH
		goto a
	}
	J = aH
d:
	dI = m.G1
	if dI == 0 {
		goto af
	}
	ag = J
	ah = H
ag:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	dL = m.G1
	if dL == 0 {
		goto aj
	}
	ai = ag
ak:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	bw = ai
am:
	e = bw
a:
	dR = m.G1
	if dR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d1 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	d4 = *(*float64)(unsafe.Add(a, uint32(w)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = bE
	y = bH
	aK = bF
	aL = bG
	aj = d1
	r = d4
	goto j
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = n
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = p
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 32
	m.StepsLeft = b
	return 0
k:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	g = bO
	goto l
m:
	bQ = m.G0
	aM = bQ - 32
	m.G0 = aM
	c = aM
	L = base.B2i32(x&1 == 0)
	goto n
o:
	if L != 0 {
		i = x
		H = y
		bu = L
		al = aj
		am = r
		goto Y
	}
	N = base.B2i32(y&1 == 0)
	goto p
q:
	if N != 0 {
		h = x
		d = y
		u = aj
		goto u
	}
	aN = 1
	aO = y >> (uint(aN) % 32)
	aI = base.I64_extend_i32_s(aO) * base.I64_extend_i32_s(x>>(uint(aN)%32))
	aP = base.B2i32(2147483647 < uint64(aI+1073741824))
	if aP != 0 {
		ao = aP
		ap = aO
		ak = aI
		goto r
	}
	aQ = 1
	e = base.I32_wrap_i64(aI)<<(uint(aQ)%32) | aQ
	goto a
s:
	aS = 0
	bU = m.G1
	if bU == 2 {
		goto ao
	}
	v = ak
	aT = aS
	bx = 0
ap:
	b0 = m.G1
	if b0 == 2 {
		goto aq
	}
	aU = aS
ar:
	b7 = m.G1
	if b7 == 0 {
		goto as
	}
	O = aT
	t = bx
at:
	b9 = m.G1
	aW = 0
	if base.B2i32(b9 == aW)|base.B2i32(aU == aW) != 0 {
		goto au
	}
	q = O
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = m.G1
	if co == 1 {
		j = ao
		k = ap
		l = N
		o = ak
		p = r
		n = 0
		goto b
	}
	at = as
	goto t
ao:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bY)))
	d2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	d3 = *(*int64)(unsafe.Add(a, uint32(aq)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	v = d2
	aT = bZ
	bx = d3
	goto ap
ax:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(ar)+12)) = t
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	as = 0
	goto e
aq:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aU = b6
	goto ar
as:
	if !(uint64(v+1073741824) <= 2147483647) {
		by = v >> 63
		b8 = *(*int32)(unsafe.Add(a, _consts[8]))
		O = b8
		t = by ^ v - by
		goto at
	}
	aV = 1
	as = base.I32_wrap_i64(v)<<(uint(aV)%32) | aV
	goto e
au:
	aX = 1
	m.StepsLeft = b - 1
	ca = Fn3245(m, O, 2, aX)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aX {
		goto ax
	}
	q = ca
	goto av
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if aY&16384 != 0 {
		goto ay
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(cd))) = t
	if 4294967296 <= uint64(t) {
		goto az
	}
	a1 = base.B2i32(base.I32_wrap_i64(t) != 0)
aA:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = a1
aB:
	if v < 0 {
		goto aC
	}
aD:
	as = q
	goto e
ay:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = t
	if base.I32_wrap_i64(t) != 0 {
		goto aE
	}
	aZ = 0
aF:
	if 4294967296 <= uint64(t) {
		goto aG
	}
	a0 = aZ
aH:
	*(*int32)(unsafe.Add(a, uint32(q))) = aY&-16744449 | a0
	goto aB
aE:
	aZ = 32768
	goto aF
aG:
	a0 = 65536
	goto aH
az:
	a1 = 2
	goto aA
aC:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ce & -8193
	goto aD
v:
	P = N
	goto w
x:
	if P != 0 {
		F = h
		G = d
		C = P
		E = r
		goto c
	}
	a2 = d & 2
	if a2 != 0 {
		F = h
		G = d
		C = a2
		E = r
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	z = cs&31 - 4
	goto y
z:
	switch z {
	case 0:
		Q = h
		a5 = z
		goto D
	default:
		F = h
		G = d
		C = z
		E = r
		goto c
	case 6:
	case 10:
		aa = h
		ab = d
		aE = z
		aJ = r
		goto N
	}
	a3 = h - 1
	switch a3 {
	case 0:
		e = h
		goto a
	default:
	case 2:
		goto aI
	}
	au = a3
	goto A
aI:
	e = d
	goto a
B:
	m.StepsLeft = b - 1
	cv = Fn3308(m, d, h)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cw = m.G1
	if cw == a4 {
		j = h
		k = d
		l = au
		o = u
		p = r
		n = a4
		goto b
	}
	av = cv
	goto C
E:
	d5 = *(*float64)(unsafe.Add(a, uint32(d+12)))
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	cz = *(*int32)(unsafe.Add(a, _consts[44]))
	R = a6
	S = cz
	K = d5
	goto F
G:
	aw = 0
	cB = m.G1
	if cB == 2 {
		goto aJ
	}
	ax = R
	T = S
	U = 4
	V = 20
	a7 = aw
	a8 = aw
aK:
	cM = m.G1
	if cM == 2 {
		goto aL
	}
	ay = aw
aM:
	cT = m.G1
	if cT == 0 {
		goto aN
	}
	W = ax
	X = a7
	aA = a8
aO:
	cY = m.G1
	ba = 0
	if base.B2i32(cY == ba)|base.B2i32(ay == ba) != 0 {
		goto aP
	}
	s = W
aQ:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto aR
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if s&3 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y&31 != 26 {
		goto f
	}
	if Y&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y & -131078
	be = Y
	bf = bc
aS:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	bg = be
	bh = bf
	bi = base.B2i32(c4&64 == 0)
aT:
	if bi != 0 {
		goto aU
	}
	bj = 1
aV:
	if bj != 0 {
		goto aW
	}
aX:
	c7 = m.G1
	if c7 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		j = Q
		k = R
		l = S
		o = u
		p = K
		n = 2
		goto b
	}
	f = bp
	goto H
aJ:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 24
	cF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ax = cG
	T = cL
	U = cH
	V = cI
	a7 = cJ
	a8 = cK
	goto aK
h:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bo
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aA
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	bp = 0
	goto g
aL:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ay = cS
	goto aM
aN:
	cU = m.G0
	az = cU - 16
	m.G0 = az
	a9 = 12
	cV = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+a9)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+328)))
	W = cX
	X = az
	aA = az + a9
	goto aO
aP:
	bb = 1
	m.StepsLeft = b - 1
	cZ = Fn4453(m, W, T, U, bb, V, aA)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == bb {
		bl = W
		bm = U
		bn = V
		bo = 0
		goto h
	}
	s = cZ
	goto aQ
aR:
	bg = U
	bh = V
	bi = T
	goto aT
f:
	Z = int32(uint32(bc-12) >> 2)
	aB = 127
	c3 = base.B2i32(uint32(Z) < uint32(aB))
	if uint32(Z) < uint32(aB) {
		goto aZ
	}
	bd = aB
a0:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bd<<19 | 1610612736
	be = c3
	bf = Z
	goto aS
aZ:
	bd = Z
	goto a0
aU:
	bj = c1
	goto aV
aW:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	m.StepsLeft = b - 1
	Fn4454(m, s)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c6 = m.G1
	if c6 == bk {
		bl = s
		bm = bg
		bn = bh
		bo = bk
		goto h
	}
	goto a2
aY:
	m.G0 = X + 16
	bp = s
	goto g
I:
	bq = f + 12
	*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_mul(K, base.F64_convert_i32_s(Q>>1))
	if f == 0 {
		goto a3
	}
	if f&3 != 0 {
		goto a4
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	br = 0
	bs = base.B2i32(dj&8 == br)
	if bs == br {
		goto a5
	}
	aC = bs
	aD = bq
	goto J
a3:
	e = f
	goto a
a4:
	e = f
	goto a
a5:
	e = f
	goto a
K:
	m.StepsLeft = b - 1
	Fn8424(m, f)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		j = aC
		k = f
		l = aD
		o = u
		p = K
		n = 3
		goto b
	}
	goto L
M:
	e = f
	goto a
O:
	m.StepsLeft = b - 1
	do = Fn3495(m, ab, aa)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = aa
		k = ab
		l = aE
		o = u
		p = aJ
		n = 4
		goto b
	}
	aF = do
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	ac = c + 28
	ad = c + 24
	goto R
S:
	m.StepsLeft = b - 1
	Fn5876(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = ac
		k = ad
		l = C
		o = u
		p = E
		n = 5
		goto b
	}
	goto T
U:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = dw
	af = c + 16
	goto V
W:
	bt = 1
	m.StepsLeft = b - 1
	dy = Fn8618(m, ae, 42, bt, af)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bt {
		j = ae
		k = af
		l = C
		o = u
		p = E
		n = 6
		goto b
	}
	aG = dy
	goto X
Z:
	I = bu
	goto aa
ab:
	if I != 0 {
		J = i
		goto d
	}
	if i&2 != 0 {
		J = i
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if dD&31 != 10 {
		J = i
		goto d
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	dF = Fn3308(m, i, H)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		j = i
		k = H
		l = I
		o = al
		p = am
		n = 7
		goto b
	}
	aH = dF
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	ag = c + 28
	ah = c + 24
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5876(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = ag
		k = ah
		l = I
		o = al
		p = am
		n = 8
		goto b
	}
	goto ai
aj:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = dN
	goto ak
al:
	bv = 1
	m.StepsLeft = b - 1
	dP = Fn8618(m, ai, 42, bv, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bv {
		j = ai
		k = ah
		l = I
		o = al
		p = am
		n = 9
		goto b
	}
	bw = dP
	goto am
an:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
}
func Fn6075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, ek, el, em, en, eo, al, ep, eq, er, es, J, ci, am, cj, et int32
	var eu, ev, ew, ex, ey, ez, c, eA, eB, ck, eC, R, K, eD, cl, eE int32
	var cm, cn, eF, eG, eH, eI, eJ, bb, eK, eL, eM, an, bc, co, eN, eO int32
	var eP, eQ, eR, eS, eT, cp, eU, eV, bd, eW, cq, eX, eY, cr, eZ, e0 int32
	var e1, e2, e3, e4, e5, be, e6, e7, e8, cs, e9, n, fa, ct, o, ao int32
	var fb, cu, fc, S, fd, cv, fe, bf, ff, fg, fh, fi, fj, bg, fk, fl int32
	var fm, ap, aq, T, fn, fo, fp, fq, fr, fs, ft, q, fu, cw, bh, fv int32
	var fw, ar, fx, fy, cx, fz, i, fA, fB, U, fC, cy, fD, fE, fF, cz int32
	var L, fG, fH, bi, fI, cA, cB, as, fJ, fK, fL, at, fM, V, bj, fN int32
	var fO, fP, W, fQ, fR, bk, fS, fT, fU, bl, fV, cC, cD, cE, fW, fX int32
	var fY, cF, au, fZ, v, w, x, y, f0, f1, f2, f3, f4, f5, bm, f6 int32
	var f7, f8, cG, cH, f9, bn, ga, av, gb, r, bo, gc, cI, cJ, s, N int32
	var gd, ge, aw, gf, ax, gg, gh, gi, gj, gk, ay, gl, gm, gn, gp, bp int32
	var cK, cL, cM, gq, gr, gs, gt, gu, gv, gw, bq, gx, gy, br, gz, az int32
	var aA, bs, aB, gA, cN, gB, gC, aC, gD, gE, cO, cP, gF, gG, cQ, gH int32
	var cR, cS, gI, cT, cU, gJ, gK, gL, gM, gN, gO, aD, gP, gQ, gR, cV int32
	var gS, aE, gT, gU, aF, gV, gW, gX, gY, gZ, X, g0, g1, g2, g3, g4 int32
	var bt, aG, cW, bu, cX, g5, g6, g7, g8, g9, ha, hb, bv, hc, cY, bw int32
	var bx, by, hd, cZ, he, hf, O, hg, c0, hh, hi, c1, bz, hj, c2, hk int32
	var hl, c3, c4, c5, hm, hn, ho, hp, hq, hr, Y, hs, ht, hu, c6, hv int32
	var c7, aH, aI, hw, bA, hx, hy, hz, hA, hB, bB, hC, hD, hE, bC, p int32
	var c8, hF, hG, hH, hI, hJ, hK, hL, bD, hM, hN, bE, c9, aJ, hO, hP int32
	var hQ, da, hR, hS, bF, hT, aK, hU, hV, db, hW, dc, hX, dd, de, hY int32
	var hZ, h0, h1, h2, h3, bG, h4, h5, h6, df, h7, bH, h8, dg, h9, ia int32
	var dh, ib, l, bI, bJ, ic, di, id, ie, ig, ih, ii, dj, ij, ik, aL int32
	var dk, il, im, in, io, ip, iq, ir, bK, is, it, Z, iu, dl, iv, dm int32
	var iw, ix, bL, iy, bM, iz, iA, dn, iB, do, iC, dp, dq, iD, iE, iF int32
	var iG, iH, iI, dr, iJ, iK, iL, ds, iM, z, iN, iO, aa, dt, iP, du int32
	var iQ, iR, iS, iT, iU, bN, iV, iW, iX, aM, bO, dv, iY, iZ, i0, i1 int32
	var i2, i3, i4, dw, i5, i6, bP, i7, dx, i8, i9, dy, ja, jb, jc, jd int32
	var je, jf, jg, bQ, jh, ji, jj, dz, jk, h, jl, bR, jm, jn, jo, jp int32
	var jq, bS, jr, js, jt, aN, aO, ab, ju, jv, jw, jx, jy, jz, jA, t int32
	var jB, dA, bT, jC, jD, aP, jE, jF, dB, jG, j, jH, jI, ac, jJ, dC int32
	var jK, jL, jM, dD, P, jN, jO, bU, jP, dE, dF, aQ, jQ, jR, jS, aR int32
	var jT, ad, bV, jU, jV, jW, ae, jX, jY, bW, jZ, j0, j1, bX, j2, dG int32
	var dH, dI, j3, j4, j5, dJ, aS, j6, A, B, C, D, j7, j8, j9, ka int32
	var kb, kc, bY, kd, ke, kf, dK, kg, aT, kh, ki, kj, bZ, kk, dL, kl int32
	var km, dM, kn, ko, af, kp, dN, kq, kr, ks, b0, kt, E, ku, kv, kw int32
	var kx, ky, kz, dO, kA, kB, aU, b1, kC, kD, kE, kF, kG, kH, kI, kJ int32
	var dP, kK, kL, dQ, kM, kN, kO, kP, kQ, kR, kS, dR, kT, kU, kV, dS int32
	var kW, aV, kX, b2, kY, kZ, k0, k1, k2, b3, k3, k4, k5, aW, aX, ag int32
	var k6, k7, k8, k9, la, lb, lc, u, ld, dT, b4, le, lf, aY, lg, lh int32
	var dU, li, k, lj, lk, ah, ll, dV, lm, ln, lo, dW, Q, lp, lq, b5 int32
	var lr, dX, dY, aZ, ls, lt, lu, a0, lv, ai, b6, lw, lx, ly, aj, lz int32
	var lA, b7, lB, lC, lD, b8, lE, dZ, d0, d1, lF, lG, lH, d2, a1, lI int32
	var F, G, H, I, lJ, lK, lL, lM, lN, lO, b9, lP, lQ, lR, d3, lS int32
	var a2, lT, lU, lV, ca, lW, d4, lX, lY, d5, lZ, cb, d6, cc, l1, a3 int32
	var l2, l3, l4, l5, l6, a4, l7, l8, l9, ma, cd, d7, d8, d9, mb, mc int32
	var md, me, mf, mg, mh, ce, mi, mj, cf, mk, a5, a6, cg, a7, ml, ea int32
	var mm, mn, a8, mo, mp, eb, ec, mq, mr, ed, ms, ee, ef, mt, eg, eh int32
	var mu, mv, mw, mx, my, mz, a9, mA, mB, mC, ei, mD, ej, ch, mE, d int32
	var e, f, g, mF, mG, mH, mI, mJ, mK, ba, mL, mM, mN int32
	ak = 0
	ek = m.G1
	if ek == 2 {
		goto B
	}
	J = l0
	ci = ak
	am = ak
	cj = ak
C:
	et = m.G1
	if et == 2 {
		goto D
	}
	c = ak
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	R = ci
	K = cj
G:
	eD = m.G1
	if R != 0 {
		goto H
	}
	cl = 1
I:
	if cl != 0 {
		goto J
	}
	l = J
	bI = R
	bJ = am
K:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(c == 6) != 0 {
		goto L
	}
	z = bI
M:
	iN = m.G1
	iO = m.G1
	if iO != 0 {
		goto N
	}
	aa = base.B2i32(z == 2)
O:
	if aa != 0 {
		goto P
	}
	dt = 1
Q:
	if dt != 0 {
		goto R
	}
	cb = l
	d6 = z
	cc = aa
S:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(c == 16) != 0 {
		goto T
	}
	ej = cc
U:
	ch = ej
i:
	mE = m.G1
	if mE == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(al)))
	eq = *(*int32)(unsafe.Add(a, uint32(al)+8))
	er = *(*int32)(unsafe.Add(a, uint32(al)+12))
	es = *(*int32)(unsafe.Add(a, uint32(al)+4))
	J = ep
	ci = es
	am = eq
	cj = er
	goto C
a:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = g
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = d
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = K
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 16
	m.StepsLeft = b
	return 0
D:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	c = ez
	goto E
F:
	eB = m.G0
	ck = eB - 16
	m.G0 = ck
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	R = base.B2i32(eC&8223 != 8194)
	K = ck
	goto G
H:
	cl = eD
	goto I
J:
	eE = m.G1
	cm = 0
	if base.B2i32(eE == cm)|base.B2i32(c == cm) != 0 {
		goto W
	}
	n = am
X:
	fa = m.G1
	if fa == 0 {
		goto Y
	}
	o = J
	ao = R
Z:
	fb = m.G1
	if fb == 0 {
		goto aa
	}
	S = ao
ab:
	fd = m.G1
	if S != 0 {
		goto ac
	}
	cv = 1
ad:
	if cv != 0 {
		goto ae
	}
	av = o
af:
	gb = m.G1
	if gb == 0 {
		goto ag
	}
	r = av
	bo = S
j:
	gc = m.G1
	if gc == 0 {
		goto ah
	}
	cJ = bo
ai:
	s = r
	N = cJ
e:
	gd = m.G1
	if gd == 0 {
		goto aj
	}
	aw = N
ak:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(c == 2) != 0 {
		goto al
	}
	aE = aw
am:
	gT = m.G1
	if gT == 0 {
		goto an
	}
ao:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 3) != 0 {
		goto ap
	}
	c7 = s
aq:
	aH = c7
	aI = aE
ar:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(c == 4) != 0 {
		goto as
	}
	bH = aH
at:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(c == 5) != 0 {
		goto au
	}
	dh = bH
av:
	ib = m.G1
	if ib == 0 {
		ch = n
		goto i
	}
	l = dh
	bI = aI
	bJ = n
	goto K
W:
	cn = 0
	eF = m.G1
	if eF == 2 {
		goto aw
	}
	an = 16942489
	bc = 8
	co = cn
ax:
	eN = m.G1
	if eN == 2 {
		goto ay
	}
	cp = cn
az:
	eU = m.G1
	if eU == 0 {
		goto aA
	}
	bd = co
aB:
	eW = m.G1
	cq = 0
	if base.B2i32(eW == cq)|base.B2i32(cp == cq) != 0 {
		goto aC
	}
	cr = an
aD:
	eZ = m.G1
	if eZ == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e9 = m.G1
	if e9 == 1 {
		d = J
		e = R
		f = am
		g = 0
		goto a
	}
	n = cs
	goto X
aw:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bb)))
	eL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	an = eK
	bc = eL
	co = eM
	goto ax
aF:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(be))) = an
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	cs = 0
	goto k
ay:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cp = eT
	goto az
aA:
	eV = *(*int32)(unsafe.Add(a, _consts[23]))
	bd = eV
	goto aB
aC:
	m.StepsLeft = b - 1
	eX = Fn7545(m, bd, an, bc, 2)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto aF
	}
	cr = eX
	goto aD
aE:
	cs = cr
	goto k
Y:
	ct = *(*int32)(unsafe.Add(a, uint32(J+68)))
	o = ct
	ao = base.B2i32(ct == 0)
	goto Z
aa:
	if ao != 0 {
		r = o
		bo = ao
		goto j
	}
	cu = o & 3
	if cu != 0 {
		r = o
		bo = cu
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(o)))
	S = base.B2i32(fc&30 != 2)
	goto ab
ac:
	cv = fd
	goto ad
ae:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(c == 1) != 0 {
		goto aG
	}
	bn = o
aH:
	ga = m.G1
	if ga == 0 {
		aH = bn
		aI = S
		goto ar
	}
	av = bn
	goto af
aG:
	bf = 0
	ff = m.G1
	if ff == 2 {
		goto aI
	}
	ap = o
	aq = bf
	T = bf
aJ:
	fn = m.G1
	if fn == 2 {
		goto aK
	}
	q = bf
aL:
	fu = m.G1
	cw = 0
	if base.B2i32(fu == cw)|base.B2i32(q == cw) != 0 {
		goto aM
	}
	ar = ap
aN:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(q == 1) != 0 {
		goto aO
	}
	i = ar
aP:
	fA = m.G1
	if fA == 0 {
		goto aQ
	}
	U = aq
aR:
	fC = m.G1
	if U != 0 {
		goto aS
	}
	cy = 1
aT:
	if cy != 0 {
		goto aU
	}
	L = U
aV:
	fG = m.G1
	if fG == 0 {
		goto aW
	}
	bi = T
aX:
	fI = m.G1
	if fI|bi == 0 {
		goto aY
	}
	as = bi
aZ:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(q == 3) != 0 {
		goto a0
	}
	at = L
a1:
	fM = m.G1
	if fM == 0 {
		goto a2
	}
	V = at
	bj = as
a3:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(q == 4) != 0 {
		goto a4
	}
	W = bj
a5:
	fQ = m.G1
	if fQ == 0 {
		goto a6
	}
	bk = V
a7:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(q == 5) != 0 {
		goto a8
	}
	bl = bk
a9:
	fV = m.G1
	if bl != 0 {
		goto ba
	}
	cC = 1
bb:
	if cC == 0 {
		au = i
		goto f
	}
	cD = bl
	cE = W
bc:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(q == 6) != 0 {
		goto bd
	}
	cF = i
be:
	au = cF
f:
	fZ = m.G1
	if fZ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cH = 1
	f9 = m.G1
	if f9 == cH {
		d = o
		e = S
		f = n
		g = cH
		goto a
	}
	bn = cG
	goto aH
aI:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bg)))
	fl = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ap = fk
	aq = fm
	T = fl
	goto aJ
b:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = y
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = x
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	cG = 0
	goto l
aK:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	q = ft
	goto aL
aM:
	bh = 0
	m.StepsLeft = b - 1
	fv = Fn8705(m, ap, 2865, bh, bh)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		v = ap
		w = aq
		x = T
		y = bh
		goto b
	}
	ar = fv
	goto aN
aO:
	m.StepsLeft = b - 1
	fy = Fn7579(m, ar)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fz = m.G1
	if fz == cx {
		v = ar
		w = aq
		x = T
		y = cx
		goto b
	}
	i = fy
	goto aP
aQ:
	m.StepsLeft = b - 1
	fB = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	U = fB
	goto aR
aS:
	cy = fC
	goto aT
aU:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(q == 2) != 0 {
		goto bg
	}
	cz = U
bh:
	L = cz
	goto aV
bg:
	m.StepsLeft = b - 1
	fE = Fn3610(m)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		v = i
		w = U
		x = T
		y = 2
		goto b
	}
	cz = fE
	goto bh
aW:
	fH = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bi = base.B2i32(fH != 1)
	goto aX
aY:
	m.StepsLeft = b - 1
	cA = Fn3558(m, L)
	a = m.M
	b = m.StepsLeft
	cB = base.B2i32(cA == 0)
	if cA == 0 {
		V = L
		bj = cB
		goto a3
	}
	as = cB
	goto aZ
a0:
	m.StepsLeft = b - 1
	fK = Fn7535(m, i)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		v = i
		w = L
		x = as
		y = 3
		goto b
	}
	at = fK
	goto a1
a2:
	if at == 0 {
		cD = at
		cE = as
		goto bc
	}
	au = i
	goto f
a4:
	m.StepsLeft = b - 1
	fO = Fn3563(m, i)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		v = i
		w = V
		x = bj
		y = 4
		goto b
	}
	W = fO
	goto a5
a6:
	fR = base.B2i32(V == W)
	if V == W {
		au = i
		goto f
	}
	bk = fR
	goto a7
a8:
	m.StepsLeft = b - 1
	fT = Fn7535(m, i)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		v = i
		w = bk
		x = W
		y = 5
		goto b
	}
	bl = fT
	goto a9
ba:
	cC = fV
	goto bb
bd:
	m.StepsLeft = b - 1
	fX = Fn7652(m, i)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		v = i
		w = cD
		x = cE
		y = 6
		goto b
	}
	cF = fX
	goto be
bf:
	cG = au
	goto l
ag:
	s = av
	N = av + 4
	goto e
ah:
	switch r {
	case 0:
		s = r
		N = 18723716
		goto e
	default:
	case 2:
		goto bi
	case 6:
		goto bj
	}
	if r&1 != 0 {
		goto bk
	}
	cI = 18725212
bl:
	cJ = cI
	goto ai
bj:
	s = r
	N = 18723712
	goto e
bi:
	s = r
	N = 18723708
	goto e
bk:
	cI = 18723644
	goto bl
aj:
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = ge
	goto ak
al:
	ax = 0
	gg = m.G1
	if gg == 2 {
		goto bm
	}
	bp = aw
	cK = ax
	cL = ax
	cM = ax
bn:
	gq = m.G1
	if gq == 2 {
		goto bo
	}
	bq = ax
bp:
	gx = m.G1
	if gx == 0 {
		goto bq
	}
	az = bp
	aA = cK
	bs = cL
	aB = cM
br:
	gA = m.G1
	cN = 0
	if base.B2i32(gA == cN)|base.B2i32(bq == cN) != 0 {
		goto bs
	}
	aC = az
bt:
	gD = m.G1
	gE = m.G1
	if gE != 0 {
		goto bu
	}
	cO = base.B2i32(aC == 2)
bv:
	if cO != 0 {
		goto bw
	}
	cP = 1
bx:
	if cP != 0 {
		goto by
	}
	cS = aA
bz:
	gI = m.G1
	if gI == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gS = m.G1
	if gS == 1 {
		d = s
		e = aw
		f = n
		g = 2
		goto a
	}
	aE = cV
	goto am
bm:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 16
	gk = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(ay)))
	gm = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bp = gl
	cK = gp
	cL = gm
	cM = gn
	goto bn
n:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cU
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cT
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 16
	cV = 0
	goto m
bo:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bq = gw
	goto bp
bq:
	gy = m.G0
	br = gy - 16
	m.G0 = br
	m.StepsLeft = b - 1
	gz = Fn6049(m, bp)
	a = m.M
	b = m.StepsLeft
	az = gz
	aA = 2
	bs = br
	aB = br + 15
	goto br
bs:
	m.StepsLeft = b - 1
	gB = Fn8423(m, az, aB, 4637)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cT = az
		cU = 0
		goto n
	}
	aC = gB
	goto bt
bu:
	cO = aB
	goto bv
bw:
	cP = gD
	goto bx
by:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bq == 1) != 0 {
		goto bB
	}
	cR = aA
bC:
	cS = cR
	goto bz
bB:
	m.StepsLeft = b - 1
	gG = Fn7553(m, aC)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	gH = m.G1
	if gH == cQ {
		cT = aC
		cU = cQ
		goto n
	}
	cR = gG
	goto bC
bA:
	m.G0 = bs + 16
	cV = cS
	goto m
an:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	goto ao
ap:
	aF = 0
	gV = m.G1
	if gV == 2 {
		goto bD
	}
	bt = 16939884
	aG = K
	cW = aF
	bu = aF
	cX = aF
bE:
	g5 = m.G1
	if g5 == 2 {
		goto bF
	}
	bv = aF
bG:
	hc = m.G1
	if hc == 0 {
		goto bH
	}
	bx = cW
	by = cX
bI:
	hd = m.G1
	cZ = 0
	if base.B2i32(hd == cZ)|base.B2i32(bv == cZ) != 0 {
		goto bJ
	}
	O = bx
bK:
	hg = m.G1
	if hg == 0 {
		goto bL
	}
	bz = bu
bM:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bv == 1) != 0 {
		goto bN
	}
bO:
	hl = m.G1
	if hl == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hv = m.G1
	if hv == 1 {
		d = s
		e = aE
		f = n
		g = 3
		goto a
	}
	c7 = c6
	goto aq
bD:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 20
	gZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(X)))
	g1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bt = g0
	aG = g4
	cW = g1
	bu = g2
	cX = g3
	goto bE
p:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = c5
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = by
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 20
	c6 = 0
	goto o
bF:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bv = hb
	goto bG
bH:
	cY = m.G0
	bw = cY - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = aG
	bx = cY
	by = bw
	goto bI
bJ:
	m.StepsLeft = b - 1
	he = Fn7551(m, 120)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		c3 = bx
		c4 = bu
		c5 = 0
		goto p
	}
	O = he
	goto bK
bL:
	c0 = O + 16
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if hh&32 != 0 {
		goto bQ
	}
	c1 = c0
bR:
	bz = c1
	goto bM
bQ:
	hi = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = hi
	goto bR
bN:
	m.StepsLeft = b - 1
	Fn7438(m, O, bz, bt, aG)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hk = m.G1
	if hk == c2 {
		c3 = O
		c4 = bz
		c5 = c2
		goto p
	}
	goto bO
bP:
	m.G0 = by + 16
	c6 = O
	goto o
as:
	bA = 0
	hx = m.G1
	if hx == 2 {
		goto bS
	}
	bC = n
	p = aH
	c8 = bA
bT:
	hF = m.G1
	if hF == 2 {
		goto bU
	}
	bD = bA
bV:
	hM = m.G1
	if hM == 0 {
		goto bW
	}
	c9 = bA
	aJ = c8
bX:
	hO = m.G1
	if hO == 0 {
		goto bY
	}
bZ:
	hQ = m.G1
	da = 0
	if base.B2i32(hQ == da)|base.B2i32(bD == da) != 0 {
		goto b0
	}
	bF = p
b1:
	hT = m.G1
	if hT == 0 {
		goto b2
	}
b3:
	aK = bF
b4:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(bD == 1) != 0 {
		goto b5
	}
	dc = aK
b6:
	hX = m.G1
	if hX == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h7 = m.G1
	if h7 == 1 {
		d = aH
		e = aI
		f = n
		g = 4
		goto a
	}
	bH = df
	goto at
bS:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 12
	hB = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(bB)))
	hD = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bC = hC
	p = hD
	c8 = hE
	goto bT
r:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = de
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aJ
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 12
	df = 0
	goto q
bU:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	bD = hL
	goto bV
bW:
	hN = m.G0
	bE = hN - 16
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = p
	c9 = base.B2i32(p == 0)
	aJ = bE
	goto bX
bY:
	if c9 != 0 {
		goto s
	}
	if p&3 != 0 {
		goto s
	}
	hP = *(*int32)(unsafe.Add(a, uint32(p)))
	if hP&31 == 5 {
		aK = p
		goto b4
	}
s:
	goto bZ
b0:
	m.StepsLeft = b - 1
	hR = Fn6087(m, p, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		dd = p
		de = 0
		goto r
	}
	bF = hR
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bF
	goto b3
b5:
	m.StepsLeft = b - 1
	hV = Fn7626(m, bC, aK)
	a = m.M
	b = m.StepsLeft
	db = 1
	hW = m.G1
	if hW == db {
		dd = aK
		de = db
		goto r
	}
	dc = hV
	goto b6
b7:
	m.G0 = aJ + 16
	df = dc
	goto q
au:
	dg = 1
	m.StepsLeft = b - 1
	h9 = Fn7558(m, n, 16940801, dg)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == dg {
		d = bH
		e = aI
		f = n
		g = 5
		goto a
	}
	dh = h9
	goto av
L:
	di = 0
	id = m.G1
	if id == 2 {
		goto b8
	}
	aL = l
	dk = di
b9:
	il = m.G1
	if il == 2 {
		goto ca
	}
	bK = di
cb:
	is = m.G1
	if is == 0 {
		goto cc
	}
	Z = dk
cd:
	iu = m.G1
	if Z != 0 {
		goto ce
	}
	dl = 1
cf:
	if dl != 0 {
		goto cg
	}
	bM = Z
ch:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(bK == 1) != 0 {
		goto ci
	}
	do = aL
cj:
	iC = m.G1
	if iC == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iM = m.G1
	if iM == 1 {
		d = l
		e = bI
		f = bJ
		g = 6
		goto a
	}
	z = ds
	goto M
b8:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 8
	ii = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(dj)))
	ik = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	aL = ij
	dk = ik
	goto b9
u:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = dq
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aL
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = dp
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 8
	ds = 0
	goto t
ca:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	bK = ir
	goto cb
cc:
	it = *(*int32)(unsafe.Add(a, _consts[73]))
	Z = it
	goto cd
ce:
	dl = iu
	goto cf
cg:
	iv = m.G1
	dm = 0
	if base.B2i32(iv == dm)|base.B2i32(bK == dm) != 0 {
		goto cl
	}
	bL = Z
cm:
	iy = m.G1
	if iy == 0 {
		goto cn
	}
co:
	bM = bL
	goto ch
cl:
	m.StepsLeft = b - 1
	iw = Fn7932(m, 16912191, 17)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		dp = Z
		dq = 0
		goto u
	}
	bL = iw
	goto cm
cn:
	*(*int32)(unsafe.Add(a, _consts[73])) = bL
	goto co
ci:
	m.StepsLeft = b - 1
	iA = Fn8480(m, aL, bM)
	a = m.M
	b = m.StepsLeft
	dn = 1
	iB = m.G1
	if iB == dn {
		dp = bM
		dq = dn
		goto u
	}
	do = iA
	goto cj
ck:
	ds = do
	goto t
N:
	aa = bJ
	goto O
P:
	dt = iN
	goto Q
R:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(c == 7) != 0 {
		goto cp
	}
	h = aa
cq:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(c == 8) != 0 {
		goto cr
	}
	aT = z
cs:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 9) != 0 {
		goto ct
	}
	bZ = aT
cu:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(c == 10) != 0 {
		goto cv
	}
	dM = bZ
cw:
	kn = m.G1
	if kn == 0 {
		goto cx
	}
	af = dM
cy:
	kp = m.G1
	if af != 0 {
		goto cz
	}
	dN = 1
cA:
	if dN != 0 {
		goto cB
	}
	E = af
cC:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(c == 12) != 0 {
		goto cD
	}
	aV = l
cE:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(c == 13) != 0 {
		goto cF
	}
	a2 = aV
cG:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(c == 14) != 0 {
		goto cH
	}
	ca = a2
cI:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(c == 15) != 0 {
		goto cJ
	}
	d5 = ca
cK:
	lZ = m.G1
	if lZ == 0 {
		ch = h
		goto i
	}
	cb = d5
	d6 = E
	cc = h
	goto S
cp:
	du = 0
	iQ = m.G1
	if iQ == 2 {
		goto cL
	}
	aM = 16942301
	bO = 13
	dv = du
cM:
	iY = m.G1
	if iY == 2 {
		goto cN
	}
	dw = du
cO:
	i5 = m.G1
	if i5 == 0 {
		goto cP
	}
	bP = dv
cQ:
	i7 = m.G1
	dx = 0
	if base.B2i32(i7 == dx)|base.B2i32(dw == dx) != 0 {
		goto cR
	}
	dy = aM
cS:
	ja = m.G1
	if ja == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jk = m.G1
	if jk == 1 {
		d = l
		e = z
		f = aa
		g = 7
		goto a
	}
	h = dz
	goto cq
cL:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 12
	iU = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(bN)))
	iW = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	aM = iV
	bO = iW
	dv = iX
	goto cM
cU:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 12
	dz = 0
	goto v
cN:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dw = i4
	goto cO
cP:
	i6 = *(*int32)(unsafe.Add(a, _consts[23]))
	bP = i6
	goto cQ
cR:
	m.StepsLeft = b - 1
	i8 = Fn7545(m, bP, aM, bO, 2)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto cU
	}
	dy = i8
	goto cS
cT:
	dz = dy
	goto v
cr:
	bR = 0
	jm = m.G1
	if jm == 2 {
		goto cV
	}
	aN = z
	aO = bR
	ab = bR
cW:
	ju = m.G1
	if ju == 2 {
		goto cX
	}
	t = bR
cY:
	jB = m.G1
	dA = 0
	if base.B2i32(jB == dA)|base.B2i32(t == dA) != 0 {
		goto cZ
	}
	aP = aN
c0:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(t == 1) != 0 {
		goto c1
	}
	j = aP
c2:
	jH = m.G1
	if jH == 0 {
		goto c3
	}
	ac = aO
c4:
	jJ = m.G1
	if ac != 0 {
		goto c5
	}
	dC = 1
c6:
	if dC != 0 {
		goto c7
	}
	P = ac
c8:
	jN = m.G1
	if jN == 0 {
		goto c9
	}
	bU = ab
da:
	jP = m.G1
	if jP|bU == 0 {
		goto db
	}
	aQ = bU
dc:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(t == 3) != 0 {
		goto dd
	}
	aR = P
de:
	jT = m.G1
	if jT == 0 {
		goto df
	}
	ad = aR
	bV = aQ
dg:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(t == 4) != 0 {
		goto dh
	}
	ae = bV
di:
	jX = m.G1
	if jX == 0 {
		goto dj
	}
	bW = ad
dk:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(t == 5) != 0 {
		goto dl
	}
	bX = bW
dm:
	j2 = m.G1
	if bX != 0 {
		goto dn
	}
	dG = 1
do:
	if dG == 0 {
		aS = j
		goto g
	}
	dH = bX
	dI = ae
dp:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(t == 6) != 0 {
		goto dq
	}
	dJ = j
dr:
	aS = dJ
g:
	j6 = m.G1
	if j6 == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kg = m.G1
	if kg == 1 {
		d = l
		e = z
		f = h
		g = 8
		goto a
	}
	aT = dK
	goto cs
cV:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 12
	jq = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(bS)))
	js = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aN = jr
	aO = jt
	ab = js
	goto cW
c:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = D
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = A
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = C
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 12
	dK = 0
	goto w
cX:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	t = jA
	goto cY
cZ:
	bT = 0
	m.StepsLeft = b - 1
	jC = Fn8705(m, aN, 2865, bT, bT)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		A = aN
		B = aO
		C = ab
		D = bT
		goto c
	}
	aP = jC
	goto c0
c1:
	m.StepsLeft = b - 1
	jF = Fn7579(m, aP)
	a = m.M
	b = m.StepsLeft
	dB = 1
	jG = m.G1
	if jG == dB {
		A = aP
		B = aO
		C = ab
		D = dB
		goto c
	}
	j = jF
	goto c2
c3:
	m.StepsLeft = b - 1
	jI = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	ac = jI
	goto c4
c5:
	dC = jJ
	goto c6
c7:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(t == 2) != 0 {
		goto dt
	}
	dD = ac
du:
	P = dD
	goto c8
dt:
	m.StepsLeft = b - 1
	jL = Fn3610(m)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		A = j
		B = ac
		C = ab
		D = 2
		goto c
	}
	dD = jL
	goto du
c9:
	jO = *(*int32)(unsafe.Add(a, uint32(P+12)))
	bU = base.B2i32(jO != 1)
	goto da
db:
	m.StepsLeft = b - 1
	dE = Fn3558(m, P)
	a = m.M
	b = m.StepsLeft
	dF = base.B2i32(dE == 0)
	if dE == 0 {
		ad = P
		bV = dF
		goto dg
	}
	aQ = dF
	goto dc
dd:
	m.StepsLeft = b - 1
	jR = Fn7535(m, j)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		A = j
		B = P
		C = aQ
		D = 3
		goto c
	}
	aR = jR
	goto de
df:
	if aR == 0 {
		dH = aR
		dI = aQ
		goto dp
	}
	aS = j
	goto g
dh:
	m.StepsLeft = b - 1
	jV = Fn3563(m, j)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		A = j
		B = ad
		C = bV
		D = 4
		goto c
	}
	ae = jV
	goto di
dj:
	jY = base.B2i32(ad == ae)
	if ad == ae {
		aS = j
		goto g
	}
	bW = jY
	goto dk
dl:
	m.StepsLeft = b - 1
	j0 = Fn7535(m, j)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		A = j
		B = bW
		C = ae
		D = 5
		goto c
	}
	bX = j0
	goto dm
dn:
	dG = j2
	goto do
dq:
	m.StepsLeft = b - 1
	j4 = Fn7652(m, j)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		A = j
		B = dH
		C = dI
		D = 6
		goto c
	}
	dJ = j4
	goto dr
ds:
	dK = aS
	goto w
ct:
	m.StepsLeft = b - 1
	ki = Fn7629(m, h, aT)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		d = l
		e = aT
		f = h
		g = 9
		goto a
	}
	bZ = ki
	goto cu
cv:
	dL = 1
	m.StepsLeft = b - 1
	kl = Fn7558(m, h, 16936925, dL)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == dL {
		d = l
		e = bZ
		f = h
		g = 10
		goto a
	}
	dM = kl
	goto cw
cx:
	ko = *(*int32)(unsafe.Add(a, _consts[74]))
	af = ko
	goto cy
cz:
	dN = kp
	goto cA
cB:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(c == 11) != 0 {
		goto dv
	}
	b0 = af
dw:
	kt = m.G1
	if kt == 0 {
		goto dx
	}
dy:
	E = b0
	goto cC
dv:
	m.StepsLeft = b - 1
	kr = Fn7932(m, 16912134, 14)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		d = l
		e = af
		f = h
		g = 11
		goto a
	}
	b0 = kr
	goto dw
dx:
	*(*int32)(unsafe.Add(a, _consts[74])) = b0
	goto dy
cD:
	kv = m.G1
	if kv == 2 {
		goto dz
	}
	aU = l
	b1 = E
dA:
	kC = m.G1
	kD = m.G1
	if kD == 2 {
		goto dB
	}
	dP = 0
dC:
	if base.B2i32(kC == 0)|base.B2i32(dP == 0) != 0 {
		goto dD
	}
	dQ = aU
dE:
	kM = m.G1
	if kM == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kW = m.G1
	if kW == 1 {
		d = l
		e = E
		f = h
		g = 12
		goto a
	}
	aV = dS
	goto cE
dz:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 8
	kz = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(dO)))
	kB = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	aU = kA
	b1 = kB
	goto dA
dG:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = 0
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aU
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = b1
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 8
	dS = 0
	goto x
dB:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	dP = kJ
	goto dC
dD:
	m.StepsLeft = b - 1
	kK = Fn8478(m, aU, b1, 2)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dG
	}
	dQ = kK
	goto dE
dF:
	dS = dQ
	goto x
cF:
	b2 = 0
	kY = m.G1
	if kY == 2 {
		goto dH
	}
	aW = aV
	aX = b2
	ag = b2
dI:
	k6 = m.G1
	if k6 == 2 {
		goto dJ
	}
	u = b2
dK:
	ld = m.G1
	dT = 0
	if base.B2i32(ld == dT)|base.B2i32(u == dT) != 0 {
		goto dL
	}
	aY = aW
dM:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(u == 1) != 0 {
		goto dN
	}
	k = aY
dO:
	lj = m.G1
	if lj == 0 {
		goto dP
	}
	ah = aX
dQ:
	ll = m.G1
	if ah != 0 {
		goto dR
	}
	dV = 1
dS:
	if dV != 0 {
		goto dT
	}
	Q = ah
dU:
	lp = m.G1
	if lp == 0 {
		goto dV
	}
	b5 = ag
dW:
	lr = m.G1
	if lr|b5 == 0 {
		goto dX
	}
	aZ = b5
dY:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(u == 3) != 0 {
		goto dZ
	}
	a0 = Q
d0:
	lv = m.G1
	if lv == 0 {
		goto d1
	}
	ai = a0
	b6 = aZ
d2:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(u == 4) != 0 {
		goto d3
	}
	aj = b6
d4:
	lz = m.G1
	if lz == 0 {
		goto d5
	}
	b7 = ai
d6:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(u == 5) != 0 {
		goto d7
	}
	b8 = b7
d8:
	lE = m.G1
	if b8 != 0 {
		goto d9
	}
	dZ = 1
ea:
	if dZ == 0 {
		a1 = k
		goto h
	}
	d0 = b8
	d1 = aj
eb:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(u == 6) != 0 {
		goto ec
	}
	d2 = k
ed:
	a1 = d2
h:
	lI = m.G1
	if lI == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lS = m.G1
	if lS == 1 {
		d = aV
		e = E
		f = h
		g = 13
		goto a
	}
	a2 = d3
	goto cG
dH:
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 - 12
	k2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	k5 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aW = k3
	aX = k5
	ag = k4
	goto dI
d:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = I
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = F
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = H
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 12
	d3 = 0
	goto y
dJ:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	u = lc
	goto dK
dL:
	b4 = 0
	m.StepsLeft = b - 1
	le = Fn8705(m, aW, 2865, b4, b4)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		F = aW
		G = aX
		H = ag
		I = b4
		goto d
	}
	aY = le
	goto dM
dN:
	m.StepsLeft = b - 1
	lh = Fn7579(m, aY)
	a = m.M
	b = m.StepsLeft
	dU = 1
	li = m.G1
	if li == dU {
		F = aY
		G = aX
		H = ag
		I = dU
		goto d
	}
	k = lh
	goto dO
dP:
	m.StepsLeft = b - 1
	lk = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	ah = lk
	goto dQ
dR:
	dV = ll
	goto dS
dT:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(u == 2) != 0 {
		goto ef
	}
	dW = ah
eg:
	Q = dW
	goto dU
ef:
	m.StepsLeft = b - 1
	ln = Fn3610(m)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		F = k
		G = ah
		H = ag
		I = 2
		goto d
	}
	dW = ln
	goto eg
dV:
	lq = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	b5 = base.B2i32(lq != 1)
	goto dW
dX:
	m.StepsLeft = b - 1
	dX = Fn3558(m, Q)
	a = m.M
	b = m.StepsLeft
	dY = base.B2i32(dX == 0)
	if dX == 0 {
		ai = Q
		b6 = dY
		goto d2
	}
	aZ = dY
	goto dY
dZ:
	m.StepsLeft = b - 1
	lt = Fn7535(m, k)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		F = k
		G = Q
		H = aZ
		I = 3
		goto d
	}
	a0 = lt
	goto d0
d1:
	if a0 == 0 {
		d0 = a0
		d1 = aZ
		goto eb
	}
	a1 = k
	goto h
d3:
	m.StepsLeft = b - 1
	lx = Fn3563(m, k)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		F = k
		G = ai
		H = b6
		I = 4
		goto d
	}
	aj = lx
	goto d4
d5:
	lA = base.B2i32(ai == aj)
	if ai == aj {
		a1 = k
		goto h
	}
	b7 = lA
	goto d6
d7:
	m.StepsLeft = b - 1
	lC = Fn7535(m, k)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		F = k
		G = b7
		H = aj
		I = 5
		goto d
	}
	b8 = lC
	goto d8
d9:
	dZ = lE
	goto ea
ec:
	m.StepsLeft = b - 1
	lG = Fn7652(m, k)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		F = k
		G = d0
		H = d1
		I = 6
		goto d
	}
	d2 = lG
	goto ed
ee:
	d3 = a1
	goto y
cH:
	m.StepsLeft = b - 1
	lU = Fn7629(m, h, a2)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		d = a2
		e = E
		f = h
		g = 14
		goto a
	}
	ca = lU
	goto cI
cJ:
	d4 = 1
	m.StepsLeft = b - 1
	lX = Fn7558(m, h, 16940801, d4)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == d4 {
		d = ca
		e = E
		f = h
		g = 15
		goto a
	}
	d5 = lX
	goto cK
T:
	a3 = 0
	l2 = m.G1
	if l2 == 2 {
		goto eh
	}
	cd = cb
	d7 = a3
	d8 = a3
	d9 = a3
ei:
	mb = m.G1
	if mb == 2 {
		goto ej
	}
	ce = a3
ek:
	mi = m.G1
	if mi == 0 {
		goto el
	}
	a5 = cd
	a6 = d7
	cg = d8
	a7 = d9
em:
	ml = m.G1
	ea = 0
	if base.B2i32(ml == ea)|base.B2i32(ce == ea) != 0 {
		goto en
	}
	a8 = a5
eo:
	mo = m.G1
	mp = m.G1
	if mp != 0 {
		goto ep
	}
	eb = base.B2i32(a8 == 2)
eq:
	if eb != 0 {
		goto er
	}
	ec = 1
es:
	if ec != 0 {
		goto et
	}
	ef = a6
eu:
	mt = m.G1
	if mt == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mD = m.G1
	if mD == 1 {
		d = cb
		e = d6
		f = cc
		g = 16
		goto a
	}
	ej = ei
	goto U
eh:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 16
	l6 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l8 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	cd = l7
	d7 = ma
	d8 = l8
	d9 = l9
	goto ei
A:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = eh
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = eg
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 16
	ei = 0
	goto z
ej:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	ce = mh
	goto ek
el:
	mj = m.G0
	cf = mj - 16
	m.G0 = cf
	m.StepsLeft = b - 1
	mk = Fn6049(m, cd)
	a = m.M
	b = m.StepsLeft
	a5 = mk
	a6 = 2
	cg = cf
	a7 = cf + 15
	goto em
en:
	m.StepsLeft = b - 1
	mm = Fn8423(m, a5, a7, 4637)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		eg = a5
		eh = 0
		goto A
	}
	a8 = mm
	goto eo
ep:
	eb = a7
	goto eq
er:
	ec = mo
	goto es
et:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(ce == 1) != 0 {
		goto ew
	}
	ee = a6
ex:
	ef = ee
	goto eu
ew:
	m.StepsLeft = b - 1
	mr = Fn7553(m, a8)
	a = m.M
	b = m.StepsLeft
	ed = 1
	ms = m.G1
	if ms == ed {
		eg = a8
		eh = ed
		goto A
	}
	ee = mr
	goto ex
ev:
	m.G0 = cg + 16
	ei = ef
	goto z
V:
	m.G0 = K + 16
	m.StepsLeft = b
	return ch
}
func Fn6768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, b2, b3, b4, b5, b6, f, b7, b8, b9, ca, cb, cc, cd, J, j int32
	var aU, aV, aW, aX, aY, ce, cf, cg, ch, ci, cj, ck, g, cl, cm, aZ int32
	var a0, a1, y, k, a2, z, aw, cn, a3, ax, K, A, co, a4, a5, cp int32
	var cq, cr, cs, ct, ay, cu, cv, cw, a6, L, az, cx, cy, cz, cA, cB int32
	var cC, cD, a7, cE, N, a8, cF, cG, a9, cH, cI, cJ, cK, cL, ba, cM int32
	var cN, O, aA, cO, cP, cQ, cR, cS, cT, cU, cV, bb, cW, cX, bc, cY int32
	var cZ, c0, c1, c2, c3, c4, bd, c5, c6, c7, be, c8, P, c9, aB, da int32
	var db, dc, dd, de, df, dg, aC, dh, di, dj, aD, dk, c, dl, bf, bg int32
	var aE, aF, dm, h, dn, B, do, dp, dq, dr, ds, l, dt, du, dv, dw int32
	var dx, dy, Q, R, S, bh, aG, bi, dz, dA, dB, dC, dD, dE, dF, C int32
	var dG, dH, T, U, D, dI, bj, dJ, dK, V, dL, W, dM, bk, bl, E int32
	var dN, aH, dO, aI, dP, dQ, bm, dR, aJ, dS, X, dT, dU, dV, Y, dW int32
	var n, bn, dX, dY, dZ, Z, d0, aa, ab, ac, d1, d2, d3, d4, d5, d6 int32
	var o, d7, d8, d9, bo, bp, ea, d, eb, bq, br, ad, ec, ae, ed, ee int32
	var ef, eg, eh, af, ei, ej, ek, el, e, bs, aK, bt, em, en, eo, ep int32
	var eq, er, es, aL, et, eu, bu, ag, F, ev, ah, bv, aM, G, ew, bw int32
	var bx, ex, ey, ai, ez, eA, by, eB, p, bz, bA, bB, aN, aO, eC, bC int32
	var bD, eD, eE, bE, eF, eG, bF, bG, bH, eH, eI, eJ, eK, eL, eM, aj int32
	var eN, eO, eP, eQ, eR, eS, eT, ak, eU, bI, bJ, bK, bL, q, bM, bN int32
	var eV, al, am, eW, bO, eX, eY, eZ, e0, e1, an, e2, e3, e4, e5, aP int32
	var aQ, aR, bP, e6, e7, e8, e9, fa, fb, fc, bQ, fd, fe, r, aS, ao int32
	var ap, ff, bR, bS, fg, fh, aq, fi, bT, fj, bU, fk, fl, fm, fn, fo int32
	var fp, ar, fq, fr, fs, bV, ft, H, fu, bW, as, at, bX, bY, bZ, b0 int32
	var fv, b1, I, au, av, fw, fx, fy, aT, fz, s, t, u, v, w, fA int32
	var fB, fC, fD, fE, fF, i, fG, fH, fI int32
	_, _ = eB, fx
	x = 0
	b2 = m.G1
	if b2 == 2 {
		goto n
	}
	J = l0
	j = l1
	aU = l2
	aV = x
	aW = x
	aX = x
	aY = x
o:
	ce = m.G1
	if ce == 2 {
		goto p
	}
	g = x
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	a0 = aU
	a1 = aW
	y = aY
s:
	k = a0
	a2 = aV
	z = a1
	aw = aX
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto u
	}
	K = k
	A = a2
v:
	co = m.G1
	a4 = 0
	if base.B2i32(co == a4)|base.B2i32(g == a4) != 0 {
		goto w
	}
	c = aw
x:
	dl = m.G1
	if dl == 0 {
		goto y
	}
	aE = A
	aF = z
z:
	dm = m.G1
	if dm != 0 {
		goto A
	}
	h = 0
B:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	d = aF
D:
	eb = m.G1
	if eb == 0 {
		goto E
	}
	ad = aE
F:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	ak = ad
J:
	eU = m.G1
	if eU == 0 {
		goto K
	}
	bK = h
	bL = ak
L:
	q = bK
	bM = bL
	bN = c
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = m.G1
	if eV == 0 {
		goto N
	}
	al = bM
	am = bN
O:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	H = al
Q:
	fu = m.G1
	if fu == 0 {
		goto R
	}
	bY = q
	bZ = H
	b0 = am
S:
	fv = m.G1
	if fv != 0 {
		goto T
	}
	b1 = 0
U:
	I = b1
	au = bZ
	av = b0
c:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	aT = I
f:
	fz = m.G1
	if fz == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 28
	b6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = b7
	j = cd
	aU = b8
	aV = b9
	aW = ca
	aX = cb
	aY = cc
	goto o
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = w
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 28
	m.StepsLeft = b
	return 0
p:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = ck
	goto q
r:
	cm = m.G0
	aZ = cm - 144
	m.G0 = aZ
	a0 = j
	a1 = J
	y = aZ
	goto s
u:
	if k == 0 {
		goto Y
	}
	a3 = 256
	if uint32(a3) <= uint32(k) {
		goto Z
	}
	ax = k
aa:
	K = k - ax
	A = ax
	goto v
Y:
	aT = 0
	goto f
Z:
	ax = a3
	goto aa
w:
	a5 = 0
	cp = m.G1
	if cp == 2 {
		goto ab
	}
	a6 = a5
	L = A
	az = z
ac:
	cx = m.G1
	if cx == 2 {
		goto ad
	}
	a7 = a5
ae:
	cE = m.G1
	if cE != 0 {
		goto af
	}
	N = 29
	a8 = base.B2i32(256 < uint32(L))
ag:
	cF = m.G1
	if a8&base.B2i32(cF == 0) != 0 {
		aB = N
		goto g
	}
	cG = m.G1
	a9 = 0
	if base.B2i32(cG == a9)|base.B2i32(a7 == a9) != 0 {
		goto ah
	}
	P = N
ai:
	c9 = m.G1
	if c9 == 0 {
		goto aj
	}
	aB = P
g:
	da = m.G1
	if da == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		s = K
		t = A
		u = z
		v = aw
		w = 0
		goto a
	}
	c = aD
	goto x
ab:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ay)))
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	a6 = cw
	L = cv
	az = cu
	goto ac
al:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = N
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	aD = 0
	goto d
ad:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	a7 = cD
	goto ae
af:
	N = a6
	a8 = 0
	goto ag
ah:
	cH = m.G1
	if cH == 2 {
		goto am
	}
	O = az
	aA = L
an:
	cO = m.G1
	cP = m.G1
	if cP == 2 {
		goto ao
	}
	bb = 0
ap:
	if base.B2i32(cO == 0)|base.B2i32(bb == 0) != 0 {
		goto aq
	}
	bc = O
ar:
	cY = m.G1
	if cY == 0 {
		be = bc & 65535
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c8 = m.G1
	if c8 == 1 {
		goto al
	}
	P = be
	goto ai
am:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(ba)))
	cN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	O = cM
	aA = cN
	goto an
as:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = O
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = aA
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	be = 0
	goto h
ao:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bb = cV
	goto ap
aq:
	m.StepsLeft = b - 1
	cW = m.Wasi_snapshot_preview1.Random_get(m, O, aA)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto as
	}
	bc = cW
	goto ar
aj:
	if P != 0 {
		aB = P
		goto g
	}
	aD = 0
	goto d
ak:
	*(*int32)(unsafe.Add(a, _consts[65])) = aB
	aD = -1
	goto d
y:
	bf = A + z
	bg = base.B2i32(c == 0)
	if c == 0 {
		k = K
		a2 = bg
		z = bf
		aw = c
		goto t
	}
	aE = bg
	aF = bf
	goto z
A:
	h = K
	goto B
C:
	B = 0
	do = m.G1
	if do == 2 {
		goto at
	}
	Q = 16847755
	R = 67108868
	S = B
	bh = B
	aG = B
	bi = B
au:
	dz = m.G1
	if dz == 2 {
		goto av
	}
	C = B
aw:
	dG = m.G1
	if dG == 0 {
		goto ax
	}
	U = bh
	D = bi
ay:
	dI = m.G1
	bj = 0
	if base.B2i32(dI == bj)|base.B2i32(C == bj) != 0 {
		goto az
	}
	V = U
aA:
	dL = m.G1
	if dL != 0 {
		goto aB
	}
	W = base.B2i32(V != -1)
aC:
	dM = m.G1
	if dM == 0 {
		goto aD
	}
	bk = W
aE:
	bl = V
	E = bk
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto aG
	}
	aI = bl
aH:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(C == 1) != 0 {
		goto aI
	}
	aJ = aI
aJ:
	dS = m.G1
	if dS == 0 {
		goto aK
	}
	X = E
aL:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(C == 2) != 0 {
		goto aM
	}
	Y = aJ
aN:
	dW = m.G1
	if base.B2i32(dW == 0)&base.B2i32(Y == -1) != 0 {
		bl = Y
		E = X
		goto aF
	}
	n = Y
	bn = X
aO:
	dX = m.G1
	if base.B2i32(dX == 0)&base.B2i32(2 < uint32(n)) != 0 {
		Z = n
		goto e
	}
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(C == 3) != 0 {
		goto aP
	}
aQ:
	Z = n
e:
	d0 = m.G1
	if d0 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = 1
	ea = m.G1
	if ea == bp {
		s = h
		t = aE
		u = aF
		v = c
		w = bp
		goto a
	}
	d = bo
	goto D
at:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 24
	ds = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	du = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = dt
	R = dy
	S = du
	bh = dv
	aG = dw
	bi = dx
	goto au
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = ac
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = D
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	bo = 0
	goto i
av:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	C = dF
	goto aw
ax:
	dH = m.G0
	T = dH - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = S
	U = T + 16
	D = T
	goto ay
az:
	m.StepsLeft = b - 1
	dJ = Fn9727(m, Q, R, U)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aa = U
		ab = aG
		ac = 0
		goto b
	}
	V = dJ
	goto aA
aB:
	W = aG
	goto aC
aD:
	if W != 0 {
		n = V
		bn = W
		goto aO
	}
	bk = 0
	goto aE
aG:
	aH = -1
	dO = *(*int32)(unsafe.Add(a, _consts[65]))
	if dO != 6 {
		Z = aH
		goto e
	}
	if 9999 < uint32(E) {
		Z = aH
		goto e
	}
	aI = aH
	goto aH
aI:
	m.StepsLeft = b - 1
	dQ = Fn9698(m)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dR = m.G1
	if dR == bm {
		aa = aI
		ab = E
		ac = bm
		goto b
	}
	aJ = dQ
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(D))) = S
	X = E + 1
	goto aL
aM:
	m.StepsLeft = b - 1
	dU = Fn9727(m, Q, R, D)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aa = aJ
		ab = X
		ac = 2
		goto b
	}
	Y = dU
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn4997(m, n)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aa = n
		ab = bn
		ac = 3
		goto b
	}
	goto aQ
aR:
	m.G0 = D + 32
	bo = Z
	goto i
E:
	bq = 0
	br = base.B2i32(bq <= d)
	if br != bq {
		ad = br
		goto F
	}
	aT = -1
	goto f
G:
	ae = 0
	ed = m.G1
	if ed == 2 {
		goto aS
	}
	e = d
	bs = ae
	aK = ae
	bt = ae
aT:
	em = m.G1
	if em == 2 {
		goto aU
	}
	aL = ae
aV:
	et = m.G1
	if et == 0 {
		goto aW
	}
	ag = bs
	F = bt
aX:
	ev = m.G1
	if ev == 0 {
		goto aY
	}
	aM = ag
	G = aK
aZ:
	ew = m.G1
	bw = 0
	if base.B2i32(ew == bw)|base.B2i32(aL == bw) != 0 {
		goto a0
	}
	ai = aM
a1:
	ez = m.G1
	if ez == 0 {
		goto a2
	}
	bA = ai
	bB = G
a3:
	aN = bA
	aO = bB
j:
	eC = m.G1
	if eC == 0 {
		goto a4
	}
	bC = aN
	bD = aO
a5:
	eD = m.G1
	if eD == 0 {
		goto a6
	}
a7:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aL == 1) != 0 {
		goto a8
	}
a9:
	eG = m.G1
	if eG == 0 {
		goto ba
	}
k:
	eQ = m.G1
	if eQ == 1 {
		s = h
		t = ad
		u = d
		v = c
		w = 2
		goto a
	}
	goto H
aS:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(af)))
	ej = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(af)+12))
	el = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e = ei
	bs = el
	aK = ej
	bt = ek
	goto aT
l:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bH
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = e
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = F
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	goto k
aU:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aL = es
	goto aV
aW:
	eu = m.G0
	bu = eu - 16
	m.G0 = bu
	ag = base.B2i32(e < 0)
	F = bu
	goto aX
aY:
	if ag != 0 {
		aN = ag
		aO = aK
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	bv = base.B2i32(uint32(e) <= uint32(ah))
	if uint32(e) <= uint32(ah) {
		aN = bv
		aO = ah
		goto j
	}
	aM = bv
	G = ah
	goto aZ
a0:
	bx = 0
	m.StepsLeft = b - 1
	ex = Fn9680(m, e, 3, bx)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bF = aM
		bG = G
		bH = bx
		goto l
	}
	ai = ex
	goto a1
a2:
	if ai == -1 {
		goto bb
	}
bc:
	by = G
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = 18689992
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	if by == p {
		goto be
	}
	bz = p
bf:
	*(*int32)(unsafe.Add(a, _consts[75])) = bz
	if uint32(p) < uint32(e) {
		by = p
		goto bd
	}
	bA = p
	bB = p
	goto a3
bb:
	eA = *(*int32)(unsafe.Add(a, _consts[65]))
	if eA == 8 {
		bC = ai
		bD = G
		goto a5
	}
	goto bc
be:
	bz = e
	goto bf
a4:
	m.G0 = F + 16
	goto k
a6:
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4006(m, 16953780, F)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eF = m.G1
	if eF == bE {
		bF = bC
		bG = bD
		bH = bE
		goto l
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	eS = Fn9685(m, d, y)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		s = h
		t = ad
		u = d
		v = c
		w = 3
		goto a
	}
	ak = eS
	goto J
K:
	if ak != 0 {
		I = h
		au = ak
		av = c
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bJ = base.B2i32(bI&61440 != 8192)
	if bI&61440 != 8192 {
		I = h
		au = bJ
		av = c
		goto c
	}
	bK = 0
	bL = bJ
	goto L
N:
	al = J + q
	am = j - q
	goto O
P:
	bO = 0
	eX = m.G1
	if eX == 2 {
		goto bg
	}
	aP = d
	aQ = al
	aR = am
	bP = bO
bh:
	e6 = m.G1
	if e6 == 2 {
		goto bi
	}
	bQ = bO
bj:
	fd = m.G1
	if fd == 0 {
		goto bk
	}
	aS = aQ
	ao = aR
	ap = bP
bl:
	ff = m.G1
	bR = 0
	if base.B2i32(ff == bR)|base.B2i32(bQ == bR) != 0 {
		goto bm
	}
	aq = ao
bn:
	fi = m.G1
	if fi == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ft = m.G1
	if ft == 1 {
		s = q
		t = al
		u = d
		v = am
		w = 4
		goto a
	}
	H = bV
	goto Q
bg:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 16
	e1 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(an)))
	e3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aP = e2
	aQ = e3
	aR = e4
	bP = e5
	goto bh
bp:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ap
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	bV = 0
	goto m
bi:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bQ = fc
	goto bj
bk:
	fe = m.G0
	r = fe - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aQ
	aS = r + 8
	ao = r + 4
	ap = r
	goto bl
bm:
	bS = 1
	m.StepsLeft = b - 1
	fg = Fn9706(m, aP, aS, bS, ao)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == bS {
		goto bp
	}
	aq = fg
	goto bn
bo:
	if aq != 0 {
		goto bq
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bU = fj
br:
	m.G0 = ap + 16
	bV = bU
	goto m
bq:
	if aq == 76 {
		goto bs
	}
	bT = aq
bt:
	*(*int32)(unsafe.Add(a, _consts[65])) = bT
	bU = -1
	goto br
bs:
	bT = 8
	goto bt
R:
	bW = 0
	as = base.B2i32(bW <= H)
	if as == bW {
		goto bu
	}
	at = q + H
	bX = base.B2i32(uint32(at) < uint32(j))
	if uint32(at) < uint32(j) {
		q = at
		bM = bX
		bN = as
		goto M
	}
	bY = at
	bZ = bX
	b0 = as
	goto S
bu:
	I = -1
	au = H
	av = as
	goto c
T:
	b1 = bY
	goto U
V:
	m.StepsLeft = b - 1
	fx = Fn9702(m, d)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		s = I
		t = au
		u = d
		v = av
		w = 5
		goto a
	}
	goto W
X:
	m.G0 = y + 144
	m.StepsLeft = b
	return aT
}
func Fn6855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, cK, c, bs, bt int32
	var bu, bv, x, cL, cM, cN, cO, cP, cQ, cR, d, cS, cT, bw, cU, cV int32
	var aE, bx, K, l, f, L, cW, by, e, y, cX, cY, cZ, z, N, c0 int32
	var bz, c1, c2, aF, c3, r, c4, bA, aG, aH, aI, B, c5, c6, bB, c7 int32
	var aJ, c8, bC, O, c9, da, C, db, P, dc, dd, de, df, dg, Q, dh int32
	var di, dj, dk, s, bD, bE, bF, dl, dm, dn, do, dp, dq, dr, bG, ds int32
	var dt, aK, bH, D, du, dv, aL, R, aM, aN, dw, bI, dx, dy, S, dz int32
	var bJ, dA, dB, aO, dC, dD, dE, dF, dG, dH, T, dI, dJ, dK, bK, dL int32
	var aP, dM, U, dN, dO, dP, V, p, n, o, dQ, W, dR, aQ, dS, dT int32
	var bL, bM, bN, aR, dU, X, dV, dW, dX, dY, dZ, Y, d0, d1, d2, bO int32
	var bP, bQ, d3, d4, d5, d6, d7, d8, d9, aS, ea, eb, aT, bR, ec, Z int32
	var aa, aU, ed, bS, ee, ef, q, eg, aV, eh, ei, ej, bT, ek, el, bU int32
	var bV, bW, em, en, eo, ep, eq, er, ab, es, et, eu, bX, ev, aW, ew int32
	var ac, ex, ey, E, ez, ad, eA, eB, eC, eD, eE, ae, eF, eG, eH, eI int32
	var t, bY, bZ, b0, eJ, eK, eL, eM, eN, eO, eP, b1, eQ, eR, aX, b2 int32
	var F, eS, eT, aY, af, aZ, a0, eU, b3, eV, eW, ag, eX, b4, eY, eZ int32
	var a1, e0, e1, e2, e3, e4, e5, ah, e6, e7, e8, b5, e9, a2, fa, ai int32
	var fb, fc, fd, b6, aj, fe, ak, ff, a3, fg, fh, fi, fj, fk, al, fl int32
	var fm, fn, fo, a4, am, b7, b8, fp, fq, fr, fs, ft, fu, fv, b9, fw int32
	var fx, a5, ca, a6, a7, fy, cb, cc, fz, fA, cd, fB, fC, fD, fE, fF int32
	var fG, fH, an, fI, fJ, fK, ce, fL, ao, fM, cf, cg, ap, a8, a9, ba int32
	var fN, ch, bb, aq, ar, fO, fP, G, fQ, ci, as, fR, fS, fT, fU, fV int32
	var at, fW, fX, fY, fZ, u, cj, ck, cl, f0, f1, f2, f3, f4, f5, f6 int32
	var cm, f7, f8, bc, cn, H, f9, ga, bd, au, be, bf, gb, co, gc, gd int32
	var av, ge, cp, gf, gg, bg, gh, gi, gj, gk, gl, gm, aw, gn, gp, gq int32
	var cq, gr, ax, gs, gt, gu, gv, cr, bh, bi, bj, gw, gx, ay, gy, az int32
	var gz, gA, gB, gC, gD, aA, gE, gF, gG, gH, v, cs, ct, cu, gI, gJ int32
	var gK, gL, gM, gN, gO, cv, gP, gQ, bk, cw, I, gR, gS, bl, aB, bm int32
	var bn, gT, cx, gU, gV, aC, gW, cy, gX, gY, bo, gZ, g0, g1, g2, g3 int32
	var g4, aD, g5, g6, g7, cz, g8, bp, g9, bq, ha, hb, hc, g, h, i int32
	var j, k, hd, he, hf, hg, hh, hi, A, hj, hk, hl int32
	var hm, br float64
	J = 0
	cA = m.G1
	if cA == 2 {
		goto z
	}
	c = l0
	bs = l1
	bt = l2
	bu = J
	bv = J
	x = J
A:
	cL = m.G1
	if cL == 2 {
		goto B
	}
	d = J
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	K = bs
	l = bt
	f = bu
	L = bv
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	e = K
	y = L
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	z = y
	N = x
I:
	c0 = m.G1
	bz = 0
	if base.B2i32(c0 == bz)|base.B2i32(d == bz) != 0 {
		goto J
	}
	aF = N
K:
	c3 = m.G1
	if c3 != 0 {
		goto L
	}
	r = base.B2i32(aF == 0)
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	aI = c
	B = z
O:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(d == 1) != 0 {
		goto P
	}
	aJ = aI
Q:
	c8 = m.G1
	if c8 == 0 {
		ap = aJ
		a8 = e
		a9 = B
		ba = r
		goto i
	}
	bC = aJ
	O = B
R:
	c9 = m.G1
	if c9 == 0 {
		goto S
	}
	C = bC
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 2) != 0 {
		goto U
	}
	aP = e
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	U = aP
X:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto Y
	}
Z:
	dP = m.G1
	if dP == 0 {
		goto aa
	}
	V = C
	p = U
	n = O
	o = r
g:
	dQ = m.G1
	if dQ != 0 {
		goto ab
	}
	W = base.B2i32(p != 2)
ac:
	dR = m.G1
	if dR == 0 {
		goto ad
	}
	aQ = W
ae:
	dS = m.G1
	if dS|aQ == 0 {
		goto af
	}
	aR = aQ
ag:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 4) != 0 {
		goto ah
	}
	aW = aR
ai:
	ew = m.G1
	if ew == 0 {
		ap = aW
		a8 = p
		a9 = n
		ba = o
		goto i
	}
	ac = aW
h:
	ex = m.G1
	if ex == 0 {
		goto aj
	}
	E = ac
ak:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto al
	}
	a2 = p
am:
	fa = m.G1
	if fa == 0 {
		goto an
	}
	ai = a2
ao:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 6) != 0 {
		goto ap
	}
aq:
	fd = m.G1
	if fd == 0 {
		goto ar
	}
	b6 = E
	aj = ai
as:
	fe = m.G1
	if fe != 0 {
		goto at
	}
	ak = 2
au:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 7) != 0 {
		goto av
	}
	ao = aj
aw:
	fM = m.G1
	if fM == 0 {
		goto ax
	}
	cg = ao
ay:
	ap = ak
	a8 = cg
	a9 = n
	ba = o
i:
	fN = m.G1
	if fN == 0 {
		goto az
	}
	ch = ap
	bb = a8
	aq = a9
	ar = ba
aA:
	fO = m.G1
	if fO == 0 {
		goto aB
	}
	G = ch
aC:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 8) != 0 {
		goto aD
	}
	ax = bb
aE:
	gs = m.G1
	if gs == 0 {
		goto aF
	}
aG:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 9) != 0 {
		goto aH
	}
aI:
	gv = m.G1
	if gv == 0 {
		goto aJ
	}
	cr = G
	bh = ax
	bi = aq
	bj = ar
aK:
	gw = m.G1
	if gw == 0 {
		goto aL
	}
	ay = cr
aM:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 10) != 0 {
		goto aN
	}
	bp = bh
aO:
	g9 = m.G1
	if g9 == 0 {
		goto aP
	}
	bq = bp
aQ:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
aS:
	hc = m.G1
	if hc == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = cF
	bs = cK
	bt = cG
	bu = cH
	bv = cI
	x = cJ
	goto A
a:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = k
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 24
	m.StepsLeft = b
	return 0
B:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	d = cR
	goto C
D:
	cT = m.G0
	bw = cT + -64
	m.G0 = bw
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if cU&4064 != 0 {
		goto aU
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aE = cV
aV:
	bx = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	K = aE
	l = bw
	f = bx
	L = base.B2i32(bx == 2)
	goto E
aU:
	aE = c + 16
	goto aV
F:
	if L != 0 {
		ch = c
		bb = K
		aq = L
		ar = x
		goto aA
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	e = by
	y = by & 1
	goto G
H:
	if y == 0 {
		goto aW
	}
aX:
	cZ = *(*int32)(unsafe.Add(a, _consts[76]))
	z = 0
	N = cZ
	goto I
aW:
	if e == 0 {
		V = c
		p = e
		n = y
		o = x
		goto g
	}
	if e&2 != 0 {
		V = c
		p = e
		n = y
		o = x
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if cY&31 != 10 {
		V = c
		p = e
		n = y
		o = x
		goto g
	}
	goto aX
J:
	m.StepsLeft = b - 1
	c1 = Fn6068(m, f, N)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		g = c
		h = e
		i = z
		j = N
		k = 0
		goto a
	}
	aF = c1
	goto K
L:
	r = aF
	goto M
N:
	if r != 0 {
		bC = c
		O = z
		goto R
	}
	if c == 0 {
		aG = c
		aH = z
		goto j
	}
	if c&3 != 0 {
		aG = c
		aH = z
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = bA
	aH = int32(uint32(bA) >> 31)
j:
	aI = aG
	B = aH
	goto O
P:
	m.StepsLeft = b - 1
	c6 = Fn5916(m, e, f, 3, B)
	a = m.M
	b = m.StepsLeft
	bB = 1
	c7 = m.G1
	if c7 == bB {
		g = aI
		h = e
		i = B
		j = r
		k = bB
		goto a
	}
	aJ = c6
	goto Q
S:
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	C = da
	goto T
U:
	P = 0
	dc = m.G1
	if dc == 2 {
		goto aY
	}
	s = f
	bD = P
	bE = P
	bF = P
aZ:
	dl = m.G1
	if dl == 2 {
		goto a0
	}
	bG = P
a1:
	ds = m.G1
	if ds == 0 {
		goto a2
	}
	aL = s
	R = bD
	aM = bE
	aN = bF
a3:
	dw = m.G1
	bI = 0
	if base.B2i32(dw == bI)|base.B2i32(bG == bI) != 0 {
		goto a4
	}
	S = R
a5:
	dz = m.G1
	if dz == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dL = m.G1
	if dL == 1 {
		g = C
		h = e
		i = O
		j = r
		k = 2
		goto a
	}
	aP = bK
	goto V
aY:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	di = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = dh
	bD = di
	bE = dk
	bF = dj
	goto aZ
a7:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aM
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	bK = 0
	goto k
a0:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bG = dr
	goto a1
a2:
	dt = m.G0
	aK = dt - 16
	m.G0 = aK
	if s == 0 {
		goto l
	}
	if s&3 != 0 {
		goto l
	}
	D = s + 4
b:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	dv = Fn6049(m, du)
	a = m.M
	b = m.StepsLeft
	aL = 0
	R = dv
	aM = aK + 15
	aN = aK
	goto a3
l:
	switch s {
	case 0:
		D = 18723716
		goto b
	default:
	case 2:
		goto a8
	case 6:
		goto a9
	}
	if s&1 != 0 {
		goto ba
	}
	bH = 18725212
bb:
	D = bH
	goto b
a9:
	D = 18723712
	goto b
a8:
	D = 18723708
	goto b
ba:
	bH = 18723644
	goto bb
a4:
	m.StepsLeft = b - 1
	dx = Fn8423(m, R, aM, 4637)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto a7
	}
	S = dx
	goto a5
a6:
	if S == 2 {
		aO = aL
		goto m
	}
	bJ = S + 16
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dA&32 == 0 {
		aO = bJ
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aO = dB
m:
	m.G0 = aN + 16
	bK = aO
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aP
	U = l + 48
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3986(m, C, 16813899, U)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		g = C
		h = U
		i = O
		j = r
		k = 3
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	W = V
	goto ac
ad:
	if W != 0 {
		b6 = W
		aj = p
		goto as
	}
	aQ = f & 1
	goto ae
af:
	dT = base.B2i32(f == 0)
	if f == 0 {
		ac = dT
		goto h
	}
	bL = f & 2
	if bL != 0 {
		ac = bL
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = base.B2i32(bM&31 != 10)
	if bM&31 != 10 {
		ac = bN
		goto h
	}
	aR = bN
	goto ag
ah:
	X = 0
	dV = m.G1
	if dV == 2 {
		goto bc
	}
	br = math.Float64frombits(uint64(0x7ff0000000000000))
	bO = X
	bP = X
	bQ = X
bd:
	d3 = m.G1
	if d3 == 2 {
		goto be
	}
	aS = X
bf:
	ea = m.G1
	if ea == 0 {
		goto bg
	}
	Z = bO
	aa = bP
	aU = bQ
bh:
	ed = m.G1
	bS = 0
	if base.B2i32(ed == bS)|base.B2i32(aS == bS) != 0 {
		goto bi
	}
	q = Z
bj:
	eg = m.G1
	if eg == 0 {
		goto bk
	}
	aV = aa
bl:
	eh = m.G1
	if eh == 0 {
		goto bm
	}
bn:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aS == 1) != 0 {
		goto bo
	}
c:
	el = m.G1
	if el == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ev = m.G1
	if ev == 1 {
		g = aR
		h = p
		i = n
		j = o
		k = 4
		goto a
	}
	aW = bX
	goto ai
bc:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 20
	dZ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dZ)))
	hm = *(*float64)(unsafe.Add(a, uint32(Y)))
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	br = hm
	bO = d2
	bP = d0
	bQ = d1
	goto bd
o:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bW
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*float64)(unsafe.Add(a, uint32(ab))) = br
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aU
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	bX = 0
	goto n
be:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aS = d9
	goto bf
bg:
	eb = m.G0
	aT = eb - 16
	m.G0 = aT
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bR
	ec = *(*int32)(unsafe.Add(a, _consts[44]))
	Z = bR
	aa = ec
	aU = aT
	goto bh
bi:
	m.StepsLeft = b - 1
	ee = Fn4455(m, Z, aa, 4, 20)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bU = Z
		bV = aa
		bW = 0
		goto o
	}
	q = ee
	goto bj
bk:
	*(*float64)(unsafe.Add(a, uint32(q+12))) = br
	aV = base.B2i32(q == 0)
	goto bl
bm:
	if aV != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ei&8 != 0 {
		goto c
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn8424(m, q)
	a = m.M
	b = m.StepsLeft
	bT = 1
	ek = m.G1
	if ek == bT {
		bU = q
		bV = aV
		bW = bT
		goto o
	}
	goto c
bp:
	m.G0 = aU + 16
	bX = q
	goto n
aj:
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	E = ey
	goto ak
al:
	ad = 0
	eA = m.G1
	if eA == 2 {
		goto bq
	}
	t = f
	bY = ad
	bZ = ad
	b0 = ad
br:
	eJ = m.G1
	if eJ == 2 {
		goto bs
	}
	b1 = ad
bt:
	eQ = m.G1
	if eQ == 0 {
		goto bu
	}
	aY = t
	af = bY
	aZ = bZ
	a0 = b0
bv:
	eU = m.G1
	b3 = 0
	if base.B2i32(eU == b3)|base.B2i32(b1 == b3) != 0 {
		goto bw
	}
	ag = af
bx:
	eX = m.G1
	if eX == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e9 = m.G1
	if e9 == 1 {
		g = E
		h = p
		i = n
		j = o
		k = 5
		goto a
	}
	a2 = b5
	goto am
bq:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(ae)))
	eG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	t = eF
	bY = eG
	bZ = eI
	b0 = eH
	goto br
bz:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aZ
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 16
	b5 = 0
	goto p
bs:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b1 = eP
	goto bt
bu:
	eR = m.G0
	aX = eR - 16
	m.G0 = aX
	if t == 0 {
		goto q
	}
	if t&3 != 0 {
		goto q
	}
	F = t + 4
d:
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	eT = Fn6049(m, eS)
	a = m.M
	b = m.StepsLeft
	aY = 0
	af = eT
	aZ = aX + 15
	a0 = aX
	goto bv
q:
	switch t {
	case 0:
		F = 18723716
		goto d
	default:
	case 2:
		goto bA
	case 6:
		goto bB
	}
	if t&1 != 0 {
		goto bC
	}
	b2 = 18725212
bD:
	F = b2
	goto d
bB:
	F = 18723712
	goto d
bA:
	F = 18723708
	goto d
bC:
	b2 = 18723644
	goto bD
bw:
	m.StepsLeft = b - 1
	eV = Fn8423(m, af, aZ, 4637)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bz
	}
	ag = eV
	goto bx
by:
	if ag == 2 {
		a1 = aY
		goto r
	}
	b4 = ag + 16
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if eY&32 == 0 {
		a1 = b4
		goto r
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	a1 = eZ
r:
	m.G0 = a0 + 16
	b5 = a1
	goto p
an:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a2
	ai = l + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3986(m, E, 16813899, ai)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		g = E
		h = ai
		i = n
		j = o
		k = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ak = b6
	goto au
av:
	a3 = 0
	fg = m.G1
	if fg == 2 {
		goto bE
	}
	a4 = aj
	am = 3153
	b7 = a3
	b8 = a3
bF:
	fp = m.G1
	if fp == 2 {
		goto bG
	}
	b9 = a3
bH:
	fw = m.G1
	if fw == 0 {
		goto bI
	}
	a6 = b7
	a7 = b8
bJ:
	fy = m.G1
	cb = 0
	if base.B2i32(fy == cb)|base.B2i32(b9 == cb) != 0 {
		goto bK
	}
	cd = am
bL:
	fB = m.G1
	if fB == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fL = m.G1
	if fL == 1 {
		g = ak
		h = aj
		i = n
		j = o
		k = 7
		goto a
	}
	ao = ce
	goto aw
bE:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(al)))
	fm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a4 = fl
	am = fm
	b7 = fo
	b8 = fn
	goto bF
bN:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cc
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a4
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a6
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	ce = 0
	goto s
bG:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	b9 = fv
	goto bH
bI:
	fx = m.G0
	a5 = fx - 16
	m.G0 = a5
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ca
	a6 = ca
	a7 = a5
	goto bJ
bK:
	cc = 0
	m.StepsLeft = b - 1
	fz = Fn8628(m, a6, a4, am, cc)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bN
	}
	cd = fz
	goto bL
bM:
	m.G0 = a7 + 16
	ce = cd
	goto s
ax:
	cf = base.B2i32(ao == 0)
	if ao == 0 {
		cr = ak
		bh = cf
		bi = n
		bj = o
		goto aK
	}
	cg = cf
	goto ay
az:
	m.G0 = l - -64
	m.StepsLeft = b
	return ap
aB:
	fP = *(*int32)(unsafe.Add(a, _consts[9]))
	G = fP
	goto aC
aD:
	ci = 2
	as = 0
	fR = m.G1
	if fR == ci {
		goto bO
	}
	u = ci
	cj = as
	ck = as
	cl = as
bP:
	f0 = m.G1
	if f0 == 2 {
		goto bQ
	}
	cm = as
bR:
	f7 = m.G1
	if f7 == 0 {
		goto bS
	}
	bd = u
	au = cj
	be = ck
	bf = cl
bT:
	gb = m.G1
	co = 0
	if base.B2i32(gb == co)|base.B2i32(cm == co) != 0 {
		goto bU
	}
	av = au
bV:
	ge = m.G1
	if ge == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gr = m.G1
	if gr == 1 {
		g = G
		h = bb
		i = aq
		j = ar
		k = 8
		goto a
	}
	ax = cq
	goto aE
bO:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(at)))
	fX = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	u = fW
	cj = fX
	ck = fZ
	cl = fY
	goto bP
bX:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = be
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cq = 0
	goto t
bQ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cm = f6
	goto bR
bS:
	f8 = m.G0
	bc = f8 - 16
	m.G0 = bc
	if u == 0 {
		goto u
	}
	if u&3 != 0 {
		goto u
	}
	H = u + 4
e:
	f9 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	ga = Fn6049(m, f9)
	a = m.M
	b = m.StepsLeft
	bd = 0
	au = ga
	be = bc + 15
	bf = bc
	goto bT
u:
	switch u {
	case 0:
		H = 18723716
		goto e
	default:
	case 2:
		goto bY
	case 6:
		goto bZ
	}
	if u&1 != 0 {
		goto b0
	}
	cn = 18725212
b1:
	H = cn
	goto e
bZ:
	H = 18723712
	goto e
bY:
	H = 18723708
	goto e
b0:
	cn = 18723644
	goto b1
bU:
	m.StepsLeft = b - 1
	gc = Fn8423(m, au, be, 4637)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bX
	}
	av = gc
	goto bV
bW:
	if av == 2 {
		bg = bd
		goto v
	}
	cp = av + 16
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if gf&32 == 0 {
		bg = cp
		goto v
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cp)))
	bg = gg
v:
	m.G0 = bf + 16
	cq = bg
	goto t
aF:
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3986(m, G, 16813899, l)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		g = G
		h = ax
		i = aq
		j = ar
		k = 9
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gx = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = gx
	goto aM
aN:
	az = 0
	gz = m.G1
	if gz == 2 {
		goto b2
	}
	v = f
	cs = az
	ct = az
	cu = az
b3:
	gI = m.G1
	if gI == 2 {
		goto b4
	}
	cv = az
b5:
	gP = m.G1
	if gP == 0 {
		goto b6
	}
	bl = v
	aB = cs
	bm = ct
	bn = cu
b7:
	gT = m.G1
	cx = 0
	if base.B2i32(gT == cx)|base.B2i32(cv == cx) != 0 {
		goto b8
	}
	aC = aB
b9:
	gW = m.G1
	if gW == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g8 = m.G1
	if g8 == 1 {
		g = ay
		h = bh
		i = bi
		j = bj
		k = 10
		goto a
	}
	bp = cz
	goto aO
b2:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aA)))
	gF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	v = gE
	cs = gF
	ct = gH
	cu = gG
	goto b3
cb:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bl
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bm
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	cz = 0
	goto w
b4:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	cv = gO
	goto b5
b6:
	gQ = m.G0
	bk = gQ - 16
	m.G0 = bk
	if v == 0 {
		goto x
	}
	if v&3 != 0 {
		goto x
	}
	I = v + 4
f:
	gR = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	gS = Fn6049(m, gR)
	a = m.M
	b = m.StepsLeft
	bl = 0
	aB = gS
	bm = bk + 15
	bn = bk
	goto b7
x:
	switch v {
	case 0:
		I = 18723716
		goto f
	default:
	case 2:
		goto cc
	case 6:
		goto cd
	}
	if v&1 != 0 {
		goto ce
	}
	cw = 18725212
cf:
	I = cw
	goto f
cd:
	I = 18723712
	goto f
cc:
	I = 18723708
	goto f
ce:
	cw = 18723644
	goto cf
b8:
	m.StepsLeft = b - 1
	gU = Fn8423(m, aB, bm, 4637)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto cb
	}
	aC = gU
	goto b9
ca:
	if aC == 2 {
		bo = bl
		goto y
	}
	cy = aC + 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if gX&32 == 0 {
		bo = cy
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(cy)))
	bo = gY
y:
	m.G0 = bn + 16
	cz = bo
	goto w
aP:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bp
	bq = l + 32
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3986(m, ay, 16813899, bq)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		g = ay
		h = bq
		i = bi
		j = bj
		k = 11
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, be, bf, bg, bh, bi, A, bj, bk, bl, bm, B, V, W, au, bn int32
	var bo, bp, bq, br, bs, bt, av, bu, bv, X, bw, aw, bx, by, bz, bA int32
	var bB, f, bC, bD, bE, bF, bG, bH, bI, bJ, g, d, ax, ay, az, x int32
	var C, D, bK, bL, bM, bN, bO, bP, bQ, j, bR, bS, Y, bT, aA, E int32
	var n, F, bU, aB, Z, bV, bW, bX, bY, bZ, o, b0, b1, b2, b3, b4 int32
	var b5, aa, G, H, I, aC, aD, b6, b7, b8, b9, ca, cb, cc, ab, cd int32
	var ce, ac, aE, cf, cg, ch, J, K, ad, ci, aF, aG, cj, ck, h, cl int32
	var cm, aH, L, N, ae, cn, aI, aJ, aK, co, aL, aM, aN, aO, cp, aP int32
	var cq, cr, aQ, aR, aS, aT, cs, ct, cu, cv, cw, cx, p, cy, cz, cA int32
	var aU, cB, c, cC, aV, aW, k, cD, aX, cE, aY, cF, q, cG, aZ, cH int32
	var a0, cI, cJ, cK, cL, cM, O, cN, cO, cP, cQ, P, af, ag, a1, cR int32
	var cS, cT, cU, cV, cW, cX, a2, cY, cZ, ah, c0, a3, c1, c2, a4, c3 int32
	var c4, c5, c6, c7, c8, c9, Q, da, db, dc, a5, dd, R, de, df, dg int32
	var l, dh, S, di, ai, aj, dj, dk, ak, dl, al, am, dm, dn, do, dp int32
	var dq, dr, y, ds, dt, du, dv, dw, T, an, ao, ap, aq, dx, dy, dz int32
	var dA, dB, dC, dD, ar, dE, a6, dF, dG, as, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, at, dP, dQ, dR, dS, dT, dU, dV, dW, a7, dX, dY, dZ, d0 int32
	var d1, d2, d3, a8, d4, d5, d6, d7, d8, a9, d9, ea, ba, bb, eb, ec int32
	var ed, ee, ef, eg, z, eh, ei, ej, ek, el, r, s, t, u, v, w int32
	var em, en, eo, ep, eq, er, i, es, et, eu, bc, ev, bd, ew, ex, ey int32
	var ez, eA, eB, eC, U, eD, eE, eF int32
	e = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	B = l0
	V = l1
	W = l2
	au = e
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	av = e
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	X = au
n:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(av == aw) != 0 {
		goto o
	}
	bd = B
p:
	ew = m.G1
	if ew == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bj
	V = bk
	W = bl
	au = bm
	goto j
r:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(U))) = B
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = X
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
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
	av = bt
	goto l
m:
	bv = *(*int32)(unsafe.Add(a, _consts[58]))
	X = bv
	goto n
o:
	bx = m.G1
	if bx == 2 {
		goto s
	}
	g = B
	d = X
	ax = e
	ay = e
	az = e
	x = V
	C = e
	D = W
t:
	bK = m.G1
	if bK == 2 {
		goto u
	}
	j = e
v:
	bR = m.G1
	if bR == 0 {
		goto w
	}
	E = ax
	n = ay
	F = az
x:
	bU = m.G1
	aB = 0
	if base.B2i32(bU == aB)|base.B2i32(j == aB) != 0 {
		goto y
	}
	c = E
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	k = F
B:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	q = C
D:
	cG = m.G1
	if q != 0 {
		goto E
	}
	aZ = 1
F:
	if aZ != 0 {
		goto G
	}
	al = g
	am = d
H:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(j == 5) != 0 {
		goto I
	}
J:
	el = m.G1
	if el == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ev = m.G1
	if ev == 1 {
		goto r
	}
	bd = bc
	goto p
s:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 32
	bB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = bC
	d = bJ
	ax = bF
	ay = bE
	az = bG
	x = bI
	C = bH
	D = bD
	goto t
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = w
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 32
	bc = 0
	goto c
u:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	j = bQ
	goto v
w:
	bS = m.G0
	Y = bS - 96
	m.G0 = Y
	bT = *(*int32)(unsafe.Add(a, _consts[77]))
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	E = bT
	n = Y
	F = aA
	goto x
y:
	Z = 0
	bV = m.G1
	if bV == 2 {
		goto L
	}
	aa = F
	G = E
	H = 6
	I = 424
	aC = Z
	aD = Z
M:
	b6 = m.G1
	if b6 == 2 {
		goto N
	}
	ab = Z
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	J = aa
	K = aC
	ad = aD
Q:
	ci = m.G1
	aF = 0
	if base.B2i32(ci == aF)|base.B2i32(ab == aF) != 0 {
		goto R
	}
	h = J
S:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto T
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if h&3 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L&31 != 26 {
		goto b
	}
	if L&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L & -131078
	aJ = L
	aK = aH
U:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	aL = aJ
	aM = aK
	aN = base.B2i32(co&64 == 0)
V:
	if aN != 0 {
		goto W
	}
	aO = 1
X:
	if aO != 0 {
		goto Y
	}
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = m.G1
	if cB == 1 {
		r = g
		s = d
		t = E
		u = F
		v = C
		w = 0
		goto a
	}
	c = aU
	goto z
L:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aa = b0
	G = b5
	H = b1
	I = b2
	aC = b3
	aD = b4
	goto M
e:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aT
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	aU = 0
	goto d
N:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ab = cc
	goto O
P:
	ce = m.G0
	ac = ce - 16
	m.G0 = ac
	aE = 12
	cf = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aE)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	J = ch
	K = ac
	ad = ac + aE
	goto Q
R:
	aG = 1
	m.StepsLeft = b - 1
	cj = Fn4453(m, J, G, H, aG, I, ad)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aG {
		aQ = J
		aR = H
		aS = I
		aT = 0
		goto e
	}
	h = cj
	goto S
T:
	aL = H
	aM = I
	aN = G
	goto V
b:
	N = int32(uint32(aH-12) >> 2)
	ae = 127
	cn = base.B2i32(uint32(N) < uint32(ae))
	if uint32(N) < uint32(ae) {
		goto ab
	}
	aI = ae
ac:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aI<<19 | 1610612736
	aJ = cn
	aK = N
	goto U
ab:
	aI = N
	goto ac
W:
	aO = cl
	goto X
Y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ab == 1) != 0 {
		goto ad
	}
ae:
	goto Z
ad:
	m.StepsLeft = b - 1
	Fn4454(m, h)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cq = m.G1
	if cq == aP {
		aQ = h
		aR = aL
		aS = aM
		aT = aP
		goto e
	}
	goto ae
aa:
	m.G0 = K + 16
	aU = h
	goto d
A:
	aV = c + 12
	aW = 0
	base.MemoryFill(m, aV, aW, int32(408))
	base.MemoryFill(m, n, aW, int32(90))
	k = aV
	goto B
C:
	aX = 0
	m.StepsLeft = b - 1
	cE = Fn6965(m, c, g, x, d, D, n, aX, aX)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cF = m.G1
	if cF == aY {
		r = g
		s = d
		t = c
		u = k
		v = C
		w = aY
		goto a
	}
	q = cE
	goto D
E:
	aZ = cG
	goto F
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto af
	}
	R = g
ag:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(j == 3) != 0 {
		goto ah
	}
	l = d
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	S = R
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
	aj = S
am:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(j == 4) != 0 {
		goto an
	}
ao:
	ak = aj
f:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	al = ak
	am = l
	goto H
af:
	a0 = 0
	cI = m.G1
	if cI == 2 {
		goto aq
	}
	P = g
	af = x
	ag = d
	a1 = a0
ar:
	cR = m.G1
	if cR == 2 {
		goto as
	}
	a2 = a0
at:
	cY = m.G1
	if cY == 0 {
		goto au
	}
	ah = a1
av:
	c0 = m.G1
	a3 = 0
	if base.B2i32(c0 == a3)|base.B2i32(a2 == a3) != 0 {
		goto aw
	}
	a4 = P
ax:
	c3 = m.G1
	if c3 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		r = g
		s = d
		t = c
		u = k
		v = q
		w = 2
		goto a
	}
	R = a5
	goto ag
aq:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cN
	af = cO
	ag = cP
	a1 = cQ
	goto ar
az:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ah
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	a5 = 0
	goto g
as:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a2 = cX
	goto at
au:
	cZ = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = cZ
	goto av
aw:
	m.StepsLeft = b - 1
	c1 = Fn7520(m, ah, P, af, ag)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto az
	}
	a4 = c1
	goto ax
ay:
	a5 = a4
	goto g
ah:
	m.StepsLeft = b - 1
	df = Fn7519(m, R)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		r = R
		s = d
		t = c
		u = k
		v = q
		w = 3
		goto a
	}
	l = df
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	S = base.B2i32(l == 0)
	goto ak
al:
	if S != 0 {
		ak = S
		goto f
	}
	ai = l & 3
	if ai != 0 {
		ak = ai
		goto f
	}
	aj = ai
	goto am
an:
	m.StepsLeft = b - 1
	Fn4460(m, c, l)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		r = aj
		s = l
		t = c
		u = k
		v = q
		w = 4
		goto a
	}
	goto ao
ap:
	m.G0 = n + 96
	bc = c
	goto c
I:
	dn = m.G1
	if dn == 2 {
		goto aA
	}
	T = al
	an = n
	ao = x
	ap = am
	aq = D
aB:
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	ar = e
aD:
	dE = m.G1
	a6 = 0
	if base.B2i32(dE == a6)|base.B2i32(ar == a6) != 0 {
		goto aE
	}
	as = T
aF:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(ar == 1) != 0 {
		goto aG
	}
aH:
	ea = m.G1
	if ea == 0 {
		goto aI
	}
aJ:
	ek = m.G1
	if ek == 1 {
		r = al
		s = am
		t = c
		u = k
		v = q
		w = 5
		goto a
	}
	goto J
aA:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	dt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	du = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	T = ds
	an = dw
	ao = dt
	ap = du
	aq = dv
	goto aB
h:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bb
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = an
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	goto aJ
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ar = dD
	goto aD
aE:
	m.StepsLeft = b - 1
	dF = Fn6959(m, T, ao, ap, aq, an)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ba = T
		bb = 0
		goto h
	}
	as = dF
	goto aF
aG:
	dI = m.G1
	if dI == 2 {
		goto aK
	}
	at = as
aL:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aM
	}
	a7 = 0
aN:
	if base.B2i32(dP == 0)|base.B2i32(a7 == 0) != 0 {
		goto aO
	}
aP:
	dY = m.G1
	if dY == 0 {
		goto aQ
	}
aR:
	a9 = 1
	d9 = m.G1
	if d9 == a9 {
		ba = as
		bb = a9
		goto h
	}
	goto aH
aK:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	at = dO
	goto aL
aS:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + a8
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = at
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + a8
	goto aR
aM:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a7 = dW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4127(m, at, 6, 10)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return bd
}
func Fn7061(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ch, ci, cj, ck, cl, r, cm, cn, co, cp, cq, cr, cs, ct, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, cu, cv, cw, cx, cy, cz, cA, a8, cB int32
	var a9, ba, bb, bc, i, b, bd, be, bf, f, j, s, d, cC, cD, t int32
	var u, g, cE, D, bg, am, cF, cG, z, cH, bh, cI, cJ, E, cK, an int32
	var ao, cL, bi, bj, bk, F, bl, ap, cM, cN, A, cO, cP, bm, cQ, G int32
	var cR, aq, ar, cS, e, bn, bo, cT, K, L, cU, cV, cW, bp, bq, X int32
	var br, cX, bs, bt, bu, as, bv, cY, Y, Z, H, B, C, cZ, bw, c0 int32
	var c1, c2, c3, c4, N, c5, c6, c7, c8, c9, at, au, av, O, bx, da int32
	var db, dc, dd, de, df, dg, by, dh, di, aw, dj, P, v, dk, ax, ay int32
	var dl, bz, dm, dn, bA, do, aa, bB, bC, dp, bD, Q, dq, dr, ds, dt int32
	var du, dv, dw, R, dx, dy, dz, bE, dA, I, dB, bF, dC, dD, dE, bG int32
	var bH, bI, bJ, J, bK, bL, S, T, U, dF, V, dG, bM, bN, ab, az int32
	var aA, aB, aC, aD, dH, bO, dI, bP, bQ, bR, w, ac, aE, W, aF, ad int32
	var dJ, aG, ae, aH, bS, bT, bU, dK, dL, aI, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, af, ag, ah, ai, aj, ak, al, dM, b7, k int32
	var l, n, h, o, p, q, dN, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var dO, b8, b9, ca, aS, cb, cc, cd, ce, cf, cg, dP, dQ, aT, aU, aV int32
	var aW, aX, aY, aZ, dR, dS, dT, dU, dV, dW, x, dX, dY, dZ int32
	y = 0
	ch = m.G1
	if ch == 2 {
		goto j
	}
	a0 = l0
	a1 = l1
	a2 = y
	a3 = y
	a4 = y
	a5 = y
	a6 = y
	a7 = y
k:
	cu = m.G1
	if cu == 2 {
		goto l
	}
	a8 = y
m:
	cB = m.G1
	if cB == 0 {
		goto n
	}
	bb = a2
	bc = a6
o:
	i = a0
	b = a1
	bd = bb
	be = a3
	bf = a4
	f = a5
	j = bc
	s = a8
	d = a7
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = m.G1
	if cC == 0 {
		goto q
	}
	t = bd
	u = be
	g = bf
r:
	cE = m.G1
	if cE == 0 {
		goto s
	}
t:
	D = i
	bg = t
	am = u
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = m.G1
	if cF == 0 {
		goto v
	}
	z = bg
w:
	cH = m.G1
	bh = 0
	if base.B2i32(cH == bh)|base.B2i32(s == bh) != 0 {
		goto x
	}
	E = am
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	ao = D
A:
	cL = m.G1
	if cL == 0 {
		af = ao
		ag = b
		ah = z
		ai = E
		aj = g
		ak = f
		al = d
		goto c
	}
	bi = ao
	bj = z
	bk = E
B:
	F = bi
	bl = bj
	ap = bk
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cM = m.G1
	if cM == 0 {
		goto D
	}
	A = bl
E:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	G = ap
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	ar = F
I:
	cS = m.G1
	if cS == 0 {
		af = ar
		ag = b
		ah = A
		ai = G
		aj = g
		ak = f
		al = d
		goto c
	}
	e = ar
	bn = A
	bo = G
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
	Y = bn
	Z = bo
	H = g
	B = f
	C = d
L:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(s == 2) != 0 {
		goto M
	}
	I = Y
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	J = e
	bK = I
	bL = Z
	S = H
	T = B
	U = C
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	ab = J
	az = bK
	aA = bL
	aB = S
	aC = T
	aD = U
e:
	dH = m.G1
	if dH == 0 {
		goto R
	}
	bQ = az
	bR = aA
S:
	w = ab
	ac = bQ
	aE = bR
	W = aB
	aF = aC
	ad = aD
f:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
	b1 = w
	b2 = b
	b3 = ac
	b4 = aE
	b5 = W
	b6 = aF
U:
	af = b1
	ag = b2
	ah = b3
	ai = b4
	aj = b5
	ak = b6
	al = ad
c:
	dM = m.G1
	if dM != 0 {
		goto V
	}
	b7 = 0
W:
	k = af
	l = ag
	n = ah
	h = b7
	o = aj
	p = ak
	q = al
a:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	aJ = k
	aK = l
	aL = n
	aM = h
	aN = o
	aO = p
	aP = j
	aQ = s
	aR = q
g:
	dO = m.G1
	if dO != 0 {
		goto Y
	}
	b8 = 8
Z:
	b9 = aJ
	ca = aK
	aS = b8
	cb = aM
	cc = aN
	cd = aO
	ce = aP
	cf = aQ
	cg = aR
aa:
	dP = m.G1
	if dP == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 32
	cl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = cm
	a1 = ct
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	a6 = cr
	a7 = cs
	goto k
d:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aZ
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aY
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 32
	m.StepsLeft = c
	return 0
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	a8 = cA
	goto m
n:
	a9 = m.G0
	ba = a9 - 16
	m.G0 = ba
	bb = a9
	bc = ba
	goto o
q:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	t = 24
	u = 0
	g = cD - 5
	goto r
s:
	switch g {
	case 0:
		aJ = i
		aK = b
		aL = t
		aM = u
		aN = g
		aO = f
		aP = j
		aQ = s
		aR = d
		goto g
	case 1:
		b9 = i
		ca = b
		aS = t
		cb = u
		cc = g
		cd = f
		ce = j
		cf = s
		cg = d
		goto aa
	case 2:
		J = i
		bK = t
		bL = u
		S = g
		T = f
		U = d
		goto P
	case 3:
	case 4:
		bi = i
		bj = t
		bk = u
		goto B
	case 5:
		e = i
		bn = t
		bo = u
		goto J
	default:
		k = i
		l = b
		n = t
		h = u
		o = g
		p = f
		q = d
		goto a
	}
	goto t
v:
	cG = *(*int32)(unsafe.Add(a, uint32(D+4)))
	z = cG
	goto w
x:
	m.StepsLeft = c - 1
	cI = Fn7061(m, z, b)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aT = D
		aU = z
		aV = am
		aW = g
		aX = f
		aY = d
		aZ = 0
		goto d
	}
	E = cI
	goto y
z:
	if E != 0 {
		k = D
		l = b
		n = z
		h = E
		o = g
		p = f
		q = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if an != 0 {
		D = an
		bg = z
		am = E
		goto u
	}
	ao = an
	goto A
D:
	cN = *(*int32)(unsafe.Add(a, uint32(F+4)))
	A = cN
	goto E
F:
	m.StepsLeft = c - 1
	cP = Fn7061(m, A, b)
	a = m.M
	c = m.StepsLeft
	bm = 1
	cQ = m.G1
	if cQ == bm {
		aT = F
		aU = A
		aV = ap
		aW = g
		aX = f
		aY = d
		aZ = bm
		goto d
	}
	G = cP
	goto G
H:
	if G != 0 {
		k = F
		l = b
		n = A
		h = G
		o = g
		p = f
		q = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if aq != 0 {
		F = aq
		bl = A
		ap = G
		goto C
	}
	ar = aq
	goto I
K:
	K = *(*int32)(unsafe.Add(a, uint32(b+104)))
	L = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if L != 0 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bv = base.B2i32(bu != as)
	if bv == 0 {
		goto ad
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Y = bu
	Z = as
	H = K
	B = cY
	C = j + 12
	goto L
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	if cU <= 0 {
		X = f
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+8))))
	if cW&128 == 0 {
		X = f
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bq = base.B2i32(bp&1 == 0)
	if bp&1 == 0 {
		k = e
		l = b
		n = L
		h = -209
		o = K
		p = bq
		q = d
		goto a
	}
	X = bq
h:
	br = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cX = base.B2i32(L <= br)
	if L <= br {
		w = e
		ac = L
		aE = cX
		W = K
		aF = X
		ad = d
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bt
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bs
	k = bt
	l = b
	n = bs
	h = -218
	o = K
	p = X
	q = d
	goto a
ad:
	w = e
	ac = 0
	aE = as
	W = K
	aF = bv
	ad = d
	goto f
M:
	bw = 0
	c0 = m.G1
	if c0 == 2 {
		goto ae
	}
	at = B
	au = Y
	av = Z
	O = C
	bx = bw
af:
	da = m.G1
	if da == 2 {
		goto ag
	}
	by = bw
ah:
	dh = m.G1
	if dh == 0 {
		goto ai
	}
	P = at
	v = bx
aj:
	dk = m.G1
	if dk == 0 {
		goto ak
	}
	ax = au
	ay = av
al:
	dl = m.G1
	bz = 0
	if base.B2i32(dl == bz)|base.B2i32(by == bz) != 0 {
		goto am
	}
	bA = P
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
	bD = bA
ap:
	Q = bD
b:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		aT = e
		aU = Y
		aV = Z
		aW = H
		aX = B
		aY = C
		aZ = 2
		goto d
	}
	I = bE
	goto N
ae:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	at = c5
	au = c6
	av = c7
	O = c8
	bx = c9
	goto af
ar:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = v
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 20
	bE = 0
	goto i
ag:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	by = dg
	goto ah
ai:
	di = m.G0
	aw = di - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(at+68)))
	P = dj
	v = aw
	goto aj
ak:
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = au
		ax = v + 8
		ay = v + 4
		goto al
	}
	Q = -217
	goto b
am:
	m.StepsLeft = c - 1
	dm = Fn7457(m, P, ax, ay)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto ar
	}
	bA = dm
	goto an
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aa == 0 {
		goto as
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	switch bB {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dp
	bD = bB
	goto ap
as:
	Q = -217
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 16
	Q = 1
	goto b
at:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	Q = bC
	goto b
aq:
	m.G0 = v + 16
	bE = Q
	goto i
O:
	bF = base.B2i32(0 < I)
	if 0 < I {
		goto av
	}
	bH = -217
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bI
	k = bJ
	l = b
	n = bI
	h = bH
	o = H
	p = B
	q = C
	goto a
av:
	dC = base.B2i32(I == 1)
	if I == 1 {
		ab = e
		az = dC
		aA = bF
		aB = H
		aC = B
		aD = C
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+9))))
	bG = dE & 4
	if bG != 0 {
		ab = e
		az = bG
		aA = bF
		aB = H
		aC = B
		aD = C
		goto e
	}
	bH = -220
	goto aw
Q:
	V = *(*int32)(unsafe.Add(a, uint32(J+4)))
	dG = base.B2i32(base.I32_popcnt(V) != 1)
	if base.I32_popcnt(V) != 1 {
		af = J
		ag = b
		ah = V
		ai = dG
		aj = S
		ak = T
		al = U
		goto c
	}
	bM = 0
	bN = base.B2i32(uint32(base.I32_ctz(V)-10) < 4)
	if uint32(base.I32_ctz(V)-10) < 4 {
		aJ = J
		aK = b
		aL = bN
		aM = bM
		aN = S
		aO = T
		aP = j
		aQ = s
		aR = U
		goto g
	}
	k = J
	l = b
	n = bN
	h = bM
	o = S
	p = T
	q = U
	goto a
R:
	bO = ab + 8
	dI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	bQ = bP
	bR = bO
	goto S
T:
	aG = b + 72
	if W != 0 {
		goto ax
	}
	ae = aG
ay:
	aH = *(*int32)(unsafe.Add(a, uint32(ae+ac<<2)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = aH
	if aH == 0 {
		goto az
	}
	bU = aH + 4
	dK = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dK | 256
	dL = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(w+24))) = dL
	aI = b + 20
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	bW = 1
	bX = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bY = bW << (uint(bX) % 32)
	if 32 <= bX {
		goto aA
	}
	bZ = bY
aB:
	b0 = bV | bZ
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0
	b1 = b0
	b2 = bV
	b3 = aI
	b4 = bY
	b5 = ae
	b6 = aG
	goto U
ax:
	ae = W
	goto ay
az:
	bS = *(*int32)(unsafe.Add(a, uint32(w+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bT
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bS
	k = bT
	l = b
	n = bS
	h = -217
	o = ae
	p = aG
	q = ad
	goto a
aA:
	bZ = bW
	goto aB
V:
	b7 = ai
	goto W
X:
	m.G0 = j + 16
	m.StepsLeft = c
	return h
Y:
	b8 = aL
	goto Z
ab:
	dQ = *(*int32)(unsafe.Add(a, uint32(b9+aS)))
	i = dQ
	b = ca
	bd = aS
	be = cb
	bf = cc
	f = cd
	j = ce
	s = cf
	d = cg
	goto p
}
func Fn7348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bT, bU, bV, bW, bX, v, bY, bZ, b0, b1, b2, c, d, aY, K int32
	var l, b3, b4, b5, b6, b7, b8, b9, e, ca, o, cb, L, N, p, cc int32
	var aZ, ak, cd, a0, ce, cf, cg, O, ch, ci, a1, cj, al, ck, w, cl int32
	var cm, a2, a3, P, am, q, cn, Q, an, ao, co, cp, cq, a4, cr, a5 int32
	var a6, cs, a7, R, x, ct, cu, cv, a8, ap, r, cw, cx, S, cy, aq int32
	var cz, cA, cB, cC, cD, T, cE, cF, cG, cH, ar, U, a9, ba, cI, cJ int32
	var cK, cL, cM, cN, cO, bb, cP, cQ, as, bc, at, au, cR, bd, be, cS int32
	var cT, bf, cU, cV, cW, cX, cY, cZ, c0, V, c1, c2, c3, bg, c4, av int32
	var c5, y, c6, c7, W, c8, aw, c9, da, db, dc, dd, X, de, df, dg int32
	var dh, ax, Y, bh, bi, di, dj, dk, dl, dm, dn, do, bj, dp, dq, ay int32
	var bk, az, aA, dr, bl, bm, ds, dt, bn, du, dv, dw, dx, dy, dz, dA int32
	var Z, dB, dC, dD, bo, dE, aa, dF, bp, bq, aB, ab, dG, ac, dH, dI int32
	var dJ, dK, dL, s, dM, dN, dO, dP, dQ, dR, aC, ad, aD, z, aE, br int32
	var dS, dT, dU, dV, dW, dX, dY, aF, dZ, d0, n, aG, ae, aH, A, d1 int32
	var bs, aI, d2, bt, bu, d3, d4, aJ, d5, bv, aK, aL, d6, d7, bw, d8 int32
	var bx, d9, by, bz, bA, bB, ea, eb, ec, ed, ee, ef, t, eg, eh, ei int32
	var bC, ej, bD, bE, bF, af, ag, ek, bG, B, u, el, bH, bI, aM, C int32
	var D, em, ah, aN, aO, en, eo, ep, bJ, eq, bK, er, bL, ai, es, et int32
	var bM, bN, bO, eu, E, F, G, H, ev, ew, ex, aP, aQ, aR, aS, ey int32
	var ez, eA, aT, aU, aV, aW, eB, eC, aj, eD, eE, eF, aX, bP, bQ, bR int32
	var bS, eG, eH, eI, f, g, h, i, j, k, eJ, eK, eL, eM, eN, eO int32
	var I, eP, eQ, eR int32
	J = 0
	bT = m.G1
	if bT == 2 {
		goto g
	}
	c = l0
	d = l1
	aY = J
	K = J
	l = J
h:
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	e = J
j:
	ca = m.G1
	if ca != 0 {
		goto k
	}
	o = base.B2i32(c == 0)
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	N = o
	p = K
n:
	cc = m.G1
	if N != 0 {
		goto o
	}
	aZ = 1
p:
	ak = 0
	cd = m.G1
	if base.B2i32(cd == ak)|base.B2i32(e == ak) != 0 {
		goto q
	}
	a0 = ak
r:
	if a0 != 0 {
		goto s
	}
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	O = N
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	al = O
x:
	ck = m.G1
	if ck != 0 {
		goto y
	}
	w = base.B2i32(al == 0)
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	P = w
	am = p
	q = l
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	ao = am
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	a4 = ao
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	R = P
	x = a4
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	cv = m.G1
	if cv == 0 {
		bE = d
		bF = R
		af = x
		ag = q
		goto M
	}
	a8 = R
	ap = x
	r = q
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	S = a8
P:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	av = S
R:
	c5 = m.G1
	if c5 != 0 {
		goto S
	}
	y = base.B2i32(av == 0)
T:
	c6 = m.G1
	if c6 == 0 {
		goto U
	}
	W = ap
V:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	aa = y
X:
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	bq = aa
Z:
	aB = bq
	ab = W
aa:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	bD = d
ac:
	bE = bD
	bF = aB
	af = ab
	ag = r
M:
	ek = m.G1
	if ek == 0 {
		goto ad
	}
	B = bE
	u = bF
ae:
	el = m.G1
	if el == 0 {
		goto af
	}
	aM = B
	C = af
	D = ag
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	aO = aM
ai:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	ep = m.G1
	if ep == 0 {
		goto al
	}
	bJ = aO
am:
	eq = m.G1
	if eq == 0 {
		goto an
	}
	ai = bJ
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
aq:
	bM = ai
	bN = C
	bO = D
ar:
	eu = m.G1
	if eu == 0 {
		goto as
	}
	E = bM
	F = u
	G = bN
	H = bO
b:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
au:
	ex = m.G1
	if ex == 0 {
		goto av
	}
	aP = E
	aQ = F
	aR = G
	aS = H
aw:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	eA = m.G1
	if eA == 0 {
		goto az
	}
	aT = aP
	aU = aQ
	aV = aR
	aW = aS
aA:
	eB = m.G1
	if eB == 0 {
		goto aB
	}
	aj = c
aC:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 11) != 0 {
		goto aD
	}
aE:
	eF = m.G1
	if eF == 0 {
		goto aF
	}
	aX = aj
	bP = aT
	bQ = aU
	bR = aV
	bS = aW
aG:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 12) != 0 {
		goto aH
	}
aI:
	eI = m.G1
	if eI == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bY
	d = b2
	aY = bZ
	K = b0
	l = b1
	goto h
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = k
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	m.StepsLeft = b
	return 0
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto j
k:
	o = aY
	goto l
m:
	if o != 0 {
		E = d
		F = o
		G = K
		H = l
		goto b
	}
	if c&3 != 0 {
		E = d
		F = o
		G = K
		H = l
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&2048 != 0 {
		E = d
		F = o
		G = L
		H = l
		goto b
	}
	N = base.B2i32(L&16415 != 16389)
	p = L
	goto n
o:
	aZ = cc
	goto p
q:
	a0 = aZ
	goto r
s:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = c
		g = d
		h = N
		i = p
		j = l
		k = 0
		goto a
	}
	goto t
u:
	cg = *(*int32)(unsafe.Add(a, _consts[78]))
	O = cg
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn6068(m, d, O)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cj = m.G1
	if cj == a1 {
		f = c
		g = d
		h = O
		i = p
		j = l
		k = a1
		goto a
	}
	al = ci
	goto x
y:
	w = al
	goto z
A:
	if w != 0 {
		a8 = w
		ap = p
		r = l
		goto N
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm&31 != 12 {
		aP = d
		aQ = w
		aR = p
		aS = l
		goto aw
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a3 = a2 & -2
	P = a3
	am = a3
	q = a2
	goto B
C:
	Q = am
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 18079884 {
		a4 = Q
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto aK
	}
	ao = an
	goto D
E:
	m.StepsLeft = b - 1
	Fn4012(m, P, 18079884)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = c
		g = d
		h = P
		i = ao
		j = q
		k = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a5 = c + 20
	a6 = q & 1
	if a6 != 0 {
		goto aL
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = cs
aM:
	R = a6
	x = a7
	goto J
aL:
	a7 = a5
	goto aM
K:
	m.StepsLeft = b - 1
	Fn7297(m, d, 4115, x)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		f = c
		g = d
		h = R
		i = x
		j = q
		k = 3
		goto a
	}
	goto L
O:
	cx = *(*int32)(unsafe.Add(a, _consts[79]))
	S = cx
	goto P
Q:
	aq = 0
	cz = m.G1
	if cz == 2 {
		goto aN
	}
	ar = d
	U = S
	a9 = aq
	ba = aq
aO:
	cI = m.G1
	if cI == 2 {
		goto aP
	}
	bb = aq
aQ:
	cP = m.G1
	if cP == 0 {
		goto aR
	}
	at = a9
	au = ba
aS:
	cR = m.G1
	bd = 0
	if base.B2i32(cR == bd)|base.B2i32(bb == bd) != 0 {
		goto aT
	}
	bf = U
aU:
	cU = m.G1
	if cU == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		f = c
		g = d
		h = S
		i = ap
		j = r
		k = 4
		goto a
	}
	av = bg
	goto R
aN:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ar = cE
	U = cF
	a9 = cH
	ba = cG
	goto aO
aW:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = be
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	bg = 0
	goto c
aP:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	bb = cO
	goto aQ
aR:
	cQ = m.G0
	as = cQ - 16
	m.G0 = as
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bc
	at = bc
	au = as
	goto aS
aT:
	be = 0
	m.StepsLeft = b - 1
	cS = Fn8628(m, at, ar, U, be)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aW
	}
	bf = cS
	goto aU
aV:
	m.G0 = au + 16
	bg = bf
	goto c
S:
	y = av
	goto T
U:
	if y != 0 {
		W = 3169
		goto V
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[79]))
	aB = y
	ab = c7
	goto aa
W:
	aw = 0
	c9 = m.G1
	if c9 == 2 {
		goto aX
	}
	ax = d
	Y = 3169
	bh = aw
	bi = aw
aY:
	di = m.G1
	if di == 2 {
		goto aZ
	}
	bj = aw
a0:
	dp = m.G1
	if dp == 0 {
		goto a1
	}
	az = bh
	aA = bi
a2:
	dr = m.G1
	bl = 0
	if base.B2i32(dr == bl)|base.B2i32(bj == bl) != 0 {
		goto a3
	}
	bn = Y
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		f = c
		g = d
		h = y
		i = W
		j = r
		k = 5
		goto a
	}
	aa = bo
	goto X
aX:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	df = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ax = de
	Y = df
	bh = dh
	bi = dg
	goto aY
a6:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bm
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bo = 0
	goto d
aZ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bj = do
	goto a0
a1:
	dq = m.G0
	ay = dq - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bk
	az = bk
	aA = ay
	goto a2
a3:
	bm = 0
	m.StepsLeft = b - 1
	ds = Fn8628(m, az, ax, Y, bm)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a6
	}
	bn = ds
	goto a4
a5:
	m.G0 = aA + 16
	bo = bn
	goto d
Y:
	bp = base.B2i32(aa == 0)
	if aa == 0 {
		aT = d
		aU = bp
		aV = W
		aW = r
		goto aA
	}
	bq = bp
	goto Z
ab:
	ac = 0
	dH = m.G1
	if dH == 2 {
		goto a7
	}
	aC = d
	ad = ab
	aD = ac
	z = 4116
	aE = c
	br = ac
a8:
	dS = m.G1
	if dS == 2 {
		goto a9
	}
	aF = ac
ba:
	dZ = m.G1
	if dZ == 0 {
		goto bb
	}
	ae = aC
	aH = aD
	A = br
bc:
	d1 = m.G1
	if ae != 0 {
		goto bd
	}
	bs = 1
be:
	aI = 0
	d2 = m.G1
	if base.B2i32(d2 == aI)|base.B2i32(aF == aI) != 0 {
		goto bf
	}
	bt = aI
bg:
	if bt != 0 {
		goto bh
	}
	aJ = aH
bi:
	d5 = m.G1
	if d5 == 0 {
		goto bj
	}
	aK = ae
	aL = ad
bk:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aF == 1) != 0 {
		goto bl
	}
	bx = z
bm:
	d9 = m.G1
	if d9 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ej = m.G1
	if ej == 1 {
		f = c
		g = d
		h = aB
		i = ab
		j = r
		k = 6
		goto a
	}
	bD = bC
	goto ac
a7:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 24
	dL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	dN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aC = dM
	ad = dN
	aD = dO
	z = dP
	aE = dQ
	br = dR
	goto a8
f:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = A
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	bC = 0
	goto e
a9:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aF = dY
	goto ba
bb:
	d0 = m.G0
	n = d0 - 32
	m.G0 = n
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aC
	ae = base.B2i32(z == aG)
	aH = aG
	A = n
	goto bc
bd:
	bs = d1
	goto be
bf:
	bt = bs
	goto bg
bh:
	bu = 0
	m.StepsLeft = b - 1
	d3 = Fn6406(m, z, aE, bu, -1)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		by = ae
		bz = ad
		bA = aH
		bB = bu
		goto f
	}
	aJ = d3
	goto bi
bj:
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bv
	aK = A + 8
	aL = bv
	goto bk
bl:
	m.StepsLeft = b - 1
	d7 = Fn8777(m, 4736, aK, aJ, aL)
	a = m.M
	b = m.StepsLeft
	bw = 1
	d8 = m.G1
	if d8 == bw {
		by = aK
		bz = aL
		bA = aJ
		bB = bw
		goto f
	}
	bx = d7
	goto bm
bn:
	m.G0 = A + 32
	bC = bx
	goto e
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bG
	u = base.B2i32(33554431 < uint32(bG))
	goto ae
af:
	if u != 0 {
		bM = B
		bN = af
		bO = ag
		goto ar
	}
	if B&31 != 12 {
		aX = c
		bP = B
		bQ = u
		bR = af
		bS = ag
		goto aG
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bI = bH & -2
	aM = bI
	C = bH
	D = bI
	goto ag
ah:
	ah = aM
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 18079884 {
		bJ = ah
		goto am
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aN != 0 {
		ah = aN
		goto bo
	}
	aO = aN
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4012(m, D, 18079884)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = c
		g = aO
		h = u
		i = C
		j = D
		k = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bK = c + 20
	if C&1 != 0 {
		goto bp
	}
	er = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = er
bq:
	ai = bL
	goto ao
bp:
	bL = bK
	goto bq
ap:
	m.StepsLeft = b - 1
	Fn7500(m, ai)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = c
		g = ai
		h = u
		i = C
		j = D
		k = 8
		goto a
	}
	goto aq
as:
	m.StepsLeft = b
	return c
at:
	m.StepsLeft = b - 1
	Fn4096(m, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = c
		g = E
		h = F
		i = G
		j = H
		k = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		f = c
		g = aP
		h = aQ
		i = aR
		j = aS
		k = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	eC = *(*int32)(unsafe.Add(a, _consts[15]))
	aj = eC
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3986(m, aj, 16881021, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		f = aj
		g = aT
		h = aU
		i = aV
		j = aW
		k = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn4013(m, aX, 16796388)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = aX
		g = bP
		h = bQ
		i = bR
		j = bS
		k = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bj, bk, bl, bm, bn, r, bo, bp, bq, br, bs, bt, bu, c, s int32
	var az, aA, o, aB, p, bv, bw, bx, by, bz, bA, bB, f, bC, bD, X int32
	var aC, g, I, C, bE, J, bF, aD, aE, aF, Y, Z, bG, aG, bH, y int32
	var z, bI, bJ, bK, bL, bM, bN, bO, bP, D, bQ, bR, bS, bT, bU, bV int32
	var bW, aH, bX, bY, bZ, aa, b0, aI, aJ, b1, b2, b3, b4, b5, b6, b7 int32
	var aK, b8, b9, ca, cb, cc, aL, cd, ce, aM, cf, cg, ch, ci, cj, ck int32
	var cl, t, cm, cn, co, cp, cq, cr, cs, ab, ct, ac, cu, cv, aN, aO int32
	var aP, ad, cw, aQ, cx, cy, cz, aR, cA, cB, aS, cC, cD, cE, cF, cG int32
	var aT, cH, cI, cJ, cK, cL, cM, aU, K, cN, ae, cO, aV, u, L, cP int32
	var aW, aX, aY, af, ag, cQ, cR, cS, ah, cT, d, ai, cU, cV, cW, aZ int32
	var a0, N, O, cX, cY, cZ, a1, aj, c0, c1, a2, a3, c2, ak, e, P int32
	var al, A, c3, c4, Q, B, c5, c6, c7, c8, c9, da, am, db, dc, E int32
	var a4, v, dd, a5, F, G, de, df, a6, an, ao, R, S, T, dg, dh int32
	var di, a7, dj, dk, a8, ap, a9, aq, ar, as, at, dl, dm, dn, ba, U int32
	var au, av, aw, do, bb, dp, dq, dr, ds, dt, bc, du, dv, q, V, dw int32
	var dx, dy, dz, dA, dB, dC, H, dD, ax, dE, dF, bd, be, bf, ay, dG int32
	var bg, dH, dI, dJ, bh, dK, dL, dM, dN, dO, dP, dQ, W, dR, dS, dT int32
	var dU, dV, dW, bi, dX, dY, dZ, d0, d1, d2, d3, d4, h, i, j, k int32
	var l, n, d5, d6, d7, d8, d9, ea, w, eb, ec, ed int32
	_ = dJ
	x = 0
	bj = m.G1
	if bj == 2 {
		goto p
	}
	c = l0
	s = l1
	az = x
	aA = x
	o = x
	aB = x
	p = x
q:
	bv = m.G1
	if bv == 2 {
		goto r
	}
	f = x
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	g = az
	I = aA
	C = aB
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	J = I
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	Y = g
	Z = J
y:
	bG = m.G1
	aG = 0
	if base.B2i32(bG == aG)|base.B2i32(f == aG) != 0 {
		goto z
	}
A:
	y = Y
	z = Z
d:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
C:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	aU = y
	K = z
F:
	cN = m.G1
	if cN != 0 {
		goto G
	}
	ae = base.B2i32(c == s)
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	u = ae
	L = aU
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	ag = L
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	ah = u
N:
	cT = m.G1
	if cT == 0 {
		goto O
	}
P:
	d = ah
	ai = ag
Q:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
S:
	cW = m.G1
	if cW == 0 {
		goto T
	}
	N = ai
	O = K
U:
	cX = m.G1
	if cX == 0 {
		goto V
	}
	e = N
	P = O
	al = o
	A = p
W:
	c3 = m.G1
	if c3 == 0 {
		goto X
	}
	Q = P
	B = al
Y:
	c5 = m.G1
	if c5 == 0 {
		goto Z
	}
aa:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
e:
	c8 = m.G1
	if c8 == 0 {
		goto ac
	}
	a5 = Q
ad:
	F = a5
	G = B
i:
	de = m.G1
	if de == 0 {
		goto ae
	}
	ao = e
	R = F
	S = G
	T = A
af:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	a7 = ao
ah:
	dj = m.G1
	if dj == 0 {
		goto ai
	}
	a9 = a7
aj:
	aq = a9
	ar = R
	as = S
	at = T
ak:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	ba = aq
am:
	U = ba
	au = ar
	av = as
	aw = at
j:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	d1 = m.G1
	if d1 == 0 {
		goto ap
	}
k:
	d4 = m.G1
	if d4 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	br = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bo
	s = bu
	az = bp
	aA = bq
	o = br
	aB = bs
	p = bt
	goto q
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = n
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 28
	m.StepsLeft = b
	return 0
r:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = bB
	goto s
t:
	bD = m.G0
	X = bD - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = s
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	g = aC
	I = base.B2i32(aC&542720 == 0)
	C = X
	goto u
v:
	if I != 0 {
		aU = g
		K = I
		goto F
	}
	J = base.B2i32(c == 0)
	goto w
x:
	if J != 0 {
		y = g
		z = J
		goto d
	}
	aD = c & 3
	if aD != 0 {
		y = g
		z = aD
		goto d
	}
	aE = base.B2i32(g&16415 != 16389)
	if g&16415 != 16389 {
		y = g
		z = aE
		goto d
	}
	aF = g & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	Y = aF
	Z = aE
	goto y
z:
	m.StepsLeft = b - 1
	Fn4098(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = s
		i = Y
		j = Z
		k = o
		l = p
		n = 0
		goto a
	}
	goto A
B:
	bJ = m.G1
	if bJ == 2 {
		goto ar
	}
	D = c
as:
	bQ = m.G1
	if bQ == 2 {
		goto at
	}
	aH = 0
au:
	bX = m.G1
	if bX == 0 {
		goto av
	}
	aa = D
aw:
	b0 = m.G1
	aI = 0
	if base.B2i32(b0 == aI)|base.B2i32(aH == aI) != 0 {
		goto ax
	}
ay:
	b2 = m.G1
	if b2 == 0 {
		goto az
	}
b:
	aL = 1
	cd = m.G1
	if cd == aL {
		h = s
		i = y
		j = z
		k = o
		l = p
		n = aL
		goto a
	}
	goto C
ar:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	D = bP
	goto as
aA:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aJ
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + aK
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + aK
	goto b
at:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aH = bW
	goto au
av:
	if D == 0 {
		goto b
	}
	if D&3 != 0 {
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if bY&8 == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = bZ
	goto aw
ax:
	aJ = 0
	m.StepsLeft = b - 1
	Fn3986(m, aa, 16901031, aJ)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto aA
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aM = 0
	cf = m.G1
	if cf == 2 {
		goto aB
	}
	t = c
aC:
	cm = m.G1
	if cm == 2 {
		goto aD
	}
	ab = aM
aE:
	ct = m.G1
	if ct != 0 {
		goto aF
	}
	ac = base.B2i32(t == 0)
aG:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto aH
	}
	if ac != 0 {
		goto f
	}
	if t&3 != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN&2048 != 0 {
		goto f
	}
	aO = base.B2i32(aN&16415 != 16389)
aI:
	if aO != 0 {
		goto aJ
	}
	aP = 1
aK:
	ad = 0
	cw = m.G1
	if base.B2i32(cw == ad)|base.B2i32(ab == ad) != 0 {
		goto aL
	}
	aQ = ad
aM:
	if aQ != 0 {
		goto aN
	}
aO:
	cy = m.G1
	if cy == 0 {
		goto l
	}
f:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ab == 1) != 0 {
		goto aP
	}
aQ:
	cB = m.G1
	if cB == 0 {
		goto aR
	}
l:
	cM = m.G1
	if cM == 1 {
		h = s
		i = y
		j = z
		k = o
		l = p
		n = 2
		goto a
	}
	goto E
aB:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	t = cl
	goto aC
m:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aS
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aT
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aT
	goto l
aD:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ab = cs
	goto aE
aF:
	ac = aM
	goto aG
aH:
	aO = ac
	goto aI
aJ:
	aP = cu
	goto aK
aL:
	aQ = aP
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn7557(m, t)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aS = 0
		goto m
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4096(m, t)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cA = m.G1
	if cA == aR {
		aS = aR
		goto m
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ae = s
	goto H
I:
	if ae != 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	u = aV
	L = base.B2i32(aV == 0)
	goto J
K:
	if L != 0 {
		af = L
		goto n
	}
	aW = u & 3
	if aW != 0 {
		af = aW
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	aY = base.B2i32(aX&31 == 5)
	if aX&31 == 5 {
		d = u
		ai = aY
		goto Q
	}
	af = aY
n:
	ag = af
	goto L
M:
	m.StepsLeft = b - 1
	cR = Fn6087(m, u, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		h = u
		i = ag
		j = K
		k = o
		l = p
		n = 3
		goto a
	}
	ah = cR
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ah
	goto P
R:
	m.StepsLeft = b - 1
	Fn7578(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		h = d
		i = ai
		j = K
		k = o
		l = p
		n = 4
		goto a
	}
	goto S
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = 12288
	N = base.B2i32(aZ&a0 != a0)
	O = aZ
	goto U
V:
	if N != 0 {
		ao = N
		R = O
		S = o
		T = p
		goto af
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	a1 = 0
	aj = base.B2i32(c&3 == a1) & base.B2i32(c != a1)
	if aj != 0 {
		goto aS
	}
	a2 = O
aT:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = cY
	a3 = d + 16
	if a2&8192 != 0 {
		goto aU
	}
	ak = a3
aV:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ak
	e = cZ
	P = base.B2i32(aj == 0)
	al = ak
	A = aj
	goto W
aS:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = c0&-405505 | 8192
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = c1
	goto aT
aU:
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ak = c2
	goto aV
X:
	if P == 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	Q = base.B2i32(e == 0)
	B = e & 3
	goto Y
aW:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c4 < 0 {
		F = P
		G = al
		goto i
	}
	goto aX
Z:
	if Q != 0 {
		goto e
	}
	if B != 0 {
		goto e
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4460(m, c, e)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		h = d
		i = e
		j = Q
		k = B
		l = A
		n = 5
		goto a
	}
	goto e
ac:
	if A != 0 {
		goto aY
	}
aZ:
	da = m.G0
	am = da - 16
	m.G0 = am
	db = *(*int32)(unsafe.Add(a, _consts[55]))
	if db == 0 {
		goto a0
	}
a1:
	m.G0 = am + 16
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E&131072 != 0 {
		v = E
		goto g
	}
	if e == 0 {
		v = E
		goto g
	}
	if B != 0 {
		v = E
		goto g
	}
	a4 = E | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	v = a4
g:
	dd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dd|v&262144 != 0 {
		F = v
		G = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v | 262144
	a5 = v
	goto ad
aY:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 | 4096
	goto aZ
a0:
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dc
	goto a1
ae:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = 127
	an = int32(uint32(df)>>22) & a6
	if an == a6 {
		aq = an
		ar = F
		as = G
		at = A
		goto ak
	}
	U = an
	au = F
	av = G
	aw = A
	goto j
ag:
	m.StepsLeft = b - 1
	dh = Fn7523(m, c, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		h = d
		i = ao
		j = R
		k = S
		l = T
		n = 6
		goto a
	}
	a7 = dh
	goto ah
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = 127
	ap = int32(uint32(dk)>>22) & a8
	if ap != a8 {
		U = ap
		au = R
		av = S
		aw = T
		goto j
	}
	a9 = ap
	goto aj
al:
	m.StepsLeft = b - 1
	dm = Fn3561(m, d)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		h = d
		i = aq
		j = ar
		k = as
		l = at
		n = 7
		goto a
	}
	ba = dm
	goto am
an:
	bb = 0
	dp = m.G1
	if dp == 2 {
		goto a2
	}
	q = c
	V = U
a3:
	dw = m.G1
	if dw == 2 {
		goto a4
	}
	H = bb
a5:
	dD = m.G1
	if dD != 0 {
		goto a6
	}
	ax = base.B2i32(q == 0)
a7:
	dE = m.G1
	dF = m.G1
	if dF != 0 {
		goto a8
	}
	if ax != 0 {
		goto h
	}
	if q&3 != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if bd&2048 != 0 {
		goto h
	}
	be = base.B2i32(bd&16415 != 16389)
a9:
	if be != 0 {
		goto ba
	}
	bf = 1
bb:
	ay = 0
	dG = m.G1
	if base.B2i32(dG == ay)|base.B2i32(H == ay) != 0 {
		goto bc
	}
	bg = ay
bd:
	if bg != 0 {
		goto be
	}
bf:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(H == 1) != 0 {
		goto bg
	}
bh:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(H == 2) != 0 {
		goto bi
	}
bj:
	dN = m.G1
	if dN == 0 {
		goto o
	}
h:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(H == 3) != 0 {
		goto bk
	}
bl:
	dQ = m.G1
	if dQ == 0 {
		goto bm
	}
o:
	d0 = m.G1
	if d0 == 1 {
		h = d
		i = U
		j = au
		k = av
		l = aw
		n = 8
		goto a
	}
	goto ao
a2:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bc)))
	dv = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	q = du
	V = dv
	goto a3
c:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = W
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = q
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = V
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	goto o
a4:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	H = dC
	goto a5
a6:
	ax = bb
	goto a7
a8:
	be = ax
	goto a9
ba:
	bf = dE
	goto bb
bc:
	bg = bf
	goto bd
be:
	m.StepsLeft = b - 1
	Fn7557(m, q)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		W = 0
		goto c
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	dJ = Fn3583(m, V)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dK = m.G1
	if dK == bh {
		W = bh
		goto c
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3589(m, q, V)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		W = 2
		goto c
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4096(m, q)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		W = 3
		goto c
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d2&3145728 | d3&-3145729
	goto k
aq:
	m.G0 = C + 16
	m.StepsLeft = b
	return c
}
func Fn7637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bd, be, bf, bg, bh, l, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var n, h, aI, af, ag, ah, H, aJ, ai, br, bs, bt, bu, bv, bw, bx int32
	var t, by, aK, aL, aj, o, bz, aM, ak, bA, bB, bC, bD, bE, L, bF int32
	var bG, bH, bI, I, N, al, O, bJ, bK, bL, bM, bN, bO, bP, P, bQ int32
	var aN, bR, bS, Q, bT, bU, aO, bV, am, bW, bX, bY, aP, bZ, an, ao int32
	var ap, b0, b1, b2, b3, b4, b5, R, b6, b7, b8, aQ, b9, e, ca, aR int32
	var aS, aT, cb, cc, aq, cd, ce, cf, ar, cg, f, g, c, d, ch, ci int32
	var aU, cj, as, ck, cl, J, aV, cm, cn, co, S, cp, cq, at, au, T int32
	var U, av, aw, aW, aX, V, W, ax, cr, cs, aY, aZ, ay, i, j, X int32
	var ct, Y, cu, cv, cw, u, cx, Z, cy, cz, cA, p, cB, aa, cC, cD int32
	var az, aA, a0, cE, cF, a1, a2, ab, cG, cH, cI, ac, cJ, cK, cL, cM int32
	var k, cN, F, cO, aB, aC, aD, a3, cP, cQ, a4, aE, a5, aF, a6, cR int32
	var a7, aG, ad, aH, cS, K, ae, cT, a8, a9, q, v, cU, ba, bb, bc int32
	var G, cV, w, x, y, z, A, B, C, D, E, cW, cX, cY, cZ, c0 int32
	var c1, r, c2, c3, c4 int32
	_ = cO
	s = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	n = l0
	h = l1
	aI = s
	af = s
	ag = s
	ah = s
	H = s
	aJ = s
	ai = s
k:
	br = m.G1
	if br == 2 {
		goto l
	}
	t = s
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	aj = aI
	o = aJ
o:
	bz = m.G1
	aM = 0
	if base.B2i32(bz == aM)|base.B2i32(t == aM) != 0 {
		goto p
	}
	e = ag
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	f = aj
	g = af
	c = ah
	d = ai
s:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
	as = n
u:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto v
	}
	J = base.B2i32(as == 0)
w:
	if J != 0 {
		goto x
	}
	aV = 1
y:
	if aV == 0 {
		ax = J
		goto e
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
	S = J
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	ax = S
e:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	aY = ax
D:
	aZ = aY
	ay = h
	i = f
	j = g
	X = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct != 0 {
		goto F
	}
	Y = o + 12
G:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 3) != 0 {
		goto H
	}
	u = Y
I:
	cx = m.G1
	if cx != 0 {
		goto J
	}
	Z = o + 8
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(t == 4) != 0 {
		goto L
	}
	p = Z
M:
	cB = m.G1
	if cB != 0 {
		goto N
	}
	aa = base.B2i32(u < 0)
O:
	cC = m.G1
	if cC == 0 {
		goto P
	}
	ab = aa
Q:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(t == 5) != 0 {
		goto R
	}
	ac = u
S:
	cJ = m.G1
	if cJ == 0 {
		goto T
	}
U:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(t == 6) != 0 {
		goto V
	}
	k = ac
W:
	cN = m.G1
	if cN == 0 {
		goto X
	}
	aG = k
	ad = p
	aH = ab
f:
	cS = m.G1
	if cS == 0 {
		goto Y
	}
	a8 = i
	a9 = j
Z:
	q = a8
	v = a9
a:
	cU = m.G1
	if cU != 0 {
		goto aa
	}
	if q == c {
		goto ab
	}
	ba = -1
ac:
	if v != d {
		goto ad
	}
	bb = ba
ae:
	bc = bb
af:
	G = bc
c:
	cV = m.G1
	if cV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bi
	h = bq
	aI = bj
	af = bk
	ag = bl
	ah = bm
	H = bn
	aJ = bo
	ai = bp
	goto k
b:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = E
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = D
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 36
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
	t = bx
	goto m
n:
	aK = m.G0
	aL = aK - 16
	m.G0 = aL
	aj = aK
	o = aL
	goto o
p:
	ak = 0
	bA = m.G1
	if bA == 2 {
		goto ah
	}
	I = n
	N = h
	al = ak
	O = ak
ai:
	bJ = m.G1
	if bJ == 2 {
		goto aj
	}
	P = ak
ak:
	bQ = m.G1
	aN = 0
	if base.B2i32(bQ == aN)|base.B2i32(P == aN) != 0 {
		goto al
	}
	Q = al
am:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(P == 1) != 0 {
		goto an
	}
	am = O
ao:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(P == 2) != 0 {
		goto ap
	}
	aP = I
aq:
	bZ = m.G1
	if bZ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b9 = m.G1
	if b9 == 1 {
		w = n
		x = h
		y = aj
		z = af
		A = ag
		B = ah
		C = H
		D = ai
		E = 0
		goto b
	}
	e = aQ
	goto q
ah:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	I = bF
	N = bI
	al = bG
	O = bH
	goto ai
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = I
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ao
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	aQ = 0
	goto g
aj:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = bP
	goto ak
al:
	m.StepsLeft = b - 1
	bR = Fn3561(m, I)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		an = al
		ao = O
		ap = 0
		goto d
	}
	Q = bR
	goto am
an:
	m.StepsLeft = b - 1
	bU = Fn3561(m, N)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bV = m.G1
	if bV == aO {
		an = Q
		ao = O
		ap = aO
		goto d
	}
	am = bU
	goto ao
ap:
	m.StepsLeft = b - 1
	bX = Fn3594(m, I, N, Q, am)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		an = Q
		ao = am
		ap = 2
		goto d
	}
	aP = bX
	goto aq
ar:
	aQ = aP
	goto g
r:
	if e == 0 {
		G = 2
		goto c
	}
	aR = 16
	aS = n + aR
	aT = h + aR
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cb&32 != 0 {
		goto as
	}
	aq = aS
at:
	cd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ce&32 != 0 {
		goto au
	}
	ar = aT
av:
	cg = *(*int32)(unsafe.Add(a, uint32(h+12)))
	f = ar
	g = aq
	c = cg + ar
	d = cd + aq
	goto s
as:
	cc = *(*int32)(unsafe.Add(a, uint32(aS)))
	aq = cc
	goto at
au:
	cf = *(*int32)(unsafe.Add(a, uint32(aT)))
	ar = cf
	goto av
t:
	m.StepsLeft = b - 1
	ci = Fn7595(m, n)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cj = m.G1
	if cj == aU {
		w = n
		x = h
		y = f
		z = g
		A = e
		B = c
		C = H
		D = d
		E = aU
		goto b
	}
	as = ci
	goto u
v:
	J = as
	goto w
x:
	aV = ck
	goto y
z:
	m.StepsLeft = b - 1
	cn = Fn7595(m, h)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		w = J
		x = h
		y = f
		z = g
		A = e
		B = c
		C = H
		D = d
		E = 2
		goto b
	}
	S = cn
	goto A
B:
	cq = base.B2i32(S == 0)
	if S == 0 {
		ax = cq
		goto e
	}
	if uint32(d) <= uint32(g) {
		q = f
		v = g
		goto a
	}
	if uint32(c) <= uint32(f) {
		q = f
		v = g
		goto a
	}
	at = f
	au = g
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if T == U {
		goto h
	}
	if uint32((T-91)&255) < 230 {
		goto ax
	}
	av = T | 32
ay:
	if uint32((U-91)&255) < 230 {
		goto az
	}
	aw = U | 32
aA:
	if av == aw {
		goto h
	}
	if uint32(av) < uint32(aw) {
		goto aB
	}
	aW = 3
aC:
	G = aW
	goto c
aD:
	q = V
	v = W
	goto a
h:
	aX = 1
	V = at + aX
	W = au + aX
	if uint32(d) <= uint32(W) {
		q = V
		v = W
		goto a
	}
	if uint32(V) < uint32(c) {
		at = V
		au = W
		goto aw
	}
	goto aD
ax:
	av = T
	goto ay
az:
	aw = U
	goto aA
aB:
	aW = -1
	goto aC
C:
	if uint32(d) <= uint32(g) {
		q = f
		v = g
		goto a
	}
	cs = base.B2i32(uint32(c) <= uint32(f))
	if uint32(c) <= uint32(f) {
		q = f
		v = g
		goto a
	}
	aY = cs
	goto D
F:
	Y = aZ
	goto G
H:
	m.StepsLeft = b - 1
	cv = Fn3603(m, j, d, Y, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = Y
		x = ay
		y = i
		z = j
		A = e
		B = c
		C = X
		D = d
		E = 3
		goto b
	}
	u = cv
	goto I
J:
	Z = ay
	goto K
L:
	m.StepsLeft = b - 1
	cz = Fn3603(m, i, c, Z, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		w = u
		x = Z
		y = i
		z = j
		A = e
		B = c
		C = X
		D = d
		E = 4
		goto b
	}
	p = cz
	goto M
N:
	aa = X
	goto O
P:
	if aa != 0 {
		a2 = aa
		goto i
	}
	cD = base.B2i32(p < 0)
	if p < 0 {
		a2 = cD
		goto i
	}
	if uint32(u-91) < 4294967270 {
		goto aE
	}
	az = u | 32
aF:
	if uint32(p-91) < 4294967270 {
		goto aG
	}
	aA = p | 32
aH:
	a0 = base.B2i32(az != aA)
	if a0 == 0 {
		goto aI
	}
	if uint32(az) < uint32(aA) {
		goto aJ
	}
	a1 = 3
aK:
	G = a1
	goto c
i:
	ab = a2
	goto Q
aE:
	az = u
	goto aF
aG:
	aA = p
	goto aH
aI:
	cE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = cE
	ad = cF
	aH = a0
	goto f
aJ:
	a1 = -1
	goto aK
R:
	m.StepsLeft = b - 1
	cH = Fn3601(m, j, d, e)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		w = u
		x = p
		y = i
		z = j
		A = e
		B = c
		C = ab
		D = d
		E = 5
		goto b
	}
	ac = cH
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	goto U
V:
	m.StepsLeft = b - 1
	cL = Fn3601(m, i, c, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		w = ac
		x = p
		y = i
		z = j
		A = e
		B = c
		C = ab
		D = d
		E = 6
		goto b
	}
	k = cL
	goto W
X:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cO = base.B2i32(F < k)
	if F < k {
		goto aL
	}
	aB = k
aM:
	if aB != 0 {
		goto aN
	}
aO:
	aF = 0
aP:
	if aF != 0 {
		goto aQ
	}
	cR = base.B2i32(k == F)
	if k == F {
		aG = k
		ad = k
		aH = cR
		goto f
	}
	if F < k {
		goto aR
	}
	a7 = 3
aS:
	G = a7
	goto c
aL:
	aB = F
	goto aM
aN:
	aC = j
	aD = i
	a3 = aB
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	a4 = cP - cQ
	if a4 != 0 {
		aF = a4
		goto aP
	}
	aE = 1
	a5 = a3 - aE
	if a5 != 0 {
		aC = aC + aE
		aD = aD + aE
		a3 = a5
		goto aT
	}
	goto aO
aQ:
	if 0 <= aF {
		goto aU
	}
	a6 = -1
aV:
	G = a6
	goto c
aU:
	a6 = 3
	goto aV
aR:
	a7 = -1
	goto aS
Y:
	K = aG + i
	ae = ad + j
	if uint32(d) <= uint32(ae) {
		q = K
		v = ae
		goto a
	}
	cT = base.B2i32(uint32(K) < uint32(c))
	if uint32(K) < uint32(c) {
		aZ = cT
		ay = ad
		i = K
		j = ae
		X = aH
		goto E
	}
	a8 = K
	a9 = ae
	goto Z
aa:
	bc = q
	goto af
ab:
	ba = 1
	goto ac
ad:
	bb = 3
	goto ae
ag:
	m.G0 = o + 16
	m.StepsLeft = b
	return G
}
func Fn7828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bx, by, bz, bA, bB, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var f, r, ay, K, L, N, az, O, u, bL, bM, bN, bO, bP, bQ, bR int32
	var c, bS, aA, aB, ae, g, bT, aC, bU, bV, af, bW, P, bX, aD, aE int32
	var bY, aF, aG, w, C, aH, x, aI, bZ, b0, b1, aJ, b2, aK, D, y int32
	var b3, aL, b4, b5, aM, b6, ag, b7, Q, b8, b9, ca, aN, aO, cb, R int32
	var aP, aQ, aR, aS, cc, aT, aU, aV, ah, ai, cd, aW, d, S, aj, ce int32
	var aX, E, T, cf, aY, ak, cg, aZ, a0, U, ch, a1, ci, cj, al, ck int32
	var cl, a2, v, V, cm, a3, cn, a4, co, a5, a6, F, W, X, Y, cp int32
	var a7, cq, cr, cs, a8, Z, ct, a9, am, ba, cu, cv, G, cw, cx, bb int32
	var an, s, z, A, cy, bc, bd, t, ao, cz, ap, cA, aq, be, bf, aa int32
	var ar, cB, cC, cD, H, cE, bg, bh, as, at, bi, cF, ab, au, cG, bj int32
	var cH, cI, cJ, cK, cL, bk, cM, cN, ac, bl, cO, cP, cQ, cR, cS, cT int32
	var cU, bm, cV, cW, ad, cX, bn, av, cY, cZ, B, c0, bo, c1, bp, c2 int32
	var c3, c4, c5, c6, c7, bq, c8, c9, da, br, db, bs, bt, I, dc, dd int32
	var J, bu, de, df, dg, bv, dh, aw, di, dj, dk, dl, dm, ax, dn, do int32
	var dp, bw, h, i, j, k, l, n, o, dq, dr, ds, dt, du, dv, p int32
	var dw, dx, dy int32
	_ = dj
	q = 0
	bx = m.G1
	if bx == 2 {
		goto h
	}
	f = l0
	r = l1
	ay = q
	K = q
	L = q
	N = q
	az = q
	O = q
	u = q
i:
	bL = m.G1
	if bL == 2 {
		goto j
	}
	c = q
k:
	bS = m.G1
	if bS == 0 {
		goto l
	}
	ae = ay
	g = az
m:
	bT = m.G1
	aC = 0
	if base.B2i32(bT == aC)|base.B2i32(c == aC) != 0 {
		goto n
	}
	af = ae
o:
	bW = m.G1
	if bW != 0 {
		goto p
	}
	P = base.B2i32(af == 0)
q:
	bX = m.G1
	if bX == 0 {
		goto r
	}
	aF = P
	aG = K
	w = L
	C = O
s:
	aH = aF
	x = aG
	aI = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	D = aH
	y = aI
v:
	b3 = m.G1
	if y != 0 {
		goto w
	}
	aL = 1
x:
	if aL != 0 {
		goto y
	}
	Q = D
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(c == 2) != 0 {
		goto A
	}
	aN = Q
B:
	aO = aN
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	aR = aO
	aS = x
E:
	cc = m.G1
	if cc == 0 {
		goto c
	}
	aT = aR
	aU = aS
	aV = w
	ah = y
	ai = C
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	d = aT
	S = aU
	aj = aV
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	U = aj
J:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 3) != 0 {
		goto K
	}
	al = d
L:
	ck = m.G1
	if ck == 0 {
		goto M
	}
	a2 = U
N:
	v = al
	V = a2
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	F = S
	W = V
	X = ah
	Y = ai
Q:
	cp = m.G1
	if W != 0 {
		goto R
	}
	a7 = 1
S:
	if a7 != 0 {
		goto T
	}
	Z = X
U:
	ct = m.G1
	if ct == 0 {
		goto V
	}
	an = v
	s = W
	z = Z
	A = Y
W:
	cy = m.G1
	if an != 0 {
		goto X
	}
	bc = 1
Y:
	if bc != 0 {
		goto Z
	}
aa:
	do = m.G1
	if do == 0 {
		goto ab
	}
c:
	dp = m.G1
	if dp == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 36
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bC
	r = bK
	ay = bD
	K = bE
	L = bF
	N = bI
	az = bG
	O = bH
	u = bJ
	goto i
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = o
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = n
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 36
	m.StepsLeft = b
	return 0
j:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	c = bR
	goto k
l:
	aA = m.G0
	aB = aA - 16
	m.G0 = aB
	ae = aA
	g = aB
	goto m
n:
	m.StepsLeft = b - 1
	bU = Fn7595(m, f)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = ae
		i = K
		j = L
		k = N
		l = O
		n = u
		o = 0
		goto a
	}
	af = bU
	goto o
p:
	P = af
	goto q
r:
	if P != 0 {
		aT = P
		aU = K
		aV = L
		ah = N
		ai = O
		goto F
	}
	aD = f + 12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	bY = base.B2i32(aE <= 0)
	if aE <= 0 {
		goto c
	}
	aF = bY
	aG = 0
	w = f + 16
	C = aD
	goto s
u:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b0&32 != 0 {
		goto ad
	}
	aJ = w
ae:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+x))))
	aK = 1
	D = b2<<(uint(aK)%32) | aK
	y = base.B2i32(r == 0)
	goto v
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = b1
	goto ae
w:
	aL = b3
	goto x
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(c == 1) != 0 {
		goto af
	}
	ag = D
ag:
	b7 = m.G1
	if b7 == 0 {
		aO = ag
		goto C
	}
	Q = ag
	goto z
af:
	m.StepsLeft = b - 1
	b5 = Fn3070(m, r, D)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b6 = m.G1
	if b6 == aM {
		h = D
		i = x
		j = w
		k = y
		l = C
		n = u
		o = aM
		goto a
	}
	ag = b5
	goto ag
A:
	m.StepsLeft = b - 1
	b9 = Fn8770(m, Q)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		h = Q
		i = x
		j = w
		k = y
		l = C
		n = u
		o = 2
		goto a
	}
	aN = b9
	goto B
D:
	R = x + 1
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = base.B2i32(R < aP)
	if R < aP {
		aH = aQ
		x = R
		aI = y
		goto t
	}
	aR = aQ
	aS = R
	goto E
G:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	d = f
	S = base.B2i32(aW&18432 == 2048)
	aj = aW
	goto H
I:
	if S != 0 {
		v = d
		V = aj
		goto O
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	E = d + 4
b:
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if T == 0 {
		goto ah
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cf&8220 != 0 {
		goto ai
	}
	aZ = T
aj:
	a0 = aZ
ak:
	U = a0
	goto J
d:
	switch d {
	case 0:
		E = 18723716
		goto b
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	aX = 18725212
ao:
	E = aX
	goto b
am:
	E = 18723712
	goto b
al:
	E = 18723708
	goto b
an:
	aX = 18723644
	goto ao
ah:
	a0 = 0
	goto ak
ai:
	aY = T
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aY+20)))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if cg&8220 != 0 {
		aY = ak
		goto ap
	}
	aZ = ak
	goto aj
K:
	a1 = 1
	m.StepsLeft = b - 1
	ci = Fn7525(m, U, d, a1)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == a1 {
		h = d
		i = S
		j = U
		k = ah
		l = ai
		n = u
		o = 3
		goto a
	}
	al = ci
	goto L
M:
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	a2 = cl
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	a3 = v + 16
	if V&8192 != 0 {
		goto aq
	}
	a4 = a3
ar:
	co = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a5 = 127
	a6 = int32(uint32(V)>>22) & a5
	F = a4
	W = base.B2i32(a6 != a5)
	X = a6
	Y = co
	goto Q
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cn
	goto ar
R:
	a7 = cp
	goto S
T:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(c == 4) != 0 {
		goto as
	}
	a8 = X
at:
	Z = a8
	goto U
as:
	m.StepsLeft = b - 1
	cr = Fn3561(m, v)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = v
		i = F
		j = W
		k = X
		l = Y
		n = u
		o = 4
		goto a
	}
	a8 = cr
	goto at
V:
	a9 = F + Y
	am = 0
	if Z < am {
		G = am
		goto e
	}
	ba = Z & 16777215
	cu = *(*int32)(unsafe.Add(a, _consts[53]))
	if cu <= ba {
		G = 0
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[54])))
	G = cv
e:
	cw = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if cw == 1 {
		goto au
	}
	bb = am
av:
	an = base.B2i32(uint32(a9) <= uint32(F))
	s = a9
	z = G
	A = bb
	goto W
au:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(G+71))))
	bb = base.B2i32(cx&1 == 0)
	goto av
X:
	bc = cy
	goto Y
Z:
	bd = an
	t = F
	ao = u
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = m.G1
	if cz == 0 {
		goto ax
	}
	ap = bd
ay:
	cA = m.G1
	if cA == 0 {
		goto az
	}
	aa = ap
	ar = ao
aA:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(c == 5) != 0 {
		goto aB
	}
	H = aa
aC:
	cE = m.G1
	if cE == 0 {
		goto aD
	}
	bh = ar
aE:
	as = H
	at = bh
aF:
	bi = 1
	cF = m.G1
	if cF == 0 {
		bt = at
		I = as<<(uint(bi)%32) | bi
		goto aG
	}
	ab = as
	au = at
aH:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(c == 6) != 0 {
		goto aI
	}
	bs = ab
aJ:
	bt = au
	I = bs
aG:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aK
	}
	J = base.B2i32(r == 0)
aL:
	if J != 0 {
		goto aM
	}
	bu = 1
aN:
	if bu != 0 {
		goto aO
	}
	aw = I
aP:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(c == 8) != 0 {
		goto aQ
	}
f:
	dl = m.G1
	if dl == 0 {
		goto aR
	}
aS:
	goto aa
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	ap = base.B2i32(A == 0)
	goto ay
az:
	if ap == 0 {
		goto aT
	}
	bf = ao
aU:
	aa = g + 8
	ar = bf
	goto aA
aT:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	be = base.B2i32(0 <= aq)
	if 0 <= aq {
		as = aq
		at = be
		goto aF
	}
	bf = be
	goto aU
aB:
	m.StepsLeft = b - 1
	cC = Fn3604(m, t, s, aa, z)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = aa
		i = t
		j = s
		k = z
		l = A
		n = ar
		o = 5
		goto a
	}
	H = cC
	goto aC
aD:
	bg = base.B2i32(1073741823 < uint32(H))
	if 1073741823 < uint32(H) {
		ab = H
		au = bg
		goto aH
	}
	bh = bg
	goto aE
aI:
	bj = 0
	cH = m.G1
	if cH == 2 {
		goto aV
	}
	ac = ab
	bl = bj
aW:
	cO = m.G1
	if cO == 2 {
		goto aX
	}
	bm = bj
aY:
	cV = m.G1
	if cV == 0 {
		goto aZ
	}
	ad = bl
a0:
	cX = m.G1
	bn = 0
	if base.B2i32(cX == bn)|base.B2i32(bm == bn) != 0 {
		goto a1
	}
	B = ad
a2:
	c0 = m.G1
	if c0 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		h = ab
		i = t
		j = s
		k = z
		l = A
		n = au
		o = 6
		goto a
	}
	bs = br
	goto aJ
aV:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(bk)))
	cN = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ac = cM
	bl = cN
	goto aW
a4:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ac
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ad
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	br = 0
	goto g
aX:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bm = cU
	goto aY
aZ:
	cW = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = cW
	goto a0
a1:
	av = 1
	m.StepsLeft = b - 1
	cY = Fn3245(m, ad, av, av)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == av {
		goto a4
	}
	B = cY
	goto a2
a3:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if bo&16384 != 0 {
		goto a5
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ac
	bp = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bp
	br = B
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(B))) = bo&-16744449 | 32768
	bp = ac
	goto a6
aK:
	J = bt
	goto aL
aM:
	bu = dc
	goto aN
aO:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 7) != 0 {
		goto a7
	}
	bv = I
a8:
	dh = m.G1
	if dh == 0 {
		goto f
	}
	aw = bv
	goto aP
a7:
	m.StepsLeft = b - 1
	df = Fn3070(m, r, I)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		h = I
		i = t
		j = s
		k = z
		l = A
		n = J
		o = 7
		goto a
	}
	bv = df
	goto a8
aQ:
	m.StepsLeft = b - 1
	dj = Fn8770(m, aw)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		h = aw
		i = t
		j = s
		k = z
		l = A
		n = J
		o = 8
		goto a
	}
	goto f
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = t + dm
	dn = base.B2i32(uint32(ax) < uint32(s))
	if uint32(ax) < uint32(s) {
		bd = dn
		t = ax
		ao = J
		goto aw
	}
	goto aS
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 12
	goto c
ac:
	m.G0 = g + 16
	if r != 0 {
		goto a9
	}
	bw = f
ba:
	m.StepsLeft = b
	return bw
a9:
	bw = r
	goto ba
}
func Fn7860(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, b, d, ay, a5, az, aA, a6, aB, aC, aD, bU, bV, bW, bX, bY int32
	var bZ, b0, l, b1, b2, a7, b3, W, e, b4, a8, b5, a9, B, G, H int32
	var aE, ba, aF, aG, b6, bb, b7, X, Y, b8, bc, b9, ca, C, cb, aH int32
	var I, aI, bd, be, bf, bg, cc, bh, bi, bj, aJ, bk, J, g, cd, bl int32
	var aK, aL, aM, Z, aa, ab, ac, ad, ce, cf, bm, cg, ae, ch, bn, aN int32
	var ci, aO, aP, af, k, ag, ah, cj, ck, cl, aQ, cm, cn, bo, aR, co int32
	var bp, bq, cp, K, L, ai, D, n, cq, cr, cs, aS, ct, N, cu, cv int32
	var cw, aj, aT, br, bs, ak, al, q, o, cx, cy, cz, h, cA, cB, cC int32
	var bt, E, p, cD, bu, bv, aU, am, cE, cF, cG, O, aV, cH, bw, bx int32
	var P, Q, an, F, R, S, T, cI, cJ, ao, aW, ap, U, aX, aY, aZ int32
	var a0, a1, cK, by, aq, ar, V, as, at, au, av, aw, ax, cL, bz, bA int32
	var a2, a3, a4, bB, bC, bD, bE, cM, cN, cO, cP, r, s, t, u, v int32
	var w, x, y, z, A, cQ, cR, cS, cT, cU, cV, i, cW, cX, cY int32
	j = 0
	bF = m.G1
	if bF == 2 {
		goto e
	}
	b = l0
	d = l1
	ay = j
	a5 = j
	az = j
	aA = j
	a6 = j
	aB = j
	aC = j
	aD = j
f:
	bU = m.G1
	if bU == 2 {
		goto g
	}
	l = j
h:
	b1 = m.G1
	if b1 == 0 {
		goto i
	}
	W = a5
	e = a6
j:
	b4 = m.G1
	if b4 == 0 {
		goto k
	}
	a9 = ay
	B = az
	G = aC
	H = aD
l:
	aE = a9
	ba = W
	aF = aA
	aG = aB
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	X = aE
	Y = ba
o:
	b8 = m.G1
	bc = 0
	if base.B2i32(b8 == bc)|base.B2i32(l == bc) != 0 {
		goto p
	}
	C = aG
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	be = X
	bf = Y
	bg = aF
s:
	cc = m.G1
	if cc == 0 {
		goto t
	}
u:
	bh = be
	bi = bf
	bj = B
	aJ = bg
	bk = C
	J = G
	g = H
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	Z = bh
	aa = bi
	ab = bj
	ac = aJ
	ad = bk
x:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	ae = ad
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	af = Z
	k = aa
	ag = ab
	ah = ac
B:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	aQ = af
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	K = aQ
	L = ag
	ai = ah
	D = ae
	n = J
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	aS = ai
H:
	ct = m.G1
	if ct != 0 {
		goto I
	}
	N = base.B2i32(aS != 45)
J:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	ak = K
	al = L
	q = N
	o = D
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	h = ak
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	E = d
	p = al
P:
	cD = m.G1
	if cD == 0 {
		goto Q
	}
	aU = b
	am = k
R:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
T:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	O = aU
	aV = am
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	bx = O
X:
	P = bx
	Q = E
	an = h
	F = aV
	R = p
	S = q
	T = o
b:
	cI = m.G1
	if cI == 0 {
		goto Y
	}
	ao = P
	aW = Q
	ap = an
	U = F
	aX = R
	aY = S
	aZ = T
	a0 = n
	a1 = g
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
	by = ap
ab:
	aq = ao
	ar = aW
	V = by
	as = U
	at = aX
	au = aY
	av = aZ
	aw = a0
	ax = a1
c:
	cL = m.G1
	if cL == 0 {
		goto ac
	}
	bz = aq
	bA = ar
	a2 = V
	a3 = as
	a4 = at
	bB = au
	bC = av
	bD = aw
	bE = ax
ad:
	cM = m.G1
	if cM == 0 {
		goto ae
	}
af:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 6) != 0 {
		goto ag
	}
ah:
	cP = m.G1
	if cP == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 40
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
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bK
	d = bT
	ay = bL
	a5 = bM
	az = bN
	aA = bO
	a6 = bP
	aB = bQ
	aC = bR
	aD = bS
	goto f
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = A
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 40
	m.StepsLeft = c
	return 0
g:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	l = b0
	goto h
i:
	b2 = m.G0
	a7 = b2 - 16
	m.G0 = a7
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	W = base.B2i32(b3 == 0)
	e = a7
	goto j
k:
	if W != 0 {
		bh = ay
		bi = W
		bj = az
		aJ = aA
		bk = aB
		J = aC
		g = aD
		goto v
	}
	a8 = b + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = b5
	B = a8
	G = b + 8
	H = d + 24
	goto l
n:
	bb = aE + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	X = bb
	Y = b7
	goto o
p:
	m.StepsLeft = c - 1
	b9 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, X, d)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		r = b
		s = d
		t = X
		u = Y
		v = B
		w = aF
		x = aG
		y = G
		z = H
		A = 0
		goto a
	}
	C = b9
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	aI = base.B2i32(0 < C)
	if 0 < C {
		ao = b
		aW = d
		ap = I
		U = aH
		aX = B
		aY = aI
		aZ = C
		a0 = G
		a1 = H
		goto Z
	}
	bd = base.B2i32(I != aH)
	if I != aH {
		aE = I
		ba = bd
		aF = aI
		aG = C
		goto m
	}
	be = I
	bf = bd
	bg = aI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto u
w:
	bl = b + 12
	aK = *(*int32)(unsafe.Add(a, uint32(bl)))
	aL = b + 16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aK != aM {
		Z = bl
		aa = aL
		ab = aK
		ac = e + 12
		ad = aM
		goto x
	}
	aq = b
	ar = d
	V = -1
	as = aL
	at = aK
	au = aJ
	av = aM
	aw = J
	ax = g
	goto c
y:
	m.StepsLeft = c - 1
	cf = Fn3603(m, ab, ad, ac, d)
	a = m.M
	c = m.StepsLeft
	bm = 1
	cg = m.G1
	if cg == bm {
		r = b
		s = d
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = J
		z = g
		A = bm
		goto a
	}
	ae = cf
	goto z
A:
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ae != 92 {
		aP = aN
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = ci + aN
	if uint32(bn) <= uint32(aO) {
		aP = aN
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aO
	aP = aO
d:
	af = aP
	k = b + 4
	ag = bn
	ah = e + 12
	goto B
C:
	m.StepsLeft = c - 1
	ck = Fn3604(m, af, ag, ah, d)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		r = b
		s = d
		t = af
		u = k
		v = ag
		w = ah
		x = ae
		y = J
		z = g
		A = 2
		goto a
	}
	aQ = ck
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = 12
	aR = b + bo
	co = *(*int32)(unsafe.Add(a, uint32(aR)))
	bp = cn + co
	*(*int32)(unsafe.Add(a, uint32(aR))) = bp
	bq = b + 16
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	K = aR
	L = bp
	ai = e + bo
	D = bq
	n = cp
	goto F
G:
	m.StepsLeft = c - 1
	cr = Fn3603(m, L, n, ai, d)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		r = b
		s = d
		t = K
		u = k
		v = L
		w = ai
		x = D
		y = n
		z = g
		A = 3
		goto a
	}
	aS = cr
	goto H
I:
	N = aS
	goto J
K:
	if N != 0 {
		P = b
		Q = d
		an = K
		F = k
		R = L
		S = N
		T = D
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = cv + cw
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aT) <= uint32(aj) {
		P = b
		Q = d
		an = aj
		F = k
		R = aT
		S = N
		T = D
		goto b
	}
	br = 12
	bs = b + br
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	ak = aj
	al = aT
	q = e + br
	o = bs
	goto L
M:
	m.StepsLeft = c - 1
	cy = Fn3604(m, ak, al, q, d)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = b
		s = d
		t = ak
		u = k
		v = al
		w = q
		x = o
		y = n
		z = g
		A = 4
		goto a
	}
	h = cy
	goto N
O:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cB + cC
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = base.B2i32(uint32(bt) <= uint32(h))
	p = bt
	goto P
Q:
	if E != 0 {
		O = b
		aV = k
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, _consts[15]))
	bv = base.B2i32(uint32(h|p) <= 127)
	if uint32(h|p) <= 127 {
		bz = bv
		bA = E
		a2 = h
		a3 = bu
		a4 = p
		bB = q
		bC = o
		bD = n
		bE = g
		goto ad
	}
	aU = bv
	am = bu
	goto R
S:
	m.StepsLeft = c - 1
	Fn3986(m, am, 16841192, 0)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = aU
		s = E
		t = h
		u = am
		v = p
		w = q
		x = o
		y = n
		z = g
		A = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if uint32(h) <= uint32(p) {
		P = O
		Q = E
		an = h
		F = aV
		R = p
		S = q
		T = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	bw = O + 8
	*(*int32)(unsafe.Add(a, uint32(bw))) = h
	bx = bw
	goto X
Y:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = P
	ar = Q
	V = cJ
	as = F
	at = R
	au = S
	av = T
	aw = n
	ax = g
	goto c
aa:
	if uint32(ap) < uint32(U) {
		aq = ao
		ar = aW
		V = ap
		as = U
		at = aX
		au = aY
		av = aZ
		aw = a0
		ax = a1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	by = U
	goto ab
ac:
	m.G0 = e + 16
	m.StepsLeft = c
	return V
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	goto af
ag:
	m.StepsLeft = c - 1
	Fn3986(m, a3, 16841232, e)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		r = bz
		s = bA
		t = a2
		u = a3
		v = a4
		w = bB
		x = bC
		y = bD
		z = bE
		A = 6
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7969(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bL = Fn4468(m, aL, G)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[56]))
	if bQ != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn9842(m, h)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if a5 == 0 {
		goto I
	}
	l = a5
J:
	if l == 0 {
		s = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[80]))
	if bS != 0 {
		s = l
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn4531(m, bT, h)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	bU = Fn4441(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, bU, h)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, cj, ck, cl, cm, cn, t, co, cp, cq, cr, cs, R, as, e, f int32
	var aX, ct, cu, cv, cw, cx, cy, cz, l, cA, cB, aY, ac, S, cC, cD int32
	var cE, cF, cG, cH, cI, aZ, a0, at, cJ, a1, a2, cK, cL, cM, cN, cO int32
	var au, cP, a3, cQ, cR, cS, cT, cU, cV, cW, a4, cX, a5, cY, ad, cZ int32
	var a6, a7, c0, c1, h, c2, a8, a9, ba, c3, bb, c4, c5, c6, c7, c8 int32
	var c9, da, av, db, dc, dd, aw, de, ax, df, bc, dg, bd, u, dh, ae int32
	var di, be, bf, ay, dj, bg, dk, dl, dm, dn, do, az, dp, bh, dq, dr int32
	var ds, dt, du, dv, dw, bi, dx, bj, dy, af, dz, bk, bl, dA, dB, i int32
	var dC, bm, bn, bo, dD, bp, dE, dF, dG, dH, dI, dJ, dK, aA, dL, dM int32
	var dN, aB, bq, dO, aC, dP, br, dQ, bs, K, dR, L, dS, bt, aD, bu int32
	var bv, aE, ag, dT, bw, dU, dV, dW, dX, dY, aF, dZ, bx, d0, d1, d2 int32
	var d3, d4, d5, d6, by, d7, bz, d8, ah, d9, bA, bB, ea, eb, j, ec int32
	var bC, bD, bE, ed, bF, ee, ef, eg, eh, ei, ej, ek, aG, el, em, en int32
	var aH, eo, aI, ep, g, v, eq, N, er, es, et, eu, ev, aJ, ew, O int32
	var ex, ey, bG, ez, eA, bH, P, T, U, eB, eC, eD, w, x, y, eE int32
	var bI, aK, eF, bJ, eG, eH, eI, eJ, eK, aL, eL, bK, eM, eN, eO, eP int32
	var eQ, eR, eS, bL, eT, bM, eU, ai, eV, bN, bO, eW, eX, k, eY, bP int32
	var bQ, bR, eZ, bS, e0, e1, e2, e3, e4, e5, e6, aM, e7, e8, e9, aN int32
	var fa, bT, fb, fc, z, A, B, C, fd, fe, ff, fg, fh, fi, D, fj int32
	var fk, fl int32
	var bU, fm, fn, bV, bW, bX, bY, aO, d, b, bZ, b0, b1, b2, b3, b4 int64
	var aj, ak, V, fo, fp, E, b5, b6, n, b7, aP, fq, b8, Q, aQ, b9 int64
	var aR, al, aS, W, am, fr, fs, F, ca, cb, o, aT, cc, an, ao, ap int64
	var aU, X, aq, ft, fu, G, cd, ce, p, Y, Z, aa, ab, q, r, cf int64
	var aV, cg, aW, fv, fw, H, ch, ci, s, I, J int64
	ar = 0
	bU = 0
	cj = m.G1
	if cj == 2 {
		goto m
	}
	R = l0
	as = l1
	e = l2
	f = ar
	aX = ar
	bV = bU
	bW = bU
n:
	ct = m.G1
	if ct == 2 {
		goto o
	}
	l = ar
p:
	cA = m.G1
	if cA == 0 {
		goto q
	}
	ac = as
	S = aX
	aO = bV
	d = bW
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	at = ac
	ak = aO
	V = d
t:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(l == a1) != 0 {
		goto u
	}
	ax = at
v:
	df = m.G1
	if df == 0 {
		u = ax
		Q = ak
		aQ = V
		goto k
	}
	bc = ax
	b7 = ak
	aP = V
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	bd = bc
	b8 = b7
y:
	u = bd
	Q = b8
	aQ = aP
k:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	ae = e
	aR = aQ
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	ay = ae
	W = Q
	am = aR
C:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ay
E:
	dP = m.G1
	if dP == 0 {
		K = aC
		an = W
		ao = am
		goto l
	}
	br = aC
	aT = W
	cc = am
F:
	dQ = m.G1
	if dQ != 0 {
		goto G
	}
	bs = base.I32_wrap_i64(aT)
H:
	K = bs
	an = aT
	ao = cc
l:
	dR = m.G1
	if dR != 0 {
		goto I
	}
	L = base.B2i32(u&K&1 == 0)
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	aE = u
	ag = K
	X = an
	aq = ao
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	aI = aE
N:
	ep = m.G1
	if ep == 0 {
		P = aI
		T = ag
		U = L
		aa = X
		ab = aq
		goto d
	}
	g = aI
	v = ag
	Y = X
	Z = aq
O:
	eq = m.G1
	if eq != 0 {
		goto P
	}
	N = base.B2i32(g == 0)
Q:
	er = m.G1
	if er == 0 {
		goto R
	}
S:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
	aJ = g
U:
	ew = m.G1
	if ew == 0 {
		P = aJ
		T = v
		U = N
		aa = Y
		ab = Z
		goto d
	}
	O = aJ
e:
	ex = m.G1
	if ex == 0 {
		goto V
	}
W:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(l == 4) != 0 {
		goto X
	}
	bH = O
Y:
	P = bH
	T = v
	U = N
	aa = Y
	ab = Z
d:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto f
	}
	w = P
	x = T
	y = U
	q = aa
	r = ab
b:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
	aK = w
	aW = q
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
	bT = aK
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
f:
	fc = m.G1
	if fc == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
m:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 36
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(t)+12))
	fn = *(*int64)(unsafe.Add(a, uint32(t)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	R = co
	as = cs
	e = cp
	f = cq
	aX = cr
	bV = fm
	bW = fn
	goto n
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = C
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = S
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 36
	m.StepsLeft = c
	return
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	l = cz
	goto p
q:
	cB = m.G0
	aY = cB - 16
	m.G0 = aY
	bX = *(*int64)(unsafe.Add(a, uint32(as)))
	bY = bX & 1
	ac = base.B2i32(bY == 0)
	S = aY
	aO = bY
	d = bX
	goto r
s:
	if ac != 0 {
		bc = ac
		b7 = aO
		aP = d
		goto w
	}
	b = *(*int64)(unsafe.Add(a, uint32(e)))
	if b&1 == 0 {
		goto c
	}
	cD = base.B2i32(uint64(d) < 2)
	if uint64(d) < 2 {
		w = cD
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	if 18446744073709551614 <= uint64(d) {
		goto ai
	}
	if 2 <= d {
		goto aj
	}
	b1 = 0 - d>>1
	if 2 <= b {
		goto ak
	}
	b3 = base.I64_div_u_s(int64(4611686018427387903), b1)
	cH = base.B2i32(b>>1 < 0-b3)
	if !(b>>1 < 0-b3) {
		w = cH
		x = e
		y = f
		q = b
		r = d
		goto b
	}
c:
	aj = d >> 1
	aZ = base.B2i32(2147483647 < uint64(aj+1073741824))
	if aZ == 0 {
		goto al
	}
	at = aZ
	ak = b
	V = aj
	goto t
ai:
	cE = base.B2i32(-9223372036854775806 <= b)
	if -9223372036854775806 <= b {
		w = cE
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	goto c
am:
	b4 = base.I64_div_u_s(int64(4611686018427387904), bZ)
	cI = base.B2i32(0-b4 <= b>>1)
	if 0-b4 <= b>>1 {
		w = cI
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	goto c
aj:
	bZ = int64(uint64(d) >> 1)
	if b < 2 {
		goto am
	}
	b0 = base.I64_div_u_s(int64(4611686018427387903), bZ)
	cF = base.B2i32(uint64(int64(uint64(b)>>1)) <= uint64(b0))
	if uint64(int64(uint64(b)>>1)) <= uint64(b0) {
		w = cF
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	goto c
ak:
	b2 = base.I64_div_u_s(int64(4611686018427387904), b1)
	cG = base.B2i32(uint64(int64(uint64(b)>>1)) <= uint64(b2))
	if uint64(int64(uint64(b)>>1)) <= uint64(b2) {
		w = cG
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	goto c
al:
	a0 = 1
	u = base.I32_wrap_i64(aj)<<(uint(a0)%32) | a0
	Q = b
	aQ = aj
	goto k
u:
	a2 = 0
	cK = m.G1
	if cK == 2 {
		goto an
	}
	E = V
	a3 = a2
	b5 = 0
ao:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	a4 = a2
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	ad = a3
	n = b5
as:
	cZ = m.G1
	a6 = 0
	if base.B2i32(cZ == a6)|base.B2i32(a4 == a6) != 0 {
		goto at
	}
	h = ad
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		z = at
		A = e
		B = f
		I = ak
		J = V
		C = 0
		goto a
	}
	ax = aw
	goto v
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cO)))
	fo = *(*int64)(unsafe.Add(a, uint32(au)))
	fp = *(*int64)(unsafe.Add(a, uint32(au)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	E = fo
	a3 = cP
	b5 = fp
	goto ao
aw:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(av))) = E
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = n
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	aw = 0
	goto g
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a4 = cW
	goto aq
ar:
	if !(uint64(E+1073741824) <= 2147483647) {
		b6 = E >> 63
		cY = *(*int32)(unsafe.Add(a, _consts[8]))
		ad = cY
		n = b6 ^ E - b6
		goto as
	}
	a5 = 1
	aw = base.I32_wrap_i64(E)<<(uint(a5)%32) | a5
	goto g
at:
	a7 = 1
	m.StepsLeft = c - 1
	c0 = Fn3245(m, ad, 2, a7)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == a7 {
		goto aw
	}
	h = c0
	goto au
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8&16384 != 0 {
		goto ax
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = n
	if 4294967296 <= uint64(n) {
		goto ay
	}
	bb = base.B2i32(base.I32_wrap_i64(n) != 0)
az:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bb
aA:
	if E < 0 {
		goto aB
	}
aC:
	aw = h
	goto g
ax:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = n
	if base.I32_wrap_i64(n) != 0 {
		goto aD
	}
	a9 = 0
aE:
	if 4294967296 <= uint64(n) {
		goto aF
	}
	ba = a9
aG:
	*(*int32)(unsafe.Add(a, uint32(h))) = a8&-16744449 | ba
	goto aA
aD:
	a9 = 32768
	goto aE
aF:
	ba = 65536
	goto aG
ay:
	bb = 2
	goto az
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c4 & -8193
	goto aC
x:
	fq = *(*int64)(unsafe.Add(a, uint32(e)))
	bd = base.I32_wrap_i64(aP)
	b8 = fq
	goto y
z:
	b9 = Q & 1
	ae = base.B2i32(b9 == 0)
	aR = b9
	goto A
B:
	if ae != 0 {
		br = ae
		aT = Q
		cc = aR
		goto F
	}
	al = Q >> 1
	aS = al + 1073741824
	be = base.B2i32(2147483647 < uint64(aS))
	if be != 0 {
		ay = be
		W = al
		am = aS
		goto C
	}
	bf = 1
	K = base.I32_wrap_i64(al)<<(uint(bf)%32) | bf
	an = al
	ao = aS
	goto l
D:
	bg = 0
	dk = m.G1
	if dk == 2 {
		goto aH
	}
	F = W
	bh = bg
	ca = 0
aI:
	dq = m.G1
	if dq == 2 {
		goto aJ
	}
	bi = bg
aK:
	dx = m.G1
	if dx == 0 {
		goto aL
	}
	af = bh
	o = ca
aM:
	dz = m.G1
	bk = 0
	if base.B2i32(dz == bk)|base.B2i32(bi == bk) != 0 {
		goto aN
	}
	i = af
aO:
	dC = m.G1
	if dC == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = 1
	dO = m.G1
	if dO == bq {
		z = u
		A = ay
		B = f
		I = W
		J = am
		C = bq
		goto a
	}
	aC = aB
	goto E
aH:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(do)))
	fr = *(*int64)(unsafe.Add(a, uint32(az)))
	fs = *(*int64)(unsafe.Add(a, uint32(az)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(az)+8))
	F = fr
	bh = dp
	ca = fs
	goto aI
aQ:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = F
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(aA)+12)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	aB = 0
	goto h
aJ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bi = dw
	goto aK
aL:
	if !(uint64(F+1073741824) <= 2147483647) {
		cb = F >> 63
		dy = *(*int32)(unsafe.Add(a, _consts[8]))
		af = dy
		o = cb ^ F - cb
		goto aM
	}
	bj = 1
	aB = base.I32_wrap_i64(F)<<(uint(bj)%32) | bj
	goto h
aN:
	bl = 1
	m.StepsLeft = c - 1
	dA = Fn3245(m, af, 2, bl)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == bl {
		goto aQ
	}
	i = dA
	goto aO
aP:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm&16384 != 0 {
		goto aR
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dD))) = o
	if 4294967296 <= uint64(o) {
		goto aS
	}
	bp = base.B2i32(base.I32_wrap_i64(o) != 0)
aT:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bp
aU:
	if F < 0 {
		goto aV
	}
aW:
	aB = i
	goto h
aR:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = o
	if base.I32_wrap_i64(o) != 0 {
		goto aX
	}
	bn = 0
aY:
	if 4294967296 <= uint64(o) {
		goto aZ
	}
	bo = bn
a0:
	*(*int32)(unsafe.Add(a, uint32(i))) = bm&-16744449 | bo
	goto aU
aX:
	bn = 32768
	goto aY
aZ:
	bo = 65536
	goto a0
aS:
	bp = 2
	goto aT
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dE & -8193
	goto aW
G:
	bs = br
	goto H
I:
	L = f
	goto J
K:
	if L != 0 {
		g = u
		v = K
		Y = an
		Z = ao
		goto O
	}
	bt = 1
	aD = K >> (uint(bt) % 32)
	ap = base.I64_extend_i32_s(aD) * base.I64_extend_i32_s(u>>(uint(bt)%32))
	aU = ap + 1073741824
	bu = base.B2i32(2147483647 < uint64(aU))
	if bu != 0 {
		aE = bu
		ag = aD
		X = ap
		aq = aU
		goto L
	}
	bv = 1
	P = base.I32_wrap_i64(ap)<<(uint(bv)%32) | bv
	T = aD
	U = L
	aa = ap
	ab = aU
	goto d
M:
	bw = 0
	dU = m.G1
	if dU == 2 {
		goto a1
	}
	G = X
	bx = bw
	cd = 0
a2:
	d0 = m.G1
	if d0 == 2 {
		goto a3
	}
	by = bw
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	ah = bx
	p = cd
a6:
	d9 = m.G1
	bA = 0
	if base.B2i32(d9 == bA)|base.B2i32(by == bA) != 0 {
		goto a7
	}
	j = ah
a8:
	ec = m.G1
	if ec == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		z = aE
		A = ag
		B = L
		I = X
		J = aq
		C = 2
		goto a
	}
	aI = aH
	goto N
a1:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aF)))
	fu = *(*int64)(unsafe.Add(a, uint32(aF)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	G = ft
	bx = dZ
	cd = fu
	goto a2
ba:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = G
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = p
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	aH = 0
	goto i
a3:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	by = d6
	goto a4
a5:
	if !(uint64(G+1073741824) <= 2147483647) {
		ce = G >> 63
		d8 = *(*int32)(unsafe.Add(a, _consts[8]))
		ah = d8
		p = ce ^ G - ce
		goto a6
	}
	bz = 1
	aH = base.I32_wrap_i64(G)<<(uint(bz)%32) | bz
	goto i
a7:
	bB = 1
	m.StepsLeft = c - 1
	ea = Fn3245(m, ah, 2, bB)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == bB {
		goto ba
	}
	j = ea
	goto a8
a9:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC&16384 != 0 {
		goto bb
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(ed))) = p
	if 4294967296 <= uint64(p) {
		goto bc
	}
	bF = base.B2i32(base.I32_wrap_i64(p) != 0)
bd:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bF
be:
	if G < 0 {
		goto bf
	}
bg:
	aH = j
	goto i
bb:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = p
	if base.I32_wrap_i64(p) != 0 {
		goto bh
	}
	bD = 0
bi:
	if 4294967296 <= uint64(p) {
		goto bj
	}
	bE = bD
bk:
	*(*int32)(unsafe.Add(a, uint32(j))) = bC&-16744449 | bE
	goto be
bh:
	bD = 32768
	goto bi
bj:
	bE = 65536
	goto bk
bc:
	bF = 2
	goto bd
bf:
	ee = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ee & -8193
	goto bg
P:
	N = L
	goto Q
R:
	if N != 0 {
		O = g
		goto e
	}
	if g&3 != 0 {
		O = g
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if es&31 != 10 {
		O = g
		goto e
	}
	goto S
T:
	m.StepsLeft = c - 1
	eu = Fn3308(m, g, v)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		z = g
		A = v
		B = N
		I = Y
		J = Z
		C = 3
		goto a
	}
	aJ = eu
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	goto W
X:
	bG = 1
	m.StepsLeft = c - 1
	ez = Fn8618(m, O, 42, bG, S)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == bG {
		z = O
		A = v
		B = N
		I = Y
		J = Z
		C = 4
		goto a
	}
	bH = ez
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn8214(m, R, P)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		z = P
		A = T
		B = U
		I = aa
		J = ab
		C = 5
		goto a
	}
	goto aa
ab:
	cf = 1
	aV = q >> (uint(cf) % 64) * (r >> (uint(cf) % 64))
	bI = base.B2i32(aV - -4611686018427387904 < 0)
	if bI != 0 {
		aK = bI
		aW = aV
		goto ac
	}
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(R))) = aV<<(uint(cg)%64) | cg
	goto f
ad:
	bJ = 0
	eG = m.G1
	if eG == 2 {
		goto bl
	}
	H = aW
	bK = bJ
	ch = 0
bm:
	eM = m.G1
	if eM == 2 {
		goto bn
	}
	bL = bJ
bo:
	eT = m.G1
	if eT == 0 {
		goto bp
	}
	ai = bK
	s = ch
bq:
	eV = m.G1
	bN = 0
	if base.B2i32(eV == bN)|base.B2i32(bL == bN) != 0 {
		goto br
	}
	k = ai
bs:
	eY = m.G1
	if eY == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fa = m.G1
	if fa == 1 {
		z = aK
		A = x
		B = y
		I = aW
		J = r
		C = 6
		goto a
	}
	bT = aN
	goto ae
bl:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eK)))
	fv = *(*int64)(unsafe.Add(a, uint32(aL)))
	fw = *(*int64)(unsafe.Add(a, uint32(aL)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	H = fv
	bK = eL
	ch = fw
	goto bm
bu:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = H
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = s
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aN = 0
	goto j
bn:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bL = eS
	goto bo
bp:
	if !(uint64(H+1073741824) <= 2147483647) {
		ci = H >> 63
		eU = *(*int32)(unsafe.Add(a, _consts[8]))
		ai = eU
		s = ci ^ H - ci
		goto bq
	}
	bM = 1
	aN = base.I32_wrap_i64(H)<<(uint(bM)%32) | bM
	goto j
br:
	bO = 1
	m.StepsLeft = c - 1
	eW = Fn3245(m, ai, 2, bO)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == bO {
		goto bu
	}
	k = eW
	goto bs
bt:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if bP&16384 != 0 {
		goto bv
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = s
	if 4294967296 <= uint64(s) {
		goto bw
	}
	bS = base.B2i32(base.I32_wrap_i64(s) != 0)
bx:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bS
by:
	if H < 0 {
		goto bz
	}
bA:
	aN = k
	goto j
bv:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = s
	if base.I32_wrap_i64(s) != 0 {
		goto bB
	}
	bQ = 0
bC:
	if 4294967296 <= uint64(s) {
		goto bD
	}
	bR = bQ
bE:
	*(*int32)(unsafe.Add(a, uint32(k))) = bP&-16744449 | bR
	goto by
bB:
	bQ = 32768
	goto bC
bD:
	bR = 65536
	goto bE
bw:
	bS = 2
	goto bx
bz:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e0 & -8193
	goto bA
af:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(bT)
	goto f
ag:
	m.G0 = S + 16
	goto ah
}
func Fn8471(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aN, aO, aP, aQ, aR, p, aS, aT, aU, aV, aW, b, V, W, X int32
	var Y, aX, aY, aZ, a0, a1, a2, a3, k, a4, a5, Z, aa, ab, e, g int32
	var h, i, a6, B, a7, a8, ac, a9, I, J, ad, ae, af, ba, ag, ah int32
	var bb, K, ai, aj, bc, bd, ak, al, am, L, be, an, bf, bg, N, bh int32
	var ao, bi, bj, ap, bk, bl, aq, bm, ar, l, q, bn, as, bo, at, C int32
	var bp, j, au, r, bq, av, br, bs, D, s, n, bt, bu, aw, bv, O int32
	var bw, bx, ax, ay, az, P, by, bz, bA, E, t, u, bB, bC, v, bD int32
	var bE, Q, bF, bG, bH, bI, bJ, aA, bK, bL, aB, aC, bM, bN, bO, bP int32
	var bQ, bR, bS, aD, bT, bU, aE, bV, F, G, bW, bX, aF, H, bY, aG int32
	var bZ, b0, aH, R, b1, b2, b3, b4, b5, b6, b7, aI, b8, b9, ca, aJ int32
	var cb, f, cc, cd, ce, cf, cg, ch, aK, S, T, ci, cj, aL, d, ck int32
	var w, x, y, z, cl, cm, cn, co, cp, cq, A, cr, cs, ct int32
	var U, aM int64
	o = 0
	aN = m.G1
	if aN == 2 {
		goto m
	}
	b = l0
	V = o
	W = o
	X = o
	Y = o
n:
	aX = m.G1
	if aX == 2 {
		goto o
	}
	k = o
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	e = V
	g = W
	h = X
	i = Y
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	L = e
t:
	be = m.G1
	an = 0
	if base.B2i32(be == an)|base.B2i32(k == an) != 0 {
		goto u
	}
	N = L
v:
	bh = m.G1
	if bh == 0 {
		d = N
		goto a
	}
	ao = N
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	ap = ao
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	aq = ap
A:
	bm = m.G1
	if bm != 0 {
		goto B
	}
	ar = b & 3
C:
	l = aq
	q = ar
e:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	D = l
	s = q
	n = i
E:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	O = D
G:
	bw = m.G1
	if bw == 0 {
		goto H
	}
	P = O
I:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	E = P
	t = s
	u = n
f:
	bB = m.G1
	if bB == 0 {
		goto M
	}
	v = E
N:
	bD = m.G1
	if bD|v == 0 {
		S = v
		T = b + 16
		goto g
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
	f = v
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
	aK = b
T:
	S = f
	T = aK
g:
	ci = m.G1
	if ci == 0 {
		goto U
	}
	aL = S
V:
	d = aL
a:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = aS
	V = aW
	W = aT
	X = aU
	Y = aV
	goto n
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = z
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 20
	m.StepsLeft = c
	return 0
o:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	k = a3
	goto p
q:
	a5 = m.G0
	Z = a5 - 16
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = aa & 31
	e = aa
	g = ab - 1
	h = Z
	i = ab
	goto r
s:
	switch g {
	case 0:
		goto X
	case 1, 2:
	default:
		aq = e
		goto A
	case 8:
		ap = e
		goto y
	case 11:
		ao = e
		goto w
	case 25:
		goto Y
	}
	U = *(*int64)(unsafe.Add(a, uint32(b+80)))
	if U == 0 {
		goto Z
	}
	bb = m.G0
	K = bb - 16
	m.G0 = K
	ai = *(*int32)(unsafe.Add(a, _consts[55]))
	if ai != 0 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aj
	bc = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	ak = bd
ab:
	aM = *(*int64)(unsafe.Add(a, uint32(ak+8)))
	m.G0 = K + 16
	al = base.B2i32(U == aM)
	if U == aM {
		E = al
		t = g
		u = i
		goto f
	}
	am = al
ac:
	L = am
	goto t
X:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if a7&96 == 0 {
		goto ad
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = a8
	goto a
Y:
	B = b & 3
	if b == 0 {
		l = e
		q = B
		goto e
	}
	if B != 0 {
		l = e
		q = B
		goto e
	}
	if e&127007 != 53274 {
		l = e
		q = B
		goto e
	}
	d = b
	goto a
ad:
	d = b
	goto a
Z:
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	if ac != 0 {
		E = ac
		t = g
		u = i
		goto f
	}
	a9 = m.G0
	I = 16
	J = a9 - I
	m.G0 = J
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae+I)))
	ag = *(*int32)(unsafe.Add(a, uint32(ba+32)))
	m.G0 = J + I
	ah = base.B2i32(base.B2i32(ag == af) == 0)
	if base.B2i32(ag == af) == 0 {
		am = ah
		goto ac
	}
	E = ah
	t = g
	u = i
	goto f
aa:
	ak = ai
	goto ab
u:
	m.StepsLeft = c - 1
	bf = Fn8472(m, b)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		w = L
		x = g
		y = i
		z = 0
		goto b
	}
	N = bf
	goto v
x:
	bj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = bj
	goto a
z:
	bl = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = bl
	goto a
B:
	ar = g
	goto C
D:
	if b == 0 {
		goto c
	}
	if q != 0 {
		goto c
	}
	if i != 26 {
		goto c
	}
	if l&127002 == 53274 {
		goto c
	}
	if l&131072 != 0 {
		goto ae
	}
	as = 1610612736
af:
	at = as
ag:
	if at&67633151 == 0 {
		goto ah
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	bp = *(*int32)(unsafe.Add(a, uint32(C+92)))
	if bp != b {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(C+96)))
	if j == 10 {
		goto h
	}
	if j == 0 {
		goto i
	}
	if j&3 != 0 {
		goto i
	}
	r = j + 4
d:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if bq == b {
		d = j
		goto a
	}
h:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	br = *(*int32)(unsafe.Add(a, _consts[55]))
	if br != av {
	}
	bs = *(*int32)(unsafe.Add(a, _consts[81]))
	D = bs
	s = h + 12
	n = C
	goto E
c:
	bo = *(*int32)(unsafe.Add(a, uint32(b+8)))
	at = bo
	goto ag
ae:
	as = 1879048193
	goto af
ah:
	d = 0
	goto a
i:
	switch j {
	case 0:
		r = 18723716
		goto d
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if j&1 != 0 {
		goto ak
	}
	au = 18725212
al:
	r = au
	goto d
aj:
	r = 18723712
	goto d
ai:
	r = 18723708
	goto d
ak:
	au = 18723644
	goto al
F:
	m.StepsLeft = c - 1
	bu = Fn7457(m, D, b, s)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bv = m.G1
	if bv == aw {
		w = D
		x = s
		y = n
		z = aw
		goto b
	}
	O = bu
	goto G
H:
	bx = *(*int32)(unsafe.Add(a, _consts[55]))
	if bx != 0 {
	}
	ax = 0
	ay = base.B2i32(O == ax)
	if ay != ax {
		P = ay
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(n+92))) = b
	*(*int32)(unsafe.Add(a, uint32(n+96))) = az
	d = az
	goto a
J:
	m.StepsLeft = c - 1
	Fn4006(m, 16850478, 0)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		w = P
		x = s
		y = n
		z = 2
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	v = base.B2i32(bC&64 == 0)
	goto N
O:
	Q = 0
	bF = m.G1
	if bF == 2 {
		goto am
	}
	aB = Q
	aC = Q
an:
	bM = m.G1
	if bM == 2 {
		goto ao
	}
	aD = Q
ap:
	bT = m.G1
	if bT == 0 {
		goto aq
	}
	F = aB
	G = aC
ar:
	bW = m.G1
	if bW == 0 {
		goto as
	}
	H = F
at:
	bY = m.G1
	aG = 0
	if base.B2i32(bY == aG)|base.B2i32(aD == aG) != 0 {
		goto au
	}
	aH = H
av:
	R = aH
j:
	b1 = m.G1
	if b1 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cb = m.G1
	if cb == 1 {
		w = v
		x = t
		y = u
		z = 3
		goto b
	}
	f = aJ
	goto P
am:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = bK
	aC = bL
	goto an
ax:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = H
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = G
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	aJ = 0
	goto k
ao:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aD = bS
	goto ap
aq:
	bU = m.G0
	aE = bU - 16
	m.G0 = aE
	bV = *(*int32)(unsafe.Add(a, _consts[82]))
	F = bV
	G = aE
	goto ar
as:
	if F == 0 {
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, _consts[83]))
	if bX == 0 {
		R = F
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aF
	H = aF
	goto at
ay:
	R = 18707840
	goto j
au:
	m.StepsLeft = c - 1
	bZ = Fn8858(m, H)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ax
	}
	aH = bZ
	goto av
aw:
	m.G0 = G + 16
	aJ = R
	goto k
Q:
	if f == 0 {
		goto l
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if cd != 0 {
		goto l
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if ce == 0 {
		S = f
		T = b + 16
		goto g
	}
l:
	goto R
S:
	m.StepsLeft = c - 1
	cg = Fn3385(m, b, f)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		w = f
		x = t
		y = u
		z = 4
		goto b
	}
	aK = cg
	goto T
U:
	cj = *(*int32)(unsafe.Add(a, uint32(T+8)))
	aL = cj
	goto V
W:
	m.G0 = h + 16
	m.StepsLeft = c
	return d
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, dd, de, df, dg, dh, k, di, dj, dk, dl, dm, dn, T, U, V int32
	var D, bw, bx, do, dp, dq, dr, ds, dt, du, i, dv, by, bz, l, aS int32
	var dw, bA, dx, dy, E, dz, aT, dA, dB, W, aU, dC, aV, F, d, dD int32
	var X, dE, dF, dG, dH, dI, Y, dJ, dK, dL, dM, e, n, G, bB, dN int32
	var dO, dP, dQ, dR, dS, dT, aW, dU, o, dV, dW, bC, bD, bE, Z, aa int32
	var dX, aX, bF, dY, bG, dZ, d0, d1, bH, d2, bI, ab, ac, d3, d4, aY int32
	var d5, bJ, d6, d7, bK, bL, bM, bN, d8, d9, ea, eb, ec, ed, ad, ee int32
	var ef, eg, bO, bP, eh, aZ, ei, ej, ae, ek, af, el, em, en, eo, ep int32
	var ag, eq, er, es, et, f, p, H, bQ, eu, ev, ew, ex, ey, ez, eA int32
	var a0, eB, q, eC, eD, bR, bS, bT, ah, ai, eE, a1, bU, eF, bV, eG int32
	var eH, eI, bW, eJ, bX, aj, ak, eK, eL, a2, eM, bY, eN, eO, bZ, b0 int32
	var b1, b2, eP, eQ, eR, eS, eT, eU, al, eV, eW, eX, b3, eY, c, eZ int32
	var e0, b4, b5, e1, e2, a3, am, r, e3, e4, e5, e6, e7, e8, a4, e9 int32
	var fa, fb, b6, s, I, fc, fd, fe, ff, fg, fh, fi, J, fj, fk, an int32
	var fl, fm, a5, a6, b7, b8, b9, fn, ca, fo, cb, cc, ao, fp, cd, ap int32
	var fq, fr, fs, ft, fu, aq, fv, fw, fx, fy, ar, a7, a8, a9, fz, fA int32
	var fB, fC, fD, fE, fF, ba, fG, fH, as, fI, ce, cf, fJ, fK, K, fL int32
	var fM, fN, fO, bb, bc, bd, fP, fQ, cg, fR, ch, fS, ci, cj, ck, cl int32
	var cm, fT, fU, fV, fW, fX, fY, at, fZ, f0, f1, cn, f2, au, f3, f4 int32
	var co, f5, be, f6, av, t, f7, bf, f8, f9, ga, gb, gc, cp, gd, ge int32
	var cq, cr, gf, gg, gh, gi, gj, gk, gl, cs, gm, gn, ct, gp, aw, ax int32
	var gq, gr, cu, ay, gs, cv, gt, gu, cw, bg, gv, gw, gx, gy, gz, gA int32
	var gB, cx, gC, gD, gE, cy, gF, bh, gG, gH, gI, cz, gJ, az, aA, aB int32
	var gK, gL, gM, gN, gO, gP, bi, gQ, gR, gS, bj, gT, bk, gU, aC, gV int32
	var gW, cA, L, cB, cC, gX, aD, gY, gZ, g0, g1, g2, bl, g3, g4, g5 int32
	var g, N, cD, g6, g7, g8, g9, ha, hb, hc, bm, hd, u, he, hf, cE int32
	var cF, cG, aE, aF, hg, bn, cH, hh, cI, hi, hj, hk, cJ, hl, cK, cL int32
	var aG, aH, hm, cM, hn, ho, cN, cO, cP, hp, hq, hr, hs, ht, hu, bo int32
	var hv, hw, hx, cQ, hy, aI, hz, cR, hA, aJ, aK, hB, O, hC, hD, hE int32
	var hF, hG, P, hH, hI, hJ, hK, h, Q, cS, cT, hL, hM, hN, hO, hP int32
	var hQ, hR, bp, hS, hT, bq, cU, br, v, bs, hU, hV, cV, cW, cX, aL int32
	var aM, hW, bt, cY, hX, cZ, hY, hZ, h0, c0, h1, c1, c2, aN, aO, h2 int32
	var c3, h3, h4, c4, c5, c6, h5, h6, h7, h8, h9, ia, R, ib, ic, id int32
	var c7, ie, c8, ig, bu, ih, aP, c9, da, bv, ii, db, w, ij, x, y int32
	var z, A, B, ik, il, im, in, io, ip, C, iq, ir, is int32
	var it, iu, iv, iw, S, ix, aQ, iy, aR, dc int64
	j = 0
	dd = m.G1
	if dd == 2 {
		goto x
	}
	T = l0
	U = l1
	V = l2
	D = j
	bw = j
	bx = j
y:
	do = m.G1
	if do == 2 {
		goto z
	}
	i = j
A:
	dv = m.G1
	if dv == 0 {
		goto B
	}
	l = bw
	aS = bx
C:
	dw = m.G1
	bA = 0
	if base.B2i32(dw == bA)|base.B2i32(i == bA) != 0 {
		goto D
	}
	E = T
E:
	dz = m.G1
	if dz != 0 {
		goto F
	}
	aT = base.B2i32(E == 0)
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
	aV = E
	F = aT
	d = aS
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	aZ = aV
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	ae = aZ
M:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
	c = ae
O:
	eZ = m.G1
	if eZ == 0 {
		goto P
	}
	am = F
	r = D
Q:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	bk = am
S:
	gU = m.G1
	if gU != 0 {
		goto T
	}
	aC = base.B2i32(bk == 0)
U:
	gV = m.G1
	gW = m.G1
	if gW != 0 {
		goto V
	}
	if aC != 0 {
		bv = aC
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	L = cA
	cB = base.B2i32(cA == 2)
W:
	if cB != 0 {
		goto X
	}
	cC = 1
Y:
	if cC == 0 {
		bu = L
		goto j
	}
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	aI = L
aa:
	hz = m.G1
	if hz == 0 {
		goto ab
	}
	aJ = c
	aK = aI
ac:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(i == 5) != 0 {
		goto ad
	}
	c8 = aJ
ae:
	ig = m.G1
	if c8|ig == 0 {
		bv = aK
		goto i
	}
	bu = aK
j:
	ih = m.G1
	if ih == 0 {
		goto af
	}
	da = bu
ag:
	bv = da
i:
	ii = m.G1
	if ii != 0 {
		goto ah
	}
	db = d
ai:
	w = db
b:
	ij = m.G1
	if ij == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 24
	dh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = di
	U = dn
	V = dj
	D = dk
	bw = dl
	bx = dm
	goto y
a:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = B
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = A
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 24
	m.StepsLeft = b
	return 0
z:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	i = du
	goto A
B:
	by = m.G0
	bz = by - 16
	m.G0 = bz
	l = bz
	aS = by
	goto C
D:
	m.StepsLeft = b - 1
	dx = Fn8515(m, T, U)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		x = T
		y = U
		z = D
		A = aS
		B = 0
		goto a
	}
	E = dx
	goto E
F:
	aT = U
	goto G
H:
	if aT == 0 {
		goto ak
	}
al:
	w = 0
	goto b
am:
	W = 0
	aU = *(*int32)(unsafe.Add(a, uint32(E+12)))
	dC = base.B2i32(aU == W)
	if aU == W {
		w = W
		goto b
	}
	aV = dC
	F = W
	d = aU
	goto I
ak:
	dB = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dB == 10 {
		goto am
	}
	goto al
J:
	X = 0
	dE = m.G1
	if dE == 2 {
		goto an
	}
	e = d
	n = 18087352
	G = X
	bB = X
ao:
	dN = m.G1
	if dN == 2 {
		goto ap
	}
	aW = X
aq:
	dU = m.G1
	if dU != 0 {
		goto ar
	}
	o = base.B2i32(e == 0)
as:
	dV = m.G1
	if dV == 0 {
		goto at
	}
	bE = X
	Z = G
	aa = o
au:
	dX = m.G1
	if dX == 0 {
		goto av
	}
aw:
	dY = m.G1
	bG = 0
	if base.B2i32(dY == bG)|base.B2i32(aW == bG) != 0 {
		goto ax
	}
ay:
	d0 = m.G1
	if d0 == 0 {
		goto az
	}
aA:
	d1 = m.G1
	if d1 == 0 {
		goto aB
	}
	ab = Z
	ac = aa
d:
	d3 = m.G1
	if d3 == 0 {
		goto aC
	}
	aY = n
aD:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aW == 1) != 0 {
		goto aE
	}
aF:
	d7 = m.G1
	if d7 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bP = 1
	eh = m.G1
	if eh == bP {
		x = aV
		y = F
		z = D
		A = d
		B = bP
		goto a
	}
	aZ = bO
	goto K
an:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	dK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	e = dJ
	n = dK
	G = dM
	bB = dL
	goto ao
l:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bN
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bL
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bO = 0
	goto k
ap:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aW = dT
	goto aq
ar:
	o = bB
	goto as
at:
	if o != 0 {
		ab = G
		ac = o
		goto d
	}
	if e&3 != 0 {
		ab = G
		ac = o
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if dW&31 != 12 {
		ab = G
		ac = o
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bD = bC & -2
	bE = bD
	Z = bC
	aa = bD
	goto au
av:
	aX = bE
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == aX {
		goto aA
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if bF != 0 {
		aX = bF
		goto aH
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4012(m, aa, n)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bK = n
		bL = Z
		bM = aa
		bN = 0
		goto l
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bH = e + 20
	if Z&1 != 0 {
		goto aI
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = d2
aJ:
	bO = bI
	goto k
aI:
	bI = bH
	goto aJ
aC:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = d4
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4013(m, e, aY)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	d6 = m.G1
	if d6 == bJ {
		bK = aY
		bL = ab
		bM = ac
		bN = bJ
		goto l
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ej = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	ae = ej
	goto M
N:
	af = 0
	el = m.G1
	if el == 2 {
		goto aK
	}
	f = ae
	p = 18087416
	H = af
	bQ = af
aL:
	eu = m.G1
	if eu == 2 {
		goto aM
	}
	a0 = af
aN:
	eB = m.G1
	if eB != 0 {
		goto aO
	}
	q = base.B2i32(f == 0)
aP:
	eC = m.G1
	if eC == 0 {
		goto aQ
	}
	bT = af
	ah = H
	ai = q
aR:
	eE = m.G1
	if eE == 0 {
		goto aS
	}
aT:
	eF = m.G1
	bV = 0
	if base.B2i32(eF == bV)|base.B2i32(a0 == bV) != 0 {
		goto aU
	}
aV:
	eH = m.G1
	if eH == 0 {
		goto aW
	}
aX:
	eI = m.G1
	if eI == 0 {
		goto aY
	}
	aj = ah
	ak = ai
e:
	eK = m.G1
	if eK == 0 {
		goto aZ
	}
	a2 = p
a0:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(a0 == 1) != 0 {
		goto a1
	}
a2:
	eO = m.G1
	if eO == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eY = m.G1
	if eY == 1 {
		x = ae
		y = F
		z = D
		A = d
		B = 2
		goto a
	}
	c = b3
	goto O
aK:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	f = eq
	p = er
	H = et
	bQ = es
	goto aL
n:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = b2
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(al))) = f
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 16
	b3 = 0
	goto m
aM:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a0 = eA
	goto aN
aO:
	q = bQ
	goto aP
aQ:
	if q != 0 {
		aj = H
		ak = q
		goto e
	}
	if f&3 != 0 {
		aj = H
		ak = q
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	if eD&31 != 12 {
		aj = H
		ak = q
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bS = bR & -2
	bT = bS
	ah = bR
	ai = bS
	goto aR
aS:
	a1 = bT
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == a1 {
		goto aX
	}
	bU = *(*int32)(unsafe.Add(a, uint32(a1+52)))
	if bU != 0 {
		a1 = bU
		goto a4
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4012(m, ai, p)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bZ = p
		b0 = ah
		b1 = ai
		b2 = 0
		goto n
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bW = f + 20
	if ah&1 != 0 {
		goto a5
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = eJ
a6:
	b3 = bX
	goto m
a5:
	bX = bW
	goto a6
aZ:
	eL = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = eL
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4013(m, f, a2)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eN = m.G1
	if eN == bY {
		bZ = a2
		b0 = aj
		b1 = ak
		b2 = bY
		goto n
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if c == 0 {
		w = F
		goto b
	}
	it = *(*int64)(unsafe.Add(a, uint32(c+8)))
	e0 = *(*int32)(unsafe.Add(a, _consts[56]))
	iu = *(*int64)(unsafe.Add(a, uint32(e0+192)))
	if it != iu {
		goto a7
	}
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = b4 + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	if e1&32 != 0 {
		goto a9
	}
	a3 = b5
ba:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a3
	am = a3
	r = l + 12
	goto Q
a7:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 2
	goto a8
a9:
	e2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	a3 = e2
	goto ba
R:
	e4 = m.G1
	if e4 == 2 {
		goto bb
	}
	b6 = j
	s = am
	I = r
bc:
	fc = m.G1
	if fc == 2 {
		goto bd
	}
	J = j
be:
	fj = m.G1
	if fj == 0 {
		goto bf
	}
	an = b6
bg:
	fl = m.G1
	if fl == 0 {
		goto bh
	}
	ao = an
bi:
	fp = m.G1
	cd = 0
	if base.B2i32(fp == cd)|base.B2i32(J == cd) != 0 {
		goto bj
	}
	au = s
bk:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(J == 1) != 0 {
		goto bl
	}
	be = au
bm:
	f6 = m.G1
	if f6 == 0 {
		bj = be
		goto f
	}
	av = ao
	t = be
o:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(J == 2) != 0 {
		goto bn
	}
	bh = av
bo:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(J == 3) != 0 {
		goto bp
	}
	cz = t
bq:
	gJ = m.G1
	if gJ == 0 {
		bj = cz
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gT = m.G1
	if gT == 1 {
		x = c
		y = am
		z = r
		A = d
		B = 3
		goto a
	}
	bk = bj
	goto S
bb:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 12
	e8 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	fa = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	b6 = fb
	s = e9
	I = fa
	goto bc
c:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = aB
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aA
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = az
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	bj = 0
	goto f
bd:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	J = fi
	goto be
bf:
	fk = *(*int32)(unsafe.Add(a, _consts[55]))
	an = fk
	goto bg
bh:
	if an != 0 {
		av = an
		t = s
		goto o
	}
	fm = m.G0
	a5 = 16
	a6 = fm - a5
	m.G0 = a6
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	fn = *(*int32)(unsafe.Add(a, uint32(b8+a5)))
	ca = *(*int32)(unsafe.Add(a, uint32(fn+32)))
	m.G0 = a6 + a5
	fo = base.B2i32(ca == b9)
	if ca == b9 {
		av = fo
		t = s
		goto o
	}
	cb = 0
	cc = base.B2i32(I == cb)
	if cc == cb {
		goto br
	}
bs:
	ao = cc
	goto bi
br:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto bs
bj:
	ap = 0
	fq = m.G1
	if fq == 2 {
		goto bt
	}
	ar = s
	a7 = ap
	a8 = ap
	a9 = ap
bu:
	fz = m.G1
	if fz == 2 {
		goto bv
	}
	ba = ap
bw:
	fG = m.G1
	if fG == 0 {
		goto bx
	}
	as = ar
by:
	fI = m.G1
	ce = 0
	if base.B2i32(fI == ce)|base.B2i32(ba == ce) != 0 {
		goto bz
	}
bA:
	fK = m.G1
	if fK == 0 {
		goto bB
	}
	K = as
bC:
	fL = m.G1
	if fL == 0 {
		goto bD
	}
	bb = a7
	bc = a8
	bd = a9
bE:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(ba == 1) != 0 {
		goto bF
	}
	ch = K
bG:
	fS = m.G1
	if fS == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f2 = m.G1
	if f2 == 1 {
		az = ao
		aA = s
		aB = 0
		goto c
	}
	au = cn
	goto bk
bt:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 16
	fu = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(aq)))
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = fv
	a7 = fy
	a8 = fw
	a9 = fx
	goto bu
q:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cm
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ci
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cj
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 16
	cn = 0
	goto p
bv:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ba = fF
	goto bw
bx:
	if ar != 0 {
		K = ar
		goto bC
	}
	fH = *(*int32)(unsafe.Add(a, _consts[15]))
	as = fH
	goto by
bz:
	cf = 0
	m.StepsLeft = b - 1
	Fn3986(m, as, 16845204, cf)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		ci = as
		cj = a7
		ck = a8
		cl = a9
		cm = cf
		goto q
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	fM = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	fN = Fn9833(m, K)
	a = m.M
	b = m.StepsLeft
	fO = *(*int32)(unsafe.Add(a, _consts[58]))
	bb = fN
	bc = fO
	bd = fM
	goto bE
bF:
	m.StepsLeft = b - 1
	fQ = Fn7520(m, bd, K, bb, bc)
	a = m.M
	b = m.StepsLeft
	cg = 1
	fR = m.G1
	if fR == cg {
		ci = K
		cj = bb
		ck = bc
		cl = bd
		cm = cg
		goto q
	}
	ch = fQ
	goto bG
bH:
	cn = ch
	goto p
bl:
	m.StepsLeft = b - 1
	f4 = Fn5718(m, au)
	a = m.M
	b = m.StepsLeft
	co = 1
	f5 = m.G1
	if f5 == co {
		az = ao
		aA = au
		aB = co
		goto c
	}
	be = f4
	goto bm
bn:
	bf = 0
	f8 = m.G1
	if f8 == 2 {
		goto bI
	}
	cq = bf
	cr = bf
bJ:
	gf = m.G1
	if gf == 2 {
		goto bK
	}
	cs = bf
bL:
	gm = m.G1
	if gm == 0 {
		goto bM
	}
	aw = cq
	ax = cr
bN:
	gq = m.G1
	if gq == 0 {
		goto bO
	}
	ay = aw
bP:
	gs = m.G1
	cv = 0
	if base.B2i32(gs == cv)|base.B2i32(cs == cv) != 0 {
		goto bQ
	}
	cw = ay
bR:
	bg = cw
r:
	gv = m.G1
	if gv == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gF = m.G1
	if gF == 1 {
		az = av
		aA = t
		aB = 2
		goto c
	}
	bh = cy
	goto bo
bI:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(cp)))
	ge = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = gd
	cr = ge
	goto bJ
bT:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ay
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = ax
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	cy = 0
	goto s
bK:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cs = gl
	goto bL
bM:
	gn = m.G0
	ct = gn - 16
	m.G0 = ct
	gp = *(*int32)(unsafe.Add(a, _consts[82]))
	aw = gp
	ax = ct
	goto bN
bO:
	if aw == 0 {
		goto bU
	}
	gr = *(*int32)(unsafe.Add(a, _consts[83]))
	if gr == 0 {
		bg = aw
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cu
	ay = cu
	goto bP
bU:
	bg = 18707840
	goto r
bQ:
	m.StepsLeft = b - 1
	gt = Fn8858(m, ay)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bT
	}
	cw = gt
	goto bR
bS:
	m.G0 = ax + 16
	cy = bg
	goto s
bp:
	m.StepsLeft = b - 1
	gH = Fn5719(m, bh, t, I)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		az = bh
		aA = t
		aB = 3
		goto c
	}
	cz = gH
	goto bq
T:
	aC = bk
	goto U
V:
	L = aC
	cB = r
	goto W
X:
	cC = gV
	goto Y
Z:
	aD = 0
	gY = m.G1
	if gY == 2 {
		goto bV
	}
	g = L
	N = aD
	cD = aD
bW:
	g6 = m.G1
	if g6 == 2 {
		goto bX
	}
	bm = aD
bY:
	hd = m.G1
	if hd != 0 {
		goto bZ
	}
	u = base.B2i32(g == 0)
b0:
	he = m.G1
	if he == 0 {
		goto b1
	}
	cG = aD
	aE = N
	aF = u
b2:
	hg = m.G1
	if hg == 0 {
		goto b3
	}
b4:
	hh = m.G1
	cI = 0
	if base.B2i32(hh == cI)|base.B2i32(bm == cI) != 0 {
		goto b5
	}
b6:
	hj = m.G1
	if hj == 0 {
		goto b7
	}
b8:
	hk = m.G1
	if hk == 0 {
		goto b9
	}
	aG = aE
	aH = aF
g:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(bm == 1) != 0 {
		goto ca
	}
cb:
	ho = m.G1
	if ho == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hy = m.G1
	if hy == 1 {
		x = c
		y = L
		z = r
		A = d
		B = 4
		goto a
	}
	aI = cQ
	goto aa
bV:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 12
	g2 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	g = g3
	N = g5
	cD = g4
	goto bW
u:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cP
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = g
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cN
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 12
	cQ = 0
	goto t
bX:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	bm = hc
	goto bY
bZ:
	u = cD
	goto b0
b1:
	if u != 0 {
		aG = N
		aH = u
		goto g
	}
	if g&3 != 0 {
		aG = N
		aH = u
		goto g
	}
	hf = *(*int32)(unsafe.Add(a, uint32(g)))
	if hf&31 != 12 {
		aG = N
		aH = u
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cF = cE & -2
	cG = cF
	aE = cE
	aF = cF
	goto b2
b3:
	bn = cG
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 18083216 {
		goto b8
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bn+52)))
	if cH != 0 {
		bn = cH
		goto cd
	}
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn4012(m, aF, 18083216)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		cN = aE
		cO = aF
		cP = 0
		goto u
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	cJ = g + 20
	if aE&1 != 0 {
		goto ce
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = hl
cf:
	iv = *(*int64)(unsafe.Add(a, uint32(cK)))
	if iv == 0 {
		goto cg
	}
	cL = 6
ch:
	cQ = cL
	goto t
ce:
	cK = cJ
	goto cf
cg:
	cL = 0
	goto ch
ca:
	m.StepsLeft = b - 1
	Fn4013(m, g, 16782526)
	a = m.M
	b = m.StepsLeft
	cM = 1
	hn = m.G1
	if hn == cM {
		cN = aG
		cO = aH
		cP = cM
		goto u
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cR = base.B2i32(aI&-3 == 0)
	if aI&-3 == 0 {
		bu = cR
		goto j
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aJ = hA
	aK = cR
	goto ac
ad:
	O = 0
	hC = m.G1
	if hC == 2 {
		goto ci
	}
	h = aJ
	Q = O
	cS = O
	cT = O
	S = 0
cj:
	hL = m.G1
	if hL == 2 {
		goto ck
	}
	bp = O
cl:
	hS = m.G1
	if hS == 0 {
		goto cm
	}
	br = O
	v = cS
	bs = cT
cn:
	hU = m.G1
	if hU == 0 {
		goto co
	}
	cX = br
	aL = Q
	aM = v
	aQ = S
cp:
	hW = m.G1
	if hW == 0 {
		goto cq
	}
cr:
	hX = m.G1
	cZ = 0
	if base.B2i32(hX == cZ)|base.B2i32(bp == cZ) != 0 {
		goto cs
	}
ct:
	hZ = m.G1
	if hZ == 0 {
		goto cu
	}
cv:
	h0 = m.G1
	if h0 == 0 {
		goto cw
	}
	aN = aL
	aO = aM
	aR = aQ
h:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(bp == 1) != 0 {
		goto cx
	}
cy:
	h4 = m.G1
	if h4 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ie = m.G1
	if ie == 1 {
		x = aJ
		y = aK
		z = r
		A = d
		B = 5
		goto a
	}
	c8 = c7
	goto ae
ci:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 24
	hG = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(P)))
	hI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	iw = *(*int64)(unsafe.Add(a, uint32(P)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(P)+20))
	h = hH
	Q = hK
	cS = hI
	cT = hJ
	S = iw
	goto cj
w:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = c6
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = c4
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 24
	c7 = 0
	goto v
ck:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	bp = hR
	goto cl
cm:
	hT = m.G0
	bq = hT - 16
	m.G0 = bq
	cU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cU
	br = cU
	v = base.B2i32(h == 0)
	bs = bq
	goto cn
co:
	if v != 0 {
		aN = Q
		aO = v
		aR = S
		goto h
	}
	if h&3 != 0 {
		aN = Q
		aO = v
		aR = S
		goto h
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)))
	if hV&31 != 12 {
		aN = Q
		aO = v
		aR = S
		goto h
	}
	ix = *(*int64)(unsafe.Add(a, uint32(br+32)))
	cV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cW = cV & -2
	cX = cW
	aL = cV
	aM = cW
	aQ = ix
	goto cp
cq:
	bt = cX
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt == 18083216 {
		goto cv
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	if cY != 0 {
		bt = cY
		goto cA
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4012(m, aM, 18083216)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		c4 = aL
		c5 = aM
		dc = aQ
		c6 = 0
		goto w
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	c0 = h + 20
	if aL&1 != 0 {
		goto cB
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = h1
cC:
	iy = *(*int64)(unsafe.Add(a, uint32(c1)))
	m.G0 = bs + 16
	if aQ == iy {
		goto cD
	}
	c2 = 0
cE:
	c7 = c2
	goto v
cB:
	c1 = c0
	goto cC
cD:
	c2 = 6
	goto cE
cx:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16782526)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	h3 = m.G1
	if h3 == c3 {
		c4 = aN
		c5 = aO
		dc = aR
		c6 = c3
		goto w
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aP = 0
	if V == aP {
		w = aP
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c9 == 0 {
		w = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c9
	da = aP
	goto ag
ah:
	db = bv
	goto ai
aj:
	m.G0 = l + 16
	m.StepsLeft = b
	return w
}
func Fn8624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cj, ck, cl, cm, cn, t, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var d, c, bb, u, v, aL, bc, s, e, cx, cy, cz, cA, cB, cC, cD int32
	var f, cE, cF, bd, cG, ae, E, cH, af, cI, be, L, cJ, cK, cL, cM int32
	var cN, ag, cO, cP, cQ, cR, ah, bf, bg, bh, cS, cT, cU, cV, cW, cX int32
	var cY, bi, cZ, c0, aM, bj, bk, bl, bm, bn, c1, ai, c2, bo, aj, bp int32
	var ak, c3, bq, c4, br, bs, bt, bu, bv, c5, aN, aO, c6, bw, c7, c8 int32
	var c9, da, db, dc, dd, de, al, df, dg, dh, di, bx, dj, by, dk, N int32
	var O, dl, bz, dm, dn, bA, do, g, dp, dq, aP, am, dr, ds, dt, aQ int32
	var an, du, P, dv, dw, dx, dy, dz, Q, dA, dB, dC, dD, dE, h, aR int32
	var R, bB, bC, dF, dG, dH, dI, dJ, dK, dL, ao, dM, dN, bD, H, S int32
	var dO, dP, bE, bF, bG, T, ap, dQ, aS, bH, dR, bI, dS, dT, dU, bJ int32
	var dV, bK, dW, aq, ar, dX, dY, bL, dZ, aT, d0, d1, bM, U, as, at int32
	var d2, d3, d4, aU, aV, aW, aX, d5, d6, d7, d8, d9, ea, V, eb, ec int32
	var ed, bN, ee, W, ef, eg, bO, au, av, i, eh, ei, A, aw, ej, bP int32
	var bQ, aY, ek, aZ, el, em, en, eo, ep, bR, eq, er, bS, bT, es, et int32
	var eu, ev, ew, ex, ey, bU, ez, eA, bV, eB, ax, ay, eC, eD, bW, az int32
	var eE, bX, eF, eG, bY, a0, eH, eI, eJ, eK, eL, eM, eN, bZ, eO, eP int32
	var eQ, b0, eR, w, eS, eT, b1, eU, eV, b2, I, aA, eW, a1, eX, aB int32
	var X, Y, eY, eZ, e0, aC, e1, e2, b3, J, aD, aE, aF, b4, e3, b5 int32
	var Z, aG, B, C, D, e4, b6, e5, aa, aH, e6, ab, b7, b8, a2, e7 int32
	var e8, e9, b9, F, K, fa, fb, aI, fc, fd, fe, x, ff, ca, a3, G int32
	var ac, fg, fh, fi, fj, fk, cb, ad, fl, fm, fn, fo, fp, fq, cc, fr int32
	var fs, aJ, a4, ft, fu, fv, fw, fx, fy, fz, cd, fA, fB, ce, fC, fD int32
	var fE, fF, fG, fH, fI, cf, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var a5, fT, fU, fV, a6, a7, a8, fW, fX, fY, fZ, f0, f1, f2, f3, cg int32
	var f4, f5, f6, f7, f8, f9, ga, gb, a9, gc, gd, ge, gf, ch, gg, gh int32
	var aK, gi, gj, ba, gk, ci, gl, j, k, l, n, o, p, q, r, gm int32
	var gn, gp, gq, gr, gs, y, gt, gu, gv int32
	_ = f4
	z = 0
	cj = m.G1
	if cj == 2 {
		goto s
	}
	d = l0
	c = l1
	bb = z
	u = z
	v = z
	aL = z
	bc = z
	s = z
	e = z
t:
	cx = m.G1
	if cx == 2 {
		goto u
	}
	f = z
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	ae = bb
	E = bc
x:
	cH = m.G1
	if cH == 0 {
		goto y
	}
	af = ae
z:
	cI = m.G1
	be = 0
	if base.B2i32(cI == be)|base.B2i32(f == be) != 0 {
		goto A
	}
B:
	bx = af
C:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	N = bx
	O = aL
E:
	dl = m.G1
	if O != 0 {
		goto F
	}
	bz = 1
G:
	if bz != 0 {
		goto H
	}
	aQ = N
	an = O
I:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	W = aQ
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	bO = u
M:
	au = W
	av = bO
	i = an
c:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	A = au
	aw = av
O:
	ej = m.G1
	if ej == 0 {
		goto P
	}
	aY = aw
Q:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	w = v
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	I = aY
	aA = s
U:
	eW = m.G1
	if eW == 0 {
		goto V
	}
	aB = w
	X = aA
	Y = e
W:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	aC = aB
Y:
	e1 = m.G1
	if e1 == 0 {
		goto Z
	}
	b3 = I
aa:
	J = b3
	aD = aC
	aE = X
	aF = Y
d:
	if J != 0 {
		goto ab
	}
	b4 = A
ac:
	e3 = m.G1
	if e3 != 0 {
		goto ad
	}
	b5 = b4
ae:
	Z = b5
	aG = J
	B = aD
	C = aE
	D = aF
e:
	e4 = m.G1
	if e4 == 0 {
		goto af
	}
	aa = Z
	aH = aG
ag:
	e6 = m.G1
	if e6 == 0 {
		goto ah
	}
	a2 = aH
ai:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	b9 = c
ak:
	F = b9
	K = a2
b:
	fa = m.G1
	if fa == 0 {
		goto al
	}
	aI = aa
am:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	x = aI
ao:
	ff = m.G1
	if ff == 0 {
		goto ap
	}
	G = F
	ac = K
aq:
	fg = m.G1
	if fg == 0 {
		goto ar
	}
as:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
au:
	fj = m.G1
	if fj == 0 {
		goto av
	}
	cb = G
aw:
	ad = cb
i:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
ay:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	ch = x
aB:
	gg = m.G1
	if gg == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 36
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = co
	c = cw
	bb = cp
	u = cq
	v = cr
	aL = cs
	bc = ct
	s = cu
	e = cv
	goto t
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = r
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 36
	m.StepsLeft = b
	return 0
u:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	f = cD
	goto v
w:
	cF = m.G0
	bd = cF - 16
	m.G0 = bd
	cG = *(*int32)(unsafe.Add(a, _consts[55]))
	ae = cG
	E = bd
	goto x
y:
	if ae != 0 {
		bx = ae
		goto C
	}
	af = E + 8
	goto z
A:
	L = 0
	cJ = m.G1
	if cJ == 2 {
		goto aD
	}
	ah = af
	bf = L
	bg = L
	bh = L
aE:
	cS = m.G1
	if cS == 2 {
		goto aF
	}
	bi = L
aG:
	cZ = m.G1
	if cZ == 0 {
		goto aH
	}
	bo = L
	aj = bf
	bp = bg
	ak = bh
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	aO = bp
aK:
	c6 = m.G1
	bw = 0
	if base.B2i32(c6 == bw)|base.B2i32(bi == bw) != 0 {
		goto aL
	}
j:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
k:
	di = m.G1
	if di == 1 {
		j = c
		k = af
		l = u
		n = v
		o = aL
		p = s
		q = e
		r = 0
		goto a
	}
	goto B
aD:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = cO
	bf = cR
	bg = cP
	bh = cQ
	goto aE
aN:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	goto k
aF:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bi = cY
	goto aG
aH:
	c0 = m.G0
	aM = c0 - 16
	m.G0 = aM
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
	bk = *(*int32)(unsafe.Add(a, _consts[55]))
	if bk != 0 {
		ai = bk
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bl
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(bl+28)))
	if bn == bm {
		ai = bm
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	ai = c1
l:
	c2 = *(*int32)(unsafe.Add(a, uint32(bj+44)))
	bo = base.B2i32(ai != c2)
	aj = aM
	bp = ai
	ak = bj
	goto aI
aJ:
	if bo == 0 {
		goto aO
	}
	bs = *(*int32)(unsafe.Add(a, _consts[55]))
	if bs != 0 {
		aN = bs
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bt
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if bv == bu {
		aN = bu
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	aN = c5
m:
	aO = aN
	goto aK
aO:
	bq = ak + 48
	c4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	goto j
aL:
	m.StepsLeft = b - 1
	Fn9079(m, aO, ak, ah)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aN
	}
	goto j
aM:
	m.G0 = aj + 16
	goto k
D:
	by = c + 72
	dk = *(*int32)(unsafe.Add(a, uint32(by)))
	N = by
	O = dk
	goto E
F:
	bz = dl
	goto G
H:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 1) != 0 {
		goto aP
	}
	g = O
aQ:
	dp = m.G1
	if dp == 0 {
		goto aR
	}
	am = N
aS:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 2) != 0 {
		goto aT
	}
aU:
	dt = m.G1
	if dt == 0 {
		au = am
		av = u
		i = g
		goto c
	}
	aQ = am
	an = g
	goto I
aP:
	m.StepsLeft = b - 1
	dn = Fn9136(m)
	a = m.M
	b = m.StepsLeft
	bA = 1
	do = m.G1
	if do == bA {
		j = c
		k = N
		l = u
		n = v
		o = O
		p = s
		q = e
		r = bA
		goto a
	}
	g = dn
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	dq = base.B2i32(g == 0)
	if g == 0 {
		au = dq
		av = u
		i = g
		goto c
	}
	aP = g & 3
	if aP != 0 {
		au = aP
		av = u
		i = g
		goto c
	}
	am = aP
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4460(m, c, g)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		j = c
		k = am
		l = u
		n = v
		o = g
		p = s
		q = e
		r = 2
		goto a
	}
	goto aU
J:
	P = 0
	dv = m.G1
	if dv == 2 {
		goto aV
	}
	h = an
	aR = d
	R = P
	bB = P
	bC = P
aW:
	dF = m.G1
	if dF == 2 {
		goto aX
	}
	ao = P
aY:
	dM = m.G1
	if dM == 0 {
		goto aZ
	}
	H = bB
	S = bC
a0:
	dO = m.G1
	if dO == 0 {
		goto a1
	}
	bG = P
	T = R
	ap = H
a2:
	dQ = m.G1
	if dQ == 0 {
		goto a3
	}
a4:
	dR = m.G1
	bI = 0
	if base.B2i32(dR == bI)|base.B2i32(ao == bI) != 0 {
		goto a5
	}
a6:
	dT = m.G1
	if dT == 0 {
		goto a7
	}
a8:
	dU = m.G1
	if dU == 0 {
		goto a9
	}
	aq = h
	ar = ap
ba:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ao == 1) != 0 {
		goto bb
	}
	aT = aq
bc:
	d0 = m.G1
	if d0 == 0 {
		goto bd
	}
	U = aT
	as = T
	at = ar
f:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ao == 2) != 0 {
		goto be
	}
bf:
	d4 = m.G1
	if d4 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ee = m.G1
	if ee == 1 {
		j = c
		k = aQ
		l = u
		n = v
		o = an
		p = s
		q = e
		r = 3
		goto a
	}
	W = bN
	goto K
aV:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 20
	dz = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	h = dA
	aR = dB
	R = dE
	bB = dC
	bC = dD
	goto aW
g:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aX
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aU
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aV
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 20
	bN = 0
	goto n
aX:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ao = dL
	goto aY
aZ:
	dN = m.G0
	bD = dN - 16
	m.G0 = bD
	H = base.B2i32(h == 0)
	S = bD
	goto a0
a1:
	if H != 0 {
		U = h
		as = R
		at = H
		goto f
	}
	if h&3 != 0 {
		U = h
		as = R
		at = H
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if dP&31 != 12 {
		U = h
		as = R
		at = H
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bF = bE & -2
	bG = bF
	T = bE
	ap = bF
	goto a2
a3:
	aS = bG
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == 18090308 {
		goto a8
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aS+52)))
	if bH != 0 {
		aS = bH
		goto bh
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4012(m, ap, 18090308)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		aU = h
		aV = T
		aW = ap
		aX = 0
		goto g
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bJ = h + 20
	if T&1 != 0 {
		goto bi
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = dV
bj:
	dW = *(*int32)(unsafe.Add(a, uint32(bK)))
	aq = S + 12
	ar = dW
	goto ba
bi:
	bK = bJ
	goto bj
bb:
	m.StepsLeft = b - 1
	dY = Fn7457(m, ar, aR, aq)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dZ = m.G1
	if dZ == bL {
		aU = aq
		aV = T
		aW = ar
		aX = bL
		goto g
	}
	aT = dY
	goto bc
bd:
	d1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.G0 = S + 16
	if aT != 0 {
		goto bk
	}
	bM = 10
bl:
	bN = bM
	goto n
bk:
	bM = d1
	goto bl
be:
	m.StepsLeft = b - 1
	Fn4013(m, U, 16834180)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		aU = U
		aV = as
		aW = at
		aX = 2
		goto g
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	eg = base.B2i32(W != 10)
	if W != 10 {
		ch = W
		goto aB
	}
	bO = eg
	goto M
N:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	A = d + 16
	aw = base.B2i32(ei&1 == 0)
	goto O
P:
	if aw != 0 {
		Z = A
		aG = aw
		B = v
		C = s
		D = e
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+96)))
	bQ = base.B2i32(bP == 0)
	if bP == 0 {
		Z = A
		aG = bQ
		B = v
		C = s
		D = e
		goto e
	}
	aY = bQ
	goto Q
R:
	aZ = 0
	el = m.G1
	if el == 2 {
		goto bm
	}
	bS = aZ
	bT = aZ
bn:
	es = m.G1
	if es == 2 {
		goto bo
	}
	bU = aZ
bp:
	ez = m.G1
	if ez == 0 {
		goto bq
	}
	ax = bS
	ay = bT
br:
	eC = m.G1
	if eC == 0 {
		goto bs
	}
	az = ax
bt:
	eE = m.G1
	bX = 0
	if base.B2i32(eE == bX)|base.B2i32(bU == bX) != 0 {
		goto bu
	}
	bY = az
bv:
	a0 = bY
o:
	eH = m.G1
	if eH == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eR = m.G1
	if eR == 1 {
		j = c
		k = A
		l = aY
		n = v
		o = i
		p = s
		q = e
		r = 4
		goto a
	}
	w = b0
	goto S
bm:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(bR)))
	er = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bS = eq
	bT = er
	goto bn
bx:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ay
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	b0 = 0
	goto p
bo:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bU = ey
	goto bp
bq:
	eA = m.G0
	bV = eA - 16
	m.G0 = bV
	eB = *(*int32)(unsafe.Add(a, _consts[82]))
	ax = eB
	ay = bV
	goto br
bs:
	if ax == 0 {
		goto by
	}
	eD = *(*int32)(unsafe.Add(a, _consts[83]))
	if eD == 0 {
		a0 = ax
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bW
	az = bW
	goto bt
by:
	a0 = 18707840
	goto o
bu:
	m.StepsLeft = b - 1
	eF = Fn8858(m, az)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bx
	}
	bY = eF
	goto bv
bw:
	m.G0 = ay + 16
	b0 = a0
	goto p
T:
	if w == 0 {
		goto q
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if eT != 0 {
		goto q
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	eU = base.B2i32(b1 != 1)
	if b1 != 1 {
		Z = A
		aG = eU
		B = w
		C = s
		D = e
		goto e
	}
q:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b2 = 0
	I = b2
	aA = base.B2i32(eV&1 == b2)
	goto U
V:
	if aA != 0 {
		J = I
		aD = w
		aE = aA
		aF = e
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a1 == 0 {
		J = I
		aD = w
		aE = a1
		aF = e
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = eX
	X = a1
	Y = E + 12
	goto W
X:
	m.StepsLeft = b - 1
	eZ = Fn7457(m, X, aB, Y)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		j = c
		k = A
		l = I
		n = aB
		o = i
		p = X
		q = Y
		r = 5
		goto a
	}
	aC = eZ
	goto Y
Z:
	if aC == 0 {
		J = I
		aD = aC
		aE = X
		aF = Y
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b3 = e2
	goto aa
ab:
	b4 = J
	goto ac
ad:
	b5 = A
	goto ae
af:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aa = b6
	aH = base.B2i32(e5&31 != 28)
	goto ag
ah:
	if aH != 0 {
		F = c
		K = aH
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if ab == 0 {
		F = c
		K = ab
		goto b
	}
	if ab&3 != 0 {
		F = c
		K = ab
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = base.B2i32(b7&8223 != 8195)
	if b7&8223 != 8195 {
		F = c
		K = b8
		goto b
	}
	a2 = b8
	goto ai
aj:
	m.StepsLeft = b - 1
	e8 = Fn8624(m, aa, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		j = c
		k = aa
		l = a2
		n = B
		o = i
		p = C
		q = D
		r = 6
		goto a
	}
	b9 = e8
	goto ak
al:
	fb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aI = fb
	goto am
an:
	m.StepsLeft = b - 1
	fd = Fn3421(m, aI, F)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		j = F
		k = aI
		l = K
		n = B
		o = i
		p = C
		q = D
		r = 7
		goto a
	}
	x = fd
	goto ao
ap:
	ca = -64
	a3 = *(*int32)(unsafe.Add(a, uint32(d-ca)))
	*(*int32)(unsafe.Add(a, uint32(x-ca))) = a3
	G = a3
	ac = base.B2i32(a3 == 0)
	goto aq
ar:
	if ac != 0 {
		ad = G
		goto i
	}
	if G&3 != 0 {
		ad = G
		goto i
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn4460(m, x, G)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		j = G
		k = x
		l = ac
		n = B
		o = i
		p = C
		q = D
		r = 8
		goto a
	}
	goto au
av:
	fk = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	cb = fk
	goto aw
ax:
	fm = m.G1
	if fm == 2 {
		goto bz
	}
	aJ = ad
	a4 = x
bA:
	ft = m.G1
	if ft == 2 {
		goto bB
	}
	cd = 0
bC:
	fA = m.G1
	if fA == 0 {
		goto bD
	}
bE:
	fB = m.G1
	ce = 0
	if base.B2i32(fB == ce)|base.B2i32(cd == ce) != 0 {
		goto bF
	}
h:
	fM = m.G1
	if fM == 1 {
		j = ad
		k = x
		l = ac
		n = B
		o = i
		p = C
		q = D
		r = 9
		goto a
	}
	goto ay
bz:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(cc)))
	fs = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aJ = fr
	a4 = fs
	goto bA
bG:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = a4
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	goto h
bB:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cd = fz
	goto bC
bD:
	switch aJ {
	case 0, 10:
		goto h
	default:
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn3391(m, aJ, a4)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto bG
	}
	goto h
az:
	fO = m.G1
	if fO == 2 {
		goto bH
	}
	a6 = i
	a7 = d
	a8 = x
bI:
	fW = m.G1
	fX = m.G1
	if fX == 2 {
		goto bJ
	}
	cg = 0
bK:
	if base.B2i32(fW == 0)|base.B2i32(cg == 0) != 0 {
		goto bL
	}
r:
	gf = m.G1
	if gf == 1 {
		j = ad
		k = x
		l = ac
		n = B
		o = i
		p = C
		q = D
		r = 10
		goto a
	}
	goto aA
bH:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 12
	fS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(a5)))
	fU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	a6 = fT
	a7 = fU
	a8 = fV
	goto bI
bM:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 12
	goto r
bJ:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cg = f3
	goto bK
bL:
	m.StepsLeft = b - 1
	f4 = Fn9139(m, a6, a7, a8)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bM
	}
	goto r
aC:
	gh = *(*int32)(unsafe.Add(a, _consts[55]))
	if gh == 0 {
		goto bN
	}
bO:
	m.G0 = E + 16
	m.StepsLeft = b
	return ch
bN:
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
	gi = *(*int32)(unsafe.Add(a, uint32(aK+184)))
	gj = *(*int32)(unsafe.Add(a, uint32(aK+44)))
	if gi == gj {
	}
	ba = aK + 48
	gk = *(*int32)(unsafe.Add(a, uint32(ba)))
	ci = gk - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci
	*(*int32)(unsafe.Add(a, uint32(E+8))) = ci
	gl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if gl == 0 {
		goto bP
	}
bQ:
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(aK+44))) = 0
	goto bQ
}
func Fn8709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bB, bC, bD, bE, bF, e, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, P, aq, j, aI, aJ, aK, aL, aM, aN, aO, bQ, bR, bS, bT, bU int32
	var bV, bW, t, bX, aP, aQ, aR, J, bY, ar, d, as, aS, Q, aT, p int32
	var bZ, aU, b0, b1, aV, at, q, b2, aW, b3, K, R, b4, aX, au, b5 int32
	var b6, b7, b8, b9, S, ca, cb, cc, cd, av, T, aY, aZ, ce, cf, cg int32
	var ch, ci, cj, ck, a0, cl, cm, aw, ax, U, cn, a1, co, cp, a2, cq int32
	var cr, a3, cs, ct, cu, cv, cw, cx, V, cy, cz, cA, a4, cB, c, cC int32
	var cD, a5, u, W, cE, a6, a7, a8, cF, r, cG, a9, ba, bb, X, ay int32
	var cH, cI, bc, cJ, bd, s, f, g, cK, cL, Y, cM, cN, cO, k, cP int32
	var cQ, Z, be, cR, bf, w, x, v, cS, cT, L, bg, bh, cU, aa, l int32
	var cV, az, aA, bi, bj, aB, y, cW, aC, cX, cY, cZ, c0, c1, bk, c2 int32
	var c3, bl, bm, c4, c5, c6, c7, c8, c9, da, bn, db, dc, bo, dd, ab int32
	var ac, de, df, bp, ad, dg, bq, dh, di, br, aD, dj, dk, dl, dm, dn int32
	var do, dp, bs, dq, dr, ds, bt, dt, n, du, dv, bu, dw, bv, z, ae int32
	var dx, af, dy, dz, ag, N, O, dA, dB, dC, ah, dD, dE, bw, ai, aj int32
	var A, ak, bx, dF, by, aE, al, aF, am, an, dG, bz, dH, ao, B, aG int32
	var dI, dJ, dK, ap, dL, aH, bA, dM, h, dN, C, D, E, F, G, H int32
	var I, dO, dP, dQ, dR, dS, dT, i, dU, dV, dW int32
	o = 0
	bB = m.G1
	if bB == 2 {
		goto k
	}
	P = l0
	aq = l1
	j = l2
	aI = o
	aJ = o
	aK = o
	aL = o
	aM = o
	aN = o
	aO = o
l:
	bQ = m.G1
	if bQ == 2 {
		goto m
	}
	t = o
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	aR = aJ
	J = aN
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	ar = aO
r:
	d = aq
	as = aI
	aS = aR
	Q = aK
	aT = aL
	p = aM
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	at = aS
	q = aT
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	K = as
	R = at
w:
	b4 = m.G1
	aX = 0
	if base.B2i32(b4 == aX)|base.B2i32(t == aX) != 0 {
		goto x
	}
	c = R
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	u = K
	W = Q
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	X = u
	ay = W
C:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(t == 1) != 0 {
		goto D
	}
	bd = c
E:
	s = X
	f = bd
	g = ay
b:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	Y = s
G:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 2) != 0 {
		goto H
	}
	k = f
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	w = Y
	x = k
	v = g
d:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	aa = w
	l = x
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	aB = aa
	y = v
N:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(t == 3) != 0 {
		goto O
	}
	n = aB
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	z = q
	ae = p
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	ag = n
	N = y
	O = ae
T:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(t == 4) != 0 {
		goto U
	}
	ah = ag
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	bw = z
X:
	ai = ah
	aj = N
	A = bw
	ak = O
e:
	if A != 0 {
		goto Y
	}
	bx = l + 16
Z:
	dF = m.G1
	if dF != 0 {
		goto aa
	}
	by = bx
ab:
	aE = ai
	al = aj
	aF = A
	am = ak
	an = by
f:
	dG = m.G1
	if dG == 0 {
		goto ac
	}
	ao = d
	B = an
	aG = aF
ad:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(t == 5) != 0 {
		goto ae
	}
	ap = ao
af:
	dL = m.G1
	if dL == 0 {
		goto ag
	}
ah:
	h = B
a:
	dN = m.G1
	if dN == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 40
	bF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = bG
	aq = bP
	j = bH
	aI = bI
	aJ = bJ
	aK = bK
	aL = bL
	aM = bM
	aN = bN
	aO = bO
	goto l
c:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = I
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ar
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 40
	m.StepsLeft = b
	return 0
m:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	t = bW
	goto n
o:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	aR = aP
	J = aQ
	goto p
q:
	if aq != 0 {
		ar = base.B2i32(P == 2)
		goto r
	}
	h = 0
	goto a
t:
	aU = d + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	aV = base.B2i32(b1&15 == 11)
	if aV != 0 {
		at = aV
		q = aU
		goto u
	}
	h = d
	goto a
v:
	if ar != 0 {
		w = as
		x = at
		v = Q
		goto d
	}
	aW = d + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	K = aW
	R = b3
	goto w
x:
	au = 0
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	av = P
	T = R
	aY = au
	aZ = au
ak:
	ce = m.G1
	if ce == 2 {
		goto al
	}
	a0 = au
am:
	cl = m.G1
	if cl == 0 {
		goto an
	}
	ax = aY
	U = aZ
ao:
	cn = m.G1
	a1 = 0
	if base.B2i32(cn == a1)|base.B2i32(a0 == a1) != 0 {
		goto ap
	}
	a2 = T
aq:
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cB = m.G1
	if cB == 1 {
		C = d
		D = K
		E = R
		F = Q
		G = q
		H = p
		I = 0
		goto c
	}
	c = a4
	goto y
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = ca
	T = cb
	aY = cd
	aZ = cc
	goto ak
as:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(V))) = av
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ax
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	a4 = 0
	goto g
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a0 = ck
	goto am
an:
	cm = m.G0
	aw = cm - 16
	m.G0 = aw
	ax = aw + 12
	U = aw
	goto ao
ap:
	m.StepsLeft = b - 1
	co = Fn4752(m, av, T, ax)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto as
	}
	a2 = co
	goto aq
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.G0 = U + 16
	if a2 != 0 {
		goto at
	}
	a3 = 2
au:
	a4 = a3
	goto g
at:
	a3 = cr
	goto au
z:
	cD = base.B2i32(c == 2)
	if c == 2 {
		w = K
		x = c
		v = cD
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	u = a5
	W = base.B2i32(a5 == 0)
	goto A
B:
	if W != 0 {
		s = u
		f = c
		g = W
		goto b
	}
	a6 = u & 3
	if a6 != 0 {
		s = u
		f = c
		g = a6
		goto b
	}
	a7 = base.B2i32(j == 0)
	if j == 0 {
		s = u
		f = c
		g = a7
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	cF = base.B2i32(a8&31 != 3)
	if a8&31 != 3 {
		s = cF
		f = c
		g = a7
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	cG = base.B2i32(r == 0)
	if r == 0 {
		s = r
		f = c
		g = cG
		goto b
	}
	a9 = r & 3
	if a9 != 0 {
		s = r
		f = c
		g = a9
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = base.B2i32(ba&31 != 28)
	if ba&31 != 28 {
		s = r
		f = c
		g = bb
		goto b
	}
	X = r
	ay = bb
	goto C
D:
	m.StepsLeft = b - 1
	cI = Fn8624(m, c, X)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cJ = m.G1
	if cJ == bc {
		C = d
		D = X
		E = c
		F = ay
		G = q
		H = p
		I = bc
		goto c
	}
	bd = cI
	goto E
F:
	cL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Y = cL
	goto G
H:
	m.StepsLeft = b - 1
	cN = Fn8662(m, f, Y, j, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		C = d
		D = Y
		E = f
		F = g
		G = q
		H = p
		I = 2
		goto c
	}
	k = cN
	goto I
J:
	cQ = base.B2i32(k == 0)
	if k == 0 {
		w = cQ
		x = k
		v = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	be = base.B2i32(Z == 0)
	if Z == 0 {
		w = Z
		x = k
		v = be
		goto d
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bf = cR&15 - 7
	switch bf {
	case 0, 4:
		w = bf
		x = k
		v = be
		goto d
	default:
		h = k
		goto a
	}
K:
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	if L == 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(d+16)))
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+2)))
		aa = base.B2i32(cU&1 == 0)
		l = bh
		goto L
	}
	if j == 0 {
		h = L
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bg == 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	h = L
	goto a
M:
	if aa == 0 {
		goto av
	}
	bi = aa
	bj = v
aw:
	aE = bi
	al = bj
	aF = q
	am = p
	an = l + 16
	goto f
ax:
	aB = aA
	y = az
	goto N
av:
	az = l + 96
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		goto ax
	}
	bi = aA
	bj = az
	goto aw
O:
	aC = 0
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	bl = aC
	bm = aC
az:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	bn = aC
aB:
	db = m.G1
	if db == 0 {
		goto aC
	}
	ab = bl
	ac = bm
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
	ad = ab
aF:
	dg = m.G1
	bq = 0
	if base.B2i32(dg == bq)|base.B2i32(bn == bq) != 0 {
		goto aG
	}
	br = ad
aH:
	aD = br
h:
	dj = m.G1
	if dj == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dt = m.G1
	if dt == 1 {
		C = d
		D = aB
		E = l
		F = y
		G = q
		H = p
		I = 3
		goto c
	}
	n = bt
	goto P
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = c2
	bm = c3
	goto az
aJ:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ac
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bt = 0
	goto i
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bn = da
	goto aB
aC:
	dc = m.G0
	bo = dc - 16
	m.G0 = bo
	dd = *(*int32)(unsafe.Add(a, _consts[82]))
	ab = dd
	ac = bo
	goto aD
aE:
	if ab == 0 {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, _consts[83]))
	if df == 0 {
		aD = ab
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bp
	ad = bp
	goto aF
aK:
	aD = 18707840
	goto h
aG:
	m.StepsLeft = b - 1
	dh = Fn8858(m, ad)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aJ
	}
	br = dh
	goto aH
aI:
	m.G0 = ac + 16
	bt = aD
	goto i
Q:
	if n == 0 {
		goto j
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if dv != 0 {
		goto j
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if bu == 0 {
		aE = n
		al = y
		aF = bu
		am = p
		an = l + 16
		goto f
	}
j:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bv = 0
	z = bv
	ae = base.B2i32(dw&1 == bv)
	goto R
S:
	if ae != 0 {
		ai = n
		aj = y
		A = z
		ak = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	dy = base.B2i32(af == 0)
	if af == 0 {
		ai = n
		aj = af
		A = z
		ak = dy
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = dz
	N = af
	O = J + 12
	goto T
U:
	m.StepsLeft = b - 1
	dB = Fn7457(m, N, ag, O)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = d
		D = ag
		E = l
		F = N
		G = z
		H = O
		I = 4
		goto c
	}
	ah = dB
	goto V
W:
	if ah == 0 {
		ai = ah
		aj = N
		A = z
		ak = O
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bw = dE
	goto X
Y:
	bx = A
	goto Z
aa:
	by = l
	goto ab
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bz != 0 {
		dH = *(*int32)(unsafe.Add(a, uint32(d+12)))
		ao = dH
		B = 0
		aG = bz
		goto ad
	}
	h = 0
	goto a
ae:
	m.StepsLeft = b - 1
	dJ = Fn8662(m, aG, ao, j, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		C = ao
		D = aE
		E = B
		F = al
		G = aG
		H = am
		I = 5
		goto c
	}
	ap = dJ
	goto af
ag:
	if ap == 0 {
		h = B
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if aH == 0 {
		h = B
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dM = base.B2i32(bA&15 != 7)
	if bA&15 != 7 {
		d = ap
		as = dM
		aS = B
		Q = al
		aT = aH
		p = am
		goto s
	}
	goto ah
ai:
	m.G0 = J + 16
	m.StepsLeft = b
	return h
}
func Fn8786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var o, c, O, aP, P, aQ, al, aR, p, bK, bL, bM, bN, bO, bP, bQ int32
	var i, bR, am, an, bS, ao, G, j, bT, aS, bU, H, bV, aT, ap, aU int32
	var aV, aW, bW, I, Q, R, S, bX, aX, bY, bZ, aq, b0, k, ar, T int32
	var aY, q, b1, J, aZ, b2, as, K, b3, U, V, W, b4, b5, X, Y int32
	var b6, b7, a0, b8, a1, at, a2, b9, r, s, t, u, v, ca, a3, a4 int32
	var Z, a5, au, aa, cb, ab, a6, a7, cc, cd, a8, av, ce, a9, ac, aw int32
	var ax, ba, ay, bb, bc, l, ad, e, w, az, ae, cf, cg, ch, n, ci int32
	var aA, cj, ck, cl, cm, cn, aB, co, cp, cq, aC, aD, aE, cr, cs, ct int32
	var cu, cv, cw, cx, bd, cy, af, cz, be, cA, cB, bf, cC, cD, cE, cF int32
	var cG, cH, cI, aF, cJ, cK, cL, bg, cM, d, cN, L, cO, ag, aG, bh int32
	var bi, cP, cQ, aH, ah, ai, x, aI, cR, cS, cT, cU, cV, cW, cX, cY int32
	var aj, cZ, c0, c1, c2, c3, c4, c5, bj, c6, c7, c8, bk, c9, da, db int32
	var dc, dd, de, bl, df, dg, dh, di, dj, dk, dl, bm, N, dm, bn, aJ int32
	var bo, bp, dn, bq, do, dp, dq, dr, ds, br, dt, du, aK, bs, dv, dw int32
	var dx, dy, dz, dA, dB, bt, dC, dD, ak, dE, aL, aM, dF, bu, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, bv, dO, dP, dQ, dR, dS, y, z, A, B int32
	var C, D, E, F, dT, dU, dV, dW, dX, dY, g, dZ, d0, d1 int32
	var aN, aO int64
	h = 0
	bw = m.G1
	if bw == 2 {
		goto g
	}
	o = l0
	c = l1
	O = l2
	aP = h
	P = h
	aQ = h
	al = h
	aR = h
	p = h
h:
	bK = m.G1
	if bK == 2 {
		goto i
	}
	i = h
j:
	bR = m.G1
	if bR == 0 {
		goto k
	}
	ao = aP
	G = aQ
	j = aR
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	I = ao
	Q = P
	R = G
	S = al
n:
	bX = m.G1
	aX = 0
	if base.B2i32(bX == aX)|base.B2i32(i == aX) != 0 {
		goto o
	}
	aq = o
p:
	b0 = m.G1
	if b0 == 0 {
		r = aq
		s = I
		t = Q
		u = R
		v = S
		goto b
	}
	k = aq
	ar = I
	T = Q
	aY = R
	q = S
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	U = ar
	V = T
	W = aY
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	X = U
	Y = W
u:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	a1 = X
w:
	at = a1
	a2 = Y
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
z:
	r = k
	s = at
	t = V
	u = a2
	v = q
b:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	l = r
	ad = s
	e = t
	w = u
	az = v
	ae = p
B:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	n = az
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	d = ad
F:
	cN = m.G1
	if cN != 0 {
		goto G
	}
	L = base.B2i32(1073741824 <= uint32(e))
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	ah = c
	ai = e
	x = w
	aI = L
J:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	bn = ah
	aJ = ai
	bo = x
	bp = aI
N:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 5) != 0 {
		goto O
	}
P:
	dS = m.G1
	if dS == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 36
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
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bB
	c = bJ
	O = bC
	aP = bD
	P = bE
	aQ = bF
	al = bG
	aR = bH
	p = bI
	goto h
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = F
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 36
	m.StepsLeft = b
	return 0
i:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	i = bQ
	goto j
k:
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an&4 == 0 {
		ao = an
		G = an & 2
		j = am
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(am+4)))
	m.StepsLeft = b
	return bS
m:
	if G != 0 {
		k = o
		ar = ao
		T = P
		aY = G
		q = al
		goto q
	}
	aS = 4
	bU = *(*int32)(unsafe.Add(a, uint32(j-aS)))
	H = bU & -4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aT = bV & aS
	if aT != 0 {
		r = o
		s = aT
		t = P
		u = G
		v = H
		goto b
	}
	ap = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = ap + 44
	aV = ap + 28
	aW = *(*int32)(unsafe.Add(a, uint32(aU)))
	bW = base.B2i32(H != aW)
	if H != aW {
		ap = aV
		goto R
	}
	I = aV
	Q = aU
	R = bW
	S = H
	goto n
o:
	m.StepsLeft = b - 1
	bY = Fn8786(m, o, I, j)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		y = o
		z = c
		A = I
		B = Q
		C = R
		D = S
		E = p
		F = 0
		goto a
	}
	aq = bY
	goto p
r:
	J = ar & 2147418113
	aZ = base.B2i32(J == 858980353)
	if J == 858980353 {
		r = k
		s = J
		t = T
		u = aZ
		v = q
		goto b
	}
	b2 = base.B2i32(J == 1145307137)
	if J == 1145307137 {
		r = k
		s = b2
		t = T
		u = aZ
		v = q
		goto b
	}
	as = j - 4
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	b3 = base.B2i32(K == 0)
	if K == 0 {
		r = k
		s = K
		t = as
		u = b3
		v = q
		goto b
	}
	U = K
	V = as
	W = K&3 - 1
	goto s
t:
	switch W {
	case 0, 2:
	default:
		at = U
		a2 = W
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[84]))
	X = U & -4
	Y = b5
	goto u
v:
	m.StepsLeft = b - 1
	b7 = Fn8597(m, k, X, Y, 0)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	b8 = m.G1
	if b8 == a0 {
		y = k
		z = c
		A = X
		B = V
		C = Y
		D = q
		E = p
		F = a0
		goto a
	}
	a1 = b7
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(V))) = at
	goto z
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = Z & 128
	if a5 == 0 {
		goto S
	}
	ba = a5
	ay = 3
	bb = Z
	bc = p
T:
	l = ay + 1
	ad = ba
	e = ay
	w = a3
	az = bb
	ae = bc
	goto B
S:
	au = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(au+8)))
	cb = base.B2i32(Z&2 == 0)
	if Z&2 == 0 {
		ac = aa
		aw = cb
		ax = p
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, uint32(au+16)))
	ab = base.I32_wrap_i64(aN)
	aO = aN & 1
	a6 = base.B2i32(aO == 0)
	if aO == 0 {
		goto U
	}
	a7 = au + 17
V:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if cc&8192 == 0 {
		ac = aa
		aw = ab
		ax = a6
		goto d
	}
	if aO == 0 {
		goto W
	}
	a8 = base.I32_wrap_i64(int64(uint64(aN)>>40)) & 255
X:
	av = *(*int32)(unsafe.Add(a, uint32((a8-aa)<<2+a4-12)))
	if av&1 != 0 {
		goto Y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(av+16)))
	a9 = ce
Z:
	ac = a9 + aa
	aw = ab
	ax = a6
d:
	ba = ac
	ay = ac + 3
	bb = aw
	bc = ax
	goto T
U:
	a7 = ab
	goto V
W:
	cd = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	a8 = cd
	goto X
Y:
	a9 = int32(uint32(av)>>1) & 7
	goto Z
C:
	m.StepsLeft = b - 1
	cg = Fn4530(m, l, 4)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		y = l
		z = c
		A = ad
		B = e
		C = w
		D = az
		E = ae
		F = 2
		goto a
	}
	n = cg
	goto D
E:
	aA = 0
	cj = m.G1
	if cj == 2 {
		goto aa
	}
	aC = aA
	aD = aA
	aE = 20
ab:
	cr = m.G1
	if cr == 2 {
		goto ac
	}
	bd = aA
ad:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	af = aC
af:
	cz = m.G1
	be = 0
	if base.B2i32(cz == be)|base.B2i32(bd == be) != 0 {
		goto ag
	}
	bf = af
ah:
	cC = m.G1
	if cC == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cM = m.G1
	if cM == 1 {
		y = l
		z = c
		A = ad
		B = e
		C = w
		D = n
		E = ae
		F = 3
		goto a
	}
	d = bg
	goto F
aa:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	cp = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = co
	aD = cp
	aE = cq
	goto ab
aj:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = af
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	bg = 0
	goto e
ac:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	bd = cx
	goto ad
ae:
	af = aC<<12 | 0 | 26
	goto af
ag:
	m.StepsLeft = b - 1
	cA = Fn4456(m, aD, af, aE)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aj
	}
	bf = cA
	goto ah
ai:
	bg = bf
	goto e
G:
	L = ae
	goto H
I:
	if L != 0 {
		bn = c
		aJ = e
		bo = w
		bp = L
		goto N
	}
	if e == 0 {
		aG = L
		goto f
	}
	ag = e << 2
	if ag == 0 {
		aG = ag
		goto f
	}
	base.MemoryCopy(m, n, j+(1-e)<<2, ag)
	aG = ag
f:
	bh = n + e<<2
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	bi = c + 16
	cP = *(*int32)(unsafe.Add(a, uint32(bi)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ&128 != 0 {
		goto ak
	}
	aH = w
al:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aH
	ah = bi
	ai = bh
	x = aH
	aI = aG
	goto J
ak:
	aH = 0
	goto al
K:
	cS = m.G1
	if cS == 2 {
		goto am
	}
	aj = d
an:
	cZ = m.G1
	if cZ == 2 {
		goto ao
	}
	bj = 0
ap:
	c6 = m.G1
	if c6 == 0 {
		goto aq
	}
ar:
	c8 = m.G1
	bk = 0
	if base.B2i32(c8 == bk)|base.B2i32(bj == bk) != 0 {
		goto as
	}
c:
	dk = m.G1
	if dk == 1 {
		y = l
		z = ah
		A = d
		B = ai
		C = x
		D = n
		E = aI
		F = 4
		goto a
	}
	goto L
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aj = cY
	goto an
at:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + bl
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aj
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bl
	goto c
ao:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bj = c5
	goto ap
aq:
	if x == 0 {
		goto c
	}
	if aj == x {
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if c7&2 == 0 {
		goto c
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4470(m, aj)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto at
	}
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l
	bm = 12
	*(*int32)(unsafe.Add(a, uint32(d+bm))) = n
	N = ai - 4
	*(*int32)(unsafe.Add(a, uint32(d+8))) = N
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dm | bm
	if O != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	m.StepsLeft = b
	return d
au:
	*(*int32)(unsafe.Add(a, uint32(O-4))) = N | 1
	goto av
O:
	bq = 0
	do = m.G1
	if do == 2 {
		goto aw
	}
	aK = 4
	bs = bq
ax:
	dv = m.G1
	if dv == 2 {
		goto ay
	}
	bt = bq
az:
	dC = m.G1
	if dC == 0 {
		goto aA
	}
	aL = aK
	aM = bs
aB:
	dF = m.G1
	bu = 0
	if base.B2i32(dF == bu)|base.B2i32(bt == bu) != 0 {
		goto aC
	}
aD:
	dH = m.G1
	if dH == 0 {
		goto aE
	}
aF:
	dR = m.G1
	if dR == 1 {
		y = l
		z = bn
		A = d
		B = aJ
		C = bo
		D = n
		E = bp
		F = 5
		goto a
	}
	goto P
aw:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(br)))
	du = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aK = dt
	bs = du
	goto ax
aG:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aL
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aM
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	goto aF
ay:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bt = dB
	goto az
aA:
	dD = m.G0
	ak = dD - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aJ
	dE = *(*int32)(unsafe.Add(a, _consts[15]))
	aL = dE
	aM = ak
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3986(m, aL, 16958485, aM)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8869(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, A, ag, ah, ai, d, c, N, aj, ak, al int32
	var am, an, ao, ap, e, aq, ar, i, as, at, l, au, O, av, aw, ax int32
	var j, ay, P, az, aA, Q, aB, aC, n, aD, aE, aF, aG, aH, aI, R int32
	var aJ, aK, B, C, aL, aM, aN, aO, aP, aQ, aR, aS, S, aT, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, a3, D, a4, a5, o, a6, a7, a8 int32
	var a9, p, ba, bb, bc, bd, q, be, bf, bg, bh, r, bi, bj, bk, bl int32
	var s, bm, bn, bo, bp, t, bq, br, bs, bt, u, bu, bv, bw, bx, v int32
	var by, bz, bA, bB, w, bC, bD, bE, bF, x, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, E, bO, bP, bQ, F, U, V, bR, bS, bT, bU, bV, bW, bX int32
	var W, bY, y, G, bZ, X, Y, z, k, Z, b0, b1, H, b2, b3, I int32
	var b4, aa, b5, b6, J, b7, b8, b9, ca, cb, cc, cd, K, ce, cf, cg int32
	var ch, f, g, ci, cj, ck, cl, cm, cn, L, co, cp, cq int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = l0
	c = l1
	N = h
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	e = h
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	i = N
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	l = i
m:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(e == O) != 0 {
		goto n
	}
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	j = l
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	aA = m.G1
	if aA == 0 {
		D = j
		goto c
	}
	Q = j
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	n = Q
v:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	D = n
c:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
	o = D
z:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	a8 = m.G1
	if a8 == 0 {
		goto C
	}
	p = o
D:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
	q = p
H:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	bg = m.G1
	if bg == 0 {
		goto K
	}
	r = q
L:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	s = r
P:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	t = s
T:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	u = t
X:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 9) != 0 {
		goto Y
	}
Z:
	bw = m.G1
	if bw == 0 {
		goto aa
	}
	v = u
ab:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	w = v
af:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 11) != 0 {
		goto ag
	}
ah:
	bE = m.G1
	if bE == 0 {
		goto ai
	}
	x = w
aj:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 12) != 0 {
		goto ak
	}
al:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 13) != 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d = ag
	c = ah
	N = ai
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = g
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	m.StepsLeft = b
	return
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto i
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c+236)))
	i = ar - 1
	goto k
l:
	switch i {
	case 0, 1:
	case 2:
		Q = i
		goto t
	default:
		D = i
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+224)))
	l = at
	goto m
n:
	m.StepsLeft = b - 1
	Fn4508(m, d, l)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		f = l
		g = 0
		goto a
	}
	goto o
p:
	ax = *(*int32)(unsafe.Add(a, uint32(c+228)))
	j = ax
	goto q
r:
	m.StepsLeft = b - 1
	Fn4508(m, d, j)
	a = m.M
	b = m.StepsLeft
	P = 1
	az = m.G1
	if az == P {
		f = j
		g = P
		goto a
	}
	goto s
u:
	aC = *(*int32)(unsafe.Add(a, uint32(c+228)))
	n = aC
	goto v
w:
	aE = m.G1
	if aE == 2 {
		goto ao
	}
	B = d
	C = n
ap:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto aq
	}
	S = 0
ar:
	if base.B2i32(aL == 0)|base.B2i32(S == 0) != 0 {
		goto as
	}
d:
	a3 = m.G1
	if a3 == 1 {
		f = n
		g = 2
		goto a
	}
	goto x
ao:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	B = aJ
	C = aK
	goto ap
at:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = B
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	goto d
aq:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	S = aS
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4510(m, B, C)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto at
	}
	goto d
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	o = a5
	goto z
A:
	m.StepsLeft = b - 1
	Fn4508(m, d, o)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = o
		g = 3
		goto a
	}
	goto B
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+176)))
	p = a9
	goto D
E:
	m.StepsLeft = b - 1
	Fn4508(m, d, p)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = p
		g = 4
		goto a
	}
	goto F
G:
	bd = *(*int32)(unsafe.Add(a, uint32(c+180)))
	q = bd
	goto H
I:
	m.StepsLeft = b - 1
	Fn4508(m, d, q)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		f = q
		g = 5
		goto a
	}
	goto J
K:
	bh = *(*int32)(unsafe.Add(a, uint32(c+184)))
	r = bh
	goto L
M:
	m.StepsLeft = b - 1
	Fn4508(m, d, r)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = r
		g = 6
		goto a
	}
	goto N
O:
	bl = *(*int32)(unsafe.Add(a, uint32(c+152)))
	s = bl
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4508(m, d, s)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = s
		g = 7
		goto a
	}
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, uint32(c+156)))
	t = bp
	goto T
U:
	m.StepsLeft = b - 1
	Fn4508(m, d, t)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		f = t
		g = 8
		goto a
	}
	goto V
W:
	bt = *(*int32)(unsafe.Add(a, uint32(c+144)))
	u = bt
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4508(m, d, u)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		f = u
		g = 9
		goto a
	}
	goto Z
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(c+204)))
	v = bx
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4508(m, d, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		f = v
		g = 10
		goto a
	}
	goto ad
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(c+252)))
	w = bB
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4508(m, d, w)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		f = w
		g = 11
		goto a
	}
	goto ah
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(c+244)))
	x = bF
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4508(m, d, x)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		f = x
		g = 12
		goto a
	}
	goto al
am:
	bJ = m.G1
	if bJ == 2 {
		goto au
	}
	F = c
	U = h
	V = h
av:
	bR = m.G1
	if bR == 2 {
		goto aw
	}
	W = h
ax:
	bY = m.G1
	if bY == 0 {
		goto ay
	}
	X = F
	Y = U
	z = V
az:
	k = X
	Z = Y
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto aB
	}
	H = Z
aC:
	b2 = m.G1
	if b2 == 0 {
		goto aD
	}
	I = H
aE:
	b4 = m.G1
	aa = 0
	if base.B2i32(b4 == aa)|base.B2i32(W == aa) != 0 {
		goto aF
	}
e:
	b6 = m.G1
	if b6 == 0 {
		goto aG
	}
b:
	ch = m.G1
	if ch == 1 {
		f = x
		g = 13
		goto a
	}
	goto an
au:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	bP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = bO
	U = bP
	V = bQ
	goto av
aH:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	goto b
aw:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = bX
	goto ax
ay:
	y = F + 212
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = base.B2i32(G == y)
	if G == y {
		goto b
	}
	X = G
	Y = bZ
	z = y
	goto az
aB:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	H = base.B2i32(b1&1 == 0)
	goto aC
aD:
	if H != 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	I = b3
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4507(m, I)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto aH
	}
	goto e
aG:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	b7 = base.B2i32(z != J)
	if z != J {
		k = J
		Z = b7
		goto aA
	}
	goto b
	goto b
}
func Fn9098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bw, bx, by, bz, bA, u, bB, bC, bD, bE, bF, bG, bH, c, C int32
	var aF, D, aG, E, g, bI, bJ, bK, bL, bM, bN, bO, e, bP, bQ, aH int32
	var x, F, bR, bS, aI, aJ, y, aj, G, bT, H, aK, ak, al, am, bU int32
	var aL, bV, bW, aM, I, bX, aN, bY, J, bZ, b0, d, U, b1, aO, V int32
	var W, b2, b3, b4, aP, X, h, r, b5, Y, b6, b7, b8, b9, ca, Z int32
	var cb, cc, cd, ce, s, z, K, aQ, cf, cg, ch, ci, cj, ck, cl, an int32
	var cm, A, cn, co, aR, aS, aT, aa, ab, cp, ao, aU, cq, aV, cr, cs int32
	var ct, aW, cu, aX, ac, ad, cv, cw, ap, cx, aY, cy, cz, aZ, a0, a1 int32
	var a2, cA, cB, cC, cD, cE, cF, ae, cG, cH, cI, a3, a4, cJ, v, cK int32
	var a5, aq, a6, ar, cL, cM, cN, f, cO, cP, cQ, cR, a7, a8, L, N int32
	var cS, af, a9, as, ba, at, O, cT, cU, cV, q, cW, bb, ag, cX, cY int32
	var bc, bd, be, bf, bg, cZ, bh, bi, bj, bk, bl, bm, bn, c0, B, P int32
	var Q, R, S, T, c1, c2, c3, bo, au, av, aw, ax, ay, c4, c5, ah int32
	var c6, c7, c8, bp, az, aA, aB, aC, aD, c9, da, ai, db, dc, dd, bq int32
	var br, bs, bt, bu, bv, de, df, aE, dg, dh, di, i, j, k, l, n int32
	var o, p, dj, dk, dl, dm, dn, do, w, dp, dq, dr int32
	t = 0
	bw = m.G1
	if bw == 2 {
		goto f
	}
	c = l0
	C = t
	aF = t
	D = t
	aG = t
	E = t
	g = t
g:
	bI = m.G1
	if bI == 2 {
		goto h
	}
	e = t
i:
	bP = m.G1
	if bP == 0 {
		goto j
	}
	x = aF
	F = aG
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	y = C
	aj = x
	G = D
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	al = aj
	am = E
o:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(e == aL) != 0 {
		goto p
	}
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	aM = al
	I = am
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	d = aM
	U = G
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	V = y
	W = U
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	X = V
	h = W
	r = I
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	v = g
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	ar = X
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	f = ar
E:
	cO = m.G1
	if cO == 0 {
		goto F
	}
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	cR = m.G1
	if cR == 0 {
		bc = c
		bd = f
		be = h
		bf = r
		bg = v
		goto J
	}
	a7 = f
	a8 = h
	L = r
	N = v
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	at = a7
	O = a8
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	q = at
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	ag = c
Q:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	bc = ag
	bd = q
	be = O
	bf = L
	bg = N
J:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	bi = bc
U:
	bj = bi
	bk = bd
	bl = be
	bm = bf
	bn = bg
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	B = bj
	P = bk
	Q = d
	R = bl
	S = bm
	T = bn
b:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	c3 = m.G1
	if c3 == 0 {
		goto Z
	}
	bo = B
	au = P
	av = Q
	aw = R
	ax = S
	ay = T
aa:
	c4 = m.G1
	if c4 == 0 {
		goto ab
	}
	ah = bo
ac:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	c8 = m.G1
	if c8 == 0 {
		goto af
	}
	bp = ah
	az = au
	aA = av
	aB = aw
	aC = ax
	aD = ay
ag:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	ai = bp
ai:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	dd = m.G1
	if dd == 0 {
		goto al
	}
	bq = ai
	br = az
	bs = aA
	bt = aB
	bu = aC
	bv = aD
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	aE = bq
ao:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bB
	C = bH
	aF = bC
	D = bD
	aG = bE
	E = bF
	g = bG
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = p
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 28
	m.StepsLeft = b
	return 0
h:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	e = bO
	goto i
j:
	bQ = m.G0
	aH = bQ - 16
	m.G0 = aH
	x = base.B2i32(c == 0)
	F = aH
	goto k
l:
	if x != 0 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	if c&3 != 0 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS&31 != 12 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aJ = aI & -2
	y = aI
	aj = aJ
	G = aJ
	goto m
n:
	H = aj
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = base.B2i32(H == 18090176)
	if H == 18090176 {
		aM = H
		I = aK
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ak != 0 {
		H = ak
		goto as
	}
	al = ak
	am = aK
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, G, 18090176)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = c
		j = y
		k = al
		l = G
		n = am
		o = g
		p = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aN = c + 20
	if y&1 == 0 {
		goto at
	}
	J = aN
au:
	bZ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if bZ != 0 {
		bo = c
		au = y
		av = J
		aw = G
		ax = I
		ay = g
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	d = J
	U = b0
	goto u
at:
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	J = bY
	goto au
v:
	if U != 0 {
		bj = c
		bk = y
		bl = U
		bm = I
		bn = g
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = aO
	W = base.B2i32(aO == 0)
	goto w
x:
	if W != 0 {
		a7 = V
		a8 = W
		L = I
		N = g
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aP
	X = b3
	h = b4
	r = aP
	goto y
z:
	Y = 0
	b6 = m.G1
	if b6 == 2 {
		goto av
	}
	s = X
	z = 18088032
	K = Y
	aQ = Y
aw:
	cf = m.G1
	if cf == 2 {
		goto ax
	}
	an = Y
ay:
	cm = m.G1
	if cm != 0 {
		goto az
	}
	A = base.B2i32(s == 0)
aA:
	cn = m.G1
	if cn == 0 {
		goto aB
	}
	aT = Y
	aa = K
	ab = A
aC:
	cp = m.G1
	if cp == 0 {
		goto aD
	}
aE:
	cq = m.G1
	aV = 0
	if base.B2i32(cq == aV)|base.B2i32(an == aV) != 0 {
		goto aF
	}
aG:
	cs = m.G1
	if cs == 0 {
		goto aH
	}
aI:
	ct = m.G1
	if ct == 0 {
		goto aJ
	}
	ac = aa
	ad = ab
c:
	cv = m.G1
	if cv == 0 {
		goto aK
	}
	ap = z
aL:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(an == 1) != 0 {
		goto aM
	}
aN:
	cz = m.G1
	if cz == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = 1
	cJ = m.G1
	if cJ == a4 {
		i = c
		j = X
		k = d
		l = h
		n = r
		o = g
		p = a4
		goto a
	}
	v = a3
	goto A
av:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	s = cb
	z = cc
	K = ce
	aQ = cd
	goto aw
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a2
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a3 = 0
	goto d
ax:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	an = cl
	goto ay
az:
	A = aQ
	goto aA
aB:
	if A != 0 {
		ac = K
		ad = A
		goto c
	}
	if s&3 != 0 {
		ac = K
		ad = A
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if co&31 != 12 {
		ac = K
		ad = A
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s+16)))
	aS = aR & -2
	aT = aS
	aa = aR
	ab = aS
	goto aC
aD:
	ao = aT
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == ao {
		goto aI
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if aU != 0 {
		ao = aU
		goto aP
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4012(m, ab, z)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aZ = z
		a0 = aa
		a1 = ab
		a2 = 0
		goto e
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aW = s + 20
	if aa&1 != 0 {
		goto aQ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cu
aR:
	a3 = aX
	goto d
aQ:
	aX = aW
	goto aR
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = cw
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4013(m, s, ap)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cy = m.G1
	if cy == aY {
		aZ = ap
		a0 = ac
		a1 = ad
		a2 = aY
		goto e
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a5 = base.B2i32(uint32(h) < 2097152)
	if a5 == 0 {
		goto aS
	}
	a6 = a5
aT:
	ar = a6
	goto C
aS:
	aq = h & 2097151
	if aq != 0 {
		bp = c
		az = aq
		aA = d
		aB = h
		aC = r
		aD = v
		goto ag
	}
	a6 = aq
	goto aT
D:
	m.StepsLeft = b - 1
	cM = Fn4585(m, 28)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		i = c
		j = ar
		k = d
		l = h
		n = r
		o = v
		p = 2
		goto a
	}
	f = cM
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4925
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	goto G
H:
	m.StepsLeft = b - 1
	Fn9092(m, r, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = c
		j = f
		k = d
		l = h
		n = r
		o = v
		p = 3
		goto a
	}
	goto I
L:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = base.B2i32(uint32(af) < 2097152)
	if a9 == 0 {
		goto aU
	}
	ba = a9
aV:
	at = ba
	O = af
	goto M
aU:
	as = af & 2097151
	if as != 0 {
		bq = c
		br = as
		bs = d
		bt = af
		bu = L
		bv = N
		goto am
	}
	ba = as
	goto aV
N:
	m.StepsLeft = b - 1
	cU = Fn4585(m, 28)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = c
		j = at
		k = d
		l = O
		n = L
		o = N
		p = 4
		goto a
	}
	q = cU
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4925
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q))) = 5
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bb
	ag = bb
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9092(m, ag, q)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = ag
		j = q
		k = d
		l = O
		n = L
		o = N
		p = 5
		goto a
	}
	goto S
T:
	bh = d + 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = 1
	bi = bh
	goto U
W:
	m.G0 = F + 16
	m.StepsLeft = b
	return 10
X:
	m.StepsLeft = b - 1
	Fn4013(m, B, 16789107)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = B
		j = P
		k = Q
		l = R
		n = S
		o = T
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	c5 = *(*int32)(unsafe.Add(a, _consts[15]))
	ah = c5
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3986(m, ah, 16789165, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = ah
		j = au
		k = av
		l = aw
		n = ax
		o = ay
		p = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = da
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3986(m, ai, 16951996, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = ai
		j = az
		k = aA
		l = aB
		n = aC
		o = aD
		p = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	df = *(*int32)(unsafe.Add(a, _consts[9]))
	aE = df
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3986(m, aE, 16951996, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = aE
		j = br
		k = bs
		l = bt
		n = bu
		o = bv
		p = 9
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9678(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ci, cj, ck, cl, cm, f, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, c, be, bf, bg, bh, bi, bj, bk, bl, bm, cx, cy, cz, cA, cB int32
	var cC, cD, aA, cE, bn, bo, bp, J, aB, aC, aD, aE, al, aF, S, T int32
	var cF, bq, br, bs, U, am, aG, K, cG, an, cH, ao, l, d, e, bt int32
	var V, ap, aH, r, cI, W, cJ, X, n, bu, cK, Y, bv, bw, Z, cL int32
	var aa, bx, by, ab, cM, bz, ac, bA, bB, ad, cN, bC, h, i, s, cO int32
	var aq, aI, cP, bD, bE, bF, bG, aJ, aK, ar, L, N, as, bH, cQ, bI int32
	var bJ, bK, bL, bM, at, bN, aL, w, cR, aM, bO, aN, bP, cS, ae, aO int32
	var aP, aQ, aR, cT, au, af, av, O, ag, ah, ai, cU, bQ, cV, cW, x int32
	var cX, cY, aS, aT, bR, aU, aV, aW, aX, cZ, aY, aZ, j, o, p, t int32
	var y, c0, a0, c1, z, aw, c2, c3, c4, bS, c5, P, c6, a1, c7, c8 int32
	var a2, c9, da, bT, db, bU, dc, bV, bW, dd, bX, bY, bZ, a3, a4, ax int32
	var de, df, b0, b1, A, B, u, C, D, E, F, dg, a5, ay, a6, a7 int32
	var a8, a9, ba, dh, b2, b3, b4, b5, b6, b7, b8, b9, di, dj, dk, dl int32
	var dm, dn, g, do, dp, dq int32
	var ca, dr, ds, cb, cc, Q, q, aj, ak, cd, ce, dt, R, bb, v, G int64
	var du, cf, az, H, I, bc, bd, cg, ch int64
	k = 0
	ca = 0
	ci = m.G1
	if ci == 2 {
		goto n
	}
	c = l0
	be = k
	bf = k
	bg = k
	bh = k
	bi = k
	bj = k
	bk = k
	bl = k
	bm = k
	cb = ca
	cc = ca
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	aA = k
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	bp = be
	J = bk
	aB = bl
s:
	aC = bp
	aD = bf
	aE = bg
	al = bh
	aF = bi
	S = bj
	T = bm
	Q = cb
	q = cc
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto t
	}
	U = aC
	am = aD
	aG = aE
	K = aF
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	au = U
	af = am
	av = aG
	O = al
	ag = K
	ah = S
	ai = T
	R = Q
w:
	cU = m.G1
	bQ = 0
	if base.B2i32(cU == bQ)|base.B2i32(aA == bQ) != 0 {
		goto x
	}
	x = au
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	aS = x
	aT = af
	bR = av
	aU = O
	aV = ag
	aW = ah
	aX = ai
	bb = R
A:
	cZ = m.G1
	if cZ == 0 {
		goto B
	}
	aY = aS
	aZ = aT
	j = bR
	o = aU
	p = aV
	t = aW
	y = aX
	v = bb
	G = q
f:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	z = aY
	aw = aZ
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	P = aw
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(aA == 1) != 0 {
		goto G
	}
	a2 = z
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	bY = a2
	bZ = p
	cf = v
J:
	a3 = bY
	a4 = P
	ax = bZ
	az = cf
g:
	de = m.G1
	if de == 0 {
		goto K
	}
	b1 = a3
L:
	A = b1
	B = a4
	u = j
	C = o
	D = ax
	E = t
	F = y
	H = az
	I = G
b:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	a5 = A
	ay = B
	a6 = u
	a7 = C
	a8 = D
	a9 = E
	ba = F
	bc = H
	bd = I
h:
	dh = m.G1
	if dh == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 56
	cm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dr = *(*int64)(unsafe.Add(a, uint32(f)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ds = *(*int64)(unsafe.Add(a, uint32(f)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cn
	be = cw
	bf = co
	bg = cp
	bh = cq
	bi = cr
	bj = cs
	bk = ct
	bl = cu
	bm = cv
	cb = dr
	cc = ds
	goto o
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = b9
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = cg
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = b8
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ch
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 56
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
	aA = cD
	goto q
r:
	bn = m.G0
	bo = bn - 144
	m.G0 = bo
	bp = bn
	J = bo
	aB = c + 28
	goto s
t:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = bq - br
	U = br
	am = bq
	aG = base.B2i32(23 < uint32(bs))
	K = bs
	goto u
v:
	if aG == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = ao + U
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = d + 24
	bt = 0
	V = base.B2i32(d == bt)
	if V == bt {
		goto P
	}
	bL = K
	bM = V
	cd = Q
	ce = q
Q:
	a5 = U
	ay = U + e
	a6 = ao
	a7 = d
	a8 = bL
	a9 = e
	ba = bM
	bc = cd
	bd = ce
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int64)(unsafe.Add(a, uint32(c)+8))
	au = ae
	af = 0
	av = aO
	O = cT
	ag = aP
	ah = aQ
	ai = aR
	R = dt
	goto w
R:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = an
	aO = cS
	aP = K
	aQ = S
	aR = T
	goto d
O:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cH = base.B2i32(uint32(an) <= uint32(am))
	if uint32(an) <= uint32(am) {
		goto R
	}
	A = an
	B = cH
	u = 0
	C = al
	D = K
	E = S
	F = T
	H = Q
	I = q
	goto b
S:
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bN = d + 10
	aL = base.B2i32(uint32(bN) <= uint32(at))
	if aL == 0 {
		goto T
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bP != 0 {
		aY = at
		aZ = aL
		j = bP
		o = d
		p = X
		t = e
		y = n
		v = aj
		G = ak
		goto f
	}
	A = at
	B = aL
	u = 0
	C = d
	D = X
	E = e
	F = n
	H = aj
	I = ak
	goto b
P:
	ap = base.B2i32(uint32(e) <= uint32(K))
	if ap == 0 {
		goto U
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	aj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l)))
	n = l + 24
	bu = 0
	if n&3 == bu {
		goto j
	}
	if d == 0 {
		goto j
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cK == 0 {
		goto V
	}
	Y = d - 1
	bv = 0
	bw = base.B2i32(Y != bv)
	Z = l + 25
	if Z&3 == bv {
		h = Z
		i = Y
		s = bw
		goto a
	}
	if Y == 0 {
		h = Z
		i = Y
		s = bw
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cL == 0 {
		L = Z
		N = Y
		goto c
	}
	aa = d - 2
	bx = 0
	by = base.B2i32(aa != bx)
	ab = l + 26
	if ab&3 == bx {
		h = ab
		i = aa
		s = by
		goto a
	}
	if aa == 0 {
		h = ab
		i = aa
		s = by
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cM == 0 {
		L = ab
		N = aa
		goto c
	}
	bz = 3
	ac = d - bz
	bA = 0
	bB = base.B2i32(ac != bA)
	ad = l + 27
	if ad&bz == bA {
		h = ad
		i = ac
		s = bB
		goto a
	}
	if ac == 0 {
		h = ad
		i = ac
		s = bB
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cN == 0 {
		L = ad
		N = ac
		goto c
	}
	bC = d - 4
	h = l + 28
	i = bC
	s = base.B2i32(bC != 0)
a:
	if s == 0 {
		goto k
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cO == 0 {
		aK = h
		ar = i
		goto l
	}
	if uint32(i) < 4 {
		aK = h
		ar = i
		goto l
	}
	aq = h
	aI = i
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	bD = cP ^ 0
	bE = -2139062144
	if (16843008-bD|bD)&bE != bE {
		L = aq
		N = aI
		goto c
	}
	bF = 4
	bG = aq + bF
	aJ = aI - bF
	if 3 < uint32(aJ) {
		aq = bG
		aI = aJ
		goto W
	}
	aK = bG
	ar = aJ
l:
	if ar == 0 {
		goto k
	}
	L = aK
	N = ar
c:
	as = L
	bH = N
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if 0 == cQ {
		goto Y
	}
	bI = 1
	bJ = bH - bI
	if bJ != 0 {
		as = as + bI
		bH = bJ
		goto X
	}
k:
	bK = 0
Z:
	if bK == 0 {
		goto S
	}
	bL = X
	bM = n
	cd = aj
	ce = ak
	goto Q
U:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(e) <= uint32(aH) {
		goto aa
	}
	r = aH
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = base.B2i32(uint32(r) < uint32(e))
	if uint32(r) < uint32(e) {
		r = r << 1
		goto ab
	}
	m.StepsLeft = b - 1
	W = Fn9844(m, ao, r)
	a = m.M
	b = m.StepsLeft
	cJ = base.B2i32(W == 0)
	if W == 0 {
		aS = r
		aT = cJ
		bR = W
		aU = cI
		aV = ap
		aW = e
		aX = V
		bb = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	ae = r
	aO = W
	aP = ap
	aQ = e
	aR = V
	goto d
aa:
	ae = aH
	aO = ao
	aP = ap
	aQ = e
	aR = V
	goto d
j:
	h = n
	i = d
	s = base.B2i32(d != bu)
	goto a
V:
	L = n
	N = d
	goto c
Y:
	bK = as
	goto Z
T:
	w = at
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) < uint32(bN) {
		w = w << 1
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aM = Fn9844(m, cR, w)
	a = m.M
	b = m.StepsLeft
	bO = 0
	aN = base.B2i32(aM == bO)
	if aN != bO {
		*(*int32)(unsafe.Add(a, _consts[65])) = 48
		A = aN
		B = w
		u = 0
		C = d
		D = X
		E = e
		F = n
		H = aj
		I = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aM
	aY = aN
	aZ = w
	j = aM
	o = d
	p = X
	t = e
	y = n
	v = aj
	G = ak
	goto f
x:
	m.StepsLeft = b - 1
	cV = Fn9707(m, O, av, au, R, aB)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		b2 = au
		b3 = af
		b4 = av
		b5 = O
		b6 = ag
		b7 = ah
		b8 = ai
		cg = R
		ch = q
		b9 = 0
		goto i
	}
	x = cV
	goto y
z:
	cY = base.B2i32(x == 0)
	if x == 0 {
		a5 = x
		ay = af
		a6 = cY
		a7 = O
		a8 = ag
		a9 = ah
		ba = ai
		bc = R
		bd = q
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = x
	A = x
	B = af
	u = 0
	C = O
	D = ag
	E = ah
	F = ai
	H = R
	I = q
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[65])) = 48
	A = aS
	B = aT
	u = 0
	C = aU
	D = aV
	E = aW
	F = aX
	H = bb
	I = q
	goto b
C:
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(p)
	a0 = j + 9
	if o != 0 {
		goto ad
	}
ae:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+o))) = uint8(c1)
	z = a0
	aw = base.B2i32(v != 0)
	goto D
ad:
	base.MemoryCopy(m, a0, y, o)
	goto ae
E:
	if aw != 0 {
		a3 = z
		a4 = aw
		ax = p
		az = v
		goto g
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if c3 != 46 {
		goto m
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if c4 != 46 {
		goto m
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	if bS == 0 {
		a3 = z
		a4 = bS
		ax = p
		az = 0
		goto g
	}
m:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	P = c5
	goto F
G:
	a1 = 1
	m.StepsLeft = b - 1
	c7 = Fn9720(m, P, z, J, a1)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == a1 {
		b2 = z
		b3 = P
		b4 = j
		b5 = o
		b6 = p
		b7 = t
		b8 = y
		cg = v
		ch = G
		b9 = a1
		goto i
	}
	a2 = c7
	goto H
I:
	if a2 != 0 {
		goto af
	}
	du = *(*int64)(unsafe.Add(a, uint32(J)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(J)+24))
	bV = dc & 61440
	bW = base.I32_rotl(bV-4096, int32(20))
	if uint32(bW) <= 11 {
		goto ag
	}
	bX = 0
ah:
	bY = bV
	bZ = bX
	cf = du
	goto J
af:
	da = *(*int32)(unsafe.Add(a, _consts[65]))
	bT = base.B2i32(da == 44)
	if bT != 0 {
		db = *(*int32)(unsafe.Add(a, uint32(c)+20))
		bU = t + db
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bU
		aC = bU
		aD = P
		aE = j
		al = o
		aF = p
		S = t
		T = y
		Q = v
		q = G
		goto e
	}
	A = bT
	B = P
	u = 0
	C = o
	D = p
	E = t
	F = y
	H = v
	I = G
	goto b
ag:
	dd = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[85])))
	bX = dd
	goto ah
K:
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(j))) = az
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = t + df
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b0
	b1 = b0
	goto L
M:
	m.G0 = J + 144
	m.StepsLeft = b
	return u
N:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	aC = a5
	aD = ay
	aE = a6
	al = a7
	aF = a8
	S = a9
	T = ba
	Q = bc
	q = bd
	goto e
}
func Fn9747(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a6, a7, a8, a9, ba, bb, bc, W, bd, be, bf, bg, bh, bi, bj int32
	var X, bk, at, bl, bm, bn, bo, bp, r, bq, br, bs, bt, au, av, Y int32
	var Z, bu, bv, bw, bx, by, bz, bA, g, bB, aw, x, aa, bC, ax, ay int32
	var c, az, ab, bD, aA, bE, y, ac, bF, bG, z, bH, aB, ad, bI, bJ int32
	var aC, aD, bK, aE, aF, A, s, t, bL, bM, B, bN, ae, bO, af, bP int32
	var ag, aG, aH, aI, C, o, bQ, aJ, D, d, bR, bS, bT, E, bU, bV int32
	var F, bW, aK, bX, bY, aL, aM, bZ, ah, G, b0, H, ai, b1, aN, b2 int32
	var aj, u, b3, aO, I, e, b4, b5, b6, J, b7, b8, K, b9, aP, ca int32
	var cb, aQ, aR, cc, ak, L, cd, N, al, ce, aS, cf, am, O, cg, aT int32
	var an, f, ch, ci, cj, P, ck, cl, Q, cm, aU, cn, co, aV, aW, cp int32
	var aX, ao, cq, ap, aY, cr, aZ, cs, h, i, j, k, l, ct, cu, cv int32
	var cw, cx, cy, v, cz, cA, cB, cC, cD, a0, cE, cF, a1, cG, cH, cI int32
	var cJ, cK, a2, cL, cM, cN, cO, cP int32
	var cQ, aq, R, S, cR, a3, ar, w, T, cS, a4, q, U, cT, a5, V int64
	var as, cU, n int64
	_ = cU
	p = 0
	a6 = m.G1
	if a6 == 2 {
		goto f
	}
	W = l0
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	X = p
i:
	bk = m.G1
	at = 0
	if base.B2i32(bk == at)|base.B2i32(X == at) != 0 {
		goto j
	}
k:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(X == 1) != 0 {
		goto l
	}
m:
	cF = m.G1
	if cF == 0 {
		goto n
	}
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
	W = bc
	goto g
c:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a1
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + a2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = W
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + a2
	m.StepsLeft = b
	return
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	X = bj
	goto i
j:
	bl = m.G1
	if bl == 2 {
		goto o
	}
	au = p
	av = p
	Y = p
	Z = p
	aq = 0
p:
	bu = m.G1
	if bu == 2 {
		goto q
	}
	g = p
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	x = au
	aa = av
t:
	bC = m.G1
	if x != 0 {
		goto u
	}
	ax = 1
v:
	if ax != 0 {
		goto w
	}
	aH = x
	aI = aa
	C = Y
	o = Z
	w = aq
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	D = aH
	d = aI
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	E = D
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	F = E
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	aL = F
F:
	aM = aL
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	H = aM
	ai = C
	T = w
I:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	a4 = T
K:
	aj = H
	u = ai
	q = a4
d:
	b3 = m.G1
	if b3 == 0 {
		goto L
	}
	I = aj
	e = d
M:
	b4 = m.G1
	if b4 == 0 {
		goto N
	}
	J = I
O:
	b7 = m.G1
	if b7 == 0 {
		goto P
	}
	K = J
Q:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	aQ = K
S:
	aR = aQ
T:
	cc = m.G1
	if cc == 0 {
		goto U
	}
	N = aR
	al = u
	U = q
V:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	a5 = U
X:
	am = N
	O = al
	V = a5
e:
	cg = m.G1
	if cg == 0 {
		goto Y
	}
	an = am
	f = e
Z:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
	P = an
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
	Q = P
ad:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
	aV = Q
af:
	aW = aV
ag:
	cp = m.G1
	if cp == 0 {
		goto ah
	}
	ap = aW
	aY = O
	as = V
ai:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
b:
	cC = m.G1
	if cC == 1 {
		a1 = 0
		goto c
	}
	goto k
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	br = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	au = bq
	av = br
	Y = bs
	Z = bt
	aq = cQ
	goto p
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = l
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
	goto b
q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	g = bA
	goto r
s:
	aw = *(*int32)(unsafe.Add(a, _consts[86]))
	x = base.B2i32(aw == 0)
	aa = aw
	goto t
u:
	ax = bC
	goto v
w:
	ay = x
	c = aa
	az = Y
	ab = Z
	R = aq
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = m.G1
	if bD == 0 {
		goto al
	}
	y = ay
	ac = az
am:
	bF = m.G1
	if bF == 0 {
		goto an
	}
	z = y
ao:
	bH = m.G1
	aB = 0
	if base.B2i32(bH == aB)|base.B2i32(g == aB) != 0 {
		goto ap
	}
	aC = z
aq:
	aD = aC
ar:
	bK = m.G1
	if bK == 0 {
		goto as
	}
	A = aD
	s = ac
	t = ab
at:
	bL = m.G1
	if bL == 0 {
		goto au
	}
	B = A
	S = R
av:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 1) != 0 {
		goto aw
	}
	a3 = S
ax:
	af = B
	ar = a3
ay:
	bP = m.G1
	if bP == 0 {
		goto az
	}
	aG = c
aA:
	aH = af
	aI = aG
	C = s
	o = t
	w = ar
	goto x
al:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = base.B2i32(aA == bE)
	ac = aA
	goto am
an:
	if y != 0 {
		aD = y
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	z = bG
	goto ao
ap:
	ad = 0
	m.StepsLeft = b - 1
	bI = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, ad)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		h = z
		i = c
		j = ac
		k = ab
		n = R
		l = ad
		goto a
	}
	aC = bI
	goto aq
as:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = aE
	s = aF
	t = base.B2i32(aE == aF)
	goto at
au:
	if t != 0 {
		af = A
		ar = R
		goto ay
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	B = bM
	S = base.I64_extend_i32_s(A - s)
	goto av
aw:
	ae = 1
	m.StepsLeft = b - 1
	cR = m.T0[B].(func(*base.Module, int32, int64, int32) int64)(m, c, S, ae)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ae {
		h = B
		i = c
		j = s
		k = t
		n = S
		l = ae
		goto a
	}
	a3 = cR
	goto ax
az:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ag != 0 {
		ay = af
		c = ag
		az = s
		ab = t
		R = ar
		goto ak
	}
	aG = ag
	goto aA
y:
	aJ = *(*int32)(unsafe.Add(a, _consts[87]))
	D = base.B2i32(aJ == 0)
	d = aJ
	goto z
A:
	if D != 0 {
		aj = D
		u = C
		q = w
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = base.B2i32(bS == bT)
	goto B
C:
	if E != 0 {
		aM = E
		goto G
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	F = bV
	goto D
E:
	aK = 0
	m.StepsLeft = b - 1
	bX = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, d, aK, aK)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = F
		i = d
		j = C
		k = o
		n = w
		l = 2
		goto a
	}
	aL = bX
	goto F
H:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah == G {
		aj = ah
		u = G
		q = w
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	H = b0
	ai = G
	T = base.I64_extend_i32_s(ah - G)
	goto I
J:
	aN = 1
	m.StepsLeft = b - 1
	cS = m.T0[H].(func(*base.Module, int32, int64, int32) int64)(m, d, T, aN)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aN {
		h = H
		i = d
		j = ai
		k = o
		n = T
		l = 3
		goto a
	}
	a4 = cS
	goto K
L:
	aO = *(*int32)(unsafe.Add(a, _consts[88]))
	I = base.B2i32(aO == 0)
	e = aO
	goto M
N:
	if I != 0 {
		am = I
		O = u
		V = q
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	J = base.B2i32(b5 == b6)
	goto O
P:
	if J != 0 {
		aR = J
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	K = b8
	goto Q
R:
	aP = 0
	m.StepsLeft = b - 1
	ca = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, e, aP, aP)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		h = K
		i = e
		j = u
		k = o
		n = q
		l = 4
		goto a
	}
	aQ = ca
	goto S
U:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak == L {
		am = ak
		O = L
		V = q
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	N = cd
	al = L
	U = base.I64_extend_i32_s(ak - L)
	goto V
W:
	aS = 1
	m.StepsLeft = b - 1
	cT = m.T0[N].(func(*base.Module, int32, int64, int32) int64)(m, e, U, aS)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aS {
		h = N
		i = e
		j = al
		k = o
		n = U
		l = 5
		goto a
	}
	a5 = cT
	goto X
Y:
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	an = base.B2i32(aT == 0)
	f = aT
	goto Z
aa:
	if an != 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	P = base.B2i32(ci == cj)
	goto ab
ac:
	if P != 0 {
		aW = P
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Q = cl
	goto ad
ae:
	aU = 0
	m.StepsLeft = b - 1
	cn = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, f, aU, aU)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		h = Q
		i = f
		j = O
		k = o
		n = V
		l = 6
		goto a
	}
	aV = cn
	goto af
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX == ao {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ap = cq
	aY = ao
	as = base.I64_extend_i32_s(aX - ao)
	goto ai
aj:
	aZ = 1
	m.StepsLeft = b - 1
	cU = m.T0[ap].(func(*base.Module, int32, int64, int32) int64)(m, f, as, aZ)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aZ {
		h = ap
		i = f
		j = aY
		k = o
		n = as
		l = 7
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn9681(m, W)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cE = m.G1
	if cE == a0 {
		a1 = a0
		goto c
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9857(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 2
	m.G2 = l0
	b = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
