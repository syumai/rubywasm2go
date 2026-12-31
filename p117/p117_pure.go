package p117

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p107"
	"math"
	"unsafe"
)

func Fn267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, b6, b7, b8, b9, ca, f, cb, cc, cd, ce, cf, cg, ch, ci, c int32
	var o, a2, aw, a3, a4, ax, ay, cj, ck, cl, cm, cn, co, cp, x, cq int32
	var H, cr, a5, a6, cs, a7, a8, a9, g, h, az, d, ba, bb, ct, cu int32
	var bc, I, e, j, cv, cw, y, cx, bd, J, cy, cz, cA, cB, cC, z int32
	var cD, cE, cF, cG, aA, aB, be, bf, cH, cI, cJ, cK, cL, cM, cN, bg int32
	var cO, cP, aC, K, aD, L, cQ, bh, cR, cS, N, cT, bi, cU, cV, cW int32
	var cX, cY, cZ, A, c0, c1, c2, c3, c4, c5, O, c6, bj, c7, c8, c9 int32
	var da, db, P, dc, dd, de, df, aE, aF, aG, bk, dg, dh, di, dj, dk int32
	var dl, dm, bl, dn, do, p, aH, Q, R, dp, bm, bn, dq, dr, S, ds int32
	var bo, dt, bp, du, dv, dw, dx, dy, dz, T, dA, dB, dC, bq, br, dD int32
	var U, dE, aI, dF, dG, dH, aJ, V, bs, bt, W, bu, bv, bw, bx, by int32
	var bz, q, r, s, B, t, u, dI, aK, bA, dJ, aL, bB, aM, C, dK int32
	var bC, bD, dL, X, D, Y, dM, Z, dN, dO, dP, dQ, dR, E, dS, dT int32
	var dU, dV, aN, aO, bE, bF, dW, dX, dY, dZ, d0, d1, d2, bG, d3, d4 int32
	var aP, aa, aQ, ab, d5, bH, d6, d7, ac, d8, bI, d9, ea, eb, ec, ed int32
	var ee, F, ef, eg, eh, ei, ej, ek, ad, l, el, bJ, em, en, eo, ep int32
	var eq, ae, er, es, et, eu, aR, aS, aT, bK, ev, ew, ex, ey, ez, eA int32
	var eB, bL, eC, eD, v, aU, af, ag, eE, bM, bN, eF, eG, ah, eH, bO int32
	var eI, bP, eJ, eK, eL, eM, eN, eO, ai, eP, eQ, eR, bQ, eS, bR, eT int32
	var aV, aj, bS, bT, bU, bV, bW, bX, bY, n, eU, ak, al, am, an, ao int32
	var ap, aq, ar, eV, eW, eX, eY, eZ, e0, i, e1, e2, e3 int32
	var e4, bZ, b0, aW, aX, as, e5, aY, e6, b1, b2, w, aZ, at, b3, G int64
	var au, e7, a0, e8, b4, b5, a1, av int64
	k = 0
	b6 = m.G1
	if b6 == 2 {
		goto h
	}
	c = l0
	o = l1
	a2 = k
	aw = k
	a3 = k
	bZ = 0
	a4 = k
	ax = k
	ay = k
i:
	cj = m.G1
	if cj == 2 {
		goto j
	}
	x = k
k:
	cq = m.G1
	if cq == 0 {
		goto l
	}
	aW = bZ
	H = a4
m:
	cr = m.G1
	if cr == 0 {
		goto n
	}
	a7 = a2
	a8 = aw
	a9 = a3
	g = ax
o:
	h = a7
	az = a8
	d = a9
	aX = aW
	ba = H
	bb = ay
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto q
	}
	I = az
	e = ba
	j = bb
r:
	cv = m.G1
	if cv == 0 {
		goto s
	}
	y = I
	as = aX
t:
	cx = m.G1
	bd = 0
	if base.B2i32(cx == bd)|base.B2i32(x == bd) != 0 {
		goto u
	}
	w = as
v:
	c4 = m.G1
	if c4 == 0 {
		goto w
	}
	O = y
x:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(x == 1) != 0 {
		goto y
	}
	U = O
z:
	dE = m.G1
	if dE == 0 {
		goto A
	}
B:
	aI = U
	aZ = w
C:
	dF = m.G1
	if dF == 0 {
		goto D
	}
	bv = h
	bw = aI
	bx = d
	b3 = aZ
	by = e
	bz = j
E:
	q = bv
	r = bw
	s = bx
	G = b3
	B = by
	t = g
	u = bz
b:
	dI = m.G1
	if dI == 0 {
		goto F
	}
	aL = o
	bB = q
	aM = s
	C = B
G:
	dK = m.G1
	if dK == 0 {
		goto H
	}
	X = aL
	D = bB
	Y = aM
	au = G
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(x == 2) != 0 {
		goto J
	}
	a1 = au
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	ad = X
	l = Y
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(x == 3) != 0 {
		goto N
	}
	bR = ad
O:
	eT = m.G1
	if eT == 0 {
		goto P
	}
	bY = l
Q:
	n = bY
a:
	eU = m.G1
	if eU == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 40
	ca = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e4 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cb
	o = ci
	a2 = cc
	aw = cd
	a3 = ce
	bZ = e4
	a4 = cf
	ax = cg
	ay = ch
	goto i
c:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = ar
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ao
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aq
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 40
	m.StepsLeft = b
	return 0
j:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	x = cp
	goto k
l:
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aW = b0
	H = base.B2i32(0 < b0)
	goto m
n:
	if H != 0 {
		a6 = 0
		cs = *(*int32)(unsafe.Add(a, uint32(c)+1068))
		a7 = a6
		a8 = cs
		a9 = a6
		g = c + 1072
		goto o
	}
	a5 = 0
	q = a5
	r = aw
	s = a5
	G = aW
	B = H
	t = ax
	u = ay
	goto b
q:
	cu = base.I32_div_s(d, int32(8))
	bc = base.I32_div_s(d, int32(32768))
	I = base.B2i32(bc == az)
	e = bc
	j = cu
	goto r
s:
	if I != 0 {
		aI = I
		aZ = aX
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	y = cw
	as = base.I64_extend_i32_s(e << 12)
	goto t
u:
	J = 0
	cy = m.G1
	if cy == 2 {
		goto S
	}
	aA = y
	aY = as
	aB = J
	be = J
	bf = J
T:
	cH = m.G1
	if cH == 2 {
		goto U
	}
	bg = J
V:
	cO = m.G1
	if cO == 0 {
		goto W
	}
	K = aB
	aD = be
	L = bf
X:
	cQ = m.G1
	bh = 0
	if base.B2i32(cQ == bh)|base.B2i32(bg == bh) != 0 {
		goto Y
	}
	N = K
Z:
	cT = m.G1
	if cT == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c3 = m.G1
	if c3 == 1 {
		ak = o
		al = h
		am = y
		an = d
		av = as
		ao = e
		ap = g
		aq = j
		ar = 0
		goto c
	}
	w = b2
	goto v
S:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	e5 = *(*int64)(unsafe.Add(a, uint32(z)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aA = cD
	aY = e5
	aB = cE
	be = cG
	bf = cF
	goto T
ab:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aD
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	b2 = 0
	goto d
U:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	bg = cN
	goto V
W:
	cP = m.G0
	aC = cP - 16
	m.G0 = aC
	K = aB & 255
	aD = aC + 8
	L = aC
	goto X
Y:
	m.StepsLeft = b - 1
	cR = Fn12541(m, aA, aY, K, aD)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto ab
	}
	N = cR
	goto Z
aa:
	if N != 0 {
		goto ac
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	b1 = e6
ad:
	m.G0 = L + 16
	b2 = b1
	goto d
ac:
	if N == 76 {
		goto ae
	}
	bi = N
af:
	*(*int32)(unsafe.Add(a, _consts[0])) = bi
	b1 = -1
	goto ad
ae:
	bi = 70
	goto af
w:
	if w < 0 {
		q = h
		r = y
		s = d
		G = w
		B = e
		t = g
		u = j
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	O = c5
	goto x
y:
	bj = 0
	c7 = m.G1
	if c7 == 2 {
		goto ag
	}
	aE = O
	aF = g
	aG = 4096
	bk = bj
ah:
	dg = m.G1
	if dg == 2 {
		goto ai
	}
	bl = bj
aj:
	dn = m.G1
	if dn == 0 {
		goto ak
	}
	aH = aF
	Q = aG
	R = bk
al:
	dp = m.G1
	bm = 0
	if base.B2i32(dp == bm)|base.B2i32(bl == bm) != 0 {
		goto am
	}
	S = Q
an:
	ds = m.G1
	if ds == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = 1
	dD = m.G1
	if dD == br {
		ak = o
		al = h
		am = O
		an = d
		av = w
		ao = e
		ap = g
		aq = j
		ar = br
		goto c
	}
	U = bq
	goto z
ag:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	dd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	de = *(*int32)(unsafe.Add(a, uint32(P)+8))
	df = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aE = dc
	aF = dd
	aG = de
	bk = df
	goto ah
ap:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aE
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	bq = 0
	goto e
ai:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bl = dm
	goto aj
ak:
	do = m.G0
	p = do - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aF
	aH = p + 8
	Q = p + 4
	R = p
	goto al
am:
	bn = 1
	m.StepsLeft = b - 1
	dq = Fn12538(m, aE, aH, bn, Q)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bn {
		goto ap
	}
	S = dq
	goto an
ao:
	if S != 0 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bp = dt
ar:
	m.G0 = R + 16
	bq = bp
	goto e
aq:
	if S == 76 {
		goto as
	}
	bo = S
at:
	*(*int32)(unsafe.Add(a, _consts[0])) = bo
	bp = -1
	goto ar
as:
	bo = 8
	goto at
A:
	if U < 0 {
		q = h
		r = U
		s = d
		G = w
		B = e
		t = g
		u = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1068)) = e
	goto B
D:
	dG = base.I32_rem_s(j, int32(4096))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(g+dG))))
	if int32(uint32(dH)>>(uint(d&7)%32))&1 == 0 {
		q = h
		r = aI
		s = d
		G = aZ
		B = e
		t = g
		u = j
		goto b
	}
	aJ = int32(uint32(o) >> (uint(h) % 32))
	V = 1
	bs = h + V
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aJ&V != 0 {
		goto au
	}
	bt = V
av:
	W = d<<(uint(V)%32) + bt
	bu = base.B2i32(base.I64_extend_i32_s(W) < at)
	if base.I64_extend_i32_s(W) < at {
		h = bs
		az = e
		d = W
		aX = at
		ba = bu
		bb = aJ
		goto p
	}
	bv = bs
	bw = e
	bx = W
	b3 = at
	by = bu
	bz = aJ
	goto E
au:
	bt = 2
	goto av
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	aK = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aK
	bA = o & aK
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aL = base.B2i32(bA == dJ)
	bB = aK
	aM = 1
	C = bA
	goto G
H:
	if aL != 0 {
		n = aM
		goto a
	}
	bC = 0
	bD = c + 44
	base.MemoryFill(m, bD, bC, int32(1024))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = dL
	D = bD
	Y = bC
	au = base.I64_extend_i32_s(C << 10)
	goto I
J:
	Z = 0
	dN = m.G1
	if dN == 2 {
		goto aw
	}
	aN = X
	a0 = au
	aO = Z
	bE = Z
	bF = Z
ax:
	dW = m.G1
	if dW == 2 {
		goto ay
	}
	bG = Z
az:
	d3 = m.G1
	if d3 == 0 {
		goto aA
	}
	aa = aO
	aQ = bE
	ab = bF
aB:
	d5 = m.G1
	bH = 0
	if base.B2i32(d5 == bH)|base.B2i32(bG == bH) != 0 {
		goto aC
	}
	ac = aa
aD:
	d8 = m.G1
	if d8 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ei = m.G1
	if ei == 1 {
		ak = X
		al = D
		am = r
		an = Y
		av = au
		ao = C
		ap = t
		aq = u
		ar = 2
		goto c
	}
	a1 = b5
	goto K
aw:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 24
	dR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	e7 = *(*int64)(unsafe.Add(a, uint32(E)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aN = dS
	a0 = e7
	aO = dT
	bE = dV
	bF = dU
	goto ax
aF:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aQ
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 24
	b5 = 0
	goto f
ay:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bG = d2
	goto az
aA:
	d4 = m.G0
	aP = d4 - 16
	m.G0 = aP
	aa = aO & 255
	aQ = aP + 8
	ab = aP
	goto aB
aC:
	m.StepsLeft = b - 1
	d6 = Fn12541(m, aN, a0, aa, aQ)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aF
	}
	ac = d6
	goto aD
aE:
	if ac != 0 {
		goto aG
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	b4 = e8
aH:
	m.G0 = ab + 16
	b5 = b4
	goto f
aG:
	if ac == 76 {
		goto aI
	}
	bI = ac
aJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = bI
	b4 = -1
	goto aH
aI:
	bI = 70
	goto aJ
L:
	if a1 < 0 {
		n = Y
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = ek
	l = 0
	goto M
N:
	bJ = 0
	em = m.G1
	if em == 2 {
		goto aK
	}
	aR = ad
	aS = D
	aT = 1024
	bK = bJ
aL:
	ev = m.G1
	if ev == 2 {
		goto aM
	}
	bL = bJ
aN:
	eC = m.G1
	if eC == 0 {
		goto aO
	}
	aU = aS
	af = aT
	ag = bK
aP:
	eE = m.G1
	bM = 0
	if base.B2i32(eE == bM)|base.B2i32(bL == bM) != 0 {
		goto aQ
	}
	ah = af
aR:
	eH = m.G1
	if eH == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eS = m.G1
	if eS == 1 {
		ak = ad
		al = D
		am = r
		an = l
		av = a1
		ao = C
		ap = t
		aq = u
		ar = 3
		goto c
	}
	bR = bQ
	goto O
aK:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ae)))
	es = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aR = er
	aS = es
	aT = et
	bK = eu
	goto aL
aT:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ag
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	bQ = 0
	goto g
aM:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bL = eB
	goto aN
aO:
	eD = m.G0
	v = eD - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aS
	aU = v + 8
	af = v + 4
	ag = v
	goto aP
aQ:
	bN = 1
	m.StepsLeft = b - 1
	eF = Fn12538(m, aR, aU, bN, af)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bN {
		goto aT
	}
	ah = eF
	goto aR
aS:
	if ah != 0 {
		goto aU
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bP = eI
aV:
	m.G0 = ag + 16
	bQ = bP
	goto g
aU:
	if ah == 76 {
		goto aW
	}
	bO = ah
aX:
	*(*int32)(unsafe.Add(a, _consts[0])) = bO
	bP = -1
	goto aV
aW:
	bO = 8
	goto aX
P:
	if bR < 0 {
		n = l
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if 512 < uint32(aV) {
		n = l
		goto a
	}
	if aV != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bY = 1
	goto Q
aY:
	aj = c + 46
	bS = 1024
	bT = aV + 2
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*int16)(unsafe.Add(a, uint32(aj))))
	if bS < bU {
		n = l
		goto a
	}
	bV = int32(*(*int16)(unsafe.Add(a, uint32(aj+2))))
	if bU < bV {
		n = l
		goto a
	}
	bW = 2
	bX = bT - bW
	if bW < bX {
		aj = aj + 4
		bS = bV
		bT = bX
		goto a0
	}
	goto aZ
R:
	m.StepsLeft = b
	return n
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bC, bD, bE, bF, bG, w, bH, bI, bJ, bK, bL, bM, c, t, p int32
	var aI, aJ, x, bN, bO, bP, bQ, bR, bS, bT, f, bU, bV, aK, d, B int32
	var bW, bX, R, C, bY, aL, S, bZ, b0, b1, b2, b3, T, b4, b5, b6 int32
	var g, aM, U, b7, b8, b9, ca, cb, cc, cd, V, ce, cf, aN, aO, cg int32
	var W, X, ch, aP, Y, ci, cj, u, ck, Z, cl, cm, cn, co, aQ, cp int32
	var aR, aS, cq, aT, aU, aV, cr, cs, ct, cu, cv, cw, aa, cx, cy, cz int32
	var ab, cA, y, cB, z, cC, ac, cD, cE, cF, cG, cH, ad, cI, cJ, cK int32
	var h, aW, ae, cL, cM, cN, cO, cP, cQ, cR, af, cS, cT, aX, aY, cU int32
	var ag, ah, cV, aZ, ai, cW, cX, v, cY, aj, cZ, c0, c1, c2, a0, c3 int32
	var a1, a2, c4, a3, a4, a5, c5, c6, c7, c8, c9, da, ak, db, dc, dd int32
	var al, a6, de, e, df, dg, dh, a7, di, am, dj, dk, a8, dl, dm, a9 int32
	var ba, an, q, r, dn, K, ao, ap, do, dp, dq, bb, dr, bc, ds, L int32
	var aq, N, s, dt, bd, du, dv, ar, dw, D, dx, dy, dz, dA, O, dB int32
	var dC, dD, be, dE, E, F, G, H, I, dF, bf, dG, dH, dI, dJ, dK int32
	var bg, dL, dM, as, bh, dN, dO, dP, dQ, dR, dS, dT, bi, dU, dV, at int32
	var dW, au, av, dX, bj, dY, dZ, d0, d1, d2, d3, d4, d5, bk, d6, d7 int32
	var d8, d9, ea, P, aw, ax, ay, az, eb, ec, ed, aA, aB, aC, aD, aE int32
	var ee, bl, ef, eg, eh, ei, ej, ek, el, bm, em, en, eo, ep, eq, er int32
	var es, bn, et, eu, aF, ev, bo, bp, ew, ex, ey, ez, eA, eB, eC, bq int32
	var eD, eE, eF, eG, eH, eI, eJ, br, bs, bt, bu, bv, eK, bw, eL, eM int32
	var eN, eO, eP, eQ, eR, Q, eS, eT, eU, eV, eW, eX, eY, aG, eZ, bx int32
	var e0, e1, aH, e2, by, e3, e4, bz, bA, e5, e6, e7, e8, e9, bB, fa int32
	var fb, fc, fd, fe, ff, fg, i, j, k, l, n, o, fh, fi, fj, fk int32
	var fl, fm, A, fn, fo, fp int32
	var fq, fr int64
	J = 0
	bC = m.G1
	if bC == 2 {
		goto l
	}
	c = l0
	t = l1
	p = l2
	aI = J
	aJ = J
	x = J
m:
	bN = m.G1
	if bN == 2 {
		goto n
	}
	f = J
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	d = aI
	B = aJ
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	C = B
s:
	bY = m.G1
	aL = 0
	if base.B2i32(bY == aL)|base.B2i32(f == aL) != 0 {
		goto t
	}
	y = t
u:
	cB = m.G1
	if cB != 0 {
		goto v
	}
	z = y + 16
w:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	e = p
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	an = y
	q = C
	r = z
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	ap = an
C:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	dq = m.G1
	if dq == 0 {
		goto F
	}
	bb = ap
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	N = c
	s = bb
I:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	ar = N
K:
	dw = m.G1
	if dw != 0 {
		goto L
	}
	D = base.B2i32(ar == 0)
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	O = D
O:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	dD = m.G1
	if dD == 0 {
		goto R
	}
	be = O
S:
	dE = m.G1
	if dE == 0 {
		goto T
	}
	E = be
	F = s
	G = e
	H = q
	I = r
b:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	ea = m.G1
	if ea == 0 {
		goto W
	}
	P = E
	aw = F
	ax = G
	ay = H
	az = I
X:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	ed = m.G1
	if ed == 0 {
		goto aa
	}
	aA = P
	aB = aw
	aC = ax
	aD = ay
	aE = az
ab:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
ad:
	eJ = m.G1
	if eJ == 0 {
		goto ae
	}
	br = aA
	bs = aB
	bt = aC
	bu = aD
	bv = aE
af:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
ah:
	fg = m.G1
	if fg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bH
	t = bM
	p = bI
	aI = bJ
	aJ = bK
	x = bL
	goto m
a:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = o
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 24
	m.StepsLeft = b
	return 0
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	f = bT
	goto o
p:
	bV = m.G0
	aK = bV - 32
	m.G0 = aK
	d = aK
	B = base.B2i32(c == 0)
	goto q
r:
	if B != 0 {
		E = c
		F = t
		G = p
		H = B
		I = x
		goto b
	}
	if c&3 != 0 {
		E = c
		F = t
		G = p
		H = B
		I = x
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	R = bX & 8
	if R != 0 {
		E = c
		F = t
		G = p
		H = R
		I = x
		goto b
	}
	C = R
	goto s
t:
	S = 0
	bZ = m.G1
	if bZ == 2 {
		goto aj
	}
	g = t
	aM = S
	U = S
ak:
	b7 = m.G1
	if b7 == 2 {
		goto al
	}
	V = S
am:
	ce = m.G1
	if ce == 0 {
		goto an
	}
	X = aM
ao:
	ch = m.G1
	aP = 0
	if base.B2i32(ch == aP)|base.B2i32(V == aP) != 0 {
		goto ap
	}
	u = X
aq:
	ck = m.G1
	if ck != 0 {
		goto ar
	}
	Z = base.B2i32(u == 0)
as:
	cl = m.G1
	if cl == 0 {
		goto at
	}
au:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(V == 1) != 0 {
		goto av
	}
	aR = u
aw:
	aS = aR
ax:
	cq = m.G1
	if cq == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cA = m.G1
	if cA == 1 {
		i = c
		j = t
		k = p
		l = C
		n = x
		o = 0
		goto a
	}
	y = ab
	goto u
aj:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = b4
	aM = b6
	U = b5
	goto ak
g:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aV
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = g
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aU
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	ab = 0
	goto c
al:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	V = cd
	goto am
an:
	cf = base.B2i32(g == 0)
	if g == 0 {
		W = cf
		goto d
	}
	aN = g & 3
	if aN != 0 {
		W = aN
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	cg = base.B2i32(aO&31 != 5)
	if aO&31 != 5 {
		W = cg
		goto d
	}
	ab = g
	goto c
d:
	X = W
	goto ao
ap:
	Y = 0
	m.StepsLeft = b - 1
	ci = Fn10915(m, g, 3473, Y, Y)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aT = X
		aU = U
		aV = Y
		goto g
	}
	u = ci
	goto aq
ar:
	Z = U
	goto as
at:
	if Z != 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if cm&31 == 5 {
		aS = u
		goto ax
	}
h:
	goto au
av:
	m.StepsLeft = b - 1
	co = Fn7672(m, g)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cp = m.G1
	if cp == aQ {
		aT = u
		aU = Z
		aV = aQ
		goto g
	}
	aR = co
	goto aw
ay:
	ab = aS
	goto c
v:
	z = x
	goto w
x:
	ac = 0
	cD = m.G1
	if cD == 2 {
		goto az
	}
	h = p
	aW = ac
	ae = ac
aA:
	cL = m.G1
	if cL == 2 {
		goto aB
	}
	af = ac
aC:
	cS = m.G1
	if cS == 0 {
		goto aD
	}
	ah = aW
aE:
	cV = m.G1
	aZ = 0
	if base.B2i32(cV == aZ)|base.B2i32(af == aZ) != 0 {
		goto aF
	}
	v = ah
aG:
	cY = m.G1
	if cY != 0 {
		goto aH
	}
	aj = base.B2i32(v == 0)
aI:
	cZ = m.G1
	if cZ == 0 {
		goto aJ
	}
aK:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(af == 1) != 0 {
		goto aL
	}
	a1 = v
aM:
	a2 = a1
aN:
	c4 = m.G1
	if c4 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = 1
	de = m.G1
	if de == a6 {
		i = c
		j = y
		k = p
		l = C
		n = z
		o = a6
		goto a
	}
	e = al
	goto y
az:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h = cI
	aW = cK
	ae = cJ
	goto aA
i:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = a5
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = a4
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	al = 0
	goto e
aB:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	af = cR
	goto aC
aD:
	cT = base.B2i32(h == 0)
	if h == 0 {
		ag = cT
		goto f
	}
	aX = h & 3
	if aX != 0 {
		ag = aX
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	cU = base.B2i32(aY&31 != 5)
	if aY&31 != 5 {
		ag = cU
		goto f
	}
	al = h
	goto e
f:
	ah = ag
	goto aE
aF:
	ai = 0
	m.StepsLeft = b - 1
	cW = Fn10915(m, h, 3473, ai, ai)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		a3 = ah
		a4 = ae
		a5 = ai
		goto i
	}
	v = cW
	goto aG
aH:
	aj = ae
	goto aI
aJ:
	if aj != 0 {
		goto j
	}
	if v&3 != 0 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c0&31 == 5 {
		a2 = v
		goto aN
	}
j:
	goto aK
aL:
	m.StepsLeft = b - 1
	c2 = Fn7672(m, h)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c3 = m.G1
	if c3 == a0 {
		a3 = v
		a4 = aj
		a5 = a0
		goto i
	}
	a1 = c2
	goto aM
aO:
	al = a2
	goto e
z:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dg&32 != 0 {
		goto aP
	}
	a7 = z
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a7
	di = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = di
	am = e + 16
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dj&32 != 0 {
		goto aR
	}
	a8 = am
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a8
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if dm&31 != 12 {
		P = c
		aw = am
		ax = e
		ay = C
		az = z
		goto X
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = a9 & -2
	an = ba
	q = ba
	r = a9
	goto A
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	a7 = dh
	goto aQ
aR:
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	a8 = dk
	goto aS
B:
	K = an
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 25615252 {
		bb = K
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if ao != 0 {
		K = ao
		goto aT
	}
	ap = ao
	goto C
D:
	m.StepsLeft = b - 1
	Fn5139(m, q, 25615252)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = c
		j = ap
		k = e
		l = q
		n = r
		o = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bc = c + 20
	if r&1 == 0 {
		goto aU
	}
	L = bc
aV:
	aq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aq == 0 {
		aA = L
		aB = aq
		aC = e
		aD = q
		aE = r
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = -1
	fq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fr
	N = d + 8
	s = aq
	goto I
aU:
	ds = *(*int32)(unsafe.Add(a, uint32(bc)))
	L = ds
	goto aV
J:
	bd = 1
	m.StepsLeft = b - 1
	du = Fn269(m, s, N, d, bd)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bd {
		i = N
		j = s
		k = e
		l = q
		n = r
		o = 3
		goto a
	}
	ar = du
	goto K
L:
	D = ar
	goto M
N:
	if D != 0 {
		be = D
		goto S
	}
	dy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dy & -3
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	if dz == 63 {
		br = D
		bs = s
		bt = e
		bu = q
		bv = r
		goto af
	}
	dA = *(*int32)(unsafe.Add(a, _consts[2]))
	O = dA
	goto O
P:
	m.StepsLeft = b - 1
	Fn5099(m, O, 25291803, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = O
		j = s
		k = e
		l = q
		n = r
		o = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
U:
	bf = 0
	dG = m.G1
	if dG == 2 {
		goto aW
	}
	as = 25316377
	bh = bf
aX:
	dN = m.G1
	if dN == 2 {
		goto aY
	}
	bi = bf
aZ:
	dU = m.G1
	if dU == 0 {
		goto a0
	}
	au = as
	av = bh
a1:
	dX = m.G1
	bj = 0
	if base.B2i32(dX == bj)|base.B2i32(bi == bj) != 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
a5:
	d9 = m.G1
	if d9 == 1 {
		i = E
		j = F
		k = G
		l = H
		n = I
		o = 5
		goto a
	}
	goto V
aW:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bg)))
	dM = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	as = dL
	bh = dM
	goto aX
a6:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = au
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = av
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	goto a5
aY:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bi = dT
	goto aZ
a0:
	dV = m.G0
	at = dV - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	dW = *(*int32)(unsafe.Add(a, _consts[3]))
	au = dW
	av = at
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5099(m, au, 25203213, av)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto a6
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn5140(m, P, 25238352)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		i = P
		j = aw
		k = ax
		l = ay
		n = az
		o = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bl = 0
	ef = m.G1
	if ef == 2 {
		goto a7
	}
	bm = bl
a8:
	em = m.G1
	if em == 2 {
		goto a9
	}
	bn = bl
ba:
	et = m.G1
	if et == 0 {
		goto bb
	}
	aF = bm
bc:
	ev = m.G1
	bo = 0
	if base.B2i32(ev == bo)|base.B2i32(bn == bo) != 0 {
		goto bd
	}
be:
	ex = m.G1
	if ex == 0 {
		goto bf
	}
bg:
	eI = m.G1
	if eI == 1 {
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = 7
		goto a
	}
	goto ad
a7:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bm = el
	goto a8
bh:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bp
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + bq
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aF
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bq
	goto bg
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bn = es
	goto ba
bb:
	eu = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = eu
	goto bc
bd:
	bp = 0
	m.StepsLeft = b - 1
	Fn5099(m, aF, 25270328, bp)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bw = 0
	eL = m.G1
	if eL == 2 {
		goto bi
	}
	Q = bw
bj:
	eS = m.G1
	if eS == 2 {
		goto bk
	}
	aG = bw
bl:
	eZ = m.G1
	bx = 0
	if base.B2i32(eZ == bx)|base.B2i32(aG == bx) != 0 {
		goto bm
	}
	aH = Q
bn:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aG == 1) != 0 {
		goto bo
	}
bp:
	e4 = m.G1
	if e4 == 0 {
		goto bq
	}
br:
	ff = m.G1
	if ff == 1 {
		i = br
		j = bs
		k = bt
		l = bu
		n = bv
		o = 8
		goto a
	}
	goto ah
bi:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	Q = eR
	goto bj
k:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bA
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + bB
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bz
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + bB
	goto br
bk:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aG = eY
	goto bl
bm:
	m.StepsLeft = b - 1
	e0 = Fn5231(m, Q)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		bz = Q
		bA = 0
		goto k
	}
	aH = e0
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5273(m, aH)
	a = m.M
	b = m.StepsLeft
	by = 1
	e3 = m.G1
	if e3 == by {
		bz = aH
		bA = by
		goto k
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1369(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aZ, a0, a1, a2, a3, l, a4, a5, a6, a7, a8, a9, b, y, an int32
	var z, g, h, ba, bb, bc, bd, be, bf, bg, p, bh, bi, q, bj, V int32
	var bk, W, bl, ao, bm, A, bn, bo, bp, B, C, r, bq, ap, br, bs int32
	var e, bt, bu, bv, aq, ar, D, X, as, Y, E, Z, at, aa, au, av int32
	var aw, ab, ax, ay, ac, ad, i, n, bw, F, ae, bx, by, az, bz, j int32
	var bA, aA, bB, G, H, bC, aB, af, bD, ag, aC, aD, aE, bE, I, ah int32
	var ai, bF, bG, bH, f, s, t, u, v, w, bI, bJ, bK, bL, J, aF int32
	var aG, aH, aI, aJ, bM, bN, aK, aL, d, aM, x, aN, aO, aP, bO, bP int32
	var bQ, aj, K, bR, bS, bT, aQ, bU, aR, aS, L, bV, aT, aU, bW, N int32
	var O, P, Q, R, S, T, bX, bY, bZ, b0, b1, b2, o, b3, b4, b5 int32
	var ak, aV, b6, U, b7, b8, b9, al, aW, aX, ca, aY, am int64
	k = 0
	aZ = m.G1
	if aZ == 2 {
		goto d
	}
	b = l0
	y = k
	an = k
	z = k
	g = k
	h = k
e:
	ba = m.G1
	if ba == 2 {
		goto f
	}
	p = k
g:
	bh = m.G1
	if bh == 0 {
		goto h
	}
	q = an
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	B = y
	C = q
	r = z
k:
	bq = m.G1
	ap = 0
	if base.B2i32(bq == ap)|base.B2i32(p == ap) != 0 {
		goto l
	}
	e = C
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	ac = B
	ad = r
	i = g
	n = h
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	F = ac
	ae = ad
q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
	j = F
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	G = j
	H = ae
v:
	bC = m.G1
	if bC == 0 {
		goto w
	}
	I = b
	ah = G
	ai = H
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	f = I
	s = ah
	t = e
	u = ai
	v = i
	w = n
a:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	J = f
	aF = s
	aG = t
	aH = u
	aI = v
	aJ = w
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	aL = aF
E:
	d = J
	aM = aL
	x = aG
	aN = aH
	aO = aI
	aP = aJ
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	aj = aM
	K = aN
H:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
J:
	bT = m.G1
	if bT != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aQ <= 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	aR = aQ
M:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aR + 1
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bV + L
	aT = aS
N:
	aU = aT
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = a4
	y = a9
	an = a5
	z = a6
	g = a7
	h = a8
	goto e
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = S
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = c
	return 0
f:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	p = bg
	goto g
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	q = bi
	goto i
j:
	switch q {
	case 0:
	case 1:
		f = b
		s = y
		t = q
		u = z
		v = g
		w = h
		goto a
	default:
		d = b
		aM = y
		x = q
		aN = z
		aO = g
		aP = h
		goto F
	}
	V = -1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if bk&64 != 0 {
		aU = V
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bl) < uint32(W) {
		goto Q
	}
R:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = base.B2i32(A == 0)
	if A == 0 {
		f = b
		s = bn
		t = A
		u = V
		v = g
		w = h
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	B = bp
	C = A
	r = bo
	goto k
Q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(W-1))))
	bm = base.B2i32(ao != 10)
	if ao != 10 {
		f = b
		s = bm
		t = W
		u = V
		v = g
		w = h
		goto a
	}
	goto R
l:
	m.StepsLeft = c - 1
	br = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, b, C, B)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		N = b
		O = B
		P = C
		Q = r
		R = g
		S = h
		T = 0
		goto b
	}
	e = br
	goto m
n:
	bu = base.B2i32(e == 0)
	if e == 0 {
		f = b
		s = bu
		t = e
		u = r
		v = g
		w = h
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv + 1
	aq = b + 248
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = 0
	ak = *(*int64)(unsafe.Add(a, uint32(aq)))
	if D == X {
		am = ak
		goto c
	}
	as = D & 3
	if 4 <= uint32(D) {
		goto S
	}
	aW = ak
	at = X
T:
	aa = ar + at
	aX = aW
	au = as
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aY = (aX ^ ca) * 1099511628211
	av = 1
	aw = au - av
	if aw != 0 {
		aa = aa + av
		aX = aY
		au = aw
		goto U
	}
	am = aY
c:
	*(*int64)(unsafe.Add(a, uint32(aq))) = am
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = ab
	ad = ax
	i = ay
	n = base.B2i32(ax < ay)
	goto o
S:
	aV = ak
	Y = X
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = ar + Y
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(E))))
	U = 1099511628211
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	al = ((((aV^b6)*U^b7)*U^b8)*U ^ b9) * U
	Z = Y + 4
	if D&-4 != Z {
		aV = al
		Y = Z
		goto V
	}
	if as == 0 {
		am = al
		goto c
	}
	aW = al
	at = Z
	goto T
p:
	if n != 0 {
		G = ac
		H = ad
		goto v
	}
	F = i<<3 + 12
	ae = 0
	goto q
r:
	m.StepsLeft = c - 1
	by = Fn5838(m, F)
	a = m.M
	c = m.StepsLeft
	az = 1
	bz = m.G1
	if bz == az {
		N = b
		O = F
		P = e
		Q = ae
		R = i
		S = n
		T = az
		goto b
	}
	j = by
	goto s
t:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bB))) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i << 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	goto u
w:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H + aB
	*(*int32)(unsafe.Add(a, uint32(H<<2+G+12))) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = base.B2i32(bD != aB)
	if ag == 0 {
		goto W
	}
	aE = af
X:
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	I = bE
	ah = aE
	ai = ag
	goto x
W:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(af+71))))
	aD = base.B2i32(aC&1 == 0)
	if aC&1 == 0 {
		J = b
		aF = aD
		aG = e
		aH = ag
		aI = i
		aJ = n
		goto C
	}
	aE = aD
	goto X
y:
	m.StepsLeft = c - 1
	Fn5099(m, I, 25252461, 0)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		N = I
		O = ah
		P = e
		Q = ai
		R = i
		S = n
		T = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bJ
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+240)))
	bL = bK | 64
	*(*uint16)(unsafe.Add(a, uint32(f)+240)) = uint16(bL)
	m.StepsLeft = c
	return -1
D:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(J)+240)))
	aK = bN & 57343
	*(*uint16)(unsafe.Add(a, uint32(J)+240)) = uint16(aK)
	aL = aK
	goto E
G:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aj = bQ
	K = bP
	goto H
I:
	m.StepsLeft = c - 1
	Fn1383(m, d, aj, K, 8001)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		N = d
		O = aj
		P = x
		Q = K
		R = aO
		S = aP
		T = 3
		goto b
	}
	goto J
K:
	aT = K
	goto N
L:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aR = bU
	goto M
P:
	m.StepsLeft = c
	return aU
}
func Fn1608(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, b7, b8, b9, ca, cb, j, cc, cd, ce, cf, cg, ch, D, aj, ak int32
	var E, aP, F, ci, e, cj, ck, cl, cm, cn, co, cp, h, cq, aQ, G int32
	var cr, cs, ct, cu, cv, H, cw, cx, cy, cz, f, k, w, aR, cA, cB int32
	var cC, cD, cE, cF, cG, al, cH, l, cI, cJ, aS, aT, aU, I, J, cK int32
	var am, aV, cL, aW, cM, cN, cO, aX, cP, aY, K, L, cQ, cR, an, cS int32
	var aZ, cT, cU, a0, a1, a2, a3, cV, cW, cX, cY, cZ, c0, N, c1, c2 int32
	var c3, a4, c4, c, c5, a5, d, O, c6, c7, a6, a7, P, Q, n, c8 int32
	var a8, c9, da, ao, x, y, db, a9, dc, dd, de, df, dg, ba, dh, di int32
	var R, bb, dj, ap, dk, dl, dm, dn, do, dp, dq, dr, bc, ds, dt, aq int32
	var du, bd, dv, dw, ar, dx, dy, dz, dA, dB, dC, be, dD, dE, dF, bf int32
	var bg, dG, S, dH, dI, dJ, T, dK, as, dL, dM, dN, bh, bi, at, au int32
	var U, bj, bk, bl, V, bm, W, g, X, av, bn, bo, aw, bp, bq, ax int32
	var ay, br, bs, bt, bu, bv, bw, bx, by, bz, bA, dO, bB, bC, bD, dP int32
	var bE, bF, dQ, dR, bG, dS, bH, dT, dU, bI, dV, dW, dX, dY, bJ, dZ int32
	var d0, bK, d1, d2, d3, d4, bL, bM, d5, d6, z, Y, Z, A, az, bN int32
	var d7, d8, aA, B, aa, C, aB, ab, d9, aC, ea, eb, ec, ed, ee, ac int32
	var ef, eg, eh, ei, ad, aD, bO, bP, ej, ek, el, em, en, eo, ep, bQ int32
	var eq, er, es, aE, aF, et, bR, eu, ev, bS, ew, ex, ey, ez, eA, eB int32
	var eC, ae, eD, eE, eF, bT, eG, af, eH, eI, ag, eJ, eK, eL, eM, eN int32
	var eO, bU, eP, eQ, aG, ah, eR, eS, eT, eU, eV, eW, eX, aH, eY, bV int32
	var eZ, e0, aI, e1, e2, bW, e3, bX, bY, e4, e5, e6, e7, e8, e9, bZ int32
	var fa, fb, fc, fd, aJ, aK, aL, aM, ai, aN, fe, b0, b1, b2, b3, b4 int32
	var b5, ff, fg, aO, fh, fi, fj, o, p, q, r, s, t, u, fk, fl int32
	var fm, fn, fo, fp, v, fq, fr, fs int32
	var b6 int64
	_ = e2
	i = 0
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	D = l0
	aj = i
	ak = i
	E = i
	aP = i
	F = i
o:
	ci = m.G1
	if ci != 0 {
		goto p
	}
	e = 2
q:
	cj = m.G1
	if cj == 2 {
		goto r
	}
	h = i
s:
	cq = m.G1
	aQ = 0
	if base.B2i32(cq == aQ)|base.B2i32(h == aQ) != 0 {
		goto t
	}
	c = D
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	d = aj
	O = ak
w:
	c6 = m.G1
	if c6 == 0 {
		goto x
	}
	P = O
	Q = E
	n = F
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	x = P
	y = Q
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	S = d
C:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	T = S
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	B = T
	aa = x
	C = y
	aB = e
	ab = n
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	af = aB
I:
	eH = m.G1
	if eH == 0 {
		goto J
	}
	ag = c
K:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
M:
	aJ = ag
	aK = B
	aL = aa
	aM = C
	ai = af
	aN = ab
d:
	fe = m.G1
	if fe == 0 {
		goto N
	}
	b0 = aJ
	b1 = aK
	b2 = aL
	b3 = aM
	b4 = ai
	b5 = aN
O:
	ff = m.G1
	if ff == 0 {
		goto P
	}
	aO = b0
Q:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	fj = m.G1
	if fj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = cc
	aj = ch
	ak = cd
	E = ce
	aP = cf
	F = cg
	goto o
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = u
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 24
	m.StepsLeft = b
	return 0
p:
	e = aP
	goto q
r:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	h = cp
	goto s
t:
	G = 0
	cr = m.G1
	if cr == 2 {
		goto U
	}
	f = D
	k = 25746524
	w = G
	aR = G
V:
	cA = m.G1
	if cA == 2 {
		goto W
	}
	al = G
X:
	cH = m.G1
	if cH != 0 {
		goto Y
	}
	l = base.B2i32(f == 0)
Z:
	cI = m.G1
	if cI == 0 {
		goto aa
	}
	aU = G
	I = w
	J = l
ab:
	cK = m.G1
	if cK == 0 {
		goto ac
	}
ad:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(al == aW) != 0 {
		goto ae
	}
af:
	cN = m.G1
	if cN == 0 {
		goto ag
	}
ah:
	cO = m.G1
	if cO == 0 {
		goto ai
	}
	K = I
	L = J
c:
	cQ = m.G1
	if cQ == 0 {
		goto aj
	}
	an = k
ak:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(al == 1) != 0 {
		goto al
	}
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c4 = m.G1
	if c4 == 1 {
		o = D
		p = aj
		q = ak
		r = E
		s = e
		t = F
		u = 0
		goto a
	}
	c = a4
	goto u
U:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f = cw
	k = cx
	w = cz
	aR = cy
	goto V
f:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a1
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a4 = 0
	goto e
W:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	al = cG
	goto X
Y:
	l = aR
	goto Z
aa:
	if l != 0 {
		K = w
		L = l
		goto c
	}
	if f&3 != 0 {
		K = w
		L = l
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ&31 != 12 {
		K = w
		L = l
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aT = aS & -2
	aU = aT
	I = aS
	J = aT
	goto ab
ac:
	am = aU
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == am {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(am+52)))
	if aV != 0 {
		am = aV
		goto ao
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5139(m, J, k)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		a0 = k
		a1 = I
		a2 = J
		a3 = 0
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aX = f + 20
	if I&1 != 0 {
		goto ap
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cP
aq:
	a4 = aY
	goto e
ap:
	aY = aX
	goto aq
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	an = cR
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5140(m, f, an)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cT = m.G1
	if cT == aZ {
		a0 = an
		a1 = K
		a2 = L
		a3 = aZ
		goto f
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = a5
	O = base.B2i32(a5 == 2)
	goto w
x:
	if O != 0 {
		b0 = c
		b1 = d
		b2 = O
		b3 = E
		b4 = e
		b5 = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = c7 & -2
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = base.B2i32(a7 <= a6)
	Q = a6
	n = a7
	goto y
z:
	if P != 0 {
		aJ = c
		aK = d
		aL = P
		aM = Q
		ai = e
		aN = n
		goto d
	}
	a8 = d + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c9&32 != 0 {
		goto ar
	}
	ao = a8
as:
	x = ao + n
	y = ao + Q
	goto A
ar:
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	ao = da
	goto as
B:
	a9 = 0
	dc = m.G1
	if dc == 2 {
		goto at
	}
	R = d
	bb = a9
au:
	dj = m.G1
	if dj != 0 {
		goto av
	}
	ap = 0
aw:
	dk = m.G1
	dl = m.G1
	if dl == 2 {
		goto ax
	}
	bc = a9
ay:
	if base.B2i32(dk == 0)|base.B2i32(bc == 0) != 0 {
		goto az
	}
	aq = R
aA:
	du = m.G1
	if du == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = 1
	dG = m.G1
	if dG == bg {
		o = c
		p = d
		q = x
		r = y
		s = e
		t = n
		u = bg
		goto a
	}
	S = bf
	goto C
aC:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(be))) = R
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ap
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bf = 0
	goto g
at:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	di = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	R = dh
	bb = di
	goto au
av:
	ap = bb
	goto aw
ax:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bc = dr
	goto ay
az:
	m.StepsLeft = b - 1
	ds = Fn4623(m, R)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aC
	}
	aq = ds
	goto aA
aB:
	if aq < 0 {
		ar = ap
		goto h
	}
	bd = aq & 16777215
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
	if dv <= bd {
		ar = 0
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[6])))
	ar = dw
h:
	bf = ar
	goto g
D:
	m.StepsLeft = b - 1
	dI = Fn4667(m, y, x, S)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		o = c
		p = S
		q = x
		r = y
		s = e
		t = n
		u = 2
		goto a
	}
	T = dI
	goto E
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dL | 1
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bh = dN - as
	if T < bh {
		goto aD
	}
	bi = bh
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as + bi
	at = c + 16
	au = 0
	U = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if U <= au {
		goto i
	}
	bj = U & 3
	bk = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bl = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if 4 <= uint32(U) {
		goto aF
	}
	bp = au
aG:
	bq = bp << 2
	ax = bl + bq
	ay = bq + bk
	br = bj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs
	*(*int32)(unsafe.Add(a, uint32(ay))) = bs
	bt = 4
	bu = br - 1
	if bu != 0 {
		ax = ax + bt
		ay = ay + bt
		br = bu
		goto aH
	}
i:
	bv = 4
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	if bw == 0 {
		goto aI
	}
	if bv <= bw {
		goto aJ
	}
	bA = c + 24
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = 16
	m.StepsLeft = b - 1
	bC = Fn12773(m, dO, bB)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC
	bD = c + 28
	dP = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = b - 1
	bE = Fn12773(m, dP, bB)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
aK:
	*(*int32)(unsafe.Add(a, uint32(at))) = bv
aJ:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 1
	bG = 0
aL:
	if bG != 0 {
		goto aM
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dU != 1 {
		goto aN
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dY
aO:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	z = bJ
	Y = d0
aP:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if A < z {
		aJ = c
		aK = z
		aL = Y
		aM = Z
		ai = e
		aN = A
		goto d
	}
	if Y < A {
		goto aQ
	}
	az = A
aR:
	bN = Z + 16
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if d7&32 != 0 {
		goto aS
	}
	aA = bN
aT:
	B = az - z
	aa = az
	C = z + aA
	aB = aA
	ab = A
	goto G
aD:
	bi = T
	goto aE
aF:
	V = 0
	bm = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = V + bl
	g = -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	X = V + bk
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	av = 4
	*(*int32)(unsafe.Add(a, uint32(W+av))) = g
	*(*int32)(unsafe.Add(a, uint32(X+av))) = g
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(W+bn))) = g
	*(*int32)(unsafe.Add(a, uint32(X+bn))) = g
	bo = 12
	*(*int32)(unsafe.Add(a, uint32(W+bo))) = g
	*(*int32)(unsafe.Add(a, uint32(X+bo))) = g
	aw = bm + av
	if U&2147483644 != aw {
		V = V + 16
		bm = aw
		goto aU
	}
	if bj == 0 {
		goto i
	}
	bp = aw
	goto aG
j:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	z = bM + bL
	Y = d6 + bM
	goto aP
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2 - d3
	d4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = d4
	goto j
b:
	bF = c + 24
	dQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = b - 1
	Fn12770(m, dQ)
	a = m.M
	b = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn12770(m, dR)
	a = m.M
	b = m.StepsLeft
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(bF))) = b6
	*(*int64)(unsafe.Add(a, uint32(at))) = b6
	bG = -5
	goto aL
aI:
	bx = 16
	m.StepsLeft = b - 1
	by = Fn12767(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+24))) = by
	m.StepsLeft = b - 1
	bz = Fn12767(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bz
	if by == 0 {
		goto b
	}
	if bz != 0 {
		goto aK
	}
	goto b
aM:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dT != 0 {
		bJ = bH
		goto aO
	}
	bL = bH
	goto j
aQ:
	az = Y
	goto aR
aS:
	d8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	aA = d8
	goto aT
H:
	aC = 0
	ea = m.G1
	if ea == 2 {
		goto aV
	}
	ad = C
	aD = B
	bO = aC
	bP = aC
aW:
	ej = m.G1
	if ej == 2 {
		goto aX
	}
	bQ = aC
aY:
	eq = m.G1
	if eq == 0 {
		goto aZ
	}
	aE = bO
	aF = bP
a0:
	et = m.G1
	bR = 0
	if base.B2i32(et == bR)|base.B2i32(bQ == bR) != 0 {
		goto a1
	}
	bS = ad
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eG = m.G1
	if eG == 1 {
		o = c
		p = B
		q = aa
		r = C
		s = aB
		t = ab
		u = 3
		goto a
	}
	af = bT
	goto I
aV:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ef
	aD = eg
	bO = ei
	bP = eh
	goto aW
a4:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aE
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bT = 0
	goto k
aX:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bQ = ep
	goto aY
aZ:
	er = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	es = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aE = er
	aF = es
	goto a0
a1:
	m.StepsLeft = b - 1
	eu = Fn9554(m, aE, ad, aD, aF)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto a4
	}
	bS = eu
	goto a2
a3:
	bT = bS
	goto k
J:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = eI
	goto K
L:
	eK = m.G1
	if eK == 2 {
		goto a5
	}
	aG = af
	ah = ag
a6:
	eR = m.G1
	if eR == 2 {
		goto a7
	}
	aH = 0
a8:
	eY = m.G1
	bV = 0
	if base.B2i32(eY == bV)|base.B2i32(aH == bV) != 0 {
		goto a9
	}
	aI = ah
ba:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aH == 1) != 0 {
		goto bb
	}
l:
	fd = m.G1
	if fd == 1 {
		o = ag
		p = B
		q = aa
		r = C
		s = af
		t = ab
		u = 4
		goto a
	}
	goto M
a5:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bU)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aG = eP
	ah = eQ
	goto a6
m:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bY
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aG
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	goto l
a7:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aH = eX
	goto a8
a9:
	m.StepsLeft = b - 1
	eZ = Fn4623(m, ah)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bX = ah
		bY = 0
		goto m
	}
	aI = eZ
	goto ba
bb:
	m.StepsLeft = b - 1
	e2 = Fn4656(m, aG, aI)
	a = m.M
	b = m.StepsLeft
	bW = 1
	e3 = m.G1
	if e3 == bW {
		bX = aI
		bY = bW
		goto m
	}
	goto l
N:
	m.StepsLeft = b
	return ai
P:
	fg = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = fg
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5099(m, aO, 25186807, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		o = aO
		p = b1
		q = b2
		r = b3
		s = b4
		t = b5
		u = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1614(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, bv, bw, bx, by, j, bz, bA, bB, bC, bD, bE, bF, D, E int32
	var aq, ar, F, t, u, bG, bH, bI, bJ, bK, bL, bM, v, bN, aK, G int32
	var bO, bP, bQ, bR, bS, H, bT, bU, bV, bW, g, n, w, aL, bX, bY int32
	var bZ, b0, b1, b2, b3, as, b4, o, b5, b6, aM, aN, aO, I, J, b7 int32
	var at, aP, b8, aQ, b9, ca, cb, aR, cc, aS, K, L, cd, ce, au, cf int32
	var aT, cg, ch, aU, aV, aW, aX, ci, cj, ck, cl, cm, cn, N, co, cp int32
	var cq, aY, cr, c, cs, aZ, e, O, ct, cu, a0, a1, cv, k, p, h int32
	var cw, cx, a2, a3, av, cy, aw, cz, cA, cB, cC, cD, ax, cE, cF, cG int32
	var P, a4, ay, cH, cI, cJ, cK, cL, cM, cN, Q, cO, cP, a5, x, cQ int32
	var a6, cR, cS, y, cT, R, cU, S, cV, cW, cX, T, cY, a7, cZ, c0 int32
	var U, c1, c2, c3, az, c4, c5, c6, aA, aB, aC, c7, c8, c9, da, db int32
	var dc, aD, dd, de, df, a8, dg, dh, a9, di, ba, bb, q, V, z, dj int32
	var bc, dk, bd, dl, be, bf, W, X, f, r, A, dm, B, dn, bg, s int32
	var bh, bi, do, dp, Y, dq, Z, bj, bk, bl, d, aa, aE, ab, ac, ad int32
	var bm, aF, aG, ae, aH, aI, dr, ds, dt, bn, af, ag, ah, C, du, bo int32
	var bp, bq, br, bs, bt, dv, dw, aJ, dx, dy, dz, ai, aj, ak, al, am int32
	var an, ao, ap, dA, dB, dC, dD, dE, dF, l, dG, dH, dI int32
	i = 0
	bu = m.G1
	if bu == 2 {
		goto n
	}
	D = l0
	E = i
	aq = i
	ar = i
	F = i
	t = i
	u = i
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	v = i
q:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(v == aK) != 0 {
		goto r
	}
	c = ar
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	e = D
	O = aq
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	k = E
	p = O
	h = F
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	av = k
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	ba = e
	bb = p
C:
	q = ba
	V = av
	z = bb
b:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	W = q
	X = V
	f = z
	r = t
	A = u
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	ae = W
	aH = X
	aI = h
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(v == 2) != 0 {
		goto H
	}
	bn = r
I:
	af = ae
	ag = aH
	ah = aI
	C = bn
c:
	du = m.G1
	if du == 0 {
		goto J
	}
	bo = af
	bp = ag
	bq = f
	br = ah
	bs = C
	bt = A
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aJ = bo
M:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(v == 3) != 0 {
		goto N
	}
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = bz
	E = bF
	aq = bE
	ar = bA
	F = bB
	t = bC
	u = bD
	goto o
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ap
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ao
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	m.StepsLeft = b
	return 0
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	v = bM
	goto q
r:
	G = 0
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	g = D
	n = 25746524
	w = G
	aL = G
R:
	bX = m.G1
	if bX == 2 {
		goto S
	}
	as = G
T:
	b4 = m.G1
	if b4 != 0 {
		goto U
	}
	o = base.B2i32(g == 0)
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	aO = G
	I = w
	J = o
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	aQ = 0
	if base.B2i32(b8 == aQ)|base.B2i32(as == aQ) != 0 {
		goto aa
	}
ab:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	K = I
	L = J
d:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	au = n
ag:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(as == 1) != 0 {
		goto ah
	}
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		ai = D
		aj = E
		ak = aq
		al = ar
		am = F
		an = t
		ao = u
		ap = 0
		goto a
	}
	c = aY
	goto s
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g = bT
	n = bU
	w = bW
	aL = bV
	goto R
h:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aX
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aV
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	aY = 0
	goto g
S:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto T
U:
	o = aL
	goto V
W:
	if o != 0 {
		K = w
		L = o
		goto d
	}
	if g&3 != 0 {
		K = w
		L = o
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b6&31 != 12 {
		K = w
		L = o
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aN = aM & -2
	aO = aN
	I = aM
	J = aN
	goto X
Y:
	at = aO
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == at {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aP != 0 {
		at = aP
		goto ak
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5139(m, J, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aU = n
		aV = I
		aW = J
		aX = 0
		goto h
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aR = g + 20
	if I&1 != 0 {
		goto al
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cc
am:
	aY = aS
	goto g
al:
	aS = aR
	goto am
af:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	au = ce
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5140(m, g, au)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cg = m.G1
	if cg == aT {
		aU = au
		aV = K
		aW = L
		aX = aT
		goto h
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aZ
	O = base.B2i32(aZ == 2)
	goto u
v:
	if O != 0 {
		bo = e
		bp = E
		bq = O
		br = F
		bs = t
		bt = u
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cu & -2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = int32(uint32(a0)>>22) & 127
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	k = a1
	p = a0
	h = base.B2i32(a1 == cv)
	goto w
x:
	if h != 0 {
		q = e
		V = k
		z = p
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	if cx == k {
		q = e
		V = k
		z = p
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	a3 = base.B2i32(a2 == k)
	if a2 == k {
		q = e
		V = a3
		z = p
		goto b
	}
	av = a3
	goto y
z:
	aw = 0
	cz = m.G1
	if cz == 2 {
		goto an
	}
	P = e
	a4 = aw
	ay = aw
ao:
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	Q = aw
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	x = a4
as:
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(Q == a6) != 0 {
		goto at
	}
	y = P
au:
	cT = m.G1
	if cT != 0 {
		goto av
	}
	R = base.B2i32(y == -1)
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	T = y
ay:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(Q == 1) != 0 {
		goto az
	}
aA:
	c0 = m.G1
	if c0 == 0 {
		goto aB
	}
	U = T
i:
	c1 = m.G1
	if c1 == 0 {
		goto aC
	}
	az = U
aD:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(Q == 2) != 0 {
		goto aE
	}
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
j:
	a8 = 1
	dg = m.G1
	if dg == a8 {
		ai = e
		aj = av
		ak = p
		al = c
		am = h
		an = t
		ao = u
		ap = a8
		goto a
	}
	goto A
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)))
	cF = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	P = cE
	a4 = cG
	ay = cF
	goto ao
e:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aC
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto j
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	Q = cN
	goto aq
ar:
	cP = m.G0
	a5 = cP - 16
	m.G0 = a5
	x = a5
	goto as
at:
	m.StepsLeft = b - 1
	cR = Fn4623(m, P)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aA = P
		aB = ay
		aC = 0
		goto e
	}
	y = cR
	goto au
av:
	R = ay
	goto aw
ax:
	if R != 0 {
		cX = *(*int32)(unsafe.Add(a, _consts[11]))
		T = cX
		goto ay
	}
	if 3 <= uint32(y) {
		goto aH
	}
aI:
	m.G0 = x + 16
	goto j
aH:
	m.StepsLeft = b - 1
	S = Fn4630(m, y)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if cV != 1 {
		U = S
		goto i
	}
	m.StepsLeft = b - 1
	cW = Fn4620(m, S)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		U = S
		goto i
	}
	goto aI
az:
	m.StepsLeft = b - 1
	Fn5099(m, T, 25187130, 0)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cZ = m.G1
	if cZ == a7 {
		aA = T
		aB = R
		aC = a7
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[12]))
	az = c3
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5099(m, az, 25206289, x)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aA = az
		aB = R
		aC = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = a9
	bb = di
	goto C
D:
	bc = q + 16
	if z&8192 != 0 {
		goto aJ
	}
	bd = bc
aK:
	dl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = dl - be
	W = base.B2i32(bf <= 0)
	X = bd
	f = bf
	r = 2
	A = be
	goto E
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dk
	goto aK
F:
	if W != 0 {
		af = W
		ag = X
		ah = h
		C = r
		goto c
	}
	B = X + A
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bg = (dn - 43) & 253
	s = base.B2i32(bg == 0)
	if bg != 0 {
		goto aL
	}
	bh = 4
aM:
	if uint32(f) < uint32(bh) {
		d = s
		aa = h
		goto f
	}
	bi = s + B
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if do != 48 {
		d = s
		aa = h
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if dp != 120 {
		d = s
		aa = h
		goto f
	}
	Y = s | 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(B+Y))))
	Z = base.I32_extend8_s(dq)
	if uint32(Z-103) < 4294967290 {
		goto aN
	}
	bj = Y
aO:
	if uint32(Z-71) < 4294967290 {
		goto aP
	}
	bk = Y
aQ:
	if uint32(Z-58) < 4294967286 {
		goto aR
	}
	bl = Y
aS:
	d = bl
	aa = Z
f:
	aE = base.B2i32(uint32(f) <= uint32(d))
	if uint32(f) <= uint32(d) {
		af = d
		ag = aE
		ah = aa
		C = r
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	if 4294967285 < uint32(base.I32_extend8_s(ab)-58) {
		goto k
	}
	switch ab&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		af = d
		ag = aE
		ah = ab
		C = r
		goto c
	}
aL:
	bh = 3
	goto aM
aN:
	bj = s
	goto aO
aP:
	bk = bj
	goto aQ
aR:
	bl = bk
	goto aS
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	if uint32(f) <= uint32(d) {
		aF = d
		aG = aE
		goto l
	}
	ac = d
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+B))))
	if 4294967285 < uint32(base.I32_extend8_s(ad)-58) {
		goto m
	}
	switch ad&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto m
	default:
		aF = ac
		aG = ad
	}
l:
	ae = aF
	aH = aG
	aI = ab
	goto G
aU:
	aF = f
	aG = ad
	goto l
m:
	bm = ac + 1
	if bm < f {
		ac = bm
		goto aT
	}
	goto aU
H:
	m.StepsLeft = b - 1
	ds = Fn1635(m, c, 16, ae)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ai = ae
		aj = aH
		ak = f
		al = c
		am = aI
		an = r
		ao = A
		ap = 2
		goto a
	}
	bn = ds
	goto I
J:
	m.StepsLeft = b
	return C
L:
	dw = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = dw
	goto M
N:
	m.StepsLeft = b - 1
	Fn5099(m, aJ, 25186807, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		ai = aJ
		aj = bp
		ak = bq
		al = c
		am = br
		an = bs
		ao = bt
		ap = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bt, bu, bv, bw, bx, q, by, bz, bA, bB, bC, bD, bE, c, Y int32
	var e, aL, aM, y, z, bF, bG, bH, bI, bJ, bK, bL, h, bM, bN, aN int32
	var s, d, bO, bP, aO, aP, Z, i, f, bQ, J, aa, ab, bR, aQ, bS int32
	var bT, aR, bU, aS, bV, A, K, g, t, bW, aT, B, ac, ad, L, aU int32
	var bX, aV, ae, aW, bY, bZ, b0, aX, N, af, ag, O, P, b1, ah, b2 int32
	var b3, b4, b5, b6, u, b7, b8, b9, ca, cb, cc, ai, aj, ak, Q, aY int32
	var aZ, cd, ce, cf, cg, ch, ci, cj, a0, ck, cl, al, a1, am, an, cm int32
	var a2, cn, co, a3, cp, cq, cr, cs, ct, cu, cv, v, cw, cx, cy, a4 int32
	var a5, cz, a6, cA, ao, a7, ap, aq, ar, cB, cC, cD, as, cE, C, w int32
	var D, E, F, cF, cG, cH, a8, at, au, av, aw, cI, cJ, R, cK, cL int32
	var cM, G, S, T, U, V, cN, a9, cO, cP, cQ, cR, cS, ax, cT, cU int32
	var cV, W, ay, az, cW, cX, cY, cZ, c0, c1, c2, aA, c3, ba, c4, c5 int32
	var aB, c6, bb, c7, c8, bc, bd, c9, da, db, dc, dd, de, aC, df, dg int32
	var dh, di, dj, be, aD, aE, aF, aG, dk, dl, X, dm, dn, do, aH, bf int32
	var bg, bh, bi, dp, aI, dq, dr, ds, dt, du, bj, dv, dw, H, bk, dx int32
	var dy, dz, dA, dB, dC, dD, aJ, dE, dF, bl, I, bm, dG, dH, bn, dI int32
	var dJ, dK, dL, aK, dM, bo, dN, dO, bp, bq, dP, dQ, dR, dS, dT, dU int32
	var br, dV, dW, dX, dY, dZ, j, k, l, n, o, p, d0, d1, d2, d3 int32
	var d4, d5, r, d6, d7, d8 int32
	var bs int64
	x = 0
	bt = m.G1
	if bt == 2 {
		goto h
	}
	c = l0
	Y = l1
	e = l2
	aL = x
	aM = x
	y = x
	z = x
i:
	bF = m.G1
	if bF == 2 {
		goto j
	}
	h = x
k:
	bM = m.G1
	if bM == 0 {
		goto l
	}
	s = aL
	d = aM
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	Z = s
	i = y
	f = z
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	ab = Z
q:
	bR = m.G1
	aQ = 0
	if base.B2i32(bR == aQ)|base.B2i32(h == aQ) != 0 {
		goto r
	}
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	aR = ab
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	g = e
	t = aR
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	ag = c
	O = t
	P = i
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	a6 = ag
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
	a7 = a6
C:
	ap = a7
	aq = O
	ar = P
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	as = g
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	C = ap
	w = as
	D = aq
	E = ar
	F = f
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	a8 = C
	at = w
	au = D
	av = E
	aw = F
K:
	cI = m.G1
	if cI == 0 {
		goto L
	}
	R = a8
M:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 4) != 0 {
		goto N
	}
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	G = R
	S = at
	T = au
	U = av
	V = aw
c:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
R:
	dj = m.G1
	if dj == 0 {
		goto S
	}
	be = G
	aD = S
	aE = T
	aF = U
	aG = V
T:
	dk = m.G1
	if dk == 0 {
		goto U
	}
	X = be
V:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
X:
	do = m.G1
	if do == 0 {
		goto Y
	}
	aH = X
	bf = aD
	bg = aE
	bh = aF
	bi = aG
Z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 7) != 0 {
		goto aa
	}
ab:
	dZ = m.G1
	if dZ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 28
	bx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = by
	Y = bE
	e = bz
	aL = bA
	aM = bB
	y = bC
	z = bD
	goto i
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = p
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = o
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 28
	m.StepsLeft = b
	return 0
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	h = bL
	goto k
l:
	bN = m.G0
	aN = bN - 32
	m.G0 = aN
	s = base.B2i32(e == 0)
	d = aN
	goto m
n:
	if s != 0 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	if e&3 != 0 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP&31 != 12 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = aO & -2
	Z = aP
	i = aO
	f = aP
	goto o
p:
	J = Z
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27717512 {
		aR = J
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if aa != 0 {
		J = aa
		goto ad
	}
	ab = aa
	goto q
r:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27717512)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		j = c
		k = e
		l = ab
		n = i
		o = f
		p = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aS = e + 20
	if i&1 == 0 {
		goto ae
	}
	A = aS
af:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K&1 == 0 {
		a8 = c
		at = A
		au = K
		av = i
		aw = f
		goto K
	}
	if c < 0 {
		G = c
		S = A
		T = K
		U = i
		V = f
		goto c
	}
	g = A
	t = K
	goto w
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(aS)))
	A = bV
	goto af
x:
	if c == 0 {
		goto ag
	}
	if c != 1 {
		G = c
		S = g
		T = t
		U = i
		V = f
		goto c
	}
	aT = 2
	B = *(*int32)(unsafe.Add(a, uint32(Y)))
	if B == aT {
		ad = aT
		L = B
		goto d
	}
	ac = B >> 1
	if ac == 0 {
		ap = ac
		aq = t
		ar = B
		goto D
	}
	ad = ac
	L = B
d:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25404859
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	aU = 0
	if t&16 == aU {
		goto ah
	}
	aX = aU
	N = t
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aX
	af = N & 64
	if af != 0 {
		be = af
		aD = g
		aE = N
		aF = L
		aG = f
		goto T
	}
	ag = af
	O = N
	P = L
	goto y
ag:
	ad = 2
	L = i
	goto d
ah:
	bX = m.G0
	aV = 16
	ae = bX - aV
	m.G0 = ae
	m.StepsLeft = b - 1
	aW = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aW
	bY = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	m.StepsLeft = b - 1
	bZ = Fn10862(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + aV
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = base.B2i32(base.B2i32(bZ != 0) != 0)
	N = b0
	goto ai
z:
	ah = 0
	b2 = m.G1
	if b2 == 2 {
		goto aj
	}
	ai = 1218
	aj = d
	ak = 1219
	Q = d
	aY = ah
	aZ = ah
ak:
	cd = m.G1
	if cd == 2 {
		goto al
	}
	a0 = ah
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	am = aY
	an = aZ
ao:
	cm = m.G1
	a2 = 0
	if base.B2i32(cm == a2)|base.B2i32(a0 == a2) != 0 {
		goto ap
	}
	a3 = Q
aq:
	cp = m.G1
	if cp == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = 1
	cz = m.G1
	if cz == a5 {
		j = ag
		k = g
		l = O
		n = P
		o = f
		p = a5
		goto a
	}
	a6 = a4
	goto A
aj:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ai = b7
	aj = b8
	ak = b9
	Q = ca
	aY = cc
	aZ = cb
	goto ak
as:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = am
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	a4 = 0
	goto e
al:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	a0 = cj
	goto am
an:
	cl = m.G0
	al = cl - 16
	m.G0 = al
	m.StepsLeft = b - 1
	a1 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a1
	am = a1
	an = al
	goto ao
ap:
	m.StepsLeft = b - 1
	cn = Fn5316(m, am, ai, aj, ak, Q)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto as
	}
	a3 = cn
	goto aq
ar:
	m.G0 = an + 16
	a4 = a3
	goto e
B:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ao != 0 {
		aH = ao
		bf = g
		bg = O
		bh = P
		bi = f
		goto Z
	}
	a7 = ao
	goto C
E:
	m.StepsLeft = b - 1
	cC = Fn1933(m, g)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = ap
		k = g
		l = aq
		n = ar
		o = f
		p = 2
		goto a
	}
	as = cC
	goto F
G:
	m.G0 = d + 32
	m.StepsLeft = b
	return as
H:
	m.StepsLeft = b - 1
	Fn5140(m, w, 25238580)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		j = C
		k = w
		l = D
		n = E
		o = F
		p = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cJ = *(*int32)(unsafe.Add(a, _consts[13]))
	R = cJ
	goto M
N:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25169712, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		j = R
		k = at
		l = au
		n = av
		o = aw
		p = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a9 = 0
	cO = m.G1
	if cO == 2 {
		goto at
	}
	W = G
	ay = a9
	az = 1
au:
	cW = m.G1
	if cW == 2 {
		goto av
	}
	aA = a9
aw:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(aA == ba) != 0 {
		goto ax
	}
	aB = W
ay:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(aA == 1) != 0 {
		goto az
	}
aA:
	c8 = m.G1
	if c8 == 0 {
		goto aB
	}
aC:
	di = m.G1
	if di == 1 {
		j = G
		k = S
		l = T
		n = U
		o = V
		p = 5
		goto a
	}
	goto R
at:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)))
	cU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	W = cT
	ay = cU
	az = cV
	goto au
f:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bd
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bc
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = az
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	goto aC
av:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aA = c2
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn10881(m, W, ay, az)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bc = W
		bd = 0
		goto f
	}
	aB = c4
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5273(m, aB)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c7 = m.G1
	if c7 == bb {
		bc = aB
		bd = bb
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dl = *(*int32)(unsafe.Add(a, _consts[14]))
	X = dl
	goto V
W:
	m.StepsLeft = b - 1
	Fn5099(m, X, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = X
		k = aD
		l = aE
		n = aF
		o = aG
		p = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aI = 0
	dq = m.G1
	if dq == 2 {
		goto aD
	}
	H = aH
	bk = aI
aE:
	dx = m.G1
	if dx == 2 {
		goto aF
	}
	aJ = aI
aG:
	dE = m.G1
	if dE == 0 {
		goto aH
	}
	I = bk
	bm = aI
aI:
	dG = m.G1
	if dG == 0 {
		goto aJ
	}
aK:
	dH = m.G1
	bn = 0
	if base.B2i32(dH == bn)|base.B2i32(aJ == bn) != 0 {
		goto aL
	}
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
aO:
	dK = m.G1
	if dK == 0 {
		goto aP
	}
	aK = I
aQ:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aJ == 1) != 0 {
		goto aR
	}
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
aU:
	dY = m.G1
	if dY == 1 {
		j = aH
		k = bf
		l = bg
		n = bh
		o = bi
		p = 7
		goto a
	}
	goto ab
aD:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bj)))
	dw = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	H = dv
	bk = dw
	goto aE
g:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bq
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(br))) = H
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 8
	goto aU
aF:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aJ = dD
	goto aG
aH:
	dF = m.G0
	bl = dF - 16
	m.G0 = bl
	I = bl
	bm = base.B2i32(4294967287 < uint32(H-9))
	goto aI
aJ:
	if bm != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, I)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bp = I
		bq = 0
		goto g
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	dL = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	aK = dL
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5308(m, aK, H)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dN = m.G1
	if dN == bo {
		bp = aK
		bq = bo
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bk, bl, bm, bn, bo, u, bp, bq, br, bs, bt, bu, c, g, ay int32
	var U, v, w, bv, bw, bx, by, bz, bA, bB, h, bC, bD, H, bE, az int32
	var bF, bG, bH, bI, bJ, aA, bK, bL, I, V, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, aB, bU, bV, aC, bW, bX, bY, bZ, b0, b1, b2, aD, b3, b4 int32
	var b5, aE, b6, W, b7, aF, x, i, b8, b9, aG, aH, X, y, j, ca int32
	var J, Y, Z, cb, aI, cc, cd, aa, ce, aJ, ab, aK, aL, f, K, d int32
	var cf, cg, ch, aM, L, ac, ci, ad, cj, ck, aN, aO, aP, aQ, N, cl int32
	var cm, aR, z, cn, aS, aT, aU, aV, O, ae, co, cp, cq, af, cr, P int32
	var aW, aX, aY, ag, s, cs, ct, cu, aZ, a0, t, A, a1, a2, cv, cw int32
	var cx, a3, cy, ah, cz, ai, a4, aj, cA, a5, cB, cC, cD, cE, cF, a6 int32
	var cG, cH, e, a7, cI, cJ, cK, cL, cM, cN, cO, a8, cP, cQ, a9, ak int32
	var cR, ba, cS, cT, Q, al, am, bb, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var bc, c2, c3, c4, an, c5, bd, ao, ap, aq, ar, c6, R, E, B, F int32
	var G, c7, c8, S, c9, da, db, as, at, au, av, aw, dc, dd, T, de int32
	var df, dg, be, bf, bg, bh, bi, bj, dh, di, ax, dj, dk, dl, k, l int32
	var n, o, p, q, r, dm, dn, do, dp, dq, dr, C, ds, dt, du int32
	D = 0
	bk = m.G1
	if bk == 2 {
		goto g
	}
	c = l0
	g = l1
	ay = D
	U = D
	v = D
	w = D
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	h = D
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	H = ay
l:
	bE = m.G1
	az = 0
	if base.B2i32(bE == az)|base.B2i32(h == az) != 0 {
		goto m
	}
	W = H
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	x = W
	i = U
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	X = x
	y = v
	j = w
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	Z = X
t:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	aa = Z
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	f = g
	K = aa
	d = i
z:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	L = K
	ac = y
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	aU = L
	aV = ac
D:
	O = aU
	ae = aV
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	af = ae
G:
	cr = m.G1
	if cr == 0 {
		goto H
	}
	aX = O
	aY = af
I:
	ag = aX
	s = aY
d:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aZ
	A = a0
	a1 = base.B2i32(uint32(f) <= uint32(aZ-a0))
K:
	if a1 != 0 {
		goto L
	}
	a2 = 1
M:
	if a2 != 0 {
		goto N
	}
	ah = f
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	aj = ah
Q:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	bd = aj
S:
	ao = bd
	ap = t
	aq = s
	ar = A
e:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	R = ao
	E = ap
	B = d
	F = aq
	G = ar
b:
	c7 = m.G1
	if c7 == 0 {
		goto U
	}
	S = R
V:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	db = m.G1
	if db == 0 {
		goto Y
	}
	as = S
	at = E
	au = B
	av = F
	aw = G
Z:
	dc = m.G1
	if dc == 0 {
		goto aa
	}
	T = c
ab:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	dg = m.G1
	if dg == 0 {
		goto ae
	}
	be = T
	bf = as
	bg = at
	bh = au
	bi = av
	bj = aw
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	ax = be
ah:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	dl = m.G1
	if dl == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	br = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bp
	g = bu
	ay = bq
	U = br
	v = bs
	w = bt
	goto h
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = r
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = q
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	m.StepsLeft = b
	return 0
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	h = bB
	goto j
k:
	bD = *(*int32)(unsafe.Add(a, _consts[15]))
	H = bD
	goto l
m:
	bF = m.G1
	if bF == 2 {
		goto al
	}
	I = c
	V = H
am:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto an
	}
	aB = 0
ao:
	if base.B2i32(bM == 0)|base.B2i32(aB == 0) != 0 {
		goto ap
	}
	aC = I
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G1
	if b6 == 1 {
		k = c
		l = g
		n = H
		o = U
		p = v
		q = w
		r = 0
		goto a
	}
	W = aE
	goto n
al:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	I = bK
	V = bL
	goto am
as:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = I
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = V
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aE = 0
	goto f
an:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aB = bT
	goto ao
ap:
	m.StepsLeft = b - 1
	bU = Fn10723(m, I, V, 2)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto as
	}
	aC = bU
	goto aq
ar:
	aE = aC
	goto f
o:
	if W&-3 != 0 {
		goto at
	}
	aF = 27717796
au:
	x = base.B2i32(c == 0)
	i = aF
	goto p
at:
	aF = 27717732
	goto au
q:
	if x != 0 {
		R = g
		E = x
		B = i
		F = v
		G = w
		goto b
	}
	if c&3 != 0 {
		R = g
		E = x
		B = i
		F = v
		G = w
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b9&31 != 12 {
		R = g
		E = x
		B = i
		F = v
		G = w
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = aG & -2
	X = aH
	y = aH
	j = aG
	goto r
s:
	J = X
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == i {
		aa = J
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if Y != 0 {
		J = Y
		goto av
	}
	Z = Y
	goto t
u:
	m.StepsLeft = b - 1
	Fn5139(m, y, i)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cc = m.G1
	if cc == aI {
		k = c
		l = g
		n = Z
		o = i
		p = y
		q = j
		r = aI
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aJ = c + 20
	if j&1 == 0 {
		goto aw
	}
	aK = aJ
ax:
	aL = g >> 1
	f = aL
	K = base.B2i32(aL == 0)
	d = aK
	goto z
aw:
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ab == 0 {
		as = g
		at = aa
		au = ab
		av = y
		aw = j
		goto Z
	}
	aK = ab
	goto ax
A:
	if K != 0 {
		ao = f
		ap = K
		aq = y
		ar = j
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	L = base.B2i32(uint32(f) <= uint32(ch-aM))
	ac = aM
	goto B
C:
	if L != 0 {
		ag = L
		s = ac
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cj - ck
	aO = d + 8
	if aO != ad {
		goto ay
	}
	z = aN
az:
	cn = base.B2i32(uint32(f) <= uint32(z))
	if uint32(f) <= uint32(z) {
		ag = z
		s = cn
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aT = base.B2i32(aS == 2)
	if aS == 2 {
		be = c
		bf = f
		bg = z
		bh = d
		bi = aT
		bj = j
		goto af
	}
	aU = z
	aV = aT
	goto D
ay:
	aP = ad
	aQ = aN
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	aR = cl - cm + aQ
	if aO != N {
		aP = N
		aQ = aR
		goto aA
	}
	z = aR
	goto az
F:
	m.StepsLeft = b - 1
	cp = Fn2007(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = c
		l = f
		n = O
		o = d
		p = ae
		q = j
		r = 2
		goto a
	}
	af = cp
	goto G
H:
	P = O + af
	aW = base.B2i32(uint32(P) < uint32(f))
	if uint32(P) < uint32(f) {
		O = P
		ae = aW
		goto E
	}
	aX = P
	aY = aW
	goto I
J:
	t = ag
	A = j
	a1 = s
	goto K
L:
	a2 = cs
	goto M
N:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 3) != 0 {
		goto aB
	}
	a3 = f
aC:
	cy = m.G1
	if cy == 0 {
		goto aD
	}
	ah = a3
	goto O
aB:
	m.StepsLeft = b - 1
	cw = Fn2004(m, d, 0, f)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = c
		l = f
		n = t
		o = d
		p = s
		q = A
		r = 3
		goto a
	}
	a3 = cw
	goto aC
aD:
	m.StepsLeft = b
	return c
P:
	ai = ah + A
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	a4 = base.B2i32(uint32(ai) < uint32(t))
	if uint32(ai) < uint32(t) {
		ao = a4
		ap = t
		aq = s
		ar = A
		goto e
	}
	aj = a4
	goto Q
R:
	a5 = 0
	cB = m.G1
	if cB == 2 {
		goto aE
	}
	e = d
	a7 = a5
aF:
	cI = m.G1
	if cI == 2 {
		goto aG
	}
	a8 = a5
aH:
	cP = m.G1
	if cP == 0 {
		goto aI
	}
	ak = a7
aJ:
	cR = m.G1
	ba = 0
	if base.B2i32(cR == ba)|base.B2i32(a8 == ba) != 0 {
		goto aK
	}
aL:
	cT = m.G1
	if cT == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c5 = m.G1
	if c5 == 1 {
		k = c
		l = aj
		n = t
		o = d
		p = s
		q = A
		r = 4
		goto a
	}
	bd = an
	goto S
aE:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 8
	cF = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	cH = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	e = cG
	a7 = cH
	goto aF
aN:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = e
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ak
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	an = 0
	goto c
aG:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	a8 = cO
	goto aH
aI:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cQ == a9+8 {
		goto aO
	}
aP:
	ak = a9
	goto aJ
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	goto aP
aK:
	m.StepsLeft = b - 1
	Fn1998(m, ak)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aN
	}
	goto aL
aM:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	al = base.B2i32(Q != e+8)
	if al != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
		cU = *(*int32)(unsafe.Add(a, uint32(e)+36))
		*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cU
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = Q
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = bb
		cV = *(*int32)(unsafe.Add(a, uint32(bb)))
		*(*int32)(unsafe.Add(a, uint32(e))) = cV
		an = al
		goto c
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	an = al
	goto c
T:
	m.StepsLeft = b
	return c
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	S = c8
	goto V
W:
	m.StepsLeft = b - 1
	Fn5140(m, c, S)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		k = c
		l = S
		n = E
		o = B
		p = F
		q = G
		r = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	T = dd
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5099(m, T, 25186900, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		k = T
		l = as
		n = at
		o = au
		p = av
		q = aw
		r = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	di = *(*int32)(unsafe.Add(a, _consts[16]))
	ax = di
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5099(m, ax, 25293200, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		k = ax
		l = bf
		n = bg
		o = bh
		p = bi
		q = bj
		r = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2083(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, by, bz, bA, bB, bC, t, bD, bE, bF, bG, bH, bI, c, d, aK int32
	var z, aL, A, bJ, bK, bL, bM, bN, bO, bP, f, bQ, bR, aM, u, g int32
	var bS, bT, aN, aO, ad, o, e, bU, N, ae, af, bV, aP, bW, bX, aQ int32
	var bY, aR, ag, B, bZ, p, b0, aS, b1, b2, b3, b4, b5, ah, b6, b7 int32
	var b8, q, ai, aT, b9, ca, cb, cc, cd, ce, cf, aj, cg, ch, O, P int32
	var Q, ci, aU, aV, cj, ck, R, cl, cm, cn, aW, co, cp, ak, cq, aX int32
	var cr, cs, aY, aZ, ct, cu, cv, cw, cx, cy, al, cz, cA, cB, a0, a1 int32
	var cC, C, cD, am, v, cE, a2, cF, cG, cH, cI, cJ, an, cK, cL, cM int32
	var r, ao, a3, cN, cO, cP, cQ, cR, cS, cT, ap, cU, cV, S, T, U int32
	var cW, a4, a5, cX, cY, V, cZ, c0, c1, a6, c2, c3, aq, c4, a7, c5 int32
	var c6, a8, a9, c7, c8, c9, da, db, dc, ar, dd, de, df, ba, dg, as int32
	var dh, W, di, at, dj, dk, dl, dm, dn, bb, do, dp, X, bc, dq, dr int32
	var ds, dt, du, dv, dw, bd, dx, be, s, bf, dy, dz, dA, bg, dB, dC int32
	var au, dD, bh, dE, dF, dG, dH, dI, dJ, dK, bi, dL, dM, dN, bj, dO int32
	var bk, dP, dQ, Y, dR, dS, dT, D, E, F, G, dU, dV, dW, av, aw int32
	var ax, ay, dX, dY, Z, dZ, d0, d1, H, w, I, J, K, d2, bl, d3 int32
	var d4, d5, d6, d7, az, d8, d9, ea, L, aA, bm, eb, ec, ed, ee, ef int32
	var eg, eh, aB, ei, ej, aa, bn, ek, bo, bp, el, em, en, eo, aC, ep int32
	var bq, eq, er, br, bs, es, et, eu, ev, ew, ex, aD, ey, ez, eA, eB int32
	var eC, bt, aE, aF, ab, aG, eD, eE, ac, eF, eG, eH, bu, bv, bw, aH int32
	var bx, eI, eJ, aI, aJ, eK, eL, eM, h, i, j, k, l, n, eN, eO int32
	var eP, eQ, eR, eS, x, eT, eU, eV int32
	y = 0
	by = m.G1
	if by == 2 {
		goto k
	}
	c = l0
	d = l1
	aK = y
	z = y
	aL = y
	A = y
l:
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	f = y
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	u = aK
	g = aL
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	ad = u
	o = z
	e = A
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	af = ad
t:
	bV = m.G1
	aP = 0
	if base.B2i32(bV == aP)|base.B2i32(f == aP) != 0 {
		goto u
	}
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	aQ = af
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	p = aQ
z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	C = o
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	v = C
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	as = d
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	W = as
H:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	bk = W
J:
	dP = m.G1
	if dP == 0 {
		goto K
	}
	Y = bk
L:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	dT = m.G1
	if dT == 0 {
		goto O
	}
	D = Y
	E = p
	F = v
	G = e
b:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	av = D
	aw = E
	ax = F
	ay = G
S:
	dX = m.G1
	if dX == 0 {
		goto T
	}
	Z = c
U:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	d1 = m.G1
	if d1 == 0 {
		goto X
	}
	H = Z
	w = av
	I = aw
	J = ax
	K = ay
c:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	eC = m.G1
	if eC == 0 {
		goto aa
	}
	bt = H
	aE = w
	aF = I
	ab = J
	aG = K
ab:
	eD = m.G1
	if eD == 0 {
		goto ac
	}
	ac = bt
ad:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
af:
	eH = m.G1
	if eH == 0 {
		goto ag
	}
	bu = ac
	bv = aE
	bw = aF
	aH = ab
	bx = aG
ah:
	eI = m.G1
	if eI == 0 {
		goto ai
	}
	aI = bu
	aJ = bv
aj:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 9) != 0 {
		goto ak
	}
al:
	eM = m.G1
	if eM == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 24
	bC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bD
	d = bI
	aK = bE
	z = bG
	aL = bF
	A = bH
	goto l
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = n
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	m.StepsLeft = b
	return 0
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	f = bP
	goto n
o:
	bR = m.G0
	aM = bR - 32
	m.G0 = aM
	u = base.B2i32(c == 0)
	g = aM
	goto p
q:
	if u != 0 {
		D = d
		E = u
		F = z
		G = A
		goto b
	}
	if c&3 != 0 {
		D = d
		E = u
		F = z
		G = A
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT&31 != 12 {
		D = d
		E = u
		F = z
		G = A
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = aN & -2
	ad = aO
	o = aN
	e = aO
	goto r
s:
	N = ad
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27717860 {
		aQ = N
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if ae != 0 {
		N = ae
		goto an
	}
	af = ae
	goto t
u:
	m.StepsLeft = b - 1
	Fn5139(m, e, 27717860)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = c
		i = d
		j = af
		k = o
		l = e
		n = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aR = c + 20
	if o&1 == 0 {
		goto ao
	}
	B = aR
ap:
	if d == 0 {
		H = c
		w = d
		I = B
		J = o
		K = e
		goto c
	}
	if d&3 != 0 {
		H = c
		w = d
		I = B
		J = o
		K = e
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ&31 != 9 {
		H = c
		w = d
		I = B
		J = o
		K = e
		goto c
	}
	p = B
	goto z
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ag == 0 {
		av = d
		aw = ag
		ax = o
		ay = e
		goto S
	}
	B = ag
	goto ap
A:
	aS = 0
	b1 = m.G1
	if b1 == 2 {
		goto aq
	}
	q = d
	ai = 1
	aT = aS
ar:
	b9 = m.G1
	if b9 == 2 {
		goto as
	}
	aj = aS
at:
	cg = m.G1
	if cg == 0 {
		goto au
	}
	P = ai
	Q = aT
av:
	ci = m.G1
	aU = 0
	if base.B2i32(ci == aU)|base.B2i32(aj == aU) != 0 {
		goto aw
	}
	R = P
ax:
	cl = m.G1
	if cl == 0 {
		goto ay
	}
	ak = R
az:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(aj == 1) != 0 {
		goto aA
	}
aB:
	cs = m.G1
	if cs == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = 1
	cC = m.G1
	if cC == a1 {
		h = c
		i = d
		j = p
		k = o
		l = e
		n = a1
		goto a
	}
	C = a0
	goto B
aq:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	q = b6
	ai = b8
	aT = b7
	goto ar
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(al))) = q
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = Q
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	a0 = 0
	goto d
as:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aj = cf
	goto at
au:
	ch = m.G0
	O = ch - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ai
	P = O + 12
	Q = O
	goto av
aw:
	aV = 0
	m.StepsLeft = b - 1
	cj = Fn9970(m, q, P, aV)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aY = P
		aZ = aV
		goto e
	}
	R = cj
	goto ax
ay:
	if !(0 <= R) {
		cp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
		ak = cp
		goto az
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(q)+1)))
	if cm&4064 != 0 {
		goto aD
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q+20)))
	aW = cn
aE:
	co = *(*int32)(unsafe.Add(a, uint32(aW+R<<2)))
	m.G0 = Q + 16
	a0 = co
	goto d
aD:
	aW = q + 16
	goto aE
aA:
	m.StepsLeft = b - 1
	Fn9971(m, q, ak)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cr = m.G1
	if cr == aX {
		aY = ak
		aZ = aX
		goto e
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if C&1 == 0 {
		bt = c
		aE = d
		aF = p
		ab = C
		aG = e
		goto ab
	}
	am = C >> 1
	if uint32(am-128) <= 4294967039 {
		bu = c
		bv = d
		bw = p
		aH = am
		bx = e
		goto ah
	}
	v = am
	goto D
E:
	a2 = 0
	cF = m.G1
	if cF == 2 {
		goto aF
	}
	r = d
	ao = 3
	a3 = a2
aG:
	cN = m.G1
	if cN == 2 {
		goto aH
	}
	ap = a2
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
	T = ao
	U = a3
aK:
	cW = m.G1
	a4 = 0
	if base.B2i32(cW == a4)|base.B2i32(ap == a4) != 0 {
		goto aL
	}
	V = T
aM:
	cZ = m.G1
	if cZ == 0 {
		goto aN
	}
	aq = V
aO:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ap == 1) != 0 {
		goto aP
	}
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dg = m.G1
	if dg == 1 {
		h = c
		i = d
		j = p
		k = v
		l = e
		n = 2
		goto a
	}
	as = ba
	goto F
aF:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	cL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	r = cK
	ao = cM
	a3 = cL
	goto aG
g:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a9
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = r
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = U
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	ba = 0
	goto f
aH:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ap = cT
	goto aI
aJ:
	cV = m.G0
	S = cV - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ao
	T = S + 12
	U = S
	goto aK
aL:
	a5 = 0
	m.StepsLeft = b - 1
	cX = Fn9970(m, r, T, a5)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		a8 = T
		a9 = a5
		goto g
	}
	V = cX
	goto aM
aN:
	if !(0 <= V) {
		c3 = *(*int32)(unsafe.Add(a, uint32(U)+12))
		aq = c3
		goto aO
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+1)))
	if c0&4064 != 0 {
		goto aS
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(r+20)))
	a6 = c1
aT:
	c2 = *(*int32)(unsafe.Add(a, uint32(a6+V<<2)))
	m.G0 = U + 16
	ba = c2
	goto f
aS:
	a6 = r + 16
	goto aT
aP:
	m.StepsLeft = b - 1
	Fn9971(m, r, aq)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c5 = m.G1
	if c5 == a7 {
		a8 = aq
		a9 = a7
		goto g
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = as
	W = g + 28
	goto H
I:
	at = 0
	dj = m.G1
	if dj == 2 {
		goto aU
	}
	X = W
	bc = at
aV:
	dq = m.G1
	if dq == 2 {
		goto aW
	}
	bd = at
aX:
	dx = m.G1
	if dx == 0 {
		goto aY
	}
	s = bc
	bf = at
aZ:
	dy = m.G1
	if dy == 0 {
		goto a0
	}
a1:
	dA = m.G1
	bg = 0
	if base.B2i32(dA == bg)|base.B2i32(bd == bg) != 0 {
		goto a2
	}
	au = s
a3:
	dD = m.G1
	if dD == 0 {
		goto a4
	}
a5:
	bh = au
a6:
	dE = m.G1
	if dE == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dO = m.G1
	if dO == 1 {
		h = c
		i = W
		j = p
		k = v
		l = e
		n = 3
		goto a
	}
	bk = bj
	goto J
aU:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bb)))
	dp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	X = do
	bc = dp
	goto aV
a8:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = X
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = s
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	bj = 0
	goto h
aW:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bd = dw
	goto aX
aY:
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	s = be
	bf = base.B2i32(be == 0)
	goto aZ
a0:
	if bf != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if dz&31 == 5 {
		bh = s
		goto a6
	}
i:
	goto a1
a2:
	m.StepsLeft = b - 1
	dB = Fn7699(m, s, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto a8
	}
	au = dB
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(X))) = au
	goto a5
a7:
	bj = bh
	goto h
K:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	Y = dQ
	goto L
M:
	m.StepsLeft = b - 1
	Fn2099(m, p, v, Y)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		h = c
		i = Y
		j = p
		k = v
		l = e
		n = 4
		goto a
	}
	goto N
O:
	m.G0 = g + 32
	m.StepsLeft = b
	return c
P:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25218153)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		h = c
		i = D
		j = E
		k = F
		l = G
		n = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dY = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = dY
	goto U
V:
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		h = Z
		i = av
		j = aw
		k = ax
		l = ay
		n = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bl = 0
	d3 = m.G1
	if d3 == 2 {
		goto a9
	}
	L = w
	aA = 9
	bm = bl
ba:
	eb = m.G1
	if eb == 2 {
		goto bb
	}
	aB = bl
bc:
	ei = m.G1
	ej = m.G1
	if ej != 0 {
		goto bd
	}
	aa = base.B2i32(L != 10)
be:
	if aa != 0 {
		goto bf
	}
	bn = 1
bg:
	if bn != 0 {
		goto bh
	}
bi:
	en = m.G1
	if en == 0 {
		goto bj
	}
	aC = aa
bk:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aB == 1) != 0 {
		goto bl
	}
bm:
	er = m.G1
	if er == 0 {
		goto bn
	}
bo:
	eB = m.G1
	if eB == 1 {
		h = H
		i = w
		j = I
		k = J
		l = K
		n = 7
		goto a
	}
	goto Z
a9:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(az)))
	d9 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(az)+8))
	L = d8
	aA = d9
	bm = ea
	goto ba
j:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bs
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = br
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	goto bo
bb:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aB = eh
	goto bc
bd:
	aa = bm
	goto be
bf:
	bn = ei
	goto bg
bh:
	ek = m.G1
	bo = 0
	if base.B2i32(ek == bo)|base.B2i32(aB == bo) != 0 {
		goto bp
	}
bq:
	em = m.G1
	if em == 0 {
		goto br
	}
	goto bi
bp:
	bp = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, bp)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		br = aa
		bs = bp
		goto j
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	eo = Fn5143(m, L)
	a = m.M
	b = m.StepsLeft
	aC = eo
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5142(m, L, aC, aA)
	a = m.M
	b = m.StepsLeft
	bq = 1
	eq = m.G1
	if eq == bq {
		br = aC
		bs = bq
		goto j
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	eE = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = eE
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5099(m, ac, 25369329, g)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		h = ac
		i = aE
		j = aF
		k = ab
		l = aG
		n = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aH
	eJ = *(*int32)(unsafe.Add(a, _consts[17]))
	aI = eJ
	aJ = g + 16
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5099(m, aI, 25369282, aJ)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		h = aI
		i = aJ
		j = bw
		k = aH
		l = bx
		n = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2084(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, az, aA, aB, aC, aD, r, aE, aF, aG, aH, aI, d, f, s, S int32
	var t, aJ, aK, aL, aM, aN, aO, aP, g, aQ, p, aR, aS, T, U, L int32
	var u, h, aT, B, N, O, aU, V, aV, aW, W, aX, X, P, Y, b int32
	var C, aY, aZ, a0, a1, a2, a3, a4, a5, a6, D, a7, a8, a9, ba, bb int32
	var bc, bd, be, Z, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, ac, bn int32
	var bo, bp, bq, br, ad, ae, bs, af, e, bt, E, bu, ag, bv, F, G int32
	var bw, ah, bx, Q, by, bz, bA, ai, H, bB, bC, aj, ak, bD, bE, bF int32
	var I, q, bG, J, bH, al, bI, am, an, bJ, bK, ao, bL, bM, ap, bN int32
	var bO, K, bP, bQ, aq, ar, bR, as, bS, bT, at, bU, bV, au, bW, v int32
	var w, x, y, bX, bY, bZ, av, aw, ax, ay, b0, b1, R, b2, b3, b4 int32
	var i, j, k, l, n, o, b5, b6, b7, b8, b9, ca, z, cb, cc, cd int32
	A = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	d = l0
	f = l1
	s = A
	S = A
	t = A
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	g = A
g:
	aQ = m.G1
	if aQ != 0 {
		goto h
	}
	p = base.B2i32(d == 0)
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	L = s
	u = p
	h = t
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	O = L
m:
	aU = m.G1
	V = 0
	if base.B2i32(aU == V)|base.B2i32(g == V) != 0 {
		goto n
	}
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	W = O
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	b = W
	C = u
s:
	aY = m.G1
	if aY|C != 0 {
		goto t
	}
	e = f >> 1
u:
	bt = m.G1
	if bt != 0 {
		goto v
	}
	E = base.B2i32(15 < uint32(e))
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	F = E
	G = h
y:
	bw = m.G1
	if F != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
	H = G
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	aj = F
	ak = H
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	I = aj
	q = ak
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
	J = I
I:
	bH = m.G1
	if J != 0 {
		goto J
	}
	al = 1
K:
	if al != 0 {
		goto L
	}
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	K = J
O:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto P
	}
	aq = base.B2i32(4 < uint32(q))
Q:
	if aq != 0 {
		goto R
	}
	ar = 1
S:
	if ar != 0 {
		goto T
	}
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
	v = e
	w = b
	x = K
	y = q
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	av = v
	aw = w
	ax = x
	ay = y
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	R = d
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aE
	f = aI
	s = aF
	S = aG
	t = aH
	goto e
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = o
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = c
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto g
h:
	p = S
	goto i
j:
	if p != 0 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	if d&3 != 0 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = T & -2
	L = U
	u = U
	h = T
	goto k
l:
	B = L
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 27717860 {
		W = B
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if N != 0 {
		B = N
		goto af
	}
	O = N
	goto m
n:
	m.StepsLeft = c - 1
	Fn5139(m, u, 27717860)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = d
		j = f
		k = O
		l = u
		n = h
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = d + 20
	if h&1 == 0 {
		goto ag
	}
	Y = X
ah:
	b = Y
	C = base.B2i32(f&1 == 0)
	goto s
ag:
	P = *(*int32)(unsafe.Add(a, uint32(X)))
	if P == 0 {
		av = f
		aw = P
		ax = u
		ay = h
		goto Z
	}
	Y = P
	goto ah
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
	af = f
aj:
	e = af
	goto u
ai:
	a0 = m.G1
	if a0 == 2 {
		goto ak
	}
	D = f
al:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto am
	}
	Z = 0
an:
	if base.B2i32(a7 == 0)|base.B2i32(Z == 0) != 0 {
		goto ao
	}
	ab = D
ap:
	bh = m.G1
	if bh == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bs = m.G1
	if bs == ae {
		i = d
		j = f
		k = b
		l = C
		n = h
		o = ae
		goto a
	}
	af = ad
	goto aj
ak:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	D = a6
	goto al
ar:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ac
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = D
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + ac
	ad = 0
	goto c
am:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = be
	goto an
ao:
	aa = 0
	m.StepsLeft = c - 1
	bf = Fn7510(m, D, aa)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ar
	}
	ab = bf
	goto ap
aq:
	ad = ab
	goto c
v:
	E = C
	goto w
x:
	if E != 0 {
		aj = E
		ak = h
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = base.B2i32(ag != bv)
	G = ag
	goto y
z:
	ah = bw
	goto A
B:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 2) != 0 {
		goto as
	}
at:
	bz = m.G1
	if bz != 0 {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = bA
av:
	H = ai
	goto C
as:
	Q = 1
	m.StepsLeft = c - 1
	Fn2010(m, b, 0, Q, Q)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == Q {
		i = d
		j = e
		k = b
		l = F
		n = G
		o = 2
		goto a
	}
	goto at
au:
	ai = G
	goto av
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 1
	bC = e | 144
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bC)
	m.StepsLeft = c
	return d
F:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = base.B2i32(65535 < uint32(e))
	q = bE - bF
	goto G
H:
	if I != 0 {
		K = I
		goto O
	}
	J = base.B2i32(2 < uint32(q))
	goto I
J:
	al = bH
	goto K
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 3) != 0 {
		goto aw
	}
ax:
	goto M
aw:
	am = 3
	an = 1
	m.StepsLeft = c - 1
	Fn2010(m, b, 0, am, an)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == an {
		i = d
		j = e
		k = b
		l = J
		n = q
		o = am
		goto a
	}
	goto ax
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 1
	bL = 220
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = 8
	bN = (e<<(uint(ap)%32) | int32(uint32(e)>>(uint(ap)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + 2
	m.StepsLeft = c
	return d
P:
	aq = K
	goto Q
R:
	ar = bP
	goto S
T:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 4) != 0 {
		goto ay
	}
az:
	goto U
ay:
	as = 1
	m.StepsLeft = c - 1
	Fn2010(m, b, 0, 5, as)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == as {
		i = d
		j = e
		k = b
		l = K
		n = q
		o = 4
		goto a
	}
	goto az
V:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 1
	bU = 221
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = 16711935
	*(*int32)(unsafe.Add(a, uint32(bV))) = base.I32_rotr(e, int32(24))&au | base.I32_rotr(e&au, int32(8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW + 4
	m.StepsLeft = c
	return d
W:
	m.StepsLeft = c - 1
	Fn5140(m, d, 25218153)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = d
		j = v
		k = w
		l = x
		n = y
		o = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	R = b1
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn5099(m, R, 25186872, 0)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = R
		j = av
		k = aw
		l = ax
		n = ay
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2085(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, az, aA, aB, aC, aD, r, aE, aF, aG, aH, aI, d, f, s, S int32
	var t, aJ, aK, aL, aM, aN, aO, aP, g, aQ, p, aR, aS, T, U, L int32
	var u, h, aT, B, N, O, aU, V, aV, aW, W, aX, X, P, Y, b int32
	var C, aY, aZ, a0, a1, a2, a3, a4, a5, a6, D, a7, a8, a9, ba, bb int32
	var bc, bd, be, Z, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, ac, bn int32
	var bo, bp, bq, br, ad, ae, bs, af, e, bt, E, bu, ag, bv, F, G int32
	var bw, ah, bx, Q, by, bz, bA, ai, H, bB, bC, aj, ak, bD, bE, bF int32
	var I, q, bG, J, bH, al, bI, am, an, bJ, bK, ao, bL, bM, ap, bN int32
	var bO, K, bP, bQ, aq, ar, bR, as, bS, bT, at, bU, bV, au, bW, v int32
	var w, x, y, bX, bY, bZ, av, aw, ax, ay, b0, b1, R, b2, b3, b4 int32
	var i, j, k, l, n, o, b5, b6, b7, b8, b9, ca, z, cb, cc, cd int32
	A = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	d = l0
	f = l1
	s = A
	S = A
	t = A
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	g = A
g:
	aQ = m.G1
	if aQ != 0 {
		goto h
	}
	p = base.B2i32(d == 0)
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	L = s
	u = p
	h = t
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	O = L
m:
	aU = m.G1
	V = 0
	if base.B2i32(aU == V)|base.B2i32(g == V) != 0 {
		goto n
	}
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	W = O
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	b = W
	C = u
s:
	aY = m.G1
	if aY|C != 0 {
		goto t
	}
	e = f >> 1
u:
	bt = m.G1
	if bt != 0 {
		goto v
	}
	E = base.B2i32(15 < uint32(e))
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	F = E
	G = h
y:
	bw = m.G1
	if F != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
	H = G
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	aj = F
	ak = H
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	I = aj
	q = ak
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
	J = I
I:
	bH = m.G1
	if J != 0 {
		goto J
	}
	al = 1
K:
	if al != 0 {
		goto L
	}
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	K = J
O:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto P
	}
	aq = base.B2i32(4 < uint32(q))
Q:
	if aq != 0 {
		goto R
	}
	ar = 1
S:
	if ar != 0 {
		goto T
	}
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
	v = e
	w = b
	x = K
	y = q
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	av = v
	aw = w
	ax = x
	ay = y
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	R = d
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aE
	f = aI
	s = aF
	S = aG
	t = aH
	goto e
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = o
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = c
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto g
h:
	p = S
	goto i
j:
	if p != 0 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	if d&3 != 0 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = T & -2
	L = U
	u = U
	h = T
	goto k
l:
	B = L
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 27717860 {
		W = B
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if N != 0 {
		B = N
		goto af
	}
	O = N
	goto m
n:
	m.StepsLeft = c - 1
	Fn5139(m, u, 27717860)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = d
		j = f
		k = O
		l = u
		n = h
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = d + 20
	if h&1 == 0 {
		goto ag
	}
	Y = X
ah:
	b = Y
	C = base.B2i32(f&1 == 0)
	goto s
ag:
	P = *(*int32)(unsafe.Add(a, uint32(X)))
	if P == 0 {
		av = f
		aw = P
		ax = u
		ay = h
		goto Z
	}
	Y = P
	goto ah
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
	af = f
aj:
	e = af
	goto u
ai:
	a0 = m.G1
	if a0 == 2 {
		goto ak
	}
	D = f
al:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto am
	}
	Z = 0
an:
	if base.B2i32(a7 == 0)|base.B2i32(Z == 0) != 0 {
		goto ao
	}
	ab = D
ap:
	bh = m.G1
	if bh == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bs = m.G1
	if bs == ae {
		i = d
		j = f
		k = b
		l = C
		n = h
		o = ae
		goto a
	}
	af = ad
	goto aj
ak:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	D = a6
	goto al
ar:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ac
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = D
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + ac
	ad = 0
	goto c
am:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = be
	goto an
ao:
	aa = 0
	m.StepsLeft = c - 1
	bf = Fn7510(m, D, aa)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ar
	}
	ab = bf
	goto ap
aq:
	ad = ab
	goto c
v:
	E = C
	goto w
x:
	if E != 0 {
		aj = E
		ak = h
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = base.B2i32(ag != bv)
	G = ag
	goto y
z:
	ah = bw
	goto A
B:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 2) != 0 {
		goto as
	}
at:
	bz = m.G1
	if bz != 0 {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = bA
av:
	H = ai
	goto C
as:
	Q = 1
	m.StepsLeft = c - 1
	Fn2010(m, b, 0, Q, Q)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == Q {
		i = d
		j = e
		k = b
		l = F
		n = G
		o = 2
		goto a
	}
	goto at
au:
	ai = G
	goto av
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 1
	bC = e | 128
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bC)
	m.StepsLeft = c
	return d
F:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = base.B2i32(65535 < uint32(e))
	q = bE - bF
	goto G
H:
	if I != 0 {
		K = I
		goto O
	}
	J = base.B2i32(2 < uint32(q))
	goto I
J:
	al = bH
	goto K
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 3) != 0 {
		goto aw
	}
ax:
	goto M
aw:
	am = 3
	an = 1
	m.StepsLeft = c - 1
	Fn2010(m, b, 0, am, an)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == an {
		i = d
		j = e
		k = b
		l = J
		n = q
		o = am
		goto a
	}
	goto ax
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 1
	bL = 222
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = 8
	bN = (e<<(uint(ap)%32) | int32(uint32(e)>>(uint(ap)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + 2
	m.StepsLeft = c
	return d
P:
	aq = K
	goto Q
R:
	ar = bP
	goto S
T:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 4) != 0 {
		goto ay
	}
az:
	goto U
ay:
	as = 1
	m.StepsLeft = c - 1
	Fn2010(m, b, 0, 5, as)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == as {
		i = d
		j = e
		k = b
		l = K
		n = q
		o = 4
		goto a
	}
	goto az
V:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 1
	bU = 223
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = 16711935
	*(*int32)(unsafe.Add(a, uint32(bV))) = base.I32_rotr(e, int32(24))&au | base.I32_rotr(e&au, int32(8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW + 4
	m.StepsLeft = c
	return d
W:
	m.StepsLeft = c - 1
	Fn5140(m, d, 25218153)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = d
		j = v
		k = w
		l = x
		n = y
		o = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	R = b1
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn5099(m, R, 25186872, 0)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = R
		j = av
		k = aw
		l = ax
		n = ay
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cy, cz, cA, cB, cC, t, cD, cE, cF, cG, cH, cI, cJ, d, X int32
	var Y, bg, bh, q, r, cK, cL, cM, cN, cO, cP, cQ, f, cR, bi, aD int32
	var G, e, cS, bj, Z, cT, cU, cV, cW, cX, aE, cY, cZ, c0, s, H int32
	var bk, c1, c2, c3, c4, c5, c6, c7, aF, c8, A, c9, da, bl, bm, bn int32
	var aa, ab, db, aG, bo, dc, bp, dd, de, df, bq, dg, br, ac, ad, dh int32
	var bs, di, dj, bt, bu, bv, dk, dl, dm, dn, do, dp, aH, dq, dr, ds int32
	var bw, dt, c, du, ae, dv, aI, dw, dx, dy, dz, dA, bx, dB, dC, af int32
	var by, dD, dE, dF, dG, dH, dI, dJ, bz, dK, bA, u, bB, dL, dM, dN int32
	var bC, dO, dP, aJ, dQ, bD, dR, dS, dT, dU, dV, dW, dX, bE, dY, dZ int32
	var d0, bF, bG, d1, ag, d2, bH, d3, d4, d5, d6, d7, bI, d8, d9, v int32
	var bJ, ea, eb, ec, ed, ee, ef, eg, bK, eh, ei, aK, ej, ek, aL, el int32
	var bL, bM, em, en, bN, bO, eo, ep, eq, er, es, et, eu, bP, ev, ew int32
	var ex, bQ, ey, g, ez, B, eA, eB, bR, bS, aM, ah, I, eC, ai, aN int32
	var aO, eD, eE, eF, bT, eG, bU, eH, aP, bV, eI, eJ, bW, eK, J, K int32
	var p, aj, eL, ak, eM, eN, eO, eP, eQ, al, eR, eS, eT, eU, C, bX int32
	var bY, D, eV, eW, eX, eY, eZ, e0, e1, am, e2, e3, e4, an, ao, e5 int32
	var bZ, e6, e7, w, e8, ap, e9, b0, b1, fa, fb, aq, fc, aQ, ar, as int32
	var fd, at, aR, aS, fe, ff, b2, fg, au, fh, fi, fj, aT, aU, fk, fl int32
	var fm, aV, fn, b3, fo, aW, aX, aY, aZ, fp, fq, fr, fs, ft, fu, av int32
	var fv, fw, fx, fy, fz, fA, x, y, fB, fC, fD, fE, fF, fG, L, fH int32
	var fI, fJ, fK, fL, aw, a0, a1, a2, a3, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, b4, b5, fU, fV, b6, fW, fX, fY, fZ, f0, f1, f2, N, f3, f4 int32
	var f5, b7, f6, O, f7, a4, f8, f9, ga, b8, gb, P, gc, gd, ge, gf int32
	var ax, gg, ay, gh, gi, gj, gk, gl, az, gm, gn, gp, gq, a5, b9, ca int32
	var a6, gr, gs, gt, gu, gv, gw, gx, a7, gy, cb, gz, a8, aA, gA, gB int32
	var aB, gC, cc, cd, gD, gE, Q, gF, gG, gH, a9, ba, gI, gJ, ce, gK int32
	var cf, gL, cg, ch, ci, cj, gM, gN, gO, gP, gQ, gR, aC, gS, gT, gU int32
	var ck, gV, bb, gW, E, R, S, T, U, gX, gY, gZ, cl, bc, cm, cn int32
	var co, g0, bd, g1, g2, g3, g4, g5, cp, g6, g7, V, cq, g8, g9, ha int32
	var hb, hc, hd, he, be, hf, hg, cr, W, cs, hh, hi, ct, hj, hk, hl int32
	var hm, bf, hn, cu, ho, hp, cv, cw, hq, hr, hs, ht, hu, hv, cx, hw int32
	var hx, hy, hz, hA, h, i, j, k, l, n, o, hB, hC, hD, hE, hF int32
	var hG, z, hH, hI, hJ int32
	_ = fl
	F = 0
	cy = m.G1
	if cy == 2 {
		goto p
	}
	d = l0
	X = l1
	Y = l2
	bg = F
	bh = F
	q = F
	r = F
q:
	cK = m.G1
	if cK == 2 {
		goto r
	}
	f = F
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	G = bg
	e = bh
u:
	cS = m.G1
	bj = 0
	if base.B2i32(cS == bj)|base.B2i32(f == bj) != 0 {
		goto v
	}
	c = Y
w:
	du = m.G1
	if du == 0 {
		goto x
	}
	ae = X
y:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	ag = ae
A:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	g = ag
C:
	ez = m.G1
	if ez == 0 {
		goto D
	}
	B = G
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	aM = B
	ah = q
	I = r
G:
	eC = m.G1
	if eC == 0 {
		goto H
	}
	aO = aM
I:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	eF = m.G1
	if eF == 0 {
		goto L
	}
	bT = aO
M:
	eG = m.G1
	if eG == 0 {
		goto N
	}
	J = d
	K = g
	p = bT
	aj = ah
O:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	fz = m.G1
	if fz == 0 {
		goto R
	}
	x = aj
	y = I
S:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	O = J
U:
	f7 = m.G1
	if f7 == 0 {
		goto V
	}
	P = K
W:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	ge = m.G1
	if ge == 0 {
		goto Z
	}
	ax = O
aa:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
	bb = ax
ac:
	gW = m.G1
	if gW == 0 {
		goto ad
	}
	E = bb
	R = P
	S = p
	T = x
	U = y
b:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
af:
	gZ = m.G1
	if gZ == 0 {
		goto ag
	}
	cl = E
	bc = R
	cm = S
	cn = T
	co = U
ah:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 9) != 0 {
		goto ai
	}
aj:
	hA = m.G1
	if hA == 0 {
		goto ak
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
	t = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = cD
	X = cJ
	Y = cE
	bg = cF
	bh = cG
	q = cH
	r = cI
	goto q
a:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = o
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 28
	m.StepsLeft = b
	return 0
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	f = cQ
	goto s
t:
	bi = m.G0
	aD = bi - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = Y
	G = bi
	e = aD
	goto u
v:
	Z = 0
	cT = m.G1
	if cT == 2 {
		goto al
	}
	s = X
	H = Z
	bk = Z
am:
	c1 = m.G1
	if c1 == 2 {
		goto an
	}
	aF = Z
ao:
	c8 = m.G1
	if c8 != 0 {
		goto ap
	}
	A = base.B2i32(s == 0)
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	bn = Z
	aa = H
	ab = A
as:
	db = m.G1
	if db == 0 {
		goto at
	}
au:
	dc = m.G1
	bp = 0
	if base.B2i32(dc == bp)|base.B2i32(aF == bp) != 0 {
		goto av
	}
aw:
	de = m.G1
	if de == 0 {
		goto ax
	}
ay:
	df = m.G1
	if df == 0 {
		goto az
	}
	ac = aa
	ad = ab
c:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aF == 1) != 0 {
		goto aA
	}
aB:
	dj = m.G1
	if dj == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		h = d
		i = X
		j = Y
		k = G
		l = q
		n = r
		o = 0
		goto a
	}
	c = bw
	goto w
al:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aE)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	s = cY
	H = c0
	bk = cZ
	goto am
g:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bv
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = s
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bt
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bw = 0
	goto f
an:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aF = c7
	goto ao
ap:
	A = bk
	goto aq
ar:
	if A != 0 {
		ac = H
		ad = A
		goto c
	}
	if s&3 != 0 {
		ac = H
		ad = A
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if da&31 != 12 {
		ac = H
		ad = A
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bm = bl & -2
	bn = bm
	aa = bl
	ab = bm
	goto as
at:
	aG = bn
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 27718180 {
		goto ay
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if bo != 0 {
		aG = bo
		goto aD
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5139(m, ab, 27718180)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bt = aa
		bu = ab
		bv = 0
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	bq = s + 20
	if aa&1 != 0 {
		goto aE
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dg
aF:
	bw = br
	goto f
aE:
	br = bq
	goto aF
aA:
	m.StepsLeft = b - 1
	Fn5140(m, s, 25264167)
	a = m.M
	b = m.StepsLeft
	bs = 1
	di = m.G1
	if di == bs {
		bt = ac
		bu = ad
		bv = bs
		goto g
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	ae = e + 28
	goto y
z:
	aI = 0
	dw = m.G1
	if dw == 2 {
		goto aG
	}
	af = ae
	by = aI
aH:
	dD = m.G1
	if dD == 2 {
		goto aI
	}
	bz = aI
aJ:
	dK = m.G1
	if dK == 0 {
		goto aK
	}
	u = by
	bB = aI
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
aN:
	dN = m.G1
	bC = 0
	if base.B2i32(dN == bC)|base.B2i32(bz == bC) != 0 {
		goto aO
	}
	aJ = u
aP:
	dQ = m.G1
	if dQ == 0 {
		goto aQ
	}
aR:
	bD = aJ
aS:
	dR = m.G1
	if dR == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = 1
	d1 = m.G1
	if d1 == bG {
		h = d
		i = ae
		j = c
		k = G
		l = q
		n = r
		o = bG
		goto a
	}
	ag = bF
	goto A
aG:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bx)))
	dC = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	af = dB
	by = dC
	goto aH
aU:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = af
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = u
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	bF = 0
	goto h
aI:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bz = dJ
	goto aJ
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(af)))
	u = bA
	bB = base.B2i32(bA == 0)
	goto aL
aM:
	if bB != 0 {
		goto i
	}
	if u&3 != 0 {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if dM&31 == 5 {
		bD = u
		goto aS
	}
i:
	goto aN
aO:
	m.StepsLeft = b - 1
	dO = Fn7699(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aU
	}
	aJ = dO
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ
	goto aR
aT:
	bF = bD
	goto h
B:
	bH = 0
	d3 = m.G1
	if d3 == 2 {
		goto aV
	}
	v = ag
	bJ = bH
aW:
	ea = m.G1
	if ea == 2 {
		goto aX
	}
	bK = bH
aY:
	eh = m.G1
	if eh == 0 {
		goto aZ
	}
	aK = bJ
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	aL = aK
a2:
	el = m.G1
	bL = 0
	if base.B2i32(el == bL)|base.B2i32(bK == bL) != 0 {
		goto a3
	}
	bN = v
a4:
	bO = bN
a5:
	eo = m.G1
	if eo == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		h = d
		i = ag
		j = c
		k = G
		l = q
		n = r
		o = 2
		goto a
	}
	g = bQ
	goto C
aV:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	v = d8
	bJ = d9
	goto aW
a7:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = v
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aL
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	bQ = 0
	goto j
aX:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bK = eg
	goto aY
aZ:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = base.B2i32(ei&18432 == 2048)
	goto a0
a1:
	if aK != 0 {
		bO = v
		goto a5
	}
	m.StepsLeft = b - 1
	ek = Fn7656(m, v)
	a = m.M
	b = m.StepsLeft
	aL = ek
	goto a2
a3:
	bM = 1
	m.StepsLeft = b - 1
	em = Fn9561(m, aL, v, bM)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bM {
		goto a7
	}
	bN = em
	goto a4
a6:
	bQ = bO
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	B = base.B2i32(d == 0)
	goto E
F:
	if B != 0 {
		E = d
		R = g
		S = B
		T = q
		U = r
		goto b
	}
	if d&3 != 0 {
		E = d
		R = g
		S = B
		T = q
		U = r
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if eB&31 != 12 {
		E = d
		R = g
		S = B
		T = q
		U = r
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bS = bR & -2
	aM = bS
	ah = bS
	I = bR
	goto G
H:
	ai = aM
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 27718248 {
		bT = ai
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aN != 0 {
		ai = aN
		goto a8
	}
	aO = aN
	goto I
J:
	m.StepsLeft = b - 1
	Fn5139(m, ah, 27718248)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = d
		i = g
		j = c
		k = aO
		l = ah
		n = I
		o = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bU = d + 20
	if I&1 == 0 {
		goto a9
	}
	aP = bU
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	bV = g + 16
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eI&32 != 0 {
		goto bb
	}
	bW = bV
bc:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = aP
	K = eK
	p = bW
	aj = e + 12
	goto O
a9:
	eH = *(*int32)(unsafe.Add(a, uint32(bU)))
	aP = eH
	goto ba
bb:
	eJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = eJ
	goto bc
P:
	ak = 0
	eM = m.G1
	if eM == 2 {
		goto bd
	}
	C = aj
	bX = ak
	bY = ak
	D = ak
be:
	eV = m.G1
	if eV == 2 {
		goto bf
	}
	am = ak
bg:
	e2 = m.G1
	if e2 == 0 {
		goto bh
	}
	an = bX
	ao = bY
bi:
	e5 = m.G1
	bZ = 0
	if base.B2i32(e5 == bZ)|base.B2i32(am == bZ) != 0 {
		goto bj
	}
	w = an
bk:
	e8 = m.G1
	if e8 != 0 {
		goto bl
	}
	ap = base.B2i32(w == 0)
bm:
	e9 = m.G1
	if e9 == 0 {
		goto bn
	}
	at = w
	aR = ap
	aS = D
bo:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(am == 1) != 0 {
		goto bp
	}
	au = at
bq:
	fh = m.G1
	if fh == 0 {
		goto br
	}
	aT = aR
	aU = aS
bs:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(am == 2) != 0 {
		goto bt
	}
bu:
	aV = au
bv:
	fn = m.G1
	if fn == 0 {
		goto bw
	}
k:
	fy = m.G1
	if fy == 1 {
		h = J
		i = K
		j = c
		k = p
		l = aj
		n = I
		o = 4
		goto a
	}
	goto Q
bd:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(al)))
	eS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(al)+8))
	C = eR
	bX = eT
	bY = eU
	D = eS
	goto be
d:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aZ
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(av))) = C
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = aY
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	goto k
bf:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	am = e1
	goto bg
bh:
	m.StepsLeft = b - 1
	e3 = Fn10266(m)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, _consts[18]))
	an = e3
	ao = e4
	goto bi
bj:
	m.StepsLeft = b - 1
	e6 = Fn10268(m, an, ao)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		aW = an
		aX = ao
		aY = D
		aZ = 0
		goto d
	}
	w = e6
	goto bk
bl:
	ap = ao
	goto bm
bn:
	if ap != 0 {
		ar = ap
		as = D
		goto e
	}
	b0 = w & 3
	if b0 != 0 {
		ar = b0
		as = D
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	fa = base.B2i32(b1&31 != 12)
	if b1&31 != 12 {
		ar = fa
		as = D
		goto e
	}
	fb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aq = fb & -2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = base.B2i32(aq == 27718052)
	if aq == 27718052 {
		aV = w
		goto bv
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	if aQ != 0 {
		aq = aQ
		goto bx
	}
	ar = aQ
	as = fc
e:
	fd = *(*int32)(unsafe.Add(a, _consts[19]))
	at = fd
	aR = ar
	aS = as
	goto bo
bp:
	m.StepsLeft = b - 1
	ff = Fn5675(m, at, 4, 27718052)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fg = m.G1
	if fg == b2 {
		aW = at
		aX = aR
		aY = aS
		aZ = b2
		goto d
	}
	au = ff
	goto bq
br:
	m.StepsLeft = b - 1
	fi = Fn10266(m)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, _consts[18]))
	aT = fi
	aU = fj
	goto bs
bt:
	m.StepsLeft = b - 1
	fl = Fn10269(m, aT, aU, au)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		aW = au
		aX = aT
		aY = aU
		aZ = 2
		goto d
	}
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aV
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fo
	goto k
R:
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	x = fA
	y = e + 24
	goto S
T:
	fC = m.G1
	if fC == 2 {
		goto by
	}
	aw = x
	a0 = p
	a1 = K
	a2 = J
	a3 = y
bz:
	fM = m.G1
	fN = m.G1
	if fN == 2 {
		goto bA
	}
	b4 = 0
bB:
	if base.B2i32(fM == 0)|base.B2i32(b4 == 0) != 0 {
		goto bC
	}
	b6 = aw
bD:
	fW = m.G1
	if fW == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f6 = m.G1
	if f6 == 1 {
		h = J
		i = K
		j = c
		k = p
		l = x
		n = y
		o = 5
		goto a
	}
	O = b7
	goto U
by:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 20
	fG = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(L)))
	fI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aw = fH
	a0 = fI
	a1 = fJ
	a2 = fK
	a3 = fL
	goto bz
bF:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = b5
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aw
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a3
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 20
	b7 = 0
	goto l
bA:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	b4 = fT
	goto bB
bC:
	b5 = 0
	m.StepsLeft = b - 1
	fU = Fn2349(m, aw, a0, a1, 128, b5, a2, a3)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bF
	}
	b6 = fU
	goto bD
bE:
	b7 = b6
	goto l
V:
	a4 = e + 12
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+20))
	ga = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if b8 != 0 {
		cl = O
		bc = b8
		cm = p
		cn = x
		co = y
		goto ah
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	P = gb
	goto W
X:
	m.StepsLeft = b - 1
	Fn2168(m, P, O, p)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		h = O
		i = P
		j = c
		k = p
		l = x
		n = y
		o = 6
		goto a
	}
	goto Y
Z:
	gf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ax = gf
	goto aa
ab:
	ay = 0
	gh = m.G1
	if gh == 2 {
		goto bG
	}
	a5 = ax
	b9 = ay
	ca = ay
	a6 = ay
bH:
	gr = m.G1
	if gr == 2 {
		goto bI
	}
	a7 = ay
bJ:
	gy = m.G1
	if gy == 0 {
		goto bK
	}
	a8 = b9
	aA = ca
bL:
	gA = m.G1
	if gA == 0 {
		goto bM
	}
	aB = a5
bN:
	gC = m.G1
	cc = 0
	if base.B2i32(gC == cc)|base.B2i32(a7 == cc) != 0 {
		goto bO
	}
bP:
	gE = m.G1
	if gE == 0 {
		goto bQ
	}
	Q = aB
bR:
	gF = m.G1
	if gF == 0 {
		goto bS
	}
	a9 = aA
	ba = a6
bT:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(a7 == 1) != 0 {
		goto bU
	}
	cf = Q
bV:
	gL = m.G1
	if gL == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gV = m.G1
	if gV == 1 {
		h = ax
		i = P
		j = c
		k = p
		l = x
		n = y
		o = 7
		goto a
	}
	bb = ck
	goto ac
bG:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(az)))
	gn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(az)+12))
	a5 = gm
	b9 = gq
	ca = gn
	a6 = gp
	goto bH
n:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = cj
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cg
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a8
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	ck = 0
	goto m
bI:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	a7 = gx
	goto bJ
bK:
	m.StepsLeft = b - 1
	cb = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	gz = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	a8 = cb
	aA = base.B2i32(gz == 1)
	goto bL
bM:
	if aA != 0 {
		Q = a5
		goto bR
	}
	gB = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = gB
	goto bN
bO:
	cd = 0
	m.StepsLeft = b - 1
	Fn5099(m, aB, 25235808, cd)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		cg = aB
		ch = aA
		ci = a6
		cj = cd
		goto n
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	gG = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	gH = Fn12754(m, Q)
	a = m.M
	b = m.StepsLeft
	a9 = gG
	ba = gH
	goto bT
bU:
	m.StepsLeft = b - 1
	gJ = Fn9554(m, a9, Q, ba, a8)
	a = m.M
	b = m.StepsLeft
	ce = 1
	gK = m.G1
	if gK == ce {
		cg = Q
		ch = a9
		ci = ba
		cj = ce
		goto n
	}
	cf = gJ
	goto bV
bW:
	ck = cf
	goto m
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 28
	m.G0 = e + 32
	m.StepsLeft = b
	return bb
ae:
	m.StepsLeft = b - 1
	Fn5140(m, E, 25181882)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		h = E
		i = R
		j = c
		k = S
		l = T
		n = U
		o = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bd = 0
	g1 = m.G1
	if g1 == 2 {
		goto bX
	}
	V = bc
	cq = bd
bY:
	g8 = m.G1
	if g8 == 2 {
		goto bZ
	}
	be = bd
b0:
	hf = m.G1
	if hf == 0 {
		goto b1
	}
	W = cq
	cs = bd
b2:
	hh = m.G1
	if hh == 0 {
		goto b3
	}
b4:
	hi = m.G1
	ct = 0
	if base.B2i32(hi == ct)|base.B2i32(be == ct) != 0 {
		goto b5
	}
b6:
	hk = m.G1
	if hk == 0 {
		goto b7
	}
b8:
	hl = m.G1
	if hl == 0 {
		goto b9
	}
	bf = W
ca:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(be == 1) != 0 {
		goto cb
	}
cc:
	hp = m.G1
	if hp == 0 {
		goto cd
	}
ce:
	hz = m.G1
	if hz == 1 {
		h = cl
		i = bc
		j = c
		k = cm
		l = cn
		n = co
		o = 9
		goto a
	}
	goto aj
bX:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 8
	g5 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	g7 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	V = g6
	cq = g7
	goto bY
o:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = cw
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = V
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 8
	goto ce
bZ:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	be = he
	goto b0
b1:
	hg = m.G0
	cr = hg - 16
	m.G0 = cr
	W = cr
	cs = base.B2i32(4294967287 < uint32(V-9))
	goto b2
b3:
	if cs != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, W)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		cv = W
		cw = 0
		goto o
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	m.StepsLeft = b - 1
	hm = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	bf = hm
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5308(m, bf, V)
	a = m.M
	b = m.StepsLeft
	cu = 1
	ho = m.G1
	if ho == cu {
		cv = bf
		cw = cu
		goto o
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj, ak, s, d, e int32
	var F, G, H, al, am, an, ao, ap, aq, ar, i, as, at, I, J, K int32
	var au, b, t, u, L, av, aw, ax, N, ay, az, aA, v, aB, O, aC int32
	var aD, P, aE, B, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, Q, w int32
	var aO, aP, aQ, aR, aS, aT, aU, x, aV, R, aW, aX, aY, aZ, a0, y int32
	var a1, a2, z, a3, a4, a5, C, a6, a7, S, a8, a9, T, U, V, W int32
	var D, ba, bb, A, bc, bd, be, k, l, bf, X, Y, Z, bg, n, o int32
	var p, bh, bi, bj, bk, bl, bm, j, bn, bo, bp int32
	var bq, E, g, q int64
	_, _ = a7, a8
	r = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	s = l0
	d = l1
	e = l2
	F = r
	G = r
	H = r
	E = 0
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	i = r
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	b = F
	t = G
	u = H
	L = r
k:
	av = m.G1
	if av == 0 {
		goto l
	}
m:
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(i == N) != 0 {
		goto n
	}
e:
	az = m.G1
	if az == 0 {
		goto o
	}
	v = s
	g = E
p:
	aB = m.G1
	if v != 0 {
		goto q
	}
	O = 1
r:
	if O != 0 {
		goto s
	}
	f = v
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	Q = f
x:
	w = Q
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	x = w
A:
	aV = m.G1
	if x != 0 {
		goto B
	}
	R = 1
C:
	if R != 0 {
		goto D
	}
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	y = x
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
	z = y
I:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
	C = z
K:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	U = C
	V = d
M:
	W = U
	D = V
N:
	ba = m.G1
	if ba == 0 {
		goto O
	}
	A = W
P:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	be = m.G1
	if be == 0 {
		goto a
	}
	k = A
	l = D
c:
	bf = m.G1
	if bf == 0 {
		goto S
	}
a:
	bg = m.G1
	if bg == 0 {
		goto T
	}
U:
	m.StepsLeft = c
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int64)(unsafe.Add(a, uint32(h)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = af
	d = ak
	e = ag
	F = ah
	G = ai
	H = aj
	E = bq
	goto g
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = p
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = q
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	m.StepsLeft = c
	return
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = ar
	goto i
j:
	at = m.G0
	I = at - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+44))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+136))
	b = K
	t = J<<2 + 8
	u = I
	L = base.B2i32(J+3 < au)
	goto k
l:
	if L != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	goto m
n:
	m.StepsLeft = c - 1
	Fn2362(m, s, 25202900, u)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		n = s
		o = d
		q = E
		p = 0
		goto b
	}
	goto e
o:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	v = aA
	g = base.I64_extend_i32_u(t)
	goto p
q:
	O = aB
	goto r
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto V
	}
	B = v
W:
	aF = m.G1
	if aF == 0 {
		w = B
		goto y
	}
	f = B
	goto t
V:
	m.StepsLeft = c - 1
	aD = Fn2318(m, b, g)
	a = m.M
	c = m.StepsLeft
	P = 1
	aE = m.G1
	if aE == P {
		n = v
		o = d
		q = g
		p = P
		goto b
	}
	B = aD
	goto W
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aH) <= uint32(f) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aI) <= uint32(f) {
		goto X
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(f) < uint32(aJ) {
		goto d
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	if uint32(t) <= uint32(aK) {
		k = f
		l = d
		goto c
	}
d:
	goto v
X:
	if 129 <= uint32(t) {
		goto d
	}
	k = f
	l = d
	goto c
w:
	m.StepsLeft = c - 1
	aM = Fn2319(m, b, f, g)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		n = f
		o = d
		q = g
		p = 2
		goto b
	}
	Q = aM
	goto x
z:
	if w != 0 {
		k = w
		l = d
		goto c
	}
	if e == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aP) <= uint32(e) {
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aQ) <= uint32(e) {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aS)) {
		aT = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aT
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		goto a
	}
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+552))
	x = base.B2i32(aU == 0)
	goto A
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	goto a
B:
	R = aV
	goto C
D:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 3) != 0 {
		goto aa
	}
ab:
	aY = m.G1
	if aY == 0 {
		goto a
	}
	goto E
aa:
	m.StepsLeft = c - 1
	Fn2290(m, b, e)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = x
		o = d
		q = g
		p = 3
		goto b
	}
	goto ab
F:
	a0 = *(*int32)(unsafe.Add(a, _consts[20]))
	y = base.B2i32(a0 == 0)
	goto G
H:
	if y != 0 {
		W = y
		D = d
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[21]))
	z = a2
	goto I
J:
	m.StepsLeft = c - 1
	a4 = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		n = z
		o = d
		q = g
		p = 4
		goto b
	}
	C = a4
	goto K
L:
	a7 = 28492568
	S = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = S - C
	a8 = 28492604
	a9 = *(*int32)(unsafe.Add(a, _consts[23]))
	T = a9 - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = T
	U = T
	V = S
	goto M
O:
	bb = *(*int32)(unsafe.Add(a, _consts[24]))
	A = bb
	goto P
Q:
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		n = A
		o = D
		q = g
		p = 5
		goto b
	}
	goto R
S:
	X = *(*int32)(unsafe.Add(a, uint32(l)+44))
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = Y
	Z = 2
	*(*int32)(unsafe.Add(a, uint32(X<<(uint(Z)%32)+k))) = e
	*(*int32)(unsafe.Add(a, uint32(Y<<(uint(Z)%32)+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = k
	goto a
T:
	m.G0 = u + 16
	goto U
}
func Fn2548(m *base.Module, l0 int32, l1 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, n, aI, aJ, aK, aL, aM, aN, i, O, ad int32
	var P, ae, y, aO, aP, aQ, aR, aS, aT, aU, j, aV, af, ag, Q, h int32
	var aW, D, aX, ah, aY, aZ, R, a0, a1, a2, A, c, a3, ai, E, F int32
	var a4, a5, aj, a6, e, a7, G, a8, S, ak, B, b, g, a9, ba, bb int32
	var z, bc, bd, be, bf, bg, bh, al, am, H, bi, bj, bk, T, bl, bm int32
	var I, bn, bo, J, bp, bq, br, U, bs, bt, bu, bv, bw, an, ao, ap int32
	var bx, by, C, bz, bA, bB, aq, V, ar, bC, as, bD, at, k, o, l int32
	var p, bE, W, bF, bG, bH, bI, bJ, au, bK, bL, f, K, bM, bN, bO int32
	var bP, bQ, bR, bS, av, bT, bU, L, aw, bV, bW, ax, N, bX, ay, bY int32
	var X, Y, Z, bZ, az, b0, b1, aA, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var aB, ca, cb, cc, aa, cd, aC, ab, ce, q, r, s, t, u, v, cf int32
	var cg, ch, ci, cj, ck, w, cl, cm, cn int32
	var co, ac int64
	_, _ = bt, bv
	x = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	i = l0
	ac = l1
	O = x
	ad = x
	P = x
	ae = x
	y = x
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	j = x
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	Q = ad
	h = ae
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	D = Q
n:
	aX = m.G1
	ah = 0
	if base.B2i32(aX == ah)|base.B2i32(j == ah) != 0 {
		goto o
	}
p:
	aZ = m.G1
	if aZ == 0 {
		ab = D
		goto d
	}
	R = D
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	A = O
	c = P
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	E = A
	F = R
u:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	e = i
w:
	a7 = m.G1
	if a7 != 0 {
		goto x
	}
	G = base.B2i32(e == 0)
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	B = G
	b = F
	g = y
A:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	z = B
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	H = z
G:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	bk = m.G1
	if bk == 0 {
		k = e
		o = H
		l = b
		p = g
		goto b
	}
	T = H
e:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	I = T
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	J = I
M:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	U = J
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	ao = U
Q:
	ap = ao
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	C = ap
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
V:
	bB = m.G1
	if bB == 0 {
		k = e
		o = C
		l = b
		p = g
		goto b
	}
	aq = C
	V = b
	ar = g
W:
	bC = m.G1
	if bC == 0 {
		goto X
	}
	at = e
Y:
	k = at
	o = aq
	l = V
	p = ar
b:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
	aC = l
aa:
	ab = aC
d:
	ce = m.G1
	if ce == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 32
	aH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+28))
	co = *(*int64)(unsafe.Add(a, uint32(n)+4))
	i = aI
	ac = co
	O = aJ
	ad = aK
	P = aL
	ae = aM
	y = aN
	goto h
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = v
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 32
	m.StepsLeft = d
	return 0
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	j = aU
	goto j
k:
	af = m.G0
	ag = af - 32
	m.G0 = ag
	Q = af
	h = ag
	goto l
m:
	if i != 0 {
		R = Q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25338190
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 108295
	*(*int32)(unsafe.Add(a, uint32(h))) = 25261882
	D = 21
	goto n
o:
	m.StepsLeft = d - 1
	Fn2284(m, 21, 25303715, h)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		q = i
		r = O
		s = D
		t = P
		u = y
		v = 0
		goto a
	}
	goto p
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = a2
	c = a1
	goto s
t:
	if A != 0 {
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(A)+36)) = ai
		E = h + 28
		F = ai
		goto u
	}
	k = 4
	o = A
	l = R
	p = y
	goto b
v:
	m.StepsLeft = d - 1
	a5 = Fn2523(m, i, ac, E)
	a = m.M
	d = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		q = i
		r = E
		s = F
		t = c
		u = y
		v = aj
		goto a
	}
	e = a5
	goto w
x:
	G = E
	goto y
z:
	if G != 0 {
		aq = G
		V = F
		ar = y
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	if S != 0 {
		goto ac
	}
	ak = 0
ad:
	B = ak
	b = S
	g = h + 16
	goto A
ac:
	ak = 25209015
	goto ad
B:
	m.StepsLeft = d - 1
	Fn2377(m, c, e, B, g)
	a = m.M
	d = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		q = e
		r = B
		s = b
		t = c
		u = g
		v = 2
		goto a
	}
	goto C
D:
	if b == 0 {
		k = e
		o = B
		l = b
		p = g
		goto b
	}
	z = base.B2i32(c == 0)
	goto E
F:
	if z != 0 {
		T = z
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bd) <= uint32(b) {
		goto ae
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(be) <= uint32(b) {
		goto af
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(b) < uint32(bg)) {
		bh = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = bh
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = b
		k = e
		o = z
		l = b
		p = g
		goto b
	}
ae:
	al = *(*int32)(unsafe.Add(a, uint32(c)+552))
	am = base.B2i32(al == 0)
	if al == 0 {
		T = am
		goto e
	}
	H = am
	goto G
af:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = b
	k = e
	o = z
	l = b
	p = g
	goto b
H:
	m.StepsLeft = d - 1
	Fn2290(m, c, b)
	a = m.M
	d = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		q = e
		r = H
		s = b
		t = c
		u = g
		v = 3
		goto a
	}
	goto I
J:
	bm = *(*int32)(unsafe.Add(a, _consts[20]))
	I = base.B2i32(bm == 0)
	goto K
L:
	if I != 0 {
		ap = I
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, _consts[21]))
	J = bo
	goto M
N:
	m.StepsLeft = d - 1
	bq = m.T0[J].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	d = m.StepsLeft
	br = m.G1
	if br == 1 {
		q = e
		r = J
		s = b
		t = c
		u = g
		v = 4
		goto a
	}
	U = bq
	goto O
P:
	bt = 28492568
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bu - U
	bv = 28492604
	bw = *(*int32)(unsafe.Add(a, _consts[23]))
	an = bw - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = an
	ao = an
	goto Q
S:
	by = *(*int32)(unsafe.Add(a, _consts[24]))
	C = by
	goto T
U:
	m.StepsLeft = d - 1
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = e
		r = C
		s = b
		t = c
		u = g
		v = 5
		goto a
	}
	goto V
X:
	as = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if bD == as {
		ab = V
		goto d
	}
	at = as
	goto Y
Z:
	W = 0
	bF = m.G1
	if bF == 2 {
		goto ag
	}
	f = c
	K = k
ah:
	bM = m.G1
	if bM == 2 {
		goto ai
	}
	av = W
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	L = W
	aw = W
al:
	bV = m.G1
	if bV == 0 {
		goto am
	}
	Z = K
an:
	bZ = m.G1
	az = 0
	if base.B2i32(bZ == az)|base.B2i32(av == az) != 0 {
		goto ao
	}
ap:
	b1 = m.G1
	if b1 == 0 {
		goto aq
	}
	aA = Z
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		q = k
		r = o
		s = l
		t = c
		u = p
		v = 6
		goto a
	}
	aC = aa
	goto aa
ag:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	bL = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f = bK
	K = bL
	goto ah
at:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = f
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = Z
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	aa = 0
	goto c
ai:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	av = bS
	goto aj
ak:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	L = bU
	aw = base.B2i32(K == 3082)
	goto al
am:
	if aw|L&255 == 0 {
		aA = K
		goto ar
	}
	bW = base.B2i32(L&255 == 0)
	if L&255 == 0 {
		Y = bW
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if ax != 0 {
		Y = ax
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = N
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(N)
	bX = *(*int32)(unsafe.Add(a, uint32(f)+328))
	ay = bX - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = ay
	if ay == N {
		goto au
	}
	X = N
av:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(X)
	Y = X
f:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	Z = Y
	goto an
au:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	X = bY
	goto av
ao:
	m.StepsLeft = d - 1
	Fn2370(m, f, 7)
	a = m.M
	d = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto at
	}
	goto ap
aq:
	aa = 7
	goto c
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	aa = aA & b3
	goto c
ab:
	m.G0 = h + 32
	m.StepsLeft = d
	return ab
}
func Fn2718(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var l, R, S, T, U, V, h, W, X, Y, Z, aa, ab, c, o, s int32
	var t, u, v, ac, ad, ae, af, ag, ah, ai, w, aj, ak, d, al, f int32
	var am, b, e, p, an, x, ao, ap, q, r, aq, y, ar, as, n, at int32
	var z, au, av, A, B, aw, ax, C, D, ay, az, E, F, aA, aB, G int32
	var H, aC, aD, aE, I, i, J, j, aF, aG, aH, aI, aJ, aK, k, aL int32
	var aM, aN int32
	var aO, aP, aQ, aR, aS, aT, K, L, N, O, P, Q, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh int64
	l = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	o = l1
	s = l
	t = l
	u = l
	v = l
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	w = l
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	b = s
	e = t
	p = u
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	q = p
	r = v
j:
	aq = m.G1
	y = 0
	if base.B2i32(aq == y)|base.B2i32(w == y) != 0 {
		goto k
	}
b:
	as = m.G1
	if as == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = W
	o = X
	s = Y
	t = ab
	u = Z
	v = aa
	goto d
m:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
	m.StepsLeft = g
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = ai
	goto f
g:
	ak = m.G0
	d = ak - 96
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	aO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = aT
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	b = d
	e = f
	p = base.B2i32(am == 2)
	goto h
i:
	if p != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	q = x
	r = ap
	goto j
k:
	m.StepsLeft = g - 1
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	g = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto m
	}
	goto b
l:
	K = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	n = 1
	aU = *(*int64)(unsafe.Add(a, uint32(b+88)))
	aV = *(*int64)(unsafe.Add(a, uint32(b+80)))
	aW = *(*int64)(unsafe.Add(a, uint32(b+72)))
	aX = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aZ = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if aU^K|(aV^L)|(aW^N|(aX^O)|(aY^Q|(aZ^P))) != 0 {
		j = n
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if at == 0 {
		j = n
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A = av + z
	B = au + (z + A)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = B + (ax + A)
	D = aw + (B + C)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = D + (az + C)
	F = ay + (D + E)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = F + (aB + E)
	H = aA + (F + G)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != aC {
		j = n
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD != H+(aE+G) {
		j = n
		goto a
	}
	I = 0
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a2 = *(*int64)(unsafe.Add(a, uint32(c+60)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b+56)))
	a4 = *(*int64)(unsafe.Add(a, uint32(c+68)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	a6 = *(*int64)(unsafe.Add(a, uint32(c+76)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b+72)))
	a8 = *(*int64)(unsafe.Add(a, uint32(c+84)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ba = *(*int64)(unsafe.Add(a, uint32(c+92)))
	bb = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if a0^a1|(a2^a3)|(a4^a5|(a6^a7))|(a8^a9|(ba^bb)) == 0 {
		j = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	i = c + 52
	bc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i))) = bh
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+66)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = (J | J<<16) & 130560
	j = I
a:
	m.G0 = b + 96
	m.StepsLeft = g
	return j
}
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, aJ, aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, aU, i, l int32
	var e, f, an, ao, V, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, b int32
	var W, ap, a4, a5, a6, a7, a8, a9, ba, bb, aq, ar, bc, o, X, c int32
	var B, bd, Y, be, bf, Z, aa, C, D, ab, ac, bg, as, bh, bi, at int32
	var bj, bk, au, j, g, ad, ae, bl, av, aw, E, F, bm, ax, ay, bn int32
	var af, ag, G, ah, ai, bo, bp, az, bq, aA, aB, H, p, br, aj, aC int32
	var ak, q, r, bs, I, aD, bt, J, aE, aF, bu, bv, bw, bx, by, K int32
	var L, N, O, bz, bA, bB, aG, s, al, P, Q, R, S, bC, bD, T int32
	var bE, U, bF, bG, am, bH, bI, bJ, aH, aI, bK, bL, bM, t, u, v int32
	var w, x, y, z, bN, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	var bW, bX, bY, bZ int64
	A = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	i = l0
	l = l1
	e = l2
	f = l3
	an = A
	ao = A
	V = A
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	n = A
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	o = i
	X = l
	c = an
	B = ao
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	C = o
	D = X
	ab = B
	ac = V
n:
	bg = m.G1
	as = 0
	if base.B2i32(bg == as)|base.B2i32(n == as) != 0 {
		goto o
	}
	at = D
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	au = C
r:
	j = au
	g = at
	ad = ab
	ae = ac
b:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	E = ad
	F = ae
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	G = j
	ah = E
	ai = F
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	aA = G
x:
	aB = ah
	H = ai
	p = aA
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	aC = aB
A:
	ak = p
	q = aC
	r = H
c:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	J = ak
	aE = q
	aF = r
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
	K = e
	L = f
	N = aE
	O = aF
E:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	aG = J
G:
	s = aG
	al = g
	P = K
	Q = L
	R = N
	S = O
d:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	T = al
I:
	bE = m.G1
	if bE == 0 {
		goto J
	}
	U = T
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
M:
	am = U
N:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = base.B2i32(bJ == 0)
P:
	if aH != 0 {
		goto Q
	}
	aI = 1
R:
	if aI != 0 {
		goto S
	}
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aO
	l = aU
	e = aP
	f = aQ
	an = aR
	ao = aS
	V = aT
	goto h
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 28
	m.StepsLeft = d
	return 0
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	n = a1
	goto j
k:
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	ap = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	bW = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if a5&32 == W {
		goto V
	}
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	bY = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if a9&32 == 0 {
		goto X
	}
Y:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	ar = 514
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	o = bc
	X = base.B2i32(aq&ar != ar)
	c = b
	B = aq
	goto l
V:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	a7 = a6&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(a7)
	goto W
X:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	bb = ba&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bb)
	goto Y
m:
	if X != 0 {
		Z = V
		goto e
	}
	Y = o & 255
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	if Y != be {
		Z = Y
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = o
	g = bf
	ad = B
	ae = Y
	goto b
e:
	aa = B & 1
	if aa != 0 {
		j = o
		g = 0
		ad = aa
		ae = Z
		goto b
	}
	C = o & 255
	D = c + 40
	ab = aa
	ac = Z
	goto n
o:
	m.StepsLeft = d - 1
	bh = Fn2311(m, D, C)
	a = m.M
	d = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = C
		u = D
		v = e
		w = f
		x = ab
		y = ac
		z = 0
		goto a
	}
	at = bh
	goto p
q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	au = bk
	goto r
s:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aw = 514
	E = av
	F = base.B2i32(av&aw != aw)
	goto t
u:
	if F != 0 {
		af = F
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ay = base.B2i32(ax != j&255)
	if ax != j&255 {
		af = ay
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = E
	H = ay
	p = bn
	goto y
f:
	ag = E & 1
	if ag != 0 {
		ak = j
		q = ag
		r = af
		goto c
	}
	G = j & 255
	ah = ag
	ai = af
	goto v
w:
	m.StepsLeft = d - 1
	bp = Fn2311(m, c, G)
	a = m.M
	d = m.StepsLeft
	az = 1
	bq = m.G1
	if bq == az {
		t = G
		u = g
		v = e
		w = f
		x = ah
		y = ai
		z = az
		goto a
	}
	aA = bp
	goto x
z:
	aj = base.B2i32(g == 0)
	if g == 0 {
		ak = p
		q = aj
		r = H
		goto c
	}
	if p != 0 {
		J = p
		aE = aj
		aF = H
		goto C
	}
	aC = aj
	goto A
B:
	I = 0
	aD = base.B2i32(f == I)
	if f == I {
		s = I
		al = aD
		P = e
		Q = f
		R = q
		S = r
		goto d
	}
	bt = 7
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bt)
	s = I
	al = aD
	P = e
	Q = f
	R = q
	S = r
	goto d
D:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = by
	L = bv
	N = bw
	O = bx
	goto E
F:
	m.StepsLeft = d - 1
	bA = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, N, g, O, J)
	a = m.M
	d = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		t = J
		u = g
		v = K
		w = L
		x = N
		y = O
		z = 2
		goto a
	}
	aG = bA
	goto G
H:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	T = base.B2i32(bD == 0)
	goto I
J:
	if T != 0 {
		am = T
		goto N
	}
	U = c + 40
	goto K
L:
	m.StepsLeft = d - 1
	Fn2435(m, U)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		t = s
		u = U
		v = P
		w = Q
		x = R
		y = S
		z = 3
		goto a
	}
	goto M
O:
	aH = am
	goto P
Q:
	aI = bH
	goto R
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
aa:
	goto T
Z:
	m.StepsLeft = d - 1
	Fn2435(m, c)
	a = m.M
	d = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		t = s
		u = am
		v = P
		w = Q
		x = R
		y = S
		z = 4
		goto a
	}
	goto aa
U:
	m.G0 = c + 80
	m.StepsLeft = d
	return s
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, ac, ad, ae, l, af, ag, ah, ai, aj, g, z, d, A, r int32
	var ak, al, am, an, ao, ap, aq, e, ar, K, as, at, s, au, n, av int32
	var L, aw, ax, N, ay, B, az, O, aA, aB, t, aC, aD, u, aE, aF int32
	var aG, k, aH, aI, aJ, o, aK, aL, aM, f, aN, aO, v, aP, aQ, aR int32
	var C, aS, aT, aU, D, aV, aW, aX, p, aY, P, E, aZ, a0, w, a1 int32
	var a2, a3, Q, x, F, a4, R, G, H, a5, S, I, T, a6, c, y int32
	var a7, a8, a9, ba, bb, U, bc, J, bd, h, i, j, be, bf, bg, bh int32
	var bi, bj, q, bk, bl, bm int32
	var V, W, X, Y, Z int64
	_, _, _ = aT, aW, a9
	aa = m.G1
	if aa == 2 {
		goto e
	}
	g = l0
	z = l1
	d = l2
	A = l3
	r = l4
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	e = 0
h:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(e == K) != 0 {
		goto i
	}
	s = z
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	n = s
l:
	av = m.G1
	if n != 0 {
		goto m
	}
	L = 1
n:
	if L != 0 {
		goto o
	}
	O = n
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	t = O
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	u = t
t:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	k = u
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	o = d
x:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	f = k
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	v = o
B:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	C = v
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	P = f
	E = C
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	w = P
H:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	Q = w
J:
	x = Q
	F = E
K:
	a4 = m.G1
	if x != 0 {
		goto L
	}
	R = 1
M:
	if R == 0 {
		c = x
		y = F
		goto b
	}
	G = x
	H = F
d:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	S = G
O:
	I = S
	T = H
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	c = I
	y = T
b:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bb = m.G1
	if bb == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	g = af
	z = ag
	d = ah
	A = ai
	r = aj
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = j
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto h
i:
	m.StepsLeft = b - 1
	as = Fn2556(m, g, 25362039)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		h = z
		i = d
		j = 0
		goto a
	}
	s = as
	goto j
k:
	if s != 0 {
		I = s
		T = d
		goto P
	}
	n = base.B2i32(g == 0)
	goto l
m:
	L = av
	goto n
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	B = n
X:
	az = m.G1
	if az == 0 {
		x = B
		F = d
		goto K
	}
	O = B
	goto p
W:
	m.StepsLeft = b - 1
	ax = Fn2318(m, g, 20)
	a = m.M
	b = m.StepsLeft
	N = 1
	ay = m.G1
	if ay == N {
		h = n
		i = d
		j = N
		goto a
	}
	B = ax
	goto X
q:
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	t = base.B2i32(aB == 0)
	goto r
s:
	if t != 0 {
		P = t
		E = d
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, _consts[25]))
	u = aD
	goto t
u:
	m.StepsLeft = b - 1
	aF = m.T0[u].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		h = u
		i = d
		j = 2
		goto a
	}
	k = aF
	goto v
w:
	aI = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(aI) <= 19 {
		goto Y
	}
Z:
	V = *(*int64)(unsafe.Add(a, _consts[27]))
	if V <= 0 {
		goto c
	}
	W = base.I64_extend_i32_s(k)
	X = int64(*(*uint32)(unsafe.Add(a, _consts[22])))
	if V-W <= X {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
c:
	aJ = *(*int32)(unsafe.Add(a, _consts[29]))
	o = aJ
	goto x
Y:
	*(*int32)(unsafe.Add(a, _consts[26])) = 20
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[28])) = 1
	Y = *(*int64)(unsafe.Add(a, _consts[30]))
	if Y == 0 {
		goto c
	}
	if X < Y-W {
		goto c
	}
	G = k
	H = d
	goto d
y:
	m.StepsLeft = b - 1
	aL = m.T0[o].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		h = k
		i = o
		j = 3
		goto a
	}
	f = aL
	goto z
A:
	if f == 0 {
		G = f
		H = o
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[21]))
	v = aO
	goto B
C:
	m.StepsLeft = b - 1
	aQ = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = f
		i = v
		j = 4
		goto a
	}
	C = aQ
	goto D
E:
	aT = 28492568
	aU = *(*int32)(unsafe.Add(a, _consts[22]))
	D = aU + C
	*(*int32)(unsafe.Add(a, _consts[22])) = D
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(aV) < uint32(D) {
		goto ab
	}
ac:
	aW = 28492604
	aX = *(*int32)(unsafe.Add(a, _consts[23]))
	p = aX + 1
	*(*int32)(unsafe.Add(a, _consts[23])) = p
	aY = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(p) <= uint32(aY) {
		c = f
		y = p
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = p
	c = f
	y = p
	goto b
ab:
	*(*int32)(unsafe.Add(a, _consts[31])) = D
	goto ac
G:
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
	w = a0
	goto H
I:
	m.StepsLeft = b - 1
	a2 = m.T0[w].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		h = w
		i = E
		j = 5
		goto a
	}
	Q = a2
	goto J
L:
	R = a4
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	S = 7
	goto O
Q:
	m.StepsLeft = b
	return I
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	goto S
T:
	m.StepsLeft = b - 1
	a9 = Fn2562(m, g, 2, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		h = c
		i = y
		j = 6
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if bc == 98 {
		goto ad
	}
	J = 1
ae:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(U+J)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(base.B2i32(bd == 116))
	m.StepsLeft = b
	return 0
ad:
	J = 2
	goto ae
}
func Fn3001(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, a9, d int32
	var f, P, af, j, ag, k, l, ba, bb, bc, bd, be, bf, bg, r, bh int32
	var ah, bi, v, n, bj, Q, R, bk, ai, S, bl, bm, T, bn, aj, w int32
	var bo, bp, s, bq, ak, br, al, am, U, bs, bt, an, bu, x, bv, bw int32
	var ao, ap, b, y, bx, z, by, aq, bz, ar, as, at, A, g, o, au int32
	var av, aw, bA, bB, ax, bC, bD, ay, az, bE, t, p, u, bF, aA, bG int32
	var aB, bH, bI, V, bJ, W, bK, aC, q, aD, aE, aF, aG, aH, X, bL int32
	var aI, B, bM, bN, bO, bP, bQ, bR, aJ, C, aK, aL, aM, aN, aO, aP int32
	var Y, D, Z, aa, ab, ac, bS, bT, aQ, bU, E, aR, aS, bV, aT, ad int32
	var bW, bX, aU, bY, ae, bZ, aV, b0, F, G, H, I, J, K, L, N int32
	var O, b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	var aW int64
	i = 0
	aX = m.G1
	if aX == 2 {
		goto f
	}
	d = l0
	f = l1
	P = i
	af = i
	j = i
	ag = i
	k = i
	l = i
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	r = i
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	v = af
	n = ag
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	R = v
m:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(r == ai) != 0 {
		goto n
	}
	T = R
o:
	bn = m.G1
	if T != 0 {
		goto p
	}
	aj = 1
q:
	if aj == 0 {
		goto b
	}
	w = T
c:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	s = P
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	U = w
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	x = s
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ao = d
y:
	ap = ao
	b = x
	y = U
z:
	bx = m.G1
	if bx != 0 {
		goto A
	}
	z = base.B2i32(f == 7)
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	as = z
	at = f
	A = l
D:
	g = as
	o = at
	au = y
	av = j
	aw = k
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = m.G1
	if bA == 0 {
		goto F
	}
	t = au
	p = av
	u = aw
G:
	bF = m.G1
	if u != 0 {
		goto H
	}
	aA = 1
I:
	if aA != 0 {
		goto J
	}
	W = t
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aE = p
	aF = u
M:
	aG = W
	aH = aE
	X = aF
N:
	bL = m.G1
	if bL == 0 {
		goto O
	}
	aM = g
	aN = o
	aO = aG
	aP = aH
P:
	Y = aM
	D = aN
	Z = aO
	aa = aP
	ab = X
	ac = A
d:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = aQ
	aR = base.B2i32(aQ < bU)
R:
	if aR != 0 {
		goto S
	}
	aS = 1
T:
	if aS != 0 {
		goto U
	}
	ae = E
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
b:
	m.StepsLeft = c
	return
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 32
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a2
	f = a9
	P = a3
	af = a4
	j = a5
	ag = a6
	k = a7
	l = a8
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = O
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = N
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 32
	m.StepsLeft = c
	return
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	r = bg
	goto i
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+388))
	v = base.B2i32(bi == 0)
	n = ah
	goto k
l:
	if v != 0 {
		w = v
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+201)))
	if Q != 0 {
		w = Q
		goto c
	}
	R = Q
	goto m
n:
	S = 0
	m.StepsLeft = c - 1
	bl = Fn3099(m, d, 22, 25315717, S, S)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		G = d
		H = f
		I = P
		J = R
		K = j
		L = k
		N = l
		O = S
		goto a
	}
	T = bl
	goto o
p:
	aj = bn
	goto q
r:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = bp
	goto s
t:
	if s != 0 {
		ap = d
		b = s
		y = w
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ak == 0 {
		goto X
	}
	am = ak
Y:
	U = am
	goto u
X:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	al = br | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(al)
	am = al
	goto Y
v:
	m.StepsLeft = c - 1
	bt = Fn2518(m, d)
	a = m.M
	c = m.StepsLeft
	an = 1
	bu = m.G1
	if bu == an {
		G = d
		H = f
		I = s
		J = U
		K = j
		L = k
		N = l
		O = an
		goto a
	}
	x = bt
	goto w
x:
	bw = base.B2i32(x == 0)
	if x == 0 {
		goto b
	}
	ao = bw
	goto y
A:
	z = ap
	goto B
C:
	if z != 0 {
		Y = z
		D = f
		Z = y
		aa = j
		ab = k
		ac = l
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bz = base.B2i32(aq <= 0)
	if aq <= 0 {
		Y = bz
		D = f
		Z = y
		aa = j
		ab = k
		ac = l
		goto d
	}
	if f == 9 {
		goto Z
	}
	ar = 1
aa:
	as = 0
	at = 4
	A = ar
	goto D
Z:
	ar = 2
	goto aa
F:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(bB+o)))
	if ax != 0 {
		goto ab
	}
ac:
	ay = A
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	t = ay
	p = az
	u = base.B2i32(az < bE)
	goto G
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+24)))
	if bD&1 != 0 {
		ay = 0
		goto ad
	}
	goto ac
H:
	aA = bF
	goto I
J:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 2) != 0 {
		goto ae
	}
	V = t
af:
	bJ = m.G1
	if bJ == 0 {
		aG = V
		aH = p
		X = u
		goto N
	}
	W = V
	goto K
ae:
	aB = 2
	m.StepsLeft = c - 1
	bH = Fn2533(m, b, aB, g, t, 0)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		G = g
		H = o
		I = b
		J = t
		K = p
		L = u
		N = A
		O = aB
		goto a
	}
	V = bH
	goto af
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = aC + p*20
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	aE = q
	aF = aC
	goto M
O:
	aI = 1
	B = aI << (uint(g) % 32)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = int32(int64(B) | int64(bM))
	if g == aI {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+o)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+9)))
	if bQ == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(int64(B) | int64(bR))
e:
	aJ = o + 16
	C = g + 1
	aK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aL = base.B2i32(C < aK)
	if C < aK {
		g = C
		o = aJ
		au = aL
		av = B
		aw = X
		goto E
	}
	aM = C
	aN = aJ
	aO = aL
	aP = B
	goto P
Q:
	E = Y
	aR = D
	goto R
S:
	aS = bS
	goto T
U:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 3) != 0 {
		goto ag
	}
	aU = E
ah:
	bY = m.G1
	if bY == 0 {
		goto ai
	}
	ae = aU
	goto V
ag:
	aT = 1
	ad = 0
	m.StepsLeft = c - 1
	bW = Fn2533(m, b, aT, ad, ad, ad)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == aT {
		G = E
		H = D
		I = b
		J = Z
		K = aa
		L = ab
		N = ac
		O = 3
		goto a
	}
	aU = bW
	goto ah
ai:
	m.StepsLeft = c
	return
W:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + aV
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = b0 + ae*20
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(F)+1)) = aW
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(F)+9)) = aW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	goto b
}
func Fn3190(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var l, R, S, T, U, V, h, W, X, Y, Z, aa, ab, ac, i, d int32
	var E, F, G, H, n, ad, ae, af, ag, ah, ai, aj, o, ak, al, I int32
	var am, t, c, u, an, J, ao, K, ap, L, p, f, q, aq, N, ar int32
	var as, O, at, au, av, aw, ax, ay, r, az, aA, P, aB, b, aC, v int32
	var w, aD, aE, aF, aG, aH, s, x, y, aI, aJ, aK, Q, aL, aM, j int32
	var aN, z, A, B, C, D, aO, aP, aQ, aR, aS, aT, k, aU, aV, aW int32
	var g, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc int64
	l = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	i = l0
	d = l1
	E = l
	F = l
	G = l
	H = l
	n = l
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	o = l
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	t = E
	c = F
	u = G
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	p = t
	f = u
	q = H
j:
	aq = m.G1
	N = 0
	if base.B2i32(aq == N)|base.B2i32(o == N) != 0 {
		goto k
	}
	O = p
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	r = O
n:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	b = r
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	s = d
	x = f
	y = n
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
	Q = s
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
v:
	j = x
a:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = W
	d = ac
	E = X
	F = Y
	G = Z
	H = aa
	n = ab
	goto d
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 28
	m.StepsLeft = e
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = aj
	goto f
g:
	al = m.G0
	I = al + -64
	m.G0 = I
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = base.B2i32(am == 44)
	c = I
	u = 0
	goto h
i:
	if t != 0 {
		j = u
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if ao == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(i)+24))
		ap = *(*int32)(unsafe.Add(a, uint32(K)+32))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1524
		L = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(L)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
		p = c + 8
		f = L
		q = K
		goto j
	}
	j = 1
	goto a
k:
	m.StepsLeft = e - 1
	ar = Fn2517(m, p, d)
	a = m.M
	e = m.StepsLeft
	as = m.G1
	if as == 1 {
		z = d
		A = p
		B = f
		C = n
		D = 0
		goto b
	}
	O = ar
	goto l
m:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if au == 0 {
		j = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av&536870913 == 536870912 {
		j = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aw != 0 {
		j = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	r = ay
	goto n
o:
	m.StepsLeft = e - 1
	aA = Fn2318(m, r, 52)
	a = m.M
	e = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		z = d
		A = r
		B = f
		C = n
		D = P
		goto b
	}
	b = aA
	goto p
q:
	if b == 0 {
		j = f
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	aD = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(aD)
	aE = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	aF = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aX = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	s = aH
	x = w
	y = aF
	goto r
s:
	m.StepsLeft = e - 1
	aJ = Fn3054(m, s, y, b)
	a = m.M
	e = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		z = s
		A = b
		B = x
		C = y
		D = 2
		goto b
	}
	Q = aJ
	goto t
u:
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = Q
	goto v
w:
	m.G0 = c - -64
	m.StepsLeft = e
	return j
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, c, l, q, d, W, ac, ad, ae, af, ag, aS, aT, aU, aV, aW int32
	var aX, aY, n, aZ, a0, ah, ai, aj, a1, ak, al, X, am, an, a2, ao int32
	var ap, a3, a4, F, G, H, j, I, a5, aq, ar, a6, a7, e, a8, J int32
	var a9, as, at, Y, au, av, ba, Z, bb, aw, ax, ay, aa, K, i, h int32
	var bc, az, L, bd, aA, be, bf, ab, bg, bh, bi, N, bj, o, bk, r int32
	var bl, bm, bn, bo, s, t, O, P, bp, bq, br, Q, bs, aB, R, S int32
	var T, U, V, bt, aC, u, v, w, x, p, bu, bv, bw, y, z, A int32
	var B, C, D, E, bx, by, bz, bA, bB, bC, g, bD, bE, bF int32
	k = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	c = l0
	l = l1
	q = l2
	d = l3
	W = l4
	ac = k
	ad = k
	ae = k
	af = k
	ag = k
e:
	aS = m.G1
	if aS == 2 {
		goto f
	}
	n = k
g:
	aZ = m.G1
	if aZ == 0 {
		goto h
	}
	F = ac
	G = ad
	H = ae
	j = af
	I = ag
i:
	a5 = m.G1
	aq = 0
	if base.B2i32(a5 == aq)|base.B2i32(n == aq) != 0 {
		goto j
	}
	e = H
k:
	a8 = m.G1
	if a8 != 0 {
		goto l
	}
	J = base.B2i32(e == 0)
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	K = q
	i = J
	h = G
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	L = K
q:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	bf = m.G1
	if bf == 0 {
		u = c
		v = L
		w = d
		x = i
		p = h
		goto b
	}
	ab = L
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	N = ab
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	o = N
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	s = o
	t = d
	O = i
	P = h
z:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	Q = c
B:
	bs = m.G1
	if Q != 0 {
		goto C
	}
	aB = 1
D:
	if aB == 0 {
		u = Q
		v = s
		w = t
		x = O
		p = P
		goto b
	}
	R = Q
	S = s
	T = t
	U = O
	V = P
c:
	bt = m.G1
	if bt != 0 {
		goto E
	}
	aC = e
F:
	u = R
	v = S
	w = T
	x = U
	p = aC
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
H:
	bw = m.G1
	if bw == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 40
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
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aI
	l = aR
	q = aJ
	d = aK
	W = aL
	ac = aM
	ad = aN
	ae = aO
	af = aP
	ag = aQ
	goto e
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = E
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = I
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 40
	m.StepsLeft = b
	return 0
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	n = aY
	goto g
h:
	a0 = m.G0
	ah = a0 - 16
	m.G0 = ah
	ai = l + 52
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+23)))
	if a1&1 != 0 {
		goto J
	}
	ap = ai
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	F = a3
	G = 0
	H = a4
	j = ah
	I = aj
	goto i
J:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ai)))
	if al == 0 {
		goto L
	}
	X = ak + 12
	am = -1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = am + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if al != a2 {
		X = X + 16
		am = an
		goto M
	}
	ao = an
N:
	ap = ak + ao<<4
	goto K
L:
	ao = -32768
	goto N
j:
	ar = 0
	m.StepsLeft = b - 1
	a6 = Fn2513(m, c, ar, H, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = c
		z = q
		A = d
		B = F
		C = G
		D = H
		E = ar
		goto a
	}
	e = a6
	goto k
l:
	J = F
	goto m
n:
	if J != 0 {
		u = c
		v = q
		w = d
		x = J
		p = G
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if at == 0 {
		goto O
	}
	Y = as + 12
	au = -1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = au + 1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if at != ba {
		Y = Y + 16
		au = av
		goto P
	}
	Z = av
Q:
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	bb = *(*int32)(unsafe.Add(a, uint32(as+Z<<4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	aw = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if ax == 2 {
		goto R
	}
	ay = aw
S:
	if ax == 1 {
		goto T
	}
	aa = ay
U:
	K = base.B2i32(aa == 0)
	i = aa
	h = aw
	goto o
O:
	Z = -32768
	goto Q
R:
	ay = 25172681
	goto S
T:
	aa = 25271246
	goto U
p:
	if K != 0 {
		ab = K
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = 25253567
	L = az
	goto q
r:
	m.StepsLeft = b - 1
	Fn2362(m, c, 25372571, j)
	a = m.M
	b = m.StepsLeft
	aA = 1
	be = m.G1
	if be == aA {
		y = c
		z = L
		A = d
		B = i
		C = h
		D = e
		E = aA
		goto a
	}
	goto s
u:
	m.StepsLeft = b - 1
	bh = Fn3300(m, c, e)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		y = c
		z = ab
		A = d
		B = i
		C = h
		D = e
		E = 2
		goto a
	}
	N = bh
	goto v
w:
	if N != 0 {
		u = c
		v = N
		w = d
		x = i
		p = h
		goto b
	}
	o = base.B2i32(W == 0)
	goto x
y:
	if o != 0 {
		R = c
		S = o
		T = d
		U = i
		V = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+388))
	if bl == 0 {
		R = c
		S = o
		T = d
		U = r
		V = h
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+201)))
	if bm != 0 {
		R = c
		S = o
		T = d
		U = r
		V = h
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	s = bn
	t = bo
	O = r
	P = 0
	goto z
A:
	m.StepsLeft = b - 1
	bq = Fn3099(m, c, 26, s, t, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = c
		z = s
		A = t
		B = O
		C = P
		D = e
		E = 3
		goto a
	}
	Q = bq
	goto B
C:
	aB = bs
	goto D
E:
	aC = V
	goto F
G:
	m.StepsLeft = b - 1
	Fn2882(m, I, l)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		y = u
		z = v
		A = w
		B = x
		C = p
		D = e
		E = 4
		goto a
	}
	goto H
I:
	m.G0 = j + 16
	m.StepsLeft = b
	return p
}
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var h, d, af, ag, H, s, ah, ai, t, a4, a5, a6, a7, a8, a9, ba int32
	var u, bb, I, bc, aj, j, v, i, g, bd, w, be, bf, J, ak, bg int32
	var al, am, K, an, ao, ap, bh, L, x, N, bi, aq, k, ar, as, bj int32
	var bk, bl, y, l, bm, at, au, bn, bo, O, bp, P, av, aw, ax, ay int32
	var z, az, A, bq, br, n, bs, bt, aA, bu, B, bv, o, p, q, bw int32
	var bx, Q, by, aB, bz, bA, bB, aC, aD, bC, bD, R, aE, bE, aF, bF int32
	var S, bG, aG, bH, bI, aH, aI, aJ, aK, C, aL, T, D, E, U, aM int32
	var bJ, bK, bL, V, bM, bN, bO, F, bP, bQ, bR, W, bS, bT, aN, G int32
	var bU, X, bV, bW, bX, aO, aP, r, bY, Y, Z, aa, ab, ac, ad, ae int32
	var bZ, b0, b1, b2, b3, b4, e, b5, b6, b7 int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto d
	}
	h = l0
	d = l1
	af = f
	ag = f
	H = f
	s = f
	ah = f
	ai = f
	t = f
e:
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	u = f
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	j = af
	v = ag
	i = ah
	g = ai
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	L = j
	x = v
	N = H
k:
	bi = m.G1
	if x != 0 {
		goto l
	}
	aq = 1
m:
	if aq != 0 {
		goto n
	}
	z = L
	az = x
	A = N
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	n = az
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
	B = z
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	o = B
	p = n
	q = A
a:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	Q = o
v:
	by = m.G1
	if by == 0 {
		goto w
	}
	aI = h
	aJ = Q
	aK = p
	C = q
	aL = s
x:
	T = aI
	D = aJ
	E = aK
	U = aL
	aM = t
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	V = aM
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	F = U
C:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
	W = F
E:
	bS = m.G1
	if bS == 0 {
		goto F
	}
	aN = W
G:
	G = aN
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	aP = C
N:
	r = aP
b:
	bY = m.G1
	if bY == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aV
	d = a3
	af = aW
	ag = aX
	H = aY
	s = aZ
	ah = a0
	ai = a1
	t = a2
	goto e
c:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ae
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ad
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 36
	m.StepsLeft = b
	return 0
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	u = ba
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	j = aj
	v = base.B2i32(aj == 0)
	i = I
	g = bc
	goto i
j:
	if v != 0 {
		o = j
		p = v
		q = H
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = base.B2i32(w <= 0)
	if w <= 0 {
		o = j
		p = w
		q = be
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+24))
	J = bf
	ak = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	al = base.B2i32(bg == d)
	if al != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(g)+36))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
		L = ap
		x = base.B2i32(bh != 44)
		N = al
		goto k
	}
	am = J + 48
	K = ak - 1
	an = 0
	ao = base.B2i32(K == an)
	if ao == an {
		J = am
		ak = K
		goto P
	}
	o = am
	p = K
	q = ao
	goto a
l:
	aq = bi
	goto m
n:
	k = L
	ar = x
	as = N
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto R
	}
	y = ar
	l = as
S:
	bm = m.G1
	at = 0
	if base.B2i32(bm == at)|base.B2i32(u == at) != 0 {
		goto T
	}
	O = y
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	ax = k
	ay = O
W:
	z = ax
	az = ay
	A = l
	goto o
R:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+16))
	y = bl
	l = bk
	goto S
T:
	au = 0
	m.StepsLeft = b - 1
	bn = Fn3334(m, au, d, y, l)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		Y = h
		Z = k
		aa = y
		ab = l
		ac = s
		ad = t
		ae = au
		goto c
	}
	O = bn
	goto U
V:
	if O == 0 {
		goto X
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aw = base.B2i32(av == 44)
	if av == 44 {
		k = P
		ar = aw
		as = l
		goto Q
	}
	ax = P
	ay = aw
	goto W
X:
	m.StepsLeft = b
	return 1
p:
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = br
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn3334(m, 0, d, z, n)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bu = m.G1
	if bu == aA {
		Y = h
		Z = z
		aa = n
		ab = A
		ac = s
		ad = t
		ae = aA
		goto c
	}
	B = bt
	goto s
t:
	if B != 0 {
		o = B
		p = n
		q = A
		goto a
	}
	m.StepsLeft = b
	return 1
u:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = bx - 168
	goto v
w:
	switch Q {
	case 0, 2:
		goto Y
	default:
	}
	S = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if bG&8 == S {
		r = S
		goto b
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if aG == 0 {
		r = S
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aH = 0
	aI = aH
	aJ = aH
	aK = 8
	C = bI
	aL = aG
	goto x
Y:
	aB = 0
	bz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bz != bA {
		r = aB
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+52)))
	if aD != 0 {
		goto Z
	}
aa:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(bF)
	m.StepsLeft = b
	return 2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	R = bC
	aE = aD
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if bD == bE {
		r = aB
		goto b
	}
	aF = aE - 1
	if aF != 0 {
		R = R + 2
		aE = aF
		goto ab
	}
	goto aa
z:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK+D))))
	V = base.B2i32(bL != 65534)
	goto A
B:
	if V != 0 {
		G = U
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+E)))
	F = bO
	goto C
D:
	m.StepsLeft = b - 1
	bQ = Fn3334(m, 0, d, F, C)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		Y = T
		Z = D
		aa = E
		ab = C
		ac = F
		ad = V
		ae = 2
		goto c
	}
	W = bQ
	goto E
F:
	if W == 0 {
		goto L
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	aN = bT
	goto G
I:
	X = T + 1
	bV = base.B2i32(uint32(X) < uint32(G&65535))
	if uint32(X) < uint32(G&65535) {
		T = X
		D = D + 2
		E = E + 16
		U = G
		aM = bV
		goto y
	}
	goto J
K:
	m.StepsLeft = b
	return 0
M:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(aO)
	aP = aO
	goto N
O:
	m.StepsLeft = b
	return r
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bU, bV, bW, bX, bY, l, bZ, b0, b1, b2, b3, b4, i, aM, C int32
	var ah, ai, aj, b5, b6, b7, b8, b9, ca, cb, n, cc, cd, Q, ce, aN int32
	var D, cf, cg, ch, ci, cj, E, ck, cl, cm, cn, co, c, aO, aP, ak int32
	var R, cp, cq, cr, cs, ct, cu, cv, al, cw, aQ, j, S, cx, cy, p int32
	var T, cz, am, cA, aR, aS, aT, U, V, cB, aU, aV, cC, cD, an, cE int32
	var aW, cF, cG, cH, cI, aX, cJ, aY, aZ, W, X, ao, ap, cK, cL, cM int32
	var Y, a0, a1, aq, cN, a2, cO, cP, cQ, ar, cR, cS, a3, a4, cT, a5 int32
	var a6, a7, a8, a9, cU, cV, cW, cX, cY, cZ, F, c0, c1, c2, q, c3 int32
	var h, c4, ba, bb, as, k, e, c5, bc, c6, c7, bd, c8, be, bf, at int32
	var au, av, c9, da, db, dc, dd, de, bg, df, dg, Z, aa, dh, di, dj int32
	var dk, dl, dm, dn, do, bh, dp, dq, bi, dr, ds, dt, du, dv, dw, dx int32
	var dy, bj, dz, dA, dB, aw, bk, dC, bl, G, d, dD, bm, dE, H, I int32
	var dF, dG, bn, dH, dI, bo, dJ, r, dK, dL, dM, dN, g, dO, ab, dP int32
	var dQ, bp, dR, dS, dT, dU, dV, bq, dW, dX, s, ax, dY, dZ, d0, d1 int32
	var d2, d3, d4, ay, d5, d6, br, d7, J, bs, bt, d8, bu, d9, ea, eb int32
	var ec, ed, az, ee, bv, ef, f, aA, eg, eh, ei, ej, bw, ek, bx, aB int32
	var el, by, em, en, bz, bA, K, eo, bB, bC, bD, bE, ep, eq, er, es int32
	var et, eu, bF, ev, ew, ex, ey, ez, bG, eA, t, bH, ac, bI, bJ, bK int32
	var eB, aC, eC, ad, eD, aD, eE, aE, aF, ae, bL, bM, bN, bO, L, bP int32
	var aG, bQ, eF, aH, eG, eH, bR, bS, N, aI, aJ, aK, eI, eJ, eK, eL int32
	var u, v, w, x, y, z, A, eM, eN, eO, eP, eQ, eR, o, eS, eT int32
	var eU int32
	var eV, af, bT, eW, ag, O, aL, B int64
	P = 0
	bU = m.G1
	if bU == 2 {
		goto k
	}
	i = l0
	aM = l1
	C = l2
	ah = P
	ai = P
	aj = P
	af = 0
l:
	b5 = m.G1
	if b5 == 2 {
		goto m
	}
	n = P
n:
	cc = m.G1
	if cc == 0 {
		goto o
	}
	Q = aM
p:
	ce = m.G1
	aN = 0
	if base.B2i32(ce == aN)|base.B2i32(n == aN) != 0 {
		goto q
	}
	h = ai
r:
	c4 = m.G1
	if c4 == 0 {
		goto s
	}
	as = Q
	k = C
	e = aj
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	au = as
	av = ah
v:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	bl = av
x:
	G = au
	d = bl
d:
	dD = m.G1
	if dD == 0 {
		goto y
	}
	H = G
	I = k
	ag = af
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
B:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	bo = i
D:
	dJ = m.G1
	if dJ == 0 {
		goto E
	}
	r = bo
F:
	dK = m.G1
	if dK != 0 {
		goto G
	}
	O = ag | 1
H:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
	g = H
J:
	dO = m.G1
	if dO != 0 {
		goto K
	}
	ab = base.B2i32(g == 0)
L:
	dP = m.G1
	if ab|dP == 0 {
		goto M
	}
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	bG = ab
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	bL = bG
	bM = d
	bN = h
	bO = e
S:
	L = bL
	bP = bM
	aG = bN
	bQ = bO
T:
	eF = m.G1
	if eF == 0 {
		goto U
	}
	bR = L
	bS = aG
V:
	N = bR
	aI = bP
	aJ = bS
	aK = bQ
f:
	eI = m.G1
	if eI == 0 {
		goto W
	}
	aL = O
X:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(n == 5) != 0 {
		goto Y
	}
g:
	m.StepsLeft = b
	return
k:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 32
	bY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	eV = *(*int64)(unsafe.Add(a, uint32(l)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = bZ
	aM = b4
	C = b0
	ah = b1
	ai = b2
	aj = b3
	af = eV
	goto l
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = A
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = B
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 32
	m.StepsLeft = b
	return
m:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	n = cb
	goto n
o:
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	Q = cd
	goto p
q:
	D = 0
	cf = m.G1
	if cf == 2 {
		goto Z
	}
	c = Q
	aO = D
	aP = D
	ak = D
	R = D
aa:
	cp = m.G1
	if cp == 2 {
		goto ab
	}
	al = D
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	j = aO
	S = aP
ae:
	cx = m.G1
	if cx == 0 {
		goto af
	}
	p = S
	T = ak
ag:
	cz = m.G1
	if cz == 0 {
		goto ah
	}
	U = T
	V = R
ai:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(al == aU) != 0 {
		goto aj
	}
	an = j
ak:
	cE = m.G1
	if cE == 0 {
		goto al
	}
	aY = an
	aZ = p
am:
	W = aY
	X = aZ
	ao = U
	ap = V
h:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	Y = W
	a0 = X
	a1 = ao
	aq = ap
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
aq:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(al == 1) != 0 {
		goto ar
	}
	a3 = aq
as:
	a4 = a3
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c3 = m.G1
	if c3 == 1 {
		u = i
		v = Q
		w = C
		x = ah
		y = ai
		z = aj
		B = af
		A = 0
		goto a
	}
	h = q
	goto r
Z:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 20
	cj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(E)+16))
	co = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = ck
	aO = co
	aP = cl
	ak = cm
	R = cn
	goto aa
i:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a9
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = a8
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	q = 0
	goto b
ab:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	al = cv
	goto ac
ad:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	j = aQ
	S = base.B2i32(aQ&18 == 0)
	goto ae
af:
	if S != 0 {
		Y = j
		a0 = S
		a1 = ak
		aq = R
		goto ao
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = cy
	T = base.B2i32(j&1024 == 0)
	goto ag
ah:
	if T != 0 {
		W = j
		X = p
		ao = T
		ap = R
		goto h
	}
	am = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = cA + p
	if aR <= am {
		goto av
	}
	aT = aR
aw:
	U = aT
	V = am
	goto ai
av:
	aS = 1
	if j&16 == 0 {
		W = j
		X = p
		ao = aS
		ap = am
		goto h
	}
	aT = aS
	goto aw
aj:
	aV = 1
	m.StepsLeft = b - 1
	cC = Fn2363(m, c, U, aV)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == aV {
		a5 = j
		a6 = p
		a7 = U
		a8 = V
		a9 = 0
		goto i
	}
	an = cC
	goto ak
al:
	if an != 0 {
		a4 = V
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW != 0 {
		goto ax
	}
ay:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = cH + cI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aY = cJ & -1537
	aZ = aX
	goto am
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, cF+cG, int32(0), aW)
	goto ay
an:
	cL = W | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cL)
	if X != 0 {
		cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
		q = cM
		goto b
	}
	q = 0
	goto b
ap:
	a2 = 514
	if Y&a2 != a2 {
		goto az
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if cO == 1 {
		cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
		q = cP
		goto b
	}
az:
	if Y&1 == 0 {
		goto aq
	}
	q = 0
	goto b
ar:
	ar = 1
	m.StepsLeft = b - 1
	cR = Fn2311(m, c, ar)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == ar {
		a5 = Y
		a6 = a0
		a7 = a1
		a8 = aq
		a9 = ar
		goto i
	}
	a3 = cR
	goto as
au:
	q = a4
	goto b
s:
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+16)))
	as = base.B2i32(bb&2 == 0)
	k = ba
	e = bb
	goto t
u:
	if as != 0 {
		goto aA
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	c6 = base.B2i32(bc != 1)
	if bc == 1 {
		c7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
		G = c6
		d = c7
		goto d
	}
aA:
	if e&16 != 0 {
		goto aB
	}
	bf = 0
	at = e & 1
	if at != 0 {
		G = at
		d = bf
		goto d
	}
	au = at
	av = bf
	goto v
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c8 = base.B2i32(e&1024 == 0)
	if e&1024 == 0 {
		G = c8
		d = bd
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	G = be
	d = bd + be
	goto d
w:
	da = m.G1
	if da == 2 {
		goto aC
	}
	Z = k
	aa = 1
aD:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aE
	}
	bh = 0
aF:
	if base.B2i32(dh == 0)|base.B2i32(bh == 0) != 0 {
		goto aG
	}
	bi = aa
aH:
	dr = m.G1
	if dr == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = 1
	dC = m.G1
	if dC == bk {
		u = i
		v = au
		w = k
		x = av
		y = h
		z = e
		B = af
		A = bk
		goto a
	}
	bl = aw
	goto x
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bg)))
	dg = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Z = df
	aa = dg
	goto aD
aJ:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Z
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aa
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	aw = 0
	goto e
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bh = do
	goto aF
aG:
	m.StepsLeft = b - 1
	dp = Fn2311(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aJ
	}
	bi = dp
	goto aH
aI:
	if bi != 0 {
		ds = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		aw = ds
		goto e
	}
	aw = 0
	goto e
y:
	bT = base.I64_extend_i32_s(d) << 1
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	dE = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	eW = int64(*(*int32)(unsafe.Add(a, uint32(dE)+128)))
	H = base.B2i32(bT < eW)
	I = bm
	ag = bT
	goto z
A:
	if H != 0 {
		r = i
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 18
	goto B
C:
	bn = 1
	m.StepsLeft = b - 1
	dH = Fn2366(m, I, 25253090, -1, bn, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bn {
		u = i
		v = H
		w = I
		x = d
		y = h
		z = e
		B = ag
		A = 2
		goto a
	}
	bo = dH
	goto D
E:
	m.StepsLeft = b
	return
G:
	O = ag
	goto H
I:
	m.StepsLeft = b - 1
	dM = Fn2302(m, O)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		u = r
		v = H
		w = I
		x = d
		y = h
		z = e
		B = O
		A = 3
		goto a
	}
	g = dM
	goto J
K:
	ab = I
	goto L
M:
	if d <= 0 {
		N = g
		aI = d
		aJ = h
		aK = e
		goto f
	}
	if d != 1 {
		bG = g
		goto Q
	}
	L = g
	bP = d
	aG = h
	bQ = e
	goto T
N:
	bp = 0
	dR = m.G1
	if dR == 2 {
		goto aK
	}
	s = r
	ax = bp
aL:
	dY = m.G1
	if dY == 2 {
		goto aM
	}
	ay = bp
aN:
	d5 = m.G1
	d6 = m.G1
	if d6 != 0 {
		goto aO
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	J = br
	bs = base.B2i32(d7&144 == 0)
aP:
	if bs != 0 {
		goto aQ
	}
	bt = 1
aR:
	if bt != 0 {
		goto aS
	}
aT:
	ec = m.G1
	if ec == 0 {
		goto aU
	}
aV:
	az = J
aW:
	ee = m.G1
	if ee == 0 {
		goto aX
	}
	f = s
	aA = az
aY:
	eg = m.G1
	if eg == 0 {
		goto aZ
	}
	aB = aA
a0:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
a2:
	en = m.G1
	if en == 0 {
		goto a3
	}
c:
	ey = m.G1
	if ey == 1 {
		u = r
		v = g
		w = ab
		x = d
		y = h
		z = e
		B = O
		A = 4
		goto a
	}
	goto O
aK:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bq)))
	dX = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	s = dW
	ax = dX
	goto aL
j:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bE
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bC
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	goto c
aM:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ay = d4
	goto aN
aO:
	J = ax
	bs = ax
	goto aP
aQ:
	bt = d5
	goto aR
aS:
	d8 = m.G1
	bu = 0
	if base.B2i32(d8 == bu)|base.B2i32(ay == bu) != 0 {
		goto a4
	}
a5:
	ea = m.G1
	if ea == 0 {
		goto a6
	}
	goto aT
a4:
	m.StepsLeft = b - 1
	Fn2367(m, J)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bC = s
		bD = J
		bE = 0
		goto j
	}
	goto a5
a6:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	az = eb
	goto aW
aU:
	ed = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(ed)
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(az)+20))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+83)))
	f = bv
	aA = ef
	goto aY
aZ:
	if aA != 0 {
		goto c
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if eh != 0 {
		goto c
	}
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if 0 < ej {
		goto a7
	}
a8:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(bw)
	ek = *(*int32)(unsafe.Add(a, uint32(f)+328))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = ek + 1
	bx = *(*int32)(unsafe.Add(a, uint32(f)+288))
	if bx == bw {
		goto c
	}
	aB = bx
	goto a0
a7:
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = 1
	goto a8
a1:
	m.StepsLeft = b - 1
	Fn2362(m, aB, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	em = m.G1
	if em == by {
		bC = f
		bD = aB
		bE = by
		goto j
	}
	goto a2
a3:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+288))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 7
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+164))
	if bA == 0 {
		goto c
	}
	K = bA
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 7
	eo = *(*int32)(unsafe.Add(a, uint32(K)+40))
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = eo + 1
	bB = *(*int32)(unsafe.Add(a, uint32(K)+164))
	if bB != 0 {
		K = bB
		goto a9
	}
	goto c
P:
	m.StepsLeft = b
	return
R:
	t = g
	bH = d & 2147483646
	ac = h
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bK = 15
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bJ&bK)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(t+bI))) = uint8(eB)
	aC = 4
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(aC)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(eC)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bI))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ad&bK)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(t+3))) = uint8(eD)
	aD = 2
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(aC)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(t+aD))) = uint8(eE)
	aE = t + aC
	aF = ac + aD
	ae = bH - aD
	if ae != 0 {
		t = aE
		bH = ae
		ac = aF
		goto ba
	}
	if d&1 == 0 {
		N = aE
		aI = ae
		aJ = aF
		aK = ad
		goto f
	}
	bL = aE
	bM = ae
	bN = aF
	bO = ad
	goto S
U:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aH&15)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+1)) = uint8(eG)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>4))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(eH)
	bR = L + 2
	bS = aH
	goto V
W:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(eJ)
	aL = base.I64_extend_i32_s(N - g)
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2460(m, r, g, aL, 1448, 16)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		u = r
		v = g
		w = N
		x = aI
		y = aJ
		z = aK
		B = aL
		A = 5
		goto a
	}
	goto g
	goto g
}
func Fn3717(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aN, aO, aP, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, n, K int32
	var ag, ah, ai, y, z, aZ, a0, a1, a2, a3, a4, a5, h, a6, a7, A int32
	var a8, L, a9, N, aj, ak, al, am, an, ba, O, P, Q, e, bb, ao int32
	var bc, bd, R, be, B, S, ap, T, U, c, bf, aq, C, V, bg, ar int32
	var as, o, W, i, at, au, bh, av, j, k, bi, bj, D, bk, bl, E int32
	var bm, bn, aw, bo, X, bp, bq, ax, br, bs, ay, az, aA, aB, Y, bt int32
	var bu, F, bv, bw, bx, by, aC, p, Z, bz, aD, G, aE, aF, aG, aH int32
	var aI, aa, H, ab, ac, bA, bB, I, bC, bD, J, bE, bF, bG, ad, bH int32
	var bI, bJ, bK, bL, aJ, aK, aL, aM, bM, bN, ae, bO, bP, bQ, bR, bS int32
	var q, r, s, t, u, v, w, bT, bU, bV, bW, bX, bY, f, bZ, b0 int32
	var b1 int32
	var b2, af, b3, l, b4, x int64
	_, _, _, _ = bq, br, bI, bK
	g = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	n = l0
	K = g
	ag = g
	ah = g
	ai = g
	y = g
	z = g
	af = 0
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	h = g
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	O = n
	P = ag
	Q = ah
	e = ai
j:
	bb = m.G1
	ao = 0
	if base.B2i32(bb == ao)|base.B2i32(h == ao) != 0 {
		goto k
	}
	l = af
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	R = O
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	T = R
	U = P
	c = Q
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	C = T
	V = K
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	ar = C
	as = U
t:
	o = ar
	W = V
	i = as
	at = y
	au = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto v
	}
	j = at
	k = au
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	D = W
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	E = D
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	X = E
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	az = X
	aA = k
E:
	aB = az
	Y = aA
F:
	bt = m.G1
	if bt == 0 {
		goto G
	}
	F = aB
H:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	aC = F
L:
	p = aC
	Z = Y
M:
	bz = m.G1
	if bz == 0 {
		goto N
	}
	aF = o
	aG = i
	aH = j
O:
	aI = aF
	aa = p
	H = aG
	ab = aH
	ac = Z
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	I = aI
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	J = I
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	ad = H
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	aK = J
X:
	aL = aK
	aM = ad
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	ae = aL
aa:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
c:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
b:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = aS
	K = aT
	ag = aY
	ah = aU
	ai = aV
	y = aW
	z = aX
	af = b2
	goto f
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = w
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = x
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 36
	m.StepsLeft = b
	return 0
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	h = a5
	goto h
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	A = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	a8 = base.B2i32(A == 0)
	if A == 0 {
		al = A
		am = a8
		goto d
	}
	L = A
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if n != a9 {
		goto af
	}
	m.StepsLeft = b
	return 0
d:
	an = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(an)+4))
	O = an
	P = al
	Q = am
	e = ba
	goto j
af:
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aj = 0
	ak = base.B2i32(N == aj)
	if ak == aj {
		L = N
		goto ae
	}
	al = N
	am = ak
	goto d
k:
	m.StepsLeft = b - 1
	b3 = Fn3798(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		q = O
		r = K
		s = P
		t = Q
		u = y
		v = z
		x = af
		w = 0
		goto a
	}
	l = b3
	goto l
m:
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+104))
	R = base.B2i32(b4 == l)
	goto n
o:
	if R != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if B == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = S - ap
	T = base.B2i32(ap < S)
	U = S
	c = B
	goto p
q:
	if T != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = base.B2i32(aq <= 0)
	V = aq
	goto r
s:
	if C != 0 {
		aI = C
		aa = V
		H = U
		ab = y
		ac = z
		goto P
	}
	ar = 0
	as = c + 40
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	j = av
	k = base.B2i32(av == 0)
	goto w
x:
	if k != 0 {
		p = W
		Z = k
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	D = base.B2i32(bj == 0)
	goto y
z:
	if D != 0 {
		aB = D
		Y = k
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, _consts[21]))
	E = bl
	goto A
B:
	m.StepsLeft = b - 1
	bn = m.T0[E].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bo = m.G1
	if bo == aw {
		q = o
		r = E
		s = i
		t = c
		u = j
		v = k
		x = l
		w = aw
		goto a
	}
	X = bn
	goto C
D:
	bq = 28492568
	ax = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = ax - X
	br = 28492604
	bs = *(*int32)(unsafe.Add(a, _consts[23]))
	ay = bs - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = ay
	az = ay
	aA = ax
	goto E
G:
	bu = *(*int32)(unsafe.Add(a, _consts[24]))
	F = bu
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		q = o
		r = F
		s = i
		t = c
		u = j
		v = Y
		x = l
		w = 2
		goto a
	}
	goto J
K:
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = by
	goto L
N:
	aD = i + 12
	G = o + 1
	aE = base.B2i32(G < p)
	if G < p {
		o = G
		W = p
		i = aD
		at = aE
		au = Z
		goto u
	}
	aF = G
	aG = aD
	aH = aE
	goto O
Q:
	bB = *(*int32)(unsafe.Add(a, _consts[20]))
	I = base.B2i32(bB == 0)
	goto R
S:
	if I != 0 {
		aL = I
		aM = H
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, _consts[21]))
	J = bD
	goto T
U:
	m.StepsLeft = b - 1
	bF = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		q = J
		r = aa
		s = H
		t = c
		u = ab
		v = ac
		x = l
		w = 3
		goto a
	}
	ad = bF
	goto V
W:
	bI = 28492568
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bJ - ad
	bK = 28492604
	bL = *(*int32)(unsafe.Add(a, _consts[23]))
	aJ = bL - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aJ
	aK = aJ
	goto X
Z:
	bN = *(*int32)(unsafe.Add(a, _consts[24]))
	ae = bN
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = ae
		r = aa
		s = aM
		t = c
		u = ab
		v = ac
		x = l
		w = 4
		goto a
	}
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 0
	goto b
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	m.StepsLeft = b
	return bS
}
func Fn4245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, c, h, i, j, S, t, u, v, T, w, U, V, W, x, y int32
	var X, Y, Z, aa, ab, z, ac, A, ad, B, k, l, C, ae, af, ag int32
	var ah, ai, D, E, F, aj, ak, e, al, am, d, n, G, an, H, I int32
	var ao, aR, ap, aq, J, ar, K, as, L, o, p, aS, N, aT, at, aU int32
	var au, aV, av, aw, q, ax, f int32
	var O, ay, aW, aX, az, aY, aZ, aA, aB, P, aC, a0, a1, aD, g, aE int64
	var a2, aF, aG, Q, aH, a3, aI, r, a4, aJ, a5, aK, a6, aL, aM, aN int64
	var aO, a7, aP, aQ, R int64
	s = 0
	O = base.I64_extend_i32_s(s - l6)
	if uint32(l3) < uint32(l5) {
		goto f
	}
	c = l5
g:
	if c == 0 {
		g = O
		goto b
	}
	if c != 1 {
		goto h
	}
	aC = O
	T = s
i:
	w = T << 2
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(l2+w))))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(l4+w))))
	aD = a0 - a1 + aC
	*(*uint32)(unsafe.Add(a, uint32(l0+w))) = uint32(aD)
	g = aD >> 32
b:
	if uint32(l3) < uint32(l5) {
		goto j
	}
	if uint32(l3) <= uint32(l5) {
		R = g
		e = c
		goto c
	}
	ai = c << 2
	D = l2 + ai
	aO = g
	E = c
	F = l0 + ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		d = E
		goto d
	}
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aP = a7 - 1
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aP)
	aj = 4
	aQ = aP >> 32
	ak = E + 1
	if l3 != ak {
		D = D + aj
		aO = aQ
		E = ak
		F = F + aj
		goto k
	}
	R = aQ
	e = l3
c:
	if R == 0 {
		d = e
		goto d
	}
	al = 1
	if uint32(l1) <= uint32(e) {
		f = al
		goto a
	}
	am = (l1 - e) << 2
	if am == 0 {
		f = al
		goto a
	}
	base.MemoryFill(m, l0+e<<2, int32(255), am)
	m.StepsLeft = b
	return 1
f:
	c = l3
	goto g
h:
	h = l0
	ay = O
	i = l4
	j = l2
	S = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	az = aW - aX + ay
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(az)
	t = 4
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(j+t))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(i+t))))
	aA = 32
	aB = aY - aZ + az>>(uint(aA)%64)
	*(*uint32)(unsafe.Add(a, uint32(h+t))) = uint32(aB)
	P = aB >> (uint(aA) % 64)
	u = 8
	v = S + 2
	if c&-2 != v {
		h = h + u
		ay = P
		i = i + u
		j = j + u
		S = v
		goto l
	}
	if c&1 == 0 {
		g = P
		goto b
	}
	aC = P
	T = v
	goto i
a:
	m.StepsLeft = b
	return f
d:
	n = 0
	if base.B2i32(l0 == l2)&base.B2i32(l1 == l3) != 0 {
		f = n
		goto a
	}
	if uint32(d) < uint32(l3) {
		goto m
	}
	q = d
n:
	if uint32(l1) <= uint32(q) {
		f = n
		goto a
	}
	ax = (l1 - q) << 2
	if ax == 0 {
		f = n
		goto a
	}
	base.MemoryFill(m, l0+q<<2, int32(0), ax)
	f = n
	goto a
j:
	U = (l5 - c) & 3
	if U == 0 {
		goto o
	}
	V = c << 2
	W = c
	aE = g
	x = l4 + V
	y = l0 + V
	X = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	aF = aE - a2
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(aF)
	Y = 4
	Z = 1
	aa = W + Z
	aG = aF >> 32
	ab = X - Z
	if ab != 0 {
		W = aa
		aE = aG
		x = x + Y
		y = y + Y
		X = ab
		goto p
	}
	z = aa
	Q = aG
q:
	if uint32(c-l5) <= 4294967292 {
		goto r
	}
	aN = Q
s:
	R = aN
	e = l5
	goto c
o:
	z = c
	Q = g
	goto q
r:
	ac = z << 2
	A = l4
	ad = z
	aH = Q
	B = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ac + B
	l = A + ac
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aI = aH - a3
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(aI)
	C = 4
	r = 32
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l+C))))
	aJ = aI>>(uint(r)%64) - a4
	*(*uint32)(unsafe.Add(a, uint32(k+C))) = uint32(aJ)
	ae = 8
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(l+ae))))
	aK = aJ>>(uint(r)%64) - a5
	*(*uint32)(unsafe.Add(a, uint32(k+ae))) = uint32(aK)
	af = 12
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l+af))))
	aL = aK>>(uint(r)%64) - a6
	*(*uint32)(unsafe.Add(a, uint32(k+af))) = uint32(aL)
	aM = aL >> (uint(r) % 64)
	ag = 16
	ah = ad + C
	if l5 != ah {
		A = A + ag
		ad = ah
		aH = aM
		B = B + ag
		goto t
	}
	aN = aM
	goto s
m:
	G = (l3 - d) & 3
	if G != 0 {
		goto u
	}
	J = d
v:
	if uint32(d-l3) <= 4294967292 {
		goto w
	}
e:
	q = l3
	goto n
u:
	an = d << 2
	H = l2 + an
	I = l0 + an
	ao = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	ap = 4
	aq = ao - 1
	if aq != 0 {
		H = H + ap
		I = I + ap
		ao = aq
		goto x
	}
	J = d + G
	goto v
w:
	ar = J << 2
	K = l2
	as = J
	L = l0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = L + ar
	p = K + ar
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	N = 4
	aT = *(*int32)(unsafe.Add(a, uint32(p+N)))
	*(*int32)(unsafe.Add(a, uint32(o+N))) = aT
	at = 8
	aU = *(*int32)(unsafe.Add(a, uint32(p+at)))
	*(*int32)(unsafe.Add(a, uint32(o+at))) = aU
	au = 12
	aV = *(*int32)(unsafe.Add(a, uint32(p+au)))
	*(*int32)(unsafe.Add(a, uint32(o+au))) = aV
	av = 16
	aw = as + N
	if l3 != aw {
		K = K + av
		as = aw
		L = L + av
		goto y
	}
	goto e
	goto e
}
func Fn4248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bb, bc, bd, be, bf, q, bg, bh, bi, e, f, U, bj, bk, bl int32
	var bm, bn, bo, bp, V, bq, br, W, X, Y, Z, r, s, t, aa, u int32
	var c, ab, h, ac, ad, i, ae, v, bs, af, j, ag, ah, k, w, ai int32
	var bt, x, aj, ak, y, z, A, al, am, an, B, C, ao, ap, D, E int32
	var aq, ar, F, as, at, au, av, G, H, bu, bv, aw, ax, ay, bw, az int32
	var I, l, bx, aA, by, bz, bA, aB, bB, bC, bD, J, g, aC, aD, aE int32
	var K, aF, aG, aH, n, L, bE, N, aI, aJ, aK, aL, o, aM, p, aN int32
	var aO, aP, aQ, aR, aS, bF, O, P, bG, bH, bI, bJ, bK, bL, bM, Q int32
	var bN, bO, bP int32
	var R, aT, aU, aV, aW, bQ, S, bR, aX, bS, bT, aY, aZ, bU, a0, a1 int64
	var a2, bV, bW, a3, a4, T, bX, bY, a5, a6, a7, a8, a9, ba, bZ int64
	_ = by
	d = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	e = l0
	f = l1
	U = d
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	V = d
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	u = d
	c = U
	ab = d
	h = d
	ac = d
	ad = d
	i = d
	ae = d
	v = d
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	G = e
	H = h
l:
	bu = m.G1
	if bu|G == 0 {
		goto m
	}
	aw = G
n:
	ax = aw
	ay = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto p
	}
	I = ax
	l = ay
q:
	bx = m.G1
	aA = 0
	if base.B2i32(bx == aA)|base.B2i32(V == aA) != 0 {
		goto r
	}
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	bC = m.G1
	if bC == 0 {
		goto a
	}
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
a:
	bG = m.G1
	if bG == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e = bg
	f = bh
	U = bi
	goto f
z:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = I
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	m.StepsLeft = b
	return
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	V = bp
	goto h
i:
	br = m.G0
	W = br - 32
	m.G0 = W
	X = 2
	Y = f << (uint(X) % 32)
	Z = d
	r = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = Z + 1
	t = r + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	if aa == 0 {
		Z = s
		r = t
		goto A
	}
	u = s
	c = W
	ab = t
	h = aa
	ac = base.B2i32(l3 != s)
	ad = Y - 4
	i = t
	ae = l3 << (uint(X) % 32)
	v = Y
	goto j
k:
	if ac != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
		as = 4
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2 + i - as
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = e + i - as
		at = 1
		au = l3 - u + at
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
		av = f - u + at
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
		G = base.B2i32(10000 < uint32(av))
		H = au
		goto l
	}
	af = ab + (v - ae + e) - 8
	j = f - l3
	ag = e + i
	ah = 4
	k = ag - ah
	w = *(*int32)(unsafe.Add(a, uint32(f<<2+e-ah)))
	ai = h - 1
	if h&ai == 0 {
		goto B
	}
	if f == l3 {
		goto C
	}
	aY = base.I64_extend_i32_u(h)
	ap = j
	D = e + ad
	E = af
	aZ = base.I64_extend_i32_u(w)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	a0 = bU | aZ<<32
	a1 = base.I64_div_u_s(a0, aY)
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(a1)
	a2 = a0 - aY*a1
	aq = 4
	ar = ap - 1
	if ar != 0 {
		ap = ar
		D = D - aq
		E = E - aq
		aZ = a2
		goto D
	}
	F = base.I32_wrap_i64(a2)
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	goto a
B:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	x = bt & ai
	if f == l3 {
		F = x
		goto b
	}
	aj = l3<<2 + e
	R = base.I64_extend_i32_u(base.I32_clz(h) ^ 31)
	aT = base.I64_extend_i32_u(w)
	ak = 0
	if f != l3+1 {
		goto E
	}
	C = ak
	aX = aT
F:
	ao = 2
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(i+(e+v-(l3+C)<<(uint(ao)%32))-8))))
	bT = int64(uint64(bS|aX<<32) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(aj+(j+(C^-1))<<(uint(ao)%32)))) = uint32(bT)
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	goto a
E:
	y = ak
	z = af
	A = f<<2 + e - 4
	aU = aT
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 32
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bQ = int64(uint64(aU<<(uint(aV)%64)|aW) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(bQ)
	al = 2
	am = (j + (y ^ 1073741822)) << (uint(al) % 32)
	S = int64(*(*uint32)(unsafe.Add(a, uint32(am+ag-4))))
	bR = int64(uint64(aW<<(uint(aV)%64)|S) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(aj+am))) = uint32(bR)
	an = 8
	B = y + al
	if j&-2 != B {
		y = B
		z = z - an
		A = A - an
		aU = S
		goto G
	}
	if j&1 == 0 {
		F = x
		goto b
	}
	C = B
	aX = S
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto a
m:
	bv = base.B2i32(uint32(H) < 10001)
	if uint32(H) < 10001 {
		goto v
	}
	aw = bv
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	az = c + 12
	I = az
	l = az
	goto q
r:
	m.StepsLeft = b - 1
	by = Fn10232(m, 2094, I, 2095, l, 6)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto z
	}
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = base.B2i32(aB == 6)
	if aB == 6 {
		ax = bB
		ay = l
		goto o
	}
	goto u
w:
	J = *(*int32)(unsafe.Add(a, uint32(c+20)))
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = 2
	aD = g << (uint(aC) % 32)
	aE = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = 1
	if uint32(g) <= uint32(aG) {
		goto H
	}
	aH = g
I:
	n = aF
	L = K + (aF<<(uint(aC)%32) - aD) - aE
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bE != 0 {
		goto K
	}
	N = K + n<<2
	aI = N - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(J+aD-aE)))
	if aJ == aK {
		o = -1
		goto c
	}
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(N-8))))
	bW = base.I64_div_u_s(bV|base.I64_extend_i32_u(aJ)<<32, base.I64_extend_i32_u(aK))
	aL = base.I32_wrap_i64(bW)
	if aL != 0 {
		o = aL
		goto c
	}
	O = 0
d:
	P = n - 1
	*(*int32)(unsafe.Add(a, uint32(K+P<<2))) = O
	if uint32(g) < uint32(P) {
		n = P
		L = L - 4
		goto J
	}
L:
	goto a
H:
	aH = aG
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = n
	goto L
c:
	aM = N + (g^-1)<<2
	a3 = 0
	p = 0
	a4 = a3
	aN = aH
	T = a3
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = p + L
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(p+J))))
	a5 = bY*base.I64_extend_i32_u(o) + a4
	a6 = a5 & 4294967295
	a7 = bX + (T - a6)
	if T != a6 {
		goto N
	}
O:
	a8 = 32
	a9 = int64(uint64(a5) >> (uint(a8) % 64))
	ba = a7 >> (uint(a8) % 64)
	aP = aN - 1
	if aP != 0 {
		p = p + 4
		a4 = a9
		aN = aP
		T = ba
		goto M
	}
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	if ba-a9 == 0-bZ {
		O = o
		goto d
	}
	aQ = o
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ - 1
	aS = 0
	m.StepsLeft = b - 1
	bF = Fn4240(m, aM, g, aM, g, J, g, aS)
	a = m.M
	b = m.StepsLeft
	if bF == aS {
		aQ = aR
		goto P
	}
	O = aR
	goto d
N:
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(a7)
	goto O
x:
	m.G0 = c + 32
	goto y
}
func Fn4622(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bh, bi, bj, bk, bl, p, bm, bn, bo, bp, f, q, af, ag, bq int32
	var br, bs, bt, bu, bv, bw, j, bx, by, ah, bz, P, c, bA, bB, bC int32
	var r, bD, ai, k, bE, bF, bG, bH, bI, s, bJ, bK, bL, bM, t, aj int32
	var ak, al, bN, bO, bP, bQ, bR, bS, bT, am, bU, bV, Q, an, ao, ap int32
	var aq, ar, bW, u, bX, as, v, at, w, bY, au, bZ, av, aw, ax, ay int32
	var az, b0, R, S, b1, aA, T, b2, b3, b4, b5, b6, b7, b8, b9, x int32
	var ca, cb, cc, cd, ce, cf, aB, aC, aD, g, cg, aE, ch, ci, U, cj int32
	var aF, ck, aG, aH, V, d, cl, y, cm, cn, co, l, cp, aI, cq, cr int32
	var aJ, cs, z, ct, aK, aL, cu, cv, A, cw, B, cx, n, cy, cz, cA int32
	var cB, cC, C, cD, cE, cF, cG, D, aM, aN, aO, cH, cI, cJ, cK, cL int32
	var cM, cN, aP, cO, cP, W, aQ, aR, aS, aT, aU, cQ, E, cR, aV, F int32
	var aW, G, cS, aX, cT, aY, aZ, a0, a1, a2, cU, X, Y, cV, a3, Z int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, H, c4, c5, c6, c7, a4, c8, c9 int32
	var aa, ab, da, a5, h, db, e, dc, dd, a6, de, df, dg, i, dh, a7 int32
	var di, dj, ac, dk, a8, dl, ad, dm, dn, ae, do, dp, dq, a9, I, dr int32
	var J, K, L, N, ds, dt, du, dv, dw, dx, O, dy, dz, dA int32
	var ba, bb, bc, bd, be, bf, bg int64
	o = 0
	bh = m.G1
	if bh == 2 {
		goto n
	}
	f = l0
	q = o
	af = o
	ag = o
o:
	bq = m.G1
	if bq == 2 {
		goto p
	}
	j = o
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	P = af
	c = ag
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	r = P
u:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(j == ai) != 0 {
		goto v
	}
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	aG = q
	aH = r
y:
	V = aG
	d = aH
c:
	cl = m.G1
	if cl != 0 {
		goto z
	}
	y = base.B2i32(d == 0)
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	l = y
C:
	cp = m.G1
	if l != 0 {
		goto D
	}
	aI = 1
E:
	if aI != 0 {
		goto F
	}
	aL = l
G:
	cu = m.G1
	if cu == 0 {
		goto H
	}
	A = aL
I:
	cw = m.G1
	if cw == 0 {
		goto J
	}
	B = A
K:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 2) != 0 {
		goto L
	}
M:
	a4 = B
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	ad = a4
P:
	dm = m.G1
	if dm == 0 {
		goto Q
	}
	ae = f
R:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
	a9 = ad
T:
	I = a9
b:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = bm
	q = bp
	af = bn
	ag = bo
	goto o
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = N
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	m.StepsLeft = b
	return 0
p:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	j = bw
	goto q
r:
	by = m.G0
	ah = by - 80
	m.G0 = ah
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	P = base.B2i32(bz == 0)
	c = ah
	goto s
t:
	if P != 0 {
		r = c + 16
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f+68)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB&16777215<<4)+uint32(_consts[35])))
	V = q
	d = bC
	goto c
v:
	k = 0
	bE = m.G1
	if bE == 2 {
		goto V
	}
	t = r
	aj = k
	ak = k
	al = k
W:
	bN = m.G1
	if bN == 2 {
		goto X
	}
	am = k
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	as = k
	v = aj
	at = ak
	w = al
aa:
	bY = m.G1
	if bY == 0 {
		goto ab
	}
	S = at
ac:
	b1 = m.G1
	aA = 0
	if base.B2i32(b1 == aA)|base.B2i32(am == aA) != 0 {
		goto ad
	}
d:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
e:
	cd = m.G1
	if cd == 1 {
		J = f
		K = q
		L = r
		N = 0
		goto a
	}
	goto w
V:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bJ
	aj = bM
	ak = bK
	al = bL
	goto W
af:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	goto e
X:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	am = bT
	goto Y
Z:
	bV = m.G0
	Q = bV - 16
	m.G0 = Q
	an = *(*int32)(unsafe.Add(a, _consts[36]))
	ao = *(*int32)(unsafe.Add(a, _consts[34]))
	if ao != 0 {
		u = ao
		goto f
	}
	m.StepsLeft = b - 1
	ap = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if ar == aq {
		u = aq
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	u = bW
f:
	bX = *(*int32)(unsafe.Add(a, uint32(an+44)))
	as = base.B2i32(u != bX)
	v = Q
	at = u
	w = an
	goto aa
ab:
	if as == 0 {
		goto ag
	}
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	if aw != 0 {
		R = aw
		goto g
	}
	m.StepsLeft = b - 1
	ax = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ax
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if az == ay {
		R = ay
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	R = b0
g:
	S = R
	goto ac
ag:
	au = w + 48
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	goto d
ad:
	T = 0
	m.StepsLeft = b - 1
	Fn11518(m, S, w, T, T, t)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto af
	}
	goto d
ae:
	m.G0 = v + 16
	goto e
x:
	cf = *(*int32)(unsafe.Add(a, uint32(f+68)))
	aB = *(*int32)(unsafe.Add(a, uint32(cf&16777215<<4)+uint32(_consts[35])))
	aC = *(*int32)(unsafe.Add(a, _consts[34]))
	if aC != 0 {
		V = aC
		d = aB
		goto c
	}
	aD = c + 16
	g = *(*int32)(unsafe.Add(a, _consts[36]))
	cg = *(*int32)(unsafe.Add(a, uint32(g+184)))
	aE = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if cg != aE {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g+188)))
	ci = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if ch != ci {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10133(m, g, aE)
	a = m.M
	b = m.StepsLeft
h:
	U = g + 48
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	aF = cj - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if ck == 0 {
		goto ah
	}
ai:
	aG = aD
	aH = aB
	goto y
ah:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto ai
z:
	y = V
	goto A
B:
	if y != 0 {
		ad = y
		goto P
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d+68)))
	co = *(*int32)(unsafe.Add(a, uint32(cn&16777215<<4)+uint32(_consts[37])))
	l = co
	goto C
D:
	aI = cp
	goto E
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(j == 1) != 0 {
		goto aj
	}
	z = l
ak:
	ct = m.G1
	aK = 0
	if base.B2i32(ct == aK)&base.B2i32(z < aK) != 0 {
		I = z
		goto b
	}
	aL = z
	goto G
aj:
	m.StepsLeft = b - 1
	cr = Fn4622(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cs = m.G1
	if cs == aJ {
		J = f
		K = l
		L = d
		N = aJ
		goto a
	}
	z = cr
	goto ak
H:
	cv = *(*int32)(unsafe.Add(a, _consts[34]))
	A = cv
	goto I
J:
	if A != 0 {
		a4 = A
		goto N
	}
	B = c + 12
	goto K
L:
	n = 0
	cy = m.G1
	if cy == 2 {
		goto al
	}
	D = B
	aM = n
	aN = n
	aO = n
am:
	cH = m.G1
	if cH == 2 {
		goto an
	}
	aP = n
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	aV = n
	F = aM
	aW = aN
	G = aO
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	Y = aW
as:
	cV = m.G1
	a3 = 0
	if base.B2i32(cV == a3)|base.B2i32(aP == a3) != 0 {
		goto at
	}
i:
	cX = m.G1
	if cX == 0 {
		goto au
	}
j:
	c7 = m.G1
	if c7 == 1 {
		J = f
		K = B
		L = d
		N = 2
		goto a
	}
	goto M
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = cD
	aM = cG
	aN = cE
	aO = cF
	goto am
av:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = Z
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	goto j
an:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aP = cN
	goto ao
ap:
	cP = m.G0
	W = cP - 16
	m.G0 = W
	aQ = *(*int32)(unsafe.Add(a, _consts[36]))
	aR = *(*int32)(unsafe.Add(a, _consts[34]))
	if aR != 0 {
		E = aR
		goto k
	}
	m.StepsLeft = b - 1
	aS = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aS
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	if aU == aT {
		E = aT
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	E = cQ
k:
	cR = *(*int32)(unsafe.Add(a, uint32(aQ+44)))
	aV = base.B2i32(E != cR)
	F = W
	aW = E
	G = aQ
	goto aq
ar:
	if aV == 0 {
		goto aw
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[34]))
	if aZ != 0 {
		X = aZ
		goto l
	}
	m.StepsLeft = b - 1
	a0 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	if a2 == a1 {
		X = a1
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	X = cU
l:
	Y = X
	goto as
aw:
	aX = G + 48
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cT + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	goto i
at:
	Z = 0
	m.StepsLeft = b - 1
	Fn11518(m, Y, G, Z, Z, D)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto av
	}
	goto i
au:
	m.G0 = F + 16
	goto j
O:
	c9 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	aa = c9 & 16777215
	ab = aa << 4
	da = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[37])))
	if da == 0 {
		goto ax
	}
ay:
	dg = *(*int32)(unsafe.Add(a, _consts[34]))
	if dg != 0 {
		I = aa
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[36]))
	dh = *(*int32)(unsafe.Add(a, uint32(i+184)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if dh != a7 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(i+188)))
	dj = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if di != dj {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10133(m, i, a7)
	a = m.M
	b = m.StepsLeft
m:
	ac = i + 48
	dk = *(*int32)(unsafe.Add(a, uint32(ac)))
	a8 = dk - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a8
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a8
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dl == 0 {
		goto az
	}
aA:
	I = aa
	goto b
ax:
	a5 = 8
	h = d + a5
	db = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ba = *(*int64)(unsafe.Add(a, uint32(h)))
	bb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(h)+16))
	bd = *(*int64)(unsafe.Add(a, uint32(h)+24))
	be = *(*int64)(unsafe.Add(a, uint32(h)+32))
	bf = *(*int64)(unsafe.Add(a, uint32(h)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(h)+48))
	e = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(e+56))) = bg
	*(*int64)(unsafe.Add(a, uint32(e+48))) = bf
	*(*int64)(unsafe.Add(a, uint32(e+40))) = be
	*(*int64)(unsafe.Add(a, uint32(e+32))) = bd
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bc
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bb
	a6 = e + a5
	*(*int64)(unsafe.Add(a, uint32(a6))) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = be
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = db
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = de
	df = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[37]))) = df
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(i+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, i+40)
	a = m.M
	b = m.StepsLeft
	goto aA
Q:
	dn = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = dn
	goto R
S:
	m.StepsLeft = b - 1
	dp = Fn4626(m, ae)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		J = ae
		K = ad
		L = d
		N = 3
		goto a
	}
	a9 = dp
	goto T
U:
	m.G0 = c + 80
	m.StepsLeft = b
	return I
}
func Fn4828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, bM, bN, bO, bP, bQ, v, bR, bS, bT, bU, bV, t, w, aT, aU int32
	var x, bW, bX, bY, bZ, b0, b1, b2, g, b3, b4, aq, b5, b6, aV, aW int32
	var y, h, I, b7, b8, aX, b9, ca, aY, i, cb, J, cc, K, cd, ar int32
	var aZ, ce, cf, cg, ch, ci, z, cj, ck, cl, cm, cn, L, as, at, au int32
	var av, co, cp, cq, cr, cs, ct, cu, cv, a0, a1, cw, cx, a2, cy, cz int32
	var cA, cB, cC, cD, cE, A, cF, cG, cH, a3, a4, cI, c, cJ, j, cK int32
	var B, N, a5, cL, cM, aw, cN, cO, cP, cQ, cR, ax, cS, cT, cU, C int32
	var a6, a7, cV, cW, cX, cY, cZ, c0, c1, a8, c2, a9, c3, O, P, c4 int32
	var ba, ay, c5, c6, r, c7, az, bb, c8, bc, bd, c9, da, db, dc, dd int32
	var de, aA, df, dg, dh, be, di, bf, k, dj, aB, dk, dl, bg, bh, bi int32
	var Q, dm, aC, dn, do, dp, dq, dr, R, ds, dt, du, dv, u, s, bj int32
	var bk, dw, dx, dy, dz, dA, dB, dC, D, dD, dE, bl, e, S, dF, bm int32
	var dG, bn, dH, dI, aD, dJ, f, dK, E, dL, dM, dN, dO, bo, dP, aE int32
	var dQ, F, dR, T, U, dS, bp, dT, dU, dV, dW, V, dX, bq, dY, dZ int32
	var br, aF, d0, W, X, Y, Z, d1, d2, d3, d4, d5, d6, aa, d7, d8 int32
	var d9, bs, ea, aG, eb, ab, G, ec, ac, ed, ee, ef, eg, eh, ei, ad int32
	var ej, ek, el, em, ae, aH, aI, aJ, en, eo, ep, eq, er, es, et, eu int32
	var bt, bu, ev, ew, bv, ex, ey, ez, eA, eB, eC, eD, af, eE, eF, eG int32
	var bw, eH, bx, d, aK, eI, aL, eJ, eK, ag, eL, by, ah, eM, eN, eO int32
	var eP, eQ, eR, ai, eS, eT, eU, eV, aj, aM, aN, aO, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, bz, bA, e4, e5, bB, e6, e7, e8, e9, fa, fb, fc int32
	var ak, fd, fe, ff, bC, fg, al, fh, fi, am, fj, fk, fl, bD, fm, fn int32
	var bE, an, aP, fo, fp, bF, bG, bH, aQ, ao, aR, fq, bI, bJ, bK, bL int32
	var fr, fs, aS, ft, fu, fv, l, n, o, p, q, fw, fx, fy, fz, fA int32
	var fB, H, fC, fD, fE int32
	ap = 0
	bM = m.G1
	if bM == 2 {
		goto m
	}
	t = l0
	w = l1
	aT = l2
	aU = ap
	x = ap
n:
	bW = m.G1
	if bW == 2 {
		goto o
	}
	g = ap
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	y = w
	h = aT
	I = aU
r:
	b7 = m.G1
	if b7|I == 0 {
		i = y >> 1
		goto s
	}
	b8 = m.G1
	aX = 0
	if base.B2i32(b8 == aX)|base.B2i32(g == aX) != 0 {
		goto t
	}
	aY = I
u:
	i = aY
s:
	cb = m.G1
	if cb != 0 {
		goto v
	}
	J = base.B2i32(i <= 0)
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	K = J
y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	c = t
A:
	cJ = m.G1
	if cJ != 0 {
		goto B
	}
	j = base.B2i32(c == 2)
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	B = K
	N = i
E:
	a5 = 1
	cL = m.G1
	if cL|N == 0 {
		k = B<<(uint(a5)%32) | a5
		goto F
	}
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	bf = B
H:
	k = bf
F:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	aB = N
J:
	dk = m.G1
	if dk|aB == 0 {
		goto K
	}
	Q = aB
L:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	aG = k
N:
	eb = m.G1
	if eb == 0 {
		d = aG
		aK = Q
		goto O
	}
	ab = aG
	G = Q
c:
	ec = m.G1
	if ec != 0 {
		goto P
	}
	ac = h + 12
Q:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	bx = ac
S:
	d = bx
	aK = G
O:
	eI = m.G1
	if eI != 0 {
		goto T
	}
	aL = base.B2i32(d&1 == 0)
U:
	eJ = m.G1
	if eJ == 0 {
		goto V
	}
	ah = aL
W:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	al = ah
Y:
	fh = m.G1
	if fh == 0 {
		goto Z
	}
	am = aK
aa:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	bD = al
ac:
	fm = m.G1
	if fm == 0 {
		goto ad
	}
	bE = am
ae:
	an = bD
	aP = bE
af:
	fo = m.G1
	if fo == 0 {
		goto ag
	}
	bG = an
	bH = d
ah:
	aQ = bG
	ao = bH
	aR = aP
e:
	fq = m.G1
	if fq == 0 {
		goto ai
	}
	bI = aQ
	bJ = ao
	bK = aR
	bL = j
aj:
	fr = m.G1
	if fr == 0 {
		goto ak
	}
	aS = bI
al:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	fv = m.G1
	if fv == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t = bR
	w = bV
	aT = bS
	aU = bT
	x = bU
	goto n
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = q
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = p
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 20
	m.StepsLeft = b
	return 0
o:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	g = b2
	goto p
q:
	b4 = m.G0
	aq = b4 - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if b5&32 != 0 {
		goto ap
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	aV = b6
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	y = aW
	h = aq
	I = base.B2i32(aW&1 == 0)
	goto r
ap:
	aV = w + 12
	goto aq
t:
	m.StepsLeft = b - 1
	b9 = Fn7484(m, y)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		l = t
		n = y
		o = I
		p = x
		q = 0
		goto a
	}
	aY = b9
	goto u
v:
	J = y
	goto w
x:
	if J != 0 {
		bI = t
		bJ = J
		bK = i
		bL = x
		goto aj
	}
	K = 2
	goto y
z:
	ar = 0
	aZ = 2
	ce = m.G1
	if ce == aZ {
		goto ar
	}
	L = t
	as = 3121
	at = ar
	au = ar
	av = aZ
as:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto at
	}
	a0 = ar
au:
	if base.B2i32(co == 0)|base.B2i32(a0 == 0) != 0 {
		goto av
	}
	a2 = L
aw:
	cy = m.G1
	if cy == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	cI = m.G1
	if cI == a4 {
		l = t
		n = K
		o = i
		p = x
		q = a4
		goto a
	}
	c = a3
	goto A
ar:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+16))
	L = cj
	as = ck
	at = cl
	au = cm
	av = cn
	goto as
ay:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a1
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = av
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	a3 = 0
	goto f
at:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a0 = cv
	goto au
av:
	a1 = 0
	m.StepsLeft = b - 1
	cw = Fn10930(m, L, as, at, au, av, a1)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ay
	}
	a2 = cw
	goto aw
ax:
	a3 = a2
	goto f
B:
	j = x
	goto C
D:
	if j != 0 {
		aQ = c
		ao = K
		aR = i
		goto e
	}
	B = 1 - i
	N = base.B2i32(1073741825 < uint32(i))
	goto E
G:
	aw = 0
	cN = m.G1
	if cN == 2 {
		goto az
	}
	C = B
	a6 = aw
	a7 = aw
aA:
	cV = m.G1
	if cV == 2 {
		goto aB
	}
	a8 = aw
aC:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
	O = a6
	P = a7
aE:
	c4 = m.G1
	ba = 0
	if base.B2i32(c4 == ba)|base.B2i32(a8 == ba) != 0 {
		goto aF
	}
	r = O
aG:
	c7 = m.G1
	if c7 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	di = m.G1
	if di == 1 {
		l = c
		n = B
		o = N
		p = j
		q = 2
		goto a
	}
	bf = be
	goto H
az:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	C = cS
	a6 = cT
	a7 = cU
	goto aA
aI:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = P
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	be = 0
	goto g
aB:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a8 = c1
	goto aC
aD:
	a9 = C >> 31
	c3 = *(*int32)(unsafe.Add(a, _consts[38]))
	O = c3
	P = a9 ^ C - a9
	goto aE
aF:
	ay = 1
	m.StepsLeft = b - 1
	c5 = Fn4236(m, O, ay, ay)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == ay {
		goto aI
	}
	r = c5
	goto aG
aH:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az&16384 != 0 {
		goto aJ
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = P
	bc = az
	bd = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bd
	if C < 0 {
		goto aL
	}
aM:
	be = r
	goto g
aJ:
	bb = az&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	bc = bb
	bd = P
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(r))) = bc & -8193
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	aB = c & 1
	goto J
K:
	dl = base.B2i32(c == 0)
	if c == 0 {
		ab = k
		G = dl
		goto c
	}
	bg = c & 2
	if bg != 0 {
		ab = k
		G = bg
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = base.B2i32(bh&31 != 10)
	if bh&31 != 10 {
		ab = k
		G = bi
		goto c
	}
	Q = bi
	goto L
M:
	aC = 0
	dn = m.G1
	if dn == 2 {
		goto aN
	}
	u = c
	s = k
	bj = aC
	bk = aC
aO:
	dw = m.G1
	if dw == 2 {
		goto aP
	}
	D = aC
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	e = bj
	S = bk
aS:
	dF = m.G1
	if S != 0 {
		goto aT
	}
	bm = 1
aU:
	if bm != 0 {
		goto aV
	}
	f = u
aW:
	dK = m.G1
	if dK != 0 {
		goto aX
	}
	E = base.B2i32(f == 0)
aY:
	dL = m.G1
	if dL == 0 {
		goto aZ
	}
a0:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(D == 1) != 0 {
		goto a1
	}
	aE = f
a2:
	dQ = m.G1
	if dQ == 0 {
		aF = aE
		goto h
	}
	F = aE
d:
	dR = m.G1
	if dR == 0 {
		goto a3
	}
	T = F
	U = s
a4:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(D == 2) != 0 {
		goto a5
	}
a6:
	dU = m.G1
	if dU == 0 {
		goto a7
	}
	V = T
a8:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(D == 3) != 0 {
		goto a9
	}
	br = V
ba:
	aF = br
h:
	d0 = m.G1
	if d0 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		l = c
		n = k
		o = Q
		p = j
		q = 3
		goto a
	}
	aG = bs
	goto N
aN:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	du = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = ds
	s = dv
	bj = dt
	bk = du
	goto aO
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = Z
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bs = 0
	goto i
aP:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	D = dC
	goto aQ
aR:
	dE = m.G0
	bl = dE - 16
	m.G0 = bl
	e = bl
	S = base.B2i32(u&1 == 0)
	goto aS
aT:
	bm = dF
	goto aU
aV:
	dG = m.G1
	bn = 0
	if base.B2i32(dG == bn)|base.B2i32(D == bn) != 0 {
		goto bc
	}
	aD = u
bd:
	dJ = m.G1
	if dJ == 0 {
		aF = aD
		goto h
	}
	f = aD
	goto aW
bc:
	m.StepsLeft = b - 1
	dH = Fn7502(m, u, s)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		W = u
		X = s
		Y = S
		Z = 0
		goto b
	}
	aD = dH
	goto bd
aX:
	E = S
	goto aY
aZ:
	if E != 0 {
		F = f
		goto d
	}
	if f&2 != 0 {
		F = f
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if dM&31 != 10 {
		F = f
		goto d
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	dO = Fn4310(m, f, s)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dP = m.G1
	if dP == bo {
		W = f
		X = s
		Y = E
		Z = bo
		goto b
	}
	aE = dO
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	T = e + 12
	U = e + 8
	goto a4
a5:
	bp = 1
	m.StepsLeft = b - 1
	Fn7463(m, T, U, bp)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bp {
		W = T
		X = U
		Y = E
		Z = 2
		goto b
	}
	goto a6
a7:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = dW
	goto a8
a9:
	bq = 1
	m.StepsLeft = b - 1
	dY = Fn10915(m, V, 43, bq, e)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == bq {
		W = V
		X = U
		Y = E
		Z = 3
		goto b
	}
	br = dY
	goto ba
bb:
	m.G0 = e + 16
	bs = aF
	goto i
P:
	ac = ab
	goto Q
R:
	ee = m.G1
	if ee == 2 {
		goto be
	}
	ae = c
	aH = 43
	aI = 1
	aJ = ac
bf:
	en = m.G1
	eo = m.G1
	if eo == 2 {
		goto bg
	}
	bt = 0
bh:
	if base.B2i32(en == 0)|base.B2i32(bt == 0) != 0 {
		goto bi
	}
	bv = ae
bj:
	ex = m.G1
	if ex == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eH = m.G1
	if eH == 1 {
		l = c
		n = ac
		o = G
		p = j
		q = 4
		goto a
	}
	bx = bw
	goto S
be:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ej
	aH = ek
	aI = el
	aJ = em
	goto bf
bl:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aJ
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	bw = 0
	goto j
bg:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bt = eu
	goto bh
bi:
	bu = 1
	m.StepsLeft = b - 1
	ev = Fn10948(m, ae, aH, aI, aJ, bu)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bu {
		goto bl
	}
	bv = ev
	goto bj
bk:
	bw = bv
	goto j
T:
	aL = c
	goto U
V:
	if aL != 0 {
		goto k
	}
	eK = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if eK&1 != 0 {
		goto k
	}
	ag = 1
	eL = base.B2i32(ag < d)
	if ag < d {
		aQ = eL
		ao = d
		aR = ag
		goto e
	}
	if d != 1 {
		goto bm
	}
	by = 0
bn:
	an = by
	aP = ag
	goto af
k:
	ah = h + 8
	goto W
bm:
	by = -1
	goto bn
X:
	eN = m.G1
	if eN == 2 {
		goto bo
	}
	aj = d
	aM = 135
	aN = 1
	aO = ah
bp:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bq
	}
	bz = 0
br:
	if base.B2i32(eW == 0)|base.B2i32(bz == 0) != 0 {
		goto bs
	}
	bB = aj
bt:
	e6 = m.G1
	if e6 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fg = m.G1
	if fg == 1 {
		l = ah
		n = d
		o = aK
		p = j
		q = 5
		goto a
	}
	al = bC
	goto Y
bo:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(ai)))
	eT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = eS
	aM = eT
	aN = eU
	aO = eV
	goto bp
bv:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aO
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	bC = 0
	goto l
bq:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bz = e3
	goto br
bs:
	bA = 1
	m.StepsLeft = b - 1
	e4 = Fn10948(m, aj, aM, aN, aO, bA)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == bA {
		goto bv
	}
	bB = e4
	goto bt
bu:
	bC = bB
	goto l
Z:
	fi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = fi
	goto aa
ab:
	m.StepsLeft = b - 1
	fk = Fn4251(m, al, d, am)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		l = al
		n = d
		o = am
		p = j
		q = 6
		goto a
	}
	bD = fk
	goto ac
ad:
	fn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bE = fn
	goto ae
ag:
	fp = base.B2i32(an == -1)
	if an == -1 {
		goto bw
	}
	bF = d
bx:
	bG = fp
	bH = bF
	goto ah
bw:
	bF = aP
	goto bx
ai:
	m.G0 = h + 16
	m.StepsLeft = b
	return ao
ak:
	fs = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = fs
	goto al
am:
	m.StepsLeft = b - 1
	Fn5099(m, aS, 25254993, 0)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		l = aS
		n = bJ
		o = bK
		p = bL
		q = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bp, bq, br, bs, bt, h, bu, bv, bw, bx, by, bz, bA, aG, e int32
	var w, x, aH, aI, aa, bB, bC, bD, bE, bF, bG, bH, i, bI, bJ, aJ int32
	var aK, ab, bK, ac, aL, ad, aM, bL, z, bM, ae, bN, bO, aN, bP, aO int32
	var bQ, aP, o, A, f, bR, bS, bT, aQ, af, bU, bV, bW, bX, bY, B int32
	var bZ, b0, b1, b2, j, C, aR, ag, b3, b4, b5, b6, b7, b8, b9, ah int32
	var ca, cb, D, cc, aS, cd, ce, g, cf, ai, cg, ch, aT, ci, cj, aU int32
	var ck, aV, aW, aX, cl, cm, cn, co, cp, cq, E, cr, cs, ct, aj, cu int32
	var aY, d, cv, aZ, a0, F, k, l, cw, G, cx, ak, cy, cz, al, cA int32
	var am, c, cB, cC, H, I, cD, a1, cE, cF, cG, cH, cI, J, cJ, cK int32
	var cL, cM, K, an, ao, ap, cN, cO, cP, cQ, cR, cS, cT, cU, a2, a3 int32
	var cV, cW, a4, cX, cY, cZ, c0, c1, c2, c3, L, c4, c5, c6, a5, c7 int32
	var aq, c8, a6, ar, c9, as, a7, at, a8, da, N, db, au, dc, dd, a9 int32
	var de, ba, df, av, dg, y, O, dh, di, P, Q, dj, dk, dl, dm, dn int32
	var do, R, dp, dq, dr, ds, S, aw, ax, ay, dt, du, dv, dw, dx, dy int32
	var dz, dA, bb, bc, dB, dC, bd, dD, dE, dF, dG, dH, dI, dJ, T, dK int32
	var dL, dM, be, dN, bf, dO, bg, az, dP, aA, bh, aB, bi, dQ, U, dR int32
	var aC, dS, dT, bj, dU, bk, dV, aD, V, W, X, dW, bl, dX, dY, aE int32
	var dZ, Y, bm, bn, d0, d1, aF, d2, d3, d4, bo, d5, d6, p, q, r int32
	var s, t, u, v, d7, d8, d9, ea, eb, ec, n, ed, ee, ef int32
	_ = d3
	Z = 0
	bp = m.G1
	if bp == 2 {
		goto l
	}
	aG = l0
	e = l1
	w = l2
	x = l3
	aH = l4
	aI = Z
	aa = Z
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	i = Z
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	o = aG
	A = aH
	f = aI
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
s:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(i == aQ) != 0 {
		goto t
	}
	aY = A
u:
	d = aY
d:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	F = w
	k = x
	l = aa
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	G = o
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	al = e
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
	am = G
	c = al
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	H = am
	I = F
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	aq = I
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	y = H
	O = aq
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	P = y
	Q = O
K:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	bf = P
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	V = bf
	W = c
	X = Q
O:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	aE = X
Q:
	dZ = m.G1
	if dZ == 0 {
		goto R
	}
	Y = V
	bm = W
	bn = aE
S:
	d0 = m.G1
	if d0 == 0 {
		goto T
	}
	aF = bm
U:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	bo = Y
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
e:
	d6 = m.G1
	if d6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	by = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = bu
	e = bA
	w = bv
	x = bw
	aH = bx
	aI = by
	aa = bz
	goto m
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = v
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto o
p:
	bJ = m.G0
	aJ = bJ - 32
	m.G0 = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK&2048 != 0 {
		goto aa
	}
	ab = 0
	bK = m.G0
	ac = bK - 16
	m.G0 = ac
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	if aL == ab {
		goto ab
	}
	z = aL
ac:
	if z != 0 {
		goto ad
	}
ae:
	ae = z
f:
	m.StepsLeft = b - 1
	bN = Fn5645(m, ae)
	a = m.M
	b = m.StepsLeft
	aN = bN
af:
	m.StepsLeft = b - 1
	Fn5770(m, aN, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + 16
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = bP
ag:
	if aO&8192 != 0 {
		goto ah
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aP = bQ
ai:
	o = aP
	A = 2
	f = aJ
	goto q
aa:
	aO = aK
	goto ag
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aN = bO
	goto af
ab:
	m.StepsLeft = b - 1
	ad = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ad
	if ad == 0 {
		ae = ab
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if aM == 0 {
		ae = ab
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	z = bL
	goto ac
ad:
	bM = *(*int32)(unsafe.Add(a, _consts[40]))
	if bM == 0 {
		goto aj
	}
	goto ae
ah:
	aP = e + 12
	goto ai
r:
	switch w {
	case 0:
		d = A
		goto d
	case 1:
		goto ak
	default:
	}
	goto s
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	d = bS
	goto d
t:
	af = 0
	bU = m.G1
	if bU == 2 {
		goto al
	}
	j = w
	C = x
	aR = af
	ag = af
am:
	b3 = m.G1
	if b3 == 2 {
		goto an
	}
	ah = af
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	D = aR
aq:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(ah == aS) != 0 {
		goto ar
	}
	g = D
as:
	cf = m.G1
	if cf != 0 {
		goto at
	}
	ai = base.B2i32(j <= 0)
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
aw:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cj = m.G1
	if cj == 0 {
		goto az
	}
b:
	ck = m.G1
	if ck == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = m.G1
	if cu == 1 {
		p = o
		q = e
		r = w
		s = x
		t = A
		u = aa
		v = 0
		goto a
	}
	aY = aj
	goto u
al:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = bZ
	C = b2
	aR = b0
	ag = b1
	goto am
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aj = 0
	goto c
an:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ah = b9
	goto ao
ap:
	cb = *(*int32)(unsafe.Add(a, _consts[41]))
	D = cb
	goto aq
ar:
	m.StepsLeft = b - 1
	cd = Fn4026(m, D, j)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aV = D
		aW = ag
		aX = 0
		goto g
	}
	g = cd
	goto as
at:
	ai = ag
	goto au
av:
	if ai != 0 {
		goto b
	}
	if C == 0 {
		goto b
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4030(m, g, 0, j, C, g)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ci = m.G1
	if ci == aT {
		aV = g
		aW = ai
		aX = aT
		goto g
	}
	goto ay
az:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU&-4161537 | j<<15
	aj = g
	goto c
aA:
	aj = g
	goto c
v:
	aZ = o + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = aZ
	k = a0
	l = base.B2i32(a0 != 10)
	goto w
x:
	if l != 0 {
		am = o
		c = e
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	G = o + 8
	goto y
z:
	ak = 1
	m.StepsLeft = b - 1
	cy = Fn4028(m, ak, f)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == ak {
		p = G
		q = e
		r = F
		s = k
		t = d
		u = l
		v = ak
		goto a
	}
	al = cy
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	H = cC
	I = f + 24
	goto E
F:
	a1 = 2
	cE = m.G1
	if cE == a1 {
		goto aB
	}
	K = H
	an = 3569
	ao = a1
	ap = I
aC:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto aD
	}
	a2 = 0
aE:
	if base.B2i32(cN == 0)|base.B2i32(a2 == 0) != 0 {
		goto aF
	}
	a4 = K
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		p = H
		q = c
		r = I
		s = k
		t = d
		u = l
		v = 2
		goto a
	}
	aq = a5
	goto G
aB:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cJ
	an = cK
	ao = cL
	ap = cM
	goto aC
aI:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a5 = 0
	goto h
aD:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a2 = cU
	goto aE
aF:
	a3 = 1
	m.StepsLeft = b - 1
	cV = Fn10948(m, K, an, ao, ap, a3)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == a3 {
		goto aI
	}
	a4 = cV
	goto aG
aH:
	a5 = a4
	goto h
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&2048 != 0 {
		goto aJ
	}
	ar = 0
	c9 = m.G0
	as = c9 - 16
	m.G0 = as
	a7 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a7 == ar {
		goto aK
	}
	N = a7
aL:
	if N != 0 {
		goto aM
	}
aN:
	au = N
i:
	m.StepsLeft = b - 1
	dc = Fn5645(m, au)
	a = m.M
	b = m.StepsLeft
	a9 = dc
aO:
	m.StepsLeft = b - 1
	Fn5770(m, a9, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + 16
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = de
aP:
	if ba&8192 != 0 {
		goto aQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+20)))
	av = df
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(av+16)))
	y = av
	O = base.B2i32(base.B2i32(aq&-3 != 0) == base.B2i32(dg != 0))
	goto I
aJ:
	ba = a6
	goto aP
aS:
	dd = *(*int32)(unsafe.Add(a, uint32(N+328)))
	a9 = dd
	goto aO
aK:
	m.StepsLeft = b - 1
	at = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	if at == 0 {
		au = ar
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if a8 == 0 {
		au = ar
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	N = da
	goto aL
aM:
	db = *(*int32)(unsafe.Add(a, _consts[40]))
	if db == 0 {
		goto aS
	}
	goto aN
aQ:
	av = c + 12
	goto aR
J:
	if O != 0 {
		Y = y
		bm = c
		bn = O
		goto S
	}
	di = *(*int32)(unsafe.Add(a, uint32(y+12)))
	P = y + 8
	Q = di
	goto K
L:
	dk = m.G1
	if dk == 2 {
		goto aT
	}
	S = Q
	aw = 136
	ax = 1
	ay = P
aU:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aV
	}
	bb = 0
aW:
	if base.B2i32(dt == 0)|base.B2i32(bb == 0) != 0 {
		goto aX
	}
	bd = S
aY:
	dD = m.G1
	if dD == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dN = m.G1
	if dN == 1 {
		p = P
		q = c
		r = Q
		s = k
		t = d
		u = l
		v = 3
		goto a
	}
	bf = be
	goto M
aT:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	dq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dp
	aw = dq
	ax = dr
	ay = ds
	goto aU
a0:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	be = 0
	goto j
aV:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bb = dA
	goto aW
aX:
	bc = 1
	m.StepsLeft = b - 1
	dB = Fn10948(m, S, aw, ax, ay, bc)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bc {
		goto a0
	}
	bd = dB
	goto aY
aZ:
	be = bd
	goto j
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&2048 != 0 {
		goto a1
	}
	az = 0
	dP = m.G0
	aA = dP - 16
	m.G0 = aA
	bh = *(*int32)(unsafe.Add(a, _consts[34]))
	if bh == az {
		goto a2
	}
	U = bh
a3:
	if U != 0 {
		goto a4
	}
a5:
	aC = U
k:
	m.StepsLeft = b - 1
	dS = Fn5645(m, aC)
	a = m.M
	b = m.StepsLeft
	bj = dS
a6:
	m.StepsLeft = b - 1
	Fn5770(m, bj, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + 16
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = dU
a7:
	if bk&8192 != 0 {
		goto a8
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aD = dV
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	V = aD
	W = aD + 8
	X = f + 16
	goto O
a1:
	bk = bg
	goto a7
ba:
	dT = *(*int32)(unsafe.Add(a, uint32(U+328)))
	bj = dT
	goto a6
a2:
	m.StepsLeft = b - 1
	aB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	if aB == 0 {
		aC = az
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bi == 0 {
		aC = az
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	U = dQ
	goto a3
a4:
	dR = *(*int32)(unsafe.Add(a, _consts[40]))
	if dR == 0 {
		goto ba
	}
	goto a5
a8:
	aD = c + 12
	goto a9
P:
	bl = 1
	m.StepsLeft = b - 1
	dX = Fn4028(m, bl, X)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bl {
		p = V
		q = W
		r = X
		s = k
		t = d
		u = l
		v = 4
		goto a
	}
	aE = dX
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(W))) = aE
	bo = V
	goto X
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aF = d1
	goto U
V:
	m.StepsLeft = b - 1
	d3 = Fn4046(m, aF, d)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		p = Y
		q = aF
		r = bn
		s = k
		t = d
		u = l
		v = 5
		goto a
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = d
	goto e
Z:
	m.G0 = f + 32
	m.StepsLeft = b
	return 2
}
func Fn5176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dr, ds, dt, du, dv, y, dw, dx, dy, dz, dA, dB, c, o, bV int32
	var bW, bX, z, dC, dD, dE, dF, dG, dH, dI, g, dJ, dK, bY, be, G int32
	var dL, bZ, H, ah, dM, b0, bf, dN, b1, b2, b3, I, ai, dO, b4, bg int32
	var dP, b5, bh, aj, J, dQ, ak, dR, b6, dS, dT, f, dU, dV, bi, dW int32
	var b7, al, dX, b8, bj, dY, dZ, d0, d1, d2, bk, d3, d4, d5, v, b9 int32
	var ca, d6, d7, d8, d9, ea, eb, ec, bl, ed, ee, cb, bm, am, ef, eg int32
	var an, eh, cc, ei, ej, bn, ek, el, ao, em, cd, en, eo, bo, ep, ce int32
	var cf, cg, ch, eq, er, es, et, eu, ev, bp, ew, ex, ey, ci, ez, eA int32
	var cj, eB, ck, K, ap, eC, cl, bq, eD, cm, br, cn, L, aq, eE, co int32
	var bs, eF, cp, bt, eG, eH, w, ar, eI, bu, eJ, eK, eL, eM, eN, as int32
	var eO, eP, eQ, eR, at, bv, bw, bx, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var cq, cr, e0, e1, cs, e2, e3, e4, e5, e6, e7, e8, au, e9, fa, fb int32
	var ct, fc, N, fd, fe, O, ff, by, fg, fh, fi, fj, fk, av, fl, fm int32
	var fn, fo, aw, bz, bA, bB, fp, fq, fr, fs, ft, fu, fv, fw, cu, cv int32
	var fx, fy, cw, fz, fA, fB, fC, fD, fE, fF, ax, fG, fH, fI, cx, fJ int32
	var ay, fK, A, az, bC, B, fL, fM, fN, fO, fP, fQ, cy, fR, fS, aA int32
	var bD, fT, fU, fV, fW, fX, fY, fZ, f0, cz, f1, f2, cA, f3, f4, f5 int32
	var f6, f7, f8, f9, cB, ga, gb, gc, cC, gd, P, ge, gf, gg, gh, gi int32
	var gj, cD, gk, gl, aB, bE, gm, gn, gp, gq, gr, gs, gt, gu, cE, gv int32
	var gw, cF, gx, gy, gz, gA, gB, gC, gD, cG, gE, gF, gG, cH, gH, p int32
	var gI, gJ, gK, bF, cI, bG, cJ, bH, gL, aC, gM, gN, gO, gP, gQ, aD int32
	var gR, gS, gT, gU, d, Q, cK, R, gV, gW, gX, gY, gZ, g0, g1, S int32
	var g2, C, g3, g4, cL, cM, bI, aE, aF, g5, aG, bJ, bK, g6, cN, g7 int32
	var g8, cO, g9, cP, ha, bL, cQ, hb, T, U, V, hc, cR, hd, he, cS int32
	var hf, q, hg, hh, hi, hj, cT, hk, cU, cV, aH, W, hl, X, aI, aJ int32
	var aK, hm, hn, ho, aL, aM, aN, aO, aP, hp, hq, hr, hs, ht, hu, aQ int32
	var hv, hw, hx, cW, hy, cX, aR, t, u, x, hz, hA, hB, hC, hD, hE int32
	var cY, hF, hG, aS, bM, hH, hI, hJ, hK, hL, hM, hN, hO, cZ, hP, hQ int32
	var c0, hR, hS, hT, hU, hV, hW, hX, c1, hY, hZ, h0, c2, h1, aT, h2 int32
	var h3, h4, aU, h5, c3, bN, h6, h7, h8, h9, ia, ib, c4, ic, id, aV int32
	var bO, ie, ig, ih, ii, ij, ik, il, im, c5, in, io, c6, ip, iq, ir int32
	var is, it, iu, iv, c7, iw, ix, iy, c8, iz, r, iA, iB, iC, bP, c9 int32
	var da, aW, iD, db, iE, aX, iF, iG, iH, iI, iJ, aY, iK, iL, iM, iN int32
	var e, Y, dc, Z, iO, iP, iQ, iR, iS, iT, iU, aa, iV, D, iW, iX int32
	var dd, de, bQ, aZ, a0, iY, a1, bR, bS, iZ, df, i0, i1, dg, i2, dh int32
	var i3, bT, di, i4, ab, ac, ad, i5, dj, i6, i7, dk, i8, s, i9, ja int32
	var jb, jc, dl, jd, dm, dn, a2, ae, je, af, a3, a4, a5, jf, jg, jh int32
	var a6, a7, a8, a9, ba, ji, jj, jk, jl, jm, jn, bb, jo, jp, jq, do int32
	var jr, dp, bc, js, jt, ju, bU, jv, ag, jw, dq, bd, jx, h, i, j int32
	var k, l, n, jy, jz, jA, jB, jC, jD, E, jE, jF, jG int32
	F = 0
	dr = m.G1
	if dr == 2 {
		goto F
	}
	c = l0
	o = l1
	bV = F
	bW = F
	bX = F
	z = F
G:
	dC = m.G1
	if dC == 2 {
		goto H
	}
	g = F
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	be = bV
	G = bX
K:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	aj = be
	J = bW
M:
	dQ = m.G1
	if dQ == 0 {
		goto N
	}
	ak = aj
O:
	dR = m.G1
	b6 = 0
	if base.B2i32(dR == b6)|base.B2i32(g == b6) != 0 {
		goto P
	}
	f = ak
Q:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	bi = o
S:
	dW = m.G1
	if dW|bi == 0 {
		goto T
	}
	al = bi
U:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 1) != 0 {
		goto V
	}
W:
	eA = m.G1
	if eA == 0 {
		ag = al
		goto b
	}
	cj = al
X:
	eB = m.G1
	if eB == 0 {
		goto Y
	}
	w = cj
	ar = J
Z:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 2) != 0 {
		goto aa
	}
	N = ar
ab:
	fd = m.G1
	if fd == 0 {
		goto ac
	}
	O = z
ad:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 3) != 0 {
		goto ae
	}
	ay = f
af:
	fK = m.G1
	if fK == 0 {
		goto ag
	}
	A = w
	az = ay
	bC = N
	B = O
ah:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 4) != 0 {
		goto ai
	}
	P = bC
aj:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(g == 5) != 0 {
		goto ak
	}
	p = az
al:
	gI = m.G1
	if gI == 0 {
		goto am
	}
	bH = A
an:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 6) != 0 {
		goto ao
	}
	cX = p
ap:
	aR = bH
	t = cX
	u = P
	x = B
p:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
	aT = aR
ar:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
	aU = aT
at:
	h5 = m.G1
	if h5 == 0 {
		goto au
	}
	bN = aU
av:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(g == 9) != 0 {
		goto aw
	}
	r = bN
ax:
	iA = m.G1
	if iA == 0 {
		goto ay
	}
	aW = c
az:
	iD = m.G1
	if aW != 0 {
		goto aA
	}
	db = 1
aB:
	if db != 0 {
		goto aC
	}
	bc = r
aD:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 11) != 0 {
		goto aE
	}
	bU = bc
aF:
	jv = m.G1
	if jv == 0 {
		bd = bU
		goto i
	}
	ag = bU
b:
	jw = m.G1
	if jw != 0 {
		goto aG
	}
	dq = 0
aH:
	bd = dq
i:
	jx = m.G1
	if jx == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	dx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dw
	o = dB
	bV = dx
	bW = dy
	bX = dz
	z = dA
	goto G
a:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = n
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 24
	m.StepsLeft = b
	return 0
H:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	g = dI
	goto I
J:
	dK = m.G0
	bY = dK - 16
	m.G0 = bY
	be = base.B2i32(c != o)
	G = bY
	goto K
L:
	if be == 0 {
		goto aJ
	}
	if c == 0 {
		goto q
	}
	if c&3 != 0 {
		goto q
	}
	H = c + 4
c:
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah == 0 {
		goto aK
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if dM&8220 != 0 {
		goto aL
	}
	b1 = ah
aM:
	b2 = b1
aN:
	if o == 0 {
		goto r
	}
	if o&3 != 0 {
		goto r
	}
	I = o + 4
d:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if ai == 0 {
		goto aO
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if dO&8220 != 0 {
		goto aP
	}
	b5 = ai
aQ:
	bh = b5
aR:
	aj = base.B2i32(b2 == bh)
	J = bh
	goto M
aJ:
	bd = 6
	goto i
q:
	switch c {
	case 0:
		H = 28518452
		goto c
	default:
	case 2:
		goto aS
	case 6:
		goto aT
	}
	if c&1 != 0 {
		goto aU
	}
	bZ = 28520028
aV:
	H = bZ
	goto c
aT:
	H = 28518448
	goto c
aS:
	H = 28518444
	goto c
aU:
	bZ = 28518380
	goto aV
aK:
	b2 = 0
	goto aN
aL:
	b0 = ah
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b0+20)))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if dN&8220 != 0 {
		b0 = bf
		goto aW
	}
	b1 = bf
	goto aM
r:
	switch o {
	case 0:
		I = 28518452
		goto d
	default:
	case 2:
		goto aX
	case 6:
		goto aY
	}
	if o&1 != 0 {
		goto aZ
	}
	b3 = 28520028
a0:
	I = b3
	goto d
aY:
	I = 28518448
	goto d
aX:
	I = 28518444
	goto d
aZ:
	b3 = 28518380
	goto a0
aO:
	bh = 0
	goto aR
aP:
	b4 = ai
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if dP&8220 != 0 {
		b4 = bg
		goto a1
	}
	b5 = bg
	goto aQ
N:
	if aj != 0 {
		A = o
		az = aj
		bC = J
		B = z
		goto ah
	}
	ak = G + 12
	goto O
P:
	m.StepsLeft = b - 1
	dS = Fn5315(m, 2590, o, ak)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = c
		i = o
		j = ak
		k = J
		l = z
		n = 0
		goto a
	}
	f = dS
	goto Q
R:
	dV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bi = dV
	goto S
T:
	b7 = base.B2i32(f != 10)
	if f != 10 {
		cj = b7
		goto X
	}
	al = b7
	goto U
V:
	b8 = 2
	bj = 0
	dY = m.G1
	if dY == b8 {
		goto a2
	}
	v = b8
	b9 = bj
	ca = bj
a3:
	d6 = m.G1
	if d6 == 2 {
		goto a4
	}
	bl = bj
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	bm = b9
	am = ca
a7:
	ef = m.G1
	if ef == 0 {
		goto a8
	}
	an = bm
a9:
	eh = m.G1
	cc = 0
	if base.B2i32(eh == cc)|base.B2i32(bl == cc) != 0 {
		goto ba
	}
	bn = an
bb:
	ek = m.G1
	if ek == 0 {
		goto bc
	}
	ao = v
bd:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(bl == 1) != 0 {
		goto be
	}
bf:
	eo = m.G1
	if eo == 0 {
		goto bg
	}
	bo = ao
s:
	ep = m.G1
	if ep == 0 {
		goto bh
	}
t:
	ci = 1
	ez = m.G1
	if ez == ci {
		h = c
		i = al
		j = f
		k = J
		l = z
		n = ci
		goto a
	}
	goto W
a2:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	v = d3
	b9 = d5
	ca = d4
	goto a3
u:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ch
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = am
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 12
	goto t
a4:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bl = ec
	goto a5
a6:
	ee = m.G0
	cb = ee - 16
	m.G0 = cb
	bm = base.B2i32(v == 2)
	am = cb
	goto a7
a8:
	if bm != 0 {
		bo = v
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, _consts[42]))
	an = eg
	goto a9
ba:
	m.StepsLeft = b - 1
	ei = Fn7675(m, v, an)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		cf = v
		cg = an
		ch = 0
		goto u
	}
	bn = ei
	goto bb
bc:
	if bn != 0 {
		bo = v
		goto s
	}
	el = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = el
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25377921, 0)
	a = m.M
	b = m.StepsLeft
	cd = 1
	en = m.G1
	if en == cd {
		cf = ao
		cg = bn
		ch = cd
		goto u
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	ce = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ce+76))) = bo
	m.G0 = am + 16
	goto t
Y:
	if c == 0 {
		goto v
	}
	if c&3 != 0 {
		goto v
	}
	K = c + 4
e:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if ap == 0 {
		goto bi
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if eC&8220 != 0 {
		goto bj
	}
	cm = ap
bk:
	br = cm
bl:
	if f == 0 {
		goto w
	}
	if f&3 != 0 {
		goto w
	}
	L = f + 4
f:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq == 0 {
		goto bm
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if eE&8220 != 0 {
		goto bn
	}
	cp = aq
bo:
	bt = cp
bp:
	eG = base.B2i32(br != bt)
	if br != bt {
		ag = eG
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, _consts[43]))
	w = 0
	ar = eH
	goto Z
v:
	switch c {
	case 0:
		K = 28518452
		goto e
	default:
	case 2:
		goto bq
	case 6:
		goto br
	}
	if c&1 != 0 {
		goto bs
	}
	ck = 28520028
bt:
	K = ck
	goto e
br:
	K = 28518448
	goto e
bq:
	K = 28518444
	goto e
bs:
	ck = 28518380
	goto bt
bi:
	br = 0
	goto bl
bj:
	cl = ap
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cl+20)))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if eD&8220 != 0 {
		cl = bq
		goto bu
	}
	cm = bq
	goto bk
w:
	switch f {
	case 0:
		L = 28518452
		goto f
	default:
	case 2:
		goto bv
	case 6:
		goto bw
	}
	if f&1 != 0 {
		goto bx
	}
	cn = 28520028
by:
	L = cn
	goto f
bw:
	L = 28518448
	goto f
bv:
	L = 28518444
	goto f
bx:
	cn = 28518380
	goto by
bm:
	bt = 0
	goto bp
bn:
	co = aq
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(co+20)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if eF&8220 != 0 {
		co = bs
		goto bz
	}
	cp = bs
	goto bo
aa:
	bu = 0
	eJ = m.G1
	if eJ == 2 {
		goto bA
	}
	at = f
	bv = ar
	bw = bu
	bx = bu
bB:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bC
	}
	cq = bu
bD:
	if base.B2i32(eS == 0)|base.B2i32(cq == 0) != 0 {
		goto bE
	}
	cs = at
bF:
	e2 = m.G1
	if e2 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fc = m.G1
	if fc == 1 {
		h = c
		i = w
		j = f
		k = ar
		l = z
		n = 2
		goto a
	}
	N = ct
	goto ab
bA:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(as)))
	eP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eO
	bv = eP
	bw = eQ
	bx = eR
	goto bB
bH:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = cr
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bx
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	ct = 0
	goto x
bC:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cq = eZ
	goto bD
bE:
	cr = 0
	m.StepsLeft = b - 1
	e0 = Fn10930(m, at, bv, bw, bx, 10, cr)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bH
	}
	cs = e0
	goto bF
bG:
	ct = cs
	goto x
ac:
	if N == 10 {
		ag = w
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, _consts[44]))
	O = fe
	goto ad
ae:
	by = 0
	fg = m.G1
	if fg == 2 {
		goto bI
	}
	aw = f
	bz = O
	bA = by
	bB = by
bJ:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bK
	}
	cu = by
bL:
	if base.B2i32(fp == 0)|base.B2i32(cu == 0) != 0 {
		goto bM
	}
	cw = aw
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = w
		j = f
		k = N
		l = O
		n = 3
		goto a
	}
	ay = cx
	goto af
bI:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(av)))
	fm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = fl
	bz = fm
	bA = fn
	bB = fo
	goto bJ
bP:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cv
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bB
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cx = 0
	goto y
bK:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cu = fw
	goto bL
bM:
	cv = 0
	m.StepsLeft = b - 1
	fx = Fn10930(m, aw, bz, bA, bB, 10, cv)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bP
	}
	cw = fx
	goto bN
bO:
	cx = cw
	goto y
ag:
	if ay != 10 {
		aR = w
		t = ay
		u = N
		x = O
		goto p
	}
	bd = w
	goto i
ai:
	fM = m.G1
	if fM == 2 {
		goto bQ
	}
	aA = A
	bD = 3601
bR:
	fT = m.G1
	fU = m.G1
	if fU == 2 {
		goto bS
	}
	cz = 0
bT:
	if base.B2i32(fT == 0)|base.B2i32(cz == 0) != 0 {
		goto bU
	}
	cA = aA
bV:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gd = m.G1
	if gd == 1 {
		h = c
		i = A
		j = az
		k = bC
		l = B
		n = 4
		goto a
	}
	P = cC
	goto aj
bQ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 8
	fQ = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(cy)))
	fS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aA = fR
	bD = fS
	goto bR
bX:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = bD
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	cC = 0
	goto z
bS:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cz = f0
	goto bT
bU:
	m.StepsLeft = b - 1
	f1 = Fn10723(m, aA, bD, 2)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bX
	}
	cA = f1
	goto bV
bW:
	cC = cA
	goto z
ak:
	gf = m.G1
	if gf == 2 {
		goto bY
	}
	aB = A
	bE = 3537
bZ:
	gm = m.G1
	gn = m.G1
	if gn == 2 {
		goto b0
	}
	cE = 0
b1:
	if base.B2i32(gm == 0)|base.B2i32(cE == 0) != 0 {
		goto b2
	}
	cF = aB
b3:
	gx = m.G1
	if gx == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gH = m.G1
	if gH == 1 {
		h = c
		i = A
		j = az
		k = P
		l = B
		n = 5
		goto a
	}
	p = cH
	goto al
bY:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 8
	gj = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(cD)))
	gl = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aB = gk
	bE = gl
	goto bZ
b5:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aB
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bE
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cH = 0
	goto A
b0:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cE = gu
	goto b1
b2:
	m.StepsLeft = b - 1
	gv = Fn10723(m, aB, bE, 2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto b5
	}
	cF = gv
	goto b3
b4:
	cH = cF
	goto A
am:
	if p == 0 {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if gJ&31 != 12 {
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bF = gK & -2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF == 27884040 {
		bG = 1
		goto b7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bF+52)))
	if cI != 0 {
		bF = cI
		goto b6
	}
j:
	bG = 0
b7:
	cJ = base.B2i32(bG == 0)
	if bG == 0 {
		aR = cJ
		t = p
		u = P
		x = B
		goto p
	}
	bH = cJ
	goto an
ao:
	aC = 0
	gM = m.G1
	if gM == 2 {
		goto b8
	}
	d = p
	Q = aC
	cK = aC
	R = aC
b9:
	gV = m.G1
	if gV == 2 {
		goto ca
	}
	S = aC
cb:
	g2 = m.G1
	if g2 != 0 {
		goto cc
	}
	C = base.B2i32(d == 0)
cd:
	g3 = m.G1
	if g3 == 0 {
		goto ce
	}
	bI = Q
	aE = C
	aF = R
cf:
	g5 = m.G1
	if g5 == 0 {
		goto cg
	}
	bK = bI
ch:
	g6 = m.G1
	cN = 0
	if base.B2i32(g6 == cN)|base.B2i32(S == cN) != 0 {
		goto ci
	}
cj:
	g8 = m.G1
	if g8 == 0 {
		goto ck
	}
	cO = bK
cl:
	g9 = m.G1
	if g9 == 0 {
		goto cm
	}
	T = cO
	U = aE
	V = aF
cn:
	hc = m.G1
	if T != 0 {
		goto co
	}
	cR = 1
cp:
	if cR == 0 {
		aH = d
		W = T
		goto k
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(S == 1) != 0 {
		goto cq
	}
	q = T
cr:
	hg = m.G1
	if hg == 0 {
		goto cs
	}
ct:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(S == 2) != 0 {
		goto cu
	}
cv:
	hj = m.G1
	if hj == 0 {
		goto cw
	}
	cU = d
	cV = q
cx:
	aH = cU
	W = cV
k:
	hl = m.G1
	if hl == 0 {
		goto cy
	}
	X = aH
	aI = W
	aJ = U
	aK = V
l:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(S == 3) != 0 {
		goto cz
	}
cA:
	ho = m.G1
	if ho == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hy = m.G1
	if hy == 1 {
		h = c
		i = bH
		j = p
		k = P
		l = B
		n = 6
		goto a
	}
	cX = cW
	goto ap
b8:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aD)))
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d = gR
	Q = gU
	cK = gS
	R = gT
	goto b9
g:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = aP
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aL
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aO
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	cW = 0
	goto B
ca:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	S = g1
	goto cb
cc:
	C = cK
	goto cd
ce:
	if C != 0 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	if d&3 != 0 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g4&31 != 12 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cM = cL & -2
	bI = cM
	aE = cM
	aF = cL
	goto cf
cg:
	aG = bI
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 27884040 {
		cO = aG
		goto cl
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aG+52)))
	if bJ != 0 {
		aG = bJ
		goto cC
	}
	bK = bJ
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn5139(m, aE, 27884040)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		aL = d
		aM = bK
		aN = aE
		aO = aF
		aP = 0
		goto g
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	cP = d + 20
	if aF&1 == 0 {
		goto cD
	}
	bL = cP
cE:
	cQ = bL + 4
	hb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	T = hb
	U = bL
	V = cQ
	goto cn
cD:
	ha = *(*int32)(unsafe.Add(a, uint32(cP)))
	bL = ha
	goto cE
co:
	cR = hc
	goto cp
cq:
	m.StepsLeft = b - 1
	he = Fn11470(m, d)
	a = m.M
	b = m.StepsLeft
	cS = 1
	hf = m.G1
	if hf == cS {
		aL = d
		aM = T
		aN = U
		aO = V
		aP = cS
		goto g
	}
	q = he
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	if q == 0 {
		aH = d
		W = q
		goto k
	}
	if q&3 != 0 {
		aH = d
		W = q
		goto k
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn5669(m, d, q)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		aL = d
		aM = q
		aN = U
		aO = V
		aP = 2
		goto g
	}
	goto cv
cw:
	cT = U + 4
	hk = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = cT
	cV = hk
	goto cx
cy:
	cW = W
	goto B
cz:
	m.StepsLeft = b - 1
	Fn5140(m, X, 25281075)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		aL = X
		aM = aI
		aN = aJ
		aO = aK
		aP = 3
		goto g
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hA = m.G1
	if hA == 2 {
		goto cF
	}
	aS = c
	bM = 3601
cG:
	hH = m.G1
	hI = m.G1
	if hI == 2 {
		goto cH
	}
	cZ = 0
cI:
	if base.B2i32(hH == 0)|base.B2i32(cZ == 0) != 0 {
		goto cJ
	}
	c0 = aS
cK:
	hR = m.G1
	if hR == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h1 = m.G1
	if h1 == 1 {
		h = c
		i = aR
		j = t
		k = u
		l = x
		n = 7
		goto a
	}
	aT = c2
	goto ar
cF:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)))
	hG = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aS = hF
	bM = hG
	goto cG
cM:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aS
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bM
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	c2 = 0
	goto C
cH:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	cZ = hO
	goto cI
cJ:
	m.StepsLeft = b - 1
	hP = Fn10723(m, aS, bM, 2)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cM
	}
	c0 = hP
	goto cK
cL:
	c2 = c0
	goto C
as:
	m.StepsLeft = b - 1
	h3 = Fn5218(m, aT, u)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		h = c
		i = aT
		j = t
		k = u
		l = x
		n = 8
		goto a
	}
	aU = h3
	goto at
au:
	c3 = base.B2i32(aU == 0)
	if aU == 0 {
		ag = c3
		goto b
	}
	bN = c3
	goto av
aw:
	h7 = m.G1
	if h7 == 2 {
		goto cN
	}
	aV = c
	bO = 3537
cO:
	ie = m.G1
	ig = m.G1
	if ig == 2 {
		goto cP
	}
	c5 = 0
cQ:
	if base.B2i32(ie == 0)|base.B2i32(c5 == 0) != 0 {
		goto cR
	}
	c6 = aV
cS:
	ip = m.G1
	if ip == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iz = m.G1
	if iz == 1 {
		h = c
		i = bN
		j = t
		k = u
		l = x
		n = 9
		goto a
	}
	r = c8
	goto ax
cN:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 8
	ib = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(c4)))
	id = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	aV = ic
	bO = id
	goto cO
cU:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aV
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bO
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	c8 = 0
	goto D
cP:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	c5 = im
	goto cQ
cR:
	m.StepsLeft = b - 1
	in = Fn10723(m, aV, bO, 2)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto cU
	}
	c6 = in
	goto cS
cT:
	c8 = c6
	goto D
ay:
	if r == 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	iB = *(*int32)(unsafe.Add(a, uint32(r)))
	if iB&31 != 12 {
		goto m
	}
	iC = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bP = iC & -2
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 27884040 {
		da = 1
		goto cW
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bP+52)))
	if c9 != 0 {
		bP = c9
		goto cV
	}
m:
	da = 0
cW:
	aW = base.B2i32(da == 0)
	goto az
aA:
	db = iD
	goto aB
aC:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(g == 10) != 0 {
		goto cX
	}
	dp = r
cY:
	bc = dp
	goto aD
cX:
	aX = 0
	iF = m.G1
	if iF == 2 {
		goto cZ
	}
	e = r
	Y = aX
	dc = aX
	Z = aX
c0:
	iO = m.G1
	if iO == 2 {
		goto c1
	}
	aa = aX
c2:
	iV = m.G1
	if iV != 0 {
		goto c3
	}
	D = base.B2i32(e == 0)
c4:
	iW = m.G1
	if iW == 0 {
		goto c5
	}
	bQ = Y
	aZ = D
	a0 = Z
c6:
	iY = m.G1
	if iY == 0 {
		goto c7
	}
	bS = bQ
c8:
	iZ = m.G1
	df = 0
	if base.B2i32(iZ == df)|base.B2i32(aa == df) != 0 {
		goto c9
	}
da:
	i1 = m.G1
	if i1 == 0 {
		goto db
	}
	dg = bS
dc:
	i2 = m.G1
	if i2 == 0 {
		goto dd
	}
	ab = dg
	ac = aZ
	ad = a0
de:
	i5 = m.G1
	if ab != 0 {
		goto df
	}
	dj = 1
dg:
	if dj == 0 {
		a2 = e
		ae = ab
		goto n
	}
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(aa == 1) != 0 {
		goto dh
	}
	s = ab
di:
	i9 = m.G1
	if i9 == 0 {
		goto dj
	}
dk:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(aa == 2) != 0 {
		goto dl
	}
dm:
	jc = m.G1
	if jc == 0 {
		goto dn
	}
	dm = e
	dn = s
do:
	a2 = dm
	ae = dn
n:
	je = m.G1
	if je == 0 {
		goto dp
	}
	af = a2
	a3 = ae
	a4 = ac
	a5 = ad
o:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(aa == 3) != 0 {
		goto dq
	}
dr:
	jh = m.G1
	if jh == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	jr = m.G1
	if jr == 1 {
		h = aW
		i = r
		j = t
		k = u
		l = x
		n = 10
		goto a
	}
	dp = do
	goto cY
cZ:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 16
	iJ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(aY)))
	iL = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	e = iK
	Y = iN
	dc = iL
	Z = iM
	goto c0
h:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = ba
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a6
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 16
	do = 0
	goto E
c1:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	aa = iU
	goto c2
c3:
	D = dc
	goto c4
c5:
	if D != 0 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	if e&3 != 0 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	iX = *(*int32)(unsafe.Add(a, uint32(e)))
	if iX&31 != 12 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	de = dd & -2
	bQ = de
	aZ = de
	a0 = dd
	goto c6
c7:
	a1 = bQ
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 27884040 {
		dg = a1
		goto dc
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a1+52)))
	if bR != 0 {
		a1 = bR
		goto dt
	}
	bS = bR
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn5139(m, aZ, 27884040)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		a6 = e
		a7 = bS
		a8 = aZ
		a9 = a0
		ba = 0
		goto h
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	dh = e + 20
	if a0&1 == 0 {
		goto du
	}
	bT = dh
dv:
	di = bT + 4
	i4 = *(*int32)(unsafe.Add(a, uint32(di)))
	ab = i4
	ac = bT
	ad = di
	goto de
du:
	i3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	bT = i3
	goto dv
df:
	dj = i5
	goto dg
dh:
	m.StepsLeft = b - 1
	i7 = Fn11470(m, e)
	a = m.M
	b = m.StepsLeft
	dk = 1
	i8 = m.G1
	if i8 == dk {
		a6 = e
		a7 = ab
		a8 = ac
		a9 = ad
		ba = dk
		goto h
	}
	s = i7
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	if s == 0 {
		a2 = e
		ae = s
		goto n
	}
	if s&3 != 0 {
		a2 = e
		ae = s
		goto n
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn5669(m, e, s)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		a6 = e
		a7 = s
		a8 = ac
		a9 = ad
		ba = 2
		goto h
	}
	goto dm
dn:
	dl = ac + 4
	jd = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = dl
	dn = jd
	goto do
dp:
	do = ae
	goto E
dq:
	m.StepsLeft = b - 1
	Fn5140(m, af, 25281075)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		a6 = af
		a7 = a3
		a8 = a4
		a9 = a5
		ba = 3
		goto h
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	jt = Fn5218(m, bc, t)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		h = aW
		i = bc
		j = t
		k = u
		l = x
		n = 11
		goto a
	}
	bU = jt
	goto aF
aG:
	dq = ag
	goto aH
aI:
	m.G0 = G + 16
	m.StepsLeft = b
	return bd
}
func Fn5285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, c8, c9, da, db, dc, o, dd, de, df, dg, dh, di, I, ap, c int32
	var bs, cf, cg, dj, dk, dl, dm, dn, do, dp, d, dq, dr, bt, bu, ch int32
	var ci, ds, cj, bv, ck, g, dt, aq, du, dv, cl, dw, dx, J, dy, dz int32
	var dA, dB, dC, p, dD, dE, dF, dG, dH, dI, q, h, bw, cm, bx, by int32
	var dJ, dK, dL, dM, dN, dO, dP, K, dQ, dR, cn, L, dS, co, dT, dU int32
	var ar, dV, cp, N, O, dW, dX, dY, dZ, as, d0, bz, d1, d2, cq, d3 int32
	var at, au, d4, d5, d6, bA, d7, d8, bB, bC, d9, cr, ea, eb, ec, av int32
	var aw, ax, ay, az, aA, ed, ee, ef, eg, eh, ei, r, ej, ek, el, cs int32
	var em, en, eo, ct, ep, eq, P, er, es, et, eu, ev, s, ew, ex, ey int32
	var ez, eA, eB, t, i, bD, cu, bE, bF, eC, eD, eE, eF, eG, eH, eI int32
	var Q, eJ, eK, cv, R, eL, cw, eM, eN, aB, eO, cx, S, T, eP, eQ int32
	var eR, eS, aC, eT, bG, eU, eV, cy, eW, aD, aE, eX, eY, eZ, bH, e0 int32
	var e1, bI, bJ, e2, cz, e3, e4, e5, aF, aG, aH, aI, aJ, aK, e6, e7 int32
	var e8, e9, fa, fb, u, fc, fd, fe, ff, fg, fh, fi, fj, U, fk, fl int32
	var fm, fn, fo, v, fp, fq, fr, fs, ft, fu, w, j, bK, cA, bL, bM int32
	var fv, fw, fx, fy, fz, fA, fB, V, fC, fD, cB, W, fE, cC, fF, fG int32
	var aL, fH, cD, X, Y, fI, fJ, fK, fL, aM, fM, bN, fN, fO, cE, fP int32
	var aN, aO, fQ, fR, fS, bO, fT, fU, bP, bQ, fV, cF, fW, fX, fY, aP int32
	var aQ, aR, aS, aT, aU, fZ, f0, f1, f2, f3, f4, x, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, Z, gd, ge, gf, gg, gh, y, gi, gj, gk, gl, gm int32
	var gn, z, k, bR, cG, bS, bT, gp, gq, gr, gs, gt, gu, gv, aa, gw int32
	var gx, cH, ab, gy, cI, gz, gA, aV, gB, cJ, ac, ad, gC, gD, gE, gF int32
	var aW, gG, bU, gH, gI, cK, gJ, aX, aY, gK, gL, gM, bV, gN, gO, bW int32
	var bX, gP, cL, gQ, gR, gS, aZ, a0, a1, a2, a3, a4, gT, gU, gV, gW int32
	var gX, gY, A, gZ, g0, g1, g2, g3, g4, g5, g6, ae, g7, g8, g9, ha int32
	var hb, B, hc, hd, he, hf, hg, hh, C, l, bY, cM, bZ, b0, hi, hj int32
	var hk, hl, hm, hn, ho, af, hp, hq, cN, ag, hr, cO, hs, ht, a5, hu int32
	var cP, ah, ai, hv, hw, hx, hy, a6, hz, b1, hA, hB, cQ, hC, a7, a8 int32
	var hD, hE, hF, b2, hG, hH, b3, b4, hI, cR, hJ, hK, hL, a9, ba, bb int32
	var bc, bd, be, hM, hN, hO, hP, hQ, hR, D, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, aj, h0, h1, h2, h3, h4, E, h5, h6, h7, h8, h9, ia, F int32
	var n, b5, cS, b6, b7, ib, ic, id, ie, ig, ih, ii, ak, ij, ik, cT int32
	var al, il, cU, im, in, bf, io, cV, am, an, ip, iq, ir, is, bg, it int32
	var b8, iu, iv, cW, iw, bh, bi, ix, iy, iz, b9, iA, iB, ca, cb, iC int32
	var cX, iD, iE, iF, bj, bk, bl, bm, bn, bo, iG, iH, iI, iJ, iK, iL int32
	var G, iM, iN, iO, iP, iQ, iR, bp, iS, iT, iU, bq, iV, iW, cY, cc int32
	var iX, iY, iZ, cd, i0, i1, i2, i3, i4, i5, i6, cZ, i7, i8, ce, br int32
	var i9, ja, jb, jc, jd, je, jf, c0, jg, jh, c1, ji, c2, jj, jk, jl int32
	var jm, jn, jo, jp, jq, c3, jr, js, jt, ju, jv, jw, jx, c4, c5, jy int32
	var jz, c6, c7, jA, e, f, jB, jC, jD, jE, jF, jG, H, jH, jI, jJ int32
	_, _, _, _, _, _ = ea, e3, fW, gQ, hJ, iD
	ao = 0
	c8 = m.G1
	if c8 == 2 {
		goto u
	}
	I = l0
	ap = l1
	c = l2
	bs = l3
	cf = ao
	cg = ao
v:
	dj = m.G1
	if dj == 2 {
		goto w
	}
	d = ao
x:
	dq = m.G1
	if dq == 0 {
		goto y
	}
	bv = cf
	ck = ao
	g = cg
z:
	dt = m.G1
	if dt == 0 {
		goto A
	}
	aq = bv
B:
	du = m.G1
	if du == 0 {
		goto C
	}
D:
	dv = m.G1
	cl = 0
	if base.B2i32(dv == cl)|base.B2i32(d == cl) != 0 {
		goto E
	}
F:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	en = m.G1
	if en == 0 {
		goto b
	}
I:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
K:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	fg = m.G1
	if fg == 0 {
		goto b
	}
N:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	f9 = m.G1
	if f9 == 0 {
		goto b
	}
S:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
W:
	g3 = m.G1
	if g3 == 0 {
		goto b
	}
X:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(d == 8) != 0 {
		goto Y
	}
Z:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	hW = m.G1
	if hW == 0 {
		goto b
	}
ac:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(d == 10) != 0 {
		goto ad
	}
ae:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(d == 11) != 0 {
		goto af
	}
ag:
	iQ = m.G1
	if iQ == 0 {
		goto b
	}
ah:
	iR = m.G1
	if iR != 0 {
		goto ai
	}
	bp = g + 12
aj:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(d == 12) != 0 {
		goto ak
	}
	bq = bp
al:
	iV = m.G1
	if iV == 0 {
		goto am
	}
	cY = bq
an:
	cc = cY
ao:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 13) != 0 {
		goto ap
	}
aq:
	iZ = m.G1
	if iZ == 0 {
		goto b
	}
	cd = cc
ar:
	i0 = m.G1
	if i0 == 0 {
		goto as
	}
at:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 14) != 0 {
		goto au
	}
av:
	jv = m.G1
	if jv == 0 {
		goto aw
	}
ax:
	jw = m.G1
	if jw == 0 {
		goto ay
	}
b:
	jx = m.G1
	if jx == 0 {
		goto az
	}
	c6 = aq
aA:
	c7 = c6
aB:
	jA = m.G1
	if jA == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 24
	dc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	df = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	di = *(*int32)(unsafe.Add(a, uint32(o)+20))
	I = dd
	ap = de
	c = df
	bs = dg
	cf = di
	cg = dh
	goto v
a:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = f
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aq
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 24
	m.StepsLeft = b
	return 0
w:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	d = dp
	goto x
y:
	dr = m.G0
	bt = dr - 16
	m.G0 = bt
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = bu
	ch = I + 84
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if ci&bu == 0 {
		goto aD
	}
	cj = bu
aE:
	bv = 1
	ck = cj
	g = bt
	goto z
aD:
	ds = ci | 1
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(ds)
	cj = 0
	goto aE
A:
	if ck != 0 {
		c7 = bv
		goto aB
	}
	aq = c & 15
	goto B
C:
	switch aq {
	case 0:
		goto ax
	case 1:
	case 2:
		goto N
	case 3:
		goto I
	case 4:
		goto X
	case 5:
		goto S
	case 6:
		goto ah
	case 7:
		goto ac
	case 8:
		cc = c
		goto ao
	default:
		cd = c
		goto ar
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn5366(m, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		e = c
		f = 0
		goto a
	}
	goto F
G:
	J = 0
	dy = m.G1
	if dy == 2 {
		goto aF
	}
	q = 25393040
	h = 18
	bw = J
	cm = J
	bx = J
	by = J
aG:
	dJ = m.G1
	if dJ == 2 {
		goto aH
	}
	K = J
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	L = cm
aK:
	dS = m.G1
	co = 0
	if base.B2i32(dS == co)|base.B2i32(K == co) != 0 {
		goto aL
	}
	ar = bw
aM:
	dV = m.G1
	if dV == 0 {
		goto aN
	}
	N = bx
	O = by
aO:
	dW = m.G1
	if dW == 0 {
		goto aP
	}
	as = ar
aQ:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(K == 1) != 0 {
		goto aR
	}
	cq = q
aS:
	d3 = m.G1
	if d3 == 0 {
		goto i
	}
	at = cq
	au = as
aT:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(K == 2) != 0 {
		goto aU
	}
	bA = at
aV:
	d7 = m.G1
	if d7 == 0 {
		goto aW
	}
	bB = bA
	bC = h
aX:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(K == 3) != 0 {
		goto aY
	}
i:
	ec = m.G1
	if ec == 0 {
		goto aZ
	}
j:
	cs = 1
	em = m.G1
	if em == cs {
		e = c
		f = cs
		goto a
	}
	goto H
aF:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 24
	dC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = dD
	h = dI
	bw = dE
	cm = dF
	bx = dG
	by = dH
	goto aG
c:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aA
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = az
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	goto j
aH:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	K = dP
	goto aI
aJ:
	dR = m.G0
	cn = dR - 16
	m.G0 = cn
	L = cn
	goto aK
aL:
	m.StepsLeft = b - 1
	dT = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		av = q
		aw = h
		ax = bw
		ay = bx
		az = by
		aA = 0
		goto c
	}
	ar = dT
	goto aM
aN:
	cp = *(*int32)(unsafe.Add(a, _consts[45]))
	N = base.B2i32(ar == cp)
	O = cp
	goto aO
aP:
	if N == 0 {
		goto a0
	}
a1:
	dZ = *(*int32)(unsafe.Add(a, _consts[46]))
	as = dZ
	goto aQ
a0:
	dX = *(*int32)(unsafe.Add(a, uint32(O+12)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+8)))
	if 0 <= dY {
		at = q
		au = ar
		goto aT
	}
	goto a1
aR:
	bz = 1
	m.StepsLeft = b - 1
	d1 = Fn12712(m, q, bz, h, as)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bz {
		av = q
		aw = h
		ax = as
		ay = N
		az = O
		aA = bz
		goto c
	}
	cq = d1
	goto aS
aU:
	m.StepsLeft = b - 1
	d5 = Fn9576(m, at, h)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		av = at
		aw = h
		ax = au
		ay = N
		az = O
		aA = 2
		goto c
	}
	bA = d5
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bA
	d8 = *(*int32)(unsafe.Add(a, _consts[47]))
	bB = d8
	bC = L + 12
	goto aX
aY:
	cr = 1
	m.StepsLeft = b - 1
	ea = Fn11034(m, au, bB, cr, bC)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == cr {
		av = bB
		aw = bC
		ax = au
		ay = N
		az = O
		aA = 3
		goto c
	}
	goto i
aZ:
	m.G0 = L + 16
	goto j
J:
	ct = 2
	m.StepsLeft = b - 1
	Fn5366(m, ct)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		e = c
		f = ct
		goto a
	}
	goto K
L:
	P = 0
	er = m.G1
	if er == 2 {
		goto a2
	}
	t = 25389705
	i = 16
	bD = P
	cu = P
	bE = P
	bF = P
a3:
	eC = m.G1
	if eC == 2 {
		goto a4
	}
	Q = P
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	R = cu
a7:
	eL = m.G1
	cw = 0
	if base.B2i32(eL == cw)|base.B2i32(Q == cw) != 0 {
		goto a8
	}
	aB = bD
a9:
	eO = m.G1
	if eO == 0 {
		goto ba
	}
	S = bE
	T = bF
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
	aC = aB
bd:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(Q == 1) != 0 {
		goto be
	}
	cy = t
bf:
	eW = m.G1
	if eW == 0 {
		goto k
	}
	aD = cy
	aE = aC
bg:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(Q == 2) != 0 {
		goto bh
	}
	bH = aD
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	bI = bH
	bJ = i
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(Q == 3) != 0 {
		goto bl
	}
k:
	e5 = m.G1
	if e5 == 0 {
		goto bm
	}
l:
	ff = m.G1
	if ff == 1 {
		e = c
		f = 3
		goto a
	}
	goto M
a2:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	ex = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ew
	i = eB
	bD = ex
	cu = ey
	bE = ez
	bF = eA
	goto a3
d:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = aK
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aJ
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 24
	goto l
a4:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	Q = eI
	goto a5
a6:
	eK = m.G0
	cv = eK - 16
	m.G0 = cv
	R = cv
	goto a7
a8:
	m.StepsLeft = b - 1
	eM = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aF = t
		aG = i
		aH = bD
		aI = bE
		aJ = bF
		aK = 0
		goto d
	}
	aB = eM
	goto a9
ba:
	cx = *(*int32)(unsafe.Add(a, _consts[45]))
	S = base.B2i32(aB == cx)
	T = cx
	goto bb
bc:
	if S == 0 {
		goto bn
	}
bo:
	eS = *(*int32)(unsafe.Add(a, _consts[46]))
	aC = eS
	goto bd
bn:
	eQ = *(*int32)(unsafe.Add(a, uint32(T+12)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+8)))
	if 0 <= eR {
		aD = t
		aE = aB
		goto bg
	}
	goto bo
be:
	bG = 1
	m.StepsLeft = b - 1
	eU = Fn12712(m, t, bG, i, aC)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == bG {
		aF = t
		aG = i
		aH = aC
		aI = S
		aJ = T
		aK = bG
		goto d
	}
	cy = eU
	goto bf
bh:
	m.StepsLeft = b - 1
	eY = Fn9576(m, aD, i)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		aF = aD
		aG = i
		aH = aE
		aI = S
		aJ = T
		aK = 2
		goto d
	}
	bH = eY
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bH
	e1 = *(*int32)(unsafe.Add(a, _consts[47]))
	bI = e1
	bJ = R + 12
	goto bk
bl:
	cz = 1
	m.StepsLeft = b - 1
	e3 = Fn11034(m, aE, bI, cz, bJ)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == cz {
		aF = bI
		aG = bJ
		aH = aE
		aI = S
		aJ = T
		aK = 3
		goto d
	}
	goto k
bm:
	m.G0 = R + 16
	goto l
O:
	m.StepsLeft = b - 1
	Fn5366(m, 2)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		e = c
		f = 4
		goto a
	}
	goto P
Q:
	U = 0
	fk = m.G1
	if fk == 2 {
		goto bp
	}
	w = 25393968
	j = 17
	bK = U
	cA = U
	bL = U
	bM = U
bq:
	fv = m.G1
	if fv == 2 {
		goto br
	}
	V = U
bs:
	fC = m.G1
	if fC == 0 {
		goto bt
	}
	W = cA
bu:
	fE = m.G1
	cC = 0
	if base.B2i32(fE == cC)|base.B2i32(V == cC) != 0 {
		goto bv
	}
	aL = bK
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	X = bL
	Y = bM
by:
	fI = m.G1
	if fI == 0 {
		goto bz
	}
	aM = aL
bA:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(V == 1) != 0 {
		goto bB
	}
	cE = w
bC:
	fP = m.G1
	if fP == 0 {
		goto m
	}
	aN = cE
	aO = aM
bD:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(V == 2) != 0 {
		goto bE
	}
	bO = aN
bF:
	fT = m.G1
	if fT == 0 {
		goto bG
	}
	bP = bO
	bQ = j
bH:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(V == 3) != 0 {
		goto bI
	}
m:
	fY = m.G1
	if fY == 0 {
		goto bJ
	}
n:
	f8 = m.G1
	if f8 == 1 {
		e = c
		f = 5
		goto a
	}
	goto R
bp:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 24
	fo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	fq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = fp
	j = fu
	bK = fq
	cA = fr
	bL = fs
	bM = ft
	goto bq
e:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = aU
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aT
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 24
	goto n
br:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	V = fB
	goto bs
bt:
	fD = m.G0
	cB = fD - 16
	m.G0 = cB
	W = cB
	goto bu
bv:
	m.StepsLeft = b - 1
	fF = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		aP = w
		aQ = j
		aR = bK
		aS = bL
		aT = bM
		aU = 0
		goto e
	}
	aL = fF
	goto bw
bx:
	cD = *(*int32)(unsafe.Add(a, _consts[45]))
	X = base.B2i32(aL == cD)
	Y = cD
	goto by
bz:
	if X == 0 {
		goto bK
	}
bL:
	fL = *(*int32)(unsafe.Add(a, _consts[46]))
	aM = fL
	goto bA
bK:
	fJ = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+8)))
	if 0 <= fK {
		aN = w
		aO = aL
		goto bD
	}
	goto bL
bB:
	bN = 1
	m.StepsLeft = b - 1
	fN = Fn12712(m, w, bN, j, aM)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == bN {
		aP = w
		aQ = j
		aR = aM
		aS = X
		aT = Y
		aU = bN
		goto e
	}
	cE = fN
	goto bC
bE:
	m.StepsLeft = b - 1
	fR = Fn9576(m, aN, j)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		aP = aN
		aQ = j
		aR = aO
		aS = X
		aT = Y
		aU = 2
		goto e
	}
	bO = fR
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bO
	fU = *(*int32)(unsafe.Add(a, _consts[47]))
	bP = fU
	bQ = W + 12
	goto bH
bI:
	cF = 1
	m.StepsLeft = b - 1
	fW = Fn11034(m, aO, bP, cF, bQ)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == cF {
		aP = bP
		aQ = bQ
		aR = aO
		aS = X
		aT = Y
		aU = 3
		goto e
	}
	goto m
bJ:
	m.G0 = W + 16
	goto n
T:
	m.StepsLeft = b - 1
	Fn5366(m, 2)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = c
		f = 6
		goto a
	}
	goto U
V:
	Z = 0
	gd = m.G1
	if gd == 2 {
		goto bM
	}
	z = 25392954
	k = 16
	bR = Z
	cG = Z
	bS = Z
	bT = Z
bN:
	gp = m.G1
	if gp == 2 {
		goto bO
	}
	aa = Z
bP:
	gw = m.G1
	if gw == 0 {
		goto bQ
	}
	ab = cG
bR:
	gy = m.G1
	cI = 0
	if base.B2i32(gy == cI)|base.B2i32(aa == cI) != 0 {
		goto bS
	}
	aV = bR
bT:
	gB = m.G1
	if gB == 0 {
		goto bU
	}
	ac = bS
	ad = bT
bV:
	gC = m.G1
	if gC == 0 {
		goto bW
	}
	aW = aV
bX:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(aa == 1) != 0 {
		goto bY
	}
	cK = z
bZ:
	gJ = m.G1
	if gJ == 0 {
		goto o
	}
	aX = cK
	aY = aW
b0:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(aa == 2) != 0 {
		goto b1
	}
	bV = aX
b2:
	gN = m.G1
	if gN == 0 {
		goto b3
	}
	bW = bV
	bX = k
b4:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(aa == 3) != 0 {
		goto b5
	}
o:
	gS = m.G1
	if gS == 0 {
		goto b6
	}
p:
	g2 = m.G1
	if g2 == 1 {
		e = c
		f = 7
		goto a
	}
	goto W
bM:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 24
	gh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(y)))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = gi
	k = gn
	bR = gj
	cG = gk
	bS = gl
	bT = gm
	goto bN
f:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = a4
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a3
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 24
	goto p
bO:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	aa = gv
	goto bP
bQ:
	gx = m.G0
	cH = gx - 16
	m.G0 = cH
	ab = cH
	goto bR
bS:
	m.StepsLeft = b - 1
	gz = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		aZ = z
		a0 = k
		a1 = bR
		a2 = bS
		a3 = bT
		a4 = 0
		goto f
	}
	aV = gz
	goto bT
bU:
	cJ = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = base.B2i32(aV == cJ)
	ad = cJ
	goto bV
bW:
	if ac == 0 {
		goto b7
	}
b8:
	gF = *(*int32)(unsafe.Add(a, _consts[46]))
	aW = gF
	goto bX
b7:
	gD = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+8)))
	if 0 <= gE {
		aX = z
		aY = aV
		goto b0
	}
	goto b8
bY:
	bU = 1
	m.StepsLeft = b - 1
	gH = Fn12712(m, z, bU, k, aW)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == bU {
		aZ = z
		a0 = k
		a1 = aW
		a2 = ac
		a3 = ad
		a4 = bU
		goto f
	}
	cK = gH
	goto bZ
b1:
	m.StepsLeft = b - 1
	gL = Fn9576(m, aX, k)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		aZ = aX
		a0 = k
		a1 = aY
		a2 = ac
		a3 = ad
		a4 = 2
		goto f
	}
	bV = gL
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bV
	gO = *(*int32)(unsafe.Add(a, _consts[47]))
	bW = gO
	bX = ab + 12
	goto b4
b5:
	cL = 1
	m.StepsLeft = b - 1
	gQ = Fn11034(m, aY, bW, cL, bX)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == cL {
		aZ = bW
		a0 = bX
		a1 = aY
		a2 = ac
		a3 = ad
		a4 = 3
		goto f
	}
	goto o
b6:
	m.G0 = ab + 16
	goto p
Y:
	m.StepsLeft = b - 1
	Fn5366(m, 2)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		e = c
		f = 8
		goto a
	}
	goto Z
aa:
	ae = 0
	g7 = m.G1
	if g7 == 2 {
		goto b9
	}
	C = 25394216
	l = 31
	bY = ae
	cM = ae
	bZ = ae
	b0 = ae
ca:
	hi = m.G1
	if hi == 2 {
		goto cb
	}
	af = ae
cc:
	hp = m.G1
	if hp == 0 {
		goto cd
	}
	ag = cM
ce:
	hr = m.G1
	cO = 0
	if base.B2i32(hr == cO)|base.B2i32(af == cO) != 0 {
		goto cf
	}
	a5 = bY
cg:
	hu = m.G1
	if hu == 0 {
		goto ch
	}
	ah = bZ
	ai = b0
ci:
	hv = m.G1
	if hv == 0 {
		goto cj
	}
	a6 = a5
ck:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(af == 1) != 0 {
		goto cl
	}
	cQ = C
cm:
	hC = m.G1
	if hC == 0 {
		goto q
	}
	a7 = cQ
	a8 = a6
cn:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(af == 2) != 0 {
		goto co
	}
	b2 = a7
cp:
	hG = m.G1
	if hG == 0 {
		goto cq
	}
	b3 = b2
	b4 = l
cr:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(af == 3) != 0 {
		goto cs
	}
q:
	hL = m.G1
	if hL == 0 {
		goto ct
	}
r:
	hV = m.G1
	if hV == 1 {
		e = c
		f = 9
		goto a
	}
	goto ab
b9:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 24
	hb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(B)))
	hd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	he = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(B)+16))
	hg = *(*int32)(unsafe.Add(a, uint32(B)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = hc
	l = hh
	bY = hd
	cM = he
	bZ = hf
	b0 = hg
	goto ca
g:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = be
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bd
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 24
	goto r
cb:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	af = ho
	goto cc
cd:
	hq = m.G0
	cN = hq - 16
	m.G0 = cN
	ag = cN
	goto ce
cf:
	m.StepsLeft = b - 1
	hs = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		a9 = C
		ba = l
		bb = bY
		bc = bZ
		bd = b0
		be = 0
		goto g
	}
	a5 = hs
	goto cg
ch:
	cP = *(*int32)(unsafe.Add(a, _consts[45]))
	ah = base.B2i32(a5 == cP)
	ai = cP
	goto ci
cj:
	if ah == 0 {
		goto cu
	}
cv:
	hy = *(*int32)(unsafe.Add(a, _consts[46]))
	a6 = hy
	goto ck
cu:
	hw = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+8)))
	if 0 <= hx {
		a7 = C
		a8 = a5
		goto cn
	}
	goto cv
cl:
	b1 = 1
	m.StepsLeft = b - 1
	hA = Fn12712(m, C, b1, l, a6)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == b1 {
		a9 = C
		ba = l
		bb = a6
		bc = ah
		bd = ai
		be = b1
		goto g
	}
	cQ = hA
	goto cm
co:
	m.StepsLeft = b - 1
	hE = Fn9576(m, a7, l)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		a9 = a7
		ba = l
		bb = a8
		bc = ah
		bd = ai
		be = 2
		goto g
	}
	b2 = hE
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b2
	hH = *(*int32)(unsafe.Add(a, _consts[47]))
	b3 = hH
	b4 = ag + 12
	goto cr
cs:
	cR = 1
	m.StepsLeft = b - 1
	hJ = Fn11034(m, a8, b3, cR, b4)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == cR {
		a9 = b3
		ba = b4
		bb = a8
		bc = ah
		bd = ai
		be = 3
		goto g
	}
	goto q
ct:
	m.G0 = ag + 16
	goto r
ad:
	m.StepsLeft = b - 1
	Fn5366(m, 2)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		e = c
		f = 10
		goto a
	}
	goto ae
af:
	aj = 0
	h0 = m.G1
	if h0 == 2 {
		goto cw
	}
	F = 25389624
	n = 17
	b5 = aj
	cS = aj
	b6 = aj
	b7 = aj
cx:
	ib = m.G1
	if ib == 2 {
		goto cy
	}
	ak = aj
cz:
	ij = m.G1
	if ij == 0 {
		goto cA
	}
	al = cS
cB:
	il = m.G1
	cU = 0
	if base.B2i32(il == cU)|base.B2i32(ak == cU) != 0 {
		goto cC
	}
	bf = b5
cD:
	io = m.G1
	if io == 0 {
		goto cE
	}
	am = b6
	an = b7
cF:
	ip = m.G1
	if ip == 0 {
		goto cG
	}
	bg = bf
cH:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(ak == 1) != 0 {
		goto cI
	}
	cW = F
cJ:
	iw = m.G1
	if iw == 0 {
		goto s
	}
	bh = cW
	bi = bg
cK:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(ak == 2) != 0 {
		goto cL
	}
	b9 = bh
cM:
	iA = m.G1
	if iA == 0 {
		goto cN
	}
	ca = b9
	cb = n
cO:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(ak == 3) != 0 {
		goto cP
	}
s:
	iF = m.G1
	if iF == 0 {
		goto cQ
	}
t:
	iP = m.G1
	if iP == 1 {
		e = c
		f = 11
		goto a
	}
	goto ag
cw:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 24
	h4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(E)))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = h5
	n = ia
	b5 = h6
	cS = h7
	b6 = h8
	b7 = h9
	goto cx
h:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = bo
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bn
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 24
	goto t
cy:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ak = ii
	goto cz
cA:
	ik = m.G0
	cT = ik - 16
	m.G0 = cT
	al = cT
	goto cB
cC:
	m.StepsLeft = b - 1
	im = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		bj = F
		bk = n
		bl = b5
		bm = b6
		bn = b7
		bo = 0
		goto h
	}
	bf = im
	goto cD
cE:
	cV = *(*int32)(unsafe.Add(a, _consts[45]))
	am = base.B2i32(bf == cV)
	an = cV
	goto cF
cG:
	if am == 0 {
		goto cR
	}
cS:
	is = *(*int32)(unsafe.Add(a, _consts[46]))
	bg = is
	goto cH
cR:
	iq = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq+8)))
	if 0 <= ir {
		bh = F
		bi = bf
		goto cK
	}
	goto cS
cI:
	b8 = 1
	m.StepsLeft = b - 1
	iu = Fn12712(m, F, b8, n, bg)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == b8 {
		bj = F
		bk = n
		bl = bg
		bm = am
		bn = an
		bo = b8
		goto h
	}
	cW = iu
	goto cJ
cL:
	m.StepsLeft = b - 1
	iy = Fn9576(m, bh, n)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		bj = bh
		bk = n
		bl = bi
		bm = am
		bn = an
		bo = 2
		goto h
	}
	b9 = iy
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b9
	iB = *(*int32)(unsafe.Add(a, _consts[47]))
	ca = iB
	cb = al + 12
	goto cO
cP:
	cX = 1
	m.StepsLeft = b - 1
	iD = Fn11034(m, bi, ca, cX, cb)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == cX {
		bj = ca
		bk = cb
		bl = bi
		bm = am
		bn = an
		bo = 3
		goto h
	}
	goto s
cQ:
	m.G0 = al + 16
	goto t
ai:
	bp = c
	goto aj
ak:
	m.StepsLeft = b - 1
	iT = Fn5289(m, ap, bp, 0)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		e = bp
		f = 12
		goto a
	}
	bq = iT
	goto al
am:
	iW = base.B2i32(bq&1 == 0)
	if bq&1 == 0 {
		goto b
	}
	cY = iW
	goto an
ap:
	m.StepsLeft = b - 1
	Fn5269(m, I, ap, 2, bs)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e = cc
		f = 13
		goto a
	}
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	goto at
au:
	i2 = m.G1
	if i2 == 2 {
		goto cT
	}
	ce = 25296024
	br = g
cU:
	i9 = m.G1
	if i9 == 2 {
		goto cV
	}
	c0 = 0
cW:
	jg = m.G1
	if jg == 0 {
		goto cX
	}
cY:
	ji = m.G1
	c2 = 0
	if base.B2i32(ji == c2)|base.B2i32(c0 == c2) != 0 {
		goto cZ
	}
c0:
	jk = m.G1
	if jk == 0 {
		goto c1
	}
c2:
	ju = m.G1
	if ju == 1 {
		e = cd
		f = 14
		goto a
	}
	goto av
cT:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 8
	i6 = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	i8 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	ce = i7
	br = i8
	goto cU
c3:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ce
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = br
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	goto c2
cV:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	c0 = jf
	goto cW
cX:
	jh = m.G0
	c1 = jh - 16
	m.G0 = c1
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = br
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn5127(m, ce, br)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto c3
	}
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto b
az:
	c4 = I + 84
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if c5&1 != 0 {
		goto c4
	}
c5:
	jz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = jz
	goto aA
c4:
	jy = c5 & 254
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(jy)
	goto c5
aC:
	m.G0 = g + 16
	m.StepsLeft = b
	return c7
}
func Fn5403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cf, cg, ch, ci, cj, w, ck, cl, cm, cn, co, cp, i, e, bg int32
	var bh, av, aw, cq, cr, cs, ct, cu, cv, cw, g, cx, cy, bi, c, O int32
	var cz, cA, cB, P, j, h, cC, ax, bj, ay, az, Q, cD, bk, cE, cF int32
	var bl, aA, d, cG, R, cH, S, cI, cJ, cK, cL, cM, aB, cN, cO, cP int32
	var C, bm, bn, cQ, cR, cS, cT, cU, cV, cW, D, cX, cY, bo, bp, s int32
	var bq, E, cZ, c0, c1, br, c2, c3, aC, c4, T, c5, F, c6, c7, bs int32
	var c8, U, c9, bt, da, V, db, dc, dd, aD, de, aE, df, dg, dh, W int32
	var X, Y, di, dj, dk, dl, dm, dn, aF, do, dp, dq, bu, bv, dr, aG int32
	var ds, aH, dt, du, dv, dw, dx, aI, dy, dz, dA, f, bw, bx, dB, dC int32
	var dD, dE, dF, dG, dH, G, dI, dJ, by, Z, x, dK, dL, dM, H, dN int32
	var bz, dO, bA, dP, dQ, aJ, dR, I, dS, bB, dT, bC, dU, aK, dV, aa int32
	var dW, dX, dY, bD, dZ, d0, bE, ab, bF, d1, d2, d3, bG, d4, ac, ad int32
	var ae, d5, d6, d7, d8, d9, ea, aL, eb, ec, ed, bH, ee, af, ef, ag int32
	var eg, aM, bI, eh, ei, bJ, ah, t, u, ej, bK, ek, el, em, en, eo int32
	var bL, ep, eq, ai, bM, er, aN, es, et, eu, ev, ew, ex, ey, ez, bN int32
	var eA, eB, aO, eC, bO, eD, eE, aP, eF, eG, eH, eI, eJ, eK, bP, eL int32
	var eM, eN, bQ, eO, aj, eP, eQ, y, eR, eS, eT, ak, eU, bR, v, bS int32
	var al, aQ, eV, eW, J, eX, aR, eY, eZ, e0, e1, e2, am, e3, e4, e5 int32
	var e6, K, an, aS, ao, e7, e8, e9, fa, fb, fc, fd, ap, fe, bT, ff int32
	var fg, aq, fh, fi, bU, fj, aT, fk, fl, fm, bV, fn, aU, aV, aW, fo int32
	var fp, fq, fr, fs, ft, ar, fu, fv, fw, bW, fx, k, fy, bX, bY, fz int32
	var fA, bZ, b0, b1, fB, fC, b2, aX, z, A, fD, fE, fF, L, fG, aY int32
	var aZ, a0, a1, fH, b3, fI, b4, b5, b6, b7, b8, fJ, b9, a2, a3, a4 int32
	var a5, as, fK, at, a6, a7, a8, a9, fL, ca, fM, fN, fO, fP, fQ, ba int32
	var fR, fS, fT, au, bb, bc, fU, fV, fW, fX, fY, fZ, f0, bd, f1, cb int32
	var f2, f3, be, f4, cc, f5, f6, cd, ce, f7, f8, f9, ga, gb, gc, bf int32
	var gd, ge, gf, gg, gh, l, n, o, p, q, r, gi, gj, gk, gl, gm int32
	var gn, B, gp, gq, gr int32
	N = 0
	cf = m.G1
	if cf == 2 {
		goto q
	}
	i = l0
	e = l1
	bg = l2
	bh = N
	av = N
	aw = N
r:
	cq = m.G1
	if cq == 2 {
		goto s
	}
	g = N
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	c = bg
	O = bh
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	P = O
	j = av
	h = aw
x:
	cC = m.G1
	if cC == 0 {
		goto y
	}
	az = i
	Q = P
z:
	cD = m.G1
	bk = 0
	if base.B2i32(cD == bk)|base.B2i32(g == bk) != 0 {
		goto A
	}
	bl = Q
B:
	aA = az
	d = bl
e:
	cG = m.G1
	if cG != 0 {
		goto C
	}
	R = c + 28
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	aG = R
F:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	af = aG
H:
	ef = m.G1
	if ef != 0 {
		goto I
	}
	ag = base.B2i32(d&16 == 0)
J:
	eg = m.G1
	if eg == 0 {
		goto K
	}
	ah = af
	t = ag
	u = j
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	aj = ah
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	y = h
P:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	ak = aj
R:
	eU = m.G1
	if eU == 0 {
		goto S
	}
	v = ak
	bS = t
	al = u
	aQ = y
T:
	eV = m.G1
	if eV == 0 {
		goto U
	}
	J = bS
V:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	k = aQ
X:
	fy = m.G1
	if fy == 0 {
		goto Y
	}
	aX = v
	z = J
	A = al
Z:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	L = aX
ab:
	fG = m.G1
	if fG == 0 {
		goto ac
	}
	aY = L
	aZ = z
	a0 = A
	a1 = k
f:
	fH = m.G1
	if fH == 0 {
		goto ad
	}
	b4 = aY
ae:
	b5 = b4
	b6 = aZ
	b7 = a0
	b8 = a1
af:
	fJ = m.G1
	if fJ != 0 {
		goto ag
	}
	b9 = 0
ah:
	a2 = b5
	a3 = b6
	a4 = b7
	a5 = b8
	as = b9
g:
	fK = m.G1
	if fK == 0 {
		goto ai
	}
	at = a2
	a6 = a3
	a7 = as
	a8 = a4
	a9 = a5
h:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	gh = m.G1
	if gh == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	co = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = ck
	e = cp
	bg = cl
	bh = cm
	av = cn
	aw = co
	goto r
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = r
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 24
	m.StepsLeft = b
	return 0
s:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	g = cw
	goto t
u:
	cy = m.G0
	bi = cy - 32
	m.G0 = bi
	c = bi
	O = base.B2i32(i < 2)
	goto v
w:
	if O != 0 {
		at = i
		a6 = e
		a7 = O
		a8 = av
		a9 = aw
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	P = 0
	j = cB
	h = base.B2i32(i == 2)
	goto x
y:
	if h != 0 {
		aA = i
		d = P
		goto e
	}
	if i != 3 {
		at = i
		a6 = e
		a7 = P
		a8 = j
		a9 = h
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bj = 0
	ay = base.B2i32(ax&1 == bj)
	if ay != bj {
		az = ay
		Q = ax
		goto z
	}
	aA = ay
	d = ax >> 1
	goto e
A:
	m.StepsLeft = b - 1
	cE = Fn7484(m, Q)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = az
		n = e
		o = Q
		p = j
		q = h
		r = 0
		goto a
	}
	bl = cE
	goto B
C:
	R = aA
	goto D
E:
	S = 0
	cI = m.G1
	if cI == 2 {
		goto am
	}
	C = R
	bm = S
	bn = S
an:
	cQ = m.G1
	if cQ == 2 {
		goto ao
	}
	D = S
ap:
	cX = m.G1
	if cX == 0 {
		goto aq
	}
	s = bm
	bq = S
	E = bn
ar:
	cZ = m.G1
	if cZ == 0 {
		goto as
	}
at:
	c1 = m.G1
	br = 0
	if base.B2i32(c1 == br)|base.B2i32(D == br) != 0 {
		goto au
	}
	aC = s
av:
	c4 = m.G1
	if c4 == 0 {
		goto aw
	}
ax:
	T = aC
ay:
	c5 = m.G1
	if c5 != 0 {
		goto az
	}
	F = E + 12
aA:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(D == 1) != 0 {
		goto aB
	}
	U = T
aC:
	c9 = m.G1
	if c9 == 0 {
		goto aD
	}
	V = U
aE:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(D == 2) != 0 {
		goto aF
	}
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
	aD = V
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	aE = aD
aK:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(D == 3) != 0 {
		goto aL
	}
aM:
	dh = m.G1
	if dh == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bv = 1
	dr = m.G1
	if dr == bv {
		l = R
		n = e
		o = d
		p = j
		q = h
		r = bv
		goto a
	}
	aG = bu
	goto F
am:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	cO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	C = cN
	bm = cO
	bn = cP
	goto an
b:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = Y
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = W
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = E
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	bu = 0
	goto i
ao:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	D = cW
	goto ap
aq:
	cY = m.G0
	bo = cY - 16
	m.G0 = bo
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	s = bp
	bq = base.B2i32(bp == 0)
	E = bo
	goto ar
as:
	if bq != 0 {
		goto j
	}
	if s&3 != 0 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c0&31 == 5 {
		T = s
		goto ay
	}
j:
	goto at
au:
	m.StepsLeft = b - 1
	c2 = Fn7699(m, s, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		W = C
		X = s
		Y = 0
		goto b
	}
	aC = c2
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	goto ax
az:
	F = C
	goto aA
aB:
	m.StepsLeft = b - 1
	c7 = Fn9659(m, T, F)
	a = m.M
	b = m.StepsLeft
	bs = 1
	c8 = m.G1
	if c8 == bs {
		W = F
		X = T
		Y = bs
		goto b
	}
	U = c7
	goto aC
aD:
	if U != 0 {
		aD = U
		goto aI
	}
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	da = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if da != 0 {
		aE = bt
		goto aK
	}
	V = bt
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5099(m, V, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		W = F
		X = V
		Y = 2
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = E + 16
	bu = aD
	goto i
aL:
	m.StepsLeft = b - 1
	Fn5099(m, aE, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		W = F
		X = aE
		Y = 3
		goto b
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aH = 0
	dt = m.G1
	if dt == 2 {
		goto aO
	}
	f = j
	bw = aH
	bx = aH
aP:
	dB = m.G1
	if dB == 2 {
		goto aQ
	}
	G = aH
aR:
	dI = m.G1
	if dI == 0 {
		goto aS
	}
	Z = bw
	x = bx
aT:
	dK = m.G1
	if dK == 0 {
		goto aU
	}
	H = Z
aV:
	dN = m.G1
	if H != 0 {
		goto aW
	}
	bz = 1
aX:
	if bz != 0 {
		goto aY
	}
	I = H
aZ:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(G == 1) != 0 {
		goto a0
	}
	aK = f
a1:
	dV = m.G1
	if dV == 0 {
		goto a2
	}
	aa = aK
a3:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(G == 2) != 0 {
		goto a4
	}
	bD = aa
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	bE = bD
a7:
	ab = bE
	bF = I
a8:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(G == 3) != 0 {
		goto a9
	}
	bG = ab
ba:
	d4 = m.G1
	if d4 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ee = m.G1
	if ee == 1 {
		l = aG
		n = e
		o = d
		p = j
		q = h
		r = 2
		goto a
	}
	af = bH
	goto H
aO:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aI)))
	dz = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	f = dy
	bw = dA
	bx = dz
	goto aP
c:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ae
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ac
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = x
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	bH = 0
	goto k
aQ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	G = dH
	goto aR
aS:
	dJ = m.G0
	by = dJ - 16
	m.G0 = by
	Z = base.B2i32(f == 0)
	x = by
	goto aT
aU:
	if Z != 0 {
		goto l
	}
	if f&3 != 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if dL&31 == 5 {
		ab = f
		bF = Z
		goto a8
	}
l:
	dM = *(*int32)(unsafe.Add(a, _consts[48]))
	H = dM
	goto aV
aW:
	bz = dN
	goto aX
aY:
	dO = m.G1
	bA = 0
	if base.B2i32(dO == bA)|base.B2i32(G == bA) != 0 {
		goto bc
	}
	aJ = H
bd:
	dR = m.G1
	if dR == 0 {
		goto be
	}
bf:
	I = aJ
	goto aZ
bc:
	m.StepsLeft = b - 1
	dP = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		ac = f
		ad = H
		ae = 0
		goto c
	}
	aJ = dP
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[48])) = aJ
	goto bf
a0:
	bB = 0
	m.StepsLeft = b - 1
	dT = Fn11096(m, f, I, bB, bB, f)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dU = m.G1
	if dU == bC {
		ac = f
		ad = I
		ae = bC
		goto c
	}
	aK = dT
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aK
	aa = x + 12
	goto a3
a4:
	m.StepsLeft = b - 1
	dX = Fn9649(m, aa)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		ac = aa
		ad = I
		ae = 2
		goto c
	}
	bD = dX
	goto a5
a6:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bE = d0
	goto a7
a9:
	m.StepsLeft = b - 1
	d2 = Fn5460(m, ab)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		ac = ab
		ad = bF
		ae = 3
		goto c
	}
	bG = d2
	goto ba
bb:
	m.G0 = x + 16
	bH = bG
	goto k
I:
	ag = e
	goto J
K:
	if ag != 0 {
		v = af
		bS = ag
		al = j
		aQ = h
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = aM + 16
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	if eh&32 != 0 {
		goto bg
	}
	bJ = bI
bh:
	ah = aM
	t = bJ
	u = c + 12
	goto L
bg:
	ei = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = ei
	goto bh
M:
	bK = 0
	ek = m.G1
	if ek == 2 {
		goto bi
	}
	ai = ah
	bM = bK
bj:
	er = m.G1
	if er != 0 {
		goto bk
	}
	aN = 0
bl:
	es = m.G1
	et = m.G1
	if et == 2 {
		goto bm
	}
	bN = bK
bn:
	if base.B2i32(es == 0)|base.B2i32(bN == 0) != 0 {
		goto bo
	}
	aO = ai
bp:
	eC = m.G1
	if eC == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eO = m.G1
	if eO == 1 {
		l = ah
		n = t
		o = d
		p = u
		q = h
		r = 3
		goto a
	}
	aj = bQ
	goto N
br:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aN
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bQ = 0
	goto m
bi:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bL)))
	eq = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ai = ep
	bM = eq
	goto bj
bk:
	aN = bM
	goto bl
bm:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bN = ez
	goto bn
bo:
	m.StepsLeft = b - 1
	eA = Fn4623(m, ai)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto br
	}
	aO = eA
	goto bp
bq:
	if aO < 0 {
		aP = aN
		goto n
	}
	bO = aO & 16777215
	eD = *(*int32)(unsafe.Add(a, _consts[5]))
	if eD <= bO {
		aP = 0
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[6])))
	aP = eE
n:
	bQ = aP
	goto m
O:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = eQ
	goto P
Q:
	m.StepsLeft = b - 1
	eS = Fn5374(m, t, d, 2677, u, aj, y)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		l = aj
		n = t
		o = d
		p = u
		q = y
		r = 4
		goto a
	}
	ak = eS
	goto R
S:
	bR = base.B2i32(ak <= 0)
	if ak <= 0 {
		aY = bR
		aZ = t
		a0 = u
		a1 = y
		goto f
	}
	a2 = bR
	a3 = t
	a4 = u
	a5 = y
	as = 6
	goto g
U:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = eW
	goto V
W:
	aR = 0
	eY = m.G1
	if eY == 2 {
		goto bs
	}
	K = J
	an = v
	aS = aR
	ao = aR
bt:
	e7 = m.G1
	if e7 == 2 {
		goto bu
	}
	ap = aR
bv:
	fe = m.G1
	bT = 0
	if base.B2i32(fe == bT)|base.B2i32(ap == bT) != 0 {
		goto bw
	}
	aq = aS
bx:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(ap == 1) != 0 {
		goto by
	}
	aT = ao
bz:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(ap == 2) != 0 {
		goto bA
	}
	bV = K
bB:
	fn = m.G1
	if fn == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fx = m.G1
	if fx == 1 {
		l = v
		n = J
		o = d
		p = al
		q = aQ
		r = 5
		goto a
	}
	k = bW
	goto X
bs:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 16
	e2 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(am)))
	e4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	K = e3
	an = e6
	aS = e4
	ao = e5
	goto bt
d:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = aW
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = K
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aV
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 16
	bW = 0
	goto o
bu:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	ap = fd
	goto bv
bw:
	m.StepsLeft = b - 1
	ff = Fn4623(m, K)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		aU = aS
		aV = ao
		aW = 0
		goto d
	}
	aq = ff
	goto bx
by:
	m.StepsLeft = b - 1
	fi = Fn4623(m, an)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fj = m.G1
	if fj == bU {
		aU = aq
		aV = ao
		aW = bU
		goto d
	}
	aT = fi
	goto bz
bA:
	m.StepsLeft = b - 1
	fl = Fn4660(m, K, an, aq, aT)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		aU = aq
		aV = aT
		aW = 2
		goto d
	}
	bV = fl
	goto bB
bC:
	bW = bV
	goto o
Y:
	if k == 0 {
		b5 = v
		b6 = J
		b7 = al
		b8 = k
		goto af
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bY = bX + 16
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	if fz&32 != 0 {
		goto bD
	}
	bZ = bY
bE:
	b0 = v + 16
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	fB = base.B2i32(b1&32 == 0)
	if b1&32 == 0 {
		goto bF
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = fC
bG:
	aX = fB
	z = bZ
	A = b2
	goto Z
bD:
	fA = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = fA
	goto bE
bF:
	b2 = b0
	goto bG
aa:
	m.StepsLeft = b - 1
	fE = Fn5417(m, z, k, A, d)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		l = aX
		n = z
		o = d
		p = A
		q = k
		r = 6
		goto a
	}
	L = fE
	goto ab
ac:
	if L != 0 {
		aY = L
		aZ = z
		a0 = A
		a1 = k
		goto f
	}
	a2 = L
	a3 = z
	a4 = A
	a5 = k
	as = 6
	goto g
ad:
	b3 = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	fI = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = fI
	goto ae
ag:
	b9 = d
	goto ah
ai:
	m.G0 = c + 32
	m.StepsLeft = b
	return as
aj:
	ca = 2
	fM = m.G1
	if fM == ca {
		goto bH
	}
	au = at
	bb = ca
	bc = 3
bI:
	fU = m.G1
	if fU == 2 {
		goto bJ
	}
	bd = 0
bK:
	f1 = m.G1
	cb = 0
	if base.B2i32(f1 == cb)|base.B2i32(bd == cb) != 0 {
		goto bL
	}
	be = au
bM:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(bd == 1) != 0 {
		goto bN
	}
bO:
	f6 = m.G1
	if f6 == 0 {
		goto bP
	}
bQ:
	gg = m.G1
	if gg == 1 {
		l = at
		n = a6
		o = a7
		p = a8
		q = a9
		r = 7
		goto a
	}
	goto ak
bH:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(ba)))
	fS = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	au = fR
	bb = fS
	bc = fT
	goto bI
p:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ce
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 12
	goto bQ
bJ:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bd = f0
	goto bK
bL:
	m.StepsLeft = b - 1
	f2 = Fn10881(m, au, bb, bc)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		cd = au
		ce = 0
		goto p
	}
	be = f2
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5273(m, be)
	a = m.M
	b = m.StepsLeft
	cc = 1
	f5 = m.G1
	if f5 == cc {
		cd = be
		ce = cc
		goto p
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, dC, dD, dE, dF, dG, J, dH, dI, dJ, dK, dL, c, t, b6, b7 int32
	var b8, dM, dN, dO, dP, dQ, dR, dS, d, dT, dU, b9, dV, ca, a1, cb int32
	var dW, dX, dY, p, ah, e, dZ, d0, cc, a2, cd, d1, d2, ai, d3, ce int32
	var aj, d4, d5, d6, d7, d8, ak, d9, ea, eb, ec, l, u, K, cf, ed int32
	var ee, ef, eg, eh, ei, ej, a3, ek, v, el, em, cg, ch, ci, al, am int32
	var en, a4, cj, eo, ck, ep, eq, er, cl, es, cm, an, ao, et, eu, a5 int32
	var ev, cn, ew, ex, co, cp, cq, cr, ey, ez, eA, eB, eC, eD, ap, eE int32
	var eF, eG, cs, eH, aq, eI, ct, ar, L, eJ, cu, as, at, au, eK, av int32
	var eL, eM, eN, eO, eP, N, eQ, eR, eS, eT, eU, O, w, cv, cw, a6 int32
	var eV, eW, eX, eY, eZ, e0, e1, aw, e2, e3, cx, e4, e5, a7, n, e6 int32
	var ax, e7, cy, e8, e9, ay, fa, fb, az, fc, fd, cz, fe, a8, ff, fg int32
	var fh, a9, ba, bb, fi, cA, fj, fk, fl, bc, bd, be, bf, bg, fm, fn int32
	var fo, fp, fq, fr, P, fs, ft, fu, cB, fv, fw, bh, aA, bi, fx, cC int32
	var cD, x, cE, bj, fy, cF, cG, cH, fz, fA, aB, fB, cI, y, fC, Q int32
	var fD, fE, fF, fG, fH, aC, fI, fJ, fK, fL, cJ, cK, aD, cL, fM, fN int32
	var fO, fP, fQ, fR, fS, z, fT, cM, cN, bk, fU, aE, A, bl, fV, cO int32
	var fW, cP, fX, fY, R, fZ, f0, cQ, f1, bm, f2, cR, f3, bn, B, f4 int32
	var cS, f5, f6, cT, f7, bo, S, f8, f9, ga, q, gb, gc, gd, ge, gf int32
	var gg, gh, bp, gi, T, U, V, gj, gk, gl, gm, gn, gp, aF, gq, gr int32
	var gs, cU, gt, aG, gu, C, gv, gw, gx, gy, gz, D, gA, gB, gC, gD int32
	var gE, gF, r, cV, cW, cX, aH, bq, gG, gH, gI, gJ, gK, gL, gM, W int32
	var gN, gO, br, gP, cY, aI, aJ, bs, gQ, cZ, gR, gS, k, gT, c0, bt int32
	var gU, gV, c1, gW, X, gX, gY, gZ, c2, c3, aK, c4, c5, g0, g1, g2 int32
	var c6, bu, g3, g4, g5, g6, g7, aL, aM, aN, aO, g8, g9, ha, hb, hc int32
	var hd, E, he, hf, hg, c7, hh, F, c8, hi, aP, hj, hk, hl, aQ, hm int32
	var c9, Y, Z, hn, bv, ho, hp, hq, hr, hs, G, ht, hu, hv, hw, hx int32
	var hy, bw, bx, by, aR, da, db, hz, hA, hB, hC, hD, hE, hF, dc, hG int32
	var hH, bz, dd, bA, bB, hI, de, hJ, hK, df, hL, hM, hN, hO, hP, hQ int32
	var hR, H, hS, hT, hU, dg, hV, bC, hW, bD, bE, bF, bG, hX, aa, hY int32
	var hZ, h0, h1, h2, ab, h3, h4, h5, h6, h7, ac, I, dh, di, bH, h8 int32
	var h9, ia, ib, ic, id, ie, aS, ig, ih, dj, ii, ij, bI, o, ik, aT int32
	var il, dk, im, in, aU, io, ip, aV, iq, ir, dl, is, bJ, it, iu, iv int32
	var bK, bL, bM, iw, dm, ix, iy, iz, bN, bO, bP, bQ, bR, iA, iB, iC int32
	var iD, iE, iF, ad, iG, iH, iI, iJ, s, bS, bT, ae, iK, dn, iL, iM int32
	var do, aW, aX, iN, iO, iP, aY, iQ, dp, dq, dr, ds, bU, dt, iR, du int32
	var bV, bW, bX, iS, iT, aZ, iU, iV, iW, bY, dv, dw, dx, iX, iY, bZ int32
	var iZ, i0, i1, i2, i3, i4, b0, i5, i6, i7, a0, b1, b2, i8, i9, ja int32
	var jb, jc, jd, je, b3, jf, dy, jg, jh, b4, ji, dz, jj, jk, dA, dB int32
	var jl, jm, jn, jo, jp, jq, b5, jr, js, jt, ju, jv, f, g, h, i int32
	var j, jw, jx, jy, jz, jA, jB, af, jC, jD, jE int32
	_, _, _, _ = fj, gc, gf, ix
	ag = 0
	dC = m.G1
	if dC == 2 {
		goto u
	}
	c = l0
	t = l1
	b6 = ag
	b7 = ag
	b8 = ag
v:
	dM = m.G1
	if dM == 2 {
		goto w
	}
	d = ag
x:
	dT = m.G1
	if dT == 0 {
		goto y
	}
	p = b6
	ah = b7
	e = b8
z:
	dZ = m.G1
	if dZ == 0 {
		goto A
	}
	ai = ah
B:
	d3 = m.G1
	ce = 0
	if base.B2i32(d3 == ce)|base.B2i32(d == ce) != 0 {
		goto C
	}
	aq = ai
D:
	eI = m.G1
	if eI == 0 {
		goto E
	}
	as = t
	at = p
	au = aq
F:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	fw = m.G1
	if fw == 0 {
		s = c
		bS = as
		bT = at
		ae = au
		goto g
	}
	bh = as
	aA = at
	bi = au
I:
	fx = m.G1
	if fx == 0 {
		goto J
	}
	cD = aA
K:
	x = bh
	cE = cD
	bj = bi
L:
	fy = m.G1
	if fy == 0 {
		goto M
	}
	y = cE
N:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	aG = bj
P:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	F = aG
R:
	if y != 2 {
		goto S
	}
	c8 = 0
T:
	hi = m.G1
	if hi != 0 {
		goto U
	}
	aP = c8
V:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(d == 4) != 0 {
		goto W
	}
	aQ = aP
X:
	hm = m.G1
	if hm == 0 {
		goto Y
	}
	Y = c
	Z = x
Z:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	bC = aQ
ab:
	hW = m.G1
	if hW == 0 {
		dr = Y
		ds = Z
		bU = bC
		dt = F
		goto ac
	}
	bD = Y
	bE = Z
	bF = bC
	bG = F
ad:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	s = bD
	bS = bE
	bT = bF
	ae = bG
g:
	iK = m.G1
	if iK == 0 {
		goto ag
	}
	aW = bS
	aX = bT
ah:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	aY = aW
aj:
	iQ = m.G1
	if iQ == 0 {
		goto ak
	}
	dq = aY
al:
	dr = s
	ds = dq
	bU = aX
	dt = ae
ac:
	iR = m.G1
	if iR == 0 {
		goto am
	}
	du = dr
	bV = ds
	bW = bU
	bX = dt
an:
	iS = m.G1
	if iS == 0 {
		goto ao
	}
	aZ = du
ap:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 8) != 0 {
		goto aq
	}
ar:
	iW = m.G1
	if iW == 0 {
		goto as
	}
	bY = aZ
	dv = bV
	dw = bW
	dx = bX
at:
	iX = m.G1
	if iX == 0 {
		goto au
	}
	bZ = dv
av:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(d == 9) != 0 {
		goto aw
	}
ax:
	jv = m.G1
	if jv == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 20
	dG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(J)))
	dI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = dH
	t = dL
	b6 = dI
	b7 = dJ
	b8 = dK
	goto v
a:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = j
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = e
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 20
	m.StepsLeft = b
	return 0
w:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	d = dS
	goto x
y:
	dU = m.G0
	b9 = dU - 32
	m.G0 = b9
	dV = m.G0
	ca = 16
	a1 = dV - ca
	m.G0 = a1
	m.StepsLeft = b - 1
	cb = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cb
	dW = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	dX = Fn10862(m, dW)
	a = m.M
	b = m.StepsLeft
	m.G0 = a1 + ca
	dY = *(*int32)(unsafe.Add(a, _consts[49]))
	p = base.B2i32(dX != 0)
	ah = base.B2i32(dY <= 0)
	e = b9
	goto z
A:
	if ah != 0 {
		bh = t
		aA = p
		bi = ah
		goto I
	}
	d0 = m.G0
	cc = 16
	a2 = d0 - cc
	m.G0 = a2
	m.StepsLeft = b - 1
	cd = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cd
	d1 = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+8)))
	m.G0 = a2 + cc
	ai = d2
	goto B
C:
	aj = 0
	d4 = m.G1
	if d4 == 2 {
		goto az
	}
	l = ai
	u = 27882336
	K = aj
	cf = aj
aA:
	ed = m.G1
	if ed == 2 {
		goto aB
	}
	a3 = aj
aC:
	ek = m.G1
	if ek != 0 {
		goto aD
	}
	v = base.B2i32(l == 0)
aE:
	el = m.G1
	if el == 0 {
		goto aF
	}
	ci = aj
	al = K
	am = v
aG:
	en = m.G1
	if en == 0 {
		goto aH
	}
aI:
	eo = m.G1
	ck = 0
	if base.B2i32(eo == ck)|base.B2i32(a3 == ck) != 0 {
		goto aJ
	}
aK:
	eq = m.G1
	if eq == 0 {
		goto aL
	}
aM:
	er = m.G1
	if er == 0 {
		goto aN
	}
	an = al
	ao = am
d:
	et = m.G1
	if et == 0 {
		goto aO
	}
	a5 = u
aP:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(a3 == 1) != 0 {
		goto aQ
	}
aR:
	ex = m.G1
	if ex == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eH = m.G1
	if eH == 1 {
		f = c
		g = t
		h = p
		i = ai
		j = 0
		goto a
	}
	aq = cs
	goto D
az:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	ea = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	l = d9
	u = ea
	K = ec
	cf = eb
	goto aA
i:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = cr
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = l
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cp
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	cs = 0
	goto h
aB:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	a3 = ej
	goto aC
aD:
	v = cf
	goto aE
aF:
	if v != 0 {
		an = K
		ao = v
		goto d
	}
	if l&3 != 0 {
		an = K
		ao = v
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if em&31 != 12 {
		an = K
		ao = v
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ch = cg & -2
	ci = ch
	al = cg
	am = ch
	goto aG
aH:
	a4 = ci
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == a4 {
		goto aM
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a4+52)))
	if cj != 0 {
		a4 = cj
		goto aT
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5139(m, am, u)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		co = u
		cp = al
		cq = am
		cr = 0
		goto i
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cl = l + 20
	if al&1 != 0 {
		goto aU
	}
	es = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = es
aV:
	cs = cm
	goto h
aU:
	cm = cl
	goto aV
aO:
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = eu
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5140(m, l, a5)
	a = m.M
	b = m.StepsLeft
	cn = 1
	ew = m.G1
	if ew == cn {
		co = a5
		cp = an
		cq = ao
		cr = cn
		goto i
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ct = *(*int32)(unsafe.Add(a, _consts[50]))
	ar = base.B2i32(ct != aq)
	if ct != aq {
		du = c
		bV = t
		bW = p
		bX = ar
		goto an
	}
	if p != 0 {
		x = t
		cE = p
		bj = ar
		goto L
	}
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	eJ = base.B2i32(L == 2)
	if L == 2 {
		bD = c
		bE = eJ
		bF = L
		bG = ar
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	cu = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cu
	as = cu
	at = L
	au = ar
	goto F
G:
	av = 0
	eL = m.G1
	if eL == 2 {
		goto aW
	}
	O = 25264750
	w = e
	cv = av
	cw = av
	a6 = av
aX:
	eV = m.G1
	if eV == 2 {
		goto aY
	}
	aw = av
aZ:
	e2 = m.G1
	if e2 == 0 {
		goto a0
	}
	a7 = cv
	n = cw
a1:
	e6 = m.G1
	if e6 == 0 {
		goto a2
	}
	ax = a7
a3:
	e7 = m.G1
	cy = 0
	if base.B2i32(e7 == cy)|base.B2i32(aw == cy) != 0 {
		goto a4
	}
	ay = ax
a5:
	fa = m.G1
	if fa == 0 {
		goto a6
	}
	az = a6
a7:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aw == 1) != 0 {
		goto a8
	}
	a8 = w
a9:
	ff = m.G1
	if ff == 0 {
		goto ba
	}
	a9 = O
	ba = a8
	bb = ay
bb:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(aw == 2) != 0 {
		goto bc
	}
j:
	fl = m.G1
	if fl == 0 {
		goto bd
	}
k:
	cB = 1
	fv = m.G1
	if fv == cB {
		f = c
		g = as
		h = at
		i = au
		j = cB
		goto a
	}
	goto H
aW:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 20
	eP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(N)))
	eR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = eQ
	w = eU
	cv = eR
	cw = eS
	a6 = eT
	goto aX
e:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bg
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bf
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	goto k
aY:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aw = e1
	goto aZ
a0:
	e3 = m.G0
	cx = e3 - 16
	m.G0 = cx
	m.StepsLeft = b - 1
	e4 = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	a7 = base.B2i32(e5 == 2)
	n = cx
	goto a1
a2:
	if a7 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	ax = n + 8
	goto a3
a4:
	m.StepsLeft = b - 1
	e8 = Fn11179(m, ax)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		bc = O
		bd = w
		be = ax
		bf = a6
		bg = 0
		goto e
	}
	ay = e8
	goto a5
a6:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = fb
	goto a7
a8:
	m.StepsLeft = b - 1
	fd = Fn5107(m, 0, ay, az, O, w)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fe = m.G1
	if fe == cz {
		bc = O
		bd = w
		be = ay
		bf = az
		bg = cz
		goto e
	}
	a8 = fd
	goto a9
ba:
	fg = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a8
	fh = *(*int32)(unsafe.Add(a, _consts[54]))
	a9 = fg
	ba = fh
	bb = n + 12
	goto bb
bc:
	cA = 1
	m.StepsLeft = b - 1
	fj = Fn11034(m, a9, ba, cA, bb)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == cA {
		bc = a9
		bd = ba
		be = bb
		bf = az
		bg = 2
		goto e
	}
	goto j
bd:
	m.G0 = n + 16
	goto k
J:
	cC = base.B2i32(aA == 0)
	if aA == 0 {
		s = c
		bS = bh
		bT = cC
		ae = bi
		goto g
	}
	cD = cC
	goto K
M:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[55]))
	if cG < cF {
		aB = cF
		goto l
	}
	cH = cG & 16777215
	fz = *(*int32)(unsafe.Add(a, _consts[5]))
	if fz <= cH {
		aB = 0
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cH<<4)+uint32(_consts[6])))
	aB = fA
l:
	if aB == 0 {
		goto be
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aB+68)))
	cI = fB & 16777215
bf:
	y = cI
	goto N
be:
	cI = 0
	goto bf
O:
	Q = 0
	fD = m.G1
	if fD == 2 {
		goto bg
	}
	cJ = Q
	cK = Q
	aD = Q
	cL = Q
bh:
	fM = m.G1
	if fM == 2 {
		goto bi
	}
	z = Q
bj:
	fT = m.G1
	if fT == 0 {
		goto bk
	}
	aE = cJ
	A = cK
	bl = cL
bl:
	fV = m.G1
	if A != 0 {
		goto bm
	}
	cO = 1
bn:
	if cO != 0 {
		goto bo
	}
	cR = aE
bp:
	f3 = m.G1
	if f3 == 0 {
		goto bq
	}
	bo = cR
	S = aD
br:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(z == 2) != 0 {
		goto bs
	}
	q = bo
bt:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(z == 3) != 0 {
		goto bu
	}
bv:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(z == 4) != 0 {
		goto bw
	}
bx:
	gh = m.G1
	if gh == 0 {
		goto by
	}
bz:
	bp = q
m:
	gi = m.G1
	if gi == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gt = m.G1
	if gt == 1 {
		f = c
		g = x
		h = y
		i = bj
		j = 2
		goto a
	}
	aG = cU
	goto P
bg:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(aC)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cJ = fI
	cK = fL
	aD = fJ
	cL = fK
	goto bh
b:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = V
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = T
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bl
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	cU = 0
	goto n
bi:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	z = fS
	goto bj
bk:
	cM = m.G0
	cN = 4096
	bk = cM - cN
	m.G0 = bk
	m.StepsLeft = b - 1
	fU = Fn12583(m, bk, cN)
	a = m.M
	b = m.StepsLeft
	aE = cM
	A = fU
	bl = bk
	goto bl
bm:
	cO = fV
	goto bn
bo:
	fW = m.G1
	cP = 0
	if base.B2i32(fW == cP)|base.B2i32(z == cP) != 0 {
		goto bB
	}
	R = aE
bC:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(z == 1) != 0 {
		goto bD
	}
	bm = R
bE:
	f2 = m.G1
	if f2 == 0 {
		bp = bm
		goto m
	}
	cR = bm
	goto bp
bB:
	m.StepsLeft = b - 1
	fX = Fn10616(m)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		T = aE
		U = aD
		V = 0
		goto b
	}
	R = fX
	goto bC
bD:
	m.StepsLeft = b - 1
	f0 = Fn5317(m, 2632, R, 2633, R)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	f1 = m.G1
	if f1 == cQ {
		T = R
		U = aD
		V = cQ
		goto b
	}
	bm = f0
	goto bE
bq:
	m.StepsLeft = b - 1
	bn = Fn12754(m, A)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	if B == 0 {
		goto o
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bn != f4 {
		goto o
	}
	cS = B + 16
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if f5&32 != 0 {
		goto bF
	}
	cT = cS
bG:
	m.StepsLeft = b - 1
	f7 = Fn12407(m, cT, A, bn)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		bp = B
		goto m
	}
o:
	bo = B
	S = bn
	goto br
bF:
	f6 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = f6
	goto bG
bs:
	m.StepsLeft = b - 1
	f9 = Fn9576(m, A, S)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		T = bo
		U = S
		V = 2
		goto b
	}
	q = f9
	goto bt
bu:
	m.StepsLeft = b - 1
	gc = Fn9634(m, q)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		T = q
		U = S
		V = 3
		goto b
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	gf = Fn8396(m, q)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		T = q
		U = S
		V = 4
		goto b
	}
	goto bx
by:
	*(*int32)(unsafe.Add(a, _consts[56])) = q
	goto bz
bA:
	m.G0 = bl + 4096
	cU = bp
	goto n
Q:
	C = 0
	gv = m.G1
	if gv == 2 {
		goto bH
	}
	r = aG
	cV = C
	cW = C
	cX = C
	aH = C
	bq = C
bI:
	gG = m.G1
	if gG == 2 {
		goto bJ
	}
	W = C
bK:
	gN = m.G1
	if gN == 0 {
		goto bL
	}
	aI = cV
	aJ = cW
	bs = cX
bM:
	gQ = m.G1
	cZ = 0
	if base.B2i32(gQ == cZ)|base.B2i32(W == cZ) != 0 {
		goto bN
	}
	k = aI
bO:
	gT = m.G1
	if gT == 0 {
		goto bP
	}
	bt = aJ
bQ:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(W == 1) != 0 {
		goto bR
	}
	X = aH
bS:
	gX = m.G1
	gY = m.G1
	if gY != 0 {
		goto bT
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(r)))
	c2 = 127
	c3 = int32(uint32(gZ)>>22) & c2
	aK = c3
	c4 = base.B2i32(c3 != c2)
bU:
	if c4 != 0 {
		goto bV
	}
	c5 = 1
bW:
	if c5 != 0 {
		goto bX
	}
	bu = aK
bY:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(W == 3) != 0 {
		goto bZ
	}
b0:
	g5 = m.G1
	if g5 == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		f = c
		g = x
		h = y
		i = aG
		j = 3
		goto a
	}
	F = c7
	goto R
bH:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 24
	gz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	gB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gE = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	r = gA
	cV = gF
	cW = gB
	cX = gC
	aH = gD
	bq = gE
	goto bI
c:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = aO
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bq
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	c7 = 0
	goto p
bJ:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	W = gM
	goto bK
bL:
	gO = m.G0
	br = gO - 16
	m.G0 = br
	m.StepsLeft = b - 1
	gP = Fn7656(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cY = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cY
	aI = gP
	aJ = cY
	bs = br
	goto bM
bN:
	m.StepsLeft = b - 1
	gR = Fn5664(m, aJ, aI, 8197, 24)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		aL = aI
		aM = aJ
		aN = aH
		aO = 0
		goto c
	}
	k = gR
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	c0 = k + 12
	*(*int64)(unsafe.Add(a, uint32(c0))) = 0
	bt = c0
	goto bQ
bR:
	m.StepsLeft = b - 1
	gV = Fn9559(m, k, r)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gW = m.G1
	if gW == c1 {
		aL = k
		aM = bt
		aN = aH
		aO = c1
		goto c
	}
	X = gV
	goto bS
bT:
	aK = bt
	c4 = bq
	goto bU
bV:
	c5 = gX
	goto bW
bX:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(W == 2) != 0 {
		goto b2
	}
	c6 = aK
b3:
	bu = c6
	goto bY
b2:
	m.StepsLeft = b - 1
	g1 = Fn4623(m, r)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		aL = k
		aM = aK
		aN = X
		aO = 2
		goto c
	}
	c6 = g1
	goto b3
bZ:
	m.StepsLeft = b - 1
	Fn4654(m, X, bu)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		aL = k
		aM = bu
		aN = X
		aO = 3
		goto c
	}
	goto b0
b1:
	g6 = *(*int32)(unsafe.Add(a, uint32(r)))
	g7 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g6&3145728 | g7&-3145729
	m.G0 = bs + 16
	c7 = X
	goto p
S:
	c8 = y
	goto T
U:
	aP = y
	goto V
W:
	m.StepsLeft = b - 1
	hk = Fn4656(m, F, aP)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		f = c
		g = x
		h = aP
		i = F
		j = 4
		goto a
	}
	aQ = hk
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aQ
	c9 = e + 16
	Y = c9
	Z = c9
	goto Z
aa:
	bv = 0
	ho = m.G1
	if ho == 2 {
		goto b4
	}
	bw = 2680
	bx = Y
	by = 2681
	aR = Z
	da = bv
	db = bv
b5:
	hz = m.G1
	if hz == 2 {
		goto b6
	}
	dc = bv
b7:
	hG = m.G1
	if hG == 0 {
		goto b8
	}
	bA = da
	bB = db
b9:
	hI = m.G1
	de = 0
	if base.B2i32(hI == de)|base.B2i32(dc == de) != 0 {
		goto ca
	}
	df = aR
cb:
	hL = m.G1
	if hL == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hV = m.G1
	if hV == 1 {
		f = Y
		g = Z
		h = aQ
		i = F
		j = 5
		goto a
	}
	bC = dg
	goto ab
b4:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 24
	hs = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(G)))
	hu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bw = ht
	bx = hu
	by = hv
	aR = hw
	da = hy
	db = hx
	goto b5
cd:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bA
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 24
	dg = 0
	goto q
b6:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	dc = hF
	goto b7
b8:
	hH = m.G0
	bz = hH - 16
	m.G0 = bz
	m.StepsLeft = b - 1
	dd = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dd
	bA = dd
	bB = bz
	goto b9
ca:
	m.StepsLeft = b - 1
	hJ = Fn5316(m, bA, bw, bx, by, aR)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto cd
	}
	df = hJ
	goto cb
cc:
	m.G0 = bB + 16
	dg = df
	goto q
ae:
	aa = 0
	hY = m.G1
	if hY == 2 {
		goto ce
	}
	ac = 25243835
	I = aa
	dh = aa
	di = aa
	bH = aa
cf:
	h8 = m.G1
	if h8 == 2 {
		goto cg
	}
	aS = aa
ch:
	ig = m.G1
	if ig == 0 {
		goto ci
	}
	bI = dh
	o = di
cj:
	ik = m.G1
	if ik == 0 {
		goto ck
	}
	aT = bI
cl:
	il = m.G1
	dk = 0
	if base.B2i32(il == dk)|base.B2i32(aS == dk) != 0 {
		goto cm
	}
	aU = aT
cn:
	io = m.G1
	if io == 0 {
		goto co
	}
	aV = bH
cp:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aS == 1) != 0 {
		goto cq
	}
	bJ = I
cr:
	it = m.G1
	if it == 0 {
		goto cs
	}
	bK = ac
	bL = bJ
	bM = aU
ct:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(aS == 2) != 0 {
		goto cu
	}
r:
	iz = m.G1
	if iz == 0 {
		goto cv
	}
s:
	iJ = m.G1
	if iJ == 1 {
		f = bD
		g = bE
		h = bF
		i = bG
		j = 6
		goto a
	}
	goto af
ce:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 20
	h2 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	h4 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = h3
	I = h7
	dh = h4
	di = h5
	bH = h6
	goto cf
f:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = bR
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bQ
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 20
	goto s
cg:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	aS = ie
	goto ch
ci:
	ih = m.G0
	dj = ih - 16
	m.G0 = dj
	m.StepsLeft = b - 1
	ii = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	bI = base.B2i32(ij == 2)
	o = dj
	goto cj
ck:
	if bI != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	aT = o + 8
	goto cl
cm:
	m.StepsLeft = b - 1
	im = Fn11179(m, aT)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		bN = ac
		bO = I
		bP = aT
		bQ = bH
		bR = 0
		goto f
	}
	aU = im
	goto cn
co:
	ip = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = ip
	goto cp
cq:
	m.StepsLeft = b - 1
	ir = Fn5107(m, 0, aU, aV, ac, I)
	a = m.M
	b = m.StepsLeft
	dl = 1
	is = m.G1
	if is == dl {
		bN = ac
		bO = I
		bP = aU
		bQ = aV
		bR = dl
		goto f
	}
	bJ = ir
	goto cr
cs:
	iu = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bJ
	iv = *(*int32)(unsafe.Add(a, _consts[54]))
	bK = iu
	bL = iv
	bM = o + 12
	goto ct
cu:
	dm = 1
	m.StepsLeft = b - 1
	ix = Fn11034(m, bK, bL, dm, bM)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == dm {
		bN = bK
		bO = bL
		bP = bM
		bQ = aV
		bR = 2
		goto f
	}
	goto r
cv:
	m.G0 = o + 16
	goto s
ag:
	dn = s + 16
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if iL&32 != 0 {
		goto cw
	}
	do = dn
cx:
	aW = do
	aX = 1
	goto ah
cw:
	iM = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = iM
	goto cx
ai:
	m.StepsLeft = b - 1
	iO = Fn10232(m, 2682, aW, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		f = s
		g = aW
		h = aX
		i = ae
		j = 7
		goto a
	}
	aY = iO
	goto aj
ak:
	dp = base.B2i32(aY < 0)
	if aY < 0 {
		bY = s
		dv = dp
		dw = aX
		dx = ae
		goto at
	}
	dq = dp
	goto al
am:
	m.G0 = e + 32
	m.StepsLeft = b
	return bU
ao:
	iT = *(*int32)(unsafe.Add(a, _consts[57]))
	aZ = iT
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5099(m, aZ, 25243835, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		f = aZ
		g = bV
		h = bW
		i = bX
		j = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	iY = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = iY
	goto av
aw:
	i0 = m.G1
	if i0 == 2 {
		goto cy
	}
	a0 = 25246861
	b1 = bZ
	b2 = bY
cz:
	i8 = m.G1
	if i8 == 2 {
		goto cA
	}
	b3 = 0
cB:
	jf = m.G1
	dy = 0
	if base.B2i32(jf == dy)|base.B2i32(b3 == dy) != 0 {
		goto cC
	}
	b4 = a0
cD:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(b3 == 1) != 0 {
		goto cE
	}
cF:
	jk = m.G1
	if jk == 0 {
		goto cG
	}
cH:
	ju = m.G1
	if ju == 1 {
		f = bY
		g = bZ
		h = dw
		i = dx
		j = 9
		goto a
	}
	goto ax
cy:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 12
	i4 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	i6 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	a0 = i5
	b1 = i6
	b2 = i7
	goto cz
t:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = dB
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dA
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b2
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 12
	goto cH
cA:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	b3 = je
	goto cB
cC:
	m.StepsLeft = b - 1
	jg = Fn5235(m, a0, b1, b2)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		dA = a0
		dB = 0
		goto t
	}
	b4 = jg
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn5273(m, b4)
	a = m.M
	b = m.StepsLeft
	dz = 1
	jj = m.G1
	if jj == dz {
		dA = b4
		dB = dz
		goto t
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5947(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, r, i, j, k, s, t, u, v, w, c, x, l, n int32
	var b, y, z, A, B, C, D, E, F, G, H, o, p, d, I, J int32
	var K, L, N, q, O, e int32
	var P float64
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[58]))
	if g == l0 {
		h = 8
		r = *(*int32)(unsafe.Add(a, _consts[36]))
		i = *(*int32)(unsafe.Add(a, uint32(r+24)))
		if uint32(h) <= uint32(i) {
			j = h
		} else {
			j = i
		}
		k = j
	} else {
		k = 1
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+460)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+372)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+284)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	c = s + (t + (u + (v + w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+504)))
	l = c - x
	if l0 == g {
		n = 28484200
	} else {
		n = 28484204
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0+376))))
	z = base.I32_div_u_s(b, y)
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0+112))))
	B = base.I32_div_u_s(b, A)
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0+24))))
	D = base.I32_div_u_s(b, C)
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0+200))))
	F = base.I32_div_u_s(b, E)
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0+288))))
	H = base.I32_div_u_s(b, G)
	o = (z + (B + D + F + H)) * k
	P = *(*float64)(unsafe.Add(a, _consts[59]))
	p = base.I32_trunc_sat_f64_u(base.F64_mul(P, base.F64_convert_i32_u(c)))
	if uint32(p) < uint32(o) {
		d = o
	} else {
		d = p
	}
	if uint32(l) <= uint32(d) {
		e = f
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(l0+456)))
		J = *(*int32)(unsafe.Add(a, uint32(l0+368)))
		K = *(*int32)(unsafe.Add(a, uint32(l0+280)))
		L = *(*int32)(unsafe.Add(a, uint32(l0+192)))
		N = *(*int32)(unsafe.Add(a, uint32(l0+104)))
		q = I + (J + (K + (L + N)))
		if q == 0 {
			e = f
		} else {
			O = base.I32_div_u_s(q*(l-d), c)
			e = O
		}
	}
	return e
}
func Fn6020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bd, be, bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, c, z, s, t, av, V, aw, ax, W, X, Y, Z, bu int32
	var bv, bw, bx, by, bz, bA, u, bB, bC, ay, az, A, n, i, bD, aa int32
	var bE, aA, aB, aC, o, f, aD, ab, l, aE, ac, bF, aF, bG, B, g int32
	var bH, aG, aH, aI, C, D, j, bI, aJ, aK, bJ, bK, E, bL, ad, p int32
	var v, bM, w, F, bN, ae, bO, bP, aL, bQ, bR, bS, bT, aM, aN, bU int32
	var bV, af, aO, ag, aP, aQ, ah, aR, aS, aT, aU, x, k, q, r, bW int32
	var aV, G, aW, aX, aY, aZ, bX, ai, aj, ak, al, am, an, ao, bY, H int32
	var bZ, b0, b1, b2, b3, b4, I, b5, b6, b7, b8, J, ap, aq, ar, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, a0, a1, ch, ci, a2, cj, ck, cl, cm int32
	var cn, co, cp, K, cq, cr, cs, a3, ct, as, cu, a4, at, a5, a6, a7 int32
	var a8, a9, ba, cv, cw, au, cx, cy, cz, bb, cA, bc, y, cB, L, N int32
	var O, P, Q, R, S, T, U, cC, cD, cE, cF, cG, cH, e, cI, cJ int32
	var cK int32
	h = 0
	bd = m.G1
	if bd == 2 {
		goto e
	}
	c = l0
	z = l1
	s = l2
	t = l3
	av = h
	V = h
	aw = h
	ax = h
	W = h
	X = h
	Y = h
	Z = h
f:
	bu = m.G1
	if bu == 2 {
		goto g
	}
	u = h
h:
	bB = m.G1
	if bB == 0 {
		goto i
	}
	A = av
	n = aw
	i = ax
j:
	bD = m.G1
	if bD == 0 {
		goto k
	}
	aA = A
	aB = V
	aC = W
	o = Z
l:
	f = aA
	aD = aB
	ab = n
	l = aC
	aE = X
	ac = Y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto n
	}
	B = aD
	g = aE
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	C = B
	D = ab
	j = ac
q:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(u == aJ) != 0 {
		goto r
	}
	E = C
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	p = E
	v = D
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	w = p
	F = v
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
	aL = F
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	aM = w
	aN = aL
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	aR = aM
	aS = aN
	aT = g
	aU = j
C:
	x = aR
	k = aS
	q = aT
	r = aU
a:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	aX = f
	aY = x
	aZ = l
E:
	bX = m.G1
	if bX == 0 {
		goto F
	}
	ai = aX
	aj = aY
	ak = k
	al = aZ
	am = q
	an = r
	ao = o
G:
	bY = m.G1
	if bY != 0 {
		goto H
	}
	H = c + 16
I:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(u == 2) != 0 {
		goto J
	}
	as = ai
K:
	cu = m.G1
	if cu == 0 {
		y = as
		goto b
	}
	a4 = H
	at = as
	a5 = aj
	a6 = ak
	a7 = al
	a8 = am
	a9 = an
	ba = ao
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	au = a4
N:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(u == 3) != 0 {
		goto O
	}
P:
	cz = m.G1
	if cz == 0 {
		goto Q
	}
	bb = at
R:
	cA = m.G1
	if cA != 0 {
		goto S
	}
	bc = 0
T:
	y = bc
b:
	cB = m.G1
	if cB == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 48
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
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bi
	z = bt
	s = bj
	t = bk
	av = bl
	V = bm
	aw = bn
	ax = bo
	W = bp
	X = bq
	Y = br
	Z = bs
	goto f
c:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = U
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = T
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 48
	m.StepsLeft = b
	return 0
g:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	u = bA
	goto h
i:
	bC = m.G0
	ay = bC - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	A = az & 32768
	n = az
	i = ay
	goto j
k:
	if A != 0 {
		ai = A
		aj = V
		ak = n
		al = W
		am = X
		an = Y
		ao = Z
		goto G
	}
	aa = 0
	if n&983040 == aa {
		y = aa
		goto b
	}
	bE = base.B2i32(n&15728640 == 0)
	if n&15728640 == 0 {
		y = aa
		goto b
	}
	aA = c + 20
	aB = bE
	aC = 0
	o = c + 16
	goto l
n:
	aF = l + o
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	B = base.B2i32(bG == 0)
	g = aF
	goto o
p:
	if B != 0 {
		x = B
		k = ab
		q = g
		r = ac
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aG
	aH = f + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aI
	C = aI
	D = aG
	j = aH
	goto q
r:
	aK = 0
	m.StepsLeft = b - 1
	bJ = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, C, t, aK)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		L = c
		N = f
		O = C
		P = D
		Q = l
		R = g
		S = j
		T = o
		U = aK
		goto c
	}
	E = bJ
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&32768 != 0 {
		a4 = c
		at = f
		a5 = E
		a6 = ad
		a7 = l
		a8 = g
		a9 = j
		ba = o
		goto L
	}
	p = E - 1
	v = ad
	goto u
v:
	switch p {
	case 0, 2:
		bb = f
		goto R
	case 1:
		aM = p
		aN = v
		goto A
	case 3:
	default:
		x = p
		k = v
		q = g
		r = j
		goto a
	}
	if s == 0 {
		x = p
		k = v
		q = g
		r = j
		goto a
	}
	w = i + 8
	F = i + 12
	goto w
x:
	ae = 1
	m.StepsLeft = b - 1
	bO = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, w, t, ae)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == ae {
		L = c
		N = f
		O = w
		P = F
		Q = l
		R = g
		S = j
		T = o
		U = ae
		goto c
	}
	aL = bO
	goto y
z:
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w
	k = bT
	q = g
	r = j
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = 10
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bV)
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = 16
	ag = int32(uint32(af)>>(uint(aO)%32))&15 - 1
	aP = af & -983041
	aQ = ag<<(uint(aO)%32) | aP
	if ag != 0 {
		goto V
	}
	ah = af & -16711681
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	aR = ag
	aS = ah
	aT = aQ
	aU = aP
	goto C
V:
	ah = aQ
	goto W
D:
	aV = f + 8
	G = l + 1
	aW = base.B2i32(uint32(G) < uint32(int32(uint32(k)>>20)&15))
	if uint32(G) < uint32(int32(uint32(k)>>20)&15) {
		f = aV
		aD = aW
		ab = k
		l = G
		aE = q
		ac = r
		goto m
	}
	aX = aV
	aY = aW
	aZ = G
	goto E
F:
	y = 0
	goto b
H:
	H = c
	goto I
J:
	b0 = m.G1
	if b0 == 2 {
		goto X
	}
	J = H
	ap = z
	aq = s
	ar = t
Y:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto Z
	}
	a0 = 0
aa:
	if base.B2i32(b9 == 0)|base.B2i32(a0 == 0) != 0 {
		goto ab
	}
	a2 = J
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ct = m.G1
	if ct == 1 {
		L = H
		N = ai
		O = aj
		P = ak
		Q = al
		R = am
		S = an
		T = ao
		U = 2
		goto c
	}
	as = a3
	goto K
X:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	b6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = b5
	ap = b6
	aq = b7
	ar = b8
	goto Y
ae:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ar
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	a3 = 0
	goto d
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	a0 = cg
	goto aa
ab:
	a1 = 1
	m.StepsLeft = b - 1
	ch = Fn9484(m, J, ap, aq, ar, a1)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == a1 {
		goto ae
	}
	a2 = ch
	goto ac
ad:
	a3 = a2
	goto d
M:
	cw = *(*int32)(unsafe.Add(a, _consts[57]))
	au = cw
	goto N
O:
	m.StepsLeft = b - 1
	Fn5099(m, au, 25232072, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		L = au
		N = at
		O = a5
		P = a6
		Q = a7
		R = a8
		S = a9
		T = ba
		U = 3
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bc = bb
	goto T
U:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
}
func Fn6110(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, at, au, av, aw, ax, v, ay, az, aA, aB, aC, b, f, aa, D int32
	var e, aD, aE, aF, aG, aH, aI, aJ, g, aK, w, aL, J, K, x, E int32
	var aM, ab, L, aN, ac, aO, aP, aQ, ad, aR, d, aS, N, O, F, y int32
	var aT, ae, aU, aV, aW, G, aX, P, af, aY, ag, Q, ah, z, o, p int32
	var aZ, a0, a1, a2, a3, ai, q, a4, aj, ak, a5, a6, R, al, a7, S int32
	var a8, T, a9, am, an, ao, A, H, ba, bb, bc, I, bd, be, U, V int32
	var W, X, bf, r, s, t, u, bg, bh, bi, ap, aq, ar, as, bj, bk int32
	var Y, bl, bm, bn, h, i, j, k, l, n, bo, bp, bq, br, bs, bt int32
	var B, bu, bv, bw int32
	var Z int64
	C = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	b = l0
	f = l1
	aa = C
	D = C
	e = C
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	g = C
i:
	aK = m.G1
	if aK != 0 {
		goto j
	}
	w = base.B2i32(b == 0)
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	x = w
	E = D
m:
	aM = m.G1
	if x != 0 {
		goto n
	}
	ab = 1
o:
	L = 0
	aN = m.G1
	if base.B2i32(aN == L)|base.B2i32(g == L) != 0 {
		goto p
	}
	ac = L
q:
	if ac != 0 {
		goto r
	}
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	d = f
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	F = x
	y = E
w:
	aT = m.G1
	if F != 0 {
		goto x
	}
	ae = 1
y:
	if ae != 0 {
		goto z
	}
A:
	aW = m.G1
	if aW != 0 {
		goto B
	}
	G = base.B2i32(b == d)
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	z = G
	o = y
	p = e
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
G:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	ai = z
K:
	q = ai
c:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
	A = q
	H = o
M:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	I = d
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
Q:
	U = I
	V = A
	W = H
	X = p
d:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	r = U
	s = V
	t = W
	u = X
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	ap = r
	aq = s
	ar = t
	as = u
V:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	Y = b
X:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	bn = m.G1
	if bn == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	az = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = ay
	f = aC
	aa = az
	D = aA
	e = aB
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = n
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = c
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	g = aJ
	goto i
j:
	w = aa
	goto k
l:
	if w != 0 {
		r = f
		s = w
		t = D
		u = e
		goto b
	}
	if b&3 != 0 {
		r = f
		s = w
		t = D
		u = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = J & 2048
	if K != 0 {
		r = f
		s = J
		t = K
		u = e
		goto b
	}
	x = base.B2i32(J&16415 != 16389)
	E = K
	goto m
n:
	ab = aM
	goto o
p:
	ac = ab
	goto q
r:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		h = b
		i = f
		j = x
		k = E
		l = e
		n = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = c - 1
	aQ = Fn7699(m, f, 8, 25247948, 3409)
	a = m.M
	c = m.StepsLeft
	ad = 1
	aR = m.G1
	if aR == ad {
		h = b
		i = f
		j = x
		k = E
		l = e
		n = ad
		goto a
	}
	d = aQ
	goto u
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = N & 2048
	if O != 0 {
		r = d
		s = N
		t = O
		u = e
		goto b
	}
	F = base.B2i32(N&16415 != 16389)
	y = O
	goto w
x:
	ae = aT
	goto y
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 2) != 0 {
		goto ab
	}
ac:
	goto A
ab:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		h = b
		i = d
		j = F
		k = y
		l = e
		n = 2
		goto a
	}
	goto ac
B:
	G = F
	goto C
D:
	if G != 0 {
		U = d
		V = G
		W = y
		X = e
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 33554432 <= uint32(P) {
		ap = d
		aq = P
		ar = y
		as = e
		goto V
	}
	af = P & 33538047
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = 12
	Q = *(*int32)(unsafe.Add(a, uint32(d+ag)))
	*(*int32)(unsafe.Add(a, uint32(b+ag))) = Q
	ah = aY&16384 | af
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	z = ah
	o = Q
	p = base.B2i32(Q == 0)
	goto E
F:
	if p != 0 {
		q = z
		goto c
	}
	if o&3 != 0 {
		q = z
		goto c
	}
	goto G
H:
	m.StepsLeft = c - 1
	Fn5669(m, b, o)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = b
		i = d
		j = z
		k = o
		l = p
		n = 3
		goto a
	}
	goto I
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = a3
	goto K
L:
	if q&32768 == 0 {
		goto ad
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+19))))
	S = b + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 5 <= uint32(T) {
		goto ae
	}
	am = 0
af:
	m.StepsLeft = c - 1
	Fn5863(m, a8, int32(int64(am)+int64(int32(12)<<(uint(T)%32))))
	a = m.M
	c = m.StepsLeft
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b+32))) = Z
	*(*int64)(unsafe.Add(a, uint32(b+24))) = Z
	*(*int64)(unsafe.Add(a, uint32(S))) = Z
	an = S
	ao = a7 + 1
ag:
	A = ao
	H = an
	goto M
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = q & -16744449
	if q&31 == 26 {
		R = 12
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ak = 66584576
	if aj&ak != ak {
		goto ah
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5+16))))
	R = a6
e:
	al = R - 16
	if al != 0 {
		goto ai
	}
aj:
	an = o
	ao = 1
	goto ag
ah:
	R = int32(uint32(aj)>>17)&508 + 12
	goto e
ai:
	base.MemoryFill(m, b+16, int32(0), al)
	goto aj
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[60])))
	am = a9 << 2
	goto af
N:
	m.StepsLeft = c - 1
	bb = Fn6034(m, b, d)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		h = b
		i = d
		j = A
		k = H
		l = p
		n = 4
		goto a
	}
	I = bb
	goto O
P:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if be&128 == 0 {
		U = I
		V = A
		W = H
		X = p
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(I+19))) = uint8(A)
	goto Q
R:
	m.StepsLeft = c
	return b
S:
	m.StepsLeft = c - 1
	Fn5243(m, b)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		h = b
		i = r
		j = s
		k = t
		l = u
		n = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bk = *(*int32)(unsafe.Add(a, _consts[57]))
	Y = bk
	goto X
Y:
	m.StepsLeft = c - 1
	Fn5099(m, Y, 25231925, 0)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		h = Y
		i = ap
		j = aq
		k = ar
		l = as
		n = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6338(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, be, bf, bg, bh, bi, ay, bj, bk, d, az, bl, bm, bn, bo, bp int32
	var bq, br, c, bs, k, bt, bu, bv, bw, l, bx, aA, by, aB, bz, bA int32
	var w, bB, aC, aD, aE, bC, aF, h, n, bD, Q, o, bE, aG, bF, aH int32
	var bG, bH, p, aI, aJ, q, R, bI, bJ, bK, x, bL, aK, aL, aM, bM int32
	var aN, S, bN, bO, y, bP, bQ, bR, T, z, bS, U, bT, bU, bV, bW int32
	var bX, aO, bY, bZ, aP, aQ, b0, b1, b2, b3, b4, b5, b6, aR, b7, b8 int32
	var V, aS, W, X, b9, aT, ca, cb, cc, cd, ce, cf, cg, ch, aU, ci int32
	var cj, ck, cl, cm, cn, A, co, cp, cq, aV, Y, cr, cs, B, ct, cu int32
	var cv, C, Z, cw, aa, cx, cy, cz, cA, cB, ab, cC, cD, cE, i, aW int32
	var aX, cF, cG, cH, cI, cJ, cK, cL, D, cM, cN, cO, cP, E, r, cQ int32
	var aY, cR, cS, s, cT, F, cU, cV, cW, G, cX, cY, aZ, cZ, ac, c0 int32
	var c1, c2, ad, ae, af, ag, c3, c4, c5, c6, c7, c8, ah, c9, da, db int32
	var dc, dd, t, H, de, df, dg, a0, ai, dh, di, I, dj, dk, dl, aj int32
	var J, dm, ak, dn, do, dp, dq, dr, a1, ds, dt, a2, a3, du, dv, dw int32
	var dx, dy, dz, dA, a4, dB, dC, al, a5, am, an, dD, a6, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, a7, dM, dN, dO, dP, dQ, dR, K, dS, dT, dU int32
	var ao, a8, dV, ap, dW, dX, dY, dZ, d0, aq, d1, d2, d3, j, a9, ba int32
	var d4, d5, d6, d7, d8, d9, ea, L, eb, ec, ed, ee, N, u, ef, bb int32
	var eg, eh, v, ei, O, ej, ek, el, P, em, en, bc, eo, ar, ep, eq int32
	var er, as, at, au, av, es, et, eu, ev, ew, ex, aw, ey, ez, eA, eB int32
	var eC, e, f, g, eD, eE, eF, eG, eH, eI, bd, eJ, eK, eL int32
	_, _ = cY, en
	ax = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	d = l0
	az = ax
j:
	bl = m.G1
	if bl == 2 {
		goto k
	}
	c = ax
l:
	bs = m.G1
	if bs != 0 {
		goto m
	}
	k = base.B2i32(d == 0)
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	l = k
p:
	bx = m.G1
	if l != 0 {
		goto q
	}
	aA = 1
r:
	if aA != 0 {
		goto s
	}
	aE = l
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	h = d
	n = aE
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	o = n
x:
	bE = m.G1
	if o != 0 {
		goto y
	}
	aG = 1
z:
	if aG != 0 {
		goto A
	}
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	q = h
	R = o
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(c == 2) != 0 {
		goto E
	}
	x = R
F:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)&base.B2i32(x < aK) != 0 {
		ao = q
		a8 = x
		goto G
	}
	aL = q
	aM = x
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	aN = aL
	S = aM
J:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	y = aN
L:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(c == 3) != 0 {
		goto M
	}
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	T = y
	z = S
P:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(c == 4) != 0 {
		goto Q
	}
R:
	cm = m.G1
	if cm == 0 {
		goto S
	}
	A = T
T:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(c == 5) != 0 {
		goto U
	}
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	aV = A
	Y = z
X:
	cr = m.G1
	if cr == 0 {
		goto Y
	}
	B = aV
Z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 6) != 0 {
		goto aa
	}
ab:
	cv = m.G1
	if cv == 0 {
		goto ac
	}
	C = B
	Z = Y
ad:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 7) != 0 {
		goto ae
	}
af:
	dd = m.G1
	if dd == 0 {
		goto ag
	}
	t = C
	H = Z
d:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 8) != 0 {
		goto ah
	}
ai:
	dg = m.G1
	if dg == 0 {
		goto aj
	}
	a0 = t
	ai = H
ak:
	dh = m.G1
	if dh == 0 {
		goto al
	}
	I = a0
am:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	aj = I
	J = ai
aq:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
as:
	dQ = m.G1
	if dQ == 0 {
		goto at
	}
	K = aj
au:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	ao = K
	a8 = J
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 12) != 0 {
		goto ay
	}
az:
	eC = m.G1
	if eC == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d = bj
	az = bk
	goto j
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = g
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = e
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = f
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	m.StepsLeft = b
	return
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = br
	goto l
m:
	k = az
	goto n
o:
	if k != 0 {
		aN = d
		S = k
		goto J
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bu < 0 {
		T = d
		z = k
		goto P
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if bv&1 == 0 {
		aV = d
		Y = k
		goto X
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+40)))
	l = base.B2i32(bw == 0)
	goto p
q:
	aA = bx
	goto r
s:
	by = m.G1
	aB = 0
	if base.B2i32(by == aB)|base.B2i32(c == aB) != 0 {
		goto aB
	}
	w = l
aC:
	bB = m.G1
	if bB == 0 {
		goto aD
	}
	aD = w
aE:
	aE = aD
	goto t
aB:
	m.StepsLeft = b - 1
	bz = Fn6339(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		e = d
		f = l
		g = 0
		goto a
	}
	w = bz
	goto aC
aD:
	aC = base.B2i32(w < 0)
	if w < 0 {
		C = d
		Z = aC
		goto ad
	}
	aD = aC
	goto aE
u:
	aF = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	h = aF
	n = base.B2i32(aF == 0)
	goto v
w:
	if n != 0 {
		aL = h
		aM = n
		goto H
	}
	if h&3 != 0 {
		t = h
		H = n
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q&2048 != 0 {
		t = h
		H = Q
		goto d
	}
	o = base.B2i32(Q&16415 != 16389)
	goto x
y:
	aG = bE
	goto z
A:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(c == 1) != 0 {
		goto aF
	}
aG:
	goto B
aF:
	m.StepsLeft = b - 1
	Fn9598(m, h)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bG = m.G1
	if bG == aH {
		e = h
		f = o
		g = aH
		goto a
	}
	goto aG
C:
	p = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if p == 0 {
		a0 = p
		ai = o
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p+8)))
	aJ = base.B2i32(aI < 0)
	if aI < 0 {
		aj = p
		J = aJ
		goto aq
	}
	q = p
	R = aJ
	goto D
E:
	m.StepsLeft = b - 1
	bJ = Fn6339(m, q)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		e = q
		f = R
		g = 2
		goto a
	}
	x = bJ
	goto F
I:
	m.StepsLeft = b
	return
K:
	bO = *(*int32)(unsafe.Add(a, _consts[61]))
	y = bO
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, y, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		e = y
		f = S
		g = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	U = 0
	bT = m.G1
	if bT == 2 {
		goto aH
	}
	aP = U
	aQ = U
aI:
	b0 = m.G1
	if b0 == 2 {
		goto aJ
	}
	aR = U
aK:
	b7 = m.G1
	if b7 == 0 {
		goto aL
	}
	W = aP
	X = aQ
aM:
	b9 = m.G1
	aT = 0
	if base.B2i32(b9 == aT)|base.B2i32(aR == aT) != 0 {
		goto aN
	}
aO:
	cb = m.G1
	if cb == 0 {
		goto aP
	}
e:
	cl = m.G1
	if cl == 1 {
		e = T
		f = z
		g = 4
		goto a
	}
	goto R
aH:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aO)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = bZ
	aQ = bY
	goto aI
aQ:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = X
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = W
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	goto e
aJ:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aR = b6
	goto aK
aL:
	b8 = m.G0
	V = b8 - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aS = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aS
	W = aS
	X = V
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn10226(m, W)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = X + 16
	goto e
S:
	cn = *(*int32)(unsafe.Add(a, _consts[61]))
	A = cn
	goto T
U:
	m.StepsLeft = b - 1
	Fn5099(m, A, 27762336, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		e = A
		f = z
		g = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cs = *(*int32)(unsafe.Add(a, _consts[61]))
	B = cs
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25252640, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		e = B
		f = Y
		g = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aa = 0
	cx = m.G1
	if cx == 2 {
		goto aR
	}
	i = C
	aW = aa
	aX = aa
aS:
	cF = m.G1
	if cF == 2 {
		goto aT
	}
	D = aa
aU:
	cM = m.G1
	if cM == 0 {
		goto aV
	}
	E = aW
	r = aX
aW:
	cQ = m.G1
	aY = 0
	if base.B2i32(cQ == aY)|base.B2i32(D == aY) != 0 {
		goto aX
	}
	s = E
aY:
	cT = m.G1
	if cT != 0 {
		goto aZ
	}
	F = base.B2i32(r != 64)
a0:
	cU = m.G1
	if cU == 0 {
		goto a1
	}
	G = i
a2:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(D == 1) != 0 {
		goto a3
	}
a4:
	ac = G
f:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(D == 2) != 0 {
		goto a5
	}
a6:
	c2 = m.G1
	if c2 == 0 {
		goto a7
	}
a8:
	dc = m.G1
	if dc == 1 {
		e = C
		f = Z
		g = 7
		goto a
	}
	goto af
aR:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	i = cC
	aW = cE
	aX = cD
	goto aS
b:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ag
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	goto a8
aT:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	D = cL
	goto aU
aV:
	m.StepsLeft = b - 1
	cN = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	E = cP
	r = cO
	goto aW
aX:
	m.StepsLeft = b - 1
	cR = Fn5235(m, 25258639, r, E)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ad = i
		ae = E
		af = r
		ag = 0
		goto b
	}
	s = cR
	goto aY
aZ:
	F = r
	goto a0
a1:
	if F != 0 {
		ac = i
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cV&131072 == 0 {
		ac = i
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, _consts[62]))
	G = cW
	goto a2
a3:
	m.StepsLeft = b - 1
	cY = Fn10742(m, s, G, 27)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cZ = m.G1
	if cZ == aZ {
		ad = G
		ae = s
		af = F
		ag = aZ
		goto b
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5273(m, s)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		ad = ac
		ae = s
		af = F
		ag = 2
		goto b
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn5243(m, t)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		e = t
		f = H
		g = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	di = *(*int32)(unsafe.Add(a, _consts[61]))
	I = di
	goto am
an:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		e = I
		f = ai
		g = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ak = 0
	dn = m.G1
	if dn == 2 {
		goto a9
	}
	a2 = ak
	a3 = ak
ba:
	du = m.G1
	if du == 2 {
		goto bb
	}
	a4 = ak
bc:
	dB = m.G1
	if dB == 0 {
		goto bd
	}
	am = a2
	an = a3
be:
	dD = m.G1
	a6 = 0
	if base.B2i32(dD == a6)|base.B2i32(a4 == a6) != 0 {
		goto bf
	}
bg:
	dF = m.G1
	if dF == 0 {
		goto bh
	}
g:
	dP = m.G1
	if dP == 1 {
		e = aj
		f = J
		g = 10
		goto a
	}
	goto as
a9:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a1)))
	dt = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = dt
	a3 = ds
	goto ba
bi:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = an
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = am
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	goto g
bb:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a4 = dA
	goto bc
bd:
	dC = m.G0
	al = dC - 16
	m.G0 = al
	m.StepsLeft = b - 1
	a5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a5
	am = a5
	an = al
	goto be
bf:
	m.StepsLeft = b - 1
	Fn10226(m, am)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto bi
	}
	goto bg
bh:
	m.G0 = an + 16
	goto g
at:
	dR = *(*int32)(unsafe.Add(a, _consts[61]))
	K = dR
	goto au
av:
	m.StepsLeft = b - 1
	Fn5099(m, K, 27762336, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		e = K
		f = J
		g = 11
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ap = 0
	dW = m.G1
	if dW == 2 {
		goto bj
	}
	j = ao
	a9 = ap
	ba = ap
bk:
	d4 = m.G1
	if d4 == 2 {
		goto bl
	}
	L = ap
bm:
	eb = m.G1
	if eb == 0 {
		goto bn
	}
	N = a9
	u = ba
bo:
	ef = m.G1
	bb = 0
	if base.B2i32(ef == bb)|base.B2i32(L == bb) != 0 {
		goto bp
	}
	v = N
bq:
	ei = m.G1
	if ei != 0 {
		goto br
	}
	O = base.B2i32(u != 64)
bs:
	ej = m.G1
	if ej == 0 {
		goto bt
	}
	P = j
bu:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(L == 1) != 0 {
		goto bv
	}
bw:
	ar = P
h:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(L == 2) != 0 {
		goto bx
	}
by:
	er = m.G1
	if er == 0 {
		goto bz
	}
bA:
	eB = m.G1
	if eB == 1 {
		e = ao
		f = a8
		g = 12
		goto a
	}
	goto az
bj:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	j = d1
	a9 = d3
	ba = d2
	goto bk
c:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = av
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	goto bA
bl:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	L = ea
	goto bm
bn:
	m.StepsLeft = b - 1
	ec = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(j+24)))
	N = ee
	u = ed
	goto bo
bp:
	m.StepsLeft = b - 1
	eg = Fn5235(m, 25258639, u, N)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		as = j
		at = N
		au = u
		av = 0
		goto c
	}
	v = eg
	goto bq
br:
	O = u
	goto bs
bt:
	if O != 0 {
		ar = j
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ek&131072 == 0 {
		ar = j
		goto h
	}
	el = *(*int32)(unsafe.Add(a, _consts[62]))
	P = el
	goto bu
bv:
	m.StepsLeft = b - 1
	en = Fn10742(m, v, P, 27)
	a = m.M
	b = m.StepsLeft
	bc = 1
	eo = m.G1
	if eo == bc {
		as = P
		at = v
		au = O
		av = bc
		goto c
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5273(m, v)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		as = ar
		at = v
		au = O
		av = 2
		goto c
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, N, O, u, aY, P, ae, aZ, a0, Q, a1, R, cg, ch, ci int32
	var cj, ck, cl, cm, f, cn, co, a2, a3, cp, a4, cq, S, v, B, af int32
	var cr, a5, w, cs, ct, cu, cv, cw, C, cx, cy, cz, cA, cB, a6, a7 int32
	var a8, ag, T, cC, cD, cE, cF, cG, cH, cI, U, cJ, cK, a9, cL, cM int32
	var D, V, W, cN, ba, cO, bb, cP, cQ, ah, cR, X, cS, bc, Y, cT int32
	var cU, bd, cV, E, cW, be, bf, ai, aj, cX, cY, cZ, bg, c0, bh, c1 int32
	var ak, al, am, an, c2, c3, c4, c5, c6, c7, F, c8, c9, da, bi, db int32
	var c, dc, dd, bj, de, ao, df, ap, dg, h, bk, bl, Z, dh, di, bm int32
	var q, aq, dj, bn, dk, dl, G, dm, bo, dn, do, dp, ar, dq, H, dr int32
	var ds, bp, as, bq, dt, du, I, dv, aa, dw, dx, dy, dz, dA, r, dB int32
	var dC, dD, dE, dF, dG, dH, dI, at, au, av, aw, ax, br, bs, bt, dJ int32
	var dK, dL, dM, dN, dO, dP, bu, dQ, dR, ay, az, dS, dT, bv, ab, aA int32
	var aB, aC, dU, bw, dV, dW, bx, dX, dY, dZ, d0, d1, d2, d3, s, d4 int32
	var d5, d6, by, d7, aD, d8, x, J, K, d9, ea, eb, ec, ed, aE, ee int32
	var ef, ac, bz, aF, eg, eh, bA, ei, aG, ej, L, ek, el, em, en, eo int32
	var y, ep, eq, er, es, et, eu, t, ad, bB, bC, aH, aI, ev, ew, ex int32
	var ey, ez, eA, eB, aJ, eC, bD, bE, aK, z, eD, bF, eE, eF, i, eG int32
	var aL, bG, eH, bH, aM, aN, aO, eI, bI, eJ, bJ, eK, eL, bK, bL, aP int32
	var aQ, aR, aS, eM, bM, eN, eO, eP, bN, bO, bP, bQ, bR, eQ, eR, eS int32
	var eT, eU, eV, A, eW, eX, eY, bS, eZ, bT, e0, bU, bV, bW, e1, bX int32
	var aT, bY, aU, aV, aW, e2, e3, e4, aX, e5, bZ, e6, e7, e8, j, k int32
	var l, n, o, p, e9, fa, fb, fc, fd, fe, e, ff, fg, fh int32
	g = 0
	b0 = m.G1
	if b0 == 2 {
		goto i
	}
	N = l0
	O = l1
	u = l2
	aY = g
	P = g
	ae = g
	aZ = g
	a0 = g
	Q = g
	a1 = g
	R = g
j:
	cg = m.G1
	if cg == 2 {
		goto k
	}
	f = g
l:
	cn = m.G1
	if cn == 0 {
		goto m
	}
	S = aY
	v = aZ
	B = a0
	af = a1
n:
	cr = m.G1
	a5 = 0
	if base.B2i32(cr == a5)|base.B2i32(f == a5) != 0 {
		goto o
	}
	c = ae
p:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	ao = S
r:
	df = m.G1
	if df != 0 {
		goto s
	}
	ap = base.B2i32(ao == 0)
t:
	dg = m.G1
	if dg == 0 {
		goto u
	}
	h = R
v:
	bk = ap
	bl = P
	Z = Q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = m.G1
	if dh == 0 {
		goto x
	}
	q = bk
	aq = bl
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	G = aq
A:
	dm = m.G1
	if G != 0 {
		goto B
	}
	bo = 1
C:
	if bo != 0 {
		goto D
	}
	H = G
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	I = Z
G:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	aD = q
I:
	d8 = m.G1
	if d8 == 0 {
		ac = aD
		bz = H
		aF = I
		goto J
	}
	x = aD
	J = H
	K = I
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	aE = x
O:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
Q:
	ac = aE
	bz = J
	aF = K
J:
	eg = m.G1
	if eg == 0 {
		goto R
	}
	aG = bz
S:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 7) != 0 {
		goto T
	}
	bT = ac
U:
	e0 = m.G1
	if e0 == 0 {
		goto V
	}
	aU = bT
	aV = aG
	aW = aF
W:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
	aX = aU
Y:
	e5 = m.G1
	if aX != 0 {
		goto Z
	}
	bZ = 1
aa:
	if bZ == 0 {
		bk = aX
		bl = aV
		Z = aW
		goto w
	}
ab:
	e6 = m.G1
	if e6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 44
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = b5
	O = cf
	u = b6
	aY = b7
	P = b8
	ae = ca
	aZ = b9
	a0 = cb
	Q = cc
	a1 = cd
	R = ce
	goto j
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = p
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 44
	m.StepsLeft = b
	return 0
k:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	f = cm
	goto l
m:
	co = m.G0
	a2 = co - 16
	m.G0 = a2
	a3 = u + 20
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cp + 12
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = a4
	v = a3
	B = a2
	af = cq
	goto n
o:
	w = 0
	cs = m.G1
	if cs == 2 {
		goto ad
	}
	a6 = w
	a7 = w
	a8 = w
	ag = w
	T = w
ae:
	cC = m.G1
	if cC == 2 {
		goto af
	}
	U = w
ag:
	cJ = m.G1
	if cJ == 0 {
		goto ah
	}
	D = a6
	V = a7
	W = a8
ai:
	cN = m.G1
	if V != 0 {
		goto aj
	}
	ba = 1
ak:
	if ba != 0 {
		goto al
	}
	X = D
am:
	cS = m.G1
	if cS == 0 {
		goto an
	}
	Y = V
ao:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(U == 1) != 0 {
		goto ap
	}
	E = X
aq:
	cW = m.G1
	if cW == 0 {
		goto ar
	}
	ai = Y
	aj = T
as:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(U == 2) != 0 {
		goto at
	}
	bg = ag
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
aw:
	bh = E
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	db = m.G1
	if db == 1 {
		j = S
		k = P
		l = ae
		n = Q
		o = R
		p = 0
		goto a
	}
	c = bi
	goto p
ad:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a6 = cx
	a7 = cB
	a8 = cy
	ag = cA
	T = cz
	goto ae
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = an
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ag
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	bi = 0
	goto c
af:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	U = cI
	goto ag
ah:
	cK = m.G0
	a9 = cK - 16
	m.G0 = a9
	cL = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	cM = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	D = cL
	V = base.B2i32(cM == 0)
	W = a9
	goto ai
aj:
	ba = cN
	goto ak
al:
	cO = m.G1
	bb = 0
	if base.B2i32(cO == bb)|base.B2i32(U == bb) != 0 {
		goto az
	}
	ah = D
aA:
	cR = m.G1
	if cR == 0 {
		bh = ah
		goto ax
	}
	X = ah
	goto am
az:
	m.StepsLeft = b - 1
	cP = Fn5665(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		ak = D
		al = V
		am = T
		an = 0
		goto b
	}
	ah = cP
	goto aA
an:
	m.StepsLeft = b - 1
	bc = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bc
	Y = bc
	goto ao
ap:
	m.StepsLeft = b - 1
	cU = Fn5664(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cV = m.G1
	if cV == bd {
		ak = X
		al = Y
		am = T
		an = bd
		goto b
	}
	E = cU
	goto aq
ar:
	be = E + 20
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = E + 12
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	ai = be
	aj = bf
	goto as
at:
	m.StepsLeft = b - 1
	cY = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ak = E
		al = ai
		am = aj
		an = 2
		goto b
	}
	bg = cY
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg
	goto aw
ay:
	m.G0 = W + 16
	bi = bh
	goto c
q:
	m.StepsLeft = b - 1
	dd = Fn6431(m, u)
	a = m.M
	b = m.StepsLeft
	bj = 1
	de = m.G1
	if de == bj {
		j = S
		k = P
		l = c
		n = Q
		o = R
		p = bj
		goto a
	}
	ao = dd
	goto r
s:
	ap = ao
	goto t
u:
	if ap != 0 {
		goto ab
	}
	h = c + 12
	goto v
x:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(di+4)))
	q = bm
	aq = base.B2i32(bm == 0)
	goto y
z:
	if aq != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	dk = base.B2i32(bn&31 == 11)
	if bn&31 == 11 {
		x = q
		J = dk
		K = Z
		goto K
	}
d:
	dl = *(*int32)(unsafe.Add(a, _consts[63]))
	G = dl
	goto A
B:
	bo = dm
	goto C
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto aB
	}
	ar = G
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
aE:
	H = ar
	goto E
aB:
	m.StepsLeft = b - 1
	do = Fn10027(m, 25198249, 9)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = q
		k = G
		l = c
		n = Z
		o = h
		p = 2
		goto a
	}
	ar = do
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[63])) = ar
	goto aE
F:
	ds = m.G0
	bp = 16
	as = ds - bp
	m.G0 = as
	m.StepsLeft = b - 1
	bq = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bq
	dt = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	du = Fn10861(m, dt)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + bp
	I = base.B2i32(du != 0)
	goto G
H:
	aa = 0
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	at = q
	au = H
	av = N
	aw = O
	ax = I
	br = aa
	bs = aa
	bt = aa
aG:
	dJ = m.G1
	if dJ == 2 {
		goto aH
	}
	bu = aa
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	ab = ax
	aA = br
	aB = bs
	aC = bt
aK:
	dU = m.G1
	bw = 0
	if base.B2i32(dU == bw)|base.B2i32(bu == bw) != 0 {
		goto aL
	}
	bx = ab
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d7 = m.G1
	if d7 == 1 {
		j = q
		k = H
		l = c
		n = I
		o = h
		p = 3
		goto a
	}
	aD = by
	goto I
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 32
	dA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+28))
	at = dB
	au = dC
	av = dD
	aw = dE
	ax = dF
	br = dI
	bs = dG
	bt = dH
	goto aG
aO:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 32
	by = 0
	goto e
aH:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bu = dP
	goto aI
aJ:
	dR = m.G0
	ay = dR - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	dS = *(*int32)(unsafe.Add(a, uint32(az+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	if ax != 0 {
		goto aP
	}
	bv = 0
aQ:
	ab = bv
	aA = dT
	aB = ay
	aC = az
	goto aK
aP:
	bv = 3
	goto aQ
aL:
	m.StepsLeft = b - 1
	dV = Fn11102(m, aC, at, au, av, aw, ab, aA)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aO
	}
	bx = dV
	goto aM
aN:
	m.G0 = aB + 16
	by = bx
	goto e
L:
	m.StepsLeft = b - 1
	Fn6599(m, N, O, B, x)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		j = x
		k = J
		l = c
		n = K
		o = h
		p = 4
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	ec = Fn6607(m, B, x)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = x
		k = J
		l = c
		n = K
		o = h
		p = 5
		goto a
	}
	aE = ec
	goto O
P:
	m.StepsLeft = b - 1
	Fn6434(m, u)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		j = aE
		k = J
		l = c
		n = K
		o = h
		p = 6
		goto a
	}
	goto Q
R:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = eh + 41
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(ei)
	aG = bA
	goto S
T:
	L = 0
	ek = m.G1
	if ek == 2 {
		goto aR
	}
	t = c
	ad = ac
	bB = L
	bC = L
	aH = L
	aI = L
aS:
	ev = m.G1
	if ev == 2 {
		goto aT
	}
	aJ = L
aU:
	eC = m.G1
	if eC == 0 {
		goto aV
	}
	aK = bB
	z = bC
aW:
	eD = m.G1
	bF = 0
	if base.B2i32(eD == bF)|base.B2i32(aJ == bF) != 0 {
		goto aX
	}
	i = ad
aY:
	eG = m.G1
	if eG == 0 {
		goto aZ
	}
	aM = aK
	aN = aH
	aO = aI
a0:
	eI = m.G1
	if eI == 0 {
		goto a1
	}
	aP = i
	aQ = aM
	aR = aN
	aS = aO
a2:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(aJ == 1) != 0 {
		goto a3
	}
a4:
	eO = m.G1
	if eO == 0 {
		goto a5
	}
f:
	eP = m.G1
	if eP == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eZ = m.G1
	if eZ == 1 {
		j = ac
		k = aG
		l = c
		n = aF
		o = h
		p = 7
		goto a
	}
	bT = bS
	goto U
aR:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	er = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	et = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = ep
	ad = eu
	bB = eq
	bC = er
	aH = es
	aI = et
	goto aS
h:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bR
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bQ
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	bS = 0
	goto g
aT:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aJ = eB
	goto aU
aV:
	bD = m.G0
	bE = bD - 16
	m.G0 = bE
	aK = bD
	z = bE
	goto aW
aX:
	m.StepsLeft = b - 1
	eE = Fn7699(m, ad, 7, 25170190, 3361)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bN = ad
		bO = aK
		bP = aH
		bQ = aI
		bR = 0
		goto h
	}
	i = eE
	goto aY
aZ:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = aL & 8192
	if bG != 0 {
		goto a7
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bH = eH
a8:
	aM = base.B2i32(bH <= 0)
	aN = aL
	aO = bG
	goto a0
a7:
	bH = int32(uint32(aL)>>15) & 127
	goto a8
a1:
	if aM != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI&8192 != 0 {
		goto a9
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bJ = eJ
ba:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	if aO != 0 {
		goto bb
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i+20)))
	eL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bK = eK
	bL = eL
bc:
	aP = base.B2i32(t == i)
	aQ = bJ
	aR = bL
	aS = bK
	goto a2
a9:
	bJ = int32(uint32(bI)>>15) & 127
	goto ba
bb:
	bK = i + 12
	bL = int32(uint32(aN)>>15) & 127
	goto bc
a3:
	m.StepsLeft = b - 1
	Fn4099(m, t, aQ, 0, aS, aR, aP)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eN = m.G1
	if eN == bM {
		bN = aP
		bO = aQ
		bP = aR
		bQ = aS
		bR = bM
		goto h
	}
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	goto f
a6:
	m.G0 = z + 16
	bS = t
	goto g
V:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = bU + 12
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW&8192 != 0 {
		goto bd
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = e1
be:
	aT = bX + af
	*(*int32)(unsafe.Add(a, uint32(bV))) = aT
	bY = bU + 8
	*(*int32)(unsafe.Add(a, uint32(bY))) = aT
	aU = aT
	aV = bY
	aW = bV
	goto W
bd:
	bX = int32(uint32(bW)>>15) & 127
	goto be
X:
	m.StepsLeft = b - 1
	e3 = Fn6431(m, u)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = aU
		k = aV
		l = c
		n = aW
		o = h
		p = 8
		goto a
	}
	aX = e3
	goto Y
Z:
	bZ = e5
	goto aa
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e7+40))) = uint8(e8)
	m.G0 = B + 16
	m.StepsLeft = b
	return c
}
func Fn6640(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bi, bj, bk, bl, bm, d, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, k, aw, ax, ay, az, aA, aB, aC, aD, aE, bx, by, bz, bA, bB int32
	var bC, bD, i, bE, aF, bF, V, W, bG, bH, aG, bI, B, aH, aI, aJ int32
	var aK, aL, u, C, X, g, D, E, F, G, H, bJ, aM, bK, bL, j int32
	var bM, v, bN, I, bO, aN, aO, aP, l, bP, w, n, Y, Z, aa, aQ int32
	var aR, aS, bQ, bR, J, K, bS, aT, ab, bT, bU, bV, bW, bX, L, bY int32
	var bZ, b0, b1, h, o, N, ac, b2, b3, b4, b5, b6, b7, b8, p, b9 int32
	var aU, ad, aV, ca, cb, aW, cc, aX, aY, ae, af, cd, aZ, ce, cf, ag int32
	var O, cg, ch, a0, ci, a1, cj, a2, a3, a4, ah, ck, a5, ai, cl, cm int32
	var P, cn, co, cp, aj, ak, cq, cr, cs, ct, al, cu, cv, cw, x, y int32
	var z, cx, cy, cz, cA, cB, cC, Q, cD, cE, cF, am, a6, cG, e, cH int32
	var R, cI, a7, cJ, S, cK, cL, cM, an, ao, cN, cO, cP, a8, A, T int32
	var ap, cQ, a9, ba, aq, cR, ar, cS, cT, cU, cV, cW, bb, cX, cY, bc int32
	var bd, cZ, c0, c1, c2, c3, c4, c5, be, c6, c7, as, bf, at, au, c8 int32
	var bg, c9, da, db, dc, dd, de, df, dg, bh, dh, di, dj, dk, dl, dm int32
	var av, dn, do, dp, U, dq, q, r, s, t, dr, ds, dt, du, dv, dw int32
	var f, dx, dy, dz int32
	c = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	k = l0
	aw = c
	ax = c
	ay = c
	az = c
	aA = c
	aB = c
	aC = c
	aD = c
	aE = c
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	i = c
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	V = aw
	W = aD
m:
	bG = m.G1
	if bG == 0 {
		goto n
	}
	aH = k
	aI = V
	aJ = ay
	aK = az
	aL = aA
	u = aB
	C = aC
	X = aE
o:
	g = aH
	D = aI
	E = ax
	F = aJ
	G = aK
	H = aL
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	aM = 0
	if base.B2i32(bJ == aM)|base.B2i32(i == aM) != 0 {
		goto p
	}
	j = D
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	J = j
	K = E
s:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	e = J
u:
	cH = m.G1
	if cH != 0 {
		goto v
	}
	R = base.B2i32(e&-3 == 0)
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	S = g
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	an = S
	ao = R
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	a8 = e
E:
	A = an
	T = ao
	ap = a8
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	aq = ap
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	av = A
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
	U = F
c:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bn
	aw = bw
	ax = bo
	ay = bp
	az = bq
	aA = br
	aB = bs
	aC = bt
	aD = bu
	aE = bv
	goto i
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = t
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = X
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 40
	m.StepsLeft = b
	return 0
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	i = bD
	goto k
l:
	aF = k + 12
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	V = bF
	W = aF
	goto m
n:
	if V != 0 {
		bH = *(*int32)(unsafe.Add(a, uint32(k+4)))
		aG = k + 8
		bI = *(*int32)(unsafe.Add(a, uint32(aG)))
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		aH = B
		aI = aG
		aJ = 0
		aK = bH
		aL = bI
		u = B + 36
		C = B + 40
		X = B + 32
		goto o
	}
	U = 0
	goto c
p:
	m.StepsLeft = b - 1
	bK = Fn6624(m, g, G, H)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = g
		r = D
		s = E
		t = 0
		goto a
	}
	j = bK
	goto q
r:
	if !(0 <= j) {
		bQ = *(*int32)(unsafe.Add(a, _consts[0]))
		bR = *(*int32)(unsafe.Add(a, uint32(g)))
		J = bQ
		K = bR
		goto s
	}
	v = j + F
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if bN == 0 {
		l = v
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if I == 0 {
		l = v
		goto f
	}
	if uint32(v) < uint32(I) {
		goto Q
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	aO = v - I
	aP = aN
R:
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	l = aO
f:
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == bP {
		U = l
		goto c
	}
	w = j
	n = G
	Y = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = n + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa <= w {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa - w
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = aR + w
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	D = aS
	E = aR
	F = l
	G = n
	H = Y
	goto e
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bO + j
	aO = v
	aP = I - j
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aQ = Y - 1
	if aQ != 0 {
		w = w - aa
		n = n + 8
		Y = aQ
		goto S
	}
	U = l
	goto c
t:
	aT = 2
	ab = 0
	bT = m.G1
	if bT == aT {
		goto U
	}
	h = J
	o = K
	N = 5
	ac = aT
V:
	b2 = m.G1
	if b2 == 2 {
		goto W
	}
	p = ab
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
	ad = ab
	aV = ab
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	aW = ad
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	ae = h
	af = o
ad:
	cd = m.G1
	aZ = 0
	if base.B2i32(cd == aZ)|base.B2i32(p == aZ) != 0 {
		goto ae
	}
af:
	cf = m.G1
	if cf == 0 {
		goto ag
	}
	ag = ae
	O = af
ah:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(p == 1) != 0 {
		goto ai
	}
	a1 = O
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	a3 = ag
al:
	a4 = a3
	ah = a1
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	a5 = a4
	ai = ah
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	P = a5
aq:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 2) != 0 {
		goto ar
	}
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	aj = P
	ak = ai
au:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(p == 3) != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	al = aj
ay:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 4) != 0 {
		goto az
	}
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = 1
	cG = m.G1
	if cG == a6 {
		q = g
		r = J
		s = K
		t = a6
		goto a
	}
	e = am
	goto u
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	h = bY
	o = bZ
	N = b0
	ac = b1
	goto V
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ac
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	am = 0
	goto d
W:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	p = b8
	goto X
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ad = aU
	aV = base.B2i32(aU == 0)
	goto Z
aa:
	if aV != 0 {
		a5 = h
		ai = o
		goto ao
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if cb < 0 {
		aj = h
		ak = o
		goto au
	}
	aW = base.B2i32(h == 6)
	goto ab
ac:
	if aW != 0 {
		ag = h
		O = o
		goto ah
	}
	aX = 2
	aY = base.B2i32(h != 27)
	if h != 27 {
		a4 = aY
		ah = aX
		goto am
	}
	ae = aY
	af = aX
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10227(m)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		x = ae
		y = af
		z = 0
		goto b
	}
	goto af
ag:
	am = N
	goto d
ai:
	m.StepsLeft = b - 1
	ch = Fn6345(m, O, N, ac)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ci = m.G1
	if ci == a0 {
		x = ag
		y = O
		z = a0
		goto b
	}
	a1 = ch
	goto aj
ak:
	m.StepsLeft = b - 1
	a2 = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2))) = 6
	a3 = a2
	goto al
an:
	am = ah
	goto d
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[61]))
	P = cm
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5099(m, P, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		x = P
		y = ai
		z = 2
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn10227(m)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		x = aj
		y = ak
		z = 3
		goto b
	}
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, _consts[61]))
	al = ct
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5099(m, al, 27762336, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		x = al
		y = ak
		z = 4
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = K
	goto w
x:
	if R == 0 {
		goto aC
	}
	if e != 0 {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[65]))
	S = cJ
	goto y
aC:
	a7 = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		an = g
		ao = a7
		goto C
	}
	A = g
	T = a7
	ap = e >> 1
	goto F
aD:
	m.StepsLeft = b
	return -1
z:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25377190, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = S
		r = e
		s = R
		t = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	cO = Fn7484(m, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		q = an
		r = e
		s = ao
		t = 3
		goto a
	}
	a8 = cO
	goto E
G:
	if ap == 0 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ba = base.B2i32(0 <= a9)
	if 0 <= a9 {
		g = A
		D = ba
		E = T
		goto e
	}
	aq = ba
	goto H
aE:
	m.StepsLeft = b
	return -1
I:
	ar = 0
	cS = m.G1
	if cS == 2 {
		goto aF
	}
	bc = ar
	bd = ar
aG:
	cZ = m.G1
	if cZ == 2 {
		goto aH
	}
	be = ar
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
	at = bc
	au = bd
aK:
	c8 = m.G1
	bg = 0
	if base.B2i32(c8 == bg)|base.B2i32(be == bg) != 0 {
		goto aL
	}
aM:
	da = m.G1
	if da == 0 {
		goto aN
	}
g:
	dk = m.G1
	if dk == 1 {
		q = A
		r = aq
		s = T
		t = 4
		goto a
	}
	goto J
aF:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bb)))
	cY = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = cY
	bd = cX
	goto aG
aO:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = at
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	goto g
aH:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	be = c5
	goto aI
aJ:
	c7 = m.G0
	as = c7 - 16
	m.G0 = as
	m.StepsLeft = b - 1
	bf = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bf
	at = bf
	au = as
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn10226(m, at)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = au + 16
	goto g
K:
	dm = *(*int32)(unsafe.Add(a, _consts[61]))
	av = dm
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, av, 27762336, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = av
		r = aq
		s = T
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b
	return U
}
func Fn6835(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bj, bk, bl, bm, bn, h, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var c, W, ay, az, y, aA, z, w, A, bx, by, bz, bA, bB, bC, bD int32
	var f, bE, bF, aB, aC, bG, x, F, B, bH, bI, bJ, X, aD, Y, bK int32
	var Z, aE, aa, ab, bL, aF, J, bM, bN, bO, bP, bQ, G, bR, bS, bT int32
	var bU, bV, ac, ad, K, aG, aH, bW, bX, bY, bZ, b0, b1, b2, aI, b3 int32
	var b4, ae, aJ, b5, b6, b7, af, ag, b8, aK, b9, ca, aL, cb, cc, cd int32
	var ce, cf, cg, ch, H, ci, cj, ck, aM, cl, i, cm, aN, cn, aO, co int32
	var I, aP, aQ, d, ah, g, j, cp, L, cq, cr, cs, ct, cu, ai, cv int32
	var cw, cx, N, aj, aR, cy, cz, cA, cB, cC, cD, cE, aS, cF, cG, ak int32
	var cH, aT, aU, cI, cJ, aV, cK, cL, cM, cN, cO, cP, cQ, al, cR, cS int32
	var cT, aW, aX, cU, e, cV, v, cW, cX, cY, cZ, am, c0, c1, c2, c3 int32
	var c4, aY, c5, c6, an, ao, c7, c8, c9, da, db, dc, dd, ap, de, aZ int32
	var df, dg, aq, dh, di, a0, dj, C, dk, a1, a2, dl, dm, dn, do, dp int32
	var dq, a3, dr, ds, dt, a4, du, D, dv, dw, dx, dy, dz, ar, dA, dB int32
	var dC, dD, dE, a5, dF, dG, as, at, dH, dI, dJ, dK, dL, dM, dN, au int32
	var dO, a6, dP, dQ, av, dR, dS, a7, dT, E, dU, a8, a9, dV, dW, dX int32
	var dY, dZ, d0, ba, d1, d2, d3, bb, d4, O, d5, d6, d7, d8, aw, d9 int32
	var P, Q, R, S, T, U, ea, eb, V, ec, ed, ee, bc, bd, be, bf int32
	var bg, bh, bi, ef, eg, ax, eh, ei, ej, k, l, n, o, p, q, r int32
	var s, ek, el, em, en, eo, ep, t, eq, er, es int32
	_ = dw
	u = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	c = l0
	W = l1
	ay = u
	az = u
	y = u
	aA = u
	z = u
	w = u
	A = u
k:
	bx = m.G1
	if bx == 2 {
		goto l
	}
	f = u
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	x = ay
	F = az
	B = aA
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	aa = x
	ab = F
q:
	bL = m.G1
	aF = 0
	if base.B2i32(bL == aF)|base.B2i32(f == aF) != 0 {
		goto r
	}
	i = ab
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	d = aa
	ah = y
	g = z
	j = A
u:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	e = ah
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	v = w
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
A:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
b:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	D = i
D:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	dy = m.G1
	if dy == 0 {
		goto G
	}
H:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	O = D
J:
	d5 = m.G1
	if d5 == 0 {
		goto K
	}
L:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	aw = d
N:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
	P = aw
	Q = O
	R = e
	S = g
	T = v
	U = j
c:
	ea = m.G1
	if ea == 0 {
		goto P
	}
	V = c
Q:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	bc = V
	bd = P
	be = Q
	bf = R
	bg = S
	bh = T
	bi = U
U:
	ef = m.G1
	if ef == 0 {
		goto V
	}
	ax = bc
W:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	ej = m.G1
	if ej == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bo
	W = bw
	ay = bp
	az = bq
	y = bs
	aA = br
	z = bt
	w = bu
	A = bv
	goto k
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = s
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = r
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 36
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
	bF = m.G0
	aB = bF - 16
	m.G0 = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aC+86))))
	x = aC
	F = base.B2i32(bG&32 == 0)
	B = aB
	goto o
p:
	if F == 0 {
		goto aa
	}
ab:
	X = *(*int32)(unsafe.Add(a, uint32(x+80)))
	aD = 0
	Y = base.B2i32(X == aD)
	if Y == aD {
		goto ac
	}
	aE = X
ad:
	aa = aE
	ab = Y
	goto q
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(x+104)))
	if bI != 0 {
		P = x
		Q = F
		R = y
		S = z
		T = w
		U = A
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x+108)))
	if bJ != c {
		P = x
		Q = F
		R = y
		S = z
		T = w
		U = A
		goto c
	}
	goto ab
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(X+8)))
	Z = bK & -3
	if Z != 0 {
		bc = c
		bd = Z
		be = Y
		bf = y
		bg = z
		bh = w
		bi = A
		goto U
	}
	aE = Z
	goto ad
r:
	J = 0
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	ac = J
	ad = 16
	K = 27762640
	aG = J
	aH = J
af:
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	aI = J
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	af = aG
	ag = aH
aj:
	b8 = m.G1
	aK = 0
	if base.B2i32(b8 == aK)|base.B2i32(aI == aK) != 0 {
		goto ak
	}
	aL = K
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cl = m.G1
	if cl == 1 {
		k = c
		l = aa
		n = ab
		o = y
		p = z
		q = w
		r = A
		s = 0
		goto a
	}
	i = aM
	goto s
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ac = bR
	ad = bS
	K = bT
	aG = bV
	aH = bU
	goto af
an:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = af
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	aM = 0
	goto d
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aI = b2
	goto ah
ai:
	b4 = m.G0
	ae = b4 - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	aJ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aJ
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+328)))
	af = b7
	ag = ae
	goto aj
ak:
	m.StepsLeft = b - 1
	b9 = Fn5676(m, af, ac, ad, K)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto an
	}
	aL = b9
	goto al
am:
	m.G0 = ag + 16
	aM = aL
	goto d
t:
	aN = i + 20
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	aO = cn & 1
	if aO == 0 {
		goto ao
	}
	I = aN
ap:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	aQ = I + 8
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	d = I
	ah = aO
	g = I + 4
	j = aQ
	goto u
ao:
	co = *(*int32)(unsafe.Add(a, uint32(aN)))
	I = co
	goto ap
v:
	L = 0
	cq = m.G1
	if cq == 2 {
		goto aq
	}
	N = L
	aj = L
	aR = L
ar:
	cy = m.G1
	if cy == 2 {
		goto as
	}
	aS = L
at:
	cF = m.G1
	if cF == 0 {
		goto au
	}
	ak = aR
av:
	cH = m.G1
	aT = 0
	if base.B2i32(cH == aT)|base.B2i32(aS == aT) != 0 {
		goto aw
	}
	aV = N
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = 1
	cU = m.G1
	if cU == aX {
		k = c
		l = d
		n = i
		o = ah
		p = g
		q = w
		r = j
		s = aX
		goto a
	}
	e = aW
	goto w
aq:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	cw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	N = cv
	aj = cw
	aR = cx
	goto ar
az:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aU
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(al))) = N
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	aW = 0
	goto e
as:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aS = cE
	goto at
au:
	cG = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = cG
	goto av
aw:
	aU = 0
	m.StepsLeft = b - 1
	cI = Fn9585(m, ak, N, aj, aU)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto az
	}
	aV = cI
	goto ax
ay:
	aW = aV
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	v = base.B2i32(e == 0)
	goto y
z:
	if v != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5669(m, i, e)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = c
		l = d
		n = i
		o = e
		p = g
		q = v
		r = j
		s = 2
		goto a
	}
	goto b
C:
	am = 0
	c0 = m.G1
	if c0 == 2 {
		goto aA
	}
	an = am
	ao = am
aB:
	c7 = m.G1
	if c7 == 2 {
		goto aC
	}
	ap = am
aD:
	de = m.G1
	aZ = 0
	if base.B2i32(de == aZ)|base.B2i32(ap == aZ) != 0 {
		goto aE
	}
	aq = ao
aF:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(ap == 1) != 0 {
		goto aG
	}
	C = an
aH:
	dk = m.G1
	if dk == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	du = m.G1
	if du == 1 {
		k = c
		l = d
		n = i
		o = e
		p = g
		q = v
		r = j
		s = 3
		goto a
	}
	D = a4
	goto D
aA:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	an = c5
	ao = c6
	goto aB
g:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = a2
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = an
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	a4 = 0
	goto f
aC:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ap = dd
	goto aD
aE:
	m.StepsLeft = b - 1
	df = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		a1 = ao
		a2 = 0
		goto g
	}
	aq = df
	goto aF
aG:
	m.StepsLeft = b - 1
	di = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dj = m.G1
	if dj == a0 {
		a1 = aq
		a2 = a0
		goto g
	}
	C = di
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aq
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 27875744
	*(*int64)(unsafe.Add(a, uint32(C))) = 770
	a4 = C
	goto f
E:
	m.StepsLeft = b - 1
	dw = Fn9467(m, D, 2, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		k = c
		l = d
		n = D
		o = e
		p = g
		q = v
		r = j
		s = 4
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	goto H
I:
	ar = 0
	dA = m.G1
	if dA == 2 {
		goto aJ
	}
	as = ar
	at = ar
aK:
	dH = m.G1
	if dH == 2 {
		goto aL
	}
	au = ar
aM:
	dO = m.G1
	a6 = 0
	if base.B2i32(dO == a6)|base.B2i32(au == a6) != 0 {
		goto aN
	}
	av = at
aO:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(au == 1) != 0 {
		goto aP
	}
	E = as
aQ:
	dU = m.G1
	if dU == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		k = c
		l = d
		n = D
		o = e
		p = g
		q = v
		r = j
		s = 5
		goto a
	}
	O = bb
	goto J
aJ:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(a5)))
	dG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	as = dF
	at = dG
	goto aK
i:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = a9
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = as
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bb = 0
	goto h
aL:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	au = dN
	goto aM
aN:
	m.StepsLeft = b - 1
	dP = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		a8 = at
		a9 = 0
		goto i
	}
	av = dP
	goto aO
aP:
	m.StepsLeft = b - 1
	dS = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dT = m.G1
	if dT == a7 {
		a8 = av
		a9 = a7
		goto i
	}
	E = dS
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = av
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 27875744
	*(*int64)(unsafe.Add(a, uint32(E))) = 770
	bb = E
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	goto L
M:
	m.StepsLeft = b - 1
	d7 = Fn6836(m, d, c, W)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = c
		l = d
		n = O
		o = e
		p = g
		q = v
		r = j
		s = 6
		goto a
	}
	aw = d7
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	m.G0 = B + 16
	m.StepsLeft = b
	return aw
P:
	eb = *(*int32)(unsafe.Add(a, _consts[57]))
	V = eb
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5099(m, V, 25221541, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		k = V
		l = P
		n = Q
		o = R
		p = S
		q = T
		r = U
		s = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eg = *(*int32)(unsafe.Add(a, _consts[57]))
	ax = eg
	goto W
X:
	m.StepsLeft = b - 1
	Fn5099(m, ax, 25275210, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = ax
		l = bd
		n = be
		o = bf
		p = bg
		q = bh
		r = bi
		s = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6837(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bD, bE, bF, bG, bH, c, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, f, L, aB, aC, al, am, l, E, aD, n, F, o int32
	var p, bV, bW, bX, bY, bZ, b0, b1, j, b2, b3, an, b4, b5, N, h int32
	var ao, b6, aE, b7, b8, b9, ca, cb, cc, cd, O, ce, cf, cg, ch, ci int32
	var cj, ck, cl, aF, aG, cm, cn, aH, co, cp, cq, cr, cs, ct, aI, cu int32
	var cv, cw, cx, cy, aJ, cz, i, cA, cB, P, Q, cC, aK, cD, cE, cF int32
	var cG, cH, R, cI, cJ, cK, cL, ap, aq, S, aL, cM, cN, cO, cP, cQ int32
	var cR, cS, aM, cT, cU, G, ar, as, cV, aN, at, cW, cX, aO, cY, cZ int32
	var c0, c1, c2, c3, c4, T, c5, c6, c7, aP, aQ, c8, aR, c9, da, aS int32
	var U, g, db, aT, aU, aV, au, V, k, q, dc, aW, aX, W, X, aY int32
	var r, Y, Z, dd, de, df, aZ, a0, H, a1, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, aa, dp, dq, dr, ds, dt, du, dv, dw, a2, a3, dx, dy int32
	var a4, dz, dA, dB, dC, dD, dE, a5, dF, dG, dH, dI, dJ, a6, dK, a7 int32
	var ab, dL, av, a8, aw, a9, ba, bb, bc, bd, be, ac, ad, ae, dM, bf int32
	var bg, dN, bh, bi, bj, af, ag, I, J, K, dO, ah, dP, dQ, dR, dS int32
	var dT, bk, dU, bl, bm, ax, ai, aj, dV, dW, dX, dY, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, dZ, bx, d0, d1, d2, d3, d4, by, d5, d6 int32
	var ay, bz, d7, d8, d9, ea, eb, ec, ed, bA, ee, ef, ak, eg, az, aA int32
	var eh, bB, ei, ej, ek, el, em, en, eo, ep, bC, eq, er, es, et, eu int32
	var s, t, u, v, w, x, y, z, A, B, C, D, ev, ew, ex, ey int32
	var ez, eA, d, eB, eC, eD int32
	_, _ = dQ, dW
	e = 0
	bD = m.G1
	if bD == 2 {
		goto e
	}
	f = l0
	L = l1
	aB = e
	aC = e
	al = e
	am = e
	l = e
	E = e
	aD = e
	n = e
	F = e
	o = e
	p = e
f:
	bV = m.G1
	if bV == 2 {
		goto g
	}
	j = e
h:
	b2 = m.G1
	if b2 == 0 {
		goto i
	}
	N = aB
	h = aC
	ao = aD
j:
	b6 = m.G1
	aE = 0
	if base.B2i32(b6 == aE)|base.B2i32(j == aE) != 0 {
		goto k
	}
	i = am
l:
	cA = m.G1
	if cA == 0 {
		goto m
	}
	P = N
	Q = al
n:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	aR = P
p:
	c9 = m.G1
	if c9 == 0 {
		goto q
	}
	U = aR
	g = Q
r:
	db = m.G1
	if db == 0 {
		goto s
	}
	au = U
	V = h
	k = E
	q = F
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	aW = V
	aX = l
	W = n
	X = o
v:
	aY = au
	r = aW
	Y = aX
	Z = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = m.G1
	if dd != 0 {
		goto x
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if de&32 != 0 {
		goto y
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	aZ = df
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+r)))
	H = a0
	a1 = base.B2i32(a0&1 == 0)
A:
	dg = m.G1
	if a1|dg == 0 {
		goto B
	}
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	a7 = H
D:
	ab = a7
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	a9 = r
	ba = Y
	bb = Z
G:
	bc = ab
	bd = a9
	be = ba
	ac = W
	ad = X
	ae = bb
H:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	af = f
	ag = bc
	I = bd
	J = i
	K = be
J:
	dO = m.G1
	if dO == 0 {
		goto K
	}
	ah = af
L:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	dS = m.G1
	if dS == 0 {
		goto O
	}
	bl = ag
	bm = I
P:
	ax = ah
	ai = bl
	aj = bm
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
S:
	dY = m.G1
	if dY == 0 {
		goto T
	}
	bn = ax
	bo = ai
	bp = aj
	bq = J
	br = K
	bs = k
	bt = ac
	bu = q
	bv = ad
	bw = ae
U:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	m.StepsLeft = b
	return
e:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 52
	bH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = bI
	L = bU
	aB = bJ
	aC = bK
	al = bL
	am = bM
	l = bN
	E = bP
	aD = bO
	n = bQ
	F = bR
	o = bS
	p = bT
	goto f
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = D
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 52
	m.StepsLeft = b
	return
g:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	j = b1
	goto h
i:
	b3 = m.G0
	an = b3 - 16
	m.G0 = an
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	N = b5
	h = an
	ao = an
	goto j
k:
	b7 = m.G1
	if b7 == 2 {
		goto Y
	}
	O = N
Z:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto aa
	}
	aF = 0
ab:
	if base.B2i32(ce == 0)|base.B2i32(aF == 0) != 0 {
		goto ac
	}
	aH = O
ad:
	co = m.G1
	if co == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = m.G1
	if cz == 1 {
		s = f
		t = N
		u = h
		v = al
		w = am
		x = l
		y = E
		z = n
		A = F
		B = o
		C = p
		D = 0
		goto a
	}
	i = aJ
	goto l
Y:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = cd
	goto Z
af:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aG
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aI
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aI
	aJ = 0
	goto b
aa:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aF = cl
	goto ab
ac:
	aG = 0
	m.StepsLeft = b - 1
	cm = Fn4026(m, aG, O)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto af
	}
	aH = cm
	goto ad
ae:
	aJ = aH
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	P = cB
	Q = h + 8
	goto n
o:
	aK = 0
	cD = m.G1
	if cD == 2 {
		goto ag
	}
	ap = P
	aq = 3442
	S = Q
	aL = aK
ah:
	cM = m.G1
	if cM == 2 {
		goto ai
	}
	aM = aK
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	ar = aq
	as = aL
al:
	cV = m.G1
	aN = 0
	if base.B2i32(cV == aN)|base.B2i32(aM == aN) != 0 {
		goto am
	}
	aO = S
an:
	cY = m.G1
	if cY == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = 1
	c8 = m.G1
	if c8 == aQ {
		s = f
		t = P
		u = h
		v = Q
		w = i
		x = l
		y = E
		z = n
		A = F
		B = o
		C = p
		D = aQ
		goto a
	}
	aR = aP
	goto p
ag:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ap = cI
	aq = cJ
	S = cK
	aL = cL
	goto ah
ap:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	aP = 0
	goto c
ai:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aM = cS
	goto aj
ak:
	cU = m.G0
	G = cU - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aq
	ar = G + 8
	as = G
	goto al
am:
	at = 0
	m.StepsLeft = b - 1
	cW = Fn9484(m, ap, 4482, at, ar, at)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto ap
	}
	aO = cW
	goto an
ao:
	m.G0 = as + 16
	aP = aO
	goto c
q:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(da+12)))
	U = base.B2i32(1073741824 <= uint32(aS))
	g = aS
	goto r
s:
	if U != 0 {
		bn = f
		bo = U
		bp = h
		bq = i
		br = l
		bs = E
		bt = n
		bu = F
		bv = o
		bw = p
		goto U
	}
	aT = g << 2
	aU = (aT + 15) & -16
	aV = h - aU
	m.G0 = aV
	au = aU
	V = base.B2i32(g == 0)
	k = aV
	q = aT
	goto t
u:
	if V != 0 {
		bc = au
		bd = V
		be = l
		ac = n
		ad = o
		ae = p
		goto H
	}
	aW = 0
	aX = g
	W = i + 12
	X = i + 20
	goto v
x:
	H = aY
	a1 = Z
	goto A
y:
	aZ = W
	goto z
B:
	ab = H >> 1
	goto E
C:
	di = m.G1
	if di == 2 {
		goto aq
	}
	aa = H
ar:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto as
	}
	a2 = 0
at:
	if base.B2i32(dp == 0)|base.B2i32(a2 == 0) != 0 {
		goto au
	}
	a4 = aa
av:
	dz = m.G1
	if dz == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dK = m.G1
	if dK == 1 {
		s = f
		t = H
		u = r
		v = g
		w = i
		x = Y
		y = k
		z = W
		A = q
		B = X
		C = Z
		D = 2
		goto a
	}
	a7 = a6
	goto D
aq:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aa = do
	goto ar
ax:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = a3
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a5
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aa
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + a5
	a6 = 0
	goto d
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a2 = dw
	goto at
au:
	a3 = 0
	m.StepsLeft = b - 1
	dx = Fn7510(m, aa, a3)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto ax
	}
	a4 = dx
	goto av
aw:
	a6 = a4
	goto d
F:
	av = r + k
	*(*int32)(unsafe.Add(a, uint32(av))) = ab
	a8 = r + 4
	aw = Y - 1
	if aw != 0 {
		aY = ab
		r = a8
		Y = aw
		Z = av
		goto w
	}
	a9 = a8
	ba = aw
	bb = av
	goto G
I:
	bf = 12
	bg = f + bf
	dN = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(dN)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+bf)))
	bj = bi & 3
	af = base.B2i32(bj == 0)
	ag = bi
	I = bh
	J = bj
	K = bg
	goto J
K:
	if af != 0 {
		ax = af
		ai = ag
		aj = I
		goto Q
	}
	ah = 4 - J
	goto L
M:
	m.StepsLeft = b - 1
	dQ = Fn9599(m, I, 27763015, ah)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		s = ah
		t = ag
		u = I
		v = g
		w = J
		x = K
		y = k
		z = ac
		A = q
		B = ad
		C = ae
		D = 3
		goto a
	}
	goto N
O:
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	bk = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	bl = dU
	bm = bk
	goto P
R:
	m.StepsLeft = b - 1
	dW = Fn9599(m, aj, k, q)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		s = ax
		t = ai
		u = aj
		v = g
		w = J
		x = K
		y = k
		z = ac
		A = q
		B = ad
		C = ae
		D = 4
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(L+20))) = g
	*(*int32)(unsafe.Add(a, uint32(L+28))) = ai
	m.G0 = ao + 16
	m.StepsLeft = b
	return
V:
	bx = 0
	d0 = m.G1
	if d0 == 2 {
		goto ay
	}
	ay = 4
	bz = bx
az:
	d7 = m.G1
	if d7 == 2 {
		goto aA
	}
	bA = bx
aB:
	ee = m.G1
	if ee == 0 {
		goto aC
	}
	az = ay
	aA = bz
aD:
	eh = m.G1
	bB = 0
	if base.B2i32(eh == bB)|base.B2i32(bA == bB) != 0 {
		goto aE
	}
aF:
	ej = m.G1
	if ej == 0 {
		goto aG
	}
aH:
	et = m.G1
	if et == 1 {
		s = bn
		t = bo
		u = bp
		v = g
		w = bq
		x = br
		y = bs
		z = bt
		A = bu
		B = bv
		C = bw
		D = 5
		goto a
	}
	goto W
ay:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	d6 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ay = d5
	bz = d6
	goto az
aI:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = az
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aA
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto aH
aA:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bA = ed
	goto aB
aC:
	ef = m.G0
	ak = ef - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = ay
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = g
	eg = *(*int32)(unsafe.Add(a, _consts[4]))
	az = eg
	aA = ak
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5099(m, az, 25350631, aA)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aI
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, C, D, E, F, i, G, H, c, b, I, J, K, L, N, O int32
	var P, j, Q, f, R, k, S, l, T, U, n, o, p, V, W, X int32
	var Y, Z, q, aa, ab, ac, r, s, ad, ae, af, ag, ah, t, ai, aj int32
	var g, e, ak, al, am, an, ao, ap, aq, u, ar, as, v, at, w, au int32
	var av, aw, ax, ay, az, aA, aB, x, aC, aD, aE, aF, aG, aH, y, aI int32
	var z, aJ, aK, aL, aM, aN, aO, aP, A, aQ, aR, aS int32
	var h, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	B = m.G1
	if B == 2 {
		goto b
	}
	c = l0
	b = l1
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	j = 0
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	l = l2
g:
	T = m.G1
	if T == 0 {
		goto h
	}
i:
	ac = m.G1
	r = 0
	if base.B2i32(ac == r)|base.B2i32(j == r) != 0 {
		goto j
	}
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
a:
	m.StepsLeft = d
	return
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 8
	F = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = G
	b = H
	goto c
o:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	m.StepsLeft = d
	return
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	j = P
	goto e
f:
	if l2 != 0 {
		goto p
	}
	base.MemoryFill(m, b, int32(0), int32(120))
q:
	R = 153
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = 8
	aT = *(*int64)(unsafe.Add(a, uint32(c+k)))
	*(*int64)(unsafe.Add(a, uint32(b+k))) = aT
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = S - 14
	goto g
p:
	base.MemoryCopy(m, b, l2, int32(120))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = h
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+80))) = f
	*(*int64)(unsafe.Add(a, uint32(b+32))) = h
	*(*int32)(unsafe.Add(a, uint32(b+108))) = f
	*(*int64)(unsafe.Add(a, uint32(b+88))) = h
	*(*int32)(unsafe.Add(a, uint32(b+96))) = f
	goto q
h:
	switch l {
	case 0:
		goto m
	default:
	case 12:
		goto r
	case 31:
		goto s
	case 36:
		goto t
	case 42:
		goto u
	case 70, 71:
		goto v
	case 79:
		goto w
	case 90:
		goto x
	case 106:
		goto y
	case 108:
		goto z
	case 115:
		goto A
	case 116:
		goto B
	case 122:
		goto C
	case 127:
		goto D
	}
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	m.StepsLeft = d
	return
C:
	ab = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ab
	a2 = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = a2
	m.StepsLeft = d
	return
A:
	q = 28
	aa = *(*int32)(unsafe.Add(a, uint32(c+q)))
	*(*int32)(unsafe.Add(a, uint32(b+q))) = aa
	m.StepsLeft = d
	return
B:
	Z = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Z
	m.StepsLeft = d
	return
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Y
	a1 = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = a1
	m.StepsLeft = d
	return
y:
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = X
	m.StepsLeft = d
	return
x:
	W = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = W
	a0 = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = a0
	m.StepsLeft = d
	return
w:
	aY = *(*int64)(unsafe.Add(a, uint32(c+48)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = aZ
	m.StepsLeft = d
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	m.StepsLeft = d
	return
u:
	V = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = V
	m.StepsLeft = d
	return
t:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if o == 0 {
		goto a
	}
	p = 8
	aX = *(*int64)(unsafe.Add(a, uint32(o+p)))
	*(*int64)(unsafe.Add(a, uint32(b+p))) = aX
	m.StepsLeft = d
	return
s:
	n = 32
	aV = *(*int64)(unsafe.Add(a, uint32(c+n)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(b+n))) = aW
	m.StepsLeft = d
	return
r:
	U = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = U
	aU = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = aU
	m.StepsLeft = d
	return
j:
	s = 0
	ad = m.G1
	if ad == 2 {
		goto E
	}
	g = 25273139
	e = s
F:
	ak = m.G1
	if ak == 2 {
		goto G
	}
	u = s
H:
	ar = m.G1
	if ar == 0 {
		goto I
	}
J:
	at = m.G1
	w = 0
	if base.B2i32(at == w)|base.B2i32(u == w) != 0 {
		goto K
	}
L:
	av = m.G1
	if av == 0 {
		goto M
	}
N:
	aF = m.G1
	if aF == 1 {
		goto o
	}
	goto k
E:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = ai
	e = aj
	goto F
O:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 8
	goto N
G:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	u = aq
	goto H
I:
	as = m.G0
	v = as - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	goto J
K:
	m.StepsLeft = d - 1
	Fn5127(m, g, e)
	a = m.M
	d = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto O
	}
	goto L
M:
	m.StepsLeft = d - 1
	Fn5130(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	y = 28
	aI = *(*int32)(unsafe.Add(a, uint32(c+y)))
	*(*int32)(unsafe.Add(a, uint32(b+y))) = aI
	a3 = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = a3
	z = 24
	aJ = *(*int32)(unsafe.Add(a, uint32(c+z)))
	*(*int32)(unsafe.Add(a, uint32(b+z))) = aJ
	goto a
}
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var aG, c, g, Y, d, j, l, i, Z, aa, v, G, aH, ab, ac, H int32
	var p, I, ad, ae, J, af, aI, ag, ah, ai, aj, K, L, w, ak, al int32
	var am, x, aJ, an, y, N, z, A, aK, B, O, ao, aL, ap, aq, aM int32
	var ar, aN, as, aO, e, q, h, k, n, o, aP, f, at, au, P, Q int32
	var aQ, av, R, r, S, aw, ax, aR, ay, az, aA, aB, T, U, V, aC int32
	var aS, aD, C, W, D, E, aT, F, X, aE, aU, aF, aV, aW, s, t int32
	var u, aX int32
	_, _ = aK, aT
	aG = m.G0
	c = aG - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	Y = 8
	d = *(*int32)(unsafe.Add(a, uint32(l2+Y)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	l = *(*int32)(unsafe.Add(a, uint32(j+Y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	Z = l + i<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(d) {
		goto e
	}
	ai = i - 8
	if uint32(ai) <= uint32(i) {
		goto f
	}
	aj = 0
g:
	K = i
	L = Z - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) <= uint32(aj) {
		goto c
	}
	w = K - 1
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(d) < uint32(ak) {
		K = w
		L = L - 4
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - ak
	al = w + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	e = w
	q = d
	h = g
	k = al
	n = l
	o = j
a:
	aP = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	f = aP + q
	at = n + e<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) <= uint32(f) {
		goto i
	}
	aA = e - 8
	if uint32(aA) <= uint32(e) {
		goto j
	}
	aB = 0
k:
	T = e
	U = at - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(aB) {
		goto d
	}
	V = T - 1
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(f) < uint32(aC) {
		T = V
		U = U - 4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = V
	s = V + h
	t = k
	u = f - aC
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	am = 8
	x = c + am
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j+am)))
	y = 0
	N = aJ - 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(uint32(N-y)>>1) + y
	A = *(*int32)(unsafe.Add(a, uint32(an+z<<2)))
	if d == A {
		goto n
	}
	aK = base.B2i32(uint32(A) < uint32(d))
	if uint32(A) < uint32(d) {
		goto o
	}
	B = y
p:
	if uint32(A) < uint32(d) {
		goto q
	}
	O = z - 1
r:
	if uint32(B) <= uint32(O) {
		y = B
		N = O
		goto m
	}
	ao = B - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + g
	aL = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d - aL
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = ap - g
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = aq
	aM = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	ar = 8
	aN = *(*int32)(unsafe.Add(a, uint32(l2+ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	aO = *(*int32)(unsafe.Add(a, uint32(as+ar)))
	e = aq
	q = aN
	h = aM
	k = ap
	n = aO
	o = as
	goto a
e:
	v = i + 1
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(v) < uint32(G) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - aa
	ab = i + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	e = i
	q = d
	h = g
	k = ab
	n = l
	o = j
	goto a
v:
	ac = i + 9
	if uint32(ac) < uint32(G) {
		goto w
	}
	H = G
x:
	if uint32(H) <= uint32(v) {
		goto c
	}
	p = v
	I = l + i<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = I + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(d) < uint32(ae) {
		goto z
	}
	if ae == d {
		goto A
	}
	ah = p + 1
	if H != ah {
		p = ah
		I = ad
		goto y
	}
	goto c
t:
	aH = *(*int32)(unsafe.Add(a, uint32(l+v<<2)))
	if uint32(aH) <= uint32(d) {
		goto v
	}
	goto u
w:
	H = ac
	goto x
z:
	J = p - 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = J
	af = J + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - aI
	e = J
	q = d
	h = g
	k = af
	n = l
	o = j
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ag = p + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	e = p
	q = d
	h = g
	k = ag
	n = l
	o = j
	goto a
f:
	aj = ai
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = g + z
	goto s
o:
	B = z + 1
	goto p
q:
	O = N
	goto r
d:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	C = 0
	W = aS - 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(uint32(W-C)>>1) + C
	E = *(*int32)(unsafe.Add(a, uint32(aD+D<<2)))
	if f == E {
		goto C
	}
	aT = base.B2i32(uint32(E) < uint32(f))
	if uint32(E) < uint32(f) {
		goto D
	}
	F = C
E:
	if uint32(E) < uint32(f) {
		goto F
	}
	X = D - 1
G:
	if uint32(F) <= uint32(X) {
		C = F
		W = X
		goto B
	}
	aE = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + h
	aU = *(*int32)(unsafe.Add(a, uint32(aD+aE<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f - aU
H:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = aF - h
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aF
	t = aV
	u = aW
	goto b
i:
	P = e + 1
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(P) < uint32(Q) {
		goto I
	}
J:
	s = e + h
	t = k
	u = f - au
	goto b
K:
	av = e + 9
	if uint32(av) < uint32(Q) {
		goto L
	}
	R = Q
M:
	if uint32(R) <= uint32(P) {
		goto d
	}
	r = e
	S = n + e<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = S + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(f) < uint32(ax) {
		goto O
	}
	if ax == f {
		goto P
	}
	az = r + 1
	if R-1 != az {
		r = az
		S = aw
		goto N
	}
	goto d
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(n+P<<2)))
	if uint32(aQ) <= uint32(f) {
		goto K
	}
	goto J
L:
	R = av
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = r
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	s = r + h
	t = k
	u = f - aR
	goto b
P:
	ay = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = ay
	s = ay + h
	t = k
	u = 0
	goto b
j:
	aB = aA
	goto k
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h + D
	goto H
D:
	F = D + 1
	goto E
F:
	X = W
	goto G
}
func Fn7501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, b8, b9, ca, cb, cc, G, cd, ce, cf, cg, h, c, aW, aX, ch int32
	var ci, cj, ck, cl, cm, cn, l, co, cp, aY, R, d, cq, ao, S, z int32
	var H, ap, aZ, T, cr, a0, cs, s, ct, U, cu, a1, aq, cv, cw, cx int32
	var cy, cz, ar, cA, cB, cC, I, a2, a3, cD, cE, cF, cG, cH, cI, cJ int32
	var a4, cK, a5, cL, V, W, cM, a6, as, cN, cO, t, cP, at, a7, cQ int32
	var a8, a9, cR, cS, cT, cU, cV, cW, au, cX, cY, cZ, ba, c0, J, c1 int32
	var c2, bb, c3, av, c4, X, Y, c5, bc, bd, aw, be, bf, bg, bh, ax int32
	var Z, bi, bj, bk, ay, aa, bl, bm, az, bn, bo, ab, bp, c6, A, i int32
	var c7, aA, c8, c9, da, db, dc, B, dd, de, df, dg, dh, di, aB, ac int32
	var ad, ae, bq, br, dj, dk, dl, dm, dn, do, dp, aC, dq, dr, aD, bs int32
	var ds, dt, du, af, ag, aE, dv, bt, bu, dw, dx, n, dy, dz, bv, ah int32
	var ai, aF, dA, bw, bx, by, dB, bz, bA, bB, bC, dC, bD, dD, dE, bE int32
	var bF, bG, bH, dF, dG, dH, dI, dJ, dK, C, dL, dM, dN, bI, dO, e int32
	var dP, dQ, aG, aj, dR, dS, dT, K, L, D, dU, ak, N, dV, bJ, dW int32
	var dX, dY, dZ, al, d0, bK, d1, d2, bL, o, p, j, d3, aH, aI, aJ int32
	var d4, bM, d5, d6, d7, d8, d9, ea, eb, bN, ec, ed, ee, ef, eg, eh int32
	var ei, bO, ej, ek, aK, el, bP, bQ, em, en, eo, ep, eq, er, es, bR int32
	var et, eu, ev, ew, ex, ey, ez, u, v, w, x, eA, eB, eC, eD, eE int32
	var eF, O, eG, eH, eI int32
	var eJ, g, f, q, bS, bT, P, bU, aL, bV, bW, k, E, r, aM, y float64
	var Q, aN, F, bX, bY, bZ, b0, aO, b1, b2, b3, aP, aQ, aR, b4, b5 int64
	var aS, aT, am, aU, b6, aV, b7 int64
	an = 0
	b8 = m.G1
	if b8 == 2 {
		goto n
	}
	h = l0
	c = l1
	aW = an
	aX = an
	g = float64(0)
o:
	ch = m.G1
	if ch == 2 {
		goto p
	}
	l = an
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	R = aW
	d = aX
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	T = R
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	s = T
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	U = h
y:
	cu = m.G1
	a1 = 0
	if base.B2i32(cu == a1)|base.B2i32(l == a1) != 0 {
		goto z
	}
	J = U
A:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	av = s
C:
	c4 = m.G1
	if c4 == 0 {
		o = J
		p = c
		j = av
		r = g
		goto a
	}
	X = J
	Y = av
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	A = X
	i = c
	k = g
F:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	e = Y
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
	aj = A
J:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
L:
	dT = m.G1
	if dT == 0 {
		o = aj
		p = i
		j = e
		r = k
		goto a
	}
	K = aj
	L = i
	D = e
	E = k
d:
	dU = m.G1
	if dU == 0 {
		goto M
	}
	ak = K
	N = L
N:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
P:
	dX = m.G1
	if dX == 0 {
		goto Q
	}
	al = ak
R:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
	bL = D
T:
	o = al
	p = N
	j = bL
	r = E
a:
	d3 = m.G1
	if d3 == 0 {
		goto U
	}
	aH = o
	aI = p
	aJ = j
	aM = r
f:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(l == 6) != 0 {
		goto V
	}
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eJ = *(*float64)(unsafe.Add(a, uint32(G)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = cd
	c = cg
	aW = ce
	aX = cf
	g = eJ
	goto o
b:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = x
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(O)+16)) = y
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 24
	m.StepsLeft = b
	return 0
p:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	l = cn
	goto q
r:
	cp = m.G0
	aY = cp - 16
	m.G0 = aY
	R = base.B2i32(c&1 == 0)
	d = aY
	goto s
t:
	if R != 0 {
		T = base.B2i32(c == 0)
		goto u
	}
	if c == 1 {
		aH = h
		aI = c
		aJ = R
		aM = g
		goto f
	}
	ao = 1
	S = h >> (uint(ao) % 32)
	z = c >> (uint(ao) % 32)
	if base.B2i32(S == -1073741824)&base.B2i32(z == -1) != 0 {
		o = S
		p = z
		j = ao
		r = g
		goto a
	}
	H = base.I32_rem_s(S, z)
	if 0 < z {
		goto Y
	}
	if H <= 0 {
		ap = H
		goto g
	}
Z:
	ap = z + H
g:
	aZ = 1
	o = S
	p = z
	j = ap<<(uint(aZ)%32) | aZ
	r = g
	goto a
Y:
	if H < 0 {
		goto Z
	}
	ap = H
	goto g
v:
	if T != 0 {
		K = h
		L = c
		D = T
		E = g
		goto d
	}
	a0 = c & 2
	if a0 != 0 {
		K = h
		L = c
		D = a0
		E = g
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cs&31 - 4
	goto w
x:
	switch s {
	case 0:
		X = h
		Y = s
		goto D
	default:
		K = h
		L = c
		D = s
		E = g
		goto d
	case 6:
	}
	U = h >> 1
	goto y
z:
	aq = 0
	cv = m.G1
	if cv == 2 {
		goto aa
	}
	I = U
	a2 = aq
	a3 = aq
ab:
	cD = m.G1
	if cD == 2 {
		goto ac
	}
	a4 = aq
ad:
	cK = m.G1
	if cK == 0 {
		goto ae
	}
	V = a2
	W = a3
af:
	cM = m.G1
	a6 = 0
	if base.B2i32(cM == a6)|base.B2i32(a4 == a6) != 0 {
		goto ag
	}
	t = V
ah:
	cP = m.G1
	if cP == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c0 = m.G1
	if c0 == 1 {
		u = U
		v = c
		w = s
		y = g
		x = 0
		goto b
	}
	J = ba
	goto A
aa:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	I = cA
	a2 = cB
	a3 = cC
	goto ab
aj:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = W
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	ba = 0
	goto h
ac:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a4 = cJ
	goto ad
ae:
	a5 = I >> 31
	cL = *(*int32)(unsafe.Add(a, _consts[38]))
	V = cL
	W = a5 ^ I - a5
	goto af
ag:
	as = 1
	m.StepsLeft = b - 1
	cN = Fn4236(m, V, as, as)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == as {
		goto aj
	}
	t = cN
	goto ah
ai:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at&16384 != 0 {
		goto ak
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = W
	a8 = at
	a9 = 1
al:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = a9
	if I < 0 {
		goto am
	}
an:
	ba = t
	goto h
ak:
	a7 = at&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	a8 = a7
	a9 = W
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(t))) = a8 & -8193
	goto an
B:
	m.StepsLeft = b - 1
	c2 = Fn4323(m, J, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c3 = m.G1
	if c3 == bb {
		u = J
		v = c
		w = s
		y = g
		x = bb
		goto b
	}
	av = c2
	goto C
E:
	f = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_eq(f, f) != 0 {
		goto ao
	}
	bW = f
ap:
	bp = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	c6 = *(*int32)(unsafe.Add(a, _consts[66]))
	A = bp
	i = c6
	k = bW
	goto F
ao:
	if base.F64_eq(f, float64(0)) != 0 {
		aH = X
		aI = c
		aJ = Y
		aM = f
		goto f
	}
	bc = X >> 1
	q = base.F64_convert_i32_s(bc)
	Q = base.I64_reinterpret_f64(f)
	aN = Q << 1
	if aN == 0 {
		goto i
	}
	if base.F64_ne(f, f) != 0 {
		goto i
	}
	F = base.I64_reinterpret_f64(q)
	bd = 2047
	aw = base.I32_wrap_i64(int64(uint64(F)>>52)) & bd
	if aw != bd {
		goto aq
	}
i:
	bS = base.F64_mul(q, f)
	P = base.F64_div(bS, bS)
c:
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ar
	}
	bU = q
as:
	if bc != 0 {
		goto at
	}
	aL = q
au:
	if base.F64_lt(base.F64_mul(f, aL), float64(0)) != 0 {
		goto av
	}
	bV = math.Float64frombits(uint64(0x8000000000000000))
aw:
	bW = base.F64_add(aL, bV)
	goto ap
aq:
	bX = F << 1
	if uint64(bX) <= uint64(aN) {
		goto ax
	}
	be = base.I32_wrap_i64(int64(uint64(Q)>>52)) & 2047
	if aw == 0 {
		goto ay
	}
	Z = aw
	aO = F&4503599627370495 | 4503599627370496
az:
	if be == 0 {
		goto aA
	}
	aa = be
	aP = Q&4503599627370495 | 4503599627370496
aB:
	if aa < Z {
		goto aC
	}
	aS = aO
	az = Z
aD:
	aT = aS - aP
	if aT < 0 {
		am = aS
		goto j
	}
	if aT != 0 {
		am = aT
		goto j
	}
	P = base.F64_mul(q, float64(0))
	goto c
ax:
	if aN == bX {
		goto aE
	}
	bT = q
aF:
	P = bT
	goto c
aE:
	bT = base.F64_mul(q, float64(0))
	goto aF
ay:
	bf = 0
	bY = F << 12
	if 0 <= bY {
		goto aG
	}
	ax = bf
aH:
	Z = ax
	aO = F << (uint(base.I64_extend_i32_u(1-ax)) % 64)
	goto az
aG:
	bZ = bY
	bg = bf
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = bg - 1
	b0 = bZ << 1
	if 0 <= b0 {
		bZ = b0
		bg = bh
		goto aI
	}
	ax = bh
	goto aH
aA:
	bi = 0
	b1 = Q << 12
	if 0 <= b1 {
		goto aJ
	}
	ay = bi
aK:
	aa = ay
	aP = Q << (uint(base.I64_extend_i32_u(1-ay)) % 64)
	goto aB
aJ:
	b2 = b1
	bj = bi
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bj - 1
	b3 = b2 << 1
	if 0 <= b3 {
		b2 = b3
		bj = bk
		goto aL
	}
	ay = bk
	goto aK
aC:
	aQ = aO
	bl = Z
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ - aP
	if aR < 0 {
		b4 = aQ
		goto k
	}
	if aR != 0 {
		b4 = aR
		goto k
	}
	P = base.F64_mul(q, float64(0))
	goto c
aN:
	aS = b5
	az = aa
	goto aD
k:
	b5 = b4 << 1
	bm = bl - 1
	if aa < bm {
		aQ = b5
		bl = bm
		goto aM
	}
	goto aN
j:
	if uint64(am) <= 4503599627370495 {
		goto aO
	}
	aV = am
	ab = az
aP:
	if 0 < ab {
		goto aQ
	}
	b7 = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(1-ab)) % 64))
aR:
	P = base.F64_reinterpret_i64(F&int64(-9223372036854775807-1) | b7)
	goto c
aO:
	aU = am
	bn = az
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = bn - 1
	b6 = aU << 1
	if uint64(aU) < 2251799813685248 {
		aU = b6
		bn = bo
		goto aS
	}
	aV = b6
	ab = bo
	goto aP
aQ:
	b7 = aV - 4503599627370496 | base.I64_extend_i32_u(ab)<<52
	goto aR
ar:
	bU = P
	goto as
at:
	aL = bU
	goto au
av:
	bV = f
	goto aw
G:
	aA = 0
	c8 = m.G1
	if c8 == 2 {
		goto aT
	}
	aB = A
	ac = i
	ad = 4
	ae = 20
	bq = aA
	br = aA
aU:
	dj = m.G1
	if dj == 2 {
		goto aV
	}
	aC = aA
aW:
	dq = m.G1
	if dq == 0 {
		goto aX
	}
	af = aB
	ag = bq
	aE = br
aY:
	dv = m.G1
	bt = 0
	if base.B2i32(dv == bt)|base.B2i32(aC == bt) != 0 {
		goto aZ
	}
	n = af
a0:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto a1
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if n&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah&31 != 26 {
		goto e
	}
	if ah&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah & -131078
	bx = ah
	by = bv
a2:
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	bz = bx
	bA = by
	bB = base.B2i32(dB&64 == 0)
a3:
	if bB != 0 {
		goto a4
	}
	bC = 1
a5:
	if bC != 0 {
		goto a6
	}
a7:
	dE = m.G1
	if dE == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dO = m.G1
	if dO == 1 {
		u = A
		v = i
		w = Y
		y = k
		x = 2
		goto b
	}
	e = bI
	goto H
aT:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 24
	dc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	de = *(*int32)(unsafe.Add(a, uint32(B)+8))
	df = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+20))
	di = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aB = dd
	ac = di
	ad = de
	ae = df
	bq = dg
	br = dh
	goto aU
m:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bH
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aE
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 24
	bI = 0
	goto l
aV:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aC = dp
	goto aW
aX:
	dr = m.G0
	aD = dr - 16
	m.G0 = aD
	bs = 12
	ds = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+bs)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+328)))
	af = du
	ag = aD
	aE = aD + bs
	goto aY
aZ:
	bu = 1
	m.StepsLeft = b - 1
	dw = Fn5662(m, af, ac, ad, bu, ae, aE)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == bu {
		bE = af
		bF = ad
		bG = ae
		bH = 0
		goto m
	}
	n = dw
	goto a0
a1:
	bz = ad
	bA = ae
	bB = ac
	goto a3
e:
	ai = int32(uint32(bv-12) >> 2)
	aF = 127
	dA = base.B2i32(uint32(ai) < uint32(aF))
	if uint32(ai) < uint32(aF) {
		goto a9
	}
	bw = aF
ba:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bw<<19 | 1610612736
	bx = dA
	by = ai
	goto a2
a9:
	bw = ai
	goto ba
a4:
	bC = dy
	goto a5
a6:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aC == 1) != 0 {
		goto bb
	}
bc:
	goto a7
bb:
	m.StepsLeft = b - 1
	Fn5663(m, n)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dD = m.G1
	if dD == bD {
		bE = n
		bF = bz
		bG = bA
		bH = bD
		goto m
	}
	goto bc
a8:
	m.G0 = ag + 16
	bI = n
	goto l
I:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = k
	if e == 0 {
		o = A
		p = i
		j = e
		r = k
		goto a
	}
	if e&3 != 0 {
		o = A
		p = i
		j = e
		r = k
		goto a
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aG = dQ & 8
	if aG != 0 {
		o = aG
		p = i
		j = e
		r = k
		goto a
	}
	aj = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn10641(m, e)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		u = aj
		v = i
		w = e
		y = k
		x = 3
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	ak = d + 12
	N = d + 8
	goto N
O:
	bJ = 1
	m.StepsLeft = b - 1
	Fn7463(m, ak, N, bJ)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bJ {
		u = ak
		v = N
		w = D
		y = E
		x = 4
		goto b
	}
	goto P
Q:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = dZ
	goto R
S:
	bK = 1
	m.StepsLeft = b - 1
	d1 = Fn10915(m, al, 37, bK, d)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bK {
		u = al
		v = N
		w = D
		y = E
		x = 5
		goto b
	}
	bL = d1
	goto T
U:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
V:
	bM = 0
	d5 = m.G1
	if d5 == 2 {
		goto bd
	}
	bN = bM
be:
	ec = m.G1
	if ec == 2 {
		goto bf
	}
	bO = bM
bg:
	ej = m.G1
	if ej == 0 {
		goto bh
	}
	aK = bN
bi:
	el = m.G1
	bP = 0
	if base.B2i32(el == bP)|base.B2i32(bO == bP) != 0 {
		goto bj
	}
bk:
	en = m.G1
	if en == 0 {
		goto bl
	}
bm:
	ey = m.G1
	if ey == 1 {
		u = aH
		v = aI
		w = aJ
		y = aM
		x = 6
		goto b
	}
	goto W
bd:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bN = eb
	goto be
bn:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bQ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bR = 4
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + bR
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = aK
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + bR
	goto bm
bf:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bO = ei
	goto bg
bh:
	ek = *(*int32)(unsafe.Add(a, _consts[68]))
	aK = ek
	goto bi
bj:
	bQ = 0
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25342563, bQ)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7686(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, aY, aZ, a0, a1, a2, h, a3, a4, a5, a6, a7, a8, a9, ba, b int32
	var c, ar, B, as, i, at, e, bb, bc, bd, be, bf, bg, bh, n, bi int32
	var bj, au, o, f, C, bk, P, Q, bl, av, p, q, aw, bm, ax, bn int32
	var ay, az, bo, aA, bp, aB, aj, aC, aD, ak, R, D, bq, aE, al, br int32
	var aF, am, bs, bt, bu, bv, bw, aG, bx, by, aH, aI, bz, bA, bB, bC int32
	var bD, bE, bF, aJ, bG, bH, aK, bI, S, T, bJ, bK, aL, U, bL, aM int32
	var bM, bN, aN, an, bO, bP, bQ, bR, bS, bT, bU, aO, bV, bW, bX, aP int32
	var bY, g, bZ, b0, b1, b2, aQ, r, V, b3, ao, b4, W, E, F, b5 int32
	var b6, aR, b7, X, b8, b9, aS, s, Y, Z, aa, aT, ca, aU, t, u int32
	var v, ab, cb, cc, ac, cd, ce, cf, G, cg, aV, ch, ci, cj, ap, aW int32
	var ck, aX, w, x, y, l, z, A, cl, ad, ae, af, ag, ah, ai, cm int32
	var cn, aq, co, cp, cq, H, I, J, K, L, N, O, cr, cs, ct, cu int32
	var cv, cw, j, cx, cy, cz int32
	k = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	b = l0
	c = l1
	ar = k
	B = k
	as = k
	i = k
	at = k
	e = k
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	n = k
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	o = ar
	f = as
	C = at
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	ak = o
	R = B
	D = i
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	al = ak
s:
	br = m.G1
	aF = 0
	if base.B2i32(br == aF)|base.B2i32(n == aF) != 0 {
		goto t
	}
	g = R
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	r = al
	V = D
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	W = g
	E = V
	F = e
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	X = W
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	aS = r
C:
	s = aS
	Y = X
	Z = E
	aa = F
d:
	if s != 0 {
		goto D
	}
	aT = c + 16
E:
	ca = m.G1
	if ca != 0 {
		goto F
	}
	aU = aT
G:
	t = Y
	u = Z
	v = aa
	ab = aU
f:
	cb = m.G1
	if cb == 0 {
		goto H
	}
	ac = ab
I:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 2) != 0 {
		goto J
	}
	G = ac
K:
	cg = m.G1
	if G != 0 {
		goto L
	}
	aV = 1
M:
	if aV == 0 {
		w = b
		x = G
		y = t
		l = f
		z = u
		A = v
		goto a
	}
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto N
	}
	ap = b
O:
	if ap != 0 {
		goto P
	}
	aW = 2
Q:
	ck = m.G1
	if ck != 0 {
		goto R
	}
	aX = aW
S:
	w = ap
	x = G
	y = t
	l = aX
	z = u
	A = v
a:
	cl = m.G1
	if cl == 0 {
		goto T
	}
	ad = w
	ae = x
	af = y
	ag = l
	ah = z
	ai = A
e:
	cm = m.G1
	if cm == 0 {
		goto U
	}
	aq = ad
V:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 4) != 0 {
		goto W
	}
X:
	cq = m.G1
	if cq == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = a3
	c = ba
	ar = a4
	B = a5
	as = a6
	i = a7
	at = a8
	e = a9
	goto k
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 32
	m.StepsLeft = d
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	n = bh
	goto m
n:
	bj = m.G0
	au = bj - 16
	m.G0 = au
	o = base.B2i32(b == c)
	f = 6
	C = au
	goto o
p:
	if o != 0 {
		w = b
		x = o
		y = B
		l = f
		z = i
		A = e
		goto a
	}
	if c == 0 {
		ad = b
		ae = o
		af = B
		ag = f
		ah = i
		ai = e
		goto e
	}
	if c&3 != 0 {
		ad = b
		ae = o
		af = B
		ag = f
		ah = i
		ai = e
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = P & 31
	if Q != 2 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl&31 != 2 {
		goto c
	}
	av = 88
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+av))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b+av))))
	if uint32(p) < uint32(q) {
		goto Z
	}
	if uint32(p) <= uint32(q) {
		w = b
		x = p
		y = q
		l = 2
		z = i
		A = e
		goto a
	}
	az = 2
	bo = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aA = *(*int32)(unsafe.Add(a, uint32(bo+q<<(uint(az)%32))))
	bp = base.B2i32(aA == b)
	if aA == b {
		goto aa
	}
	aB = az
ab:
	w = bp
	x = p
	y = q
	l = aB
	z = i
	A = e
	goto a
c:
	aj = base.B2i32(P&30 == 2)
	if aj == 0 {
		goto ac
	}
	aD = Q
ad:
	ak = base.B2i32(P&65536 == 0)
	R = aD
	D = aj
	goto q
Z:
	aw = 2
	bm = *(*int32)(unsafe.Add(a, uint32(b+52)))
	ax = *(*int32)(unsafe.Add(a, uint32(bm+p<<(uint(aw)%32))))
	bn = base.B2i32(c == ax)
	if c == ax {
		goto ae
	}
	ay = aw
af:
	w = bn
	x = p
	y = q
	l = ay
	z = i
	A = e
	goto a
ae:
	ay = 6
	goto af
aa:
	aB = 0
	goto ab
ac:
	aC = base.B2i32(Q != 28)
	if Q != 28 {
		ad = b
		ae = P
		af = aC
		ag = f
		ah = aj
		ai = e
		goto e
	}
	aD = aC
	goto ad
r:
	if ak == 0 {
		goto ag
	}
ah:
	t = R
	u = D
	v = e
	ab = c + 16
	goto f
ai:
	al = aE
	goto s
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aE != 0 {
		goto ai
	}
	goto ah
t:
	am = 0
	bs = m.G1
	if bs == 2 {
		goto aj
	}
	aH = am
	aI = am
ak:
	bz = m.G1
	if bz == 2 {
		goto al
	}
	aJ = am
am:
	bG = m.G1
	if bG == 0 {
		goto an
	}
	S = aH
	T = aI
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	U = S
aq:
	bL = m.G1
	aM = 0
	if base.B2i32(bL == aM)|base.B2i32(aJ == aM) != 0 {
		goto ar
	}
	aN = U
as:
	an = aN
g:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G1
	if bY == 1 {
		H = b
		I = al
		J = R
		K = f
		L = D
		N = e
		O = 0
		goto b
	}
	g = aP
	goto u
aj:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	by = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = bx
	aI = by
	goto ak
au:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = U
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = T
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	aP = 0
	goto h
al:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aJ = bF
	goto am
an:
	bH = m.G0
	aK = bH - 16
	m.G0 = aK
	bI = *(*int32)(unsafe.Add(a, _consts[69]))
	S = bI
	T = aK
	goto ao
ap:
	if S == 0 {
		goto av
	}
	bK = *(*int32)(unsafe.Add(a, _consts[70]))
	if bK == 0 {
		an = S
		goto g
	}
	m.StepsLeft = d - 1
	aL = Fn11174(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aL
	U = aL
	goto aq
av:
	an = 28502544
	goto g
ar:
	m.StepsLeft = d - 1
	bM = Fn11228(m, U)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto au
	}
	aN = bM
	goto as
at:
	m.G0 = T + 16
	aP = an
	goto h
v:
	if g == 0 {
		goto i
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if b0 != 0 {
		goto i
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if b1 == 0 {
		t = g
		u = D
		v = e
		ab = c + 16
		goto f
	}
i:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aQ = 0
	r = aQ
	V = base.B2i32(b2&1 == aQ)
	goto w
x:
	if V != 0 {
		s = r
		Y = g
		Z = V
		aa = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ao == 0 {
		s = r
		Y = g
		Z = ao
		aa = e
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	W = b4
	E = ao
	F = C + 12
	goto y
z:
	m.StepsLeft = d - 1
	b6 = Fn9464(m, E, W, F)
	a = m.M
	d = m.StepsLeft
	aR = 1
	b7 = m.G1
	if b7 == aR {
		H = b
		I = r
		J = W
		K = f
		L = E
		N = F
		O = aR
		goto b
	}
	X = b6
	goto A
B:
	if X == 0 {
		s = r
		Y = X
		Z = E
		aa = F
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aS = b9
	goto C
D:
	aT = s
	goto E
F:
	aU = s
	goto G
H:
	cc = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	ac = cc
	goto I
J:
	m.StepsLeft = d - 1
	ce = Fn7677(m, b, ac)
	a = m.M
	d = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		H = b
		I = ac
		J = t
		K = f
		L = u
		N = v
		O = 2
		goto b
	}
	G = ce
	goto K
L:
	aV = cg
	goto M
N:
	m.StepsLeft = d - 1
	ci = Fn7677(m, c, b)
	a = m.M
	d = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		H = b
		I = G
		J = t
		K = f
		L = u
		N = v
		O = 3
		goto b
	}
	ap = ci
	goto O
P:
	aW = 0
	goto Q
R:
	aX = f
	goto S
T:
	m.G0 = C + 16
	m.StepsLeft = d
	return l
U:
	cn = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = cn
	goto V
W:
	m.StepsLeft = d - 1
	Fn5099(m, aq, 25269351, 0)
	a = m.M
	d = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		H = aq
		I = ae
		J = af
		K = ag
		L = ah
		N = ai
		O = 4
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX, aY, aZ, f, e, d int32
	var aa, ab, ac, a0, a1, a2, a3, a4, a5, a6, j, a7, a8, ad, ae, k int32
	var af, l, c, a9, ba, bb, ag, bc, bd, n, be, ah, ai, aj, bf, bg int32
	var J, K, bh, bi, ak, bj, o, bk, al, am, an, bl, bm, L, ao, bn int32
	var bo, A, bp, B, bq, ap, br, aq, z, N, C, bs, D, bt, bu, bv int32
	var E, bw, bx, ar, as, at, by, au, av, bz, bA, O, aw, ax, ay, bB int32
	var P, bC, bD, az, bE, bF, Q, R, S, T, bG, bH, bI, bJ, bK, bL int32
	var bM, aA, bN, bO, U, F, bP, bQ, bR, bS, bT, bU, bV, aB, bW, bX int32
	var aC, bY, aD, bZ, b0, b1, b2, b3, b4, b5, b6, aE, b7, b8, b9, ca int32
	var cb, aF, V, W, X, cc, G, cd, ce, cf, cg, ch, ci, aG, cj, ck int32
	var Y, H, cl, cm, cn, co, cp, cq, cr, aH, cs, ct, aI, cu, aJ, cv int32
	var cw, cx, cy, cz, cA, cB, cC, aK, cD, cE, cF, cG, cH, p, q, g int32
	var h, cI, aL, cJ, I, Z, cK, aM, cL, cM, cN, aN, cO, cP, aO, i int32
	var cQ, s, t, u, v, w, cR, cS, cT, cU, cV, cW, x, cX, cY, cZ int32
	y = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	f = l0
	e = l1
	d = l2
	aa = y
	ab = y
	ac = y
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	j = y
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	k = aa
	af = y
	l = ab
	c = ac
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
m:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(j == ag) != 0 {
		goto n
	}
	n = k
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	K = n
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	o = K
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	ao = o
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	A = ao
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	B = d
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	z = f
	N = B
	C = A
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	D = c
C:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	E = z
E:
	bw = m.G1
	if bw == 0 {
		goto F
	}
	ar = E
G:
	as = ar
	at = D
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	O = as
	aw = N
	ax = C
	ay = at
J:
	bB = m.G1
	if bB == 0 {
		goto K
	}
	Q = O
	R = aw
	S = ax
	T = ay
L:
	bG = m.G1
	if bG == 0 {
		goto M
	}
N:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 3) != 0 {
		goto O
	}
P:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	aF = Q
	V = R
	W = S
	X = T
R:
	cc = m.G1
	if cc == 0 {
		goto S
	}
	G = aF
T:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 4) != 0 {
		goto U
	}
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	p = G
	q = V
	g = W
	h = X
b:
	cI = m.G1
	if cI == 0 {
		goto X
	}
	I = p
	Z = q
Y:
	cK = m.G1
	if I != 0 {
		goto Z
	}
	aM = 1
aa:
	if aM != 0 {
		goto ab
	}
ac:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
	aO = h
ae:
	i = aO
a:
	cQ = m.G1
	if cQ == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	f = aU
	e = aV
	d = aW
	aa = aX
	ab = aZ
	ac = aY
	goto g
c:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = w
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j = a6
	goto i
j:
	a8 = m.G0
	ad = a8 - 32
	m.G0 = ad
	ae = int32(uint32(d)>>8) & 255
	k = 0
	af = ae - 101
	l = ad
	c = ae
	goto k
l:
	switch af {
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
		K = k
		goto q
	case 16:
		ao = k
		goto u
	default:
		A = k
		goto w
	}
	goto m
ag:
	ba = *(*int32)(unsafe.Add(a, _consts[71]))
	p = f
	q = d
	g = ba
	h = c
	goto b
n:
	m.StepsLeft = b - 1
	bc = Fn4624(m, 25313511)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		s = f
		t = d
		u = k
		v = c
		w = 0
		goto c
	}
	n = bc
	goto o
p:
	ah = base.B2i32(n < 0)
	if n < 0 {
		Q = ah
		R = d
		S = n
		T = c
		goto L
	}
	ai = 0
	if n < ai {
		J = ai
		goto d
	}
	aj = n & 16777215
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	if bf <= aj {
		J = 0
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[6])))
	J = bg
d:
	p = ah
	q = d
	g = J
	h = c
	goto b
r:
	m.StepsLeft = b - 1
	bi = Fn4624(m, 25317956)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bj = m.G1
	if bj == ak {
		s = f
		t = d
		u = K
		v = c
		w = ak
		goto c
	}
	o = bi
	goto s
t:
	al = base.B2i32(o < 0)
	if o < 0 {
		aF = al
		V = d
		W = o
		X = c
		goto R
	}
	am = 0
	if o < am {
		L = am
		goto e
	}
	an = o & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	if bl <= an {
		L = 0
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[6])))
	L = bm
e:
	p = al
	q = d
	g = L
	h = c
	goto b
v:
	bo = *(*int32)(unsafe.Add(a, _consts[72]))
	p = f
	q = d
	g = bo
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
		O = f
		aw = B
		ax = A
		ay = c
		goto J
	}
	ap = e + 4
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	z = base.B2i32(br == aq)
	N = aq
	C = ap
	goto A
B:
	if z != 0 {
		as = z
		at = c
		goto H
	}
	D = 110
	goto C
D:
	m.StepsLeft = b - 1
	bu = Fn8043(m, e)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		s = z
		t = N
		u = C
		v = D
		w = 2
		goto c
	}
	E = bu
	goto E
F:
	bx = base.B2i32(E != 1)
	if E != 1 {
		i = D
		goto a
	}
	ar = bx
	goto G
I:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[71]))
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if av == bz {
		i = au
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA != 1 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = av
	i = au
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ai
K:
	P = 0
	bC = *(*int32)(unsafe.Add(a, uint32(O+156)))
	bD = *(*int32)(unsafe.Add(a, _consts[73]))
	if bC != bD {
		i = P
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[71]))
	bE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if az == bE {
		i = P
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if bF != 1 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = az
	i = P
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ak
M:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25313511
	goto N
O:
	bI = m.G1
	if bI == 2 {
		goto al
	}
	U = 25206801
	F = l
am:
	bP = m.G1
	if bP == 2 {
		goto an
	}
	aB = 0
ao:
	bW = m.G1
	if bW == 0 {
		goto ap
	}
aq:
	bY = m.G1
	aD = 0
	if base.B2i32(bY == aD)|base.B2i32(aB == aD) != 0 {
		goto ar
	}
as:
	b0 = m.G1
	if b0 == 0 {
		goto at
	}
au:
	ca = m.G1
	if ca == 1 {
		s = Q
		t = R
		u = S
		v = T
		w = 3
		goto c
	}
	goto P
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	U = bN
	F = bO
	goto am
av:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = U
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = F
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	goto au
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aB = bV
	goto ao
ap:
	bX = m.G0
	aC = bX - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = F
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5127(m, U, F)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto av
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25317956
	G = l + 16
	goto T
U:
	ce = m.G1
	if ce == 2 {
		goto aw
	}
	Y = 25206801
	H = G
ax:
	cl = m.G1
	if cl == 2 {
		goto ay
	}
	aH = 0
az:
	cs = m.G1
	if cs == 0 {
		goto aA
	}
aB:
	cu = m.G1
	aJ = 0
	if base.B2i32(cu == aJ)|base.B2i32(aH == aJ) != 0 {
		goto aC
	}
aD:
	cw = m.G1
	if cw == 0 {
		goto aE
	}
aF:
	cG = m.G1
	if cG == 1 {
		s = G
		t = V
		u = W
		v = X
		w = 4
		goto c
	}
	goto V
aw:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	ck = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Y = cj
	H = ck
	goto ax
aG:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = Y
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = H
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	goto aF
ay:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aH = cr
	goto az
aA:
	ct = m.G0
	aI = ct - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = H
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5127(m, Y, H)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aG
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aL = e + 4
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	I = base.B2i32(g == cJ)
	Z = aL
	goto Y
Z:
	aM = cK
	goto aa
ab:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 5) != 0 {
		goto aH
	}
	aN = I
aI:
	cO = m.G1
	if base.B2i32(cO == 0)&base.B2i32(aN != 1) != 0 {
		i = h
		goto a
	}
	goto ac
aH:
	m.StepsLeft = b - 1
	cM = Fn8043(m, e)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		s = I
		t = Z
		u = g
		v = h
		w = 5
		goto c
	}
	aN = cM
	goto aI
ad:
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	aO = 0
	goto ae
af:
	m.G0 = l + 32
	m.StepsLeft = b
	return i
}
func Fn8093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, c, z, ar, W, X, Y, Z, aa, ab, ac, ad, a4, A, a5 int32
	var a6, a7, a8, a9, ba, bb, o, bc, as, bd, be, ae, bf, af, bg, h int32
	var k, l, p, q, at, au, B, C, ag, bh, av, bi, D, ah, bj, bk int32
	var aw, bl, E, bm, ai, bn, bo, F, bp, bq, ax, i, ay, br, n, aj int32
	var bs, az, aA, ak, aB, aC, aD, aE, aF, r, g, s, t, bt, bu, G int32
	var bv, aG, bw, bx, aH, by, H, u, v, w, bz, bA, bB, al, bC, I int32
	var aI, bD, am, x, an, bE, bF, bG, J, bH, bI, ao, ap, bJ, y, aJ int32
	var bK, bL, aK, aL, aq, bM, bN, aM, bO, aN, j, bP, K, L, N, O int32
	var P, Q, R, S, T, U, V, bQ, bR, bS, bT, bU, bV, e, bW, bX int32
	var bY int32
	f = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	c = l0
	z = l1
	ar = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
	ad = f
h:
	a4 = m.G1
	if a4 != 0 {
		goto i
	}
	A = -1
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	o = f
l:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(o == as) != 0 {
		goto m
	}
	ae = z
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	af = base.B2i32(ae == -1)
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	h = af
	k = Y
	l = aa
	p = ab
	q = ac
r:
	at = A
	au = W
	B = X
	C = Z
	ag = ad
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto t
	}
	D = at
	ah = au
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	E = ah
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	F = D
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	ax = F
A:
	i = ax
	ay = E
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	aD = ay
	aE = B
	aF = C
D:
	r = i
	g = aD
	s = aE
	t = aF
b:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	G = r
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	H = G
	u = s
	v = t
	w = ag
H:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	al = H
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	x = al
	an = u
L:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	J = g
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
	ao = x
	ap = J
d:
	bJ = m.G1
	if bJ == 0 {
		goto P
	}
	aN = ao
Q:
	j = aN
a:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 44
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aT
	z = a3
	ar = aU
	W = aV
	X = aW
	Y = aX
	Z = aY
	aa = aZ
	ab = a0
	ac = a1
	ad = a2
	goto h
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 44
	m.StepsLeft = b
	return 0
i:
	A = ar
	goto j
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = bb
	goto l
m:
	m.StepsLeft = b - 1
	bd = Fn8087(m, c, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		K = z
		L = A
		N = W
		O = X
		P = Y
		Q = Z
		R = aa
		S = ab
		T = ac
		U = ad
		V = 0
		goto c
	}
	ae = bd
	goto n
o:
	af = ae
	goto p
q:
	if af != 0 {
		j = A
		goto a
	}
	h = c + 40
	k = c + 240
	l = c + 44
	p = c + 32
	q = c + 156
	goto r
t:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	D = av
	ah = base.B2i32(uint32(bi) <= uint32(av))
	goto u
v:
	if ah != 0 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bk&64 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = base.B2i32(uint32(aw) < 2)
	if uint32(aw) < 2 {
		i = D
		ay = bl
		goto B
	}
e:
	E = -1
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	bn = Fn8061(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ai {
		K = h
		L = D
		N = E
		O = B
		P = k
		Q = C
		R = l
		S = p
		T = q
		U = ag
		V = ai
		goto c
	}
	F = bn
	goto y
z:
	if F != 0 {
		r = F
		g = E
		s = B
		t = C
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = bq
	goto A
C:
	n = i + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bs = base.B2i32(aj != 13)
	if aj != 13 {
		r = i
		g = aj
		s = n
		t = bs
		goto b
	}
	az = 13
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = base.B2i32(uint32(aA) <= uint32(n))
	if uint32(aA) <= uint32(n) {
		r = i
		g = az
		s = n
		t = ak
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aC = base.B2i32(aB != 10)
	if aB != 10 {
		r = i
		g = az
		s = aC
		t = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 2
	aD = 10
	aE = aC
	aF = ak
	goto D
E:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = bu & 64
	goto F
G:
	if G != 0 {
		ao = G
		ap = g
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(aG+48)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = bx - 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	H = aG
	u = aH
	v = by
	w = bw
	goto H
I:
	m.StepsLeft = b - 1
	bA = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, v, 13, H)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		K = h
		L = H
		N = g
		O = u
		P = k
		Q = v
		R = l
		S = p
		T = q
		U = w
		V = 2
		goto c
	}
	al = bA
	goto J
K:
	if al != 0 {
		am = u
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aI = base.B2i32(I == 95)
	if I == 95 {
		am = aI
		goto f
	}
	bD = base.B2i32(0 <= I)
	if 0 <= I {
		ao = bD
		ap = g
		goto d
	}
	am = aI
f:
	x = -1
	an = am
	goto L
M:
	m.StepsLeft = b - 1
	bF = Fn8087(m, c, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		K = h
		L = x
		N = g
		O = an
		P = k
		Q = v
		R = l
		S = p
		T = q
		U = w
		V = 3
		goto c
	}
	J = bF
	goto N
O:
	bI = base.B2i32(J != -1)
	if J != -1 {
		at = x
		au = bI
		B = an
		C = v
		ag = w
		goto s
	}
	j = x
	goto a
P:
	y = 0
	if ap == -1 {
		j = y
		goto a
	}
	aJ = c + 240
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bL = bK & 65471
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bL)
	aK = c + 40
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aq = aL - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aq
	bM = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(aq) <= uint32(bM) {
		j = y
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bN != 10 {
		j = y
		goto a
	}
	aM = aL - 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bO != 13 {
		j = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aM
	aN = y
	goto Q
R:
	m.StepsLeft = b
	return j
}
func Fn8295(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, c, p, ap, q, aq, r, i, j, k, l, bh, bi, bj, bk, bl int32
	var bm, bn, A, bo, bp, T, g, n, bq, br, ar, as, at, B, U, au int32
	var C, bs, s, bt, av, V, W, X, bu, aw, bv, bw, ax, ay, bx, az int32
	var by, aA, aB, t, bz, aC, aD, aE, u, aF, D, v, E, aG, aH, o int32
	var w, aI, bA, aJ, bB, bC, aK, Y, bD, bE, aL, F, bF, bG, aM, aN int32
	var h, G, H, bH, x, I, bI, aO, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var J, bR, bS, bT, bU, bV, bW, bX, Z, bY, aP, bZ, b0, b1, aQ, b2 int32
	var aa, b3, aR, b4, b5, b6, b7, b8, aS, b9, ca, cb, cc, cd, ab, aT int32
	var ce, aU, aV, cf, aW, cg, ch, aX, aY, aZ, ci, a0, a1, ac, ad, ae int32
	var cj, y, K, L, N, O, P, Q, z, R, ck, cl, cm, S, cn, co int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, cp, cq, cr, cs, ct, cu int32
	var f, cv, cw, cx int32
	d = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	p = d
	ap = d
	q = d
	aq = d
	r = d
	i = d
	j = d
	k = d
	l = d
g:
	bh = m.G1
	if bh == 2 {
		goto h
	}
	A = d
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	g = ap
	n = aq
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	B = p
	U = q
	au = n
	C = r
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	W = U
	X = au
o:
	bu = m.G1
	aw = 0
	if base.B2i32(bu == aw)|base.B2i32(A == aw) != 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	ax = W
	ay = X
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	aD = c
	aE = ax
	u = ay
	aF = C
	D = j
	v = k
	E = l
u:
	aG = aD
	aH = B
	o = aE
	w = aF
	aI = i
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto w
	}
	h = aG
	G = aH
	H = aI
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	x = G
	I = H
z:
	bI = m.G1
	if I != 0 {
		goto A
	}
	aO = 1
B:
	if aO != 0 {
		goto C
	}
	aV = x
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	a0 = h
	a1 = aV
F:
	ac = a0
	ad = a1
	ae = I
G:
	cj = m.G1
	if cj == 0 {
		goto H
	}
	y = ac
	K = ad
	L = o
	N = u
	O = w
	P = ae
	Q = D
	z = v
	R = E
a:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(A == 2) != 0 {
		goto I
	}
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	S = z
b:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	be = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	p = bf
	ap = bg
	q = a9
	aq = a8
	r = ba
	i = bb
	j = bc
	k = bd
	l = be
	goto g
c:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ao
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = an
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 40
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
	A = bn
	goto i
j:
	bp = m.G0
	T = bp - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = c
	g = T
	n = base.B2i32(c == 0)
	goto k
l:
	if n != 0 {
		y = c
		K = p
		L = q
		N = n
		O = r
		P = i
		Q = j
		z = k
		R = l
		goto a
	}
	if c&3 != 0 {
		y = c
		K = p
		L = q
		N = n
		O = r
		P = i
		Q = j
		z = k
		R = l
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		y = c
		K = p
		L = q
		N = n
		O = r
		P = i
		Q = j
		z = k
		R = l
		goto a
	}
	ar = c + 16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = as & -2
	B = at
	U = at
	au = ar
	C = as
	goto m
n:
	s = U
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = base.B2i32(s == 27867900)
	if s == 27867900 {
		ax = s
		ay = bt
		goto s
	}
	av = s + 52
	V = *(*int32)(unsafe.Add(a, uint32(av)))
	if V != 0 {
		s = V
		goto M
	}
	W = V
	X = av
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, B, 27867900)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		af = c
		ag = B
		ah = W
		ai = X
		aj = C
		ak = i
		al = j
		am = k
		an = l
		ao = 0
		goto c
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	az = c + 20
	if C&1 == 0 {
		goto N
	}
	aA = az
O:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(aA+76)))
	bz = base.B2i32(t == 0)
	if t == 0 {
		S = aB
		goto b
	}
	aC = 0
	aD = bz
	aE = aC
	u = t + 12
	aF = aC
	D = t
	v = aB
	E = t + 20
	goto u
N:
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = by
	goto O
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ&8192 == 0 {
		goto P
	}
	if uint32(int32(uint32(aJ)>>15)&127) <= uint32(o) {
		S = v
		goto b
	}
	aK = u
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(aK+w)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if bD&32 != 0 {
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	aL = bE
S:
	F = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bF&32 != 0 {
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F+20)))
	aM = bG
U:
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	h = F
	G = aN
	H = base.B2i32(aN == 2)
	goto x
P:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if bB <= o {
		S = v
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = bC
	goto Q
R:
	aL = Y + 12
	goto S
T:
	aM = F + 12
	goto U
y:
	if H != 0 {
		ac = h
		ad = G
		ae = H
		goto G
	}
	x = G >> 1
	I = 0
	goto z
A:
	aO = bI
	goto B
C:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 1) != 0 {
		goto V
	}
	aU = x
W:
	aV = aU
	goto D
V:
	bK = m.G1
	if bK == 2 {
		goto X
	}
	J = x
Y:
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	Z = 0
aa:
	bY = m.G1
	aP = 0
	if base.B2i32(bY == aP)|base.B2i32(Z == aP) != 0 {
		goto ab
	}
ac:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(Z == 1) != 0 {
		goto ad
	}
	aa = J
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = 1
	ce = m.G1
	if ce == aT {
		af = h
		ag = x
		ah = o
		ai = u
		aj = w
		ak = I
		al = D
		am = v
		an = E
		ao = aT
		goto c
	}
	aU = ab
	goto W
X:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	J = bQ
	goto Y
e:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aR
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aS
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = J
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aS
	ab = 0
	goto d
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Z = bX
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn12604(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aR = 0
		goto e
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn12528(m, J)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b2 = m.G1
	if b2 == aQ {
		aR = aQ
		goto e
	}
	aa = b1
	goto ae
af:
	if aa != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		ab = -1
		goto d
	}
	ab = 0
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cg = base.B2i32(aW&32 == 0)
	if aW&32 == 0 {
		goto ag
	}
	aX = h + 12
ah:
	aY = 12
	*(*int32)(unsafe.Add(a, uint32(aX+aY))) = 2
	aZ = g + aY
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = ci
	a1 = cg
	goto F
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aX = ch
	goto ah
H:
	aG = ac
	aH = ad
	o = o + 1
	w = w + 4
	aI = ae
	goto v
I:
	m.StepsLeft = b - 1
	Fn5140(m, y, 25248967)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		af = y
		ag = K
		ah = L
		ai = N
		aj = O
		ak = P
		al = Q
		am = z
		an = R
		ao = 2
		goto c
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 4
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.G0 = g + 16
	m.StepsLeft = b
	return co
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dE, dF, dG, dH, dI, s, dJ, dK, dL, dM, dN, dO, dP, dQ, o int32
	var e, c, d, bT, bU, bg, C, dR, dS, dT, dU, dV, dW, dX, f, dY int32
	var bV, D, am, dZ, bW, d0, bX, d1, d2, d3, d4, d5, d6, d7, an, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, bY, eg, eh, bZ, ei, ej, ek, el, em int32
	var en, b0, eo, ep, eq, er, es, b1, et, t, eu, b2, ev, b3, L, N int32
	var b4, bh, ao, b5, b6, bi, ap, b7, b8, b9, x, u, y, aq, ew, ar int32
	var as, bj, bk, ca, bl, cb, cc, bm, O, P, Q, R, S, T, at, au int32
	var cd, ce, bn, cf, cg, ch, av, aw, ex, ci, ey, bo, ez, ax, eA, eB int32
	var eC, eD, eE, ay, eF, eG, eH, eI, p, cj, bp, ck, eJ, eK, eL, eM int32
	var eN, eO, eP, bq, eQ, eR, cl, az, U, eS, aA, cm, br, V, eT, cn int32
	var co, eU, eV, aB, eW, eX, eY, cp, eZ, E, cq, cr, cs, bs, bt, e0 int32
	var ct, cu, e1, e2, cv, e3, e4, cw, cx, cy, e5, e6, e7, e8, e9, fa int32
	var aC, fb, fc, fd, cz, fe, ff, cA, fg, W, aD, fh, cB, fi, F, fj int32
	var fk, fl, fm, fn, X, fo, fp, fq, fr, fs, cC, cD, cE, bu, aE, ft int32
	var fu, fv, fw, fx, fy, fz, aF, fA, fB, cF, fC, fD, Y, aG, aH, fE int32
	var cG, fF, cH, fG, fH, bv, fI, aI, fJ, cI, aJ, fK, fL, cJ, fM, Z int32
	var fN, cK, cL, bw, bx, fO, fP, fQ, cM, fR, cN, fS, by, bz, bA, bB int32
	var fT, fU, fV, fW, fX, fY, aa, fZ, f0, f1, cO, f2, aK, f3, cP, cQ int32
	var z, bC, f4, G, f5, cR, f6, f7, q, f8, ab, ac, cS, bD, aL, cT int32
	var cU, cV, H, A, I, bE, f9, aM, aN, bF, bG, cW, bH, cX, cY, bI int32
	var ad, ae, af, aO, aP, aQ, aR, aS, cZ, c0, bJ, c1, c2, c3, aT, aU int32
	var ga, c4, gb, aV, aW, aX, r, v, gc, c5, gd, ge, gf, gg, gh, c6 int32
	var gi, gj, aY, c7, gk, gl, gm, gn, gp, gq, gr, c8, gs, gt, aZ, a0 int32
	var gu, c9, gv, gw, da, gx, gy, gz, gA, gB, gC, gD, db, gE, gF, gG int32
	var dc, gH, B, gI, gJ, dd, gK, gL, gM, gN, gO, gP, a1, gQ, de, gR int32
	var ag, a2, gS, df, gT, J, gU, gV, gW, gX, gY, ah, gZ, g0, g1, g2 int32
	var g3, dg, dh, di, bK, a3, g4, g5, g6, g7, g8, g9, ha, a4, hb, hc int32
	var dj, hd, he, ai, a5, a6, hf, dk, hg, dl, hh, hi, bL, hj, a7, hk int32
	var dm, a8, hl, hm, dn, hn, aj, ho, do, dp, bM, bN, hp, hq, hr, dq int32
	var hs, dr, ht, bO, bP, bQ, bR, hu, hv, hw, hx, hy, hz, ak, hA, hB int32
	var hC, ds, hD, a9, hE, dt, du, bS, ba, hF, bb, hG, dv, dw, hH, hI int32
	var hJ, hK, hL, dx, hM, hN, bc, dy, hO, hP, hQ, hR, hS, hT, hU, dz int32
	var hV, hW, bd, be, hX, dA, hY, hZ, dB, h0, h1, h2, h3, h4, h5, h6 int32
	var dC, h7, h8, h9, dD, ia, bf, ib, ic, id, ie, al, ig, g, h, i int32
	var j, k, l, n, ih, ii, ij, ik, il, im, w, in, io, ip int32
	_, _, _, _, _ = ey, eZ, gb, gL, id
	K = 0
	dE = m.G1
	if dE == 2 {
		goto v
	}
	o = l0
	e = l1
	c = l2
	d = l3
	bT = K
	bU = K
	bg = K
	C = K
w:
	dR = m.G1
	if dR == 2 {
		goto x
	}
	f = K
y:
	dY = m.G1
	if dY == 0 {
		goto z
	}
	D = bT
	am = bU
A:
	dZ = m.G1
	if am != 0 {
		goto B
	}
	bW = 1
C:
	if bW == 0 {
		al = D
		goto b
	}
	d0 = m.G1
	bX = 0
	if base.B2i32(d0 == bX)|base.B2i32(f == bX) != 0 {
		goto D
	}
	t = am
E:
	eu = m.G1
	if eu == 0 {
		goto F
	}
	bo = bg
G:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
I:
	ff = m.G1
	if ff == 0 {
		goto J
	}
	W = D
	aD = bo
K:
	fh = m.G1
	if W != 0 {
		goto L
	}
	cB = 1
M:
	if cB != 0 {
		goto N
	}
	z = W
	bC = C
O:
	f4 = m.G1
	if f4 != 0 {
		goto P
	}
	G = 0
Q:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	q = bC
S:
	f8 = m.G1
	if f8 == 0 {
		goto T
	}
	aX = o
	r = t
	v = G
U:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	B = aX
W:
	gI = m.G1
	if gI == 0 {
		goto X
	}
Y:
	gJ = m.G1
	if v != 0 {
		goto Z
	}
	dd = 1
aa:
	if dd != 0 {
		goto ab
	}
ac:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	a1 = B
ae:
	gQ = m.G1
	if gQ == 0 {
		goto af
	}
	ag = e
	a2 = z
ag:
	gS = m.G1
	if ag != 0 {
		goto ah
	}
	df = 1
ai:
	if df != 0 {
		goto aj
	}
	bS = a1
	ba = ag
ak:
	hF = m.G1
	if hF != 0 {
		goto al
	}
	bb = 0
am:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
	bf = bS
ao:
	ib = m.G1
	if ib == 0 {
		goto ap
	}
aq:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
as:
	al = bb
b:
	ig = m.G1
	if ig == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 32
	dI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = dJ
	e = dQ
	c = dK
	d = dL
	bT = dM
	bU = dN
	bg = dO
	C = dP
	goto w
a:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = n
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 32
	m.StepsLeft = b
	return 0
x:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	f = dX
	goto y
z:
	bV = 0
	D = bV
	am = base.B2i32(e == bV)
	goto A
B:
	bW = dZ
	goto C
D:
	d1 = m.G1
	if d1 == 2 {
		goto au
	}
	an = o
av:
	d8 = m.G1
	d9 = m.G1
	if d9 == 2 {
		goto aw
	}
	bY = 0
ax:
	if base.B2i32(d8 == 0)|base.B2i32(bY == 0) != 0 {
		goto ay
	}
	bZ = an
az:
	ei = m.G1
	if ei == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	et = m.G1
	if et == 1 {
		g = o
		h = e
		i = D
		j = am
		k = bg
		l = C
		n = 0
		goto a
	}
	t = b1
	goto E
au:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	an = d7
	goto av
aB:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(el))) = en + b0
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = an
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + b0
	b1 = 0
	goto m
aw:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bY = ef
	goto ax
ay:
	m.StepsLeft = b - 1
	eg = Fn6328(m, an, 3)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto aB
	}
	bZ = eg
	goto az
aA:
	b1 = bZ
	goto m
F:
	b2 = base.B2i32(t != -1)
	if b2 != 0 {
		bo = b2
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	if ev == 8 {
		al = D
		goto b
	}
	b3 = -1
	if c == 0 {
		al = b3
		goto b
	}
	if d == 0 {
		al = b3
		goto b
	}
	L = 25222269
	if d == 0 {
		goto aC
	}
	N = d - 1
	if (c^L)&3 != 0 {
		goto aD
	}
	if N == 0 {
		goto aE
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b4)
	if b4 == 0 {
		goto aF
	}
	bh = c + 1
	ao = d - 2
	b5 = 25222270
	if ao == 0 {
		x = bh
		u = b5
		y = ao
		aq = base.B2i32(ao != 0)
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(b6)
	if b6 == 0 {
		R = bh
		S = b5
		T = ao
		goto c
	}
	bi = c + 2
	ap = d - 3
	b7 = 25222271
	if ap == 0 {
		x = bi
		u = b7
		y = ap
		aq = base.B2i32(ap != 0)
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(b8)
	if b8 == 0 {
		R = bi
		S = b7
		T = ap
		goto c
	}
	b9 = d - 4
	x = c + 3
	u = 25222272
	y = b9
	aq = base.B2i32(b9 != 0)
d:
	if aq == 0 {
		av = x
		aw = u
		goto e
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ew == 0 {
		O = x
		P = u
		Q = y
		goto f
	}
	if uint32(y) < 4 {
		O = x
		P = u
		Q = y
		goto f
	}
	ar = x
	as = u
	bj = y
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	ca = -2139062144
	if (16843008-bk|bk)&ca != ca {
		R = ar
		S = as
		T = bj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk
	bl = 4
	cb = ar + bl
	cc = as + bl
	bm = bj - bl
	if 3 < uint32(bm) {
		ar = cb
		as = cc
		bj = bm
		goto aG
	}
	O = cb
	P = cc
	Q = bm
f:
	if Q == 0 {
		av = O
		aw = P
		goto e
	}
	R = O
	S = P
	T = Q
c:
	at = R
	au = S
	cd = T
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ce)
	if ce == 0 {
		av = at
		aw = au
		goto e
	}
	bn = 1
	cf = at + bn
	cg = au + bn
	ch = cd - bn
	if ch != 0 {
		at = cf
		au = cg
		cd = ch
		goto aH
	}
	av = cf
	aw = cg
e:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ex)
	ci = aw
aI:
	m.StepsLeft = b - 1
	ey = Fn12754(m, ci)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return -1
aC:
	ci = L
	goto aI
aD:
	O = c
	P = L
	Q = N
	goto f
aE:
	x = c
	u = L
	y = N
	aq = base.B2i32(N != 0)
	goto d
aF:
	R = c
	S = L
	T = N
	goto c
H:
	ax = 0
	eA = m.G1
	if eA == 2 {
		goto aJ
	}
	p = t
	cj = ax
	bp = ax
	ck = ax
aK:
	eJ = m.G1
	if eJ == 2 {
		goto aL
	}
	bq = ax
aM:
	eQ = m.G1
	if eQ == 0 {
		goto aN
	}
	az = cj
	U = ck
aO:
	eS = m.G1
	if eS == 0 {
		goto aP
	}
	br = az
	V = bp
aQ:
	eT = m.G1
	cn = 0
	if base.B2i32(eT == cn)|base.B2i32(bq == cn) != 0 {
		goto aR
	}
	aB = br
aS:
	eW = m.G1
	if eW == 0 {
		goto aT
	}
	cr = aB
	cs = V
aU:
	bs = cr
	bt = cs
n:
	e0 = m.G1
	if e0 == 0 {
		goto aV
	}
	ct = bs
	cu = bt
aW:
	e1 = m.G1
	if e1 == 0 {
		goto aX
	}
aY:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(bq == 1) != 0 {
		goto aZ
	}
a0:
	e4 = m.G1
	if e4 == 0 {
		goto a1
	}
o:
	cz = 1
	fe = m.G1
	if fe == cz {
		g = o
		h = e
		i = D
		j = t
		k = bo
		l = C
		n = cz
		goto a
	}
	goto I
aJ:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(ay)))
	eG = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	p = eF
	cj = eI
	bp = eG
	ck = eH
	goto aK
p:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cy
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = p
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = U
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	goto o
aL:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bq = eP
	goto aM
aN:
	eR = m.G0
	cl = eR - 16
	m.G0 = cl
	az = base.B2i32(p < 0)
	U = cl
	goto aO
aP:
	if az != 0 {
		bs = az
		bt = bp
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, _consts[77]))
	cm = base.B2i32(uint32(p) <= uint32(aA))
	if uint32(p) <= uint32(aA) {
		bs = cm
		bt = aA
		goto n
	}
	br = cm
	V = aA
	goto aQ
aR:
	co = 0
	m.StepsLeft = b - 1
	eU = Fn12493(m, p, 3, co)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		cw = br
		cx = V
		cy = co
		goto p
	}
	aB = eU
	goto aS
aT:
	if aB == -1 {
		goto a2
	}
a3:
	cp = V
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = 28484312
	E = *(*int32)(unsafe.Add(a, _consts[77]))
	if cp == E {
		goto a5
	}
	cq = E
a6:
	*(*int32)(unsafe.Add(a, _consts[77])) = cq
	if uint32(E) < uint32(p) {
		cp = E
		goto a4
	}
	cr = E
	cs = E
	goto aU
a2:
	m.StepsLeft = b - 1
	eX = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if eY == 8 {
		ct = aB
		cu = V
		goto aW
	}
	goto a3
a5:
	cq = p
	goto a6
aV:
	m.G0 = U + 16
	goto o
aX:
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5129(m, 25345920, U)
	a = m.M
	b = m.StepsLeft
	cv = 1
	e3 = m.G1
	if e3 == cv {
		cw = ct
		cx = cu
		cy = cv
		goto p
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cA = e + 68
	fg = *(*int32)(unsafe.Add(a, uint32(cA)))
	W = fg
	aD = cA
	goto K
L:
	cB = fh
	goto M
N:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 2) != 0 {
		goto a7
	}
	aK = W
a8:
	f3 = m.G1
	if f3 == 0 {
		goto a9
	}
	cQ = C
ba:
	z = aK
	bC = cQ
	goto O
a7:
	F = 0
	fj = m.G1
	if fj == 2 {
		goto bb
	}
	cC = F
	cD = F
	cE = F
	bu = F
	aE = F
bc:
	ft = m.G1
	if ft == 2 {
		goto bd
	}
	aF = F
be:
	fA = m.G1
	if fA == 0 {
		goto bf
	}
	Y = cC
	aG = cD
	aH = cE
bg:
	fE = m.G1
	if aG != 0 {
		goto bh
	}
	cG = 1
bi:
	if cG != 0 {
		goto bj
	}
	aI = Y
bk:
	fJ = m.G1
	if fJ == 0 {
		goto bl
	}
	aJ = aG
bm:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aF == 1) != 0 {
		goto bn
	}
	Z = aI
bo:
	fN = m.G1
	if fN == 0 {
		goto bp
	}
	bw = aJ
	bx = aE
bq:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(aF == 2) != 0 {
		goto br
	}
	cM = bu
bs:
	fR = m.G1
	if fR == 0 {
		goto bt
	}
bu:
	cN = Z
bv:
	fS = m.G1
	if fS == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f2 = m.G1
	if f2 == 1 {
		g = o
		h = e
		i = W
		j = t
		k = aD
		l = C
		n = 2
		goto a
	}
	aK = cO
	goto a8
bb:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 20
	fn = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	fp = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(X)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cC = fo
	cD = fs
	cE = fp
	bu = fr
	aE = fq
	goto bc
g:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bB
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = by
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bu
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	cO = 0
	goto q
bd:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	aF = fz
	goto be
bf:
	fB = m.G0
	cF = fB - 16
	m.G0 = cF
	fC = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	fD = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	Y = fC
	aG = base.B2i32(fD == 0)
	aH = cF
	goto bg
bh:
	cG = fE
	goto bi
bj:
	fF = m.G1
	cH = 0
	if base.B2i32(fF == cH)|base.B2i32(aF == cH) != 0 {
		goto bx
	}
	bv = Y
by:
	fI = m.G1
	if fI == 0 {
		cN = bv
		goto bv
	}
	aI = bv
	goto bk
bx:
	m.StepsLeft = b - 1
	fG = Fn5665(m, Y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		by = Y
		bz = aG
		bA = aE
		bB = 0
		goto g
	}
	bv = fG
	goto by
bl:
	m.StepsLeft = b - 1
	cI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cI
	aJ = cI
	goto bm
bn:
	m.StepsLeft = b - 1
	fL = Fn5664(m, aJ, aI, 7, 24)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	fM = m.G1
	if fM == cJ {
		by = aI
		bz = aJ
		bA = aE
		bB = cJ
		goto g
	}
	Z = fL
	goto bo
bp:
	cK = Z + 20
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = Z + 12
	*(*int64)(unsafe.Add(a, uint32(cL))) = 0
	bw = cK
	bx = cL
	goto bq
br:
	m.StepsLeft = b - 1
	fP = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		by = Z
		bz = bw
		bA = bx
		bB = 2
		goto g
	}
	cM = fP
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = cM
	goto bu
bw:
	m.G0 = aH + 16
	cO = cN
	goto q
a9:
	cP = aK + 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = aK
	cQ = cP
	goto ba
P:
	G = aD
	goto Q
R:
	cR = 1
	m.StepsLeft = b - 1
	f6 = Fn12493(m, o, cR, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == cR {
		g = o
		h = e
		i = z
		j = t
		k = G
		l = bC
		n = 3
		goto a
	}
	q = f6
	goto S
T:
	if q == -1 {
		goto bz
	}
	aV = base.B2i32(q&1 == 0)
h:
	aW = 1
	aX = o<<(uint(aW)%32) | aW
	r = t<<(uint(aW)%32) | aW
	v = aV
	goto U
bz:
	if c == 0 {
		aV = G
		goto h
	}
	if d == 0 {
		aV = G
		goto h
	}
	ab = 25362282
	if d == 0 {
		goto bA
	}
	ac = d - 1
	if (c^ab)&3 != 0 {
		goto bB
	}
	if ac == 0 {
		goto bC
	}
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cS)
	if cS == 0 {
		goto bD
	}
	bD = c + 1
	aL = d - 2
	cT = 25362283
	if aL == 0 {
		H = bD
		A = cT
		I = aL
		bE = base.B2i32(aL != 0)
		goto r
	}
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cU)
	if cU == 0 {
		aO = bD
		aP = cT
		aQ = aL
		goto i
	}
	cV = d - 3
	H = c + 2
	A = 25362284
	I = cV
	bE = base.B2i32(cV != 0)
r:
	if bE == 0 {
		aT = H
		aU = A
		goto j
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if f9 == 0 {
		ad = H
		ae = A
		af = I
		goto k
	}
	if uint32(I) < 4 {
		ad = H
		ae = A
		af = I
		goto k
	}
	aM = H
	aN = A
	bF = I
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aN)))
	cW = -2139062144
	if (16843008-bG|bG)&cW != cW {
		aO = aM
		aP = aN
		aQ = bF
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bG
	bH = 4
	cX = aM + bH
	cY = aN + bH
	bI = bF - bH
	if 3 < uint32(bI) {
		aM = cX
		aN = cY
		bF = bI
		goto bE
	}
	ad = cX
	ae = cY
	af = bI
k:
	if af == 0 {
		aT = ad
		aU = ae
		goto j
	}
	aO = ad
	aP = ae
	aQ = af
i:
	aR = aO
	aS = aP
	cZ = aQ
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(c0)
	if c0 == 0 {
		aT = aR
		aU = aS
		goto j
	}
	bJ = 1
	c1 = aR + bJ
	c2 = aS + bJ
	c3 = cZ - bJ
	if c3 != 0 {
		aR = c1
		aS = c2
		cZ = c3
		goto bF
	}
	aT = c1
	aU = c2
j:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(ga)
	c4 = aU
bG:
	m.StepsLeft = b - 1
	gb = Fn12754(m, c4)
	a = m.M
	b = m.StepsLeft
	aV = G
	goto h
bA:
	c4 = ab
	goto bG
bB:
	ad = c
	ae = ab
	af = ac
	goto k
bC:
	H = c
	A = ab
	I = ac
	bE = base.B2i32(ac != 0)
	goto r
bD:
	aO = c
	aP = ab
	aQ = ac
	goto i
V:
	c5 = 0
	gd = m.G1
	if gd == 2 {
		goto bH
	}
	aY = r
	c7 = c5
bI:
	gk = m.G1
	if gk == 2 {
		goto bJ
	}
	c8 = c5
bK:
	gs = m.G1
	if gs == 0 {
		goto bL
	}
	a0 = c7
bM:
	gu = m.G1
	c9 = 0
	if base.B2i32(gu == c9)|base.B2i32(c8 == c9) != 0 {
		goto bN
	}
	da = aY
bO:
	gx = m.G1
	if gx == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gH = m.G1
	if gH == 1 {
		g = aX
		h = e
		i = z
		j = r
		k = v
		l = q
		n = 4
		goto a
	}
	B = dc
	goto W
bH:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(c6)))
	gj = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aY = gi
	c7 = gj
	goto bI
bQ:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aY
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = a0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	dc = 0
	goto s
bJ:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	c8 = gr
	goto bK
bL:
	gt = m.G0
	aZ = gt - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	a0 = aZ
	goto bM
bN:
	m.StepsLeft = b - 1
	gv = Fn4028(m, 2, a0)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bQ
	}
	da = gv
	goto bO
bP:
	m.G0 = a0 + 16
	dc = da
	goto s
X:
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
	goto Y
Z:
	dd = gJ
	goto aa
ab:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(f == 5) != 0 {
		goto bR
	}
bS:
	goto ac
bR:
	m.StepsLeft = b - 1
	gL = Fn4046(m, B, 6)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		g = B
		h = e
		i = z
		j = r
		k = v
		l = q
		n = 5
		goto a
	}
	goto bS
ad:
	m.StepsLeft = b - 1
	gO = Fn4046(m, z, B)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		g = B
		h = e
		i = z
		j = r
		k = v
		l = q
		n = 6
		goto a
	}
	a1 = gO
	goto ae
af:
	de = e + 72
	gR = *(*int32)(unsafe.Add(a, uint32(de)))
	ag = gR
	a2 = de
	goto ag
ah:
	df = gS
	goto ai
aj:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 7) != 0 {
		goto bT
	}
	a9 = ag
bU:
	hE = m.G1
	if hE == 0 {
		goto bV
	}
	du = a1
bW:
	bS = du
	ba = a9
	goto ak
bT:
	J = 0
	gU = m.G1
	if gU == 2 {
		goto bX
	}
	dg = J
	dh = J
	di = J
	bK = J
	a3 = J
bY:
	g4 = m.G1
	if g4 == 2 {
		goto bZ
	}
	a4 = J
b0:
	hb = m.G1
	if hb == 0 {
		goto b1
	}
	ai = dg
	a5 = dh
	a6 = di
b2:
	hf = m.G1
	if a5 != 0 {
		goto b3
	}
	dk = 1
b4:
	if dk != 0 {
		goto b5
	}
	a7 = ai
b6:
	hk = m.G1
	if hk == 0 {
		goto b7
	}
	a8 = a5
b8:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(a4 == 1) != 0 {
		goto b9
	}
	aj = a7
ca:
	ho = m.G1
	if ho == 0 {
		goto cb
	}
	bM = a8
	bN = a3
cc:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(a4 == 2) != 0 {
		goto cd
	}
	dq = bK
ce:
	hs = m.G1
	if hs == 0 {
		goto cf
	}
cg:
	dr = aj
ch:
	ht = m.G1
	if ht == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hD = m.G1
	if hD == 1 {
		g = a1
		h = ag
		i = a2
		j = r
		k = v
		l = q
		n = 7
		goto a
	}
	a9 = ds
	goto bU
bX:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 20
	gY = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	g0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dg = gZ
	dh = g3
	di = g0
	bK = g2
	a3 = g1
	goto bY
l:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bR
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bO
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bK
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 20
	ds = 0
	goto t
bZ:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	a4 = ha
	goto b0
b1:
	hc = m.G0
	dj = hc - 16
	m.G0 = dj
	hd = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	he = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	ai = hd
	a5 = base.B2i32(he == 0)
	a6 = dj
	goto b2
b3:
	dk = hf
	goto b4
b5:
	hg = m.G1
	dl = 0
	if base.B2i32(hg == dl)|base.B2i32(a4 == dl) != 0 {
		goto cj
	}
	bL = ai
ck:
	hj = m.G1
	if hj == 0 {
		dr = bL
		goto ch
	}
	a7 = bL
	goto b6
cj:
	m.StepsLeft = b - 1
	hh = Fn5665(m, ai, 8199, 24)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		bO = ai
		bP = a5
		bQ = a3
		bR = 0
		goto l
	}
	bL = hh
	goto ck
b7:
	m.StepsLeft = b - 1
	dm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dm
	a8 = dm
	goto b8
b9:
	m.StepsLeft = b - 1
	hm = Fn5664(m, a8, a7, 7, 24)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hn = m.G1
	if hn == dn {
		bO = a7
		bP = a8
		bQ = a3
		bR = dn
		goto l
	}
	aj = hm
	goto ca
cb:
	do = aj + 20
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = aj + 12
	*(*int64)(unsafe.Add(a, uint32(dp))) = 0
	bM = do
	bN = dp
	goto cc
cd:
	m.StepsLeft = b - 1
	hq = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		bO = aj
		bP = bM
		bQ = bN
		bR = 2
		goto l
	}
	dq = hq
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = dq
	goto cg
ci:
	m.G0 = a6 + 16
	ds = dr
	goto t
bV:
	dt = a9 + 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = a9
	du = dt
	goto bW
al:
	bb = a2
	goto am
an:
	dv = 2
	dw = 0
	hH = m.G1
	if hH == dv {
		goto cl
	}
	bc = dv
	dy = dw
cm:
	hO = m.G1
	if hO == 2 {
		goto cn
	}
	dz = dw
co:
	hV = m.G1
	if hV == 0 {
		goto cp
	}
	be = dy
cq:
	hX = m.G1
	dA = 0
	if base.B2i32(hX == dA)|base.B2i32(dz == dA) != 0 {
		goto cr
	}
	dB = bc
cs:
	h0 = m.G1
	if h0 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ia = m.G1
	if ia == 1 {
		g = bS
		h = ba
		i = bb
		j = r
		k = v
		l = q
		n = 8
		goto a
	}
	bf = dD
	goto ao
cl:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 8
	hL = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(dx)))
	hN = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bc = hM
	dy = hN
	goto cm
cu:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bc
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = be
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 8
	dD = 0
	goto u
cn:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	dz = hU
	goto co
cp:
	hW = m.G0
	bd = hW - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd))) = r
	be = bd
	goto cq
cr:
	m.StepsLeft = b - 1
	hY = Fn4028(m, 2, be)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		goto cu
	}
	dB = hY
	goto cs
ct:
	m.G0 = be + 16
	dD = dB
	goto u
ap:
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = 0
	goto aq
ar:
	m.StepsLeft = b - 1
	id = Fn4046(m, ba, bf)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = bf
		h = ba
		i = bb
		j = r
		k = v
		l = q
		n = 9
		goto a
	}
	goto as
at:
	m.StepsLeft = b
	return al
}
func Fn8335(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b6, b7, b8, b9, ca, s, cb, cc, cd, ce, cf, cg, ch, c, C int32
	var bc, bd, D, E, v, ci, cj, ck, cl, cm, cn, co, d, cp, cq, be int32
	var w, l, cr, cs, bf, bg, ar, p, S, ct, F, bh, as, at, au, cu int32
	var bi, cv, cw, bj, av, cx, T, aw, cy, bk, ax, G, ay, n, o, cz int32
	var U, az, aA, cA, bl, cB, cC, t, cD, cE, bm, bn, bo, cF, cG, V int32
	var q, W, cH, X, cI, cJ, cK, cL, cM, Y, cN, cO, cP, cQ, aB, bp int32
	var bq, br, cR, cS, cT, cU, cV, cW, cX, bs, cY, cZ, aC, c0, Z, aD int32
	var aE, aF, c1, bt, c2, c3, aa, c4, bu, c5, c6, aG, c7, c8, c9, da int32
	var db, dc, ab, dd, de, df, bv, dg, aH, dh, ac, di, ad, dj, dk, dl int32
	var dm, dn, H, do, dp, dq, dr, ds, aI, ae, bw, aJ, bx, dt, du, dv int32
	var dw, dx, dy, dz, aK, dA, by, aL, aM, aN, dB, bz, dC, dD, x, dE int32
	var bA, dF, dG, bB, aO, dH, bC, dI, dJ, bD, bE, bF, dK, dL, dM, dN int32
	var dO, dP, I, dQ, dR, dS, bG, dT, y, dU, z, dV, bH, dW, dX, dY int32
	var dZ, d0, af, d1, d2, d3, d4, aP, aQ, ag, bI, d5, d6, d7, d8, d9 int32
	var ea, eb, bJ, ec, ed, aR, aS, ee, bK, ef, eg, eh, ei, ej, ek, el int32
	var em, en, ah, eo, ep, eq, er, es, et, eu, J, ev, bL, ew, ex, ey int32
	var A, K, L, N, O, P, ez, eA, eB, aT, aU, aV, aW, aX, aY, eC int32
	var eD, ai, eE, aj, eF, eG, eH, eI, eJ, ak, eK, eL, eM, eN, aZ, bM int32
	var bN, bO, eO, eP, eQ, eR, eS, eT, eU, bP, eV, eW, a0, eX, al, a1 int32
	var a2, a3, eY, bQ, eZ, e0, am, e1, bR, e2, e3, a4, e4, e5, e6, e7 int32
	var e8, e9, an, fa, fb, fc, bS, fd, ao, fe, ff, ap, fg, fh, fi, fj int32
	var fk, Q, fl, fm, fn, fo, fp, a5, aq, bT, a6, bU, fq, fr, fs, ft int32
	var fu, fv, fw, a7, fx, bV, a8, a9, ba, fy, bW, fz, fA, B, fB, bX int32
	var fC, fD, bY, bb, fE, bZ, fF, fG, b0, b1, b2, fH, fI, fJ, fK, fL int32
	var fM, R, fN, fO, fP, b3, fQ, b4, b5, fR, e, f, g, h, i, j int32
	var k, fS, fT, fU, fV, fW, fX, u, fY, fZ, f0 int32
	_, _ = ef, ew
	r = 0
	b6 = m.G1
	if b6 == 2 {
		goto l
	}
	c = l0
	C = r
	bc = r
	bd = r
	D = r
	E = r
	v = r
m:
	ci = m.G1
	if ci == 2 {
		goto n
	}
	d = r
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	w = bc
	l = bd
q:
	cr = m.G1
	if cr == 0 {
		goto r
	}
	ar = C
	p = w
	S = E
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	at = ar
	au = D
u:
	cu = m.G1
	bi = 0
	if base.B2i32(cu == bi)|base.B2i32(d == bi) != 0 {
		goto v
	}
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	bj = at
	av = au
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	G = bj
	ay = av
	n = S
	o = v
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	aA = ay
C:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	cC = m.G1
	if cC == 0 {
		goto F
	}
	t = aA
G:
	cD = m.G1
	if cD == 0 {
		goto H
	}
	V = c
	q = G
	W = p
I:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	aH = V
K:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	ac = aH
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	y = ac
O:
	dU = m.G1
	if dU == 0 {
		goto P
	}
	z = W
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
S:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	J = y
U:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	ey = m.G1
	if ey == 0 {
		b5 = J
		goto X
	}
	A = J
	K = q
	L = z
	N = t
	O = n
	P = o
b:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	aT = A
	aU = K
	aV = L
	aW = N
	aX = O
	aY = P
ab:
	eC = m.G1
	if eC == 0 {
		goto ac
	}
	ai = aT
ad:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 8) != 0 {
		goto ae
	}
	ao = ai
af:
	fe = m.G1
	if fe == 0 {
		goto ag
	}
ah:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 9) != 0 {
		goto ai
	}
	b4 = ao
aj:
	b5 = b4
X:
	fR = m.G1
	if fR == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 28
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = cb
	C = ch
	bc = cg
	bd = cc
	D = cd
	E = ce
	v = cf
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = k
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	d = co
	goto o
p:
	cq = m.G0
	be = cq - 48
	m.G0 = be
	w = base.B2i32(c == 0)
	l = be
	goto q
r:
	if w != 0 {
		A = c
		K = C
		L = w
		N = D
		O = E
		P = v
		goto b
	}
	if c&3 != 0 {
		A = c
		K = C
		L = w
		N = D
		O = E
		P = v
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cs&31 != 12 {
		A = c
		K = C
		L = w
		N = D
		O = E
		P = v
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	ar = bg
	p = bg
	S = bf
	goto s
t:
	F = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = base.B2i32(F == 27867836)
	if F == 27867836 {
		bj = F
		av = bh
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if as != 0 {
		F = as
		goto al
	}
	at = as
	au = bh
	goto u
v:
	m.StepsLeft = b - 1
	Fn5139(m, p, 27867836)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		e = c
		f = at
		g = p
		h = au
		i = S
		j = v
		k = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	T = c + 20
	aw = S & 1
	if aw != 0 {
		goto am
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	bk = cy
an:
	ax = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ax == 0 {
		aT = c
		aU = T
		aV = p
		aW = av
		aX = aw
		aY = ax
		goto ab
	}
	G = T
	ay = p
	n = aw
	o = ax
	goto A
am:
	bk = T
	goto an
B:
	U = ay
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27867836 {
		t = U
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if az != 0 {
		U = az
		goto ao
	}
	aA = az
	goto C
D:
	m.StepsLeft = b - 1
	Fn5139(m, p, 27867836)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cB = m.G1
	if cB == bl {
		e = c
		f = G
		g = p
		h = aA
		i = n
		j = o
		k = bl
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if n != 0 {
		goto ap
	}
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	bm = cE
aq:
	bn = 4
	bo = bm + bn
	cF = *(*int32)(unsafe.Add(a, uint32(bo)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	V = cG
	q = cF
	W = bo
	goto I
ap:
	bm = G
	goto aq
J:
	X = 0
	cI = m.G1
	if cI == 2 {
		goto ar
	}
	aB = V
	bp = X
	bq = X
	br = X
as:
	cR = m.G1
	if cR == 2 {
		goto at
	}
	bs = X
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	Z = aB
	aD = bp
	aE = bq
	aF = br
aw:
	c1 = m.G1
	bt = 0
	if base.B2i32(c1 == bt)|base.B2i32(bs == bt) != 0 {
		goto ax
	}
	aa = Z
ay:
	c4 = m.G1
	if c4 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dg = m.G1
	if dg == 1 {
		e = V
		f = q
		g = W
		h = t
		i = n
		j = o
		k = 2
		goto a
	}
	aH = bv
	goto K
ar:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aB = cN
	bp = cQ
	bq = cO
	br = cP
	goto as
aA:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	bv = 0
	goto c
at:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bs = cX
	goto au
av:
	cZ = m.G0
	aC = cZ - 16
	m.G0 = aC
	m.StepsLeft = b - 1
	c0 = Fn7655(m, aB)
	a = m.M
	b = m.StepsLeft
	Z = c0
	aD = aC + 15
	aE = 0
	aF = aC
	goto aw
ax:
	m.StepsLeft = b - 1
	c2 = Fn10640(m, Z, aD, 4972)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aA
	}
	aa = c2
	goto ay
az:
	if aa == 2 {
		aG = aE
		goto d
	}
	bu = aa + 16
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if c5&32 == 0 {
		aG = bu
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aG = c6
d:
	m.G0 = aF + 16
	bv = aG
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aH
	ac = l + 32
	goto M
N:
	ad = 0
	dj = m.G1
	if dj == 2 {
		goto aB
	}
	aI = 25379779
	ae = ac
	bw = ad
	aJ = ad
	bx = ad
aC:
	dt = m.G1
	if dt == 2 {
		goto aD
	}
	aK = ad
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	aM = bw
	aN = bx
aG:
	dB = m.G1
	bz = 0
	if base.B2i32(dB == bz)|base.B2i32(aK == bz) != 0 {
		goto aH
	}
	x = aM
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aO = aJ
aK:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aK == 1) != 0 {
		goto aL
	}
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dT = m.G1
	if dT == 1 {
		e = ac
		f = q
		g = W
		h = t
		i = n
		j = o
		k = 3
		goto a
	}
	y = bG
	goto O
aB:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 20
	dn = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(H)))
	dp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aI = do
	ae = ds
	bw = dp
	aJ = dq
	bx = dr
	goto aC
f:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bF
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aN
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	bG = 0
	goto e
aD:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aK = dz
	goto aE
aF:
	by = m.G0
	aL = by - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ae
	aM = by
	aN = aL
	goto aG
aH:
	m.StepsLeft = b - 1
	dC = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bD = aM
		bE = aJ
		bF = 0
		goto f
	}
	x = dC
	goto aI
aJ:
	bA = x + 16
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if dF&32 != 0 {
		goto aO
	}
	bB = bA
aP:
	aO = bB
	goto aK
aO:
	dG = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dG
	goto aP
aL:
	m.StepsLeft = b - 1
	Fn9443(m, x, aO, aI, ae)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dI = m.G1
	if dI == bC {
		bD = x
		bE = aO
		bF = bC
		goto f
	}
	goto aM
aN:
	m.G0 = aN + 16
	bG = x
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o
	z = l + 16
	goto Q
R:
	bH = 0
	dW = m.G1
	if dW == 2 {
		goto aQ
	}
	aP = y
	aQ = 25285085
	ag = z
	bI = bH
aR:
	d5 = m.G1
	if d5 == 2 {
		goto aS
	}
	bJ = bH
aT:
	ec = m.G1
	if ec == 0 {
		goto aU
	}
	aS = bI
aV:
	ee = m.G1
	bK = 0
	if base.B2i32(ee == bK)|base.B2i32(bJ == bK) != 0 {
		goto aW
	}
aX:
	eh = m.G1
	if eh == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	er = m.G1
	if er == 1 {
		e = y
		f = q
		g = z
		h = t
		i = n
		j = o
		k = 4
		goto a
	}
	goto S
aQ:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aP = d1
	aQ = d2
	ag = d3
	bI = d4
	goto aR
aZ:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aS
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	goto g
aS:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bJ = eb
	goto aT
aU:
	ed = m.G0
	aR = ed - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ag
	aS = aR
	goto aV
aW:
	m.StepsLeft = b - 1
	ef = Fn9438(m, aP, aQ, ag)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aZ
	}
	goto aX
aY:
	m.G0 = aS + 16
	goto g
T:
	m.StepsLeft = b - 1
	et = Fn8367(m, y, q)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = y
		f = q
		g = z
		h = t
		i = n
		j = o
		k = 5
		goto a
	}
	J = et
	goto U
V:
	bL = 1
	m.StepsLeft = b - 1
	ew = Fn9599(m, J, 25332889, bL)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bL {
		e = J
		f = q
		g = z
		h = t
		i = n
		j = o
		k = 6
		goto a
	}
	goto W
Y:
	m.StepsLeft = b - 1
	Fn5140(m, A, 25189130)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		e = A
		f = K
		g = L
		h = N
		i = O
		j = P
		k = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eD = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	ai = eD
	goto ad
ae:
	aj = 0
	eF = m.G1
	if eF == 2 {
		goto a0
	}
	aZ = ai
	bM = aj
	bN = aj
	bO = aj
a1:
	eO = m.G1
	if eO == 2 {
		goto a2
	}
	bP = aj
a3:
	eV = m.G1
	if eV == 0 {
		goto a4
	}
	al = aZ
	a1 = bM
	a2 = bN
	a3 = bO
a5:
	eY = m.G1
	bQ = 0
	if base.B2i32(eY == bQ)|base.B2i32(bP == bQ) != 0 {
		goto a6
	}
	am = al
a7:
	e1 = m.G1
	if e1 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fd = m.G1
	if fd == 1 {
		e = ai
		f = aU
		g = aV
		h = aW
		i = aX
		j = aY
		k = 8
		goto a
	}
	ao = bS
	goto af
a0:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(ak)))
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aZ = eK
	bM = eN
	bN = eL
	bO = eM
	goto a1
a9:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a1
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bS = 0
	goto h
a2:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bP = eU
	goto a3
a4:
	eW = m.G0
	a0 = eW - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	eX = Fn7655(m, aZ)
	a = m.M
	b = m.StepsLeft
	al = eX
	a1 = a0 + 15
	a2 = 0
	a3 = a0
	goto a5
a6:
	m.StepsLeft = b - 1
	eZ = Fn10640(m, al, a1, 4972)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto a9
	}
	am = eZ
	goto a7
a8:
	if am == 2 {
		a4 = a2
		goto i
	}
	bR = am + 16
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if e2&32 == 0 {
		a4 = bR
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	a4 = e3
i:
	m.G0 = a3 + 16
	bS = a4
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	goto ah
ai:
	ap = 0
	fg = m.G1
	if fg == 2 {
		goto ba
	}
	a5 = 25332141
	aq = l
	bT = ap
	a6 = ap
	bU = ap
bb:
	fq = m.G1
	if fq == 2 {
		goto bc
	}
	a7 = ap
bd:
	fx = m.G1
	if fx == 0 {
		goto be
	}
	a9 = bT
	ba = bU
bf:
	fy = m.G1
	bW = 0
	if base.B2i32(fy == bW)|base.B2i32(a7 == bW) != 0 {
		goto bg
	}
	B = a9
bh:
	fB = m.G1
	if fB == 0 {
		goto bi
	}
	bb = a6
bj:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a7 == 1) != 0 {
		goto bk
	}
bl:
	fG = m.G1
	if fG == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fQ = m.G1
	if fQ == 1 {
		e = ao
		f = aU
		g = aV
		h = aW
		i = aX
		j = aY
		k = 9
		goto a
	}
	b4 = b3
	goto aj
ba:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)))
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a5 = fl
	aq = fp
	bT = fm
	a6 = fn
	bU = fo
	goto bb
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = b2
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ba
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 20
	b3 = 0
	goto j
bc:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	a7 = fw
	goto bd
be:
	bV = m.G0
	a8 = bV - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = aq
	a9 = bV
	ba = a8
	goto bf
bg:
	m.StepsLeft = b - 1
	fz = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		b0 = a9
		b1 = a6
		b2 = 0
		goto k
	}
	B = fz
	goto bh
bi:
	bX = B + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fC&32 != 0 {
		goto bn
	}
	bY = bX
bo:
	bb = bY
	goto bj
bn:
	fD = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = fD
	goto bo
bk:
	m.StepsLeft = b - 1
	Fn9443(m, B, bb, a5, aq)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fF = m.G1
	if fF == bZ {
		b0 = B
		b1 = bb
		b2 = bZ
		goto k
	}
	goto bl
bm:
	m.G0 = ba + 16
	b3 = B
	goto j
ak:
	m.G0 = l + 48
	m.StepsLeft = b
	return b5
}
func Fn8455(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bR, bS, bT, bU, bV, r, bW, bX, bY, bZ, b0, b1, b2, s, aH int32
	var aI, A, B, C, D, b3, b4, b5, b6, b7, b8, b9, e, ca, cb, aJ int32
	var cc, c, E, cd, aK, aL, ab, P, ce, aM, cf, cg, ac, ch, d, aN int32
	var ci, Q, cj, ad, aO, aP, aQ, aR, ck, cl, aS, cm, ae, w, af, f int32
	var R, x, cn, co, aT, cp, t, cq, cr, aU, cs, ct, cu, cv, cw, aV int32
	var cx, cy, S, aW, cz, cA, ag, cB, cC, cD, cE, cF, cG, cH, cI, aX int32
	var cJ, cK, aY, cL, cM, cN, cO, cP, cQ, cR, aZ, cS, cT, cU, a0, cV int32
	var y, cW, a1, a2, ah, T, cX, cY, cZ, F, c0, a3, G, c1, ai, c2 int32
	var a4, aj, ak, a5, c3, H, c4, c5, U, c6, al, am, c7, c8, c9, a6 int32
	var da, a7, db, a8, a9, an, ba, bb, bc, bd, be, dc, dd, bf, ao, bg int32
	var bh, bi, bj, bk, de, I, J, g, ap, V, K, df, dg, z, dh, L int32
	var di, dj, dk, dl, dm, W, dn, do, dp, dq, N, bl, bm, bn, dr, ds int32
	var dt, du, dv, dw, dx, bo, dy, dz, bp, bq, br, bs, dA, bt, bu, bv int32
	var dB, dC, dD, aq, bw, ar, as, at, bx, by, au, dE, bz, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, X, dN, dO, dP, bA, dQ, Y, dR, dS, av, dT int32
	var bB, aw, ax, bC, dU, O, dV, dW, Z, dX, dY, ay, dZ, d0, d1, d2 int32
	var d3, az, d4, d5, d6, u, bD, bE, d7, d8, d9, ea, eb, ec, ed, bF int32
	var ee, aa, aA, bG, bH, ef, aB, bI, eg, bJ, bK, aC, aD, eh, bL, ei int32
	var ej, ek, el, em, en, eo, ep, eq, aE, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, aF, eD, eE, eF, eG, eH, eI, eJ, bM, eK, bN int32
	var eL, aG, eM, bO, bP, eN, eO, eP, eQ, eR, eS, eT, bQ, eU, eV, eW int32
	var eX, eY, eZ, e0, h, i, j, k, l, n, o, p, e1, e2, e3, e4 int32
	var e5, e6, v, e7, e8, e9 int32
	q = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	s = l0
	aH = q
	aI = q
	A = q
	B = q
	C = q
	D = q
k:
	b3 = m.G1
	if b3 == 2 {
		goto l
	}
	e = q
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	c = aH
	E = aI
o:
	cd = m.G1
	if cd == 0 {
		goto p
	}
	ab = s
	P = E
q:
	ce = m.G1
	aM = 0
	if base.B2i32(ce == aM)|base.B2i32(e == aM) != 0 {
		goto r
	}
	ac = ab
s:
	ch = m.G1
	if ch == 0 {
		ao = ac
		bg = P
		bh = A
		bi = B
		bj = C
		bk = D
		goto t
	}
	d = ac
	aN = P
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	w = aN
	af = A
	f = B
	R = C
	x = D
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	t = af
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
A:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	y = R
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	ah = w
	T = t
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	F = ah
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	al = T
	am = x
I:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	a8 = F
	a9 = al
M:
	an = d
	ba = a8
	bb = a9
	bc = f
	bd = y
	be = am
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	bf = an
P:
	ao = bf
	bg = ba
	bh = bb
	bi = bc
	bj = bd
	bk = be
t:
	de = m.G1
	if de == 0 {
		goto Q
	}
	I = ao
	J = bg
	g = bh
	ap = bi
	V = bj
	K = bk
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	z = c
T:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	Y = ap
V:
	dR = m.G1
	if dR == 0 {
		goto W
	}
X:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
Z:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	e0 = m.G1
	if e0 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 28
	bV = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bW
	aH = b2
	aI = b1
	A = bX
	B = bY
	C = bZ
	D = b0
	goto k
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = p
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 28
	m.StepsLeft = b
	return 0
l:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto m
n:
	cb = m.G0
	aJ = cb - 48
	m.G0 = aJ
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(s+20))))
	c = aJ
	E = cc - 2
	goto o
p:
	switch E {
	case 0, 1:
		d = s
		aN = E
		goto u
	case 2:
	default:
		an = s
		ba = E
		bb = A
		bc = B
		bd = C
		be = D
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = *(*int32)(unsafe.Add(a, uint32(s+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	ab = aL
	P = aK
	goto q
r:
	m.StepsLeft = b - 1
	cf = Fn4028(m, 2, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		h = ab
		i = c
		j = P
		k = A
		l = B
		n = C
		o = D
		p = 0
		goto a
	}
	ac = cf
	goto s
v:
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	cj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	aO = 12
	aP = *(*int32)(unsafe.Add(a, uint32(Q+aO)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(aR+44)))
	cl = *(*int32)(unsafe.Add(a, uint32(aQ+aO)))
	aS = base.B2i32(ck != cl)
	if aS == ad {
		goto ad
	}
	ae = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	w = Q
	af = ae
	f = cj
	R = aS
	x = aP
	goto w
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(aR+48)))
	ae = cm
	goto ae
x:
	m.StepsLeft = b - 1
	co = Fn5838(m, 98328)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cp = m.G1
	if cp == aT {
		h = d
		i = c
		j = w
		k = af
		l = f
		n = R
		o = x
		p = aT
		goto a
	}
	t = co
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	goto A
B:
	aU = 0
	cs = m.G1
	if cs == 2 {
		goto af
	}
	S = t
	aW = aU
ag:
	cz = m.G0
	cA = m.G1
	if cA != 0 {
		goto ah
	}
	ag = cz
ai:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto aj
	}
	aX = aU
ak:
	if base.B2i32(cB == 0)|base.B2i32(aX == 0) != 0 {
		goto al
	}
	aY = S
am:
	cL = m.G1
	if cL == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cV = m.G1
	if cV == 1 {
		h = d
		i = c
		j = w
		k = t
		l = f
		n = R
		o = x
		p = 2
		goto a
	}
	y = a0
	goto C
ao:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ag
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	a0 = 0
	goto g
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	S = cx
	aW = cy
	goto ag
ah:
	ag = aW
	goto ai
aj:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aX = cI
	goto ak
al:
	m.StepsLeft = b - 1
	cJ = Fn12435(m, S)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto ao
	}
	aY = cJ
	goto am
an:
	m.G0 = ag
	a0 = aY
	goto g
D:
	if y != 0 {
		I = d
		J = w
		g = t
		ap = f
		V = y
		K = x
		goto R
	}
	a1 = w + 12
	a2 = c + 16
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	ah = a2
	T = a1
	goto E
F:
	m.StepsLeft = b - 1
	cY = Fn8460(m, f)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = d
		i = c
		j = ah
		k = T
		l = f
		n = y
		o = x
		p = 3
		goto a
	}
	F = cY
	goto G
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(T))) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c1 = m.G0
	ai = c1 - 16
	m.G0 = ai
	if G == 0 {
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[36]))
	if c2 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn12770(m, G)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = ai + 16
	al = G
	am = a3
	goto I
ap:
	a4 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a4 == 0 {
		goto aq
	}
	H = a4
ar:
	if H == 0 {
		U = H
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[40]))
	if c4 != 0 {
		U = H
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H+328)))
	m.StepsLeft = b - 1
	Fn5763(m, c5, G)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	c6 = Fn5645(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, c6, G)
	a = m.M
	b = m.StepsLeft
	goto d
aq:
	m.StepsLeft = b - 1
	aj = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	ak = 0
	if aj == ak {
		U = ak
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if a5 == 0 {
		U = ak
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	H = c3
	goto ar
J:
	m.StepsLeft = b - 1
	Fn8392(m, f)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = d
		i = c
		j = F
		k = al
		l = f
		n = y
		o = am
		p = 4
		goto a
	}
	goto K
L:
	a6 = d + 8
	*(*int32)(unsafe.Add(a, uint32(a6))) = F
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(d+21))) = uint8(da)
	a7 = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a7
	db = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = db
	a9 = a6
	goto M
O:
	dd = *(*int32)(unsafe.Add(a, uint32(an+8)))
	bf = dd
	goto P
Q:
	m.G0 = c + 48
	m.StepsLeft = b
	return ao
S:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z = dg
	goto T
U:
	L = 0
	di = m.G1
	if di == 2 {
		goto as
	}
	N = z
	bl = L
	bm = L
	bn = L
at:
	dr = m.G1
	if dr == 2 {
		goto au
	}
	bo = L
av:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto aw
	}
	bp = 12
	bq = *(*int32)(unsafe.Add(a, uint32(N+bp)))
	br = 16
	bs = bq + br
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(N+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+br)))
	dB = *(*int32)(unsafe.Add(a, uint32(bv+44)))
	dC = *(*int32)(unsafe.Add(a, uint32(bu+bp)))
	if dB == dC {
		goto ax
	}
	aq = bt
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	ar = dA
	as = bw
	at = aq
	bx = base.B2i32(aq == bw)
az:
	if bx != 0 {
		goto aA
	}
	by = 1
aB:
	au = 0
	dE = m.G1
	if base.B2i32(dE == au)|base.B2i32(bo == au) != 0 {
		goto aC
	}
	bz = au
aD:
	if bz != 0 {
		goto aE
	}
aF:
	dG = m.G1
	if dG == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dQ = m.G1
	if dQ == 1 {
		h = I
		i = z
		j = J
		k = g
		l = ap
		n = V
		o = K
		p = 5
		goto a
	}
	Y = bA
	goto V
as:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	do = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	N = dn
	bl = dq
	bm = do
	bn = dp
	goto at
aH:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(X))) = N
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ar
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	bA = 0
	goto h
au:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bo = dx
	goto av
aw:
	ar = bl
	as = bm
	at = bn
	bx = L
	goto az
ax:
	dD = *(*int32)(unsafe.Add(a, uint32(bv+48)))
	aq = dD
	goto ay
aA:
	by = dy
	goto aB
aC:
	bz = by
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn11525(m, N, as, at)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aH
	}
	goto aF
aG:
	bA = ar
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = K
	dS = m.G0
	av = dS - 16
	m.G0 = av
	if g == 0 {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, _consts[36]))
	if dT != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn12770(m, g)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = av + 16
	goto X
aI:
	bB = *(*int32)(unsafe.Add(a, _consts[34]))
	if bB == 0 {
		goto aJ
	}
	O = bB
aK:
	if O == 0 {
		Z = O
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, _consts[40]))
	if dV != 0 {
		Z = O
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O+328)))
	m.StepsLeft = b - 1
	Fn5763(m, dW, g)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	dX = Fn5645(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, dX, g)
	a = m.M
	b = m.StepsLeft
	goto e
aJ:
	m.StepsLeft = b - 1
	aw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = aw
	ax = 0
	if aw == ax {
		Z = ax
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if bC == 0 {
		Z = ax
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	O = dU
	goto aK
Y:
	ay = 0
	dZ = m.G1
	if dZ == 2 {
		goto aL
	}
	u = I
	bD = ay
	bE = ay
aM:
	d7 = m.G1
	if d7 == 2 {
		goto aN
	}
	bF = ay
aO:
	ee = m.G1
	if ee == 0 {
		goto aP
	}
	aB = bD
	bI = bE
aQ:
	eg = m.G1
	if eg == 0 {
		goto aR
	}
	aC = aB
	aD = bI
aS:
	eh = m.G1
	bL = 0
	if base.B2i32(eh == bL)|base.B2i32(bF == bL) != 0 {
		goto aT
	}
aU:
	ej = m.G1
	if ej == 0 {
		goto aV
	}
f:
	ek = m.G1
	if ek == 0 {
		goto aW
	}
i:
	eu = m.G1
	if eu == 1 {
		h = I
		i = z
		j = J
		k = g
		l = Y
		n = V
		o = K
		p = 6
		goto a
	}
	goto Z
aL:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(az)))
	d5 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	u = d4
	bD = d5
	bE = d6
	goto aM
aX:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	goto i
aN:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bF = ed
	goto aO
aP:
	aa = u + 12
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	bG = u + 16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = bH
	*(*int32)(unsafe.Add(a, uint32(bH))) = aA
	*(*int32)(unsafe.Add(a, uint32(bG))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa))) = aa
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(u+21))))
	aB = base.B2i32(ef != 1)
	bI = aA
	goto aQ
aR:
	if aB != 0 {
		goto f
	}
	bJ = u + 8
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK == 0 {
		goto f
	}
	aC = bJ
	aD = bK
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn8392(m, aD)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aX
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	goto f
aW:
	m.StepsLeft = b - 1
	Fn5863(m, u, 24)
	a = m.M
	b = m.StepsLeft
	goto i
aa:
	ew = m.G1
	if ew == 2 {
		goto aY
	}
	aF = J
aZ:
	eD = m.G1
	if eD == 2 {
		goto a0
	}
	bM = 0
a1:
	eK = m.G1
	if eK == 0 {
		goto a2
	}
	aG = aF
a3:
	eM = m.G1
	bO = 0
	if base.B2i32(eM == bO)|base.B2i32(bM == bO) != 0 {
		goto a4
	}
a5:
	eO = m.G1
	if eO == 0 {
		goto a6
	}
a7:
	eZ = m.G1
	if eZ == 1 {
		h = I
		i = z
		j = J
		k = g
		l = Y
		n = V
		o = K
		p = 7
		goto a
	}
	goto ab
aY:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aF = eC
	goto aZ
a8:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + bQ
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = aG
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + bQ
	goto a7
a0:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bM = eJ
	goto a1
a2:
	bN = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	*(*int32)(unsafe.Add(a, uint32(bN+16))) = Y
	eL = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	aG = eL
	goto a3
a4:
	bP = 1
	m.StepsLeft = b - 1
	Fn12436(m, aG, bP)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == bP {
		goto a8
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bi, bj, bk, bl, bm, v, bn, bo, bp, bq, br, bs, d, c, J int32
	var w, ac, r, bt, bu, bv, bw, bx, by, bz, f, bA, au, K, bB, bC int32
	var bD, bE, bF, L, bG, bH, bI, bJ, o, x, E, av, bK, bL, bM, bN int32
	var bO, bP, bQ, ad, bR, y, bS, bT, aw, ax, ay, N, O, bU, ae, az int32
	var bV, aA, bW, bX, bY, aB, bZ, aC, P, Q, b0, b1, af, b2, aD, b3 int32
	var b4, aE, aF, aG, aH, b5, b6, b7, b8, b9, ca, R, cb, cc, cd, aI int32
	var ce, e, cf, cg, ch, ci, cj, ck, cl, cm, s, cn, co, cp, cq, cr int32
	var cs, ct, ag, cu, aJ, cv, aK, cw, aL, cx, cy, cz, aM, cA, cB, aN int32
	var cC, cD, cE, cF, cG, aO, cH, cI, cJ, cK, cL, aP, cM, cN, z, cO int32
	var S, T, cP, U, aQ, ah, cQ, aR, cR, aS, cS, aT, cT, aU, aV, cU int32
	var aW, cV, V, t, p, q, cW, cX, cY, aX, cZ, W, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, X, c9, da, db, dc, dd, de, df, dg, aY, aZ int32
	var dh, di, a0, dj, dk, dl, dm, dn, do, a1, dp, dq, dr, ds, dt, a2 int32
	var du, a3, A, dv, ai, a4, aj, Y, dw, dx, dy, u, dz, Z, dA, dB int32
	var dC, dD, B, F, G, H, dE, a5, dF, dG, dH, dI, dJ, ak, dK, dL int32
	var dM, I, al, a6, dN, dO, dP, dQ, dR, dS, dT, am, dU, dV, aa, a7 int32
	var dW, a8, a9, dX, dY, dZ, d0, an, d1, ba, d2, d3, bb, bc, d4, d5 int32
	var d6, d7, d8, d9, ao, ea, eb, ec, ed, ee, ap, aq, ar, as, ef, eg int32
	var ab, eh, ei, ej, bd, be, bf, bg, bh, ek, el, at, em, en, eo, g int32
	var h, i, j, k, l, n, ep, eq, er, es, et, eu, C, ev, ew, ex int32
	D = 0
	bi = m.G1
	if bi == 2 {
		goto n
	}
	d = l0
	c = l1
	J = D
	w = D
	ac = D
	r = D
o:
	bt = m.G1
	if bt == 2 {
		goto p
	}
	f = D
q:
	bA = m.G1
	au = 0
	if base.B2i32(bA == au)|base.B2i32(f == au) != 0 {
		goto r
	}
	e = ac
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	cN = m.G1
	if cN != 0 {
		goto v
	}
	z = base.B2i32(c == 0)
w:
	cO = m.G1
	if cO == 0 {
		goto x
	}
	V = c
	t = z
	p = w
	q = r
y:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	aX = V
A:
	cZ = m.G1
	if cZ != 0 {
		goto B
	}
	W = base.B2i32(p&1 == 0)
C:
	c0 = m.G1
	if W|c0 != 0 {
		goto D
	}
	A = p >> 1
E:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	aj = A
	Y = p
G:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	u = aj
I:
	dz = m.G1
	if dz == 0 {
		goto J
	}
	Z = t
K:
	dA = m.G1
	if dA == 0 {
		goto L
	}
M:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
c:
	dD = m.G1
	if dD == 0 {
		goto O
	}
	B = u
	F = Z
	G = Y
	H = q
d:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
Q:
	ee = m.G1
	if ee == 0 {
		goto R
	}
	ap = B
	aq = F
	ar = G
	as = H
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	ab = d
U:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 7) != 0 {
		goto V
	}
W:
	ej = m.G1
	if ej == 0 {
		goto X
	}
	bd = ab
	be = ap
	bf = aq
	bg = ar
	bh = as
Y:
	ek = m.G1
	if ek == 0 {
		goto Z
	}
	at = bd
aa:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
ac:
	eo = m.G1
	if eo == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	br = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bn
	c = bs
	J = bo
	w = bp
	ac = bq
	r = br
	goto o
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = n
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	m.StepsLeft = b
	return 0
p:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto q
r:
	K = 0
	bB = m.G1
	if bB == 2 {
		goto ae
	}
	o = d
	x = 27869144
	E = K
	av = K
af:
	bK = m.G1
	if bK == 2 {
		goto ag
	}
	ad = K
ah:
	bR = m.G1
	if bR != 0 {
		goto ai
	}
	y = base.B2i32(o == 0)
aj:
	bS = m.G1
	if bS == 0 {
		goto ak
	}
	ay = K
	N = E
	O = y
al:
	bU = m.G1
	if bU == 0 {
		goto am
	}
an:
	bV = m.G1
	aA = 0
	if base.B2i32(bV == aA)|base.B2i32(ad == aA) != 0 {
		goto ao
	}
ap:
	bX = m.G1
	if bX == 0 {
		goto aq
	}
ar:
	bY = m.G1
	if bY == 0 {
		goto as
	}
	P = N
	Q = O
e:
	b0 = m.G1
	if b0 == 0 {
		goto at
	}
	af = x
au:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(ad == 1) != 0 {
		goto av
	}
aw:
	b4 = m.G1
	if b4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		g = d
		h = c
		i = J
		j = w
		k = ac
		l = r
		n = 0
		goto a
	}
	e = aI
	goto s
ae:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = bG
	x = bH
	E = bJ
	av = bI
	goto af
g:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aH
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aF
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aI = 0
	goto f
ag:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ad = bQ
	goto ah
ai:
	y = av
	goto aj
ak:
	if y != 0 {
		P = E
		Q = y
		goto e
	}
	if o&3 != 0 {
		P = E
		Q = y
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if bT&31 != 12 {
		P = E
		Q = y
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ax = aw & -2
	ay = ax
	N = aw
	O = ax
	goto al
am:
	ae = ay
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == ae {
		goto ar
	}
	az = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if az != 0 {
		ae = az
		goto ay
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5139(m, O, x)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aE = x
		aF = N
		aG = O
		aH = 0
		goto g
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aB = o + 20
	if N&1 != 0 {
		goto az
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bZ
aA:
	aI = aC
	goto f
az:
	aC = aB
	goto aA
at:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	af = b1
	goto au
av:
	m.StepsLeft = b - 1
	Fn5140(m, o, af)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b3 = m.G1
	if b3 == aD {
		aE = af
		aF = P
		aG = Q
		aH = aD
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cg = m.G1
	if cg == 2 {
		goto aB
	}
	s = d
aC:
	cn = m.G1
	if cn == 2 {
		goto aD
	}
	ag = 0
aE:
	cu = m.G1
	if cu != 0 {
		goto aF
	}
	aJ = base.B2i32(s == 0)
aG:
	cv = m.G1
	if cv == 0 {
		goto aH
	}
aI:
	cw = m.G1
	aL = 0
	if base.B2i32(cw == aL)|base.B2i32(ag == aL) != 0 {
		goto aJ
	}
b:
	cy = m.G1
	if cy == 0 {
		goto h
	}
aK:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ag == 1) != 0 {
		goto aL
	}
aM:
	cB = m.G1
	if cB == 0 {
		goto aN
	}
h:
	aP = 1
	cM = m.G1
	if cM == aP {
		g = d
		h = c
		i = J
		j = w
		k = e
		l = r
		n = aP
		goto a
	}
	goto u
aB:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	s = cm
	goto aC
i:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aN
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aO
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = s
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aO
	goto h
aD:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ag = ct
	goto aE
aF:
	aJ = c
	goto aG
aH:
	if aJ != 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if aK&2048 != 0 {
		goto aK
	}
	if aK&16415 != 16389 {
		goto b
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn9598(m, s)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aN = 0
		goto i
	}
	goto b
aL:
	m.StepsLeft = b - 1
	Fn5243(m, s)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cA = m.G1
	if cA == aM {
		aN = aM
		goto i
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	z = J
	goto w
x:
	if z != 0 {
		B = c
		F = z
		G = w
		H = r
		goto d
	}
	if c&3 != 0 {
		B = c
		F = z
		G = w
		H = r
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&31 != 7 {
		B = c
		F = z
		G = S
		H = r
		goto d
	}
	T = S & 8192
	if T != 0 {
		goto aO
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = cP
aP:
	aQ = 3
	ah = 1
	switch U - ah {
	case 0:
		aU = U
		aV = aQ
		goto j
	case 1:
		aS = ah
		goto k
	case 2:
		goto aQ
	default:
		ap = c
		aq = U
		ar = aQ
		as = ah
		goto S
	}
aO:
	U = int32(uint32(S)>>15) & 127
	goto aP
j:
	if T != 0 {
		goto aR
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aW = cU
aS:
	cV = *(*int32)(unsafe.Add(a, uint32(aW)))
	V = cV
	t = aU
	p = aV
	q = e + 4
	goto y
k:
	if T != 0 {
		goto aT
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aT = cS
aU:
	cT = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = aS
	aV = cT
	goto j
aQ:
	if T != 0 {
		goto aV
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aR = cQ
aW:
	cR = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	aS = cR
	goto k
aV:
	aR = c + 12
	goto aW
aT:
	aT = c + 12
	goto aU
aR:
	aW = c + 12
	goto aS
z:
	m.StepsLeft = b - 1
	cX = Fn4261(m, V, q, 624, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = d
		h = V
		i = t
		j = p
		k = e
		l = q
		n = 2
		goto a
	}
	aX = cX
	goto A
B:
	W = aX
	goto C
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto aX
	}
	a3 = W
aY:
	A = a3
	goto E
aX:
	c2 = m.G1
	if c2 == 2 {
		goto aZ
	}
	X = p
a0:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto a1
	}
	aY = 0
a2:
	if base.B2i32(c9 == 0)|base.B2i32(aY == 0) != 0 {
		goto a3
	}
	a0 = X
a4:
	dj = m.G1
	if dj == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	du = m.G1
	if du == 1 {
		g = d
		h = W
		i = t
		j = p
		k = e
		l = q
		n = 3
		goto a
	}
	a3 = a2
	goto aY
aZ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	X = c8
	goto a0
a6:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aZ
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + a1
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = X
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + a1
	a2 = 0
	goto l
a1:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aY = dg
	goto a2
a3:
	aZ = 0
	m.StepsLeft = b - 1
	dh = Fn7510(m, X, aZ)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto a6
	}
	a0 = dh
	goto a4
a5:
	a2 = a0
	goto l
F:
	if uint32(A-625) < 4294966672 {
		bd = d
		be = A
		bf = t
		bg = p
		bh = q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e+2504))) = A
	ai = e + 2500
	a4 = ai - A<<2 + 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4
	aj = a4
	Y = ai
	goto G
H:
	m.StepsLeft = b - 1
	dx = Fn7704(m, t)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		g = d
		h = aj
		i = t
		j = Y
		k = e
		l = q
		n = 4
		goto a
	}
	u = dx
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	Z = base.B2i32(u == 0)
	goto K
L:
	if Z != 0 {
		goto c
	}
	if u&3 != 0 {
		goto c
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn5669(m, d, u)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = d
		h = u
		i = Z
		j = Y
		k = e
		l = q
		n = 5
		goto a
	}
	goto c
O:
	m.StepsLeft = b
	return d
P:
	a5 = 0
	dF = m.G1
	if dF == 2 {
		goto a7
	}
	I = B
	al = 7
	a6 = a5
a8:
	dN = m.G1
	if dN == 2 {
		goto a9
	}
	am = a5
ba:
	dU = m.G1
	dV = m.G1
	if dV != 0 {
		goto bb
	}
	aa = base.B2i32(I != 10)
bc:
	if aa != 0 {
		goto bd
	}
	a7 = 1
be:
	if a7 != 0 {
		goto bf
	}
bg:
	dZ = m.G1
	if dZ == 0 {
		goto bh
	}
	an = aa
bi:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(am == 1) != 0 {
		goto bj
	}
bk:
	d3 = m.G1
	if d3 == 0 {
		goto bl
	}
bm:
	ed = m.G1
	if ed == 1 {
		g = d
		h = B
		i = F
		j = G
		k = e
		l = H
		n = 6
		goto a
	}
	goto Q
a7:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ak)))
	dL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	I = dK
	al = dL
	a6 = dM
	goto a8
m:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bc
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = I
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bb
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto bm
a9:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	am = dT
	goto ba
bb:
	aa = a6
	goto bc
bd:
	a7 = dU
	goto be
bf:
	dW = m.G1
	a8 = 0
	if base.B2i32(dW == a8)|base.B2i32(am == a8) != 0 {
		goto bn
	}
bo:
	dY = m.G1
	if dY == 0 {
		goto bp
	}
	goto bg
bn:
	a9 = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, a9)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bb = aa
		bc = a9
		goto m
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	d0 = Fn5143(m, I)
	a = m.M
	b = m.StepsLeft
	an = d0
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5142(m, I, an, al)
	a = m.M
	b = m.StepsLeft
	ba = 1
	d2 = m.G1
	if d2 == ba {
		bb = an
		bc = ba
		goto m
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eg = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = eg
	goto U
V:
	m.StepsLeft = b - 1
	Fn5099(m, ab, 25300696, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = ab
		h = ap
		i = aq
		j = ar
		k = e
		l = as
		n = 7
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	el = *(*int32)(unsafe.Add(a, _consts[4]))
	at = el
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5099(m, at, 25257906, 0)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = at
		h = be
		i = bf
		j = bg
		k = e
		l = bh
		n = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9329(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cj, ck, cl, cm, cn, y, co, cp, cq, cr, cs, ct, cu, cv, c int32
	var E, ba, F, ax, G, H, z, cw, cx, cy, cz, cA, cB, cC, g, cD int32
	var cE, Z, cF, bb, bc, cG, cH, cI, cJ, cK, bd, cL, cM, L, C, cN int32
	var cO, cP, cQ, cR, cS, cT, ay, cU, cV, cW, be, bf, cX, bg, cY, cZ int32
	var az, c0, aa, c1, bh, bi, bj, bk, aA, c2, c3, bl, c4, bm, c5, bn int32
	var bo, bp, c6, c7, c8, c9, da, db, bq, dc, dd, de, aB, df, d, dg int32
	var I, dh, di, dj, br, bs, aC, ab, N, h, dk, O, bt, aD, aE, aF int32
	var dl, bu, dm, dn, bv, aG, do, ac, dp, bw, bx, dq, by, bz, P, e int32
	var aH, u, v, dr, ad, aI, aJ, ds, dt, du, D, dv, dw, bA, dx, Q int32
	var dy, bB, dz, aK, dA, dB, dC, dD, dE, aL, dF, dG, dH, aM, bC, aN int32
	var dI, dJ, dK, dL, dM, dN, dO, aO, dP, dQ, ae, dR, bD, dS, dT, j int32
	var dU, dV, aP, dW, dX, bE, dY, dZ, d0, bF, bG, bH, d1, d2, d3, d4 int32
	var d5, d6, aQ, d7, d8, d9, bI, ea, aR, eb, aS, ec, af, ed, ee, ef int32
	var eg, eh, ag, ei, ej, ek, el, f, bJ, aT, R, em, en, eo, ep, eq int32
	var er, es, ah, et, ai, eu, ev, bK, aj, ak, ew, bL, ex, ey, w, ez int32
	var al, eA, eB, bM, am, an, eC, eD, bN, eE, bO, eF, eG, bP, bQ, bR int32
	var bS, bT, eH, bU, bV, bW, bX, eI, eJ, aU, eK, eL, eM, aV, aW, aX int32
	var aY, aZ, eN, eO, eP, eQ, eR, eS, ao, eT, eU, eV, bY, eW, bZ, A int32
	var eX, ap, eY, eZ, e0, e1, e2, a0, e3, e4, e5, i, J, b0, e6, e7 int32
	var e8, e9, fa, fb, fc, aq, fd, S, fe, ff, ar, as, b1, b2, fg, b3 int32
	var fh, fi, fj, b4, a1, fk, at, fl, fm, b5, fn, fo, au, fp, fq, fr int32
	var a2, a3, fs, ft, fu, fv, fw, fx, a4, fy, fz, fA, fB, fC, fD, b6 int32
	var b7, fE, fF, fG, fH, fI, fJ, fK, fL, a5, fM, fN, fO, av, a6, aw int32
	var fP, fQ, fR, fS, fT, fU, fV, a7, fW, b8, fX, fY, fZ, b9, f0, f1 int32
	var ca, f2, f3, f4, f5, f6, f7, a8, f8, f9, ga, cb, gb, cc, gc, K int32
	var T, U, V, W, X, Y, gd, ge, gf, a9, cd, ce, cf, cg, ch, ci int32
	var gg, gh, gi, k, l, n, o, p, q, r, s, t, gj, gk, gl, gm int32
	var gn, gp, B, gq, gr, gs int32
	_, _ = dX, fZ
	x = 0
	cj = m.G1
	if cj == 2 {
		goto p
	}
	c = l0
	E = x
	ba = x
	F = x
	ax = x
	G = x
	H = x
	z = x
q:
	cw = m.G1
	if cw == 2 {
		goto r
	}
	g = x
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	Z = ba
u:
	cF = m.G1
	bb = 0
	if base.B2i32(cF == bb)|base.B2i32(g == bb) != 0 {
		goto v
	}
	d = ax
w:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	I = base.B2i32(c == 0)
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	aC = E
	ab = I
	N = F
	h = H
A:
	dk = m.G1
	if dk == 0 {
		goto B
	}
	aE = aC
	aF = G
C:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
	bv = aE
	aG = aF
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	P = bv
	e = ab
	aH = N
	u = aG
	v = z
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
	aJ = aH
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	D = aJ
O:
	dv = m.G1
	if dv == 0 {
		goto P
	}
	Q = P
Q:
	dy = m.G1
	if Q != 0 {
		goto R
	}
	bB = 1
S:
	if bB != 0 {
		goto T
	}
	aS = Q
U:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	bZ = aS
W:
	A = bZ
X:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto aa
	}
	b6 = base.B2i32(e == 0)
ab:
	if b6 != 0 {
		goto ac
	}
	b7 = 1
ad:
	if b7 != 0 {
		goto ae
	}
af:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	cc = c
ah:
	gc = m.G1
	if gc == 0 {
		goto ai
	}
	K = cc
	T = A
	U = e
	V = D
	W = u
	X = h
	Y = v
b:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
ak:
	gf = m.G1
	if gf == 0 {
		goto al
	}
	a9 = K
	cd = T
	ce = U
	cf = V
	cg = W
	ch = X
	ci = Y
am:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	gi = m.G1
	if gi == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 32
	cn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = co
	E = cu
	ba = cv
	F = cp
	ax = cq
	G = cr
	H = cs
	z = ct
	goto q
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = t
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = s
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 32
	m.StepsLeft = b
	return 0
r:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	g = cC
	goto s
t:
	cE = *(*int32)(unsafe.Add(a, _consts[19]))
	Z = cE
	goto u
v:
	bc = 0
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	L = Z
	C = 1
ar:
	cN = m.G1
	if cN == 2 {
		goto as
	}
	ay = bc
at:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto au
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	be = base.B2i32(uint32(C) <= uint32(cW))
av:
	if be != 0 {
		goto aw
	}
	bf = 1
ax:
	if bf != 0 {
		goto ay
	}
	aa = L
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	aA = C
aB:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ay == 1) != 0 {
		goto aC
	}
	bm = aa
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	df = m.G1
	if df == 1 {
		k = c
		l = E
		n = Z
		o = F
		p = ax
		q = G
		r = H
		s = z
		t = 0
		goto a
	}
	d = aB
	goto w
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bd)))
	cM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	L = cL
	C = cM
	goto ar
h:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bp
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	aB = 0
	goto c
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ay = cT
	goto at
au:
	be = bc
	goto av
aw:
	bf = cU
	goto ax
ay:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(ay == bg) != 0 {
		goto aF
	}
	az = L
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	aa = az
	goto az
aF:
	m.StepsLeft = b - 1
	cY = Fn5667(m, L, C)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bn = L
		bo = C
		bp = 0
		goto h
	}
	az = cY
	goto aG
aH:
	aB = az
	goto c
aA:
	bh = 4
	bi = C << 2
	if uint32(bi) <= uint32(bh) {
		goto aI
	}
	bj = bi
aJ:
	if 126 <= uint32(C) {
		goto aK
	}
	bk = bj + 12
aL:
	aA = bk
	goto aB
aI:
	bj = bh
	goto aJ
aK:
	bk = 16
	goto aL
aC:
	m.StepsLeft = b - 1
	c3 = Fn5668(m, aa, 0, aA)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c4 = m.G1
	if c4 == bl {
		bn = aa
		bo = aA
		bp = bl
		goto h
	}
	bm = c3
	goto aD
aE:
	aB = bm
	goto c
x:
	I = Z
	goto y
z:
	if I != 0 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	if c&3 != 0 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if di&31 != 12 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, _consts[82]))
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bs = br & -2
	aC = bs
	ab = bs
	N = br
	h = dj
	goto A
B:
	O = aC
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = base.B2i32(O == 27874188)
	if O == 27874188 {
		bv = O
		aG = bt
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aD != 0 {
		O = aD
		goto aM
	}
	aE = aD
	aF = bt
	goto C
D:
	m.StepsLeft = b - 1
	Fn5139(m, ab, 27874188)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dm = m.G1
	if dm == bu {
		k = c
		l = aE
		n = ab
		o = N
		p = d
		q = aF
		r = h
		s = z
		t = bu
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ac = c + 20
	if N&1 != 0 {
		goto aN
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bw = dp
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&31 != 12 {
		a9 = c
		cd = ac
		ce = bx
		cf = N
		cg = aG
		ch = h
		ci = z
		goto am
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bz = by & -2
	P = ac
	e = bx
	aH = bz
	u = bz
	v = by
	goto I
aN:
	bw = ac
	goto aO
J:
	ad = aH
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 27874188 {
		D = ad
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aI != 0 {
		ad = aI
		goto aP
	}
	aJ = aI
	goto K
L:
	m.StepsLeft = b - 1
	Fn5139(m, u, 27874188)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		k = c
		l = P
		n = e
		o = aJ
		p = d
		q = u
		r = h
		s = v
		t = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if v&1 != 0 {
		goto aQ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = dw
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	Q = base.B2i32(dx != 27874252)
	goto Q
aQ:
	bA = P
	goto aR
R:
	bB = dy
	goto S
T:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 3) != 0 {
		goto aS
	}
	aR = Q
aT:
	eb = m.G1
	if eb == 0 {
		A = aR
		goto X
	}
	aS = aR
	goto U
aS:
	aK = 0
	dA = m.G1
	if dA == 2 {
		goto aU
	}
	aM = e
	bC = aK
	aN = aK
aV:
	dI = m.G1
	if dI == 2 {
		goto aW
	}
	aO = aK
aX:
	dP = m.G1
	if dP == 0 {
		goto aY
	}
	ae = bC
aZ:
	dR = m.G1
	bD = 0
	if base.B2i32(dR == bD)|base.B2i32(aO == bD) != 0 {
		goto a0
	}
	j = ae
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	aP = aN
a3:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aO == 1) != 0 {
		goto a4
	}
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		k = c
		l = Q
		n = e
		o = D
		p = d
		q = u
		r = h
		s = v
		t = 3
		goto a
	}
	aR = bI
	goto aT
aU:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	dG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = dF
	bC = dH
	aN = dG
	goto aV
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bH
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bG
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bI = 0
	goto i
aW:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aO = dO
	goto aX
aY:
	dQ = *(*int32)(unsafe.Add(a, _consts[83]))
	ae = dQ
	goto aZ
a0:
	m.StepsLeft = b - 1
	dS = Fn5665(m, ae, 8, 40)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bF = ae
		bG = aN
		bH = 0
		goto j
	}
	j = dS
	goto a1
a2:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = 2
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dV | 16777216
	aP = j + 16
	goto a3
a4:
	m.StepsLeft = b - 1
	dX = Fn9448(m, aP, 27761600, aM)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dY = m.G1
	if dY == bE {
		bF = j
		bG = aP
		bH = bE
		goto j
	}
	goto a5
a6:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d0 | 32768
	m.StepsLeft = b - 1
	Fn5671(m, j)
	a = m.M
	b = m.StepsLeft
	bI = j
	goto i
V:
	af = 0
	ed = m.G1
	if ed == 2 {
		goto a7
	}
	f = e
	bJ = af
	aT = af
	R = af
a8:
	em = m.G1
	if em == 2 {
		goto a9
	}
	ah = af
ba:
	et = m.G1
	if et != 0 {
		goto bb
	}
	ai = base.B2i32(f < 0)
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	aj = ai
	ak = aT
be:
	ew = m.G1
	bL = 0
	if base.B2i32(ew == bL)|base.B2i32(ah == bL) != 0 {
		goto bf
	}
	w = aj
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	al = ak
bi:
	eA = m.G1
	if eA == 0 {
		goto bj
	}
	am = al
	an = R
bk:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ah == 1) != 0 {
		goto bl
	}
	bO = f
bm:
	eF = m.G1
	if eF == 0 {
		goto bn
	}
	bQ = bO
bo:
	bR = bQ
	bS = am
	bT = an
bp:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	bU = bR
	bV = w
	bW = bS
	bX = bT
br:
	eI = m.G1
	if eI == 0 {
		goto bs
	}
	aU = bU
bt:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ah == 2) != 0 {
		goto bu
	}
bv:
	eM = m.G1
	if eM == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eW = m.G1
	if eW == 1 {
		k = c
		l = aS
		n = e
		o = D
		p = d
		q = u
		r = h
		s = v
		t = 4
		goto a
	}
	bZ = bY
	goto W
a7:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(ag)))
	ej = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	f = ei
	bJ = el
	aT = ej
	R = ek
	goto a8
d:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = aZ
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aY
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	bY = 0
	goto k
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	ah = es
	goto ba
bb:
	ai = bJ
	goto bc
bd:
	if ai != 0 {
		bU = f
		bV = ai
		bW = aT
		bX = R
		goto br
	}
	ev = *(*int32)(unsafe.Add(a, _consts[83]))
	if 4 < uint32(f) {
		goto l
	}
	if uint32(f) <= 2 {
		goto l
	}
	bK = f<<3 + 20
bx:
	aj = ev
	ak = bK
	goto be
l:
	bK = 40
	goto bx
bf:
	m.StepsLeft = b - 1
	ex = Fn5665(m, aj, 8, ak)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aV = f
		aW = aj
		aX = ak
		aY = R
		aZ = 0
		goto d
	}
	w = ex
	goto bg
bh:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 2
	al = base.B2i32(uint32(f) < 5)
	goto bi
bj:
	if al != 0 {
		bR = f
		bS = al
		bT = R
		goto bp
	}
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if eB&16777216 != 0 {
		goto by
	}
	bM = 27761712
bz:
	am = w + 16
	an = bM
	goto bk
by:
	bM = 27761600
	goto bz
bl:
	m.StepsLeft = b - 1
	eD = Fn9448(m, am, an, f)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eE = m.G1
	if eE == bN {
		aV = f
		aW = w
		aX = am
		aY = an
		aZ = bN
		goto d
	}
	bO = eD
	goto bm
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	bP = eG | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	bQ = bP
	goto bo
bq:
	bY = w
	goto k
bs:
	eJ = *(*int32)(unsafe.Add(a, _consts[4]))
	aU = eJ
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5099(m, aU, 25357497, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		aV = aU
		aW = bV
		aX = bW
		aY = bX
		aZ = 2
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ap = 0
	eY = m.G1
	if eY == 2 {
		goto bA
	}
	i = A
	J = ap
	b0 = ap
bB:
	e6 = m.G1
	if e6 == 2 {
		goto bC
	}
	aq = ap
bD:
	fd = m.G1
	if fd != 0 {
		goto bE
	}
	S = base.B2i32(i == 0)
bF:
	fe = m.G1
	ff = m.G1
	if ff != 0 {
		goto bG
	}
	if S != 0 {
		au = S
		goto e
	}
	if i&3 != 0 {
		au = S
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar&2048 != 0 {
		au = ar
		goto e
	}
	as = ar
	b1 = base.B2i32(ar&16415 != 16389)
bH:
	if b1 != 0 {
		goto bI
	}
	b2 = 1
bJ:
	if b2 != 0 {
		goto bK
	}
	a1 = as
bL:
	fk = m.G1
	if fk == 0 {
		goto bM
	}
	at = a1
bN:
	fl = m.G1
	if fl == 0 {
		goto bO
	}
bP:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aq == 1) != 0 {
		goto bQ
	}
f:
	fo = m.G1
	if fo == 0 {
		goto m
	}
	au = at
e:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aq == 2) != 0 {
		goto bR
	}
bS:
	fr = m.G1
	if fr == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fB = m.G1
	if fB == 1 {
		k = c
		l = A
		n = e
		o = D
		p = d
		q = u
		r = h
		s = v
		t = 5
		goto a
	}
	goto Z
bA:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	i = e3
	J = e4
	b0 = e5
	goto bB
g:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = a3
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = i
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	goto m
bC:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aq = fc
	goto bD
bE:
	S = b0
	goto bF
bG:
	as = S
	b1 = ap
	goto bH
bI:
	b2 = fe
	goto bJ
bK:
	fg = m.G1
	b3 = 0
	if base.B2i32(fg == b3)|base.B2i32(aq == b3) != 0 {
		goto bU
	}
bV:
	fi = m.G1
	if fi != 0 {
		goto bW
	}
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = fj
bX:
	a1 = b4
	goto bL
bU:
	m.StepsLeft = b - 1
	Fn9598(m, i)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		a2 = as
		a3 = 0
		goto g
	}
	goto bV
bW:
	b4 = as
	goto bX
bM:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 & -16385
	at = base.B2i32(J == 0)
	goto bN
bO:
	if at != 0 {
		goto f
	}
	if J&3 != 0 {
		goto f
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5669(m, i, J)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fn = m.G1
	if fn == b5 {
		a2 = at
		a3 = b5
		goto g
	}
	goto f
bR:
	m.StepsLeft = b - 1
	Fn5243(m, i)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		a2 = au
		a3 = 2
		goto g
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b6 = e
	goto ab
ac:
	b7 = fC
	goto ad
ae:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 6) != 0 {
		goto bY
	}
bZ:
	goto af
bY:
	m.StepsLeft = b - 1
	Fn9270(m, c, 4448, A)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		k = c
		l = A
		n = e
		o = D
		p = d
		q = u
		r = h
		s = v
		t = 6
		goto a
	}
	goto bZ
ag:
	fH = m.G1
	if fH == 2 {
		goto b0
	}
	av = d
	a6 = h
	aw = A
b1:
	fP = m.G1
	if fP == 2 {
		goto b2
	}
	a7 = 0
b3:
	fW = m.G1
	b8 = 0
	if base.B2i32(fW == b8)|base.B2i32(a7 == b8) != 0 {
		goto b4
	}
b5:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(a7 == 1) != 0 {
		goto b6
	}
b7:
	f1 = m.G1
	if f1 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gb = m.G1
	if gb == 1 {
		k = c
		l = A
		n = e
		o = D
		p = d
		q = u
		r = h
		s = v
		t = 7
		goto a
	}
	cc = cb
	goto ah
b0:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	fN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	av = fM
	a6 = fN
	aw = fO
	goto b1
o:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ca
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = av
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = aw
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cb = 0
	goto n
b2:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	a7 = fV
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn10739(m, av)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		ca = 0
		goto o
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	fZ = Fn10743(m, av, a6, aw)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	f0 = m.G1
	if f0 == b9 {
		ca = b9
		goto o
	}
	goto b7
b8:
	cb = aw
	goto n
ai:
	m.StepsLeft = b
	return d
aj:
	m.StepsLeft = b - 1
	Fn5140(m, K, 25185429)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		k = K
		l = T
		n = U
		o = V
		p = d
		q = W
		r = X
		s = Y
		t = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn5140(m, a9, 25185429)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		k = a9
		l = cd
		n = ce
		o = cf
		p = d
		q = cg
		r = ch
		s = ci
		t = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, by, bz, bA, bB, bC, i, bD, bE, bF, bG, bH, bI, bJ, d, j int32
	var aI, aJ, al, aK, am, bK, bL, bM, bN, bO, bP, bQ, t, bR, bS, aL int32
	var an, e, bT, aM, bU, u, aN, bV, ao, bW, aO, bX, v, p, w, bY int32
	var aP, bZ, aQ, b0, b1, b2, b3, b4, b5, b6, E, b7, b8, b9, ca, cb int32
	var cc, cd, ce, aR, aS, cf, cg, aT, ch, ci, cj, ck, cl, cm, aU, cn int32
	var co, cp, cq, cr, aV, cs, ap, ct, k, cu, aW, x, F, cv, aX, aq int32
	var cw, aY, aZ, f, ar, as, cx, a0, y, G, cy, a1, at, cz, a2, a3 int32
	var a4, c, au, g, cA, a5, cB, a6, cC, H, av, a7, cD, cE, a8, I int32
	var J, z, cF, aw, cG, cH, h, cI, a9, cJ, cK, cL, ax, cM, K, cN int32
	var ba, bb, cO, cP, ay, az, cQ, L, cR, cS, cT, cU, cV, N, cW, cX int32
	var cY, cZ, O, bc, bd, be, c0, c1, c2, c3, c4, c5, c6, aA, c7, c8 int32
	var aB, P, Q, aC, c9, bf, da, db, R, dc, dd, bg, bh, de, df, bi int32
	var dg, bj, bk, dh, bl, bm, di, dj, dk, dl, dm, dn, S, do, dp, dq int32
	var bn, dr, T, ds, dt, U, du, dv, dw, dx, dy, q, dz, dA, dB, dC int32
	var dD, dE, l, A, V, bo, bp, aD, dF, dG, dH, dI, dJ, dK, dL, B int32
	var dM, dN, bq, dO, dP, aE, r, dQ, dR, W, dS, br, dT, dU, C, dV int32
	var dW, D, dX, dY, bs, dZ, X, d0, d1, d2, aF, d3, d4, d5, Y, Z int32
	var aa, ab, ac, d6, d7, d8, d9, ea, eb, s, ec, ed, ee, ef, ad, eg int32
	var eh, ei, aG, aH, ej, bt, bu, bv, bw, bx, ek, ae, af, ag, ah, ai int32
	var aj, ak, el, em, en, eo, ep, eq, n, er, es, et int32
	o = 0
	by = m.G1
	if by == 2 {
		goto r
	}
	d = l0
	j = l1
	aI = o
	aJ = o
	al = o
	aK = o
	am = o
s:
	bK = m.G1
	if bK == 2 {
		goto t
	}
	t = o
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	an = aI
	e = aJ
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	v = d
	p = an
	w = aK
y:
	bY = m.G1
	if p != 0 {
		goto z
	}
	aP = 1
A:
	if aP != 0 {
		goto B
	}
	k = v
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	f = k
	ar = p
	as = w
g:
	cx = m.G1
	if cx == 0 {
		goto E
	}
	a4 = f
F:
	c = a4
	au = ar
	g = as
h:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	H = au
	av = al
	a7 = am
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	I = j
	J = av
	z = a7
J:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(t == 1) != 0 {
		goto K
	}
	h = I
L:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	ax = H
N:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	ay = ax
	az = J
P:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(t == 2) != 0 {
		goto Q
	}
	T = c
R:
	ds = m.G1
	if ds == 0 {
		goto S
	}
T:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(t == 3) != 0 {
		goto U
	}
V:
	ad = T
e:
	eg = m.G1
	if eg == 0 {
		goto W
	}
	aG = ad
	aH = h
i:
	ej = m.G1
	if ej == 0 {
		goto X
	}
	bu = aG
	bv = aH
Y:
	bw = bu
	bx = bv
Z:
	ek = m.G1
	if ek == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bD
	j = bJ
	aI = bE
	aJ = bF
	al = bG
	aK = bH
	am = bI
	goto s
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = ak
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aj
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 28
	m.StepsLeft = b
	return 0
t:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	t = bQ
	goto u
v:
	bS = m.G0
	aL = bS - 16
	m.G0 = aL
	an = base.B2i32(d == 0)
	e = aL
	goto w
x:
	if an|d&3 != 0 {
		goto ab
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u&31 != 26 {
		goto j
	}
	if u&127002 == 53274 {
		goto j
	}
	if u&131072 != 0 {
		goto ac
	}
	aN = 1610612736
ad:
	ao = aN
ae:
	bW = base.B2i32(u&127007 != 53274)
	if u&127007 != 53274 {
		f = d
		ar = bW
		as = ao
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(aO)))
	v = aO
	p = base.B2i32(bX&30 != 2)
	w = ao
	goto y
ab:
	aM = d + 8
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = d
	ar = aM
	as = bU
	goto g
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ao = bV
	goto ae
ac:
	aN = 1879048193
	goto ad
z:
	aP = bY
	goto A
B:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(t == aQ) != 0 {
		goto af
	}
	ap = v
ag:
	ct = m.G1
	if ct == 0 {
		c = ap
		au = p
		g = w
		goto h
	}
	k = ap
	goto C
af:
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	E = v
ai:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto aj
	}
	aR = 0
ak:
	if base.B2i32(b7 == 0)|base.B2i32(aR == 0) != 0 {
		goto al
	}
	aT = E
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cs = m.G1
	if cs == 1 {
		ae = v
		af = j
		ag = p
		ah = al
		ai = w
		aj = am
		ak = 0
		goto a
	}
	ap = aV
	goto ag
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	E = b6
	goto ai
ao:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aU
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aU
	aV = 0
	goto k
aj:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aR = ce
	goto ak
al:
	aS = 1
	m.StepsLeft = b - 1
	cf = Fn4464(m, E, aS, 10)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aS {
		goto ao
	}
	aT = cf
	goto am
an:
	aV = aT
	goto k
D:
	if k == 0 {
		goto l
	}
	if k&3 != 0 {
		goto l
	}
	x = k + 4
b:
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if F == 0 {
		goto ap
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if cv&8220 != 0 {
		goto aq
	}
	aY = F
ar:
	aZ = aY
as:
	c = aZ
	au = p
	g = w
	goto h
l:
	switch k {
	case 0:
		x = 28518452
		goto b
	default:
	case 2:
		goto at
	case 6:
		goto au
	}
	if k&1 != 0 {
		goto av
	}
	aW = 28520028
aw:
	x = aW
	goto b
au:
	x = 28518448
	goto b
at:
	x = 28518444
	goto b
av:
	aW = 28518380
	goto aw
ap:
	aZ = 0
	goto as
aq:
	aX = F
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cw&8220 != 0 {
		aX = aq
		goto ax
	}
	aY = aq
	goto ar
E:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	y = f + 4
c:
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if G == 0 {
		goto ay
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if cy&8220 != 0 {
		goto az
	}
	a2 = G
aA:
	a3 = a2
aB:
	a4 = a3
	goto F
m:
	switch f {
	case 0:
		y = 28518452
		goto c
	default:
	case 2:
		goto aC
	case 6:
		goto aD
	}
	if f&1 != 0 {
		goto aE
	}
	a0 = 28520028
aF:
	y = a0
	goto c
aD:
	y = 28518448
	goto c
aC:
	y = 28518444
	goto c
aE:
	a0 = 28518380
	goto aF
ay:
	a3 = 0
	goto aB
az:
	a1 = G
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if cz&8220 != 0 {
		a1 = at
		goto aG
	}
	a2 = at
	goto aA
G:
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	cB = *(*int32)(unsafe.Add(a, _consts[84]))
	a6 = cB + g&524287*20
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a6+16))))
	H = a6
	av = base.B2i32(uint32(a5) <= uint32(cC))
	a7 = a5
	goto H
I:
	if av != 0 {
		aG = c
		aH = j
		goto i
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c+91))))
	if 174 < uint32(j) {
		goto aH
	}
	a8 = j
aI:
	I = a8
	J = e + 15
	z = base.B2i32(uint32(cE) < 8)
	goto J
aH:
	a8 = int32(uint32(j) >> 4)
	goto aI
K:
	aw = 1
	m.StepsLeft = b - 1
	cG = Fn9379(m, H, I, aw, J, z)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aw {
		ae = c
		af = I
		ag = H
		ah = J
		ai = g
		aj = z
		ak = aw
		goto a
	}
	h = cG
	goto L
M:
	if h == 0 {
		aG = c
		aH = h
		goto i
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+90))))
	if uint32(a9) <= uint32(cJ) {
		goto n
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if cK&16 != 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(c+90))) = uint8(a9)
n:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	ax = base.B2i32(cL != 1)
	goto N
O:
	if ax != 0 {
		ad = c
		goto e
	}
	K = c + 91
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ba = 1
	bb = cN + ba
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bb)
	cO = *(*int32)(unsafe.Add(a, _consts[85]))
	if base.B2i32(int32(uint32(cO)>>3)&ba == 0) == 0 {
		ad = c
		goto e
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(cP) < 8 {
		ad = c
		goto e
	}
	ay = K
	az = bb
	goto P
Q:
	L = 0
	cR = m.G1
	if cR == 2 {
		goto aJ
	}
	O = c
	bc = L
	bd = L
	be = L
aK:
	c0 = m.G1
	if c0 == 2 {
		goto aL
	}
	aA = L
aM:
	c7 = m.G1
	if c7 == 0 {
		goto aN
	}
	P = bc
	Q = bd
	aC = be
aO:
	c9 = m.G1
	bf = 0
	if base.B2i32(c9 == bf)|base.B2i32(aA == bf) != 0 {
		goto aP
	}
	R = O
aQ:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aR
	}
	bg = base.B2i32(R == 2)
aS:
	if bg != 0 {
		goto aT
	}
	bh = 1
aU:
	if bh != 0 {
		goto aV
	}
	bk = P
aW:
	dh = m.G1
	if dh == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dr = m.G1
	if dr == 1 {
		ae = c
		af = h
		ag = ay
		ah = az
		ai = g
		aj = z
		ak = 2
		goto a
	}
	T = bn
	goto R
aJ:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	cX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = cW
	bc = cY
	bd = cZ
	be = cX
	goto aK
p:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bm
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = P
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	bn = 0
	goto o
aL:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aA = c6
	goto aM
aN:
	c8 = m.G0
	aB = c8 - 16
	m.G0 = aB
	P = 2
	Q = aB + 15
	aC = aB
	goto aO
aP:
	m.StepsLeft = b - 1
	da = Fn10640(m, O, Q, 4972)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		bl = O
		bm = 0
		goto p
	}
	R = da
	goto aQ
aR:
	bg = Q
	goto aS
aT:
	bh = dc
	goto aU
aV:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(aA == 1) != 0 {
		goto aY
	}
	bj = P
aZ:
	bk = bj
	goto aW
aY:
	m.StepsLeft = b - 1
	df = Fn9594(m, R)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dg = m.G1
	if dg == bi {
		bl = R
		bm = bi
		goto p
	}
	bj = df
	goto aZ
aX:
	m.G0 = aC + 16
	bn = bk
	goto o
S:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	goto T
U:
	U = 0
	du = m.G1
	if du == 2 {
		goto a0
	}
	l = 3
	A = 25347106
	V = e
	bo = U
	bp = U
	aD = U
a1:
	dF = m.G1
	if dF == 2 {
		goto a2
	}
	B = U
a3:
	dM = m.G1
	if dM == 0 {
		goto a4
	}
	aE = bo
	r = bp
a5:
	dQ = m.G1
	if dQ == 0 {
		goto a6
	}
	W = aE
a7:
	dS = m.G1
	br = 0
	if base.B2i32(dS == br)|base.B2i32(B == br) != 0 {
		goto a8
	}
	C = W
a9:
	dV = m.G1
	if dV == 0 {
		goto ba
	}
	D = aD
bb:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(B == 1) != 0 {
		goto bc
	}
	X = A
bd:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(B == 2) != 0 {
		goto be
	}
	aF = l
bf:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(B == 3) != 0 {
		goto bg
	}
f:
	d5 = m.G1
	if d5 == 0 {
		goto bh
	}
q:
	ef = m.G1
	if ef == 1 {
		ae = T
		af = h
		ag = ay
		ah = az
		ai = g
		aj = z
		ak = 3
		goto a
	}
	goto V
a0:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 24
	dy = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	dA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = dz
	A = dE
	V = dA
	bo = dB
	bp = dC
	aD = dD
	goto a1
d:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ac
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ab
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	goto q
a2:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	B = dL
	goto a3
a4:
	dN = m.G0
	bq = dN - 16
	m.G0 = bq
	m.StepsLeft = b - 1
	dO = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aE = base.B2i32(dP == 2)
	r = bq
	goto a5
a6:
	if aE != 0 {
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, _consts[85]))
	if int32(uint32(dR)>>(uint(l)%32))&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = V
	W = r + 12
	goto a7
a8:
	m.StepsLeft = b - 1
	dT = Fn11179(m, W)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		Y = l
		Z = A
		aa = W
		ab = aD
		ac = 0
		goto d
	}
	C = dT
	goto a9
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = dW
	goto bb
bc:
	m.StepsLeft = b - 1
	dY = Fn5107(m, 0, C, D, A, V)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dZ = m.G1
	if dZ == bs {
		Y = l
		Z = A
		aa = C
		ab = D
		ac = bs
		goto d
	}
	X = dY
	goto bd
be:
	m.StepsLeft = b - 1
	d1 = Fn5113(m, l)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		Y = l
		Z = X
		aa = C
		ab = D
		ac = 2
		goto d
	}
	aF = d1
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5112(m, X, aF)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		Y = aF
		Z = X
		aa = C
		ab = D
		ac = 3
		goto d
	}
	goto f
bh:
	m.G0 = r + 16
	goto q
W:
	eh = *(*int32)(unsafe.Add(a, _consts[84]))
	ei = base.I32_div_s(h-eh, int32(20))
	bw = ei
	bx = 2146959360
	goto Z
X:
	if g&268435456 != 0 {
		goto bi
	}
	bt = 67108864
bj:
	bu = bt
	bv = 1677197312
	goto Y
bi:
	bt = 335544321
	goto bj
aa:
	m.G0 = e + 16
	m.StepsLeft = b
	return bx&g | bw
}
func Fn9390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cl, cm, cn, co, cp, d, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, h, e, aw, f, ax, bn, bo, bp, bq, ay, cA, cB, cC, cD, cE int32
	var cF, cG, s, cH, cI, az, br, aA, bs, bt, bu, bv, bw, cJ, R, aB int32
	var S, t, T, u, cK, aC, U, bx, by, bz, bA, n, bB, v, i, j int32
	var w, cL, cM, V, cN, bC, aD, cO, bD, aE, aF, cP, x, bE, cQ, bF int32
	var bG, cR, k, cS, aG, aH, aI, W, cT, bH, cU, cV, cW, bI, o, X int32
	var Y, y, cX, aJ, aK, aL, aM, Z, bJ, aN, aO, aP, aQ, aR, cY, aa int32
	var z, aS, aT, A, B, cZ, aU, aV, ab, bK, bL, bM, bN, ac, C, bO int32
	var bP, D, ad, c0, bQ, E, ae, c1, aW, aX, c2, bR, c3, c4, c5, bS int32
	var af, p, c6, bT, ag, bU, bV, bW, bX, F, G, H, I, J, K, L int32
	var N, c7, aY, aZ, a0, ah, a1, a2, a3, a4, c8, a5, c9, da, db, dc int32
	var dd, a6, de, df, dg, c, bY, bZ, dh, di, dj, dk, dl, dm, dn, b0 int32
	var do, dp, b1, a7, q, dq, dr, a8, ds, a9, b2, dt, du, ba, b3, b4 int32
	var dv, dw, bb, b5, dx, dy, b6, ai, b7, bc, dz, b8, dA, dB, bd, dC int32
	var O, dD, b9, be, dE, dF, dG, dH, dI, dJ, dK, bf, dL, dM, dN, ca int32
	var dO, P, dP, aj, dQ, bg, Q, dR, bh, cb, dS, dT, bi, cc, dU, dV int32
	var bj, cd, dW, dX, ce, ak, bk, bl, cf, dY, dZ, r, d0, d1, d2, d3 int32
	var d4, d5, cg, d6, d7, bm, al, d8, d9, ea, eb, ec, ed, ee, ch, ef int32
	var eg, ci, eh, cj, ei, ej, ek, el, em, en, eo, ep, ck, eq, er, es int32
	var et, eu, am, an, ao, ap, aq, ar, as, at, au, av, ev, ew, ex, ey int32
	var ez, eA, g, eB, eC, eD int32
	l = 0
	cl = m.G1
	if cl == 2 {
		goto k
	}
	h = l0
	e = l1
	aw = l2
	f = l3
	ax = l4
	bn = l
	bo = l
	bp = l
	bq = l
	ay = l
l:
	cA = m.G1
	if cA == 2 {
		goto m
	}
	s = l
n:
	cH = m.G1
	if cH == 0 {
		goto o
	}
	R = aw
	aB = ax
	S = bn
	t = bo
	T = bp
	u = bq
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	by = aB
	bz = T
	bA = ay
r:
	n = R
	bB = by
	v = S
	i = t
	j = bz
	w = bA
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto t
	}
	V = bB
u:
	cN = m.G1
	if cN == 0 {
		goto v
	}
	aH = n
	aI = V
	W = v
w:
	cT = m.G1
	bH = 0
	if base.B2i32(cT == bH)|base.B2i32(s == bH) != 0 {
		goto x
	}
y:
	cV = m.G1
	if cV == 0 {
		goto z
	}
	bI = j
A:
	o = aH
	X = aI
	Y = W
	y = bI
d:
	cX = m.G1
	if cX == 0 {
		goto B
	}
	aN = X
	aO = Y
	aP = i
	aQ = y
	aR = w
C:
	cY = m.G1
	if cY == 0 {
		F = e
		G = o
		H = f
		I = aN
		J = aO
		K = aP
		L = aQ
		N = aR
		goto b
	}
	aa = o
	z = aN
	aS = aO
	aT = aP
	A = aQ
	B = aR
D:
	cZ = m.G1
	if cZ == 0 {
		goto E
	}
	bL = aa
	bM = z
	bN = aS
	ac = aT
F:
	C = e
	bO = bL
	bP = f
	D = bM
	ad = bN
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	E = bO
	ae = bP
I:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	aX = ae
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	bS = D
O:
	af = aX
	p = bS
f:
	c6 = m.G1
	if c6 == 0 {
		goto P
	}
	bV = C
	bW = E
	bX = ad
Q:
	F = bV
	G = bW
	H = af
	I = p
	J = bX
	K = ac
	L = A
	N = B
b:
	c7 = m.G1
	if c7 == 0 {
		goto R
	}
	aY = F
	aZ = G
	a0 = H
	ah = I
	a1 = J
	a2 = K
	a3 = L
	a4 = N
S:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(s == 2) != 0 {
		goto T
	}
	P = h
U:
	dP = m.G1
	if dP == 0 {
		goto V
	}
W:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(s == 3) != 0 {
		goto X
	}
Y:
	eu = m.G1
	if eu == 0 {
		goto Z
	}
	m.StepsLeft = b
	return
k:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 40
	cp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = cq
	e = cz
	aw = cr
	f = cs
	ax = ct
	bn = cu
	bo = cv
	bp = cw
	bq = cx
	ay = cy
	goto l
c:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = av
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = au
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 40
	m.StepsLeft = b
	return
m:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	s = cG
	goto n
o:
	cI = m.G0
	az = 16
	br = cI - az
	m.G0 = br
	aA = *(*int32)(unsafe.Add(a, _consts[84]))
	bs = 524287
	bt = 20
	bu = aA + ax&bs*bt
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+az))))
	bw = aA + aw&bs*bt
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bw+az))))
	R = bw
	aB = bv
	S = aA
	t = bu
	T = base.B2i32(bv == cJ)
	u = br
	goto p
q:
	if T != 0 {
		aa = R
		z = aB
		aS = S
		aT = t
		A = T
		B = ay
		goto D
	}
	aC = t + 12
	U = *(*int32)(unsafe.Add(a, uint32(aC)))
	bx = base.B2i32(U == 524287)
	if U == 524287 {
		F = e
		G = R
		H = f
		I = bx
		J = S
		K = t
		L = U
		N = aC
		goto b
	}
	by = bx
	bz = U
	bA = aC
	goto r
t:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(i+18))))
	V = base.B2i32(cM != 1)
	goto u
v:
	if V != 0 {
		o = n
		X = V
		Y = v
		y = j
		goto d
	}
	bC = 4
	aD = *(*int32)(unsafe.Add(a, uint32(i+bC)))
	cO = *(*int32)(unsafe.Add(a, uint32(n+bC)))
	if aD != cO {
		goto aa
	}
	x = n
ab:
	bE = 16
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+bE))))
	bF = 2
	bG = 4
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i+bE))))
	k = *(*int32)(unsafe.Add(a, uint32(cR<<(uint(bF)%32)+f-bG)))
	*(*int32)(unsafe.Add(a, uint32(cQ<<(uint(bF)%32)+e-bG))) = k
	cS = base.B2i32(k == 0)
	if k == 0 {
		o = x
		X = cS
		Y = k
		y = j
		goto d
	}
	aG = k & 3
	if aG != 0 {
		o = x
		X = aG
		Y = k
		y = j
		goto d
	}
	aH = x
	aI = aG
	W = k
	goto w
aa:
	bD = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	if aE == 524287 {
		aY = e
		aZ = aE
		a0 = f
		ah = aD
		a1 = v
		a2 = i
		a3 = j
		a4 = w
		goto S
	}
	aF = v + aE&524287*20
	cP = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if cP != aD {
		bD = aF
		goto ac
	}
	x = aF
	goto ab
x:
	m.StepsLeft = b - 1
	Fn5669(m, h, W)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		am = h
		an = e
		ao = aH
		ap = f
		aq = aI
		ar = W
		as = i
		at = j
		au = w
		av = 0
		goto c
	}
	goto y
z:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = cW
	goto A
B:
	aJ = *(*int32)(unsafe.Add(a, _consts[84]))
	aK = 524287
	aL = aJ + y&aK*20
	aM = aL + 12
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	bJ = base.B2i32(Z != aK)
	if Z != aK {
		n = o
		bB = bJ
		v = aJ
		i = aL
		j = Z
		w = aM
		goto s
	}
	aN = bJ
	aO = aJ
	aP = aL
	aQ = Z
	aR = aM
	goto C
E:
	if z == 0 {
		F = e
		G = aa
		H = f
		I = z
		J = aS
		K = aT
		L = A
		N = B
		goto b
	}
	aU = z << 2
	if aU != 0 {
		goto ad
	}
ae:
	aV = aa + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	bK = base.B2i32(ab == 0)
	if ab == 0 {
		F = e
		G = bK
		H = f
		I = ab
		J = aU
		K = aV
		L = A
		N = B
		goto b
	}
	bL = bK
	bM = ab
	bN = 0
	ac = aV
	goto F
ad:
	base.MemoryCopy(m, e, f, aU)
	goto ae
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	E = bQ
	ae = base.B2i32(bQ == 0)
	goto I
J:
	if ae != 0 {
		af = ae
		p = D
		goto f
	}
	aW = E & 3
	if aW != 0 {
		af = aW
		p = D
		goto f
	}
	aX = aW
	goto K
L:
	m.StepsLeft = b - 1
	Fn5669(m, h, E)
	a = m.M
	b = m.StepsLeft
	bR = 1
	c3 = m.G1
	if c3 == bR {
		am = h
		an = C
		ao = E
		ap = aX
		aq = D
		ar = ad
		as = ac
		at = A
		au = B
		av = bR
		goto c
	}
	goto M
N:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bS = c5
	goto O
P:
	bT = C + 4
	ag = ad + 1
	bU = base.B2i32(uint32(ag) < uint32(p&255))
	if uint32(ag) < uint32(p&255) {
		C = bT
		bO = bU
		bP = af
		D = p
		ad = ag
		goto G
	}
	bV = bT
	bW = bU
	bX = ag
	goto Q
R:
	m.G0 = u + 16
	m.StepsLeft = b
	return
T:
	a5 = 0
	c9 = m.G1
	if c9 == 2 {
		goto af
	}
	c = ah
	bY = a5
	bZ = a5
ag:
	dh = m.G1
	if dh == 2 {
		goto ah
	}
	b0 = a5
ai:
	do = m.G1
	if do == 0 {
		goto aj
	}
	a7 = bY
	q = bZ
ak:
	dq = m.G1
	if dq == 0 {
		goto al
	}
	a8 = a7
am:
	ds = m.G1
	if ds == 0 {
		goto an
	}
	bc = a8
ao:
	dz = m.G1
	b8 = 0
	if base.B2i32(dz == b8)|base.B2i32(b0 == b8) != 0 {
		goto ap
	}
	bd = c
aq:
	dC = m.G1
	if dC == 0 {
		be = bd
		goto g
	}
	O = bd
e:
	dD = m.G1
	if dD != 0 {
		goto ar
	}
	b9 = O<<4 | 15
as:
	be = b9
g:
	dE = m.G1
	if dE == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dO = m.G1
	if dO == 1 {
		am = h
		an = aY
		ao = aZ
		ap = a0
		aq = ah
		ar = a1
		as = a2
		at = a3
		au = a4
		av = 2
		goto c
	}
	P = ca
	goto U
af:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a6)))
	df = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	c = de
	bY = dg
	bZ = df
	goto ag
au:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = c
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = q
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	ca = 0
	goto h
ah:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	b0 = dn
	goto ai
aj:
	dp = m.G0
	b1 = dp - 16
	m.G0 = b1
	a7 = base.B2i32(uint32(c) < 175)
	q = b1
	goto ak
al:
	if a7 != 0 {
		be = c
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, _consts[86]))
	a8 = base.B2i32(uint32(dr) <= uint32(c))
	goto am
an:
	if a8 != 0 {
		O = c
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a9
	b2 = a9 + 20
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a9+16))))
	if dt&1 == 0 {
		goto av
	}
	ba = b2
aw:
	b3 = 0
	b4 = int32(uint32(c) >> 9)
	dv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(dv) <= uint32(b4) {
		ai = b3
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(dw+b4<<2)))
	if bb == 0 {
		ai = b3
		goto i
	}
	b5 = bb + 20
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if dx&1 != 0 {
		goto ax
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = dy
ay:
	ai = b6 + c&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	if ai == 0 {
		O = c
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b7 == 0 {
		O = c
		goto e
	}
	bc = b7
	goto ao
av:
	du = *(*int32)(unsafe.Add(a, uint32(b2)))
	ba = du
	goto aw
ax:
	b6 = b5
	goto ay
ap:
	m.StepsLeft = b - 1
	dA = Fn10017(m, bc)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto au
	}
	bd = dA
	goto aq
ar:
	b9 = O
	goto as
at:
	m.G0 = q + 16
	ca = be
	goto h
V:
	aj = 0
	dQ = m.G0
	bg = dQ - 16
	if 174 < uint32(P) {
		goto az
	}
	Q = P
aA:
	if Q == 0 {
		r = aj
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(dR) <= uint32(Q) {
		r = aj
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = bh
	cb = bh + 20
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bh+16))))
	if dS&1 == 0 {
		goto aB
	}
	bi = cb
aC:
	cc = int32(uint32(Q) >> 9)
	dU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(dU) <= uint32(cc) {
		ak = aj
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(dV+cc<<2)))
	if bj == 0 {
		ak = aj
		goto j
	}
	cd = bj + 20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bj+16))))
	if dW&1 == 0 {
		goto aD
	}
	ce = cd
aE:
	ak = ce + Q&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bg + 12
	bk = 0
	if ak == bk {
		r = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if bl == 0 {
		r = bk
		goto a
	}
	cf = bl + 16
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if dY&32 == 0 {
		r = cf
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	r = dZ
a:
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	goto W
az:
	Q = int32(uint32(P) >> 4)
	goto aA
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(cb)))
	bi = dT
	goto aC
aD:
	dX = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = dX
	goto aE
X:
	d1 = m.G1
	if d1 == 2 {
		goto aF
	}
	bm = 25204089
	al = u
aG:
	d8 = m.G1
	if d8 == 2 {
		goto aH
	}
	ch = 0
aI:
	ef = m.G1
	if ef == 0 {
		goto aJ
	}
aK:
	eh = m.G1
	cj = 0
	if base.B2i32(eh == cj)|base.B2i32(ch == cj) != 0 {
		goto aL
	}
aM:
	ej = m.G1
	if ej == 0 {
		goto aN
	}
aO:
	et = m.G1
	if et == 1 {
		am = P
		an = aY
		ao = aZ
		ap = a0
		aq = ah
		ar = a1
		as = a2
		at = a3
		au = a4
		av = 3
		goto c
	}
	goto Y
aF:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	bm = d6
	al = d7
	goto aG
aP:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bm
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = al
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto aO
aH:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ch = ee
	goto aI
aJ:
	eg = m.G0
	ci = eg - 16
	m.G0 = ci
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = al
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5127(m, bm, al)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aP
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9468(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bo, bp, bq, br, bs, n, bt, bu, bv, bw, bx, b, ah, ai, aj int32
	var ak, by, bz, bA, bB, bC, bD, bE, y, bF, bG, al, am, an, bH, k int32
	var g, z, d, bI, bJ, ao, ap, l, aq, ar, bK, as, bL, A, bM, Q int32
	var at, au, av, R, aw, bN, ax, o, p, S, q, bO, T, bP, ay, az int32
	var bQ, bR, aA, aB, aC, bS, r, e, bT, bU, bV, bW, B, aD, C, aE int32
	var bX, aF, aG, aH, D, bY, aI, aJ, E, aK, bZ, F, G, j, b0, b1 int32
	var aL, H, h, b2, aM, b3, b4, I, b5, aN, s, U, V, b6, b7, aO int32
	var b8, W, b9, J, K, ca, L, aP, aQ, aR, cb, aS, cc, aT, aU, aV int32
	var t, u, X, v, cd, Y, ce, aW, aX, cf, cg, aY, aZ, a0, ch, w int32
	var f, ci, cj, ck, cl, N, a1, O, a2, cm, a3, a4, a5, Z, cn, P int32
	var co, a6, cp, cq, cr, a7, a8, a9, ba, bb, bc, cs, ct, aa, cu, bd int32
	var be, bf, bg, bh, bi, bj, cv, bk, bl, bm, bn, cw, cx, ab, cy, cz int32
	var cA, ac, ad, ae, af, ag, cB, cC, cD, cE, cF, cG, x, cH, cI, cJ int32
	var cK, cL int64
	i = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	b = l0
	ah = i
	ai = i
	aj = i
	ak = i
i:
	by = m.G1
	if by == 2 {
		goto j
	}
	y = i
k:
	bF = m.G1
	if bF == 0 {
		goto l
	}
	k = ah
	g = ai
	z = aj
	d = ak
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	l = z
	aq = i
	ar = i
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	F = k
	G = g
	j = l
q:
	b0 = m.G1
	if b0 == 0 {
		goto r
	}
	H = F
	h = G
s:
	b2 = m.G1
	aM = 0
	if base.B2i32(b2 == aM)|base.B2i32(y == aM) != 0 {
		goto t
	}
	I = H
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	U = I
	V = h
w:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(y == 1) != 0 {
		goto x
	}
	W = U
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
A:
	J = W
	K = V
c:
	ca = m.G1
	if ca == 0 {
		goto B
	}
	a7 = J
	a8 = K
	a9 = j
C:
	ba = a7
	bb = a8
	bc = a9
D:
	cs = m.G1
	if cs == 0 {
		goto E
	}
	be = b
	bf = ba
F:
	bg = be
	bh = bf
	bi = bb
	bj = bc
G:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	bk = bg
	bl = bh
	bm = bi
	bn = bj
I:
	cw = m.G1
	if cw == 0 {
		goto J
	}
	ab = bk
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(y == 2) != 0 {
		goto L
	}
M:
	cA = m.G1
	if cA == 0 {
		goto N
	}
	m.StepsLeft = c
	return
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b = bt
	ah = bu
	ai = bx
	aj = bv
	ak = bw
	goto i
d:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ag
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ae
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	m.StepsLeft = c
	return
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	y = bE
	goto k
l:
	bG = m.G0
	al = bG - 32
	m.G0 = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	an = int32(1) << (uint(am) % 32)
	bH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	k = an
	g = am
	z = base.B2i32(an == bH)
	d = al
	goto m
n:
	if z == 0 {
		goto O
	}
P:
	ao = b + 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	l = ap
	aq = ao
	ar = base.B2i32(uint32(ap) < 4)
	goto o
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bJ != -1 {
		bg = b
		bh = k
		bi = g
		bj = z
		goto G
	}
	goto P
p:
	if ar == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	if uint32(g) < 5 {
		Q = k
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[60])))
	A = bL << 2
	if A == 0 {
		Q = A
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+20)))
	base.MemoryFill(m, int32(int64(bM)+int64(int32(12)<<(uint(g)%32))), int32(0), A)
	Q = A
g:
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(at) < uint32(au) {
		goto S
	}
T:
	ba = Q
	bb = g
	bc = l
	goto D
U:
	D = as - 1
	if 134217728 <= uint32(D) {
		bk = b
		bl = D
		bm = g
		bn = l
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bY
	aI = 32 - base.I32_clz(D)
	aJ = 2
	if uint32(aJ) < uint32(aI) {
		goto V
	}
	E = aJ
W:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(E)
	aK = E << 3
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+uint32(_consts[88]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(bZ)
	F = base.B2i32(uint32(D) < 16)
	G = aK
	j = int32(12) << (uint(E) % 32)
	goto q
Q:
	as = l << 1
	if base.B2i32(uint32(as) <= uint32(k))&base.B2i32(uint32(k) < uint32(l<<2)) == 0 {
		goto U
	}
	goto R
S:
	av = b + 20
	R = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = b + 2
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = int32(int64(R) + int64(int32(12)<<(uint(ax)%32)))
	p = 0
	S = at
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = R + S*12
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if bO != -1 {
		goto Y
	}
	aG = p
Z:
	aH = S + 1
	if aH != au {
		p = aG
		S = aH
		goto X
	}
	goto T
Y:
	T = R + p*12
	if q != T {
		goto aa
	}
ab:
	if base.B2i32(uint32(ax) < 5)|base.B2i32(o == 0) != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	az = -1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = aA
	aC = aA
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 5 <= uint32(ay) {
		goto ad
	}
	r = 0
ae:
	e = aB & int32(int64(az<<(uint(bQ)%32))^int64(az))
	switch bR {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r+e<<2)))
	B = bW
e:
	if 2 <= uint32(B) {
		goto ai
	}
	C = p + 2
	switch bN {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = C
a:
	aE = b + 12
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bX + aF
	aG = p + aF
	goto Z
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bP
	cK = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(T))) = cK
	goto ab
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	r = int32(int64(bS) + int64(int32(12)<<(uint(ay)%32)))
	goto ae
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(r+e<<2)))
	B = bV
	goto e
ag:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(r+e<<1))))
	B = bU
	goto e
af:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	B = bT
	goto e
ai:
	aD = int32(uint32(aC) >> 11)
	aB = aD + e*5 + 1
	aC = aD
	goto ac
al:
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = C
	goto a
ak:
	*(*uint16)(unsafe.Add(a, uint32(o+e<<1))) = uint16(C)
	goto a
aj:
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(C)
	goto a
V:
	E = aI
	goto W
r:
	if F != 0 {
		U = F
		V = G
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[60])))
	aL = b1 << 2
	H = aL + j
	h = aL
	goto s
t:
	m.StepsLeft = c - 1
	b3 = Fn5838(m, H)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		ac = b
		ad = H
		ae = h
		af = j
		ag = 0
		goto d
	}
	I = b3
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	s = I + j
	if s == aN {
		J = s
		K = h
		goto c
	}
	if h == 0 {
		J = s
		K = h
		goto c
	}
	base.MemoryFill(m, s, int32(0), h)
	J = s
	K = h
	goto c
x:
	m.StepsLeft = c - 1
	b7 = Fn5838(m, j)
	a = m.M
	c = m.StepsLeft
	aO = 1
	b8 = m.G1
	if b8 == aO {
		ac = b
		ad = U
		ae = V
		af = j
		ag = aO
		goto d
	}
	W = b7
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto A
B:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(L)
	aP = d + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(aQ) < uint32(aR) {
		goto am
	}
an:
	Z = b + 20
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 5 <= uint32(P) {
		goto ao
	}
	a6 = L
ap:
	m.StepsLeft = c - 1
	Fn5863(m, cn, int32(int64(a6)+int64(int32(12)<<(uint(P)%32))))
	a = m.M
	c = m.StepsLeft
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cp)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+9)))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	a7 = L
	a8 = Z
	a9 = P
	goto C
am:
	cb = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aS = d + 10
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aU = d + 28
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	t = int32(int64(aV) + int64(int32(12)<<(uint(aT)%32)))
	u = L
	X = aQ
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = cb + X*12
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	if cd != -1 {
		goto ar
	}
	a4 = u
as:
	a5 = X + 1
	if a5 != aR {
		u = a4
		X = a5
		goto aq
	}
	goto an
ar:
	Y = aV + u*12
	if v != Y {
		goto at
	}
au:
	if base.B2i32(uint32(aT) < 5)|base.B2i32(t == 0) != 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aX = -1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	aZ = aY
	a0 = aY
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 5 <= uint32(aW) {
		goto aw
	}
	w = 0
ax:
	f = aZ & int32(int64(aX<<(uint(cf)%32))^int64(aX))
	switch cg {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w+f<<2)))
	N = cl
f:
	if 2 <= uint32(N) {
		goto aB
	}
	O = u + 2
	switch cc {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = O
b:
	a2 = d + 20
	cm = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cm + a3
	a4 = u + a3
	goto as
at:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ce
	cL = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = cL
	goto au
aw:
	ch = *(*int32)(unsafe.Add(a, uint32(aU)))
	w = int32(int64(ch) + int64(int32(12)<<(uint(aW)%32)))
	goto ax
aA:
	ck = *(*int32)(unsafe.Add(a, uint32(w+f<<2)))
	N = ck
	goto f
az:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
	N = cj
	goto f
ay:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	N = ci
	goto f
aB:
	a1 = int32(uint32(a0) >> 11)
	aZ = a1 + f*5 + 1
	a0 = a1
	goto av
aE:
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = O
	goto b
aD:
	*(*uint16)(unsafe.Add(a, uint32(t+f<<1))) = uint16(O)
	goto b
aC:
	*(*uint8)(unsafe.Add(a, uint32(f+t))) = uint8(O)
	goto b
ao:
	co = *(*int32)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[60])))
	a6 = co << 2
	goto ap
E:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ct
	aa = b + 3
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bd = cu + 1
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bd)
	be = aa
	bf = bd
	goto F
H:
	m.G0 = d + 32
	m.StepsLeft = c
	return
J:
	cx = *(*int32)(unsafe.Add(a, _consts[57]))
	ab = cx
	goto K
L:
	m.StepsLeft = c - 1
	Fn5099(m, ab, 25253016, 0)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ac = ab
		ad = bl
		ae = bm
		af = bn
		ag = 2
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, br, bs, bt, bu, bv, c, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, l, x, aL, V, W, X, Y, Z, aa int32
	var ab, ac, ad, aM, ae, af, ag, bM, bN, bO, bP, bQ, bR, bS, H, bT int32
	var aN, bU, bV, I, ah, bW, aO, bX, bY, A, bZ, b0, aP, aQ, y, B int32
	var C, D, w, o, p, q, r, s, t, u, v, b1, b2, J, b3, ai int32
	var aR, b4, aS, aT, aU, aV, aW, aX, aY, f, g, h, n, i, j, aZ int32
	var a0, k, b5, b6, aj, K, b7, L, ak, a1, a2, b8, b9, N, O, ca int32
	var cb, a3, cc, E, cd, a4, ce, a5, cf, a6, a7, a8, a9, ba, F, bb int32
	var cg, bc, P, bd, Q, be, bf, bg, bh, bi, ch, R, S, G, T, ci int32
	var bj, bk, bl, al, U, cj, am, bm, bn, an, ao, ap, aq, ar, as, at int32
	var au, ck, z, cl, cm, cn, bo, co, bp, av, cp, bq, aw, cq, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, cr, cs, ct, cu int32
	var cv, cw, d, cx, cy, cz int32
	e = 0
	br = m.G1
	if br == 2 {
		goto f
	}
	l = l0
	x = l1
	aL = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	aM = e
	ae = e
	af = e
	ag = e
g:
	bM = m.G1
	if bM == 2 {
		goto h
	}
	H = e
i:
	bT = m.G1
	if bT == 0 {
		goto j
	}
	I = aL
	ah = aM
k:
	bW = m.G1
	aO = 0
	if base.B2i32(bW == aO)|base.B2i32(H == aO) != 0 {
		goto l
	}
	A = I
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	aQ = V
	y = X
	B = Z
	C = aa
	D = ab
o:
	w = A
	o = aQ
	p = W
	q = Y
	r = ac
	s = ad
	t = ae
	u = af
	v = ag
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	J = w
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	aW = J
	aX = o
	aY = q
	f = r
	g = s
	h = t
	n = u
	i = v
s:
	j = aW
	aZ = aX
	a0 = p
	k = aY
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	aj = aZ
	K = a0
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	N = aj
	O = K
x:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(H == 1) != 0 {
		goto y
	}
	E = N
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	a9 = E
	ba = O
B:
	F = a9
	bb = ba
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	bf = j
	bg = F
	bh = bb
	bi = k
E:
	ch = m.G1
	if ch == 0 {
		goto F
	}
	R = bf
	S = bg
	G = bh
	T = bi
c:
	ci = m.G1
	if G != 0 {
		goto G
	}
	bj = 1
H:
	if bj == 0 {
		w = R
		o = S
		p = G
		q = T
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	bk = R
	bl = S
	al = G
	U = T
I:
	cj = m.G1
	if cj == 0 {
		goto J
	}
	bn = bk
	an = bl
	ao = al
	ap = U
	aq = f
	ar = g
	as = h
	at = n
	au = i
K:
	ck = m.G1
	if ck != 0 {
		goto L
	}
	z = 0
M:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(H == 2) != 0 {
		goto N
	}
	bo = an
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	av = z
d:
	cp = m.G1
	if cp != 0 {
		goto Q
	}
	bq = 1
R:
	aw = bq
e:
	cq = m.G1
	if cq == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + -64
	bv = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = bw
	x = bL
	aL = bx
	V = by
	W = bz
	X = bA
	Y = bB
	Z = bC
	aa = bD
	ab = bE
	ac = bF
	ad = bG
	aM = bH
	ae = bI
	af = bJ
	ag = bK
	goto g
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aK
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aJ
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - -64
	m.StepsLeft = b
	return 0
h:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	H = bS
	goto i
j:
	aN = l + 8
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	I = bV
	ah = aN
	goto k
l:
	m.StepsLeft = b - 1
	bX = m.T0[I].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ax = I
		ay = V
		az = W
		aA = X
		aB = Y
		aC = Z
		aD = aa
		aE = ab
		aF = ac
		aG = ad
		aH = ae
		aI = af
		aJ = ag
		aK = 0
		goto b
	}
	A = bX
	goto m
n:
	b0 = base.B2i32(A == -1)
	if A == -1 {
		goto T
	}
	aP = A
U:
	aQ = b0
	y = l + 20
	B = aP
	C = l + 16
	D = l + 12
	goto o
T:
	aP = 0
	goto U
p:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = base.B2i32(4 < uint32(b2))
	goto q
r:
	if J != 0 {
		bn = J
		an = o
		ao = p
		ap = q
		aq = r
		ar = s
		as = t
		at = u
		au = v
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(uint32(aR) <= uint32(ai)) {
		b4 = *(*int32)(unsafe.Add(a, uint32(D)))
		aS = 3
		aT = l + aS
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
		aV = *(*int32)(unsafe.Add(a, uint32(y)))
		aW = aV + ai<<(uint(aS)%32)
		aX = aU
		aY = ai
		f = aR
		g = aV
		h = b4
		n = aT
		i = aU
		goto s
	}
	m.StepsLeft = b
	return 0
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = 0
	K = base.B2i32(B != b6)
	goto v
w:
	if K != 0 {
		F = aj
		bb = K
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ak = base.B2i32(L != x)
	if ak != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
		b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
		N = L
		O = b9
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = base.B2i32(g != a1)
	if g != a1 {
		w = a2
		o = L
		p = ak
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	bk = a2
	bl = L
	al = ak
	U = k
	goto I
y:
	m.StepsLeft = b - 1
	cb = m.T0[O].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cc = m.G1
	if cc == a3 {
		ax = j
		ay = N
		az = O
		aA = y
		aB = k
		aC = B
		aD = C
		aE = D
		aF = f
		aG = g
		aH = h
		aI = n
		aJ = i
		aK = a3
		goto b
	}
	E = cb
	goto z
A:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ce = base.B2i32(i != a4)
	if i != a4 {
		w = j
		o = E
		p = ce
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	cf = base.B2i32(f != a5)
	if f != a5 {
		w = j
		o = E
		p = cf
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a6 = base.B2i32(E == 0)
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	a8 = base.B2i32(h != a7)
	if h != a7 {
		w = j
		o = a6
		p = a8
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a9 = a6
	ba = a8
	goto B
D:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	P = base.B2i32(g != bc)
	if g != bc {
		R = j
		S = F
		G = P
		T = k
		goto c
	}
	if F != 0 {
		R = j
		S = F
		G = P
		T = k
		goto c
	}
	bd = j + 8
	Q = k + 1
	be = base.B2i32(f != Q)
	if f != Q {
		j = bd
		aZ = be
		a0 = P
		k = Q
		goto t
	}
	bf = bd
	bg = be
	bh = P
	bi = Q
	goto E
F:
	m.StepsLeft = b
	return 0
G:
	bj = ci
	goto H
J:
	am = 0
	bm = U + 2
	switch bm {
	case 0:
		w = am
		o = bm
		p = al
		q = U
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	case 1:
		aw = am
		goto e
	default:
		av = am
		goto d
	}
L:
	z = bn
	goto M
N:
	m.StepsLeft = b - 1
	cm = Fn9512(m, l, B, x)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ax = z
		ay = an
		az = ao
		aA = y
		aB = ap
		aC = B
		aD = C
		aE = D
		aF = aq
		aG = ar
		aH = as
		aI = at
		aJ = au
		aK = 2
		goto b
	}
	bo = cm
	goto O
P:
	bp = bo + 2
	switch bp {
	case 0:
		w = z
		o = bp
		p = ao
		q = ap
		r = aq
		s = ar
		t = as
		u = at
		v = au
		goto a
	case 1:
		aw = z
		goto e
	default:
		av = z
		goto d
	}
Q:
	bq = av
	goto R
S:
	m.StepsLeft = b
	return aw
}
func Fn9512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, a4, a5, a6, a7, a8, b, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, f, l, w, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, bs, bt, bu int32
	var bv, bw, bx, by, ay, bz, az, aA, aB, aC, aD, aE, aF, aG, x, y int32
	var aH, F, G, H, I, J, aI, aJ, h, g, n, K, L, o, p, bA int32
	var bB, z, bC, bD, bE, bF, bG, q, N, r, bH, bI, aK, bJ, O, P int32
	var i, bK, aL, aM, bL, aN, bM, bN, bO, A, Q, B, j, k, bP, aO int32
	var bQ, bR, s, bS, aP, bT, bU, aQ, t, u, v, C, bV, bW, aR, aS int32
	var R, bX, S, T, U, V, W, bY, aT, X, aU, aV, aW, aX, aY, bZ int32
	var aZ, D, Y, Z, aa, ab, ac, b0, ad, ae, af, E, ag, ah, b1, a0 int32
	var a1, a2, a3, b2, b3, b4, b5, b6, b7, c, b8, b9, ca int32
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	f = l0
	l = l1
	w = l2
	ai = d
	aj = d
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
f:
	bs = m.G1
	if bs == 2 {
		goto g
	}
	ay = d
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	aE = al
	aF = am
	aG = ao
	x = ap
	y = aq
	aH = ar
	F = as
	G = at
	H = au
	I = av
j:
	J = ai
	aI = aj
	aJ = ak
	h = aE
	g = aF
	n = an
	K = aG
	L = aH
	o = aw
	p = ax
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bA = m.G1
	if bA == 0 {
		goto l
	}
	N = aI
	r = aJ
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	O = J
	P = N
	i = K
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	A = O
	Q = P
	B = n
	j = o
	k = p
q:
	bP = m.G1
	aO = 0
	if base.B2i32(bP == aO)|base.B2i32(ay == aO) != 0 {
		goto r
	}
	s = B
s:
	bS = m.G1
	if bS != 0 {
		goto t
	}
	aP = -2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if k != bT {
		D = aP
		Y = g
		Z = s
		aa = i
		ab = j
		ac = k
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if j != bU {
		D = aP
		Y = g
		Z = s
		aa = i
		ab = j
		ac = k
		goto b
	}
	aQ = base.B2i32(s == 0)
u:
	t = s
	u = j
	v = k
	C = aQ
c:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	S = C
	T = t
	U = i
	V = u
	W = v
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	aT = S
	X = g
	aU = T
	aV = U
	aW = V
	aX = W
y:
	if X != 0 {
		goto z
	}
	aY = r
A:
	bZ = m.G1
	if bZ != 0 {
		goto B
	}
	aZ = aY
C:
	D = aZ
	Y = X
	Z = aU
	aa = aV
	ab = aW
	ac = aX
b:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	ad = D
	ae = Y
	af = Z
	E = aa
	ag = ab
	ah = ac
d:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 76
	a8 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = a9
	l = br
	w = ba
	ai = bb
	aj = bc
	ak = bd
	al = be
	am = bf
	an = bh
	ao = bg
	ap = bi
	aq = bj
	ar = bk
	as = bl
	at = bm
	au = bn
	av = bo
	aw = bp
	ax = bq
	goto f
F:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 76
	m.StepsLeft = e
	return 0
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ay = by
	goto h
i:
	az = f + 20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = -1
	aC = f + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = int32(int64(aB<<(uint(aD)%32))^int64(aB)) & l
	aF = aA
	aG = aD
	x = f + 12
	y = f + 16
	aH = l
	F = aC
	G = f + 2
	H = az
	I = aA
	goto j
l:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(int64(g) + int64(int32(8)<<(uint(bB)%32)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch bC {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bG
a:
	N = base.B2i32(uint32(q) < 2)
	r = q
	goto m
I:
	bF = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bF
	goto a
H:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(z+h<<1))))
	q = bE
	goto a
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(z+h))))
	q = bD
	goto a
n:
	if N != 0 {
		S = J
		T = n
		U = K
		V = o
		W = p
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = I + r<<3
	bJ = *(*int32)(unsafe.Add(a, uint32(aK-16)))
	O = aK
	P = base.B2i32(bJ == l)
	i = bI
	goto o
p:
	aL = 0
	if P == aL {
		t = n
		u = o
		v = p
		C = aL
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O-12)))
	if w == aM {
		t = n
		u = o
		v = p
		C = 1
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = f + 3
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	A = aM
	Q = aN
	B = bO
	j = bL
	k = bM
	goto q
r:
	m.StepsLeft = e - 1
	bQ = m.T0[B].(func(*base.Module, int32, int32) int32)(m, w, A)
	a = m.M
	e = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto F
	}
	s = bQ
	goto s
t:
	aQ = A
	goto u
v:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if bW != i {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = base.B2i32(g != aR)
	R = (aS | C) & 1
	if R != 0 {
		aT = R
		X = aS
		aU = t
		aV = i
		aW = u
		aX = v
		goto y
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = R
	ae = aR
	af = t
	E = bX
	ag = u
	ah = v
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if r != 0 {
		ad = S
		ae = g
		af = T
		E = U
		ag = V
		ah = W
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	aY = -2
	goto A
B:
	aZ = aT
	goto C
D:
	m.StepsLeft = e
	return D
E:
	a0 = int32(uint32(L) >> 11)
	a1 = a0 + h*5 + 1
	a2 = -1
	a3 = int32(int64(a2<<(uint(E)%32)) ^ int64(a2))
	J = ad
	aI = a1
	aJ = a3
	h = a1 & a3
	g = ae
	n = af
	K = E
	L = a0
	o = ag
	p = ah
	goto k
}
func Fn9517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, a1, a2, a3, a4, a5, b, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, f, l, v, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, bo, bp, bq, br, bs int32
	var bt, bu, au, bv, av, aw, ax, ay, az, aA, aB, aC, aD, w, x, E int32
	var F, G, H, aE, aF, g, h, n, I, J, o, p, bw, bx, y, by int32
	var bz, bA, bB, bC, q, z, K, bD, bE, aG, bF, L, N, i, bG, aH int32
	var aI, bH, aJ, bI, bJ, bK, A, O, B, j, k, bL, aK, bM, bN, r int32
	var bO, aL, bP, bQ, aM, s, t, u, C, bR, bS, aN, aO, aP, bT, P int32
	var Q, R, S, T, bU, aQ, U, aR, aS, aT, aU, aV, bV, aW, V, W int32
	var X, Y, Z, aa, bW, ab, ac, D, ad, ae, bX, aX, aY, aZ, a0, bY int32
	var bZ, b0, b1, b2, b3, c, b4, b5, b6 int32
	d = 0
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	f = l0
	l = l1
	v = l2
	af = d
	ag = d
	ah = d
	ai = d
	aj = d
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
f:
	bo = m.G1
	if bo == 2 {
		goto g
	}
	au = d
h:
	bv = m.G1
	if bv == 0 {
		goto i
	}
	aA = ah
	aB = ai
	aC = ak
	aD = al
	w = am
	x = an
	E = ap
	F = aq
	G = ar
	H = as
j:
	aE = af
	aF = ag
	g = aA
	h = aB
	n = aj
	I = aC
	J = aD
	o = ao
	p = at
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bw = m.G1
	if bw == 0 {
		goto l
	}
	z = aE
	K = aF
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	L = z
	N = K
	i = I
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	A = L
	O = N
	B = n
	j = o
	k = p
q:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)|base.B2i32(au == aK) != 0 {
		goto r
	}
	r = B
s:
	bO = m.G1
	if bO != 0 {
		goto t
	}
	aL = -2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if j != bP {
		V = aL
		W = h
		X = r
		Y = i
		Z = j
		aa = k
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if k != bQ {
		V = aL
		W = h
		X = r
		Y = i
		Z = j
		aa = k
		goto b
	}
	aM = base.B2i32(r == 0)
u:
	s = r
	t = j
	u = k
	C = aM
c:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	P = C
	Q = s
	R = i
	S = t
	T = u
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	aQ = P
	U = h
	aR = Q
	aS = R
	aT = S
	aU = T
y:
	if U != 0 {
		goto z
	}
	aV = g
A:
	bV = m.G1
	if bV != 0 {
		goto B
	}
	aW = aV
C:
	V = aW
	W = U
	X = aR
	Y = aS
	Z = aT
	aa = aU
b:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	ab = W
	ac = X
	D = Y
	ad = Z
	ae = aa
d:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 72
	a5 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = a6
	l = bn
	v = a7
	af = a8
	ag = a9
	ah = ba
	ai = bb
	aj = be
	ak = bc
	al = bd
	am = bf
	an = bg
	ao = bh
	ap = bi
	aq = bj
	ar = bk
	as = bl
	at = bm
	goto f
F:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 72
	m.StepsLeft = e
	return 0
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	au = bu
	goto h
i:
	av = f + 20
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = -1
	ay = f + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aA = int32(int64(ax<<(uint(az)%32))^int64(ax)) & l
	aB = aw
	aC = az
	aD = l
	w = f + 12
	x = f + 16
	E = ay
	F = f + 2
	G = av
	H = aw
	goto j
l:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(int64(h) + int64(int32(8)<<(uint(bx)%32)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch by {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y+g<<2)))
	q = bC
a:
	z = q
	K = base.B2i32(uint32(q) < 2)
	goto m
I:
	bB = *(*int32)(unsafe.Add(a, uint32(y+g<<2)))
	q = bB
	goto a
H:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(y+g<<1))))
	q = bA
	goto a
G:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(y+g))))
	q = bz
	goto a
n:
	if K != 0 {
		P = z
		Q = n
		R = I
		S = o
		T = p
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = H + z<<3
	bF = *(*int32)(unsafe.Add(a, uint32(aG-16)))
	L = aG
	N = base.B2i32(bF == l)
	i = bE
	goto o
p:
	aH = 0
	if N == aH {
		s = n
		t = o
		u = p
		C = aH
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L-12)))
	if v == aI {
		s = n
		t = o
		u = p
		C = 1
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = f + 3
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	A = aI
	O = aJ
	B = bK
	j = bI
	k = bH
	goto q
r:
	m.StepsLeft = e - 1
	bM = m.T0[B].(func(*base.Module, int32, int32) int32)(m, v, A)
	a = m.M
	e = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto F
	}
	r = bM
	goto s
t:
	aM = A
	goto u
v:
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if bS != i {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = base.B2i32(h != aN)
	aP = (aO | C) & 1
	if aP != 0 {
		aQ = aP
		U = aO
		aR = s
		aS = i
		aT = t
		aU = u
		goto y
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ab = aN
	ac = s
	D = bT
	ad = t
	ae = u
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if P != 0 {
		ab = h
		ac = Q
		D = R
		ad = S
		ae = T
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	aV = -2
	goto A
B:
	aW = aQ
	goto C
D:
	m.StepsLeft = e
	return V
E:
	aX = int32(uint32(J) >> 11)
	aY = aX + g*5 + 1
	aZ = -1
	a0 = int32(int64(aZ<<(uint(D)%32)) ^ int64(aZ))
	aE = a0
	aF = aY
	g = aY & a0
	h = ab
	n = ac
	I = D
	J = aX
	o = ad
	p = ae
	goto k
}
func Fn9562(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bU, bV, bW, bX, bY, n, bZ, b0, b1, b2, b3, b4, b5, c, aN int32
	var aO, K, aP, L, o, b6, b7, b8, b9, ca, cb, cc, p, cd, ce, aQ int32
	var aR, E, an, q, cf, cg, aS, aT, N, ch, ci, O, ao, cj, aU, ap int32
	var ck, cl, cm, cn, co, P, cp, cq, cr, cs, e, F, Q, aV, ct, cu int32
	var cv, cw, cx, cy, cz, aq, cA, cB, aW, r, aX, cC, cD, cE, cF, cG int32
	var cH, aY, aZ, cI, cJ, cK, ar, cL, as, cM, cN, a0, a1, cO, cP, cQ int32
	var cR, cS, cT, R, cU, cV, cW, cX, cY, cZ, a2, u, S, c0, c1, f int32
	var G, at, c2, a3, a4, T, U, c3, a5, c4, c5, a6, c6, a7, V, c7 int32
	var a8, a9, c8, c9, au, ba, da, bb, bc, bd, i, db, be, W, dc, X int32
	var dd, de, df, dg, dh, v, di, dj, dk, dl, dm, dn, av, Y, Z, aa int32
	var bf, bg, do, dp, dq, dr, ds, dt, du, aw, dv, dw, ax, bh, dx, dy int32
	var dz, ab, ac, ay, dA, bi, bj, dB, dC, j, dD, dE, bk, ad, ae, az int32
	var dF, bl, bm, bn, dG, bo, bp, bq, br, dH, bs, dI, dJ, bt, bu, bv int32
	var bw, dK, dL, dM, dN, dO, dP, w, dQ, dR, dS, bx, dT, g, dU, af int32
	var dV, ag, H, dW, dX, dY, dZ, d0, ah, d1, d2, d3, d4, s, by, bz int32
	var ai, d5, d6, d7, d8, d9, ea, eb, aj, ec, ed, bA, ee, aA, h, bB int32
	var ef, bC, aB, ak, eg, aC, eh, bD, ei, ej, al, ek, el, bE, em, aD int32
	var en, bF, bG, eo, ep, eq, aE, aF, aG, er, es, et, eu, ev, ew, am int32
	var ex, ey, ez, bH, eA, I, eB, bI, eC, eD, aH, J, aI, aJ, aK, aL int32
	var aM, eE, bJ, eF, eG, bK, bL, d, bM, bN, bO, bP, eH, eI, eJ, eK int32
	var k, eL, x, y, z, A, B, C, D, eM, eN, eO, eP, eQ, eR, t int32
	var eS, eT, eU int32
	var bQ, bR, bS, bT int64
	l = 0
	bU = m.G1
	if bU == 2 {
		goto q
	}
	c = l0
	aN = l
	aO = l
	K = l
	aP = l
	L = l
	o = l
r:
	b6 = m.G1
	if b6 == 2 {
		goto s
	}
	p = l
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	E = aN
	an = aO
	q = aP
v:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	O = E
	ao = an
x:
	cj = m.G1
	aU = 0
	if base.B2i32(cj == aU)|base.B2i32(p == aU) != 0 {
		goto y
	}
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	u = O
	S = ao
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	f = S
	G = K
	at = L
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	T = u
	U = at
F:
	c3 = m.G1
	if U != 0 {
		goto G
	}
	a5 = 1
H:
	if a5 != 0 {
		goto I
	}
	V = T
J:
	c7 = m.G1
	if c7 == 0 {
		goto K
	}
	bb = V
	bc = U
L:
	bd = bb
	i = bc
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	W = bd
O:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	g = W
Q:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	af = G
S:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	I = o
U:
	eB = m.G1
	if eB == 0 {
		goto V
	}
	aI = g
	aJ = f
	aK = af
	aL = i
	aM = I
W:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(p == 4) != 0 {
		goto X
	}
	bK = aI
Y:
	bL = c
	d = bK
	bM = aJ
	bN = aK
	bO = aL
	bP = aM
Z:
	eH = m.G1
	if eH == 0 {
		goto aa
	}
ab:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(p == 5) != 0 {
		goto ac
	}
ad:
	k = d
a:
	eL = m.G1
	if eL == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 28
	bY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bZ
	aN = b5
	aO = b0
	K = b1
	aP = b2
	L = b3
	o = b4
	goto r
b:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = D
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = C
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 28
	m.StepsLeft = b
	return 0
s:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	p = cc
	goto t
u:
	ce = m.G0
	aQ = ce - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aR
	an = base.B2i32(aR&256 == 0)
	q = aQ
	goto v
w:
	if an == 0 {
		goto af
	}
	cg = base.B2i32(c == 0)
	if c == 0 {
		N = cg
		goto d
	}
	aS = c & 3
	if aS != 0 {
		N = aS
		goto d
	}
	aT = base.B2i32(E&31 != 26)
	if E&31 != 26 {
		N = aT
		goto d
	}
	if E&127002 == 53274 {
		N = aT
		goto d
	}
	k = c
	goto a
af:
	k = c
	goto a
d:
	ch = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ch&67633150 != 0 {
		ci = 0
		*(*uint8)(unsafe.Add(a, uint32(q)+11)) = uint8(ci)
		O = q + 11
		ao = N
		goto x
	}
	k = c
	goto a
y:
	ap = 0
	ck = m.G1
	if ck == 2 {
		goto ag
	}
	e = c
	F = 4492
	Q = O
	aV = ap
ah:
	ct = m.G1
	if ct == 2 {
		goto ai
	}
	aq = ap
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	r = aV
	aX = ap
al:
	cC = m.G1
	if cC == 0 {
		goto am
	}
an:
	cH = m.G1
	aY = 0
	if base.B2i32(cH == aY)|base.B2i32(aq == aY) != 0 {
		goto ao
	}
ap:
	cJ = m.G1
	if cJ == 0 {
		goto g
	}
h:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	ar = F
ar:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(aq == 1) != 0 {
		goto as
	}
g:
	cN = m.G1
	if cN == 0 {
		goto at
	}
i:
	cX = m.G1
	if cX == 1 {
		x = c
		y = O
		z = ao
		A = K
		B = L
		C = o
		D = 0
		goto b
	}
	goto z
ag:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+12))
	e = cp
	F = cq
	Q = cr
	aV = cs
	goto ah
j:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = a1
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	goto i
ai:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aq = cz
	goto aj
ak:
	cB = m.G0
	aW = cB - 16
	m.G0 = aW
	r = aW
	aX = base.B2i32(e == 0)
	goto al
am:
	if aX != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if cD&30 != 2 {
		goto c
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(e+80)))
	if bQ == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	cG = Fn4423(m, bQ)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto h
	}
c:
	goto an
au:
	cE = *(*int32)(unsafe.Add(a, _consts[34]))
	if cE != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cF = Fn8409(m)
	a = m.M
	b = m.StepsLeft
	if cF != 0 {
		goto c
	}
	goto h
ao:
	aZ = 1
	m.StepsLeft = b - 1
	Fn10734(m, e, F, Q, aZ)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aZ {
		a0 = F
		a1 = 0
		goto j
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	ar = r + 4
	goto ar
as:
	as = 1
	m.StepsLeft = b - 1
	Fn10734(m, e, 5000, ar, as)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == as {
		a0 = ar
		a1 = as
		goto j
	}
	goto g
at:
	m.G0 = r + 16
	goto i
A:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if cZ == 1 {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)))
		u = a2
		S = a2 & 8192
		goto B
	}
	k = c
	goto a
C:
	if S != 0 {
		aI = u
		aJ = S
		aK = K
		aL = L
		aM = o
		goto W
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = c1
	G = base.B2i32(uint32(u&532676608) < 12582912)
	at = 1
	goto D
E:
	if G != 0 {
		bd = u
		i = at
		goto M
	}
	a3 = 127
	a4 = int32(uint32(u)>>22) & a3
	T = a4
	U = base.B2i32(a4 != a3)
	goto F
G:
	a5 = c3
	goto H
I:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(p == 1) != 0 {
		goto av
	}
	a7 = T
aw:
	V = a7
	goto J
av:
	m.StepsLeft = b - 1
	c5 = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c6 = m.G1
	if c6 == a6 {
		x = c
		y = T
		z = f
		A = G
		B = U
		C = o
		D = a6
		goto b
	}
	a7 = c5
	goto aw
K:
	a8 = 0
	if V < a8 {
		au = a8
		goto k
	}
	a9 = V & 16777215
	c8 = *(*int32)(unsafe.Add(a, _consts[5]))
	if c8 <= a9 {
		au = 0
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a9<<4)+uint32(_consts[6])))
	au = c9
k:
	ba = au + 12
	da = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = ba
	bc = da
	goto L
N:
	be = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = be
	W = be
	goto O
P:
	X = 0
	dd = m.G1
	if dd == 2 {
		goto ax
	}
	av = W
	Y = X
	Z = 8197
	aa = 24
	bf = X
	bg = X
ay:
	do = m.G1
	if do == 2 {
		goto az
	}
	aw = X
aA:
	dv = m.G1
	if dv == 0 {
		goto aB
	}
	ab = av
	ac = bf
	ay = bg
aC:
	dA = m.G1
	bi = 0
	if base.B2i32(dA == bi)|base.B2i32(aw == bi) != 0 {
		goto aD
	}
	j = ab
aE:
	dD = m.G1
	dE = m.G1
	if dE != 0 {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if j&3 != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad&31 != 26 {
		goto e
	}
	if ad&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad & -131078
	bm = ad
	bn = bk
aG:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	bo = bm
	bp = bn
	bq = base.B2i32(dG&64 == 0)
aH:
	if bq != 0 {
		goto aI
	}
	br = 1
aJ:
	if br != 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dT = m.G1
	if dT == 1 {
		x = c
		y = W
		z = f
		A = G
		B = i
		C = o
		D = 2
		goto b
	}
	g = bx
	goto Q
ax:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 24
	dh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = di
	Y = dn
	Z = dj
	aa = dk
	bf = dl
	bg = dm
	goto ay
m:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bw
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ay
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	bx = 0
	goto l
az:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aw = du
	goto aA
aB:
	dw = m.G0
	ax = dw - 16
	m.G0 = ax
	bh = 12
	dx = *(*int32)(unsafe.Add(a, uint32(av+28)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+bh)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+328)))
	ab = dz
	ac = ax
	ay = ax + bh
	goto aC
aD:
	bj = 1
	m.StepsLeft = b - 1
	dB = Fn5662(m, ab, Y, Z, bj, aa, ay)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bj {
		bt = ab
		bu = Z
		bv = aa
		bw = 0
		goto m
	}
	j = dB
	goto aE
aF:
	bo = Z
	bp = aa
	bq = Y
	goto aH
e:
	ae = int32(uint32(bk-12) >> 2)
	az = 127
	dF = base.B2i32(uint32(ae) < uint32(az))
	if uint32(ae) < uint32(az) {
		goto aN
	}
	bl = az
aO:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bl<<19 | 1610612736
	bm = dF
	bn = ae
	goto aG
aN:
	bl = ae
	goto aO
aI:
	br = dD
	goto aJ
aK:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aw == 1) != 0 {
		goto aP
	}
aQ:
	goto aL
aP:
	m.StepsLeft = b - 1
	Fn5663(m, j)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dI = m.G1
	if dI == bs {
		bt = j
		bu = bo
		bv = bp
		bw = bs
		goto m
	}
	goto aQ
aM:
	m.G0 = ac + 16
	bx = j
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	af = g + 16
	goto S
T:
	ag = 1
	H = 0
	dW = m.G1
	if dW == 2 {
		goto aR
	}
	s = f
	by = H
	bz = H
	ai = H
aS:
	d5 = m.G1
	if d5 == 2 {
		goto aT
	}
	aj = H
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	aA = by
	h = bz
	bB = H
	bS = 0
aW:
	ef = m.G1
	if ef == 0 {
		goto aX
	}
	aC = ai
aY:
	eh = m.G1
	bD = 0
	if base.B2i32(eh == bD)|base.B2i32(aj == bD) != 0 {
		goto aZ
	}
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	al = aC
a2:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aj == 1) != 0 {
		goto a3
	}
	aD = s
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	bF = aD
	bG = al
a6:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(aj == 2) != 0 {
		goto a7
	}
a8:
	eq = m.G1
	if eq == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = m.G1
	if eA == 1 {
		x = c
		y = g
		z = f
		A = af
		B = i
		C = o
		D = 3
		goto b
	}
	I = bH
	goto U
aR:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	s = d1
	by = d4
	bz = d2
	ai = d3
	goto aS
f:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aG
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aE
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aA
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	bH = 0
	goto n
aT:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aj = eb
	goto aU
aV:
	ed = m.G0
	bA = ed - 32
	m.G0 = bA
	bR = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(ag)
	ee = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = ee
	h = bA
	bB = base.I32_wrap_i64(int64(uint64(bR) >> 32))
	bS = bR
	goto aW
aX:
	if bB != 0 {
		ak = ai
		goto o
	}
	bT = base.I64_extend_i32_u(ag) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(bT)>>32)) != 0 {
		ak = ai
		goto o
	}
	bC = base.I32_wrap_i64(bS)
	aB = bC + base.I32_wrap_i64(bT)
	if uint32(bC) <= uint32(aB) {
		al = aB
		goto a2
	}
	ak = aB
o:
	m.StepsLeft = b - 1
	eg = Fn5648(m)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		bF = s
		bG = ak
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	aC = ak
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5649(m, aA, 25281600, h)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aE = s
		aF = aC
		aG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	el = Fn5838(m, al)
	a = m.M
	b = m.StepsLeft
	bE = 1
	em = m.G1
	if em == bE {
		aE = s
		aF = al
		aG = bE
		goto f
	}
	aD = el
	goto a4
a5:
	m.G0 = h + 32
	bH = aD
	goto n
a7:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		aE = bF
		aF = bG
		aG = 2
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	bI = c + 16
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eC&32 != 0 {
		goto ba
	}
	aH = bI
bb:
	J = f + i
	if J == 0 {
		goto p
	}
	if J == 0 {
		goto p
	}
	base.MemoryCopy(m, I, aH, J)
p:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = J - 1
	bL = J
	d = g
	bM = f
	bN = aH
	bO = i
	bP = I
	goto Z
ba:
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	aH = eD
	goto bb
X:
	bJ = 1
	m.StepsLeft = b - 1
	eF = Fn9611(m, 0, c, bJ)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bJ {
		x = c
		y = aI
		z = aJ
		A = aK
		B = aL
		C = aM
		D = 4
		goto b
	}
	bK = eF
	goto Y
aa:
	if d == 0 {
		k = d
		goto a
	}
	if d&3 != 0 {
		k = d
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eI&8 != 0 {
		k = d
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn10641(m, d)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		x = bL
		y = d
		z = bM
		A = bN
		B = bO
		C = bP
		D = 5
		goto b
	}
	goto ad
ae:
	m.G0 = q + 16
	m.StepsLeft = b
	return k
}
func Fn9668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aI, aJ, aK, aL, aM, i, aN, aO, aP, aQ, aR, aS, aT, f, c int32
	var j, k, Z, aa, ab, aU, aV, aW, aX, aY, aZ, a0, L, a1, a2, ac int32
	var v, N, d, a3, O, a4, ad, A, p, a5, a6, ae, B, a7, af, ag int32
	var e, ah, ai, q, a8, g, a9, P, C, aj, ba, ak, bb, al, bc, D int32
	var am, E, bd, an, Q, R, ao, be, ap, bf, aq, bg, h, S, ar, as int32
	var T, U, l, n, bh, at, bi, bj, V, bk, w, bl, au, av, aw, x int32
	var F, G, r, bm, ax, s, W, X, H, bn, bo, ay, t, Y, I, bp int32
	var J, bq, br, az, bs, aA, bt, K, bu, aB, u, y, bv, aC, aD, aE int32
	var aF, aG, aH, bw, bx, by, bz, bA, bB, o, bC, bD, bE int32
	z = 0
	aI = m.G1
	if aI == 2 {
		goto k
	}
	f = l0
	c = l1
	j = l2
	k = l3
	Z = z
	aa = z
	ab = z
l:
	aU = m.G1
	if aU == 2 {
		goto m
	}
	L = z
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	v = Z
	N = aa
	d = ab
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	A = v
	p = N
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	B = A
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	ag = B
v:
	e = f
	ah = ag
	ai = p
	q = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	T = e
	U = ah
	l = ai
	n = q
y:
	bh = m.G1
	at = 0
	if base.B2i32(bh == at)|base.B2i32(L == at) != 0 {
		goto z
	}
	V = T
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	av = V
	aw = U
C:
	x = av
	F = aw
	G = l
	r = n
c:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	s = x
	W = F
	X = G
	H = r
d:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	ay = W
F:
	t = s
	Y = ay
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto H
	}
	J = I
I:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(L == 1) != 0 {
		goto J
	}
	aA = Y
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	aB = t
M:
	u = aB
	y = J
b:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = aN
	c = aT
	j = aO
	k = aP
	Z = aQ
	aa = aR
	ab = aS
	goto l
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aH
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aG
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	m.StepsLeft = b
	return 0
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	L = a0
	goto n
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(k+8)))
	v = ac
	N = base.B2i32(ac != 1)
	d = a2
	goto p
q:
	if N == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if v == O {
		goto P
	}
	A = base.B2i32(O != 1)
	p = O
	goto r
O:
	u = f + d
	y = d
	goto b
P:
	a4 = base.I32_div_s(c-f, v)
	if a4 < d {
		goto Q
	}
	ad = v*d + f
R:
	u = ad
	y = d
	goto b
Q:
	ad = c
	goto R
s:
	if A != 0 {
		s = f
		W = A
		X = p
		H = d
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	ae = a6 & 1
	if ae != 0 {
		s = f
		W = ae
		X = p
		H = d
		goto d
	}
	B = base.B2i32(uint32(c) <= uint32(f))
	goto t
u:
	if B != 0 {
		x = f
		F = B
		G = p
		r = d
		goto c
	}
	af = base.B2i32(d <= 0)
	if d <= 0 {
		x = f
		F = af
		G = p
		r = d
		goto c
	}
	ag = af
	goto v
x:
	g = e + q
	if uint32(c) < uint32(g) {
		goto S
	}
	if uint32(e) < uint32(g) {
		goto T
	}
U:
	if uint32(q) < 4 {
		R = e
		goto f
	}
	P = e & 3
	if P != 0 {
		goto V
	}
	D = e
W:
	am = g - 3
	if uint32(am) <= uint32(D) {
		R = D
		goto f
	}
	E = D
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	an = bd & -2139062144
	if an != 0 {
		goto Y
	}
	Q = E + 4
	if uint32(Q) < uint32(am) {
		E = Q
		goto X
	}
	R = Q
f:
	switch g - R - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto Z
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = b
	return g
S:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	m.StepsLeft = b
	return c
j:
	ar = e + q
	as = S ^ -1
	T = ar
	U = as
	l = S
	n = ar + as
	goto y
T:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if a9 < 0 {
		S = e
		goto j
	}
	goto U
a:
	if h != 0 {
		S = h
		goto j
	}
	goto i
V:
	C = e - P + 4
	switch P - 2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	aj = C - 3
	ba = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if ba < 0 {
		h = aj
		goto a
	}
aa:
	ak = C - 2
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if bb < 0 {
		h = ak
		goto a
	}
ab:
	al = C - 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if bc < 0 {
		h = al
		goto a
	}
	D = C
	goto W
Y:
	h = int32(uint32(base.I32_ctz(an))>>3) + E
	goto a
g:
	aq = g - 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if 0 <= bg {
		goto i
	}
	h = aq
	goto a
h:
	ap = g - 2
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bf < 0 {
		h = ap
		goto a
	}
	goto g
Z:
	ao = g - 3
	be = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if be < 0 {
		h = ao
		goto a
	}
	goto h
z:
	m.StepsLeft = b - 1
	bi = Fn4667(m, l, c, k)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		aD = T
		aE = U
		aF = l
		aG = n
		aH = 0
		goto e
	}
	V = bi
	goto A
B:
	w = V + l
	bl = base.B2i32(uint32(c) <= uint32(w))
	if uint32(c) <= uint32(w) {
		x = w
		F = bl
		G = l
		r = n
		goto c
	}
	au = base.B2i32(0 < n)
	if 0 < n {
		e = w
		ah = au
		ai = l
		q = n
		goto w
	}
	av = w
	aw = au
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if r != 0 {
		goto ac
	}
	ax = x
ad:
	m.StepsLeft = b
	return ax
ac:
	ax = c
	goto ad
E:
	bo = base.B2i32(uint32(c) <= uint32(s))
	if uint32(c) <= uint32(s) {
		u = s
		y = H
		goto b
	}
	ay = bo
	goto F
H:
	if I != 0 {
		J = I - 1
		goto I
	}
	u = t
	y = -1
	goto b
J:
	m.StepsLeft = b - 1
	br = Fn4667(m, t, c, k)
	a = m.M
	b = m.StepsLeft
	az = 1
	bs = m.G1
	if bs == az {
		aD = t
		aE = Y
		aF = X
		aG = J
		aH = az
		goto e
	}
	aA = br
	goto K
L:
	K = t + aA
	bu = base.B2i32(uint32(K) < uint32(c))
	if uint32(K) < uint32(c) {
		t = K
		Y = bu
		I = J
		goto G
	}
	aB = K
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if uint32(c) < uint32(u) {
		goto ae
	}
	aC = u
af:
	m.StepsLeft = b
	return aC
ae:
	aC = c
	goto af
}
func Fn10000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bx, by, bz, bA, bB, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, j, u, V, as, at, au, av, aw, ax, ay, az, aA, bO int32
	var bP, bQ, bR, bS, bT, bU, W, bV, D, bW, aB, aC, aD, bX, E, bY int32
	var aE, aF, aG, aH, aI, X, Y, Z, aJ, aK, aL, F, v, w, aa, bZ int32
	var b0, b1, aM, aN, b2, b3, aO, aP, d, G, c, b4, b5, H, b6, k int32
	var b7, aQ, b8, i, ab, l, b9, ca, aR, aS, cb, aT, ac, aU, cc, n int32
	var ad, cd, aV, ce, cf, I, cg, aW, aX, ch, ci, s, aY, cj, ck, x int32
	var aZ, ae, af, a0, cl, cm, a1, ag, a2, a3, a4, J, a5, cn, a6, ah int32
	var co, a7, a8, a9, o, p, q, cp, K, cq, cr, cs, ct, cu, y, cv int32
	var cw, cx, cy, cz, t, L, ba, bb, bc, cA, cB, cC, cD, cE, cF, cG int32
	var ai, cH, cI, r, bd, z, N, O, cJ, be, cK, cL, A, cM, aj, cN int32
	var ak, P, cO, cP, bf, Q, bg, cQ, al, cR, cS, am, cT, bh, bi, bj int32
	var cU, bk, bl, bm, cV, cW, cX, cY, cZ, c0, B, c1, c2, c3, bn, bo int32
	var c4, bp, an, ao, ap, aq, ar, c5, bq, R, C, S, T, U, c6, br int32
	var c7, bs, h, c8, bt, bu, bv, bw, c9, da, db, dc, dd, de, f, df int32
	var dg, dh int32
	g = 0
	bx = m.G1
	if bx == 2 {
		goto h
	}
	j = l0
	u = l1
	V = l2
	as = g
	at = g
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	W = g
k:
	bV = m.G1
	if bV != 0 {
		goto l
	}
	D = 6
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	aF = V
	aG = at
	aH = aw
	aI = ax
	X = ay
	Y = az
	Z = aA
o:
	aJ = aF
	aK = D
	aL = aG
	F = au
	v = av
	w = aH
	aa = aI
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	d = aJ
	G = aK
	c = aL
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	H = G
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	i = H
	ab = F
	l = v
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	n = ab
	ad = l
x:
	cd = m.G1
	aV = 0
	if base.B2i32(cd == aV)|base.B2i32(W == aV) != 0 {
		goto y
	}
	I = ad
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	J = n
	a5 = I
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	a7 = i
	a8 = J
	a9 = a5
D:
	o = a7
	p = a8
	q = a9
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(W == 1) != 0 {
		goto E
	}
	bp = d
F:
	an = o
	ao = c
	ap = p
	aq = q
	ar = bp
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	R = ar
	C = an
	S = ao
	T = ap
	U = aq
d:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
J:
	c7 = m.G1
	if c7 != 0 {
		goto K
	}
	bs = 6
L:
	h = bs
a:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 48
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
	bK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bC
	u = bN
	V = bD
	as = bE
	at = bF
	au = bG
	av = bH
	aw = bI
	ax = bJ
	ay = bK
	az = bL
	aA = bM
	goto i
e:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bw
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Z
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 48
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	W = bU
	goto k
l:
	D = as
	goto m
n:
	if V != 0 {
		h = D
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = 0
	aD = base.B2i32(aB&1040384 == aC)
	if aD == aC {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j+16)))
	E = bX
O:
	bY = base.B2i32(E <= 0)
	if E <= 0 {
		h = D
		goto a
	}
	aE = 16
	aF = bY
	aG = aD
	aH = 0
	aI = E
	X = u + aE
	Y = j + aE
	Z = j + 20
	goto o
N:
	E = int32(uint32(aB)>>13) & 127
	goto O
q:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if b0&4064 != 0 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = b1
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(aM+w)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+1)))
	if b2&4064 != 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aO = b3
S:
	aP = *(*int32)(unsafe.Add(a, uint32(aO+w)))
	d = aN
	G = base.B2i32(aN == aP)
	c = aP
	goto r
P:
	aM = Y
	goto Q
R:
	aO = X
	goto S
s:
	if G != 0 {
		R = d
		C = G
		S = c
		T = F
		U = v
		goto d
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	H = b5 & 32
	goto t
u:
	if H != 0 {
		o = H
		p = F
		q = v
		goto b
	}
	k = 0
	if d == k {
		h = k
		goto a
	}
	if d&3 == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
		b8 = *(*int32)(unsafe.Add(a, _consts[7]))
		i = k
		ab = aQ
		l = base.B2i32(aQ != b8)
		goto v
	}
	if d&1 == 0 {
		h = k
		goto a
	}
	if c == 0 {
		h = k
		goto a
	}
	b7 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		o = k
		p = b7
		q = v
		goto b
	}
	h = k
	goto a
w:
	if l != 0 {
		J = ab
		a5 = l
		goto B
	}
	ca = base.B2i32(c == 0)
	if c == 0 {
		o = i
		p = ca
		q = l
		goto b
	}
	aR = c & 3
	if aR != 0 {
		o = i
		p = aR
		q = l
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(aS&31 != 5)
	if aS&31 != 5 {
		o = i
		p = cb
		q = l
		goto b
	}
	aT = 12
	ac = *(*int32)(unsafe.Add(a, uint32(d+aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c+aT)))
	cc = base.B2i32(ac != aU)
	if ac != aU {
		h = i
		goto a
	}
	n = ac
	ad = cc
	goto x
y:
	m.StepsLeft = b - 1
	ce = Fn9697(m, d, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		bt = i
		bu = n
		bv = ad
		bw = 0
		goto e
	}
	I = ce
	goto z
A:
	aW = base.B2i32(I == 0)
	if I == 0 {
		h = i
		goto a
	}
	aX = d + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ch&32 != 0 {
		goto T
	}
	s = aX
U:
	aY = c + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cj&32 != 0 {
		goto V
	}
	x = aY
W:
	aZ = base.B2i32(x == s)
	if x == s {
		R = x
		C = s
		S = aZ
		T = n
		U = aW
		goto d
	}
	if n != 0 {
		goto X
	}
Y:
	a3 = 0
Z:
	if a3 != 0 {
		goto aa
	}
	a4 = 6
ab:
	an = s
	ao = aZ
	ap = n
	aq = aW
	ar = a4
	goto G
T:
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	s = ci
	goto U
V:
	ck = *(*int32)(unsafe.Add(a, uint32(aY)))
	x = ck
	goto W
X:
	ae = s
	af = x
	a0 = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a1 = cl - cm
	if a1 != 0 {
		a3 = a1
		goto Z
	}
	ag = 1
	a2 = a0 - ag
	if a2 != 0 {
		ae = ae + ag
		af = af + ag
		a0 = a2
		goto ac
	}
	goto Y
aa:
	a4 = 0
	goto ab
C:
	a6 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[90]))
	co = base.B2i32(ah == J)
	if ah == J {
		h = a6
		goto a
	}
	a7 = a6
	a8 = co
	a9 = ah
	goto D
E:
	K = 0
	cq = m.G1
	if cq == 2 {
		goto ad
	}
	t = d
	L = c
	ba = K
	bb = K
	bc = K
ae:
	cA = m.G1
	if cA == 2 {
		goto af
	}
	ai = K
ag:
	cH = m.G1
	if cH == 0 {
		goto ah
	}
	z = ba
	N = bb
	O = bc
ai:
	cJ = m.G1
	be = 0
	if base.B2i32(cJ == be)|base.B2i32(ai == be) != 0 {
		goto aj
	}
	A = N
ak:
	cM = m.G1
	if cM != 0 {
		goto al
	}
	aj = base.B2i32(A == 0)
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	bg = A
ao:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ai == 1) != 0 {
		goto ap
	}
	am = t
aq:
	cT = m.G1
	if cT != 0 {
		goto ar
	}
	if am&-3 != 0 {
		goto as
	}
	bh = 0
at:
	bi = bh
au:
	bj = bi
av:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = 1
	c4 = m.G1
	if c4 == bo {
		bt = o
		bu = p
		bv = q
		bw = bo
		goto e
	}
	bp = bn
	goto F
ad:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = cv
	L = cz
	ba = cw
	bb = cx
	bc = cy
	goto ae
g:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bm
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bl
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	bn = 0
	goto f
af:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ai = cG
	goto ag
ah:
	cI = m.G0
	r = cI - 32
	m.G0 = r
	bd = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 156
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 303130
	z = r
	N = bd
	O = r + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	cK = Fn10914(m, N, t, 156, O)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		bk = N
		bl = O
		bm = 0
		goto g
	}
	A = cK
	goto ak
al:
	aj = O
	goto am
an:
	if aj != 0 {
		Q = A
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ak == 0 {
		Q = ak
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cO&15 != 1 {
		Q = P
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if cP != 3729 {
		Q = P
		goto c
	}
	if t == L {
		goto ax
	}
	bf = 0
ay:
	bj = bf
	goto av
c:
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	bg = Q
	goto ao
ax:
	bf = 6
	goto ay
ap:
	al = 1
	m.StepsLeft = b - 1
	cR = Fn10915(m, t, 156, al, z)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == al {
		bk = bg
		bl = aj
		bm = al
		goto g
	}
	am = cR
	goto aq
ar:
	bi = am
	goto au
as:
	bh = 6
	goto at
aw:
	m.G0 = z + 32
	bn = bj
	goto f
H:
	bq = ar & -3
	if bq != 0 {
		R = bq
		C = an
		S = ao
		T = ap
		U = aq
		goto d
	}
	m.StepsLeft = b
	return 0
I:
	br = aa - 1
	if br != 0 {
		aJ = R
		aK = C
		aL = S
		F = T
		v = U
		w = w + 4
		aa = br
		goto p
	}
	goto J
K:
	bs = C
	goto L
M:
	m.StepsLeft = b
	return h
}
func Fn10023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var d, Q, c, ad, R, ae, af, D, E, aF, aG, aH, aI, aJ, aK, aL int32
	var j, aM, aN, ag, ah, S, F, l, aO, f, n, aP, ai, aQ, aR, e int32
	var aS, T, aT, aU, G, aV, aW, aj, aX, h, aY, ak, aZ, H, o, a0 int32
	var a1, a2, x, a3, a4, I, a5, a6, a7, J, a8, a9, A, ba, bb, K int32
	var bc, bd, L, be, bf, bg, U, bh, N, bi, bj, O, B, bk, bl, bm int32
	var V, bn, P, W, al, bo, bp, y, X, Y, bq, br, bs, Z, bt, aa int32
	var ab, am, bu, bv, an, ac, ao, ap, z, bw, aq, C, bx, p, q, r int32
	var s, t, u, v, w, by, bz, bA, bB, bC, bD, i, bE, bF, bG int32
	k = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	d = l0
	Q = l1
	c = l2
	ad = k
	R = k
	ae = k
	af = k
	D = k
	E = k
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	j = k
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	S = ad
	F = ae
	l = af
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	f = Q
	n = S
k:
	aP = m.G1
	ai = 0
	if base.B2i32(aP == ai)|base.B2i32(j == ai) != 0 {
		goto l
	}
	e = F
m:
	aS = m.G1
	if aS != 0 {
		goto n
	}
	T = base.B2i32(e <= 0)
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	G = T
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	h = G
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
	H = D
	o = E
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	x = H
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	I = n
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	J = I
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	A = J
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	K = d
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	L = K
G:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
	U = L
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
K:
	N = U
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	O = f
	B = A
N:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
	V = N
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	P = V
	W = O
	al = B
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	y = al
	X = h
	Y = o
T:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
	Z = c
V:
	bt = m.G1
	if bt == 0 {
		goto W
	}
	z = y
b:
	bw = m.G1
	if bw != 0 {
		goto X
	}
	aq = 0
Y:
	C = aq
c:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aw
	Q = aE
	c = ax
	ad = ay
	R = az
	ae = aA
	af = aB
	D = aC
	E = aD
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = w
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 36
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
	j = aL
	goto g
h:
	aN = m.G0
	ag = aN - 32
	m.G0 = ag
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	S = ah
	F = base.B2i32(ah < 0)
	l = ag
	goto i
j:
	if F != 0 {
		f = d + Q
		n = 1
		goto k
	}
	C = base.B2i32(uint32((S-65)&255) < 26)
	goto c
l:
	m.StepsLeft = b - 1
	aQ = Fn4668(m, d, f, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		p = d
		q = f
		r = n
		s = R
		t = F
		u = D
		v = E
		w = 0
		goto a
	}
	e = aQ
	goto m
n:
	T = R
	goto o
p:
	if T != 0 {
		z = n
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	G = aU
	goto q
r:
	m.StepsLeft = b - 1
	aW = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, d, f, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aX = m.G1
	if aX == aj {
		p = d
		q = f
		r = n
		s = G
		t = e
		u = D
		v = E
		w = aj
		goto a
	}
	h = aW
	goto s
t:
	ak = c + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	H = aZ
	o = ak
	goto u
v:
	m.StepsLeft = b - 1
	a1 = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, h, 10, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		p = d
		q = f
		r = n
		s = h
		t = e
		u = H
		v = o
		w = 2
		goto a
	}
	x = a1
	goto w
x:
	if x != 0 {
		C = n
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	I = a4
	goto y
z:
	m.StepsLeft = b - 1
	a6 = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, h, 6, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		p = d
		q = f
		r = I
		s = h
		t = e
		u = x
		v = o
		w = 3
		goto a
	}
	J = a6
	goto A
B:
	if J != 0 {
		z = J
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+72))))
	A = base.B2i32(a9&1 == 0)
	goto C
D:
	if A != 0 {
		P = d
		W = f
		al = A
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, _consts[91]))
	K = bb
	goto E
F:
	if K != 0 {
		N = K
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+44)))
	L = bd
	goto G
H:
	m.StepsLeft = b - 1
	bf = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, c, 27877440, 27877455)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = L
		q = f
		r = A
		s = h
		t = e
		u = x
		v = o
		w = 4
		goto a
	}
	U = bf
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[91])) = U
	goto K
M:
	bj = *(*int32)(unsafe.Add(a, uint32(c+48)))
	O = bj
	B = 1
	goto N
O:
	m.StepsLeft = b - 1
	bl = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, h, N, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		p = N
		q = O
		r = B
		s = h
		t = e
		u = x
		v = o
		w = 5
		goto a
	}
	V = bl
	goto P
Q:
	if V != 0 {
		C = B
		goto c
	}
	z = B
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	bp = *(*int32)(unsafe.Add(a, uint32(c+32)))
	y = l + 12
	X = l + 19
	Y = bp
	goto T
U:
	m.StepsLeft = b - 1
	br = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 524288, y, W, X, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		p = P
		q = W
		r = y
		s = X
		t = e
		u = x
		v = Y
		w = 6
		goto a
	}
	Z = br
	goto V
W:
	if Z <= 0 {
		z = y
		goto b
	}
	if Z == e {
		goto aa
	}
ab:
	C = 1
	goto c
aa:
	if e != 0 {
		goto ac
	}
ad:
	ap = 0
ae:
	if ap == 0 {
		z = y
		goto b
	}
	goto ab
ac:
	aa = l + 19
	ab = P
	am = e
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	an = bu - bv
	if an != 0 {
		ap = an
		goto ae
	}
	ac = 1
	ao = am - ac
	if ao != 0 {
		aa = aa + ac
		ab = ab + ac
		am = ao
		goto af
	}
	goto ad
X:
	aq = z
	goto Y
Z:
	m.G0 = l + 32
	m.StepsLeft = b
	return C
}
func Fn10203(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, a5, c, al, am int32
	var f, an, O, a6, a7, a8, a9, ba, bb, bc, h, bd, be, ao, ap, aq int32
	var C, d, i, bf, D, ar, as, E, n, bg, e, bh, at, au, bi, av int32
	var aw, P, F, j, o, bj, G, Q, R, bk, ax, bl, bm, ay, bn, az int32
	var bo, g, aA, aB, H, x, aC, aD, S, aE, aF, aG, T, I, U, V int32
	var bp, aH, bq, aI, aJ, aK, aL, aM, br, aN, W, X, Y, Z, bs, bt int32
	var J, bu, bv, bw, aa, K, ab, ac, ad, bx, by, bz, bA, bB, bC, bD int32
	var aO, bE, bF, ae, L, bG, bH, bI, bJ, bK, bL, bM, aP, bN, bO, aQ int32
	var bP, aR, bQ, bR, bS, bT, bU, bV, bW, bX, aS, bY, bZ, b0, b1, b2 int32
	var y, z, p, A, B, b3, b4, b5, af, ag, N, ah, ai, b6, b7, aj int32
	var ak, b8, b9, ca, q, r, s, t, u, v, cb, cc, cd, ce, cf, cg int32
	var w, ch, ci, cj int32
	var ck, cl, aT, aU int64
	k = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	c = l0
	al = k
	am = k
	f = k
	an = k
	O = k
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	h = k
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	C = al
	d = am
	i = an
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	E = C
	n = O
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	P = E
	F = d
	j = f
	o = n
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	R = P
p:
	bk = m.G1
	ax = 0
	if base.B2i32(bk == ax)|base.B2i32(h == ax) != 0 {
		goto q
	}
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	ay = R
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
	T = c
	I = ay
	U = F
	V = o
v:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aI = T
	aJ = I
	aK = U
	aL = j
	aM = V
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	aN = aI
	W = aJ
	X = aK
	Y = aL
	Z = aM
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	J = aN
C:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	bw = m.G1
	if bw == 0 {
		goto F
	}
	aa = J
	K = W
	ab = X
	ac = Y
	ad = Z
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
I:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	b2 = m.G1
	if b2 == 0 {
		goto L
	}
	y = aa
	z = K
	p = ab
	A = ac
	B = ad
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	af = y
	ag = z
	N = p
	ah = A
	ai = B
c:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	aj = af
	ak = ag
Q:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c = a0
	al = a1
	am = a2
	f = a5
	an = a3
	O = a4
	goto f
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	m.StepsLeft = b
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	h = bc
	goto h
i:
	be = m.G0
	ao = be - 32
	m.G0 = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = 8
	ck = *(*int64)(unsafe.Add(a, uint32(ap+aq)))
	cl = *(*int64)(unsafe.Add(a, uint32(c+aq)))
	C = base.B2i32(ck != cl)
	d = ap
	i = ao
	goto j
k:
	if C != 0 {
		aN = c
		W = C
		X = d
		Y = f
		Z = O
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = base.B2i32(D <= 0)
	if D <= 0 {
		aa = c
		K = D
		ab = d
		ac = f
		ad = ar
		goto G
	}
	as = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	E = as
	n = ar
	goto l
m:
	if E != 0 {
		aI = c
		aJ = E
		aK = d
		aL = f
		aM = n
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = base.B2i32(e == 0)
	if e == 0 {
		y = c
		z = bh
		p = e
		A = f
		B = n
		goto b
	}
	at = e & 3
	if at != 0 {
		y = c
		z = at
		p = e
		A = f
		B = n
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = base.B2i32(au&31 != 12)
	if au&31 != 12 {
		y = c
		z = bi
		p = e
		A = f
		B = n
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aw = av & -2
	P = aw
	F = e
	j = aw
	o = av
	goto n
o:
	G = P
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 27877520 {
		ay = G
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if Q != 0 {
		G = Q
		goto U
	}
	R = Q
	goto p
q:
	m.StepsLeft = b - 1
	Fn5139(m, j, 27877520)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		q = c
		r = R
		s = F
		t = j
		u = o
		v = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	az = F + 20
	if o&1 == 0 {
		goto V
	}
	g = az
W:
	aT = *(*int64)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	aU = *(*int64)(unsafe.Add(a, uint32(aA+32)))
	if aU == 0 {
		goto d
	}
	if aT == aU {
		goto d
	}
	af = aB
	ag = g
	N = 25220220
	ah = j
	ai = o
	goto c
V:
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	g = bo
	goto W
X:
	af = c
	ag = g
	N = 25292067
	ah = j
	ai = o
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	H = aB + 208
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(H)))
	if x == 0 {
		goto Z
	}
	if g != x {
		H = x + 12
		goto Y
	}
Z:
	aC = 0
	aD = base.B2i32(x == aC)
	if aD == aC {
		goto aa
	}
	aF = aD
	aG = x
ab:
	T = aF
	I = g
	U = aG
	V = H
	goto v
aa:
	S = g + 12
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aE
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	aF = aE
	aG = S
	goto ab
w:
	m.StepsLeft = b - 1
	Fn10155(m, I)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bq = m.G1
	if bq == aH {
		q = T
		r = I
		s = U
		t = j
		u = V
		v = aH
		goto a
	}
	goto x
z:
	m.G0 = i + 32
	m.StepsLeft = b
	return
B:
	bt = *(*int32)(unsafe.Add(a, _consts[92]))
	J = bt
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, J, 25217784, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		q = J
		r = W
		s = X
		t = Y
		u = Z
		v = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	goto I
J:
	bz = m.G1
	if bz == 2 {
		goto ac
	}
	ae = 25295299
	L = i
ad:
	bG = m.G1
	if bG == 2 {
		goto ae
	}
	aP = 0
af:
	bN = m.G1
	if bN == 0 {
		goto ag
	}
ah:
	bP = m.G1
	aR = 0
	if base.B2i32(bP == aR)|base.B2i32(aP == aR) != 0 {
		goto ai
	}
aj:
	bR = m.G1
	if bR == 0 {
		goto ak
	}
al:
	b1 = m.G1
	if b1 == 1 {
		q = aa
		r = K
		s = ab
		t = ac
		u = ad
		v = 3
		goto a
	}
	goto K
ac:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	bF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ae = bE
	L = bF
	goto ad
am:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ae
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = L
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	goto al
ae:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aP = bM
	goto af
ag:
	bO = m.G0
	aQ = bO - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = L
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5127(m, ae, L)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5140(m, p, 25171316)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = y
		r = z
		s = p
		t = A
		u = B
		v = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	b7 = *(*int32)(unsafe.Add(a, _consts[92]))
	aj = b7
	ak = i + 16
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25209015, ak)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		q = aj
		r = ak
		s = N
		t = ah
		u = ai
		v = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bZ, b0, b1, b2, b3, l, b4, b5, b6, b7, b8, I, ai, B, J int32
	var aM, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aN, Q, K, ci, R int32
	var cj, aO, aj, ck, aP, aQ, cl, cm, cn, co, cp, ak, cq, aR, cr, cs int32
	var ct, cu, cv, cw, cx, aS, cy, aT, cz, S, cA, aU, aV, cB, cC, d int32
	var cD, aW, aX, aY, cE, aZ, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN int32
	var cO, am, cP, an, cQ, a0, cR, a1, a2, ao, cS, a3, cT, cU, cV, cW int32
	var cX, ap, cY, a4, cZ, c0, c1, c2, c3, c4, c5, a5, c6, a6, c7, T int32
	var c8, a7, a8, c9, da, e, db, a9, ba, bb, dc, bc, dd, de, df, dg int32
	var dh, di, dj, aq, dk, dl, dm, ar, bd, dn, as, do, be, dp, bf, n int32
	var dq, U, dr, bg, bh, at, ds, bi, dt, du, dv, dw, dx, au, dy, bj int32
	var dz, dA, dB, dC, dD, dE, dF, bk, dG, bl, dH, V, dI, bm, bn, dJ int32
	var dK, f, dL, bo, bp, bq, dM, br, dN, dO, dP, dQ, dR, dS, dT, av int32
	var dU, dV, dW, aw, dX, ax, dY, bs, dZ, bt, C, d0, D, d1, bu, ay int32
	var bv, az, bw, W, X, d2, aA, d3, d4, d5, d6, d7, aB, d8, d9, ea int32
	var L, bx, by, eb, ec, ed, ee, ef, eg, eh, bz, ei, bA, ej, Y, Z int32
	var ek, bB, aC, el, em, o, en, aD, bC, eo, bD, bE, ep, eq, er, es int32
	var et, eu, aE, ev, ew, ex, bF, ey, aF, ez, c, p, eA, E, eB, eC int32
	var eD, eE, eF, aG, eG, F, eH, eI, bG, eJ, eK, bH, N, aa, ab, eL int32
	var eM, eN, q, r, s, t, eO, eP, eQ, eR, eS, eT, u, eU, eV, eW int32
	var bI, eX, eY, bJ, bK, bL, bM, aH, ac, bN, bO, ad, ae, aI, bP, bQ int64
	var af, aJ, eZ, e0, v, bR, bS, h, O, i, e1, e2, w, bT, bU, j int64
	var bV, aK, e3, bW, G, x, ag, P, e4, e5, y, bX, bY, k, aL, H int64
	var z, A int64
	ah = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	I = l0
	ai = l1
	B = l2
	bJ = bI
	bK = bI
	J = ah
	aM = ah
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	g = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = ai
	aH = bJ
	ac = bK
	K = aM
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	R = Q
	ad = aH
	ae = ac
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	aj = R
	af = ad
	aJ = ae
t:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
	an = aj
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	a0 = an
	O = af
	i = aJ
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	ao = a0
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	as = ao
B:
	do = m.G1
	if do == 0 {
		n = as
		G = O
		x = i
		goto h
	}
	be = as
	bV = O
	aK = i
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	bf = be
	bW = bV
E:
	n = bf
	G = bW
	x = aK
h:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	U = base.B2i32(G&1 == 0)
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	at = U
	P = G
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ax = at
K:
	dY = m.G1
	if dY == 0 {
		C = ax
		H = P
		goto i
	}
	bs = ax
	aL = P
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	bt = base.I32_wrap_i64(aL)
N:
	C = bt
	H = aL
i:
	d0 = m.G1
	if d0 != 0 {
		goto O
	}
	D = base.B2i32(n&C&1 == 0)
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	W = n
	X = C
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aF = W
T:
	ez = m.G1
	if ez == 0 {
		N = aF
		aa = X
		ab = D
		goto b
	}
	c = aF
	p = X
U:
	eA = m.G1
	if eA != 0 {
		goto V
	}
	E = base.B2i32(c == 0)
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	aG = c
aa:
	eG = m.G1
	if eG == 0 {
		N = aG
		aa = p
		ab = E
		goto b
	}
	F = aG
c:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	bH = F
ae:
	N = bH
	aa = p
	ab = E
b:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
d:
	eN = m.G1
	if eN == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l)+12))
	eY = *(*int64)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = b4
	ai = b8
	B = b5
	bJ = eX
	bK = eY
	J = b6
	aM = b7
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = t
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto n
o:
	ch = m.G0
	aN = ch - 16
	m.G0 = aN
	bL = *(*int64)(unsafe.Add(a, uint32(ai)))
	bM = bL & 1
	Q = base.B2i32(bM == 0)
	aH = bM
	ac = bL
	K = aN
	goto p
q:
	if Q != 0 {
		be = Q
		bV = aH
		aK = ac
		goto C
	}
	bN = 1
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(bO&bN == 0)
	ad = bO
	ae = ac >> (uint(bN) % 64)
	goto r
s:
	if R != 0 {
		a0 = R
		O = ad
		i = ae
		goto x
	}
	aI = ae + ad>>1
	bP = aI - -4611686018427387904
	aO = base.B2i32(bP < 0)
	if aO != 0 {
		aj = aO
		af = aI
		aJ = bP
		goto t
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = aI<<(uint(bQ)%64) | bQ
	goto d
u:
	aQ = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	v = af
	aR = aQ
	bR = 0
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aS = aQ
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	S = aR
	h = bR
an:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(aS == aU) != 0 {
		goto ao
	}
	d = S
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		q = aj
		r = B
		z = af
		A = aJ
		s = J
		t = 0
		goto a
	}
	an = am
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = eZ
	aR = cq
	bR = e0
	goto aj
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	am = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto al
am:
	if !(uint64(v+1073741824) <= 2147483647) {
		bS = v >> 63
		cz = *(*int32)(unsafe.Add(a, _consts[38]))
		S = cz
		h = bS ^ v - bS
		goto an
	}
	aT = 1
	am = base.I32_wrap_i64(v)<<(uint(aT)%32) | aT
	goto e
ao:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn4236(m, S, 2, aV)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		goto ar
	}
	d = cB
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&16384 != 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = h
	if 4294967296 <= uint64(h) {
		goto at
	}
	aZ = base.B2i32(base.I32_wrap_i64(h) != 0)
au:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
av:
	if v < 0 {
		goto aw
	}
ax:
	am = d
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ay
	}
	aX = 0
az:
	if 4294967296 <= uint64(h) {
		goto aA
	}
	aY = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&-16744449 | aY
	goto av
ay:
	aX = 32768
	goto az
aA:
	aY = 65536
	goto aB
at:
	aZ = 2
	goto au
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -8193
	goto ax
w:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an)
	goto d
y:
	a1 = base.B2i32(2147483647 < uint64(i+1073741824))
	if a1 != 0 {
		ao = a1
		goto z
	}
	a2 = 1
	n = base.I32_wrap_i64(i)<<(uint(a2)%32) | a2
	G = O
	x = i
	goto h
A:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	w = i
	a4 = a3
	bT = 0
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	a5 = a3
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	T = a4
	j = bT
aH:
	c8 = m.G1
	a7 = 0
	if base.B2i32(c8 == a7)|base.B2i32(a5 == a7) != 0 {
		goto aI
	}
	e = T
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = 1
	dn = m.G1
	if dn == bd {
		q = ao
		r = B
		z = O
		A = i
		s = J
		t = bd
		goto a
	}
	as = ar
	goto B
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	e2 = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = e1
	a4 = cY
	bT = e2
	goto aD
aL:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ar = 0
	goto f
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = c5
	goto aF
aG:
	if !(uint64(w+1073741824) <= 2147483647) {
		bU = w >> 63
		c7 = *(*int32)(unsafe.Add(a, _consts[38]))
		T = c7
		j = bU ^ w - bU
		goto aH
	}
	a6 = 1
	ar = base.I32_wrap_i64(w)<<(uint(a6)%32) | a6
	goto f
aI:
	a8 = 1
	m.StepsLeft = b - 1
	c9 = Fn4236(m, T, 2, a8)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a8 {
		goto aL
	}
	e = c9
	goto aJ
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9&16384 != 0 {
		goto aM
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = j
	if 4294967296 <= uint64(j) {
		goto aN
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bc
aP:
	if w < 0 {
		goto aQ
	}
aR:
	ar = e
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aS
	}
	ba = 0
aT:
	if 4294967296 <= uint64(j) {
		goto aU
	}
	bb = ba
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9&-16744449 | bb
	goto aP
aS:
	ba = 32768
	goto aT
aU:
	bb = 65536
	goto aV
aN:
	bc = 2
	goto aO
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd & -8193
	goto aR
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = base.I32_wrap_i64(aK)
	bW = e3
	goto E
F:
	U = B
	goto G
H:
	if U != 0 {
		bs = U
		aL = G
		goto L
	}
	ag = G >> 1
	bg = base.B2i32(2147483647 < uint64(ag+1073741824))
	if bg != 0 {
		at = bg
		P = ag
		goto I
	}
	bh = 1
	C = base.I32_wrap_i64(ag)<<(uint(bh)%32) | bh
	H = ag
	goto i
J:
	bi = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	y = P
	bj = bi
	bX = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bk = bi
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	V = bj
	k = bX
a1:
	dI = m.G1
	bm = 0
	if base.B2i32(dI == bm)|base.B2i32(bk == bm) != 0 {
		goto a2
	}
	f = V
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		q = n
		r = at
		z = P
		A = x
		s = J
		t = 2
		goto a
	}
	ax = aw
	goto K
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	e4 = *(*int64)(unsafe.Add(a, uint32(au)))
	e5 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = e4
	bj = dy
	bX = e5
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	aw = 0
	goto g
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bk = dF
	goto aZ
a0:
	if !(uint64(y+1073741824) <= 2147483647) {
		bY = y >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[38]))
		V = dH
		k = bY ^ y - bY
		goto a1
	}
	bl = 1
	aw = base.I32_wrap_i64(y)<<(uint(bl)%32) | bl
	goto g
a2:
	bn = 1
	m.StepsLeft = b - 1
	dJ = Fn4236(m, V, 2, bn)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bn {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = k
	if 4294967296 <= uint64(k) {
		goto a7
	}
	br = base.B2i32(base.I32_wrap_i64(k) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = br
a9:
	if y < 0 {
		goto ba
	}
bb:
	aw = f
	goto g
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bc
	}
	bp = 0
bd:
	if 4294967296 <= uint64(k) {
		goto be
	}
	bq = bp
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo&-16744449 | bq
	goto a9
bc:
	bp = 32768
	goto bd
be:
	bq = 65536
	goto bf
a7:
	br = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
M:
	bt = bs
	goto N
O:
	D = J
	goto P
Q:
	if D != 0 {
		c = n
		p = C
		goto U
	}
	bu = 1
	ay = n>>(uint(bu)%32) + C>>(uint(bu)%32)
	bv = 0
	az = base.B2i32(ay+1073741824 < bv)
	if az != bv {
		W = ay
		X = az
		goto R
	}
	bw = 1
	N = ay<<(uint(bw)%32) | bw
	aa = az
	ab = D
	goto b
S:
	aA = 0
	d3 = m.G1
	if d3 == 2 {
		goto bg
	}
	L = W
	bx = aA
	by = aA
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bz = aA
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	Y = bx
	Z = by
bl:
	ek = m.G1
	bB = 0
	if base.B2i32(ek == bB)|base.B2i32(bz == bB) != 0 {
		goto bm
	}
	o = Y
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		q = W
		r = X
		z = H
		A = x
		s = D
		t = 3
		goto a
	}
	aF = bF
	goto T
bg:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = d8
	bx = d9
	by = ea
	goto bh
bp:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bF = 0
	goto j
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = eh
	goto bj
bk:
	bA = L >> 31
	ej = *(*int32)(unsafe.Add(a, _consts[38]))
	Y = ej
	Z = bA ^ L - bA
	goto bl
bm:
	aC = 1
	m.StepsLeft = b - 1
	el = Fn4236(m, Y, aC, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aC {
		goto bp
	}
	o = el
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD&16384 != 0 {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = Z
	bD = aD
	bE = 1
br:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bE
	if L < 0 {
		goto bs
	}
bt:
	bF = o
	goto j
bq:
	bC = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = bC
	bE = Z
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(o))) = bD & -8193
	goto bt
V:
	E = D
	goto W
X:
	if E != 0 {
		F = c
		goto c
	}
	if c&3 != 0 {
		F = c
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 10 {
		F = c
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	eE = Fn4310(m, c, p)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = c
		r = p
		z = H
		A = x
		s = E
		t = 4
		goto a
	}
	aG = eE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	goto ac
ad:
	bG = 1
	m.StepsLeft = b - 1
	eJ = Fn10915(m, F, 43, bG, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bG {
		q = F
		r = p
		z = H
		A = x
		s = E
		t = 5
		goto a
	}
	bH = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn10409(m, I, N)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		q = N
		r = aa
		z = H
		A = x
		s = ab
		t = 6
		goto a
	}
	goto d
ag:
	m.G0 = K + 16
	goto ah
}
func Fn10424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bZ, b0, b1, b2, b3, l, b4, b5, b6, b7, b8, I, ai, B, J int32
	var aM, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aN, Q, K, ci, R int32
	var cj, aO, aj, ck, aP, aQ, cl, cm, cn, co, cp, ak, cq, aR, cr, cs int32
	var ct, cu, cv, cw, cx, aS, cy, aT, cz, S, cA, aU, aV, cB, cC, d int32
	var cD, aW, aX, aY, cE, aZ, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN int32
	var cO, am, cP, an, cQ, a0, cR, a1, a2, ao, cS, a3, cT, cU, cV, cW int32
	var cX, ap, cY, a4, cZ, c0, c1, c2, c3, c4, c5, a5, c6, a6, c7, T int32
	var c8, a7, a8, c9, da, e, db, a9, ba, bb, dc, bc, dd, de, df, dg int32
	var dh, di, dj, aq, dk, dl, dm, ar, bd, dn, as, do, be, dp, bf, n int32
	var dq, U, dr, bg, bh, at, ds, bi, dt, du, dv, dw, dx, au, dy, bj int32
	var dz, dA, dB, dC, dD, dE, dF, bk, dG, bl, dH, V, dI, bm, bn, dJ int32
	var dK, f, dL, bo, bp, bq, dM, br, dN, dO, dP, dQ, dR, dS, dT, av int32
	var dU, dV, dW, aw, dX, ax, dY, bs, dZ, bt, C, d0, D, d1, bu, ay int32
	var bv, az, bw, W, X, d2, aA, d3, d4, d5, d6, d7, aB, d8, d9, ea int32
	var L, bx, by, eb, ec, ed, ee, ef, eg, eh, bz, ei, bA, ej, Y, Z int32
	var ek, bB, aC, el, em, o, en, aD, bC, eo, bD, bE, ep, eq, er, es int32
	var et, eu, aE, ev, ew, ex, bF, ey, aF, ez, c, p, eA, E, eB, eC int32
	var eD, eE, eF, aG, eG, F, eH, eI, bG, eJ, eK, bH, N, aa, ab, eL int32
	var eM, eN, q, r, s, t, eO, eP, eQ, eR, eS, eT, u, eU, eV, eW int32
	var bI, eX, eY, bJ, bK, bL, bM, aH, ac, bN, bO, ad, ae, aI, bP, bQ int64
	var af, aJ, eZ, e0, v, bR, bS, h, O, i, e1, e2, w, bT, bU, j int64
	var bV, aK, e3, bW, G, x, ag, P, e4, e5, y, bX, bY, k, aL, H int64
	var z, A int64
	ah = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	I = l0
	ai = l1
	B = l2
	bJ = bI
	bK = bI
	J = ah
	aM = ah
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	g = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = ai
	aH = bJ
	ac = bK
	K = aM
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	R = Q
	ad = aH
	ae = ac
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	aj = R
	af = ad
	aJ = ae
t:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
	an = aj
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	a0 = an
	O = af
	i = aJ
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	ao = a0
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	as = ao
B:
	do = m.G1
	if do == 0 {
		n = as
		G = O
		x = i
		goto h
	}
	be = as
	bV = O
	aK = i
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	bf = be
	bW = bV
E:
	n = bf
	G = bW
	x = aK
h:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	U = base.B2i32(G&1 == 0)
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	at = U
	P = G
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ax = at
K:
	dY = m.G1
	if dY == 0 {
		C = ax
		H = P
		goto i
	}
	bs = ax
	aL = P
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	bt = base.I32_wrap_i64(aL)
N:
	C = bt
	H = aL
i:
	d0 = m.G1
	if d0 != 0 {
		goto O
	}
	D = base.B2i32(n&C&1 == 0)
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	W = n
	X = C
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aF = W
T:
	ez = m.G1
	if ez == 0 {
		N = aF
		aa = X
		ab = D
		goto b
	}
	c = aF
	p = X
U:
	eA = m.G1
	if eA != 0 {
		goto V
	}
	E = base.B2i32(c == 0)
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	aG = c
aa:
	eG = m.G1
	if eG == 0 {
		N = aG
		aa = p
		ab = E
		goto b
	}
	F = aG
c:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	bH = F
ae:
	N = bH
	aa = p
	ab = E
b:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
d:
	eN = m.G1
	if eN == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l)+12))
	eY = *(*int64)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = b4
	ai = b8
	B = b5
	bJ = eX
	bK = eY
	J = b6
	aM = b7
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = t
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto n
o:
	ch = m.G0
	aN = ch - 16
	m.G0 = aN
	bL = *(*int64)(unsafe.Add(a, uint32(ai)))
	bM = bL & 1
	Q = base.B2i32(bM == 0)
	aH = bM
	ac = bL
	K = aN
	goto p
q:
	if Q != 0 {
		be = Q
		bV = aH
		aK = ac
		goto C
	}
	bN = 1
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(bO&bN == 0)
	ad = bO
	ae = ac >> (uint(bN) % 64)
	goto r
s:
	if R != 0 {
		a0 = R
		O = ad
		i = ae
		goto x
	}
	aI = ae - ad>>1
	bP = aI - -4611686018427387904
	aO = base.B2i32(bP < 0)
	if aO != 0 {
		aj = aO
		af = aI
		aJ = bP
		goto t
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = aI<<(uint(bQ)%64) | bQ
	goto d
u:
	aQ = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	v = af
	aR = aQ
	bR = 0
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aS = aQ
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	S = aR
	h = bR
an:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(aS == aU) != 0 {
		goto ao
	}
	d = S
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		q = aj
		r = B
		z = af
		A = aJ
		s = J
		t = 0
		goto a
	}
	an = am
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = eZ
	aR = cq
	bR = e0
	goto aj
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	am = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto al
am:
	if !(uint64(v+1073741824) <= 2147483647) {
		bS = v >> 63
		cz = *(*int32)(unsafe.Add(a, _consts[38]))
		S = cz
		h = bS ^ v - bS
		goto an
	}
	aT = 1
	am = base.I32_wrap_i64(v)<<(uint(aT)%32) | aT
	goto e
ao:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn4236(m, S, 2, aV)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		goto ar
	}
	d = cB
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&16384 != 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = h
	if 4294967296 <= uint64(h) {
		goto at
	}
	aZ = base.B2i32(base.I32_wrap_i64(h) != 0)
au:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
av:
	if v < 0 {
		goto aw
	}
ax:
	am = d
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ay
	}
	aX = 0
az:
	if 4294967296 <= uint64(h) {
		goto aA
	}
	aY = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&-16744449 | aY
	goto av
ay:
	aX = 32768
	goto az
aA:
	aY = 65536
	goto aB
at:
	aZ = 2
	goto au
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -8193
	goto ax
w:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an)
	goto d
y:
	a1 = base.B2i32(2147483647 < uint64(i+1073741824))
	if a1 != 0 {
		ao = a1
		goto z
	}
	a2 = 1
	n = base.I32_wrap_i64(i)<<(uint(a2)%32) | a2
	G = O
	x = i
	goto h
A:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	w = i
	a4 = a3
	bT = 0
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	a5 = a3
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	T = a4
	j = bT
aH:
	c8 = m.G1
	a7 = 0
	if base.B2i32(c8 == a7)|base.B2i32(a5 == a7) != 0 {
		goto aI
	}
	e = T
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = 1
	dn = m.G1
	if dn == bd {
		q = ao
		r = B
		z = O
		A = i
		s = J
		t = bd
		goto a
	}
	as = ar
	goto B
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	e2 = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = e1
	a4 = cY
	bT = e2
	goto aD
aL:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ar = 0
	goto f
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = c5
	goto aF
aG:
	if !(uint64(w+1073741824) <= 2147483647) {
		bU = w >> 63
		c7 = *(*int32)(unsafe.Add(a, _consts[38]))
		T = c7
		j = bU ^ w - bU
		goto aH
	}
	a6 = 1
	ar = base.I32_wrap_i64(w)<<(uint(a6)%32) | a6
	goto f
aI:
	a8 = 1
	m.StepsLeft = b - 1
	c9 = Fn4236(m, T, 2, a8)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a8 {
		goto aL
	}
	e = c9
	goto aJ
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9&16384 != 0 {
		goto aM
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = j
	if 4294967296 <= uint64(j) {
		goto aN
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bc
aP:
	if w < 0 {
		goto aQ
	}
aR:
	ar = e
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aS
	}
	ba = 0
aT:
	if 4294967296 <= uint64(j) {
		goto aU
	}
	bb = ba
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9&-16744449 | bb
	goto aP
aS:
	ba = 32768
	goto aT
aU:
	bb = 65536
	goto aV
aN:
	bc = 2
	goto aO
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd & -8193
	goto aR
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = base.I32_wrap_i64(aK)
	bW = e3
	goto E
F:
	U = B
	goto G
H:
	if U != 0 {
		bs = U
		aL = G
		goto L
	}
	ag = G >> 1
	bg = base.B2i32(2147483647 < uint64(ag+1073741824))
	if bg != 0 {
		at = bg
		P = ag
		goto I
	}
	bh = 1
	C = base.I32_wrap_i64(ag)<<(uint(bh)%32) | bh
	H = ag
	goto i
J:
	bi = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	y = P
	bj = bi
	bX = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bk = bi
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	V = bj
	k = bX
a1:
	dI = m.G1
	bm = 0
	if base.B2i32(dI == bm)|base.B2i32(bk == bm) != 0 {
		goto a2
	}
	f = V
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		q = n
		r = at
		z = P
		A = x
		s = J
		t = 2
		goto a
	}
	ax = aw
	goto K
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	e4 = *(*int64)(unsafe.Add(a, uint32(au)))
	e5 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = e4
	bj = dy
	bX = e5
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	aw = 0
	goto g
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bk = dF
	goto aZ
a0:
	if !(uint64(y+1073741824) <= 2147483647) {
		bY = y >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[38]))
		V = dH
		k = bY ^ y - bY
		goto a1
	}
	bl = 1
	aw = base.I32_wrap_i64(y)<<(uint(bl)%32) | bl
	goto g
a2:
	bn = 1
	m.StepsLeft = b - 1
	dJ = Fn4236(m, V, 2, bn)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bn {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = k
	if 4294967296 <= uint64(k) {
		goto a7
	}
	br = base.B2i32(base.I32_wrap_i64(k) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = br
a9:
	if y < 0 {
		goto ba
	}
bb:
	aw = f
	goto g
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bc
	}
	bp = 0
bd:
	if 4294967296 <= uint64(k) {
		goto be
	}
	bq = bp
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo&-16744449 | bq
	goto a9
bc:
	bp = 32768
	goto bd
be:
	bq = 65536
	goto bf
a7:
	br = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
M:
	bt = bs
	goto N
O:
	D = J
	goto P
Q:
	if D != 0 {
		c = n
		p = C
		goto U
	}
	bu = 1
	ay = n>>(uint(bu)%32) - C>>(uint(bu)%32)
	bv = 0
	az = base.B2i32(ay+1073741824 < bv)
	if az != bv {
		W = ay
		X = az
		goto R
	}
	bw = 1
	N = ay<<(uint(bw)%32) | bw
	aa = az
	ab = D
	goto b
S:
	aA = 0
	d3 = m.G1
	if d3 == 2 {
		goto bg
	}
	L = W
	bx = aA
	by = aA
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bz = aA
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	Y = bx
	Z = by
bl:
	ek = m.G1
	bB = 0
	if base.B2i32(ek == bB)|base.B2i32(bz == bB) != 0 {
		goto bm
	}
	o = Y
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		q = W
		r = X
		z = H
		A = x
		s = D
		t = 3
		goto a
	}
	aF = bF
	goto T
bg:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = d8
	bx = d9
	by = ea
	goto bh
bp:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bF = 0
	goto j
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = eh
	goto bj
bk:
	bA = L >> 31
	ej = *(*int32)(unsafe.Add(a, _consts[38]))
	Y = ej
	Z = bA ^ L - bA
	goto bl
bm:
	aC = 1
	m.StepsLeft = b - 1
	el = Fn4236(m, Y, aC, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aC {
		goto bp
	}
	o = el
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD&16384 != 0 {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = Z
	bD = aD
	bE = 1
br:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bE
	if L < 0 {
		goto bs
	}
bt:
	bF = o
	goto j
bq:
	bC = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = bC
	bE = Z
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(o))) = bD & -8193
	goto bt
V:
	E = D
	goto W
X:
	if E != 0 {
		F = c
		goto c
	}
	if c&3 != 0 {
		F = c
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 10 {
		F = c
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	eE = Fn4315(m, c, p)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = c
		r = p
		z = H
		A = x
		s = E
		t = 4
		goto a
	}
	aG = eE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	goto ac
ad:
	bG = 1
	m.StepsLeft = b - 1
	eJ = Fn10915(m, F, 45, bG, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bG {
		q = F
		r = p
		z = H
		A = x
		s = E
		t = 5
		goto a
	}
	bH = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn10409(m, I, N)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		q = N
		r = aa
		z = H
		A = x
		s = ab
		t = 6
		goto a
	}
	goto d
ag:
	m.G0 = K + 16
	goto ah
}
func Fn10898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, c int32
	var t, g, i, H, u, v, w, ay, h, az, aA, aB, aC, aD, aE, aF int32
	var x, aG, I, aH, aI, aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, J, aW, aX, K, aY, aZ, a0, a1, a2, a3, L, a4, a5 int32
	var a6, a7, a8, N, a9, b, ba, y, bb, O, P, z, Q, bc, o, R int32
	var A, S, bd, B, be, T, bf, U, V, W, bg, X, Y, p, q, k int32
	var C, D, bh, E, F, bi, Z, bj, G, bk, aa, r, ab, bl, s, ac int32
	var bm, ad, l, bn, ae, af, ag, ah, ai, aj, ak, bo, bp, bq, br, bs int32
	var bt, f, bu, bv, bw int32
	j = 0
	al = m.G1
	if al == 2 {
		goto k
	}
	c = l0
	t = l1
	g = l2
	i = l3
	H = j
	u = j
	v = j
	w = j
l:
	ay = m.G1
	if ay != 0 {
		goto m
	}
	h = 10
n:
	az = m.G1
	if az == 2 {
		goto o
	}
	x = j
p:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(x == I) != 0 {
		goto q
	}
	b = t
r:
	ba = m.G1
	if ba != 0 {
		goto s
	}
	y = base.B2i32(b == 0)
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	p = i
	q = h
	k = y
	C = v
	D = w
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	F = q
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(x == 1) != 0 {
		goto y
	}
z:
	G = F
g:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	ad = G
B:
	l = ad
a:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 32
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aq
	t = ax
	g = ar
	i = as
	H = at
	u = au
	v = av
	w = aw
	goto l
h:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ak
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 32
	m.StepsLeft = d
	return 0
m:
	h = H
	goto n
o:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	x = aF
	goto p
q:
	aH = m.G1
	if aH == 2 {
		goto D
	}
	n = c
E:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto F
	}
	J = 0
G:
	if base.B2i32(aO == 0)|base.B2i32(J == 0) != 0 {
		goto H
	}
	K = n
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G1
	if a9 == 1 {
		ae = t
		af = i
		ag = h
		ah = u
		ai = v
		aj = w
		ak = 0
		goto h
	}
	b = N
	goto r
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = aN
	goto E
K:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + L
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = n
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + L
	N = 0
	goto i
F:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	J = aV
	goto G
H:
	m.StepsLeft = d - 1
	aW = Fn10710(m, n)
	a = m.M
	d = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto K
	}
	K = aW
	goto I
J:
	N = K
	goto i
s:
	y = u
	goto t
u:
	if y != 0 {
		l = h
		goto a
	}
	O = 0
	P = base.B2i32(c == O) | base.B2i32(c&3 != O)
	if P != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 != 26 {
		goto b
	}
	if z&127002 == 53274 {
		goto b
	}
	if z&131072 != 0 {
		goto L
	}
	Q = 1610612736
M:
	o = Q
N:
	R = b & 3
	if R != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A&31 != 26 {
		goto c
	}
	if A&127002 == 53274 {
		goto c
	}
	if A&131072 != 0 {
		goto O
	}
	S = 1610612736
P:
	B = S
Q:
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if be != o&-1945632769 {
		l = h
		goto a
	}
	T = int32(uint32(B)>>19) & 127
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bf+B&524287*20+17))))
	if uint32(U) < uint32(T) {
		goto R
	}
	V = U
S:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(V) <= uint32(W) {
		l = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = 524287
	Y = bg&X | o&2146959360
	if Y == X {
		l = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W<<2+b+12))) = g
	p = Y
	q = base.B2i32(g == 0)
	k = o
	C = P
	D = R
	goto v
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = bc
	goto N
L:
	Q = 1879048193
	goto M
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b+8)))
	B = bd
	goto Q
O:
	S = 1879048193
	goto P
R:
	V = T
	goto S
w:
	if q != 0 {
		G = q
		goto g
	}
	E = g & 3
	if E != 0 {
		G = E
		goto g
	}
	F = E
	goto x
y:
	m.StepsLeft = d - 1
	Fn5669(m, b, g)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bj = m.G1
	if bj == Z {
		ae = b
		af = p
		ag = F
		ah = k
		ai = C
		aj = D
		ak = Z
		goto h
	}
	goto z
A:
	if p == k {
		goto d
	}
	aa = p & 470286335
	if C != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 26 {
		goto e
	}
	if r&127002 == 53274 {
		goto e
	}
	if k&268435456 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r & -131078
j:
	if D != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&31 != 26 {
		goto f
	}
	if s&127002 == 53274 {
		goto f
	}
	if k&268435456 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -131078
d:
	ad = g
	goto B
e:
	ab = c + 8
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl&1677197312 | aa
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = r | 131072
	goto j
f:
	ac = b + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa | bm&1677197312
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = s | 131072
	goto d
C:
	m.StepsLeft = d
	return l
}
func Fn11308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, f, d, i int32
	var D, Y, k, aZ, a0, a1, a2, a3, a4, a5, l, a6, Z, aa, ab, ac int32
	var ad, g, E, F, n, G, a7, ae, af, a8, ag, ah, ai, aj, p, q int32
	var H, a9, ak, o, al, am, ba, I, bb, e, J, bc, K, an, ao, ap int32
	var r, aq, s, t, u, bd, be, ar, bf, bg, as, L, at, au, av, N int32
	var aw, ax, ay, O, bh, az, P, aA, v, w, bi, aB, bj, bk, Q, bl int32
	var x, R, S, bm, bn, aC, bo, T, bp, U, V, W, bq, aD, br, bs int32
	var bt, bu, bv, bw, bx, aE, by, bz, bA, bB, bC, bD, bE, aF, bF, bG int32
	var aG, aH, X, bH, aI, aJ, bI, bJ, bK, bL, bM, bN, bO, aK, bP, bQ int32
	var bR, bS, bT, bU, bV, y, aL, aM, bW, bX, bY, aN, bZ, z, A, B int32
	var C, b0, b1, b2, b3, b4, b5, j, b6, b7, b8 int32
	c = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	f = l0
	d = l1
	i = l2
	D = c
	Y = c
	k = c
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	l = c
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	g = c
	E = c
	F = c
	n = c
	G = Y
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	v = D
	w = k
l:
	bi = m.G1
	aB = 0
	if base.B2i32(bi == aB)|base.B2i32(l == aB) != 0 {
		goto m
	}
	Q = f
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	x = Q
	R = v
	S = w
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	T = x
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	U = T
	V = R
	W = S
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	y = U
	aL = V
	aM = W
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
	aN = y
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aT
	d = aY
	i = aU
	D = aV
	Y = aW
	k = aX
	goto f
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = C
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = b
	return 0
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto h
i:
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	ab = aa - Z
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ac
	E = ad & 8192
	F = ad
	n = aa
	G = ab
	goto j
k:
	if E == 0 {
		goto B
	}
	ag = 0
	ah = int32(uint32(F)>>15) & 127
	if ah == ag {
		al = ag
		goto C
	}
	ai = ah
	aj = g + 12
D:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2-4)))
	if q == p {
		o = p
		goto b
	}
	if q&3 != 0 {
		o = p
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H&8223 != 8200 {
		o = p
		goto b
	}
	if H&32768 != 0 {
		goto E
	}
	ak = int32(uint32(H)>>16) & 15
F:
	if ak != 0 {
		x = f
		R = D
		S = k
		goto p
	}
	o = 1
b:
	if E == 0 {
		am = o
		goto c
	}
	al = int32(uint32(F)>>15)&127 - o
C:
	e = al
	J = g + 12
G:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(i+20))) = uint8(bc)
	if uint32(d) <= uint32(n+e<<2+28) {
		U = f
		V = e
		W = k
		goto t
	}
	K = n - 8
	if e <= 0 {
		P = K
		goto d
	}
	an = e & 3
	ao = 0
	if 4 <= uint32(e) {
		goto H
	}
	au = K
	av = ao
I:
	N = J + av<<2
	aw = au
	ax = an
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 4
	O = aw + ay
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	az = ax - 1
	if az != 0 {
		N = N + ay
		aw = O
		ax = az
		goto J
	}
	P = O
d:
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(d+aA))) = P + aA
	v = e
	w = K
	goto l
c:
	ba = *(*int32)(unsafe.Add(a, uint32(g+12)))
	I = ba - am
	if 128 < I {
		y = f
		aL = I
		aM = k
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+20)))
	e = I
	J = bb
	goto G
B:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if af <= ae {
		am = ae
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ai = af
	aj = a8
	goto D
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ak = a9
	goto F
H:
	ap = 0
	r = ao
	aq = ap
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + n
	t = 4
	u = r + J
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(s-t))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(u+t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	ar = 8
	bf = *(*int32)(unsafe.Add(a, uint32(u+ar)))
	*(*int32)(unsafe.Add(a, uint32(s+t))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(s+ar))) = bg
	as = r + 16
	L = aq - t
	if ap-e&2147483644 != L {
		r = as
		aq = L
		goto K
	}
	at = as + n - 8
	if an == 0 {
		P = at
		goto d
	}
	au = at
	av = 0 - L
	goto I
m:
	m.StepsLeft = b - 1
	bj = Fn11370(m, f, d, i, v, G, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		z = f
		A = v
		B = w
		C = 0
		goto a
	}
	Q = bj
	goto n
o:
	m.StepsLeft = b
	return Q
q:
	m.StepsLeft = b - 1
	bn = Fn11309(m, x, d, i)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bo = m.G1
	if bo == aC {
		z = x
		A = R
		B = S
		C = aC
		goto a
	}
	T = bn
	goto r
s:
	m.StepsLeft = b
	return T
u:
	aD = 0
	br = m.G1
	if br == 2 {
		goto L
	}
	aE = aD
M:
	by = m.G1
	if by == 2 {
		goto N
	}
	aF = aD
O:
	bF = m.G1
	if bF == 0 {
		goto P
	}
	X = aE
Q:
	bH = m.G1
	aI = 0
	if base.B2i32(bH == aI)|base.B2i32(aF == aI) != 0 {
		goto R
	}
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
U:
	bU = m.G1
	if bU == 1 {
		z = U
		A = V
		B = W
		C = 2
		goto a
	}
	goto v
L:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aE = bx
	goto M
V:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aK
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = X
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aK
	goto U
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aF = bE
	goto O
P:
	bG = m.G0
	aG = bG - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	X = aH
	goto Q
R:
	aJ = 1
	m.StepsLeft = b - 1
	Fn10873(m, X, aJ)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == aJ {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	bX = Fn11309(m, y, d, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		z = y
		A = aL
		B = aM
		C = 3
		goto a
	}
	aN = bX
	goto z
A:
	m.StepsLeft = b
	return aN
}
func Fn11381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, a5, a6, e, k int32
	var d, f, ak, x, al, a7, a8, a9, ba, bb, bc, bd, n, be, bf, H int32
	var am, bg, g, h, an, bh, ao, bi, bj, bk, ap, bl, bm, aq, v, y int32
	var bn, w, bo, I, bp, bq, br, bs, bt, J, bu, bv, bw, c, ar, as int32
	var bx, by, bz, bA, bB, bC, bD, z, bE, at, K, i, bF, au, av, bG int32
	var L, N, aw, ax, O, P, bH, ay, bI, bJ, az, aA, bK, aB, aC, A int32
	var bL, bM, Q, bN, R, bO, bP, aD, aE, S, aF, bQ, B, T, U, bR int32
	var bS, bT, V, W, X, Y, bU, bV, bW, bX, bY, bZ, Z, b0, b1, b2 int32
	var aa, aG, b3, ab, b4, ac, aH, ad, aI, b5, aJ, aK, aL, b6, ae, aM int32
	var C, b7, aN, aO, aP, aQ, D, b8, b9, E, ca, cb, cc, af, cd, o int32
	var j, p, ce, cf, cg, ch, ci, cj, ag, ck, aR, ah, ai, cl, cm, F int32
	var cn, co, cp, aS, aT, aU, cq, cr, aj, cs, ct, cu, r, s, t, u int32
	var cv, cw, cx, cy, cz, cA, q, cB, cC, cD int32
	G = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	e = l0
	k = l1
	d = l2
	f = l3
	ak = l4
	x = l5
	al = G
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	n = G
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	g = ak
	h = al
	an = G
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
o:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(n == ap) != 0 {
		goto p
	}
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	v = g
	y = h
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	w = y
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	ab = v
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	aK = ab
	aL = w
y:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	aO = aK
	aP = aL
A:
	aQ = aO
	D = aP
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	E = aQ
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	af = e
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	o = af
	j = E
	p = D
b:
	ce = m.G1
	if ce == 0 {
		goto H
	}
I:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	ag = o
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	aR = ag
	ah = j
	ai = p
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	F = aR
O:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	aS = F
	aT = ah
	aU = ai
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	aj = aS
U:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 28
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = a0
	k = a6
	d = a1
	f = a2
	ak = a3
	x = a4
	al = a5
	goto i
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = u
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = t
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
	m.StepsLeft = b
	return 0
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = bd
	goto k
l:
	if f&1 != 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	H = bf
Z:
	am = 16
	bg = *(*int32)(unsafe.Add(a, uint32(d+am)))
	g = bg
	h = H
	an = H & am
	goto m
Y:
	H = int32(uint32(f)>>4) & 8191
	goto Z
n:
	if an != 0 {
		o = e
		j = g
		p = h
		goto b
	}
	switch g {
	case 0:
		goto c
	case 1:
		goto aa
	default:
	}
	ao = 65
	if h&ao != ao {
		goto f
	}
	if g == 2 {
		goto c
	}
f:
	if h&32 == 0 {
		o = e
		j = g
		p = h
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != g {
		o = e
		j = g
		p = h
		goto b
	}
c:
	goto o
aa:
	if h&65 == 0 {
		goto f
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn11293(m, k, d, f, -2)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		r = e
		s = g
		t = h
		u = 0
		goto a
	}
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d+24)))
	v = aq
	y = base.B2i32(aq == 0)
	goto s
t:
	if y != 0 {
		aK = v
		aL = y
		goto y
	}
	w = d + 12
	goto u
v:
	I = 0
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	c = v
	ar = I
	as = I
ac:
	bx = m.G1
	if bx == 2 {
		goto ad
	}
	z = I
ae:
	bE = m.G1
	if bE == 0 {
		goto af
	}
	K = ar
	i = as
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	O = K
	P = i
ai:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(z == ay) != 0 {
		goto aj
	}
ak:
	bJ = m.G1
	if bJ == 0 {
		goto al
	}
	az = O
	aA = P
am:
	bK = m.G1
	if bK != 0 {
		goto an
	}
	aB = c + 12
ao:
	aC = az
	A = aB
ap:
	bL = m.G1
	if bL == 0 {
		goto aq
	}
	Q = aC
ar:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(z == 1) != 0 {
		goto as
	}
	aD = c
at:
	aE = aD
	S = Q
	aF = A
au:
	bQ = m.G1
	if bQ == 0 {
		goto av
	}
	B = aE
	T = S
	U = aF
g:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(z == 2) != 0 {
		goto aw
	}
ax:
	bT = m.G1
	if bT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = 1
	b3 = m.G1
	if b3 == aG {
		r = e
		s = v
		t = w
		u = aG
		goto a
	}
	ab = aa
	goto w
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c = bu
	ar = bv
	as = bw
	goto ac
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Y
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aa = 0
	goto d
ad:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	z = bD
	goto ae
af:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	K = at & 8192
	i = at
	goto ag
ah:
	if K == 0 {
		goto az
	}
	L = i & 4161536
	if L != 0 {
		az = L
		aA = i
		goto am
	}
	N = L
aA:
	if c == 0 {
		B = c
		T = N
		U = i
		goto g
	}
	if i&2048|c&3 != 0 {
		B = c
		T = N
		U = i
		goto g
	}
	aw = 2
	ax = base.B2i32(i&16415 != 16389)
	if i&16415 != 16389 {
		aE = c
		S = aw
		aF = ax
		goto au
	}
	O = aw
	P = ax
	goto ai
az:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = base.B2i32(au == 0)
	if au == 0 {
		N = av
		goto aA
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = av
	A = bG
	goto ap
aj:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		V = c
		W = O
		X = P
		Y = 0
		goto e
	}
	goto ak
al:
	aa = 2
	goto d
an:
	aB = aA
	goto ao
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = bM
	goto ar
as:
	R = 1
	m.StepsLeft = b - 1
	bO = Fn4051(m, c, R)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == R {
		V = c
		W = Q
		X = A
		Y = R
		goto e
	}
	aD = bO
	goto at
av:
	aa = S
	goto d
aw:
	m.StepsLeft = b - 1
	Fn5243(m, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		V = B
		W = T
		X = U
		Y = 2
		goto e
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	ac = 4
	aH = k + ac
	ad = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = ad - ac
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	*(*int32)(unsafe.Add(a, uint32(aH))) = ad + ac
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aQ = aJ
	D = 1
	goto B
z:
	ae = 0
	aM = d + 16
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	if C <= ae {
		aR = e
		ah = C
		ai = ae
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = C - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(b7+(0-C)<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aN
	aO = aN
	aP = ae
	goto A
C:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+20))))
	E = D | b9<<6&64
	goto D
E:
	m.StepsLeft = b - 1
	cb = Fn11376(m, e, k, d, f, x, E)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = e
		s = E
		t = D
		u = 2
		goto a
	}
	af = cb
	goto F
G:
	m.StepsLeft = b
	return af
H:
	if j <= 0 {
		aS = o
		aT = j
		aU = p
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = j - 1
	cf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+(0-j)<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cg
	goto I
J:
	m.StepsLeft = b - 1
	ci = Fn11376(m, o, k, d, f, x, p)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = o
		s = j
		t = p
		u = 3
		goto a
	}
	ag = ci
	goto K
L:
	m.StepsLeft = b
	return ag
N:
	cm = *(*int32)(unsafe.Add(a, _consts[4]))
	F = cm
	goto O
P:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25235597, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = F
		s = ah
		t = ai
		u = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = cr
	goto U
V:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25235597, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = aj
		s = aT
		t = aU
		u = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11607(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, h, av, aw, H, i, n, I, q, J, j, k, bg, bh, bi int32
	var bj, bk, bl, bm, o, bn, bo, ax, r, e, bp, bq, ay, az, P, ai int32
	var s, br, K, aA, aj, ak, al, bs, aB, bt, bu, Q, R, bv, aC, bw int32
	var am, bx, by, S, l, bz, bA, bB, bC, bD, bE, bF, bG, T, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, aD, aE, bP, bQ, aF, bR, bS, bT, bU, bV int32
	var bW, aG, bX, bY, bZ, b0, b1, aH, aI, b2, g, b3, b4, U, b5, aJ int32
	var b6, b7, b8, b9, ca, V, cb, cc, cd, ce, an, ao, W, aK, cf, cg int32
	var ch, ci, cj, ck, cl, aL, cm, cn, L, ap, aq, co, aM, ar, cp, cq int32
	var aN, cr, cs, ct, cu, cv, cw, cx, X, cy, cz, cA, aO, cB, aP, cC int32
	var aQ, aR, aS, t, N, aT, p, aU, u, aV, cD, aW, cE, cF, aX, cG int32
	var cH, v, Y, w, cI, cJ, cK, as, cL, O, cM, aY, at, cN, cO, cP int32
	var aZ, au, cQ, Z, aa, ab, ac, ad, ae, af, ag, ah, cR, cS, cT, x int32
	var y, z, A, B, C, D, E, F, G, cU, cV, cW, cX, cY, cZ, f int32
	var c0, c1, c2 int32
	c = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	h = l0
	av = c
	aw = c
	H = c
	i = c
	n = c
	I = c
	q = c
	J = c
	j = c
	k = c
g:
	bg = m.G1
	if bg == 2 {
		goto h
	}
	o = c
i:
	bn = m.G1
	if bn == 0 {
		goto j
	}
	r = av
	e = aw
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	P = r
	ai = H
	s = I
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	ak = ai
	al = J
o:
	bs = m.G1
	aB = 0
	if base.B2i32(bs == aB)|base.B2i32(o == aB) != 0 {
		goto p
	}
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	Q = ak
	R = al
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	S = P
	l = q
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	g = n
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	U = S
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	aP = U
A:
	cC = m.G1
	if cC == 0 {
		goto B
	}
	aR = Q
	aS = s
	t = R
	N = j
C:
	aT = aP
	p = aR
	aU = i
	u = aS
	aV = k
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto E
	}
	v = aT
	Y = aU
	w = aV
F:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	as = Y
H:
	cL = m.G1
	if cL != 0 {
		goto I
	}
	O = base.B2i32(as == 0)
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	at = v
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
	aZ = at
N:
	au = aZ
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	Z = au
	aa = p
	ab = O
	ac = g
	ad = u
	ae = l
	af = t
	ag = N
	ah = w
b:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 5) != 0 {
		goto Q
	}
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 44
	a4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	be = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = a5
	av = bf
	aw = a6
	H = a7
	i = a8
	n = bb
	I = a9
	q = ba
	J = bc
	j = bd
	k = be
	goto g
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = G
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 44
	m.StepsLeft = b
	return 0
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	o = bm
	goto i
j:
	bo = m.G0
	ax = bo - 16
	m.G0 = ax
	r = base.B2i32(h == 0)
	e = ax
	goto k
l:
	if r != 0 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	if h&3 != 0 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq&31 != 12 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+16)))
	az = ay & -2
	P = az
	ai = az
	s = ay
	goto m
n:
	K = ai
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = base.B2i32(K == 27884612)
	if K == 27884612 {
		Q = K
		R = aA
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aj != 0 {
		K = aj
		goto T
	}
	ak = aj
	al = aA
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, P, 27884612)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		x = P
		y = ak
		z = i
		A = n
		B = s
		C = q
		D = al
		E = j
		F = k
		G = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aC = h + 20
	if s&1 == 0 {
		goto U
	}
	am = aC
V:
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	S = by << 1
	l = am
	goto u
U:
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	am = bw
	goto V
v:
	bA = m.G1
	if bA == 2 {
		goto W
	}
	T = S
X:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	aD = 0
Z:
	if base.B2i32(bH == 0)|base.B2i32(aD == 0) != 0 {
		goto aa
	}
	aF = T
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = 1
	b2 = m.G1
	if b2 == aI {
		x = S
		y = Q
		z = i
		A = n
		B = s
		C = l
		D = R
		E = j
		F = k
		G = aI
		goto a
	}
	g = aH
	goto w
W:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	T = bG
	goto X
ad:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aE
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + aG
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aG
	aH = 0
	goto c
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aD = bO
	goto Z
aa:
	aE = 0
	m.StepsLeft = b - 1
	bP = Fn4026(m, aE, T)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ad
	}
	aF = bP
	goto ab
ac:
	aH = aF
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	U = b4
	goto y
z:
	aJ = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	an = U
	ao = 5311
	W = g
	aK = aJ
af:
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	aL = aJ
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	ap = ao
	aq = aK
aj:
	co = m.G1
	aM = 0
	if base.B2i32(co == aM)|base.B2i32(aL == aM) != 0 {
		goto ak
	}
	aN = W
al:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = m.G1
	if cB == 1 {
		x = U
		y = Q
		z = i
		A = g
		B = s
		C = l
		D = R
		E = j
		F = k
		G = 2
		goto a
	}
	aP = aO
	goto A
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+12))
	an = cb
	ao = cc
	W = cd
	aK = ce
	goto af
an:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ar
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aq
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aO = 0
	goto d
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aL = cl
	goto ah
ai:
	cn = m.G0
	L = cn - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	ap = L + 8
	aq = L
	goto aj
ak:
	ar = 0
	m.StepsLeft = b - 1
	cp = Fn9484(m, an, 4482, ar, ap, ar)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto an
	}
	aN = cp
	goto al
am:
	m.G0 = aq + 16
	aO = aN
	goto d
B:
	aQ = 0
	aR = aQ
	aS = aQ
	t = g + 12
	N = g + 20
	goto C
E:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW&8192 == 0 {
		goto ao
	}
	if p < int32(uint32(aW)>>15)&127 {
		aX = t
		goto e
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return h
e:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	cH = *(*int32)(unsafe.Add(a, uint32(aX+u)))
	v = cH
	Y = cG
	w = e + 8
	goto F
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if cE <= p {
		goto ap
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	aX = cF
	goto e
G:
	m.StepsLeft = b - 1
	cJ = Fn9464(m, Y, v, w)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		x = v
		y = p
		z = Y
		A = g
		B = u
		C = l
		D = t
		E = N
		F = w
		G = 3
		goto a
	}
	as = cJ
	goto H
I:
	O = as
	goto J
K:
	if O != 0 {
		au = v
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	at = aY
	goto L
M:
	m.StepsLeft = b - 1
	cO = Fn11116(m, 2, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		x = at
		y = p
		z = O
		A = g
		B = u
		C = l
		D = t
		E = N
		F = w
		G = 4
		goto a
	}
	aZ = cO
	goto N
P:
	aT = au
	p = p + 2
	aU = O
	u = u + 8
	aV = w
	goto D
Q:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25223763)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = ae
		D = af
		E = ag
		F = ah
		G = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aX, aY, aZ, a0, a1, f, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var b, j, e, g, T, ak, al, z, A, bb, bc, bd, be, bf, bg, bh int32
	var p, bi, am, an, U, d, bj, ao, ap, bk, bl, q, bm, B, bn, bo int32
	var bp, C, D, E, F, bq, aq, br, V, W, G, H, bs, ar, bt, bu int32
	var r, bv, I, bw, bx, by, J, K, L, N, bz, bA, as, at, au, av int32
	var bB, aw, ax, ay, O, az, aA, X, bC, bD, aB, bE, aC, P, aD, aE int32
	var aF, bF, bG, bH, bI, aG, Y, aH, aI, bJ, aJ, aK, bK, Q, Z, aa int32
	var ab, aL, aM, bL, ac, bM, bN, bO, bP, bQ, k, bR, bS, bT, bU, bV int32
	var bW, bX, bY, R, ad, ae, af, ag, ah, ai, aN, bZ, b0, b1, b2, b3 int32
	var b4, b5, aO, b6, aP, n, aQ, b7, b8, aj, aR, aS, S, b9, aT, ca int32
	var cb, aU, h, cc, cd, ce, cf, cg, ch, ci, cj, l, ck, cl, cm, aV int32
	var cn, aW, co, s, t, u, v, w, x, y, cp, cq, cr, cs, ct, cu int32
	var i, cv, cw, cx int32
	var cy, cz, cA, cB int64
	o = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	b = l0
	j = l1
	e = l2
	g = l3
	T = o
	ak = o
	al = o
	z = o
	A = o
h:
	bb = m.G1
	if bb == 2 {
		goto i
	}
	p = o
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	U = ak
	d = al
l:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(p == ao) != 0 {
		goto m
	}
	q = T
n:
	bm = m.G1
	if bm != 0 {
		goto o
	}
	B = base.B2i32(q == 0)
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	C = q
	D = B
	E = z
	F = A
r:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	V = C
	W = D
	G = E
	H = F
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
	r = V
w:
	bv = m.G1
	if bv != 0 {
		goto x
	}
	I = base.B2i32(r == 0)
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	J = r
	K = I
	L = G
	N = H
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 3) != 0 {
		goto B
	}
C:
	as = J
	at = K
	au = L
	av = N
D:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	Q = b
	Z = e
	aa = as
	ab = at
	aL = au
	aM = av
F:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(p == 4) != 0 {
		goto G
	}
	aW = Q
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 36
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = a2
	j = ba
	e = a3
	g = a4
	T = a5
	ak = a6
	al = a7
	z = a8
	A = a9
	goto h
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = y
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 36
	m.StepsLeft = c
	return 0
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	p = bh
	goto j
k:
	am = m.G0
	an = am - 32
	m.G0 = an
	U = am
	d = an
	goto l
m:
	ap = 1
	m.StepsLeft = c - 1
	bk = Fn12159(m, b, j, ap)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == ap {
		s = b
		t = e
		u = T
		v = U
		w = z
		x = A
		y = 0
		goto a
	}
	q = bk
	goto n
o:
	B = U
	goto p
q:
	if B != 0 {
		V = q
		W = B
		G = z
		H = A
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bp
	D = b + 4
	E = bo
	F = b + 276
	goto r
s:
	m.StepsLeft = c - 1
	Fn11712(m, D, F, E, C, 295)
	a = m.M
	c = m.StepsLeft
	aq = 1
	br = m.G1
	if br == aq {
		s = b
		t = e
		u = C
		v = D
		w = E
		x = F
		y = aq
		goto a
	}
	goto t
v:
	ar = 1
	m.StepsLeft = c - 1
	bt = Fn12159(m, b, g, ar)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == ar {
		s = b
		t = e
		u = V
		v = W
		w = G
		x = H
		y = 2
		goto a
	}
	r = bt
	goto w
x:
	I = W
	goto y
z:
	if I != 0 {
		as = r
		at = I
		au = G
		av = H
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	J = by
	K = b + 4
	L = bx
	N = b + 276
	goto A
B:
	m.StepsLeft = c - 1
	Fn11712(m, K, N, L, J, 295)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		s = b
		t = e
		u = J
		v = K
		w = L
		x = N
		y = 3
		goto a
	}
	goto C
E:
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if ax == 161 {
		goto J
	}
	ay = 0
K:
	if ax == 48 {
		goto L
	}
	O = ay
M:
	if j == 0 {
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if az == 108 {
		goto b
	}
	if az != 83 {
		aB = O
		goto c
	}
b:
	if g == 0 {
		goto d
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aA == 108 {
		goto d
	}
	if aA != 83 {
		X = O
		goto N
	}
d:
	X = O | 2
N:
	if j != 0 {
		aB = X
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aC = X
	P = bC - bD
O:
	if g == 0 {
		goto P
	}
	aF = 8
	bF = *(*int32)(unsafe.Add(a, uint32(e+aF)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bI = *(*int32)(unsafe.Add(a, uint32(g+aF)))
	aG = bG
	Y = bF
	aH = bH + bI
Q:
	aI = b + 28
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH - P
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y - aK
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK - aG
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cz
	Q = bK
	Z = d + 8
	aa = aC
	ab = aJ
	aL = P
	aM = Y
	goto F
J:
	ay = aw
	goto K
L:
	O = aw
	goto M
c:
	bE = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aC = aB
	P = bE
	goto O
P:
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aG = aE
	Y = aD
	aH = aD - aE
	goto Q
G:
	ac = 0
	bM = m.G1
	if bM == 2 {
		goto R
	}
	R = Q
	ad = ab
	ae = aa
	af = Z
	ag = j
	ah = g
	ai = d
	aN = ac
S:
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	aO = ac
U:
	b6 = m.G1
	if b6 == 0 {
		goto V
	}
	n = aN
	aQ = ac
W:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
Y:
	b9 = m.G1
	aT = 0
	if base.B2i32(b9 == aT)|base.B2i32(aO == aT) != 0 {
		goto Z
	}
	aU = n
aa:
	h = aU
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		s = Q
		t = Z
		u = aa
		v = ab
		w = aL
		x = aM
		y = 4
		goto a
	}
	aW = aV
	goto H
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = bR
	ad = bY
	ae = bS
	af = bT
	ag = bU
	ah = bV
	ai = bW
	aN = bX
	goto S
ad:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 32
	aV = 0
	goto e
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aO = b5
	goto U
V:
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	n = aP
	aQ = base.B2i32(aP == 0)
	goto W
X:
	if aQ != 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aR = b8 - aj
	aS = n + aj
	S = (-12 - aS) & 3
	if uint32(aR) < uint32(S) {
		goto f
	}
	if !(uint32(aR-S) < 32) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = S + aj + 32
		h = S + (aS + 12)
		goto ab
	}
f:
	goto Y
Z:
	m.StepsLeft = c - 1
	ca = Fn11646(m, R, 32, 4)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ad
	}
	aU = ca
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ae)
	cd = 123
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cd)
	cA = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cB
	aV = h
	goto e
I:
	m.G0 = d + 32
	m.StepsLeft = c
	return aW
}
func Fn12082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bJ, bK, bL, bM, bN, d, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, g, k, aO, aj, ak, aP, al, am, an, ao, r, s, b0 int32
	var b1, b2, b3, b4, b5, b6, t, b7, b8, aQ, b9, c, E, ca, aR, cb int32
	var aS, aT, aU, aV, ap, aW, cc, cd, F, u, v, l, w, x, y, n int32
	var ce, aX, cf, cg, ch, G, ci, aq, h, z, aY, A, cj, aZ, ar, H int32
	var B, a0, as, a1, ck, a2, at, a3, a4, a5, I, C, a6, au, a7, cl int32
	var a8, a9, J, K, ba, bb, L, N, O, av, aw, ax, P, Q, R, cm int32
	var bc, cn, bd, ay, az, aA, aB, aC, aD, aE, aF, co, S, cp, be, aG int32
	var cq, cr, cs, ct, cu, o, cv, cw, cx, cy, cz, T, aH, aI, aJ, bf int32
	var cA, cB, cC, cD, cE, cF, cG, bg, cH, bh, i, bi, cI, cJ, aK, bj int32
	var bk, U, cK, bl, cL, cM, bm, j, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var p, cV, cW, cX, bn, cY, aL, cZ, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, c0, bz, c1, c2, c3, c4, c5, c6, c7, bA, c8, c9, da int32
	var db, dc, dd, de, bB, df, dg, q, aM, dh, bC, di, dj, dk, dl, dm int32
	var dn, do, dp, bD, dq, dr, ds, dt, du, dv, dw, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, dx, dy, dz, dA, dB, dC, e, dD, dE int32
	var dF int32
	var dG, ah, dH, D, dI, aN, bE, ai float64
	var dJ, bF, bG, dK, bH, bI, dL, dM, dN, dO int64
	_ = di
	f = 0
	bJ = m.G1
	if bJ == 2 {
		goto e
	}
	g = l0
	k = l1
	aO = f
	aj = f
	ak = f
	aP = f
	al = f
	am = f
	an = f
	ah = float64(0)
	ao = f
	r = f
	s = f
f:
	b0 = m.G1
	if b0 == 2 {
		goto g
	}
	t = f
h:
	b7 = m.G1
	if b7 == 0 {
		goto i
	}
	c = aO
	E = aP
j:
	ca = m.G1
	if ca == 0 {
		goto k
	}
	F = k
	u = aj
	v = ak
	l = E
	w = al
	x = am
	y = an
	n = ao
l:
	ce = m.G1
	aX = 0
	if base.B2i32(ce == aX)|base.B2i32(t == aX) != 0 {
		goto m
	}
	D = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	G = F
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	L = g
	N = G
	O = u
	av = v
	aw = w
	ax = x
	P = y
	Q = r
	R = s
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
t:
	bd = L
	ay = N
	az = O
	aA = av
	aB = aw
	aC = ax
	aD = P
	aE = Q
	aF = R
u:
	co = m.G1
	if co == 0 {
		goto v
	}
	S = bd
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(t == 2) != 0 {
		goto x
	}
	aL = S
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	bo = aL
	bp = ay
	bq = az
	br = aA
	bs = l
	bt = aB
	bu = aC
	bv = aD
	bE = D
	bw = n
	bx = aE
	by = aF
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(t == 3) != 0 {
		goto B
	}
C:
	dw = m.G1
	if dw == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 56
	bN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dG = *(*float64)(unsafe.Add(a, uint32(d)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bO
	k = bZ
	aO = bP
	aj = bQ
	ak = bR
	aP = bS
	al = bT
	am = bU
	an = bV
	ah = dG
	ao = bW
	r = bX
	s = bY
	goto f
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = ag
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ad
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = af
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 56
	m.StepsLeft = b
	return 0
g:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	t = b6
	goto h
i:
	b8 = m.G0
	aQ = b8 + -64
	m.G0 = aQ
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	c = aQ
	E = base.B2i32(b9 != 59)
	goto j
k:
	if E != 0 {
		bo = g
		bp = k
		bq = aj
		br = ak
		bs = E
		bt = al
		bu = am
		bv = an
		bE = ah
		bw = ao
		bx = r
		by = s
		goto A
	}
	aR = g + 28
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = k + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = k + 4
	ap = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aU - ap
	aW = g + 172
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap - cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ap
	u = aU
	v = aT
	l = aS
	w = aV
	x = c + 63
	y = aW
	n = cd
	goto l
m:
	m.StepsLeft = b - 1
	dH = Fn11976(m, F, u, x)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		V = g
		W = F
		X = u
		Y = v
		Z = l
		aa = w
		ab = x
		ac = y
		ai = ah
		ad = n
		ae = r
		af = s
		ag = 0
		goto a
	}
	D = dH
	goto n
o:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	G = base.B2i32(ch != 1)
	goto p
q:
	if G != 0 {
		bd = g
		ay = G
		az = u
		aA = v
		aB = w
		aC = x
		aD = y
		aE = r
		aF = s
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	z = aq - h
	aY = 20
	if uint32(z) < uint32(aY) {
		goto E
	}
	A = aY
F:
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == aq {
		goto G
	}
	ar = 0
	H = h
	B = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) < 8 {
		goto I
	}
	a0 = 8
	dJ = *(*int64)(unsafe.Add(a, uint32(H)))
	bF = dJ ^ base.I64_extend_i32_u(ar)*72340172838076673
	bG = -9187201950435737472
	if (72340172838076672-bF|bF)&bG == bG {
		H = H + a0
		B = B - a0
		goto H
	}
J:
	as = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = as + H
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if ck == ar {
		at = a1
		goto L
	}
	a2 = as + 1
	if B != a2 {
		as = a2
		goto K
	}
M:
	at = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	if at != 0 {
		goto N
	}
	a3 = A
O:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	if uint32(z) < 21 {
		J = ar
		K = 0
		goto b
	}
	a4 = 3
	a5 = 0
	I = 25348661
	C = a4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) < 8 {
		goto Q
	}
	a6 = 8
	dK = *(*int64)(unsafe.Add(a, uint32(I)))
	bH = dK ^ base.I64_extend_i32_u(a5)*72340172838076673
	bI = -9187201950435737472
	if (72340172838076672-bH|bH)&bI == bI {
		I = I + a6
		C = C - a6
		goto P
	}
R:
	au = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = au + I
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cl == a5 {
		a9 = a7
		goto T
	}
	a8 = au + 1
	if C != a8 {
		au = a8
		goto S
	}
U:
	a9 = 0
T:
	J = a4
	K = a9
b:
	ba = 25348661
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ba
	if K != 0 {
		goto V
	}
	bb = J
W:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bb
	dL = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM
	L = c + 24
	N = c + 16
	O = z
	av = A
	aw = J
	ax = aq
	P = h - cj
	Q = g + 264
	R = g + 4
	goto r
E:
	A = z
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	if 21 <= uint32(z) {
		goto X
	}
	aZ = 0
Y:
	J = aZ
	K = 0
	goto b
X:
	aZ = 3
	goto Y
I:
	if B == 0 {
		goto M
	}
	goto J
N:
	a3 = at - h
	goto O
Q:
	if C == 0 {
		goto U
	}
	goto R
V:
	bb = K - ba
	goto W
s:
	m.StepsLeft = b - 1
	Fn11721(m, R, Q, P, O, 315, L, N)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cn = m.G1
	if cn == bc {
		V = L
		W = N
		X = O
		Y = av
		Z = l
		aa = aw
		ab = ax
		ac = P
		ai = D
		ad = n
		ae = Q
		af = R
		ag = bc
		goto a
	}
	goto t
v:
	dN = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dN
	S = c + 8
	goto w
x:
	be = 2
	aG = 0
	cq = m.G1
	if cq == be {
		goto Z
	}
	T = n
	aH = l
	aI = be
	aJ = S
	aN = D
	bf = aG
aa:
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	bg = aG
ac:
	cH = m.G1
	if cH == 0 {
		goto ad
	}
	i = bf
	bi = aG
ae:
	cI = m.G1
	if cI == 0 {
		goto af
	}
ag:
	cK = m.G1
	bl = 0
	if base.B2i32(cK == bl)|base.B2i32(bg == bl) != 0 {
		goto ah
	}
	bm = i
ai:
	j = bm
aj:
	cN = m.G1
	if cN == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cY = m.G1
	if cY == 1 {
		V = S
		W = ay
		X = az
		Y = aA
		Z = l
		aa = aB
		ab = aC
		ac = aD
		ai = D
		ad = n
		ae = aE
		af = aF
		ag = 2
		goto a
	}
	aL = bn
	goto y
Z:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 28
	cu = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dI = *(*float64)(unsafe.Add(a, uint32(o)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = cv
	aH = cz
	aI = cw
	aJ = cx
	aN = dI
	bf = cy
	goto aa
al:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aJ
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = i
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 28
	bn = 0
	goto c
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	bg = cG
	goto ac
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	i = bh
	bi = base.B2i32(bh == 0)
	goto ae
af:
	if bi != 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bj = cJ - aK
	bk = i + aK
	U = (-12 - bk) & 7
	if uint32(bj) < uint32(U) {
		goto d
	}
	if !(uint32(bj-U) < 24) {
		*(*int32)(unsafe.Add(a, uint32(i+8))) = U + aK + 24
		j = U + (bk + 12)
		goto aj
	}
d:
	goto ag
ah:
	m.StepsLeft = b - 1
	cL = Fn11646(m, T, 24, 8)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto al
	}
	bm = cL
	goto ai
ak:
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aH
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aI)
	cO = 55
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cO)
	dO = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dO
	bn = j
	goto c
z:
	m.G0 = c - -64
	m.StepsLeft = b
	return aL
B:
	bz = 0
	c1 = m.G1
	if c1 == 2 {
		goto am
	}
	bA = bz
an:
	c8 = m.G1
	if c8 == 2 {
		goto ao
	}
	bB = bz
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
	aM = bA
ar:
	dh = m.G1
	bC = 0
	if base.B2i32(dh == bC)|base.B2i32(bB == bC) != 0 {
		goto as
	}
at:
	dk = m.G1
	if dk == 0 {
		goto au
	}
av:
	dv = m.G1
	if dv == 1 {
		V = bo
		W = bp
		X = bq
		Y = br
		Z = bs
		aa = bt
		ab = bu
		ac = bv
		ai = bE
		ad = bw
		ae = bx
		af = by
		ag = 3
		goto a
	}
	goto C
am:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bA = c7
	goto an
aw:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bD
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aM
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bD
	goto av
ao:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bB = de
	goto ap
aq:
	dg = m.G0
	q = dg - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4213
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25259808
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(q))) = 25308296
	aM = q
	goto ar
as:
	m.StepsLeft = b - 1
	di = Fn12706(m, 28487072, 25402882, aM)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bl, bm, bn, bo, bp, f, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, d, c, aK, B, ah, aL, aM, l, x, n, bA, bB, bC, bD, bE int32
	var bF, bG, C, bH, bI, aN, bJ, bK, D, o, k, bL, aO, E, p, bM int32
	var aP, bN, F, bO, bP, G, H, q, bQ, bR, aQ, I, bS, bT, bU, J int32
	var ai, K, L, aj, N, bV, aR, bW, y, r, s, t, u, v, bX, O int32
	var bY, bZ, b0, P, Q, R, S, b1, aS, b2, aT, aU, aV, aW, b3, aX int32
	var b4, aY, aZ, a0, ak, al, z, am, an, ao, b5, T, b6, a1, a2, ap int32
	var b7, a3, b8, b9, ca, cb, cc, cd, ce, a4, cf, cg, ch, ci, cj, ck int32
	var cl, a5, cm, cn, A, aq, co, a6, cp, cq, cr, cs, ct, cu, cv, cw int32
	var a7, cx, cy, cz, cA, cB, cC, cD, ar, cE, a8, cF, a9, cG, as, cH int32
	var cI, cJ, ba, at, U, au, av, aw, ax, ay, az, cK, aA, cL, cM, cN int32
	var cO, cP, g, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, V, aB, aC int32
	var aD, aE, aF, aG, aH, aI, bb, c0, c1, c2, c3, c4, c5, c6, bc, c7 int32
	var bd, w, be, c8, c9, aJ, bf, bg, W, da, bh, db, dc, bi, e, dd int32
	var de, df, dg, dh, di, dj, dk, h, dl, dm, dn, bj, do, bk, dp, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, dq, dr, ds, dt, du, dv, i int32
	var dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE int64
	_ = cp
	j = 0
	bl = m.G1
	if bl == 2 {
		goto f
	}
	d = l0
	c = l1
	aK = j
	B = j
	ah = j
	aL = j
	aM = j
	l = j
	x = j
	n = j
g:
	bA = m.G1
	if bA == 2 {
		goto h
	}
	C = j
i:
	bH = m.G1
	if bH == 0 {
		goto j
	}
	D = aK
	o = aL
	k = aM
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	E = D
	p = ah
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	J = E
	ai = B
	K = p
	L = l
	aj = x
	N = n
o:
	bV = m.G1
	aR = 0
	if base.B2i32(bV == aR)|base.B2i32(C == aR) != 0 {
		goto p
	}
q:
	y = J
	r = ai
	s = K
	t = L
	u = aj
	v = N
a:
	bX = m.G1
	if bX != 0 {
		goto r
	}
	O = base.B2i32(o == 0)
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	P = O
	Q = s
	R = t
	S = v
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
w:
	aT = P
	aU = Q
	aV = R
	aW = S
x:
	b3 = m.G1
	if b3 == 0 {
		goto y
	}
	aY = aT
	aZ = o
z:
	a0 = aY
	ak = r
	al = aU
	z = aZ
	am = aV
	an = u
	ao = aW
A:
	b5 = m.G1
	if b5 != 0 {
		goto B
	}
	T = base.B2i32(z == 0)
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	ap = T
E:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(C == 2) != 0 {
		goto F
	}
G:
	cD = m.G1
	if cD == 0 {
		goto H
	}
	ar = ap
c:
	cE = m.G1
	if cE == 0 {
		goto I
	}
	at = d
	U = c
	au = ar
	av = ak
	aw = al
	ax = am
	ay = an
	az = ao
J:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(C == 3) != 0 {
		goto K
	}
	bk = U
L:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 40
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	by = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d = bq
	c = br
	aK = bs
	B = bz
	ah = bt
	aL = bu
	aM = bv
	l = bw
	x = bx
	n = by
	goto g
b:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ag
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aa
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 40
	m.StepsLeft = b
	return 0
h:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	C = bG
	goto i
j:
	bI = m.G0
	aN = bI - 32
	m.G0 = aN
	bJ = *(*int32)(unsafe.Add(a, uint32(c+68)))
	bK = *(*int32)(unsafe.Add(a, uint32(d+472)))
	D = base.B2i32(uint32(bK) < 2)
	o = bJ
	k = aN
	goto k
l:
	if D != 0 {
		a0 = D
		ak = B
		al = ah
		z = o
		am = l
		an = x
		ao = n
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+48)))
	E = base.B2i32(aO == 0)
	p = aO
	goto m
n:
	if E != 0 {
		y = E
		r = B
		s = p
		t = l
		u = x
		v = n
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	bN = base.B2i32(aP&8 == 0)
	if aP&8 == 0 {
		y = bN
		r = B
		s = p
		t = l
		u = x
		v = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bO = base.B2i32(F == 0)
	if F == 0 {
		y = bO
		r = F
		s = p
		t = l
		u = x
		v = n
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p+20)))
	G = F
	H = bP
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	bQ = base.B2i32(q == 0)
	if q == 0 {
		y = bQ
		r = G
		s = H
		t = l
		u = q
		v = n
		goto a
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bR == 91 {
		bT = *(*int32)(unsafe.Add(a, uint32(q+8)))
		bU = *(*int32)(unsafe.Add(a, uint32(q+12)))
		J = bU
		ai = G
		K = bT
		L = d + 276
		aj = q
		N = d + 4
		goto o
	}
	aQ = H + 4
	I = G - 1
	bS = base.B2i32(I == 0)
	if I == 0 {
		y = bS
		r = I
		s = aQ
		t = l
		u = q
		v = n
		goto a
	}
	G = I
	H = aQ
	goto N
p:
	m.StepsLeft = b - 1
	Fn11712(m, N, L, K, J, 286)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		X = d
		Y = c
		Z = J
		aa = ai
		ab = K
		ac = o
		ad = L
		ae = aj
		af = N
		ag = 0
		goto b
	}
	goto q
r:
	O = y
	goto s
t:
	if O != 0 {
		aT = O
		aU = s
		aV = t
		aW = v
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	P = b0
	Q = bZ
	R = d + 276
	S = d + 4
	goto u
v:
	m.StepsLeft = b - 1
	Fn11712(m, S, R, Q, P, 285)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b2 = m.G1
	if b2 == aS {
		X = d
		Y = c
		Z = P
		aa = r
		ab = Q
		ac = o
		ad = R
		ae = u
		af = S
		ag = aS
		goto b
	}
	goto w
y:
	aX = c + 68
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = b4
	goto z
B:
	T = a0
	goto C
D:
	if T != 0 {
		ar = T
		goto c
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	a2 = base.B2i32(a1 == 12)
	if a1 == 12 {
		ar = a2
		goto c
	}
	ap = a2
	goto E
F:
	a3 = 0
	b8 = m.G1
	if b8 == 2 {
		goto O
	}
	a4 = a3
P:
	cf = m.G1
	if cf == 2 {
		goto Q
	}
	a5 = a3
R:
	cm = m.G1
	if cm == 0 {
		goto S
	}
	aq = a4
T:
	co = m.G1
	a6 = 0
	if base.B2i32(co == a6)|base.B2i32(a5 == a6) != 0 {
		goto U
	}
V:
	cr = m.G1
	if cr == 0 {
		goto W
	}
X:
	cC = m.G1
	if cC == 1 {
		X = d
		Y = c
		Z = ap
		aa = ak
		ab = al
		ac = z
		ad = am
		ae = an
		af = ao
		ag = 2
		goto b
	}
	goto G
O:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	a4 = ce
	goto P
Y:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + a7
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aq
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + a7
	goto X
Q:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	a5 = cl
	goto R
S:
	cn = m.G0
	A = cn - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 3559
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 25259752
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(A))) = 25363693
	aq = A
	goto T
U:
	m.StepsLeft = b - 1
	cp = Fn12706(m, 28487072, 25402882, aq)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto Y
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a8 = d + 28
	cF = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cF + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	cG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	as = 16
	cH = *(*int32)(unsafe.Add(a, uint32(c+as)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = 8
	dz = *(*int64)(unsafe.Add(a, uint32(c+ba)))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(c+52)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dB
	at = cJ
	U = k + ba
	au = k + as
	av = cH
	aw = a9
	ax = k + 24
	ay = cG
	az = cI | as
	goto J
K:
	aA = 0
	cL = m.G1
	if cL == 2 {
		goto Z
	}
	V = at
	aB = aw
	aC = az
	aD = ax
	aE = av
	aF = au
	aG = ay
	aH = U
	aI = z
	bb = aA
aa:
	c0 = m.G1
	if c0 == 2 {
		goto ab
	}
	bc = aA
ac:
	c7 = m.G1
	if c7 == 0 {
		goto ad
	}
	w = bb
	be = aA
ae:
	c8 = m.G1
	if c8 == 0 {
		goto af
	}
ag:
	da = m.G1
	bh = 0
	if base.B2i32(da == bh)|base.B2i32(bc == bh) != 0 {
		goto ah
	}
	bi = w
ai:
	e = bi
aj:
	dd = m.G1
	if dd == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	do = m.G1
	if do == 1 {
		X = at
		Y = U
		Z = au
		aa = av
		ab = aw
		ac = z
		ad = ax
		ae = ay
		af = az
		ag = 3
		goto b
	}
	bk = bj
	goto L
Z:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 40
	cP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = cQ
	aB = cZ
	aC = cR
	aD = cS
	aE = cT
	aF = cU
	aG = cV
	aH = cW
	aI = cX
	bb = cY
	goto aa
al:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = w
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 40
	bj = 0
	goto d
ab:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bc = c6
	goto ac
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	w = bd
	be = base.B2i32(bd == 0)
	goto ae
af:
	if be != 0 {
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bf = c9 - aJ
	bg = w + aJ
	W = (-12 - bg) & 3
	if uint32(bf) < uint32(W) {
		goto e
	}
	if !(uint32(bf-W) < 44) {
		*(*int32)(unsafe.Add(a, uint32(w+8))) = W + aJ + 44
		e = W + (bg + 12)
		goto aj
	}
e:
	goto ag
ah:
	m.StepsLeft = b - 1
	db = Fn11646(m, V, 44, 4)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto al
	}
	bi = db
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aB
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(aC)
	de = 76
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(de)
	dC = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dE
	bj = e
	goto d
M:
	m.G0 = k + 32
	m.StepsLeft = b
	return bk
}
func Fn12328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a5, a6, a7, a8, a9, e, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, f, d, G, g, C, av, aw, H, I, J, bk, bl, bm, bn, bo int32
	var bp, bq, i, br, bs, ax, bt, K, c, bu, ay, bv, bw, L, bx, Z int32
	var by, bz, bA, bB, bC, aa, bD, bE, bF, D, az, aA, bG, bH, bI, bJ int32
	var bK, bL, bM, aB, bN, bO, bP, ab, ac, bQ, aC, aD, bR, bS, aE, bT int32
	var bU, bV, bW, bX, bY, bZ, ad, b0, b1, b2, aF, aG, b3, j, b4, aH int32
	var b5, b6, b7, b8, N, v, k, b9, O, ca, P, cb, cc, cd, ce, cf int32
	var cg, ae, ch, ci, cj, Q, af, ag, ck, cl, cm, cn, co, cp, cq, cr int32
	var aI, aJ, cs, ct, aK, cu, cv, cw, cx, cy, cz, cA, ah, cB, cC, cD int32
	var aL, cE, R, cF, cG, cH, ai, cI, E, cJ, aj, aM, ak, cK, cL, cM int32
	var aN, w, al, cN, cO, aO, S, z, cP, aP, cQ, cR, cS, cT, cU, T int32
	var cV, cW, cX, cY, U, am, an, aQ, cZ, c0, c1, c2, c3, c4, c5, aR int32
	var c6, c7, ao, c8, aS, c9, da, aT, db, dc, dd, de, df, dg, dh, V int32
	var di, dj, dk, aU, dl, A, dm, dn, aV, aW, do, dp, dq, dr, aX, ds int32
	var aY, dt, F, ap, du, dv, dw, dx, dy, dz, aq, dA, dB, dC, W, ar int32
	var as, dD, dE, dF, dG, dH, dI, dJ, dK, aZ, a0, dL, dM, a1, dN, dO int32
	var dP, dQ, dR, dS, dT, at, dU, dV, dW, a2, dX, X, dY, dZ, a3, a4 int32
	var d0, d1, d2, d3, l, n, o, p, q, r, s, t, d4, d5, d6, d7 int32
	var d8, d9, h, ea, eb, ec int32
	var ed, x, au, Y, B, u int64
	_, _ = dp, d1
	y = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	f = l0
	d = l1
	G = l2
	g = l3
	C = l4
	av = y
	aw = y
	H = y
	I = y
	J = y
	x = 0
h:
	bk = m.G1
	if bk == 2 {
		goto i
	}
	i = y
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	K = av
	c = aw
l:
	bu = m.G1
	ay = 0
	if base.B2i32(bu == ay)|base.B2i32(i == ay) != 0 {
		goto m
	}
	L = K
n:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	j = I
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	N = L
	v = H
	k = J
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	P = N
t:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	R = P
v:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 3) != 0 {
		goto w
	}
	ai = R
x:
	cI = m.G1
	if cI == 0 {
		w = ai
		al = v
		B = x
		goto b
	}
	E = ai
y:
	cJ = m.G1
	if cJ == 0 {
		goto z
	}
	ak = v
	Y = x
A:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	aN = E
C:
	w = aN
	al = ak
	B = Y
b:
	cN = m.G1
	if cN == 0 {
		goto D
	}
	S = d
	z = al
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 5) != 0 {
		goto F
	}
	A = S
G:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto H
	}
	aV = base.B2i32(C == 0)
I:
	if aV != 0 {
		goto J
	}
	aW = 1
K:
	if aW != 0 {
		goto L
	}
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	F = f
	ap = g
O:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 7) != 0 {
		goto P
	}
	X = A
Q:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto R
	}
	a3 = base.B2i32(C == 0)
S:
	if a3 != 0 {
		goto T
	}
	a4 = 1
U:
	if a4 != 0 {
		goto V
	}
W:
	d3 = m.G1
	if d3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 48
	a9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ed = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ba
	d = bj
	G = bb
	g = bc
	C = bd
	av = be
	aw = bf
	H = bg
	I = bh
	J = bi
	x = ed
	goto h
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = t
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = u
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 48
	m.StepsLeft = b
	return 0
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	i = bq
	goto j
k:
	bs = m.G0
	ax = bs - 32
	m.G0 = ax
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bt
	c = ax
	goto l
m:
	m.StepsLeft = b - 1
	bv = Fn12325(m, K)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		l = f
		n = d
		o = g
		p = K
		q = H
		r = I
		s = J
		u = x
		t = 0
		goto a
	}
	L = bv
	goto n
o:
	Z = 0
	by = m.G1
	if by == 2 {
		goto Y
	}
	D = L
	az = Z
	aA = Z
Z:
	bG = m.G1
	if bG == 2 {
		goto aa
	}
	aB = Z
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	ab = az
	ac = aA
ad:
	bQ = m.G1
	aC = 0
	if base.B2i32(bQ == aC)|base.B2i32(aB == aC) != 0 {
		goto ae
	}
	aE = D
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = 1
	b3 = m.G1
	if b3 == aG {
		l = f
		n = d
		o = g
		p = L
		q = H
		r = I
		s = J
		u = x
		t = aG
		goto a
	}
	j = aF
	goto p
Y:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	bE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	D = bD
	az = bF
	aA = bE
	goto Z
ah:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aD
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aF = 0
	goto c
aa:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aB = bM
	goto ab
ac:
	m.StepsLeft = b - 1
	bO = Fn12754(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bP = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	ab = bO
	ac = bP
	goto ad
ae:
	aD = 0
	m.StepsLeft = b - 1
	bR = Fn10026(m, D, ab, ac, aD)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ah
	}
	aE = bR
	goto af
ag:
	aF = aE
	goto c
q:
	aH = d + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f+172)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	N = b7 - b8
	v = b5 - b6
	k = base.B2i32(C == 0)
	goto r
s:
	if k != 0 {
		E = N
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N<<(uint(O)%32) | O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v<<(uint(O)%32) | O
	ca = *(*int32)(unsafe.Add(a, _consts[93]))
	P = ca
	goto t
u:
	cc = m.G1
	if cc == 2 {
		goto ai
	}
	Q = 3
	af = c
	ag = P
aj:
	ck = m.G1
	cl = m.G1
	if cl == 2 {
		goto ak
	}
	aI = 0
al:
	if base.B2i32(ck == 0)|base.B2i32(aI == 0) != 0 {
		goto am
	}
	aK = Q
an:
	cu = m.G1
	if cu == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		l = f
		n = d
		o = g
		p = P
		q = v
		r = j
		s = k
		u = x
		t = 2
		goto a
	}
	R = aL
	goto v
ai:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	Q = ch
	af = ci
	ag = cj
	goto aj
ap:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aJ
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = Q
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aL = 0
	goto d
ak:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aI = cr
	goto al
am:
	aJ = 0
	m.StepsLeft = b - 1
	cs = Fn7689(m, Q, af, ag, aJ)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto ap
	}
	aK = cs
	goto an
ao:
	aL = aK
	goto d
w:
	m.StepsLeft = b - 1
	cG = Fn7679(m, R)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		l = f
		n = d
		o = g
		p = R
		q = v
		r = j
		s = k
		u = x
		t = 3
		goto a
	}
	ai = cG
	goto x
z:
	au = base.I64_extend_i32_u(E) | base.I64_extend_i32_u(v)<<32
	aj = base.B2i32(1073741823 < uint64(au))
	if aj != 0 {
		ak = aj
		Y = au
		goto A
	}
	aM = 1
	w = E<<(uint(aM)%32) | aM
	al = aj
	B = au
	goto b
B:
	m.StepsLeft = b - 1
	cL = Fn4279(m, Y)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		l = f
		n = d
		o = g
		p = E
		q = ak
		r = j
		s = k
		u = Y
		t = 4
		goto a
	}
	aN = cL
	goto C
D:
	cO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	S = cO - aO
	z = aO
	goto E
F:
	aP = 0
	cQ = m.G1
	if cQ == 2 {
		goto aq
	}
	U = z
	am = S
	an = G
	aQ = aP
ar:
	cZ = m.G1
	if cZ == 2 {
		goto as
	}
	aR = aP
at:
	c6 = m.G1
	if c6 == 0 {
		goto au
	}
	ao = aQ
av:
	c8 = m.G1
	aS = 0
	if base.B2i32(c8 == aS)|base.B2i32(aR == aS) != 0 {
		goto aw
	}
	aT = U
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		l = f
		n = S
		o = g
		p = w
		q = z
		r = j
		s = k
		u = B
		t = 5
		goto a
	}
	A = aU
	goto G
aq:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	cW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cV
	am = cW
	an = cX
	aQ = cY
	goto ar
az:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ao
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	aU = 0
	goto e
as:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aR = c5
	goto at
au:
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = c7
	goto av
aw:
	m.StepsLeft = b - 1
	c9 = Fn9554(m, ao, U, am, an)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto az
	}
	aT = c9
	goto ax
ay:
	aU = aT
	goto e
H:
	aV = G
	goto I
J:
	aW = dm
	goto K
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 6) != 0 {
		goto aA
	}
aB:
	goto M
aA:
	m.StepsLeft = b - 1
	dp = Fn7679(m, A)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		l = f
		n = A
		o = g
		p = w
		q = z
		r = j
		s = k
		u = B
		t = 6
		goto a
	}
	goto aB
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	aX = Fn10035(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	ds = *(*int32)(unsafe.Add(a, uint32(f+44)))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ds<<(uint(aY)%32) | aY
	dt = *(*int32)(unsafe.Add(a, _consts[94]))
	F = dt
	ap = aX
	goto O
P:
	dv = m.G1
	if dv == 2 {
		goto aC
	}
	W = 5
	ar = c
	as = F
aD:
	dD = m.G1
	dE = m.G1
	if dE == 2 {
		goto aE
	}
	aZ = 0
aF:
	if base.B2i32(dD == 0)|base.B2i32(aZ == 0) != 0 {
		goto aG
	}
	a1 = W
aH:
	dN = m.G1
	if dN == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dX = m.G1
	if dX == 1 {
		l = F
		n = A
		o = ap
		p = w
		q = z
		r = j
		s = k
		u = B
		t = 7
		goto a
	}
	X = a2
	goto Q
aC:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	W = dA
	ar = dB
	as = dC
	goto aD
aJ:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(at))) = W
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	a2 = 0
	goto f
aE:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aZ = dK
	goto aF
aG:
	a0 = 0
	m.StepsLeft = b - 1
	dL = Fn7689(m, W, ar, as, a0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aJ
	}
	a1 = dL
	goto aH
aI:
	a2 = a1
	goto f
R:
	a3 = F
	goto S
T:
	a4 = dY
	goto U
V:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(i == 8) != 0 {
		goto aK
	}
aL:
	goto W
aK:
	m.StepsLeft = b - 1
	d1 = Fn7679(m, X)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		l = F
		n = X
		o = ap
		p = w
		q = z
		r = j
		s = k
		u = B
		t = 8
		goto a
	}
	goto aL
X:
	m.G0 = c + 32
	m.StepsLeft = b
	return X
}
func Fn12361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cp, cq, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, cA, s, t int32
	var c, f, aS, ah, aT, cB, cC, cD, cE, cF, cG, cH, h, cI, cJ, aU int32
	var d, K, cK, aV, cL, cM, aW, ai, aX, cN, cO, aY, e, L, cP, cQ int32
	var aZ, aj, cR, cS, cT, cU, cV, a0, cW, cX, w, a1, cY, cZ, c0, c1 int32
	var c2, c3, c4, ak, c5, a2, N, a3, c6, O, c7, a4, c8, c9, al, da int32
	var A, a5, db, dc, am, dd, de, a6, df, a7, dg, a8, a9, ba, dh, di int32
	var dj, dk, dl, dm, bb, dn, do, dp, an, dq, P, dr, bc, B, i, ds int32
	var dt, Q, R, du, dv, bd, dw, C, dx, dy, D, dz, dA, S, dB, dC int32
	var dD, dE, dF, T, dG, dH, dI, dJ, k, E, be, bf, dK, dL, dM, dN int32
	var dO, dP, dQ, ao, dR, dS, bg, dT, bh, dU, bi, U, g, bj, dV, F int32
	var dW, bk, dX, dY, ap, dZ, d0, bl, aq, d1, bm, bn, d2, d3, ar, d4 int32
	var bo, d5, d6, bp, bq, br, bs, d7, d8, d9, ea, eb, ec, V, ed, ee int32
	var ef, bt, eg, as, eh, ei, W, j, ej, ek, el, at, em, bu, x, y int32
	var en, G, eo, bv, bw, ep, au, bx, eq, by, er, es, bz, bA, bB, et int32
	var eu, X, ev, ew, ex, ey, ez, eA, bC, eB, eC, Y, av, eD, eE, eF int32
	var eG, eH, eI, eJ, aw, eK, bD, eL, eM, ax, eN, bE, eO, eP, bF, bG int32
	var eQ, eR, eS, eT, eU, eV, bH, eW, eX, eY, eZ, e0, ay, e1, bI, bJ int32
	var e2, az, bK, e3, bL, e4, e5, bM, bN, bO, e6, e7, e8, e9, fa, fb int32
	var fc, bP, fd, fe, Z, aA, ff, fg, fh, fi, fj, fk, fl, aB, fm, bQ int32
	var fn, fo, aC, fp, bR, fq, fr, bS, bT, fs, ft, fu, fv, fw, fx, bU int32
	var fy, fz, fA, fB, fC, bV, fD, bW, bX, fE, aD, bY, fF, bZ, fG, fH int32
	var b0, b1, b2, fI, fJ, fK, aa, fL, fM, fN, aE, fO, b3, aF, aG, aH int32
	var fP, b4, b5, fQ, aI, b6, fR, b7, fS, fT, b8, b9, ca, fU, fV, ab int32
	var fW, aJ, fX, fY, fZ, f0, f1, cb, f2, f3, H, cc, f4, f5, f6, f7 int32
	var f8, f9, ga, aK, gb, gc, cd, I, ce, gd, ge, cf, gf, gg, gh, gi int32
	var aL, gj, cg, gk, gl, ch, ci, gm, gn, gp, gq, gr, gs, cj, gt, gu int32
	var gv, gw, gx, J, ac, ad, ae, af, gy, ck, gz, gA, gB, gC, gD, aM int32
	var gE, gF, gG, ag, aN, aO, gH, gI, gJ, gK, gL, gM, gN, aP, gO, cl int32
	var gP, gQ, aQ, gR, cm, gS, gT, cn, co, gU, gV, gW, gX, gY, gZ, aR int32
	var g0, g1, g2, g3, g4, l, n, o, p, q, r, g5, g6, g7, g8, g9 int32
	var ha, v, hb, hc, hd int32
	z = 0
	cp = m.G1
	if cp == 2 {
		goto n
	}
	s = l0
	t = l1
	c = l2
	f = l3
	aS = z
	ah = z
	aT = z
o:
	cB = m.G1
	if cB == 2 {
		goto p
	}
	h = z
q:
	cI = m.G1
	if cI == 0 {
		goto r
	}
	d = aS
	K = aT
s:
	cK = m.G1
	if cK == 0 {
		goto t
	}
	aY = z
	e = ah
	L = K
u:
	cP = m.G1
	if aY&base.B2i32(cP == 0) != 0 {
		B = s
		i = L
		goto d
	}
	cQ = m.G1
	aZ = 0
	if base.B2i32(cQ == aZ)|base.B2i32(h == aZ) != 0 {
		goto v
	}
	P = L
w:
	dr = m.G1
	if dr == 0 {
		goto x
	}
	B = s
	i = P
d:
	ds = m.G1
	if ds == 0 {
		goto y
	}
	Q = B
	R = t
z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	C = Q
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	D = R
D:
	dz = m.G1
	if dz == 0 {
		goto E
	}
F:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	as = C
H:
	eh = m.G1
	if eh == 0 {
		goto I
	}
	W = as
	j = D
J:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	at = W
L:
	em = m.G1
	if em == 0 {
		goto M
	}
	x = f
	y = i
N:
	en = m.G1
	if en == 0 {
		goto O
	}
	G = at
P:
	eo = m.G1
	if eo == 0 {
		goto Q
	}
	X = G
R:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	e0 = m.G1
	if e0 == 0 {
		goto U
	}
	ay = X
V:
	e1 = m.G1
	if e1 == 0 {
		goto W
	}
X:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	fC = m.G1
	if fC == 0 {
		goto aa
	}
	bV = ay
ab:
	fD = m.G1
	if fD == 0 {
		goto ac
	}
	aa = bV
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	fN = m.G1
	if fN == 0 {
		goto ag
	}
	aE = aa
ah:
	fO = m.G1
	if fO == 0 {
		goto ai
	}
	b3 = aE
	aF = j
	aG = x
	aH = y
aj:
	fP = m.G1
	if fP == 0 {
		goto ak
	}
	ab = b3
al:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 7) != 0 {
		goto am
	}
an:
	gx = m.G1
	if gx == 0 {
		goto ao
	}
	J = ab
	ac = aF
	ad = aG
	ae = e
	af = aH
b:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
aq:
	g4 = m.G1
	if g4 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 28
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+24))
	s = cu
	t = cv
	c = cw
	f = cx
	aS = cy
	ah = cA
	aT = cz
	goto o
a:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = r
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 28
	m.StepsLeft = b
	return 0
p:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	h = cH
	goto q
r:
	cJ = m.G0
	aU = cJ - 16
	m.G0 = aU
	d = aU
	K = base.B2i32(s <= 0)
	goto s
t:
	if K != 0 {
		J = s
		ac = t
		ad = f
		ae = ah
		af = K
		goto b
	}
	aV = 2
	cL = *(*int32)(unsafe.Add(a, uint32(s<<(uint(aV)%32)+t-4)))
	cM = m.G0
	aW = 16
	ai = cM - aW
	m.G0 = ai
	m.StepsLeft = b - 1
	aX = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aX
	cN = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	cO = Fn10861(m, cN)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aW
	aY = base.B2i32(cO == 0)
	e = cL
	L = aV
	goto u
v:
	aj = 0
	cR = m.G1
	if cR == 2 {
		goto as
	}
	w = e
	a1 = aj
at:
	cY = m.G1
	if cY == 2 {
		goto au
	}
	ak = aj
av:
	c5 = m.G1
	if c5 == 0 {
		goto aw
	}
	N = a1
	a3 = aj
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
	O = N
az:
	c7 = m.G1
	a4 = 0
	if base.B2i32(c7 == a4)|base.B2i32(ak == a4) != 0 {
		goto aA
	}
	al = w
aB:
	da = m.G1
	if da == 0 {
		goto aC
	}
	A = al
	a5 = O
aD:
	db = m.G1
	if db == 0 {
		goto aE
	}
	am = a5
aF:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(ak == 1) != 0 {
		goto aG
	}
	a7 = A
aH:
	dg = m.G1
	if dg == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dq = m.G1
	if dq == 1 {
		l = s
		n = t
		o = f
		p = e
		q = L
		r = 0
		goto a
	}
	P = an
	goto w
as:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(a0)))
	cX = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	w = cW
	a1 = cX
	goto at
e:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = ba
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	an = 0
	goto c
au:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ak = c4
	goto av
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	N = a2
	a3 = a2 & 32768
	goto ax
ay:
	if a3 != 0 {
		A = w
		a5 = N
		goto aD
	}
	O = int32(uint32(N)>>16) & 15
	goto az
aA:
	m.StepsLeft = b - 1
	c8 = Fn6033(m, w, O)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		a8 = w
		a9 = O
		ba = 0
		goto e
	}
	al = c8
	goto aB
aC:
	an = al
	goto c
aE:
	dc = *(*int32)(unsafe.Add(a, uint32(A+28)))
	am = dc
	goto aF
aG:
	m.StepsLeft = b - 1
	de = Fn6033(m, A, am)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	df = m.G1
	if df == a6 {
		a8 = A
		a9 = am
		ba = a6
		goto e
	}
	a7 = de
	goto aH
aI:
	an = a7
	goto c
x:
	bc = s - 1
	if bc != 0 {
		B = bc
		i = P
		goto d
	}
	J = 0
	ac = t
	ad = f
	ae = e
	af = P
	goto b
y:
	if B != 1 {
		J = B
		ac = t
		ad = f
		ae = e
		af = i
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = dt
	R = d + 12
	goto z
A:
	m.StepsLeft = b - 1
	dv = Fn5315(m, 5362, Q, R)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dw = m.G1
	if dw == bd {
		l = Q
		n = R
		o = f
		p = e
		q = i
		r = bd
		goto a
	}
	C = dv
	goto B
C:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = dy
	goto D
E:
	if D != 0 {
		b3 = C
		aF = D
		aG = f
		aH = i
		goto aj
	}
	goto F
G:
	S = 0
	dB = m.G1
	if dB == 2 {
		goto aJ
	}
	k = c
	E = C
	be = S
	bf = S
aK:
	dK = m.G1
	if dK == 2 {
		goto aL
	}
	ao = S
aM:
	dR = m.G1
	if dR == 0 {
		goto aN
	}
	U = be
	g = bf
	bj = S
aO:
	dV = m.G1
	if dV == 0 {
		goto aP
	}
	F = E
aQ:
	dW = m.G1
	bk = 0
	if base.B2i32(dW == bk)|base.B2i32(ao == bk) != 0 {
		goto aR
	}
	ap = U
aS:
	dZ = m.G1
	if dZ == 0 {
		goto aT
	}
aU:
	bl = F
	aq = ap
aV:
	d1 = m.G1
	if d1 == 0 {
		goto aW
	}
	bm = bl
	bn = aq
aX:
	d2 = m.G1
	if d2 == 0 {
		goto aY
	}
	ar = k
aZ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ao == 1) != 0 {
		goto a0
	}
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eg = m.G1
	if eg == 1 {
		l = C
		n = D
		o = f
		p = e
		q = i
		r = 2
		goto a
	}
	as = bt
	goto H
aJ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	dH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	k = dG
	E = dH
	be = dJ
	bf = dI
	goto aK
g:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bs
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = br
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bt = 0
	goto f
aL:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	ao = dQ
	goto aM
aN:
	dS = m.G0
	bg = dS - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	Fn11911(m, k, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dT = Fn11915(m, k, 27881796, 3)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		goto h
	}
	bh = int32(*(*int8)(unsafe.Add(a, _consts[95])))
	if 51 <= bh {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn11917(m, k)
	a = m.M
	b = m.StepsLeft
h:
	bi = 2
	U = bi
	g = bg
	bj = base.B2i32(E != bi)
	goto aO
i:
	m.StepsLeft = b - 1
	Fn11918(m, k)
	a = m.M
	b = m.StepsLeft
	goto h
a3:
	if bh != 51 {
		goto i
	}
	dU = int32(*(*int8)(unsafe.Add(a, _consts[96])))
	if 50 < dU {
		goto i
	}
	goto a4
aP:
	if base.B2i32(bj == 0)&base.B2i32(i == 2) != 0 {
		bl = E
		aq = U
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	F = g + 4
	goto aQ
aR:
	m.StepsLeft = b - 1
	dX = Fn5315(m, 5363, F, g)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bp = k
		bq = F
		br = U
		bs = 0
		goto g
	}
	ap = dX
	goto aS
aT:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if d0 != 0 {
		bm = F
		bn = ap
		goto aX
	}
	goto aU
aW:
	m.G0 = g + 16
	bt = aq
	goto f
aY:
	m.StepsLeft = b - 1
	Fn11905(m, k)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = d3
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5307(m, ar)
	a = m.M
	b = m.StepsLeft
	bo = 1
	d5 = m.G1
	if d5 == bo {
		bp = ar
		bq = bm
		br = bn
		bs = bo
		goto g
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	ei = *(*int32)(unsafe.Add(a, uint32(c+8)))
	W = d + 8
	j = ei
	goto J
K:
	m.StepsLeft = b - 1
	ek = Fn12302(m, j, W)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		l = W
		n = j
		o = f
		p = e
		q = i
		r = 3
		goto a
	}
	at = ek
	goto L
M:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = base.B2i32(bu == 0)
	y = bu
	goto N
O:
	if x != 0 {
		aE = at
		goto ah
	}
	G = y - 1
	goto P
Q:
	switch G {
	case 0:
	case 1:
		ay = G
		goto V
	default:
		bV = G
		goto ab
	}
	bv = 0
	bw = c + 32
	ep = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ep != 0 {
		goto a5
	}
	bB = 0
a6:
	et = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, et, bB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	X = eu
	goto R
a5:
	au = bv
	bx = bv
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+36)))
	by = eq + au
	er = *(*int32)(unsafe.Add(a, uint32(by+4)))
	es = *(*int32)(unsafe.Add(a, uint32(by)))
	m.StepsLeft = b - 1
	Fn5863(m, er, es<<3)
	a = m.M
	b = m.StepsLeft
	bz = bx + 1
	bA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(bz) < uint32(bA) {
		au = au + 12
		bx = bz
		goto a7
	}
	bB = bA * 12
	goto a6
S:
	ew = m.G1
	if ew == 2 {
		goto a8
	}
	Y = X
	av = j
a9:
	eD = m.G1
	if eD == 2 {
		goto ba
	}
	aw = 0
bb:
	eK = m.G1
	bD = 0
	if base.B2i32(eK == bD)|base.B2i32(aw == bD) != 0 {
		goto bc
	}
	ax = Y
bd:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aw == 1) != 0 {
		goto be
	}
bf:
	eP = m.G1
	if eP == 0 {
		goto bg
	}
bh:
	eZ = m.G1
	if eZ == 1 {
		l = X
		n = j
		o = x
		p = e
		q = y
		r = 4
		goto a
	}
	goto T
a8:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(bC)))
	eC = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	Y = eB
	av = eC
	goto a9
j:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bG
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = av
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	goto bh
ba:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aw = eJ
	goto bb
bc:
	m.StepsLeft = b - 1
	eL = Fn5225(m, Y, av)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bF = Y
		bG = 0
		goto j
	}
	ax = eL
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5273(m, ax)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eO = m.G1
	if eO == bE {
		bF = ax
		bG = bE
		goto j
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bI = 0
	bJ = c + 32
	e2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if e2 != 0 {
		goto bi
	}
	bO = 0
bj:
	e6 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, e6, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	goto X
bi:
	az = bI
	bK = bI
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bL = e3 + az
	e4 = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.StepsLeft = b - 1
	Fn5863(m, e4, e5<<3)
	a = m.M
	b = m.StepsLeft
	bM = bK + 1
	bN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(bM) < uint32(bN) {
		az = az + 12
		bK = bM
		goto bk
	}
	bO = bN * 12
	goto bj
Y:
	e8 = m.G1
	if e8 == 2 {
		goto bl
	}
	Z = 31
	aA = j
bm:
	ff = m.G1
	if ff == 2 {
		goto bn
	}
	aB = 0
bo:
	fm = m.G1
	bQ = 0
	if base.B2i32(fm == bQ)|base.B2i32(aB == bQ) != 0 {
		goto bp
	}
	aC = Z
bq:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aB == 1) != 0 {
		goto br
	}
bs:
	fr = m.G1
	if fr == 0 {
		goto bt
	}
bu:
	fB = m.G1
	if fB == 1 {
		l = ay
		n = j
		o = x
		p = e
		q = y
		r = 5
		goto a
	}
	goto Z
bl:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 8
	fc = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bP)))
	fe = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Z = fd
	aA = fe
	goto bm
k:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = bT
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = aA
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	goto bu
bn:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aB = fl
	goto bo
bp:
	m.StepsLeft = b - 1
	fn = Fn5225(m, Z, aA)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bS = Z
		bT = 0
		goto k
	}
	aC = fn
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5273(m, aC)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fq = m.G1
	if fq == bR {
		bS = aC
		bT = bR
		goto k
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bW = 0
	bX = c + 32
	fE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if fE != 0 {
		goto bv
	}
	b2 = 0
bw:
	fI = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, fI, b2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ
	fK = *(*int32)(unsafe.Add(a, _consts[57]))
	aa = fK
	goto ad
bv:
	aD = bW
	bY = bW
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bZ = fF + aD
	fG = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	fH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.StepsLeft = b - 1
	Fn5863(m, fG, fH<<3)
	a = m.M
	b = m.StepsLeft
	b0 = bY + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if uint32(b0) < uint32(b1) {
		aD = aD + 12
		bY = b0
		goto bx
	}
	b2 = b1 * 12
	goto bw
ae:
	m.StepsLeft = b - 1
	Fn5099(m, aa, 25206958, d)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		l = aa
		n = j
		o = x
		p = e
		q = y
		r = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.G0 = d + 16
	m.StepsLeft = b
	return aE
ak:
	b4 = 0
	b5 = c + 32
	fQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if fQ != 0 {
		goto by
	}
	ca = 0
bz:
	fU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, fU, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	fV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = fV
	goto al
by:
	aI = b4
	b6 = b4
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c+36)))
	b7 = fR + aI
	fS = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	fT = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	Fn5863(m, fS, fT<<3)
	a = m.M
	b = m.StepsLeft
	b8 = b6 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(b8) < uint32(b9) {
		aI = aI + 12
		b6 = b8
		goto bA
	}
	ca = b9 * 12
	goto bz
am:
	aJ = 0
	fX = m.G1
	if fX == 2 {
		goto bB
	}
	H = ab
	cc = aJ
bC:
	f4 = m.G1
	if f4 == 2 {
		goto bD
	}
	aK = aJ
bE:
	gb = m.G1
	if gb == 0 {
		goto bF
	}
	I = cc
	ce = aJ
bG:
	gd = m.G1
	if gd == 0 {
		goto bH
	}
bI:
	ge = m.G1
	cf = 0
	if base.B2i32(ge == cf)|base.B2i32(aK == cf) != 0 {
		goto bJ
	}
bK:
	gg = m.G1
	if gg == 0 {
		goto bL
	}
bM:
	gh = m.G1
	if gh == 0 {
		goto bN
	}
	aL = I
bO:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(aK == 1) != 0 {
		goto bP
	}
bQ:
	gl = m.G1
	if gl == 0 {
		goto bR
	}
bS:
	gw = m.G1
	if gw == 1 {
		l = ab
		n = aF
		o = aG
		p = e
		q = aH
		r = 7
		goto a
	}
	goto an
bB:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	H = f2
	cc = f3
	goto bC
l:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = ci
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = H
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ch
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 8
	goto bS
bD:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	aK = ga
	goto bE
bF:
	gc = m.G0
	cd = gc - 16
	m.G0 = cd
	I = cd
	ce = base.B2i32(4294967287 < uint32(H-9))
	goto bG
bH:
	if ce != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, I)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		ch = I
		ci = 0
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	gi = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	aL = gi
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5308(m, aL, H)
	a = m.M
	b = m.StepsLeft
	cg = 1
	gk = m.G1
	if gk == cg {
		ch = aL
		ci = cg
		goto l
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ck = 1
	gz = m.G1
	if gz == 2 {
		goto bT
	}
	ag = J
	aN = ck
	aO = ck
bU:
	gH = m.G1
	if gH == 2 {
		goto bV
	}
	aP = 0
bW:
	gO = m.G1
	cl = 0
	if base.B2i32(gO == cl)|base.B2i32(aP == cl) != 0 {
		goto bX
	}
	aQ = ag
bY:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(aP == 1) != 0 {
		goto bZ
	}
b0:
	gT = m.G1
	if gT == 0 {
		goto b1
	}
b2:
	g3 = m.G1
	if g3 == 1 {
		l = J
		n = ac
		o = ad
		p = ae
		q = af
		r = 8
		goto a
	}
	goto aq
bT:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aM)))
	gF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ag = gE
	aN = gF
	aO = gG
	goto bU
m:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = co
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cn
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aO
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 12
	goto b2
bV:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	aP = gN
	goto bW
bX:
	m.StepsLeft = b - 1
	gP = Fn10881(m, ag, aN, aO)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		cn = ag
		co = 0
		goto m
	}
	aQ = gP
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5273(m, aQ)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gS = m.G1
	if gS == cm {
		cn = aQ
		co = cm
		goto m
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ax, ay, az, aA, aB, c, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, h, j, k, l, B, C, S, T, U, V, W int32
	var X, Y, Z, aQ, aR, aS, aT, aU, aV, aW, s, aX, aY, D, E, g int32
	var aZ, aa, ab, ac, F, t, G, H, u, n, ad, ae, a0, af, ag, ah int32
	var a1, o, i, I, a2, ai, a3, a4, J, a5, a6, p, aj, a7, a8, ak int32
	var a9, v, ba, bb, al, K, bc, bd, be, w, bf, bg, L, am, an, x int32
	var bh, ao, q, bi, ap, y, aq, ar, e, as, z, bj, at, r, N, au int32
	var O, P, A, av, bk, aw, bl, Q, R, bm, bn, bo, bp, bq, br, d int32
	var bs, bt, bu int32
	f = 0
	ax = m.G1
	if ax == 2 {
		goto c
	}
	h = l0
	j = l1
	k = l2
	l = l3
	B = l4
	C = l5
	S = f
	T = f
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
d:
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	s = f
f:
	aX = m.G1
	if aX == 0 {
		goto g
	}
	E = S
	g = X
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	aa = E
	ab = U
	ac = V
	F = Z
j:
	t = B
	G = aa
	H = T
	u = ab
	n = ac
	ad = W
	ae = Y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	o = G
	i = ad
	I = ae
m:
	a2 = m.G1
	ai = 0
	if base.B2i32(a2 == ai)|base.B2i32(s == ai) != 0 {
		goto n
	}
	J = H
o:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto p
	}
	p = base.B2i32(J < 0)
q:
	if p != 0 {
		goto r
	}
	aj = 1
s:
	if aj != 0 {
		goto t
	}
	K = p
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
	w = K
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	ao = n
y:
	q = ao
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
a:
	bl = m.G1
	if bl == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
c:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 56
	aB = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aC
	j = aP
	k = aD
	l = aE
	B = aF
	C = aG
	S = aH
	T = aI
	U = aJ
	V = aK
	W = aL
	X = aM
	Y = aN
	Z = aO
	goto d
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = R
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 56
	m.StepsLeft = b
	return
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	s = aW
	goto f
g:
	aY = m.G0
	D = aY - 496
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	E = base.B2i32(B <= 1)
	g = D
	goto h
i:
	if E != 0 {
		goto a
	}
	aa = h
	ab = g | 4
	ac = 1
	F = 0 - j
	goto j
l:
	af = G + F
	ag = 2
	ah = t - ag
	a1 = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(ag)%32)+C)))
	o = af
	i = af - a1
	I = ah
	goto m
n:
	m.StepsLeft = b - 1
	a3 = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, i, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		Q = H
		R = 0
		goto b
	}
	J = a3
	goto o
p:
	p = J
	goto q
r:
	aj = a5
	goto s
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 1) != 0 {
		goto D
	}
	v = p
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	al = v
G:
	K = al
	goto u
D:
	m.StepsLeft = b - 1
	a8 = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, o, l)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a9 = m.G1
	if a9 == ak {
		Q = p
		R = ak
		goto b
	}
	v = a8
	goto E
F:
	bb = base.B2i32(0 <= v)
	if 0 <= v {
		q = n
		goto z
	}
	al = bb
	goto G
v:
	m.StepsLeft = b - 1
	bd = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, o, l)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		Q = K
		R = 2
		goto b
	}
	w = bd
	goto w
x:
	bg = base.B2i32(0 <= w)
	if 0 <= w {
		goto H
	}
	L = o
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	am = 1
	an = n + am
	if 0 <= w {
		goto J
	}
	x = I
K:
	bh = base.B2i32(1 < x)
	if 1 < x {
		t = x
		G = L
		H = bg
		u = u + 4
		n = an
		ad = i
		ae = bh
		goto k
	}
	ao = an
	goto y
H:
	L = i
	goto I
J:
	x = t - am
	goto K
A:
	if uint32(q) < 2 {
		goto a
	}
	ap = g + q<<2
	*(*int32)(unsafe.Add(a, uint32(ap))) = g + 240
	if j == 0 {
		goto a
	}
	y = j
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = 256
	if uint32(ar) <= uint32(y) {
		goto M
	}
	e = y
N:
	as = 0
	z = base.B2i32(e == as)
	if z == as {
		goto O
	}
P:
	at = q & -2
	r = g
	N = aq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = r + 4
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	if z == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(r))) = e + N
	P = r + 8
	A = *(*int32)(unsafe.Add(a, uint32(P)))
	if z == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(au))) = e + O
	av = at - 2
	if av != 0 {
		at = av
		r = P
		N = A
		goto Q
	}
	if q&1 != 0 {
		goto V
	}
W:
	aw = y - e
	if aw != 0 {
		y = aw
		goto L
	}
	goto a
M:
	e = ar
	goto N
O:
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	base.MemoryCopy(m, bj, aq, e)
	goto P
R:
	base.MemoryCopy(m, N, O, e)
	goto S
T:
	base.MemoryCopy(m, O, A, e)
	goto U
V:
	if z == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(P))) = e + A
	goto W
X:
	bk = *(*int32)(unsafe.Add(a, uint32(r+12)))
	base.MemoryCopy(m, A, bk, e)
	goto Y
B:
	m.G0 = g + 496
	goto C
}
