package p114

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p104"
	"unsafe"
)

func Fn248(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, Y, Z, aa, ab, ac, o, ad, ae, af, ag, ah, b, E, x, y int32
	var q, ai, aj, ak, al, am, an, ao, F, ap, r, aq, d, e, G, f int32
	var g, s, t, u, v, ar, H, I, as, at, au, av, aw, ax, ay, J int32
	var az, aA, aB, aC, aD, aE, aF, K, aG, aH, j, z, aI, L, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, N, aR, aS, aT, aU, aV, aW, aX, A, B int32
	var C, aY, O, P, Q, k, h, l, i, aZ, R, a0, D, a1, S, T int32
	var U, V, W, a2, a3, a4, a5, a6, a7, p, a8, a9, ba int32
	var w, X int64
	_ = aJ
	n = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	b = l0
	E = n
	x = n
	y = n
	q = n
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	F = n
h:
	ap = m.G1
	if ap != 0 {
		goto i
	}
	r = base.B2i32(b == 0)
j:
	aq = m.G1
	if r|aq == 0 {
		goto k
	}
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(F == H) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	A = r
	B = x
	C = q
c:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	P = y
	Q = C
p:
	k = A
	h = B
	l = P
	i = Q
a:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b = ad
	E = ae
	x = ah
	y = af
	q = ag
	goto f
s:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	m.StepsLeft = c
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	F = ao
	goto h
i:
	r = E
	goto j
k:
	base.MemoryFill(m, b, int32(0), int32(248))
	m.StepsLeft = c - 1
	d = Fn12628(m, 16384)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	if d != 0 {
		goto t
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e + 49152
	m.StepsLeft = c - 1
	f = Fn12628(m, 640)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	if f == 0 {
		A = d
		B = e
		C = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f + 640
	m.StepsLeft = c - 1
	g = Fn12628(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	if g == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g - -64
	m.StepsLeft = c - 1
	s = Fn12628(m, 384)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	if s == 0 {
		k = d
		h = e
		l = g
		i = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s + 384
	m.StepsLeft = c - 1
	t = Fn12628(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	if t == 0 {
		k = d
		h = e
		l = g
		i = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t - -64
	m.StepsLeft = c - 1
	u = Fn12628(m, 192)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	if u == 0 {
		k = d
		h = e
		l = g
		i = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = u + 192
	m.StepsLeft = c - 1
	v = Fn12628(m, 128)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = v
	if v == 0 {
		k = d
		h = e
		l = g
		i = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = v + 128
	m.StepsLeft = c
	return 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d + 16384
	m.StepsLeft = c - 1
	e = Fn12628(m, 49152)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if e != 0 {
		goto u
	}
	A = d
	B = e
	C = q
	goto c
v:
	k = d
	h = e
	l = 0
	i = f
	goto a
l:
	I = 0
	as = m.G1
	if as == 2 {
		goto w
	}
	J = I
x:
	az = m.G1
	if az == 2 {
		goto y
	}
	K = I
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	z = J
B:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(K == L) != 0 {
		goto C
	}
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 1 {
		goto s
	}
	goto m
w:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	J = ay
	goto x
G:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + N
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = z
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + N
	goto F
y:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	K = aF
	goto z
A:
	aH = m.G0
	j = aH - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 179
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16866169
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16909946
	*(*int32)(unsafe.Add(a, uint32(j))) = 16828481
	z = j
	goto B
C:
	m.StepsLeft = c - 1
	aJ = Fn12569(m, 20085776, 17012994, z)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto G
	}
	goto D
E:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 0
	P = O
	Q = O
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c - 1
	Fn12631(m, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	if h != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	R = b + 136
	if i != 0 {
		goto J
	}
	D = l
K:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(R))) = X
	if D == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn12631(m, D)
	a = m.M
	c = m.StepsLeft
	goto b
H:
	m.StepsLeft = c - 1
	Fn12631(m, h)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	Fn12631(m, i)
	a = m.M
	c = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	D = a0
	goto K
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if S != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if T != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if U != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if V != 0 {
		goto R
	}
d:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = 0
	m.StepsLeft = c
	return W
L:
	m.StepsLeft = c - 1
	Fn12631(m, S)
	a = m.M
	c = m.StepsLeft
	goto M
N:
	m.StepsLeft = c - 1
	Fn12631(m, T)
	a = m.M
	c = m.StepsLeft
	goto O
P:
	m.StepsLeft = c - 1
	Fn12631(m, U)
	a = m.M
	c = m.StepsLeft
	goto Q
R:
	m.StepsLeft = c - 1
	Fn12631(m, V)
	a = m.M
	c = m.StepsLeft
	goto d
	goto d
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ba = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10718(m, cK)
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
	c4 = Fn5896(m, w, K)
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
	da = Fn5896(m, B, ak)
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
	dK = Fn10738(m, N, aE, aF)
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
	Fn5150(m, aH)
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
	R = 16950999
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
	ek = Fn9443(m, aM, R, aL, bL)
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
	bT = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10718(m, eC)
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
	eX = Fn5896(m, y, U)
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
	e3 = Fn5896(m, E, aT)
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
	fl = Fn461(m, e, A)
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
	fo = Fn555(m, F)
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
	fr = Fn460(m, aa, X, h)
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
	fL = Fn10738(m, Z, a1, a2)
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
	Fn5150(m, a4)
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
func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ba = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10718(m, cK)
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
	c4 = Fn5896(m, w, K)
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
	da = Fn5896(m, B, ak)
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
	dK = Fn10738(m, N, aE, aF)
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
	Fn5150(m, aH)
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
	R = 16952253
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
	ek = Fn9443(m, aM, R, aL, bL)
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
	bT = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10718(m, eC)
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
	eX = Fn5896(m, y, U)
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
	e3 = Fn5896(m, E, aT)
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
	fl = Fn461(m, e, A)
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
	fo = Fn558(m, F)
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
	fr = Fn460(m, aa, X, h)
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
	fL = Fn10738(m, Z, a1, a2)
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
	Fn5150(m, a4)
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
func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ba = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10718(m, cK)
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
	c4 = Fn5896(m, w, K)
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
	da = Fn5896(m, B, ak)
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
	dK = Fn10738(m, N, aE, aF)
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
	Fn5150(m, aH)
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
	R = 16950999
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
	ek = Fn9443(m, aM, R, aL, bL)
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
	bT = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10718(m, eC)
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
	eX = Fn5896(m, y, U)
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
	e3 = Fn5896(m, E, aT)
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
	fl = Fn461(m, e, A)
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
	fo = Fn559(m, F)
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
	fr = Fn460(m, aa, X, h)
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
	fL = Fn10738(m, Z, a1, a2)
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
	Fn5150(m, a4)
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
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ba = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10718(m, cK)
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
	c4 = Fn5896(m, w, K)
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
	da = Fn5896(m, B, ak)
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
	dK = Fn10738(m, N, aE, aF)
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
	Fn5150(m, aH)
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
	R = 16952603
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
	ek = Fn9443(m, aM, R, aL, bL)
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
	bT = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10718(m, eC)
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
	eX = Fn5896(m, y, U)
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
	e3 = Fn5896(m, E, aT)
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
	fl = Fn461(m, e, A)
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
	fo = Fn560(m, F)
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
	fr = Fn460(m, aa, X, h)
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
	fL = Fn10738(m, Z, a1, a2)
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
	Fn5150(m, a4)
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
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ba = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10718(m, cK)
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
	c4 = Fn5896(m, w, K)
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
	da = Fn5896(m, B, ak)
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
	dK = Fn10738(m, N, aE, aF)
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
	Fn5150(m, aH)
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
	R = 16917988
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
	ek = Fn9443(m, aM, R, aL, bL)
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
	bT = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10718(m, eC)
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
	eX = Fn5896(m, y, U)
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
	e3 = Fn5896(m, E, aT)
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
	fl = Fn461(m, e, A)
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
	fo = Fn563(m, F)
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
	fr = Fn460(m, aa, X, h)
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
	fL = Fn10738(m, Z, a1, a2)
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
	Fn5150(m, a4)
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
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ba = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ba
	cK = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cL = Fn10718(m, cK)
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
	c4 = Fn5896(m, w, K)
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
	da = Fn5896(m, B, ak)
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
	dK = Fn10738(m, N, aE, aF)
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
	Fn5150(m, aH)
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
	R = 16950999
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
	ek = Fn9443(m, aM, R, aL, bL)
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
	bT = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bT
	eC = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	eD = Fn10718(m, eC)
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
	eX = Fn5896(m, y, U)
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
	e3 = Fn5896(m, E, aT)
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
	fl = Fn461(m, e, A)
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
	fo = Fn564(m, F)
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
	fr = Fn460(m, aa, X, h)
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
	fL = Fn10738(m, Z, a1, a2)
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
	Fn5150(m, a4)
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
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	m.StepsLeft = b - 1
	aZ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aZ
	bW = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	m.G0 = at + aY
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ci = Fn5024(m, P, 19481040)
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
	co = Fn9926(m, a6, Q, A+12)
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
	m.StepsLeft = b - 1
	ba = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ba
	cD = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	m.G0 = ay + a9
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c2 = Fn5024(m, e, 19481040)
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
	c7 = Fn9929(m, h, C)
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
	da = Fn9921(m, 0)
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
	df = Fn9927(m, V, C, g)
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
	Fn5119(m, G, 16807703, 0)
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
	dP = Fn7372(m, ae, ag)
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
	dU = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = dU
	aj = i + 16
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4979(m, ai, 16978376, aj)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = dZ
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4979(m, ak, 16978429, s)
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
	ef = Fn692(m, c, f)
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
	Fn689(m, c, f)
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
	eu = Fn581(m, c, aq)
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
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, w, o, p, q, d, r, e, f, g, s, t, u, h, x int32
	var c, i, j, y, v, k int32
	_ = x
	l = 0
	if uint32(l1) <= 14 {
		goto b
	}
	p = l1 - 15
	if 5 < uint32(p) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(p<<2)+uint32(_consts[4])))
	d = 0
	r = q + 4
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	if e != 0 {
		goto d
	}
	j = d
e:
	if uint32(j) < uint32(e) {
		goto f
	}
	v = d
g:
	k = v
a:
	m.StepsLeft = a
	return k
b:
	if uint32(l0) <= 127 {
		goto h
	}
	if 16777215 < uint32(l0) {
		k = l
		goto a
	}
	if base.B2i32(l1 != 12)&base.B2i32(l1&13 != 5) != 0 {
		k = l
		goto a
	}
	o = 8421504
	if l0&o == o {
		goto i
	}
	m.StepsLeft = a
	return base.B2i32(l0&16744576 == 32896)
h:
	n = 1
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(n)%32))+uint32(_consts[3]))))
	m.StepsLeft = a
	return int32(uint32(w)>>(uint(l1)%32)) & n
i:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return -6
d:
	f = e
	g = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = f + g
	t = 1
	u = int32(uint32(s) >> (uint(t) % 32))
	h = *(*int32)(unsafe.Add(b, uint32(r+(s<<2|4))))
	x = base.B2i32(uint32(h) < uint32(l0))
	if uint32(h) < uint32(l0) {
		goto k
	}
	c = g
l:
	if uint32(h) < uint32(l0) {
		goto m
	}
	i = u
n:
	if uint32(c) < uint32(i) {
		f = i
		g = c
		goto j
	}
	j = c
	goto e
k:
	c = u + t
	goto l
m:
	i = f
	goto n
f:
	y = *(*int32)(unsafe.Add(b, uint32(r+j<<3)))
	v = base.B2i32(uint32(y) <= uint32(l0))
	goto g
}
func Fn985(m *base.Module, l0 int32) int32 {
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
	b4 = Fn7561(m, L, 11, 16924530, 3441)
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
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = cA
	goto aE
aF:
	aN = 0
	m.StepsLeft = b - 1
	Fn4979(m, Q, 16849409, aN)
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
	c6 = Fn6217(m, A, A)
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
	Fn9456(m, n)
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
	Fn5120(m, n)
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
		ed = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn4979(m, U, 16849409, bb)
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
	Fn10084(m)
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
	ek = *(*int32)(unsafe.Add(a, _consts[5]))
	am = ek
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4979(m, am, 19361040, 0)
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
	eB = Fn6291(m, s)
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
	Fn988(m, e, W)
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
	eL = Fn12575(m, k, bh, u, v)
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
	eQ = Fn9457(m, aa, ab, C)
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
	eX = Fn12565(m, ac)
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
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ag = 16840167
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
	c = 16840189
a:
	D = c
	goto z
av:
	c = 16839977
	goto a
au:
	c = 16840008
	goto a
at:
	c = 16839694
	goto a
as:
	c = 16839719
	goto a
ar:
	c = 16840059
	goto a
aq:
	c = 16839952
	goto a
ap:
	c = 16839900
	goto a
ao:
	c = 16839665
	goto a
an:
	c = 16839927
	goto a
am:
	c = 16840114
	goto a
al:
	c = 16839488
	goto a
ak:
	c = 16839807
	goto a
aj:
	c = 16839780
	goto a
ai:
	c = 16839834
	goto a
ah:
	c = 16840032
	goto a
ag:
	c = 16839611
	goto a
af:
	c = 16840146
	goto a
ae:
	c = 16839637
	goto a
ad:
	c = 16839560
	goto a
ac:
	c = 16839535
	goto a
ab:
	c = 16840089
	goto a
aa:
	c = 16839512
	goto a
Z:
	c = 16839587
	goto a
Y:
	c = 16839751
	goto a
X:
	c = 16839857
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
	cf = Fn9438(m, E)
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
	ci = Fn10504(m, F)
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
	cz = Fn2265(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(u))) = 16896207
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2179(m, 21, 16826549, u)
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
	dv = Fn12614(m, v)
	a = m.M
	b = m.StepsLeft
	w = bb
	ap = dv
	goto a1
a2:
	m.StepsLeft = b - 1
	dx = Fn9434(m, v, ap)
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
	dB = Fn7552(m, ar, I, an)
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
	N = 16886935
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
	d6 = Fn9885(m, N)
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
	Fn10596(m, L)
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
	eb = Fn10600(m, L, Q, O)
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
	eI = *(*int32)(unsafe.Add(a, _consts[6]))
	U = eI
	goto bx
by:
	bo = 0
	m.StepsLeft = b - 1
	Fn4979(m, U, 16846331, bo)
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
	eO = Fn12614(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eP = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aA = eO
	aB = eP
	aC = eN
	goto bD
bE:
	m.StepsLeft = b - 1
	eR = Fn9412(m, aC, y, aA, aB)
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
	X = 16849614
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
	fl = Fn9885(m, X)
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
	Fn10596(m, W)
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
	fq = Fn10600(m, W, Z, aE)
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
	ac = 16795762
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
	fV = Fn9885(m, ac)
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
	Fn10596(m, ab)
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
	f0 = Fn10600(m, ab, ae, aJ)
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
	Fn5174(m, aN, 6, 10)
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
func Fn2187(m *base.Module, l0 int32, l1 int32) {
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
	Fn2185(m, b, e)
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
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	z = base.B2i32(aV == 0)
	goto y
z:
	if z != 0 {
		ad = z
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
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
	a2 = 20091080
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = a3 - L
	a4 = 20091116
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = ab
	ac = ab
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2185(m, b, d)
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
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	F = base.B2i32(bn == 0)
	goto X
Y:
	if F != 0 {
		ao = F
		ap = u
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bu = 20091080
	bv = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bv - N
	bw = 20091116
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	am = bx - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = am
	an = am
	goto ad
af:
	bz = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2281(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, j, ak, al, am, an, ao, ap, d, L, N int32
	var O, P, Q, aq, ar, as, at, au, av, aw, t, ax, ay, x, i, az int32
	var y, aA, z, aB, aC, b, R, c, k, l, aD, aE, aF, S, aG, A int32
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
	b = x
	R = h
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
	b = y
	R = base.B2i32(aC&4 == 0)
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
	aI = Fn2285(m, l)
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
	aQ = Fn2286(m, l)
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
	aU = Fn2287(m, l)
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
	bw = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[13]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1380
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
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	av = 19319440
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
	c = 19319120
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
	a2 = Fn2470(m, h, o, x, n)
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
	d = 19319136
	goto a
q:
	e = A
	d = 19319152
	goto a
s:
	e = B
	d = 19319168
	goto a
u:
	e = C
	d = 19319184
	goto a
w:
	e = D
	d = 19319200
	goto a
y:
	e = E
	d = 19319216
	goto a
A:
	e = F
	d = 19319232
	goto a
C:
	e = G
	d = 19319248
	goto a
E:
	e = H
	d = 19319264
	goto a
G:
	e = I
	d = 19319280
	goto a
I:
	e = J
	d = 19319296
	goto a
K:
	e = K
	d = 19319312
	goto a
M:
	e = L
	d = 19319328
	goto a
O:
	e = N
	d = 19319344
	goto a
Q:
	e = O
	d = 19319360
	goto a
S:
	e = P
	d = 19319376
	goto a
U:
	e = Q
	d = 19319392
	goto a
W:
	e = R
	d = 19319408
	goto a
Y:
	e = S
	d = 19319424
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
func Fn2653(m *base.Module, l0 int32, l1 int32) {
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
	Fn2185(m, c, d)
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
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	H = base.B2i32(bb == 0)
	goto v
w:
	if H != 0 {
		ao = H
		S = g
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bi = 20091080
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ak - R
	bj = 20091116
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	al = bk - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = al
	am = al
	an = ak
	goto B
D:
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bz = Fn2210(m, c, s)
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
	bD = Fn2194(m, s)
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
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	C = aD
	O = base.B2i32(bG == 0)
	goto T
U:
	if O != 0 {
		aG = O
		goto aa
	}
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bN = 20091080
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bO - Y
	bP = 20091116
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = bQ - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = aE
	aF = aE
	goto Z
ab:
	bS = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bs = Fn2197(m, B, q)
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
	bA = Fn2798(m, b, i, E)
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
func Fn3064(m *base.Module, l0 int32, l1 int32) {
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
	Fn3285(m, y, p)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1420
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1448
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
	a7 = Fn2409(m, B, q)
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
	Fn2185(m, e, d)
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
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	F = base.B2i32(bk == 0)
	goto H
I:
	if F != 0 {
		aq = F
		L = r
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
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
	br = 20091080
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = am - K
	bs = 20091116
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	an = bt - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = an
	ao = an
	ap = am
	goto N
P:
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn3290(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = Fn3226(m, al, d, j, -1)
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
	bq = Fn2457(m, k, j)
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
	bu = base.B2i32(ar != 1390)
	if ar != 1390 {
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
	bB = Fn3334(m, c, H)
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
	bG = Fn3334(m, c, J)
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
	bO = Fn3334(m, c, O)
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
	bW = Fn2952(m, c, d)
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
func Fn3292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aZ = Fn2210(m, o, I)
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
	Fn2186(m, o, g)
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
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&7<<1)+uint32(_consts[14]))))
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
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bx = Fn2210(m, v, 53)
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
	bZ = Fn3266(m, i, c, P)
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
	b6 = Fn3266(m, Q, c, an)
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
func Fn3431(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bN = Fn2203(m, h, az)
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
	cb = Fn2203(m, K, L)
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
	cv = Fn2258(m, o, 16863745, -1, aO, 0)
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
	cA = Fn2194(m, C)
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
	Fn2343(m, s, i, c, aZ, 1373)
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
	Fn2259(m, I)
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
	Fn2254(m, ao, 16779118, 0)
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
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2259(m, d)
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
	bZ = Fn2255(m, d, i, 0)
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
	co = Fn2203(m, f, Z)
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
	cM = Fn2203(m, L, N)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[7]))
	O = base.B2i32(c4 == 0)
	goto P
Q:
	if O != 0 {
		a7 = O
		goto W
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[8]))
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
	db = 20091080
	dc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = dc - al
	dd = 20091116
	de = *(*int32)(unsafe.Add(a, _consts[10]))
	a5 = de - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = a5
	a6 = a5
	goto V
X:
	dg = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn3588(m *base.Module, l0 int32) {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	y = base.B2i32(a5 == 0)
	goto N
O:
	if y != 0 {
		ak = y
		A = o
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bc = 20091080
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bd - O
	be = 20091116
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = bf - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = ai
	aj = ai
	goto T
V:
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	E = base.B2i32(bu == 0)
	goto ak
al:
	if E != 0 {
		ax = E
		G = p
		goto ar
	}
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bB = 20091080
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bC - S
	bD = 20091116
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	av = bE - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = av
	aw = av
	goto aq
as:
	bG = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[7]))
	I = base.B2i32(bN == 0)
	goto t
u:
	if I != 0 {
		aD = I
		aE = H
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bU = 20091080
	bV = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bV - V
	bW = 20091116
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = aB
	aC = aB
	goto z
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn3808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = Fn3629(m, A, J, B, b, C)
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
	Fn3809(m, o, b, d)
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
	bE = Fn3806(m, o, W, b, F)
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
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, b, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, r, s, E, V, W, t int32
	var u, X, F, au, av, Y, Z, aa, ab, aw, ac, ad, ae, bk, bl, bm int32
	var bn, bo, bp, bq, G, br, bs, v, H, bt, I, e, w, bu, ax, bv int32
	var bw, x, bx, by, af, J, bz, ay, az, aA, aB, aC, k, aD, aE, aF int32
	var g, h, p, aG, aH, bA, bB, q, K, L, i, y, bC, bD, aI, bE int32
	var j, bF, bG, z, bH, bI, aJ, aK, bJ, bK, bL, N, O, P, Q, bM int32
	var bN, bO, ag, bP, bQ, aL, aM, aN, aO, aP, aQ, l, A, n, o, B int32
	var bR, bS, bT, R, S, C, T, bU, bV, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, bW, bX, bY, bZ, b0, b1, c, b2, b3, b4 int32
	var aR, b5, b6, ar, aS, U, D, aT, as, aU, aV, at int64
	f = 0
	aR = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	r = l0
	s = l1
	E = l2
	V = l3
	W = l4
	t = l5
	u = l6
	X = l7
	F = l8
	au = f
	av = f
	Y = f
	Z = f
	aa = f
	ab = f
	ar = aR
	aw = f
	ac = f
	ad = f
	aS = aR
	ae = f
e:
	bk = m.G1
	if bk == 2 {
		goto f
	}
	G = f
g:
	br = m.G1
	if br == 0 {
		goto h
	}
	I = au
	e = av
	w = aw
	U = aS
i:
	bu = m.G1
	ax = 0
	if base.B2i32(bu == ax)|base.B2i32(G == ax) != 0 {
		goto j
	}
	x = Z
k:
	bx = m.G1
	if bx == 0 {
		goto l
	}
	af = I
	J = ab
m:
	bz = m.G1
	if bz == 0 {
		goto n
	}
	az = af
	aA = J
	D = ar
	aB = w
	aC = ac
o:
	k = az
	aD = Y
	aE = x
	aF = aa
	g = aA
	h = aB
	p = aC
	aG = ad
	aH = ae
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bA = m.G1
	if bA == 0 {
		goto q
	}
	q = aD
	K = aE
	L = aF
	i = aG
	y = aH
r:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(G == 1) != 0 {
		goto s
	}
	j = K
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	N = k
	O = q
	P = L
	Q = i
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(G == 2) != 0 {
		goto w
	}
	ag = N
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	aN = ag
	aO = O
	aP = g
	aQ = h
z:
	l = aN
	A = aO
	n = aP
	o = aQ
	B = Q
a:
	bR = m.G1
	if bR == 0 {
		goto A
	}
B:
	R = l
	S = j
	C = n
	T = o
b:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 92
	a0 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = a1
	s = bj
	E = a2
	V = a3
	W = a4
	t = a5
	u = a6
	X = a7
	F = a8
	au = a9
	av = ba
	Y = bb
	Z = bc
	aa = bd
	ab = be
	ar = b5
	aw = bf
	ac = bg
	ad = bh
	aS = b6
	ae = bi
	goto e
c:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aq
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ap
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 92
	m.StepsLeft = d
	return 0
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	G = bq
	goto g
h:
	bs = m.G0
	v = bs - 16
	m.G0 = v
	H = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	bt = *(*int32)(unsafe.Add(a, uint32(r)+32))
	I = bt
	e = v
	w = H
	U = base.I64_extend_i32_s(u)
	goto i
j:
	m.StepsLeft = d - 1
	bv = m.T0[I].(func(*base.Module, int32, int32) int32)(m, s, e)
	a = m.M
	d = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ah = I
		ai = Y
		aj = Z
		ak = aa
		al = ab
		at = ar
		am = w
		an = ac
		ao = ad
		ap = ae
		aq = 0
		goto c
	}
	x = bv
	goto k
l:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	af = base.B2i32(0 < by)
	J = -1
	goto m
n:
	if af == 0 {
		goto D
	}
	ay = 0
	if x != 0 {
		R = ay
		S = x
		C = J
		T = w
		goto b
	}
	az = ay
	aA = -1
	D = U + base.I64_extend_i32_s(t)
	aB = 0
	aC = 1
	goto o
D:
	R = 0
	S = x
	C = J
	T = w
	goto b
q:
	bB = *(*int32)(unsafe.Add(a, uint32(r)+36))
	q = e + 8
	K = p - 1
	L = e + 12
	i = e + 4
	y = bB
	goto r
s:
	m.StepsLeft = d - 1
	bD = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, s, K, L, q, i)
	a = m.M
	d = m.StepsLeft
	aI = 1
	bE = m.G1
	if bE == aI {
		ah = k
		ai = q
		aj = K
		ak = L
		al = g
		at = D
		am = h
		an = p
		ao = i
		ap = y
		aq = aI
		goto c
	}
	j = bD
	goto t
u:
	if j != 0 {
		l = k
		A = q
		n = g
		o = h
		B = i
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG != W {
		l = k
		A = q
		n = g
		o = h
		B = i
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = base.B2i32(z < t)
	if z < t {
		l = k
		A = bH
		n = g
		o = h
		B = i
		goto a
	}
	bI = base.B2i32(D <= base.I64_extend_i32_s(z))
	if D <= base.I64_extend_i32_s(z) {
		l = k
		A = bI
		n = g
		o = h
		B = i
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = aJ + V
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(r)+28))
	N = aJ
	O = bL
	P = z
	Q = bJ
	goto v
w:
	m.StepsLeft = d - 1
	bN = m.T0[O].(func(*base.Module, int32, int32) int32)(m, s, N)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		ah = N
		ai = O
		aj = j
		ak = P
		al = g
		at = D
		am = h
		an = p
		ao = Q
		ap = y
		aq = 2
		goto c
	}
	ag = bN
	goto x
y:
	bQ = base.B2i32(g < 0)
	if g < 0 {
		goto E
	}
	aL = g
F:
	if Q != 0 {
		goto G
	}
	aM = 1000
H:
	aN = ag + P
	aO = bQ
	aP = aL
	aQ = h + aM
	goto z
E:
	aL = P
	goto F
G:
	aM = 1
	goto H
A:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if bS <= p {
		R = l
		S = j
		C = n
		T = o
		goto b
	}
	bT = base.B2i32(j == 0)
	if j == 0 {
		k = l
		aD = A
		aE = j
		aF = bT
		g = n
		h = o
		p = p + 1
		aG = B
		aH = y
		goto p
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	if F != 0 {
		goto I
	}
J:
	m.G0 = e + 16
	m.StepsLeft = d
	return S
I:
	bV = base.I32_div_s(u+C-R, int32(-2))
	aT = base.I64_extend_i32_s(C + bV)
	if base.I64_extend_i32_s(E) < U+aT {
		goto K
	}
	as = aT
L:
	aU = 0
	if aU < as {
		goto M
	}
	aV = aU
N:
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aV)
	goto J
K:
	as = base.I64_extend_i32_s(E - u)
	goto L
M:
	aV = as
	goto N
}
func Fn4040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX, aY, aZ, n, e, c int32
	var at, au, N, a0, a1, a2, a3, a4, a5, a6, d, a7, a8, av, w, q int32
	var a9, X, Y, x, O, ba, aw, Z, bb, ax, bc, bd, ay, P, s, f int32
	var be, Q, bf, bg, bh, az, bi, aA, y, bj, aB, R, o, bk, z, bl int32
	var bm, bn, aa, bo, A, S, bp, bq, br, B, bs, bt, bu, ab, bv, ac int32
	var ad, g, bw, aC, bx, aD, T, t, p, by, bz, bA, C, bB, bC, bD int32
	var U, D, bE, bF, bG, ae, bH, aE, af, ag, bI, ah, ai, aj, bJ, bK int32
	var bL, aF, ak, al, V, bM, bN, bO, aG, u, E, F, G, bP, H, I int32
	var J, K, bQ, bR, bS, am, aH, aI, aJ, bT, aK, bU, bV, bW, bX, bY int32
	var an, bZ, b0, b1, W, ao, ap, b2, b3, b4, b5, b6, b7, b8, aq, b9 int32
	var aL, ca, cb, ar, cc, aM, cd, ce, aN, aO, cf, cg, ch, ci, cj, ck int32
	var as, cl, cm, cn, co, cp, h, i, j, k, l, cq, cr, cs, ct, cu int32
	var cv, v, cw, cx, cy int32
	L = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	n = l0
	e = l1
	c = l2
	at = L
	au = L
	N = L
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	d = L
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	w = at
	q = au
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	x = w
	O = N
l:
	ba = m.G1
	if x != 0 {
		goto m
	}
	aw = 1
n:
	Z = 0
	bb = m.G1
	if base.B2i32(bb == Z)|base.B2i32(d == Z) != 0 {
		goto o
	}
	ax = Z
p:
	if ax != 0 {
		goto q
	}
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	P = n
	s = x
	f = O
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	Q = P
v:
	bf = m.G1
	if bf|Q != 0 {
		goto w
	}
	y = s >> 1
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	R = e
	o = s
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	z = R
B:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aa = y
D:
	bo = m.G1
	if bo == 0 {
		u = aa
		E = z
		F = o
		G = f
		goto b
	}
	A = aa
	S = z
E:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	B = S
G:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	ab = A
I:
	bv = m.G1
	if bv == 0 {
		u = ab
		E = B
		F = o
		G = f
		goto b
	}
	ac = ab
	ad = B
	g = o
J:
	bw = m.G1
	if bw == 0 {
		goto K
	}
	T = ac
	t = ad
	p = f
L:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	C = T
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	U = C
	D = t
P:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
	ae = U
R:
	bH = m.G1
	if bH == 0 {
		u = ae
		E = D
		F = g
		G = p
		goto b
	}
	aE = ae
	af = D
	ag = p
S:
	bI = m.G1
	if bI == 0 {
		ak = af
		al = ag
		V = g >> 1
		goto T
	}
	ah = aE
	ai = af
	aj = ag
U:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
	aF = ah
W:
	ak = ai
	al = aj
	V = aF
T:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
	aG = V
Y:
	u = aG
	E = ak
	F = g
	G = al
b:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
	H = u
	I = E
	J = F
	K = G
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	am = H
	aH = I
	aI = J
	aJ = K
ad:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 10) != 0 {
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
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = aU
	e = aZ
	c = aV
	at = aW
	au = aX
	N = aY
	goto f
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = l
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	d = a6
	goto h
i:
	a8 = m.G0
	av = a8 - 16
	m.G0 = av
	w = base.B2i32(c == 0)
	q = av
	goto j
k:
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
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = X & 2048
	if Y != 0 {
		H = n
		I = e
		J = X
		K = Y
		goto c
	}
	x = base.B2i32(X&16415 != 16389)
	O = Y
	goto l
m:
	aw = ba
	goto n
o:
	ax = aw
	goto p
q:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		h = n
		i = e
		j = x
		k = O
		l = 0
		goto a
	}
	goto r
s:
	if uint32(n-3) <= 4294967293 {
		am = n
		aH = e
		aI = x
		aJ = O
		goto ad
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	P = base.B2i32(n != 2)
	s = ay
	f = ay & 1
	goto t
u:
	if P != 0 {
		ac = P
		ad = e
		g = s
		goto J
	}
	Q = base.B2i32(f == 0)
	goto v
w:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 1) != 0 {
		goto ah
	}
	aA = Q
ai:
	y = aA
	goto x
ah:
	m.StepsLeft = b - 1
	bh = Fn7346(m, s)
	a = m.M
	b = m.StepsLeft
	az = 1
	bi = m.G1
	if bi == az {
		h = Q
		i = e
		j = s
		k = f
		l = az
		goto a
	}
	aA = bh
	goto ai
y:
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	R = aB
	o = base.B2i32(aB&1 == 0)
	goto z
A:
	if o != 0 {
		A = y
		S = R
		goto E
	}
	z = R >> 1
	goto B
C:
	m.StepsLeft = b - 1
	bm = Fn4081(m, c, y, z)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		h = y
		i = z
		j = o
		k = f
		l = 2
		goto a
	}
	aa = bm
	goto D
F:
	m.StepsLeft = b - 1
	bq = Fn7346(m, S)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		h = A
		i = S
		j = o
		k = f
		l = 3
		goto a
	}
	B = bq
	goto G
H:
	m.StepsLeft = b - 1
	bt = Fn4081(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		h = A
		i = B
		j = o
		k = f
		l = 4
		goto a
	}
	ab = bt
	goto I
K:
	if f != 0 {
		aE = ac
		af = ad
		ag = f
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&8192 != 0 {
		goto aj
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aD = bx
ak:
	T = aD
	t = q + 12
	p = q + 8
	goto L
aj:
	aD = int32(uint32(aC)>>15) & 127
	goto ak
M:
	m.StepsLeft = b - 1
	bz = Fn8495(m, g, t, p, T, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = T
		i = t
		j = g
		k = p
		l = 5
		goto a
	}
	C = bz
	goto N
O:
	switch C - 2 {
	case 0:
		u = C
		E = t
		F = g
		G = p
		goto b
	default:
		ah = C
		ai = t
		aj = p
		goto U
	case 4:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	U = bD
	D = bC
	goto P
Q:
	m.StepsLeft = b - 1
	bF = Fn4081(m, c, U, D)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = U
		i = D
		j = g
		k = p
		l = 6
		goto a
	}
	ae = bF
	goto R
V:
	m.StepsLeft = b - 1
	bK = Fn7346(m, g)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		h = ah
		i = ai
		j = g
		k = aj
		l = 7
		goto a
	}
	aF = bK
	goto W
X:
	m.StepsLeft = b - 1
	bN = Fn3975(m, c, V)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = V
		i = ak
		j = g
		k = al
		l = 8
		goto a
	}
	aG = bN
	goto Y
Z:
	m.G0 = q + 16
	m.StepsLeft = b
	return u
aa:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		h = H
		i = I
		j = J
		k = K
		l = 9
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aK = 2
	bU = m.G1
	if bU == aK {
		goto al
	}
	W = am
	ao = 1
	ap = aK
am:
	b2 = m.G1
	if b2 == 2 {
		goto an
	}
	aq = 0
ao:
	b9 = m.G1
	aL = 0
	if base.B2i32(b9 == aL)|base.B2i32(aq == aL) != 0 {
		goto ap
	}
	ar = W
aq:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(aq == 1) != 0 {
		goto ar
	}
as:
	ce = m.G1
	if ce == 0 {
		goto at
	}
au:
	co = m.G1
	if co == 1 {
		h = am
		i = aH
		j = aI
		k = aJ
		l = 10
		goto a
	}
	goto af
al:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	b0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	W = bZ
	ao = b0
	ap = b1
	goto am
d:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aO
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aN
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	goto au
an:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aq = b8
	goto ao
ap:
	m.StepsLeft = b - 1
	ca = Fn10738(m, W, ao, ap)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aN = W
		aO = 0
		goto d
	}
	ar = ca
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5150(m, ar)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cd = m.G1
	if cd == aM {
		aN = ar
		aO = aM
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bE, bF, bG, bH, bI, e, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, n, j, c, aQ, aR, o, p, aS, ah, q, bT, bU, bV, bW, bX int32
	var bY, bZ, r, b0, b1, aT, aU, b2, aV, E, k, s, b3, aW, b4, aX int32
	var ai, aY, b5, b6, F, t, d, b7, G, b8, aZ, aj, b9, a0, u, ca int32
	var cb, cc, cd, ce, v, cf, cg, ch, ci, cj, w, l, a1, a2, ak, ck int32
	var cl, cm, cn, co, cp, cq, H, cr, cs, a3, ct, cu, al, h, cv, I int32
	var cw, a4, cx, cy, J, cz, cA, K, cB, cC, a5, cD, am, cE, cF, cG int32
	var an, ao, ap, cH, a6, cI, cJ, cK, aq, ar, as, at, au, cL, cM, cN int32
	var cO, cP, cQ, x, cR, cS, cT, cU, cV, a7, a8, a9, y, L, N, ba int32
	var z, bb, cW, bc, cX, cY, bd, cZ, be, O, av, P, A, c0, aw, c1 int32
	var c2, ax, c3, ay, bf, c4, bg, az, aA, bh, bi, aB, c5, bj, bk, B int32
	var bl, Q, R, bm, C, bn, c6, aC, c7, c8, bo, c9, S, T, U, V int32
	var da, db, dc, aD, dd, aE, bp, de, aF, bq, br, aG, bs, bt, aH, bu int32
	var df, bv, dg, dh, di, dj, dk, aI, dl, dm, dn, W, aJ, aK, do, dp int32
	var dq, dr, ds, dt, du, aL, dv, bw, dw, dx, aM, dy, bx, dz, dA, by int32
	var bz, dB, dC, dD, dE, dF, dG, aN, dH, dI, dJ, dK, dL, aO, D, dM int32
	var dN, aP, bA, dO, bB, dP, bC, X, dQ, bD, i, dR, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, dS, dT, dU, dV, dW, dX, f, dY, dZ, d0 int32
	_ = cI
	g = 0
	bE = m.G1
	if bE == 2 {
		goto h
	}
	n = l0
	j = l1
	c = l2
	aQ = g
	aR = g
	o = g
	p = g
	aS = g
	ah = g
	q = g
i:
	bT = m.G1
	if bT == 2 {
		goto j
	}
	r = g
k:
	b0 = m.G1
	if b0 == 0 {
		goto l
	}
	E = aQ
	k = aR
	s = aS
m:
	b3 = m.G1
	if b3 == 0 {
		goto n
	}
	F = n
	t = E
	d = ah
o:
	b7 = m.G1
	if b7 == 0 {
		goto p
	}
	G = F
q:
	b8 = m.G1
	if G != 0 {
		goto r
	}
	aZ = 1
s:
	aj = 0
	b9 = m.G1
	if base.B2i32(b9 == aj)|base.B2i32(r == aj) != 0 {
		goto t
	}
	a0 = aj
u:
	if a0 != 0 {
		goto v
	}
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	a8 = G
	a9 = k
	y = p
	L = q
y:
	N = a8
	ba = t
	z = a9
	bb = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto A
	}
	O = N
	av = ba
	P = z
	A = bb
B:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
	ax = av
D:
	c3 = m.G1
	if c3 == 0 {
		goto E
	}
	bf = ax
F:
	c4 = m.G1
	if c4 == 0 {
		X = d
		goto c
	}
	bg = O
	az = bf
	aA = P
	bh = A
	bi = y
	aB = L
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	bk = bg
	B = j
	bl = aA
	Q = bi
I:
	R = bk
	bm = az
	C = bl
	bn = bh
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	S = R
	T = bm
	U = C
	V = bn
L:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(r == 2) != 0 {
		goto M
	}
	aD = T
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	bp = aD
P:
	de = m.G1
	if de == 0 {
		X = d
		goto c
	}
	aF = S
	bq = B
	br = bp
	aG = U
	bs = V
	bt = Q
	aH = d
	bu = aB
Q:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(r == 3) != 0 {
		goto R
	}
S:
	dL = m.G1
	if dL == 0 {
		goto T
	}
	aO = aG
	D = aH
U:
	dM = m.G1
	if dM == 0 {
		goto V
	}
	X = D
c:
	dQ = m.G1
	if dQ != 0 {
		goto W
	}
	bD = 0
X:
	i = bD
a:
	dR = m.G1
	if dR == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = bJ
	j = bS
	c = bK
	aQ = bL
	aR = bM
	o = bN
	p = bO
	aS = bP
	ah = bQ
	q = bR
	goto i
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ag
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = af
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 40
	m.StepsLeft = b
	return 0
j:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	r = bZ
	goto k
l:
	b1 = m.G0
	aT = b1 - 16
	m.G0 = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&8192 != 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = b2
aa:
	E = base.B2i32(2 <= uint32(n))
	k = aV
	s = aT
	goto m
Z:
	aV = int32(uint32(aU)>>15) & 127
	goto aa
n:
	if E != 0 {
		aF = n
		bq = j
		br = E
		aG = k
		bs = o
		bt = p
		aH = ah
		bu = q
		goto Q
	}
	aW = 6
	if k == 0 {
		i = aW
		goto a
	}
	b4 = m.G0
	aX = 16
	ai = b4 - aX
	m.G0 = ai
	m.StepsLeft = b - 1
	aY = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aY
	b5 = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	b6 = Fn10719(m, b5)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aX
	F = base.B2i32(n == 0)
	t = base.B2i32(b6 != 0)
	d = aW
	goto o
p:
	if F != 0 {
		bg = F
		az = t
		aA = k
		bh = o
		bi = p
		aB = q
		goto G
	}
	G = base.B2i32(t == 0)
	goto q
r:
	aZ = b8
	goto s
t:
	a0 = aZ
	goto u
v:
	u = 0
	ca = m.G1
	if ca == 2 {
		goto ab
	}
	w = 16899792
	l = u
	a1 = u
	a2 = u
	ak = u
ac:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	H = u
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	al = a1
	h = a2
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	I = al
ai:
	cw = m.G1
	a4 = 0
	if base.B2i32(cw == a4)|base.B2i32(H == a4) != 0 {
		goto aj
	}
	J = I
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	K = ak
am:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(H == 1) != 0 {
		goto an
	}
	am = l
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
	an = w
	ao = am
	ap = J
aq:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(H == 2) != 0 {
		goto ar
	}
e:
	cK = m.G1
	if cK == 0 {
		goto as
	}
f:
	cU = m.G1
	if cU == 1 {
		Y = G
		Z = j
		aa = t
		ab = k
		ac = o
		ad = p
		ae = d
		af = q
		ag = 0
		goto b
	}
	goto w
ab:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = cf
	l = cj
	a1 = cg
	a2 = ch
	ak = ci
	goto ac
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = au
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = at
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	goto f
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	H = cq
	goto ae
af:
	cs = m.G0
	a3 = cs - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	ct = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	al = base.B2i32(cu == 2)
	h = a3
	goto ag
ah:
	if al != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	I = h + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	cx = Fn11036(m, I)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aq = w
		ar = l
		as = I
		at = ak
		au = 0
		goto d
	}
	J = cx
	goto ak
al:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = cA
	goto am
an:
	m.StepsLeft = b - 1
	cC = Fn4987(m, 0, J, K, w, l)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cD = m.G1
	if cD == a5 {
		aq = w
		ar = l
		as = J
		at = K
		au = a5
		goto d
	}
	am = cC
	goto ao
ap:
	cF = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	cG = *(*int32)(unsafe.Add(a, _consts[17]))
	an = cF
	ao = cG
	ap = h + 12
	goto aq
ar:
	a6 = 1
	m.StepsLeft = b - 1
	cI = Fn10891(m, an, ao, a6, ap)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a6 {
		aq = an
		ar = ao
		as = ap
		at = K
		au = 2
		goto d
	}
	goto e
as:
	m.G0 = h + 16
	goto f
x:
	a7 = 0
	a8 = a7
	a9 = a7
	y = c + 12
	L = c + 20
	goto y
A:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&8192 == 0 {
		goto at
	}
	if uint32(int32(uint32(bc)>>15)&127) <= uint32(z) {
		i = d
		goto a
	}
	bd = y
au:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(N+bd)))
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	O = N + 4
	av = be
	P = z + 1
	A = cZ
	goto B
at:
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	if cX <= z {
		i = d
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	bd = cY
	goto au
C:
	aw = 1
	m.StepsLeft = b - 1
	c1 = Fn10772(m, A, 141, aw, s)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aw {
		Y = O
		Z = j
		aa = av
		ab = P
		ac = A
		ad = y
		ae = d
		af = L
		ag = aw
		goto b
	}
	ax = c1
	goto D
E:
	ay = ax & -3
	if ay != 0 {
		N = O
		ba = ay
		z = P
		bb = A
		goto z
	}
	bf = ay
	goto F
H:
	if az == 0 {
		aO = aA
		D = d
		goto U
	}
	bj = 0
	bk = bj
	B = c + 12
	bl = bj
	Q = c + 20
	goto I
K:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&8192 == 0 {
		goto av
	}
	if uint32(int32(uint32(aC)>>15)&127) <= uint32(C) {
		i = d
		goto a
	}
	bo = B
aw:
	c9 = *(*int32)(unsafe.Add(a, uint32(R+bo)))
	S = R + 4
	T = c9
	U = C + 1
	V = aC
	goto L
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if c7 <= C {
		i = d
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = c8
	goto aw
M:
	m.StepsLeft = b - 1
	db = Fn10971(m, T)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		Y = S
		Z = B
		aa = T
		ab = U
		ac = V
		ad = Q
		ae = d
		af = aB
		ag = 2
		goto b
	}
	aD = db
	goto N
O:
	aE = aD & -3
	if aE != 0 {
		R = S
		bm = aE
		C = U
		bn = V
		goto J
	}
	bp = aE
	goto P
R:
	bv = 0
	dg = m.G1
	if dg == 2 {
		goto ax
	}
	W = aF
	aJ = bv
	aK = 1
ay:
	do = m.G1
	if do == 2 {
		goto az
	}
	aL = bv
aA:
	dv = m.G1
	bw = 0
	if base.B2i32(dv == bw)|base.B2i32(aL == bw) != 0 {
		goto aB
	}
	aM = W
aC:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aL == 1) != 0 {
		goto aD
	}
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
aG:
	dK = m.G1
	if dK == 1 {
		Y = aF
		Z = bq
		aa = br
		ab = aG
		ac = bs
		ad = bt
		ae = aH
		af = bu
		ag = 3
		goto b
	}
	goto S
ax:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aI)))
	dm = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	W = dl
	aJ = dm
	aK = dn
	goto ay
g:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bz
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = by
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aK
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	goto aG
az:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aL = du
	goto aA
aB:
	m.StepsLeft = b - 1
	dw = Fn10738(m, W, aJ, aK)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		by = W
		bz = 0
		goto g
	}
	aM = dw
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5150(m, aM)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dz = m.G1
	if dz == bx {
		by = aM
		bz = bx
		goto g
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aO <= 0 {
		i = D
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 0
	bA = aO
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN&8192 != 0 {
		goto aI
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bB = dO
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(bB+aP)))
	if dP&-3 == 0 {
		X = D
		goto c
	}
	bC = bA - 1
	if bC != 0 {
		aP = aP + 4
		bA = bC
		goto aH
	}
	i = D
	goto a
aI:
	bB = c + 12
	goto aJ
W:
	bD = X
	goto X
Y:
	m.G0 = s + 16
	m.StepsLeft = b
	return i
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bE, bF, bG, bH, bI, e, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, n, j, c, aO, aP, o, p, aQ, aj, q, bT, bU, bV, bW, bX int32
	var bY, bZ, r, b0, b1, aR, aS, b2, aT, E, k, s, b3, aU, b4, aV int32
	var ak, aW, b5, b6, F, t, d, b7, G, b8, aX, al, b9, aY, u, ca int32
	var cb, cc, cd, ce, v, cf, cg, ch, ci, cj, w, l, aZ, a0, am, ck int32
	var cl, cm, cn, co, cp, cq, H, cr, cs, a1, ct, cu, an, h, cv, I int32
	var cw, a2, cx, cy, J, cz, cA, K, cB, cC, a3, cD, ao, cE, cF, cG int32
	var ap, aq, ar, cH, a4, cI, cJ, cK, as, at, au, av, aw, cL, cM, cN int32
	var cO, cP, cQ, x, cR, cS, cT, cU, cV, a5, a6, a7, y, L, N, a8 int32
	var z, a9, cW, ba, cX, cY, bb, cZ, bc, O, ax, P, A, c0, ay, c1 int32
	var c2, Q, c3, bd, be, c4, bf, az, aA, bg, bh, aB, c5, bi, bj, B int32
	var bk, R, S, bl, C, bm, c6, aC, c7, c8, bn, c9, T, U, V, W int32
	var da, db, dc, X, dd, bo, bp, de, aD, bq, br, aE, bs, bt, aF, bu int32
	var df, bv, dg, dh, di, dj, dk, aG, dl, dm, dn, Y, aH, aI, do, dp int32
	var dq, dr, ds, dt, du, aJ, dv, bw, dw, dx, aK, dy, bx, dz, dA, by int32
	var bz, dB, dC, dD, dE, dF, dG, aL, dH, dI, dJ, dK, dL, aM, D, dM int32
	var dN, aN, bA, dO, bB, dP, bC, Z, dQ, bD, i, dR, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, dS, dT, dU, dV, dW, dX, f, dY, dZ, d0 int32
	_ = cI
	g = 0
	bE = m.G1
	if bE == 2 {
		goto h
	}
	n = l0
	j = l1
	c = l2
	aO = g
	aP = g
	o = g
	p = g
	aQ = g
	aj = g
	q = g
i:
	bT = m.G1
	if bT == 2 {
		goto j
	}
	r = g
k:
	b0 = m.G1
	if b0 == 0 {
		goto l
	}
	E = aO
	k = aP
	s = aQ
m:
	b3 = m.G1
	if b3 == 0 {
		goto n
	}
	F = n
	t = E
	d = aj
o:
	b7 = m.G1
	if b7 == 0 {
		goto p
	}
	G = F
q:
	b8 = m.G1
	if G != 0 {
		goto r
	}
	aX = 1
s:
	al = 0
	b9 = m.G1
	if base.B2i32(b9 == al)|base.B2i32(r == al) != 0 {
		goto t
	}
	aY = al
u:
	if aY != 0 {
		goto v
	}
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	a6 = G
	a7 = k
	y = p
	L = q
y:
	N = a6
	a8 = t
	z = a7
	a9 = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto A
	}
	O = N
	ax = a8
	P = z
	A = a9
B:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
	Q = ax
D:
	c3 = m.G1
	if c3 == 0 {
		goto E
	}
	be = Q
F:
	c4 = m.G1
	if c4 == 0 {
		Z = d
		goto c
	}
	bf = O
	az = be
	aA = P
	bg = A
	bh = y
	aB = L
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	bj = bf
	B = j
	bk = aA
	R = bh
I:
	S = bj
	bl = az
	C = bk
	bm = bg
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	T = S
	U = bl
	V = C
	W = bm
L:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(r == 2) != 0 {
		goto M
	}
	X = U
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	bp = X
P:
	de = m.G1
	if de == 0 {
		Z = d
		goto c
	}
	aD = T
	bq = B
	br = bp
	aE = V
	bs = W
	bt = R
	aF = d
	bu = aB
Q:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(r == 3) != 0 {
		goto R
	}
S:
	dL = m.G1
	if dL == 0 {
		goto T
	}
	aM = aE
	D = aF
U:
	dM = m.G1
	if dM == 0 {
		goto V
	}
	Z = D
c:
	dQ = m.G1
	if dQ != 0 {
		goto W
	}
	bD = 0
X:
	i = bD
a:
	dR = m.G1
	if dR == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = bJ
	j = bS
	c = bK
	aO = bL
	aP = bM
	o = bN
	p = bO
	aQ = bP
	aj = bQ
	q = bR
	goto i
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ai
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ah
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 40
	m.StepsLeft = b
	return 0
j:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	r = bZ
	goto k
l:
	b1 = m.G0
	aR = b1 - 16
	m.G0 = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&8192 != 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aT = b2
aa:
	E = base.B2i32(2 <= uint32(n))
	k = aT
	s = aR
	goto m
Z:
	aT = int32(uint32(aS)>>15) & 127
	goto aa
n:
	if E != 0 {
		aD = n
		bq = j
		br = E
		aE = k
		bs = o
		bt = p
		aF = aj
		bu = q
		goto Q
	}
	aU = 6
	if k == 0 {
		i = aU
		goto a
	}
	b4 = m.G0
	aV = 16
	ak = b4 - aV
	m.G0 = ak
	m.StepsLeft = b - 1
	aW = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aW
	b5 = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	m.StepsLeft = b - 1
	b6 = Fn10719(m, b5)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aV
	F = base.B2i32(n == 0)
	t = base.B2i32(b6 != 0)
	d = aU
	goto o
p:
	if F != 0 {
		bf = F
		az = t
		aA = k
		bg = o
		bh = p
		aB = q
		goto G
	}
	G = base.B2i32(t == 0)
	goto q
r:
	aX = b8
	goto s
t:
	aY = aX
	goto u
v:
	u = 0
	ca = m.G1
	if ca == 2 {
		goto ab
	}
	w = 16899792
	l = u
	aZ = u
	a0 = u
	am = u
ac:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	H = u
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	an = aZ
	h = a0
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	I = an
ai:
	cw = m.G1
	a2 = 0
	if base.B2i32(cw == a2)|base.B2i32(H == a2) != 0 {
		goto aj
	}
	J = I
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	K = am
am:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(H == 1) != 0 {
		goto an
	}
	ao = l
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
	ap = w
	aq = ao
	ar = J
aq:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(H == 2) != 0 {
		goto ar
	}
e:
	cK = m.G1
	if cK == 0 {
		goto as
	}
f:
	cU = m.G1
	if cU == 1 {
		aa = G
		ab = j
		ac = t
		ad = k
		ae = o
		af = p
		ag = d
		ah = q
		ai = 0
		goto b
	}
	goto w
ab:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = cf
	l = cj
	aZ = cg
	a0 = ch
	am = ci
	goto ac
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aw
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = av
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	goto f
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	H = cq
	goto ae
af:
	cs = m.G0
	a1 = cs - 16
	m.G0 = a1
	m.StepsLeft = b - 1
	ct = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	an = base.B2i32(cu == 2)
	h = a1
	goto ag
ah:
	if an != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	I = h + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	cx = Fn11036(m, I)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		as = w
		at = l
		au = I
		av = am
		aw = 0
		goto d
	}
	J = cx
	goto ak
al:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = cA
	goto am
an:
	m.StepsLeft = b - 1
	cC = Fn4987(m, 0, J, K, w, l)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cD = m.G1
	if cD == a3 {
		as = w
		at = l
		au = J
		av = K
		aw = a3
		goto d
	}
	ao = cC
	goto ao
ap:
	cF = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ao
	cG = *(*int32)(unsafe.Add(a, _consts[17]))
	ap = cF
	aq = cG
	ar = h + 12
	goto aq
ar:
	a4 = 1
	m.StepsLeft = b - 1
	cI = Fn10891(m, ap, aq, a4, ar)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a4 {
		as = ap
		at = aq
		au = ar
		av = K
		aw = 2
		goto d
	}
	goto e
as:
	m.G0 = h + 16
	goto f
x:
	a5 = 0
	a6 = a5
	a7 = a5
	y = c + 12
	L = c + 20
	goto y
A:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&8192 == 0 {
		goto at
	}
	if uint32(int32(uint32(ba)>>15)&127) <= uint32(z) {
		i = d
		goto a
	}
	bb = y
au:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(N+bb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	O = N + 4
	ax = bc
	P = z + 1
	A = cZ
	goto B
at:
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	if cX <= z {
		i = d
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = cY
	goto au
C:
	ay = 1
	m.StepsLeft = b - 1
	c1 = Fn10772(m, A, 141, ay, s)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == ay {
		aa = O
		ab = j
		ac = ax
		ad = P
		ae = A
		af = y
		ag = d
		ah = L
		ai = ay
		goto b
	}
	Q = c1
	goto D
E:
	bd = base.B2i32(Q&-3 == 0)
	if Q&-3 == 0 {
		N = O
		a8 = bd
		z = P
		a9 = A
		goto z
	}
	be = bd
	goto F
H:
	if az == 0 {
		aM = aA
		D = d
		goto U
	}
	bi = 0
	bj = bi
	B = c + 12
	bk = bi
	R = c + 20
	goto I
K:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&8192 == 0 {
		goto av
	}
	if uint32(int32(uint32(aC)>>15)&127) <= uint32(C) {
		i = d
		goto a
	}
	bn = B
aw:
	c9 = *(*int32)(unsafe.Add(a, uint32(S+bn)))
	T = S + 4
	U = c9
	V = C + 1
	W = aC
	goto L
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if c7 <= C {
		i = d
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = c8
	goto aw
M:
	m.StepsLeft = b - 1
	db = Fn10971(m, U)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aa = T
		ab = B
		ac = U
		ad = V
		ae = W
		af = R
		ag = d
		ah = aB
		ai = 2
		goto b
	}
	X = db
	goto N
O:
	bo = base.B2i32(X&-3 == 0)
	if X&-3 == 0 {
		S = T
		bl = bo
		C = V
		bm = W
		goto J
	}
	bp = bo
	goto P
R:
	bv = 0
	dg = m.G1
	if dg == 2 {
		goto ax
	}
	Y = aD
	aH = bv
	aI = 1
ay:
	do = m.G1
	if do == 2 {
		goto az
	}
	aJ = bv
aA:
	dv = m.G1
	bw = 0
	if base.B2i32(dv == bw)|base.B2i32(aJ == bw) != 0 {
		goto aB
	}
	aK = Y
aC:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aJ == 1) != 0 {
		goto aD
	}
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
aG:
	dK = m.G1
	if dK == 1 {
		aa = aD
		ab = bq
		ac = br
		ad = aE
		ae = bs
		af = bt
		ag = aF
		ah = bu
		ai = 3
		goto b
	}
	goto S
ax:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	dm = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	Y = dl
	aH = dm
	aI = dn
	goto ay
g:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bz
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = by
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aI
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	goto aG
az:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aJ = du
	goto aA
aB:
	m.StepsLeft = b - 1
	dw = Fn10738(m, Y, aH, aI)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		by = Y
		bz = 0
		goto g
	}
	aK = dw
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5150(m, aK)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dz = m.G1
	if dz == bx {
		by = aK
		bz = bx
		goto g
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aM <= 0 {
		i = D
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = 0
	bA = aM
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN&8192 != 0 {
		goto aI
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bB = dO
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(bB+aN)))
	if dP&-3 != 0 {
		Z = D
		goto c
	}
	bC = bA - 1
	if bC != 0 {
		aN = aN + 4
		bA = bC
		goto aH
	}
	i = D
	goto a
aI:
	bB = c + 12
	goto aJ
W:
	bD = Z
	goto X
Y:
	m.G0 = s + 16
	m.StepsLeft = b
	return i
}
func Fn4458(m *base.Module, l0 int32, l1 int32) int32 {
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
	b1 = *(*int32)(unsafe.Add(a, _consts[18]))
	K = b1
	goto B
C:
	m.StepsLeft = b - 1
	b3 = Fn7537(m, c, K)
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
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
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
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	if aT == ct {
		am = v
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, _consts[21]))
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
	cw = Fn10770(m, u, aV)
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
	cM = *(*int32)(unsafe.Add(a, _consts[22]))
	S = cM
	goto O
P:
	a1 = 0
	m.StepsLeft = b - 1
	cO = Fn10772(m, c, S, a1, a1)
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
	cS = *(*int32)(unsafe.Add(a, _consts[19]))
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
		E = 20116836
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
	a3 = 20118364
aP:
	E = a3
	goto e
aN:
	E = 20116832
	goto e
aM:
	E = 20116828
	goto e
aO:
	a3 = 20116764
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
		F = 20116836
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
	a6 = 20118364
aU:
	F = a6
	goto f
aS:
	F = 20116832
	goto f
aR:
	F = 20116828
	goto f
aT:
	a6 = 20116764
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
	Fn4979(m, W, 16996780, s)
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
	ba = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ba
	X = c1
	i = ba
	goto Z
q:
	switch d {
	case 0:
		H = 20116836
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
	a9 = 20118364
aZ:
	H = a9
	goto g
aX:
	H = 20116832
	goto g
aW:
	H = 20116828
	goto g
aY:
	a9 = 20116764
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
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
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
	dr = Fn5539(m, ab, Y, Z, bf, aa, aA)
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
	Fn5540(m, k)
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
	Fn5546(m, f, h)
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
	Fn10498(m, f)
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
	eb = Fn3909(m, 2, ah)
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
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[25]))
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
	b9 = Fn5522(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = b9
ak:
	m.StepsLeft = b - 1
	Fn5647(m, aZ, c)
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
	ae = Fn11031(m)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cx = *(*int32)(unsafe.Add(a, _consts[27]))
	C = cx
	goto av
aw:
	m.StepsLeft = b - 1
	cz = Fn3907(m, C, i)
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
	Fn3911(m, e, 0, i, B, e)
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
	cU = Fn3909(m, al, f)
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
	cY = Fn3927(m, k, F)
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
	dl = Fn10805(m, K, an, ao, ap, bh)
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
	bl = *(*int32)(unsafe.Add(a, _consts[25]))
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
	dC = Fn5522(m, aw)
	a = m.M
	b = m.StepsLeft
	bn = dC
aT:
	m.StepsLeft = b - 1
	Fn5647(m, bn, c)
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
	av = Fn11031(m)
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
	dB = *(*int32)(unsafe.Add(a, _consts[26]))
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
	dZ = Fn10805(m, R, ay, az, aA, bs)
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
	bw = *(*int32)(unsafe.Add(a, _consts[25]))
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
	eg = Fn5522(m, aG)
	a = m.M
	b = m.StepsLeft
	by = eg
a9:
	m.StepsLeft = b - 1
	Fn5647(m, by, c)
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
	aF = Fn11031(m)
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
	ef = *(*int32)(unsafe.Add(a, _consts[26]))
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
	eF = Fn10805(m, aK, aL, aM, aN, bE)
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
	bG = *(*int32)(unsafe.Add(a, _consts[25]))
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
	eW = Fn5522(m, aR)
	a = m.M
	b = m.StepsLeft
	bI = eW
bp:
	m.StepsLeft = b - 1
	Fn5647(m, bI, c)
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
	aQ = Fn11031(m)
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
	eV = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn4843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[28]))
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
	cf = Fn7564(m, c, 5, 16861676, 3377)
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
	cj = Fn9891(m, ab)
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
	cn = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = cn
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4979(m, aw, 16861619, I)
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
	cD = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = cD
	goto y
z:
	m.StepsLeft = b - 1
	cF = Fn5914(m, ad, E)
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
	ba = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ba
	cJ = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	cK = Fn10718(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + a9
	cL = *(*int32)(unsafe.Add(a, _consts[30]))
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
	af = 19357744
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
	be = Fn11031(m)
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
	da = Fn5553(m, aG, aD, aE, af)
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
	dr = Fn4815(m, d, am, i, C, D, 0, 2, j)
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
	bj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bj
	dv = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	dw = Fn10719(m, dv)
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
	if ag == 19357744 {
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
	Fn5019(m, h, 19357744)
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
	dW = *(*int32)(unsafe.Add(a, _consts[31]))
	ah = dW
	goto a2
a3:
	bq = 0
	m.StepsLeft = b - 1
	dY = Fn7992(m, ah, bq)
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
	Fn5546(m, e, k)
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
	Fn5020(m, e, 16823849)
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
	ek = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = ek
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, aS, 16823812, 0)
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
func Fn5344(m *base.Module, l0 int32, l1 int32) int32 {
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
	aC = 16924530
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
	dr = Fn10952(m, Y, aa, aF, aF)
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
	dw = Fn9894(m, aa)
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
	dv = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[32])))
	aG = D
	aH = dv
	goto k
aI:
	m.StepsLeft = b - 1
	Fn5045(m, Y, aC, aI, h)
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
	aK = 16924530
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
	d6 = Fn10952(m, ac, ae, aN, aN)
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
	eb = Fn9894(m, ae)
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
	ea = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[32])))
	aO = G
	aP = ea
	goto o
aX:
	m.StepsLeft = b - 1
	Fn5045(m, ac, aK, aQ, i)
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
	es = *(*int32)(unsafe.Add(a, _consts[33]))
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
	ev = Fn9884(m, 16857542, 7)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = aR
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
	eR = Fn10787(m, af, aT, aU, aV, aW, bT)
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
	fo = Fn7561(m, r, 5, 16861676, 3377)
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
	fL = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f = fK
	b7 = fN
	b8 = fM
	N = fL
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
	fZ = Fn4504(m, f)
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
	m.StepsLeft = b - 1
	an = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if an == j {
		s = f
		z = an
		A = j
		B = N
		goto c
	}
	m.StepsLeft = b - 1
	cd = Fn4566(m)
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
	f4 = Fn9433(m, f)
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
	f7 = Fn4511(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f8 = Fn4511(m, O)
	a = m.M
	b = m.StepsLeft
	ao = f8
	ap = f7
	goto bM
bN:
	m.StepsLeft = b - 1
	ga = Fn9458(m, f, ap, ao)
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
	gd = Fn5338(m, s)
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
	gg = Fn9465(m, aq)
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
	gy = Fn10089(m, 2619, as, -1, 0, 4)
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
	Fn9456(m, q)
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
	Fn5120(m, q)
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
		hu = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn4979(m, av, 16849409, cC)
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
	Fn10084(m)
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
	hB = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = hB
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn4979(m, bc, 19361040, 0)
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
	bh = 2620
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
	h9 = Fn10099(m, aw, bh, bi, cH)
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
func Fn5577(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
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
	bR = *(*int32)(unsafe.Add(a, _consts[25]))
	if bR == E {
		goto W
	}
	al = E
X:
	bT = *(*int32)(unsafe.Add(a, _consts[35]))
	d = o
	F = al
	G = base.B2i32(bT&n == 0)
	goto Q
W:
	m.StepsLeft = b - 1
	Fn11376(m, o+4)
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
	w = Fn11031(m)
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
	Fn11396(m, I, J, ao)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto V
	}
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	b1 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b1 == 0 {
		goto Y
	}
Z:
	m.G0 = d + 48
	goto f
Y:
	m.StepsLeft = b - 1
	Fn11377(m, d+4)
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
	cz = Fn12369(m, 20056512, y)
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
	Fn10254(m, T)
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
	Fn12652(m, f, dw, aS, 1000000000, aS)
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
	df = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9990(m, j, aM)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9990(m, h, aG)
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
	cV = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9990(m, g, aE)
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
	Fn9972(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto aJ
aG:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, h+40)
	a = m.M
	b = m.StepsLeft
	goto aH
aE:
	c7 = aJ & 65023
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c8
	c9 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9990(m, i, aK)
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
	Fn9972(m, i+40)
	a = m.M
	b = m.StepsLeft
	goto aL
aF:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn5691(m *base.Module) {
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
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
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
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2772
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
	z = *(*int32)(unsafe.Add(a, _consts[23]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn5588(m, d)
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
	C = 2756
	D = v
	E = 2757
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
	ao = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
	H = ao
	I = G
	goto M
N:
	m.StepsLeft = b - 1
	bw = Fn5193(m, H, C, D, E, F)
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
	bK = 20082952
	b5 = *(*float64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	S = b5
	goto r
s:
	k = 1
	m.StepsLeft = b - 1
	Fn5693(m, d, k, k, k, k, k)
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
	*(*float64)(unsafe.Add(a, _consts[38])) = S
	bO = *(*int32)(unsafe.Add(a, uint32(d+464)))
	*(*int32)(unsafe.Add(a, uint32(d+544))) = bO
	m.StepsLeft = b - 1
	Fn5668(m, d)
	a = m.M
	b = m.StepsLeft
	ax = *(*float64)(unsafe.Add(a, _consts[39]))
	T = *(*float64)(unsafe.Add(a, _consts[40]))
	ar = *(*int32)(unsafe.Add(a, _consts[41]))
	bP = *(*int32)(unsafe.Add(a, _consts[42]))
	if d == bP {
		goto R
	}
	as = 20082908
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
	as = 20082904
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
func Fn5786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bH = *(*int32)(unsafe.Add(a, _consts[43]))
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
	bK = Fn9884(m, 16810779, 11)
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
	*(*int32)(unsafe.Add(a, _consts[43])) = V
	goto ad
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	ax = *(*int32)(unsafe.Add(a, _consts[25]))
	if ax == 0 {
		goto ae
	}
	A = ax
af:
	if A == 0 {
		B = A
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, _consts[26]))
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
	aE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aE
	bZ = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	b0 = Fn10718(m, bZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aD
	c = aC
	h = b0
	n = base.B2i32(d <= 0)
	goto s
c:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	X = *(*int32)(unsafe.Add(a, _consts[23]))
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
	aI = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aI
	b3 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	aJ = Fn10718(m, b3)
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
	cm = Fn5896(m, q, H)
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
	cs = Fn5896(m, C, ag)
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
	cJ = Fn4395(m, K, L, 0, a7, N)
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
	cP = Fn7346(m, o)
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
	Fn12631(m, bc)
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
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	R = cV
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, R, 16851058, 0)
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
	dg = Fn10738(m, S, an, ao)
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
	Fn5150(m, aq)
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
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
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
	aY = Fn11031(m)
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
	cU = Fn5539(m, H, w, S, a1, T, as)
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
	Fn5540(m, g)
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
	df = Fn5949(m, z)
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
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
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
	bt = Fn11031(m)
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
	dL = Fn5539(m, J, B, aa, bw, ab, aA)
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
	Fn5540(m, h)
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
	bO = 19360416
a6:
	ag = d + 16
	ah = bO
	goto G
a5:
	bO = 19360304
	goto a6
H:
	m.StepsLeft = b - 1
	d8 = Fn9306(m, ag, ah, c)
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
	eg = Fn5949(m, d)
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
	el = Fn5913(m, r, i, ai)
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
	eq = Fn5930(m, d, i, ak)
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
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = ev
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4979(m, aL, 16967654, 0)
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
func Fn6898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cw = Fn3907(m, aL, K)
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
	cL = Fn5930(m, Z, A, c)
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
	c4 = Fn12614(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c5 = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ac = c4
	ad = c5
	goto av
aw:
	aU = 0
	m.StepsLeft = b - 1
	c7 = Fn9883(m, E, ac, ad, aU)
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
	dl = Fn9892(m, F)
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
	dn = Fn3927(m, c, o)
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
	dI = *(*int32)(unsafe.Add(a, _consts[45]))
	N = dI
	O = a8 ^ G - a8
	goto aH
aI:
	ai = 1
	m.StepsLeft = b - 1
	dK = Fn4117(m, N, ai, ai)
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
	dZ = Fn3927(m, c, q)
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
	ek = *(*int32)(unsafe.Add(a, _consts[45]))
	Q = ek
	R = bl ^ H - bl
	goto aV
aW:
	ao = 1
	m.StepsLeft = b - 1
	em = Fn4117(m, Q, ao, ao)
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
	eB = Fn3927(m, c, s)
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
	eW = *(*int32)(unsafe.Add(a, _consts[45]))
	T = eW
	U = by ^ I - by
	goto a9
ba:
	au = 1
	m.StepsLeft = b - 1
	eY = Fn4117(m, T, au, au)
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
	fd = Fn3927(m, c, B)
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
	fi = Fn3927(m, c, W)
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
	fC = *(*int32)(unsafe.Add(a, _consts[45]))
	X = fC
	Y = bL ^ J - bL
	goto bn
bo:
	aB = 1
	m.StepsLeft = b - 1
	fE = Fn4117(m, X, aB, aB)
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
	fT = Fn3927(m, c, aE)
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
func Fn7055(m *base.Module, l0 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	if s != 0 {
		c = s
		goto a
	}
	t = s
	goto j
k:
	m.StepsLeft = b - 1
	aA = Fn9884(m, 16833248, 3)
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
	*(*int32)(unsafe.Add(a, _consts[46])) = i
	c = i
	goto a
o:
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	if u != 0 {
		c = u
		goto a
	}
	v = u
	goto p
q:
	m.StepsLeft = b - 1
	aF = Fn9884(m, 16893268, 6)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = j
	c = j
	goto a
u:
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	if w != 0 {
		c = w
		goto a
	}
	x = w
	goto v
w:
	m.StepsLeft = b - 1
	aK = Fn9884(m, 16855725, 5)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = k
	c = k
	goto a
A:
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	if y != 0 {
		c = y
		goto a
	}
	z = y
	goto B
C:
	m.StepsLeft = b - 1
	aP = Fn9884(m, 16804171, 5)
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
	*(*int32)(unsafe.Add(a, _consts[49])) = l
	c = l
	goto a
G:
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	if A != 0 {
		c = A
		goto a
	}
	B = A
	goto H
I:
	m.StepsLeft = b - 1
	aU = Fn9884(m, 16868913, 6)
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
	*(*int32)(unsafe.Add(a, _consts[50])) = n
	c = n
	goto a
M:
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	if C != 0 {
		c = C
		goto a
	}
	D = C
	goto N
O:
	m.StepsLeft = b - 1
	aZ = Fn9884(m, 16875207, 6)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = o
	c = o
	goto a
S:
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	if E != 0 {
		c = E
		goto a
	}
	F = E
	goto T
U:
	m.StepsLeft = b - 1
	a4 = Fn9884(m, 16851813, 4)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = p
	c = p
	goto a
Y:
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	if G != 0 {
		c = G
		goto a
	}
	H = G
	goto Z
aa:
	m.StepsLeft = b - 1
	a9 = Fn9884(m, 16845828, 4)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = q
	c = q
	goto a
ae:
	I = *(*int32)(unsafe.Add(a, _consts[54]))
	if I != 0 {
		c = I
		goto a
	}
	J = I
	goto af
ag:
	m.StepsLeft = b - 1
	be = Fn9884(m, 16845843, 5)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = K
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
	N = 16907852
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
	Fn5007(m, N, r)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5010(m)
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
func Fn7311(m *base.Module, l0 int32) {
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
	fI = *(*int32)(unsafe.Add(a, _consts[36]))
	if fI != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn12630(m, aA)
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
	fU = *(*int32)(unsafe.Add(a, _consts[36]))
	if fU != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn12630(m, e)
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
	dA = *(*int32)(unsafe.Add(a, _consts[36]))
	if dA != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn12630(m, Q)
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
	dG = *(*int32)(unsafe.Add(a, _consts[36]))
	if dG != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn12630(m, f)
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
	dn = *(*int32)(unsafe.Add(a, _consts[36]))
	if dn != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn12630(m, N)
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
	dt = *(*int32)(unsafe.Add(a, _consts[36]))
	if dt != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn12630(m, i)
	a = m.M
	b = m.StepsLeft
G:
	m.G0 = aJ + 16
	dy = *(*int32)(unsafe.Add(a, uint32(b9)))
	aM = dy
	goto at
au:
	cd = *(*int32)(unsafe.Add(a, _consts[25]))
	if cd == 0 {
		goto aw
	}
	n = cd
ax:
	if n == 0 {
		O = n
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, _consts[26]))
	if dp != 0 {
		O = n
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn5640(m, dq, N)
	a = m.M
	b = m.StepsLeft
	goto F
c:
	m.StepsLeft = b - 1
	dr = Fn5522(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, dr, N)
	a = m.M
	b = m.StepsLeft
	goto F
aw:
	m.StepsLeft = b - 1
	aH = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cf = *(*int32)(unsafe.Add(a, _consts[25]))
	if cf == 0 {
		goto ay
	}
	o = cf
az:
	if o == 0 {
		P = o
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, _consts[26]))
	if dv != 0 {
		P = o
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o+328)))
	m.StepsLeft = b - 1
	Fn5640(m, dw, i)
	a = m.M
	b = m.StepsLeft
	goto G
d:
	m.StepsLeft = b - 1
	dx = Fn5522(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, dx, i)
	a = m.M
	b = m.StepsLeft
	goto G
ay:
	m.StepsLeft = b - 1
	aK = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	ci = *(*int32)(unsafe.Add(a, _consts[25]))
	if ci == 0 {
		goto aA
	}
	p = ci
aB:
	if p == 0 {
		R = p
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, _consts[26]))
	if dC != 0 {
		R = p
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn5640(m, dD, Q)
	a = m.M
	b = m.StepsLeft
	goto D
e:
	m.StepsLeft = b - 1
	dE = Fn5522(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, dE, Q)
	a = m.M
	b = m.StepsLeft
	goto D
aA:
	m.StepsLeft = b - 1
	aO = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	ck = *(*int32)(unsafe.Add(a, _consts[25]))
	if ck == 0 {
		goto aC
	}
	q = ck
aD:
	if q == 0 {
		S = q
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, _consts[26]))
	if dI != 0 {
		S = q
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn5640(m, dJ, f)
	a = m.M
	b = m.StepsLeft
	goto E
f:
	m.StepsLeft = b - 1
	dK = Fn5522(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, dK, f)
	a = m.M
	b = m.StepsLeft
	goto E
aC:
	m.StepsLeft = b - 1
	aR = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	d7 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d7 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn12630(m, X)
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
	ed = *(*int32)(unsafe.Add(a, _consts[36]))
	if ed != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn12630(m, g)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d0 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn12630(m, j)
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
	dO = *(*int32)(unsafe.Add(a, _consts[36]))
	if dO != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn12630(m, T)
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
	dU = *(*int32)(unsafe.Add(a, _consts[36]))
	if dU != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn12630(m, k)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = aX + 16
	goto aM
aO:
	cs = *(*int32)(unsafe.Add(a, _consts[25]))
	if cs == 0 {
		goto aQ
	}
	r = cs
aR:
	if r == 0 {
		U = r
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if dQ != 0 {
		U = r
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r+328)))
	m.StepsLeft = b - 1
	Fn5640(m, dR, T)
	a = m.M
	b = m.StepsLeft
	goto K
g:
	m.StepsLeft = b - 1
	dS = Fn5522(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, dS, T)
	a = m.M
	b = m.StepsLeft
	goto K
aQ:
	m.StepsLeft = b - 1
	aV = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cu = *(*int32)(unsafe.Add(a, _consts[25]))
	if cu == 0 {
		goto aS
	}
	s = cu
aT:
	if s == 0 {
		V = s
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, _consts[26]))
	if dW != 0 {
		V = s
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn5640(m, dX, k)
	a = m.M
	b = m.StepsLeft
	goto L
h:
	m.StepsLeft = b - 1
	dY = Fn5522(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, dY, k)
	a = m.M
	b = m.StepsLeft
	goto L
aS:
	m.StepsLeft = b - 1
	aY = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cw = *(*int32)(unsafe.Add(a, _consts[25]))
	if cw == 0 {
		goto aU
	}
	t = cw
aV:
	if t == 0 {
		W = t
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[26]))
	if d2 != 0 {
		W = t
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(t+328)))
	m.StepsLeft = b - 1
	Fn5640(m, d3, j)
	a = m.M
	b = m.StepsLeft
	goto J
i:
	m.StepsLeft = b - 1
	d4 = Fn5522(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, d4, j)
	a = m.M
	b = m.StepsLeft
	goto J
aU:
	m.StepsLeft = b - 1
	a1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cz = *(*int32)(unsafe.Add(a, _consts[25]))
	if cz == 0 {
		goto aW
	}
	u = cz
aX:
	if u == 0 {
		Y = u
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[26]))
	if d9 != 0 {
		Y = u
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u+328)))
	m.StepsLeft = b - 1
	Fn5640(m, ea, X)
	a = m.M
	b = m.StepsLeft
	goto H
