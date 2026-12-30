package p115

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p105"
	"unsafe"
)

func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cl, cm, cn, co, cp, g, cq, cr, cs, ct, cu, cv, cw, cx, d int32
	var r, aa, a6, G, ab, H, a7, cy, cz, cA, cB, cC, cD, cE, f, cF int32
	var cG, a8, ac, v, cH, ad, cI, cJ, a9, ae, ba, cK, cL, af, bb, I int32
	var ag, cM, bc, ah, cN, cO, cP, cQ, cR, bd, cS, cT, w, be, cU, cV int32
	var cW, cX, cY, cZ, c0, ai, c1, bf, J, bg, c2, K, c3, bh, c4, c5 int32
	var aj, c6, B, bi, c7, c8, ak, c9, da, bj, db, bk, dc, bl, bm, bn int32
	var dd, de, df, dg, dh, di, bo, dj, dk, dl, al, dm, am, dn, bp, bq int32
	var br, an, ao, ap, do, aq, ar, as, dp, dq, bs, bt, at, s, t, au int32
	var dr, bu, ds, av, aw, ax, bv, bw, bx, by, bz, L, ay, az, aA, aB int32
	var aC, dt, bA, bB, du, dv, dw, dx, dy, aD, dz, dA, dB, N, aE, aF int32
	var dC, dD, dE, dF, dG, dH, dI, aG, dJ, bC, dK, dL, aH, dM, bD, dN int32
	var dO, bE, bF, dP, dQ, dR, dS, dT, dU, aI, dV, dW, dX, bG, dY, dZ int32
	var C, aJ, O, D, c, P, d0, Q, d1, bH, d2, d3, d4, d5, d6, aK int32
	var d7, d8, d9, R, aL, bI, ea, eb, ec, ed, ee, ef, eg, bJ, eh, ei int32
	var aM, ej, bK, bL, ek, el, bM, em, en, eo, ep, eq, er, es, aN, et int32
	var eu, ev, bN, ew, aO, ex, bO, bP, ey, bQ, e, h, ez, bR, eA, eB int32
	var bS, aP, bT, eC, eD, S, x, eE, bU, eF, aQ, eG, eH, eI, eJ, eK int32
	var bV, eL, eM, y, bW, eN, eO, eP, eQ, eR, eS, eT, aR, eU, bX, T int32
	var bY, eV, U, eW, bZ, eX, eY, aS, eZ, E, b0, e0, e1, aT, e2, e3 int32
	var b1, e4, b2, e5, b3, b4, b5, e6, e7, e8, e9, fa, fb, b6, fc, fd int32
	var fe, aU, ff, aV, fg, b7, b8, fh, V, b9, ca, cb, z, A, fi, fj int32
	var cc, W, cd, ce, fk, fl, fm, cf, F, fn, fo, fp, X, fq, fr, fs int32
	var aW, ft, aX, aY, aZ, Y, fu, cg, fv, fw, fx, fy, fz, a0, fA, fB int32
	var fC, Z, a1, a2, fD, fE, fF, fG, fH, fI, fJ, a3, fK, ch, fL, fM int32
	var a4, fN, ci, fO, fP, cj, ck, fQ, fR, fS, fT, fU, fV, a5, fW, fX int32
	var fY, fZ, f0, i, j, k, l, n, o, p, f1, f2, f3, f4, f5, f6 int32
	var q, f7, f8, f9 int32
	u = 0
	cl = m.G1
	if cl == 2 {
		goto l
	}
	d = l0
	r = l1
	aa = l2
	a6 = u
	G = u
	ab = u
	H = u
	a7 = u
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	f = u
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	ac = a6
	v = a7
q:
	cH = m.G1
	if cH == 0 {
		goto r
	}
	I = ac
	ag = ab
s:
	cM = m.G1
	bc = 0
	if base.B2i32(cM == bc)|base.B2i32(f == bc) != 0 {
		goto t
	}
	am = ag
u:
	dn = m.G1
	if dn != 0 {
		goto v
	}
	bp = d - 1
	if bp != 0 {
		aq = d
		ar = bp
		as = am
		goto d
	}
	bq = 0
	br = 2
w:
	an = bq
	ao = am
	ap = br
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	aq = ap
	ar = an
	as = ao
d:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	bs = aq
	bt = G
A:
	at = bs
	s = ar
	t = bt
	au = as
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	bw = at
	bx = r
	by = t
	bz = H
D:
	L = bw
	ay = bx
	az = s
	aA = by
	aB = au
	aC = bz
E:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	C = L
	aJ = ay
	O = az
	D = aA
	c = aB
	P = aC
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	Q = P
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	aO = C
M:
	ex = m.G1
	if ex == 0 {
		e = aO
		h = Q
		goto e
	}
	bO = aO
	bP = Q
N:
	ey = m.G1
	if ey != 0 {
		goto O
	}
	bQ = 4598323
P:
	e = bO
	h = bQ
e:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	S = aJ
	x = O
R:
	eE = m.G1
	if S != 0 {
		goto S
	}
	bU = 1
T:
	if bU != 0 {
		goto U
	}
	b8 = D
V:
	fh = m.G1
	if fh == 0 {
		goto W
	}
	ca = S
	cb = b8
X:
	z = ca
	A = cb
Y:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto Z
	}
	cc = 2
	W = cc
	cd = base.B2i32(e == cc)
aa:
	if cd != 0 {
		goto ab
	}
	ce = 1
ac:
	if ce != 0 {
		goto ad
	}
	F = W
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	X = e
ag:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	aW = F
ai:
	ft = m.G1
	if ft == 0 {
		goto aj
	}
	aX = X
	aY = z
	aZ = aW
	Y = A
f:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f0 = m.G1
	if f0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 32
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cq
	r = cx
	aa = cr
	a6 = cs
	G = ct
	ab = cu
	H = cv
	a7 = cw
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = p
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 32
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
	f = cE
	goto o
p:
	cG = m.G0
	a8 = cG - 16
	m.G0 = a8
	ac = base.B2i32(d <= 0)
	v = a8
	goto q
r:
	if ac == 0 {
		goto an
	}
	af = 0
	if d < af {
		L = d
		ay = r
		az = af
		aA = G
		aB = ab
		aC = H
		goto E
	}
	bb = 2
	an = af
	ao = bb
	ap = bb
	goto x
ao:
	I = cI
	ag = ad
	goto s
an:
	ad = 2
	cI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ad)%32)+r-4)))
	cJ = m.G0
	a9 = 16
	ae = cJ - a9
	m.G0 = ae
	m.StepsLeft = b - 1
	ba = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10785(m, cK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + a9
	if cL != 0 {
		goto ao
	}
	aq = d
	ar = d
	as = ad
	goto d
t:
	ah = 0
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	w = I
	be = ah
aq:
	cU = m.G1
	if cU == 2 {
		goto ar
	}
	ai = ah
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	J = be
	bg = ah
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	K = J
aw:
	c3 = m.G1
	bh = 0
	if base.B2i32(c3 == bh)|base.B2i32(ai == bh) != 0 {
		goto ax
	}
	aj = w
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	B = aj
	bi = K
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	ak = bi
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ai == 1) != 0 {
		goto aD
	}
	bk = B
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dm = m.G1
	if dm == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ag
		o = H
		p = 0
		goto a
	}
	am = al
	goto u
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	w = cS
	be = cT
	goto aq
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	al = 0
	goto b
ar:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ai = c0
	goto as
at:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bf
	bg = bf & 32768
	goto au
av:
	if bg != 0 {
		B = w
		bi = J
		goto aA
	}
	K = int32(uint32(J)>>16) & 15
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn5961(m, w, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bl = w
		bm = K
		bn = 0
		goto g
	}
	aj = c4
	goto ay
az:
	al = aj
	goto b
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ak = c8
	goto aC
aD:
	m.StepsLeft = b - 1
	da = Fn5961(m, B, ak)
	a = m.M
	b = m.StepsLeft
	bj = 1
	db = m.G1
	if db == bj {
		bl = B
		bm = ak
		bn = bj
		goto g
	}
	bk = da
	goto aE
aF:
	al = bk
	goto b
v:
	bq = I
	br = d
	goto w
y:
	at = ap
	s = an
	t = 0
	au = ao
	goto B
z:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = dq
	bt = 1
	goto A
C:
	if uint32(s) <= uint32(t) {
		goto aG
	}
	bu = t << 2
	ds = *(*int32)(unsafe.Add(a, uint32(bu+r)))
	av = t + 1
	aw = bu
	ax = ds
aH:
	bv = base.B2i32(av == s)
	if av == s {
		C = at
		aJ = bv
		O = s
		D = aw
		c = au
		P = ax
		goto I
	}
	bw = s
	bx = bv
	by = aw
	bz = ax
	goto D
aG:
	av = t
	aw = t
	ax = 2
	goto aH
F:
	bA = 0
	bB = 2
	du = m.G1
	if du == bB {
		goto aI
	}
	N = L
	aE = bA
	aF = bB
aJ:
	dC = m.G1
	if dC == 2 {
		goto aK
	}
	aG = bA
aL:
	dJ = m.G1
	bC = 0
	if base.B2i32(dJ == bC)|base.B2i32(aG == bC) != 0 {
		goto aM
	}
	aH = N
aN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aG == 1) != 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
aR:
	bG = 1
	dY = m.G1
	if dY == bG {
		i = L
		j = ay
		k = az
		l = aA
		n = aB
		o = aC
		p = bG
		goto a
	}
	goto G
aI:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	dA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	N = dz
	aE = dA
	aF = dB
	goto aJ
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	goto aR
aK:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aG = dI
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn10805(m, N, aE, aF)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bE = N
		bF = 0
		goto h
	}
	aH = dK
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5215(m, aH)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dN = m.G1
	if dN == bD {
		bE = aH
		bF = bD
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch O {
	case 0:
	case 1:
		bO = C
		bP = P
		goto N
	default:
		e = C
		h = P
		goto e
	}
	Q = 4598323
	goto K
L:
	bH = 0
	d2 = m.G1
	if d2 == 2 {
		goto aS
	}
	R = 25340011
	aL = 11
	bI = bH
aT:
	ea = m.G1
	if ea == 2 {
		goto aU
	}
	bJ = bH
aV:
	eh = m.G1
	if eh == 0 {
		goto aW
	}
	aM = bI
aX:
	ej = m.G1
	bK = 0
	if base.B2i32(ej == bK)|base.B2i32(bJ == bK) != 0 {
		goto aY
	}
	bM = R
aZ:
	em = m.G1
	if em == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	if ew == 1 {
		i = C
		j = aJ
		k = O
		l = D
		n = c
		o = Q
		p = 2
		goto a
	}
	aO = bN
	goto M
aS:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	R = d7
	aL = d8
	bI = d9
	goto aT
a1:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bL
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bN = 0
	goto i
aU:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bJ = eg
	goto aV
aW:
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ei
	goto aX
aY:
	bL = 0
	m.StepsLeft = b - 1
	ek = Fn9509(m, aM, R, aL, bL)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a1
	}
	bM = ek
	goto aZ
a0:
	bN = bM
	goto i
O:
	bQ = bP
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto a2
	}
	bR = 4
a3:
	eA = *(*int32)(unsafe.Add(a, uint32(bR+v+4)))
	eB = m.G0
	bS = 16
	aP = eB - bS
	m.G0 = aP
	m.StepsLeft = b - 1
	bT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10785(m, eC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + bS
	S = base.B2i32(eD == 0)
	x = eA
	goto R
a2:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	bR = 8
	goto a3
S:
	bU = eE
	goto T
U:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	aV = D
a5:
	fg = m.G1
	if fg == 0 {
		goto a6
	}
	b8 = aV
	goto V
a4:
	aQ = 0
	eG = m.G1
	if eG == 2 {
		goto a7
	}
	y = x
	bW = aQ
a8:
	eN = m.G1
	if eN == 2 {
		goto a9
	}
	aR = aQ
ba:
	eU = m.G1
	if eU == 0 {
		goto bb
	}
	T = bW
	bY = aQ
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	U = T
be:
	eW = m.G1
	bZ = 0
	if base.B2i32(eW == bZ)|base.B2i32(aR == bZ) != 0 {
		goto bf
	}
	aS = y
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	E = aS
	b0 = U
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	aT = b0
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aR == 1) != 0 {
		goto bl
	}
	b2 = E
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ff = m.G1
	if ff == 1 {
		i = e
		j = S
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aV = aU
	goto a5
a7:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bV)))
	eM = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	y = eL
	bW = eM
	goto a8
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b5
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	aU = 0
	goto c
a9:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aR = eT
	goto ba
bb:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	T = bX
	bY = bX & 32768
	goto bc
bd:
	if bY != 0 {
		E = y
		b0 = T
		goto bi
	}
	U = int32(uint32(T)>>16) & 15
	goto be
bf:
	m.StepsLeft = b - 1
	eX = Fn5961(m, y, U)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b3 = y
		b4 = U
		b5 = 0
		goto j
	}
	aS = eX
	goto bg
bh:
	aU = aS
	goto c
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aT = e1
	goto bk
bl:
	m.StepsLeft = b - 1
	e3 = Fn5961(m, E, aT)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	e4 = m.G1
	if e4 == b1 {
		b3 = E
		b4 = aT
		b5 = b1
		goto j
	}
	b2 = e3
	goto bm
bn:
	aU = b2
	goto c
a6:
	b7 = base.B2i32(c != 2)
	if c != 2 {
		z = b7
		A = aV
		goto Y
	}
	aX = e
	aY = b7
	aZ = x
	Y = 0
	goto f
W:
	V = 2
	b9 = base.B2i32(c != V)
	if c != V {
		aX = e
		aY = b9
		aZ = x
		Y = V
		goto f
	}
	ca = b9
	cb = V
	goto X
Z:
	W = x
	cd = z
	goto aa
ab:
	ce = fi
	goto ac
ad:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 4) != 0 {
		goto bo
	}
	cf = W
bp:
	F = cf
	goto ae
bo:
	m.StepsLeft = b - 1
	fl = Fn475(m, e, A)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = e
		j = z
		k = W
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	cf = fl
	goto bp
af:
	m.StepsLeft = b - 1
	fo = Fn569(m, F)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	X = fo
	goto ag
ah:
	m.StepsLeft = b - 1
	fr = Fn474(m, aa, X, h)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = X
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aW = fr
	goto ai
aj:
	m.G0 = v + 16
	m.StepsLeft = b
	return aW
ak:
	cg = 1
	fv = m.G1
	if fv == 2 {
		goto bq
	}
	Z = Y
	a1 = cg
	a2 = cg
br:
	fD = m.G1
	if fD == 2 {
		goto bs
	}
	a3 = 0
bt:
	fK = m.G1
	ch = 0
	if base.B2i32(fK == ch)|base.B2i32(a3 == ch) != 0 {
		goto bu
	}
	a4 = Z
bv:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(a3 == 1) != 0 {
		goto bw
	}
bx:
	fP = m.G1
	if fP == 0 {
		goto by
	}
bz:
	fZ = m.G1
	if fZ == 1 {
		i = aX
		j = aY
		k = aZ
		l = Y
		n = c
		o = h
		p = 7
		goto a
	}
	goto al
bq:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	fB = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	Z = fA
	a1 = fB
	a2 = fC
	goto br
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ck
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto bz
bs:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a3 = fJ
	goto bt
bu:
	m.StepsLeft = b - 1
	fL = Fn10805(m, Z, a1, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		cj = Z
		ck = 0
		goto k
	}
	a4 = fL
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5215(m, a4)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fO = m.G1
	if fO == ci {
		cj = a4
		ck = ci
		goto k
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cl, cm, cn, co, cp, g, cq, cr, cs, ct, cu, cv, cw, cx, d int32
	var r, aa, a6, G, ab, H, a7, cy, cz, cA, cB, cC, cD, cE, f, cF int32
	var cG, a8, ac, v, cH, ad, cI, cJ, a9, ae, ba, cK, cL, af, bb, I int32
	var ag, cM, bc, ah, cN, cO, cP, cQ, cR, bd, cS, cT, w, be, cU, cV int32
	var cW, cX, cY, cZ, c0, ai, c1, bf, J, bg, c2, K, c3, bh, c4, c5 int32
	var aj, c6, B, bi, c7, c8, ak, c9, da, bj, db, bk, dc, bl, bm, bn int32
	var dd, de, df, dg, dh, di, bo, dj, dk, dl, al, dm, am, dn, bp, bq int32
	var br, an, ao, ap, do, aq, ar, as, dp, dq, bs, bt, at, s, t, au int32
	var dr, bu, ds, av, aw, ax, bv, bw, bx, by, bz, L, ay, az, aA, aB int32
	var aC, dt, bA, bB, du, dv, dw, dx, dy, aD, dz, dA, dB, N, aE, aF int32
	var dC, dD, dE, dF, dG, dH, dI, aG, dJ, bC, dK, dL, aH, dM, bD, dN int32
	var dO, bE, bF, dP, dQ, dR, dS, dT, dU, aI, dV, dW, dX, bG, dY, dZ int32
	var C, aJ, O, D, c, P, d0, Q, d1, bH, d2, d3, d4, d5, d6, aK int32
	var d7, d8, d9, R, aL, bI, ea, eb, ec, ed, ee, ef, eg, bJ, eh, ei int32
	var aM, ej, bK, bL, ek, el, bM, em, en, eo, ep, eq, er, es, aN, et int32
	var eu, ev, bN, ew, aO, ex, bO, bP, ey, bQ, e, h, ez, bR, eA, eB int32
	var bS, aP, bT, eC, eD, S, x, eE, bU, eF, aQ, eG, eH, eI, eJ, eK int32
	var bV, eL, eM, y, bW, eN, eO, eP, eQ, eR, eS, eT, aR, eU, bX, T int32
	var bY, eV, U, eW, bZ, eX, eY, aS, eZ, E, b0, e0, e1, aT, e2, e3 int32
	var b1, e4, b2, e5, b3, b4, b5, e6, e7, e8, e9, fa, fb, b6, fc, fd int32
	var fe, aU, ff, aV, fg, b7, b8, fh, V, b9, ca, cb, z, A, fi, fj int32
	var cc, W, cd, ce, fk, fl, fm, cf, F, fn, fo, fp, X, fq, fr, fs int32
	var aW, ft, aX, aY, aZ, Y, fu, cg, fv, fw, fx, fy, fz, a0, fA, fB int32
	var fC, Z, a1, a2, fD, fE, fF, fG, fH, fI, fJ, a3, fK, ch, fL, fM int32
	var a4, fN, ci, fO, fP, cj, ck, fQ, fR, fS, fT, fU, fV, a5, fW, fX int32
	var fY, fZ, f0, i, j, k, l, n, o, p, f1, f2, f3, f4, f5, f6 int32
	var q, f7, f8, f9 int32
	u = 0
	cl = m.G1
	if cl == 2 {
		goto l
	}
	d = l0
	r = l1
	aa = l2
	a6 = u
	G = u
	ab = u
	H = u
	a7 = u
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	f = u
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	ac = a6
	v = a7
q:
	cH = m.G1
	if cH == 0 {
		goto r
	}
	I = ac
	ag = ab
s:
	cM = m.G1
	bc = 0
	if base.B2i32(cM == bc)|base.B2i32(f == bc) != 0 {
		goto t
	}
	am = ag
u:
	dn = m.G1
	if dn != 0 {
		goto v
	}
	bp = d - 1
	if bp != 0 {
		aq = d
		ar = bp
		as = am
		goto d
	}
	bq = 0
	br = 2
w:
	an = bq
	ao = am
	ap = br
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	aq = ap
	ar = an
	as = ao
d:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	bs = aq
	bt = G
A:
	at = bs
	s = ar
	t = bt
	au = as
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	bw = at
	bx = r
	by = t
	bz = H
D:
	L = bw
	ay = bx
	az = s
	aA = by
	aB = au
	aC = bz
E:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	C = L
	aJ = ay
	O = az
	D = aA
	c = aB
	P = aC
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	Q = P
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	aO = C
M:
	ex = m.G1
	if ex == 0 {
		e = aO
		h = Q
		goto e
	}
	bO = aO
	bP = Q
N:
	ey = m.G1
	if ey != 0 {
		goto O
	}
	bQ = 4598323
P:
	e = bO
	h = bQ
e:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	S = aJ
	x = O
R:
	eE = m.G1
	if S != 0 {
		goto S
	}
	bU = 1
T:
	if bU != 0 {
		goto U
	}
	b8 = D
V:
	fh = m.G1
	if fh == 0 {
		goto W
	}
	ca = S
	cb = b8
X:
	z = ca
	A = cb
Y:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto Z
	}
	cc = 2
	W = cc
	cd = base.B2i32(e == cc)
aa:
	if cd != 0 {
		goto ab
	}
	ce = 1
ac:
	if ce != 0 {
		goto ad
	}
	F = W
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	X = e
ag:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	aW = F
ai:
	ft = m.G1
	if ft == 0 {
		goto aj
	}
	aX = X
	aY = z
	aZ = aW
	Y = A
f:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f0 = m.G1
	if f0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 32
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cq
	r = cx
	aa = cr
	a6 = cs
	G = ct
	ab = cu
	H = cv
	a7 = cw
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = p
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 32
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
	f = cE
	goto o
p:
	cG = m.G0
	a8 = cG - 16
	m.G0 = a8
	ac = base.B2i32(d <= 0)
	v = a8
	goto q
r:
	if ac == 0 {
		goto an
	}
	af = 0
	if d < af {
		L = d
		ay = r
		az = af
		aA = G
		aB = ab
		aC = H
		goto E
	}
	bb = 2
	an = af
	ao = bb
	ap = bb
	goto x
ao:
	I = cI
	ag = ad
	goto s
an:
	ad = 2
	cI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ad)%32)+r-4)))
	cJ = m.G0
	a9 = 16
	ae = cJ - a9
	m.G0 = ae
	m.StepsLeft = b - 1
	ba = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10785(m, cK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + a9
	if cL != 0 {
		goto ao
	}
	aq = d
	ar = d
	as = ad
	goto d
t:
	ah = 0
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	w = I
	be = ah
aq:
	cU = m.G1
	if cU == 2 {
		goto ar
	}
	ai = ah
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	J = be
	bg = ah
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	K = J
aw:
	c3 = m.G1
	bh = 0
	if base.B2i32(c3 == bh)|base.B2i32(ai == bh) != 0 {
		goto ax
	}
	aj = w
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	B = aj
	bi = K
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	ak = bi
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ai == 1) != 0 {
		goto aD
	}
	bk = B
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dm = m.G1
	if dm == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ag
		o = H
		p = 0
		goto a
	}
	am = al
	goto u
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	w = cS
	be = cT
	goto aq
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	al = 0
	goto b
ar:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ai = c0
	goto as
at:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bf
	bg = bf & 32768
	goto au
av:
	if bg != 0 {
		B = w
		bi = J
		goto aA
	}
	K = int32(uint32(J)>>16) & 15
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn5961(m, w, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bl = w
		bm = K
		bn = 0
		goto g
	}
	aj = c4
	goto ay
az:
	al = aj
	goto b
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ak = c8
	goto aC
aD:
	m.StepsLeft = b - 1
	da = Fn5961(m, B, ak)
	a = m.M
	b = m.StepsLeft
	bj = 1
	db = m.G1
	if db == bj {
		bl = B
		bm = ak
		bn = bj
		goto g
	}
	bk = da
	goto aE
aF:
	al = bk
	goto b
v:
	bq = I
	br = d
	goto w
y:
	at = ap
	s = an
	t = 0
	au = ao
	goto B
z:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = dq
	bt = 1
	goto A
C:
	if uint32(s) <= uint32(t) {
		goto aG
	}
	bu = t << 2
	ds = *(*int32)(unsafe.Add(a, uint32(bu+r)))
	av = t + 1
	aw = bu
	ax = ds
aH:
	bv = base.B2i32(av == s)
	if av == s {
		C = at
		aJ = bv
		O = s
		D = aw
		c = au
		P = ax
		goto I
	}
	bw = s
	bx = bv
	by = aw
	bz = ax
	goto D
aG:
	av = t
	aw = t
	ax = 2
	goto aH
F:
	bA = 0
	bB = 2
	du = m.G1
	if du == bB {
		goto aI
	}
	N = L
	aE = bA
	aF = bB
aJ:
	dC = m.G1
	if dC == 2 {
		goto aK
	}
	aG = bA
aL:
	dJ = m.G1
	bC = 0
	if base.B2i32(dJ == bC)|base.B2i32(aG == bC) != 0 {
		goto aM
	}
	aH = N
aN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aG == 1) != 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
aR:
	bG = 1
	dY = m.G1
	if dY == bG {
		i = L
		j = ay
		k = az
		l = aA
		n = aB
		o = aC
		p = bG
		goto a
	}
	goto G
aI:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	dA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	N = dz
	aE = dA
	aF = dB
	goto aJ
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	goto aR
aK:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aG = dI
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn10805(m, N, aE, aF)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bE = N
		bF = 0
		goto h
	}
	aH = dK
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5215(m, aH)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dN = m.G1
	if dN == bD {
		bE = aH
		bF = bD
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch O {
	case 0:
	case 1:
		bO = C
		bP = P
		goto N
	default:
		e = C
		h = P
		goto e
	}
	Q = 4598323
	goto K
L:
	bH = 0
	d2 = m.G1
	if d2 == 2 {
		goto aS
	}
	R = 25341272
	aL = 26
	bI = bH
aT:
	ea = m.G1
	if ea == 2 {
		goto aU
	}
	bJ = bH
aV:
	eh = m.G1
	if eh == 0 {
		goto aW
	}
	aM = bI
aX:
	ej = m.G1
	bK = 0
	if base.B2i32(ej == bK)|base.B2i32(bJ == bK) != 0 {
		goto aY
	}
	bM = R
aZ:
	em = m.G1
	if em == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	if ew == 1 {
		i = C
		j = aJ
		k = O
		l = D
		n = c
		o = Q
		p = 2
		goto a
	}
	aO = bN
	goto M
aS:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	R = d7
	aL = d8
	bI = d9
	goto aT
a1:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bL
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bN = 0
	goto i
aU:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bJ = eg
	goto aV
aW:
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ei
	goto aX
aY:
	bL = 0
	m.StepsLeft = b - 1
	ek = Fn9509(m, aM, R, aL, bL)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a1
	}
	bM = ek
	goto aZ
a0:
	bN = bM
	goto i
O:
	bQ = bP
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto a2
	}
	bR = 4
a3:
	eA = *(*int32)(unsafe.Add(a, uint32(bR+v+4)))
	eB = m.G0
	bS = 16
	aP = eB - bS
	m.G0 = aP
	m.StepsLeft = b - 1
	bT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10785(m, eC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + bS
	S = base.B2i32(eD == 0)
	x = eA
	goto R
a2:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	bR = 8
	goto a3
S:
	bU = eE
	goto T
U:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	aV = D
a5:
	fg = m.G1
	if fg == 0 {
		goto a6
	}
	b8 = aV
	goto V
a4:
	aQ = 0
	eG = m.G1
	if eG == 2 {
		goto a7
	}
	y = x
	bW = aQ
a8:
	eN = m.G1
	if eN == 2 {
		goto a9
	}
	aR = aQ
ba:
	eU = m.G1
	if eU == 0 {
		goto bb
	}
	T = bW
	bY = aQ
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	U = T
be:
	eW = m.G1
	bZ = 0
	if base.B2i32(eW == bZ)|base.B2i32(aR == bZ) != 0 {
		goto bf
	}
	aS = y
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	E = aS
	b0 = U
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	aT = b0
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aR == 1) != 0 {
		goto bl
	}
	b2 = E
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ff = m.G1
	if ff == 1 {
		i = e
		j = S
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aV = aU
	goto a5
a7:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bV)))
	eM = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	y = eL
	bW = eM
	goto a8
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b5
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	aU = 0
	goto c
a9:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aR = eT
	goto ba
bb:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	T = bX
	bY = bX & 32768
	goto bc
bd:
	if bY != 0 {
		E = y
		b0 = T
		goto bi
	}
	U = int32(uint32(T)>>16) & 15
	goto be
bf:
	m.StepsLeft = b - 1
	eX = Fn5961(m, y, U)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b3 = y
		b4 = U
		b5 = 0
		goto j
	}
	aS = eX
	goto bg
bh:
	aU = aS
	goto c
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aT = e1
	goto bk
bl:
	m.StepsLeft = b - 1
	e3 = Fn5961(m, E, aT)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	e4 = m.G1
	if e4 == b1 {
		b3 = E
		b4 = aT
		b5 = b1
		goto j
	}
	b2 = e3
	goto bm
bn:
	aU = b2
	goto c
a6:
	b7 = base.B2i32(c != 2)
	if c != 2 {
		z = b7
		A = aV
		goto Y
	}
	aX = e
	aY = b7
	aZ = x
	Y = 0
	goto f
W:
	V = 2
	b9 = base.B2i32(c != V)
	if c != V {
		aX = e
		aY = b9
		aZ = x
		Y = V
		goto f
	}
	ca = b9
	cb = V
	goto X
Z:
	W = x
	cd = z
	goto aa
ab:
	ce = fi
	goto ac
ad:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 4) != 0 {
		goto bo
	}
	cf = W
bp:
	F = cf
	goto ae
bo:
	m.StepsLeft = b - 1
	fl = Fn475(m, e, A)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = e
		j = z
		k = W
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	cf = fl
	goto bp
af:
	m.StepsLeft = b - 1
	fo = Fn572(m, F)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	X = fo
	goto ag
ah:
	m.StepsLeft = b - 1
	fr = Fn474(m, aa, X, h)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = X
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aW = fr
	goto ai
aj:
	m.G0 = v + 16
	m.StepsLeft = b
	return aW
ak:
	cg = 1
	fv = m.G1
	if fv == 2 {
		goto bq
	}
	Z = Y
	a1 = cg
	a2 = cg
br:
	fD = m.G1
	if fD == 2 {
		goto bs
	}
	a3 = 0
bt:
	fK = m.G1
	ch = 0
	if base.B2i32(fK == ch)|base.B2i32(a3 == ch) != 0 {
		goto bu
	}
	a4 = Z
bv:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(a3 == 1) != 0 {
		goto bw
	}
bx:
	fP = m.G1
	if fP == 0 {
		goto by
	}
bz:
	fZ = m.G1
	if fZ == 1 {
		i = aX
		j = aY
		k = aZ
		l = Y
		n = c
		o = h
		p = 7
		goto a
	}
	goto al
bq:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	fB = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	Z = fA
	a1 = fB
	a2 = fC
	goto br
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ck
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto bz
bs:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a3 = fJ
	goto bt
bu:
	m.StepsLeft = b - 1
	fL = Fn10805(m, Z, a1, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		cj = Z
		ck = 0
		goto k
	}
	a4 = fL
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5215(m, a4)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fO = m.G1
	if fO == ci {
		cj = a4
		ck = ci
		goto k
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cl, cm, cn, co, cp, g, cq, cr, cs, ct, cu, cv, cw, cx, d int32
	var r, aa, a6, G, ab, H, a7, cy, cz, cA, cB, cC, cD, cE, f, cF int32
	var cG, a8, ac, v, cH, ad, cI, cJ, a9, ae, ba, cK, cL, af, bb, I int32
	var ag, cM, bc, ah, cN, cO, cP, cQ, cR, bd, cS, cT, w, be, cU, cV int32
	var cW, cX, cY, cZ, c0, ai, c1, bf, J, bg, c2, K, c3, bh, c4, c5 int32
	var aj, c6, B, bi, c7, c8, ak, c9, da, bj, db, bk, dc, bl, bm, bn int32
	var dd, de, df, dg, dh, di, bo, dj, dk, dl, al, dm, am, dn, bp, bq int32
	var br, an, ao, ap, do, aq, ar, as, dp, dq, bs, bt, at, s, t, au int32
	var dr, bu, ds, av, aw, ax, bv, bw, bx, by, bz, L, ay, az, aA, aB int32
	var aC, dt, bA, bB, du, dv, dw, dx, dy, aD, dz, dA, dB, N, aE, aF int32
	var dC, dD, dE, dF, dG, dH, dI, aG, dJ, bC, dK, dL, aH, dM, bD, dN int32
	var dO, bE, bF, dP, dQ, dR, dS, dT, dU, aI, dV, dW, dX, bG, dY, dZ int32
	var C, aJ, O, D, c, P, d0, Q, d1, bH, d2, d3, d4, d5, d6, aK int32
	var d7, d8, d9, R, aL, bI, ea, eb, ec, ed, ee, ef, eg, bJ, eh, ei int32
	var aM, ej, bK, bL, ek, el, bM, em, en, eo, ep, eq, er, es, aN, et int32
	var eu, ev, bN, ew, aO, ex, bO, bP, ey, bQ, e, h, ez, bR, eA, eB int32
	var bS, aP, bT, eC, eD, S, x, eE, bU, eF, aQ, eG, eH, eI, eJ, eK int32
	var bV, eL, eM, y, bW, eN, eO, eP, eQ, eR, eS, eT, aR, eU, bX, T int32
	var bY, eV, U, eW, bZ, eX, eY, aS, eZ, E, b0, e0, e1, aT, e2, e3 int32
	var b1, e4, b2, e5, b3, b4, b5, e6, e7, e8, e9, fa, fb, b6, fc, fd int32
	var fe, aU, ff, aV, fg, b7, b8, fh, V, b9, ca, cb, z, A, fi, fj int32
	var cc, W, cd, ce, fk, fl, fm, cf, F, fn, fo, fp, X, fq, fr, fs int32
	var aW, ft, aX, aY, aZ, Y, fu, cg, fv, fw, fx, fy, fz, a0, fA, fB int32
	var fC, Z, a1, a2, fD, fE, fF, fG, fH, fI, fJ, a3, fK, ch, fL, fM int32
	var a4, fN, ci, fO, fP, cj, ck, fQ, fR, fS, fT, fU, fV, a5, fW, fX int32
	var fY, fZ, f0, i, j, k, l, n, o, p, f1, f2, f3, f4, f5, f6 int32
	var q, f7, f8, f9 int32
	u = 0
	cl = m.G1
	if cl == 2 {
		goto l
	}
	d = l0
	r = l1
	aa = l2
	a6 = u
	G = u
	ab = u
	H = u
	a7 = u
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	f = u
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	ac = a6
	v = a7
q:
	cH = m.G1
	if cH == 0 {
		goto r
	}
	I = ac
	ag = ab
s:
	cM = m.G1
	bc = 0
	if base.B2i32(cM == bc)|base.B2i32(f == bc) != 0 {
		goto t
	}
	am = ag
u:
	dn = m.G1
	if dn != 0 {
		goto v
	}
	bp = d - 1
	if bp != 0 {
		aq = d
		ar = bp
		as = am
		goto d
	}
	bq = 0
	br = 2
w:
	an = bq
	ao = am
	ap = br
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	aq = ap
	ar = an
	as = ao
d:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	bs = aq
	bt = G
A:
	at = bs
	s = ar
	t = bt
	au = as
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	bw = at
	bx = r
	by = t
	bz = H
D:
	L = bw
	ay = bx
	az = s
	aA = by
	aB = au
	aC = bz
E:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	C = L
	aJ = ay
	O = az
	D = aA
	c = aB
	P = aC
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	Q = P
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	aO = C
M:
	ex = m.G1
	if ex == 0 {
		e = aO
		h = Q
		goto e
	}
	bO = aO
	bP = Q
N:
	ey = m.G1
	if ey != 0 {
		goto O
	}
	bQ = 4598323
P:
	e = bO
	h = bQ
e:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	S = aJ
	x = O
R:
	eE = m.G1
	if S != 0 {
		goto S
	}
	bU = 1
T:
	if bU != 0 {
		goto U
	}
	b8 = D
V:
	fh = m.G1
	if fh == 0 {
		goto W
	}
	ca = S
	cb = b8
X:
	z = ca
	A = cb
Y:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto Z
	}
	cc = 2
	W = cc
	cd = base.B2i32(e == cc)
aa:
	if cd != 0 {
		goto ab
	}
	ce = 1
ac:
	if ce != 0 {
		goto ad
	}
	F = W
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	X = e
ag:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	aW = F
ai:
	ft = m.G1
	if ft == 0 {
		goto aj
	}
	aX = X
	aY = z
	aZ = aW
	Y = A
f:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f0 = m.G1
	if f0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 32
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cq
	r = cx
	aa = cr
	a6 = cs
	G = ct
	ab = cu
	H = cv
	a7 = cw
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = p
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 32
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
	f = cE
	goto o
p:
	cG = m.G0
	a8 = cG - 16
	m.G0 = a8
	ac = base.B2i32(d <= 0)
	v = a8
	goto q
r:
	if ac == 0 {
		goto an
	}
	af = 0
	if d < af {
		L = d
		ay = r
		az = af
		aA = G
		aB = ab
		aC = H
		goto E
	}
	bb = 2
	an = af
	ao = bb
	ap = bb
	goto x
ao:
	I = cI
	ag = ad
	goto s
an:
	ad = 2
	cI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ad)%32)+r-4)))
	cJ = m.G0
	a9 = 16
	ae = cJ - a9
	m.G0 = ae
	m.StepsLeft = b - 1
	ba = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10785(m, cK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + a9
	if cL != 0 {
		goto ao
	}
	aq = d
	ar = d
	as = ad
	goto d
t:
	ah = 0
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	w = I
	be = ah
aq:
	cU = m.G1
	if cU == 2 {
		goto ar
	}
	ai = ah
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	J = be
	bg = ah
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	K = J
aw:
	c3 = m.G1
	bh = 0
	if base.B2i32(c3 == bh)|base.B2i32(ai == bh) != 0 {
		goto ax
	}
	aj = w
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	B = aj
	bi = K
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	ak = bi
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ai == 1) != 0 {
		goto aD
	}
	bk = B
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dm = m.G1
	if dm == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ag
		o = H
		p = 0
		goto a
	}
	am = al
	goto u
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	w = cS
	be = cT
	goto aq
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	al = 0
	goto b
ar:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ai = c0
	goto as
at:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bf
	bg = bf & 32768
	goto au
av:
	if bg != 0 {
		B = w
		bi = J
		goto aA
	}
	K = int32(uint32(J)>>16) & 15
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn5961(m, w, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bl = w
		bm = K
		bn = 0
		goto g
	}
	aj = c4
	goto ay
az:
	al = aj
	goto b
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ak = c8
	goto aC
aD:
	m.StepsLeft = b - 1
	da = Fn5961(m, B, ak)
	a = m.M
	b = m.StepsLeft
	bj = 1
	db = m.G1
	if db == bj {
		bl = B
		bm = ak
		bn = bj
		goto g
	}
	bk = da
	goto aE
aF:
	al = bk
	goto b
v:
	bq = I
	br = d
	goto w
y:
	at = ap
	s = an
	t = 0
	au = ao
	goto B
z:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = dq
	bt = 1
	goto A
C:
	if uint32(s) <= uint32(t) {
		goto aG
	}
	bu = t << 2
	ds = *(*int32)(unsafe.Add(a, uint32(bu+r)))
	av = t + 1
	aw = bu
	ax = ds
aH:
	bv = base.B2i32(av == s)
	if av == s {
		C = at
		aJ = bv
		O = s
		D = aw
		c = au
		P = ax
		goto I
	}
	bw = s
	bx = bv
	by = aw
	bz = ax
	goto D
aG:
	av = t
	aw = t
	ax = 2
	goto aH
F:
	bA = 0
	bB = 2
	du = m.G1
	if du == bB {
		goto aI
	}
	N = L
	aE = bA
	aF = bB
aJ:
	dC = m.G1
	if dC == 2 {
		goto aK
	}
	aG = bA
aL:
	dJ = m.G1
	bC = 0
	if base.B2i32(dJ == bC)|base.B2i32(aG == bC) != 0 {
		goto aM
	}
	aH = N
aN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aG == 1) != 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
aR:
	bG = 1
	dY = m.G1
	if dY == bG {
		i = L
		j = ay
		k = az
		l = aA
		n = aB
		o = aC
		p = bG
		goto a
	}
	goto G
aI:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	dA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	N = dz
	aE = dA
	aF = dB
	goto aJ
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	goto aR
aK:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aG = dI
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn10805(m, N, aE, aF)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bE = N
		bF = 0
		goto h
	}
	aH = dK
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5215(m, aH)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dN = m.G1
	if dN == bD {
		bE = aH
		bF = bD
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch O {
	case 0:
	case 1:
		bO = C
		bP = P
		goto N
	default:
		e = C
		h = P
		goto e
	}
	Q = 4598323
	goto K
L:
	bH = 0
	d2 = m.G1
	if d2 == 2 {
		goto aS
	}
	R = 25340011
	aL = 11
	bI = bH
aT:
	ea = m.G1
	if ea == 2 {
		goto aU
	}
	bJ = bH
aV:
	eh = m.G1
	if eh == 0 {
		goto aW
	}
	aM = bI
aX:
	ej = m.G1
	bK = 0
	if base.B2i32(ej == bK)|base.B2i32(bJ == bK) != 0 {
		goto aY
	}
	bM = R
aZ:
	em = m.G1
	if em == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	if ew == 1 {
		i = C
		j = aJ
		k = O
		l = D
		n = c
		o = Q
		p = 2
		goto a
	}
	aO = bN
	goto M
aS:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	R = d7
	aL = d8
	bI = d9
	goto aT
a1:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bL
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bN = 0
	goto i
aU:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bJ = eg
	goto aV
aW:
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ei
	goto aX
aY:
	bL = 0
	m.StepsLeft = b - 1
	ek = Fn9509(m, aM, R, aL, bL)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a1
	}
	bM = ek
	goto aZ
a0:
	bN = bM
	goto i
O:
	bQ = bP
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto a2
	}
	bR = 4
a3:
	eA = *(*int32)(unsafe.Add(a, uint32(bR+v+4)))
	eB = m.G0
	bS = 16
	aP = eB - bS
	m.G0 = aP
	m.StepsLeft = b - 1
	bT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10785(m, eC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + bS
	S = base.B2i32(eD == 0)
	x = eA
	goto R
a2:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	bR = 8
	goto a3
S:
	bU = eE
	goto T
U:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	aV = D
a5:
	fg = m.G1
	if fg == 0 {
		goto a6
	}
	b8 = aV
	goto V
a4:
	aQ = 0
	eG = m.G1
	if eG == 2 {
		goto a7
	}
	y = x
	bW = aQ
a8:
	eN = m.G1
	if eN == 2 {
		goto a9
	}
	aR = aQ
ba:
	eU = m.G1
	if eU == 0 {
		goto bb
	}
	T = bW
	bY = aQ
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	U = T
be:
	eW = m.G1
	bZ = 0
	if base.B2i32(eW == bZ)|base.B2i32(aR == bZ) != 0 {
		goto bf
	}
	aS = y
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	E = aS
	b0 = U
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	aT = b0
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aR == 1) != 0 {
		goto bl
	}
	b2 = E
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ff = m.G1
	if ff == 1 {
		i = e
		j = S
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aV = aU
	goto a5
a7:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bV)))
	eM = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	y = eL
	bW = eM
	goto a8
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b5
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	aU = 0
	goto c
a9:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aR = eT
	goto ba
bb:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	T = bX
	bY = bX & 32768
	goto bc
bd:
	if bY != 0 {
		E = y
		b0 = T
		goto bi
	}
	U = int32(uint32(T)>>16) & 15
	goto be
bf:
	m.StepsLeft = b - 1
	eX = Fn5961(m, y, U)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b3 = y
		b4 = U
		b5 = 0
		goto j
	}
	aS = eX
	goto bg
bh:
	aU = aS
	goto c
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aT = e1
	goto bk
bl:
	m.StepsLeft = b - 1
	e3 = Fn5961(m, E, aT)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	e4 = m.G1
	if e4 == b1 {
		b3 = E
		b4 = aT
		b5 = b1
		goto j
	}
	b2 = e3
	goto bm
bn:
	aU = b2
	goto c
a6:
	b7 = base.B2i32(c != 2)
	if c != 2 {
		z = b7
		A = aV
		goto Y
	}
	aX = e
	aY = b7
	aZ = x
	Y = 0
	goto f
W:
	V = 2
	b9 = base.B2i32(c != V)
	if c != V {
		aX = e
		aY = b9
		aZ = x
		Y = V
		goto f
	}
	ca = b9
	cb = V
	goto X
Z:
	W = x
	cd = z
	goto aa
ab:
	ce = fi
	goto ac
ad:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 4) != 0 {
		goto bo
	}
	cf = W
bp:
	F = cf
	goto ae
bo:
	m.StepsLeft = b - 1
	fl = Fn475(m, e, A)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = e
		j = z
		k = W
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	cf = fl
	goto bp
af:
	m.StepsLeft = b - 1
	fo = Fn573(m, F)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	X = fo
	goto ag
ah:
	m.StepsLeft = b - 1
	fr = Fn474(m, aa, X, h)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = X
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aW = fr
	goto ai
aj:
	m.G0 = v + 16
	m.StepsLeft = b
	return aW
ak:
	cg = 1
	fv = m.G1
	if fv == 2 {
		goto bq
	}
	Z = Y
	a1 = cg
	a2 = cg
br:
	fD = m.G1
	if fD == 2 {
		goto bs
	}
	a3 = 0
bt:
	fK = m.G1
	ch = 0
	if base.B2i32(fK == ch)|base.B2i32(a3 == ch) != 0 {
		goto bu
	}
	a4 = Z
bv:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(a3 == 1) != 0 {
		goto bw
	}
bx:
	fP = m.G1
	if fP == 0 {
		goto by
	}
bz:
	fZ = m.G1
	if fZ == 1 {
		i = aX
		j = aY
		k = aZ
		l = Y
		n = c
		o = h
		p = 7
		goto a
	}
	goto al
bq:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	fB = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	Z = fA
	a1 = fB
	a2 = fC
	goto br
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ck
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto bz
bs:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a3 = fJ
	goto bt
bu:
	m.StepsLeft = b - 1
	fL = Fn10805(m, Z, a1, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		cj = Z
		ck = 0
		goto k
	}
	a4 = fL
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5215(m, a4)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fO = m.G1
	if fO == ci {
		cj = a4
		ck = ci
		goto k
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cl, cm, cn, co, cp, g, cq, cr, cs, ct, cu, cv, cw, cx, d int32
	var r, aa, a6, G, ab, H, a7, cy, cz, cA, cB, cC, cD, cE, f, cF int32
	var cG, a8, ac, v, cH, ad, cI, cJ, a9, ae, ba, cK, cL, af, bb, I int32
	var ag, cM, bc, ah, cN, cO, cP, cQ, cR, bd, cS, cT, w, be, cU, cV int32
	var cW, cX, cY, cZ, c0, ai, c1, bf, J, bg, c2, K, c3, bh, c4, c5 int32
	var aj, c6, B, bi, c7, c8, ak, c9, da, bj, db, bk, dc, bl, bm, bn int32
	var dd, de, df, dg, dh, di, bo, dj, dk, dl, al, dm, am, dn, bp, bq int32
	var br, an, ao, ap, do, aq, ar, as, dp, dq, bs, bt, at, s, t, au int32
	var dr, bu, ds, av, aw, ax, bv, bw, bx, by, bz, L, ay, az, aA, aB int32
	var aC, dt, bA, bB, du, dv, dw, dx, dy, aD, dz, dA, dB, N, aE, aF int32
	var dC, dD, dE, dF, dG, dH, dI, aG, dJ, bC, dK, dL, aH, dM, bD, dN int32
	var dO, bE, bF, dP, dQ, dR, dS, dT, dU, aI, dV, dW, dX, bG, dY, dZ int32
	var C, aJ, O, D, c, P, d0, Q, d1, bH, d2, d3, d4, d5, d6, aK int32
	var d7, d8, d9, R, aL, bI, ea, eb, ec, ed, ee, ef, eg, bJ, eh, ei int32
	var aM, ej, bK, bL, ek, el, bM, em, en, eo, ep, eq, er, es, aN, et int32
	var eu, ev, bN, ew, aO, ex, bO, bP, ey, bQ, e, h, ez, bR, eA, eB int32
	var bS, aP, bT, eC, eD, S, x, eE, bU, eF, aQ, eG, eH, eI, eJ, eK int32
	var bV, eL, eM, y, bW, eN, eO, eP, eQ, eR, eS, eT, aR, eU, bX, T int32
	var bY, eV, U, eW, bZ, eX, eY, aS, eZ, E, b0, e0, e1, aT, e2, e3 int32
	var b1, e4, b2, e5, b3, b4, b5, e6, e7, e8, e9, fa, fb, b6, fc, fd int32
	var fe, aU, ff, aV, fg, b7, b8, fh, V, b9, ca, cb, z, A, fi, fj int32
	var cc, W, cd, ce, fk, fl, fm, cf, F, fn, fo, fp, X, fq, fr, fs int32
	var aW, ft, aX, aY, aZ, Y, fu, cg, fv, fw, fx, fy, fz, a0, fA, fB int32
	var fC, Z, a1, a2, fD, fE, fF, fG, fH, fI, fJ, a3, fK, ch, fL, fM int32
	var a4, fN, ci, fO, fP, cj, ck, fQ, fR, fS, fT, fU, fV, a5, fW, fX int32
	var fY, fZ, f0, i, j, k, l, n, o, p, f1, f2, f3, f4, f5, f6 int32
	var q, f7, f8, f9 int32
	u = 0
	cl = m.G1
	if cl == 2 {
		goto l
	}
	d = l0
	r = l1
	aa = l2
	a6 = u
	G = u
	ab = u
	H = u
	a7 = u
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	f = u
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	ac = a6
	v = a7
q:
	cH = m.G1
	if cH == 0 {
		goto r
	}
	I = ac
	ag = ab
s:
	cM = m.G1
	bc = 0
	if base.B2i32(cM == bc)|base.B2i32(f == bc) != 0 {
		goto t
	}
	am = ag
u:
	dn = m.G1
	if dn != 0 {
		goto v
	}
	bp = d - 1
	if bp != 0 {
		aq = d
		ar = bp
		as = am
		goto d
	}
	bq = 0
	br = 2
w:
	an = bq
	ao = am
	ap = br
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	aq = ap
	ar = an
	as = ao
d:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	bs = aq
	bt = G
A:
	at = bs
	s = ar
	t = bt
	au = as
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	bw = at
	bx = r
	by = t
	bz = H
D:
	L = bw
	ay = bx
	az = s
	aA = by
	aB = au
	aC = bz
E:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	C = L
	aJ = ay
	O = az
	D = aA
	c = aB
	P = aC
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	Q = P
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	aO = C
M:
	ex = m.G1
	if ex == 0 {
		e = aO
		h = Q
		goto e
	}
	bO = aO
	bP = Q
N:
	ey = m.G1
	if ey != 0 {
		goto O
	}
	bQ = 4598323
P:
	e = bO
	h = bQ
e:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	S = aJ
	x = O
R:
	eE = m.G1
	if S != 0 {
		goto S
	}
	bU = 1
T:
	if bU != 0 {
		goto U
	}
	b8 = D
V:
	fh = m.G1
	if fh == 0 {
		goto W
	}
	ca = S
	cb = b8
X:
	z = ca
	A = cb
Y:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto Z
	}
	cc = 2
	W = cc
	cd = base.B2i32(e == cc)
aa:
	if cd != 0 {
		goto ab
	}
	ce = 1
ac:
	if ce != 0 {
		goto ad
	}
	F = W
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	X = e
ag:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	aW = F
ai:
	ft = m.G1
	if ft == 0 {
		goto aj
	}
	aX = X
	aY = z
	aZ = aW
	Y = A
f:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f0 = m.G1
	if f0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 32
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cq
	r = cx
	aa = cr
	a6 = cs
	G = ct
	ab = cu
	H = cv
	a7 = cw
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = p
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 32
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
	f = cE
	goto o
p:
	cG = m.G0
	a8 = cG - 16
	m.G0 = a8
	ac = base.B2i32(d <= 0)
	v = a8
	goto q
r:
	if ac == 0 {
		goto an
	}
	af = 0
	if d < af {
		L = d
		ay = r
		az = af
		aA = G
		aB = ab
		aC = H
		goto E
	}
	bb = 2
	an = af
	ao = bb
	ap = bb
	goto x
ao:
	I = cI
	ag = ad
	goto s
an:
	ad = 2
	cI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ad)%32)+r-4)))
	cJ = m.G0
	a9 = 16
	ae = cJ - a9
	m.G0 = ae
	m.StepsLeft = b - 1
	ba = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10785(m, cK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + a9
	if cL != 0 {
		goto ao
	}
	aq = d
	ar = d
	as = ad
	goto d
t:
	ah = 0
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	w = I
	be = ah
aq:
	cU = m.G1
	if cU == 2 {
		goto ar
	}
	ai = ah
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	J = be
	bg = ah
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	K = J
aw:
	c3 = m.G1
	bh = 0
	if base.B2i32(c3 == bh)|base.B2i32(ai == bh) != 0 {
		goto ax
	}
	aj = w
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	B = aj
	bi = K
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	ak = bi
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ai == 1) != 0 {
		goto aD
	}
	bk = B
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dm = m.G1
	if dm == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ag
		o = H
		p = 0
		goto a
	}
	am = al
	goto u
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	w = cS
	be = cT
	goto aq
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	al = 0
	goto b
ar:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ai = c0
	goto as
at:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bf
	bg = bf & 32768
	goto au
av:
	if bg != 0 {
		B = w
		bi = J
		goto aA
	}
	K = int32(uint32(J)>>16) & 15
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn5961(m, w, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bl = w
		bm = K
		bn = 0
		goto g
	}
	aj = c4
	goto ay
az:
	al = aj
	goto b
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ak = c8
	goto aC
aD:
	m.StepsLeft = b - 1
	da = Fn5961(m, B, ak)
	a = m.M
	b = m.StepsLeft
	bj = 1
	db = m.G1
	if db == bj {
		bl = B
		bm = ak
		bn = bj
		goto g
	}
	bk = da
	goto aE
aF:
	al = bk
	goto b
v:
	bq = I
	br = d
	goto w
y:
	at = ap
	s = an
	t = 0
	au = ao
	goto B
z:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = dq
	bt = 1
	goto A
C:
	if uint32(s) <= uint32(t) {
		goto aG
	}
	bu = t << 2
	ds = *(*int32)(unsafe.Add(a, uint32(bu+r)))
	av = t + 1
	aw = bu
	ax = ds
aH:
	bv = base.B2i32(av == s)
	if av == s {
		C = at
		aJ = bv
		O = s
		D = aw
		c = au
		P = ax
		goto I
	}
	bw = s
	bx = bv
	by = aw
	bz = ax
	goto D
aG:
	av = t
	aw = t
	ax = 2
	goto aH
F:
	bA = 0
	bB = 2
	du = m.G1
	if du == bB {
		goto aI
	}
	N = L
	aE = bA
	aF = bB
aJ:
	dC = m.G1
	if dC == 2 {
		goto aK
	}
	aG = bA
aL:
	dJ = m.G1
	bC = 0
	if base.B2i32(dJ == bC)|base.B2i32(aG == bC) != 0 {
		goto aM
	}
	aH = N
aN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aG == 1) != 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
aR:
	bG = 1
	dY = m.G1
	if dY == bG {
		i = L
		j = ay
		k = az
		l = aA
		n = aB
		o = aC
		p = bG
		goto a
	}
	goto G
aI:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	dA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	N = dz
	aE = dA
	aF = dB
	goto aJ
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	goto aR
aK:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aG = dI
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn10805(m, N, aE, aF)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bE = N
		bF = 0
		goto h
	}
	aH = dK
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5215(m, aH)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dN = m.G1
	if dN == bD {
		bE = aH
		bF = bD
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch O {
	case 0:
	case 1:
		bO = C
		bP = P
		goto N
	default:
		e = C
		h = P
		goto e
	}
	Q = 4598323
	goto K
L:
	bH = 0
	d2 = m.G1
	if d2 == 2 {
		goto aS
	}
	R = 25341622
	aL = 31
	bI = bH
aT:
	ea = m.G1
	if ea == 2 {
		goto aU
	}
	bJ = bH
aV:
	eh = m.G1
	if eh == 0 {
		goto aW
	}
	aM = bI
aX:
	ej = m.G1
	bK = 0
	if base.B2i32(ej == bK)|base.B2i32(bJ == bK) != 0 {
		goto aY
	}
	bM = R
aZ:
	em = m.G1
	if em == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	if ew == 1 {
		i = C
		j = aJ
		k = O
		l = D
		n = c
		o = Q
		p = 2
		goto a
	}
	aO = bN
	goto M
aS:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	R = d7
	aL = d8
	bI = d9
	goto aT
a1:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bL
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bN = 0
	goto i
aU:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bJ = eg
	goto aV
aW:
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ei
	goto aX
aY:
	bL = 0
	m.StepsLeft = b - 1
	ek = Fn9509(m, aM, R, aL, bL)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a1
	}
	bM = ek
	goto aZ
a0:
	bN = bM
	goto i
O:
	bQ = bP
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto a2
	}
	bR = 4
a3:
	eA = *(*int32)(unsafe.Add(a, uint32(bR+v+4)))
	eB = m.G0
	bS = 16
	aP = eB - bS
	m.G0 = aP
	m.StepsLeft = b - 1
	bT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10785(m, eC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + bS
	S = base.B2i32(eD == 0)
	x = eA
	goto R
a2:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	bR = 8
	goto a3
S:
	bU = eE
	goto T
U:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	aV = D
a5:
	fg = m.G1
	if fg == 0 {
		goto a6
	}
	b8 = aV
	goto V
a4:
	aQ = 0
	eG = m.G1
	if eG == 2 {
		goto a7
	}
	y = x
	bW = aQ
a8:
	eN = m.G1
	if eN == 2 {
		goto a9
	}
	aR = aQ
ba:
	eU = m.G1
	if eU == 0 {
		goto bb
	}
	T = bW
	bY = aQ
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	U = T
be:
	eW = m.G1
	bZ = 0
	if base.B2i32(eW == bZ)|base.B2i32(aR == bZ) != 0 {
		goto bf
	}
	aS = y
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	E = aS
	b0 = U
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	aT = b0
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aR == 1) != 0 {
		goto bl
	}
	b2 = E
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ff = m.G1
	if ff == 1 {
		i = e
		j = S
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aV = aU
	goto a5
a7:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bV)))
	eM = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	y = eL
	bW = eM
	goto a8
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b5
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	aU = 0
	goto c
a9:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aR = eT
	goto ba
bb:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	T = bX
	bY = bX & 32768
	goto bc
bd:
	if bY != 0 {
		E = y
		b0 = T
		goto bi
	}
	U = int32(uint32(T)>>16) & 15
	goto be
bf:
	m.StepsLeft = b - 1
	eX = Fn5961(m, y, U)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b3 = y
		b4 = U
		b5 = 0
		goto j
	}
	aS = eX
	goto bg
bh:
	aU = aS
	goto c
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aT = e1
	goto bk
bl:
	m.StepsLeft = b - 1
	e3 = Fn5961(m, E, aT)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	e4 = m.G1
	if e4 == b1 {
		b3 = E
		b4 = aT
		b5 = b1
		goto j
	}
	b2 = e3
	goto bm
bn:
	aU = b2
	goto c
a6:
	b7 = base.B2i32(c != 2)
	if c != 2 {
		z = b7
		A = aV
		goto Y
	}
	aX = e
	aY = b7
	aZ = x
	Y = 0
	goto f
W:
	V = 2
	b9 = base.B2i32(c != V)
	if c != V {
		aX = e
		aY = b9
		aZ = x
		Y = V
		goto f
	}
	ca = b9
	cb = V
	goto X
Z:
	W = x
	cd = z
	goto aa
ab:
	ce = fi
	goto ac
ad:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 4) != 0 {
		goto bo
	}
	cf = W
bp:
	F = cf
	goto ae
bo:
	m.StepsLeft = b - 1
	fl = Fn475(m, e, A)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = e
		j = z
		k = W
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	cf = fl
	goto bp
af:
	m.StepsLeft = b - 1
	fo = Fn574(m, F)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	X = fo
	goto ag
ah:
	m.StepsLeft = b - 1
	fr = Fn474(m, aa, X, h)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = X
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aW = fr
	goto ai
aj:
	m.G0 = v + 16
	m.StepsLeft = b
	return aW
ak:
	cg = 1
	fv = m.G1
	if fv == 2 {
		goto bq
	}
	Z = Y
	a1 = cg
	a2 = cg
br:
	fD = m.G1
	if fD == 2 {
		goto bs
	}
	a3 = 0
bt:
	fK = m.G1
	ch = 0
	if base.B2i32(fK == ch)|base.B2i32(a3 == ch) != 0 {
		goto bu
	}
	a4 = Z
bv:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(a3 == 1) != 0 {
		goto bw
	}
bx:
	fP = m.G1
	if fP == 0 {
		goto by
	}
bz:
	fZ = m.G1
	if fZ == 1 {
		i = aX
		j = aY
		k = aZ
		l = Y
		n = c
		o = h
		p = 7
		goto a
	}
	goto al
bq:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	fB = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	Z = fA
	a1 = fB
	a2 = fC
	goto br
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ck
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto bz
bs:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a3 = fJ
	goto bt
bu:
	m.StepsLeft = b - 1
	fL = Fn10805(m, Z, a1, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		cj = Z
		ck = 0
		goto k
	}
	a4 = fL
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5215(m, a4)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fO = m.G1
	if fO == ci {
		cj = a4
		ck = ci
		goto k
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cl, cm, cn, co, cp, g, cq, cr, cs, ct, cu, cv, cw, cx, d int32
	var r, aa, a6, G, ab, H, a7, cy, cz, cA, cB, cC, cD, cE, f, cF int32
	var cG, a8, ac, v, cH, ad, cI, cJ, a9, ae, ba, cK, cL, af, bb, I int32
	var ag, cM, bc, ah, cN, cO, cP, cQ, cR, bd, cS, cT, w, be, cU, cV int32
	var cW, cX, cY, cZ, c0, ai, c1, bf, J, bg, c2, K, c3, bh, c4, c5 int32
	var aj, c6, B, bi, c7, c8, ak, c9, da, bj, db, bk, dc, bl, bm, bn int32
	var dd, de, df, dg, dh, di, bo, dj, dk, dl, al, dm, am, dn, bp, bq int32
	var br, an, ao, ap, do, aq, ar, as, dp, dq, bs, bt, at, s, t, au int32
	var dr, bu, ds, av, aw, ax, bv, bw, bx, by, bz, L, ay, az, aA, aB int32
	var aC, dt, bA, bB, du, dv, dw, dx, dy, aD, dz, dA, dB, N, aE, aF int32
	var dC, dD, dE, dF, dG, dH, dI, aG, dJ, bC, dK, dL, aH, dM, bD, dN int32
	var dO, bE, bF, dP, dQ, dR, dS, dT, dU, aI, dV, dW, dX, bG, dY, dZ int32
	var C, aJ, O, D, c, P, d0, Q, d1, bH, d2, d3, d4, d5, d6, aK int32
	var d7, d8, d9, R, aL, bI, ea, eb, ec, ed, ee, ef, eg, bJ, eh, ei int32
	var aM, ej, bK, bL, ek, el, bM, em, en, eo, ep, eq, er, es, aN, et int32
	var eu, ev, bN, ew, aO, ex, bO, bP, ey, bQ, e, h, ez, bR, eA, eB int32
	var bS, aP, bT, eC, eD, S, x, eE, bU, eF, aQ, eG, eH, eI, eJ, eK int32
	var bV, eL, eM, y, bW, eN, eO, eP, eQ, eR, eS, eT, aR, eU, bX, T int32
	var bY, eV, U, eW, bZ, eX, eY, aS, eZ, E, b0, e0, e1, aT, e2, e3 int32
	var b1, e4, b2, e5, b3, b4, b5, e6, e7, e8, e9, fa, fb, b6, fc, fd int32
	var fe, aU, ff, aV, fg, b7, b8, fh, V, b9, ca, cb, z, A, fi, fj int32
	var cc, W, cd, ce, fk, fl, fm, cf, F, fn, fo, fp, X, fq, fr, fs int32
	var aW, ft, aX, aY, aZ, Y, fu, cg, fv, fw, fx, fy, fz, a0, fA, fB int32
	var fC, Z, a1, a2, fD, fE, fF, fG, fH, fI, fJ, a3, fK, ch, fL, fM int32
	var a4, fN, ci, fO, fP, cj, ck, fQ, fR, fS, fT, fU, fV, a5, fW, fX int32
	var fY, fZ, f0, i, j, k, l, n, o, p, f1, f2, f3, f4, f5, f6 int32
	var q, f7, f8, f9 int32
	u = 0
	cl = m.G1
	if cl == 2 {
		goto l
	}
	d = l0
	r = l1
	aa = l2
	a6 = u
	G = u
	ab = u
	H = u
	a7 = u
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	f = u
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	ac = a6
	v = a7
q:
	cH = m.G1
	if cH == 0 {
		goto r
	}
	I = ac
	ag = ab
s:
	cM = m.G1
	bc = 0
	if base.B2i32(cM == bc)|base.B2i32(f == bc) != 0 {
		goto t
	}
	am = ag
u:
	dn = m.G1
	if dn != 0 {
		goto v
	}
	bp = d - 1
	if bp != 0 {
		aq = d
		ar = bp
		as = am
		goto d
	}
	bq = 0
	br = 2
w:
	an = bq
	ao = am
	ap = br
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	aq = ap
	ar = an
	as = ao
d:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	bs = aq
	bt = G
A:
	at = bs
	s = ar
	t = bt
	au = as
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	bw = at
	bx = r
	by = t
	bz = H
D:
	L = bw
	ay = bx
	az = s
	aA = by
	aB = au
	aC = bz
E:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	C = L
	aJ = ay
	O = az
	D = aA
	c = aB
	P = aC
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	Q = P
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	aO = C
M:
	ex = m.G1
	if ex == 0 {
		e = aO
		h = Q
		goto e
	}
	bO = aO
	bP = Q
N:
	ey = m.G1
	if ey != 0 {
		goto O
	}
	bQ = 4598323
P:
	e = bO
	h = bQ
e:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	S = aJ
	x = O
R:
	eE = m.G1
	if S != 0 {
		goto S
	}
	bU = 1
T:
	if bU != 0 {
		goto U
	}
	b8 = D
V:
	fh = m.G1
	if fh == 0 {
		goto W
	}
	ca = S
	cb = b8
X:
	z = ca
	A = cb
Y:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto Z
	}
	cc = 2
	W = cc
	cd = base.B2i32(e == cc)
aa:
	if cd != 0 {
		goto ab
	}
	ce = 1
ac:
	if ce != 0 {
		goto ad
	}
	F = W
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	X = e
ag:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	aW = F
ai:
	ft = m.G1
	if ft == 0 {
		goto aj
	}
	aX = X
	aY = z
	aZ = aW
	Y = A
f:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f0 = m.G1
	if f0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 32
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cq
	r = cx
	aa = cr
	a6 = cs
	G = ct
	ab = cu
	H = cv
	a7 = cw
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = p
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 32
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
	f = cE
	goto o
p:
	cG = m.G0
	a8 = cG - 16
	m.G0 = a8
	ac = base.B2i32(d <= 0)
	v = a8
	goto q
r:
	if ac == 0 {
		goto an
	}
	af = 0
	if d < af {
		L = d
		ay = r
		az = af
		aA = G
		aB = ab
		aC = H
		goto E
	}
	bb = 2
	an = af
	ao = bb
	ap = bb
	goto x
ao:
	I = cI
	ag = ad
	goto s
an:
	ad = 2
	cI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ad)%32)+r-4)))
	cJ = m.G0
	a9 = 16
	ae = cJ - a9
	m.G0 = ae
	m.StepsLeft = b - 1
	ba = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10785(m, cK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + a9
	if cL != 0 {
		goto ao
	}
	aq = d
	ar = d
	as = ad
	goto d
t:
	ah = 0
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	w = I
	be = ah
aq:
	cU = m.G1
	if cU == 2 {
		goto ar
	}
	ai = ah
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	J = be
	bg = ah
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	K = J
aw:
	c3 = m.G1
	bh = 0
	if base.B2i32(c3 == bh)|base.B2i32(ai == bh) != 0 {
		goto ax
	}
	aj = w
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	B = aj
	bi = K
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	ak = bi
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ai == 1) != 0 {
		goto aD
	}
	bk = B
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dm = m.G1
	if dm == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ag
		o = H
		p = 0
		goto a
	}
	am = al
	goto u
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	w = cS
	be = cT
	goto aq
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	al = 0
	goto b
ar:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ai = c0
	goto as
at:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bf
	bg = bf & 32768
	goto au
av:
	if bg != 0 {
		B = w
		bi = J
		goto aA
	}
	K = int32(uint32(J)>>16) & 15
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn5961(m, w, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bl = w
		bm = K
		bn = 0
		goto g
	}
	aj = c4
	goto ay
az:
	al = aj
	goto b
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ak = c8
	goto aC
aD:
	m.StepsLeft = b - 1
	da = Fn5961(m, B, ak)
	a = m.M
	b = m.StepsLeft
	bj = 1
	db = m.G1
	if db == bj {
		bl = B
		bm = ak
		bn = bj
		goto g
	}
	bk = da
	goto aE
aF:
	al = bk
	goto b
v:
	bq = I
	br = d
	goto w
y:
	at = ap
	s = an
	t = 0
	au = ao
	goto B
z:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = dq
	bt = 1
	goto A
C:
	if uint32(s) <= uint32(t) {
		goto aG
	}
	bu = t << 2
	ds = *(*int32)(unsafe.Add(a, uint32(bu+r)))
	av = t + 1
	aw = bu
	ax = ds
aH:
	bv = base.B2i32(av == s)
	if av == s {
		C = at
		aJ = bv
		O = s
		D = aw
		c = au
		P = ax
		goto I
	}
	bw = s
	bx = bv
	by = aw
	bz = ax
	goto D
aG:
	av = t
	aw = t
	ax = 2
	goto aH
F:
	bA = 0
	bB = 2
	du = m.G1
	if du == bB {
		goto aI
	}
	N = L
	aE = bA
	aF = bB
aJ:
	dC = m.G1
	if dC == 2 {
		goto aK
	}
	aG = bA
aL:
	dJ = m.G1
	bC = 0
	if base.B2i32(dJ == bC)|base.B2i32(aG == bC) != 0 {
		goto aM
	}
	aH = N
aN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aG == 1) != 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
aR:
	bG = 1
	dY = m.G1
	if dY == bG {
		i = L
		j = ay
		k = az
		l = aA
		n = aB
		o = aC
		p = bG
		goto a
	}
	goto G
aI:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	dA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	N = dz
	aE = dA
	aF = dB
	goto aJ
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	goto aR
aK:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aG = dI
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn10805(m, N, aE, aF)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bE = N
		bF = 0
		goto h
	}
	aH = dK
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5215(m, aH)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dN = m.G1
	if dN == bD {
		bE = aH
		bF = bD
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch O {
	case 0:
	case 1:
		bO = C
		bP = P
		goto N
	default:
		e = C
		h = P
		goto e
	}
	Q = 4598323
	goto K
L:
	bH = 0
	d2 = m.G1
	if d2 == 2 {
		goto aS
	}
	R = 25306885
	aL = 30
	bI = bH
aT:
	ea = m.G1
	if ea == 2 {
		goto aU
	}
	bJ = bH
aV:
	eh = m.G1
	if eh == 0 {
		goto aW
	}
	aM = bI
aX:
	ej = m.G1
	bK = 0
	if base.B2i32(ej == bK)|base.B2i32(bJ == bK) != 0 {
		goto aY
	}
	bM = R
aZ:
	em = m.G1
	if em == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	if ew == 1 {
		i = C
		j = aJ
		k = O
		l = D
		n = c
		o = Q
		p = 2
		goto a
	}
	aO = bN
	goto M
aS:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	R = d7
	aL = d8
	bI = d9
	goto aT
a1:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bL
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bN = 0
	goto i
aU:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bJ = eg
	goto aV
aW:
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ei
	goto aX
aY:
	bL = 0
	m.StepsLeft = b - 1
	ek = Fn9509(m, aM, R, aL, bL)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a1
	}
	bM = ek
	goto aZ
a0:
	bN = bM
	goto i
O:
	bQ = bP
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto a2
	}
	bR = 4
a3:
	eA = *(*int32)(unsafe.Add(a, uint32(bR+v+4)))
	eB = m.G0
	bS = 16
	aP = eB - bS
	m.G0 = aP
	m.StepsLeft = b - 1
	bT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10785(m, eC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + bS
	S = base.B2i32(eD == 0)
	x = eA
	goto R
a2:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	bR = 8
	goto a3
S:
	bU = eE
	goto T
U:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	aV = D
a5:
	fg = m.G1
	if fg == 0 {
		goto a6
	}
	b8 = aV
	goto V
a4:
	aQ = 0
	eG = m.G1
	if eG == 2 {
		goto a7
	}
	y = x
	bW = aQ
a8:
	eN = m.G1
	if eN == 2 {
		goto a9
	}
	aR = aQ
ba:
	eU = m.G1
	if eU == 0 {
		goto bb
	}
	T = bW
	bY = aQ
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	U = T
be:
	eW = m.G1
	bZ = 0
	if base.B2i32(eW == bZ)|base.B2i32(aR == bZ) != 0 {
		goto bf
	}
	aS = y
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	E = aS
	b0 = U
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	aT = b0
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aR == 1) != 0 {
		goto bl
	}
	b2 = E
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ff = m.G1
	if ff == 1 {
		i = e
		j = S
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aV = aU
	goto a5
a7:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bV)))
	eM = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	y = eL
	bW = eM
	goto a8
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b5
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	aU = 0
	goto c
a9:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aR = eT
	goto ba
bb:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	T = bX
	bY = bX & 32768
	goto bc
bd:
	if bY != 0 {
		E = y
		b0 = T
		goto bi
	}
	U = int32(uint32(T)>>16) & 15
	goto be
bf:
	m.StepsLeft = b - 1
	eX = Fn5961(m, y, U)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b3 = y
		b4 = U
		b5 = 0
		goto j
	}
	aS = eX
	goto bg
bh:
	aU = aS
	goto c
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aT = e1
	goto bk
bl:
	m.StepsLeft = b - 1
	e3 = Fn5961(m, E, aT)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	e4 = m.G1
	if e4 == b1 {
		b3 = E
		b4 = aT
		b5 = b1
		goto j
	}
	b2 = e3
	goto bm
bn:
	aU = b2
	goto c
a6:
	b7 = base.B2i32(c != 2)
	if c != 2 {
		z = b7
		A = aV
		goto Y
	}
	aX = e
	aY = b7
	aZ = x
	Y = 0
	goto f
W:
	V = 2
	b9 = base.B2i32(c != V)
	if c != V {
		aX = e
		aY = b9
		aZ = x
		Y = V
		goto f
	}
	ca = b9
	cb = V
	goto X
Z:
	W = x
	cd = z
	goto aa
ab:
	ce = fi
	goto ac
ad:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 4) != 0 {
		goto bo
	}
	cf = W
bp:
	F = cf
	goto ae
bo:
	m.StepsLeft = b - 1
	fl = Fn475(m, e, A)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = e
		j = z
		k = W
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	cf = fl
	goto bp
af:
	m.StepsLeft = b - 1
	fo = Fn577(m, F)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	X = fo
	goto ag
ah:
	m.StepsLeft = b - 1
	fr = Fn474(m, aa, X, h)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = X
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aW = fr
	goto ai
aj:
	m.G0 = v + 16
	m.StepsLeft = b
	return aW
ak:
	cg = 1
	fv = m.G1
	if fv == 2 {
		goto bq
	}
	Z = Y
	a1 = cg
	a2 = cg
br:
	fD = m.G1
	if fD == 2 {
		goto bs
	}
	a3 = 0
bt:
	fK = m.G1
	ch = 0
	if base.B2i32(fK == ch)|base.B2i32(a3 == ch) != 0 {
		goto bu
	}
	a4 = Z
bv:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(a3 == 1) != 0 {
		goto bw
	}
bx:
	fP = m.G1
	if fP == 0 {
		goto by
	}
bz:
	fZ = m.G1
	if fZ == 1 {
		i = aX
		j = aY
		k = aZ
		l = Y
		n = c
		o = h
		p = 7
		goto a
	}
	goto al
bq:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	fB = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	Z = fA
	a1 = fB
	a2 = fC
	goto br
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ck
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto bz
bs:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a3 = fJ
	goto bt
bu:
	m.StepsLeft = b - 1
	fL = Fn10805(m, Z, a1, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		cj = Z
		ck = 0
		goto k
	}
	a4 = fL
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5215(m, a4)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fO = m.G1
	if fO == ci {
		cj = a4
		ck = ci
		goto k
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cl, cm, cn, co, cp, g, cq, cr, cs, ct, cu, cv, cw, cx, d int32
	var r, aa, a6, G, ab, H, a7, cy, cz, cA, cB, cC, cD, cE, f, cF int32
	var cG, a8, ac, v, cH, ad, cI, cJ, a9, ae, ba, cK, cL, af, bb, I int32
	var ag, cM, bc, ah, cN, cO, cP, cQ, cR, bd, cS, cT, w, be, cU, cV int32
	var cW, cX, cY, cZ, c0, ai, c1, bf, J, bg, c2, K, c3, bh, c4, c5 int32
	var aj, c6, B, bi, c7, c8, ak, c9, da, bj, db, bk, dc, bl, bm, bn int32
	var dd, de, df, dg, dh, di, bo, dj, dk, dl, al, dm, am, dn, bp, bq int32
	var br, an, ao, ap, do, aq, ar, as, dp, dq, bs, bt, at, s, t, au int32
	var dr, bu, ds, av, aw, ax, bv, bw, bx, by, bz, L, ay, az, aA, aB int32
	var aC, dt, bA, bB, du, dv, dw, dx, dy, aD, dz, dA, dB, N, aE, aF int32
	var dC, dD, dE, dF, dG, dH, dI, aG, dJ, bC, dK, dL, aH, dM, bD, dN int32
	var dO, bE, bF, dP, dQ, dR, dS, dT, dU, aI, dV, dW, dX, bG, dY, dZ int32
	var C, aJ, O, D, c, P, d0, Q, d1, bH, d2, d3, d4, d5, d6, aK int32
	var d7, d8, d9, R, aL, bI, ea, eb, ec, ed, ee, ef, eg, bJ, eh, ei int32
	var aM, ej, bK, bL, ek, el, bM, em, en, eo, ep, eq, er, es, aN, et int32
	var eu, ev, bN, ew, aO, ex, bO, bP, ey, bQ, e, h, ez, bR, eA, eB int32
	var bS, aP, bT, eC, eD, S, x, eE, bU, eF, aQ, eG, eH, eI, eJ, eK int32
	var bV, eL, eM, y, bW, eN, eO, eP, eQ, eR, eS, eT, aR, eU, bX, T int32
	var bY, eV, U, eW, bZ, eX, eY, aS, eZ, E, b0, e0, e1, aT, e2, e3 int32
	var b1, e4, b2, e5, b3, b4, b5, e6, e7, e8, e9, fa, fb, b6, fc, fd int32
	var fe, aU, ff, aV, fg, b7, b8, fh, V, b9, ca, cb, z, A, fi, fj int32
	var cc, W, cd, ce, fk, fl, fm, cf, F, fn, fo, fp, X, fq, fr, fs int32
	var aW, ft, aX, aY, aZ, Y, fu, cg, fv, fw, fx, fy, fz, a0, fA, fB int32
	var fC, Z, a1, a2, fD, fE, fF, fG, fH, fI, fJ, a3, fK, ch, fL, fM int32
	var a4, fN, ci, fO, fP, cj, ck, fQ, fR, fS, fT, fU, fV, a5, fW, fX int32
	var fY, fZ, f0, i, j, k, l, n, o, p, f1, f2, f3, f4, f5, f6 int32
	var q, f7, f8, f9 int32
	u = 0
	cl = m.G1
	if cl == 2 {
		goto l
	}
	d = l0
	r = l1
	aa = l2
	a6 = u
	G = u
	ab = u
	H = u
	a7 = u
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	f = u
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	ac = a6
	v = a7
q:
	cH = m.G1
	if cH == 0 {
		goto r
	}
	I = ac
	ag = ab
s:
	cM = m.G1
	bc = 0
	if base.B2i32(cM == bc)|base.B2i32(f == bc) != 0 {
		goto t
	}
	am = ag
u:
	dn = m.G1
	if dn != 0 {
		goto v
	}
	bp = d - 1
	if bp != 0 {
		aq = d
		ar = bp
		as = am
		goto d
	}
	bq = 0
	br = 2
w:
	an = bq
	ao = am
	ap = br
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	aq = ap
	ar = an
	as = ao
d:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	bs = aq
	bt = G
A:
	at = bs
	s = ar
	t = bt
	au = as
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	bw = at
	bx = r
	by = t
	bz = H
D:
	L = bw
	ay = bx
	az = s
	aA = by
	aB = au
	aC = bz
E:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	C = L
	aJ = ay
	O = az
	D = aA
	c = aB
	P = aC
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	Q = P
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	aO = C
M:
	ex = m.G1
	if ex == 0 {
		e = aO
		h = Q
		goto e
	}
	bO = aO
	bP = Q
N:
	ey = m.G1
	if ey != 0 {
		goto O
	}
	bQ = 4598323
P:
	e = bO
	h = bQ
e:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	S = aJ
	x = O
R:
	eE = m.G1
	if S != 0 {
		goto S
	}
	bU = 1
T:
	if bU != 0 {
		goto U
	}
	b8 = D
V:
	fh = m.G1
	if fh == 0 {
		goto W
	}
	ca = S
	cb = b8
X:
	z = ca
	A = cb
Y:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto Z
	}
	cc = 2
	W = cc
	cd = base.B2i32(e == cc)
aa:
	if cd != 0 {
		goto ab
	}
	ce = 1
ac:
	if ce != 0 {
		goto ad
	}
	F = W
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	X = e
ag:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	aW = F
ai:
	ft = m.G1
	if ft == 0 {
		goto aj
	}
	aX = X
	aY = z
	aZ = aW
	Y = A
f:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f0 = m.G1
	if f0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 32
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cq
	r = cx
	aa = cr
	a6 = cs
	G = ct
	ab = cu
	H = cv
	a7 = cw
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = p
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = v
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 32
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
	f = cE
	goto o
p:
	cG = m.G0
	a8 = cG - 16
	m.G0 = a8
	ac = base.B2i32(d <= 0)
	v = a8
	goto q
r:
	if ac == 0 {
		goto an
	}
	af = 0
	if d < af {
		L = d
		ay = r
		az = af
		aA = G
		aB = ab
		aC = H
		goto E
	}
	bb = 2
	an = af
	ao = bb
	ap = bb
	goto x
ao:
	I = cI
	ag = ad
	goto s
an:
	ad = 2
	cI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ad)%32)+r-4)))
	cJ = m.G0
	a9 = 16
	ae = cJ - a9
	m.G0 = ae
	m.StepsLeft = b - 1
	ba = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10785(m, cK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + a9
	if cL != 0 {
		goto ao
	}
	aq = d
	ar = d
	as = ad
	goto d
t:
	ah = 0
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	w = I
	be = ah
aq:
	cU = m.G1
	if cU == 2 {
		goto ar
	}
	ai = ah
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	J = be
	bg = ah
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	K = J
aw:
	c3 = m.G1
	bh = 0
	if base.B2i32(c3 == bh)|base.B2i32(ai == bh) != 0 {
		goto ax
	}
	aj = w
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	B = aj
	bi = K
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	ak = bi
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ai == 1) != 0 {
		goto aD
	}
	bk = B
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dm = m.G1
	if dm == 1 {
		i = d
		j = r
		k = I
		l = G
		n = ag
		o = H
		p = 0
		goto a
	}
	am = al
	goto u
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	w = cS
	be = cT
	goto aq
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	al = 0
	goto b
ar:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ai = c0
	goto as
at:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bf
	bg = bf & 32768
	goto au
av:
	if bg != 0 {
		B = w
		bi = J
		goto aA
	}
	K = int32(uint32(J)>>16) & 15
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn5961(m, w, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bl = w
		bm = K
		bn = 0
		goto g
	}
	aj = c4
	goto ay
az:
	al = aj
	goto b
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ak = c8
	goto aC
aD:
	m.StepsLeft = b - 1
	da = Fn5961(m, B, ak)
	a = m.M
	b = m.StepsLeft
	bj = 1
	db = m.G1
	if db == bj {
		bl = B
		bm = ak
		bn = bj
		goto g
	}
	bk = da
	goto aE
aF:
	al = bk
	goto b
v:
	bq = I
	br = d
	goto w
y:
	at = ap
	s = an
	t = 0
	au = ao
	goto B
z:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = dq
	bt = 1
	goto A
C:
	if uint32(s) <= uint32(t) {
		goto aG
	}
	bu = t << 2
	ds = *(*int32)(unsafe.Add(a, uint32(bu+r)))
	av = t + 1
	aw = bu
	ax = ds
aH:
	bv = base.B2i32(av == s)
	if av == s {
		C = at
		aJ = bv
		O = s
		D = aw
		c = au
		P = ax
		goto I
	}
	bw = s
	bx = bv
	by = aw
	bz = ax
	goto D
aG:
	av = t
	aw = t
	ax = 2
	goto aH
F:
	bA = 0
	bB = 2
	du = m.G1
	if du == bB {
		goto aI
	}
	N = L
	aE = bA
	aF = bB
aJ:
	dC = m.G1
	if dC == 2 {
		goto aK
	}
	aG = bA
aL:
	dJ = m.G1
	bC = 0
	if base.B2i32(dJ == bC)|base.B2i32(aG == bC) != 0 {
		goto aM
	}
	aH = N
aN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aG == 1) != 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
aR:
	bG = 1
	dY = m.G1
	if dY == bG {
		i = L
		j = ay
		k = az
		l = aA
		n = aB
		o = aC
		p = bG
		goto a
	}
	goto G
aI:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	dA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	N = dz
	aE = dA
	aF = dB
	goto aJ
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	goto aR
aK:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aG = dI
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn10805(m, N, aE, aF)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bE = N
		bF = 0
		goto h
	}
	aH = dK
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5215(m, aH)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dN = m.G1
	if dN == bD {
		bE = aH
		bF = bD
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch O {
	case 0:
	case 1:
		bO = C
		bP = P
		goto N
	default:
		e = C
		h = P
		goto e
	}
	Q = 4598323
	goto K
L:
	bH = 0
	d2 = m.G1
	if d2 == 2 {
		goto aS
	}
	R = 25340011
	aL = 11
	bI = bH
aT:
	ea = m.G1
	if ea == 2 {
		goto aU
	}
	bJ = bH
aV:
	eh = m.G1
	if eh == 0 {
		goto aW
	}
	aM = bI
aX:
	ej = m.G1
	bK = 0
	if base.B2i32(ej == bK)|base.B2i32(bJ == bK) != 0 {
		goto aY
	}
	bM = R
aZ:
	em = m.G1
	if em == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	if ew == 1 {
		i = C
		j = aJ
		k = O
		l = D
		n = c
		o = Q
		p = 2
		goto a
	}
	aO = bN
	goto M
aS:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	R = d7
	aL = d8
	bI = d9
	goto aT
a1:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bL
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bN = 0
	goto i
aU:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bJ = eg
	goto aV
aW:
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ei
	goto aX
aY:
	bL = 0
	m.StepsLeft = b - 1
	ek = Fn9509(m, aM, R, aL, bL)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a1
	}
	bM = ek
	goto aZ
a0:
	bN = bM
	goto i
O:
	bQ = bP
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	if c != 2 {
		goto a2
	}
	bR = 4
a3:
	eA = *(*int32)(unsafe.Add(a, uint32(bR+v+4)))
	eB = m.G0
	bS = 16
	aP = eB - bS
	m.G0 = aP
	m.StepsLeft = b - 1
	bT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10785(m, eC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + bS
	S = base.B2i32(eD == 0)
	x = eA
	goto R
a2:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	bR = 8
	goto a3
S:
	bU = eE
	goto T
U:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	aV = D
a5:
	fg = m.G1
	if fg == 0 {
		goto a6
	}
	b8 = aV
	goto V
a4:
	aQ = 0
	eG = m.G1
	if eG == 2 {
		goto a7
	}
	y = x
	bW = aQ
a8:
	eN = m.G1
	if eN == 2 {
		goto a9
	}
	aR = aQ
ba:
	eU = m.G1
	if eU == 0 {
		goto bb
	}
	T = bW
	bY = aQ
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	U = T
be:
	eW = m.G1
	bZ = 0
	if base.B2i32(eW == bZ)|base.B2i32(aR == bZ) != 0 {
		goto bf
	}
	aS = y
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	E = aS
	b0 = U
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	aT = b0
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aR == 1) != 0 {
		goto bl
	}
	b2 = E
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ff = m.G1
	if ff == 1 {
		i = e
		j = S
		k = x
		l = D
		n = c
		o = h
		p = 3
		goto a
	}
	aV = aU
	goto a5
a7:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bV)))
	eM = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	y = eL
	bW = eM
	goto a8
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b5
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	aU = 0
	goto c
a9:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aR = eT
	goto ba
bb:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	T = bX
	bY = bX & 32768
	goto bc
bd:
	if bY != 0 {
		E = y
		b0 = T
		goto bi
	}
	U = int32(uint32(T)>>16) & 15
	goto be
bf:
	m.StepsLeft = b - 1
	eX = Fn5961(m, y, U)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b3 = y
		b4 = U
		b5 = 0
		goto j
	}
	aS = eX
	goto bg
bh:
	aU = aS
	goto c
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	aT = e1
	goto bk
bl:
	m.StepsLeft = b - 1
	e3 = Fn5961(m, E, aT)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	e4 = m.G1
	if e4 == b1 {
		b3 = E
		b4 = aT
		b5 = b1
		goto j
	}
	b2 = e3
	goto bm
bn:
	aU = b2
	goto c
a6:
	b7 = base.B2i32(c != 2)
	if c != 2 {
		z = b7
		A = aV
		goto Y
	}
	aX = e
	aY = b7
	aZ = x
	Y = 0
	goto f
W:
	V = 2
	b9 = base.B2i32(c != V)
	if c != V {
		aX = e
		aY = b9
		aZ = x
		Y = V
		goto f
	}
	ca = b9
	cb = V
	goto X
Z:
	W = x
	cd = z
	goto aa
ab:
	ce = fi
	goto ac
ad:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 4) != 0 {
		goto bo
	}
	cf = W
bp:
	F = cf
	goto ae
bo:
	m.StepsLeft = b - 1
	fl = Fn475(m, e, A)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = e
		j = z
		k = W
		l = A
		n = c
		o = h
		p = 4
		goto a
	}
	cf = fl
	goto bp
af:
	m.StepsLeft = b - 1
	fo = Fn578(m, F)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = e
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 5
		goto a
	}
	X = fo
	goto ag
ah:
	m.StepsLeft = b - 1
	fr = Fn474(m, aa, X, h)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = X
		j = z
		k = F
		l = A
		n = c
		o = h
		p = 6
		goto a
	}
	aW = fr
	goto ai
aj:
	m.G0 = v + 16
	m.StepsLeft = b
	return aW
ak:
	cg = 1
	fv = m.G1
	if fv == 2 {
		goto bq
	}
	Z = Y
	a1 = cg
	a2 = cg
br:
	fD = m.G1
	if fD == 2 {
		goto bs
	}
	a3 = 0
bt:
	fK = m.G1
	ch = 0
	if base.B2i32(fK == ch)|base.B2i32(a3 == ch) != 0 {
		goto bu
	}
	a4 = Z
bv:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(a3 == 1) != 0 {
		goto bw
	}
bx:
	fP = m.G1
	if fP == 0 {
		goto by
	}
bz:
	fZ = m.G1
	if fZ == 1 {
		i = aX
		j = aY
		k = aZ
		l = Y
		n = c
		o = h
		p = 7
		goto a
	}
	goto al
bq:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	fB = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	Z = fA
	a1 = fB
	a2 = fC
	goto br
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ck
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto bz
bs:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a3 = fJ
	goto bt
bu:
	m.StepsLeft = b - 1
	fL = Fn10805(m, Z, a1, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		cj = Z
		ck = 0
		goto k
	}
	a4 = fL
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5215(m, a4)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fO = m.G1
	if fO == ci {
		cj = a4
		ck = ci
		goto k
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn467(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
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
	a3 = Fn10839(m, l, 43, ae, C)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	a9 = Fn9951(m, 25172624, 3)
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
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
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
	be = Fn10839(m, e, E, aj, j)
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
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bl = Fn10839(m, c, s, aq, F)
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
	bq = Fn10839(m, e, 37, as, d)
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
func Fn686(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, as, at, au, av, aw, r, ax, ay, az, aA, aB, aC, D, ab, E int32
	var s, ac, K, aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, L, d, o int32
	var aM, ad, ae, af, aN, aO, N, aP, aQ, ag, aR, F, e, aS, aT, ah int32
	var aU, f, aV, C, aW, aX, ai, aj, O, G, h, aY, H, P, Q, aZ int32
	var a0, a1, ak, a2, al, a3, t, a4, am, b, i, g, a5, a6, a7, a8 int32
	var a9, ba, bb, an, R, S, ao, u, I, ap, T, U, V, bc, bd, be int32
	var aq, p, j, k, l, bf, ar, bg, W, bh, bi, bj, X, bk, Y, J int32
	var Z, aa, bl, bm, bn, v, w, x, y, z, A, bo, bp, bq, br, bs int32
	var bt, B, bu, bv, bw int32
	var bx int64
	q = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	D = l0
	ab = q
	E = q
	s = q
	ac = q
	K = q
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	n = q
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	d = ab
	o = ac
k:
	aM = m.G1
	ad = 0
	if base.B2i32(aM == ad)|base.B2i32(n == ad) != 0 {
		goto l
	}
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	F = D
	e = K
o:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	f = E
q:
	aV = m.G1
	if aV != 0 {
		goto r
	}
	C = f & 3
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	O = C
	G = s
	h = o
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	Q = O
w:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	a1 = m.G1
	if a1 == 0 {
		goto z
	}
	ak = Q
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	b = ak
	i = f
	g = G
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	T = i
	U = g
	V = h
E:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	aq = b
G:
	p = aq
	j = T
	k = U
	l = V
a:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	W = p
I:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 4) != 0 {
		goto J
	}
	X = W
K:
	bk = m.G1
	if bk == 0 {
		goto L
	}
	Y = X
	J = j
	Z = k
	aa = l
c:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(n == 5) != 0 {
		goto M
	}
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = ax
	ab = aC
	E = aB
	s = ay
	ac = az
	K = aA
	goto g
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = A
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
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
	n = aJ
	goto i
j:
	aL = m.G0
	L = aL - 32
	m.G0 = L
	d = L
	o = L + 24
	goto k
l:
	ae = 0
	af = 1
	m.StepsLeft = c - 1
	Fn626(m, o, D, ae, af)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == af {
		v = D
		w = E
		x = s
		y = o
		z = K
		A = ae
		goto b
	}
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ag = 9
	aR = base.I32_div_u_s(aQ*ag+17, ag)
	F = aR
	e = N
	goto o
p:
	m.StepsLeft = c - 1
	aT = Fn627(m, F)
	a = m.M
	c = m.StepsLeft
	ah = 1
	aU = m.G1
	if aU == ah {
		v = F
		w = E
		x = s
		y = o
		z = e
		A = ah
		goto b
	}
	f = aT
	goto q
r:
	C = F
	goto s
t:
	if C != 0 {
		Y = C
		J = f
		Z = s
		aa = o
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX&31 != 12 {
		Y = C
		J = f
		Z = s
		aa = o
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = ai & -2
	O = aj
	G = ai
	h = aj
	goto u
v:
	H = O
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if H == 25612416 {
		ak = H
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if P != 0 {
		H = P
		goto P
	}
	Q = P
	goto w
x:
	m.StepsLeft = c - 1
	Fn5081(m, h, 25612416)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		v = Q
		w = f
		x = G
		y = h
		z = e
		A = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	al = f + 20
	if G&1 == 0 {
		goto Q
	}
	t = al
R:
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	b = t
	i = am
	g = base.I32_extend16_s(am)
	goto C
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	t = a3
	goto R
D:
	switch i {
	case 0:
		goto S
	case 1:
		goto d
	case 2:
		goto T
	case 3:
		goto e
	default:
	}
	switch i - 65533 {
	case 0:
		goto e
	default:
	case 2:
		goto d
	}
T:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if 0 < g {
		goto U
	}
	an = -2
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(an)
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto W
	}
	u = S
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	I = u << 2
	if I != 0 {
		goto Y
	}
Z:
	if uint32(u*9) < 2 {
		p = b
		j = u
		k = I
		l = ao
		goto a
	}
	T = u
	U = I
	V = ao
	goto E
d:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < g {
		goto aa
	}
	ba = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ba)
	p = b
	j = i
	k = g
	l = h
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < g {
		goto ab
	}
	a8 = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a8)
	p = b
	j = i
	k = g
	l = h
	goto a
S:
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	p = b
	j = i
	k = g
	l = h
	goto a
ab:
	a7 = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a7)
	p = b
	j = i
	k = g
	l = h
	goto a
aa:
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a9)
	p = b
	j = i
	k = g
	l = h
	goto a
U:
	an = 2
	goto V
W:
	u = R
	goto X
Y:
	ap = 16
	base.MemoryCopy(m, b+ap, e+ap, I)
	goto Z
F:
	m.StepsLeft = c - 1
	bd = Fn725(m, b, 2, 0)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		v = b
		w = T
		x = U
		y = V
		z = e
		A = 3
		goto b
	}
	aq = bd
	goto G
H:
	ar = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	bx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = bx
	W = bg
	goto I
J:
	m.StepsLeft = c - 1
	bi = Fn717(m, d)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = W
		w = j
		x = k
		y = l
		z = e
		A = 4
		goto b
	}
	X = bi
	goto K
L:
	m.G0 = d + 32
	m.StepsLeft = c
	return X
M:
	m.StepsLeft = c - 1
	Fn5082(m, J, 25241833)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		v = Y
		w = J
		x = Z
		y = aa
		z = e
		A = 5
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1602(m *base.Module, l0 int32, l1 int32) int32 {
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
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(b2) <= uint32(E) {
		ao = v
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[4]))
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
	if b7&1 == 0 {
		goto ah
	}
	a1 = a0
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
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = b8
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
	cv = Fn4566(m, H)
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
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	if cy <= a9 {
		as = 0
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9<<4)+uint32(_consts[6])))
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
	c9 = Fn9388(m, z, ax, ay)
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
	dt = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = dt
	goto J
K:
	dv = m.G1
	if dv == 2 {
		goto aM
	}
	S = x
	aD = Q
	aE = 25200454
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
	dO = Fn9361(m, S, aE, T)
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
	dR = Fn5045(m, aD, V)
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
	Fn5215(m, aF)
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
	ea = Fn7412(m, l)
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
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bG, bH, bI, bJ, bK, s, bL, bM, bN, bO, bP, p, l, B, aO int32
	var aP, bQ, bR, bS, bT, bU, bV, bW, d, bX, ag, C, bY, c, D, bZ int32
	var aQ, b0, b1, b2, b3, b4, b5, b6, E, b7, b8, b9, ca, cb, cc, cd int32
	var ah, ce, aR, cf, cg, F, ch, ci, aS, cj, aT, ck, aU, aV, cl, cm int32
	var cn, co, cp, aW, cq, cr, cs, ct, cu, aX, cv, n, cw, cx, ai, cy int32
	var cz, aY, cA, f, cB, t, cC, cD, cE, cF, cG, aj, cH, cI, cJ, q int32
	var aZ, a0, cK, cL, cM, cN, cO, cP, cQ, a1, cR, cS, a2, r, ak, u int32
	var cT, a3, a4, a5, cU, cV, a6, cW, cX, cY, cZ, c0, a7, G, c1, c2 int32
	var c3, c4, c5, c6, c7, al, c8, c9, da, a8, db, o, dc, am, dd, de int32
	var df, dg, dh, H, di, dj, dk, dl, an, v, a9, ba, dm, dn, do, dp int32
	var dq, dr, ds, ao, dt, du, bb, dv, w, ap, dw, bc, dx, dy, aq, dz int32
	var I, dA, ar, dB, dC, bd, dD, be, bf, dE, dF, dG, dH, dI, dJ, J int32
	var dK, dL, dM, bg, dN, e, bh, dO, K, dP, dQ, dR, dS, dT, dU, as int32
	var dV, dW, dX, L, N, O, dY, dZ, d0, d1, d2, d3, d4, P, d5, bi int32
	var d6, d7, Q, d8, bj, d9, ea, eb, ec, ed, at, au, ee, ef, eg, eh int32
	var ei, ej, av, ek, el, em, bk, en, bl, eo, ep, x, bm, eq, R, er int32
	var es, et, eu, ev, S, ew, ex, ey, ez, T, aw, ax, ay, eA, eB, eC int32
	var eD, eE, eF, eG, az, eH, eI, U, eJ, bn, bo, eK, eL, y, eM, eN int32
	var eO, eP, aA, aB, aC, eQ, eR, bp, eS, bq, eT, br, bs, bt, bu, bv int32
	var eU, eV, eW, eX, eY, eZ, V, e0, e1, e2, bw, e3, z, e4, e5, e6 int32
	var e7, e8, e9, aD, fa, fb, fc, W, X, aE, fd, fe, ff, fg, fh, fi int32
	var fj, Y, fk, bx, fl, fm, Z, fn, by, fo, fp, fq, fr, fs, aF, aG int32
	var ft, fu, fv, fw, fx, fy, aH, fz, fA, fB, fC, bz, fD, aa, fE, fF int32
	var fG, fH, fI, fJ, aI, fK, fL, fM, ab, ac, aJ, fN, fO, fP, fQ, fR int32
	var fS, fT, ad, fU, bA, fV, fW, ae, fX, bB, fY, fZ, f0, f1, f2, aK int32
	var aL, f3, f4, f5, f6, f7, f8, aM, f9, ga, gb, gc, bC, bD, gd, ge int32
	var gf, gg, gh, gi, gj, gk, aN, gl, gm, gn, gp, gq, gr, gs, gt, bE int32
	var gu, gv, gw, gx, gy, gz, gA, bF, gB, gC, gD, gE, gF, gG, gH, g int32
	var h, i, j, k, gI, gJ, gK, gL, gM, gN, A, gO, gP, gQ int32
	_, _, _ = eb, fq, f0
	af = 0
	bG = m.G1
	if bG == 2 {
		goto s
	}
	p = l0
	l = l1
	B = l2
	aO = af
	aP = af
t:
	bQ = m.G1
	if bQ == 2 {
		goto u
	}
	d = af
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	ag = aO
	C = aP
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	D = ag
z:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(d == aQ) != 0 {
		goto A
	}
	n = D
B:
	cw = m.G1
	if cw == 0 {
		goto C
	}
	ai = C
D:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	f = ai
F:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	o = p
H:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	e = n
J:
	bh = 1
	dO = m.G1
	if dO != 0 {
		goto K
	}
	K = l<<(uint(bh)%32) | bh
L:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	bl = K
N:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto O
	}
	x = base.B2i32(B == 0)
P:
	if x != 0 {
		goto Q
	}
	bm = 1
R:
	if bm != 0 {
		goto S
	}
	bC = o
	bD = x
T:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 8) != 0 {
		goto U
	}
V:
	gH = m.G1
	if gH == 0 {
		goto W
	}
g:
	m.StepsLeft = b
	return
s:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p = bL
	l = bP
	B = bM
	aO = bN
	aP = bO
	goto t
b:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = k
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	m.StepsLeft = b
	return
u:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	d = bW
	goto v
w:
	ag = 25228920
	C = l & 255
	goto x
y:
	switch C {
	case 0:
		goto g
	case 1:
		c = ag
		goto a
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	case 9:
		goto ae
	case 10:
		goto af
	case 11:
		goto ag
	case 12:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	case 15:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	case 18:
		goto an
	case 19:
		goto ao
	case 20:
		goto ap
	case 21:
		goto aq
	case 22:
		goto ar
	case 23:
		goto as
	case 24:
		goto at
	case 25:
		goto au
	case 26:
		goto av
	default:
	}
	c = 25228942
a:
	D = c
	goto z
av:
	c = 25228730
	goto a
au:
	c = 25228761
	goto a
at:
	c = 25228447
	goto a
as:
	c = 25228472
	goto a
ar:
	c = 25228812
	goto a
aq:
	c = 25228705
	goto a
ap:
	c = 25228653
	goto a
ao:
	c = 25228418
	goto a
an:
	c = 25228680
	goto a
am:
	c = 25228867
	goto a
al:
	c = 25228241
	goto a
ak:
	c = 25228560
	goto a
aj:
	c = 25228533
	goto a
ai:
	c = 25228587
	goto a
ah:
	c = 25228785
	goto a
ag:
	c = 25228364
	goto a
af:
	c = 25228899
	goto a
ae:
	c = 25228390
	goto a
ad:
	c = 25228313
	goto a
ac:
	c = 25228288
	goto a
ab:
	c = 25228842
	goto a
aa:
	c = 25228265
	goto a
Z:
	c = 25228340
	goto a
Y:
	c = 25228504
	goto a
X:
	c = 25228610
	goto a
A:
	b0 = m.G1
	if b0 == 2 {
		goto aw
	}
	E = D
ax:
	b7 = m.G1
	if b7 == 2 {
		goto ay
	}
	ah = 0
az:
	ce = m.G1
	aR = 0
	if base.B2i32(ce == aR)|base.B2i32(ah == aR) != 0 {
		goto aA
	}
	F = E
aB:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ah == 1) != 0 {
		goto aC
	}
	aT = F
aD:
	ck = m.G1
	if ck == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cv = m.G1
	if cv == 1 {
		g = p
		h = l
		i = D
		j = C
		k = 0
		goto b
	}
	n = aX
	goto B
aw:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	E = b6
	goto ax
i:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aV
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aW
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aU
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aW
	aX = 0
	goto h
ay:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ah = cd
	goto az
aA:
	m.StepsLeft = b - 1
	cf = Fn9504(m, E)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aU = E
		aV = 0
		goto i
	}
	F = cf
	goto aB
aC:
	m.StepsLeft = b - 1
	ci = Fn10571(m, F)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		aU = F
		aV = aS
		goto i
	}
	aT = ci
	goto aD
aE:
	aX = aT
	goto h
C:
	cx = base.B2i32(n == 2)
	if n == 2 {
		goto g
	}
	ai = cx
	goto D
E:
	m.StepsLeft = b - 1
	cz = Fn2327(m, p)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cA = m.G1
	if cA == aY {
		g = p
		h = l
		i = n
		j = ai
		k = aY
		goto b
	}
	f = cz
	goto F
G:
	t = 0
	cC = m.G1
	if cC == 2 {
		goto aF
	}
	q = p
	aZ = t
	a0 = t
aG:
	cK = m.G1
	if cK == 2 {
		goto aH
	}
	a1 = t
aI:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
	r = aZ
	ak = t
	u = a0
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
	a4 = ak
	a5 = t
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
aO:
	cV = m.G1
	a6 = 0
	if base.B2i32(cV == a6)|base.B2i32(a1 == a6) != 0 {
		goto aP
	}
aQ:
	cX = m.G1
	if cX == 0 {
		G = r
		goto c
	}
j:
	cY = m.G1
	if cY == 0 {
		goto aR
	}
	a7 = r
aS:
	G = a7
c:
	c1 = m.G1
	if c1 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	db = m.G1
	if db == 1 {
		g = p
		h = l
		i = n
		j = f
		k = 2
		goto b
	}
	o = a8
	goto H
aF:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aj)))
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	q = cH
	aZ = cJ
	a0 = cI
	goto aG
aU:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(al))) = q
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = r
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	a8 = 0
	goto k
aH:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a1 = cQ
	goto aI
aJ:
	cS = m.G0
	a2 = cS - 16
	m.G0 = a2
	r = -1
	ak = base.B2i32(q == 0)
	u = a2
	goto aK
aL:
	if ak != 0 {
		G = r
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+93)))
	a4 = a3
	a5 = a3 - 109
	goto aM
aN:
	switch a5 {
	case 0, 9:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aV
	default:
	}
	if a4 == 186 {
		goto j
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(u))) = 25285037
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2241(m, 21, 25215231, u)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aU
	}
	goto aQ
aR:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if cZ == 0 {
		G = r
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+68))
	a7 = c0
	goto aS
aT:
	m.G0 = u + 16
	a8 = G
	goto k
I:
	am = 0
	dd = m.G1
	if dd == 2 {
		goto aW
	}
	an = n
	v = f
	a9 = am
	ba = am
aX:
	dm = m.G1
	if dm == 2 {
		goto aY
	}
	ao = am
aZ:
	dt = m.G1
	if dt == 0 {
		goto a0
	}
	w = a9
	ap = ba
a1:
	dw = m.G1
	bc = 0
	if base.B2i32(dw == bc)|base.B2i32(ao == bc) != 0 {
		goto a2
	}
	aq = v
a3:
	dz = m.G1
	if dz == 0 {
		goto a4
	}
	I = aq
a5:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ao == 1) != 0 {
		goto a6
	}
	bd = I
a7:
	dD = m.G1
	if dD == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dN = m.G1
	if dN == 1 {
		g = o
		h = l
		i = n
		j = f
		k = 3
		goto b
	}
	e = bg
	goto J
aW:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	dj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	an = di
	v = dl
	a9 = dj
	ba = dk
	goto aX
m:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bf
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ap
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	bg = 0
	goto l
aY:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	ao = ds
	goto aZ
a0:
	du = m.G0
	bb = du - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	dv = Fn12681(m, v)
	a = m.M
	b = m.StepsLeft
	w = bb
	ap = dv
	goto a1
a2:
	m.StepsLeft = b - 1
	dx = Fn9500(m, v, ap)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		be = v
		bf = 0
		goto m
	}
	aq = dx
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	I = w + 12
	goto a5
a6:
	ar = 1
	m.StepsLeft = b - 1
	dB = Fn7618(m, ar, I, an)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == ar {
		be = I
		bf = ar
		goto m
	}
	bd = dB
	goto a7
a8:
	m.G0 = w + 16
	bg = bd
	goto l
K:
	K = l
	goto L
M:
	dQ = m.G1
	if dQ == 2 {
		goto a9
	}
	L = e
	N = 25275751
	O = K
ba:
	dY = m.G1
	if dY == 2 {
		goto bb
	}
	P = 0
bc:
	d5 = m.G1
	bi = 0
	if base.B2i32(d5 == bi)|base.B2i32(P == bi) != 0 {
		goto bd
	}
	Q = N
be:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(P == 1) != 0 {
		goto bf
	}
bg:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(P == 2) != 0 {
		goto bh
	}
bi:
	ed = m.G1
	if ed == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	en = m.G1
	if en == 1 {
		g = o
		h = K
		i = e
		j = f
		k = 4
		goto b
	}
	bl = bk
	goto N
a9:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(as)))
	dW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+8))
	L = dV
	N = dW
	O = dX
	goto ba
d:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = au
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(av))) = L
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = O
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bk = 0
	goto n
bb:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	P = d4
	goto bc
bd:
	m.StepsLeft = b - 1
	d6 = Fn9952(m, N)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		at = N
		au = 0
		goto d
	}
	Q = d6
	goto be
bf:
	m.StepsLeft = b - 1
	Fn10663(m, L)
	a = m.M
	b = m.StepsLeft
	bj = 1
	d9 = m.G1
	if d9 == bj {
		at = Q
		au = bj
		goto d
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	eb = Fn10667(m, L, Q, O)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		at = Q
		au = 2
		goto d
	}
	goto bi
bj:
	bk = O
	goto n
O:
	x = bl
	goto P
Q:
	bm = eo
	goto R
S:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 5) != 0 {
		goto bk
	}
	z = x
bl:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 6) != 0 {
		goto bm
	}
bn:
	bz = 1
	fD = m.G1
	if fD != 0 {
		goto bo
	}
	aa = o<<(uint(bz)%32) | bz
bp:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 7) != 0 {
		goto bq
	}
br:
	bC = aa
	bD = z
	goto T
bk:
	R = 0
	er = m.G1
	if er == 2 {
		goto bs
	}
	T = B
	aw = R
	ax = R
	ay = R
bt:
	eA = m.G1
	if eA == 2 {
		goto bu
	}
	az = R
bv:
	eH = m.G1
	if eH == 0 {
		goto bw
	}
	U = T
bx:
	eJ = m.G1
	bn = 0
	if base.B2i32(eJ == bn)|base.B2i32(az == bn) != 0 {
		goto by
	}
bz:
	eL = m.G1
	if eL == 0 {
		goto bA
	}
	y = U
bB:
	eM = m.G1
	if eM == 0 {
		goto bC
	}
	aA = aw
	aB = ax
	aC = ay
bD:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(az == 1) != 0 {
		goto bE
	}
	bq = y
bF:
	eT = m.G1
	if eT == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e3 = m.G1
	if e3 == 1 {
		g = o
		h = x
		i = e
		j = f
		k = 5
		goto b
	}
	z = bw
	goto bl
bs:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 16
	ev = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	ex = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = ew
	aw = ez
	ax = ex
	ay = ey
	goto bt
p:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bv
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bs
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
	bw = 0
	goto o
bu:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	az = eG
	goto bv
bw:
	if T != 0 {
		y = T
		goto bB
	}
	eI = *(*int32)(unsafe.Add(a, _consts[8]))
	U = eI
	goto bx
by:
	bo = 0
	m.StepsLeft = b - 1
	Fn5041(m, U, 25235084, bo)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		br = U
		bs = aw
		bt = ax
		bu = ay
		bv = bo
		goto p
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	eO = Fn12681(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eP = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	aA = eO
	aB = eP
	aC = eN
	goto bD
bE:
	m.StepsLeft = b - 1
	eR = Fn9478(m, aC, y, aA, aB)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eS = m.G1
	if eS == bp {
		br = y
		bs = aA
		bt = aB
		bu = aC
		bv = bp
		goto p
	}
	bq = eR
	goto bF
bG:
	bw = bq
	goto o
bm:
	e5 = m.G1
	if e5 == 2 {
		goto bH
	}
	W = e
	X = 25238377
	aE = z
bI:
	fd = m.G1
	if fd == 2 {
		goto bJ
	}
	Y = 0
bK:
	fk = m.G1
	bx = 0
	if base.B2i32(fk == bx)|base.B2i32(Y == bx) != 0 {
		goto bL
	}
	Z = X
bM:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(Y == 1) != 0 {
		goto bN
	}
bO:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(Y == 2) != 0 {
		goto bP
	}
bQ:
	fs = m.G1
	if fs == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fC = m.G1
	if fC == 1 {
		g = o
		h = z
		i = e
		j = f
		k = 6
		goto b
	}
	goto bn
bH:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 12
	e9 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(aD)))
	fb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	W = fa
	X = fb
	aE = fc
	goto bI
e:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aG
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = W
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 12
	goto q
bJ:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	Y = fj
	goto bK
bL:
	m.StepsLeft = b - 1
	fl = Fn9952(m, X)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		aF = X
		aG = 0
		goto e
	}
	Z = fl
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn10663(m, W)
	a = m.M
	b = m.StepsLeft
	by = 1
	fo = m.G1
	if fo == by {
		aF = Z
		aG = by
		goto e
	}
	goto bO
bP:
	m.StepsLeft = b - 1
	fq = Fn10667(m, W, Z, aE)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		aF = Z
		aG = 2
		goto e
	}
	goto bQ
bo:
	aa = o
	goto bp
bq:
	fF = m.G1
	if fF == 2 {
		goto bR
	}
	ab = e
	ac = 25184407
	aJ = aa
bS:
	fN = m.G1
	if fN == 2 {
		goto bT
	}
	ad = 0
bU:
	fU = m.G1
	bA = 0
	if base.B2i32(fU == bA)|base.B2i32(ad == bA) != 0 {
		goto bV
	}
	ae = ac
bW:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ad == 1) != 0 {
		goto bX
	}
bY:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(ad == 2) != 0 {
		goto bZ
	}
b0:
	f2 = m.G1
	if f2 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gc = m.G1
	if gc == 1 {
		g = aa
		h = z
		i = e
		j = f
		k = 7
		goto b
	}
	goto br
bR:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(aI)))
	fL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ab = fK
	ac = fL
	aJ = fM
	goto bS
f:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = aL
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = ab
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aJ
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	goto r
bT:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	ad = fT
	goto bU
bV:
	m.StepsLeft = b - 1
	fV = Fn9952(m, ac)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aK = ac
		aL = 0
		goto f
	}
	ae = fV
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn10663(m, ab)
	a = m.M
	b = m.StepsLeft
	bB = 1
	fY = m.G1
	if fY == bB {
		aK = ae
		aL = bB
		goto f
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	f0 = Fn10667(m, ab, ae, aJ)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		aK = ae
		aL = 2
		goto f
	}
	goto b0
U:
	ge = m.G1
	if ge == 2 {
		goto b1
	}
	aN = e
b2:
	gl = m.G1
	gm = m.G1
	if gm == 2 {
		goto b3
	}
	bE = 0
b4:
	if base.B2i32(gl == 0)|base.B2i32(bE == 0) != 0 {
		goto b5
	}
b6:
	gv = m.G1
	if gv == 0 {
		goto b7
	}
b8:
	gG = m.G1
	if gG == 1 {
		g = bC
		h = bD
		i = e
		j = f
		k = 8
		goto b
	}
	goto V
b1:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	aN = gk
	goto b2
b9:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + bF
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = aN
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + bF
	goto b8
b3:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bE = gt
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn5239(m, aN, 6, 10)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto b9
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2249(m *base.Module, l0 int32, l1 int32) {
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
	Fn2247(m, b, e)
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
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	z = base.B2i32(aV == 0)
	goto y
z:
	if z != 0 {
		ad = z
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[10]))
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
	a2 = 28480488
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = a3 - L
	a4 = 28480524
	a5 = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ab
	ac = ab
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2247(m, b, d)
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
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	F = base.B2i32(bn == 0)
	goto X
Y:
	if F != 0 {
		ao = F
		ap = u
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bu = 28480488
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bv - N
	bw = 28480524
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	am = bx - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = am
	an = am
	goto ad
af:
	bz = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn2443(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = 25180852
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
	S = 25180807
	goto af
l:
	U = 0
	m.StepsLeft = b - 1
	Fn2241(m, 21, r, U)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96601
	*(*int32)(unsafe.Add(a, uint32(c))) = 25261319
	goto o
p:
	m.StepsLeft = b - 1
	Fn2241(m, 21, 25302986, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96605
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25261319
	n = 21
	o = c + 48
	goto v
w:
	m.StepsLeft = b - 1
	Fn2241(m, 21, 25302986, o)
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
	Fn2324(m, d, 21)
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
	Fn2241(m, 21, 25303073, A)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96609
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25261319
	B = c + 16
	goto H
I:
	m.StepsLeft = b - 1
	Fn2241(m, 21, 25302986, B)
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
	Fn2324(m, d, 25)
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
	Fn2389(m, u)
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
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aN, aO, aP, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, b, f, q, S, ak, T, U, al, V, W, a2, a3, a4, a5, a6 int32
	var a7, a8, w, a9, ba, am, bb, x, g, bc, y, j, an, z, ao, X int32
	var ap, bd, be, bf, aq, bg, bh, Y, ar, Z, bi, bj, A, as, bk, B int32
	var C, l, n, o, bl, at, bm, bn, r, bo, au, bp, av, bq, D, aw int32
	var ax, E, F, G, H, I, br, ay, az, aA, bs, J, K, L, s, t int32
	var bt, bu, aB, bv, N, bw, aa, h, bx, by, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, O, p, k, u, P, Q, bz, ab, bA, v, bB, R int32
	var bC, bD, ac, bE, bF, bG, aM, ad, ae, af, ag, ah, ai, aj, bH, bI int32
	var bJ, bK, bL, bM, e, bN, bO, bP int32
	i = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	b = l0
	f = l1
	q = l2
	S = l3
	ak = i
	T = i
	U = i
	al = i
	V = i
	W = i
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	w = i
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	x = ak
	g = al
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	B = x
	C = T
	l = U
	n = V
	o = W
o:
	bl = m.G1
	at = 0
	if base.B2i32(bl == at)|base.B2i32(w == at) != 0 {
		goto p
	}
	r = B
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	aw = C
	ax = l
s:
	E = r
	F = aw
	G = ax
	H = n
	I = o
b:
	br = m.G1
	if br == 0 {
		goto t
	}
	J = E
	K = F
	L = G
	s = H
	t = I
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
	N = J
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	aI = b
	aJ = N
	aK = K
	aL = L
y:
	O = aI
	p = aJ
	k = aK
	u = aL
	P = s
	Q = t
c:
	bz = m.G1
	if bz == 0 {
		goto z
	}
	ab = O
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	ac = u
C:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(w == 2) != 0 {
		goto D
	}
a:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 40
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aS
	f = a1
	q = aT
	S = aU
	ak = aV
	T = aW
	U = aX
	al = aY
	V = aZ
	W = a0
	goto i
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aj
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ai
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 40
	m.StepsLeft = c
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	w = a8
	goto k
l:
	ba = m.G0
	am = ba - 16
	m.G0 = am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	x = base.B2i32(bb == 0)
	g = am
	goto m
n:
	if x != 0 {
		E = x
		F = T
		G = U
		H = V
		I = W
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	j = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = 0
	z = j + 1
	ao = base.B2i32(uint32(z) < 2)
	if ao == an {
		goto F
	}
	ar = an
	Z = ao
G:
	if z == ar {
		j = z
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bj = base.I32_div_u_s(y, bi)
	if j == bj {
		j = z
		goto e
	}
	A = j + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bk = base.B2i32(uint32(as) < uint32(A))
	if uint32(as) < uint32(A) {
		E = bk
		F = j
		G = A
		H = Z
		I = y
		goto b
	}
	B = g + 7
	C = g + 8
	l = A
	n = Z
	o = y
	goto o
F:
	X = 1
	ap = j - X
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be = base.I32_div_u_s(bd, int32(5))
	bf = base.I32_rem_u_s(ap, be+X)
	aq = ap - bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = base.I32_div_u_s(y, bg)
	if aq+X == bh {
		goto H
	}
	Y = 2
I:
	ar = aq + Y
	Z = Y
	goto G
H:
	Y = 3
	goto I
p:
	m.StepsLeft = c - 1
	bm = Fn2689(m, b, l, B, C)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ad = b
		ae = B
		af = C
		ag = l
		ah = n
		ai = o
		aj = 0
		goto d
	}
	r = bm
	goto q
r:
	if r != 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	bp = base.B2i32(au != 4)
	if au != 4 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = base.B2i32(av != f)
	if av != f {
		E = bq
		F = bp
		G = l
		H = n
		I = o
		goto b
	}
	O = b
	p = 101
	k = 0
	u = l
	P = n
	Q = o
	goto c
f:
	D = 0
	if r != 0 {
		O = b
		p = r
		k = D
		u = D
		P = n
		Q = o
		goto c
	}
	aw = D
	ax = D
	goto s
t:
	ay = 0
	if q != 0 {
		goto J
	}
	az = 2
K:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)+220))
	J = aA
	K = g + 12
	L = ay
	s = bs
	t = az
	goto u
J:
	az = ay
	goto K
v:
	m.StepsLeft = c - 1
	bu = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, f, K, t)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bv = m.G1
	if bv == aB {
		ad = b
		ae = J
		af = K
		ag = L
		ah = s
		ai = t
		aj = aB
		goto d
	}
	N = bu
	goto w
x:
	if N == 0 {
		goto L
	}
	O = b
	p = N
	k = 0
	u = L
	P = s
	Q = t
	goto c
g:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 16711935
	aH = base.I32_rotr(aF&aG, int32(8))
	aI = aH
	aJ = 0
	aK = h
	aL = aH | base.I32_rotr(aF, int32(24))&aG
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aC
	if f == 1 {
		goto N
	}
	aD = 0
O:
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(aD)
	aE = aC
	goto g
L:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bx != f {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)+56))
	aE = by
	goto g
N:
	aD = 100
	goto O
z:
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	ab = base.B2i32(q == 0)
	goto A
B:
	if ab == 0 {
		goto P
	}
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+72))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if bB&32 != 0 {
		goto Q
	}
	ac = v
	goto C
P:
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	goto a
Q:
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(R)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(R)+128))
	*(*int32)(unsafe.Add(a, uint32(R)+128)) = bD - 1
	goto a
D:
	m.StepsLeft = c - 1
	Fn2309(m, ac)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ad = ab
		ae = p
		af = k
		ag = ac
		ah = P
		ai = Q
		aj = 2
		goto d
	}
	goto a
E:
	m.G0 = g + 16
	if p != 101 {
		goto R
	}
	aM = 0
S:
	m.StepsLeft = c
	return aM
R:
	aM = p
	goto S
}
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, b int32
	var f, n, ac, ad, I, ae, J, a3, a4, a5, a6, a7, a8, a9, r, ba int32
	var bb, af, ag, s, K, k, bc, ah, t, L, bd, ai, be, bf, bg, u int32
	var v, w, x, bh, aj, bi, bj, y, bk, bl, ak, al, N, am, an, bm int32
	var O, ao, ap, bn, aq, z, h, o, A, bo, bp, bq, B, br, bs, ar int32
	var bt, C, bu, P, bv, bw, as, at, au, D, av, aw, bx, ax, ay, l int32
	var az, by, aA, aB, E, i, bz, bA, bB, F, bC, bD, bE, Q, aC, aD int32
	var aE, bF, bG, R, bH, aF, G, bI, S, T, U, V, W, bJ, bK, bL int32
	var bM, bN, bO, e, bP, bQ, bR int32
	var X, bS, bT, aG, aH, bU, g, aI, aJ, p, Y, bV, aK, aL, bW, aM int64
	var H, aN, q, Z, aO, aP, bX, aa, ab int64
	j = 0
	X = 0
	aQ = m.G1
	if aQ == 2 {
		goto d
	}
	b = l0
	f = l1
	n = l2
	ac = j
	ad = j
	I = j
	aG = X
	ae = j
	aH = X
	J = j
e:
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	r = j
g:
	ba = m.G1
	if ba == 0 {
		goto h
	}
	s = ac
	K = ad
	g = aG
	k = ae
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	t = s
	L = K
	p = aH
	Y = X
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	u = t
	v = L
	w = I
	x = J
m:
	bh = m.G1
	aj = 0
	if base.B2i32(bh == aj)|base.B2i32(r == aj) != 0 {
		goto n
	}
	y = u
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	ak = v
q:
	al = y
	N = ak
	am = w
	an = x
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	z = al
	h = N
	o = am
	A = an
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	B = z
	q = g
	Z = p
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	C = B
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
z:
	P = C
	aO = q
	aP = Z
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	D = P
	av = h
	aw = o
C:
	bx = m.G1
	if D != 0 {
		goto D
	}
	ax = 1
E:
	if ax != 0 {
		goto F
	}
	aE = D
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
I:
	R = aE
c:
	bH = m.G1
	if bH != 0 {
		goto J
	}
	aF = 0
K:
	G = aF
a:
	bI = m.G1
	if bI == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	bS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bT = *(*int64)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aV
	f = a2
	n = aW
	ac = aX
	ad = aY
	I = aZ
	aG = bS
	ae = a0
	aH = bT
	J = a1
	goto e
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = W
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = V
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 48
	m.StepsLeft = c
	return 0
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	r = a9
	goto g
h:
	bb = m.G0
	af = bb - 16
	m.G0 = af
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = base.B2i32(ag == 0)
	K = ag
	g = bU
	k = af
	goto i
j:
	if s != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
		aI = base.I64_extend_i32_s(ah)
		aJ = base.I64_rem_s(g, aI)
		t = base.B2i32(aJ != 0)
		L = ah
		p = aJ
		Y = aI
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(f) + g
	*(*int32)(unsafe.Add(a, uint32(n))) = K + base.I32_wrap_i64(g)
	R = s
	goto c
l:
	if t != 0 {
		al = t
		N = L
		am = I
		an = J
		goto r
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aK = bV - g
	if aK < Y {
		goto M
	}
	aL = Y
N:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = bg
	v = ai
	w = base.I32_wrap_i64(aL)
	x = bf
	goto m
M:
	aL = aK
	goto N
n:
	m.StepsLeft = c - 1
	bi = m.T0[x].(func(*base.Module, int32, int32, int32, int64) int32)(m, v, u, w, g)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		S = u
		T = v
		U = w
		aa = g
		ab = p
		V = x
		W = 0
		goto b
	}
	y = bi
	goto o
p:
	if y != 0 {
		G = y
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = bl
	goto q
s:
	O = base.I32_wrap_i64(p)
	ao = N - O
	ap = base.B2i32(ao < f)
	if ap != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
		z = aq
		h = ao
		o = O
		A = base.B2i32(aq < f)
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + bn
	bW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW + base.I64_extend_i32_s(f)
	R = ap
	goto c
u:
	if A == 0 {
		goto O
	}
	if z < 64 {
		goto P
	}
	aM = base.I64_extend_i32_s(z) << 1
Q:
	H = aM
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = H << 1
	if H < base.I64_extend_i32_s(f) {
		H = aN
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = bq
	q = H
	Z = aN
	goto v
O:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = bp
	aO = g
	aP = p
	goto A
P:
	aM = 128
	goto Q
w:
	m.StepsLeft = c - 1
	bs = Fn2259(m, B, q)
	a = m.M
	c = m.StepsLeft
	ar = 1
	bt = m.G1
	if bt == ar {
		S = B
		T = h
		U = o
		aa = q
		ab = Z
		V = A
		W = ar
		goto b
	}
	C = bs
	goto x
y:
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
		*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(q)
		goto z
	}
	G = 7
	goto a
B:
	if h != 0 {
		goto S
	}
	at = o
T:
	bX = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX + base.I64_extend_i32_s(h)
	au = f - h
	D = base.B2i32(au <= 0)
	av = au
	aw = at
	goto C
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = bw + o
	base.MemoryCopy(m, P, as, h)
	at = as
	goto T
D:
	ax = bx
	goto E
F:
	ay = D
	l = av
	az = aw
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = m.G1
	if by == 0 {
		goto V
	}
	E = ay
	i = az
W:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
	F = E
Y:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
	aD = F
aa:
	aE = aD
	goto G
V:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l < aA {
		goto ab
	}
	aB = aA
ac:
	E = k + 12
	i = aB
	goto W
ab:
	aB = l
	goto ac
X:
	m.StepsLeft = c - 1
	bA = Fn2860(m, b, i, E)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		S = E
		T = l
		U = i
		aa = aO
		ab = aP
		V = A
		W = 2
		goto b
	}
	F = bA
	goto Y
Z:
	if F != 0 {
		G = F
		goto a
	}
	if i != 0 {
		goto ad
	}
ae:
	Q = l - i
	aC = base.B2i32(0 < Q)
	if 0 < Q {
		ay = aC
		l = Q
		az = i
		goto U
	}
	aD = aC
	goto aa
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	base.MemoryCopy(m, bD+(f-l), bE, i)
	goto ae
H:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	goto I
J:
	aF = R
	goto K
L:
	m.G0 = k + 16
	m.StepsLeft = c
	return G
}
func Fn3095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ag = 25294169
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
	Fn2261(m, ah, ag, N)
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
	b3 = Fn2479(m, b2, p, i)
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
	Fn3072(m, d, 25312108, P)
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
	aj = 25294169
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
	Fn2261(m, ak, aj, S)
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
	cL = Fn2479(m, cK, q, i)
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
	Fn3072(m, d, 25312108, U)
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
	am = 25294169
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
	Fn2261(m, an, am, X)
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
	dt = Fn2479(m, ds, r, i)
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
	Fn3072(m, d, 25312108, Z)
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
	ap = 25294169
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
	Fn2261(m, aq, ap, ac)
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
	eb = Fn2479(m, ea, ad, i)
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
	Fn3072(m, d, 25312108, b)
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
func Fn3126(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, aL, n, o int32
	var O, P, Q, R, S, aM, aN, aO, aP, aQ, aR, aS, i, aT, aU, w int32
	var aV, T, U, b, V, W, X, j, x, aW, I, J, aX, aY, Y, aZ int32
	var p, y, a0, Z, a1, a2, a3, z, a4, aa, ab, A, q, a5, B, a6 int32
	var a7, ac, a8, ad, ae, af, a9, ag, C, d, ba, bb, ah, e, D, bc int32
	var bd, be, ai, bf, aj, ak, al, E, bg, bh, bi, r, bj, bk, F, bl int32
	var bm, G, bn, bo, bp, K, bq, br, am, bs, bt, an, ao, ap, aq, L int32
	var bu, bv, H, bw, bx, k, l, by, ar, as, at, au, bz, bA, av, aw int32
	var N, ax, ay, bB, az, bC, s, t, u, v, bD, bE, bF, bG, bH, bI int32
	var g, bJ, bK, bL int32
	_, _ = br, bs
	h = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	n = l0
	o = l1
	O = h
	P = h
	Q = h
	R = h
	S = h
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	i = h
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	U = P
	b = Q
	V = S
j:
	W = O
	X = U
	j = R
	x = V
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = m.G1
	if aW == 0 {
		goto l
	}
	p = W
	y = X
m:
	a0 = m.G1
	Z = 0
	if base.B2i32(a0 == Z)|base.B2i32(i == Z) != 0 {
		goto n
	}
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	z = y
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	A = p
	q = z
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	B = A
u:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	ad = q
w:
	ae = B
	af = ad
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	C = ae
	d = af
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	e = C
	D = j
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	E = D
D:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
F:
	bi = m.G1
	if bi == 0 {
		k = e
		l = E
		goto b
	}
	r = E
c:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	F = e
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	G = F
J:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	K = G
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	ao = K
	ap = r
N:
	aq = ao
	L = ap
O:
	bu = m.G1
	if bu == 0 {
		goto P
	}
	H = aq
Q:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	k = H
	l = L
b:
	by = m.G1
	if by == 0 {
		goto T
	}
	as = k
	at = d
	au = l
U:
	bz = m.G1
	if bz == 0 {
		goto V
	}
	av = at
W:
	aw = as
	N = av
	ax = au
	ay = x
X:
	bB = m.G1
	if N != 0 {
		goto Y
	}
	az = 1
Z:
	if az == 0 {
		W = aw
		X = N
		j = ax
		x = ay
		goto k
	}
	bC = m.G1
	if bC == 0 {
		goto aa
	}
ab:
	m.StepsLeft = c
	return
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = aF
	o = aL
	O = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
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
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 28
	m.StepsLeft = c
	return
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = aS
	goto h
i:
	aU = m.G0
	w = aU + -64
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = n
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	T = aV + 83
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = T
	U = T
	b = w
	V = 0
	goto j
l:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	J = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if J == I {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if aX <= 0 {
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+20)))
	if aY&64 != 0 {
		Y = 3
		goto ac
	}
d:
	Y = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	p = aZ
	y = b + 36
	goto m
n:
	m.StepsLeft = c - 1
	Fn3347(m, y, p)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		s = p
		t = y
		u = j
		v = 0
		goto a
	}
	goto o
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = base.B2i32(a3 == 0)
	goto q
r:
	if z != 0 {
		as = p
		at = z
		au = j
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1469
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1497
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 36
	ab = *(*int32)(unsafe.Add(a, uint32(o)+28))
	A = base.B2i32(ab == aa)
	q = ab
	goto s
t:
	if A != 0 {
		ae = A
		af = q
		goto x
	}
	B = b + 8
	goto u
v:
	m.StepsLeft = c - 1
	a7 = Fn2471(m, B, q)
	a = m.M
	c = m.StepsLeft
	ac = 1
	a8 = m.G1
	if a8 == ac {
		s = B
		t = q
		u = j
		v = ac
		goto a
	}
	ad = a7
	goto w
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = base.B2i32(ag == 0)
	d = ag
	goto z
A:
	if C != 0 {
		k = C
		l = j
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = ah
	D = base.B2i32(ah == 0)
	goto B
C:
	if D != 0 {
		r = D
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(bd) <= uint32(d) {
		goto ad
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(be) <= uint32(d) {
		goto ae
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(d) < uint32(bf)) {
		aj = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aj
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = d
		k = e
		l = aj
		goto b
	}
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+552))
	al = base.B2i32(ak == 0)
	if ak == 0 {
		r = al
		goto c
	}
	E = al
	goto D
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = d
	k = e
	l = ai
	goto b
E:
	m.StepsLeft = c - 1
	Fn2247(m, e, d)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		s = e
		t = d
		u = E
		v = 2
		goto a
	}
	goto F
G:
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	F = base.B2i32(bk == 0)
	goto H
I:
	if F != 0 {
		aq = F
		L = r
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	G = bm
	goto J
K:
	m.StepsLeft = c - 1
	bo = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = G
		t = d
		u = r
		v = 3
		goto a
	}
	K = bo
	goto L
M:
	br = 28480488
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = am - K
	bs = 28480524
	bt = *(*int32)(unsafe.Add(a, _consts[12]))
	an = bt - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = an
	ao = an
	ap = am
	goto N
P:
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
	H = bv
	goto Q
R:
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		s = H
		t = d
		u = L
		v = 4
		goto a
	}
	goto S
T:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aw = k
	N = ar
	ax = l
	ay = x + ar
	goto X
V:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	av = bA
	goto W
Y:
	az = bB
	goto Z
aa:
	m.G0 = b - -64
	goto ab
}
func Fn3352(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = Fn3288(m, al, d, j, -1)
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
	bq = Fn2519(m, k, j)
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
	bu = base.B2i32(ar != 1439)
	if ar != 1439 {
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
	bB = Fn3396(m, c, H)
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
	bG = Fn3396(m, c, J)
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
	bO = Fn3396(m, c, O)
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
	bW = Fn3014(m, c, d)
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
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, aK, aL, c, g int32
	var h, P, Q, R, S, aM, aN, aO, aP, aQ, aR, aS, v, aT, T, U int32
	var w, x, y, aU, aV, V, W, aW, aX, z, n, o, k, aY, X, aZ int32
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
	au = at
	R = j
	S = j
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
	H = au
	o = R
	k = y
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
	au = br
	R = aJ
	S = aK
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
	V = w * 96
	aw = base.I64_extend_i32_u(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = V
	n = W
	H = aw
	o = aX
	k = aV
	I = aw | 16
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn2272(m, o, I)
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
	Fn2248(m, o, g)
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
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&7<<1)+uint32(_consts[15]))))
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
func Fn3492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, bw, g, am, F int32
	var an, ao, k, bx, by, bz, bA, bB, bC, bD, l, bE, ap, aq, ar, h int32
	var as, P, bF, at, bG, bH, au, Q, R, S, bI, av, aw, bJ, bK, ax int32
	var bL, bM, ay, d, T, f, bN, az, n, U, bO, bP, bQ, aA, aB, aC int32
	var aD, V, W, X, bR, bS, bT, bU, bV, bW, aE, bX, bY, J, K, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, aF, b7, b8, aG, b9, ca, cb, cc, cd int32
	var ce, cf, cg, aH, ch, ci, cj, Y, aI, ck, aJ, G, r, c, cl, L int32
	var cm, aK, cn, co, o, p, cp, cq, aL, cr, cs, aM, ct, s, cu, cv int32
	var cw, cx, i, cy, aN, N, aO, aP, cz, aQ, aR, aS, cA, aT, Z, cB int32
	var cC, O, aa, aU, ab, cD, cE, ac, ad, ae, af, cF, aV, cG, aW, aX int32
	var aY, aZ, cH, ag, a0, a1, a2, cI, a3, cJ, cK, cL, cM, cN, a4, cO int32
	var cP, t, ah, cQ, cR, cS, cT, cU, cV, cW, ai, cX, cY, a5, cZ, H int32
	var a6, a7, c0, a8, c1, c2, c3, c4, c5, aj, c6, a9, c7, e, ak, c8 int32
	var c9, da, db, ba, dc, bb, al, dd, bc, de, df, bd, be, I, dg, bf int32
	var bg, bh, bi, dh, di, dj, dk, dl, dm, bj, dn, do, dp, dq, u, v int32
	var w, x, y, z, A, dr, ds, dt, du, dv, dw, q, dx, dy, dz int32
	var dA, B, C, bk, bl, D int64
	E = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	g = l0
	am = l1
	F = l2
	an = E
	ao = E
	k = E
	B = 0
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	l = E
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	h = am
	as = E
	P = an
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	R = P
	S = ao
o:
	bI = m.G1
	av = 0
	if base.B2i32(bI == av)|base.B2i32(l == av) != 0 {
		goto p
	}
	ax = S
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	ay = h
s:
	d = ay
	T = R
	f = ax
e:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	n = F
	U = T
u:
	bO = m.G1
	if bO == 0 {
		goto v
	}
	W = n
	X = U
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aJ = X
y:
	G = d
	r = W
	c = aJ
c:
	cl = m.G1
	if cl != 0 {
		goto z
	}
	L = base.B2i32(f == 0)
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	o = L
	p = r
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	aM = g
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	s = aM
I:
	cu = m.G1
	if cu != 0 {
		goto J
	}
	C = base.I64_extend_i32_s(c) + 1
K:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
	i = k
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	ae = o
	af = p
O:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(l == 4) != 0 {
		goto P
	}
Q:
	aW = s
	aX = ae
	aY = af
	aZ = i
	bk = C
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
	ag = aW
	a0 = aX
	a1 = aY
	a2 = aZ
	bl = bk
T:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 32
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int64)(unsafe.Add(a, uint32(j)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = br
	am = bw
	F = bs
	an = bt
	ao = bu
	k = bv
	B = dA
	goto i
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = A
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = D
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 32
	m.StepsLeft = b
	return
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	l = bD
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	ar = 514
	h = ap
	as = aq
	P = base.B2i32(aq&ar != ar)
	goto m
n:
	if P != 0 {
		goto W
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	bG = base.B2i32(at != 1)
	if at == 1 {
		bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
		d = h
		T = bG
		f = bH
		goto e
	}
W:
	au = 0
	Q = as & 1
	if Q != 0 {
		d = h
		T = Q
		f = au
		goto e
	}
	R = Q
	S = au
	goto o
p:
	aw = 1
	m.StepsLeft = b - 1
	bJ = Fn2265(m, h, aw)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aw {
		u = g
		v = h
		w = F
		x = R
		y = S
		z = k
		D = B
		A = 0
		goto b
	}
	ax = bJ
	goto q
r:
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = bM
	goto s
t:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	n = az
	U = base.B2i32(az&2 == 0)
	goto u
v:
	if U != 0 {
		goto X
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bP == 1 {
		bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
		G = d
		r = n
		c = bQ
		goto c
	}
X:
	if n&16 != 0 {
		goto Y
	}
	aD = 0
	V = n & 1
	if V != 0 {
		G = d
		r = V
		c = aD
		goto c
	}
	W = V
	X = aD
	goto w
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = base.B2i32(n&1024 == 0)
	if n&1024 == 0 {
		G = d
		r = aB
		c = aA
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aC
	r = aB
	c = aA + aC
	goto c
x:
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	J = d
	K = 1
aa:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	aF = 0
ac:
	if base.B2i32(bZ == 0)|base.B2i32(aF == 0) != 0 {
		goto ad
	}
	aG = K
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = 1
	ck = m.G1
	if ck == aI {
		u = g
		v = d
		w = W
		x = X
		y = f
		z = k
		D = B
		A = aI
		goto b
	}
	aJ = Y
	goto y
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	J = bX
	K = bY
	goto aa
ag:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	Y = 0
	goto d
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aF = b6
	goto ac
ad:
	m.StepsLeft = b - 1
	b7 = Fn2265(m, J, K)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ag
	}
	aG = b7
	goto ae
af:
	if aG != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(J)+12))
		Y = ca
		goto d
	}
	Y = 0
	goto d
z:
	L = G
	goto A
B:
	if L != 0 {
		aW = g
		aX = L
		aY = r
		aZ = k
		bk = B
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	o = aK
	p = base.B2i32(c < co)
	goto C
D:
	if p != 0 {
		s = g
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 18
	goto E
F:
	aL = 1
	m.StepsLeft = b - 1
	cr = Fn2320(m, o, 25252527, -1, aL, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aL {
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
	aM = cr
	goto G
H:
	m.StepsLeft = b
	return
J:
	C = B
	goto K
L:
	m.StepsLeft = b - 1
	cw = Fn2256(m, C)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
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
	i = cw
	goto M
N:
	if i == 0 {
		ag = s
		a0 = o
		a1 = p
		a2 = i
		bl = C
		goto T
	}
	if c <= 0 {
		ac = o
		ad = p
		goto f
	}
	aN = 0
	if c != 1 {
		goto ah
	}
	aa = aN
ai:
	aU = aa + i
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+f))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[16]))))
	cE = ab & (cD ^ -1 | 223)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cE)
	ac = ab
	ad = aU
f:
	ae = ac
	af = ad
	goto O
ah:
	N = aN
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = N + f
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[16]))))
	aQ = -1
	aR = 223
	aS = N + i
	cA = aP & (cz ^ aQ | aR)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cA)
	aT = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aT))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[16]))))
	cC = Z & (cB ^ aQ | aR)
	*(*uint8)(unsafe.Add(a, uint32(aS+aT))) = uint8(cC)
	O = N + 2
	if c&2147483646 != O {
		N = O
		goto aj
	}
	if c&1 == 0 {
		ac = O
		ad = Z
		goto f
	}
	aa = O
	goto ai
P:
	aV = 1
	m.StepsLeft = b - 1
	Fn2405(m, s, i, c, aV, 1422)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aV {
		u = s
		v = ae
		w = af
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
	a3 = 0
	cJ = m.G1
	if cJ == 2 {
		goto ak
	}
	t = ag
	ah = a3
al:
	cQ = m.G1
	if cQ == 2 {
		goto am
	}
	ai = a3
an:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+17)))
	H = a5
	a6 = base.B2i32(cZ&144 == 0)
ap:
	if a6 != 0 {
		goto aq
	}
	a7 = 1
ar:
	if a7 != 0 {
		goto as
	}
at:
	c4 = m.G1
	if c4 == 0 {
		goto au
	}
av:
	aj = H
aw:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
	e = t
	ak = aj
ay:
	c8 = m.G1
	if c8 == 0 {
		goto az
	}
	al = ak
aA:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(ai == 1) != 0 {
		goto aB
	}
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
a:
	dq = m.G1
	if dq == 1 {
		u = ag
		v = a0
		w = a1
		x = c
		y = f
		z = a2
		D = bl
		A = 5
		goto b
	}
	goto V
ak:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(a4)))
	cP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	t = cO
	ah = cP
	goto al
g:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bi
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	goto a
am:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ai = cW
	goto an
ao:
	H = ah
	a6 = ah
	goto ap
aq:
	a7 = cX
	goto ar
as:
	c0 = m.G1
	a8 = 0
	if base.B2i32(c0 == a8)|base.B2i32(ai == a8) != 0 {
		goto aE
	}
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	goto at
aE:
	m.StepsLeft = b - 1
	Fn2321(m, H)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bg = t
		bh = H
		bi = 0
		goto g
	}
	goto aF
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = c3
	goto aw
au:
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(c5)
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+83)))
	e = a9
	ak = c7
	goto ay
az:
	if ak != 0 {
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if c9 != 0 {
		goto a
	}
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < db {
		goto aH
	}
aI:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ba)
	dc = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = dc + 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if bb == ba {
		goto a
	}
	al = bb
	goto aA
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto aI
aB:
	m.StepsLeft = b - 1
	Fn2316(m, al, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	de = m.G1
	if de == bc {
		bg = e
		bh = al
		bi = bc
		goto g
	}
	goto aC
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 7
	be = *(*int32)(unsafe.Add(a, uint32(bd)+164))
	if be == 0 {
		goto a
	}
	I = be
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 7
	dg = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = dg + 1
	bf = *(*int32)(unsafe.Add(a, uint32(I)+164))
	if bf != 0 {
		I = bf
		goto aJ
	}
	goto a
	goto a
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, h, k, l, H int32
	var I, aq, ar, as, at, au, av, aw, n, ax, J, K, b, o, ay, L int32
	var az, aA, s, aB, aC, aD, aE, N, aF, t, O, aG, P, Q, aH, R int32
	var u, S, v, T, U, V, W, aI, X, aJ, aK, w, x, i, Y, Z int32
	var c, aa, aL, e, aM, ab, aN, aO, aP, aQ, ac, p, y, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, q, z, A, a0, a1, a2, B, a3, a4, a5 int32
	var C, a6, ad, a7, a8, D, E, F, G, a9, ba, bb, bc, bd, be, j int32
	var bf, bg, bh int32
	var ae, f, af int64
	r = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	k = l1
	l = l2
	H = r
	I = r
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	n = r
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	b = H
	o = I
h:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(n == L) != 0 {
		goto i
	}
	s = k
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	q = s
	z = l
	A = o
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
n:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	a4 = m.G1
	if a4 == 0 {
		goto a
	}
q:
	a5 = m.G1
	if a5 != 0 {
		goto r
	}
	C = b | 1
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	m.StepsLeft = d
	return
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = al
	k = ap
	l = am
	H = an
	I = ao
	goto d
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = G
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = d
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto f
g:
	J = m.G0
	K = J + -64
	m.G0 = K
	b = K
	o = J + -48
	goto h
i:
	m.StepsLeft = d - 1
	az = Fn3577(m, h, k, l, o)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		D = k
		E = l
		F = o
		G = 0
		goto b
	}
	s = az
	goto j
k:
	if s != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if aC != 0 {
		goto w
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aE == 0 {
		goto x
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 464269060800000 <= uint64(ae) {
		goto y
	}
	af = base.I64_div_u_s(ae+43200000, int64(86400000))
	O = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(af), float64(32044.75)), float64(36524.25)))
	aG = base.I32_div_s(O+48, int32(-4))
	P = base.I32_wrap_i64(af) + O + aG + 1498
	Q = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(P), float64(-122.1)), float64(365.25)))
	aH = base.I32_div_u_s(Q&32767*36525, int32(100))
	R = P - aH
	u = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(R), float64(30.6001)))
	if u < 14 {
		goto z
	}
	S = -13
A:
	v = S + u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(u), float64(30.6001)))
	if 2 < v {
		goto B
	}
	T = -4715
C:
	U = v
	V = Q + T
	W = b + 24
D:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aI)
	X = U
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = X
	x = aJ
	i = aK
F:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(Y)
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(Z)
	c = 10
	aa = base.I32_div_s(x, c)
	aL = base.I32_rem_s(aa, c)
	e = 48
	aM = aL + e
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aM)
	ab = base.I32_div_s(w, c)
	aN = base.I32_rem_s(ab, c)
	aO = aN + e
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aO)
	aP = x - aa*c + e
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aP)
	aQ = w - ab*c + e
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aQ)
	ac = i >> 31
	p = i ^ ac - ac
	y = base.I32_div_u_s(p, c)
	aR = base.I32_rem_u_s(y, c)
	aS = aR | e
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aS)
	aT = base.I32_div_u_s(p, int32(100))
	aU = base.I32_rem_u_s(aT, c)
	aV = aU | e
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aV)
	aW = base.I32_div_u_s(p, int32(1000))
	aX = base.I32_rem_u_s(aW, c)
	aY = aX | e
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aY)
	aZ = p - y*c | e
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aZ)
	q = base.B2i32(Y <= i)
	z = i
	A = y
	goto l
w:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = aD
	goto E
x:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294969296
	N = 1
	U = N
	V = N
	W = b + 32
	goto D
y:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aF)
	t = 0
	w = t
	x = t
	i = t
	goto F
z:
	S = -1
	goto A
B:
	T = -4716
	goto C
m:
	if q != 0 {
		goto q
	}
	a1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
	goto n
o:
	B = 1
	m.StepsLeft = d - 1
	Fn2405(m, h, b, 11, B, -1)
	a = m.M
	d = m.StepsLeft
	a3 = m.G1
	if a3 == B {
		D = q
		E = z
		F = A
		G = B
		goto b
	}
	goto p
r:
	C = q
	goto s
t:
	ad = 1
	m.StepsLeft = d - 1
	Fn2405(m, h, C, 10, ad, -1)
	a = m.M
	d = m.StepsLeft
	a7 = m.G1
	if a7 == ad {
		D = C
		E = z
		F = A
		G = 2
		goto b
	}
	goto a
u:
	m.G0 = b - -64
	goto v
}
func Fn3650(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, h, K, X, Y int32
	var L, aP, aQ, aR, aS, aT, aU, aV, e, aW, Z, v, N, aX, aa, ab int32
	var ac, c, ad, aY, aZ, ae, w, f, o, a0, a1, x, a2, af, a3, ag int32
	var a4, a5, y, a6, a7, z, a8, a9, ah, ba, O, bb, bc, bd, be, bf int32
	var ai, aj, ak, A, bg, bh, s, bi, bj, bk, al, P, am, an, Q, bl int32
	var ao, B, R, bm, ap, aq, ar, d, as, bn, bo, at, C, g, p, bp int32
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
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = aK
	K = aO
	X = aL
	Y = aN
	L = aM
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	y = base.B2i32(a5 == 0)
	goto N
O:
	if y != 0 {
		ak = y
		A = o
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bc = 28480488
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bd - O
	be = 28480524
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = bf - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ai
	aj = ai
	goto T
V:
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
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
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	E = base.B2i32(bu == 0)
	goto ak
al:
	if E != 0 {
		ax = E
		G = p
		goto ar
	}
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bB = 28480488
	bC = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bC - S
	bD = 28480524
	bE = *(*int32)(unsafe.Add(a, _consts[12]))
	av = bE - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = av
	aw = av
	goto aq
as:
	bG = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	I = base.B2i32(bN == 0)
	goto t
u:
	if I != 0 {
		aD = I
		aE = H
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bU = 28480488
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bV - V
	bW = 28480524
	bX = *(*int32)(unsafe.Add(a, _consts[12]))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = aB
	aC = aB
	goto z
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aN, aO, aP, aQ, aR, q, aS, aT, aU, aV, aW, aX, T, f, ai int32
	var p, aj, s, aY, aZ, a0, a1, a2, a3, a4, g, a5, a6, v, a7, c int32
	var t, a8, ak, a9, al, ba, bb, w, bc, am, an, bd, U, x, be, ao int32
	var bf, bg, ap, y, z, bh, A, V, aq, bi, bj, ar, B, C, bk, W int32
	var bl, bm, bn, bo, bp, D, bq, br, bs, d, as, at, bt, bu, bv, bw int32
	var bx, by, bz, E, bA, au, u, F, bB, av, bC, aw, bD, bE, X, bF int32
	var Y, bG, bH, ax, bI, ay, h, bJ, bK, bL, az, bM, bN, bO, bP, bQ int32
	var aA, aB, bR, bS, bT, Z, aa, bU, bV, bW, bX, bY, bZ, G, b0, b1 int32
	var b2, ab, b3, ac, b4, H, I, b5, b6, aC, e, aD, b7, b8, b9, J int32
	var K, ca, aE, cb, cc, i, cd, L, ce, cf, N, cg, ch, ci, O, cj int32
	var ck, cl, ad, cm, cn, P, co, cp, Q, cq, cr, cs, ae, ct, cu, cv int32
	var cw, cx, aF, aG, aH, cy, cz, af, cA, cB, cC, cD, ag, ah, cE, aI int32
	var aJ, aK, aL, cF, j, k, l, n, o, cG, cH, cI, cJ, cK, cL, r int32
	var cM, cN, cO int32
	var cP, aM, cQ, R int64
	_, _ = cu, cw
	S = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	T = l0
	f = l1
	ai = l2
	p = l3
	aj = S
	s = S
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	g = S
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	c = ai
	t = aj
k:
	a8 = m.G1
	if t != 0 {
		goto l
	}
	ak = 1
m:
	if ak != 0 {
		goto n
	}
	an = t
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	x = an
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	y = p
	z = x
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	B = y
	C = z
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	ac = B
y:
	b4 = m.G1
	if b4 == 0 {
		e = ac
		aD = C
		goto z
	}
	H = ac
	I = C
b:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	aC = H
B:
	e = aC
	aD = I
z:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	J = aD
	K = s
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	i = J
F:
	cd = m.G1
	if cd != 0 {
		goto G
	}
	L = base.B2i32(i == 0)
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	N = L
J:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	O = N
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
N:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	ad = O
Q:
	cm = m.G1
	if cm == 0 {
		goto R
	}
	P = f
S:
	co = m.G1
	if co == 0 {
		goto T
	}
	Q = P
U:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	ae = Q
W:
	ct = m.G1
	if ct == 0 {
		goto X
	}
	aG = ae
Y:
	aH = aG
Z:
	cy = m.G1
	if cy == 0 {
		goto aa
	}
	af = aH
ab:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	ag = e
	ah = i
e:
	cE = m.G1
	if cE != 0 {
		goto af
	}
	aI = 7
	aJ = 0
ag:
	aK = aI
	aL = aJ
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = aS
	f = aX
	ai = aT
	p = aU
	aj = aV
	s = aW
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
	r = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = n
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	m.StepsLeft = b
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto i
j:
	a6 = m.G0
	v = a6 - 128
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	a7 = *(*int32)(unsafe.Add(a, _consts[17]))
	c = v
	t = a7
	goto k
l:
	ak = a8
	goto m
n:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(g == al) != 0 {
		goto aj
	}
	w = t
ak:
	bc = m.G1
	if w != 0 {
		goto al
	}
	am = 1
am:
	if am == 0 {
		ag = p
		ah = w
		goto e
	}
	an = w
	goto o
aj:
	m.StepsLeft = b - 1
	ba = Fn2252(m)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = f
		k = p
		l = t
		n = s
		o = 0
		goto a
	}
	w = ba
	goto ak
al:
	am = bc
	goto am
p:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 48
	x = c + 24
	goto q
r:
	m.StepsLeft = b - 1
	Fn2261(m, x, 25208437, p)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bf = m.G1
	if bf == ao {
		j = f
		k = p
		l = x
		n = s
		o = ao
		goto a
	}
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = ap
	z = base.B2i32(ap == 0)
	goto u
v:
	if z != 0 {
		H = y
		I = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(A+y))) = uint8(V)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = base.B2i32(aq == V)
	if aq == V {
		H = bi
		I = A
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	ar = bj & 4
	if ar != 0 {
		H = ar
		I = A
		goto b
	}
	B = c + 24
	C = A
	goto w
x:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto an
	}
	d = B
	as = W
	at = W
	aM = 0
ao:
	bt = m.G1
	if bt == 2 {
		goto ap
	}
	E = W
aq:
	bA = m.G1
	if bA == 0 {
		goto ar
	}
	u = as
	F = at
	R = aM
as:
	bB = m.G1
	if F != 0 {
		goto at
	}
	av = 1
au:
	if av != 0 {
		goto av
	}
	Y = u
aw:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(E == 1) != 0 {
		goto ax
	}
	ay = Y
ay:
	h = ay
az:
	bJ = m.G1
	bK = m.G1
	if bK != 0 {
		goto aA
	}
	if h != 0 {
		goto aB
	}
	bP = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = base.B2i32(bQ == 0)
aC:
	if aA != 0 {
		goto aD
	}
	aB = 1
aE:
	if aB != 0 {
		goto aF
	}
aG:
	bT = m.G1
	if bT == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		j = f
		k = B
		l = C
		n = s
		o = 2
		goto a
	}
	ac = ab
	goto y
an:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	br = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(D)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = bq
	as = bs
	at = br
	aM = cP
	goto ao
d:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = R
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	ab = 0
	goto c
ap:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	E = bz
	goto aq
ar:
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	u = au
	F = base.B2i32(au == 0)
	R = cQ + 1
	goto as
at:
	av = bB
	goto au
av:
	bC = m.G1
	aw = 0
	if base.B2i32(bC == aw)|base.B2i32(E == aw) != 0 {
		goto aI
	}
	X = u
aJ:
	bF = m.G1
	if bF == 0 {
		h = X
		goto az
	}
	Y = X
	goto aw
aI:
	m.StepsLeft = b - 1
	bD = Fn2272(m, u, R)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		Z = u
		aa = 0
		goto d
	}
	X = bD
	goto aJ
ax:
	m.StepsLeft = b - 1
	bH = Fn2256(m, R)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bI = m.G1
	if bI == ax {
		Z = Y
		aa = ax
		goto d
	}
	ay = bH
	goto ay
aA:
	aA = F
	goto aC
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = bL + 1
	if az != 0 {
		goto aK
	}
aL:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bO = bN | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	ab = h
	goto c
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, h, bM, az)
	goto aL
aD:
	aB = bJ
	goto aE
aF:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(E == 2) != 0 {
		goto aM
	}
aN:
	goto aG
aM:
	m.StepsLeft = b - 1
	Fn2268(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		Z = h
		aa = 2
		goto d
	}
	goto aN
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	ab = h
	goto c
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = b6
	goto B
C:
	b8 = base.B2i32(e == 0)
	if e == 0 {
		ag = e
		ah = b8
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	J = b9
	K = c + 20
	goto D
E:
	aE = 0
	m.StepsLeft = b - 1
	cb = Fn2303(m, J, e, -1, 129, aE, K, aE)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = f
		k = e
		l = J
		n = K
		o = 3
		goto a
	}
	i = cb
	goto F
G:
	L = K
	goto H
I:
	if L != 0 {
		ad = L
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	N = cf
	goto J
K:
	m.StepsLeft = b - 1
	ch = Fn2327(m, N)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = f
		k = e
		l = i
		n = N
		o = 4
		goto a
	}
	O = ch
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto N
O:
	m.StepsLeft = b - 1
	Fn3719(m, f, 25208578, c)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		j = f
		k = e
		l = i
		n = O
		o = 5
		goto a
	}
	goto P
R:
	cn = *(*int32)(unsafe.Add(a, _consts[9]))
	P = base.B2i32(cn == 0)
	goto S
T:
	if P != 0 {
		aH = P
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = cp
	goto U
V:
	m.StepsLeft = b - 1
	cr = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		j = Q
		k = e
		l = i
		n = ad
		o = 6
		goto a
	}
	ae = cr
	goto W
X:
	cu = 28480488
	cv = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = cv - ae
	cw = 28480524
	cx = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = cx - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = aF
	aG = aF
	goto Y
aa:
	cz = *(*int32)(unsafe.Add(a, _consts[13]))
	af = cz
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = af
		k = e
		l = i
		n = ad
		o = 7
		goto a
	}
	goto ad
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = i
	aL = cD
	goto ah
af:
	aI = ah
	aJ = ag
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	m.G0 = c + 128
	m.StepsLeft = b
	return aK
}
func Fn4159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, aq, c, ag, P, ar, s, t, n, o, p, q, ba, bb, bc int32
	var bd, be, bf, bg, u, bh, bi, as, Q, v, bj, at, R, au, O, S int32
	var bk, av, ah, bl, aw, bm, bn, ax, bo, bp, ai, bq, br, aj, ay, T int32
	var ak, d, e, bs, az, aA, aB, aC, g, l, aD, h, j, al, bt, U int32
	var bu, bv, bw, r, bx, V, aE, by, bz, am, bA, aF, W, bB, aG, bC int32
	var bD, bE, bF, an, aH, ao, aI, X, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, bG, w, x, y, z, A, B, C, D, bH, bI, bJ, Y int32
	var Z, aa, ab, ac, ad, ae, af, bK, bL, ap, bM, bN, bO, E, F, G int32
	var H, I, J, K, L, N, bP, bQ, bR, bS, bT, bU, i, bV, bW, bX int32
	k = 0
	aU = m.G1
	if aU == 2 {
		goto d
	}
	aq = l0
	c = l1
	ag = l2
	P = k
	ar = k
	s = k
	t = k
	n = k
	o = k
	p = k
	q = k
e:
	ba = m.G1
	if ba == 2 {
		goto f
	}
	u = k
g:
	bh = m.G1
	if bh == 0 {
		goto h
	}
	Q = aq
	v = ar
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	O = Q
	S = P
k:
	bk = m.G1
	if O != 0 {
		goto l
	}
	av = 1
m:
	ah = 0
	bl = m.G1
	if base.B2i32(bl == ah)|base.B2i32(u == ah) != 0 {
		goto n
	}
	aw = ah
o:
	if aw != 0 {
		goto p
	}
q:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	T = O
	ak = S
	d = s
	e = t
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	aA = T
	aB = ak
	aC = n
	g = p
	l = q
w:
	aD = aA
	h = aB
	j = aC
	al = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt != 0 {
		goto y
	}
	U = j - 2
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(u == 2) != 0 {
		goto A
	}
	r = al
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	W = U
D:
	bB = m.G1
	if W != 0 {
		goto E
	}
	aG = 1
F:
	if aG != 0 {
		goto G
	}
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
	aK = W
	aL = h
	aM = j
	aN = r
J:
	aO = aK
	aP = aL
	aQ = aM
	aR = aN
	aS = g
	aT = l
K:
	bG = m.G1
	if bG == 0 {
		goto L
	}
	w = aO
	x = aP
	y = d
	z = e
	A = aQ
	B = aR
	C = aS
	D = aT
b:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(u == 4) != 0 {
		goto M
	}
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	Y = w
	Z = x
	aa = y
	ab = z
	ac = A
	ad = B
	ae = C
	af = D
c:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	ap = Y
Q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(u == 5) != 0 {
		goto R
	}
S:
	bO = m.G1
	if bO == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 44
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
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = aZ
	c = a9
	ag = a0
	P = a1
	ar = a2
	s = a3
	t = a4
	n = a5
	o = a7
	p = a6
	q = a8
	goto e
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = N
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = L
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 44
	m.StepsLeft = b
	return 0
f:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	u = bg
	goto g
h:
	bi = m.G0
	as = bi - 16
	m.G0 = as
	Q = base.B2i32(c == 0)
	v = as
	goto i
j:
	if Q != 0 {
		w = Q
		x = P
		y = s
		z = t
		A = n
		B = o
		C = p
		D = q
		goto b
	}
	at = c & 3
	if at != 0 {
		w = at
		x = P
		y = s
		z = t
		A = n
		B = o
		C = p
		D = q
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	au = R & 2048
	if au != 0 {
		w = au
		x = R
		y = s
		z = t
		A = n
		B = o
		C = p
		D = q
		goto b
	}
	O = base.B2i32(R&16415 != 16389)
	S = R
	goto k
l:
	av = bk
	goto m
n:
	aw = av
	goto o
p:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		E = O
		F = S
		G = s
		H = t
		I = n
		J = o
		K = p
		L = q
		N = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn3962(m, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bo = m.G1
	if bo == ax {
		E = O
		F = S
		G = s
		H = t
		I = n
		J = o
		K = p
		L = q
		N = ax
		goto a
	}
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&8192 != 0 {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aj = bq
	ay = br
V:
	T = base.B2i32(aj < 2)
	ak = ai
	d = aj
	e = ay
	goto u
U:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	aj = int32(uint32(ai)>>15) & 127
	ay = c + 12
	goto V
v:
	if T != 0 {
		aO = T
		aP = ak
		aQ = n
		aR = o
		aS = p
		aT = q
		goto K
	}
	az = e + d<<2
	aA = az
	aB = az - 4
	aC = d + 1
	g = c + 12
	l = c + 20
	goto w
y:
	U = aD
	goto z
A:
	m.StepsLeft = b - 1
	bv = Fn8514(m, ag, U)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		E = U
		F = h
		G = d
		H = e
		I = j
		J = al
		K = g
		L = l
		N = 2
		goto a
	}
	r = bv
	goto B
C:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&8192 == 0 {
		goto W
	}
	if int32(uint32(V)>>15)&127 != d {
		Y = g
		Z = h
		aa = d
		ab = e
		ac = j
		ad = r
		ae = g
		af = l
		goto c
	}
	am = g
X:
	bA = base.B2i32(am != e)
	if am != e {
		Y = bA
		Z = h
		aa = d
		ab = e
		ac = j
		ad = r
		ae = g
		af = l
		goto c
	}
	aF = V & 2048
	if aF != 0 {
		w = aF
		x = h
		y = d
		z = e
		A = j
		B = r
		C = g
		D = l
		goto b
	}
	W = base.B2i32(V&16415 != 16389)
	goto D
W:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	by = base.B2i32(d != aE)
	if d != aE {
		Y = by
		Z = h
		aa = d
		ab = e
		ac = j
		ad = r
		ae = g
		af = l
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	am = bz
	goto X
E:
	aG = bB
	goto F
G:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(u == 3) != 0 {
		goto Y
	}
Z:
	goto H
Y:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		E = W
		F = h
		G = d
		H = e
		I = j
		J = r
		K = g
		L = l
		N = 3
		goto a
	}
	goto Z
I:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	an = 2
	aH = e + r<<(uint(an)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	*(*int32)(unsafe.Add(a, uint32(aH))) = bF
	aI = h - 4
	X = j - 1
	aJ = base.B2i32(uint32(an) < uint32(X))
	if uint32(an) < uint32(X) {
		aD = aJ
		h = aI
		j = X
		al = ao
		goto x
	}
	aK = aJ
	aL = aI
	aM = X
	aN = ao
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	m.G0 = v + 16
	m.StepsLeft = b
	return c
M:
	m.StepsLeft = b - 1
	Fn5185(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		E = w
		F = x
		G = y
		H = z
		I = A
		J = B
		K = C
		L = D
		N = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bL = *(*int32)(unsafe.Add(a, _consts[18]))
	ap = bL
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5041(m, ap, 25269815, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		E = ap
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4546(m *base.Module, l0 int32) int32 {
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
	e6 = Fn4200(m, 1073741824)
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
	fd = Fn4285(m, y)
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
	fJ = Fn7389(m, l)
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
	fO = Fn7396(m, float64(3.141592653589793))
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
	gk = Fn3971(m, 2, ae)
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
	gJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a5 = gI
	cJ = gJ
	cK = gK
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
	m.StepsLeft = b - 1
	cL = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cL
	gU = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = cL
	ah = gU
	a8 = a7
	b4 = nk
	goto bQ
bR:
	m.StepsLeft = b - 1
	gW = Fn5606(m, ag, ah, 4, 20)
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
	Fn10565(m, p)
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
	hf = Fn4503(m, o)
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
	hz = Fn3971(m, 2, am)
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
	hU = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	i = hT
	c0 = hV
	c1 = hU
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
	h8 = Fn7478(m, t)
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
		R = 28506244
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
	c6 = 28507740
ct:
	R = c6
	goto j
cr:
	R = 28506240
	goto j
cq:
	R = 28506236
	goto j
cs:
	c6 = 28506172
	goto ct
cl:
	m.StepsLeft = b - 1
	ie = Fn8625(m, bi, bh, an)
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
	iL = Fn7389(m, n)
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
	iQ = Fn7396(m, float64(3.141592653589793))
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
	jm = Fn3971(m, 2, as)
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
	jW = Fn4200(m, 1073741824)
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
	j3 = Fn4285(m, H)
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
	ko = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bE = kn
	dJ = ko
	dK = kp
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
	m.StepsLeft = b - 1
	dL = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dL
	kz = *(*int32)(unsafe.Add(a, _consts[21]))
	ax = dL
	ay = kz
	bH = bG
	b5 = nn
	goto do
dp:
	m.StepsLeft = b - 1
	kB = Fn5606(m, ax, ay, 4, 20)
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
	Fn10565(m, r)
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
	k1 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	j = k0
	dS = k2
	dT = k1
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
	lf = Fn7478(m, u)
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
		T = 28506244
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
	dY = 28507740
dR:
	T = dY
	goto n
dP:
	T = 28506240
	goto n
dO:
	T = 28506236
	goto n
dQ:
	dY = 28506172
	goto dR
dJ:
	m.StepsLeft = b - 1
	ll = Fn8625(m, bR, bQ, aA)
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
	lA = Fn4492(m, d)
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
	lE = *(*int32)(unsafe.Add(a, _consts[19]))
	aC = lE
	goto aO
aP:
	d6 = 0
	m.StepsLeft = b - 1
	lG = Fn10839(m, J, aC, d6, d6)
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
	l2 = Fn4502(m, k)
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
	l9 = Fn4503(m, s)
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
	md = Fn4502(m, aD)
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
	mk = Fn7325(m, aG, aF)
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
	mo = *(*int32)(unsafe.Add(a, _consts[20]))
	b3 = mo
	goto em
en:
	eh = 0
	m.StepsLeft = b - 1
	mq = Fn10839(m, N, b3, eh, eh)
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
	mV = Fn3971(m, 2, aL)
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
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b9 = Fn5587(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = b9
ak:
	m.StepsLeft = b - 1
	Fn5712(m, aZ, c)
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
	m.StepsLeft = b - 1
	ae = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	b8 = *(*int32)(unsafe.Add(a, _consts[23]))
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
	cx = *(*int32)(unsafe.Add(a, _consts[24]))
	C = cx
	goto av
aw:
	m.StepsLeft = b - 1
	cz = Fn3969(m, C, i)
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
	Fn3973(m, e, 0, i, B, e)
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
	cU = Fn3971(m, al, f)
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
	cY = Fn3989(m, k, F)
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
	dl = Fn10872(m, K, an, ao, ap, bh)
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
	dC = Fn5587(m, aw)
	a = m.M
	b = m.StepsLeft
	bn = dC
aT:
	m.StepsLeft = b - 1
	Fn5712(m, bn, c)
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
	m.StepsLeft = b - 1
	av = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	dB = *(*int32)(unsafe.Add(a, _consts[23]))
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
	dZ = Fn10872(m, R, ay, az, aA, bs)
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
	eg = Fn5587(m, aG)
	a = m.M
	b = m.StepsLeft
	by = eg
a9:
	m.StepsLeft = b - 1
	Fn5712(m, by, c)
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
	m.StepsLeft = b - 1
	aF = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	ef = *(*int32)(unsafe.Add(a, _consts[23]))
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
	eF = Fn10872(m, aK, aL, aM, aN, bE)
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
	eW = Fn5587(m, aR)
	a = m.M
	b = m.StepsLeft
	bI = eW
bp:
	m.StepsLeft = b - 1
	Fn5712(m, bI, c)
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
	m.StepsLeft = b - 1
	aQ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	eV = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	cf = Fn7630(m, c, 5, 25250458, 3377)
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
	cj = Fn9958(m, ab)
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
	cn = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = cn
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5041(m, aw, 25250401, I)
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
	cD = *(*int32)(unsafe.Add(a, _consts[27]))
	ad = cD
	goto y
z:
	m.StepsLeft = b - 1
	cF = Fn5979(m, ad, E)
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
	m.StepsLeft = b - 1
	ba = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ba
	cJ = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cK = Fn10785(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + a9
	cL = *(*int32)(unsafe.Add(a, _consts[28]))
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
	af = 27747120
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
	m.StepsLeft = b - 1
	be = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = be
	c6 = *(*int32)(unsafe.Add(a, uint32(be+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+328)))
	aG = c8
	aH = aF
	goto aN
aO:
	m.StepsLeft = b - 1
	da = Fn5618(m, aG, aD, aE, af)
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
	dr = Fn4877(m, d, am, i, C, D, 0, 2, j)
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
	m.StepsLeft = b - 1
	bj = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bj
	dv = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	dw = Fn10786(m, dv)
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
	if ag == 27747120 {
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
	Fn5081(m, h, 27747120)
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
	dW = *(*int32)(unsafe.Add(a, _consts[29]))
	ah = dW
	goto a2
a3:
	bq = 0
	m.StepsLeft = b - 1
	dY = Fn8058(m, ah, bq)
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
	Fn5611(m, e, k)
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
	Fn5082(m, e, 25212517)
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
	ek = *(*int32)(unsafe.Add(a, _consts[8]))
	aS = ek
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5041(m, aS, 25212480, 0)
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
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bi, bj, bk, bl, bm, h, bn, bo, bp, bq, br, bs, bt, bu, c int32
	var p, D, E, y, aB, aC, z, bv, bw, bx, by, bz, bA, bB, d, bC int32
	var bD, aD, u, q, bE, bF, aE, aF, ac, F, G, bG, H, ad, ae, bH int32
	var aG, bI, bJ, aH, bK, aI, bL, af, aJ, bM, ag, aK, bN, aL, e, A int32
	var I, f, bO, J, bP, ah, bQ, bR, bS, bT, bU, K, bV, bW, bX, bY int32
	var L, ai, aj, ak, bZ, b0, b1, b2, b3, b4, b5, b6, aM, aN, b7, b8 int32
	var aO, b9, ca, cb, cc, cd, ce, cf, N, cg, ch, ci, aP, aQ, cj, aR int32
	var ck, al, cl, aS, aT, cm, O, cn, aU, am, co, cp, cq, cr, cs, P int32
	var ct, cu, cv, cw, r, Q, aV, an, cx, cy, cz, cA, cB, cC, cD, ao int32
	var cE, cF, R, cG, aW, cH, cI, g, cJ, ap, cK, cL, aX, cM, cN, aY int32
	var cO, aZ, a0, a1, cP, cQ, cR, cS, cT, cU, S, cV, cW, cX, aq, cY int32
	var s, cZ, T, c0, ar, as, c1, c2, at, c3, au, c4, a2, a3, a4, av int32
	var v, c5, c6, a5, c7, c8, c9, a6, U, da, V, w, a7, db, dc, aw int32
	var dd, de, df, dg, dh, ax, di, dj, dk, B, a8, a9, dl, dm, dn, do int32
	var dp, dq, dr, ba, ds, bb, dt, W, X, du, bc, ay, dv, dw, t, dx int32
	var az, bd, dy, be, bf, dz, dA, dB, dC, dD, dE, aA, dF, dG, dH, bg int32
	var dI, bh, Y, dJ, dK, dL, C, Z, aa, ab, dM, dN, dO, i, j, k int32
	var l, n, dP, dQ, dR, dS, dT, dU, o, dV, dW, dX int32
	x = 0
	bi = m.G1
	if bi == 2 {
		goto i
	}
	c = l0
	p = l1
	D = l2
	E = l3
	y = x
	aB = x
	aC = x
	z = x
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	d = x
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	u = aB
	q = aC
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	ac = y
	F = u
	G = z
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	ae = ac
r:
	bH = m.G1
	aG = 0
	if base.B2i32(bH == aG)|base.B2i32(d == aG) != 0 {
		goto s
	}
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	aH = ae
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	e = c
	A = aH
	I = F
	f = G
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	J = I
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	aR = J
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aT = aR
D:
	cm = m.G1
	if cm != 0 {
		goto E
	}
	O = q + 8
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	s = A
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	T = O
J:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	as = T
L:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	at = as
e:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	a3 = s
	a4 = at
P:
	av = a3
	v = a4
Q:
	c5 = m.G1
	c6 = m.G1
	if c6 != 0 {
		goto R
	}
	a5 = base.B2i32(e&1 == 0)
S:
	if c5|a5 != 0 {
		goto T
	}
	U = e >> 1
U:
	da = m.G1
	if da == 0 {
		goto V
	}
	V = U
	w = av
W:
	a7 = 1
	db = m.G1
	if db|V == 0 {
		Y = w<<(uint(a7)%32) | a7
		goto X
	}
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	bh = V
Z:
	Y = bh
X:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
	C = Y
	Z = w
	aa = v
	ab = f
b:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 32
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	br = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bn
	p = bu
	D = bo
	E = bp
	y = bq
	aB = br
	aC = bs
	z = bt
	goto j
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = n
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = l
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 32
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	d = bB
	goto l
m:
	bD = m.G0
	aD = bD - 16
	m.G0 = aD
	u = base.B2i32(c == 0)
	q = aD
	goto n
o:
	if u != 0 {
		C = c
		Z = y
		aa = u
		ab = z
		goto b
	}
	if c&3 != 0 {
		C = c
		Z = y
		aa = u
		ab = z
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if bF&31 != 12 {
		C = c
		Z = y
		aa = u
		ab = z
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = aE & -2
	ac = aF
	F = aF
	G = aE
	goto p
q:
	H = ac
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27747416 {
		aH = H
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ad != 0 {
		H = ad
		goto ag
	}
	ae = ad
	goto r
s:
	m.StepsLeft = b - 1
	Fn5081(m, F, 27747416)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		i = c
		j = ae
		k = F
		l = G
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aI = c + 20
	if G&1 == 0 {
		goto ah
	}
	af = aI
ai:
	m.StepsLeft = b - 1
	aJ = Fn3999(m, D, E)
	a = m.M
	b = m.StepsLeft
	if aJ == 2 {
		goto aj
	}
	ag = aJ
ak:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ag
	aK = p + 8
	bN = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bN
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ag
	A = aL
	I = base.B2i32(aL == 0)
	f = aK
	goto x
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(aI)))
	af = bL
	goto ai
aj:
	bM = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = bM
	goto ak
y:
	if I != 0 {
		aT = I
		goto D
	}
	J = q + 8
	goto z
A:
	ah = 2
	bQ = m.G1
	if bQ == ah {
		goto al
	}
	L = A
	ai = ah
	aj = J
	ak = ah
am:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto an
	}
	aM = 0
ao:
	if base.B2i32(bZ == 0)|base.B2i32(aM == 0) != 0 {
		goto ap
	}
	aO = L
aq:
	b9 = m.G1
	if b9 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = 1
	cj = m.G1
	if cj == aQ {
		i = e
		j = A
		k = J
		l = f
		n = aQ
		goto a
	}
	aR = aP
	goto B
al:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bV
	ai = bW
	aj = bX
	ak = bY
	goto am
as:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ak
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aP = 0
	goto f
an:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aM = b6
	goto ao
ap:
	aN = 0
	m.StepsLeft = b - 1
	b7 = Fn8063(m, L, ai, aj, ak, aN)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto as
	}
	aO = b7
	goto aq
ar:
	aP = aO
	goto f
C:
	al = p + 12
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	aS = cl & -3
	*(*int32)(unsafe.Add(a, uint32(al))) = aS
	av = al
	v = aS
	goto Q
E:
	O = aT
	goto F
G:
	aU = 2
	am = 0
	co = m.G1
	if co == aU {
		goto at
	}
	r = aU
	Q = O
	aV = am
	an = am
au:
	cx = m.G1
	if cx == 2 {
		goto av
	}
	ao = am
aw:
	cE = m.G1
	if cE == 0 {
		goto ax
	}
	R = aV
ay:
	cG = m.G1
	aW = 0
	if base.B2i32(cG == aW)|base.B2i32(ao == aW) != 0 {
		goto az
	}
	g = R
aA:
	cJ = m.G1
	if cJ != 0 {
		goto aB
	}
	ap = base.B2i32(r <= 0)
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
aE:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ao == 1) != 0 {
		goto aF
	}
aG:
	cN = m.G1
	if cN == 0 {
		goto aH
	}
c:
	cO = m.G1
	if cO == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		i = e
		j = A
		k = O
		l = f
		n = 2
		goto a
	}
	s = aq
	goto H
at:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	cu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = ct
	Q = cw
	aV = cu
	an = cv
	goto au
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a1
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aq = 0
	goto d
av:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ao = cD
	goto aw
ax:
	cF = *(*int32)(unsafe.Add(a, _consts[24]))
	R = cF
	goto ay
az:
	m.StepsLeft = b - 1
	cH = Fn3969(m, R, r)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aZ = R
		a0 = an
		a1 = 0
		goto g
	}
	g = cH
	goto aA
aB:
	ap = an
	goto aC
aD:
	if ap != 0 {
		goto c
	}
	if Q == 0 {
		goto c
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3973(m, g, 0, r, Q, g)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cM = m.G1
	if cM == aX {
		aZ = g
		a0 = ap
		a1 = aX
		goto g
	}
	goto aG
aH:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY&-4161537 | r<<15
	aq = g
	goto d
aI:
	aq = g
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	T = base.B2i32(s == 0)
	goto J
K:
	if T != 0 {
		at = T
		goto e
	}
	ar = s & 3
	if ar != 0 {
		at = ar
		goto e
	}
	as = ar
	goto L
M:
	m.StepsLeft = b - 1
	Fn5611(m, p, s)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = e
		j = s
		k = as
		l = f
		n = 3
		goto a
	}
	goto N
O:
	au = p + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(au)))
	a2 = c4 | 2
	*(*int32)(unsafe.Add(a, uint32(au))) = a2
	a3 = au
	a4 = a2
	goto P
R:
	a5 = v
	goto S
T:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 4) != 0 {
		goto aJ
	}
	a6 = e
aK:
	U = a6
	goto U
aJ:
	m.StepsLeft = b - 1
	c8 = Fn7412(m, e)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = e
		j = av
		k = v
		l = f
		n = 4
		goto a
	}
	a6 = c8
	goto aK
V:
	V = base.B2i32(U+1073741825 < 0)
	w = U + 1
	goto W
Y:
	aw = 0
	dd = m.G1
	if dd == 2 {
		goto aL
	}
	B = w
	a8 = aw
	a9 = aw
aM:
	dl = m.G1
	if dl == 2 {
		goto aN
	}
	ba = aw
aO:
	ds = m.G1
	if ds == 0 {
		goto aP
	}
	W = a8
	X = a9
aQ:
	du = m.G1
	bc = 0
	if base.B2i32(du == bc)|base.B2i32(ba == bc) != 0 {
		goto aR
	}
	t = W
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dI = m.G1
	if dI == 1 {
		i = V
		j = w
		k = v
		l = f
		n = 5
		goto a
	}
	bh = bg
	goto Z
aL:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ax)))
	dj = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	B = di
	a8 = dj
	a9 = dk
	goto aM
aU:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = B
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = X
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	bg = 0
	goto h
aN:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ba = dr
	goto aO
aP:
	bb = B >> 31
	dt = *(*int32)(unsafe.Add(a, _consts[30]))
	W = dt
	X = bb ^ B - bb
	goto aQ
aR:
	ay = 1
	m.StepsLeft = b - 1
	dv = Fn4179(m, W, ay, ay)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == ay {
		goto aU
	}
	t = dv
	goto aS
aT:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if az&16384 != 0 {
		goto aV
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = X
	be = az
	bf = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bf
	if B < 0 {
		goto aX
	}
aY:
	bg = t
	goto h
aV:
	bd = az&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	be = bd
	bf = X
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(t))) = be & -8193
	goto aY
aa:
	m.StepsLeft = b - 1
	Fn3986(m, D, E, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = Y
		j = w
		k = v
		l = f
		n = 6
		goto a
	}
	goto ab
ac:
	m.G0 = q + 16
	m.StepsLeft = b
	return p
ad:
	m.StepsLeft = b - 1
	Fn5082(m, C, 25166915)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = C
		j = Z
		k = aa
		l = ab
		n = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ch, ci, cj, ck, cl, r, cm, cn, co, cp, cq, cr, cs, ct, c int32
	var s, ba, bb, ah, ai, aj, ak, cu, cv, cw, cx, cy, cz, cA, g, cB int32
	var bc, bd, al, d, cC, be, w, cD, cE, cF, cG, cH, bf, cI, cJ, bg int32
	var bh, cK, cL, cM, cN, cO, cP, cQ, bi, cR, cS, am, I, cT, cU, bj int32
	var bk, bl, J, an, bm, bn, cV, ao, bo, cW, bp, ap, aq, cX, bq, br int32
	var cY, cZ, K, c0, c1, c2, c3, c4, c5, c6, bs, c7, c8, c9, bt, da int32
	var ar, db, dc, L, dd, de, df, bu, dg, dh, A, e, h, f, i, di int32
	var dj, as, at, dk, au, av, dl, dm, aw, dn, bv, N, O, do, ax, dp int32
	var bw, B, bx, by, dq, P, ay, bz, az, bA, dr, aA, bB, bC, aB, ds int32
	var C, x, dt, bD, bE, aC, du, aD, dv, dw, dx, dy, dz, aE, dA, dB int32
	var dC, Q, bF, bG, dD, dE, dF, dG, dH, dI, dJ, bH, dK, dL, aF, aG int32
	var aH, dM, bI, dN, dO, bJ, dP, dQ, dR, dS, dT, dU, dV, aI, dW, dX int32
	var dY, bK, bL, dZ, aJ, d0, bM, R, d1, S, d2, d3, d4, d5, d6, D int32
	var d7, d8, d9, ea, eb, E, y, bN, bO, aK, ec, ed, ee, ef, eg, eh int32
	var ei, T, ej, ek, bP, el, em, aL, t, en, U, eo, bQ, ep, eq, V int32
	var er, es, W, et, eu, bR, ev, aM, ew, ex, ey, aN, aO, aP, ez, bS int32
	var eA, eB, eC, aQ, aR, aS, aT, aU, eD, eE, eF, eG, eH, eI, F, eJ int32
	var eK, eL, eM, aV, eN, z, eO, eP, eQ, eR, eS, bT, eT, eU, bU, bV int32
	var eV, eW, eX, eY, eZ, e0, e1, bW, e2, e3, aW, X, e4, e5, bX, bY int32
	var bZ, Y, aX, b0, b1, e6, aY, b2, e7, b3, aZ, a0, e8, b4, b5, e9 int32
	var fa, Z, fb, fc, fd, fe, ff, fg, fh, b6, fi, fj, fk, b7, fl, aa int32
	var fm, b8, ab, fn, a1, a2, fo, fp, fq, ac, fr, fs, ft, G, fu, b9 int32
	var fv, fw, fx, fy, fz, a3, fA, fB, fC, H, a4, ca, fD, fE, fF, fG int32
	var fH, fI, fJ, a5, fK, fL, ad, cb, fM, cc, cd, fN, fO, fP, fQ, a6 int32
	var fR, ce, fS, fT, cf, cg, fU, fV, fW, fX, fY, fZ, a7, f0, f1, f2 int32
	var f3, f4, a8, f5, f6, ae, f7, f8, f9, af, ag, ga, gb, a9, gc, gd int32
	var ge, j, k, l, n, o, p, q, gf, gg, gh, gi, gj, gk, u, gl int32
	var gm, gn int32
	_ = eA
	v = 0
	ch = m.G1
	if ch == 2 {
		goto p
	}
	c = l0
	s = l1
	ba = v
	bb = v
	ah = v
	ai = v
	aj = v
	ak = v
q:
	cu = m.G1
	if cu == 2 {
		goto r
	}
	g = v
s:
	cB = m.G1
	if cB == 0 {
		goto t
	}
	al = ba
	d = bb
u:
	cC = m.G1
	be = 0
	if base.B2i32(cC == be)|base.B2i32(g == be) != 0 {
		goto v
	}
	ar = al
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	A = ar
	e = ah
	h = ai
	f = aj
	i = ak
y:
	di = m.G1
	if di == 0 {
		goto z
	}
	x = A
A:
	dt = m.G1
	if dt == 0 {
		goto B
	}
	aC = x
C:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aJ = aC
E:
	d0 = m.G1
	if d0 == 0 {
		goto F
	}
	R = aJ
G:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
I:
	aV = R
J:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	aa = aV
L:
	fm = m.G1
	if aa != 0 {
		goto M
	}
	b8 = 1
N:
	if b8 == 0 {
		goto O
	}
	a2 = aa
P:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	ac = a2
R:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	ft = m.G1
	if ft == 0 {
		goto U
	}
	G = ac
d:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	f4 = m.G1
	if f4 == 0 {
		goto X
	}
	a8 = G
Y:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	ae = c
aa:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	f9 = m.G1
	if f9 == 0 {
		goto ad
	}
	af = ae
	ag = a8
e:
	ga = m.G1
	if ga == 0 {
		goto ae
	}
	a9 = af
af:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
ah:
	ge = m.G1
	if ge == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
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
	c = cm
	s = ct
	ba = cn
	bb = co
	ah = cp
	ai = cq
	aj = cr
	ak = cs
	goto q
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = q
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = p
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 32
	m.StepsLeft = b
	return 0
r:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto s
t:
	bc = m.G0
	bd = bc - 32
	m.G0 = bd
	al = bc
	d = bd
	goto u
v:
	w = 0
	cD = m.G1
	if cD == 2 {
		goto aj
	}
	bg = w
	bh = w
ak:
	cK = m.G1
	if cK == 2 {
		goto al
	}
	bi = w
am:
	cR = m.G1
	if cR == 0 {
		goto an
	}
	bl = w
	J = bg
	an = bh
	bm = w
	bn = w
ao:
	cV = m.G1
	if cV == 0 {
		goto ap
	}
	aq = J
aq:
	cX = m.G1
	bq = 0
	if base.B2i32(cX == bq)|base.B2i32(bi == bq) != 0 {
		goto ar
	}
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	K = aq
f:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		j = c
		k = al
		l = ah
		n = ai
		o = aj
		p = ak
		q = 0
		goto a
	}
	ar = bt
	goto w
aj:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(bf)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = cJ
	bh = cI
	goto ak
av:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = br
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = an
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	bt = 0
	goto i
al:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bi = cQ
	goto am
an:
	cS = m.G0
	am = cS - 16
	m.G0 = am
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = I
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	cU = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bj = cT + cU<<2
	bk = *(*int32)(unsafe.Add(a, uint32(I+8)))
	bl = bk
	J = 0
	an = am
	bm = bj
	bn = base.B2i32(uint32(bj) <= uint32(bk))
	goto ao
ap:
	if bn != 0 {
		K = J
		goto f
	}
	ao = bl
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cW&128 == 0 {
		goto ax
	}
	bp = ao + 28
	if uint32(bp) < uint32(bm) {
		ao = bp
		goto aw
	}
	K = J
	goto f
ax:
	m.StepsLeft = b - 1
	ap = Fn10813(m, bo)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		K = ap
		goto f
	}
	aq = ap
	goto aq
ar:
	br = 0
	m.StepsLeft = b - 1
	Fn5071(m, 25272390, br)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = an + 16
	bt = K
	goto i
x:
	dc = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	L = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	dd = *(*int32)(unsafe.Add(a, uint32(L+4)))
	de = *(*int32)(unsafe.Add(a, uint32(L+8)))
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bu
	dg = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+156)))
	A = base.B2i32(dh == 0)
	e = dc
	h = dd
	f = de
	i = df
	goto y
z:
	if A == 0 {
		goto ay
	}
	if e != 0 {
		af = c
		ag = A
		goto e
	}
az:
	as = f + 28
	if as == 0 {
		goto j
	}
	if i+h<<2 == as {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+44)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dk&2 == 0 {
		goto aA
	}
	bv = at
aB:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	if O == N {
		B = N
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	switch int32(uint32(do)>>12)&31 - 2 {
	case 0:
		goto aC
	default:
		B = N
	case 4:
		goto aD
	}
b:
	bx = B
aE:
	if bx != 0 {
		af = c
		ag = as
		goto e
	}
j:
	by = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = by
	dq = *(*int32)(unsafe.Add(a, uint32(by+8)))
	P = 0
	ay = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bz & 2147418113
	if az == 858980353 {
		C = P
		goto c
	}
	if az == 1145307137 {
		C = P
		goto c
	}
	if bz&2 == 0 {
		goto aF
	}
	bC = ay
	aB = az
aG:
	if aB == 858980353 {
		C = P
		goto c
	}
	if aB == 1145307137 {
		C = P
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bC-4)))
	C = ds
c:
	x = base.B2i32(C == 0)
	goto A
ay:
	dj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if dj == 0 {
		goto az
	}
	af = c
	ag = A
	goto e
aA:
	au = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(au-8)))
	if av != 0 {
		goto aI
	}
aJ:
	dm = *(*int32)(unsafe.Add(a, uint32(au-4)))
	aw = dm & -4
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dn&2 == 0 {
		au = aw
		goto aH
	}
	bv = aw
	goto aB
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	if dl&126976 == 24576 {
		B = av
		goto b
	}
	goto aJ
aC:
	ax = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if ax == 0 {
		B = N
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dp&126976 == 24576 {
		goto aK
	}
	bw = 0
aL:
	B = bw
	goto b
aD:
	bx = O
	goto aE
aK:
	bw = ax
	goto aL
aF:
	bA = ay
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bA-4)))
	aA = dr & -4
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bB&2 == 0 {
		bA = aA
		goto aM
	}
	bC = aA
	aB = bB & 2147418113
	goto aG
B:
	if x != 0 {
		aV = x
		goto J
	}
	if s == 0 {
		G = x
		goto d
	}
	if s&3 != 0 {
		G = x
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = base.B2i32(bD&31 != 3)
	if bD&31 != 3 {
		G = bE
		goto d
	}
	aC = bE
	goto C
D:
	aD = 0
	dv = m.G1
	if dv == 2 {
		goto aN
	}
	Q = s
	bF = aD
	bG = aD
aO:
	dD = m.G1
	if dD == 2 {
		goto aP
	}
	bH = aD
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	aG = bF
	aH = bG
aS:
	dM = m.G1
	bI = 0
	if base.B2i32(dM == bI)|base.B2i32(bH == bI) != 0 {
		goto aT
	}
	bJ = Q
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bL = 1
	dZ = m.G1
	if dZ == bL {
		j = c
		k = aC
		l = e
		n = h
		o = f
		p = i
		q = bL
		goto a
	}
	aJ = bK
	goto E
aN:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(aE)))
	dB = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	Q = dA
	bF = dC
	bG = dB
	goto aO
aW:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Q
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aG
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bK = 0
	goto k
aP:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bH = dJ
	goto aQ
aR:
	dL = m.G0
	aF = dL - 16
	m.G0 = aF
	aG = aF + 15
	aH = aF
	goto aS
aT:
	m.StepsLeft = b - 1
	dN = Fn10564(m, Q, aG, 4925)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aW
	}
	bJ = dN
	goto aU
aV:
	m.G0 = aH + 16
	bK = bJ
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25345144
	if aJ&-3 != 0 {
		goto aX
	}
	bM = 25172449
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bM
	R = d + 16
	goto G
aX:
	bM = 25404089
	goto aY
H:
	S = 0
	d2 = m.G1
	if d2 == 2 {
		goto aZ
	}
	E = 25344518
	y = R
	bN = S
	bO = S
	aK = S
a0:
	ec = m.G1
	if ec == 2 {
		goto a1
	}
	T = S
a2:
	ej = m.G1
	if ej == 0 {
		goto a3
	}
	aL = bN
	t = bO
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	U = aL
a6:
	eo = m.G1
	bQ = 0
	if base.B2i32(eo == bQ)|base.B2i32(T == bQ) != 0 {
		goto a7
	}
	V = U
a8:
	er = m.G1
	if er == 0 {
		goto a9
	}
	W = aK
ba:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(T == 1) != 0 {
		goto bb
	}
	aM = y
bc:
	ew = m.G1
	if ew == 0 {
		goto bd
	}
	aN = E
	aO = aM
	aP = V
be:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(T == 2) != 0 {
		goto bf
	}
l:
	eC = m.G1
	if eC == 0 {
		goto bg
	}
m:
	eM = m.G1
	if eM == 1 {
		j = c
		k = R
		l = e
		n = h
		o = f
		p = i
		q = 2
		goto a
	}
	goto I
aZ:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 20
	d6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(D)))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = d7
	y = eb
	bN = d8
	bO = d9
	aK = ea
	goto a0
g:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aU
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aT
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	goto m
a1:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	T = ei
	goto a2
a3:
	ek = m.G0
	bP = ek - 16
	m.G0 = bP
	m.StepsLeft = b - 1
	el = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aL = base.B2i32(em == 2)
	t = bP
	goto a4
a5:
	if aL != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	U = t + 8
	goto a6
a7:
	m.StepsLeft = b - 1
	ep = Fn11103(m, U)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		aQ = E
		aR = y
		aS = U
		aT = aK
		aU = 0
		goto g
	}
	V = ep
	goto a8
a9:
	es = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = es
	goto ba
bb:
	m.StepsLeft = b - 1
	eu = Fn5049(m, 0, V, W, E, y)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ev = m.G1
	if ev == bR {
		aQ = E
		aR = y
		aS = V
		aT = W
		aU = bR
		goto g
	}
	aM = eu
	goto bc
bd:
	ex = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aM
	ey = *(*int32)(unsafe.Add(a, _consts[33]))
	aN = ex
	aO = ey
	aP = t + 12
	goto be
bf:
	bS = 1
	m.StepsLeft = b - 1
	eA = Fn10958(m, aN, aO, bS, aP)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bS {
		aQ = aN
		aR = aO
		aS = aP
		aT = W
		aU = 2
		goto g
	}
	goto l
bg:
	m.G0 = t + 16
	goto m
K:
	z = 0
	eO = m.G1
	if eO == 2 {
		goto bh
	}
	bU = z
	bV = z
bi:
	eV = m.G1
	if eV == 2 {
		goto bj
	}
	bW = z
bk:
	e2 = m.G1
	if e2 == 0 {
		goto bl
	}
	bZ = z
	Y = bU
	aX = bV
	b0 = z
	b1 = z
bm:
	e6 = m.G1
	if e6 == 0 {
		goto bn
	}
	a0 = Y
bo:
	e8 = m.G1
	b4 = 0
	if base.B2i32(e8 == b4)|base.B2i32(bW == b4) != 0 {
		goto bp
	}
bq:
	fa = m.G1
	if fa == 0 {
		goto br
	}
	Z = a0
h:
	fb = m.G1
	if fb == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fl = m.G1
	if fl == 1 {
		j = c
		k = aV
		l = e
		n = h
		o = f
		p = i
		q = 3
		goto a
	}
	aa = b7
	goto L
bh:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 8
	eS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = eU
	bV = eT
	goto bi
bt:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = b5
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aX
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = a0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 8
	b7 = 0
	goto n
bj:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bW = e1
	goto bk
bl:
	e3 = m.G0
	aW = e3 - 16
	m.G0 = aW
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = X
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	e5 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	bX = e4 + e5<<2
	bY = *(*int32)(unsafe.Add(a, uint32(X+8)))
	bZ = bY
	Y = 0
	aX = aW
	b0 = bX
	b1 = base.B2i32(uint32(bX) <= uint32(bY))
	goto bm
bn:
	if b1 != 0 {
		Z = Y
		goto h
	}
	aY = bZ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if e7&128 == 0 {
		goto bv
	}
	b3 = aY + 28
	if uint32(b3) < uint32(b0) {
		aY = b3
		goto bu
	}
	Z = Y
	goto h
bv:
	m.StepsLeft = b - 1
	aZ = Fn10813(m, b2)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		Z = aZ
		goto h
	}
	a0 = aZ
	goto bo
bp:
	b5 = 0
	m.StepsLeft = b - 1
	Fn5071(m, 25272390, b5)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bt
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.G0 = aX + 16
	b7 = Z
	goto n
M:
	b8 = fm
	goto N
O:
	ab = aa
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if fn&128 != 0 {
		a8 = ab
		goto Y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if a1 != 0 {
		ab = a1
		goto bw
	}
	a2 = a1
	goto P
Q:
	m.StepsLeft = b - 1
	fp = Fn11134(m)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		j = c
		k = a2
		l = e
		n = h
		o = f
		p = i
		q = 4
		goto a
	}
	ac = fp
	goto R
S:
	m.StepsLeft = b - 1
	Fn5301(m, ac, s)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		j = c
		k = ac
		l = e
		n = h
		o = f
		p = i
		q = 5
		goto a
	}
	goto T
U:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
V:
	b9 = 0
	fv = m.G1
	if fv == 2 {
		goto bx
	}
	H = s
	a4 = 3
	ca = b9
by:
	fD = m.G1
	if fD == 2 {
		goto bz
	}
	a5 = b9
bA:
	fK = m.G1
	fL = m.G1
	if fL != 0 {
		goto bB
	}
	ad = base.B2i32(H != 10)
bC:
	if ad != 0 {
		goto bD
	}
	cb = 1
bE:
	if cb != 0 {
		goto bF
	}
bG:
	fP = m.G1
	if fP == 0 {
		goto bH
	}
	a6 = ad
bI:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(a5 == 1) != 0 {
		goto bJ
	}
bK:
	fT = m.G1
	if fT == 0 {
		goto bL
	}
bM:
	f3 = m.G1
	if f3 == 1 {
		j = c
		k = G
		l = e
		n = h
		o = f
		p = i
		q = 6
		goto a
	}
	goto W
bx:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	fB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	H = fA
	a4 = fB
	ca = fC
	goto by
o:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cg
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = H
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cf
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	goto bM
bz:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a5 = fJ
	goto bA
bB:
	ad = ca
	goto bC
bD:
	cb = fK
	goto bE
bF:
	fM = m.G1
	cc = 0
	if base.B2i32(fM == cc)|base.B2i32(a5 == cc) != 0 {
		goto bN
	}
bO:
	fO = m.G1
	if fO == 0 {
		goto bP
	}
	goto bG
bN:
	cd = 0
	m.StepsLeft = b - 1
	Fn5071(m, 25280652, cd)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		cf = ad
		cg = cd
		goto o
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	fQ = Fn5085(m, H)
	a = m.M
	b = m.StepsLeft
	a6 = fQ
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5084(m, H, a6, a4)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fS = m.G1
	if fS == ce {
		cf = a6
		cg = ce
		goto o
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25248973
	f6 = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = f6
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5041(m, ae, 25190082, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		j = ae
		k = a8
		l = e
		n = h
		o = f
		p = i
		q = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	gb = *(*int32)(unsafe.Add(a, _consts[18]))
	a9 = gb
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5041(m, a9, 25240081, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		j = a9
		k = ag
		l = e
		n = h
		o = f
		p = i
		q = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9522(m, c)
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
	z = 27748944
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
	Fn5081(m, U, z)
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
	Fn5082(m, t, al)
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
	m.StepsLeft = b - 1
	be = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	Fn5611(m, c, g)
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
	bj = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn5041(m, Y, 25385246, d)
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
	Fn5185(m, c)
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
	dj = *(*int32)(unsafe.Add(a, _consts[34]))
	at = dj
	goto aM
aN:
	bo = 0
	m.StepsLeft = b - 1
	Fn5041(m, at, 25167197, bo)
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
	dB = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(dB) <= uint32(L) {
		ay = ab
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[4]))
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
	if dG&1 == 0 {
		goto aW
	}
	bt = bs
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
	dH = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dH
	goto aX
aY:
	az = 0
	goto aZ
W:
	m.StepsLeft = b - 1
	Fn5041(m, Z, 25385394, ad)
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
	m.StepsLeft = b - 1
	bu = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bu
	dO = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	m.StepsLeft = b - 1
	bv = Fn10810(m, dO)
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
	aF = 2642
	aG = ae
	aH = 2643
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
	m.StepsLeft = b - 1
	bA = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bA
	aK = bA
	aL = aJ
	goto a7
a8:
	m.StepsLeft = b - 1
	ed = Fn5258(m, aK, aF, aG, aH, aI)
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
	aN = 25214661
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
	eH = Fn5167(m, ag, aN)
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
	Fn5215(m, aP)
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
func Fn5619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c2, c3, c4, c5, c6, q, c7, c8, c9, da, db, r, s, bE, bF int32
	var bG, dc, dd, de, df, dg, dh, di, f, dj, dk, aK, aL, bH, aM, bI int32
	var dl, V, dm, W, dn, do, bJ, dp, dq, dr, ds, bK, dt, bL, du, bM int32
	var X, aN, g, dv, bN, aO, dw, aP, dx, bO, aQ, bP, dy, Y, dz, aR int32
	var dA, dB, bQ, dC, Z, aS, aa, dD, bR, bS, dE, dF, dG, dH, dI, ab int32
	var dJ, dK, dL, dM, aT, ac, ad, bT, dN, dO, dP, dQ, dR, dS, dT, ae int32
	var dU, dV, i, dW, C, af, dX, bU, dY, bV, dZ, d0, bW, d1, aU, d2 int32
	var d3, D, d4, aV, d5, d6, bX, d7, d8, aW, d9, ea, eb, ec, aX, aY int32
	var aZ, ed, ee, ef, eg, eh, ei, ag, ej, ek, el, em, en, bY, c, eo int32
	var bZ, a0, a1, b0, b1, b2, ep, ah, eq, E, e, ai, er, b3, es, a2 int32
	var b4, et, aj, b5, a3, eu, F, ev, ew, ex, ey, ez, G, eA, eB, eC int32
	var eD, eE, H, t, b6, b7, a4, eF, eG, eH, eI, eJ, eK, eL, ak, eM int32
	var eN, b8, eO, eP, a5, h, eQ, al, eR, b9, eS, eT, am, eU, eV, an int32
	var eW, eX, ca, eY, a6, eZ, e0, e1, a7, a8, a9, e2, cb, e3, e4, e5 int32
	var ba, bb, bc, bd, be, e6, e7, e8, e9, fa, fb, I, fc, fd, fe, cc int32
	var ff, ao, fg, cd, ce, J, d, fh, cf, fi, ap, fj, fk, fl, fm, fn int32
	var bf, fo, fp, fq, K, cg, ch, fr, fs, ft, fu, fv, fw, fx, aq, fy int32
	var fz, ci, fA, u, bg, fB, fC, fD, fE, fF, fG, fH, fI, cj, ck, ar int32
	var cl, fJ, as, fK, cm, fL, fM, cn, fN, L, fO, co, fP, fQ, fR, fS int32
	var bh, bi, fT, fU, fV, fW, fX, fY, bj, fZ, f0, f1, f2, f3, cp, cq int32
	var cr, at, v, f4, bk, f5, au, f6, f7, f8, f9, ga, av, gb, gc, gd int32
	var ge, N, aw, cs, ct, gf, gg, gh, gi, gj, gk, gl, ax, gm, gn, cu int32
	var gp, gq, bl, w, x, gr, gs, gt, gu, cv, gv, ay, gw, cw, gx, gy int32
	var bm, gz, O, gA, cx, gB, gC, gD, P, gE, bn, bo, gF, gG, gH, gI int32
	var gJ, gK, az, gL, gM, gN, cy, gO, aA, gP, cz, cA, gQ, cB, cC, cD int32
	var aB, y, gR, bp, bq, br, bs, gS, gT, gU, bt, aC, z, aD, gV, cE int32
	var cF, cG, aE, A, gW, cH, bu, bv, bw, bx, gX, cI, gY, gZ, g0, g1 int32
	var g2, g3, g4, cJ, g5, g6, g7, g8, g9, ha, hb, Q, hc, hd, aF, he int32
	var hf, R, hg, cK, hh, cL, cM, hi, hj, by, hk, cN, hl, hm, aG, hn int32
	var bz, ho, hp, bA, hq, cO, hr, hs, cP, ht, hu, hv, aH, aI, hw, hx int32
	var hy, hz, hA, cQ, hB, hC, hD, hE, hF, hG, hH, j, S, aJ, T, hI int32
	var cR, cS, cT, cU, cV, bB, bC, hJ, cW, hK, hL, k, l, n, o, p int32
	var hM, hN, hO, hP, hQ, hR, B, hS, hT, hU int32
	var hV, cX, cY, bD, cZ, c0, c1 int64
	_, _, _ = ea, e3, ho
	U = 0
	c2 = m.G1
	if c2 == 2 {
		goto x
	}
	r = l0
	s = l1
	bE = U
	bF = U
	bG = U
	cX = 0
y:
	dc = m.G1
	if dc == 2 {
		goto z
	}
	f = U
A:
	dj = m.G1
	if dj == 0 {
		goto B
	}
	X = bE
	aN = bF
	g = bG
	bD = cX
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	aS = X
	aa = aN
E:
	dD = m.G1
	bR = 0
	if base.B2i32(dD == bR)|base.B2i32(f == bR) != 0 {
		goto F
	}
G:
	en = m.G1
	if en == 0 {
		goto H
	}
	bY = aS
	c = aa
I:
	eo = m.G1
	if eo == 0 {
		goto J
	}
	E = r
	e = s
	ai = bY
K:
	er = m.G1
	if er == 0 {
		goto L
	}
	a3 = ai
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
O:
	ao = a3
e:
	fg = m.G1
	if fg == 0 {
		goto P
	}
	J = E
	d = ao
Q:
	fh = m.G1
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
	gQ = m.G1
	if gQ == 0 {
		goto V
	}
	bp = cA
	bq = e
	br = d
	bs = c
W:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	gU = m.G1
	if gU == 0 {
		goto Z
	}
	bt = bp
	aC = bq
	z = br
	aD = bs
o:
	gV = m.G1
	if gV == 0 {
		goto aa
	}
	cH = bt
ab:
	bu = cH
	bv = aC
	bw = z
	bx = aD
ac:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
ae:
	hH = m.G1
	if hH == 0 {
		goto af
	}
	j = bu
	S = bv
	aJ = bw
	T = bx
f:
	hI = m.G1
	if hI == 0 {
		goto ag
	}
	bB = S
	bC = aJ
ah:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	hL = m.G1
	if hL == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 28
	c6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	da = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hV = *(*int64)(unsafe.Add(a, uint32(q)+20))
	db = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = c7
	s = db
	bE = c8
	bF = c9
	bG = da
	cX = hV
	goto y
a:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = p
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = bD
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 28
	m.StepsLeft = b
	return 0
z:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	f = di
	goto A
B:
	dk = m.G0
	aK = dk - 16
	m.G0 = aK
	aL = 0
	bH = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dn == 1 {
		goto ap
	}
aq:
	if W == 0 {
		goto ar
	}
	bK = W + 328
as:
	dt = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = dt
at:
	bM = bL
au:
	cY = base.I64_extend_i32_u(r) * base.I64_extend_i32_u(s)
	X = base.B2i32(int64(uint64(cY)>>32) == 0)
	aN = bM
	g = aK
	bD = cY
	goto C
av:
	du = *(*int32)(unsafe.Add(a, uint32(V+328)))
	bM = du
	goto au
al:
	aM = *(*int32)(unsafe.Add(a, _consts[31]))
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
	dl = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	V = dl
	goto am
an:
	dm = *(*int32)(unsafe.Add(a, _consts[23]))
	if dm == 0 {
		goto av
	}
	goto ao
ap:
	do = *(*int32)(unsafe.Add(a, _consts[36]))
	bJ = do + 616
	dp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dp != 0 {
		bK = bJ
		goto as
	}
	goto aq
ar:
	dq = *(*int32)(unsafe.Add(a, _consts[36]))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+32)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+328)))
	bL = ds
	goto at
D:
	if X != 0 {
		bY = X
		c = aN
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = 0
	dw = m.G0
	aP = dw - 16
	m.G0 = aP
	dx = *(*int32)(unsafe.Add(a, _consts[36]))
	if dx != 0 {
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
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dA = Fn5587(m, aR)
	a = m.M
	b = m.StepsLeft
	bQ = dA
aC:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+16))))
	Z = int32(uint32(dC)>>6) & 1
	goto ax
aD:
	dB = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	bQ = dB
	goto aC
ay:
	m.StepsLeft = b - 1
	aQ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	dy = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	Y = dy
	goto az
aA:
	dz = *(*int32)(unsafe.Add(a, _consts[23]))
	if dz == 0 {
		goto aD
	}
	goto aB
F:
	bS = 0
	dE = m.G1
	if dE == 2 {
		goto aE
	}
	aT = aa
	ac = 25172870
	ad = g
	bT = bS
aF:
	dN = m.G1
	if dN == 2 {
		goto aG
	}
	ae = bS
aH:
	dU = m.G1
	if dU == 0 {
		goto aI
	}
	C = aT
	af = bT
aJ:
	dX = m.G1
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
	d2 = m.G1
	if d2 == 0 {
		goto aO
	}
	D = ad
aP:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ae == 1) != 0 {
		goto aQ
	}
	bX = aU
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
	aW = bX
aT:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ae == 2) != 0 {
		goto aU
	}
aV:
	ec = m.G1
	if ec == 0 {
		goto aW
	}
aX:
	em = m.G1
	if em == 1 {
		k = r
		l = s
		n = aS
		o = aa
		p = 0
		goto a
	}
	goto G
aE:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aT = dJ
	ac = dM
	ad = dK
	bT = dL
	goto aF
g:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aZ
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = af
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	goto aX
aG:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ae = dT
	goto aH
aI:
	dV = m.G0
	i = dV - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	m.StepsLeft = b - 1
	dW = Fn10279(m)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(dW == 0)
	af = i
	goto aJ
aK:
	bU = dX
	goto aL
aM:
	dY = m.G1
	bV = 0
	if base.B2i32(dY == bV)|base.B2i32(ae == bV) != 0 {
		goto aY
	}
	bW = C
aZ:
	d1 = m.G1
	if d1 == 0 {
		goto a0
	}
	aU = bW
	goto aN
aY:
	m.StepsLeft = b - 1
	dZ = Fn10170(m, 2796, af)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		aX = C
		aY = ad
		aZ = 0
		goto g
	}
	bW = dZ
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	d3 = *(*int32)(unsafe.Add(a, _consts[37]))
	D = d3
	goto aP
aQ:
	aV = 1
	m.StepsLeft = b - 1
	d5 = Fn12642(m, 25378379, 8, aV, D)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == aV {
		aX = aU
		aY = D
		aZ = aV
		goto g
	}
	bX = d5
	goto aR
aS:
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aW = d8
	goto aT
aU:
	m.StepsLeft = b - 1
	ea = Fn12402(m, D, ac, aW)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		aX = aW
		aY = D
		aZ = 2
		goto g
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if bZ == 0 {
		goto a1
	}
	b2 = bZ
a2:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b2+320))))
	ah = ep ^ 1
h:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	E = base.I32_wrap_i64(bD)
	e = ah
	ai = base.B2i32(eq&72 != 64)
	goto K
a1:
	a0 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[22]))
	es = base.B2i32(b3 == 0)
	if b3 == 0 {
		ao = es
		goto e
	}
	a2 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[38]))
	if b4 == a2 {
		aj = a2
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(b4+168)))
	if et != 0 {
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
	ev = m.G1
	if ev == 2 {
		goto a3
	}
	H = 25327538
	t = F
	b6 = F
	b7 = F
	a4 = F
a4:
	eF = m.G1
	if eF == 2 {
		goto a5
	}
	ak = F
a6:
	eM = m.G1
	if eM == 0 {
		goto a7
	}
	a5 = b6
	h = b7
a8:
	eQ = m.G1
	if eQ == 0 {
		goto a9
	}
	al = a5
ba:
	eR = m.G1
	b9 = 0
	if base.B2i32(eR == b9)|base.B2i32(ak == b9) != 0 {
		goto bb
	}
	am = al
bc:
	eU = m.G1
	if eU == 0 {
		goto bd
	}
	an = a4
be:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(ak == 1) != 0 {
		goto bf
	}
	a6 = t
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	a7 = H
	a8 = a6
	a9 = am
bi:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(ak == 2) != 0 {
		goto bj
	}
s:
	e5 = m.G1
	if e5 == 0 {
		goto bk
	}
t:
	cc = 1
	ff = m.G1
	if ff == cc {
		k = E
		l = e
		n = a3
		o = c
		p = cc
		goto a
	}
	goto O
a3:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 20
	ez = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(G)))
	eB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = eA
	t = eE
	b6 = eB
	b7 = eC
	a4 = eD
	goto a4
i:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = be
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bd
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 20
	goto t
a5:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ak = eL
	goto a6
a7:
	eN = m.G0
	b8 = eN - 16
	m.G0 = b8
	m.StepsLeft = b - 1
	eO = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	a5 = base.B2i32(eP == 2)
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
	eS = Fn11103(m, al)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		ba = H
		bb = t
		bc = al
		bd = a4
		be = 0
		goto i
	}
	am = eS
	goto bc
bd:
	eV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = eV
	goto be
bf:
	m.StepsLeft = b - 1
	eX = Fn5049(m, 0, am, an, H, t)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eY = m.G1
	if eY == ca {
		ba = H
		bb = t
		bc = am
		bd = an
		be = ca
		goto i
	}
	a6 = eX
	goto bg
bh:
	e0 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a6
	e1 = *(*int32)(unsafe.Add(a, _consts[33]))
	a7 = e0
	a8 = e1
	a9 = h + 12
	goto bi
bj:
	cb = 1
	m.StepsLeft = b - 1
	e3 = Fn10958(m, a7, a8, cb, a9)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == cb {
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
	cf = fh
	goto S
T:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 2) != 0 {
		goto bn
	}
bo:
	f3 = m.G1
	if f3 == 0 {
		goto bp
	}
	bk = J
bq:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
	aA = bk
bs:
	gP = m.G1
	if gP == 0 {
		goto bt
	}
	cA = aA
	goto U
bn:
	ap = 0
	fj = m.G1
	if fj == 2 {
		goto bu
	}
	K = c
	cg = ap
	ch = ap
bv:
	fr = m.G1
	if fr == 2 {
		goto bw
	}
	aq = ap
bx:
	fy = m.G1
	if fy == 0 {
		goto by
	}
	u = cg
	bg = ch
bz:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
	ar = bg
	cl = ap
bB:
	fJ = m.G1
	if fJ == 0 {
		goto bC
	}
	as = K
bD:
	fK = m.G1
	cm = 0
	if base.B2i32(fK == cm)|base.B2i32(aq == cm) != 0 {
		goto bE
	}
	cn = as
bF:
	fN = m.G1
	if fN == 0 {
		goto b
	}
	L = cn
bG:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(aq == 1) != 0 {
		goto bH
	}
bI:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(aq == 2) != 0 {
		goto bJ
	}
b:
	fS = m.G1
	if fS == 0 {
		goto bK
	}
u:
	f2 = m.G1
	if f2 == 1 {
		k = J
		l = e
		n = d
		o = c
		p = 2
		goto a
	}
	goto bo
bu:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 12
	fn = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bf)))
	fp = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	K = fo
	cg = fq
	ch = fp
	goto bv
j:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bi
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = u
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	goto u
bw:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	aq = fx
	goto bx
by:
	fz = m.G0
	ci = fz - 16
	m.G0 = ci
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	u = ci
	bg = base.B2i32(fA != 1)
	goto bz
bA:
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fC = Fn10279(m)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, _consts[40]))
	fE = *(*int32)(unsafe.Add(a, _consts[36]))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+608)))
	if fF != 0 {
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if fG&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fH = Fn10279(m)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fI = Fn10171(m)
	a = m.M
	b = m.StepsLeft
	cj = 9
	if fD&cj == cj {
		goto bL
	}
	ck = 45568
bM:
	ar = ck
	cl = fI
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
	fL = Fn10170(m, 2834, as)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		bh = as
		bi = 0
		goto j
	}
	cn = fL
	goto bF
bH:
	m.StepsLeft = b - 1
	Fn5653(m, L)
	a = m.M
	b = m.StepsLeft
	co = 1
	fP = m.G1
	if fP == co {
		bh = L
		bi = co
		goto j
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5732(m, L, ar)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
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
	cZ = base.I64_extend_i32_u(cp) * base.I64_extend_i32_u(d)
	cq = base.I32_wrap_i64(cZ)
	if uint32(cp|d) < 65536 {
		at = cq
		goto bN
	}
	if base.I32_wrap_i64(int64(uint64(cZ)>>32)) != 0 {
		goto bO
	}
	cr = cq
bP:
	at = cr
bN:
	m.StepsLeft = b - 1
	v = Fn12695(m, at)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto k
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(v-4))))
	if f4&3 == 0 {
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
	f6 = m.G1
	if f6 == 2 {
		goto bQ
	}
	N = c
	aw = 107008
	cs = au
	ct = au
bR:
	gf = m.G1
	if gf == 2 {
		goto bS
	}
	ax = au
bT:
	gm = m.G1
	if gm == 0 {
		goto bU
	}
	bl = au
	w = cs
	x = ct
bV:
	gr = m.G1
	if gr == 0 {
		goto bW
	}
	cv = bl
bX:
	gv = m.G1
	if gv == 0 {
		goto bY
	}
	ay = N
bZ:
	gw = m.G1
	cw = 0
	if base.B2i32(gw == cw)|base.B2i32(ax == cw) != 0 {
		goto b0
	}
	bm = ay
b1:
	gz = m.G1
	if gz == 0 {
		goto b2
	}
	O = bm
b3:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(ax == 1) != 0 {
		goto b4
	}
b5:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(ax == 2) != 0 {
		goto b6
	}
b7:
	P = w
c:
	gE = m.G1
	if gE == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gO = m.G1
	if gO == 1 {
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
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(av)))
	gc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = gb
	aw = gc
	cs = ge
	ct = gd
	goto bR
l:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bo
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = w
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 16
	cy = 0
	goto v
bS:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ax = gl
	goto bT
bU:
	gn = m.G0
	cu = gn - 16
	m.G0 = cu
	gp = *(*int32)(unsafe.Add(a, _consts[36]))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+608)))
	bl = gq
	w = 1
	x = cu
	goto bV
bW:
	if bl != 0 {
		P = w
		goto c
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if gs&8 != 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gt = Fn10279(m)
	a = m.M
	b = m.StepsLeft
	if gt == 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gu = Fn10171(m)
	a = m.M
	b = m.StepsLeft
	cv = gu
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
	gx = Fn10170(m, 2834, ay)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		bn = ay
		bo = 0
		goto l
	}
	bm = gx
	goto b1
b2:
	P = base.B2i32(bm != 0)
	goto c
b4:
	m.StepsLeft = b - 1
	Fn5653(m, O)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gB = m.G1
	if gB == cx {
		bn = O
		bo = cx
		goto l
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5732(m, O, aw)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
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
	c0 = base.I64_extend_i32_u(cB) * base.I64_extend_i32_u(d)
	cC = base.I32_wrap_i64(c0)
	if uint32(cB|d) < 65536 {
		aB = cC
		goto b9
	}
	if base.I32_wrap_i64(int64(uint64(c0)>>32)) != 0 {
		goto ca
	}
	cD = cC
cb:
	aB = cD
b9:
	m.StepsLeft = b - 1
	y = Fn12695(m, aB)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto m
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(y-4))))
	if gR&3 == 0 {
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
	Fn5592(m)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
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
	c1 = base.I64_extend_i32_u(cE) * base.I64_extend_i32_u(z)
	cF = base.I32_wrap_i64(c1)
	if uint32(cE|z) < 65536 {
		aE = cF
		goto cc
	}
	if base.I32_wrap_i64(int64(uint64(c1)>>32)) != 0 {
		goto cd
	}
	cG = cF
ce:
	aE = cG
cc:
	m.StepsLeft = b - 1
	A = Fn12695(m, aE)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto n
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(A-4))))
	if gW&3 == 0 {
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
	gY = m.G1
	if gY == 2 {
		goto cf
	}
	cJ = cI
cg:
	g5 = m.G1
	if g5 == 2 {
		goto ch
	}
	Q = cI
ci:
	hc = m.G1
	if hc == 0 {
		goto cj
	}
	aF = cJ
ck:
	he = m.G1
	if he == 0 {
		goto cl
	}
	R = aF
cm:
	hg = m.G1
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
	hl = m.G1
	if hl == 0 {
		goto cr
	}
	aG = cN
cs:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(Q == 1) != 0 {
		goto ct
	}
cu:
	bA = aG
cv:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(Q == 2) != 0 {
		goto cw
	}
cx:
	hs = m.G1
	if hs == 0 {
		goto cy
	}
	cP = bA
cz:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(Q == 3) != 0 {
		goto cA
	}
cB:
	hv = m.G1
	if hv == 0 {
		goto cC
	}
cD:
	hG = m.G1
	if hG == 1 {
		k = bu
		l = bv
		n = bw
		o = bx
		p = 5
		goto a
	}
	goto ae
cf:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cJ = g4
	goto cg
d:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = aI
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + cQ
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = aH
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + cQ
	goto cD
ch:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	Q = hb
	goto ci
cj:
	m.StepsLeft = b - 1
	hd = Fn10171(m)
	a = m.M
	b = m.StepsLeft
	aF = hd
	goto ck
cl:
	if aF != 0 {
		cP = aF
		goto cz
	}
	m.StepsLeft = b - 1
	hf = Fn10279(m)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(hf == 0)
	goto cm
cn:
	cK = hg
	goto co
cp:
	hh = m.G1
	cL = 0
	if base.B2i32(hh == cL)|base.B2i32(Q == cL) != 0 {
		goto cE
	}
	by = R
cF:
	hk = m.G1
	if hk == 0 {
		bA = by
		goto cv
	}
	cN = by
	goto cq
cE:
	cM = 0
	m.StepsLeft = b - 1
	hi = Fn10170(m, 2814, cM)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		aH = R
		aI = cM
		goto d
	}
	by = hi
	goto cF
cr:
	hm = *(*int32)(unsafe.Add(a, _consts[37]))
	aG = hm
	goto cs
ct:
	bz = 1
	m.StepsLeft = b - 1
	ho = Fn12642(m, 25388586, 34, bz, aG)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == bz {
		aH = aG
		aI = bz
		goto d
	}
	goto cu
cw:
	cO = 1
	m.StepsLeft = b - 1
	Fn12548(m, cO)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == cO {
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
	Fn5592(m)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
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
	cW = 0
	m.StepsLeft = b - 1
	Fn5799(m, T, bC, cW, cW, bB)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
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
func Fn5642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bc, bd, be, bf, bg, k, bh, bi, bj, bk, bl, bm, c, A, s int32
	var ab, B, ac, bn, bo, bp, bq, br, bs, bt, C, bu, bv, ad, ae, bw int32
	var t, e, bx, af, D, by, ag, u, bz, bA, bB, bC, bD, v, bE, bF int32
	var bG, bH, n, ah, ai, aj, bI, bJ, bK, bL, bM, bN, bO, ak, bP, bQ int32
	var o, E, bR, bS, al, bT, d, F, G, bU, w, H, bV, am, bW, bX int32
	var I, J, bY, an, ao, bZ, b0, b1, b2, b3, b4, b5, b6, b7, x, b8 int32
	var b9, ca, cb, cc, ap, p, K, cd, ce, L, cf, aq, cg, N, ch, O int32
	var ci, cj, ck, cl, cm, ar, cn, co, as, at, cp, cq, cr, cs, ct, cu int32
	var cv, P, cw, cx, Q, y, f, cy, au, cz, cA, R, cB, S, cC, T int32
	var cD, av, cE, cF, aw, ax, cG, cH, cI, cJ, cK, cL, ay, cM, cN, cO int32
	var az, cP, cQ, U, aA, aB, aC, cR, cS, aD, cT, cU, z, cV, g, cW int32
	var aE, cX, cY, V, cZ, aF, c0, c1, h, c2, aG, c3, c4, W, c5, aH int32
	var c6, aI, aJ, c7, c8, c9, i, da, aK, db, dc, X, dd, aL, de, df int32
	var j, dg, aM, dh, di, Y, dj, aN, dk, aO, aP, aQ, dl, dm, dn, do int32
	var dp, dq, l, dr, ds, dt int32
	var du, Z, aR, dv, dw, aS, dx, aT, dy, aU, aV, aW, aX, aY, q, aZ int64
	var dz, a0, a1, dA, a2, a3, a4, a5, a6, dB, a7, a8, a9, ba, bb, aa int64
	var dC, dD, dE, dF, dG int64
	r = 0
	bc = m.G1
	if bc == 2 {
		goto n
	}
	c = l0
	A = l1
	s = l2
	ab = r
	B = r
	Z = 0
	ac = r
o:
	bn = m.G1
	if bn == 2 {
		goto p
	}
	C = r
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	t = ab
	e = ac
s:
	bx = m.G1
	if t != 0 {
		goto t
	}
	af = 1
u:
	D = 0
	by = m.G1
	if base.B2i32(by == D)|base.B2i32(C == D) != 0 {
		goto v
	}
	ag = D
w:
	if ag != 0 {
		goto x
	}
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	p = t
	K = B
A:
	cd = m.G1
	if cd == 0 {
		goto B
	}
	L = K
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	N = L
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 1) != 0 {
		goto F
	}
	q = Z
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
c:
	cR = m.G1
	if cR == 0 {
		goto I
	}
d:
	cS = m.G1
	if cS == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
n:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 32
	bg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	du = *(*int64)(unsafe.Add(a, uint32(k)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bh
	A = bm
	s = bi
	ab = bj
	B = bk
	Z = du
	ac = bl
	goto o
e:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aQ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = Z
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 32
	m.StepsLeft = b
	return
p:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	C = bt
	goto q
r:
	bv = m.G0
	ad = 16
	ae = bv - ad
	m.G0 = ae
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	t = base.B2i32(bw&ad == 0)
	e = ae
	goto s
t:
	af = bx
	goto u
v:
	ag = af
	goto w
x:
	u = 0
	bz = m.G1
	if bz == 2 {
		goto L
	}
	n = 268435456
	ah = u
	ai = u
	aj = u
M:
	bI = m.G1
	if bI == 2 {
		goto N
	}
	ak = u
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	d = ah
	F = ai
	G = aj
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	I = n
	J = G
S:
	bY = m.G1
	an = 0
	if base.B2i32(bY == an)|base.B2i32(ak == an) != 0 {
		goto T
	}
b:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
f:
	cb = m.G1
	if cb == 1 {
		aO = t
		aP = B
		aQ = 0
		goto e
	}
	goto y
L:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	n = bE
	ah = bF
	ai = bH
	aj = bG
	goto M
V:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ao
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	goto f
N:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ak = bO
	goto O
P:
	bQ = m.G0
	o = bQ - 48
	m.G0 = o
	E = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	bR = *(*int32)(unsafe.Add(a, _consts[22]))
	if bR == E {
		goto W
	}
	al = E
X:
	bT = *(*int32)(unsafe.Add(a, _consts[42]))
	d = o
	F = al
	G = base.B2i32(bT&n == 0)
	goto Q
W:
	m.StepsLeft = b - 1
	Fn11443(m, o+4)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = bS
	goto X
R:
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	H = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if H == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	bW = *(*int32)(unsafe.Add(a, uint32(am+524)))
	if bW&n == 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	I = d + 4
	J = am + 520
	goto S
T:
	ao = 0
	m.StepsLeft = b - 1
	Fn11463(m, I, J, ao)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto V
	}
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	b1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if b1 == 0 {
		goto Y
	}
Z:
	m.G0 = d + 48
	goto f
Y:
	m.StepsLeft = b - 1
	Fn11444(m, d+4)
	a = m.M
	b = m.StepsLeft
	goto Z
z:
	ap = c + 672
	dv = *(*int64)(unsafe.Add(a, uint32(ap)))
	p = ap
	K = base.B2i32(dv == 0)
	goto A
B:
	if K != 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+560)))
	L = base.B2i32(ce == 0)
	goto C
D:
	if L != 0 {
		goto c
	}
	aq = c + 572
	cg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cg == 0 {
		goto c
	}
	N = aq
	goto E
F:
	O = 0
	ci = m.G1
	if ci == 2 {
		goto aa
	}
	as = O
	at = O
ab:
	cp = m.G1
	if cp == 2 {
		goto ac
	}
	P = O
ad:
	cw = m.G1
	if cw == 0 {
		goto ae
	}
	y = as
	f = at
af:
	cy = m.G1
	au = 0
	if base.B2i32(cy == au)|base.B2i32(P == au) != 0 {
		goto ag
	}
	R = y
ah:
	cB = m.G1
	if cB != 0 {
		goto ai
	}
	S = base.B2i32(R == 0)
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
	T = S
al:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(P == 1) != 0 {
		goto am
	}
g:
	cF = m.G1
	if cF == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = 1
	cP = m.G1
	if cP == az {
		aO = p
		aP = N
		aQ = az
		goto e
	}
	q = aY
	goto G
aa:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	co = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = co
	at = cn
	goto ab
i:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ax
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = f
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aY = 0
	goto h
ac:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	P = cv
	goto ad
ae:
	cx = m.G0
	Q = cx - 32
	m.G0 = Q
	y = Q + 16
	f = Q
	goto af
ag:
	m.StepsLeft = b - 1
	cz = Fn12436(m, 28445888, y)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aw = y
		ax = 0
		goto i
	}
	R = cz
	goto ah
ai:
	S = R
	goto aj
ak:
	if S != 0 {
		goto g
	}
	T = f + 16
	goto al
am:
	m.StepsLeft = b - 1
	Fn10321(m, T)
	a = m.M
	b = m.StepsLeft
	av = 1
	cE = m.G1
	if cE == av {
		aw = T
		ax = av
		goto i
	}
	goto g
an:
	dw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aS = 0
	m.StepsLeft = b - 1
	Fn12719(m, f, dw, aS, 1000000000, aS)
	a = m.M
	b = m.StepsLeft
	dx = int64(*(*int32)(unsafe.Add(a, uint32(f)+24)))
	aT = *(*int64)(unsafe.Add(a, uint32(f)))
	dy = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + 32
	aU = dx + aT
	aV = -1
	if uint64(aU) < uint64(aT) {
		goto ao
	}
	aW = aU
ap:
	if dy != 0 {
		goto aq
	}
	aX = aW
ar:
	aY = aX
	goto h
ao:
	aW = aV
	goto ap
aq:
	aX = aV
	goto ar
H:
	U = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = U + 48
	aZ = *(*int64)(unsafe.Add(a, uint32(aA)))
	dz = *(*int64)(unsafe.Add(a, uint32(c+688)))
	a0 = aZ + dz
	if uint64(a0) < uint64(aZ) {
		goto as
	}
	a1 = a0
at:
	*(*int64)(unsafe.Add(a, uint32(aA))) = a1
	dA = *(*int64)(unsafe.Add(a, uint32(c+672)))
	a2 = q - dA
	aB = U + 40
	a3 = *(*int64)(unsafe.Add(a, uint32(aB)))
	if uint64(q) < uint64(a2) {
		goto au
	}
	a4 = a2
av:
	a5 = a3 + a4
	if uint64(a5) < uint64(a3) {
		goto aw
	}
	a6 = a5
ax:
	*(*int64)(unsafe.Add(a, uint32(aB))) = a6
	dB = *(*int64)(unsafe.Add(a, uint32(c+680)))
	a7 = q - dB
	aC = U + 56
	a8 = *(*int64)(unsafe.Add(a, uint32(aC)))
	if uint64(q) < uint64(a7) {
		goto ay
	}
	a9 = a7
az:
	ba = a8 + a9
	if uint64(ba) < uint64(a8) {
		goto aA
	}
	bb = ba
aB:
	*(*int64)(unsafe.Add(a, uint32(aC))) = bb
	goto c
as:
	a1 = -1
	goto at
au:
	a4 = 0
	goto av
aw:
	a6 = -1
	goto ax
ay:
	a9 = 0
	goto az
aA:
	bb = -1
	goto aB
I:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(p))) = aa
	goto d
J:
	aD = c + 16
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	cU = cT & 65471
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(cU)
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(c+616))))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(c+620))))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(c+628))))
	dF = *(*int64)(unsafe.Add(a, uint32(c+720)))
	dG = *(*int64)(unsafe.Add(a, uint32(c+744)))
	*(*int64)(unsafe.Add(a, uint32(c+1392))) = dG
	*(*int64)(unsafe.Add(a, uint32(c+1384))) = dF
	*(*int64)(unsafe.Add(a, uint32(c+1376))) = dE
	*(*int64)(unsafe.Add(a, uint32(c+1368))) = dD
	*(*int64)(unsafe.Add(a, uint32(c+1360))) = dC
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	switch A - 3 {
	case 0:
		goto aC
	case 1, 2:
		goto aD
	default:
	}
	if z == 0 {
		goto a
	}
	aI = c + 16
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if aJ&512 != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	df = *(*int32)(unsafe.Add(a, _consts[22]))
	if df != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	dg = *(*int32)(unsafe.Add(a, uint32(j+184)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if dg != aM {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j+188)))
	di = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if dh != di {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10057(m, j, aM)
	a = m.M
	b = m.StepsLeft
j:
	Y = j + 48
	dj = *(*int32)(unsafe.Add(a, uint32(Y)))
	aN = dj - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aN
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dk == 0 {
		goto aF
	}
a:
	m.G0 = e + 16
	goto K
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	c1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if c1 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	c2 = *(*int32)(unsafe.Add(a, uint32(h+184)))
	aG = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if c2 != aG {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h+188)))
	c4 = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if c3 != c4 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10057(m, h, aG)
	a = m.M
	b = m.StepsLeft
k:
	W = h + 48
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	aH = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aH
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aH
	c6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if c6 == 0 {
		goto aG
	}
aH:
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	cV = *(*int32)(unsafe.Add(a, _consts[22]))
	if cV != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[36]))
	cW = *(*int32)(unsafe.Add(a, uint32(g+184)))
	aE = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if cW != aE {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g+188)))
	cY = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if cX != cY {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10057(m, g, aE)
	a = m.M
	b = m.StepsLeft
l:
	V = g + 48
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	aF = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aF
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if c0 == 0 {
		goto aI
	}
aJ:
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto aJ
aG:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, h+40)
	a = m.M
	b = m.StepsLeft
	goto aH
aE:
	c7 = aJ & 65023
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c8
	c9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if c9 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[36]))
	da = *(*int32)(unsafe.Add(a, uint32(i+184)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if da != aK {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(i+188)))
	dc = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if db != dc {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10057(m, i, aK)
	a = m.M
	b = m.StepsLeft
m:
	X = i + 48
	dd = *(*int32)(unsafe.Add(a, uint32(X)))
	aL = dd - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aL
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aL
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	if de == 0 {
		goto aK
	}
aL:
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(i+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, i+40)
	a = m.M
	b = m.StepsLeft
	goto aL
aF:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn5756(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, W, X, Y, Z int32
	var aa, aL, aM, aN, aO, aP, aQ, aR, r, aS, aT, e, y, ab, z, ac int32
	var aU, s, aV, t, aW, aX, ad, aY, aZ, a0, a1, ae, a2, af, a3, n int32
	var ag, ah, a4, o, u, c, d, A, a5, ai, a6, a7, a8, aj, a9, ak int32
	var v, w, ba, B, bb, bc, bd, be, bf, i, bg, bh, bi, bj, bk, bl int32
	var C, D, E, F, al, am, bm, bn, bo, bp, bq, br, bs, an, bt, bu int32
	var G, ao, H, I, bv, ap, bw, bx, by, bz, bA, bB, bC, bD, bE, j int32
	var bF, bG, bH, aq, bI, bJ, bK, bL, k, bM, bN, J, bO, ar, bP, as int32
	var K, L, N, f, bQ, bR, bS, p, bT, at, au, O, bU, av, aw, P int32
	var Q, R, bV, bW, bX, bY, bZ, b0, l, b1, b2, b3 int32
	var b4, x, b5, S, ax, T, ay, az, U, aA, V float64
	var q int64
	_, _ = bw, bK
	g = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	W = g
	X = g
	Y = g
	Z = g
	x = float64(0)
	aa = g
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	r = g
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	o = W
	u = X
	c = Y
	d = Z
	A = aa
j:
	a5 = m.G1
	ai = 0
	if base.B2i32(a5 == ai)|base.B2i32(r == ai) != 0 {
		goto k
	}
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	v = o
	w = u
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	S = x
r:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(r == 2) != 0 {
		goto s
	}
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 28
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*float64)(unsafe.Add(a, uint32(h)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = aG
	X = aK
	Y = aH
	Z = aI
	x = b4
	aa = aJ
	goto f
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = R
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = A
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 28
	m.StepsLeft = b
	return
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	r = aR
	goto h
i:
	aT = m.G0
	e = aT + -64
	m.G0 = e
	y = 0
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	if ab == y {
		goto w
	}
	s = ab
x:
	if s != 0 {
		goto y
	}
z:
	t = s
b:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aW == 1 {
		goto A
	}
B:
	if t == 0 {
		goto C
	}
	ae = t + 328
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = a2
E:
	n = af
F:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2821
	ah = n + 16
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	o = ah
	u = a4
	c = e
	d = n
	A = ag
	goto j
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s+328)))
	n = a3
	goto F
w:
	z = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	if z == 0 {
		t = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if ac == 0 {
		t = y
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	s = aU
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	if aV == 0 {
		goto G
	}
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = aX + 616
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aY != 0 {
		ae = ad
		goto D
	}
	goto B
C:
	aZ = *(*int32)(unsafe.Add(a, _consts[36]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+328)))
	af = a1
	goto E
k:
	m.StepsLeft = b - 1
	Fn5653(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		P = o
		Q = u
		V = x
		R = 0
		goto a
	}
	goto l
m:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	aj = 32
	a9 = a8 | aj
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a9)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(u&aj == 0))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q
	ak = c + 4
	v = ak
	w = ak
	goto n
o:
	B = 0
	bb = m.G1
	if bb == 2 {
		goto H
	}
	C = 2805
	D = v
	E = 2806
	F = w
	al = B
	am = B
I:
	bm = m.G1
	if bm == 2 {
		goto J
	}
	an = B
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	H = al
	I = am
M:
	bv = m.G1
	ap = 0
	if base.B2i32(bv == ap)|base.B2i32(an == ap) != 0 {
		goto N
	}
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	bI = m.G1
	if bI == aq {
		P = v
		Q = w
		V = x
		R = aq
		goto a
	}
	goto p
H:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+20))
	C = bg
	D = bh
	E = bi
	F = bj
	al = bl
	am = bk
	goto I
Q:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	goto c
J:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto K
L:
	bu = m.G0
	G = bu - 16
	m.G0 = G
	m.StepsLeft = b - 1
	ao = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
	H = ao
	I = G
	goto M
N:
	m.StepsLeft = b - 1
	bw = Fn5258(m, H, C, D, E, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto Q
	}
	goto O
P:
	m.G0 = I + 16
	goto c
q:
	bK = 28472328
	b5 = *(*float64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = 0
	S = b5
	goto r
s:
	k = 1
	m.StepsLeft = b - 1
	Fn5758(m, d, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == k {
		P = v
		Q = w
		V = S
		R = 2
		goto a
	}
	goto t
u:
	J = d + 548
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	*(*float64)(unsafe.Add(a, _consts[43])) = S
	bO = *(*int32)(unsafe.Add(a, uint32(d+464)))
	*(*int32)(unsafe.Add(a, uint32(d+544))) = bO
	m.StepsLeft = b - 1
	Fn5733(m, d)
	a = m.M
	b = m.StepsLeft
	ax = *(*float64)(unsafe.Add(a, _consts[44]))
	T = *(*float64)(unsafe.Add(a, _consts[45]))
	ar = *(*int32)(unsafe.Add(a, _consts[46]))
	bP = *(*int32)(unsafe.Add(a, _consts[47]))
	if d == bP {
		goto R
	}
	as = 28472284
S:
	K = A
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = d + K
	N = int32(*(*int16)(unsafe.Add(a, uint32(L+24))))
	f = *(*int32)(unsafe.Add(a, uint32(L+108)))
	if base.F64_eq(ax, float64(0)) != 0 {
		p = base.I32_trunc_sat_f64_u(base.F64_mul(T, base.F64_convert_i32_u(f)))
		goto d
	}
	if f == 0 {
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L+56)))
	ay = base.F64_convert_i32_u(f)
	az = base.F64_div(base.F64_convert_i32_u(f-bS), base.F64_mul(base.F64_sub(float64(1), ax), ay))
	if base.F64_lt(T, az) != 0 {
		goto V
	}
	U = az
W:
	if base.F64_lt(U, float64(1)) != 0 {
		goto X
	}
	aA = U
Y:
	p = base.I32_trunc_sat_f64_u(base.F64_mul(aA, ay))
d:
	if ar != 0 {
		goto Z
	}
	O = p
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if f == O {
		goto ab
	}
	av = O - f
ac:
	*(*int32)(unsafe.Add(a, uint32(J))) = bU + N*av
	aw = K + 88
	if aw != 440 {
		K = aw
		goto T
	}
	m.G0 = c - -64
	goto v
R:
	as = 28472280
	goto S
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = base.I32_div_u_s(bQ, N)
	p = bR
	goto d
V:
	U = T
	goto W
X:
	aA = float64(1.1)
	goto Y
Z:
	bT = base.I32_div_u_s(ar, N)
	at = bT + f
	if uint32(p) < uint32(at) {
		goto ad
	}
	au = at
ae:
	O = au
	goto aa
ad:
	au = p
	goto ae
ab:
	av = 1
	goto ac
}
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) {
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
	aO = float64(0)
	af = K
	ag = K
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
	d = aO
	n = am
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
	aO = fw
	af = bW
	ag = bX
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
		J = aO
		E = af
		F = ag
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
	Fn12510(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ah
	}
	goto af
ag:
	m.StepsLeft = b - 1
	aV = Fn12673(m, j, 61)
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
	ai = *(*int32)(unsafe.Add(a, _consts[48]))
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
	cr = Fn12683(m, j, aj, ah)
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
	fx = Fn10542(m, e, c+124)
	a = m.M
	b = m.StepsLeft
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d = fx
	n = base.B2i32(cH == 0)
	goto z
A:
	if n == 0 {
		goto an
	}
ao:
	cL = m.G0
	a0 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a0 != 0 {
		an = a0
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	cO = *(*int32)(unsafe.Add(a, _consts[37]))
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
	aq = 25390795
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
		J = d
		E = e
		F = n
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
	c9 = Fn12402(m, ap, aq, t)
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
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	if be != 0 {
		au = be
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, _consts[31]))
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
	dt = *(*int32)(unsafe.Add(a, _consts[37]))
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
	ax = 25399460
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
		J = d
		E = e
		F = n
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
	dO = Fn12402(m, aw, ax, w)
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
	bs = *(*int32)(unsafe.Add(a, _consts[22]))
	if bs != 0 {
		aA = bs
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, _consts[31]))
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
	d7 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	aD = 25399388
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
		J = d
		E = e
		F = n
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
	es = Fn12402(m, aC, aD, z)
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
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	if bE != 0 {
		aG = bE
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, _consts[31]))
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
	eL = *(*int32)(unsafe.Add(a, _consts[37]))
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
	aL = 25401799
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
		J = d
		E = e
		F = n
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
	e6 = Fn12402(m, aK, aL, ab)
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
func Fn5851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bn, bo, bp, bq, br, p, bs, bt, bu, bv, bw, bx, d, y, as int32
	var T, at, U, by, bz, bA, bB, bC, bD, bE, l, bF, bG, au, bH, z int32
	var g, bI, av, bJ, aw, bK, bL, V, bM, W, bN, ax, X, Y, ay, bO int32
	var A, bP, bQ, B, bR, bS, az, bT, bU, bV, bW, aA, bX, aB, aC, bY int32
	var aD, Z, aE, bZ, b0, c, h, n, b1, e, aF, aG, b2, aH, aa, aI int32
	var b3, aJ, aK, ab, F, ac, b4, ad, b5, b6, b7, b8, b9, aL, ca, cb int32
	var q, aM, cc, cd, ce, cf, cg, ch, ci, ae, cj, aN, G, aO, ck, H int32
	var cl, aP, cm, cn, af, co, C, aQ, cp, cq, ag, cr, cs, aR, ct, aS int32
	var cu, aT, aU, aV, cv, cw, cx, cy, cz, cA, aW, cB, cC, cD, ah, aX int32
	var cE, I, cF, J, aY, aZ, a0, cG, a1, a2, a3, a4, a5, K, a6, cH int32
	var L, N, cI, a7, cJ, cK, a8, cL, a9, O, o, D, cM, P, cN, cO int32
	var cP, cQ, ba, Q, cR, bb, ai, cS, aj, bc, bd, be, bf, bg, cT, bh int32
	var ak, cU, cV, R, cW, cX, cY, f, i, j, k, cZ, al, c0, c1, c2 int32
	var c3, c4, am, c5, c6, c7, S, an, ao, c8, c9, da, db, dc, dd, de int32
	var ap, df, bi, dg, dh, aq, di, bj, dj, dk, bk, bl, dl, dm, dn, do int32
	var dp, dq, ar, dr, ds, dt, du, dv, r, s, t, u, v, w, dw, dx int32
	var dy, dz, dA, dB, x, dC, dD, dE int32
	var bm int64
	E = 0
	bn = m.G1
	if bn == 2 {
		goto h
	}
	d = l0
	y = l1
	as = l2
	T = E
	at = E
	U = E
i:
	by = m.G1
	if by == 2 {
		goto j
	}
	l = E
k:
	bF = m.G1
	if bF == 0 {
		goto l
	}
	z = as
	g = at
m:
	bI = m.G1
	if z != 0 {
		goto n
	}
	av = 1
o:
	if av != 0 {
		goto p
	}
	W = z
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	c = W
	h = T
	n = U
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	F = y
	ac = h
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	I = F
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	aZ = I
	a0 = ac
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	a3 = aZ
	a4 = a0
A:
	a5 = d
	K = a3
	a6 = a4
B:
	cH = m.G1
	if cH == 0 {
		goto C
	}
	L = a5
	N = a6
D:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	a8 = L
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	O = a8
	o = K
	D = N
H:
	cM = m.G1
	if cM == 0 {
		goto I
	}
	P = O
J:
	cN = m.G1
	if cN|P != 0 {
		goto K
	}
	Q = o >> 1
L:
	cR = m.G1
	bb = 0
	if base.B2i32(cR == bb)&base.B2i32(Q <= bb) != 0 {
		bh = Q
		ak = c
		goto M
	}
	ai = Q
N:
	cS = m.G1
	if cS == 0 {
		goto O
	}
	bd = ai
	be = c
P:
	bf = bd
	bg = be
Q:
	cT = m.G1
	if cT == 0 {
		goto R
	}
	bh = bf
	ak = bg
M:
	cU = m.G1
	if cU == 0 {
		goto S
	}
	R = bh
T:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
V:
	cY = m.G1
	if cY == 0 {
		goto W
	}
	f = R
	i = o
	j = ak
	k = D
a:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
Y:
	dv = m.G1
	if dv == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 24
	br = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = bs
	y = bx
	as = bt
	T = bu
	at = bv
	U = bw
	goto i
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = w
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 24
	m.StepsLeft = b
	return 0
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	l = bE
	goto k
l:
	bG = m.G0
	au = bG - 16
	m.G0 = au
	bH = *(*int32)(unsafe.Add(a, _consts[49]))
	z = bH
	g = au
	goto m
n:
	av = bI
	goto o
p:
	bJ = m.G1
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(l == aw) != 0 {
		goto aa
	}
	V = z
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
ad:
	W = V
	goto q
aa:
	m.StepsLeft = b - 1
	bK = Fn9951(m, 25199424, 11)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		r = d
		s = y
		t = z
		u = T
		v = U
		w = 0
		goto b
	}
	V = bK
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[49])) = V
	goto ad
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	ax = *(*int32)(unsafe.Add(a, _consts[22]))
	if ax == 0 {
		goto ae
	}
	A = ax
af:
	if A == 0 {
		B = A
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	if bP != 0 {
		B = A
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A+328)))
	aC = bQ
ag:
	bY = m.G0
	aD = 16
	Z = bY - aD
	m.G0 = Z
	m.StepsLeft = b - 1
	aE = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aE
	bZ = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	b0 = Fn10785(m, bZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aD
	c = aC
	h = b0
	n = base.B2i32(d <= 0)
	goto s
c:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bR == 1 {
		goto ah
	}
ai:
	if B == 0 {
		goto aj
	}
	aA = B + 328
ak:
	bX = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bX
al:
	aC = aB
	goto ag
ae:
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	Y = 0
	if X == Y {
		B = Y
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if ay == 0 {
		B = Y
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	A = bO
	goto af
ah:
	bS = *(*int32)(unsafe.Add(a, _consts[36]))
	az = bS + 616
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if bT != 0 {
		aA = az
		goto ak
	}
	goto ai
aj:
	bU = *(*int32)(unsafe.Add(a, _consts[36]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+32)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+328)))
	aB = bW
	goto al
t:
	if n != 0 {
		aZ = y
		a0 = h
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(d<<2+y-4)))
	switch h {
	case 0:
		goto am
	case 1:
		ab = h
	default:
		f = d
		i = e
		j = c
		k = h
		goto a
	case 3:
		goto an
	}
e:
	F = e
	ac = ab
	goto u
am:
	b2 = m.G0
	aH = 16
	aa = b2 - aH
	m.G0 = aa
	m.StepsLeft = b - 1
	aI = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aI
	b3 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	aJ = Fn10785(m, b3)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + aH
	aK = base.B2i32(aJ == 0)
	if aJ == 0 {
		f = d
		i = e
		j = c
		k = aK
		goto a
	}
	ab = aK
	goto e
an:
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
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(aF&31 == 8)
	if aF&31 == 8 {
		ab = aG
		goto e
	}
	f = d
	i = e
	j = c
	k = aG
	goto a
v:
	ad = 0
	b5 = m.G1
	if b5 == 2 {
		goto ao
	}
	q = F
	aM = ad
ap:
	cc = m.G1
	if cc == 2 {
		goto aq
	}
	ae = ad
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	G = aM
	aO = ad
at:
	ck = m.G1
	if ck == 0 {
		goto au
	}
	H = G
av:
	cl = m.G1
	aP = 0
	if base.B2i32(cl == aP)|base.B2i32(ae == aP) != 0 {
		goto aw
	}
	af = q
ax:
	co = m.G1
	if co == 0 {
		goto ay
	}
	C = af
	aQ = H
az:
	cp = m.G1
	if cp == 0 {
		goto aA
	}
	ag = aQ
aB:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(ae == 1) != 0 {
		goto aC
	}
	aS = C
aD:
	cu = m.G1
	if cu == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = 1
	cE = m.G1
	if cE == aX {
		r = d
		s = F
		t = c
		u = ac
		v = n
		w = aX
		goto b
	}
	I = ah
	goto w
ao:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	q = ca
	aM = cb
	goto ap
f:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aV
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	ah = 0
	goto d
aq:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ae = ci
	goto ar
as:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	G = aN
	aO = aN & 32768
	goto at
au:
	if aO != 0 {
		C = q
		aQ = G
		goto az
	}
	H = int32(uint32(G)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	cm = Fn5961(m, q, H)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aT = q
		aU = H
		aV = 0
		goto f
	}
	af = cm
	goto ax
ay:
	ah = af
	goto d
aA:
	cq = *(*int32)(unsafe.Add(a, uint32(C+28)))
	ag = cq
	goto aB
aC:
	m.StepsLeft = b - 1
	cs = Fn5961(m, C, ag)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ct = m.G1
	if ct == aR {
		aT = C
		aU = ag
		aV = aR
		goto f
	}
	aS = cs
	goto aD
aE:
	ah = aS
	goto d
x:
	J = d - 1
	aY = base.B2i32(J == 0)
	if J == 0 {
		a5 = J
		K = I
		a6 = aY
		goto B
	}
	f = J
	i = I
	j = c
	k = aY
	goto a
z:
	a1 = 2
	a2 = base.B2i32(d < 0)
	if d < 0 {
		f = d
		i = a1
		j = c
		k = a2
		goto a
	}
	a3 = a1
	a4 = a2
	goto A
C:
	L = g + 8
	N = g + 4
	goto D
E:
	a7 = 1
	m.StepsLeft = b - 1
	cJ = Fn4457(m, K, L, 0, a7, N)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == a7 {
		r = L
		s = K
		t = c
		u = N
		v = n
		w = 2
		goto b
	}
	a8 = cJ
	goto F
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = 0
	o = a9
	D = a9 - 2
	goto H
I:
	switch D {
	case 0:
		ai = O
		goto N
	default:
	case 8:
		bf = O
		bg = c
		goto Q
	}
	P = base.B2i32(o&1 == 0)
	goto J
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 3) != 0 {
		goto aF
	}
	ba = P
aG:
	Q = ba
	goto L
aF:
	m.StepsLeft = b - 1
	cP = Fn7412(m, o)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		r = P
		s = o
		t = c
		u = D
		v = n
		w = 3
		goto b
	}
	ba = cP
	goto aG
O:
	*(*int32)(unsafe.Add(a, uint32(c+588))) = ai
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c+576))) = bm
	*(*int32)(unsafe.Add(a, uint32(c+584))) = 0
	aj = c + 568
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = bm
	m.StepsLeft = b - 1
	Fn12698(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = aj
	be = bc
	goto P
R:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
S:
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	R = cV
	goto T
U:
	m.StepsLeft = b - 1
	Fn5041(m, R, 25239821, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		r = R
		s = o
		t = ak
		u = D
		v = n
		w = 4
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	al = 0
	c0 = m.G1
	if c0 == 2 {
		goto aH
	}
	S = f
	an = al
	ao = al
aI:
	c8 = m.G1
	if c8 == 2 {
		goto aJ
	}
	ap = al
aK:
	df = m.G1
	bi = 0
	if base.B2i32(df == bi)|base.B2i32(ap == bi) != 0 {
		goto aL
	}
	aq = S
aM:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(ap == 1) != 0 {
		goto aN
	}
aO:
	dk = m.G1
	if dk == 0 {
		goto aP
	}
aQ:
	du = m.G1
	if du == 1 {
		r = f
		s = i
		t = j
		u = k
		v = n
		w = 5
		goto b
	}
	goto Y
aH:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(am)))
	c6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	S = c5
	an = c6
	ao = c7
	goto aI
g:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bl
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	goto aQ
aJ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ap = de
	goto aK
aL:
	m.StepsLeft = b - 1
	dg = Fn10805(m, S, an, ao)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bk = S
		bl = 0
		goto g
	}
	aq = dg
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5215(m, aq)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dj = m.G1
	if dj == bj {
		bk = aq
		bl = bj
		goto g
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cJ, cK, cL, cM, cN, e, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, A, ai, B, n, bo, aB, bp, bq, aC, br int32
	var R, aD, bs, aE, aF, c3, c4, c5, c6, c7, c8, c9, aj, da, db, bt int32
	var bu, bv, aG, l, s, C, ak, dc, bw, bx, aH, dd, by, aI, de, df int32
	var dg, dh, di, al, dj, dk, dl, dm, c, g, bz, bA, dn, do, dp, dq int32
	var dr, ds, dt, aJ, du, aK, aL, dv, bB, bC, aM, am, dw, bD, dx, D int32
	var dy, dz, bE, bF, aN, dA, bG, dB, dC, aO, dD, i, t, dE, bH, bI int32
	var bJ, dF, X, dG, Y, aP, dH, dI, bK, dJ, bL, dK, bM, S, dL, bN int32
	var bO, bP, dM, dN, dO, dP, dQ, dR, an, dS, dT, dU, aQ, dV, aR, dW int32
	var dX, bQ, bR, E, p, dY, aS, T, dZ, bS, bT, bU, bV, U, aT, Z int32
	var d0, bW, bX, ao, d1, bY, bZ, b0, b1, b2, F, u, v, b3, q, aU int32
	var aV, aW, ap, d2, d3, aq, d4, b4, b5, w, x, r, d5, d6, aX, d7 int32
	var d8, d9, ea, eb, ar, ec, ed, ee, ef, d, h, b6, b7, eg, eh, ei int32
	var ej, ek, el, em, aY, en, aZ, a0, eo, b8, b9, a1, as, ep, ca, eq int32
	var G, er, es, cb, cc, a2, et, cd, eu, ev, a3, ew, j, y, ex, ce int32
	var cf, cg, ey, aa, ez, ab, a4, eA, eB, ch, eC, ci, eD, cj, V, eE int32
	var ck, cl, cm, eF, eG, eH, eI, eJ, eK, at, eL, eM, eN, a5, cn, eO int32
	var a6, eP, eQ, co, cp, o, z, eR, ac, eS, au, a7, W, av, aw, ax int32
	var eT, cq, ay, cr, cs, ct, cu, eU, H, I, J, K, L, N, O, P int32
	var Q, eV, ad, eW, eX, eY, eZ, e0, ae, e1, e2, e3, e4, e5, af, az int32
	var aA, cv, cw, e6, e7, e8, e9, fa, fb, fc, cx, fd, cy, fe, cz, cA int32
	var cB, ff, a8, cC, ag, cD, fg, fh, cE, a9, fi, cF, fj, fk, cG, cH int32
	var fl, fm, fn, fo, fp, fq, fr, ah, fs, ft, fu, ba, fv, cI, bb, fw int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, fx, fy, fz, fA int32
	var fB, fC, f, fD, fE, fF int32
	k = 0
	cJ = m.G1
	if cJ == 2 {
		goto r
	}
	A = l0
	ai = l1
	B = l2
	n = l3
	bo = k
	aB = k
	bp = k
	bq = k
	aC = k
	br = k
	R = k
	aD = k
	bs = k
	aE = k
	aF = k
s:
	c3 = m.G1
	if c3 == 2 {
		goto t
	}
	aj = k
u:
	da = m.G1
	if da == 0 {
		goto v
	}
	aG = bo
	l = bp
	s = bq
	C = br
	ak = bs
w:
	dc = m.G1
	if dc == 0 {
		goto x
	}
	aH = aG
y:
	dd = m.G1
	by = 0
	if base.B2i32(dd == by)|base.B2i32(aj == by) != 0 {
		goto z
	}
	aR = aH
A:
	dW = m.G1
	if dW != 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	bQ = base.B2i32(aR == 0)
	bR = dX
C:
	E = bQ
	p = bR
l:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	aS = aB
	T = aD
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	U = aS
	aT = aE
	Z = aF
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	b0 = n
	b1 = U
	b2 = l
	F = aT
I:
	u = b0
	v = p
	b3 = b1
	q = b2
	aU = s
	aV = E
	aW = C
	ap = R
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto K
	}
	aq = b3
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	w = aq
	x = aV
	r = aW
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
P:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aj == 1) != 0 {
		goto Q
	}
	a6 = v
R:
	eP = m.G1
	if eP == 0 {
		goto S
	}
	co = a6
	cp = ap
T:
	o = co
	z = cp
m:
	eR = m.G1
	if eR == 0 {
		goto U
	}
	au = o
	a7 = w
	W = aU
	av = x
	aw = r
	ax = z
n:
	eT = m.G1
	if eT == 0 {
		goto V
	}
	cs = u
	ct = a7
	cu = q
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	H = cs
	I = au
	J = ct
	K = cu
	L = W
	N = av
	O = aw
	P = ax
	Q = F
c:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aj == 2) != 0 {
		goto Y
	}
	cI = T
Z:
	bb = cI
o:
	fw = m.G1
	if fw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 60
	cN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = cO
	ai = c2
	B = cP
	n = cQ
	bo = cR
	aB = cS
	bp = cT
	bq = cU
	aC = cV
	br = cW
	R = cX
	aD = cZ
	bs = cY
	aE = c0
	aF = c1
	goto s
h:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bn
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bm
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 60
	m.StepsLeft = b
	return 0
t:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aj = c9
	goto u
v:
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	bt = A + 16
	bu = bt + n<<3 + 4
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aG = base.B2i32(bv != B)
	l = db
	s = bv
	C = bu
	ak = bt
	goto w
x:
	if aG == 0 {
		goto ab
	}
	bw = 0
	bx = base.B2i32(l&16777216 == bw)
	if bx == bw {
		goto ac
	}
	aH = bx
	goto y
ab:
	E = 1
	p = l
	goto l
ac:
	E = 0
	p = l
	goto l
z:
	aI = 0
	de = m.G1
	if de == 2 {
		goto ad
	}
	c = B
	g = s
	bz = aI
	bA = aI
ae:
	dn = m.G1
	if dn == 2 {
		goto af
	}
	aJ = aI
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aK = bz
	aL = bA
ai:
	dv = m.G1
	if dv == 0 {
		goto aj
	}
	aM = aK
	am = aL
ak:
	dw = m.G1
	if dw == 0 {
		goto al
	}
	aN = aM
am:
	dA = m.G1
	bG = 0
	if base.B2i32(dA == bG)|base.B2i32(aJ == bG) != 0 {
		goto an
	}
	aO = c
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
	i = aO
	t = aN
a:
	dE = m.G1
	if dE == 0 {
		goto aq
	}
	aP = t
ar:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aJ == 1) != 0 {
		goto as
	}
	bL = i
at:
	dK = m.G1
	if dK != 0 {
		goto au
	}
	bM = bL ^ 1
av:
	S = bM
d:
	dL = m.G1
	if dL == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dV = m.G1
	if dV == 1 {
		bc = n
		bd = aH
		be = aB
		bf = l
		bg = s
		bh = aC
		bi = C
		bj = R
		bk = aD
		bl = aE
		bm = aF
		bn = 0
		goto h
	}
	aR = aQ
	goto A
ad:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(al)))
	dk = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c = dj
	g = dm
	bz = dk
	bA = dl
	goto ae
p:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bP
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bN
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = am
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	aQ = 0
	goto i
af:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aJ = dt
	goto ag
ah:
	aK = 0
	aL = base.B2i32(c == g)
	goto ai
aj:
	if aL != 0 {
		S = aK
		goto d
	}
	bB = 0
	bC = base.B2i32(c == bB)
	aM = bC
	am = bC | base.B2i32(c&3 != bB)
	goto ak
al:
	if am != 0 {
		i = c
		t = aM
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = base.B2i32(bD&31 != 5)
	if bD&31 != 5 {
		i = c
		t = dx
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	if D != dy {
		i = c
		t = D
		goto a
	}
	if g == 0 {
		i = c
		t = D
		goto a
	}
	if g&3 != 0 {
		i = c
		t = D
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if dz&31 != 5 {
		i = c
		t = D
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bF = base.B2i32(bE != D)
	if bE != D {
		i = c
		t = bF
		goto a
	}
	aN = bF
	goto am
an:
	m.StepsLeft = b - 1
	dB = Fn9620(m, c, g)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bN = c
		bO = aN
		bP = 0
		goto p
	}
	aO = dB
	goto ao
ap:
	aQ = aO
	goto i
aq:
	bH = -1
	if i == 10 {
		S = bH
		goto d
	}
	if g == 10 {
		S = bH
		goto d
	}
	bI = base.B2i32(i&255 == 14)
	if bI == 0 {
		goto ax
	}
ay:
	X = 1
	if g&255 == 14 {
		S = X
		goto d
	}
	if g == 0 {
		Y = X
		goto f
	}
	if g&3 != 0 {
		Y = X
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if dG&31 == 20 {
		S = X
		goto d
	}
	Y = X
f:
	aP = Y
	goto ar
ax:
	if am != 0 {
		Y = bI
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	dF = base.B2i32(bJ&31 != 20)
	if bJ&31 != 20 {
		Y = dF
		goto f
	}
	goto ay
as:
	m.StepsLeft = b - 1
	dI = Fn5935(m, i, g)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dJ = m.G1
	if dJ == bK {
		bN = i
		bO = aP
		bP = bK
		goto p
	}
	bL = dI
	goto at
au:
	bM = aP
	goto av
aw:
	aQ = S
	goto i
B:
	bQ = aC
	bR = aR
	goto C
D:
	aS = p & 32768
	T = 5
	goto E
F:
	if aS != 0 {
		bb = T
		goto o
	}
	bS = 20
	bT = 15
	bU = int32(uint32(p)>>(uint(bS)%32)) & bT
	bV = int32(uint32(l)>>(uint(bS)%32)) & bT
	U = base.B2i32(bU != bV)
	aT = bU
	Z = bV
	goto G
H:
	if U != 0 {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = aT
		goto c
	}
	bW = 16
	bX = 15
	ao = int32(uint32(l)>>(uint(bW)%32)) & bX
	if ao != int32(uint32(p)>>(uint(bW)%32))&bX {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = ao
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if s != d1 {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = ao
		goto c
	}
	if E != 0 {
		goto az
	}
	bY = n + 1
	bZ = base.B2i32(uint32(bY) < uint32(Z))
	if bZ == 0 {
		goto aA
	}
	b0 = n<<3 + 12
	b1 = bZ
	b2 = bY
	F = ao
	goto I
az:
	m.StepsLeft = b
	return n
aA:
	m.StepsLeft = b
	return 4
K:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ak))))
	aq = base.B2i32(d3 == ai)
	goto L
M:
	if aq != 0 {
		b4 = u + ak
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
		w = base.B2i32(b5 != B)
		x = b4
		r = b5
		goto N
	}
	au = v
	a7 = aq
	W = int32(uint32(v)>>20) & 15
	av = aV
	aw = aW
	ax = ap
	goto n
O:
	if w == 0 {
		goto aB
	}
	if v&16777216 != 0 {
		goto aC
	}
	goto P
aB:
	o = v
	z = 1
	goto m
aC:
	o = v
	z = 0
	goto m
Q:
	aX = 0
	d7 = m.G1
	if d7 == 2 {
		goto aD
	}
	d = B
	h = r
	b6 = aX
	b7 = aX
aE:
	eg = m.G1
	if eg == 2 {
		goto aF
	}
	aY = aX
aG:
	en = m.G1
	if en == 0 {
		goto aH
	}
	aZ = b6
	a0 = b7
aI:
	eo = m.G1
	if eo == 0 {
		goto aJ
	}
	a1 = aZ
	as = a0
aK:
	ep = m.G1
	if ep == 0 {
		goto aL
	}
	a2 = a1
aM:
	et = m.G1
	cd = 0
	if base.B2i32(et == cd)|base.B2i32(aY == cd) != 0 {
		goto aN
	}
	a3 = d
aO:
	ew = m.G1
	if ew == 0 {
		goto aP
	}
	j = a3
	y = a2
b:
	ex = m.G1
	if ex == 0 {
		goto aQ
	}
	a4 = y
aR:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aY == 1) != 0 {
		goto aS
	}
	ci = j
aT:
	eD = m.G1
	if eD != 0 {
		goto aU
	}
	cj = ci ^ 1
aV:
	V = cj
e:
	eE = m.G1
	if eE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cn = 1
	eO = m.G1
	if eO == cn {
		bc = u
		bd = v
		be = w
		bf = q
		bg = aU
		bh = x
		bi = r
		bj = ap
		bk = T
		bl = F
		bm = Z
		bn = cn
		goto h
	}
	a6 = a5
	goto R
aD:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d = ec
	h = ef
	b6 = ed
	b7 = ee
	goto aE
q:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cm
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ck
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = as
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	a5 = 0
	goto j
aF:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aY = em
	goto aG
aH:
	aZ = 0
	a0 = base.B2i32(d == h)
	goto aI
aJ:
	if a0 != 0 {
		V = aZ
		goto e
	}
	b8 = 0
	b9 = base.B2i32(d == b8)
	a1 = b9
	as = b9 | base.B2i32(d&3 != b8)
	goto aK
aL:
	if as != 0 {
		j = d
		y = a1
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = base.B2i32(ca&31 != 5)
	if ca&31 != 5 {
		j = d
		y = eq
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	if G != er {
		j = d
		y = G
		goto b
	}
	if h == 0 {
		j = d
		y = G
		goto b
	}
	if h&3 != 0 {
		j = d
		y = G
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if es&31 != 5 {
		j = d
		y = G
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cc = base.B2i32(cb != G)
	if cb != G {
		j = d
		y = cc
		goto b
	}
	a2 = cc
	goto aM
aN:
	m.StepsLeft = b - 1
	eu = Fn9620(m, d, h)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ck = d
		cl = a2
		cm = 0
		goto q
	}
	a3 = eu
	goto aO
aP:
	a5 = a3
	goto j
aQ:
	ce = -1
	if j == 10 {
		V = ce
		goto e
	}
	if h == 10 {
		V = ce
		goto e
	}
	cf = base.B2i32(j&255 == 14)
	if cf == 0 {
		goto aX
	}
aY:
	aa = 1
	if h&255 == 14 {
		V = aa
		goto e
	}
	if h == 0 {
		ab = aa
		goto g
	}
	if h&3 != 0 {
		ab = aa
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if ez&31 == 20 {
		V = aa
		goto e
	}
	ab = aa
g:
	a4 = ab
	goto aR
aX:
	if as != 0 {
		ab = cf
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	ey = base.B2i32(cg&31 != 20)
	if cg&31 != 20 {
		ab = ey
		goto g
	}
	goto aY
aS:
	m.StepsLeft = b - 1
	eB = Fn5935(m, j, h)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eC = m.G1
	if eC == ch {
		ck = j
		cl = a4
		cm = ch
		goto q
	}
	ci = eB
	goto aT
aU:
	cj = a4
	goto aV
aW:
	a5 = V
	goto j
S:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)))
	co = eQ
	cp = base.B2i32(a6 == 0)
	goto T
U:
	if o&32768 != 0 {
		bb = T
		goto o
	}
	ac = int32(uint32(o)>>20) & 15
	if Z != ac {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	if F != int32(uint32(o)>>16)&15 {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	if r != eS {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	if z == 0 {
		au = o
		a7 = w
		W = ac
		av = x
		aw = r
		ax = z
		goto n
	}
	m.StepsLeft = b
	return q
V:
	cq = u + 8
	ay = q + 1
	cr = base.B2i32(uint32(ay) < uint32(W))
	if uint32(ay) < uint32(W) {
		u = cq
		v = au
		b3 = cr
		q = ay
		aU = W
		aV = av
		aW = aw
		ap = ax
		goto J
	}
	cs = cq
	ct = cr
	cu = ay
	goto W
X:
	m.StepsLeft = b
	return 4
Y:
	ad = 0
	eW = m.G1
	if eW == 2 {
		goto aZ
	}
	af = A
	az = ai
	aA = B
	cv = ad
	cw = ad
a0:
	e6 = m.G1
	if e6 == 2 {
		goto a1
	}
	cx = ad
a2:
	fd = m.G1
	if fd == 0 {
		goto a3
	}
	a8 = cv
	cC = ad
	ag = cw
	cD = ad
a4:
	fg = m.G1
	if fg == 0 {
		goto a5
	}
	a9 = a8
a6:
	fi = m.G1
	cF = 0
	if base.B2i32(fi == cF)|base.B2i32(cx == cF) != 0 {
		goto a7
	}
	cG = a9
a8:
	cH = cG
a9:
	fl = m.G1
	if fl == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fv = m.G1
	if fv == 1 {
		bc = H
		bd = I
		be = J
		bf = K
		bg = L
		bh = N
		bi = O
		bj = P
		bk = T
		bl = Q
		bm = Z
		bn = 2
		goto h
	}
	cI = ba
	goto Z
aZ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 20
	e0 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	af = e1
	az = e2
	aA = e3
	cv = e5
	cw = e4
	goto a0
bb:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = a9
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	ba = 0
	goto k
a1:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cx = fc
	goto a2
a3:
	cy = af + 16
	fe = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fe ^ az*16843009
	cA = 2139062143
	cB = int32(uint32(base.I32_ctz((cz&cA+cA|cz^-1)&-2139062144)) >> 3)
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	a8 = 4
	cC = base.B2i32(uint32(int32(uint32(ff)>>20)&15) <= uint32(cB))
	ag = cB
	cD = cy
	goto a4
a5:
	if cC != 0 {
		cH = a8
		goto a9
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cD+ag<<3+4)))
	cE = base.B2i32(fh != aA)
	if cE != 0 {
		a9 = cE
		goto a6
	}
	ba = ag
	goto k
a7:
	m.StepsLeft = b - 1
	fj = Fn5952(m, af, az, aA, ag)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bb
	}
	cG = fj
	goto a8
ba:
	ba = cH
	goto k
aa:
	m.StepsLeft = b
	return bb
}
func Fn6066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cu = *(*int32)(unsafe.Add(a, _consts[50]))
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
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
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
	m.StepsLeft = b - 1
	aY = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	cU = Fn5604(m, H, w, S, a1, T, as)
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
	Fn5605(m, g)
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
	df = Fn6014(m, z)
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
	dj = *(*int32)(unsafe.Add(a, _consts[50]))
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
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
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
	m.StepsLeft = b - 1
	bt = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	dL = Fn5604(m, J, B, aa, bw, ab, aA)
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
	Fn5605(m, h)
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
	bO = 27749792
a6:
	ag = d + 16
	ah = bO
	goto G
a5:
	bO = 27749680
	goto a6
H:
	m.StepsLeft = b - 1
	d8 = Fn9372(m, ag, ah, c)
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
	eg = Fn6014(m, d)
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
	el = Fn5978(m, r, i, ai)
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
	eq = Fn5995(m, d, i, ak)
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
	ev = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = ev
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5041(m, aL, 25356727, 0)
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
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int32)(unsafe.Add(a, _consts[52]))
	ad = bP
	goto d
I:
	bQ = *(*int32)(unsafe.Add(a, _consts[53]))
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
	cb = Fn9671(m, D, af, ag, aM)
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
	cM = Fn4566(m, f)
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
	cP = Fn4573(m, am)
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
	cU = Fn9497(m, H, ao, an)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	dp = Fn9557(m, e, T, U)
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
	ds = Fn8364(m, aE)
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
func Fn7109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aP, aQ, aR, aS, aT, c, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, d, R, S, T, U, x, V, W, k, am, an int32
	var X, Y, A, a8, a9, ba, bb, bc, bd, be, i, bf, ao, ap, Z, f int32
	var bg, aq, ar, bh, bi, bj, bk, bl, aa, bm, bn, bo, ab, ac, ad, bp int32
	var bq, br, bs, bt, bu, bv, as, bw, B, bx, at, by, bz, au, bA, bB int32
	var bC, bD, bE, bF, bG, ae, bH, bI, bJ, av, bK, g, bL, aw, ax, C int32
	var D, bM, af, bN, bO, h, bP, ag, bQ, ay, bR, az, bS, aA, bT, bU int32
	var aB, aC, bV, aD, bW, aE, bX, E, F, ah, aF, aG, y, bY, aH, G int32
	var ai, H, I, bZ, J, aj, aI, b0, K, b1, b2, z, b3, aJ, L, ak int32
	var N, O, b4, P, al, aK, b5, b6, b7, aL, b8, aM, l, n, o, p int32
	var b9, ca, cb, cc, cd, Q, ce, cf, cg, ch, ci, aN, cj, q, r, s int32
	var t, u, v, w, ck, cl, cm, cn, co, cp, e, cq, cr, cs int32
	var ct, aO, cu, cv int64
	_, _ = bZ, b4
	j = 0
	aP = m.G1
	if aP == 2 {
		goto c
	}
	d = l0
	R = l1
	S = l2
	T = l3
	U = l4
	x = l5
	V = l6
	W = l7
	k = l8
	am = j
	an = j
	X = j
	Y = j
	A = j
d:
	a8 = m.G1
	if a8 == 2 {
		goto e
	}
	i = j
f:
	bf = m.G1
	if bf == 0 {
		goto g
	}
	Z = am
	f = an
h:
	bg = m.G1
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(i == aq) != 0 {
		goto i
	}
	g = Y
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	C = Z
	D = X
l:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	h = C
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	l = k
	n = h
	o = D
	p = A
p:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	Q = d
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 4) != 0 {
		goto u
	}
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 5) != 0 {
		goto w
	}
	aN = Q
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 56
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aU
	R = a7
	S = aV
	T = aW
	U = aX
	x = aY
	V = aZ
	W = a0
	k = a1
	am = a2
	an = a3
	X = a4
	Y = a5
	A = a6
	goto d
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = w
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = v
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 56
	m.StepsLeft = b
	return 0
e:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto f
g:
	ao = m.G0
	ap = ao - 48
	m.G0 = ap
	Z = ao
	f = ap
	goto h
i:
	ar = 0
	bh = m.G1
	if bh == 2 {
		goto z
	}
	ab = 7
	ac = ar
	ad = 16
A:
	bp = m.G1
	if bp == 2 {
		goto B
	}
	as = ar
C:
	bw = m.G1
	if bw == 0 {
		goto D
	}
	B = ab
E:
	bx = m.G1
	at = 0
	if base.B2i32(bx == at)|base.B2i32(as == at) != 0 {
		goto F
	}
	au = B
G:
	bA = m.G1
	if bA == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G1
	if bK == 1 {
		q = d
		r = k
		s = Z
		t = X
		u = Y
		v = A
		w = 0
		goto a
	}
	g = av
	goto j
z:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = bm
	ac = bn
	ad = bo
	goto A
I:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	av = 0
	goto b
B:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	as = bv
	goto C
D:
	B = ab<<12 | 256 | 26
	goto E
F:
	m.StepsLeft = b - 1
	by = Fn5607(m, ac, B, ad)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto I
	}
	au = by
	goto G
H:
	av = au
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	aw = g + 4
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	if x != 0 {
		goto J
	}
	ax = 104
K:
	C = ax
	D = aw
	goto l
J:
	ax = 112
	goto K
m:
	af = 1
	m.StepsLeft = b - 1
	bN = Fn5619(m, af, C)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == af {
		q = d
		r = k
		s = C
		t = D
		u = g
		v = A
		w = af
		goto a
	}
	h = bN
	goto n
o:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(h+17))) = ag
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(h+16))) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ag
	ay = h + 86
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if x != 0 {
		goto L
	}
	az = ag
M:
	bS = bR&65503 | az
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	ct = *(*int64)(unsafe.Add(a, uint32(d+48)))
	*(*int64)(unsafe.Add(a, uint32(h+96))) = ct
	aA = h + 84
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bU = bT | 32
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bU)
	if k != 0 {
		goto N
	}
	aB = 28472400
O:
	aO = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aO
	aC = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if aC < bV {
		goto P
	}
	aD = aC
Q:
	bW = base.I32_wrap_i64(aO)&65023 | aD
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(bW)
	aE = d + 40
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	E = *(*int32)(unsafe.Add(a, uint32(bX+452)))
	F = f + 32
	ah = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = ah + 380
	aG = d + 8
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(ah+388)))
	G = 0
	ai = bY - 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(uint32(ai-G)>>1) + G
	I = *(*int32)(unsafe.Add(a, uint32(aH+H<<2)))
	if y == I {
		goto S
	}
	bZ = base.B2i32(uint32(I) < uint32(y))
	if uint32(I) < uint32(y) {
		goto T
	}
	J = G
U:
	if uint32(I) < uint32(y) {
		goto V
	}
	aj = H - 1
W:
	if uint32(J) <= uint32(aj) {
		G = J
		ai = aj
		goto R
	}
	aI = J - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + E
	b0 = *(*int32)(unsafe.Add(a, uint32(aH+aI<<2)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = y - b0
X:
	K = f + 24
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	z = b1 + b2
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah+388)))
	L = 0
	ak = b3 - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(uint32(ak-L)>>1) + L
	O = *(*int32)(unsafe.Add(a, uint32(aJ+N<<2)))
	if z == O {
		goto Z
	}
	b4 = base.B2i32(uint32(O) < uint32(z))
	if uint32(O) < uint32(z) {
		goto aa
	}
	P = L
ab:
	if uint32(O) < uint32(z) {
		goto ac
	}
	al = N - 1
ad:
	if uint32(P) <= uint32(al) {
		L = P
		ak = al
		goto Y
	}
	aK = P - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + E
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2)))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = z - b5
ae:
	cu = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cv
	b6 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if aL != 0 {
		goto af
	}
	aM = 2
ag:
	l = aM
	n = b7
	o = f + 8
	p = f + 40
	goto p
L:
	az = 32
	goto M
N:
	aB = k
	goto O
P:
	aD = 512
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = E + H
	goto X
T:
	J = H + 1
	goto U
V:
	aj = ai
	goto W
Z:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = E + N
	goto ae
aa:
	P = N + 1
	goto ab
ac:
	al = ak
	goto ad
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = b8
	goto ag
q:
	m.StepsLeft = b - 1
	Fn7095(m, g, R, S, T, U, o, n, x, V, W, l, p)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = d
		r = l
		s = n
		t = o
		u = g
		v = p
		w = 2
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	cc = Fn6785(m, g, d)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = d
		r = l
		s = n
		t = o
		u = g
		v = p
		w = 3
		goto a
	}
	Q = cc
	goto t
u:
	m.StepsLeft = b - 1
	Fn7096(m, g)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		q = Q
		r = l
		s = n
		t = o
		u = g
		v = p
		w = 4
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	ch = Fn7097(m, g)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = Q
		r = l
		s = n
		t = o
		u = g
		v = p
		w = 5
		goto a
	}
	aN = ch
	goto x
y:
	m.G0 = f + 48
	m.StepsLeft = b
	return aN
}
func Fn7121(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ai, aj, ak, al, am, P, an, ao, d, Q, ap, aq, ar, as, at int32
	var au, av, e, aw, ax, R, h, ay, s, t, az, S, aA, aB, i, aC int32
	var T, aD, u, v, aE, aF, U, aG, j, aH, V, aI, w, x, aJ, aK int32
	var aL, k, aM, W, aN, y, z, aO, aP, aQ, l, aR, X, aS, A, B int32
	var aT, aU, aV, n, aW, Y, aX, C, D, aY, aZ, a0, o, a1, Z, a2 int32
	var E, F, a3, a4, a5, p, a6, aa, a7, G, H, a8, a9, ba, q, bb int32
	var ab, bc, I, J, bd, be, bf, K, bg, c, bh, L, bi, bj, bk, bl int32
	var bm, bn, bo, ac, bp, bq, N, r, br, bs, bt, bu, bv, bw, bx, ad int32
	var by, bz, ae, bA, af, bB, bC, bD, bE, bF, bG, bH, bI, ag, bJ, bK int32
	var bL, bM, bN, f, g, bO, bP, bQ, bR, bS, bT, ah, bU, bV, bW int32
	O = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	d = l0
	Q = O
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	e = O
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	h = Q
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	t = d
j:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(e == S) != 0 {
		goto k
	}
	i = t
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	T = i
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	v = T
p:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	j = v
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	V = j
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	x = V
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	k = x
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	W = k
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	z = W
B:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	l = z
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	X = l
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	B = X
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	n = B
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	Y = n
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	D = Y
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	o = D
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	Z = o
R:
	a2 = m.G1
	if a2 == 0 {
		goto S
	}
	F = Z
T:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	p = F
V:
	a6 = m.G1
	if a6 == 0 {
		goto W
	}
	aa = p
X:
	a7 = m.G1
	if a7 == 0 {
		goto Y
	}
	H = aa
Z:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	q = H
ab:
	bb = m.G1
	if bb == 0 {
		goto ac
	}
	ab = q
ad:
	bc = m.G1
	if bc == 0 {
		goto ae
	}
	J = ab
af:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	K = J
ah:
	bg = m.G1
	if bg == 0 {
		goto ai
	}
aj:
	c = K
a:
	bh = m.G1
	if bh == 0 {
		goto ak
	}
	L = c
al:
	bi = m.G1
	if bi == 0 {
		goto am
	}
an:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = an
	Q = ao
	goto d
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = g
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = f
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = h
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	e = av
	goto f
g:
	ax = m.G0
	R = ax - 16
	m.G0 = R
	h = R
	goto h
i:
	switch d {
	case 0:
	case 1:
		T = d
		goto n
	case 2:
		V = d
		goto t
	case 3:
		W = d
		goto z
	case 4:
		X = d
		goto F
	case 5:
		Y = d
		goto L
	case 6:
		Z = d
		goto R
	case 7:
		aa = d
		goto X
	case 8:
		ab = d
		goto ad
	default:
		L = d
		goto al
	}
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	if s != 0 {
		c = s
		goto a
	}
	t = s
	goto j
k:
	m.StepsLeft = b - 1
	aA = Fn9951(m, 25221930, 3)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		f = t
		g = 0
		goto b
	}
	i = aA
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[54])) = i
	c = i
	goto a
o:
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	if u != 0 {
		c = u
		goto a
	}
	v = u
	goto p
q:
	m.StepsLeft = b - 1
	aF = Fn9951(m, 25282084, 6)
	a = m.M
	b = m.StepsLeft
	U = 1
	aG = m.G1
	if aG == U {
		f = v
		g = U
		goto b
	}
	j = aF
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[55])) = j
	c = j
	goto a
u:
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	if w != 0 {
		c = w
		goto a
	}
	x = w
	goto v
w:
	m.StepsLeft = b - 1
	aK = Fn9951(m, 25244507, 5)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		f = x
		g = 2
		goto b
	}
	k = aK
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[56])) = k
	c = k
	goto a
A:
	y = *(*int32)(unsafe.Add(a, _consts[57]))
	if y != 0 {
		c = y
		goto a
	}
	z = y
	goto B
C:
	m.StepsLeft = b - 1
	aP = Fn9951(m, 25192816, 5)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		f = z
		g = 3
		goto b
	}
	l = aP
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[57])) = l
	c = l
	goto a
G:
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	if A != 0 {
		c = A
		goto a
	}
	B = A
	goto H
I:
	m.StepsLeft = b - 1
	aU = Fn9951(m, 25257700, 6)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		f = B
		g = 4
		goto b
	}
	n = aU
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[58])) = n
	c = n
	goto a
M:
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	if C != 0 {
		c = C
		goto a
	}
	D = C
	goto N
O:
	m.StepsLeft = b - 1
	aZ = Fn9951(m, 25263994, 6)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		f = D
		g = 5
		goto b
	}
	o = aZ
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[59])) = o
	c = o
	goto a
S:
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	if E != 0 {
		c = E
		goto a
	}
	F = E
	goto T
U:
	m.StepsLeft = b - 1
	a4 = Fn9951(m, 25240576, 4)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		f = F
		g = 6
		goto b
	}
	p = a4
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[60])) = p
	c = p
	goto a
Y:
	G = *(*int32)(unsafe.Add(a, _consts[61]))
	if G != 0 {
		c = G
		goto a
	}
	H = G
	goto Z
aa:
	m.StepsLeft = b - 1
	a9 = Fn9951(m, 25234581, 4)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		f = H
		g = 7
		goto b
	}
	q = a9
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[61])) = q
	c = q
	goto a
ae:
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	if I != 0 {
		c = I
		goto a
	}
	J = I
	goto af
ag:
	m.StepsLeft = b - 1
	be = Fn9951(m, 25234596, 5)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		f = J
		g = 8
		goto b
	}
	K = be
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[62])) = K
	goto aj
ak:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
am:
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	goto an
ao:
	bk = m.G1
	if bk == 2 {
		goto ar
	}
	N = 25296717
	r = h
as:
	br = m.G1
	if br == 2 {
		goto at
	}
	ad = 0
au:
	by = m.G1
	if by == 0 {
		goto av
	}
aw:
	bA = m.G1
	af = 0
	if base.B2i32(bA == af)|base.B2i32(ad == af) != 0 {
		goto ax
	}
ay:
	bC = m.G1
	if bC == 0 {
		goto az
	}
aA:
	bM = m.G1
	if bM == 1 {
		f = L
		g = 9
		goto b
	}
	goto ap
ar:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	N = bp
	r = bq
	goto as
aB:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = r
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	goto aA
at:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ad = bx
	goto au
av:
	bz = m.G0
	ae = bz - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = r
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5069(m, N, r)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, g, L, N, O, j, ah, ai, aj, ak, al, bf, bg, bh, bi, bj int32
	var bk, bl, k, bm, P, am, an, bn, Q, ao, bo, R, ap, q, e, r int32
	var s, l, bp, bq, n, br, aq, ar, bs, bt, bu, bv, bw, S, bx, by int32
	var bz, T, t, as, bA, u, bB, bC, bD, bE, bF, bG, bH, bI, at, bJ int32
	var bK, v, bL, bM, au, bN, av, bO, bP, bQ, bR, bS, bT, U, bU, bV int32
	var bW, aw, bX, i, bY, ax, ay, bZ, b0, b1, az, V, b2, b3, w, W int32
	var aA, aB, aC, b4, X, aD, b5, aE, Y, aF, o, b6, b7, x, y, b8 int32
	var Z, b9, ca, cb, cc, cd, z, ce, cf, cg, ch, A, B, aG, aH, ci int32
	var cj, ck, cl, cm, cn, co, aI, cp, cq, aJ, cr, aa, C, cs, aK, ct int32
	var cu, ab, cv, aL, cw, cx, cy, cz, cA, cB, cC, D, cD, cE, cF, aM int32
	var aN, cG, aO, ac, E, p, cH, cI, F, cJ, cK, cL, c, cM, aP, aQ int32
	var cN, cO, aR, ad, aS, cP, aT, cQ, cR, cS, cT, cU, aU, cV, cW, ae int32
	var aV, cX, cY, cZ, c0, c1, c2, c3, aW, c4, c5, G, c6, af, ag, c7 int32
	var aX, c8, c9, da, db, dc, dd, de, df, aY, dg, dh, di, dj, dk, H int32
	var I, J, K, dl, dm, dn, do, dp, dq, f, dr, ds, dt int32
	var aZ, du, dv int64
	h = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	g = l0
	L = l1
	N = l2
	O = l3
	j = l4
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	k = h
j:
	bm = m.G1
	if bm == 0 {
		goto k
	}
	q = ah
	e = ai
	r = aj
	s = ak
	l = al
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	n = q
n:
	br = m.G1
	aq = 0
	if base.B2i32(br == aq)|base.B2i32(k == aq) != 0 {
		goto o
	}
	i = r
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	x = n
	y = e
r:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aO = i
t:
	ac = x
	E = y
	p = aO
b:
	cH = m.G1
	if cH == 0 {
		goto u
	}
	F = ac
v:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	c = F
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	aR = c
	ad = E
	aS = p
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 40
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
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a5
	L = be
	N = a6
	O = a7
	j = a8
	ah = a9
	ai = ba
	aj = bc
	ak = bb
	al = bd
	goto h
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = K
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 40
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
	k = bl
	goto j
k:
	P = 0
	am = *(*int32)(unsafe.Add(a, uint32(g+128)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 2 <= uint32(an) {
		goto D
	}
	Q = P
E:
	ao = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if 2 <= uint32(ao) {
		goto F
	}
	R = P
G:
	ap = Q + R
	q = base.B2i32(ap <= 0)
	e = Q
	r = P
	s = R
	l = ap
	goto l
D:
	bn = *(*int32)(unsafe.Add(a, uint32(an+4)))
	Q = bn
	goto E
F:
	bo = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	R = bo
	goto G
m:
	if q != 0 {
		ac = q
		E = e
		p = r
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+204)))
	n = bq
	goto n
o:
	ar = 0
	bs = m.G1
	if bs == 2 {
		goto H
	}
	T = n
	t = l
	as = ar
I:
	bA = m.G1
	if bA != 0 {
		goto J
	}
	u = t<<2 + 8
K:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto L
	}
	at = ar
M:
	if base.B2i32(bB == 0)|base.B2i32(at == 0) != 0 {
		goto N
	}
	v = u
O:
	bL = m.G1
	if bL == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		H = n
		I = e
		J = r
		K = 0
		goto a
	}
	i = aw
	goto p
Q:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = u
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	aw = 0
	goto c
H:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	by = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = bx
	t = by
	as = bz
	goto I
J:
	u = as
	goto K
L:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	at = bI
	goto M
N:
	m.StepsLeft = b - 1
	bJ = Fn5780(m, u)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto Q
	}
	v = bJ
	goto O
P:
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	au = bM + 8
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	av = v + 4
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	*(*int32)(unsafe.Add(a, uint32(au))) = v
	aw = av
	goto c
q:
	if 1073741824 <= uint32(e) {
		aR = n
		ad = e
		aS = i
		goto z
	}
	ax = i + 4
	if e == 0 {
		goto d
	}
	ay = e << 2
	if ay == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g+128)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	base.MemoryCopy(m, ax, b1, ay)
d:
	if 0 < s {
		goto R
	}
	o = e
S:
	b6 = base.B2i32(l <= o)
	if l <= o {
		ac = b6
		E = o
		p = i
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g+204)))
	x = b7
	y = o
	goto r
R:
	az = *(*int32)(unsafe.Add(a, uint32(g+128)))
	V = *(*int32)(unsafe.Add(a, uint32(az)))
	b2 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	w = e
	W = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 2
	aB = *(*int32)(unsafe.Add(a, uint32(b3+W<<(uint(aA)%32))))
	if uint32(V) < uint32(aA) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aC <= 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b4
	aD = aC
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b5 == aB {
		Y = w
		goto V
	}
	aE = aD - 1
	if aE != 0 {
		X = X + 4
		aD = aE
		goto U
	}
e:
	*(*int32)(unsafe.Add(a, uint32(ax+w<<2))) = aB
	Y = w + 1
V:
	aF = W + 1
	if aF != s {
		w = Y
		W = aF
		goto T
	}
	o = Y
	goto S
s:
	Z = 0
	b9 = m.G1
	if b9 == 2 {
		goto W
	}
	A = x
	B = y
	aG = Z
	aH = Z
X:
	ci = m.G1
	if ci == 2 {
		goto Y
	}
	aI = Z
Z:
	cp = m.G1
	if cp == 0 {
		goto aa
	}
	aa = aG
	C = aH
ab:
	cs = m.G1
	aK = 0
	if base.B2i32(cs == aK)|base.B2i32(aI == aK) != 0 {
		goto ac
	}
	ab = C
ad:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cG = m.G1
	if cG == aN {
		H = x
		I = y
		J = i
		K = aN
		goto a
	}
	aO = aM
	goto t
W:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = ce
	B = cf
	aG = ch
	aH = cg
	goto X
af:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aM = 0
	goto f
Y:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aI = co
	goto Z
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = 8
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aJ)))
	aa = B<<2 + aJ
	C = cr
	goto ab
ac:
	m.StepsLeft = b - 1
	ct = Fn5802(m, C, aa)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto af
	}
	ab = ct
	goto ad
ae:
	aL = ab + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = B
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(cw+8))) = ab
	aM = aL
	goto f
u:
	cI = *(*int32)(unsafe.Add(a, uint32(g+204)))
	F = cI
	goto v
w:
	m.StepsLeft = b - 1
	cK = Fn7371(m, F, 0, 40, 4)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		H = F
		I = E
		J = p
		K = 2
		goto a
	}
	c = cK
	goto x
y:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	du = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = dv
	*(*int32)(unsafe.Add(a, uint32(c+36))) = L
	*(*int32)(unsafe.Add(a, uint32(c+32))) = O
	*(*int32)(unsafe.Add(a, uint32(c+28))) = N
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	aP = g + 208
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cN&32767 | cO<<15
	m.StepsLeft = b
	return c
A:
	aT = 0
	cQ = m.G1
	if cQ == 2 {
		goto ag
	}
	ae = 4
	aV = aT
ah:
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	aW = aT
aj:
	c4 = m.G1
	if c4 == 0 {
		goto ak
	}
	af = ae
	ag = aV
al:
	c7 = m.G1
	aX = 0
	if base.B2i32(c7 == aX)|base.B2i32(aW == aX) != 0 {
		goto am
	}
an:
	c9 = m.G1
	if c9 == 0 {
		goto ao
	}
ap:
	dj = m.G1
	if dj == 1 {
		H = aR
		I = ad
		J = aS
		K = 3
		goto a
	}
	goto B
ag:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aU)))
	cW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ae = cV
	aV = cW
	goto ah
aq:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = af
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ag
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto ap
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = c3
	goto aj
ak:
	c5 = m.G0
	G = c5 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	c6 = *(*int32)(unsafe.Add(a, _consts[8]))
	af = c6
	ag = G
	goto al
am:
	m.StepsLeft = b - 1
	Fn5041(m, af, 25349861, ag)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7888(m *base.Module, l0 int32) int32 {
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
	aB = Fn5780(m, 16)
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
	aF = Fn5704(m, 8, 4)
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
	Fn7760(m, d, 25391808, A)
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
	aP = Fn5780(m, 16)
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
	aT = Fn5704(m, 8, Y)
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
	Fn7760(m, d, 25391808, D)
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
	a3 = Fn5780(m, 16)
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
	a7 = Fn5704(m, 8, 4)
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
	Fn7760(m, d, 25391808, c)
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
func Fn8130(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cA, cB, cC, cD, cE, k, cF, cG, cH, cI, cJ, cK, cL, cM, c int32
	var af, bD, bE, bF, f, g, h, cN, cO, cP, cQ, cR, cS, cT, i, cU int32
	var cV, bG, bH, bI, cW, cX, bJ, K, L, N, cY, aN, aO, aP, ag, cZ int32
	var bK, aQ, c0, bL, c1, c2, bM, O, l, c3, bN, c4, P, c5, c6, c7 int32
	var c8, c9, Q, da, db, dc, dd, de, R, y, bO, bP, aR, df, dg, dh int32
	var di, dj, dk, dl, ah, dm, dn, bQ, do, dp, aS, n, dq, ai, dr, bR int32
	var ds, dt, aj, du, dv, ak, dw, dx, bS, dy, aT, dz, dA, dB, aU, aV int32
	var aW, dC, bT, dD, dE, dF, aX, aY, aZ, a0, a1, dG, dH, dI, dJ, dK int32
	var dL, S, dM, dN, dO, bU, dP, dQ, dR, al, dS, bV, bW, a2, bX, T int32
	var z, U, d, dT, V, dU, bY, dV, dW, dX, e, dY, bZ, dZ, a3, d0 int32
	var b0, d1, am, A, B, d2, an, d3, W, d4, d5, d6, d7, d8, ao, d9 int32
	var ea, eb, ec, ap, b1, b2, b3, ed, ee, ef, eg, eh, ei, ej, b4, ek int32
	var el, a4, b5, b6, b7, b8, b9, em, aq, en, ca, ar, cb, as, eo, cc int32
	var ep, cd, ce, cf, cg, ch, eq, a5, a6, er, ci, a7, es, et, eu, ev int32
	var ew, ex, ey, ez, at, eA, eB, eC, eD, cj, eE, C, eF, ck, eG, eH int32
	var eI, eJ, o, eK, cl, eL, eM, a8, eN, cm, eO, au, a9, ba, av, eP int32
	var eQ, aw, ax, ay, az, eR, X, eS, eT, eU, eV, eW, Y, eX, eY, eZ int32
	var e0, e1, Z, D, cn, co, bb, e2, e3, e4, e5, e6, e7, e8, aA, e9 int32
	var fa, cp, fb, fc, bc, p, fd, aB, fe, cq, ff, fg, aC, fh, fi, aD int32
	var fj, fk, cr, fl, bd, fm, fn, fo, be, bf, bg, fp, cs, fq, fr, fs int32
	var bh, bi, bj, bk, bl, ft, fu, fv, fw, fx, fy, aa, fz, fA, fB, fC int32
	var fD, bm, bn, bo, bp, bq, fE, ab, fF, fG, fH, fI, fJ, ac, fK, fL int32
	var fM, fN, fO, ad, E, ct, cu, br, fP, fQ, fR, fS, fT, fU, fV, aE int32
	var fW, fX, cv, fY, fZ, bs, q, f0, aF, f1, cw, f2, f3, aG, f4, f5 int32
	var aH, f6, f7, cx, f8, bt, f9, ga, gb, bu, bv, bw, gc, cy, gd, ge int32
	var gf, bx, by, bz, bA, bB, gg, gh, gi, gj, gk, gl, ae, gm, gn, gp int32
	var gq, F, G, H, I, J, gr, aI, aJ, aK, aL, aM, gs, gt, gu, r int32
	var s, t, u, v, w, gv, gw, gx, gy, gz, gA, x, gB, gC, gD int32
	var cz, bC int64
	_, _, _ = dD, fq, gd
	j = 0
	cA = m.G1
	if cA == 2 {
		goto r
	}
	c = l0
	af = j
	bD = j
	bE = j
	bF = j
	f = j
	g = j
	h = j
s:
	cN = m.G1
	if cN == 2 {
		goto t
	}
	i = j
u:
	cU = m.G1
	if cU == 0 {
		goto v
	}
	K = bD
	L = bE
	N = bF
w:
	cY = m.G1
	if cY == 0 {
		goto x
	}
	aP = af
	ag = K
y:
	cZ = m.G1
	if ag != 0 {
		goto z
	}
	bK = 1
A:
	aQ = 0
	c0 = m.G1
	if base.B2i32(c0 == aQ)|base.B2i32(i == aQ) != 0 {
		goto B
	}
	bL = aQ
C:
	if bL != 0 {
		goto D
	}
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	O = aP
	l = ag
G:
	c3 = m.G1
	if O != 0 {
		goto H
	}
	bN = 1
I:
	if bN != 0 {
		goto J
	}
K:
	dR = m.G1
	if dR != 0 {
		goto L
	}
	al = l & 255
M:
	dS = m.G1
	if dS == 0 {
		goto N
	}
	T = al
	z = f
	U = g
	d = h
O:
	dT = m.G1
	if dT == 0 {
		goto P
	}
	V = l
Q:
	dU = m.G1
	if V != 0 {
		goto R
	}
	bY = 1
S:
	if bY != 0 {
		goto T
	}
	au = T
	a9 = V
	ba = z
	av = U
U:
	eP = m.G1
	if eP == 0 {
		goto V
	}
	aw = au
	ax = a9
	ay = ba
	az = av
W:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
Y:
	fD = m.G1
	if fD == 0 {
		F = aw
		G = ax
		H = ay
		I = az
		J = d
		goto b
	}
	bm = aw
	bn = ax
	bo = ay
	bp = az
	bq = d
Z:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	F = bm
	G = bn
	H = bo
	I = bp
	J = bq
b:
	gr = m.G1
	if gr == 0 {
		goto ac
	}
	aI = F
	aJ = G
	aK = H
	aL = I
	aM = J
c:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(i == 7) != 0 {
		goto ad
	}
ae:
	gu = m.G1
	if gu == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 32
	cE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = cF
	af = cM
	bD = cL
	bE = cG
	bF = cH
	f = cI
	g = cJ
	h = cK
	goto s
a:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = w
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = v
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 32
	m.StepsLeft = b
	return 0
t:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	i = cT
	goto u
v:
	cV = m.G0
	bG = 16
	bH = cV - bG
	m.G0 = bH
	bI = c + 20
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c+bG))))
	if cW&1 == 0 {
		goto ag
	}
	bJ = bI
ah:
	K = base.B2i32(c == 0)
	L = bJ
	N = bH
	goto w
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = cX
	goto ah
x:
	if K != 0 {
		aI = af
		aJ = K
		aK = f
		aL = g
		aM = h
		goto c
	}
	if c&3 != 0 {
		aI = af
		aJ = K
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
	ag = base.B2i32(aN&16415 != 16389)
	goto y
z:
	bK = cZ
	goto A
B:
	bL = bK
	goto C
D:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		r = aP
		s = ag
		t = f
		u = g
		v = h
		w = 0
		goto a
	}
	goto E
F:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	O = base.B2i32(bM&256 == 0)
	l = bM
	goto G
H:
	bN = c3
	goto I
J:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 1) != 0 {
		goto ai
	}
aj:
	dQ = m.G1
	if dQ == 0 {
		F = O
		G = l
		H = f
		I = g
		J = h
		goto b
	}
	goto K
ai:
	P = 0
	c5 = m.G1
	if c5 == 2 {
		goto ak
	}
	R = 25358323
	y = P
	bO = P
	bP = P
	aR = P
al:
	df = m.G1
	if df == 2 {
		goto am
	}
	ah = P
an:
	dm = m.G1
	if dm == 0 {
		goto ao
	}
	aS = bO
	n = bP
ap:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	ai = aS
ar:
	dr = m.G1
	bR = 0
	if base.B2i32(dr == bR)|base.B2i32(ah == bR) != 0 {
		goto as
	}
	aj = ai
at:
	du = m.G1
	if du == 0 {
		goto au
	}
	ak = aR
av:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(ah == 1) != 0 {
		goto aw
	}
	aT = y
ax:
	dz = m.G1
	if dz == 0 {
		goto ay
	}
	aU = R
	aV = aT
	aW = aj
az:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(ah == 2) != 0 {
		goto aA
	}
g:
	dF = m.G1
	if dF == 0 {
		goto aB
	}
h:
	bU = 1
	dP = m.G1
	if dP == bU {
		r = O
		s = l
		t = f
		u = g
		v = h
		w = bU
		goto a
	}
	goto aj
ak:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	db = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	de = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = da
	y = de
	bO = db
	bP = dc
	aR = dd
	goto al
d:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a1
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aX
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = a0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	goto h
am:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ah = dl
	goto an
ao:
	dn = m.G0
	bQ = dn - 16
	m.G0 = bQ
	m.StepsLeft = b - 1
	do = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aS = base.B2i32(dp == 2)
	n = bQ
	goto ap
aq:
	if aS != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	ai = n + 8
	goto ar
as:
	m.StepsLeft = b - 1
	ds = Fn11103(m, ai)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aX = R
		aY = y
		aZ = ai
		a0 = aR
		a1 = 0
		goto d
	}
	aj = ds
	goto at
au:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = dv
	goto av
aw:
	m.StepsLeft = b - 1
	dx = Fn5049(m, 0, aj, ak, R, y)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dy = m.G1
	if dy == bS {
		aX = R
		aY = y
		aZ = aj
		a0 = ak
		a1 = bS
		goto d
	}
	aT = dx
	goto ax
ay:
	dA = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aT
	dB = *(*int32)(unsafe.Add(a, _consts[33]))
	aU = dA
	aV = dB
	aW = n + 12
	goto az
aA:
	bT = 1
	m.StepsLeft = b - 1
	dD = Fn10958(m, aU, aV, bT, aW)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bT {
		aX = aU
		aY = aV
		aZ = aW
		a0 = ak
		a1 = 2
		goto d
	}
	goto g
aB:
	m.G0 = n + 16
	goto h
L:
	al = O
	goto M
N:
	if al != 0 {
		bm = al
		bn = l
		bo = f
		bp = g
		bq = h
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	cz = *(*int64)(unsafe.Add(a, uint32(bW+16)))
	if cz&1 == 0 {
		goto aC
	}
	a2 = bW + 17
aD:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	T = a2
	z = bV
	U = bX
	d = base.B2i32(bX&60 != 4)
	goto O
aC:
	a2 = base.I32_wrap_i64(cz)
	goto aD
P:
	if d != 0 {
		aw = T
		ax = l
		ay = z
		az = U
		goto W
	}
	V = base.B2i32(l&2048 == 0)
	goto Q
R:
	bY = dU
	goto S
T:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(i == 2) != 0 {
		goto aE
	}
	e = V
aF:
	dY = m.G1
	if dY == 0 {
		goto aG
	}
	am = T
	A = z
	B = U
aH:
	d2 = m.G1
	if d2 == 0 {
		goto aI
	}
	an = am
aJ:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 3) != 0 {
		goto aK
	}
aL:
	cj = an
aM:
	eE = m.G1
	if eE == 0 {
		goto aN
	}
	C = cj
aO:
	eF = m.G1
	if C != 0 {
		goto aP
	}
	ck = 1
aQ:
	if ck != 0 {
		goto aR
	}
aS:
	eI = m.G1
	if eI == 0 {
		goto aT
	}
	au = C
	a9 = e
	ba = A
	av = B
	goto U
aE:
	m.StepsLeft = b - 1
	dW = Fn6777(m, z)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		r = T
		s = V
		t = z
		u = U
		v = d
		w = 2
		goto a
	}
	e = dW
	goto aF
aG:
	bZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bC = *(*int64)(unsafe.Add(a, uint32(bZ+16)))
	dZ = base.B2i32(bC&1 == 0)
	if bC&1 == 0 {
		goto aU
	}
	a3 = bZ + 17
aV:
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	b0 = d0 | 512
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(b0)
	d1 = *(*int32)(unsafe.Add(a, _consts[22]))
	am = d1
	A = b0
	B = dZ
	goto aH
aU:
	a3 = base.I32_wrap_i64(bC)
	goto aV
aI:
	if am != 0 {
		cj = am
		goto aM
	}
	an = N + 12
	goto aJ
aK:
	W = 0
	d4 = m.G1
	if d4 == 2 {
		goto aW
	}
	ap = an
	b1 = W
	b2 = W
	b3 = W
aX:
	ed = m.G1
	if ed == 2 {
		goto aY
	}
	b4 = W
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	ca = W
	ar = b1
	cb = b2
	as = b3
a1:
	eo = m.G1
	if eo == 0 {
		goto a2
	}
	a6 = cb
a3:
	er = m.G1
	ci = 0
	if base.B2i32(er == ci)|base.B2i32(b4 == ci) != 0 {
		goto a4
	}
i:
	et = m.G1
	if et == 0 {
		goto a5
	}
j:
	eD = m.G1
	if eD == 1 {
		r = an
		s = e
		t = A
		u = B
		v = d
		w = 3
		goto a
	}
	goto aL
aW:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ea = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = d9
	b1 = ec
	b2 = ea
	b3 = eb
	goto aX
a6:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = a7
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	goto j
aY:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	b4 = ej
	goto aZ
a0:
	el = m.G0
	a4 = el - 16
	m.G0 = a4
	b5 = *(*int32)(unsafe.Add(a, _consts[36]))
	b6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if b6 != 0 {
		aq = b6
		goto k
	}
	m.StepsLeft = b - 1
	b7 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b7
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	if b9 == b8 {
		aq = b8
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	aq = em
k:
	en = *(*int32)(unsafe.Add(a, uint32(b5+44)))
	ca = base.B2i32(aq != en)
	ar = a4
	cb = aq
	as = b5
	goto a1
a2:
	if ca == 0 {
		goto a7
	}
	ce = *(*int32)(unsafe.Add(a, _consts[22]))
	if ce != 0 {
		a5 = ce
		goto l
	}
	m.StepsLeft = b - 1
	cf = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cf
	cg = 0
	ch = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	if ch == cg {
		a5 = cg
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	a5 = eq
l:
	a6 = a5
	goto a3
a7:
	cc = as + 48
	ep = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = ep + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	*(*int32)(unsafe.Add(a, uint32(ap))) = cd
	goto i
a4:
	a7 = 0
	m.StepsLeft = b - 1
	Fn11442(m, a6, as, a7, a7, ap)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto a6
	}
	goto i
a5:
	m.G0 = ar + 16
	goto j
aN:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = e
	C = e & 3
	goto aO
aP:
	ck = eF
	goto aQ
aR:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 4) != 0 {
		goto a8
	}
a9:
	goto aS
a8:
	m.StepsLeft = b - 1
	Fn5611(m, c, e)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		r = C
		s = e
		t = A
		u = B
		v = d
		w = 4
		goto a
	}
	goto a9
aT:
	eJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if eJ != 0 {
		F = C
		G = e
		H = A
		I = B
		J = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	eK = *(*int32)(unsafe.Add(a, uint32(o+184)))
	cl = *(*int32)(unsafe.Add(a, uint32(o+44)))
	if eK != cl {
		goto m
	}
	eL = *(*int32)(unsafe.Add(a, uint32(o+188)))
	eM = *(*int32)(unsafe.Add(a, uint32(o+48)))
	if eL != eM {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10057(m, o, cl)
	a = m.M
	b = m.StepsLeft
m:
	a8 = o + 48
	eN = *(*int32)(unsafe.Add(a, uint32(a8)))
	cm = eN - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cm
	*(*int32)(unsafe.Add(a, uint32(N+12))) = cm
	eO = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eO == 0 {
		goto ba
	}
bb:
	F = C
	G = e
	H = A
	I = B
	J = d
	goto b
ba:
	*(*int32)(unsafe.Add(a, uint32(o+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, o+40)
	a = m.M
	b = m.StepsLeft
	goto bb
V:
	eQ = av | 512
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(eQ)
	F = au
	G = a9
	H = ba
	I = av
	J = d
	goto b
X:
	X = 0
	eS = m.G1
	if eS == 2 {
		goto bc
	}
	Z = 25351231
	D = X
	cn = X
	co = X
	bb = X
bd:
	e2 = m.G1
	if e2 == 2 {
		goto be
	}
	aA = X
bf:
	e9 = m.G1
	if e9 == 0 {
		goto bg
	}
	bc = cn
	p = co
bh:
	fd = m.G1
	if fd == 0 {
		goto bi
	}
	aB = bc
bj:
	fe = m.G1
	cq = 0
	if base.B2i32(fe == cq)|base.B2i32(aA == cq) != 0 {
		goto bk
	}
	aC = aB
bl:
	fh = m.G1
	if fh == 0 {
		goto bm
	}
	aD = bb
bn:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aA == 1) != 0 {
		goto bo
	}
	bd = D
bp:
	fm = m.G1
	if fm == 0 {
		goto bq
	}
	be = Z
	bf = bd
	bg = aC
br:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aA == 2) != 0 {
		goto bs
	}
n:
	fs = m.G1
	if fs == 0 {
		goto bt
	}
o:
	fC = m.G1
	if fC == 1 {
		r = aw
		s = ax
		t = ay
		u = az
		v = d
		w = 5
		goto a
	}
	goto Y
bc:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 20
	eW = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(Y)))
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = eX
	D = e1
	cn = eY
	co = eZ
	bb = e0
	goto bd
e:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = bl
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bk
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 20
	goto o
be:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	aA = e8
	goto bf
bg:
	fa = m.G0
	cp = fa - 16
	m.G0 = cp
	m.StepsLeft = b - 1
	fb = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bc = base.B2i32(fc == 2)
	p = cp
	goto bh
bi:
	if bc != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	aB = p + 8
	goto bj
bk:
	m.StepsLeft = b - 1
	ff = Fn11103(m, aB)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		bh = Z
		bi = D
		bj = aB
		bk = bb
		bl = 0
		goto e
	}
	aC = ff
	goto bl
bm:
	fi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = fi
	goto bn
bo:
	m.StepsLeft = b - 1
	fk = Fn5049(m, 0, aC, aD, Z, D)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fl = m.G1
	if fl == cr {
		bh = Z
		bi = D
		bj = aC
		bk = aD
		bl = cr
		goto e
	}
	bd = fk
	goto bp
bq:
	fn = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bd
	fo = *(*int32)(unsafe.Add(a, _consts[33]))
	be = fn
	bf = fo
	bg = p + 12
	goto br
bs:
	cs = 1
	m.StepsLeft = b - 1
	fq = Fn10958(m, be, bf, cs, bg)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == cs {
		bh = be
		bi = bf
		bj = bg
		bk = aD
		bl = 2
		goto e
	}
	goto n
bt:
	m.G0 = p + 16
	goto o
aa:
	ab = 0
	fF = m.G1
	if fF == 2 {
		goto bu
	}
	ad = 25349172
	E = ab
	ct = ab
	cu = ab
	br = ab
bv:
	fP = m.G1
	if fP == 2 {
		goto bw
	}
	aE = ab
bx:
	fW = m.G1
	if fW == 0 {
		goto by
	}
	bs = ct
	q = cu
bz:
	f0 = m.G1
	if f0 == 0 {
		goto bA
	}
	aF = bs
bB:
	f1 = m.G1
	cw = 0
	if base.B2i32(f1 == cw)|base.B2i32(aE == cw) != 0 {
		goto bC
	}
	aG = aF
bD:
	f4 = m.G1
	if f4 == 0 {
		goto bE
	}
	aH = br
bF:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(aE == 1) != 0 {
		goto bG
	}
	bt = E
bH:
	f9 = m.G1
	if f9 == 0 {
		goto bI
	}
	bu = ad
	bv = bt
	bw = aG
bJ:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(aE == 2) != 0 {
		goto bK
	}
p:
	gf = m.G1
	if gf == 0 {
		goto bL
	}
q:
	gq = m.G1
	if gq == 1 {
		r = bm
		s = bn
		t = bo
		u = bp
		v = bq
		w = 6
		goto a
	}
	goto ab
bu:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 20
	fJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ac)))
	fL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = fK
	E = fO
	ct = fL
	cu = fM
	br = fN
	goto bv
f:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bB
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bx
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bA
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 20
	goto q
bw:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aE = fV
	goto bx
by:
	fX = m.G0
	cv = fX - 16
	m.G0 = cv
	m.StepsLeft = b - 1
	fY = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	bs = base.B2i32(fZ == 2)
	q = cv
	goto bz
bA:
	if bs != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	aF = q + 8
	goto bB
bC:
	m.StepsLeft = b - 1
	f2 = Fn11103(m, aF)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		bx = ad
		by = E
		bz = aF
		bA = br
		bB = 0
		goto f
	}
	aG = f2
	goto bD
bE:
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aH = f5
	goto bF
bG:
	m.StepsLeft = b - 1
	f7 = Fn5049(m, 0, aG, aH, ad, E)
	a = m.M
	b = m.StepsLeft
	cx = 1
	f8 = m.G1
	if f8 == cx {
		bx = ad
		by = E
		bz = aG
		bA = aH
		bB = cx
		goto f
	}
	bt = f7
	goto bH
bI:
	ga = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bt
	gb = *(*int32)(unsafe.Add(a, _consts[33]))
	bu = ga
	bv = gb
	bw = q + 12
	goto bJ
bK:
	cy = 1
	m.StepsLeft = b - 1
	gd = Fn10958(m, bu, bv, cy, bw)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cy {
		bx = bu
		by = bv
		bz = bw
		bA = aH
		bB = 2
		goto f
	}
	goto p
bL:
	m.G0 = q + 16
	goto q
ac:
	m.G0 = N + 16
	m.StepsLeft = b
	return c
ad:
	m.StepsLeft = b - 1
	Fn5185(m, c)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		r = aI
		s = aJ
		t = aK
		u = aL
		v = aM
		w = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bT, bU, bV, bW, bX, e, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, V, aq, J, g, W, aV, aW, G, A, n, i, b9, ca, cb int32
	var cc, cd, ce, cf, j, cg, ch, ar, k, H, ci, X, cj, aX, ck, cl int32
	var c, cm, aY, Y, K, cn, aZ, a0, Z, aa, co, L, cp, cq, cr, cs int32
	var ct, B, cu, cv, cw, cx, cy, cz, cA, as, N, at, a1, a2, ab, ac int32
	var cB, cC, cD, cE, cF, cG, cH, ad, cI, cJ, a3, ae, af, cK, cL, ag int32
	var cM, a4, a5, cN, cO, O, cP, a6, ah, cQ, a7, cR, a8, cS, C, cT int32
	var a9, cU, ba, au, av, cV, cW, cX, aw, cY, ax, ay, az, aA, aB, cZ int32
	var c0, c1, c2, c3, c4, D, c5, c6, c7, bb, bc, c8, bd, be, aC, h int32
	var c9, da, P, Q, db, dc, dd, bf, de, bg, d, o, df, dg, dh, bh int32
	var di, bi, bj, ai, aD, I, dj, bk, aE, aF, E, aG, dk, bl, bm, bn int32
	var aj, p, F, dl, bo, dm, dn, do, bp, dp, dq, bq, ak, dr, ds, al int32
	var br, bs, bt, R, S, T, U, dt, du, dv, aH, dw, aI, dx, aJ, bu int32
	var dy, bv, dz, am, an, ao, aK, aL, aM, aN, aO, aP, dA, dB, dC, bw int32
	var bx, aQ, by, bz, bA, bB, bC, bD, bE, dD, bF, aR, bG, bH, bI, bJ int32
	var bK, bL, bM, dE, bN, dF, dG, dH, dI, dJ, bO, dK, dL, aS, bP, dM int32
	var dN, dO, dP, dQ, dR, dS, bQ, dT, dU, ap, dV, aT, aU, dW, bR, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, bS, d5, d6, d7, d8, d9, q, r, s int32
	var t, u, v, w, x, y, z, ea, eb, ec, ed, ee, ef, f, eg, eh int32
	var ei int32
	l = 0
	bT = m.G1
	if bT == 2 {
		goto g
	}
	V = l0
	aq = l1
	J = l2
	g = l3
	W = l
	aV = l
	aW = l
	G = l
	A = l
	n = l
	i = l
h:
	b9 = m.G1
	if b9 == 2 {
		goto i
	}
	j = l
j:
	cg = m.G1
	if cg == 0 {
		goto k
	}
	k = aV
	H = aW
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	X = aq
n:
	cj = m.G1
	aX = 0
	if base.B2i32(cj == aX)|base.B2i32(j == aX) != 0 {
		goto o
	}
	c = W
p:
	cm = m.G1
	if cm == 0 {
		goto q
	}
	Y = X
	K = J
r:
	cn = m.G1
	if cn == 0 {
		goto s
	}
	Z = Y
	aa = K
t:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	bd = G
v:
	be = Z
	aC = aa
	h = bd
w:
	c9 = m.G1
	if c9 == 0 {
		goto x
	}
	P = be
	Q = H
y:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	bf = aC
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	d = bf
	o = A
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	bh = g
E:
	di = m.G1
	if di == 0 {
		goto F
	}
	ai = P
	aD = bh
	I = n
G:
	dj = m.G1
	if ai != 0 {
		goto H
	}
	bk = 1
I:
	if bk == 0 {
		R = ai
		S = aD
		T = Q
		U = i
		goto c
	}
	aE = ai
	aF = aD
	E = Q
	aG = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if dk == 0 {
		goto J
	}
	aj = aE
	p = aF
	F = aG
K:
	dl = m.G1
	bo = 0
	if F&base.B2i32(dl == bo) == bo {
		goto L
	}
	ak = aj
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	bs = ak
	bt = E
O:
	R = bs
	S = p
	T = bt
	U = F
c:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
	aH = d
Q:
	dw = m.G1
	if dw == 0 {
		goto R
	}
	am = R
	an = aH
	ao = S
	aK = c
	aL = T
	aM = h
	aN = o
	aO = I
	aP = U
S:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
	bw = an
U:
	bx = am
	aQ = bw
	by = ao
	bz = aK
	bA = aL
	bB = aM
	bC = aN
	bD = aO
	bE = aP
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	bF = bx
	aR = aQ
	bG = by
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	bM = bE
X:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(j == 7) != 0 {
		goto Y
	}
Z:
	d9 = m.G1
	if d9 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 44
	bX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = bY
	aq = b8
	J = bZ
	g = b0
	W = b1
	aV = b2
	aW = b3
	G = b4
	A = b5
	n = b6
	i = b7
	goto h
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = z
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = y
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 44
	m.StepsLeft = b
	return 0
i:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	j = cf
	goto j
k:
	ch = m.G0
	ar = ch - 16
	m.G0 = ar
	k = ar
	H = ar
	goto l
m:
	if J != 0 {
		am = aq
		an = J
		ao = g
		aK = W
		aL = H
		aM = G
		aN = A
		aO = n
		aP = i
		goto S
	}
	X = k + 8
	goto n
o:
	m.StepsLeft = b - 1
	ck = Fn4209(m, g, 32, X)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		q = X
		r = J
		s = g
		t = W
		u = H
		v = G
		w = A
		x = n
		y = i
		z = 0
		goto a
	}
	c = ck
	goto p
q:
	aY = c << 1
	Y = base.B2i32(255 < uint32(aY))
	K = aY
	goto r
s:
	if Y == 0 {
		goto ab
	}
	if 1073741824 <= uint32(K) {
		bF = Y
		aR = K
		bG = g
		bH = c
		bI = H
		bJ = G
		bK = A
		bL = n
		bM = i
		goto X
	}
	Z = c << 3
	aa = k + 12
	goto t
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	aZ = (c<<3 + 15) & -16
	a0 = k - aZ
	m.G0 = a0
	be = aZ
	aC = K
	h = a0
	goto w
u:
	L = 0
	cp = m.G1
	if cp == 2 {
		goto ac
	}
	as = aa
	N = Z
	at = 1
	a1 = L
	a2 = L
	ab = L
	ac = L
ad:
	cB = m.G1
	if cB == 2 {
		goto ae
	}
	ad = L
af:
	cI = m.G1
	if cI == 0 {
		goto ag
	}
	ae = a1
	af = a2
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	ag = as
aj:
	cM = m.G1
	a4 = 0
	if base.B2i32(cM == a4)|base.B2i32(ad == a4) != 0 {
		goto ak
	}
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	O = ag
an:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
	ah = ae
ap:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ad == 1) != 0 {
		goto aq
	}
	C = ah
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
	au = ab
	av = ac
at:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ad == 2) != 0 {
		goto au
	}
	aw = O
av:
	cY = m.G1
	if cY == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = 1
	c8 = m.G1
	if c8 == bc {
		q = Z
		r = aa
		s = g
		t = c
		u = H
		v = G
		w = A
		x = n
		y = i
		z = bc
		goto a
	}
	bd = bb
	goto v
ac:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 28
	ct = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	cv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(B)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(B)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	as = cu
	N = cA
	at = cv
	a1 = cw
	a2 = cx
	ab = cy
	ac = cz
	goto ad
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aB
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = aA
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 28
	bb = 0
	goto e
ae:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	ad = cH
	goto af
ag:
	cJ = m.G0
	a3 = cJ - 16
	m.G0 = a3
	ae = base.B2i32(0 <= N)
	af = a3
	goto ah
ai:
	if ae != 0 {
		O = as
		goto an
	}
	cL = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = cL
	goto aj
ak:
	a5 = 0
	m.StepsLeft = b - 1
	Fn5041(m, ag, 25356688, a5)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ax = ag
		ay = ae
		az = ab
		aA = ac
		aB = a5
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	a6 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a6
	ah = a6
	goto ap
aq:
	a7 = 0
	m.StepsLeft = b - 1
	cR = Fn5603(m, ah, a7, 32794, 1610612736, a7, 16)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cS = m.G1
	if cS == a8 {
		ax = O
		ay = ah
		az = ab
		aA = ac
		aB = a8
		goto b
	}
	C = cR
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5613(m, C)
	a = m.M
	b = m.StepsLeft
	a9 = C + 12
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cU)
	ba = C + 4
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = C
	au = a9
	av = ba
	goto at
au:
	m.StepsLeft = b - 1
	cW = Fn5780(m, N)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		ax = O
		ay = C
		az = au
		aA = av
		aB = 2
		goto b
	}
	aw = cW
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = N
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(at)
	m.G0 = af + 16
	bb = aw
	goto e
x:
	da = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = da
	Q = 0
	goto y
z:
	m.StepsLeft = b - 1
	dc = Fn4204(m, g, h, c, 4, 0, 65)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		q = P
		r = aC
		s = g
		t = c
		u = Q
		v = h
		w = A
		x = n
		y = i
		z = 2
		goto a
	}
	bf = dc
	goto A
B:
	bg = c << 2
	d = bg + h
	o = bg
	goto C
D:
	m.StepsLeft = b - 1
	dg = Fn8512(m, V, d, o)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		q = P
		r = d
		s = g
		t = c
		u = Q
		v = h
		w = o
		x = n
		y = i
		z = 3
		goto a
	}
	bh = dg
	goto E
F:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = int32(base.Ui32(int32(-1)) >> (uint(P) % 32))
	*(*int32)(unsafe.Add(a, uint32(d))) = bi & bj
	ai = base.B2i32(c == 0)
	aD = bi
	I = bj
	goto G
H:
	bk = dj
	goto I
J:
	bl = E << 2
	bm = *(*int32)(unsafe.Add(a, uint32(h+bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(d+bl)))
	aj = bm
	p = bn
	F = base.B2i32(uint32(bn) <= uint32(bm))
	goto K
L:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(j == 4) != 0 {
		goto ax
	}
	bp = aj
ay:
	dp = m.G1
	if dp == 0 {
		goto az
	}
	ak = bp
	goto M
ax:
	m.StepsLeft = b - 1
	dn = Fn8512(m, V, d, o)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = aj
		r = d
		s = p
		t = c
		u = E
		v = h
		w = o
		x = I
		y = F
		z = 4
		goto a
	}
	bp = dn
	goto ay
az:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = I & dq
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	aE = bq
	aF = p
	E = 0
	aG = F
	goto d
N:
	ds = base.B2i32(uint32(p) < uint32(ak))
	if uint32(p) < uint32(ak) {
		R = ds
		S = p
		T = E
		U = F
		goto c
	}
	al = E + 1
	br = base.B2i32(uint32(al) < uint32(c))
	if uint32(al) < uint32(c) {
		aE = br
		aF = p
		E = al
		aG = F
		goto d
	}
	bs = br
	bt = al
	goto O
P:
	m.StepsLeft = b - 1
	du = Fn4205(m, d, c, 4, 0, 65)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		q = R
		r = d
		s = S
		t = c
		u = T
		v = h
		w = o
		x = I
		y = U
		z = 5
		goto a
	}
	aH = du
	goto Q
R:
	aI = k + 12
	dx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dx == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu
	if aJ == bu {
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	bv = aJ + 4
	dz = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = 0
	m.StepsLeft = b - 1
	Fn5805(m, dz, dy)
	a = m.M
	b = m.StepsLeft
f:
	bx = R
	aQ = aH
	by = S
	bz = c
	bA = T
	bB = h
	bC = o
	bD = I
	bE = U
	goto V
T:
	m.StepsLeft = b - 1
	dB = Fn8555(m, am, an, ao)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		q = am
		r = an
		s = ao
		t = aK
		u = aL
		v = aM
		w = aN
		x = aO
		y = aP
		z = 6
		goto a
	}
	bw = dB
	goto U
W:
	m.G0 = k + 16
	m.StepsLeft = b
	return aQ
Y:
	bN = 0
	dF = m.G1
	if dF == 2 {
		goto aA
	}
	aS = aR
	bP = bN
aB:
	dM = m.G1
	if dM == 2 {
		goto aC
	}
	bQ = bN
aD:
	dT = m.G1
	if dT == 0 {
		goto aE
	}
	aT = aS
	aU = bP
aF:
	dW = m.G1
	bR = 0
	if base.B2i32(dW == bR)|base.B2i32(bQ == bR) != 0 {
		goto aG
	}
aH:
	dY = m.G1
	if dY == 0 {
		goto aI
	}
aJ:
	d8 = m.G1
	if d8 == 1 {
		q = bF
		r = aR
		s = bG
		t = bH
		u = bI
		v = bJ
		w = bK
		x = bL
		y = bM
		z = 7
		goto a
	}
	goto Z
aA:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bO)))
	dL = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aS = dK
	bP = dL
	goto aB
aK:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aT
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aU
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	goto aJ
aC:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bQ = dS
	goto aD
aE:
	dU = m.G0
	ap = dU - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 4
	dV = *(*int32)(unsafe.Add(a, _consts[8]))
	aT = dV
	aU = ap
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5041(m, aT, 25349861, aU)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cg, ch, ci, cj, ck, o, cl, cm, cn, co, cp, cq, cr, cs, c int32
	var d, e, bm, H, bn, bo, p, ct, cu, cv, cw, cx, cy, cz, q, cA int32
	var cB, bp, bq, aF, Z, x, cC, br, aG, cD, bs, aa, cE, cF, cG, cH int32
	var cI, ab, cJ, cK, cL, cM, j, bt, bu, aH, cN, cO, cP, cQ, cR, cS int32
	var cT, aI, cU, cV, bv, bw, ac, aJ, cW, bx, aK, cX, by, cY, cZ, aL int32
	var c0, bz, c1, c2, c3, c4, bA, ad, aM, aN, c5, c6, bB, c7, aO, c8 int32
	var c9, bC, bD, bE, bF, da, db, dc, dd, de, df, ae, dg, dh, di, bG int32
	var dj, f, dk, K, dl, dm, af, bH, dn, do, L, bI, aP, aQ, dp, bJ int32
	var dq, dr, ds, dt, du, bK, dv, dw, ag, bL, dx, aR, dy, dz, dA, dB int32
	var dC, dD, dE, dF, bM, dG, dH, aS, dI, bN, dJ, dK, aT, dL, dM, dN int32
	var dO, dP, dQ, bO, dR, dS, dT, bP, bQ, dU, h, dV, bR, N, O, dW int32
	var dX, bS, dY, dZ, k, d0, d1, d2, I, bT, d3, d4, P, d5, bU, Q int32
	var R, S, aU, aV, aW, d6, aX, d7, d8, d9, ea, eb, ah, ec, ed, ee int32
	var ef, ai, T, bV, bW, eg, eh, ei, ej, ek, el, em, aj, en, eo, bX int32
	var ep, U, aY, eq, bY, er, es, aZ, et, eu, ak, ev, ew, bZ, ex, a0 int32
	var ey, ez, eA, eB, eC, a1, a2, a3, eD, eE, eF, eG, eH, eI, al, eJ int32
	var eK, eL, eM, eN, i, g, l, eO, b0, b1, eP, a4, a5, eQ, eR, am int32
	var a6, eS, an, eT, eU, eV, eW, eX, V, eY, eZ, e0, e1, e2, W, J int32
	var b2, b3, a7, e3, e4, e5, e6, e7, e8, e9, ao, fa, fb, b4, fc, fd int32
	var a8, r, fe, ap, ff, b5, fg, fh, aq, fi, fj, ar, fk, fl, b6, fm int32
	var a9, fn, fo, fp, ba, bb, bc, fq, b7, fr, fs, ft, bd, be, bf, bg int32
	var bh, fu, fv, fw, fx, fy, fz, X, fA, fB, fC, fD, s, t, u, n int32
	var v, fE, b8, as, at, au, av, aw, fF, fG, Y, fH, b9, fI, fJ, fK int32
	var fL, fM, ca, fN, fO, ax, cb, fP, bi, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, cc, fY, fZ, bj, f0, cd, f1, f2, bk, f3, f4, f5, f6, f7, f8 int32
	var ce, f9, ga, gb, cf, gc, ay, gd, ge, gf, gg, gh, az, aA, aB, aC int32
	var aD, aE, gi, gj, bl, gk, gl, gm, y, z, A, B, C, D, E, F int32
	var gn, gp, gq, gr, gs, gt, w, gu, gv, gw int32
	_ = fr
	G = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	c = l0
	d = l1
	e = l2
	bm = G
	H = G
	bn = G
	bo = G
	p = G
q:
	ct = m.G1
	if ct == 2 {
		goto r
	}
	q = G
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	aF = bm
	Z = bn
	x = bo
u:
	cC = m.G1
	if Z != 0 {
		goto v
	}
	br = 1
w:
	aG = 0
	cD = m.G1
	if base.B2i32(cD == aG)|base.B2i32(q == aG) != 0 {
		goto x
	}
	bs = aG
y:
	if bs != 0 {
		goto z
	}
	f = Z
A:
	dk = m.G1
	if dk != 0 {
		goto B
	}
	K = base.B2i32(f == 3145728)
C:
	dl = m.G1
	if dl == 0 {
		goto D
	}
	aP = K
	aQ = H
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
	h = aP
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	N = aQ
	O = p
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	k = N
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	aU = e
	aV = h
	aW = k
M:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
O:
	eN = m.G1
	if eN == 0 {
		goto P
	}
	i = aU
	g = aV
	l = aW
d:
	eO = m.G1
	if eO == 0 {
		goto Q
	}
	am = c
	a6 = d
R:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(q == 3) != 0 {
		goto S
	}
T:
	s = am
	t = a6
	u = i
	n = g
	v = l
a:
	fE = m.G1
	if fE == 0 {
		goto U
	}
	b8 = s
	as = t
	at = u
	au = n
	av = v
	aw = O
V:
	fF = m.G1
	if fF == 0 {
		goto W
	}
	Y = b8
X:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(q == 4) != 0 {
		goto Y
	}
	ay = as
Z:
	gd = m.G1
	if gd == 0 {
		goto aa
	}
ab:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(q == 5) != 0 {
		goto ac
	}
ad:
	gh = m.G1
	if gh == 0 {
		goto ae
	}
	az = Y
	aA = ay
	aB = at
	aC = au
	aD = av
	aE = aw
e:
	gi = m.G1
	if gi == 0 {
		goto af
	}
	bl = az
ag:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(q == 6) != 0 {
		goto ah
	}
ai:
	gm = m.G1
	if gm == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 32
	ck = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	co = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = cl
	d = cs
	e = cm
	bm = cn
	H = co
	bn = cp
	bo = cq
	p = cr
	goto q
b:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = F
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = E
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 32
	m.StepsLeft = b
	return 0
r:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	q = cz
	goto s
t:
	cB = m.G0
	bp = cB - 32
	m.G0 = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = bq
	Z = bq & 3145728
	x = bp
	goto u
v:
	br = cC
	goto w
x:
	bs = br
	goto y
z:
	aa = 0
	cE = m.G1
	if cE == 2 {
		goto ak
	}
	j = d
	bt = aa
	bu = aa
	aH = aa
al:
	cN = m.G1
	if cN == 2 {
		goto am
	}
	aI = aa
an:
	cU = m.G1
	if cU == 0 {
		goto ao
	}
	ac = bt
	aJ = bu
ap:
	cW = m.G1
	if ac != 0 {
		goto aq
	}
	bx = 1
ar:
	aK = 0
	cX = m.G1
	if base.B2i32(cX == aK)|base.B2i32(aI == aK) != 0 {
		goto as
	}
	by = aK
at:
	if by != 0 {
		goto au
	}
	aL = aJ
av:
	c0 = m.G1
	if c0 == 0 {
		goto aw
	}
	ad = ac
	aM = aL
	aN = aH
ax:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aI == 1) != 0 {
		goto ay
	}
	aO = ad
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		y = c
		z = d
		A = e
		B = aF
		C = H
		D = Z
		E = p
		F = 0
		goto b
	}
	f = bG
	goto A
ak:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	j = cJ
	bt = cM
	bu = cK
	aH = cL
	goto al
i:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bF
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bE
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	bG = 0
	goto h
am:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aI = cT
	goto an
ao:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = 127
	bw = int32(uint32(cV)>>22) & bv
	ac = base.B2i32(bw != bv)
	aJ = bw
	goto ap
aq:
	bx = cW
	goto ar
as:
	by = bx
	goto at
au:
	m.StepsLeft = b - 1
	cY = Fn4566(m, j)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bC = ac
		bD = aJ
		bE = aH
		bF = 0
		goto i
	}
	aL = cY
	goto av
aw:
	bz = j + 16
	m.StepsLeft = b - 1
	c1 = Fn4573(m, aL)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if c3&32 != 0 {
		goto aB
	}
	bA = bz
aC:
	ad = bA
	aM = c1
	aN = c2
	goto ax
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = c4
	goto aC
ay:
	m.StepsLeft = b - 1
	c6 = Fn9497(m, ad, aN, aM)
	a = m.M
	b = m.StepsLeft
	bB = 1
	c7 = m.G1
	if c7 == bB {
		bC = ad
		bD = aM
		bE = aN
		bF = bB
		goto i
	}
	aO = c6
	goto az
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c9&-3145729 | aO
	bG = aO
	goto h
B:
	K = aF
	goto C
D:
	if K != 0 {
		b8 = c
		as = d
		at = e
		au = K
		av = H
		aw = p
		goto V
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dm&2 == 0 {
		az = c
		aA = d
		aB = e
		aC = K
		aD = H
		aE = p
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if af == 0 {
		az = c
		aA = d
		aB = e
		aC = af
		aD = H
		aE = p
		goto e
	}
	bH = af + 16
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if dn&32 != 0 {
		goto aD
	}
	L = bH
aE:
	bI = base.B2i32(L == 0)
	if L == 0 {
		az = c
		aA = d
		aB = e
		aC = bI
		aD = L
		aE = p
		goto e
	}
	aP = bI
	aQ = L
	goto E
aD:
	do = *(*int32)(unsafe.Add(a, uint32(bH)))
	L = do
	goto aE
F:
	bJ = 0
	dq = m.G1
	if dq == 2 {
		goto aF
	}
	ag = d
	bL = bJ
aG:
	dx = m.G1
	if dx != 0 {
		goto aH
	}
	aR = 0
aI:
	dy = m.G1
	dz = m.G1
	if dz == 2 {
		goto aJ
	}
	bM = bJ
aK:
	if base.B2i32(dy == 0)|base.B2i32(bM == 0) != 0 {
		goto aL
	}
	aS = ag
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = 1
	dU = m.G1
	if dU == bQ {
		y = c
		z = d
		A = e
		B = aP
		C = aQ
		D = f
		E = p
		F = bQ
		goto b
	}
	h = bP
	goto G
aO:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ag
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aR
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bP = 0
	goto j
aF:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bK)))
	dw = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ag = dv
	bL = dw
	goto aG
aH:
	aR = bL
	goto aI
aJ:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bM = dF
	goto aK
aL:
	m.StepsLeft = b - 1
	dG = Fn4566(m, ag)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aO
	}
	aS = dG
	goto aM
aN:
	if aS < 0 {
		aT = aR
		goto k
	}
	bN = aS & 16777215
	dJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if dJ <= bN {
		aT = 0
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[6])))
	aT = dK
k:
	bP = aT
	goto j
H:
	bR = *(*int32)(unsafe.Add(a, uint32(c+80)))
	N = bR
	O = base.B2i32(bR == h)
	goto I
J:
	if O != 0 {
		s = c
		t = d
		u = e
		n = h
		v = N
		goto a
	}
	if f != 1048576 {
		goto aP
	}
	dX = *(*int32)(unsafe.Add(a, _consts[63]))
	if dX == N {
		bS = c + 80
		dY = *(*int32)(unsafe.Add(a, uint32(bS)))
		s = bS
		t = d
		u = e
		n = dY
		v = N
		goto a
	}
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	k = base.B2i32(dZ != 1)
	goto K
L:
	if k != 0 {
		Q = e
		R = h
		S = k
		goto c
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+71))))
	if d1&1 != 0 {
		Q = e
		R = h
		S = k
		goto c
	}
	if c == 0 {
		i = e
		g = h
		l = k
		goto d
	}
	if c&3 != 0 {
		i = e
		g = h
		l = k
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d2&65536 == 0 {
		i = e
		g = h
		l = k
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+80)))
	bT = *(*int32)(unsafe.Add(a, uint32(I+12)))
	d3 = base.B2i32(bT != 1)
	if bT != 1 {
		Q = d3
		R = I
		S = k
		goto c
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(I+71))))
	P = d4 & 1
	d5 = base.B2i32(f != 1048576)
	if f != 1048576 {
		Q = d5
		R = I
		S = P
		goto c
	}
	bU = base.B2i32(P == 0)
	if P == 0 {
		s = c
		t = d
		u = bU
		n = I
		v = P
		goto a
	}
	Q = bU
	R = I
	S = P
c:
	aU = Q
	aV = R
	aW = S
	goto M
N:
	aX = 0
	d7 = m.G1
	if d7 == 2 {
		goto aQ
	}
	ai = c
	T = d
	bV = aX
	bW = aX
aR:
	eg = m.G1
	if eg == 2 {
		goto aS
	}
	aj = aX
aT:
	en = m.G1
	if en == 0 {
		goto aU
	}
	U = bV
	aY = bW
aV:
	eq = m.G1
	bY = 0
	if base.B2i32(eq == bY)|base.B2i32(aj == bY) != 0 {
		goto aW
	}
	aZ = ai
aX:
	et = m.G1
	if et == 0 {
		goto aY
	}
	ak = aZ
aZ:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(aj == 1) != 0 {
		goto a0
	}
	a0 = T
a1:
	ey = m.G1
	if ey == 0 {
		goto a2
	}
a3:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aj == 2) != 0 {
		goto a4
	}
a5:
	eC = m.G1
	if eC == 0 {
		goto a6
	}
a7:
	eM = m.G1
	if eM == 1 {
		y = c
		z = d
		A = aU
		B = aV
		C = aW
		D = f
		E = O
		F = 2
		goto b
	}
	goto O
aQ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(ah)))
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = ec
	T = ef
	bV = ed
	bW = ee
	goto aR
f:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = a3
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a1
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aY
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	goto a7
aS:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aj = em
	goto aT
aU:
	eo = m.G0
	bX = eo - 16
	m.G0 = bX
	ep = *(*int32)(unsafe.Add(a, _consts[64]))
	U = bX
	aY = ep
	goto aV
aW:
	m.StepsLeft = b - 1
	er = Fn4568(m, ai)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		a1 = ai
		a2 = T
		a3 = 0
		goto f
	}
	aZ = er
	goto aX
aY:
	m.StepsLeft = b - 1
	eu = Fn4600(m, aZ)
	a = m.M
	b = m.StepsLeft
	ak = eu
	goto aZ
a0:
	m.StepsLeft = b - 1
	ew = Fn4568(m, T)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	ex = m.G1
	if ex == bZ {
		a1 = ak
		a2 = T
		a3 = bZ
		goto f
	}
	a0 = ew
	goto a1
a2:
	m.StepsLeft = b - 1
	ez = Fn4600(m, a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(U))) = ak
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5041(m, aY, 25356371, U)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		a1 = ak
		a2 = a0
		a3 = 2
		goto f
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b0 = base.B2i32(i == 0)
	if i == 0 {
		s = c
		t = b0
		u = i
		n = g
		v = l
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eP = base.B2i32(b1&4 == 0)
	if b1&4 == 0 {
		s = eP
		t = b0
		u = i
		n = g
		v = l
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[52]))
	a5 = base.B2i32(f == 1048576)
	if f == 1048576 {
		s = a4
		t = a5
		u = i
		n = g
		v = l
		goto a
	}
	eQ = base.B2i32(a4 == g)
	if a4 == g {
		s = eQ
		t = a5
		u = i
		n = g
		v = l
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = eR
	am = x + 16
	a6 = a5
	goto R
S:
	an = 0
	eT = m.G1
	if eT == 2 {
		goto a8
	}
	W = 25249429
	J = am
	b2 = an
	b3 = an
	a7 = an
a9:
	e3 = m.G1
	if e3 == 2 {
		goto ba
	}
	ao = an
bb:
	fa = m.G1
	if fa == 0 {
		goto bc
	}
	a8 = b2
	r = b3
bd:
	fe = m.G1
	if fe == 0 {
		goto be
	}
	ap = a8
bf:
	ff = m.G1
	b5 = 0
	if base.B2i32(ff == b5)|base.B2i32(ao == b5) != 0 {
		goto bg
	}
	aq = ap
bh:
	fi = m.G1
	if fi == 0 {
		goto bi
	}
	ar = a7
bj:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(ao == 1) != 0 {
		goto bk
	}
	a9 = J
bl:
	fn = m.G1
	if fn == 0 {
		goto bm
	}
	ba = W
	bb = a9
	bc = aq
bn:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(ao == 2) != 0 {
		goto bo
	}
l:
	ft = m.G1
	if ft == 0 {
		goto bp
	}
m:
	fD = m.G1
	if fD == 1 {
		y = am
		z = a6
		A = i
		B = g
		C = l
		D = f
		E = O
		F = 3
		goto b
	}
	goto T
a8:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 20
	eX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(V)))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = eY
	J = e2
	b2 = eZ
	b3 = e0
	a7 = e1
	goto a9
g:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bh
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bg
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 20
	goto m
ba:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	ao = e9
	goto bb
bc:
	fb = m.G0
	b4 = fb - 16
	m.G0 = b4
	m.StepsLeft = b - 1
	fc = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	a8 = base.B2i32(fd == 2)
	r = b4
	goto bd
be:
	if a8 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = J
	ap = r + 8
	goto bf
bg:
	m.StepsLeft = b - 1
	fg = Fn11103(m, ap)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		bd = W
		be = J
		bf = ap
		bg = a7
		bh = 0
		goto g
	}
	aq = fg
	goto bh
bi:
	fj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ar = fj
	goto bj
bk:
	m.StepsLeft = b - 1
	fl = Fn5049(m, 0, aq, ar, W, J)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fm = m.G1
	if fm == b6 {
		bd = W
		be = J
		bf = aq
		bg = ar
		bh = b6
		goto g
	}
	a9 = fl
	goto bl
bm:
	fo = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a9
	fp = *(*int32)(unsafe.Add(a, _consts[33]))
	ba = fo
	bb = fp
	bc = r + 12
	goto bn
bo:
	b7 = 1
	m.StepsLeft = b - 1
	fr = Fn10958(m, ba, bb, b7, bc)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == b7 {
		bd = ba
		be = bb
		bf = bc
		bg = ar
		bh = 2
		goto g
	}
	goto l
bp:
	m.G0 = r + 16
	goto m
U:
	m.G0 = x + 32
	m.StepsLeft = b
	return n
W:
	fG = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = fG
	goto X
Y:
	b9 = 0
	fI = m.G1
	if fI == 2 {
		goto bq
	}
	ax = as
	cb = b9
br:
	fP = m.G1
	if fP != 0 {
		goto bs
	}
	bi = 0
bt:
	fQ = m.G1
	fR = m.G1
	if fR == 2 {
		goto bu
	}
	cc = b9
bv:
	if base.B2i32(fQ == 0)|base.B2i32(cc == 0) != 0 {
		goto bw
	}
	bj = ax
bx:
	f0 = m.G1
	if f0 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gc = m.G1
	if gc == 1 {
		y = Y
		z = as
		A = at
		B = au
		C = av
		D = f
		E = aw
		F = 4
		goto b
	}
	ay = cf
	goto Z
bz:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ax
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = bi
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	cf = 0
	goto n
bq:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(ca)))
	fO = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ax = fN
	cb = fO
	goto br
bs:
	bi = cb
	goto bt
bu:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cc = fX
	goto bv
bw:
	m.StepsLeft = b - 1
	fY = Fn4566(m, ax)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bz
	}
	bj = fY
	goto bx
by:
	if bj < 0 {
		bk = bi
		goto o
	}
	cd = bj & 16777215
	f1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if f1 <= cd {
		bk = 0
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[6])))
	bk = f2
o:
	cf = bk
	goto n
aa:
	ge = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ge
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5041(m, Y, 25202676, x)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		y = Y
		z = ay
		A = at
		B = au
		C = av
		D = f
		E = aw
		F = 5
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	gj = *(*int32)(unsafe.Add(a, _consts[26]))
	bl = gj
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5041(m, bl, 25221460, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		y = bl
		z = aA
		A = aB
		B = aC
		C = aD
		D = f
		E = aE
		F = 6
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bv = Fn8882(m, E, j, s)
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
	bB = Fn8889(m, F, G, j)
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
	bL = Fn8882(m, K, j, I)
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
	bS = Fn8882(m, N, j, L)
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
	b3 = Fn8882(m, al, j, R)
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
func Fn9148(m *base.Module, l0 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, _consts[31]))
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
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aX
	ac = aX
	ad = ab
	goto aA
aB:
	aZ = 0
	m.StepsLeft = b - 1
	cx = Fn10852(m, ac, aa, t, aZ)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a5
	ah = a5
	ai = ag
	goto aK
aL:
	a7 = 0
	m.StepsLeft = b - 1
	c6 = Fn10852(m, ah, af, y, a7)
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
	be = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = be
	am = be
	an = al
	goto aU
aV:
	bg = 0
	m.StepsLeft = b - 1
	dF = Fn10852(m, am, ak, D, bg)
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
	bm = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bm
	ar = bm
	as = aq
	goto a4
a5:
	bo = 0
	m.StepsLeft = b - 1
	ee = Fn10852(m, ar, ap, I, bo)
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
	bu = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bu
	aw = bu
	ax = av
	goto be
bf:
	bw = 0
	m.StepsLeft = b - 1
	eN = Fn10852(m, aw, au, O, bw)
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
	az = 4312
	aA = S
	aB = 4313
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
	m.StepsLeft = b - 1
	bJ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bJ
	aE = bJ
	aF = aD
	goto bq
br:
	m.StepsLeft = b - 1
	fp = Fn5258(m, aE, az, aA, aB, aC)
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
	fE = *(*int32)(unsafe.Add(a, _consts[8]))
	T = fE
	goto T
U:
	m.StepsLeft = b - 1
	Fn5041(m, T, 25243185, 0)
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
	fJ = *(*int32)(unsafe.Add(a, _consts[8]))
	U = fJ
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5041(m, U, 25242685, 0)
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
	fO = *(*int32)(unsafe.Add(a, _consts[8]))
	V = fO
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5041(m, V, 25222934, 0)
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
	fT = *(*int32)(unsafe.Add(a, _consts[8]))
	W = fT
	goto al
am:
	m.StepsLeft = b - 1
	Fn5041(m, W, 25183530, 0)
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
	fY = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = fY
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5041(m, aO, 25176916, 0)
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
func Fn9243(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b - 1
	ay = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	br = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bs = Fn10786(m, br)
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
	m.StepsLeft = b - 1
	az = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	bv = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	aA = Fn10810(m, bv)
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
	by = Fn9959(m, K)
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
	ae = 4387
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
	bT = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	af = bT
	goto ay
az:
	m.StepsLeft = b - 1
	bV = Fn4875(m, O, ab, ac, ad, ae, af)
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
	Fn9522(m, c)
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
	aQ = base.B2i32(x == 27862268)
	if x == 27862268 {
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
	Fn5081(m, S, 27862268)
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
	Fn9194(m, c, 4390, c)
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
	if V == 27862268 {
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
	Fn5081(m, C, 27862268)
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
	Fn9448(m, W)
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
	Fn5185(m, c)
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
	Fn5082(m, c, 25185210)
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
	Fn5082(m, c, 25185210)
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
func Fn9403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, bb, bc, bd, be, bf, b, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, f, k, u, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, bz, bA, bB int32
	var bC, bD, bE, bF, ax, bG, ay, az, aA, aB, aC, aD, aE, aF, aG, v int32
	var w, F, G, H, I, J, aH, aI, g, K, L, h, l, n, N, bH int32
	var bI, x, bJ, bK, bL, bM, bN, o, y, O, bO, aJ, aK, bP, aL, bQ int32
	var P, Q, z, i, bR, aM, aN, aO, bS, bT, bU, bV, A, j, B, p int32
	var bW, aP, bX, bY, q, bZ, aQ, aR, b0, C, aS, aT, aU, aV, r, s int32
	var t, D, b1, aW, aX, aY, aZ, b2, R, S, T, U, V, b3, a0, a1 int32
	var a2, W, a3, a4, a5, b4, a6, X, Y, Z, aa, ab, ac, b5, ad, E int32
	var ae, af, ag, b6, a7, a8, a9, ba, b7, b8, b9, ca, cb, cc, c, cd int32
	var ce, cf int32
	d = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	f = l0
	k = l1
	u = l2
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
	au = d
	av = d
	aw = d
f:
	bz = m.G1
	if bz == 2 {
		goto g
	}
	ax = d
h:
	bG = m.G1
	if bG == 0 {
		goto i
	}
	aD = aj
	aE = al
	aF = am
	aG = ap
	v = aq
	w = ar
	F = as
	G = at
	H = au
	I = av
	J = aw
j:
	aH = ah
	aI = ai
	g = aD
	K = ak
	L = aE
	h = aF
	l = an
	n = ao
	N = aG
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bH = m.G1
	if bH == 0 {
		goto l
	}
	y = aH
	O = aI
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	P = y
	Q = O
	z = K
	i = L
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	A = P
	j = z
	B = l
	p = n
q:
	bW = m.G1
	aP = 0
	if base.B2i32(bW == aP)|base.B2i32(ax == aP) != 0 {
		goto r
	}
	q = B
s:
	bZ = m.G1
	if bZ != 0 {
		goto t
	}
	aQ = -2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	b0 = base.B2i32(aR != p&255)
	if aR != p&255 {
		X = aQ
		Y = j
		Z = i
		aa = h
		ab = q
		ac = b0
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = base.B2i32(C != j)
	if C != j {
		X = aQ
		Y = aS
		Z = i
		aa = h
		ab = q
		ac = C
		goto b
	}
	aT = aS
	aU = C
	aV = base.B2i32(q == 0)
u:
	r = aT
	s = q
	t = aU
	D = aV
c:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	R = D
	S = r
	T = i
	U = s
	V = t
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	a0 = R
	a1 = S
	a2 = T
	W = h
	a3 = U
	a4 = V
y:
	if W != 0 {
		goto z
	}
	a5 = g
A:
	b4 = m.G1
	if b4 != 0 {
		goto B
	}
	a6 = a5
C:
	X = a6
	Y = a1
	Z = a2
	aa = W
	ab = a3
	ac = a4
b:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	ad = Y
	E = Z
	ae = aa
	af = ab
	ag = ac
d:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 76
	bf = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bg
	k = by
	u = bh
	ah = bi
	ai = bj
	aj = bk
	ak = bn
	al = bl
	am = bm
	an = bo
	ao = bq
	ap = bp
	aq = br
	ar = bs
	as = bt
	at = bu
	au = bv
	av = bw
	aw = bx
	goto f
F:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = J
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 76
	m.StepsLeft = e
	return 0
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ax = bF
	goto h
i:
	ay = f + 20
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = -1
	aB = f + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = int32(int64(aA<<(uint(aC)%32))^int64(aA)) & k
	aE = aC
	aF = az
	aG = k
	v = f + 16
	w = f + 3
	F = aB
	G = f + 2
	H = f + 8
	I = ay
	J = az
	goto j
l:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	x = int32(int64(h) + int64(int32(12)<<(uint(bI)%32)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch bJ {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g<<2+x)))
	o = bN
a:
	y = o
	O = base.B2i32(uint32(o) < 2)
	goto m
I:
	bM = *(*int32)(unsafe.Add(a, uint32(g<<2+x)))
	o = bM
	goto a
H:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+x))))
	o = bL
	goto a
G:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x+g))))
	o = bK
	goto a
n:
	if O != 0 {
		R = y
		S = K
		T = L
		U = l
		V = n
		goto w
	}
	aJ = 12
	aK = J + y*aJ
	bP = *(*int32)(unsafe.Add(a, uint32(aK-24)))
	aL = f + aJ
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aK
	Q = bQ
	z = base.B2i32(bP == k)
	i = aL
	goto o
p:
	aM = 0
	if z == aM {
		r = z
		s = l
		t = n
		D = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P-20)))
	aO = base.B2i32(aN != u)
	if aO == 0 {
		r = aO
		s = l
		t = n
		D = 1
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	A = aN
	j = bV
	B = bU
	p = bS
	goto q
r:
	m.StepsLeft = e - 1
	bX = m.T0[B].(func(*base.Module, int32, int32) int32)(m, u, A)
	a = m.M
	e = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto F
	}
	q = bX
	goto s
t:
	aT = j
	aU = p
	aV = A
	goto u
v:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != aW {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	aY = base.B2i32(h != aX)
	aZ = (aY | D) & 1
	if aZ != 0 {
		a0 = aZ
		a1 = r
		a2 = aW
		W = aY
		a3 = s
		a4 = t
		goto y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = r
	E = b2
	ae = aX
	af = s
	ag = t
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if R != 0 {
		ad = S
		E = T
		ae = h
		af = U
		ag = V
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	a5 = -2
	goto A
B:
	a6 = a0
	goto C
D:
	m.StepsLeft = e
	return X
E:
	a7 = -1
	a8 = int32(int64(a7<<(uint(E)%32)) ^ int64(a7))
	a9 = int32(uint32(N) >> 11)
	ba = a9 + g*5 + 1
	aH = a8
	aI = ba
	g = a8 & ba
	K = ad
	L = E
	h = ae
	l = af
	n = ag
	N = a9
	goto k
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[70]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[71]))))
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
	a9 = Fn5780(m, g)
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
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	N = bd<<2 + g
	B = l + 27863860
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn5780(m, N)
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
	bk = Fn5780(m, 24)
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
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[71]))))
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(bp)
	aw = int32(8) << (uint(R) % 32)
	bq = base.B2i32(uint32(j) < 16)
	if uint32(j) < 16 {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[72])))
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
	bt = Fn5780(m, S)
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
	bw = *(*int32)(unsafe.Add(a, uint32(af<<3)+uint32(_consts[72])))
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
	bz = *(*int32)(unsafe.Add(a, _consts[18]))
	U = bz
	goto E
F:
	m.StepsLeft = b - 1
	Fn5041(m, U, 25252453, 0)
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
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	am = bE
	goto K
L:
	m.StepsLeft = b - 1
	Fn5041(m, am, 25252453, 0)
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
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, a1, a2, a3, a4, a5, f, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, b, k, G, e, aj, ak, H, I, J, K, bg, bh, bi, bj, bk int32
	var bl, bm, L, bn, N, al, am, d, l, q, r, bo, an, O, P, ao int32
	var bp, Q, ap, bq, br, aq, R, bs, bt, ar, bu, S, as, at, n, T int32
	var U, bv, au, s, o, bw, bx, by, bz, bA, t, bB, bC, bD, bE, j int32
	var av, aw, u, bF, bG, bH, bI, bJ, bK, bL, v, bM, bN, ax, bO, V int32
	var h, ay, bP, az, W, w, bQ, X, bR, aA, bS, bT, x, bU, bV, aB int32
	var bW, Y, bX, aC, aD, bY, bZ, b0, Z, aa, ab, b1, b2, b3, b4, b5 int32
	var b6, y, b7, b8, b9, aE, ca, p, cb, ac, cc, z, A, B, ad, cd int32
	var ce, ae, af, ag, cf, aF, aG, C, D, cg, aH, ch, ci, aI, cj, aJ int32
	var ah, ck, aK, aL, cl, cm, ai, cn, aM, aN, co, cp, cq, aO, cr, aP int32
	var aQ, E, F, cs, aR, aS, aT, aU, aV, aW, aX, ct, cu, cv, cw, cx int32
	var cy, g, cz, cA, cB int32
	var aY, aZ, a0 int64
	i = 0
	a1 = m.G1
	if a1 == 2 {
		goto n
	}
	b = l0
	k = l1
	G = l2
	e = l3
	aj = i
	ak = i
	H = i
	I = i
	J = i
	K = i
o:
	bg = m.G1
	if bg == 2 {
		goto p
	}
	L = i
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	d = k
	l = G
	q = aj
	r = ak
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	n = q
	T = r
	U = I
u:
	bv = m.G1
	au = 0
	if base.B2i32(bv == au)|base.B2i32(L == au) != 0 {
		goto v
	}
	p = U
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	A = n
	B = T
	ad = H
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	ae = ad
	af = J
	ag = K
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	C = B
	D = ae
C:
	cg = m.G1
	if D != 0 {
		goto D
	}
	aH = 1
E:
	if aH != 0 {
		goto F
	}
	ah = C
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	aM = D
I:
	aN = aM
J:
	co = m.G1
	if co == 0 {
		goto K
	}
d:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	aP = d
	aQ = A
M:
	E = aP
	F = aQ
a:
	cs = m.G1
	if cs == 0 {
		goto N
	}
O:
	m.StepsLeft = c
	return
n:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 40
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	be = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = a6
	k = bf
	G = a7
	e = a8
	aj = a9
	ak = ba
	H = bb
	I = bc
	J = bd
	K = be
	goto o
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aX
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aW
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 40
	m.StepsLeft = c
	return
p:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	L = bm
	goto q
r:
	N = k + G
	if k < N {
		goto P
	}
	al = N
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	d = al
	l = N
	q = am
	r = base.B2i32(am&8192 == 0)
	goto s
P:
	al = k
	goto Q
t:
	if r != 0 {
		as = r
		at = I
		goto f
	}
	an = l + e
	O = 0
	P = base.B2i32(b&3 == O) & base.B2i32(b != O)
	if P == O {
		goto g
	}
	if q&31 != 26 {
		goto g
	}
	if q&131072 != 0 {
		goto R
	}
	ao = 1610612736
S:
	Q = ao
T:
	ap = 66584576
	if Q&ap != ap {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+16))))
	aq = br
V:
	if aq-16 < an {
		as = an
		at = P
		goto f
	}
	R = b + 16
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if P != 0 {
		goto W
	}
X:
	if d == 0 {
		goto h
	}
	if d == 0 {
		goto h
	}
	base.MemoryCopy(m, R, bs, d)
h:
	ar = d + R
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bu)
	S = 12
	if e < 2 {
		E = d
		F = S
		goto a
	}
	if e == 0 {
		E = d
		F = S
		goto a
	}
	base.MemoryFill(m, ar, int32(0), e)
	E = d
	F = S
	goto a
f:
	n = b + 16
	T = as
	U = at
	goto u
g:
	bp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Q = bp
	goto T
R:
	ao = 1879048193
	goto S
U:
	aq = int32(uint32(Q)>>17)&508 + 12
	goto V
W:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt & -1073754113
	goto X
v:
	s = 1
	o = 0
	bw = m.G1
	if bw == 2 {
		goto Y
	}
	j = l
	av = o
	aw = o
	u = o
Z:
	bF = m.G1
	if bF == 2 {
		goto aa
	}
	v = o
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
	V = av
	h = aw
	ay = o
	aZ = 0
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	X = u
af:
	bR = m.G1
	aA = 0
	if base.B2i32(bR == aA)|base.B2i32(v == aA) != 0 {
		goto ag
	}
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	x = X
aj:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(v == 1) != 0 {
		goto ak
	}
	Y = j
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	aC = Y
	aD = x
an:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(v == 2) != 0 {
		goto ao
	}
ap:
	b0 = m.G1
	if b0 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ca = m.G1
	if ca == 1 {
		aR = n
		aS = T
		aT = H
		aU = U
		aV = J
		aW = K
		aX = 0
		goto e
	}
	p = aE
	goto w
Y:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = bB
	av = bE
	aw = bC
	u = bD
	goto Z
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ab
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aE = 0
	goto i
aa:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	v = bL
	goto ab
ac:
	bN = m.G0
	ax = bN - 32
	m.G0 = ax
	aY = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(s)
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	V = bO
	h = ax
	ay = base.I32_wrap_i64(int64(uint64(aY) >> 32))
	aZ = aY
	goto ad
ae:
	if ay != 0 {
		w = u
		goto j
	}
	a0 = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(a0)>>32)) != 0 {
		w = u
		goto j
	}
	az = base.I32_wrap_i64(aZ)
	W = az + base.I32_wrap_i64(a0)
	if uint32(az) <= uint32(W) {
		x = W
		goto aj
	}
	w = W
j:
	m.StepsLeft = c - 1
	bQ = Fn5590(m)
	a = m.M
	c = m.StepsLeft
	if bQ != 0 {
		aC = j
		aD = w
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	X = w
	goto af
ag:
	m.StepsLeft = c - 1
	Fn5591(m, V, 25280982, h)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		Z = j
		aa = X
		ab = 0
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = c - 1
	bV = Fn5780(m, x)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bW = m.G1
	if bW == aB {
		Z = j
		aa = x
		ab = aB
		goto b
	}
	Y = bV
	goto al
am:
	m.G0 = h + 32
	aE = Y
	goto i
ao:
	m.StepsLeft = c - 1
	Fn5592(m)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		Z = aC
		aa = aD
		ab = 2
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac&8192 != 0 {
		goto ar
	}
	z = n
as:
	if d == 0 {
		goto c
	}
	if z == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, p, z, d)
c:
	A = z
	B = ac
	ad = base.B2i32(ac&1073754112 != 8192)
	goto y
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	z = cc
	goto as
z:
	if ad != 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ae = 1
	af = ce
	ag = base.B2i32(uint32(B&532676608) < 12582912)
	goto A
B:
	if ag != 0 {
		aN = ae
		goto J
	}
	aF = 127
	aG = int32(uint32(B)>>22) & aF
	C = aG
	D = base.B2i32(aG != aF)
	goto C
D:
	aH = cg
	goto E
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(L == 1) != 0 {
		goto at
	}
	aJ = C
au:
	ah = aJ
	goto G
at:
	m.StepsLeft = c - 1
	ci = Fn4566(m, b)
	a = m.M
	c = m.StepsLeft
	aI = 1
	cj = m.G1
	if cj == aI {
		aR = A
		aS = C
		aT = D
		aU = p
		aV = af
		aW = ag
		aX = aI
		goto e
	}
	aJ = ci
	goto au
H:
	aK = 0
	if ah < aK {
		ai = aK
		goto k
	}
	aL = ah & 16777215
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	if cl <= aL {
		ai = 0
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[6])))
	ai = cm
k:
	cn = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	aM = cn
	goto I
K:
	m.StepsLeft = c - 1
	Fn5805(m, A, aN+af)
	a = m.M
	c = m.StepsLeft
	goto d
L:
	if b == 0 {
		goto l
	}
	if b&3 != 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cq&-1074147329 | 8192
l:
	aO = d + p
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cr)
	if e < 2 {
		goto m
	}
	if e == 0 {
		goto m
	}
	base.MemoryFill(m, aO, int32(0), e)
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p
	aP = l
	aQ = 20
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b+F))) = E
	goto O
}
func Fn9707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, w, au, av, aw, c, d, J, ax, ay, az int32
	var aA, aB, aC, aD, n, aE, aF, x, K, f, aG, aH, aI, L, aJ, aK int32
	var y, aL, g, aM, N, aN, aO, O, P, e, Q, aP, aQ, i, R, aR int32
	var aS, j, S, T, o, p, U, V, W, k, X, Y, Z, z, q, r int32
	var aa, A, h, ab, s, ac, aT, ad, aU, aV, ae, af, ag, t, ah, B int32
	var C, l, aW, u, aX, aY, ai, aZ, aj, a0, a1, ak, a2, al, a3, a4 int32
	var am, a5, an, a6, a7, D, ao, a8, E, a9, ba, bb, F, G, H, bc int32
	var bd, be, bf, bg, bh, I, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	v = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	c = l0
	d = l1
	J = v
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	n = v
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	K = v
	f = J
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
k:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(n == L) != 0 {
		goto l
	}
	y = d
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
o:
	g = y
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	E = c
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = au
	d = aw
	J = av
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = H
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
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
	n = aD
	goto g
h:
	aF = m.G0
	x = aF - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	K = base.B2i32(d == 0)
	f = x
	goto i
j:
	if K != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&31 == 5 {
		g = d
		goto p
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn7627(m, d, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		F = c
		G = d
		H = 0
		goto a
	}
	y = aJ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	goto o
q:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aN = m.G1
	if aN == N {
		F = c
		G = g
		H = N
		goto a
	}
	goto r
s:
	O = 12
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	e = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P != e {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
		a8 = *(*int32)(unsafe.Add(a, _consts[8]))
		E = a8
		goto t
	}
	Q = c + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aP&32 != 0 {
		goto x
	}
	i = Q
y:
	R = g + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aR&32 != 0 {
		goto z
	}
	j = R
A:
	S = e & -8
	T = 0
	if 32 <= e {
		goto B
	}
	q = T
C:
	if q < S {
		goto D
	}
	h = q
E:
	if e <= h {
		goto c
	}
	ab = (e - h) & 3
	if ab != 0 {
		goto F
	}
	t = h
G:
	if 4294967292 < uint32(h-e) {
		goto c
	}
	ah = e
	B = i
	C = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + B
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = t + C
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aY = aW & aX
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aY)
	ai = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+ai))))
	aj = l + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a1 = aZ & a0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a1)
	ak = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak))))
	al = l + ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a4 = a2 & a3
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a4)
	am = 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	an = l + am
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a7 = a5 & a6
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a7)
	D = 4
	ao = ah - D
	if ao != t {
		ah = ao
		B = B + D
		C = C + D
		goto H
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = aQ
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aS
	goto A
B:
	o = T
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + j
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(p+U)))
	V = 16
	bm = *(*int64)(unsafe.Add(a, uint32(p+V)))
	W = 24
	bn = *(*int64)(unsafe.Add(a, uint32(p+W)))
	bo = *(*int64)(unsafe.Add(a, uint32(p)))
	k = o + i
	bp = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo & bp
	X = k + W
	bq = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bq & bn
	Y = k + V
	br = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = br & bm
	Z = k + U
	bs = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bs & bl
	z = o + 32
	if z < e&-32 {
		o = z
		goto I
	}
	q = z
	goto C
D:
	r = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int64)(unsafe.Add(a, uint32(r+j)))
	aa = r + i
	bu = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bt & bu
	A = r + 8
	if A < S {
		r = A
		goto J
	}
	h = A
	goto E
F:
	s = h
	ac = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	ad = s + i
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aV = aT & aU
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aV)
	ae = 1
	af = s + ae
	ag = ac - ae
	if ag != 0 {
		s = af
		ac = ag
		goto K
	}
	t = af
	goto G
u:
	m.StepsLeft = b - 1
	Fn5041(m, E, 25358783, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		F = E
		G = g
		H = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, w, au, av, aw, c, d, J, ax, ay, az int32
	var aA, aB, aC, aD, n, aE, aF, x, K, f, aG, aH, aI, L, aJ, aK int32
	var y, aL, g, aM, N, aN, aO, O, P, e, Q, aP, aQ, i, R, aR int32
	var aS, j, S, T, o, p, U, V, W, k, X, Y, Z, z, q, r int32
	var aa, A, h, ab, s, ac, aT, ad, aU, aV, ae, af, ag, t, ah, B int32
	var C, l, aW, u, aX, aY, ai, aZ, aj, a0, a1, ak, a2, al, a3, a4 int32
	var am, a5, an, a6, a7, D, ao, a8, E, a9, ba, bb, F, G, H, bc int32
	var bd, be, bf, bg, bh, I, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	v = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	c = l0
	d = l1
	J = v
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	n = v
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	K = v
	f = J
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
k:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(n == L) != 0 {
		goto l
	}
	y = d
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
o:
	g = y
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	E = c
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = au
	d = aw
	J = av
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = H
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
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
	n = aD
	goto g
h:
	aF = m.G0
	x = aF - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	K = base.B2i32(d == 0)
	f = x
	goto i
j:
	if K != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&31 == 5 {
		g = d
		goto p
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn7627(m, d, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		F = c
		G = d
		H = 0
		goto a
	}
	y = aJ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	goto o
q:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aN = m.G1
	if aN == N {
		F = c
		G = g
		H = N
		goto a
	}
	goto r
s:
	O = 12
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	e = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P != e {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
		a8 = *(*int32)(unsafe.Add(a, _consts[8]))
		E = a8
		goto t
	}
	Q = c + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aP&32 != 0 {
		goto x
	}
	i = Q
y:
	R = g + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aR&32 != 0 {
		goto z
	}
	j = R
A:
	S = e & -8
	T = 0
	if 32 <= e {
		goto B
	}
	q = T
C:
	if q < S {
		goto D
	}
	h = q
E:
	if e <= h {
		goto c
	}
	ab = (e - h) & 3
	if ab != 0 {
		goto F
	}
	t = h
G:
	if 4294967292 < uint32(h-e) {
		goto c
	}
	ah = e
	B = i
	C = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + B
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = t + C
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aY = aW | aX
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aY)
	ai = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+ai))))
	aj = l + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a1 = aZ | a0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a1)
	ak = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak))))
	al = l + ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a4 = a2 | a3
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a4)
	am = 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	an = l + am
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a7 = a5 | a6
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a7)
	D = 4
	ao = ah - D
	if ao != t {
		ah = ao
		B = B + D
		C = C + D
		goto H
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = aQ
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aS
	goto A
B:
	o = T
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + j
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(p+U)))
	V = 16
	bm = *(*int64)(unsafe.Add(a, uint32(p+V)))
	W = 24
	bn = *(*int64)(unsafe.Add(a, uint32(p+W)))
	bo = *(*int64)(unsafe.Add(a, uint32(p)))
	k = o + i
	bp = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo | bp
	X = k + W
	bq = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bq | bn
	Y = k + V
	br = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = br | bm
	Z = k + U
	bs = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bs | bl
	z = o + 32
	if z < e&-32 {
		o = z
		goto I
	}
	q = z
	goto C
D:
	r = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int64)(unsafe.Add(a, uint32(r+j)))
	aa = r + i
	bu = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bt | bu
	A = r + 8
	if A < S {
		r = A
		goto J
	}
	h = A
	goto E
F:
	s = h
	ac = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	ad = s + i
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aV = aT | aU
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aV)
	ae = 1
	af = s + ae
	ag = ac - ae
	if ag != 0 {
		s = af
		ac = ag
		goto K
	}
	t = af
	goto G
u:
	m.StepsLeft = b - 1
	Fn5041(m, E, 25358783, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		F = E
		G = g
		H = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9711(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, w, au, av, aw, c, d, J, ax, ay, az int32
	var aA, aB, aC, aD, n, aE, aF, x, K, f, aG, aH, aI, L, aJ, aK int32
	var y, aL, g, aM, N, aN, aO, O, P, e, Q, aP, aQ, i, R, aR int32
	var aS, j, S, T, o, p, U, V, W, k, X, Y, Z, z, q, r int32
	var aa, A, h, ab, s, ac, aT, ad, aU, aV, ae, af, ag, t, ah, B int32
	var C, l, aW, u, aX, aY, ai, aZ, aj, a0, a1, ak, a2, al, a3, a4 int32
	var am, a5, an, a6, a7, D, ao, a8, E, a9, ba, bb, F, G, H, bc int32
	var bd, be, bf, bg, bh, I, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	v = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	c = l0
	d = l1
	J = v
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	n = v
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	K = v
	f = J
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
k:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(n == L) != 0 {
		goto l
	}
	y = d
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
o:
	g = y
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	E = c
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = au
	d = aw
	J = av
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = H
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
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
	n = aD
	goto g
h:
	aF = m.G0
	x = aF - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	K = base.B2i32(d == 0)
	f = x
	goto i
j:
	if K != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&31 == 5 {
		g = d
		goto p
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn7627(m, d, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		F = c
		G = d
		H = 0
		goto a
	}
	y = aJ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	goto o
q:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aN = m.G1
	if aN == N {
		F = c
		G = g
		H = N
		goto a
	}
	goto r
s:
	O = 12
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	e = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P != e {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
		a8 = *(*int32)(unsafe.Add(a, _consts[8]))
		E = a8
		goto t
	}
	Q = c + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aP&32 != 0 {
		goto x
	}
	i = Q
y:
	R = g + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aR&32 != 0 {
		goto z
	}
	j = R
A:
	S = e & -8
	T = 0
	if 32 <= e {
		goto B
	}
	q = T
C:
	if q < S {
		goto D
	}
	h = q
E:
	if e <= h {
		goto c
	}
	ab = (e - h) & 3
	if ab != 0 {
		goto F
	}
	t = h
G:
	if 4294967292 < uint32(h-e) {
		goto c
	}
	ah = e
	B = i
	C = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + B
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = t + C
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aY)
	ai = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+ai))))
	aj = l + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a1 = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a1)
	ak = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak))))
	al = l + ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a4 = a2 ^ a3
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a4)
	am = 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	an = l + am
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a7 = a5 ^ a6
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a7)
	D = 4
	ao = ah - D
	if ao != t {
		ah = ao
		B = B + D
		C = C + D
		goto H
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = aQ
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aS
	goto A
B:
	o = T
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + j
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(p+U)))
	V = 16
	bm = *(*int64)(unsafe.Add(a, uint32(p+V)))
	W = 24
	bn = *(*int64)(unsafe.Add(a, uint32(p+W)))
	bo = *(*int64)(unsafe.Add(a, uint32(p)))
	k = o + i
	bp = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo ^ bp
	X = k + W
	bq = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bq ^ bn
	Y = k + V
	br = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = br ^ bm
	Z = k + U
	bs = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bs ^ bl
	z = o + 32
	if z < e&-32 {
		o = z
		goto I
	}
	q = z
	goto C
D:
	r = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int64)(unsafe.Add(a, uint32(r+j)))
	aa = r + i
	bu = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bt ^ bu
	A = r + 8
	if A < S {
		r = A
		goto J
	}
	h = A
	goto E
F:
	s = h
	ac = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	ad = s + i
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aV)
	ae = 1
	af = s + ae
	ag = ac - ae
	if ag != 0 {
		s = af
		ac = ag
		goto K
	}
	t = af
	goto G
u:
	m.StepsLeft = b - 1
	Fn5041(m, E, 25358783, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		F = E
		G = g
		H = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9909(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bT, bU, bV, bW, bX, e, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, c, aQ, aR, aS, S, H, T, aq, I, J, K, L, ca int32
	var cb, cc, cd, ce, cf, cg, p, ch, ci, aT, aU, aV, aW, cj, aX, aY int32
	var ar, N, j, ck, aZ, U, cl, cm, cn, co, cp, V, cq, cr, cs, ct int32
	var f, a0, as, O, cu, cv, cw, cx, cy, cz, cA, W, cB, X, cC, cD int32
	var a1, Y, Z, cE, a2, cF, cG, k, cH, aa, cI, cJ, a3, ab, ac, cK int32
	var cL, a4, cM, a5, cN, cO, a6, a7, a8, a9, ba, cP, bb, bc, bd, be int32
	var cQ, cR, at, cS, cT, cU, au, av, aw, ax, ay, cV, cW, cX, cY, cZ int32
	var c0, ad, c1, c2, c3, bf, c4, l, c5, bg, P, ae, c6, bh, az, c7 int32
	var bi, bj, af, c8, bk, c9, da, db, dc, dd, de, df, h, dg, dh, di int32
	var dj, dk, dl, dm, aA, dn, bl, do, bm, dp, ag, dq, ah, dr, ds, bn int32
	var bo, bp, ai, dt, bq, du, dv, aj, aB, dw, br, dx, dy, Q, dz, dA int32
	var aC, dB, bs, dC, dD, bt, bu, dE, dF, dG, dH, dI, bv, dJ, dK, dL int32
	var dM, dN, bw, bx, dO, n, dP, by, dQ, aD, bz, dR, aE, ak, aF, aG int32
	var dS, bA, dT, bB, aH, bC, dU, dV, bD, bE, q, t, u, al, i, r int32
	var bF, am, dW, an, dX, dY, dZ, d0, bG, bH, d1, R, o, s, d2, d3 int32
	var bI, d4, d5, ao, d6, d7, d8, aI, d9, ap, ea, eb, ec, bJ, aJ, ed int32
	var aK, aL, aM, ee, bK, aN, bL, bM, bN, bO, bP, bQ, ef, eg, bR, eh int32
	var bS, aO, aP, ei, ej, ek, v, w, x, y, z, A, B, C, D, E int32
	var F, G, el, em, en, eo, ep, eq, g, er, es, et int32
	d = 0
	bT = m.G1
	if bT == 2 {
		goto l
	}
	c = l0
	aQ = d
	aR = d
	aS = d
	S = d
	H = d
	T = d
	aq = d
	I = d
	J = d
	K = d
	L = d
m:
	ca = m.G1
	if ca == 2 {
		goto n
	}
	p = d
o:
	ch = m.G1
	if ch == 0 {
		goto p
	}
	ar = aQ
	N = aR
	j = aS
q:
	ck = m.G1
	aZ = 0
	if base.B2i32(ck == aZ)|base.B2i32(p == aZ) != 0 {
		goto r
	}
	l = aq
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	af = ar
u:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	n = T
w:
	dP = m.G1
	if dP == 0 {
		goto x
	}
	ak = af
	aF = N
	aG = S
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	bD = aF
	bE = aG
	q = I
	t = J
	u = K
A:
	al = ak
	i = bD
	r = bE
	bF = H
	am = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto C
	}
	R = al
	o = bF
	s = am
D:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
F:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	ao = R
H:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
	aI = ao
J:
	d9 = m.G1
	if d9 == 0 {
		aJ = aI
		goto K
	}
	ap = aI
L:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(p == 4) != 0 {
		goto M
	}
	bJ = ap
N:
	aJ = bJ
K:
	ed = m.G1
	if ed == 0 {
		goto O
	}
	aK = aJ
	aL = o
	aM = s
f:
	ee = m.G1
	if ee == 0 {
		goto P
	}
	bK = aK
	aN = i
	bL = r
	bM = aL
	bN = q
	bO = t
	bP = u
	bQ = aM
Q:
	ef = m.G1
	if ef == 0 {
		goto R
	}
	aO = c
	aP = bL
S:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(p == 5) != 0 {
		goto T
	}
U:
	ek = m.G1
	if ek == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 48
	bX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bY
	aQ = b8
	aR = b9
	aS = bZ
	S = b0
	H = b1
	T = b2
	aq = b3
	I = b4
	J = b5
	K = b6
	L = b7
	goto m
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = G
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = F
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 48
	m.StepsLeft = b
	return 0
n:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	p = cg
	goto o
p:
	ci = m.G0
	aT = ci - 32
	m.G0 = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&1040384 != 0 {
		goto W
	}
	aW = c + 16
	cj = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = aW
	aY = cj
X:
	ar = aX
	N = aY
	j = aT
	goto q
W:
	aV = int32(uint32(aU) >> 13)
	aX = aV
	aY = aV & 127
	goto X
r:
	U = 0
	cl = m.G1
	if cl == 2 {
		goto Y
	}
	f = N
	a0 = U
	as = U
	O = U
Z:
	cu = m.G1
	if cu == 2 {
		goto aa
	}
	W = U
ab:
	cB = m.G1
	if cB != 0 {
		goto ac
	}
	X = base.B2i32(f < 0)
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	Y = X
	Z = as
af:
	cE = m.G1
	a2 = 0
	if base.B2i32(cE == a2)|base.B2i32(W == a2) != 0 {
		goto ag
	}
	k = Y
ah:
	cH = m.G1
	if cH == 0 {
		goto ai
	}
	aa = Z
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	ab = aa
	ac = O
al:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(W == 1) != 0 {
		goto am
	}
	a5 = f
an:
	cN = m.G1
	if cN == 0 {
		goto ao
	}
	a7 = a5
ap:
	a8 = a7
	a9 = ab
	ba = ac
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	bb = a8
	bc = k
	bd = a9
	be = ba
as:
	cQ = m.G1
	if cQ == 0 {
		goto at
	}
	at = bb
au:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(W == 2) != 0 {
		goto av
	}
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c4 = m.G1
	if c4 == 1 {
		v = c
		w = ar
		x = N
		y = S
		z = H
		A = T
		B = aq
		C = I
		D = J
		E = K
		F = L
		G = 0
		goto a
	}
	l = bf
	goto s
Y:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	cr = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f = cq
	a0 = ct
	as = cr
	O = cs
	goto Z
d:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ay
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = au
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ax
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	bf = 0
	goto g
aa:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	W = cA
	goto ab
ac:
	X = a0
	goto ad
ae:
	if X != 0 {
		bb = f
		bc = X
		bd = as
		be = O
		goto as
	}
	cD = *(*int32)(unsafe.Add(a, _consts[50]))
	if 4 < uint32(f) {
		goto h
	}
	if uint32(f) <= 2 {
		goto h
	}
	a1 = f<<3 + 20
ay:
	Y = cD
	Z = a1
	goto af
h:
	a1 = 40
	goto ay
ag:
	m.StepsLeft = b - 1
	cF = Fn5607(m, Y, 8, Z)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		au = f
		av = Y
		aw = Z
		ax = O
		ay = 0
		goto d
	}
	k = cF
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 2
	aa = base.B2i32(uint32(f) < 5)
	goto aj
ak:
	if aa != 0 {
		a8 = f
		a9 = aa
		ba = O
		goto aq
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if cJ&16777216 != 0 {
		goto az
	}
	a3 = 27749792
aA:
	ab = k + 16
	ac = a3
	goto al
az:
	a3 = 27749680
	goto aA
am:
	m.StepsLeft = b - 1
	cL = Fn9372(m, ab, ac, f)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cM = m.G1
	if cM == a4 {
		au = f
		av = k
		aw = ab
		ax = ac
		ay = a4
		goto d
	}
	a5 = cL
	goto an
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = cO | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	a7 = a6
	goto ap
ar:
	bf = k
	goto g
at:
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	at = cR
	goto au
av:
	m.StepsLeft = b - 1
	Fn5041(m, at, 25356727, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		au = at
		av = bc
		aw = bd
		ax = be
		ay = 2
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	P = c + 4
b:
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if ae == 0 {
		goto aB
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if c6&8220 != 0 {
		goto aC
	}
	bi = ae
aD:
	bj = bi
aE:
	af = bj
	goto u
i:
	switch c {
	case 0:
		P = 28506244
		goto b
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if c&1 != 0 {
		goto aH
	}
	bg = 28507740
aI:
	P = bg
	goto b
aG:
	P = 28506240
	goto b
aF:
	P = 28506236
	goto b
aH:
	bg = 28506172
	goto aI
aB:
	bj = 0
	goto aE
aC:
	bh = ae
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if c7&8220 != 0 {
		bh = az
		goto aJ
	}
	bi = az
	goto aD
v:
	bk = 0
	c9 = m.G1
	if c9 == 2 {
		goto aK
	}
	h = af
aL:
	dg = m.G1
	if dg == 2 {
		goto aM
	}
	aA = bk
aN:
	dn = m.G1
	if dn != 0 {
		goto aO
	}
	bl = base.B2i32(h == 0)
aP:
	do = m.G1
	if do == 0 {
		goto aQ
	}
aR:
	dw = m.G1
	br = 0
	if base.B2i32(dw == br)|base.B2i32(aA == br) != 0 {
		goto aS
	}
aT:
	dy = m.G1
	if dy == 0 {
		goto aU
	}
	Q = h
c:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	aC = Q
aW:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aA == 1) != 0 {
		goto aX
	}
aY:
	dD = m.G1
	if dD == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = 1
	dO = m.G1
	if dO == bx {
		v = c
		w = af
		x = N
		y = S
		z = H
		A = T
		B = l
		C = I
		D = J
		E = K
		F = L
		G = bx
		goto a
	}
	n = bw
	goto w
aK:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	h = df
	goto aL
k:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bu
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bv
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bt
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + bv
	bw = 0
	goto j
aM:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aA = dm
	goto aN
aO:
	bl = bk
	goto aP
aQ:
	if bl != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if bm&31 != 2 {
		goto e
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h+94))))
	if dp&32 == 0 {
		goto a0
	}
	bn = h
	bo = bm
a1:
	if bo&65536 != 0 {
		goto a2
	}
	bp = 96
a3:
	ai = *(*int32)(unsafe.Add(a, uint32(bp+bn)))
	dt = base.B2i32(ai == 2)
	if ai == 2 {
		Q = dt
		goto c
	}
	bq = ai + 20
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if du&1 == 0 {
		goto a4
	}
	aj = bq
a5:
	if aj == 0 {
		Q = aj
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aB == 2 {
		Q = aB
		goto c
	}
	bw = aB
	goto j
e:
	goto aR
a0:
	ag = h
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dq&8223 != 8194 {
		Q = ag
		goto c
	}
	m.StepsLeft = b - 1
	ah = Fn7583(m, ag)
	a = m.M
	b = m.StepsLeft
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ah+94))))
	if dr&32 == 0 {
		ag = ah
		goto a6
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	bn = ah
	bo = ds
	goto a1
a2:
	bp = 104
	goto a3
a4:
	dv = *(*int32)(unsafe.Add(a, uint32(bq)))
	aj = dv
	goto a5
aS:
	m.StepsLeft = b - 1
	Fn5044(m, h, 2)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		bt = h
		bu = 0
		goto k
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dA = *(*int32)(unsafe.Add(a, _consts[26]))
	aC = dA
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5041(m, aC, 25185877, 0)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dC = m.G1
	if dC == bs {
		bt = aC
		bu = bs
		goto k
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&1040384 != 0 {
		goto a7
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = dQ
a8:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if bz&8192 != 0 {
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aE = dR
ba:
	ak = base.B2i32(aD != aE)
	aF = aE
	aG = aD
	goto y
a7:
	aD = int32(uint32(by)>>13) & 127
	goto a8
a9:
	aE = int32(uint32(bz)>>15) & 127
	goto ba
z:
	if ak != 0 {
		bK = ak
		aN = aF
		bL = aG
		bM = H
		bN = I
		bO = J
		bP = K
		bQ = L
		goto Q
	}
	bA = 0
	dT = m.G0
	bB = 16
	aH = dT - bB
	m.G0 = aH
	m.StepsLeft = b - 1
	bC = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bC
	dU = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dV = Fn10786(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bB
	bD = 0
	bE = bA
	q = c + 16
	t = base.B2i32(dV != bA)
	u = c + 20
	goto A
C:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&1040384 == 0 {
		goto bb
	}
	if uint32(int32(uint32(an)>>13)&127) <= uint32(i) {
		aK = al
		aL = an
		aM = am
		goto f
	}
	m.StepsLeft = b - 1
	d0 = Fn3999(m, n, i)
	a = m.M
	b = m.StepsLeft
	bG = d0
	bH = q
bc:
	d1 = *(*int32)(unsafe.Add(a, uint32(bH+r)))
	R = d1
	o = bG
	s = base.B2i32(t == 0)
	goto D
bb:
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if dX <= i {
		aK = al
		aL = an
		aM = am
		goto f
	}
	m.StepsLeft = b - 1
	dY = Fn3999(m, n, i)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	bG = dY
	bH = dZ
	goto bc
E:
	if s != 0 {
		ap = R
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	goto F
G:
	bI = 2
	m.StepsLeft = b - 1
	d4 = Fn11040(m, bI, j)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		v = c
		w = R
		x = i
		y = r
		z = o
		A = n
		B = l
		C = q
		D = t
		E = u
		F = s
		G = bI
		goto a
	}
	ao = d4
	goto H
I:
	m.StepsLeft = b - 1
	d7 = Fn6005(m, l, ao)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		v = c
		w = ao
		x = i
		y = r
		z = o
		A = n
		B = l
		C = q
		D = t
		E = u
		F = s
		G = 3
		goto a
	}
	aI = d7
	goto J
M:
	m.StepsLeft = b - 1
	eb = Fn5995(m, l, o, ap)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		v = c
		w = ap
		x = i
		y = r
		z = o
		A = n
		B = l
		C = q
		D = t
		E = u
		F = s
		G = 4
		goto a
	}
	bJ = eb
	goto N
O:
	al = aJ
	i = i + 1
	r = r + 4
	bF = o
	am = s
	goto B
P:
	m.G0 = j + 32
	m.StepsLeft = b
	return l
R:
	eg = *(*int32)(unsafe.Add(a, _consts[26]))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR&1040384 != 0 {
		goto bd
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bS = eh
be:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aN
	aO = j + 16
	aP = eg
	goto S
bd:
	bS = int32(uint32(bR)>>13) & 127
	goto be
T:
	m.StepsLeft = b - 1
	Fn5041(m, aP, 25355216, aO)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		v = aO
		w = bK
		x = aN
		y = aP
		z = bM
		A = n
		B = l
		C = bN
		D = bO
		E = bP
		F = bQ
		G = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10268(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = 27870416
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
	Fn5081(m, R, v)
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
	Fn5082(m, p, ak)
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
	a0 = base.B2i32(B == 27866560)
	if B == 27866560 {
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
	Fn5081(m, f, 27866560)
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
	if aa == 27866560 {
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
	Fn5081(m, C, 27866560)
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
	cu = *(*int32)(unsafe.Add(a, _consts[73]))
	ab = cu
	goto G
H:
	m.StepsLeft = b - 1
	Fn5041(m, ab, 25221554, 0)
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
	Fn5082(m, ac, 25221525)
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
	cC = *(*int32)(unsafe.Add(a, _consts[73]))
	ad = cC
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5041(m, ad, 25221632, 0)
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
	cH = *(*int32)(unsafe.Add(a, _consts[73]))
	af = cH
	goto V
W:
	m.StepsLeft = b - 1
	Fn5041(m, af, 25221592, 0)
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
	Fn5082(m, ag, 25221525)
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
	cP = *(*int32)(unsafe.Add(a, _consts[73]))
	aG = cP
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5041(m, aG, 25221672, 0)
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
func Fn10329(m *base.Module, l0 int32) int32 {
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
	bD = Fn7630(m, h, 5, 25250458, 3377)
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
	cc = Fn4566(m, v)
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
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	if cf <= av {
		H = 0
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av<<4)+uint32(_consts[6])))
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
	J = 25327039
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
	cy = Fn10338(m, x)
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
func Fn10461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bt, bu, bv, bw, bx, f, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, L, D, x, ag, aC, aD, ah, aE, y, z, bI, bJ, bK, bL, bM int32
	var bN, bO, h, bP, bQ, aF, bR, ai, d, v, bS, bT, N, bU, O, bV int32
	var aG, E, bW, bX, bY, bZ, b0, P, b1, b2, b3, b4, Q, aH, aI, aJ int32
	var b5, b6, b7, b8, b9, ca, cb, aK, cc, cd, aj, aL, aM, aN, aO, aP int32
	var ce, R, cf, aQ, S, aR, T, cg, aS, ch, aT, aU, aV, aW, aX, ci int32
	var ak, al, cj, aY, am, ck, cl, cm, cn, co, cp, cq, cr, U, cs, ct int32
	var cu, cv, aZ, cw, cx, F, A, cy, cz, a0, cA, an, cB, V, cC, cD int32
	var W, G, cE, cF, cG, X, cH, ao, H, cI, cJ, j, cK, a1, cL, cM int32
	var ap, cN, a2, cO, aq, cP, k, Y, cQ, e, cR, cS, Z, cT, aa, cU int32
	var a3, ab, cV, ar, B, a4, a5, a6, a7, as, a8, a9, ba, at, bb, bc int32
	var cW, I, au, av, i, l, w, cX, ac, cY, cZ, c0, c1, c2, ad, c3 int32
	var c4, c5, c6, ae, aw, bd, be, c7, c8, c9, da, db, dc, dd, bf, de int32
	var df, dg, ax, ay, dh, bg, di, dj, bh, dk, dl, dm, dn, do, dp, dq int32
	var af, dr, ds, dt, bi, du, c, dv, bj, dw, dx, C, dy, bk, az, aA int32
	var dz, dA, dB, J, dC, dD, dE, dF, dG, dH, dI, bl, dJ, bm, bn, aB int32
	var bo, bp, bq, br, dK, dL, dM, bs, K, dN, n, o, p, q, r, s int32
	var t, dO, dP, dQ, dR, dS, dT, g, dU, dV, dW int32
	var dX int64
	u = 0
	bt = m.G1
	if bt == 2 {
		goto n
	}
	L = l0
	D = l1
	x = l2
	ag = l3
	aC = u
	aD = u
	ah = u
	aE = u
	y = u
	z = u
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	h = u
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	ai = aC
	d = aD
	v = aE
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	N = ai
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	O = N
w:
	bV = m.G1
	aG = 0
	if base.B2i32(bV == aG)|base.B2i32(h == aG) != 0 {
		goto x
	}
y:
	aZ = O
z:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	F = aZ
	A = ah
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	an = D
D:
	cB = m.G1
	if cB != 0 {
		goto E
	}
	V = base.B2i32(an == 0)
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	W = V
	G = F
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	X = W
J:
	cH = m.G1
	if cH == 0 {
		goto K
	}
L:
	ao = X
	H = G
f:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	k = ao
	Y = x
N:
	cQ = m.G1
	if cQ == 0 {
		goto O
	}
	av = Y
	i = A
	l = y
	w = z
P:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	c = av
R:
	dv = m.G1
	if dv == 0 {
		goto S
	}
	aA = H
T:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
V:
	dB = m.G1
	if dB != 0 {
		goto W
	}
	J = base.B2i32(c == 0)
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
Z:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 5) != 0 {
		goto aa
	}
b:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
	bl = c
ac:
	dJ = m.G1
	if dJ == 0 {
		goto ad
	}
	bn = bl
ae:
	aB = bn
	bo = J
	bp = i
	bq = l
	br = w
af:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	dM = m.G1
	if dM != 0 {
		goto ai
	}
	bs = 0
aj:
	K = bs
c:
	dN = m.G1
	if dN == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 40
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = by
	D = bH
	x = bz
	ag = bA
	aC = bB
	aD = bC
	ah = bD
	aE = bE
	y = bF
	z = bG
	goto o
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = t
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 40
	m.StepsLeft = b
	return 0
p:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	h = bO
	goto q
r:
	bQ = m.G0
	aF = bQ - 16
	m.G0 = aF
	bR = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ai = bR
	d = aF
	v = -1
	goto s
t:
	if ai != 0 {
		K = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bT = *(*int32)(unsafe.Add(a, _consts[22]))
	N = bT
	goto u
v:
	if N != 0 {
		aZ = N
		goto z
	}
	O = d + 8
	goto w
x:
	E = 0
	bW = m.G1
	if bW == 2 {
		goto al
	}
	Q = O
	aH = E
	aI = E
	aJ = E
am:
	b5 = m.G1
	if b5 == 2 {
		goto an
	}
	aK = E
ao:
	cc = m.G1
	if cc == 0 {
		goto ap
	}
	aQ = E
	S = aH
	aR = aI
	T = aJ
aq:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
	al = aR
as:
	cj = m.G1
	aY = 0
	if base.B2i32(cj == aY)|base.B2i32(aK == aY) != 0 {
		goto at
	}
g:
	cl = m.G1
	if cl == 0 {
		goto au
	}
h:
	cv = m.G1
	if cv == 1 {
		n = D
		o = x
		p = O
		q = ah
		r = y
		s = z
		t = 0
		goto a
	}
	goto y
al:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = b1
	aH = b4
	aI = b2
	aJ = b3
	goto am
av:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = am
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	goto h
an:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aK = cb
	goto ao
ap:
	cd = m.G0
	aj = cd - 16
	m.G0 = aj
	aL = *(*int32)(unsafe.Add(a, _consts[36]))
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	if aM != 0 {
		R = aM
		goto i
	}
	m.StepsLeft = b - 1
	aN = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aN
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if aP == aO {
		R = aO
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	R = ce
i:
	cf = *(*int32)(unsafe.Add(a, uint32(aL+44)))
	aQ = base.B2i32(R != cf)
	S = aj
	aR = R
	T = aL
	goto aq
ar:
	if aQ == 0 {
		goto aw
	}
	aU = *(*int32)(unsafe.Add(a, _consts[22]))
	if aU != 0 {
		ak = aU
		goto j
	}
	m.StepsLeft = b - 1
	aV = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aV
	aW = 0
	aX = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if aX == aW {
		ak = aW
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	ak = ci
j:
	al = ak
	goto as
aw:
	aS = T + 48
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = ch + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT
	goto g
at:
	am = 0
	m.StepsLeft = b - 1
	Fn11442(m, al, T, am, am, Q)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto av
	}
	goto g
au:
	m.G0 = S + 16
	goto h
A:
	cx = *(*int32)(unsafe.Add(a, _consts[74]))
	F = cx
	A = d + 12
	goto B
C:
	m.StepsLeft = b - 1
	cz = Fn9388(m, F, D, A)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cA = m.G1
	if cA == a0 {
		n = D
		o = x
		p = F
		q = A
		r = y
		s = z
		t = a0
		goto a
	}
	an = cz
	goto D
E:
	V = an
	goto F
G:
	if V != 0 {
		ao = V
		H = F
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = cD
	G = d + 12
	goto H
I:
	m.StepsLeft = b - 1
	cF = Fn9388(m, W, x, G)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = W
		o = x
		p = G
		q = A
		r = y
		s = z
		t = 2
		goto a
	}
	X = cF
	goto J
K:
	if X != 0 {
		ao = X
		H = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto L
M:
	cJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if cJ == 0 {
		goto ax
	}
ay:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq == 0 {
		K = v
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	k = aq
	Y = cP
	goto N
ax:
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	cK = *(*int32)(unsafe.Add(a, uint32(j+184)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if cK != a1 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j+188)))
	cM = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if cL != cM {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10057(m, j, a1)
	a = m.M
	b = m.StepsLeft
k:
	ap = j + 48
	cN = *(*int32)(unsafe.Add(a, uint32(ap)))
	a2 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a2
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a2
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cO == 0 {
		goto az
	}
aA:
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto aA
O:
	if Y != 0 {
		aB = Y
		bo = H
		bp = A
		bq = y
		br = z
		goto af
	}
	e = *(*int32)(unsafe.Add(a, uint32(k+8)))
	cR = base.B2i32(e == 0)
	if e == 0 {
		K = v
		goto c
	}
	if e&3 == 0 {
		B = e
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cS == 0 {
		goto aB
	}
	Z = e + 1
	if Z&3 == 0 {
		B = Z
		goto d
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cT == 0 {
		I = Z
		goto e
	}
	aa = e + 2
	if aa&3 == 0 {
		B = aa
		goto d
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cU == 0 {
		I = aa
		goto e
	}
	a3 = 3
	ab = e + a3
	if ab&a3 == 0 {
		B = ab
		goto d
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cV == 0 {
		I = ab
		goto e
	}
	ar = e + 4
	if ar&3 != 0 {
		I = ar
		goto e
	}
	B = ar
d:
	a4 = B - 5
	a5 = B - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 4
	a7 = a4 + a6
	as = a5 + a6
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	a9 = -2139062144
	if (16843008-a8|a8)&a9 == a9 {
		a4 = a7
		a5 = as
		goto aC
	}
	ba = a7
	at = as
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 1
	bc = ba + bb
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cW != 0 {
		ba = bc
		at = at + bb
		goto aD
	}
	I = bc
e:
	au = I - e
aE:
	av = cR
	i = au
	l = au + 10
	w = e
	goto P
aB:
	au = 0
	goto aE
Q:
	ac = 0
	cY = m.G1
	if cY == 2 {
		goto aF
	}
	ae = ac
	aw = l
	bd = ac
	be = ac
aG:
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	bf = ac
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	ax = bd
	ay = be
aK:
	dh = m.G1
	bg = 0
	if base.B2i32(dh == bg)|base.B2i32(bf == bg) != 0 {
		goto aL
	}
	bh = ae
aM:
	dk = m.G1
	if dk == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	du = m.G1
	if du == 1 {
		n = k
		o = av
		p = H
		q = i
		r = l
		s = w
		t = 3
		goto a
	}
	c = bi
	goto R
aF:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = c3
	aw = c4
	bd = c6
	be = c5
	goto aG
aO:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ax
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	bi = 0
	goto l
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bf = dd
	goto aI
aJ:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	dg = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	ax = df
	ay = dg
	goto aK
aL:
	m.StepsLeft = b - 1
	di = Fn9478(m, ax, ae, aw, ay)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aO
	}
	bh = di
	goto aM
aN:
	bi = bh
	goto l
S:
	bj = c + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dw&32 != 0 {
		goto aP
	}
	C = bj
aQ:
	dy = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(C)+8)) = uint16(dy)
	dX = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(C))) = dX
	if i == 0 {
		az = C
		goto m
	}
	if i == 0 {
		az = C
		goto m
	}
	bk = C + 10
	base.MemoryCopy(m, bk, w, i)
	az = bk
m:
	aA = az
	goto T
aP:
	dx = *(*int32)(unsafe.Add(a, uint32(bj)))
	C = dx
	goto aQ
U:
	m.StepsLeft = b - 1
	Fn9519(m, c, l)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		n = k
		o = c
		p = aA
		q = i
		r = l
		s = w
		t = 4
		goto a
	}
	goto V
W:
	J = aA
	goto X
Y:
	if J != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dD&8 != 0 {
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10565(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		n = k
		o = c
		p = J
		q = i
		r = l
		s = w
		t = 5
		goto a
	}
	goto b
ab:
	m.StepsLeft = b - 1
	dH = Fn7227(m, c)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		n = k
		o = c
		p = J
		q = i
		r = l
		s = w
		t = 6
		goto a
	}
	bl = dH
	goto ac
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		K = v
		goto c
	}
	bn = bm
	goto ae
ag:
	m.StepsLeft = b - 1
	Fn10460(m, L, aB, ag)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		n = k
		o = aB
		p = bo
		q = bp
		r = bq
		s = br
		t = 7
		goto a
	}
	goto ah
ai:
	bs = v
	goto aj
ak:
	m.G0 = d + 16
	m.StepsLeft = b
	return K
}
func Fn10510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ba, bb, bc, bd, be, v, bf, bg, bh, bi, bj, c, T, ao, ap int32
	var w, bk, bl, bm, bn, bo, bp, bq, d, br, aq, U, G, x, n, bs int32
	var ar, as, bt, at, au, V, y, p, bu, H, W, X, bv, av, bw, bx int32
	var aw, by, ax, bz, I, f, J, bA, Y, bB, bC, bD, bE, bF, ay, bG int32
	var bH, K, az, bI, bJ, bK, bL, bM, bN, bO, aA, bP, aB, q, aC, bQ int32
	var bR, bS, aD, bT, bU, Z, bV, aE, bW, bX, bY, bZ, b0, b1, b2, aF int32
	var b3, b4, b5, aG, aH, b6, aa, b7, L, b8, b9, ca, cb, cc, ab, cd int32
	var ce, cf, N, ac, aI, cg, ch, ci, cj, ck, cl, cm, aJ, cn, co, ad int32
	var cp, aK, aL, cq, cr, aM, cs, ct, cu, cv, cw, cx, cy, ae, cz, cA int32
	var cB, aN, cC, g, cD, cE, O, cF, aO, cG, cH, cI, cJ, cK, aP, cL int32
	var cM, z, aQ, cN, cO, cP, cQ, cR, cS, cT, aR, cU, cV, af, cW, aS int32
	var cX, cY, aT, cZ, c0, c1, c2, c3, c4, c5, aU, c6, c7, c8, aV, c9 int32
	var o, da, db, dc, dd, e, de, df, dg, dh, di, dj, s, A, B, C int32
	var dk, dl, dm, aW, ag, ah, ai, dn, do, P, dp, dq, dr, D, r, t int32
	var u, ds, dt, du, Q, dv, dw, dx, dy, dz, dA, dB, dC, aj, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, aX, dL, dM, dN, dO, dP, dQ, dR, aY, dS int32
	var dT, dU, dV, dW, dX, dY, aZ, ak, al, am, dZ, d0, R, d1, d2, d3 int32
	var a0, a1, a2, a3, d4, a4, d5, d6, d7, d8, d9, a5, ea, eb, an, S int32
	var ec, ed, ee, ef, eg, eh, ei, a6, ej, ek, a7, el, a8, em, en, eo int32
	var ep, eq, er, es, et, a9, eu, ev, ew, ex, ey, h, i, j, k, l int32
	var ez, eA, eB, eC, eD, eE, E, eF, eG, eH int32
	F = 0
	ba = m.G1
	if ba == 2 {
		goto h
	}
	c = l0
	T = l1
	ao = F
	ap = F
	w = F
i:
	bk = m.G1
	if bk == 2 {
		goto j
	}
	d = F
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	G = T
	x = ao
	n = ap
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	V = G
	y = x
	p = w
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	X = V
q:
	bv = m.G1
	av = 0
	if base.B2i32(bv == av)|base.B2i32(d == av) != 0 {
		goto r
	}
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	aw = X
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	f = aw
	J = y
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	aa = J
y:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	g = p
A:
	cD = m.G1
	if cD == 0 {
		goto B
	}
	O = aa
C:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	o = O
E:
	da = m.G1
	if da == 0 {
		goto F
	}
G:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	e = c
I:
	de = m.G1
	if de == 0 {
		goto J
	}
	s = e
	A = f
	B = o
	C = g
b:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	dm = m.G1
	if dm == 0 {
		goto M
	}
	aW = s
	ag = A
	ah = B
	ai = C
N:
	dn = m.G1
	if dn == 0 {
		goto O
	}
	P = aW
P:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	dr = m.G1
	if dr == 0 {
		goto S
	}
	D = P
	r = ag
	t = ah
	u = ai
c:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 7) != 0 {
		goto T
	}
	Q = D
U:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 8) != 0 {
		goto V
	}
W:
	dY = m.G1
	if dY == 0 {
		goto X
	}
	aZ = Q
	ak = r
	al = t
	am = u
Y:
	dZ = m.G1
	if dZ == 0 {
		goto Z
	}
	R = aZ
aa:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 9) != 0 {
		goto ab
	}
ac:
	d3 = m.G1
	if d3 == 0 {
		goto ad
	}
	a0 = R
	a1 = ak
	a2 = al
	a3 = am
ae:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 10) != 0 {
		goto af
	}
ag:
	ey = m.G1
	if ey == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bf
	T = bj
	ao = bg
	ap = bh
	w = bi
	goto i
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = l
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	m.StepsLeft = b
	return 0
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	d = bq
	goto k
l:
	aq = m.G0
	U = aq - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = T
	G = base.B2i32(c == 0)
	x = aq
	n = U
	goto m
n:
	if G != 0 {
		s = c
		A = G
		B = x
		C = w
		goto b
	}
	ar = c & 3
	if ar != 0 {
		s = c
		A = ar
		B = x
		C = w
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = base.B2i32(as&31 != 12)
	if as&31 != 12 {
		s = c
		A = bt
		B = x
		C = w
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = at & -2
	V = au
	y = au
	p = at
	goto o
p:
	H = V
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27869040 {
		aw = H
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if W != 0 {
		H = W
		goto ai
	}
	X = W
	goto q
r:
	m.StepsLeft = b - 1
	Fn5081(m, y, 27869040)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		h = c
		i = X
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
	ax = c + 20
	if p&1 == 0 {
		goto aj
	}
	I = ax
ak:
	if I == 0 {
		aW = c
		ag = I
		ah = y
		ai = p
		goto N
	}
	f = I
	J = n + 28
	goto w
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	I = bz
	goto ak
x:
	Y = 0
	bB = m.G1
	if bB == 2 {
		goto al
	}
	K = J
	az = Y
am:
	bI = m.G1
	if bI == 2 {
		goto an
	}
	aA = Y
ao:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
	q = az
	aC = Y
aq:
	bQ = m.G1
	if bQ == 0 {
		goto ar
	}
as:
	bS = m.G1
	aD = 0
	if base.B2i32(bS == aD)|base.B2i32(aA == aD) != 0 {
		goto at
	}
	Z = q
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
aw:
	aE = Z
ax:
	bW = m.G1
	if bW == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	b6 = m.G1
	if b6 == aH {
		h = c
		i = f
		j = J
		k = p
		l = aH
		goto a
	}
	aa = aG
	goto y
al:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	K = bG
	az = bH
	goto am
az:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = K
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = q
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aG = 0
	goto d
an:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aA = bO
	goto ao
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	q = aB
	aC = base.B2i32(aB == 0)
	goto aq
ar:
	if aC != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if bR&31 == 5 {
		aE = q
		goto ax
	}
e:
	goto as
at:
	m.StepsLeft = b - 1
	bT = Fn7627(m, q, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto az
	}
	Z = bT
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(K))) = Z
	goto aw
ay:
	aG = aE
	goto d
z:
	L = 0
	b8 = m.G1
	if b8 == 2 {
		goto aA
	}
	N = L
	ac = L
	aI = L
aB:
	cg = m.G1
	if cg == 2 {
		goto aC
	}
	aJ = L
aD:
	cn = m.G1
	if cn == 0 {
		goto aE
	}
	ad = aI
aF:
	cp = m.G1
	aK = 0
	if base.B2i32(cp == aK)|base.B2i32(aJ == aK) != 0 {
		goto aG
	}
	aM = N
aH:
	cs = m.G1
	if cs == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cC = m.G1
	if cC == 1 {
		h = c
		i = f
		j = aa
		k = p
		l = 2
		goto a
	}
	g = aN
	goto A
aA:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	N = cd
	ac = ce
	aI = cf
	goto aB
aJ:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aL
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = N
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	aN = 0
	goto f
aC:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aJ = cm
	goto aD
aE:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = co
	goto aF
aG:
	aL = 0
	m.StepsLeft = b - 1
	cq = Fn9509(m, ad, N, ac, aL)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aJ
	}
	aM = cq
	goto aH
aI:
	aN = aM
	goto f
B:
	cE = *(*int32)(unsafe.Add(a, uint32(n)+28))
	O = cE
	goto C
D:
	aO = 0
	cG = m.G1
	if cG == 2 {
		goto aK
	}
	z = O
	aQ = aO
aL:
	cN = m.G1
	if cN == 2 {
		goto aM
	}
	aR = aO
aN:
	cU = m.G1
	if cU == 0 {
		goto aO
	}
	af = aQ
aP:
	cW = m.G1
	aS = 0
	if base.B2i32(cW == aS)|base.B2i32(aR == aS) != 0 {
		goto aQ
	}
	aT = z
aR:
	cZ = m.G1
	if cZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c9 = m.G1
	if c9 == 1 {
		h = c
		i = f
		j = O
		k = g
		l = 3
		goto a
	}
	o = aV
	goto E
aK:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aP)))
	cM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	z = cL
	aQ = cM
	goto aL
aT:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = z
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = af
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	aV = 0
	goto g
aM:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aR = cT
	goto aN
aO:
	m.StepsLeft = b - 1
	cV = Fn7584(m, z)
	a = m.M
	b = m.StepsLeft
	af = cV
	goto aP
aQ:
	m.StepsLeft = b - 1
	cX = Fn9515(m, af, z)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aT
	}
	aT = cX
	goto aR
aS:
	aV = aT
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 262145
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	goto G
H:
	m.StepsLeft = b - 1
	dc = Fn10509(m, 5, n, c)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		h = c
		i = f
		j = o
		k = g
		l = 4
		goto a
	}
	e = dc
	goto I
J:
	df = *(*int32)(unsafe.Add(a, _consts[77]))
	if df == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, _consts[78]))
	if dg == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, _consts[79]))
	if dh == e {
		D = e
		r = f
		t = o
		u = g
		goto c
	}
	di = *(*int32)(unsafe.Add(a, _consts[80]))
	if di == e {
		aZ = e
		ak = f
		al = o
		am = g
		goto Y
	}
	dj = *(*int32)(unsafe.Add(a, _consts[81]))
	if dj != e {
		a0 = e
		a1 = f
		a2 = o
		a3 = g
		goto ae
	}
	m.G0 = n + 32
	m.StepsLeft = b
	return g
K:
	m.StepsLeft = b - 1
	Fn5082(m, s, 25172602)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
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
	do = *(*int32)(unsafe.Add(a, _consts[26]))
	P = do
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5041(m, P, 25215169, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		h = P
		i = ag
		j = ah
		k = ai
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
	dt = Fn10476(m, r)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = D
		i = r
		j = t
		k = u
		l = 7
		goto a
	}
	Q = dt
	goto U
V:
	dw = m.G1
	if dw == 2 {
		goto aU
	}
	aj = Q
aV:
	dD = m.G1
	dE = m.G1
	if dE == 2 {
		goto aW
	}
	aX = 0
aX:
	if base.B2i32(dD == 0)|base.B2i32(aX == 0) != 0 {
		goto aY
	}
aZ:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
a1:
	dX = m.G1
	if dX == 1 {
		h = Q
		i = r
		j = t
		k = u
		l = 8
		goto a
	}
	goto W
aU:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aj = dC
	goto aV
a2:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + aY
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aj
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + aY
	goto a1
aW:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aX = dK
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5239(m, aj, 6, 10)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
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
	d0 = *(*int32)(unsafe.Add(a, _consts[8]))
	R = d0
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5041(m, R, 25292289, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		h = R
		i = ak
		j = al
		k = am
		l = 9
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	a4 = 0
	d5 = m.G1
	if d5 == 2 {
		goto a3
	}
	an = 25176466
	S = a4
a4:
	ec = m.G1
	if ec == 2 {
		goto a5
	}
	a6 = a4
a6:
	ej = m.G1
	if ej == 0 {
		goto a7
	}
a8:
	el = m.G1
	a8 = 0
	if base.B2i32(el == a8)|base.B2i32(a6 == a8) != 0 {
		goto a9
	}
ba:
	en = m.G1
	if en == 0 {
		goto bb
	}
bc:
	ex = m.G1
	if ex == 1 {
		h = a0
		i = a1
		j = a2
		k = a3
		l = 10
		goto a
	}
	goto ag
a3:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(a5)))
	eb = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	an = ea
	S = eb
	goto a4
bd:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = an
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = S
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	goto bc
a5:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	a6 = ei
	goto a6
a7:
	ek = m.G0
	a7 = ek - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = S
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5069(m, an, S)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto bd
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10568(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bP = *(*int32)(unsafe.Add(a, _consts[82]))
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
	b9 = Fn7584(m, w)
	a = m.M
	b = m.StepsLeft
	ad = b9
	goto av
aw:
	aH = 1
	m.StepsLeft = b - 1
	cb = Fn9485(m, ad, w, aH)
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
	cr = Fn10564(m, L, z, 4924)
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
	cJ = Fn7584(m, F)
	a = m.M
	b = m.StepsLeft
	af = cJ
	goto aG
aH:
	m.StepsLeft = b - 1
	cL = Fn9515(m, af, F)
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
	cZ = Fn9523(m, t, 25335514, 2)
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
	dm = Fn7627(m, q, 5, 25250458, 3377)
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
	dq = Fn9612(m, ai, Q)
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
	dE = Fn9477(m, t)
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
	Fn8321(m, R)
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
	ev = *(*int32)(unsafe.Add(a, _consts[83]))
	S = ev
	T = be
	goto bh
bi:
	if S == 0 {
		goto bo
	}
	ex = *(*int32)(unsafe.Add(a, _consts[84]))
	if ex == 0 {
		as = S
		goto k
	}
	m.StepsLeft = b - 1
	bf = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bf
	U = bf
	goto bj
bo:
	as = 28490368
	goto k
bk:
	m.StepsLeft = b - 1
	ez = Fn11152(m, U)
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
	eT = Fn9388(m, H, W, I)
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
	Fn5611(m, f, h)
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
func Fn10636(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, b, D, E int32
	var F, G, H, aC, aD, aE, aF, aG, aH, aI, r, aJ, aK, I, J, K int32
	var L, h, e, aL, aM, N, O, P, Q, l, R, d, aN, aO, S, T int32
	var s, aP, U, V, j, aQ, W, X, n, aR, Y, Z, t, aS, u, aa int32
	var aT, ab, ac, aU, aV, aW, aX, o, v, w, aY, ad, aZ, a0, a1, a2 int32
	var a3, x, a4, a5, a6, p, y, z, a7, a8, a9, ba, bb, bc, bd, be int32
	var ae, bf, bg, af, bh, bi, bj, bk, bl, bm, bn, A, bo, bp, bq, ag int32
	var br, B, bs, bt, bu, ah, bv, bw, bx, by, bz, ai, bA, bB, C, q int32
	var bC, bD, bE, bF, bG, bH, bI, aj, bJ, bK, ak, bL, al, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, am, bU, bV, bW, an, bX, bY, bZ, b0, k, ao int32
	var b1, b2, ap, aq, b3, b4, b5, b6, b7, b8, i, b9, ca, cb int32
	f = 0
	ar = m.G1
	if ar == 2 {
		goto i
	}
	b = l0
	D = f
	E = f
	F = f
	G = f
	H = f
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	r = f
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	L = D
	h = E
	e = G
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	u = L
	aa = F
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	o = u
	v = aa
	w = H
r:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(r == ad) != 0 {
		goto s
	}
	B = o
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
b:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
a:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
D:
	m.StepsLeft = c
	return
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aw
	D = aB
	E = ax
	F = ay
	G = az
	H = aA
	goto j
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aq
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	m.StepsLeft = c
	return
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = aI
	goto l
m:
	aK = m.G0
	I = aK - 16
	m.G0 = I
	J = 0
	K = base.B2i32(b == J)
	L = K
	h = K | base.B2i32(b&3 != J)
	e = I
	goto n
o:
	if h == 0 {
		goto E
	}
	N = base.I32_rotl(b, int32(31))
	O = base.B2i32(5 < uint32(N))
	P = 1
	if P<<(uint(N)%32)&43 != 0 {
		goto F
	}
	Q = P
G:
	if Q == 0 {
		n = O
		goto c
	}
	l = b&1 | 20
H:
	R = base.B2i32(uint32(l) < 4)
	if uint32(l) < 4 {
		goto a
	}
	if l == 26 {
		goto I
	}
	if h != 0 {
		n = R
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = base.B2i32(j&31 != 26)
	if j&31 != 26 {
		n = aQ
		goto c
	}
	W = base.B2i32(j&127002 == 53274)
	if j&127002 == 53274 {
		n = W
		goto c
	}
	if j&131072 != 0 {
		goto J
	}
	X = 1610612736
K:
	Y = W
	Z = X
L:
	if Z&67633151 != 0 {
		t = Y
		goto d
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	u = aS&31 - 9
	aa = t
	goto p
M:
	if d&131072 == 0 {
		goto a
	}
	t = aN
	goto d
c:
	aR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Y = n
	Z = aR
	goto L
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	l = aM & 31
	goto H
F:
	Q = O
	goto G
I:
	if h != 0 {
		s = R
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = base.B2i32(d&127007 == 53274)
	if d&127007 == 53274 {
		goto M
	}
	aO = base.B2i32(d&31 != 26)
	if d&31 != 26 {
		s = aO
		goto e
	}
	S = base.B2i32(d&127002 == 53274)
	if d&127002 == 53274 {
		s = S
		goto e
	}
	if d&131072 != 0 {
		goto N
	}
	T = 1610612736
O:
	U = S
	V = T
P:
	if V&67633151 != 0 {
		t = U
		goto d
	}
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	U = s
	V = aP
	goto P
N:
	T = 1879048193
	goto O
J:
	X = 1879048193
	goto K
q:
	switch u {
	case 0:
		goto Q
	default:
	case 3:
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	ac = ab + 92
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b == aU {
		goto R
	}
S:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aV != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	if aW != 0 {
	}
	aX = *(*int32)(unsafe.Add(a, _consts[85]))
	o = aX
	v = e + 8
	w = e + 4
	goto r
Q:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 42949672970
	goto S
s:
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	p = o
	y = v
	z = w
U:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto V
	}
	ae = 0
W:
	if base.B2i32(a7 == 0)|base.B2i32(ae == 0) != 0 {
		goto X
	}
	af = p
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G1
	if br == 1 {
		ap = o
		aq = 0
		goto f
	}
	B = ag
	goto t
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	p = a4
	y = a5
	z = a6
	goto U
aa:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	ag = 0
	goto g
V:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto W
X:
	m.StepsLeft = c - 1
	bf = Fn9402(m, p, y, z)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto aa
	}
	af = bf
	goto Y
Z:
	ag = af
	goto g
u:
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	if bt != 0 {
	}
	if B != 0 {
		goto b
	}
	goto v
w:
	ah = 0
	bv = m.G1
	if bv == 2 {
		goto ab
	}
	C = 25240382
	q = ah
ac:
	bC = m.G1
	if bC == 2 {
		goto ad
	}
	aj = ah
ae:
	bJ = m.G1
	if bJ == 0 {
		goto af
	}
ag:
	bL = m.G1
	al = 0
	if base.B2i32(bL == al)|base.B2i32(aj == al) != 0 {
		goto ah
	}
ai:
	bN = m.G1
	if bN == 0 {
		goto aj
	}
ak:
	an = 1
	bX = m.G1
	if bX == an {
		ap = B
		aq = an
		goto f
	}
	goto x
ab:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	C = bA
	q = bB
	goto ac
al:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto ak
ad:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aj = bI
	goto ae
af:
	bK = m.G0
	ak = bK - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = q
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn5069(m, C, q)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn5072(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto b
B:
	if h != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&127007 == 53274 {
		goto am
	}
	if k&31 != 26 {
		goto h
	}
	if k&127002 != 53274 {
		*(*int32)(unsafe.Add(a, uint32(b))) = k & -131078
		goto a
	}
h:
	ao = b + 8
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 & 1677197312
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = k & -204806
	goto a
C:
	m.G0 = e + 16
	goto D
}
func Fn10760(m *base.Module, l0 int32, l1 int32) int32 {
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
	cl = Fn9974(m, A)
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
	Fn5185(m, c)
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
	H = al
aD:
	cQ = m.G1
	if cQ == 0 {
		goto aE
	}
	I = G
	J = ak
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
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aj = cA
	bg = cD
	ak = cB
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
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ao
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
	cO = Fn9579(m, G)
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
	cT = Fn4568(m, I)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cU = m.G1
	if cU == bj {
		am = I
		an = J
		ao = H
		ap = bj
		goto b
	}
	K = cT
	goto aH
aI:
	m.StepsLeft = b - 1
	cW = Fn9944(m, H, J, K, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		am = K
		an = J
		ao = H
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
	O = 25209177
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
	bq = 25404089
	if o == 0 {
		Q = bq
		goto g
	}
	at = bq
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5077(m, 25298835, 755, 25209256, 25342279)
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
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dx
	dy = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(dy)
	R = d + 4
	goto aX
aY:
	m.StepsLeft = b - 1
	dA = Fn9482(m, R)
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
	dE = Fn9456(m, 28507696, S, av)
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
	d8 = Fn5099(m, U, aB, aC)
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
	Fn5215(m, aE)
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
	Fn9522(m, c)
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
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
	if bG == 0 {
		goto bi
	}
	bI = bG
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
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	if bA != 0 {
		aK = bA
		goto j
	}
	et = m.G0
	aH = 16
	aI = et - aH
	m.G0 = aI
	m.StepsLeft = b - 1
	bB = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	bH = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bH
	ew = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bI = ex
	goto bj
Y:
	m.StepsLeft = b - 1
	ez = Fn10653(m, c, g, 10)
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
	eD = Fn10756(m, c, g)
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
	Y = 25208931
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
	eZ = Fn9494(m, Y)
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
	Fn10693(m, aR, aO, aP)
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
	fg = 28472816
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
	fi = Fn9959(m, v)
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
	aa = 25208807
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
	fA = Fn9494(m, aa)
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
	Fn10693(m, aZ, aW, aX)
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
	fR = *(*int32)(unsafe.Add(a, _consts[87]))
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
	fT = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(fT) <= uint32(w) {
		a6 = ab
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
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
	if fY&1 == 0 {
		goto bK
	}
	bZ = bY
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
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = fZ
	goto bL
bM:
	a7 = 0
	goto bN
at:
	m.StepsLeft = b - 1
	Fn5041(m, a8, 25209903, n)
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
func Fn10871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bW, bX, bY, bZ, b0, t, b1, b2, b3, b4, b5, b6, au, u, F int32
	var a7, av, a8, b7, b8, b9, ca, cb, cc, cd, p, ce, cf, a9, cg, P int32
	var f, ch, aw, ci, ba, bb, bc, bd, q, k, be, ax, cj, bf, c, ay int32
	var ck, Q, cl, cm, R, bg, az, S, v, cn, bh, co, G, cp, l, bi int32
	var cq, g, cr, bj, cs, ct, aA, T, U, cu, bk, cv, cw, aB, cx, bl int32
	var bm, cy, h, cz, bn, bo, cA, cB, aC, V, W, cC, aD, cD, cE, cF int32
	var cG, cH, X, cI, cJ, cK, cL, H, Y, aE, aF, cM, cN, cO, cP, cQ int32
	var cR, cS, Z, cT, bp, cU, cV, r, cW, aa, cX, bq, br, aG, cY, cZ int32
	var bs, c0, aH, c1, aI, c2, c3, c4, aJ, aK, aL, aM, c5, c6, c7, c8 int32
	var c9, da, ab, db, dc, dd, aN, bt, de, aO, df, e, d, dg, ac, dh int32
	var aP, di, dj, ad, dk, dl, ae, dm, dn, do, bu, I, af, dp, bv, bw int32
	var bx, by, dq, ag, ah, dr, bz, aQ, ai, bA, bB, bC, bD, ds, dt, J int32
	var aj, ak, aR, aS, du, aT, dv, dw, dx, dy, dz, al, dA, dB, dC, dD int32
	var s, am, bE, aU, dE, dF, dG, dH, dI, dJ, dK, aV, dL, dM, an, dN int32
	var bF, dO, dP, i, dQ, aW, dR, dS, bG, dT, dU, bH, dV, bI, bJ, bK int32
	var dW, dX, dY, dZ, d0, d1, ao, d2, d3, d4, aX, d5, aY, d6, w, d7 int32
	var d8, d9, ea, eb, n, ec, ed, ee, ef, eg, eh, ei, ej, x, j, K int32
	var ap, aq, aZ, bL, a0, ek, el, em, en, eo, ep, eq, ar, er, bM, L int32
	var es, as, et, bN, bO, bP, eu, ev, N, ew, ex, bQ, bR, ey, ez, bS int32
	var eA, a1, eB, a2, eC, bT, eD, eE, bU, eF, a3, a4, a5, eG, eH, eI int32
	var eJ, eK, eL, o, eM, eN, eO, a6, eP, bV, at, eQ, y, z, A, B int32
	var C, D, eR, eS, eT, eU, eV, eW, E, eX, eY, eZ int32
	O = 0
	bW = m.G1
	if bW == 2 {
		goto p
	}
	au = l0
	u = l1
	F = l2
	a7 = O
	av = O
	a8 = O
q:
	b7 = m.G1
	if b7 == 2 {
		goto r
	}
	p = O
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	P = a7
	f = a8
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	ba = au
	bb = F
	bc = P
w:
	bd = ba
	q = u
	k = bb
	be = bc
	ax = av
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto y
	}
	c = bd
	ay = be
z:
	ck = m.G1
	if ck == 0 {
		goto A
	}
	S = ay
	v = ax
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	G = S
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	T = G
	U = v
F:
	cu = m.G1
	bk = 0
	if base.B2i32(cu == bk)|base.B2i32(p == bk) != 0 {
		goto G
	}
	aB = T
H:
	cx = m.G1
	if cx == 0 {
		I = aB
		af = U
		goto l
	}
	bl = aB
	bm = U
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	V = bl
	W = bm
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	aO = V
M:
	df = m.G1
	if df == 0 {
		I = aO
		af = W
		goto l
	}
	e = aO
	d = W
a:
	dg = m.G1
	if dg != 0 {
		goto N
	}
	ac = f + 12
O:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	ad = ac
Q:
	dk = m.G1
	if dk == 0 {
		goto R
	}
	ae = d
S:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	bu = ad
U:
	I = bu
	af = ae
l:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	bw = I
W:
	bx = bw
	by = af
X:
	dq = m.G1
	if dq == 0 {
		goto Y
	}
Z:
	ag = bx
	ah = by
m:
	dr = m.G1
	if dr == 0 {
		goto aa
	}
	bB = c
	bC = q
	bD = k
ab:
	ds = m.G1
	if ds == 0 {
		goto ac
	}
	J = bB
	aj = bC
	ak = bD
	aR = ag
	aS = ah
ad:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(p == 4) != 0 {
		goto ae
	}
	aY = aj
af:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(p == 5) != 0 {
		goto ag
	}
	bV = J
ah:
	at = bV
d:
	eQ = m.G1
	if eQ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = b1
	u = b6
	F = b2
	a7 = b3
	av = b4
	a8 = b5
	goto q
b:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = D
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = y
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = f
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	m.StepsLeft = b
	return 0
r:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	p = cd
	goto s
t:
	cf = m.G0
	a9 = cf - 16
	m.G0 = a9
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	P = cg & 8
	f = a9
	goto u
v:
	if P != 0 {
		J = au
		aj = u
		ak = F
		aR = P
		aS = av
		goto ad
	}
	if u == 0 {
		goto aj
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	ci = base.B2i32(u-1 <= 0)
	if u-1 <= 0 {
		at = aw
		goto d
	}
	ba = aw
	bb = F + 4
	bc = ci
	goto w
aj:
	at = 2
	goto d
y:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	c = bf
	ay = base.B2i32(bf&1 == 0)
	goto z
A:
	if ay != 0 {
		az = ax
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = base.B2i32(Q&1 == 0)
	if Q&1 == 0 {
		az = cl
		goto e
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	R = cm & 1
	if R != 0 {
		az = R
		goto e
	}
	bg = base.B2i32(Q < c)
	if Q < c {
		bx = bg
		by = R
		goto X
	}
	ag = bg
	ah = R
	goto m
e:
	S = base.B2i32(c == 0)
	v = az
	goto B
C:
	if S != 0 {
		e = S
		d = v
		goto a
	}
	bh = c & 3
	if bh != 0 {
		e = bh
		d = v
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	G = co&31 - 4
	goto D
E:
	switch G {
	case 0:
		bl = G
		bm = v
		goto I
	case 1:
	default:
		e = G
		d = v
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = base.B2i32(l != bi)
	if l != bi {
		e = cq
		d = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		e = g
		d = l
		goto a
	}
	if g&3 != 0 {
		e = g
		d = l
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if cr&31 != 5 {
		e = g
		d = l
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cs = base.B2i32(bj != l)
	if bj != l {
		e = g
		d = cs
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	aA = ct & 4
	if aA != 0 {
		e = g
		d = aA
		goto a
	}
	T = g
	U = aA
	goto F
G:
	m.StepsLeft = b - 1
	cv = Fn9622(m, c, T)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		y = c
		z = q
		A = k
		B = T
		C = U
		D = 0
		goto b
	}
	aB = cv
	goto H
J:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = base.B2i32(h == 0)
	if h == 0 {
		e = h
		d = cz
		goto a
	}
	bn = h & 3
	if bn != 0 {
		e = h
		d = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = base.B2i32(bo&31 != 4)
	if bo&31 != 4 {
		e = h
		d = cA
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	aC = cB & 2
	if aC != 0 {
		e = h
		d = aC
		goto a
	}
	V = h
	W = aC
	goto K
L:
	aD = 0
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	H = c
	Y = V
	aE = aD
	aF = aD
al:
	cM = m.G1
	if cM == 2 {
		goto am
	}
	Z = aD
an:
	cT = m.G1
	bp = 0
	if base.B2i32(cT == bp)|base.B2i32(Z == bp) != 0 {
		goto ao
	}
	r = aE
ap:
	cW = m.G1
	if cW != 0 {
		goto aq
	}
	aa = base.B2i32(r == 2)
ar:
	cX = m.G1
	if cX == 0 {
		goto as
	}
	aG = H
at:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(Z == 1) != 0 {
		goto au
	}
	aH = aG
av:
	c1 = m.G1
	if c1 == 0 {
		goto aw
	}
	aI = aH
ax:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(Z == 2) != 0 {
		goto ay
	}
az:
	c4 = m.G1
	if c4 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = 1
	de = m.G1
	if de == bt {
		y = c
		z = q
		A = k
		B = V
		C = W
		D = bt
		goto b
	}
	aO = aN
	goto M
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	cJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	H = cI
	Y = cL
	aE = cJ
	aF = cK
	goto al
g:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aM
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	aN = 0
	goto f
am:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	Z = cS
	goto an
ao:
	m.StepsLeft = b - 1
	cU = Fn7411(m, H, Y)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aJ = H
		aK = aE
		aL = aF
		aM = 0
		goto g
	}
	r = cU
	goto ap
aq:
	aa = aF
	goto ar
as:
	if aa != 0 {
		aI = H
		goto ax
	}
	bq = 0
	br = base.B2i32(r&1 == bq)
	if br != bq {
		aG = br
		goto at
	}
	aN = r >> 1
	goto f
au:
	m.StepsLeft = b - 1
	cZ = Fn7412(m, r)
	a = m.M
	b = m.StepsLeft
	bs = 1
	c0 = m.G1
	if c0 == bs {
		aJ = aG
		aK = r
		aL = aa
		aM = bs
		goto g
	}
	aH = cZ
	goto av
aw:
	aN = aH
	goto f
ay:
	m.StepsLeft = b - 1
	Fn4461(m, aI, Y, 25239909)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aJ = aI
		aK = r
		aL = aa
		aM = 2
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ac = e
	goto O
P:
	aP = 1
	m.StepsLeft = b - 1
	di = Fn10872(m, c, 135, aP, ac, aP)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == aP {
		y = c
		z = q
		A = k
		B = ac
		C = d
		D = 2
		goto b
	}
	ad = di
	goto Q
R:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = dl
	goto S
T:
	m.StepsLeft = b - 1
	dn = Fn4194(m, ad, c, ae)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		y = c
		z = q
		A = k
		B = ad
		C = ae
		D = 3
		goto b
	}
	bu = dn
	goto U
V:
	bv = base.B2i32(I <= 0)
	if I <= 0 {
		ag = bv
		ah = af
		goto m
	}
	bw = bv
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	goto Z
aa:
	bz = k + 4
	aQ = 1
	ai = q - aQ
	bA = base.B2i32(aQ < ai)
	if aQ < ai {
		bd = bA
		q = ai
		k = bz
		be = ag
		ax = ah
		goto x
	}
	bB = bA
	bC = ai
	bD = bz
	goto ab
ac:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = dt
	goto d
ae:
	aT = 0
	dv = m.G1
	if dv == 2 {
		goto aB
	}
	s = aj
	am = ak
	bE = aT
	aU = aT
aC:
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	aV = aT
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	an = bE
aG:
	dN = m.G1
	bF = 0
	if base.B2i32(dN == bF)|base.B2i32(aV == bF) != 0 {
		goto aH
	}
	i = an
aI:
	dQ = m.G1
	if dQ != 0 {
		goto aJ
	}
	aW = base.B2i32(s <= 0)
aK:
	dR = m.G1
	if dR == 0 {
		goto aL
	}
aM:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(aV == 1) != 0 {
		goto aN
	}
aO:
	dU = m.G1
	if dU == 0 {
		goto aP
	}
h:
	dV = m.G1
	if dV == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d5 = m.G1
	if d5 == 1 {
		y = J
		z = aj
		A = ak
		B = aR
		C = aS
		D = 4
		goto b
	}
	aY = aX
	goto af
aB:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+4))
	s = dA
	am = dD
	bE = dB
	aU = dC
	goto aC
n:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bK
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bJ
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	aX = 0
	goto i
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aV = dK
	goto aE
aF:
	dM = *(*int32)(unsafe.Add(a, _consts[24]))
	an = dM
	goto aG
aH:
	m.StepsLeft = b - 1
	dO = Fn3969(m, an, s)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bI = an
		bJ = aU
		bK = 0
		goto n
	}
	i = dO
	goto aI
aJ:
	aW = aU
	goto aK
aL:
	if aW != 0 {
		goto h
	}
	if am == 0 {
		goto h
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3973(m, i, 0, s, am, i)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dT = m.G1
	if dT == bG {
		bI = i
		bJ = aW
		bK = bG
		goto n
	}
	goto aO
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if bH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i+12))) = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH&-4161537 | s<<15
	aX = i
	goto i
aQ:
	aX = i
	goto i
ag:
	w = 0
	d7 = m.G1
	if d7 == 2 {
		goto aR
	}
	x = J
	j = aY
	K = 2801
	ap = w
	aq = w
	aZ = w
	bL = w
	a0 = w
aS:
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	ar = w
aU:
	er = m.G1
	if er == 0 {
		goto aV
	}
	as = bL
aW:
	et = m.G1
	bN = 0
	if base.B2i32(et == bN)|base.B2i32(ar == bN) != 0 {
		goto aX
	}
	N = as
aY:
	ew = m.G1
	ex = m.G1
	if ex != 0 {
		goto aZ
	}
	bQ = base.B2i32(N == 0)
a0:
	if bQ != 0 {
		goto a1
	}
	bR = 1
a2:
	if bR != 0 {
		goto a3
	}
	a2 = x
a4:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ar == 2) != 0 {
		goto a5
	}
	bU = a2
a6:
	eF = m.G1
	if eF == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eP = m.G1
	if eP == 1 {
		y = J
		z = aY
		A = ak
		B = aR
		C = aS
		D = 5
		goto b
	}
	bV = a6
	goto ah
aR:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 32
	eb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	ed = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = ec
	j = ej
	K = ed
	ap = ee
	aq = ef
	aZ = eg
	bL = eh
	a0 = ei
	goto aS
k:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = a5
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = a0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 32
	a6 = 0
	goto j
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ar = eq
	goto aU
aV:
	if j == 0 {
		goto o
	}
	if j&3 != 0 {
		goto o
	}
	L = j + 4
c:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	as = es
	goto aW
o:
	switch j {
	case 0:
		L = 28506244
		goto c
	default:
	case 2:
		goto a8
	case 6:
		goto a9
	}
	if j&1 != 0 {
		goto ba
	}
	bM = 28507740
bb:
	L = bM
	goto c
a9:
	L = 28506240
	goto c
a8:
	L = 28506236
	goto c
ba:
	bM = 28506172
	goto bb
aX:
	bO = 0
	bP = 1
	m.StepsLeft = b - 1
	eu = Fn10853(m, as, K, bO, bP)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == bP {
		a3 = x
		a4 = as
		a5 = bO
		goto k
	}
	N = eu
	goto aY
aZ:
	bQ = a0
	goto a0
a1:
	bR = ew
	goto a2
a3:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(ar == 1) != 0 {
		goto bc
	}
	a1 = x
bd:
	eB = m.G1
	if eB == 0 {
		goto be
	}
	a2 = a1
	goto a4
bc:
	m.StepsLeft = b - 1
	ez = Fn10863(m, x, j, K, ap, aq, N, aZ)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eA = m.G1
	if eA == bS {
		a3 = x
		a4 = N
		a5 = bS
		goto k
	}
	a1 = ez
	goto bd
be:
	a6 = a1
	goto j
a5:
	bT = 1
	m.StepsLeft = b - 1
	eD = Fn10872(m, j, K, ap, aq, bT)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bT {
		a3 = a2
		a4 = N
		a5 = 2
		goto k
	}
	bU = eD
	goto a6
a7:
	a6 = bU
	goto j
ai:
	m.G0 = f + 16
	m.StepsLeft = b
	return at
}
func Fn10873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bV, bW, bX, bY, bZ, t, b0, b1, b2, b3, b4, b5, at, u, H int32
	var a6, au, a7, b6, b7, b8, b9, ca, cb, cc, p, cd, ce, a8, cf, R int32
	var f, cg, av, ch, a9, ba, bb, bc, q, k, bd, aw, ci, be, c, ax int32
	var cj, v, ck, cl, bf, bg, bh, ay, S, w, cm, bi, cn, I, co, l int32
	var bj, cp, g, cq, bk, cr, cs, az, T, U, ct, bl, cu, cv, aA, cw int32
	var bm, bn, cx, h, cy, bo, bp, cz, cA, aB, V, W, cB, aC, cC, cD int32
	var cE, cF, cG, X, cH, cI, cJ, cK, J, Y, aD, aE, cL, cM, cN, cO int32
	var cP, cQ, cR, Z, cS, bq, cT, cU, r, cV, aa, cW, br, bs, aF, cX int32
	var cY, bt, cZ, aG, c0, aH, c1, c2, c3, aI, aJ, aK, aL, c4, c5, c6 int32
	var c7, c8, c9, ab, da, db, dc, aM, bu, dd, aN, de, e, d, df, ac int32
	var dg, aO, dh, di, ad, dj, dk, ae, dl, dm, dn, bv, x, K, do, bw int32
	var bx, af, ag, dp, by, aP, ah, bz, bA, bB, bC, dq, dr, L, ai, aj int32
	var aQ, aR, ds, aS, dt, du, dv, dw, dx, ak, dy, dz, dA, dB, s, al int32
	var bD, aT, dC, dD, dE, dF, dG, dH, dI, aU, dJ, dK, am, dL, bE, dM int32
	var dN, i, dO, aV, dP, dQ, bF, dR, dS, bG, dT, bH, bI, bJ, dU, dV int32
	var dW, dX, dY, dZ, an, d0, d1, d2, aW, d3, aX, d4, y, d5, d6, d7 int32
	var d8, d9, n, ea, eb, ec, ed, ee, ef, eg, eh, z, j, N, ao, ap int32
	var aY, bK, aZ, ei, ej, ek, el, em, en, eo, aq, ep, bL, O, eq, ar int32
	var er, bM, bN, bO, es, et, P, eu, ev, bP, bQ, ew, ex, bR, ey, a0 int32
	var ez, a1, eA, bS, eB, eC, bT, eD, a2, a3, a4, eE, eF, eG, eH, eI int32
	var eJ, o, eK, eL, eM, a5, eN, bU, as, eO, A, B, C, D, E, F int32
	var eP, eQ, eR, eS, eT, eU, G, eV, eW, eX int32
	Q = 0
	bV = m.G1
	if bV == 2 {
		goto p
	}
	at = l0
	u = l1
	H = l2
	a6 = Q
	au = Q
	a7 = Q
q:
	b6 = m.G1
	if b6 == 2 {
		goto r
	}
	p = Q
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	R = a6
	f = a7
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	a9 = at
	ba = H
	bb = R
w:
	bc = a9
	q = u
	k = ba
	bd = bb
	aw = au
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci == 0 {
		goto y
	}
	c = bc
	ax = bd
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	S = ax
	w = aw
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	I = S
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	T = I
	U = w
F:
	ct = m.G1
	bl = 0
	if base.B2i32(ct == bl)|base.B2i32(p == bl) != 0 {
		goto G
	}
	aA = T
H:
	cw = m.G1
	if cw == 0 {
		x = aA
		K = U
		goto d
	}
	bm = aA
	bn = U
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	V = bm
	W = bn
K:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	aN = V
M:
	de = m.G1
	if de == 0 {
		x = aN
		K = W
		goto d
	}
	e = aN
	d = W
a:
	df = m.G1
	if df != 0 {
		goto N
	}
	ac = f + 12
O:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	ad = ac
Q:
	dj = m.G1
	if dj == 0 {
		goto R
	}
	ae = d
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	bv = ad
U:
	x = bv
	K = ae
d:
	do = m.G1
	if do == 0 {
		goto V
	}
	bx = x
W:
	af = bx
	ag = K
m:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	bA = c
	bB = q
	bC = k
Y:
	dq = m.G1
	if dq == 0 {
		goto Z
	}
	L = bA
	ai = bB
	aj = bC
	aQ = af
	aR = ag
aa:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 4) != 0 {
		goto ab
	}
	aX = ai
ac:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(p == 5) != 0 {
		goto ad
	}
	bU = L
ae:
	as = bU
e:
	eO = m.G1
	if eO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	at = b0
	u = b5
	H = b1
	a6 = b2
	au = b3
	a7 = b4
	goto q
b:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = F
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = f
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	m.StepsLeft = b
	return 0
r:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	p = cc
	goto s
t:
	ce = m.G0
	a8 = ce - 16
	m.G0 = a8
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	R = cf & 8
	f = a8
	goto u
v:
	if R != 0 {
		L = at
		ai = u
		aj = H
		aQ = R
		aR = au
		goto aa
	}
	if u == 0 {
		goto ag
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	ch = base.B2i32(u-1 <= 0)
	if u-1 <= 0 {
		as = av
		goto e
	}
	a9 = av
	ba = H + 4
	bb = ch
	goto w
ag:
	as = 2
	goto e
y:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	c = be
	ax = base.B2i32(be&1 == 0)
	goto z
A:
	if ax != 0 {
		ay = aw
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ck = base.B2i32(v&1 == 0)
	if v&1 == 0 {
		ay = ck
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	bf = cl & 1
	if bf != 0 {
		ay = bf
		goto f
	}
	bg = base.B2i32(v < c)
	if v < c {
		af = v
		ag = bg
		goto m
	}
	if c < v {
		goto ah
	}
	bh = 0
ai:
	x = bh
	K = bg
	goto d
f:
	S = base.B2i32(c == 0)
	w = ay
	goto B
ah:
	bh = -1
	goto ai
C:
	if S != 0 {
		e = S
		d = w
		goto a
	}
	bi = c & 3
	if bi != 0 {
		e = bi
		d = w
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	I = cn&31 - 4
	goto D
E:
	switch I {
	case 0:
		bm = I
		bn = w
		goto I
	case 1:
	default:
		e = I
		d = w
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = base.B2i32(l != bj)
	if l != bj {
		e = cp
		d = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		e = g
		d = l
		goto a
	}
	if g&3 != 0 {
		e = g
		d = l
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if cq&31 != 5 {
		e = g
		d = l
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cr = base.B2i32(bk != l)
	if bk != l {
		e = g
		d = cr
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	az = cs & 4
	if az != 0 {
		e = g
		d = az
		goto a
	}
	T = g
	U = az
	goto F
G:
	m.StepsLeft = b - 1
	cu = Fn9622(m, c, T)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		A = c
		B = q
		C = k
		D = T
		E = U
		F = 0
		goto b
	}
	aA = cu
	goto H
J:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cy = base.B2i32(h == 0)
	if h == 0 {
		e = h
		d = cy
		goto a
	}
	bo = h & 3
	if bo != 0 {
		e = h
		d = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	cz = base.B2i32(bp&31 != 4)
	if bp&31 != 4 {
		e = h
		d = cz
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	aB = cA & 2
	if aB != 0 {
		e = h
		d = aB
		goto a
	}
	V = h
	W = aB
	goto K
L:
	aC = 0
	cC = m.G1
	if cC == 2 {
		goto aj
	}
	J = c
	Y = V
	aD = aC
	aE = aC
ak:
	cL = m.G1
	if cL == 2 {
		goto al
	}
	Z = aC
am:
	cS = m.G1
	bq = 0
	if base.B2i32(cS == bq)|base.B2i32(Z == bq) != 0 {
		goto an
	}
	r = aD
ao:
	cV = m.G1
	if cV != 0 {
		goto ap
	}
	aa = base.B2i32(r == 2)
aq:
	cW = m.G1
	if cW == 0 {
		goto ar
	}
	aF = J
as:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
	aG = aF
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
	aH = aG
aw:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(Z == 2) != 0 {
		goto ax
	}
ay:
	c3 = m.G1
	if c3 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = 1
	dd = m.G1
	if dd == bu {
		A = c
		B = q
		C = k
		D = V
		E = W
		F = bu
		goto b
	}
	aN = aM
	goto M
aj:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	cI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	J = cH
	Y = cK
	aD = cI
	aE = cJ
	goto ak
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aL
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aK
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	aM = 0
	goto g
al:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Z = cR
	goto am
an:
	m.StepsLeft = b - 1
	cT = Fn7411(m, J, Y)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aI = J
		aJ = aD
		aK = aE
		aL = 0
		goto h
	}
	r = cT
	goto ao
ap:
	aa = aE
	goto aq
ar:
	if aa != 0 {
		aH = J
		goto aw
	}
	br = 0
	bs = base.B2i32(r&1 == br)
	if bs != br {
		aF = bs
		goto as
	}
	aM = r >> 1
	goto g
at:
	m.StepsLeft = b - 1
	cY = Fn7412(m, r)
	a = m.M
	b = m.StepsLeft
	bt = 1
	cZ = m.G1
	if cZ == bt {
		aI = aF
		aJ = r
		aK = aa
		aL = bt
		goto h
	}
	aG = cY
	goto au
av:
	aM = aG
	goto g
ax:
	m.StepsLeft = b - 1
	Fn4461(m, aH, Y, 25239909)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aI = aH
		aJ = r
		aK = aa
		aL = 2
		goto h
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ac = e
	goto O
P:
	aO = 1
	m.StepsLeft = b - 1
	dh = Fn10872(m, c, 135, aO, ac, aO)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == aO {
		A = c
		B = q
		C = k
		D = ac
		E = d
		F = 2
		goto b
	}
	ad = dh
	goto Q
R:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = dk
	goto S
T:
	m.StepsLeft = b - 1
	dm = Fn4194(m, ad, c, ae)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		A = c
		B = q
		C = k
		D = ad
		E = ae
		F = 3
		goto b
	}
	bv = dm
	goto U
V:
	bw = base.B2i32(0 <= x)
	if 0 <= x {
		af = bw
		ag = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bx = bw
	goto W
X:
	by = k + 4
	aP = 1
	ah = q - aP
	bz = base.B2i32(aP < ah)
	if aP < ah {
		bc = bz
		q = ah
		k = by
		bd = af
		aw = ag
		goto x
	}
	bA = bz
	bB = ah
	bC = by
	goto Y
Z:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = dr
	goto e
ab:
	aS = 0
	dt = m.G1
	if dt == 2 {
		goto aA
	}
	s = ai
	al = aj
	bD = aS
	aT = aS
aB:
	dC = m.G1
	if dC == 2 {
		goto aC
	}
	aU = aS
aD:
	dJ = m.G1
	if dJ == 0 {
		goto aE
	}
	am = bD
aF:
	dL = m.G1
	bE = 0
	if base.B2i32(dL == bE)|base.B2i32(aU == bE) != 0 {
		goto aG
	}
	i = am
aH:
	dO = m.G1
	if dO != 0 {
		goto aI
	}
	aV = base.B2i32(s <= 0)
aJ:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
aL:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aU == 1) != 0 {
		goto aM
	}
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
i:
	dT = m.G1
	if dT == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d3 = m.G1
	if d3 == 1 {
		A = L
		B = ai
		C = aj
		D = aQ
		E = aR
		F = 4
		goto b
	}
	aX = aW
	goto ac
aA:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(ak)))
	dz = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	s = dy
	al = dB
	bD = dz
	aT = dA
	goto aB
n:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = s
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bI
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	aW = 0
	goto j
aC:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aU = dI
	goto aD
aE:
	dK = *(*int32)(unsafe.Add(a, _consts[24]))
	am = dK
	goto aF
aG:
	m.StepsLeft = b - 1
	dM = Fn3969(m, am, s)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bH = am
		bI = aT
		bJ = 0
		goto n
	}
	i = dM
	goto aH
aI:
	aV = aT
	goto aJ
aK:
	if aV != 0 {
		goto i
	}
	if al == 0 {
		goto i
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3973(m, i, 0, s, al, i)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dR = m.G1
	if dR == bF {
		bH = i
		bI = aV
		bJ = bF
		goto n
	}
	goto aN
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if bG&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i+12))) = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bG&-4161537 | s<<15
	aW = i
	goto j
aP:
	aW = i
	goto j
ad:
	y = 0
	d5 = m.G1
	if d5 == 2 {
		goto aQ
	}
	z = L
	j = aX
	N = 2817
	ao = y
	ap = y
	aY = y
	bK = y
	aZ = y
aR:
	ei = m.G1
	if ei == 2 {
		goto aS
	}
	aq = y
aT:
	ep = m.G1
	if ep == 0 {
		goto aU
	}
	ar = bK
aV:
	er = m.G1
	bM = 0
	if base.B2i32(er == bM)|base.B2i32(aq == bM) != 0 {
		goto aW
	}
	P = ar
aX:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto aY
	}
	bP = base.B2i32(P == 0)
aZ:
	if bP != 0 {
		goto a0
	}
	bQ = 1
a1:
	if bQ != 0 {
		goto a2
	}
	a1 = z
a3:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aq == 2) != 0 {
		goto a4
	}
	bT = a1
a5:
	eD = m.G1
	if eD == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eN = m.G1
	if eN == 1 {
		A = L
		B = aX
		C = aj
		D = aQ
		E = aR
		F = 5
		goto b
	}
	bU = a5
	goto ae
aQ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 32
	d9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(n)+28))
	eh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = ea
	j = eh
	N = eb
	ao = ec
	ap = ed
	aY = ee
	bK = ef
	aZ = eg
	goto aR
l:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = a4
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aZ
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	a5 = 0
	goto k
aS:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aq = eo
	goto aT
aU:
	if j == 0 {
		goto o
	}
	if j&3 != 0 {
		goto o
	}
	O = j + 4
c:
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = eq
	goto aV
o:
	switch j {
	case 0:
		O = 28506244
		goto c
	default:
	case 2:
		goto a7
	case 6:
		goto a8
	}
	if j&1 != 0 {
		goto a9
	}
	bL = 28507740
ba:
	O = bL
	goto c
a8:
	O = 28506240
	goto c
a7:
	O = 28506236
	goto c
a9:
	bL = 28506172
	goto ba
aW:
	bN = 0
	bO = 1
	m.StepsLeft = b - 1
	es = Fn10853(m, ar, N, bN, bO)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bO {
		a2 = z
		a3 = ar
		a4 = bN
		goto l
	}
	P = es
	goto aX
aY:
	bP = aZ
	goto aZ
a0:
	bQ = eu
	goto a1
a2:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aq == 1) != 0 {
		goto bb
	}
	a0 = z
bc:
	ez = m.G1
	if ez == 0 {
		goto bd
	}
	a1 = a0
	goto a3
bb:
	m.StepsLeft = b - 1
	ex = Fn10863(m, z, j, N, ao, ap, P, aY)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ey = m.G1
	if ey == bR {
		a2 = z
		a3 = P
		a4 = bR
		goto l
	}
	a0 = ex
	goto bc
bd:
	a5 = a0
	goto k
a4:
	bS = 1
	m.StepsLeft = b - 1
	eB = Fn10872(m, j, N, ao, ap, bS)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bS {
		a2 = a1
		a3 = P
		a4 = 2
		goto l
	}
	bT = eB
	goto a5
a6:
	a5 = bT
	goto k
af:
	m.G0 = f + 16
	m.StepsLeft = b
	return as
}
func Fn11480(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bD, bE, bF, bG, bH, r, bI, bJ, bK, bL, bM, bN, c, aH, A int32
	var aI, B, C, bO, bP, bQ, bR, bS, bT, bU, e, bV, bW, aJ, s, h int32
	var bX, bY, aK, aL, I, an, t, bZ, D, aM, ao, ap, aq, b0, aN, b1 int32
	var b2, aO, i, b3, aP, b4, ar, b5, J, d, b6, b7, K, b8, L, b9 int32
	var E, ca, cb, cc, cd, ce, N, cf, cg, ch, ci, O, aQ, aR, aS, cj int32
	var ck, cl, cm, cn, co, cp, aT, cq, cr, as, aU, aV, aW, aX, aY, cs int32
	var P, ct, aZ, Q, a0, R, cu, a1, cv, a2, a3, a4, a5, a6, cw, at int32
	var au, cx, a7, av, cy, cz, cA, cB, cC, cD, cE, cF, S, cG, cH, cI int32
	var a8, cJ, a9, cK, cL, aw, cM, ba, bb, cN, T, u, cO, cP, cQ, cR int32
	var bc, cS, ax, bd, cT, cU, cV, be, cW, cX, bf, bg, f, cY, bh, cZ int32
	var c0, ay, c1, bi, c2, bj, bk, c3, bl, U, V, c4, c5, az, aA, v int32
	var w, c6, W, c7, c8, c9, da, db, X, dc, dd, de, df, g, x, F int32
	var bm, dg, dh, di, dj, dk, dl, dm, aB, dn, y, do, dp, bn, bo, bp int32
	var Y, Z, dq, aC, bq, dr, br, ds, dt, du, bs, dv, bt, aa, ab, dw int32
	var dx, aD, dy, bu, dz, dA, bv, bw, bx, by, dB, dC, dD, dE, dF, dG int32
	var ac, dH, dI, dJ, bz, dK, G, dL, dM, dN, aE, dO, ad, bA, aF, aG int32
	var dP, bB, ae, dQ, dR, dS, bC, af, ag, ah, ai, dT, H, aj, ak, al int32
	var am, dU, dV, dW, j, k, l, n, o, p, dX, dY, dZ, d0, d1, d2 int32
	var z, d3, d4, d5 int32
	_, _ = cT, cW
	q = 0
	bD = m.G1
	if bD == 2 {
		goto m
	}
	c = l0
	aH = q
	A = q
	aI = q
	B = q
	C = q
n:
	bO = m.G1
	if bO == 2 {
		goto o
	}
	e = q
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	s = aH
	h = aI
r:
	bX = m.G1
	if bX == 0 {
		goto s
	}
	I = s
	an = A
	t = B
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	ap = an
	aq = C
v:
	b0 = m.G1
	aN = 0
	if base.B2i32(b0 == aN)|base.B2i32(e == aN) != 0 {
		goto w
	}
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	aO = ap
	i = aq
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	J = I
	d = aO
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	K = J
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	L = K
F:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
H:
	a9 = L
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	T = a9
	u = t
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	bj = T
	bk = u
O:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	U = bj
	V = bk
Q:
	c4 = m.G1
	if c4 == 0 {
		goto R
	}
	aA = U
	v = V
	w = i
S:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	G = aA
U:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	aE = c
W:
	dO = m.G1
	if dO == 0 {
		af = aE
		ag = G
		ah = v
		ai = w
		goto b
	}
	ad = aE
	bA = G
	aF = v
	aG = w
X:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	ae = bA
Z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	bC = ad
ab:
	af = bC
	ag = ae
	ah = aF
	ai = aG
b:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	H = af
	aj = ag
	ak = d
	al = ah
	am = ai
c:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bI
	aH = bN
	A = bJ
	aI = bK
	B = bL
	C = bM
	goto n
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = p
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 24
	m.StepsLeft = b
	return 0
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	e = bU
	goto p
q:
	bW = m.G0
	aJ = bW - 16
	m.G0 = aJ
	s = base.B2i32(c == 0)
	h = aJ
	goto r
s:
	if s != 0 {
		H = c
		aj = s
		ak = A
		al = B
		am = C
		goto c
	}
	if c&3 != 0 {
		H = c
		aj = s
		ak = A
		al = B
		am = C
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bY&31 != 12 {
		H = c
		aj = s
		ak = A
		al = B
		am = C
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	I = aL
	an = aL
	t = aK
	goto t
u:
	D = an
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = base.B2i32(D == 27872560)
	if D == 27872560 {
		aO = D
		i = aM
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ao != 0 {
		D = ao
		goto ag
	}
	ap = ao
	aq = aM
	goto v
w:
	m.StepsLeft = b - 1
	Fn5081(m, I, 27872560)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = c
		k = I
		l = ap
		n = t
		o = aq
		p = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aP = c + 20
	if t&1 == 0 {
		goto ah
	}
	ar = aP
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	J = base.B2i32(b5&-3 == 0)
	d = ar
	goto B
ah:
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ar = b4
	goto ai
C:
	if J != 0 {
		bj = J
		bk = t
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[22]))
	K = b7
	goto D
E:
	if K != 0 {
		a9 = K
		goto I
	}
	L = h + 4
	goto F
G:
	E = 0
	ca = m.G1
	if ca == 2 {
		goto aj
	}
	O = L
	aQ = E
	aR = E
	aS = E
ak:
	cj = m.G1
	if cj == 2 {
		goto al
	}
	aT = E
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	aZ = E
	Q = aQ
	a0 = aR
	R = aS
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	au = a0
aq:
	cx = m.G1
	a7 = 0
	if base.B2i32(cx == a7)|base.B2i32(aT == a7) != 0 {
		goto ar
	}
e:
	cz = m.G1
	if cz == 0 {
		goto as
	}
f:
	a8 = 1
	cJ = m.G1
	if cJ == a8 {
		j = c
		k = L
		l = d
		n = t
		o = i
		p = a8
		goto a
	}
	goto H
aj:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	cg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cf
	aQ = ci
	aR = cg
	aS = ch
	goto ak
at:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = av
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	goto f
al:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aT = cp
	goto am
an:
	cr = m.G0
	as = cr - 16
	m.G0 = as
	aU = *(*int32)(unsafe.Add(a, _consts[36]))
	aV = *(*int32)(unsafe.Add(a, _consts[22]))
	if aV != 0 {
		P = aV
		goto g
	}
	m.StepsLeft = b - 1
	aW = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aW
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if aY == aX {
		P = aX
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	P = cs
g:
	ct = *(*int32)(unsafe.Add(a, uint32(aU+44)))
	aZ = base.B2i32(P != ct)
	Q = as
	a0 = P
	R = aU
	goto ao
ap:
	if aZ == 0 {
		goto au
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a3 != 0 {
		at = a3
		goto h
	}
	m.StepsLeft = b - 1
	a4 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a4
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	if a6 == a5 {
		at = a5
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	at = cw
h:
	au = at
	goto aq
au:
	a1 = R + 48
	cv = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = cv + 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	goto e
ar:
	av = 0
	m.StepsLeft = b - 1
	Fn11442(m, au, R, av, av, O)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto at
	}
	goto e
as:
	m.G0 = Q + 16
	goto f
J:
	cL = *(*int32)(unsafe.Add(a, _consts[22]))
	if cL != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	cM = *(*int32)(unsafe.Add(a, uint32(aw+184)))
	ba = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	if cM == ba {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10055(m, aw, ba)
	a = m.M
	b = m.StepsLeft
i:
	bb = d + 12
	cN = *(*int32)(unsafe.Add(a, uint32(bb)))
	T = cN
	u = bb
	goto K
L:
	m.StepsLeft = b - 1
	Fn5949(m, T, 5213, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = c
		k = T
		l = d
		n = u
		o = i
		p = 2
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bc = cR + 60
	cS = *(*int32)(unsafe.Add(a, uint32(bc)))
	ax = cS - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ax
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&20351 != 0 {
		goto av
	}
	be = bd
aw:
	if be&96 != 0 {
		goto ax
	}
ay:
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	if bf != 0 {
		af = bf
		ag = ax
		ah = u
		ai = i
		goto b
	}
	bg = h + 4
	f = *(*int32)(unsafe.Add(a, _consts[36]))
	cY = *(*int32)(unsafe.Add(a, uint32(f+184)))
	bh = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if cY != bh {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f+188)))
	c0 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cZ != c0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10057(m, f, bh)
	a = m.M
	b = m.StepsLeft
j:
	ay = f + 48
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	bi = c1 - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c2 == 0 {
		goto az
	}
aA:
	af = bg
	ag = ax
	ah = u
	ai = i
	goto b
av:
	cT = 28509312
	cU = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = cU - 1
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	be = cV
	goto aw
ax:
	cW = 28509308
	cX = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = cX - 1
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto aA
P:
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = base.B2i32(bl == 0)
	V = bl
	goto Q
R:
	if U != 0 {
		ad = c
		bA = U
		aF = V
		aG = i
		goto X
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az
	aA = az
	v = c5
	w = az
	goto S
T:
	W = 0
	c7 = m.G1
	if c7 == 2 {
		goto aB
	}
	g = v
	x = 27870416
	F = W
	bm = W
aC:
	dg = m.G1
	if dg == 2 {
		goto aD
	}
	aB = W
aE:
	dn = m.G1
	if dn != 0 {
		goto aF
	}
	y = base.B2i32(g == 0)
aG:
	do = m.G1
	if do == 0 {
		goto aH
	}
	bp = W
	Y = F
	Z = y
aI:
	dq = m.G1
	if dq == 0 {
		goto aJ
	}
aK:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(aB == br) != 0 {
		goto aL
	}
aM:
	dt = m.G1
	if dt == 0 {
		goto aN
	}
aO:
	du = m.G1
	if du == 0 {
		goto aP
	}
	aa = Y
	ab = Z
d:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	aD = x
aR:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aB == 1) != 0 {
		goto aS
	}
aT:
	dA = m.G1
	if dA == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dK = m.G1
	if dK == 1 {
		j = c
		k = aA
		l = d
		n = v
		o = w
		p = 3
		goto a
	}
	G = bz
	goto U
aB:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	dd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	de = *(*int32)(unsafe.Add(a, uint32(X)+8))
	df = *(*int32)(unsafe.Add(a, uint32(X)+12))
	g = dc
	x = dd
	F = df
	bm = de
	goto aC
l:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = by
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bw
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	bz = 0
	goto k
aD:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aB = dm
	goto aE
aF:
	y = bm
	goto aG
aH:
	if y != 0 {
		aa = F
		ab = y
		goto d
	}
	if g&3 != 0 {
		aa = F
		ab = y
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if dp&31 != 12 {
		aa = F
		ab = y
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bo = bn & -2
	bp = bo
	Y = bn
	Z = bo
	goto aI
aJ:
	aC = bp
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == aC {
		goto aO
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aC+52)))
	if bq != 0 {
		aC = bq
		goto aV
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5081(m, Z, x)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		bv = x
		bw = Y
		bx = Z
		by = 0
		goto l
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bs = g + 20
	if Y&1 != 0 {
		goto aW
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dv
aX:
	bz = bt
	goto k
aW:
	bt = bs
	goto aX
aQ:
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = dx
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5082(m, g, aD)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dz = m.G1
	if dz == bu {
		bv = aD
		bw = aa
		bx = ab
		by = bu
		goto l
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	dM = Fn11459(m, w, G, 5212, c)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		j = c
		k = G
		l = d
		n = v
		o = w
		p = 4
		goto a
	}
	aE = dM
	goto W
Y:
	bB = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bB
	ae = bB
	goto Z
aa:
	m.StepsLeft = b - 1
	dR = Fn11459(m, ae, 0, 5212, ad)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		j = ad
		k = ae
		l = d
		n = aF
		o = aG
		p = 5
		goto a
	}
	bC = dR
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(d+4))) = 0
	m.G0 = h + 16
	m.StepsLeft = b
	return 10
ad:
	m.StepsLeft = b - 1
	Fn5082(m, H, 25177805)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = H
		k = aj
		l = ak
		n = al
		o = am
		p = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11588(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bP = Fn5800(m, X, A, k)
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
	bZ = Fn5800(m, ad, F, n)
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
	ck = *(*int32)(unsafe.Add(a, _consts[37]))
	aB = ck
	goto ag
ah:
	bi = 1
	m.StepsLeft = b - 1
	cm = Fn12642(m, 25393233, 33, bi, aB)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == bi {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11591(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, be, bf, bg, bh, bi, g, bj, bk, bl, bm, bn, bo, bp, bq, c int32
	var I, ai, aj, aH, ak, al, am, br, bs, bt, bu, bv, bw, bx, A, by int32
	var J, bz, d, e, f, an, ao, aI, B, bA, K, aJ, L, n, h, bB int32
	var bC, aK, ap, N, aq, aL, bD, C, O, bE, aM, bF, bG, ar, bH, aN int32
	var as, x, bI, at, aO, P, aP, au, av, y, bJ, Q, aQ, i, R, o int32
	var bK, bL, aR, aw, S, ax, aS, aT, bM, D, T, U, bN, bO, aU, bP int32
	var ay, bQ, aV, aW, aX, az, aY, aZ, bR, z, aA, aB, a0, E, F, G int32
	var bS, V, a1, W, p, j, bT, bU, a2, aC, X, aD, a3, a4, bV, H int32
	var Y, Z, bW, bX, bY, aE, bZ, a5, aF, a6, a7, b0, q, r, s, t int32
	var u, v, w, b1, a8, b2, b3, b4, b5, b6, b7, b8, a9, b9, ca, cb int32
	var cc, cd, ce, cf, ba, cg, ch, aG, ci, bb, bc, cj, ck, cl, cm, cn int32
	var co, cp, cq, bd, cr, cs, ct, cu, cv, cw, cx, aa, ab, ac, ad, ae int32
	var af, ag, ah, cy, cz, cA, cB, cC, cD, k, cE, cF, cG int32
	_ = cj
	l = 0
	be = m.G1
	if be == 2 {
		goto c
	}
	c = l0
	I = l1
	ai = l
	aj = l
	aH = l
	ak = l
	al = l
	am = l
d:
	br = m.G1
	if br == 2 {
		goto e
	}
	A = l
f:
	by = m.G1
	if by != 0 {
		goto g
	}
	J = base.B2i32(uint32(I) < 128)
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	d = ak
	e = al
j:
	f = I
	an = ai
	ao = aj
	aI = J
	B = am
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto l
	}
	L = an
	n = ao
	h = aI
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	C = L
	O = B
o:
	bE = m.G1
	aM = 0
	if base.B2i32(bE == aM)|base.B2i32(A == aM) != 0 {
		goto p
	}
	ar = n
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
s:
	aN = C
	as = ar
	x = O
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	aP = f
	au = aN
	av = as
	y = h
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	i = aP
	R = au
	o = av
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	D = R
	T = d
	U = e
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(A == 1) != 0 {
		goto A
	}
	ay = o
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	aW = T
D:
	aX = D
	az = ay
	aY = aW
	aZ = U
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	z = i
	aA = aX
	aB = az
	a0 = y
	E = aY
	F = aZ
	G = x
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
	W = aA
	p = aB
	j = a0
I:
	bT = m.G1
	if bT == 0 {
		goto J
	}
	H = W
	Y = E
	Z = F
K:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(A == 2) != 0 {
		goto L
	}
	aE = p
M:
	bZ = m.G1
	if bZ == 0 {
		goto N
	}
O:
	a5 = H
	aF = aE
	a6 = Y
	a7 = Z
P:
	b0 = m.G1
	if b0 == 0 {
		goto Q
	}
	q = z
	r = a5
	s = aF
	t = j
	u = a6
	v = a7
	w = G
a:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(A == 3) != 0 {
		goto R
	}
S:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	m.StepsLeft = b
	return
c:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 32
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bj
	I = bq
	ai = bk
	aj = bl
	aH = bm
	ak = bn
	al = bo
	am = bp
	goto d
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ah
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ag
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 32
	m.StepsLeft = b
	return
e:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	A = bx
	goto f
g:
	J = aH
	goto h
i:
	if J != 0 {
		z = I
		aA = ai
		aB = aj
		a0 = J
		E = ak
		F = al
		G = am
		goto G
	}
	d = c + 8
	e = c + 4
	goto j
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K == -1 {
		q = f
		r = an
		s = ao
		t = K
		u = d
		v = e
		w = B
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	L = base.B2i32(uint32(aJ) <= uint32(K))
	n = aJ
	h = K
	goto m
n:
	if L == 0 {
		goto U
	}
	aK = 1
	if uint32(n) <= uint32(aK) {
		goto V
	}
	ap = n
W:
	if h != 0 {
		goto X
	}
	aL = ap
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aL
	O = bD
	goto o
U:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = L
	as = bC
	x = B
	goto t
V:
	ap = aK
	goto W
X:
	N = ap
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N < 0 {
		q = f
		r = N
		s = n
		t = h
		u = d
		v = e
		w = B
		goto a
	}
	aq = N << 1
	if uint32(aq) <= uint32(h) {
		N = aq
		goto Z
	}
	aL = aq
	goto Y
p:
	m.StepsLeft = b - 1
	bF = Fn5800(m, O, C, n)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aa = f
		ab = C
		ac = n
		ad = h
		ae = d
		af = e
		ag = O
		ah = 0
		goto b
	}
	ar = bF
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	at = f | -128
	*(*uint8)(unsafe.Add(a, uint32(as+h))) = uint8(at)
	aO = base.B2i32(16383 < uint32(f))
	P = int32(uint32(f) >> 7)
	if 16383 < uint32(f) {
		f = P
		an = aO
		ao = at
		aI = P
		B = x
		goto k
	}
	aP = P
	au = aO
	av = at
	y = P
	goto v
w:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == -1 {
		q = Q
		r = au
		s = av
		t = y
		u = d
		v = e
		w = x
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = Q
	R = base.B2i32(uint32(aQ) <= uint32(Q))
	o = aQ
	goto x
y:
	if R == 0 {
		goto aa
	}
	aR = 1
	if uint32(o) <= uint32(aR) {
		goto ab
	}
	aw = o
ac:
	if i != 0 {
		goto ad
	}
	aS = aw
ae:
	aT = c + 8
	bM = *(*int32)(unsafe.Add(a, uint32(aT)))
	D = aS
	T = bM
	U = aT
	goto z
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aX = R
	az = bL
	aY = d
	aZ = e
	goto E
ab:
	aw = aR
	goto ac
ad:
	S = aw
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S < 0 {
		q = i
		r = S
		s = o
		t = y
		u = d
		v = e
		w = x
		goto a
	}
	ax = S << 1
	if uint32(ax) <= uint32(i) {
		S = ax
		goto af
	}
	aS = ax
	goto ae
A:
	m.StepsLeft = b - 1
	bO = Fn5800(m, T, D, o)
	a = m.M
	b = m.StepsLeft
	aU = 1
	bP = m.G1
	if bP == aU {
		aa = i
		ab = D
		ac = o
		ad = y
		ae = T
		af = U
		ag = x
		ah = aU
		goto b
	}
	ay = bO
	goto B
C:
	aV = c + 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = D
	*(*int32)(unsafe.Add(a, uint32(U))) = ay
	aW = aV
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i+az))) = uint8(y)
	m.StepsLeft = b
	return
H:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == -1 {
		q = z
		r = aA
		s = aB
		t = V
		u = E
		v = F
		w = G
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	W = base.B2i32(uint32(a1) <= uint32(V))
	p = a1
	j = V
	goto I
J:
	if W == 0 {
		goto ag
	}
	a2 = 1
	if uint32(p) <= uint32(a2) {
		goto ah
	}
	aC = p
ai:
	if j != 0 {
		goto aj
	}
	a3 = aC
ak:
	a4 = c + 8
	bV = *(*int32)(unsafe.Add(a, uint32(a4)))
	H = a3
	Y = bV
	Z = a4
	goto K
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a5 = W
	aF = bU
	a6 = E
	a7 = F
	goto P
ah:
	aC = a2
	goto ai
aj:
	X = aC
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X < 0 {
		q = z
		r = X
		s = p
		t = j
		u = E
		v = F
		w = G
		goto a
	}
	aD = X << 1
	if uint32(aD) <= uint32(j) {
		X = aD
		goto al
	}
	a3 = aD
	goto ak
L:
	m.StepsLeft = b - 1
	bX = Fn5800(m, Y, H, p)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aa = z
		ab = H
		ac = p
		ad = j
		ae = Y
		af = Z
		ag = G
		ah = 2
		goto b
	}
	aE = bX
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = H
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(aF+j))) = uint8(z)
	m.StepsLeft = b
	return
R:
	a8 = 0
	b2 = m.G1
	if b2 == 2 {
		goto am
	}
	a9 = a8
an:
	b9 = m.G1
	if b9 == 2 {
		goto ao
	}
	ba = a8
ap:
	cg = m.G1
	if cg == 0 {
		goto aq
	}
	aG = a9
ar:
	ci = m.G1
	bb = 0
	if base.B2i32(ci == bb)|base.B2i32(ba == bb) != 0 {
		goto as
	}
at:
	cl = m.G1
	if cl == 0 {
		goto au
	}
av:
	cw = m.G1
	if cw == 1 {
		aa = q
		ab = r
		ac = s
		ad = t
		ae = u
		af = v
		ag = w
		ah = 3
		goto b
	}
	goto S
am:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	a9 = b8
	goto an
aw:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + bd
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + bd
	goto av
ao:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ba = cf
	goto ap
aq:
	ch = *(*int32)(unsafe.Add(a, _consts[37]))
	aG = ch
	goto ar
as:
	bc = 1
	m.StepsLeft = b - 1
	cj = Fn12642(m, 25393233, 33, bc, aG)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == bc {
		goto aw
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, a0, a1, a2, a3, a4, h, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var d, g, e, f, af, ag, ah, q, r, be, bf, bg, bh, bi, bj, bk int32
	var s, bl, bm, ai, t, b, bn, u, bo, v, w, bp, aj, bq, br, ak int32
	var al, bs, am, an, ao, bt, bu, bv, bw, ap, aq, ar, bx, as, by, bz int32
	var x, H, bA, bB, at, bC, bD, au, bE, av, I, bF, aw, bG, ax, ay int32
	var bH, bI, az, bJ, aA, J, aB, aC, y, z, A, B, C, K, D, E int32
	var bK, L, bL, bM, bN, bO, bP, k, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var F, N, O, P, Q, R, S, aD, bY, bZ, b0, b1, b2, b3, b4, aE int32
	var b5, aF, n, aG, b6, b7, T, aH, aI, G, b8, aJ, b9, ca, aK, i int32
	var cb, cc, cd, ce, cf, cg, ch, ci, l, cj, ck, cl, aL, aM, cm, U int32
	var cn, aN, aO, aP, aQ, aR, aS, aT, aU, co, aV, cp, cq, cr, cs, ct int32
	var cu, cv, aW, cw, cx, cy, cz, cA, cB, cC, aX, cD, cE, p, V, cF int32
	var aY, cG, cH, cI, cJ, cK, cL, cM, cN, aZ, cO, cP, cQ, cR, cS, cT int32
	var cU, W, X, Y, Z, aa, ab, ac, ad, ae, cV, cW, cX, cY, cZ, c0 int32
	var j, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db int64
	_ = cG
	o = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	d = l0
	g = l1
	e = l2
	f = l3
	af = o
	ag = o
	ah = o
	q = o
	r = o
h:
	be = m.G1
	if be == 2 {
		goto i
	}
	s = o
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	t = af
	b = ag
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	v = t
	w = ah
n:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(s == aj) != 0 {
		goto o
	}
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	y = d
	z = g
	A = e
	B = f
	C = v
	K = w
	D = q
	E = r
r:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	U = y
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	aN = U
	aO = z
	aP = A
	aQ = B
	aR = C
	aS = K
	aT = D
	aU = E
v:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 36
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = a5
	g = bd
	e = a6
	f = a7
	af = a8
	ag = a9
	ah = ba
	q = bb
	r = bc
	goto h
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ae
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ad
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = c
	return 0
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	s = bk
	goto j
k:
	bm = m.G0
	ai = bm + -64
	m.G0 = ai
	t = base.B2i32(f == 0)
	b = ai
	goto l
m:
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == 0 {
		goto b
	}
	if u == 37 {
		goto b
	}
	if u != 155 {
		aN = d
		aO = g
		aP = e
		aQ = f
		aR = t
		aS = u
		aT = q
		aU = r
		goto v
	}
b:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	v = d + 156
	w = bo
	goto n
o:
	m.StepsLeft = c - 1
	Fn11679(m, v, w, e)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		W = d
		X = g
		Y = e
		Z = f
		aa = v
		ab = w
		ac = q
		ad = r
		ae = 0
		goto a
	}
	goto p
q:
	if g == 0 {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g+4)))
	am = *(*int32)(unsafe.Add(a, uint32(d+172)))
	an = bs - am
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao != 0 {
		ap = ao
		aq = an
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g+8)))
	x = an
	H = bt - am
d:
	if f != 0 {
		goto A
	}
	at = H
B:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	au = d + 28
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bE + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at - x
	I = 0
	if g != 0 {
		goto C
	}
	ax = I
	ay = I
D:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	if f != 0 {
		goto E
	}
	aA = 0
	J = I
F:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	c5 = *(*int64)(unsafe.Add(a, uint32(e)))
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c5
	aB = 2
	if bD&1 != 0 {
		goto G
	}
	aC = aB
H:
	y = bC<<(uint(aB)%32)&252 | aC
	z = b + 32
	A = b + 24
	B = b + 16
	C = b + 8
	K = J
	D = av
	E = bH
	goto r
c:
	ar = 4
	bx = *(*int32)(unsafe.Add(a, uint32(e+ar)))
	as = *(*int32)(unsafe.Add(a, uint32(bx+ap<<2-ar)))
	by = *(*int32)(unsafe.Add(a, uint32(as+12)))
	bz = *(*int32)(unsafe.Add(a, uint32(as+8)))
	x = aq
	H = by + bz
	goto d
I:
	bu = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	ap = ak
	aq = bw
	goto c
z:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak != 0 {
		goto I
	}
	al = 0
	x = al
	H = al
	goto d
A:
	bA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bB = *(*int32)(unsafe.Add(a, uint32(d+172)))
	at = bA - bB
	goto B
C:
	bF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(d+172)))
	ax = bF - aw
	ay = aw - bG
	goto D
E:
	bI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aA = bI - az
	J = az - bJ
	goto F
G:
	aC = 0
	goto H
s:
	L = 0
	bL = m.G1
	if bL == 2 {
		goto J
	}
	F = E
	N = D
	O = y
	P = z
	Q = A
	R = B
	S = C
	aD = L
K:
	bY = m.G1
	if bY == 2 {
		goto L
	}
	aE = L
M:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
	n = aD
	aG = L
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
Q:
	b8 = m.G1
	aJ = 0
	if base.B2i32(b8 == aJ)|base.B2i32(aE == aJ) != 0 {
		goto R
	}
	aK = n
S:
	i = aK
T:
	cb = m.G1
	if cb == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = 1
	cm = m.G1
	if cm == aM {
		W = y
		X = z
		Y = A
		Z = B
		aa = C
		ab = K
		ac = D
		ad = E
		ae = aM
		goto a
	}
	U = aL
	goto t
J:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 32
	bP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = bQ
	N = bX
	O = bR
	P = bS
	Q = bT
	R = bU
	S = bV
	aD = bW
	goto K
V:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = n
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 32
	aL = 0
	goto e
L:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aE = b4
	goto M
N:
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	n = aF
	aG = base.B2i32(aF == 0)
	goto O
P:
	if aG != 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	T = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aH = b7 - T
	aI = n + T
	G = (-12 - aI) & 3
	if uint32(aH) < uint32(G) {
		goto f
	}
	if !(uint32(aH-G) < 40) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = G + T + 40
		i = G + (aI + 12)
		goto T
	}
f:
	goto Q
R:
	m.StepsLeft = c - 1
	b9 = Fn11570(m, F, 40, 4)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto V
	}
	aK = b9
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(O)
	cc = 6
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cc)
	c8 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = db
	aL = i
	goto e
u:
	m.G0 = b - -64
	m.StepsLeft = c
	return U
w:
	aV = 0
	cp = m.G1
	if cp == 2 {
		goto W
	}
	aW = aV
X:
	cw = m.G1
	if cw == 2 {
		goto Y
	}
	aX = aV
Z:
	cD = m.G1
	if cD == 0 {
		goto aa
	}
	V = aW
ab:
	cF = m.G1
	aY = 0
	if base.B2i32(cF == aY)|base.B2i32(aX == aY) != 0 {
		goto ac
	}
ad:
	cI = m.G1
	if cI == 0 {
		goto ae
	}
af:
	cT = m.G1
	if cT == 1 {
		W = aN
		X = aO
		Y = aP
		Z = aQ
		aa = aR
		ab = aS
		ac = aT
		ad = aU
		ae = 2
		goto a
	}
	goto x
W:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aW = cv
	goto X
ag:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + aZ
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = V
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + aZ
	goto af
Y:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aX = cC
	goto Z
aa:
	cE = m.G0
	p = cE - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2581
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25259109
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298763
	*(*int32)(unsafe.Add(a, uint32(p))) = 25342388
	V = p
	goto ab
ac:
	m.StepsLeft = c - 1
	cG = Fn12636(m, 28475152, 25402112, V)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ag
	}
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn12489(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12134(m *base.Module, l0 int32, l1 int32) int32 {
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
	var by, aG, P, aH, Q, R, aI, S, T, U, bz, aJ, bA, bB, bC, bD int32
	var aK, bE, aL, aM, aN, aO, aP, aQ, aR, aS, bF, bG, bH, bI, bJ, bK int32
	var l, bL, bM, bN int32
	var bO, aT, aU, bP, bQ int64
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
	bE = m.G1
	if bE == 0 {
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
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aS
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aO
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 32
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
	Fn11590(m, y, k)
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
	aA = 25194696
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
	bO = *(*int64)(unsafe.Add(a, uint32(A)))
	aT = bO ^ base.I64_extend_i32_u(aD)*72340172838076673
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
	bP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bQ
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
	aA = 25228111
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
	Fn11645(m, R, Q, S, T, 256, U, c)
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
	bD = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5805(m, bC, bD)
	a = m.M
	b = m.StepsLeft
	goto G
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return aK & 65535
}
func Fn12312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))))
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
	bd = Fn8912(m, p, k, j)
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
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[94]))))
	af = d + bk
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[94]))))
	ag = bm + af
H:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[94]))))
	ah = ag + bo
G:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[94]))))
	ai = ah + bq
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[94]))))
	aj = ai + bs
E:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[95]))))
	ak = bu + aj
D:
	H = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae-H))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(H)%32))+uint32(_consts[94]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(H)%32))+uint32(_consts[95]))))
	am = bw + (bx + ak)
	if 7474 < uint32(am) {
		h = e
		goto a
	}
	an = am << 2
	v = int32(*(*int16)(unsafe.Add(a, uint32(an)+uint32(_consts[96]))))
	if v < 0 {
		h = e
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[97]))))
	if by != al {
		h = e
		goto a
	}
	ao = c | 1
	ap = v + 28302077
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+28302076+d))))
	if bA != 0 {
		h = e
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[98]))))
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
func Fn12692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var S, bl, g, aw, ax, T, U, bm, ay, l, az, bn, aA, aB, aC, ag int32
	var V, u, W, n, v, aD, aE, ah, w, x, y, z, aF, ai, X, A int32
	var Y, o, B, aG, aH, aj, C, D, E, F, aI, G, aJ, h, H, aK int32
	var p, bo, Z, q, I, ak, al, aL, bp, bq, aM, am, aN, aO, aP, aQ int32
	var aR, aS, aT, i, d, j, c, an, br, aU, J, aV, aW, K, bs, aX int32
	var L, aY, aZ, N, bt, ao, O, a0, a1, P, bu, a2, a3, e, f, k int32
	var bv, aa, ap, bw, a4, a5, a6, a7, aq, ar, ab, r, s, ac, a8, bx int32
	var a9, ba, Q, as, t, bb, bc, bd, at, by, be, bf, bg, ad, bh, au int32
	var ae, bi, bz, bj, bk, R, bA, bB, av int32
	var af int64
	_ = bo
	S = 0
	bl = m.G0
	g = bl - 1056
	m.G0 = g
	af = 0
	*(*int64)(unsafe.Add(b, uint32(g)+1048)) = af
	*(*int64)(unsafe.Add(b, uint32(g)+1040)) = af
	*(*int64)(unsafe.Add(b, uint32(g)+1032)) = af
	*(*int64)(unsafe.Add(b, uint32(g)+1024)) = af
	aw = -1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ax == S {
		goto k
	}
	T = ax
	U = S
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0+U))))
	if bm == 0 {
		av = S
		goto d
	}
	ay = 1
	l = U + ay
	*(*int32)(unsafe.Add(b, uint32(g+T&255<<2))) = l
	az = g + 1024 + int32(uint32(T)>>3)&28
	bn = *(*int32)(unsafe.Add(b, uint32(az)))
	*(*int32)(unsafe.Add(b, uint32(az))) = int32(int64(bn) | int64(ay<<(uint(T)%32)))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(U+(l1+1)))))
	if aA != 0 {
		T = aA
		U = l
		goto l
	}
	if 2 <= uint32(l) {
		goto m
	}
	aB = l
n:
	aC = 1
	G = -1
	aJ = aC
	h = aB
	H = aw
	aK = aC
o:
	p = 1
	bo = base.B2i32(uint32(H+p) < uint32(G+p))
	if uint32(H+p) < uint32(G+p) {
		goto p
	}
	Z = aK
q:
	if uint32(H+p) < uint32(G+p) {
		goto r
	}
	q = H
s:
	I = q + 1
	if I != 0 {
		goto t
	}
u:
	aO = 0
v:
	if aO != 0 {
		goto w
	}
	aR = Z
	aS = h - Z
x:
	aT = 1
	i = h | 63
	d = l0
	j = 0
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(c-d) {
		t = c
		goto g
	}
	an = 0
	if c&3 == an {
		goto h
	}
	if i == 0 {
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if br == 0 {
		goto y
	}
	aU = 1
	J = i - aU
	aV = 0
	aW = base.B2i32(J != aV)
	K = c + aU
	if K&3 == aV {
		e = K
		f = J
		k = aW
		goto a
	}
	if J == 0 {
		e = K
		f = J
		k = aW
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bs == 0 {
		r = K
		s = J
		goto b
	}
	aX = 2
	L = i - aX
	aY = 0
	aZ = base.B2i32(L != aY)
	N = c + aX
	if N&3 == aY {
		e = N
		f = L
		k = aZ
		goto a
	}
	if L == 0 {
		e = N
		f = L
		k = aZ
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bt == 0 {
		r = N
		s = L
		goto b
	}
	ao = 3
	O = i - ao
	a0 = 0
	a1 = base.B2i32(O != a0)
	P = c + ao
	if P&ao == a0 {
		e = P
		f = O
		k = a1
		goto a
	}
	if O == 0 {
		e = P
		f = O
		k = a1
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bu == 0 {
		r = P
		s = O
		goto b
	}
	a2 = 4
	a3 = i - a2
	e = c + a2
	f = a3
	k = base.B2i32(a3 != 0)
a:
	if k == 0 {
		goto i
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bv == 0 {
		ar = e
		ab = f
		goto j
	}
	if uint32(f) < 4 {
		ar = e
		ab = f
		goto j
	}
	aa = e
	ap = f
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = *(*int32)(unsafe.Add(b, uint32(aa)))
	a4 = bw ^ 0
	a5 = -2139062144
	if (16843008-a4|a4)&a5 != a5 {
		r = aa
		s = ap
		goto b
	}
	a6 = 4
	a7 = aa + a6
	aq = ap - a6
	if 3 < uint32(aq) {
		aa = a7
		ap = aq
		goto z
	}
	ar = a7
	ab = aq
j:
	if ab == 0 {
		goto i
	}
	r = ar
	s = ab
b:
	ac = r
	a8 = s
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if 0 == bx {
		goto B
	}
	a9 = 1
	ba = a8 - a9
	if ba != 0 {
		ac = ac + a9
		a8 = ba
		goto A
	}
i:
	Q = 0
C:
	if Q != 0 {
		goto D
	}
	as = c + i
E:
	if Q == 0 {
		t = as
		goto g
	}
	if uint32(Q-d) < uint32(h) {
		av = an
		goto d
	}
	t = as
g:
	bb = 0
	bc = d + h
	bd = 1
	at = int32(*(*uint8)(unsafe.Add(b, uint32(bc-bd))))
	by = *(*int32)(unsafe.Add(b, uint32(g+1024+int32(uint32(at)>>3)&28)))
	if int32(uint32(by)>>(uint(at)%32))&bd == bb {
		d = bc
		j = bb
		c = t
		goto c
	}
	be = *(*int32)(unsafe.Add(b, uint32(g+at<<2)))
	if be != h {
		goto F
	}
	if uint32(j) < uint32(I) {
		goto G
	}
	ad = j
H:
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ad))))
	if bh != 0 {
		goto I
	}
J:
	R = q
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(R+1) <= uint32(j) {
		goto L
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(l1+R))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(R+d))))
	if bA == bB {
		R = R - 1
		goto K
	}
	d = d + aR
	j = aS
	c = t
	goto c
d:
	m.G0 = g + 1056
	m.StepsLeft = a
	return av
m:
	ag = 1
	V = ag
	u = 0
	W = ag
	n = aw
	v = ag
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l1+n+V))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(l1+W))))
	if aD == aE {
		goto N
	}
	if uint32(aE) < uint32(aD) {
		goto O
	}
	ah = 1
	w = u + ah
	x = u
	y = ah
	z = ah
e:
	aF = z + w
	if uint32(aF) < uint32(l) {
		V = z
		u = w
		W = aF
		n = x
		v = y
		goto M
	}
	ai = 1
	X = ai
	A = 0
	Y = ai
	o = -1
	B = ai
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l1+o+X))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l1+Y))))
	if aG == aH {
		goto Q
	}
	if uint32(aG) < uint32(aH) {
		goto R
	}
	aj = 1
	C = A + aj
	D = A
	E = aj
	F = aj
f:
	aI = F + C
	if uint32(aI) < uint32(l) {
		X = F
		A = C
		Y = aI
		o = D
		B = E
		goto P
	}
	G = D
	aJ = E
	h = l
	H = x
	aK = y
	goto o
k:
	aB = S
	goto n
N:
	if V != v {
		w = u
		x = n
		y = v
		z = V + 1
		goto e
	}
	w = u + v
	x = n
	y = v
	z = 1
	goto e
O:
	w = W
	x = n
	y = W - n
	z = 1
	goto e
Q:
	if X != B {
		C = A
		D = o
		E = B
		F = X + 1
		goto f
	}
	C = A + B
	D = o
	E = B
	F = 1
	goto f
R:
	C = Y
	D = o
	E = Y - o
	F = 1
	goto f
p:
	Z = aJ
	goto q
r:
	q = G
	goto s
t:
	ak = l1
	al = l1 + Z
	aL = I
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	aM = bp - bq
	if aM != 0 {
		aO = aM
		goto v
	}
	am = 1
	aN = aL - am
	if aN != 0 {
		ak = ak + am
		al = al + am
		aL = aN
		goto S
	}
	goto u
w:
	aP = h + (q ^ -1)
	if uint32(aP) < uint32(q) {
		goto T
	}
	aQ = aP
U:
	aR = aQ + 1
	aS = 0
	goto x
T:
	aQ = q
	goto U
h:
	e = c
	f = i
	k = base.B2i32(i != an)
	goto a
y:
	r = c
	s = i
	goto b
B:
	Q = ac
	goto C
D:
	as = Q
	goto E
F:
	bf = h - be
	if uint32(j) < uint32(bf) {
		goto V
	}
	bg = j
W:
	d = d + bg
	j = 0
	c = t
	goto c
V:
	bg = bf
	goto W
X:
	d = ae + (aT - I)
	j = 0
	c = t
	goto c
G:
	ad = I
	goto H
I:
	au = ad + (l1 + aT)
	ae = d + ad
	bi = bh
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if bz != bi&255 {
		goto X
	}
	bj = 1
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if bk != 0 {
		au = au + bj
		ae = ae + bj
		bi = bk
		goto Y
	}
	goto J
L:
	av = d
	goto d
}
