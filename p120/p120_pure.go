package p120

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p110"
	"math"
	"unsafe"
)

func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bT, bU, bV, bW, bX, d, bY, bZ, b0, b1, b2, b3, b4, i, A int32
	var p, B, aP, aQ, aR, b5, b6, b7, b8, b9, ca, cb, C, cc, cd, aa int32
	var ab, ac, j, ce, k, cf, ad, ae, af, aS, c, D, ag, cg, E, aT int32
	var l, aU, aV, ch, ci, cj, ck, F, ah, aW, aX, aY, cl, aZ, a0, ai int32
	var a1, a2, a3, a4, a5, aj, a6, G, a7, a8, a9, ba, ak, al, H, am int32
	var cm, bb, an, cn, co, cp, cq, cr, ao, cs, ct, cu, q, bc, bd, cv int32
	var cw, cx, cy, cz, cA, cB, be, cC, bf, cD, I, J, cE, bg, ap, cF int32
	var cG, e, cH, aq, bh, cI, bi, bj, cJ, cK, cL, cM, cN, cO, ar, cP int32
	var cQ, cR, bk, cS, as, cT, K, bl, bm, L, cU, bn, N, r, cV, bo int32
	var O, cW, n, cX, cY, cZ, c0, c1, f, c2, c3, c4, c5, c6, c7, c8 int32
	var at, s, au, bp, bq, P, Q, c9, da, db, dc, dd, de, df, R, dg int32
	var dh, br, S, T, di, dj, U, dk, bs, bt, dl, dm, t, dn, bu, V int32
	var do, bv, dp, bw, dq, o, dr, bx, ds, by, av, aw, dt, du, dv, ax int32
	var dw, ay, az, aA, aB, aC, dx, dy, dz, dA, dB, dC, g, dD, dE, dF int32
	var bz, bA, dG, bB, bC, u, dH, bD, dI, aD, dJ, W, dK, dL, dM, dN int32
	var dO, v, dP, dQ, dR, dS, dT, X, Y, w, bE, bF, dU, dV, dW, dX int32
	var dY, dZ, d0, aE, d1, d2, aF, bG, aG, aH, d3, bH, bI, d4, d5, x int32
	var d6, aI, d7, d8, bJ, d9, ea, eb, bK, bL, bM, bN, ec, ed, ee, ef int32
	var eg, eh, y, ei, ej, ek, bO, el, bP, em, aJ, en, bQ, bR, bS, eo int32
	var Z, ep, aK, aL, aM, aN, aO, eq, er, es, et, eu, ev, h, ew, ex int32
	var ey int32
	z = 0
	bT = m.G1
	if bT == 2 {
		goto k
	}
	i = l0
	A = l1
	p = l2
	B = l3
	aP = z
	aQ = z
	aR = z
l:
	b5 = m.G1
	if b5 == 2 {
		goto m
	}
	C = z
n:
	cc = m.G1
	if cc == 0 {
		goto o
	}
	ab = aP
	ac = aQ
	j = aR
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	c = A
	D = B
	ag = ab
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	ak = i
	al = D
	H = ag
	am = ac
t:
	cm = m.G1
	bb = 0
	if base.B2i32(cm == bb)|base.B2i32(C == bb) != 0 {
		goto u
	}
	as = ak
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	K = as
	bl = al
	bm = H
	L = am
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	N = bl
	r = bm
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	O = N
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(C == 1) != 0 {
		goto C
	}
	bB = r
D:
	bC = O
	u = bB
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	aD = K
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(C == 2) != 0 {
		goto H
	}
	bP = aD
I:
	em = m.G1
	if em == 0 {
		goto J
	}
K:
	Z = c
a:
	ep = m.G1
	if ep == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 28
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = bY
	A = b4
	p = bZ
	B = b0
	aP = b1
	aQ = b2
	aR = b3
	goto l
b:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aO
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = j
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 28
	m.StepsLeft = b
	return 0
m:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	C = cb
	goto n
o:
	cd = m.G0
	aa = cd - 16
	m.G0 = aa
	ab = 0
	ac = aa
	j = aa
	goto p
q:
	k = ab
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != k {
		goto N
	}
	ad = A
O:
	if ad != 0 {
		af = ad
		aS = k
		goto d
	}
	Z = 0
	goto a
d:
	c = af
	D = base.B2i32(32 < uint32(af<<2))
	ag = aS
	goto r
P:
	af = B
	aS = ae
	goto d
Q:
	ae = k + 1
	if ae != B {
		k = ae
		goto M
	}
	goto P
N:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(i+k))))
	if 4294967286 <= uint32(cf-58) {
		goto Q
	}
	ad = k
	goto O
s:
	if D != 0 {
		K = i
		bl = D
		bm = ag
		L = ac
		goto x
	}
	E = c & 3
	aT = 0
	if 4 <= uint32(c) {
		goto R
	}
	aZ = i
	a0 = aT
S:
	ai = aZ
	a1 = E
	a2 = a0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	a4 = a3 + a2*10 - 48
	a5 = 1
	aj = a1 - a5
	if aj != 0 {
		ai = ai + a5
		a1 = aj
		a2 = a4
		goto T
	}
	a6 = aj
	G = a4
	a7 = a3
U:
	a8 = 0
	a9 = base.B2i32(G+1073741824 < a8)
	if a9 == a8 {
		goto V
	}
	ak = a9
	al = a6
	H = G
	am = a7
	goto t
R:
	l = i
	aU = aT
	aV = c & -4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(l+3))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(l+2))))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(l+1))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	F = 10
	ah = ch + (ci+(cj+(ck+aU*F)*F)*F)*F - 53328
	aW = 4
	aX = l + aW
	aY = aV - aW
	if aY != 0 {
		l = aX
		aU = ah
		aV = aY
		goto W
	}
	cl = base.B2i32(E == 0)
	if E == 0 {
		a6 = E
		G = ah
		a7 = cl
		goto U
	}
	aZ = aX
	a0 = ah
	goto S
V:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = G<<(uint(ba)%32) | ba
	Z = c
	goto a
u:
	an = 0
	cn = m.G1
	if cn == 2 {
		goto X
	}
	q = H
	bc = an
	bd = an
Y:
	cv = m.G1
	if cv == 2 {
		goto Z
	}
	be = an
aa:
	cC = m.G1
	if cC == 0 {
		goto ab
	}
	I = bc
	J = bd
ac:
	cE = m.G1
	bg = 0
	if base.B2i32(cE == bg)|base.B2i32(be == bg) != 0 {
		goto ad
	}
	e = I
ae:
	cH = m.G1
	if cH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		aK = ak
		aL = al
		aM = H
		aN = am
		aO = 0
		goto b
	}
	as = bk
	goto v
X:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ao)))
	ct = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	q = cs
	bc = ct
	bd = cu
	goto Y
ag:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = q
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = J
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	bk = 0
	goto e
Z:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	be = cB
	goto aa
ab:
	bf = q >> 31
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	I = cD
	J = bf ^ q - bf
	goto ac
ad:
	ap = 1
	m.StepsLeft = b - 1
	cF = Fn3252(m, I, ap, ap)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == ap {
		goto ag
	}
	e = cF
	goto ae
af:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&16384 != 0 {
		goto ah
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = J
	bi = aq
	bj = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bj
	if q < 0 {
		goto aj
	}
ak:
	bk = e
	goto e
ah:
	bh = aq&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	bi = bh
	bj = J
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = bi & -8193
	goto ak
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	Z = c
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	bn = c + 1
	N = base.B2i32(1023 < uint32(bn))
	r = bn
	goto z
A:
	if N != 0 {
		O = j + 12
		goto B
	}
	bo = L - (r+15)&-16
	m.G0 = bo
	bC = N
	u = bo
	goto E
C:
	n = 0
	cX = m.G1
	if cX == 2 {
		goto al
	}
	at = O
	s = r
	au = n
	bp = n
	bq = n
	P = n
	Q = n
am:
	c9 = m.G1
	if c9 == 2 {
		goto an
	}
	R = n
ao:
	dg = m.G1
	if dg == 0 {
		goto ap
	}
	S = bp
	T = bq
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
	U = at
as:
	dk = m.G1
	bs = 0
	if base.B2i32(dk == bs)|base.B2i32(R == bs) != 0 {
		goto at
	}
au:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	t = U
aw:
	dn = m.G1
	if dn == 0 {
		goto ax
	}
	V = S
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(R == 1) != 0 {
		goto az
	}
	o = V
aA:
	dr = m.G1
	if dr == 0 {
		goto aB
	}
	av = P
	aw = Q
aC:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(R == 2) != 0 {
		goto aD
	}
	ax = t
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bA = 1
	dG = m.G1
	if dG == bA {
		aK = K
		aL = O
		aM = r
		aN = L
		aO = bA
		goto b
	}
	bB = bz
	goto D
al:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 28
	c1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = c2
	s = c8
	au = c3
	bp = c4
	bq = c5
	P = c6
	Q = c7
	goto am
c:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aC
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aB
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 28
	bz = 0
	goto f
an:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	R = df
	goto ao
ap:
	dh = m.G0
	br = dh - 16
	m.G0 = br
	S = base.B2i32(0 <= s)
	T = br
	goto aq
ar:
	if S != 0 {
		t = at
		goto aw
	}
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	U = dj
	goto as
at:
	bt = 0
	m.StepsLeft = b - 1
	Fn3993(m, U, 16966520, bt)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		ay = U
		az = S
		aA = P
		aB = Q
		aC = bt
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bu
	V = bu
	goto ay
az:
	bv = 0
	m.StepsLeft = b - 1
	dp = Fn4459(m, V, bv, 32794, 1610612736, bv, 16)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dq = m.G1
	if dq == bw {
		ay = t
		az = V
		aA = P
		aB = Q
		aC = bw
		goto c
	}
	o = dp
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	bx = o + 12
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(ds)
	by = o + 4
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	av = bx
	aw = by
	goto aC
aD:
	m.StepsLeft = b - 1
	du = Fn4592(m, s)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		ay = t
		az = o
		aA = av
		aB = aw
		aC = 2
		goto c
	}
	ax = du
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = s
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(au)
	m.G0 = T + 16
	bz = ax
	goto f
F:
	if c != 0 {
		goto aG
	}
aH:
	bD = c + u
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(dI)
	aD = bD
	goto G
aG:
	base.MemoryCopy(m, u, K, c)
	goto aH
H:
	W = 0
	dK = m.G1
	if dK == 2 {
		goto aI
	}
	X = u
	Y = 10
	w = W
	bE = W
	bF = W
aJ:
	dU = m.G1
	if dU == 2 {
		goto aK
	}
	aE = W
aL:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	aG = bE
	aH = bF
aN:
	d3 = m.G1
	bH = 0
	if base.B2i32(d3 == bH)|base.B2i32(aE == bH) != 0 {
		goto aO
	}
	x = Y
aP:
	d6 = m.G1
	if d6 != 0 {
		goto aQ
	}
	aI = base.B2i32(w == 0)
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
aT:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aE == 1) != 0 {
		goto aU
	}
aV:
	ea = m.G1
	if ea == 0 {
		goto aW
	}
g:
	eb = m.G1
	if eb == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	el = m.G1
	if el == 1 {
		aK = aD
		aL = bC
		aM = u
		aN = L
		aO = 2
		goto b
	}
	bP = bO
	goto I
aI:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(v)))
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = dP
	Y = dT
	w = dQ
	bE = dR
	bF = dS
	goto aJ
i:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bN
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aH
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 20
	bO = 0
	goto h
aK:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aE = d0
	goto aL
aM:
	d2 = m.G0
	aF = d2 - 16
	m.G0 = aF
	if w != 0 {
		goto aY
	}
	bG = aF + 12
aZ:
	aG = aF
	aH = bG
	goto aN
aY:
	bG = 0
	goto aZ
aO:
	bI = 0
	m.StepsLeft = b - 1
	d4 = Fn3281(m, X, -1, aH, bI, Y, 7)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bL = Y
		bM = w
		bN = bI
		goto i
	}
	x = d4
	goto aP
aQ:
	aI = w
	goto aR
aS:
	if aI != 0 {
		goto g
	}
	if x != 2 {
		goto g
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4041(m, X)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	d9 = m.G1
	if d9 == bJ {
		bL = x
		bM = aI
		bN = bJ
		goto i
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = aG + 16
	if x == 2 {
		goto a0
	}
	bK = x
a1:
	bO = bK
	goto h
a0:
	bK = 1
	goto a1
J:
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	aJ = j + 12
	en = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if en == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bR
	if bQ == bR {
		goto j
	}
	bS = bQ + 4
	eo = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, eo)
	a = m.M
	b = m.StepsLeft
j:
	goto K
L:
	m.G0 = j + 16
	m.StepsLeft = b
	return Z
}
func Fn518(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ai, aj, ak, al, am, A, an, ao, ap, d, T, U, aq, ar, as int32
	var at, au, av, aw, j, ax, ay, V, B, g, az, aA, W, X, Y, C int32
	var aB, Z, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aa, aZ, a0, k, a1, D int32
	var a2, a3, a4, a5, a6, E, a7, a8, a9, n, ab, ac, ba, bb, bc, bd int32
	var be, bf, bg, o, bh, bi, F, f, p, bj, ad, bk, bl, h, bm, bn int32
	var q, bo, bp, r, s, bq, ae, br, bs, l, i, bt, bu, t, bv, bw int32
	var bx, G, H, by, I, J, K, L, bz, bA, bB, bC, bD, bE, N, bF int32
	var bG, bH, af, ag, bI, u, bJ, e, bK, O, bL, bM, v, bN, bO, bP int32
	var P, ah, bQ, bR, Q, R, bS, bT, bU, w, x, y, bV, bW, bX, bY int32
	var bZ, b0, S, b1, b2, b3 int32
	z = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	d = l0
	T = z
	U = z
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	j = z
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	B = T
	g = U
l:
	az = m.G1
	if az|B == 0 {
		goto m
	}
	C = B
n:
	aB = m.G1
	Z = 0
	if base.B2i32(aB == Z)|base.B2i32(j == Z) != 0 {
		goto o
	}
	c = C
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	k = c
c:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	u = k
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
u:
	e = u
a:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	O = e
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	v = d
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	P = v
	ah = O
C:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	Q = P
	R = ah
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = an
	T = ap
	U = ao
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	m.StepsLeft = b
	return 0
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	j = aw
	goto j
k:
	ay = m.G0
	V = ay - 32
	m.G0 = V
	B = base.B2i32(d&255 == 14)
	g = V
	goto l
m:
	aA = base.B2i32(d == 0)
	if d == 0 {
		k = aA
		goto c
	}
	W = d & 3
	if W != 0 {
		k = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = base.B2i32(X&31 != 20)
	if X&31 != 20 {
		k = Y
		goto c
	}
	C = Y
	goto n
o:
	m.StepsLeft = b - 1
	aC = Fn7932(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		w = d
		x = C
		y = 0
		goto b
	}
	c = aC
	goto p
q:
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	if aF == c {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	if aH == c {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if aJ == c {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	if aL == c {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	if aN == c {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	if aP == c {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	if aR == c {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	if aT == c {
		goto P
	}
	aV = *(*int32)(unsafe.Add(a, _consts[11]))
	if aV == c {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	if aX == c {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	aZ = base.B2i32(c != aa)
	if c != aa {
		O = aZ
		goto w
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	e = a0
	goto a
I:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	e = aG
	goto a
J:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	e = aI
	goto a
K:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	e = aK
	goto a
L:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	e = aM
	goto a
M:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	e = aO
	goto a
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	e = aQ
	goto a
O:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	e = aS
	goto a
P:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	e = aU
	goto a
Q:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	e = aW
	goto a
R:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	e = aY
	goto a
r:
	D = 0
	a2 = m.G1
	if a2 == 2 {
		goto S
	}
	n = d
	ab = D
	ac = D
T:
	ba = m.G1
	if ba == 2 {
		goto U
	}
	o = D
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	f = ab
	p = ac
X:
	bj = m.G1
	ad = 0
	if base.B2i32(bj == ad)|base.B2i32(o == ad) != 0 {
		goto Y
	}
	h = n
Z:
	bm = m.G1
	if bm == 0 {
		goto aa
	}
	q = p
ab:
	bo = m.G1
	if bo == 0 {
		goto ac
	}
	r = h
	s = f
ad:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 1) != 0 {
		goto ae
	}
af:
	bs = m.G1
	if bs == 0 {
		goto ag
	}
	l = r
	i = s
ah:
	bt = m.G1
	if bt == 0 {
		goto ai
	}
	t = l
aj:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 2) != 0 {
		goto ak
	}
al:
	bx = m.G1
	if bx == 0 {
		goto am
	}
	G = t
	H = i
e:
	by = m.G1
	if by == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = 1
	bI = m.G1
	if bI == ag {
		w = d
		x = k
		y = ag
		goto b
	}
	u = af
	goto s
S:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = a7
	ab = a9
	ac = a8
	goto T
d:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	af = 0
	goto f
U:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	o = bg
	goto V
W:
	bi = m.G0
	F = bi - 32
	m.G0 = F
	f = F
	p = F + 28
	goto X
Y:
	m.StepsLeft = b - 1
	bk = Fn5926(m, n, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		I = n
		J = f
		K = p
		L = 0
		goto d
	}
	h = bk
	goto Z
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	q = base.B2i32(bn == 0)
	goto ab
ac:
	if q != 0 {
		l = h
		i = f
		goto ah
	}
	if 4294934527 < uint32(h) {
		G = h
		H = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	bp = *(*int32)(unsafe.Add(a, _consts[25]))
	r = bp
	s = f + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16977281, s)
	a = m.M
	b = m.StepsLeft
	ae = 1
	br = m.G1
	if br == ae {
		I = r
		J = s
		K = q
		L = ae
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if uint32(l) < 65536 {
		G = l
		H = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bu = *(*int32)(unsafe.Add(a, _consts[25]))
	t = bu
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16977334, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		I = t
		J = i
		K = q
		L = 2
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = H + 32
	af = G & 65535
	goto f
t:
	if uint32((u-8)&65535) <= 65528 {
		P = d
		ah = u
		goto C
	}
	goto u
v:
	m.G0 = g + 32
	m.StepsLeft = b
	return e
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bM
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16976162, g)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		w = v
		x = O
		y = 2
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = bR
	R = g + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16976162, R)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		w = Q
		x = R
		y = 3
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aR, aS, aT, aU, aV, e, aW, aX, aY, aZ, a0, a1, a2, o, j int32
	var H, aa, ab, p, h, a3, a4, a5, a6, a7, a8, a9, k, ba, bb, ac int32
	var bc, c, I, bd, ad, be, bf, bg, bh, bi, q, bj, bk, bl, bm, r int32
	var J, K, L, bn, bo, bp, bq, br, bs, bt, bu, ae, af, bv, bw, ag int32
	var bx, by, bz, bA, bB, bC, bD, s, bE, bF, bG, ah, bH, N, bI, t int32
	var bJ, O, bK, bL, bM, bN, bO, ai, bP, bQ, u, aj, bR, bS, bT, bU int32
	var bV, bW, bX, ak, bY, al, f, am, bZ, b0, b1, an, b2, b3, P, b4 int32
	var ao, b5, b6, b7, b8, b9, ca, cb, ap, cc, cd, ce, aq, ar, cf, as int32
	var cg, Q, at, ch, ci, au, av, v, d, l, cj, w, ck, x, cl, cm int32
	var cn, co, cp, y, cq, cr, cs, ct, z, R, aw, ax, cu, cv, cw, cx int32
	var cy, cz, cA, ay, cB, cC, cD, S, T, cE, az, cF, cG, aA, cH, cI int32
	var cJ, cK, cL, cM, cN, A, cO, cP, cQ, aB, cR, n, cS, aC, cT, cU int32
	var U, aD, aE, V, W, B, aF, aG, aH, aI, cV, X, cW, aJ, cX, aK int32
	var cY, aL, aM, Y, aN, aO, cZ, c0, aP, aQ, c1, c2, Z, c3, c4, c5 int32
	var C, D, E, F, G, c6, c7, c8, c9, da, db, g, dc, dd, de int32
	i = 0
	aR = m.G1
	if aR == 2 {
		goto g
	}
	o = l0
	j = l1
	H = l2
	aa = i
	ab = i
	p = i
	h = i
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	k = i
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	c = aa
	I = ab
l:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(k == ad) != 0 {
		goto m
	}
	N = o
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	t = N
p:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	as = t
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	v = as
	d = j
	l = p
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	w = v
v:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	n = h
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	aP = w
	aQ = n
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	Z = aP
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = aW
	j = a2
	H = aX
	aa = aY
	ab = aZ
	p = a0
	h = a1
	goto h
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = G
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 28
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
	k = a9
	goto j
k:
	bb = m.G0
	ac = bb - 16
	m.G0 = ac
	bc = *(*int32)(unsafe.Add(a, _consts[26]))
	c = ac
	I = bc
	goto l
m:
	be = m.G1
	if be == 2 {
		goto F
	}
	r = H
	J = I
	K = o
	L = j
G:
	bn = m.G1
	bo = m.G1
	if bo == 2 {
		goto H
	}
	ae = 0
I:
	if base.B2i32(bn == 0)|base.B2i32(ae == 0) != 0 {
		goto J
	}
	ag = r
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bH = m.G1
	if bH == 1 {
		C = o
		D = j
		E = p
		F = h
		G = 0
		goto a
	}
	N = ah
	goto n
F:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bj
	J = bk
	K = bl
	L = bm
	goto G
M:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	ah = 0
	goto b
H:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ae = bu
	goto I
J:
	af = 1
	m.StepsLeft = b - 1
	bv = Fn8649(m, r, J, K, L, af)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == af {
		goto M
	}
	ag = bv
	goto K
L:
	ah = ag
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	t = c + 12
	goto p
q:
	O = 0
	bK = m.G1
	if bK == 2 {
		goto N
	}
	u = t
	aj = O
O:
	bR = m.G1
	if bR == 2 {
		goto P
	}
	ak = O
Q:
	bY = m.G1
	if bY == 0 {
		goto R
	}
	f = aj
	am = O
S:
	bZ = m.G1
	if bZ == 0 {
		goto T
	}
U:
	b1 = m.G1
	an = 0
	if base.B2i32(b1 == an)|base.B2i32(ak == an) != 0 {
		goto V
	}
	P = f
W:
	b4 = m.G1
	if b4 == 0 {
		goto X
	}
Y:
	ao = P
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	cf = m.G1
	if cf == ar {
		C = t
		D = j
		E = p
		F = h
		G = ar
		goto a
	}
	as = aq
	goto r
N:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	u = bP
	aj = bQ
	goto O
ab:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	aq = 0
	goto c
P:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ak = bX
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	f = al
	am = base.B2i32(al == 0)
	goto S
T:
	if am != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b0&31 == 5 {
		ao = f
		goto Z
	}
d:
	goto U
V:
	m.StepsLeft = b - 1
	b2 = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ab
	}
	P = b2
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = P
	goto Y
aa:
	aq = ao
	goto c
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = Q + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if ch&32 != 0 {
		goto ac
	}
	au = at
ad:
	av = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = base.B2i32(1073741824 <= uint32(av))
	d = av
	l = au
	goto t
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(at)))
	au = ci
	goto ad
u:
	if v != 0 {
		aP = v
		aQ = h
		goto z
	}
	w = d << 1
	goto v
w:
	x = 0
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	z = x
	R = w
	aw = x
	ax = x
af:
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	ay = x
ah:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	S = aw
	T = ax
aj:
	cE = m.G1
	az = 0
	if base.B2i32(cE == az)|base.B2i32(ay == az) != 0 {
		goto ak
	}
	aA = z
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cR = m.G1
	if cR == 1 {
		C = w
		D = d
		E = l
		F = h
		G = 2
		goto a
	}
	n = aB
	goto x
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cq
	R = cr
	aw = ct
	ax = cs
	goto af
an:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = S
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aB = 0
	goto e
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ay = cA
	goto ah
ai:
	cC = *(*int32)(unsafe.Add(a, _consts[27]))
	cD = *(*int32)(unsafe.Add(a, _consts[28]))
	S = cD
	T = cC
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn7527(m, S, z, R, T)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto an
	}
	aA = cF
	goto al
am:
	aB = aA
	goto e
y:
	aC = n + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cT&32 != 0 {
		goto ao
	}
	U = aC
ap:
	if d == 0 {
		goto f
	}
	aD = 0
	if d != 1 {
		goto aq
	}
	Y = aD
ar:
	aN = U + Y<<1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Y+l))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aO&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(aN)+1)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(c0)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return n
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(aC)))
	U = cU
	goto ap
aq:
	aE = 1
	V = aD
	W = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = W + U
	aF = 1
	aG = V + l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aI = 15
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aH&aI)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(B+aF))) = uint8(cV)
	X = 4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(X)%32)))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cW)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aF))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&aI)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(B+3))) = uint8(cX)
	aK = 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(X)%32)))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(B+aK))) = uint8(cY)
	aL = V + aK
	aM = W + X
	if d<<(uint(aE)%32)&2147483644 != aM {
		V = aL
		W = aM
		goto as
	}
	if d&aE == 0 {
		goto f
	}
	Y = aL
	goto ar
A:
	c2 = *(*int32)(unsafe.Add(a, _consts[30]))
	Z = c2
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16858851, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		C = Z
		D = d
		E = l
		F = aQ
		G = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aW, aX, aY, aZ, a0, i, a1, a2, a3, a4, a5, a6, a7, j, d int32
	var C, am, an, ao, D, a8, a9, ba, bb, bc, bd, be, k, bf, bg, ap int32
	var bh, aq, o, T, E, bi, bj, bk, ar, bl, as, bm, bn, bo, at, F int32
	var au, bp, bq, br, av, bs, aw, ax, bt, p, ay, U, az, V, c, e int32
	var bu, bv, aA, bw, aB, G, f, g, bx, H, by, aC, bz, bA, aD, bB int32
	var aE, W, x, bC, I, bD, bE, aF, bF, aG, bG, y, bH, X, bI, aH int32
	var Y, Z, aI, bJ, z, bK, bL, J, bM, aa, bN, K, bO, bP, bQ, aJ int32
	var aK, bR, bS, aL, aM, l, L, bT, aN, ab, h, bU, N, bV, bW, bX int32
	var aO, bY, aP, ac, O, bZ, P, b0, b1, b2, aQ, b3, Q, b4, ad, b5 int32
	var aR, ae, af, aS, b6, A, b7, b8, R, b9, ag, ca, ah, cb, cc, cd int32
	var ce, cf, ai, cg, aT, aj, ak, aU, ch, B, ci, cj, S, ck, aV, al int32
	var cl, q, r, s, t, u, v, cm, cn, co, cp, cq, cr, n, cs, ct int32
	var cu int32
	var cv, cw int64
	_ = cc
	w = 0
	aW = m.G1
	if aW == 2 {
		goto l
	}
	j = l0
	d = l1
	C = l2
	am = w
	an = w
	ao = w
	D = w
m:
	a8 = m.G1
	if a8 == 2 {
		goto n
	}
	k = w
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	U = j
	az = C
	V = am
	c = an
	e = ao
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	G = U
	f = az
	g = V
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	H = G
u:
	by = m.G1
	aC = 0
	if base.B2i32(by == aC)|base.B2i32(k == aC) != 0 {
		goto v
	}
	aD = H
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	W = aD
	x = D
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	I = W
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	aG = I
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
	aa = aG
E:
	bN = m.G1
	if bN != 0 {
		goto F
	}
	K = aa - 1
G:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	aJ = K
I:
	aK = aJ
J:
	bR = m.G1
	if bR == 0 {
		goto K
	}
	aL = f
L:
	aM = aK
	l = aL
	L = x
M:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	ab = aM
	h = g
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	N = ab
Q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 3) != 0 {
		goto R
	}
	aO = N
S:
	bY = m.G1
	if bY == 0 {
		goto T
	}
	ac = aO
	O = e
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	P = ac
W:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 4) != 0 {
		goto X
	}
	aQ = P
Y:
	b3 = m.G1
	if b3 == 0 {
		goto Z
	}
	ag = aQ
aa:
	ca = m.G1
	if ca != 0 {
		goto ab
	}
	ah = ag - 1
ac:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 5) != 0 {
		goto ad
	}
f:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	aV = h
af:
	al = aV
j:
	cl = m.G1
	if cl == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = a1
	d = a7
	C = a2
	am = a3
	an = a4
	ao = a5
	D = a6
	goto m
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = v
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 28
	m.StepsLeft = b
	return 0
n:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	k = be
	goto o
p:
	bg = m.G0
	ap = bg - 16
	m.G0 = ap
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = 0
	o = *(*int32)(unsafe.Add(a, uint32(C)+4))
	T = 1
	if j == aq {
		p = T
		goto b
	}
	if j&3 != 0 {
		p = T
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bi == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E+36)))
	if bj == o {
		goto k
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if bk&128 == 0 {
		p = T
		goto b
	}
k:
	ar = 0
	cv = *(*int64)(unsafe.Add(a, uint32(E+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(E+4)))
	as = base.I32_wrap_i64(int64(uint64(cv*base.I64_extend_i32_u(j-bl)) >> 48))
	bm = *(*int32)(unsafe.Add(a, uint32(E+int32(uint32(as)>>3)&8188+316)))
	if int32(uint32(bm)>>(uint(as)%32))&1 == ar {
		p = ar
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o+776))))
	if bn != 1 {
		goto ah
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bo&32 != 0 {
		p = 1
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(o+780)))
	F = *(*int32)(unsafe.Add(a, uint32(at&-65536)))
	au = F + 28
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bq = bp | 2
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bq)
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(o+776))) = uint8(br)
	av = 1
	cw = *(*int64)(unsafe.Add(a, uint32(F+8)))
	bs = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aw = base.I32_wrap_i64(int64(uint64(cw*base.I64_extend_i32_u(at-bs)) >> 48))
	ax = F + int32(uint32(aw)>>3)&8188 + 1084
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = int32(int64(bt) | int64(av<<(uint(aw)%32)))
	p = av
b:
	ay = p
ai:
	U = ay
	az = o
	V = aq
	c = ap
	e = bh
	goto q
ah:
	ay = 1
	goto ai
r:
	if U != 0 {
		al = V
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bv == 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
		aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
		G = base.B2i32(aB == 0)
		f = bw
		g = aB
		goto s
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	al = aA
	goto j
t:
	if G != 0 {
		aM = G
		l = f
		L = D
		goto M
	}
	H = c + 8
	goto u
v:
	m.StepsLeft = b - 1
	bz = Fn7464(m, f, g, H)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = H
		r = f
		s = g
		t = e
		u = D
		v = 0
		goto a
	}
	aD = bz
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = aE
	x = base.B2i32(aE != 1)
	goto y
z:
	if x != 0 {
		aa = W
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	I = c + 8
	goto A
B:
	m.StepsLeft = b - 1
	bE = Fn7475(m, f, I, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bF = m.G1
	if bF == aF {
		q = I
		r = f
		s = g
		t = e
		u = x
		v = aF
		goto a
	}
	aG = bE
	goto C
D:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = m.G0
	X = bH - 16
	m.G0 = X
	if y == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, _consts[32]))
	if bI != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn9849(m, y)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = X + 16
	aK = y
	goto J
aj:
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
	if aH == 0 {
		goto ak
	}
	z = aH
al:
	if z == 0 {
		J = z
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, _consts[34]))
	if bK != 0 {
		J = z
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn4538(m, bL, y)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	bM = Fn4448(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, bM, y)
	a = m.M
	b = m.StepsLeft
	goto g
ak:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	Z = 0
	if Y == Z {
		J = Z
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if aI == 0 {
		J = Z
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	z = bJ
	goto al
F:
	K = aa
	goto G
H:
	m.StepsLeft = b - 1
	bP = Fn7477(m, f, g, 472, K)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		q = K
		r = f
		s = g
		t = e
		u = x
		v = 2
		goto a
	}
	aJ = bP
	goto I
K:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = bS
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = base.B2i32(aN == 0)
	h = aN
	goto O
P:
	if ab != 0 {
		goto f
	}
	N = c + 12
	goto Q
R:
	m.StepsLeft = b - 1
	bW = Fn7464(m, l, h, N)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		q = N
		r = l
		s = h
		t = e
		u = L
		v = 3
		goto a
	}
	aO = bW
	goto S
T:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = aP
	O = base.B2i32(aP != 1)
	goto U
V:
	if O != 0 {
		ag = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	P = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	b1 = Fn7475(m, l, P, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = P
		r = l
		s = h
		t = O
		u = L
		v = 4
		goto a
	}
	aQ = b1
	goto Y
Z:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = m.G0
	ad = b4 - 16
	m.G0 = ad
	if Q == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[32]))
	if b5 != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn9849(m, Q)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = ad + 16
	goto f
am:
	aR = *(*int32)(unsafe.Add(a, _consts[33]))
	if aR == 0 {
		goto an
	}
	A = aR
ao:
	if A == 0 {
		R = A
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[34]))
	if b7 != 0 {
		R = A
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn4538(m, b8, Q)
	a = m.M
	b = m.StepsLeft
	goto h
d:
	m.StepsLeft = b - 1
	b9 = Fn4448(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, b9, Q)
	a = m.M
	b = m.StepsLeft
	goto h
an:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	af = 0
	if ae == af {
		R = af
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aS == 0 {
		R = af
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	A = b6
	goto ao
ab:
	ah = ag
	goto ac
ad:
	m.StepsLeft = b - 1
	cc = Fn7477(m, l, h, 472, ah)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = ah
		r = l
		s = h
		t = O
		u = L
		v = 5
		goto a
	}
	goto f
ae:
	cf = m.G0
	ai = cf - 16
	m.G0 = ai
	if d == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, _consts[32]))
	if cg != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = ai + 16
	aV = 2
	goto af
ap:
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	if aT == 0 {
		goto aq
	}
	B = aT
ar:
	if B == 0 {
		S = B
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, _consts[34]))
	if ci != 0 {
		S = B
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn4538(m, cj, d)
	a = m.M
	b = m.StepsLeft
	goto i
e:
	m.StepsLeft = b - 1
	ck = Fn4448(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, ck, d)
	a = m.M
	b = m.StepsLeft
	goto i
aq:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	ak = 0
	if aj == ak {
		S = ak
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if aU == 0 {
		S = ak
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	B = ch
	goto ar
ag:
	m.G0 = c + 16
	m.StepsLeft = b
	return al
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var C, Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, i, j, g, t, u, h, k, n, o, p, v, ag, ah, ai int32
	var aj, ak, al, am, q, an, D, ao, ap, l, aq, ar, as, E, at, r int32
	var au, av, F, aw, d, ax, w, ay, az, G, H, I, x, J, K, aA int32
	var aB, s, aC, aD, aE, b, aF, L, aG, aH, N, aI, y, z, A, B int32
	var aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR int32
	var aS, aT, O, aU, aV, P, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	C = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	i = l0
	j = l1
	g = l2
	t = l3
	u = l4
	h = l5
	k = l6
	n = l7
	o = l8
	p = l9
	v = C
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	q = C
e:
	an = m.G1
	D = 0
	if base.B2i32(an == D)|base.B2i32(q == D) != 0 {
		goto f
	}
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	l = base.B2i32(g == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	r = g
k:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto l
	}
	d = r
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	H = h
	I = l
o:
	x = d
	J = H
	K = I
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	s = J
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(q == 2) != 0 {
		goto s
	}
	b = s
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 44
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = V
	j = af
	g = W
	t = X
	u = Y
	h = Z
	k = aa
	n = ab
	o = ac
	p = ad
	v = ae
	goto c
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = B
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 44
	m.StepsLeft = f
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	q = am
	goto e
f:
	m.StepsLeft = f - 1
	Fn889(m, i, g)
	a = m.M
	f = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = g
		z = h
		A = v
		B = 0
		goto a
	}
	goto g
h:
	l = v
	goto i
j:
	if l != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(i)+204))
		r = at
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = aT
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ar&32767 | as<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	x = g
	J = E
	K = l
	goto p
l:
	m.StepsLeft = f - 1
	av = Fn5868(m, r, 44, 24)
	a = m.M
	f = m.StepsLeft
	F = 1
	aw = m.G1
	if aw == F {
		y = r
		z = h
		A = l
		B = F
		goto a
	}
	d = av
	goto m
n:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = O
	*(*int64)(unsafe.Add(a, uint32(d+12))) = O
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11264
	aU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aV
	w = *(*int32)(unsafe.Add(a, uint32(i)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = w + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	G = ay&32767 | az<<15
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	H = G
	I = w
	goto o
q:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+204))
	s = aB
	goto r
s:
	m.StepsLeft = f - 1
	aD = Fn5868(m, s, 31, 104)
	a = m.M
	f = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		y = x
		z = s
		A = K
		B = 2
		goto a
	}
	b = aD
	goto t
u:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = P
	*(*int64)(unsafe.Add(a, uint32(b+12))) = P
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7936
	aW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aX
	L = *(*int32)(unsafe.Add(a, uint32(i)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	N = aH & 32767
	*(*int32)(unsafe.Add(a, uint32(b))) = N | aG<<15
	a0 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	if j != 0 {
		goto v
	}
w:
	m.StepsLeft = f
	return b
v:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI&-32768 | N
	goto w
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var F, ap, aq, ar, as, at, s, au, av, aw, ax, b, i, x, y, ay int32
	var az, aA, aB, aC, aD, aE, G, aF, aG, aH, H, aI, aJ, c, aK, aL int32
	var j, aM, I, k, aN, g, aO, t, l, e, J, K, L, N, u, O int32
	var P, Q, R, S, T, aP, U, z, V, n, aQ, aR, aS, aT, aU, aV int32
	var v, aW, aX, aY int32
	var o, W, X, aZ, a0, f, h, Y, Z, aa, ab, A, B, p, w, ac int64
	var ad, q, C, ae, af, ag, D, ah, ai, aj, ak, r, E, al, am, an int64
	var ao int64
	F = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	b = l0
	i = l1
	x = l2
	y = F
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	G = F
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
i:
	aH = m.G1
	H = 0
	if base.B2i32(aH == H)|base.B2i32(G == H) != 0 {
		goto j
	}
	c = y
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
b:
	m.StepsLeft = d
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b = au
	i = av
	x = aw
	y = ax
	goto e
m:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = d
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto g
h:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	if aG&8 == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = d - 1
	aI = Fn4592(m, 40)
	a = m.M
	d = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto m
	}
	c = aI
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	o = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = o
	j = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aM != 45 {
		goto n
	}
	I = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k == 0 {
		n = j
		goto a
	}
	if o < 0 {
		n = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aN != base.I32_wrap_i64(o) {
		n = j
		goto a
	}
	g = base.I32_wrap_i64(int64(uint64(o) >> 32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aO-k < g {
		n = j
		goto a
	}
	W = 0
	X = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t <= 0 {
		goto p
	}
	if g < t {
		goto q
	}
	aZ = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	l = k + t
	e = t
	f = aZ
	h = a0
c:
	if e < g {
		goto r
	}
	r = f
	E = h
	T = e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	aP = base.B2i32(r != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	al = 2147483647
	if uint64(al) <= uint64(r) {
		goto t
	}
	am = r
u:
	U = base.I32_wrap_i64(am)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	an = 2147483647
	if uint64(an) <= uint64(E) {
		goto v
	}
	ao = E
w:
	z = base.I32_wrap_i64(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if r != 0 {
		goto x
	}
	V = z
y:
	n = V
a:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	goto b
n:
	I = i
	goto o
p:
	l = k
	e = 0
	f = W
	h = X
	goto c
q:
	l = k
	e = 0
	f = W
	h = X
	goto c
r:
	if (g-e)&1 != 0 {
		goto z
	}
	L = l
	A = f
	B = h
	N = e
A:
	if e != g-1 {
		goto B
	}
	aj = A
	ak = B
C:
	r = aj
	E = ak
	T = g
	goto s
z:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if J != 9 {
		goto D
	}
	aa = f
	ab = (h-1)&-8 + 8
E:
	K = 1
	L = l + K
	A = aa
	B = ab + 1
	N = e + K
	goto A
D:
	if f != 0 {
		goto F
	}
	Y = h
G:
	if J == 32 {
		goto H
	}
	Z = Y
I:
	aa = Z
	ab = h
	goto E
F:
	Y = f
	goto G
H:
	Z = f
	goto I
B:
	u = L
	O = g - N
	p = A
	w = B
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P == 9 {
		goto K
	}
	if p != 0 {
		goto L
	}
	ac = w
M:
	if P == 32 {
		goto N
	}
	ad = ac
O:
	q = ad
	C = w
P:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if Q != 9 {
		goto Q
	}
	D = q
	ah = C&-8 + 8
R:
	R = 2
	ai = ah + 1
	S = O - R
	if S != 0 {
		u = u + R
		O = S
		p = D
		w = ai
		goto J
	}
	aj = D
	ak = ai
	goto C
K:
	q = p
	C = (w-1)&-8 + 8
	goto P
L:
	ac = p
	goto M
N:
	ad = p
	goto O
Q:
	ae = C + 1
	if q != 0 {
		goto S
	}
	af = ae
T:
	if Q == 32 {
		goto U
	}
	ag = af
V:
	D = ag
	ah = ae
	goto R
S:
	af = q
	goto T
U:
	ag = q
	goto V
t:
	am = al
	goto u
v:
	ao = an
	goto w
x:
	V = U
	goto y
}
func Fn910(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, b, at int32
	var au, av, Q, aw, R, br, bs, bt, bu, bv, bw, bx, g, by, bz, ax int32
	var ay, bA, t, d, A, h, bB, bC, bD, az, bE, aA, j, S, B, bF int32
	var aB, T, bG, bH, bI, bJ, bK, U, bL, bM, bN, u, aC, aD, bO, bP int32
	var bQ, bR, bS, bT, bU, aE, bV, bW, bX, bY, C, V, W, bZ, aF, b0 int32
	var b1, aG, b2, b3, b4, b5, b6, b7, b8, X, b9, ca, cb, aH, cc, D int32
	var cd, E, ce, Y, cf, Z, cg, ch, ci, cj, ck, aa, cl, cm, cn, k int32
	var aI, aJ, co, cp, cq, cr, cs, ct, cu, aK, cv, cw, aL, v, ab, cx int32
	var aM, aN, cy, ac, ad, cz, aO, cA, cB, ae, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, af, cK, cL, cM, aP, aQ, cN, F, cO, cP, G, H, cQ, aR int32
	var cR, cS, ag, cT, aS, aT, I, J, cU, cV, cW, w, x, cX, aU, cY int32
	var cZ, c0, c1, c2, K, c3, c4, c5, c6, L, ah, ai, aV, c7, c8, c9 int32
	var da, db, dc, dd, aW, de, df, aj, dg, aX, dh, di, aY, dj, dk, dl int32
	var dm, dn, do, dp, N, dq, dr, ds, aZ, dt, O, du, ak, dv, dw, dx int32
	var dy, dz, al, dA, dB, dC, l, a0, a1, dD, dE, dF, dG, dH, dI, dJ int32
	var a2, dK, dL, a3, y, am, dM, a4, a5, dN, an, ao, dO, a6, dP, dQ int32
	var ap, dR, dS, dT, dU, dV, dW, dX, dY, aq, dZ, d0, d1, a7, d2, ar int32
	var d3, d4, as, d5, a8, d6, d7, d8, P, a9, z, ba, d9, bb, bc, ea int32
	var bd, n, o, p, q, r, s, eb, ec, ed, ee, ef, eg, i, eh, ei int32
	var ej, be int32
	_ = d6
	e = 0
	bf = m.G1
	if bf == 2 {
		goto h
	}
	b = l0
	at = e
	au = e
	av = e
	Q = e
	aw = e
	R = e
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	g = e
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	t = at
	d = au
	A = av
	h = aw
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	j = A
	S = Q
	B = R
o:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(g == aB) != 0 {
		goto p
	}
	D = t
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	Y = S
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	F = Y
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	G = D
	H = B
w:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	ag = G
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
A:
	aS = ag
	aT = j
	I = F
	J = H
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	w = aS
	x = aT
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	O = d
F:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	ar = w
H:
	d3 = m.G1
	if d3 == 0 {
		goto I
	}
	as = x
J:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
L:
	d8 = m.G1
	if d8 == 0 {
		goto M
	}
N:
	m.StepsLeft = c
	return
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 28
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bk
	at = bq
	au = bl
	av = bm
	Q = bo
	aw = bn
	R = bp
	goto i
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = s
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 28
	m.StepsLeft = c
	return
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto k
l:
	bz = m.G0
	ax = bz - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = ay
	d = bA
	A = base.B2i32(ay == 0)
	h = ax
	goto m
n:
	if A != 0 {
		aS = t
		aT = A
		I = Q
		J = R
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	az = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = az + bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	j = bC
	S = aA
	B = az
	goto o
p:
	T = 0
	bG = m.G1
	if bG == 2 {
		goto O
	}
	u = t
	aC = T
	aD = T
P:
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	aE = T
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	C = u
	V = aC
	W = aD
T:
	bZ = m.G1
	aF = 0
	if base.B2i32(bZ == aF)|base.B2i32(aE == aF) != 0 {
		goto U
	}
	aG = C
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cc = m.G1
	if cc == 1 {
		n = t
		o = d
		p = j
		q = S
		r = B
		s = 0
		goto a
	}
	D = aH
	goto q
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	u = bL
	aC = bN
	aD = bM
	goto P
X:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aH = 0
	goto b
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aE = bU
	goto R
S:
	bW = *(*int32)(unsafe.Add(a, uint32(u+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(u+4)))
	C = bY
	V = bX
	W = bW
	goto T
U:
	m.StepsLeft = c - 1
	b0 = Fn7546(m, W, V, C)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto X
	}
	aG = b0
	goto V
W:
	aH = aG
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if E != 0 {
		goto Y
	}
Z:
	Y = E
	goto s
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(E+12)))
	m.StepsLeft = c - 1
	Fn4541(m, ce)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4541(m, E)
	a = m.M
	c = m.StepsLeft
	goto Z
t:
	Z = 0
	cg = m.G1
	if cg == 2 {
		goto aa
	}
	k = 321
	aI = Z
	aJ = Z
ab:
	co = m.G1
	if co == 2 {
		goto ac
	}
	aK = Z
ad:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
	v = aI
	ab = aJ
af:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	ac = k
	ad = ab
ah:
	cz = m.G1
	aO = 0
	if base.B2i32(cz == aO)|base.B2i32(aK == aO) != 0 {
		goto ai
	}
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	ae = ad
c:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cN = m.G1
	if cN == aQ {
		n = D
		o = d
		p = j
		q = Y
		r = B
		s = aQ
		goto a
	}
	F = aP
	goto u
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	k = cl
	aI = cn
	aJ = cm
	goto ab
am:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = v
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	aP = 0
	goto d
ac:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aK = cu
	goto ad
ae:
	cw = m.G0
	aL = cw - 16
	m.G0 = aL
	v = aL
	ab = base.B2i32(360 < uint32(k))
	goto af
ag:
	if ab != 0 {
		goto an
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[37]))))
	if aM != 0 {
		ae = aM + 18698139
		goto c
	}
an:
	aN = 18698340
	if k < 128 {
		ae = aN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	cy = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = cy
	ad = aN
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn3993(m, ac, 16905486, v)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.G0 = v + 16
	aP = cD
	goto d
v:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	G = h + 16
	H = cP
	goto w
x:
	aR = 1
	m.StepsLeft = c - 1
	cR = Fn8625(m, H, F, aR, G)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == aR {
		n = G
		o = d
		p = j
		q = F
		r = H
		s = 2
		goto a
	}
	ag = cR
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	goto A
C:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = cW - d
	x = cV
	goto D
E:
	aU = 0
	cY = m.G1
	if cY == 2 {
		goto ao
	}
	L = d
	ah = w
	ai = x
	aV = aU
ap:
	c7 = m.G1
	if c7 == 2 {
		goto aq
	}
	aW = aU
ar:
	de = m.G1
	if de == 0 {
		goto as
	}
	aj = aV
at:
	dg = m.G1
	aX = 0
	if base.B2i32(dg == aX)|base.B2i32(aW == aX) != 0 {
		goto au
	}
	aY = L
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		n = w
		o = d
		p = x
		q = I
		r = J
		s = 3
		goto a
	}
	O = aZ
	goto F
ao:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = c3
	ah = c4
	ai = c5
	aV = c6
	goto ap
ax:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	aZ = 0
	goto e
aq:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aW = dd
	goto ar
as:
	df = *(*int32)(unsafe.Add(a, _consts[28]))
	aj = df
	goto at
au:
	m.StepsLeft = c - 1
	dh = Fn7527(m, aj, L, ah, ai)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto ax
	}
	aY = dh
	goto av
aw:
	aZ = aY
	goto e
G:
	ak = 0
	dv = m.G1
	if dv == 2 {
		goto ay
	}
	l = 357
	a0 = ak
	a1 = ak
az:
	dD = m.G1
	if dD == 2 {
		goto aA
	}
	a2 = ak
aB:
	dK = m.G1
	if dK == 0 {
		goto aC
	}
	y = a0
	am = a1
aD:
	dM = m.G1
	if dM == 0 {
		goto aE
	}
	an = l
	ao = am
aF:
	dO = m.G1
	a6 = 0
	if base.B2i32(dO == a6)|base.B2i32(a2 == a6) != 0 {
		goto aG
	}
aH:
	dQ = m.G1
	if dQ == 0 {
		goto aI
	}
	ap = ao
f:
	dR = m.G1
	if dR == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d2 = m.G1
	if d2 == 1 {
		n = w
		o = O
		p = x
		q = I
		r = J
		s = 4
		goto a
	}
	ar = a7
	goto H
ay:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+8))
	l = dA
	a0 = dC
	a1 = dB
	goto az
aK:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	a7 = 0
	goto g
aA:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	a2 = dJ
	goto aB
aC:
	dL = m.G0
	a3 = dL - 16
	m.G0 = a3
	y = a3
	am = base.B2i32(360 < uint32(l))
	goto aD
aE:
	if am != 0 {
		goto aL
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[37]))))
	if a4 != 0 {
		ap = a4 + 18698139
		goto f
	}
aL:
	a5 = 18698340
	if l < 128 {
		ap = a5
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	dN = *(*int32)(unsafe.Add(a, _consts[30]))
	an = dN
	ao = a5
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn3993(m, an, 16905486, y)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.G0 = y + 16
	a7 = dS
	goto g
I:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	as = d4
	goto J
K:
	a8 = 1
	m.StepsLeft = c - 1
	d6 = Fn8625(m, as, ar, a8, h)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == a8 {
		n = ar
		o = O
		p = as
		q = I
		r = J
		s = 5
		goto a
	}
	goto L
M:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = 8
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = 12
	ba = *(*int32)(unsafe.Add(a, uint32(z+be)))
	*(*int32)(unsafe.Add(a, uint32(P+a9))) = ba
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	d9 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(z+a9)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z+20))))
	*(*int32)(unsafe.Add(a, uint32(P+be))) = d9 + (bb + bc)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(z+21))))
	*(*int32)(unsafe.Add(a, uint32(P+4))) = bb - (bc + int32(uint32(ea)>>5)&1) - 2
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	m.G0 = h + 32
	goto N
}
func Fn926(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var b, y, ay, az, aA, Z, aB, j, k, bn, bo, bp, bq, br, bs, bt int32
	var l, bu, bv, aC, bw, bx, by, z, n, i, o, bz, aD, bA, bB, g int32
	var bC, A, bD, bE, aE, aa, bF, ab, bG, bH, bI, bJ, bK, p, bL, bM int32
	var bN, bO, bP, q, B, r, aF, ac, bQ, bR, bS, bT, bU, bV, bW, C int32
	var bX, bY, ad, s, bZ, aG, b0, b1, D, b2, b3, b4, t, E, b5, aH int32
	var b6, b7, aI, b8, ae, b9, af, ca, cb, aJ, cc, cd, ce, cf, cg, ag int32
	var ah, ai, aj, ch, ci, cj, ck, cl, cm, u, cn, co, cp, aK, cq, cr int32
	var h, cs, aL, ct, aM, cu, F, G, cv, aN, cw, H, I, cx, cy, cz int32
	var cA, cB, cC, ak, cD, cE, cF, J, al, am, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, aO, aP, cO, cP, aQ, cQ, cR, cS, cT, cU, cV, cW, an, cX int32
	var cY, cZ, aR, c0, ao, c1, aS, aT, c2, aU, ap, c3, aV, c4, aq, aW int32
	var K, v, w, ar, as, c5, aX, x, c6, c7, L, N, at, c8, c9, da int32
	var db, dc, dd, au, de, df, dg, O, av, aw, dh, di, dj, dk, dl, dm int32
	var dn, do, aY, aZ, dp, dq, a0, dr, ds, dt, du, dv, dw, dx, ax, dy int32
	var dz, dA, a1, dB, P, dC, dD, dE, a2, a3, a4, dF, dG, a5, a6, a7 int32
	var a8, dH, Q, dI, R, S, T, U, V, W, X, Y, dJ, dK, dL, dM int32
	var dN, dO, e, dP, dQ, dR int32
	_ = cc
	f = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	b = l0
	y = l1
	ay = f
	az = f
	aA = f
	Z = f
	aB = f
	j = f
	k = f
h:
	bn = m.G1
	if bn == 2 {
		goto i
	}
	l = f
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	z = ay
	n = az
	i = aA
	o = aB
l:
	bz = m.G1
	aD = 0
	if base.B2i32(bz == aD)|base.B2i32(l == aD) != 0 {
		goto m
	}
	g = Z
n:
	bC = m.G1
	if bC != 0 {
		goto o
	}
	A = base.B2i32(0 < g)
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	aa = y
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	h = aa
v:
	cs = m.G1
	if cs == 0 {
		goto w
	}
	F = A
	G = n
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	H = F
	I = G
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ao = H
B:
	c1 = m.G1
	if c1 == 0 {
		goto C
	}
D:
	aS = ao
	aT = I
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	K = aS
	v = aT
	w = i
	ar = j
	as = k
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	L = K
	N = w
	at = ar
I:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	P = L
K:
	dC = m.G1
	if dC == 0 {
		goto L
	}
	a2 = P
	a3 = N
	a4 = at
M:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	a5 = a2
O:
	a6 = a5
	a7 = a3
	a8 = a4
P:
	dH = m.G1
	if dH == 0 {
		goto Q
	}
R:
	Q = h
b:
	dI = m.G1
	if dI == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = be
	y = bm
	ay = bf
	az = bg
	aA = bh
	Z = bi
	aB = bj
	j = bk
	k = bl
	goto h
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = Y
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 36
	m.StepsLeft = c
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
	aC = bv - 16
	m.G0 = aC
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = by - 1
	n = bw
	i = bx
	o = aC
	goto l
m:
	m.StepsLeft = c - 1
	bA = Fn3609(m, z, n, i)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		R = y
		S = z
		T = n
		U = i
		V = Z
		W = j
		X = k
		Y = 0
		goto a
	}
	g = bA
	goto n
o:
	A = z
	goto p
q:
	if A != 0 {
		h = y
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aE = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	aa = aE
	goto r
s:
	ab = 0
	bG = m.G1
	if bG == 2 {
		goto T
	}
	q = b
	B = 16962596
	r = o
	aF = ab
	ac = ab
U:
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	C = ab
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	s = aF
Y:
	bZ = m.G1
	aG = 0
	if base.B2i32(bZ == aG)|base.B2i32(C == aG) != 0 {
		goto Z
	}
	D = B
aa:
	b2 = m.G1
	if b2 == 0 {
		goto ab
	}
	t = r
	E = ac
ac:
	b5 = m.G1
	if t != 0 {
		goto ad
	}
	aH = 1
ae:
	if aH != 0 {
		goto af
	}
	af = t
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
ai:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(C == 2) != 0 {
		goto aj
	}
ak:
	ce = m.G1
	if ce == 0 {
		goto al
	}
d:
	aK = 1
	cq = m.G1
	if cq == aK {
		R = aa
		S = A
		T = n
		U = i
		V = g
		W = j
		X = k
		Y = aK
		goto a
	}
	goto t
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bL
	B = bP
	r = bM
	aF = bN
	ac = bO
	goto U
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aj
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ai
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	goto d
V:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	C = bW
	goto W
X:
	bY = m.G0
	ad = bY - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = r
	s = ad
	goto Y
Z:
	m.StepsLeft = c - 1
	b0 = Fn7448(m, B, r)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ag = B
		ah = r
		ai = ac
		aj = 0
		goto c
	}
	D = b0
	goto aa
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+256))
	b4 = *(*int32)(unsafe.Add(a, _consts[38]))
	t = b4
	E = b3
	goto ac
ad:
	aH = b5
	goto ae
af:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(C == 1) != 0 {
		goto am
	}
	ae = t
an:
	b9 = m.G1
	if b9 == 0 {
		goto ao
	}
ap:
	af = ae
	goto ag
am:
	m.StepsLeft = c - 1
	b7 = Fn7939(m, 16824143, 13)
	a = m.M
	c = m.StepsLeft
	aI = 1
	b8 = m.G1
	if b8 == aI {
		ag = D
		ah = t
		ai = E
		aj = aI
		goto c
	}
	ae = b7
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[38])) = ae
	goto ap
ah:
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	goto ai
aj:
	aJ = 1
	m.StepsLeft = c - 1
	cc = Fn8625(m, E, af, aJ, s)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == aJ {
		ag = D
		ah = af
		ai = E
		aj = 2
		goto c
	}
	goto ak
al:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(q)+240)))
	cg = cf | 4096
	*(*uint16)(unsafe.Add(a, uint32(q)+240)) = uint16(cg)
	m.G0 = s + 16
	goto d
u:
	Q = -1
	goto b
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL + 1
	ct = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(ct+aL))) = uint8(h)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = aM
	G = base.B2i32(cu < aM)
	goto x
y:
	if G != 0 {
		aS = F
		aT = G
		goto E
	}
	aN = F << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	cw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	H = aN
	I = cw
	goto z
A:
	cy = m.G1
	if cy == 2 {
		goto aq
	}
	J = I
	al = H
	am = 1
ar:
	cG = m.G1
	cH = m.G1
	if cH == 2 {
		goto as
	}
	aO = 0
at:
	if base.B2i32(cG == 0)|base.B2i32(aO == 0) != 0 {
		goto au
	}
	aQ = J
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c0 = m.G1
	if c0 == 1 {
		R = h
		S = H
		T = I
		U = i
		V = g
		W = j
		X = k
		Y = 2
		goto a
	}
	ao = aR
	goto B
aq:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	J = cD
	al = cE
	am = cF
	goto ar
ax:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aP
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = J
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	aR = 0
	goto e
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aO = cN
	goto at
au:
	aP = 0
	m.StepsLeft = c - 1
	cO = Fn4613(m, J, al, am, aP)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto ax
	}
	aQ = cO
	goto av
aw:
	aR = aQ
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	goto D
F:
	aU = 1
	ap = g - aU
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aV = ap + c3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	if g == aU {
		Q = h
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = ap + c4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	K = aW
	v = ap
	w = aq
	ar = aV
	as = base.B2i32(aq < aW)
	goto G
H:
	if as != 0 {
		a2 = K
		a3 = w
		a4 = ar
		goto M
	}
	aX = K
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = aX << 1
	c6 = base.B2i32(x <= w)
	if x <= w {
		aX = x
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = x
	N = c7
	at = c6
	goto I
J:
	c9 = m.G1
	if c9 == 2 {
		goto az
	}
	O = N
	av = L
	aw = 1
aA:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aB
	}
	aY = 0
aC:
	if base.B2i32(dh == 0)|base.B2i32(aY == 0) != 0 {
		goto aD
	}
	a0 = O
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dB = m.G1
	if dB == 1 {
		R = h
		S = L
		T = v
		U = N
		V = g
		W = at
		X = as
		Y = 3
		goto a
	}
	P = a1
	goto K
az:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	df = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+8))
	O = de
	av = df
	aw = dg
	goto aA
aG:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aZ
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = O
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	a1 = 0
	goto f
aB:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aY = do
	goto aC
aD:
	aZ = 0
	m.StepsLeft = c - 1
	dp = Fn4613(m, O, av, aw, aZ)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aG
	}
	a0 = dp
	goto aE
aF:
	a1 = a0
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	dD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a6 = P
	a7 = dE
	a8 = dD
	goto P
N:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a5 = dG
	goto O
Q:
	if v == 0 {
		Q = h
		goto b
	}
	base.MemoryCopy(m, a6+(a7-v), a8-g+1, v)
	goto R
S:
	m.G0 = o + 16
	m.StepsLeft = c
	return Q
}
func Fn1047(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cn, co, cp, cq, cr, r, cs, ct, cu, cv, cw, cx, cy, H, bf int32
	var I, x, ah, y, bg, cz, cA, cB, cC, cD, cE, cF, g, cG, cH, aB int32
	var bh, cI, aC, bi, cJ, cK, ai, J, cL, cM, aD, bj, cN, bk, cO, cP int32
	var bl, cQ, aj, cR, bm, K, cS, cT, cU, cV, cW, z, cX, cY, cZ, c0 int32
	var c1, c2, ak, aE, aF, aG, aH, bn, c3, c4, c5, c6, c7, c8, c9, bo int32
	var da, db, aI, dc, bp, dd, de, bq, df, dg, dh, di, dj, dk, dl, A int32
	var dm, dn, do, br, dp, aJ, dq, c, aK, dr, bs, ds, dt, du, dv, dw int32
	var bt, dx, dy, d, bu, dz, dA, dB, dC, dD, dE, dF, B, dG, L, dH int32
	var aL, N, dI, bv, aM, dJ, bw, dK, dL, dM, bx, dN, s, dO, dP, dQ int32
	var by, dR, O, dS, dT, dU, aN, dV, dW, al, dX, dY, dZ, aO, aP, d0 int32
	var d1, aQ, d2, d3, d4, P, Q, R, d5, d6, d7, d8, d9, ea, bz, eb int32
	var ec, ed, bA, bB, ee, S, ef, eg, am, eh, bC, an, bD, ao, aR, aS int32
	var ei, bE, ej, ek, el, em, en, bF, eo, ep, ap, bG, eq, aT, er, es int32
	var et, eu, ev, ew, ex, ey, bH, ez, eA, aU, eB, bI, eC, eD, aV, eE int32
	var eF, eG, eH, eI, eJ, bJ, eK, eL, eM, bK, eN, bL, aq, ar, h, eO int32
	var bM, eP, eQ, eR, eS, eT, bN, eU, eV, e, bO, eW, eX, eY, eZ, e0 int32
	var e1, e2, C, e3, T, e4, aW, U, e5, bP, aX, e6, bQ, e7, e8, e9 int32
	var bR, fa, t, fb, fc, fd, bS, fe, V, ff, fg, fh, aY, fi, fj, as int32
	var fk, fl, fm, aZ, a0, fn, fo, a1, fp, fq, fr, W, X, Y, fs, ft int32
	var fu, fv, fw, fx, bT, fy, fz, fA, bU, fB, a2, fC, a3, fD, bV, bW int32
	var D, Z, bX, bY, fE, bZ, b0, b1, fF, fG, a4, at, E, au, fH, fI int32
	var fJ, u, fK, b2, fL, av, aa, fM, fN, b3, fO, fP, fQ, fR, fS, b4 int32
	var fT, fU, aw, b5, fV, fW, fX, fY, fZ, f0, f1, b6, f2, f3, ax, f4 int32
	var b7, a5, f5, f6, F, f7, b8, f8, b9, f9, ga, gb, gc, gd, ge, ca int32
	var gf, gg, gh, cb, gi, cc, cd, ay, gj, gk, gl, a6, gm, ce, gn, gp int32
	var gq, gr, gs, cf, gt, gu, f, cg, gv, gw, gx, gy, gz, gA, gB, G int32
	var gC, ab, gD, a7, ac, gE, ch, a8, gF, ci, gG, gH, gI, cj, gJ, v int32
	var gK, gL, gM, ck, gN, ad, gO, gP, gQ, a9, gR, gS, az, gT, gU, gV int32
	var ba, bb, gW, gX, bc, gY, gZ, g0, ae, af, ag, g1, g2, g3, g4, g5 int32
	var g6, cl, g7, g8, g9, cm, ha, bd, hb, be, hc, aA, hd, i, j, k int32
	var l, n, o, p, he, hf, hg, hh, hi, hj, w, hk, hl, hm int32
	q = 0
	cn = m.G1
	if cn == 2 {
		goto t
	}
	H = l0
	bf = q
	I = q
	x = q
	ah = q
	y = q
	bg = q
u:
	cz = m.G1
	if cz == 2 {
		goto v
	}
	g = q
w:
	cG = m.G1
	if cG == 0 {
		goto x
	}
	ai = bf
	J = bg
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	aj = ai
A:
	cR = m.G1
	bm = 0
	if base.B2i32(cR == bm)|base.B2i32(g == bm) != 0 {
		goto B
	}
	aJ = H
C:
	dq = m.G1
	if dq == 0 {
		aA = aJ
		goto e
	}
	c = aJ
	aK = aj
D:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	S = aK
F:
	ef = m.G1
	if ef == 0 {
		goto G
	}
	am = ah
H:
	eh = m.G1
	if eh == 0 {
		goto I
	}
	ao = S
	aR = I
	aS = am
J:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	bL = aS
L:
	aq = ao
	ar = aR
	h = bL
i:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	a2 = aq
N:
	fC = m.G1
	if fC == 0 {
		goto O
	}
	bV = ar
	bW = x
P:
	D = a2
	Z = bV
	bX = bW
	bY = y
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = m.G1
	if fE == 0 {
		goto R
	}
	at = Z
	E = bX
	au = bY
S:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	u = at
U:
	fK = m.G1
	if fK == 0 {
		goto V
	}
	av = D
	aa = au
W:
	fM = m.G1
	if fM|av != 0 {
		goto X
	}
	cd = 1
	ay = u<<(uint(cd)%32) | cd
Y:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	a6 = ay
aa:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	bd = a6
ac:
	hb = m.G1
	if hb == 0 {
		goto ad
	}
ae:
	aA = c
e:
	hd = m.G1
	if hd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 28
	cr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = cs
	bf = cy
	I = ct
	x = cu
	ah = cv
	y = cw
	bg = cx
	goto u
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = p
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = J
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 28
	m.StepsLeft = b
	return 0
v:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	g = cF
	goto w
x:
	cH = m.G0
	aB = 16
	bh = cH - aB
	m.G0 = bh
	cI = m.G0
	aC = cI - aB
	m.G0 = aC
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bi
	cJ = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	cK = Fn8588(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + aB
	ai = base.B2i32(cK != 0)
	J = bh
	goto y
z:
	if ai != 0 {
		c = H
		aK = ai
		goto D
	}
	cM = m.G0
	aD = cM - 16
	m.G0 = aD
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bj
	cN = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	bk = Fn8605(m, cN)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto ag
	}
	bl = 0
ah:
	m.G0 = aD + 16
	m.StepsLeft = b - 1
	cQ = Fn7945(m, bl)
	a = m.M
	b = m.StepsLeft
	aj = cQ
	goto A
ag:
	cO = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+32)))
	bl = cP
	goto ah
B:
	K = 0
	cS = m.G1
	if cS == 2 {
		goto ai
	}
	ak = H
	aE = aj
	aF = K
	aG = K
	aH = K
	bn = K
aj:
	c3 = m.G1
	if c3 == 2 {
		goto ak
	}
	bo = K
al:
	da = m.G1
	if da == 0 {
		goto am
	}
	aI = bn
an:
	dc = m.G1
	bp = 0
	if base.B2i32(dc == bp)|base.B2i32(bo == bp) != 0 {
		goto ao
	}
	bq = ak
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dp = m.G1
	if dp == 1 {
		i = H
		j = aj
		k = I
		l = x
		n = ah
		o = y
		p = 0
		goto a
	}
	aJ = br
	goto C
ai:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 24
	cW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ak = cX
	aE = cY
	aF = cZ
	aG = c0
	aH = c1
	bn = c2
	goto aj
ar:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aI
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 24
	br = 0
	goto j
ak:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bo = c9
	goto al
am:
	m.StepsLeft = b - 1
	db = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	aI = db
	goto an
ao:
	m.StepsLeft = b - 1
	dd = Fn3843(m, ak, aE, aF, aG, aH, aI)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto ar
	}
	bq = dd
	goto ap
aq:
	br = bq
	goto j
E:
	bs = 0
	ds = m.G1
	if ds == 2 {
		goto as
	}
	d = c
	bu = bs
at:
	dz = m.G1
	if dz == 2 {
		goto au
	}
	B = bs
av:
	dG = m.G1
	if dG != 0 {
		goto aw
	}
	L = base.B2i32(d == 0)
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	N = L
az:
	dI = m.G1
	if N != 0 {
		goto aA
	}
	bv = 1
aB:
	aM = 0
	dJ = m.G1
	if base.B2i32(dJ == aM)|base.B2i32(B == aM) != 0 {
		goto aC
	}
	bw = aM
aD:
	if bw != 0 {
		goto aE
	}
aF:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(B == 1) != 0 {
		goto aG
	}
	s = N
aH:
	dO = m.G1
	if dO == 0 {
		goto aI
	}
	O = s
f:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(B == 2) != 0 {
		goto aJ
	}
aK:
	dU = m.G1
	if dU == 0 {
		goto aL
	}
	aN = O
aM:
	dV = m.G1
	if dV == 0 {
		goto aN
	}
	al = d
aO:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(B == 3) != 0 {
		goto aP
	}
aQ:
	dZ = m.G1
	if dZ == 0 {
		goto aR
	}
	aO = al
	aP = aN
k:
	d0 = m.G1
	if d0 == 0 {
		goto aS
	}
	aQ = aO
aT:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(B == 4) != 0 {
		goto aU
	}
aV:
	d4 = m.G1
	if d4 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = 1
	ee = m.G1
	if ee == bB {
		i = c
		j = aK
		k = I
		l = x
		n = ah
		o = y
		p = bB
		goto a
	}
	S = bA
	goto F
as:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bt)))
	dy = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	d = dx
	bu = dy
	goto at
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = R
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = P
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = Q
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bA = 0
	goto l
au:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	B = dF
	goto av
aw:
	L = bu
	goto ax
ay:
	if L != 0 {
		O = L
		goto f
	}
	if d&3 != 0 {
		O = L
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&2048 != 0 {
		O = aL
		goto f
	}
	N = base.B2i32(aL&16415 != 16389)
	goto az
aA:
	bv = dI
	goto aB
aC:
	bw = bv
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		P = d
		Q = N
		R = 0
		goto b
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	dM = Fn4021(m, d, 17317276)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dN = m.G1
	if dN == bx {
		P = d
		Q = N
		R = bx
		goto b
	}
	s = dM
	goto aH
aI:
	if s == 0 {
		aN = s
		goto aM
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dP&1 == 0 {
		aO = d
		aP = s
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+16)))
	dR = base.B2i32(by&1 == 0)
	if by&1 == 0 {
		aO = dR
		aP = s
		goto k
	}
	bA = s
	goto l
aJ:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		P = d
		Q = O
		R = 2
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dW = *(*int32)(unsafe.Add(a, _consts[39]))
	al = dW
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		P = al
		Q = aN
		R = 3
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	d1 = *(*int32)(unsafe.Add(a, _consts[39]))
	aQ = d1
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3993(m, aQ, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		P = aQ
		Q = aP
		R = 4
		goto b
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	eg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	am = eg
	goto H
I:
	if am != 0 {
		aq = S
		ar = I
		h = am
		goto i
	}
	bC = 0
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	bD = base.B2i32(an == 2)
	if an == 2 {
		aq = an
		ar = bD
		h = bC
		goto i
	}
	ao = an
	aR = bD
	aS = bC
	goto J
K:
	bE = 0
	ej = m.G1
	if ej == 2 {
		goto aX
	}
	ap = ao
	bG = bE
aY:
	eq = m.G1
	if eq != 0 {
		goto aZ
	}
	aT = 0
a0:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto a1
	}
	bH = bE
a2:
	if base.B2i32(er == 0)|base.B2i32(bH == 0) != 0 {
		goto a3
	}
	aU = ap
a4:
	eB = m.G1
	if eB == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eN = m.G1
	if eN == 1 {
		i = c
		j = ao
		k = aR
		l = x
		n = aS
		o = y
		p = 2
		goto a
	}
	bL = bK
	goto L
a6:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ap
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aT
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 8
	bK = 0
	goto m
aX:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	ep = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ap = eo
	bG = ep
	goto aY
aZ:
	aT = bG
	goto a0
a1:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bH = ey
	goto a2
a3:
	m.StepsLeft = b - 1
	ez = Fn3568(m, ap)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a6
	}
	aU = ez
	goto a4
a5:
	if aU < 0 {
		aV = aT
		goto n
	}
	bI = aU & 16777215
	eC = *(*int32)(unsafe.Add(a, _consts[40]))
	if eC <= bI {
		aV = 0
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[41])))
	aV = eD
n:
	bK = aV
	goto m
M:
	bM = 0
	eP = m.G1
	if eP == 2 {
		goto a7
	}
	e = c
	bO = bM
a8:
	eW = m.G1
	if eW == 2 {
		goto a9
	}
	C = bM
ba:
	e3 = m.G1
	if e3 != 0 {
		goto bb
	}
	T = base.B2i32(e == 0)
bc:
	e4 = m.G1
	if e4 == 0 {
		goto bd
	}
	U = T
be:
	e5 = m.G1
	if U != 0 {
		goto bf
	}
	bP = 1
bg:
	aX = 0
	e6 = m.G1
	if base.B2i32(e6 == aX)|base.B2i32(C == aX) != 0 {
		goto bh
	}
	bQ = aX
bi:
	if bQ != 0 {
		goto bj
	}
bk:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(C == 1) != 0 {
		goto bl
	}
	t = U
bm:
	fb = m.G1
	if fb == 0 {
		goto bn
	}
	V = t
g:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(C == 2) != 0 {
		goto bo
	}
bp:
	fh = m.G1
	if fh == 0 {
		goto bq
	}
	aY = V
br:
	fi = m.G1
	if fi == 0 {
		goto bs
	}
	as = e
bt:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(C == 3) != 0 {
		goto bu
	}
bv:
	fm = m.G1
	if fm == 0 {
		goto bw
	}
	aZ = as
	a0 = aY
o:
	fn = m.G1
	if fn == 0 {
		goto bx
	}
	a1 = aZ
by:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(C == 4) != 0 {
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
p:
	fB = m.G1
	if fB == 1 {
		i = c
		j = aq
		k = ar
		l = x
		n = h
		o = y
		p = 3
		goto a
	}
	a2 = bU
	goto N
a7:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bN)))
	eV = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	e = eU
	bO = eV
	goto a8
c:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = Y
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = W
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = X
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	bU = 0
	goto p
a9:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	C = e2
	goto ba
bb:
	T = bO
	goto bc
bd:
	if T != 0 {
		V = T
		goto g
	}
	if e&3 != 0 {
		V = T
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&2048 != 0 {
		V = aW
		goto g
	}
	U = base.B2i32(aW&16415 != 16389)
	goto be
bf:
	bP = e5
	goto bg
bh:
	bQ = bP
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		W = e
		X = U
		Y = 0
		goto c
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	e9 = Fn4021(m, e, 17317276)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fa = m.G1
	if fa == bR {
		W = e
		X = U
		Y = bR
		goto c
	}
	t = e9
	goto bm
bn:
	if t == 0 {
		aY = t
		goto br
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fc&1 == 0 {
		aZ = e
		a0 = t
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+16)))
	fe = base.B2i32(bS&1 == 0)
	if bS&1 == 0 {
		aZ = fe
		a0 = t
		goto o
	}
	bU = t
	goto p
bo:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		W = e
		X = V
		Y = 2
		goto c
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	fj = *(*int32)(unsafe.Add(a, _consts[39]))
	as = fj
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3993(m, as, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		W = as
		X = aY
		Y = 3
		goto c
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	fo = *(*int32)(unsafe.Add(a, _consts[39]))
	a1 = fo
	goto by
bz:
	m.StepsLeft = b - 1
	Fn3993(m, a1, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		W = a1
		X = a0
		Y = 4
		goto c
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	fD = base.B2i32(a3 == 2)
	if a3 == 2 {
		aA = c
		goto e
	}
	bV = a3
	bW = fD
	goto P
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if b0 <= bZ {
		aA = c
		goto e
	}
	b1 = Z + 16
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if fF&32 != 0 {
		goto bC
	}
	a4 = b1
bD:
	at = a4 + bZ
	E = b0 + a4
	au = J + 12
	goto S
bC:
	fG = *(*int32)(unsafe.Add(a, uint32(b1)))
	a4 = fG
	goto bD
T:
	m.StepsLeft = b - 1
	fI = Fn3611(m, at, E, au, h)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = c
		j = D
		k = at
		l = E
		n = h
		o = au
		p = 4
		goto a
	}
	u = fI
	goto U
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b2 + fL
	av = base.B2i32(1073741823 < uint32(u))
	aa = b2
	goto W
X:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 5) != 0 {
		goto bE
	}
	cc = av
bF:
	ay = cc
	goto Y
bE:
	b3 = 0
	fO = m.G1
	if fO == 2 {
		goto bG
	}
	aw = u
	b5 = b3
bH:
	fV = m.G1
	if fV == 2 {
		goto bI
	}
	b6 = b3
bJ:
	f2 = m.G1
	if f2 == 0 {
		goto bK
	}
	ax = b5
bL:
	f4 = m.G1
	b7 = 0
	if base.B2i32(f4 == b7)|base.B2i32(b6 == b7) != 0 {
		goto bM
	}
	F = ax
bN:
	f7 = m.G1
	if f7 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gi = m.G1
	if gi == 1 {
		i = c
		j = av
		k = u
		l = E
		n = h
		o = aa
		p = 5
		goto a
	}
	cc = cb
	goto bF
bG:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(b4)))
	fU = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aw = fT
	b5 = fU
	goto bH
bP:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aw
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ax
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	cb = 0
	goto q
bI:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	b6 = f1
	goto bJ
bK:
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = f3
	goto bL
bM:
	a5 = 1
	m.StepsLeft = b - 1
	f5 = Fn3252(m, ax, a5, a5)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == a5 {
		goto bP
	}
	F = f5
	goto bN
bO:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b8&16384 != 0 {
		goto bQ
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = aw
	b9 = 1
bR:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = b9
	cb = F
	goto q
bQ:
	*(*int32)(unsafe.Add(a, uint32(F))) = b8&-16744449 | 32768
	b9 = aw
	goto bR
Z:
	m.StepsLeft = b - 1
	gk = Fn8777(m, ay)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		i = c
		j = ay
		k = u
		l = E
		n = h
		o = aa
		p = 6
		goto a
	}
	a6 = gk
	goto aa
ab:
	ce = 0
	gn = m.G1
	if gn == 2 {
		goto bS
	}
	f = c
	cg = ce
bT:
	gv = m.G1
	if gv == 2 {
		goto bU
	}
	G = ce
bV:
	gC = m.G1
	if gC != 0 {
		goto bW
	}
	ab = base.B2i32(f == 0)
bX:
	gD = m.G1
	if gD == 0 {
		goto bY
	}
	ac = ab
bZ:
	gE = m.G1
	if ac != 0 {
		goto b0
	}
	ch = 1
b1:
	a8 = 0
	gF = m.G1
	if base.B2i32(gF == a8)|base.B2i32(G == a8) != 0 {
		goto b2
	}
	ci = a8
b3:
	if ci != 0 {
		goto b4
	}
b5:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(G == 1) != 0 {
		goto b6
	}
	v = ac
b7:
	gK = m.G1
	if gK == 0 {
		goto b8
	}
	ad = v
h:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(G == 2) != 0 {
		goto b9
	}
ca:
	gQ = m.G1
	if gQ == 0 {
		goto cb
	}
	a9 = ad
cc:
	gR = m.G1
	if gR == 0 {
		goto cd
	}
	az = f
ce:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(G == 3) != 0 {
		goto cf
	}
cg:
	gV = m.G1
	if gV == 0 {
		goto ch
	}
	ba = az
	bb = a9
r:
	gW = m.G1
	if gW == 0 {
		goto ci
	}
	bc = ba
cj:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(G == 4) != 0 {
		goto ck
	}
cl:
	g0 = m.G1
	if g0 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ha = m.G1
	if ha == 1 {
		i = c
		j = a6
		k = u
		l = E
		n = h
		o = aa
		p = 7
		goto a
	}
	bd = cm
	goto ac
bS:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 8
	gs = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(cf)))
	gu = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	f = gt
	cg = gu
	goto bT
d:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = ag
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ae
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = af
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	cm = 0
	goto s
bU:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	G = gB
	goto bV
bW:
	ab = cg
	goto bX
bY:
	if ab != 0 {
		ad = ab
		goto h
	}
	if f&3 != 0 {
		ad = ab
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7&2048 != 0 {
		ad = a7
		goto h
	}
	ac = base.B2i32(a7&16415 != 16389)
	goto bZ
b0:
	ch = gE
	goto b1
b2:
	ci = ch
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn7564(m, f)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		ae = f
		af = ac
		ag = 0
		goto d
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	gI = Fn4021(m, f, 17317276)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gJ = m.G1
	if gJ == cj {
		ae = f
		af = ac
		ag = cj
		goto d
	}
	v = gI
	goto b7
b8:
	if v == 0 {
		a9 = v
		goto cc
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if gL&1 == 0 {
		ba = f
		bb = v
		goto r
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+16)))
	gN = base.B2i32(ck&1 == 0)
	if ck&1 == 0 {
		ba = gN
		bb = v
		goto r
	}
	cm = v
	goto s
b9:
	m.StepsLeft = b - 1
	Fn4103(m, f)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		ae = f
		af = ad
		ag = 2
		goto d
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	gS = *(*int32)(unsafe.Add(a, _consts[39]))
	az = gS
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3993(m, az, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		ae = az
		af = a9
		ag = 3
		goto d
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	gX = *(*int32)(unsafe.Add(a, _consts[39]))
	bc = gX
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn3993(m, bc, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		ae = bc
		af = bb
		ag = 4
		goto d
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	hc = base.B2i32(be != 2)
	if be != 2 {
		D = bd
		Z = be
		bX = hc
		bY = aa
		goto Q
	}
	goto ae
af:
	m.G0 = J + 16
	m.StepsLeft = b
	return aA
}
func Fn1135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bz, bA, bB, bC, bD, f, bE, bF, bG, bH, bI, bJ, bK, bL, d int32
	var c, aP, aQ, aR, D, s, n, bM, bN, bO, bP, bQ, bR, bS, t, bT int32
	var bU, aS, bV, ai, u, o, bW, aj, bX, bY, aT, aU, aV, aW, v, bZ int32
	var ak, b0, b1, aX, E, b2, al, aY, b3, b4, am, aZ, b5, b6, an, a0 int32
	var b7, b8, a1, F, b9, ao, ap, w, a2, ca, cb, cc, cd, a3, G, e int32
	var p, j, ce, a4, a5, cf, cg, ch, ci, cj, a6, ck, cl, H, a7, cm int32
	var aq, cn, co, cp, cq, cr, cs, ct, cu, a8, cv, cw, ar, cx, a9, cy int32
	var cz, as, cA, cB, cC, cD, cE, cF, ba, cG, cH, cI, bb, cJ, x, cK int32
	var I, cL, J, K, L, cM, bc, cN, cO, cP, cQ, cR, y, cS, cT, cU int32
	var cV, cW, at, au, av, N, bd, cX, cY, cZ, c0, c1, c2, c3, be, c4 int32
	var c5, aw, c6, z, g, c7, ax, ay, c8, bf, c9, da, bg, db, O, q int32
	var dc, bh, bi, az, bj, bk, dd, de, df, bl, k, dg, dh, di, dj, dk int32
	var dl, dm, A, dn, do, dp, bm, bn, dq, P, dr, bo, aA, aB, aC, ds int32
	var dt, Q, du, dv, dw, dx, dy, dz, R, dA, dB, dC, dD, S, aD, aE int32
	var T, dE, dF, dG, dH, dI, dJ, dK, U, dL, dM, bp, dN, bq, dO, dP int32
	var V, dQ, dR, br, dS, aF, dT, dU, dV, aG, aH, dW, dX, dY, dZ, d0 int32
	var d1, W, d2, d3, d4, d5, d6, r, l, aI, aJ, aK, aL, aM, d7, X int32
	var d8, d9, ea, eb, bs, B, ec, aN, ed, bt, bu, bv, Y, C, aO, ee int32
	var ef, bw, eg, eh, bx, by, Z, ei, aa, ab, ac, ad, ae, af, ag, ah int32
	var ej, ek, el, em, en, eo, h, ep, eq, er int32
	i = 0
	bz = m.G1
	if bz == 2 {
		goto p
	}
	d = l0
	c = l1
	aP = i
	aQ = i
	aR = i
	D = i
	s = i
	n = i
q:
	bM = m.G1
	if bM == 2 {
		goto r
	}
	t = i
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	ai = aP
	u = aQ
	o = aR
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	aj = ai
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	G = c
	e = aj
	p = u
	j = D
y:
	ce = m.G1
	a4 = 0
	if base.B2i32(ce == a4)|base.B2i32(t == a4) != 0 {
		goto z
	}
	x = s
A:
	cK = m.G1
	if cK != 0 {
		goto B
	}
	I = base.B2i32(p&-3 == 0)
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	J = I
	K = p
	L = n
E:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
	P = J
G:
	dr = m.G1
	bo = 0
	if base.B2i32(dr == bo)&base.B2i32(bo < P) != 0 {
		Y = d
		C = P
		aO = e
		goto f
	}
	aA = P
	aB = K
	aC = L
H:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	Q = d
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(t == 2) != 0 {
		goto K
	}
L:
	d6 = m.G1
	if d6 == 0 {
		goto M
	}
	r = Q
	l = aA
	aI = e
	aJ = aB
	aK = j
	aL = x
	aM = aC
g:
	d7 = m.G1
	if d7 != 0 {
		goto N
	}
	X = base.B2i32(l&1 == 0)
O:
	d8 = m.G1
	if X|d8 != 0 {
		goto P
	}
	B = l >> 1
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	bu = B
	bv = X
S:
	Y = r
	C = bu
	aO = bv
f:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	by = aO
U:
	Z = by
c:
	ei = m.G1
	if ei == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bE
	c = bL
	aP = bF
	aQ = bG
	aR = bH
	D = bI
	s = bJ
	n = bK
	goto q
b:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ah
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ag
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 32
	m.StepsLeft = b
	return 0
r:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	t = bS
	goto s
t:
	bU = m.G0
	aS = bU - 16
	m.G0 = aS
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = -1
	u = base.B2i32(bV&1 == 0)
	o = aS
	goto u
v:
	if u != 0 {
		Z = ai
		goto c
	}
	aj = base.B2i32(c == 0)
	goto w
x:
	if aj != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bY & 31
W:
	aW = aV - 5
	switch aW {
	case 0:
		w = c
	default:
		r = d
		l = c
		aI = aW
		aJ = u
		aK = D
		aL = s
		aM = n
		goto g
	case 15:
		goto X
	}
Y:
	a2 = w + 16
	ca = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if cc&32 != 0 {
		goto Z
	}
	a3 = a2
aa:
	G = w
	e = a3
	p = ca
	j = cb
	goto y
X:
	v = 0
	bZ = m.G0
	ak = bZ - 16
	if c == v {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0&31 != 20 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ap = b1
i:
	w = ap
	goto Y
h:
	aT = base.I32_rotl(c, int32(31))
	if uint32(aT) <= 5 {
		goto ab
	}
ac:
	aV = c&1 | 20
	goto W
ab:
	aU = int32(1) << (uint(aT) % 32) & 43
	if aU != 0 {
		r = d
		l = c
		aI = aU
		aJ = u
		aK = D
		aL = s
		aM = n
		goto g
	}
	goto ac
d:
	if 44799 < uint32(c) {
		goto ad
	}
	aX = 8
ae:
	E = int32(uint32(c) >> (uint(aX) % 32))
	if E == 0 {
		ao = v
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(b2) <= uint32(E) {
		ao = v
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	aY = al + 20
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if b3&1 == 0 {
		goto af
	}
	am = aY
ag:
	aZ = int32(uint32(E) >> 9)
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(b5) <= uint32(aZ) {
		F = v
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = *(*int32)(unsafe.Add(a, uint32(b6+aZ<<2)))
	if an == 0 {
		F = v
		goto k
	}
	a0 = an + 20
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if b7&1 != 0 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = b8
ai:
	F = a1 + E&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	if F == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	ao = b9
j:
	ap = ao
	goto i
ad:
	aX = 12
	goto ae
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	am = b4
	goto ag
ah:
	a1 = a0
	goto ai
aj:
	ap = 0
	goto i
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cd
	goto aa
z:
	a5 = 0
	cf = m.G1
	if cf == 2 {
		goto ak
	}
	H = G
	a7 = a5
al:
	cm = m.G1
	if cm != 0 {
		goto am
	}
	aq = 0
an:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto ao
	}
	a8 = a5
ap:
	if base.B2i32(cn == 0)|base.B2i32(a8 == 0) != 0 {
		goto aq
	}
	ar = H
ar:
	cx = m.G1
	if cx == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cJ = m.G1
	if cJ == 1 {
		aa = d
		ab = G
		ac = e
		ad = p
		ae = j
		af = s
		ag = n
		ah = 0
		goto b
	}
	x = bb
	goto A
at:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = H
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aq
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	bb = 0
	goto l
ak:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(a6)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	H = ck
	a7 = cl
	goto al
am:
	aq = a7
	goto an
ao:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a8 = cu
	goto ap
aq:
	m.StepsLeft = b - 1
	cv = Fn3568(m, H)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto at
	}
	ar = cv
	goto ar
as:
	if ar < 0 {
		as = aq
		goto m
	}
	a9 = ar & 16777215
	cy = *(*int32)(unsafe.Add(a, _consts[40]))
	if cy <= a9 {
		as = 0
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9<<4)+uint32(_consts[41])))
	as = cz
m:
	bb = as
	goto l
B:
	I = G
	goto C
D:
	if I != 0 {
		aA = I
		aB = p
		aC = n
		goto H
	}
	J = p + 20
	K = e + j
	L = d + 16
	goto E
F:
	bc = 0
	cN = m.G1
	if cN == 2 {
		goto au
	}
	at = J
	au = e
	av = K
	N = L
	bd = bc
av:
	cX = m.G1
	if cX == 2 {
		goto aw
	}
	be = bc
ax:
	c4 = m.G1
	if c4 == 0 {
		goto ay
	}
	z = at
	g = bd
az:
	c7 = m.G1
	if c7 == 0 {
		goto aA
	}
	ax = au
	ay = av
aB:
	c8 = m.G1
	bf = 0
	if base.B2i32(c8 == bf)|base.B2i32(be == bf) != 0 {
		goto aC
	}
	bg = z
aD:
	db = m.G1
	if db == 0 {
		goto aE
	}
	bl = bg
aF:
	k = bl
a:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bn = 1
	dq = m.G1
	if dq == bn {
		aa = d
		ab = J
		ac = e
		ad = K
		ae = j
		af = x
		ag = L
		ah = bn
		goto b
	}
	P = bm
	goto G
au:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	at = cS
	au = cW
	av = cT
	N = cU
	bd = cV
	goto av
aH:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	bm = 0
	goto n
aw:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	be = c3
	goto ax
ay:
	c5 = m.G0
	aw = c5 - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(at+68)))
	z = c6
	g = aw
	goto az
aA:
	if z != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = au
		ax = g + 8
		ay = g + 4
		goto aB
	}
	k = -217
	goto a
aC:
	m.StepsLeft = b - 1
	c9 = Fn7464(m, z, ax, ay)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aH
	}
	bg = c9
	goto aD
aE:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O == 0 {
		goto aI
	}
	q = *(*int32)(unsafe.Add(a, uint32(O+8)))
	switch q {
	case 0:
		k = -11
		goto a
	case 1:
		goto aJ
	default:
	}
	if q < 0 {
		goto aK
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O+20)))
	if N == 0 {
		goto o
	}
	bi = q + 1
	az = bh + q<<2 - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = bi - 1
	if bj <= 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(az)))
	dd = *(*int32)(unsafe.Add(a, uint32(N+8)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+bk<<2)))
	if de == -1 {
		bi = bj
		az = az - 4
		goto aL
	}
	k = bk
	goto a
aI:
	k = -217
	goto a
aJ:
	dc = *(*int32)(unsafe.Add(a, uint32(O+16)))
	k = dc
	goto a
aK:
	k = q
	goto a
o:
	df = *(*int32)(unsafe.Add(a, uint32(bh+q<<2-4)))
	bl = df
	goto aF
aG:
	m.G0 = g + 16
	bm = k
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	dt = *(*int32)(unsafe.Add(a, _consts[44]))
	Q = dt
	goto J
K:
	dv = m.G1
	if dv == 2 {
		goto aM
	}
	S = x
	aD = Q
	aE = 16811609
	T = o
aN:
	dE = m.G1
	if dE == 2 {
		goto aO
	}
	U = 0
aP:
	dL = m.G1
	if dL == 0 {
		goto aQ
	}
aR:
	dN = m.G1
	bq = 0
	if base.B2i32(dN == bq)|base.B2i32(U == bq) != 0 {
		goto aS
	}
	V = S
aT:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(U == 1) != 0 {
		goto aU
	}
	aF = V
aV:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(U == 2) != 0 {
		goto aW
	}
aX:
	dV = m.G1
	if dV == 0 {
		goto aY
	}
aZ:
	d5 = m.G1
	if d5 == 1 {
		aa = Q
		ab = aA
		ac = e
		ad = aB
		ae = j
		af = x
		ag = aC
		ah = 2
		goto b
	}
	goto L
aM:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	dB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dA
	aD = dB
	aE = dC
	T = dD
	goto aN
e:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aH
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = T
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	goto aZ
aO:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	U = dK
	goto aP
aQ:
	dM = m.G0
	bp = dM - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = T
	goto aR
aS:
	m.StepsLeft = b - 1
	dO = Fn7439(m, S, aE, T)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aG = S
		aH = 0
		goto e
	}
	V = dO
	goto aT
aU:
	m.StepsLeft = b - 1
	dR = Fn3997(m, aD, V)
	a = m.M
	b = m.StepsLeft
	br = 1
	dS = m.G1
	if dS == br {
		aG = V
		aH = br
		goto e
	}
	aF = dR
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4122(m, aF)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aG = aF
		aH = 2
		goto e
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	X = aI
	goto O
P:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(t == 3) != 0 {
		goto a0
	}
	bs = l
a1:
	B = bs
	goto Q
a0:
	m.StepsLeft = b - 1
	ea = Fn5901(m, l)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		aa = r
		ab = l
		ac = X
		ad = aJ
		ae = aK
		af = aL
		ag = aM
		ah = 3
		goto b
	}
	bs = ea
	goto a1
R:
	aN = -1
	if 0 <= B {
		Y = r
		C = B
		aO = aN
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bt = ed + B
	if bt < 0 {
		Z = aN
		goto c
	}
	bu = bt
	bv = aN
	goto S
T:
	ef = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if ef <= C {
		Z = -1
		goto c
	}
	bw = -1
	eg = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+C<<2)))
	if eh == bw {
		goto a2
	}
	bx = C
a3:
	by = bx
	goto U
a2:
	bx = bw
	goto a3
V:
	m.G0 = o + 16
	m.StepsLeft = b
	return Z
}
func Fn1232(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, b, R, S int32
	var T, U, V, az, aA, aB, aC, aD, aE, aF, h, aG, L, d, aH, aI int32
	var W, j, aJ, u, X, N, v, w, O, k, aK, aL, x, aM, Y, aN int32
	var aO, aP, aQ, Z, aa, y, l, aR, ab, z, A, aS, aT, B, aU, ac int32
	var aV, aW, aX, aY, ad, ae, C, n, aZ, af, D, E, a0, a1, F, a2 int32
	var a3, a4, a5, a6, ag, ah, G, o, a7, ai, H, I, a8, a9, J, ba int32
	var bb, bc, bd, be, aj, ak, P, Q, bf, bg, K, bh, bi, bj, al, am int32
	var an, e, bk, p, q, r, s, t, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, bt int32
	f = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	b = l0
	R = f
	S = f
	T = f
	U = f
	V = f
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	h = f
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	L = R
	d = S
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	N = L
	v = d
	w = T
	O = U
	k = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	x = N
m:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(h == Y) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	Z = x
	aa = k
q:
	y = Z
	l = aa
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	z = v
	A = w
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	B = y
v:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ad = B
	ae = l
z:
	C = ad
	n = ae
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	D = z
	E = A
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	F = C
E:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	ag = F
	ah = n
I:
	G = ag
	o = ah
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	H = D
	I = E
L:
	a8 = m.G1
	if a8 == 0 {
		goto M
	}
	J = G
N:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	aj = J
	ak = o
R:
	P = aj
	Q = ak
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	K = H
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	an = K
Y:
	e = an
a:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b = at
	R = au
	S = av
	T = aw
	U = ay
	V = ax
	goto e
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = t
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	m.StepsLeft = c
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto g
h:
	L = base.B2i32(b == 0)
	d = -2
	goto i
j:
	if L != 0 {
		e = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		e = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W == 0 {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 0 {
		e = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aJ != b {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch u - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = d
		goto a
	default:
	}
	if u == 666 {
		goto c
	}
	if u != 42 {
		e = d
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = j
	v = X
	w = base.B2i32(X == 0)
	O = u
	k = W
	goto k
l:
	if w != 0 {
		y = N
		l = k
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = aL
	goto m
n:
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, x, v)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		p = x
		q = v
		r = w
		s = k
		t = 0
		goto b
	}
	goto o
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = aQ
	aa = aP
	goto q
s:
	ab = *(*int32)(unsafe.Add(a, uint32(y)+68))
	z = ab
	A = base.B2i32(ab == 0)
	goto t
u:
	if A != 0 {
		C = y
		n = l
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = aT
	goto v
w:
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, B, z)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aV = m.G1
	if aV == ac {
		p = B
		q = z
		r = A
		s = l
		t = ac
		goto b
	}
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = aY
	ae = aX
	goto z
B:
	af = *(*int32)(unsafe.Add(a, uint32(C)+64))
	D = af
	E = base.B2i32(af == 0)
	goto C
D:
	if E != 0 {
		G = C
		o = n
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = a1
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, F, D)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		p = F
		q = D
		r = E
		s = n
		t = 2
		goto b
	}
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = a6
	ah = a5
	goto I
K:
	ai = *(*int32)(unsafe.Add(a, uint32(G)+56))
	H = ai
	I = base.B2i32(ai == 0)
	goto L
M:
	if I != 0 {
		P = G
		Q = o
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = a9
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, J, H)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = J
		q = H
		r = I
		s = o
		t = 3
		goto b
	}
	goto P
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = be
	ak = bd
	goto R
T:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = bg
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, K, P)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		p = P
		q = K
		r = I
		s = Q
		t = 4
		goto b
	}
	goto W
X:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	if O == 113 {
		goto aa
	}
	am = al
ab:
	an = am
	goto Y
aa:
	am = -3
	goto ab
Z:
	m.StepsLeft = c
	return e
}
func Fn1248(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ah, t, e, ai, aj, b, ak, G, H, al, am, an, u, v, I, J int32
	var K, L, N, k, w, x, O, P, y, z, Q, R, S, T, U, V int32
	var W, A, l, n, X, Y, Z, g, aa, o, ao, h, B, ab, p, q int32
	var C, ac, ad, ae, i, r, j, f, ap, af, aq, ag, ar, s, D, as int32
	var E, F, d int32
	ah = m.G0
	t = ah - 16
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ai == 0 {
		d = e
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aj == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		d = e
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak != l0 {
		d = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(G-16180) {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 8 <= uint32(al) {
		goto c
	}
	m.StepsLeft = c
	return -5
a:
	m.StepsLeft = c
	return d
c:
	if G == 16211 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16211
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = int32(uint32(an) >> (uint(u&7) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	if 8 <= uint32(u) {
		goto f
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	o = aa
d:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = o
	B = ao
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 0
	if B == p {
		j = h
		f = p
		goto b
	}
	if 3 < uint32(h) {
		j = h
		f = p
		goto b
	}
	q = h
	C = p
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+ab))))
	if ac != 0 {
		goto i
	}
	ad = 4 - q
j:
	if 2 <= uint32(q) {
		goto k
	}
	ae = 0
l:
	if ae == ac {
		goto m
	}
	i = ad
n:
	r = C + 1
	if uint32(B) <= uint32(r) {
		j = i
		f = r
		goto b
	}
	if uint32(i) < 4 {
		q = i
		C = r
		goto h
	}
	j = i
	f = r
b:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + ab
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = ap + f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq - f
	if j != 4 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag != -1 {
		goto p
	}
	s = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16191
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	F = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	d = E
	goto a
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = am
	B = H
	goto g
f:
	I = u - 8
	J = 3
	K = int32(uint32(I)>>(uint(J)%32)) + 1
	L = K & J
	if 24 <= uint32(I) {
		goto t
	}
	O = v
	P = 0
u:
	y = O
	z = P
	Q = L
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(t+12+z))) = uint8(y)
	R = int32(uint32(y) >> 8)
	S = 1
	T = z + S
	U = Q - S
	if U != 0 {
		y = R
		z = T
		Q = U
		goto v
	}
	V = R
	W = T - 1
w:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	l = A
	n = A
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t+12+n))))
	if X != 0 {
		goto y
	}
	Y = 4 - l
z:
	if 2 <= uint32(l) {
		goto A
	}
	Z = 0
B:
	if Z == X {
		goto C
	}
	g = Y
D:
	if uint32(W) <= uint32(n) {
		o = g
		goto d
	}
	if uint32(g) < 4 {
		l = g
		n = n + 1
		goto x
	}
	o = g
	goto d
t:
	N = v
	k = -1
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(t+k+13))) = N
	w = 0
	x = k + 4
	if 0-K&1073741820+x != -1 {
		N = w
		k = x
		goto E
	}
	if L == 0 {
		V = w
		W = x
		goto w
	}
	O = w
	P = k + 5
	goto u
y:
	Y = 0
	goto z
A:
	Z = 255
	goto B
C:
	g = l + 1
	goto D
i:
	ad = 0
	goto j
k:
	ae = 255
	goto l
m:
	i = q + 1
	goto n
o:
	m.StepsLeft = c
	return -3
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = ar & -5
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s & 1
	goto s
}
func Fn1363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, br, bs, bt, bu, bv, h, bw, bx, by, bz, bA, bB, bC, c, l int32
	var g, aA, aB, y, z, bD, bE, bF, bG, bH, bI, bJ, i, bK, aC, N int32
	var n, bL, aD, bM, aE, A, bN, bO, bP, bQ, bR, B, bS, bT, bU, bV int32
	var bW, O, aF, aG, aH, aI, bX, bY, bZ, b0, b1, b2, b3, P, b4, b5 int32
	var aJ, aK, aL, af, b6, b7, C, D, E, Q, b8, aM, R, b9, aN, ca int32
	var cb, F, cc, aO, o, aP, cd, aQ, S, ce, cf, aR, cg, p, ch, ag int32
	var ci, aS, cj, ck, ah, cl, cm, aT, cn, ai, aj, ak, al, co, cp, cq int32
	var cr, cs, ct, G, cu, cv, cw, aU, cx, H, cy, cz, cA, aV, cB, aW int32
	var cC, I, aX, cD, cE, aY, aZ, e, d, cF, T, cG, cH, cI, cJ, cK int32
	var am, cL, cM, cN, f, a0, a1, cO, cP, cQ, cR, cS, cT, cU, a2, cV int32
	var a3, U, an, a4, cW, a5, a6, ao, V, cX, a7, ap, cY, a8, cZ, c0 int32
	var aq, c1, c2, c3, c4, a9, ba, q, ar, c5, bb, c6, as, bc, c7, c8 int32
	var c9, da, db, dc, dd, de, df, at, dg, dh, di, J, dj, au, dk, bd int32
	var be, W, K, L, dl, bf, dm, dn, av, j, bg, do, bh, dp, dq, dr int32
	var ds, dt, du, dv, X, Y, bi, dw, dx, bj, bk, bl, bm, Z, aa, ab int32
	var dy, aw, ax, bn, dz, ac, bo, ad, ae, ay, dA, dB, dC, dD, az, bp int32
	var dE, dF, bq, dG, r, s, t, u, v, w, dH, dI, dJ, dK, dL, dM int32
	var k, dN, dO, dP int32
	_ = dB
	x = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	c = l0
	l = l1
	g = l2
	aA = x
	aB = x
	y = x
	z = x
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	i = x
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	N = aA
	n = aB
n:
	bL = m.G1
	if n != 0 {
		goto o
	}
	aD = 1
p:
	if aD != 0 {
		goto q
	}
	e = l
	d = N
r:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	au = n
t:
	dk = m.G1
	if dk == 0 {
		goto u
	}
	W = au
	K = y
	L = z
v:
	dl = m.G1
	if dl != 0 {
		goto w
	}
	if W != 0 {
		aw = e
		ax = d
		bn = W
		goto x
	}
	bf = d + 16
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dm&32 != 0 {
		goto y
	}
	av = bf
z:
	j = av
	bg = base.B2i32(uint32(e) < uint32(av))
A:
	do = m.G1
	bh = 0
	if base.B2i32(bg|do == bh)&base.B2i32(uint32(e) < uint32(j+K)) == bh {
		goto B
	}
C:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
E:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	bk = e
	bl = d
	bm = j
G:
	Z = bk
	aa = bl
	ab = bm
e:
	dy = m.G1
	if dy == 0 {
		goto H
	}
	aw = Z
	ax = aa
	bn = ab
x:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	bo = bn
J:
	ad = aw
	ae = ax
	ay = bo
f:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	by = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bw
	l = bC
	g = bx
	aA = by
	aB = bz
	y = bA
	z = bB
	goto j
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = w
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 28
	m.StepsLeft = b
	return
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	i = bJ
	goto l
m:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = aC
	n = base.B2i32(aC != 2)
	goto n
o:
	aD = bL
	goto p
q:
	bM = m.G1
	aE = 0
	if base.B2i32(bM == aE)|base.B2i32(i == aE) != 0 {
		goto O
	}
	H = N
P:
	cy = m.G1
	if cy == 0 {
		goto Q
	}
R:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 1) != 0 {
		goto S
	}
	aW = l
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	e = aW
	d = H
	goto r
O:
	A = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	O = g
	aF = A
	aG = A
	aH = A
	aI = A
W:
	bX = m.G1
	if bX == 2 {
		goto X
	}
	P = A
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	C = aF
	D = aG
	E = aH
	Q = aI
aa:
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	R = O
ac:
	b9 = m.G1
	aN = 0
	if base.B2i32(b9 == aN)|base.B2i32(P == aN) != 0 {
		goto ad
	}
	F = C
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	o = R
	aP = F
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	S = aP
ai:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(P == 1) != 0 {
		goto aj
	}
	p = S
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	ag = D
am:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(P == 2) != 0 {
		goto an
	}
	ah = o
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
aq:
	aT = p
ar:
	cn = m.G1
	if cn == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		r = l
		s = N
		t = n
		u = y
		v = z
		w = 0
		goto a
	}
	H = aU
	goto P
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	O = bS
	aF = bW
	aG = bT
	aH = bU
	aI = bV
	goto W
d:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = al
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	aU = 0
	goto g
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	P = b3
	goto Y
Z:
	b5 = m.G0
	aJ = b5 - 16
	m.G0 = aJ
	aK = O + 17
	aL = 24
	if uint32(aL) < uint32(aK) {
		goto at
	}
	af = aL
au:
	m.StepsLeft = b - 1
	b6 = Fn4579(m, af)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[28]))
	C = base.B2i32(b6 == 0)
	D = af
	E = aJ
	Q = b7
	goto aa
at:
	af = aK
	goto au
ab:
	if C != 0 {
		o = O
		aP = C
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aM
	R = aM
	goto ac
ad:
	m.StepsLeft = b - 1
	ca = Fn4462(m, R, Q, 5, D)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		ai = R
		aj = C
		ak = D
		al = 0
		goto d
	}
	F = ca
	goto ae
af:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(F+16))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(F+12))) = aO
	aT = F
	goto ar
ah:
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aQ
	S = aQ
	goto ai
aj:
	m.StepsLeft = b - 1
	cf = Fn4462(m, S, Q, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cg = m.G1
	if cg == aR {
		ai = o
		aj = S
		ak = D
		al = aR
		goto d
	}
	p = cf
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = o
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	ag = p + 16
	goto am
an:
	aS = 1
	m.StepsLeft = b - 1
	cj = Fn4617(m, o, aS)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aS {
		ai = o
		aj = p
		ak = ag
		al = 2
		goto d
	}
	ah = cj
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cm)
	goto aq
as:
	m.G0 = E + 16
	aU = aT
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	goto R
S:
	m.StepsLeft = b - 1
	cA = Fn7565(m, H, l, g)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cB = m.G1
	if cB == aV {
		r = l
		s = H
		t = n
		u = y
		v = z
		w = aV
		goto a
	}
	aW = cA
	goto T
U:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = I + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if cD&32 != 0 {
		goto av
	}
	aY = aX
aw:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	if I == aZ {
		goto h
	}
	if I&3 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 0
h:
	m.StepsLeft = b
	return
av:
	cE = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cE
	goto aw
s:
	T = 0
	cG = m.G1
	if cG == 2 {
		goto ax
	}
	f = d
	a0 = T
	a1 = T
ay:
	cO = m.G1
	if cO == 2 {
		goto az
	}
	a2 = T
aA:
	cV = m.G1
	if cV == 0 {
		goto aB
	}
	U = a0
	an = a1
	a4 = T
aC:
	cW = m.G1
	if cW == 0 {
		goto aD
	}
	ao = U
	V = an
aE:
	cX = m.G1
	if V != 0 {
		goto aF
	}
	a7 = 1
aG:
	ap = 0
	cY = m.G1
	if base.B2i32(cY == ap)|base.B2i32(a2 == ap) != 0 {
		goto aH
	}
	a8 = ap
aI:
	if a8 != 0 {
		goto aJ
	}
	aq = ao
aK:
	c1 = m.G1
	if c1 == 0 {
		goto aL
	}
	a9 = aq
	ba = V
aM:
	q = a9
	ar = ba
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dj = m.G1
	if dj == 1 {
		r = e
		s = d
		t = n
		u = y
		v = z
		w = 2
		goto a
	}
	au = J
	goto t
ax:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	cM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f = cL
	a0 = cM
	a1 = cN
	goto ay
aP:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(at))) = f
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = V
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	J = 0
	goto b
az:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a2 = cU
	goto aA
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	U = a3
	an = -17
	a4 = base.B2i32(uint32(a3&532676608) < 12582912)
	goto aC
aD:
	if a4 != 0 {
		q = U
		ar = an
		goto aN
	}
	a5 = 127
	a6 = int32(uint32(U)>>22) & a5
	ao = a6
	V = base.B2i32(a6 != a5)
	goto aE
aF:
	a7 = cX
	goto aG
aH:
	a8 = a7
	goto aI
aJ:
	m.StepsLeft = b - 1
	cZ = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aP
	}
	aq = cZ
	goto aK
aL:
	m.StepsLeft = b - 1
	c2 = Fn3575(m, aq)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = c4
	ba = -16 - c3
	goto aM
aO:
	if q&8192 == 0 {
		goto aQ
	}
	if q&1073745920 != 0 {
		goto aR
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	J = c9
	goto b
aQ:
	if f == 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	if q&31 != 26 {
		goto c
	}
	if q&118810 == 53274 {
		goto c
	}
	if q&131072 != 0 {
		goto aS
	}
	bb = 1610612736
aT:
	as = bb
aU:
	bc = 66584576
	if as&bc != bc {
		goto aV
	}
	m.StepsLeft = b - 1
	c7 = Fn4458(m, f)
	a = m.M
	b = m.StepsLeft
	J = c7 + ar
	goto b
c:
	c6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	as = c6
	goto aU
aS:
	bb = 1879048193
	goto aT
aV:
	J = ar + (int32(uint32(as)>>17)&508 + 12)
	goto b
aR:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	J = c8
	goto b
u:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = bd + g
	W = base.B2i32(be <= au)
	K = bd
	L = be
	goto v
w:
	j = W
	bg = L
	goto A
y:
	dn = *(*int32)(unsafe.Add(a, uint32(bf)))
	av = dn
	goto z
B:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 3) != 0 {
		goto aW
	}
aX:
	dr = m.G1
	if dr == 0 {
		goto aY
	}
	goto C
aW:
	m.StepsLeft = b - 1
	Fn7609(m, d, g)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = e
		s = d
		t = j
		u = K
		v = L
		w = 3
		goto a
	}
	goto aX
aY:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = e
	aa = ds
	ab = j
	goto e
D:
	m.StepsLeft = b - 1
	Fn7609(m, d, g)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = e
		s = d
		t = j
		u = K
		v = L
		w = 4
		goto a
	}
	goto E
F:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = e - j
	if Y < 0 {
		Z = e
		aa = X
		ab = Y
		goto e
	}
	bi = X + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if dw&32 != 0 {
		goto aZ
	}
	bj = bi
a0:
	bk = bj + Y
	bl = X
	bm = Y
	goto G
aZ:
	dx = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = dx
	goto a0
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ad = Z
	ae = aa
	ay = ab
	goto f
I:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if !(uint32(g) <= uint32(ac)) {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
		bo = ac
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac - g
	ad = aw
	ae = ax
	ay = ac
	goto f
K:
	m.StepsLeft = b - 1
	dB = Fn7565(m, ae, ad, g)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		r = ad
		s = ae
		t = ay
		u = K
		v = L
		w = 5
		goto a
	}
	goto L
M:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = az + 16
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if dE&32 != 0 {
		goto a1
	}
	bq = bp
a2:
	dG = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bq + dG
	goto N
a1:
	dF = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dF
	goto a2
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a0, a1, a2, a3, a4, f, a5, a6, a7, a8, a9, ba, bb, bc, d int32
	var p, aa, as, at, au, E, F, bd, be, bf, bg, bh, bi, bj, k, bk int32
	var bl, av, bm, ab, c, bn, G, ac, aw, ax, ay, az, H, I, J, K int32
	var bo, aA, bp, bq, aB, br, bs, aC, L, N, O, bt, aD, bu, bv, P int32
	var bw, aE, ad, aF, bx, by, ae, Q, bz, aG, i, e, R, g, bA, aH int32
	var bB, q, bC, bD, bE, bF, bG, r, bH, bI, bJ, bK, bL, S, aI, aJ int32
	var aK, aL, bM, bN, bO, bP, bQ, bR, bS, T, bT, bU, aM, aN, aO, af int32
	var bV, bW, s, t, u, U, bX, aP, V, bY, aQ, bZ, b0, v, b1, aR int32
	var l, aS, b2, aT, W, b3, b4, aU, b5, n, b6, ag, b7, aV, b8, b9 int32
	var ah, ca, cb, aW, cc, ai, aj, ak, al, cd, ce, cf, cg, ch, ci, w int32
	var cj, ck, cl, aX, aY, cm, o, cn, co, cp, cq, aZ, cr, X, Y, x int32
	var cs, ct, cu, am, cv, an, Z, ao, ap, cw, cx, aq, cy, cz, cA, ar int32
	var cB, y, z, A, B, C, D, cC, cD, cE, cF, cG, cH, h, cI, cJ int32
	var cK int32
	j = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	d = l0
	p = l1
	aa = l2
	as = j
	at = j
	au = j
	E = j
	F = j
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	k = j
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	ab = as
	c = at
m:
	bn = m.G1
	if bn|ab == 0 {
		goto n
	}
	ay = ab
	az = au
o:
	H = ay
	I = az
	J = E
	K = F
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo == 0 {
		goto p
	}
	L = H
	N = I
	O = J
q:
	bt = m.G1
	aD = 0
	if base.B2i32(bt == aD)|base.B2i32(k == aD) != 0 {
		goto r
	}
	P = L
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	i = P
	e = N
	R = O
	g = K
u:
	bA = m.G1
	aH = 0
	if g&base.B2i32(bA == aH) == aH {
		goto v
	}
	Y = i
	x = R
w:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(k == 3) != 0 {
		goto x
	}
	am = Y
y:
	cv = m.G1
	if cv == 0 {
		H = am
		I = e
		J = x
		K = g
		goto b
	}
	an = am
	Z = e
	ao = x
	ap = g
d:
	cw = m.G1
	if cw == 0 {
		goto z
	}
	aq = d
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 4) != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	ar = Z
e:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 32
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = a5
	p = bc
	aa = a6
	as = a7
	at = a8
	au = a9
	E = ba
	F = bb
	goto i
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = D
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 32
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	k = bj
	goto k
l:
	bl = m.G0
	av = bl - 32
	m.G0 = av
	bm = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ab = base.B2i32(bm != 10)
	c = av
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = base.B2i32(G == 2)
	if G == 2 {
		an = G
		Z = ac
		ao = E
		ap = F
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ax = base.B2i32(aw < p)
	if aw < p {
		an = ax
		Z = ac
		ao = E
		ap = F
		goto d
	}
	ay = ax
	az = ac
	goto o
p:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aA == 2 {
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if !(bp < p) {
		ar = 1
		goto e
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4097
	bq = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq
	aB = 0
	br = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	aC = c + 20
	L = aC
	N = aB
	O = aC
	goto q
r:
	m.StepsLeft = b - 1
	bu = Fn4146(m, 939, L, 940, O, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		y = d
		z = L
		A = N
		B = O
		C = K
		D = 0
		goto a
	}
	P = bu
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	if P == 2 {
		ar = N
		goto e
	}
	aE = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + aE
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = ad + aE
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if bx&32 != 0 {
		goto G
	}
	ae = aF
H:
	Q = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bz = base.B2i32(Q <= 0)
	if Q <= 0 {
		H = Q
		I = ae
		J = bz
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = Q
	e = ae
	R = aG
	g = base.B2i32(aG != 2)
	goto u
G:
	by = *(*int32)(unsafe.Add(a, uint32(aF)))
	ae = by
	goto H
v:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
	o = R
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
L:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
	aZ = i
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	Y = aZ
	x = o
	goto w
I:
	q = 0
	bC = m.G1
	if bC == 2 {
		goto P
	}
	S = i
	aI = q
	aJ = q
	aK = q
	aL = q
Q:
	bM = m.G1
	if bM == 2 {
		goto R
	}
	T = q
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	s = aI
	t = aJ
	u = aK
	U = aL
U:
	bX = m.G1
	if bX == 0 {
		goto V
	}
	V = S
W:
	bY = m.G1
	aQ = 0
	if base.B2i32(bY == aQ)|base.B2i32(T == aQ) != 0 {
		goto X
	}
	v = s
Y:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	l = V
	aS = v
aa:
	b2 = m.G1
	if b2 == 0 {
		goto ab
	}
	W = aS
ac:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(T == 1) != 0 {
		goto ad
	}
	n = W
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	ag = t
ag:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(T == 2) != 0 {
		goto ah
	}
	ah = l
ai:
	ca = m.G1
	if ca == 0 {
		goto aj
	}
ak:
	aW = n
al:
	cc = m.G1
	if cc == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = 1
	cm = m.G1
	if cm == aY {
		y = d
		z = i
		A = e
		B = R
		C = g
		D = aY
		goto a
	}
	o = aX
	goto J
P:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	S = bH
	aI = bL
	aJ = bI
	aK = bJ
	aL = bK
	goto Q
c:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = al
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = U
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	aX = 0
	goto f
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	T = bS
	goto S
T:
	bU = m.G0
	aM = bU - 16
	m.G0 = aM
	aN = S + 17
	aO = 24
	if uint32(aO) < uint32(aN) {
		goto an
	}
	af = aO
ao:
	m.StepsLeft = b - 1
	bV = Fn4579(m, af)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, _consts[28]))
	s = base.B2i32(bV == 0)
	t = af
	u = aM
	U = bW
	goto U
an:
	af = aN
	goto ao
V:
	if s != 0 {
		l = S
		aS = s
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aP
	V = aP
	goto W
X:
	m.StepsLeft = b - 1
	bZ = Fn4462(m, V, U, 5, t)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		ai = V
		aj = s
		ak = t
		al = 0
		goto c
	}
	v = bZ
	goto Y
Z:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aR
	aW = v
	goto al
ab:
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aT
	W = aT
	goto ac
ad:
	m.StepsLeft = b - 1
	b4 = Fn4462(m, W, U, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aU = 1
	b5 = m.G1
	if b5 == aU {
		ai = l
		aj = W
		ak = t
		al = aU
		goto c
	}
	n = b4
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ag = n + 16
	goto ag
ah:
	aV = 1
	m.StepsLeft = b - 1
	b8 = Fn4617(m, l, aV)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aV {
		ai = l
		aj = n
		ak = ag
		al = 2
		goto c
	}
	ah = b8
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cb)
	goto ak
am:
	m.G0 = u + 16
	aX = aW
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	goto L
M:
	m.StepsLeft = b - 1
	cp = Fn7565(m, o, e, i)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		y = d
		z = i
		A = e
		B = o
		C = g
		D = 2
		goto a
	}
	aZ = cp
	goto N
O:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 0 {
		goto g
	}
	if X&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(X+4))) = 0
g:
	H = X
	I = e
	J = o
	K = g
	goto b
x:
	m.StepsLeft = b - 1
	ct = Fn7565(m, x, e, Y)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		y = d
		z = Y
		A = e
		B = x
		C = g
		D = 3
		goto a
	}
	am = ct
	goto y
z:
	cx = *(*int32)(unsafe.Add(a, _consts[48]))
	aq = cx
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16860264, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		y = aq
		z = an
		A = Z
		B = ao
		C = ap
		D = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return ar
}
func Fn1567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aO, aP, aQ, aR, aS, r, aT, aU, aV, aW, aX, c, ab, o, y int32
	var l, aY, aZ, a0, a1, a2, a3, a4, e, a5, a6, a7, s, a8, a9, ac int32
	var ad, ba, bb, bc, bd, be, bf, bg, t, d, bh, ae, bi, bj, af, bk int32
	var L, bl, z, bm, bn, bo, bp, bq, br, ag, bs, bt, A, N, bu, bv int32
	var bw, bx, by, bz, bA, bB, ah, bC, bD, ai, bE, bF, bG, bH, bI, bJ int32
	var bK, aj, bL, bM, bN, ak, bO, u, bP, bQ, v, bR, al, bS, am, bT int32
	var bU, O, bV, B, bW, an, bX, bY, w, bZ, b0, C, b1, P, b2, b3 int32
	var b4, b5, b6, Q, b7, b8, b9, D, R, S, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ao, ap, ci, cj, aq, ck, cl, cm, cn, co, cp, cq, T, cr int32
	var cs, ct, ar, cu, n, cv, cw, p, cx, cy, cz, cA, cB, cC, U, cD int32
	var cE, cF, E, V, F, cG, cH, cI, cJ, cK, cL, cM, W, cN, as, cO int32
	var cP, cQ, at, cR, cS, au, cT, cU, cV, cW, cX, cY, X, cZ, c0, c1 int32
	var av, c2, aw, c3, c4, G, c5, c6, c7, c8, c9, da, ax, db, dc, H int32
	var Y, dd, de, df, dg, dh, di, dj, dk, ay, dl, dm, az, dn, do, dp int32
	var dq, dr, ds, dt, aA, du, dv, dw, aB, dx, I, dy, dz, dA, dB, aC int32
	var aD, aE, Z, aF, aG, aH, dC, dD, J, dE, dF, dG, dH, dI, dJ, aI int32
	var dK, dL, K, aa, dM, dN, dO, dP, dQ, dR, dS, dT, aJ, dU, dV, aK int32
	var dW, dX, dY, dZ, d0, d1, d2, aL, d3, d4, d5, aM, d6, aN, d7, f int32
	var g, h, i, j, k, d8, d9, ea, eb, ec, ed, x, ee, ef, eg int32
	_, _ = cQ, dz
	q = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	c = l0
	ab = q
	o = q
	y = q
	l = q
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	e = q
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	s = ab
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
o:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(e == ac) != 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	t = s
	d = y
u:
	bh = m.G1
	if t != 0 {
		goto v
	}
	ae = 1
w:
	if ae != 0 {
		goto x
	}
	z = t
y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	u = o
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	v = z
C:
	bR = m.G1
	if v != 0 {
		goto D
	}
	al = 1
E:
	if al != 0 {
		goto F
	}
	B = v
G:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	w = u
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	C = B
K:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	n = C
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	p = l
O:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	aw = w
Q:
	c3 = m.G1
	if c3 == 0 {
		goto R
	}
	G = aw
S:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	I = G
U:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
W:
	dB = m.G1
	if dB == 0 {
		goto X
	}
	aD = c
Y:
	aE = aD
	Z = n
	aF = I
	aG = d
	aH = p
Z:
	dC = m.G1
	if dC == 0 {
		goto aa
	}
	J = aE
ab:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 9) != 0 {
		goto ac
	}
	aN = J
ad:
	d7 = m.G1
	if d7 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aT
	ab = aU
	o = aX
	y = aV
	l = aW
	goto i
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = k
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	e = a4
	goto k
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	s = a7
	goto m
n:
	switch s {
	case 0:
		goto s
	default:
		aE = c
		Z = s
		aF = o
		aG = y
		aH = l
		goto Z
	case 2:
	}
	goto o
p:
	ad = 0
	m.StepsLeft = b - 1
	Fn4091(m, 16889967, ad)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		f = c
		g = s
		h = o
		i = y
		j = l
		k = ad
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bg = *(*int32)(unsafe.Add(a, _consts[49]))
	t = bg
	d = bf
	goto u
v:
	ae = bh
	goto w
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 1) != 0 {
		goto af
	}
	L = t
ag:
	bl = m.G1
	if bl == 0 {
		goto ah
	}
ai:
	z = L
	goto y
af:
	m.StepsLeft = b - 1
	bj = Fn7939(m, 16803093, 14)
	a = m.M
	b = m.StepsLeft
	af = 1
	bk = m.G1
	if bk == af {
		f = c
		g = t
		h = o
		i = d
		j = l
		k = af
		goto a
	}
	L = bj
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[49])) = L
	goto ai
z:
	bn = m.G1
	if bn == 2 {
		goto aj
	}
	A = d
	N = z
ak:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto al
	}
	ah = 0
am:
	if base.B2i32(bu == 0)|base.B2i32(ah == 0) != 0 {
		goto an
	}
	ai = A
ao:
	bE = m.G1
	if bE == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bO = m.G1
	if bO == 1 {
		f = c
		g = z
		h = o
		i = d
		j = l
		k = 2
		goto a
	}
	u = ak
	goto A
aj:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	A = bs
	N = bt
	goto ak
aq:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = N
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	ak = 0
	goto b
al:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ah = bB
	goto am
an:
	m.StepsLeft = b - 1
	bC = Fn8485(m, A, N, 2)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto aq
	}
	ai = bC
	goto ao
ap:
	ak = ai
	goto b
B:
	bQ = *(*int32)(unsafe.Add(a, _consts[50]))
	v = bQ
	goto C
D:
	al = bR
	goto E
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto ar
	}
	O = v
as:
	bV = m.G1
	if bV == 0 {
		goto at
	}
au:
	B = O
	goto G
ar:
	am = 3
	m.StepsLeft = b - 1
	bT = Fn7939(m, 16783770, am)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		f = c
		g = v
		h = u
		i = d
		j = l
		k = am
		goto a
	}
	O = bT
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[50])) = O
	goto au
H:
	an = 0
	m.StepsLeft = b - 1
	bX = Fn8625(m, u, B, an, an)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = c
		g = B
		h = u
		i = d
		j = l
		k = 4
		goto a
	}
	w = bX
	goto I
J:
	b0 = *(*int32)(unsafe.Add(a, _consts[51]))
	C = b0
	goto K
L:
	P = 0
	b2 = m.G1
	if b2 == 2 {
		goto av
	}
	D = P
	R = P
	S = C
aw:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto ax
	}
	ao = P
ay:
	if base.B2i32(ca == 0)|base.B2i32(ao == 0) != 0 {
		goto az
	}
	aq = D
aA:
	ck = m.G1
	if ck == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = m.G1
	if cu == 1 {
		f = c
		g = C
		h = w
		i = d
		j = l
		k = 5
		goto a
	}
	n = ar
	goto M
av:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	D = b7
	R = b8
	S = b9
	goto aw
aC:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ap
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(T))) = D
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	ar = 0
	goto c
ax:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ao = ch
	goto ay
az:
	ap = 0
	m.StepsLeft = b - 1
	ci = Fn6086(m, D, R, S, ap)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aC
	}
	aq = ci
	goto aA
aB:
	ar = aq
	goto c
N:
	cw = *(*int32)(unsafe.Add(a, _consts[52]))
	p = cw
	goto O
P:
	cy = m.G1
	if cy == 2 {
		goto aD
	}
	E = n
	V = p
	F = w
aE:
	cG = m.G1
	if cG == 2 {
		goto aF
	}
	W = 0
aG:
	cN = m.G1
	as = 0
	if base.B2i32(cN == as)|base.B2i32(W == as) != 0 {
		goto aH
	}
aI:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(W == 1) != 0 {
		goto aJ
	}
aK:
	cS = m.G1
	if cS == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c2 = m.G1
	if c2 == 1 {
		f = c
		g = n
		h = w
		i = d
		j = p
		k = 6
		goto a
	}
	aw = av
	goto Q
aD:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	cE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	E = cD
	V = cE
	F = cF
	goto aE
e:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = au
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(X))) = E
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	av = 0
	goto d
aF:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	W = cM
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn8498(m, E)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		au = 0
		goto e
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	cQ = Fn8501(m, E, V, F)
	a = m.M
	b = m.StepsLeft
	at = 1
	cR = m.G1
	if cR == at {
		au = at
		goto e
	}
	goto aK
aL:
	av = F
	goto d
R:
	c4 = *(*int32)(unsafe.Add(a, _consts[53]))
	G = c4
	goto S
T:
	c6 = m.G1
	if c6 == 2 {
		goto aM
	}
	H = d
	Y = G
aN:
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto aO
	}
	ay = 0
aP:
	if base.B2i32(dd == 0)|base.B2i32(ay == 0) != 0 {
		goto aQ
	}
	az = H
aR:
	dn = m.G1
	if dn == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dx = m.G1
	if dx == 1 {
		f = c
		g = n
		h = G
		i = d
		j = p
		k = 7
		goto a
	}
	I = aB
	goto U
aM:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 8
	da = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(ax)))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	H = db
	Y = dc
	goto aN
aT:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = H
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = Y
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 8
	aB = 0
	goto f
aO:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ay = dk
	goto aP
aQ:
	m.StepsLeft = b - 1
	dl = Fn8485(m, H, Y, 2)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aT
	}
	az = dl
	goto aR
aS:
	aB = az
	goto f
V:
	m.StepsLeft = b - 1
	dz = Fn3077(m, I, n)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		f = c
		g = n
		h = I
		i = d
		j = p
		k = 8
		goto a
	}
	goto W
X:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aC))) = n
	aD = aC
	goto Y
aa:
	dD = *(*int32)(unsafe.Add(a, _consts[52]))
	J = dD
	goto ab
ac:
	dF = m.G1
	if dF == 2 {
		goto aU
	}
	K = Z
	aa = J
aV:
	dM = m.G1
	dN = m.G1
	if dN == 2 {
		goto aW
	}
	aJ = 0
aX:
	if base.B2i32(dM == 0)|base.B2i32(aJ == 0) != 0 {
		goto aY
	}
	aK = K
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d6 = m.G1
	if d6 == 1 {
		f = J
		g = Z
		h = aF
		i = aG
		j = aH
		k = 9
		goto a
	}
	aN = aM
	goto ad
aU:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	dL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	K = dK
	aa = dL
	goto aV
a1:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aa
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	aM = 0
	goto g
aW:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aJ = dT
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn8485(m, K, aa, 2)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto a1
	}
	aK = dU
	goto aZ
a0:
	aM = aK
	goto g
ae:
	m.StepsLeft = b
	return aN
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aJ, aK, aL, aM, aN, q, aO, aP, aQ, aR, aS, aT, c, d, e int32
	var u, ab, v, aU, aV, aW, aX, aY, aZ, a0, g, a1, r, a2, a3, ac int32
	var ad, N, w, h, a4, D, O, P, a5, ae, a6, a7, af, a8, ag, a9 int32
	var E, ba, f, s, bb, bc, Q, bd, be, bf, F, ah, ai, aj, ak, G int32
	var bg, bh, al, R, am, bi, bj, an, S, bk, ao, bl, bm, bn, bo, bp int32
	var bq, br, ap, bs, bt, bu, bv, bw, bx, by, aq, bz, bA, H, bB, ar int32
	var as, bC, bD, at, bE, bF, bG, bH, bI, bJ, au, bK, bL, bM, bN, bO int32
	var av, bP, aw, i, ax, bQ, I, bR, bS, bT, bU, ay, az, aA, J, bV int32
	var T, aB, x, y, z, A, B, bW, bX, bY, U, V, W, X, Y, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, K, b7, b8, b9, ca, cb, cc, cd, Z int32
	var ce, aC, cf, cg, L, ch, ci, aD, cj, aE, ck, aF, aG, cl, cm, cn int32
	var co, cp, aH, cq, cr, cs, ct, cu, aI, cv, aa, cw, cx, cy, j, k int32
	var l, n, o, p, cz, cA, cB, cC, cD, cE, t, cF, cG, cH int32
	C = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	c = l0
	d = l1
	e = l2
	u = C
	ab = C
	v = C
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	g = C
j:
	a1 = m.G1
	if a1 != 0 {
		goto k
	}
	r = base.B2i32(e == 0)
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	N = u
	w = r
	h = v
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	P = N
p:
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(g == ae) != 0 {
		goto q
	}
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	af = P
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	f = af
	s = w
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
x:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
z:
	be = m.G1
	if be == 0 {
		goto A
	}
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	ai = c
	aj = d
D:
	ak = ai
	G = aj
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	S = ak
G:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	aw = S
I:
	i = aw
	ax = G
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
	I = ax
L:
	bR = m.G1
	if bR == 0 {
		goto M
	}
N:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
b:
	bU = m.G1
	if bU != 0 {
		goto P
	}
	if i != 2 {
		goto Q
	}
	ay = 0
R:
	az = ay
S:
	aA = I
	J = az
T:
	bV = m.G1
	if bV == 0 {
		goto U
	}
	x = J
	y = aA
	z = f
	A = s
	B = h
c:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	U = x
	V = y
	W = z
	X = A
	Y = B
Y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	aa = U
aa:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aO
	d = aT
	e = aP
	u = aQ
	ab = aR
	v = aS
	goto h
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = p
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = a0
	goto j
k:
	r = ab
	goto l
m:
	if r != 0 {
		x = c
		y = d
		z = u
		A = r
		B = v
		goto c
	}
	if e&3 != 0 {
		x = c
		y = d
		z = u
		A = r
		B = v
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3&31 != 12 {
		x = c
		y = d
		z = u
		A = r
		B = v
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = ac & -2
	N = ad
	w = ad
	h = ac
	goto n
o:
	D = N
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17925172 {
		af = D
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if O != 0 {
		D = O
		goto ae
	}
	P = O
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, w, 17925172)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = c
		k = d
		l = P
		n = w
		o = h
		p = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ag = e + 20
	if h&1 == 0 {
		goto af
	}
	E = ag
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if ba == 0 {
		U = c
		V = d
		W = E
		X = w
		Y = h
		goto Y
	}
	f = E
	s = base.B2i32(c < 0)
	goto v
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	E = a9
	goto ag
w:
	if s != 0 {
		goto ah
	}
	switch c {
	case 0:
		ak = c
		G = d
		goto E
	case 1:
		goto B
	default:
	}
ah:
	goto x
y:
	Q = 1
	m.StepsLeft = b - 1
	Fn8601(m, c, 0, Q)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == Q {
		j = c
		k = d
		l = f
		n = s
		o = h
		p = Q
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = base.B2i32(F != 2)
	if F != 2 {
		i = F
		ax = ah
		goto J
	}
	ai = F
	aj = ah
	goto D
F:
	bh = m.G0
	al = 16
	R = bh - al
	m.G0 = R
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = am
	bi = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bj = Fn8588(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + al
	an = base.B2i32(bj != 0)
	if an != 0 {
		S = an
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 2
	aA = G
	J = 0
	goto T
H:
	ao = 0
	bl = m.G1
	if bl == 2 {
		goto ai
	}
	ap = ao
aj:
	bs = m.G1
	if bs == 2 {
		goto ak
	}
	aq = ao
al:
	bz = m.G1
	if bz == 0 {
		goto am
	}
	H = ap
an:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(aq == ar) != 0 {
		goto ao
	}
	at = H
ap:
	bE = m.G1
	if bE == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		j = S
		k = G
		l = f
		n = s
		o = h
		p = 2
		goto a
	}
	aw = av
	goto I
ai:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ap = br
	goto aj
ar:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = as
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + au
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = H
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + au
	av = 0
	goto d
ak:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aq = by
	goto al
am:
	bA = *(*int32)(unsafe.Add(a, _consts[54]))
	H = bA
	goto an
ao:
	as = 0
	m.StepsLeft = b - 1
	bC = Fn6416(m, H, as)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto ar
	}
	at = bC
	goto ap
aq:
	av = at
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	I = base.B2i32(i == 0)
	goto L
M:
	if I != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4467(m, e, i)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = i
		k = I
		l = f
		n = s
		o = h
		p = 3
		goto a
	}
	goto b
P:
	az = i
	goto S
Q:
	ay = 1102
	goto R
U:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(T)+236)) = J
	*(*int32)(unsafe.Add(a, uint32(T)+240)) = f
	if J != 0 {
		goto as
	}
	aB = 0
at:
	*(*uint8)(unsafe.Add(a, uint32(T)+90)) = uint8(aB)
	m.StepsLeft = b
	return e
as:
	aB = 64
	goto at
V:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16873807)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		j = x
		k = y
		l = z
		n = A
		o = B
		p = 4
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	b0 = m.G1
	if b0 == 2 {
		goto au
	}
	K = 16839278
av:
	b7 = m.G1
	if b7 == 2 {
		goto aw
	}
	Z = 0
ax:
	ce = m.G1
	aC = 0
	if base.B2i32(ce == aC)|base.B2i32(Z == aC) != 0 {
		goto ay
	}
	L = K
az:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(Z == 1) != 0 {
		goto aA
	}
	aE = L
aB:
	ck = m.G1
	if ck == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		j = U
		k = V
		l = W
		n = X
		o = Y
		p = 5
		goto a
	}
	aa = aI
	goto aa
au:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	K = b6
	goto av
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aG
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aH
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aF
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aH
	aI = 0
	goto e
aw:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd
	goto ax
ay:
	m.StepsLeft = b - 1
	cf = Fn7547(m, K)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aF = K
		aG = 0
		goto f
	}
	L = cf
	goto az
aA:
	m.StepsLeft = b - 1
	ci = Fn8435(m, L)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cj = m.G1
	if cj == aD {
		aF = L
		aG = aD
		goto f
	}
	aE = ci
	goto aB
aC:
	aI = aE
	goto e
ab:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		j = aa
		k = V
		l = W
		n = X
		o = Y
		p = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1688(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, P, Q, R, S, v, T, U, V, l, C, f, W, X, Y int32
	var Z, aa, ab, ac, e, ad, ae, g, af, D, ag, E, ah, ai, n, aj int32
	var ak, w, al, am, o, an, ao, p, ap, aq, F, ar, h, as, at, au int32
	var q, av, aw, ax, d, ay, az, r, aA, aB, aC, x, aD, aE, aF, y int32
	var aG, aH, aI, z, aJ, G, H, aK, aL, s, aM, aN, aO, t, aP, c int32
	var aQ, aR, I, A, i, j, k, aS, aT, aU, aV, aW, aX, B, aY, aZ int32
	var a0 int32
	var J, K, L, N int64
	_, _ = aE, aH
	u = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	l = l0
	C = u
	f = u
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	e = u
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	g = C
j:
	af = m.G1
	if g != 0 {
		goto k
	}
	D = 1
l:
	if D == 0 {
		w = g
		goto d
	}
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(e == E) != 0 {
		goto m
	}
	n = g
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	w = n
d:
	al = m.G1
	if al == 0 {
		goto p
	}
	o = w
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	p = o
s:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	h = p
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	q = f
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	d = h
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	r = q
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	x = r
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	G = d
	H = x
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	s = G
G:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	t = s
I:
	aP = m.G1
	if aP == 0 {
		goto J
	}
	c = t
b:
	aQ = m.G1
	if aQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	V = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = T
	C = V
	f = U
	goto f
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = k
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
	goto h
i:
	ae = *(*int32)(unsafe.Add(a, _consts[55]))
	g = ae
	goto j
k:
	D = af
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		i = g
		j = f
		k = 0
		goto a
	}
	n = ah
	goto n
o:
	ak = base.B2i32(n == 0)
	if n == 0 {
		w = ak
		goto d
	}
	m.StepsLeft = b
	return 17927812
p:
	am = *(*int32)(unsafe.Add(a, _consts[56]))
	o = base.B2i32(am == 0)
	goto q
r:
	if o != 0 {
		G = o
		H = f
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, _consts[58]))
	p = ao
	goto s
t:
	m.StepsLeft = b - 1
	aq = m.T0[p].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		i = p
		j = f
		k = F
		goto a
	}
	h = aq
	goto u
v:
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(at) <= 23 {
		goto L
	}
M:
	J = *(*int64)(unsafe.Add(a, _consts[60]))
	if J <= 0 {
		goto c
	}
	K = base.I64_extend_i32_s(h)
	L = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if J-K <= L {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
c:
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	q = au
	goto w
L:
	*(*int32)(unsafe.Add(a, _consts[59])) = 24
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	N = *(*int64)(unsafe.Add(a, _consts[63]))
	if N == 0 {
		goto c
	}
	if L < N-K {
		goto c
	}
	m.StepsLeft = b
	return 17927812
x:
	m.StepsLeft = b - 1
	aw = m.T0[q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		i = h
		j = q
		k = 2
		goto a
	}
	d = aw
	goto y
z:
	if d != 0 {
		az = *(*int32)(unsafe.Add(a, _consts[64]))
		r = az
		goto A
	}
	m.StepsLeft = b
	return 17927812
B:
	m.StepsLeft = b - 1
	aB = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = d
		j = r
		k = 3
		goto a
	}
	x = aB
	goto C
D:
	aE = 18699368
	aF = *(*int32)(unsafe.Add(a, _consts[61]))
	y = aF + x
	*(*int32)(unsafe.Add(a, _consts[61])) = y
	aG = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(aG) < uint32(y) {
		goto O
	}
P:
	aH = 18699404
	aI = *(*int32)(unsafe.Add(a, _consts[66]))
	z = aI + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = z
	aJ = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(z) <= uint32(aJ) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = z
	c = d
	goto b
O:
	*(*int32)(unsafe.Add(a, _consts[65])) = y
	goto P
F:
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	s = aL
	goto G
H:
	m.StepsLeft = b - 1
	aN = m.T0[s].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = s
		j = H
		k = 4
		goto a
	}
	t = aN
	goto I
J:
	if t != 0 {
		c = t
		goto b
	}
	m.StepsLeft = b
	return 17927812
K:
	if l != 0 {
		goto Q
	}
	I = 1000000000
R:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return c
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+128))
	I = aR
	goto R
}
func Fn1739(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, V, W, X, Y, Z, p, aa, ab, ac, ad, f, q, I, g, ae int32
	var af, ag, ah, ai, aj, ak, e, al, am, r, J, an, K, ao, ap, B int32
	var aq, s, ar, as, t, at, au, u, av, aw, L, ax, h, ay, az, aA int32
	var v, w, aB, aC, aD, d, aE, aF, aG, x, C, aH, aI, aJ, D, aK int32
	var aL, aM, E, aN, aO, aP, F, aQ, G, N, O, aR, aS, H, aT, aU int32
	var aV, P, y, aW, Q, z, aX, c, aY, aZ, i, j, k, l, a0, a1 int32
	var a2, a3, a4, a5, A, a6, a7, a8 int32
	var R, S, T, U, n int64
	_, _ = aL, aO
	o = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	f = l0
	q = o
	I = o
	g = o
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	e = o
h:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto i
	}
	r = base.B2i32(f == 0)
j:
	if r != 0 {
		goto k
	}
	J = 1
l:
	if J != 0 {
		goto m
	}
	s = q
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	t = r
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	u = t
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	h = u
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	v = s
	w = g
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	d = h
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	x = v
	C = w
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	D = C
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	G = x
	N = d
	O = D
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	H = N
F:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	P = G
H:
	y = P
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	Q = y
K:
	z = Q
c:
	aX = m.G1
	if aX == 0 {
		goto L
	}
	c = z
d:
	aY = m.G1
	if aY == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = aa
	q = ac
	I = ad
	g = ab
	goto f
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	m.StepsLeft = b
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto h
i:
	r = I
	goto j
k:
	J = al
	goto l
m:
	an = m.G1
	K = 0
	if base.B2i32(an == K)|base.B2i32(e == K) != 0 {
		goto N
	}
	B = q
O:
	aq = m.G1
	if aq == 0 {
		y = B
		goto I
	}
	s = B
	goto n
N:
	m.StepsLeft = b - 1
	ao = Fn1684(m, f, 40)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		i = q
		j = r
		k = g
		l = 0
		goto a
	}
	B = ao
	goto O
o:
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	t = base.B2i32(as == 0)
	goto p
q:
	if t != 0 {
		G = s
		N = t
		O = g
		goto D
	}
	au = *(*int32)(unsafe.Add(a, _consts[58]))
	u = au
	goto r
s:
	m.StepsLeft = b - 1
	aw = m.T0[u].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	L = 1
	ax = m.G1
	if ax == L {
		i = s
		j = u
		k = g
		l = L
		goto a
	}
	h = aw
	goto t
u:
	az = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(az) <= 39 {
		goto P
	}
Q:
	R = *(*int64)(unsafe.Add(a, _consts[60]))
	if R <= 0 {
		goto b
	}
	S = base.I64_extend_i32_s(h)
	T = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if R-S <= T {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
b:
	aA = *(*int32)(unsafe.Add(a, _consts[57]))
	v = 0
	w = aA
	goto v
P:
	*(*int32)(unsafe.Add(a, _consts[59])) = 40
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	U = *(*int64)(unsafe.Add(a, _consts[63]))
	if U == 0 {
		goto b
	}
	if T < U-S {
		goto b
	}
	z = 0
	goto c
w:
	m.StepsLeft = b - 1
	aC = m.T0[w].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		i = v
		j = h
		k = w
		l = 2
		goto a
	}
	d = aC
	goto x
y:
	aF = base.B2i32(d == 0)
	if d == 0 {
		z = v
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, _consts[64]))
	x = aG
	C = aF
	goto z
A:
	m.StepsLeft = b - 1
	aI = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		i = x
		j = d
		k = C
		l = 3
		goto a
	}
	D = aI
	goto B
C:
	aL = 18699368
	aM = *(*int32)(unsafe.Add(a, _consts[61]))
	E = D + aM
	*(*int32)(unsafe.Add(a, _consts[61])) = E
	aN = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(aN) < uint32(E) {
		goto S
	}
T:
	aO = 18699404
	aP = *(*int32)(unsafe.Add(a, _consts[66]))
	F = aP + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = F
	aQ = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(aQ) < uint32(F) {
		goto U
	}
V:
	c = d
	goto d
S:
	*(*int32)(unsafe.Add(a, _consts[65])) = E
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[67])) = F
	goto V
E:
	aS = *(*int32)(unsafe.Add(a, _consts[57]))
	H = aS
	goto F
G:
	m.StepsLeft = b - 1
	aU = m.T0[H].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = G
		j = H
		k = O
		l = 4
		goto a
	}
	P = aU
	goto H
J:
	if y != 0 {
		c = y
		goto d
	}
	Q = 0
	goto K
L:
	m.StepsLeft = b
	return z
M:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aZ)
	m.StepsLeft = b
	return c
}
func Fn1751(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aM, aN, aO, aP, aQ, j, aR, aS, aT, aU, aV, c, Y, p, C int32
	var Z, aW, aX, aY, aZ, a0, a1, a2, q, a3, g, a4, D, aa, r, E int32
	var ab, s, a5, a6, a7, ac, F, t, ad, ae, a8, af, a9, ag, u, G int32
	var ah, H, I, ai, aj, h, ak, ba, bb, al, v, k, w, am, an, ao int32
	var x, J, K, L, ap, bc, aq, ar, y, l, as, z, at, bd, be, au int32
	var e, N, bf, bg, bh, av, aw, bi, ax, bj, bk, bl, bm, bn, bo, i int32
	var bp, ay, A, bq, az, aA, aB, aC, O, P, br, aD, Q, bs, aE, bt int32
	var aF, B, R, bu, aG, n, bv, bw, f, bx, aH, by, bz, aI, S, aJ int32
	var bA, bB, bC, aK, aL, bD, bE, T, U, V, W, X, bF, bG, bH, bI int32
	var bJ, bK, o, bL, bM, bN int32
	d = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	c = l0
	Y = d
	p = d
	C = d
	Z = d
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	q = d
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	x = Y
	J = p
	K = C
	L = Z
	ap = d
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	aq = x
	ar = J
l:
	y = aq
	l = ar
	as = K
	z = L
	at = ap
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto n
	}
	e = as
	N = at
o:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto p
	}
	if N != 0 {
		i = z
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	av = bh
q:
	if av != 0 {
		goto r
	}
	aw = 1
s:
	if aw != 0 {
		goto t
	}
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	i = z
c:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	az = y
	aA = l
y:
	aB = az
	aC = aA
	O = e
	P = i
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	B = aB
	R = aC
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
D:
	aG = B
	n = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto F
	}
	f = aG
G:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	aI = n
K:
	S = f
	aJ = aI
L:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aK = bC
N:
	if aK != 0 {
		goto O
	}
	aL = 1
P:
	if aL != 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = aR
	Y = aV
	p = aS
	C = aT
	Z = aU
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = X
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = W
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if a4 == 0 {
		goto S
	}
	am = p
	an = C
	ao = d
T:
	x = base.B2i32(g <= 0)
	J = am
	K = an
	L = g
	ap = ao
	goto j
S:
	D = 1
	if g <= 0 {
		v = p
		k = D
		w = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 1 {
		goto U
	}
	I = D
	ai = d
	aj = d
V:
	h = *(*int32)(unsafe.Add(a, uint32(aa+aj<<4)+4))
	if h == 0 {
		v = h
		k = I
		w = ai
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bb != 0 {
		goto W
	}
	al = I
X:
	v = h
	k = al
	w = ak
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(k)
	am = v
	an = k
	ao = w
	goto T
U:
	r = aa + 20
	E = D
	ab = d
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if s != 0 {
		goto Z
	}
	F = E
aa:
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = 0
	ae = base.B2i32(t == ad)
	if ae == ad {
		goto ab
	}
	u = F
	G = ae
ac:
	ah = r + 32
	H = ab + 2
	if g&2147483646 != H {
		r = ah
		E = u
		ab = H
		goto Y
	}
	if g&1 == 0 {
		v = ah
		k = u
		w = G
		goto b
	}
	I = u
	ai = G
	aj = H
	goto V
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if a7 != 0 {
		goto ad
	}
	ac = E
ae:
	F = ac
	goto aa
ad:
	ac = 0
	goto ae
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = af
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a9 != 0 {
		goto af
	}
	ag = F
ag:
	u = ag
	G = af
	goto ac
af:
	ag = 0
	goto ag
W:
	al = 0
	goto X
k:
	if x != 0 {
		aB = x
		aC = J
		O = K
		P = L
		goto z
	}
	aq = 0
	ar = 12
	goto l
n:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(be+l)))
	e = au
	N = base.B2i32(au == 0)
	goto o
p:
	av = N
	goto q
r:
	aw = bf
	goto s
t:
	bi = m.G1
	ax = 0
	if base.B2i32(bi == ax)|base.B2i32(q == ax) != 0 {
		goto ah
	}
ai:
	bk = m.G1
	if bk == 0 {
		goto aj
	}
	goto u
ah:
	m.StepsLeft = b - 1
	Fn1760(m, e)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		T = y
		U = l
		V = e
		W = z
		X = 0
		goto a
	}
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = bl
	goto c
v:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+78)))
	bo = bn | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+78)) = uint16(bo)
	goto w
x:
	ay = l + 16
	A = y + 1
	bq = base.B2i32(A < i)
	if A < i {
		y = A
		l = ay
		as = e
		z = i
		at = bq
		goto m
	}
	az = A
	aA = ay
	goto y
A:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD != 0 {
		goto ak
	}
al:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt & -18
	aF = *(*int32)(unsafe.Add(a, uint32(c)+436))
	B = base.B2i32(aF == 0)
	R = aF
	goto B
ak:
	Q = aD
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+152)) = uint8(bs)
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aE != 0 {
		Q = aE
		goto am
	}
	goto al
C:
	if B != 0 {
		S = B
		aJ = R
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	goto D
F:
	bw = *(*int32)(unsafe.Add(a, uint32(n)+24))
	f = bw
	goto G
H:
	m.StepsLeft = b - 1
	Fn1761(m, n)
	a = m.M
	b = m.StepsLeft
	aH = 1
	by = m.G1
	if by == aH {
		T = f
		U = n
		V = O
		W = P
		X = aH
		goto a
	}
	goto I
J:
	if f != 0 {
		aG = f
		n = f
		goto E
	}
	aI = f
	goto K
M:
	aK = S
	goto N
O:
	aL = bA
	goto P
Q:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 2) != 0 {
		goto an
	}
d:
	goto R
an:
	m.StepsLeft = b - 1
	Fn1762(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		T = S
		U = aJ
		V = O
		W = P
		X = 2
		goto a
	}
	goto d
	goto d
}
func Fn1800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aF, aG, aH, aI, aJ, o, aK, aL, aM, aN, aO, e, g, H, p int32
	var f, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX, c, Y, aY, aZ, Z int32
	var a0, a1, I, a2, J, a3, a4, aa, a5, K, a6, a7, ab, B, a8, a9 int32
	var ba, ac, u, q, bb, bc, C, bd, ad, be, bf, ae, bg, D, bh, af int32
	var bi, bj, bk, bl, bm, ag, bn, bo, r, L, bp, bq, br, bs, bt, bu int32
	var bv, N, bw, bx, ah, by, v, ai, aj, bz, ak, bA, bB, bC, bD, bE int32
	var O, bF, al, bG, d, P, bH, bI, bJ, bK, am, bL, an, Q, bM, ao int32
	var bN, bO, ap, aq, w, bP, ar, as, at, au, bQ, bR, bS, bT, bU, bV int32
	var av, bW, bX, bY, bZ, b0, s, b1, b2, aw, E, x, y, b3, F, ax int32
	var ay, R, G, b4, b5, b6, az, b7, b8, aA, S, z, T, b9, U, ca int32
	var V, cb, aB, cc, cd, ce, W, aC, cf, aD, cg, ch, i, j, k, l int32
	var n, ci, cj, ck, cl, cm, cn, t, co, cp, cq int32
	var cr, aE, A int64
	_ = cg
	X = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	e = l0
	g = l1
	H = l2
	p = l3
	f = l4
	aE = 0
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	h = X
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	c = H
	Y = X
	A = aE
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
n:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(h == Z) != 0 {
		goto o
	}
	I = p
p:
	a2 = m.G1
	if a2 == 0 {
		u = g
		q = I
		goto d
	}
	J = I
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	K = J
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	B = K
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	ac = B
w:
	u = g
	q = ac
d:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	C = e
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	ae = C
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	D = ae
C:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 4) != 0 {
		goto D
	}
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	s = D
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	E = u
	x = q
	y = f
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	R = E
	G = y
K:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	az = R
M:
	b7 = m.G1
	if b7 == 0 {
		goto N
	}
	aA = x
O:
	S = az
	z = aA
	T = G
e:
	b9 = m.G1
	if b9 != 0 {
		goto P
	}
	U = base.B2i32(z&18 == 0)
Q:
	ca = m.G1
	if ca == 0 {
		goto R
	}
	W = s
	aC = T
S:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
c:
	m.StepsLeft = b
	return
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cr = *(*int64)(unsafe.Add(a, uint32(o)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aK
	g = aO
	H = aL
	p = aM
	f = aN
	aE = cr
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 28
	m.StepsLeft = b
	return
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	h = aV
	goto j
k:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	c = aX
	Y = p - 1
	A = base.I64_extend_i32_s(H)
	goto l
m:
	switch Y {
	case 0:
	default:
		B = p
		goto u
	case 15:
		J = p
		goto q
	}
	goto n
o:
	m.StepsLeft = b - 1
	a0 = Fn1801(m, c, g, A, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		i = e
		j = g
		k = p
		l = f
		n = 0
		goto a
	}
	I = a0
	goto p
r:
	m.StepsLeft = b - 1
	a4 = Fn1801(m, c, g, A, f)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a5 = m.G1
	if a5 == aa {
		i = e
		j = g
		k = J
		l = f
		n = aa
		goto a
	}
	K = a4
	goto s
t:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ab = a7 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ab)
	u = ab
	q = K
	goto d
v:
	m.StepsLeft = b - 1
	a9 = Fn1729(m, c, g, A, B, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = e
		j = g
		k = B
		l = f
		n = 2
		goto a
	}
	ac = a9
	goto w
x:
	switch q {
	case 0:
		s = e
		goto G
	default:
		D = e
		goto C
	case 18:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	C = bc
	goto y
z:
	ad = 1
	m.StepsLeft = b - 1
	be = Fn1729(m, C, 16862758, -1, ad, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ad {
		i = C
		j = u
		k = q
		l = f
		n = 3
		goto a
	}
	ae = be
	goto A
B:
	m.StepsLeft = b
	return
D:
	af = 0
	bi = m.G1
	if bi == 2 {
		goto U
	}
	r = D
	L = af
V:
	bp = m.G1
	if bp == 2 {
		goto W
	}
	N = af
X:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	v = ah
	ai = base.B2i32(by&144 == 0)
Z:
	if ai != 0 {
		goto aa
	}
	aj = 1
ab:
	if aj != 0 {
		goto ac
	}
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
af:
	O = v
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	d = r
	P = O
ai:
	bH = m.G1
	if bH == 0 {
		goto aj
	}
	Q = P
ak:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
b:
	bZ = m.G1
	if bZ == 1 {
		i = D
		j = u
		k = q
		l = f
		n = 4
		goto a
	}
	goto E
U:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	r = bn
	L = bo
	goto V
f:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = au
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto b
W:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	N = bv
	goto X
Y:
	v = L
	ai = L
	goto Z
aa:
	aj = bw
	goto ab
ac:
	bz = m.G1
	ak = 0
	if base.B2i32(bz == ak)|base.B2i32(N == ak) != 0 {
		goto ao
	}
ap:
	bB = m.G1
	if bB == 0 {
		goto aq
	}
	goto ad
ao:
	m.StepsLeft = b - 1
	Fn1730(m, v)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		as = r
		at = v
		au = 0
		goto f
	}
	goto ap
aq:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	O = bC
	goto ag
ae:
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bE)
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 7
	al = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(al)+83)))
	d = al
	P = bG
	goto ai
aj:
	if P != 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bI != 0 {
		goto b
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bK {
		goto ar
	}
as:
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(am)
	bL = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bL + 1
	an = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if an == am {
		goto b
	}
	Q = an
	goto ak
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto as
al:
	m.StepsLeft = b - 1
	Fn1725(m, Q, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bN = m.G1
	if bN == ao {
		as = d
		at = Q
		au = ao
		goto f
	}
	goto am
an:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 7
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+164))
	if aq == 0 {
		goto b
	}
	w = aq
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 7
	bP = *(*int32)(unsafe.Add(a, uint32(w)+40))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = bP + 1
	ar = *(*int32)(unsafe.Add(a, uint32(w)+164))
	if ar != 0 {
		w = ar
		goto at
	}
	goto b
F:
	m.StepsLeft = b
	return
H:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	E = aw & 2
	x = aw
	y = b2
	goto I
J:
	if E == 0 {
		goto au
	}
	F = y & 255
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ay = base.B2i32(F == ax)
	if F == ax {
		S = ay
		z = x
		T = F
		goto e
	}
	R = ay
	G = F
	goto K
au:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(y)
	S = E
	z = x
	T = y
	goto e
L:
	m.StepsLeft = b - 1
	b5 = Fn1803(m, c, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = s
		j = R
		k = x
		l = G
		n = 5
		goto a
	}
	az = b5
	goto M
N:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aA = b8
	goto O
P:
	U = S
	goto Q
R:
	if U != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z&1024 != 0 {
		goto av
	}
	aB = V
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if aB <= cd {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 18
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	W = ce
	aC = V
	goto S
av:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = V + cb
	goto aw
T:
	aD = 1
	m.StepsLeft = b - 1
	cg = Fn1729(m, W, 16862758, -1, aD, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aD {
		i = W
		j = U
		k = z
		l = aC
		n = 6
		goto a
	}
	goto c
	goto c
}
func Fn1886(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, ag, ah, ai, aj, ak, v, al, am, an, ao, c, b, P, Q, ap int32
	var aq, ar, as, at, au, av, j, aw, ax, l, D, ay, E, az, R, S int32
	var T, aA, aB, n, k, aC, U, aD, V, aE, aF, o, aG, W, aH, X int32
	var aI, Y, aJ, F, aK, Z, aL, aM, G, aN, aa, ab, H, aO, ac, aP int32
	var aQ, w, aR, ad, I, aS, aT, aU, ae, x, aV, f, e, aW, i, aX int32
	var g, aY, aZ, y, z, J, a0, K, L, p, a1, a2, a3, af, a4, a5 int32
	var a6, a7, N, O, A, a8, a9, ba, h, bb, q, r, s, t, u, bc int32
	var bd, be, bf, bg, bh, B, bi, bj, bk int32
	var bl int64
	C = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	c = l0
	b = l1
	P = C
	Q = C
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	j = C
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	l = P
	D = Q
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	n = l
	k = D
m:
	aC = m.G1
	if n != 0 {
		goto n
	}
	U = 1
o:
	if U != 0 {
		goto p
	}
	Z = n
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	G = Z
s:
	aN = m.G1
	if aN|G == 0 {
		goto t
	}
	H = G
u:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	w = H
w:
	aR = m.G1
	if w != 0 {
		goto x
	}
	ad = 1
y:
	if ad == 0 {
		g = w
		goto c
	}
	I = w
z:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	ae = I
B:
	x = ae
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	g = x
c:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	y = c
	z = g
	J = k
d:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
G:
	K = y
	L = z
	p = J
e:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
	N = K
	O = b
	A = L
I:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	h = A
a:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	am = *(*int32)(unsafe.Add(a, uint32(v)+8))
	an = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = al
	b = ao
	P = am
	Q = an
	goto g
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = u
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = d
	return 0
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto i
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = 0
	D = ax
	goto k
l:
	if D != 0 {
		h = l
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if E != 0 {
		goto N
	}
	S = E
O:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	aA = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+232))
	n = base.B2i32(aB == T)
	k = S
	goto m
N:
	if E&3 != 0 {
		h = l
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	R = az & 8
	if R != 0 {
		h = l
		goto a
	}
	S = R
	goto O
n:
	U = aC
	goto o
p:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(j == V) != 0 {
		goto P
	}
	o = n
Q:
	aG = m.G1
	if o != 0 {
		goto R
	}
	W = 1
S:
	if W == 0 {
		g = o
		goto c
	}
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto T
	}
	F = o
U:
	aK = m.G1
	if aK == 0 {
		x = F
		goto C
	}
	Z = F
	goto q
P:
	m.StepsLeft = d - 1
	aE = Fn1753(m, b)
	a = m.M
	d = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		q = c
		r = b
		s = n
		t = k
		u = 0
		goto b
	}
	o = aE
	goto Q
R:
	W = aG
	goto S
T:
	X = 0
	m.StepsLeft = d - 1
	aI = Fn1765(m, c, b, X, X)
	a = m.M
	d = m.StepsLeft
	Y = 1
	aJ = m.G1
	if aJ == Y {
		q = c
		r = b
		s = o
		t = k
		u = Y
		goto b
	}
	F = aI
	goto U
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	G = aM & 8
	goto s
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ab = base.B2i32(aa != 3)
	if aa != 3 {
		I = ab
		goto z
	}
	H = ab
	goto u
v:
	ac = 1
	m.StepsLeft = d - 1
	aP = Fn1767(m, c, ac)
	a = m.M
	d = m.StepsLeft
	aQ = m.G1
	if aQ == ac {
		q = c
		r = b
		s = H
		t = k
		u = 2
		goto b
	}
	w = aP
	goto w
x:
	ad = aR
	goto y
A:
	m.StepsLeft = d - 1
	aT = Fn1768(m, c, b)
	a = m.M
	d = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		q = c
		r = b
		s = I
		t = k
		u = 3
		goto b
	}
	ae = aT
	goto B
D:
	if x != 0 {
		g = x
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b == aW {
		goto V
	}
W:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = f
	if f != 0 {
		y = f
		z = i
		J = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	K = f
	L = i
	p = e
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	goto W
Y:
	aX = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+41)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	K = f
	L = i
	p = e
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	if f == 0 {
		goto Y
	}
	y = f
	z = i
	J = e
	goto d
E:
	switch g&255 - 10 {
	case 0, 3:
	default:
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 1155
	aZ = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	h = g
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = z
	goto G
H:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	a3 = a2&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(a3)
	af = 0
	bl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if bl != 0 {
		h = af
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if a4 == 0 {
		h = af
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, _consts[68]))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	N = a7
	O = a5
	A = a6
	goto I
J:
	m.StepsLeft = d - 1
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, N, O, 0)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		q = N
		r = O
		s = A
		t = p
		u = 4
		goto b
	}
	goto K
L:
	m.StepsLeft = d
	return 0
M:
	m.StepsLeft = d
	return h
}
func Fn1890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ao, ap, aq, ar, as, f, at, au, av, aw, ax, ay, az, aA, c int32
	var l, R, H, S, I, J, K, aB, aC, aD, aE, aF, aG, aH, j, aI int32
	var T, U, aJ, d, x, aK, V, W, X, L, k, n, Y, Z, aL, aa int32
	var ab, ac, h, i, aM, aN, N, y, aO, ad, aP, aQ, o, aR, aS, ae int32
	var aT, aU, af, z, ag, aV, ah, ai, A, p, B, C, D, aW, aX, O int32
	var aY, aZ, a0, a1, a2, a3, E, a4, aj, a5, a6, a7, a8, a9, F, ba int32
	var bb, G, bc, bd, be, P, bf, bg, bh, bi, bj, ak, al, am, an, bk int32
	var bl, Q, bm, bn, bo, q, r, s, t, u, v, w, bp, bq, br, bs int32
	var bt, bu, g, bv, bw, bx int32
	_, _, _ = aP, bg, bi
	e = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	c = l0
	l = l1
	R = e
	H = e
	S = e
	I = e
	J = e
	K = e
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	j = e
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	d = R
	x = S
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	V = x
	W = I
l:
	X = e
	L = H
	k = V
	n = W
	Y = J
	Z = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL == 0 {
		goto n
	}
	ac = X
	h = Y
	i = Z
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	y = L
q:
	aO = m.G1
	ad = 0
	if base.B2i32(aO == ad)|base.B2i32(j == ad) != 0 {
		goto r
	}
s:
	o = y
c:
	aR = m.G1
	if aR == 0 {
		goto t
	}
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	ah = k
	ai = n
y:
	A = o
	p = ah
	B = ai
	C = h
	D = i
z:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	O = l
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	E = O
D:
	a4 = m.G1
	if E != 0 {
		goto E
	}
	aj = 1
F:
	if aj != 0 {
		goto G
	}
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	F = E
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	G = F
L:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	P = p
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	al = G
P:
	am = al
	an = P
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
	Q = am
S:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
b:
	bo = m.G1
	if bo == 0 {
		goto U
	}
d:
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 32
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c = at
	l = au
	R = av
	H = aA
	S = aw
	I = ax
	J = ay
	K = az
	goto f
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = w
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 32
	m.StepsLeft = b
	return
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	j = aH
	goto h
i:
	T = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if T == 0 {
		goto d
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = U
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+408))
	d = T
	x = base.B2i32(aJ <= U)
	goto j
k:
	if x != 0 {
		A = H
		p = x
		B = I
		C = J
		D = K
		goto z
	}
	V = d
	W = 0
	goto l
n:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ac = base.B2i32(ab == 0)
	h = aa
	i = ab
	goto o
p:
	if ac != 0 {
		o = L
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(aN+l)))
	if N == 0 {
		o = N
		goto c
	}
	y = N
	goto q
r:
	m.StepsLeft = b - 1
	aP = m.T0[y].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		q = l
		r = y
		s = k
		t = n
		u = h
		v = i
		w = 0
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn1761(m, h)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aT = m.G1
	if aT == ae {
		q = l
		r = o
		s = k
		t = n
		u = h
		v = i
		w = ae
		goto a
	}
	goto w
x:
	af = k + 4
	z = n + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+408))
	aV = base.B2i32(z < ag)
	if z < ag {
		X = aV
		L = o
		k = af
		n = z
		Y = h
		Z = i
		goto m
	}
	ah = af
	ai = z
	goto y
A:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+380))
	O = base.B2i32(uint32(aX) <= uint32(d))
	goto B
C:
	if O != 0 {
		goto V
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(aZ) <= uint32(d) {
		goto W
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(a1)) {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = a2
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		goto b
	}
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	E = base.B2i32(a3 == 0)
	goto D
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	goto b
E:
	aj = a4
	goto F
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto X
	}
Y:
	a7 = m.G1
	if a7 == 0 {
		goto b
	}
	goto H
X:
	m.StepsLeft = b - 1
	Fn1663(m, c, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		q = E
		r = A
		s = p
		t = B
		u = C
		v = D
		w = 2
		goto a
	}
	goto Y
I:
	a9 = *(*int32)(unsafe.Add(a, _consts[56]))
	F = base.B2i32(a9 == 0)
	goto J
K:
	if F != 0 {
		am = F
		an = p
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, _consts[64]))
	G = bb
	goto L
M:
	m.StepsLeft = b - 1
	bd = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		q = G
		r = A
		s = p
		t = B
		u = C
		v = D
		w = 3
		goto a
	}
	P = bd
	goto N
O:
	bg = 18699368
	bh = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = bh - P
	bi = 18699404
	bj = *(*int32)(unsafe.Add(a, _consts[66]))
	ak = bj - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = ak
	al = ak
	goto P
R:
	bl = *(*int32)(unsafe.Add(a, _consts[69]))
	Q = bl
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		q = Q
		r = A
		s = an
		t = B
		u = C
		v = D
		w = 4
		goto a
	}
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 0
	goto d
}
func Fn2035(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, K, L, N, O, P, i, Q, R, S, T, U, e, o, B, C int32
	var x, V, W, X, Y, Z, aa, ab, j, ac, ad, b, D, ae, af, ag int32
	var p, q, g, ah, E, ai, aj, ak, y, al, F, am, c, f, k, an int32
	var ao, ap, aq, ar, as, at, au, G, av, aw, ax, ay, r, az, aA, s int32
	var aB, aC, aD, z, aE, aF, aG, aH, aI, H, I, J, aJ, aK, A, aL int32
	var aM, aN, aO, t, u, v, w, aP, aQ, aR, aS, aT, aU, l, aV, aW int32
	var aX int32
	var h, aY, aZ, a0, a1, a2 int64
	_, _ = aF, aH
	n = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	e = l0
	o = l1
	B = n
	C = n
	x = n
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	j = n
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	p = o
	q = B
	g = C
i:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(j == E) != 0 {
		goto j
	}
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	y = p
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	c = y
	f = q
	k = x
o:
	an = m.G1
	if an == 0 {
		goto p
	}
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw == 0 {
		goto a
	}
c:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	r = f
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	s = r
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	z = s
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	I = z
A:
	J = I
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	A = J
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
a:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = Q
	o = U
	B = R
	C = S
	x = T
	goto e
b:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	m.StepsLeft = d
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto g
h:
	ad = m.G0
	b = ad - 80
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 8
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	ag = *(*int32)(unsafe.Add(a, uint32(o)+20))
	p = ag
	q = b + 52
	g = b
	goto i
j:
	m.StepsLeft = d - 1
	m.T0[p].(func(*base.Module, int32))(m, q)
	a = m.M
	d = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		t = p
		u = q
		v = x
		w = 0
		goto b
	}
	goto k
l:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = base.B2i32(ak <= 0)
	goto m
n:
	if y != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = am
	f = F
	k = base.B2i32(F == 0)
	goto o
p:
	if k != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(ao) <= uint32(c) {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(ap) <= uint32(c) {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(ar)) {
		as = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = as
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		goto a
	}
G:
	at = *(*int32)(unsafe.Add(a, uint32(f)+552))
	if at == 0 {
		goto c
	}
	goto q
H:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	goto a
r:
	m.StepsLeft = d - 1
	Fn1663(m, f, c)
	a = m.M
	d = m.StepsLeft
	G = 1
	av = m.G1
	if av == G {
		t = c
		u = f
		v = k
		w = G
		goto b
	}
	goto s
t:
	if c == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[56]))
	r = base.B2i32(ay == 0)
	goto u
v:
	if r != 0 {
		J = r
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, _consts[64]))
	s = aA
	goto w
x:
	m.StepsLeft = d - 1
	aC = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		t = c
		u = s
		v = k
		w = 2
		goto b
	}
	z = aC
	goto y
z:
	aF = 18699368
	aG = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = aG - z
	aH = 18699404
	aI = *(*int32)(unsafe.Add(a, _consts[66]))
	H = aI - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = H
	I = H
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, _consts[69]))
	A = aK
	goto D
E:
	m.StepsLeft = d - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		t = c
		u = A
		v = k
		w = 3
		goto b
	}
	goto a
F:
	aY = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = a2
	aO = *(*int32)(unsafe.Add(a, uint32(g)+72))
	m.G0 = g + 80
	m.StepsLeft = d
	return aO
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, b, K int32
	var p, Z, aa, ab, ac, aO, aP, aQ, aR, aS, aT, aU, l, aV, aW, ad int32
	var L, aX, aY, ae, j, q, d, r, aZ, a0, af, a1, N, a2, s, t int32
	var a3, ag, a4, a5, u, a6, a7, a8, ah, ai, v, w, a9, aj, O, P int32
	var ba, ak, bb, al, f, g, x, bc, bd, am, be, n, an, ao, bf, bg int32
	var bh, bi, bj, bk, y, bl, bm, bn, h, Q, z, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, ap, bx, by, o, bz, aq, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, A, bJ, bK, bL, ar, bM, bN, bO, as, at, bP, au, av int32
	var R, S, bQ, aw, B, C, bR, bS, bT, ax, bU, bV, bW, bX, bY, D int32
	var bZ, b0, b1, b2, T, U, E, ay, b3, b4, b5, b6, b7, b8, b9, az int32
	var ca, cb, V, W, cc, aA, cd, ce, cf, cg, ch, ci, cj, ck, F, cl int32
	var cm, cn, co, cp, cq, X, cr, cs, ct, cu, cv, cw, G, H, I, J int32
	var cx, cy, cz, cA, cB, cC, i, cD, cE, cF int32
	var cG, aB, Y, cH int64
	k = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	b = l0
	K = l1
	p = l2
	Z = k
	aa = k
	ab = k
	ac = k
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	l = k
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	j = Z
	q = aa
	d = ab
	r = ac
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	s = j
	t = q
o:
	a3 = m.G1
	ag = 0
	if base.B2i32(a3 == ag)|base.B2i32(l == ag) != 0 {
		goto p
	}
	u = s
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	ai = u
s:
	v = ai
	w = t
c:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	O = v
	P = w
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	f = p
	g = O
	x = P
w:
	bc = m.G1
	bd = m.G1
	if bd != 0 {
		goto x
	}
	if x != 0 {
		R = f
		S = x
		goto d
	}
	am = f + 1
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = am
	an = base.B2i32(uint32(am) < uint32(be))
y:
	if an != 0 {
		goto z
	}
	ao = 1
A:
	if ao != 0 {
		goto B
	}
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	au = f
	av = n
E:
	R = au
	S = av
d:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	B = R
	C = S
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
e:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	X = B
L:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
a:
	cw = m.G1
	if cw == 0 {
		goto P
	}
Q:
	m.StepsLeft = c
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aH
	K = aN
	p = aI
	Z = aJ
	aa = aK
	ab = aL
	ac = aM
	goto i
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = J
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 28
	m.StepsLeft = c
	return
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = aU
	goto k
l:
	aW = m.G0
	ad = aW - 16
	m.G0 = ad
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(L)+320))
	if aX != 0 {
		goto R
	}
S:
	ae = *(*int32)(unsafe.Add(a, uint32(L)+396))
	j = L
	q = base.B2i32(ae == 0)
	d = ad
	r = ae
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + 1
	goto S
n:
	if q != 0 {
		v = j
		w = q
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+404))
	N = base.I32_rem_u_s(af, a1)
	if N != 0 {
		v = j
		w = N
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+400))
	s = a2
	t = N
	goto o
p:
	m.StepsLeft = c - 1
	a4 = m.T0[r].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		G = p
		H = s
		I = t
		J = 0
		goto b
	}
	u = a4
	goto q
r:
	a7 = base.B2i32(u == 0)
	if u == 0 {
		v = a7
		w = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = ah
	goto s
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = aj
	P = base.B2i32(aj == 0)
	goto u
v:
	if P != 0 {
		goto a
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O - ak
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = al
	g = b + 52
	x = base.B2i32(al == 0)
	goto w
x:
	n = x
	an = r
	goto y
z:
	ao = bc
	goto A
B:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto T
	}
U:
	bN = m.G1
	if bN == 0 {
		R = f
		S = n
		goto d
	}
	goto C
T:
	bg = m.G1
	if bg == 2 {
		goto V
	}
	h = g
	Q = 17013873
	z = 1
	aB = 0
W:
	bo = m.G1
	if bo != 0 {
		goto X
	}
	Y = base.I64_extend_i32_s(z)
Y:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto Z
	}
	ap = 0
aa:
	if base.B2i32(bp == 0)|base.B2i32(ap == 0) != 0 {
		goto ab
	}
	o = z
ac:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)&base.B2i32(aq < o) != 0 {
		goto ad
	}
f:
	ar = 1
	bM = m.G1
	if bM == ar {
		G = f
		H = g
		I = n
		J = ar
		goto b
	}
	goto U
V:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cG = *(*int64)(unsafe.Add(a, uint32(y)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = bl
	Q = bn
	z = bm
	aB = cG
	goto W
ae:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = Y
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	goto f
X:
	Y = aB
	goto Y
Z:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = bw
	goto aa
ab:
	m.StepsLeft = c - 1
	bx = Fn1678(m, h, Y)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ae
	}
	o = bx
	goto ac
ad:
	if o != 0 {
		goto af
	}
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o + bC
	goto f
af:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, bA+bB, Q, o)
	goto ag
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = as + f
	bP = 10
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bP)
	au = at
	av = as
	goto E
F:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = aw
	C = base.B2i32(aw == 0)
	goto G
H:
	if C != 0 {
		goto e
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(d))) = cH
	goto I
J:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ah
	}
	T = g
	U = B
	E = d
	ay = ax
ai:
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	az = ax
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	W = ay
am:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(az == aA) != 0 {
		goto an
	}
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
g:
	co = m.G1
	if co == 1 {
		G = B
		H = g
		I = C
		J = 2
		goto b
	}
	goto e
ah:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	T = bZ
	U = b0
	E = b1
	ay = b2
	goto ai
aq:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(F))) = T
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = W
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	goto g
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	az = b9
	goto ak
al:
	cb = m.G0
	V = cb - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E
	W = V
	goto am
an:
	m.StepsLeft = c - 1
	Fn1673(m, T, U, E)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aq
	}
	goto ao
ap:
	m.G0 = W + 16
	goto g
K:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = cq
	goto L
M:
	m.StepsLeft = c - 1
	Fn1673(m, g, K, X)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		G = X
		H = g
		I = C
		J = 3
		goto b
	}
	goto N
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cu != 7 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	goto a
P:
	m.G0 = d + 16
	goto Q
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, e, aP, aQ, aR, aS, aT, aU, d, u, f int32
	var af, ag, ah, aV, aW, aX, aY, aZ, a0, a1, g, a2, a3, ai, aj, a4 int32
	var J, b, h, K, a5, a6, a7, a8, ak, l, al, a9, ba, v, bb, am int32
	var an, bc, bd, be, bf, bg, w, bh, bi, bj, bk, L, N, n, ao, bl int32
	var bm, bn, bo, bp, bq, br, ap, bs, bt, O, P, bu, aq, bv, bw, ar int32
	var bx, by, bz, bA, bB, bC, bD, x, bE, bF, bG, as, bH, Q, bI, bJ int32
	var R, at, bK, bL, y, bM, z, A, bN, au, bO, bP, S, av, bQ, T int32
	var aw, B, U, bR, ax, bS, bT, bU, bV, bW, C, bX, bY, bZ, b0, V int32
	var W, o, ay, b1, b2, b3, b4, b5, b6, b7, az, b8, b9, X, Y, ca int32
	var aA, cb, cc, aB, cd, ce, cf, cg, ch, ci, cj, D, ck, cl, cm, aC int32
	var cn, i, co, p, cp, cq, E, cr, aD, cs, ct, cu, cv, cw, F, cx int32
	var cy, cz, cA, Z, aa, q, aE, cB, cC, cD, cE, cF, cG, cH, aF, cI int32
	var cJ, ab, ac, cK, aG, cL, cM, aH, cN, cO, cP, cQ, cR, cS, cT, G int32
	var cU, cV, cW, aI, cX, aJ, ad, H, cY, cZ, ae, c0, c1, I, c2, c3 int32
	var r, s, t, c4, c5, c6, c7, c8, c9, j, da, db, dc int32
	var dd int64
	k = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	d = l0
	u = l1
	f = l2
	af = k
	ag = k
	ah = k
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	g = k
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	J = af
	b = ag
	h = ah
	K = k
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	l = J
	al = K
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	v = u
q:
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(g == am) != 0 {
		goto r
	}
	Q = l
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	R = v
	at = Q
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	y = at
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
	z = R
	A = y
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	bP = m.G1
	if bP == 0 {
		I = A
		goto b
	}
	S = z
	av = A
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	B = S
	U = av
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	i = U
F:
	co = m.G1
	if co != 0 {
		goto G
	}
	p = base.B2i32(f == 0)
H:
	cp = m.G1
	if cp == 0 {
		goto I
	}
	E = p
J:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	aJ = i
L:
	ad = E
	H = aJ
c:
	cY = m.G1
	if cY == 0 {
		goto M
	}
	ae = H
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	I = ae
b:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
d:
	c3 = m.G1
	if c3 == 0 {
		goto R
	}
S:
	m.StepsLeft = c
	return
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aP
	u = aU
	f = aQ
	af = aR
	ag = aS
	ah = aT
	goto i
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = t
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = c
	return
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	g = a1
	goto k
l:
	a3 = m.G0
	ai = a3 - 80
	m.G0 = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+83)))
	J = 7
	b = ai
	h = aj
	K = a4
	goto m
n:
	if K != 0 {
		I = J
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = a8 & 7
	l = ak
	al = base.B2i32(ak == 0)
	goto o
p:
	if al != 0 {
		R = u
		at = l
		goto u
	}
	dd = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	ba = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	v = b - -64
	goto q
r:
	an = 0
	bc = m.G1
	if bc == 2 {
		goto T
	}
	L = h
	N = 16816022
	n = v
	ao = an
U:
	bl = m.G1
	if bl == 2 {
		goto V
	}
	ap = an
W:
	bs = m.G1
	if bs == 0 {
		goto X
	}
	P = ao
Y:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(ap == aq) != 0 {
		goto Z
	}
	ar = n
aa:
	bx = m.G1
	if bx == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		r = v
		s = l
		t = 0
		goto a
	}
	Q = as
	goto s
T:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	L = bh
	N = bi
	n = bj
	ao = bk
	goto U
ac:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = P
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	as = 0
	goto e
V:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ap = br
	goto W
X:
	bt = m.G0
	O = bt - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = n
	P = O
	goto Y
Z:
	m.StepsLeft = c - 1
	bv = Fn1740(m, L, N, n)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ac
	}
	ar = bv
	goto aa
ab:
	m.G0 = P + 16
	as = ar
	goto e
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Q
	I = 1
	goto b
v:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	y = base.B2i32(bL&1 == 0)
	goto w
x:
	if y != 0 {
		S = R
		av = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 151644
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16838181
	z = b + 48
	A = 11
	goto y
z:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, z)
	a = m.M
	c = m.StepsLeft
	au = 1
	bO = m.G1
	if bO == au {
		r = z
		s = A
		t = au
		goto a
	}
	goto A
C:
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T != 0 {
		goto ad
	}
	aw = 16940841
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	B = b + 32
	U = T
	goto D
ad:
	aw = T
	goto ae
E:
	ax = 0
	bS = m.G1
	if bS == 2 {
		goto af
	}
	V = h
	W = 16962974
	o = B
	ay = ax
ag:
	b1 = m.G1
	if b1 == 2 {
		goto ah
	}
	az = ax
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
	Y = ay
ak:
	ca = m.G1
	aA = 0
	if base.B2i32(ca == aA)|base.B2i32(az == aA) != 0 {
		goto al
	}
	aB = o
am:
	cd = m.G1
	if cd == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cn = m.G1
	if cn == 1 {
		r = B
		s = U
		t = 2
		goto a
	}
	i = aC
	goto F
af:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	V = bX
	W = bY
	o = bZ
	ay = b0
	goto ag
ao:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aC = 0
	goto f
ah:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	az = b7
	goto ai
aj:
	b9 = m.G0
	X = b9 - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = o
	Y = X
	goto ak
al:
	m.StepsLeft = c - 1
	cb = Fn1740(m, V, W, o)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ao
	}
	aB = cb
	goto am
an:
	m.G0 = Y + 16
	aC = aB
	goto f
G:
	p = B
	goto H
I:
	if p != 0 {
		ad = p
		H = i
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cq == 0 {
		ad = p
		H = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	E = b + 16
	goto J
K:
	aD = 0
	cs = m.G1
	if cs == 2 {
		goto ap
	}
	Z = h
	aa = 16819409
	q = E
	aE = aD
aq:
	cB = m.G1
	if cB == 2 {
		goto ar
	}
	aF = aD
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
	ac = aE
au:
	cK = m.G1
	aG = 0
	if base.B2i32(cK == aG)|base.B2i32(aF == aG) != 0 {
		goto av
	}
	aH = q
aw:
	cN = m.G1
	if cN == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		r = E
		s = i
		t = 3
		goto a
	}
	aJ = aI
	goto L
ap:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(F)))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Z = cx
	aa = cy
	q = cz
	aE = cA
	goto aq
ay:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ac
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	aI = 0
	goto g
ar:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aF = cH
	goto as
at:
	cJ = m.G0
	ab = cJ - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = q
	ac = ab
	goto au
av:
	m.StepsLeft = c - 1
	cL = Fn1740(m, Z, aa, q)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ay
	}
	aH = cL
	goto aw
ax:
	m.G0 = ac + 16
	aI = aH
	goto g
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 151651
	*(*int32)(unsafe.Add(a, uint32(b))) = 16838181
	ae = 11
	goto N
O:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, b)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		r = ad
		s = ae
		t = 4
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	goto d
R:
	m.G0 = b + 80
	goto S
}
func Fn2171(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, X, Y, Z, aa, ab, q, ac, ad, ae, af, c, k, F, G, ag int32
	var ah, ai, aj, ak, al, am, d, an, ao, r, l, ap, H, aq, ar, z int32
	var as, A, at, au, n, av, aw, I, ax, e, ay, az, aA, aB, J, aC int32
	var K, L, s, j, aD, aE, t, aF, aG, u, aH, aI, aJ, B, aK, aL int32
	var aM, aN, aO, N, O, P, aP, aQ, v, aR, aS, Q, aT, R, S, C int32
	var o, aU, aV, w, aW, aX, x, aY, aZ, a0, D, a1, a2, a3, a4, a5 int32
	var T, U, V, a6, a7, E, a8, a9, ba, W, bb, f, g, h, i, bc int32
	var bd, be, bf, bg, bh, y, bi, bj, bk int32
	var bl int64
	_, _, _, _ = aL, aN, a2, a4
	p = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	c = l0
	k = p
	F = p
	G = p
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	d = p
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	r = F
	l = G
h:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(d == H) != 0 {
		goto i
	}
	z = r
j:
	as = m.G1
	if as != 0 {
		goto k
	}
	A = base.B2i32(z == 100)
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	n = A
n:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	e = l
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	J = n
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	s = k
	j = J
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	t = s
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	u = t
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	B = u
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	O = B
D:
	P = O
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	v = P
G:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	Q = v
J:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	C = Q
	o = j
L:
	aU = m.G1
	if aU == 0 {
		goto M
	}
	w = C
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	x = w
P:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	D = x
R:
	a1 = m.G1
	if a1 == 0 {
		goto S
	}
	U = D
T:
	V = U
U:
	a6 = m.G1
	if a6 == 0 {
		goto V
	}
	E = V
W:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
b:
	ba = m.G1
	if ba == 0 {
		goto Y
	}
Z:
	W = e
aa:
	bb = m.G1
	if bb == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	af = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ac
	k = af
	F = ad
	G = ae
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = i
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	d = am
	goto f
g:
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = ao
	l = 0
	goto h
i:
	m.StepsLeft = b - 1
	aq = Fn1714(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		f = k
		g = r
		h = l
		i = 0
		goto a
	}
	z = aq
	goto j
k:
	A = z
	goto l
m:
	if A != 0 {
		W = l
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = au
	goto n
o:
	m.StepsLeft = b - 1
	aw = Fn1720(m, n)
	a = m.M
	b = m.StepsLeft
	I = 1
	ax = m.G1
	if ax == I {
		f = k
		g = n
		h = l
		i = I
		goto a
	}
	e = aw
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto r
s:
	m.StepsLeft = b - 1
	aA = Fn1720(m, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		f = k
		g = n
		h = e
		i = 2
		goto a
	}
	J = aA
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = base.B2i32(L == K)
	j = L
	goto v
w:
	if s != 0 {
		Q = s
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, _consts[56]))
	t = base.B2i32(aE == 0)
	goto x
y:
	if t != 0 {
		P = t
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[64]))
	u = aG
	goto z
A:
	m.StepsLeft = b - 1
	aI = m.T0[u].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		f = u
		g = j
		h = e
		i = 3
		goto a
	}
	B = aI
	goto B
C:
	aL = 18699368
	aM = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = aM - B
	aN = 18699404
	aO = *(*int32)(unsafe.Add(a, _consts[66]))
	N = aO - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = N
	O = N
	goto D
F:
	aQ = *(*int32)(unsafe.Add(a, _consts[69]))
	v = aQ
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = v
		g = j
		h = e
		i = 4
		goto a
	}
	goto I
K:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = base.B2i32(S == R)
	o = S
	goto L
M:
	if C != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[56]))
	w = base.B2i32(aV == 0)
	goto N
O:
	if w != 0 {
		V = w
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, _consts[64]))
	x = aX
	goto P
Q:
	m.StepsLeft = b - 1
	aZ = m.T0[x].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		f = x
		g = o
		h = e
		i = 5
		goto a
	}
	D = aZ
	goto R
S:
	a2 = 18699368
	a3 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = a3 - D
	a4 = 18699404
	a5 = *(*int32)(unsafe.Add(a, _consts[66]))
	T = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = T
	U = T
	goto T
V:
	a7 = *(*int32)(unsafe.Add(a, _consts[69]))
	E = a7
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		f = E
		g = o
		h = e
		i = 6
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto Z
ab:
	m.StepsLeft = b
	return W
}
func Fn2266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Q, R, S, T, U, o, V, W, X, Y, Z, aa, l, g, d int32
	var A, t, B, ab, ac, ad, ae, af, ag, ah, e, ai, aj, C, w, r int32
	var ak, al, h, am, D, an, E, ao, ap, aq, F, x, G, ar, y, z int32
	var as, at, H, au, I, av, f, J, aw, ax, u, ay, az, K, L, v int32
	var aA, aB, aC, aD, aE, n, aF, aG, aH, aI, N, O, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, c, aR, P, aS, aT, aU, aV, aW, aX, aY, i, j int32
	var k, aZ, a0, a1, a2, a3, a4, p, a5, a6, a7 int32
	var q int64
	s = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	l = l0
	g = l1
	d = l2
	A = s
	t = s
	B = s
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	e = s
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	w = A
	r = B
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	h = w
k:
	am = m.G1
	if g != 0 {
		goto l
	}
	D = 1
m:
	if D != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq != 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = F
	G = base.B2i32(F == 0)
q:
	ar = m.G1
	if G|ar == 0 {
		goto r
	}
	z = x
s:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	I = l
u:
	av = m.G1
	if av == 0 {
		goto b
	}
	f = I
	J = z
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	u = J
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	v = u
z:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	aE = m.G1
	if aE == 0 {
		goto b
	}
	n = v
c:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+136))
	N = base.B2i32(aH <= aI)
F:
	if N != 0 {
		goto G
	}
	O = 1
H:
	if O != 0 {
		goto I
	}
J:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 6) != 0 {
		goto K
	}
	c = f
L:
	aR = m.G1
	if c != 0 {
		goto M
	}
	P = 1
N:
	if P != 0 {
		goto O
	}
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
b:
	aY = m.G1
	if aY == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 24
	U = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = V
	g = aa
	d = W
	A = X
	t = Y
	B = Z
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = r
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	e = ah
	goto g
h:
	aj = m.G0
	C = aj - 16
	m.G0 = C
	w = base.B2i32(d == 0)
	r = C
	goto i
j:
	if w != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	h = al
	goto k
l:
	D = am
	goto m
n:
	an = m.G1
	E = 0
	if base.B2i32(an == E)|base.B2i32(e == E) != 0 {
		goto T
	}
U:
	ap = m.G1
	if ap == 0 {
		goto b
	}
	goto o
T:
	m.StepsLeft = b - 1
	Fn1864(m, h, d)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		i = l
		j = t
		k = 0
		goto a
	}
	goto U
p:
	x = t
	G = t
	goto q
r:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		f = l
		J = y
		goto v
	}
	z = y
	goto s
t:
	m.StepsLeft = b - 1
	at = Fn2333(m, l, 1193, d)
	a = m.M
	b = m.StepsLeft
	H = 1
	au = m.G1
	if au == H {
		i = l
		j = z
		k = H
		goto a
	}
	I = at
	goto u
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	u = base.B2i32(ax&1 == 0)
	goto x
y:
	if u != 0 {
		n = u
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+44))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	L = base.B2i32(K == 167)
	if K == 167 {
		n = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	v = L
	goto z
A:
	m.StepsLeft = b - 1
	Fn1725(m, f, 16974757, r)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		i = f
		j = v
		k = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn1864(m, h, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		i = f
		j = v
		k = 3
		goto a
	}
	goto D
E:
	N = n
	goto F
G:
	O = aF
	goto H
I:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	aN = m.G1
	if aN == 0 {
		goto b
	}
	goto J
V:
	m.StepsLeft = b - 1
	Fn1725(m, f, 16871955, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = f
		j = n
		k = 4
		goto a
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn1864(m, h, d)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = f
		j = n
		k = 5
		goto a
	}
	goto Y
K:
	m.StepsLeft = b - 1
	aP = Fn1684(m, h, 52)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		i = f
		j = n
		k = 6
		goto a
	}
	c = aP
	goto L
M:
	P = aR
	goto N
O:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	aU = m.G1
	if aU == 0 {
		goto b
	}
	goto P
Z:
	m.StepsLeft = b - 1
	Fn1864(m, h, d)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		i = c
		j = n
		k = 7
		goto a
	}
	goto aa
Q:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aW = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(aW)
	aX = 146
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 131072
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	goto b
R:
	m.G0 = r + 16
	goto S
}
func Fn2427(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, e, f, J, K int32
	var L, ai, aj, ak, al, am, an, ao, h, ap, aq, N, v, w, d, ar int32
	var as, o, x, at, O, au, av, D, i, c, aw, ax, ay, az, aA, aB int32
	var P, Q, y, aC, R, aD, aE, E, aF, aG, z, aH, aI, A, aJ, aK int32
	var aL, F, aM, aN, aO, aP, aQ, S, T, U, aR, aS, B, aT, aU, j int32
	var k, aV, V, G, aW, aX, aY, C, aZ, p, W, H, X, q, r, s int32
	var a0, a1, a2, a3, a4, a5, l, a6, a7, a8 int32
	var a9, n, I, t int64
	_, _ = aN, aP
	u = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	e = l0
	f = l1
	J = u
	K = u
	L = u
	n = 0
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	h = u
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	v = J
	w = K
	d = L
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	o = v
	x = w
l:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(h == O) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	i = o
	c = x
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	y = i
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	aE = m.G1
	if aE == 0 {
		j = y
		k = c
		goto a
	}
	E = y
c:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	z = E
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	A = z
x:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	F = A
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	T = F
B:
	U = T
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	B = U
E:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	j = B
	k = c
a:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	G = k
	I = n
I:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	C = G
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 28
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = ad
	f = ah
	J = ae
	K = af
	L = ag
	n = a9
	goto f
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = s
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = t
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 28
	m.StepsLeft = b
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+146)))
	v = base.B2i32(N == 0)
	w = N
	d = aq
	goto j
k:
	if v != 0 {
		j = v
		k = w
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+116))
	o = as
	x = w * 5
	goto l
m:
	m.StepsLeft = b - 1
	Fn1666(m, o, x)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		q = o
		r = x
		t = n
		s = 0
		goto b
	}
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if D == 0 {
		j = o
		k = D
		goto a
	}
	i = base.B2i32(d == 0)
	c = D
	goto p
q:
	if i != 0 {
		E = i
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ax) <= uint32(c) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ay) <= uint32(c) {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(aA)) {
		aB = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aB
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		j = i
		k = c
		goto a
	}
N:
	P = *(*int32)(unsafe.Add(a, uint32(d)+552))
	Q = base.B2i32(P == 0)
	if P == 0 {
		E = Q
		goto c
	}
	y = Q
	goto r
O:
	az = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	j = i
	k = c
	goto a
s:
	m.StepsLeft = b - 1
	Fn1663(m, d, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	aD = m.G1
	if aD == R {
		q = y
		r = c
		t = n
		s = R
		goto b
	}
	goto t
u:
	aG = *(*int32)(unsafe.Add(a, _consts[56]))
	z = base.B2i32(aG == 0)
	goto v
w:
	if z != 0 {
		U = z
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, _consts[64]))
	A = aI
	goto x
y:
	m.StepsLeft = b - 1
	aK = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		q = A
		r = c
		t = n
		s = 2
		goto b
	}
	F = aK
	goto z
A:
	aN = 18699368
	aO = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = aO - F
	aP = 18699404
	aQ = *(*int32)(unsafe.Add(a, _consts[66]))
	S = aQ - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = S
	T = S
	goto B
D:
	aS = *(*int32)(unsafe.Add(a, _consts[69]))
	B = aS
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		q = B
		r = c
		t = n
		s = 3
		goto b
	}
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(e)+144)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(e)+146)) = uint16(f)
	V = f * 200
	G = V
	I = base.I64_extend_i32_u(V)
	goto I
J:
	m.StepsLeft = b - 1
	aX = Fn1684(m, d, I)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		q = j
		r = G
		t = I
		s = 4
		goto b
	}
	C = aX
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = C
	if f <= 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	p = C + 24
	W = f*5 + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p-4))) = d
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(p-8))) = uint16(H)
	X = W - H
	if uint32(H) < uint32(X) {
		p = p + 40
		W = X
		goto P
	}
d:
	goto M
}
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, a8, a9, ba, bb, bc, n, bd, be, bf, bg, v, ah, o, J, bh int32
	var bi, bj, bk, bl, bm, bn, K, bo, bp, w, bq, ai, p, br, bs, bt int32
	var bu, bv, q, bw, bx, by, bz, bA, c, aj, ak, L, x, bB, bC, bD int32
	var bE, bF, bG, bH, N, bI, al, e, y, bJ, bK, i, z, bL, O, bM int32
	var am, an, ao, A, B, bN, ap, aq, bO, bP, P, bQ, ar, bR, bS, bT int32
	var bU, as, bV, at, au, C, D, Q, R, bW, bX, bY, E, av, aw, S int32
	var bZ, ax, b0, b1, b2, T, b3, b4, ay, az, b5, aA, aB, aC, aD, aE int32
	var b6, b7, b8, b9, ca, cb, r, cc, cd, ce, j, cf, d, cg, f, U int32
	var ch, ci, aF, s, cj, ck, cl, cm, k, F, aG, V, G, aH, aI, W int32
	var g, aJ, aK, aL, aM, aN, aO, X, Y, cn, co, aP, cp, cq, aQ, cr int32
	var t, aR, aS, cs, aT, ct, cu, cv, cw, cx, aU, cy, l, cz, cA, cB int32
	var cC, cD, cE, cF, aV, cG, cH, cI, aW, aX, Z, cJ, aY, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, aZ, cT, cU, cV, a0, cW, cX, cY, cZ, a1 int32
	var a2, a3, a4, c0, c1, c2, c3, c4, c5, u, c6, c7, c8 int32
	var aa, c9, ab, da, db, h, a5, dc, dd, H, de, df, dg, dh, ac, a6 int64
	var ad, di, I, dj, ae, a7 int64
	var af float64
	_ = cm
	ag = 0
	aa = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	v = l0
	ah = l1
	o = l2
	J = ag
	ab = aa
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	K = ag
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	w = ah
n:
	bq = m.G1
	ai = 0
	if base.B2i32(bq == ai)|base.B2i32(K == ai) != 0 {
		goto o
	}
	d = J
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	X = w
	Y = o
	ad = ab
r:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto s
	}
	if X != 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if uint64(ad) <= uint64(base.I64_extend_i32_s(Y)*(base.I64_extend_i32_u(aP)&255+1)) {
		goto c
	}
	cp = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	di = *(*int64)(unsafe.Add(a, uint32(cq)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+17)))
	t = aQ
	I = base.I64_extend_i32_u(base.B2i32(di != 0))
	aR = base.B2i32(cr&144 == 0)
t:
	if aR != 0 {
		goto u
	}
	aS = 1
v:
	if aS != 0 {
		goto w
	}
x:
	cY = m.G1
	if cY == 0 {
		goto y
	}
c:
	m.StepsLeft = b
	return
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(n)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	v = bd
	ah = be
	o = bf
	J = bg
	ab = c9
	goto j
d:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = a4
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = a3
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	m.StepsLeft = b
	return
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	K = bn
	goto l
m:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	w = bp
	goto n
o:
	p = 0
	br = m.G1
	if br == 2 {
		goto z
	}
	c = w
	aj = p
	ak = p
	L = p
	x = p
A:
	bB = m.G1
	if bB == 2 {
		goto B
	}
	N = p
C:
	bI = m.G1
	if bI == 0 {
		goto D
	}
	e = aj
	y = ak
E:
	bJ = m.G1
	if bJ == 0 {
		goto F
	}
	i = y
	z = L
G:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	A = z
	B = x
I:
	bN = m.G1
	ap = 0
	if base.B2i32(bN == ap)|base.B2i32(N == ap) != 0 {
		goto J
	}
	P = e
K:
	bQ = m.G1
	if bQ == 0 {
		goto L
	}
	at = P
	au = i
M:
	C = at
	D = au
	Q = A
	R = B
e:
	bW = m.G1
	if bW == 0 {
		goto N
	}
	E = C
	av = D
	aw = Q
	S = R
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
Q:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(N == 1) != 0 {
		goto R
	}
	ay = S
S:
	az = ay
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cf = m.G1
	if cf == 1 {
		a1 = w
		a2 = o
		a3 = J
		a7 = ab
		a4 = 0
		goto d
	}
	d = j
	goto p
z:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bw
	aj = bA
	ak = bx
	L = by
	x = bz
	goto A
f:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aE
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aD
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	j = 0
	goto a
B:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	N = bH
	goto C
D:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	e = al
	y = base.B2i32(al&18 == 0)
	goto E
F:
	if y != 0 {
		E = e
		av = y
		aw = L
		S = x
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = bK
	z = base.B2i32(e&1024 == 0)
	goto G
H:
	if z != 0 {
		C = e
		D = i
		Q = z
		R = x
		goto e
	}
	O = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	am = bM + i
	if am <= O {
		goto V
	}
	ao = am
W:
	A = ao
	B = O
	goto I
V:
	an = 1
	if e&16 == 0 {
		C = e
		D = i
		Q = an
		R = O
		goto e
	}
	ao = an
	goto W
J:
	aq = 1
	m.StepsLeft = b - 1
	bO = Fn1726(m, c, A, aq)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aq {
		aA = e
		aB = i
		aC = A
		aD = B
		aE = 0
		goto f
	}
	P = bO
	goto K
L:
	if P != 0 {
		az = B
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		goto X
	}
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = bT + bU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	at = bV & -1537
	au = as
	goto M
X:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, bR+bS, int32(0), ar)
	goto Y
N:
	bX = C | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bX)
	if D != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = bY
		goto a
	}
	j = 0
	goto a
P:
	ax = 514
	if E&ax != ax {
		goto Z
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if b0 == 1 {
		b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = b1
		goto a
	}
Z:
	if E&1 == 0 {
		goto Q
	}
	j = 0
	goto a
R:
	T = 1
	m.StepsLeft = b - 1
	b3 = Fn1677(m, c, T)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == T {
		aA = E
		aB = av
		aC = aw
		aD = S
		aE = T
		goto f
	}
	ay = b3
	goto S
U:
	j = az
	goto a
q:
	f = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if U&36 != 0 {
		goto aa
	}
	if U&8 != 0 {
		goto ab
	}
	if U&18 == 0 {
		h = aa
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ch == 0 {
		h = aa
		goto b
	}
	ci = m.G0
	aF = 16
	s = ci - aF
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = b - 1
	cm = Fn1838(m, cj, s+8, ck, cl)
	a = m.M
	b = m.StepsLeft
	db = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + aF
	h = db
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if a5 == 0 {
		goto ac
	}
	k = base.I32_wrap_i64(h)
	F = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if F <= k {
		ac = a5
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	V = (F - k) & 3
	if V != 0 {
		goto ad
	}
	W = k
ae:
	if uint32(k-F) <= 4294967292 {
		goto af
	}
ag:
	dh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ac = dh
g:
	a6 = ac + 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a6
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = base.B2i32(aO == 0)
	Y = aO
	ad = a6
	goto r
aa:
	da = *(*int64)(unsafe.Add(a, uint32(f)))
	h = da
	goto b
ab:
	af = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(af, float64(-9.223372036854775e+18)) != 0 {
		goto ah
	}
	if base.F64_gt(af, float64(9.223372036854775e+18)) != 0 {
		goto ai
	}
	h = base.I64_trunc_sat_f64_s(af)
	goto b
ah:
	h = int64(-9223372036854775807 - 1)
	goto b
ai:
	h = 9223372036854775807
	goto b
ac:
	ac = 0
	goto g
ad:
	G = aG + k<<3
	aH = V
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = dc + 1
	aI = aH - 1
	if aI != 0 {
		G = G + 8
		aH = aI
		goto aj
	}
	W = k + V
	goto ae
af:
	g = aG + W<<3
	aJ = F - W
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int64)(unsafe.Add(a, uint32(g)))
	H = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = dd + H
	aK = g + 8
	de = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = de + H
	aL = g + 16
	df = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = df + H
	aM = g + 24
	dg = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = dg + H
	aN = aJ - 4
	if aN != 0 {
		g = g + 32
		aJ = aN
		goto ak
	}
	goto ag
s:
	t = Y
	I = ad
	aR = v
	goto t
u:
	aS = cn
	goto v
w:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(K == 1) != 0 {
		goto al
	}
am:
	cX = m.G1
	if cX == 0 {
		goto an
	}
	goto x
al:
	aT = 0
	ct = m.G1
	if ct == 2 {
		goto ao
	}
	l = t
	ae = I
ap:
	cz = m.G1
	if cz == 2 {
		goto aq
	}
	aV = aT
ar:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto as
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	aW = base.B2i32(cI&144 == 0)
at:
	if aW != 0 {
		goto au
	}
	aX = 1
av:
	Z = 0
	cJ = m.G1
	if base.B2i32(cJ == Z)|base.B2i32(aV == Z) != 0 {
		goto aw
	}
	aY = Z
ax:
	if aY != 0 {
		goto ay
	}
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
h:
	a0 = 1
	cW = m.G1
	if cW == a0 {
		a1 = X
		a2 = t
		a3 = d
		a7 = I
		a4 = a0
		goto d
	}
	goto am
ao:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aU)))
	dj = *(*int64)(unsafe.Add(a, uint32(aU)+4))
	l = cy
	ae = dj
	goto ap
aB:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = ae
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	goto h
aq:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aV = cF
	goto ar
as:
	aW = aT
	goto at
au:
	aX = cG
	goto av
aw:
	aY = aX
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1730(m, l)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aB
	}
	goto az
aA:
	cM = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(cM)
	*(*int64)(unsafe.Add(a, uint32(l))) = ae
	goto h
an:
	m.StepsLeft = b
	return
y:
	cZ = 4
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(cZ)
	*(*int64)(unsafe.Add(a, uint32(t))) = I
	goto c
}
func Fn2628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, w, e, g, ac, aR int32
	var aS, aT, aU, aV, aW, aX, l, aY, aZ, n, a0, ad, a1, ae, a2, a3 int32
	var x, a4, af, ag, a5, ah, G, a6, a7, ai, a8, f, a9, aj, H, c int32
	var h, I, J, ba, bb, ak, o, bc, bd, be, bf, i, p, K, bg, bh int32
	var q, al, am, bi, bj, bk, L, N, bl, bm, bn, bo, r, an, O, ao int32
	var ap, P, bp, Q, R, bq, br, bs, S, T, U, bt, aq, bu, bv, bw int32
	var bx, by, ar, bz, bA, j, V, bB, bC, bD, bE, bF, bG, bH, W, bI int32
	var bJ, as, bK, s, at, au, bL, av, bM, bN, bO, bP, bQ, X, bR, aw int32
	var bS, d, Y, bT, bU, bV, bW, ax, bX, ay, Z, bY, az, bZ, b0, aA int32
	var aB, t, b1, aC, aD, aE, aF, b2, b3, b4, b5, b6, b7, aG, b8, b9 int32
	var ca, cb, y, z, A, B, cc, cd, ce, cf, cg, ch, u, ci, cj, ck int32
	var cl, C, v, cm, cn, D, E, aa, F int64
	var aH float64
	_ = bf
	ab = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	w = l0
	e = l1
	g = l2
	ac = ab
	C = 0
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	l = ab
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	n = ac
n:
	a0 = m.G1
	if n != 0 {
		goto o
	}
	ad = 1
p:
	if ad != 0 {
		goto q
	}
	ag = n
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	G = ag
	v = C
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	f = G
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	Q = e
	R = g
	E = v
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	S = Q
	T = R
	U = f
	aa = E
e:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cl = *(*int64)(unsafe.Add(a, uint32(k)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = aN
	e = aQ
	g = aO
	ac = aP
	C = cl
	goto j
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = B
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = F
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	m.StepsLeft = b
	return
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	l = aX
	goto l
m:
	aZ = *(*int32)(unsafe.Add(a, _consts[55]))
	n = aZ
	goto n
o:
	ad = a0
	goto p
q:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(l == ae) != 0 {
		goto D
	}
	x = n
E:
	a4 = m.G1
	if x != 0 {
		goto F
	}
	af = 1
G:
	if af == 0 {
		S = e
		T = g
		U = x
		aa = C
		goto e
	}
	ag = x
	goto r
D:
	m.StepsLeft = b - 1
	a2 = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		y = e
		z = g
		A = n
		F = C
		B = 0
		goto b
	}
	x = a2
	goto E
F:
	af = a4
	goto G
s:
	ah = e<<2 | 1
	G = ah
	v = base.I64_extend_i32_s(ah)
	goto t
u:
	m.StepsLeft = b - 1
	a7 = Fn1669(m, v)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a8 = m.G1
	if a8 == ai {
		y = e
		z = g
		A = G
		F = v
		B = ai
		goto b
	}
	f = a7
	goto v
w:
	if f == 0 {
		S = e
		T = g
		U = f
		aa = v
		goto e
	}
	if 0 < e {
		goto H
	}
	ao = e
	ap = g
	P = f
I:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bp)
	Q = ao
	R = ap
	E = base.I64_extend_i32_s(P - f)
	goto x
H:
	aj = e
	H = g
	c = f
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if I&36 != 0 {
		goto K
	}
	if I&8 != 0 {
		goto L
	}
	J = 0
	if I&18 == J {
		K = J
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba == 0 {
		K = J
		goto f
	}
	bb = m.G0
	ak = 16
	o = bb - ak
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	bf = Fn1838(m, bc, o+8, bd, be)
	a = m.M
	b = m.StepsLeft
	cn = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + ak
	D = cn
g:
	if 1114111 < uint64(D) {
		goto M
	}
	i = base.I32_wrap_i64(D)
	p = i & 2097151
	if 127 < uint32(p) {
		goto N
	}
	K = p
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(K)
	r = c + 1
c:
	an = H + 4
	O = aj - 1
	if O != 0 {
		aj = O
		H = an
		c = r
		goto J
	}
	ao = O
	ap = an
	P = r
	goto I
O:
	L = 63
	N = 128
	bl = i&L | N
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bl)
	bm = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	bn = int32(uint32(i)>>6)&L | N
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bn)
	bo = int32(uint32(i)>>12)&L | N
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bo)
	r = c + 4
	goto c
d:
	al = 63
	am = 128
	bi = q&al | am
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bi)
	bj = int32(uint32(q)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bj)
	bk = int32(uint32(q)>>6)&al | am
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bk)
	r = c + 3
	goto c
N:
	if uint32(p) <= 2047 {
		goto P
	}
	if 65535 < uint32(p) {
		goto O
	}
	q = p
	goto d
K:
	cm = *(*int64)(unsafe.Add(a, uint32(h)))
	D = cm
	goto g
L:
	aH = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_gt(base.F64_abs(aH), float64(9.223372036854775e+18)) == 0 {
		D = base.I64_trunc_sat_f64_s(aH)
		goto g
	}
	q = 65533
	goto d
M:
	q = 65533
	goto d
P:
	bg = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bg)
	bh = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bh)
	r = c + 2
	goto c
y:
	m.StepsLeft = b - 1
	Fn1806(m, w, f, E, 1147, 16)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = Q
		z = R
		A = f
		F = E
		B = 2
		goto b
	}
	goto z
A:
	m.StepsLeft = b
	return
B:
	aq = 0
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	j = w
	V = aq
R:
	bB = m.G1
	if bB == 2 {
		goto S
	}
	W = aq
T:
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	s = as
	at = base.B2i32(bK&144 == 0)
V:
	if at != 0 {
		goto W
	}
	au = 1
X:
	if au != 0 {
		goto Y
	}
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
ab:
	X = s
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	d = j
	Y = X
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	Z = Y
ag:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(W == 1) != 0 {
		goto ah
	}
ai:
	b0 = m.G1
	if b0 == 0 {
		goto aj
	}
a:
	cb = m.G1
	if cb == 1 {
		y = S
		z = T
		A = U
		F = aa
		B = 3
		goto b
	}
	goto C
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	j = bz
	V = bA
	goto R
h:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aF
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	goto a
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	W = bH
	goto T
U:
	s = V
	at = V
	goto V
W:
	au = bI
	goto X
Y:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(W == av) != 0 {
		goto ak
	}
al:
	bN = m.G1
	if bN == 0 {
		goto am
	}
	goto Z
ak:
	m.StepsLeft = b - 1
	Fn1730(m, s)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aD = j
		aE = s
		aF = 0
		goto h
	}
	goto al
am:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bO
	goto ac
aa:
	bQ = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(bQ)
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 7
	aw = *(*int32)(unsafe.Add(a, uint32(X)+20))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+83)))
	d = aw
	Y = bS
	goto ae
af:
	if Y != 0 {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bU != 0 {
		goto a
	}
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bW {
		goto an
	}
ao:
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ax)
	bX = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bX + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if ay == ax {
		goto a
	}
	Z = ay
	goto ag
an:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto ao
ah:
	m.StepsLeft = b - 1
	Fn1725(m, Z, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	bZ = m.G1
	if bZ == az {
		aD = d
		aE = Z
		aF = az
		goto h
	}
	goto ai
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 7
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+164))
	if aB == 0 {
		goto a
	}
	t = aB
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 7
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = b1 + 1
	aC = *(*int32)(unsafe.Add(a, uint32(t)+164))
	if aC != 0 {
		t = aC
		goto ap
	}
	goto a
	goto a
}
func Fn3115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, a2, a3, k int32
	var h, q, S, n, ak, al, i, a4, a5, a6, a7, a8, a9, ba, o, bb int32
	var bc, l, G, c, d, bd, be, bf, am, e, r, bg, s, bh, an, bi int32
	var bj, T, bk, ao, ap, t, H, f, bl, aq, ar, u, I, bm, as, bn int32
	var bo, J, U, bp, v, bq, K, br, bs, bt, bu, bv, w, bw, bx, by int32
	var bz, bA, V, W, L, at, au, bB, bC, bD, bE, bF, bG, bH, av, bI int32
	var bJ, X, aw, bK, bL, bM, Y, Z, bN, ax, bO, bP, ay, bQ, bR, bS int32
	var bT, bU, bV, bW, x, bX, bY, bZ, az, b0, p, b1, aa, b2, b3, N int32
	var O, P, Q, b4, b5, b6, ab, ac, ad, ae, af, b7, aA, aB, aC, aD int32
	var aE, aF, b8, aG, aH, aI, ag, aJ, aK, b9, aL, ca, cb, cc, cd, ce int32
	var aM, cf, cg, ah, aN, ch, ci, cj, ck, cl, cm, cn, aO, co, cp, R int32
	var cq, ai, aj, cr, aP, cs, ct, cu, cv, cw, cx, cy, cz, aQ, cA, cB int32
	var cC, cD, cE, y, z, A, B, C, D, E, cF, cG, cH, cI, cJ, cK int32
	var j, cL, cM, cN int32
	F = 0
	aR = m.G1
	if aR == 2 {
		goto d
	}
	k = l0
	h = l1
	q = l2
	S = l3
	n = l4
	ak = F
	al = F
	i = F
e:
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	o = F
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	G = S
	c = ak
	d = al
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	e = k
	r = G
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	s = q
m:
	bh = m.G1
	an = 0
	if base.B2i32(bh == an)|base.B2i32(o == an) != 0 {
		goto n
	}
o:
	bj = m.G1
	if bj == 0 {
		ab = s
		ac = r
		ad = n
		ae = d
		af = i
		goto b
	}
	T = s
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	t = T
	H = r
	f = n
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	u = t
	I = H
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	bo = m.G1
	if bo == 0 {
		ab = u
		ac = I
		ad = f
		ae = d
		af = i
		goto b
	}
	J = u
	U = I
w:
	bp = m.G1
	if bp != 0 {
		goto x
	}
	v = J + 4
y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	p = d
A:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	O = J
	P = U
	Q = f
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
E:
	b6 = m.G1
	if b6 == 0 {
		goto F
	}
G:
	ab = O
	ac = P
	ad = Q
	ae = p
	af = v
b:
	b7 = m.G1
	if b7 == 0 {
		goto H
	}
I:
	aA = e
	aB = ab
	aC = ac
	aD = ad
	aE = ae
	aF = af
J:
	b8 = m.G1
	if b8 == 0 {
		goto K
	}
	aG = aA
	aH = aB
	aI = aC
	ag = aD
	aJ = aE
	aK = aF
L:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	cE = m.G1
	if cE == 0 {
		goto O
	}
	m.StepsLeft = b
	return
d:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = aW
	h = a3
	q = aX
	S = aY
	n = aZ
	ak = a0
	al = a1
	i = a2
	goto e
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = E
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 32
	m.StepsLeft = b
	return
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	o = ba
	goto g
h:
	bc = m.G0
	l = bc - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	G = base.B2i32(h < 2)
	c = l
	d = l
	goto i
j:
	if G != 0 {
		aA = k
		aB = q
		aC = G
		aD = n
		aE = d
		aF = i
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if be&32 != 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+20)))
	am = bf
Q:
	e = am
	r = base.B2i32(4 < uint32(h))
	goto k
P:
	am = k + 12
	goto Q
l:
	if r != 0 {
		T = q
		goto p
	}
	s = c + 16
	goto m
n:
	m.StepsLeft = b - 1
	Fn3116(m, s, e, h)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		y = e
		z = s
		A = r
		B = n
		C = d
		D = i
		E = 0
		goto a
	}
	goto o
q:
	ao = h * T
	ap = ao << 2
	t = ap
	H = base.B2i32(1024 < uint32(ap))
	f = ao
	goto r
s:
	if H != 0 {
		J = t
		U = H
		goto w
	}
	aq = base.B2i32(1073741824 <= uint32(f))
	if 1073741824 <= uint32(f) {
		aG = e
		aH = t
		aI = aq
		ag = f
		aJ = d
		aK = i
		goto L
	}
	ar = d - (t+15)&-16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	u = c + 16
	I = aq
	goto t
u:
	m.StepsLeft = b - 1
	Fn3116(m, u, e, h)
	a = m.M
	b = m.StepsLeft
	as = 1
	bn = m.G1
	if bn == as {
		y = e
		z = u
		A = I
		B = f
		C = d
		D = i
		E = as
		goto a
	}
	goto v
x:
	v = i
	goto y
z:
	K = 0
	br = m.G1
	if br == 2 {
		goto R
	}
	V = K
	W = v
	L = 17964404
	at = K
	au = K
S:
	bB = m.G1
	if bB == 2 {
		goto T
	}
	av = K
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	Y = at
	Z = au
W:
	bN = m.G1
	ax = 0
	if base.B2i32(bN == ax)|base.B2i32(av == ax) != 0 {
		goto X
	}
	ay = L
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b0 = m.G1
	if b0 == 1 {
		y = e
		z = J
		A = U
		B = f
		C = d
		D = v
		E = 2
		goto a
	}
	p = az
	goto A
R:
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
	V = bw
	W = bx
	L = by
	at = bA
	au = bz
	goto S
aa:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	az = 0
	goto c
T:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	av = bH
	goto U
V:
	bJ = m.G0
	X = bJ - 16
	m.G0 = X
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aw
	bK = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+328)))
	Y = bM
	Z = X
	goto W
X:
	m.StepsLeft = b - 1
	bO = Fn4474(m, Y, V, W, L)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto aa
	}
	ay = bO
	goto Y
Z:
	m.G0 = Z + 16
	az = ay
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	aa = p + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if b2&1 == 0 {
		goto ab
	}
	N = aa
ac:
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N + 4
	O = N
	P = aa
	Q = c + 16
	goto C
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	N = b3
	goto ac
D:
	m.StepsLeft = b - 1
	Fn3116(m, Q, e, h)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		y = e
		z = O
		A = P
		B = Q
		C = p
		D = v
		E = 3
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	goto I
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return
M:
	aL = 0
	ca = m.G1
	if ca == 2 {
		goto ad
	}
	ah = 4
	aN = aL
ae:
	ch = m.G1
	if ch == 2 {
		goto af
	}
	aO = aL
ag:
	co = m.G1
	if co == 0 {
		goto ah
	}
	ai = ah
	aj = aN
ai:
	cr = m.G1
	aP = 0
	if base.B2i32(cr == aP)|base.B2i32(aO == aP) != 0 {
		goto aj
	}
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
am:
	cD = m.G1
	if cD == 1 {
		y = aG
		z = aH
		A = aI
		B = ag
		C = aJ
		D = aK
		E = 4
		goto a
	}
	goto N
ad:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	cg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ah = cf
	aN = cg
	goto ae
an:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ai
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aj
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	goto am
af:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aO = cn
	goto ag
ah:
	cp = m.G0
	R = cp - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R))) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ag
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = cq
	aj = R
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16959708, aj)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3301(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ao, ap, aq, ar, as, w, at, au, av, c, K, L, aw, ax, ay int32
	var az, aA, aB, aC, N, aD, x, O, aE, aF, P, y, z, A, Q, R int32
	var f, aG, h, B, aH, aI, S, C, aJ, T, aK, aL, aM, U, i, aN int32
	var aO, aP, r, j, V, aQ, k, s, W, aR, t, g, D, X, E, aS int32
	var Y, u, l, F, Z, aa, G, ab, aT, ac, H, d, ad, ae, af, ag int32
	var n, aU, aV, aW, aX, aY, aZ, I, a0, a1, a2 int32
	var ah, ai, aj, o, ak, J, v, al, am, p, q, an float64
	_ = aR
	e = 0
	ah = float64(0)
	ao = m.G1
	if ao == 2 {
		goto f
	}
	c = l0
	K = e
	L = e
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	N = e
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	z = e
	A = K
	Q = e
	R = e
	f = L
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	C = A
m:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(N == T) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	U = f
q:
	i = U
c:
	aN = m.G1
	if aN == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = at
	K = av
	L = au
	goto g
s:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	m.StepsLeft = b
	return float64(0)
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	N = aC
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	O = x & 16384
	if O != 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	P = aE
	y = aF
u:
	z = y
	A = base.B2i32(y == 0)
	Q = P
	R = O
	f = x
	goto k
t:
	P = c + 12
	y = int32(uint32(x)>>15) & 511
	goto u
l:
	if A != 0 {
		i = f
		goto c
	}
	h = z
	B = Q + z<<2 - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 1 {
		goto w
	}
x:
	if R == 0 {
		goto y
	}
	S = int32(uint32(f)>>15) & 511
z:
	if uint32(S) <= uint32(h) {
		i = f
		goto c
	}
	C = h
	goto m
w:
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if aH == 0 {
		h = h - 1
		B = B - 4
		goto v
	}
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	S = aI
	goto z
n:
	m.StepsLeft = b - 1
	Fn3260(m, c, C)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto s
	}
	goto o
p:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aM
	goto q
r:
	if i&16384 != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = aO
	j = aP
B:
	if j == 0 {
		q = float64(0)
		goto b
	}
	V = r + j<<2 - 4
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	k = j<<5 - base.I32_clz(aQ)
	if 1077 < k {
		q = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	s = 54
	W = k - s
	aR = base.B2i32(s < k)
	if s < k {
		goto C
	}
	t = 0
D:
	if s < k {
		goto E
	}
	g = 0
F:
	D = j - 1
	if g < D {
		goto G
	}
	u = D
	o = ah
H:
	l = *(*int32)(unsafe.Add(a, uint32(r+u<<2)))
	if t == 0 {
		H = l
		J = o
		goto d
	}
	F = int32(-1) << (uint(t) % 32)
	Z = int32(1) << (uint(t) % 32)
	if l&Z == 0 {
		goto e
	}
	if l&int32(int64(F)^int64(int32(-1))) == 0 {
		goto I
	}
J:
	ac = int32(int64(Z) + int64(l&F))
	if ac != 0 {
		goto K
	}
	ak = base.F64_add(o, float64(1))
L:
	H = ac
	J = ak
d:
	v = base.F64_add(base.F64_mul(J, float64(4.294967296e+09)), base.F64_convert_i32_u(H))
	if g == 0 {
		q = v
		goto b
	}
	d = g << 5
	if 1024 <= d {
		goto M
	}
	if -1023 < d {
		p = v
		n = d
		goto a
	}
	am = base.F64_mul(v, float64(2.004168360008973e-292))
	if 4294965304 < uint32(d) {
		goto N
	}
	af = -2960
	if uint32(d) <= uint32(af) {
		goto O
	}
	ag = d
P:
	p = base.F64_mul(am, float64(2.004168360008973e-292))
	n = ag + 1938
a:
	q = base.F64_mul(p, base.F64_reinterpret_i64(base.I64_extend_i32_u(n+1023)<<52))
b:
	if i&8192 != 0 {
		goto Q
	}
	an = base.F64_neg(q)
R:
	m.StepsLeft = b
	return an
A:
	r = c + 12
	j = int32(uint32(i)>>15) & 511
	goto B
C:
	t = W
	goto D
E:
	g = int32(uint32(W) >> 5)
	goto F
G:
	X = D
	E = V
	ai = ah
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = base.F64_add(base.F64_mul(ai, float64(4.294967296e+09)), base.F64_convert_i32_u(aS))
	Y = X - 1
	if uint32(g) < uint32(Y) {
		X = Y
		E = E - 4
		ai = aj
		goto S
	}
	u = g
	o = aj
	goto H
e:
	H = l & F
	J = o
	goto d
I:
	aa = u + 1
	G = r + u<<2 - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aa - 1
	if ab <= 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if aT == 0 {
		aa = ab
		G = G - 4
		goto T
	}
	goto J
K:
	ak = o
	goto L
M:
	al = base.F64_mul(v, float64(8.98846567431158e+307))
	if uint32(d) < 2047 {
		goto U
	}
	ad = 3069
	if uint32(ad) <= uint32(d) {
		goto V
	}
	ae = d
W:
	p = base.F64_mul(al, float64(8.98846567431158e+307))
	n = ae - 2046
	goto a
U:
	p = al
	n = d - 1023
	goto a
V:
	ae = ad
	goto W
N:
	p = am
	n = d + 969
	goto a
O:
	ag = af
	goto P
Q:
	an = q
	goto R
}
func Fn3313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bC, bD, bE, bF, bG, i, bH, bI, bJ, bK, bL, bM, bN, j, k int32
	var aq, L, ar, as, at, bO, bP, bQ, bR, bS, bT, bU, au, bV, av, bW int32
	var x, aw, bX, y, ax, bY, c, g, N, d, bZ, ay, az, b0, b1, l int32
	var b2, b3, b4, n, b5, b6, u, b7, b8, e, O, f, z, A, B, aA int32
	var P, Q, R, aB, S, aC, aD, aE, T, U, aF, aG, aH, aI, aJ, V int32
	var aK, W, aL, X, C, D, Y, aM, aN, aO, aP, aQ, Z, aa, ab, aR int32
	var aS, r, aT, aU, h, E, ac, aV, ad, ae, aW, b9, aX, aY, af, aZ int32
	var ag, a0, ah, F, G, ca, ai, cb, a1, cc, a2, cd, a3, a4, H, a5 int32
	var s, a6, v, w, aj, a7, a8, a9, ba, bb, I, bc, ce, ak, al, o int32
	var bd, cf, J, be, bf, cg, bg, ch, bh, ci, bi, cj, ck, cl, cm, cn int32
	var co, cp, p, cq, cr, cs int32
	var am, bj, ct, cu, bk, cv, cw, bl, bm, an, bn, cx, cy, bo, t, bp int64
	var cz, bq, br, ao, bs, cA, bt, K, cB, bu, cC, bv, cD, bw, bx, by int64
	var bz, cE, bA, bB, ap int64
	q = 0
	bC = m.G1
	if bC == 2 {
		goto f
	}
	j = l0
	k = l1
	aq = q
	L = q
	ar = q
	as = q
	at = q
g:
	bO = m.G1
	if bO == 2 {
		goto h
	}
	au = q
i:
	bV = m.G1
	if bV == 0 {
		goto j
	}
	c = aq
	g = ar
	N = as
	d = at
k:
	bZ = m.G1
	ay = 0
	if base.B2i32(bZ == ay)|base.B2i32(au == ay) != 0 {
		goto l
	}
	l = L
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 28
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = bH
	k = bI
	aq = bJ
	L = bN
	ar = bK
	as = bL
	at = bM
	goto g
o:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 28
	m.StepsLeft = b
	return 0
h:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	au = bU
	goto i
j:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if av&16384 == 0 {
		goto p
	}
	x = int32(uint32(av)>>15) & 511
q:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw&16384 == 0 {
		goto r
	}
	y = int32(uint32(aw)>>15) & 511
s:
	if y < x {
		goto t
	}
	ax = y
u:
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	c = x
	g = y
	N = bY
	d = ax
	goto k
p:
	bW = *(*int32)(unsafe.Add(a, uint32(j+12)))
	x = bW
	goto q
r:
	bX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = bX
	goto s
t:
	ax = x
	goto u
l:
	az = 1
	m.StepsLeft = b - 1
	b0 = Fn3252(m, N, d, az)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == az {
		goto o
	}
	l = b0
	goto m
n:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b3&64 != 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	n = b4
w:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if b5&64 != 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	u = b6
y:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if b7&64 != 0 {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	e = b8
A:
	O = 0
	am = base.I64_extend_i32_s(O)
	if uint32(c) < uint32(g) {
		goto B
	}
	f = g
C:
	if f == 0 {
		t = am
		goto c
	}
	if f != 1 {
		goto D
	}
	bn = am
	aB = O
E:
	S = aB << 2
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(n+S))))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(u+S))))
	bo = cx - cy + bn
	*(*uint32)(unsafe.Add(a, uint32(e+S))) = uint32(bo)
	t = bo >> 32
c:
	if uint32(c) < uint32(g) {
		goto F
	}
	if uint32(c) <= uint32(g) {
		ap = t
		r = f
		goto d
	}
	aQ = f << 2
	Z = n + aQ
	bz = t
	aa = f
	ab = e + aQ
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 0 {
		h = aa
		goto e
	}
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	bA = cE - 1
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(bA)
	aR = 4
	bB = bA >> 32
	aS = aa + 1
	if c != aS {
		Z = Z + aR
		bz = bB
		aa = aS
		ab = ab + aR
		goto G
	}
	ap = bB
	r = c
d:
	if ap == 0 {
		h = r
		goto e
	}
	aT = 1
	if uint32(d) <= uint32(r) {
		s = aT
		goto a
	}
	aU = (d - r) << 2
	if aU == 0 {
		s = aT
		goto a
	}
	base.MemoryFill(m, e+r<<2, int32(255), aU)
	a6 = 1
H:
	if a6 != 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return l
v:
	n = j + 12
	goto w
x:
	u = k + 12
	goto y
z:
	e = l + 12
	goto A
B:
	f = c
	goto C
D:
	z = e
	bj = am
	A = u
	B = n
	aA = O
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bk = ct - cu + bj
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(bk)
	P = 4
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(B+P))))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(A+P))))
	bl = 32
	bm = cv - cw + bk>>(uint(bl)%64)
	*(*uint32)(unsafe.Add(a, uint32(z+P))) = uint32(bm)
	an = bm >> (uint(bl) % 64)
	Q = 8
	R = aA + 2
	if f&-2 != R {
		z = z + Q
		bj = an
		A = A + Q
		B = B + Q
		aA = R
		goto K
	}
	if f&1 == 0 {
		t = an
		goto c
	}
	bn = an
	aB = R
	goto E
a:
	a6 = s
	goto H
e:
	E = 0
	if base.B2i32(e == n)&base.B2i32(d == c) != 0 {
		s = E
		goto a
	}
	if uint32(h) < uint32(c) {
		goto L
	}
	H = h
M:
	if uint32(d) <= uint32(H) {
		s = E
		goto a
	}
	a5 = (d - H) << 2
	if a5 == 0 {
		s = E
		goto a
	}
	base.MemoryFill(m, e+H<<2, int32(0), a5)
	s = E
	goto a
F:
	aC = (g - f) & 3
	if aC == 0 {
		goto N
	}
	aD = f << 2
	aE = f
	bp = t
	T = u + aD
	U = e + aD
	aF = aC
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	bq = bp - cz
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(bq)
	aG = 4
	aH = 1
	aI = aE + aH
	br = bq >> 32
	aJ = aF - aH
	if aJ != 0 {
		aE = aI
		bp = br
		T = T + aG
		U = U + aG
		aF = aJ
		goto O
	}
	V = aI
	ao = br
P:
	if uint32(f-g) <= 4294967292 {
		goto Q
	}
	by = ao
R:
	ap = by
	r = g
	goto d
N:
	V = f
	ao = t
	goto P
Q:
	aK = V << 2
	W = u
	aL = V
	bs = ao
	X = e
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aK + X
	D = W + aK
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	bt = bs - cA
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(bt)
	Y = 4
	K = 32
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(D+Y))))
	bu = bt>>(uint(K)%64) - cB
	*(*uint32)(unsafe.Add(a, uint32(C+Y))) = uint32(bu)
	aM = 8
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(D+aM))))
	bv = bu>>(uint(K)%64) - cC
	*(*uint32)(unsafe.Add(a, uint32(C+aM))) = uint32(bv)
	aN = 12
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(D+aN))))
	bw = bv>>(uint(K)%64) - cD
	*(*uint32)(unsafe.Add(a, uint32(C+aN))) = uint32(bw)
	bx = bw >> (uint(K) % 64)
	aO = 16
	aP = aL + Y
	if g != aP {
		W = W + aO
		aL = aP
		bs = bx
		X = X + aO
		goto S
	}
	by = bx
	goto R
L:
	ac = (c - h) & 3
	if ac != 0 {
		goto T
	}
	af = h
U:
	if uint32(h-c) <= 4294967292 {
		goto V
	}
W:
	H = c
	goto M
T:
	aV = h << 2
	ad = n + aV
	ae = e + aV
	aW = ac
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
	aX = 4
	aY = aW - 1
	if aY != 0 {
		ad = ad + aX
		ae = ae + aX
		aW = aY
		goto X
	}
	af = h + ac
	goto U
V:
	aZ = af << 2
	ag = n
	a0 = af
	ah = e
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = ah + aZ
	G = ag + aZ
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	ai = 4
	cb = *(*int32)(unsafe.Add(a, uint32(G+ai)))
	*(*int32)(unsafe.Add(a, uint32(F+ai))) = cb
	a1 = 8
	cc = *(*int32)(unsafe.Add(a, uint32(G+a1)))
	*(*int32)(unsafe.Add(a, uint32(F+a1))) = cc
	a2 = 12
	cd = *(*int32)(unsafe.Add(a, uint32(G+a2)))
	*(*int32)(unsafe.Add(a, uint32(F+a2))) = cd
	a3 = 16
	a4 = a0 + ai
	if c != a4 {
		ag = ag + a3
		a0 = a4
		ah = ah + a3
		goto Y
	}
	goto W
I:
	if d == 0 {
		goto b
	}
	v = e
	w = 0
	aj = d + 3
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a7 != 0 {
		goto aa
	}
	a8 = w + 1
	if d != a8 {
		v = v + 4
		w = a8
		aj = aj + 3
		goto Z
	}
b:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cj & -8193
	goto J
aa:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - a7
	a9 = w + 1
	if uint32(d) <= uint32(a9) {
		goto b
	}
	ba = d - w
	if (ba-1)&3 != 0 {
		goto ab
	}
	al = a9
ac:
	if uint32(ba-2) < 3 {
		goto b
	}
	o = e + al<<2
	bd = d - al
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	J = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf ^ J
	be = 4
	bf = o + be
	cg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg ^ J
	bg = o + 8
	ch = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ch ^ J
	bh = o + 12
	ci = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci ^ J
	bi = bd - be
	if bi != 0 {
		o = o + 16
		bd = bi
		goto ad
	}
	goto b
ab:
	bb = 0
	I = v + 4
	bc = bb
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ce ^ -1
	ak = bc - 1
	if ak != bb-aj&3 {
		I = I + 4
		bc = ak
		goto ae
	}
	al = w - ak + 1
	goto ac
}
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bt, bu, bv, bw, bx, v, by, bz, bA, bB, bC, d, w, aQ, al int32
	var am, bD, bE, bF, bG, bH, bI, bJ, g, bK, S, bL, aR, aS, aT, bM int32
	var T, an, F, x, bN, aU, ao, bO, bP, f, bQ, ap, aV, bR, U, V int32
	var c, aW, k, l, bS, h, bT, bU, bV, aX, bW, bX, bY, G, aY, bZ int32
	var H, b0, b1, b2, b3, b4, I, b5, b6, b7, b8, b9, J, y, aZ, a0 int32
	var aq, ca, cb, cc, cd, ce, cf, cg, W, ch, ci, a1, cj, ck, ar, i int32
	var cl, X, cm, a2, cn, co, Y, cp, cq, Z, cr, cs, a3, ct, as, cu int32
	var cv, cw, at, au, av, cx, a4, cy, cz, cA, aw, ax, ay, az, aA, cB int32
	var cC, cD, cE, cF, cG, K, cH, cI, cJ, cK, cL, a5, a6, a7, cM, a8 int32
	var aB, cN, aa, cO, cP, cQ, cR, cS, ab, cT, cU, cV, a9, ba, bb, cW int32
	var cX, cY, cZ, c0, c1, c2, aC, c3, c4, aD, bc, c5, ac, ad, aE, c6 int32
	var bd, c7, c8, j, c9, aF, da, db, dc, be, dd, de, bf, bg, bh, df int32
	var dg, dh, di, dj, dk, ae, dl, dm, dn, bi, do, aG, dp, z, dq, bj int32
	var dr, ds, dt, du, dv, af, dw, dx, dy, dz, aH, aI, aJ, bk, dA, dB int32
	var dC, dD, dE, dF, dG, aK, dH, dI, A, ag, ah, n, dJ, bl, dK, dL int32
	var dM, dN, aL, dO, aM, dP, dQ, bm, dR, bn, bo, dS, dT, dU, dV, dW int32
	var dX, ai, dY, dZ, d0, bp, d1, aN, d2, B, C, L, N, O, d3, d4 int32
	var d5, aj, d6, d7, d8, bq, d9, o, p, q, r, s, t, ea, eb, ec int32
	var ed, ee, ef, D, eg, eh, ei int32
	var ej, e, ek, E, br, bs, aO, el, ak, em, aP, P, Q, u float64
	_ = cy
	R = 0
	bt = m.G1
	if bt == 2 {
		goto l
	}
	d = l0
	w = l1
	aQ = R
	al = R
	am = R
	e = float64(0)
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	g = R
o:
	bK = m.G1
	if bK != 0 {
		goto p
	}
	S = base.B2i32(w&1 == 0)
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	T = w
	an = S
	F = al
	x = am
s:
	bN = m.G1
	aU = 0
	if base.B2i32(bN == aU)|base.B2i32(g == aU) != 0 {
		goto t
	}
	f = T
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	c = f
	aW = an
	k = F
	l = x
w:
	bS = m.G1
	if bS != 0 {
		goto x
	}
	h = base.B2i32(c == 0)
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	E = e
C:
	bX = m.G1
	bY = m.G1
	if bY != 0 {
		goto D
	}
	G = base.F64_ne(base.F64_abs(E), math.Float64frombits(uint64(0x7ff0000000000000)))
E:
	if G != 0 {
		goto F
	}
	aY = 1
G:
	if aY != 0 {
		goto H
	}
	a7 = G
	aO = E
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	aB = a7
	ak = aO
K:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	aG = aB
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	z = aG
	P = ak
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	aN = z
P:
	d2 = m.G1
	if d2 == 0 {
		goto Q
	}
	B = aN
	C = c
	L = h
	N = k
	O = l
	Q = P
d:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	aj = B
S:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	bq = aj
U:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 28
	bx = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ej = *(*float64)(unsafe.Add(a, uint32(v)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = by
	w = bC
	aQ = bz
	al = bA
	am = bB
	e = ej
	goto m
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = t
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(D)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = s
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 28
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto o
p:
	S = aQ
	goto q
r:
	if S != 0 {
		c = w
		aW = S
		k = al
		l = am
		goto w
	}
	aR = w >> 1
	aS = w >> 31
	aT = aR ^ aS
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bM
	an = aT
	F = aT - aS
	x = aR
	goto s
t:
	ao = 1
	m.StepsLeft = b - 1
	bO = Fn3252(m, T, ao, ao)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == ao {
		o = d
		p = T
		q = an
		r = F
		s = x
		u = e
		t = 0
		goto a
	}
	f = bO
	goto u
v:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap&16384 != 0 {
		goto W
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = F
	U = ap
	V = 1
X:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = V
	if 0 <= x {
		B = d
		C = f
		L = U
		N = V
		O = x
		Q = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U & -8193
	B = d
	C = f
	L = U
	N = V
	O = x
	Q = e
	goto d
W:
	aV = ap&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	U = aV
	V = F
	goto X
x:
	h = aW
	goto y
z:
	if h != 0 {
		z = d
		P = e
		goto c
	}
	if c&2 != 0 {
		z = d
		P = e
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bU&31 - 4 {
	case 0:
	default:
		z = d
		P = e
		goto c
	case 6:
		B = d
		C = c
		L = h
		N = k
		O = l
		Q = e
		goto d
	}
	goto A
B:
	m.StepsLeft = b - 1
	ek = Fn3301(m, d)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bW = m.G1
	if bW == aX {
		o = d
		p = c
		q = h
		r = k
		s = l
		u = e
		t = aX
		goto a
	}
	E = ek
	goto C
D:
	G = d
	goto E
F:
	aY = bX
	goto G
H:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
Z:
	cL = m.G1
	if cL != 0 {
		goto aa
	}
	a5 = base.F64_lt(E, float64(0))
	if a5 != 0 {
		goto ab
	}
	br = math.Float64frombits(uint64(0x7ff0000000000000))
ac:
	a6 = a5
	bs = br
ad:
	a7 = a6
	aO = bs
	goto I
Y:
	H = 0
	b0 = m.G1
	if b0 == 2 {
		goto ae
	}
	J = 16883574
	y = H
	aZ = H
	a0 = H
	aq = H
af:
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	W = H
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
	ar = aZ
	i = a0
aj:
	cl = m.G1
	if cl == 0 {
		goto ak
	}
	X = ar
al:
	cm = m.G1
	a2 = 0
	if base.B2i32(cm == a2)|base.B2i32(W == a2) != 0 {
		goto am
	}
	Y = X
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	Z = aq
ap:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	as = y
ar:
	cu = m.G1
	if cu == 0 {
		goto as
	}
	at = J
	au = as
	av = Y
at:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(W == 2) != 0 {
		goto au
	}
f:
	cA = m.G1
	if cA == 0 {
		goto av
	}
g:
	cK = m.G1
	if cK == 1 {
		o = G
		p = c
		q = h
		r = k
		s = l
		u = E
		t = 2
		goto a
	}
	goto Z
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	b6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = b5
	y = b9
	aZ = b6
	a0 = b7
	aq = b8
	goto af
e:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = az
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	goto g
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	W = cg
	goto ah
ai:
	ci = m.G0
	a1 = ci - 16
	m.G0 = a1
	m.StepsLeft = b - 1
	cj = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ar = base.B2i32(ck&-3 == 0)
	i = a1
	goto aj
ak:
	if ar != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	X = i + 8
	goto al
am:
	m.StepsLeft = b - 1
	cn = Fn8830(m, X)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aw = J
		ax = y
		ay = X
		az = aq
		aA = 0
		goto e
	}
	Y = cn
	goto an
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = cq
	goto ap
aq:
	m.StepsLeft = b - 1
	cs = Fn4000(m, 0, Y, Z, J, y)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	ct = m.G1
	if ct == a3 {
		aw = J
		ax = y
		ay = Y
		az = Z
		aA = a3
		goto e
	}
	as = cs
	goto ar
as:
	cv = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = as
	cw = *(*int32)(unsafe.Add(a, _consts[72]))
	at = cv
	au = cw
	av = i + 12
	goto at
au:
	a4 = 1
	m.StepsLeft = b - 1
	cy = Fn8712(m, at, au, a4, av)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == a4 {
		aw = at
		ax = au
		ay = av
		az = Z
		aA = 2
		goto e
	}
	goto f
av:
	m.G0 = i + 16
	goto g
aa:
	a6 = G
	bs = E
	goto ad
ab:
	br = math.Float64frombits(uint64(0xfff0000000000000))
	goto ac
J:
	a8 = c + 12
	el = *(*float64)(unsafe.Add(a, uint32(a8)))
	aB = a8
	ak = base.F64_mul(aO, el)
	goto K
L:
	aa = 0
	cO = m.G1
	if cO == 2 {
		goto aw
	}
	aP = ak
	a9 = aa
	ba = aa
	bb = aa
ax:
	cW = m.G1
	if cW == 2 {
		goto ay
	}
	aC = aa
az:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
	ac = a9
	ad = ba
	aE = bb
aB:
	c6 = m.G1
	bd = 0
	if base.B2i32(c6 == bd)|base.B2i32(aC == bd) != 0 {
		goto aC
	}
	j = ac
aD:
	c9 = m.G1
	if c9 == 0 {
		goto aE
	}
	aF = ad
aF:
	da = m.G1
	if da == 0 {
		goto aG
	}
aH:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aC == 1) != 0 {
		goto aI
	}
b:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	do = m.G1
	if do == 1 {
		o = aB
		p = c
		q = h
		r = k
		s = l
		u = ak
		t = 3
		goto a
	}
	aG = bi
	goto M
aw:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 20
	cS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cS)))
	em = *(*float64)(unsafe.Add(a, uint32(ab)))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aP = em
	a9 = cV
	ba = cT
	bb = cU
	goto ax
i:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bh
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = aP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aE
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bi = 0
	goto h
ay:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aC = c2
	goto az
aA:
	c4 = m.G0
	aD = c4 - 16
	m.G0 = aD
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bc
	c5 = *(*int32)(unsafe.Add(a, _consts[73]))
	ac = bc
	ad = c5
	aE = aD
	goto aB
aC:
	m.StepsLeft = b - 1
	c7 = Fn4462(m, ac, ad, 4, 20)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bf = ac
		bg = ad
		bh = 0
		goto i
	}
	j = c7
	goto aD
aE:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aP
	aF = base.B2i32(j == 0)
	goto aF
aG:
	if aF != 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if db&8 != 0 {
		goto b
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn8431(m, j)
	a = m.M
	b = m.StepsLeft
	be = 1
	dd = m.G1
	if dd == be {
		bf = j
		bg = aF
		bh = be
		goto i
	}
	goto b
aJ:
	m.G0 = aE + 16
	bi = j
	goto h
N:
	m.StepsLeft = b
	return aG
O:
	bj = 0
	dr = m.G1
	if dr == 2 {
		goto aK
	}
	aH = z
	aI = c
	aJ = 42
	bk = bj
aL:
	dA = m.G1
	if dA == 2 {
		goto aM
	}
	aK = bj
aN:
	dH = m.G1
	if dH == 0 {
		goto aO
	}
	ag = aH
	ah = aI
	n = bk
aP:
	dJ = m.G1
	bl = 0
	if base.B2i32(dJ == bl)|base.B2i32(aK == bl) != 0 {
		goto aQ
	}
aR:
	dL = m.G1
	if dL == 0 {
		goto aS
	}
	aL = ag
aT:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aK == 1) != 0 {
		goto aU
	}
	bm = ah
aV:
	dR = m.G1
	if dR == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = m.G1
	if d1 == 1 {
		o = z
		p = c
		q = h
		r = k
		s = l
		u = P
		t = 4
		goto a
	}
	aN = bp
	goto P
aK:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	dx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aH = dw
	aI = dx
	aJ = dy
	bk = dz
	goto aL
k:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bo
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bn
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bp = 0
	goto j
aM:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aK = dG
	goto aN
aO:
	dI = m.G0
	A = dI - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aH
	ag = A + 12
	ah = A + 8
	n = A
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5883(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bn = ag
		bo = 0
		goto k
	}
	goto aR
aS:
	dM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aL = dN
	goto aT
aU:
	aM = 1
	m.StepsLeft = b - 1
	dP = Fn8625(m, aL, aJ, aM, n)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == aM {
		bn = aL
		bo = aM
		goto k
	}
	bm = dP
	goto aV
aW:
	m.G0 = n + 16
	bp = bm
	goto j
Q:
	m.StepsLeft = b
	return aN
R:
	m.StepsLeft = b - 1
	d4 = Fn3316(m, B, C)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = B
		p = C
		q = L
		r = N
		s = O
		u = Q
		t = 5
		goto a
	}
	aj = d4
	goto S
T:
	m.StepsLeft = b - 1
	d7 = Fn3267(m, aj)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		o = aj
		p = C
		q = L
		r = N
		s = O
		u = Q
		t = 6
		goto a
	}
	bq = d7
	goto U
V:
	m.StepsLeft = b
	return bq
}
func Fn3357(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aI, aJ, aK, aL, aM, C, aN, aO, aP, c, ab, D, aQ, aR, aS int32
	var aT, aU, aV, aW, d, aX, aY, n, aZ, ac, a0, a1, a2, o, a3, ad int32
	var a4, a5, a6, p, a7, a8, a9, ba, q, bb, bc, bd, be, r, bf, bg int32
	var bh, bi, s, bj, bk, bl, bm, t, bn, bo, bp, bq, u, br, bs, bt int32
	var bu, v, bv, bw, bx, by, w, bz, bA, bB, bC, ae, x, af, ag, bD int32
	var E, bE, bF, bG, bH, bI, F, bJ, bK, bL, j, ah, ai, bM, bN, bO int32
	var bP, bQ, bR, bS, aj, bT, bU, ak, G, h, bV, bW, H, al, I, am int32
	var an, bX, k, ao, bY, J, K, bZ, b0, L, ap, aq, b1, ar, as, b2 int32
	var N, b3, at, b4, b5, b6, b7, b8, b9, ca, cb, cc, O, cd, ce, cf int32
	var cg, ch, ci, y, cj, ck, cl, cm, z, cn, co, cp, au, P, cq, Q int32
	var cr, cs, ct, cu, cv, R, cw, cx, cy, A, av, aw, cz, cA, cB, cC int32
	var cD, cE, cF, ax, cG, cH, ay, S, i, cI, T, az, U, aA, aB, cJ int32
	var l, aC, cK, V, W, cL, cM, X, aD, aE, cN, aF, aG, cO, Y, cP int32
	var aH, cQ, cR, cS, cT, cU, cV, cW, cX, cY, Z, cZ, c0, c1, c2, e int32
	var f, g, c3, c4, c5, c6, c7, c8, aa, c9, da, db int32
	_, _ = b4, cQ
	B = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	c = l0
	ab = B
	D = B
j:
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	d = B
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	n = ab
n:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(d == ac) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	o = n
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	p = o
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	q = p
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	r = q
D:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	s = r
H:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	t = s
L:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
	u = t
P:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 7) != 0 {
		goto Q
	}
R:
	bt = m.G1
	if bt == 0 {
		goto S
	}
	v = u
T:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 8) != 0 {
		goto U
	}
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	w = v
X:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 9) != 0 {
		goto Y
	}
Z:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto aa
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+52)))
	x = ae
	af = base.B2i32(ae == 0)
ab:
	if af != 0 {
		goto ac
	}
	ag = 1
ad:
	if ag != 0 {
		goto ae
	}
af:
	ch = m.G1
	if ch == 0 {
		goto ag
	}
	y = x
ah:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 11) != 0 {
		goto ai
	}
aj:
	cl = m.G1
	if cl == 0 {
		goto ak
	}
	z = y
al:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 12) != 0 {
		goto am
	}
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	P = c
ap:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 13) != 0 {
		goto aq
	}
b:
	m.StepsLeft = b
	return
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = aN
	ab = aO
	D = aP
	goto j
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = g
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = D
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	m.StepsLeft = b
	return
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	d = aW
	goto l
m:
	if c == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aY
	goto n
o:
	m.StepsLeft = b - 1
	Fn4514(m, n)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		e = c
		f = n
		g = 0
		goto a
	}
	goto p
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = a2
	goto r
s:
	m.StepsLeft = b - 1
	Fn4514(m, o)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a4 = m.G1
	if a4 == ad {
		e = c
		f = o
		g = ad
		goto a
	}
	goto t
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = a6
	goto v
w:
	m.StepsLeft = b - 1
	Fn4514(m, p)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		e = c
		f = p
		g = 2
		goto a
	}
	goto x
y:
	ba = *(*int32)(unsafe.Add(a, uint32(c+24)))
	q = ba
	goto z
A:
	m.StepsLeft = b - 1
	Fn4514(m, q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		e = c
		f = q
		g = 3
		goto a
	}
	goto B
C:
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = be
	goto D
E:
	m.StepsLeft = b - 1
	Fn4514(m, r)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		e = c
		f = r
		g = 4
		goto a
	}
	goto F
G:
	bi = *(*int32)(unsafe.Add(a, uint32(c+20)))
	s = bi
	goto H
I:
	m.StepsLeft = b - 1
	Fn4514(m, s)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		e = c
		f = s
		g = 5
		goto a
	}
	goto J
K:
	bm = *(*int32)(unsafe.Add(a, uint32(c+32)))
	t = bm
	goto L
M:
	m.StepsLeft = b - 1
	Fn4514(m, t)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		e = c
		f = t
		g = 6
		goto a
	}
	goto N
O:
	bq = *(*int32)(unsafe.Add(a, uint32(c+36)))
	u = bq
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4514(m, u)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		e = c
		f = u
		g = 7
		goto a
	}
	goto R
S:
	bu = *(*int32)(unsafe.Add(a, uint32(c+40)))
	v = bu
	goto T
U:
	m.StepsLeft = b - 1
	Fn4514(m, v)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		e = c
		f = v
		g = 8
		goto a
	}
	goto V
W:
	by = *(*int32)(unsafe.Add(a, uint32(c+44)))
	w = by
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4514(m, w)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		e = c
		f = w
		g = 9
		goto a
	}
	goto Z
aa:
	x = w
	af = D
	goto ab
ac:
	ag = bB
	goto ad
ae:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 10) != 0 {
		goto ar
	}
as:
	goto af
ar:
	E = 0
	bE = m.G1
	if bE == 2 {
		goto at
	}
	j = x
	ah = E
	ai = E
au:
	bM = m.G1
	if bM == 2 {
		goto av
	}
	aj = E
aw:
	bT = m.G1
	if bT == 0 {
		goto ax
	}
	G = ah
	h = ai
ay:
	bV = m.G1
	if bV == 0 {
		goto az
	}
	N = G
aA:
	b3 = m.G1
	at = 0
	if base.B2i32(b3 == at)|base.B2i32(aj == at) != 0 {
		goto aB
	}
c:
	b6 = m.G1
	if b6 == 0 {
		goto aC
	}
d:
	cg = m.G1
	if cg == 1 {
		e = c
		f = x
		g = 10
		goto a
	}
	goto as
at:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	j = bJ
	ah = bL
	ai = bK
	goto au
aD:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	goto d
av:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aj = bS
	goto aw
ax:
	bU = m.G0
	ak = bU - 16
	m.G0 = ak
	G = base.B2i32(j == 0)
	h = ak
	goto ay
az:
	if G != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bW == 0 {
		goto c
	}
	H = 0
	al = *(*int32)(unsafe.Add(a, _consts[33]))
	if al == H {
		goto aE
	}
	k = al
aF:
	ao = k + 156
	if k != 0 {
		goto aG
	}
aH:
	J = k
	K = ao
e:
	m.StepsLeft = b - 1
	bZ = Fn4448(m, J)
	a = m.M
	b = m.StepsLeft
	L = K
	ap = bZ
aI:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq != 0 {
		goto aJ
	}
	ar = 0
aK:
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+13)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(as)
	b2 = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(b2)
	N = h + 4
	goto aA
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(k+328)))
	L = ao
	ap = b0
	goto aI
aE:
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	am = 156
	if I == 0 {
		J = H
		K = am
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if an == 0 {
		J = H
		K = am
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(an+12)))
	k = bX
	goto aF
aG:
	bY = *(*int32)(unsafe.Add(a, _consts[34]))
	if bY == 0 {
		goto aL
	}
	goto aH
aJ:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	ar = b1
	goto aK
aB:
	m.StepsLeft = b - 1
	b4 = Fn7480(m, j, 2536, N)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto aD
	}
	goto c
aC:
	m.G0 = h + 16
	goto d
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(c+60)))
	y = ci
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4514(m, y)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		e = c
		f = y
		g = 11
		goto a
	}
	goto aj
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	z = cm
	goto al
am:
	m.StepsLeft = b - 1
	Fn4514(m, z)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = c
		f = z
		g = 12
		goto a
	}
	goto an
ao:
	au = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if au == 0 {
		goto b
	}
	P = au
	goto ap
aq:
	Q = 0
	cr = m.G1
	if cr == 2 {
		goto aM
	}
	A = P
	av = Q
	aw = Q
aN:
	cz = m.G1
	if cz == 2 {
		goto aO
	}
	ax = Q
aP:
	cG = m.G1
	if cG == 0 {
		goto aQ
	}
	S = av
	i = aw
aR:
	cI = m.G1
	if cI == 0 {
		goto aS
	}
	Y = S
aT:
	cP = m.G1
	aH = 0
	if base.B2i32(cP == aH)|base.B2i32(ax == aH) != 0 {
		goto aU
	}
f:
	cS = m.G1
	if cS == 0 {
		goto aV
	}
g:
	c2 = m.G1
	if c2 == 1 {
		e = P
		f = z
		g = 13
		goto a
	}
	goto b
aM:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(R)+8))
	A = cw
	av = cy
	aw = cx
	goto aN
aW:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	goto g
aO:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ax = cF
	goto aP
aQ:
	cH = m.G0
	ay = cH - 16
	m.G0 = ay
	S = base.B2i32(A == 0)
	i = ay
	goto aR
aS:
	if S != 0 {
		goto f
	}
	T = 0
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	if az == T {
		goto aX
	}
	l = az
aY:
	aC = l + 156
	if l != 0 {
		goto aZ
	}
a0:
	V = l
	W = aC
h:
	m.StepsLeft = b - 1
	cL = Fn4448(m, V)
	a = m.M
	b = m.StepsLeft
	X = W
	aD = cL
a1:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aE != 0 {
		goto a2
	}
	aF = 0
a3:
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+13)) = uint16(aG)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aG)
	cO = aF & 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(cO)
	Y = i + 4
	goto aT
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(l+328)))
	X = aC
	aD = cM
	goto a1
aX:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	aA = 156
	if U == 0 {
		V = T
		W = aA
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if aB == 0 {
		V = T
		W = aA
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	l = cJ
	goto aY
aZ:
	cK = *(*int32)(unsafe.Add(a, _consts[34]))
	if cK == 0 {
		goto a4
	}
	goto a0
a2:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aE+8))))
	aF = cN
	goto a3
aU:
	m.StepsLeft = b - 1
	cQ = Fn7480(m, A, 2534, Y)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aW
	}
	goto f
aV:
	m.G0 = i + 16
	goto g
}
func Fn3361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, c, e, ai int32
	var aj, ak, t, a2, a3, a4, a5, a6, a7, a8, k, a9, ba, al, Y, d int32
	var bb, bc, bd, Z, be, am, u, aa, bf, v, bg, bh, w, l, n, bi int32
	var an, bj, bk, x, bl, ao, ab, ap, aq, y, h, f, bm, bn, z, bo int32
	var A, bp, o, bq, br, bs, bt, bu, B, bv, bw, bx, by, C, ar, as int32
	var at, bz, bA, bB, bC, bD, bE, bF, au, bG, bH, ac, av, aw, ax, ay int32
	var az, bI, D, bJ, aA, E, aB, F, bK, aC, bL, aD, aE, aF, aG, aH int32
	var bM, ad, ae, bN, aI, bO, bP, bQ, bR, bS, bT, bU, bV, G, bW, bX int32
	var bY, aJ, bZ, aK, b0, b1, H, b2, I, b3, b4, J, p, q, b5, b6 int32
	var b7, K, b8, aL, af, aM, aN, L, N, O, b9, ag, P, ca, cb, cc int32
	var Q, cd, ce, cf, r, aO, R, aP, s, cg, ch, S, ci, cj, ah, ck int32
	var aQ, cl, T, cm, U, V, W, X, cn, co, cp, cq, cr, cs, i, ct int32
	var cu, cv int32
	j = 0
	aR = m.G1
	if aR == 2 {
		goto k
	}
	c = l0
	e = l1
	ai = j
	aj = j
	ak = j
	t = j
l:
	a2 = m.G1
	if a2 == 2 {
		goto m
	}
	k = j
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	Y = ai
	d = ak
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	u = Y
	aa = aj
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	w = u
	l = aa
	n = t
t:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(k == an) != 0 {
		goto u
	}
	x = w
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	ap = x
	aq = l
x:
	y = ap
	h = aq
	f = n
b:
	bm = m.G1
	if bm == 0 {
		goto y
	}
	z = y
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	A = z
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
D:
	aK = A
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	H = aK
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	J = H
	p = h
	q = f
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
	K = J
K:
	b8 = m.G1
	if b8 == 0 {
		goto L
	}
	aM = K
	aN = p
M:
	L = aM
	N = aN
	O = q
c:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	ag = L
	P = N
O:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
	Q = P
Q:
	cd = m.G1
	if cd == 0 {
		goto R
	}
S:
	s = Q
d:
	cg = m.G1
	if cg == 0 {
		goto T
	}
U:
	T = s
e:
	cm = m.G1
	if cm == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aW
	e = a1
	ai = aX
	aj = aY
	ak = aZ
	t = a0
	goto l
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = X
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	m.StepsLeft = b
	return 0
m:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k = a8
	goto n
o:
	ba = m.G0
	al = ba - 16
	m.G0 = al
	Y = base.B2i32(e == 0)
	d = al
	goto p
q:
	if Y != 0 {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if bc != 0 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if bd == 0 {
		goto W
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	be = base.B2i32(Z&16384 == 0)
	if Z&16384 == 0 {
		goto X
	}
W:
	T = c + 16
	goto e
X:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	u = base.B2i32(Z&65536 == am)
	aa = be
	goto r
s:
	if u != 0 {
		y = u
		h = aa
		f = t
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bg = base.B2i32(v == 0)
	if v == 0 {
		y = v
		h = bg
		f = t
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v
	l = bh
	n = d + 12
	goto t
u:
	m.StepsLeft = b - 1
	bj = Fn7464(m, w, l, n)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		U = w
		V = l
		W = n
		X = 0
		goto a
	}
	x = bj
	goto v
w:
	ao = base.B2i32(x == 0)
	if x == 0 {
		y = ao
		h = l
		f = n
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != 0 {
		T = ab
		goto e
	}
	ap = ao
	aq = ab
	goto x
y:
	bn = *(*int32)(unsafe.Add(a, _consts[33]))
	z = bn
	goto z
A:
	if z != 0 {
		aK = z
		goto E
	}
	A = d + 4
	goto B
C:
	o = 0
	bq = m.G1
	if bq == 2 {
		goto Y
	}
	C = A
	ar = o
	as = o
	at = o
Z:
	bz = m.G1
	if bz == 2 {
		goto aa
	}
	au = o
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	aA = o
	E = ar
	aB = as
	F = at
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	ae = aB
af:
	bN = m.G1
	aI = 0
	if base.B2i32(bN == aI)|base.B2i32(au == aI) != 0 {
		goto ag
	}
g:
	bP = m.G1
	if bP == 0 {
		goto ah
	}
h:
	aJ = 1
	bZ = m.G1
	if bZ == aJ {
		U = A
		V = h
		W = f
		X = aJ
		goto a
	}
	goto D
Y:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bv
	ar = by
	as = bw
	at = bx
	goto Z
ai:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	goto h
aa:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	au = bF
	goto ab
ac:
	bH = m.G0
	ac = bH - 16
	m.G0 = ac
	av = *(*int32)(unsafe.Add(a, _consts[32]))
	aw = *(*int32)(unsafe.Add(a, _consts[33]))
	if aw != 0 {
		D = aw
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ax
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if az == ay {
		D = ay
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(az+12)))
	D = bI
i:
	bJ = *(*int32)(unsafe.Add(a, uint32(av+44)))
	aA = base.B2i32(D != bJ)
	E = ac
	aB = D
	F = av
	goto ad
ae:
	if aA == 0 {
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, _consts[33]))
	if aE != 0 {
		ad = aE
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aF
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if aH == aG {
		ad = aG
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	ad = bM
j:
	ae = ad
	goto af
aj:
	aC = F + 48
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bL + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	goto g
ag:
	m.StepsLeft = b - 1
	Fn9086(m, ae, F, C)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ai
	}
	goto g
ah:
	m.G0 = E + 16
	goto h
F:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(b1&1 == 0)
	goto G
H:
	if H != 0 {
		L = H
		N = h
		O = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+96)))
	b3 = base.B2i32(I == 0)
	if I == 0 {
		L = I
		N = b3
		O = f
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	J = I
	p = b4
	q = d + 12
	goto I
J:
	m.StepsLeft = b - 1
	b6 = Fn7464(m, J, p, q)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		U = J
		V = p
		W = q
		X = 2
		goto a
	}
	K = b6
	goto K
L:
	aL = base.B2i32(K == 0)
	if K == 0 {
		L = aL
		N = p
		O = q
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af != 0 {
		s = af
		goto d
	}
	aM = aL
	aN = af
	goto M
N:
	ag = c + 16
	P = d + 8
	goto O
P:
	m.StepsLeft = b - 1
	cb = Fn3389(m, ag, c, e, P)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		U = ag
		V = P
		W = O
		X = 3
		goto a
	}
	Q = cb
	goto Q
R:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce == 0 {
		s = Q
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	r = cf
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = r & -16385
	if aO == r {
		s = Q
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == R {
		goto al
	}
	aP = R
am:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if r != R {
		r = R
		goto ak
	}
	goto S
al:
	aP = aO
	goto am
T:
	ch = *(*int32)(unsafe.Add(a, _consts[33]))
	if ch != 0 {
		T = s
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	ci = *(*int32)(unsafe.Add(a, uint32(S+184)))
	cj = *(*int32)(unsafe.Add(a, uint32(S+44)))
	if ci == cj {
	}
	ah = S + 48
	ck = *(*int32)(unsafe.Add(a, uint32(ah)))
	aQ = ck - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aQ
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cl == 0 {
		goto an
	}
ao:
	goto U
an:
	*(*int32)(unsafe.Add(a, uint32(S+44))) = 0
	goto ao
V:
	m.G0 = d + 16
	m.StepsLeft = b
	return T
}
func Fn3510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bZ, b0, b1, b2, b3, g, b4, b5, b6, b7, b8, b9, ca, c, d int32
	var a0, a1, a2, ar, U, cb, cc, cd, ce, cf, cg, ch, C, ci, a3, as int32
	var i, l, cj, a4, ck, a5, a6, V, a7, a8, a9, ba, W, X, cl, bb int32
	var bc, cm, cn, co, cp, cq, at, cr, cs, e, bd, ct, cu, cv, cw, cx int32
	var cy, cz, r, cA, au, cB, cC, be, bf, av, cD, bg, cE, cF, bh, cG int32
	var cH, s, cI, cJ, bi, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bj, cT int32
	var cU, bk, cV, D, E, cW, cX, cY, cZ, c0, c1, aw, c2, c3, c4, c5 int32
	var c6, bl, c7, c8, c9, da, db, ax, dc, dd, f, bm, de, df, dg, dh int32
	var di, dj, dk, t, dl, ay, dm, dn, bn, bo, az, do, bp, dp, dq, bq int32
	var dr, ds, u, dt, du, br, dv, dw, dx, dy, dz, dA, dB, dC, dD, bs int32
	var dE, dF, bt, dG, F, G, dH, dI, dJ, dK, dL, dM, aA, dN, dO, dP int32
	var bu, dQ, dR, aB, v, dS, aC, Y, dT, dU, Z, dV, H, bv, bw, dW int32
	var j, w, I, dX, dY, bx, aD, by, dZ, aE, J, d0, d1, d2, aF, d3 int32
	var bz, d4, d5, aG, bA, d6, d7, aH, aI, aJ, bB, d8, d9, bC, aK, bD int32
	var bE, bF, bG, aL, ea, eb, x, K, L, ec, aa, ed, ee, ef, eg, eh int32
	var N, ei, ej, ek, el, em, y, ab, bH, bI, bJ, en, eo, ep, eq, er int32
	var es, et, aM, eu, ev, n, bK, O, ac, ad, ew, bL, ex, ey, P, ez int32
	var aN, eA, aO, ae, eB, eC, bM, af, bN, eD, aP, eE, eF, aQ, eG, bO int32
	var bP, bQ, eH, bR, bS, bT, eI, eJ, eK, eL, eM, eN, Q, eO, eP, eQ int32
	var bU, eR, bV, k, eS, ag, ah, ai, aj, ak, al, eT, eU, eV, eW, eX int32
	var eY, h, eZ, e0, e1 int32
	var bW, e2, e3, R, z, e4, o, e5, e6, aR, aS, e7, aT, aU, bX, e8 float64
	var S, A, am, e9, p, fa, fb, aV, aW, fc, aX, aY, bY, fd, T, B float64
	var aZ, an, ao, ap, aq float64
	q = 0
	bW = float64(0)
	bZ = m.G1
	if bZ == 2 {
		goto m
	}
	c = l0
	d = l1
	a0 = q
	a1 = q
	a2 = q
	ar = q
	U = q
	R = bW
	z = bW
n:
	cb = m.G1
	if cb == 2 {
		goto o
	}
	C = q
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	as = a0
	i = a1
	l = a2
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	W = as
	X = ar
t:
	cl = m.G1
	bb = 0
	if base.B2i32(cl == bb)|base.B2i32(C == bb) != 0 {
		goto u
	}
	am = R
v:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(C == 1) != 0 {
		goto w
	}
	aZ = z
x:
	dR = m.G1
	if dR == 0 {
		goto y
	}
	aB = W
	v = X
	an = am
	ao = aZ
i:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	aC = aB
	Y = U
A:
	dT = m.G1
	if dT == 0 {
		goto B
	}
	Z = aC
C:
	dV = m.G1
	if dV == 0 {
		goto D
	}
	j = Z
	w = i
	I = l
E:
	dX = m.G1
	if dX == 0 {
		goto F
	}
	aE = w
	J = I
G:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(C == 2) != 0 {
		goto H
	}
	aF = aE
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	bG = aF
	aL = J
K:
	ea = m.G1
	if ea == 0 {
		goto L
	}
M:
	x = j
	K = bG
	L = aL
f:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(C == 3) != 0 {
		goto N
	}
	bV = x
O:
	k = bV
a:
	eS = m.G1
	if eS == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 44
	b3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e2 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	e3 = *(*float64)(unsafe.Add(a, uint32(g)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b4
	d = ca
	a0 = b6
	a1 = b5
	a2 = b7
	ar = b8
	U = b9
	R = e2
	z = e3
	goto n
g:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = al
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aj
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ap
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ak
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 44
	m.StepsLeft = b
	return 0
o:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	C = ch
	goto p
q:
	a3 = c & 1
	if d&a3 == 0 {
		as = base.B2i32(c == 0)
		i = c & 3
		l = a3
		goto r
	}
	m.StepsLeft = b
	return base.B2i32(c == d)
s:
	if as != 0 {
		goto j
	}
	if i != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = base.B2i32(a4&31 == 4)
	if a4&31 == 4 {
		a9 = ck
		ba = ar
		goto Q
	}
j:
	a5 = 0
	a6 = base.B2i32(d == a5)
	V = a6 | base.B2i32(d&3 != a5)
	if V != 0 {
		aB = a6
		v = V
		an = R
		ao = z
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = base.B2i32(a7&31 != 4)
	if a7&31 != 4 {
		aB = a8
		v = V
		an = R
		ao = z
		goto i
	}
	a9 = a8
	ba = V
Q:
	W = a9
	X = ba
	goto t
u:
	bc = 0
	cm = m.G1
	if cm == 2 {
		goto R
	}
	e = c
	bd = bc
	o = float64(0)
S:
	ct = m.G1
	if ct == 2 {
		goto T
	}
	r = bc
U:
	cA = m.G1
	if cA != 0 {
		goto V
	}
	au = base.B2i32(e == 0)
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	av = au
Y:
	cD = m.G1
	bg = 0
	if base.B2i32(cD == bg)|base.B2i32(r == bg) != 0 {
		goto Z
	}
aa:
	cF = m.G1
	if cF == 0 {
		goto ab
	}
	bh = av
ac:
	cG = m.G1
	if cG == 0 {
		goto ad
	}
	s = bh
ae:
	cI = m.G1
	if cI == 0 {
		goto af
	}
ag:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(r == 1) != 0 {
		goto ah
	}
	aR = o
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	aS = aR
ak:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(r == 2) != 0 {
		goto al
	}
	aT = aS
am:
	cO = m.G1
	if cO == 0 {
		goto an
	}
	aU = aT
ao:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 3) != 0 {
		goto ap
	}
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
	bX = aU
as:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(r == 4) != 0 {
		goto at
	}
	bk = e
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c5 = m.G1
	if c5 == 1 {
		ag = W
		ah = i
		ai = l
		aj = X
		ak = U
		ap = R
		aq = z
		al = 0
		goto g
	}
	am = A
	goto v
R:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+4))
	e4 = *(*float64)(unsafe.Add(a, uint32(at)+8))
	e = cr
	bd = cs
	o = e4
	goto S
d:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = E
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = e
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = D
	*(*float64)(unsafe.Add(a, uint32(aw)+8)) = S
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	A = float64(0)
	goto b
T:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	r = cz
	goto U
V:
	au = bd
	goto W
X:
	if au == 0 {
		goto aw
	}
ax:
	be = 0
	bf = base.B2i32(e&1 == be)
	if bf == be {
		goto ay
	}
	av = bf
	goto Y
aw:
	cC = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		bh = cC
		goto ac
	}
	goto ax
ay:
	A = base.F64_convert_i32_s(e >> 1)
	goto b
Z:
	m.StepsLeft = b - 1
	Fn4036(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		D = av
		S = o
		E = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	s = cH&31 - 4
	goto ae
af:
	switch s {
	case 0:
		goto az
	case 1:
		aU = o
		goto ao
	default:
		bX = o
		goto as
	case 6:
	case 11:
		aS = o
		goto ak
	}
	goto ag
az:
	e5 = *(*float64)(unsafe.Add(a, uint32(e+12)))
	A = e5
	goto b
ah:
	m.StepsLeft = b - 1
	e6 = Fn3300(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cK = m.G1
	if cK == bi {
		D = s
		S = o
		E = bi
		goto d
	}
	aR = e6
	goto ai
aj:
	A = aR
	goto b
al:
	m.StepsLeft = b - 1
	e7 = Fn6115(m, e)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		D = s
		S = aS
		E = 2
		goto d
	}
	aT = e7
	goto am
an:
	A = aT
	goto b
ap:
	m.StepsLeft = b - 1
	Fn4036(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		D = s
		S = aU
		E = 3
		goto d
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bj = 4
	m.StepsLeft = b - 1
	cT = Fn6094(m, e, bj, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		D = s
		S = bX
		E = bj
		goto d
	}
	bk = cT
	goto au
av:
	e8 = *(*float64)(unsafe.Add(a, uint32(bk+12)))
	A = e8
	goto b
w:
	bl = 0
	c7 = m.G1
	if c7 == 2 {
		goto aA
	}
	f = d
	bm = bl
	p = float64(0)
aB:
	de = m.G1
	if de == 2 {
		goto aC
	}
	t = bl
aD:
	dl = m.G1
	if dl != 0 {
		goto aE
	}
	ay = base.B2i32(f == 0)
aF:
	dm = m.G1
	if dm == 0 {
		goto aG
	}
	az = ay
aH:
	do = m.G1
	bp = 0
	if base.B2i32(do == bp)|base.B2i32(t == bp) != 0 {
		goto aI
	}
aJ:
	dq = m.G1
	if dq == 0 {
		goto aK
	}
	bq = az
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
	u = bq
aN:
	dt = m.G1
	if dt == 0 {
		goto aO
	}
aP:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(t == 1) != 0 {
		goto aQ
	}
	aV = p
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	aW = aV
aT:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(t == 2) != 0 {
		goto aU
	}
	aX = aW
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
	aY = aX
aX:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(t == 3) != 0 {
		goto aY
	}
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
	bY = aY
a1:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(t == 4) != 0 {
		goto a2
	}
	bt = f
a3:
	dG = m.G1
	if dG == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = 1
	dQ = m.G1
	if dQ == bu {
		ag = W
		ah = i
		ai = l
		aj = X
		ak = U
		ap = am
		aq = z
		al = bu
		goto g
	}
	aZ = B
	goto x
aA:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	e9 = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	f = dc
	bm = dd
	p = e9
	goto aB
e:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = G
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = f
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = F
	*(*float64)(unsafe.Add(a, uint32(aA)+8)) = T
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	B = float64(0)
	goto c
aC:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	t = dk
	goto aD
aE:
	ay = bm
	goto aF
aG:
	if ay == 0 {
		goto a5
	}
a6:
	bn = 0
	bo = base.B2i32(f&1 == bn)
	if bo == bn {
		goto a7
	}
	az = bo
	goto aH
a5:
	dn = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		bq = dn
		goto aL
	}
	goto a6
a7:
	B = base.F64_convert_i32_s(f >> 1)
	goto c
aI:
	m.StepsLeft = b - 1
	Fn4036(m, f, 16798879)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		F = az
		T = p
		G = 0
		goto e
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ds&31 - 4
	goto aN
aO:
	switch u {
	case 0:
		goto a8
	case 1:
		aY = p
		goto aX
	default:
		bY = p
		goto a1
	case 6:
	case 11:
		aW = p
		goto aT
	}
	goto aP
a8:
	fa = *(*float64)(unsafe.Add(a, uint32(f+12)))
	B = fa
	goto c
aQ:
	m.StepsLeft = b - 1
	fb = Fn3300(m, f)
	a = m.M
	b = m.StepsLeft
	br = 1
	dv = m.G1
	if dv == br {
		F = u
		T = p
		G = br
		goto e
	}
	aV = fb
	goto aR
aS:
	B = aV
	goto c
aU:
	m.StepsLeft = b - 1
	fc = Fn6115(m, f)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		F = u
		T = aW
		G = 2
		goto e
	}
	aX = fc
	goto aV
aW:
	B = aX
	goto c
aY:
	m.StepsLeft = b - 1
	Fn4036(m, f, 16798879)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		F = u
		T = aY
		G = 3
		goto e
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	bs = 4
	m.StepsLeft = b - 1
	dE = Fn6094(m, f, bs, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		F = u
		T = bY
		G = bs
		goto e
	}
	bt = dE
	goto a3
a4:
	fd = *(*float64)(unsafe.Add(a, uint32(bt+12)))
	B = fd
	goto c
y:
	m.StepsLeft = b
	return base.F64_eq(am, aZ)
z:
	aC = 6
	Y = base.B2i32(c == d)
	goto A
B:
	if Y != 0 {
		k = aC
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	Z = dU & 32
	goto C
D:
	if Z != 0 {
		x = Z
		K = i
		L = l
		goto f
	}
	H = 0
	if c == H {
		k = H
		goto a
	}
	if i == 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(c+4)))
		dW = *(*int32)(unsafe.Add(a, _consts[28]))
		j = H
		w = base.B2i32(bw != dW)
		I = bw
		goto E
	}
	bv = 0
	if v|base.B2i32(l == bv) == bv {
		x = H
		K = i
		L = l
		goto f
	}
	k = H
	goto a
F:
	if w != 0 {
		bG = w
		aL = I
		goto K
	}
	if v != 0 {
		x = j
		K = w
		L = I
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if dY&31 != 5 {
		x = j
		K = w
		L = I
		goto f
	}
	bx = 12
	aD = *(*int32)(unsafe.Add(a, uint32(c+bx)))
	by = *(*int32)(unsafe.Add(a, uint32(d+bx)))
	dZ = base.B2i32(aD != by)
	if aD != by {
		k = j
		goto a
	}
	aE = dZ
	J = aD
	goto G
H:
	m.StepsLeft = b - 1
	d1 = Fn7639(m, c, d)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		ag = j
		ah = aE
		ai = J
		aj = v
		ak = Y
		ap = an
		aq = ao
		al = 2
		goto g
	}
	aF = d1
	goto I
J:
	if aF == 0 {
		k = j
		goto a
	}
	bz = c + 16
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d4&32 != 0 {
		goto a9
	}
	aG = bz
ba:
	bA = d + 16
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d6&32 != 0 {
		goto bb
	}
	aH = bA
bc:
	if aH == aG {
		k = 6
		goto a
	}
	if J != 0 {
		goto bd
	}
be:
	bE = 0
bf:
	if bE != 0 {
		goto bg
	}
	bF = 6
bh:
	m.StepsLeft = b
	return bF
a9:
	d5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	aG = d5
	goto ba
bb:
	d7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	aH = d7
	goto bc
bd:
	aI = aG
	aJ = aH
	bB = J
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bC = d8 - d9
	if bC != 0 {
		bE = bC
		goto bf
	}
	aK = 1
	bD = bB - aK
	if bD != 0 {
		aI = aI + aK
		aJ = aJ + aK
		bB = bD
		goto bi
	}
	goto be
bg:
	bF = 0
	goto bh
L:
	eb = *(*int32)(unsafe.Add(a, _consts[75]))
	if aL == eb {
		k = j
		goto a
	}
	goto M
N:
	aa = 0
	ed = m.G1
	if ed == 2 {
		goto bj
	}
	y = c
	ab = d
	bH = aa
	bI = aa
	bJ = aa
bk:
	en = m.G1
	if en == 2 {
		goto bl
	}
	aM = aa
bm:
	eu = m.G1
	if eu == 0 {
		goto bn
	}
	O = bH
	ac = bI
	ad = bJ
bo:
	ew = m.G1
	bL = 0
	if base.B2i32(ew == bL)|base.B2i32(aM == bL) != 0 {
		goto bp
	}
	P = ac
bq:
	ez = m.G1
	if ez != 0 {
		goto br
	}
	aN = base.B2i32(P == 0)
bs:
	eA = m.G1
	if eA == 0 {
		goto bt
	}
	bN = P
bu:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aM == 1) != 0 {
		goto bv
	}
	aQ = y
bw:
	eG = m.G1
	if eG != 0 {
		goto bx
	}
	if aQ&-3 != 0 {
		goto by
	}
	bO = 0
bz:
	bP = bO
bA:
	bQ = bP
bB:
	eH = m.G1
	if eH == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eR = m.G1
	if eR == 1 {
		ag = x
		ah = K
		ai = L
		aj = v
		ak = Y
		ap = an
		aq = ao
		al = 3
		goto g
	}
	bV = bU
	goto O
bj:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 20
	eh = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	ej = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(N)+12))
	el = *(*int32)(unsafe.Add(a, uint32(N)+16))
	em = *(*int32)(unsafe.Add(a, uint32(N)+4))
	y = ei
	ab = em
	bH = ej
	bI = ek
	bJ = el
	goto bk
l:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bT
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bS
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	bU = 0
	goto k
bl:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aM = et
	goto bm
bn:
	ev = m.G0
	n = ev - 32
	m.G0 = n
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bK
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 303130
	O = n
	ac = bK
	ad = n + 8
	goto bo
bp:
	m.StepsLeft = b - 1
	ex = Fn8624(m, ac, y, 140, ad)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bR = ac
		bS = ad
		bT = 0
		goto l
	}
	P = ex
	goto bq
br:
	aN = ad
	goto bs
bt:
	if aN != 0 {
		af = P
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if aO == 0 {
		af = aO
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if eB&15 != 1 {
		af = ae
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if eC != 3406 {
		af = ae
		goto h
	}
	if y == ab {
		goto bD
	}
	bM = 0
bE:
	bQ = bM
	goto bB
h:
	*(*int32)(unsafe.Add(a, uint32(O))) = ab
	bN = af
	goto bu
bD:
	bM = 6
	goto bE
bv:
	aP = 1
	m.StepsLeft = b - 1
	eE = Fn8625(m, y, 140, aP, O)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == aP {
		bR = bN
		bS = aN
		bT = aP
		goto l
	}
	aQ = eE
	goto bw
bx:
	bP = aQ
	goto bA
by:
	bO = 6
	goto bz
bC:
	m.G0 = O + 32
	bU = bQ
	goto k
P:
	m.StepsLeft = b
	return k
}
func Fn3580(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a6, a7, a8, a9, ba, w, bb, bc, bd, be, c, am, x, an, bf int32
	var bg, bh, bi, bj, bk, bl, f, bm, bn, ao, bo, y, d, bp, z, bq int32
	var ap, l, br, bs, bt, bu, bv, A, bw, bx, by, bz, B, aq, ar, as int32
	var bA, bB, bC, bD, bE, bF, bG, at, bH, bI, U, au, av, aw, ax, ay int32
	var bJ, C, bK, az, D, aA, E, bL, aB, bM, aC, aD, aE, aF, aG, bN int32
	var V, W, bO, aH, bP, bQ, bR, bS, bT, bU, bV, bW, F, bX, bY, bZ int32
	var b0, aI, b1, aJ, G, b2, aK, n, H, b3, o, b4, b5, aL, b6, I int32
	var b7, b8, J, aM, aN, aO, X, Y, b9, ca, K, cb, L, cc, aP, N int32
	var cd, Z, g, aQ, aR, aS, aT, aa, aU, aV, aW, ab, aX, aY, ce, p int32
	var ac, cf, ad, aZ, q, ae, r, cg, ch, ci, af, cj, a0, a1, ck, a2 int32
	var e, s, cl, cm, O, cn, co, ag, cp, a3, cq, t, cr, cs, P, ct int32
	var cu, cv, ah, cw, cx, Q, R, cy, cz, cA, ai, u, cB, a4, S, cC int32
	var cD, aj, ak, a5, al, cE, cF, cG, h, i, j, k, cH, cI, cJ, cK int32
	var cL, cM, T, cN, cO, cP int32
	v = 0
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	c = l0
	am = v
	x = v
	an = v
l:
	bf = m.G1
	if bf == 2 {
		goto m
	}
	f = v
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	y = am
	d = an
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	z = y
r:
	bq = m.G1
	ap = 0
	if base.B2i32(bq == ap)|base.B2i32(f == ap) != 0 {
		goto s
	}
t:
	aI = z
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	G = aI
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	n = G
	H = x
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	o = H
A:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	I = n
C:
	b7 = m.G1
	if b7 == 0 {
		goto D
	}
	aN = I
	aO = o
E:
	X = aN
	Y = aO
e:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	ae = X
	r = Y
G:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	af = ae
I:
	cj = m.G1
	if cj == 0 {
		e = af
		s = r
		goto b
	}
	a0 = af
	a1 = r
J:
	ck = m.G1
	if ck != 0 {
		goto K
	}
	a2 = -1
L:
	e = a2
	s = a1
b:
	cl = m.G1
	if cl == 0 {
		goto M
	}
	t = s
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	P = c
P:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
R:
	cv = m.G1
	if cv == 0 {
		goto S
	}
	ah = P
T:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	Q = ah
	R = e
V:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
X:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	ai = Q
	u = R
Z:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	a5 = u
	al = t
ab:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	cG = m.G1
	if cG == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bb
	am = be
	x = bc
	an = bd
	goto l
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = k
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = d
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	m.StepsLeft = b
	return
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto n
o:
	bn = m.G0
	ao = bn - 32
	m.G0 = ao
	bo = *(*int32)(unsafe.Add(a, _consts[33]))
	y = bo
	d = ao
	goto p
q:
	if y != 0 {
		aI = y
		goto u
	}
	z = d + 24
	goto r
s:
	l = 0
	br = m.G1
	if br == 2 {
		goto ag
	}
	B = z
	aq = l
	ar = l
	as = l
ah:
	bA = m.G1
	if bA == 2 {
		goto ai
	}
	at = l
aj:
	bH = m.G1
	if bH == 0 {
		goto ak
	}
	az = l
	D = aq
	aA = ar
	E = as
al:
	bL = m.G1
	if bL == 0 {
		goto am
	}
	W = aA
an:
	bO = m.G1
	aH = 0
	if base.B2i32(bO == aH)|base.B2i32(at == aH) != 0 {
		goto ao
	}
f:
	bQ = m.G1
	if bQ == 0 {
		goto ap
	}
g:
	b0 = m.G1
	if b0 == 1 {
		h = c
		i = z
		j = x
		k = 0
		goto a
	}
	goto t
ag:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bw
	aq = bz
	ar = bx
	as = by
	goto ah
aq:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	goto g
ai:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	at = bG
	goto aj
ak:
	bI = m.G0
	U = bI - 16
	m.G0 = U
	au = *(*int32)(unsafe.Add(a, _consts[32]))
	av = *(*int32)(unsafe.Add(a, _consts[33]))
	if av != 0 {
		C = av
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if ay == ax {
		C = ax
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	C = bJ
h:
	bK = *(*int32)(unsafe.Add(a, uint32(au+44)))
	az = base.B2i32(C != bK)
	D = U
	aA = C
	E = au
	goto al
am:
	if az == 0 {
		goto ar
	}
	aD = *(*int32)(unsafe.Add(a, _consts[33]))
	if aD != 0 {
		V = aD
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if aG == aF {
		V = aF
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	V = bN
i:
	W = V
	goto an
ar:
	aB = E + 48
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	goto f
ao:
	m.StepsLeft = b - 1
	Fn9086(m, W, E, B)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto aq
	}
	goto f
ap:
	m.G0 = D + 16
	goto g
v:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ
	G = base.B2i32(c == aJ)
	goto w
x:
	if G != 0 {
		a0 = G
		a1 = x
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, _consts[76]))
	n = aK
	H = base.B2i32(aK == 0)
	goto y
z:
	if H != 0 {
		X = n
		Y = H
		goto e
	}
	o = d + 28
	goto A
B:
	m.StepsLeft = b - 1
	b5 = Fn7464(m, n, c, o)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b6 = m.G1
	if b6 == aL {
		h = c
		i = n
		j = o
		k = aL
		goto a
	}
	I = b5
	goto C
D:
	b8 = base.B2i32(I == 0)
	if I == 0 {
		X = b8
		Y = o
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = base.B2i32(0 <= J)
	if 0 <= J {
		e = J
		s = aM
		goto b
	}
	aN = J
	aO = aM
	goto E
F:
	if c&3 == 0 {
		g = c
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ca == 0 {
		goto as
	}
	K = c + 1
	if K&3 == 0 {
		g = K
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cb == 0 {
		p = K
		goto d
	}
	L = c + 2
	if L&3 == 0 {
		g = L
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cc == 0 {
		p = L
		goto d
	}
	aP = 3
	N = c + aP
	if N&aP == 0 {
		g = N
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cd == 0 {
		p = N
		goto d
	}
	Z = c + 4
	if Z&3 != 0 {
		p = Z
		goto d
	}
	g = Z
c:
	aQ = g - 5
	aR = g - 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 4
	aT = aQ + aS
	aa = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = aa
		goto at
	}
	aW = aT
	ab = aa
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	aY = aW + aX
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ce != 0 {
		aW = aY
		ab = ab + aX
		goto au
	}
	p = aY
d:
	ac = p - c
av:
	cf = base.B2i32(63 < uint32(ac))
	if 63 < uint32(ac) {
		e = -1
		s = cf
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[40]))
	aZ = ad + 1
	if 256 < aZ {
		goto aw
	}
	q = aZ
ax:
	if q < 0 {
		e = q
		s = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = q
	ae = q
	r = ad
	goto G
as:
	ac = 0
	goto av
aw:
	q = -2
	goto ax
H:
	m.StepsLeft = b - 1
	ch = Fn3577(m, 18713532, r, c, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = c
		i = ae
		j = r
		k = 2
		goto a
	}
	af = ch
	goto I
K:
	a2 = a0
	goto L
M:
	cm = *(*int32)(unsafe.Add(a, _consts[33]))
	if cm == 0 {
		goto ay
	}
az:
	t = e + 3
	goto N
ay:
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	cn = *(*int32)(unsafe.Add(a, uint32(O+184)))
	co = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if cn == co {
	}
	ag = O + 48
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	a3 = cp - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = a3
	*(*int32)(unsafe.Add(a, uint32(d+24))) = a3
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cq == 0 {
		goto aA
	}
aB:
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(O+44))) = 0
	goto aB
O:
	switch t {
	case 0:
		ah = c
		goto T
	case 1:
	default:
		ai = c
		u = e
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	cs = *(*int32)(unsafe.Add(a, _consts[77]))
	P = cs
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16970147, d)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = P
		i = e
		j = t
		k = 3
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = cx
	R = d + 16
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16899670, R)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = Q
		i = R
		j = t
		k = 4
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	a4 = 0
	if u < a4 {
		aj = u
		ak = a4
		goto j
	}
	S = u & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[40]))
	if cC <= S {
		aj = S
		ak = 0
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[41])))
	aj = S
	ak = cD
j:
	a5 = aj
	al = ak
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3578(m, ai, al)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = ai
		i = a5
		j = al
		k = 5
		goto a
	}
	goto ad
ae:
	m.G0 = d + 32
	goto af
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bG, bH, bI, bJ, bK, o, bL, bM, bN, bO, bP, bQ, d, c, g int32
	var aI, aJ, aK, bR, bS, bT, bU, bV, bW, bX, f, bY, bZ, aL, b0, ac int32
	var h, p, b1, w, b2, aM, b3, aN, q, b4, b5, b6, b7, b8, G, b9 int32
	var ca, cb, cc, ad, aO, aP, aQ, cd, ce, cf, cg, ch, ci, cj, ae, ck int32
	var cl, aR, H, af, cm, aS, aT, aU, r, s, aV, ag, I, aW, cn, aX int32
	var co, ah, aY, J, x, ai, aj, y, z, ak, al, cp, aZ, a0, cq, cr int32
	var K, a1, cs, am, ct, L, an, cu, cv, a2, cw, a3, a4, a5, cx, cy int32
	var cz, cA, cB, cC, N, cD, cE, cF, a6, cG, ao, cH, O, cI, a7, cJ int32
	var t, a8, cK, cL, a9, cM, ap, cN, aq, cO, e, cP, cQ, cR, cS, cT int32
	var A, cU, cV, cW, cX, cY, ar, as, ba, bb, bc, cZ, c0, c1, c2, c3 int32
	var c4, c5, at, c6, c7, bd, au, av, c8, be, bf, bg, bh, u, aw, ax int32
	var ay, bi, c9, bj, da, az, bk, P, aA, aB, B, aC, db, bl, bm, dc int32
	var dd, Q, de, R, df, bn, dg, bo, dh, bp, bq, di, dj, dk, dl, dm int32
	var dn, C, do, dp, dq, br, dr, bs, S, D, ds, bt, dt, aD, T, du int32
	var bu, dv, dw, U, V, dx, dy, dz, W, dA, bv, aE, dB, bw, bx, by int32
	var E, bz, dC, bA, dD, bB, X, Y, dE, dF, dG, Z, aa, dH, dI, dJ int32
	var bC, bD, aF, dK, dL, ab, dM, dN, dO, dP, aG, dQ, aH, dR, bE, bF int32
	var dS, dT, dU, i, j, k, l, n, dV, dW, dX, dY, dZ, d0, v, d1 int32
	var d2, d3 int32
	_ = dN
	F = 0
	bG = m.G1
	if bG == 2 {
		goto j
	}
	d = l0
	c = l1
	g = l2
	aI = F
	aJ = F
	aK = F
k:
	bR = m.G1
	if bR == 2 {
		goto l
	}
	f = F
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	ac = aI
	h = aJ
	p = aK
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	w = ac
q:
	b2 = m.G1
	if w != 0 {
		goto r
	}
	aM = 1
s:
	if aM != 0 {
		goto t
	}
	O = w
u:
	cI = m.G1
	a7 = 1
	cJ = m.G1
	if cJ != 0 {
		goto v
	}
	t = base.B2i32(g != a7)
w:
	if t != 0 {
		goto x
	}
	a8 = a7
y:
	if a8 != 0 {
		goto z
	}
	aq = O
A:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	bs = aq
C:
	S = t
	D = bs
e:
	ds = m.G1
	if ds == 0 {
		goto D
	}
	aD = S
	T = D
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	U = aD
	V = h
G:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	W = U
I:
	dA = m.G1
	if dA == 0 {
		goto J
	}
	bw = W
	bx = T
K:
	by = bw
	E = bx
	bz = V
L:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	X = by
	Y = bz
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	Z = X
	aa = E
P:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	bC = Z
R:
	bD = bC
	aF = aa
S:
	dK = m.G1
	if dK == 0 {
		goto T
	}
	ab = bD
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	dP = m.G1
	if dP == 0 {
		goto X
	}
	bE = d
	bF = ab
Y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
b:
	dU = m.G1
	if dU == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	bM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bL
	c = bQ
	g = bM
	aI = bN
	aJ = bO
	aK = bP
	goto k
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = n
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 24
	m.StepsLeft = b
	return
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	f = bX
	goto m
n:
	bZ = m.G0
	aL = bZ - 16
	m.G0 = aL
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	ac = d
	h = base.B2i32(b0&2 == 0)
	p = aL
	goto o
p:
	if h != 0 {
		S = g
		D = ac
		goto e
	}
	w = base.B2i32(g < 2)
	goto q
r:
	aM = b2
	goto s
t:
	b3 = m.G1
	aN = 0
	if base.B2i32(b3 == aN)|base.B2i32(f == aN) != 0 {
		goto ac
	}
	ao = w
ad:
	cH = m.G1
	if cH == 0 {
		S = g
		D = ao
		goto e
	}
	O = ao
	goto u
ac:
	q = 0
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	ad = d
	aO = q
	aP = q
	aQ = q
af:
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	ae = q
ah:
	ck = m.G1
	if ck == 0 {
		goto ai
	}
	r = ad
	s = aO
	aV = q
	ag = aP
	I = aQ
	aW = q
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
	ak = r
	al = s
al:
	cp = m.G1
	aZ = 0
	if base.B2i32(cp == aZ)|base.B2i32(ae == aZ) != 0 {
		goto am
	}
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	K = ak
	a1 = al
ap:
	cs = m.G1
	if cs != 0 {
		goto aq
	}
	am = I + 12
ar:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ae == 1) != 0 {
		goto as
	}
	a2 = K
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		i = d
		j = g
		k = w
		l = h
		n = 0
		goto a
	}
	ao = a6
	goto ad
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ad = b9
	aO = ca
	aP = cc
	aQ = cb
	goto af
g:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a5
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	a6 = 0
	goto f
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ae = cj
	goto ah
ai:
	cl = m.G0
	aR = 16
	H = cl - aR
	m.G0 = H
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ad
	cm = *(*int32)(unsafe.Add(a, uint32(af+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(cm+aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = aT & 2147418113
	r = aS
	s = aU
	aV = base.B2i32(aU == 858980353)
	ag = af
	I = H
	aW = aT
	goto aj
ak:
	if aV != 0 {
		y = r
		z = s
		goto c
	}
	if s == 1145307137 {
		y = r
		z = s
		goto c
	}
	if aW&2 == 0 {
		goto av
	}
	J = r
	x = s
aw:
	if x == 858980353 {
		y = J
		z = x
		goto c
	}
	ai = base.B2i32(x == 1145307137)
	if x == 1145307137 {
		y = J
		z = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J-4)))
	if aj != 0 {
		K = aj
		a1 = ai
		goto ap
	}
	y = aj
	z = ai
c:
	ak = y
	al = z
	goto al
av:
	aX = r
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	ah = co & -4
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aY&2 == 0 {
		aX = ah
		goto ax
	}
	J = ah
	x = aY & 2147418113
	goto aw
am:
	a0 = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, a0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		a3 = ak
		a4 = al
		a5 = a0
		goto g
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	am = a1
	goto ar
as:
	L = 1
	an = 0
	m.StepsLeft = b - 1
	cu = Fn8776(m, ag, K, L, am, an, an, an, L)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == L {
		a3 = K
		a4 = am
		a5 = L
		goto g
	}
	a2 = cu
	goto at
au:
	m.G0 = I + 16
	a6 = a2
	goto f
v:
	t = g
	goto w
x:
	a8 = cI
	goto y
z:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 1) != 0 {
		goto ay
	}
	ap = O
az:
	cN = m.G1
	if cN == 0 {
		S = t
		D = ap
		goto e
	}
	aq = ap
	goto A
ay:
	m.StepsLeft = b - 1
	cL = Fn8777(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cM = m.G1
	if cM == a9 {
		i = d
		j = t
		k = O
		l = h
		n = a9
		goto a
	}
	ap = cL
	goto az
B:
	e = 0
	cP = m.G1
	if cP == 2 {
		goto aA
	}
	ar = e
	as = e
	ba = e
	bb = e
	bc = e
aB:
	cZ = m.G1
	if cZ == 2 {
		goto aC
	}
	at = e
aD:
	c6 = m.G1
	if c6 == 0 {
		goto aE
	}
	bh = e
	u = ba
	aw = bb
	ax = e
	ay = bc
	bi = e
aF:
	c9 = m.G1
	if c9 == 0 {
		goto aG
	}
	aC = u
aH:
	db = m.G1
	bl = 0
	if base.B2i32(db == bl)|base.B2i32(at == bl) != 0 {
		goto aI
	}
aJ:
	dd = m.G1
	if dd == 0 {
		goto aK
	}
	Q = aC
aL:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(at == 1) != 0 {
		goto aM
	}
	bo = Q
aN:
	dh = m.G1
	if dh == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		i = d
		j = t
		k = aq
		l = h
		n = 2
		goto a
	}
	bs = br
	goto C
aA:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ar = cU
	as = cV
	ba = cW
	bb = cY
	bc = cX
	goto aB
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bq
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aw
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	br = 0
	goto h
aC:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	at = c5
	goto aD
aE:
	c7 = m.G0
	bd = 16
	au = c7 - bd
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	c8 = *(*int32)(unsafe.Add(a, uint32(av+8)))
	be = *(*int32)(unsafe.Add(a, uint32(c8+bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf & 2147418113
	bh = base.B2i32(bg == 858980353)
	u = be
	aw = av
	ax = bg
	ay = au
	bi = bf
	goto aF
aG:
	if bh != 0 {
		B = u
		goto d
	}
	if ax == 1145307137 {
		B = u
		goto d
	}
	if bi&2 == 0 {
		goto aP
	}
	P = u
	aA = ax
aQ:
	if aA == 858980353 {
		B = P
		goto d
	}
	if aA == 1145307137 {
		B = P
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if aB != 0 {
		Q = aB
		goto aL
	}
	B = aB
d:
	aC = B
	goto aH
aP:
	bj = u
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	az = da & -4
	bk = *(*int32)(unsafe.Add(a, uint32(az)))
	if bk&2 == 0 {
		bj = az
		goto aR
	}
	P = az
	aA = bk & 2147418113
	goto aQ
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bm)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bp = aC
		bq = bm
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	R = 0
	m.StepsLeft = b - 1
	df = Fn8776(m, aw, Q, ar, as, R, R, R, R)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dg = m.G1
	if dg == bn {
		bp = Q
		bq = bn
		goto i
	}
	bo = df
	goto aN
aO:
	m.G0 = ay + 16
	br = bo
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = D
	bt = c + 4
	dt = *(*int32)(unsafe.Add(a, uint32(bt)))
	aD = base.B2i32(dt != 10)
	T = bt
	goto E
F:
	if aD != 0 {
		dw = *(*int32)(unsafe.Add(a, uint32(c+24)))
		U = p + 12
		V = dw
		goto G
	}
	bu = c + 28
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	by = bu
	E = dv
	bz = h
	goto L
H:
	m.StepsLeft = b - 1
	dy = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, U, T, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = d
		j = U
		k = T
		l = V
		n = 3
		goto a
	}
	W = dy
	goto I
J:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	if bv&1 != 0 {
		goto aS
	}
	aE = W
aT:
	dB = base.B2i32(0 <= aE)
	if 0 <= aE {
		goto b
	}
	bw = dB
	bx = bv
	goto K
aS:
	aE = 0 - W
	goto aT
M:
	if E&4 != 0 {
		goto b
	}
	bA = c + 20
	dD = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dD + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	X = base.B2i32(E&2 == 0)
	Y = bB
	goto N
O:
	if X != 0 {
		bD = X
		aF = E
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = dG
	aa = dF
	goto P
Q:
	m.StepsLeft = b - 1
	dI = Fn3077(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = d
		j = Z
		k = aa
		l = Y
		n = 4
		goto a
	}
	bC = dI
	goto R
T:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = dL
	goto U
V:
	m.StepsLeft = b - 1
	dN = Fn3077(m, ab, d)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		i = d
		j = ab
		k = aF
		l = Y
		n = 5
		goto a
	}
	goto W
X:
	aG = c + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	dR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if dR != aH {
		goto b
	}
	bE = aH
	bF = aG
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3651(m, c)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		i = bE
		j = bF
		k = aF
		l = Y
		n = 6
		goto a
	}
	goto b
aa:
	m.G0 = p + 16
	goto ab
}
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bL, bM, bN, bO, bP, i, bQ, bR, bS, bT, bU, bV, bW, j, d int32
	var aJ, G, aK, H, A, bX, bY, bZ, b0, b1, b2, b3, g, b4, aL, aM int32
	var Y, u, b5, aN, Z, b6, b7, b8, b9, ca, aa, cb, cc, cd, e, ab int32
	var aO, ce, cf, cg, ch, ci, cj, ck, aP, cl, cm, aQ, v, cn, aR, aS int32
	var co, cp, f, cq, cr, cs, ac, aT, ad, aU, aV, aW, aX, aY, w, aZ int32
	var a0, a1, a2, ct, cu, cv, cw, cx, cy, ae, cz, cA, cB, a3, cC, c int32
	var cD, cE, a4, cF, cG, a5, af, cH, ag, a6, ah, a7, cI, I, cJ, ai int32
	var cK, cL, a8, cM, a9, cN, ba, cO, h, J, cP, cQ, cR, cS, cT, cU int32
	var bb, cV, cW, K, aj, cX, cY, cZ, c0, c1, c2, c3, c4, bc, c5, c6 int32
	var bd, c7, c8, c9, da, db, dc, dd, be, de, df, dg, bf, dh, x, di int32
	var dj, L, dk, dl, dm, dn, do, dp, bg, dq, dr, N, ak, ds, dt, du int32
	var dv, dw, dx, dy, dz, bh, dA, dB, bi, dC, dD, dE, dF, dG, dH, dI int32
	var bj, dJ, dK, dL, bk, dM, B, dN, dO, C, D, dP, dQ, dR, dS, dT int32
	var dU, bl, dV, dW, O, al, dX, dY, dZ, d0, d1, d2, d3, d4, bm, d5 int32
	var d6, bn, d7, d8, d9, ea, eb, ec, ed, bo, ee, ef, eg, bp, eh, P int32
	var ei, ej, Q, ek, el, em, en, eo, y, ep, eq, er, es, et, eu, am int32
	var R, an, E, ao, bq, ev, ew, ex, ey, ez, eA, eB, ap, eC, eD, k int32
	var aq, S, ar, F, eE, br, as, eF, bs, bt, eG, eH, at, eI, bu, au int32
	var av, eJ, eK, bv, eL, bw, eM, bx, by, bz, bA, eN, eO, eP, eQ, eR int32
	var eS, z, eT, eU, eV, bB, eW, bC, eX, bD, aw, eY, ax, bE, ay, bF int32
	var eZ, T, e0, az, e1, e2, bG, e3, bH, e4, aA, bI, e5, aB, aC, aD int32
	var e6, e7, aE, e8, e9, fa, fb, fc, fd, U, fe, ff, fg, fh, aF, aG int32
	var aH, aI, fi, fj, fk, fl, fm, fn, fo, fp, bJ, bK, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, V, fz, fA, fB, fC, fD, l, n, o, p, q int32
	var r, s, fE, fF, fG, fH, fI, fJ, t, fK, fL, fM int32
	var W int64
	_ = fq
	X = 0
	bL = m.G1
	if bL == 2 {
		goto m
	}
	j = l0
	d = l1
	aJ = l2
	G = l3
	aK = l4
	H = X
	A = X
n:
	bX = m.G1
	if bX == 2 {
		goto o
	}
	g = X
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	Y = aJ
	u = aK
r:
	b5 = m.G1
	aN = 0
	if base.B2i32(b5 == aN)|base.B2i32(g == aN) != 0 {
		goto s
	}
	c = Y
t:
	cD = m.G1
	if cD == 0 {
		goto u
	}
v:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	h = G
	J = H
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	x = J
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	L = A
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	B = L
F:
	dN = m.G1
	if dN == 0 {
		goto G
	}
	C = j
	D = h
H:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	P = d
J:
	ei = m.G1
	if ei == 0 {
		goto K
	}
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	bC = C
N:
	eX = m.G1
	if eX == 0 {
		goto O
	}
	aB = bC
	aC = c
	aD = D
P:
	e6 = m.G1
	if e6 == 0 {
		goto Q
	}
	aE = aB
R:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
b:
	fD = m.G1
	if fD == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 28
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bQ
	d = bW
	aJ = bR
	G = bS
	aK = bT
	H = bU
	A = bV
	goto n
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = s
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 28
	m.StepsLeft = b
	return 0
o:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g = b3
	goto p
q:
	aL = m.G0
	aM = aL - 16
	m.G0 = aM
	Y = aL
	u = aM
	goto r
s:
	Z = 0
	b6 = m.G1
	if b6 == 2 {
		goto U
	}
	e = 5
	ab = Z
	aO = Z
V:
	ce = m.G1
	if ce == 2 {
		goto W
	}
	aP = Z
X:
	cl = m.G1
	if cl == 0 {
		goto Y
	}
	v = aO
Z:
	cn = m.G1
	aR = 0
	if base.B2i32(cn == aR)|base.B2i32(aP == aR) != 0 {
		goto aa
	}
	f = ab
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cC = m.G1
	if cC == 1 {
		l = j
		n = d
		o = Y
		p = G
		q = H
		r = A
		s = 0
		goto a
	}
	c = a3
	goto t
U:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e = cb
	ab = cd
	aO = cc
	goto V
ad:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aS
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = e
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = v
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	a3 = 0
	goto c
W:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aP = ck
	goto X
Y:
	cm = m.G0
	aQ = cm - 16
	m.G0 = aQ
	v = aQ
	goto Z
aa:
	aS = 0
	m.StepsLeft = b - 1
	co = Fn3063(m, aS, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto ad
	}
	f = co
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cr&32 != 0 {
		goto ae
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ac = cs
af:
	if e == 0 {
		goto d
	}
	aT = e & 7
	if aT == 0 {
		goto ag
	}
	ad = ac
	aU = aT
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	aV = ad + 4
	aW = aU - 1
	if aW != 0 {
		ad = aV
		aU = aW
		goto ah
	}
	aX = aV
	aY = e & -8
ai:
	if uint32(e) < 8 {
		goto d
	}
	w = aX
	aZ = aY
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(w))) = W
	*(*int64)(unsafe.Add(a, uint32(w+24))) = W
	*(*int64)(unsafe.Add(a, uint32(w+16))) = W
	a0 = 8
	*(*int64)(unsafe.Add(a, uint32(w+a0))) = W
	a1 = aZ - a0
	if a1 != 0 {
		w = w + 32
		aZ = a1
		goto aj
	}
d:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2&8192 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e
al:
	m.G0 = v + 16
	a3 = f
	goto c
ae:
	ac = f + 12
	goto af
ag:
	aX = ac
	aY = e
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(f))) = a2&-4161537 | e<<15
	goto al
u:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	goto v
w:
	m.StepsLeft = b - 1
	Fn3095(m, c, 4)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cF = m.G1
	if cF == a4 {
		l = j
		n = d
		o = c
		p = G
		q = H
		r = A
		s = a4
		goto a
	}
	goto x
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&2048 != 0 {
		goto am
	}
	af = 0
	cH = m.G0
	ag = cH - 16
	m.G0 = ag
	a6 = *(*int32)(unsafe.Add(a, _consts[33]))
	if a6 == af {
		goto an
	}
	I = a6
ao:
	if I != 0 {
		goto ap
	}
aq:
	ai = I
e:
	m.StepsLeft = b - 1
	cK = Fn4448(m, ai)
	a = m.M
	b = m.StepsLeft
	a8 = cK
ar:
	m.StepsLeft = b - 1
	Fn4543(m, a8, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + 16
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = cM
as:
	if a9&8192 != 0 {
		goto at
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ba = cN
au:
	cO = *(*int32)(unsafe.Add(a, _consts[78]))
	h = ba
	J = cO
	goto z
am:
	a9 = a5
	goto as
av:
	cL = *(*int32)(unsafe.Add(a, uint32(I+328)))
	a8 = cL
	goto ar
an:
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	if ah == 0 {
		ai = af
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if a7 == 0 {
		ai = af
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	I = cI
	goto ao
ap:
	cJ = *(*int32)(unsafe.Add(a, _consts[34]))
	if cJ == 0 {
		goto av
	}
	goto aq
at:
	ba = c + 12
	goto au
A:
	cQ = m.G1
	if cQ == 2 {
		goto aw
	}
	K = d
	aj = J
ax:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto ay
	}
	bc = 0
az:
	if base.B2i32(cX == 0)|base.B2i32(bc == 0) != 0 {
		goto aA
	}
	bd = K
aB:
	c7 = m.G1
	if c7 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dh = m.G1
	if dh == 1 {
		l = j
		n = d
		o = c
		p = h
		q = J
		r = A
		s = 2
		goto a
	}
	x = bf
	goto B
aw:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bb)))
	cW = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	K = cV
	aj = cW
	goto ax
aD:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = K
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aj
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	bf = 0
	goto f
ay:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bc = c4
	goto az
aA:
	m.StepsLeft = b - 1
	c5 = Fn8485(m, K, aj, 2)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aD
	}
	bd = c5
	goto aB
aC:
	bf = bd
	goto f
C:
	dj = *(*int32)(unsafe.Add(a, _consts[79]))
	L = dj
	goto D
E:
	dl = m.G1
	if dl == 2 {
		goto aE
	}
	N = d
	ak = L
aF:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	bh = 0
aH:
	if base.B2i32(ds == 0)|base.B2i32(bh == 0) != 0 {
		goto aI
	}
	bi = N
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
		l = j
		n = d
		o = c
		p = h
		q = x
		r = L
		s = 3
		goto a
	}
	B = bk
	goto F
aE:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	N = dq
	ak = dr
	goto aF
aL:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = N
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ak
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	bk = 0
	goto g
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bh = dz
	goto aH
aI:
	m.StepsLeft = b - 1
	dA = Fn8485(m, N, ak, 2)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aL
	}
	bi = dA
	goto aJ
aK:
	bk = bi
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int64)(unsafe.Add(a, uint32(h+4))) = 8589934602
	dO = *(*int32)(unsafe.Add(a, _consts[80]))
	C = h + 16
	D = dO
	goto H
I:
	dQ = m.G1
	if dQ == 2 {
		goto aM
	}
	O = d
	al = D
aN:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto aO
	}
	bm = 0
aP:
	if base.B2i32(dX == 0)|base.B2i32(bm == 0) != 0 {
		goto aQ
	}
	bn = O
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		l = C
		n = d
		o = c
		p = D
		q = x
		r = B
		s = 4
		goto a
	}
	P = bp
	goto J
aM:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	dW = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	O = dV
	al = dW
	goto aN
aT:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = O
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = al
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	bp = 0
	goto h
aO:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bm = d4
	goto aP
aQ:
	m.StepsLeft = b - 1
	d5 = Fn8485(m, O, al, 2)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aT
	}
	bn = d5
	goto aR
aS:
	bp = bn
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(C))) = base.B2i32(P&-3 != 0)
	goto L
M:
	Q = 0
	ek = m.G1
	if ek == 2 {
		goto aU
	}
	am = x
	R = 3169
	an = Q
	E = 2053
	ao = c
	bq = Q
aV:
	ev = m.G1
	if ev == 2 {
		goto aW
	}
	ap = Q
aX:
	eC = m.G1
	if eC == 0 {
		goto aY
	}
	S = am
	ar = an
	F = bq
aZ:
	eE = m.G1
	if S != 0 {
		goto a0
	}
	br = 1
a1:
	as = 0
	eF = m.G1
	if base.B2i32(eF == as)|base.B2i32(ap == as) != 0 {
		goto a2
	}
	bs = as
a3:
	if bs != 0 {
		goto a4
	}
	at = ar
a5:
	eI = m.G1
	if eI == 0 {
		goto a6
	}
	au = S
	av = R
a7:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ap == 1) != 0 {
		goto a8
	}
	bw = E
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		l = C
		n = P
		o = c
		p = D
		q = x
		r = B
		s = 5
		goto a
	}
	bC = bB
	goto N
aU:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	er = *(*int32)(unsafe.Add(a, uint32(y)+8))
	es = *(*int32)(unsafe.Add(a, uint32(y)+12))
	et = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+20))
	am = ep
	R = eq
	an = er
	E = es
	ao = et
	bq = eu
	goto aV
j:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bA
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = F
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	bB = 0
	goto i
aW:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	ap = eB
	goto aX
aY:
	eD = m.G0
	k = eD - 32
	m.G0 = k
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	S = base.B2i32(E == aq)
	ar = aq
	F = k
	goto aZ
a0:
	br = eE
	goto a1
a2:
	bs = br
	goto a3
a4:
	bt = 0
	m.StepsLeft = b - 1
	eG = Fn6413(m, E, ao, bt, -1)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bx = S
		by = R
		bz = ar
		bA = bt
		goto j
	}
	at = eG
	goto a5
a6:
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bu
	au = F + 8
	av = bu
	goto a7
a8:
	m.StepsLeft = b - 1
	eK = Fn8784(m, 4743, au, at, av)
	a = m.M
	b = m.StepsLeft
	bv = 1
	eL = m.G1
	if eL == bv {
		bx = au
		by = av
		bz = at
		bA = bv
		goto j
	}
	bw = eK
	goto a9
ba:
	m.G0 = F + 32
	bB = bw
	goto i
O:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&2048 != 0 {
		goto bb
	}
	aw = 0
	eY = m.G0
	ax = eY - 16
	m.G0 = ax
	bE = *(*int32)(unsafe.Add(a, _consts[33]))
	if bE == aw {
		goto bc
	}
	T = bE
bd:
	if T != 0 {
		goto be
	}
bf:
	az = T
k:
	m.StepsLeft = b - 1
	e1 = Fn4448(m, az)
	a = m.M
	b = m.StepsLeft
	bG = e1
bg:
	m.StepsLeft = b - 1
	Fn4543(m, bG, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + 16
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = e3
bh:
	if bH&8192 != 0 {
		goto bi
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = e4
bj:
	bI = aA + 8
	e5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	aB = base.B2i32(e5 == 2)
	aC = aA
	aD = bI
	goto P
bb:
	bH = bD
	goto bh
bk:
	e2 = *(*int32)(unsafe.Add(a, uint32(T+328)))
	bG = e2
	goto bg
bc:
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	if ay == 0 {
		az = aw
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bF == 0 {
		az = aw
		goto k
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	T = eZ
	goto bd
be:
	e0 = *(*int32)(unsafe.Add(a, _consts[34]))
	if e0 == 0 {
		goto bk
	}
	goto bf
bi:
	aA = c + 12
	goto bj
Q:
	if aB != 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aE = e7
	goto R
S:
	e9 = m.G1
	if e9 == 2 {
		goto bl
	}
	aF = aE
	aG = 136
	aH = 1
	aI = aD
bm:
	fi = m.G1
	fj = m.G1
	if fj == 2 {
		goto bn
	}
	bJ = 0
bo:
	if base.B2i32(fi == 0)|base.B2i32(bJ == 0) != 0 {
		goto bp
	}
bq:
	fs = m.G1
	if fs == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fC = m.G1
	if fC == 1 {
		l = aE
		n = P
		o = aC
		p = aD
		q = x
		r = B
		s = 6
		goto a
	}
	goto b
bl:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(U)))
	ff = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aF = fe
	aG = ff
	aH = fg
	aI = fh
	goto bm
br:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aI
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	goto l
bn:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bJ = fp
	goto bo
bp:
	bK = 1
	m.StepsLeft = b - 1
	fq = Fn8649(m, aF, aG, aH, aI, bK)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == bK {
		goto br
	}
	goto bq
T:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	m.G0 = u + 16
	m.StepsLeft = b
	return 2
}
func Fn3778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b4, b5, b6, b7, b8, c, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, f, t, r, bj, bk, bl, bm, bn, bo, bp, bq, ck, cl, cm int32
	var cn, co, cp, cq, u, cr, br, cs, ct, bs, bt, ao, h, ap, cu, aq int32
	var ar, v, bu, bv, as, at, cv, bw, i, s, E, cw, bx, by, bz, cx int32
	var j, w, k, F, cy, bA, au, G, cz, bB, av, cA, cB, cC, cD, cE int32
	var H, cF, cG, cH, cI, x, I, aw, ax, cJ, cK, cL, cM, cN, cO, cP int32
	var J, cQ, bC, cR, cS, l, cT, K, cU, bD, bE, ay, cV, cW, bF, cX int32
	var az, cY, aA, cZ, c0, c1, aB, aC, aD, aE, c2, c3, c4, c5, c6, c7 int32
	var L, c8, c9, da, aF, db, aG, bG, dc, N, aH, dd, aI, de, df, dg int32
	var dh, di, O, dj, dk, dl, dm, y, P, aJ, aK, dn, do, dp, dq, dr int32
	var ds, dt, Q, du, bH, dv, dw, n, dx, R, dy, bI, bJ, aL, dz, dA int32
	var bK, dB, aM, dC, aN, dD, dE, dF, aO, aP, aQ, aR, dG, dH, dI, dJ int32
	var dK, dL, S, dM, dN, dO, aS, bL, dP, aT, dQ, bM, aU, T, bN, dR int32
	var bO, o, bP, bQ, bR, U, dS, bS, dT, g, z, A, dU, bT, dV, aV int32
	var dW, dX, dY, dZ, d0, V, d1, d2, d3, d4, B, W, aW, aX, d5, d6 int32
	var d7, d8, d9, ea, eb, X, ec, bU, ed, ee, p, ef, Y, eg, bV, bW int32
	var aY, eh, ei, bX, ej, aZ, ek, a0, el, em, en, a1, a2, a3, a4, eo int32
	var ep, eq, er, es, et, Z, eu, ev, ew, a5, ex, a6, ey, aa, ab, ez int32
	var a7, eA, eB, eC, eD, eE, ac, eF, eG, eH, eI, C, ad, a8, a9, eJ int32
	var eK, eL, eM, eN, eO, eP, ae, eQ, bY, eR, eS, q, eT, af, eU, bZ int32
	var b0, ba, eV, eW, b1, eX, bb, eY, bc, eZ, e0, e1, bd, be, bf, bg int32
	var e2, e3, e4, e5, e6, e7, ag, e8, e9, fa, bh, fb, b2, fc, ah, fd int32
	var bi, fe, D, ff, b3, ai, aj, ak, al, am, an, fg, fh, fi, fj, fk int32
	var fl, d, fm, fn, fo int32
	var fp int64
	e = 0
	b4 = m.G1
	if b4 == 2 {
		goto m
	}
	f = l0
	t = l1
	r = l2
	bj = e
	bk = e
	bl = e
	bm = e
	bn = e
	bo = e
	bp = e
	bq = e
n:
	ck = m.G1
	if ck == 2 {
		goto o
	}
	u = e
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	bt = bj
	ao = bk
	h = bn
	ap = bq
r:
	cu = m.G1
	if cu == 0 {
		goto s
	}
	aq = bo
t:
	ar = t
	v = bt
	bu = ao
	bv = bl
	as = bm
	at = bp
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto v
	}
	i = ar
	s = bu
	E = bv
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	j = v
	w = E
	k = as
	F = at
y:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	G = F
A:
	cz = m.G1
	bB = 0
	if base.B2i32(cz == bB)|base.B2i32(u == bB) != 0 {
		goto B
	}
	aG = j
C:
	bG = 0
	dc = m.G1
	if dc == bG {
		aU = G
		T = base.B2i32(bG < aG)
		goto l
	}
	N = aG
	aH = G
D:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(u == 1) != 0 {
		goto E
	}
	aT = N
F:
	dQ = m.G1
	if dQ != 0 {
		goto G
	}
	bM = int32(uint32(aT) >> 31)
H:
	aU = aH
	T = bM
l:
	if T != 0 {
		goto I
	}
	bN = i
J:
	dR = m.G1
	if dR != 0 {
		goto K
	}
	bO = bN
L:
	o = bO
	bP = T
	bQ = w
	bR = k
	U = aU
M:
	dS = m.G1
	if dS == 0 {
		goto N
	}
	g = bP
	z = bQ
	A = bR
O:
	dU = m.G1
	if dU|A == 0 {
		goto P
	}
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(u == 2) != 0 {
		goto Q
	}
	a6 = g
R:
	ey = m.G1
	if ey == 0 {
		goto S
	}
	aa = a6
	ab = A
T:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(u == 3) != 0 {
		goto U
	}
	b2 = aa
V:
	fc = m.G1
	if fc == 0 {
		goto W
	}
	ah = ab
c:
	fd = m.G1
	if fd == 0 {
		goto X
	}
Y:
	D = o
a:
	ff = m.G1
	if ff == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b
	return
m:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 44
	b8 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = b9
	t = cj
	r = ca
	bj = cb
	bk = cc
	bl = cd
	bm = ce
	bn = cf
	bo = cg
	bp = ch
	bq = ci
	goto n
b:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = an
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 44
	m.StepsLeft = b
	return
o:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	u = cq
	goto p
q:
	br = t<<3 + f
	cs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = t << 1
	bt = bs
	ao = base.B2i32(uint32(r) <= uint32(bs))
	h = ct
	ap = cs
	goto r
s:
	if ao != 0 {
		D = t
		goto a
	}
	aq = h & 1
	goto t
v:
	bw = v | 1
	i = bw
	s = ar
	E = base.B2i32(uint32(r) <= uint32(bw))
	goto w
x:
	if E != 0 {
		o = i
		bP = v
		bQ = E
		bR = as
		U = at
		goto M
	}
	bx = 3
	by = *(*int32)(unsafe.Add(a, uint32(i<<(uint(bx)%32)+f)))
	bz = v + 2
	cx = *(*int32)(unsafe.Add(a, uint32(bz<<(uint(bx)%32)+f)))
	j = cx
	w = bz
	k = by
	F = base.B2i32(by&1 == 0)
	goto y
z:
	if F != 0 {
		N = j
		aH = F
		goto D
	}
	bA = 0
	au = base.B2i32(j&1 == bA)
	if au == bA {
		aU = au
		T = base.B2i32(k < j)
		goto l
	}
	G = au
	goto A
B:
	av = 0
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	x = j
	I = k
	aw = av
	ax = av
ac:
	cJ = m.G1
	if cJ == 2 {
		goto ad
	}
	J = av
ae:
	cQ = m.G1
	bC = 0
	if base.B2i32(cQ == bC)|base.B2i32(J == bC) != 0 {
		goto af
	}
	l = aw
ag:
	cT = m.G1
	if cT != 0 {
		goto ah
	}
	K = base.B2i32(l == 2)
ai:
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	ay = x
ak:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(J == 1) != 0 {
		goto al
	}
	az = ay
am:
	cY = m.G1
	if cY == 0 {
		goto an
	}
	aA = az
ao:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(J == 2) != 0 {
		goto ap
	}
aq:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	db = m.G1
	if db == 1 {
		ai = i
		aj = j
		ak = w
		al = k
		am = G
		an = 0
		goto b
	}
	aG = aF
	goto C
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	cG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	x = cF
	I = cI
	aw = cG
	ax = cH
	goto ac
e:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aE
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aD
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aF = 0
	goto d
ad:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	J = cP
	goto ae
af:
	m.StepsLeft = b - 1
	cR = Fn5900(m, x, I)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aB = x
		aC = aw
		aD = ax
		aE = 0
		goto e
	}
	l = cR
	goto ag
ah:
	K = ax
	goto ai
aj:
	if K != 0 {
		aA = x
		goto ao
	}
	bD = 0
	bE = base.B2i32(l&1 == bD)
	if bE != bD {
		ay = bE
		goto ak
	}
	aF = l >> 1
	goto d
al:
	m.StepsLeft = b - 1
	cW = Fn5901(m, l)
	a = m.M
	b = m.StepsLeft
	bF = 1
	cX = m.G1
	if cX == bF {
		aB = ay
		aC = l
		aD = K
		aE = bF
		goto e
	}
	az = cW
	goto am
an:
	aF = az
	goto d
ap:
	m.StepsLeft = b - 1
	Fn3479(m, aA, I, 16850235)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		aB = aA
		aC = l
		aD = K
		aE = 2
		goto e
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aI = 0
	de = m.G1
	if de == 2 {
		goto as
	}
	y = k
	P = N
	aJ = aI
	aK = aI
at:
	dn = m.G1
	if dn == 2 {
		goto au
	}
	Q = aI
av:
	du = m.G1
	bH = 0
	if base.B2i32(du == bH)|base.B2i32(Q == bH) != 0 {
		goto aw
	}
	n = aJ
ax:
	dx = m.G1
	if dx != 0 {
		goto ay
	}
	R = base.B2i32(n == 2)
az:
	dy = m.G1
	if dy == 0 {
		goto aA
	}
	aL = y
aB:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(Q == 1) != 0 {
		goto aC
	}
	aM = aL
aD:
	dC = m.G1
	if dC == 0 {
		goto aE
	}
	aN = aM
aF:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(Q == 2) != 0 {
		goto aG
	}
aH:
	dF = m.G1
	if dF == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bL = 1
	dP = m.G1
	if dP == bL {
		ai = i
		aj = N
		ak = w
		al = k
		am = aH
		an = bL
		goto b
	}
	aT = aS
	goto F
as:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(O)))
	dk = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	y = dj
	P = dm
	aJ = dk
	aK = dl
	goto at
g:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aR
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aQ
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	aS = 0
	goto f
au:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	Q = dt
	goto av
aw:
	m.StepsLeft = b - 1
	dv = Fn5900(m, y, P)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aO = y
		aP = aJ
		aQ = aK
		aR = 0
		goto g
	}
	n = dv
	goto ax
ay:
	R = aK
	goto az
aA:
	if R != 0 {
		aN = y
		goto aF
	}
	bI = 0
	bJ = base.B2i32(n&1 == bI)
	if bJ != bI {
		aL = bJ
		goto aB
	}
	aS = n >> 1
	goto f
aC:
	m.StepsLeft = b - 1
	dA = Fn5901(m, n)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dB = m.G1
	if dB == bK {
		aO = aL
		aP = n
		aQ = R
		aR = bK
		goto g
	}
	aM = dA
	goto aD
aE:
	aS = aM
	goto f
aG:
	m.StepsLeft = b - 1
	Fn3479(m, aN, P, 16850235)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		aO = aN
		aP = n
		aQ = R
		aR = 2
		goto g
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bM = aT
	goto H
I:
	bN = w
	goto J
K:
	bO = i
	goto L
N:
	bS = o<<3 + f
	dT = *(*int32)(unsafe.Add(a, uint32(bS)))
	g = dT
	z = bS
	A = base.B2i32(aq == 0)
	goto O
P:
	bT = base.B2i32(g&1 == 0)
	if g&1 == 0 {
		aa = g
		ab = bT
		goto T
	}
	if h < g {
		ah = bT
		goto c
	}
	D = s
	goto a
Q:
	aV = 0
	dW = m.G1
	if dW == 2 {
		goto aJ
	}
	B = h
	W = g
	aW = aV
	aX = aV
aK:
	d5 = m.G1
	if d5 == 2 {
		goto aL
	}
	X = aV
aM:
	ec = m.G1
	bU = 0
	if base.B2i32(ec == bU)|base.B2i32(X == bU) != 0 {
		goto aN
	}
	p = aW
aO:
	ef = m.G1
	if ef != 0 {
		goto aP
	}
	Y = base.B2i32(p == 2)
aQ:
	eg = m.G1
	if eg == 0 {
		goto aR
	}
	aY = B
aS:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(X == 1) != 0 {
		goto aT
	}
	aZ = aY
aU:
	ek = m.G1
	if ek == 0 {
		goto aV
	}
	a0 = aZ
aW:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(X == 2) != 0 {
		goto aX
	}
aY:
	en = m.G1
	if en == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ex = m.G1
	if ex == 1 {
		ai = o
		aj = g
		ak = z
		al = A
		am = U
		an = 2
		goto b
	}
	a6 = a5
	goto R
aJ:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(V)))
	d2 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	B = d1
	W = d4
	aW = d2
	aX = d3
	goto aK
i:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = a4
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a3
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	a5 = 0
	goto h
aL:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	X = eb
	goto aM
aN:
	m.StepsLeft = b - 1
	ed = Fn5900(m, B, W)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		a1 = B
		a2 = aW
		a3 = aX
		a4 = 0
		goto i
	}
	p = ed
	goto aO
aP:
	Y = aX
	goto aQ
aR:
	if Y != 0 {
		a0 = B
		goto aW
	}
	bV = 0
	bW = base.B2i32(p&1 == bV)
	if bW != bV {
		aY = bW
		goto aS
	}
	a5 = p >> 1
	goto h
aT:
	m.StepsLeft = b - 1
	ei = Fn5901(m, p)
	a = m.M
	b = m.StepsLeft
	bX = 1
	ej = m.G1
	if ej == bX {
		a1 = aY
		a2 = p
		a3 = Y
		a4 = bX
		goto i
	}
	aZ = ei
	goto aU
aV:
	a5 = aZ
	goto h
aX:
	m.StepsLeft = b - 1
	Fn3479(m, a0, W, 16850235)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		a1 = a0
		a2 = p
		a3 = Y
		a4 = 2
		goto i
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if a6 < 0 {
		ah = A
		goto c
	}
	D = s
	goto a
U:
	a7 = 0
	eA = m.G1
	if eA == 2 {
		goto a0
	}
	C = aa
	ad = h
	a8 = a7
	a9 = a7
a1:
	eJ = m.G1
	if eJ == 2 {
		goto a2
	}
	ae = a7
a3:
	eQ = m.G1
	bY = 0
	if base.B2i32(eQ == bY)|base.B2i32(ae == bY) != 0 {
		goto a4
	}
	q = a8
a5:
	eT = m.G1
	if eT != 0 {
		goto a6
	}
	af = base.B2i32(q == 2)
a7:
	eU = m.G1
	if eU == 0 {
		goto a8
	}
	ba = C
a9:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ae == 1) != 0 {
		goto ba
	}
	bb = ba
bb:
	eY = m.G1
	if eY == 0 {
		goto bc
	}
	bc = bb
bd:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(ae == 2) != 0 {
		goto be
	}
bf:
	e1 = m.G1
	if e1 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fb = m.G1
	if fb == 1 {
		ai = o
		aj = aa
		ak = z
		al = ab
		am = U
		an = 3
		goto b
	}
	b2 = bh
	goto V
a0:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(ac)))
	eG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	C = eF
	ad = eI
	a8 = eG
	a9 = eH
	goto a1
k:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bg
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bf
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 16
	bh = 0
	goto j
a2:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	ae = eP
	goto a3
a4:
	m.StepsLeft = b - 1
	eR = Fn5900(m, C, ad)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bd = C
		be = a8
		bf = a9
		bg = 0
		goto k
	}
	q = eR
	goto a5
a6:
	af = a9
	goto a7
a8:
	if af != 0 {
		bc = C
		goto bd
	}
	bZ = 0
	b0 = base.B2i32(q&1 == bZ)
	if b0 != bZ {
		ba = b0
		goto a9
	}
	bh = q >> 1
	goto j
ba:
	m.StepsLeft = b - 1
	eW = Fn5901(m, q)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eX = m.G1
	if eX == b1 {
		bd = ba
		be = q
		bf = af
		bg = b1
		goto k
	}
	bb = eW
	goto bb
bc:
	bh = bb
	goto j
be:
	m.StepsLeft = b - 1
	Fn3479(m, bc, ad, 16850235)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bd = bc
		be = q
		bf = af
		bg = 2
		goto k
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if 0 < b2 {
		ah = ab
		goto c
	}
	D = s
	goto a
X:
	fp = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(s<<3+f))) = fp
	bi = o << 1
	fe = base.B2i32(uint32(bi) < uint32(r))
	if uint32(bi) < uint32(r) {
		ar = o
		v = bi
		bu = fe
		bv = z
		as = ah
		at = U
		goto u
	}
	goto Y
Z:
	b3 = D<<3 + f
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b3))) = h
	goto aa
}
func Fn3805(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, i, b, B int32
	var C, D, E, ao, ap, aq, ar, as, at, au, q, av, aw, j, F, r int32
	var ax, G, ay, az, H, aA, aB, I, J, aC, k, aD, s, l, n, aE int32
	var K, aF, L, N, aG, aH, O, aI, t, P, Q, aJ, o, u, v, h int32
	var e, aK, R, aL, aM, aN, aO, aP, aQ, S, aR, aS, aT, aU, aV, aW int32
	var aX, aY, w, aZ, a0, a1, a2, T, a3, a4, x, a5, a6, a7, a8, a9 int32
	var ba, U, bb, bc, p, y, bd, be, bf, bg, bh, bi, bj, z, bk, V int32
	var bl, bm, A, bn, W, bo, bp, X, Y, bq, br, bs, bt, bu, bv, Z int32
	var bw, bx, by, aa, bz, bA, ab, ac, bB, bC, bD, bE, bF, bG, f, bH int32
	var bI, bJ int32
	_ = aE
	g = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	i = l0
	b = l1
	B = g
	C = g
	D = g
	E = g
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	q = g
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	o = i
	u = B
	v = C
	h = D
	e = E
j:
	aK = m.G1
	R = 0
	if base.B2i32(aK == R)|base.B2i32(q == R) != 0 {
		goto k
	}
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	x = o
n:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	m.StepsLeft = c
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = ai
	b = aj
	B = an
	C = ak
	D = al
	E = am
	goto f
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	m.StepsLeft = c
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = au
	goto h
i:
	aw = m.G0
	j = aw - 16
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	r = *(*int32)(unsafe.Add(a, uint32(F+28)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	G = 3
	if ax&G == G {
		goto r
	}
	H = r + 24
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	aB = m.G0
	*(*int32)(unsafe.Add(a, uint32(aA+104))) = aB - 4
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[82]))
	if J == I {
		goto s
	}
	l = J
t:
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = base.B2i32(0 < l)
	if 0 < l {
		goto u
	}
	K = 100
v:
	aF = *(*int32)(unsafe.Add(a, uint32(n+K)))
	if 0 < l {
		goto w
	}
	L = 104
x:
	N = *(*int32)(unsafe.Add(a, uint32(n+L)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = N
	*(*int32)(unsafe.Add(a, uint32(b+44))) = (aF - N) >> 2
	aG = *(*int32)(unsafe.Add(a, uint32(n+100)))
	*(*int32)(unsafe.Add(a, uint32(b+148))) = aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	O = 3
	if aH&O == O {
		t = I
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n+104)))
	t = aI
b:
	P = 49384
	Q = b + P
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+152))) = t
	aJ = m.G0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aJ
	o = i + P
	u = j
	v = b + 114952
	h = Q
	e = r
	goto j
r:
	ay = *(*int32)(unsafe.Add(a, uint32(r+24)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+100)))
	*(*int32)(unsafe.Add(a, uint32(b+148))) = az
	t = 0
	goto b
s:
	aC = m.G0
	k = aC - 16
	m.G0 = k
	m.StepsLeft = c - 1
	Fn8091(m, k+12)
	a = m.M
	c = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(j+8) < uint32(aD) {
		goto y
	}
	s = -1
z:
	*(*int32)(unsafe.Add(a, _consts[82])) = s
	m.G0 = k + 16
	l = s
	goto t
y:
	s = 1
	goto z
u:
	K = 104
	goto v
w:
	L = 100
	goto x
k:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))))
	if aL == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = o
	S = h + 12
	*(*int32)(unsafe.Add(a, _consts[89])) = S
	m.G1 = 1
	m.G2 = S
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if uint32(aU) < uint32(aS) {
		goto B
	}
C:
	aV = m.G1
	if aV == 1 {
		ab = o
		ac = 0
		goto a
	}
	goto l
A:
	m.G1 = 0
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if !(uint32(aP) < uint32(aN)) {
		aQ = 0
		*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = uint8(aQ)
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	m.G0 = aX
	aY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if aY == 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[87]))
		x = a4
		goto n
	}
	w = b + 48
	*(*int32)(unsafe.Add(a, uint32(e+24))) = w
	aZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	*(*int32)(unsafe.Add(a, uint32(aZ+228))) = w
	a0 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+36)))
	if e != a1 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[86]))
	if a2 <= 0 {
		goto c
	}
	T = b - -64
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a3 | 8
c:
	m.G0 = u + 16
	m.StepsLeft = c
	return
o:
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	p = x
	y = 16829775
E:
	bd = m.G1
	if bd == 2 {
		goto F
	}
	z = 0
G:
	bk = m.G1
	V = 0
	if base.B2i32(bk == V)|base.B2i32(z == V) != 0 {
		goto H
	}
	A = p
I:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(z == 1) != 0 {
		goto J
	}
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
M:
	aa = 1
	bz = m.G1
	if bz == aa {
		ab = x
		ac = aa
		goto a
	}
	goto p
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	bc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	p = bb
	y = bc
	goto E
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Y
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = y
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto M
F:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	z = bj
	goto G
H:
	m.StepsLeft = c - 1
	bl = Fn4092(m, p, y)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		X = p
		Y = 0
		goto d
	}
	A = bl
	goto I
J:
	m.StepsLeft = c - 1
	Fn4122(m, A)
	a = m.M
	c = m.StepsLeft
	W = 1
	bo = m.G1
	if bo == W {
		X = A
		Y = W
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3934(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, bi, bj, c int32
	var aw, T, U, G, H, V, I, bk, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, J, bt, ax, W, bu, bv, bw, bx, by, w, bz, bA, bB, bC, bD int32
	var X, Y, K, ay, az, bE, bF, bG, bH, bI, bJ, bK, aA, bL, bM, Z int32
	var aB, bN, bO, bP, aa, ab, bQ, aC, bR, bS, aD, bT, bU, bV, bW, bX int32
	var bY, bZ, x, b0, b1, b2, aE, b3, j, b4, aF, b5, aG, b6, ac, ad int32
	var ae, f, b7, b8, aH, b9, g, ca, aI, aJ, aK, k, aL, y, L, aM int32
	var cb, aN, cc, cd, aO, ce, cf, N, z, A, B, cg, ch, ci, O, cj int32
	var aP, aQ, ck, cl, cm, aR, af, aS, cn, co, cp, P, C, D, cq, ag int32
	var cr, cs, ct, cu, cv, E, cw, cx, cy, cz, cA, ah, ai, Q, aT, aU int32
	var cB, cC, cD, cE, cF, cG, cH, aV, cI, cJ, aj, aW, cK, cL, cM, ak int32
	var al, cN, aX, cO, cP, aY, cQ, cR, cS, cT, cU, cV, cW, F, cX, cY int32
	var cZ, aZ, c0, l, c1, am, c2, a0, c3, a1, an, ao, c4, a2, c5, c6 int32
	var R, c7, c8, ap, c9, a3, da, db, dc, dd, de, aq, df, dg, dh, S int32
	var ar, as, di, dj, dk, dl, dm, dn, do, at, dp, a4, dq, dr, ds, a5 int32
	var dt, du, a6, dv, dw, dx, dy, dz, dA, au, dB, dC, dD, dE, av, dF int32
	var n, o, p, q, r, s, t, u, v, dG, dH, dI, dJ, dK, dL, h int32
	var dM, dN, dO int32
	_ = ds
	d = 0
	a7 = m.G1
	if a7 == 2 {
		goto g
	}
	c = l0
	aw = d
	T = d
	U = d
	G = d
	H = d
	V = d
	I = d
h:
	bk = m.G1
	if bk == 2 {
		goto i
	}
	i = d
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	J = aw
l:
	bt = m.G1
	ax = 0
	if base.B2i32(bt == ax)|base.B2i32(i == ax) != 0 {
		goto m
	}
	j = T
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	ad = J
	ae = U
	f = V
p:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	g = G
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	aJ = j
	aK = ae
	k = I
t:
	aL = ad
	y = aJ
	L = aK
	aM = H
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto v
	}
	N = aL
	z = y
	A = L
	B = aM
w:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	O = N
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	aQ = O
A:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	P = c
	C = aQ
	D = B
C:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	l = z
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	an = P
	ao = A
G:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	R = g
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	ap = an
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	av = R
b:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 32
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bc
	aw = bj
	T = bd
	U = be
	G = bg
	H = bf
	V = bh
	I = bi
	goto h
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = v
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 32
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
	bs = *(*int32)(unsafe.Add(a, _consts[90]))
	J = bs
	goto l
m:
	W = 0
	bu = m.G1
	if bu == 2 {
		goto O
	}
	X = J
	Y = 8
	K = 17966772
	ay = W
	az = W
P:
	bE = m.G1
	if bE == 2 {
		goto Q
	}
	aA = W
R:
	bL = m.G1
	if bL == 0 {
		goto S
	}
	aa = ay
	ab = az
T:
	bQ = m.G1
	aC = 0
	if base.B2i32(bQ == aC)|base.B2i32(aA == aC) != 0 {
		goto U
	}
	aD = K
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		n = c
		o = J
		p = T
		q = U
		r = G
		s = H
		t = V
		u = I
		v = 0
		goto a
	}
	j = aE
	goto n
O:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	X = bz
	Y = bA
	K = bB
	ay = bD
	az = bC
	goto P
X:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aa
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	aE = 0
	goto c
Q:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aA = bK
	goto R
S:
	bM = m.G0
	Z = bM - 16
	m.G0 = Z
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aB
	bN = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+328)))
	aa = bP
	ab = Z
	goto T
U:
	m.StepsLeft = b - 1
	bR = Fn4474(m, aa, X, Y, K)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto X
	}
	aD = bR
	goto V
W:
	m.G0 = ab + 16
	aE = aD
	goto c
o:
	aF = j + 20
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	aG = b5 & 1
	if aG == 0 {
		goto Y
	}
	ac = aF
Z:
	*(*int64)(unsafe.Add(a, uint32(ac))) = -4294967286
	ad = aG
	ae = ac
	f = c + 12
	goto p
Y:
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ac = b6
	goto Z
q:
	m.StepsLeft = b - 1
	b8 = Fn3904(m, j, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b9 = m.G1
	if b9 == aH {
		n = c
		o = ad
		p = j
		q = ae
		r = G
		s = H
		t = f
		u = I
		v = aH
		goto a
	}
	g = b8
	goto r
s:
	aI = 0
	aJ = aI
	aK = aI
	k = c + 20
	goto t
v:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&8192 == 0 {
		goto aa
	}
	if uint32(int32(uint32(aN)>>15)&127) <= uint32(y) {
		av = g
		goto b
	}
	aO = f
ab:
	ce = *(*int32)(unsafe.Add(a, _consts[91]))
	cf = *(*int32)(unsafe.Add(a, uint32(aO+L)))
	N = cf
	z = y + 1
	A = L + 4
	B = ce
	goto w
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc <= y {
		av = g
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = cd
	goto ab
x:
	m.StepsLeft = b - 1
	ch = Fn6075(m, N, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = c
		o = N
		p = z
		q = A
		r = g
		s = B
		t = f
		u = k
		v = 2
		goto a
	}
	O = ch
	goto y
z:
	aP = base.B2i32(O&-3 == 0)
	if O&-3 == 0 {
		aL = aP
		y = z
		L = A
		aM = B
		goto u
	}
	aQ = aP
	goto A
B:
	cl = *(*int32)(unsafe.Add(a, _consts[92]))
	cm = m.G0
	aR = 16
	af = cm - aR
	m.G0 = af
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aS
	cn = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	co = Fn8587(m, cn)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + aR
	cp = *(*int32)(unsafe.Add(a, _consts[91]))
	P = cp
	C = cl
	D = co
	goto C
D:
	ag = 0
	cr = m.G1
	if cr == 2 {
		goto ac
	}
	ah = P
	ai = 48
	Q = 17966032
	aT = ag
	aU = ag
ad:
	cB = m.G1
	if cB == 2 {
		goto ae
	}
	aV = ag
af:
	cI = m.G1
	if cI == 0 {
		goto ag
	}
	ak = aT
	al = aU
ah:
	cN = m.G1
	aX = 0
	if base.B2i32(cN == aX)|base.B2i32(aV == aX) != 0 {
		goto ai
	}
	aY = Q
aj:
	cQ = m.G1
	if cQ == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c0 = m.G1
	if c0 == 1 {
		n = P
		o = C
		p = z
		q = A
		r = g
		s = D
		t = f
		u = k
		v = 3
		goto a
	}
	l = aZ
	goto E
ac:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(E)))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ah = cw
	ai = cx
	Q = cy
	aT = cA
	aU = cz
	goto ad
al:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ak
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	aZ = 0
	goto d
ae:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aV = cH
	goto af
ag:
	cJ = m.G0
	aj = cJ - 16
	m.G0 = aj
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aW
	cK = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+328)))
	ak = cM
	al = aj
	goto ah
ai:
	m.StepsLeft = b - 1
	cO = Fn4474(m, ak, ah, ai, Q)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto al
	}
	aY = cO
	goto aj
ak:
	m.G0 = al + 16
	aZ = aY
	goto d
F:
	am = l + 20
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	a0 = c2 & 1
	if a0 != 0 {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	a1 = c3
an:
	*(*int32)(unsafe.Add(a, uint32(a1))) = 10
	an = a0
	ao = am
	goto G
am:
	a1 = am
	goto an
H:
	a2 = 0
	m.StepsLeft = b - 1
	c5 = Fn3845(m, l, g, C, a2, a2, 2171, 2, D)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		n = an
		o = C
		p = l
		q = ao
		r = g
		s = D
		t = f
		u = k
		v = 4
		goto a
	}
	R = c5
	goto I
J:
	c8 = *(*int32)(unsafe.Add(a, _consts[93]))
	ap = c8
	goto K
L:
	a3 = 0
	da = m.G1
	if da == 2 {
		goto ao
	}
	S = R
	ar = ap
	as = a3
ap:
	di = m.G1
	if di == 2 {
		goto aq
	}
	at = a3
ar:
	dp = m.G1
	a4 = 0
	if base.B2i32(dp == a4)|base.B2i32(at == a4) != 0 {
		goto as
	}
at:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(at == 1) != 0 {
		goto au
	}
av:
	du = m.G1
	if du == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dE = m.G1
	if dE == 1 {
		n = ap
		o = C
		p = l
		q = ao
		r = R
		s = D
		t = f
		u = k
		v = 5
		goto a
	}
	goto M
ao:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	S = df
	ar = dg
	as = dh
	goto ap
f:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a6
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(au))) = S
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto e
aq:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	at = do
	goto ar
as:
	m.StepsLeft = b - 1
	Fn8498(m, S)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		a6 = 0
		goto f
	}
	goto at
au:
	m.StepsLeft = b - 1
	ds = Fn8501(m, S, ar, as)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dt = m.G1
	if dt == a5 {
		a6 = a5
		goto f
	}
	goto av
N:
	m.StepsLeft = b
	return av
}
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aJ, aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, d, k, u int32
	var aa, ab, K, aU, aV, aW, aX, aY, aZ, a0, l, a1, a2, ac, ad, a3 int32
	var ae, af, ag, ah, a4, L, a5, N, f, a6, a7, v, a8, ai, g, a9 int32
	var ba, bb, bc, bd, n, be, bf, bg, bh, bi, h, aj, ak, al, am, bj int32
	var bk, bl, bm, bn, bo, bp, an, bq, br, O, w, bs, bt, ao, ap, P int32
	var Q, o, R, aq, bu, x, bv, bw, ar, as, y, z, bx, at, by, au int32
	var bz, bA, av, bB, bC, bD, S, aw, bE, bF, ax, p, bG, bH, bI, bJ int32
	var bK, bL, bM, q, bN, bO, bP, ay, bQ, r, bR, bS, s, bT, bU, az int32
	var bV, A, bW, bX, bY, bZ, b0, b1, B, b2, b3, b4, b5, t, aA, aB int32
	var aC, b6, b7, b8, b9, ca, cb, cc, T, cd, ce, U, cf, C, i, V int32
	var cg, aD, ch, ci, W, cj, D, ck, X, cl, Y, cm, aE, cn, co, aF int32
	var aG, aH, cp, cq, cr, cs, ct, cu, E, cv, cw, cx, aI, cy, Z, cz int32
	var cA, cB, F, G, H, I, J, cC, cD, cE, cF, cG, cH, j, cI, cJ int32
	var cK int32
	c = 0
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	d = l0
	k = l1
	u = l2
	aa = c
	ab = c
	K = c
j:
	aU = m.G1
	if aU == 2 {
		goto k
	}
	l = c
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	N = aa
	f = ab
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	v = N
p:
	a8 = m.G1
	ai = 0
	if base.B2i32(a8 == ai)|base.B2i32(l == ai) != 0 {
		goto q
	}
	r = v
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	s = K
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	A = k
v:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	Z = d
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
c:
	cB = m.G1
	if cB == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aO
	k = aT
	u = aP
	aa = aQ
	ab = aR
	K = aS
	goto j
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = J
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	l = a0
	goto l
m:
	a2 = m.G0
	ac = 16
	ad = a2 - ac
	m.G0 = ad
	a3 = m.G0
	ae = *(*int32)(unsafe.Add(a, _consts[33]))
	if ae != 0 {
		L = ae
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a3-ac)+12)) = af
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if ah == ag {
		L = ag
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	L = a4
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(L+312)))
	N = base.B2i32(a5 == 2)
	f = ad
	goto n
o:
	if N != 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[94]))
	if int32(uint32(a7)>>(uint(d)%32))&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	v = f + 12
	goto p
q:
	g = 0
	a9 = m.G1
	if a9 == 2 {
		goto B
	}
	h = v
	aj = g
	ak = g
	al = g
	am = g
C:
	bj = m.G1
	if bj == 2 {
		goto D
	}
	an = g
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	P = aj
	Q = ak
	o = al
	R = am
	aq = g
G:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	y = P
	z = Q
I:
	bx = m.G1
	if z != 0 {
		goto J
	}
	at = 1
K:
	if at != 0 {
		goto L
	}
M:
	bC = m.G1
	if bC == 0 {
		goto N
	}
	ax = o
O:
	p = ax
b:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		F = d
		G = k
		H = v
		I = K
		J = 0
		goto a
	}
	r = ay
	goto r
B:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	h = be
	aj = bf
	ak = bi
	al = bg
	am = bh
	goto C
Q:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = R
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	ay = 0
	goto e
D:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	an = bp
	goto E
F:
	br = m.G0
	O = br - 16
	m.G0 = O
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = w
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ao = bs + bt<<2
	ap = *(*int32)(unsafe.Add(a, uint32(w+8)))
	P = ap
	Q = ao
	o = 0
	R = O
	aq = base.B2i32(uint32(ao) <= uint32(ap))
	goto G
H:
	if aq == 0 {
		goto R
	}
S:
	if h == 0 {
		p = o
		goto b
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	p = as
	goto b
T:
	y = x
	z = base.B2i32(h == 0)
	goto I
R:
	x = P
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if bw&128 == 0 {
		goto T
	}
	ar = x + 28
	if uint32(ar) < uint32(Q) {
		x = ar
		goto U
	}
	goto S
J:
	at = bx
	goto K
L:
	by = m.G1
	au = 0
	if base.B2i32(by == au)|base.B2i32(an == au) != 0 {
		goto V
	}
	av = z
W:
	bB = m.G1
	if bB == 0 {
		goto X
	}
Y:
	goto M
V:
	m.StepsLeft = b - 1
	bz = Fn9045(m, y)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto Q
	}
	av = bz
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	goto Y
N:
	bD = *(*int32)(unsafe.Add(a, uint32(y+8)))
	m.StepsLeft = b - 1
	S = Fn5667(m, bD)
	a = m.M
	b = m.StepsLeft
	if S == 2 {
		p = o
		goto b
	}
	aw = S + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if bE&32 == 0 {
		p = aw
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bF
	goto O
P:
	m.G0 = R + 16
	ay = p
	goto e
s:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = bS
	goto t
u:
	m.StepsLeft = b - 1
	bU = Fn4000(m, 0, r, s, k, u)
	a = m.M
	b = m.StepsLeft
	az = 1
	bV = m.G1
	if bV == az {
		F = d
		G = k
		H = r
		I = s
		J = az
		goto a
	}
	A = bU
	goto v
w:
	bX = m.G1
	if bX == 2 {
		goto Z
	}
	t = d
	aA = c
	aB = c
	aC = c
aa:
	b6 = m.G1
	if b6 == 2 {
		goto ab
	}
	T = c
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	C = aA
	i = aB
	V = aC
ae:
	cg = m.G1
	aD = 0
	if base.B2i32(cg == aD)|base.B2i32(T == aD) != 0 {
		goto af
	}
	W = C
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
	Y = t
ai:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(T == 1) != 0 {
		goto aj
	}
ak:
	co = m.G1
	if co == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		F = d
		G = A
		H = r
		I = s
		J = 2
		goto a
	}
	Z = aI
	goto x
Z:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	t = b2
	aA = b5
	aB = b3
	aC = b4
	goto aa
g:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aH
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aF
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = V
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aI = 0
	goto f
ab:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	T = cc
	goto ac
ad:
	ce = m.G0
	U = ce - 16
	m.G0 = U
	cf = *(*int32)(unsafe.Add(a, _consts[95]))
	C = cf
	i = U
	V = U + 12
	goto ae
af:
	m.StepsLeft = b - 1
	ch = Fn7464(m, C, t, V)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aF = t
		aG = C
		aH = 0
		goto g
	}
	W = ch
	goto ag
ah:
	if W == 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = t
		cl = *(*int32)(unsafe.Add(a, _consts[1]))
		Y = cl
		goto ai
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D == 0 {
		X = 2
		goto h
	}
	if D&1 != 0 {
		X = D<<8 | 14
		goto h
	}
	m.StepsLeft = b - 1
	ck = Fn7945(m, D)
	a = m.M
	b = m.StepsLeft
	X = ck
h:
	m.G0 = i + 16
	aI = X
	goto f
aj:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16906346, i)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cn = m.G1
	if cn == aE {
		aF = Y
		aG = W
		aH = aE
		goto g
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn4002(m, A, Z)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		F = Z
		G = A
		H = r
		I = s
		J = 3
		goto a
	}
	goto c
z:
	m.G0 = f + 16
	goto A
}
func Fn4239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aR, aS, aT, aU, aV, s, aW, aX, aY, aZ, a0, c, C, Z, aa int32
	var e, a1, a2, a3, a4, a5, a6, a7, f, a8, ab, ac, R, t, a9, ad int32
	var ba, bb, D, bc, ae, bd, u, d, be, af, bf, S, bg, bh, bi, bj int32
	var bk, bl, bm, ag, bn, bo, bp, bq, br, bs, bt, ah, bu, ai, aj, v int32
	var ak, bv, bw, al, bx, by, am, T, bz, bA, bB, bC, bD, bE, an, bF int32
	var bG, bH, bI, bJ, ao, ap, bK, w, bL, aq, bM, E, bN, bO, bP, F int32
	var bQ, ar, as, G, bR, bS, bT, H, bU, bV, bW, at, au, U, V, x int32
	var bX, av, I, J, g, bY, bZ, b0, b1, K, b2, b3, L, aw, h, ax int32
	var ay, b4, y, b5, W, az, X, aA, aB, Y, N, O, b6, b7, b8, P int32
	var b9, aC, aD, aE, aF, ca, cb, aG, aH, z, o, p, cc, cd, ce, cf int32
	var cg, ch, ci, cj, q, ck, cl, cm, cn, co, cp, cq, aI, cr, cs, ct int32
	var cu, Q, cv, aJ, cw, cx, aK, cy, cz, cA, cB, cC, cD, aL, cE, cF int32
	var cG, cH, cI, aM, cJ, aN, cK, cL, aO, aP, aQ, A, cM, i, j, k int32
	var l, n, cN, cO, cP, cQ, cR, cS, B, cT, cU, cV int32
	r = 0
	aR = m.G1
	if aR == 2 {
		goto i
	}
	c = l0
	C = r
	Z = r
	aa = r
	e = r
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	f = r
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	R = Z
	t = aa
n:
	a9 = m.G1
	ad = 0
	if base.B2i32(a9 == ad)|base.B2i32(f == ad) != 0 {
		goto o
	}
	D = R
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	u = C
	d = D
r:
	be = m.G1
	if u != 0 {
		goto s
	}
	af = 1
t:
	if af != 0 {
		goto u
	}
	aq = u
v:
	bM = m.G1
	if bM != 0 {
		goto w
	}
	E = t + 12
x:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	F = E
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
	as = F
B:
	G = as
C:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	H = d
E:
	bU = m.G1
	if bU == 0 {
		goto F
	}
	at = c
	au = H
G:
	U = at
	V = G
	x = au
d:
	bX = m.G1
	if bX == 0 {
		goto H
	}
	I = U
	J = V
	g = x
e:
	bY = m.G1
	if bY == 0 {
		goto I
	}
J:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	K = I
L:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto M
	}
	L = base.B2i32(K == 0)
N:
	if L != 0 {
		goto O
	}
	aw = 1
P:
	if aw != 0 {
		goto Q
	}
	aD = K
	aE = L
	aF = e
R:
	ca = m.G1
	if ca != 0 {
		goto S
	}
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	aG = cb
	aH = 6
T:
	z = aD
	o = aG
	p = aH
c:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	aN = z
V:
	cK = m.G1
	if cK == 0 {
		goto W
	}
	aQ = p
X:
	A = aQ
b:
	cM = m.G1
	if cM == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aW
	C = a0
	Z = aX
	aa = aY
	e = aZ
	goto j
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = n
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	f = a7
	goto l
m:
	ab = m.G0
	ac = ab - 16
	m.G0 = ac
	R = ab
	t = ac
	goto n
o:
	m.StepsLeft = b - 1
	ba = Fn9744(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		i = c
		j = C
		k = R
		l = e
		n = 0
		goto a
	}
	D = ba
	goto p
q:
	if D != 0 {
		I = c
		J = C
		g = D
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	bd = *(*int32)(unsafe.Add(a, _consts[96]))
	u = bd
	d = ae
	goto r
s:
	af = be
	goto t
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
	w = u
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	aq = w
	goto v
Z:
	S = 0
	bg = m.G1
	if bg == 2 {
		goto ac
	}
	ag = S
ad:
	bn = m.G1
	if bn == 2 {
		goto ae
	}
	ah = S
af:
	bu = m.G1
	if bu == 0 {
		goto ag
	}
	aj = d
	v = ag
	ak = S
ah:
	bv = m.G1
	if bv == 0 {
		goto ai
	}
aj:
	bw = m.G1
	al = 0
	if base.B2i32(bw == al)|base.B2i32(ah == al) != 0 {
		goto ak
	}
al:
	by = m.G1
	if by != 0 {
		goto am
	}
	am = 1
an:
	T = am
f:
	bz = m.G1
	if bz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = 1
	bK = m.G1
	if bK == ap {
		i = c
		j = u
		k = d
		l = e
		n = ap
		goto a
	}
	w = ao
	goto aa
ac:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ag = bm
	goto ad
ap:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + an
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = v
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + an
	ao = 0
	goto g
ae:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ah = bt
	goto af
ag:
	ai = d - 33
	aj = ai
	v = 0
	ak = base.B2i32(15 < uint32(ai))
	goto ah
ai:
	if ak != 0 {
		T = v
		goto f
	}
	if int32(1)<<(uint(aj)%32)&33025 == 0 {
		T = v
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4580(m)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ap
	}
	goto al
am:
	am = v
	goto an
ao:
	ao = T
	goto g
ab:
	if w != 0 {
		G = w
		goto C
	}
	U = c
	V = w
	x = d
	goto d
w:
	E = aq
	goto x
y:
	m.StepsLeft = b - 1
	bO = Fn8105(m, 2372, E)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = c
		j = E
		k = d
		l = e
		n = 2
		goto a
	}
	F = bO
	goto z
A:
	ar = base.B2i32(F == 0)
	if F == 0 {
		U = c
		V = ar
		x = d
		goto d
	}
	as = ar
	goto B
D:
	m.StepsLeft = b - 1
	bS = Fn9744(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		i = c
		j = G
		k = d
		l = e
		n = 3
		goto a
	}
	H = bS
	goto E
F:
	if H != 0 {
		I = c
		J = G
		g = H
		goto e
	}
	bV = 18890484
	bW = *(*int32)(unsafe.Add(a, _consts[87]))
	at = bV
	au = bW
	goto G
H:
	if x == 54 {
		A = 0
		goto b
	}
	av = 1
	A = x<<(uint(av)%32) | av
	goto b
I:
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	goto J
K:
	m.StepsLeft = b - 1
	b0 = Fn9685(m, g)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = I
		j = J
		k = g
		l = e
		n = 4
		goto a
	}
	K = b0
	goto L
M:
	L = J
	goto N
O:
	aw = b2
	goto P
Q:
	h = K
	ax = L
	ay = e
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if b4 == 0 {
		goto ar
	}
	Y = h
	N = ax
	O = ay
as:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
	P = Y
au:
	b9 = m.G1
	if P != 0 {
		goto av
	}
	aC = 1
aw:
	if aC == 0 {
		h = P
		ax = N
		ay = O
		goto aq
	}
	aD = P
	aE = N
	aF = O
	goto R
ar:
	y = 0
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if b5 != 46 {
		z = h
		o = y
		p = y
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	if W != 0 {
		goto ax
	}
	aA = h
	aB = W
ay:
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	Y = aA
	N = aB
	O = y
	goto as
ax:
	if W != 46 {
		z = h
		o = y
		p = 0
		goto c
	}
	az = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h+11))))
	if X != 0 {
		z = X
		o = y
		p = az
		goto c
	}
	aA = X
	aB = az
	goto ay
at:
	m.StepsLeft = b - 1
	b7 = Fn9685(m, g)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = Y
		j = N
		k = g
		l = O
		n = 5
		goto a
	}
	P = b7
	goto au
av:
	aC = b9
	goto aw
S:
	aG = aF
	aH = aE
	goto T
U:
	cd = m.G1
	if cd == 2 {
		goto az
	}
	q = g
aA:
	ck = m.G1
	if ck == 2 {
		goto aB
	}
	aI = 0
aC:
	cr = m.G1
	if cr == 0 {
		goto aD
	}
	Q = q
aE:
	cv = m.G1
	aJ = 0
	if base.B2i32(cv == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aF
	}
	aK = Q
aG:
	cy = m.G1
	if cy == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cJ = m.G1
	if cJ == 1 {
		i = z
		j = p
		k = g
		l = o
		n = 6
		goto a
	}
	aN = aM
	goto V
az:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	q = cj
	goto aA
aI:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aL
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = Q
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aL
	aM = 0
	goto h
aB:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aI = cq
	goto aC
aD:
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn9849(m, ct)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	Fn9849(m, cu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, q)
	a = m.M
	b = m.StepsLeft
	Q = cs
	goto aE
aF:
	m.StepsLeft = b - 1
	cw = Fn9709(m, Q)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aI
	}
	aK = cw
	goto aG
aH:
	aM = aK
	goto h
W:
	if aN < 0 {
		goto aJ
	}
	if o == 0 {
		A = p
		goto b
	}
	aP = 1
	aQ = o<<(uint(aP)%32) | aP
	goto X
aJ:
	cL = *(*int32)(unsafe.Add(a, _consts[87]))
	aO = 1
	A = cL<<(uint(aO)%32) | aO
	goto b
Y:
	m.G0 = t + 16
	m.StepsLeft = b
	return A
}
func Fn4249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bo, bp, bq, br, bs, f, bt, bu, bv, bw, bx, by, bz, bA, av int32
	var Z, J, j, c, w, aa, B, bB, bC, bD, bE, bF, bG, bH, g, bI int32
	var bJ, aw, k, bK, ax, ay, bL, bM, bN, bO, bP, bQ, bR, h, bS, bT int32
	var bU, bV, bW, bX, bY, az, bZ, aA, b0, b1, b2, aB, b3, b4, aC, aD int32
	var b5, b6, b7, b8, b9, ca, aE, cb, cc, cd, ce, cf, aF, cg, e, ch int32
	var C, ci, cj, ck, aG, cl, aH, K, cm, ab, cn, co, cp, cq, cr, L int32
	var cs, ct, cu, cv, x, N, aI, aJ, cw, cx, cy, cz, cA, cB, cC, ac int32
	var cD, cE, aK, D, l, cF, cG, aL, cH, cI, aM, O, cJ, aN, cK, cL int32
	var ad, ae, cM, aO, cN, cO, aP, aQ, aR, aS, cP, cQ, cR, cS, cT, cU int32
	var P, cV, cW, cX, aT, cY, af, cZ, aU, aV, aW, ag, n, y, z, c0 int32
	var c1, aX, aY, c2, c3, ah, ai, Q, aj, c4, ak, c5, c6, c7, c8, c9 int32
	var al, da, db, dc, d, aZ, a0, dd, de, df, dg, dh, di, dj, E, dk int32
	var dl, a1, R, A, dm, dn, do, F, dp, a2, dq, a3, dr, ds, am, dt int32
	var G, du, a4, dv, a5, dw, an, dx, S, dy, dz, dA, a6, dB, dC, a7 int32
	var T, a8, dD, dE, dF, a9, dG, U, V, W, dH, dI, dJ, dK, dL, dM int32
	var ao, dN, dO, dP, ba, dQ, ap, dR, bb, bc, aq, dS, bd, be, bf, o int32
	var ar, dT, dU, H, bg, bh, dV, dW, dX, as, dY, X, dZ, d0, d1, bi int32
	var I, d2, d3, bj, at, bk, d4, d5, au, d6, bl, d7, d8, d9, ea, bm int32
	var bn, eb, p, q, r, s, t, u, v, ec, ed, ee, ef, eg, eh, i int32
	var ei, ej, ek int32
	_ = d8
	Y = 0
	bo = m.G1
	if bo == 2 {
		goto l
	}
	av = l0
	Z = l1
	J = l2
	j = l3
	c = l4
	w = l5
	aa = Y
	B = Y
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	g = Y
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	k = av
q:
	bK = m.G1
	ax = 0
	if base.B2i32(bK == ax)|base.B2i32(g == ax) != 0 {
		goto r
	}
	e = Z
s:
	ch = m.G1
	if ch != 0 {
		goto t
	}
	C = base.B2i32(j&1 == 0)
u:
	ci = m.G1
	if C|ci != 0 {
		goto v
	}
	K = j >> 1
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	af = w
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	ag = K
	n = af
	y = C
	z = B
A:
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	aj = ag
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	ap = c
E:
	dR = m.G1
	if dR == 0 {
		goto F
	}
	be = aj
	bf = ap
G:
	o = be
	ar = bf
d:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto H
	}
	H = n | y
	bg = base.B2i32(e != 2)
I:
	if bg != 0 {
		goto J
	}
	bh = 1
K:
	if bh != 0 {
		goto L
	}
	X = H
M:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	bi = X
O:
	I = bi
P:
	d2 = m.G1
	if d2 == 0 {
		goto Q
	}
	au = e
R:
	d6 = m.G1
	if au != 0 {
		goto S
	}
	bl = 1
T:
	if bl != 0 {
		goto U
	}
	bn = I
V:
	eb = m.G1
	if eb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 32
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = bt
	Z = bA
	J = bu
	j = bv
	c = bw
	w = bx
	aa = by
	B = bz
	goto m
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = v
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 32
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
	g = bH
	goto o
p:
	bJ = m.G0
	aw = bJ - 16
	m.G0 = aw
	k = aw
	goto q
r:
	ay = 0
	bL = m.G1
	if bL == 2 {
		goto X
	}
	h = J
Y:
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	az = ay
aa:
	bZ = m.G1
	if bZ != 0 {
		goto ab
	}
	aA = base.B2i32(h == 0)
ac:
	b0 = m.G1
	if b0 == 0 {
		goto ad
	}
ae:
	b2 = m.G1
	aB = 0
	if base.B2i32(b2 == aB)|base.B2i32(az == aB) != 0 {
		goto af
	}
	aC = h
ag:
	aD = aC
ah:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cg = m.G1
	if cg == 1 {
		p = Z
		q = j
		r = c
		s = w
		t = aa
		u = B
		v = 0
		goto a
	}
	e = aF
	goto s
X:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	h = bR
	goto Y
aj:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aE
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = h
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + aE
	aF = 0
	goto e
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	az = bY
	goto aa
ab:
	aA = ay
	goto ac
ad:
	if aA != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b1&31 == 7 {
		aD = h
		goto ah
	}
f:
	goto ae
af:
	m.StepsLeft = b - 1
	b3 = Fn6096(m, h, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aj
	}
	aC = b3
	goto ag
ai:
	aF = aD
	goto e
t:
	C = aa
	goto u
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 1) != 0 {
		goto ak
	}
	aH = j
al:
	K = aH
	goto w
ak:
	m.StepsLeft = b - 1
	ck = Fn5901(m, j)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cl = m.G1
	if cl == aG {
		p = e
		q = j
		r = c
		s = w
		t = C
		u = B
		v = aG
		goto a
	}
	aH = ck
	goto al
x:
	ab = 0
	cn = m.G1
	if cn == 2 {
		goto am
	}
	x = w
	N = 16787509
	aI = ab
	aJ = ab
an:
	cw = m.G1
	if cw == 2 {
		goto ao
	}
	ac = ab
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	D = aI
	l = aJ
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
	cG = m.G1
	aL = 0
	if base.B2i32(cG == aL)|base.B2i32(ac == aL) != 0 {
		goto at
	}
au:
	cI = m.G1
	if cI != 0 {
		goto av
	}
	aM = base.B2i32(x != 2)
aw:
	O = aM
g:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	aN = O
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
	ad = x
	ae = N
aA:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ac == 1) != 0 {
		goto aB
	}
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cY = m.G1
	if cY == 1 {
		p = e
		q = K
		r = c
		s = w
		t = C
		u = B
		v = 2
		goto a
	}
	af = aT
	goto y
am:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	ct = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	x = cs
	N = ct
	aI = cv
	aJ = cu
	goto an
i:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aS
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aR
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aT = 0
	goto h
ao:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ac = cC
	goto ap
aq:
	cE = m.G0
	aK = cE - 32
	m.G0 = aK
	D = 1
	l = aK
	goto ar
as:
	switch x {
	case 0:
		goto aE
	default:
	case 6:
		O = D
		goto g
	}
	aN = D
	goto ay
aE:
	O = 0
	goto g
at:
	m.StepsLeft = b - 1
	Fn4006(m, 17977440, l)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aP = x
		aQ = N
		aR = D
		aS = 0
		goto i
	}
	goto au
av:
	aM = D
	goto aw
ax:
	m.G0 = l + 32
	aT = O
	goto h
az:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = cL
	ae = l + 16
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 17977440, ae)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cN = m.G1
	if cN == aO {
		aP = ad
		aQ = ae
		aR = aN
		aS = aO
		goto i
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if af != 0 {
		goto aF
	}
	aU = 64
aG:
	aV = -9
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	aW = 2
	ag = aW
	n = aU
	y = K & aV
	z = base.B2i32(c&aV == aW)
	goto A
aF:
	aU = 0
	goto aG
B:
	if z != 0 {
		o = ag
		ar = c
		goto d
	}
	c1 = base.B2i32(c == 0)
	if c == 0 {
		Q = c1
		goto c
	}
	aX = c & 3
	if aX != 0 {
		Q = aX
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = base.B2i32(aY&31 != 12)
	if aY&31 != 12 {
		Q = c2
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = c3 & -2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 17967856 {
		goto aI
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if ai != 0 {
		ah = ai
		goto aH
	}
	Q = ai
c:
	aj = Q
	goto C
aI:
	o = c
	ar = c
	goto d
D:
	ak = 0
	c5 = m.G1
	if c5 == 2 {
		goto aJ
	}
	d = c
	aZ = ak
	a0 = ak
aK:
	dd = m.G1
	if dd == 2 {
		goto aL
	}
	E = ak
aM:
	dk = m.G1
	if dk == 0 {
		goto aN
	}
	R = aZ
	A = a0
aO:
	dm = m.G1
	if dm == 0 {
		goto aP
	}
	F = R
aQ:
	dp = m.G1
	if F != 0 {
		goto aR
	}
	a2 = 1
aS:
	if a2 != 0 {
		goto aT
	}
	G = F
aU:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(E == 1) != 0 {
		goto aV
	}
	an = d
aW:
	dx = m.G1
	if dx == 0 {
		goto aX
	}
	S = an
aY:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(E == 2) != 0 {
		goto aZ
	}
	a6 = S
a0:
	dB = m.G1
	if dB == 0 {
		goto a1
	}
	a7 = a6
a2:
	T = a7
	a8 = G
a3:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(E == 3) != 0 {
		goto a4
	}
	a9 = T
a5:
	dG = m.G1
	if dG == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dQ = m.G1
	if dQ == 1 {
		p = e
		q = aj
		r = c
		s = n
		t = y
		u = z
		v = 3
		goto a
	}
	ap = ba
	goto E
aJ:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	db = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = da
	aZ = dc
	a0 = db
	goto aK
b:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = W
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = U
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = A
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	ba = 0
	goto j
aL:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	E = dj
	goto aM
aN:
	dl = m.G0
	a1 = dl - 16
	m.G0 = a1
	R = base.B2i32(d == 0)
	A = a1
	goto aO
aP:
	if R != 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if dn&31 == 5 {
		T = d
		a8 = R
		goto a3
	}
k:
	do = *(*int32)(unsafe.Add(a, _consts[97]))
	F = do
	goto aQ
aR:
	a2 = dp
	goto aS
aT:
	dq = m.G1
	a3 = 0
	if base.B2i32(dq == a3)|base.B2i32(E == a3) != 0 {
		goto a7
	}
	am = F
a8:
	dt = m.G1
	if dt == 0 {
		goto a9
	}
ba:
	G = am
	goto aU
a7:
	m.StepsLeft = b - 1
	dr = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		U = d
		V = F
		W = 0
		goto b
	}
	am = dr
	goto a8
a9:
	*(*int32)(unsafe.Add(a, _consts[97])) = am
	goto ba
aV:
	a4 = 0
	m.StepsLeft = b - 1
	dv = Fn8763(m, d, G, a4, a4, d)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dw = m.G1
	if dw == a5 {
		U = d
		V = G
		W = a5
		goto b
	}
	an = dv
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = an
	S = A + 12
	goto aY
aZ:
	m.StepsLeft = b - 1
	dz = Fn7606(m, S)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		U = S
		V = G
		W = 2
		goto b
	}
	a6 = dz
	goto a0
a1:
	dC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a7 = dC
	goto a2
a4:
	m.StepsLeft = b - 1
	dE = Fn4283(m, T)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		U = T
		V = a8
		W = 3
		goto b
	}
	a9 = dE
	goto a5
a6:
	m.G0 = A + 16
	ba = a9
	goto j
F:
	bb = 12
	bc = k + bb
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(aq+bb)))
	if dS != 0 {
		goto bb
	}
	bd = 2
bc:
	be = bd
	bf = aq
	goto G
bb:
	bd = aq
	goto bc
H:
	H = ar
	bg = n
	goto I
J:
	bh = dT
	goto K
L:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 4) != 0 {
		goto bd
	}
	as = H
be:
	dY = m.G1
	if dY == 0 {
		I = as
		goto P
	}
	X = as
	goto M
bd:
	m.StepsLeft = b - 1
	dW = Fn4247(m, J, o, H)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = e
		q = o
		r = H
		s = n
		t = y
		u = z
		v = 4
		goto a
	}
	as = dW
	goto be
N:
	m.StepsLeft = b - 1
	d0 = Fn4248(m, e, o, X)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		p = e
		q = o
		r = X
		s = n
		t = y
		u = z
		v = 5
		goto a
	}
	bi = d0
	goto O
Q:
	d3 = m.G0
	bj = 16
	at = d3 - bj
	m.G0 = at
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bk
	d4 = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	d5 = Fn8588(m, d4)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + bj
	au = base.B2i32(base.B2i32(d5 != 0) == 0)
	goto R
S:
	bl = d6
	goto T
U:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 6) != 0 {
		goto bf
	}
bg:
	ea = m.G1
	if ea != 0 {
		goto bh
	}
	bm = 2
bi:
	bn = bm
	goto V
bf:
	m.StepsLeft = b - 1
	d8 = Fn3103(m, I)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		p = au
		q = o
		r = I
		s = n
		t = y
		u = z
		v = 6
		goto a
	}
	goto bg
bh:
	bm = I
	goto bi
W:
	m.G0 = k + 16
	m.StepsLeft = b
	return bn
}
func Fn4345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, bB, bC, bD, bE, bF, ab, bG, bH, bI, aJ, e, aK, bJ, bK, bL int32
	var bM, bN, bO, bP, g, bQ, bR, ac, c, ad, bS, aL, bT, bU, s, bV int32
	var aM, bW, aN, bX, bY, ae, bZ, t, b0, af, b1, b2, b3, b4, b5, u int32
	var b6, b7, b8, b9, ca, I, ag, ah, ai, aj, cb, cc, cd, ce, cf, cg int32
	var ch, ci, aO, aP, cj, ck, aQ, cl, cm, cn, co, cp, cq, cr, v, cs int32
	var ct, cu, aR, aS, cv, J, cw, cx, ak, cy, cz, cA, cB, cC, aT, cD int32
	var cE, K, aU, cF, cG, cH, cI, cJ, cK, cL, aV, cM, aW, h, aX, cN int32
	var cO, cP, aY, cQ, cR, al, cS, aZ, cT, cU, cV, cW, cX, cY, cZ, a0 int32
	var c0, c1, c2, a1, c3, a2, c4, c5, a3, L, am, c6, N, c7, c8, c9 int32
	var da, db, O, dc, dd, de, df, d, a4, a5, w, dg, dh, di, dj, dk int32
	var dl, dm, o, dn, do, a6, a7, P, an, dp, a8, ao, dq, a9, dr, ds int32
	var f, dt, Q, du, R, ba, bb, x, ap, dv, dw, bc, dx, y, dy, dz int32
	var dA, S, T, dB, dC, dD, bd, i, p, q, r, dE, dF, dG, U, dH int32
	var dI, dJ, be, dK, z, A, B, C, D, dL, dM, dN, dO, dP, dQ, V int32
	var dR, dS, dT, bf, dU, aq, dV, bg, bh, bi, bj, dW, dX, bk, W, E int32
	var dY, bl, dZ, d0, ar, d1, X, d2, d3, Y, d4, as, d5, d6, d7, d8 int32
	var d9, F, ea, eb, ec, ed, ee, at, au, Z, bm, bn, ef, eg, eh, ei int32
	var ej, ek, el, bo, em, en, av, bp, eo, ep, eq, aw, ax, er, bq, es int32
	var et, br, eu, ev, ew, ex, ey, ez, eA, G, eB, eC, eD, bs, eE, H int32
	var eF, bt, eG, eH, ay, bu, eI, bv, bw, eJ, eK, eL, az, aA, eM, eN int32
	var eO, eP, eQ, eR, aB, eS, eT, eU, aa, aC, aD, eV, eW, eX, eY, eZ int32
	var e0, e1, aE, e2, bx, e3, e4, aF, e5, by, e6, e7, bz, bA, e8, e9 int32
	var fa, fb, fc, fd, aG, fe, ff, fg, fh, fi, j, k, l, n, fj, fk int32
	var fl, fm, fn, fo, aH, fp, fq, fr int32
	aI = 0
	bB = m.G1
	if bB == 2 {
		goto k
	}
	aJ = l0
	e = l1
	aK = aI
l:
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	g = aI
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	c = aJ
	ad = aK
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	s = ad
r:
	bV = m.G1
	if s != 0 {
		goto s
	}
	aM = 1
t:
	if aM != 0 {
		goto u
	}
	t = s
v:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	J = e
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	a2 = J
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	a3 = a2
D:
	L = a3
	am = t
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	aq = L
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	W = aq
	E = am
I:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	ar = W
K:
	d1 = m.G1
	if d1 != 0 {
		goto L
	}
	X = base.B2i32(ar < 0)
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	Y = X
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	H = E
Q:
	eF = m.G1
	if eF == 0 {
		goto R
	}
	bv = Y
	bw = H
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	az = c
	aA = bv
U:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	fi = m.G1
	if fi == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	bH = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aJ = bG
	e = bI
	aK = bH
	goto l
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = n
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = j
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = l
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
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
	g = bP
	goto n
o:
	bR = m.G0
	ac = bR - 160
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+148)) = e
	c = ac
	ad = base.B2i32(e == 0)
	goto p
q:
	if ad != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = base.B2i32(aL&31 == 5)
	if aL&31 == 5 {
		L = e
		am = bT
		goto E
	}
d:
	bU = *(*int32)(unsafe.Add(a, _consts[97]))
	s = bU
	goto r
s:
	aM = bV
	goto t
u:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(g == aN) != 0 {
		goto Y
	}
	ae = s
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
ab:
	t = ae
	goto v
Y:
	m.StepsLeft = b - 1
	bX = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = c
		k = e
		l = s
		n = 0
		goto a
	}
	ae = bX
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[97])) = ae
	goto ab
w:
	af = 0
	b1 = m.G1
	if b1 == 2 {
		goto ac
	}
	I = e
	ag = t
	ah = af
	ai = af
	aj = e
ad:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	aO = af
af:
	if base.B2i32(cb == 0)|base.B2i32(aO == 0) != 0 {
		goto ag
	}
	aQ = I
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = 1
	cv = m.G1
	if cv == aS {
		j = c
		k = e
		l = t
		n = aS
		goto a
	}
	J = aR
	goto x
ac:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = b6
	ag = b7
	ah = b8
	ai = b9
	aj = ca
	goto ad
aj:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aP
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aj
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aR = 0
	goto e
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aO = ci
	goto af
ag:
	aP = 0
	m.StepsLeft = b - 1
	cj = Fn8637(m, I, ag, ah, ai, aj, aP)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aj
	}
	aQ = cj
	goto ah
ai:
	aR = aQ
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	goto z
A:
	ak = 0
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	K = c
	aU = ak
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	aV = ak
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	h = aU
	aX = ak
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
ar:
	cP = m.G1
	aY = 0
	if base.B2i32(cP == aY)|base.B2i32(aV == aY) != 0 {
		goto as
	}
	al = h
at:
	cS = m.G1
	if cS == 0 {
		goto au
	}
av:
	aZ = al
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		j = c
		k = J
		l = t
		n = 2
		goto a
	}
	a2 = a1
	goto B
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aT)))
	cE = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = cD
	aU = cE
	goto al
ay:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = K
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = h
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	a1 = 0
	goto f
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aV = cL
	goto an
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	h = aW
	aX = base.B2i32(aW == 0)
	goto ap
aq:
	if aX != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if cO&31 == 5 {
		aZ = h
		goto aw
	}
g:
	goto ar
as:
	m.StepsLeft = b - 1
	cQ = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ay
	}
	al = cQ
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	goto av
ax:
	a1 = aZ
	goto f
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = c5
	goto D
F:
	N = 0
	c7 = m.G1
	if c7 == 2 {
		goto az
	}
	d = L
	a4 = N
	a5 = N
	w = N
aA:
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	o = N
aC:
	dn = m.G1
	if dn == 0 {
		goto aD
	}
	P = a4
	an = a5
aE:
	dp = m.G1
	if P != 0 {
		goto aF
	}
	a8 = 1
aG:
	ao = 0
	dq = m.G1
	if base.B2i32(dq == ao)|base.B2i32(o == ao) != 0 {
		goto aH
	}
	a9 = ao
aI:
	if a9 != 0 {
		goto aJ
	}
	f = an
aK:
	dt = m.G1
	if dt != 0 {
		goto aL
	}
	Q = base.B2i32(f&-3 == 0)
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	x = Q
	ap = w
aO:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(o == 1) != 0 {
		goto aP
	}
	y = ap
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
	S = x
	T = f
aS:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(o == 2) != 0 {
		goto aT
	}
	bd = d
aU:
	i = bd
	p = S
	q = T
	r = y
c:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(o == 3) != 0 {
		goto aV
	}
	U = i
aW:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 4) != 0 {
		goto aX
	}
	be = U
aY:
	dK = m.G1
	if dK == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dU = m.G1
	if dU == 1 {
		j = c
		k = L
		l = am
		n = 3
		goto a
	}
	aq = bf
	goto G
az:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	de = *(*int32)(unsafe.Add(a, uint32(O)+12))
	df = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d = dc
	a4 = dd
	a5 = df
	w = de
	goto aA
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = D
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = C
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bf = 0
	goto h
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	o = dm
	goto aC
aD:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = 127
	a7 = int32(uint32(do)>>22) & a6
	P = base.B2i32(a7 != a6)
	an = a7
	goto aE
aF:
	a8 = dp
	goto aG
aH:
	a9 = a8
	goto aI
aJ:
	m.StepsLeft = b - 1
	dr = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = d
		A = P
		B = an
		C = w
		D = 0
		goto b
	}
	f = dr
	goto aK
aL:
	Q = P
	goto aM
aN:
	if Q != 0 {
		i = d
		p = Q
		q = f
		r = w
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[98]))
	if R == f {
		i = d
		p = R
		q = f
		r = w
		goto c
	}
	m.StepsLeft = b - 1
	ba = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	bb = base.B2i32(ba == 0)
	if ba == 0 {
		i = d
		p = R
		q = f
		r = bb
		goto c
	}
	x = R
	ap = bb
	goto aO
aP:
	m.StepsLeft = b - 1
	dw = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dx = m.G1
	if dx == bc {
		z = d
		A = x
		B = f
		C = ap
		D = bc
		goto b
	}
	y = dw
	goto aQ
aR:
	if y != 0 {
		i = d
		p = x
		q = f
		r = y
		goto c
	}
	m.StepsLeft = b - 1
	dz = Fn3575(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dA = Fn3575(m, x)
	a = m.M
	b = m.StepsLeft
	S = dA
	T = dz
	goto aS
aT:
	m.StepsLeft = b - 1
	dC = Fn7566(m, d, T, S)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		z = d
		A = S
		B = T
		C = y
		D = 2
		goto b
	}
	bd = dC
	goto aU
aV:
	m.StepsLeft = b - 1
	dF = Fn4284(m, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		z = i
		A = p
		B = q
		C = r
		D = 3
		goto b
	}
	U = dF
	goto aW
aX:
	m.StepsLeft = b - 1
	dI = Fn7572(m, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		z = U
		A = p
		B = q
		C = r
		D = 4
		goto b
	}
	be = dI
	goto aY
aZ:
	bf = be
	goto h
H:
	bg = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	*(*int32)(unsafe.Add(a, uint32(bg))) = aq
	bh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bi = bh + 16
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	dW = base.B2i32(bj&32 == 0)
	if bj&32 == 0 {
		goto a0
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = dX
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	W = c + 152
	E = dW
	goto I
a0:
	bk = bi
	goto a1
J:
	bl = 4
	m.StepsLeft = b - 1
	dZ = Fn8092(m, 2393, W, -1, 0, bl)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = c
		k = W
		l = E
		n = bl
		goto a
	}
	ar = dZ
	goto K
L:
	X = ar
	goto M
N:
	if X != 0 {
		bv = X
		bw = E
		goto S
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[99]))
	Y = d3
	goto O
P:
	as = 0
	d5 = m.G1
	if d5 == 2 {
		goto a2
	}
	at = Y
	au = 152
	Z = 17967944
	bm = as
	bn = as
a3:
	ef = m.G1
	if ef == 2 {
		goto a4
	}
	bo = as
a5:
	em = m.G1
	if em == 0 {
		goto a6
	}
	aw = bm
	ax = bn
a7:
	er = m.G1
	bq = 0
	if base.B2i32(er == bq)|base.B2i32(bo == bq) != 0 {
		goto a8
	}
	br = Z
a9:
	eu = m.G1
	if eu == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eE = m.G1
	if eE == 1 {
		j = c
		k = Y
		l = E
		n = 5
		goto a
	}
	H = bs
	goto Q
a2:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	eb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(F)+16))
	at = ea
	au = eb
	Z = ec
	bm = ee
	bn = ed
	goto a3
bb:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aw
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	bs = 0
	goto i
a4:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bo = el
	goto a5
a6:
	en = m.G0
	av = en - 16
	m.G0 = av
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bp
	eo = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+328)))
	aw = eq
	ax = av
	goto a7
a8:
	m.StepsLeft = b - 1
	es = Fn4474(m, aw, at, au, Z)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bb
	}
	br = es
	goto a9
ba:
	m.G0 = ax + 16
	bs = br
	goto i
R:
	bt = H + 20
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if eG&1 == 0 {
		goto bc
	}
	ay = bt
bd:
	bu = 144
	base.MemoryCopy(m, ay, c, bu)
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+bu))) = uint8(eI)
	m.G0 = c + 160
	m.StepsLeft = b
	return H
bc:
	eH = *(*int32)(unsafe.Add(a, uint32(bt)))
	ay = eH
	goto bd
T:
	eK = *(*int32)(unsafe.Add(a, _consts[87]))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+148))
	az = eL
	aA = eK
	goto U
V:
	eN = m.G1
	if eN == 2 {
		goto be
	}
	aa = 16798686
	aC = aA
	aD = az
bf:
	eV = m.G1
	if eV == 2 {
		goto bg
	}
	aE = 0
bh:
	e2 = m.G1
	bx = 0
	if base.B2i32(e2 == bx)|base.B2i32(aE == bx) != 0 {
		goto bi
	}
	aF = aa
bj:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aE == 1) != 0 {
		goto bk
	}
bl:
	e7 = m.G1
	if e7 == 0 {
		goto bm
	}
bn:
	fh = m.G1
	if fh == 1 {
		j = az
		k = aA
		l = bw
		n = 6
		goto a
	}
	goto W
be:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aB)))
	eT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aa = eS
	aC = eT
	aD = eU
	goto bf
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bA
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aD
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	goto bn
bg:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aE = e1
	goto bh
bi:
	m.StepsLeft = b - 1
	e3 = Fn4099(m, aa, aC, aD)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bz = aa
		bA = 0
		goto j
	}
	aF = e3
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4122(m, aF)
	a = m.M
	b = m.StepsLeft
	by = 1
	e6 = m.G1
	if e6 == by {
		bz = aF
		bA = by
		goto j
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, bY, bZ, b0, b1, b2, ap, b3, b4, b5, a3, e, a4, b6, b7, b8 int32
	var b9, ca, cb, cc, g, cd, ce, aq, c, ar, cf, a5, cg, ch, u, ci int32
	var a6, cj, a7, ck, cl, as, cm, v, cn, at, co, cp, cq, cr, cs, w int32
	var ct, cu, cv, cw, cx, O, au, av, aw, ax, cy, cz, cA, cB, cC, cD int32
	var cE, cF, a8, a9, cG, cH, ba, cI, cJ, cK, cL, cM, cN, cO, x, cP int32
	var cQ, cR, bb, bc, cS, P, cT, cU, ay, cV, cW, cX, cY, cZ, bd, c0 int32
	var c1, Q, be, c2, c3, c4, c5, c6, c7, c8, bf, c9, bg, l, bh, da int32
	var db, dc, bi, dd, de, az, df, bj, dg, dh, di, dj, dk, dl, dm, bk int32
	var dn, do, dp, bl, dq, bm, dr, ds, bn, R, aA, dt, S, du, dv, dw int32
	var dx, dy, T, dz, dA, dB, dC, d, bo, bp, y, dD, dE, dF, dG, dH int32
	var dI, dJ, p, dK, dL, bq, br, U, aB, dM, bs, aC, dN, bt, dO, dP int32
	var f, dQ, V, dR, W, bu, bv, z, aD, dS, dT, bw, dU, A, dV, dW int32
	var dX, X, Y, dY, dZ, d0, bx, n, q, r, s, d1, d2, d3, Z, d4 int32
	var d5, d6, by, d7, B, C, D, E, F, d8, d9, ea, eb, ec, ed, aa int32
	var ee, ef, eg, bz, eh, aE, ei, ab, ac, t, ej, ad, ek, el, em, en int32
	var eo, aF, ep, eq, er, G, bA, bB, es, et, eu, ev, ew, ex, ey, H int32
	var ez, eA, bC, bD, o, bE, I, eB, eC, eD, bF, eE, eF, aG, eG, ae int32
	var eH, J, eI, eJ, bG, eK, af, eL, bH, eM, ag, eN, eO, eP, aH, eQ int32
	var aI, eR, eS, eT, ah, ai, aj, eU, eV, eW, eX, eY, eZ, aJ, e0, e1 int32
	var e2, bI, e3, aK, e4, ak, e5, e6, e7, aL, e8, al, e9, fa, am, fb int32
	var aM, fc, fd, fe, ff, fg, K, fh, fi, fj, fk, fl, aN, aO, an, bJ int32
	var bK, fm, fn, fo, fp, fq, fr, fs, bL, ft, fu, aP, bM, fv, fw, fx int32
	var aQ, aR, fy, bN, fz, fA, bO, fB, fC, fD, fE, fF, fG, fH, L, fI int32
	var fJ, fK, bP, fL, N, fM, bQ, fN, fO, aS, bR, fP, bS, bT, fQ, fR int32
	var fS, aT, aU, fT, fU, fV, fW, fX, fY, aV, fZ, f0, f1, ao, aW, aX int32
	var f2, f3, f4, f5, f6, f7, f8, aY, f9, bU, ga, gb, aZ, gc, bV, gd int32
	var ge, bW, bX, gf, gg, gh, gi, gj, gk, a0, gl, gm, gn, gp, gq, h int32
	var i, j, k, gr, gs, gt, gu, gv, gw, a1, gx, gy, gz int32
	a2 = 0
	bY = m.G1
	if bY == 2 {
		goto n
	}
	a3 = l0
	e = l1
	a4 = a2
o:
	b6 = m.G1
	if b6 == 2 {
		goto p
	}
	g = a2
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	c = a3
	ar = a4
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	u = ar
u:
	ci = m.G1
	if u != 0 {
		goto v
	}
	a6 = 1
w:
	if a6 != 0 {
		goto x
	}
	v = u
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	P = e
A:
	cT = m.G1
	if cT == 0 {
		goto B
	}
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	bm = P
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	bn = bm
G:
	R = bn
	aA = v
H:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	aE = R
J:
	ei = m.G1
	if ei == 0 {
		goto K
	}
	ac = aE
	t = aA
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	aK = ac
N:
	e4 = m.G1
	if e4 == 0 {
		goto O
	}
	ak = aK
P:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	aL = ak
R:
	e8 = m.G1
	if e8 != 0 {
		goto S
	}
	al = base.B2i32(aL == -1)
T:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
	am = al
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	N = t
X:
	fM = m.G1
	if fM == 0 {
		goto Y
	}
	bS = am
	bT = N
Z:
	fQ = m.G1
	if fQ == 0 {
		goto aa
	}
	aT = c
	aU = bS
ab:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	gq = m.G1
	if gq == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a3 = b3
	e = b5
	a4 = b4
	goto o
a:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = k
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = h
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = j
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	m.StepsLeft = b
	return 0
p:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	g = cc
	goto q
r:
	ce = m.G0
	aq = ce - 160
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+148)) = e
	c = aq
	ar = base.B2i32(e == 0)
	goto s
t:
	if ar != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	cg = base.B2i32(a5&31 == 5)
	if a5&31 == 5 {
		R = e
		aA = cg
		goto H
	}
e:
	ch = *(*int32)(unsafe.Add(a, _consts[97]))
	u = ch
	goto u
v:
	a6 = ci
	goto w
x:
	cj = m.G1
	a7 = 0
	if base.B2i32(cj == a7)|base.B2i32(g == a7) != 0 {
		goto af
	}
	as = u
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
ai:
	v = as
	goto y
af:
	m.StepsLeft = b - 1
	ck = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		h = c
		i = e
		j = u
		k = 0
		goto a
	}
	as = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[97])) = as
	goto ai
z:
	at = 0
	co = m.G1
	if co == 2 {
		goto aj
	}
	O = e
	au = v
	av = at
	aw = at
	ax = e
ak:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto al
	}
	a8 = at
am:
	if base.B2i32(cy == 0)|base.B2i32(a8 == 0) != 0 {
		goto an
	}
	ba = O
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = 1
	cS = m.G1
	if cS == bc {
		h = c
		i = e
		j = v
		k = bc
		goto a
	}
	P = bb
	goto A
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	O = ct
	au = cu
	av = cv
	aw = cw
	ax = cx
	goto ak
aq:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = a9
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ax
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	bb = 0
	goto f
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a8 = cF
	goto am
an:
	a9 = 0
	m.StepsLeft = b - 1
	cG = Fn8637(m, O, au, av, aw, ax, a9)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aq
	}
	ba = cG
	goto ao
ap:
	bb = ba
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto C
D:
	ay = 0
	cV = m.G1
	if cV == 2 {
		goto ar
	}
	Q = c
	be = ay
as:
	c2 = m.G1
	if c2 == 2 {
		goto at
	}
	bf = ay
au:
	c9 = m.G1
	if c9 == 0 {
		goto av
	}
	l = be
	bh = ay
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
ay:
	dc = m.G1
	bi = 0
	if base.B2i32(dc == bi)|base.B2i32(bf == bi) != 0 {
		goto az
	}
	az = l
aA:
	df = m.G1
	if df == 0 {
		goto aB
	}
aC:
	bj = az
aD:
	dg = m.G1
	if dg == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		h = c
		i = P
		j = v
		k = 2
		goto a
	}
	bm = bl
	goto E
ar:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	Q = c0
	be = c1
	goto as
aF:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Q
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = l
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	bl = 0
	goto g
at:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bf = c8
	goto au
av:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	l = bg
	bh = base.B2i32(bg == 0)
	goto aw
ax:
	if bh != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if db&31 == 5 {
		bj = l
		goto aD
	}
h:
	goto ay
az:
	m.StepsLeft = b - 1
	dd = Fn6094(m, l, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aF
	}
	az = dd
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	goto aC
aE:
	bl = bj
	goto g
F:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = ds
	goto G
I:
	S = 0
	du = m.G1
	if du == 2 {
		goto aG
	}
	d = R
	bo = S
	bp = S
	y = S
aH:
	dD = m.G1
	if dD == 2 {
		goto aI
	}
	p = S
aJ:
	dK = m.G1
	if dK == 0 {
		goto aK
	}
	U = bo
	aB = bp
aL:
	dM = m.G1
	if U != 0 {
		goto aM
	}
	bs = 1
aN:
	aC = 0
	dN = m.G1
	if base.B2i32(dN == aC)|base.B2i32(p == aC) != 0 {
		goto aO
	}
	bt = aC
aP:
	if bt != 0 {
		goto aQ
	}
	f = aB
aR:
	dQ = m.G1
	if dQ != 0 {
		goto aS
	}
	V = base.B2i32(f&-3 == 0)
aT:
	dR = m.G1
	if dR == 0 {
		goto aU
	}
	z = V
	aD = y
aV:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(p == 1) != 0 {
		goto aW
	}
	A = aD
aX:
	dV = m.G1
	if dV == 0 {
		goto aY
	}
	X = z
	Y = f
aZ:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(p == 2) != 0 {
		goto a0
	}
	bx = d
a1:
	n = bx
	q = X
	r = Y
	s = A
c:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(p == 3) != 0 {
		goto a2
	}
	Z = n
a3:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(p == 4) != 0 {
		goto a4
	}
	by = Z
a5:
	d7 = m.G1
	if d7 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eh = m.G1
	if eh == 1 {
		h = c
		i = R
		j = aA
		k = 3
		goto a
	}
	aE = bz
	goto J
aG:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	dA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d = dz
	bo = dA
	bp = dC
	y = dB
	goto aH
b:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = F
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = E
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bz = 0
	goto i
aI:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	p = dJ
	goto aJ
aK:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = 127
	br = int32(uint32(dL)>>22) & bq
	U = base.B2i32(br != bq)
	aB = br
	goto aL
aM:
	bs = dM
	goto aN
aO:
	bt = bs
	goto aP
aQ:
	m.StepsLeft = b - 1
	dO = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		B = d
		C = U
		D = aB
		E = y
		F = 0
		goto b
	}
	f = dO
	goto aR
aS:
	V = U
	goto aT
aU:
	if V != 0 {
		n = d
		q = V
		r = f
		s = y
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[98]))
	if W == f {
		n = d
		q = W
		r = f
		s = y
		goto c
	}
	m.StepsLeft = b - 1
	bu = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	bv = base.B2i32(bu == 0)
	if bu == 0 {
		n = d
		q = W
		r = f
		s = bv
		goto c
	}
	z = W
	aD = bv
	goto aV
aW:
	m.StepsLeft = b - 1
	dT = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dU = m.G1
	if dU == bw {
		B = d
		C = z
		D = f
		E = aD
		F = bw
		goto b
	}
	A = dT
	goto aX
aY:
	if A != 0 {
		n = d
		q = z
		r = f
		s = A
		goto c
	}
	m.StepsLeft = b - 1
	dW = Fn3575(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dX = Fn3575(m, z)
	a = m.M
	b = m.StepsLeft
	X = dX
	Y = dW
	goto aZ
a0:
	m.StepsLeft = b - 1
	dZ = Fn7566(m, d, Y, X)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		B = d
		C = X
		D = Y
		E = A
		F = 2
		goto b
	}
	bx = dZ
	goto a1
a2:
	m.StepsLeft = b - 1
	d2 = Fn4284(m, n)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		B = n
		C = q
		D = r
		E = s
		F = 3
		goto b
	}
	Z = d2
	goto a3
a4:
	m.StepsLeft = b - 1
	d5 = Fn7572(m, Z)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		B = Z
		C = q
		D = r
		E = s
		F = 4
		goto b
	}
	by = d5
	goto a5
a6:
	bz = by
	goto i
K:
	ab = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE
	ac = ab
	t = ab
	goto L
M:
	ad = 0
	ek = m.G1
	if ek == 2 {
		goto a7
	}
	G = ac
	bA = ad
	bB = ad
a8:
	es = m.G1
	if es == 2 {
		goto a9
	}
	H = ad
ba:
	ez = m.G1
	if ez == 0 {
		goto bb
	}
	o = bA
	bE = ad
	I = bB
bc:
	eB = m.G1
	if eB == 0 {
		goto bd
	}
be:
	eD = m.G1
	bF = 0
	if base.B2i32(eD == bF)|base.B2i32(H == bF) != 0 {
		goto bf
	}
	aG = o
bg:
	eG = m.G1
	if eG == 0 {
		goto bh
	}
bi:
	ae = aG
bj:
	eH = m.G1
	if eH != 0 {
		goto bk
	}
	J = I + 12
bl:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(H == 1) != 0 {
		goto bm
	}
	af = ae
bn:
	eL = m.G1
	if eL == 0 {
		goto bo
	}
	ag = af
bp:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(H == 2) != 0 {
		goto bq
	}
br:
	eP = m.G1
	if eP == 0 {
		goto bs
	}
	aH = ag
bt:
	eQ = m.G1
	if eQ == 0 {
		goto bu
	}
	aI = aH
bv:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(H == 3) != 0 {
		goto bw
	}
bx:
	eT = m.G1
	if eT == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e3 = m.G1
	if e3 == 1 {
		h = c
		i = ac
		j = t
		k = 4
		goto a
	}
	aK = bI
	goto N
a7:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	er = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	G = ep
	bA = eq
	bB = er
	goto a8
d:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = aj
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ah
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = I
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	bI = 0
	goto j
a9:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	H = ey
	goto ba
bb:
	eA = m.G0
	bC = eA - 16
	m.G0 = bC
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	o = bD
	bE = base.B2i32(bD == 0)
	I = bC
	goto bc
bd:
	if bE != 0 {
		goto k
	}
	if o&3 != 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	if eC&31 == 5 {
		ae = o
		goto bj
	}
k:
	goto be
bf:
	m.StepsLeft = b - 1
	eE = Fn6094(m, o, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ah = G
		ai = o
		aj = 0
		goto d
	}
	aG = eE
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(G))) = aG
	goto bi
bk:
	J = G
	goto bl
bm:
	m.StepsLeft = b - 1
	eJ = Fn7614(m, ae, J)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eK = m.G1
	if eK == bG {
		ah = J
		ai = ae
		aj = bG
		goto d
	}
	af = eJ
	goto bn
bo:
	if af != 0 {
		aH = af
		goto bt
	}
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eM != 0 {
		aI = bH
		goto bv
	}
	ag = bH
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ah = J
		ai = ag
		aj = 2
		goto d
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	m.G0 = I + 16
	bI = aH
	goto j
bw:
	m.StepsLeft = b - 1
	Fn3993(m, aI, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		ah = J
		ai = aI
		aj = 3
		goto d
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	ak = c + 152
	goto P
Q:
	m.StepsLeft = b - 1
	e6 = Fn8092(m, 2504, ak, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = c
		i = ak
		j = t
		k = 5
		goto a
	}
	aL = e6
	goto R
S:
	al = aL
	goto T
U:
	if al != 0 {
		bS = al
		bT = t
		goto Z
	}
	fa = *(*int32)(unsafe.Add(a, _consts[99]))
	am = fa
	goto V
W:
	aM = 0
	fc = m.G1
	if fc == 2 {
		goto bz
	}
	aN = am
	aO = 152
	an = 17967944
	bJ = aM
	bK = aM
bA:
	fm = m.G1
	if fm == 2 {
		goto bB
	}
	bL = aM
bC:
	ft = m.G1
	if ft == 0 {
		goto bD
	}
	aQ = bJ
	aR = bK
bE:
	fy = m.G1
	bN = 0
	if base.B2i32(fy == bN)|base.B2i32(bL == bN) != 0 {
		goto bF
	}
	bO = an
bG:
	fB = m.G1
	if fB == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fL = m.G1
	if fL == 1 {
		h = c
		i = am
		j = t
		k = 6
		goto a
	}
	N = bP
	goto X
bz:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 20
	fg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aN = fh
	aO = fi
	an = fj
	bJ = fl
	bK = fk
	goto bA
bI:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aQ
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	bP = 0
	goto l
bB:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bL = fs
	goto bC
bD:
	fu = m.G0
	aP = fu - 16
	m.G0 = aP
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bM
	fv = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+12)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+328)))
	aQ = fx
	aR = aP
	goto bE
bF:
	m.StepsLeft = b - 1
	fz = Fn4474(m, aQ, aN, aO, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bI
	}
	bO = fz
	goto bG
bH:
	m.G0 = aR + 16
	bP = bO
	goto l
Y:
	bQ = N + 20
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if fN&1 == 0 {
		goto bJ
	}
	aS = bQ
bK:
	bR = 144
	base.MemoryCopy(m, aS, c, bR)
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+bR))) = uint8(fP)
	m.G0 = c + 160
	m.StepsLeft = b
	return N
bJ:
	fO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aS = fO
	goto bK
aa:
	fR = *(*int32)(unsafe.Add(a, _consts[87]))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+148))
	aT = fS
	aU = fR
	goto ab
ac:
	fU = m.G1
	if fU == 2 {
		goto bL
	}
	ao = 16798641
	aW = aU
	aX = aT
bM:
	f2 = m.G1
	if f2 == 2 {
		goto bN
	}
	aY = 0
bO:
	f9 = m.G1
	bU = 0
	if base.B2i32(f9 == bU)|base.B2i32(aY == bU) != 0 {
		goto bP
	}
	aZ = ao
bQ:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(aY == 1) != 0 {
		goto bR
	}
bS:
	ge = m.G1
	if ge == 0 {
		goto bT
	}
bU:
	gp = m.G1
	if gp == 1 {
		h = aT
		i = aU
		j = bT
		k = 7
		goto a
	}
	goto ad
bL:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 12
	fY = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ao = fZ
	aW = f0
	aX = f1
	goto bM
m:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = bX
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bW
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aX
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 12
	goto bU
bN:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	aY = f8
	goto bO
bP:
	m.StepsLeft = b - 1
	ga = Fn4099(m, ao, aW, aX)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		bW = ao
		bX = 0
		goto m
	}
	aZ = ga
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4122(m, aZ)
	a = m.M
	b = m.StepsLeft
	bV = 1
	gd = m.G1
	if gd == bV {
		bW = aZ
		bX = bV
		goto m
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4569(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bb, bc, bd, be, bf, d, bg, bh, bi, bj, bk, bl, bm, bn, I int32
	var ae, af, J, ag, K, L, N, bo, bp, bq, br, bs, bt, bu, O, bv int32
	var bw, ah, bx, by, h, p, f, bz, q, bA, ai, i, bB, bC, bD, bE int32
	var bF, r, bG, bH, bI, bJ, s, aj, ak, al, bK, bL, bM, bN, bO, bP int32
	var bQ, am, bR, bS, P, an, ao, ap, aq, ar, bT, t, bU, as, u, at int32
	var v, bV, au, bW, av, aw, ax, ay, az, bX, Q, R, bY, aA, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, w, b7, b8, b9, ca, aB, cb, aC, aD, aE int32
	var S, T, cc, aF, U, V, aG, aH, g, W, cd, ce, aI, cf, j, x int32
	var cg, ch, ci, aJ, aK, aL, X, y, k, aM, cj, Y, Z, aN, ck, aa int32
	var ab, aO, z, ac, A, cl, l, B, cm, cn, n, C, co, cp, aP, cq int32
	var cr, cs, ct, aQ, cu, aR, aS, aT, D, E, aU, o, cv, aV, cw, cx int32
	var cy, cz, cA, aW, aX, aY, cB, aZ, F, a0, G, a1, cC, cD, cE, cF int32
	var H, cG, cH, ad, cI, a2, cJ, a3, a4, a5, a6, a7, a8, a9, ba, cK int32
	var cL, cM, cN, cO, cP, e, cQ, cR, cS int32
	var cT int64
	_, _ = ch, cy
	c = 0
	bb = m.G1
	if bb == 2 {
		goto i
	}
	I = c
	ae = c
	af = c
	J = c
	ag = c
	K = c
	L = c
	N = c
j:
	bo = m.G1
	if bo == 2 {
		goto k
	}
	O = c
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	h = ae
	p = af
	f = ag
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	q = p
p:
	bA = m.G1
	ai = 0
	if base.B2i32(bA == ai)|base.B2i32(O == ai) != 0 {
		goto q
	}
r:
	aB = q
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	aE = I
	S = aB
	T = N
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	aF = J
	U = L
w:
	V = aE
	aG = h
	aH = S
	g = aF
	W = K
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto y
	}
	j = aG
	x = aH
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	D = V
	E = j
	aU = x
	o = W
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(O == 1) != 0 {
		goto C
	}
D:
	cx = m.G1
	if cx == 0 {
		goto E
	}
	aW = D
	aX = E
	aY = o
F:
	cB = m.G1
	if cB != 0 {
		goto G
	}
	aZ = g + 1
H:
	F = aW
	a0 = aX
	G = aZ
	a1 = aY
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
b:
	cE = m.G1
	if cE == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 32
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = bg
	ae = bn
	af = bh
	J = bi
	ag = bj
	K = bk
	L = bm
	N = bl
	goto j
c:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a8
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 32
	m.StepsLeft = b
	return
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	O = bu
	goto l
m:
	bw = m.G0
	ah = bw - 16
	m.G0 = ah
	bx = *(*int32)(unsafe.Add(a, _consts[33]))
	by = *(*int32)(unsafe.Add(a, _consts[32]))
	h = by
	p = bx
	f = ah
	goto n
o:
	if p != 0 {
		aB = p
		goto s
	}
	q = f + 8
	goto p
q:
	i = 0
	bB = m.G1
	if bB == 2 {
		goto M
	}
	s = q
	aj = i
	ak = i
	al = i
N:
	bK = m.G1
	if bK == 2 {
		goto O
	}
	am = i
P:
	bR = m.G1
	if bR == 0 {
		goto Q
	}
	as = i
	u = aj
	at = ak
	v = al
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	R = at
T:
	bY = m.G1
	aA = 0
	if base.B2i32(bY == aA)|base.B2i32(am == aA) != 0 {
		goto U
	}
d:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
e:
	ca = m.G1
	if ca == 1 {
		a3 = I
		a4 = h
		a5 = q
		a6 = J
		a7 = K
		a8 = L
		a9 = N
		ba = 0
		goto c
	}
	goto r
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = bG
	aj = bJ
	ak = bH
	al = bI
	goto N
W:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	goto e
O:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	am = bQ
	goto P
Q:
	bS = m.G0
	P = bS - 16
	m.G0 = P
	an = *(*int32)(unsafe.Add(a, _consts[32]))
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	if ao != 0 {
		t = ao
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if ar == aq {
		t = aq
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	t = bT
f:
	bU = *(*int32)(unsafe.Add(a, uint32(an+44)))
	as = base.B2i32(t != bU)
	u = P
	at = t
	v = an
	goto R
S:
	if as == 0 {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, _consts[33]))
	if aw != 0 {
		Q = aw
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if az == ay {
		Q = ay
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(az+12)))
	Q = bX
g:
	R = Q
	goto T
X:
	au = v + 48
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bW + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	goto d
U:
	m.StepsLeft = b - 1
	Fn9086(m, R, v, s)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto W
	}
	goto d
V:
	m.G0 = u + 16
	goto e
t:
	aC = h + 584
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = aD
	S = base.B2i32(aD == 0)
	T = aC
	goto u
v:
	if S != 0 {
		goto b
	}
	aF = 0
	U = h + 580
	goto w
y:
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	aI = ce + g*12
	cf = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	j = aI
	x = cf
	goto z
A:
	if x != 0 {
		aW = V
		aX = j
		aY = W
		goto F
	}
	ch = 18720528
	ci = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = ci + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	aL = aK + 584
	X = *(*int32)(unsafe.Add(a, uint32(aL)))
	if X == 0 {
		aa = j
		ab = x
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(aK+580)))
	k = y
	aM = X
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if cj != aJ {
		goto Z
	}
	Z = X - 1
	aN = Z*12 + y
	ck = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ck
	cT = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cT
	*(*int32)(unsafe.Add(a, uint32(aL))) = Z
	aa = Z
	ab = y
h:
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	if aO == 0 {
		goto aa
	}
	l = aO
	B = aa
ab:
	if l == 0 {
		n = l
		C = B
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[34]))
	if cm != 0 {
		n = l
		C = B
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l+328)))
	aS = B
	aT = cn
ac:
	D = aT
	E = aS
	aU = ab
	o = aJ
	goto B
Z:
	Y = aM - 1
	if Y != 0 {
		k = k + 12
		aM = Y
		goto Y
	}
	aa = Y
	ab = y
	goto h
a:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if co == 1 {
		goto ad
	}
ae:
	if n == 0 {
		goto af
	}
	aQ = n + 328
ag:
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cu
ah:
	aS = C
	aT = aR
	goto ac
aa:
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	ac = 0
	if z == ac {
		n = ac
		C = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if A == 0 {
		n = ac
		C = A
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A+12)))
	l = cl
	B = A
	goto ab
ad:
	cp = *(*int32)(unsafe.Add(a, _consts[32]))
	aP = cp + 616
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cq != 0 {
		aQ = aP
		goto ag
	}
	goto ae
af:
	cr = *(*int32)(unsafe.Add(a, _consts[32]))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+32)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+328)))
	aR = ct
	goto ah
C:
	m.StepsLeft = b - 1
	Fn4567(m, D, o)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cw = m.G1
	if cw == aV {
		a3 = D
		a4 = E
		a5 = aU
		a6 = g
		a7 = o
		a8 = U
		a9 = T
		ba = aV
		goto c
	}
	goto D
E:
	cy = 18720528
	cz = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = cz - 1
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	F = cA
	a0 = E
	G = g
	a1 = o
	goto I
G:
	aZ = g
	goto H
J:
	cD = base.B2i32(uint32(G) < uint32(F))
	if uint32(G) < uint32(F) {
		V = F
		aG = a0
		aH = cD
		g = G
		W = a1
		goto x
	}
	goto b
K:
	cF = *(*int32)(unsafe.Add(a, _consts[33]))
	if cF == 0 {
		goto ai
	}
aj:
	m.G0 = f + 16
	goto L
ai:
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	cG = *(*int32)(unsafe.Add(a, uint32(H+184)))
	cH = *(*int32)(unsafe.Add(a, uint32(H+44)))
	if cG == cH {
	}
	ad = H + 48
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	a2 = cI - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a2
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a2
	cJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cJ == 0 {
		goto ak
	}
al:
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(H+44))) = 0
	goto al
}
func Fn4712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, aC, c, i int32
	var e, ad, f, q, z, aD, aE, aF, aG, aH, aI, aJ, r, aK, A, aL int32
	var ae, af, aM, T, B, aN, U, d, aO, aP, ag, ah, aQ, C, V, aR int32
	var W, aS, aT, aU, j, aV, ai, X, Y, aj, ak, Z, aW, al, k, l int32
	var n, D, E, F, s, aX, am, aY, aZ, t, an, ao, o, a0, a1, a2 int32
	var G, H, a3, ap, a4, a5, u, v, w, I, a6, aa, a7, aq, a8, J int32
	var x, a9, ba, K, bb, bc, bd, y, be, bf, bg, ab, ac, bh, bi, bj int32
	var bk, L, N, O, P, Q, R, S, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
	var bu int64
	p = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	c = l0
	i = l1
	e = l2
	ad = p
	f = p
	q = p
	z = p
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	r = p
h:
	aK = m.G1
	if aK != 0 {
		goto i
	}
	A = base.B2i32(c == 0)
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	T = A
	B = z
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	D = T
	E = f
	F = q
	s = B
n:
	aX = m.G1
	am = 0
	if base.B2i32(aX == am)|base.B2i32(r == am) != 0 {
		goto o
	}
p:
	aZ = m.G1
	if aZ == 0 {
		u = D
		v = E
		w = F
		I = s
		goto c
	}
	t = D
	an = E
	ao = F
	o = s
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	G = an
	H = ao
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
w:
	u = t
	v = G
	w = H
	I = o
c:
	a6 = m.G1
	if a6 != 0 {
		goto x
	}
	aa = base.B2i32(i == 0)
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	J = aa
	x = I
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	K = J
C:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	y = K
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	ab = e
	ac = u
I:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
d:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c = aw
	i = ax
	e = ay
	ad = az
	f = aC
	q = aA
	z = aB
	goto f
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = S
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 28
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	r = aJ
	goto h
i:
	A = ad
	goto j
k:
	if A != 0 {
		u = A
		v = f
		w = q
		I = z
		goto c
	}
	ae = c & 3
	if ae != 0 {
		u = ae
		v = f
		w = q
		I = z
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	T = af
	B = aM
	goto l
m:
	if B != 0 {
		t = T
		an = f
		ao = q
		o = B
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(U+16))))
	aO = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		k = d
		l = f
		n = aO
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	ag = 0
	ah = base.B2i32(aP == ag)
	if ah == ag {
		goto N
	}
	aT = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		k = aT
		l = f
		n = ah
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	j = aU
O:
	bu = *(*int64)(unsafe.Add(a, uint32(j+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = base.I32_wrap_i64(int64(uint64(bu*base.I64_extend_i32_u(c-aV)) >> 48))
	X = int32(1) << (uint(ai) % 32)
	Y = j + int32(uint32(ai)>>3)&8188 + 1852
	aj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X&aj != 0 {
		k = j
		l = X
		n = Y
		goto a
	}
	ak = int32(int64(X) | int64(aj))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak
	Z = j + 24
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	al = aW + 1
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(al)
	k = Z
	l = ak
	n = al
a:
	D = k
	E = l
	F = n
	s = U
	goto n
N:
	aQ = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		k = d
		l = f
		n = aQ
		goto a
	}
	C = 0
	V = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aR = *(*int32)(unsafe.Add(a, uint32(V+36)))
	W = base.B2i32(U != aR)
	aS = base.B2i32(base.B2i32(d&128 == C)&W == C)
	if base.B2i32(d&128 == C)&W == C {
		j = V
		goto O
	}
	k = V
	l = W
	n = aS
	goto a
o:
	m.StepsLeft = b - 1
	Fn4512(m, s, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		L = c
		N = e
		O = D
		P = E
		Q = F
		R = s
		S = 0
		goto b
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	G = a2
	H = a1
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, c, H)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a4 = m.G1
	if a4 == ap {
		L = c
		N = e
		O = t
		P = G
		Q = H
		R = o
		S = ap
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	goto w
x:
	aa = c
	goto y
z:
	if aa != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	J = a8
	x = aq
	goto A
B:
	if J != 0 {
		y = J
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	K = ba
	goto C
D:
	m.StepsLeft = b - 1
	Fn4512(m, K, i)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		L = K
		N = e
		O = u
		P = v
		Q = w
		R = x
		S = 2
		goto b
	}
	goto E
F:
	m.StepsLeft = b
	return 0
H:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = bg
	ac = bf
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, i, ab)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		L = y
		N = ab
		O = ac
		P = v
		Q = w
		R = x
		S = 3
		goto b
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	goto d
M:
	m.StepsLeft = b
	return 0
}
func Fn4941(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a8, a9, ba, bb, bc, j, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var c, aP, aQ, D, E, F, G, H, I, bm, bn, bo, bp, bq, br, bs int32
	var o, bt, aR, p, q, bu, ag, aS, aT, aU, aV, e, f, J, d, r int32
	var aW, g, L, bv, bw, K, bx, by, aX, bz, N, l, n, bA, aY, bB int32
	var bC, h, bD, ah, O, bE, aZ, bF, a0, bG, bH, P, bI, ai, aj, bJ int32
	var bK, ak, bL, bM, a1, s, Q, a2, R, bN, a3, S, a4, al, am, an int32
	var bO, a5, ao, ap, aq, ar, as, at, au, bP, T, bQ, bR, bS, bT, bU int32
	var bV, U, bW, bX, bY, bZ, av, aw, ax, ay, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, a6, a7, b8, b9, ca, cb, cc, cd, ce, cf, cg, V, ch, ci int32
	var cj, ck, W, X, Y, Z, aa, ab, ac, ad, cl, az, aA, aB, aC, aD int32
	var aE, aF, aG, cm, cn, ae, co, cp, cq, af, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, cr, cs, ct, t, u, v, w, x, y, z, A, B, C, cu int32
	var cv, cw, cx, cy, cz, k, cA, cB, cC int32
	_ = b8
	i = 0
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	c = l0
	aP = i
	aQ = i
	D = i
	E = i
	F = i
	G = i
	H = i
	I = i
g:
	bm = m.G1
	if bm == 2 {
		goto h
	}
	o = i
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	p = aP
	q = aQ
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	aT = q
	aU = E
	aV = F
	e = G
	f = H
m:
	J = p
	d = aT
	r = D
	aW = aU
	g = aV
	L = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto o
	}
	K = aW
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	N = J
	l = K
	n = L
r:
	bA = m.G1
	aY = 0
	if base.B2i32(bA == aY)|base.B2i32(o == aY) != 0 {
		goto s
	}
	h = N
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	O = r
v:
	bE = m.G1
	if O != 0 {
		goto w
	}
	aZ = 1
x:
	if aZ != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH != 0 {
		goto A
	}
	P = base.B2i32(h == 0)
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	aj = P
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
F:
	ak = aj
c:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	a1 = h
H:
	s = a1
	Q = ak
	a2 = l
	R = n
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
	al = d
	am = a2
	an = g
K:
	bO = m.G1
	if bO == 0 {
		W = s
		X = al
		Y = Q
		Z = am
		aa = an
		ab = e
		ac = f
		ad = R
		goto b
	}
	a5 = s
	ao = al
	ap = Q
	aq = am
	ar = an
	as = e
	at = f
	au = R
L:
	bP = m.G1
	if bP != 0 {
		goto M
	}
	T = c + 16
N:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
P:
	W = T
	X = ao
	Y = ap
	Z = aq
	aa = ar
	ab = as
	ac = at
	ad = au
b:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	az = W
	aA = X
	aB = Y
	aC = Z
	aD = aa
	aE = ab
	aF = ac
	aG = ad
R:
	cm = m.G1
	if cm == 0 {
		goto S
	}
	ae = c
T:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(o == 4) != 0 {
		goto U
	}
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	af = ae
	aH = az
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
d:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 5) != 0 {
		goto X
	}
Y:
	ct = m.G1
	if ct == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = bd
	aP = bl
	aQ = be
	D = bf
	E = bg
	F = bh
	G = bj
	H = bi
	I = bk
	goto g
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = C
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = B
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 36
	m.StepsLeft = b
	return 0
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	o = bs
	goto i
j:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aR
	q = aR & 32768
	goto k
l:
	if q != 0 {
		a5 = p
		ao = q
		ap = D
		aq = E
		ar = F
		as = G
		at = H
		au = I
		goto L
	}
	if p&983040 == 0 {
		W = p
		X = q
		Y = D
		Z = E
		aa = F
		ab = G
		ac = H
		ad = I
		goto b
	}
	if p&15728640 == 0 {
		W = p
		X = q
		Y = D
		Z = E
		aa = F
		ab = G
		ac = H
		ad = I
		goto b
	}
	ag = 0
	aS = base.B2i32(c&3 == ag)
	aT = c + 20
	aU = aS
	aV = ag
	e = c + 16
	f = aS & base.B2i32(c != ag)
	goto m
o:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g+e))))
	K = base.B2i32(bw == 0)
	goto p
q:
	if K != 0 {
		s = J
		Q = r
		a2 = K
		R = L
		goto I
	}
	if J&32768 != 0 {
		az = J
		aA = d
		aB = r
		aC = K
		aD = g
		aE = e
		aF = f
		aG = L
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = d + 4
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	N = bz
	l = aX
	n = by
	goto r
s:
	m.StepsLeft = b - 1
	bB = Fn8777(m, N)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		t = c
		u = N
		v = d
		w = r
		x = l
		y = g
		z = e
		A = f
		B = n
		C = 0
		goto a
	}
	h = bB
	goto t
u:
	if f == 0 {
		af = c
		aH = h
		aI = d
		aJ = r
		aK = l
		aL = g
		aM = e
		aN = f
		aO = n
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&2048 != 0 {
		af = c
		aH = h
		aI = d
		aJ = ah
		aK = l
		aL = g
		aM = e
		aN = f
		aO = n
		goto d
	}
	O = base.B2i32(ah&16415 != 16389)
	goto v
w:
	aZ = bE
	goto x
y:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(o == 1) != 0 {
		goto aa
	}
ab:
	goto z
aa:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bG = m.G1
	if bG == a0 {
		t = c
		u = h
		v = d
		w = O
		x = l
		y = g
		z = e
		A = f
		B = n
		C = a0
		goto a
	}
	goto ab
A:
	P = O
	goto B
C:
	if P != 0 {
		ak = P
		goto c
	}
	ai = h & 3
	if ai != 0 {
		ak = ai
		goto c
	}
	aj = ai
	goto D
E:
	m.StepsLeft = b - 1
	Fn4467(m, c, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		t = c
		u = h
		v = d
		w = aj
		x = l
		y = g
		z = e
		A = f
		B = n
		C = 2
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = bM
	goto H
J:
	a3 = d + 8
	S = g + 1
	a4 = base.B2i32(uint32(S) < uint32(int32(uint32(s)>>20)&15))
	if uint32(S) < uint32(int32(uint32(s)>>20)&15) {
		J = s
		d = a3
		r = Q
		aW = a4
		g = S
		L = R
		goto n
	}
	al = a3
	am = a4
	an = S
	goto K
M:
	T = a5
	goto N
O:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	av = T
	aw = 2780
	ax = 2781
	ay = c
ad:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto ae
	}
	a6 = 0
af:
	if base.B2i32(b0 == 0)|base.B2i32(a6 == 0) != 0 {
		goto ag
	}
ah:
	ca = m.G1
	if ca == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		t = c
		u = T
		v = ao
		w = ap
		x = aq
		y = ar
		z = as
		A = at
		B = au
		C = 3
		goto a
	}
	goto P
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	bX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	av = bW
	aw = bX
	ax = bY
	ay = bZ
	goto ad
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(V))) = av
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ay
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	goto e
ae:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	a6 = b7
	goto af
ag:
	a7 = 1
	m.StepsLeft = b - 1
	b8 = Fn7479(m, av, aw, ax, ay, a7)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == a7 {
		goto ai
	}
	goto ah
Q:
	m.StepsLeft = b
	return c
S:
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
	ae = cn
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16841877, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		t = ae
		u = az
		v = aA
		w = aB
		x = aC
		y = aD
		z = aE
		A = aF
		B = aG
		C = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn4103(m, af)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		t = af
		u = aH
		v = aI
		w = aJ
		x = aK
		y = aL
		z = aM
		A = aN
		B = aO
		C = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5022(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bp, bq, br, bs, bt, x, bu, bv, bw, bx, c, f, ax, h, by int32
	var bz, bA, bB, bC, bD, bE, g, bF, y, bG, bH, bI, z, bJ, bK, ay int32
	var bL, bM, az, A, E, bN, aA, aB, bO, bP, bQ, bR, W, bS, aC, aD int32
	var aE, aF, aG, F, G, H, bT, aH, bU, i, bV, bW, bX, bY, bZ, j int32
	var b0, b1, b2, b3, b4, b5, d, aI, X, aJ, aK, aL, b6, b7, b8, b9 int32
	var ca, cb, cc, aM, cd, ce, cf, cg, aN, aO, ch, Y, aP, Z, ci, aQ int32
	var aR, I, B, aa, aS, cj, ck, cl, ab, cm, aT, cn, co, cp, cq, ac int32
	var aU, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, k, cB, cC, cD, aV int32
	var cE, cF, cG, aW, aX, aY, aZ, a0, J, K, L, cH, a1, cI, l, cJ int32
	var cK, cL, cM, cN, n, cO, cP, cQ, cR, cS, cT, e, a2, ad, a3, a4 int32
	var a5, cU, cV, cW, cX, cY, cZ, c0, a6, c1, c2, c3, c4, a7, a8, c5 int32
	var ae, a9, af, c6, ba, bb, N, C, ag, bc, c7, c8, c9, ah, da, bd int32
	var db, dc, dd, de, ai, be, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var o, dp, dq, dr, ds, dt, du, bf, bg, O, P, Q, R, dv, bh, aj int32
	var ak, al, dw, dx, S, dy, dz, dA, am, an, ao, ap, dB, aq, dC, dD int32
	var dE, dF, dG, bi, dH, dI, bj, bk, dJ, dK, dL, dM, dN, dO, dP, bl int32
	var dQ, dR, ar, bm, as, at, dS, bn, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var bo, d1, d2, d3, d4, d5, d6, au, d7, d8, d9, p, q, r, s, t int32
	var ea, eb, ec, ed, ee, ef, D, eg, eh, ei int32
	var ej, u, T, ek, v, U, av, aw, w int64
	V = 0
	bp = m.G1
	if bp == 2 {
		goto i
	}
	c = l0
	f = l1
	ax = V
	h = V
	u = 0
j:
	by = m.G1
	if by == 2 {
		goto k
	}
	g = V
l:
	bF = m.G1
	if bF != 0 {
		goto m
	}
	y = base.B2i32(c == 0)
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	z = y
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	A = z
	E = h
	T = u
r:
	bN = m.G1
	aA = 0
	if base.B2i32(bN == aA)|base.B2i32(g == aA) != 0 {
		goto s
	}
	v = T
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	F = f
	G = A
	H = E
v:
	bT = m.G1
	if H != 0 {
		goto w
	}
	aH = 1
x:
	if aH != 0 {
		goto y
	}
z:
	cG = m.G1
	if cG == 0 {
		goto A
	}
	J = F
	K = G
	L = H
B:
	cH = m.G1
	if L != 0 {
		goto C
	}
	a1 = 1
D:
	if a1 != 0 {
		goto E
	}
F:
	du = m.G1
	if du == 0 {
		goto G
	}
	bg = c
H:
	O = bg
	P = J
	Q = K
	R = L
	U = v
b:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	bh = O
	aj = P
	ak = Q
	al = R
	av = U
J:
	dw = m.G1
	if dw == 0 {
		goto K
	}
	S = bh
L:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	am = S
	an = aj
	ao = ak
	ap = al
	aw = av
P:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	au = am
T:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	d9 = m.G1
	if d9 == 0 {
		goto W
	}
	m.StepsLeft = b
	return
i:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ej = *(*int64)(unsafe.Add(a, uint32(x)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bu
	f = bx
	ax = bv
	h = bw
	u = ej
	goto j
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = t
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = w
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	m.StepsLeft = b
	return
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	g = bE
	goto l
m:
	y = ax
	goto n
o:
	if y != 0 {
		bh = c
		aj = f
		ak = y
		al = h
		av = u
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bH < 0 {
		am = c
		an = f
		ao = y
		ap = h
		aw = u
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+56)))
	z = base.B2i32(bI == 0)
	goto p
q:
	if z != 0 {
		O = c
		P = f
		Q = z
		R = h
		U = u
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if bK&32 != 0 {
		O = c
		P = f
		Q = z
		R = h
		U = u
		goto b
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ay
	bL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(c+56)))
	az = ay - bM
	A = bL
	E = az
	T = base.I64_extend_i32_s(az)
	goto r
s:
	aB = 1
	m.StepsLeft = b - 1
	ek = Fn9701(m, A, T, aB)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aB {
		p = c
		q = f
		r = A
		s = E
		w = T
		t = 0
		goto a
	}
	v = ek
	goto t
u:
	if 0 <= v {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[87]))
	if bQ == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[87]))
	if bR == 70 {
		goto X
	}
	aD = A
	aE = E
Y:
	if f == 0 {
		O = c
		P = f
		Q = aD
		R = aE
		U = v
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	aF = c + 84
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aF
	G = aG
	H = base.B2i32(aG == 0)
	goto v
X:
	W = c + 12
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	aC = bS | 32
	*(*int32)(unsafe.Add(a, uint32(W))) = aC
	aD = W
	aE = aC
	goto Y
w:
	aH = bT
	goto x
y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
aa:
	cF = m.G1
	if cF == 0 {
		goto ab
	}
ac:
	goto z
Z:
	i = 0
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	d = G
	aI = i
	X = i
	aJ = i
	aK = i
	aL = i
ae:
	b6 = m.G1
	if b6 == 2 {
		goto af
	}
	aM = i
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	Y = aI
	aP = X
	Z = aL
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
	aQ = Y
	aR = aP
	I = aK
ak:
	B = aQ
	aa = aR
	aS = aJ
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto am
	}
	ab = aS
an:
	cm = m.G1
	aT = 0
	if base.B2i32(cm == aT)|base.B2i32(aM == aT) != 0 {
		goto ao
	}
ap:
	co = m.G1
	if co == 0 {
		goto aq
	}
d:
	cs = m.G1
	if cs == 0 {
		goto ar
	}
e:
	aV = 1
	cE = m.G1
	if cE == aV {
		p = c
		q = F
		r = G
		s = H
		w = v
		t = aV
		goto a
	}
	goto aa
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = b0
	aI = b5
	X = b1
	aJ = b2
	aK = b3
	aL = b4
	goto ae
as:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Z
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	goto e
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aM = cc
	goto ag
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if ce != 0 {
		goto at
	}
	aN = X
au:
	aO = d + 60
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	Y = base.B2i32(ch <= 0)
	aP = aN
	Z = aO
	goto ai
at:
	cf = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cg = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn4615(m, cf)
	a = m.M
	b = m.StepsLeft
	aN = cg
	goto au
aj:
	if Y != 0 {
		goto d
	}
	aQ = 16
	aR = 0
	I = d + 48
	goto ak
am:
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+B-16)))
	ab = cl
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8341(m, ab)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto as
	}
	goto ap
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+B-12)))
	m.StepsLeft = b - 1
	Fn4615(m, cq)
	a = m.M
	b = m.StepsLeft
	ac = aa + 1
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	cr = base.B2i32(ac < aU)
	if ac < aU {
		B = B + 24
		aa = ac
		aS = cr
		goto al
	}
	goto d
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn4615(m, ct)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn4615(m, cu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto ac
A:
	aW = c + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		goto av
	}
aw:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = aY
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	aZ = c + 104
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	J = aZ
	K = a0
	L = base.B2i32(a0 == aY)
	goto B
av:
	m.StepsLeft = b - 1
	Fn4615(m, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	goto aw
C:
	a1 = cH
	goto D
E:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 2) != 0 {
		goto ax
	}
ay:
	dt = m.G1
	if dt == 0 {
		goto az
	}
aA:
	goto F
ax:
	l = 0
	cJ = m.G1
	if cJ == 2 {
		goto aB
	}
	e = K
	a2 = l
	ad = l
	a3 = l
	a4 = l
	a5 = l
aC:
	cU = m.G1
	if cU == 2 {
		goto aD
	}
	a6 = l
aE:
	c1 = m.G1
	if c1 == 0 {
		goto aF
	}
	ae = a2
	a9 = ad
	af = a5
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	ba = ae
	bb = a9
	N = a4
aI:
	C = ba
	ag = bb
	bc = a3
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
	ah = bc
aL:
	da = m.G1
	bd = 0
	if base.B2i32(da == bd)|base.B2i32(a6 == bd) != 0 {
		goto aM
	}
aN:
	dc = m.G1
	if dc == 0 {
		goto aO
	}
f:
	dg = m.G1
	if dg == 0 {
		goto aP
	}
g:
	ds = m.G1
	if ds == 1 {
		p = c
		q = J
		r = K
		s = L
		w = v
		t = 2
		goto a
	}
	goto ay
aB:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	cP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = cO
	a2 = cT
	ad = cP
	a3 = cQ
	a4 = cR
	a5 = cS
	goto aC
aQ:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
	goto g
aD:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a6 = c0
	goto aE
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if c2 != 0 {
		goto aR
	}
	a7 = ad
aS:
	a8 = e + 60
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = base.B2i32(c5 <= 0)
	a9 = a7
	af = a8
	goto aG
aR:
	c3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn4615(m, c3)
	a = m.M
	b = m.StepsLeft
	a7 = c4
	goto aS
aH:
	if ae != 0 {
		goto f
	}
	ba = 16
	bb = 0
	N = e + 48
	goto aI
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+C-16)))
	ah = c9
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn8341(m, ah)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aQ
	}
	goto aN
aO:
	dd = *(*int32)(unsafe.Add(a, uint32(N)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+C-12)))
	m.StepsLeft = b - 1
	Fn4615(m, de)
	a = m.M
	b = m.StepsLeft
	ai = ag + 1
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	df = base.B2i32(ai < be)
	if ai < be {
		C = C + 24
		ag = ai
		bc = df
		goto aJ
	}
	goto f
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn4615(m, dh)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn4615(m, di)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	goto g
az:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	goto aA
G:
	bf = c + 112
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = bf
	goto H
I:
	m.StepsLeft = b
	return
K:
	dx = *(*int32)(unsafe.Add(a, _consts[39]))
	S = dx
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		p = S
		q = aj
		r = ak
		s = al
		w = av
		t = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aq = 0
	dC = m.G1
	if dC == 2 {
		goto aT
	}
	bj = aq
	bk = aq
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	bl = aq
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	as = bj
	at = bk
aY:
	dS = m.G1
	bn = 0
	if base.B2i32(dS == bn)|base.B2i32(bl == bn) != 0 {
		goto aZ
	}
a0:
	dU = m.G1
	if dU == 0 {
		goto a1
	}
h:
	d4 = m.G1
	if d4 == 1 {
		p = am
		q = an
		r = ao
		s = ap
		w = aw
		t = 4
		goto a
	}
	goto R
aT:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bi)))
	dI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = dI
	bk = dH
	goto aU
a2:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = at
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = as
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	goto h
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bl = dP
	goto aW
aX:
	dR = m.G0
	ar = dR - 16
	m.G0 = ar
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bm
	as = bm
	at = ar
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn8087(m, as)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto a2
	}
	goto a0
a1:
	m.G0 = at + 16
	goto h
S:
	d6 = *(*int32)(unsafe.Add(a, _consts[39]))
	au = d6
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, au, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		p = au
		q = an
		r = ao
		s = ap
		w = aw
		t = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, f, z, g, A, i, j, e, U, V, W, X, aL, aM, aN int32
	var aO, aP, aQ, aR, l, aS, aT, Y, aU, aV, aW, aX, aY, aZ, o, p int32
	var h, k, B, C, a0, D, a1, I, q, a2, J, Z, a3, a4, K, aa int32
	var a5, a6, L, ab, a7, a8, ac, E, a9, N, ad, r, ba, ae, af, bb int32
	var bc, O, bd, ag, be, F, bf, ah, bg, ai, bh, bi, s, bj, aj, P int32
	var ak, al, am, an, Q, R, bk, G, bl, ao, bm, bn, t, bo, S, T int32
	var bp, ap, aq, ar, bq, as, br, bs, H, bt, at, au, u, v, w, x int32
	var y, bu, bv, bw, bx, by, bz, d, bA, bB, bC int32
	n = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	f = l0
	z = l1
	g = l2
	A = l3
	i = l4
	j = l5
	e = l6
	U = n
	V = n
	W = n
	X = n
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	l = n
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	o = z
	p = A
	h = U
	k = V
	B = W
	C = X
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	r = B
k:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(l == ae) != 0 {
		goto l
	}
m:
	bc = m.G1
	if bc == 0 {
		F = r
		goto n
	}
	O = r
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	F = O
n:
	bf = m.G1
	if j != 0 {
		goto r
	}
	ah = 1
s:
	if ah != 0 {
		goto t
	}
	an = g
	Q = j
	R = e
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	G = an
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	t = R
y:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	aq = G
	ar = Q
A:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	H = f
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 44
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aA
	z = aK
	g = aB
	A = aC
	i = aD
	j = aE
	e = aF
	U = aG
	V = aH
	W = aI
	X = aJ
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = C
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 44
	m.StepsLeft = b
	return
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto g
h:
	aT = m.G0
	Y = aT - 32
	m.G0 = Y
	aU = *(*int32)(unsafe.Add(a, uint32(e+84)))
	aV = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV<<2-4)))
	aX = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aY
	p = aZ
	h = aW
	k = Y
	B = base.B2i32(g == 0)
	C = aX
	goto i
j:
	if B != 0 {
		O = B
		goto o
	}
	D = 0
	a1 = m.G0
	I = a1 - 16
	if 174 < uint32(h) {
		goto F
	}
	q = h
G:
	if q == 0 {
		N = D
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(a2) <= uint32(q) {
		N = D
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	Z = J + 20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if a3&1 == 0 {
		goto H
	}
	K = Z
I:
	aa = int32(uint32(q) >> 9)
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(a5) <= uint32(aa) {
		E = D
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = *(*int32)(unsafe.Add(a, uint32(a6+aa<<2)))
	if L == 0 {
		E = D
		goto c
	}
	ab = L + 20
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if a7&1 != 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a8
K:
	E = ac + q&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = I + 12
	if E == 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	N = a9
b:
	ad = N
M:
	r = ad
	goto k
F:
	q = int32(uint32(h) >> 4)
	goto G
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	K = a4
	goto I
J:
	ac = ab
	goto K
L:
	ad = 0
	goto M
l:
	af = 1
	m.StepsLeft = b - 1
	Fn5604(m, f, C, g, r, i, e, af)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == af {
		u = g
		v = j
		w = e
		x = r
		y = 0
		goto a
	}
	goto m
p:
	m.StepsLeft = b - 1
	Fn5444(m, f, C, i, 0, e)
	a = m.M
	b = m.StepsLeft
	ag = 1
	be = m.G1
	if be == ag {
		u = g
		v = j
		w = e
		x = O
		y = ag
		goto a
	}
	goto q
r:
	ah = bf
	goto s
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto N
	}
	s = e
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	al = g
	am = j
Q:
	an = al
	Q = am
	R = s
	goto u
N:
	ai = 0
	m.StepsLeft = b - 1
	bh = Fn5414(m, f, p, o, 18, ai, ai)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		u = g
		v = j
		w = e
		x = F
		y = 2
		goto a
	}
	s = bh
	goto O
P:
	aj = i + 12
	P = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = P
	*(*int32)(unsafe.Add(a, uint32(aj))) = s
	ak = P + 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = s
	al = ak
	am = P
	goto Q
v:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 7
	G = k + 16
	goto w
x:
	ao = 1
	m.StepsLeft = b - 1
	bm = Fn5417(m, f, p, o, 16, ao, G)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == ao {
		u = G
		v = Q
		w = R
		x = F
		y = 3
		goto a
	}
	t = bm
	goto y
z:
	S = i + 12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = T
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	*(*int32)(unsafe.Add(a, uint32(T+4))) = t
	if h&1 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bp = Fn7945(m, h)
	a = m.M
	b = m.StepsLeft
	ap = bp
S:
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	aq = S
	ar = T
	goto A
R:
	ap = h<<8 | 14
	goto S
B:
	as = 1
	m.StepsLeft = b - 1
	br = Fn5417(m, f, p, o, 38, as, k)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == as {
		u = aq
		v = ar
		w = t
		x = F
		y = 4
		goto a
	}
	H = br
	goto C
D:
	at = i + 12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = au
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	*(*int32)(unsafe.Add(a, uint32(au+4))) = H
	m.G0 = k + 32
	goto E
}
func Fn5536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, c, B int32
	var C, D, ab, ac, E, aV, aW, aX, aY, aZ, a0, a1, ad, a2, ae, r int32
	var s, k, a3, F, l, a4, af, t, a5, ag, ah, G, H, I, a6, a7 int32
	var J, K, L, N, a8, ai, h, a9, ba, bb, bc, bd, d, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, n, u, O, o, aj, ak, al, am, an, bn int32
	var bo, bp, bq, br, bs, bt, v, bu, bv, P, ao, bw, Q, bx, ap, R int32
	var S, w, T, U, by, aq, ar, bz, bA, f, bB, bC, x, bD, bE, as int32
	var bF, bG, bH, bI, bJ, bK, bL, V, W, X, bM, bN, bO, bP, bQ, bR int32
	var e, bS, bT, bU, bV, bW, bX, bY, at, i, au, av, bZ, aw, b0, b1 int32
	var ax, Y, ay, az, aA, aB, b2, b3, aC, b4, b5, Z, aD, y, p, b6 int32
	var b7, aE, aF, aG, b8, aH, b9, ca, aa, z, cb, cc, cd, ce, cf, cg int32
	var j, ch, ci, cj int32
	var A, aI int64
	q = 0
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	c = l0
	B = l1
	C = l2
	D = l3
	ab = q
	ac = q
	E = q
k:
	aV = m.G1
	if aV == 2 {
		goto l
	}
	ad = q
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	J = B
	K = ab
	L = ac
	N = E
o:
	a8 = m.G1
	ai = 0
	if base.B2i32(a8 == ai)|base.B2i32(ad == ai) != 0 {
		goto p
	}
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	at = N
s:
	i = K
	au = L
	av = at
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aO
	B = aU
	C = aP
	D = aQ
	ab = aR
	ac = aS
	E = aT
	goto k
v:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = N
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 28
	m.StepsLeft = b
	return 0
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ad = a1
	goto m
n:
	if c == 0 {
		goto w
	}
	ae = c
	r = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	k = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if k == 0 {
		t = -1
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s+24)))
	F = a3
	l = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a4 == B {
		goto z
	}
	af = l + 1
	if k != af {
		F = F + 4
		l = af
		goto y
	}
	t = -1
e:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+86))))
	if a5&32 == 0 {
		goto A
	}
	ag = r + 1
	ah = *(*int32)(unsafe.Add(a, uint32(s+104)))
	if ah != 0 {
		ae = ah
		r = ag
		goto x
	}
	G = ag
	H = t
	I = k
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6 - -64)))
	J = a7
	K = G
	L = H
	N = I
	goto o
w:
	G = 0
	H = -1
	I = E
	goto f
z:
	if 0 <= l {
		i = r
		au = l
		av = k
		goto t
	}
	t = l
	goto e
A:
	G = r + 1
	H = t
	I = k
	goto f
p:
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto B
	}
	n = c
	u = J
	O = 16949999
	o = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
C:
	bn = m.G1
	if bn == 2 {
		goto D
	}
	v = h
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
	R = aj
	S = ak
	w = al
	T = am
	U = an
G:
	by = m.G1
	aq = 0
	if base.B2i32(by == aq)|base.B2i32(v == aq) != 0 {
		goto H
	}
	f = o
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	x = u
K:
	bD = m.G1
	if bD == 0 {
		goto L
	}
M:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(v == 1) != 0 {
		goto N
	}
a:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(v == 2) != 0 {
		goto O
	}
P:
	bI = m.G1
	if bI == 0 {
		goto b
	}
Q:
	bJ = m.G1
	if bJ == 0 {
		goto R
	}
b:
	bL = m.G1
	if bL == 0 {
		goto S
	}
g:
	bV = m.G1
	if bV == 1 {
		goto v
	}
	goto q
B:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = be
	u = bm
	O = bf
	o = bg
	aj = bh
	ak = bi
	al = bj
	am = bk
	an = bl
	goto C
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = X
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 36
	goto g
D:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	v = bt
	goto E
F:
	bv = m.G0
	P = bv - 16
	m.G0 = P
	ao = n + 8
	bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	Q = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	bx = Fn5667(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = o
	if Q != 6 {
		goto T
	}
	ap = 0
U:
	R = Q
	S = P
	w = ao
	T = ap
	U = bx
	goto G
T:
	ap = Q
	goto U
H:
	ar = 0
	m.StepsLeft = b - 1
	bz = Fn3992(m, T, U, u, -1, ar, O, o)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		V = u
		W = o
		X = ar
		goto c
	}
	f = bz
	goto I
J:
	switch R {
	case 0:
		goto Q
	default:
		goto b
	case 2:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = f
	x = base.B2i32(f == 0)
	goto K
L:
	if x != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn4467(m, n, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		V = x
		W = f
		X = as
		goto c
	}
	goto a
O:
	m.StepsLeft = b - 1
	Fn4161(m, f)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		V = x
		W = f
		X = 2
		goto c
	}
	goto P
R:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 6
	goto b
S:
	m.G0 = S + 16
	goto g
r:
	bX = *(*int32)(unsafe.Add(a, 4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	at = bY
	goto s
u:
	if i == 0 {
		y = c
		goto h
	}
	if i&1 != 0 {
		goto V
	}
	Y = c
	ay = i
W:
	if i == 1 {
		y = Y
		goto h
	}
	az = Y
	aA = ay
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(az+aB)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+104)))
	aC = *(*int32)(unsafe.Add(a, uint32(b3+aB)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+86))))
	if b4&32 != 0 {
		goto Y
	}
	Z = 0
Z:
	aD = aA - 2
	if aD != 0 {
		az = Z
		aA = aD
		goto X
	}
	y = Z
h:
	p = *(*int32)(unsafe.Add(a, uint32(y+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+86))))
	if b6&32 != 0 {
		goto aa
	}
ab:
	aE = 0
	A = *(*int64)(unsafe.Add(a, uint32(p+16)))
	aF = base.I32_wrap_i64(A)
	aI = A & 1
	if aI == 0 {
		goto ac
	}
	aG = p + 17
ad:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b8&64 == 0 {
		z = aE
		goto d
	}
	aH = av - au
	b9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if aI == 0 {
		goto ae
	}
	if A&16384 == 0 {
		aa = 0
		goto i
	}
	aa = base.I32_wrap_i64(int64(uint64(A)>>40))&255 - 1
i:
	if aH != b9-aa {
		z = aE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	z = 1
d:
	m.StepsLeft = b
	return z
V:
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+86))))
	if b0&32 != 0 {
		goto af
	}
	ax = 0
ag:
	Y = ax
	ay = i - 1
	goto W
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(aw+104)))
	ax = b1
	goto ag
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(aC+104)))
	Z = b5
	goto Z
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(p+108)))
	if b7 != y {
		z = 0
		goto d
	}
	goto ab
ac:
	aG = aF
	goto ad
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	aa = ca
	goto i
}
func Fn5696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aN, aO, aP, aQ, aR, aa, aS, aT, F, G, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, ab, a2, a3, a4, a5, a6, i, a7, a8, a9, ba, bb, t int32
	var H, ac, I, J, bc, bd, be, bf, bg, bh, bi, g, bj, bk, ad, c int32
	var bl, ae, u, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, K, L int32
	var v, af, ag, bw, bx, by, bz, bA, bB, bC, ah, bD, bE, N, ai, bF int32
	var bG, bH, O, P, bI, aj, bJ, bK, ak, bL, bM, bN, bO, bP, bQ, bR int32
	var k, bS, bT, bU, al, bV, d, bW, am, bX, an, bY, ao, w, e, Q int32
	var bZ, R, b0, b1, b2, b3, b4, ap, b5, b6, x, aq, b7, b8, b9, ca int32
	var cb, cc, cd, ar, ce, as, f, at, cf, cg, ch, au, ci, cj, S, ck int32
	var av, cl, cm, cn, co, cp, cq, cr, aw, cs, ct, cu, ax, ay, cv, az int32
	var cw, T, aA, cx, cy, aB, cz, y, z, cA, cB, cC, U, l, A, cD int32
	var cE, cF, cG, cH, aC, cI, cJ, V, B, cK, W, cL, cM, cN, cO, cP int32
	var C, cQ, cR, cS, cT, D, X, aD, aE, cU, cV, cW, cX, cY, cZ, c0 int32
	var aF, c1, c2, c3, Y, Z, c4, aG, c5, c6, aH, c7, c8, c9, da, db int32
	var dc, dd, E, de, df, dg, aI, dh, aJ, di, n, o, p, q, r, dj int32
	var dk, dl, dm, dn, do, s, dp, dq, dr, aK, ds, aL, dt, du, dv, dw int32
	var dx, dy, dz, aM, dA, dB, dC int32
	h = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	F = l0
	G = l1
i:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto j
	}
	ab = 0
k:
	if base.B2i32(aU == 0)|base.B2i32(ab == 0) != 0 {
		goto l
	}
	aL = F
m:
	dt = m.G1
	if dt == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	F = aS
	G = aT
	goto i
o:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = F
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = G
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 8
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
	ab = a1
	goto k
l:
	a2 = m.G1
	if a2 == 2 {
		goto p
	}
	t = G
	H = h
	ac = h
	I = h
	J = h
q:
	bc = m.G1
	if bc == 2 {
		goto r
	}
	g = h
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	c = ac
u:
	bl = m.G1
	ae = 0
	if base.B2i32(bl == ae)|base.B2i32(g == ae) != 0 {
		goto v
	}
	d = J
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	w = t
	e = H
	Q = I
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	az = w
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	y = az
	z = Q
C:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	cC = m.G1
	if cC == 0 {
		goto F
	}
	l = y
	A = z
G:
	cD = m.G1
	if cD == 0 {
		goto H
	}
I:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
b:
	cG = m.G1
	if cG == 0 {
		goto K
	}
	V = l
	B = e
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	aJ = B
N:
	di = m.G1
	if di == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ds = m.G1
	if ds == 1 {
		goto o
	}
	aL = aK
	goto m
p:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = a7
	H = bb
	ac = a8
	I = a9
	J = ba
	goto q
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 20
	aK = 0
	goto c
r:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto s
t:
	bk = m.G0
	ad = bk - 16
	m.G0 = ad
	c = ad
	goto u
v:
	u = 0
	bm = m.G1
	if bm == 2 {
		goto P
	}
	K = u
	L = 72
	v = 17969696
	af = u
	ag = u
Q:
	bw = m.G1
	if bw == 2 {
		goto R
	}
	ah = u
S:
	bD = m.G1
	if bD == 0 {
		goto T
	}
	O = af
	P = ag
U:
	bI = m.G1
	aj = 0
	if base.B2i32(bI == aj)|base.B2i32(ah == aj) != 0 {
		goto V
	}
	ak = v
W:
	bL = m.G1
	if bL == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		n = t
		o = H
		p = I
		q = J
		r = 0
		goto a
	}
	d = al
	goto w
P:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	K = br
	L = bs
	v = bt
	af = bv
	ag = bu
	goto Q
Y:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	al = 0
	goto d
R:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = bC
	goto S
T:
	bE = m.G0
	N = bE - 16
	m.G0 = N
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ai
	bF = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+328)))
	O = bH
	P = N
	goto U
V:
	m.StepsLeft = b - 1
	bJ = Fn4474(m, O, K, L, v)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto Y
	}
	ak = bJ
	goto W
X:
	m.G0 = P + 16
	al = ak
	goto d
x:
	am = d + 20
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	an = bX & 1
	if an == 0 {
		goto Z
	}
	ao = am
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	w = c + 12
	e = ao
	Q = an
	goto y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = bY
	goto aa
z:
	R = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	x = w
	aq = R
ac:
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	ar = R
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	f = aq
	at = R
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
ai:
	ch = m.G1
	au = 0
	if base.B2i32(ch == au)|base.B2i32(ar == au) != 0 {
		goto aj
	}
	S = f
ak:
	ck = m.G1
	if ck == 0 {
		goto al
	}
am:
	av = S
an:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = 1
	cv = m.G1
	if cv == ay {
		n = w
		o = e
		p = Q
		q = d
		r = ay
		goto a
	}
	az = ax
	goto A
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x = b5
	aq = b6
	goto ac
ap:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = x
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = f
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	ax = 0
	goto e
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ar = cd
	goto ae
af:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	f = as
	at = base.B2i32(as == 0)
	goto ag
ah:
	if at != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if cg&31 == 5 {
		av = f
		goto an
	}
f:
	goto ai
aj:
	m.StepsLeft = b - 1
	ci = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto ap
	}
	S = ci
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	goto am
ao:
	ax = av
	goto e
B:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = T + 16
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if cx&32 != 0 {
		goto aq
	}
	aB = aA
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(T+12)))
	y = cz
	z = aB
	goto C
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cy
	goto ar
D:
	m.StepsLeft = b - 1
	Fn5437(m, e, d, z, y)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		n = y
		o = e
		p = z
		q = d
		r = 2
		goto a
	}
	goto E
F:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = U
	l = U
	A = base.B2i32(U == 0)
	goto G
H:
	if A != 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4467(m, d, l)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = l
		o = e
		p = A
		q = d
		r = 3
		goto a
	}
	goto b
K:
	cH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	V = cH + cI
	B = cJ
	goto L
M:
	W = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	D = V
	X = B
	aD = W
	aE = W
at:
	cU = m.G1
	if cU == 2 {
		goto au
	}
	aF = W
av:
	c1 = m.G1
	if c1 == 0 {
		goto aw
	}
	Y = aD
	Z = aE
ax:
	c4 = m.G1
	aG = 0
	if base.B2i32(c4 == aG)|base.B2i32(aF == aG) != 0 {
		goto ay
	}
	aH = D
az:
	c7 = m.G1
	if c7 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		n = V
		o = B
		p = A
		q = d
		r = 4
		goto a
	}
	aJ = aI
	goto N
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	cR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = cQ
	X = cR
	aD = cT
	aE = cS
	goto at
aB:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	aI = 0
	goto g
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aF = c0
	goto av
aw:
	c2 = *(*int32)(unsafe.Add(a, _consts[102]))
	c3 = *(*int32)(unsafe.Add(a, _consts[28]))
	Y = c3
	Z = c2
	goto ax
ay:
	m.StepsLeft = b - 1
	c5 = Fn7527(m, Y, D, X, Z)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aB
	}
	aH = c5
	goto az
aA:
	aI = aH
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.G0 = c + 16
	aK = aJ
	goto c
n:
	m.StepsLeft = b
	return aL
}
func Fn5723(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a2, a3, a4, a5, a6, j, a7, a8, a9, ba, bb, bc, d, at, au int32
	var av, S, f, bd, be, bf, bg, bh, bi, bj, g, bk, bl, aw, T, U int32
	var B, bm, bn, ax, bo, bp, ay, bq, br, az, C, c, V, bs, aA, D int32
	var k, t, bt, aB, aC, bu, bv, bw, E, bx, F, by, bz, aD, bA, W int32
	var bB, aE, aF, bC, bD, aG, X, Y, bE, bF, G, bG, aH, H, I, J int32
	var bH, bI, bJ, u, aI, Z, bK, aJ, v, bL, bM, bN, w, bO, K, bP int32
	var bQ, bR, bS, bT, x, bU, bV, bW, bX, bY, h, e, aK, aL, L, bZ int32
	var b0, b1, b2, b3, b4, b5, N, b6, aa, y, b7, O, b8, aM, aN, aO int32
	var ab, ac, b9, aP, ca, cb, P, cc, cd, ce, aQ, cf, ad, cg, l, aR int32
	var ch, aS, aT, ae, aU, ci, Q, af, ag, cj, ck, cl, aV, cm, aW, cn int32
	var co, ah, aX, cp, cq, ai, cr, aY, aZ, z, cs, aj, ak, al, am, an int32
	var ct, cu, cv, cw, cx, cy, A, cz, cA, cB, R, cC, ao, cD, a0, ap int32
	var aq, ar, as, cE, cF, cG, a1, n, o, p, q, r, cH, cI, cJ, cK int32
	var cL, cM, s, cN, cO, cP int32
	i = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	d = l0
	at = i
	au = i
	av = i
	S = i
	f = i
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	g = i
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	C = at
	c = au
	V = av
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	D = C
	k = V
	t = S
o:
	bt = m.G1
	aB = 0
	if base.B2i32(bt == aB)|base.B2i32(g == aB) != 0 {
		goto p
	}
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	E = D
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	F = E
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	W = k
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	aE = F
	aF = W
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	aG = aE
	X = aF
	Y = t
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	G = aG
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
	H = G
	I = X
	J = Y
E:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	bJ = m.G1
	if bJ == 0 {
		goto a
	}
	u = H
	aI = I
	Z = J
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	v = aI
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	w = Z
L:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	ao = u
N:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	ap = ao
	aq = v
	ar = w
	as = f
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
a:
	cG = m.G1
	if cG == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = a7
	at = bc
	au = a8
	av = a9
	S = ba
	f = bb
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = r
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	g = bj
	goto k
l:
	bl = m.G0
	aw = 16
	T = bl - aw
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = *(*int32)(unsafe.Add(a, uint32(d+aw)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if bm&12288 != 4096 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if bn&12288 != 4096 {
		goto e
	}
	ax = 16
	bo = *(*int32)(unsafe.Add(a, uint32(B+ax)))
	bp = *(*int32)(unsafe.Add(a, uint32(U+ax)))
	if bo != bp {
		goto e
	}
	ay = 12
	bq = *(*int32)(unsafe.Add(a, uint32(B+ay)))
	br = *(*int32)(unsafe.Add(a, uint32(U+ay)))
	if bq == br {
		az = 6
		goto S
	}
e:
	az = 0
S:
	C = az
	c = T
	V = B
	goto m
n:
	if C != 0 {
		aG = C
		X = V
		Y = S
		goto A
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	D = c + 8
	k = c + 4
	t = c + 12
	goto o
p:
	aC = 0
	m.StepsLeft = b - 1
	Fn5764(m, d, aC, D, k, t)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		n = D
		o = k
		p = t
		q = f
		r = aC
		goto b
	}
	goto q
r:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = base.B2i32(bw == 0)
	goto s
t:
	if E != 0 {
		aE = E
		aF = k
		goto y
	}
	F = d + 20
	goto u
v:
	m.StepsLeft = b - 1
	bz = Fn4194(m)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bA = m.G1
	if bA == aD {
		n = F
		o = k
		p = t
		q = f
		r = aD
		goto b
	}
	W = bz
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	goto a
z:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 6
	goto a
B:
	bF = *(*int32)(unsafe.Add(a, uint32(d+20)))
	G = bF
	goto C
D:
	switch G {
	case 0:
		goto a
	default:
		u = G
		aI = X
		Z = Y
		goto H
	case 6:
	}
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	H = c + 8
	I = c + 4
	J = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	Fn5764(m, d, 3, H, I, J)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		n = H
		o = I
		p = J
		q = f
		r = 2
		goto b
	}
	goto G
I:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	v = 2
	goto J
K:
	m.StepsLeft = b - 1
	bM = Fn4194(m)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = u
		o = v
		p = Z
		q = f
		r = 3
		goto b
	}
	w = bM
	goto L
M:
	K = 0
	bP = m.G1
	if bP == 2 {
		goto T
	}
	h = u
	e = w
	aK = K
	aL = K
	L = K
U:
	bZ = m.G1
	if bZ == 2 {
		goto V
	}
	N = K
W:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
	aa = aK
	y = aL
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	O = aa
aa:
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	ac = O
ac:
	b9 = m.G1
	aP = 0
	if base.B2i32(b9 == aP)|base.B2i32(N == aP) != 0 {
		goto ad
	}
	P = ac
ae:
	cc = m.G1
	if cc|P == 0 {
		goto af
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(N == 1) != 0 {
		goto ag
	}
	ad = h
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	l = ad
	aR = P
aj:
	ch = m.G1
	if ch == 0 {
		goto ak
	}
	Q = aR
	af = y
	ag = L
al:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(N == 2) != 0 {
		goto am
	}
	aV = af
an:
	cm = m.G1
	if cm == 0 {
		goto ao
	}
	aZ = Q
ap:
	z = aZ
c:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		n = u
		o = v
		p = w
		q = f
		r = 4
		goto b
	}
	ao = R
	goto N
T:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = bU
	e = bY
	aK = bV
	aL = bW
	L = bX
	goto U
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = an
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = am
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	R = 0
	goto d
V:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	N = b5
	goto W
X:
	aa = 6
	y = base.B2i32(h == e)
	goto Y
Z:
	if y != 0 {
		z = aa
		goto c
	}
	O = base.B2i32(e == 0)
	goto aa
ab:
	if O != 0 {
		ab = O
		goto g
	}
	aM = e & 3
	if aM != 0 {
		ab = aM
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = base.B2i32(aN&31 == 5)
	if aN&31 == 5 {
		l = h
		aR = aO
		goto aj
	}
	ab = aO
g:
	ac = ab
	goto ac
ad:
	m.StepsLeft = b - 1
	ca = Fn8734(m, e, 3377)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aj = h
		ak = ac
		al = y
		am = L
		an = 0
		goto f
	}
	P = ca
	goto ae
af:
	R = 0
	goto d
ag:
	m.StepsLeft = b - 1
	ce = Fn3123(m, e, h)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cf = m.G1
	if cf == aQ {
		aj = h
		ak = P
		al = y
		am = L
		an = aQ
		goto f
	}
	ad = ce
	goto ah
ai:
	R = ad
	goto d
ak:
	aS = 0
	aT = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l+aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(e+aT)))
	ci = base.B2i32(ae != aU)
	if ae != aU {
		z = aS
		goto c
	}
	Q = aS
	af = ci
	ag = ae
	goto al
am:
	m.StepsLeft = b - 1
	ck = Fn7639(m, l, e)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aj = l
		ak = Q
		al = af
		am = ag
		an = 2
		goto f
	}
	aV = ck
	goto an
ao:
	if aV == 0 {
		z = Q
		goto c
	}
	aW = l + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cn&32 != 0 {
		goto ar
	}
	ah = aW
as:
	aX = e + 16
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cp&32 != 0 {
		goto at
	}
	ai = aX
au:
	if ai == ah {
		z = 6
		goto c
	}
	m.StepsLeft = b - 1
	cr = Fn9657(m, ah, ai, ag)
	a = m.M
	b = m.StepsLeft
	if cr != 0 {
		goto av
	}
	aY = 6
aw:
	aZ = aY
	goto ap
ar:
	co = *(*int32)(unsafe.Add(a, uint32(aW)))
	ah = co
	goto as
at:
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	ai = cq
	goto au
av:
	aY = 0
	goto aw
aq:
	R = z
	goto d
O:
	if ao == 0 {
		goto ax
	}
	a0 = v
ay:
	ap = c + 8
	aq = a0
	ar = c + 4
	as = c + 12
	goto P
ax:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = w
	a0 = 1
	goto ay
Q:
	m.StepsLeft = b - 1
	Fn5764(m, d, aq, ap, ar, as)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = ap
		o = aq
		p = ar
		q = as
		r = 5
		goto b
	}
	goto a
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 != 0 {
		goto az
	}
aA:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
az:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = a1
	goto aA
}
func Fn6321(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, e, ak, al, am, an, ao, ap, aq, ar, as int32
	var i, j, Q, q, R, r, l, n, o, at, au, av, aw, ax, ay, az int32
	var p, aA, aB, S, aC, J, k, aD, T, U, aE, aF, f, aG, s, aH int32
	var aI, t, aJ, K, V, aK, u, v, aL, aM, aN, b, aO, W, X, Y int32
	var Z, L, N, aa, aP, ab, aQ, aR, w, x, y, O, z, P, aS, aT int32
	var aU, c, aV, ac, aW, aX, A, B, C, D, E, F, G, H, I, aY int32
	var aZ, a0, a1, a2, a3, g, a4, a5, a6 int32
	var ad, a7, a8, ae, a9, ba, bb int64
	h = 0
	af = m.G1
	if af == 2 {
		goto b
	}
	i = l0
	j = l1
	Q = h
	q = h
	R = h
	r = h
	l = h
	n = h
	o = h
c:
	at = m.G1
	if at == 2 {
		goto d
	}
	p = h
e:
	aA = m.G1
	if aA == 0 {
		goto f
	}
	J = Q
	k = R
g:
	aD = m.G1
	T = 0
	if base.B2i32(aD == T)|base.B2i32(p == T) != 0 {
		goto h
	}
	f = J
i:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(p == 1) != 0 {
		goto j
	}
	t = q
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	u = t
	v = r
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(p == 2) != 0 {
		goto n
	}
	b = u
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	w = i
	x = f
	y = k
	O = l
	z = n
	P = o
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 3) != 0 {
		goto r
	}
	c = x
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 36
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = ak
	j = as
	Q = al
	q = am
	R = an
	r = ao
	l = ap
	n = aq
	o = ar
	goto c
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = I
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 36
	m.StepsLeft = d
	return 0
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	p = az
	goto e
f:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if aB&32512 == 17152 {
		S = i + 156
		aC = *(*int32)(unsafe.Add(a, uint32(S)))
		J = S
		k = aC
		goto g
	}
	m.StepsLeft = d
	return j
h:
	U = 1
	m.StepsLeft = d - 1
	aE = Fn4475(m, U, 16)
	a = m.M
	d = m.StepsLeft
	aF = m.G1
	if aF == U {
		A = i
		B = J
		C = q
		D = k
		E = r
		F = l
		G = n
		H = o
		I = 0
		goto a
	}
	f = aE
	goto i
j:
	s = 1
	m.StepsLeft = d - 1
	aH = Fn4475(m, s, s)
	a = m.M
	d = m.StepsLeft
	aI = m.G1
	if aI == s {
		A = i
		B = f
		C = q
		D = k
		E = r
		F = l
		G = n
		H = o
		I = s
		goto a
	}
	t = aH
	goto k
l:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	V = i + 204
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	u = aK
	v = V
	goto m
n:
	m.StepsLeft = d - 1
	aM = Fn5868(m, u, 64, 36)
	a = m.M
	d = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = i
		B = f
		C = u
		D = k
		E = v
		F = l
		G = n
		H = o
		I = 2
		goto a
	}
	b = aM
	goto o
p:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ad
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 16384
	W = 12
	X = b + W
	Y = j + W
	a7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(X))) = a7
	Z = 4
	L = j + Z
	a8 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = a8
	N = i + 208
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 2
	ab = b + 32
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aa
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ&32767 | aP<<15
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N
	x = aR
	y = L
	O = ab
	z = Y
	P = X
	goto q
r:
	m.StepsLeft = d - 1
	aT = Fn5868(m, x, 43, 36)
	a = m.M
	d = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		A = w
		B = x
		C = b
		D = y
		E = v
		F = O
		G = z
		H = P
		I = 3
		goto a
	}
	c = aT
	goto s
t:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	a9 = *(*int64)(unsafe.Add(a, uint32(y)))
	ba = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ba
	*(*int64)(unsafe.Add(a, uint32(c+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c+24))) = j
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW&32767 | aX<<15
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c
	bb = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(P))) = bb
	m.StepsLeft = d
	return b
}
func Fn6384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, c, H, I, J, K, L, N, O, P, Q, R, aG, aH, aI int32
	var aJ, aK, aL, aM, S, aN, T, U, V, W, l, o, v, w, x, i int32
	var n, y, g, p, aO, aP, q, aQ, aR, X, Y, Z, z, A, aS, aa int32
	var ab, aT, aU, B, aV, aW, ac, j, ad, aX, h, k, aY, C, aZ, ae int32
	var af, a0, a1, ag, ah, ai, D, a2, E, aj, F, r, s, a3, ak, G int32
	var al, a4, a5, a6, a7, am, a8, an, ao, t, u, a9, ap, ba, bb, bc int32
	var bd, be, bf, bg, e, bh, bi, bj int32
	f = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	c = l0
	H = l1
	I = f
	J = f
	K = f
	L = f
	N = f
	O = f
	P = f
	Q = f
	R = f
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	S = f
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	V = I
	W = K
	l = N
	o = O
	v = P
	w = Q
	x = R
l:
	i = H
	n = V
	y = J
	g = W
	p = L
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = m.G1
	if aO == 0 {
		goto m
	}
	q = y
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	A = q
p:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(S == aa) != 0 {
		goto q
	}
	B = n
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	ac = B
t:
	j = ac
	ad = A
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	ah = j
	ai = ad
	D = p
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	aj = ah
y:
	F = aj
	r = ai
	s = D
c:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	an = F
	ao = l
A:
	t = an
	u = ao
a:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
C:
	ap = t
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 44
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
	aE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = av
	H = aF
	I = aw
	J = ax
	K = ay
	L = az
	N = aA
	O = aB
	P = aC
	Q = aD
	R = aE
	goto h
F:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 44
	m.StepsLeft = b
	return 0
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = aM
	goto j
k:
	T = c + 40
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = U
	W = 0
	l = U
	o = T
	v = c + 44
	w = c + 240
	x = c + 32
	goto l
m:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	q = base.B2i32(uint32(aP) <= uint32(n))
	goto n
o:
	if q != 0 {
		z = q
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = aR & 64
	if X != 0 {
		z = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = base.B2i32(uint32(Y) < 2)
	if uint32(Y) < 2 {
		j = n
		ad = Z
		goto u
	}
	z = Z
d:
	A = z
	goto p
q:
	ab = 1
	m.StepsLeft = b - 1
	aT = Fn6365(m, c, ab)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == ab {
		goto F
	}
	B = aT
	goto r
s:
	if B == 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(o)))
		ac = aW
		goto t
	}
	m.StepsLeft = b
	return g
v:
	h = j + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if k == 13 {
		goto G
	}
	if i&2 == 0 {
		goto e
	}
	if k != 105 {
		goto e
	}
	i = 0
	n = h
	y = h
	g = g | 2
	p = k
	goto b
G:
	aY = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if uint32(aY) <= uint32(h) {
		F = j
		r = h
		s = 13
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	aZ = base.B2i32(C == 10)
	if C == 10 {
		goto H
	}
	ae = h
I:
	if C == 10 {
		goto J
	}
	af = 13
K:
	F = aZ
	r = ae
	s = af
	goto c
H:
	ae = j + 2
	goto I
J:
	af = 10
	goto K
e:
	a0 = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		ag = a0
		goto f
	}
	a1 = base.B2i32(k != 114)
	if k != 114 {
		ag = a1
		goto f
	}
	i = i & -2
	n = h
	y = h
	g = g | 1
	p = k
	goto b
f:
	ah = ag
	ai = h
	D = k
	goto w
x:
	E = 0
	if D < E {
		t = E
		u = l
		goto a
	}
	aj = E
	goto y
z:
	ak = 0
	if s == 95 {
		t = ak
		u = l
		goto a
	}
	if uint32(s&95-65) < 26 {
		t = ak
		u = l
		goto a
	}
	G = r - 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = G
	al = c + 240
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	a5 = a4 & 65471
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(G) <= uint32(a6) {
		goto L
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a7 != 10 {
		goto M
	}
	am = r - 2
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a8 != 13 {
		ap = g
		goto D
	}
	an = g
	ao = am
	goto A
L:
	m.StepsLeft = b
	return g
M:
	m.StepsLeft = b
	return g
B:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = u
	goto C
E:
	m.StepsLeft = b
	return ap
}
func Fn6493(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aH, aI, aJ, aK, aL, s, aM, aN, aO, aP, aQ, d, ai, t, u int32
	var v, aR, aS, aT, aU, aV, aW, aX, f, aY, o, aZ, a0, aj, ak, S int32
	var w, x, a1, y, al, T, U, V, a2, am, a3, a4, an, W, a5, ao int32
	var a6, ap, a7, G, e, a8, X, a9, ba, bb, bc, bd, z, be, bf, bg int32
	var bh, bi, Y, Z, H, aq, ar, bj, bk, bl, bm, bn, bo, bp, as, bq int32
	var br, aa, at, bs, bt, bu, ab, ac, bv, au, bw, bx, av, by, bz, bA int32
	var bB, bC, bD, bE, A, bF, bG, bH, aw, ax, bI, c, bJ, ay, bK, bL int32
	var I, az, ad, p, B, J, bM, ae, af, bN, bO, ag, bP, aA, ah, C int32
	var q, bQ, bR, bS, bT, aB, bU, K, D, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, L, b3, b4, b5, b6, b7, b8, b9, ca, aC, aD, cb, cc, aE, cd int32
	var ce, cf, cg, ch, ci, aF, cj, ck, cl, cm, cn, aG, co, g, cp, N int32
	var cq, cr, cs, ct, E, O, P, Q, R, cu, cv, cw, h, i, j, k int32
	var l, n, cx, cy, cz, cA, cB, cC, F, cD, cE, cF int32
	r = 0
	aH = m.G1
	if aH == 2 {
		goto h
	}
	d = l0
	ai = r
	t = r
	u = r
	v = r
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	f = r
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	o = base.B2i32(d == 0)
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	S = o
	w = t
	x = u
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	U = S
	V = v
q:
	a2 = m.G1
	am = 0
	if base.B2i32(a2 == am)|base.B2i32(f == am) != 0 {
		goto r
	}
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	an = U
	W = V
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	G = d
	e = an
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	c = x
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	p = G
	B = w
	J = W
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	af = J
C:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	ag = af
e:
	bP = m.G1
	if bP == 0 {
		goto F
	}
	C = B
	q = ag
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
b:
	bT = m.G1
	if bT == 0 {
		goto K
	}
	K = p
	D = C
L:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	g = K
N:
	cp = m.G1
	if cp == 0 {
		goto O
	}
	N = e
P:
	cq = m.G1
	if cq == 0 {
		goto Q
	}
R:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
c:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	E = g
	O = N
	P = D
	Q = c
	R = q
d:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	cw = m.G1
	if cw == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d = aM
	ai = aN
	t = aO
	u = aQ
	v = aP
	goto i
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = n
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = l
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	m.StepsLeft = b
	return 0
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	f = aX
	goto k
l:
	o = ai
	goto m
n:
	if o != 0 {
		E = d
		O = o
		P = t
		Q = u
		R = v
		goto d
	}
	if d&3 != 0 {
		E = d
		O = o
		P = t
		Q = u
		R = v
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 != 12 {
		E = d
		O = o
		P = t
		Q = u
		R = v
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = aj & -2
	S = ak
	w = ak
	x = aj
	goto o
p:
	y = S
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = base.B2i32(y == 18074624)
	if y == 18074624 {
		an = y
		W = al
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if T != 0 {
		y = T
		goto X
	}
	U = T
	V = al
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, w, 18074624)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		h = d
		i = U
		j = w
		k = x
		l = V
		n = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ao = d + 20
	if x&1 == 0 {
		goto Y
	}
	ap = ao
Z:
	a7 = *(*int32)(unsafe.Add(a, _consts[103]))
	G = a7
	e = ap
	goto w
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = a6
	goto Z
x:
	X = 0
	a9 = m.G1
	if a9 == 2 {
		goto aa
	}
	Y = G
	Z = 20
	H = 18074624
	aq = X
	ar = X
ab:
	bj = m.G1
	if bj == 2 {
		goto ac
	}
	as = X
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	ab = aq
	ac = ar
af:
	bv = m.G1
	au = 0
	if base.B2i32(bv == au)|base.B2i32(as == au) != 0 {
		goto ag
	}
	av = H
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	bI = m.G1
	if bI == ax {
		h = G
		i = e
		j = w
		k = x
		l = W
		n = ax
		goto a
	}
	c = aw
	goto y
aa:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Y = be
	Z = bf
	H = bg
	aq = bi
	ar = bh
	goto ab
aj:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ab
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	aw = 0
	goto f
ac:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	as = bp
	goto ad
ae:
	br = m.G0
	aa = br - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = at
	bs = *(*int32)(unsafe.Add(a, uint32(at+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+328)))
	ab = bu
	ac = aa
	goto af
ag:
	m.StepsLeft = b - 1
	bw = Fn4474(m, ab, Y, Z, H)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto aj
	}
	av = bw
	goto ah
ai:
	m.G0 = ac + 16
	aw = av
	goto f
z:
	ay = c + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bK&1 == 0 {
		goto ak
	}
	I = ay
al:
	*(*int64)(unsafe.Add(a, uint32(I))) = 42949672970
	az = 8
	ad = *(*int32)(unsafe.Add(a, uint32(e+az)))
	*(*int32)(unsafe.Add(a, uint32(I+az))) = ad
	p = I
	B = ad
	J = base.B2i32(ad == 0)
	goto A
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = bL
	goto al
B:
	if J != 0 {
		ag = J
		goto e
	}
	ae = B & 3
	if ae != 0 {
		ag = ae
		goto e
	}
	af = ae
	goto C
D:
	m.StepsLeft = b - 1
	Fn4467(m, c, B)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = p
		i = e
		j = B
		k = c
		l = af
		n = 2
		goto a
	}
	goto E
F:
	aA = 12
	ah = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	*(*int32)(unsafe.Add(a, uint32(p+aA))) = ah
	C = ah
	q = base.B2i32(ah == 0)
	goto G
H:
	if q != 0 {
		goto b
	}
	if C&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4467(m, c, C)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = p
		i = e
		j = C
		k = c
		l = q
		n = 3
		goto a
	}
	goto b
K:
	aB = 16
	bU = *(*int32)(unsafe.Add(a, uint32(e+aB)))
	K = bU
	D = p + aB
	goto L
M:
	bW = m.G1
	if bW == 2 {
		goto am
	}
	L = K
an:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	aC = 0
ap:
	if base.B2i32(b3 == 0)|base.B2i32(aC == 0) != 0 {
		goto aq
	}
	aE = L
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	co = m.G1
	if co == 1 {
		h = K
		i = e
		j = D
		k = c
		l = q
		n = 4
		goto a
	}
	g = aG
	goto N
am:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	L = b2
	goto an
at:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aD
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aF
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = L
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aF
	aG = 0
	goto g
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aC = ca
	goto ap
aq:
	aD = 0
	m.StepsLeft = b - 1
	cb = Fn8670(m, L, aD)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto at
	}
	aE = cb
	goto ar
as:
	aG = aE
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	N = base.B2i32(g == 0)
	goto P
Q:
	if N != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn4467(m, c, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = g
		i = N
		j = D
		k = c
		l = q
		n = 5
		goto a
	}
	goto c
T:
	m.StepsLeft = b
	return c
U:
	m.StepsLeft = b - 1
	Fn4020(m, E, 16892237)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		h = E
		i = O
		j = P
		k = Q
		l = R
		n = 6
		goto a
	}
	goto V
W:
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
	var j, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, c, t int32
	var X, Y, Z, x, y, aR, aS, aT, aU, aV, aW, aX, f, aY, aZ, aa int32
	var ab, a0, J, a1, z, d, g, a2, a3, A, a4, ac, a5, a6, K, a7 int32
	var ad, a8, ae, af, L, B, C, a9, ba, D, bb, bc, ag, bd, N, be int32
	var ah, bf, ai, bg, aj, u, ak, v, w, bh, al, bi, am, bj, an, O int32
	var E, bk, bl, bm, ao, bn, ap, F, G, bo, P, bp, bq, br, bs, bt int32
	var k, bu, bv, bw, bx, by, bz, Q, R, S, H, aq, ar, bA, bB, bC int32
	var bD, bE, bF, bG, as, bH, bI, T, at, U, V, bJ, au, bK, bL, av int32
	var bM, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV, aw, bW, ax, bX, ay int32
	var h, I, bY, bZ, b0, b1, az, b2, aA, aB, b3, b4, b5, aC, aD, b6 int32
	var aE, b7, b8, W, b9, ca, cb, n, o, p, q, r, s, cc, cd, ce int32
	var cf, cg, ch, i, ci, cj, ck int32
	j = 0
	aF = m.G1
	if aF == 2 {
		goto c
	}
	c = l0
	t = l1
	X = j
	Y = j
	Z = j
	x = j
	y = j
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	f = j
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	z = X
	d = Y
	g = Z
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	A = z
j:
	a4 = m.G1
	ac = 0
	if base.B2i32(a4 == ac)|base.B2i32(f == ac) != 0 {
		goto k
	}
	K = A
l:
	a7 = m.G1
	if a7 == 0 {
		u = K
		ak = d
		v = x
		w = y
		goto m
	}
	ad = K
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	L = ad
	B = x
	C = y
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	D = L
r:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	N = D
t:
	be = m.G1
	if be == 0 {
		goto u
	}
v:
	ah = N
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	aj = d
y:
	u = ah
	ak = aj
	v = B
	w = C
m:
	bh = m.G1
	if bh == 0 {
		goto z
	}
	O = u
	E = ak
A:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ao = O
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	F = ao
	G = E
E:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	ax = F
G:
	bX = m.G1
	if bX == 0 {
		goto H
	}
	h = ax
	I = G
I:
	bY = m.G1
	bZ = m.G1
	if bZ != 0 {
		goto J
	}
	if I != 0 {
		aE = c
		goto K
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b0&32 != 0 {
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	az = b1
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = base.B2i32(b2 != 983310)
N:
	if aA != 0 {
		goto O
	}
	aB = 1
P:
	if aB != 0 {
		goto Q
	}
	aD = c
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	aE = aD
K:
	b7 = m.G1
	if b7 == 0 {
		goto T
	}
	W = aE
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aK
	t = aQ
	X = aL
	Y = aM
	Z = aN
	x = aO
	y = aP
	goto d
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = s
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = b
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	f = aX
	goto f
g:
	aZ = m.G0
	aa = aZ - 16
	m.G0 = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ab != 0 {
		goto Y
	}
	J = 0
Z:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J+96))))
	z = base.B2i32(a1 != 1)
	d = J
	g = aa
	goto h
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	J = a0
	goto Z
i:
	if z != 0 {
		ad = z
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[104]))
	A = a3
	goto j
k:
	m.StepsLeft = b - 1
	a5 = Fn6629(m, A, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		n = c
		o = A
		p = d
		q = x
		r = y
		s = 0
		goto a
	}
	K = a5
	goto l
o:
	ae = d + 92
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	L = af
	B = af & -3
	C = ae
	goto p
q:
	if B != 0 {
		ah = L
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, _consts[104]))
	D = ba
	goto r
s:
	m.StepsLeft = b - 1
	bc = Fn6629(m, D, d)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bd = m.G1
	if bd == ag {
		n = c
		o = D
		p = d
		q = B
		r = C
		s = ag
		goto a
	}
	N = bc
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(C))) = N
	goto v
x:
	ai = d + 96
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bg)
	aj = ai
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	al = u + 20
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	am = bi & 1
	if am != 0 {
		goto aa
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	an = bj
ab:
	O = am
	E = an
	goto A
aa:
	an = al
	goto ab
B:
	m.StepsLeft = b - 1
	bl = Fn6737(m, t, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		n = c
		o = O
		p = E
		q = v
		r = w
		s = 2
		goto a
	}
	ao = bl
	goto C
D:
	ap = g + 8
	F = ap
	G = ap
	goto E
F:
	P = 0
	bp = m.G1
	if bp == 2 {
		goto ac
	}
	Q = 3747
	R = F
	S = 3748
	H = G
	aq = P
	ar = P
ad:
	bA = m.G1
	if bA == 2 {
		goto ae
	}
	as = P
af:
	bH = m.G1
	if bH == 0 {
		goto ag
	}
	U = aq
	V = ar
ah:
	bJ = m.G1
	au = 0
	if base.B2i32(bJ == au)|base.B2i32(as == au) != 0 {
		goto ai
	}
	av = H
aj:
	bM = m.G1
	if bM == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bW = m.G1
	if bW == 1 {
		n = c
		o = F
		p = G
		q = v
		r = w
		s = 3
		goto a
	}
	ax = aw
	goto G
ac:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Q = bu
	R = bv
	S = bw
	H = bx
	aq = bz
	ar = by
	goto ad
al:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	aw = 0
	goto b
ae:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	as = bG
	goto af
ag:
	bI = m.G0
	T = bI - 16
	m.G0 = T
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	U = at
	V = T
	goto ah
ai:
	m.StepsLeft = b - 1
	bK = Fn4149(m, U, Q, R, S, H)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto al
	}
	av = bK
	goto aj
ak:
	m.G0 = V + 16
	aw = av
	goto b
H:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ay
	I = base.B2i32(ay == 10)
	goto I
J:
	aA = h
	goto N
L:
	az = h + 12
	goto M
O:
	aB = bY
	goto P
Q:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 4) != 0 {
		goto am
	}
	aC = c
an:
	aD = aC
	goto R
am:
	m.StepsLeft = b - 1
	b4 = Fn6738(m, c, t)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		n = c
		o = h
		p = I
		q = v
		r = w
		s = 4
		goto a
	}
	aC = b4
	goto an
S:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
T:
	b8 = *(*int32)(unsafe.Add(a, _consts[105]))
	W = b8
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16898112, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = W
		o = h
		p = I
		q = v
		r = w
		s = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ck, cl, cm, cn, co, e, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var d, V, E, an, br, ao, ap, bs, aq, cy, cz, cA, cB, cC, cD, cE int32
	var l, cF, cG, W, F, J, cH, bt, bu, cI, cJ, f, cK, ar, cL, bv int32
	var c, s, n, cM, cN, X, K, cO, L, cP, cQ, cR, cS, cT, t, cU int32
	var cV, cW, cX, cY, cZ, c0, as, N, at, bw, bx, Y, Z, c1, c2, c3 int32
	var c4, c5, c6, c7, aa, c8, c9, by, ab, ac, da, db, ad, dc, bz, bA int32
	var dd, de, O, df, bB, ae, dg, bC, dh, bD, di, G, dj, bE, dk, bF int32
	var au, av, dl, dm, dn, aw, do, ax, ay, az, aA, aB, dp, dq, dr, ds int32
	var dt, du, u, dv, dw, dx, bG, bH, dy, P, dz, Q, dA, dB, dC, dD int32
	var dE, g, dF, dG, dH, dI, dJ, dK, dL, dM, dN, R, aC, aD, aE, aF int32
	var aG, bI, aH, aI, dO, dP, dQ, dR, dS, dT, dU, aJ, dV, dW, aK, o int32
	var dX, bJ, dY, dZ, aL, d0, bK, bL, v, bM, aM, aN, aO, d1, d2, aP int32
	var aQ, aR, af, aS, aT, d3, d4, bN, d5, bO, d6, bP, bQ, bR, bS, d7 int32
	var d8, d9, ea, eb, ec, h, ed, ee, ef, bT, eg, aU, eh, bU, ag, ei int32
	var bV, p, H, ej, S, ek, el, em, en, eo, i, ep, eq, er, es, et int32
	var eu, ev, ew, ex, T, aV, aW, aX, aY, aZ, bW, a0, a1, ey, ez, eA int32
	var eB, eC, eD, eE, a2, eF, eG, a3, q, eH, bX, eI, eJ, a4, eK, bY int32
	var bZ, w, b0, a5, a6, a7, eL, eM, a8, a9, ba, ah, bb, bc, eN, eO int32
	var b1, eP, b2, eQ, b3, b4, b5, b6, eR, eS, eT, eU, eV, eW, j, eX int32
	var eY, eZ, b7, e0, bd, e1, e2, e3, ai, aj, e4, e5, e6, be, bf, bg int32
	var bh, e7, b8, e8, e9, fa, fb, fc, b9, fd, fe, bi, ca, ff, fg, fh int32
	var fi, fj, fk, fl, cb, fm, fn, ak, fo, bj, bk, fp, cc, fq, fr, fs int32
	var ft, fu, fv, fw, fx, cd, fy, fz, fA, fB, fC, al, I, U, bl, fD int32
	var bm, fE, ce, fF, bn, am, bo, fG, fH, fI, cf, cg, bp, fJ, bq, fK int32
	var ch, ci, cj, fL, x, y, z, A, B, C, D, fM, fN, fO, fP, fQ int32
	var fR, k, fS, fT, fU int32
	r = 0
	ck = m.G1
	if ck == 2 {
		goto l
	}
	d = l0
	V = l1
	E = l2
	an = r
	br = r
	ao = r
	ap = r
	bs = r
	aq = r
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	l = r
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	F = br
	J = bs
q:
	cH = m.G1
	bt = 0
	if base.B2i32(cH == bt)|base.B2i32(l == bt) != 0 {
		goto r
	}
	f = an
s:
	cK = m.G1
	if cK == 0 {
		goto t
	}
	c = ao
	s = ap
	n = aq
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	X = f
	K = F
w:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	P = X
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	aU = K
A:
	eh = m.G1
	if eh == 0 {
		al = d
		I = P
		U = aU
		bl = s
		goto c
	}
	bU = P
	ag = aU
B:
	ei = m.G1
	if ei == 0 {
		goto C
	}
	p = bU
	H = s
D:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
	bd = ag
F:
	e1 = m.G1
	if e1 == 0 {
		goto G
	}
	ai = d
	aj = bd
H:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
J:
	e6 = m.G1
	if e6 == 0 {
		cg = p
		bp = H
		goto K
	}
	be = ai
	bf = p
	bg = aj
	bh = H
L:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(l == 5) != 0 {
		goto M
	}
N:
	fC = m.G1
	if fC == 0 {
		goto O
	}
	al = be
	I = bf
	U = bg
	bl = bh
c:
	fD = m.G1
	if fD == 0 {
		goto P
	}
	bn = al
	am = c
	bo = bl
Q:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(l == 6) != 0 {
		goto R
	}
S:
	fI = m.G1
	if fI != 0 {
		goto T
	}
	cf = am << 2
U:
	cg = I
	bp = cf
K:
	fJ = m.G1
	if fJ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 36
	co = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = cp
	V = cx
	E = cq
	an = cr
	br = cs
	ao = ct
	ap = cu
	bs = cv
	aq = cw
	goto m
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = D
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = C
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 36
	m.StepsLeft = b
	return 0
n:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	l = cE
	goto o
p:
	cG = m.G0
	W = cG - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	F = W
	J = W
	goto q
r:
	bu = 0
	m.StepsLeft = b - 1
	cI = Fn3278(m, E, 32, bu)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		x = d
		y = an
		z = F
		A = ao
		B = ap
		C = aq
		D = bu
		goto a
	}
	f = cI
	goto s
t:
	ar = 1
	cL = base.B2i32(uint32(ar) < uint32(f))
	if uint32(ar) < uint32(f) {
		goto W
	}
	bv = ar
X:
	c = bv
	s = base.B2i32(uint32(f) < 256)
	n = cL
	goto u
W:
	bv = f
	goto X
v:
	if s != 0 {
		bU = f
		ag = F
		goto B
	}
	cN = base.B2i32(1073741824 <= uint32(f))
	if 1073741824 <= uint32(f) {
		be = d
		bf = cN
		bg = F
		bh = s
		goto L
	}
	X = c << 2
	K = F + 12
	goto w
x:
	L = 0
	cP = m.G1
	if cP == 2 {
		goto Y
	}
	as = K
	N = X
	at = 1
	bw = L
	bx = L
	Y = L
	Z = L
Z:
	c1 = m.G1
	if c1 == 2 {
		goto aa
	}
	aa = L
ab:
	c8 = m.G1
	if c8 == 0 {
		goto ac
	}
	ab = bw
	ac = bx
ad:
	da = m.G1
	if da == 0 {
		goto ae
	}
	ad = as
af:
	dc = m.G1
	bz = 0
	if base.B2i32(dc == bz)|base.B2i32(aa == bz) != 0 {
		goto ag
	}
ah:
	de = m.G1
	if de == 0 {
		goto ai
	}
	O = ad
aj:
	df = m.G1
	if df == 0 {
		goto ak
	}
	ae = ab
al:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aa == 1) != 0 {
		goto am
	}
	G = ae
an:
	dj = m.G1
	if dj == 0 {
		goto ao
	}
	au = Y
	av = Z
ap:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(aa == 2) != 0 {
		goto aq
	}
	aw = O
ar:
	do = m.G1
	if do == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = 1
	dy = m.G1
	if dy == bH {
		x = d
		y = X
		z = K
		A = c
		B = s
		C = n
		D = bH
		goto a
	}
	P = bG
	goto y
Y:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 28
	cT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	as = cU
	N = c0
	at = cV
	bw = cW
	bx = cX
	Y = cY
	Z = cZ
	goto Z
b:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aB
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aA
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 28
	bG = 0
	goto d
aa:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aa = c7
	goto ab
ac:
	c9 = m.G0
	by = c9 - 16
	m.G0 = by
	ab = base.B2i32(0 <= N)
	ac = by
	goto ad
ae:
	if ab != 0 {
		O = as
		goto aj
	}
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = db
	goto af
ag:
	bA = 0
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16966520, bA)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		ax = ad
		ay = ab
		az = Y
		aA = Z
		aB = bA
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bB
	ae = bB
	goto al
am:
	bC = 0
	m.StepsLeft = b - 1
	dh = Fn4459(m, ae, bC, 32794, 1610612736, bC, 16)
	a = m.M
	b = m.StepsLeft
	bD = 1
	di = m.G1
	if di == bD {
		ax = O
		ay = ae
		az = Y
		aA = Z
		aB = bD
		goto b
	}
	G = dh
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	bE = G + 12
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(dk)
	bF = G + 4
	*(*int64)(unsafe.Add(a, uint32(bF))) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = G
	au = bE
	av = bF
	goto ap
aq:
	m.StepsLeft = b - 1
	dm = Fn4592(m, N)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		ax = O
		ay = G
		az = au
		aA = av
		aB = 2
		goto b
	}
	aw = dm
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = N
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(at)
	m.G0 = ac + 16
	bG = aw
	goto d
z:
	Q = 0
	dA = m.G1
	if dA == 2 {
		goto at
	}
	R = E
	aC = P
	aD = c
	aE = 4
	aF = Q
	aG = 66
	bI = Q
	aH = Q
	aI = Q
au:
	dO = m.G1
	if dO == 2 {
		goto av
	}
	aJ = Q
aw:
	dV = m.G1
	if dV == 0 {
		goto ax
	}
	o = bI
ay:
	dX = m.G1
	bJ = 0
	if base.B2i32(dX == bJ)|base.B2i32(aJ == bJ) != 0 {
		goto az
	}
	aL = R
aA:
	d0 = m.G1
	if d0 == 0 {
		goto aB
	}
	af = aL
	aS = aH
	aT = aI
aC:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aJ == 1) != 0 {
		goto aD
	}
	bO = af
aE:
	d6 = m.G1
	if d6 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eg = m.G1
	if eg == 1 {
		x = d
		y = P
		z = K
		A = c
		B = s
		C = n
		D = 2
		goto a
	}
	aU = bT
	goto A
at:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 36
	dE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = dF
	aC = dN
	aD = dG
	aE = dH
	aF = dI
	aG = dJ
	bI = dK
	aH = dL
	aI = dM
	goto au
f:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bS
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bQ
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bR
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 36
	bT = 0
	goto e
av:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aJ = dU
	goto aw
ax:
	dW = m.G0
	aK = dW - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = R
	o = aK
	goto ay
az:
	m.StepsLeft = b - 1
	dY = Fn6098(m, R)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bP = R
		bQ = aH
		bR = aI
		bS = 0
		goto f
	}
	aL = dY
	goto aA
aB:
	bK = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bK))) = aL
	bL = 1
	v = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if v&bL != 0 {
		goto aG
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if aN&8192 != 0 {
		goto aH
	}
	aO = -1
aI:
	if aN&16384 == 0 {
		goto aJ
	}
	aP = int32(uint32(aN)>>15) & 511
	aQ = aO
	aR = v + 12
g:
	af = aR
	aS = aP
	aT = aQ
	goto aC
aG:
	bM = 1
	aM = v >> 31
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v>>(uint(bM)%32) ^ aM - aM
	aP = bL
	aQ = aM | bM
	aR = o + 8
	goto g
aH:
	aO = 1
	goto aI
aJ:
	d1 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	d2 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	aP = d1
	aQ = aO
	aR = d2
	goto g
aD:
	m.StepsLeft = b - 1
	d4 = Fn3272(m, aT, af, aS, aC, aD, aE, aF, aG)
	a = m.M
	b = m.StepsLeft
	bN = 1
	d5 = m.G1
	if d5 == bN {
		bP = af
		bQ = aS
		bR = aT
		bS = bN
		goto f
	}
	bO = d4
	goto aE
aF:
	m.G0 = o + 16
	bT = bO
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	bV = ag - (c<<2+15)&-16
	m.G0 = bV
	p = bV
	H = 4
	goto D
E:
	S = 0
	ek = m.G1
	if ek == 2 {
		goto aK
	}
	T = E
	aV = p
	aW = c
	aX = 4
	aY = S
	aZ = 66
	bW = S
	a0 = S
	a1 = S
aL:
	ey = m.G1
	if ey == 2 {
		goto aM
	}
	a2 = S
aN:
	eF = m.G1
	if eF == 0 {
		goto aO
	}
	q = bW
aP:
	eH = m.G1
	bX = 0
	if base.B2i32(eH == bX)|base.B2i32(a2 == bX) != 0 {
		goto aQ
	}
	a4 = T
aR:
	eK = m.G1
	if eK == 0 {
		goto aS
	}
	ah = a4
	bb = a0
	bc = a1
aT:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(a2 == 1) != 0 {
		goto aU
	}
	b2 = ah
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e0 = m.G1
	if e0 == 1 {
		x = d
		y = p
		z = ag
		A = c
		B = H
		C = n
		D = 3
		goto a
	}
	bd = b7
	goto F
aK:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 36
	eo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(i)))
	eq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	er = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = *(*int32)(unsafe.Add(a, uint32(i)+16))
	et = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ex = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = ep
	aV = ex
	aW = eq
	aX = er
	aY = es
	aZ = et
	bW = eu
	a0 = ev
	a1 = ew
	goto aL
i:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = b6
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = b4
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = b5
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 36
	b7 = 0
	goto h
aM:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	a2 = eE
	goto aN
aO:
	eG = m.G0
	a3 = eG - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = T
	q = a3
	goto aP
aQ:
	m.StepsLeft = b - 1
	eI = Fn6098(m, T)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		b3 = T
		b4 = a0
		b5 = a1
		b6 = 0
		goto i
	}
	a4 = eI
	goto aR
aS:
	bY = q + 12
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(bY))) = a4
	bZ = 1
	w = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if w&bZ != 0 {
		goto aX
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a6&8192 != 0 {
		goto aY
	}
	a7 = -1
aZ:
	if a6&16384 == 0 {
		goto a0
	}
	a8 = int32(uint32(a6)>>15) & 511
	a9 = a7
	ba = w + 12
j:
	ah = ba
	bb = a8
	bc = a9
	goto aT
aX:
	b0 = 1
	a5 = w >> 31
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w>>(uint(b0)%32) ^ a5 - a5
	a8 = bZ
	a9 = a5 | b0
	ba = q + 8
	goto j
aY:
	a7 = 1
	goto aZ
a0:
	eL = *(*int32)(unsafe.Add(a, uint32(w+12)))
	eM = *(*int32)(unsafe.Add(a, uint32(w+16)))
	a8 = eL
	a9 = a7
	ba = eM
	goto j
aU:
	m.StepsLeft = b - 1
	eO = Fn3272(m, bc, ah, bb, aV, aW, aX, aY, aZ)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eP = m.G1
	if eP == b1 {
		b3 = ah
		b4 = bb
		b5 = bc
		b6 = b1
		goto i
	}
	b2 = eO
	goto aV
aW:
	m.G0 = q + 16
	b7 = b2
	goto h
G:
	if n != 0 {
		al = d
		I = p
		U = bd
		bl = H
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(p)))
	e3 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ai = e3
	aj = e2
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, V, aj)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		x = ai
		y = p
		z = aj
		A = c
		B = H
		C = n
		D = 4
		goto a
	}
	goto J
M:
	b8 = 0
	e8 = m.G1
	if e8 == 2 {
		goto a1
	}
	bi = c
	ca = b8
a2:
	ff = m.G1
	if ff == 2 {
		goto a3
	}
	cb = b8
a4:
	fm = m.G1
	if fm == 0 {
		goto a5
	}
	bj = bi
	bk = ca
a6:
	fp = m.G1
	cc = 0
	if base.B2i32(fp == cc)|base.B2i32(cb == cc) != 0 {
		goto a7
	}
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
ba:
	fB = m.G1
	if fB == 1 {
		x = be
		y = bf
		z = bg
		A = c
		B = bh
		C = n
		D = 5
		goto a
	}
	goto N
a1:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 8
	fc = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(b9)))
	fe = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	bi = fd
	ca = fe
	goto a2
bb:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = bj
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = bk
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	goto ba
a3:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cb = fl
	goto a4
a5:
	fn = m.G0
	ak = fn - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 4
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = fo
	bk = ak
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3993(m, bj, 16959708, bk)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bb
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bm = U >> 31
	if bm^U-bm != 2 {
		goto bc
	}
	ce = c
bd:
	fF = *(*int32)(unsafe.Add(a, uint32(al+8)))
	bn = fF
	am = ce
	bo = bm
	goto Q
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(I+c<<2-4)))
	ce = c - base.B2i32(fE == 1)
	goto bd
R:
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32, int32, int32))(m, V, I, am)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		x = bn
		y = I
		z = U
		A = am
		B = bo
		C = n
		D = 6
		goto a
	}
	goto S
T:
	cf = bo
	goto U
V:
	if bp != 0 {
		goto be
	}
bf:
	bq = J + 12
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fK == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = ci
	if ch == ci {
		goto k
	}
	cj = ch + 4
	fL = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, fL)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = J + 16
	m.StepsLeft = b
	return E
be:
	base.MemoryFill(m, cg, int32(0), bp)
	goto bf
}
func Fn6788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, bb, c, k int32
	var an, H, ao, l, ap, bc, bd, be, bf, bg, bh, bi, h, bj, bk, aq int32
	var bl, y, ab, E, bm, I, bn, ar, bo, bp, ac, bq, as, n, br, at int32
	var au, bs, av, bt, z, J, aw, ax, K, ad, ay, az, ae, L, af, ag int32
	var bu, ah, bv, bw, bx, by, bz, N, bA, bB, bC, bD, o, O, aA, aB int32
	var bE, bF, bG, bH, bI, bJ, bK, F, bL, bM, aC, bN, P, i, bO, aD int32
	var bP, aE, bQ, bR, aF, bS, bT, aG, Q, bU, bV, aH, bW, R, bX, bY int32
	var bZ, b0, A, b1, b2, b3, b4, S, T, b5, b6, b7, b8, b9, ca, U int32
	var cb, cc, cd, aI, aJ, ce, aK, f, d, e, g, cf, cg, ch, B, aL int32
	var ci, G, cj, ck, cl, cm, aM, C, cn, V, co, cp, cq, cr, cs, W int32
	var ct, cu, cv, cw, X, ai, aN, aO, cx, cy, cz, cA, cB, cC, cD, aP int32
	var cE, cF, cG, aj, ak, cH, aQ, cI, cJ, aR, cK, cL, cM, cN, cO, cP int32
	var cQ, Y, cR, cS, cT, aS, cU, D, cV, aT, cW, cX, cY, aU, Z, aa int32
	var cZ, c0, c1, aV, aW, al, aX, aY, aZ, c2, c3, c4, am, c5, c6, c7 int32
	var p, q, r, s, t, u, v, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	x = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	c = l0
	k = l1
	an = x
	H = x
	ao = x
	l = x
	ap = x
h:
	bc = m.G1
	if bc == 2 {
		goto i
	}
	h = x
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	y = an
	ab = ao
	E = ap
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	I = ab
n:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(h == ar) != 0 {
		goto o
	}
	ac = H
p:
	bq = m.G1
	if bq == 0 {
		f = y
		d = ac
		e = I
		g = l
		goto b
	}
	as = ac
	n = I
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	ae = y
	L = as
	af = n
	ag = l
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	aK = L
u:
	f = ae
	d = aK
	e = af
	g = ag
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	B = c
w:
	aL = 1
	ci = m.G1
	if ci != 0 {
		goto x
	}
	G = base.B2i32(B&aL == 0)
y:
	cj = m.G1
	if G|cj == 0 {
		C = B >> (uint(aL) % 32)
		goto z
	}
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	aM = B
B:
	C = aM
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 4) != 0 {
		goto C
	}
	D = G
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	Z = f
	aa = g
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 5) != 0 {
		goto G
	}
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	aV = C
	aW = D
	al = Z
	aX = d
	aY = e
	aZ = aa
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	am = aV
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto M
	}
N:
	c7 = m.G1
	if c7 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a5
	k = bb
	an = a6
	H = a7
	ao = a8
	l = a9
	ap = ba
	goto h
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = v
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = E
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 28
	m.StepsLeft = b
	return 0
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto j
k:
	bk = m.G0
	aq = bk - 16
	m.G0 = aq
	bl = *(*int32)(unsafe.Add(a, _consts[106]))
	y = base.B2i32(bl != c)
	ab = 0
	E = aq
	goto l
m:
	if y != 0 {
		as = H
		n = ab
		goto q
	}
	I = 18076100
	goto n
o:
	m.StepsLeft = b - 1
	bo = Fn6773(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		p = c
		q = k
		r = y
		s = H
		t = I
		u = l
		v = 0
		goto a
	}
	ac = bo
	goto p
r:
	if c == 0 {
		goto P
	}
	at = 0
	au = base.B2i32(c&3 == at)
	if au == at {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	av = base.B2i32(bs&31 == 12)
	if av == 0 {
		goto R
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = bt & -2
	J = z
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(J == 18076036)
	if J == 18076036 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ax != 0 {
		J = ax
		goto S
	}
	f = z
	d = 0
	e = n
	g = aw
	goto b
P:
	f = y
	d = 0
	e = n
	g = l
	goto b
Q:
	f = au
	d = 0
	e = n
	g = l
	goto b
R:
	f = av
	d = 0
	e = n
	g = l
	goto b
T:
	K = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if K == 0 {
		aV = c
		aW = k
		al = z
		aX = K
		aY = n
		aZ = aw
		goto J
	}
	ad = z + 56
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	az = base.B2i32(z != 18076136)
	if z != 18076136 {
		f = az
		d = K
		e = ay
		g = ad
		goto b
	}
	ae = az
	L = K
	af = ay
	ag = ad
	goto s
t:
	ah = 0
	bv = m.G1
	if bv == 2 {
		goto U
	}
	o = L
	O = c
	aA = ah
	aB = ah
V:
	bE = m.G1
	if bE == 2 {
		goto W
	}
	F = ah
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
	P = aA
	i = aB
Z:
	bO = m.G1
	if P != 0 {
		goto aa
	}
	aD = 1
ab:
	if aD == 0 {
		goto c
	}
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(F == aE) != 0 {
		goto ac
	}
	aF = P
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	Q = aF
af:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
	R = Q
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
aj:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(F == 2) != 0 {
		goto ak
	}
	A = R
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
an:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(F == 3) != 0 {
		goto ao
	}
c:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = 1
	ce = m.G1
	if ce == aJ {
		p = c
		q = k
		r = ae
		s = L
		t = af
		u = ag
		v = aJ
		goto a
	}
	aK = aI
	goto u
U:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	bB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	o = bA
	O = bD
	aA = bB
	aB = bC
	goto V
d:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = T
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(U))) = o
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = i
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aI = 0
	goto e
W:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	F = bK
	goto X
Y:
	bM = m.G0
	aC = bM - 32
	m.G0 = aC
	bN = *(*int32)(unsafe.Add(a, uint32(o+2500)))
	P = bN
	i = aC
	goto Z
aa:
	aD = bO
	goto ab
ac:
	m.StepsLeft = b - 1
	bQ = Fn6775(m, i, 16, o)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		S = P
		T = 0
		goto d
	}
	aF = bQ
	goto ad
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(bT) <= 1 {
		goto aq
	}
	aG = 4
ar:
	Q = aG
	goto af
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	aG = 5
	goto ar
ag:
	m.StepsLeft = b - 1
	bV = Fn3274(m, i, Q, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bW = m.G1
	if bW == aH {
		S = Q
		T = aH
		goto d
	}
	R = bV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9829(m, i, 16)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = b - 1
	bZ = Fn6776(m, 18076100, o, R)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		S = R
		T = 2
		goto d
	}
	A = bZ
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if O == 0 {
		goto c
	}
	if A == 0 {
		goto c
	}
	if A&3 != 0 {
		goto c
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4467(m, O, A)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		S = A
		T = 3
		goto d
	}
	goto c
ap:
	m.G0 = i + 32
	aI = o
	goto e
v:
	m.StepsLeft = b - 1
	cg = Fn6098(m, k)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		p = c
		q = k
		r = f
		s = d
		t = e
		u = g
		v = 2
		goto a
	}
	B = cg
	goto w
x:
	G = k
	goto y
A:
	m.StepsLeft = b - 1
	cl = Fn5901(m, B)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		p = B
		q = G
		r = f
		s = d
		t = e
		u = g
		v = 3
		goto a
	}
	aM = cl
	goto B
C:
	V = 0
	co = m.G1
	if co == 2 {
		goto as
	}
	X = V
	ai = C
	aN = V
	aO = V
at:
	cx = m.G1
	if cx == 2 {
		goto au
	}
	aP = V
av:
	cE = m.G1
	if cE == 0 {
		goto aw
	}
	aj = aN
	ak = aO
ax:
	cH = m.G1
	aQ = 0
	if base.B2i32(cH == aQ)|base.B2i32(aP == aQ) != 0 {
		goto ay
	}
	aR = X
az:
	cK = m.G1
	if cK == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		p = C
		q = G
		r = f
		s = d
		t = e
		u = g
		v = 4
		goto a
	}
	D = aS
	goto D
as:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	cu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = ct
	ai = cu
	aN = cw
	aO = cv
	goto at
aB:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	aS = 0
	goto f
au:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aP = cD
	goto av
aw:
	cF = *(*int32)(unsafe.Add(a, _consts[102]))
	cG = *(*int32)(unsafe.Add(a, _consts[28]))
	aj = cG
	ak = cF
	goto ax
ay:
	m.StepsLeft = b - 1
	cI = Fn7527(m, aj, X, ai, ak)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aB
	}
	aR = cI
	goto az
aA:
	aS = aR
	goto f
E:
	aT = D + 16
	cW = *(*int32)(unsafe.Add(a, uint32(e+20)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if cX&32 != 0 {
		goto aC
	}
	aU = aT
aD:
	Z = aU
	aa = cW
	goto F
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cY
	goto aD
G:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, d, Z, C)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = C
		q = D
		r = Z
		s = d
		t = e
		u = aa
		v = 5
		goto a
	}
	goto H
I:
	m.G0 = E + 16
	m.StepsLeft = b
	return D
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = c4
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16816607, E)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		p = am
		q = aW
		r = al
		s = aX
		t = aY
		u = aZ
		v = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cr, cs, ct, cu, cv, at, cw, cx, cy, f, bj, L, cz, cA, cB, cC int32
	var cD, cE, cF, h, cG, N, cH, bk, cI, au, bl, cJ, bm, av, aw, ax int32
	var ay, az, O, cK, bn, P, cL, cM, cN, cO, cP, Q, cQ, cR, cS, cT int32
	var R, aA, aB, aC, cU, cV, cW, cX, cY, cZ, c0, aD, c1, c2, S, c3 int32
	var bo, bp, c4, c5, A, c6, c7, c8, c9, aE, aF, aG, da, db, bq, dc int32
	var br, dd, bs, bt, bu, bv, bw, de, df, dg, dh, di, dj, T, dk, dl int32
	var dm, bx, dn, aH, do, c, by, bz, dp, dq, aI, dr, aJ, bA, ds, bB int32
	var dt, du, U, dv, bC, dw, V, dx, W, X, dy, aK, dz, dA, dB, dC int32
	var dD, aL, dE, dF, dG, Y, Z, B, dH, dI, dJ, dK, dL, dM, dN, i int32
	var dO, bD, aM, dP, dQ, aa, dR, dS, bE, dT, d, dU, dV, C, dW, bF int32
	var dX, dY, dZ, bG, y, d0, d1, aN, d2, bH, bI, ab, d3, d4, d5, ac int32
	var d6, D, aO, d7, d8, d9, E, ea, eb, aP, ec, ed, ee, aQ, ef, bJ int32
	var bK, bL, eg, eh, ei, bM, ad, ej, k, l, n, o, ek, el, em, en int32
	var eo, ep, aR, eq, er, es, bN, bO, et, F, eu, bP, ev, ew, ex, ey int32
	var ez, bQ, eA, eB, G, bR, eC, eD, eE, eF, eG, eH, eI, bS, eJ, eK int32
	var aS, eL, bT, eM, eN, bU, eO, eP, eQ, eR, eS, eT, eU, bV, eV, eW int32
	var eX, bW, eY, aT, eZ, ae, af, e0, ag, e1, e2, e3, e4, e5, aU, e6 int32
	var e7, e8, ah, aV, bX, e9, fa, fb, fc, fd, fe, ff, bY, fg, fh, aW int32
	var fi, bZ, b0, fj, fk, b1, fl, fm, fn, fo, fp, fq, fr, aX, fs, ft int32
	var fu, b2, fv, b3, b4, p, fw, b5, fx, b6, aY, ai, fy, fz, fA, b7 int32
	var fB, fC, aZ, fD, b8, b9, fE, fF, fG, a0, fH, fI, aj, fJ, ak, a1 int32
	var fK, a2, fL, fM, fN, fO, fP, a3, fQ, fR, fS, al, am, H, fT, fU int32
	var fV, fW, fX, fY, fZ, j, f0, ca, a4, f1, f2, an, f3, f4, cb, f5 int32
	var e, f6, f7, I, f8, cc, f9, ga, gb, cd, z, gc, gd, a5, ge, ce int32
	var cf, ao, gf, gg, gh, ap, gi, J, a6, gj, gk, gl, K, gm, gn, a7 int32
	var gp, gq, gr, a8, gs, cg, ch, ci, gt, gu, gv, cj, aq, gw, q, r int32
	var s, t, gx, gy, gz, gA, gB, gC, a9, gD, gE, gF, ck, gG, ar, gH int32
	var gI, ba, gJ, gK, gL, gM, gN, bb, gO, gP, gQ, bc, g, cl, gR, gS int32
	var gT, gU, gV, gW, gX, bd, gY, gZ, be, cm, as, g0, g1, g2, cn, g3 int32
	var g4, bf, g5, bg, g6, g7, co, g8, g9, cp, cq, ha, hb, hc, hd, he int32
	var hf, bh, hg, hh, hi, hj, hk, u, v, w, x, hl, hm, hn, ho, hp int32
	var hq, bi, hr, hs, ht int32
	_ = g7
	cr = m.G1
	if cr == 2 {
		goto u
	}
	f = l0
	bj = l1
	L = l2
v:
	cz = m.G1
	if cz == 2 {
		goto w
	}
	h = 0
x:
	cG = m.G1
	if cG != 0 {
		goto y
	}
	N = base.B2i32(L == 0)
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	ay = f
	az = N
	O = L
B:
	cK = m.G1
	bn = 0
	if base.B2i32(cK == bn)|base.B2i32(h == bn) != 0 {
		goto C
	}
	aH = ay
D:
	do = m.G1
	if do == 0 {
		goto E
	}
	c = aH
	by = az
	bz = O
F:
	dp = m.G1
	if dp == 0 {
		goto G
	}
	aI = by
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	W = aI
	X = bz
J:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
	F = W
L:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	aT = X
N:
	eZ = m.G1
	if eZ == 0 {
		b4 = F
		p = aT
		goto O
	}
	ae = F
	af = aT
g:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	b3 = af
Q:
	b4 = ae
	p = b3
O:
	fw = m.G1
	if fw == 0 {
		goto R
	}
	ai = b4
S:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	b7 = ai
U:
	fB = m.G1
	if fB == 0 {
		goto V
	}
	aZ = b7
W:
	fD = m.G1
	if fD == 0 {
		goto X
	}
	ak = c
	a1 = aZ
Y:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	ar = ak
aa:
	gH = m.G1
	if base.B2i32(gH == 0)&base.B2i32(ar == 10) != 0 {
		goto d
	}
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
d:
	hk = m.G1
	if hk == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(at)))
	cx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(at)+8))
	f = cw
	bj = cx
	L = cy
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
	bi = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = u
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = w
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	m.StepsLeft = b
	return 0
w:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	h = cF
	goto x
y:
	N = bj
	goto z
A:
	if N != 0 {
		c = f
		by = N
		bz = L
		goto F
	}
	bk = 16972584
	cI = base.B2i32(f == 0)
	if f == 0 {
		av = f
		aw = cI
		ax = bk
		goto h
	}
	au = f & 3
	if au != 0 {
		av = f
		aw = au
		ax = bk
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = base.B2i32(0 <= bl)
	if 0 <= bl {
		goto ad
	}
	bm = 16972570
ae:
	av = cJ
	aw = au
	ax = bm
h:
	ay = av
	az = aw
	O = ax
	goto B
ad:
	bm = 16972584
	goto ae
C:
	P = 0
	cL = m.G1
	if cL == 2 {
		goto af
	}
	R = O
	aA = P
	aB = P
	aC = P
ag:
	cU = m.G1
	if cU == 2 {
		goto ah
	}
	aD = P
ai:
	c1 = m.G1
	if c1 == 0 {
		goto aj
	}
	S = R
ak:
	c3 = m.G1
	bo = 0
	if base.B2i32(c3 == bo)|base.B2i32(aD == bo) != 0 {
		goto al
	}
am:
	c5 = m.G1
	if c5 == 0 {
		goto an
	}
	A = S
ao:
	c6 = m.G1
	if c6 == 0 {
		goto ap
	}
	aE = aA
	aF = aB
	aG = aC
aq:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aD == 1) != 0 {
		goto ar
	}
	br = A
as:
	dd = m.G1
	if dd == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		u = ay
		v = az
		w = O
		x = 0
		goto a
	}
	aH = bx
	goto D
af:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cQ
	aA = cT
	aB = cR
	aC = cS
	goto ag
j:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bw
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bt
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bx = 0
	goto i
ah:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aD = c0
	goto ai
aj:
	if R != 0 {
		A = R
		goto ao
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = c2
	goto ak
al:
	bp = 0
	m.StepsLeft = b - 1
	Fn3993(m, S, 16845420, bp)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bs = S
		bt = aA
		bu = aB
		bv = aC
		bw = bp
		goto j
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c7 = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	c8 = Fn9840(m, A)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, _consts[102]))
	aE = c8
	aF = c9
	aG = c7
	goto aq
ar:
	m.StepsLeft = b - 1
	db = Fn7527(m, aG, A, aE, aF)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dc = m.G1
	if dc == bq {
		bs = A
		bt = aE
		bu = aF
		bv = aG
		bw = bq
		goto j
	}
	br = db
	goto as
at:
	bx = br
	goto i
E:
	m.StepsLeft = b
	return aH
G:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	aI = dq & 4064
	goto H
I:
	if aI == 0 {
		goto au
	}
	U = c + 16
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if dv != 2 {
		V = U
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dw = base.B2i32(bC != 2)
	if bC != 2 {
		ae = dw
		af = U
		goto g
	}
	V = U
k:
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	W = dx
	X = V
	goto J
au:
	aJ = c + 20
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ds = *(*int32)(unsafe.Add(a, uint32(bA)))
	if ds == 2 {
		goto av
	}
aw:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	V = du
	goto k
av:
	bB = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	dt = base.B2i32(bB != 2)
	if bB != 2 {
		ae = dt
		af = aJ
		goto g
	}
	goto aw
K:
	aK = 0
	dz = m.G1
	if dz == 2 {
		goto ax
	}
	Y = W
	Z = aK
	B = aK
ay:
	dH = m.G1
	if dH == 2 {
		goto az
	}
	i = aK
aA:
	dO = m.G1
	bD = 0
	if base.B2i32(dO == bD)|base.B2i32(i == bD) != 0 {
		goto aB
	}
	aa = Y
aC:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 1) != 0 {
		goto aD
	}
	d = aa
aE:
	dU = m.G1
	if dU == 0 {
		goto aF
	}
	C = Z
aG:
	dW = m.G1
	if C != 0 {
		goto aH
	}
	bF = 1
aI:
	if bF != 0 {
		goto aJ
	}
	y = C
aK:
	d0 = m.G1
	if d0 == 0 {
		goto aL
	}
	aN = B
aM:
	d2 = m.G1
	if d2|aN == 0 {
		goto aN
	}
	ab = aN
aO:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 3) != 0 {
		goto aP
	}
	ac = y
aQ:
	d6 = m.G1
	if d6 == 0 {
		goto aR
	}
	D = ac
	aO = ab
aS:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 4) != 0 {
		goto aT
	}
	E = aO
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	aP = D
aW:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 5) != 0 {
		goto aX
	}
	aQ = aP
aY:
	ef = m.G1
	if aQ != 0 {
		goto aZ
	}
	bJ = 1
a0:
	if bJ == 0 {
		ad = d
		goto e
	}
	bK = aQ
	bL = E
a1:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 6) != 0 {
		goto a2
	}
	bM = d
a3:
	ad = bM
e:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bO = 1
	et = m.G1
	if et == bO {
		u = c
		v = W
		w = X
		x = bO
		goto a
	}
	F = bN
	goto L
ax:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	dF = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Y = dE
	Z = dG
	B = dF
	goto ay
b:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = o
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = n
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bN = 0
	goto l
az:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	i = dN
	goto aA
aB:
	aM = 0
	m.StepsLeft = b - 1
	dP = Fn8712(m, Y, 2865, aM, aM)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		k = Y
		l = Z
		n = B
		o = aM
		goto b
	}
	aa = dP
	goto aC
aD:
	m.StepsLeft = b - 1
	dS = Fn7586(m, aa)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dT = m.G1
	if dT == bE {
		k = aa
		l = Z
		n = B
		o = bE
		goto b
	}
	d = dS
	goto aE
aF:
	m.StepsLeft = b - 1
	dV = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	C = dV
	goto aG
aH:
	bF = dW
	goto aI
aJ:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 2) != 0 {
		goto a5
	}
	bG = C
a6:
	y = bG
	goto aK
a5:
	m.StepsLeft = b - 1
	dY = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = d
		l = C
		n = B
		o = 2
		goto b
	}
	bG = dY
	goto a6
aL:
	d1 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aN = base.B2i32(d1 != 1)
	goto aM
aN:
	m.StepsLeft = b - 1
	bH = Fn3565(m, y)
	a = m.M
	b = m.StepsLeft
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		D = y
		aO = bI
		goto aS
	}
	ab = bI
	goto aO
aP:
	m.StepsLeft = b - 1
	d4 = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = d
		l = y
		n = ab
		o = 3
		goto b
	}
	ac = d4
	goto aQ
aR:
	if ac == 0 {
		bK = ac
		bL = ab
		goto a1
	}
	ad = d
	goto e
aT:
	m.StepsLeft = b - 1
	d8 = Fn3570(m, d)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		k = d
		l = D
		n = aO
		o = 4
		goto b
	}
	E = d8
	goto aU
aV:
	eb = base.B2i32(D == E)
	if D == E {
		ad = d
		goto e
	}
	aP = eb
	goto aW
aX:
	m.StepsLeft = b - 1
	ed = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = d
		l = aP
		n = E
		o = 5
		goto b
	}
	aQ = ed
	goto aY
aZ:
	bJ = ef
	goto a0
a2:
	m.StepsLeft = b - 1
	eh = Fn7659(m, d)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = d
		l = bK
		n = bL
		o = 6
		goto b
	}
	bM = eh
	goto a3
a4:
	bN = ad
	goto l
M:
	bP = 0
	ev = m.G1
	if ev == 2 {
		goto a7
	}
	G = F
	bR = bP
a8:
	eC = m.G1
	if eC == 2 {
		goto a9
	}
	bS = bP
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
	aS = bR
bc:
	eL = m.G1
	bT = 0
	if base.B2i32(eL == bT)|base.B2i32(bS == bT) != 0 {
		goto bd
	}
	bU = G
be:
	eO = m.G1
	if eO == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eY = m.G1
	if eY == 1 {
		u = c
		v = F
		w = X
		x = 2
		goto a
	}
	aT = bW
	goto N
a7:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eB = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	G = eA
	bR = eB
	goto a8
bg:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = G
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aS
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	bW = 0
	goto m
a9:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bS = eI
	goto ba
bb:
	m.StepsLeft = b - 1
	eK = Fn6057(m, G)
	a = m.M
	b = m.StepsLeft
	aS = eK
	goto bc
bd:
	m.StepsLeft = b - 1
	eM = Fn7557(m, aS, G)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bg
	}
	bU = eM
	goto be
bf:
	bW = bU
	goto m
P:
	ag = 0
	e1 = m.G1
	if e1 == 2 {
		goto bh
	}
	ah = ag
	aV = ag
	bX = ag
bi:
	e9 = m.G1
	if e9 == 2 {
		goto bj
	}
	bY = ag
bk:
	fg = m.G1
	if fg == 0 {
		goto bl
	}
	aW = bX
bm:
	fi = m.G1
	bZ = 0
	if base.B2i32(fi == bZ)|base.B2i32(bY == bZ) != 0 {
		goto bn
	}
	b1 = ah
bo:
	fl = m.G1
	if fl == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fv = m.G1
	if fv == 1 {
		u = c
		v = ae
		w = af
		x = 3
		goto a
	}
	b3 = b2
	goto Q
bh:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 12
	e5 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ah = e6
	aV = e7
	bX = e8
	goto bi
bq:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = b0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 12
	b2 = 0
	goto n
bj:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bY = ff
	goto bk
bl:
	fh = *(*int32)(unsafe.Add(a, _consts[28]))
	aW = fh
	goto bm
bn:
	b0 = 0
	m.StepsLeft = b - 1
	fj = Fn7552(m, aW, ah, aV, b0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bq
	}
	b1 = fj
	goto bo
bp:
	b2 = b1
	goto n
R:
	b5 = 2
	if c == 0 {
		aY = b5
		goto o
	}
	if c&3 != 0 {
		aY = b5
		goto o
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= fx {
		goto br
	}
	b6 = 3
bs:
	aY = b6
o:
	ai = aY
	goto S
br:
	b6 = 2
	goto bs
T:
	m.StepsLeft = b - 1
	fz = Fn7565(m, p, 16957738, ai)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		u = c
		v = ai
		w = p
		x = 4
		goto a
	}
	b7 = fz
	goto U
V:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	aZ = fC & 4064
	goto W
X:
	if aZ == 0 {
		goto bt
	}
	a0 = c + 16
	fH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fH == 2 {
		aj = a0
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if fI == 2 {
		goto d
	}
	aj = a0
p:
	fJ = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = fJ
	a1 = aj
	goto Y
bt:
	b8 = c + 20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	fE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if fE != 2 {
		goto bu
	}
bv:
	fG = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = fG
	goto p
bu:
	fF = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	if fF == 2 {
		goto d
	}
	goto bv
Z:
	a2 = 0
	fL = m.G1
	if fL == 2 {
		goto bw
	}
	al = ak
	am = a2
	H = a2
bx:
	fT = m.G1
	if fT == 2 {
		goto by
	}
	j = a2
bz:
	f0 = m.G1
	ca = 0
	if base.B2i32(f0 == ca)|base.B2i32(j == ca) != 0 {
		goto bA
	}
	an = al
bB:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(j == 1) != 0 {
		goto bC
	}
	e = an
bD:
	f6 = m.G1
	if f6 == 0 {
		goto bE
	}
	I = am
bF:
	f8 = m.G1
	if I != 0 {
		goto bG
	}
	cc = 1
bH:
	if cc != 0 {
		goto bI
	}
	z = I
bJ:
	gc = m.G1
	if gc == 0 {
		goto bK
	}
	a5 = H
bL:
	ge = m.G1
	if ge|a5 == 0 {
		goto bM
	}
	ao = a5
bN:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 3) != 0 {
		goto bO
	}
	ap = z
bP:
	gi = m.G1
	if gi == 0 {
		goto bQ
	}
	J = ap
	a6 = ao
bR:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 4) != 0 {
		goto bS
	}
	K = a6
bT:
	gm = m.G1
	if gm == 0 {
		goto bU
	}
	a7 = J
bV:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(j == 5) != 0 {
		goto bW
	}
	a8 = a7
bX:
	gs = m.G1
	if a8 != 0 {
		goto bY
	}
	cg = 1
bZ:
	if cg == 0 {
		aq = e
		goto f
	}
	ch = a8
	ci = K
b0:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(j == 6) != 0 {
		goto b1
	}
	cj = e
b2:
	aq = cj
f:
	gw = m.G1
	if gw == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gG = m.G1
	if gG == 1 {
		u = ak
		v = a1
		w = p
		x = 5
		goto a
	}
	ar = ck
	goto aa
bw:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 12
	fP = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	fR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	al = fQ
	am = fS
	H = fR
	goto bx
c:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = t
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = q
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = s
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	ck = 0
	goto q
by:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	j = fZ
	goto bz
bA:
	a4 = 0
	m.StepsLeft = b - 1
	f1 = Fn8712(m, al, 2865, a4, a4)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		q = al
		r = am
		s = H
		t = a4
		goto c
	}
	an = f1
	goto bB
bC:
	m.StepsLeft = b - 1
	f4 = Fn7586(m, an)
	a = m.M
	b = m.StepsLeft
	cb = 1
	f5 = m.G1
	if f5 == cb {
		q = an
		r = am
		s = H
		t = cb
		goto c
	}
	e = f4
	goto bD
bE:
	m.StepsLeft = b - 1
	f7 = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	I = f7
	goto bF
bG:
	cc = f8
	goto bH
bI:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 2) != 0 {
		goto b4
	}
	cd = I
b5:
	z = cd
	goto bJ
b4:
	m.StepsLeft = b - 1
	ga = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		q = e
		r = I
		s = H
		t = 2
		goto c
	}
	cd = ga
	goto b5
bK:
	gd = *(*int32)(unsafe.Add(a, uint32(z+12)))
	a5 = base.B2i32(gd != 1)
	goto bL
bM:
	m.StepsLeft = b - 1
	ce = Fn3565(m, z)
	a = m.M
	b = m.StepsLeft
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		J = z
		a6 = cf
		goto bR
	}
	ao = cf
	goto bN
bO:
	m.StepsLeft = b - 1
	gg = Fn7542(m, e)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		q = e
		r = z
		s = ao
		t = 3
		goto c
	}
	ap = gg
	goto bP
bQ:
	if ap == 0 {
		ch = ap
		ci = ao
		goto b0
	}
	aq = e
	goto f
bS:
	m.StepsLeft = b - 1
	gk = Fn3570(m, e)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		q = e
		r = J
		s = a6
		t = 4
		goto c
	}
	K = gk
	goto bT
bU:
	gn = base.B2i32(J == K)
	if J == K {
		aq = e
		goto f
	}
	a7 = gn
	goto bV
bW:
	m.StepsLeft = b - 1
	gq = Fn7542(m, e)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		q = e
		r = a7
		s = K
		t = 5
		goto c
	}
	a8 = gq
	goto bX
bY:
	cg = gs
	goto bZ
b1:
	m.StepsLeft = b - 1
	gu = Fn7659(m, e)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		q = e
		r = ch
		s = ci
		t = 6
		goto c
	}
	cj = gu
	goto b2
b3:
	ck = aq
	goto q
ab:
	ba = 0
	gJ = m.G1
	if gJ == 2 {
		goto b6
	}
	bc = p
	g = ar
	cl = ba
b7:
	gR = m.G1
	if gR == 2 {
		goto b8
	}
	bd = ba
b9:
	gY = m.G1
	if gY == 0 {
		goto ca
	}
	cm = ba
	as = cl
cb:
	g0 = m.G1
	if g0 == 0 {
		goto cc
	}
cd:
	g2 = m.G1
	cn = 0
	if base.B2i32(g2 == cn)|base.B2i32(bd == cn) != 0 {
		goto ce
	}
	bf = g
cf:
	g5 = m.G1
	if g5 == 0 {
		goto cg
	}
ch:
	bg = bf
ci:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(bd == 1) != 0 {
		goto cj
	}
ck:
	g9 = m.G1
	if g9 == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hj = m.G1
	if hj == 1 {
		u = ar
		v = a1
		w = p
		x = 6
		goto a
	}
	goto d
b6:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bb)))
	gP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = gO
	g = gP
	cl = gQ
	goto b7
s:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = cq
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bc
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = as
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	goto r
b8:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bd = gX
	goto b9
ca:
	gZ = m.G0
	be = gZ - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = g
	cm = base.B2i32(g == 0)
	as = be
	goto cb
cc:
	if cm != 0 {
		goto t
	}
	if g&3 != 0 {
		goto t
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if g1&31 == 5 {
		bg = g
		goto ci
	}
t:
	goto cd
ce:
	m.StepsLeft = b - 1
	g3 = Fn6094(m, g, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		cp = g
		cq = 0
		goto s
	}
	bf = g3
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bf
	goto ch
cj:
	m.StepsLeft = b - 1
	g7 = Fn7633(m, bc, bg)
	a = m.M
	b = m.StepsLeft
	co = 1
	g8 = m.G1
	if g8 == co {
		cp = bg
		cq = co
		goto s
	}
	goto ck
cl:
	m.G0 = as + 16
	goto r
ac:
	m.StepsLeft = b
	return p
}
func Fn6870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bU, bV, bW, bX, bY, u, bZ, b0, b1, b2, b3, h, q, c, aI int32
	var aJ, b4, b5, b6, b7, b8, b9, ca, i, cb, cc, A, e, ab, cd, ac int32
	var aK, ce, ad, aL, v, cf, aM, aN, cg, ch, ci, cj, ck, aO, cl, cm int32
	var w, aP, cn, co, cp, cq, cr, cs, ct, ae, cu, B, cv, aQ, aR, aS int32
	var aT, aU, af, C, cw, aV, cx, cy, ag, cz, D, aW, cA, cB, aX, cC int32
	var aY, cD, aZ, a0, a1, cE, cF, cG, cH, cI, cJ, a2, cK, cL, cM, E int32
	var cN, F, cO, cP, a3, cQ, cR, cS, cT, cU, a4, cV, cW, x, a5, cX int32
	var cY, cZ, c0, c1, c2, c3, ah, c4, G, c5, a6, a7, a8, a9, ba, ai int32
	var H, c6, bb, c7, c8, aj, c9, I, bc, da, db, bd, dc, be, dd, bf int32
	var bg, bh, de, df, dg, dh, di, dj, bi, dk, dl, dm, J, bj, dn, K int32
	var do, bk, ak, dp, al, am, bl, dq, an, bm, bn, dr, bo, bp, bq, ao int32
	var ap, br, ds, bs, y, r, bt, aq, L, dt, N, O, du, dv, dw, dx int32
	var dy, bu, f, P, g, dz, ar, dA, dB, dC, dD, dE, s, dF, dG, dH int32
	var dI, dJ, dK, as, Q, R, S, bv, bw, dL, dM, dN, dO, dP, dQ, dR int32
	var at, dS, dT, au, bx, dU, dV, dW, T, U, av, dX, by, bz, dY, dZ int32
	var j, d0, d1, bA, V, W, aw, d2, bB, bC, bD, d3, bE, bF, bG, bH int32
	var d4, bI, d5, d6, bJ, bK, bL, bM, d7, d8, d9, ea, eb, ec, t, ed int32
	var ee, ef, bN, eg, d, eh, X, ei, ax, ay, ej, ek, az, el, Y, em int32
	var aA, aB, en, eo, aC, ep, Z, eq, er, es, et, eu, aD, aE, aF, aG int32
	var ev, bO, ew, ex, ey, ez, eA, eB, eC, bP, eD, eE, eF, eG, eH, eI int32
	var eJ, bQ, eK, eL, aH, eM, bR, bS, eN, eO, eP, eQ, eR, eS, eT, bT int32
	var eU, eV, eW, eX, eY, eZ, e0, k, l, n, o, p, e1, e2, e3, e4 int32
	var e5, e6, z, e7, e8, e9 int32
	aa = 0
	bU = m.G1
	if bU == 2 {
		goto r
	}
	h = l0
	q = l1
	c = l2
	aI = aa
	aJ = aa
s:
	b4 = m.G1
	if b4 == 2 {
		goto t
	}
	i = aa
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	e = aI
	ab = aJ
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	v = ab
y:
	cf = m.G1
	aM = 0
	if base.B2i32(cf == aM)|base.B2i32(i == aM) != 0 {
		goto z
	}
	F = q
A:
	cO = m.G1
	if cO == 0 {
		goto B
	}
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	K = F
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	bk = K
	ak = v
G:
	dp = m.G1
	if dp == 0 {
		goto H
	}
	bt = bk
I:
	aq = bt
	L = ak
h:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	N = aq
	O = c
K:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
M:
	dw = m.G1
	if dw == 0 {
		goto N
	}
	f = N
	P = O
	g = L
O:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	d = P
Q:
	eh = m.G1
	if eh == 0 {
		goto R
	}
	X = h
S:
	ei = m.G1
	if ei == 0 {
		goto T
	}
	ay = X
U:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
W:
	az = ay
i:
	el = m.G1
	if el == 0 {
		goto X
	}
	Y = az
Y:
	em = m.G1
	if em == 0 {
		goto Z
	}
	aB = Y
aa:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
ac:
	aC = aB
j:
	ep = m.G1
	if ep != 0 {
		goto ad
	}
	Z = base.B2i32(d == 0)
ae:
	eq = m.G1
	if eq == 0 {
		goto af
	}
ag:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 6) != 0 {
		goto ah
	}
c:
	eu = m.G1
	if eu == 0 {
		goto ai
	}
	aD = Z
	aE = f
	aF = d
	aG = g
k:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
ak:
	e0 = m.G1
	if e0 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = bZ
	q = b3
	c = b0
	aI = b1
	aJ = b2
	goto s
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = p
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	m.StepsLeft = b
	return 0
t:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ca
	goto u
v:
	cc = m.G0
	A = cc - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	e = A
	ab = base.B2i32(c&1 == 0)
	goto w
x:
	if ab == 0 {
		goto am
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ad = ce & 32
	if ad != 0 {
		bk = q
		ak = ad
		goto G
	}
	aL = ad
an:
	v = aL
	goto y
am:
	ac = base.B2i32(c < 0)
	if c < 0 {
		aL = ac
		goto an
	}
	aK = base.B2i32(c != 1)
	if c != 1 {
		aq = aK
		L = ac
		goto h
	}
	aD = h
	aE = aK
	aF = c
	aG = ac
	goto k
z:
	aN = 0
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	w = q
	aP = aN
ap:
	cn = m.G1
	if cn == 2 {
		goto aq
	}
	ae = aN
ar:
	cu = m.G1
	if cu != 0 {
		goto as
	}
	B = base.B2i32(w&1 == 0)
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	af = w
	C = B
av:
	cw = m.G1
	aV = 0
	if base.B2i32(cw == aV)|base.B2i32(ae == aV) != 0 {
		goto aw
	}
	ag = af
ax:
	cz = m.G1
	if cz == 0 {
		goto ay
	}
	D = ag
	aW = C
az:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ae == 1) != 0 {
		goto aA
	}
	aY = D
aB:
	cD = m.G1
	if cD == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cN = m.G1
	if cN == 1 {
		k = h
		l = q
		n = c
		o = v
		p = 0
		goto a
	}
	F = E
	goto A
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	w = cl
	aP = cm
	goto ap
l:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a1
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	E = 0
	goto d
aq:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ae = ct
	goto ar
as:
	B = aP
	goto at
au:
	if B != 0 {
		D = w
		aW = B
		goto az
	}
	aQ = 0
	aR = w >> 1
	aS = aQ - aR
	aT = base.B2i32(aR == -1073741824)
	if aT != aQ {
		af = aT
		C = aS
		goto av
	}
	aU = 1
	E = aS<<(uint(aU)%32) | aU
	goto d
aw:
	m.StepsLeft = b - 1
	cx = Fn3269(m, C)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aZ = af
		a0 = C
		a1 = 0
		goto l
	}
	ag = cx
	goto ax
ay:
	E = ag
	goto d
aA:
	m.StepsLeft = b - 1
	cB = Fn3308(m, D)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cC = m.G1
	if cC == aX {
		aZ = D
		a0 = aW
		a1 = aX
		goto l
	}
	aY = cB
	goto aB
aC:
	E = aY
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	goto C
D:
	a3 = 0
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	x = c
	a5 = a3
aE:
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	ah = a3
aG:
	c4 = m.G1
	if c4 != 0 {
		goto aH
	}
	G = base.B2i32(x&1 == 0)
aI:
	c5 = m.G1
	if c5 == 0 {
		goto aJ
	}
	ai = x
	H = G
aK:
	c6 = m.G1
	bb = 0
	if base.B2i32(c6 == bb)|base.B2i32(ah == bb) != 0 {
		goto aL
	}
	aj = ai
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
	I = aj
	bc = H
aO:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ah == 1) != 0 {
		goto aP
	}
	be = I
aQ:
	dd = m.G1
	if dd == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = 1
	dn = m.G1
	if dn == bj {
		k = h
		l = F
		n = c
		o = v
		p = bj
		goto a
	}
	K = J
	goto E
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a4)))
	cW = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	x = cV
	a5 = cW
	goto aE
m:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bh
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bg
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	J = 0
	goto e
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ah = c3
	goto aG
aH:
	G = a5
	goto aI
aJ:
	if G != 0 {
		I = x
		bc = G
		goto aO
	}
	a6 = 0
	a7 = x >> 1
	a8 = a6 - a7
	a9 = base.B2i32(a7 == -1073741824)
	if a9 != a6 {
		ai = a9
		H = a8
		goto aK
	}
	ba = 1
	J = a8<<(uint(ba)%32) | ba
	goto e
aL:
	m.StepsLeft = b - 1
	c7 = Fn3269(m, H)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bf = ai
		bg = H
		bh = 0
		goto m
	}
	aj = c7
	goto aM
aN:
	J = aj
	goto e
aP:
	m.StepsLeft = b - 1
	db = Fn3308(m, I)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dc = m.G1
	if dc == bd {
		bf = I
		bg = bc
		bh = bd
		goto m
	}
	be = db
	goto aQ
aR:
	J = be
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	aq = K
	L = v
	goto h
H:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&16384 == 0 {
		goto aS
	}
	an = 1
	bm = al & 16744448
	if bm == 0 {
		y = an
		goto b
	}
	bn = c + 12
	dr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dr == 0 {
		goto aT
	}
	r = 0
f:
	if r != 0 {
		aD = h
		aE = r
		aF = c
		aG = ak
		goto k
	}
	bt = r
	goto I
b:
	r = y
	goto f
n:
	y = 1
	goto b
o:
	ap = ao<<2 + bq - 4
	br = ao
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ds != 0 {
		goto aV
	}
	bs = br - 1
	if bs != 0 {
		ap = ap - 4
		br = bs
		goto aU
	}
	goto n
aT:
	if bm == 32768 {
		y = an
		goto b
	}
	bp = int32(uint32(al)>>15) & 511
	if bp == 0 {
		y = an
		goto b
	}
	bq = bn
	ao = bp
	goto o
aW:
	bo = 1
	if am != bo {
		bq = bl
		ao = am
		goto o
	}
	y = bo
	goto b
aS:
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if am == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if dq == 0 {
		goto aW
	}
	r = 0
	goto f
aV:
	r = 0
	goto f
J:
	N = e + 8
	O = e + 4
	goto K
L:
	m.StepsLeft = b - 1
	Fn6904(m, N, O)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = h
		l = N
		n = O
		o = L
		p = 2
		goto a
	}
	goto M
N:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
	f = dx
	P = bu
	g = dy
	goto O
P:
	ar = 0
	dA = m.G1
	if dA == 2 {
		goto aX
	}
	as = P
	Q = h
	R = 15
	S = 20
	bv = ar
	bw = ar
aY:
	dL = m.G1
	if dL == 2 {
		goto aZ
	}
	at = ar
a0:
	dS = m.G1
	if dS == 0 {
		goto a1
	}
	T = as
	U = bv
	av = bw
a2:
	dX = m.G1
	by = 0
	if base.B2i32(dX == by)|base.B2i32(at == by) != 0 {
		goto a3
	}
	j = T
a4:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto a5
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if j&3 != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V&31 != 26 {
		goto g
	}
	if V&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V & -131078
	bC = V
	bD = bA
a6:
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	bE = bC
	bF = bD
	bG = base.B2i32(d3&64 == 0)
a7:
	if bG != 0 {
		goto a8
	}
	bH = 1
a9:
	if bH != 0 {
		goto ba
	}
bb:
	d6 = m.G1
	if d6 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eg = m.G1
	if eg == 1 {
		k = h
		l = f
		n = P
		o = g
		p = 3
		goto a
	}
	d = bN
	goto Q
aX:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 24
	dE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	dG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	as = dF
	Q = dK
	R = dG
	S = dH
	bv = dI
	bw = dJ
	goto aY
q:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bM
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = av
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 24
	bN = 0
	goto p
aZ:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	at = dR
	goto a0
a1:
	dT = m.G0
	au = dT - 16
	m.G0 = au
	bx = 12
	dU = *(*int32)(unsafe.Add(a, uint32(as+28)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+bx)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+328)))
	T = dW
	U = au
	av = au + bx
	goto a2
a3:
	bz = 1
	m.StepsLeft = b - 1
	dY = Fn4460(m, T, Q, R, bz, S, av)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == bz {
		bJ = T
		bK = R
		bL = S
		bM = 0
		goto q
	}
	j = dY
	goto a4
a5:
	bE = R
	bF = S
	bG = Q
	goto a7
g:
	W = int32(uint32(bA-12) >> 2)
	aw = 127
	d2 = base.B2i32(uint32(W) < uint32(aw))
	if uint32(W) < uint32(aw) {
		goto bd
	}
	bB = aw
be:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bB<<19 | 1610612736
	bC = d2
	bD = W
	goto a6
bd:
	bB = W
	goto be
a8:
	bH = d0
	goto a9
ba:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(at == 1) != 0 {
		goto bf
	}
bg:
	goto bb
bf:
	m.StepsLeft = b - 1
	Fn4461(m, j)
	a = m.M
	b = m.StepsLeft
	bI = 1
	d5 = m.G1
	if d5 == bI {
		bJ = j
		bK = bE
		bL = bF
		bM = bI
		goto q
	}
	goto bg
bc:
	m.G0 = U + 16
	bN = j
	goto p
R:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	X = base.B2i32(g == 0)
	goto S
T:
	if X != 0 {
		az = X
		goto i
	}
	ax = g & 3
	if ax != 0 {
		az = ax
		goto i
	}
	ay = ax
	goto U
V:
	m.StepsLeft = b - 1
	Fn4467(m, d, g)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = ay
		l = f
		n = d
		o = g
		p = 4
		goto a
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = f
	Y = base.B2i32(f == 0)
	goto Y
Z:
	if Y != 0 {
		aC = Y
		goto j
	}
	aA = f & 3
	if aA != 0 {
		aC = aA
		goto j
	}
	aB = aA
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4467(m, d, f)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		k = aB
		l = f
		n = d
		o = g
		p = 5
		goto a
	}
	goto ac
ad:
	Z = aC
	goto ae
af:
	if Z != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if er&8 != 0 {
		goto c
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		k = Z
		l = f
		n = d
		o = g
		p = 6
		goto a
	}
	goto c
ai:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
aj:
	bO = 0
	ew = m.G1
	if ew == 2 {
		goto bh
	}
	bP = bO
bi:
	eD = m.G1
	if eD == 2 {
		goto bj
	}
	bQ = bO
bk:
	eK = m.G1
	if eK == 0 {
		goto bl
	}
	aH = bP
bm:
	eM = m.G1
	bR = 0
	if base.B2i32(eM == bR)|base.B2i32(bQ == bR) != 0 {
		goto bn
	}
bo:
	eO = m.G1
	if eO == 0 {
		goto bp
	}
bq:
	eZ = m.G1
	if eZ == 1 {
		k = aD
		l = aE
		n = aF
		o = aG
		p = 7
		goto a
	}
	goto ak
bh:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bP = eC
	goto bi
br:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bS
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + bT
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = aH
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + bT
	goto bq
bj:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bQ = eJ
	goto bk
bl:
	eL = *(*int32)(unsafe.Add(a, _consts[108]))
	aH = eL
	goto bm
bn:
	bS = 0
	m.StepsLeft = b - 1
	Fn3993(m, aH, 16951680, bS)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto br
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, y, z, A, B, C, d, D, E, F, G, H, j, k, l, e int32
	var r, I, J, K, L, N, O, P, s, Q, R, n, S, f, b, T int32
	var o, p, U, t, V, W, u, X, i, v, w, Y, x, g, Z, aa int32
	var ab, ac, ad, ae, af, h, ag, ah, ai int32
	q = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	j = l0
	k = l1
	l = l2
	e = l3
	r = q
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	s = q
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	f = j
	b = r
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	o = k
	p = l
i:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(s == t) != 0 {
		goto j
	}
	u = f
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	x = u
m:
	g = x
a:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 20
	C = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = D
	k = E
	l = F
	e = G
	r = H
	goto c
o:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 20
	m.StepsLeft = c
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = P
	goto e
f:
	R = m.G0
	n = R - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(j+68)))
	f = S
	b = n
	goto g
h:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
		o = b + 8
		p = b + 4
		goto i
	}
	g = -217
	goto a
j:
	m.StepsLeft = c - 1
	V = Fn7464(m, f, o, p)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto o
	}
	u = V
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+8)))
	switch v {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+20)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	x = v
	goto m
p:
	g = -217
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 16
	g = 1
	goto a
q:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	g = w
	goto a
n:
	m.G0 = b + 16
	m.StepsLeft = c
	return g
}
func Fn7272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, aP, aQ, d, w int32
	var an, x, y, e, f, aR, aS, aT, aU, aV, aW, aX, i, aY, l, aZ int32
	var a0, ao, ap, U, j, z, a1, A, aq, V, W, X, a2, ar, a3, a4 int32
	var J, B, a5, as, a6, c, a7, K, Y, a8, at, a9, ba, bb, bc, L int32
	var C, N, O, P, Q, R, bd, be, au, bf, Z, bg, bh, bi, av, bj int32
	var n, D, E, F, G, H, I, bk, bl, bm, aw, aa, ab, ac, ad, ae int32
	var af, bn, bo, S, bp, bq, br, ax, ag, ah, ai, aj, ak, al, bs, bt int32
	var T, bu, bv, bw, ay, az, aA, aB, aC, aD, aE, bx, by, am, bz, bA int32
	var bB, o, p, q, r, s, t, u, v, bC, bD, bE, bF, bG, bH, k int32
	var bI, bJ, bK int32
	g = 0
	aF = m.G1
	if aF == 2 {
		goto c
	}
	d = l0
	w = g
	an = g
	x = g
	y = g
	e = g
	f = g
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	i = g
f:
	aY = m.G1
	if aY != 0 {
		goto g
	}
	l = base.B2i32(d == 0)
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	U = w
	j = l
	z = x
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	W = U
	X = y
l:
	a2 = m.G1
	ar = 0
	if base.B2i32(a2 == ar)|base.B2i32(i == ar) != 0 {
		goto m
	}
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	J = W
	B = X
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	L = d
	C = J
	N = j
	O = z
	P = B
	Q = e
	R = f
r:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	Z = L
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	n = Z
	D = C
	E = N
	F = O
	G = P
	H = Q
	I = R
b:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	aw = n
	aa = D
	ab = E
	ac = F
	ad = G
	ae = H
	af = I
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	S = aw
A:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	br = m.G1
	if br == 0 {
		goto D
	}
	ax = S
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	T = ax
G:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
	ay = T
	az = ag
	aA = ah
	aB = ai
	aC = aj
	aD = ak
	aE = al
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	am = ay
M:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 5) != 0 {
		goto N
	}
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aK
	w = aQ
	an = aP
	x = aL
	y = aM
	e = aN
	f = aO
	goto d
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 28
	m.StepsLeft = b
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	i = aX
	goto f
g:
	l = an
	goto h
i:
	if l != 0 {
		n = d
		D = w
		E = l
		F = x
		G = y
		H = e
		I = f
		goto b
	}
	if d&3 != 0 {
		n = d
		D = w
		E = l
		F = x
		G = y
		H = e
		I = f
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 != 12 {
		n = d
		D = w
		E = l
		F = x
		G = y
		H = e
		I = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = ao & -2
	U = ap
	j = ap
	z = ao
	goto j
k:
	A = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = base.B2i32(A == 18081116)
	if A == 18081116 {
		J = A
		B = aq
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if V != 0 {
		A = V
		goto Q
	}
	W = V
	X = aq
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18081116)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		o = d
		p = W
		q = j
		r = z
		s = X
		t = e
		u = f
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	as = d + 20
	if z&1 == 0 {
		goto R
	}
	c = as
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if a7 != 0 {
		aw = c
		aa = J
		ab = j
		ac = z
		ad = B
		ae = e
		af = f
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K == 0 {
		ax = c
		ag = J
		ah = j
		ai = K
		aj = B
		ak = e
		al = f
		goto E
	}
	Y = c + 20
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a8 == 0 {
		ay = c
		az = Y
		aA = j
		aB = K
		aC = B
		aD = e
		aE = f
		goto K
	}
	at = c + 24
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = bc
	C = Y
	N = at
	O = K
	P = bb
	Q = a9
	R = ba
	goto r
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	c = a6
	goto S
s:
	m.StepsLeft = b - 1
	be = Fn8092(m, O, Q, R, P, L)
	a = m.M
	b = m.StepsLeft
	au = 1
	bf = m.G1
	if bf == au {
		o = L
		p = C
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = au
		goto a
	}
	Z = be
	goto t
u:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = Z
	bi = *(*int32)(unsafe.Add(a, _consts[87]))
	av = 2
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = bi
	m.StepsLeft = b
	return av
v:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16841958)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = n
		p = D
		q = E
		r = F
		s = G
		t = H
		u = I
		v = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bo = *(*int32)(unsafe.Add(a, _consts[30]))
	S = bo
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16986573, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		o = S
		p = aa
		q = ab
		r = ac
		s = ad
		t = ae
		u = af
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bt = *(*int32)(unsafe.Add(a, _consts[30]))
	T = bt
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16986044, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		o = T
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	am = by
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16984631, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		o = am
		p = az
		q = aA
		r = aB
		s = aC
		t = aD
		u = aE
		v = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as, at, b, j int32
	var d, N, O, P, v, au, av, aw, ax, ay, az, aA, w, aB, k, Q int32
	var aC, z, R, aD, aE, S, aF, aG, A, T, U, l, B, n, aH, aI int32
	var V, aJ, C, D, E, aK, W, X, aL, aM, e, aN, Y, o, x, aO int32
	var p, aP, Z, F, aQ, aa, aR, aS, y, aT, h, q, aU, ab, aV, ac int32
	var r, aW, ad, s, t, u, aX, ae, af, ag, ah, aY, aZ, G, a0, a1 int32
	var a2, H, I, J, K, L, a3, a4, a5, a6, a7, a8, g, a9, ba, bb int32
	i = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	b = l0
	j = l1
	d = l2
	N = i
	O = i
	P = i
	v = i
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	w = i
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	l = N
	B = O
	n = P
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	E = j
n:
	aK = m.G1
	W = 0
	if base.B2i32(aK == W)|base.B2i32(w == W) != 0 {
		goto o
	}
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	e = E
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	o = n
	x = v
t:
	aO = m.G1
	if aO == 0 {
		goto u
	}
	p = x
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	F = e
x:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	y = F
c:
	aT = m.G1
	if aT == 0 {
		goto B
	}
C:
	h = y
	q = p
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	ad = b
F:
	s = ad
	t = h
	u = q
a:
	aX = m.G1
	if aX == 0 {
		goto G
	}
	ae = s
	af = t
	ag = o
	ah = u
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	G = ae
J:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(w == 2) != 0 {
		goto K
	}
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	m.StepsLeft = c
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = an
	j = ao
	d = ap
	N = aq
	O = at
	P = ar
	v = as
	goto h
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 28
	m.StepsLeft = c
	return
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	w = aA
	goto j
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 == 0 {
		goto N
	}
	if k&1073745920 != 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	A = aG
e:
	T = A + j
	U = *(*int32)(unsafe.Add(a, uint32(b+12)))
	l = U
	B = T
	n = base.B2i32(d <= T-U)
	goto l
N:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	if k&31 != 26 {
		goto b
	}
	if k&118810 == 53274 {
		goto b
	}
	if k&131072 != 0 {
		goto P
	}
	Q = 1610612736
Q:
	z = Q
R:
	R = 66584576
	if z&R != R {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD+16))))
	S = aE
T:
	A = S - j - 16
	goto e
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	z = aC
	goto R
P:
	Q = 1879048193
	goto Q
S:
	S = int32(uint32(z)>>17)&508 + 12
	goto T
O:
	aF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	A = aF
	goto e
m:
	if n != 0 {
		e = j
		goto r
	}
	aI = base.B2i32(b == 0)
	if b == 0 {
		D = aI
		goto f
	}
	V = b & 3
	if V != 0 {
		D = V
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	C = aJ & 8
	if C != 0 {
		ae = b
		af = C
		ag = n
		ah = v
		goto H
	}
	D = C
f:
	E = D
	goto n
o:
	X = 0
	m.StepsLeft = c - 1
	Fn7521(m, b, l, X, d)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		H = b
		I = E
		J = n
		K = v
		L = X
		goto d
	}
	goto p
q:
	m.StepsLeft = c
	return
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	o = Y
	x = base.B2i32(Y&8192 == 0)
	goto t
u:
	if x != 0 {
		h = e
		q = x
		goto D
	}
	p = base.B2i32(b == 0)
	goto v
w:
	if p != 0 {
		y = e
		goto c
	}
	if b&3 != 0 {
		y = e
		goto c
	}
	if o&1073745920 == 0 {
		y = e
		goto c
	}
	Z = base.B2i32(d <= e)
	if d <= e {
		s = b
		t = Z
		u = p
		goto a
	}
	F = Z
	goto x
y:
	m.StepsLeft = c - 1
	Fn7521(m, b, l, 0, d)
	a = m.M
	c = m.StepsLeft
	aa = 1
	aR = m.G1
	if aR == aa {
		H = b
		I = F
		J = o
		K = p
		L = aa
		goto d
	}
	goto z
A:
	m.StepsLeft = c
	return
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = B - d
	goto C
E:
	if d <= h {
		s = b
		t = h
		u = q
		goto a
	}
	ab = b + 16
	if o&8192 != 0 {
		goto U
	}
	ac = ab
V:
	r = ac + l
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aW)
	if d < 2 {
		s = r
		t = h
		u = q
		goto a
	}
	if d == 0 {
		s = r
		t = h
		u = q
		goto a
	}
	base.MemoryFill(m, r, int32(0), d)
	ad = r
	goto F
U:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aV
	goto V
G:
	m.StepsLeft = c
	return
I:
	aZ = *(*int32)(unsafe.Add(a, _consts[30]))
	G = aZ
	goto J
K:
	m.StepsLeft = c - 1
	Fn3993(m, G, 16901375, 0)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		H = G
		I = af
		J = ag
		K = ah
		L = 2
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, aU, aV, s int32
	var o, O, B, j, ab, C, D, aW, aX, aY, aZ, a0, a1, a2, c, a3 int32
	var E, a4, F, a5, ac, ad, t, ae, af, a6, a7, a8, p, G, k, a9 int32
	var ag, P, ba, bb, u, bc, bd, be, bf, bg, bh, ah, bi, bj, Q, H int32
	var bk, bl, bm, bn, bo, bp, bq, R, br, ai, bs, bt, S, bu, bv, aj int32
	var bw, ak, al, bx, by, bz, bA, bB, bC, am, bD, bE, bF, an, bG, bH int32
	var bI, bJ, ao, bK, T, I, ap, U, V, bL, W, aq, ar, as, bM, at int32
	var au, v, av, aw, bN, bO, bP, w, J, q, bQ, ax, bR, bS, x, bT int32
	var bU, bV, bW, bX, bY, ay, bZ, b0, X, K, b1, b2, b3, b4, b5, b6 int32
	var b7, Y, b8, az, b9, ca, Z, cb, cc, aA, cd, aB, aC, ce, cf, cg int32
	var ch, ci, cj, aD, ck, cl, cm, cn, co, cp, cq, cr, aa, L, aE, aF int32
	var aG, l, N, y, z, cs, ct, cu, r, cv, cw, cx, cy, aH, aI, cz int32
	var cA, cB, cC, cD, cE, cF, cG, d, e, f, g, h, cH, cI, cJ, cK int32
	var cL, cM, n, cN, cO, cP int32
	_, _, _, _, _ = bv, cc, cp, cA, cE
	A = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	s = l0
	o = l1
	O = l2
	B = l3
	j = l4
	ab = A
	C = A
	D = A
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	c = A
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	E = ab
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	F = E
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	ac = F
p:
	ad = j
	t = ac
	ae = C
	af = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	p = ad
	G = ae
	k = af
s:
	a9 = m.G1
	ag = 0
	if base.B2i32(a9 == ag)|base.B2i32(c == ag) != 0 {
		goto t
	}
	u = G
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(c == 1) != 0 {
		goto v
	}
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 2) != 0 {
		goto x
	}
	ao = u
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	U = t
	V = ao
A:
	bL = m.G1
	if bL == 0 {
		l = p
		N = U
		y = V
		z = k
		goto b
	}
	W = p
	aq = U
	ar = V
	as = k
B:
	bM = m.G1
	if bM != 0 {
		goto C
	}
	at = W + 1
D:
	au = W
	v = at
	av = ar
	aw = as
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto F
	}
	w = au
	J = av
	q = aw
G:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
	x = J
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
K:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(c == 5) != 0 {
		goto L
	}
M:
	cr = m.G1
	if cr == 0 {
		goto N
	}
	aF = v
	aG = x
O:
	l = w
	N = aF
	y = aG
	z = q
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(c == 6) != 0 {
		goto P
	}
	r = N
Q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(c == 7) != 0 {
		goto R
	}
S:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto T
	}
	aH = base.B2i32(s == 0)
U:
	if aH != 0 {
		goto V
	}
	aI = 1
W:
	if aI != 0 {
		goto X
	}
Y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 9) != 0 {
		goto Z
	}
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 32
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = aO
	o = aV
	O = aP
	B = aQ
	j = aR
	ab = aS
	C = aT
	D = aU
	goto h
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = h
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = g
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 32
	m.StepsLeft = b
	return 0
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c = a2
	goto j
k:
	if B != 0 {
		goto ac
	}
	if !(j < 0) {
		m.StepsLeft = b
		return j + 1
	}
ac:
	E = base.B2i32(j <= 0)
	goto l
m:
	if E != 0 {
		l = j
		N = E
		y = C
		z = D
		goto b
	}
	F = base.B2i32(s == 0)
	goto n
o:
	if F != 0 {
		W = j
		aq = F
		ar = C
		as = D
		goto B
	}
	ac = j + 1
	goto p
r:
	a7 = *(*int32)(unsafe.Add(a, _consts[28]))
	a8 = *(*int32)(unsafe.Add(a, _consts[102]))
	p = 0
	G = a7
	k = a8
	goto s
t:
	P = 0
	m.StepsLeft = b - 1
	ba = Fn7527(m, G, P, P, k)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		d = p
		e = t
		f = G
		g = k
		h = P
		goto a
	}
	u = ba
	goto u
v:
	bd = m.G1
	if bd == 2 {
		goto ad
	}
	Q = u
	H = o
ae:
	bk = m.G1
	if bk == 2 {
		goto af
	}
	R = 0
ag:
	br = m.G1
	ai = 0
	if base.B2i32(br == ai)|base.B2i32(R == ai) != 0 {
		goto ah
	}
	S = H
ai:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(R == 1) != 0 {
		goto aj
	}
c:
	an = 1
	bG = m.G1
	if bG == an {
		d = p
		e = t
		f = u
		g = k
		h = an
		goto a
	}
	goto w
ad:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Q = bi
	H = bj
	goto ae
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = al
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(am))) = Q
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	goto c
af:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	R = bq
	goto ag
ah:
	m.StepsLeft = b - 1
	bs = Fn3568(m, H)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ak = H
		al = 0
		goto d
	}
	S = bs
	goto ai
aj:
	m.StepsLeft = b - 1
	bv = Fn3597(m, Q, S)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bw = m.G1
	if bw == aj {
		ak = S
		al = aj
		goto d
	}
	goto c
x:
	m.StepsLeft = b - 1
	bI = Fn3077(m, s, u)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		d = p
		e = t
		f = u
		g = k
		h = 2
		goto a
	}
	ao = bI
	goto y
z:
	T = 1
	I = t - T
	ap = base.B2i32(uint32(T) < uint32(I))
	if uint32(T) < uint32(I) {
		ad = p
		t = I
		ae = ap
		af = k
		goto q
	}
	U = I
	V = ap
	goto A
C:
	at = aq
	goto D
F:
	bO = *(*int32)(unsafe.Add(a, _consts[28]))
	bP = *(*int32)(unsafe.Add(a, _consts[102]))
	w = 0
	J = bO
	q = bP
	goto G
H:
	ax = 0
	m.StepsLeft = b - 1
	bR = Fn7527(m, J, ax, ax, q)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		d = w
		e = v
		f = J
		g = q
		h = 3
		goto a
	}
	x = bR
	goto I
J:
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	X = x
	K = o
al:
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	Y = 0
an:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(Y == az) != 0 {
		goto ao
	}
	Z = K
ap:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(Y == 1) != 0 {
		goto aq
	}
e:
	cn = m.G1
	if cn == 1 {
		d = w
		e = v
		f = x
		g = q
		h = 4
		goto a
	}
	goto K
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	X = bZ
	K = b0
	goto al
f:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aC
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = X
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	goto e
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	Y = b7
	goto an
ao:
	m.StepsLeft = b - 1
	b9 = Fn3568(m, K)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aB = K
		aC = 0
		goto f
	}
	Z = b9
	goto ap
aq:
	m.StepsLeft = b - 1
	cc = Fn3597(m, X, Z)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cd = m.G1
	if cd == aA {
		aB = Z
		aC = aA
		goto f
	}
	goto e
L:
	m.StepsLeft = b - 1
	cp = Fn8777(m, x)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		d = w
		e = v
		f = x
		g = q
		h = 5
		goto a
	}
	goto M
N:
	aa = 1
	L = v - aa
	aE = base.B2i32(uint32(aa) < uint32(L))
	if uint32(aa) < uint32(L) {
		au = w
		v = L
		av = aE
		aw = q
		goto E
	}
	aF = L
	aG = aE
	goto O
P:
	m.StepsLeft = b - 1
	ct = Fn7622(m, o, O, B)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		d = l
		e = N
		f = y
		g = z
		h = 6
		goto a
	}
	r = ct
	goto Q
R:
	m.StepsLeft = b - 1
	Fn7608(m, r, o)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		d = l
		e = r
		f = y
		g = z
		h = 7
		goto a
	}
	goto S
T:
	aH = o
	goto U
V:
	aI = cx
	goto W
X:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(c == 8) != 0 {
		goto ar
	}
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	goto Y
ar:
	m.StepsLeft = b - 1
	cA = Fn3077(m, s, r)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		d = l
		e = r
		f = y
		g = z
		h = 8
		goto a
	}
	goto as
at:
	m.StepsLeft = b
	return l
Z:
	m.StepsLeft = b - 1
	cE = Fn8777(m, r)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		d = l
		e = r
		f = y
		g = z
		h = 9
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return l
}
func Fn8072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aN, aO, aP, aQ, aR, k, aS, aT, aU, aV, aW, aX, c, d, aj int32
	var r, s, t, aY, aZ, a0, a1, a2, a3, a4, u, a5, F, a6, ak, al int32
	var a7, am, an, X, f, g, a8, v, ao, Y, Z, aa, a9, ap, ba, bb int32
	var aq, n, bc, ar, bd, ab, e, ac, be, bf, h, bg, as, at, G, ad int32
	var w, x, bh, H, ae, af, bi, au, bj, bk, av, bl, aw, ax, bm, i int32
	var ay, az, ag, aA, aB, aC, aD, aE, aF, aG, ah, bn, aH, aI, ai, aJ int32
	var aK, aL, bo, y, o, z, A, B, C, bp, bq, br, I, J, D, K int32
	var L, N, bs, bt, bu, O, P, Q, R, S, T, U, bv, bw, bx, by int32
	var bz, bA, l, bB, bC, bD int32
	var bE, p, aM, bF, j, bG, E, V, W int64
	q = 0
	aN = m.G1
	if aN == 2 {
		goto d
	}
	c = l0
	d = l1
	aj = q
	r = q
	s = q
	t = q
	p = 0
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	u = q
g:
	a5 = m.G1
	if a5 != 0 {
		goto h
	}
	F = base.B2i32(d == 0)
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	X = F
	f = r
	g = s
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	Z = X
	aa = t
m:
	a9 = m.G1
	ap = 0
	if base.B2i32(a9 == ap)|base.B2i32(u == ap) != 0 {
		goto n
	}
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	aq = Z
	n = aa
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	e = d
	ac = aq
	j = p
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	G = ac
	ad = f
	w = g
	x = n
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	af = ad
w:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	av = af
A:
	bl = m.G1
	if bl != 0 {
		goto B
	}
	aw = G + 20
	ax = 0
	if w&1 == ax {
		goto C
	}
	i = aw
D:
	bG = *(*int64)(unsafe.Add(a, uint32(i)))
	if bG != 0 {
		aI = c
		ai = ax
		aJ = i
		aK = w
		aL = x
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	ay = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ay
	az = ay + 208
	ag = *(*int32)(unsafe.Add(a, uint32(az)))
	if ag != 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = j
	*(*int32)(unsafe.Add(a, uint32(az))) = i
	aA = ag
	aB = i
	aC = 1
H:
	aD = aA
	aE = aB
	aF = w
	aG = x
	ah = aC
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	aH = ah
K:
	aI = aD
	ai = aH
	aJ = aE
	aK = aF
	aL = aG
E:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	y = aI
	o = e
	z = ai
	A = aJ
	B = aK
	C = aL
	E = j
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	I = y
	J = o
	D = z
	K = A
	L = B
	N = C
	V = E
c:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(u == 3) != 0 {
		goto P
	}
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bE = *(*int64)(unsafe.Add(a, uint32(k)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aS
	d = aX
	aj = aT
	r = aU
	s = aV
	t = aW
	p = bE
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = U
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = W
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 32
	m.StepsLeft = b
	return 0
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	u = a4
	goto g
h:
	F = aj
	goto i
j:
	if F != 0 {
		y = c
		o = d
		z = F
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	ak = d & 3
	if ak != 0 {
		y = c
		o = d
		z = ak
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = base.B2i32(al&31 != 12)
	if al&31 != 12 {
		y = c
		o = d
		z = a7
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = am & -2
	X = an
	f = am
	g = an
	goto k
l:
	v = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = base.B2i32(v == 18085408)
	if v == 18085408 {
		aq = v
		n = ao
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if Y != 0 {
		v = Y
		goto S
	}
	Z = Y
	aa = ao
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18085408)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		O = c
		P = d
		Q = Z
		R = f
		S = g
		T = aa
		W = p
		U = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = d + 20
	if f&1 == 0 {
		goto T
	}
	ab = ar
U:
	aM = *(*int64)(unsafe.Add(a, uint32(c+32)))
	bF = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	e = ab
	ac = base.B2i32(aM != bF)
	j = aM
	goto s
T:
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	ab = bd
	goto U
t:
	if ac == 0 {
		goto V
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if h == 0 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	if h&3 != 0 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg&31 != 12 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+16)))
	at = as & -2
	G = h
	ad = at
	w = as
	x = at
	goto u
V:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = c
	aE = f
	aF = g
	aG = n
	ah = bf + 1
	goto I
v:
	H = ad
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18084512 {
		av = H
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ae != 0 {
		H = ae
		goto W
	}
	af = ae
	goto w
x:
	m.StepsLeft = b - 1
	Fn4019(m, x, 18084512)
	a = m.M
	b = m.StepsLeft
	au = 1
	bj = m.G1
	if bj == au {
		O = c
		P = e
		Q = G
		R = af
		S = w
		T = x
		W = j
		U = au
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aA = c
	aB = av
	aC = G
	goto H
C:
	bm = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = bm
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ag
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	aH = 6
	goto K
L:
	m.StepsLeft = b
	return ai
M:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16820694)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		O = y
		P = o
		Q = z
		R = A
		S = B
		T = C
		W = E
		U = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn4020(m, D, 16782526)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		O = I
		P = J
		Q = D
		R = K
		S = L
		T = N
		W = V
		U = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bT, bU, bV, bW, bX, h, bY, bZ, b0, b1, b2, b3, b4, b5, e int32
	var d, L, ak, a2, al, N, w, b6, b7, b8, b9, ca, cb, cc, i, cd int32
	var ce, a3, c, cf, a4, O, cg, ch, ci, cj, ck, P, cl, cm, cn, co int32
	var j, x, C, a5, cp, cq, cr, cs, ct, cu, cv, am, cw, y, cx, cy int32
	var a6, a7, a8, Q, R, cz, an, a9, cA, ba, cB, cC, cD, bb, cE, bc int32
	var S, T, cF, cG, ao, cH, bd, cI, cJ, be, bf, bg, bh, cK, cL, cM int32
	var cN, cO, cP, U, cQ, cR, cS, bi, cT, k, cU, V, cV, cW, cX, bj int32
	var ap, bk, cY, cZ, W, f, c0, bl, aq, c1, D, c2, c3, c4, c5, c6 int32
	var E, c7, c8, c9, da, db, F, z, bm, bn, ar, dc, dd, de, df, dg int32
	var dh, di, X, dj, dk, bo, dl, dm, as, l, dn, Y, do, bp, dp, dq int32
	var Z, dr, ds, aa, dt, du, bq, dv, at, dw, dx, dy, au, av, aw, dz int32
	var br, dA, dB, dC, ax, ay, az, aA, aB, dD, dE, dF, dG, dH, dI, G int32
	var dJ, dK, dL, bs, dM, aC, dN, ab, dO, dP, dQ, g, dR, H, dS, dT int32
	var dU, dV, ac, aD, aE, ad, bt, bu, bv, bw, bx, aF, by, bz, aG, bA int32
	var bB, aH, bC, bD, dW, aI, dX, A, dY, dZ, ae, d0, d1, d2, aJ, d3 int32
	var af, d4, d5, d6, bE, I, ag, d7, ah, aK, aL, aM, aN, d8, bF, d9 int32
	var ea, bG, aO, aP, aQ, aR, eb, bH, aS, ec, ai, ed, ee, ef, eg, eh int32
	var J, ei, ej, ek, el, em, aT, aj, bI, aU, bJ, en, eo, ep, eq, er int32
	var es, et, aV, eu, bK, aW, aX, aY, ev, bL, ew, ex, B, ey, bM, ez int32
	var eA, bN, aZ, eB, bO, eC, eD, bP, bQ, bR, eE, eF, eG, eH, eI, eJ int32
	var K, eK, eL, eM, bS, eN, a0, eO, eP, a1, eQ, eR, eS, o, p, q int32
	var r, s, t, u, eT, eU, eV, eW, eX, eY, n, eZ, e0, e1 int32
	_ = dA
	v = 0
	bT = m.G1
	if bT == 2 {
		goto n
	}
	e = l0
	d = l1
	L = l2
	ak = v
	a2 = v
	al = v
	N = v
	w = v
o:
	b6 = m.G1
	if b6 == 2 {
		goto p
	}
	i = v
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	c = a2
s:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(i == a4) != 0 {
		goto t
	}
	k = al
u:
	cU = m.G1
	if cU != 0 {
		goto v
	}
	V = base.B2i32(uint32(e-3) <= 4294967293)
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	W = V
	f = N
y:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	aq = W
A:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
C:
	aC = aq
e:
	dN = m.G1
	if dN != 0 {
		goto D
	}
	ab = c + 12
E:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	g = ab
G:
	dR = m.G1
	if dR != 0 {
		goto H
	}
	H = base.B2i32(g == 0)
I:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	A = k
K:
	dY = m.G1
	if dY == 0 {
		goto L
	}
	ae = e
M:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	aJ = ae
O:
	d3 = m.G1
	if d3 == 0 {
		I = aJ
		ag = A
		goto b
	}
	af = aJ
P:
	d4 = m.G1
	if d4 == 0 {
		goto Q
	}
	bE = af
R:
	I = bE
	ag = A
b:
	d7 = m.G1
	if d7 == 0 {
		goto S
	}
	ah = I
	aK = g
	aL = ag
	aM = f
	aN = H
T:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 4) != 0 {
		goto U
	}
V:
	ea = m.G1
	if ea == 0 {
		goto W
	}
	bG = ah
	aO = aK
	aP = aL
	aQ = aM
	aR = aN
X:
	eb = m.G1
	if eb == 0 {
		goto Y
	}
	aS = bG
Z:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
	a0 = aS
ab:
	eO = m.G1
	if eO == 0 {
		goto ac
	}
	a1 = d
ad:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
af:
	eS = m.G1
	if eS == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 32
	bX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bY
	d = b5
	L = bZ
	ak = b0
	a2 = b1
	al = b2
	N = b3
	w = b4
	goto o
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = u
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = t
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 32
	m.StepsLeft = b
	return 0
p:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	i = cc
	goto q
r:
	ce = m.G0
	a3 = ce - 16
	m.G0 = a3
	c = a3
	goto s
t:
	O = 0
	cg = m.G1
	if cg == 2 {
		goto ah
	}
	j = L
	x = 18089328
	C = O
	a5 = O
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	am = O
ak:
	cw = m.G1
	if cw != 0 {
		goto al
	}
	y = base.B2i32(j == 0)
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	a8 = O
	Q = C
	R = y
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
aq:
	cA = m.G1
	ba = 0
	if base.B2i32(cA == ba)|base.B2i32(am == ba) != 0 {
		goto ar
	}
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	S = Q
	T = R
c:
	cF = m.G1
	if cF == 0 {
		goto aw
	}
	ao = x
ax:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(am == 1) != 0 {
		goto ay
	}
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cT = m.G1
	if cT == 1 {
		o = e
		p = d
		q = ak
		r = al
		s = N
		t = w
		u = 0
		goto a
	}
	k = bi
	goto u
ah:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(P)+8))
	co = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = cl
	x = cm
	C = co
	a5 = cn
	goto ai
g:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bh
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bf
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	bi = 0
	goto f
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	am = cv
	goto ak
al:
	y = a5
	goto am
an:
	if y != 0 {
		S = C
		T = y
		goto c
	}
	if j&3 != 0 {
		S = C
		T = y
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if cy&31 != 12 {
		S = C
		T = y
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	a7 = a6 & -2
	a8 = a7
	Q = a6
	R = a7
	goto ao
ap:
	an = a8
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == an {
		goto au
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(an+52)))
	if a9 != 0 {
		an = a9
		goto aB
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4019(m, R, x)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		be = x
		bf = Q
		bg = R
		bh = 0
		goto g
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bb = j + 20
	if Q&1 != 0 {
		goto aC
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cE
aD:
	bi = bc
	goto f
aC:
	bc = bb
	goto aD
aw:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = cG
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4020(m, j, ao)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cI = m.G1
	if cI == bd {
		be = ao
		bf = S
		bg = T
		bh = bd
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	V = ak
	goto w
x:
	if V != 0 {
		ah = e
		aK = V
		aL = k
		aM = N
		aN = w
		goto T
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cW
	cX = m.G0
	bj = 16
	ap = cX - bj
	m.G0 = ap
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bk
	cY = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	cZ = Fn8588(m, cY)
	a = m.M
	b = m.StepsLeft
	m.G0 = ap + bj
	W = base.B2i32(e != 2)
	f = base.B2i32(cZ != 0)
	goto y
z:
	if W != 0 {
		aC = W
		goto e
	}
	bl = base.B2i32(f == 0)
	if f == 0 {
		aC = bl
		goto e
	}
	aq = bl
	goto A
B:
	D = 0
	c2 = m.G1
	if c2 == 2 {
		goto aE
	}
	F = 16790842
	z = D
	bm = D
	bn = D
	ar = D
aF:
	dc = m.G1
	if dc == 2 {
		goto aG
	}
	X = D
aH:
	dj = m.G1
	if dj == 0 {
		goto aI
	}
	as = bm
	l = bn
aJ:
	dn = m.G1
	if dn == 0 {
		goto aK
	}
	Y = as
aL:
	do = m.G1
	bp = 0
	if base.B2i32(do == bp)|base.B2i32(X == bp) != 0 {
		goto aM
	}
	Z = Y
aN:
	dr = m.G1
	if dr == 0 {
		goto aO
	}
	aa = ar
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(X == 1) != 0 {
		goto aQ
	}
	at = z
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	au = F
	av = at
	aw = Z
aT:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(X == 2) != 0 {
		goto aU
	}
h:
	dC = m.G1
	if dC == 0 {
		goto aV
	}
i:
	bs = 1
	dM = m.G1
	if dM == bs {
		o = e
		p = d
		q = aq
		r = k
		s = f
		t = w
		u = bs
		goto a
	}
	goto C
aE:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 20
	c6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	da = *(*int32)(unsafe.Add(a, uint32(E)+16))
	db = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = c7
	z = db
	bm = c8
	bn = c9
	ar = da
	goto aF
d:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = aB
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aA
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	goto i
aG:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	X = di
	goto aH
aI:
	dk = m.G0
	bo = dk - 16
	m.G0 = bo
	m.StepsLeft = b - 1
	dl = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	as = base.B2i32(dm == 2)
	l = bo
	goto aJ
aK:
	if as != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	Y = l + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	dp = Fn8830(m, Y)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		ax = F
		ay = z
		az = Y
		aA = ar
		aB = 0
		goto d
	}
	Z = dp
	goto aN
aO:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = ds
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn4000(m, 0, Z, aa, F, z)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dv = m.G1
	if dv == bq {
		ax = F
		ay = z
		az = Z
		aA = aa
		aB = bq
		goto d
	}
	at = du
	goto aR
aS:
	dx = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at
	dy = *(*int32)(unsafe.Add(a, _consts[72]))
	au = dx
	av = dy
	aw = l + 12
	goto aT
aU:
	br = 1
	m.StepsLeft = b - 1
	dA = Fn8712(m, au, av, br, aw)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == br {
		ax = au
		ay = av
		az = aw
		aA = aa
		aB = 2
		goto d
	}
	goto h
aV:
	m.G0 = l + 16
	goto i
D:
	ab = aC
	goto E
F:
	m.StepsLeft = b - 1
	dP = Fn7957(m, ab)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = e
		p = d
		q = ab
		r = k
		s = f
		t = w
		u = 2
		goto a
	}
	g = dP
	goto G
H:
	H = w
	goto I
J:
	if H != 0 {
		goto j
	}
	if g == 3249 {
		goto aW
	}
	dV = *(*int32)(unsafe.Add(a, uint32(k+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(dV+48)))
	if ac == 0 {
		goto j
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aE <= aD {
		aI = aD
		goto k
	}
	if 174 < uint32(g) {
		goto aX
	}
	ad = g
aY:
	bt = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bu = 2
	bv = bt + aE<<(uint(bu)%32)
	bw = 1
	bx = aE - bw
	aF = ad & bx
	by = *(*int32)(unsafe.Add(a, uint32(bv+aF<<(uint(bu)%32))))
	if ad != int32(uint32(by)>>(uint(bw)%32)) {
		goto aZ
	}
	bD = aF
a0:
	dW = *(*int32)(unsafe.Add(a, uint32(bt+bD<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = dW
	aI = 1
k:
	if aI != 0 {
		dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		I = dX
		ag = ac
		goto b
	}
j:
	A = base.B2i32(f == 0)
	goto K
aW:
	dT = *(*int32)(unsafe.Add(a, uint32(k+24)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+52)))
	I = dU
	ag = k
	goto b
aX:
	ad = int32(uint32(g) >> 4)
	goto aY
aZ:
	bz = aF
	aG = 1
	bA = by
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA&1 == 0 {
		aI = aD
		goto k
	}
	bB = 1
	aH = (bz + aG) & bx
	bC = *(*int32)(unsafe.Add(a, uint32(bv+aH<<2)))
	if ad != int32(uint32(bC)>>(uint(bB)%32)) {
		bz = aH
		aG = aG + bB
		bA = bC
		goto a1
	}
	bD = aH
	goto a0
L:
	if A != 0 {
		af = e
		goto P
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = dZ
	goto M
N:
	m.StepsLeft = b - 1
	d1 = Fn8777(m, ae)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		o = ae
		p = d
		q = g
		r = A
		s = f
		t = H
		u = 3
		goto a
	}
	aJ = d1
	goto O
Q:
	d5 = base.B2i32(af == 1)
	if af == 1 {
		bG = d5
		aO = g
		aP = A
		aQ = f
		aR = H
		goto X
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bE = d6
	goto R
S:
	m.G0 = c + 16
	m.StepsLeft = b
	return I
U:
	bF = 1
	m.StepsLeft = b - 1
	Fn8601(m, ah, bF, 2)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == bF {
		o = ah
		p = d
		q = aK
		r = aL
		s = aM
		t = aN
		u = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	aS = bH
	goto Z
aa:
	ai = 0
	ed = m.G1
	if ed == 2 {
		goto a2
	}
	aT = 16994649
	aj = c
	bI = ai
	aU = ai
	bJ = ai
a3:
	en = m.G1
	if en == 2 {
		goto a4
	}
	aV = ai
a5:
	eu = m.G1
	if eu == 0 {
		goto a6
	}
	aX = bI
	aY = bJ
a7:
	ev = m.G1
	bL = 0
	if base.B2i32(ev == bL)|base.B2i32(aV == bL) != 0 {
		goto a8
	}
	B = aX
a9:
	ey = m.G1
	if ey == 0 {
		goto ba
	}
	aZ = aU
bb:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aV == 1) != 0 {
		goto bc
	}
bd:
	eD = m.G1
	if eD == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eN = m.G1
	if eN == 1 {
		o = aS
		p = d
		q = aO
		r = aP
		s = aQ
		t = aR
		u = 5
		goto a
	}
	a0 = bS
	goto ab
a2:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 20
	eh = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	ej = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(J)+12))
	el = *(*int32)(unsafe.Add(a, uint32(J)+16))
	em = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aT = ei
	aj = em
	bI = ej
	aU = ek
	bJ = el
	goto a3
m:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bR
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aT
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aY
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
	bS = 0
	goto l
a4:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aV = et
	goto a5
a6:
	bK = m.G0
	aW = bK - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aj
	aX = bK
	aY = aW
	goto a7
a8:
	m.StepsLeft = b - 1
	ew = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bP = aX
		bQ = aU
		bR = 0
		goto m
	}
	B = ew
	goto a9
ba:
	bM = B + 16
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if ez&32 != 0 {
		goto bf
	}
	bN = bM
bg:
	aZ = bN
	goto bb
bf:
	eA = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = eA
	goto bg
bc:
	m.StepsLeft = b - 1
	Fn7445(m, B, aZ, aT, aj)
	a = m.M
	b = m.StepsLeft
	bO = 1
	eC = m.G1
	if eC == bO {
		bP = B
		bQ = aZ
		bR = bO
		goto m
	}
	goto bd
be:
	m.G0 = aY + 16
	bS = B
	goto l
ac:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = eP
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4764(m, a0, L, a1)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		o = a0
		p = a1
		q = aO
		r = aP
		s = aQ
		t = aR
		u = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bc, bd, be, bf, bg, j, bh, bi, bj, bk, bl, bm, bn, t, g int32
	var u, P, av, aw, ax, bo, bp, bq, br, bs, bt, bu, q, bv, bw, h int32
	var ay, bx, by, az, bz, Q, f, v, c, aA, bA, bB, aB, w, e, bC int32
	var aC, R, x, S, bD, T, aD, y, bE, aE, U, aF, V, bF, z, A int32
	var W, bG, aG, bH, bI, X, bJ, aH, aI, n, bK, i, bL, B, bM, C int32
	var bN, aJ, D, bO, Y, o, aK, aL, aM, aN, Z, aO, aP, aQ, aa, aR int32
	var aS, bP, r, ab, ac, s, bQ, ad, bR, bS, bT, bU, bV, aT, bW, bX int32
	var ae, aU, bY, af, bZ, b0, b1, b2, b3, b4, b5, b6, aV, b7, b8, ag int32
	var b9, aW, ca, cb, ah, cc, cd, ce, cf, cg, ch, aX, ci, cj, ck, aY int32
	var aZ, cl, E, cm, cn, co, ai, cp, a0, a1, aj, cq, a2, cr, cs, ct int32
	var cu, cv, ak, cw, cx, cy, F, k, a3, cz, cA, cB, cC, cD, cE, cF int32
	var G, cG, cH, al, d, cI, a4, am, cJ, a5, cK, cL, H, cM, cN, cO int32
	var I, cP, cQ, a6, cR, an, cS, J, ao, cT, cU, cV, a7, cW, ap, aq int32
	var ar, cX, cY, cZ, c0, c1, c2, as, c3, c4, c5, a8, c6, a9, at, c7 int32
	var ba, au, c8, K, L, N, O, c9, da, db, dc, dd, de, l, df, dg int32
	var dh int32
	var bb, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy int64
	p = 0
	bc = m.G1
	if bc == 2 {
		goto k
	}
	t = l0
	g = l1
	u = l2
	P = l3
	av = p
	aw = p
	ax = p
l:
	bo = m.G1
	if bo == 2 {
		goto m
	}
	q = p
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	f = av
	v = aw
	c = ax
	aA = p
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	w = t
	e = v
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	R = w
	x = u
	S = f
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	z = R
	A = x
	W = S
v:
	bG = m.G1
	aG = 0
	if base.B2i32(bG == aG)|base.B2i32(q == aG) != 0 {
		goto w
	}
	X = W
x:
	bJ = m.G1
	if bJ == 0 {
		at = X
		goto e
	}
	aH = z
	aI = A
	n = X
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	ac = aH
	s = aI
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
	E = ac
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
	ai = n
E:
	cp = m.G1
	if cp == 0 {
		at = ai
		goto e
	}
	a0 = E
	a1 = s
	aj = ai
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(q == 3) != 0 {
		goto G
	}
	a9 = aj
H:
	at = a9
e:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	ba = e
J:
	au = ba
f:
	c8 = m.G1
	if c8 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 28
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+24))
	t = bh
	g = bi
	u = bj
	P = bk
	av = bl
	aw = bn
	ax = bm
	goto l
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = O
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = e
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 28
	m.StepsLeft = b
	return 0
m:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	q = bu
	goto n
o:
	bw = m.G0
	h = bw - 96
	m.G0 = h
	ay = 0
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bx == ay {
		goto L
	}
M:
	bb = *(*int64)(unsafe.Add(a, uint32(t)))
	if 18310926899920143615 <= uint64(bb-67908586878892801) {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[87])) = 61
	Q = 0
P:
	f = Q
	v = ay
	c = h
	aA = base.B2i32(Q == 0)
	goto p
L:
	by = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(by)
	goto M
N:
	az = 0
	m.StepsLeft = b - 1
	Fn9760(m, h+32, h+36, az, h+40)
	a = m.M
	b = m.StepsLeft
	di = int64(*(*int32)(unsafe.Add(a, uint32(h)+36)))
	m.StepsLeft = b - 1
	bz = Fn9759(m, bb+di, h)
	a = m.M
	b = m.StepsLeft
	if az <= bz {
		Q = h
		goto P
	}
	goto O
q:
	if aA != 0 {
		au = v
		goto f
	}
	dj = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = do
	m.StepsLeft = b - 1
	dp = Fn9762(m, c+48)
	a = m.M
	b = m.StepsLeft
	dq = int64(*(*int32)(unsafe.Add(a, uint32(c)+84)))
	dr = int64(*(*int32)(unsafe.Add(a, uint32(f+36))))
	ds = *(*int64)(unsafe.Add(a, uint32(t)))
	if dp+dq != dr+ds {
		au = v
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = base.B2i32(aB == 0)
	e = aB
	goto r
s:
	if w != 0 {
		a0 = w
		a1 = u
		aj = f
		goto F
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = aC
	x = base.B2i32(aC == 0)
	S = e
	goto t
u:
	if x == 0 {
		goto Q
	}
	V = S
R:
	bF = *(*int32)(unsafe.Add(a, _consts[27]))
	z = bF
	A = V - e
	W = V
	goto v
Q:
	T = R
	aD = x
	y = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = base.B2i32(base.I32_extend8_s(T) < 0)
	if base.I32_extend8_s(T) < 0 {
		aH = bE
		aI = aD
		n = y
		goto y
	}
	aE = 1
	U = y + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y+e+aE))))
	if aF != 0 {
		T = aF
		aD = U
		y = U
		goto S
	}
	V = U + e
	goto R
w:
	m.StepsLeft = b - 1
	bH = Fn7681(m, e, A, z)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		K = z
		L = A
		N = W
		O = 0
		goto a
	}
	X = bH
	goto x
z:
	i = n + e
	if i&3 == 0 {
		o = i
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bL == 0 {
		goto T
	}
	B = i + 1
	if B&3 == 0 {
		o = B
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bM == 0 {
		r = B
		goto c
	}
	C = i + 2
	if C&3 == 0 {
		o = C
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bN == 0 {
		r = C
		goto c
	}
	aJ = 3
	D = i + aJ
	if D&aJ == 0 {
		o = D
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bO == 0 {
		r = D
		goto c
	}
	Y = i + 4
	if Y&3 != 0 {
		r = Y
		goto c
	}
	o = Y
b:
	aK = o - 5
	aL = o - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	aN = aK + aM
	Z = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = Z
		goto U
	}
	aQ = aN
	aa = Z
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bP != 0 {
		aQ = aS
		aa = aa + aR
		goto V
	}
	r = aS
c:
	ab = r - i
W:
	ac = ab
	s = n + ab
	goto A
T:
	ab = 0
	goto W
B:
	ad = 0
	bR = m.G1
	if bR == 2 {
		goto X
	}
	ae = ad
	aU = ad
Y:
	bY = m.G1
	if bY != 0 {
		goto Z
	}
	af = 0
aa:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	aV = ad
ac:
	if base.B2i32(bZ == 0)|base.B2i32(aV == 0) != 0 {
		goto ad
	}
	ag = ae
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cl = m.G1
	if cl == aZ {
		K = ac
		L = s
		N = n
		O = aZ
		goto a
	}
	E = aY
	goto C
X:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aT)))
	bX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ae = bX
	aU = bW
	goto Y
ag:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = af
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ae
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	aY = 0
	goto g
Z:
	af = aU
	goto aa
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aV = b6
	goto ac
ad:
	m.StepsLeft = b - 1
	b7 = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ag
	}
	ag = b7
	goto ae
af:
	if ag < 0 {
		ah = af
		goto h
	}
	aW = ag & 16777215
	ca = *(*int32)(unsafe.Add(a, _consts[40]))
	if ca <= aW {
		ah = 0
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aW<<4)+uint32(_consts[41])))
	ah = cb
h:
	aY = ah
	goto g
D:
	m.StepsLeft = b - 1
	cn = Fn7681(m, e, s, E)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		K = E
		L = s
		N = n
		O = 2
		goto a
	}
	ai = cn
	goto E
G:
	a2 = 0
	cr = m.G1
	if cr == 2 {
		goto ah
	}
	F = 16971044
	k = 26
	a3 = a2
ai:
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	G = a2
ak:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	d = a3
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	am = F
ao:
	cJ = m.G1
	a5 = 0
	if base.B2i32(cJ == a5)|base.B2i32(G == a5) != 0 {
		goto ap
	}
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	H = am
i:
	cM = m.G1
	if cM == 0 {
		goto as
	}
	I = H
at:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(G == 1) != 0 {
		goto au
	}
	an = I
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	J = an
	ao = k
ax:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(G == 2) != 0 {
		goto ay
	}
	a7 = J
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c6 = m.G1
	if c6 == 1 {
		K = a0
		L = a1
		N = aj
		O = 3
		goto a
	}
	a9 = a8
	goto H
ah:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	F = cw
	k = cy
	a3 = cx
	goto ai
d:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ar
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = d
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	a8 = 0
	goto j
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	G = cF
	goto ak
al:
	cH = m.G0
	al = cH - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 1610612736
	d = al
	goto am
an:
	if F != 0 {
		H = F
		goto i
	}
	a4 = 17013876
	if k == 0 {
		H = a4
		goto i
	}
	am = a4
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ap = am
		aq = k
		ar = 0
		goto d
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	cN = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cN
	cO = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(cO)
	I = d + 4
	goto at
au:
	m.StepsLeft = b - 1
	cQ = Fn7529(m, I)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cR = m.G1
	if cR == a6 {
		ap = I
		aq = k
		ar = a6
		goto d
	}
	an = cQ
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	J = d + 4
	ao = d + 30
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn7513(m, 18726576, J, ao)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ap = J
		aq = ao
		ar = 2
		goto d
	}
	a7 = cU
	goto az
aA:
	m.G0 = d + 32
	a8 = a7
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	dt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = dy
	ba = g
	goto J
K:
	m.G0 = c + 96
	m.StepsLeft = b
	return au
}
func Fn8470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bu, bv, bw, bx, by, j, bz, bA, bB, bC, bD, bE, k, z, aJ int32
	var aK, aL, G, bF, bG, bH, bI, bJ, bK, bL, h, bM, bN, aM, bO, H int32
	var l, bP, aN, bQ, I, f, bR, aO, bS, aP, A, bT, bU, bV, bW, bX int32
	var n, bY, bZ, b0, b1, b2, b3, ae, J, af, aQ, aR, aS, b4, b5, b6 int32
	var b7, b8, b9, ca, aT, cb, cc, ag, cd, ce, aU, aV, K, ah, ai, aj int32
	var ak, cf, aW, aX, cg, ch, aY, ci, cj, ck, cl, cm, cn, co, o, cp int32
	var cq, cr, aZ, cs, al, ct, a0, cu, am, a1, cv, an, L, c, cw, cx int32
	var N, B, cy, ao, cz, cA, cB, cC, cD, p, cE, cF, cG, cH, cI, cJ int32
	var ap, O, P, Q, a2, a3, cK, cL, cM, cN, cO, cP, cQ, aq, cR, cS int32
	var ar, i, as, cT, a4, cU, cV, a5, cW, a6, a7, at, R, au, cX, av int32
	var cY, cZ, C, c0, a8, a9, ba, bb, c1, c2, c3, c4, c5, c6, q, c7 int32
	var c8, c9, bc, bd, da, d, db, be, dc, dd, de, df, dg, S, dh, di int32
	var dj, dk, aw, ax, T, bf, dl, dm, dn, do, dp, dq, dr, bg, ds, dt int32
	var D, ay, az, du, bh, aA, dv, dw, bi, dx, dy, dz, dA, dB, dC, dD int32
	var U, dE, dF, dG, bj, dH, V, dI, g, W, aB, X, dJ, Y, dK, dL int32
	var dM, dN, dO, r, dP, dQ, dR, dS, dT, dU, aC, Z, aD, bk, bl, bm int32
	var dV, dW, dX, dY, dZ, d0, d1, bn, d2, d3, aE, d4, d5, bo, bp, aa int32
	var aF, aG, aH, aI, d6, bq, br, d7, d8, bs, d9, ea, eb, ec, ed, ee int32
	var ef, s, eg, eh, ei, bt, ej, ab, ek, ac, el, em, en, e, E, F int32
	var eo, ep, eq, ad, er, t, u, v, w, es, et, eu, ev, ew, ex, x int32
	var ey, ez, eA int32
	var eB, eC, eD int64
	_ = em
	y = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	k = l0
	z = l1
	aJ = y
	aK = y
	aL = y
	G = y
l:
	bF = m.G1
	if bF == 2 {
		goto m
	}
	h = y
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	H = aJ
	l = aL
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	I = H
	f = aK
r:
	bR = m.G1
	if f != 0 {
		goto s
	}
	aO = 1
t:
	if aO != 0 {
		goto u
	}
	a0 = I
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	L = a0
	c = G
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	N = L
	B = f
z:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	d = N
B:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	V = B
D:
	dI = m.G1
	if dI == 0 {
		goto E
	}
	aB = d
	X = V
F:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	ab = aB
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	ac = X
J:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	e = ab
	E = ac
	F = c
b:
	eo = m.G1
	if eo == 0 {
		goto M
	}
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	ad = e
d:
	er = m.G1
	if er == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = bz
	z = bE
	aJ = bA
	aK = bB
	aL = bC
	G = bD
	goto l
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = w
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
	m.StepsLeft = b
	return 0
m:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	h = bL
	goto n
o:
	bN = m.G0
	aM = bN - 16
	m.G0 = aM
	bO = *(*int32)(unsafe.Add(a, uint32(z+12)))
	H = bO
	l = aM
	goto p
q:
	if H != 0 {
		ad = H
		goto d
	}
	aN = z + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	I = aN
	f = bQ
	goto r
s:
	aO = bR
	goto t
u:
	bS = m.G1
	aP = 0
	if base.B2i32(bS == aP)|base.B2i32(h == aP) != 0 {
		goto R
	}
	al = I
S:
	ct = m.G1
	if ct == 0 {
		e = al
		E = f
		F = G
		goto b
	}
	a0 = al
	goto v
R:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto T
	}
	ae = k
	J = A
	af = 1
	aQ = A
	aR = A
	aS = A
U:
	b4 = m.G1
	if b4 == 2 {
		goto V
	}
	aT = A
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	K = J
	ah = af
	ai = aQ
	aj = aR
	ak = aS
Y:
	cf = m.G1
	aW = 0
	if base.B2i32(cf == aW)|base.B2i32(aT == aW) != 0 {
		goto Z
	}
	aY = K
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		t = I
		u = f
		v = G
		w = 0
		goto a
	}
	al = aZ
	goto S
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 24
	bX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ae = bY
	J = bZ
	af = b0
	aQ = b3
	aR = b1
	aS = b2
	goto U
ac:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ai
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	aZ = 0
	goto f
V:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aT = ca
	goto W
X:
	cc = m.G0
	ag = cc - 16
	m.G0 = ag
	cd = *(*int32)(unsafe.Add(a, _consts[110]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+J&524287*20+17))))
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aU
	if af != 0 {
		goto ad
	}
	aV = 53274
ae:
	K = J & -1610612737
	ah = aV
	ai = aU
	aj = ag
	ak = ce<<2 + 12
	goto Y
ad:
	aV = 53530
	goto ae
Z:
	aX = 1
	m.StepsLeft = b - 1
	cg = Fn4459(m, ai, ae, ah, K, aX, ak)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aX {
		goto ac
	}
	aY = cg
	goto aa
ab:
	m.G0 = aj + 16
	aZ = aY
	goto f
w:
	if f&3 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am&31 != 26 {
		goto e
	}
	if am&127002 == 53274 {
		goto e
	}
	if am&131072 != 0 {
		goto af
	}
	a1 = 1610612736
ag:
	an = a1
ah:
	L = base.B2i32(an&67108864 == 0)
	c = an
	goto x
e:
	cv = *(*int32)(unsafe.Add(a, uint32(f+8)))
	an = cv
	goto ah
af:
	a1 = 1879048193
	goto ag
y:
	if L != 0 {
		aB = L
		X = f
		goto F
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f+24)))
	N = cx
	B = f + 12
	goto z
A:
	ao = 0
	cz = m.G1
	if cz == 2 {
		goto ai
	}
	ap = k
	O = 67108864
	P = N
	Q = 1
	a2 = ao
	a3 = ao
aj:
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	aq = ao
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	i = a2
	as = a3
an:
	cT = m.G1
	a4 = 0
	if base.B2i32(cT == a4)|base.B2i32(aq == a4) != 0 {
		goto ao
	}
	a5 = P
ap:
	cW = m.G1
	if cW == 0 {
		goto aq
	}
	at = O
	R = a5
	au = Q
ar:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(aq == 1) != 0 {
		goto as
	}
	C = R
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = 1
	da = m.G1
	if da == bd {
		t = N
		u = B
		v = c
		w = bd
		goto a
	}
	d = bc
	goto B
ai:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = cE
	O = cJ
	P = cF
	Q = cG
	a2 = cH
	a3 = cI
	goto aj
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bb
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = as
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	bc = 0
	goto g
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aq = cQ
	goto al
am:
	cS = m.G0
	ar = cS - 32
	m.G0 = ar
	i = ar
	as = ar + 4
	goto an
ao:
	m.StepsLeft = b - 1
	cU = Fn7451(m, as, P)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		a8 = O
		a9 = P
		ba = Q
		bb = 0
		goto h
	}
	a5 = cU
	goto ap
aq:
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a6
	if Q != 0 {
		goto av
	}
	a7 = 53274
aw:
	at = O & -1610612737
	R = a6
	au = a7
	goto ar
av:
	a7 = 53530
	goto aw
as:
	av = 1
	m.StepsLeft = b - 1
	cY = Fn4459(m, R, ap, au, at, av, 36)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == av {
		a8 = at
		a9 = R
		ba = au
		bb = av
		goto h
	}
	C = cY
	goto at
au:
	eB = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(C+28))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(C+20))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(C+12))) = eD
	m.G0 = i + 32
	bc = C
	goto g
C:
	be = 0
	dc = m.G1
	if dc == 2 {
		goto ax
	}
	aw = B
	ax = 4664
	T = d
	bf = be
ay:
	dl = m.G1
	if dl == 2 {
		goto az
	}
	bg = be
aA:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	ay = ax
	az = bf
aC:
	du = m.G1
	bh = 0
	if base.B2i32(du == bh)|base.B2i32(bg == bh) != 0 {
		goto aD
	}
	bi = T
aE:
	dx = m.G1
	if dx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		t = d
		u = B
		v = c
		w = 2
		goto a
	}
	V = bj
	goto D
ax:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(S)))
	di = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aw = dh
	ax = di
	T = dj
	bf = dk
	goto ay
aG:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aA
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	bj = 0
	goto i
az:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bg = dr
	goto aA
aB:
	dt = m.G0
	D = dt - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ax
	ay = D + 8
	az = D
	goto aC
aD:
	aA = 0
	m.StepsLeft = b - 1
	dv = Fn7479(m, aw, 4158, aA, ay, aA)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aG
	}
	bi = dv
	goto aE
aF:
	m.G0 = az + 16
	bj = bi
	goto i
E:
	if d == 0 {
		W = V
		goto c
	}
	if d&3 != 0 {
		W = V
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g&31 != 26 {
		W = g
		goto c
	}
	if g&127002 == 53274 {
		W = g
		goto c
	}
	if c&268435456 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -131078
	e = d
	E = g
	F = c
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	e = d
	E = W
	F = c
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(d))) = g | 131072
	e = d
	E = g
	F = c
	goto b
G:
	Y = 0
	dK = m.G1
	if dK == 2 {
		goto aI
	}
	aC = k
	Z = c
	aD = 1
	bk = Y
	bl = Y
	bm = Y
aJ:
	dV = m.G1
	if dV == 2 {
		goto aK
	}
	bn = Y
aL:
	d2 = m.G1
	if d2 == 0 {
		goto aM
	}
	aa = Z
	aF = aD
	aG = bk
	aH = bl
	aI = bm
aN:
	d6 = m.G1
	bq = 0
	if base.B2i32(d6 == bq)|base.B2i32(bn == bq) != 0 {
		goto aO
	}
	bs = aa
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ej = m.G1
	if ej == 1 {
		t = aB
		u = X
		v = c
		w = 3
		goto a
	}
	ab = bt
	goto H
aI:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aC = dP
	Z = dQ
	aD = dR
	bk = dU
	bl = dS
	bm = dT
	goto aJ
aR:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aG
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	bt = 0
	goto j
aK:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bn = d1
	goto aL
aM:
	d3 = m.G0
	aE = d3 - 16
	m.G0 = aE
	d4 = *(*int32)(unsafe.Add(a, _consts[110]))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+Z&524287*20+17))))
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bo
	if aD != 0 {
		goto aS
	}
	bp = 53274
aT:
	aa = Z & -1610612737
	aF = bp
	aG = bo
	aH = aE
	aI = d5<<2 + 12
	goto aN
aS:
	bp = 53530
	goto aT
aO:
	br = 1
	m.StepsLeft = b - 1
	d7 = Fn4459(m, aG, aC, aF, aa, br, aI)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == br {
		goto aR
	}
	bs = d7
	goto aP
aQ:
	m.G0 = aH + 16
	bt = bs
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X + 12
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	ac = l + 8
	goto J
K:
	m.StepsLeft = b - 1
	em = Fn7412(m, c, 4665, ac)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		t = ab
		u = ac
		v = c
		w = 4
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = e
	if e == 0 {
		ad = e
		goto d
	}
	if e&3 != 0 {
		ad = e
		goto d
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4467(m, k, e)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		t = e
		u = E
		v = F
		w = 5
		goto a
	}
	goto P
Q:
	m.G0 = l + 16
	m.StepsLeft = b
	return ad
}
func Fn8679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, b, ao, ap, n, aF, aq, aG, o, g, ar, d, bH, bI, bJ int32
	var bK, bL, bM, bN, p, bO, bP, aH, bQ, S, k, bR, T, bS, aI, z int32
	var bT, bU, bV, bW, bX, U, bY, bZ, b0, b1, V, aJ, aK, aL, b2, b3 int32
	var b4, b5, b6, b7, b8, aM, b9, ca, as, aN, aO, aP, aQ, aR, cb, W int32
	var cc, aS, X, aT, Y, cd, aU, ce, aV, aW, aX, aY, aZ, cf, at, au int32
	var cg, a0, ch, ci, cj, ck, cl, cm, cn, co, Z, cp, cq, cr, cs, a1 int32
	var ct, av, a2, A, aa, q, cu, ab, a3, ac, B, j, cv, a4, a5, ad int32
	var cw, aw, cx, cy, cz, cA, cB, a6, cC, cD, a7, a8, cE, cF, cG, cH int32
	var cI, cJ, cK, a9, cL, cM, ba, cN, ae, af, cO, cP, bb, ag, cQ, bc int32
	var cR, cS, bd, ax, cT, cU, cV, cW, cX, cY, cZ, be, c0, c1, c2, bf int32
	var bg, c3, h, c4, c5, c6, bh, c7, r, ah, c8, ay, c9, ai, C, D int32
	var da, db, dc, aj, dd, de, bi, s, ak, al, am, bj, df, bk, E, F int32
	var t, G, H, dg, dh, di, bl, l, u, v, w, x, y, dj, dk, dl int32
	var dm, dn, do, az, dp, dq, dr, aA, I, aB, ds, dt, du, dv, dw, dx int32
	var dy, bm, dz, bn, aC, dA, bo, dB, dC, dD, dE, dF, dG, dH, dI, aD int32
	var dJ, dK, dL, dM, dN, bp, dO, dP, dQ, dR, an, dS, dT, aE, dU, bq int32
	var dV, J, K, L, N, O, P, Q, R, dW, dX, dY, dZ, d0, d1, f int32
	var d2, d3, d4 int32
	i = 0
	br = m.G1
	if br == 2 {
		goto m
	}
	b = l0
	ao = l1
	ap = l2
	n = l3
	aF = i
	aq = i
	aG = i
	o = i
	g = i
	ar = i
	d = i
n:
	bH = m.G1
	if bH == 2 {
		goto o
	}
	p = i
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	S = aF
	k = aG
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	T = S
t:
	bS = m.G1
	aI = 0
	if base.B2i32(bS == aI)|base.B2i32(p == aI) != 0 {
		goto u
	}
v:
	a1 = T
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	A = a1
	aa = aq
	q = ar
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	ac = A
	B = aa
	j = o
A:
	cv = m.G1
	if cv == 0 {
		goto B
	}
	ad = ac
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
	h = B
E:
	c4 = m.G1
	if c4 == 0 {
		goto F
	}
	r = ad
	ah = g
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	ai = h
	C = ah
	D = d
I:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(p == 2) != 0 {
		goto J
	}
	aj = ai
K:
	dd = m.G1
	if dd == 0 {
		goto L
	}
	bi = r
M:
	s = bi
	ak = aj
	al = C
	am = D
c:
	if s != 0 {
		goto N
	}
	bj = j
O:
	df = m.G1
	if df != 0 {
		goto P
	}
	bk = bj
Q:
	E = s
	F = ak
	t = bk
	G = al
	H = am
d:
	dg = m.G1
	if dg == 0 {
		goto R
	}
	bl = b
S:
	l = bl
	u = E
	v = F
	w = t
	x = G
	y = H
b:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
U:
	dN = m.G1
	bp = 0
	if q&base.B2i32(dN == bp) == bp {
		goto V
	}
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
Y:
	m.StepsLeft = c
	return
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 44
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bw
	ao = bG
	ap = bx
	n = by
	aF = bz
	aq = bA
	aG = bB
	o = bC
	g = bD
	ar = bE
	d = bF
	goto n
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = R
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Q
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 44
	m.StepsLeft = c
	return
o:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	p = bN
	goto p
q:
	bP = m.G0
	aH = bP - 16
	m.G0 = aH
	bQ = *(*int32)(unsafe.Add(a, _consts[33]))
	S = bQ
	k = aH
	goto r
s:
	if S != 0 {
		a1 = S
		goto w
	}
	T = k + 8
	goto t
u:
	z = 0
	bT = m.G1
	if bT == 2 {
		goto Z
	}
	V = T
	aJ = z
	aK = z
	aL = z
aa:
	b2 = m.G1
	if b2 == 2 {
		goto ab
	}
	aM = z
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	aS = z
	X = aJ
	aT = aK
	Y = aL
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	au = aT
ag:
	cg = m.G1
	a0 = 0
	if base.B2i32(cg == a0)|base.B2i32(aM == a0) != 0 {
		goto ah
	}
e:
	ci = m.G1
	if ci == 0 {
		goto ai
	}
f:
	cs = m.G1
	if cs == 1 {
		J = b
		K = T
		L = aq
		N = o
		O = g
		P = ar
		Q = d
		R = 0
		goto a
	}
	goto v
Z:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = bY
	aJ = b1
	aK = bZ
	aL = b0
	goto aa
aj:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	goto f
ab:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aM = b8
	goto ac
ad:
	ca = m.G0
	as = ca - 16
	m.G0 = as
	aN = *(*int32)(unsafe.Add(a, _consts[32]))
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	if aO != 0 {
		W = aO
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if aR == aQ {
		W = aQ
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	W = cb
g:
	cc = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	aS = base.B2i32(W != cc)
	X = as
	aT = W
	Y = aN
	goto ae
af:
	if aS == 0 {
		goto ak
	}
	aW = *(*int32)(unsafe.Add(a, _consts[33]))
	if aW != 0 {
		at = aW
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		at = aY
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	at = cf
h:
	au = at
	goto ag
ak:
	aU = Y + 48
	ce = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = ce + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	goto e
ah:
	m.StepsLeft = c - 1
	Fn9086(m, au, Y, V)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aj
	}
	goto e
ai:
	m.G0 = X + 16
	goto f
x:
	av = 0
	a2 = base.B2i32(n&3 != av)
	A = base.B2i32(b == av)
	aa = a2
	q = a2 | base.B2i32(n == av)
	goto y
z:
	if A != 0 {
		l = b
		u = A
		v = aa
		w = o
		x = g
		y = d
		goto b
	}
	if b&3 != 0 {
		l = b
		u = A
		v = aa
		w = o
		x = g
		y = d
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = base.B2i32(ab&31 != 28)
	if ab&31 != 28 {
		l = b
		u = ab
		v = a3
		w = o
		x = g
		y = d
		goto b
	}
	ac = base.B2i32(ab&65536 == 0)
	B = a3
	j = b + 16
	goto A
B:
	if ac != 0 {
		E = ac
		F = B
		t = j
		G = g
		H = d
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	a5 = base.B2i32(a4 == 0)
	if a4 == 0 {
		E = a5
		F = B
		t = j
		G = g
		H = d
		goto d
	}
	ad = a5
	goto C
D:
	aw = 0
	cx = m.G1
	if cx == 2 {
		goto al
	}
	a7 = aw
	a8 = aw
am:
	cE = m.G1
	if cE == 2 {
		goto an
	}
	a9 = aw
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	ae = a7
	af = a8
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	ag = ae
as:
	cQ = m.G1
	bc = 0
	if base.B2i32(cQ == bc)|base.B2i32(a9 == bc) != 0 {
		goto at
	}
	bd = ag
au:
	ax = bd
i:
	cT = m.G1
	if cT == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bg = 1
	c3 = m.G1
	if c3 == bg {
		J = b
		K = ad
		L = B
		N = j
		O = g
		P = q
		Q = d
		R = bg
		goto a
	}
	h = bf
	goto E
al:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = cC
	a8 = cD
	goto am
aw:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ag
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = af
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	bf = 0
	goto j
an:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a9 = cK
	goto ao
ap:
	cM = m.G0
	ba = cM - 16
	m.G0 = ba
	cN = *(*int32)(unsafe.Add(a, _consts[111]))
	ae = cN
	af = ba
	goto aq
ar:
	if ae == 0 {
		goto ax
	}
	cP = *(*int32)(unsafe.Add(a, _consts[112]))
	if cP == 0 {
		ax = ae
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bb
	ag = bb
	goto as
ax:
	ax = 18709248
	goto i
at:
	m.StepsLeft = c - 1
	cR = Fn8865(m, ag)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aw
	}
	bd = cR
	goto au
av:
	m.G0 = af + 16
	bf = ax
	goto j
F:
	if h == 0 {
		goto k
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if c5 != 0 {
		goto k
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if c6 != 1 {
		E = ad
		F = h
		t = j
		G = g
		H = d
		goto d
	}
k:
	bh = 0
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = bh
	ah = base.B2i32(c7&1 == bh)
	goto G
H:
	if ah != 0 {
		s = r
		ak = h
		al = ah
		am = d
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if ay == 0 {
		s = r
		ak = h
		al = ay
		am = d
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = c9
	C = ay
	D = k + 12
	goto I
J:
	m.StepsLeft = c - 1
	db = Fn7464(m, C, ai, D)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		J = b
		K = r
		L = ai
		N = j
		O = C
		P = q
		Q = D
		R = 2
		goto a
	}
	aj = db
	goto K
L:
	if aj == 0 {
		s = r
		ak = aj
		al = C
		am = D
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = de
	goto M
N:
	bj = s
	goto O
P:
	bk = j
	goto Q
R:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(t+78))))
	if dh&12 == 4 {
		l = b
		u = E
		v = F
		w = t
		x = G
		y = H
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bl = di
	goto S
T:
	dk = m.G1
	if dk == 2 {
		goto ay
	}
	aA = ao
	I = ap
	aB = n
az:
	ds = m.G1
	if ds == 2 {
		goto aA
	}
	bm = 0
aB:
	dz = m.G1
	if dz == 0 {
		goto aC
	}
	aC = I
aD:
	dA = m.G1
	bo = 0
	if base.B2i32(dA == bo)|base.B2i32(bm == bo) != 0 {
		goto aE
	}
aF:
	dC = m.G1
	if dC == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dM = m.G1
	if dM == 1 {
		J = l
		K = u
		L = v
		N = w
		O = x
		P = q
		Q = y
		R = 3
		goto a
	}
	goto U
ay:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(az)))
	dq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = dp
	I = dq
	aB = dr
	goto az
aG:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	goto l
aA:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bm = dy
	goto aB
aC:
	if 174 < uint32(I) {
		goto aH
	}
	bn = I
aI:
	aC = bn
	goto aD
aH:
	bn = int32(uint32(I) >> 4)
	goto aI
aE:
	m.StepsLeft = c - 1
	Fn7976(m, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aG
	}
	goto aF
V:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(p == 4) != 0 {
		goto aJ
	}
aK:
	goto W
aJ:
	m.StepsLeft = c - 1
	Fn4467(m, l, n)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		J = l
		K = u
		L = v
		N = w
		O = x
		P = q
		Q = y
		R = 4
		goto a
	}
	goto aK
X:
	dR = *(*int32)(unsafe.Add(a, _consts[33]))
	if dR == 0 {
		goto aL
	}
aM:
	m.G0 = k + 16
	goto Y
aL:
	an = *(*int32)(unsafe.Add(a, _consts[32]))
	dS = *(*int32)(unsafe.Add(a, uint32(an+184)))
	dT = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if dS == dT {
	}
	aE = an + 48
	dU = *(*int32)(unsafe.Add(a, uint32(aE)))
	bq = dU - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bq
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dV == 0 {
		goto aN
	}
aO:
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(an+44))) = 0
	goto aO
}
func Fn9415(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aM, aN, aO, aP, aQ, k, aR, aS, aT, aU, aV, aW, b, ag, ah int32
	var ai, X, h, aX, aY, aZ, a0, a1, a2, a3, r, a4, aj, ak, d, A int32
	var f, a5, a6, B, l, a7, Y, al, a8, am, a9, e, C, ba, bb, s int32
	var D, g, bc, bd, be, bf, E, F, t, u, bg, an, bh, bi, bj, G int32
	var v, n, H, bk, i, I, w, x, y, bl, bm, J, K, bn, bo, ao int32
	var bp, L, bq, br, ap, aq, ar, N, O, P, Q, z, bs, as, at, au int32
	var av, aw, bt, Z, aa, ab, ac, ad, bu, ax, bv, bw, bx, by, bz, bA int32
	var bB, ay, bC, bD, bE, bF, bG, bH, bI, az, bJ, bK, o, ae, bL, aA int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, aB, bU, bV, bW, bX, bY, bZ, b0 int32
	var aC, aD, aE, aF, aG, b1, aH, b2, b3, b4, b5, b6, b7, b8, aI, b9 int32
	var ca, cb, cc, cd, ce, cf, aJ, cg, ch, p, af, ci, aK, cj, ck, cl int32
	var cm, cn, co, cp, cq, aL, cr, cs, ct, cu, cv, cw, cx, R, S, T int32
	var U, V, W, cy, cz, cA, cB, cC, cD, q, cE, cF, cG int32
	_, _ = bM, cj
	j = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	b = l0
	ag = j
	ah = j
	ai = j
	X = j
	h = j
e:
	aX = m.G1
	if aX == 2 {
		goto f
	}
	r = j
g:
	a4 = m.G1
	if a4 == 0 {
		goto h
	}
	d = ag
	A = ah
	f = ai
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	B = A
	l = X
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	e = B
	C = l
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	E = d
	F = f
	t = C
	u = h
o:
	bg = m.G1
	an = 0
	if base.B2i32(bg == an)|base.B2i32(r == an) != 0 {
		goto p
	}
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	G = E
	v = F
	n = t
	H = u
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	i = G
	I = e
	w = v
	x = n
	y = H
b:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	J = I
	K = w
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	L = i
x:
	bq = m.G1
	if bq != 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+204)))
	ap = 1
	if uint32(L) <= uint32(ap) {
		goto z
	}
	aq = L
A:
	ar = br + aq
B:
	N = J
	O = K
	P = x
	Q = y
	z = ar
c:
	bs = m.G1
	if bs == 0 {
		goto C
	}
D:
	as = z
	at = N
	au = O
	av = P
	aw = Q
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	Z = as
	aa = at
	ab = au
	ac = av
	ad = aw
G:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	aC = Z
	aD = aa
	aE = ab
	aF = ac
	aG = ad
K:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(r == 3) != 0 {
		goto L
	}
M:
	cx = m.G1
	if cx == 0 {
		goto N
	}
	m.StepsLeft = c
	return
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = aR
	ag = aW
	ah = aS
	ai = aT
	X = aU
	h = aV
	goto e
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = W
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = V
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = c
	return
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	r = a3
	goto g
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b+176)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+204)))
	d = ak
	A = base.B2i32(uint32(aj) <= uint32(ak))
	f = aj
	goto i
j:
	if A != 0 {
		as = d
		at = A
		au = f
		av = X
		aw = h
		goto E
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = 1
	l = a6 - 10
	goto k
l:
	switch l {
	case 0:
		am = B
	default:
		i = d
		I = B
		w = f
		x = l
		y = h
		goto b
	case 3:
		goto O
	}
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+212)))
	e = am
	C = a9
	goto m
O:
	Y = d + 1
	if uint32(f) <= uint32(Y) {
		i = d
		I = Y
		w = f
		x = l
		y = h
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	a8 = base.B2i32(al != 10)
	if al != 10 {
		i = d
		I = a8
		w = f
		x = l
		y = h
		goto b
	}
	am = 2
	goto P
n:
	if C != 0 {
		G = d
		v = f
		n = C
		H = h
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+172)))
	s = e + (d - bb)
	D = b + 380
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if g != 0 {
		goto Q
	}
R:
	be = *(*int32)(unsafe.Add(a, uint32(b+384)))
	if uint32(g) < uint32(be) {
		goto S
	}
	E = b + 4
	F = g
	t = s
	u = D
	goto o
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(b+388)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+g<<2-4)))
	if uint32(s) <= uint32(bd) {
		Z = d
		aa = e
		ab = g
		ac = s
		ad = D
		goto G
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b+380))) = g + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b+388)))
	*(*int32)(unsafe.Add(a, uint32(bf+g<<2))) = s
	N = e
	O = g
	P = s
	Q = D
	z = d + e
	goto c
p:
	m.StepsLeft = c - 1
	Fn9246(m, E, u, t)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		R = E
		S = e
		T = F
		U = t
		V = u
		W = 0
		goto a
	}
	goto q
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b+204)))
	N = e
	O = F
	P = t
	Q = u
	z = e + bj
	goto c
t:
	if uint32(v) < uint32(n) {
		aC = G
		aD = e
		aE = v
		aF = n
		aG = H
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b+212))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+208))) = n
	N = e
	O = v
	P = n
	Q = H
	z = G + e
	goto c
u:
	bm = *(*int32)(unsafe.Add(a, uint32(b+336)))
	J = bm
	K = w - i
	goto v
w:
	m.StepsLeft = c - 1
	bo = Fn9237(m, J, i, K)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bp = m.G1
	if bp == ao {
		R = i
		S = J
		T = K
		U = x
		V = y
		W = ao
		goto a
	}
	L = bo
	goto x
y:
	ar = L
	goto B
z:
	aq = ap
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = z
	goto D
F:
	m.StepsLeft = c
	return
H:
	ax = 0
	bv = m.G1
	if bv == 2 {
		goto T
	}
	ay = ax
U:
	bC = m.G1
	if bC == 2 {
		goto V
	}
	az = ax
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
	ae = ay
Y:
	bL = m.G1
	aA = 0
	if base.B2i32(bL == aA)|base.B2i32(az == aA) != 0 {
		goto Z
	}
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 1 {
		R = Z
		S = aa
		T = ab
		U = ac
		V = ad
		W = 2
		goto a
	}
	goto I
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ay = bB
	goto U
ad:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aB
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ae
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aB
	goto ac
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	az = bI
	goto W
X:
	bK = m.G0
	o = bK - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16892795
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16858225
	*(*int32)(unsafe.Add(a, uint32(o))) = 16913249
	ae = o
	goto Y
Z:
	m.StepsLeft = c - 1
	bM = Fn9809(m, 18694048, 17011899, ae)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aH = 0
	b2 = m.G1
	if b2 == 2 {
		goto ae
	}
	aI = aH
af:
	b9 = m.G1
	if b9 == 2 {
		goto ag
	}
	aJ = aH
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	af = aI
aj:
	ci = m.G1
	aK = 0
	if base.B2i32(ci == aK)|base.B2i32(aJ == aK) != 0 {
		goto ak
	}
al:
	cl = m.G1
	if cl == 0 {
		goto am
	}
an:
	cw = m.G1
	if cw == 1 {
		R = aC
		S = aD
		T = aE
		U = aF
		V = aG
		W = 3
		goto a
	}
	goto M
ae:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aI = b8
	goto af
ao:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aL
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = af
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aL
	goto an
ag:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aJ = cf
	goto ah
ai:
	ch = m.G0
	p = ch - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 9156
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16893091
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(p))) = 16893130
	af = p
	goto aj
ak:
	m.StepsLeft = c - 1
	cj = Fn9809(m, 18694048, 17011899, af)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9423(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var g, ay, az, aA, aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, c, j, L, N, O, P, Q, R, S, T, aN, aO, aP, aQ, aR int32
	var aS, aT, z, aU, aV, b, U, aW, V, aX, n, o, p, q, r, s int32
	var t, u, aY, W, aZ, a0, i, a1, X, A, a2, B, Y, Z, a3, aa int32
	var ab, a4, ac, ad, a5, a6, ae, af, a7, k, C, l, D, ag, ah, a8 int32
	var a9, ba, v, E, F, G, bb, bc, bd, be, bf, bg, w, bh, bi, bj int32
	var bk, x, H, I, J, bl, bm, bn, bo, bp, bq, br, bs, ai, aj, bt int32
	var bu, ak, bv, bw, bx, by, bz, bA, bB, y, bC, bD, bE, al, am, bF int32
	var K, bG, an, bH, ao, ap, aq, ar, as, at, au, av, aw, bI, bJ, bK int32
	var bL, bM, bN, f, bO, bP, bQ int32
	var d, ax int64
	g = 0
	ay = m.G1
	if ay == 2 {
		goto c
	}
	c = l0
	j = l1
	L = g
	N = g
	O = g
	P = g
	Q = g
	R = g
	S = g
	T = g
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	z = g
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	n = L
	o = N
	p = O
	q = P
	r = Q
	s = R
	t = S
	u = T
h:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(z == W) != 0 {
		goto i
	}
	i = p
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	k = j
	C = o
	l = q
	D = r
	ag = s
	ah = t
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	v = C
	E = ag
	F = ah
	G = u
n:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(z == 1) != 0 {
		goto o
	}
	K = v
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
r:
	an = K
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 40
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aD
	j = aM
	L = aE
	N = aF
	O = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
	T = aL
	goto d
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = av
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 40
	m.StepsLeft = h
	return 0
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	z = aT
	goto f
g:
	aV = m.G0
	b = aV - 96
	m.G0 = b
	U = c + 28
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aW + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	n = b
	o = b + 40
	p = V
	q = aX
	r = b + 32
	s = b + 24
	t = b + 16
	u = b + 8
	goto h
i:
	m.StepsLeft = h - 1
	aZ = Fn9267(m, q, p, 32, o, r, s, t, u, n)
	a = m.M
	h = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		ao = j
		ap = o
		aq = p
		ar = q
		as = r
		at = s
		au = t
		av = u
		aw = 0
		goto a
	}
	i = aZ
	goto j
k:
	X = 8
	A = j + X
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = j + 4
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = 32
	Z = c + 172
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i+X))) = base.I64_extend_i32_u(a2-Y)<<(uint(ax)%64) | base.I64_extend_i32_u(Y-a3)
	aa = 32
	ab = i + aa
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = a4 - ac
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = base.I64_extend_i32_u(ad)<<(uint(ax)%64) | base.I64_extend_i32_u(ac-a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	af = c + aa
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	k = ae
	C = base.B2i32(ae != a7)
	l = a6
	D = af
	ag = ab
	ah = ad
	goto l
m:
	if C != 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if l == a9 {
		ba = *(*int32)(unsafe.Add(a, uint32(c+40)))
		an = ba
		goto s
	}
u:
	v = c + 4
	E = c + 40
	F = c + 364
	G = l - k
	goto n
o:
	bc = m.G1
	if bc == 2 {
		goto v
	}
	x = v
	H = F
	I = k
	J = G
w:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto x
	}
	ai = 0
y:
	if base.B2i32(bl == 0)|base.B2i32(ai == 0) != 0 {
		goto z
	}
	ak = x
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = 1
	bF = m.G1
	if bF == am {
		ao = k
		ap = v
		aq = i
		ar = l
		as = D
		at = E
		au = F
		av = G
		aw = am
		goto a
	}
	K = al
	goto p
v:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bh
	H = bi
	I = bj
	J = bk
	goto w
C:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aj
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = J
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	al = 0
	goto b
x:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ai = bs
	goto y
z:
	aj = 0
	m.StepsLeft = h - 1
	bt = Fn9221(m, x, H, I, J, aj)
	a = m.M
	h = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto C
	}
	ak = bt
	goto A
B:
	al = ak
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(E))) = K
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = an
	m.G0 = n + 96
	m.StepsLeft = h
	return i
}
func Fn9434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, ad, ae, af, ag, l, ah, ai, aj, ak, i, f, z, A, al int32
	var am, an, ao, ap, aq, ar, s, as, at, B, au, n, c, av, C, aw int32
	var D, E, ax, ay, az, aA, aB, aC, aD, F, aE, aF, aG, aH, aI, aJ int32
	var aK, G, aL, aM, g, t, aN, H, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var I, aW, aX, aY, aZ, a0, a1, a2, a3, J, a4, K, a5, L, a6, a7 int32
	var o, u, a8, N, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, p int32
	var O, v, w, x, bj, bk, bl, bm, bn, bo, bp, P, bq, Q, d, R int32
	var br, bs, y, S, T, q, bt, U, bu, bv, V, h, bw, bx, by, bz int32
	var bA, bB, bC, bD, k, bE, bF, bG, W, X, bH, Y, bI, Z, aa, ab int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	var bS, bT int64
	_ = aO
	e = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	i = l0
	f = l1
	z = e
	A = e
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	s = e
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	n = z
	c = A
i:
	av = m.G1
	if n != 0 {
		goto j
	}
	C = 1
k:
	if C != 0 {
		goto l
	}
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	o = f
	u = n
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Y = o
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = ah
	f = ai
	z = ak
	A = aj
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto g
h:
	at = m.G0
	B = at - 16
	m.G0 = B
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	n = base.B2i32(au == 113)
	c = B
	goto i
j:
	C = av
	goto k
l:
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(s == D) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	goto m
s:
	E = 0
	ax = m.G1
	if ax == 2 {
		goto v
	}
	F = E
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	G = E
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	t = F
A:
	aN = m.G1
	H = 0
	if base.B2i32(aN == H)|base.B2i32(G == H) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	a1 = m.G1
	if a1 == 1 {
		Z = f
		aa = n
		ab = 0
		goto a
	}
	goto t
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = aD
	goto w
F:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + I
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + I
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = aK
	goto y
z:
	aM = m.G0
	g = aM - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 6412
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16869923
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(g))) = 16912725
	t = g
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn9809(m, 18694048, 17011899, t)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = i + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	L = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5 - L
	a6 = *(*int32)(unsafe.Add(a, uint32(i+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L - a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	o = a7
	u = K
	goto o
p:
	N = 2
	a9 = m.G1
	if a9 == N {
		goto G
	}
	p = o
	O = e
	v = u
	w = c
	x = N
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	P = e
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	d = O
	R = e
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	bt = m.G1
	U = 0
	if base.B2i32(bt == U)|base.B2i32(P == U) != 0 {
		goto O
	}
	V = d
P:
	h = V
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bH = m.G1
	if bH == X {
		Z = o
		aa = u
		ab = X
		goto a
	}
	Y = W
	goto q
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = be
	O = bh
	v = bi
	w = bg
	x = bf
	goto H
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	W = 0
	goto b
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	P = bp
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Q
	R = base.B2i32(Q == 0)
	goto L
M:
	if R != 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = bs - y
	T = d + y
	q = (-12 - T) & 3
	if uint32(S) < uint32(q) {
		goto c
	}
	if !(uint32(S-q) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = q + y + 16
		h = q + (T + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bu = Fn9182(m, p, 16, 4)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto S
	}
	V = bu
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(x)
	bx = 137
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bx)
	bT = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bT
	W = h
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
}
func Fn9436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, ad, ae, af, ag, l, ah, ai, aj, ak, i, f, z, A, al int32
	var am, an, ao, ap, aq, ar, s, as, at, B, au, n, c, av, C, aw int32
	var D, E, ax, ay, az, aA, aB, aC, aD, F, aE, aF, aG, aH, aI, aJ int32
	var aK, G, aL, aM, g, t, aN, H, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var I, aW, aX, aY, aZ, a0, a1, a2, a3, J, a4, K, a5, L, a6, a7 int32
	var o, u, a8, N, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, p int32
	var O, v, w, x, bj, bk, bl, bm, bn, bo, bp, P, bq, Q, d, R int32
	var br, bs, y, S, T, q, bt, U, bu, bv, V, h, bw, bx, by, bz int32
	var bA, bB, bC, bD, k, bE, bF, bG, W, X, bH, Y, bI, Z, aa, ab int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	var bS, bT int64
	_ = aO
	e = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	i = l0
	f = l1
	z = e
	A = e
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	s = e
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	n = z
	c = A
i:
	av = m.G1
	if n != 0 {
		goto j
	}
	C = 1
k:
	if C != 0 {
		goto l
	}
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	o = f
	u = n
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Y = o
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = ah
	f = ai
	z = ak
	A = aj
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto g
h:
	at = m.G0
	B = at - 16
	m.G0 = B
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	n = base.B2i32(au == 115)
	c = B
	goto i
j:
	C = av
	goto k
l:
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(s == D) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	goto m
s:
	E = 0
	ax = m.G1
	if ax == 2 {
		goto v
	}
	F = E
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	G = E
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	t = F
A:
	aN = m.G1
	H = 0
	if base.B2i32(aN == H)|base.B2i32(G == H) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	a1 = m.G1
	if a1 == 1 {
		Z = f
		aa = n
		ab = 0
		goto a
	}
	goto t
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = aD
	goto w
F:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + I
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + I
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = aK
	goto y
z:
	aM = m.G0
	g = aM - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 6457
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16870695
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(g))) = 16912815
	t = g
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn9809(m, 18694048, 17011899, t)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = i + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	L = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5 - L
	a6 = *(*int32)(unsafe.Add(a, uint32(i+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L - a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	o = a7
	u = K
	goto o
p:
	N = 2
	a9 = m.G1
	if a9 == N {
		goto G
	}
	p = o
	O = e
	v = u
	w = c
	x = N
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	P = e
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	d = O
	R = e
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	bt = m.G1
	U = 0
	if base.B2i32(bt == U)|base.B2i32(P == U) != 0 {
		goto O
	}
	V = d
P:
	h = V
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bH = m.G1
	if bH == X {
		Z = o
		aa = u
		ab = X
		goto a
	}
	Y = W
	goto q
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = be
	O = bh
	v = bi
	w = bg
	x = bf
	goto H
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	W = 0
	goto b
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	P = bp
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Q
	R = base.B2i32(Q == 0)
	goto L
M:
	if R != 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = bs - y
	T = d + y
	q = (-12 - T) & 3
	if uint32(S) < uint32(q) {
		goto c
	}
	if !(uint32(S-q) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = q + y + 16
		h = q + (T + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bu = Fn9182(m, p, 16, 4)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto S
	}
	V = bu
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(x)
	bx = 139
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bx)
	bT = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bT
	W = h
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
}
func Fn9440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, ad, ae, af, ag, l, ah, ai, aj, ak, i, f, z, A, al int32
	var am, an, ao, ap, aq, ar, s, as, at, B, au, n, c, av, C, aw int32
	var D, E, ax, ay, az, aA, aB, aC, aD, F, aE, aF, aG, aH, aI, aJ int32
	var aK, G, aL, aM, g, t, aN, H, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var I, aW, aX, aY, aZ, a0, a1, a2, a3, J, a4, K, a5, L, a6, a7 int32
	var o, u, a8, N, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, p int32
	var O, v, w, x, bj, bk, bl, bm, bn, bo, bp, P, bq, Q, d, R int32
	var br, bs, y, S, T, q, bt, U, bu, bv, V, h, bw, bx, by, bz int32
	var bA, bB, bC, bD, k, bE, bF, bG, W, X, bH, Y, bI, Z, aa, ab int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	var bS, bT int64
	_ = aO
	e = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	i = l0
	f = l1
	z = e
	A = e
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	s = e
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	n = z
	c = A
i:
	av = m.G1
	if n != 0 {
		goto j
	}
	C = 1
k:
	if C != 0 {
		goto l
	}
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	o = f
	u = n
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Y = o
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = ah
	f = ai
	z = ak
	A = aj
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto g
h:
	at = m.G0
	B = at - 16
	m.G0 = B
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	n = base.B2i32(au == 89)
	c = B
	goto i
j:
	C = av
	goto k
l:
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(s == D) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	goto m
s:
	E = 0
	ax = m.G1
	if ax == 2 {
		goto v
	}
	F = E
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	G = E
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	t = F
A:
	aN = m.G1
	H = 0
	if base.B2i32(aN == H)|base.B2i32(G == H) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	a1 = m.G1
	if a1 == 1 {
		Z = f
		aa = n
		ab = 0
		goto a
	}
	goto t
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = aD
	goto w
F:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + I
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + I
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = aK
	goto y
z:
	aM = m.G0
	g = aM - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4144
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16870674
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(g))) = 16929672
	t = g
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn9809(m, 18694048, 17011899, t)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = i + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	L = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5 - L
	a6 = *(*int32)(unsafe.Add(a, uint32(i+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L - a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	o = a7
	u = K
	goto o
p:
	N = 2
	a9 = m.G1
	if a9 == N {
		goto G
	}
	p = o
	O = e
	v = u
	w = c
	x = N
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	P = e
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	d = O
	R = e
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	bt = m.G1
	U = 0
	if base.B2i32(bt == U)|base.B2i32(P == U) != 0 {
		goto O
	}
	V = d
P:
	h = V
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bH = m.G1
	if bH == X {
		Z = o
		aa = u
		ab = X
		goto a
	}
	Y = W
	goto q
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = be
	O = bh
	v = bi
	w = bg
	x = bf
	goto H
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	W = 0
	goto b
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	P = bp
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Q
	R = base.B2i32(Q == 0)
	goto L
M:
	if R != 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = bs - y
	T = d + y
	q = (-12 - T) & 3
	if uint32(S) < uint32(q) {
		goto c
	}
	if !(uint32(S-q) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = q + y + 16
		h = q + (T + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bu = Fn9182(m, p, 16, 4)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto S
	}
	V = bu
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(x)
	bx = 52
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bx)
	bT = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bT
	W = h
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
}
func Fn9443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, ad, ae, af, ag, l, ah, ai, aj, ak, i, f, z, A, al int32
	var am, an, ao, ap, aq, ar, s, as, at, B, au, n, c, av, C, aw int32
	var D, E, ax, ay, az, aA, aB, aC, aD, F, aE, aF, aG, aH, aI, aJ int32
	var aK, G, aL, aM, g, t, aN, H, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var I, aW, aX, aY, aZ, a0, a1, a2, a3, J, a4, K, a5, L, a6, a7 int32
	var o, u, a8, N, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, p int32
	var O, v, w, x, bj, bk, bl, bm, bn, bo, bp, P, bq, Q, d, R int32
	var br, bs, y, S, T, q, bt, U, bu, bv, V, h, bw, bx, by, bz int32
	var bA, bB, bC, bD, k, bE, bF, bG, W, X, bH, Y, bI, Z, aa, ab int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	var bS, bT int64
	_ = aO
	e = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	i = l0
	f = l1
	z = e
	A = e
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	s = e
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	n = z
	c = A
i:
	av = m.G1
	if n != 0 {
		goto j
	}
	C = 1
k:
	if C != 0 {
		goto l
	}
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	o = f
	u = n
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Y = o
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = ah
	f = ai
	z = ak
	A = aj
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto g
h:
	at = m.G0
	B = at - 16
	m.G0 = B
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	n = base.B2i32(au == 95)
	c = B
	goto i
j:
	C = av
	goto k
l:
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(s == D) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	goto m
s:
	E = 0
	ax = m.G1
	if ax == 2 {
		goto v
	}
	F = E
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	G = E
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	t = F
A:
	aN = m.G1
	H = 0
	if base.B2i32(aN == H)|base.B2i32(G == H) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	a1 = m.G1
	if a1 == 1 {
		Z = f
		aa = n
		ab = 0
		goto a
	}
	goto t
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = aD
	goto w
F:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + I
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + I
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = aK
	goto y
z:
	aM = m.G0
	g = aM - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 5783
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16869869
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(g))) = 16926065
	t = g
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn9809(m, 18694048, 17011899, t)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = i + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	L = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5 - L
	a6 = *(*int32)(unsafe.Add(a, uint32(i+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L - a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bS
	o = a7
	u = K
	goto o
p:
	N = 2
	a9 = m.G1
	if a9 == N {
		goto G
	}
	p = o
	O = e
	v = u
	w = c
	x = N
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	P = e
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	d = O
	R = e
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	bt = m.G1
	U = 0
	if base.B2i32(bt == U)|base.B2i32(P == U) != 0 {
		goto O
	}
	V = d
P:
	h = V
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bH = m.G1
	if bH == X {
		Z = o
		aa = u
		ab = X
		goto a
	}
	Y = W
	goto q
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = be
	O = bh
	v = bi
	w = bg
	x = bf
	goto H
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	W = 0
	goto b
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	P = bp
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Q
	R = base.B2i32(Q == 0)
	goto L
M:
	if R != 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = bs - y
	T = d + y
	q = (-12 - T) & 3
	if uint32(S) < uint32(q) {
		goto c
	}
	if !(uint32(S-q) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = q + y + 16
		h = q + (T + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bu = Fn9182(m, p, 16, 4)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto S
	}
	V = bu
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(x)
	bx = 108
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bx)
	bT = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bT
	W = h
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
}
func Fn9483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bo, bp, bq, br, bs, e, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, i, k, l, r, aJ, ac, ad, ae, af, ag, y, bE, bF, bG int32
	var bH, bI, bJ, bK, w, bL, bM, aK, b, bN, aL, aM, bO, bP, aN, bQ int32
	var aO, bR, ah, bS, aP, bT, bU, s, z, x, t, A, bV, ai, bW, bX int32
	var bY, bZ, b0, B, b1, b2, b3, b4, C, D, aj, aQ, b5, b6, b7, b8 int32
	var b9, ca, cb, aR, cc, aS, n, aT, cd, ce, ak, aU, aV, E, cf, aW int32
	var aX, cg, ch, aY, al, ci, cj, ck, cl, cm, cn, co, F, cp, cq, cr int32
	var aZ, cs, ct, a0, a1, G, H, I, J, cu, am, cv, cw, cx, cy, cz int32
	var u, cA, cB, cC, cD, cE, cF, K, an, ao, ap, aq, a2, cG, cH, cI int32
	var cJ, cK, cL, cM, a3, cN, a4, o, a5, cO, cP, ar, a6, a7, L, cQ int32
	var a8, cR, cS, a9, p, cT, cU, cV, cW, cX, cY, cZ, c0, v, c1, c2 int32
	var c3, ba, c4, as, c5, c6, bb, at, c7, bc, c8, bd, c9, da, db, N int32
	var au, av, aw, ax, ay, dc, O, dd, de, df, dg, dh, f, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, P, az, aA, aB, aC, aD, aE, aF int32
	var be, aG, aH, dt, du, dv, dw, dx, dy, dz, bf, dA, bg, q, bh, dB int32
	var dC, aI, bi, bj, Q, dD, bk, dE, dF, bl, d, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, g, dO, dP, dQ, bm, dR, bn, dS, R, S, T, U, V int32
	var W, X, Y, Z, aa, dT, dU, dV, dW, dX, dY, h, dZ, d0, d1 int32
	var d2, d3, d4, d5, ab, d6, d7, d8, d9, ea, eb int64
	j = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	i = l0
	k = l1
	l = l2
	r = l3
	aJ = j
	ac = j
	ad = j
	ae = j
	af = j
	ag = j
	y = j
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	w = j
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	b = aJ
m:
	bN = m.G1
	aL = 0
	if base.B2i32(bN == aL)|base.B2i32(w == aL) != 0 {
		goto n
	}
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	s = ac
	z = ad
	x = ae
	t = af
	A = ag
q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(w == 1) != 0 {
		goto r
	}
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	G = k
	H = z
	I = A
	J = y
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(w == 2) != 0 {
		goto v
	}
	as = x
w:
	c5 = m.G1
	if c5 == 0 {
		goto x
	}
	N = i
	au = G
	av = l
	aw = s
	ax = H
	ay = t
y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(w == 3) != 0 {
		goto z
	}
	bn = N
A:
	dS = m.G1
	if dS == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 44
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bt
	k = bD
	l = bu
	r = bv
	aJ = bw
	ac = bx
	ad = by
	ae = bz
	af = bA
	ag = bB
	y = bC
	goto i
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aa
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = Z
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 44
	m.StepsLeft = c
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	w = bK
	goto k
l:
	bM = m.G0
	aK = bM - 96
	m.G0 = aK
	b = aK
	goto m
n:
	aM = 0
	m.StepsLeft = c - 1
	Fn9482(m, i, r, aM)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		R = i
		S = k
		T = l
		U = ac
		V = ad
		W = ae
		X = af
		Y = ag
		Z = y
		aa = aM
		goto a
	}
	goto o
p:
	aN = k + 2
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	aO = 1
	bR = bQ | aO
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(bR)
	ah = i + 28
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	aP = bS + aO
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	s = ah
	z = bU
	x = aP
	t = bT
	A = b + 88
	goto q
r:
	ai = 0
	bW = m.G1
	if bW == 2 {
		goto C
	}
	C = A
	D = t
	aj = k
	aQ = ai
D:
	b5 = m.G1
	if b5 == 2 {
		goto E
	}
	aR = ai
F:
	cc = m.G1
	if cc == 0 {
		goto G
	}
	n = aQ
	aT = ai
H:
	cd = m.G1
	if cd == 0 {
		goto I
	}
J:
	cf = m.G1
	aW = 0
	if base.B2i32(cf == aW)|base.B2i32(aR == aW) != 0 {
		goto K
	}
	aY = n
L:
	al = aY
M:
	ci = m.G1
	if ci == 0 {
		goto N
	}
b:
	aZ = 1
	cs = m.G1
	if cs == aZ {
		R = i
		S = k
		T = l
		U = s
		V = z
		W = x
		X = t
		Y = A
		Z = y
		aa = aZ
		goto a
	}
	goto s
C:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = b1
	D = b4
	aj = b2
	aQ = b3
	goto D
O:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	goto b
E:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aR = cb
	goto F
G:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	n = aS
	aT = base.B2i32(aS == 0)
	goto H
I:
	if aT != 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aU = ce - ak
	aV = n + ak
	E = (-12 - aV) & 3
	if uint32(aU) < uint32(E) {
		goto c
	}
	if !(uint32(aU-E) < 4) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = E + ak + 4
		al = E + (aV + 12)
		goto M
	}
c:
	goto J
K:
	aX = 4
	m.StepsLeft = c - 1
	cg = Fn9182(m, D, aX, aX)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto O
	}
	aY = cg
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	goto b
t:
	a0 = k + 8
	d2 = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	if z == 121 {
		goto P
	}
	a1 = 0
Q:
	G = a0
	H = a1
	I = b + 48
	J = b + 40
	goto u
P:
	a1 = 4
	goto Q
v:
	am = 0
	cv = m.G1
	if cv == 2 {
		goto R
	}
	K = t
	an = x
	ao = H
	ap = I
	aq = J
	a2 = am
S:
	cG = m.G1
	if cG == 2 {
		goto T
	}
	a3 = am
U:
	cN = m.G1
	if cN == 0 {
		goto V
	}
	o = a2
	a5 = am
W:
	cO = m.G1
	if cO == 0 {
		goto X
	}
Y:
	cQ = m.G1
	a8 = 0
	if base.B2i32(cQ == a8)|base.B2i32(a3 == a8) != 0 {
		goto Z
	}
	a9 = o
aa:
	p = a9
ab:
	cT = m.G1
	if cT == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c4 = m.G1
	if c4 == 1 {
		R = i
		S = G
		T = l
		U = s
		V = H
		W = x
		X = t
		Y = I
		Z = J
		aa = 2
		goto a
	}
	as = ba
	goto w
R:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	K = cA
	an = cF
	ao = cB
	ap = cC
	aq = cD
	a2 = cE
	goto S
ad:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 24
	ba = 0
	goto d
T:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a3 = cM
	goto U
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	o = a4
	a5 = base.B2i32(a4 == 0)
	goto W
X:
	if a5 != 0 {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(o+8)))
	a6 = cP - ar
	a7 = o + ar
	L = (-12 - a7) & 3
	if uint32(a6) < uint32(L) {
		goto e
	}
	if !(uint32(a6-L) < 24) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = L + ar + 24
		p = L + (a7 + 12)
		goto ab
	}
e:
	goto Y
Z:
	m.StepsLeft = c - 1
	cR = Fn9182(m, K, 24, 4)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto ad
	}
	a9 = cR
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ao)
	cU = 141
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cU)
	d4 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = d5
	ba = p
	goto d
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	at = 8
	c7 = *(*int32)(unsafe.Add(a, uint32(l+at)))
	bc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7 - bc
	c8 = *(*int32)(unsafe.Add(a, uint32(i+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc - c8
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c9 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	da = *(*int32)(unsafe.Add(a, uint32(r+at)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9 + (da - bd)
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7
	N = db
	au = b + 32
	av = b + 24
	aw = b + 16
	ax = bb
	ay = b + at
	goto y
z:
	O = 0
	dd = m.G1
	if dd == 2 {
		goto ae
	}
	P = N
	az = ax
	aA = au
	aB = av
	aC = r
	aD = aw
	aE = as
	aF = ay
	be = O
	aG = O
	aH = 1
af:
	dt = m.G1
	if dt == 2 {
		goto ag
	}
	bf = O
ah:
	dA = m.G1
	if dA == 0 {
		goto ai
	}
	q = be
	bh = O
aj:
	dB = m.G1
	if dB == 0 {
		goto ak
	}
al:
	dD = m.G1
	bk = 0
	if base.B2i32(dD == bk)|base.B2i32(bf == bk) != 0 {
		goto am
	}
	bl = q
an:
	d = bl
ao:
	dG = m.G1
	if dG == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dR = m.G1
	if dR == 1 {
		R = N
		S = au
		T = av
		U = aw
		V = ax
		W = as
		X = ay
		Y = I
		Z = J
		aa = 3
		goto a
	}
	bn = bm
	goto A
ae:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 44
	dh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = di
	az = ds
	aA = dk
	aB = dl
	aC = dm
	aD = dn
	aE = do
	aF = dq
	be = dr
	aG = dp
	aH = dj
	goto af
aq:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 44
	bm = 0
	goto f
ag:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bf = dz
	goto ah
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	q = bg
	bh = base.B2i32(bg == 0)
	goto aj
ak:
	if bh != 0 {
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bi = dC - aI
	bj = q + aI
	Q = (-12 - bj) & 3
	if uint32(bi) < uint32(Q) {
		goto g
	}
	if !(uint32(bi-Q) < 52) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = Q + aI + 52
		d = Q + (bj + 12)
		goto ao
	}
g:
	goto al
am:
	m.StepsLeft = c - 1
	dE = Fn9182(m, P, 52, 4)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aq
	}
	bl = dE
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(aH)
	dH = 147
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dH)
	d8 = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eb
	bm = d
	goto f
B:
	m.G0 = b + 96
	m.StepsLeft = c
	return bn
}
func Fn9484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bo, bp, bq, br, bs, e, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, i, k, l, r, aJ, ac, ad, ae, af, ag, y, bE, bF, bG int32
	var bH, bI, bJ, bK, w, bL, bM, aK, b, bN, aL, aM, bO, bP, aN, bQ int32
	var aO, bR, ah, bS, aP, bT, bU, s, z, x, t, A, bV, ai, bW, bX int32
	var bY, bZ, b0, B, b1, b2, b3, b4, C, D, aj, aQ, b5, b6, b7, b8 int32
	var b9, ca, cb, aR, cc, aS, n, aT, cd, ce, ak, aU, aV, E, cf, aW int32
	var aX, cg, ch, aY, al, ci, cj, ck, cl, cm, cn, co, F, cp, cq, cr int32
	var aZ, cs, ct, a0, a1, G, H, I, J, cu, am, cv, cw, cx, cy, cz int32
	var u, cA, cB, cC, cD, cE, cF, K, an, ao, ap, aq, a2, cG, cH, cI int32
	var cJ, cK, cL, cM, a3, cN, a4, o, a5, cO, cP, ar, a6, a7, L, cQ int32
	var a8, cR, cS, a9, p, cT, cU, cV, cW, cX, cY, cZ, c0, v, c1, c2 int32
	var c3, ba, c4, as, c5, c6, bb, at, c7, bc, c8, bd, c9, da, db, N int32
	var au, av, aw, ax, ay, dc, O, dd, de, df, dg, dh, f, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, P, az, aA, aB, aC, aD, aE, aF int32
	var aG, be, aH, dt, du, dv, dw, dx, dy, dz, bf, dA, bg, q, bh, dB int32
	var dC, aI, bi, bj, Q, dD, bk, dE, dF, bl, d, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, g, dO, dP, dQ, bm, dR, bn, dS, R, S, T, U, V int32
	var W, X, Y, Z, aa, dT, dU, dV, dW, dX, dY, h, dZ, d0, d1 int32
	var d2, d3, d4, d5, ab, d6, d7, d8, d9, ea, eb int64
	j = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	i = l0
	k = l1
	l = l2
	r = l3
	aJ = j
	ac = j
	ad = j
	ae = j
	af = j
	ag = j
	y = j
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	w = j
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	b = aJ
m:
	bN = m.G1
	aL = 0
	if base.B2i32(bN == aL)|base.B2i32(w == aL) != 0 {
		goto n
	}
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	s = ac
	z = ad
	x = ae
	t = af
	A = ag
q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(w == 1) != 0 {
		goto r
	}
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	G = k
	H = z
	I = A
	J = y
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(w == 2) != 0 {
		goto v
	}
	as = x
w:
	c5 = m.G1
	if c5 == 0 {
		goto x
	}
	N = i
	au = G
	av = l
	aw = s
	ax = H
	ay = t
y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(w == 3) != 0 {
		goto z
	}
	bn = N
A:
	dS = m.G1
	if dS == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 44
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bt
	k = bD
	l = bu
	r = bv
	aJ = bw
	ac = bx
	ad = by
	ae = bz
	af = bA
	ag = bB
	y = bC
	goto i
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aa
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = Z
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 44
	m.StepsLeft = c
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	w = bK
	goto k
l:
	bM = m.G0
	aK = bM - 96
	m.G0 = aK
	b = aK
	goto m
n:
	aM = 0
	m.StepsLeft = c - 1
	Fn9482(m, i, r, aM)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		R = i
		S = k
		T = l
		U = ac
		V = ad
		W = ae
		X = af
		Y = ag
		Z = y
		aa = aM
		goto a
	}
	goto o
p:
	aN = k + 2
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	aO = 1
	bR = bQ | aO
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(bR)
	ah = i + 28
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	aP = bS + aO
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	s = ah
	z = bU
	x = aP
	t = bT
	A = b + 88
	goto q
r:
	ai = 0
	bW = m.G1
	if bW == 2 {
		goto C
	}
	C = A
	D = t
	aj = k
	aQ = ai
D:
	b5 = m.G1
	if b5 == 2 {
		goto E
	}
	aR = ai
F:
	cc = m.G1
	if cc == 0 {
		goto G
	}
	n = aQ
	aT = ai
H:
	cd = m.G1
	if cd == 0 {
		goto I
	}
J:
	cf = m.G1
	aW = 0
	if base.B2i32(cf == aW)|base.B2i32(aR == aW) != 0 {
		goto K
	}
	aY = n
L:
	al = aY
M:
	ci = m.G1
	if ci == 0 {
		goto N
	}
b:
	aZ = 1
	cs = m.G1
	if cs == aZ {
		R = i
		S = k
		T = l
		U = s
		V = z
		W = x
		X = t
		Y = A
		Z = y
		aa = aZ
		goto a
	}
	goto s
C:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = b1
	D = b4
	aj = b2
	aQ = b3
	goto D
O:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	goto b
E:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aR = cb
	goto F
G:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	n = aS
	aT = base.B2i32(aS == 0)
	goto H
I:
	if aT != 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aU = ce - ak
	aV = n + ak
	E = (-12 - aV) & 3
	if uint32(aU) < uint32(E) {
		goto c
	}
	if !(uint32(aU-E) < 4) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = E + ak + 4
		al = E + (aV + 12)
		goto M
	}
c:
	goto J
K:
	aX = 4
	m.StepsLeft = c - 1
	cg = Fn9182(m, D, aX, aX)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto O
	}
	aY = cg
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	goto b
t:
	a0 = k + 8
	d2 = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	if z == 121 {
		goto P
	}
	a1 = 0
Q:
	G = a0
	H = a1
	I = b + 48
	J = b + 40
	goto u
P:
	a1 = 4
	goto Q
v:
	am = 0
	cv = m.G1
	if cv == 2 {
		goto R
	}
	K = t
	an = x
	ao = H
	ap = I
	aq = J
	a2 = am
S:
	cG = m.G1
	if cG == 2 {
		goto T
	}
	a3 = am
U:
	cN = m.G1
	if cN == 0 {
		goto V
	}
	o = a2
	a5 = am
W:
	cO = m.G1
	if cO == 0 {
		goto X
	}
Y:
	cQ = m.G1
	a8 = 0
	if base.B2i32(cQ == a8)|base.B2i32(a3 == a8) != 0 {
		goto Z
	}
	a9 = o
aa:
	p = a9
ab:
	cT = m.G1
	if cT == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c4 = m.G1
	if c4 == 1 {
		R = i
		S = G
		T = l
		U = s
		V = H
		W = x
		X = t
		Y = I
		Z = J
		aa = 2
		goto a
	}
	as = ba
	goto w
R:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	K = cA
	an = cF
	ao = cB
	ap = cC
	aq = cD
	a2 = cE
	goto S
ad:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 24
	ba = 0
	goto d
T:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a3 = cM
	goto U
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	o = a4
	a5 = base.B2i32(a4 == 0)
	goto W
X:
	if a5 != 0 {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(o+8)))
	a6 = cP - ar
	a7 = o + ar
	L = (-12 - a7) & 3
	if uint32(a6) < uint32(L) {
		goto e
	}
	if !(uint32(a6-L) < 24) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = L + ar + 24
		p = L + (a7 + 12)
		goto ab
	}
e:
	goto Y
Z:
	m.StepsLeft = c - 1
	cR = Fn9182(m, K, 24, 4)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto ad
	}
	a9 = cR
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ao)
	cU = 141
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cU)
	d4 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = d5
	ba = p
	goto d
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	at = 8
	c7 = *(*int32)(unsafe.Add(a, uint32(l+at)))
	bc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7 - bc
	c8 = *(*int32)(unsafe.Add(a, uint32(i+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc - c8
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c9 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	da = *(*int32)(unsafe.Add(a, uint32(r+at)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9 + (da - bd)
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7
	N = db
	au = b + 32
	av = b + 24
	aw = b + 16
	ax = bb
	ay = b + at
	goto y
z:
	O = 0
	dd = m.G1
	if dd == 2 {
		goto ae
	}
	P = N
	az = ax
	aA = au
	aB = av
	aC = r
	aD = aw
	aE = as
	aF = O
	aG = ay
	be = O
	aH = 1
af:
	dt = m.G1
	if dt == 2 {
		goto ag
	}
	bf = O
ah:
	dA = m.G1
	if dA == 0 {
		goto ai
	}
	q = be
	bh = O
aj:
	dB = m.G1
	if dB == 0 {
		goto ak
	}
al:
	dD = m.G1
	bk = 0
	if base.B2i32(dD == bk)|base.B2i32(bf == bk) != 0 {
		goto am
	}
	bl = q
an:
	d = bl
ao:
	dG = m.G1
	if dG == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dR = m.G1
	if dR == 1 {
		R = N
		S = au
		T = av
		U = aw
		V = ax
		W = as
		X = ay
		Y = I
		Z = J
		aa = 3
		goto a
	}
	bn = bm
	goto A
ae:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 44
	dh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = di
	az = ds
	aA = dk
	aB = dl
	aC = dm
	aD = dn
	aE = do
	aF = dp
	aG = dq
	be = dr
	aH = dj
	goto af
aq:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 44
	bm = 0
	goto f
ag:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bf = dz
	goto ah
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	q = bg
	bh = base.B2i32(bg == 0)
	goto aj
ak:
	if bh != 0 {
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bi = dC - aI
	bj = q + aI
	Q = (-12 - bj) & 3
	if uint32(bi) < uint32(Q) {
		goto g
	}
	if !(uint32(bi-Q) < 52) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = Q + aI + 52
		d = Q + (bj + 12)
		goto ao
	}
g:
	goto al
am:
	m.StepsLeft = c - 1
	dE = Fn9182(m, P, 52, 4)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aq
	}
	bl = dE
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(aH)
	dH = 68
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dH)
	d8 = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eb
	bm = d
	goto f
B:
	m.G0 = b + 96
	m.StepsLeft = c
	return bn
}
func Fn9517(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, bq, br, bs, bt, bu, d, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, l, n, az, aA, T, U, V, W, X, Y, bF, bG, bH, bI, bJ int32
	var bK, bL, y, bM, bN, aB, bO, b, B, bP, C, aC, aD, aE, bQ, Z int32
	var aF, aG, aH, aa, bR, aI, z, D, o, p, q, r, s, t, u, bS int32
	var aJ, aK, ab, bT, bU, bV, bW, bX, h, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, E, ac, ad, ae, af, ag, ah, ai, aL, b7, b8, b9, ca, cb int32
	var cc, cd, aM, ce, aN, j, aO, cf, cg, aj, aP, aQ, F, ch, aR, ci int32
	var cj, aS, e, ck, cl, cm, cn, co, cp, cq, cr, i, cs, ct, cu, aT int32
	var cv, k, cw, v, cx, aU, cy, cz, cA, cB, cC, ak, cD, cE, cF, G int32
	var A, H, cG, cH, cI, cJ, cK, cL, cM, aV, cN, cO, aW, cP, aX, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, al, cZ, c0, c1, aY, c2, c3, aZ int32
	var c4, am, an, a0, a1, a2, a3, a4, c5, a5, c6, ao, ap, aq, ar, as int32
	var at, au, av, aw, c7, a6, c8, c9, da, db, dc, dd, de, a7, df, dg int32
	var dh, di, dj, dk, dl, a8, dm, dn, w, ax, do, a9, dp, dq, dr, ds int32
	var dt, du, dv, dw, ba, dx, dy, dz, dA, dB, dC, dD, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, dE, bk, dF, dG, dH, dI, dJ, dK, dL, bl, dM int32
	var dN, dO, dP, dQ, dR, dS, bm, dT, dU, x, ay, dV, bn, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, bo, d4, d5, d6, d7, d8, d9, ea, I, J, K int32
	var L, N, O, P, Q, R, S, eb, ec, ed, ee, ef, eg, f, eh, ei int32
	var ej int32
	var bp, ek, el, em, en, eo, ep, eq, er, es int64
	_, _ = dp, dW
	g = 0
	bq = m.G1
	if bq == 2 {
		goto e
	}
	l = l0
	n = l1
	az = g
	aA = g
	T = g
	U = g
	V = g
	W = g
	X = g
	Y = g
f:
	bF = m.G1
	if bF == 2 {
		goto g
	}
	y = g
h:
	bM = m.G1
	if bM == 0 {
		goto i
	}
	b = az
	B = aA
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	z = l
	D = n
	o = B
	p = T
	q = U
	r = V
	s = W
	t = X
	u = Y
l:
	bS = m.G1
	aJ = 0
	if base.B2i32(bS == aJ)|base.B2i32(y == aJ) != 0 {
		goto m
	}
	k = D
n:
	cw = m.G1
	if cw == 0 {
		goto o
	}
	v = z
p:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(y == 1) != 0 {
		goto q
	}
r:
	c3 = m.G1
	if c3 == 0 {
		goto s
	}
	ao = v
	ap = k
	aq = o
	ar = p
	as = q
	at = r
	au = s
	av = t
	aw = u
t:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(y == 2) != 0 {
		goto u
	}
v:
	dD = m.G1
	if dD == 0 {
		goto w
	}
	bb = ao
	bc = ap
	bd = aq
	be = ar
	bf = as
	bg = at
	bh = au
	bi = av
	bj = aw
x:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(y == 3) != 0 {
		goto y
	}
z:
	ea = m.G1
	if ea == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 40
	bu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bv
	n = bE
	az = bw
	aA = bx
	T = by
	U = bz
	V = bA
	W = bB
	X = bC
	Y = bD
	goto f
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = S
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = R
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 40
	m.StepsLeft = c
	return 0
g:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	y = bL
	goto h
i:
	bN = m.G0
	aB = bN - 80
	m.G0 = aB
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	b = aB
	B = base.B2i32(bO != 116)
	goto j
k:
	if B != 0 {
		ao = l
		ap = n
		aq = B
		ar = T
		as = U
		at = V
		au = W
		av = X
		aw = Y
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aC = 8
	aD = *(*int32)(unsafe.Add(a, uint32(n+aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 18106728
	aE = l + 28
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aF = bQ + Z
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD - C
	aG = *(*int32)(unsafe.Add(a, uint32(l+172)))
	aH = C - aG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aa = aD - Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa - aG
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	aI = aa - C
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	el = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = en
	z = aI
	D = bR
	o = aa
	p = C
	q = b + 32
	r = aF
	s = b + 24
	t = b + 16
	u = b + aC
	goto l
m:
	aK = 2
	ab = 0
	bT = m.G1
	if bT == aK {
		goto B
	}
	E = D
	ac = r
	ad = aK
	ae = q
	af = s
	ag = t
	ah = u
	ai = b
	aL = ab
C:
	b7 = m.G1
	if b7 == 2 {
		goto D
	}
	aM = ab
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	j = aL
	aO = ab
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
I:
	ch = m.G1
	aR = 0
	if base.B2i32(ch == aR)|base.B2i32(aM == aR) != 0 {
		goto J
	}
	aS = j
K:
	e = aS
L:
	ck = m.G1
	if ck == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cv = m.G1
	if cv == 1 {
		I = z
		J = D
		K = o
		L = p
		N = q
		O = r
		P = s
		Q = t
		R = u
		S = 0
		goto a
	}
	k = aT
	goto n
B:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 36
	bX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = bY
	ac = b6
	ad = bZ
	ae = b0
	af = b1
	ag = b2
	ah = b3
	ai = b4
	aL = b5
	goto C
N:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = j
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 36
	aT = 0
	goto b
D:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aM = cd
	goto E
F:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	j = aN
	aO = base.B2i32(aN == 0)
	goto G
H:
	if aO != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aP = cg - aj
	aQ = j + aj
	F = (-12 - aQ) & 3
	if uint32(aP) < uint32(F) {
		goto c
	}
	if !(uint32(aP-F) < 48) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = F + aj + 48
		e = F + (aQ + 12)
		goto L
	}
c:
	goto I
J:
	m.StepsLeft = c - 1
	ci = Fn9182(m, E, 48, 4)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto N
	}
	aS = ci
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ad)
	cl = 144
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cl)
	eo = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = es
	aT = e
	goto b
o:
	if z < 0 {
		bb = z
		bc = k
		bd = o
		be = p
		bf = q
		bg = r
		bh = s
		bi = t
		bj = u
		goto x
	}
	v = k + 40
	goto p
q:
	aU = 0
	cy = m.G1
	if cy == 2 {
		goto O
	}
	G = v
	A = p
	H = o
P:
	cG = m.G1
	if cG == 2 {
		goto Q
	}
	aV = aU
R:
	cN = m.G1
	cO = m.G1
	if cO != 0 {
		goto S
	}
	aW = base.B2i32(uint32(A) <= uint32(H))
T:
	if base.B2i32(cN == 0)&aW == 0 {
		goto U
	}
V:
	cS = m.G1
	if cS == 0 {
		goto W
	}
d:
	aY = 1
	c2 = m.G1
	if c2 == aY {
		I = v
		J = k
		K = o
		L = p
		N = q
		O = r
		P = s
		Q = t
		R = u
		S = aY
		goto a
	}
	goto r
O:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	G = cD
	A = cE
	H = cF
	goto P
X:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = H
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	goto d
Q:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aV = cM
	goto R
S:
	aW = aU
	goto T
U:
	cP = m.G1
	aX = 0
	if base.B2i32(cP == aX)|base.B2i32(aV == aX) != 0 {
		goto Y
	}
Z:
	cR = m.G1
	if cR == 0 {
		goto aa
	}
	goto V
Y:
	m.StepsLeft = c - 1
	Fn9753(m, 16893236, 16908552, 10, 16794253)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto X
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H - A
	goto d
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aZ == 0 {
		goto ab
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v)))
	am = c4
	an = aZ - 1
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	a1 = 0
	if a0 < a1 {
		goto ad
	}
	a2 = 1
	if an != 0 {
		am = am + a2
		an = an - a2
		goto ac
	}
ad:
	a3 = base.B2i32(a1 <= a0)
ae:
	a4 = k + 2
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if a3 != 0 {
		goto af
	}
	a5 = 0
ag:
	c6 = c5 | a5
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(c6)
	m.G0 = b + 80
	m.StepsLeft = c
	return k
ab:
	a3 = 1
	goto ae
af:
	a5 = 16
	goto ag
u:
	a6 = 0
	c8 = m.G1
	if c8 == 2 {
		goto ah
	}
	a7 = a6
ai:
	df = m.G1
	if df == 2 {
		goto aj
	}
	a8 = a6
ak:
	dm = m.G1
	if dm == 0 {
		goto al
	}
	ax = a7
am:
	do = m.G1
	a9 = 0
	if base.B2i32(do == a9)|base.B2i32(a8 == a9) != 0 {
		goto an
	}
ao:
	dr = m.G1
	if dr == 0 {
		goto ap
	}
aq:
	dC = m.G1
	if dC == 1 {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = 2
		goto a
	}
	goto v
ah:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a7 = de
	goto ai
ar:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + ba
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = ax
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + ba
	goto aq
aj:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	a8 = dl
	goto ak
al:
	dn = m.G0
	w = dn - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6862
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16869199
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(w))) = 16926249
	ax = w
	goto am
an:
	m.StepsLeft = c - 1
	dp = Fn9809(m, 18694048, 17011899, ax)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto ar
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bk = 0
	dF = m.G1
	if dF == 2 {
		goto as
	}
	bl = bk
at:
	dM = m.G1
	if dM == 2 {
		goto au
	}
	bm = bk
av:
	dT = m.G1
	if dT == 0 {
		goto aw
	}
	ay = bl
ax:
	dV = m.G1
	bn = 0
	if base.B2i32(dV == bn)|base.B2i32(bm == bn) != 0 {
		goto ay
	}
az:
	dY = m.G1
	if dY == 0 {
		goto aA
	}
aB:
	d9 = m.G1
	if d9 == 1 {
		I = bb
		J = bc
		K = bd
		L = be
		N = bf
		O = bg
		P = bh
		Q = bi
		R = bj
		S = 3
		goto a
	}
	goto z
as:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bl = dL
	goto at
aC:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bo
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = ay
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bo
	goto aB
au:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bm = dS
	goto av
aw:
	dU = m.G0
	x = dU - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 6868
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16869199
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(x))) = 16952008
	ay = x
	goto ax
ay:
	m.StepsLeft = c - 1
	dW = Fn9809(m, 18694048, 17011899, ay)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, an, ao, ap, aq, ar, d, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, f, L, N, z, v, T, U, V, W, X, aC, aD, aE, aF, aG int32
	var aH, aI, j, aJ, aK, g, Y, O, aL, A, aM, B, aN, Z, aO, aa int32
	var c, h, C, i, w, aP, ab, aQ, aR, D, aS, ac, aT, aU, aV, aW int32
	var aX, E, x, l, n, aY, aZ, a0, F, a1, a2, a3, G, H, a4, a5 int32
	var a6, P, I, ad, J, y, ae, Q, af, a7, ag, ah, K, ai, R, S int32
	var aj, ak, a8, a9, ba, bb, o, p, q, r, s, t, u, bc, bd, be int32
	var bf, bg, bh, e, bi, bj, bk int32
	var bl, al, am, bm int64
	k = 0
	an = m.G1
	if an == 2 {
		goto b
	}
	f = l0
	L = l1
	N = l2
	z = l3
	v = l4
	T = k
	U = k
	V = k
	W = k
	X = k
c:
	aC = m.G1
	if aC == 2 {
		goto d
	}
	j = k
e:
	aJ = m.G1
	if aJ == 0 {
		goto f
	}
	c = T
	h = U
	C = V
	i = W
	w = X
g:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(j == ab) != 0 {
		goto h
	}
i:
	aR = m.G1
	if aR != 0 {
		goto j
	}
	D = c + 16
k:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	E = f
	x = D
	l = v
	n = w
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	a0 = m.G1
	if a0 != 0 {
		goto r
	}
	F = c + 16
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 3) != 0 {
		goto t
	}
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	G = F
	H = x
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 4) != 0 {
		goto x
	}
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	R = G
	S = H
	aj = h
	ak = i
A:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 5) != 0 {
		goto B
	}
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
b:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 40
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	f = as
	L = at
	N = au
	z = av
	v = aw
	T = ax
	U = ay
	V = aB
	W = az
	X = aA
	goto c
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = u
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 40
	m.StepsLeft = b
	return
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	j = aI
	goto e
f:
	aK = m.G0
	g = aK - 32
	m.G0 = g
	Y = 16
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f+Y))))
	if O&Y != 0 {
		goto F
	}
	A = 0
G:
	if O&4 != 0 {
		goto H
	}
	B = A
I:
	if O&8 != 0 {
		goto J
	}
	Z = B
K:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	c = g
	h = Z
	C = aO
	i = aa
	w = g + 16
	goto g
F:
	aL = 109
	*(*uint8)(unsafe.Add(a, uint32(g)+29)) = uint8(aL)
	A = 1
	goto G
H:
	aM = 105
	*(*uint8)(unsafe.Add(a, uint32(A+(g+29)))) = uint8(aM)
	B = A + 1
	goto I
J:
	aN = 120
	*(*uint8)(unsafe.Add(a, uint32(B+(g+29)))) = uint8(aN)
	Z = B + 1
	goto K
h:
	m.StepsLeft = b - 1
	Fn9192(m, w, z, v)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		o = f
		p = z
		q = v
		r = h
		s = i
		t = w
		u = 0
		goto a
	}
	goto i
j:
	D = z
	goto k
l:
	m.StepsLeft = b - 1
	Fn9192(m, D, 16952994, 3)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		o = f
		p = D
		q = v
		r = h
		s = i
		t = w
		u = ac
		goto a
	}
	goto m
n:
	aV = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(f+8)))
	E = aX
	x = c + 16
	l = aV
	n = aW
	goto o
p:
	m.StepsLeft = b - 1
	Fn9551(m, x, l, n, E)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = E
		p = x
		q = l
		r = h
		s = i
		t = n
		u = 2
		goto a
	}
	goto q
r:
	F = E
	goto s
t:
	m.StepsLeft = b - 1
	Fn9198(m, F, 47)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		o = F
		p = x
		q = l
		r = h
		s = i
		t = n
		u = 3
		goto a
	}
	goto u
v:
	G = c + 16
	H = c + 29
	goto w
x:
	m.StepsLeft = b - 1
	Fn9192(m, G, H, h)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		o = G
		p = H
		q = l
		r = h
		s = i
		t = n
		u = 4
		goto a
	}
	goto y
z:
	P = *(*int32)(unsafe.Add(a, uint32(c+24)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I != 0 {
		goto L
	}
	K = i
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	if K != 0 {
		goto N
	}
	ai = I
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	bm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bm
	R = C + 4
	S = C + 276
	aj = I
	ak = K
	goto A
L:
	ad = 0
	J = P
	y = I
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < 8 {
		goto Q
	}
	ae = 8
	bl = *(*int64)(unsafe.Add(a, uint32(J)))
	al = bl ^ base.I64_extend_i32_u(ad)*72340172838076673
	am = -9187201950435737472
	if (72340172838076672-al|al)&am == am {
		J = J + ae
		y = y - ae
		goto P
	}
R:
	Q = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = Q + J
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a7 == ad {
		ah = af
		goto T
	}
	ag = Q + 1
	if y != ag {
		Q = ag
		goto S
	}
U:
	ah = 0
T:
	K = ah
	goto M
Q:
	if y == 0 {
		goto U
	}
	goto R
N:
	ai = K - P
	goto O
B:
	m.StepsLeft = b - 1
	Fn9231(m, R, S, L, N, 253, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		o = R
		p = S
		q = l
		r = aj
		s = ak
		t = n
		u = 5
		goto a
	}
	goto C
D:
	bb = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn4615(m, bb)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	goto E
}
func Fn9550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, l, aU, aV, aW, aX, aY, aZ, a0, a1, n int32
	var d, E, R, S, T, U, V, a2, a3, a4, a5, a6, a7, a8, W, a9 int32
	var ba, X, Y, F, c, x, k, t, bb, Z, aa, ab, ac, ad, ae, af int32
	var G, e, ag, bc, ah, bd, h, v, y, ai, z, A, aj, ak, al, am int32
	var an, H, B, C, ao, w, ap, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, f, aq, bo, bp, I, bq, br, J, ar, K, D, L, bs, as, bt int32
	var bu, N, at, au, av, aw, bv, ax, ay, bw, az, aA, O, aB, o, i int32
	var aC, aD, aE, aF, aG, aH, aI, p, j, aJ, bx, aK, by, q, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, g, aL, P, aM, r, bL int32
	var aN, Q, bM, bN, bO, bP, bQ, bR, bS, s, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var aO, cc, cd, ce, cf, cg, ch int64
	u = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	n = l0
	d = l1
	E = l2
	R = u
	S = u
	T = u
	U = u
	V = u
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	W = u
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	F = E
	c = R
	x = S
	k = T
	t = V
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	I = F
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	J = n
	ar = I
	K = U
q:
	D = ar
	L = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(W == as) != 0 {
		goto s
	}
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	av = L
v:
	aw = av
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	aN = aw
y:
	Q = aN
f:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 32
	aT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aU
	d = a1
	E = aV
	R = aW
	S = aX
	T = aY
	U = aZ
	V = a0
	goto i
A:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = t
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
	m.StepsLeft = b
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	W = a8
	goto k
l:
	ba = m.G0
	X = ba - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, uint32(n+72)))
	F = Y
	c = E - d
	x = base.B2i32(7 < uint32(Y))
	k = X
	t = n + 68
	goto m
n:
	if x != 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(n+80)))
		I = bp
		goto o
	}
	if F == 0 {
		goto B
	}
	Z = 8
	aa = c - Z
	ab = 4
	ac = c - ab
	ad = 2
	ae = c - ad
	af = 0
	G = ab
	e = af
	ag = af
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = G + bc
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if c != bd {
		f = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	if base.B2i32(uint32(c) < 17) == 0 {
		goto D
	}
	if base.B2i32(uint32(c) < uint32(Z)) == 0 {
		goto E
	}
	if 4 <= uint32(c) {
		goto F
	}
	if base.B2i32(uint32(c) < uint32(ad)) == 0 {
		goto G
	}
	if c != 1 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bm != bn {
		f = e
		goto a
	}
d:
	f = e + 1
a:
	aq = ag + 1
	bo = *(*int32)(unsafe.Add(a, uint32(n+72)))
	if uint32(aq) < uint32(bo) {
		G = G + 8
		e = f
		ag = aq
		goto C
	}
	Q = f
	goto f
B:
	Q = 0
	goto f
D:
	v = 0
	if 32 <= uint32(c) {
		goto H
	}
	H = v
I:
	B = c - 8
	if uint32(B) <= uint32(H) {
		goto g
	}
	C = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(h+C)))
	b5 = *(*int64)(unsafe.Add(a, uint32(d+C)))
	if b4 == b5 {
		goto K
	}
	ap = 0
L:
	if ap != 0 {
		goto d
	}
	f = e
	goto a
e:
	ap = w
	goto L
H:
	y = v
	ai = c
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = d + y
	bW = *(*int64)(unsafe.Add(a, uint32(z)))
	A = h + y
	bX = *(*int64)(unsafe.Add(a, uint32(A)))
	if bW != bX {
		w = v
		goto e
	}
	aj = 8
	bY = *(*int64)(unsafe.Add(a, uint32(z+aj)))
	bZ = *(*int64)(unsafe.Add(a, uint32(A+aj)))
	if bY != bZ {
		w = v
		goto e
	}
	ak = 16
	b0 = *(*int64)(unsafe.Add(a, uint32(z+ak)))
	b1 = *(*int64)(unsafe.Add(a, uint32(A+ak)))
	if b0 != b1 {
		w = v
		goto e
	}
	al = 24
	b2 = *(*int64)(unsafe.Add(a, uint32(z+al)))
	b3 = *(*int64)(unsafe.Add(a, uint32(A+al)))
	if b2 != b3 {
		w = v
		goto e
	}
	am = 32
	an = ai - am
	if 31 < uint32(an) {
		y = y + am
		ai = an
		goto M
	}
	H = c & -32
	goto I
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(h+B)))
	b7 = *(*int64)(unsafe.Add(a, uint32(d+B)))
	w = base.B2i32(b6 == b7)
	goto e
K:
	ao = C + 8
	if uint32(ao) < uint32(B) {
		C = ao
		goto J
	}
	goto g
E:
	b8 = *(*int64)(unsafe.Add(a, uint32(h)))
	b9 = *(*int64)(unsafe.Add(a, uint32(d)))
	if b8 != b9 {
		f = e
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(h+aa)))
	cb = *(*int64)(unsafe.Add(a, uint32(aa+d)))
	if ca == cb {
		goto d
	}
	f = e
	goto a
F:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if be != bf {
		f = e
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+ac)))
	bh = *(*int32)(unsafe.Add(a, uint32(ac+d)))
	if bg == bh {
		goto d
	}
	f = e
	goto a
G:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bi != bj {
		f = e
		goto a
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(h+ae))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ae+d))))
	if bk == bl {
		goto d
	}
	f = e
	goto a
p:
	if I != 0 {
		aw = x
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	J = n + 72
	ar = 0
	K = br + 16
	goto q
s:
	m.StepsLeft = b - 1
	Fn9571(m, K, t, D)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto A
	}
	goto t
u:
	N = D + 1
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = base.B2i32(uint32(N) < uint32(at))
	if uint32(N) < uint32(at) {
		D = N
		L = au
		goto r
	}
	av = au
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	m.StepsLeft = b - 1
	aO = Fn9592(m, d, c)
	a = m.M
	b = m.StepsLeft
	cc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = cc
	ax = t + 12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bw = *(*int32)(unsafe.Add(a, uint32(t+20)))
	az = bw - 1
	aA = az & base.I32_wrap_i64(aO)
	O = ay + aA<<4
	aB = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if aB == 0 {
		r = O
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	i = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = 8
	aD = i - aC
	aE = 4
	aF = i - aE
	aG = 2
	aH = i - aG
	aI = aB
	p = O
	j = ay
	aJ = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int64)(unsafe.Add(a, uint32(p)))
	if cd != aO {
		g = j
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = bx + aI<<3
	by = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	if by != i {
		g = j
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	if base.B2i32(uint32(i) < 17) == 0 {
		goto O
	}
	if base.B2i32(uint32(i) < uint32(aC)) == 0 {
		goto P
	}
	if base.B2i32(uint32(i) < uint32(aE)) == 0 {
		goto Q
	}
	if base.B2i32(uint32(i) < uint32(aG)) == 0 {
		goto R
	}
	if i != 1 {
		r = p
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bJ == bK {
		r = p
		goto c
	}
	g = j
b:
	aL = (aJ + 1) & az
	P = g + aL<<4
	aM = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if aM != 0 {
		aI = aM
		p = P
		j = g
		aJ = aL
		goto N
	}
	r = P
c:
	bL = *(*int32)(unsafe.Add(a, uint32(r+12)))
	aN = bL
	goto y
O:
	m.StepsLeft = b - 1
	bz = Fn9250(m, q, o, i)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		r = p
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = bA
	goto b
P:
	ce = *(*int64)(unsafe.Add(a, uint32(q)))
	cf = *(*int64)(unsafe.Add(a, uint32(o)))
	if ce != cf {
		g = j
		goto b
	}
	cg = *(*int64)(unsafe.Add(a, uint32(q+aD)))
	ch = *(*int64)(unsafe.Add(a, uint32(o+aD)))
	if cg != ch {
		g = j
		goto b
	}
	r = p
	goto c
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if bB != bC {
		g = j
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+aF)))
	bE = *(*int32)(unsafe.Add(a, uint32(o+aF)))
	if bD != bE {
		g = j
		goto b
	}
	r = p
	goto c
R:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bF != bG {
		g = j
		goto b
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(q+aH))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(o+aH))))
	if bH != bI {
		g = j
		goto b
	}
	r = p
	goto c
z:
	m.G0 = k + 16
	m.StepsLeft = b
	return Q
}
func Fn9595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var f, p, C, O, c, h, af, ag, D, a3, a4, a5, a6, a7, a8, a9 int32
	var E, ba, bb, ah, ai, bc, aj, q, w, bd, i, ak, be, al, P, am int32
	var an, ao, bf, r, bg, bh, l, j, Q, ap, x, k, y, bi, aq, bj int32
	var ar, bk, bl, F, bm, as, bn, at, au, av, bo, aw, ax, ay, G, H int32
	var z, bp, bq, I, br, bs, az, bt, R, bu, aA, aB, aC, S, T, s int32
	var n, bv, aD, aE, d, aF, J, bw, aG, U, o, bx, V, by, bz, bA int32
	var K, bB, bC, aH, bD, aI, bE, aJ, L, bF, N, bG, W, bH, t, X int32
	var bI, aK, aL, aM, u, A, aN, bJ, aO, v, bK, Y, Z, aa, ab, ac int32
	var ad, ae, bL, bM, bN, bO, bP, bQ, g, bR, bS, bT int32
	B = 0
	aP = m.G1
	if aP == 2 {
		goto l
	}
	f = l0
	p = l1
	C = l2
	O = l3
	c = l4
	h = l5
	af = B
	ag = B
	D = B
m:
	a3 = m.G1
	if a3 == 2 {
		goto n
	}
	E = B
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	aj = O
	q = af
	w = ag
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	x = C
	k = aj
	y = c
s:
	bi = m.G1
	if y != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
	as = h
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	aw = k
	ax = y
	ay = as
y:
	G = aw
	H = ax
	z = ay
h:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	I = x
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(E == 1) != 0 {
		goto B
	}
	R = I
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
	S = f
	T = R
	s = H
	n = D
E:
	bv = m.G1
	if S != 0 {
		goto F
	}
	aD = 1
G:
	if aD == 0 {
		u = T
		A = n
		goto d
	}
	aE = S
	d = T
	aF = G
	J = z
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto I
	}
	U = aE
	o = aF
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	V = U
L:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(E == 2) != 0 {
		goto M
	}
	K = J
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	aH = K
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	aJ = aH
R:
	L = aJ
i:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	W = d
T:
	bH = m.G1
	if bH == 0 {
		u = W
		A = n
		goto d
	}
	t = W
	X = o
j:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	aL = t
	aM = n
V:
	u = aL
	A = aM
d:
	if u == s {
		goto W
	}
	aN = 0
X:
	bJ = m.G1
	if bJ != 0 {
		goto Y
	}
	aO = aN
Z:
	v = aO
c:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aU
	p = a2
	C = aV
	O = aW
	c = aX
	h = aY
	af = aZ
	ag = a0
	D = a1
	goto m
f:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ad
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 36
	m.StepsLeft = b
	return 0
n:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	E = a9
	goto o
p:
	bb = m.G0
	ah = bb - 16
	m.G0 = ah
	ai = C + O
	m.StepsLeft = b - 1
	bc = Fn9241(m, C, ai)
	a = m.M
	b = m.StepsLeft
	aj = ai
	q = bc
	w = ah
	goto q
r:
	if q == 0 {
		goto ab
	}
	i = 0
	ak = 4
	if c == i {
		l = ak
		goto b
	}
	if h == 3 {
		goto ac
	}
	if uint32(h) < 5 {
		j = i
		goto a
	}
	an = 4
	ao = h - an
	m.StepsLeft = b - 1
	bf = Fn9210(m, c+an, ao)
	a = m.M
	b = m.StepsLeft
	if bf != ao {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= 775106098 {
		goto ad
	}
	if r == 775106099 {
		goto ae
	}
	if r == 775237171 {
		goto e
	}
	if r != 775171635 {
		goto g
	}
af:
	l = 2
b:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = l
	j = 1
a:
	if j == 0 {
		v = -2
		goto c
	}
	Q = 0
	if p == Q {
		v = Q
		goto c
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = Q
	k = ap
	y = base.B2i32(0 <= ap)
	goto s
ab:
	v = -1
	goto c
e:
	l = 3
	goto b
k:
	l = 4
	goto b
g:
	if h != 6 {
		j = i
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg != 1702125932 {
		j = i
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+2)))
	if bh != 1953719668 {
		j = i
		goto a
	}
	goto k
ac:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch be - 11827 {
	case 0:
		goto ag
	case 1:
	default:
		j = i
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+1))))
	if am == 12590 {
		l = ak
		goto b
	}
	if am != 12334 {
		j = i
		goto a
	}
	goto e
ag:
	al = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+al))))
	if P == 13102 {
		l = al
		goto b
	}
	if P == 13614 {
		goto e
	}
	if P == 13358 {
		goto af
	}
	j = i
	goto a
ad:
	if r == 774909492 {
		goto e
	}
	if r == 774975028 {
		goto k
	}
	goto g
ae:
	l = 1
	goto b
t:
	aq = bi
	goto u
v:
	bj = m.G1
	ar = 0
	if base.B2i32(bj == ar)|base.B2i32(E == ar) != 0 {
		goto ah
	}
	F = h
ai:
	bm = m.G1
	if bm == 0 {
		goto aj
	}
	as = F
	goto w
ah:
	m.StepsLeft = b - 1
	bk = Fn9237(m, q, f, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		Y = f
		Z = x
		aa = k
		ab = y
		ac = h
		ad = D
		ae = 0
		goto f
	}
	F = bk
	goto ai
aj:
	if F != 0 {
		G = k
		H = y
		z = F
		goto h
	}
	v = x
	goto c
x:
	at = 1
	au = base.B2i32(k == 95)
	if k == 95 {
		G = k
		H = au
		z = at
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[113]))))
	bo = base.B2i32(av&1 == 0)
	if av&1 == 0 {
		v = x
		goto c
	}
	aw = bo
	ax = au
	ay = at
	goto y
z:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	I = bq
	goto A
B:
	m.StepsLeft = b - 1
	bs = Fn9240(m, q, f, p, I)
	a = m.M
	b = m.StepsLeft
	az = 1
	bt = m.G1
	if bt == az {
		Y = f
		Z = I
		aa = G
		ab = H
		ac = z
		ad = D
		ae = az
		goto f
	}
	R = bs
	goto C
D:
	if R != 0 {
		goto ak
	}
	aA = 1
al:
	aB = f + z
	aC = f + p
	S = base.B2i32(uint32(aC) <= uint32(aB))
	T = aB
	s = aC
	n = aA
	goto E
ak:
	aA = 2
	goto al
F:
	aD = bv
	goto G
I:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	U = base.B2i32(0 <= aG)
	o = aG
	goto J
K:
	if U != 0 {
		aH = J
		goto P
	}
	V = s - d
	goto L
M:
	m.StepsLeft = b - 1
	bz = Fn9237(m, q, d, V)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		Y = V
		Z = d
		aa = o
		ab = s
		ac = J
		ad = n
		ae = 2
		goto f
	}
	K = bz
	goto N
O:
	if K != 0 {
		L = K
		goto i
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = d
	X = bC
	goto j
Q:
	aI = 1
	if o == 95 {
		L = aI
		goto i
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[113]))))
	if bE&2 == 0 {
		t = d
		X = o
		goto j
	}
	aJ = aI
	goto R
S:
	N = d + L
	bG = base.B2i32(uint32(N) < uint32(s))
	if uint32(N) < uint32(s) {
		aE = bG
		d = N
		aF = o
		J = L
		goto H
	}
	W = N
	goto T
U:
	aK = X & 255
	switch aK - 61 {
	case 0, 2:
		goto am
	case 1:
		u = t
		A = n
		goto d
	default:
	}
	if aK != 33 {
		u = t
		A = n
		goto d
	}
am:
	aL = t + 1
	aM = 3
	goto V
W:
	aN = A
	goto X
Y:
	aO = u
	goto Z
aa:
	m.G0 = w + 16
	m.StepsLeft = b
	return v
}
func Fn9798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, a1, d, e, V int32
	var W, X, Y, a2, a3, a4, a5, a6, a7, a8, k, a9, ba, Z, aa, q int32
	var ab, bb, r, C, bc, ac, ad, ae, af, D, ag, E, ah, ai, s, aj int32
	var bd, ak, al, am, F, t, f, be, an, u, G, ao, ap, bf, aq, H int32
	var ar, as, at, bg, au, c, av, g, bh, v, bi, aw, bj, bk, ax, bl int32
	var bm, ay, l, bn, bo, n, az, bp, bq, aA, br, o, bs, w, bt, aB int32
	var I, bu, bv, bw, aC, aD, bx, aE, aF, J, aG, K, by, bz, aH, aI int32
	var bA, L, bB, bC, bD, bE, bF, N, bG, bH, bI, x, aJ, aK, bJ, bK int32
	var bL, bM, bN, bO, bP, aL, bQ, bR, O, P, p, bS, aM, bT, bU, Q int32
	var bV, aN, bW, bX, R, aO, bY, bZ, b0, b1, b2, b3, S, b4, b5, b6 int32
	var aP, b7, aQ, b8, b9, T, U, ca, y, z, A, B, cb, cc, cd, ce int32
	var cf, cg, j, ch, ci, cj int32
	h = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	d = l0
	e = l1
	V = h
	W = h
	X = h
	Y = h
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	k = h
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	F = V
	t = W
	f = Y
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	c = F
	av = h
	g = X
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	v = t
o:
	bi = m.G1
	aw = 0
	if base.B2i32(bi == aw)|base.B2i32(k == aw) != 0 {
		goto p
	}
	ax = v
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	ay = ax
s:
	l = ay
t:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto u
	}
	n = base.B2i32(l&255 != 97)
v:
	if n != 0 {
		goto w
	}
	az = 1
x:
	if az != 0 {
		goto y
	}
	J = n
	aG = l
	K = g
z:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	aH = K & 8
B:
	if aH != 0 {
		goto C
	}
	aI = 1
D:
	if aI == 0 {
		goto b
	}
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aQ = d
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
b:
	b9 = m.G1
	if b9 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 5061
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 5062
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5063
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5064
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	if T != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[114])) = c
H:
	U = c
d:
	ca = m.G1
	if ca == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d = aW
	e = aX
	V = aY
	W = aZ
	X = a1
	Y = a0
	goto g
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = B
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k = a8
	goto i
j:
	ba = m.G0
	Z = ba - 32
	m.G0 = Z
	aa = 16909852
	q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ab = 4
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bb == q&255 {
		ag = aa
		E = ab
		goto L
	}
	r = aa
	C = ab
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = bc ^ q&255*16843009
	ad = -2139062144
	if (16843008-ac|ac)&ad != ad {
		ah = r
		ai = C
		goto N
	}
	ae = 4
	af = r + ae
	D = C - ae
	if 3 < uint32(D) {
		r = af
		C = D
		goto M
	}
	ag = af
	E = D
L:
	if E == 0 {
		goto O
	}
	ah = ag
	ai = E
N:
	s = ah
	aj = ai
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if q&255 == bd {
		goto Q
	}
	ak = 1
	al = aj - ak
	if al != 0 {
		s = s + ak
		aj = al
		goto P
	}
O:
	am = 0
R:
	F = am
	t = q
	f = Z
	goto k
Q:
	am = s
	goto R
l:
	if F == 0 {
		goto S
	}
	an = 0
	m.StepsLeft = b - 1
	u = Fn9848(m, 1144)
	a = m.M
	b = m.StepsLeft
	if u == an {
		U = an
		goto d
	}
	G = 0
	base.MemoryFill(m, u, G, int32(112))
	ao = 43
	m.StepsLeft = b - 1
	ap = Fn9834(m, e, ao)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bf == ao {
		goto T
	}
	aq = G
U:
	if aq == 0 {
		goto V
	}
	ar = G
W:
	as = 101
	m.StepsLeft = b - 1
	at = Fn9834(m, e, as)
	a = m.M
	b = m.StepsLeft
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bg == as {
		goto X
	}
	au = 0
Y:
	c = u
	av = base.B2i32(au == 0)
	g = ar
	goto m
S:
	*(*int32)(unsafe.Add(a, _consts[87])) = 28
	U = 0
	goto d
T:
	aq = ap
	goto U
V:
	if t == 114 {
		goto Z
	}
	H = 4
aa:
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	ar = H
	goto W
Z:
	H = 8
	goto aa
X:
	au = at
	goto Y
n:
	if av != 0 {
		l = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	v = f + 16
	goto o
p:
	m.StepsLeft = b - 1
	bj = Fn9687(m, d, 2, v)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		y = e
		z = v
		A = g
		B = 0
		goto a
	}
	ax = bj
	goto q
r:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ay = bm
	goto s
u:
	n = e
	goto v
w:
	az = bn
	goto x
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(k == 1) != 0 {
		goto ab
	}
	o = n
ac:
	bs = m.G1
	if bs != 0 {
		goto ad
	}
	w = o & 1
ae:
	bt = m.G1
	if bt == 0 {
		goto af
	}
	I = o
ag:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(k == 2) != 0 {
		goto ah
	}
	aC = I
ai:
	aD = aC
aj:
	bx = m.G1
	if bx == 0 {
		goto ak
	}
	aF = g
al:
	J = aD
	aG = w
	K = aF
	goto z
ab:
	m.StepsLeft = b - 1
	bq = Fn9687(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	aA = 1
	br = m.G1
	if br == aA {
		y = n
		z = l
		A = g
		B = aA
		goto a
	}
	o = bq
	goto ac
ad:
	w = l
	goto ae
af:
	if w != 0 {
		aD = o
		goto aj
	}
	aB = o | 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	I = aB
	goto ag
ah:
	m.StepsLeft = b - 1
	bv = Fn9687(m, d, 4, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		y = I
		z = w
		A = g
		B = 2
		goto a
	}
	aC = bv
	goto ai
ak:
	aE = g | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = aE
	goto al
A:
	aH = J
	goto B
C:
	aI = by
	goto D
E:
	L = 0
	bB = m.G1
	if bB == 2 {
		goto am
	}
	x = d
	aJ = L
	aK = L
an:
	bJ = m.G1
	if bJ == 2 {
		goto ao
	}
	aL = L
ap:
	bQ = m.G1
	if bQ == 0 {
		goto aq
	}
	P = aJ
	p = aK
ar:
	bS = m.G1
	aM = 0
	if base.B2i32(bS == aM)|base.B2i32(aL == aM) != 0 {
		goto as
	}
	Q = x
at:
	bV = m.G1
	if bV == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b7 = m.G1
	if b7 == 1 {
		y = J
		z = aG
		A = K
		B = 3
		goto a
	}
	aQ = aP
	goto F
am:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	bH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	x = bG
	aJ = bI
	aK = bH
	goto an
av:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	aP = 0
	goto e
ao:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aL = bP
	goto ap
aq:
	bR = m.G0
	O = bR - 32
	m.G0 = O
	P = O + 8
	p = O
	goto ar
as:
	m.StepsLeft = b - 1
	bT = Fn9711(m, x, P)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto av
	}
	Q = bT
	goto at
au:
	if Q != 0 {
		R = Q
		goto c
	}
	aN = 59
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bW != 2 {
		R = aN
		goto c
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bX&36 != 0 {
		R = aN
		goto c
	}
	aO = 1
aw:
	m.G0 = p + 32
	aP = aO
	goto e
c:
	*(*int32)(unsafe.Add(a, _consts[87])) = R
	aO = 0
	goto aw
G:
	if aQ == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = c
	goto J
K:
	m.G0 = f + 32
	m.StepsLeft = b
	return U
}