j:
	m.StepsLeft = b - 1
	eb = Fn5522(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, eb, X)
	a = m.M
	b = m.StepsLeft
	goto H
aW:
	m.StepsLeft = b - 1
	a5 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cB = *(*int32)(unsafe.Add(a, _consts[25]))
	if cB == 0 {
		goto aY
	}
	v = cB
aZ:
	if v == 0 {
		Z = v
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, _consts[26]))
	if ef != 0 {
		Z = v
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eg, g)
	a = m.M
	b = m.StepsLeft
	goto I
k:
	m.StepsLeft = b - 1
	eh = Fn5522(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, eh, g)
	a = m.M
	b = m.StepsLeft
	goto I
aY:
	m.StepsLeft = b - 1
	a8 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	fn = *(*int32)(unsafe.Add(a, _consts[36]))
	if fn != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn12630(m, c)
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
	fh = *(*int32)(unsafe.Add(a, _consts[36]))
	if fh != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn12630(m, at)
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
	e7 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e7 != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn12630(m, ar)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e1 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn12630(m, ap)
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
	eV = *(*int32)(unsafe.Add(a, _consts[36]))
	if eV != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn12630(m, an)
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
	eP = *(*int32)(unsafe.Add(a, _consts[36]))
	if eP != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn12630(m, al)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[36]))
	if eJ != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn12630(m, aj)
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
	eD = *(*int32)(unsafe.Add(a, _consts[36]))
	if eD != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn12630(m, ah)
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
	ex = *(*int32)(unsafe.Add(a, _consts[36]))
	if ex != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn12630(m, af)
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
	er = *(*int32)(unsafe.Add(a, _consts[36]))
	if er != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn12630(m, ad)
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
	el = *(*int32)(unsafe.Add(a, _consts[36]))
	if el != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn12630(m, ab)
	a = m.M
	b = m.StepsLeft
W:
	m.G0 = bc + 16
	c = bb
	goto a
bs:
	cG = *(*int32)(unsafe.Add(a, _consts[25]))
	if cG == 0 {
		goto bt
	}
	w = cG
bu:
	if w == 0 {
		ac = w
		goto l
	}
	en = *(*int32)(unsafe.Add(a, _consts[26]))
	if en != 0 {
		ac = w
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eo, ab)
	a = m.M
	b = m.StepsLeft
	goto W
l:
	m.StepsLeft = b - 1
	ep = Fn5522(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, ep, ab)
	a = m.M
	b = m.StepsLeft
	goto W
bt:
	m.StepsLeft = b - 1
	bd = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cI = *(*int32)(unsafe.Add(a, _consts[25]))
	if cI == 0 {
		goto bv
	}
	x = cI
bw:
	if x == 0 {
		ae = x
		goto m
	}
	et = *(*int32)(unsafe.Add(a, _consts[26]))
	if et != 0 {
		ae = x
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eu, ad)
	a = m.M
	b = m.StepsLeft
	goto V
m:
	m.StepsLeft = b - 1
	ev = Fn5522(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, ev, ad)
	a = m.M
	b = m.StepsLeft
	goto V
bv:
	m.StepsLeft = b - 1
	bh = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cK = *(*int32)(unsafe.Add(a, _consts[25]))
	if cK == 0 {
		goto bx
	}
	y = cK
by:
	if y == 0 {
		ag = y
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, _consts[26]))
	if ez != 0 {
		ag = y
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(y+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eA, af)
	a = m.M
	b = m.StepsLeft
	goto U
n:
	m.StepsLeft = b - 1
	eB = Fn5522(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, eB, af)
	a = m.M
	b = m.StepsLeft
	goto U
bx:
	m.StepsLeft = b - 1
	bl = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cM = *(*int32)(unsafe.Add(a, _consts[25]))
	if cM == 0 {
		goto bz
	}
	z = cM
bA:
	if z == 0 {
		ai = z
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, _consts[26]))
	if eF != 0 {
		ai = z
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eG, ah)
	a = m.M
	b = m.StepsLeft
	goto T
o:
	m.StepsLeft = b - 1
	eH = Fn5522(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, eH, ah)
	a = m.M
	b = m.StepsLeft
	goto T
bz:
	m.StepsLeft = b - 1
	bp = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cO = *(*int32)(unsafe.Add(a, _consts[25]))
	if cO == 0 {
		goto bB
	}
	A = cO
bC:
	if A == 0 {
		ak = A
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, _consts[26]))
	if eL != 0 {
		ak = A
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eM, aj)
	a = m.M
	b = m.StepsLeft
	goto S
p:
	m.StepsLeft = b - 1
	eN = Fn5522(m, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, eN, aj)
	a = m.M
	b = m.StepsLeft
	goto S
bB:
	m.StepsLeft = b - 1
	bt = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cQ = *(*int32)(unsafe.Add(a, _consts[25]))
	if cQ == 0 {
		goto bD
	}
	B = cQ
bE:
	if B == 0 {
		am = B
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, _consts[26]))
	if eR != 0 {
		am = B
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eS, al)
	a = m.M
	b = m.StepsLeft
	goto R
q:
	m.StepsLeft = b - 1
	eT = Fn5522(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, eT, al)
	a = m.M
	b = m.StepsLeft
	goto R
bD:
	m.StepsLeft = b - 1
	bx = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cS = *(*int32)(unsafe.Add(a, _consts[25]))
	if cS == 0 {
		goto bF
	}
	C = cS
bG:
	if C == 0 {
		ao = C
		goto r
	}
	eX = *(*int32)(unsafe.Add(a, _consts[26]))
	if eX != 0 {
		ao = C
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eY, an)
	a = m.M
	b = m.StepsLeft
	goto Q
r:
	m.StepsLeft = b - 1
	eZ = Fn5522(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, eZ, an)
	a = m.M
	b = m.StepsLeft
	goto Q
bF:
	m.StepsLeft = b - 1
	bB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cU = *(*int32)(unsafe.Add(a, _consts[25]))
	if cU == 0 {
		goto bH
	}
	D = cU
bI:
	if D == 0 {
		aq = D
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[26]))
	if e3 != 0 {
		aq = D
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn5640(m, e4, ap)
	a = m.M
	b = m.StepsLeft
	goto P
s:
	m.StepsLeft = b - 1
	e5 = Fn5522(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, e5, ap)
	a = m.M
	b = m.StepsLeft
	goto P
bH:
	m.StepsLeft = b - 1
	bF = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cW = *(*int32)(unsafe.Add(a, _consts[25]))
	if cW == 0 {
		goto bJ
	}
	E = cW
bK:
	if E == 0 {
		as = E
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[26]))
	if e9 != 0 {
		as = E
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E+328)))
	m.StepsLeft = b - 1
	Fn5640(m, fa, ar)
	a = m.M
	b = m.StepsLeft
	goto O
t:
	m.StepsLeft = b - 1
	fb = Fn5522(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, fb, ar)
	a = m.M
	b = m.StepsLeft
	goto O
bJ:
	m.StepsLeft = b - 1
	bJ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	cZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if cZ == 0 {
		goto bL
	}
	F = cZ
bM:
	if F == 0 {
		au = F
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, _consts[26]))
	if fj != 0 {
		au = F
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn5640(m, fk, at)
	a = m.M
	b = m.StepsLeft
	goto N
u:
	m.StepsLeft = b - 1
	fl = Fn5522(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, fl, at)
	a = m.M
	b = m.StepsLeft
	goto N
bL:
	m.StepsLeft = b - 1
	bM = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	c1 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c1 == 0 {
		goto bN
	}
	G = c1
bO:
	if G == 0 {
		av = G
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, _consts[26]))
	if fp != 0 {
		av = G
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn5640(m, fq, c)
	a = m.M
	b = m.StepsLeft
	goto M
v:
	m.StepsLeft = b - 1
	fr = Fn5522(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, fr, c)
	a = m.M
	b = m.StepsLeft
	goto M
bN:
	m.StepsLeft = b - 1
	bP = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	fv = *(*int32)(unsafe.Add(a, _consts[36]))
	if fv != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn12630(m, ax)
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
	fB = *(*int32)(unsafe.Add(a, _consts[36]))
	if fB != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn12630(m, h)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c7 == 0 {
		goto bS
	}
	H = c7
bT:
	if H == 0 {
		ay = H
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, _consts[26]))
	if fx != 0 {
		ay = H
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(H+328)))
	m.StepsLeft = b - 1
	Fn5640(m, fy, ax)
	a = m.M
	b = m.StepsLeft
	goto X
w:
	m.StepsLeft = b - 1
	fz = Fn5522(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, fz, ax)
	a = m.M
	b = m.StepsLeft
	goto X
bS:
	m.StepsLeft = b - 1
	bS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	c9 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c9 == 0 {
		goto bU
	}
	I = c9
bV:
	if I == 0 {
		az = I
		goto x
	}
	fD = *(*int32)(unsafe.Add(a, _consts[26]))
	if fD != 0 {
		az = I
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn5640(m, fE, h)
	a = m.M
	b = m.StepsLeft
	goto Y
x:
	m.StepsLeft = b - 1
	fF = Fn5522(m, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, fF, h)
	a = m.M
	b = m.StepsLeft
	goto Y
bU:
	m.StepsLeft = b - 1
	bW = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	dd = *(*int32)(unsafe.Add(a, _consts[25]))
	if dd == 0 {
		goto bW
	}
	J = dd
bX:
	if J == 0 {
		aB = J
		goto y
	}
	fK = *(*int32)(unsafe.Add(a, _consts[26]))
	if fK != 0 {
		aB = J
		goto y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn5640(m, fL, aA)
	a = m.M
	b = m.StepsLeft
	goto B
y:
	m.StepsLeft = b - 1
	fM = Fn5522(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, fM, aA)
	a = m.M
	b = m.StepsLeft
	goto B
bW:
	m.StepsLeft = b - 1
	bZ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	fO = *(*int32)(unsafe.Add(a, _consts[36]))
	if fO != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn12630(m, l)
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
	dh = *(*int32)(unsafe.Add(a, _consts[25]))
	if dh == 0 {
		goto b0
	}
	K = dh
b1:
	if K == 0 {
		aC = K
		goto z
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if fQ != 0 {
		aC = K
		goto z
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K+328)))
	m.StepsLeft = b - 1
	Fn5640(m, fR, l)
	a = m.M
	b = m.StepsLeft
	goto Z
z:
	m.StepsLeft = b - 1
	fS = Fn5522(m, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, fS, l)
	a = m.M
	b = m.StepsLeft
	goto Z
b0:
	m.StepsLeft = b - 1
	b2 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	dj = *(*int32)(unsafe.Add(a, _consts[25]))
	if dj == 0 {
		goto b2
	}
	L = dj
b3:
	if L == 0 {
		aD = L
		goto A
	}
	fW = *(*int32)(unsafe.Add(a, _consts[26]))
	if fW != 0 {
		aD = L
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(L+328)))
	m.StepsLeft = b - 1
	Fn5640(m, fX, e)
	a = m.M
	b = m.StepsLeft
	goto C
A:
	m.StepsLeft = b - 1
	fY = Fn5522(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, fY, e)
	a = m.M
	b = m.StepsLeft
	goto C
b2:
	m.StepsLeft = b - 1
	b5 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
func Fn7663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, a1, a2, i int32
	var A, l, q, B, ai, aj, ak, a3, a4, a5, a6, a7, a8, a9, r, ba int32
	var bb, C, al, bc, am, an, ao, c, D, E, d, s, bd, ap, F, G int32
	var n, aq, be, bf, ar, j, H, I, J, t, bg, u, bh, as, bi, K int32
	var at, bj, bk, bl, au, bm, av, bn, L, bo, bp, N, O, v, P, Q int32
	var w, bq, aw, br, bs, bt, ax, R, o, S, bu, bv, f, x, h, bw int32
	var T, bx, ay, by, az, bz, aA, aB, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, aC, V, W, aD, aE, aF, y, bI, aG, X, Y, Z, p, bJ, bK int32
	var aH, bL, aa, bM, bN, aI, aJ, bO, aK, bP, bQ, bR, bS, bT, aL, bU int32
	var bV, ab, z, bW, bX, bY, bZ, b0, b1, b2, aM, b3, b4, aN, b5, aO int32
	var b6, b7, b8, b9, ca, cb, cc, cd, aP, ce, cf, cg, ch, ci, cj, ac int32
	var ad, ae, af, ag, ah, ck, cl, cm, cn, co, cp, g, cq, cr, cs int32
	_ = br
	k = 0
	aQ = m.G1
	if aQ == 2 {
		goto c
	}
	i = l0
	A = l1
	l = l2
	q = l3
	B = l4
	ai = k
	aj = k
	ak = k
d:
	a3 = m.G1
	if a3 == 2 {
		goto e
	}
	r = k
f:
	ba = m.G1
	if ba == 0 {
		goto g
	}
	c = q
	D = ai
	E = k
	d = aj
	s = ak
h:
	bd = m.G1
	if E != 0 {
		goto i
	}
	ap = 1
j:
	if ap != 0 {
		goto k
	}
	f = A
	x = l
	h = D
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	X = f
	Y = x
	Z = c
	p = h
n:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	aa = i
p:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto q
	}
	aI = base.B2i32(uint32(p) < 4098)
r:
	if aI != 0 {
		goto s
	}
	aJ = 1
t:
	if aJ != 0 {
		goto u
	}
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
c:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = aV
	A = a2
	l = aW
	q = aX
	B = aY
	ai = aZ
	aj = a0
	ak = a1
	goto d
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ah
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return
e:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	r = a9
	goto f
g:
	bb = m.G0
	C = bb - 4112
	m.G0 = C
	al = 117
	if q != al {
		goto y
	}
	bc = l + 32
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bc)
	am = 1
	an = 96
z:
	if q == al {
		goto A
	}
	ao = 19369792
B:
	c = ao
	D = am
	E = base.B2i32(l < 3)
	d = C
	s = an
	goto h
y:
	am = 0
	an = 61
	goto z
A:
	ao = 19369968
	goto B
i:
	ap = bd
	goto j
k:
	F = A
	G = l
	n = D
	aq = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto D
	}
	ar = base.B2i32(-5 < n-4097)
E:
	if be|ar == 0 {
		goto F
	}
	P = F
	Q = G
	w = n
G:
	bq = m.G1
	aw = 0
	if base.B2i32(bq == aw)|base.B2i32(r == aw) != 0 {
		goto H
	}
I:
	bt = m.G1
	if bt != 0 {
		goto J
	}
	ax = 0
K:
	R = P
	o = Q
	S = ax
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
N:
	f = R
	x = o
	h = S
	goto l
D:
	ar = aq
	goto E
F:
	j = F
	H = n
	I = G
	J = 4092 - n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = H + d
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = 2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(u)%32))+c))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bh)
	as = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = 4
	at = j + as
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bi<<(uint(K)%32)&48+c+int32(uint32(bj)>>(uint(K)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(t+as))) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = j + u
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = 6
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bl<<(uint(u)%32)&60+c+int32(uint32(bm)>>(uint(av)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(bn)
	L = 3
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo&63+c))))
	*(*uint8)(unsafe.Add(a, uint32(t+L))) = uint8(bp)
	N = j + L
	O = I - L
	v = H + K
	if uint32(I) < uint32(av) {
		goto P
	}
	if 3 < J {
		j = N
		H = v
		I = O
		J = J - 4
		goto O
	}
P:
	if 3 < 4096-v {
		R = N
		o = O
		S = v
		goto L
	}
	P = N
	Q = O
	w = v
	goto G
H:
	m.StepsLeft = b - 1
	br = Fn9457(m, i, d, w)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ac = i
		ad = P
		ae = Q
		af = c
		ag = w
		ah = 0
		goto a
	}
	goto I
J:
	ax = w
	goto K
M:
	bv = base.B2i32(2 < o)
	if 2 < o {
		F = R
		G = o
		n = S
		aq = bv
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
		aD = f
		aE = x
		aF = c
		y = h
	}
S:
	if B != 0 {
		goto T
	}
	aG = y
U:
	X = aD
	Y = aE
	Z = aF
	p = aG
	goto n
b:
	W = h + d
	*(*uint8)(unsafe.Add(a, uint32(W+3))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(W+2))) = uint8(V)
	aD = V
	aE = aC
	aF = W
	y = h + 4
	goto S
Q:
	U = h + d
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>2)+c))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+bG<<4&48))))
	*(*uint8)(unsafe.Add(a, uint32(U+1))) = uint8(bH)
	aC = U
	V = s
	goto b
R:
	T = h + d
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = 2
	by = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(ay)%32))+c))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(by)
	az = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aA = 4
	aB = f + az
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz<<(uint(aA)%32)&48+c+int32(uint32(bA)>>(uint(aA)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(T+az))) = uint8(bB)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+bC<<(uint(ay)%32)&60))))
	aC = T
	V = bD
	goto b
T:
	bI = 10
	*(*uint8)(unsafe.Add(a, uint32(y+d))) = uint8(bI)
	aG = y + 1
	goto U
o:
	m.StepsLeft = b - 1
	bK = Fn9457(m, i, d, p)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bL = m.G1
	if bL == aH {
		ac = i
		ad = X
		ae = Y
		af = Z
		ag = p
		ah = aH
		goto a
	}
	aa = bK
	goto p
q:
	aI = aa
	goto r
s:
	aJ = bM
	goto t
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
W:
	ci = m.G1
	if ci == 0 {
		goto X
	}
	goto v
V:
	aK = 0
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	ab = 16838130
	z = aK
Z:
	bW = m.G1
	if bW == 2 {
		goto aa
	}
	aM = aK
ab:
	b3 = m.G1
	if b3 == 0 {
		goto ac
	}
ad:
	b5 = m.G1
	aO = 0
	if base.B2i32(b5 == aO)|base.B2i32(aM == aO) != 0 {
		goto ae
	}
af:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
ah:
	ch = m.G1
	if ch == 1 {
		ac = aa
		ad = X
		ae = Y
		af = Z
		ag = p
		ah = 2
		goto a
	}
	goto W
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	bV = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ab = bU
	z = bV
	goto Z
ai:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ab
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	goto ah
aa:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aM = b2
	goto ab
ac:
	b4 = m.G0
	aN = b4 - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = z
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5007(m, ab, z)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = d + 4112
	goto x
}
func Fn7822(m *base.Module, l0 int32) int32 {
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
	aB = Fn5715(m, 16)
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
	aF = Fn5639(m, 8, 4)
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
	Fn7694(m, d, 17002735, A)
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
	aP = Fn5715(m, 16)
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
	aT = Fn5639(m, 8, Y)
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
	Fn7694(m, d, 17002735, D)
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
	a3 = Fn5715(m, 16)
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
	a7 = Fn5639(m, 8, 4)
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
	Fn7694(m, d, 17002735, c)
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
func Fn8002(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var E, aI, aJ, aK, aL, aM, p, aN, aO, aP, aQ, j, c, U, V, aR int32
	var aS, aT, aU, aV, aW, aX, F, aY, aZ, W, G, b, a0, X, a1, e int32
	var a2, i, Y, Z, a3, H, aa, ab, a4, ac, a5, ad, q, I, a6, ae int32
	var a7, a8, J, a9, K, af, ba, bb, ag, ah, k, ai, r, bc, bd, be int32
	var aj, ak, al, h, am, s, t, an, ao, ap, aq, bf, bg, u, v, w int32
	var L, N, O, ar, as, bh, P, at, bi, x, au, av, bj, y, z, bk int32
	var bl, bm, bn, bo, bp, bq, aw, br, bs, Q, A, bt, bu, bv, bw, bx int32
	var by, bz, ax, bA, bB, ay, bC, az, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var aA, bL, bM, bN, aB, bO, bP, R, bQ, l, n, o, bR, aC, B, S int32
	var T, bS, f, g, bT, aD, aE, aF, bU, bV, bW, bX, bY, bZ, C, b0 int32
	var b1, b2 int32
	var D, aG, aH int64
	E = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	j = l0
	c = l1
	U = E
	V = E
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	F = E
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	G = U
	b = V
n:
	a0 = m.G1
	if G != 0 {
		goto o
	}
	X = 1
p:
	if X == 0 {
		l = j
		n = c
		o = b
		goto b
	}
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	q = j
	I = G
r:
	a6 = m.G1
	ae = 0
	if base.B2i32(a6 == ae)|base.B2i32(F == ae) != 0 {
		goto s
	}
	J = q
t:
	a9 = m.G1
	if a9 == 0 {
		f = J
		g = b
		goto a
	}
	K = J
	af = I
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	ar = K
	as = af
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	P = ar
	at = as
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	au = P
	av = at
A:
	bj = m.G1
	if bj == 0 {
		goto B
	}
	y = au
	z = av
d:
	bk = m.G1
	if bk == 0 {
		goto C
	}
D:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(F == 1) != 0 {
		goto E
	}
F:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	R = y
e:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	l = R
	n = c
	o = b
b:
	bR = m.G1
	if bR != 0 {
		goto I
	}
	aC = 0
J:
	B = aC
	S = n
	T = o
f:
	bS = m.G1
	if bS == 0 {
		goto K
	}
L:
	f = B
	g = T
a:
	bT = m.G1
	if bT == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = aN
	c = aQ
	U = aO
	V = aP
	goto j
g:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	m.StepsLeft = d
	return 0
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	F = aX
	goto l
m:
	aZ = m.G0
	W = aZ - 16
	m.G0 = W
	G = base.B2i32(j == 0)
	b = W
	goto n
o:
	X = a0
	goto p
q:
	e = j
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = a2 & 15
	if i != 6 {
		goto O
	}
	Z = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	H = *(*int32)(unsafe.Add(a, uint32(a3+Z)))
	if H != 0 {
		e = H
		goto N
	}
	l = H
	n = c
	o = b
	goto b
P:
	aa = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ab = aa + 20
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	ac = a4 & 1
	if ac != 0 {
		goto Q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = a5
R:
	q = ad
	I = ac
	goto r
O:
	switch i {
	case 0:
		K = e
		af = i
		goto u
	case 1:
		goto S
	case 2:
		R = e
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
		P = e
		at = i
		goto y
	case 10:
		ar = e
		as = i
		goto w
	case 11:
		au = e
		av = i
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
S:
	Y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if 0 <= Y {
		B = Y
		S = c
		T = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
Q:
	ad = ab
	goto R
s:
	m.StepsLeft = d - 1
	a7 = Fn8000(m, q, c)
	a = m.M
	d = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		aD = q
		aE = I
		aF = 0
		goto g
	}
	J = a7
	goto t
v:
	bb = *(*int32)(unsafe.Add(a, uint32(K+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	ah = ag + 16
	D = *(*int64)(unsafe.Add(a, uint32(ah)))
	k = base.I32_wrap_i64(D)
	aG = D & 1
	if aG == 0 {
		goto T
	}
	ai = ag + 17
U:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if r&4 != 0 {
		goto V
	}
	if aG == 0 {
		goto W
	}
	aj = base.I32_wrap_i64(int64(uint64(D)>>56)) + int32(uint32(k)>>24)
	ak = base.I32_wrap_i64(int64(uint64(D)>>32)) & 255
X:
	al = ak + (base.B2i32(r&8240 != 0) + aj)
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	aH = *(*int64)(unsafe.Add(a, uint32(ah)))
	h = base.I32_wrap_i64(aH)
	if h&1 == 0 {
		goto Z
	}
	an = int32(uint32(h) >> 24)
	ao = base.I32_wrap_i64(int64(uint64(aH)>>32)) & 255
	ap = 0
	if r&16 == ap {
		L = ao
		N = an
		O = ap
		goto h
	}
	u = ao
	v = int32(uint32(h)>>1) & 127
	w = an
c:
	L = u
	N = w
	O = base.B2i32(0 < v)
h:
	f = O + (L + N)
	g = b
	goto a
T:
	ai = k
	goto U
V:
	al = -1
	goto Y
W:
	bc = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(k+8)))
	be = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aj = bc + bd
	ak = be
	goto X
aa:
	aq = 0
	if h == -24 {
		u = s
		v = aq
		w = t
		goto c
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bf&48 == 0 {
		u = s
		v = aq
		w = t
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+28)))
	u = s
	v = bg
	w = t
	goto c
Z:
	am = 16
	s = *(*int32)(unsafe.Add(a, uint32(h+am)))
	t = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if r&am != 0 {
		goto aa
	}
	L = s
	N = t
	O = 0
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	f = 0
	g = b
	goto a
z:
	x = *(*int32)(unsafe.Add(a, uint32(P+8)))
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
		R = x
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
	bm = m.G1
	if bm == 2 {
		goto ad
	}
	Q = 16970359
	A = b
ae:
	bt = m.G1
	if bt == 2 {
		goto af
	}
	ax = 0
ag:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
ai:
	bC = m.G1
	az = 0
	if base.B2i32(bC == az)|base.B2i32(ax == az) != 0 {
		goto aj
	}
ak:
	bE = m.G1
	if bE == 0 {
		goto al
	}
am:
	aB = 1
	bO = m.G1
	if bO == aB {
		aD = y
		aE = z
		aF = aB
		goto g
	}
	goto F
ad:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Q = br
	A = bs
	goto ae
an:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = Q
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = A
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	goto am
af:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ax = bz
	goto ag
ah:
	bB = m.G0
	ay = bB - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = A
	goto ai
aj:
	m.StepsLeft = d - 1
	Fn5007(m, Q, A)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto an
	}
	goto ak
al:
	m.StepsLeft = d - 1
	Fn5010(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	B = 1
	S = c
	T = b
	goto f
I:
	aC = l
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	goto L
M:
	m.G0 = g + 16
	m.StepsLeft = d
	return f
}
func Fn8064(m *base.Module, l0 int32) int32 {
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
	Fn9456(m, c)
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
	R = 16969250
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
	do = Fn10914(m)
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
	ds = Fn11036(m, ai)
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
	dx = Fn4987(m, 0, aj, ak, R, y)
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
	dA = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aT
	dB = *(*int32)(unsafe.Add(a, _consts[17]))
	aU = dA
	aV = dB
	aW = n + 12
	goto az
aA:
	bT = 1
	m.StepsLeft = b - 1
	dD = Fn10891(m, aU, aV, bT, aW)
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
	dW = Fn6711(m, z)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b6 != 0 {
		aq = b6
		goto k
	}
	m.StepsLeft = b - 1
	b7 = Fn11031(m)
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
	ce = *(*int32)(unsafe.Add(a, _consts[25]))
	if ce != 0 {
		a5 = ce
		goto l
	}
	m.StepsLeft = b - 1
	cf = Fn11031(m)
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
	Fn11375(m, a6, as, a7, a7, ap)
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
	Fn5546(m, c, e)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9990(m, o, cl)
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
	Fn9972(m, o+40)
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
	Z = 16962173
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
	fb = Fn10914(m)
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
	ff = Fn11036(m, aB)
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
	fk = Fn4987(m, 0, aC, aD, Z, D)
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
	fn = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bd
	fo = *(*int32)(unsafe.Add(a, _consts[17]))
	be = fn
	bf = fo
	bg = p + 12
	goto br
bs:
	cs = 1
	m.StepsLeft = b - 1
	fq = Fn10891(m, be, bf, cs, bg)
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
	ad = 16960114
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
	fY = Fn10914(m)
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
	f2 = Fn11036(m, aF)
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
	f7 = Fn4987(m, 0, aG, aH, ad, E)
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
	ga = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bt
	gb = *(*int32)(unsafe.Add(a, _consts[17]))
	bu = ga
	bv = gb
	bw = q + 12
	goto bJ
bK:
	cy = 1
	m.StepsLeft = b - 1
	gd = Fn10891(m, bu, bv, cy, bw)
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
	Fn5120(m, c)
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
func Fn8156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bY, bZ, b0, b1, b2, s, b3, b4, b5, b6, b7, b8, x, p, aW int32
	var ag, aX, ah, b9, ca, cb, cc, cd, ce, cf, e, cg, ch, ai, aY, aj int32
	var l, ci, aZ, P, cj, ck, cl, cm, cn, y, co, cp, cq, cr, cs, ak int32
	var al, Q, a0, a1, ct, cu, cv, cw, cx, cy, cz, a2, cA, cB, am, a3 int32
	var cC, cD, cE, an, ao, cF, a4, cG, cH, a5, cI, cJ, cK, cL, cM, cN int32
	var cO, z, cP, cQ, cR, a6, cS, c, cT, ap, cU, cV, a7, r, n, cW int32
	var aq, cX, cY, cZ, R, c0, c1, a8, a9, c2, ba, bb, S, q, ar, c3 int32
	var T, as, at, c4, c5, c6, A, c7, c8, bc, U, o, c9, da, db, bd int32
	var dc, be, dd, V, t, de, au, df, dg, dh, di, dj, B, dk, dl, dm int32
	var dn, do, d, W, X, bf, bg, dp, dq, dr, ds, dt, du, dv, av, dw int32
	var bh, bi, aw, C, dx, bj, dy, dz, ax, dA, dB, dC, dD, bk, bl, dE int32
	var dF, bm, dG, dH, bn, ay, bo, dI, dJ, Y, dK, bp, dL, bq, az, dM int32
	var dN, dO, dP, dQ, D, E, br, aA, dR, dS, bs, dT, dU, bt, bu, bv int32
	var dV, dW, dX, dY, dZ, d0, F, d1, d2, d3, bw, d4, G, d5, Z, d6 int32
	var bx, d7, d8, d9, ea, eb, aB, ec, ed, ee, aa, H, by, ef, eg, eh int32
	var ei, ej, ek, el, aC, em, en, ab, eo, ep, eq, bz, ac, er, bA, es int32
	var et, bB, eu, aD, ev, ew, aE, ex, bC, ey, ez, bD, bE, bF, eA, eB int32
	var eC, eD, eE, eF, aF, eG, eH, eI, eJ, eK, bG, eL, aG, eM, eN, eO int32
	var eP, eQ, eR, bH, eS, eT, ad, aH, eU, eV, eW, eX, eY, eZ, e0, aI int32
	var e1, bI, e2, e3, aJ, e4, bJ, e5, e6, bK, bL, e7, e8, e9, fa, fb int32
	var fc, bM, fd, fe, ff, fg, fh, bN, aK, aL, aM, aN, fi, fj, ae, fk int32
	var fl, fm, I, J, K, u, L, fn, fo, fp, aO, aP, aQ, af, aR, fq int32
	var fr, fs, bO, ft, fu, aS, fv, aT, fw, fx, fy, fz, fA, bP, fB, fC int32
	var N, bQ, fD, fE, fF, fG, fH, fI, fJ, aU, fK, fL, bR, O, bS, fM int32
	var fN, bT, fO, fP, fQ, fR, aV, fS, bU, fT, fU, bV, bW, fV, fW, fX int32
	var fY, fZ, f0, bX, f1, f2, f3, f4, f5, f, g, h, i, j, k, f6 int32
	var f7, f8, f9, ga, gb, v, gc, gd, ge int32
	_, _, _ = dN, dO, dS
	w = 0
	bY = m.G1
	if bY == 2 {
		goto k
	}
	x = l0
	p = l1
	aW = w
	ag = w
	aX = w
	ah = w
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	e = w
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	aj = aW
	l = aX
p:
	ci = m.G1
	aZ = 0
	if base.B2i32(ci == aZ)|base.B2i32(e == aZ) != 0 {
		goto q
	}
	c = ag
r:
	cT = m.G1
	if cT == 0 {
		goto s
	}
	r = aj
	n = ah
t:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	cY = m.G1
	if cY == 0 {
		goto w
	}
	R = x
x:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	S = R
	q = p
	ar = r
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	at = ar
B:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	A = at
F:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
	U = S
	o = n
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	bd = U
J:
	dc = m.G1
	if dc == 0 {
		goto K
	}
	V = bd
	t = c
L:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	G = A
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
	Z = V
P:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	eK = m.G1
	if eK == 0 {
		goto S
	}
	aG = Z
T:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	fh = m.G1
	if fh == 0 {
		goto W
	}
	bN = aG
	aK = q
	aL = G
	aM = t
	aN = o
X:
	fi = m.G1
	if fi == 0 {
		goto Y
	}
	ae = bN
Z:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	I = ae
	J = aK
	K = aL
	u = aM
	L = aN
c:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
ae:
	fp = m.G1
	if fp == 0 {
		goto af
	}
	aO = I
	aP = J
	aQ = K
	af = u
	aR = L
ag:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
	bO = aO
ai:
	ft = m.G1
	if ft == 0 {
		goto aj
	}
	aS = bO
ak:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 10) != 0 {
		goto al
	}
am:
	f5 = m.G1
	if f5 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	x = b3
	p = b8
	aW = b4
	ag = b5
	aX = b6
	ah = b7
	goto l
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = k
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = j
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	m.StepsLeft = b
	return 0
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	e = cf
	goto n
o:
	ch = m.G0
	ai = ch - 112
	m.G0 = ai
	aY = ai + 16
	base.MemoryFill(m, aY, int32(0), int32(80))
	aj = aY
	l = ai
	goto p
q:
	P = 0
	cj = m.G1
	if cj == 2 {
		goto ao
	}
	ak = P
	al = 96
	Q = 19466604
	a0 = P
	a1 = P
ap:
	ct = m.G1
	if ct == 2 {
		goto aq
	}
	a2 = P
ar:
	cA = m.G1
	if cA == 0 {
		goto as
	}
	an = a0
	ao = a1
at:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(a2 == a4) != 0 {
		goto au
	}
	a5 = Q
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cS = m.G1
	if cS == 1 {
		f = x
		g = p
		h = aj
		i = ag
		j = ah
		k = 0
		goto a
	}
	c = a6
	goto r
ao:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 20
	cn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ak = co
	al = cp
	Q = cq
	a0 = cs
	a1 = cr
	goto ap
ax:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = an
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	a6 = 0
	goto d
aq:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a2 = cz
	goto ar
as:
	cB = m.G0
	am = cB - 16
	m.G0 = am
	m.StepsLeft = b - 1
	a3 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a3
	cC = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+328)))
	an = cE
	ao = am
	goto at
au:
	m.StepsLeft = b - 1
	cG = Fn5553(m, an, ak, al, Q)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ax
	}
	a5 = cG
	goto av
aw:
	m.G0 = ao + 16
	a6 = a5
	goto d
s:
	ap = c + 20
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if cU&1 != 0 {
		goto ay
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	a7 = cV
az:
	r = a7
	n = ap
	goto t
ay:
	a7 = ap
	goto az
u:
	aq = 1
	m.StepsLeft = b - 1
	Fn8144(m, x, p, aq, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == aq {
		f = x
		g = p
		h = r
		i = c
		j = n
		k = aq
		goto a
	}
	goto v
w:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(r+33))))
	R = cZ & 32
	goto x
y:
	if R != 0 {
		bN = R
		aK = p
		aL = r
		aM = c
		aN = n
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = c
	c1 = base.B2i32(c == 0)
	if c == 0 {
		I = c1
		J = p
		K = r
		u = c
		L = n
		goto c
	}
	a8 = c & 3
	if a8 != 0 {
		I = a8
		J = p
		K = r
		u = c
		L = n
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = base.B2i32(a9&31 != 12)
	if a9&31 != 12 {
		I = c2
		J = p
		K = r
		u = c
		L = n
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bb = ba & -2
	S = bb
	q = ba
	ar = bb
	goto z
A:
	T = ar
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 19466604 {
		A = T
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if as != 0 {
		T = as
		goto aA
	}
	at = as
	goto B
C:
	m.StepsLeft = b - 1
	Fn5019(m, S, 19466604)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = S
		g = q
		h = at
		i = c
		j = n
		k = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if q&1 == 0 {
		goto aB
	}
	bc = n
aC:
	U = l + 12
	o = bc
	goto H
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = c8
	goto aC
I:
	m.StepsLeft = b - 1
	da = Fn5192(m, 3863, c, U)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = U
		g = q
		h = A
		i = c
		j = o
		k = 3
		goto a
	}
	bd = da
	goto J
K:
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if be != 0 {
		aO = be
		aP = q
		aQ = A
		af = c
		aR = o
		goto ag
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	V = l + 16
	t = dd
	goto L
M:
	au = 0
	df = m.G1
	if df == 2 {
		goto aD
	}
	d = o
	W = V
	X = 80
	bf = au
	bg = au
aE:
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	av = au
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	aw = bf
	C = bg
aI:
	dx = m.G1
	bj = 0
	if base.B2i32(dx == bj)|base.B2i32(av == bj) != 0 {
		goto aJ
	}
	ax = aw
aK:
	dA = m.G1
	if dA == 0 {
		goto aL
	}
	br = d
	aA = ax
aM:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(av == 1) != 0 {
		goto aN
	}
aO:
	dU = m.G1
	if dU == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d4 = m.G1
	if d4 == 1 {
		f = V
		g = q
		h = A
		i = t
		j = o
		k = 4
		goto a
	}
	G = bw
	goto N
aD:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(B)+16))
	do = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = dk
	W = do
	X = dl
	bf = dm
	bg = dn
	goto aE
f:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bv
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = C
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	bw = 0
	goto e
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	av = dv
	goto aG
aH:
	bh = m.G0
	bi = bh - 96
	m.G0 = bi
	aw = bh
	C = bi
	goto aI
aJ:
	m.StepsLeft = b - 1
	dy = Fn8159(m, d, C, W, X)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bt = d
		bu = aw
		bv = 0
		goto f
	}
	ax = dy
	goto aK
aL:
	if ax < 0 {
		goto aQ
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	if dD&1 != 0 {
		goto aR
	}
	bn = 44
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay == 2 {
		D = d
		E = bn
		goto b
	}
	bo = ay + 16
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if dI&32 != 0 {
		goto aS
	}
	Y = bo
aT:
	if Y == 0 {
		D = d
		E = bn
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bp = 4
	dL = *(*int32)(unsafe.Add(a, uint32(dK+bp)))
	bq = dL + bp
	az = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if az != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	dO = Fn12274(m, Y, bq)
	a = m.M
	b = m.StepsLeft
aV:
	m.StepsLeft = b - 1
	dP = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	D = az
	E = dQ
b:
	br = D
	aA = E
	goto aM
aQ:
	m.StepsLeft = b - 1
	dB = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	D = d
	E = dC
	goto b
aR:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = bk + 16
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if dE&32 != 0 {
		goto aW
	}
	bm = bl
aX:
	dG = *(*int32)(unsafe.Add(a, uint32(d+20)))
	m.StepsLeft = b - 1
	dH = Fn8133(m, bm, dG)
	a = m.M
	b = m.StepsLeft
	D = d
	E = dH
	goto b
aW:
	dF = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = dF
	goto aX
aS:
	dJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	Y = dJ
	goto aT
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(az+4)))
	m.StepsLeft = b - 1
	dN = Fn12275(m, Y, bq, dM)
	a = m.M
	b = m.StepsLeft
	goto aV
aN:
	m.StepsLeft = b - 1
	dS = Fn8159(m, C, 0, W, X)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dT = m.G1
	if dT == bs {
		bt = br
		bu = aA
		bv = bs
		goto f
	}
	goto aO
aP:
	m.G0 = C + 96
	bw = aA
	goto e
O:
	m.StepsLeft = b - 1
	Fn10133(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10134(m)
	a = m.M
	b = m.StepsLeft
	Z = l + 16
	goto P
Q:
	bx = 0
	d7 = m.G1
	if d7 == 2 {
		goto aY
	}
	aa = o
	H = Z
	by = bx
aZ:
	ef = m.G1
	if ef == 2 {
		goto a0
	}
	aC = bx
a1:
	em = m.G1
	if em == 0 {
		goto a2
	}
	ab = by
a3:
	eo = m.G1
	if eo == 0 {
		goto a4
	}
	ac = ab
a5:
	er = m.G1
	bA = 0
	if base.B2i32(er == bA)|base.B2i32(aC == bA) != 0 {
		goto a6
	}
a7:
	et = m.G1
	if et == 0 {
		goto a8
	}
	bB = ac
a9:
	eu = m.G1
	if eu == 0 {
		goto ba
	}
	aD = bB
bb:
	ev = m.G1
	if ev == 0 {
		goto bc
	}
	aE = aa
bd:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aC == 1) != 0 {
		goto be
	}
bf:
	ez = m.G1
	if ez == 0 {
		goto bg
	}
g:
	eJ = m.G1
	if eJ == 1 {
		f = Z
		g = q
		h = G
		i = t
		j = o
		k = 5
		goto a
	}
	goto R
aY:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	ed = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aa = ec
	H = ed
	by = ee
	goto aZ
h:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bF
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bD
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bE
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	goto g
a0:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aC = el
	goto a1
a2:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ab = base.B2i32(en == 0)
	goto a3
a4:
	if ab != 0 {
		bB = ab
		goto a9
	}
	m.StepsLeft = b - 1
	ep = Fn12607(m, H, 16825958)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eq = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(eq)))
	if ep == 0 {
		aD = bz
		goto bb
	}
	ac = bz
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5108(m, ac, H)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bD = aa
		bE = ac
		bF = 0
		goto h
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	goto g
bc:
	ew = *(*int32)(unsafe.Add(a, uint32(aa+92)))
	aE = ew
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5109(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	bC = 1
	ey = m.G1
	if ey == bC {
		bD = aE
		bE = aD
		bF = bC
		goto h
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bG = l + 108
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bG
	eL = *(*int32)(unsafe.Add(a, uint32(bG)))
	aG = eL
	goto T
U:
	eN = m.G1
	if eN == 2 {
		goto bh
	}
	ad = G
	aH = t
bi:
	eU = m.G1
	if eU == 2 {
		goto bj
	}
	aI = 0
bk:
	e1 = m.G1
	bI = 0
	if base.B2i32(e1 == bI)|base.B2i32(aI == bI) != 0 {
		goto bl
	}
	aJ = ad
bm:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aI == 1) != 0 {
		goto bn
	}
bo:
	e6 = m.G1
	if e6 == 0 {
		goto bp
	}
bq:
	fg = m.G1
	if fg == 1 {
		f = aG
		g = q
		h = G
		i = t
		j = o
		k = 6
		goto a
	}
	goto V
bh:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bH)))
	eT = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ad = eS
	aH = eT
	goto bi
i:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bL
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aH
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	goto bq
bj:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aI = e0
	goto bk
bl:
	m.StepsLeft = b - 1
	e2 = Fn5107(m, ad, aH)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bK = ad
		bL = 0
		goto i
	}
	aJ = e2
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5150(m, aJ)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	e5 = m.G1
	if e5 == bJ {
		bK = aJ
		bL = bJ
		goto i
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fj = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = fj
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4979(m, ae, 16897377, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = ae
		g = aK
		h = aL
		i = aM
		j = aN
		k = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn5020(m, u, 16859622)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		f = I
		g = J
		h = K
		i = u
		j = L
		k = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	fr = Fn8155(m, af)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		f = aO
		g = aP
		h = aQ
		i = af
		j = aR
		k = 9
		goto a
	}
	bO = fr
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10133(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10134(m)
	a = m.M
	b = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = fu
	goto ak
al:
	aT = 0
	fw = m.G1
	if fw == 2 {
		goto br
	}
	N = aS
	bQ = aT
bs:
	fD = m.G1
	if fD == 2 {
		goto bt
	}
	aU = aT
bu:
	fK = m.G1
	if fK == 0 {
		goto bv
	}
	O = bQ
	bS = aT
bw:
	fM = m.G1
	if fM == 0 {
		goto bx
	}
by:
	fN = m.G1
	bT = 0
	if base.B2i32(fN == bT)|base.B2i32(aU == bT) != 0 {
		goto bz
	}
bA:
	fP = m.G1
	if fP == 0 {
		goto bB
	}
bC:
	fQ = m.G1
	if fQ == 0 {
		goto bD
	}
	aV = O
bE:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(aU == 1) != 0 {
		goto bF
	}
bG:
	fU = m.G1
	if fU == 0 {
		goto bH
	}
bI:
	f4 = m.G1
	if f4 == 1 {
		f = aS
		g = aP
		h = aQ
		i = af
		j = aR
		k = 10
		goto a
	}
	goto am
br:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 8
	fA = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(bP)))
	fC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	N = fB
	bQ = fC
	goto bs
j:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = bW
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = N
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	goto bI
bt:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aU = fJ
	goto bu
bv:
	fL = m.G0
	bR = fL - 16
	m.G0 = bR
	O = bR
	bS = base.B2i32(4294967287 < uint32(N-9))
	goto bw
bx:
	if bS != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5009(m, 16906436, O)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		bV = O
		bW = 0
		goto j
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.StepsLeft = b - 1
	fR = Fn5160(m)
	a = m.M
	b = m.StepsLeft
	aV = fR
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5185(m, aV, N)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fT = m.G1
	if fT == bU {
		bV = aV
		bW = bU
		goto j
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b5, b6, b7, b8, b9, d, ca, cb, cc, cd, ce, cf, cg, ch, ae int32
	var aS, f, i, aT, D, aU, E, ci, cj, ck, cl, cm, cn, co, j, cp int32
	var cq, af, c, F, G, cr, k, cs, aV, aW, ct, cu, cv, cw, cx, ag int32
	var cy, cz, cA, R, ah, aX, cB, cC, cD, cE, cF, cG, cH, aY, cI, cJ int32
	var aZ, n, cK, a0, a1, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ai int32
	var cV, cW, cX, cY, cZ, a2, a3, aj, c0, ak, c1, c2, c3, c4, c5, a4 int32
	var c6, c7, a5, a6, c8, c9, da, db, dc, dd, de, al, df, dg, am, S int32
	var g, dh, a7, di, dj, an, dk, ao, dl, ap, dm, a8, dn, do, a9, ba int32
	var dp, dq, dr, ds, dt, du, bb, dv, dw, dx, bc, dy, dz, dA, aq, ar int32
	var dB, bd, as, at, l, dC, be, dD, dE, bf, bg, dF, o, H, T, dG int32
	var au, dH, dI, dJ, dK, dL, I, dM, dN, dO, dP, dQ, av, aw, U, bh int32
	var bi, dR, dS, dT, dU, dV, dW, dX, bj, dY, dZ, ax, bk, d0, d1, d2 int32
	var ay, az, d3, bl, d4, d5, bm, d6, d7, d8, d9, ea, eb, ec, J, ed int32
	var ee, ef, bn, eg, h, eh, bo, ei, bp, ej, bq, V, aA, ek, aB, el int32
	var em, en, eo, ep, br, eq, er, aC, aD, es, et, eu, ev, ew, ex, ey int32
	var aE, ez, bs, eA, eB, aF, eC, eD, bt, eE, p, eF, bu, bv, eG, eH int32
	var eI, eJ, eK, eL, bw, eM, eN, eO, bx, eP, W, eQ, X, eR, by, Y int32
	var K, bz, eS, eT, Z, eU, eV, eW, aG, eX, bA, aH, bB, bC, bD, aI int32
	var bE, eY, eZ, e0, e1, bF, e2, q, r, s, t, u, v, w, e3, e4 int32
	var e5, e6, e7, e8, e, e9, fa, fb int32
	var bG, fc, fd, L, N, fe, aJ, aa, bH, O, bI, aK, bJ, bK, bL, bM int64
	var aL, ab, bN, P, bO, aM, bP, bQ, bR, bS, aN, bT, ff, bU, bV, fg int64
	var bW, aO, Q, aP, ac, fh, bX, fi, bY, fj, bZ, b0, b1, b2, b3, x int64
	var ad, b4, aQ, aR, y, z, A, B int64
	C = 0
	bG = 0
	b5 = m.G1
	if b5 == 2 {
		goto k
	}
	ae = l0
	aS = l1
	f = l2
	i = l3
	aT = C
	D = C
	L = bG
	N = bG
	aU = C
	E = C
l:
	ci = m.G1
	if ci == 2 {
		goto m
	}
	j = C
n:
	cp = m.G1
	if cp == 0 {
		goto o
	}
	c = aS
	F = aT
	G = aU
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	k = F
r:
	cs = m.G1
	aV = 0
	if base.B2i32(cs == aV)|base.B2i32(j == aV) != 0 {
		goto s
	}
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	aj = i
	aP = L
	ac = N
v:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	x = aP
x:
	dz = m.G1
	if dz == 0 {
		goto y
	}
	aq = aj
	ar = k
	aQ = x
	aR = ac
b:
	dB = m.G1
	if dB == 0 {
		goto z
	}
	bd = G
A:
	as = aq
	at = ar
	y = aQ
	z = aR
	l = bd
c:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	o = f
	H = as
	T = at
C:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	h = T
E:
	eh = m.G1
	if eh == 0 {
		goto F
	}
	V = D
	aA = E
G:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
	W = aA
I:
	eQ = m.G1
	if eQ == 0 {
		goto J
	}
	X = V
K:
	eR = m.G1
	if X != 0 {
		goto L
	}
	by = 1
M:
	if by != 0 {
		goto N
	}
	bD = o
	aI = H
	bE = X
O:
	eY = m.G1
	if eY == 0 {
		goto P
	}
Q:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(j == 5) != 0 {
		goto R
	}
	bF = aI
S:
	e2 = m.G1
	if e2 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 48
	b9 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fc = *(*int64)(unsafe.Add(a, uint32(d)+24))
	fd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = ca
	aS = ch
	f = cb
	i = cc
	aT = cd
	D = ce
	L = fd
	N = fc
	aU = cf
	E = cg
	goto l
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = w
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = v
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 48
	m.StepsLeft = b
	return 0
m:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	j = co
	goto n
o:
	cq = m.G0
	af = cq - 80
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+60)) = f
	c = af
	F = i - 1
	G = 0
	goto p
q:
	switch F {
	case 0:
		aq = i
		ar = F
		aQ = L
		aR = N
		goto b
	case 1:
		as = i
		at = F
		y = L
		z = N
		l = G
		goto c
	default:
	}
	k = c - -64
	goto r
s:
	aW = 0
	ct = m.G1
	if ct == 2 {
		goto U
	}
	R = k
	ah = i
	aX = aW
V:
	cB = m.G1
	if cB == 2 {
		goto W
	}
	aY = aW
X:
	cI = m.G1
	if cI == 0 {
		goto Y
	}
	n = aX
Z:
	cK = m.G1
	a0 = 0
	if base.B2i32(cK == a0)|base.B2i32(aY == a0) != 0 {
		goto aa
	}
ab:
	cM = m.G1
	if cM == 0 {
		goto ac
	}
d:
	cY = m.G1
	if cY == 1 {
		q = f
		r = i
		s = k
		t = D
		A = L
		B = N
		u = G
		v = E
		w = 0
		goto a
	}
	goto t
U:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	cz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	R = cy
	ah = cz
	aX = cA
	goto V
ad:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = R
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = n
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	goto d
W:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aY = cH
	goto X
Y:
	cJ = m.G0
	aZ = cJ - 16
	m.G0 = aZ
	n = aZ
	goto Z
aa:
	a1 = 1
	m.StepsLeft = b - 1
	Fn10273(m, n, ah, a1)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == a1 {
		goto ad
	}
	goto ab
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(R))) = fe
	cO = base.I32_div_s(cN, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_s(cO)
	m.G0 = n + 16
	goto d
u:
	a2 = c + 16
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aa = 0
	bH = 1000000000
	O = 32
	bI = int64(uint64(aJ) >> (uint(O) % 64))
	aK = 4294967295
	bJ = aJ & aK
	bK = bH * bJ
	bL = int64(uint64(bK)>>(uint(O)%64)) + bH*bI
	bM = bJ*aa + bL&aK
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = aJ*aa + aa + aa*bI + int64(uint64(bL)>>(uint(O)%64)) + int64(uint64(bM)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(a2))) = bK&aK | bM<<(uint(O)%64)
	aL = *(*int64)(unsafe.Add(a, uint32(c)+72))
	ab = 0
	bN = 1000
	P = 32
	bO = int64(uint64(aL) >> (uint(P) % 64))
	aM = 4294967295
	bP = aL & aM
	bQ = bN * bP
	bR = int64(uint64(bQ)>>(uint(P)%64)) + bN*bO
	bS = bP*ab + bR&aM
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL*ab + ab + ab*bO + int64(uint64(bR)>>(uint(P)%64)) + int64(uint64(bS)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bQ&aM | bS<<(uint(P)%64)
	aN = -1
	bT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ff = *(*int64)(unsafe.Add(a, uint32(c)))
	bU = bT + ff
	if uint64(bU) < uint64(bT) {
		goto ae
	}
	bV = bU
af:
	fg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if fg != 0 {
		goto ag
	}
	bW = bV
ah:
	aO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aO != 0 {
		goto ai
	}
	Q = bW
aj:
	a3 = base.B2i32(Q == 0)
	if Q == 0 {
		aq = a3
		ar = k
		aQ = aO
		aR = Q
		goto b
	}
	aj = a3
	aP = aO
	ac = Q
	goto v
ae:
	bV = aN
	goto af
ag:
	bW = aN
	goto ah
ai:
	Q = aN
	goto aj
w:
	ak = 0
	c1 = m.G1
	if c1 == 2 {
		goto ak
	}
	a5 = ak
	a6 = ak
al:
	c8 = m.G1
	if c8 == 2 {
		goto am
	}
	al = ak
an:
	df = m.G1
	if df == 0 {
		goto ao
	}
	S = a5
	g = a6
ap:
	dh = m.G1
	a7 = 0
	if base.B2i32(dh == a7)|base.B2i32(al == a7) != 0 {
		goto aq
	}
	an = S
ar:
	dk = m.G1
	if dk != 0 {
		goto as
	}
	ao = base.B2i32(an == 0)
at:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	ap = ao
av:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(al == 1) != 0 {
		goto aw
	}
e:
	do = m.G1
	if do == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = 1
	dy = m.G1
	if dy == bc {
		q = f
		r = aj
		s = k
		t = D
		A = aP
		B = ac
		u = G
		v = E
		w = bc
		goto a
	}
	x = b3
	goto x
ak:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = c7
	a6 = c6
	goto al
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ba
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = g
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	b3 = 0
	goto f
am:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	al = de
	goto an
ao:
	dg = m.G0
	am = dg - 32
	m.G0 = am
	S = am + 16
	g = am
	goto ap
aq:
	m.StepsLeft = b - 1
	di = Fn12369(m, 20056512, S)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		a9 = S
		ba = 0
		goto g
	}
	an = di
	goto ar
as:
	ao = an
	goto at
au:
	if ao != 0 {
		goto e
	}
	ap = g + 16
	goto av
aw:
	m.StepsLeft = b - 1
	Fn10254(m, ap)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dn = m.G1
	if dn == a8 {
		a9 = ap
		ba = a8
		goto g
	}
	goto e
ax:
	fh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	bX = 0
	m.StepsLeft = b - 1
	Fn12652(m, g, fh, bX, 1000000000, bX)
	a = m.M
	b = m.StepsLeft
	fi = int64(*(*int32)(unsafe.Add(a, uint32(g)+24)))
	bY = *(*int64)(unsafe.Add(a, uint32(g)))
	fj = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 32
	bZ = fi + bY
	b0 = -1
	if uint64(bZ) < uint64(bY) {
		goto ay
	}
	b1 = bZ
az:
	if fj != 0 {
		goto aA
	}
	b2 = b1
aB:
	b3 = b2
	goto f
ay:
	b1 = b0
	goto az
aA:
	b2 = b0
	goto aB
y:
	ad = x + ac
	dA = base.B2i32(uint64(ad) < uint64(x))
	if uint64(ad) < uint64(x) {
		goto aC
	}
	b4 = ad
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b4
	as = dA
	at = k
	y = x
	z = ad
	l = c + 48
	goto c
aC:
	b4 = -1
	goto aD
z:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	bd = c + 48
	goto A
B:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if be&8192 != 0 {
		goto aE
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f+20)))
	dE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bf = dD
	bg = dE
aF:
	dF = *(*int32)(unsafe.Add(a, _consts[55]))
	o = bg
	H = bf
	T = dF
	goto C
aE:
	bf = f + 12
	bg = int32(uint32(be)>>15) & 127
	goto aF
D:
	au = 0
	dH = m.G1
	if dH == 2 {
		goto aG
	}
	av = T
	aw = 4
	U = 19467648
	bh = au
	bi = au
aH:
	dR = m.G1
	if dR == 2 {
		goto aI
	}
	bj = au
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	ay = bh
	az = bi
aL:
	d3 = m.G1
	bl = 0
	if base.B2i32(d3 == bl)|base.B2i32(bj == bl) != 0 {
		goto aM
	}
	bm = U
aN:
	d6 = m.G1
	if d6 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eg = m.G1
	if eg == 1 {
		q = o
		r = H
		s = T
		t = D
		A = y
		B = z
		u = l
		v = E
		w = 2
		goto a
	}
	h = bn
	goto E
aG:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	dN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	av = dM
	aw = dN
	U = dO
	bh = dQ
	bi = dP
	goto aH
aP:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ay
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	bn = 0
	goto h
aI:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bj = dX
	goto aJ
aK:
	dZ = m.G0
	ax = dZ - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	bk = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bk
	d0 = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+12)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+328)))
	ay = d2
	az = ax
	goto aL
aM:
	m.StepsLeft = b - 1
	d4 = Fn5553(m, ay, av, aw, U)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aP
	}
	bm = d4
	goto aN
aO:
	m.G0 = az + 16
	bn = bm
	goto h
F:
	bo = h + 20
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	bp = ei & 1
	if bp != 0 {
		goto aQ
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = ej
aR:
	V = bq
	aA = bp
	goto G
aQ:
	bq = bo
	goto aR
H:
	aB = 0
	el = m.G1
	if el == 2 {
		goto aS
	}
	aC = aB
	aD = aB
aT:
	es = m.G1
	if es == 2 {
		goto aU
	}
	aE = aB
aV:
	ez = m.G1
	bs = 0
	if base.B2i32(ez == bs)|base.B2i32(aE == bs) != 0 {
		goto aW
	}
	aF = aD
aX:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aE == 1) != 0 {
		goto aY
	}
	p = aC
aZ:
	eF = m.G1
	if eF == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eP = m.G1
	if eP == 1 {
		q = o
		r = H
		s = h
		t = V
		A = y
		B = z
		u = l
		v = aA
		w = 3
		goto a
	}
	W = bx
	goto I
aS:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(br)))
	er = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aC = eq
	aD = er
	goto aT
j:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bv
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aC
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bu
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	bx = 0
	goto i
aU:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aE = ey
	goto aV
aW:
	m.StepsLeft = b - 1
	eA = Fn5715(m, 48)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bu = aD
		bv = 0
		goto j
	}
	aF = eA
	goto aX
aY:
	m.StepsLeft = b - 1
	eD = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	bt = 1
	eE = m.G1
	if eE == bt {
		bu = aF
		bv = bt
		goto j
	}
	p = eD
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aF
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 19474448
	*(*int64)(unsafe.Add(a, uint32(p))) = 770
	bx = p
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = base.B2i32(o <= 0)
	goto K
L:
	by = eR
	goto M
N:
	Y = o
	K = H
	bz = X
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto a2
	}
	Z = bz
a3:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(j == 4) != 0 {
		goto a4
	}
	aG = Z
a5:
	eX = m.G1
	if eX == 0 {
		goto a6
	}
	bB = Y
	bC = K
a7:
	bD = bB
	aI = bC
	bE = aG
	goto O
a2:
	eT = *(*int32)(unsafe.Add(a, uint32(K)))
	Z = eT
	goto a3
a4:
	m.StepsLeft = b - 1
	eV = Fn8257(m, h, Z)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		q = Y
		r = K
		s = h
		t = Z
		A = y
		B = z
		u = l
		v = W
		w = 4
		goto a
	}
	aG = eV
	goto a5
a6:
	bA = K + 4
	aH = Y - 1
	if aH != 0 {
		Y = aH
		K = bA
		bz = aG
		goto a1
	}
	bB = aH
	bC = bA
	goto a7
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	goto Q
R:
	m.StepsLeft = b - 1
	e0 = Fn8258(m, ae, h, l)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		q = bD
		r = aI
		s = h
		t = bE
		A = y
		B = z
		u = l
		v = W
		w = 5
		goto a
	}
	bF = e0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 60
	m.G0 = c + 80
	m.StepsLeft = b
	return bF
}
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ck = Fn4147(m, g, 32, X)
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
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = cL
	goto aj
ak:
	a5 = 0
	m.StepsLeft = b - 1
	Fn4979(m, ag, 16967615, a5)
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
	a6 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a6
	ah = a6
	goto ap
aq:
	a7 = 0
	m.StepsLeft = b - 1
	cR = Fn5538(m, ah, a7, 32794, 1610612736, a7, 16)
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
	Fn5548(m, C)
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
	cW = Fn5715(m, N)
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
	dc = Fn4142(m, g, h, c, 4, 0, 65)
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
	dg = Fn8446(m, V, d, o)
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
	dn = Fn8446(m, V, d, o)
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
	du = Fn4143(m, d, c, 4, 0, 65)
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
	Fn5740(m, dz, dy)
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
	dB = Fn8489(m, am, an, ao)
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
	dV = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = dV
	aU = ap
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4979(m, aT, 16960803, aU)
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
func Fn8669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cY = Fn4504(m, j)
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
	c1 = Fn4511(m, aL)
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
	c6 = Fn9431(m, ad, aN, aM)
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
	dG = Fn4504(m, ag)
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
	dJ = *(*int32)(unsafe.Add(a, _consts[56]))
	if dJ <= bN {
		aT = 0
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[57])))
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
	dX = *(*int32)(unsafe.Add(a, _consts[58]))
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
	ep = *(*int32)(unsafe.Add(a, _consts[59]))
	U = bX
	aY = ep
	goto aV
aW:
	m.StepsLeft = b - 1
	er = Fn4506(m, ai)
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
	eu = Fn4538(m, aZ)
	a = m.M
	b = m.StepsLeft
	ak = eu
	goto aZ
a0:
	m.StepsLeft = b - 1
	ew = Fn4506(m, T)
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
	ez = Fn4538(m, a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(U))) = ak
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4979(m, aY, 16967298, U)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	W = 16860647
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
	fc = Fn10914(m)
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
	fg = Fn11036(m, ap)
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
	fl = Fn4987(m, 0, aq, ar, W, J)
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
	fo = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a9
	fp = *(*int32)(unsafe.Add(a, _consts[17]))
	ba = fo
	bb = fp
	bc = r + 12
	goto bn
bo:
	b7 = 1
	m.StepsLeft = b - 1
	fr = Fn10891(m, ba, bb, b7, bc)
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
	fG = *(*int32)(unsafe.Add(a, _consts[6]))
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
	fY = Fn4504(m, ax)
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
	f1 = *(*int32)(unsafe.Add(a, _consts[56]))
	if f1 <= cd {
		bk = 0
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[57])))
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
	Fn4979(m, Y, 16814031, x)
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
	gj = *(*int32)(unsafe.Add(a, _consts[19]))
	bl = gj
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, bl, 16832778, 0)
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
func Fn8706(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cs, ct, cu, cv, cw, x, cx, cy, cz, cA, cB, c, aY, af, aZ int32
	var y, cC, cD, cE, cF, cG, cH, cI, e, cJ, cK, a0, cL, ag, d, cM int32
	var cN, ah, ai, a1, a2, a3, cO, a4, cP, a5, f, C, cQ, aj, cR, a6 int32
	var a7, cS, cT, a8, a9, ak, p, cU, ba, al, cV, bb, cW, cX, q, cY int32
	var cZ, c0, bc, bd, D, be, bf, c1, c2, bg, c3, bh, E, c4, c5, am int32
	var bi, bj, c6, c7, bk, F, c8, c9, bl, bm, an, ao, bn, da, db, bo int32
	var ap, bp, aq, bq, br, bs, bt, G, H, g, dc, dd, bu, I, J, de int32
	var ar, df, dg, dh, di, dj, r, dk, dl, dm, dn, do, dp, as, K, L int32
	var N, bv, bw, dq, dr, ds, dt, du, dv, dw, at, dx, dy, au, bx, dz int32
	var dA, dB, O, P, av, dC, by, bz, dD, dE, h, dF, dG, bA, Q, R int32
	var aw, dH, bB, bC, bD, dI, bE, bF, bG, bH, dJ, bI, dK, dL, bJ, bK int32
	var bL, bM, dM, dN, dO, dP, dQ, dR, s, dS, dT, dU, bN, dV, i, dW int32
	var bO, bP, ax, dX, ay, dY, dZ, z, d0, bQ, bR, A, d1, d2, bS, S int32
	var T, d3, az, d4, d5, d6, d7, d8, t, d9, ea, eb, ec, ed, ee, aA int32
	var U, V, W, bT, bU, ef, eg, eh, ei, ej, ek, el, aB, em, en, aC int32
	var bV, eo, ep, eq, X, Y, aD, er, bW, bX, es, et, j, eu, ev, bY int32
	var Z, aa, aE, ew, bZ, b0, b1, ex, b2, b3, b4, b5, ey, b6, ez, eA int32
	var b7, b8, b9, ca, eB, eC, eD, eE, eF, eG, u, eH, eI, eJ, cb, eK int32
	var v, eL, cc, cd, aF, eM, aG, eN, eO, ab, eP, ce, ac, aH, aI, eQ int32
	var aJ, aK, aL, eR, cf, eS, eT, eU, eV, eW, aM, eX, eY, eZ, ad, aN int32
	var aO, e0, e1, e2, e3, e4, e5, e6, aP, e7, cg, e8, e9, aQ, fa, ch int32
	var fb, fc, ci, cj, fd, fe, ff, fg, fh, fi, aR, fj, fk, fl, fm, fn int32
	var ck, cl, cm, fo, cn, fp, fq, fr, fs, ft, aS, fu, fv, fw, ae, aT int32
	var aU, fx, fy, fz, fA, fB, fC, fD, aV, fE, co, fF, fG, aW, fH, cp int32
	var fI, fJ, cq, cr, fK, fL, fM, fN, fO, fP, aX, fQ, fR, fS, fT, fU int32
	var k, l, n, o, fV, fW, fX, fY, fZ, f0, B, f1, f2, f3 int32
	w = 0
	cs = m.G1
	if cs == 2 {
		goto l
	}
	c = l0
	aY = w
	af = w
	aZ = w
	y = w
m:
	cC = m.G1
	if cC == 2 {
		goto n
	}
	e = w
o:
	cJ = m.G1
	if cJ == 0 {
		goto p
	}
	ag = aY
	d = aZ
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	f = ag
	C = af
s:
	cQ = m.G1
	if cQ == 0 {
		goto t
	}
	ak = C
	p = y
u:
	cU = m.G1
	if p != 0 {
		goto v
	}
	ba = 1
w:
	al = 0
	cV = m.G1
	if base.B2i32(cV == al)|base.B2i32(e == al) != 0 {
		goto x
	}
	bb = al
y:
	if bb != 0 {
		goto z
	}
	q = ak
A:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = 127
	bd = int32(uint32(c0)>>22) & bc
	D = bd
	be = base.B2i32(bd != bc)
C:
	if be != 0 {
		goto D
	}
	bf = 1
E:
	if bf != 0 {
		goto F
	}
	E = D
G:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	br = E
	bs = q
	bt = p
I:
	G = br
	H = bs
	g = bt
b:
	dc = m.G1
	if dc == 0 {
		goto J
	}
	I = G
	J = H
K:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
	i = I
M:
	dW = m.G1
	if dW == 0 {
		goto N
	}
	ax = J
O:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	z = ax
Q:
	d0 = m.G1
	if d0 == 0 {
		goto R
	}
	bQ = i
	bR = z
	A = g
S:
	d1 = m.G1
	if d1 == 0 {
		goto T
	}
	S = bQ
	T = bR
U:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	v = S
W:
	eL = m.G1
	if eL == 0 {
		goto X
	}
	aF = T
Y:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	ab = aF
aa:
	eP = m.G1
	if ab != 0 {
		goto ab
	}
	ce = 1
ac:
	if ce == 0 {
		ck = v
		cl = ab
		cm = A
		goto ad
	}
	ac = v
	aH = ab
	aI = A
e:
	eQ = m.G1
	if eQ == 0 {
		goto ae
	}
	aJ = ac
	aK = aH
	aL = aI
af:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
ah:
	fn = m.G1
	if fn == 0 {
		goto ai
	}
	ck = aJ
	cl = aK
	cm = aL
ad:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	fU = m.G1
	if fU == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = cx
	aY = cB
	af = cy
	aZ = cz
	y = cA
	goto m
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = o
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return 0
n:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	e = cI
	goto o
p:
	cK = m.G0
	a0 = cK - 96
	m.G0 = a0
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = cL
	d = a0
	goto q
r:
	if ag == 0 {
		goto am
	}
an:
	a5 = *(*int32)(unsafe.Add(a, _consts[61]))
	f = a5
	C = base.B2i32(a5 == 0)
	goto s
am:
	cN = m.G0
	ah = 16
	ai = cN - ah
	m.G0 = ai
	m.StepsLeft = b - 1
	a1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	cO = *(*int32)(unsafe.Add(a, uint32(a2+ah)))
	a4 = *(*int32)(unsafe.Add(a, uint32(cO+32)))
	m.G0 = ai + ah
	cP = base.B2i32(base.B2i32(a4 == a3) == 0)
	if base.B2i32(a4 == a3) == 0 {
		bQ = cP
		bR = af
		A = y
		goto S
	}
	goto an
t:
	if C != 0 {
		G = f
		H = C
		g = y
		goto b
	}
	aj = 12
	cR = *(*int32)(unsafe.Add(a, uint32(f+aj)))
	a6 = *(*int32)(unsafe.Add(a, uint32(cR+aj)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	cS = base.B2i32(a6 != a7)
	if a6 != a7 {
		G = f
		H = cS
		g = y
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = 127
	a9 = int32(uint32(cT)>>22) & a8
	ak = a9
	p = base.B2i32(a9 != a8)
	goto u
v:
	ba = cU
	goto w
x:
	bb = ba
	goto y
z:
	m.StepsLeft = b - 1
	cW = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = f
		l = ak
		n = p
		o = 0
		goto a
	}
	q = cW
	goto A
B:
	D = f
	be = p
	goto C
D:
	bf = cY
	goto E
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 1) != 0 {
		goto ao
	}
	bh = D
ap:
	E = bh
	goto G
ao:
	m.StepsLeft = b - 1
	c2 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	bg = 1
	c3 = m.G1
	if c3 == bg {
		k = D
		l = q
		n = p
		o = bg
		goto a
	}
	bh = c2
	goto ap
H:
	c5 = base.B2i32(E != q)
	if E != q {
		G = c5
		H = q
		g = p
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[61]))
	bi = *(*int32)(unsafe.Add(a, uint32(am+12)))
	bj = bi + 16
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if c6&32 != 0 {
		goto aq
	}
	bk = bj
ar:
	F = c + 16
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c8&32 != 0 {
		goto as
	}
	bl = F
at:
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bm != 0 {
		goto au
	}
av:
	aq = 0
aw:
	bq = base.B2i32(aq == 0)
	if aq == 0 {
		ac = am
		aH = bq
		aI = F
		goto e
	}
	br = am
	bs = bq
	bt = F
	goto I
aq:
	c7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = c7
	goto ar
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	bl = c9
	goto at
au:
	an = bk
	ao = bl
	bn = bm
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bo = da - db
	if bo != 0 {
		aq = bo
		goto aw
	}
	ap = 1
	bp = bn - ap
	if bp != 0 {
		an = an + ap
		ao = ao + ap
		bn = bp
		goto ax
	}
	goto av
J:
	dd = *(*int32)(unsafe.Add(a, _consts[62]))
	bu = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	I = dd
	J = bu
	goto K
L:
	ar = 0
	df = m.G1
	if df == 2 {
		goto ay
	}
	as = J
	K = I
	L = 6
	N = 424
	bv = ar
	bw = ar
az:
	dq = m.G1
	if dq == 2 {
		goto aA
	}
	at = ar
aB:
	dx = m.G1
	if dx == 0 {
		goto aC
	}
	O = as
	P = bv
	av = bw
aD:
	dC = m.G1
	by = 0
	if base.B2i32(dC == by)|base.B2i32(at == by) != 0 {
		goto aE
	}
	h = O
aF:
	dF = m.G1
	dG = m.G1
	if dG != 0 {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if h&3 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q&31 != 26 {
		goto c
	}
	if Q&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q & -131078
	bC = Q
	bD = bA
aH:
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	bE = bC
	bF = bD
	bG = base.B2i32(dI&64 == 0)
aI:
	if bG != 0 {
		goto aJ
	}
	bH = 1
aK:
	if bH != 0 {
		goto aL
	}
aM:
	dL = m.G1
	if dL == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		k = I
		l = J
		n = g
		o = 2
		goto a
	}
	i = bN
	goto M
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 24
	dj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	do = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	as = dk
	K = dp
	L = dl
	N = dm
	bv = dn
	bw = do
	goto az
g:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bM
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = av
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 24
	bN = 0
	goto f
aA:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	at = dw
	goto aB
aC:
	dy = m.G0
	au = dy - 16
	m.G0 = au
	bx = 12
	dz = *(*int32)(unsafe.Add(a, uint32(as+28)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bx)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+328)))
	O = dB
	P = au
	av = au + bx
	goto aD
aE:
	bz = 1
	m.StepsLeft = b - 1
	dD = Fn5539(m, O, K, L, bz, N, av)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bz {
		bJ = O
		bK = L
		bL = N
		bM = 0
		goto g
	}
	h = dD
	goto aF
aG:
	bE = L
	bF = N
	bG = K
	goto aI
c:
	R = int32(uint32(bA-12) >> 2)
	aw = 127
	dH = base.B2i32(uint32(R) < uint32(aw))
	if uint32(R) < uint32(aw) {
		goto aO
	}
	bB = aw
aP:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bB<<19 | 1610612736
	bC = dH
	bD = R
	goto aH
aO:
	bB = R
	goto aP
aJ:
	bH = dF
	goto aK
aL:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(at == 1) != 0 {
		goto aQ
	}
aR:
	goto aM
aQ:
	m.StepsLeft = b - 1
	Fn5540(m, h)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dK = m.G1
	if dK == bI {
		bJ = h
		bK = bE
		bL = bF
		bM = bI
		goto g
	}
	goto aR
aN:
	m.G0 = P + 16
	bN = h
	goto f
N:
	bO = i + 12
	bP = 0
	base.MemoryFill(m, bO, bP, int32(408))
	base.MemoryFill(m, d, bP, int32(90))
	ax = bO
	goto O
P:
	ay = 0
	m.StepsLeft = b - 1
	dY = Fn8697(m, i, c, ay, d, ay, ay)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = i
		l = ax
		n = g
		o = 3
		goto a
	}
	z = dY
	goto Q
R:
	if z != 0 {
		aJ = i
		aK = z
		aL = g
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = i
	ac = i
	aH = z
	aI = g
	goto e
T:
	d2 = *(*int32)(unsafe.Add(a, _consts[62]))
	bS = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	S = d2
	T = bS
	goto U
V:
	az = 0
	d4 = m.G1
	if d4 == 2 {
		goto aS
	}
	aA = T
	U = S
	V = 6
	W = 424
	bT = az
	bU = az
aT:
	ef = m.G1
	if ef == 2 {
		goto aU
	}
	aB = az
aV:
	em = m.G1
	if em == 0 {
		goto aW
	}
	X = aA
	Y = bT
	aD = bU
aX:
	er = m.G1
	bW = 0
	if base.B2i32(er == bW)|base.B2i32(aB == bW) != 0 {
		goto aY
	}
	j = X
aZ:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto a0
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if j&3 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Z&31 != 26 {
		goto d
	}
	if Z&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z & -131078
	b0 = Z
	b1 = bY
a1:
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	b2 = b0
	b3 = b1
	b4 = base.B2i32(ex&64 == 0)
a2:
	if b4 != 0 {
		goto a3
	}
	b5 = 1
a4:
	if b5 != 0 {
		goto a5
	}
a6:
	eA = m.G1
	if eA == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eK = m.G1
	if eK == 1 {
		k = S
		l = T
		n = A
		o = 4
		goto a
	}
	v = cb
	goto W
aS:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 24
	d8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	ea = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aA = d9
	U = ee
	V = ea
	W = eb
	bT = ec
	bU = ed
	goto aT
i:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = ca
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aD
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 24
	cb = 0
	goto h
aU:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aB = el
	goto aV
aW:
	en = m.G0
	aC = en - 16
	m.G0 = aC
	bV = 12
	eo = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+bV)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+328)))
	X = eq
	Y = aC
	aD = aC + bV
	goto aX
aY:
	bX = 1
	m.StepsLeft = b - 1
	es = Fn5539(m, X, U, V, bX, W, aD)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bX {
		b7 = X
		b8 = V
		b9 = W
		ca = 0
		goto i
	}
	j = es
	goto aZ
a0:
	b2 = V
	b3 = W
	b4 = U
	goto a2
d:
	aa = int32(uint32(bY-12) >> 2)
	aE = 127
	ew = base.B2i32(uint32(aa) < uint32(aE))
	if uint32(aa) < uint32(aE) {
		goto a8
	}
	bZ = aE
a9:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bZ<<19 | 1610612736
	b0 = ew
	b1 = aa
	goto a1
a8:
	bZ = aa
	goto a9
a3:
	b5 = eu
	goto a4
a5:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aB == 1) != 0 {
		goto ba
	}
bb:
	goto a6
ba:
	m.StepsLeft = b - 1
	Fn5540(m, j)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ez = m.G1
	if ez == b6 {
		b7 = j
		b8 = b2
		b9 = b3
		ca = b6
		goto i
	}
	goto bb
a7:
	m.G0 = Y + 16
	cb = j
	goto h
X:
	cc = v + 12
	cd = 0
	base.MemoryFill(m, cc, cd, int32(408))
	base.MemoryFill(m, d, cd, int32(90))
	aF = cc
	goto Y
Z:
	aG = 0
	m.StepsLeft = b - 1
	eN = Fn8697(m, v, c, aG, d, aG, aG)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		k = v
		l = aF
		n = A
		o = 5
		goto a
	}
	ab = eN
	goto aa
ab:
	ce = eP
	goto ac
ae:
	m.G0 = d + 96
	m.StepsLeft = b
	return ac
ag:
	cf = 0
	eS = m.G1
	if eS == 2 {
		goto bc
	}
	ad = c
	aN = cf
	aO = d
bd:
	e0 = m.G1
	if e0 == 2 {
		goto be
	}
	aP = cf
bf:
	e7 = m.G1
	cg = 0
	if base.B2i32(e7 == cg)|base.B2i32(aP == cg) != 0 {
		goto bg
	}
	aQ = ad
bh:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aP == 1) != 0 {
		goto bi
	}
bj:
	fc = m.G1
	if fc == 0 {
		goto bk
	}
bl:
	fm = m.G1
	if fm == 1 {
		k = aJ
		l = aK
		n = aL
		o = 6
		goto a
	}
	goto ah
bc:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aM)))
	eY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ad = eX
	aN = eY
	aO = eZ
	goto bd
j:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = cj
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ci
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aO
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto bl
be:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aP = e6
	goto bf
bg:
	m.StepsLeft = b - 1
	e8 = Fn8695(m, ad, aN, aO)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		ci = ad
		cj = 0
		goto j
	}
	aQ = e8
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5150(m, aQ)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fb = m.G1
	if fb == ch {
		ci = aQ
		cj = ch
		goto j
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cn = 0
	fp = m.G1
	if fp == 2 {
		goto bm
	}
	ae = c
	aT = cn
	aU = d
bn:
	fx = m.G1
	if fx == 2 {
		goto bo
	}
	aV = cn
bp:
	fE = m.G1
	co = 0
	if base.B2i32(fE == co)|base.B2i32(aV == co) != 0 {
		goto bq
	}
	aW = ae
br:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aV == 1) != 0 {
		goto bs
	}
bt:
	fJ = m.G1
	if fJ == 0 {
		goto bu
	}
bv:
	fT = m.G1
	if fT == 1 {
		k = ck
		l = cl
		n = cm
		o = 7
		goto a
	}
	goto ak
bm:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 12
	ft = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(aS)))
	fv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ae = fu
	aT = fv
	aU = fw
	goto bn
k:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = cr
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cq
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aU
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	goto bv
bo:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	aV = fD
	goto bp
bq:
	m.StepsLeft = b - 1
	fF = Fn8695(m, ae, aT, aU)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cq = ae
		cr = 0
		goto k
	}
	aW = fF
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5150(m, aW)
	a = m.M
	b = m.StepsLeft
	cp = 1
	fI = m.G1
	if fI == cp {
		cq = aW
		cr = cp
		goto k
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bm, bn, bo, bp, bq, h, br, bs, bt, bu, bv, bw, bx, f, d int32
	var c, aE, G, r, aF, by, bz, bA, bB, bC, bD, bE, g, bF, bG, aG int32
	var aH, bH, x, s, bI, aI, H, t, bJ, bK, aJ, bL, bM, y, bN, aK int32
	var aL, e, aM, bO, aN, I, u, J, bP, aO, z, A, bQ, bR, bS, aP int32
	var bT, aQ, B, bU, aR, aS, aT, aU, K, bV, aV, v, C, bW, X, aW int32
	var bX, bY, bZ, aX, aY, Y, aZ, Z, D, b0, aa, a0, b1, b2, a1, L int32
	var N, O, ab, ac, b3, b4, b5, E, b6, b7, a2, a3, a4, P, Q, R int32
	var S, F, b8, a5, ad, ae, af, ag, ah, b9, ca, T, cb, cc, cd, U int32
	var ai, aj, ak, al, am, ce, a6, cf, cg, ch, ci, cj, an, ck, cl, cm int32
	var V, ao, ap, cn, co, cp, cq, cr, cs, ct, aq, cu, a7, cv, cw, ar int32
	var cx, a8, cy, cz, a9, ba, cA, cB, cC, cD, cE, cF, as, cG, cH, cI int32
	var cJ, cK, at, au, av, aw, W, ax, cL, bb, cM, cN, cO, cP, cQ, bc int32
	var cR, cS, ay, bd, cT, cU, cV, cW, cX, cY, cZ, be, c0, c1, az, c2 int32
	var aA, aB, c3, bf, c4, c5, c6, c7, c8, c9, da, db, bg, dc, dd, de int32
	var df, dg, bh, bi, bj, bk, bl, aC, dh, di, aD, dj, dk, dl, i, j int32
	var k, l, n, o, p, dm, dn, do, dp, dq, dr, q, ds, dt, du int32
	w = 0
	bm = m.G1
	if bm == 2 {
		goto d
	}
	f = l0
	d = l1
	c = l2
	aE = w
	G = w
	r = w
	aF = w
e:
	by = m.G1
	if by == 2 {
		goto f
	}
	g = w
g:
	bF = m.G1
	if bF == 0 {
		goto h
	}
	x = aE
	s = aF
i:
	bI = m.G1
	if bI == 0 {
		goto j
	}
	H = x
	t = G
k:
	bJ = m.G1
	if bJ|H == 0 {
		goto l
	}
	bK = m.G1
	aJ = 0
	if base.B2i32(bK == aJ)|base.B2i32(g == aJ) != 0 {
		goto m
	}
	y = H
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	aL = r
p:
	e = y
	aM = aL
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
	I = f
	u = t
	J = aM
s:
	bP = m.G1
	if bP == 0 {
		goto t
	}
	z = I
	A = d
u:
	bQ = m.G1
	if bQ|A == 0 {
		B = z >> 1
		goto v
	}
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	aQ = J
x:
	B = aQ
v:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	aS = z
z:
	aT = aS
	aU = A
	K = B
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	v = aT
	C = aU
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	L = v
	N = C
	O = c
	ab = e
	ac = u
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	E = O
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	a3 = L
	a4 = ac
I:
	P = a3
	Q = N
	R = E
	S = ab
	F = a4
b:
	b8 = m.G1
	if b8 == 0 {
		goto J
	}
	a5 = P
	ad = Q
	ae = R
	af = S
	ag = F
	ah = K
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	T = a5
M:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	U = T
	ai = ad
	aj = ae
	ak = af
	al = ag
	am = ah
Q:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
S:
	cK = m.G1
	if cK == 0 {
		goto T
	}
	at = U
	au = ai
	av = aj
	aw = ak
	W = al
	ax = am
U:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	dg = m.G1
	if dg == 0 {
		goto X
	}
	bh = at
	bi = au
	bj = av
	bk = aw
	bl = W
	aC = ax
Y:
	dh = m.G1
	if dh == 0 {
		goto Z
	}
	aD = bh
aa:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
ac:
	dl = m.G1
	if dl == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 28
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = br
	d = bx
	c = bs
	aE = bt
	G = bu
	r = bv
	aF = bw
	goto e
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = p
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = s
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 28
	m.StepsLeft = b
	return 0
f:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	g = bE
	goto g
h:
	bG = m.G0
	aG = 16
	aH = bG - aG
	m.G0 = aH
	bH = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	x = base.B2i32(bH == 0)
	s = aH
	goto i
j:
	if x != 0 {
		a5 = f
		ad = d
		ae = c
		af = x
		ag = G
		ah = r
		goto K
	}
	if uint32(f-3) <= 4294967293 {
		U = f
		ai = d
		aj = c
		ak = x
		al = G
		am = r
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	H = base.B2i32(aI&1 == 0)
	t = aI
	goto k
l:
	e = t >> 1
	aM = r
	goto q
m:
	m.StepsLeft = b - 1
	bL = Fn8782(m, c, t)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		i = f
		j = d
		k = c
		l = H
		n = t
		o = r
		p = 0
		goto a
	}
	y = bL
	goto n
o:
	aK = base.B2i32(y < 0)
	if y < 0 {
		at = f
		au = d
		av = c
		aw = y
		W = t
		ax = aK
		goto U
	}
	aL = aK
	goto p
r:
	aN = 2
	I = base.B2i32(uint32(f) < uint32(aN))
	u = aN
	J = 10
	goto s
t:
	if I != 0 {
		aT = I
		aU = d
		K = J
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = aO
	A = base.B2i32(aO&1 == 0)
	goto u
w:
	m.StepsLeft = b - 1
	bS = Fn7346(m, z)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bT = m.G1
	if bT == aP {
		i = z
		j = A
		k = c
		l = e
		n = u
		o = J
		p = aP
		goto a
	}
	aQ = bS
	goto x
y:
	aR = base.B2i32(B < 0)
	if B < 0 {
		bh = aR
		bi = A
		bj = c
		bk = e
		bl = u
		aC = B
		goto Y
	}
	aS = aR
	goto z
B:
	aV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	v = aV
	C = base.B2i32(aV <= e)
	goto C
D:
	if C != 0 {
		P = v
		Q = C
		R = c
		S = e
		F = u
		goto b
	}
	if e < 0 {
		goto ae
	}
	aW = e
af:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bX&32 != 0 {
		goto ag
	}
	aX = c + 36
	aY = aX
	Y = aX + v<<2
ah:
	aZ = 2
	Z = aW << (uint(aZ) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(aY+Z)))
	if D < 0 {
		P = Y
		Q = Z
		R = c
		S = D
		F = aZ
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a0 = aa + 16
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if b1&32 != 0 {
		goto ai
	}
	a1 = a0
aj:
	L = b0 - D
	N = a1 + D
	O = s + 12
	ab = D
	ac = aa
	goto E
ae:
	X = v + e
	if X <= 0 {
		P = v
		Q = C
		R = c
		S = X
		F = u
		goto b
	}
	aW = X
	goto af
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aY = bY
	Y = bZ
	goto ah
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = b2
	goto aj
F:
	m.StepsLeft = b - 1
	b4 = Fn4151(m, N, L, O, 0, K, 7)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		i = L
		j = N
		k = O
		l = ab
		n = ac
		o = K
		p = 2
		goto a
	}
	E = b4
	goto G
H:
	b7 = base.B2i32(E == 2)
	if E == 2 {
		goto ak
	}
	a2 = E
al:
	a3 = b7
	a4 = a2
	goto I
ak:
	a2 = 1
	goto al
J:
	m.G0 = s + 16
	m.StepsLeft = b
	return F
L:
	ca = *(*int32)(unsafe.Add(a, _consts[19]))
	T = ca
	goto M
N:
	m.StepsLeft = b - 1
	Fn4979(m, T, 16911137, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = T
		j = ad
		k = ae
		l = af
		n = ag
		o = ah
		p = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a6 = 2
	cf = m.G1
	if cf == a6 {
		goto am
	}
	V = U
	ao = 1
	ap = a6
an:
	cn = m.G1
	if cn == 2 {
		goto ao
	}
	aq = 0
ap:
	cu = m.G1
	a7 = 0
	if base.B2i32(cu == a7)|base.B2i32(aq == a7) != 0 {
		goto aq
	}
	ar = V
ar:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(aq == 1) != 0 {
		goto as
	}
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
av:
	cJ = m.G1
	if cJ == 1 {
		i = U
		j = ai
		k = aj
		l = ak
		n = al
		o = am
		p = 4
		goto a
	}
	goto S
am:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(an)))
	cl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+8))
	V = ck
	ao = cl
	ap = cm
	goto an
c:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ba
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a9
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	goto av
ao:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aq = ct
	goto ap
aq:
	m.StepsLeft = b - 1
	cv = Fn10738(m, V, ao, ap)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		a9 = V
		ba = 0
		goto c
	}
	ar = cv
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5150(m, ar)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cy = m.G1
	if cy == a8 {
		a9 = ar
		ba = a8
		goto c
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bb = 0
	cM = m.G1
	if cM == 2 {
		goto aw
	}
	ay = W
	bd = bb
ax:
	cT = m.G1
	if cT == 2 {
		goto ay
	}
	be = bb
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	aA = ay
	aB = bd
aB:
	c3 = m.G1
	bf = 0
	if base.B2i32(c3 == bf)|base.B2i32(be == bf) != 0 {
		goto aC
	}
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
aF:
	df = m.G1
	if df == 1 {
		i = at
		j = au
		k = av
		l = aw
		n = W
		o = ax
		p = 5
		goto a
	}
	goto W
aw:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)))
	cS = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ay = cR
	bd = cS
	goto ax
aG:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aA
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aB
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	goto aF
ay:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	be = cZ
	goto az
aA:
	c1 = m.G0
	az = c1 - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	c2 = *(*int32)(unsafe.Add(a, _consts[63]))
	aA = c2
	aB = az
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4979(m, aA, 16999111, aB)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = di
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4979(m, aD, 16906206, s)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		i = aD
		j = bi
		k = bj
		l = bk
		n = bl
		o = aC
		p = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bY, bZ, b0, b1, b2, e, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var j, ao, ap, aT, aU, aV, aW, aX, k, cc, cd, ce, cf, cg, ch, ci int32
	var g, cj, ck, c, aq, ar, cl, cm, D, cn, as, aY, aZ, a0, at, a1 int32
	var co, a2, cp, au, av, l, d, O, E, F, n, cq, a3, cr, cs, o int32
	var ct, cu, a4, cv, cw, cx, cy, cz, a5, cA, cB, P, a6, cC, cD, aw int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, a7, cM, cN, a8, cO, cP, cQ, cR int32
	var cS, cT, cU, a9, cV, cW, cX, ba, bb, cY, h, cZ, c0, Q, R, S int32
	var c1, bc, c2, c3, c4, c5, c6, T, c7, c8, c9, da, U, ax, ay, az int32
	var db, dc, dd, de, df, dg, dh, di, bd, be, dj, dk, bf, dl, dm, dn int32
	var do, dp, dq, dr, V, ds, dt, du, bg, dv, aA, dw, dx, dy, W, X int32
	var aB, Y, dz, dA, G, dB, H, dC, dD, dE, dF, dG, Z, dH, dI, dJ int32
	var dK, I, bh, bi, bj, dL, dM, dN, dO, dP, dQ, dR, bk, dS, dT, bl int32
	var bm, bn, bo, dU, bp, bq, br, dV, dW, dX, aC, bs, aD, aE, aF, bt int32
	var bu, aG, dY, bv, dZ, d0, d1, d2, d3, d4, d5, d6, aa, d7, d8, d9 int32
	var bw, ea, aH, eb, ec, ed, ab, ac, ee, J, ef, eg, eh, ei, ej, z int32
	var ek, el, em, en, eo, ep, A, K, bx, by, bz, bA, eq, er, es, et int32
	var eu, ev, ew, aI, ex, bB, bC, aJ, bD, ad, bE, L, ey, ez, eA, ae int32
	var eB, eC, eD, af, eE, eF, ag, eG, bF, bG, eH, eI, bH, eJ, bI, bJ int32
	var eK, bK, eL, eM, eN, bL, ah, eO, eP, bM, bN, eQ, eR, eS, eT, eU int32
	var eV, B, eW, eX, eY, eZ, ai, C, aK, aj, ak, aL, aM, e0, e1, aN int32
	var e2, bO, aO, aP, bP, e3, N, e4, e5, al, e6, e7, bQ, e8, e9, aQ int32
	var p, fa, fb, fc, am, fd, fe, an, ff, fg, fh, bR, fi, bS, fj, fk int32
	var fl, fm, fn, fo, fp, fq, aR, fr, fs, ft, fu, fv, fw, fx, bT, fy int32
	var bU, fz, aS, fA, bV, bW, fB, fC, fD, fE, fF, fG, fH, bX, fI, fJ int32
	var fK, fL, fM, fN, fO, q, r, s, t, u, v, w, x, y, fP, fQ int32
	var fR, fS, fT, fU, f, fV, fW, fX int32
	_, _ = eH, fg
	i = 0
	bY = m.G1
	if bY == 2 {
		goto i
	}
	j = l0
	ao = l1
	ap = l2
	aT = i
	aU = i
	aV = i
	aW = i
	aX = i
	k = i
j:
	cc = m.G1
	if cc == 2 {
		goto k
	}
	g = i
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	av = ao
	l = ap
	d = aT
	O = aU
	E = aV
	F = aW
	n = aX
n:
	cq = m.G1
	a3 = 0
	if base.B2i32(cq == a3)|base.B2i32(g == a3) != 0 {
		goto o
	}
	o = av
p:
	ct = m.G1
	if ct == 0 {
		goto q
	}
r:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	h = O
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	Q = o
	R = E
	S = F
v:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	aA = j
x:
	dw = m.G1
	if dw == 0 {
		goto y
	}
	W = aA
	X = Q
	aB = R
	Y = S
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	G = l
B:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	aH = aB
D:
	eb = m.G1
	if eb == 0 {
		goto E
	}
	ab = n
	ac = k
F:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	ai = W
	C = X
	aK = G
	aj = aH
	ak = Y
	aL = ab
	aM = ac
I:
	e0 = m.G1
	if e0 == 0 {
		goto J
	}
	aQ = C
	p = aK
K:
	fa = m.G1
	if fa == 0 {
		goto L
	}
	am = aQ
M:
	fd = m.G1
	if fd == 0 {
		goto N
	}
	an = am
O:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	bR = an
R:
	fi = m.G1
	if fi == 0 {
		goto S
	}
	bS = bR
T:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
V:
	fO = m.G1
	if fO == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 36
	b2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = b3
	ao = cb
	ap = b4
	aT = b5
	aU = b6
	aV = b8
	aW = b7
	aX = b9
	k = ca
	goto j
a:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = y
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 36
	m.StepsLeft = b
	return 0
k:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	g = ci
	goto l
m:
	ck = m.G0
	c = ck - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ao
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
	ar = aq + 20
	cl = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cm | 2
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(D+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	aY = 12
	aZ = *(*int32)(unsafe.Add(a, uint32(D+aY)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	at = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at+44)))
	co = *(*int32)(unsafe.Add(a, uint32(a0+aY)))
	a2 = base.B2i32(a1 != co)
	if a2 == as {
		goto X
	}
	au = as
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	av = au
	l = D
	d = c
	O = a2
	E = at
	F = aZ
	n = a1
	goto n
X:
	cp = *(*int32)(unsafe.Add(a, uint32(at+48)))
	au = cp
	goto Y
o:
	m.StepsLeft = b - 1
	cr = Fn5715(m, 65560)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		q = j
		r = av
		s = l
		t = O
		u = E
		v = F
		w = n
		x = k
		y = 0
		goto a
	}
	o = cr
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	goto r
s:
	a4 = 0
	cv = m.G1
	if cv == 2 {
		goto Z
	}
	P = o
	a6 = a4
aa:
	cC = m.G0
	cD = m.G1
	if cD != 0 {
		goto ab
	}
	aw = cC
ac:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto ad
	}
	a7 = a4
ae:
	if base.B2i32(cE == 0)|base.B2i32(a7 == 0) != 0 {
		goto af
	}
	a8 = P
ag:
	cO = m.G1
	if cO == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = 1
	cY = m.G1
	if cY == bb {
		q = j
		r = o
		s = l
		t = O
		u = E
		v = F
		w = n
		x = k
		y = bb
		goto a
	}
	h = ba
	goto t
ai:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = P
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aw
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	ba = 0
	goto e
Z:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(a5)))
	cB = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	P = cA
	a6 = cB
	goto aa
ab:
	aw = a6
	goto ac
ad:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a7 = cL
	goto ae
af:
	m.StepsLeft = b - 1
	cM = Fn12298(m, P)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ai
	}
	a8 = cM
	goto ag
ah:
	m.G0 = aw
	ba = a8
	goto e
u:
	if h != 0 {
		W = j
		X = o
		aB = E
		Y = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l+12))) = d
	c0 = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = c0
	R = 0
	S = d + 40
	goto v
w:
	bc = 2
	c2 = m.G1
	if c2 == bc {
		goto aj
	}
	U = j
	ax = Q
	ay = bc
	az = S
ak:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto al
	}
	bd = 0
am:
	if base.B2i32(db == 0)|base.B2i32(bd == 0) != 0 {
		goto an
	}
	bf = U
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dv = m.G1
	if dv == 1 {
		q = j
		r = Q
		s = l
		t = h
		u = R
		v = S
		w = n
		x = k
		y = 2
		goto a
	}
	aA = bg
	goto x
aj:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(T)))
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	da = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = c7
	ax = c8
	ay = c9
	az = da
	goto ak
aq:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	bg = 0
	goto f
al:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bd = di
	goto am
an:
	be = 1
	m.StepsLeft = b - 1
	dj = Fn10805(m, U, ax, ay, az, be)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == be {
		goto aq
	}
	bf = dj
	goto ao
ap:
	bg = bf
	goto f
y:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = aA
	C = dx
	aK = l
	aj = R
	ak = dy
	aL = n
	aM = k
	goto I
A:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = dA
	goto B
C:
	H = 0
	dC = m.G1
	if dC == 2 {
		goto ar
	}
	I = G
	bh = H
	bi = H
	bj = H
as:
	dL = m.G1
	if dL == 2 {
		goto at
	}
	bk = H
au:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto av
	}
	bl = 12
	bm = *(*int32)(unsafe.Add(a, uint32(I+bl)))
	bn = 16
	bo = bm + bn
	dU = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I+28)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+bn)))
	dV = *(*int32)(unsafe.Add(a, uint32(br+44)))
	dW = *(*int32)(unsafe.Add(a, uint32(bq+bl)))
	if dV == dW {
		goto aw
	}
	aC = bp
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(bm+20)))
	aD = dU
	aE = bs
	aF = aC
	bt = base.B2i32(aC == bs)
ay:
	if bt != 0 {
		goto az
	}
	bu = 1
aA:
	aG = 0
	dY = m.G1
	if base.B2i32(dY == aG)|base.B2i32(bk == aG) != 0 {
		goto aB
	}
	bv = aG
aC:
	if bv != 0 {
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
g:
	ea = m.G1
	if ea == 1 {
		q = W
		r = X
		s = G
		t = h
		u = aB
		v = Y
		w = n
		x = k
		y = 3
		goto a
	}
	aH = bw
	goto D
ar:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(Z)))
	dI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	I = dH
	bh = dK
	bi = dI
	bj = dJ
	goto as
aG:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bw = 0
	goto g
at:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bk = dR
	goto au
av:
	aD = bh
	aE = bi
	aF = bj
	bt = H
	goto ay
aw:
	dX = *(*int32)(unsafe.Add(a, uint32(br+48)))
	aC = dX
	goto ax
az:
	bu = dS
	goto aA
aB:
	bv = bu
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn11382(m, I, aE, aF)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aG
	}
	goto aE
aF:
	bw = aD
	goto g
E:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = ed
	ac = ec
	goto F
G:
	J = 0
	ef = m.G1
	if ef == 2 {
		goto aH
	}
	A = ab
	K = ac
	bx = J
	by = J
	bz = J
	bA = J
aI:
	eq = m.G1
	if eq == 2 {
		goto aJ
	}
	aI = J
aK:
	ex = m.G1
	if ex == 0 {
		goto aL
	}
	aJ = bx
	bD = bz
	ad = bA
aM:
	bE = by
	L = bD
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey == 0 {
		goto aO
	}
	ae = bE
aP:
	eB = m.G1
	if eB == 0 {
		goto aQ
	}
	af = ae
aR:
	eE = m.G1
	if eE == 0 {
		goto aS
	}
	ag = af
aT:
	eG = m.G1
	bF = 0
	if base.B2i32(eG == bF)|base.B2i32(aI == bF) != 0 {
		goto aU
	}
aV:
	bH = ag
aW:
	eJ = m.G1
	if eJ == 0 {
		goto aX
	}
	bJ = bH
aY:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aI == 1) != 0 {
		goto aZ
	}
a0:
	eM = m.G1
	if eM == 0 {
		goto a1
	}
	bL = L
a2:
	ah = bL
a3:
	eO = m.G1
	if eO == 0 {
		goto a4
	}
c:
	eZ = m.G1
	if eZ == 1 {
		q = W
		r = X
		s = G
		t = h
		u = aH
		v = Y
		w = ab
		x = ac
		y = 4
		goto a
	}
	goto H
aH:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 24
	ej = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	el = *(*int32)(unsafe.Add(a, uint32(z)+4))
	em = *(*int32)(unsafe.Add(a, uint32(z)+8))
	en = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+20))
	A = ek
	K = el
	bx = ep
	by = em
	bz = en
	bA = eo
	goto aI
h:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bN
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aJ
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	goto c
aJ:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aI = ew
	goto aK
aL:
	bB = A + 8
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == K {
		goto c
	}
	aJ = A + 20
	bD = bC
	ad = bB
	goto aM
aO:
	ez = *(*int32)(unsafe.Add(a, uint32(L+16)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	ae = base.B2i32(eA&2147418113 == 1431633921)
	goto aP
aQ:
	if ae != 0 {
		bJ = ae
		goto aY
	}
	eC = *(*int32)(unsafe.Add(a, uint32(A+16)))
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	af = base.B2i32(eC&(eD^-1) == 0)
	goto aR
aS:
	if af != 0 {
		bH = af
		goto aW
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ag = eF
	goto aT
aU:
	bG = 0
	m.StepsLeft = b - 1
	eH = Fn9968(m, ag, bG)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bM = ag
		bN = bG
		goto h
	}
	goto aV
aX:
	bI = L + 28
	*(*int32)(unsafe.Add(a, uint32(ad))) = bI
	ah = bI
	goto a3
aZ:
	m.StepsLeft = b - 1
	Fn10982(m)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eL = m.G1
	if eL == bK {
		bM = bJ
		bN = bK
		goto h
	}
	goto a0
a1:
	eN = *(*int32)(unsafe.Add(a, uint32(ad)))
	bL = eN
	goto a2
a4:
	eP = base.B2i32(K != ah)
	if K != ah {
		bE = eP
		L = ah
		goto aN
	}
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(aK+12))) = ak
	e1 = m.G0
	aN = e1 - 16
	m.G0 = aN
	if C == 0 {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e2 != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn12630(m, C)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = aN + 16
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bQ = e7 + 20
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aQ = bQ
	p = e9
	goto K
a5:
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	if bO == 0 {
		goto a6
	}
	N = bO
a7:
	if N == 0 {
		al = N
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[26]))
	if e4 != 0 {
		al = N
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(N+328)))
	m.StepsLeft = b - 1
	Fn5640(m, e5, C)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	e6 = Fn5522(m, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, e6, C)
	a = m.M
	b = m.StepsLeft
	goto d
a6:
	m.StepsLeft = b - 1
	aO = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	aP = 0
	if aO == aP {
		al = aP
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if bP == 0 {
		al = aP
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	N = e3
	goto a7
L:
	if h != 0 {
		bS = aQ
		goto T
	}
	fb = *(*int32)(unsafe.Add(a, uint32(p+16)))
	fc = *(*int32)(unsafe.Add(a, uint32(p+20)))
	am = base.B2i32(fb&(fc^-1) == 0)
	goto M
N:
	if am != 0 {
		bR = am
		goto R
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p+28)))
	an = fe
	goto O
P:
	m.StepsLeft = b - 1
	fg = Fn9968(m, an, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		q = ai
		r = an
		s = p
		t = h
		u = aj
		v = ak
		w = aL
		x = aM
		y = 5
		goto a
	}
	goto Q
S:
	m.G0 = d + 48
	m.StepsLeft = b
	return ai
U:
	fk = m.G1
	if fk == 2 {
		goto a8
	}
	aR = p
a9:
	fr = m.G1
	if fr == 2 {
		goto ba
	}
	bT = 0
bb:
	fy = m.G1
	if fy == 0 {
		goto bc
	}
	aS = aR
bd:
	fA = m.G1
	bV = 0
	if base.B2i32(fA == bV)|base.B2i32(bT == bV) != 0 {
		goto be
	}
bf:
	fC = m.G1
	if fC == 0 {
		goto bg
	}
bh:
	fN = m.G1
	if fN == 1 {
		q = ai
		r = bS
		s = p
		t = h
		u = aj
		v = ak
		w = aL
		x = aM
		y = 6
		goto a
	}
	goto V
a8:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aR = fq
	goto a9
bi:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + bX
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aS
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + bX
	goto bh
ba:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bT = fx
	goto bb
bc:
	bU = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	*(*int32)(unsafe.Add(a, uint32(bU+16))) = aj
	fz = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	aS = fz
	goto bd
be:
	bW = 1
	m.StepsLeft = b - 1
	Fn12299(m, aS, bW)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == bW {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9177(m *base.Module, l0 int32) int32 {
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
	ay = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	br = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bs = Fn10719(m, br)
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
	az = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	bv = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	aA = Fn10743(m, bv)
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
	by = Fn9892(m, K)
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
	ae = 4338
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
	bT = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	af = bT
	goto ay
az:
	m.StepsLeft = b - 1
	bV = Fn4813(m, O, ab, ac, ad, ae, af)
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
	Fn9456(m, c)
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
	aQ = base.B2i32(x == 19472892)
	if x == 19472892 {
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
	Fn5019(m, S, 19472892)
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
	Fn9128(m, c, 4341, c)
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
	if V == 19472892 {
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
	Fn5019(m, C, 19472892)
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
	Fn9382(m, W)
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
	Fn5120(m, c)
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
	Fn5020(m, c, 16796565)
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
	Fn5020(m, c, 16796565)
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
func Fn9181(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b - 1
	aE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aE
	bB = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bC = Fn10719(m, bB)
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
	m.StepsLeft = b - 1
	aF = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aF
	bF = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aG = Fn10743(m, bF)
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
	bI = Fn9892(m, P)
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
	ai = 4338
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
	b3 = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	aj = b3
	goto at
au:
	m.StepsLeft = b - 1
	b5 = Fn4813(m, S, af, ag, ah, ai, aj)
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
	Fn9456(m, c)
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
	aY = base.B2i32(C == 19472892)
	if C == 19472892 {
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
	Fn5019(m, X, 19472892)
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
	Fn9128(m, c, 4348, c)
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
	if Z == 19472892 {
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
	Fn5019(m, F, 19472892)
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
	Fn9382(m, aa)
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
	Fn5120(m, c)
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
	Fn5020(m, c, 16796565)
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
	Fn5020(m, c, 16796565)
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
func Fn9243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[66]))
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
	U = *(*int32)(unsafe.Add(a, _consts[67]))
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
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	n = g + l0&524287*20
	z = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if z == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if uint32(aq) < 10 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[67]))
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
	aA = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn9323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, be, bf, bg, bh, bi, b, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, f, k, v, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, bD int32
	var bE, bF, bG, bH, bI, bJ, aB, bK, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var w, x, aK, G, H, I, J, K, L, aL, aM, h, N, g, O, l int32
	var n, P, bL, bM, y, bN, bO, bP, bQ, bR, o, p, Q, bS, aN, aO int32
	var bT, aP, bU, R, S, z, i, bV, aQ, aR, aS, bW, bX, bY, bZ, A int32
	var j, B, q, b0, aT, b1, b2, r, b3, aU, aV, b4, C, aW, aX, aY int32
	var aZ, s, t, u, D, b5, a0, a1, a2, T, b6, U, V, W, X, Y int32
	var b7, a3, a4, Z, a5, a6, a7, a8, b8, a9, E, aa, ab, ac, ad, ae int32
	var b9, af, ag, ah, F, ai, aj, ca, ba, bb, bc, bd, cb, cc, cd, ce int32
	var cf, cg, c, ch, ci, cj int32
	d = 0
	be = m.G1
	if be == 2 {
		goto e
	}
	f = l0
	k = l1
	v = l2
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
f:
	bD = m.G1
	if bD == 2 {
		goto g
	}
	aB = d
h:
	bK = m.G1
	if bK == 0 {
		goto i
	}
	aH = an
	aI = ap
	aJ = aq
	w = at
	x = au
	aK = av
	G = aw
	H = ax
	I = ay
	J = az
	K = aA
j:
	L = ak
	aL = al
	aM = am
	h = aH
	N = ao
	g = aI
	O = aJ
	l = ar
	n = as
	P = aK
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bL = m.G1
	if bL == 0 {
		goto l
	}
	p = aL
	Q = aM
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	R = L
	S = Q
	z = N
	i = O
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	A = R
	j = z
	B = l
	q = n
q:
	b0 = m.G1
	aT = 0
	if base.B2i32(b0 == aT)|base.B2i32(aB == aT) != 0 {
		goto r
	}
	r = B
s:
	b3 = m.G1
	if b3 != 0 {
		goto t
	}
	aU = -2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	b4 = base.B2i32(aV != q&255)
	if aV != q&255 {
		E = aU
		aa = j
		ab = g
		ac = i
		ad = r
		ae = b4
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = base.B2i32(C != j)
	if C != j {
		E = aU
		aa = aW
		ab = g
		ac = i
		ad = r
		ae = C
		goto b
	}
	aX = aW
	aY = C
	aZ = base.B2i32(r == 0)
u:
	s = aX
	t = r
	u = aY
	D = aZ
c:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	U = D
	V = s
	W = i
	X = t
	Y = u
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	a3 = U
	a4 = V
	Z = g
	a5 = W
	a6 = X
	a7 = Y
y:
	if Z != 0 {
		goto z
	}
	a8 = p
A:
	b8 = m.G1
	if b8 != 0 {
		goto B
	}
	a9 = a8
C:
	E = a9
	aa = a4
	ab = Z
	ac = a5
	ad = a6
	ae = a7
b:
	b9 = m.G1
	if b9 == 0 {
		goto D
	}
	af = E
	ag = aa
	ah = ab
	F = ac
	ai = ad
	aj = ae
d:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 80
	bi = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	br = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bj
	k = bC
	v = bk
	ak = bl
	al = bm
	am = bn
	an = bo
	ao = bq
	ap = bp
	aq = br
	ar = bt
	as = bs
	at = bu
	au = bv
	av = bw
	aw = bx
	ax = by
	ay = bz
	az = bA
	aA = bB
	goto f
F:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 80
	m.StepsLeft = e
	return 0
g:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aB = bJ
	goto h
i:
	aC = f + 20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = -1
	aF = f + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aH = int32(int64(aE<<(uint(aG)%32))^int64(aE)) & k
	aI = aD
	aJ = aG
	w = f + 16
	x = f + 3
	aK = k
	G = aF
	H = f + 2
	I = f + 8
	J = aC
	K = aD
	goto j
l:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(int64(g) + int64(int32(12)<<(uint(bM)%32)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch bN {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y+h<<2)))
	o = bR
a:
	p = o
	Q = base.B2i32(uint32(o) < 2)
	goto m
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(y+h<<2)))
	o = bQ
	goto a
H:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(y+h<<1))))
	o = bP
	goto a
G:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(y+h))))
	o = bO
	goto a
n:
	if Q != 0 {
		U = L
		V = N
		W = O
		X = l
		Y = n
		goto w
	}
	aN = 12
	aO = K + p*aN
	bT = *(*int32)(unsafe.Add(a, uint32(aO-24)))
	aP = f + aN
	bU = *(*int32)(unsafe.Add(a, uint32(aP)))
	R = aO
	S = bU
	z = base.B2i32(bT == k)
	i = aP
	goto o
p:
	aQ = 0
	if z == aQ {
		s = z
		t = l
		u = n
		D = aQ
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R-20)))
	aS = base.B2i32(aR != v)
	if aS == 0 {
		s = aS
		t = l
		u = n
		D = 1
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	A = aR
	j = bZ
	B = bY
	q = bW
	goto q
r:
	m.StepsLeft = e - 1
	b1 = m.T0[B].(func(*base.Module, int32, int32) int32)(m, v, A)
	a = m.M
	e = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto F
	}
	r = b1
	goto s
t:
	aX = j
	aY = q
	aZ = A
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if S != a0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	a2 = base.B2i32(g != a1)
	T = (a2 | D) & 1
	if T != 0 {
		a3 = T
		a4 = s
		Z = a2
		a5 = a0
		a6 = t
		a7 = u
		goto y
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	af = T
	ag = s
	ah = a1
	F = b6
	ai = t
	aj = u
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if p != 0 {
		af = U
		ag = V
		ah = g
		F = W
		ai = X
		aj = Y
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	a8 = -2
	goto A
B:
	a9 = a3
	goto C
D:
	m.StepsLeft = e
	return E
E:
	ba = int32(uint32(P) >> 11)
	bb = ba + h*5 + 1
	bc = -1
	bd = int32(int64(bc<<(uint(F)%32)) ^ int64(bc))
	L = af
	aL = bd
	aM = bb
	h = bb & bd
	N = ag
	g = ah
	O = F
	l = ai
	n = aj
	P = ba
	goto k
}
func Fn9593(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bK, bL, bM, bN, bO, i, bP, bQ, bR, bS, bT, bU, bV, bW, c int32
	var aQ, aj, ak, G, H, I, w, bX, bY, bZ, b0, b1, b2, b3, f, b4 int32
	var al, aR, aS, b5, b6, am, an, J, b7, aT, ao, b8, aU, ap, b9, ca int32
	var cb, cc, cd, aV, ce, cf, aW, aX, cg, ch, ci, cj, ck, cl, cm, aY int32
	var cn, co, K, cp, aq, aZ, cq, cr, ar, as, L, cs, a0, ct, cu, at int32
	var cv, a1, cw, cx, a2, N, cy, cz, cA, cB, cC, cD, cE, a3, cF, cG int32
	var cH, au, cI, O, cJ, cK, a4, a5, P, Q, cL, a6, cM, cN, a7, cO int32
	var a8, R, cP, a9, ba, cQ, cR, S, av, bb, cS, bc, cT, T, d, x int32
	var g, z, e, cU, U, cV, bd, be, V, W, cW, bf, cX, cY, cZ, bg int32
	var X, c0, bh, bi, c1, c2, aw, c3, c4, c5, bj, Y, Z, aa, c6, c7 int32
	var c8, ax, c9, da, bk, bl, ab, bm, bn, db, bo, dc, bp, bq, br, ay int32
	var az, aA, bs, dd, aB, de, ac, df, ad, dg, bt, ae, dh, aC, A, bu int32
	var bv, bw, bx, aD, by, bz, bA, aE, bB, bC, di, B, aF, dj, aG, j int32
	var dk, dl, dm, dn, do, dp, aH, dq, dr, ds, af, aI, aJ, dt, du, dv int32
	var dw, dx, dy, dz, dA, bD, dB, dC, bE, dD, dE, dF, dG, dH, dI, dJ int32
	var aK, dK, dL, dM, bF, dN, aL, dO, y, C, D, bG, k, aM, dP, bH int32
	var aN, dQ, dR, dS, E, dT, dU, ag, dV, dW, dX, ah, dY, dZ, ai, aO int32
	var d0, bI, d1, d2, aP, d3, bJ, F, d4, l, n, o, p, q, r, s int32
	var t, u, d5, d6, d7, d8, d9, ea, v, eb, ec, ed int32
	h = 0
	bK = m.G1
	if bK == 2 {
		goto k
	}
	c = l0
	aQ = h
	aj = h
	ak = h
	G = h
	H = h
	I = h
	w = h
l:
	bX = m.G1
	if bX == 2 {
		goto m
	}
	f = h
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	J = aQ
p:
	b7 = m.G1
	if J != 0 {
		goto q
	}
	aT = 1
r:
	ao = 0
	b8 = m.G1
	if base.B2i32(b8 == ao)|base.B2i32(f == ao) != 0 {
		goto s
	}
	aU = ao
t:
	if aU != 0 {
		goto u
	}
	O = J
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	P = aj
	Q = ak
x:
	cL = m.G1
	if Q != 0 {
		goto y
	}
	a6 = 1
z:
	if a6 != 0 {
		goto A
	}
	R = P
B:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	T = O
	d = R
	x = Q
	g = G
	z = H
	e = I
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	U = T
F:
	cV = m.G1
	if cV == 0 {
		goto G
	}
	V = U
	W = z
H:
	cW = m.G1
	if W != 0 {
		goto I
	}
	bf = 1
J:
	if bf != 0 {
		goto K
	}
	X = V
L:
	c0 = m.G1
	if c0 == 0 {
		goto M
	}
	Y = X
	Z = x
	aa = W
N:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	ax = Y
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
	bl = Z
R:
	ab = ax
	bm = bl
	bn = aa
S:
	db = m.G1
	if db == 0 {
		goto T
	}
	bp = c
	bq = w
U:
	br = bp
	ay = ab
	az = bm
	aA = bn
	bs = bq
V:
	dd = m.G1
	if dd == 0 {
		goto W
	}
	aG = br
	j = bs
X:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	aL = aG
Z:
	dO = m.G1
	if dO == 0 {
		goto aa
	}
	y = aL
	C = az
	D = aA
ab:
	bG = ay
	k = d
	aM = g
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	aN = bG
ae:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	E = aN
ag:
	dT = m.G1
	if dT == 0 {
		goto ah
	}
	ag = aM
ai:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	ah = ag
ak:
	dY = m.G1
	if dY == 0 {
		goto al
	}
	ai = E
	aO = k
am:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	aP = ai
ao:
	d3 = m.G1
	if aP != 0 {
		goto ap
	}
	bJ = 1
aq:
	if bJ == 0 {
		bG = aP
		k = aO
		aM = ah
		goto ac
	}
	F = j
b:
	d4 = m.G1
	if d4 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bP
	aQ = bW
	aj = bQ
	ak = bR
	G = bT
	H = bS
	I = bU
	w = bV
	goto l
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = u
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = t
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 32
	m.StepsLeft = b
	return 0
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	f = b3
	goto n
o:
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	if al != 0 {
		an = al
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[69]))
	if aR < 0 {
		an = al
		goto g
	}
	aS = aR & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[56]))
	if aS < b5 {
		goto as
	}
	am = 0
at:
	*(*int32)(unsafe.Add(a, _consts[68])) = am
	an = am
g:
	J = an
	goto p
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(aS<<4)+uint32(_consts[57])))
	am = b6
	goto at
q:
	aT = b7
	goto r
s:
	aU = aT
	goto t
u:
	ap = 0
	b9 = m.G1
	if b9 == 2 {
		goto au
	}
	aW = ap
	aX = ap
av:
	cg = m.G1
	if cg == 2 {
		goto aw
	}
	aY = ap
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	K = aX
az:
	cp = m.G1
	if cp == 0 {
		goto aA
	}
	as = aW
	L = K
aB:
	cs = m.G1
	a0 = 0
	if base.B2i32(cs == a0)|base.B2i32(aY == a0) != 0 {
		goto aC
	}
	at = as
aD:
	cv = m.G1
	if cv == 0 {
		goto aE
	}
	a2 = L
aF:
	N = a2
e:
	cy = m.G1
	if cy == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		l = c
		n = J
		o = aj
		p = ak
		q = G
		r = H
		s = I
		t = w
		u = 0
		goto a
	}
	O = au
	goto v
au:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aV)))
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = cf
	aX = ce
	goto av
aH:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = L
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = as
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	au = 0
	goto f
aw:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aY = cm
	goto ax
ay:
	co = *(*int32)(unsafe.Add(a, _consts[70]))
	K = co
	goto az
aA:
	if K != 0 {
		N = K
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	if !(0 <= aq) {
		as = aq
		L = 0
		goto aB
	}
	aZ = aq & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[56]))
	if aZ < cq {
		goto aI
	}
	ar = 0
aJ:
	*(*int32)(unsafe.Add(a, _consts[70])) = ar
	au = ar
	goto f
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(aZ<<4)+uint32(_consts[57])))
	ar = cr
	goto aJ
aC:
	m.StepsLeft = b - 1
	ct = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aH
	}
	at = ct
	goto aD
aE:
	if at < 0 {
		N = L
		goto e
	}
	a1 = at & 16777215
	cw = *(*int32)(unsafe.Add(a, _consts[56]))
	if cw <= a1 {
		N = 0
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a1<<4)+uint32(_consts[57])))
	a2 = cx
	goto aF
aG:
	au = N
	goto f
w:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 127
	a5 = int32(uint32(cK)>>22) & a4
	P = a5
	Q = base.B2i32(a5 != a4)
	goto x
y:
	a6 = cL
	goto z
A:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 1) != 0 {
		goto aK
	}
	a8 = P
aL:
	R = a8
	goto B
aK:
	m.StepsLeft = b - 1
	cN = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cO = m.G1
	if cO == a7 {
		l = c
		n = O
		o = P
		p = Q
		q = G
		r = H
		s = I
		t = w
		u = a7
		goto a
	}
	a8 = cN
	goto aL
C:
	a9 = 0
	if R < a9 {
		S = a9
		goto h
	}
	ba = R & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[56]))
	if cQ <= ba {
		S = 0
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[57])))
	S = cR
h:
	av = c + 16
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&8192 != 0 {
		goto aM
	}
	bc = av
aN:
	cT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = base.B2i32(O == S)
	d = bc
	x = av
	g = cT
	z = bb
	e = S
	goto D
aM:
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	bc = cS
	goto aN
E:
	if T != 0 {
		br = c
		ay = T
		az = x
		aA = z
		bs = w
		goto V
	}
	U = z & 3145728
	goto F
G:
	if U != 0 {
		ab = U
		bm = x
		bn = z
		goto S
	}
	bd = 127
	be = int32(uint32(z)>>22) & bd
	V = be
	W = base.B2i32(be != bd)
	goto H
I:
	bf = cW
	goto J
K:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 2) != 0 {
		goto aO
	}
	bg = V
aP:
	X = bg
	goto L
aO:
	m.StepsLeft = b - 1
	cY = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		l = c
		n = V
		o = d
		p = x
		q = g
		r = W
		s = e
		t = w
		u = 2
		goto a
	}
	bg = cY
	goto aP
M:
	bh = 0
	if X < bh {
		aw = bh
		goto i
	}
	bi = X & 16777215
	c1 = *(*int32)(unsafe.Add(a, _consts[56]))
	if c1 <= bi {
		aw = 0
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[57])))
	aw = c2
i:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c4&32 != 0 {
		goto aQ
	}
	bj = x
aR:
	Y = aw
	Z = bj
	aa = c3
	goto N
aQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = c5
	goto aR
O:
	m.StepsLeft = b - 1
	c7 = Fn9431(m, Z, aa, Y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = c
		n = Y
		o = d
		p = Z
		q = g
		r = aa
		s = e
		t = w
		u = 3
		goto a
	}
	ax = c7
	goto P
Q:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = da&-3145729 | ax
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	bl = bk
	goto R
T:
	bo = 0
	dc = base.B2i32(ab != 1048576)
	if ab != 1048576 {
		F = bo
		goto b
	}
	bp = dc
	bq = bo
	goto U
W:
	aB = 0
	if d&3 == aB {
		A = d
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if de == 0 {
		goto aS
	}
	ac = d + 1
	if ac&3 == 0 {
		A = ac
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if df == 0 {
		B = ac
		goto d
	}
	ad = d + 2
	if ad&3 == 0 {
		A = ad
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dg == 0 {
		B = ad
		goto d
	}
	bt = 3
	ae = d + bt
	if ae&bt == 0 {
		A = ae
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dh == 0 {
		B = ae
		goto d
	}
	aC = d + 4
	if aC&3 != 0 {
		B = aC
		goto d
	}
	A = aC
c:
	bu = A - 5
	bv = A - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 4
	bx = bu + bw
	aD = bv + bw
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	bz = -2139062144
	if (16843008-by|by)&bz == bz {
		bu = bx
		bv = aD
		goto aT
	}
	bA = bx
	aE = aD
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 1
	bC = bA + bB
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if di != 0 {
		bA = bC
		aE = aE + bB
		goto aU
	}
	B = bC
d:
	aF = B - d
aV:
	dj = base.B2i32(aF != g)
	if aF != g {
		F = aB
		goto b
	}
	aG = dj
	j = aB
	goto X
aS:
	aF = 0
	goto aV
Y:
	dl = m.G1
	if dl == 2 {
		goto aW
	}
	af = d
	aI = g
	aJ = e
aX:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aY
	}
	bD = 0
aZ:
	if base.B2i32(dt == 0)|base.B2i32(bD == 0) != 0 {
		goto a0
	}
	bE = af
a1:
	dD = m.G1
	if dD == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dN = m.G1
	if dN == 1 {
		l = aG
		n = ay
		o = d
		p = az
		q = g
		r = aA
		s = e
		t = j
		u = 4
		goto a
	}
	aL = bF
	goto Z
aW:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	dr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	af = dq
	aI = dr
	aJ = ds
	goto aX
a3:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = af
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	bF = 0
	goto j
aY:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bD = dA
	goto aZ
a0:
	m.StepsLeft = b - 1
	dB = Fn9877(m, af, aI, aJ, 1025)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto a3
	}
	bE = dB
	goto a1
a2:
	bF = base.B2i32(bE != -1)
	goto j
aa:
	if aL == 0 {
		F = j
		goto b
	}
	y = d + g
	C = e + 48
	D = e + 20
	goto ab
ad:
	bH = base.B2i32(uint32(k) < uint32(y))
	if bH != 0 {
		aN = bH
		goto ae
	}
	m.StepsLeft = b
	return 1
af:
	m.StepsLeft = b - 1
	dR = Fn4548(m, k, y, e)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		l = y
		n = aN
		o = k
		p = C
		q = aM
		r = D
		s = e
		t = j
		u = 5
		goto a
	}
	E = dR
	goto ag
ah:
	if E <= 0 {
		F = j
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = dU
	goto ai
aj:
	m.StepsLeft = b - 1
	dW = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, k, y, e)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		l = y
		n = E
		o = k
		p = C
		q = ag
		r = D
		s = e
		t = j
		u = 6
		goto a
	}
	ah = dW
	goto ak
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	ai = dZ
	aO = E + k
	goto am
an:
	bI = 7
	m.StepsLeft = b - 1
	d1 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ah, bI, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		l = y
		n = ai
		o = aO
		p = C
		q = ah
		r = D
		s = e
		t = j
		u = bI
		goto a
	}
	aP = d1
	goto ao
ap:
	bJ = d3
	goto aq
ar:
	m.StepsLeft = b
	return F
}
func Fn9842(m *base.Module, l0 int32) int32 {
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
	cD = *(*int32)(unsafe.Add(a, _consts[44]))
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
	cF = Fn5542(m, Y, 8, Z)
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
	a3 = 19360416
aA:
	ab = k + 16
	ac = a3
	goto al
az:
	a3 = 19360304
	goto aA
am:
	m.StepsLeft = b - 1
	cL = Fn9306(m, ab, ac, f)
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
	cR = *(*int32)(unsafe.Add(a, _consts[6]))
	at = cR
	goto au
av:
	m.StepsLeft = b - 1
	Fn4979(m, at, 16967654, 0)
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
		P = 20116836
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
	bg = 20118364
aI:
	P = bg
	goto b
aG:
	P = 20116832
	goto b
aF:
	P = 20116828
	goto b
aH:
	bg = 20116764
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
	ah = Fn7517(m, ag)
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
	Fn4982(m, h, 2)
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
	dA = *(*int32)(unsafe.Add(a, _consts[19]))
	aC = dA
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4979(m, aC, 16797232, 0)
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
	bC = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bC
	dU = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dV = Fn10719(m, dU)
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
	d0 = Fn3937(m, n, i)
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
	dY = Fn3937(m, n, i)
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
	d4 = Fn10973(m, bI, j)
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
	d7 = Fn5940(m, l, ao)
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
	eb = Fn5930(m, l, o, ap)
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
	eg = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn4979(m, aP, 16966143, aO)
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
func Fn9861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bZ = Fn9842(m, h)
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
	cp = Fn5542(m, X, 8, 40)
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
	c0 = Fn5542(m, ac, 8, ad)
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
	a5 = 19360416
aR:
	af = i + 16
	ag = a5
	goto aC
aQ:
	a5 = 19360304
	goto aR
aD:
	m.StepsLeft = b - 1
	c6 = Fn9306(m, af, ag, f)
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
	dc = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = dc
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4979(m, aD, 16967654, 0)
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
	dw = Fn9827(m, h, ai, av)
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
	dE = Fn5930(m, o, Q, ak)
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
	dI = *(*int32)(unsafe.Add(a, _consts[19]))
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
		S = 20116836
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
	bs = 20118364
a3:
	S = bs
	goto c
a1:
	S = 20116832
	goto c
a0:
	S = 20116828
	goto c
a2:
	bs = 20116764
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
	Fn4979(m, aN, 16966532, n)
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
func Fn10201(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = 19481040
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
	Fn5019(m, R, v)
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
	Fn5020(m, p, ak)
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
	a0 = base.B2i32(B == 19477184)
	if B == 19477184 {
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
	Fn5019(m, f, 19477184)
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
	if aa == 19477184 {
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
	Fn5019(m, C, 19477184)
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
	cu = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = cu
	goto G
H:
	m.StepsLeft = b - 1
	Fn4979(m, ab, 16832872, 0)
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
	Fn5020(m, ac, 16832843)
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
	cC = *(*int32)(unsafe.Add(a, _consts[72]))
	ad = cC
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, ad, 16832950, 0)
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
	cH = *(*int32)(unsafe.Add(a, _consts[72]))
	af = cH
	goto V
W:
	m.StepsLeft = b - 1
	Fn4979(m, af, 16832910, 0)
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
	Fn5020(m, ag, 16832843)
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
	cP = *(*int32)(unsafe.Add(a, _consts[72]))
	aG = cP
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4979(m, aG, 16832990, 0)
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
func Fn10262(m *base.Module, l0 int32) int32 {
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
	bD = Fn7564(m, h, 5, 16861676, 3377)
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
	cc = Fn4504(m, v)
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
	cf = *(*int32)(unsafe.Add(a, _consts[56]))
	if cf <= av {
		H = 0
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av<<4)+uint32(_consts[57])))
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
	J = 16938064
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
	cy = Fn10271(m, x)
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
func Fn10394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, _consts[25]))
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
	aM = *(*int32)(unsafe.Add(a, _consts[25]))
	if aM != 0 {
		R = aM
		goto i
	}
	m.StepsLeft = b - 1
	aN = Fn11031(m)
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
	aU = *(*int32)(unsafe.Add(a, _consts[25]))
	if aU != 0 {
		ak = aU
		goto j
	}
	m.StepsLeft = b - 1
	aV = Fn11031(m)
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
	Fn11375(m, al, T, am, am, Q)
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
	cx = *(*int32)(unsafe.Add(a, _consts[73]))
	F = cx
	A = d + 12
	goto B
C:
	m.StepsLeft = b - 1
	cz = Fn9322(m, F, D, A)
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
	cF = Fn9322(m, W, x, G)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9990(m, j, a1)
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
	Fn9972(m, j+40)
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
	dg = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	ax = df
	ay = dg
	goto aK
aL:
	m.StepsLeft = b - 1
	di = Fn9412(m, ax, ae, aw, ay)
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
	dy = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(C)+8)) = uint16(dy)
	dX = *(*int64)(unsafe.Add(a, _consts[75]))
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
	Fn9453(m, c, l)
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
	Fn10498(m, c)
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
	dH = Fn7161(m, c)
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
	Fn10393(m, L, aB, ag)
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
func Fn10439(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, du, dv, dw, dx, dy, v, dz, dA, dB, dC, dD, dE, dF, dG, d int32
	var bM, N, O, P, w, x, t, dH, dI, dJ, dK, dL, dM, dN, c, dO int32
	var D, dP, dQ, bN, bO, A, a4, B, dR, Q, bP, a5, a6, a7, dS, bQ int32
	var dT, dU, bR, R, dV, bS, dW, S, bT, a8, E, dX, F, dY, dZ, d0 int32
	var d1, d2, T, d3, d4, d5, d6, d7, bU, bV, bW, a9, ao, d8, d9, ea int32
	var eb, ec, ed, ee, ap, ef, eg, bX, eh, ei, U, aq, ar, ej, bY, ek int32
	var bZ, el, em, ba, en, as, eo, b0, at, ep, eq, b1, er, V, es, b2 int32
	var b3, bb, bc, et, eu, ev, b4, ew, b5, ex, bd, be, bf, bg, ey, ez int32
	var eA, eB, eC, eD, W, eE, eF, eG, b6, b7, eH, e, eI, b8, eJ, au int32
	var q, eK, b9, ca, cb, r, f, cc, s, cd, ce, eL, eM, eN, cf, cg int32
	var eO, bh, X, C, eP, eQ, Y, eR, av, eS, eT, eU, eV, eW, aw, eX int32
	var eY, eZ, e0, ax, bi, bj, bk, e1, e2, e3, e4, e5, e6, e7, bl, e8 int32
	var e9, ay, fa, ch, ci, fb, fc, Z, fd, fe, ff, fg, bm, bn, bo, fh int32
	var fi, cj, fj, ck, fk, cl, cm, cn, co, cp, fl, fm, fn, fo, fp, fq int32
	var az, fr, fs, ft, cq, fu, bp, fv, aA, y, fw, aB, fx, fy, fz, fA int32
	var fB, aC, fC, fD, fE, fF, G, bq, br, cr, fG, fH, fI, fJ, fK, fL int32
	var fM, aa, fN, fO, cs, ab, fP, ct, fQ, fR, aD, fS, fT, aE, H, fU int32
	var aF, fV, cu, fW, bs, fX, fY, fZ, bt, f0, cv, f1, f2, f3, cw, f4 int32
	var f5, cx, bu, f6, f7, bv, f8, aG, aH, aI, f9, ga, gb, gc, gd, ge int32
	var aJ, gf, gg, gh, cy, gi, aK, gj, cz, gk, gl, gm, gn, gp, cA, gq int32
	var gr, aL, cB, gs, gt, gu, gv, gw, gx, gy, cC, gz, gA, cD, ac, gB int32
	var gC, bw, cE, gD, bx, cF, by, gE, cG, gF, gG, bz, gH, gI, gJ, gK int32
	var gL, gM, gN, cH, gO, gP, gQ, cI, gR, I, gS, gT, aM, gU, aN, gV int32
	var gW, gX, gY, gZ, aO, g0, g1, g2, g3, J, bA, bB, cJ, g4, g5, g6 int32
	var g7, g8, g9, ha, ad, hb, hc, cK, ae, hd, cL, he, hf, aP, hg, hh int32
	var aQ, K, hi, aR, hj, cM, hk, bC, hl, hm, hn, bD, ho, cN, hp, hq int32
	var hr, cO, hs, ht, cP, bE, hu, hv, bF, hw, aS, aT, aU, hx, hy, hz int32
	var hA, hB, hC, aV, hD, hE, hF, cQ, hG, aW, hH, cR, hI, hJ, hK, hL int32
	var hM, cS, hN, hO, aX, cT, hP, hQ, hR, hS, hT, hU, hV, cU, hW, hX int32
	var cV, af, hY, hZ, bG, cW, h0, bH, cX, bI, h1, cY, h2, h3, bJ, h4 int32
	var h5, h6, h7, h8, h9, ia, cZ, ib, ic, id, c0, ie, aY, ig, c1, ih int32
	var ii, ij, ik, il, c2, im, in, aZ, c3, io, ip, iq, ir, is, it, iu int32
	var c4, iv, iw, a0, a1, ix, c5, iy, iz, c6, iA, iB, iC, iD, iE, iF int32
	var iG, c7, iH, iI, iJ, c8, iK, c9, bK, ag, a2, iL, iM, iN, iO, da int32
	var a3, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, iP, L, ah, ai int32
	var aj, ak, al, am, an, iQ, iR, iS, dm, dn, do, dp, dq, dr, ds, dt int32
	var iT, iU, bL, iV, iW, iX, g, h, i, j, k, l, n, o, p, iY int32
	var iZ, i0, i1, i2, i3, z, i4, i5, i6 int32
	_ = iM
	u = 0
	du = m.G1
	if du == 2 {
		goto r
	}
	d = l0
	bM = u
	N = u
	O = u
	P = u
	w = u
	x = u
	t = u
s:
	dH = m.G1
	if dH == 2 {
		goto t
	}
	c = u
u:
	dO = m.G1
	if dO != 0 {
		goto v
	}
	D = base.B2i32(d == 0)
w:
	dP = m.G1
	if dP == 0 {
		goto x
	}
	A = D
	a4 = N
	B = O
y:
	dR = m.G1
	if dR == 0 {
		goto z
	}
	a6 = a4
	a7 = P
A:
	dS = m.G1
	bQ = 0
	if base.B2i32(dS == bQ)|base.B2i32(c == bQ) != 0 {
		goto B
	}
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	bR = a6
	R = a7
E:
	dV = m.G1
	if dV == 0 {
		goto F
	}
	a8 = d
	E = bR
G:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	e = w
I:
	eI = m.G1
	if eI == 0 {
		goto J
	}
	au = a8
	q = x
K:
	eK = m.G1
	if eK == 0 {
		goto L
	}
	ca = au
	cb = E
	r = t
M:
	f = ca
	cc = A
	s = cb
	cd = B
	ce = R
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto O
	}
	bh = cc
	X = cd
	C = ce
P:
	eP = m.G1
	if eP == 0 {
		goto Q
	}
	Y = bh
R:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 2) != 0 {
		goto S
	}
	bp = X
T:
	fv = m.G1
	if fv == 0 {
		bK = Y
		ag = bp
		a2 = C
		goto U
	}
	aA = Y
	y = bp
V:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(c == 3) != 0 {
		goto W
	}
	aK = aA
X:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(c == 4) != 0 {
		goto Y
	}
	I = C
Z:
	gS = m.G1
	if gS == 0 {
		goto aa
	}
	aM = aK
ab:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 5) != 0 {
		goto ac
	}
	aW = aM
ad:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(c == 6) != 0 {
		goto ae
	}
	aY = aW
af:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(c == 7) != 0 {
		goto ag
	}
	c9 = y
ah:
	bK = aY
	ag = c9
	a2 = I
U:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(c == 8) != 0 {
		goto ai
	}
aj:
	iO = m.G1
	if iO == 0 {
		goto ak
	}
	dd = f
	de = bK
	df = s
al:
	dg = dd
	dh = de
	di = df
	dj = ag
	dk = a2
	dl = r
am:
	iP = m.G1
	if iP == 0 {
		goto an
	}
	L = dg
	ah = dh
	ai = di
	aj = dj
	ak = dk
	al = e
	am = q
	an = dl
d:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 9) != 0 {
		goto ao
	}
ap:
	iS = m.G1
	if iS == 0 {
		goto aq
	}
	dm = L
	dn = ah
	do = ai
	dp = aj
	dq = ak
	dr = al
	ds = am
	dt = an
ar:
	iT = m.G1
	if iT == 0 {
		goto as
	}
	bL = dm
at:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(c == 10) != 0 {
		goto au
	}
av:
	iX = m.G1
	if iX == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 32
	dy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = dz
	bM = dG
	N = dA
	O = dB
	P = dC
	w = dD
	x = dE
	t = dF
	goto s
a:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = p
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = o
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 32
	m.StepsLeft = b
	return 0
t:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	c = dN
	goto u
v:
	D = bM
	goto w
x:
	if D != 0 {
		L = d
		ah = D
		ai = N
		aj = O
		ak = P
		al = w
		am = x
		an = t
		goto d
	}
	if d&3 != 0 {
		L = d
		ah = D
		ai = N
		aj = O
		ak = P
		al = w
		am = x
		an = t
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if dQ&31 != 12 {
		L = d
		ah = D
		ai = N
		aj = O
		ak = P
		al = w
		am = x
		an = t
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bO = bN & -2
	A = bO
	a4 = bO
	B = bN
	goto y
z:
	Q = a4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = base.B2i32(Q == 19479664)
	if Q == 19479664 {
		bR = Q
		R = bP
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if a5 != 0 {
		Q = a5
		goto ax
	}
	a6 = a5
	a7 = bP
	goto A
B:
	m.StepsLeft = b - 1
	Fn5019(m, A, 19479664)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = d
		h = A
		i = a6
		j = B
		k = a7
		l = w
		n = x
		o = t
		p = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bS = d + 20
	if B&1 == 0 {
		goto ay
	}
	S = bS
az:
	bT = base.B2i32(S == 0)
	if S == 0 {
		dm = bT
		dn = A
		do = S
		dp = B
		dq = R
		dr = w
		ds = x
		dt = t
		goto ar
	}
	a8 = bT
	E = S
	goto G
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(bS)))
	S = dW
	goto az
H:
	F = 0
	dY = m.G1
	if dY == 2 {
		goto aA
	}
	bU = F
	bV = F
	bW = F
	a9 = F
	ao = F
aB:
	d8 = m.G1
	if d8 == 2 {
		goto aC
	}
	ap = F
aD:
	ef = m.G1
	if ef == 0 {
		goto aE
	}
	U = bU
	aq = bV
	ar = bW
aF:
	ej = m.G1
	if aq != 0 {
		goto aG
	}
	bY = 1
aH:
	if bY != 0 {
		goto aI
	}
	as = U
aJ:
	eo = m.G1
	if eo == 0 {
		goto aK
	}
	at = aq
aL:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(ap == 1) != 0 {
		goto aM
	}
	V = as
aN:
	es = m.G1
	if es == 0 {
		goto aO
	}
	bb = at
	bc = ao
aP:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(ap == 2) != 0 {
		goto aQ
	}
	b4 = a9
aR:
	ew = m.G1
	if ew == 0 {
		goto aS
	}
aT:
	b5 = V
aU:
	ex = m.G1
	if ex == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b7 = 1
	eH = m.G1
	if eH == b7 {
		g = a8
		h = A
		i = E
		j = B
		k = R
		l = w
		n = x
		o = t
		p = b7
		goto a
	}
	e = b6
	goto I
aA:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	d4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bU = d3
	bV = d7
	bW = d4
	a9 = d6
	ao = d5
	goto aB
e:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bg
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a9
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	b6 = 0
	goto f
aC:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ap = ee
	goto aD
aE:
	eg = m.G0
	bX = eg - 16
	m.G0 = bX
	eh = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	ei = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	U = eh
	aq = base.B2i32(ei == 0)
	ar = bX
	goto aF
aG:
	bY = ej
	goto aH
aI:
	ek = m.G1
	bZ = 0
	if base.B2i32(ek == bZ)|base.B2i32(ap == bZ) != 0 {
		goto aW
	}
	ba = U
aX:
	en = m.G1
	if en == 0 {
		b5 = ba
		goto aU
	}
	as = ba
	goto aJ
aW:
	m.StepsLeft = b - 1
	el = Fn5542(m, U, 8199, 24)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bd = U
		be = aq
		bf = ao
		bg = 0
		goto e
	}
	ba = el
	goto aX
aK:
	m.StepsLeft = b - 1
	b0 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b0
	at = b0
	goto aL
aM:
	m.StepsLeft = b - 1
	eq = Fn5541(m, at, as, 7, 24)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	er = m.G1
	if er == b1 {
		bd = as
		be = at
		bf = ao
		bg = b1
		goto e
	}
	V = eq
	goto aN
aO:
	b2 = V + 20
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = V + 12
	*(*int64)(unsafe.Add(a, uint32(b3))) = 0
	bb = b2
	bc = b3
	goto aP
aQ:
	m.StepsLeft = b - 1
	eu = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bd = V
		be = bb
		bf = bc
		bg = 2
		goto e
	}
	b4 = eu
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = b4
	goto aT
aV:
	m.G0 = ar + 16
	b6 = b5
	goto f
J:
	b8 = E + 60
	eJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	au = base.B2i32(eJ <= 0)
	q = b8
	goto K
L:
	if au != 0 {
		dg = au
		dh = A
		di = E
		dj = B
		dk = R
		dl = t
		goto am
	}
	b9 = 0
	ca = b9
	cb = b9
	r = E + 48
	goto M
O:
	eM = *(*int32)(unsafe.Add(a, uint32(r)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+f)))
	cf = *(*int32)(unsafe.Add(a, uint32(eN)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	bh = cg
	X = cf
	C = eO
	goto P
Q:
	if C != 0 {
		aA = bh
		y = X
		goto V
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = eQ
	goto R
S:
	av = 0
	eS = m.G1
	if eS == 2 {
		goto aY
	}
	ax = Y
	bi = av
	bj = av
	bk = av
aZ:
	e1 = m.G1
	if e1 == 2 {
		goto a0
	}
	bl = av
a1:
	e8 = m.G1
	if e8 == 0 {
		goto a2
	}
	ay = ax
a3:
	fa = m.G1
	ch = 0
	if base.B2i32(fa == ch)|base.B2i32(bl == ch) != 0 {
		goto a4
	}
a5:
	fc = m.G1
	if fc == 0 {
		goto a6
	}
	Z = ay
a7:
	fd = m.G1
	if fd == 0 {
		goto a8
	}
	bm = bi
	bn = bj
	bo = bk
a9:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bl == 1) != 0 {
		goto ba
	}
	ck = Z
bb:
	fk = m.G1
	if fk == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fu = m.G1
	if fu == 1 {
		g = f
		h = Y
		i = s
		j = X
		k = C
		l = e
		n = q
		o = r
		p = 2
		goto a
	}
	bp = cq
	goto T
aY:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = eX
	bi = e0
	bj = eY
	bk = eZ
	goto aZ
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cp
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cl
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cm
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cq = 0
	goto g
a0:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bl = e7
	goto a1
a2:
	if ax != 0 {
		Z = ax
		goto a7
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = e9
	goto a3
a4:
	ci = 0
	m.StepsLeft = b - 1
	Fn4979(m, ay, 16846331, ci)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		cl = ay
		cm = bi
		cn = bj
		co = bk
		cp = ci
		goto h
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ff = Fn12614(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fg = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	bm = ff
	bn = fg
	bo = fe
	goto a9
ba:
	m.StepsLeft = b - 1
	fi = Fn9412(m, bo, Z, bm, bn)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fj = m.G1
	if fj == cj {
		cl = Z
		cm = bm
		cn = bn
		co = bo
		cp = cj
		goto h
	}
	ck = fi
	goto bb
bc:
	cq = ck
	goto g
W:
	aB = 0
	fx = m.G1
	if fx == 2 {
		goto bd
	}
	G = aA
	bq = aB
	br = aB
	cr = aB
be:
	fG = m.G1
	if fG == 2 {
		goto bf
	}
	aa = aB
bg:
	fN = m.G1
	if fN == 0 {
		goto bh
	}
	ab = cr
bi:
	fP = m.G1
	ct = 0
	if base.B2i32(fP == ct)|base.B2i32(aa == ct) != 0 {
		goto bj
	}
	aD = br
bk:
	fS = m.G1
	if fS == 0 {
		goto bl
	}
	aE = bq
	H = aD
bm:
	fU = m.G1
	if fU == 0 {
		goto bn
	}
	aF = aE
bo:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(aa == 1) != 0 {
		goto bp
	}
bq:
	bs = aF
br:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aa == 2) != 0 {
		goto bs
	}
	bt = bs
bt:
	f0 = m.G1
	if bt != 0 {
		goto bu
	}
	cv = 1
bv:
	if cv != 0 {
		goto bw
	}
	bu = H
bx:
	f6 = m.G1
	if f6 == 0 {
		goto by
	}
bz:
	bv = bu
i:
	f8 = m.G1
	if f8 == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gi = m.G1
	if gi == 1 {
		g = f
		h = aA
		i = s
		j = y
		k = C
		l = e
		n = q
		o = r
		p = 3
		goto a
	}
	aK = cy
	goto X
bd:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 16
	fB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	fD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	G = fC
	bq = fF
	br = fD
	cr = fE
	goto be
b:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aI
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ab
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	cy = 0
	goto j
bf:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	aa = fM
	goto bg
bh:
	fO = m.G0
	cs = fO - 16
	m.G0 = cs
	ab = cs
	goto bi
bj:
	m.StepsLeft = b - 1
	fQ = Fn4530(m, G)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		aG = bq
		aH = br
		aI = 0
		goto b
	}
	aD = fQ
	goto bk
bl:
	if aD != 0 {
		bv = aD
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, _consts[25]))
	aE = fT
	H = 0
	goto bm
bn:
	if aE != 0 {
		bs = aE
		goto br
	}
	aF = ab + 12
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn11374(m, aF)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fW = m.G1
	if fW == cu {
		aG = aF
		aH = H
		aI = cu
		goto b
	}
	goto bq
bs:
	m.StepsLeft = b - 1
	fY = Fn4516(m, G)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		aG = bs
		aH = H
		aI = 2
		goto b
	}
	bt = fY
	goto bt
bu:
	cv = f0
	goto bv
bw:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(aa == 3) != 0 {
		goto bB
	}
	cw = G
bC:
	f4 = m.G1
	if f4 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	f5 = Fn4511(m, cw)
	a = m.M
	b = m.StepsLeft
	cx = f5
bE:
	bu = cx
	goto bx
bB:
	m.StepsLeft = b - 1
	f2 = Fn4521(m, G)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		aG = bt
		aH = H
		aI = 3
		goto b
	}
	cw = f2
	goto bC
bD:
	cx = H
	goto bE
by:
	f7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if f7 != 0 {
		bv = bu
		goto i
	}
	m.StepsLeft = b - 1
	Fn11378(m, ab+12)
	a = m.M
	b = m.StepsLeft
	goto bz
bA:
	m.G0 = ab + 16
	cy = bv
	goto j
Y:
	cz = 0
	gk = m.G1
	if gk == 2 {
		goto bF
	}
	aL = aK
	cB = cz
bG:
	gs = m.G1
	if gs == 2 {
		goto bH
	}
	cC = cz
bI:
	gz = m.G1
	if gz == 0 {
		goto bJ
	}
	ac = cB
bK:
	gB = m.G1
	if gB == 0 {
		goto bL
	}
	by = aL
bM:
	gE = m.G1
	cG = 0
	if base.B2i32(gE == cG)|base.B2i32(cC == cG) != 0 {
		goto bN
	}
bO:
	gG = m.G1
	if gG == 0 {
		goto bP
	}
	bz = by
k:
	gH = m.G1
	if gH == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gR = m.G1
	if gR == 1 {
		g = f
		h = aK
		i = s
		j = y
		k = C
		l = e
		n = q
		o = r
		p = 4
		goto a
	}
	I = cI
	goto Z
bF:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(cA)))
	gr = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aL = gq
	cB = gr
	goto bG
bR:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = by
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = ac
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	cI = 0
	goto l
bH:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cC = gy
	goto bI
bJ:
	gA = m.G0
	cD = gA - 16
	m.G0 = cD
	ac = cD
	goto bK
bL:
	if aL == 0 {
		goto bS
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aL+68)))
	bw = gC & 16777215
	cE = base.B2i32(255 < uint32(bw))
	if cE == 0 {
		goto bT
	}
	cF = cE
bU:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw
	by = cF
	goto bM
bS:
	bz = 2
	goto k
bT:
	gD = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	bx = Fn3937(m, gD, bw)
	a = m.M
	b = m.StepsLeft
	if bx != 2 {
		bz = bx
		goto k
	}
	cF = bx
	goto bU
bN:
	m.StepsLeft = b - 1
	Fn5009(m, 16795314, ac)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto bR
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.G0 = ac + 16
	cI = bz
	goto l
aa:
	gT = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aM = gT
	goto ab
ac:
	aN = 0
	gV = m.G1
	if gV == 2 {
		goto bV
	}
	J = aM
	bA = aN
	bB = aN
	cJ = aN
bW:
	g4 = m.G1
	if g4 == 2 {
		goto bX
	}
	ad = aN
bY:
	hb = m.G1
	if hb == 0 {
		goto bZ
	}
	ae = cJ
b0:
	hd = m.G1
	cL = 0
	if base.B2i32(hd == cL)|base.B2i32(ad == cL) != 0 {
		goto b1
	}
	aP = bB
b2:
	hg = m.G1
	if hg == 0 {
		goto b3
	}
	aQ = bA
	K = aP
b4:
	hi = m.G1
	if hi == 0 {
		goto b5
	}
	aR = aQ
b6:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(ad == 1) != 0 {
		goto b7
	}
b8:
	bC = aR
b9:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(ad == 2) != 0 {
		goto ca
	}
	bD = bC
cb:
	ho = m.G1
	if bD != 0 {
		goto cc
	}
	cN = 1
cd:
	if cN != 0 {
		goto ce
	}
	bE = K
cf:
	hu = m.G1
	if hu == 0 {
		goto cg
	}
ch:
	bF = bE
m:
	hw = m.G1
	if hw == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hG = m.G1
	if hG == 1 {
		g = f
		h = aM
		i = s
		j = y
		k = I
		l = e
		n = q
		o = r
		p = 5
		goto a
	}
	aW = cQ
	goto ad
bV:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 16
	gZ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	g1 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	J = g0
	bA = g3
	bB = g1
	cJ = g2
	goto bW
c:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = aU
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = J
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = ae
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 16
	cQ = 0
	goto n
bX:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	ad = ha
	goto bY
bZ:
	hc = m.G0
	cK = hc - 16
	m.G0 = cK
	ae = cK
	goto b0
b1:
	m.StepsLeft = b - 1
	he = Fn4530(m, J)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		aS = bA
		aT = bB
		aU = 0
		goto c
	}
	aP = he
	goto b2
b3:
	if aP != 0 {
		bF = aP
		goto m
	}
	hh = *(*int32)(unsafe.Add(a, _consts[25]))
	aQ = hh
	K = 0
	goto b4
b5:
	if aQ != 0 {
		bC = aQ
		goto b9
	}
	aR = ae + 12
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn11374(m, aR)
	a = m.M
	b = m.StepsLeft
	cM = 1
	hk = m.G1
	if hk == cM {
		aS = aR
		aT = K
		aU = cM
		goto c
	}
	goto b8
ca:
	m.StepsLeft = b - 1
	hm = Fn4516(m, J)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		aS = bC
		aT = K
		aU = 2
		goto c
	}
	bD = hm
	goto cb
cc:
	cN = ho
	goto cd
ce:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(ad == 3) != 0 {
		goto cj
	}
	cO = J
ck:
	hs = m.G1
	if hs != 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	ht = Fn4511(m, cO)
	a = m.M
	b = m.StepsLeft
	cP = ht
cm:
	bE = cP
	goto cf
cj:
	m.StepsLeft = b - 1
	hq = Fn4521(m, J)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		aS = bD
		aT = K
		aU = 3
		goto c
	}
	cO = hq
	goto ck
cl:
	cP = K
	goto cm
cg:
	hv = *(*int32)(unsafe.Add(a, _consts[25]))
	if hv != 0 {
		bF = bE
		goto m
	}
	m.StepsLeft = b - 1
	Fn11378(m, ae+12)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	m.G0 = ae + 16
	cQ = bF
	goto n
ae:
	cR = 0
	hI = m.G1
	if hI == 2 {
		goto cn
	}
	aX = aW
	cT = cR
co:
	hP = m.G1
	if hP == 2 {
		goto cp
	}
	cU = cR
cq:
	hW = m.G1
	if hW == 0 {
		goto cr
	}
	af = cT
cs:
	hY = m.G1
	if hY == 0 {
		goto ct
	}
	bI = aX
cu:
	h1 = m.G1
	cY = 0
	if base.B2i32(h1 == cY)|base.B2i32(cU == cY) != 0 {
		goto cv
	}
cw:
	h3 = m.G1
	if h3 == 0 {
		goto cx
	}
	bJ = bI
o:
	h4 = m.G1
	if h4 == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ie = m.G1
	if ie == 1 {
		g = f
		h = aW
		i = s
		j = y
		k = I
		l = e
		n = q
		o = r
		p = 6
		goto a
	}
	aY = c0
	goto af
cn:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 8
	hM = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(cS)))
	hO = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aX = hN
	cT = hO
	goto co
cz:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bI
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = af
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 8
	c0 = 0
	goto p
cp:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	cU = hV
	goto cq
cr:
	hX = m.G0
	cV = hX - 16
	m.G0 = cV
	af = cV
	goto cs
ct:
	if aX == 0 {
		goto cA
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aX+68)))
	bG = hZ & 16777215
	cW = base.B2i32(255 < uint32(bG))
	if cW == 0 {
		goto cB
	}
	cX = cW
cC:
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	bI = cX
	goto cu
cA:
	bJ = 2
	goto o
cB:
	h0 = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	bH = Fn3937(m, h0, bG)
	a = m.M
	b = m.StepsLeft
	if bH != 2 {
		bJ = bH
		goto o
	}
	cX = bH
	goto cC
cv:
	m.StepsLeft = b - 1
	Fn5009(m, 16795314, af)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cz
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	m.G0 = af + 16
	c0 = bJ
	goto p
ag:
	c1 = 0
	ih = m.G1
	if ih == 2 {
		goto cD
	}
	aZ = aY
	c3 = c1
cE:
	io = m.G1
	if io == 2 {
		goto cF
	}
	c4 = c1
cG:
	iv = m.G1
	if iv == 0 {
		goto cH
	}
	a1 = c3
cI:
	ix = m.G1
	c5 = 0
	if base.B2i32(ix == c5)|base.B2i32(c4 == c5) != 0 {
		goto cJ
	}
	c6 = aZ
cK:
	iA = m.G1
	if iA == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iK = m.G1
	if iK == 1 {
		g = f
		h = aY
		i = s
		j = y
		k = I
		l = e
		n = q
		o = r
		p = 7
		goto a
	}
	c9 = c8
	goto ah
cD:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 8
	il = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(c2)))
	in = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aZ = im
	c3 = in
	goto cE
cM:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = 0
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = a1
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 8
	c8 = 0
	goto q
cF:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	c4 = iu
	goto cG
cH:
	iw = m.G0
	a0 = iw - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0))) = I
	a1 = a0
	goto cI
cJ:
	m.StepsLeft = b - 1
	iy = Fn3909(m, 2, a1)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		goto cM
	}
	c6 = iy
	goto cK
cL:
	m.G0 = a1 + 16
	c8 = c6
	goto q
ai:
	m.StepsLeft = b - 1
	iM = Fn3927(m, e, ag)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		g = f
		h = bK
		i = s
		j = ag
		k = a2
		l = e
		n = q
		o = r
		p = 8
		goto a
	}
	goto aj
ak:
	da = f + 24
	a3 = s + 1
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	dc = base.B2i32(a3 < db)
	if a3 < db {
		f = da
		cc = dc
		s = a3
		cd = ag
		ce = a2
		goto N
	}
	dd = da
	de = dc
	df = a3
	goto al
an:
	m.StepsLeft = b
	return e
ao:
	m.StepsLeft = b - 1
	Fn5020(m, L, 16783957)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		g = L
		h = ah
		i = ai
		j = aj
		k = ak
		l = al
		n = am
		o = an
		p = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	iU = *(*int32)(unsafe.Add(a, _consts[19]))
	bL = iU
	goto at
au:
	m.StepsLeft = b - 1
	Fn4979(m, bL, 16826487, 0)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		g = bL
		h = dn
		i = do
		j = dp
		k = dq
		l = dr
		n = ds
		o = dt
		p = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10443(m *base.Module, l0 int32, l1 int32) int32 {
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
	if H == 19479664 {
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
	Fn5019(m, y, 19479664)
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
	bT = Fn7561(m, q, 5, 16861676, 3377)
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
	cq = Fn9443(m, ad, N, ac, aL)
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
	cV = Fn7518(m, z)
	a = m.M
	b = m.StepsLeft
	af = cV
	goto aP
aQ:
	m.StepsLeft = b - 1
	cX = Fn9449(m, af, z)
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
	dc = Fn10442(m, 5, n, c)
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
	Fn5020(m, s, 16783957)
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
	do = *(*int32)(unsafe.Add(a, _consts[19]))
	P = do
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4979(m, P, 16826487, 0)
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
	dt = Fn10409(m, r)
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
	Fn5174(m, aj, 6, 10)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[6]))
	R = d0
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4979(m, R, 16903424, 0)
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
	an = 16787821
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
	Fn5007(m, an, S)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto bd
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5010(m)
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
func Fn10447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bp, bq, br, bs, bt, u, bu, bv, bw, bx, by, bz, f, c, d int32
	var y, aE, z, bA, bB, bC, bD, bE, bF, bG, i, bH, v, bI, bJ, aF int32
	var aG, aa, g, j, bK, N, ab, ac, bL, aH, bM, bN, k, bO, aI, bP int32
	var A, ad, e, bQ, ae, aJ, bR, bS, bT, bU, B, aK, bV, bW, bX, aL int32
	var bY, aM, O, bZ, b0, b1, b2, b3, P, aN, aO, aP, Q, h, b4, R int32
	var b5, b6, b7, b8, b9, S, ca, cb, cc, cd, T, af, aQ, aR, ce, cf int32
	var cg, ch, ci, cj, ck, aS, cl, cm, cn, ag, ah, co, aT, cp, cq, aU int32
	var cr, cs, ct, cu, cv, cw, cx, U, cy, cz, cA, aV, cB, l, cC, aW int32
	var cD, cE, ai, cF, cG, C, aX, aY, cH, cI, cJ, aZ, V, cK, cL, cM int32
	var aj, ak, a0, D, al, W, am, an, cN, a1, cO, cP, cQ, cR, cS, cT int32
	var a2, cU, cV, E, F, cW, cX, cY, cZ, c0, c1, c2, ao, c3, a3, c4 int32
	var a4, a5, c5, c6, ap, c7, X, c8, c9, aq, da, db, a6, dc, a7, dd int32
	var a8, a9, ba, de, df, dg, dh, di, dj, bb, dk, dl, dm, ar, dn, bc int32
	var bd, do, G, H, w, I, J, K, dp, dq, dr, be, as, at, au, av int32
	var aw, ds, dt, Y, du, dv, dw, ax, bf, bg, bh, bi, bj, dx, bk, dy int32
	var dz, dA, dB, dC, ay, dD, dE, dF, Z, az, aA, dG, dH, dI, dJ, dK int32
	var dL, dM, aB, dN, bl, dO, dP, aC, dQ, bm, dR, dS, bn, bo, dT, dU int32
	var dV, dW, dX, dY, aD, dZ, d0, d1, d2, d3, n, o, p, q, r, s int32
	var t, d4, d5, d6, d7, d8, d9, x, ea, eb, ec int32
	L = 0
	bp = m.G1
	if bp == 2 {
		goto j
	}
	f = l0
	c = l1
	d = l2
	y = L
	aE = L
	z = L
k:
	bA = m.G1
	if bA == 2 {
		goto l
	}
	i = L
m:
	bH = m.G1
	if bH != 0 {
		goto n
	}
	v = base.B2i32(d == 0)
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	aa = y
	g = v
	j = z
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	ac = aa
s:
	bL = m.G1
	aH = 0
	if base.B2i32(bL == aH)|base.B2i32(i == aH) != 0 {
		goto t
	}
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	k = ac
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	ad = f
	e = d
y:
	bQ = m.G1
	if bQ != 0 {
		goto z
	}
	if ad == 0 {
		goto A
	}
B:
	aJ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if bR == aJ {
		Q = k
		h = aJ
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e+48)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+32)))
	Q = k
	h = bU
d:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	l = Q
D:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	D = h
	al = c
	W = e
	am = g
	an = j
F:
	cN = m.G1
	if D != 0 {
		goto G
	}
	a1 = 1
H:
	if a1 != 0 {
		goto I
	}
	bd = D
J:
	do = m.G1
	if do == 0 {
		goto K
	}
	G = bd
	H = al
	w = W
	I = l
	J = am
	K = an
b:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	be = G
	as = H
	at = w
	au = I
	av = J
	aw = K
O:
	ds = m.G1
	if ds == 0 {
		goto P
	}
	Y = be
Q:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	dw = m.G1
	if dw == 0 {
		goto T
	}
	ax = Y
	bf = as
	bg = at
	bh = au
	bi = av
	bj = aw
U:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(i == 6) != 0 {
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
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bu
	c = bz
	d = bv
	y = bw
	aE = bx
	z = by
	goto k
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = t
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 24
	m.StepsLeft = b
	return 0
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	i = bG
	goto m
n:
	v = aE
	goto o
p:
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
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ&31 != 12 {
		G = f
		H = c
		w = d
		I = y
		J = v
		K = z
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aG = aF & -2
	aa = aG
	g = aG
	j = aF
	goto q
r:
	N = aa
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 19479664 {
		k = N
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ab != 0 {
		N = ab
		goto Y
	}
	ac = ab
	goto s
t:
	m.StepsLeft = b - 1
	Fn5019(m, g, 19479664)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		n = f
		o = c
		p = d
		q = ac
		r = g
		s = j
		t = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aI = d + 20
	if j&1 == 0 {
		goto Z
	}
	A = aI
aa:
	if A == 0 {
		be = f
		as = c
		at = A
		au = k
		av = g
		aw = j
		goto O
	}
	if 2 <= uint32(f) {
		ax = f
		bf = c
		bg = A
		bh = k
		bi = g
		bj = j
		goto U
	}
	ad = base.B2i32(f == 0)
	e = A
	goto y
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(aI)))
	A = bP
	goto aa
e:
	bZ = m.G1
	if bZ != 0 {
		goto ab
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if b0 != 0 {
		goto ac
	}
	P = 0
ad:
	if P < O {
		goto ae
	}
	aN = O
af:
	aO = P
	aP = aN
ag:
	Q = aO
	h = aP
	goto d
z:
	B = ad
	aK = c
ah:
	bV = m.G1
	if aK|bV == 0 {
		goto ai
	}
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto aj
	}
	aM = B
ak:
	O = aM
	goto e
al:
	B = ae
	aK = base.B2i32(ae&1 == 0)
	goto ah
A:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae != 2 {
		goto al
	}
	goto B
ai:
	O = B >> 1
	goto e
aj:
	m.StepsLeft = b - 1
	bX = Fn7346(m, B)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bY = m.G1
	if bY == aL {
		n = B
		o = c
		p = e
		q = k
		r = g
		s = j
		t = aL
		goto a
	}
	aM = bX
	goto ak
ab:
	aO = k
	aP = O
	goto ag
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+32)))
	P = b3
	goto ad
ae:
	aN = P
	goto af
C:
	R = 0
	b5 = m.G1
	if b5 == 2 {
		goto am
	}
	T = R
	af = h
	aQ = R
	aR = R
an:
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	aS = R
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	ag = aQ
	ah = aR
ar:
	co = m.G1
	aT = 0
	if base.B2i32(co == aT)|base.B2i32(aS == aT) != 0 {
		goto as
	}
	aU = T
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cB = m.G1
	if cB == 1 {
		n = h
		o = c
		p = e
		q = Q
		r = g
		s = j
		t = 2
		goto a
	}
	l = aV
	goto D
am:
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
	T = ca
	af = cb
	aQ = cd
	aR = cc
	goto an
av:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ag
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aV = 0
	goto f
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aS = ck
	goto ap
aq:
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cn = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	ag = cm
	ah = cn
	goto ar
as:
	m.StepsLeft = b - 1
	cp = Fn9412(m, ag, T, af, ah)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto av
	}
	aU = cp
	goto at
au:
	aV = aU
	goto f
E:
	aW = l + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cD&32 != 0 {
		goto aw
	}
	ai = aW
ax:
	if h == 0 {
		aj = c
		ak = g
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if cF == 0 {
		aj = c
		ak = g
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e+48)))
	C = *(*int32)(unsafe.Add(a, uint32(cG)))
	aX = 36
	aY = C + aX
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+aX)))
	if 9 <= cI {
		goto ay
	}
	aZ = aY
az:
	V = C + 32
	if h != 0 {
		goto aA
	}
aB:
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cM - h
	aj = C
	ak = V
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(e+100)))
	D = base.B2i32(a0 == 0)
	al = aj
	W = a0
	am = ak
	an = ai
	goto F
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(aW)))
	ai = cE
	goto ax
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cJ
	goto az
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(V)))
	cL = *(*int32)(unsafe.Add(a, uint32(C+28)))
	base.MemoryCopy(m, ai, cK+(aZ+cL)-h, h)
	goto aB
G:
	a1 = cN
	goto H
I:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 3) != 0 {
		goto aC
	}
	bc = D
aD:
	bd = bc
	goto J
aC:
	cP = m.G1
	if cP == 2 {
		goto aE
	}
	E = l
	F = W
aF:
	cW = m.G1
	if cW == 2 {
		goto aG
	}
	ao = 0
aH:
	c3 = m.G1
	if F != 0 {
		goto aI
	}
	a3 = 1
aJ:
	if a3 != 0 {
		goto aK
	}
	X = E
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
	aq = F
aN:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ao == 1) != 0 {
		goto aO
	}
	a7 = X
aP:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		n = D
		o = al
		p = W
		q = l
		r = am
		s = an
		t = 3
		goto a
	}
	bc = ar
	goto aD
aE:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(a2)))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	E = cU
	F = cV
	goto aF
h:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = ba
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	ar = 0
	goto c
aG:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ao = c2
	goto aH
aI:
	a3 = c3
	goto aJ
aK:
	c4 = m.G1
	a4 = 0
	if base.B2i32(c4 == a4)|base.B2i32(ao == a4) != 0 {
		goto aR
	}
	ap = E
aS:
	c7 = m.G1
	if c7 == 0 {
		goto aT
	}
	X = ap
	goto aL
aR:
	a5 = 0
	m.StepsLeft = b - 1
	c5 = Fn4536(m, E, a5)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		a8 = E
		a9 = F
		ba = a5
		goto h
	}
	ap = c5
	goto aS
aT:
	ar = ap
	goto c
aM:
	c9 = *(*int32)(unsafe.Add(a, uint32(F+68)))
	aq = c9 & 16777215
	goto aN
aO:
	m.StepsLeft = b - 1
	db = Fn4536(m, X, aq)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dc = m.G1
	if dc == a6 {
		a8 = X
		a9 = aq
		ba = a6
		goto h
	}
	a7 = db
	goto aP
aQ:
	ar = a7
	goto c
K:
	m.StepsLeft = b
	return l
L:
	m.StepsLeft = b - 1
	Fn5020(m, w, 16783957)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		n = G
		o = H
		p = w
		q = I
		r = J
		s = K
		t = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dt = *(*int32)(unsafe.Add(a, _consts[19]))
	Y = dt
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, Y, 16826487, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		n = Y
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bk = 0
	dy = m.G1
	if dy == 2 {
		goto aU
	}
	Z = ax
	az = bk
	aA = 1
aV:
	dG = m.G1
	if dG == 2 {
		goto aW
	}
	aB = bk
aX:
	dN = m.G1
	bl = 0
	if base.B2i32(dN == bl)|base.B2i32(aB == bl) != 0 {
		goto aY
	}
	aC = Z
aZ:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aB == 1) != 0 {
		goto a0
	}
a1:
	dS = m.G1
	if dS == 0 {
		goto a2
	}
a3:
	d2 = m.G1
	if d2 == 1 {
		n = ax
		o = bf
		p = bg
		q = bh
		r = bi
		s = bj
		t = 6
		goto a
	}
	goto W
aU:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ay)))
	dE = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	Z = dD
	az = dE
	aA = dF
	goto aV
i:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bo
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bn
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	goto a3
aW:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aB = dM
	goto aX
aY:
	m.StepsLeft = b - 1
	dO = Fn10738(m, Z, az, aA)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bn = Z
		bo = 0
		goto i
	}
	aC = dO
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5150(m, aC)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dR = m.G1
	if dR == bm {
		bn = aC
		bo = bm
		goto i
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10501(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b9 = Fn7518(m, w)
	a = m.M
	b = m.StepsLeft
	ad = b9
	goto av
aw:
	aH = 1
	m.StepsLeft = b - 1
	cb = Fn9419(m, ad, w, aH)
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
	cr = Fn10497(m, L, z, 4875)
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
	cJ = Fn7518(m, F)
	a = m.M
	b = m.StepsLeft
	af = cJ
	goto aG
aH:
	m.StepsLeft = b - 1
	cL = Fn9449(m, af, F)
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
	cZ = Fn9457(m, t, 16946502, 2)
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
	dm = Fn7561(m, q, 5, 16861676, 3377)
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
	dq = Fn9545(m, ai, Q)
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
	dE = Fn9411(m, t)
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
	Fn8255(m, R)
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
	bf = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bf
	U = bf
	goto bj
bo:
	as = 20100960
	goto k
bk:
	m.StepsLeft = b - 1
	ez = Fn11085(m, U)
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
	eT = Fn9322(m, H, W, I)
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
	Fn5546(m, f, h)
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
func Fn10635(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, bK, bL, c, d int32
	var ay, H, B, az, u, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, ag int32
	var bV, ah, h, bW, aA, ai, bX, aB, aj, bY, bZ, b0, b1, b2, aC, b3 int32
	var b4, aD, aE, b5, b6, b7, b8, b9, ca, cb, aF, cc, cd, aG, ce, I int32
	var J, cf, cg, aH, K, ch, aI, ci, cj, aJ, ak, ck, cl, cm, cn, co int32
	var cp, cq, aK, cr, cs, ct, aL, cu, f, cv, cw, cx, cy, aM, x, L int32
	var cz, al, cA, N, C, D, cB, cC, aN, cD, O, cE, aO, cF, aP, aQ int32
	var y, P, Q, R, cG, aR, aS, aT, aU, am, E, i, S, cH, aV, cI int32
	var an, g, cJ, cK, cL, cM, cN, cO, cP, cQ, T, cR, cS, cT, cU, cV int32
	var cW, cX, cY, aW, cZ, c0, c1, c2, c3, c4, c5, aX, c6, c7, c8, c9 int32
	var da, aY, db, aZ, dc, dd, U, de, V, df, F, dg, dh, di, dj, dk int32
	var W, dl, dm, dn, do, X, a0, a1, a2, dp, dq, dr, ds, dt, du, dv int32
	var a3, dw, dx, ao, a4, a5, a6, a7, a8, dy, Y, dz, a9, Z, ba, aa int32
	var dA, bb, dB, bc, bd, be, bf, bg, dC, ap, aq, dD, bh, ar, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, ab, dM, dN, dO, dP, bi, dQ, dR, z, G int32
	var dS, bj, dT, as, dU, dV, dW, dX, dY, bk, dZ, d0, bl, bm, d1, d2 int32
	var d3, d4, d5, d6, d7, bn, d8, d9, bo, ea, ac, ad, eb, ec, bp, ae int32
	var ed, bq, ee, ef, br, at, eg, eh, ei, ej, ek, el, em, bs, en, eo int32
	var ep, bt, eq, j, er, es, et, eu, ev, ew, bu, A, au, ex, af, ey int32
	var ez, eA, eB, bv, eC, bw, av, bx, eD, aw, eE, eF, eG, eH, k, eI int32
	var by, eJ, eK, ax, eL, bz, eM, l, n, o, p, q, r, s, eN, eO int32
	var eP, eQ, eR, eS, v, eT, eU, eV int32
	w = 0
	bA = m.G1
	if bA == 2 {
		goto s
	}
	c = l0
	d = l1
	ay = w
	H = w
	B = w
	az = w
	u = w
t:
	bM = m.G1
	if bM == 2 {
		goto u
	}
	e = w
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	ah = ay
	h = az
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	ai = ah
z:
	bX = m.G1
	aB = 0
	if base.B2i32(bX == aB)|base.B2i32(e == aB) != 0 {
		goto A
	}
	f = H
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	x = ai
	L = B
D:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	N = f
	C = L
	D = u
F:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	O = N
H:
	cE = m.G1
	if cE == 0 {
		goto I
	}
	aP = x
	aQ = O
J:
	y = aP
	P = aQ
	Q = C
	R = D
b:
	cG = m.G1
	if cG != 0 {
		goto K
	}
	aR = c + 16
	if y != 0 {
		goto L
	}
	aS = aR
M:
	aT = aR
	aU = aS
N:
	am = aT
	E = Q
	i = R
	S = aU
d:
	cH = m.G1
	if cH == 0 {
		goto O
	}
	an = S
	g = am
P:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	aZ = an
R:
	dc = m.G1
	if dc == 0 {
		goto S
	}
	U = aZ
T:
	de = m.G1
	if de == 0 {
		goto U
	}
	V = U
V:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	bi = V
Y:
	dQ = m.G1
	if dQ == 0 {
		goto Z
	}
	z = bi
	G = E
aa:
	dS = m.G1
	if G != 0 {
		goto ab
	}
	bj = 1
ac:
	if bj == 0 {
		A = z
		au = G
		goto e
	}
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	j = G
ae:
	er = m.G1
	if er == 0 {
		goto af
	}
ag:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
	bu = z
ai:
	A = bu
	au = j
e:
	ex = m.G1
	if ex == 0 {
		goto aj
	}
	af = au
ak:
	ey = m.G1
	if ey == 0 {
		goto al
	}
am:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
c:
	eB = m.G1
	if eB == 0 {
		goto ao
	}
	av = c
	bx = d
ap:
	eD = m.G1
	if eD == 0 {
		goto aq
	}
	aw = av
ar:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
f:
	eG = m.G1
	if eG == 0 {
		goto at
	}
au:
	m.StepsLeft = b
	return
s:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 28
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bF
	d = bL
	ay = bG
	H = bH
	B = bI
	az = bJ
	u = bK
	goto t
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = s
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 28
	m.StepsLeft = b
	return
u:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto v
w:
	bU = m.G0
	ag = bU - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ah = base.B2i32(bV&1 == 0)
	h = ag
	goto x
y:
	if ah == 0 {
		goto av
	}
aw:
	am = H
	E = B
	i = u
	S = c + 16
	goto d
ax:
	ai = aA
	goto z
av:
	aA = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aA != 0 {
		goto ax
	}
	goto aw
A:
	aj = 0
	bY = m.G1
	if bY == 2 {
		goto ay
	}
	aD = aj
	aE = aj
az:
	b5 = m.G1
	if b5 == 2 {
		goto aA
	}
	aF = aj
aB:
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	I = aD
	J = aE
aD:
	cf = m.G1
	if cf == 0 {
		goto aE
	}
	K = I
aF:
	ch = m.G1
	aI = 0
	if base.B2i32(ch == aI)|base.B2i32(aF == aI) != 0 {
		goto aG
	}
	aJ = K
aH:
	ak = aJ
g:
	ck = m.G1
	if ck == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cu = m.G1
	if cu == 1 {
		l = c
		n = d
		o = ai
		p = H
		q = B
		r = u
		s = 0
		goto a
	}
	f = aL
	goto B
ay:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = b3
	aE = b4
	goto az
aJ:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = J
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aL = 0
	goto h
aA:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aF = cb
	goto aB
aC:
	cd = m.G0
	aG = cd - 16
	m.G0 = aG
	ce = *(*int32)(unsafe.Add(a, _consts[83]))
	I = ce
	J = aG
	goto aD
aE:
	if I == 0 {
		goto aK
	}
	cg = *(*int32)(unsafe.Add(a, _consts[84]))
	if cg == 0 {
		ak = I
		goto g
	}
	m.StepsLeft = b - 1
	aH = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aH
	K = aH
	goto aF
aK:
	ak = 20100960
	goto g
aG:
	m.StepsLeft = b - 1
	ci = Fn11085(m, K)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aJ
	}
	aJ = ci
	goto aH
aI:
	m.G0 = J + 16
	aL = ak
	goto h
C:
	if f == 0 {
		goto i
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if cw != 0 {
		goto i
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if cx == 0 {
		am = f
		E = B
		i = u
		S = c + 16
		goto d
	}
i:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aM = 0
	x = aM
	L = base.B2i32(cy&1 == aM)
	goto D
E:
	if L != 0 {
		y = x
		P = f
		Q = L
		R = u
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if al == 0 {
		y = x
		P = f
		Q = al
		R = u
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	N = cA
	C = al
	D = h + 12
	goto F
G:
	m.StepsLeft = b - 1
	cC = Fn9322(m, C, N, D)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cD = m.G1
	if cD == aN {
		l = c
		n = d
		o = x
		p = N
		q = C
		r = D
		s = aN
		goto a
	}
	O = cC
	goto H
I:
	aO = base.B2i32(O == 0)
	if O == 0 {
		y = x
		P = aO
		Q = C
		R = D
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = cF
	aQ = aO
	goto J
K:
	aT = P
	aU = y
	goto N
L:
	aS = y
	goto M
O:
	aV = S + 20
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	an = aV
	g = cI
	goto P
Q:
	cK = m.G1
	if cK == 2 {
		goto aL
	}
	T = d
aM:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto aN
	}
	aW = 0
aO:
	if base.B2i32(cR == 0)|base.B2i32(aW == 0) != 0 {
		goto aP
	}
aQ:
	c0 = m.G1
	if c0 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	db = m.G1
	if db == 1 {
		l = c
		n = d
		o = an
		p = g
		q = E
		r = i
		s = 2
		goto a
	}
	aZ = aY
	goto R
aL:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	T = cQ
	goto aM
aS:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aX
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = T
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aX
	aY = 0
	goto j
aN:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aW = cY
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn8255(m, T)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aS
	}
	goto aQ
aR:
	aY = T
	goto j
S:
	dd = *(*int32)(unsafe.Add(a, _consts[25]))
	U = dd
	goto T
U:
	if U != 0 {
		bi = U
		goto Y
	}
	V = h + 4
	goto V
W:
	F = 0
	dg = m.G1
	if dg == 2 {
		goto aT
	}
	X = V
	a0 = F
	a1 = F
	a2 = F
aU:
	dp = m.G1
	if dp == 2 {
		goto aV
	}
	a3 = F
aW:
	dw = m.G1
	if dw == 0 {
		goto aX
	}
	a9 = F
	Z = a0
	ba = a1
	aa = a2
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	aq = ba
a0:
	dD = m.G1
	bh = 0
	if base.B2i32(dD == bh)|base.B2i32(a3 == bh) != 0 {
		goto a1
	}
k:
	dF = m.G1
	if dF == 0 {
		goto a2
	}
l:
	dP = m.G1
	if dP == 1 {
		l = c
		n = d
		o = V
		p = g
		q = E
		r = i
		s = 3
		goto a
	}
	goto X
aT:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	dm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(W)+8))
	do = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dl
	a0 = do
	a1 = dm
	a2 = dn
	goto aU
a3:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = ar
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	goto l
aV:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	a3 = dv
	goto aW
aX:
	dx = m.G0
	ao = dx - 16
	m.G0 = ao
	a4 = *(*int32)(unsafe.Add(a, _consts[36]))
	a5 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a5 != 0 {
		Y = a5
		goto m
	}
	m.StepsLeft = b - 1
	a6 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	if a8 == a7 {
		Y = a7
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	Y = dy
m:
	dz = *(*int32)(unsafe.Add(a, uint32(a4+44)))
	a9 = base.B2i32(Y != dz)
	Z = ao
	ba = Y
	aa = a4
	goto aY
aZ:
	if a9 == 0 {
		goto a4
	}
	bd = *(*int32)(unsafe.Add(a, _consts[25]))
	if bd != 0 {
		ap = bd
		goto n
	}
	m.StepsLeft = b - 1
	be = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = be
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if bg == bf {
		ap = bf
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	ap = dC
n:
	aq = ap
	goto a0
a4:
	bb = aa + 48
	dB = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = dB + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	*(*int32)(unsafe.Add(a, uint32(X))) = bc
	goto k
a1:
	ar = 0
	m.StepsLeft = b - 1
	Fn11375(m, aq, aa, ar, ar, X)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a3
	}
	goto k
a2:
	m.G0 = Z + 16
	goto l
Z:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = c + 16
	G = dR & 64
	goto aa
ab:
	bj = dS
	goto ac
ad:
	as = 0
	dU = m.G1
	if dU == 2 {
		goto a5
	}
	bl = as
	bm = as
a6:
	d1 = m.G1
	if d1 == 2 {
		goto a7
	}
	bn = as
a8:
	d8 = m.G1
	if d8 == 0 {
		goto a9
	}
	ac = bl
	ad = bm
ba:
	eb = m.G1
	if eb == 0 {
		goto bb
	}
	ae = ac
bc:
	ed = m.G1
	bq = 0
	if base.B2i32(ed == bq)|base.B2i32(bn == bq) != 0 {
		goto bd
	}
	br = ae
be:
	at = br
o:
	eg = m.G1
	if eg == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eq = m.G1
	if eq == 1 {
		l = c
		n = d
		o = z
		p = g
		q = G
		r = i
		s = 4
		goto a
	}
	j = bt
	goto ae
a5:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = dZ
	bm = d0
	goto a6
bg:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ae
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ad
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	bt = 0
	goto p
a7:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bn = d7
	goto a8
a9:
	d9 = m.G0
	bo = d9 - 16
	m.G0 = bo
	ea = *(*int32)(unsafe.Add(a, _consts[83]))
	ac = ea
	ad = bo
	goto ba
bb:
	if ac == 0 {
		goto bh
	}
	ec = *(*int32)(unsafe.Add(a, _consts[84]))
	if ec == 0 {
		at = ac
		goto o
	}
	m.StepsLeft = b - 1
	bp = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bp
	ae = bp
	goto bc
bh:
	at = 20100960
	goto o
bd:
	m.StepsLeft = b - 1
	ee = Fn11085(m, ae)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bg
	}
	br = ee
	goto be
bf:
	m.G0 = ad + 16
	bt = at
	goto p
af:
	if j == 0 {
		goto q
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if es != 0 {
		goto q
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if et != 1 {
		A = z
		au = j
		goto e
	}
q:
	goto ag
ah:
	m.StepsLeft = b - 1
	ev = Fn10564(m, c, j)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		l = c
		n = d
		o = z
		p = g
		q = j
		r = i
		s = 5
		goto a
	}
	bu = ev
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(A+56))) = d
	af = base.B2i32(d == 0)
	goto ak
al:
	if af != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5546(m, c, d)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		l = c
		n = d
		o = A
		p = g
		q = af
		r = i
		s = 6
		goto a
	}
	goto c
ao:
	bv = A + 78
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = eC | 1
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(bw)
	av = base.B2i32(g == 0)
	bx = bw
	goto ap
aq:
	if av != 0 {
		goto f
	}
	aw = h + 8
	goto ar
as:
	m.StepsLeft = b - 1
	Fn9930(m, g, 4906, aw)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		l = aw
		n = bx
		o = A
		p = g
		q = af
		r = i
		s = 7
		goto a
	}
	goto f
at:
	eH = *(*int32)(unsafe.Add(a, _consts[25]))
	if eH == 0 {
		goto bi
	}
bj:
	m.G0 = h + 16
	goto au
bi:
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	eI = *(*int32)(unsafe.Add(a, uint32(k+184)))
	by = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if eI != by {
		goto r
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(k+188)))
	eK = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if eJ != eK {
		goto r
	}
	m.StepsLeft = b - 1
	Fn9990(m, k, by)
	a = m.M
	b = m.StepsLeft
r:
	ax = k + 48
	eL = *(*int32)(unsafe.Add(a, uint32(ax)))
	bz = eL - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz
	*(*int32)(unsafe.Add(a, uint32(h+4))) = bz
	eM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if eM == 0 {
		goto bk
	}
bl:
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, k+40)
	a = m.M
	b = m.StepsLeft
	goto bl
}
func Fn11360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bZ, b0, b1, b2, b3, i, b4, b5, b6, b7, b8, b9, ca, cb, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, cc, cd, ce, cf, cg, ch, ci, o, cj int32
	var a1, a2, ck, a3, j, a4, c, p, a5, a6, a7, e, W, cl, a8, a9 int32
	var cm, ba, f, L, d, cn, bb, X, g, co, u, cp, cq, cr, Y, cs int32
	var bc, ct, cu, ar, cv, h, q, cw, cx, k, cy, bd, cz, cA, be, bf int32
	var as, cB, at, au, N, cC, av, cD, O, bg, P, Z, aa, Q, ab, ac int32
	var cE, cF, bh, cG, aw, cH, ad, cI, ae, cJ, cK, cL, cM, cN, R, cO int32
	var cP, cQ, cR, cS, ax, af, bi, ay, bj, cT, cU, cV, cW, cX, cY, cZ int32
	var az, c0, bk, aA, aB, aC, c1, bl, c2, c3, v, c4, bm, c5, c6, bn int32
	var aD, c7, bo, c8, c9, bp, bq, br, da, db, dc, dd, de, df, S, dg int32
	var dh, di, bs, dj, aE, dk, bt, bu, aF, bv, bw, bx, by, dl, dm, aG int32
	var bz, w, aH, aI, T, aJ, dn, do, bA, bB, ag, bC, bD, bE, bF, bG int32
	var dp, dq, ah, ai, aj, ak, al, am, an, dr, bH, ds, dt, du, dv, dw int32
	var bI, dx, dy, aK, ao, dz, dA, dB, dC, dD, dE, dF, bJ, dG, dH, bK int32
	var dI, bL, dJ, dK, dL, dM, dN, dO, dP, dQ, bM, dR, dS, dT, dU, dV int32
	var r, s, t, x, y, z, A, dW, dX, dY, aL, dZ, d0, ap, d1, d2 int32
	var d3, d4, d5, U, d6, d7, d8, d9, ea, aM, aq, bN, aN, bO, eb, ec int32
	var ed, ee, ef, eg, eh, aO, ei, bP, aP, aQ, aR, ej, bQ, ek, el, B int32
	var em, bR, en, eo, bS, aS, ep, bT, eq, er, bU, bV, bW, es, et, eu int32
	var ev, ew, ex, V, ey, ez, eA, bX, eB, bY, C, eC, D, E, F, G int32
	var H, I, J, K, eD, eE, eF, eG, eH, eI, l, eJ, eK, eL int32
	n = 0
	bZ = m.G1
	if bZ == 2 {
		goto i
	}
	aT = l0
	aU = l1
	aV = n
	aW = n
	aX = n
	aY = n
	aZ = n
	a0 = n
j:
	cc = m.G1
	if cc == 2 {
		goto k
	}
	o = n
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	a3 = aV
	j = aY
	a4 = aZ
n:
	c = aT
	p = aU
	a5 = a3
	a6 = aW
	a7 = aX
	e = a4
	W = a0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl == 0 {
		goto p
	}
	f = a5
	L = a6
	d = a7
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	X = L
	g = W
s:
	co = m.G1
	if co == 0 {
		goto t
	}
	u = X
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	Y = p
w:
	cs = m.G1
	bc = 0
	if base.B2i32(cs == bc)|base.B2i32(o == bc) != 0 {
		goto x
	}
	ar = f
y:
	cv = m.G1
	if cv == 0 {
		C = ar
		goto b
	}
	h = Y
	q = ar
z:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	P = h
	Z = q
	aa = u
	Q = d
	ab = e
	ac = g
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
	aw = c
D:
	cH = m.G1
	if cH == 0 {
		goto E
	}
	ad = aw
F:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	aE = Z
H:
	dk = m.G1
	if dk == 0 {
		C = aE
		goto b
	}
	bt = ad
	bu = P
	aF = aE
	bv = aa
	bw = Q
	bx = ab
	by = ac
I:
	dl = m.G1
	if dl == 0 {
		goto J
	}
	aG = bt
	bz = bu
	w = aF
	aH = bv
	aI = bw
	T = bx
	aJ = by
K:
	dn = m.G1
	if dn == 0 {
		goto L
	}
	bF = bz
	bG = aI
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	ah = aG
	ai = bF
	aj = w
	ak = aH
	al = bG
	am = T
	an = aJ
d:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
P:
	dV = m.G1
	if dV == 0 {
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
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(o == 4) != 0 {
		goto R
	}
	aL = r
S:
	dZ = m.G1
	if dZ == 0 {
		goto T
	}
U:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	bY = t
W:
	C = bY
b:
	eC = m.G1
	if eC == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 32
	b3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = b4
	aU = cb
	aV = b5
	aW = b6
	aX = b7
	aY = b8
	aZ = b9
	a0 = ca
	goto j
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = K
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = J
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 32
	m.StepsLeft = b
	return 0
k:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	o = ci
	goto l
m:
	a1 = m.G0
	a2 = a1 - 32
	m.G0 = a2
	ck = *(*int32)(unsafe.Add(a, _consts[85]))
	a3 = a1
	j = a2
	a4 = ck
	goto n
p:
	a8 = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(p+a8)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a9+84))))
	ba = cm & 31
	f = a9
	L = base.B2i32(uint32(ba-a8) < 3)
	d = ba
	goto q
r:
	if L != 0 {
		aG = c
		bz = p
		w = f
		aH = L
		aI = d
		T = e
		aJ = W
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
	bb = int32(1) << (uint(d) % 32)
	X = bb
	g = bb & 137
	goto s
t:
	if g != 0 {
		bt = c
		bu = p
		aF = f
		bv = X
		bw = d
		bx = e
		by = g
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
	cq = base.B2i32(d != 1)
	if d != 1 {
		ah = c
		ai = cq
		aj = f
		ak = u
		al = d
		am = e
		an = g
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f+32)))
	Y = cr
	goto w
x:
	m.StepsLeft = b - 1
	ct = Fn11316(m, c, Y)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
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
	ar = ct
	goto y
A:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(q+86))))
	if cx&32 == 0 {
		goto Y
	}
	k = *(*int32)(unsafe.Add(a, uint32(q+108)))
	if e != k {
		goto Z
	}
aa:
	cy = *(*int32)(unsafe.Add(a, uint32(q+32)))
	C = cy
	goto b
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(q+104)))
	cz = base.B2i32(bd == 0)
	if bd == 0 {
		r = c
		s = h
		t = cz
		x = k
		y = d
		z = e
		A = g
		goto c
	}
	cA = base.B2i32(h == k)
	if h == k {
		r = c
		s = h
		t = cA
		x = k
		y = d
		z = e
		A = g
		goto c
	}
	be = h
	bf = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(be+4)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(as+84))))
	at = base.B2i32(cB&31 == 2)
	au = 0
	N = bf + at
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(as+86))))
	av = base.B2i32(cC&32 == au)
	if av == au {
		goto ac
	}
	O = au
ad:
	if O != k {
		be = O
		bf = N
		goto ab
	}
	bg = base.B2i32(N < 2)
	if N < 2 {
		r = c
		s = O
		t = bg
		x = k
		y = N
		z = at
		A = av
		goto c
	}
	P = O
	Z = bg
	aa = k
	Q = N
	ab = at
	ac = av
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
	cD = *(*int32)(unsafe.Add(a, uint32(as+104)))
	O = cD
	goto ad
C:
	m.StepsLeft = b - 1
	cF = Fn11360(m, c, P)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cG = m.G1
	if cG == bh {
		D = c
		E = P
		F = Z
		G = aa
		H = Q
		I = ab
		J = ac
		K = bh
		goto a
	}
	aw = cF
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Q
	ad = j + 16
	goto F
G:
	ae = 0
	cJ = m.G1
	if cJ == 2 {
		goto ae
	}
	ax = 16996973
	af = ad
	bi = ae
	ay = ae
	bj = ae
af:
	cT = m.G1
	if cT == 2 {
		goto ag
	}
	az = ae
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	aB = bi
	aC = bj
aj:
	c1 = m.G1
	bl = 0
	if base.B2i32(c1 == bl)|base.B2i32(az == bl) != 0 {
		goto ak
	}
	v = aB
al:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
	aD = ay
an:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(az == 1) != 0 {
		goto ao
	}
ap:
	c9 = m.G1
	if c9 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dj = m.G1
	if dj == 1 {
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
	aE = bs
	goto H
ae:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	cP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(R)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ax = cO
	af = cS
	bi = cP
	ay = cQ
	bj = cR
	goto af
f:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = br
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aC
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	bs = 0
	goto e
ag:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	az = cZ
	goto ah
ai:
	bk = m.G0
	aA = bk - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = af
	aB = bk
	aC = aA
	goto aj
ak:
	m.StepsLeft = b - 1
	c2 = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bp = aB
		bq = ay
		br = 0
		goto f
	}
	v = c2
	goto al
am:
	bm = v + 16
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if c5&32 != 0 {
		goto ar
	}
	bn = bm
as:
	aD = bn
	goto an
ar:
	c6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = c6
	goto as
ao:
	m.StepsLeft = b - 1
	Fn9301(m, v, aD, ax, af)
	a = m.M
	b = m.StepsLeft
	bo = 1
	c8 = m.G1
	if c8 == bo {
		bp = v
		bq = aD
		br = bo
		goto f
	}
	goto ap
aq:
	m.G0 = aC + 16
	bs = v
	goto e
J:
	dm = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	C = dm
	goto b
L:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(w+86))))
	bA = 0
	bB = base.B2i32(do&32 == bA)
	if bB == bA {
		goto at
	}
	bD = bB
	bE = aI
au:
	bF = bD
	bG = bE
	goto M
at:
	ag = *(*int32)(unsafe.Add(a, uint32(w+104)))
	bC = base.B2i32(T != ag)
	if T != ag {
		c = aG
		p = ag
		a5 = w
		a6 = aH
		a7 = bC
		e = T
		W = aJ
		goto o
	}
	bD = ag
	bE = bC
	goto au
N:
	dq = *(*int32)(unsafe.Add(a, uint32(w+32)))
	C = dq
	goto b
O:
	bH = 0
	ds = m.G1
	if ds == 2 {
		goto av
	}
	aK = 16883515
	ao = bH
aw:
	dz = m.G1
	if dz == 2 {
		goto ax
	}
	bJ = bH
ay:
	dG = m.G1
	if dG == 0 {
		goto az
	}
aA:
	dI = m.G1
	bL = 0
	if base.B2i32(dI == bL)|base.B2i32(bJ == bL) != 0 {
		goto aB
	}
aC:
	dK = m.G1
	if dK == 0 {
		goto aD
	}
aE:
	dU = m.G1
	if dU == 1 {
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
av:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bI)))
	dy = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aK = dx
	ao = dy
	goto aw
aF:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aK
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ao
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	goto aE
ax:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bJ = dF
	goto ay
az:
	dH = m.G0
	bK = dH - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ao
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5007(m, aK, ao)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aF
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	dX = Fn11360(m, r, s)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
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
	aL = dX
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	goto U
V:
	ap = 0
	d1 = m.G1
	if d1 == 2 {
		goto aG
	}
	aM = 16996959
	aq = j
	bN = ap
	aN = ap
	bO = ap
aH:
	eb = m.G1
	if eb == 2 {
		goto aI
	}
	aO = ap
aJ:
	ei = m.G1
	if ei == 0 {
		goto aK
	}
	aQ = bN
	aR = bO
aL:
	ej = m.G1
	bQ = 0
	if base.B2i32(ej == bQ)|base.B2i32(aO == bQ) != 0 {
		goto aM
	}
	B = aQ
aN:
	em = m.G1
	if em == 0 {
		goto aO
	}
	aS = aN
aP:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aO == 1) != 0 {
		goto aQ
	}
aR:
	er = m.G1
	if er == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eB = m.G1
	if eB == 1 {
		D = aL
		E = s
		F = t
		G = x
		H = y
		I = z
		J = A
		K = 5
		goto a
	}
	bY = bX
	goto W
aG:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 20
	d5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aM = d6
	aq = ea
	bN = d7
	aN = d8
	bO = d9
	goto aH
h:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bW
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aR
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	bX = 0
	goto g
aI:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aO = eh
	goto aJ
aK:
	bP = m.G0
	aP = bP - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aq
	aQ = bP
	aR = aP
	goto aL
aM:
	m.StepsLeft = b - 1
	ek = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bU = aQ
		bV = aN
		bW = 0
		goto h
	}
	B = ek
	goto aN
aO:
	bR = B + 16
	en = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if en&32 != 0 {
		goto aT
	}
	bS = bR
aU:
	aS = bS
	goto aP
aT:
	eo = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = eo
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn9301(m, B, aS, aM, aq)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eq = m.G1
	if eq == bT {
		bU = B
		bV = aS
		bW = bT
		goto h
	}
	goto aR
aS:
	m.G0 = aR + 16
	bX = B
	goto g
X:
	m.G0 = j + 32
	m.StepsLeft = b
	return C
}
func Fn11521(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bP = Fn5735(m, X, A, k)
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
	bZ = Fn5735(m, ad, F, n)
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
	ck = *(*int32)(unsafe.Add(a, _consts[86]))
	aB = ck
	goto ag
ah:
	bi = 1
	m.StepsLeft = b - 1
	cm = Fn12575(m, 17004160, 33, bi, aB)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == bi {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn12422(m)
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
func Fn12034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, b, o, l, g, aN, aO, ag, w, x, r, p, s, bI int32
	var bJ, bK, bL, bM, bN, bO, t, bP, aP, aQ, c, ah, bQ, aR, aS, bR int32
	var bS, q, bT, y, bU, bV, bW, z, A, B, C, bX, aT, bY, aU, aV int32
	var ai, D, bZ, b0, u, aj, b1, E, F, ak, b2, b3, b4, G, H, v int32
	var I, J, K, L, b5, b6, b7, b8, b9, ca, N, cb, cc, cd, ce, O int32
	var al, am, an, cf, cg, ch, ci, cj, ck, cl, cm, aW, aX, cn, co, aY int32
	var cp, cq, cr, cs, ct, cu, cv, P, cw, cx, cy, aZ, cz, ao, cA, ap int32
	var Q, aq, ar, as, at, au, cB, a0, cC, a1, cD, a2, av, a3, a4, a5 int32
	var aw, a6, a7, a8, a9, ba, ax, ay, az, aA, bb, cE, aB, R, aC, bc int32
	var bd, be, bf, aD, bg, aE, cF, S, cG, cH, cI, cJ, cK, j, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, T, aF, aG, aH, aI, aJ, aK, aL, bh int32
	var cU, cV, cW, cX, cY, cZ, c0, bi, c1, bj, n, bk, c2, c3, aM, bl int32
	var bm, U, c4, bn, c5, c6, bo, h, c7, c8, c9, da, db, dc, dd, de int32
	var k, df, dg, dh, bp, di, bq, dj, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, dk, dl, dm, dn, do, dp, f, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy int64
	i = 0
	br = m.G1
	if br == 2 {
		goto f
	}
	b = l0
	o = l1
	l = l2
	g = l3
	aN = i
	aO = i
	ag = i
	w = i
	x = i
	r = i
	p = i
	s = i
g:
	bI = m.G1
	if bI == 2 {
		goto h
	}
	t = i
i:
	bP = m.G1
	if bP == 0 {
		goto j
	}
	c = aN
	ah = aO
k:
	bQ = m.G1
	aR = 0
	if base.B2i32(bQ == aR)|base.B2i32(t == aR) != 0 {
		goto l
	}
	q = ag
m:
	bT = m.G1
	if bT != 0 {
		goto n
	}
	y = base.B2i32(q == 0)
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	z = y
	A = q
	B = w
	C = x
q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	aU = z
	aV = A
	ai = B
	D = C
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	u = aU
	aj = aV
v:
	b1 = m.G1
	if b1 == 0 {
		goto w
	}
	G = u
	H = aj
	v = ai
	I = D
	J = r
	K = p
	L = s
x:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	ao = H
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
B:
	ap = G
	Q = ao
	aq = v
	ar = I
	as = J
	at = K
	au = L
b:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	R = b
	aC = l
	bc = g
	bd = ap
	be = aq
	bf = ar
	aD = as
	bg = at
	aE = au
D:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(t == 3) != 0 {
		goto E
	}
	bq = R
F:
	dj = m.G1
	if dj == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 48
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
	bG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bw
	o = bH
	l = bx
	g = by
	aN = bz
	aO = bA
	ag = bB
	w = bC
	x = bD
	r = bE
	p = bF
	s = bG
	goto g
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = af
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ae
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 48
	m.StepsLeft = d
	return 0
h:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	t = bO
	goto i
j:
	aP = m.G0
	aQ = aP - 48
	m.G0 = aQ
	c = aQ
	ah = aP
	goto k
l:
	aS = 1
	m.StepsLeft = d - 1
	bR = Fn12016(m, b, o, aS)
	a = m.M
	d = m.StepsLeft
	bS = m.G1
	if bS == aS {
		V = b
		W = l
		X = g
		Y = ah
		Z = ag
		aa = w
		ab = x
		ac = r
		ad = p
		ae = s
		af = 0
		goto a
	}
	q = bR
	goto m
n:
	y = ah
	goto o
p:
	if y != 0 {
		aU = y
		aV = q
		ai = w
		D = x
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = b + 4
	A = bW
	B = bV
	C = b + 276
	goto q
r:
	m.StepsLeft = d - 1
	Fn11569(m, z, C, B, A, 295)
	a = m.M
	d = m.StepsLeft
	aT = 1
	bY = m.G1
	if bY == aT {
		V = b
		W = l
		X = g
		Y = z
		Z = A
		aa = B
		ab = C
		ac = r
		ad = p
		ae = s
		af = aT
		goto a
	}
	goto s
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	u = base.B2i32(b0 != 45)
	aj = 0
	goto v
w:
	if u != 0 {
		ap = u
		Q = aj
		aq = ai
		ar = D
		as = r
		at = p
		au = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+8)))
	F = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ak = b + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if F != b2 {
		goto H
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if E == b3 {
		b4 = *(*int32)(unsafe.Add(a, uint32(b+40)))
		ap = u
		Q = b4
		aq = F
		ar = D
		as = E
		at = p
		au = ak
		goto b
	}
H:
	G = b + 40
	H = b + 364
	v = F
	I = b + 4
	J = E
	K = E - F
	L = ak
	goto x
y:
	b6 = m.G1
	if b6 == 2 {
		goto I
	}
	O = I
	al = H
	am = v
	an = K
J:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto K
	}
	aW = 0
L:
	if base.B2i32(cf == 0)|base.B2i32(aW == 0) != 0 {
		goto M
	}
	aY = O
N:
	cp = m.G1
	if cp == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cz = m.G1
	if cz == 1 {
		V = b
		W = l
		X = g
		Y = G
		Z = H
		aa = v
		ab = I
		ac = J
		ad = K
		ae = L
		af = 2
		goto a
	}
	ao = aZ
	goto z
I:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	cc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cb
	al = cc
	am = cd
	an = ce
	goto J
P:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aX
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = an
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	aZ = 0
	goto c
K:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aW = cm
	goto L
M:
	aX = 0
	m.StepsLeft = d - 1
	cn = Fn11557(m, O, al, am, an, aX)
	a = m.M
	d = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto P
	}
	aY = cn
	goto N
O:
	aZ = aY
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+36))) = J
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	goto B
C:
	a0 = b + 28
	cC = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cC + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto Q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+172)))
	a6 = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(g+a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o+a6)))
	a9 = aw
	ba = a7 - (a8 + aw)
	ax = a5 - aw
	ay = a5
	az = a8
	aA = a7
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	bb = 8
	cE = *(*int32)(unsafe.Add(a, uint32(l+bb)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cE - ay
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA - aB
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB - a9
	dt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = dv
	R = c + 16
	aC = c + bb
	bc = aB
	bd = ax
	be = ay
	bf = az
	aD = a1
	bg = aA
	aE = cD
	goto D
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	a4 = av - a3
	a9 = a3
	ba = a2 - av
	ax = a4
	ay = av
	az = a4
	aA = a2
	goto R
E:
	S = 0
	cG = m.G1
	if cG == 2 {
		goto S
	}
	T = aE
	aF = aD
	aG = S
	aH = R
	aI = o
	aJ = Q
	aK = aC
	aL = c
	bh = S
T:
	cU = m.G1
	if cU == 2 {
		goto U
	}
	bi = S
V:
	c1 = m.G1
	if c1 == 0 {
		goto W
	}
	n = bh
	bk = S
X:
	c2 = m.G1
	if c2 == 0 {
		goto Y
	}
Z:
	c4 = m.G1
	bn = 0
	if base.B2i32(c4 == bn)|base.B2i32(bi == bn) != 0 {
		goto aa
	}
	bo = n
ab:
	h = bo
ac:
	c7 = m.G1
	if c7 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	di = m.G1
	if di == 1 {
		V = R
		W = aC
		X = bc
		Y = bd
		Z = Q
		aa = be
		ab = bf
		ac = aD
		ad = bg
		ae = aE
		af = 3
		goto a
	}
	bq = bp
	goto F
S:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 36
	cK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = cL
	aF = cT
	aG = cM
	aH = cN
	aI = cO
	aJ = cP
	aK = cQ
	aL = cR
	bh = cS
	goto T
ae:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = n
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 36
	bp = 0
	goto d
U:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bi = c0
	goto V
W:
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	n = bj
	bk = base.B2i32(bj == 0)
	goto X
Y:
	if bk != 0 {
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bl = c3 - aM
	bm = n + aM
	U = (-12 - bm) & 3
	if uint32(bl) < uint32(U) {
		goto e
	}
	if !(uint32(bl-U) < 40) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = U + aM + 40
		h = U + (bm + 12)
		goto ac
	}
e:
	goto Z
aa:
	m.StepsLeft = d - 1
	c5 = Fn11503(m, T, 40, 4)
	a = m.M
	d = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ae
	}
	bo = c5
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aF
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aG)
	c8 = 37
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(c8)
	dw = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dy
	bp = h
	goto d
G:
	m.G0 = c + 48
	m.StepsLeft = d
	return bq
}
func Fn12045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11612(m, v, w, e)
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
	b9 = Fn11503(m, F, 40, 4)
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
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16870322
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(p))) = 16953330
	V = p
	goto ab
ac:
	m.StepsLeft = c - 1
	cG = Fn12569(m, 20085776, 17012994, V)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ag
	}
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn12422(m)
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
func Fn12245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[87]))))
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
	bd = Fn8846(m, p, k, j)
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
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[88]))))
	af = d + bk
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[88]))))
	ag = bm + af
H:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[88]))))
	ah = ag + bo
G:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[88]))))
	ai = ah + bq
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[88]))))
	aj = ai + bs
E:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[89]))))
	ak = bu + aj
D:
	H = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae-H))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(H)%32))+uint32(_consts[88]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(H)%32))+uint32(_consts[89]))))
	am = bw + (bx + ak)
	if 7474 < uint32(am) {
		h = e
		goto a
	}
	an = am << 2
	v = int32(*(*int16)(unsafe.Add(a, uint32(an)+uint32(_consts[90]))))
	if v < 0 {
		h = e
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[91]))))
	if by != al {
		h = e
		goto a
	}
	ao = c | 1
	ap = v + 19912701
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+19912700+d))))
	if bA != 0 {
		h = e
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[92]))))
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
func Fn12559(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a0, a1, a2, a3, a4, r, a5, a6, a7, a8, ar, as, W, X, a9 int32
	var ba, bb, bc, bd, be, bf, g, bg, at, x, Y, bh, au, av, c, aw int32
	var Z, bi, ax, bj, y, aa, bk, bl, z, bm, ay, ab, bn, bo, az, aA int32
	var bp, aB, aC, A, s, t, bq, br, B, bs, ac, bt, ad, bu, ae, aD int32
	var aE, aF, C, o, bv, aG, D, d, bw, bx, by, E, bz, bA, F, bB int32
	var aH, bC, bD, aI, aJ, bE, af, G, bF, H, ag, bG, aK, bH, ah, u int32
	var bI, aL, I, e, bJ, bK, bL, J, bM, bN, K, bO, aM, bP, bQ, aN int32
	var aO, bR, ai, L, bS, N, aj, bT, aP, bU, ak, O, bV, aQ, al, f int32
	var bW, bX, bY, P, bZ, b0, Q, b1, aR, b2, b3, aS, aT, b4, aU, am int32
	var b5, an, aV, b6, aW, b7, h, i, j, k, l, b8, b9, ca, cb, cc int32
	var cd, v, ce, cf, cg int32
	var ch, ao, R, S, ci, aX, ap, w, T, cj, aY, p, U, ck, aZ, V int64
	var aq, cl, n int64
	_ = cl
	q = 0
	a0 = m.G1
	if a0 == 2 {
		goto e
	}
	ar = q
	as = q
	ao = 0
	W = q
	X = q
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	g = q
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	x = ar
	Y = as
j:
	bh = m.G1
	if x != 0 {
		goto k
	}
	au = 1
l:
	if au != 0 {
		goto m
	}
	aE = x
	aF = Y
	w = ao
	C = W
	o = X
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	D = aE
	d = aF
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	E = D
r:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	F = E
t:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	aI = F
v:
	aJ = aI
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	H = aJ
	T = w
	ag = C
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	aY = T
A:
	ah = H
	p = aY
	u = ag
c:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	I = ah
	e = d
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	J = I
E:
	bM = m.G1
	if bM == 0 {
		goto F
	}
	K = J
G:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	aN = K
I:
	aO = aN
J:
	bR = m.G1
	if bR == 0 {
		goto K
	}
	N = aO
	U = p
	aj = u
L:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	aZ = U
N:
	ak = N
	V = aZ
	O = aj
d:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	al = ak
	f = e
P:
	bW = m.G1
	if bW == 0 {
		goto Q
	}
	P = al
R:
	bZ = m.G1
	if bZ == 0 {
		goto S
	}
	Q = P
T:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
	aS = Q
V:
	aT = aS
W:
	b4 = m.G1
	if b4 == 0 {
		goto X
	}
	an = aT
	aq = V
	aV = O
Y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 7) != 0 {
		goto Z
	}
b:
	m.StepsLeft = b
	return
e:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ch = *(*int64)(unsafe.Add(a, uint32(r)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ar = a5
	as = a8
	ao = ch
	W = a6
	X = a7
	goto f
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = l
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
	m.StepsLeft = b
	return
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	g = bf
	goto h
i:
	at = *(*int32)(unsafe.Add(a, _consts[93]))
	x = base.B2i32(at == 0)
	Y = at
	goto j
k:
	au = bh
	goto l
m:
	av = x
	c = Y
	R = ao
	aw = W
	Z = X
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto ab
	}
	y = av
	aa = aw
ac:
	bk = m.G1
	if bk == 0 {
		goto ad
	}
	z = y
ae:
	bm = m.G1
	ay = 0
	if base.B2i32(bm == ay)|base.B2i32(g == ay) != 0 {
		goto af
	}
	az = z
ag:
	aA = az
ah:
	bp = m.G1
	if bp == 0 {
		goto ai
	}
	A = aA
	s = aa
	t = Z
aj:
	bq = m.G1
	if bq == 0 {
		goto ak
	}
	B = A
	S = R
al:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto am
	}
	aX = S
an:
	ad = B
	ap = aX
ao:
	bu = m.G1
	if bu == 0 {
		goto ap
	}
	aD = c
aq:
	aE = ad
	aF = aD
	w = ap
	C = s
	o = t
	goto n
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = base.B2i32(ax == bj)
	aa = ax
	goto ac
ad:
	if y != 0 {
		aA = y
		goto ah
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	z = bl
	goto ae
af:
	ab = 0
	m.StepsLeft = b - 1
	bn = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, ab)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		h = z
		i = c
		n = R
		j = aa
		k = Z
		l = ab
		goto a
	}
	az = bn
	goto ag
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = aB
	s = aC
	t = base.B2i32(aB == aC)
	goto aj
ak:
	if t != 0 {
		ad = A
		ap = R
		goto ao
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	B = br
	S = base.I64_extend_i32_s(A - s)
	goto al
am:
	ac = 1
	m.StepsLeft = b - 1
	ci = m.T0[B].(func(*base.Module, int32, int64, int32) int64)(m, c, S, ac)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == ac {
		h = B
		i = c
		n = S
		j = s
		k = t
		l = ac
		goto a
	}
	aX = ci
	goto an
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ae != 0 {
		av = ad
		c = ae
		R = ap
		aw = s
		Z = t
		goto aa
	}
	aD = ae
	goto aq
o:
	aG = *(*int32)(unsafe.Add(a, _consts[94]))
	D = base.B2i32(aG == 0)
	d = aG
	goto p
q:
	if D != 0 {
		ah = D
		p = w
		u = C
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = base.B2i32(bx == by)
	goto r
s:
	if E != 0 {
		aJ = E
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	F = bA
	goto t
u:
	aH = 0
	m.StepsLeft = b - 1
	bC = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, d, aH, aH)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = F
		i = d
		n = w
		j = C
		k = o
		l = 2
		goto a
	}
	aI = bC
	goto v
x:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af == G {
		ah = af
		p = w
		u = G
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	H = bF
	T = base.I64_extend_i32_s(af - G)
	ag = G
	goto y
z:
	aK = 1
	m.StepsLeft = b - 1
	cj = m.T0[H].(func(*base.Module, int32, int64, int32) int64)(m, d, T, aK)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == aK {
		h = H
		i = d
		n = T
		j = ag
		k = o
		l = 3
		goto a
	}
	aY = cj
	goto A
B:
	aL = *(*int32)(unsafe.Add(a, _consts[95]))
	I = base.B2i32(aL == 0)
	e = aL
	goto C
D:
	if I != 0 {
		ak = I
		V = p
		O = u
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	J = base.B2i32(bK == bL)
	goto E
F:
	if J != 0 {
		aO = J
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	K = bN
	goto G
H:
	aM = 0
	m.StepsLeft = b - 1
	bP = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, e, aM, aM)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = K
		i = e
		n = p
		j = u
		k = o
		l = 4
		goto a
	}
	aN = bP
	goto I
K:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == L {
		ak = ai
		V = p
		O = L
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	N = bS
	U = base.I64_extend_i32_s(ai - L)
	aj = L
	goto L
M:
	aP = 1
	m.StepsLeft = b - 1
	ck = m.T0[N].(func(*base.Module, int32, int64, int32) int64)(m, e, U, aP)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aP {
		h = N
		i = e
		n = U
		j = aj
		k = o
		l = 5
		goto a
	}
	aZ = ck
	goto N
O:
	aQ = *(*int32)(unsafe.Add(a, _consts[96]))
	al = base.B2i32(aQ == 0)
	f = aQ
	goto P
Q:
	if al != 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	P = base.B2i32(bX == bY)
	goto R
S:
	if P != 0 {
		aT = P
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Q = b0
	goto T
U:
	aR = 0
	m.StepsLeft = b - 1
	b2 = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, f, aR, aR)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		h = Q
		i = f
		n = V
		j = O
		k = o
		l = 6
		goto a
	}
	aS = b2
	goto V
X:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aU == am {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	an = b5
	aq = base.I64_extend_i32_s(aU - am)
	aV = am
	goto Y
Z:
	aW = 1
	m.StepsLeft = b - 1
	cl = m.T0[an].(func(*base.Module, int32, int64, int32) int64)(m, f, aq, aW)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == aW {
		h = an
		i = f
		n = aq
		j = aV
		k = o
		l = 7
		goto a
	}
	goto b
	goto b
}
