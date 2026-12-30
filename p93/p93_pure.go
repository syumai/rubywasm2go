package p93

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p83"
	"math"
	"unsafe"
)

func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cM, cN, cO, cP, cQ, p, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, i, K, b1, aM, aN, b2, aO, bf, d, e, c1, c2, c3, c4, c5 int32
	var c6, c7, q, c8, c9, b3, an, j, da, db, bg, b4, dc, dd, de, df int32
	var c, aP, l, aQ, f, g, dg, b5, dh, di, bh, dj, aR, dk, dl, aS int32
	var aT, dm, dn, b6, do, aU, dp, dq, aV, aW, dr, ds, dt, aX, du, b7 int32
	var aY, aZ, r, dv, dw, dx, dy, b8, s, dz, b9, a0, ao, dA, dB, dC int32
	var dD, ca, n, dE, cb, dF, dG, dH, dI, dJ, bi, dK, dL, h, cc, dM int32
	var dN, dO, dP, dQ, dR, dS, Q, dT, bj, dU, dV, cd, ce, bk, dW, cf int32
	var dX, dY, cg, dZ, d0, R, d1, d2, ch, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ci, ec, ed, cj, ee, ap, aq, ef, eg, eh, ei, ej, ek, bl int32
	var el, em, en, eo, ep, a1, eq, ck, cl, cm, bm, bn, er, ar, es, et int32
	var eu, ev, ew, as, ex, ey, ez, eA, eB, at, S, cn, co, bo, eC, eD int32
	var eE, eF, eG, eH, eI, a2, eJ, eK, cp, eL, eM, bp, L, eN, a3, eO int32
	var cq, eP, eQ, a4, eR, eS, a5, eT, eU, cr, eV, bq, eW, eX, eY, br int32
	var bs, bt, eZ, cs, e0, e1, e2, bu, bv, bw, bx, by, e3, e4, e5, e6 int32
	var e7, e8, au, e9, fa, fb, fc, fd, bz, fe, a6, ff, av, fg, fh, ct int32
	var fi, fj, bA, fk, bB, cu, fl, a7, a8, cv, cw, cx, a9, aw, fm, fn int32
	var N, ax, fo, fp, fq, ba, ay, bb, fr, fs, cy, cz, T, U, cA, cB int32
	var bC, bD, ft, V, W, X, Y, Z, aa, fu, fv, fw, bc, fx, cC, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, fy, cD, ab, ac, O, ad, ae, af int32
	var ag, ah, ai, fz, bd, bE, bF, bG, bH, bI, bJ, bK, bL, fA, fB, fC int32
	var fD, fE, fF, bM, fG, fH, fI, be, bN, bO, fJ, fK, fL, fM, fN, fO int32
	var fP, bP, fQ, cE, fR, fS, bQ, fT, cF, fU, fV, cG, cH, fW, fX, fY int32
	var fZ, f0, f1, bR, f2, f3, f4, f5, f6, v, w, x, y, z, A, B int32
	var C, D, E, f7, f8, f9, ga, gb, gc, t, gd, ge, gf int32
	var cI, gg, gh, o, k, gi, P, gj, gk, bS, bT, gl, bU, bV, cJ, gm float64
	var aI, aj, F, aJ, bW, bX, cK, G, bY, aK, gn, gp, gq, cL, u, ak float64
	var aL, al, am, bZ, b0, H, I float64
	_ = e0
	J = 0
	cI = float64(0)
	cM = m.G1
	if cM == 2 {
		goto o
	}
	i = l0
	K = l1
	b1 = l2
	aM = J
	aN = J
	b2 = J
	aO = J
	o = cI
	k = cI
	bf = J
	d = J
	e = J
p:
	c1 = m.G1
	if c1 == 2 {
		goto q
	}
	q = J
r:
	c8 = m.G1
	if c8 == 0 {
		goto s
	}
	an = b1
	j = b2
t:
	da = m.G1
	if da == 0 {
		goto u
	}
	c = K
	aP = an
	l = aM
	aQ = aN
	f = aO
	g = bf
v:
	dg = m.G1
	b5 = 0
	if base.B2i32(dg == b5)|base.B2i32(q == b5) != 0 {
		goto w
	}
	bh = aQ
x:
	dj = m.G1
	if dj != 0 {
		goto y
	}
	aR = base.B2i32(bh&-3 == 0)
z:
	dk = m.G1
	if dk == 0 {
		goto A
	}
	aS = aP
	aT = aR
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(q == 1) != 0 {
		goto C
	}
	aU = aT
D:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	aV = aS
	aW = aU
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto G
	}
	aX = aW
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	aY = i
	aZ = aV
	r = aX
J:
	dv = m.G1
	if dv|aY != 0 {
		goto K
	}
	s = l >> 1
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	a0 = aZ
	ao = l
N:
	dA = m.G1
	if dA|a0 != 0 {
		goto O
	}
	n = f >> 1
P:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(q == 5) != 0 {
		goto Q
	}
	F = o
R:
	ep = m.G1
	if ep != 0 {
		goto S
	}
	a1 = base.F64_ne(F, F)
T:
	eq = m.G1
	if eq == 0 {
		goto U
	}
	bn = a1
	bX = k
V:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(q == 6) != 0 {
		goto W
	}
X:
	fd = m.G1
	if fd != 0 {
		goto Y
	}
	cK = float64(0)
Z:
	bz = bn
	G = cK
	bY = bX
h:
	fe = m.G1
	if fe == 0 {
		goto aa
	}
	a6 = bz
	aK = bY
ab:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	av = a6
ad:
	fg = m.G1
	if fg == 0 {
		goto ae
	}
af:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(q == 7) != 0 {
		goto ag
	}
	bA = av
ah:
	fk = m.G1
	if fk == 0 {
		goto ai
	}
	cu = bA
aj:
	fl = m.G1
	if fl == 0 {
		goto ak
	}
	cw = cu
	cx = f
	cL = aK
al:
	a9 = cw
	aw = cx
	u = cL
f:
	fm = m.G1
	if fm == 0 {
		goto am
	}
	N = a9
	ax = aw
an:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(q == 8) != 0 {
		goto ao
	}
ap:
	fq = m.G1
	if fq == 0 {
		goto aq
	}
	bC = N
	bD = ax
	ak = u
i:
	ft = m.G1
	if ft == 0 {
		goto ar
	}
	V = bC
	W = r
	X = bD
	Y = g
	Z = d
	aa = e
as:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(q == 9) != 0 {
		goto at
	}
	bc = s
au:
	fx = m.G1
	if fx == 0 {
		goto av
	}
	az = bc
	aA = c
	aB = n
	aC = V
	aD = W
	aE = X
	aL = ak
	aF = Y
	aG = Z
	aH = aa
e:
	fy = m.G1
	if fy != 0 {
		goto aw
	}
	cD = 0
ax:
	ab = az
	ac = aA
	O = cD
	ad = aC
	ae = aD
	af = aE
	al = G
	am = aL
	ag = aF
	ah = aG
	ai = aH
c:
	fz = m.G1
	if fz == 0 {
		goto ay
	}
	bd = ab
	bE = ac
	bF = O
	bG = ad
	bH = ae
	bI = af
	bZ = al
	b0 = am
	bJ = ag
	bK = ah
	bL = ai
j:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(q == 10) != 0 {
		goto az
	}
aA:
	f6 = m.G1
	if f6 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 56
	cQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(p)+24))
	gg = *(*float64)(unsafe.Add(a, uint32(p)+28))
	gh = *(*float64)(unsafe.Add(a, uint32(p)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = cR
	K = c0
	b1 = cS
	aM = cT
	aN = cU
	b2 = cV
	aO = cW
	o = gg
	k = gh
	bf = cX
	d = cY
	e = cZ
	goto p
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = E
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(gc)))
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
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 56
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
	q = c7
	goto r
s:
	c9 = m.G0
	b3 = c9 - 32
	m.G0 = b3
	an = base.B2i32(i < 3)
	j = b3
	goto t
u:
	if an != 0 {
		bd = i
		bE = K
		bF = an
		bG = aM
		bH = aN
		bI = aO
		bZ = o
		b0 = k
		bJ = bf
		bK = d
		bL = e
		goto j
	}
	if i == 3 {
		goto aC
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bg = db
	b4 = base.B2i32(i == 4)
aD:
	if b4 == 0 {
		bd = i
		bE = K
		bF = an
		bG = aM
		bH = aN
		bI = aO
		bZ = o
		b0 = k
		bJ = bg
		bK = d
		bL = e
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*int32)(unsafe.Add(a, uint32(K)))
	c = df
	aP = 0
	l = dd
	aQ = de
	f = dc
	g = bg
	goto v
aC:
	bg = 2
	b4 = 1
	goto aD
w:
	m.StepsLeft = b - 1
	dh = Fn7598(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		v = i
		w = c
		x = aP
		y = l
		z = aQ
		A = f
		H = o
		I = k
		B = g
		C = d
		D = e
		E = 0
		goto a
	}
	bh = dh
	goto x
y:
	aR = bh
	goto z
A:
	if aR != 0 {
		ab = i
		ac = c
		O = aP
		ad = l
		ae = aR
		af = f
		al = o
		am = k
		ag = g
		ah = d
		ai = e
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = 0
	aT = dl
	goto B
C:
	m.StepsLeft = b - 1
	dn = Fn7598(m, l, aT)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	do = m.G1
	if do == b6 {
		v = i
		w = c
		x = aS
		y = l
		z = aT
		A = f
		H = o
		I = k
		B = g
		C = d
		D = e
		E = b6
		goto a
	}
	aU = dn
	goto D
E:
	if aU&-3 == 0 {
		ab = i
		ac = c
		O = aS
		ad = l
		ae = aU
		af = f
		al = o
		am = k
		ag = g
		ah = d
		ai = e
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = 0
	aW = dq
	goto F
G:
	m.StepsLeft = b - 1
	ds = Fn7598(m, f, aW)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		v = i
		w = c
		x = aV
		y = l
		z = aW
		A = f
		H = o
		I = k
		B = g
		C = d
		D = e
		E = 2
		goto a
	}
	aX = ds
	goto H
I:
	b7 = base.B2i32(aX&-3 == 0)
	if aX&-3 == 0 {
		ab = i
		ac = c
		O = aV
		ad = l
		ae = b7
		af = f
		al = o
		am = k
		ag = g
		ah = d
		ai = e
		goto c
	}
	aY = base.B2i32(l&1 == 0)
	aZ = base.B2i32(i == 3)
	r = b7
	goto J
K:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(q == 3) != 0 {
		goto aE
	}
	b8 = aY
aF:
	s = b8
	goto L
aE:
	m.StepsLeft = b - 1
	dx = Fn7407(m, l)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		v = aY
		w = c
		x = aZ
		y = l
		z = r
		A = f
		H = o
		I = k
		B = g
		C = d
		D = e
		E = 3
		goto a
	}
	b8 = dx
	goto aF
M:
	if aZ != 0 {
		goto aG
	}
	b9 = g
aH:
	a0 = base.B2i32(f&1 == 0)
	ao = b9
	goto N
aG:
	b9 = 4598323
	goto aH
O:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(q == 4) != 0 {
		goto aI
	}
	ca = a0
aJ:
	n = ca
	goto P
aI:
	m.StepsLeft = b - 1
	dC = Fn7407(m, f)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		v = s
		w = c
		x = a0
		y = ao
		z = r
		A = f
		H = o
		I = k
		B = g
		C = d
		D = e
		E = 4
		goto a
	}
	ca = dC
	goto aJ
Q:
	cb = 0
	dF = m.G1
	if dF == 2 {
		goto aK
	}
	h = ao
	cc = cb
	P = float64(0)
aL:
	dM = m.G1
	if dM == 2 {
		goto aM
	}
	Q = cb
aN:
	dT = m.G1
	if dT != 0 {
		goto aO
	}
	bj = base.B2i32(h == 0)
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	bk = bj
aR:
	dW = m.G1
	cf = 0
	if base.B2i32(dW == cf)|base.B2i32(Q == cf) != 0 {
		goto aS
	}
aT:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
	cg = bk
aV:
	dZ = m.G1
	if dZ == 0 {
		goto aW
	}
	R = cg
aX:
	d1 = m.G1
	if d1 == 0 {
		goto aY
	}
aZ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(Q == 1) != 0 {
		goto a0
	}
	bS = P
a1:
	d4 = m.G1
	if d4 == 0 {
		goto a2
	}
	bT = bS
a3:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(Q == 2) != 0 {
		goto a4
	}
	bU = bT
a5:
	d7 = m.G1
	if d7 == 0 {
		goto a6
	}
	bV = bU
a7:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(Q == 3) != 0 {
		goto a8
	}
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	cJ = bV
bb:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(Q == 4) != 0 {
		goto bc
	}
	cj = h
bd:
	ee = m.G1
	if ee == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eo = m.G1
	if eo == 1 {
		v = s
		w = c
		x = n
		y = ao
		z = r
		A = f
		H = o
		I = k
		B = g
		C = d
		D = e
		E = 5
		goto a
	}
	F = aj
	goto R
aK:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bi)))
	gi = *(*float64)(unsafe.Add(a, uint32(bi)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	h = dK
	cc = dL
	P = gi
	goto aL
d:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aq
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = h
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ap
	*(*float64)(unsafe.Add(a, uint32(bl)+8)) = aI
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	aj = float64(0)
	goto b
aM:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	Q = dS
	goto aN
aO:
	bj = cc
	goto aP
aQ:
	if bj == 0 {
		goto bf
	}
bg:
	cd = 0
	ce = base.B2i32(h&1 == cd)
	if ce == cd {
		goto bh
	}
	bk = ce
	goto aR
bf:
	dV = base.B2i32(h&3 == 0)
	if h&3 == 0 {
		cg = dV
		goto aV
	}
	goto bg
bh:
	aj = base.F64_convert_i32_s(h >> 1)
	goto b
aS:
	m.StepsLeft = b - 1
	Fn5098(m, h, 25187701)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		ap = bk
		aI = P
		aq = 0
		goto d
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	R = d0&31 - 4
	goto aX
aY:
	switch R {
	case 0:
		goto bi
	case 1:
		bV = P
		goto a7
	default:
		cJ = P
		goto bb
	case 6:
	case 11:
		bT = P
		goto a3
	}
	goto aZ
bi:
	gj = *(*float64)(unsafe.Add(a, uint32(h+12)))
	aj = gj
	goto b
a0:
	m.StepsLeft = b - 1
	gk = Fn4233(m, h)
	a = m.M
	b = m.StepsLeft
	ch = 1
	d3 = m.G1
	if d3 == ch {
		ap = R
		aI = P
		aq = ch
		goto d
	}
	bS = gk
	goto a1
a2:
	aj = bS
	goto b
a4:
	m.StepsLeft = b - 1
	gl = Fn7645(m, h)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		ap = R
		aI = bT
		aq = 2
		goto d
	}
	bU = gl
	goto a5
a6:
	aj = bU
	goto b
a8:
	m.StepsLeft = b - 1
	Fn5098(m, h, 25187701)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		ap = R
		aI = bV
		aq = 3
		goto d
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ci = 4
	m.StepsLeft = b - 1
	ec = Fn7622(m, h, ci, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ap = R
		aI = cJ
		aq = ci
		goto d
	}
	cj = ec
	goto bd
be:
	gm = *(*float64)(unsafe.Add(a, uint32(cj+12)))
	aj = gm
	goto b
S:
	a1 = ao
	goto T
U:
	if a1 != 0 {
		bm = a1
		bW = k
		goto k
	}
	aJ = base.F64_abs(F)
	ck = base.F64_eq(aJ, math.Float64frombits(uint64(0x7ff0000000000000)))
	if ck != 0 {
		bz = ck
		G = F
		bY = aJ
		goto h
	}
	cl = base.F64_lt(F, float64(2.298874e+06))
	if cl != 0 {
		bm = cl
		bW = aJ
		goto k
	}
	cm = base.B2i32(base.F64_gt(F, float64(2.426355e+06)) == 0)
	if base.F64_gt(F, float64(2.426355e+06)) == 0 {
		bz = cm
		G = F
		bY = aJ
		goto h
	}
	bm = cm
	bW = aJ
k:
	bn = bm
	bX = bW
	goto V
W:
	ar = 0
	es = m.G1
	if es == 2 {
		goto bj
	}
	at = 25288944
	S = ar
	cn = ar
	co = ar
	bo = ar
bk:
	eC = m.G1
	if eC == 2 {
		goto bl
	}
	a2 = ar
bm:
	eJ = m.G1
	if eJ == 0 {
		goto bn
	}
	bp = cn
	L = co
bo:
	eN = m.G1
	if eN == 0 {
		goto bp
	}
	a3 = bp
bq:
	eO = m.G1
	cq = 0
	if base.B2i32(eO == cq)|base.B2i32(a2 == cq) != 0 {
		goto br
	}
	a4 = a3
bs:
	eR = m.G1
	if eR == 0 {
		goto bt
	}
	a5 = bo
bu:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(a2 == 1) != 0 {
		goto bv
	}
	bq = S
bw:
	eW = m.G1
	if eW == 0 {
		goto bx
	}
	br = at
	bs = bq
	bt = a4
by:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(a2 == 2) != 0 {
		goto bz
	}
l:
	e2 = m.G1
	if e2 == 0 {
		goto bA
	}
m:
	fc = m.G1
	if fc == 1 {
		v = s
		w = c
		x = n
		y = bn
		z = r
		A = f
		H = F
		I = bX
		B = g
		C = d
		D = e
		E = 6
		goto a
	}
	goto X
bj:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 20
	ew = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	ey = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(as)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(as)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = ex
	S = eB
	cn = ey
	co = ez
	bo = eA
	goto bk
g:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = by
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bu
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bx
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	goto m
bl:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	a2 = eI
	goto bm
bn:
	eK = m.G0
	cp = eK - 16
	m.G0 = cp
	m.StepsLeft = b - 1
	eL = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bp = base.B2i32(eM&-3 == 0)
	L = cp
	goto bo
bp:
	if bp != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = S
	a3 = L + 8
	goto bq
br:
	m.StepsLeft = b - 1
	eP = Fn11098(m, a3)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		bu = at
		bv = S
		bw = a3
		bx = bo
		by = 0
		goto g
	}
	a4 = eP
	goto bs
bt:
	eS = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a5 = eS
	goto bu
bv:
	m.StepsLeft = b - 1
	eU = Fn5044(m, 0, a4, a5, at, S)
	a = m.M
	b = m.StepsLeft
	cr = 1
	eV = m.G1
	if eV == cr {
		bu = at
		bv = S
		bw = a4
		bx = a5
		by = cr
		goto g
	}
	bq = eU
	goto bw
bx:
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bq
	eY = *(*int32)(unsafe.Add(a, _consts[2]))
	br = eX
	bs = eY
	bt = L + 12
	goto by
bz:
	cs = 1
	m.StepsLeft = b - 1
	e0 = Fn10953(m, br, bs, cs, bt)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == cs {
		bu = br
		bv = bs
		bw = bt
		bx = a5
		by = 2
		goto g
	}
	goto l
bA:
	m.G0 = L + 16
	goto m
Y:
	cK = F
	goto Z
aa:
	a6 = base.F64_eq(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
	aK = G
	goto ab
ac:
	if a6 != 0 {
		a9 = a6
		aw = f
		u = aK
		goto f
	}
	av = c & 1
	goto ad
ae:
	if av != 0 {
		cu = av
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto af
ag:
	ct = 1
	m.StepsLeft = b - 1
	fi = Fn10834(m, c, 60, ct, j)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == ct {
		v = s
		w = c
		x = n
		y = av
		z = r
		A = f
		H = G
		I = aK
		B = g
		C = d
		D = e
		E = 7
		goto a
	}
	bA = fi
	goto ah
ai:
	if bA != 0 {
		goto bB
	}
	bB = 28476184
bC:
	gn = *(*float64)(unsafe.Add(a, uint32(bB)))
	a9 = bB
	aw = f
	u = gn
	goto f
bB:
	bB = 28476176
	goto bC
ak:
	a7 = c >> 1
	a8 = base.B2i32(1581 < a7)
	if a8 == 0 {
		goto bD
	}
	cv = base.B2i32(uint32(a7) < 1931)
	if uint32(a7) < 1931 {
		bC = cv
		bD = a8
		ak = aK
		goto i
	}
	gq = *(*float64)(unsafe.Add(a, _consts[3]))
	cw = cv
	cx = a8
	cL = gq
	goto al
bD:
	gp = *(*float64)(unsafe.Add(a, _consts[4]))
	a9 = a7
	aw = a8
	u = gp
	goto f
am:
	fn = base.B2i32(base.F64_lt(u, float64(0)) == 0)
	if base.F64_lt(u, float64(0)) == 0 {
		bC = fn
		bD = aw
		ak = u
		goto i
	}
	N = j + 28
	ax = j + 24
	goto an
ao:
	m.StepsLeft = b - 1
	Fn467(m, c, float64(-1), N, ax)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		v = s
		w = c
		x = n
		y = N
		z = r
		A = ax
		H = G
		I = u
		B = g
		C = d
		D = e
		E = 8
		goto a
	}
	goto ap
aq:
	if s < 0 {
		goto bE
	}
	ba = s
bF:
	if uint32(ba-13) < 4294967284 {
		az = ba
		aA = c
		aB = n
		aC = N
		aD = r
		aE = ax
		aL = u
		aF = g
		aG = d
		aH = e
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bb = base.I32_rem_s(ay, int32(100))
	if ay&3 == 0 {
		goto bG
	}
bH:
	if ay < 0 {
		goto bI
	}
	fs = base.I32_rem_u_s(ay, int32(400))
	cy = fs
bJ:
	cz = base.B2i32(cy == 0)
bK:
	T = *(*int32)(unsafe.Add(a, uint32(cz*52+ba<<2)+uint32(_consts[5])))
	if n < 0 {
		goto bL
	}
	U = n
bM:
	cA = base.B2i32(U <= 0)
	if U <= 0 {
		az = U
		aA = T
		aB = cA
		aC = N
		aD = r
		aE = bb
		aL = u
		aF = g
		aG = d
		aH = e
		goto e
	}
	cB = base.B2i32(T < U)
	if T < U {
		az = cB
		aA = T
		aB = cA
		aC = N
		aD = r
		aE = bb
		aL = u
		aF = g
		aG = d
		aH = e
		goto e
	}
	ab = cB
	ac = T
	O = 6
	ad = N
	ae = r
	af = bb
	al = G
	am = u
	ag = g
	ah = d
	ai = e
	goto c
bE:
	ba = s + 13
	goto bF
bG:
	if bb != 0 {
		cz = 1
		goto bK
	}
	goto bH
bI:
	fr = base.I32_rem_u_s(ay^-1, int32(400))
	cy = 399 - fr
	goto bJ
bL:
	U = n + T + 1
	goto bM
ar:
	V = j + 28
	W = j + 16
	X = j + 24
	Y = j + 20
	Z = j + 12
	aa = j + 8
	goto as
at:
	m.StepsLeft = b - 1
	fv = Fn468(m, c, s, n, G, V, X, Y, W, Z, aa)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		v = s
		w = c
		x = n
		y = V
		z = W
		A = X
		H = G
		I = ak
		B = Y
		C = Z
		D = aa
		E = 9
		goto a
	}
	bc = fv
	goto au
av:
	cC = base.B2i32(bc == 0)
	if bc == 0 {
		az = cC
		aA = c
		aB = n
		aC = V
		aD = W
		aE = X
		aL = ak
		aF = Y
		aG = Z
		aH = aa
		goto e
	}
	ab = cC
	ac = c
	O = 6
	ad = V
	ae = W
	af = X
	al = G
	am = ak
	ag = Y
	ah = Z
	ai = aa
	goto c
aw:
	cD = aB
	goto ax
ay:
	m.G0 = j + 32
	m.StepsLeft = b
	return O
az:
	fB = m.G1
	if fB == 2 {
		goto bN
	}
	be = bd
	bN = 3
	bO = 4
bO:
	fJ = m.G1
	if fJ == 2 {
		goto bP
	}
	bP = 0
bQ:
	fQ = m.G1
	cE = 0
	if base.B2i32(fQ == cE)|base.B2i32(bP == cE) != 0 {
		goto bR
	}
	bQ = be
bS:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(bP == 1) != 0 {
		goto bT
	}
bU:
	fV = m.G1
	if fV == 0 {
		goto bV
	}
bW:
	f5 = m.G1
	if f5 == 1 {
		v = bd
		w = bE
		x = bF
		y = bG
		z = bH
		A = bI
		H = bZ
		I = b0
		B = bJ
		C = bK
		D = bL
		E = 10
		goto a
	}
	goto aA
bN:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 12
	fF = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(bM)))
	fH = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	be = fG
	bN = fH
	bO = fI
	goto bO
n:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cH
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = cG
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bO
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 12
	goto bW
bP:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bP = fP
	goto bQ
bR:
	m.StepsLeft = b - 1
	fR = Fn10800(m, be, bN, bO)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		cG = be
		cH = 0
		goto n
	}
	bQ = fR
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5210(m, bQ)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fU = m.G1
	if fU == cF {
		cG = bQ
		cH = cF
		goto n
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn490(m *base.Module, l0 int32, l1 float64) int32 {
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
	bw = base.B2i32(W == 25600628)
	if W == 25600628 {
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
	Fn5076(m, ay, 25600628)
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
		X = 28506244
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
	bz = 28507740
aQ:
	X = bz
	goto c
aO:
	X = 28506240
	goto c
aN:
	X = 28506236
	goto c
aP:
	bz = 28506172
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
	aC = 25600628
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
	m.StepsLeft = b - 1
	bG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bG
	cU = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+328)))
	a7 = cW
	a8 = a6
	goto aX
aY:
	m.StepsLeft = b - 1
	cY = Fn5613(m, a7, a4, a5, aC)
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
	if aE == 25600628 {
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
	Fn5076(m, F, 25600628)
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
	if aG == 25600628 {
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
	Fn5076(m, I, 25600628)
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
	Fn5606(m, c, K)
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
	Fn5606(m, c, aJ)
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
	if aL == 25600628 {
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
	Fn5076(m, ac, 25600628)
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
	Fn472(m, aM, f)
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
	Fn5077(m, Q, 25261270)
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
	Fn5077(m, R, 25261270)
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
	Fn5077(m, S, 25261270)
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
	Fn5077(m, av, 25261270)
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
func Fn1828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, fX, fY, fZ, f0, f1, z, f2, f3, f4, f5, f6, f7, f8, f9, u int32
	var b0, an, dH, ao, w, dI, g, ga, gb, gc, gd, ge, gf, gg, i, gh int32
	var dJ, b1, V, ap, aq, gi, gj, dK, dL, b2, L, N, gk, ar, dM, b3 int32
	var b4, b5, gl, dN, gm, gn, b6, as, gp, dO, gq, a2, gr, c, a3, gs int32
	var b7, gt, gu, gv, gw, gx, dP, gy, gz, a4, dQ, gA, gB, gC, gD, gE int32
	var gF, gG, dR, gH, dS, O, dT, gI, gJ, gK, dU, gL, gM, b8, gN, dV int32
	var gO, gP, gQ, gR, gS, gT, gU, dW, gV, gW, gX, dX, dY, gY, b9, gZ int32
	var g0, ca, dZ, g1, g2, d0, d1, g3, t, a5, W, j, g4, d2, g5, d3 int32
	var d4, g6, cb, g7, h, g8, cc, X, g9, ha, d, hb, d5, d6, hc, hd int32
	var he, cd, ce, d7, d8, d9, ea, eb, a6, cf, cg, ec, ed, ch, ci, ee int32
	var ef, eg, eh, ei, ej, ek, cj, a7, a8, el, em, en, at, eo, a9, hf int32
	var au, ck, ep, ba, bb, cl, eq, er, es, av, bc, aw, Y, hg, et, hh int32
	var eu, hi, bd, cm, hj, cn, co, P, cp, cq, be, cr, hk, ev, ew, ex int32
	var ey, hl, hm, ez, bf, bg, bh, hn, cs, ho, hp, hq, hr, hs, bi, ht int32
	var hu, hv, hw, A, ax, eA, eB, hx, hy, hz, hA, hB, hC, hD, bj, hE int32
	var ct, hF, bk, Q, hG, eC, hH, hI, cu, hJ, Z, hK, eD, cv, hL, eE int32
	var ay, aa, bl, hM, eF, hN, hO, cw, hP, hQ, bm, hR, eG, hS, hT, bn int32
	var ab, eH, bo, hU, eI, cx, hV, hW, hX, eJ, hY, cy, cz, cA, cB, cC int32
	var hZ, h0, h1, h2, h3, h4, bp, h5, h6, h7, h8, h9, cD, bq, eK, cE int32
	var az, aA, ia, aB, ib, ic, id, ie, ig, aC, ih, ii, ij, ik, il, br int32
	var eL, eM, eN, eO, im, in, io, ip, iq, ir, is, bs, it, iu, eP, eQ int32
	var eR, cF, iv, iw, aD, aE, aF, bt, ix, eS, bu, iy, eT, iz, iA, aG int32
	var iB, eU, ac, eV, iC, eW, bv, iD, iE, eX, iF, ad, iG, cG, iH, bw int32
	var iI, iJ, cH, iK, iL, eY, iM, cI, cJ, cK, cL, iN, iO, iP, iQ, iR int32
	var iS, aH, iT, iU, iV, eZ, iW, ae, iX, iY, iZ, i0, cM, i1, bx, by int32
	var e0, af, e1, i2, e2, R, bz, i3, cN, bA, i4, i5, i6, cO, i7, cP int32
	var cQ, i8, e3, cR, i9, e4, e5, B, cS, e6, cT, ja, cU, f, jb, cV int32
	var ag, jc, jd, e, je, e7, e8, jf, jg, jh, cW, cX, e9, fa, fb, fc int32
	var fd, bB, cY, cZ, fe, ff, c0, c1, fg, fh, fi, fj, fk, fl, fm, c2 int32
	var bC, bD, fn, fo, fp, aI, fq, bE, ji, aJ, c3, fr, bF, bG, c4, fs int32
	var ft, fu, aK, bH, aL, ah, jj, fv, jk, fw, jl, bI, c5, jm, c6, c7 int32
	var S, bJ, ai, bK, aM, v, jn, fx, c8, c9, fy, T, bL, U, x, C int32
	var jo, fz, jp, aN, jq, jr, js, jt, ju, aO, jv, jw, jx, jy, jz, bM int32
	var fA, fB, fC, fD, jA, jB, jC, jD, jE, jF, jG, bN, jH, jI, fE, fF int32
	var fG, da, jJ, jK, aP, aQ, aR, bO, jL, fH, bP, jM, fI, jN, jO, aS int32
	var jP, fJ, aj, fK, jQ, fL, bQ, jR, jS, fM, jT, ak, jU, db, jV, bR int32
	var jW, jX, dc, jY, jZ, fN, j0, dd, de, df, dg, j1, j2, j3, j4, j5 int32
	var j6, aT, j7, j8, j9, fO, ka, al, kb, kc, kd, ke, dh, kf, bS, aU int32
	var aV, kg, kh, ki, di, kj, dj, dk, dl, dm, dn, bT, kk, kl, bU, km int32
	var kn, ko, do, bV, bW, dp, bX, dq, dr, kp, kq, kr, fP, D, E, F int32
	var y, G, H, I, ks, am, aW, aX, aY, aZ, a0, a1, kt, ku, kv, fQ int32
	var ds, dt, du, dv, dw, dx, kw, kx, bY, ky, kz, kA, fR, dy, dz, dA int32
	var dB, dC, dD, kB, kC, bZ, kD, kE, kF, dE, fS, fT, dF, fU, fV, fW int32
	var kG, kH, dG, kI, kJ, kK, k, l, n, o, p, q, r, s, kL, kM int32
	var kN, kO, kP, kQ, J, kR, kS, kT int32
	K = 0
	fX = m.G1
	if fX == 2 {
		goto y
	}
	u = l0
	b0 = l1
	an = K
	dH = K
	ao = K
	w = K
	dI = K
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
	V = b0
	ap = dH
	aq = dI
D:
	gi = m.G1
	if gi == 0 {
		goto E
	}
	b2 = V
	L = ap
	N = ao
F:
	gk = m.G1
	if gk == 0 {
		goto G
	}
	b4 = b2
	b5 = an
H:
	gl = m.G1
	dN = 0
	if base.B2i32(gl == dN)|base.B2i32(i == dN) != 0 {
		goto I
	}
J:
	gn = m.G1
	if gn == 0 {
		goto K
	}
	b6 = b4
	as = b5
L:
	gp = m.G1
	if gp == 0 {
		goto M
	}
	c = u
	a3 = b6
N:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(i == 1) != 0 {
		goto O
	}
	b9 = a3
P:
	gZ = m.G1
	if gZ == 0 {
		goto Q
	}
	t = b9
	a5 = as
	W = L
	j = N
R:
	g4 = m.G1
	if g4 == 0 {
		goto S
	}
	cq = a5
	be = W
	cr = w
T:
	hk = m.G1
	if hk == 0 {
		goto U
	}
	bf = cq
	bg = be
	bh = cr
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
	cE = bf
	az = bg
	aA = bh
Z:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(i == 3) != 0 {
		goto aa
	}
	ae = cE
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
	cM = t
af:
	i1 = m.G1
	if i1 == 0 {
		goto ag
	}
	by = cM
	e0 = ae
	af = az
	e1 = aA
ah:
	i2 = m.G1
	if i2 == 0 {
		goto ai
	}
	R = e0
	bz = e1
aj:
	i3 = m.G1
	if i3 == 0 {
		goto ak
	}
	bA = bz
al:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(i == 5) != 0 {
		goto am
	}
	cO = R
an:
	i7 = m.G1
	if i7 == 0 {
		e3 = cO
		cR = bA
		goto ao
	}
	cP = cO
	cQ = bA
l:
	i8 = m.G1
	if i8 == 0 {
		goto ap
	}
aq:
	e3 = cP
	cR = cQ
ao:
	i9 = m.G1
	if i9 == 0 {
		goto ar
	}
	e5 = e3
as:
	B = by
	cS = e5
	e6 = af
	cT = cR
at:
	ja = m.G1
	if ja == 0 {
		goto au
	}
	ai = cS
	bK = e6
	aM = cT
	v = g
av:
	jn = m.G1
	if jn == 0 {
		goto aw
	}
	T = B
	bL = ai
	U = bK
	x = j
	C = aM
ax:
	jo = m.G1
	if C != 0 {
		goto ay
	}
	fz = 1
az:
	if fz != 0 {
		goto aA
	}
	aU = T
	aV = bL
aB:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(i == 8) != 0 {
		goto aC
	}
	di = c
aD:
	kj = m.G1
	if kj == 0 {
		D = di
		E = aU
		F = aV
		y = U
		G = x
		H = C
		I = v
		goto b
	}
	dj = di
	dk = aU
	dl = aV
	dm = U
	dn = x
	bT = C
aE:
	kk = m.G1
	if kk == 0 {
		goto aF
	}
	bU = dj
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
	do = bU
	bV = dk
	bW = dl
	dp = dm
	bX = dn
	dq = bT
	dr = v
aK:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(i == 10) != 0 {
		goto aL
	}
	fP = do
aM:
	D = fP
	E = bV
	F = bW
	y = dp
	G = bX
	H = dq
	I = dr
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
	ds = aW
	dt = aX
	du = aY
	dv = aZ
	dw = a0
	dx = a1
aR:
	kw = m.G1
	if kw == 0 {
		goto aS
	}
	bY = fQ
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
	fR = bY
	dy = ds
	dz = dt
	dA = du
	dB = dv
	dC = dw
	dD = dx
aX:
	kB = m.G1
	if kB == 0 {
		goto aY
	}
	bZ = fR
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
	dE = bZ
	fS = dy
	fT = dz
	dF = dA
	fU = dB
	fV = dC
	fW = dD
a3:
	kG = m.G1
	if kG == 0 {
		goto a4
	}
	dG = dE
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
	b0 = f9
	an = f3
	dH = f4
	ao = f5
	w = f6
	dI = f7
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
	dJ = m.G0
	b1 = dJ - 16
	m.G0 = b1
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = b0
	V = base.B2i32(u == 0)
	ap = dJ
	aq = b1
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
	dK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dL = dK & -2
	b2 = dL
	L = dL
	N = dK
	goto F
G:
	ar = b2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = base.B2i32(ar == 27705544)
	if ar == 27705544 {
		b6 = ar
		as = dM
		goto L
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	if b3 != 0 {
		ar = b3
		goto a9
	}
	b4 = b3
	b5 = dM
	goto H
I:
	m.StepsLeft = b - 1
	Fn5076(m, L, 27705544)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		k = u
		l = b4
		n = b5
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
	dO = u + 20
	if N&1 == 0 {
		goto ba
	}
	a2 = dO
bb:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if gr&1 == 0 {
		fQ = a2
		ds = b6
		dt = as
		du = L
		dv = N
		dw = w
		dx = g
		goto aR
	}
	c = a2
	a3 = aq + 12
	goto N
ba:
	gq = *(*int32)(unsafe.Add(a, uint32(dO)))
	a2 = gq
	goto bb
O:
	b7 = 0
	gt = m.G1
	if gt == 2 {
		goto bc
	}
	a4 = a3
	dQ = b7
bd:
	gA = m.G1
	if gA == 2 {
		goto be
	}
	dR = b7
bf:
	gH = m.G1
	if gH == 0 {
		goto bg
	}
	O = dQ
	dT = b7
bh:
	gI = m.G1
	if gI == 0 {
		goto bi
	}
bj:
	gK = m.G1
	dU = 0
	if base.B2i32(gK == dU)|base.B2i32(dR == dU) != 0 {
		goto bk
	}
	b8 = O
bl:
	gN = m.G1
	if gN == 0 {
		goto bm
	}
bn:
	dV = b8
bo:
	gO = m.G1
	if gO == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dY = 1
	gY = m.G1
	if gY == dY {
		k = c
		l = a3
		n = as
		o = L
		p = N
		q = w
		r = g
		s = dY
		goto a
	}
	b9 = dX
	goto P
bc:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 8
	gx = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(dP)))
	gz = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	a4 = gy
	dQ = gz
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
	dW = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = a4
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = O
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 8
	dX = 0
	goto m
be:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	dR = gG
	goto bf
bg:
	dS = *(*int32)(unsafe.Add(a, uint32(a4)))
	O = dS
	dT = base.B2i32(dS == 0)
	goto bh
bi:
	if dT != 0 {
		goto n
	}
	if O&3 != 0 {
		goto n
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if gJ&31 == 5 {
		dV = O
		goto bo
	}
n:
	goto bj
bk:
	m.StepsLeft = b - 1
	gL = Fn7622(m, O, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto bq
	}
	b8 = gL
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8
	goto bn
bp:
	dX = dV
	goto m
Q:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g0&64 != 0 {
		fR = c
		dy = b9
		dz = as
		dA = L
		dB = N
		dC = w
		dD = g
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	dZ = ca + 16
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+1)))
	if g1&32 != 0 {
		goto br
	}
	d0 = dZ
bs:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	t = g3
	a5 = base.B2i32(d1 == 2)
	W = d1
	j = d0
	goto R
br:
	g2 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = g2
	goto bs
S:
	if a5 != 0 {
		B = t
		cS = a5
		e6 = W
		cT = w
		goto at
	}
	d2 = W + 16
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	d3 = 0
	d4 = base.B2i32(g5&32 == d3)
	if d4 == d3 {
		goto bt
	}
	cb = d2
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cb
	g7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g7
	h = c + 20
	g8 = m.G0
	cc = g8 - 16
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(d5-16180) {
		P = X
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d6 != 0 {
		goto o
	}
	hc = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if 8 <= uint32(hc) {
		goto o
	}
	cp = -5
p:
	cq = cb
	be = cp
	cr = d4
	goto T
bt:
	g6 = *(*int32)(unsafe.Add(a, uint32(d2)))
	cb = g6
	goto bu
c:
	cp = P
	goto p
o:
	if d5 == 16211 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16211
	he = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ce = int32(uint32(he) >> (uint(cd&7) % 32))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ce
	if 8 <= uint32(cd) {
		goto bw
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eo
	a9 = eo
q:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = a9
	hf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = a9
	ck = hf
bx:
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = 0
	if ck == ba {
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
	cl = ba
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(cl+ep))))
	if eq != 0 {
		goto bz
	}
	er = 4 - bb
bA:
	if 2 <= uint32(bb) {
		goto bB
	}
	es = 0
bC:
	if es == eq {
		goto bD
	}
	av = er
bE:
	bc = cl + 1
	if uint32(ck) <= uint32(bc) {
		aw = av
		Y = bc
		goto g
	}
	if uint32(av) < 4 {
		bb = av
		cl = bc
		goto by
	}
	aw = av
	Y = bc
g:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + ep
	hg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	et = hg + Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = et
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = hh - Y
	if aw != 4 {
		goto bF
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eu != -1 {
		goto bG
	}
	bd = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bd
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cm
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cm
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cm
	hj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bd != 0 {
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 16191
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cn
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 32768
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eu
	co = d + 1332
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = hj
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = et
	P = cn
	goto c
bv:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	au = hd
	ck = d6
	goto bx
bw:
	d7 = cd - 8
	d8 = 3
	d9 = int32(uint32(d7)>>(uint(d8)%32)) + 1
	ea = d9 & d8
	if 24 <= uint32(d7) {
		goto bK
	}
	ec = ce
	ed = 0
bL:
	ch = ec
	ci = ed
	ee = ea
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(cc+12+ci))) = uint8(ch)
	ef = int32(uint32(ch) >> 8)
	eg = 1
	eh = ci + eg
	ei = ee - eg
	if ei != 0 {
		ch = ef
		ci = eh
		ee = ei
		goto bM
	}
	ej = ef
	ek = eh - 1
bN:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ej
	a7 = cj
	a8 = cj
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cc+12+a8))))
	if el != 0 {
		goto bP
	}
	em = 4 - a7
bQ:
	if 2 <= uint32(a7) {
		goto bR
	}
	en = 0
bS:
	if en == el {
		goto bT
	}
	at = em
bU:
	if uint32(ek) <= uint32(a8) {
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
	eb = ce
	a6 = -1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cc+a6+13))) = eb
	cf = 0
	cg = a6 + 4
	if 0-d9&1073741820+cg != -1 {
		eb = cf
		a6 = cg
		goto bV
	}
	if ea == 0 {
		ej = cf
		ek = cg
		goto bN
	}
	ec = cf
	ed = a6 + 5
	goto bL
bP:
	em = 0
	goto bQ
bR:
	en = 255
	goto bS
bT:
	at = a7 + 1
	goto bU
bz:
	er = 0
	goto bA
bB:
	es = 255
	goto bC
bD:
	av = bb + 1
	goto bE
bF:
	cp = -3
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
		by = t
		e0 = cq
		af = be
		e1 = cr
		goto ah
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ew = ev + 16
	ex = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+1)))
	hl = base.B2i32(ey&32 == 0)
	if ey&32 == 0 {
		goto bW
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ew)))
	ez = hm
bX:
	bf = hl
	bg = ex - ez
	bh = ex
	goto V
bW:
	ez = ew
	goto bX
W:
	cs = 0
	ho = m.G1
	if ho == 2 {
		goto bY
	}
	A = c
	ax = bg
	eA = cs
	eB = cs
bZ:
	hx = m.G1
	if hx == 2 {
		goto b0
	}
	bj = cs
b1:
	hE = m.G1
	if hE == 0 {
		goto b2
	}
	bk = eA
	Q = eB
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
	eF = 0
	if base.B2i32(hM == eF)|base.B2i32(bj == eF) != 0 {
		goto b6
	}
	cw = bl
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
	eH = aa
	bo = cw
cc:
	hU = m.G1
	if hU == 0 {
		goto cd
	}
	cx = eH
ce:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(bj == 2) != 0 {
		goto cf
	}
	eJ = ab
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
	eA = hu
	eB = hv
	goto bZ
h:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = cC
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cy
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cB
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
	ct = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ct == 2 {
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	bk = hF
	Q = ct
	goto b3
b4:
	if bk != 0 {
		bn = A
		ab = ax
		eH = bk
		bo = Q
		goto cc
	}
	eC = Q + 16
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if hH&32 != 0 {
		goto ci
	}
	cu = eC
cj:
	hJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Z = hJ - ax
	if 0 < Z {
		goto ck
	}
	eD = Q
cl:
	cv = 0
	hL = base.B2i32(cv < Z)
	if cv < Z {
		goto cm
	}
	eE = cv
cn:
	ay = hL
	aa = eE
	bl = eD
	goto b5
ci:
	hI = *(*int32)(unsafe.Add(a, uint32(eC)))
	cu = hI
	goto cj
ck:
	if Z != 0 {
		goto co
	}
cp:
	hK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eD = hK
	goto cl
co:
	base.MemoryCopy(m, cu, ax+cu, Z)
	goto cp
cm:
	eE = Z
	goto cn
b6:
	m.StepsLeft = b - 1
	hN = Fn9476(m, bl, aa)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		cy = A
		cz = ay
		cA = aa
		cB = bl
		cC = 0
		goto h
	}
	cw = hN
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
	Fn9514(m, bm, aa)
	a = m.M
	b = m.StepsLeft
	eG = 1
	hS = m.G1
	if hS == eG {
		cy = bm
		cz = ay
		cA = aa
		cB = cw
		cC = eG
		goto h
	}
	goto cb
cd:
	eI = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if !(eI <= ab) {
		cx = eI - ab
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 2
	goto e
cf:
	m.StepsLeft = b - 1
	hW = Fn9590(m, bo, ab, cx)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		cy = bn
		cz = ab
		cA = cx
		cB = bo
		cC = 2
		goto h
	}
	eJ = hW
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = eJ
	goto e
Y:
	cD = 6
	if t <= 0 {
		D = c
		E = t
		F = bf
		y = cD
		G = j
		H = bh
		I = g
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eK = base.B2i32(bq != 2)
	if bq != 2 {
		do = c
		bV = t
		bW = bq
		dp = cD
		bX = j
		dq = eK
		dr = g
		goto aK
	}
	cE = bq
	az = cD
	aA = eK
	goto Z
aa:
	aB = 0
	ib = m.G1
	if ib == 2 {
		goto cq
	}
	br = t
	eL = aB
	eM = aB
	eN = aB
	eO = aB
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
	aD = eL
	aE = eM
	aF = eN
	bt = eO
cv:
	ix = m.G1
	if ix == 0 {
		goto cw
	}
	bu = br
cx:
	iy = m.G1
	eT = 0
	if base.B2i32(iy == eT)|base.B2i32(bs == eT) != 0 {
		goto cy
	}
	aG = aD
cz:
	iB = m.G1
	if iB == 0 {
		goto cA
	}
	ac = bu
	eV = aG
cB:
	iC = m.G1
	if iC == 0 {
		goto cC
	}
	bv = eV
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
	cG = aE
cH:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bs == 2) != 0 {
		goto cI
	}
	cH = ac
cJ:
	iK = m.G1
	if iK == 0 {
		goto cK
	}
cL:
	eY = ad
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
		n = cE
		o = az
		p = j
		q = aA
		r = g
		s = 3
		goto a
	}
	ae = eZ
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
	eL = il
	eM = ii
	eN = ij
	eO = ik
	goto cr
i:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = cL
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cI
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = bt
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 20
	eZ = 0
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
	eP = iu - 16
	m.G0 = eP
	eQ = br + 17
	eR = 24
	if uint32(eR) < uint32(eQ) {
		goto cO
	}
	cF = eR
cP:
	m.StepsLeft = b - 1
	iv = Fn5755(m, cF)
	a = m.M
	b = m.StepsLeft
	iw = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = base.B2i32(iv == 0)
	aE = cF
	aF = eP
	bt = iw
	goto cv
cO:
	cF = eQ
	goto cP
cw:
	if aD != 0 {
		ac = br
		eV = aD
		goto cB
	}
	m.StepsLeft = b - 1
	eS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = eS
	bu = eS
	goto cx
cy:
	m.StepsLeft = b - 1
	iz = Fn5601(m, bu, bt, 5, aE)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		cI = bu
		cJ = aD
		cK = aE
		cL = 0
		goto i
	}
	aG = iz
	goto cz
cA:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+16))) = uint8(eU)
	*(*int32)(unsafe.Add(a, uint32(aG+12))) = eU
	eY = aG
	goto cM
cC:
	m.StepsLeft = b - 1
	eW = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = eW
	bv = eW
	goto cD
cE:
	m.StepsLeft = b - 1
	iE = Fn5601(m, bv, bt, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eX = 1
	iF = m.G1
	if iF == eX {
		cI = ac
		cJ = bv
		cK = aE
		cL = eX
		goto i
	}
	ad = iE
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(ad+20))) = ac
	*(*int64)(unsafe.Add(a, uint32(ad+12))) = 0
	cG = ad + 16
	goto cH
cI:
	bw = 1
	m.StepsLeft = b - 1
	iI = Fn5803(m, bw, ac, bw, bw)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == bw {
		cI = ac
		cJ = ad
		cK = cG
		cL = 2
		goto i
	}
	cH = iI
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(iL)
	goto cL
cN:
	m.G0 = aF + 16
	eZ = eY
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	goto ad
ae:
	m.StepsLeft = b - 1
	iZ = Fn9518(m, ae, j, t)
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
	cM = iZ
	goto af
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bx == 0 {
		goto s
	}
	if bx&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bx+4))) = 0
s:
	D = bx
	E = cM
	F = ae
	y = az
	G = j
	H = aA
	I = g
	goto b
ai:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = e2
	bz = base.B2i32(e2 == 2)
	goto aj
ak:
	if bz != 0 {
		cP = R
		cQ = bz
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if cN != 0 {
		cP = R
		cQ = cN
		goto l
	}
	bA = cN
	goto al
am:
	m.StepsLeft = b - 1
	i5 = Fn9476(m, R, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		k = c
		l = by
		n = R
		o = af
		p = j
		q = bA
		r = g
		s = 5
		goto a
	}
	cO = i5
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto aq
ar:
	e4 = base.B2i32(af != -3)
	if af != -3 {
		dE = c
		fS = by
		fT = e4
		dF = af
		fU = j
		fV = cR
		fW = g
		goto a3
	}
	e5 = e4
	goto as
au:
	cU = 0
	if B <= cU {
		D = c
		E = B
		F = cS
		y = cU
		G = j
		H = cT
		I = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	f = c + 20
	jb = m.G0
	cV = jb - 16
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 31 < uint32(e7-16180) {
		S = ag
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e8 != 0 {
		goto t
	}
	jf = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if 8 <= uint32(jf) {
		goto t
	}
	bJ = -5
u:
	ai = f
	bK = cU
	aM = bJ
	v = bJ + 3
	goto av
d:
	bJ = S
	goto u
t:
	if e7 == 16211 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16211
	jh = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cX = int32(uint32(jh) >> (uint(cW&7) % 32))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cX
	if 8 <= uint32(cW) {
		goto cR
	}
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = fq
	bE = fq
v:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bE
	ji = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = bE
	c3 = ji
cS:
	fr = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = 0
	if c3 == bF {
		aL = aJ
		ah = bF
		goto j
	}
	if 3 < uint32(aJ) {
		aL = aJ
		ah = bF
		goto j
	}
	bG = aJ
	c4 = bF
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c4+fr))))
	if fs != 0 {
		goto cU
	}
	ft = 4 - bG
cV:
	if 2 <= uint32(bG) {
		goto cW
	}
	fu = 0
cX:
	if fu == fs {
		goto cY
	}
	aK = ft
cZ:
	bH = c4 + 1
	if uint32(c3) <= uint32(bH) {
		aL = aK
		ah = bH
		goto j
	}
	if uint32(aK) < 4 {
		bG = aK
		c4 = bH
		goto cT
	}
	aL = aK
	ah = bH
j:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + fr
	jj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fv = jj + ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fv
	jk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jk - ah
	if aL != 4 {
		goto c0
	}
	fw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fw != -1 {
		goto c1
	}
	bI = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bI
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c5
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c5
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = c5
	jm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bI != 0 {
		goto c3
	}
c4:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 16191
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = 0
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c6
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 32768
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fw
	c7 = e + 1332
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = c7
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = c7
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c7
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = jm
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fv
	S = c6
	goto d
cQ:
	jg = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aJ = jg
	c3 = e8
	goto cS
cR:
	e9 = cW - 8
	fa = 3
	fb = int32(uint32(e9)>>(uint(fa)%32)) + 1
	fc = fb & fa
	if 24 <= uint32(e9) {
		goto c5
	}
	fe = cX
	ff = 0
c6:
	c0 = fe
	c1 = ff
	fg = fc
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(cV+12+c1))) = uint8(c0)
	fh = int32(uint32(c0) >> 8)
	fi = 1
	fj = c1 + fi
	fk = fg - fi
	if fk != 0 {
		c0 = fh
		c1 = fj
		fg = fk
		goto c7
	}
	fl = fh
	fm = fj - 1
c8:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = fl
	bC = c2
	bD = c2
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cV+12+bD))))
	if fn != 0 {
		goto da
	}
	fo = 4 - bC
db:
	if 2 <= uint32(bC) {
		goto dc
	}
	fp = 0
dd:
	if fp == fn {
		goto de
	}
	aI = fo
df:
	if uint32(fm) <= uint32(bD) {
		bE = aI
		goto v
	}
	if uint32(aI) < 4 {
		bC = aI
		bD = bD + 1
		goto c9
	}
	bE = aI
	goto v
c5:
	fd = cX
	bB = -1
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cV+bB+13))) = fd
	cY = 0
	cZ = bB + 4
	if 0-fb&1073741820+cZ != -1 {
		fd = cY
		bB = cZ
		goto dg
	}
	if fc == 0 {
		fl = cY
		fm = cZ
		goto c8
	}
	fe = cY
	ff = bB + 5
	goto c6
da:
	fo = 0
	goto db
dc:
	fp = 255
	goto dd
de:
	aI = bC + 1
	goto df
cU:
	ft = 0
	goto cV
cW:
	fu = 255
	goto cX
cY:
	aK = bG + 1
	goto cZ
c0:
	bJ = -3
	goto u
c1:
	jl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = jl & -5
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bI & 1
	goto c4
aw:
	switch v {
	case 0:
		D = c
		E = B
		F = ai
		y = bK
		G = j
		H = aM
		I = v
		goto b
	default:
		dj = c
		dk = B
		dl = ai
		dm = bK
		dn = j
		bT = aM
		goto aE
	case 3:
	}
	fx = 6
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c9 = B + j - c8
	if c9 <= 0 {
		D = c
		E = c9
		F = ai
		y = fx
		G = c8
		H = aM
		I = v
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = c9
	bL = fy
	U = fx
	x = c8
	C = base.B2i32(fy != 2)
	goto ax
ay:
	fz = jo
	goto az
aA:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(i == 6) != 0 {
		goto dh
	}
	al = bL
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
	dh = T
dm:
	kf = m.G1
	if kf == 0 {
		goto dn
	}
	aU = dh
	aV = al
	goto aB
dh:
	aN = 0
	jq = m.G1
	if jq == 2 {
		goto do
	}
	bM = T
	fA = aN
	fB = aN
	fC = aN
	fD = aN
dp:
	jA = m.G1
	if jA == 2 {
		goto dq
	}
	bN = aN
dr:
	jH = m.G1
	if jH == 0 {
		goto ds
	}
	aP = fA
	aQ = fB
	aR = fC
	bO = fD
dt:
	jL = m.G1
	if jL == 0 {
		goto du
	}
	bP = bM
dv:
	jM = m.G1
	fI = 0
	if base.B2i32(jM == fI)|base.B2i32(bN == fI) != 0 {
		goto dw
	}
	aS = aP
dx:
	jP = m.G1
	if jP == 0 {
		goto dy
	}
	aj = bP
	fK = aS
dz:
	jQ = m.G1
	if jQ == 0 {
		goto dA
	}
	bQ = fK
dB:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(bN == 1) != 0 {
		goto dC
	}
	ak = bQ
dD:
	jU = m.G1
	if jU == 0 {
		goto dE
	}
	db = aQ
dF:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(bN == 2) != 0 {
		goto dG
	}
	dc = aj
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
		n = bL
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
	bM = jv
	fA = jz
	fB = jw
	fC = jx
	fD = jy
	goto dp
k:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = dg
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dd
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = bO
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
	bN = jG
	goto dr
ds:
	jI = m.G0
	fE = jI - 16
	m.G0 = fE
	fF = bM + 17
	fG = 24
	if uint32(fG) < uint32(fF) {
		goto dM
	}
	da = fG
dN:
	m.StepsLeft = b - 1
	jJ = Fn5755(m, da)
	a = m.M
	b = m.StepsLeft
	jK = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = base.B2i32(jJ == 0)
	aQ = da
	aR = fE
	bO = jK
	goto dt
dM:
	da = fF
	goto dN
du:
	if aP != 0 {
		aj = bM
		fK = aP
		goto dz
	}
	m.StepsLeft = b - 1
	fH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = fH
	bP = fH
	goto dv
dw:
	m.StepsLeft = b - 1
	jN = Fn5601(m, bP, bO, 5, aQ)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		dd = bP
		de = aP
		df = aQ
		dg = 0
		goto k
	}
	aS = jN
	goto dx
dy:
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+16))) = uint8(fJ)
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = fJ
	fN = aS
	goto dK
dA:
	m.StepsLeft = b - 1
	fL = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = fL
	bQ = fL
	goto dB
dC:
	m.StepsLeft = b - 1
	jS = Fn5601(m, bQ, bO, 8197, 24)
	a = m.M
	b = m.StepsLeft
	fM = 1
	jT = m.G1
	if jT == fM {
		dd = aj
		de = bQ
		df = aQ
		dg = fM
		goto k
	}
	ak = jS
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(ak+20))) = aj
	*(*int64)(unsafe.Add(a, uint32(ak+12))) = 0
	db = ak + 16
	goto dF
dG:
	bR = 1
	m.StepsLeft = b - 1
	jW = Fn5803(m, bR, aj, bR, bR)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == bR {
		dd = aj
		de = ak
		df = db
		dg = 2
		goto k
	}
	dc = jW
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	jZ = 0
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(jZ)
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
	kd = Fn9518(m, al, x, T)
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
	dh = kd
	goto dm
dn:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bS == 0 {
		goto x
	}
	if bS&3 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bS+4))) = 0
x:
	D = bS
	E = dh
	F = al
	y = U
	G = x
	H = C
	I = v
	goto b
aC:
	m.StepsLeft = b - 1
	kh = Fn9518(m, aV, x, aU)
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
	di = kh
	goto aD
aF:
	kl = *(*int32)(unsafe.Add(a, uint32(dj)+44))
	bU = kl
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1883(m, bT, bU)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		k = bU
		l = dk
		n = dl
		o = dm
		p = dn
		q = bT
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
	kq = Fn9518(m, bW, bX, bV)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		k = do
		l = bV
		n = bW
		o = dp
		p = bX
		q = dq
		r = dr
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
	Fn5077(m, am, 25238032)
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
	kx = *(*int32)(unsafe.Add(a, _consts[8]))
	bY = kx
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5036(m, bY, 25169620, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		k = bY
		l = ds
		n = dt
		o = du
		p = dv
		q = dw
		r = dx
		s = 12
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	kC = *(*int32)(unsafe.Add(a, _consts[9]))
	bZ = kC
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5036(m, bZ, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		k = bZ
		l = dy
		n = dz
		o = dA
		p = dB
		q = dC
		r = dD
		s = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	kH = *(*int32)(unsafe.Add(a, uint32(dE)+44))
	dG = kH
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1883(m, dF, dG)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		k = dG
		l = fS
		n = fT
		o = dF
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
func Fn2771(m *base.Module, l0 int32, l1 int32) int32 {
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
	bB = 0
	I = f
	J = f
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
	bB = eZ
	I = dE
	J = dF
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
	dV = Fn2267(m, L, z)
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
		aD = z
		aA = I
		aB = J
		aC = 0
		goto a
	}
	aG = dV
	goto al
q:
	m.StepsLeft = b - 1
	dZ = Fn2251(m, z)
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
		aD = z
		aA = I
		aB = J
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
		aM = 1451
		goto c
	}
	bV = 0
	aK = base.B2i32(aJ&2 == bV)
	if aK == bV {
		aL = aK
		aM = 1452
		goto c
	}
	if aJ&4 != 0 {
		goto am
	}
	bW = 1454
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
	bW = 1453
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
		aD = bC
		aA = r
		aB = s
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
		aD = bC
		aA = cP
		aB = cQ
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
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, bx, by, bz, bA, bB, k, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, aq, q, h, aF, aG, aH, aI, aJ, aK, aL, bM, bN, bO, bP, bQ int32
	var bR, bS, n, bT, bU, aM, aN, ar, aO, g, bV, aP, d, aQ, e, as int32
	var aR, f, i, bW, aS, I, aa, bX, at, aT, ab, bY, aU, aV, bZ, ac int32
	var j, L, b0, aW, aX, b1, b2, ad, b3, aY, au, aZ, b4, r, b5, b6 int32
	var av, b7, ae, N, b8, af, b9, ca, a0, cb, a1, cc, aw, a2, a3, cd int32
	var ce, ag, cf, cg, ch, a4, ci, cj, ck, cl, b, ah, cm, ax, cn, co int32
	var O, o, P, Q, cp, a5, cq, cr, cs, ay, ct, a6, cu, cv, a7, J int32
	var a8, a9, cw, cx, cy, ba, cz, ai, R, H, S, cA, bb, cB, cC, cD int32
	var az, cE, aj, cF, bc, K, bd, be, bf, ak, cG, bg, cH, al, T, cI int32
	var bh, cJ, aA, cK, cL, aB, cM, am, cN, bi, U, cO, bj, bk, bl, aC int32
	var cP, cQ, an, cR, cS, cT, cU, cV, cW, cX, bm, ao, bn, bo, aD, aE int32
	var cY, cZ, c0, bp, c1, V, W, X, Y, c2, bq, c3, c4, c5, br, c6 int32
	var bs, c7, c8, Z, s, t, u, v, w, x, y, c9, bt, da, bu, ap int32
	var db, z, A, B, C, D, E, F, G, dc, dd, de, df, dg, dh, l int32
	var di, dj, dk int32
	var bv, bw int64
	p = 0
	bx = m.G1
	if bx == 2 {
		goto f
	}
	aq = l0
	q = l1
	h = l2
	aF = p
	aG = p
	aH = p
	aI = p
	aJ = p
	aK = p
	aL = p
g:
	bM = m.G1
	if bM == 2 {
		goto h
	}
	n = p
i:
	bT = m.G1
	if bT == 0 {
		goto j
	}
	ar = aF
	aO = aG
	g = aJ
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	aP = aK
m:
	d = aq
	aQ = ar
	e = aO
	as = aH
	aR = aI
	f = aP
	i = aL
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = m.G1
	if bW == 0 {
		goto o
	}
	I = aQ
	aa = aR
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	ac = I
	j = as
	L = aa
r:
	b0 = m.G1
	aW = 0
	if base.B2i32(b0 == aW)|base.B2i32(n == aW) != 0 {
		goto s
	}
	ad = ac
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	ae = ad
	N = L
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	af = ae
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	a1 = af
z:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	a2 = a1
B:
	a3 = a2
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	ag = a3
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	a4 = ag
G:
	ci = m.G1
	if ci == 0 {
		goto H
	}
	b = a4
	ah = N
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	O = j
	o = ah
	P = f
	Q = i
K:
	cp = m.G1
	if O != 0 {
		goto L
	}
	a5 = 1
M:
	if a5 != 0 {
		goto N
	}
	a6 = O
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	a8 = a6
Q:
	a9 = a8
R:
	cw = m.G1
	if cw == 0 {
		goto S
	}
	ai = e
	R = a9
	H = P
	S = Q
T:
	cA = m.G1
	if S != 0 {
		goto U
	}
	bb = 1
V:
	if bb != 0 {
		goto W
	}
	aj = ai
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	bd = aj
	be = S
Z:
	bf = bd
	ak = be
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	al = bf
	T = R
ac:
	cI = m.G1
	if T != 0 {
		goto ad
	}
	bh = 1
ae:
	if bh != 0 {
		goto af
	}
	am = al
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	bj = am
	bk = T
ai:
	bl = bj
	aC = bk
aj:
	cP = m.G1
	if cP == 0 {
		goto ak
	}
	an = bl
al:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 6) != 0 {
		goto am
	}
an:
	cT = m.G1
	if cT == 0 {
		goto ao
	}
	ao = an
	bn = aC
	bo = o
	aD = H
	aE = ak
ap:
	cY = m.G1
	if cY == 0 {
		goto aq
	}
	V = d
	W = ao
	X = bn
	Y = bo
ar:
	c2 = m.G1
	if V != 0 {
		goto as
	}
	bq = 1
at:
	if bq != 0 {
		goto au
	}
	bs = V
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	s = bs
	t = b
	u = W
	v = X
	w = Y
	x = aD
	y = aE
b:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
c:
	da = m.G1
	if da != 0 {
		goto ay
	}
	bu = -1
az:
	ap = bu
d:
	db = m.G1
	if db == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 40
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = bC
	q = bL
	h = bD
	aF = bE
	aG = bF
	aH = bG
	aI = bH
	aJ = bI
	aK = bJ
	aL = bK
	goto g
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = G
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = F
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 40
	m.StepsLeft = c
	return 0
h:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	n = bS
	goto i
j:
	bU = m.G0
	aM = bU - 32
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aq)+80))
	ar = base.B2i32(aN == 0)
	aO = aN
	g = aM
	goto k
l:
	if ar != 0 {
		goto c
	}
	aP = g + 12
	goto m
o:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = aS
	aa = base.B2i32(aS < 0)
	goto p
q:
	if aa != 0 {
		s = d
		t = I
		u = e
		v = as
		w = aa
		x = f
		y = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if at == 0 {
		goto aB
	}
	aT = -1
	ab = at - 1
	bY = base.B2i32(ab != I)
	if ab != I {
		s = d
		t = bY
		u = e
		v = ab
		w = aT
		x = f
		y = i
		goto b
	}
	aU = ab
	aV = aT
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = bZ
	j = aU
	L = aV
	goto r
aB:
	aU = at
	aV = I
	goto aC
s:
	aX = 0
	m.StepsLeft = c - 1
	b1 = Fn3283(m, aX, q, ac, L)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		z = d
		A = ac
		B = e
		C = j
		D = L
		E = f
		F = i
		G = aX
		goto a
	}
	ad = b1
	goto t
u:
	if ad != 0 {
		s = d
		t = ad
		u = e
		v = j
		w = L
		x = f
		y = i
		goto b
	}
	m.StepsLeft = c - 1
	aY = Fn3179(m, q)
	a = m.M
	c = m.StepsLeft
	au = base.B2i32(65 < uint32(aY))
	if au == 0 {
		goto aD
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aY == 66 {
		goto aE
	}
	b6 = base.B2i32(r&255 != 67)
	if r&255 != 67 {
		s = d
		t = b6
		u = e
		v = j
		w = r
		x = f
		y = i
		goto b
	}
	av = r
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ae = base.B2i32(0 <= b7)
	N = av
	goto v
aD:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	b4 = base.B2i32(aZ != 65)
	if aZ != 65 {
		s = d
		t = b4
		u = e
		v = j
		w = au
		x = f
		y = i
		goto b
	}
	av = au
	goto e
aE:
	b5 = base.B2i32(r&255 == 66)
	if r&255 == 66 {
		av = r
		goto e
	}
	s = d
	t = b5
	u = e
	v = j
	w = r
	x = f
	y = i
	goto b
w:
	if ae != 0 {
		a3 = ae
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(f))) = bv
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1496
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	af = g + 4
	goto x
y:
	m.StepsLeft = c - 1
	ca = Fn2466(m, af, q)
	a = m.M
	c = m.StepsLeft
	a0 = 1
	cb = m.G1
	if cb == a0 {
		z = d
		A = af
		B = e
		C = j
		D = N
		E = f
		F = i
		G = a0
		goto a
	}
	a1 = ca
	goto z
A:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if aw != 0 {
		s = d
		t = aw
		u = e
		v = j
		w = N
		x = f
		y = i
		goto b
	}
	a2 = aw
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1432
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1433
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	ce = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(ce)
	ag = g + 4
	goto E
F:
	m.StepsLeft = c - 1
	cg = Fn2466(m, ag, q)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		z = d
		A = ag
		B = e
		C = j
		D = N
		E = f
		F = i
		G = 2
		goto a
	}
	a4 = cg
	goto G
H:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if cj != 0 {
		goto c
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = cl
	ah = base.B2i32(ck == 0)
	goto I
J:
	if ah != 0 {
		ao = e
		bn = j
		bo = ah
		aD = f
		aE = i
		goto ap
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	O = base.B2i32(ax < co)
	o = ax
	P = ax + 3
	Q = cn
	goto K
L:
	a5 = cp
	goto M
N:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(n == 3) != 0 {
		goto aF
	}
	ay = O
aG:
	ct = m.G1
	if ct == 0 {
		a9 = ay
		goto R
	}
	a6 = ay
	goto O
aF:
	m.StepsLeft = c - 1
	cr = Fn2482(m, b, 20, Q, P, h)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		z = d
		A = b
		B = e
		C = O
		D = o
		E = P
		F = Q
		G = 3
		goto a
	}
	ay = cr
	goto aG
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	cv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = 20
	J = cv + o*a7
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	a8 = J
	goto Q
S:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ai = ba
	R = cx
	H = cy
	S = base.B2i32(ba < cz)
	goto T
U:
	bb = cA
	goto V
W:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(n == 4) != 0 {
		goto aH
	}
	az = ai
aI:
	cE = m.G1
	if cE == 0 {
		bf = az
		ak = S
		goto aa
	}
	aj = az
	goto X
aH:
	m.StepsLeft = c - 1
	cC = Fn2482(m, b, 95, H, R, h)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		z = d
		A = b
		B = ai
		C = R
		D = o
		E = H
		F = S
		G = 4
		goto a
	}
	az = cC
	goto aI
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = bc + aj*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K))) = 95
	bd = K
	be = bc
	goto Z
ab:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	al = bg
	T = base.B2i32(bg < cH)
	goto ac
ad:
	bh = cI
	goto ae
af:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 5) != 0 {
		goto aJ
	}
	aB = al
aK:
	cM = m.G1
	if cM == 0 {
		bl = aB
		aC = T
		goto aj
	}
	am = aB
	goto ag
aJ:
	aA = 0
	m.StepsLeft = c - 1
	cK = Fn2482(m, b, 9, aA, aA, aA)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		z = d
		A = b
		B = al
		C = T
		D = o
		E = H
		F = ak
		G = 5
		goto a
	}
	aB = cK
	goto aK
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = bi + am*20
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(U)+1)) = bw
	cO = 9
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cO)
	*(*int64)(unsafe.Add(a, uint32(U)+9)) = bw
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 0
	bj = U
	bk = bi
	goto ai
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	an = cQ
	goto al
am:
	m.StepsLeft = c - 1
	Fn3047(m, d, q, h)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		z = d
		A = b
		B = an
		C = aC
		D = o
		E = H
		F = ak
		G = 6
		goto a
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = an
	cU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+83)))
	if cW != 0 {
		goto aL
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = cX + o*20 + 40
aM:
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = cU
	ap = h
	goto d
aL:
	bm = 28480904
	goto aM
aq:
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = base.B2i32(bp < c1)
	W = bp
	X = c0
	Y = cZ
	goto ar
as:
	bq = c2
	goto at
au:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(n == 7) != 0 {
		goto aN
	}
	br = V
aO:
	c6 = m.G1
	if c6 == 0 {
		ap = h
		goto d
	}
	bs = br
	goto av
aN:
	m.StepsLeft = c - 1
	c4 = Fn2482(m, b, 95, X, Y, h)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		z = V
		A = b
		B = W
		C = X
		D = Y
		E = aD
		F = aE
		G = 7
		goto a
	}
	br = c4
	goto aO
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = c8 + W*20
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z))) = 95
	ap = h
	goto d
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bt != 0 {
		d = s
		aQ = t
		e = bt
		as = v
		aR = w
		f = x
		i = y
		goto n
	}
	goto c
ay:
	bu = h
	goto az
aA:
	m.G0 = g + 32
	m.StepsLeft = c
	return ap
}
func Fn3373(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bM = Fn2467(m, c)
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
	bU = Fn2482(m, b, 72, aG, f, aG)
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
	b3 = Fn3045(m, b, 118, aR, l, aR, 25404065, -1)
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
	b9 = Fn2482(m, b, 58, l, n, e)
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
	ck = Fn2482(m, b, 13, e, A, 0)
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
	cq = *(*int32)(unsafe.Add(a, uint32(D<<(uint(a9)%32))+uint32(_consts[10])))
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
	ct = Fn2482(m, b, K, f, J, e)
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
	cF = Fn2482(m, b, 71, bk, 2, 0)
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
	cP = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(bl-4))) = cP
	cQ = 255
	*(*uint8)(unsafe.Add(a, uint32(bl-19))) = uint8(cQ)
	goto aK
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c6, c7, c8, c9, da, c, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, I, J, bW, K, bX int32
	var L, N, O, P, bY, Q, R, bv, bw, S, aY, T, U, V, W, dv int32
	var dw, dx, dy, dz, dA, dB, D, dC, dD, bZ, dE, bx, by, s, dF, b0 int32
	var t, E, dG, X, Y, bz, dH, dI, dJ, b1, dK, b2, b3, b4, f, i int32
	var o, k, p, u, b5, aZ, bA, Z, a0, a1, a2, b6, b7, bB, a3, dL int32
	var b8, b9, a4, l, q, dM, a5, a6, ca, cb, cc, cd, n, r, ce, x int32
	var bC, j, a7, F, a8, dN, dO, aa, dP, dQ, dR, a9, ba, bD, cf, bE int32
	var cg, dS, ch, bF, y, bG, z, dT, bb, ci, cj, ck, bH, dU, cl, cm int32
	var bc, dV, cn, co, cp, cq, dW, dX, bI, bJ, bK, cr, dY, dZ, cs, ct int32
	var cu, cv, bd, cw, d0, d1, bL, bM, bN, cx, d2, d3, cy, cz, be, d4 int32
	var d5, d6, cA, bf, cB, d7, cC, cD, cE, d8, cF, cG, d9, cH, h, bg int32
	var G, v, A, w, ea, cI, bh, g, eb, ec, ed, cJ, ee, cK, cL, cM int32
	var bi, ef, cN, eg, eh, bO, ei, ej, bj, ek, el, bk, em, en, cO, eo int32
	var bP, ep, eq, er, es, et, cP, cQ, cR, bQ, eu, ev, bl, ew, ex, B int32
	var C, ey, ez, bR, bm, bn, eA, cS, eB, eC, eD, eE, eF, bo, eG, eH int32
	var eI, eJ, bS, bT, ab, cT, eK, eL, eM, eN, eO, eP, eQ, cU, eR, eS int32
	var bU, bV, eT, cV, eU, eV, cW, eW, eX, eY, eZ, e0, e1, e2, bp, e3 int32
	var e4, e5, cX, e6, bq, e7, br, ac, ad, ae, af, ag, ah, e8, bs, cY int32
	var cZ, c0, bt, ai, aj, ak, al, am, an, ao, ap, e9, bu, c1, c2, c3 int32
	var H, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, fa, fb, fc, c4, c5, fd, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, fe, ff, fg, fh, fi, fj, d int32
	var fk, fl, fm int32
	_, _ = eq, es
	e = 0
	c6 = m.G1
	if c6 == 2 {
		goto p
	}
	I = l0
	J = l1
	bW = e
	K = e
	bX = e
	L = e
	N = e
	O = e
	P = e
	bY = e
	Q = e
	R = e
	bv = e
	bw = e
	S = e
	aY = e
	T = e
	U = e
	V = e
	W = e
q:
	dv = m.G1
	if dv == 2 {
		goto r
	}
	D = e
s:
	dC = m.G1
	if dC == 0 {
		goto t
	}
	bx = bW
	by = bX
	s = bY
u:
	dF = m.G1
	if dF == 0 {
		goto v
	}
	t = bx
	E = by
w:
	dG = m.G1
	if dG == 0 {
		goto x
	}
	b2 = K
	b3 = E
	b4 = L
	f = Q
	i = R
	o = bv
	k = bw
	p = aY
	u = T
y:
	b5 = t
	aZ = b2
	bA = b3
	Z = b4
	a0 = N
	a1 = O
	a2 = P
	b6 = S
	b7 = U
	bB = V
	a3 = W
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto A
	}
	a4 = b5
	l = b6
	q = b7
B:
	dM = m.G1
	if dM == 0 {
		goto C
	}
	cb = a4
	cc = bA
	cd = a1
	n = bB
	r = a3
D:
	ce = cb
	x = aZ
	bC = cc
	j = Z
	a7 = a0
	F = cd
	a8 = a2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto F
	}
	aa = ce
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	h = aa
	bg = x
	G = bC
	v = a7
	A = F
	w = a8
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	bh = bg
	g = j
K:
	eb = m.G1
	if eb == 0 {
		goto L
	}
	bi = bh
M:
	ef = m.G1
	cN = 0
	if base.B2i32(ef == cN)|base.B2i32(D == cN) != 0 {
		goto N
	}
O:
	eh = m.G1
	if eh == 0 {
		B = bi
		C = g
		goto b
	}
	bO = bi
h:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	bj = bO
Q:
	ek = m.G1
	if ek == 0 {
		goto R
	}
	bk = bj
S:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(D == 1) != 0 {
		goto T
	}
	bP = g
U:
	ep = m.G1
	if ep == 0 {
		goto V
	}
	cQ = bk
W:
	cR = cQ
	bQ = bP
X:
	eu = m.G1
	if eu == 0 {
		goto Y
	}
	bl = cR
Z:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(D == 2) != 0 {
		goto aa
	}
ab:
	B = bl
	C = bQ
b:
	ey = m.G1
	if ey == 0 {
		goto ac
	}
	bm = h
	bn = G
ad:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(D == 3) != 0 {
		goto ae
	}
	bq = bm
af:
	e7 = m.G1
	if e7 == 0 {
		goto ag
	}
	br = bq
	ac = B
	ad = bn
	ae = C
	af = v
	ag = A
	ah = w
d:
	e8 = m.G1
	if e8 == 0 {
		goto ah
	}
	cZ = br
	c0 = ag
ai:
	bt = cZ
	ai = ac
	aj = ad
	ak = ae
	al = af
	am = c0
	an = ah
	ao = n
	ap = r
e:
	e9 = m.G1
	if e9 == 0 {
		goto aj
	}
	c2 = bt
	c3 = ak
ak:
	H = c2
	aq = ai
	ar = aj
	as = c3
	at = al
	au = am
	av = an
	aw = f
	ax = i
	ay = o
	az = k
	aA = l
	aB = p
	aC = u
	aD = q
	aE = ao
	aF = ap
c:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(D == 4) != 0 {
		goto al
	}
am:
	fc = m.G1
	if fc != 0 {
		goto an
	}
	c4 = 0
ao:
	c5 = c4
ap:
	fd = m.G1
	if fd == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 80
	da = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	di = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	do = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+76))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = db
	J = du
	bW = dc
	K = dd
	bX = de
	L = df
	N = dg
	O = dh
	P = di
	bY = dj
	Q = dk
	R = dl
	bv = dm
	bw = dn
	S = do
	aY = dp
	T = dq
	U = dr
	V = ds
	W = dt
	goto q
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = aX
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aW
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 80
	m.StepsLeft = b
	return 0
r:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = dB
	goto s
t:
	dD = m.G0
	bZ = dD - 16
	m.G0 = bZ
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	bx = 1
	by = dE & 1056
	s = bZ
	goto u
v:
	if by != 0 {
		c5 = bx
		goto ap
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	t = b0
	E = base.B2i32(b0 == 0)
	goto w
x:
	if E != 0 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = bv
		az = bw
		aA = S
		aB = aY
		aC = T
		aD = U
		aE = V
		aF = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(I)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y == 0 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = X
		az = Y
		aA = S
		aB = aY
		aC = T
		aD = U
		aE = V
		aF = W
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if bz < 2 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = X
		az = Y
		aA = S
		aB = bz
		aC = T
		aD = U
		aE = V
		aF = W
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	dI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	b1 = dI + dJ*12
	dK = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = t + 16
	b3 = b1
	b4 = 1
	f = dK
	i = dH
	o = X
	k = Y
	p = bz
	u = t + 8
	goto y
A:
	b8 = u + Z*48
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+13)))
	a4 = base.B2i32(b9&2048 == 0)
	l = b8
	q = b9
	goto B
C:
	if a4 != 0 {
		bt = a4
		ai = aZ
		aj = bA
		ak = Z
		al = a0
		am = a1
		an = a2
		ao = bB
		ap = a3
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ca = base.B2i32(a6 <= 0)
	if a6 <= 0 {
		bt = a5
		ai = aZ
		aj = ca
		ak = Z
		al = a0
		am = a1
		an = a2
		ao = a6
		ap = a3
		goto e
	}
	cb = a5
	cc = ca
	cd = 0
	n = a6
	r = a5 + 4
	goto D
F:
	dO = *(*int32)(unsafe.Add(a, uint32(r+F<<2)))
	aa = dO
	goto G
H:
	if aa == 0 {
		goto ar
	}
	dR = base.B2i32(f == 0)
	if f == 0 {
		br = aa
		ac = x
		ad = dR
		ae = j
		af = a7
		ag = F
		ah = a8
		goto d
	}
	a9 = aa
	ba = f
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if bD == cf {
		goto at
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[12]))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[12]))))
	dS = base.B2i32(bE != cg)
	if bE != cg {
		br = a9
		ac = x
		ad = ba
		ae = j
		af = dS
		ag = F
		ah = bE
		goto d
	}
au:
	ch = 1
	a9 = a9 + ch
	ba = ba + ch
	goto as
i:
	bF = x
	y = 1
	bG = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	if z == 0 {
		goto j
	}
	dT = int32(*(*int16)(unsafe.Add(a, uint32(z)+34)))
	if dT <= 0 {
		goto j
	}
	bb = 0
	if f == bb {
		bc = bb
		goto k
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ci == 0 {
		bc = bb
		goto k
	}
	cj = ci
	ck = bb
	bH = f + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cj&255)+uint32(_consts[12]))))
	cl = dU + ck
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if cm != 0 {
		cj = cm
		ck = cl
		bH = bH + 1
		goto aw
	}
	bc = cl
k:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(z)+34)))
	cn = bc & 255
	co = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(z+bc&15)+64)))
	cq = co + cp*12
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+7)))
	if cn != dW {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cq)))
	bI = dX
	bJ = f
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK == cr {
		goto ay
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[12]))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[12]))))
	if dY != dZ {
		goto l
	}
az:
	cs = 1
	bI = bI + cs
	bJ = bJ + cs
	goto ax
ar:
	dQ = base.B2i32(f == 0)
	if f == 0 {
		goto i
	}
	br = dQ
	ac = x
	ad = bC
	ae = j
	af = a7
	ag = F
	ah = a8
	goto d
at:
	if bD != 0 {
		goto au
	}
	goto i
aA:
	if z != k {
		goto aB
	}
aC:
	cC = int32(uint32(q)>>13) & 1
	cD = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if cD != 0 {
		goto aD
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+276))
	cF = d8
	cG = 25311510
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	h = cH
	bg = base.B2i32(cH == 0)
	G = cC
	v = cG
	A = bf
	w = d9
	goto I
f:
	goto aA
m:
	cA = 1
	bF = bF + 48
	y = y + cA
	bG = bG + cA
	goto av
j:
	d6 = base.B2i32(uint32(j) <= uint32(y))
	if uint32(j) <= uint32(y) {
		bf = d6
		goto f
	}
	goto m
aF:
	d4 = base.B2i32(0 <= be)
	if 0 <= be {
		bf = d4
		goto f
	}
	d5 = base.B2i32(uint32(y) < uint32(j))
	if uint32(y) < uint32(j) {
		goto m
	}
	bf = d5
	goto f
g:
	goto aF
l:
	ct = 1
	cu = base.I32_extend16_s(dV)
	if cu <= ct {
		goto aG
	}
	cv = cu
aH:
	bd = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = co + bd*12
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+7)))
	if d0 != cn {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	bL = d1
	bM = f
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if bN == cx {
		goto aK
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[12]))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[12]))))
	if d2 != d3 {
		goto n
	}
aL:
	cy = 1
	bL = bL + cy
	bM = bM + cy
	goto aJ
ay:
	if bK != 0 {
		goto az
	}
	be = cp
	goto g
aG:
	cv = ct
	goto aH
aM:
	be = -1
	goto g
n:
	cz = bd + 1
	if cz != cv {
		bd = cz
		goto aI
	}
	goto aM
aK:
	if bN != 0 {
		goto aL
	}
	be = bd
	goto g
aB:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d7 = base.B2i32(k != cB)
	if k != cB {
		bt = d7
		ai = x
		aj = y
		ak = j
		al = z
		am = bf
		an = bG
		ao = n
		ap = r
		goto e
	}
	goto aC
aD:
	if cC != 0 {
		goto aN
	}
	cE = 25305755
aO:
	cF = cD
	cG = cE
	goto aE
aN:
	cE = 25305747
	goto aO
J:
	if bg != 0 {
		B = bg
		C = j
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = base.B2i32(cI == 0)
	g = cI
	goto K
L:
	if bh != 0 {
		bO = bh
		goto h
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(ec) <= uint32(h) {
		goto aP
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(ed) <= uint32(h) {
		goto aQ
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(h) < uint32(ee)) {
		cK = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(h))) = cK
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = h
		B = cK
		C = g
		goto b
	}
aP:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+552))
	cM = base.B2i32(cL == 0)
	if cL == 0 {
		bO = cM
		goto h
	}
	bi = cM
	goto M
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = h
	B = cJ
	C = g
	goto b
N:
	m.StepsLeft = b - 1
	Fn2242(m, g, h)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		aG = h
		aH = bi
		aI = G
		aJ = g
		aK = v
		aL = A
		aM = w
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = p
		aT = u
		aU = q
		aV = n
		aW = r
		aX = 0
		goto a
	}
	goto O
P:
	ej = *(*int32)(unsafe.Add(a, _consts[13]))
	bj = base.B2i32(ej == 0)
	goto Q
R:
	if bj != 0 {
		cR = bj
		bQ = g
		goto X
	}
	el = *(*int32)(unsafe.Add(a, _consts[14]))
	bk = el
	goto S
T:
	m.StepsLeft = b - 1
	en = m.T0[bk].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	cO = 1
	eo = m.G1
	if eo == cO {
		aG = h
		aH = bk
		aI = G
		aJ = g
		aK = v
		aL = A
		aM = w
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = p
		aT = u
		aU = q
		aV = n
		aW = r
		aX = cO
		goto a
	}
	bP = en
	goto U
V:
	eq = 28480488
	er = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = er - bP
	es = 28480524
	et = *(*int32)(unsafe.Add(a, _consts[16]))
	cP = et - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = cP
	cQ = cP
	goto W
Y:
	ev = *(*int32)(unsafe.Add(a, _consts[17]))
	bl = ev
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aG = h
		aH = bl
		aI = G
		aJ = bQ
		aK = v
		aL = A
		aM = w
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = p
		aT = u
		aU = q
		aV = n
		aW = r
		aX = 2
		goto a
	}
	goto ab
ac:
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = v
	if G != 0 {
		goto aR
	}
	bR = 25261872
aS:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	bm = ez
	bn = bR
	goto ad
aR:
	bR = 25314428
	goto aS
ae:
	cS = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	bS = bm
	bT = 25202014
	ab = s
	cT = cS
aU:
	eK = m.G1
	if eK == 2 {
		goto aV
	}
	cU = cS
aW:
	eR = m.G1
	if eR == 0 {
		goto aX
	}
	bV = cT
aY:
	eT = m.G1
	cV = 0
	if base.B2i32(eT == cV)|base.B2i32(cU == cV) != 0 {
		goto aZ
	}
	cW = ab
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e6 = m.G1
	if e6 == 1 {
		aG = bm
		aH = B
		aI = bn
		aJ = C
		aK = v
		aL = A
		aM = w
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = p
		aT = u
		aU = q
		aV = n
		aW = r
		aX = 3
		goto a
	}
	bq = cX
	goto af
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(bo)))
	eH = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bS = eG
	bT = eH
	ab = eI
	cT = eJ
	goto aU
a2:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bS
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	cX = 0
	goto o
aV:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cU = eQ
	goto aW
aX:
	eS = m.G0
	bU = eS - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ab
	bV = bU
	goto aY
aZ:
	m.StepsLeft = b - 1
	eU = Fn2329(m, bS, bT, ab)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto a2
	}
	cW = eU
	goto a0
a1:
	m.G0 = bV + 16
	cX = cW
	goto o
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bq
	H = bq
	aq = B
	ar = bn
	as = C
	at = v
	au = A
	av = w
	aw = f
	ax = i
	ay = o
	az = k
	aA = l
	aB = p
	aC = u
	aD = q
	aE = n
	aF = r
	goto c
ah:
	bs = ag + 1
	cY = base.B2i32(n != bs)
	if n != bs {
		ce = cY
		x = ac
		bC = ad
		j = ae
		a7 = af
		F = bs
		a8 = ah
		goto E
	}
	cZ = cY
	c0 = bs
	goto ai
aj:
	bu = ak + 1
	c1 = base.B2i32(p != bu)
	if p != bu {
		b5 = c1
		aZ = ai
		bA = aj
		Z = bu
		a0 = al
		a1 = am
		a2 = an
		b6 = l
		b7 = q
		bB = ao
		a3 = ap
		goto z
	}
	c2 = c1
	c3 = bu
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3339(m, I, J)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		aG = H
		aH = aq
		aI = ar
		aJ = as
		aK = at
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		aQ = az
		aR = aA
		aS = aB
		aT = aC
		aU = aD
		aV = aE
		aW = aF
		aX = 4
		goto a
	}
	goto am
an:
	c4 = H
	goto ao
aq:
	m.G0 = s + 16
	m.StepsLeft = b
	return c5
}
func Fn3852(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b5, b6, b7, b8, b9, d, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, c, a5, a6, aa, a7, ab, v, a8, ac, a9 int32
	var w, ad, ae, ba, x, cp, cq, cr, cs, ct, cu, cv, q, cw, cx, bb int32
	var cy, bc, ax, cz, bd, cA, cB, ay, az, o, i, p, aA, cC, cD, l int32
	var y, cE, be, cF, bf, cG, cH, af, cI, bg, ag, cJ, cK, cL, bh, cM int32
	var ah, cN, bi, bj, bk, cO, bl, bm, bn, ai, cP, bo, bp, bq, br, bs int32
	var g, cQ, aB, aC, aD, r, cR, bt, bu, h, z, bv, bw, aE, aF, cS int32
	var aj, ak, cT, cU, cV, al, cW, bx, by, am, aG, an, cX, cY, bz, ao int32
	var bA, bB, bC, bD, bE, bF, bG, cZ, bH, ap, aq, ar, aH, aI, aJ, j int32
	var aK, aL, c0, bI, bJ, s, as, A, c1, bK, t, c2, B, aM, aN, C int32
	var bL, c3, D, bM, bN, c4, u, k, E, aO, F, c5, c6, G, c7, bO int32
	var c8, c9, da, aP, db, bP, bQ, dc, aQ, aR, dd, de, df, at, dg, bR int32
	var dh, bS, aS, n, bT, bU, di, aT, aU, bV, bW, dj, au, dk, dl, aV int32
	var dm, bX, H, dn, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var do, dp, dq, dr, ds, dt, e, du, dv, dw int32
	var dx, V, W, bY, bZ, aW, b0, X, aX, aY, dy, b1, av, aZ, dz, b2 int64
	var Y, a0, a1, dA, b3, aw, a2, a3, b4, a4, Z int64
	f = 0
	b5 = m.G1
	if b5 == 2 {
		goto i
	}
	c = l0
	a5 = f
	a6 = f
	aa = f
	a7 = f
	ab = f
	V = 0
	v = f
	a8 = f
	ac = f
	a9 = f
	w = f
	ad = f
	ae = f
	ba = f
	x = f
j:
	cp = m.G1
	if cp == 2 {
		goto k
	}
	q = f
l:
	cw = m.G1
	if cw == 0 {
		goto m
	}
	ay = a5
	az = a6
	o = a7
	i = a8
	p = a9
	aA = ba
n:
	cC = m.G1
	if cC == 0 {
		goto o
	}
	l = ay
	y = az
p:
	cE = m.G1
	if y != 0 {
		goto q
	}
	be = 1
r:
	if be != 0 {
		goto s
	}
	ag = y
t:
	cJ = m.G1
	if cJ != 0 {
		goto u
	}
	W = base.I64_extend_i32_u(l)
v:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	ah = o
x:
	cN = m.G1
	if ah != 0 {
		goto y
	}
	bi = 1
z:
	if bi == 0 {
		bn = ag
		ai = ah
		bZ = W
		goto A
	}
	bj = ag
	bk = ah
	bY = W
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	bn = bj
	ai = bk
	bZ = bY
A:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	bq = bn
E:
	br = l
	bs = bq
	g = ai
	aW = bZ
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	aC = bs
	aD = ab
	r = ac
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	bt = br
	bu = aC
J:
	h = bt
	z = bu
	bv = aa
	bw = aD
	aE = ad
	aF = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if cS == 0 {
		goto L
	}
	aj = bv
	ak = bw
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
	al = aj
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	bB = h
	bC = z
	bD = al
	bE = ak
	bF = aE
	bG = aF
Q:
	cZ = m.G1
	if cZ == 0 {
		goto R
	}
	bH = bE
	ap = bF
	aq = bG
	ar = x
S:
	aH = bB
	aI = bC
	aJ = bD
	j = bH
	X = aW
	aK = v
	aL = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	u = aH
	k = aI
	E = aJ
	a2 = X
	aO = aK
	F = aL
U:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	G = aO
W:
	c7 = m.G1
	if G != 0 {
		goto X
	}
	bO = 1
Y:
	if bO != 0 {
		goto Z
	}
	bQ = G
aa:
	dc = m.G1
	if dc == 0 {
		goto ab
	}
	a3 = a2
	aR = F
ac:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(q == 4) != 0 {
		goto ad
	}
	at = u
ae:
	dg = m.G1
	if dg == 0 {
		goto af
	}
ag:
	bR = at
ah:
	dh = m.G1
	if dh == 0 {
		goto ai
	}
	au = j
e:
	dk = m.G1
	if dk == 0 {
		goto aj
	}
	aV = au
f:
	dm = m.G1
	if dm == 0 {
		goto ak
	}
	bX = r
al:
	H = bX
b:
	dn = m.G1
	if dn == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 68
	b9 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ca
	a5 = co
	a6 = cb
	aa = cn
	a7 = cc
	ab = cd
	V = dx
	v = cg
	a8 = ce
	ac = cf
	a9 = ch
	w = ci
	ad = cj
	ae = ck
	ba = cl
	x = cm
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = U
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 68
	m.StepsLeft = b
	return 0
k:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	q = cv
	goto l
m:
	cx = m.G0
	bb = cx - 16
	m.G0 = bb
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ax != 0 {
		goto an
	}
	bd = 0
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ay = bc
	az = ax
	o = cB
	i = bd
	p = bb
	aA = cA
	goto n
an:
	cz = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bd = cz
	goto ao
o:
	if o != 0 {
		br = ay
		bs = az
		g = o
		aW = V
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, _consts[18]))
	l = i * 24
	y = cD
	goto p
q:
	be = cE
	goto r
s:
	cF = m.G1
	bf = 0
	if base.B2i32(cF == bf)|base.B2i32(q == bf) != 0 {
		goto ap
	}
	af = y
aq:
	cI = m.G1
	if af != 0 {
		goto ar
	}
	bg = 1
as:
	if bg == 0 {
		bj = af
		bk = o
		bY = V
		goto B
	}
	ag = af
	goto t
ap:
	m.StepsLeft = b - 1
	cG = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		I = l
		J = y
		K = aa
		L = o
		N = ab
		Z = V
		O = v
		P = ac
		Q = w
		R = ad
		S = ae
		T = x
		U = 0
		goto a
	}
	af = cG
	goto aq
ar:
	bg = cI
	goto as
u:
	W = V
	goto v
w:
	m.StepsLeft = b - 1
	cL = Fn2251(m, W)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cM = m.G1
	if cM == bh {
		I = l
		J = ag
		K = aa
		L = o
		N = ab
		Z = W
		O = v
		P = ac
		Q = w
		R = ad
		S = ae
		T = x
		U = bh
		goto a
	}
	ah = cL
	goto x
y:
	bi = cN
	goto z
C:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bl
	if l != 0 {
		goto at
	}
	bm = bl
au:
	H = bm
	goto b
at:
	bm = 7
	goto au
D:
	bo = 0
	bp = base.B2i32(l == bo)
	if bp == bo {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ai
	bq = bp
	goto E
av:
	base.MemoryFill(m, ai, int32(0), l)
	goto aw
G:
	aB = 0
	aC = base.B2i32(i <= aB)
	aD = aB
	r = aB
	goto H
I:
	if aC != 0 {
		au = aD
		goto e
	}
	bt = g + 8
	bu = 0
	goto J
L:
	aj = p + 12
	ak = p + 8
	goto M
N:
	m.StepsLeft = b - 1
	cU = Fn3863(m, c, z, aj, ak)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		I = h
		J = z
		K = aj
		L = g
		N = ak
		Z = aW
		O = v
		P = r
		Q = w
		R = aE
		S = aF
		T = x
		U = 2
		goto a
	}
	al = cU
	goto O
P:
	if al != 0 {
		goto ax
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = b0
	bx = 8
	by = h + bx
	*(*int64)(unsafe.Add(a, uint32(by))) = b0
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h-4))) = am
	aG = h - bx
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = an
	m.StepsLeft = b - 1
	cX = Fn3784(m, an, am, h, by)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		goto ay
	}
az:
	bz = h + 24
	ao = z + 1
	bA = base.B2i32(ao < i)
	if ao < i {
		h = bz
		z = ao
		bv = bA
		bw = an
		aE = am
		aF = aG
		goto K
	}
	bB = bz
	bC = ao
	bD = bA
	bE = an
	bF = am
	bG = aG
	goto Q
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	H = al
	goto b
ay:
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(cY)
	goto az
R:
	bH = 0
	ap = i & 2147483646
	aq = g + 40
	ar = i & 1
	goto S
T:
	bI = -1
	bJ = 0
	if i != 1 {
		goto aA
	}
	aN = bJ
	C = bI
	a0 = X
aB:
	bL = g + aN*24
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+13)))
	if c3 != 0 {
		D = C
		aw = a0
		goto c
	}
	if 0 <= C {
		goto aC
	}
	b3 = a0
aD:
	D = aN
	aw = b3
c:
	if D < 0 {
		au = j
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bN = j + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	u = c4
	k = bN
	E = D
	a2 = aw
	aO = base.B2i32(bN < bM)
	F = bM
	goto U
aA:
	s = aq
	as = bJ
	A = bI
	aX = X
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(s-27))))
	if c1 != 0 {
		t = A
		av = aX
		goto g
	}
	if 0 <= A {
		goto aF
	}
	b1 = aX
aG:
	t = as
	av = b1
g:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(s-3))))
	if c2 != 0 {
		B = t
		Y = av
		goto h
	}
	if 0 <= t {
		goto aH
	}
	b2 = av
aI:
	B = as + 1
	Y = b2
h:
	aM = as + 2
	if ap != aM {
		s = s + 48
		as = aM
		A = B
		aX = Y
		goto aE
	}
	if ar == 0 {
		D = B
		aw = Y
		goto c
	}
	aN = aM
	C = B
	a0 = Y
	goto aB
aF:
	bK = 24
	aY = *(*int64)(unsafe.Add(a, uint32(s-bK)))
	dy = *(*int64)(unsafe.Add(a, uint32(g+A*bK)+16))
	if dy <= aY {
		t = A
		av = aY
		goto g
	}
	b1 = aY
	goto aG
aH:
	aZ = *(*int64)(unsafe.Add(a, uint32(s)))
	dz = *(*int64)(unsafe.Add(a, uint32(g+t*24)+16))
	if dz <= aZ {
		B = t
		Y = aZ
		goto h
	}
	b2 = aZ
	goto aI
aC:
	a1 = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	dA = *(*int64)(unsafe.Add(a, uint32(g+C*24)+16))
	if dA <= a1 {
		D = C
		aw = a1
		goto c
	}
	b3 = a1
	goto aD
V:
	if aO != 0 {
		bR = u
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[18]))
	G = c6
	goto W
X:
	bO = c7
	goto Y
Z:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(q == 3) != 0 {
		goto aJ
	}
	aP = G
aK:
	db = m.G1
	if aP != 0 {
		goto aL
	}
	bP = 1
aM:
	if bP == 0 {
		aV = j
		goto f
	}
	bQ = aP
	goto aa
aJ:
	m.StepsLeft = b - 1
	c9 = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		I = u
		J = k
		K = E
		L = g
		N = j
		Z = a2
		O = G
		P = r
		Q = F
		R = ap
		S = aq
		T = ar
		U = 3
		goto a
	}
	aP = c9
	goto aK
aL:
	bP = db
	goto aM
ab:
	if F != 0 {
		goto aN
	}
	aQ = 32
aO:
	a3 = base.I64_extend_i32_u(aQ * 12)
	aR = aQ
	goto ac
aN:
	aQ = F << 1
	goto aO
ad:
	m.StepsLeft = b - 1
	de = Fn2254(m, u, a3)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		I = u
		J = k
		K = E
		L = g
		N = j
		Z = a3
		O = bQ
		P = r
		Q = aR
		R = ap
		S = aq
		T = ar
		U = 4
		goto a
	}
	at = de
	goto ae
af:
	if at == 0 {
		aV = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = at
	goto ag
ai:
	bS = 12
	aS = k*bS + bR
	*(*int32)(unsafe.Add(a, uint32(aS-bS))) = E
	n = g + E*24
	b4 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	bT = 2147483647
	*(*int32)(unsafe.Add(a, uint32(aS-4))) = base.I32_wrap_i64(b4) & bT
	a4 = int64(uint64(b4) >> 32)
	bU = base.I32_wrap_i64(a4) & bT
	*(*int32)(unsafe.Add(a, uint32(aS-8))) = bU
	if aA <= bU {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = n + 8
	m.StepsLeft = b - 1
	bV = Fn3784(m, di, aT, aU, n+16)
	a = m.M
	b = m.StepsLeft
	bW = base.B2i32(bV == 0)
	if bV == 0 {
		aH = n
		aI = k
		aJ = bW
		j = k
		X = a4
		aK = aU
		aL = aT
		goto d
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(dj)
	aH = n
	aI = k
	aJ = bW
	j = k
	X = a4
	aK = aU
	aL = aT
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k
	H = 267
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = au
	dl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dl & -9
	H = r
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aV
	bX = 7
	goto al
am:
	m.G0 = p + 16
	m.StepsLeft = b
	return H
}
func Fn3897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[19]))))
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[20]))))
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
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[21]))))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(az)+uint32(_consts[20]))))
	if uint32(c0+bz) <= uint32(c) {
		n = c
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[22]))))
	if bA&(c^bz)&1 != 0 {
		n = c
		goto i
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bA&254)+uint32(_consts[23]))))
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
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[24]))))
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
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[24]))))
	if uint32(int32(uint32(bD)>>3)+bD&7) < uint32(n) {
		N = n
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))))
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
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))))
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
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[19]))))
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
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[20]))))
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
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[21]))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+uint32(_consts[20]))))
	if uint32(di+b6) <= uint32(d) {
		o = d
		goto l
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[22]))))
	if b7&(d^b6)&1 != 0 {
		o = d
		goto l
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b7&254)+uint32(_consts[23]))))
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
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[24]))))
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
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[24]))))
	if uint32(int32(uint32(ca)>>3)+ca&7) < uint32(o) {
		V = o
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[25]))))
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
	dl = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[25]))))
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
func Fn4384(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, eO, eP, eQ, eR, eS, bO, eT, eU, eV, cW, aT, aU, eW, eX, eY int32
	var eZ, e0, e1, e2, d, e3, e4, aV, e5, cX, bP, e6, e7, c, e8, aW int32
	var e9, fa, fb, fc, fd, bQ, fe, ff, fg, u, bR, bS, fh, fi, fj, fk int32
	var fl, fm, fn, bT, fo, cY, fp, fq, v, fr, bU, fs, bV, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, aX, c7, ft, bW, fu, fv, c8, fw, fx, c9, da int32
	var db, dc, fy, fz, fA, fB, fC, fD, bX, fE, fF, fG, dd, de, fH, av int32
	var fI, df, aY, fJ, fK, fL, bY, fM, fN, fO, fP, fQ, bZ, fR, fS, fT int32
	var aw, dg, dh, fU, fV, fW, fX, fY, fZ, f0, di, f1, f2, f3, b0, b1 int32
	var f4, dj, dk, f5, f6, dl, f7, f8, f9, ga, gb, gc, gd, b2, ge, gf int32
	var gg, dm, gh, ax, gi, dn, do, o, gj, dp, gk, gl, gm, gn, gp, aZ int32
	var gq, gr, gs, gt, a0, w, a1, dq, gu, gv, gw, gx, gy, gz, gA, b3 int32
	var gB, gC, dr, ay, gD, ds, gE, gF, gG, gH, b4, gI, gJ, dt, b5, gK int32
	var b6, gL, gM, gN, du, dv, dw, gO, gP, gQ, gR, gS, gT, a2, gU, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, dx, g6, g7, N, dy, g8 int32
	var az, dz, a3, dA, dB, dC, g9, ha, p, a4, hb, hc, dD, hd, b7, b8 int32
	var he, b9, dE, hf, dF, dG, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var dH, hq, hr, dI, hs, dJ, ht, a5, ca, hu, a6, hv, hw, hx, hy, hz int32
	var aA, hA, hB, hC, hD, hE, x, O, dK, cb, a7, hF, hG, hH, hI, hJ int32
	var hK, hL, y, hM, hN, a8, hO, dL, cc, hP, hQ, i, hR, z, hS, hT int32
	var dM, hU, P, hV, hW, dN, hX, hY, aB, hZ, dO, dP, dQ, cd, h0, h1 int32
	var h2, a9, h3, dR, dS, ba, h4, h5, h6, h7, h8, Q, R, S, T, U int32
	var V, h9, ia, ib, ic, id, ie, aC, ig, ih, ii, dT, ij, bb, ik, il int32
	var dU, im, dV, in, W, ce, io, dW, ip, iq, ir, is, it, cf, iu, iv int32
	var iw, bc, A, dX, ix, iy, iz, iA, iB, iC, iD, bd, iE, iF, cg, j int32
	var iG, dY, ch, iH, dZ, iI, iJ, be, iK, iL, iM, bf, iN, iO, d0, iP int32
	var ci, iQ, bg, cj, iR, iS, iT, d1, iU, ck, cl, cm, iV, iW, iX, iY int32
	var iZ, i0, cn, i1, i2, i3, d2, i4, q, i5, i6, i7, i8, bh, i9, bi int32
	var ja, jb, jc, jd, je, aD, jf, jg, jh, ji, jj, B, X, d3, co, bj int32
	var jk, jl, jm, jn, jo, jp, jq, C, jr, js, bk, jt, d4, cp, ju, jv int32
	var k, jw, D, jx, jy, d5, jz, Y, jA, jB, d6, jC, jD, aE, jE, d7 int32
	var d8, d9, cq, jF, jG, jH, bl, jI, ea, eb, bm, jJ, jK, jL, jM, jN int32
	var Z, aa, ab, ac, ad, ae, jO, jP, jQ, jR, jS, jT, aF, jU, jV, jW int32
	var ec, jX, aG, jY, jZ, bn, j0, j1, j2, j3, j4, aH, j5, j6, j7, j8 int32
	var j9, E, af, ed, cr, bo, ka, kb, kc, kd, ke, kf, kg, F, kh, ki int32
	var bp, kj, ee, cs, kk, kl, l, km, G, kn, ko, ef, kp, ag, kq, kr int32
	var eg, ks, kt, aI, ku, eh, ei, ej, ct, kv, kw, kx, bq, ky, ek, el int32
	var br, kz, kA, kB, kC, kD, ah, ai, aj, ak, al, am, kE, kF, kG, kH int32
	var kI, kJ, aJ, kK, kL, kM, em, kN, cu, kO, kP, bs, kQ, bt, kR, kS int32
	var kT, kU, kV, aK, kW, kX, kY, kZ, k0, H, an, en, cv, bu, k1, k2 int32
	var k3, k4, k5, k6, k7, I, k8, k9, bv, la, eo, cw, lb, lc, n, ld int32
	var J, le, lf, ep, lg, ao, lh, li, eq, lj, lk, aL, ll, er, es, et int32
	var cx, lm, ln, lo, bw, lp, eu, ev, bx, lq, lr, ls, lt, lu, ap, aq int32
	var ar, as, at, au, lv, lw, lx, ly, lz, lA, aM, lB, lC, lD, ew, lE int32
	var cy, lF, lG, aN, lH, lI, lJ, by, lK, lL, aO, lM, ex, lN, lO, lP int32
	var lQ, lR, bz, lS, lT, lU, lV, bA, K, bB, ey, lW, lX, lY, lZ, l0 int32
	var l1, l2, cz, l3, l4, ez, aP, l5, eA, l6, l7, l8, l9, cA, ma, mb int32
	var eB, cB, mc, cC, md, me, mf, eC, eD, eE, mg, mh, mi, mj, mk, ml int32
	var bC, mm, mn, mo, mp, mq, bD, r, bE, mr, cD, cE, ms, mt, mu, mv int32
	var eF, s, cF, mw, eG, bF, bG, mx, cG, cH, my, mz, cI, mA, eH, cJ int32
	var L, bH, bI, mB, cK, cL, mC, mD, mE, mF, eI, t, cM, mG, eJ, bJ int32
	var bK, mH, cN, cO, mI, mJ, cP, mK, eK, cQ, aQ, bL, bM, mL, cR, cS int32
	var mM, mN, cT, mO, eL, eM, aR, bN, cU, mP, mQ, mR, mS, mT, mU, e int32
	var f, g, h, mV, mW, mX, mY, mZ, m0, cV, m1, m2, m3 int32
	var eN int64
	_, _, _, _, _ = gL, hp, il, md, mT
	aS = 0
	eO = m.G1
	if eO == 2 {
		goto G
	}
	cW = aS
	aT = aS
	aU = aS
H:
	eW = m.G1
	if eW == 2 {
		goto I
	}
	d = aS
J:
	e3 = m.G1
	if e3 == 0 {
		goto K
	}
	aV = cW
L:
	e5 = m.G1
	cX = 0
	if base.B2i32(e5 == cX)|base.B2i32(d == cX) != 0 {
		goto M
	}
	c = aV
N:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
	av = aT
P:
	fI = m.G1
	if fI == 0 {
		goto Q
	}
	aY = aU
R:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 2) != 0 {
		goto S
	}
T:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
	ax = av
V:
	gi = m.G1
	if gi == 0 {
		goto W
	}
	o = aY
X:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
Z:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	a5 = c
	ca = ax
ad:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	bb = a5
af:
	ik = m.G1
	if ik == 0 {
		goto ag
	}
	W = bb
	ce = ca
ah:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	q = ce
aj:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
al:
	i7 = m.G1
	if i7 == 0 {
		goto am
	}
	bh = W
an:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
	aG = bh
ap:
	jY = m.G1
	if jY == 0 {
		goto aq
	}
ar:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	cu = aG
at:
	kO = m.G1
	if kO == 0 {
		goto au
	}
	bs = cu
av:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(d == 11) != 0 {
		goto aw
	}
	cy = bs
ax:
	lF = m.G1
	if lF == 0 {
		goto ay
	}
	aN = cy
az:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
	by = q
aB:
	lK = m.G1
	if lK == 0 {
		goto aC
	}
	aO = o
aD:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(d == 13) != 0 {
		goto aE
	}
aF:
	mq = m.G1
	if mq == 0 {
		goto aG
	}
	r = aN
	bE = by
aH:
	mr = m.G1
	if mr == 0 {
		goto aI
	}
	cE = bE
aJ:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(d == 14) != 0 {
		goto aK
	}
aL:
	mu = m.G1
	if mu == 0 {
		goto aM
	}
	eF = r
aN:
	s = eF
	cF = cE
j:
	mw = m.G1
	if mw == 0 {
		goto aO
	}
	bF = cF
	bG = aO
aP:
	mx = m.G1
	if mx == 0 {
		goto aQ
	}
	cH = bG
aR:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(d == 15) != 0 {
		goto aS
	}
aT:
	cI = cH
k:
	mA = m.G1
	if mA == 0 {
		goto aU
	}
	L = s
	bH = bF
	bI = cI
aV:
	mB = m.G1
	if mB == 0 {
		goto aW
	}
	cL = bI
aX:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(d == 16) != 0 {
		goto aY
	}
aZ:
	mE = m.G1
	if mE == 0 {
		goto a0
	}
	eI = L
a1:
	t = eI
	cM = cL
l:
	mG = m.G1
	if mG == 0 {
		goto a2
	}
	bJ = bH
	bK = cM
a3:
	mH = m.G1
	if mH == 0 {
		goto a4
	}
	cO = bK
a5:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(d == 17) != 0 {
		goto a6
	}
a7:
	cP = cO
m:
	mK = m.G1
	if mK == 0 {
		goto a8
	}
	aQ = t
	bL = bJ
	bM = cP
a9:
	mL = m.G1
	if mL == 0 {
		goto ba
	}
	cS = bM
bb:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 18) != 0 {
		goto bc
	}
bd:
	cT = cS
n:
	mO = m.G1
	if mO == 0 {
		goto be
	}
	aR = aQ
	bN = bL
	cU = cT
bf:
	mP = m.G1
	if mP == 0 {
		goto bg
	}
bh:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(d == 19) != 0 {
		goto bi
	}
f:
	m.StepsLeft = b
	return
G:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bO)))
	eU = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	cW = eT
	aT = eV
	aU = eU
	goto H
a:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = h
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = e
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = g
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 12
	m.StepsLeft = b
	return
I:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	d = e2
	goto J
K:
	e4 = *(*int32)(unsafe.Add(a, _consts[26]))
	aV = e4
	goto L
M:
	bP = 0
	m.StepsLeft = b - 1
	e6 = Fn4368(m, 2, aV, bP, bP)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		e = aV
		f = aT
		g = aU
		h = bP
		goto a
	}
	c = e6
	goto N
O:
	aW = 0
	e9 = m.G1
	if e9 == 2 {
		goto bj
	}
	u = aW
	bR = aW
	bS = aW
bk:
	fh = m.G1
	if fh == 2 {
		goto bl
	}
	bT = aW
bm:
	fo = m.G1
	cY = 0
	if base.B2i32(fo == cY)|base.B2i32(bT == cY) != 0 {
		goto bn
	}
	v = bS
bo:
	fr = m.G1
	if fr == 0 {
		goto bp
	}
	bU = bR
bq:
	fs = m.G1
	if fs == 0 {
		goto br
	}
	aX = u
	c7 = bU
bs:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bT == 1) != 0 {
		goto bt
	}
	c8 = aX
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
o:
	fx = m.G1
	if fx == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	de = 1
	fH = m.G1
	if fH == de {
		e = c
		f = aT
		g = aU
		h = de
		goto a
	}
	av = dd
	goto P
bj:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 12
	fd = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ff = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	u = fe
	bR = fg
	bS = ff
	goto bk
q:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = dc
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = c9
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = db
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	dd = 0
	goto p
bl:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bT = fn
	goto bm
bn:
	m.StepsLeft = b - 1
	fp = Fn5775(m, 16)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		c9 = u
		da = bR
		db = bS
		dc = 0
		goto q
	}
	v = fp
	goto bo
bp:
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eN
	*(*int64)(unsafe.Add(a, uint32(v))) = eN
	bU = base.B2i32(u <= 0)
	goto bq
br:
	if bU != 0 {
		goto o
	}
	bV = 2
	cZ = 3
	c0 = int32(uint32(u) >> (uint(cZ) % 32))
	c1 = c0 | int32(uint32(int32(uint32(u)>>(uint(bV)%32))|u|c0)>>(uint(bV)%32))
	c2 = 4
	c3 = c1 | int32(uint32(c1)>>(uint(c2)%32))
	c4 = c3 | int32(uint32(c3)>>8)
	c5 = int32(uint32(c4) >> 16)
	c6 = (c4|c5)<<(uint(bV)%32) + c2
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	aX = c6 << (uint(cZ) % 32)
	c7 = c5
	goto bs
bt:
	bW = 1
	m.StepsLeft = b - 1
	fu = Fn5614(m, bW, aX)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == bW {
		c9 = aX
		da = c7
		db = v
		dc = bW
		goto q
	}
	c8 = fu
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c8
	goto o
bw:
	dd = v
	goto p
Q:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	df = c + 32
	*(*int32)(unsafe.Add(a, uint32(df))) = av
	aY = df
	goto R
S:
	m.StepsLeft = b - 1
	Fn4367(m, c)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		e = c
		f = av
		g = aY
		h = 2
		goto a
	}
	goto T
U:
	bY = 0
	fM = m.G1
	if fM == 2 {
		goto bx
	}
	aw = 25187278
	dg = bY
	dh = bY
by:
	fU = m.G1
	if fU == 2 {
		goto bz
	}
	di = bY
bA:
	f1 = m.G1
	if f1 == 0 {
		goto bB
	}
	b0 = dg
	b1 = dh
bC:
	f4 = m.G1
	dj = 0
	if base.B2i32(f4 == dj)|base.B2i32(di == dj) != 0 {
		goto bD
	}
	dl = aw
bE:
	f7 = m.G1
	if f7 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gh = m.G1
	if gh == 1 {
		e = c
		f = av
		g = aY
		h = 3
		goto a
	}
	ax = dm
	goto V
bx:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fS = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	aw = fR
	dg = fT
	dh = fS
	goto by
bG:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = dk
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aw
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b0
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	dm = 0
	goto r
bz:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	di = f0
	goto bA
bB:
	m.StepsLeft = b - 1
	f2 = Fn12676(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f3 = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	b0 = f2
	b1 = f3
	goto bC
bD:
	dk = 0
	m.StepsLeft = b - 1
	f5 = Fn9945(m, aw, b0, b1, dk)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bG
	}
	dl = f5
	goto bE
bF:
	dm = dl
	goto r
W:
	dn = *(*int32)(unsafe.Add(a, _consts[27]))
	if dn != 0 {
		goto bH
	}
	do = c
bI:
	o = do
	goto X
bH:
	do = dn
	goto bI
Y:
	dp = 0
	gk = m.G1
	if gk == 2 {
		goto bJ
	}
	a0 = o
	w = ax
	a1 = c
	dq = dp
bK:
	gu = m.G1
	if gu == 2 {
		goto bL
	}
	b3 = dp
bM:
	gB = m.G1
	if gB == 0 {
		goto bN
	}
	ay = dq
bO:
	gD = m.G1
	ds = 0
	if base.B2i32(gD == ds)|base.B2i32(b3 == ds) != 0 {
		goto bP
	}
bQ:
	gF = m.G1
	if gF == 0 {
		goto bR
	}
	b4 = a1
bS:
	gI = m.G1
	if gI == 0 {
		goto bT
	}
	b5 = w
bU:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(b3 == 1) != 0 {
		goto bV
	}
s:
	gN = m.G1
	if gN == 0 {
		goto bW
	}
t:
	gX = m.G1
	if gX == 1 {
		e = c
		f = ax
		g = o
		h = 4
		goto a
	}
	goto Z
bJ:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 16
	gp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gr = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a0 = gq
	w = gr
	a1 = gs
	dq = gt
	goto bK
u:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = dw
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a0
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = ay
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 16
	goto t
bL:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	b3 = gA
	goto bM
bN:
	gC = m.G0
	dr = gC - 16
	m.G0 = dr
	ay = dr
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn10694(m, a0, w, a1)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		du = w
		dv = a1
		dw = 0
		goto u
	}
	goto bQ
bR:
	gG = *(*int32)(unsafe.Add(a, _consts[28]))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+200))))
	b4 = base.B2i32(gH&1 == 0)
	goto bS
bT:
	if b4 != 0 {
		goto s
	}
	if w&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	gJ = Fn9954(m, w)
	a = m.M
	b = m.StepsLeft
	dt = gJ
bY:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = dt
	b5 = ay + 12
	goto bU
bX:
	dt = w<<8 | 14
	goto bY
bV:
	b6 = 1
	m.StepsLeft = b - 1
	gL = Fn10918(m, a0, 2929, b6, b5)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == b6 {
		du = b5
		dv = b4
		dw = b6
		goto u
	}
	goto s
bW:
	m.G0 = ay + 16
	goto t
aa:
	gZ = m.G1
	if gZ == 2 {
		goto bZ
	}
	dx = 0
b0:
	g6 = m.G1
	if g6 == 0 {
		goto b1
	}
b2:
	hf = m.G1
	dF = 0
	if base.B2i32(hf == dF)|base.B2i32(dx == dF) != 0 {
		goto b3
	}
b4:
	hh = m.G1
	if hh == 0 {
		goto b5
	}
v:
	hn = m.G1
	if hn == 1 {
		e = c
		f = ax
		g = o
		h = 5
		goto a
	}
	goto ab
b6:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = dG
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	goto v
bZ:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dx = g5
	goto b0
b1:
	g7 = m.G0
	N = g7 - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if dy&30 != 2 {
		goto w
	}
	if dy&4096 != 0 {
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	az = g8
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = az | 4096
	if dz == az {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == a3 {
		goto b8
	}
	dA = a3
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if az != a3 {
		az = a3
		goto b7
	}
w:
	dB = *(*int32)(unsafe.Add(a, _consts[29]))
	if dB == 0 {
		goto ca
	}
	p = dB
cb:
	a4 = *(*int32)(unsafe.Add(a, uint32(p+132)))
	hb = *(*int32)(unsafe.Add(a, uint32(p+136)))
	if a4 != hb {
		goto cc
	}
	dD = p + 128
	hd = *(*int32)(unsafe.Add(a, uint32(dD)))
	if a4 != 0 {
		goto cd
	}
	b7 = 64
ce:
	m.StepsLeft = b - 1
	b8 = Fn12695(m, hd, b7<<2)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(p+136))) = b7
	*(*int32)(unsafe.Add(a, uint32(dD))) = b8
	he = *(*int32)(unsafe.Add(a, uint32(p+132)))
	b9 = he
	dE = b8
cf:
	*(*int32)(unsafe.Add(a, uint32(p+132))) = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(dE+b9<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = N + 8
g:
	m.G0 = N + 16
	goto v
b8:
	dA = dz
	goto b9
ca:
	dC = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dC
	g9 = *(*int32)(unsafe.Add(a, uint32(dC+28)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+12)))
	p = ha
	goto cb
cc:
	hc = *(*int32)(unsafe.Add(a, uint32(p+128)))
	b9 = a4
	dE = hc
	goto cf
cd:
	b7 = a4 << 1
	goto ce
b3:
	dG = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25167408, dG)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto b6
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	hp = 28506212
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	*(*int32)(unsafe.Add(a, uint32(c+68))) = 2095
	dH = *(*int32)(unsafe.Add(a, _consts[31]))
	hq = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = hq | 131072
	hr = *(*int32)(unsafe.Add(a, _consts[31]))
	dI = hr + 94
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	dJ = hs | 16
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(dJ)
	ht = *(*int32)(unsafe.Add(a, _consts[31]))
	a5 = ht
	ca = dJ
	goto ad
ae:
	a6 = 0
	hv = m.G1
	if hv == 2 {
		goto cg
	}
	x = 25187283
	O = a5
	dK = a6
	cb = a6
	a7 = a6
ch:
	hF = m.G1
	if hF == 2 {
		goto ci
	}
	y = a6
cj:
	hM = m.G1
	if hM == 0 {
		goto ck
	}
	a8 = dK
cl:
	hO = m.G1
	dL = 0
	if base.B2i32(hO == dL)|base.B2i32(y == dL) != 0 {
		goto cm
	}
	i = a8
cn:
	hR = m.G1
	if hR != 0 {
		goto co
	}
	z = i + 32
cp:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(y == 1) != 0 {
		goto cq
	}
	P = a7
cr:
	hV = m.G1
	if hV == 0 {
		goto cs
	}
ct:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(y == 2) != 0 {
		goto cu
	}
	aB = O
cv:
	hZ = m.G1
	if hZ == 0 {
		goto cw
	}
	cd = aB
cx:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(y == 3) != 0 {
		goto cy
	}
	a9 = cd
cz:
	h3 = m.G1
	if h3 == 0 {
		goto cA
	}
	ba = x
cB:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(y == 4) != 0 {
		goto cC
	}
cD:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(y == 5) != 0 {
		goto cE
	}
cF:
	h8 = m.G1
	if h8 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ij = m.G1
	if ij == 1 {
		e = a5
		f = ca
		g = o
		h = 6
		goto a
	}
	bb = dT
	goto af
cg:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 20
	hz = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(aA)))
	hB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = hA
	O = hE
	dK = hB
	cb = hC
	a7 = hD
	goto ch
b:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = V
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = Q
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = U
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 20
	dT = 0
	goto x
ci:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	y = hL
	goto cj
ck:
	hN = *(*int32)(unsafe.Add(a, _consts[26]))
	a8 = hN
	goto cl
cm:
	cc = 0
	m.StepsLeft = b - 1
	hP = Fn4368(m, 2, a8, cc, cc)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		Q = x
		R = O
		S = a8
		T = cb
		U = a7
		V = cc
		goto b
	}
	i = hP
	goto cn
co:
	z = cb
	goto cp
cq:
	m.StepsLeft = b - 1
	hT = Fn9983(m, 0)
	a = m.M
	b = m.StepsLeft
	dM = 1
	hU = m.G1
	if hU == dM {
		Q = x
		R = O
		S = i
		T = z
		U = a7
		V = dM
		goto b
	}
	P = hT
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(z))) = P
	goto ct
cu:
	dN = 1
	m.StepsLeft = b - 1
	hX = Fn4366(m, i, O, dN)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == dN {
		Q = x
		R = O
		S = i
		T = z
		U = P
		V = 2
		goto b
	}
	aB = hX
	goto cv
cw:
	switch aB {
	case 0, 10:
		dQ = aB
		goto cH
	default:
	}
	dO = 68
	dP = *(*int32)(unsafe.Add(a, uint32(aB+dO)))
	*(*int32)(unsafe.Add(a, uint32(i+dO))) = dP
	dQ = dP
cH:
	cd = dQ
	goto cx
cy:
	m.StepsLeft = b - 1
	h1 = Fn9947(m, x)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		Q = x
		R = cd
		S = i
		T = z
		U = P
		V = 3
		goto b
	}
	a9 = h1
	goto cz
cA:
	dR = *(*int32)(unsafe.Add(a, _consts[27]))
	if dR != 0 {
		goto cI
	}
	dS = i
cJ:
	ba = dS
	goto cB
cI:
	dS = dR
	goto cJ
cC:
	m.StepsLeft = b - 1
	Fn10735(m, ba, a9, i)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		Q = ba
		R = a9
		S = i
		T = z
		U = P
		V = 4
		goto b
	}
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn11071(m, i)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		Q = ba
		R = a9
		S = i
		T = z
		U = P
		V = 5
		goto b
	}
	goto cF
cG:
	dT = i
	goto x
ag:
	il = 28506220
	*(*int32)(unsafe.Add(a, _consts[27])) = bb
	dU = bb + 94
	im = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	dV = im | 16
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(dV)
	in = *(*int32)(unsafe.Add(a, _consts[27]))
	W = in
	ce = dV
	goto ah
ai:
	dW = 0
	ip = m.G1
	if ip == 2 {
		goto cK
	}
	bc = 25187283
	A = 6
	dX = dW
cL:
	ix = m.G1
	if ix == 2 {
		goto cM
	}
	bd = dW
cN:
	iE = m.G1
	if iE == 0 {
		goto cO
	}
	j = dX
cP:
	iG = m.G1
	if iG == 0 {
		goto cQ
	}
	ch = bc
cR:
	iH = m.G1
	dZ = 0
	if base.B2i32(iH == dZ)|base.B2i32(bd == dZ) != 0 {
		goto cS
	}
cT:
	iJ = m.G1
	if iJ == 0 {
		goto cU
	}
	be = ch
y:
	iK = m.G1
	if iK == 0 {
		goto cV
	}
	bf = be
cW:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bd == 1) != 0 {
		goto cX
	}
	ci = bf
cY:
	iQ = m.G1
	if iQ == 0 {
		goto cZ
	}
	bg = ci
	cj = A
c0:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(bd == 2) != 0 {
		goto c1
	}
	d1 = bg
c2:
	iU = m.G1
	if iU == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	i4 = m.G1
	if i4 == 1 {
		e = W
		f = ce
		g = o
		h = 7
		goto a
	}
	q = d2
	goto aj
cK:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cf)))
	iv = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	bc = iu
	A = iw
	dX = iv
	goto cL
h:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = cm
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ck
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = j
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 12
	d2 = 0
	goto z
cM:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	bd = iD
	goto cN
cO:
	iF = m.G0
	cg = iF - 32
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = 1610612736
	j = cg
	goto cP
cQ:
	if bc != 0 {
		be = bc
		goto y
	}
	dY = 25404065
	if A == 0 {
		be = dY
		goto y
	}
	ch = dY
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		ck = ch
		cl = A
		cm = 0
		goto h
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	iL = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = iL
	iM = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(iM)
	bf = j + 4
	goto cW
cX:
	m.StepsLeft = b - 1
	iO = Fn9477(m, bf)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	iP = m.G1
	if iP == d0 {
		ck = bf
		cl = A
		cm = d0
		goto h
	}
	ci = iO
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ci
	bg = j + 4
	cj = j + 30
	goto c0
c1:
	m.StepsLeft = b - 1
	iS = Fn9451(m, 28507696, bg, cj)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		ck = bg
		cl = cj
		cm = 2
		goto h
	}
	d1 = iS
	goto c2
c3:
	m.G0 = j + 32
	d2 = d1
	goto z
ak:
	m.StepsLeft = b - 1
	Fn10563(m, W, W, q)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		e = W
		f = q
		g = o
		h = 8
		goto a
	}
	goto al
am:
	i8 = *(*int32)(unsafe.Add(a, _consts[27]))
	bh = i8
	goto an
ao:
	bi = 0
	ja = m.G1
	if ja == 2 {
		goto c4
	}
	B = 25268908
	X = bh
	d3 = bi
	co = bi
	bj = bi
c5:
	jk = m.G1
	if jk == 2 {
		goto c6
	}
	C = bi
c7:
	jr = m.G1
	if jr == 0 {
		goto c8
	}
	bk = d3
c9:
	jt = m.G1
	d4 = 0
	if base.B2i32(jt == d4)|base.B2i32(C == d4) != 0 {
		goto da
	}
	k = bk
db:
	jw = m.G1
	if jw != 0 {
		goto dc
	}
	D = k + 32
dd:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(C == 1) != 0 {
		goto de
	}
	Y = bj
df:
	jA = m.G1
	if jA == 0 {
		goto dg
	}
dh:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(C == 2) != 0 {
		goto di
	}
	aE = X
dj:
	jE = m.G1
	if jE == 0 {
		goto dk
	}
	cq = aE
dl:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(C == 3) != 0 {
		goto dm
	}
	bl = cq
dn:
	jI = m.G1
	if jI == 0 {
		goto do
	}
	bm = B
dp:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(C == 4) != 0 {
		goto dq
	}
dr:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(C == 5) != 0 {
		goto ds
	}
dt:
	jN = m.G1
	if jN == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jX = m.G1
	if jX == 1 {
		e = bh
		f = q
		g = o
		h = 9
		goto a
	}
	aG = ec
	goto ap
c4:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 20
	je = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(aD)))
	jg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	B = jf
	X = jj
	d3 = jg
	co = jh
	bj = ji
	goto c5
c:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = ae
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Z
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ad
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 20
	ec = 0
	goto A
c6:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	C = jq
	goto c7
c8:
	js = *(*int32)(unsafe.Add(a, _consts[26]))
	bk = js
	goto c9
da:
	cp = 0
	m.StepsLeft = b - 1
	ju = Fn4368(m, 2, bk, cp, cp)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		Z = B
		aa = X
		ab = bk
		ac = co
		ad = bj
		ae = cp
		goto c
	}
	k = ju
	goto db
dc:
	D = co
	goto dd
de:
	m.StepsLeft = b - 1
	jy = Fn9983(m, 0)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	jz = m.G1
	if jz == d5 {
		Z = B
		aa = X
		ab = k
		ac = D
		ad = bj
		ae = d5
		goto c
	}
	Y = jy
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	goto dh
di:
	d6 = 1
	m.StepsLeft = b - 1
	jC = Fn4366(m, k, X, d6)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == d6 {
		Z = B
		aa = X
		ab = k
		ac = D
		ad = Y
		ae = 2
		goto c
	}
	aE = jC
	goto dj
dk:
	switch aE {
	case 0, 10:
		d9 = aE
		goto dv
	default:
	}
	d7 = 68
	d8 = *(*int32)(unsafe.Add(a, uint32(aE+d7)))
	*(*int32)(unsafe.Add(a, uint32(k+d7))) = d8
	d9 = d8
dv:
	cq = d9
	goto dl
dm:
	m.StepsLeft = b - 1
	jG = Fn9947(m, B)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		Z = B
		aa = cq
		ab = k
		ac = D
		ad = Y
		ae = 3
		goto c
	}
	bl = jG
	goto dn
do:
	ea = *(*int32)(unsafe.Add(a, _consts[27]))
	if ea != 0 {
		goto dw
	}
	eb = k
dx:
	bm = eb
	goto dp
dw:
	eb = ea
	goto dx
dq:
	m.StepsLeft = b - 1
	Fn10735(m, bm, bl, k)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		Z = bm
		aa = bl
		ab = k
		ac = D
		ad = Y
		ae = 4
		goto c
	}
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn11071(m, k)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		Z = bm
		aa = bl
		ab = k
		ac = D
		ad = Y
		ae = 5
		goto c
	}
	goto dt
du:
	ec = k
	goto A
aq:
	*(*int32)(unsafe.Add(a, _consts[32])) = aG
	goto ar
as:
	bn = 0
	j0 = m.G1
	if j0 == 2 {
		goto dy
	}
	E = 25192875
	af = aG
	ed = bn
	cr = bn
	bo = bn
dz:
	ka = m.G1
	if ka == 2 {
		goto dA
	}
	F = bn
dB:
	kh = m.G1
	if kh == 0 {
		goto dC
	}
	bp = ed
dD:
	kj = m.G1
	ee = 0
	if base.B2i32(kj == ee)|base.B2i32(F == ee) != 0 {
		goto dE
	}
	l = bp
dF:
	km = m.G1
	if km != 0 {
		goto dG
	}
	G = l + 32
dH:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(F == 1) != 0 {
		goto dI
	}
	ag = bo
dJ:
	kq = m.G1
	if kq == 0 {
		goto dK
	}
dL:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(F == 2) != 0 {
		goto dM
	}
	aI = af
dN:
	ku = m.G1
	if ku == 0 {
		goto dO
	}
	ct = aI
dP:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(F == 3) != 0 {
		goto dQ
	}
	bq = ct
dR:
	ky = m.G1
	if ky == 0 {
		goto dS
	}
	br = E
dT:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(F == 4) != 0 {
		goto dU
	}
dV:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(F == 5) != 0 {
		goto dW
	}
dX:
	kD = m.G1
	if kD == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kN = m.G1
	if kN == 1 {
		e = aG
		f = q
		g = o
		h = 10
		goto a
	}
	cu = em
	goto at
dy:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 20
	j4 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	j6 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	j9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	E = j5
	af = j9
	ed = j6
	cr = j7
	bo = j8
	goto dz
d:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = am
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ah
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = al
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 20
	em = 0
	goto B
dA:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	F = kg
	goto dB
dC:
	ki = *(*int32)(unsafe.Add(a, _consts[26]))
	bp = ki
	goto dD
dE:
	cs = 0
	m.StepsLeft = b - 1
	kk = Fn4368(m, 2, bp, cs, cs)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		ah = E
		ai = af
		aj = bp
		ak = cr
		al = bo
		am = cs
		goto d
	}
	l = kk
	goto dF
dG:
	G = cr
	goto dH
dI:
	m.StepsLeft = b - 1
	ko = Fn9983(m, 0)
	a = m.M
	b = m.StepsLeft
	ef = 1
	kp = m.G1
	if kp == ef {
		ah = E
		ai = af
		aj = l
		ak = G
		al = bo
		am = ef
		goto d
	}
	ag = ko
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	goto dL
dM:
	eg = 1
	m.StepsLeft = b - 1
	ks = Fn4366(m, l, af, eg)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == eg {
		ah = E
		ai = af
		aj = l
		ak = G
		al = ag
		am = 2
		goto d
	}
	aI = ks
	goto dN
dO:
	switch aI {
	case 0, 10:
		ej = aI
		goto dZ
	default:
	}
	eh = 68
	ei = *(*int32)(unsafe.Add(a, uint32(aI+eh)))
	*(*int32)(unsafe.Add(a, uint32(l+eh))) = ei
	ej = ei
dZ:
	ct = ej
	goto dP
dQ:
	m.StepsLeft = b - 1
	kw = Fn9947(m, E)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		ah = E
		ai = ct
		aj = l
		ak = G
		al = ag
		am = 3
		goto d
	}
	bq = kw
	goto dR
dS:
	ek = *(*int32)(unsafe.Add(a, _consts[27]))
	if ek != 0 {
		goto d0
	}
	el = l
d1:
	br = el
	goto dT
d0:
	el = ek
	goto d1
dU:
	m.StepsLeft = b - 1
	Fn10735(m, br, bq, l)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		ah = br
		ai = bq
		aj = l
		ak = G
		al = ag
		am = 4
		goto d
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn11071(m, l)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		ah = br
		ai = bq
		aj = l
		ak = G
		al = ag
		am = 5
		goto d
	}
	goto dX
dY:
	em = l
	goto B
au:
	*(*int32)(unsafe.Add(a, _consts[26])) = cu
	kP = *(*int32)(unsafe.Add(a, _consts[32]))
	bs = kP
	goto av
aw:
	bt = 0
	kR = m.G1
	if kR == 2 {
		goto d2
	}
	H = 25181894
	an = bs
	en = bt
	cv = bt
	bu = bt
d3:
	k1 = m.G1
	if k1 == 2 {
		goto d4
	}
	I = bt
d5:
	k8 = m.G1
	if k8 == 0 {
		goto d6
	}
	bv = en
d7:
	la = m.G1
	eo = 0
	if base.B2i32(la == eo)|base.B2i32(I == eo) != 0 {
		goto d8
	}
	n = bv
d9:
	ld = m.G1
	if ld != 0 {
		goto ea
	}
	J = n + 32
eb:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(I == 1) != 0 {
		goto ec
	}
	ao = bu
ed:
	lh = m.G1
	if lh == 0 {
		goto ee
	}
ef:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(I == 2) != 0 {
		goto eg
	}
	aL = an
eh:
	ll = m.G1
	if ll == 0 {
		goto ei
	}
	cx = aL
ej:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(I == 3) != 0 {
		goto ek
	}
	bw = cx
el:
	lp = m.G1
	if lp == 0 {
		goto em
	}
	bx = H
en:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(I == 4) != 0 {
		goto eo
	}
ep:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(I == 5) != 0 {
		goto eq
	}
er:
	lu = m.G1
	if lu == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lE = m.G1
	if lE == 1 {
		e = bs
		f = q
		g = o
		h = 11
		goto a
	}
	cy = ew
	goto ax
d2:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 20
	kV = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(aK)))
	kX = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	H = kW
	an = k0
	en = kX
	cv = kY
	bu = kZ
	goto d3
e:
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = au
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 4
	lA = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = ap
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = at
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 20
	ew = 0
	goto C
d4:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	I = k7
	goto d5
d6:
	k9 = *(*int32)(unsafe.Add(a, _consts[26]))
	bv = k9
	goto d7
d8:
	cw = 0
	m.StepsLeft = b - 1
	lb = Fn4368(m, 2, bv, cw, cw)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		ap = H
		aq = an
		ar = bv
		as = cv
		at = bu
		au = cw
		goto e
	}
	n = lb
	goto d9
ea:
	J = cv
	goto eb
ec:
	m.StepsLeft = b - 1
	lf = Fn9983(m, 0)
	a = m.M
	b = m.StepsLeft
	ep = 1
	lg = m.G1
	if lg == ep {
		ap = H
		aq = an
		ar = n
		as = J
		at = bu
		au = ep
		goto e
	}
	ao = lf
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	goto ef
eg:
	eq = 1
	m.StepsLeft = b - 1
	lj = Fn4366(m, n, an, eq)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == eq {
		ap = H
		aq = an
		ar = n
		as = J
		at = ao
		au = 2
		goto e
	}
	aL = lj
	goto eh
ei:
	switch aL {
	case 0, 10:
		et = aL
		goto et
	default:
	}
	er = 68
	es = *(*int32)(unsafe.Add(a, uint32(aL+er)))
	*(*int32)(unsafe.Add(a, uint32(n+er))) = es
	et = es
et:
	cx = et
	goto ej
ek:
	m.StepsLeft = b - 1
	ln = Fn9947(m, H)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		ap = H
		aq = cx
		ar = n
		as = J
		at = ao
		au = 3
		goto e
	}
	bw = ln
	goto el
em:
	eu = *(*int32)(unsafe.Add(a, _consts[27]))
	if eu != 0 {
		goto eu
	}
	ev = n
ev:
	bx = ev
	goto en
eu:
	ev = eu
	goto ev
eo:
	m.StepsLeft = b - 1
	Fn10735(m, bx, bw, n)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		ap = bx
		aq = bw
		ar = n
		as = J
		at = ao
		au = 4
		goto e
	}
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn11071(m, n)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		ap = bx
		aq = bw
		ar = n
		as = J
		at = ao
		au = 5
		goto e
	}
	goto er
es:
	ew = n
	goto C
ay:
	*(*int32)(unsafe.Add(a, _consts[33])) = cy
	lG = *(*int32)(unsafe.Add(a, _consts[27]))
	aN = lG
	goto az
aA:
	m.StepsLeft = b - 1
	lI = Fn9946(m, 25187278, 11)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		e = aN
		f = q
		g = o
		h = 12
		goto a
	}
	by = lI
	goto aB
aC:
	lL = *(*int32)(unsafe.Add(a, _consts[31]))
	aO = lL
	goto aD
aE:
	ex = 0
	lN = m.G1
	if lN == 2 {
		goto ew
	}
	bA = aN
	K = by
	bB = aO
	ey = ex
ex:
	lW = m.G1
	if lW == 2 {
		goto ey
	}
	cz = ex
ez:
	l3 = m.G1
	if l3 == 0 {
		goto eA
	}
	aP = ey
eB:
	l5 = m.G1
	eA = 0
	if base.B2i32(l5 == eA)|base.B2i32(cz == eA) != 0 {
		goto eC
	}
eD:
	l7 = m.G1
	if l7 == 0 {
		goto eE
	}
	cA = bB
eF:
	ma = m.G1
	if ma == 0 {
		goto eG
	}
	cB = K
eH:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(cz == 1) != 0 {
		goto eI
	}
D:
	mf = m.G1
	if mf == 0 {
		goto eJ
	}
E:
	mp = m.G1
	if mp == 1 {
		e = aN
		f = by
		g = aO
		h = 13
		goto a
	}
	goto aF
ew:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 16
	lR = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bz)))
	lT = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = lS
	K = lT
	bB = lU
	ey = lV
	goto ex
F:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = eE
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bA
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = aP
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 16
	goto E
ey:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l0 = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = l2
	goto ez
eA:
	l4 = m.G0
	ez = l4 - 16
	m.G0 = ez
	aP = ez
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn10694(m, bA, K, bB)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		eC = K
		eD = bB
		eE = 0
		goto F
	}
	goto eD
eE:
	l8 = *(*int32)(unsafe.Add(a, _consts[28]))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8+200))))
	cA = base.B2i32(l9&1 == 0)
	goto eF
eG:
	if cA != 0 {
		goto D
	}
	if K&1 != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	mb = Fn9954(m, K)
	a = m.M
	b = m.StepsLeft
	eB = mb
eL:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = eB
	cB = aP + 12
	goto eH
eK:
	eB = K<<8 | 14
	goto eL
eI:
	cC = 1
	m.StepsLeft = b - 1
	md = Fn10918(m, bA, 2929, cC, cB)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == cC {
		eC = cB
		eD = cA
		eE = cC
		goto F
	}
	goto D
eJ:
	m.G0 = aP + 16
	goto E
aG:
	bD = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = bD
	r = bD
	bE = base.B2i32(bD == 0)
	goto aH
aI:
	if bE != 0 {
		s = r
		cF = bE
		goto j
	}
	cD = r & 3
	if cD != 0 {
		s = r
		cF = cD
		goto j
	}
	cE = cD
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5606(m, r, r)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		e = r
		f = cE
		g = aO
		h = 14
		goto a
	}
	goto aL
aM:
	mv = *(*int32)(unsafe.Add(a, _consts[26]))
	eF = mv
	goto aN
aO:
	eG = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(eG+4))) = s
	bF = eG
	bG = base.B2i32(s == 0)
	goto aP
aQ:
	if bG != 0 {
		cI = bG
		goto k
	}
	cG = s & 3
	if cG != 0 {
		cI = cG
		goto k
	}
	cH = cG
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5606(m, bF, s)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		e = s
		f = bF
		g = cH
		h = 15
		goto a
	}
	goto aT
aU:
	eH = *(*int32)(unsafe.Add(a, _consts[27]))
	cJ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(eH+4))) = cJ
	L = cJ
	bH = eH
	bI = base.B2i32(cJ == 0)
	goto aV
aW:
	if bI != 0 {
		t = L
		cM = bI
		goto l
	}
	cK = L & 3
	if cK != 0 {
		t = L
		cM = cK
		goto l
	}
	cL = cK
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5606(m, bH, L)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		e = L
		f = bH
		g = cL
		h = 16
		goto a
	}
	goto aZ
a0:
	mF = *(*int32)(unsafe.Add(a, _consts[26]))
	eI = mF
	goto a1
a2:
	eJ = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(eJ+4))) = t
	bJ = eJ
	bK = base.B2i32(t == 0)
	goto a3
a4:
	if bK != 0 {
		cP = bK
		goto m
	}
	cN = t & 3
	if cN != 0 {
		cP = cN
		goto m
	}
	cO = cN
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5606(m, bJ, t)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		e = t
		f = bJ
		g = cO
		h = 17
		goto a
	}
	goto a7
a8:
	eK = *(*int32)(unsafe.Add(a, _consts[31]))
	cQ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(eK+4))) = cQ
	aQ = cQ
	bL = eK
	bM = base.B2i32(cQ == 0)
	goto a9
ba:
	if bM != 0 {
		cT = bM
		goto n
	}
	cR = aQ & 3
	if cR != 0 {
		cT = cR
		goto n
	}
	cS = cR
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5606(m, bL, aQ)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		e = aQ
		f = bL
		g = cS
		h = 18
		goto a
	}
	goto bd
be:
	eL = *(*int32)(unsafe.Add(a, _consts[33]))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+4)))
	aR = eM
	bN = eL
	cU = base.B2i32(eM == 0)
	goto bf
bg:
	if cU != 0 {
		goto i
	}
	if aR&3 != 0 {
		goto i
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	if mQ&32 == 0 {
		goto i
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aR+68)))
	if bN == mR {
		goto f
	}
i:
	goto bh
bi:
	m.StepsLeft = b - 1
	mT = Fn4386(m, bN)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		e = aR
		f = bN
		g = cU
		h = 19
		goto a
	}
	goto f
	goto f
}
func Fn4477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bw, bx, by, bz, bA, N, bB, bC, bD, bE, c, p, aO, z, bF int32
	var bG, bH, bI, bJ, bK, bL, d, bM, O, bN, aP, aQ, bO, aR, bP, bQ int32
	var P, Q, bR, aS, bS, bT, k, bU, aT, bV, bW, R, S, bX, bY, aU int32
	var bZ, q, b0, aV, aW, A, B, b1, T, r, b2, aX, b3, b4, b5, at int32
	var b6, aY, b7, b8, C, aZ, b9, ca, cb, au, cc, a0, cd, ce, D, cf int32
	var a1, cg, ch, ci, av, cj, a2, ck, cl, cm, E, U, cn, co, cp, V int32
	var cq, cr, cs, aw, ct, l, e, W, t, cu, cv, X, cw, cx, cy, ax int32
	var cz, Y, cA, a3, Z, cB, a4, cC, aa, ay, cD, az, cE, cF, cG, cH int32
	var cI, a5, cJ, cK, aA, a6, cL, cM, cN, cO, cP, cQ, cR, a7, cS, u int32
	var a8, cT, cU, cV, w, ab, a9, cW, x, ba, cX, cY, aB, aC, cZ, bb int32
	var bc, c0, c1, bd, c2, be, aD, c3, c4, c5, c6, c7, c8, c9, bf, da int32
	var db, dc, F, dd, ac, de, bg, ad, df, dg, ae, dh, bh, di, dj, af int32
	var dk, bi, ag, dl, bj, dm, dn, do, dp, dq, ah, dr, ds, dt, du, aE int32
	var aF, aG, bk, dv, dw, dx, dy, dz, dA, dB, aH, dC, dD, y, ai, aj int32
	var v, dE, bl, bm, dF, dG, dH, dI, aI, dJ, aJ, dK, dL, bn, dM, bo int32
	var bp, dN, dO, dP, dQ, dR, dS, ak, dT, dU, dV, bq, dW, aK, dX, n int32
	var G, dY, br, H, dZ, d0, s, I, d1, d2, d3, o, d4, d5, J, d6 int32
	var bs, d7, d8, d9, aL, ea, K, eb, ec, al, bt, ed, ee, ef, aM, eg int32
	var L, eh, ei, am, ej, bu, ek, el, em, aN, en, an, eo, ep, eq, ao int32
	var ap, er, es, et, aq, eu, ev, ew, bv, ex, f, g, h, i, j, ey int32
	var ez, eA, eB, eC, eD, ar, eE, eF, eG int32
	var eH float64
	as = 0
	bw = m.G1
	if bw == 2 {
		goto q
	}
	c = l0
	p = l1
	aO = as
	z = as
r:
	bF = m.G1
	if bF == 2 {
		goto s
	}
	d = as
t:
	bM = m.G1
	if bM != 0 {
		goto u
	}
	O = base.B2i32(p == 0)
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	P = O
	Q = z
x:
	bR = m.G1
	aS = 0
	if base.B2i32(bR == aS)|base.B2i32(d == aS) != 0 {
		goto y
	}
	k = P
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	R = p
	S = Q
B:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	q = S
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	T = c
	r = R
F:
	b2 = m.G1
	if k != 0 {
		goto G
	}
	aX = 1
H:
	if aX != 0 {
		goto I
	}
	aY = T
J:
	b7 = m.G1
	b8 = m.G1
	if b8 != 0 {
		goto K
	}
	C = base.B2i32(k&3 == 0)
L:
	if C != 0 {
		goto M
	}
	aZ = 1
N:
	if aZ != 0 {
		goto O
	}
	a0 = C
P:
	cd = m.G1
	if cd == 0 {
		goto Q
	}
	D = a0
R:
	cf = m.G1
	if D != 0 {
		goto S
	}
	a1 = 1
T:
	if a1 != 0 {
		goto U
	}
	a2 = D
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	E = a2
	U = k
X:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	V = U
Z:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	aw = E
ab:
	ct = m.G1
	if ct == 0 {
		goto ac
	}
	l = aw
	e = r
	W = V
	t = q
f:
	cu = m.G1
	if cu == 0 {
		goto ad
	}
	X = W
ae:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 7) != 0 {
		goto af
	}
	ax = X
ag:
	cz = m.G1
	if cz != 0 {
		goto ah
	}
	Y = base.B2i32(ax == 0)
ai:
	cA = m.G1
	if cA == 0 {
		goto aj
	}
	Z = Y
ak:
	cB = m.G1
	if cB == 0 {
		goto al
	}
	ay = Z
am:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	ac = ay
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	ad = ac
g:
	df = m.G1
	if df == 0 {
		goto aq
	}
	ae = ad
ar:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
	af = ae
at:
	dk = m.G1
	if af != 0 {
		goto au
	}
	bi = 1
av:
	if bi == 0 {
		n = l
		G = af
		goto c
	}
	ag = af
h:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 10) != 0 {
		goto aw
	}
	aK = l
ax:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	n = aK
	G = ag
c:
	dY = m.G1
	if dY == 0 {
		goto az
	}
	s = G
	I = t
aA:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
	o = e
aC:
	d4 = m.G1
	if d4 == 0 {
		goto aD
	}
	J = n
aE:
	d6 = m.G1
	if o != 0 {
		goto aF
	}
	bs = 1
aG:
	if bs != 0 {
		goto aH
	}
	K = J
aI:
	eb = m.G1
	ec = m.G1
	if ec != 0 {
		goto aJ
	}
	al = base.B2i32(o&3 == 0)
aK:
	if al != 0 {
		goto aL
	}
	bt = 1
aM:
	if bt != 0 {
		goto aN
	}
	L = K
aO:
	eh = m.G1
	if eh == 0 {
		goto aP
	}
	am = al
aQ:
	ej = m.G1
	if am != 0 {
		goto aR
	}
	bu = 1
aS:
	if bu != 0 {
		goto aT
	}
	an = L
aU:
	eo = m.G1
	if eo == 0 {
		goto aV
	}
	ao = o
	ap = am
aW:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 15) != 0 {
		goto aX
	}
	aq = an
aY:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 16) != 0 {
		goto aZ
	}
	bv = aq
a0:
	ex = m.G1
	if ex == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	bC = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = bB
	p = bE
	aO = bC
	z = bD
	goto r
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = j
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = f
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = i
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	m.StepsLeft = b
	return 0
s:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	d = bL
	goto t
u:
	O = aO
	goto v
w:
	if O != 0 {
		l = c
		e = p
		W = O
		t = z
		goto f
	}
	aP = p & 3
	if aP != 0 {
		l = c
		e = p
		W = aP
		t = z
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = base.B2i32(aQ&31 != 14)
	if aQ&31 != 14 {
		l = c
		e = p
		W = bO
		t = z
		goto f
	}
	aR = 12
	bP = *(*int32)(unsafe.Add(a, uint32(p+aR)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+aR)))
	P = bQ
	Q = bP
	goto x
y:
	m.StepsLeft = b - 1
	bS = Fn4475(m, P, Q)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		f = c
		g = p
		h = P
		i = Q
		j = 0
		goto a
	}
	k = bS
	goto z
A:
	aT = 16
	bV = *(*int32)(unsafe.Add(a, uint32(c+aT)))
	bW = *(*int32)(unsafe.Add(a, uint32(p+aT)))
	R = bW
	S = bV
	goto B
C:
	m.StepsLeft = b - 1
	bY = Fn4475(m, S, R)
	a = m.M
	b = m.StepsLeft
	aU = 1
	bZ = m.G1
	if bZ == aU {
		f = c
		g = R
		h = k
		i = S
		j = aU
		goto a
	}
	q = bY
	goto D
E:
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	A = c
	B = c + 4
d:
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	T = A
	r = b1
	goto F
i:
	switch c {
	case 0:
		A = c
		B = 28506244
		goto d
	default:
	case 2:
		goto a2
	case 6:
		goto a3
	}
	aV = c & 1
	if aV != 0 {
		goto a4
	}
	aW = 28507740
a5:
	A = aV
	B = aW
	goto d
a3:
	A = c
	B = 28506240
	goto d
a2:
	A = c
	B = 28506236
	goto d
a4:
	aW = 28506172
	goto a5
G:
	aX = b2
	goto H
I:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(d == 2) != 0 {
		goto a6
	}
	at = T
a7:
	b6 = m.G1
	if b6 == 0 {
		goto a8
	}
	aY = at
	goto J
a6:
	m.StepsLeft = b - 1
	b4 = Fn4469(m, r, k, q)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		f = T
		g = r
		h = k
		i = q
		j = 2
		goto a
	}
	at = b4
	goto a7
a8:
	m.StepsLeft = b
	return at
K:
	C = aY
	goto L
M:
	aZ = b7
	goto N
O:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(d == 3) != 0 {
		goto a9
	}
	au = C
ba:
	cc = m.G1
	if cc == 0 {
		goto bb
	}
	a0 = au
	goto P
a9:
	m.StepsLeft = b - 1
	ca = Fn4469(m, r, k, q)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		f = C
		g = r
		h = k
		i = q
		j = 3
		goto a
	}
	au = ca
	goto ba
bb:
	m.StepsLeft = b
	return au
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(ce&31 == 14)
	goto R
S:
	a1 = cf
	goto T
U:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 4) != 0 {
		goto bc
	}
	av = D
bd:
	cj = m.G1
	if cj == 0 {
		goto be
	}
	a2 = av
	goto V
bc:
	m.StepsLeft = b - 1
	ch = Fn4469(m, r, k, q)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		f = D
		g = r
		h = k
		i = q
		j = 4
		goto a
	}
	av = ch
	goto bd
be:
	m.StepsLeft = b
	return av
W:
	cl = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cm = *(*int32)(unsafe.Add(a, uint32(k+16)))
	E = cl
	U = cm
	goto X
Y:
	m.StepsLeft = b - 1
	co = Fn4475(m, U, q)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = E
		g = r
		h = U
		i = q
		j = 5
		goto a
	}
	V = co
	goto Z
aa:
	m.StepsLeft = b - 1
	cr = Fn4469(m, r, E, V)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = E
		g = r
		h = V
		i = q
		j = 6
		goto a
	}
	aw = cr
	goto ab
ac:
	m.StepsLeft = b
	return aw
ad:
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	X = cv
	goto ae
af:
	m.StepsLeft = b - 1
	cx = Fn7598(m, e, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		f = l
		g = e
		h = X
		i = t
		j = 7
		goto a
	}
	ax = cx
	goto ag
ah:
	Y = ax
	goto ai
aj:
	if Y != 0 {
		ag = Y
		goto h
	}
	a3 = e & 1
	if a3 != 0 {
		n = l
		G = a3
		goto c
	}
	Z = base.B2i32(e == 0)
	goto ak
al:
	if Z != 0 {
		ad = Z
		goto g
	}
	a4 = e & 2
	if a4 != 0 {
		ad = a4
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = cC&31 - 4
	switch aa {
	case 0, 6, 11:
		n = l
		G = aa
		goto c
	default:
		ad = aa
		goto g
	case 10:
	}
	ay = aa
	goto am
an:
	az = 0
	cE = m.G1
	if cE == 2 {
		goto bf
	}
	aA = e
	a6 = az
bg:
	cL = m.G1
	if cL == 2 {
		goto bh
	}
	a7 = az
bi:
	cS = m.G1
	if cS == 0 {
		goto bj
	}
	w = aA
	ab = a6
	a9 = az
bk:
	cW = m.G1
	if cW == 0 {
		goto bl
	}
	aC = ab
bm:
	cZ = m.G1
	bb = 0
	if base.B2i32(cZ == bb)|base.B2i32(a7 == bb) != 0 {
		goto bn
	}
	bd = w
bo:
	c2 = m.G1
	if c2 != 0 {
		goto bp
	}
	be = base.B2i32(bd != 0)
bq:
	aD = be
j:
	c3 = m.G1
	if c3 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dd = m.G1
	if dd == 1 {
		f = l
		g = e
		h = ay
		i = t
		j = 8
		goto a
	}
	ac = F
	goto ao
bf:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	cK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aA = cJ
	a6 = cK
	goto bg
bs:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = w
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aC
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	F = 0
	goto b
bh:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a7 = cR
	goto bi
bj:
	u = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	if u&1 != 0 {
		goto k
	}
	a8 = u & 2
	if u == 0 {
		goto l
	}
	if a8 != 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	switch cT&31 - 4 {
	case 0:
		goto bt
	default:
	case 6:
		goto k
	case 11:
		goto bu
	}
l:
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	w = u
	ab = cV & 32
	a9 = a8
	goto bk
bu:
	cU = *(*int32)(unsafe.Add(a, uint32(u+12)))
	F = base.B2i32(cU == 1)
	goto b
bt:
	eH = *(*float64)(unsafe.Add(a, uint32(u+12)))
	F = base.F64_eq(eH, float64(0))
	goto b
k:
	F = base.B2i32(u == 1)
	goto b
bl:
	if ab != 0 {
		aB = ab
		goto m
	}
	x = 0
	if base.B2i32(a9 == x) == base.B2i32(w == x) {
		aD = x
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cX = *(*int32)(unsafe.Add(a, _consts[7]))
	if ba == cX {
		aB = x
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, _consts[35]))
	if cY == ba {
		aD = x
		goto j
	}
	aB = x
m:
	aC = aB
	goto bm
bn:
	bc = 1
	m.StepsLeft = b - 1
	c0 = Fn10832(m, w, bc)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == bc {
		goto bs
	}
	bd = c0
	goto bo
bp:
	be = aC
	goto bq
br:
	F = aD
	goto b
ap:
	bg = base.B2i32(ac == 0)
	if ac == 0 {
		ag = bg
		goto h
	}
	n = l
	G = bg
	goto c
aq:
	dg = *(*int32)(unsafe.Add(a, _consts[36]))
	ae = dg
	goto ar
as:
	bh = 0
	m.StepsLeft = b - 1
	di = Fn10834(m, e, ae, bh, bh)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		f = l
		g = e
		h = ae
		i = t
		j = 9
		goto a
	}
	af = di
	goto at
au:
	bi = dk
	goto av
aw:
	bj = 0
	dm = m.G1
	if dm == 2 {
		goto bv
	}
	aE = l
	aF = e
	aG = 43
	bk = bj
bw:
	dv = m.G1
	if dv == 2 {
		goto bx
	}
	aH = bj
by:
	dC = m.G1
	if dC == 0 {
		goto bz
	}
	ai = aE
	aj = aF
	v = bk
bA:
	dE = m.G1
	bl = 0
	if base.B2i32(dE == bl)|base.B2i32(aH == bl) != 0 {
		goto bB
	}
bC:
	dG = m.G1
	if dG == 0 {
		goto bD
	}
	aI = ai
bE:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(aH == 1) != 0 {
		goto bF
	}
	bn = aj
bG:
	dM = m.G1
	if dM == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dW = m.G1
	if dW == 1 {
		f = l
		g = e
		h = ag
		i = t
		j = 10
		goto a
	}
	aK = bq
	goto ax
bv:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	du = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aE = dr
	aF = ds
	aG = dt
	bk = du
	goto bw
o:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bp
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bo
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = v
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	bq = 0
	goto n
bx:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aH = dB
	goto by
bz:
	dD = m.G0
	y = dD - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aE
	ai = y + 12
	aj = y + 8
	v = y
	goto bA
bB:
	bm = 1
	m.StepsLeft = b - 1
	Fn7386(m, ai, aj, bm)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bm {
		bo = ai
		bp = 0
		goto o
	}
	goto bC
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aI = dI
	goto bE
bF:
	aJ = 1
	m.StepsLeft = b - 1
	dK = Fn10834(m, aI, aG, aJ, v)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aJ {
		bo = aI
		bp = aJ
		goto o
	}
	bn = dK
	goto bG
bH:
	m.G0 = v + 16
	bq = bn
	goto n
ay:
	m.StepsLeft = b
	return aK
az:
	if n == 0 {
		goto p
	}
	if n&3 != 0 {
		goto p
	}
	H = n + 4
e:
	dZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	s = d0
	I = dZ
	goto aA
p:
	switch n {
	case 0:
		H = 28506244
		goto e
	default:
	case 2:
		goto bI
	case 6:
		goto bJ
	}
	if n&1 != 0 {
		goto bK
	}
	br = 28507740
bL:
	H = br
	goto e
bJ:
	H = 28506240
	goto e
bI:
	H = 28506236
	goto e
bK:
	br = 28506172
	goto bL
aB:
	m.StepsLeft = b - 1
	d2 = Fn4475(m, I, e)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		f = n
		g = e
		h = s
		i = I
		j = 11
		goto a
	}
	o = d2
	goto aC
aD:
	d5 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	J = d5
	goto aE
aF:
	bs = d6
	goto aG
aH:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 12) != 0 {
		goto bM
	}
	aL = J
bN:
	ea = m.G1
	if ea == 0 {
		goto bO
	}
	K = aL
	goto aI
bM:
	m.StepsLeft = b - 1
	d8 = Fn4469(m, s, o, J)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = J
		g = o
		h = s
		i = I
		j = 12
		goto a
	}
	aL = d8
	goto bN
bO:
	m.StepsLeft = b
	return aL
aJ:
	al = I
	goto aK
aL:
	bt = eb
	goto aM
aN:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 13) != 0 {
		goto bP
	}
	aM = K
bQ:
	eg = m.G1
	if eg == 0 {
		goto bR
	}
	L = aM
	goto aO
bP:
	m.StepsLeft = b - 1
	ee = Fn4469(m, s, o, K)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		f = K
		g = o
		h = s
		i = al
		j = 13
		goto a
	}
	aM = ee
	goto bQ
bR:
	m.StepsLeft = b
	return aM
aP:
	ei = *(*int32)(unsafe.Add(a, uint32(o)))
	am = base.B2i32(ei&31 == 14)
	goto aQ
aR:
	bu = ej
	goto aS
aT:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 14) != 0 {
		goto bS
	}
	aN = L
bT:
	en = m.G1
	if en == 0 {
		goto bU
	}
	an = aN
	goto aU
bS:
	m.StepsLeft = b - 1
	el = Fn4469(m, s, o, L)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		f = L
		g = o
		h = s
		i = am
		j = 14
		goto a
	}
	aN = el
	goto bT
bU:
	m.StepsLeft = b
	return aN
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(o+12)))
	eq = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ao = eq
	ap = ep
	goto aW
aX:
	m.StepsLeft = b - 1
	es = Fn4475(m, ao, an)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = an
		g = ao
		h = s
		i = ap
		j = 15
		goto a
	}
	aq = es
	goto aY
aZ:
	m.StepsLeft = b - 1
	ev = Fn4469(m, s, ap, aq)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = aq
		g = ao
		h = s
		i = ap
		j = 16
		goto a
	}
	bv = ev
	goto a0
a1:
	m.StepsLeft = b
	return bv
}
func Fn4801(m *base.Module, l0 int32, l1 int32) {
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
	c4 = Fn11033(m, aa)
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
	Fn4802(m, G, c)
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
	dx = Fn10867(m, ah, aS, aT, aU, bF)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[37]))
	al = d8
	am = bQ ^ S - bQ
	goto bn
bo:
	a3 = 1
	m.StepsLeft = b - 1
	ea = Fn4174(m, al, a3, a3)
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
	er = Fn4248(m, an, ao)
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
	ev = Fn4248(m, ap, aq)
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
	eB = Fn8619(m, at, T)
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
	eW = Fn7425(m, ax, ba)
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
	fc = Fn8619(m, w, v)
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
	hq = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(bd)+4))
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
	Fn5098(m, e, 25187701)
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
	hs = Fn4233(m, e)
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
	ht = Fn7645(m, e)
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
	Fn5098(m, e, 25187701)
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
	fO = Fn7622(m, e, cn, 25187701, 3505)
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
	Fn4802(m, D, f)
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
	gn = Fn7425(m, aC, bk)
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
	gF = Fn8619(m, O, x)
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
	g1 = Fn10867(m, aH, bm, bn, bo, cB)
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
func Fn4999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dP = Fn4997(m, aw, g)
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
	dU = *(*int32)(unsafe.Add(a, _consts[38]))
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
	bV = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bV
	a6 = bV
	a7 = a5
	goto aL
aM:
	bX = 0
	m.StepsLeft = b - 1
	ef = Fn10847(m, a6, a4, aB, bX)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b5
	bc = b5
	bd = bb
	goto aV
aW:
	b7 = 0
	m.StepsLeft = b - 1
	eO = Fn10847(m, bc, ba, aE, b7)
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
	fk = Fn5602(m, ce, 20506, 16)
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
	an = 2461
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
	fW = Fn8050(m, an, bm, cj, -1)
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
	ck = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = ck
	bs = ao + 8
	bt = ck
	goto bl
bm:
	m.StepsLeft = b - 1
	f0 = Fn11041(m, 5019, bs, br, bt)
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
	gz = Fn7625(m, S, 7, 25170098, 3361)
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
	gY = *(*int32)(unsafe.Add(a, _consts[39]))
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
	hf = Fn10642(m, aR, bx, 2)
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
	hN = Fn3969(m, aT, aU)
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
	Fn5606(m, j, ab)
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
	h7 = Fn4995(m, j, P, V, aa, ay)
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
	Fn5606(m, ah, ai)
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
func Fn5666(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cw, cx, cy, cz, cA, v, cB, cC, cD, cE, cF, cG, d, b, aT int32
	var ae, af, aU, cH, cI, cJ, cK, cL, cM, cN, j, cO, cP, aV, cQ, ag int32
	var k, cR, cS, cT, aW, cU, cV, aX, cW, cX, K, aY, cY, aZ, cZ, c0 int32
	var a0, a1, c1, c2, c3, a2, L, a3, c4, c5, c6, c7, a4, a5, c8, ah int32
	var B, c9, a6, ai, a7, a8, aj, a9, ba, e, ak, l, bb, g, bc, bd int32
	var da, db, dc, al, be, bf, dd, am, bg, bh, de, bi, bj, bk, df, bl int32
	var dg, C, bm, N, dh, bn, O, di, bo, bp, dj, bq, dk, br, dl, bs int32
	var an, bt, bu, dm, w, bv, bw, bx, ao, dn, x, by, D, bz, do, ap int32
	var bA, dp, E, bB, P, dq, bC, bD, Q, dr, bE, bF, ds, bG, dt, bH int32
	var du, dv, bI, dw, bJ, bK, dx, bL, dy, bM, dz, R, dA, bN, dB, dC int32
	var F, dD, dE, S, G, dF, dG, bO, dH, T, dI, dJ, dK, dL, dM, dN int32
	var dO, bP, dP, dQ, aq, U, dR, dS, dT, dU, dV, dW, dX, bQ, dY, dZ int32
	var bR, d0, bS, d1, d2, d3, d4, d5, d6, d7, d8, bT, d9, ea, eb, ec int32
	var ed, V, ar, W, ee, ef, bU, eg, eh, H, I, y, ei, ej, as, ek int32
	var bV, h, f, at, el, em, au, en, bW, bX, eo, ep, bY, bZ, z, av int32
	var b0, b1, X, eq, n, aw, b2, o, er, b3, b4, J, b5, b6, es, b7 int32
	var b8, Y, ax, ay, et, eu, az, aA, aB, aC, aD, ev, aE, aF, aG, Z int32
	var aH, ew, b9, ex, ey, ez, eA, eB, ca, eC, eD, aI, cb, eE, eF, eG int32
	var eH, eI, eJ, eK, cc, eL, eM, aa, eN, aJ, aK, eO, cd, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, ce, eX, eY, eZ, e0, e1, aL, aM, ab, aN, aO int32
	var e2, cf, e3, e4, e5, e6, e7, cg, e8, e9, aP, ch, fa, fb, fc, fd int32
	var fe, ff, fg, ci, fh, fi, ac, fj, aQ, aR, fk, cj, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ck, ft, fu, fv, fw, fx, cl, cm, cn, co, cp, fy int32
	var cq, fz, fA, fB, fC, fD, cr, fE, fF, aS, ad, fG, fH, fI, fJ, fK int32
	var fL, fM, cs, fN, fO, ct, fP, cu, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var cv, fY, fZ, f0, f1, f2, p, q, r, s, t, u, f3, f4, f5, f6 int32
	var f7, f8, A, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	i = 0
	cw = m.G1
	if cw == 2 {
		goto k
	}
	d = l0
	b = l1
	aT = i
	ae = i
	af = i
	aU = i
l:
	cH = m.G1
	if cH == 2 {
		goto m
	}
	j = i
n:
	cO = m.G1
	if cO == 0 {
		goto o
	}
	ag = aT
	k = aU
p:
	cR = m.G1
	if cR == 0 {
		goto q
	}
	e = ag
	ak = i
	l = ae
	bb = i
	g = af
	bc = i
	bd = i
r:
	da = m.G1
	if da == 0 {
		goto s
	}
	R = e
t:
	dA = m.G1
	bN = 0
	if base.B2i32(dA == bN)|base.B2i32(j == bN) != 0 {
		goto u
	}
	F = b
v:
	dD = m.G1
	if dD == 0 {
		goto w
	}
	S = d
	G = R
x:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	T = S
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
B:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	ed = m.G1
	if ed == 0 {
		goto E
	}
	V = T
	ar = F
	W = G
F:
	ee = m.G1
	if ee == 0 {
		goto G
	}
H:
	H = V
	I = ar
	y = W
b:
	ei = m.G1
	if ei == 0 {
		goto I
	}
	bV = y
J:
	h = H
	f = I
	at = bV
d:
	el = m.G1
	if el == 0 {
		goto K
	}
	Y = h
	ax = at
	ay = l
L:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	az = Y
	aA = f
	aB = ax
	aC = ay
	aD = g
e:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	aE = az
	aF = aA
	aG = aB
	Z = aC
	aH = aD
P:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	e1 = m.G1
	if e1 == 0 {
		goto S
	}
	aL = aE
	aM = aF
	ab = aG
	aN = Z
	aO = aH
T:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
V:
	fx = m.G1
	if fx == 0 {
		goto W
	}
	cl = aL
	cm = aM
	cn = ab
	co = aN
	cp = aO
X:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	f2 = m.G1
	if f2 == 0 {
		goto aa
	}
	m.StepsLeft = c
	return
k:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(v)+20))
	d = cB
	b = cC
	aT = cD
	ae = cE
	af = cG
	aU = cF
	goto l
a:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = u
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 24
	m.StepsLeft = c
	return
m:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	j = cN
	goto n
o:
	cP = m.G0
	aV = cP - 528
	m.G0 = aV
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	ag = base.B2i32(cQ == 0)
	k = aV
	goto p
q:
	if ag != 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+36)))
	if cT == d {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	cU = base.B2i32(aW&128 == 0)
	if aW&128 == 0 {
		az = d
		aA = b
		aB = cU
		aC = ae
		aD = af
		goto e
	}
f:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cV&128 == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+780)))
	switch aX {
	case 0, 10:
		goto c
	default:
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if cW&1 == 0 {
		goto c
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cX&1 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aY = K + 28
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = 8
	cZ = cY | aZ
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cZ)
	gc = *(*int64)(unsafe.Add(a, uint32(K+aZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	a0 = base.I32_wrap_i64(int64(uint64(gc*base.I64_extend_i32_u(b-c0)) >> 48))
	a1 = int32(uint32(a0)>>3)&8188 + K + 1596
	c1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = int32(int64(c1) | int64(int32(1)<<(uint(a0)%32)))
c:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+776))))
	if c2 != 1 {
		goto g
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c3&32 != 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+780)))
	L = *(*int32)(unsafe.Add(a, uint32(a2&-65536)))
	a3 = L + 28
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	c5 = c4 | 2
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(c5)
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d+776))) = uint8(c6)
	gd = *(*int64)(unsafe.Add(a, uint32(L+8)))
	c7 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	a4 = base.I32_wrap_i64(int64(uint64(gd*base.I64_extend_i32_u(a2-c7)) >> 48))
	a5 = int32(uint32(a4)>>3)&8188 + L + 1084
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = int32(int64(c8) | int64(int32(1)<<(uint(a4)%32)))
g:
	ah = b & -65536
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	ge = *(*int64)(unsafe.Add(a, uint32(B+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	a6 = base.I32_wrap_i64(int64(uint64(ge*base.I64_extend_i32_u(b-c9)) >> 48))
	ai = int32(1) << (uint(a6) % 32)
	a7 = int32(uint32(a6) >> 5)
	a8 = a7<<2 + B + 316
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ai&aj != 0 {
		az = d
		aA = b
		aB = B
		aC = aj
		aD = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = int32(int64(aj) | int64(ai))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = a9 & 31
	e = B
	ak = a9
	l = ba
	bb = ai
	g = ah
	bc = base.B2i32(ba == 0)
	bd = a7
	goto r
s:
	if bc != 0 {
		R = k + 272
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(bd<<2+e+60)))
	if db&bb != 0 {
		V = d
		ar = b
		W = e
		goto F
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if dc == 0 {
		h = d
		f = b
		at = e
		goto d
	}
	if ak&32 == 0 {
		goto ab
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if dv&8 != 0 {
		H = d
		I = b
		y = e
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gj = *(*int64)(unsafe.Add(a, uint32(bI+8)))
	dw = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	bJ = base.I32_wrap_i64(int64(uint64(gj*base.I64_extend_i32_u(b-dw)) >> 48))
	bK = e + int32(uint32(bJ)>>3)&8188 + 572
	dx = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = int32(int64(dx) | int64(bL<<(uint(bJ)%32)))
	dy = *(*int32)(unsafe.Add(a, uint32(e+36)))
	bM = dy + 804
	dz = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dz + bL
	H = d
	I = b
	y = e
	goto b
ab:
	if base.B2i32(ak&30 != 2)&base.B2i32(l != 28) == 0 {
		goto ac
	}
	bs = b & -65536
	an = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = an + 2108
	gh = *(*int64)(unsafe.Add(a, uint32(an+8)))
	bu = 4
	dm = *(*int32)(unsafe.Add(a, uint32(an+bu)))
	w = base.I32_wrap_i64(int64(uint64(gh*base.I64_extend_i32_u(b-dm)) >> 48))
	bv = 2
	bw = int32(uint32(w) >> (uint(bv) % 32))
	bx = bt + bw&16376
	ao = bt + (bw|bu)&16380
	dn = *(*int32)(unsafe.Add(a, uint32(ao)))
	x = 1
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	D = int32(uint32(dn)>>(uint(w)%32))<<(uint(x)%32)&bv | int32(uint32(by)>>(uint(w)%32))&x + x
	bz = base.I32_rotl(int32(-2), w)
	*(*int32)(unsafe.Add(a, uint32(bx))) = int32(int64(D&x<<(uint(w)%32)) | int64(by&bz))
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = int32(int64(do&bz) | int64(int32(uint32(D)>>(uint(x)%32))&x<<(uint(w)%32)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap&256 != 0 {
		goto ad
	}
	if D == 3 {
		goto ae
	}
	bD = ap & -289
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
h:
	if D == 3 {
		goto ag
	}
ah:
	H = d
	I = b
	y = e
	goto b
ac:
	al = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	be = al + 2108
	gf = *(*int64)(unsafe.Add(a, uint32(al+8)))
	bf = 4
	dd = *(*int32)(unsafe.Add(a, uint32(al+bf)))
	am = base.I32_wrap_i64(int64(uint64(gf*base.I64_extend_i32_u(b-dd)) >> 48))
	bg = int32(uint32(am) >> 2)
	bh = be + bg&16376
	de = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = base.I32_rotl(int32(-2), am)
	bj = int32(1) << (uint(am) % 32)
	*(*int32)(unsafe.Add(a, uint32(bh))) = int32(int64(de&bi) | int64(bj))
	bk = be + (bg|bf)&16380
	df = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = int32(int64(df&bi) | int64(bj))
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl&256 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bl | 32
i:
	O = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gg = *(*int64)(unsafe.Add(a, uint32(O+8)))
	di = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bo = base.I32_wrap_i64(int64(uint64(gg*base.I64_extend_i32_u(b-di)) >> 48))
	bp = O + int32(uint32(bo)>>3)&8188 + 572
	dj = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = int32(int64(dj) | int64(bq<<(uint(bo)%32)))
	dk = *(*int32)(unsafe.Add(a, uint32(O+36)))
	br = dk + 804
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = dl + bq
	H = d
	I = b
	y = e
	goto b
ai:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	C = dg
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bm = C&-33 | 32
	if bm == C {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	dh = base.B2i32(C == N)
	if C == N {
		goto ak
	}
	bn = N
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	if dh == 0 {
		C = N
		goto aj
	}
	goto i
ak:
	bn = bm
	goto al
ad:
	if D == 3 {
		goto am
	}
	bA = 0
an:
	dp = *(*int32)(unsafe.Add(a, uint32(b)))
	E = dp
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bB = E&-33 | bA
	if bB == E {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	dq = base.B2i32(E == P)
	if E == P {
		goto ap
	}
	bC = P
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	if dq == 0 {
		E = P
		goto ao
	}
	goto h
am:
	bA = 32
	goto an
ap:
	bC = bB
	goto aq
ae:
	bD = ap | 32
	goto af
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(bs)))
	gi = *(*int64)(unsafe.Add(a, uint32(Q+8)))
	dr = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bE = base.I32_wrap_i64(int64(uint64(gi*base.I64_extend_i32_u(b-dr)) >> 48))
	bF = Q + int32(uint32(bE)>>3)&8188 + 572
	ds = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = int32(int64(ds) | int64(bG<<(uint(bE)%32)))
	dt = *(*int32)(unsafe.Add(a, uint32(Q+36)))
	bH = dt + 804
	du = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = du + bG
	goto ah
u:
	m.StepsLeft = c - 1
	dB = Fn5788(m, R, 256, b)
	a = m.M
	c = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		p = d
		q = b
		r = R
		s = l
		t = g
		u = 0
		goto a
	}
	F = dB
	goto v
w:
	dE = *(*int32)(unsafe.Add(a, uint32(d+780)))
	S = dE
	G = k + 16
	goto x
y:
	m.StepsLeft = c - 1
	dG = Fn5788(m, G, 256, S)
	a = m.M
	c = m.StepsLeft
	bO = 1
	dH = m.G1
	if dH == bO {
		p = S
		q = F
		r = G
		s = l
		t = g
		u = bO
		goto a
	}
	T = dG
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	goto B
C:
	dK = m.G1
	if dK == 2 {
		goto ar
	}
	aq = 25353416
	U = k
as:
	dR = m.G1
	if dR == 2 {
		goto at
	}
	bQ = 0
au:
	dY = m.G1
	if dY == 0 {
		goto av
	}
aw:
	d0 = m.G1
	bS = 0
	if base.B2i32(d0 == bS)|base.B2i32(bQ == bS) != 0 {
		goto ax
	}
ay:
	d2 = m.G1
	if d2 == 0 {
		goto az
	}
aA:
	ec = m.G1
	if ec == 1 {
		p = T
		q = F
		r = G
		s = l
		t = g
		u = 2
		goto a
	}
	goto D
ar:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aq = dP
	U = dQ
	goto as
aB:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aq
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = U
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	goto aA
at:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bQ = dX
	goto au
av:
	dZ = m.G0
	bR = dZ - 16
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = U
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn5064(m, aq, U)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = c - 1
	Fn5067(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ef = *(*int32)(unsafe.Add(a, uint32(W+36)))
	bU = ef + 800
	eg = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = eg + 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(V+12))))
	if eh == 0 {
		h = V
		f = ar
		at = W
		goto d
	}
	goto H
I:
	ej = *(*int32)(unsafe.Add(a, uint32(y+36)))
	as = ej + 504
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ek + 1
	bV = as
	goto J
K:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(h+1400))))
	if em == 1 {
		goto aC
	}
aD:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bY = 0
	bZ = base.B2i32(ep&2 == bY)
	if bZ == bY {
		goto aE
	}
	b7 = bZ
	b8 = l
aF:
	Y = h + 480
	ax = b7
	ay = b8
	goto L
aC:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	gk = *(*int64)(unsafe.Add(a, uint32(au+8)))
	en = *(*int32)(unsafe.Add(a, uint32(au+4)))
	bW = base.I32_wrap_i64(int64(uint64(gk*base.I64_extend_i32_u(f-en)) >> 48))
	bX = au + int32(uint32(bW)>>3)&8188 + 828
	eo = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = int32(int64(eo) | int64(int32(1)<<(uint(bW)%32)))
	goto aD
aE:
	z = *(*int32)(unsafe.Add(a, uint32(h+1328)))
	if z == 0 {
		goto aG
	}
	av = *(*int32)(unsafe.Add(a, uint32(z+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	b1 = base.B2i32(uint32(av) <= uint32(b0))
	if b1 == 0 {
		goto aH
	}
	if av == 0 {
		n = 1
		goto j
	}
	X = av << 1
	eq = base.B2i32(1073741824 <= uint32(X))
	if 1073741824 <= uint32(X) {
		aE = h
		aF = f
		aG = eq
		Z = X
		aH = g
		goto P
	}
	n = X
j:
	aw = n << 2
	b2 = aw + 8
	if uint32(b2) < uint32(aw) {
		aL = h
		aM = f
		ab = aw
		aN = n
		aO = g
		goto T
	}
	m.StepsLeft = c - 1
	o = Fn12695(m, z, b2)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		cl = h
		cm = f
		cn = o
		co = n
		cp = g
		goto X
	}
	if z != 0 {
		goto aI
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	b4 = b3
aJ:
	*(*int32)(unsafe.Add(a, uint32(h+1328))) = o
	*(*int32)(unsafe.Add(a, uint32(o+4))) = n
	J = o
	b5 = n
	b6 = b4
aK:
	*(*int32)(unsafe.Add(a, uint32(b6<<2+J+8))) = f
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = es + 1
	b7 = J
	b8 = b5
	goto aF
aG:
	n = 1
	goto j
aH:
	J = z
	b5 = b1
	b6 = b0
	goto aK
aI:
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	b4 = er
	goto aJ
M:
	m.StepsLeft = c - 1
	Fn5709(m, Y, f)
	a = m.M
	c = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		p = Y
		q = f
		r = ax
		s = ay
		t = g
		u = 3
		goto a
	}
	goto N
O:
	m.G0 = k + 528
	m.StepsLeft = c
	return
Q:
	b9 = 0
	ex = m.G1
	if ex == 2 {
		goto aL
	}
	aI = Z
	cb = b9
aM:
	eE = m.G1
	if eE == 2 {
		goto aN
	}
	cc = b9
aO:
	eL = m.G1
	if eL == 0 {
		goto aP
	}
	aJ = aI
	aK = cb
aQ:
	eO = m.G1
	cd = 0
	if base.B2i32(eO == cd)|base.B2i32(cc == cd) != 0 {
		goto aR
	}
aS:
	eQ = m.G1
	if eQ == 0 {
		goto aT
	}
aU:
	e0 = m.G1
	if e0 == 1 {
		p = aE
		q = aF
		r = aG
		s = Z
		t = aH
		u = 4
		goto a
	}
	goto R
aL:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	eD = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	aI = eC
	cb = eD
	goto aM
aV:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aK
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	goto aU
aN:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	cc = eK
	goto aO
aP:
	eM = m.G0
	aa = eM - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 4
	eN = *(*int32)(unsafe.Add(a, _consts[41]))
	aJ = eN
	aK = aa
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn5036(m, aJ, 25349837, aK)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cf = 0
	e3 = m.G1
	if e3 == 2 {
		goto aW
	}
	aP = ab
	ch = cf
aX:
	fa = m.G1
	if fa == 2 {
		goto aY
	}
	ci = cf
aZ:
	fh = m.G1
	if fh == 0 {
		goto a0
	}
	aQ = aP
	aR = ch
a1:
	fk = m.G1
	cj = 0
	if base.B2i32(fk == cj)|base.B2i32(ci == cj) != 0 {
		goto a2
	}
a3:
	fm = m.G1
	if fm == 0 {
		goto a4
	}
a5:
	fw = m.G1
	if fw == 1 {
		p = aL
		q = aM
		r = ab
		s = aN
		t = aO
		u = 5
		goto a
	}
	goto V
aW:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aP = e8
	ch = e9
	goto aX
a6:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = aR
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	goto a5
aY:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	ci = fg
	goto aZ
a0:
	fi = m.G0
	ac = fi - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 8
	fj = *(*int32)(unsafe.Add(a, _consts[41]))
	aQ = fj
	aR = ac
	goto a1
a2:
	m.StepsLeft = c - 1
	Fn5036(m, aQ, 25349793, aR)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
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
	cq = 0
	fz = m.G1
	if fz == 2 {
		goto a7
	}
	aS = 25291184
	ad = cq
a8:
	fG = m.G1
	if fG == 2 {
		goto a9
	}
	cs = cq
ba:
	fN = m.G1
	if fN == 0 {
		goto bb
	}
bc:
	fP = m.G1
	cu = 0
	if base.B2i32(fP == cu)|base.B2i32(cs == cu) != 0 {
		goto bd
	}
be:
	fR = m.G1
	if fR == 0 {
		goto bf
	}
bg:
	f1 = m.G1
	if f1 == 1 {
		p = cl
		q = cm
		r = cn
		s = co
		t = cp
		u = 6
		goto a
	}
	goto Z
a7:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 8
	fD = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(cr)))
	fF = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aS = fE
	ad = fF
	goto a8
bh:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aS
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = ad
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 8
	goto bg
a9:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cs = fM
	goto ba
bb:
	fO = m.G0
	ct = fO - 16
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = ad
	goto bc
bd:
	m.StepsLeft = c - 1
	Fn5064(m, aS, ad)
	a = m.M
	c = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bh
	}
	goto be
bf:
	m.StepsLeft = c - 1
	Fn5067(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, eU, eV, eW, eX, eY, x, eZ, e0, e1, e2, e3, e4, d, O, c int32
	var b3, b4, o, e5, e6, e7, e8, e9, fa, fb, p, fc, fd, b5, e, ad int32
	var fe, b6, ff, ae, fg, b7, aZ, fh, fi, fj, fk, fl, b8, fm, fn, b9 int32
	var ca, fo, fp, fq, fr, fs, ft, fu, a0, fv, fw, a1, af, k, fx, cb int32
	var fy, fz, a2, fA, a3, fB, a4, fC, cc, fD, fE, cd, ce, fF, fG, fH int32
	var fI, fJ, fK, cf, fL, fM, fN, fO, fP, I, fQ, J, fR, cg, fS, a5 int32
	var P, fT, ag, fU, Q, fV, fW, fX, fY, fZ, ah, f0, f1, f2, f3, ai int32
	var ch, ci, cj, f4, f5, f6, f7, f8, f9, ga, ck, gb, gc, a6, cl, cm int32
	var cn, co, cp, gd, aj, ge, cq, ak, cr, al, gf, cs, gg, ct, cu, cv int32
	var cw, cx, gh, a7, a8, gi, cy, a9, gj, gk, gl, gm, gn, gp, gq, gr int32
	var am, gs, gt, gu, cz, gv, gw, gx, cA, an, gy, gz, ba, gA, cB, cC int32
	var cD, gB, bb, gC, bc, ao, gD, cE, gE, ap, gF, R, gG, gH, gI, gJ int32
	var gK, aq, gL, gM, gN, gO, ar, cF, cG, cH, gP, gQ, gR, gS, gT, gU int32
	var gV, cI, gW, gX, bd, cJ, cK, cL, cM, cN, gY, as, gZ, cO, at, cP int32
	var au, g0, cQ, g1, cR, cS, cT, cU, cV, g2, be, bf, g3, cW, bg, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, av, hc, hd, he, hf, hg, hh, aw, ax int32
	var bh, hi, cX, cY, cZ, q, r, s, hj, hk, hl, hm, bi, c0, c1, c2 int32
	var S, t, u, hn, ho, c3, c4, c5, hp, c6, hq, c7, bj, c8, c9, ay int32
	var K, L, hr, v, hs, da, ht, hu, bk, hv, db, hw, dc, az, aA, aB int32
	var hx, hy, bl, hz, dd, de, bm, bn, hA, bo, hB, hC, aC, aD, df, dg int32
	var dh, di, hD, bp, hE, dj, dk, dl, dm, hF, bq, dn, hG, do, hH, br int32
	var dp, dq, l, hI, bs, dr, hJ, aE, bt, hK, ds, hL, bu, T, hM, aF int32
	var hN, U, hO, hP, hQ, hR, hS, aG, hT, hU, hV, hW, aH, dt, du, dv int32
	var hX, hY, hZ, h0, h1, h2, h3, dw, h4, h5, bv, dx, dy, dz, dA, dB int32
	var h6, aI, h7, dC, aJ, dD, aK, h8, dE, h9, dF, dG, dH, dI, dJ, ia int32
	var bw, bx, ib, dK, by, ic, id, ie, ig, ih, ii, ij, ik, aL, il, im int32
	var in, io, ip, iq, dL, bz, ir, is, bA, it, dM, bB, iu, dN, dO, dP int32
	var iv, y, w, iw, ix, iy, iz, dQ, dR, bC, iA, aM, aN, dS, dT, dU int32
	var dV, iB, bD, iC, dW, dX, dY, dZ, iD, bE, d0, iE, d1, iF, bF, d2 int32
	var d3, i, j, g, h, iG, d4, aO, V, iH, aP, iI, bG, iJ, iK, iL int32
	var iM, iN, d5, iO, iP, d6, d7, iQ, iR, iS, iT, iU, iV, iW, bH, iX int32
	var iY, bI, aQ, n, iZ, d8, i0, i1, bJ, i2, bK, i3, bL, i4, d9, i5 int32
	var i6, ea, eb, i7, i8, i9, ja, jb, jc, ec, jd, je, jf, jg, jh, ji int32
	var ed, ee, ef, bM, eg, jj, W, X, jk, eh, jl, bN, bO, bP, jm, aR int32
	var jn, jo, jp, jq, jr, aS, js, jt, ju, jv, Y, ei, ej, ek, jw, jx int32
	var jy, jz, jA, jB, jC, el, jD, jE, Z, bQ, jF, jG, em, jH, f, bR int32
	var bS, jI, aT, bT, jJ, en, jK, jL, bU, bV, jM, eo, ep, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, aU, jW, jX, jY, jZ, bW, aV, bX, bY, bZ int32
	var j0, eq, er, es, et, eu, j1, ev, j2, j3, j4, j5, j6, ew, j7, j8 int32
	var b0, aW, j9, ka, kb, kc, kd, ke, kf, ex, kg, kh, ey, ki, ez, kj int32
	var kk, kl, km, kn, ko, kp, kq, eA, kr, ks, kt, ku, kv, z, A, B int32
	var C, D, E, kw, kx, ky, kz, kA, kB, F, kC, kD, kE int32
	var kF, aa, kG, eB, kH, eC, kI, eD, eE, eF, eG, eH, b1, G, eI, aX int64
	var kJ, eJ, kK, eK, kL, eL, eM, eN, eO, eP, N, kM, aY, eQ, eR, ab int64
	var eS, b2, eT, H int64
	ac = 0
	eU = m.G1
	if eU == 2 {
		goto K
	}
	d = l0
	O = l1
	c = l2
	b3 = ac
	b4 = ac
	o = ac
	aa = 0
L:
	e5 = m.G1
	if e5 == 2 {
		goto M
	}
	p = ac
N:
	fc = m.G1
	if fc == 0 {
		goto O
	}
	e = b3
	ad = b4
P:
	fe = m.G1
	if fe == 0 {
		goto Q
	}
	ae = ad
R:
	fg = m.G1
	b7 = 0
	if base.B2i32(fg == b7)|base.B2i32(p == b7) != 0 {
		goto S
	}
	b1 = aa
T:
	fP = m.G1
	if fP == 0 {
		goto U
	}
V:
	I = ae
	G = b1
f:
	fQ = m.G1
	if fQ != 0 {
		goto W
	}
	J = O - 3
X:
	fR = m.G1
	if fR == 0 {
		goto Y
	}
	a5 = J
	P = I
Z:
	fT = m.G1
	if fT == 0 {
		goto aa
	}
	ag = a5
ab:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(p == 1) != 0 {
		goto ac
	}
ad:
	gw = m.G1
	if gw == 0 {
		goto ae
	}
	cA = ag
af:
	an = cA
ag:
	gy = m.G1
	if gy == 0 {
		goto ah
	}
	cC = an
	cD = P
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	bc = cC
	ao = cD
ak:
	gD = m.G1
	if gD == 0 {
		goto al
	}
	ap = bc
am:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(p == 2) != 0 {
		goto an
	}
ao:
	hg = m.G1
	if hg == 0 {
		goto ap
	}
	cX = ap
	cY = ao
	cZ = o
aq:
	q = cX
	r = cY
	s = cZ
g:
	hj = m.G1
	if hj == 0 {
		goto ar
	}
	c2 = q
as:
	S = c2
	t = r
	u = s
c:
	hn = m.G1
	if hn == 0 {
		goto at
	}
	c9 = S
au:
	ay = c9
	K = t
	L = u
e:
	hr = m.G1
	if hr == 0 {
		goto av
	}
	az = ay
	aA = K
	aB = L
h:
	hx = m.G1
	if hx == 0 {
		goto aw
	}
	de = az
	bm = aA
	bn = aB
ax:
	hA = m.G1
	if hA == 0 {
		goto ay
	}
	dp = de
	dq = bm
	l = bn
az:
	hI = m.G1
	if hI == 0 {
		goto aA
	}
	aE = dp
	bt = dq
aB:
	hK = m.G1
	if hK == 0 {
		goto aC
	}
	bu = aE
	T = bt
aD:
	hM = m.G1
	if hM == 0 {
		goto aE
	}
	aF = bu
aF:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(p == 3) != 0 {
		goto aG
	}
aH:
	ip = m.G1
	if ip == 0 {
		goto aI
	}
	dL = aF
aJ:
	bz = dL
aK:
	ir = m.G1
	if ir == 0 {
		goto aL
	}
	dO = bz
	dP = T
aM:
	iv = m.G1
	if iv == 0 {
		goto aN
	}
	d2 = dO
	d3 = dP
aO:
	i = d2
	j = c
	g = d3
	h = l
a:
	iG = m.G1
	if iG == 0 {
		goto aP
	}
	aO = i
	V = j
	aX = G
aQ:
	iH = m.G1
	if iH == 0 {
		goto aR
	}
	aP = aO
aS:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(p == 4) != 0 {
		goto aT
	}
	N = aX
aU:
	jh = m.G1
	if jh == 0 {
		goto aV
	}
	ee = aP
	ef = V
	eR = N
aW:
	bM = ee
	eg = ef
	ab = eR
aX:
	jj = m.G1
	if jj == 0 {
		goto aY
	}
	bN = d
	bO = bM
	bP = eg
aZ:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(p == 5) != 0 {
		goto a0
	}
a1:
	bW = bN
	aV = bO
	bX = bP
	bY = g
	bZ = h
	b2 = ab
i:
	j0 = m.G1
	if j0 == 0 {
		goto a2
	}
	eq = bW
	er = aV
	es = bX
	et = bY
	eu = bZ
	eT = b2
a3:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(p == 6) != 0 {
		goto a4
	}
a5:
	kv = m.G1
	if kv == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 32
	eY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	kF = *(*int64)(unsafe.Add(a, uint32(x)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	d = eZ
	O = e0
	c = e1
	b3 = e2
	b4 = e3
	o = e4
	aa = kF
	goto L
b:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = E
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(F))) = z
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = D
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 32
	m.StepsLeft = b
	return 0
M:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	p = fb
	goto N
O:
	fd = m.G0
	b5 = fd - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = b5
	ad = base.B2i32(O == 3)
	goto P
Q:
	if ad != 0 {
		I = ad
		G = aa
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d+560)))
	ff = base.B2i32(b6 == 0)
	if b6 == 0 {
		I = ff
		G = aa
		goto f
	}
	ae = d + 672
	goto R
S:
	aZ = 0
	fh = m.G1
	if fh == 2 {
		goto a7
	}
	b9 = aZ
	ca = aZ
a8:
	fo = m.G1
	if fo == 2 {
		goto a9
	}
	a0 = aZ
ba:
	fv = m.G1
	if fv == 0 {
		goto bb
	}
	af = b9
	k = ca
bc:
	fx = m.G1
	cb = 0
	if base.B2i32(fx == cb)|base.B2i32(a0 == cb) != 0 {
		goto bd
	}
	a2 = af
be:
	fA = m.G1
	if fA != 0 {
		goto bf
	}
	a3 = base.B2i32(a2 == 0)
bg:
	fB = m.G1
	if fB == 0 {
		goto bh
	}
	a4 = a3
bi:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(a0 == 1) != 0 {
		goto bj
	}
j:
	fE = m.G1
	if fE == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fO = m.G1
	if fO == 1 {
		z = d
		A = O
		B = c
		C = ae
		D = o
		H = aa
		E = 0
		goto b
	}
	b1 = eH
	goto T
a7:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 8
	fl = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	fn = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = fn
	ca = fm
	goto a8
l:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ce
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = k
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	eH = 0
	goto k
a9:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	a0 = fu
	goto ba
bb:
	fw = m.G0
	a1 = fw - 32
	m.G0 = a1
	af = a1 + 16
	k = a1
	goto bc
bd:
	m.StepsLeft = b - 1
	fy = Fn12431(m, 28445840, af)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		cd = af
		ce = 0
		goto l
	}
	a2 = fy
	goto be
bf:
	a3 = a2
	goto bg
bh:
	if a3 != 0 {
		goto j
	}
	a4 = k + 16
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn10316(m, a4)
	a = m.M
	b = m.StepsLeft
	cc = 1
	fD = m.G1
	if fD == cc {
		cd = a4
		ce = cc
		goto l
	}
	goto j
bk:
	kG = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eB = 0
	m.StepsLeft = b - 1
	Fn12714(m, k, kG, eB, 1000000000, eB)
	a = m.M
	b = m.StepsLeft
	kH = int64(*(*int32)(unsafe.Add(a, uint32(k)+24)))
	eC = *(*int64)(unsafe.Add(a, uint32(k)))
	kI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + 32
	eD = kH + eC
	eE = -1
	if uint64(eD) < uint64(eC) {
		goto bl
	}
	eF = eD
bm:
	if kI != 0 {
		goto bn
	}
	eG = eF
bo:
	eH = eG
	goto k
bl:
	eF = eE
	goto bm
bn:
	eG = eE
	goto bo
U:
	*(*int64)(unsafe.Add(a, uint32(ae))) = b1
	goto V
W:
	J = O
	goto X
Y:
	switch J {
	case 0:
		de = J
		bm = I
		bn = o
		goto ax
	case 1:
	case 2:
		cC = J
		cD = I
		goto ai
	default:
		dp = J
		dq = I
		l = o
		goto az
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	fS = *(*int32)(unsafe.Add(a, _consts[29]))
	a5 = cg
	P = fS
	goto Z
aa:
	if P != 0 {
		an = a5
		goto ag
	}
	ag = e + 12
	goto ab
ac:
	Q = 0
	fV = m.G1
	if fV == 2 {
		goto bp
	}
	ai = ag
	ch = Q
	ci = Q
	cj = Q
bq:
	f4 = m.G1
	if f4 == 2 {
		goto br
	}
	ck = Q
bs:
	gb = m.G1
	if gb == 0 {
		goto bt
	}
	cq = Q
	ak = ch
	cr = ci
	al = cj
bu:
	gf = m.G1
	if gf == 0 {
		goto bv
	}
	a8 = cr
bw:
	gi = m.G1
	cy = 0
	if base.B2i32(gi == cy)|base.B2i32(ck == cy) != 0 {
		goto bx
	}
m:
	gk = m.G1
	if gk == 0 {
		goto by
	}
n:
	cz = 1
	gv = m.G1
	if gv == cz {
		z = d
		A = ag
		B = c
		C = P
		D = o
		H = G
		E = cz
		goto b
	}
	goto ad
bp:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 16
	fZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	f1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = f0
	ch = f3
	ci = f1
	cj = f2
	goto bq
bz:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = a9
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ak
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	goto n
br:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	ck = ga
	goto bs
bt:
	gc = m.G0
	a6 = gc - 16
	m.G0 = a6
	cl = *(*int32)(unsafe.Add(a, _consts[28]))
	cm = *(*int32)(unsafe.Add(a, _consts[29]))
	if cm != 0 {
		aj = cm
		goto o
	}
	m.StepsLeft = b - 1
	cn = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cn
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(cn+28)))
	if cp == co {
		aj = co
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	aj = gd
o:
	ge = *(*int32)(unsafe.Add(a, uint32(cl+44)))
	cq = base.B2i32(aj != ge)
	ak = a6
	cr = aj
	al = cl
	goto bu
bv:
	if cq == 0 {
		goto bA
	}
	cu = *(*int32)(unsafe.Add(a, _consts[29]))
	if cu != 0 {
		a7 = cu
		goto p
	}
	m.StepsLeft = b - 1
	cv = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	if cx == cw {
		a7 = cw
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cx+12)))
	a7 = gh
p:
	a8 = a7
	goto bw
bA:
	cs = al + 48
	gg = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = gg + 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	goto m
bx:
	a9 = 0
	m.StepsLeft = b - 1
	Fn11437(m, a8, al, a9, a9, ai)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto bz
	}
	goto m
by:
	m.G0 = ak + 16
	goto n
ae:
	gx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cA = gx
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	gz = *(*int32)(unsafe.Add(a, _consts[29]))
	if gz != 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, _consts[28]))
	gA = *(*int32)(unsafe.Add(a, uint32(ba+184)))
	cB = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	if gA == cB {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10050(m, ba, cB)
	a = m.M
	b = m.StepsLeft
q:
	i = an
	j = c
	g = P
	h = o
	goto a
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
	gC = *(*int32)(unsafe.Add(a, _consts[29]))
	bc = base.B2i32(gC == bb)
	ao = bb
	goto ak
al:
	if bc != 0 {
		ap = e + 12
		goto am
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	gE = *(*int32)(unsafe.Add(a, _consts[28]))
	q = gE
	r = ao
	s = cE
	goto g
an:
	R = 0
	gG = m.G1
	if gG == 2 {
		goto bB
	}
	ar = ap
	cF = R
	cG = R
	cH = R
bC:
	gP = m.G1
	if gP == 2 {
		goto bD
	}
	cI = R
bE:
	gW = m.G1
	if gW == 0 {
		goto bF
	}
	cO = R
	at = cF
	cP = cG
	au = cH
bG:
	g0 = m.G1
	if g0 == 0 {
		goto bH
	}
	bf = cP
bI:
	g3 = m.G1
	cW = 0
	if base.B2i32(g3 == cW)|base.B2i32(cI == cW) != 0 {
		goto bJ
	}
r:
	g5 = m.G1
	if g5 == 0 {
		goto bK
	}
s:
	hf = m.G1
	if hf == 1 {
		z = d
		A = ap
		B = c
		C = ao
		D = o
		H = G
		E = 2
		goto b
	}
	goto ao
bB:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 16
	gK = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(aq)))
	gM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = gL
	cF = gO
	cG = gM
	cH = gN
	goto bC
bL:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bg
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 16
	goto s
bD:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cI = gV
	goto bE
bF:
	gX = m.G0
	bd = gX - 16
	m.G0 = bd
	cJ = *(*int32)(unsafe.Add(a, _consts[28]))
	cK = *(*int32)(unsafe.Add(a, _consts[29]))
	if cK != 0 {
		as = cK
		goto t
	}
	m.StepsLeft = b - 1
	cL = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = cL
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(cL+28)))
	if cN == cM {
		as = cM
		goto t
	}
	gY = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	as = gY
t:
	gZ = *(*int32)(unsafe.Add(a, uint32(cJ+44)))
	cO = base.B2i32(as != gZ)
	at = bd
	cP = as
	au = cJ
	goto bG
bH:
	if cO == 0 {
		goto bM
	}
	cS = *(*int32)(unsafe.Add(a, _consts[29]))
	if cS != 0 {
		be = cS
		goto u
	}
	m.StepsLeft = b - 1
	cT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cT
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(cT+28)))
	if cV == cU {
		be = cU
		goto u
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cV+12)))
	be = g2
u:
	bf = be
	goto bI
bM:
	cQ = au + 48
	g1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	*(*int32)(unsafe.Add(a, uint32(ar))) = cR
	goto r
bJ:
	bg = 0
	m.StepsLeft = b - 1
	Fn11437(m, bf, au, bg, bg, ar)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bL
	}
	goto r
bK:
	m.G0 = at + 16
	goto s
ap:
	hh = *(*int32)(unsafe.Add(a, _consts[29]))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[28]))
	if hh != 0 {
		q = ax
		r = 0
		s = aw
		goto g
	}
	bh = 1
	hi = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	if hi != bh {
		S = ax
		t = bh
		u = aw
		goto c
	}
	cX = ax
	cY = bh
	cZ = aw
	goto aq
ar:
	hk = *(*int32)(unsafe.Add(a, uint32(q+584)))
	if hk != 0 {
		S = q
		t = r
		u = s
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, _consts[42]))
	if hl != 0 {
		S = q
		t = r
		u = s
		goto c
	}
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if hm&1 != 0 {
		S = q
		t = r
		u = s
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q+32)))
	if bi == 0 {
		ay = bi
		K = r
		L = s
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bi+332)))
	c1 = base.B2i32(c0 == 0)
	if c0 == 0 {
		ay = c1
		K = r
		L = s
		goto e
	}
	c2 = c1
	goto as
at:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	c3 = ho & 16
	if c3 != 0 {
		ay = c3
		K = t
		L = u
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d+512)))
	c5 = *(*int32)(unsafe.Add(a, uint32(d+516)))
	hp = base.B2i32(uint32(c5) < uint32(c4))
	if uint32(c5) < uint32(c4) {
		az = hp
		aA = t
		aB = u
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[44]))
	hq = *(*int32)(unsafe.Add(a, _consts[45]))
	c7 = c6 - hq
	if uint32(c7) <= uint32(c6) {
		goto bN
	}
	bj = 0
bO:
	c8 = base.B2i32(255 < uint32(bj))
	if 255 < uint32(bj) {
		az = c8
		aA = t
		aB = u
		goto h
	}
	c9 = c8
	goto au
bN:
	bj = c7
	goto bO
av:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	if K != 0 {
		goto bP
	}
bQ:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	*(*int64)(unsafe.Add(a, uint32(d+672))) = 0
	bW = d
	aV = dc
	bX = c
	bY = K
	bZ = L
	b2 = G
	goto i
bP:
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	hs = *(*int32)(unsafe.Add(a, uint32(v+184)))
	da = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if hs != da {
		goto v
	}
	ht = *(*int32)(unsafe.Add(a, uint32(v+188)))
	hu = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if ht != hu {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10052(m, v, da)
	a = m.M
	b = m.StepsLeft
v:
	bk = v + 48
	hv = *(*int32)(unsafe.Add(a, uint32(bk)))
	db = hv - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = db
	*(*int32)(unsafe.Add(a, uint32(e+12))) = db
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if hw == 0 {
		goto bR
	}
bS:
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, v+40)
	a = m.M
	b = m.StepsLeft
	goto bS
aw:
	hy = *(*int32)(unsafe.Add(a, _consts[29]))
	if hy != 0 {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, _consts[28]))
	hz = *(*int32)(unsafe.Add(a, uint32(bl+184)))
	dd = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	if hz == dd {
		goto w
	}
	m.StepsLeft = b - 1
	Fn10050(m, bl, dd)
	a = m.M
	b = m.StepsLeft
w:
	i = az
	j = c
	g = aA
	h = aB
	goto a
ay:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	hB = *(*int32)(unsafe.Add(a, _consts[29]))
	if hB == bo {
		goto bT
	}
	br = bo
bU:
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	i = br
	j = c
	g = bm
	h = bn
	goto a
bT:
	hC = m.G0
	aC = hC - 16
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, _consts[28]))
	df = *(*int32)(unsafe.Add(a, _consts[29]))
	if df != 0 {
		bp = df
		goto x
	}
	m.StepsLeft = b - 1
	dg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dg
	dh = 0
	di = *(*int32)(unsafe.Add(a, uint32(dg+28)))
	if di == dh {
		bp = dh
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(di+12)))
	bp = hD
x:
	hE = *(*int32)(unsafe.Add(a, uint32(aD+44)))
	if bp != hE {
		goto bV
	}
bW:
	dn = aD + 48
	hG = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = hG + 1
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	*(*int32)(unsafe.Add(a, uint32(e+12))) = do
	m.G0 = aC + 16
	hH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = hH
	goto bU
bV:
	dj = *(*int32)(unsafe.Add(a, _consts[29]))
	if dj != 0 {
		bq = dj
		goto y
	}
	m.StepsLeft = b - 1
	dk = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dk
	dl = 0
	dm = *(*int32)(unsafe.Add(a, uint32(dk+28)))
	if dm == dl {
		bq = dl
		goto y
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	bq = hF
y:
	m.StepsLeft = b - 1
	Fn10033(m, aD+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD+44))) = bq
	goto bW
aA:
	bs = d + 16
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	hJ = dr & 65023
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(hJ)
	aE = base.B2i32(dr&256 == 0)
	bt = bs
	goto aB
aC:
	if aE != 0 {
		dO = aE
		dP = bt
		goto aM
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ds
	hL = *(*int32)(unsafe.Add(a, _consts[29]))
	bu = ds
	T = hL
	goto aD
aE:
	if T != 0 {
		bz = bu
		goto aK
	}
	aF = e + 12
	goto aF
aG:
	U = 0
	hO = m.G1
	if hO == 2 {
		goto bX
	}
	aH = aF
	dt = U
	du = U
	dv = U
bY:
	hX = m.G1
	if hX == 2 {
		goto bZ
	}
	dw = U
b0:
	h4 = m.G1
	if h4 == 0 {
		goto b1
	}
	dC = U
	aJ = dt
	dD = du
	aK = dv
b2:
	h8 = m.G1
	if h8 == 0 {
		goto b3
	}
	bx = dD
b4:
	ib = m.G1
	dK = 0
	if base.B2i32(ib == dK)|base.B2i32(dw == dK) != 0 {
		goto b5
	}
z:
	id = m.G1
	if id == 0 {
		goto b6
	}
A:
	io = m.G1
	if io == 1 {
		z = d
		A = aF
		B = c
		C = T
		D = l
		H = G
		E = 3
		goto b
	}
	goto aH
bX:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 16
	hS = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(aG)))
	hU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = hT
	dt = hW
	du = hU
	dv = hV
	goto bY
b7:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = by
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aJ
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 16
	goto A
bZ:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	dw = h3
	goto b0
b1:
	h5 = m.G0
	bv = h5 - 16
	m.G0 = bv
	dx = *(*int32)(unsafe.Add(a, _consts[28]))
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
	if dy != 0 {
		aI = dy
		goto B
	}
	m.StepsLeft = b - 1
	dz = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = dz
	dA = 0
	dB = *(*int32)(unsafe.Add(a, uint32(dz+28)))
	if dB == dA {
		aI = dA
		goto B
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	aI = h6
B:
	h7 = *(*int32)(unsafe.Add(a, uint32(dx+44)))
	dC = base.B2i32(aI != h7)
	aJ = bv
	dD = aI
	aK = dx
	goto b2
b3:
	if dC == 0 {
		goto b8
	}
	dG = *(*int32)(unsafe.Add(a, _consts[29]))
	if dG != 0 {
		bw = dG
		goto C
	}
	m.StepsLeft = b - 1
	dH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dH
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(dH+28)))
	if dJ == dI {
		bw = dI
		goto C
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	bw = ia
C:
	bx = bw
	goto b4
b8:
	dE = aK + 48
	h9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = h9 + 1
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF
	goto z
b5:
	by = 0
	m.StepsLeft = b - 1
	Fn11437(m, bx, aK, by, by, aH)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		goto b7
	}
	goto z
b6:
	m.G0 = aJ + 16
	goto A
aI:
	iq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dL = iq
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	is = *(*int32)(unsafe.Add(a, _consts[29]))
	if is != 0 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, _consts[28]))
	it = *(*int32)(unsafe.Add(a, uint32(bA+184)))
	dM = *(*int32)(unsafe.Add(a, uint32(bA+44)))
	if it == dM {
		goto D
	}
	m.StepsLeft = b - 1
	Fn10050(m, bA, dM)
	a = m.M
	b = m.StepsLeft
D:
	bB = d + 16
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	dN = iu | 512
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(dN)
	i = dN
	j = bB
	g = T
	h = l
	goto a
aN:
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	if w == 0 {
		goto b9
	}
ca:
	ix = *(*int32)(unsafe.Add(a, uint32(y+584)))
	if ix != 0 {
		i = y
		j = c
		g = w
		h = l
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, _consts[42]))
	if iy != 0 {
		i = y
		j = c
		g = w
		h = l
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if iz&1 != 0 {
		i = y
		j = c
		g = w
		h = l
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if dQ != 0 {
		goto cb
	}
cc:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bC
	if w == bC {
		goto cd
	}
	bF = bC
ce:
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	d2 = bF
	d3 = w
	goto aO
b9:
	iw = *(*int32)(unsafe.Add(a, uint32(y+24)))
	if iw != 1 {
		i = y
		j = c
		g = w
		h = l
		goto a
	}
	goto ca
cb:
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+332)))
	if dR != 0 {
		i = dR
		j = c
		g = w
		h = l
		goto a
	}
	goto cc
cd:
	iA = m.G0
	aM = iA - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, _consts[28]))
	dS = *(*int32)(unsafe.Add(a, _consts[29]))
	if dS != 0 {
		bD = dS
		goto E
	}
	m.StepsLeft = b - 1
	dT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dT
	dU = 0
	dV = *(*int32)(unsafe.Add(a, uint32(dT+28)))
	if dV == dU {
		bD = dU
		goto E
	}
	iB = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	bD = iB
E:
	iC = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	if bD != iC {
		goto cf
	}
cg:
	d0 = aN + 48
	iE = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = iE + 1
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d1
	m.G0 = aM + 16
	iF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = iF
	goto ce
cf:
	dW = *(*int32)(unsafe.Add(a, _consts[29]))
	if dW != 0 {
		bE = dW
		goto F
	}
	m.StepsLeft = b - 1
	dX = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dX
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(dX+28)))
	if dZ == dY {
		bE = dY
		goto F
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dZ+12)))
	bE = iD
F:
	m.StepsLeft = b - 1
	Fn10033(m, aN+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN+44))) = bE
	goto cg
aP:
	d4 = d + 672
	eI = *(*int64)(unsafe.Add(a, uint32(d4)))
	aO = base.B2i32(eI == 0)
	V = d4
	aX = eI
	goto aQ
aR:
	if aO != 0 {
		bM = aO
		eg = V
		ab = aX
		goto aX
	}
	aP = d + 680
	goto aS
aT:
	bG = 0
	iJ = m.G1
	if iJ == 2 {
		goto ch
	}
	d6 = bG
	d7 = bG
ci:
	iQ = m.G1
	if iQ == 2 {
		goto cj
	}
	bH = bG
ck:
	iX = m.G1
	if iX == 0 {
		goto cl
	}
	aQ = d6
	n = d7
cm:
	iZ = m.G1
	d8 = 0
	if base.B2i32(iZ == d8)|base.B2i32(bH == d8) != 0 {
		goto cn
	}
	bJ = aQ
co:
	i2 = m.G1
	if i2 != 0 {
		goto cp
	}
	bK = base.B2i32(bJ == 0)
cq:
	i3 = m.G1
	if i3 == 0 {
		goto cr
	}
	bL = bK
cs:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(bH == 1) != 0 {
		goto ct
	}
G:
	i6 = m.G1
	if i6 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	jg = m.G1
	if jg == 1 {
		z = d
		A = aP
		B = V
		C = g
		D = h
		H = aX
		E = 4
		goto b
	}
	N = eP
	goto aU
ch:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 8
	iN = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(d5)))
	iP = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = iP
	d7 = iO
	goto ci
I:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = eb
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = n
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ea
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 8
	eP = 0
	goto H
cj:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	bH = iW
	goto ck
cl:
	iY = m.G0
	bI = iY - 32
	m.G0 = bI
	aQ = bI + 16
	n = bI
	goto cm
cn:
	m.StepsLeft = b - 1
	i0 = Fn12431(m, 28445840, aQ)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		ea = aQ
		eb = 0
		goto I
	}
	bJ = i0
	goto co
cp:
	bK = bJ
	goto cq
cr:
	if bK != 0 {
		goto G
	}
	bL = n + 16
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn10316(m, bL)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	i5 = m.G1
	if i5 == d9 {
		ea = bL
		eb = d9
		goto I
	}
	goto G
cu:
	kJ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	eJ = 0
	m.StepsLeft = b - 1
	Fn12714(m, n, kJ, eJ, 1000000000, eJ)
	a = m.M
	b = m.StepsLeft
	kK = int64(*(*int32)(unsafe.Add(a, uint32(n)+24)))
	eK = *(*int64)(unsafe.Add(a, uint32(n)))
	kL = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + 32
	eL = kK + eK
	eM = -1
	if uint64(eL) < uint64(eK) {
		goto cv
	}
	eN = eL
cw:
	if kL != 0 {
		goto cx
	}
	eO = eN
cy:
	eP = eO
	goto H
cv:
	eN = eM
	goto cw
cx:
	eO = eM
	goto cy
aV:
	*(*int64)(unsafe.Add(a, uint32(aP))) = N
	kM = *(*int64)(unsafe.Add(a, uint32(V)))
	aY = N - kM
	ji = base.B2i32(uint64(N) < uint64(aY))
	ed = d + 688
	if uint64(N) < uint64(aY) {
		goto cz
	}
	eQ = aY
cA:
	*(*int64)(unsafe.Add(a, uint32(ed))) = eQ
	ee = ed
	ef = ji
	eR = aY
	goto aW
cz:
	eQ = 0
	goto cA
aY:
	W = d + 16
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if X&64 != 0 {
		eq = W
		er = bM
		es = X
		et = g
		eu = h
		eT = ab
		goto a3
	}
	jk = X | 64
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(jk)
	eh = 1
	jl = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if jl&8 == 0 {
		bW = W
		aV = eh
		bX = X
		bY = g
		bZ = h
		b2 = ab
		goto i
	}
	bN = W
	bO = eh
	bP = X
	goto aZ
a0:
	aR = 0
	jn = m.G1
	if jn == 2 {
		goto cB
	}
	Y = 134217728
	ei = aR
	ej = aR
	ek = aR
cC:
	jw = m.G1
	if jw == 2 {
		goto cD
	}
	el = aR
cE:
	jD = m.G1
	if jD == 0 {
		goto cF
	}
	f = ei
	bR = ej
	bS = ek
cG:
	jI = m.G1
	if jI == 0 {
		goto cH
	}
	bU = Y
	bV = bS
cI:
	jM = m.G1
	eo = 0
	if base.B2i32(jM == eo)|base.B2i32(el == eo) != 0 {
		goto cJ
	}
d:
	jO = m.G1
	if jO == 0 {
		goto cK
	}
J:
	jZ = m.G1
	if jZ == 1 {
		z = bN
		A = bO
		B = bP
		C = g
		D = h
		H = ab
		E = 5
		goto b
	}
	goto a1
cB:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 16
	jr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(aS)))
	jt = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = js
	ei = jt
	ej = jv
	ek = ju
	goto cC
cL:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = ep
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bR
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 16
	goto J
cD:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	el = jC
	goto cE
cF:
	jE = m.G0
	Z = jE - 48
	m.G0 = Z
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bQ
	jF = *(*int32)(unsafe.Add(a, _consts[29]))
	if jF == bQ {
		goto cM
	}
	em = bQ
cN:
	jH = *(*int32)(unsafe.Add(a, _consts[47]))
	f = Z
	bR = em
	bS = base.B2i32(jH&Y == 0)
	goto cG
cM:
	m.StepsLeft = b - 1
	Fn11438(m, Z+4)
	a = m.M
	b = m.StepsLeft
	jG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	em = jG
	goto cN
cH:
	if bS != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aT
	bT = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if bT == 0 {
		goto d
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	en = *(*int32)(unsafe.Add(a, uint32(jJ+16)))
	jK = *(*int32)(unsafe.Add(a, uint32(en+524)))
	if jK&Y == 0 {
		goto d
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = eS
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = jL
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = eS
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	bU = f + 4
	bV = en + 520
	goto cI
cJ:
	ep = 0
	m.StepsLeft = b - 1
	Fn11458(m, bU, bV, ep)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		goto cL
	}
	goto d
cK:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bR
	jP = *(*int32)(unsafe.Add(a, _consts[29]))
	if jP == 0 {
		goto cO
	}
cP:
	m.G0 = f + 48
	goto J
cO:
	m.StepsLeft = b - 1
	Fn11439(m, f+4)
	a = m.M
	b = m.StepsLeft
	goto cP
a2:
	m.G0 = e + 16
	m.StepsLeft = b
	return aV
a4:
	ev = 0
	j2 = m.G1
	if j2 == 2 {
		goto cQ
	}
	b0 = 25342717
	aW = ev
cR:
	j9 = m.G1
	if j9 == 2 {
		goto cS
	}
	ex = ev
cT:
	kg = m.G1
	if kg == 0 {
		goto cU
	}
cV:
	ki = m.G1
	ez = 0
	if base.B2i32(ki == ez)|base.B2i32(ex == ez) != 0 {
		goto cW
	}
cX:
	kk = m.G1
	if kk == 0 {
		goto cY
	}
cZ:
	ku = m.G1
	if ku == 1 {
		z = eq
		A = er
		B = es
		C = et
		D = eu
		H = eT
		E = 6
		goto b
	}
	goto a5
cQ:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 8
	j6 = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(ew)))
	j8 = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	b0 = j7
	aW = j8
	goto cR
c0:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = 0
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = b0
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = aW
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 8
	goto cZ
cS:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	ex = kf
	goto cT
cU:
	kh = m.G0
	ey = kh - 16
	m.G0 = ey
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = aW
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn5064(m, b0, aW)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		goto c0
	}
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5872(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bs, bt, bu, bv, bw, e, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var c, av, aw, C, D, ax, ay, E, F, bG, bH, bI, bJ, bK, bL, bM int32
	var G, bN, bO, az, aA, H, I, bP, bQ, bR, t, u, g, J, bS, aB int32
	var bT, v, w, aC, aD, aE, aF, bU, K, bV, aG, aH, aI, aJ, bW, L int32
	var aK, bX, aL, bY, aM, j, x, bZ, aN, b0, b1, b2, h, b3, aO, b4 int32
	var b5, N, b6, aP, b7, O, P, b8, aQ, y, Q, aR, aS, aT, z, b9 int32
	var k, aU, l, i, ca, n, cb, aV, cc, R, aW, cd, ce, S, cf, T int32
	var U, V, A, B, cg, aX, ch, aY, ci, cj, aZ, ck, a0, W, X, Y int32
	var o, a1, Z, a2, aa, a3, ab, ac, ad, p, a4, ae, a5, af, a6, ag int32
	var ah, ai, q, a7, aj, a8, ak, a9, al, am, an, r, ba, ao, bb, ap int32
	var bc, aq, ar, as, s, bd, at, be, au, bf, bg, bh, bi, bj, bk, bl int32
	var bm, cl, cm, cn, co, cp, cq, f, cr, cs, ct int32
	var bn, bo, bp, bq, br int64
	_ = ca
	d = 0
	bs = m.G1
	if bs == 2 {
		goto l
	}
	c = l0
	av = d
	aw = d
	C = d
	D = d
	ax = d
	ay = d
	E = d
	F = d
m:
	bG = m.G1
	if bG == 2 {
		goto n
	}
	G = d
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	t = av
	u = aw
	g = ax
	J = ay
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	j = t
	x = u
s:
	bZ = m.G1
	aN = 0
	if base.B2i32(bZ == aN)|base.B2i32(G == aN) != 0 {
		goto t
	}
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
w:
	O = j
	P = x
f:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	aQ = D
	y = E
	Q = F
y:
	aR = O
	aS = P
	aT = C
	z = aQ
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	V = aR
	A = aS
	B = aT
B:
	cg = m.G1
	if A != 0 {
		goto C
	}
	aX = 1
D:
	if aX != 0 {
		goto E
	}
F:
	cj = m.G1
	if cj == 0 {
		goto G
	}
H:
	ck = m.G1
	if ck == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 36
	bw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bx
	av = bF
	aw = by
	C = bz
	D = bA
	ax = bB
	ay = bC
	E = bD
	F = bE
	goto m
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = bm
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bl
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 36
	m.StepsLeft = b
	return
n:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	G = bM
	goto o
p:
	bO = m.G0
	az = 16
	aA = bO - az
	m.G0 = aA
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c+1320))) = H
	I = c + az
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	bQ = bP&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	t = H
	u = base.B2i32(bR&128 == H)
	g = aA
	J = I
	goto q
r:
	if u != 0 {
		O = t
		P = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	if aB != 0 {
		goto K
	}
	bT = m.G0
	v = bT - 16
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	if aC != 0 {
		K = aC
		goto h
	}
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		K = aE
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	K = bU
h:
	bV = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if K != bV {
		goto L
	}
M:
	aK = w + 48
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bX + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aL
	m.G0 = v + 16
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = bY
N:
	j = aM
	x = aB
	goto s
K:
	aM = t
	goto N
L:
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	if aG != 0 {
		L = aG
		goto i
	}
	m.StepsLeft = b - 1
	aH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if aJ == aI {
		L = aI
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	L = bW
i:
	m.StepsLeft = b - 1
	Fn10033(m, w+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w+44))) = L
	goto M
t:
	m.StepsLeft = b - 1
	Fn5884(m, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		bg = j
		bh = x
		bi = C
		bj = D
		bk = E
		bl = F
		bm = 0
		goto g
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	b2 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b2 != 0 {
		O = j
		P = x
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[28]))
	b3 = *(*int32)(unsafe.Add(a, uint32(h+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if b3 != aO {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h+188)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if b4 != b5 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10052(m, h, aO)
	a = m.M
	b = m.StepsLeft
j:
	N = h + 48
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	aP = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aP
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b7 == 0 {
		goto O
	}
P:
	goto w
O:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, h+40)
	a = m.M
	b = m.StepsLeft
	goto P
x:
	aQ = 0
	y = c + 1340
	Q = c + 24
	goto y
A:
	k = Q + z*88
	aU = k - -64
	l = k + 56
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	ca = base.B2i32(i == l)
	if i == l {
		goto Q
	}
	n = i - 52
R:
	*(*int32)(unsafe.Add(a, uint32(aU))) = n
	if n != 0 {
		goto S
	}
T:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(k+76))) = aV
	*(*int32)(unsafe.Add(a, uint32(k+52))) = aV
	if i == l {
		T = i
		U = n
		goto k
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if cc&4 != 0 {
		T = i
		U = n
		goto k
	}
	R = i
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = R - 24
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ce = cd | 1
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ce)
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if l != S {
		R = S
		goto U
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aU)))
	T = S
	U = cf
k:
	V = T
	A = U
	B = k
	goto B
Q:
	n = 0
	goto R
S:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cb + 1
	goto T
C:
	aX = cg
	goto D
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(G == 1) != 0 {
		goto V
	}
W:
	goto F
V:
	m.StepsLeft = b - 1
	Fn5885(m, c, B)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ci = m.G1
	if ci == aY {
		bg = V
		bh = A
		bi = B
		bj = z
		bk = y
		bl = Q
		bm = aY
		goto g
	}
	goto W
G:
	aZ = z + 1
	if aZ != 5 {
		aR = V
		aS = A
		aT = B
		z = aZ
		goto z
	}
	goto H
I:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c+508))) = a0
	W = c + 60
	X = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if X == a0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+68)))
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if uint32(o) < uint32(a1) {
		goto X
	}
	if Y == 0 {
		goto a
	}
	Z = Y
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if a2 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
a:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(W))) = bn
	ab = c + 148
	ac = *(*int32)(unsafe.Add(a, uint32(c+160)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+156)))
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if uint32(a4) <= uint32(p) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(p+4))) = a4
	ae = p
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a5 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
b:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(ab))) = bo
	ag = c + 236
	ah = *(*int32)(unsafe.Add(a, uint32(c+248)))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+244)))
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+240)))
	if uint32(a7) <= uint32(q) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(q+4))) = a7
	aj = q
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a8 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
c:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(ag))) = bp
	al = c + 324
	am = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if am == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+332)))
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	ba = *(*int32)(unsafe.Add(a, uint32(c+328)))
	if uint32(ba) <= uint32(r) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+8))) = an
	*(*int32)(unsafe.Add(a, uint32(r+4))) = ba
	ao = r
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if bb != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ao
d:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(al))) = bq
	aq = c + 412
	ar = *(*int32)(unsafe.Add(a, uint32(c+424)))
	if ar == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+420)))
	s = *(*int32)(unsafe.Add(a, uint32(aq)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+416)))
	if uint32(bd) <= uint32(s) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = as
	*(*int32)(unsafe.Add(a, uint32(s+4))) = bd
	at = s
ak:
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	if be != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = at
e:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(aq))) = br
	m.G0 = g + 16
	goto J
X:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(o+4))) = a1
	Z = o
	goto Y
Z:
	aa = a2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if a3 != 0 {
		aa = a3
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = Z
	goto a
aa:
	if ad != 0 {
		ae = ad
		goto ab
	}
	goto b
ac:
	af = a5
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if a6 != 0 {
		af = a6
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af+8))) = ae
	goto b
ad:
	if ai != 0 {
		aj = ai
		goto ae
	}
	goto c
af:
	ak = a8
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if a9 != 0 {
		ak = a9
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = aj
	goto c
ag:
	if an != 0 {
		ao = an
		goto ah
	}
	goto d
ai:
	ap = bb
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if bc != 0 {
		ap = bc
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = ao
	goto d
aj:
	if as != 0 {
		at = as
		goto ak
	}
	goto e
al:
	au = be
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(au+8)))
	if bf != 0 {
		au = bf
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(au+8))) = at
	goto e
}
func Fn5907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bz, bA, bB, bC, bD, j, bE, bF, bG, bH, bI, bJ, bK, bL, d int32
	var f, c, aE, aF, aG, aH, v, bM, bN, bO, bP, bQ, bR, bS, h, bT int32
	var bU, aI, bV, aJ, bW, w, e, D, x, bX, aK, bY, bZ, y, b0, b1 int32
	var ac, ad, aL, aM, b2, b3, b4, b5, b6, b7, b8, aN, b9, ca, ae, E int32
	var cb, cc, cd, ce, cf, cg, ch, aO, ci, cj, aP, ck, aQ, cl, cm, cn int32
	var co, cp, cq, cr, cs, aR, ct, cu, cv, aS, cw, cx, cy, cz, cA, F int32
	var G, H, cB, cC, cD, af, cE, cF, aT, aU, aV, g, ag, cG, cH, I int32
	var cI, cJ, aW, cK, z, J, A, cL, cM, cN, B, cO, ah, aX, cP, K int32
	var cQ, cR, cS, cT, cU, cV, aY, cW, cX, ai, L, cY, cZ, c0, c1, c2 int32
	var c3, c4, aZ, c5, c6, a0, c7, a1, c8, c9, da, db, dc, dd, de, df int32
	var a2, dg, dh, di, dj, dk, aj, dl, dm, dn, N, O, P, do, dp, dq int32
	var a3, Q, ak, R, S, dr, a4, al, T, ds, U, dt, du, am, dv, V int32
	var W, dw, dx, an, a5, a6, a7, dy, dz, ao, a8, X, dA, ap, a9, dB int32
	var Y, aq, ba, dC, C, ar, dD, dE, bb, dF, dG, dH, dI, bc, dJ, bd int32
	var as, at, au, dK, be, dL, dM, dN, dO, dP, bf, dQ, dR, av, Z, dS int32
	var dT, dU, dV, dW, dX, dY, bg, dZ, d0, bh, d1, bi, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, bj, ea, eb, ec, ed, ee, aw, bk, bl, ef, eg, bm int32
	var bn, bo, ax, eh, bp, bq, br, ei, ej, ek, el, ay, az, aA, aB, em int32
	var en, eo, ep, aC, bs, aD, bt, eq, aa, er, ab, es, et, bu, eu, ev int32
	var ew, ex, bv, ey, bw, ez, bx, by, eA, eB, i, eC, k, l, n, o int32
	var p, q, r, s, eD, eE, eF, eG, eH, eI, t, eJ, eK, eL int32
	_ = en
	u = 0
	bz = m.G1
	if bz == 2 {
		goto h
	}
	d = l0
	f = l1
	c = l2
	aE = u
	aF = u
	aG = u
	aH = u
	v = u
i:
	bM = m.G1
	if bM == 2 {
		goto j
	}
	h = u
k:
	bT = m.G1
	if bT == 0 {
		goto l
	}
	w = aE
	e = aF
	D = aG
	x = aH
m:
	bX = m.G1
	aK = 0
	if base.B2i32(bX == aK)|base.B2i32(h == aK) != 0 {
		goto n
	}
	y = D
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
s:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	F = w
	G = y
	H = x
y:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	af = F
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	aU = G
C:
	aV = af
	g = aU
	ag = H
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	I = aV
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	z = I
	J = ag
	A = v
H:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	B = J
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	K = d
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	dk = m.G1
	if dk == 0 {
		goto O
	}
	aj = K
P:
	dl = m.G1
	if dl == 0 {
		goto Q
	}
	N = z
	O = B
	P = A
R:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	a3 = N
T:
	Q = aj
	ak = a3
	R = O
	S = P
e:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	al = Q
	T = ak
V:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	as = al
	at = f
	au = T
X:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	ee = m.G1
	if ee == 0 {
		goto aa
	}
	aw = as
	bk = at
	bl = au
ab:
	ef = m.G1
	if ef != 0 {
		goto ac
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aw+328)))
	bm = eg
ad:
	bn = bk
	bo = bl
	ax = bm
ae:
	eh = m.G1
	if eh == 0 {
		goto af
	}
	ay = ax
	az = bn
	aA = c
	aB = bo
ag:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	ep = m.G1
	if ep == 0 {
		goto aj
	}
ak:
	i = g
a:
	eC = m.G1
	if eC == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = bE
	f = bL
	c = bF
	aE = bG
	aF = bH
	aG = bI
	aH = bJ
	v = bK
	goto i
b:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = s
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 32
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
	h = bS
	goto k
l:
	bU = m.G0
	aI = bU - 32
	m.G0 = aI
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = c + 8
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	w = aJ
	e = aI
	D = bW
	x = bV
	goto m
n:
	m.StepsLeft = b - 1
	bY = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		k = d
		l = f
		n = c
		o = w
		p = D
		q = x
		r = v
		s = 0
		goto b
	}
	y = bY
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	goto q
r:
	switch y {
	case 0:
		aV = w
		g = y
		ag = x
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
	ac = 2
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = ad & 31
	if aL == 0 {
		i = ac
		goto a
	}
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	if aL != 26 {
		goto c
	}
	if ad&127002 != 53274 {
		*(*int32)(unsafe.Add(a, uint32(d))) = ad & -131078
		i = ac
		goto a
	}
c:
	aM = d + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b2 & 1677197312
	i = ac
	goto a
t:
	b4 = m.G1
	if b4 == 2 {
		goto an
	}
	ae = 25286877
	E = e
ao:
	cb = m.G1
	if cb == 2 {
		goto ap
	}
	aO = 0
aq:
	ci = m.G1
	if ci == 0 {
		goto ar
	}
as:
	ck = m.G1
	aQ = 0
	if base.B2i32(ck == aQ)|base.B2i32(aO == aQ) != 0 {
		goto at
	}
au:
	cm = m.G1
	if cm == 0 {
		goto av
	}
aw:
	aS = 1
	cw = m.G1
	if cw == aS {
		k = d
		l = f
		n = c
		o = w
		p = y
		q = x
		r = v
		s = aS
		goto b
	}
	goto u
an:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ae = b9
	E = ca
	goto ao
ax:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ae
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = E
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	goto aw
ap:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aO = ch
	goto aq
ar:
	cj = m.G0
	aP = cj - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = E
	goto as
at:
	m.StepsLeft = b - 1
	Fn5064(m, ae, E)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ax
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	F = cA
	G = e + 20
	H = cz
	goto y
z:
	m.StepsLeft = b - 1
	cC = m.T0[H].(func(*base.Module, int32, int32) int32)(m, G, F)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		k = d
		l = f
		n = c
		o = F
		p = G
		q = H
		r = v
		s = 2
		goto b
	}
	af = cC
	goto A
B:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cF != d {
		goto ay
	}
	aT = af
az:
	aU = aT
	goto C
ay:
	aT = 2
	goto az
E:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	I = cH
	goto F
G:
	if I != 0 {
		Q = d
		ak = I
		R = ag
		S = v
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = c + 8
	cK = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = aW
	J = cK
	A = cJ
	goto H
I:
	m.StepsLeft = b - 1
	cM = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		k = d
		l = f
		n = c
		o = z
		p = g
		q = J
		r = A
		s = 3
		goto b
	}
	B = cM
	goto J
K:
	switch B {
	case 0:
		Q = d
		ak = z
		R = B
		S = A
		goto e
	default:
	case 2:
		goto aA
	case 4:
		aj = d
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	K = e + 16
	goto L
aA:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah&31 != 26 {
		goto d
	}
	if ah&127002 != 53274 {
		*(*int32)(unsafe.Add(a, uint32(d))) = ah & -131078
		i = 2
		goto a
	}
d:
	aX = d + 8
	cP = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cP & 1677197312
	i = 2
	goto a
M:
	cR = m.G1
	if cR == 2 {
		goto aB
	}
	ai = 25286877
	L = K
aC:
	cY = m.G1
	if cY == 2 {
		goto aD
	}
	aZ = 0
aE:
	c5 = m.G1
	if c5 == 0 {
		goto aF
	}
aG:
	c7 = m.G1
	a1 = 0
	if base.B2i32(c7 == a1)|base.B2i32(aZ == a1) != 0 {
		goto aH
	}
aI:
	c9 = m.G1
	if c9 == 0 {
		goto aJ
	}
aK:
	dj = m.G1
	if dj == 1 {
		k = K
		l = f
		n = c
		o = z
		p = g
		q = B
		r = A
		s = 4
		goto b
	}
	goto N
aB:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aY)))
	cX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ai = cW
	L = cX
	goto aC
aL:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = L
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto aK
aD:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aZ = c4
	goto aE
aF:
	c6 = m.G0
	a0 = c6 - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = L
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5064(m, ai, L)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aL
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	N = dn
	O = e + 24
	P = dm
	goto R
S:
	m.StepsLeft = b - 1
	dp = m.T0[P].(func(*base.Module, int32, int32) int32)(m, O, N)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		k = aj
		l = f
		n = c
		o = N
		p = g
		q = O
		r = P
		s = 5
		goto b
	}
	a3 = dp
	goto T
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	al = base.B2i32(a4 == Q)
	T = a4
	goto V
W:
	if al == 0 {
		goto aM
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f == dz {
		i = g
		goto a
	}
	ao = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a8 == ao {
		goto aN
	}
	Y = a8
	aq = T
aO:
	if Y != 0 {
		goto aP
	}
aQ:
	C = Y
	ar = aq
f:
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if dD == 1 {
		goto aR
	}
aS:
	if C == 0 {
		goto aT
	}
	bc = C + 328
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dJ
aV:
	bn = C
	bo = ar
	ax = bd
	goto ae
aW:
	as = V
	at = W
	au = am
	goto X
aM:
	U = *(*int32)(unsafe.Add(a, uint32(c+24)))
	dt = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if U != dt {
		goto aX
	}
	am = c + 20
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if U != 0 {
		goto aY
	}
	V = 64
aZ:
	m.StepsLeft = b - 1
	W = Fn12695(m, dv, V<<3)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c+28))) = V
	*(*int32)(unsafe.Add(a, uint32(am))) = W
	dw = *(*int32)(unsafe.Add(a, uint32(c+24)))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	an = dw
	a5 = W
	a6 = dx
a0:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = an + 1
	a7 = a5 + an<<3
	dy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	i = g
	goto a
aX:
	du = *(*int32)(unsafe.Add(a, uint32(c+20)))
	an = U
	a5 = du
	a6 = T
	goto a0
aY:
	V = U << 1
	goto aZ
aN:
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	dA = base.B2i32(X == 0)
	if X == 0 {
		C = ao
		ar = dA
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(X+28)))
	a9 = base.B2i32(ap == 0)
	if ap == 0 {
		C = ao
		ar = a9
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	Y = dB
	aq = a9
	goto aO
aP:
	ba = *(*int32)(unsafe.Add(a, _consts[49]))
	dC = base.B2i32(ba == 0)
	if ba == 0 {
		aw = Y
		bk = dC
		bl = aq
		goto ab
	}
	goto aQ
aR:
	dE = *(*int32)(unsafe.Add(a, _consts[28]))
	bb = dE + 616
	dF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dF != 0 {
		bc = bb
		goto aU
	}
	goto aS
aT:
	dG = *(*int32)(unsafe.Add(a, _consts[28]))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+32)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+328)))
	bd = dI
	goto aV
Y:
	be = 0
	dL = m.G1
	if dL == 2 {
		goto a1
	}
	av = 25167576
	Z = be
a2:
	dS = m.G1
	if dS == 2 {
		goto a3
	}
	bg = be
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
a6:
	d1 = m.G1
	bi = 0
	if base.B2i32(d1 == bi)|base.B2i32(bg == bi) != 0 {
		goto a7
	}
a8:
	d3 = m.G1
	if d3 == 0 {
		goto a9
	}
ba:
	ed = m.G1
	if ed == 1 {
		k = as
		l = at
		n = c
		o = au
		p = g
		q = R
		r = S
		s = 6
		goto b
	}
	goto Z
a1:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	dR = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	av = dQ
	Z = dR
	goto a2
bb:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = av
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = Z
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	goto ba
a3:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bg = dY
	goto a4
a5:
	d0 = m.G0
	bh = d0 - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = Z
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5064(m, av, Z)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto bb
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bm = aw
	goto ad
af:
	bp = 16
	bq = ax + bp
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	ei = br | 8
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(c+bp)))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+24))
	el = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ay = br
	az = ej
	aA = el
	aB = ek
	goto ag
ah:
	m.StepsLeft = b - 1
	en = Fn9386(m, az, aA, aB)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		k = ay
		l = az
		n = aA
		o = aB
		p = g
		q = R
		r = S
		s = 7
		goto b
	}
	goto ai
aj:
	if ay&8 != 0 {
		i = g
		goto a
	}
	aC = 0
	bs = *(*int32)(unsafe.Add(a, _consts[29]))
	if bs == aC {
		goto bc
	}
	aa = bs
bd:
	if aa != 0 {
		goto be
	}
bf:
	ab = aa
g:
	es = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if es == 1 {
		goto bg
	}
bh:
	if ab == 0 {
		goto bi
	}
	bv = ab + 328
bj:
	ey = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = ey
bk:
	bx = bw
bl:
	by = bx + 16
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	eB = eA & 65527
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(eB)
	goto ak
bm:
	ez = *(*int32)(unsafe.Add(a, uint32(aa+328)))
	bx = ez
	goto bl
bc:
	aD = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aD
	if aD == 0 {
		ab = aC
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if bt == 0 {
		ab = aC
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	aa = eq
	goto bd
be:
	er = *(*int32)(unsafe.Add(a, _consts[49]))
	if er == 0 {
		goto bm
	}
	goto bf
bg:
	et = *(*int32)(unsafe.Add(a, _consts[28]))
	bu = et + 616
	eu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if eu != 0 {
		bv = bu
		goto bj
	}
	goto bh
bi:
	ev = *(*int32)(unsafe.Add(a, _consts[28]))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+32)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+328)))
	bw = ex
	goto bk
al:
	m.G0 = e + 32
	m.StepsLeft = b
	return i
}
func Fn5960(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cG, cH, cI, cJ, cK, f, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, U, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, cY, cZ, c0, c1, c2, c3, c4, n, c5, c6, bn, bo, ay, V, c int32
	var j, c7, bp, bq, br, W, d, bs, bt, az, l, aA, bu, h, X, aB int32
	var c8, bv, bw, x, Y, i, c9, aC, bx, Z, o, p, by, aD, da, bz int32
	var db, dc, dd, aa, de, aE, bA, bB, aF, aG, bC, df, aH, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, y, z, bM, ab, bN, bO, dg, bP, aI, q int32
	var A, dh, di, bQ, bR, dj, aJ, dk, bS, dl, dm, bT, B, dn, bU, bV int32
	var bW, aK, bX, bY, bZ, do, dp, b0, r, b1, k, s, t, u, dq, ac int32
	var dr, v, ds, ad, ae, aL, C, b2, aM, aN, aO, af, b3, dt, b4, D int32
	var ag, du, dv, b5, dw, aP, dx, aQ, b6, b7, E, aR, aS, ah, dy, b8 int32
	var ai, aj, dz, dA, dB, b9, dC, ca, cb, cc, cd, ce, w, F, ak, cf int32
	var cg, aT, aU, dD, ch, al, G, dE, dF, dG, am, an, ao, dH, dI, aV int32
	var aW, aX, dJ, ci, cj, aY, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, dK, aZ, cv, cw, dL, dM, a0, cx, dN, ap, aq, ar, a1, as, at int32
	var au, av, dO, dP, aw, dQ, dR, dS, a2, a3, a4, ax, a5, a6, a7, a8 int32
	var dT, dU, H, I, J, K, L, N, O, P, Q, R, S, dV, dW, dX int32
	var dY, dZ, d0, g, d1, d2, d3 int32
	var a9, cy, T, cz, cA, ba, cB, cC, cD, cE, cF, d4, d5, d6, d7, d8 int64
	e = 0
	cG = m.G1
	if cG == 2 {
		goto h
	}
	U = l0
	bb = e
	bc = e
	bd = e
	be = e
	bf = e
	bg = e
	bh = e
	bi = e
	bj = e
	bk = e
	bl = e
	bm = e
i:
	cY = m.G1
	if cY == 2 {
		goto j
	}
	n = e
k:
	c5 = m.G1
	if c5 == 0 {
		goto l
	}
	ay = bd
	V = be
	c = bf
	j = bh
m:
	c7 = m.G1
	if c7 == 0 {
		goto n
	}
	bq = ay
	br = bj
	W = bm
o:
	d = U
	bs = bb
	bt = bc
	az = bq
	l = V
	aA = bg
	bu = bi
	h = br
	X = bk
	aB = bl
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = m.G1
	if c8 == 0 {
		goto q
	}
	x = bs
	Y = bt
	i = bu
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	bG = x
	bH = Y
	bI = az
	bJ = aA
	bK = X
	bL = aB
t:
	y = bG
	z = bH
	bM = bI
	ab = bJ
	bN = bK
	bO = bL
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aI = bM
	q = bN
	A = bO
w:
	dh = m.G1
	if dh == 0 {
		goto x
	}
	aJ = aI
y:
	dk = m.G1
	bS = 0
	if base.B2i32(dk == bS)|base.B2i32(n == bS) != 0 {
		goto z
	}
	bT = aJ
A:
	B = bT
d:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	bX = y
	bY = z
	bZ = ab
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	b0 = B
E:
	r = bX
	b1 = bY
	k = b0
	s = bZ
	t = q
	u = A
F:
	dq = m.G1
	if dq == 0 {
		goto G
	}
	ac = b1
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	v = ac
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	D = k
	ag = l
L:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
	aP = ag
N:
	dx = m.G1
	if dx == 0 {
		cn = r
		co = v
		cp = D
		cq = aP
		cr = s
		cs = i
		ct = h
		cu = u
		goto O
	}
	aQ = r
	b6 = v
	b7 = D
	E = aP
	aR = s
	aS = i
	ah = u
P:
	dy = m.G1
	if dy == 0 {
		goto Q
	}
	ai = b6
	aj = b7
R:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	b9 = aj
T:
	dC = m.G1
	if dC == 0 {
		goto U
	}
	cb = aQ
	cc = ai
	cd = b9
	ce = E
V:
	w = cb
	F = cc
	ak = cd
	cf = ce
	cg = aR
	aT = aS
	aU = h
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = m.G1
	if dD == 0 {
		goto X
	}
	al = cf
	G = cg
Y:
	dE = m.G1
	if dE == 0 {
		goto Z
	}
	am = al
	an = aT
	ao = aU
aa:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
ac:
	aV = am
	aW = an
	aX = ao
ad:
	dJ = m.G1
	if dJ == 0 {
		goto ae
	}
	ck = w
	cl = F
	cm = ak
af:
	cn = ck
	co = cl
	cp = cm
	cq = aV
	cr = G
	cs = aW
	ct = aX
	cu = ah
O:
	dK = m.G1
	if dK == 0 {
		goto ag
	}
	ap = cn
	aq = co
	ar = cp
	a1 = cq
	as = cr
	at = cs
	au = ct
	av = cu
e:
	dO = m.G1
	if dO == 0 {
		goto ah
	}
	aw = d
ai:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(n == 4) != 0 {
		goto aj
	}
ak:
	dS = m.G1
	if dS == 0 {
		goto al
	}
	a2 = aw
	a3 = ap
	a4 = aq
	ax = ar
	a5 = as
	a6 = at
	a7 = au
	a8 = av
f:
	dT = m.G1
	if dT == 0 {
		goto am
	}
c:
	dU = m.G1
	if dU == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 52
	cK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = cL
	bb = cX
	bc = cM
	bd = cW
	be = cN
	bf = cO
	bg = cP
	bh = cQ
	bi = cR
	bj = cS
	bk = cT
	bl = cU
	bm = cV
	goto i
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = S
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = W
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 52
	m.StepsLeft = b
	return 0
j:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	n = c4
	goto k
l:
	c6 = m.G0
	bn = c6 + -64
	m.G0 = bn
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	ay = bo & 32768
	V = bo
	c = bn
	j = U + 16
	goto m
n:
	if ay != 0 {
		goto c
	}
	if V&16777216 != 0 {
		goto ao
	}
	bp = 27749744
ap:
	bq = V
	br = j + 4
	W = bp
	goto o
ao:
	bp = 27749632
	goto ap
q:
	bv = int32(uint32(l) >> 20)
	bw = bv & 15
	x = bv
	Y = base.B2i32(bw == 0)
	i = bw
	goto r
s:
	if Y != 0 {
		r = x
		b1 = Y
		k = az
		s = aA
		t = X
		u = aB
		goto F
	}
	aC = x & 3
	bx = 0
	if 4 <= uint32(i) {
		goto aq
	}
	aE = bx
	bA = X
ar:
	bB = c + 16
	aF = h + aE<<3
	aG = bB + aE<<2
	bC = aC
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = df
	aH = bC - 1
	if aH != 0 {
		aF = aF + 8
		aG = aG + 4
		bC = aH
		goto as
	}
	bD = aH
	bE = bA
	bF = bB
at:
	bG = c + 16
	bH = c + 48
	bI = bD
	bJ = i
	bK = bE
	bL = bF
	goto t
aq:
	Z = x & 12
	o = c + 16
	p = j
	by = bx
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 4
	da = *(*int32)(unsafe.Add(a, uint32(p+aD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	bz = 12
	db = *(*int32)(unsafe.Add(a, uint32(p+bz)))
	*(*int32)(unsafe.Add(a, uint32(o+aD))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(p+20)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(p+28)))
	*(*int32)(unsafe.Add(a, uint32(o+bz))) = dd
	aa = by + aD
	de = base.B2i32(Z != aa)
	if Z != aa {
		o = o + 16
		p = p + 32
		by = aa
		goto au
	}
	if aC == 0 {
		bD = aC
		bE = Z
		bF = de
		goto at
	}
	aE = aa
	bA = Z
	goto ar
v:
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	aI = 0
	q = bP
	A = base.B2i32(bP == 10)
	goto w
x:
	if A != 0 {
		B = aI
		goto d
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bQ = 0
	bR = base.B2i32(di&1 == bQ)
	if bR != bQ {
		aJ = bR
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, _consts[50]))
	a9 = base.I64_extend_i32_u(dj+q) + 2198850233
	cy = 0
	T = 32
	cz = 772520036
	cA = int64(uint64(a9) >> (uint(T) % 64))
	ba = 4294967295
	cB = 3924458997
	cC = a9 & ba
	cD = cB * cC
	cE = int64(uint64(cD)>>(uint(T)%64)) + cB*cA
	cF = cC*cz + cE&ba
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9*cy + cy + cz*cA + int64(uint64(cE)>>(uint(T)%64)) + int64(uint64(cF)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = cD&ba | cF<<(uint(T)%64)
	d4 = *(*int64)(unsafe.Add(a, uint32(c)))
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	B = base.I32_wrap_i64(d4 ^ d5)
	goto d
z:
	m.StepsLeft = b - 1
	dl = Fn5934(m, q, 2883)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		H = d
		I = y
		J = z
		K = aJ
		L = l
		N = ab
		O = i
		P = h
		Q = q
		R = A
		S = 0
		goto a
	}
	bT = dl
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	bU = 4
	bV = z + bU
	bW = y + bU
	aK = ab - 1
	if aK != 0 {
		y = bW
		z = bV
		bM = B
		ab = aK
		bN = q
		bO = A
		goto u
	}
	bX = bW
	bY = bV
	bZ = aK
	goto C
D:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = dp
	goto E
G:
	if k&32768 != 0 {
		goto c
	}
	ac = base.B2i32(i != int32(uint32(k)>>20)&15)
	goto H
I:
	if ac != 0 {
		a2 = d
		a3 = r
		a4 = ac
		ax = k
		a5 = s
		a6 = i
		a7 = h
		a8 = u
		goto f
	}
	v = base.B2i32(i == 0)
	goto J
K:
	if v == 0 {
		goto av
	}
	dt = base.B2i32(33554431 < uint32(k))
	if 33554431 < uint32(k) {
		ap = r
		aq = v
		ar = dt
		a1 = l
		as = s
		at = i
		au = h
		av = u
		goto e
	}
	b4 = 16
	D = c + b4
	ag = int32(uint32(l)>>(uint(b4)%32)) & 15
	goto L
av:
	ad = c + 16
	ae = h
	aL = i
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	aM = base.B2i32(C != b2)
	if C != b2 {
		a2 = d
		a3 = ad
		a4 = ae
		ax = k
		a5 = aM
		a6 = aL
		a7 = h
		a8 = C
		goto f
	}
	aN = ae + 8
	aO = ad + 4
	af = aL - 1
	if af != 0 {
		ad = aO
		ae = aN
		aL = af
		goto aw
	}
	b3 = base.B2i32(uint32(k) <= 33554431)
	if uint32(k) <= 33554431 {
		aQ = aO
		b6 = aN
		b7 = b3
		E = l
		aR = aM
		aS = af
		ah = C
		goto P
	}
	ap = aO
	aq = aN
	ar = b3
	a1 = l
	as = aM
	at = af
	au = h
	av = C
	goto e
M:
	m.StepsLeft = b - 1
	dv = Fn9367(m, D, W, ag)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	dw = m.G1
	if dw == b5 {
		H = d
		I = r
		J = v
		K = D
		L = ag
		N = s
		O = i
		P = h
		Q = t
		R = u
		S = b5
		goto a
	}
	aP = dv
	goto N
Q:
	b8 = 16
	ai = c + b8
	aj = int32(uint32(E)>>(uint(b8)%32)) & 15
	goto R
S:
	m.StepsLeft = b - 1
	dA = Fn9367(m, ai, W, aj)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		H = d
		I = aQ
		J = ai
		K = aj
		L = E
		N = aR
		O = aS
		P = h
		Q = t
		R = ah
		S = 2
		goto a
	}
	b9 = dA
	goto T
U:
	ca = int32(uint32(E) >> 20)
	cb = j + 8
	cc = c + 48
	cd = ca & 15
	ce = ca
	goto V
X:
	ch = *(*int32)(unsafe.Add(a, uint32(w-4)))
	al = base.B2i32(ch == 10)
	G = ch
	goto Y
Z:
	if al != 0 {
		aV = al
		aW = aT
		aX = aU
		goto ad
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	dG = *(*int32)(unsafe.Add(a, uint32(F)))
	am = dG
	an = c + 16
	ao = dF
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn9391(m, an, G, ao, am)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		H = d
		I = w
		J = F
		K = ak
		L = am
		N = G
		O = an
		P = ao
		Q = t
		R = ah
		S = 3
		goto a
	}
	goto ac
ae:
	ci = w + 8
	cj = F + 4
	aY = ak - 1
	if aY != 0 {
		w = ci
		F = cj
		ak = aY
		cf = aV
		cg = G
		aT = aW
		aU = aX
		goto W
	}
	ck = ci
	cl = cj
	cm = aY
	goto af
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ & -16711681
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	if aZ&31 != 26 {
		goto b
	}
	if aZ&61466 == 53274 {
		goto b
	}
	a0 = 12
g:
	cx = a0 - 16
	if cx != 0 {
		goto ax
	}
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dN | 32768
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = d8
	goto c
b:
	cv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cw = 66584576
	if cv&cw == cw {
		dL = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
		dM = int32(*(*uint16)(unsafe.Add(a, uint32(dL+16))))
		a0 = dM
		goto g
	}
	a0 = int32(uint32(cv)>>17)&508 + 12
	goto g
ax:
	base.MemoryFill(m, j, int32(0), cx)
	goto ay
ah:
	dP = *(*int32)(unsafe.Add(a, _consts[51]))
	aw = dP
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, aw, 25231330, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		H = aw
		I = ap
		J = aq
		K = ar
		L = a1
		N = as
		O = at
		P = au
		Q = t
		R = av
		S = 4
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	d = a2
	bs = a3
	bt = a4
	az = ax
	l = ax
	aA = a5
	bu = a6
	h = a7
	X = t
	aB = a8
	goto p
an:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
}
func Fn6085(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d3, d4, d5, d6, d7, s, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, W, C, I, bZ, J, a7, t, b0, X, u, ei, ej, ek, el, em int32
	var en, eo, e, ep, eq, a8, b1, er, a9, b2, es, et, ag, v, eu, ev int32
	var ba, b3, ew, b4, ex, ey, ah, b5, b6, b7, ez, b8, b9, bb, ai, eA int32
	var ca, aj, eB, eC, eD, eE, eF, K, eG, eH, eI, eJ, eK, eL, ak, bc int32
	var bd, be, bf, cb, eM, eN, eO, eP, eQ, eR, eS, cc, eT, eU, bg, eV int32
	var cd, eW, eX, ce, eY, eZ, e0, e1, e2, e3, e4, L, e5, e6, e7, cf int32
	var e8, bh, e9, d, al, bi, fa, N, fb, fc, fd, fe, ff, Y, fg, fh int32
	var fi, fj, fk, cg, ch, ci, bj, am, fl, fm, fn, fo, fp, fq, fr, an int32
	var fs, ft, cj, fu, fv, Z, ao, ap, fw, ck, fx, cl, fy, fz, bk, fA int32
	var aq, fB, cm, ar, fC, fD, cn, fE, aa, fF, co, cp, bl, bm, fG, fH int32
	var fI, cq, fJ, cr, fK, bn, bo, bp, bq, fL, fM, fN, fO, fP, fQ, ab int32
	var fR, fS, fT, cs, ct, fU, c, fV, br, fW, fX, fY, fZ, f0, cu, f1 int32
	var f2, bs, cv, f3, bt, f4, f5, f6, f7, f8, f9, ga, gb, cw, gc, gd int32
	var bu, ge, cx, gf, gg, bv, gh, gi, gj, gk, gl, gm, cy, gn, gp, gq int32
	var cz, gr, D, gs, gt, as, gu, at, gv, ac, gw, gx, gy, gz, gA, au int32
	var gB, gC, gD, gE, av, cA, cB, cC, gF, gG, gH, gI, gJ, gK, gL, cD int32
	var gM, gN, bw, cE, cF, cG, cH, cI, gO, aw, gP, cJ, ax, cK, ay, gQ int32
	var cL, gR, cM, cN, cO, cP, cQ, gS, bx, by, gT, cR, bz, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, az, g2, g3, g4, g5, cS, g6, cT, cU, bA, aA int32
	var aB, g7, cV, cW, x, cX, A, g8, cY, cZ, g9, bB, aC, E, ha, aD int32
	var hb, bC, hc, hd, he, hf, hg, aE, hh, hi, hj, hk, aF, bD, c0, c1 int32
	var hl, hm, hn, ho, hp, hq, hr, c2, hs, ht, hu, bE, bF, hv, c3, hw int32
	var hx, c4, hy, hz, hA, hB, hC, hD, hE, aG, hF, hG, hH, c5, hI, aH int32
	var hJ, hK, hL, aI, hM, aJ, hN, aK, hO, hP, hQ, hR, hS, aL, hT, hU int32
	var hV, hW, aM, bG, bH, bI, hX, hY, hZ, h0, h1, h2, h3, bJ, h4, h5 int32
	var aN, h6, c6, c7, h7, h8, ad, h9, ia, ib, ic, bK, bL, bM, id, ie int32
	var c8, ig, c9, ih, da, db, dc, dd, de, ii, ij, ik, il, im, in, aO int32
	var io, ip, iq, df, ir, aP, is, it, iu, dg, bN, bO, iv, bP, dh, di int32
	var dj, dk, dl, dm, dn, iw, do, ix, B, iy, dp, iz, iA, bQ, iB, dq int32
	var iC, dr, f, ds, y, z, dt, O, du, P, iD, dv, bR, Q, iE, dw int32
	var iF, iG, dx, dy, dz, aQ, aR, iH, iI, iJ, bS, iK, aS, iL, dA, dB int32
	var aT, dC, F, aU, dD, iM, aV, iN, iO, iP, dE, dF, dG, bT, aW, aX int32
	var iQ, iR, iS, bU, iT, dH, dI, dJ, dK, dL, iU, dM, dN, ae, dO, G int32
	var R, dP, iV, dQ, iW, iX, dR, dS, iY, iZ, aY, S, i0, dT, i1, i2 int32
	var i3, i4, i5, dU, i6, i7, aZ, dV, i8, i9, ja, jb, jc, jd, je, dW int32
	var jf, jg, a0, a1, jh, dX, ji, jj, dY, jk, jl, jm, jn, jo, jp, jq int32
	var dZ, jr, js, jt, d0, ju, a2, jv, jw, jx, bV, jy, af, a3, H, a4 int32
	var T, jz, jA, a5, jB, jC, jD, U, jE, jF, jG, d1, a6, jH, bW, bX int32
	var jI, jJ, bY, jK, d2, jL, V, jM, g, h, i, j, k, l, n, o int32
	var p, q, jN, jO, jP, jQ, jR, jS, w, jT, jU, jV int32
	var jW int64
	r = 0
	d3 = m.G1
	if d3 == 2 {
		goto s
	}
	W = l0
	C = r
	I = r
	bZ = r
	J = r
	a7 = r
	t = r
	b0 = r
	X = r
	u = r
t:
	ei = m.G1
	if ei == 2 {
		goto u
	}
	e = r
v:
	ep = m.G1
	if ep == 0 {
		goto w
	}
	ag = bZ
	v = b0
x:
	eu = m.G1
	if eu == 0 {
		goto y
	}
	bb = ag
	ai = a7
z:
	eA = m.G1
	ca = 0
	if base.B2i32(eA == ca)|base.B2i32(e == ca) != 0 {
		goto A
	}
	bh = W
B:
	e9 = m.G1
	if e9 == 0 {
		V = bh
		goto b
	}
	d = bh
	al = bb
	bi = ai
C:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	c = bi
E:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	D = X
G:
	gs = m.G1
	if gs == 0 {
		goto H
	}
	as = al
I:
	gu = m.G1
	if gu == 0 {
		goto J
	}
	at = as
K:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	cS = at
N:
	g6 = m.G1
	if g6 == 0 {
		goto O
	}
	bA = I
	aA = cS
	aB = J
P:
	g7 = m.G1
	if g7 == 0 {
		goto Q
	}
	cV = aB
R:
	cW = C
	x = bA
	cX = aA
	A = cV
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = m.G1
	if g8 == 0 {
		goto T
	}
	aC = cW
	E = cX
U:
	ha = m.G1
	if ha == 0 {
		goto V
	}
	aD = aC
W:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	aH = aD
Y:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	aI = aH
aa:
	hM = m.G1
	if hM != 0 {
		goto ab
	}
	aJ = E + 1
ac:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
	aP = aJ
ae:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
	dg = aP
ag:
	bN = aI
	bO = dg
ah:
	iv = m.G1
	if iv == 0 {
		goto ai
	}
	di = x
	dj = A
aj:
	dk = bN
	dl = di
	dm = bO
	dn = dj
ak:
	iw = m.G1
	if iw == 0 {
		goto al
	}
	dr = dk
	f = dm
	ds = dn
	y = u
am:
	z = dr
	dt = dl
	O = ds
	du = t
	P = D
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = m.G1
	if iD == 0 {
		goto ao
	}
	bR = dt
	Q = du
ap:
	iE = m.G1
	if iE == 0 {
		goto aq
	}
	aQ = bR
	aR = Q
ar:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
	bS = z
at:
	iK = m.G1
	if iK != 0 {
		goto au
	}
	aS = base.B2i32(bS == 0)
av:
	iL = m.G1
	if iL == 0 {
		goto aw
	}
	dA = aQ
	dB = O
	aT = P
ax:
	dC = aS
	F = dA
	aU = dB
	dD = aR
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = m.G1
	if iM == 0 {
		goto az
	}
	bT = dC
	aW = aU
	aX = dD
aA:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	bU = bT
aC:
	iT = m.G1
	if iT == 0 {
		goto aD
	}
	dH = bU
	dI = F
	dJ = aW
	dK = aX
	dL = aT
aE:
	iU = m.G1
	if iU == 0 {
		goto aF
	}
	dM = dI
	dN = dJ
	ae = dL
aG:
	dO = dH
	G = dM
	R = dN
	dP = dK
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = m.G1
	if iV == 0 {
		goto aI
	}
	aY = dO
	S = dP
aJ:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(e == 10) != 0 {
		goto aK
	}
	a2 = aY
aL:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
	bV = a2
aN:
	jy = m.G1
	if jy == 0 {
		goto aO
	}
	af = bV
	a3 = G
	H = R
	a4 = S
	T = ae
d:
	jz = m.G1
	if jz == 0 {
		goto aP
	}
	a5 = a3
aQ:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(e == 12) != 0 {
		goto aR
	}
	U = a5
aS:
	jE = m.G1
	if jE == 0 {
		goto aT
	}
	a6 = a4
aU:
	jH = m.G1
	if jH == 0 {
		goto aV
	}
	bX = a6
aW:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(e == 13) != 0 {
		goto aX
	}
aY:
	bY = bX
e:
	jK = m.G1
	if jK == 0 {
		goto aZ
	}
	V = d
b:
	jM = m.G1
	if jM == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 40
	d7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(s)))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ef = *(*int32)(unsafe.Add(a, uint32(s)+32))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	W = d8
	C = eh
	I = d9
	bZ = ea
	J = eb
	a7 = ec
	t = ed
	b0 = ee
	X = ef
	u = eg
	goto t
a:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = q
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(jS)))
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
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 40
	m.StepsLeft = b
	return 0
u:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	e = eo
	goto v
w:
	eq = m.G0
	a8 = 16
	b1 = eq - a8
	m.G0 = b1
	er = m.G0
	a9 = er - a8
	m.G0 = a9
	m.StepsLeft = b - 1
	b2 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = b2
	es = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	m.StepsLeft = b - 1
	et = Fn10781(m, es)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + a8
	ag = base.B2i32(et != 0)
	v = b1
	goto x
y:
	if ag != 0 {
		d = W
		al = ag
		bi = a7
		goto C
	}
	ev = m.G0
	ba = ev - 16
	m.G0 = ba
	m.StepsLeft = b - 1
	b3 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b3
	ew = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	m.StepsLeft = b - 1
	b4 = Fn10805(m, ew)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto a1
	}
	ah = 0
a2:
	m.G0 = ba + 16
	b5 = 0
	b6 = base.B2i32(ah&1 == b5)
	if b6 == b5 {
		goto a3
	}
	m.StepsLeft = b - 1
	ez = Fn9954(m, ah)
	a = m.M
	b = m.StepsLeft
	b8 = b6
	b9 = ez
a4:
	bb = b8
	ai = b9
	goto z
a1:
	ex = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+32)))
	ah = ey
	goto a2
a3:
	b7 = ah << 8
	b8 = b7
	b9 = b7 | 14
	goto a4
A:
	aj = 0
	eB = m.G1
	if eB == 2 {
		goto a5
	}
	ak = W
	bc = ai
	bd = aj
	be = aj
	bf = 3041
	cb = aj
a6:
	eM = m.G1
	if eM == 2 {
		goto a7
	}
	cc = aj
a8:
	eT = m.G1
	if eT == 0 {
		goto a9
	}
	bg = cb
ba:
	eV = m.G1
	cd = 0
	if base.B2i32(eV == cd)|base.B2i32(cc == cd) != 0 {
		goto bb
	}
	ce = ak
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e8 = m.G1
	if e8 == 1 {
		g = W
		h = C
		i = I
		j = bb
		k = J
		l = ai
		n = t
		o = X
		p = u
		q = 0
		goto a
	}
	bh = cf
	goto B
a5:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 24
	eF = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	eH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ak = eG
	bc = eH
	bd = eI
	be = eJ
	bf = eK
	cb = eL
	goto a6
be:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bg
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
	cf = 0
	goto f
a7:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cc = eS
	goto a8
a9:
	m.StepsLeft = b - 1
	eU = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	bg = eU
	goto ba
bb:
	m.StepsLeft = b - 1
	eW = Fn4870(m, ak, bc, bd, be, bf, bg)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto be
	}
	ce = eW
	goto bc
bd:
	cf = ce
	goto f
D:
	N = 0
	fb = m.G1
	if fb == 2 {
		goto bf
	}
	cg = N
	ch = N
	ci = N
	bj = N
	am = N
bg:
	fl = m.G1
	if fl == 2 {
		goto bh
	}
	an = N
bi:
	fs = m.G1
	if fs == 0 {
		goto bj
	}
	Z = cg
	ao = ch
	ap = ci
bk:
	fw = m.G1
	if ao != 0 {
		goto bl
	}
	ck = 1
bm:
	if ck != 0 {
		goto bn
	}
	aq = Z
bo:
	fB = m.G1
	if fB == 0 {
		goto bp
	}
	ar = ao
bq:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(an == 1) != 0 {
		goto br
	}
	aa = aq
bs:
	fF = m.G1
	if fF == 0 {
		goto bt
	}
	bl = ar
	bm = am
bu:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(an == 2) != 0 {
		goto bv
	}
	cq = bj
bw:
	fJ = m.G1
	if fJ == 0 {
		goto bx
	}
by:
	cr = aa
bz:
	fK = m.G1
	if fK == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ct = 1
	fU = m.G1
	if fU == ct {
		g = d
		h = C
		i = I
		j = al
		k = J
		l = bi
		n = t
		o = X
		p = u
		q = ct
		goto a
	}
	c = cs
	goto E
bf:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 20
	ff = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(Y)))
	fh = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cg = fg
	ch = fk
	ci = fh
	bj = fj
	am = fi
	goto bg
c:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bq
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bj
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 20
	cs = 0
	goto g
bh:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	an = fr
	goto bi
bj:
	ft = m.G0
	cj = ft - 16
	m.G0 = cj
	fu = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	fv = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	Z = fu
	ao = base.B2i32(fv == 0)
	ap = cj
	goto bk
bl:
	ck = fw
	goto bm
bn:
	fx = m.G1
	cl = 0
	if base.B2i32(fx == cl)|base.B2i32(an == cl) != 0 {
		goto bB
	}
	bk = Z
bC:
	fA = m.G1
	if fA == 0 {
		cr = bk
		goto bz
	}
	aq = bk
	goto bo
bB:
	m.StepsLeft = b - 1
	fy = Fn5602(m, Z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bn = Z
		bo = ao
		bp = am
		bq = 0
		goto c
	}
	bk = fy
	goto bC
bp:
	m.StepsLeft = b - 1
	cm = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cm
	ar = cm
	goto bq
br:
	m.StepsLeft = b - 1
	fD = Fn5601(m, ar, aq, 7, 24)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fE = m.G1
	if fE == cn {
		bn = aq
		bo = ar
		bp = am
		bq = cn
		goto c
	}
	aa = fD
	goto bs
bt:
	co = aa + 20
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = aa + 12
	*(*int64)(unsafe.Add(a, uint32(cp))) = 0
	bl = co
	bm = cp
	goto bu
bv:
	m.StepsLeft = b - 1
	fH = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		bn = aa
		bo = bl
		bp = bm
		bq = 2
		goto c
	}
	cq = fH
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = cq
	goto by
bA:
	m.G0 = ap + 16
	cs = cr
	goto g
F:
	br = 0
	fW = m.G1
	if fW == 2 {
		goto bD
	}
	bs = br
	cv = br
bE:
	f3 = m.G1
	if f3 != 0 {
		goto bF
	}
	bt = 0
bG:
	f4 = m.G1
	f5 = m.G1
	if f5 == 2 {
		goto bH
	}
	cw = br
bI:
	if base.B2i32(f4 == 0)|base.B2i32(cw == 0) != 0 {
		goto bJ
	}
	bu = bs
bK:
	ge = m.G1
	if ge == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gr = m.G1
	if gr == 1 {
		g = d
		h = C
		i = I
		j = al
		k = J
		l = c
		n = t
		o = X
		p = u
		q = 2
		goto a
	}
	D = cz
	goto G
bD:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 8
	f0 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	bs = f2
	cv = f1
	goto bE
bM:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = bt
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bs
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 8
	cz = 0
	goto h
bF:
	bt = cv
	goto bG
bH:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cw = gb
	goto bI
bJ:
	m.StepsLeft = b - 1
	gc = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bM
	}
	bu = gc
	goto bK
bL:
	if bu < 0 {
		bv = bt
		goto i
	}
	cx = bu & 16777215
	gf = *(*int32)(unsafe.Add(a, _consts[53]))
	if gf <= cx {
		bv = 0
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cx<<4)+uint32(_consts[54])))
	bv = gg
i:
	cz = bv
	goto h
H:
	gt = *(*int32)(unsafe.Add(a, _consts[29]))
	as = gt
	goto I
J:
	if as != 0 {
		cS = as
		goto N
	}
	at = v + 12
	goto K
L:
	ac = 0
	gw = m.G1
	if gw == 2 {
		goto bN
	}
	av = at
	cA = ac
	cB = ac
	cC = ac
bO:
	gF = m.G1
	if gF == 2 {
		goto bP
	}
	cD = ac
bQ:
	gM = m.G1
	if gM == 0 {
		goto bR
	}
	cJ = ac
	ax = cA
	cK = cB
	ay = cC
bS:
	gQ = m.G1
	if gQ == 0 {
		goto bT
	}
	by = cK
bU:
	gT = m.G1
	cR = 0
	if base.B2i32(gT == cR)|base.B2i32(cD == cR) != 0 {
		goto bV
	}
j:
	gV = m.G1
	if gV == 0 {
		goto bW
	}
k:
	g5 = m.G1
	if g5 == 1 {
		g = d
		h = C
		i = I
		j = at
		k = J
		l = c
		n = t
		o = D
		p = u
		q = 3
		goto a
	}
	goto M
bN:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 16
	gA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(au)))
	gC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = gB
	cA = gE
	cB = gC
	cC = gD
	goto bO
bX:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = bz
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(az))) = av
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 16
	goto k
bP:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	cD = gL
	goto bQ
bR:
	gN = m.G0
	bw = gN - 16
	m.G0 = bw
	cE = *(*int32)(unsafe.Add(a, _consts[28]))
	cF = *(*int32)(unsafe.Add(a, _consts[29]))
	if cF != 0 {
		aw = cF
		goto l
	}
	m.StepsLeft = b - 1
	cG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = cG
	cH = 0
	cI = *(*int32)(unsafe.Add(a, uint32(cG+28)))
	if cI == cH {
		aw = cH
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	aw = gO
l:
	gP = *(*int32)(unsafe.Add(a, uint32(cE+44)))
	cJ = base.B2i32(aw != gP)
	ax = bw
	cK = aw
	ay = cE
	goto bS
bT:
	if cJ == 0 {
		goto bY
	}
	cN = *(*int32)(unsafe.Add(a, _consts[29]))
	if cN != 0 {
		bx = cN
		goto m
	}
	m.StepsLeft = b - 1
	cO = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cO
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(cO+28)))
	if cQ == cP {
		bx = cP
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	bx = gS
m:
	by = bx
	goto bU
bY:
	cL = ay + 48
	gR = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = gR + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	*(*int32)(unsafe.Add(a, uint32(av))) = cM
	goto j
bV:
	bz = 0
	m.StepsLeft = b - 1
	Fn11437(m, by, ay, bz, bz, av)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		goto bX
	}
	goto j
bW:
	m.G0 = ax + 16
	goto k
O:
	cT = *(*int32)(unsafe.Add(a, _consts[55]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bA = cU
	aA = base.B2i32(cU == 0)
	aB = cT
	goto P
Q:
	if aA != 0 {
		dk = C
		dl = bA
		dm = aA
		dn = aB
		goto ak
	}
	cV = aB + 4
	goto R
T:
	cY = 61
	m.StepsLeft = b - 1
	cZ = Fn12668(m, x, cY)
	a = m.M
	b = m.StepsLeft
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if g9 == cY {
		goto bZ
	}
	bB = 0
b0:
	aC = base.B2i32(bB == 0)
	E = bB
	goto U
bZ:
	bB = cZ
	goto b0
V:
	if aC != 0 {
		bN = aC
		bO = E
		goto ah
	}
	aD = E - x
	goto W
X:
	bC = 0
	hc = m.G1
	if hc == 2 {
		goto b1
	}
	aF = x
	bD = aD
	c0 = bC
	c1 = bC
b2:
	hl = m.G1
	if hl == 2 {
		goto b3
	}
	c2 = bC
b4:
	hs = m.G1
	if hs == 0 {
		goto b5
	}
	bE = c0
	bF = c1
b6:
	hv = m.G1
	c3 = 0
	if base.B2i32(hv == c3)|base.B2i32(c2 == c3) != 0 {
		goto b7
	}
	c4 = aF
b8:
	hy = m.G1
	if hy == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hI = m.G1
	if hI == 1 {
		g = d
		h = aD
		i = x
		j = E
		k = A
		l = c
		n = t
		o = D
		p = u
		q = 4
		goto a
	}
	aH = c5
	goto Y
b1:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 16
	hg = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aE)))
	hi = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = hh
	bD = hi
	c0 = hk
	c1 = hj
	goto b2
ca:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bE
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 16
	c5 = 0
	goto n
b3:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	c2 = hr
	goto b4
b5:
	ht = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	hu = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	bE = ht
	bF = hu
	goto b6
b7:
	m.StepsLeft = b - 1
	hw = Fn9473(m, bE, aF, bD, bF)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto ca
	}
	c4 = hw
	goto b8
b9:
	c5 = c4
	goto n
Z:
	m.StepsLeft = b - 1
	hK = Fn3984(m, c, aH)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		g = d
		h = aH
		i = x
		j = E
		k = A
		l = c
		n = t
		o = D
		p = u
		q = 5
		goto a
	}
	aI = hK
	goto aa
ab:
	aJ = E
	goto ac
ad:
	aK = 0
	hO = m.G1
	if hO == 2 {
		goto cb
	}
	aM = aJ
	bG = aK
	bH = aK
	bI = aK
cc:
	hX = m.G1
	if hX == 2 {
		goto cd
	}
	bJ = aK
ce:
	h4 = m.G1
	if h4 == 0 {
		goto cf
	}
	aN = aM
cg:
	h6 = m.G1
	c6 = 0
	if base.B2i32(h6 == c6)|base.B2i32(bJ == c6) != 0 {
		goto ch
	}
ci:
	h8 = m.G1
	if h8 == 0 {
		goto cj
	}
	ad = aN
ck:
	h9 = m.G1
	if h9 == 0 {
		goto cl
	}
	bK = bG
	bL = bH
	bM = bI
cm:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bJ == 1) != 0 {
		goto cn
	}
	c9 = ad
co:
	ih = m.G1
	if ih == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ir = m.G1
	if ir == 1 {
		g = d
		h = aI
		i = x
		j = aJ
		k = A
		l = c
		n = t
		o = D
		p = u
		q = 6
		goto a
	}
	aP = df
	goto ae
cb:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 16
	hS = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(aL)))
	hU = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = hT
	bG = hW
	bH = hU
	bI = hV
	goto cc
p:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = de
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = da
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = db
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 16
	df = 0
	goto o
cd:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	bJ = h3
	goto ce
cf:
	if aM != 0 {
		ad = aM
		goto ck
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[41]))
	aN = h5
	goto cg
ch:
	c7 = 0
	m.StepsLeft = b - 1
	Fn5036(m, aN, 25235067, c7)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		da = aN
		db = bG
		dc = bH
		dd = bI
		de = c7
		goto p
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	ia = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	ib = Fn12676(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ic = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	bK = ib
	bL = ic
	bM = ia
	goto cm
cn:
	m.StepsLeft = b - 1
	ie = Fn9473(m, bM, ad, bK, bL)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	ig = m.G1
	if ig == c8 {
		da = ad
		db = bK
		dc = bL
		dd = bM
		de = c8
		goto p
	}
	c9 = ie
	goto co
cp:
	df = c9
	goto o
af:
	m.StepsLeft = b - 1
	it = Fn3984(m, c, aP)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		g = d
		h = aI
		i = x
		j = aP
		k = A
		l = c
		n = t
		o = D
		p = u
		q = 7
		goto a
	}
	dg = it
	goto ag
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	dh = A + 4
	if bP != 0 {
		cW = bN
		x = bP
		cX = bO
		A = dh
		goto S
	}
	di = bP
	dj = dh
	goto aj
al:
	do = 0
	ix = *(*int32)(unsafe.Add(a, _consts[29]))
	if ix == do {
		goto cq
	}
cr:
	dr = 0
	f = c + 12
	ds = do
	y = c + 20
	goto am
cq:
	B = *(*int32)(unsafe.Add(a, _consts[28]))
	iy = *(*int32)(unsafe.Add(a, uint32(B+184)))
	dp = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if iy != dp {
		goto q
	}
	iz = *(*int32)(unsafe.Add(a, uint32(B+188)))
	iA = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if iz != iA {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10052(m, B, dp)
	a = m.M
	b = m.StepsLeft
q:
	bQ = B + 48
	iB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dq = iB - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dq
	*(*int32)(unsafe.Add(a, uint32(v+12))) = dq
	iC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if iC == 0 {
		goto cs
	}
ct:
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(B+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, B+40)
	a = m.M
	b = m.StepsLeft
	goto ct
ao:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = dv & 8192
	Q = dv
	goto ap
aq:
	if bR == 0 {
		goto cu
	}
	dx = base.B2i32(uint32(z) < uint32(int32(uint32(Q)>>15)&127))
	if uint32(z) < uint32(int32(uint32(Q)>>15)&127) {
		af = z
		a3 = f
		H = O
		a4 = dx
		T = P
		goto d
	}
	dy = f
	dz = dx
cv:
	aQ = dy
	aR = dz
	goto ar
cu:
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	iF = base.B2i32(dw <= z)
	if dw <= z {
		dy = iF
		dz = Q
		goto cv
	}
	iG = *(*int32)(unsafe.Add(a, uint32(y)))
	af = z
	a3 = iG
	H = O
	a4 = Q
	T = P
	goto d
as:
	m.StepsLeft = b - 1
	iI = Fn8064(m)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = d
		h = z
		i = aQ
		j = f
		k = O
		l = c
		n = aR
		o = P
		p = y
		q = 8
		goto a
	}
	bS = iI
	goto at
au:
	aS = bS
	goto av
aw:
	if aS != 0 {
		dH = aS
		dI = aQ
		dJ = O
		dK = aR
		dL = P
		goto aE
	}
	dA = 0
	dB = 4
	aT = c + 20
	goto ax
az:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&8192 == 0 {
		goto cw
	}
	iP = base.B2i32(int32(uint32(aV)>>15)&127 <= F)
	if int32(uint32(aV)>>15)&127 <= F {
		V = d
		goto b
	}
	dE = f
	dF = iP
cx:
	dG = dE + aU - 4
	jW = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(v))) = jW
	bT = dG
	aW = aU + 8
	aX = dF
	goto aA
cw:
	iN = *(*int32)(unsafe.Add(a, uint32(f)))
	if iN <= F {
		V = d
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aT)))
	dE = iO
	dF = aV
	goto cx
aB:
	m.StepsLeft = b - 1
	iR = Fn11035(m, 2, v)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		g = d
		h = bT
		i = F
		j = f
		k = aW
		l = c
		n = aX
		o = aT
		p = y
		q = 9
		goto a
	}
	bU = iR
	goto aC
aD:
	dC = bU
	F = F + 2
	aU = aW
	dD = aX
	goto ay
aF:
	dM = 0
	dN = 4
	ae = c + 20
	goto aG
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dQ&8192 == 0 {
		goto cy
	}
	if int32(uint32(dQ)>>15)&127 <= G {
		V = d
		goto b
	}
	dR = f
cz:
	dS = dR + R
	iY = *(*int32)(unsafe.Add(a, uint32(dS-4)))
	iZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	aY = iZ
	S = iY
	goto aJ
cy:
	iW = *(*int32)(unsafe.Add(a, uint32(f)))
	if iW <= G {
		V = d
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ae)))
	dR = iX
	goto cz
aK:
	dT = 0
	i1 = m.G1
	if i1 == 2 {
		goto cA
	}
	aZ = aY
	dV = dT
cB:
	i8 = m.G1
	if i8 == 2 {
		goto cC
	}
	dW = dT
cD:
	jf = m.G1
	if jf == 0 {
		goto cE
	}
	a1 = dV
cF:
	jh = m.G1
	dX = 0
	if base.B2i32(jh == dX)|base.B2i32(dW == dX) != 0 {
		goto cG
	}
	dY = aZ
cH:
	jk = m.G1
	if jk == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ju = m.G1
	if ju == 1 {
		g = d
		h = aY
		i = G
		j = f
		k = R
		l = c
		n = S
		o = ae
		p = y
		q = 10
		goto a
	}
	a2 = d0
	goto aL
cA:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 8
	i5 = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(dU)))
	i7 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	aZ = i6
	dV = i7
	goto cB
cJ:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = a1
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	d0 = 0
	goto r
cC:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dW = je
	goto cD
cE:
	jg = m.G0
	a0 = jg - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0))) = S
	a1 = a0
	goto cF
cG:
	m.StepsLeft = b - 1
	ji = Fn3966(m, 2, a1)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto cJ
	}
	dY = ji
	goto cH
cI:
	m.G0 = a1 + 16
	d0 = dY
	goto r
aM:
	m.StepsLeft = b - 1
	jw = Fn11033(m, a2)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		g = d
		h = a2
		i = G
		j = f
		k = R
		l = c
		n = S
		o = ae
		p = y
		q = 11
		goto a
	}
	bV = jw
	goto aN
aO:
	dO = bV
	G = G + 2
	R = R + 8
	dP = S
	goto aH
aP:
	jA = *(*int32)(unsafe.Add(a, uint32(a3+H)))
	a5 = jA
	goto aQ
aR:
	m.StepsLeft = b - 1
	jC = Fn6025(m, a5, T)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		g = d
		h = af
		i = a5
		j = f
		k = H
		l = c
		n = a4
		o = T
		p = y
		q = 12
		goto a
	}
	U = jC
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jF&32 != 0 {
		goto cK
	}
	jG = *(*int32)(unsafe.Add(a, uint32(y)))
	d1 = jG
cL:
	*(*int32)(unsafe.Add(a, uint32(d1+H))) = U
	a6 = base.B2i32(U == 0)
	goto aU
cK:
	d1 = f
	goto cL
aV:
	if a6 != 0 {
		bY = a6
		goto e
	}
	bW = U & 3
	if bW != 0 {
		bY = bW
		goto e
	}
	bX = bW
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5606(m, c, U)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		g = d
		h = af
		i = U
		j = f
		k = H
		l = c
		n = bX
		o = T
		p = y
		q = 13
		goto a
	}
	goto aY
aZ:
	d2 = v + 12
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d2
	jL = *(*int32)(unsafe.Add(a, uint32(d2)))
	z = af + 1
	dt = jL
	O = H + 4
	du = bY
	P = T
	goto an
a0:
	m.G0 = v + 16
	m.StepsLeft = b
	return V
}
func Fn6541(m *base.Module, l0 int32) int32 {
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
	cG = Fn6298(m, d)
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
	cO = Fn6298(m, d)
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
	cS = Fn6298(m, d)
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
	cZ = Fn6298(m, d)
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
	c5 = Fn6298(m, d)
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
	c9 = Fn6298(m, d)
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
	de = Fn6298(m, d)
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
	dl = Fn6298(m, d)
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
	dp = Fn6298(m, d)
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
	du = Fn6298(m, d)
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
	Fn6300(m, ai, g, d)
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
	Fn6300(m, ak, L, d)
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
	dH = *(*int32)(unsafe.Add(a, _consts[53]))
	if dH <= bL {
		a0 = 0
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bL<<4)+uint32(_consts[54])))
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
	d2 = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	a2 = Fn3994(m, d2, a1)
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
	Fn5066(m, 25183959, T)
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
	eC = *(*int32)(unsafe.Add(a, _consts[57]))
	am = eC
	goto bn
bo:
	if am != 0 {
		ao = am
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[58]))
	if !(0 <= a7) {
		a9 = a7
		an = 0
		goto bp
	}
	b1 = a7 & 16777215
	eE = *(*int32)(unsafe.Add(a, _consts[53]))
	if b1 < eE {
		goto bw
	}
	a8 = 0
bx:
	*(*int32)(unsafe.Add(a, _consts[57])) = a8
	bb = a8
	goto f
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(b1<<4)+uint32(_consts[54])))
	a8 = eF
	goto bx
bq:
	m.StepsLeft = b - 1
	eH = Fn4615(m)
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
	eK = *(*int32)(unsafe.Add(a, _consts[53]))
	if eK <= b3 {
		ao = 0
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b3<<4)+uint32(_consts[54])))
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
	fg = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	bd = Fn3994(m, fg, bc)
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
	Fn5066(m, 25183959, X)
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
	Fn6361(m, d, U, bg, 2)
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
func Fn6805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bq = Fn9954(m, T)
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
	Fn6781(m, d, B, c, ax, w)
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
	bw = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bw
	L = g - -64
	goto m
n:
	V = 1
	m.StepsLeft = b - 1
	by = Fn6736(m, d, q, r, 7, V, L)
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
	bC = Fn6733(m, d, q, r, 18, aC, aC)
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
	bG = Fn6736(m, d, q, r, 7, aE, N)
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
	bK = Fn6736(m, d, q, r, 37, aG, O)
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
	bR = Fn7023(m, P, w)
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
	Fn7024(m, d, u, I, G, c, w, aI)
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
	Fn6781(m, d, u, c, 0, w)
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
	bZ = Fn6800(m, d, q, r, U, 3, aJ, 9, aJ)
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
	b3 = Fn6733(m, d, q, r, 57, aK, aK)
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
	b8 = Fn6736(m, d, q, r, 59, aN, Q)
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
	cc = Fn6733(m, d, q, r, 57, aO, aO)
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
	ch = Fn6736(m, d, q, r, 38, aS, g)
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
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bU = Fn9954(m, ad)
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
	bY = Fn6737(m, T, 36)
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
	Fn6807(m, e, x, D, w, d, f)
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
	b8 = Fn6733(m, e, y, w, 18, aQ, aQ)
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
	cc = Fn6736(m, e, y, w, 15, aS, U)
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
	ch = Fn6733(m, e, y, w, 9, aV, aV)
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
	cm = Fn6736(m, e, y, w, 15, aZ, V)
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
	cw = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(cw) <= uint32(X) {
		at = L
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[60]))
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
	if cB&1 == 0 {
		goto at
	}
	ba = a9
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
	cC = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cC
	goto au
av:
	au = 0
	goto c
G:
	bb = 1
	m.StepsLeft = b - 1
	Fn7024(m, e, B, R, N, d, f, bb)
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
	Fn6781(m, e, B, d, 0, f)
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
	cL = Fn6733(m, e, y, w, 18, bd, bd)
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
	cQ = Fn6736(m, e, y, w, 16, bh, aa)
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
	cU = Fn6736(m, e, y, w, 38, bj, l)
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
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, co, cp, cq, cr, cs, r, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var d, Z, c, e, f, z, bh, bi, bj, cC, cD, cE, cF, cG, cH, cI int32
	var g, cJ, cK, bk, aE, cL, cM, cN, bl, cO, bm, G, aa, h, cP, bn int32
	var cQ, ab, aF, cR, bo, A, cS, cT, cU, cV, cW, s, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, H, ac, aG, I, bp, bq, br, bs, bt, c6, c7 int32
	var c8, c9, da, db, dc, ad, dd, de, aH, bu, df, aI, dg, bv, aJ, aK int32
	var ae, aL, aM, dh, bw, bx, di, dj, v, dk, dl, af, dm, dn, by, do int32
	var dp, dq, dr, ds, dt, du, aN, aO, aP, dv, dw, dx, dy, dz, dA, t int32
	var dB, dC, dD, dE, dF, ag, aQ, dG, aR, bz, dH, bA, J, aS, dI, bB int32
	var ah, ai, dJ, dK, bC, dL, aj, dM, bD, aT, bE, bF, bG, bH, bI, w int32
	var aU, F, x, dN, dO, bJ, dP, aV, K, L, dQ, dR, bK, bL, bM, aW int32
	var aX, dS, dT, dU, bN, bO, aY, y, dV, ak, dW, aZ, a0, dX, dY, a1 int32
	var dZ, d0, d1, al, am, d2, bP, d3, d4, N, d5, bQ, bR, bS, a2, d6 int32
	var d7, d8, an, a3, bT, ao, O, B, C, d9, ea, bU, eb, ec, P, ap int32
	var ed, a4, ee, ef, eg, eh, ei, a5, ej, ek, el, a6, bV, a7, em, en int32
	var eo, ep, eq, er, es, Q, et, eu, R, aq, a8, ev, bW, bX, ew, ex int32
	var S, ey, T, ez, a9, ba, eA, bY, eB, eC, D, eD, eE, eF, eG, eH int32
	var U, eI, eJ, eK, bZ, eL, ar, as, at, eM, eN, eO, eP, eQ, eR, bb int32
	var eS, eT, eU, b0, eV, au, eW, eX, eY, b1, bc, V, eZ, av, e0, e1 int32
	var e2, aw, ax, e3, b2, e4, e5, W, e6, bd, be, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, e7, cb, e8, cc, cd, ay, ce, az, cf, E, aA, e9, fa int32
	var cg, aB, fb, fc, fd, aC, X, fe, ch, ff, fg, fh, bf, fi, aD, fj int32
	var fk, fl, ci, cj, fm, bg, fn, ck, fo, cl, cm, fp, i, j, k, l int32
	var n, o, p, q, fq, fr, fs, ft, fu, fv, u, fw, fx, fy int32
	var cn int64
	Y = 0
	co = m.G1
	if co == 2 {
		goto p
	}
	d = l0
	Z = l1
	c = l2
	e = l3
	f = l4
	z = l5
	bh = Y
	bi = Y
	bj = Y
q:
	cC = m.G1
	if cC == 2 {
		goto r
	}
	g = Y
s:
	cJ = m.G1
	if cJ == 0 {
		goto t
	}
	G = bh
	aa = bi
	h = bj
u:
	cP = m.G1
	if cP == 0 {
		goto v
	}
	ab = Z
	aF = G
w:
	cR = m.G1
	bo = 0
	if base.B2i32(cR == bo)|base.B2i32(g == bo) != 0 {
		goto x
	}
y:
	dF = m.G1
	if dF == 0 {
		goto c
	}
	ag = ab
	aQ = aF
h:
	dG = m.G1
	if dG == 0 {
		goto z
	}
	bA = ag
	J = aQ
	aS = aa
A:
	dI = m.G1
	if dI == 0 {
		goto B
	}
	ah = bA
	ai = aS
C:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aj = ah
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	bF = aj
	bG = z
	bH = J
	bI = ai
G:
	w = bF
	aU = bG
	F = bH
	x = bI
i:
	dN = m.G1
	if dN == 0 {
		goto H
	}
	K = aU
	L = F
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	aX = K
K:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	bN = L
M:
	bO = w
	aY = aX
	y = bN
N:
	dV = m.G1
	if dV != 0 {
		goto O
	}
	ak = base.B2i32(y == 0)
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	a0 = ak
R:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
T:
	a1 = a0
j:
	dZ = m.G1
	if dZ == 0 {
		goto U
	}
	al = a1
	am = aY
V:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	N = y
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
	ao = al
	O = am
	B = N
	C = x
Z:
	d9 = m.G1
	if d9 == 0 {
		goto aa
	}
	P = ao
	ap = O
ab:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
	au = ap
ad:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
	b1 = P
af:
	bc = b1
	V = au
k:
	eZ = m.G1
	if eZ != 0 {
		goto ag
	}
	av = base.B2i32(f == 0)
ah:
	e0 = m.G1
	if e0 == 0 {
		goto ai
	}
	aw = av
	ax = c
aj:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
	W = B
al:
	e6 = m.G1
	if e6 == 0 {
		goto am
	}
	b4 = aw
	b5 = ax
	b6 = e
an:
	b7 = b4
	b8 = b5
	b9 = b6
	ca = W
ao:
	e7 = m.G1
	if e7 == 0 {
		goto ap
	}
	cc = b7
	cd = b9
	ay = f
	ce = ca
aq:
	az = cc
	cf = b8
	E = cd
	aA = ce
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = m.G1
	if e9 == 0 {
		goto as
	}
	aB = cf
at:
	fb = m.G1
	if fb == 0 {
		goto au
	}
	aC = az
	X = aA
av:
	fe = m.G1
	if X != 0 {
		goto aw
	}
	ch = 1
ax:
	if ch != 0 {
		goto ay
	}
	aD = X
az:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
aB:
	fl = m.G1
	if fl == 0 {
		goto c
	}
	ci = aC
	cj = aD
aC:
	fm = m.G1
	if fm == 0 {
		goto aD
	}
c:
	fp = m.G1
	if fp == 0 {
		goto aE
	}
aF:
	m.StepsLeft = b
	return
p:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 36
	cs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = ct
	Z = cB
	c = cu
	e = cv
	f = cw
	z = cx
	bh = cy
	bi = cz
	bj = cA
	goto q
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = q
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = h
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 36
	m.StepsLeft = b
	return
r:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	g = cI
	goto s
t:
	cK = m.G0
	bk = cK - 16
	m.G0 = bk
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aE+86))))
	if cL&32 != 0 {
		goto aG
	}
	bl = aE
aH:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bl+84))))
	bm = cO & 31
	G = bm
	aa = base.B2i32(7 < uint32(bm))
	h = bk
	goto u
aG:
	cM = *(*int32)(unsafe.Add(a, uint32(aE+108)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	bl = cN
	goto aH
v:
	if aa != 0 {
		ag = Z
		aQ = G
		goto h
	}
	bn = base.B2i32(int32(1)<<(uint(G)%32)&137 == 0)
	if int32(1)<<(uint(G)%32)&137 == 0 {
		ag = Z
		aQ = bn
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = cQ
	aF = bn
	goto w
x:
	A = 0
	cS = m.G1
	if cS == 2 {
		goto aI
	}
	H = d
	ac = ab
	aG = 25283535
	I = A
	bp = A
	bq = A
	br = A
	bs = A
	bt = A
aJ:
	c6 = m.G1
	if c6 == 2 {
		goto aK
	}
	ad = A
aL:
	dd = m.G1
	if dd == 0 {
		goto aM
	}
	aJ = bp
	aK = bq
	ae = br
	aL = bs
	aM = bt
aN:
	dh = m.G1
	bw = 0
	if base.B2i32(dh == bw)|base.B2i32(ad == bw) != 0 {
		goto aO
	}
	v = I
aP:
	dk = m.G1
	if dk == 0 {
		goto aQ
	}
	af = ac
aR:
	dm = m.G1
	if dm == 0 {
		goto aS
	}
aT:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ad == 1) != 0 {
		goto aU
	}
d:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ad == 2) != 0 {
		goto aV
	}
aW:
	dr = m.G1
	if dr == 0 {
		goto e
	}
aX:
	ds = m.G1
	if ds == 0 {
		goto aY
	}
e:
	du = m.G1
	if du == 0 {
		goto aZ
	}
l:
	dE = m.G1
	if dE == 1 {
		i = ab
		j = c
		k = e
		l = f
		n = z
		o = aF
		p = aa
		q = 0
		goto a
	}
	goto y
aI:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 36
	cW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = cX
	ac = c5
	aG = cY
	I = cZ
	bp = c0
	bq = c1
	br = c2
	bs = c3
	bt = c4
	goto aJ
f:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aP
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = aM
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 36
	goto l
aK:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ad = dc
	goto aL
aM:
	de = m.G0
	aH = de - 16
	m.G0 = aH
	bu = H + 8
	df = *(*int32)(unsafe.Add(a, uint32(bu)))
	aI = *(*int32)(unsafe.Add(a, uint32(df)))
	m.StepsLeft = b - 1
	dg = Fn7109(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = I
	if aI != 6 {
		goto a0
	}
	bv = 0
a1:
	aJ = aI
	aK = aH
	ae = bu
	aL = bv
	aM = dg
	goto aN
a0:
	bv = aI
	goto a1
aO:
	bx = 0
	m.StepsLeft = b - 1
	di = Fn5035(m, aL, aM, ac, -1, bx, aG, I)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aN = ac
		aO = I
		aP = bx
		goto f
	}
	v = di
	goto aP
aQ:
	switch aJ {
	case 0:
		goto aX
	default:
		goto e
	case 2:
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = v
	af = base.B2i32(v == 0)
	goto aR
aS:
	if af != 0 {
		goto d
	}
	if v&3 != 0 {
		goto d
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5606(m, H, v)
	a = m.M
	b = m.StepsLeft
	by = 1
	do = m.G1
	if do == by {
		aN = af
		aO = v
		aP = by
		goto f
	}
	goto d
aV:
	m.StepsLeft = b - 1
	Fn5268(m, v)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aN = af
		aO = v
		aP = 2
		goto f
	}
	goto aW
aY:
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 6
	goto e
aZ:
	m.G0 = aK + 16
	goto l
z:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	bz = ag + 32
	dH = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = bz
	J = dH
	aS = aR
	goto A
B:
	if J != 0 {
		ah = h + 12
		ai = h + 8
		goto C
	}
	bB = 0
	w = bB
	aU = z
	F = bB
	x = aS
	goto i
D:
	m.StepsLeft = b - 1
	dK = Fn7030(m, J, 0, ah, ai, d, e, z, c)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dL = m.G1
	if dL == bC {
		i = ah
		j = c
		k = e
		l = f
		n = z
		o = J
		p = ai
		q = bC
		goto a
	}
	aj = dK
	goto E
F:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aT != 0 {
		bE = *(*int32)(unsafe.Add(a, uint32(aT)))
		bF = bE + aj
		bG = bE
		bH = bD | 32
		bI = aT
		goto G
	}
	w = aj
	aU = z
	F = bD
	x = 0
	goto i
H:
	dO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bJ = dO + 96
	dP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dP + 1
	if F&8291 != 0 {
		goto a2
	}
	aV = F | 16
a3:
	K = base.B2i32(8191 < uint32(aV))
	L = aV
	goto I
a2:
	aV = F
	goto a3
J:
	if K != 0 {
		aW = K
		goto g
	}
	if x != 0 {
		aW = K
		goto g
	}
	dR = base.B2i32(7 < uint32(w))
	if 7 < uint32(w) {
		aW = dR
		goto g
	}
	bK = L << 4
	bL = 1
	bM = bK | w<<(uint(bL)%32)
	bO = bM
	aY = bK
	y = bM | bL
	goto N
g:
	aX = aW
	goto K
L:
	m.StepsLeft = b - 1
	dT = Fn10905(m, 0, L, w, x)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		i = w
		j = c
		k = e
		l = f
		n = aX
		o = L
		p = x
		q = 2
		goto a
	}
	bN = dT
	goto M
O:
	ak = bO
	goto P
Q:
	if ak != 0 {
		a1 = ak
		goto j
	}
	aZ = y & 3
	if aZ != 0 {
		a1 = aZ
		goto j
	}
	a0 = aZ
	goto R
S:
	m.StepsLeft = b - 1
	Fn5606(m, d, y)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		i = a0
		j = c
		k = e
		l = f
		n = aY
		o = y
		p = x
		q = 3
		goto a
	}
	goto T
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	al = d0
	am = d1
	goto V
W:
	bP = 1
	m.StepsLeft = b - 1
	d3 = Fn6736(m, d, am, al, 80, bP, h)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bP {
		i = al
		j = c
		k = e
		l = f
		n = am
		o = y
		p = x
		q = 4
		goto a
	}
	N = d3
	goto X
Y:
	bQ = e + 12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bR
	*(*int32)(unsafe.Add(a, uint32(bQ))) = N
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(bR+bS))) = N
	a2 = *(*int32)(unsafe.Add(a, uint32(d+bS)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+86))))
	if d6&32 != 0 {
		goto a4
	}
	an = a2
a5:
	cn = *(*int64)(unsafe.Add(a, uint32(an+16)))
	if cn&1 == 0 {
		goto a6
	}
	a3 = an + 17
a7:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	ao = a3
	O = bT
	B = an
	C = bT & 4096
	goto Z
a4:
	d7 = *(*int32)(unsafe.Add(a, uint32(a2+108)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	an = d8
	goto a5
a6:
	a3 = base.I32_wrap_i64(cn)
	goto a7
aa:
	if C != 0 {
		bc = ao
		V = O
		goto k
	}
	ea = O | 4096
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(ea)
	bU = *(*int32)(unsafe.Add(a, _consts[28]))
	eb = *(*int32)(unsafe.Add(a, _consts[61]))
	if int32(uint32(eb)>>4)&1 == 0 {
		bc = bU
		V = O
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B+32)))
	P = bU + 692
	ap = ec
	goto ab
ac:
	a4 = 0
	ee = m.G1
	if ee == 2 {
		goto a8
	}
	a6 = ap
	bV = a4
	a7 = a4
a9:
	em = m.G1
	if em == 2 {
		goto ba
	}
	Q = a4
bb:
	et = m.G1
	if et == 0 {
		goto bc
	}
	aq = a6
	a8 = bV
bd:
	ev = m.G1
	bW = 0
	if base.B2i32(ev == bW)|base.B2i32(Q == bW) != 0 {
		goto be
	}
	S = aq
bf:
	ey = m.G1
	if ey != 0 {
		goto bg
	}
	T = base.B2i32(S&1 == 0)
bh:
	ez = m.G1
	if ez == 0 {
		goto bi
	}
	ba = S
bj:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(Q == 1) != 0 {
		goto bk
	}
bl:
	eC = m.G1
	if eC == 0 {
		goto bm
	}
	D = ba
bn:
	eD = m.G1
	if eD == 0 {
		goto bo
	}
bp:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(Q == 2) != 0 {
		goto bq
	}
br:
	eH = m.G1
	if eH == 0 {
		goto bs
	}
	U = D
m:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(Q == 3) != 0 {
		goto bt
	}
	bZ = U
bu:
	eL = m.G1
	if eL == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eV = m.G1
	if eV == 1 {
		i = P
		j = c
		k = e
		l = f
		n = ap
		o = B
		p = C
		q = 5
		goto a
	}
	au = b0
	goto ad
a8:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	ek = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	el = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = ej
	bV = el
	a7 = ek
	goto a9
b:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = at
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ar
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = as
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	b0 = 0
	goto n
ba:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	Q = es
	goto bb
bc:
	eu = m.G0
	R = eu - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	aq = R + 8 | 1
	a8 = R
	goto bd
be:
	bX = 0
	m.StepsLeft = b - 1
	ew = Fn9451(m, 28472744, aq, bX)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		ar = aq
		as = a7
		at = bX
		goto b
	}
	S = ew
	goto bf
bg:
	T = a7
	goto bh
bi:
	if T != 0 {
		D = S
		goto bn
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S&-2)))
	if a9&255 == 14 {
		U = a9
		goto m
	}
	ba = a9
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eB = m.G1
	if eB == bY {
		ar = ba
		as = T
		at = bY
		goto b
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if D == 0 {
		goto o
	}
	if D&2 != 0 {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if eE&31 == 20 {
		U = D
		goto m
	}
o:
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		ar = D
		as = T
		at = 2
		goto b
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	m.StepsLeft = b - 1
	eJ = Fn9936(m, U)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		ar = U
		as = T
		at = 3
		goto b
	}
	bZ = eJ
	goto bu
bv:
	m.G0 = a8 + 16
	b0 = bZ
	goto n
ae:
	m.StepsLeft = b - 1
	eX = Fn9432(m, P, au)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		i = P
		j = c
		k = e
		l = f
		n = au
		o = B
		p = C
		q = 6
		goto a
	}
	b1 = eX
	goto af
ag:
	av = bc
	goto ah
ai:
	if av != 0 {
		b7 = av
		b8 = c
		b9 = e
		ca = B
		goto ao
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = e1
	ax = e2
	goto aj
ak:
	b2 = 0
	m.StepsLeft = b - 1
	e4 = Fn6733(m, d, aw, ax, 9, b2, b2)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		i = aw
		j = ax
		k = e
		l = f
		n = V
		o = B
		p = C
		q = 7
		goto a
	}
	W = e4
	goto al
am:
	bd = e + 12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = be
	*(*int32)(unsafe.Add(a, uint32(bd))) = W
	b3 = be + 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = W
	b4 = b3
	b5 = bd
	b6 = be
	goto an
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cb+86))))
	cc = cb + 108
	cd = 0
	ay = e8 & 32
	ce = d
	goto aq
as:
	if ay != 0 {
		goto bw
	}
	cg = d
bx:
	aB = base.B2i32(cg != aA)
	goto at
bw:
	fa = *(*int32)(unsafe.Add(a, uint32(az)))
	cg = fa
	goto bx
au:
	if aB != 0 {
		ci = az
		cj = aA
		goto aC
	}
	fc = base.B2i32(E <= 0)
	if E <= 0 {
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, _consts[62]))
	aC = fc
	X = fd
	goto av
aw:
	ch = fe
	goto ax
ay:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 8) != 0 {
		goto by
	}
	bf = X
bz:
	fi = m.G1
	if fi == 0 {
		goto bA
	}
bB:
	aD = bf
	goto az
by:
	m.StepsLeft = b - 1
	fg = Fn9946(m, 25283543, 5)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		i = aC
		j = aB
		k = E
		l = ay
		n = V
		o = X
		p = C
		q = 8
		goto a
	}
	bf = fg
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[62])) = bf
	goto bB
aA:
	m.StepsLeft = b - 1
	Fn6749(m, d, E, aD)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		i = aC
		j = aB
		k = E
		l = ay
		n = V
		o = aD
		p = C
		q = 9
		goto a
	}
	goto aB
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bg+86))))
	if fn&32 != 0 {
		goto bC
	}
	cl = bg
	cm = 0
bD:
	az = ci
	cf = cl
	E = E + 1
	aA = cm
	goto ar
bC:
	ck = bg + 104
	fo = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = ck
	cm = fo
	goto bD
aE:
	m.G0 = h + 16
	goto aF
}
func Fn6904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, e4, e5, e6, e7, e8, u, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, y, aJ, c, d, bA, cu, K, L, cv, cw, N, fk, fl, fm int32
	var fn, fo, fp, fq, h, fr, cx, cy, bB, t, g, fs, cz, aa, ft, fu int32
	var fv, fw, fx, aK, fy, fz, fA, fB, ab, cA, cB, cC, fC, fD, fE, fF int32
	var fG, fH, fI, bC, fJ, fK, cD, fL, cE, cF, bD, aL, ac, fM, fN, cG int32
	var fO, fP, aM, fQ, fR, cH, fS, fT, cI, fU, fV, cJ, cK, fW, cL, cM int32
	var fX, fY, fZ, f0, f1, f2, aN, f3, f4, f5, cN, f6, bE, f7, f8, ad int32
	var cO, f9, ae, ga, gb, gc, gd, ge, aO, gf, gg, gh, gi, af, cP, cQ int32
	var cR, gj, gk, gl, gm, gn, gp, gq, bF, gr, gs, cS, gt, cT, cU, bG int32
	var aP, ag, gu, gv, cV, gw, gx, aQ, gy, gz, cW, gA, gB, cX, gC, gD int32
	var cY, cZ, gE, c0, c1, gF, gG, gH, gI, gJ, gK, aR, gL, gM, gN, c2 int32
	var c3, gO, bH, gP, c4, gQ, gR, c5, c6, f, O, bI, P, gS, c7, aS int32
	var gT, bJ, gU, gV, gW, gX, gY, c8, gZ, g0, c9, da, g1, g2, g3, g4 int32
	var g5, g6, g7, db, g8, g9, dc, ha, aT, ah, hb, hc, dd, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, de, hm, hn, ho, df, hp, aU, hq, hr, hs int32
	var ht, hu, hv, hw, dg, hx, hy, bK, aV, hz, hA, hB, hC, hD, hE, hF int32
	var dh, hG, hH, di, hI, dj, hJ, hK, hL, hM, hN, hO, hP, hQ, dk, hR int32
	var hS, hT, hU, hV, bL, bM, hW, bN, dl, dm, H, aW, aX, hX, hY, aY int32
	var hZ, dn, Q, bO, R, h0, do, aZ, h1, bP, h2, h3, h4, h5, h6, dp int32
	var h7, h8, dq, dr, h9, ia, ib, ic, id, ie, ig, ds, ih, ii, dt, ij int32
	var a0, ai, ik, il, du, im, in, io, ip, iq, ir, is, it, iu, dv, iv int32
	var iw, ix, dw, iy, bQ, iz, a1, iA, iB, iC, iD, iE, iF, dx, iG, iH int32
	var bR, a2, iI, iJ, iK, iL, iM, iN, iO, dy, iP, iQ, dz, iR, dA, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, dB, i0, i1, i2, i3, i4, bS, bT, i5 int32
	var bU, dC, dD, a3, a4, a5, i6, dE, dF, dG, e, dH, dI, i, i7, a6 int32
	var a7, dJ, aj, a8, dK, dL, ak, dM, i8, bV, a9, i9, dN, dO, bW, al int32
	var am, ja, an, jb, jc, jd, je, jf, ba, jg, jh, ji, jj, ao, dP, dQ int32
	var dR, jk, jl, jm, jn, jo, jp, jq, bX, jr, js, dS, jt, dT, dU, bY int32
	var bb, ap, ju, jv, dV, jw, jx, bc, jy, jz, dW, jA, jB, dX, jC, jD int32
	var dY, dZ, jE, d0, d1, jF, jG, jH, jI, jJ, jK, bd, jL, jM, jN, d2 int32
	var jO, aq, jP, be, jQ, jR, jS, jT, jU, bZ, jV, jW, jX, I, d3, d4 int32
	var jY, jZ, j0, j1, j2, j3, j4, S, j5, j6, d5, j7, d6, b0, bf, ar int32
	var j8, j9, d7, d8, ka, d9, kb, kc, b1, kd, b2, ke, kf, ea, kg, bg int32
	var kh, ki, kj, kk, bh, kl, km, kn, eb, bi, ko, kp, kq, ec, kr, as int32
	var at, ks, kt, ku, kv, kw, kx, b3, ky, kz, kA, ed, kB, w, kC, T int32
	var kD, kE, kF, kG, kH, au, kI, kJ, kK, kL, kM, U, ee, ef, eg, eh int32
	var kN, kO, kP, kQ, kR, kS, kT, b4, kU, kV, ei, kW, ej, ek, el, b5 int32
	var av, aw, ax, kX, kY, b6, kZ, em, k0, k1, bj, k2, k3, en, k4, k5 int32
	var b7, eo, k6, ep, b8, b9, k7, k8, eq, er, k9, la, lb, lc, ld, le int32
	var ay, lf, lg, lh, es, li, bk, lj, lk, ca, ll, et, lm, bl, az, bm int32
	var bn, ln, V, lo, lp, lq, lr, ls, aA, lt, lu, lv, lw, lx, bo, W int32
	var bp, bq, X, ly, lz, lA, lB, lC, lD, lE, cb, lF, lG, eu, br, lH int32
	var ev, lI, ew, aB, Y, ex, lJ, ey, ez, lK, eA, lL, lM, eB, eC, Z int32
	var lN, cc, lO, lP, eD, lQ, lR, eE, eF, eG, lS, lT, lU, lV, lW, lX int32
	var aC, lY, lZ, l5, eH, l6, cd, l7, eI, bs, bt, J, l8, l9, ma, aD int32
	var mb, eJ, ce, eK, bu, aE, aF, mc, cf, cg, md, me, bv, mf, eL, mg int32
	var mh, bw, bx, ch, mi, eM, mj, mk, aG, ml, eN, ci, eO, eP, eQ, z int32
	var A, B, C, D, E, x, F, mm, cj, ck, cl, aH, cm, cn, co, cp int32
	var mn, cq, mo, mp, mq, mr, ms, eR, mt, mu, eS, eT, mv, mw, mx, my int32
	var mz, mA, mB, eU, mC, mD, eV, mE, by, aI, mF, mG, eW, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, eX, mQ, mR, mS, eY, mT, cr, mU, cs, mV int32
	var mW, mX, mY, mZ, m0, eZ, m1, m2, ct, bz, m3, m4, m5, m6, m7, m8 int32
	var m9, e0, na, nb, e1, nc, e2, nd, ne, nf, ng, nh, ni, nj, nk, e3 int32
	var nl, nm, nn, no, np, j, k, l, n, o, p, q, r, s, nq, nr int32
	var ns, nt, nu, nv, v, nw, nx, ny int32
	G = 0
	e4 = m.G1
	if e4 == 2 {
		goto y
	}
	y = l0
	aJ = l1
	c = l2
	d = l3
	bA = l4
	cu = G
	K = G
	L = G
	cv = G
	cw = G
	N = G
z:
	fk = m.G1
	if fk == 2 {
		goto A
	}
	h = G
B:
	fr = m.G1
	if fr == 0 {
		goto C
	}
	bB = cu
	t = cv
	g = cw
D:
	fs = m.G1
	cz = 0
	if base.B2i32(fs == cz)|base.B2i32(h == cz) != 0 {
		goto E
	}
	bE = bB
F:
	f7 = m.G1
	f8 = m.G1
	if f8 != 0 {
		goto G
	}
	ad = base.B2i32(bE == 0)
H:
	if ad != 0 {
		goto I
	}
	cO = 1
J:
	if cO == 0 {
		z = y
		A = c
		B = d
		C = ad
		D = K
		E = L
		x = g
		F = N
		goto b
	}
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
	bH = ad
L:
	gP = m.G1
	if gP == 0 {
		goto M
	}
	f = bH
	O = K
	bI = L
	P = N
N:
	gS = m.G1
	if gS == 0 {
		goto O
	}
	aS = bI
P:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	aU = y
R:
	hq = m.G1
	if hq == 0 {
		goto S
	}
T:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
V:
	hV = m.G1
	if hV == 0 {
		goto W
	}
	bL = aU
	bM = aS
X:
	hW = m.G1
	if hW == 0 {
		goto Y
	}
	dl = O
	dm = bM
Z:
	H = bL
	aW = dl
	aX = dm
f:
	hX = m.G1
	if hX == 0 {
		goto aa
	}
	aY = aW
ab:
	hZ = m.G1
	if hZ == 0 {
		goto ac
	}
	Q = aY
	bO = aX
	R = P
ad:
	h0 = m.G1
	if h0 == 0 {
		goto ae
	}
	aZ = bO
af:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(h == 4) != 0 {
		goto ag
	}
	bQ = H
ah:
	iz = m.G1
	if iz == 0 {
		goto ai
	}
	a1 = bQ
aj:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(h == 5) != 0 {
		goto ak
	}
al:
	i4 = m.G1
	if i4 == 0 {
		goto am
	}
	bS = a1
	bT = aZ
an:
	i5 = m.G1
	if i5 == 0 {
		goto ao
	}
	dC = Q
	dD = bT
ap:
	a3 = bS
	a4 = dC
	a5 = dD
g:
	i6 = m.G1
	if i6 == 0 {
		goto aq
	}
	dG = a4
ar:
	e = a3
	dH = dG
	dI = a5
	i = R
as:
	i7 = m.G1
	if i7 == 0 {
		goto at
	}
	bW = f
	al = dH
	am = dI
au:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(h == 6) != 0 {
		goto av
	}
	aq = bW
aw:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(h == 7) != 0 {
		goto ax
	}
	w = g
ay:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(h == 8) != 0 {
		goto az
	}
	bk = c
aA:
	lj = m.G1
	if lj == 0 {
		goto aB
	}
	bl = bk
	az = aq
	bm = al
	bn = am
aC:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(h == 9) != 0 {
		goto aD
	}
	cd = bn
aE:
	l7 = m.G1
	if l7 == 0 {
		goto aF
	}
	bs = bl
	bt = bm
	J = cd
aG:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(h == 10) != 0 {
		goto aH
	}
	aD = bs
aI:
	mb = m.G1
	if mb == 0 {
		goto aJ
	}
	bu = aD
	aE = az
	aF = bt
aK:
	mc = m.G1
	if mc == 0 {
		goto aL
	}
	cg = bu
aM:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(h == 11) != 0 {
		goto aN
	}
aO:
	bv = cg
h:
	mf = m.G1
	if mf == 0 {
		goto aP
	}
	bw = bv
	bx = d
	ch = w
aQ:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(h == 12) != 0 {
		goto aR
	}
	aG = bw
aS:
	ml = m.G1
	if ml == 0 {
		goto aT
	}
	eP = e
	eQ = bx
aU:
	z = eP
	A = aG
	B = eQ
	C = aE
	D = aF
	E = J
	x = ch
	F = i
b:
	mm = m.G1
	if mm == 0 {
		goto aV
	}
	cj = z
	ck = A
	cl = B
	aH = C
	cm = D
	cn = E
	co = x
	cp = F
aW:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(h == 13) != 0 {
		goto aX
	}
	cr = cj
aY:
	mU = m.G1
	if mU == 0 {
		goto aZ
	}
	cs = cr
a0:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(h == 14) != 0 {
		goto a1
	}
a2:
	np = m.G1
	if np == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 44
	e8 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(u)))
	fa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ff = *(*int32)(unsafe.Add(a, uint32(u)+28))
	fg = *(*int32)(unsafe.Add(a, uint32(u)+32))
	fh = *(*int32)(unsafe.Add(a, uint32(u)+36))
	fi = *(*int32)(unsafe.Add(a, uint32(u)+40))
	fj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = e9
	aJ = fj
	c = fa
	d = fb
	bA = fc
	cu = fd
	K = fe
	L = ff
	cv = fg
	cw = fh
	N = fi
	goto z
a:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = s
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = r
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 44
	m.StepsLeft = b
	return 0
A:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	h = fq
	goto B
C:
	cx = m.G0
	cy = cx + -64
	m.G0 = cy
	bB = cx
	t = cy
	g = 0
	goto D
E:
	aa = 0
	ft = m.G1
	if ft == 2 {
		goto a4
	}
	ab = c
	cA = aa
	cB = aa
	cC = aa
a5:
	fC = m.G1
	if fC == 2 {
		goto a6
	}
	bC = aa
a7:
	fJ = m.G1
	if fJ == 0 {
		goto a8
	}
	cF = aa
	bD = cA
	aL = cB
	ac = cC
a9:
	fM = m.G1
	if fM == 0 {
		goto ba
	}
bb:
	fN = m.G1
	cG = 0
	if base.B2i32(fN == cG)|base.B2i32(bC == cG) != 0 {
		goto bc
	}
	aM = ab
bd:
	fQ = m.G1
	if fQ == 0 {
		goto be
	}
bf:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bC == 1) != 0 {
		goto bg
	}
bh:
	fT = m.G1
	if fT == 0 {
		goto bi
	}
	cI = aM
bj:
	fU = m.G1
	if fU == 0 {
		goto bk
	}
	cJ = aL
bl:
	cK = cJ
bm:
	fW = m.G1
	if fW == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f6 = m.G1
	if f6 == 1 {
		j = y
		k = c
		l = d
		n = bB
		o = K
		p = L
		q = g
		r = N
		s = 0
		goto a
	}
	bE = cN
	goto F
a4:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aK)))
	fz = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	ab = fy
	cA = fB
	cB = fz
	cC = fA
	goto a5
j:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cM
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cL
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bD
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 16
	cN = 0
	goto i
a6:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bC = fI
	goto a7
a8:
	fK = m.G0
	cD = fK - 16
	m.G0 = cD
	fL = *(*int32)(unsafe.Add(a, uint32(ab)))
	cE = int32(uint32(fL)>>8) & 127
	cF = cE - 31
	bD = cE
	aL = 0
	ac = cD
	goto a9
ba:
	switch cF {
	case 0, 1, 5, 6, 9, 72:
		cI = ab
		goto bj
	default:
	case 7, 8:
		cK = aL
		goto bm
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	fO = Fn7365(m, bD)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		cL = ab
		cM = 0
		goto j
	}
	aM = fO
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5066(m, 25207153, ac)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fS = m.G1
	if fS == cH {
		cL = aM
		cM = cH
		goto j
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	fV = *(*int32)(unsafe.Add(a, uint32(cI+24)))
	cJ = fV
	goto bl
bn:
	m.G0 = ac + 16
	cN = cK
	goto i
G:
	ad = bE
	goto H
I:
	cO = f7
	goto J
K:
	ae = 0
	ga = m.G1
	if ga == 2 {
		goto bo
	}
	af = c
	cP = ae
	cQ = ae
	cR = ae
bp:
	gj = m.G1
	if gj == 2 {
		goto bq
	}
	bF = ae
br:
	gr = m.G1
	if gr == 0 {
		goto bs
	}
	cU = ae
	bG = cP
	aP = cQ
	ag = cR
bt:
	gu = m.G1
	if gu == 0 {
		goto bu
	}
bv:
	gv = m.G1
	cV = 0
	if base.B2i32(gv == cV)|base.B2i32(bF == cV) != 0 {
		goto bw
	}
	aQ = af
bx:
	gy = m.G1
	if gy == 0 {
		goto by
	}
bz:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(bF == 1) != 0 {
		goto bA
	}
bB:
	gB = m.G1
	if gB == 0 {
		goto bC
	}
	cX = aQ
bD:
	gC = m.G1
	if gC == 0 {
		goto bE
	}
	cY = aP
bF:
	cZ = cY
bG:
	gE = m.G1
	if gE == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c3 = 1
	gO = m.G1
	if gO == c3 {
		j = y
		k = c
		l = d
		n = ad
		o = K
		p = L
		q = g
		r = N
		s = c3
		goto a
	}
	bH = c2
	goto L
bo:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 16
	ge = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(aO)))
	gg = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	af = gf
	cP = gi
	cQ = gg
	cR = gh
	goto bp
l:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = c1
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bG
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 16
	c2 = 0
	goto k
bq:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	bF = gq
	goto br
bs:
	gs = m.G0
	cS = gs - 16
	m.G0 = cS
	gt = *(*int32)(unsafe.Add(a, uint32(af)))
	cT = int32(uint32(gt)>>8) & 127
	cU = cT - 31
	bG = cT
	aP = 0
	ag = cS
	goto bt
bu:
	switch cU {
	case 0, 1, 5, 6, 9, 72:
		cX = af
		goto bD
	default:
	case 7, 8:
		cZ = aP
		goto bG
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	gw = Fn7365(m, bG)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		c0 = af
		c1 = 0
		goto l
	}
	aQ = gw
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5066(m, 25207153, ag)
	a = m.M
	b = m.StepsLeft
	cW = 1
	gA = m.G1
	if gA == cW {
		c0 = aQ
		c1 = cW
		goto l
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	gD = *(*int32)(unsafe.Add(a, uint32(cX+24)))
	cY = gD
	goto bF
bH:
	m.G0 = ag + 16
	c2 = cZ
	goto k
M:
	c4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	gQ = base.B2i32(c4&32512 != 16128)
	if c4&32512 != 16128 {
		z = y
		A = c
		B = d
		C = gQ
		D = K
		E = L
		x = g
		F = N
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = int32(uint32(gR)>>8) & 127
	c6 = c5 - 36
	f = c5
	O = 28
	bI = c6
	P = base.B2i32(uint32(c6) <= 4)
	goto N
O:
	if P != 0 {
		bL = y
		bM = bI
		goto X
	}
	c7 = base.B2i32(f == 103)
	if f == 103 {
		H = y
		aW = O
		aX = c7
		goto f
	}
	aS = c7
	goto P
Q:
	bJ = 0
	gU = m.G1
	if gU == 2 {
		goto bI
	}
	c9 = bJ
	da = bJ
bJ:
	g1 = m.G1
	if g1 == 2 {
		goto bK
	}
	db = bJ
bL:
	g8 = m.G1
	if g8 == 0 {
		goto bM
	}
	aT = c9
	ah = da
bN:
	hb = m.G1
	if hb == 0 {
		goto bO
	}
bP:
	hc = m.G1
	dd = 0
	if base.B2i32(hc == dd)|base.B2i32(db == dd) != 0 {
		goto bQ
	}
bR:
	he = m.G1
	if he == 0 {
		goto bS
	}
bT:
	hf = m.G1
	if hf == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hp = m.G1
	if hp == 1 {
		j = y
		k = c
		l = d
		n = f
		o = O
		p = aS
		q = g
		r = P
		s = 2
		goto a
	}
	aU = df
	goto R
bI:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 8
	gY = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	g0 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	c9 = g0
	da = gZ
	goto bJ
bV:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ah
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = aT
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 8
	df = 0
	goto m
bK:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	db = g7
	goto bL
bM:
	g9 = m.G0
	dc = g9 - 16
	m.G0 = dc
	m.StepsLeft = b - 1
	ha = Fn7364(m, f)
	a = m.M
	b = m.StepsLeft
	aT = ha
	ah = dc
	goto bN
bO:
	if aT != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = f
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5066(m, 25296986, ah)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bV
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.G0 = ah + 16
	df = aT
	goto m
S:
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	goto T
U:
	hs = m.G1
	if hs == 2 {
		goto bW
	}
	bK = 25207153
	aV = t
bX:
	hz = m.G1
	if hz == 2 {
		goto bY
	}
	dh = 0
bZ:
	hG = m.G1
	if hG == 0 {
		goto b0
	}
b1:
	hI = m.G1
	dj = 0
	if base.B2i32(hI == dj)|base.B2i32(dh == dj) != 0 {
		goto b2
	}
b3:
	hK = m.G1
	if hK == 0 {
		goto b4
	}
b5:
	hU = m.G1
	if hU == 1 {
		j = aU
		k = c
		l = d
		n = f
		o = O
		p = aS
		q = g
		r = P
		s = 3
		goto a
	}
	goto V
bW:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 8
	hw = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(dg)))
	hy = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	bK = hx
	aV = hy
	goto bX
b6:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bK
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = aV
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 8
	goto b5
bY:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	dh = hF
	goto bZ
b0:
	hH = m.G0
	di = hH - 16
	m.G0 = di
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = aV
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5064(m, bK, aV)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto b6
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bN = int32(1) << (uint(bM) % 32) & 19
	if bN != 0 {
		H = bL
		aW = O
		aX = bN
		goto f
	}
	dl = 24
	dm = bN
	goto Z
aa:
	hY = *(*int32)(unsafe.Add(a, uint32(c+aW)))
	aY = base.B2i32(hY == 2849)
	goto ab
ac:
	if aY != 0 {
		e = H
		dH = aY
		dI = aX
		i = P
		goto as
	}
	dn = f - 36
	Q = 28
	bO = dn
	R = base.B2i32(uint32(dn) <= 4)
	goto ad
ae:
	if R != 0 {
		bS = H
		bT = bO
		goto an
	}
	do = base.B2i32(f == 103)
	if f == 103 {
		a3 = H
		a4 = Q
		a5 = do
		goto g
	}
	aZ = do
	goto af
ag:
	bP = 0
	h2 = m.G1
	if h2 == 2 {
		goto b7
	}
	dq = bP
	dr = bP
b8:
	h9 = m.G1
	if h9 == 2 {
		goto b9
	}
	ds = bP
ca:
	ih = m.G1
	if ih == 0 {
		goto cb
	}
	a0 = dq
	ai = dr
cc:
	ik = m.G1
	if ik == 0 {
		goto cd
	}
ce:
	il = m.G1
	du = 0
	if base.B2i32(il == du)|base.B2i32(ds == du) != 0 {
		goto cf
	}
cg:
	in = m.G1
	if in == 0 {
		goto ch
	}
ci:
	io = m.G1
	if io == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iy = m.G1
	if iy == 1 {
		j = H
		k = c
		l = d
		n = f
		o = Q
		p = aZ
		q = g
		r = R
		s = 4
		goto a
	}
	bQ = dw
	goto ah
b7:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 8
	h6 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(dp)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	dq = h8
	dr = h7
	goto b8
ck:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = 0
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = ai
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = a0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 8
	dw = 0
	goto n
b9:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ds = ig
	goto ca
cb:
	ii = m.G0
	dt = ii - 16
	m.G0 = dt
	m.StepsLeft = b - 1
	ij = Fn7364(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = ij
	ai = dt
	goto cc
cd:
	if a0 != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5066(m, 25296986, ai)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		goto ck
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.G0 = ai + 16
	dw = a0
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = bQ
	a1 = t + 48
	goto aj
ak:
	iB = m.G1
	if iB == 2 {
		goto cl
	}
	bR = 25207153
	a2 = a1
cm:
	iI = m.G1
	if iI == 2 {
		goto cn
	}
	dy = 0
co:
	iP = m.G1
	if iP == 0 {
		goto cp
	}
cq:
	iR = m.G1
	dA = 0
	if base.B2i32(iR == dA)|base.B2i32(dy == dA) != 0 {
		goto cr
	}
cs:
	iT = m.G1
	if iT == 0 {
		goto ct
	}
cu:
	i3 = m.G1
	if i3 == 1 {
		j = a1
		k = c
		l = d
		n = f
		o = Q
		p = aZ
		q = g
		r = R
		s = 5
		goto a
	}
	goto al
cl:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 8
	iF = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(dx)))
	iH = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bR = iG
	a2 = iH
	goto cm
cv:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bR
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = a2
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 8
	goto cu
cn:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	dy = iO
	goto co
cp:
	iQ = m.G0
	dz = iQ - 16
	m.G0 = dz
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = a2
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn5064(m, bR, a2)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto cv
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bU = int32(1) << (uint(bT) % 32) & 19
	if bU != 0 {
		a3 = bS
		a4 = Q
		a5 = bU
		goto g
	}
	dC = 24
	dD = bU
	goto ap
aq:
	dE = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	dF = base.B2i32(dE != 133)
	if dE != 133 {
		z = a3
		A = c
		B = d
		C = f
		D = dF
		E = a5
		x = g
		F = R
		goto b
	}
	dG = dF
	goto ar
at:
	a6 = 32
	a7 = f - 36
	switch a7 {
	case 0, 1, 4:
		aj = a6
		a8 = a7
		goto o
	case 2:
		goto cw
	case 3:
		dL = a6
		ak = a7
		goto cx
	default:
	}
	dJ = base.B2i32(f != 103)
	if f != 103 {
		cj = e
		ck = c
		cl = d
		aH = f
		cm = a6
		cn = dJ
		co = g
		cp = i
		goto aW
	}
	aj = a6
	a8 = dJ
o:
	dK = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	if dK != 0 {
		z = e
		A = c
		B = d
		C = dK
		D = aj
		E = a8
		x = g
		F = i
		goto b
	}
	dL = aj
	ak = a8
cx:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	i8 = base.B2i32(dM&16 == 0)
	if dM&16 == 0 {
		z = e
		A = c
		B = d
		C = i8
		D = dL
		E = ak
		x = g
		F = i
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(bV+32)))
	if a9 != 0 {
		z = e
		A = c
		B = d
		C = bV
		D = a9
		E = ak
		x = g
		F = i
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bV+100)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	dO = base.B2i32(dN&8 == 0)
	if dN&8 == 0 {
		z = e
		A = c
		B = d
		C = dO
		D = a9
		E = ak
		x = g
		F = i
		goto b
	}
	bW = dO
	al = a9
	am = ak
	goto au
cw:
	aj = 28
	a8 = a7
	goto o
av:
	an = 0
	jb = m.G1
	if jb == 2 {
		goto cy
	}
	ao = c
	dP = an
	dQ = an
	dR = an
cz:
	jk = m.G1
	if jk == 2 {
		goto cA
	}
	bX = an
cB:
	jr = m.G1
	if jr == 0 {
		goto cC
	}
	dU = an
	bY = dP
	bb = dQ
	ap = dR
cD:
	ju = m.G1
	if ju == 0 {
		goto cE
	}
cF:
	jv = m.G1
	dV = 0
	if base.B2i32(jv == dV)|base.B2i32(bX == dV) != 0 {
		goto cG
	}
	bc = ao
cH:
	jy = m.G1
	if jy == 0 {
		goto cI
	}
cJ:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(bX == 1) != 0 {
		goto cK
	}
cL:
	jB = m.G1
	if jB == 0 {
		goto cM
	}
	dX = bc
cN:
	jC = m.G1
	if jC == 0 {
		goto cO
	}
	dY = bb
cP:
	dZ = dY
cQ:
	jE = m.G1
	if jE == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jO = m.G1
	if jO == 1 {
		j = e
		k = c
		l = d
		n = bW
		o = al
		p = am
		q = g
		r = i
		s = 6
		goto a
	}
	aq = d2
	goto aw
cy:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 16
	jf = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(ba)))
	jh = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ao = jg
	dP = jj
	dQ = jh
	dR = ji
	goto cz
q:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = d1
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = d0
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bY
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 16
	d2 = 0
	goto p
cA:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	bX = jq
	goto cB
cC:
	js = m.G0
	dS = js - 16
	m.G0 = dS
	jt = *(*int32)(unsafe.Add(a, uint32(ao)))
	dT = int32(uint32(jt)>>8) & 127
	dU = dT - 31
	bY = dT
	bb = 0
	ap = dS
	goto cD
cE:
	switch dU {
	case 0, 1, 5, 6, 9, 72:
		dX = ao
		goto cN
	default:
	case 7, 8:
		dZ = bb
		goto cQ
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	jw = Fn7365(m, bY)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		d0 = ao
		d1 = 0
		goto q
	}
	bc = jw
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5066(m, 25207153, ap)
	a = m.M
	b = m.StepsLeft
	dW = 1
	jA = m.G1
	if jA == dW {
		d0 = bc
		d1 = dW
		goto q
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	jD = *(*int32)(unsafe.Add(a, uint32(dX+24)))
	dY = jD
	goto cP
cR:
	m.G0 = ap + 16
	d2 = dZ
	goto p
ax:
	be = 0
	jQ = m.G1
	if jQ == 2 {
		goto cS
	}
	I = aq
	d3 = be
	d4 = be
cT:
	jY = m.G1
	if jY == 2 {
		goto cU
	}
	S = be
cV:
	j5 = m.G1
	if j5 == 0 {
		goto cW
	}
	b0 = be
	bf = d3
	ar = d4
cX:
	j8 = m.G1
	j9 = m.G1
	if j9 != 0 {
		goto cY
	}
	if b0 != 0 {
		bh = I
		goto cZ
	}
	d7 = base.B2i32(bf != 63)
c0:
	if d7 != 0 {
		goto c1
	}
	d8 = 1
c2:
	if d8 != 0 {
		goto c3
	}
	b2 = I
c4:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(S == 1) != 0 {
		goto c5
	}
	bg = b2
c6:
	kh = m.G1
	if kh == 0 {
		goto c7
	}
c8:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(S == 2) != 0 {
		goto c9
	}
da:
	kk = m.G1
	if kk == 0 {
		goto db
	}
	bh = bg
cZ:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(S == 3) != 0 {
		goto dc
	}
	eb = bh
dd:
	bi = eb
de:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(S == 4) != 0 {
		goto df
	}
	ec = bi
dg:
	kr = m.G1
	if kr == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kB = m.G1
	if kB == 1 {
		j = e
		k = c
		l = d
		n = aq
		o = al
		p = am
		q = g
		r = i
		s = 7
		goto a
	}
	w = ed
	goto ay
cS:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 12
	jU = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	jW = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	I = jV
	d3 = jX
	d4 = jW
	goto cT
c:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = at
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = as
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = bf
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 12
	ed = 0
	goto r
cU:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	S = j4
	goto cV
cW:
	j6 = m.G0
	d5 = j6 - 16
	m.G0 = d5
	j7 = *(*int32)(unsafe.Add(a, uint32(I)))
	d6 = int32(uint32(j7)>>8) & 127
	b0 = base.B2i32(d6 == 110)
	bf = d6
	ar = d5
	goto cX
cY:
	d7 = b0
	goto c0
c1:
	d8 = j8
	goto c2
c3:
	ka = m.G1
	d9 = 0
	if base.B2i32(ka == d9)|base.B2i32(S == d9) != 0 {
		goto di
	}
	b1 = I
dj:
	kd = m.G1
	if kd == 0 {
		bi = b1
		goto de
	}
	b2 = b1
	goto c4
di:
	m.StepsLeft = b - 1
	kb = Fn9115(m, I)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		as = I
		at = 0
		goto c
	}
	b1 = kb
	goto dj
c5:
	m.StepsLeft = b - 1
	kf = Fn7365(m, bf)
	a = m.M
	b = m.StepsLeft
	ea = 1
	kg = m.G1
	if kg == ea {
		as = b2
		at = ea
		goto c
	}
	bg = kf
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bg
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn5066(m, 25207153, ar)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		as = bg
		at = 2
		goto c
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	m.StepsLeft = b - 1
	km = Fn9121(m, bh)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		as = bh
		at = 3
		goto c
	}
	eb = km
	goto dd
df:
	m.StepsLeft = b - 1
	kp = Fn8317(m, bi)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		as = bi
		at = 4
		goto c
	}
	ec = kp
	goto dg
dh:
	m.G0 = ar + 16
	ed = ec
	goto r
az:
	T = 0
	kD = m.G1
	if kD == 2 {
		goto dk
	}
	U = c
	ee = T
	ef = T
	eg = T
	eh = T
dl:
	kN = m.G1
	if kN == 2 {
		goto dm
	}
	b4 = T
dn:
	kU = m.G1
	if kU == 0 {
		goto do
	}
	el = T
	b5 = ee
	av = ef
	aw = eg
	ax = eh
dp:
	kX = m.G1
	if kX == 0 {
		goto dq
	}
	b6 = b5
dr:
	kZ = m.G1
	em = 0
	if base.B2i32(kZ == em)|base.B2i32(b4 == em) != 0 {
		goto ds
	}
	bj = U
dt:
	k2 = m.G1
	if k2 == 0 {
		goto du
	}
dv:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(b4 == 1) != 0 {
		goto dw
	}
dx:
	k5 = m.G1
	if k5 == 0 {
		goto dy
	}
	b7 = bj
	eo = b6
dz:
	k6 = m.G1
	if k6 == 0 {
		goto dA
	}
	ep = av
dB:
	b8 = b7
	b9 = ep
s:
	k7 = m.G1
	if k7 == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	li = m.G1
	if li == 1 {
		j = e
		k = c
		l = d
		n = aq
		o = al
		p = am
		q = w
		r = i
		s = 8
		goto a
	}
	bk = es
	goto aA
dk:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 20
	kH = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(au)))
	kJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(au)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(au)+16))
	U = kI
	ee = kM
	ef = kJ
	eg = kK
	eh = kL
	goto dl
u:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = er
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = eq
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = b6
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 20
	es = 0
	goto t
dm:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	b4 = kT
	goto dn
do:
	kV = m.G0
	ei = kV - 16
	m.G0 = ei
	kW = *(*int32)(unsafe.Add(a, uint32(U)))
	ej = int32(uint32(kW)>>8) & 127
	ek = ej - 36
	el = base.B2i32(uint32(ek) <= 4)
	b5 = ek
	av = 28
	aw = ei
	ax = ej
	goto dp
dq:
	if el != 0 {
		b7 = U
		eo = b5
		goto dz
	}
	kY = base.B2i32(ax == 103)
	if ax == 103 {
		b8 = U
		b9 = av
		goto s
	}
	b6 = kY
	goto dr
ds:
	m.StepsLeft = b - 1
	k0 = Fn7365(m, ax)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		eq = U
		er = 0
		goto u
	}
	bj = k0
	goto dt
du:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bj
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn5066(m, 25207153, aw)
	a = m.M
	b = m.StepsLeft
	en = 1
	k4 = m.G1
	if k4 == en {
		eq = bj
		er = en
		goto u
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	if int32(1)<<(uint(eo)%32)&19 != 0 {
		b8 = b7
		b9 = av
		goto s
	}
	ep = 24
	goto dB
dC:
	k8 = *(*int32)(unsafe.Add(a, uint32(b8+b9)))
	m.G0 = aw + 16
	es = k8
	goto t
aB:
	lk = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = 133
	ll = base.B2i32(bk == ca)
	if bk == ca {
		goto dD
	}
	et = 2849
dE:
	lm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bl = ll
	az = lm
	bm = lk
	bn = et
	goto aC
dD:
	et = ca
	goto dE
aD:
	V = 0
	lo = m.G1
	if lo == 2 {
		goto dF
	}
	bo = e
	W = bn
	bp = V
	bq = V
	X = V
dG:
	ly = m.G1
	if ly == 2 {
		goto dH
	}
	cb = V
dI:
	lF = m.G1
	if lF == 0 {
		goto dJ
	}
	aB = bp
	Y = bq
	ex = V
dK:
	lJ = m.G1
	if lJ == 0 {
		goto dL
	}
dM:
	lK = m.G1
	eA = 0
	if base.B2i32(lK == eA)|base.B2i32(cb == eA) != 0 {
		goto dN
	}
	eB = Y
dO:
	eC = W
	Z = eB
dP:
	lN = m.G1
	if lN != 0 {
		goto dQ
	}
	cc = base.B2i32(Z == 0)
dR:
	lO = m.G1
	if lO == 0 {
		goto dS
	}
dT:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(cb == 1) != 0 {
		goto dU
	}
d:
	lR = m.G1
	if lR == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	l6 = m.G1
	if l6 == 1 {
		j = e
		k = bl
		l = d
		n = az
		o = bm
		p = bn
		q = w
		r = i
		s = 9
		goto a
	}
	cd = eH
	goto aE
dF:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 20
	ls = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(aA)))
	lu = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	lx = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	bo = lt
	W = lu
	bp = lv
	bq = lw
	X = lx
	goto dG
w:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = eG
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = X
	lY = m.G2
	lZ = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l5 + 20
	eH = 0
	goto v
dH:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	cb = lE
	goto dI
dJ:
	if X != 0 {
		goto dW
	}
	eu = bp
	br = bq
dX:
	lH = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	ev = lH + 96
	lI = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = lI + 1
	if br&8291|V != 0 {
		goto dY
	}
	ew = br | 16
dZ:
	aB = eu
	Y = ew
	ex = base.B2i32(32767 < uint32(W))
	goto dK
dW:
	lG = *(*int32)(unsafe.Add(a, uint32(X)))
	eu = lG + bp
	br = bq | 32
	goto dX
dY:
	ew = br
	goto dZ
dL:
	if ex != 0 {
		goto e
	}
	if 8191 < uint32(Y) {
		goto e
	}
	if X != 0 {
		goto e
	}
	if !(7 < uint32(aB)) {
		ey = 1
		ez = W<<17 | Y<<4 | aB<<(uint(ey)%32)
		eC = ez
		Z = ez | ey
		goto dP
	}
e:
	goto dM
dN:
	m.StepsLeft = b - 1
	lL = Fn10905(m, W, Y, aB, X)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		eE = W
		eF = Y
		eG = 0
		goto w
	}
	eB = lL
	goto dO
dQ:
	cc = eC
	goto dR
dS:
	if cc != 0 {
		goto d
	}
	if Z&3 != 0 {
		goto d
	}
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn5606(m, bo, Z)
	a = m.M
	b = m.StepsLeft
	eD = 1
	lQ = m.G1
	if lQ == eD {
		eE = cc
		eF = Z
		eG = eD
		goto w
	}
	goto d
dV:
	eH = Z
	goto v
aF:
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = cd
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = w
	if bl != 0 {
		goto d0
	}
	eI = 73
d1:
	bs = eI
	bt = bm >> 15
	J = t + 32
	goto aG
d0:
	eI = 75
	goto d1
aH:
	m.StepsLeft = b - 1
	l9 = Fn6736(m, e, bt, az, bs, 2, J)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		j = e
		k = bs
		l = d
		n = az
		o = bt
		p = J
		q = w
		r = i
		s = 10
		goto a
	}
	aD = l9
	goto aI
aJ:
	eJ = aJ + 12
	ce = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = ce
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aD
	eK = ce + 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = aD
	bu = base.B2i32(w == 0)
	aE = eK
	aF = ce
	goto aK
aL:
	if bu != 0 {
		bv = bu
		goto h
	}
	cf = w & 3
	if cf != 0 {
		bv = cf
		goto h
	}
	cg = cf
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5606(m, e, w)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		j = e
		k = cg
		l = d
		n = aE
		o = aF
		p = J
		q = w
		r = i
		s = 11
		goto a
	}
	goto aO
aP:
	eL = 1
	if bA == 0 {
		z = e
		A = bv
		B = d
		C = aE
		D = aF
		E = J
		x = eL
		F = i
		goto b
	}
	mg = *(*int32)(unsafe.Add(a, uint32(d)))
	mh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bw = mg >> 15
	bx = mh
	ch = eL
	goto aQ
aR:
	eM = 0
	m.StepsLeft = b - 1
	mj = Fn6733(m, e, bw, bx, 9, eM, eM)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		j = e
		k = bw
		l = bx
		n = aE
		o = aF
		p = J
		q = ch
		r = i
		s = 12
		goto a
	}
	aG = mj
	goto aS
aT:
	eN = aJ + 12
	ci = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = ci
	*(*int32)(unsafe.Add(a, uint32(eN))) = aG
	eO = ci + 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = aG
	eP = eO
	eQ = ci
	goto aU
aV:
	m.G0 = t - -64
	m.StepsLeft = b
	return x
aX:
	cq = 0
	mo = m.G1
	if mo == 2 {
		goto d2
	}
	eS = cq
	eT = cq
d3:
	mv = m.G1
	if mv == 2 {
		goto d4
	}
	eU = cq
d5:
	mC = m.G1
	if mC == 0 {
		goto d6
	}
	by = eS
	aI = eT
d7:
	mF = m.G1
	if mF == 0 {
		goto d8
	}
d9:
	mG = m.G1
	eW = 0
	if base.B2i32(mG == eW)|base.B2i32(eU == eW) != 0 {
		goto ea
	}
eb:
	mI = m.G1
	if mI == 0 {
		goto ec
	}
ed:
	mJ = m.G1
	if mJ == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mT = m.G1
	if mT == 1 {
		j = cj
		k = ck
		l = cl
		n = aH
		o = cm
		p = cn
		q = co
		r = cp
		s = 13
		goto a
	}
	cr = eY
	goto aY
d2:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 8
	ms = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(eR)))
	mu = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = mu
	eT = mt
	goto d3
ef:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = 0
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aI
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = by
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 8
	eY = 0
	goto x
d4:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	eU = mB
	goto d5
d6:
	mD = m.G0
	eV = mD - 16
	m.G0 = eV
	m.StepsLeft = b - 1
	mE = Fn7364(m, aH)
	a = m.M
	b = m.StepsLeft
	by = mE
	aI = eV
	goto d7
d8:
	if by != 0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn5066(m, 25296986, aI)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		goto ef
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	m.G0 = aI + 16
	eY = by
	goto x
aZ:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cr
	cs = t + 16
	goto a0
a1:
	mW = m.G1
	if mW == 2 {
		goto eg
	}
	ct = 25207153
	bz = cs
eh:
	m3 = m.G1
	if m3 == 2 {
		goto ei
	}
	e0 = 0
ej:
	na = m.G1
	if na == 0 {
		goto ek
	}
el:
	nc = m.G1
	e2 = 0
	if base.B2i32(nc == e2)|base.B2i32(e0 == e2) != 0 {
		goto em
	}
en:
	ne = m.G1
	if ne == 0 {
		goto eo
	}
ep:
	no = m.G1
	if no == 1 {
		j = cs
		k = ck
		l = cl
		n = aH
		o = cm
		p = cn
		q = co
		r = cp
		s = 14
		goto a
	}
	goto a2
eg:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 8
	m0 = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m2 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	ct = m1
	bz = m2
	goto eh
eq:
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = 0
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 4
	nk = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = ct
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = bz
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 8
	goto ep
ei:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	e0 = m9
	goto ej
ek:
	nb = m.G0
	e1 = nb - 16
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = bz
	goto el
em:
	m.StepsLeft = b - 1
	Fn5064(m, ct, bz)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		goto eq
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, do, dp, dq, dr, ds, y, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, i, bp, H, b8, b9, U, G, c, d, bq, e, dE, dF, dG int32
	var dH, dI, dJ, dK, k, dL, dM, aE, ca, dN, dO, dP, br, dQ, dR, cb int32
	var cc, am, aF, h, f, dS, cd, dT, dU, g, dV, aG, dW, dX, bs, dY int32
	var ce, bt, dZ, bu, d0, d1, d2, d3, d4, cf, d5, d6, cg, ch, d7, d8 int32
	var d9, ea, eb, ec, ed, ci, ee, ef, cj, eg, aH, aI, eh, ei, ck, aJ int32
	var ej, cl, ek, el, cm, bv, em, en, eo, ep, eq, er, es, cn, et, eu int32
	var ev, co, cp, ew, E, ex, ey, ez, eA, cq, V, aK, eB, aL, eC, eD int32
	var aM, an, ao, eE, eF, eG, aN, eH, cr, eI, cs, ct, W, aO, aP, aQ int32
	var eJ, cu, cv, cw, cx, aR, X, j, aS, eK, aT, eL, eM, eN, cy, aU int32
	var cz, l, aV, eO, eP, eQ, aW, n, eR, bw, eS, eT, eU, eV, eW, bx int32
	var eX, eY, eZ, by, cA, bz, e0, e1, e2, e3, e4, e5, e6, aX, e7, e8 int32
	var ap, aY, bA, e9, cB, cC, fa, fb, aq, fc, aZ, fd, bB, bC, fe, cD int32
	var ff, fg, I, fh, fi, fj, fk, fl, bD, fm, bE, bF, bG, fn, fo, fp int32
	var fq, fr, fs, bH, ft, fu, fv, cE, fw, z, fx, cF, bI, fy, cG, fz int32
	var fA, fB, fC, fD, bJ, fE, fF, fG, ar, bK, cH, fH, fI, fJ, fK, fL int32
	var fM, fN, cI, fO, as, fP, cJ, cK, fQ, fR, a0, fS, cL, fT, fU, a1 int32
	var fV, fW, fX, fY, fZ, f0, bL, f1, f2, f3, bM, f4, at, f5, f6, f7 int32
	var f8, a2, f9, cM, au, ga, gb, gc, av, gd, ge, gf, Y, gg, gh, a3 int32
	var J, a4, bN, gi, gj, a5, gk, bO, gl, gm, gn, gp, gq, aw, gr, gs int32
	var gt, gu, gv, bP, bQ, bR, a6, cN, gw, gx, gy, gz, gA, gB, gC, cO int32
	var gD, gE, a7, gF, a8, gG, cP, gH, gI, cQ, gJ, gK, gL, gM, gN, gO int32
	var gP, ax, gQ, gR, gS, cR, gT, A, gU, gV, cS, gW, gX, bS, gY, cT int32
	var gZ, cU, g0, g1, bT, g2, cV, cW, Z, K, B, cX, a9, bU, ay, g3 int32
	var g4, ba, g5, bV, bW, cY, cZ, bb, aa, g6, bX, g7, g8, g9, ha, hb int32
	var c0, hc, hd, c1, c2, he, hf, hg, hh, hi, hj, hk, c3, hl, hm, c4 int32
	var hn, bc, bd, ho, hp, c5, be, hq, c6, hr, hs, c7, bY, ht, hu, hv int32
	var hw, hx, hy, hz, c8, hA, hB, hC, c9, hD, F, hE, hF, hG, hH, da int32
	var ab, bf, hI, bg, hJ, hK, az, bh, aA, hL, hM, hN, bi, hO, db, hP int32
	var dc, dd, ac, bj, bk, bl, de, hQ, df, bm, aB, aC, aD, bn, hR, ad int32
	var dg, dh, di, ae, L, N, O, P, Q, R, S, hS, hT, hU, bZ, dj int32
	var af, ag, ah, ai, T, aj, ak, al, hV, hW, b0, hX, hY, hZ, h0, h1 int32
	var h2, b1, h3, h4, h5, bo, b2, b3, h6, h7, h8, h9, ia, ib, ic, b4 int32
	var id, dk, ie, ig, b5, ih, dl, ii, ij, dm, dn, ik, il, im, in, io int32
	var ip, b6, iq, ir, is, it, iu, b7, iv, o, p, q, r, s, t, u int32
	var v, w, x, iw, ix, iy, iz, iA, iB, C, iC, iD, iE int32
	D = 0
	do = m.G1
	if do == 2 {
		goto z
	}
	i = l0
	bp = l1
	H = D
	b8 = D
	b9 = D
	U = D
	G = D
	c = D
	d = D
	bq = D
	e = D
A:
	dE = m.G1
	if dE == 2 {
		goto B
	}
	k = D
C:
	dL = m.G1
	if dL == 0 {
		goto D
	}
	aF = bp
	h = b8
	f = b9
E:
	dS = m.G1
	cd = 0
	if base.B2i32(dS == cd)|base.B2i32(k == cd) != 0 {
		goto F
	}
	g = bq
G:
	dV = m.G1
	if dV != 0 {
		goto H
	}
	aG = base.B2i32(h == 2)
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	bs = aG
K:
	dY = m.G1
	if dY == 0 {
		goto L
	}
	bt = bs
M:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(k == 1) != 0 {
		goto N
	}
	E = U
O:
	ex = m.G1
	if ex == 0 {
		goto P
	}
	V = bt
	aK = H
Q:
	eB = m.G1
	if eB == 0 {
		goto R
	}
	aM = aK
	an = E
	ao = G
S:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(k == 2) != 0 {
		goto T
	}
	aN = aM
U:
	eH = m.G1
	if eH == 0 {
		goto V
	}
	cs = V
	ct = aN
W:
	W = cs
	aO = ct
	aP = an
	aQ = ao
e:
	eJ = m.G1
	if eJ != 0 {
		goto X
	}
	cu = h + 16
	if W != 0 {
		goto Y
	}
	cv = cu
Z:
	cw = cu
	cx = cv
aa:
	aR = cw
	X = aP
	j = aQ
	aS = cx
j:
	eK = m.G1
	if eK == 0 {
		goto ab
	}
	l = aS
	aV = aR
ac:
	eO = m.G1
	if eO == 0 {
		goto ad
	}
	aW = h
	n = X
ae:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(k == 3) != 0 {
		goto af
	}
	z = aW
ag:
	fx = m.G1
	if fx == 0 {
		goto ah
	}
	bI = aV
ai:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(k == 4) != 0 {
		goto aj
	}
	at = bI
ak:
	f5 = m.G1
	if f5 == 0 {
		goto al
	}
am:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
	a2 = at
ao:
	f9 = m.G1
	if f9 == 0 {
		goto ap
	}
	au = a2
aq:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(k == 6) != 0 {
		goto ar
	}
	av = z
as:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(k == 7) != 0 {
		goto at
	}
	Y = j
au:
	gg = m.G1
	if gg == 0 {
		goto av
	}
	a3 = au
	J = av
	a4 = n
	bN = Y
aw:
	gi = m.G1
	if gi == 0 {
		goto ax
	}
	a5 = l
ay:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(k == 8) != 0 {
		goto az
	}
	A = bN
aA:
	gU = m.G1
	if gU == 0 {
		goto aB
	}
	cV = a5
	cW = a3
	Z = J
	K = a4
aC:
	B = cV
	cX = cW
	a9 = c
	bU = d
	ay = e
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = m.G1
	if g3 == 0 {
		goto aE
	}
	ba = cX
aF:
	g5 = m.G1
	if g5 == 0 {
		goto aG
	}
	bb = ba
	aa = bU
aH:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(k == 9) != 0 {
		goto aI
	}
	F = a9
aJ:
	hE = m.G1
	if hE == 0 {
		goto aK
	}
	ab = bb
	bf = ay
aL:
	hI = m.G1
	if hI == 0 {
		goto aM
	}
	az = F
	bh = aa
	aA = bf
aN:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(k == 10) != 0 {
		goto aO
	}
	bi = bh
aP:
	hO = m.G1
	if hO == 0 {
		goto aQ
	}
	dc = ab
	dd = bi
aR:
	ac = dc
	bj = az
	bk = dd
	bl = aA
f:
	if ac != 0 {
		goto aS
	}
	de = B + 16
aT:
	hQ = m.G1
	if hQ != 0 {
		goto aU
	}
	df = de
aV:
	bm = ac
	aB = bj
	aC = bk
	aD = bl
	bn = df
k:
	hR = m.G1
	if hR == 0 {
		goto aW
	}
	dh = bn
	di = bm
aX:
	ae = dh
	L = di
	N = Z
	O = K
	P = A
	Q = aB
	R = aC
	S = aD
b:
	hS = m.G1
	if hS == 0 {
		goto aY
	}
	dj = ae
aZ:
	af = dj
	ag = L
	ah = N
	ai = O
	T = P
	aj = Q
	ak = R
	al = S
c:
	hV = m.G1
	if hV == 0 {
		goto a0
	}
	b0 = af
a1:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(k == 11) != 0 {
		goto a2
	}
a3:
	iu = m.G1
	if iu == 0 {
		goto a4
	}
	b7 = T
l:
	iv = m.G1
	if iv == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 44
	ds = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	du = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = dt
	bp = dD
	H = du
	b8 = dv
	b9 = dw
	U = dx
	G = dy
	c = dz
	d = dA
	bq = dB
	e = dC
	goto A
a:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = x
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = w
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 44
	m.StepsLeft = b
	return 0
B:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	k = dK
	goto C
D:
	dM = m.G0
	aE = dM - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = bp
	if i&3 != 0 {
		goto a6
	}
	ca = i
a7:
	if ca == 0 {
		goto a8
	}
	br = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if dQ&8223 != 8194 {
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, uint32(br+68)))
	if dR != i {
		goto ba
	}
	cb = br
bb:
	cc = cb
bc:
	am = cc
d:
	aF = aE + 24
	h = am
	f = aE
	goto E
a6:
	ca = 0
	goto a7
a8:
	switch i {
	case 0:
		goto bd
	default:
		cc = 2
		goto bc
	case 2:
		goto be
	case 6:
	}
	dP = *(*int32)(unsafe.Add(a, _consts[63]))
	am = dP
	goto d
bd:
	dO = *(*int32)(unsafe.Add(a, _consts[64]))
	am = dO
	goto d
be:
	dN = *(*int32)(unsafe.Add(a, _consts[65]))
	am = dN
	goto d
a9:
	am = 2
	goto d
ba:
	cb = 2
	goto bb
F:
	m.StepsLeft = b - 1
	dT = Fn9969(m, aF)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = aF
		p = H
		q = h
		r = U
		s = G
		t = c
		u = d
		v = bq
		w = e
		x = 0
		goto a
	}
	g = dT
	goto G
H:
	aG = aF
	goto I
J:
	if aG != 0 {
		ae = aG
		L = H
		N = h
		O = U
		P = G
		Q = c
		R = d
		S = e
		goto b
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bs = base.B2i32(dX&1 == 0)
	goto K
L:
	if bs == 0 {
		goto bf
	}
bg:
	aR = H
	X = U
	j = G
	aS = h + 16
	goto j
bh:
	bt = ce
	goto M
bf:
	ce = *(*int32)(unsafe.Add(a, uint32(h+96)))
	if ce != 0 {
		goto bh
	}
	goto bg
N:
	bu = 0
	d0 = m.G1
	if d0 == 2 {
		goto bi
	}
	cg = bu
	ch = bu
bj:
	d7 = m.G1
	if d7 == 2 {
		goto bk
	}
	ci = bu
bl:
	ee = m.G1
	if ee == 0 {
		goto bm
	}
	aH = cg
	aI = ch
bn:
	eh = m.G1
	if eh == 0 {
		goto bo
	}
	aJ = aH
bp:
	ej = m.G1
	cl = 0
	if base.B2i32(ej == cl)|base.B2i32(ci == cl) != 0 {
		goto bq
	}
	cm = aJ
br:
	bv = cm
m:
	em = m.G1
	if em == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cp = 1
	ew = m.G1
	if ew == cp {
		o = bt
		p = H
		q = h
		r = U
		s = G
		t = c
		u = d
		v = g
		w = e
		x = cp
		goto a
	}
	E = co
	goto O
bi:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = d5
	ch = d6
	goto bj
bt:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aI
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	co = 0
	goto n
bk:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ci = ed
	goto bl
bm:
	ef = m.G0
	cj = ef - 16
	m.G0 = cj
	eg = *(*int32)(unsafe.Add(a, _consts[66]))
	aH = eg
	aI = cj
	goto bn
bo:
	if aH == 0 {
		goto bu
	}
	ei = *(*int32)(unsafe.Add(a, _consts[67]))
	if ei == 0 {
		bv = aH
		goto m
	}
	m.StepsLeft = b - 1
	ck = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ck
	aJ = ck
	goto bp
bu:
	bv = 28490368
	goto m
bq:
	m.StepsLeft = b - 1
	ek = Fn11147(m, aJ)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bt
	}
	cm = ek
	goto br
bs:
	m.G0 = aI + 16
	co = bv
	goto n
P:
	if E == 0 {
		goto o
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(E+72))))
	if ey != 0 {
		goto o
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(E+73))))
	if ez == 0 {
		aR = H
		X = E
		j = G
		aS = h + 16
		goto j
	}
o:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cq = 0
	V = cq
	aK = base.B2i32(eA&1 == cq)
	goto Q
R:
	if aK != 0 {
		W = V
		aO = aK
		aP = E
		aQ = G
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+96)))
	eC = base.B2i32(aL == 0)
	if aL == 0 {
		W = V
		aO = aL
		aP = E
		aQ = eC
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(E)))
	aM = aL
	an = eD
	ao = f + 16
	goto S
T:
	m.StepsLeft = b - 1
	eF = Fn9383(m, aM, an, ao)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = V
		p = aM
		q = h
		r = an
		s = ao
		t = c
		u = d
		v = g
		w = e
		x = 2
		goto a
	}
	aN = eF
	goto U
V:
	cr = base.B2i32(aN == 0)
	if aN == 0 {
		W = V
		aO = cr
		aP = an
		aQ = ao
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cs = eI
	ct = cr
	goto W
X:
	cw = aO
	cx = W
	goto aa
Y:
	cv = W
	goto Z
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(aS+44)))
	if aT == 2 {
		ae = aT
		L = aR
		N = h
		O = X
		P = j
		Q = c
		R = d
		S = e
		goto b
	}
	switch i {
	case 0:
		goto bv
	default:
		cy = 2
	case 2:
		goto bw
	case 6:
		goto bx
	}
by:
	aU = cy
p:
	cz = base.B2i32(aU != 2)
	if aU != 2 {
		ae = aT
		L = cz
		N = h
		O = X
		P = j
		Q = c
		R = d
		S = e
		goto b
	}
	l = aT
	aV = cz
	goto ac
bx:
	eN = *(*int32)(unsafe.Add(a, _consts[63]))
	cy = eN
	goto by
bv:
	eM = *(*int32)(unsafe.Add(a, _consts[64]))
	aU = eM
	goto p
bw:
	eL = *(*int32)(unsafe.Add(a, _consts[65]))
	aU = eL
	goto p
ad:
	if g != 0 {
		a3 = aV
		J = h
		a4 = X
		bN = j
		goto aw
	}
	eP = *(*int32)(unsafe.Add(a, _consts[68]))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aW = eQ
	n = eP
	goto ae
af:
	bw = 0
	eS = m.G1
	if eS == 2 {
		goto bz
	}
	by = aW
	cA = bw
	bz = bw
bA:
	e0 = m.G1
	if e0 == 2 {
		goto bB
	}
	aX = bw
bC:
	e7 = m.G1
	if e7 == 0 {
		goto bD
	}
	aY = by
	bA = cA
bE:
	e9 = m.G1
	cB = 0
	if base.B2i32(e9 == cB)|base.B2i32(aX == cB) != 0 {
		goto bF
	}
	aq = aY
bG:
	fc = m.G1
	if fc != 0 {
		goto bH
	}
	aZ = base.B2i32(aq&1 == 0)
bI:
	fd = m.G1
	if fd == 0 {
		goto bJ
	}
	bC = aq
bK:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(aX == 1) != 0 {
		goto bL
	}
bM:
	fg = m.G1
	if fg == 0 {
		goto bN
	}
	I = bC
bO:
	fh = m.G1
	if fh == 0 {
		goto bP
	}
bQ:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aX == 2) != 0 {
		goto bR
	}
bS:
	fl = m.G1
	if fl == 0 {
		goto bT
	}
	bD = I
q:
	fm = m.G1
	if fm == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fw = m.G1
	if fw == 1 {
		o = l
		p = aV
		q = aW
		r = n
		s = j
		t = c
		u = d
		v = g
		w = e
		x = 3
		goto a
	}
	z = cE
	goto ag
bz:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bx)))
	eY = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = eX
	cA = eZ
	bz = eY
	goto bA
g:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bG
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bE
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bF
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 12
	cE = 0
	goto r
bB:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aX = e6
	goto bC
bD:
	e8 = m.G0
	ap = e8 - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	aY = ap + 8 | 1
	bA = ap
	goto bE
bF:
	cC = 1
	m.StepsLeft = b - 1
	fa = Fn9451(m, 28472744, aY, cC)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == cC {
		bE = aY
		bF = bz
		bG = 0
		goto g
	}
	aq = fa
	goto bG
bH:
	aZ = bz
	goto bI
bJ:
	if aZ != 0 {
		I = aq
		goto bO
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq&-2)))
	if bB&255 == 14 {
		bD = bB
		goto q
	}
	bC = bB
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	cD = 1
	ff = m.G1
	if ff == cD {
		bE = bC
		bF = aZ
		bG = cD
		goto g
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	if I == 0 {
		goto s
	}
	if I&2 != 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(I)))
	if fi&31 == 20 {
		bD = I
		goto q
	}
s:
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		bE = I
		bF = aZ
		bG = 2
		goto g
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.G0 = bA + 16
	cE = bD
	goto r
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	cF = base.B2i32(i == 10)
	if i == 10 {
		af = l
		ag = cF
		ah = z
		ai = n
		T = j
		aj = c
		ak = d
		al = e
		goto c
	}
	bI = cF
	goto ai
aj:
	cG = 0
	fz = m.G1
	if fz == 2 {
		goto bV
	}
	ar = l
	bK = 158
	cH = cG
bW:
	fH = m.G1
	if fH == 2 {
		goto bX
	}
	cI = cG
bY:
	fO = m.G1
	if fO == 0 {
		goto bZ
	}
	as = cH
b0:
	fP = m.G1
	cJ = 0
	if base.B2i32(fP == cJ)|base.B2i32(cI == cJ) != 0 {
		goto b1
	}
	a0 = ar
b2:
	fS = m.G1
	if fS == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f4 = m.G1
	if f4 == 1 {
		o = l
		p = bI
		q = z
		r = n
		s = j
		t = c
		u = d
		v = g
		w = e
		x = 4
		goto a
	}
	at = bM
	goto ak
bV:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 12
	fD = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fF = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ar = fE
	bK = fF
	cH = fG
	goto bW
b4:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cK
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ar
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = as
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	bM = 0
	goto h
bX:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cI = fN
	goto bY
bZ:
	if ar != 0 {
		as = 0
		goto b0
	}
	bM = 1
	goto h
b1:
	cK = 0
	m.StepsLeft = b - 1
	fQ = Fn10825(m, ar, bK, cK)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto b4
	}
	a0 = fQ
	goto b2
b3:
	if a0 == 0 {
		a1 = as
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if cL == 0 {
		a1 = as
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if fT&15 == 7 {
		a1 = as
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = int32(uint32(fU)>>20) & 1
i:
	bM = a1
	goto h
al:
	if at != 0 {
		af = l
		ag = at
		ah = z
		ai = n
		T = j
		aj = c
		ak = d
		al = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	goto am
an:
	m.StepsLeft = b - 1
	f7 = Fn10834(m, i, 158, 2, f)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		o = l
		p = at
		q = z
		r = n
		s = j
		t = c
		u = d
		v = g
		w = e
		x = 5
		goto a
	}
	a2 = f7
	goto ao
ap:
	cM = base.B2i32(a2&-3 == 0)
	if a2&-3 == 0 {
		af = l
		ag = cM
		ah = z
		ai = n
		T = j
		aj = c
		ak = d
		al = e
		goto c
	}
	au = cM
	goto aq
ar:
	m.StepsLeft = b - 1
	gb = Fn9936(m, z)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		o = l
		p = au
		q = z
		r = n
		s = j
		t = c
		u = d
		v = g
		w = e
		x = 6
		goto a
	}
	av = gb
	goto as
at:
	m.StepsLeft = b - 1
	ge = Fn8082(m, l, i, av, n)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		o = l
		p = au
		q = av
		r = n
		s = j
		t = c
		u = d
		v = g
		w = e
		x = 7
		goto a
	}
	Y = ge
	goto au
av:
	gh = base.B2i32(Y == 0)
	if Y == 0 {
		af = gh
		ag = au
		ah = av
		ai = n
		T = Y
		aj = c
		ak = d
		al = e
		goto c
	}
	b7 = Y
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	gj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = gj
	a5 = f + 16
	goto ay
az:
	bO = 0
	gl = m.G1
	if gl == 2 {
		goto b5
	}
	bP = 3819
	bQ = a5
	bR = 3820
	a6 = bO
	cN = bO
b6:
	gw = m.G1
	if gw == 2 {
		goto b7
	}
	cO = bO
b8:
	gD = m.G1
	if gD == 0 {
		goto b9
	}
	a8 = cN
ca:
	gG = m.G1
	cP = 0
	if base.B2i32(gG == cP)|base.B2i32(cO == cP) != 0 {
		goto cb
	}
	cQ = a6
cc:
	gJ = m.G1
	if gJ == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gT = m.G1
	if gT == 1 {
		o = a5
		p = a3
		q = J
		r = a4
		s = bN
		t = c
		u = d
		v = g
		w = e
		x = 8
		goto a
	}
	A = cR
	goto aA
b5:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 20
	gq = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(aw)))
	gs = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	bP = gr
	bQ = gs
	bR = gt
	a6 = gu
	cN = gv
	goto b6
ce:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = a8
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 20
	cR = 0
	goto t
b7:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cO = gC
	goto b8
b9:
	gE = m.G0
	a7 = gE - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 0
	gF = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(a7))) = gF
	a8 = a7
	goto ca
cb:
	m.StepsLeft = b - 1
	gH = Fn5249(m, bP, bQ, bR, a6, a8)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto ce
	}
	cQ = gH
	goto cc
cd:
	m.G0 = a8 + 16
	cR = cQ
	goto t
aB:
	gV = base.B2i32(A == 0)
	if A == 0 {
		ae = gV
		L = a3
		N = J
		O = a4
		P = A
		Q = c
		R = d
		S = e
		goto b
	}
	cS = A + 20
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if gW&1 == 0 {
		goto cf
	}
	bS = cS
cg:
	gY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cT = 2
	gZ = *(*int32)(unsafe.Add(a, _consts[31]))
	if J == gZ {
		bT = cT
		goto u
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(J+88))))
	if cU == 0 {
		bT = cT
		goto u
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(J+52)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+cU<<2-4)))
	bT = g1
u:
	g2 = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	cV = gY
	cW = bS
	Z = g2
	K = bT
	goto aC
cf:
	gX = *(*int32)(unsafe.Add(a, uint32(cS)))
	bS = gX
	goto cg
aE:
	if B == Z {
		b7 = A
		goto l
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ba = base.B2i32(g4&1 == 0)
	goto aF
aG:
	if ba == 0 {
		goto ch
	}
	cY = ba
	cZ = bU
ci:
	bm = cY
	aB = a9
	aC = cZ
	aD = ay
	bn = B + 16
	goto k
cj:
	bb = bW
	aa = bV
	goto aH
ch:
	bV = B + 96
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW != 0 {
		goto cj
	}
	cY = bW
	cZ = bV
	goto ci
aI:
	bX = 0
	g7 = m.G1
	if g7 == 2 {
		goto ck
	}
	c1 = bX
	c2 = bX
cl:
	he = m.G1
	if he == 2 {
		goto cm
	}
	c3 = bX
cn:
	hl = m.G1
	if hl == 0 {
		goto co
	}
	bc = c1
	bd = c2
cp:
	ho = m.G1
	if ho == 0 {
		goto cq
	}
	be = bc
cr:
	hq = m.G1
	c6 = 0
	if base.B2i32(hq == c6)|base.B2i32(c3 == c6) != 0 {
		goto cs
	}
	c7 = be
ct:
	bY = c7
v:
	ht = m.G1
	if ht == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hD = m.G1
	if hD == 1 {
		o = B
		p = bb
		q = Z
		r = K
		s = A
		t = a9
		u = aa
		v = g
		w = ay
		x = 9
		goto a
	}
	F = c9
	goto aJ
ck:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(c0)))
	hd = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	c1 = hc
	c2 = hd
	goto cl
cv:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = be
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = bd
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 8
	c9 = 0
	goto w
cm:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	c3 = hk
	goto cn
co:
	hm = m.G0
	c4 = hm - 16
	m.G0 = c4
	hn = *(*int32)(unsafe.Add(a, _consts[66]))
	bc = hn
	bd = c4
	goto cp
cq:
	if bc == 0 {
		goto cw
	}
	hp = *(*int32)(unsafe.Add(a, _consts[67]))
	if hp == 0 {
		bY = bc
		goto v
	}
	m.StepsLeft = b - 1
	c5 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = c5
	be = c5
	goto cr
cw:
	bY = 28490368
	goto v
cs:
	m.StepsLeft = b - 1
	hr = Fn11147(m, be)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto cv
	}
	c7 = hr
	goto ct
cu:
	m.G0 = bd + 16
	c9 = bY
	goto w
aK:
	if F == 0 {
		goto x
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if hF != 0 {
		goto x
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	if hG == 0 {
		bm = bb
		aB = F
		aC = aa
		aD = ay
		bn = B + 16
		goto k
	}
x:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	da = 0
	ab = da
	bf = base.B2i32(hH&1 == da)
	goto aL
aM:
	if bf != 0 {
		ac = ab
		bj = F
		bk = aa
		bl = bf
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	hJ = base.B2i32(bg == 0)
	if bg == 0 {
		ac = ab
		bj = F
		bk = bg
		bl = hJ
		goto f
	}
	hK = *(*int32)(unsafe.Add(a, uint32(F)))
	az = hK
	bh = bg
	aA = f + 28
	goto aN
aO:
	m.StepsLeft = b - 1
	hM = Fn9383(m, bh, az, aA)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		o = B
		p = ab
		q = Z
		r = K
		s = A
		t = az
		u = bh
		v = g
		w = aA
		x = 10
		goto a
	}
	bi = hM
	goto aP
aQ:
	db = base.B2i32(bi == 0)
	if bi == 0 {
		ac = ab
		bj = az
		bk = db
		bl = aA
		goto f
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dc = hP
	dd = db
	goto aR
aS:
	de = ac
	goto aT
aU:
	df = B
	goto aV
aW:
	ad = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if ad == 0 {
		ae = ad
		L = bm
		N = Z
		O = K
		P = A
		Q = aB
		R = aC
		S = aD
		goto b
	}
	dg = base.B2i32(ad != K)
	if ad != K {
		B = ad
		cX = dg
		a9 = aB
		bU = aC
		ay = aD
		goto aD
	}
	dh = ad
	di = dg
	goto aX
aY:
	hT = base.B2i32(g == 0)
	if g == 0 {
		af = hT
		ag = L
		ah = N
		ai = O
		T = P
		aj = Q
		ak = R
		al = S
		goto c
	}
	if g&1 != 0 {
		goto cx
	}
	m.StepsLeft = b - 1
	hU = Fn9954(m, g)
	a = m.M
	b = m.StepsLeft
	bZ = hU
cy:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bZ
	dj = bZ
	goto aZ
cx:
	bZ = g<<8 | 14
	goto cy
a0:
	hW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b0 = hW
	goto a1
a2:
	hY = m.G1
	if hY == 2 {
		goto cz
	}
	bo = 25368000
	b2 = i
	b3 = b0
cA:
	h6 = m.G1
	if h6 == 2 {
		goto cB
	}
	b4 = 0
cC:
	id = m.G1
	dk = 0
	if base.B2i32(id == dk)|base.B2i32(b4 == dk) != 0 {
		goto cD
	}
	b5 = bo
cE:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(b4 == 1) != 0 {
		goto cF
	}
cG:
	ij = m.G1
	if ij == 0 {
		goto cH
	}
cI:
	it = m.G1
	if it == 1 {
		o = b0
		p = ag
		q = ah
		r = ai
		s = T
		t = aj
		u = ak
		v = g
		w = al
		x = 11
		goto a
	}
	goto a3
cz:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	h4 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	bo = h3
	b2 = h4
	b3 = h5
	goto cA
y:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = dn
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = dm
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b3
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	goto cI
cB:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	b4 = ic
	goto cC
cD:
	m.StepsLeft = b - 1
	ie = Fn9489(m, bo)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		dm = bo
		dn = 0
		goto y
	}
	b5 = ie
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn8079(m, b5, b2, b3)
	a = m.M
	b = m.StepsLeft
	dl = 1
	ii = m.G1
	if ii == dl {
		dm = b5
		dn = dl
		goto y
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.G0 = f + 32
	m.StepsLeft = b
	return b7
}
func Fn8297(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cu, cv, cw, cx, cy, e, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, f, bt, aO, K, L, E, bu, N, F, G, h, cK, cL, cM int32
	var cN, cO, cP, cQ, j, cR, cS, bv, cT, ah, O, cU, bw, cV, cW, bx int32
	var cX, by, P, i, cY, cZ, bz, bA, aP, H, ai, c0, W, bB, aQ, aR int32
	var aS, c1, bC, c2, c3, bD, X, c4, bE, bF, c5, bG, c6, c7, aT, c8 int32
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
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = cz
	bt = cI
	aO = cJ
	K = cA
	L = cB
	E = cC
	bu = cD
	N = cE
	F = cF
	G = cG
	h = cH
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
	cV = Fn8211(m, ah)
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
	bB = base.B2i32(W == 27855932)
	if W == 27855932 {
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
	Fn5076(m, ai, 27855932)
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
	bF = f + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = f + 8
	c6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if H&1 == 0 {
		goto ai
	}
	aT = bE
aj:
	c8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bG
	aj = O + 12
	k = c8
	c = aT
	Q = bF
	l = c5
	n = c6
	goto A
ai:
	c7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	aT = c7
	goto aj
B:
	m.StepsLeft = b - 1
	da = Fn8220(m, c, aj, l, n)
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
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	dJ = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	a8 = dI
	a9 = dJ
	goto av
aw:
	m.StepsLeft = b - 1
	dL = Fn9473(m, a8, ap, a7, a9)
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
	*(*int32)(unsafe.Add(a, _consts[70])) = 58
	ec = *(*int32)(unsafe.Add(a, _consts[71]))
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
	av = 27855868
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
	m.StepsLeft = b - 1
	cg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cg
	ex = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+328)))
	bo = ez
	bp = bn
	goto aL
aM:
	m.StepsLeft = b - 1
	eB = Fn5613(m, bo, bl, bm, av)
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
	eS = Fn7602(m, s)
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
	cp = *(*int32)(unsafe.Add(a, _consts[30]))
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
	eY = Fn8220(m, aE, 0, l, n)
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
	Fn5077(m, ag, 25248387)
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
func Fn8322(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dB, dC, dD, dE, dF, A, dG, dH, dI, dJ, dK, dL, dM, c, v int32
	var bD, bE, bF, bG, bH, dN, dO, dP, dQ, dR, dS, dT, e, dU, dV, bI int32
	var bJ, dW, dX, dY, bK, bL, aH, dZ, aI, bM, bN, d0, d1, bO, d2, bP int32
	var d3, ae, P, Q, af, R, d4, d5, d6, d, S, d7, T, d8, bQ, U int32
	var d9, ea, eb, ec, ed, ag, ee, ef, eg, eh, bR, bS, bT, bU, ei, ej int32
	var ek, el, em, en, eo, bV, ep, eq, aJ, bW, bX, bY, bZ, b0, er, aK int32
	var aL, aM, aN, aO, es, b1, aP, et, eu, ev, ew, ex, ey, ez, eA, ah int32
	var eB, eC, eD, eE, eF, b2, b3, ai, aj, w, eG, b4, eH, aQ, eI, eJ int32
	var eK, eL, eM, b5, eN, eO, b6, b7, eP, eQ, eR, eS, eT, eU, eV, aR int32
	var eW, eX, b8, eY, ak, H, eZ, al, e0, b9, e1, e2, ca, aS, aT, cb int32
	var e3, cc, B, e4, e5, e6, I, e7, e8, cd, aU, e9, ce, fa, fb, fc int32
	var cf, cg, fd, fe, ff, fg, fh, fi, ch, fj, fk, fl, ci, fm, fn, fo int32
	var cj, J, fp, aV, V, ck, cl, fq, fr, aW, fs, ft, aX, fu, cm, fv int32
	var aY, cn, am, aZ, a0, co, fw, an, fx, K, fy, x, cp, a1, cq, fz int32
	var fA, fB, a2, cr, cs, W, ct, C, fC, X, cu, Y, cv, ao, ap, fD int32
	var fE, a3, fF, fG, aq, fH, a4, a5, fI, Z, fJ, fK, fL, fM, fN, ar int32
	var fO, fP, fQ, fR, cw, cx, cy, cz, fS, fT, fU, fV, fW, fX, fY, a6 int32
	var fZ, f0, D, a7, cA, a8, cB, f1, as, f2, a9, f3, f4, at, cC, f5 int32
	var f, au, ba, aa, f6, cD, f7, f8, f9, cE, ga, cF, bb, bc, gb, gc int32
	var cG, gd, ge, cH, cI, cJ, gf, gg, gh, gi, gj, gk, av, gl, gm, gn int32
	var gp, gq, gr, gs, ab, ac, gt, cK, gu, gv, gw, bd, gx, aw, gy, cL int32
	var gz, gA, ax, gB, gC, cM, cN, ay, g, az, cO, cP, gD, be, gE, gF int32
	var gG, gH, gI, cQ, gJ, gK, cR, cS, gL, gM, gN, gO, gP, gQ, gR, bf int32
	var gS, gT, cT, gU, aA, L, gV, aB, gW, cU, gX, gY, cV, bg, bh, cW int32
	var gZ, cX, E, g0, g1, g2, N, g3, g4, cY, bi, g5, cZ, g6, g7, g8 int32
	var c0, c1, g9, ha, hb, hc, hd, he, c2, hf, hg, hh, hi, hj, hk, c3 int32
	var y, hl, bj, z, c4, c5, hm, hn, bk, ho, hp, bl, hq, c6, hr, O int32
	var c7, aC, bm, bn, c8, hs, aD, ht, c9, da, db, h, i, j, k, l int32
	var n, hu, bo, bp, bq, br, bs, bt, hv, dc, hw, hx, hy, hz, hA, dd int32
	var hB, hC, bu, aE, hD, hE, hF, hG, hH, hI, hJ, de, hK, hL, df, hM int32
	var dg, hN, hO, hP, hQ, hR, hS, hT, hU, dh, hV, hW, hX, hY, hZ, bv int32
	var bw, bx, by, bz, bA, h0, di, h1, h2, h3, h4, h5, dj, h6, h7, bB int32
	var aF, h8, h9, ia, ib, ic, id, ie, dk, ig, ih, dl, ii, dm, ij, ik int32
	var il, im, in, io, ip, iq, dn, ir, is, it, iu, iv, do, dp, dq, dr int32
	var ds, dt, iw, du, ix, iy, iz, iA, iB, dv, iC, iD, bC, aG, iE, iF int32
	var iG, iH, iI, iJ, iK, dw, iL, iM, dx, iN, dy, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, dz, iW, iX, iY, iZ, i0, o, p, q, r, s, t, u int32
	var i1, i2, i3, i4, i5, i6, F, i7, i8, i9 int32
	var dA, ad int64
	_ = gc
	G = 0
	dB = m.G1
	if dB == 2 {
		goto r
	}
	c = l0
	v = l1
	bD = G
	bE = G
	bF = G
	bG = G
	bH = G
s:
	dN = m.G1
	if dN == 2 {
		goto t
	}
	e = G
u:
	dU = m.G1
	if dU == 0 {
		goto v
	}
	ae = bD
	P = bE
	Q = bF
	af = bG
	R = bH
w:
	d4 = m.G1
	if d4 == 0 {
		goto x
	}
	d = v
	S = ae
y:
	d7 = m.G1
	if d7 == 0 {
		goto z
	}
	T = af
A:
	d8 = m.G1
	bQ = 0
	if base.B2i32(d8 == bQ)|base.B2i32(e == bQ) != 0 {
		goto B
	}
C:
	eF = m.G1
	if eF == 0 {
		goto D
	}
	ai = S
	aj = P
	w = Q
E:
	eG = m.G1
	if ai != 0 {
		goto F
	}
	b4 = 1
G:
	if b4 != 0 {
		goto H
	}
	J = aj
I:
	fp = m.G1
	if fp == 0 {
		goto J
	}
	cs = ai
	W = J
	ct = w
	C = T
K:
	fC = m.G1
	if fC == 0 {
		goto L
	}
	a4 = cs
	a5 = ct
M:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	gq = m.G1
	if gq == 0 {
		goto P
	}
	ab = a4
	ac = a5
Q:
	gt = m.G1
	if ab != 0 {
		goto R
	}
	cK = 1
S:
	if cK != 0 {
		goto T
	}
	aw = ab
U:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	ax = aw
W:
	gB = m.G1
	gC = m.G1
	if gC != 0 {
		goto X
	}
	cM = d + 24
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ay = cN
	g = cM
	az = d + 8
	cO = base.B2i32(cN != 1)
Y:
	if cO != 0 {
		goto Z
	}
	cP = 1
aa:
	if cP != 0 {
		goto ab
	}
	y = ay
ac:
	hl = m.G1
	if hl == 0 {
		goto ad
	}
	c9 = d
	da = ax
	db = az
ae:
	h = c
	i = c9
	j = da
	k = y
	l = g
	n = db
b:
	hu = m.G1
	if hu == 0 {
		goto af
	}
	bo = h
	bp = i
	bq = j
	br = k
	bs = l
	bt = n
ag:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	hZ = m.G1
	if hZ == 0 {
		goto aj
	}
	bv = bo
	bw = bp
	bx = bq
	by = br
	bz = bs
	bA = bt
ak:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
am:
	iv = m.G1
	if iv == 0 {
		goto an
	}
	do = bv
	dp = bw
	dq = bx
	dr = by
	ds = bz
	dt = bA
ao:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
aq:
	i0 = m.G1
	if i0 == 0 {
		goto ar
	}
	m.StepsLeft = b
	return
r:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 28
	dF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = dG
	v = dM
	bD = dH
	bE = dI
	bF = dJ
	bG = dK
	bH = dL
	goto s
a:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = u
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = R
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 28
	m.StepsLeft = b
	return
t:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	e = dT
	goto u
v:
	dV = m.G0
	bI = dV - 16
	m.G0 = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[30]))
	if bJ != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(v))) = c + 160
	bK = c + 164
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(v+4))) = bL
	*(*int32)(unsafe.Add(a, uint32(bL))) = v
	*(*int32)(unsafe.Add(a, uint32(bK))) = v
	aH = c + 168
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = dZ + 1
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
	bM = 0
	bN = base.B2i32(aI == bM)
	if bN == bM {
		goto au
	}
	bP = aI
av:
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ae = base.B2i32(d3 != 1)
	P = bP
	Q = c - -64
	af = bN
	R = bI
	goto w
as:
	dW = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+12)))
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(dX+320))) = uint8(dY)
	goto at
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+12)))
	bO = d1 + 320
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(d2)
	bP = bO
	goto av
x:
	if ae != 0 {
		h = c
		i = v
		j = ae
		k = P
		l = Q
		n = af
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[29]))
	d6 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	d = d6
	S = d5
	goto y
z:
	if S != 0 {
		cs = S
		W = P
		ct = Q
		C = af
		goto K
	}
	T = d + 8
	goto A
B:
	U = 0
	d9 = m.G1
	if d9 == 2 {
		goto aw
	}
	bR = U
	bS = U
	bT = U
	bU = U
ax:
	ei = m.G1
	if ei == 2 {
		goto ay
	}
	bV = U
az:
	ep = m.G1
	if ep == 0 {
		goto aA
	}
	aL = bR
	aM = bS
	aN = bT
	aO = bU
aB:
	es = m.G1
	b1 = 0
	if base.B2i32(es == b1)|base.B2i32(bV == b1) != 0 {
		goto aC
	}
aD:
	eu = m.G1
	if eu == 0 {
		goto aE
	}
f:
	eE = m.G1
	if eE == 1 {
		o = c
		p = d
		q = S
		r = P
		s = Q
		t = T
		u = 0
		goto a
	}
	goto C
aw:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	ef = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bR = eh
	bS = ee
	bT = ef
	bU = eg
	goto ax
aF:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = aP
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aM
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aL
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	goto f
ay:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bV = eo
	goto az
aA:
	eq = m.G0
	aJ = eq - 16
	m.G0 = aJ
	bW = *(*int32)(unsafe.Add(a, _consts[28]))
	bX = *(*int32)(unsafe.Add(a, _consts[29]))
	if bX != 0 {
		aK = bX
		goto g
	}
	m.StepsLeft = b - 1
	bY = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	if b0 == bZ {
		aK = bZ
		goto g
	}
	er = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	aK = er
g:
	aL = bW
	aM = bW + 48
	aN = aJ
	aO = aK
	goto aB
aC:
	aP = 0
	m.StepsLeft = b - 1
	Fn11437(m, aO, aL, aP, aP, aM)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto aF
	}
	goto aD
aE:
	m.G0 = aN + 16
	goto f
D:
	b2 = d + 24
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ai = base.B2i32(b3 != 1)
	aj = b3
	w = b2
	goto E
F:
	b4 = eG
	goto G
H:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 1) != 0 {
		goto aG
	}
aH:
	fn = m.G1
	if fn != 0 {
		goto aI
	}
	fo = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = fo
aJ:
	J = cj
	goto I
aG:
	aQ = 0
	eI = m.G1
	if eI == 2 {
		goto aK
	}
	b6 = aQ
	b7 = aQ
aL:
	eP = m.G1
	if eP == 2 {
		goto aM
	}
	aR = aQ
aN:
	eW = m.G1
	if eW == 0 {
		goto aO
	}
	ak = b6
	H = b7
aP:
	eZ = m.G1
	if eZ == 0 {
		goto aQ
	}
	al = ak
aR:
	e0 = m.G1
	b9 = 0
	if base.B2i32(e0 == b9)|base.B2i32(aR == b9) != 0 {
		goto aS
	}
aT:
	e2 = m.G1
	if e2 == 0 {
		goto aU
	}
	cc = al
aV:
	B = cc
h:
	e4 = m.G1
	if e4 == 0 {
		goto aW
	}
	I = B
c:
	e7 = m.G1
	if e7 != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	e8 = Fn5582(m, I)
	a = m.M
	b = m.StepsLeft
	cd = e8
aY:
	aU = cd
aZ:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(aR == 1) != 0 {
		goto a0
	}
a1:
	fb = m.G1
	if fb == 0 {
		goto a2
	}
i:
	ci = 1
	fm = m.G1
	if fm == ci {
		o = c
		p = d
		q = ai
		r = aj
		s = w
		t = T
		u = ci
		goto a
	}
	goto aH
aK:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(b5)))
	eO = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b6 = eN
	b7 = eO
	goto aL
j:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = cg
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cf
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = H
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	goto i
aM:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	aR = eV
	goto aN
aO:
	eX = m.G0
	b8 = eX - 16
	m.G0 = b8
	eY = *(*int32)(unsafe.Add(a, _consts[29]))
	ak = eY
	H = b8
	goto aP
aQ:
	if ak != 0 {
		B = ak
		goto h
	}
	al = H + 8
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn11436(m, al)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		cf = al
		cg = 0
		goto j
	}
	goto aT
aU:
	ca = *(*int32)(unsafe.Add(a, _consts[29]))
	if ca != 0 {
		B = ca
		goto h
	}
	m.StepsLeft = b - 1
	aS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aS
	aT = 0
	if aS == aT {
		I = aT
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	if cb == 0 {
		I = aT
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	cc = e3
	goto aV
aW:
	if B == 0 {
		I = B
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[49]))
	if e5 != 0 {
		I = B
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B+328)))
	aU = e6
	goto aZ
aX:
	cd = I
	goto aY
a0:
	m.StepsLeft = b - 1
	Fn5648(m, aU)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fa = m.G1
	if fa == ce {
		cf = aU
		cg = ce
		goto j
	}
	goto a1
a2:
	fc = *(*int32)(unsafe.Add(a, _consts[29]))
	if fc == 0 {
		goto a3
	}
a4:
	m.G0 = H + 16
	goto i
a3:
	m.StepsLeft = b - 1
	Fn11440(m, H+8)
	a = m.M
	b = m.StepsLeft
	goto a4
aI:
	cj = aj
	goto aJ
J:
	aV = c + 268
	*(*int32)(unsafe.Add(a, uint32(aV))) = T
	V = d + 12
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(c+272))) = ck
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	cl = c + 324
	fq = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fq == 0 {
		goto a5
	}
a6:
	aX = c + 264
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fu == 3 {
		bo = c
		bp = d
		bq = aX
		br = J
		bs = w
		bt = V
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 2
	cm = d + 28
	fv = *(*int32)(unsafe.Add(a, uint32(cm)))
	aY = fv + 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aY
	cn = *(*int32)(unsafe.Add(a, _consts[29]))
	if cn == 0 {
		goto a7
	}
	co = cn
a8:
	fw = *(*int32)(unsafe.Add(a, uint32(c+328)))
	an = co + 332
	fx = *(*int32)(unsafe.Add(a, uint32(an)))
	if fw != fx {
		K = an
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	K = an
d:
	fy = *(*int32)(unsafe.Add(a, _consts[29]))
	if fy != 0 {
		h = c
		i = K
		j = aY
		k = J
		l = w
		n = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	cp = x + 48
	a1 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(x+44)))
	fz = *(*int32)(unsafe.Add(a, uint32(x+184)))
	if cq != fz {
		a2 = a1
		goto k
	}
	fA = *(*int32)(unsafe.Add(a, uint32(x+188)))
	if fA != a1 {
		a2 = a1
		goto k
	}
	m.StepsLeft = b - 1
	Fn10052(m, x, cq)
	a = m.M
	b = m.StepsLeft
	fB = *(*int32)(unsafe.Add(a, uint32(x+48)))
	a2 = fB
k:
	cr = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr
	if cr == 0 {
		goto a9
	}
ba:
	h = c
	i = K
	j = aY
	k = J
	l = w
	n = V
	goto b
a5:
	fr = m.G0
	aW = fr - 16
	m.G0 = aW
	fs = *(*int32)(unsafe.Add(a, _consts[29]))
	if fs == 0 {
		goto bb
	}
bc:
	m.G0 = aW + 16
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	goto a6
bb:
	m.StepsLeft = b - 1
	ft = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = ft
	goto bc
a7:
	am = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = am
	if am == 0 {
		K = am
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if aZ == 0 {
		K = aZ
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if a0 == 0 {
		K = a0
		goto d
	}
	co = a0
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(x+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, x+40)
	a = m.M
	b = m.StepsLeft
	goto ba
L:
	X = d + 24
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if cu != 0 {
		a4 = X
		a5 = cu
		goto M
	}
	Y = c + 268
	*(*int32)(unsafe.Add(a, uint32(Y))) = d + 8
	cv = d + 12
	ao = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(c+272))) = ao
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Y
	*(*int32)(unsafe.Add(a, uint32(cv))) = Y
	ap = c + 324
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if fD == 0 {
		goto bd
	}
be:
	aq = c + 264
	fH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fH == 3 {
		bv = aq
		bw = ap
		bx = X
		by = ao
		bz = Y
		bA = C
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	h = aq
	i = ap
	j = X
	k = ao
	l = Y
	n = C
	goto b
bd:
	fE = m.G0
	a3 = fE - 16
	m.G0 = a3
	fF = *(*int32)(unsafe.Add(a, _consts[29]))
	if fF == 0 {
		goto bf
	}
bg:
	m.G0 = a3 + 16
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto be
bf:
	m.StepsLeft = b - 1
	fG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = fG
	goto bg
N:
	Z = 0
	fJ = m.G1
	if fJ == 2 {
		goto bh
	}
	cw = Z
	cx = Z
	cy = Z
	cz = Z
bi:
	fS = m.G1
	if fS == 2 {
		goto bj
	}
	a6 = Z
bk:
	fZ = m.G1
	if fZ == 0 {
		goto bl
	}
	f = cw
	au = cx
	ba = cy
	aa = cz
bm:
	f6 = m.G1
	cD = 0
	if base.B2i32(f6 == cD)|base.B2i32(a6 == cD) != 0 {
		goto bn
	}
bo:
	f8 = m.G1
	if f8 == 0 {
		goto bp
	}
	bb = au
	bc = aa
bq:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(a6 == 1) != 0 {
		goto br
	}
bs:
	ge = m.G1
	if ge == 0 {
		goto bt
	}
l:
	gp = m.G1
	if gp == 1 {
		o = c
		p = d
		q = a4
		r = W
		s = a5
		t = C
		u = 2
		goto a
	}
	goto O
bh:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)))
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cw = fO
	cx = fP
	cy = fR
	cz = fQ
	goto bi
m:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = cJ
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(av))) = f
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ba
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	goto l
bj:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	a6 = fY
	goto bk
bl:
	f0 = m.G0
	D = f0 + -64
	m.G0 = D
	a7 = 0
	cA = *(*int32)(unsafe.Add(a, _consts[29]))
	if cA == a7 {
		goto bu
	}
	as = cA
bv:
	if as != 0 {
		goto bw
	}
bx:
	a9 = as
n:
	m.StepsLeft = b - 1
	f3 = Fn5582(m, a9)
	a = m.M
	b = m.StepsLeft
	at = f3
by:
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 2800
	cC = at + 16
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(cC))))
	f = D
	au = at
	ba = f5
	aa = cC
	goto bm
bz:
	f4 = *(*int32)(unsafe.Add(a, uint32(as+328)))
	at = f4
	goto by
bu:
	m.StepsLeft = b - 1
	a8 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a8
	if a8 == 0 {
		a9 = a7
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	if cB == 0 {
		a9 = a7
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	as = f1
	goto bv
bw:
	f2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if f2 == 0 {
		goto bz
	}
	goto bx
bn:
	m.StepsLeft = b - 1
	Fn5648(m, au)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		cH = au
		cI = aa
		cJ = 0
		goto m
	}
	goto bo
bp:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	cE = 32
	ga = f9 | cE
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(ga)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(base.B2i32(ba&cE == 0))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ad
	cF = f + 4
	bb = cF
	bc = cF
	goto bq
br:
	m.StepsLeft = b - 1
	gc = Fn5254(m, 2801, bb, 2802, bc)
	a = m.M
	b = m.StepsLeft
	cG = 1
	gd = m.G1
	if gd == cG {
		cH = bb
		cI = bc
		cJ = cG
		goto m
	}
	goto bs
bt:
	m.G0 = f - -64
	goto l
P:
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	gr = *(*int32)(unsafe.Add(a, _consts[72]))
	gs = *(*int32)(unsafe.Add(a, _consts[73]))
	ab = gs
	ac = gr
	goto Q
R:
	cK = gt
	goto S
T:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(e == 3) != 0 {
		goto bA
	}
	bd = ab
bB:
	gx = m.G1
	if gx == 0 {
		goto bC
	}
bD:
	aw = bd
	goto U
bA:
	m.StepsLeft = b - 1
	gv = Fn9946(m, 25287884, 10)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		o = c
		p = d
		q = ab
		r = W
		s = ac
		t = C
		u = 3
		goto a
	}
	bd = gv
	goto bB
bC:
	*(*int32)(unsafe.Add(a, _consts[73])) = bd
	goto bD
V:
	cL = 0
	m.StepsLeft = b - 1
	gz = Fn10834(m, ac, aw, cL, cL)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		o = c
		p = d
		q = aw
		r = W
		s = ac
		t = C
		u = 4
		goto a
	}
	ax = gz
	goto W
X:
	ay = W
	g = ac
	az = C
	cO = ax
	goto Y
Z:
	cP = gB
	goto aa
ab:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(e == 5) != 0 {
		goto bE
	}
bF:
	hj = m.G1
	if hj != 0 {
		goto bG
	}
	hk = *(*int32)(unsafe.Add(a, uint32(g)))
	c3 = hk
bH:
	y = c3
	goto ac
bE:
	be = 0
	gE = m.G1
	if gE == 2 {
		goto bI
	}
	cR = be
	cS = be
bJ:
	gL = m.G1
	if gL == 2 {
		goto bK
	}
	bf = be
bL:
	gS = m.G1
	if gS == 0 {
		goto bM
	}
	aA = cR
	L = cS
bN:
	gV = m.G1
	if gV == 0 {
		goto bO
	}
	aB = aA
bP:
	gW = m.G1
	cU = 0
	if base.B2i32(gW == cU)|base.B2i32(bf == cU) != 0 {
		goto bQ
	}
bR:
	gY = m.G1
	if gY == 0 {
		goto bS
	}
	cX = aB
bT:
	E = cX
o:
	g0 = m.G1
	if g0 == 0 {
		goto bU
	}
	N = E
e:
	g3 = m.G1
	if g3 != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	g4 = Fn5582(m, N)
	a = m.M
	b = m.StepsLeft
	cY = g4
bW:
	bi = cY
bX:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bf == 1) != 0 {
		goto bY
	}
bZ:
	g7 = m.G1
	if g7 == 0 {
		goto b0
	}
p:
	hi = m.G1
	if hi == 1 {
		o = c
		p = d
		q = ax
		r = ay
		s = g
		t = az
		u = 5
		goto a
	}
	goto bF
bI:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 8
	gI = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	cR = gJ
	cS = gK
	goto bJ
q:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = c1
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c0
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = L
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 8
	goto p
bK:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bf = gR
	goto bL
bM:
	gT = m.G0
	cT = gT - 16
	m.G0 = cT
	gU = *(*int32)(unsafe.Add(a, _consts[29]))
	aA = gU
	L = cT
	goto bN
bO:
	if aA != 0 {
		E = aA
		goto o
	}
	aB = L + 8
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn11436(m, aB)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		c0 = aB
		c1 = 0
		goto q
	}
	goto bR
bS:
	cV = *(*int32)(unsafe.Add(a, _consts[29]))
	if cV != 0 {
		E = cV
		goto o
	}
	m.StepsLeft = b - 1
	bg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bg
	bh = 0
	if bg == bh {
		N = bh
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bg+28)))
	if cW == 0 {
		N = bh
		goto e
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cW+12)))
	cX = gZ
	goto bT
bU:
	if E == 0 {
		N = E
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[49]))
	if g1 != 0 {
		N = E
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(E+328)))
	bi = g2
	goto bX
bV:
	cY = N
	goto bW
bY:
	m.StepsLeft = b - 1
	Fn5648(m, bi)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	g6 = m.G1
	if g6 == cZ {
		c0 = bi
		c1 = cZ
		goto q
	}
	goto bZ
b0:
	g8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if g8 == 0 {
		goto b1
	}
b2:
	m.G0 = L + 16
	goto p
b1:
	m.StepsLeft = b - 1
	Fn11440(m, L+8)
	a = m.M
	b = m.StepsLeft
	goto b2
bG:
	c3 = ay
	goto bH
ad:
	bj = c + 268
	*(*int32)(unsafe.Add(a, uint32(bj))) = az
	z = d + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c+272))) = c4
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = bj
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	c5 = c + 324
	hm = *(*int32)(unsafe.Add(a, uint32(c5)))
	if hm == 0 {
		goto b3
	}
b4:
	bl = c + 264
	hq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if hq == 3 {
		do = c
		dp = d
		dq = bl
		dr = y
		ds = g
		dt = z
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = 2
	c6 = d + 28
	hr = *(*int32)(unsafe.Add(a, uint32(c6)))
	O = hr + 1
	*(*int32)(unsafe.Add(a, uint32(c6))) = O
	c7 = *(*int32)(unsafe.Add(a, _consts[29]))
	if c7 == 0 {
		goto b5
	}
	c8 = c7
b6:
	hs = *(*int32)(unsafe.Add(a, uint32(c+328)))
	aD = c8 + 332
	ht = *(*int32)(unsafe.Add(a, uint32(aD)))
	if hs != ht {
		h = c
		i = aD
		j = O
		k = y
		l = g
		n = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	c9 = aD
	da = O
	db = z
	goto ae
b3:
	hn = m.G0
	bk = hn - 16
	m.G0 = bk
	ho = *(*int32)(unsafe.Add(a, _consts[29]))
	if ho == 0 {
		goto b7
	}
b8:
	m.G0 = bk + 16
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	goto b4
b7:
	m.StepsLeft = b - 1
	hp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = hp
	goto b8
b5:
	aC = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aC
	if aC == 0 {
		h = c
		i = aC
		j = O
		k = y
		l = g
		n = z
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	if bm == 0 {
		h = c
		i = bm
		j = O
		k = y
		l = g
		n = z
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	if bn == 0 {
		h = c
		i = bn
		j = O
		k = y
		l = g
		n = z
		goto b
	}
	c8 = bn
	goto b6
af:
	m.G0 = R + 16
	m.StepsLeft = b
	return
ah:
	dc = 0
	hw = m.G1
	if hw == 2 {
		goto b9
	}
	bu = 25272528
	aE = dc
ca:
	hD = m.G1
	if hD == 2 {
		goto cb
	}
	de = dc
cc:
	hK = m.G1
	if hK == 0 {
		goto cd
	}
ce:
	hM = m.G1
	dg = 0
	if base.B2i32(hM == dg)|base.B2i32(de == dg) != 0 {
		goto cf
	}
cg:
	hO = m.G1
	if hO == 0 {
		goto ch
	}
ci:
	hY = m.G1
	if hY == 1 {
		o = bo
		p = bp
		q = bq
		r = br
		s = bs
		t = bt
		u = 6
		goto a
	}
	goto ai
b9:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 8
	hA = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(dd)))
	hC = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	bu = hB
	aE = hC
	goto ca
cj:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bu
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = aE
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 8
	goto ci
cb:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	de = hJ
	goto cc
cd:
	hL = m.G0
	df = hL - 16
	m.G0 = df
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = aE
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5064(m, bu, aE)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto cj
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	di = 0
	h1 = m.G1
	if h1 == 2 {
		goto ck
	}
	bB = 25272528
	aF = di
cl:
	h8 = m.G1
	if h8 == 2 {
		goto cm
	}
	dk = di
cn:
	ig = m.G1
	if ig == 0 {
		goto co
	}
cp:
	ii = m.G1
	dm = 0
	if base.B2i32(ii == dm)|base.B2i32(dk == dm) != 0 {
		goto cq
	}
cr:
	ik = m.G1
	if ik == 0 {
		goto cs
	}
ct:
	iu = m.G1
	if iu == 1 {
		o = bv
		p = bw
		q = bx
		r = by
		s = bz
		t = bA
		u = 7
		goto a
	}
	goto am
ck:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 8
	h5 = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	h7 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	bB = h6
	aF = h7
	goto cl
cu:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = 0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bB
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = aF
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 8
	goto ct
cm:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	dk = ie
	goto cn
co:
	ih = m.G0
	dl = ih - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = aF
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn5064(m, bB, aF)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		goto cu
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	du = 0
	ix = m.G1
	if ix == 2 {
		goto cv
	}
	bC = 25272528
	aG = du
cw:
	iE = m.G1
	if iE == 2 {
		goto cx
	}
	dw = du
cy:
	iL = m.G1
	if iL == 0 {
		goto cz
	}
cA:
	iN = m.G1
	dy = 0
	if base.B2i32(iN == dy)|base.B2i32(dw == dy) != 0 {
		goto cB
	}
cC:
	iP = m.G1
	if iP == 0 {
		goto cD
	}
cE:
	iZ = m.G1
	if iZ == 1 {
		o = do
		p = dp
		q = dq
		r = dr
		s = ds
		t = dt
		u = 8
		goto a
	}
	goto aq
cv:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 8
	iB = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(dv)))
	iD = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	bC = iC
	aG = iD
	goto cw
cF:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bC
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = aG
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	goto cE
cx:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	dw = iK
	goto cy
cz:
	iM = m.G0
	dx = iM - 16
	m.G0 = dx
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = aG
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn5064(m, bC, aG)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		goto cF
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, dx, dy, dz, dA, dB, u, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var f, r, bI, aE, bJ, aF, aG, aH, aI, dL, dM, dN, dO, dP, dQ, dR int32
	var e, dS, bK, bL, c, aJ, dT, bM, aK, dU, dV, dW, dX, dY, bN, dZ int32
	var d0, aL, aM, d1, d2, d3, d4, d5, d6, d7, aN, d8, bO, d9, ea, aO int32
	var eb, ec, bP, ed, H, ee, bQ, bR, ef, eg, eh, ei, ej, ek, bS, el int32
	var em, en, bT, eo, I, ep, P, aP, bU, bV, bW, aQ, eq, er, bX, es int32
	var aR, aS, J, ae, s, t, et, eu, bY, ev, v, ew, ex, bZ, ey, ez int32
	var eA, eB, eC, b0, eD, eE, af, b1, eF, eG, aT, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, b2, eP, eQ, b3, eR, eS, eT, eU, eV, eW, eX, b4, eY int32
	var eZ, e0, b5, e1, K, e2, b6, ag, Q, e3, e4, e5, e6, ah, e7, aU int32
	var e8, b7, aV, aW, b8, e9, R, fa, fb, ai, fc, aj, fd, aX, fe, b9 int32
	var aY, ff, ca, fg, fh, d, fi, cb, fj, w, C, S, fk, cc, fl, fm int32
	var fn, ak, fo, fp, fq, fr, aZ, fs, al, ft, fu, T, cd, fv, fw, fx int32
	var a0, fy, a1, fz, a2, fA, fB, fC, fD, fE, ce, fF, fG, a3, a4, fH int32
	var fI, fJ, fK, fL, fM, fN, a5, fO, cf, fP, fQ, a6, fR, fS, cg, fT int32
	var L, fU, ch, ci, fV, fW, fX, fY, fZ, f0, cj, f1, f2, f3, ck, f4 int32
	var a7, f5, U, a8, cl, cm, cn, a9, co, f6, cp, cq, f7, cr, ba, am int32
	var bb, x, N, an, D, f8, f9, ga, A, gb, gc, cs, gd, ge, gf, gg int32
	var gh, ct, gi, gj, ao, cu, gk, gl, bc, gm, gn, gp, gq, gr, gs, gt int32
	var gu, cv, gv, gw, cw, gx, gy, gz, gA, gB, gC, gD, cx, gE, gF, gG int32
	var cy, gH, E, gI, V, gJ, gK, ap, gL, W, gM, gN, gO, gP, gQ, aq int32
	var gR, gS, gT, gU, X, cz, cA, cB, gV, gW, gX, gY, gZ, g0, g1, cC int32
	var g2, g3, cD, cE, cF, cG, g4, cH, cI, cJ, g5, g6, g7, bd, cK, be int32
	var bf, bg, cL, cM, bh, g8, cN, g9, ha, hb, hc, hd, he, hf, hg, ar int32
	var hh, hi, hj, cO, hk, bi, hl, hm, as, bj, hn, cP, at, bk, ho, hp int32
	var hq, bl, hr, hs, ht, cQ, cR, cS, cT, F, au, bm, av, hu, hv, bn int32
	var hw, cU, bo, bp, cV, hx, Y, hy, hz, aw, hA, bq, hB, br, hC, cW int32
	var bs, ax, B, G, Z, ay, az, aa, hD, hE, O, hF, ab, hG, hH, hI int32
	var hJ, hK, aA, hL, hM, hN, hO, ac, cX, cY, cZ, hP, hQ, hR, hS, hT int32
	var hU, hV, c0, hW, hX, c1, c2, c3, c4, hY, c5, c6, c7, hZ, h0, h1 int32
	var bt, c8, bu, bv, bw, c9, da, bx, h2, db, h3, h4, h5, h6, h7, h8 int32
	var h9, ia, aB, ib, ic, id, dc, ie, aC, ig, ih, by, ii, dd, bz, bA int32
	var de, ij, ad, ik, il, aD, im, in, bB, io, df, ip, iq, ir, is, it int32
	var iu, iv, iw, bC, ix, iy, iz, iA, iB, iC, iD, dg, iE, dh, iF, bD int32
	var iG, di, dj, iH, iI, iJ, iK, iL, iM, iN, dk, iO, iP, iQ, iR, iS int32
	var iT, iU, dl, dm, dn, do, bE, dp, dq, bF, dr, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, bG, i3, i4, i5, i6, i7, i8, i9, ds, ja, dt, jb, bH int32
	var jc, du, dv, jd, je, jf, jg, jh, ji, jj, dw, jk, jl, jm, jn, jo int32
	var jp, jq, g, h, i, j, k, l, n, o, p, q, jr, js, jt, ju int32
	var jv, jw, y, jx, jy, jz int32
	z = 0
	dx = m.G1
	if dx == 2 {
		goto p
	}
	f = l0
	r = l1
	bI = z
	aE = z
	bJ = z
	aF = z
	aG = z
	aH = z
	aI = z
q:
	dL = m.G1
	if dL == 2 {
		goto r
	}
	e = z
s:
	dS = m.G1
	if dS == 0 {
		goto t
	}
	c = bI
	aJ = bJ
u:
	dT = m.G1
	bM = 0
	if base.B2i32(dT == bM)|base.B2i32(e == bM) != 0 {
		goto v
	}
	I = aJ
w:
	ep = m.G1
	if ep == 0 {
		goto x
	}
	aS = aE
	J = aF
	ae = aG
	s = aH
	t = aI
y:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	v = aS
A:
	ew = m.G1
	if ew == 0 {
		goto B
	}
C:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	K = ae
E:
	e2 = m.G1
	if e2 == 0 {
		goto F
	}
	ag = I
	Q = J
G:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	e5 = m.G1
	if e5 == 0 {
		goto J
	}
	aY = ag
K:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	d = Q
M:
	fi = m.G1
	if fi == 0 {
		goto N
	}
	w = v
	C = aY
	S = K
O:
	fk = m.G1
	if S != 0 {
		goto P
	}
	cc = 1
Q:
	if cc != 0 {
		goto R
	}
	al = S
S:
	ft = m.G1
	fu = m.G1
	if fu != 0 {
		goto T
	}
	T = base.B2i32(w == 0)
U:
	if T != 0 {
		goto V
	}
	cd = 1
W:
	if cd != 0 {
		goto X
	}
	a1 = T
Y:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
	a7 = a1
aa:
	f5 = m.G1
	if f5 == 0 {
		goto ab
	}
	am = r
	bb = w
	x = a7
	N = al
	an = s
	D = t
ac:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
	A = bb
ae:
	gb = m.G1
	if gb == 0 {
		goto af
	}
ag:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 10) != 0 {
		goto ah
	}
	E = am
ai:
	gI = m.G1
	if gI != 0 {
		goto aj
	}
	V = base.B2i32(E == 0)
ak:
	gJ = m.G1
	if gJ == 0 {
		goto al
	}
	ap = f
am:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 11) != 0 {
		goto an
	}
	bi = V
ao:
	hl = m.G1
	if hl == 0 {
		goto ap
	}
	as = ap
	bj = bi
aq:
	hn = m.G1
	if hn == 0 {
		goto ar
	}
	at = A
	bk = N
as:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 12) != 0 {
		goto at
	}
	bl = as
au:
	hr = m.G1
	if hr != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bl
	hs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cQ = hs
	cR = ht
	cS = 0
	cT = x
aw:
	F = cQ
	au = cR
	bm = cS
	av = cT
ax:
	hu = m.G1
	if hu == 0 {
		goto ay
	}
	bs = av
	ax = E
	B = F
	G = x
	Z = d
	ay = au
	az = bm
	aa = D
az:
	hD = m.G1
	if hD == 0 {
		goto aA
	}
	O = c
aB:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(e == 13) != 0 {
		goto aC
	}
	aC = bs
aD:
	ig = m.G1
	if ig == 0 {
		goto aE
	}
aF:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 14) != 0 {
		goto aG
	}
aH:
	iU = m.G1
	if iU == 0 {
		goto aI
	}
	dl = aC
	dm = ax
	dn = O
	do = B
	bE = G
	dp = Z
	dq = ay
	bF = az
	dr = aa
aJ:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(e == 15) != 0 {
		goto aK
	}
aL:
	jq = m.G1
	if jq == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 36
	dB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+32))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = dC
	r = dK
	bI = dD
	aE = dE
	bJ = dF
	aF = dG
	aG = dH
	aH = dI
	aI = dJ
	goto q
a:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = q
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 36
	m.StepsLeft = b
	return 0
r:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	e = dR
	goto s
t:
	bK = m.G0
	bL = bK + -64
	m.G0 = bL
	c = bL
	aJ = bK
	goto u
v:
	aK = 0
	dU = m.G1
	if dU == 2 {
		goto aN
	}
	aL = aK
	aM = aK
aO:
	d1 = m.G1
	if d1 == 2 {
		goto aP
	}
	aN = aK
aQ:
	d8 = m.G1
	bO = 0
	if base.B2i32(d8 == bO)|base.B2i32(aN == bO) != 0 {
		goto aR
	}
	aO = aM
aS:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aN == 1) != 0 {
		goto aT
	}
	H = aL
aU:
	ee = m.G1
	if ee == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eo = m.G1
	if eo == 1 {
		g = f
		h = r
		i = c
		j = aE
		k = aJ
		l = aF
		n = aG
		o = aH
		p = aI
		q = 0
		goto a
	}
	I = bT
	goto w
aN:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aL = dZ
	aM = d0
	goto aO
i:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bR
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aL
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	bT = 0
	goto h
aP:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aN = d7
	goto aQ
aR:
	m.StepsLeft = b - 1
	d9 = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bQ = aM
		bR = 0
		goto i
	}
	aO = d9
	goto aS
aT:
	m.StepsLeft = b - 1
	ec = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ed = m.G1
	if ed == bP {
		bQ = aO
		bR = bP
		goto i
	}
	H = ec
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aO
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(H))) = 770
	bT = H
	goto h
x:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	P = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aP
	bU = 12
	bV = *(*int32)(unsafe.Add(a, uint32(P+bU)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(P+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	eq = *(*int32)(unsafe.Add(a, uint32(aQ+44)))
	er = *(*int32)(unsafe.Add(a, uint32(bW+bU)))
	bX = base.B2i32(eq != er)
	if bX == aP {
		goto aW
	}
	aR = aP
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aR
	aS = aR
	J = P
	ae = bX
	s = aQ
	t = bV
	goto y
aW:
	es = *(*int32)(unsafe.Add(a, uint32(aQ+48)))
	aR = es
	goto aX
z:
	m.StepsLeft = b - 1
	eu = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	bY = 1
	ev = m.G1
	if ev == bY {
		g = f
		h = r
		i = c
		j = aS
		k = I
		l = J
		n = ae
		o = s
		p = t
		q = bY
		goto a
	}
	v = eu
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	goto C
D:
	bZ = 0
	ey = m.G1
	if ey == 2 {
		goto aY
	}
	af = v
	b1 = bZ
aZ:
	eF = m.G0
	eG = m.G1
	if eG != 0 {
		goto a0
	}
	aT = eF
a1:
	eH = m.G1
	eI = m.G1
	if eI == 2 {
		goto a2
	}
	b2 = bZ
a3:
	if base.B2i32(eH == 0)|base.B2i32(b2 == 0) != 0 {
		goto a4
	}
	b3 = af
a5:
	eR = m.G1
	if eR == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e1 = m.G1
	if e1 == 1 {
		g = f
		h = r
		i = c
		j = v
		k = I
		l = J
		n = ae
		o = s
		p = t
		q = 2
		goto a
	}
	K = b5
	goto E
a7:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = af
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aT
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 8
	b5 = 0
	goto j
aY:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(b0)))
	eE = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	af = eD
	b1 = eE
	goto aZ
a0:
	aT = b1
	goto a1
a2:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	b2 = eO
	goto a3
a4:
	m.StepsLeft = b - 1
	eP = Fn12360(m, af)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto a7
	}
	b3 = eP
	goto a5
a6:
	m.G0 = aT
	b5 = b3
	goto j
F:
	if K != 0 {
		bs = f
		ax = r
		B = v
		G = I
		Z = J
		ay = K
		az = s
		aa = t
		goto az
	}
	b6 = J + 12
	*(*int32)(unsafe.Add(a, uint32(b6))) = c + 28
	ag = c + 52
	Q = b6
	goto G
H:
	m.StepsLeft = b - 1
	Fn8397(m, f, ag)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		g = f
		h = r
		i = c
		j = v
		k = ag
		l = Q
		n = K
		o = s
		p = t
		q = 3
		goto a
	}
	goto I
J:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e7 = m.G0
	aU = e7 - 16
	m.G0 = aU
	if ah == 0 {
		goto e
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if e8 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn12692(m, ah)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aU + 16
	aj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fd = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if 5 <= uint32(aX) {
		goto a9
	}
	b9 = 0
ba:
	m.StepsLeft = b - 1
	Fn5800(m, fd, int32(int64(b9)+int64(int32(12)<<(uint(aX)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, aj, 24)
	a = m.M
	b = m.StepsLeft
	aY = aj
	goto K
a8:
	b7 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b7 == 0 {
		goto bb
	}
	R = b7
bc:
	if R == 0 {
		ai = R
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, _consts[49]))
	if fa != 0 {
		ai = R
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R+328)))
	m.StepsLeft = b - 1
	Fn5700(m, fb, ah)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	fc = Fn5582(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, fc, ah)
	a = m.M
	b = m.StepsLeft
	goto e
bb:
	m.StepsLeft = b - 1
	aV = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	aW = 0
	if aV == aW {
		ai = aW
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if b8 == 0 {
		ai = aW
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	R = e9
	goto bc
a9:
	fe = *(*int32)(unsafe.Add(a, uint32(aX<<3)+uint32(_consts[75])))
	b9 = fe << 2
	goto ba
L:
	ca = 1
	m.StepsLeft = b - 1
	fg = Fn5614(m, ca, 36)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == ca {
		g = f
		h = r
		i = c
		j = v
		k = aY
		l = Q
		n = K
		o = s
		p = t
		q = 4
		goto a
	}
	d = fg
	goto M
N:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	w = fj
	C = cb
	S = base.B2i32(cb == 0)
	goto O
P:
	cc = fk
	goto Q
R:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 5) != 0 {
		goto bd
	}
	ak = S
be:
	fo = m.G1
	if fo == 0 {
		goto bf
	}
bg:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 6) != 0 {
		goto bh
	}
	aZ = ak
bi:
	fs = m.G1
	if fs == 0 {
		goto bj
	}
bk:
	al = aZ
	goto S
bd:
	m.StepsLeft = b - 1
	fm = Fn5699(m, C, 56)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = f
		h = r
		i = c
		j = w
		k = C
		l = d
		n = S
		o = s
		p = t
		q = 5
		goto a
	}
	ak = fm
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	goto bg
bh:
	m.StepsLeft = b - 1
	fq = Fn5699(m, C, 4)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = f
		h = r
		i = c
		j = w
		k = C
		l = d
		n = ak
		o = s
		p = t
		q = 6
		goto a
	}
	aZ = fq
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ
	goto bk
T:
	T = C
	goto U
V:
	cd = ft
	goto W
X:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 7) != 0 {
		goto bl
	}
	a0 = T
bm:
	fy = m.G1
	if fy == 0 {
		goto bn
	}
bo:
	a1 = a0
	goto Y
bl:
	m.StepsLeft = b - 1
	fw = Fn5699(m, w, 4)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		g = f
		h = r
		i = c
		j = w
		k = T
		l = d
		n = al
		o = s
		p = t
		q = 7
		goto a
	}
	a0 = fw
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a0
	goto bo
Z:
	a2 = 0
	fA = m.G1
	if fA == 2 {
		goto bp
	}
	a3 = a2
	a4 = a2
bq:
	fH = m.G1
	if fH == 2 {
		goto br
	}
	a5 = a2
bs:
	fO = m.G1
	cf = 0
	if base.B2i32(fO == cf)|base.B2i32(a5 == cf) != 0 {
		goto bt
	}
	a6 = a4
bu:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(a5 == 1) != 0 {
		goto bv
	}
	L = a3
bw:
	fU = m.G1
	if fU == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f4 = m.G1
	if f4 == 1 {
		g = f
		h = r
		i = c
		j = w
		k = a1
		l = d
		n = al
		o = s
		p = t
		q = 8
		goto a
	}
	a7 = ck
	goto aa
bp:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(ce)))
	fG = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	a3 = fF
	a4 = fG
	goto bq
l:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = ci
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = a3
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ch
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	ck = 0
	goto k
br:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	a5 = fN
	goto bs
bt:
	m.StepsLeft = b - 1
	fP = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		ch = a4
		ci = 0
		goto l
	}
	a6 = fP
	goto bu
bv:
	m.StepsLeft = b - 1
	fS = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	cg = 1
	fT = m.G1
	if fT == cg {
		ch = a6
		ci = cg
		goto l
	}
	L = fS
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = a6
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(L))) = 770
	ck = L
	goto k
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a8
	cl = 12
	cm = *(*int32)(unsafe.Add(a, uint32(U+cl)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(U+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cn+16)))
	co = *(*int32)(unsafe.Add(a, uint32(a9+44)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cn+cl)))
	cp = base.B2i32(co != f6)
	if cp == a8 {
		goto by
	}
	cr = cp
	ba = a8
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ba
	am = cr
	bb = ba
	x = U
	N = cm
	an = a9
	D = co
	goto ac
by:
	cq = a9 + 48
	f7 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = cq
	ba = f7
	goto bz
ad:
	m.StepsLeft = b - 1
	f9 = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		g = f
		h = am
		i = c
		j = bb
		k = x
		l = d
		n = N
		o = an
		p = D
		q = 9
		goto a
	}
	A = f9
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	goto ag
ah:
	cs = 0
	gd = m.G1
	if gd == 2 {
		goto bA
	}
	ao = A
	cu = cs
bB:
	gk = m.G0
	gl = m.G1
	if gl != 0 {
		goto bC
	}
	bc = gk
bD:
	gm = m.G1
	gn = m.G1
	if gn == 2 {
		goto bE
	}
	cv = cs
bF:
	if base.B2i32(gm == 0)|base.B2i32(cv == 0) != 0 {
		goto bG
	}
	cw = ao
bH:
	gx = m.G1
	if gx == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gH = m.G1
	if gH == 1 {
		g = f
		h = am
		i = c
		j = A
		k = x
		l = d
		n = N
		o = an
		p = D
		q = 10
		goto a
	}
	E = cy
	goto ai
bJ:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ao
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bc
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cy = 0
	goto m
bA:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)))
	gj = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	ao = gi
	cu = gj
	goto bB
bC:
	bc = cu
	goto bD
bE:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cv = gu
	goto bF
bG:
	m.StepsLeft = b - 1
	gv = Fn12360(m, ao)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bJ
	}
	cw = gv
	goto bH
bI:
	m.G0 = bc
	cy = cw
	goto m
aj:
	V = an
	goto ak
al:
	if V != 0 {
		as = f
		bj = V
		goto aq
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = gK
	goto am
an:
	W = 0
	gM = m.G1
	if gM == 2 {
		goto bK
	}
	X = ap
	cz = W
	cA = W
	cB = W
bL:
	gV = m.G1
	if gV == 2 {
		goto bM
	}
	cC = W
bN:
	g2 = m.G1
	g3 = m.G1
	if g3 != 0 {
		goto bO
	}
	cD = 12
	cE = *(*int32)(unsafe.Add(a, uint32(X+cD)))
	cF = 16
	cG = cE + cF
	g4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(X+28)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+cF)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cJ+44)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cI+cD)))
	if g5 == g6 {
		goto bP
	}
	bd = cH
bQ:
	cK = *(*int32)(unsafe.Add(a, uint32(cE+20)))
	be = g4
	bf = cK
	bg = bd
	cL = base.B2i32(bd == cK)
bR:
	if cL != 0 {
		goto bS
	}
	cM = 1
bT:
	bh = 0
	g8 = m.G1
	if base.B2i32(g8 == bh)|base.B2i32(cC == bh) != 0 {
		goto bU
	}
	cN = bh
bV:
	if cN != 0 {
		goto bW
	}
bX:
	ha = m.G1
	if ha == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hk = m.G1
	if hk == 1 {
		g = ap
		h = E
		i = c
		j = A
		k = x
		l = d
		n = N
		o = V
		p = D
		q = 11
		goto a
	}
	bi = cO
	goto ao
bK:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aq)))
	gS = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	X = gR
	cz = gU
	cA = gS
	cB = gT
	goto bL
bZ:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = X
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = be
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	cO = 0
	goto n
bM:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cC = g1
	goto bN
bO:
	be = cz
	bf = cA
	bg = cB
	cL = W
	goto bR
bP:
	g7 = *(*int32)(unsafe.Add(a, uint32(cJ+48)))
	bd = g7
	goto bQ
bS:
	cM = g2
	goto bT
bU:
	cN = cM
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn11444(m, X, bf, bg)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bZ
	}
	goto bX
bY:
	cO = be
	goto n
ap:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = A
	au = N
	bm = bi
	av = hm
	goto ax
ar:
	cP = c + 28
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cP
	at = c + 16
	bk = cP
	goto as
at:
	m.StepsLeft = b - 1
	hp = Fn8387(m, at, as)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		g = as
		h = E
		i = c
		j = at
		k = x
		l = d
		n = bk
		o = bj
		p = D
		q = 12
		goto a
	}
	bl = hp
	goto au
av:
	cQ = at
	cR = bk
	cS = bj
	cT = bl
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(av+12))) = au
	hv = m.G0
	bn = hv - 16
	m.G0 = bn
	if F == 0 {
		goto f
	}
	hw = *(*int32)(unsafe.Add(a, _consts[28]))
	if hw != 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn12692(m, F)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = bn + 16
	bq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if 5 <= uint32(br) {
		goto b1
	}
	cW = 0
b2:
	m.StepsLeft = b - 1
	Fn5800(m, hB, int32(int64(cW)+int64(int32(12)<<(uint(br)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, bq, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	if E != 0 {
		dl = av
		dm = E
		dn = c
		do = F
		bE = x
		dp = d
		dq = au
		bF = bm
		dr = D
		goto aJ
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return d
b0:
	cU = *(*int32)(unsafe.Add(a, _consts[29]))
	if cU == 0 {
		goto b3
	}
	Y = cU
b4:
	if Y == 0 {
		aw = Y
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, _consts[49]))
	if hy != 0 {
		aw = Y
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	m.StepsLeft = b - 1
	Fn5700(m, hz, F)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	hA = Fn5582(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, hA, F)
	a = m.M
	b = m.StepsLeft
	goto f
b3:
	m.StepsLeft = b - 1
	bo = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bo
	bp = 0
	if bo == bp {
		aw = bp
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if cV == 0 {
		aw = bp
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cV+12)))
	Y = hx
	goto b4
b1:
	hC = *(*int32)(unsafe.Add(a, uint32(br<<3)+uint32(_consts[75])))
	cW = hC << 2
	goto b2
aA:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = hE
	goto aB
aC:
	ab = 0
	hG = m.G1
	if hG == 2 {
		goto b5
	}
	ac = O
	cX = ab
	cY = ab
	cZ = ab
b6:
	hP = m.G1
	if hP == 2 {
		goto b7
	}
	c0 = ab
b8:
	hW = m.G1
	hX = m.G1
	if hX != 0 {
		goto b9
	}
	c1 = 12
	c2 = *(*int32)(unsafe.Add(a, uint32(ac+c1)))
	c3 = 16
	c4 = c2 + c3
	hY = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+c3)))
	hZ = *(*int32)(unsafe.Add(a, uint32(c7+44)))
	h0 = *(*int32)(unsafe.Add(a, uint32(c6+c1)))
	if hZ == h0 {
		goto ca
	}
	bt = c5
cb:
	c8 = *(*int32)(unsafe.Add(a, uint32(c2+20)))
	bu = hY
	bv = c8
	bw = bt
	c9 = base.B2i32(bt == c8)
cc:
	if c9 != 0 {
		goto cd
	}
	da = 1
ce:
	bx = 0
	h2 = m.G1
	if base.B2i32(h2 == bx)|base.B2i32(c0 == bx) != 0 {
		goto cf
	}
	db = bx
cg:
	if db != 0 {
		goto ch
	}
ci:
	h4 = m.G1
	if h4 == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ie = m.G1
	if ie == 1 {
		g = bs
		h = ax
		i = O
		j = B
		k = G
		l = Z
		n = ay
		o = az
		p = aa
		q = 13
		goto a
	}
	aC = dc
	goto aD
b5:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 16
	hK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(aA)))
	hM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ac = hL
	cX = hO
	cY = hM
	cZ = hN
	goto b6
ck:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ac
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bu
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 16
	dc = 0
	goto o
b7:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	c0 = hV
	goto b8
b9:
	bu = cX
	bv = cY
	bw = cZ
	c9 = ab
	goto cc
ca:
	h1 = *(*int32)(unsafe.Add(a, uint32(c7+48)))
	bt = h1
	goto cb
cd:
	da = hW
	goto ce
cf:
	db = da
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn11444(m, ac, bv, bw)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		goto ck
	}
	goto ci
cj:
	dc = bu
	goto o
aE:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = aa
	ih = m.G0
	by = ih - 16
	m.G0 = by
	if B == 0 {
		goto g
	}
	ii = *(*int32)(unsafe.Add(a, _consts[28]))
	if ii != 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn12692(m, B)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = by + 16
	in = *(*int32)(unsafe.Add(a, uint32(G+20)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 5 <= uint32(bB) {
		goto cm
	}
	df = 0
cn:
	m.StepsLeft = b - 1
	Fn5800(m, in, int32(int64(df)+int64(int32(12)<<(uint(bB)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, G, 24)
	a = m.M
	b = m.StepsLeft
	goto aF
cl:
	dd = *(*int32)(unsafe.Add(a, _consts[29]))
	if dd == 0 {
		goto co
	}
	ad = dd
cp:
	if ad == 0 {
		aD = ad
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, _consts[49]))
	if ik != 0 {
		aD = ad
		goto d
	}
	il = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	m.StepsLeft = b - 1
	Fn5700(m, il, B)
	a = m.M
	b = m.StepsLeft
	goto g
d:
	m.StepsLeft = b - 1
	im = Fn5582(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, im, B)
	a = m.M
	b = m.StepsLeft
	goto g
co:
	m.StepsLeft = b - 1
	bz = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = bz
	bA = 0
	if bz == bA {
		aD = bA
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	if de == 0 {
		aD = bA
		goto d
	}
	ij = *(*int32)(unsafe.Add(a, uint32(de+12)))
	ad = ij
	goto cp
cm:
	io = *(*int32)(unsafe.Add(a, uint32(bB<<3)+uint32(_consts[75])))
	df = io << 2
	goto cn
aG:
	iq = m.G1
	if iq == 2 {
		goto cq
	}
	bC = Z
cr:
	ix = m.G1
	if ix == 2 {
		goto cs
	}
	dg = 0
ct:
	iE = m.G1
	if iE == 0 {
		goto cu
	}
	bD = bC
cv:
	iG = m.G1
	di = 0
	if base.B2i32(iG == di)|base.B2i32(dg == di) != 0 {
		goto cw
	}
cx:
	iI = m.G1
	if iI == 0 {
		goto cy
	}
cz:
	iT = m.G1
	if iT == 1 {
		g = aC
		h = ax
		i = O
		j = B
		k = G
		l = Z
		n = ay
		o = az
		p = aa
		q = 14
		goto a
	}
	goto aH
cq:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bC = iw
	goto cr
cA:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = 0
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dk = 4
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + dk
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = bD
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + dk
	goto cz
cs:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	dg = iD
	goto ct
cu:
	dh = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	*(*int32)(unsafe.Add(a, uint32(dh+16))) = aC
	iF = *(*int32)(unsafe.Add(a, uint32(dh+8)))
	bD = iF
	goto cv
cw:
	dj = 1
	m.StepsLeft = b - 1
	Fn12361(m, bD, dj)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == dj {
		goto cA
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	iW = m.G1
	if iW == 2 {
		goto cB
	}
	bG = bE
cC:
	i3 = m.G1
	if i3 == 2 {
		goto cD
	}
	ds = 0
cE:
	ja = m.G1
	if ja == 0 {
		goto cF
	}
	bH = bG
cG:
	jc = m.G1
	du = 0
	if base.B2i32(jc == du)|base.B2i32(ds == du) != 0 {
		goto cH
	}
cI:
	je = m.G1
	if je == 0 {
		goto cJ
	}
cK:
	jp = m.G1
	if jp == 1 {
		g = dl
		h = dm
		i = dn
		j = do
		k = bE
		l = dp
		n = dq
		o = bF
		p = dr
		q = 15
		goto a
	}
	goto aL
cB:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	bG = i2
	goto cC
cL:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	dw = 4
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + dw
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = bH
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + dw
	goto cK
cD:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ds = i9
	goto cE
cF:
	dt = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	*(*int32)(unsafe.Add(a, uint32(dt+16))) = bF
	jb = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	bH = jb
	goto cG
cH:
	dv = 1
	m.StepsLeft = b - 1
	Fn12361(m, bH, dv)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == dv {
		goto cL
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, dc, dd, de, df, dg, v, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, B, P, y, bZ, b0, b1, b2, b3, ba, C, D, ds, dt, du int32
	var dv, dw, dx, dy, g, dz, dA, bb, b4, dB, bc, dC, dD, b5, at, i int32
	var h, e, z, dE, au, dF, b6, b7, b8, bd, be, dG, b9, ca, dH, dI int32
	var dJ, dK, dL, bf, dM, dN, dO, av, bg, bh, dP, dQ, dR, dS, dT, dU int32
	var dV, bi, dW, cb, dX, dY, bj, dZ, cc, d0, d1, cd, ce, d2, d3, d4 int32
	var d5, d6, d7, bk, d8, d9, ea, eb, ec, W, cf, ed, aw, X, Y, ee int32
	var ef, cg, eg, ax, eh, ei, ej, ch, ci, cj, d, ck, bl, ek, bm, cl int32
	var el, ay, Q, c, f, em, Z, en, cm, eo, ep, eq, az, er, cn, co int32
	var cp, es, et, aa, cq, eu, ev, ew, aA, ex, ey, bn, ez, cr, cs, ct int32
	var H, F, aB, eA, ab, ac, ad, eB, eC, eD, eE, aC, eF, cu, cv, cw int32
	var cx, cy, bo, R, S, T, eG, cz, cA, cB, cC, I, ae, bp, bq, aD int32
	var eH, cD, aE, cE, cF, cG, cH, cI, cJ, cK, br, bs, af, J, ag, ah int32
	var U, ai, eI, eJ, eK, aF, eL, cL, bt, cM, bu, bv, cN, bw, bx, aj int32
	var by, eM, cO, cP, cQ, cR, K, L, ak, G, E, aG, N, O, eN, eO int32
	var cS, cT, eP, eQ, eR, aH, eS, cU, bz, eT, eU, al, eV, cV, cW, bA int32
	var aI, cX, am, aJ, aK, aL, aM, aN, aO, eW, eX, an, eY, bB, eZ, e0 int32
	var e1, e2, e3, cY, e4, e5, w, cZ, e6, e7, e8, e9, fa, fb, fc, c0 int32
	var fd, aP, c1, fe, ff, bC, bD, fg, c2, fh, fi, c3, aQ, fj, fk, fl int32
	var fm, fn, fo, fp, c4, fq, fr, fs, aR, ft, aS, fu, fv, fw, fx, c5 int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, fy, fz, aT, fA, fB, fC, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, fD, c6, aU, aV, aW, aX, aY int32
	var ao, aZ, a0, a1, a2, fE, c7, V, ap, aq, a3, a4, bX, ar, as, a5 int32
	var a6, fF, fG, a7, fH, fI, fJ, a8, fK, c8, a9, c9, da, bY, db, fL int32
	var fM, fN, j, k, l, n, o, p, q, r, s, t, u, fO, fP, fQ int32
	var fR, fS, fT, x, fU, fV, fW int32
	A = 0
	dc = m.G1
	if dc == 2 {
		goto m
	}
	B = l0
	P = l1
	y = l2
	bZ = A
	b0 = A
	b1 = A
	b2 = A
	b3 = A
	ba = A
	C = A
	D = A
n:
	ds = m.G1
	if ds == 2 {
		goto o
	}
	g = A
p:
	dz = m.G1
	if dz == 0 {
		goto q
	}
	at = bZ
	i = b0
	h = b1
	e = b2
	z = b3
r:
	dE = m.G1
	if dE == 0 {
		goto s
	}
	bd = at
	be = ba
t:
	dG = m.G1
	b9 = 0
	if base.B2i32(dG == b9)|base.B2i32(g == b9) != 0 {
		goto u
	}
v:
	ec = m.G1
	if ec == 0 {
		goto w
	}
	W = bd
	cf = be
x:
	ed = m.G1
	if ed == 0 {
		goto y
	}
	aw = B
	X = P
	Y = cf
z:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ax = aw
B:
	eh = m.G1
	if eh != 0 {
		goto C
	}
	ei = base.B2i32(ax == 0)
	if ax == 0 {
		bA = ei
		aI = X
		cX = y
		am = W
		aJ = i
		aK = h
		aL = z
		aM = Y
		aN = C
		aO = D
		goto D
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = ej
	ci = e + 8
E:
	cj = X
	d = ch
	ck = Y
	bl = ci
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	ay = bl
	Q = cj
	c = y
	f = ck
H:
	em = m.G1
	if em == 0 {
		goto I
	}
	Z = ay
J:
	en = m.G1
	if Z != 0 {
		goto K
	}
	cm = 1
L:
	if cm != 0 {
		goto M
	}
	cp = Z
N:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto O
	}
	aa = base.B2i32(i == 2)
P:
	if aa != 0 {
		goto Q
	}
	cq = 1
R:
	if cq == 0 {
		bn = aa
		goto e
	}
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aA = aa
T:
	ex = m.G1
	if ex == 0 {
		goto U
	}
	bn = aA
e:
	ez = m.G1
	if ez != 0 {
		goto V
	}
	cr = d
	cs = 0
	ct = -1
W:
	H = cr
	F = cs
	aB = ct
X:
	eA = m.G1
	if eA == 0 {
		goto Y
	}
	ab = i
	ac = z
	ad = C
Z:
	eB = m.G1
	if eB|ab == 0 {
		goto aa
	}
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	aC = ab
ac:
	eF = m.G1
	if eF == 0 {
		goto ad
	}
	cv = aC
	cw = h
	cx = ac
	cy = ad
ae:
	bo = cv
	R = cw
	S = cx
	T = cy
f:
	eG = m.G1
	if eG == 0 {
		goto af
	}
	cB = aB
	cC = H
	I = bo
	ae = R
	bp = S
	bq = T
	aD = F
ag:
	eH = m.G1
	if eH == 0 {
		goto ah
	}
	cH = cB
	cI = cC
	cJ = d
	cK = bq
ai:
	br = cH
	bs = cI
	af = cJ
	J = I
	ag = ae
	ah = bp
	U = cK
	ai = aD
aj:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ak
	}
	aF = br
al:
	eL = m.G1
	if eL == 0 {
		goto am
	}
	cM = aF
	bu = bs
	bv = af
	cN = J
	bw = ag
	bx = ah
	aj = U
	by = ai
an:
	eM = m.G1
	if eM == 0 {
		goto ao
	}
	cQ = cM
	cR = cN
ap:
	K = cQ
	L = bu
	ak = bv
	G = cR
	E = bw
	aG = bx
	N = aj
	O = by
g:
	eN = m.G1
	eO = m.G1
	if eO != 0 {
		goto aq
	}
	cS = base.B2i32(E == 2)
ar:
	if cS != 0 {
		goto as
	}
	cT = 1
at:
	if cT != 0 {
		goto au
	}
	bz = ak
av:
	eT = m.G1
	if eT == 0 {
		goto aw
	}
	al = bz
ax:
	eV = m.G1
	if eV == 0 {
		goto ay
	}
	bA = K
	aI = L
	cX = c
	am = al
	aJ = G
	aK = E
	aL = aG
	aM = f
	aN = N
	aO = O
D:
	eW = m.G1
	if eW == 0 {
		goto az
	}
	an = cX
aA:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(g == 7) != 0 {
		goto aB
	}
	aS = bA
aC:
	fu = m.G1
	if fu == 0 {
		goto aD
	}
aE:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(g == 8) != 0 {
		goto aF
	}
aG:
	fx = m.G1
	if fx == 0 {
		goto aH
	}
	c5 = aS
	bE = aI
	bF = an
	bG = am
	bH = aJ
	bI = aK
	bJ = aL
	bK = aM
	bL = aN
	bM = aO
aI:
	fy = m.G1
	if fy == 0 {
		goto aJ
	}
	aT = c5
aK:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 9) != 0 {
		goto aL
	}
aM:
	fC = m.G1
	if fC == 0 {
		goto aN
	}
	bN = aT
	bO = bE
	bP = bF
	bQ = bG
	bR = bH
	bS = bI
	bT = bJ
	bU = bK
	bV = bL
	bW = bM
h:
	fD = m.G1
	if fD != 0 {
		goto aO
	}
	c6 = -1
aP:
	aU = bN
	aV = bO
	aW = bP
	aX = bQ
	aY = bR
	ao = bS
	aZ = c6
	a0 = bU
	a1 = bV
	a2 = bW
c:
	fE = m.G1
	if fE != 0 {
		goto aQ
	}
	c7 = ao
aR:
	V = aU
	ap = aV
	aq = c7
	a3 = aX
	a4 = aY
	bX = ao
	ar = aZ
	as = a0
	a5 = a1
	a6 = a2
i:
	fF = m.G1
	if fF == 0 {
		goto aS
	}
	a7 = bX
aT:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 10) != 0 {
		goto aU
	}
	a8 = a3
aV:
	fK = m.G1
	if fK == 0 {
		goto aW
	}
	bY = V
	db = a7
aX:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 11) != 0 {
		goto aY
	}
aZ:
	fN = m.G1
	if fN == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 44
	dg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	di = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+28))
	do = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	B = dh
	P = dr
	y = di
	bZ = dj
	b0 = dk
	b1 = dl
	b2 = dm
	b3 = dn
	ba = do
	C = dp
	D = dq
	goto n
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = u
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fT)))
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
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 44
	m.StepsLeft = b
	return 0
o:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	g = dy
	goto p
q:
	dA = m.G0
	bb = dA - 16
	m.G0 = bb
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b4&1040384 != 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(y+20)))
	bc = dB
a2:
	dC = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(bc)))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b5
	at = base.B2i32(B <= b5)
	i = dD
	h = dC
	e = bb
	z = b4
	goto r
a1:
	bc = y + 16
	goto a2
s:
	if at != 0 {
		b7 = at
		b8 = ba
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	dF = base.B2i32(B == 1)
	if B == 1 {
		W = au
		cf = dF
		goto x
	}
	b6 = base.B2i32(B != 2)
	if B != 2 {
		b7 = au
		b8 = b6
		goto j
	}
	cj = P
	d = au
	ck = b6
	bl = P + 4
	goto F
j:
	bd = b7
	be = b8
	goto t
u:
	ca = 2
	dH = m.G1
	if dH == ca {
		goto a3
	}
	av = B
	bg = 1
	bh = ca
a4:
	dP = m.G1
	if dP == 2 {
		goto a5
	}
	bi = 0
a6:
	dW = m.G1
	cb = 0
	if base.B2i32(dW == cb)|base.B2i32(bi == cb) != 0 {
		goto a7
	}
	bj = av
a8:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(bi == 1) != 0 {
		goto a9
	}
ba:
	d1 = m.G1
	if d1 == 0 {
		goto bb
	}
bc:
	eb = m.G1
	if eb == 1 {
		j = B
		k = P
		l = y
		n = bd
		o = i
		p = h
		q = z
		r = be
		s = C
		t = D
		u = 0
		goto a
	}
	goto v
a3:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	dN = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	av = dM
	bg = dN
	bh = dO
	goto a4
k:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ce
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cd
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	goto bc
a5:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bi = dV
	goto a6
a7:
	m.StepsLeft = b - 1
	dX = Fn10800(m, av, bg, bh)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		cd = av
		ce = 0
		goto k
	}
	bj = dX
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5210(m, bj)
	a = m.M
	b = m.StepsLeft
	cc = 1
	d0 = m.G1
	if d0 == cc {
		cd = bj
		ce = cc
		goto k
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	aw = e + 12
	X = e + 8
	Y = e + 4
	goto z
A:
	m.StepsLeft = b - 1
	ef = Fn8554(m, W, aw, X, Y)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eg = m.G1
	if eg == cg {
		j = aw
		k = X
		l = y
		n = W
		o = i
		p = h
		q = z
		r = Y
		s = C
		t = D
		u = cg
		goto a
	}
	ax = ef
	goto B
C:
	ch = W
	ci = ax
	goto E
G:
	bm = 0
	cl = base.B2i32(y&3 == bm) & base.B2i32(y != bm)
	el = *(*int32)(unsafe.Add(a, uint32(bl)))
	ay = base.B2i32(d == 2)
	Q = cl
	c = el
	f = cl & base.B2i32(z < bm)
	goto H
I:
	if ay != 0 {
		cB = ay
		cC = Q
		I = i
		ae = h
		bp = z
		bq = C
		aD = D
		goto ag
	}
	Z = base.B2i32(c == 2)
	goto J
K:
	cm = en
	goto L
M:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 2) != 0 {
		goto bd
	}
	az = Z
be:
	er = m.G1
	if er == 0 {
		goto bf
	}
	co = az
bg:
	cp = co
	goto N
bd:
	m.StepsLeft = b - 1
	ep = Fn8610(m, d, c)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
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
	az = ep
	goto be
bf:
	cn = base.B2i32(0 < az)
	if 0 < az {
		c5 = cn
		bE = Q
		bF = c
		bG = d
		bH = i
		bI = h
		bJ = z
		bK = f
		bL = C
		bM = D
		goto aI
	}
	co = cn
	goto bg
O:
	aa = cp
	goto P
Q:
	cq = es
	goto R
S:
	m.StepsLeft = b - 1
	ev = Fn8610(m, i, d)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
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
	aA = ev
	goto T
U:
	ey = base.B2i32(aA < 0)
	if aA < 0 {
		bn = ey
		goto e
	}
	H = i
	F = 1
	aB = 0
	goto X
V:
	cr = Q
	cs = D
	ct = bn
	goto W
Y:
	ab = base.B2i32(h != 2)
	ac = 0
	ad = 1
	goto Z
aa:
	bo = ab
	R = 2
	S = ac
	T = ad
	goto f
ab:
	m.StepsLeft = b - 1
	eD = Fn8610(m, h, d)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		j = aB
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
	aC = eD
	goto ac
ad:
	cu = base.B2i32(0 <= aC)
	if 0 <= aC {
		bo = cu
		R = h
		S = ac
		T = ad
		goto f
	}
	cv = cu
	cw = d
	cx = -1
	cy = 0
	goto ae
af:
	cz = base.B2i32(c == 2)
	if c == 2 {
		aU = aB
		aV = H
		aW = c
		aX = d
		aY = cz
		ao = R
		aZ = S
		a0 = f
		a1 = T
		a2 = F
		goto c
	}
	cA = base.B2i32(F == 0)
	if F == 0 {
		cM = cA
		bu = H
		bv = d
		cN = cz
		bw = R
		bx = S
		aj = T
		by = F
		goto an
	}
	br = cA
	bs = H
	af = d
	J = H
	ag = R
	ah = S
	U = T
	ai = F
	goto aj
ah:
	if c == 2 {
		goto bh
	}
	aE = 2
	cE = 1
	cF = 0
	cG = base.B2i32(I == aE)
	if I == aE {
		K = cF
		L = aE
		ak = cG
		G = I
		E = ae
		aG = bp
		N = cE
		O = aD
		goto g
	}
	cH = cF
	cI = aE
	cJ = cG
	cK = cE
	goto ai
bh:
	cD = 0
	V = cD
	ap = I
	aq = ae
	a3 = d
	a4 = I
	bX = ae
	ar = cD
	as = f
	a5 = bq
	a6 = aD
	goto i
ak:
	m.StepsLeft = b - 1
	eJ = Fn8610(m, J, c)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		j = br
		k = bs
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
	aF = eJ
	goto al
am:
	cL = base.B2i32(0 < aF)
	if 0 < aF {
		goto bi
	}
	bt = J
bj:
	if U != 0 {
		K = cL
		L = bt
		ak = af
		G = J
		E = ag
		aG = ah
		N = U
		O = ai
		goto g
	}
	bN = cL
	bO = bt
	bP = c
	bQ = af
	bR = J
	bS = ag
	bT = ah
	bU = f
	bV = U
	bW = ai
	goto h
bi:
	bt = c
	goto bj
ao:
	cO = -1
	cP = base.B2i32(aj == 0)
	if aj == 0 {
		bN = cO
		bO = bu
		bP = c
		bQ = bv
		bR = cP
		bS = bw
		bT = bx
		bU = f
		bV = aj
		bW = by
		goto h
	}
	cQ = cO
	cR = cP
	goto ap
aq:
	cS = G
	goto ar
as:
	cT = eN
	goto at
au:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 6) != 0 {
		goto bk
	}
	aH = ak
bl:
	eS = m.G1
	cU = 0
	if base.B2i32(eS == cU)&base.B2i32(aH <= cU) != 0 {
		al = aH
		goto ax
	}
	bz = aH
	goto av
bk:
	m.StepsLeft = b - 1
	eQ = Fn8610(m, E, c)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = K
		k = L
		l = c
		n = ak
		o = G
		p = E
		q = aG
		r = f
		s = N
		t = O
		u = 6
		goto a
	}
	aH = eQ
	goto bl
aw:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = K
	ap = L
	aq = c
	a3 = bz
	a4 = G
	bX = E
	ar = 1
	as = eU
	a5 = N
	a6 = O
	goto i
ay:
	cV = 0
	if al != 0 {
		aU = K
		aV = L
		aW = c
		aX = al
		aY = G
		ao = E
		aZ = cV
		a0 = f
		a1 = N
		a2 = O
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = K
	aV = L
	aW = cW
	aX = al
	aY = G
	ao = E
	aZ = cV
	a0 = f | cW
	a1 = N
	a2 = O
	goto c
az:
	eX = *(*int32)(unsafe.Add(a, _consts[76]))
	an = eX
	goto aA
aB:
	bB = 0
	eZ = m.G1
	if eZ == 2 {
		goto bm
	}
	w = am
	cZ = bB
bn:
	e6 = m.G1
	if e6 == 2 {
		goto bo
	}
	c0 = bB
bp:
	fd = m.G1
	if fd == 0 {
		goto bq
	}
	aP = cZ
	c1 = bB
br:
	fe = m.G1
	if fe == 0 {
		goto bs
	}
	bD = aP
bt:
	fg = m.G1
	c2 = 0
	if base.B2i32(fg == c2)|base.B2i32(c0 == c2) != 0 {
		goto bu
	}
	c3 = bD
bv:
	aQ = c3
d:
	fj = m.G1
	if fj == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ft = m.G1
	if ft == 1 {
		j = bA
		k = aI
		l = an
		n = am
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = aO
		u = 7
		goto a
	}
	aS = aR
	goto aC
bm:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 8
	e3 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cY)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	w = e4
	cZ = e5
	goto bn
bx:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = w
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bD
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	aR = 0
	goto b
bo:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	c0 = fc
	goto bp
bq:
	if w == 2 {
		goto by
	}
	if w&1 != 0 {
		goto bz
	}
	aP = 25238873
	c1 = base.B2i32(w&254 == 14)
	goto br
by:
	aR = 25239912
	goto b
bz:
	aR = 25218643
	goto b
bs:
	if c1 != 0 {
		aQ = aP
		goto d
	}
	if w == 0 {
		goto l
	}
	if w&2 != 0 {
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(w)))
	if ff&31 == 20 {
		aQ = aP
		goto d
	}
l:
	if w == 6 {
		goto bA
	}
	bC = 25262649
bB:
	switch w {
	case 0, 6:
		aQ = bC
		goto d
	default:
	}
	bD = bC
	goto bt
bA:
	bC = 25256457
	goto bB
bu:
	m.StepsLeft = b - 1
	fh = Fn10572(m, w)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bx
	}
	c3 = fh
	goto bv
bw:
	aR = aQ
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5036(m, an, 25358158, e)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		j = aS
		k = aI
		l = an
		n = am
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = aO
		u = 8
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	fz = *(*int32)(unsafe.Add(a, _consts[41]))
	aT = fz
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5036(m, aT, 25178922, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		j = aT
		k = bE
		l = bF
		n = bG
		o = bH
		p = bI
		q = bJ
		r = bK
		s = bL
		t = bM
		u = 9
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	c6 = bT
	goto aP
aQ:
	c7 = aW
	goto aR
aS:
	fG = *(*int32)(unsafe.Add(a, _consts[77]))
	a7 = fG
	goto aT
aU:
	m.StepsLeft = b - 1
	fI = Fn7591(m, a7)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		j = V
		k = ap
		l = aq
		n = a3
		o = a4
		p = a7
		q = ar
		r = as
		s = a5
		t = a6
		u = 10
		goto a
	}
	a8 = fI
	goto aV
aW:
	c8 = 6
	if as != 0 {
		goto bC
	}
	a9 = 0
bD:
	if V == ar {
		goto bE
	}
	c9 = a9
bF:
	if V != 0 {
		goto bG
	}
	da = a9
bH:
	bY = da
	db = a9
	goto aX
bC:
	a9 = c8
	goto bD
bE:
	c9 = c8
	goto bF
bG:
	da = c9
	goto bH
aY:
	m.StepsLeft = b - 1
	Fn8553(m, a8, ap, aq, bY)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		j = bY
		k = ap
		l = aq
		n = a8
		o = a4
		p = db
		q = ar
		r = as
		s = a5
		t = a6
		u = 11
		goto a
	}
	goto aZ
a0:
	m.G0 = e + 16
	m.StepsLeft = b
	return a8
}
func Fn9208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d0, d1, d2, d3, d4, B, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, C, g, c, cr, h, O, af, i, z, j, k, eg, eh, ei int32
	var ej, ek, el, em, d, en, aL, eo, cs, aM, aN, aO, ep, ct, eq, cu int32
	var er, es, et, cv, ag, eu, D, ev, K, ew, ex, E, ey, ez, cw, cx int32
	var eA, eB, cy, bg, cz, eC, eD, eE, aP, A, F, eF, cA, cB, aQ, aR int32
	var bh, eG, ah, cC, bi, bj, bk, eH, cD, eI, eJ, cE, cF, eK, cG, cH int32
	var eL, bl, cI, cJ, cK, G, P, Q, R, H, L, bm, cL, eM, aS, eN int32
	var eO, cM, eP, ai, aT, eQ, cN, eR, eS, eT, cO, e, eU, eV, aU, eW int32
	var cP, aj, aV, eX, cQ, bn, eY, cR, bo, cS, eZ, e0, cT, e1, bp, bq int32
	var e2, cU, e3, e4, e5, e6, e7, e8, e9, f, fa, fb, fc, fd, fe, ff int32
	var fg, br, fh, cV, aW, fi, fj, cW, cX, bs, ak, cY, fk, cZ, bt, c0 int32
	var fl, c1, fm, fn, fo, c2, fp, fq, bu, fr, Z, fs, ft, c3, fu, c4 int32
	var fv, c5, c6, fw, fx, fy, fz, fA, c7, fB, fC, fD, fE, fF, bv, fG int32
	var c8, l, aa, fH, fI, fJ, aX, fK, fL, bw, bx, fM, fN, al, fO, by int32
	var bz, bA, bB, bC, bD, bE, bF, fP, fQ, fR, aY, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, fS, c9, fT, fU, fV, fW, fX, bP, fY, fZ, f0, aZ int32
	var bQ, bR, f1, f2, f3, f4, f5, f6, f7, bS, f8, da, f9, ga, bT, gb int32
	var db, gc, gd, dc, dd, ge, gf, gg, gh, gi, gj, bU, gk, gl, gm, gn int32
	var gp, de, bV, bW, bX, bY, bZ, b0, b1, b2, b3, gq, gr, a0, gs, gt int32
	var gu, am, an, ao, ap, aq, ar, as, at, au, av, gv, gw, gx, a1, S int32
	var aw, T, I, U, V, W, X, Y, gy, gz, a2, gA, b4, gB, gC, gD int32
	var gE, gF, a3, gG, gH, gI, gJ, b5, a4, df, dg, gK, gL, gM, gN, gO int32
	var gP, gQ, dh, gR, gS, b6, di, b7, b8, gT, dj, dk, gU, gV, dl, gW int32
	var gX, gY, gZ, g0, g1, g2, a5, g3, g4, g5, dm, g6, b9, g7, ax, g8 int32
	var g9, a6, ha, ca, hb, hc, hd, he, hf, a7, hg, hh, hi, hj, cb, a8 int32
	var dn, do, hk, hl, hm, hn, ho, hp, hq, dp, hr, hs, cc, dq, cd, ce int32
	var ht, dr, ds, hu, hv, dt, hw, hx, hy, hz, hA, hB, hC, a9, hD, hE int32
	var hF, du, hG, ba, hH, dv, dw, dx, bb, hI, hJ, dy, cf, dz, hK, hL int32
	var dA, bc, hM, bd, hN, hO, hP, hQ, hR, ac, hS, hT, hU, hV, hW, hX int32
	var cg, be, ch, ay, ci, dB, hY, hZ, h0, h1, h2, h3, h4, cj, h5, h6 int32
	var ab, ck, bf, cl, az, h7, dC, cm, h8, dD, dE, h9, ia, cn, ib, dF int32
	var co, cp, ic, id, dG, ie, dH, ig, dI, dJ, dK, dL, ih, ii, ij, ik int32
	var il, im, ad, in, io, ip, dM, iq, dN, aA, aB, ae, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, ir, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, is, it, cq, iu, iv, iw, n, o, p, q, r, s, t, u int32
	var v, w, x, y, ix, iy, iz, iA, iB, iC, J, iD, iE, iF int32
	N = 0
	d0 = m.G1
	if d0 == 2 {
		goto t
	}
	C = l0
	g = l1
	c = l2
	cr = N
	h = N
	O = N
	af = N
	i = N
	z = N
	j = N
	k = N
u:
	eg = m.G1
	if eg == 2 {
		goto v
	}
	d = N
w:
	en = m.G1
	if en != 0 {
		goto x
	}
	aL = base.B2i32(c == 0)
y:
	eo = m.G1
	if eo == 0 {
		goto z
	}
	aN = aL
	aO = af
A:
	ep = m.G1
	if aO != 0 {
		goto B
	}
	ct = 1
C:
	if ct != 0 {
		goto D
	}
	ag = aN
E:
	eu = m.G1
	if eu != 0 {
		goto F
	}
	D = ag & 8192
G:
	ev = m.G1
	if ev == 0 {
		goto H
	}
	K = ag
I:
	ew = m.G1
	if ew == 0 {
		goto J
	}
	aP = C
	A = O
	F = z
K:
	eF = m.G1
	if eF == 0 {
		goto L
	}
	aQ = aP
	aR = g
	bh = K
M:
	eG = m.G1
	if eG == 0 {
		goto N
	}
	bj = bh
	bk = D
O:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 1) != 0 {
		goto P
	}
Q:
	eJ = m.G1
	if eJ == 0 {
		goto R
	}
	cE = bj
	cF = bk
S:
	eK = m.G1
	if eK == 0 {
		goto T
	}
	cJ = aQ
	cK = aR
	G = cF
	P = i
	Q = j
	R = k
U:
	H = cJ
	L = cK
	bm = cE
	cL = h
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = m.G1
	if eM == 0 {
		goto W
	}
	ai = bm
	aT = cL
X:
	eQ = m.G1
	if aT != 0 {
		goto Y
	}
	cN = 1
Z:
	if cN != 0 {
		goto aa
	}
	e = ai
ab:
	eU = m.G1
	if eU == 0 {
		goto ac
	}
	aU = aT
ad:
	eW = m.G1
	if eW == 0 {
		goto ae
	}
	bq = aU
af:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 3) != 0 {
		goto ag
	}
	c8 = e
ah:
	l = c8
	aa = bq
b:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(d == 4) != 0 {
		goto ai
	}
	aX = aa
aj:
	fK = m.G1
	if fK == 0 {
		goto ak
	}
	bx = aX
al:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 5) != 0 {
		goto am
	}
an:
	al = bx
g:
	fO = m.G1
	if fO == 0 {
		goto ao
	}
	by = H
	bz = L
	bA = l
	bB = al
	bC = G
	bD = P
	bE = Q
	bF = R
ap:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 6) != 0 {
		goto aq
	}
ar:
	fR = m.G1
	if fR == 0 {
		goto as
	}
	aY = by
	bG = bz
	bH = bA
	bI = bB
	bJ = A
	bK = bC
	bL = bD
	bM = F
	bN = bE
	bO = bF
at:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	gp = m.G1
	if gp == 0 {
		goto aw
	}
	de = aY
	bV = bG
	bW = bH
	bX = bI
	bY = bJ
	bZ = bK
	b0 = bL
	b1 = bM
	b2 = bN
	b3 = bO
ax:
	gq = m.G1
	if gq == 0 {
		goto ay
	}
	a0 = de
az:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
aB:
	gu = m.G1
	if gu == 0 {
		goto aC
	}
	am = a0
	an = bV
	ao = bW
	ap = bX
	aq = bY
	ar = bZ
	as = b0
	at = b1
	au = b2
	av = b3
h:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
aE:
	gx = m.G1
	if gx == 0 {
		goto aF
	}
	a1 = am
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
	gy = m.G1
	if gy == 0 {
		goto aG
	}
	a2 = a1
aH:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 10) != 0 {
		goto aI
	}
	b9 = a2
aJ:
	g7 = m.G1
	if g7 != 0 {
		goto aK
	}
	ax = base.B2i32(b9 == 0)
aL:
	g8 = m.G1
	if g8 == 0 {
		goto aM
	}
	a6 = aw
aN:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 11) != 0 {
		goto aO
	}
	ba = ax
aP:
	hH = m.G1
	if hH == 0 {
		goto aQ
	}
	dw = ba
aR:
	dx = dw
	bb = a6
aS:
	hI = m.G1
	if hI == 0 {
		goto aT
	}
	bc = dx
aU:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 12) != 0 {
		goto aV
	}
	dN = bc
aW:
	aA = dN
	aB = S
	ae = c
	aC = bb
	aD = T
	aE = d
	aF = I
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = Y
c:
	ir = m.G1
	if ir == 0 {
		goto aX
	}
	dO = aA
	dP = aB
	dQ = ae
	dR = aC
	dS = aD
	dT = aE
	dU = aF
	dV = aG
	dW = aH
	dX = aI
	dY = aJ
	dZ = aK
aY:
	is = m.G1
	if is == 0 {
		goto aZ
	}
	cq = dO
a0:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(dT == 13) != 0 {
		goto a1
	}
a2:
	iw = m.G1
	if iw == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 44
	d4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	d6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(B)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(B)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = d5
	g = ef
	c = d6
	cr = d7
	h = d8
	O = d9
	af = ea
	i = eb
	z = ec
	j = ed
	k = ee
	goto u
a:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = y
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iC)))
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
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 44
	m.StepsLeft = b
	return 0
v:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	d = em
	goto w
x:
	aL = cr
	goto y
z:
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
	cs = c & 3
	if cs != 0 {
		am = C
		an = g
		ao = cs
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
	goto A
B:
	ct = ep
	goto C
D:
	eq = m.G1
	cu = 0
	if base.B2i32(eq == cu)|base.B2i32(d == cu) != 0 {
		goto a4
	}
a5:
	es = m.G1
	if es != 0 {
		goto a6
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = et
a7:
	ag = cv
	goto E
a4:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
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
	goto a5
a6:
	cv = aN
	goto a7
F:
	D = aO
	goto G
H:
	if D != 0 {
		de = C
		bV = g
		bW = ag
		bX = h
		bY = O
		bZ = D
		b0 = i
		b1 = z
		b2 = j
		b3 = k
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag | 8192
	K = base.B2i32(2 <= uint32(C))
	goto I
J:
	if K != 0 {
		aY = C
		bG = g
		bH = K
		bI = h
		bJ = O
		bK = D
		bL = i
		bM = z
		bN = j
		bO = k
		goto at
	}
	ex = base.B2i32(C != 1)
	if C != 1 {
		aA = ex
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
	ey = base.B2i32(E == 2)
	if E == 2 {
		aA = ey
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
	ez = base.B2i32(E == 0)
	if E == 0 {
		a1 = ez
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
	cw = E & 3
	if cw != 0 {
		a1 = cw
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
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	eA = base.B2i32(cx&31 != 7)
	if cx&31 != 7 {
		a1 = eA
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
	eB = m.G0
	cy = 16
	bg = eB - cy
	m.G0 = bg
	m.StepsLeft = b - 1
	cz = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cz
	eC = *(*int32)(unsafe.Add(a, uint32(cz+8)))
	m.StepsLeft = b - 1
	eD = Fn10781(m, eC)
	a = m.M
	b = m.StepsLeft
	m.G0 = bg + cy
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = base.B2i32(eE&31 != 12)
	A = E
	F = base.B2i32(eD != 0)
	goto K
L:
	if aP != 0 {
		by = aP
		bz = g
		bA = K
		bB = h
		bC = D
		bD = i
		bE = j
		bF = k
		goto ap
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cB = cA & -2
	aQ = cA
	aR = cB
	bh = cB
	goto M
N:
	ah = bh
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = base.B2i32(ah == 27862220)
	if ah == 27862220 {
		cE = ah
		cF = cC
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if bi != 0 {
		ah = bi
		goto a8
	}
	bj = bi
	bk = cC
	goto O
P:
	m.StepsLeft = b - 1
	Fn5076(m, aR, 27862220)
	a = m.M
	b = m.StepsLeft
	cD = 1
	eI = m.G1
	if eI == cD {
		n = aQ
		o = aR
		p = c
		q = bj
		r = h
		s = A
		t = bk
		u = i
		v = F
		w = j
		x = k
		y = cD
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cG = 20
	cH = c + cG
	if aQ&1 == 0 {
		goto a9
	}
	bl = cH
ba:
	cI = 0
	cJ = cI
	cK = cI
	G = A + 12
	P = bl
	Q = A + cG
	R = bl + 8
	goto U
a9:
	eL = *(*int32)(unsafe.Add(a, uint32(cH)))
	bl = eL
	goto ba
W:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if aS&8192 == 0 {
		goto bb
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
	cM = G
bc:
	eP = *(*int32)(unsafe.Add(a, uint32(L+cM)))
	ai = eP
	aT = base.B2i32(F == 0)
	goto X
bb:
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if eN <= H {
		aA = H
		aB = L
		ae = c
		aC = bm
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
	eO = *(*int32)(unsafe.Add(a, uint32(Q)))
	cM = eO
	goto bc
Y:
	cN = eQ
	goto Z
aa:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 2) != 0 {
		goto bd
	}
	cO = ai
be:
	e = cO
	goto ab
bd:
	m.StepsLeft = b - 1
	eS = Fn11033(m, ai)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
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
	cO = eS
	goto be
ac:
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	aU = base.B2i32(eV == 27862284)
	goto ad
ae:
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
		goto bf
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if eX&8220 != 0 {
		goto bg
	}
	cR = aV
bh:
	bo = cR
bi:
	cS = *(*int32)(unsafe.Add(a, _consts[7]))
	eZ = base.B2i32(bo != cS)
	if bo != cS {
		l = e
		aa = eZ
		goto b
	}
	e0 = base.B2i32(e == 0)
	if e == 0 {
		l = e
		aa = e0
		goto b
	}
	cT = e & 3
	if cT != 0 {
		l = e
		aa = cT
		goto b
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bp = e1 & 8
	if bp != 0 {
		l = e
		aa = bp
		goto b
	}
	bq = bp
	goto af
m:
	switch e {
	case 0:
		aj = 28506244
		goto d
	default:
	case 2:
		goto bj
	case 6:
		goto bk
	}
	if e&1 != 0 {
		goto bl
	}
	cP = 28507740
bm:
	aj = cP
	goto d
bk:
	aj = 28506240
	goto d
bj:
	aj = 28506236
	goto d
bl:
	cP = 28506172
	goto bm
bf:
	bo = 0
	goto bi
bg:
	cQ = aV
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(cQ+20)))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if eY&8220 != 0 {
		cQ = bn
		goto bn
	}
	cR = bn
	goto bh
ag:
	cU = 0
	e3 = m.G1
	if e3 == 2 {
		goto bo
	}
	f = e
bp:
	fa = m.G1
	if fa == 2 {
		goto bq
	}
	br = cU
br:
	fh = m.G1
	if fh == 0 {
		goto bs
	}
	aW = cU
bt:
	fi = m.G1
	if fi == 0 {
		goto bu
	}
bv:
	fo = m.G1
	c2 = 0
	if base.B2i32(fo == c2)|base.B2i32(br == c2) != 0 {
		goto bw
	}
	bu = f
bx:
	fr = m.G1
	if fr == 0 {
		goto by
	}
	Z = bu
e:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(br == 1) != 0 {
		goto bz
	}
	c4 = Z
bA:
	fv = m.G1
	if fv == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fG = m.G1
	if fG == 1 {
		n = H
		o = L
		p = c
		q = e
		r = bq
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 3
		goto a
	}
	c8 = bv
	goto ah
bo:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	f = e9
	goto bp
n:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = c6
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	c7 = 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + c7
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = c5
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + c7
	bv = 0
	goto j
bq:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	br = fg
	goto br
bs:
	cV = 0
	aW = base.B2i32(f == cV) | base.B2i32(f&3 != cV)
	goto bt
bu:
	if aW == 0 {
		goto bC
	}
	cW = base.I32_rotl(f, int32(31))
	if int32(1)<<(uint(cW)%32)&43 != 0 {
		goto bD
	}
	cX = 0
bE:
	if cX != 0 {
		goto f
	}
	bs = f&1 | 20
bF:
	if uint32(bs) < 4 {
		goto k
	}
	if bs == 26 {
		goto bG
	}
	if aW != 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if bt&31 != 26 {
		goto f
	}
	if bt&127002 == 53274 {
		goto f
	}
	if bt&131072 != 0 {
		goto bH
	}
	c0 = 1610612736
bI:
	c1 = c0
bJ:
	if c1&67633151 != 0 {
		Z = f
		goto e
	}
k:
	fm = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fn = *(*int32)(unsafe.Add(a, _consts[7]))
	if fm != fn {
		Z = f
		goto e
	}
	goto bv
bK:
	if ak&131072 != 0 {
		Z = f
		goto e
	}
	goto k
f:
	fl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c1 = fl
	goto bJ
bC:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	bs = fj & 31
	goto bF
bD:
	cX = base.B2i32(uint32(cW) <= 5)
	goto bE
bG:
	if aW != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak&127007 == 53274 {
		goto bK
	}
	if ak&31 != 26 {
		goto l
	}
	if ak&127002 == 53274 {
		goto l
	}
	if ak&131072 != 0 {
		goto bL
	}
	cY = 1610612736
bM:
	cZ = cY
bN:
	if cZ&67633151 == 0 {
		goto k
	}
	Z = f
	goto e
l:
	fk = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cZ = fk
	goto bN
bL:
	cY = 1879048193
	goto bM
bH:
	c0 = 1879048193
	goto bI
bw:
	m.StepsLeft = b - 1
	fp = Fn9472(m, f)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		c5 = f
		c6 = 0
		goto n
	}
	bu = fp
	goto bx
by:
	bv = bu
	goto j
bz:
	m.StepsLeft = b - 1
	ft = Fn9527(m, Z)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	fu = m.G1
	if fu == c3 {
		c5 = Z
		c6 = c3
		goto n
	}
	c4 = ft
	goto bA
bB:
	bv = c4
	goto j
ai:
	m.StepsLeft = b - 1
	fI = Fn9432(m, P, l)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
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
	aX = fI
	goto aj
ak:
	if aX != 0 {
		al = aX
		goto g
	}
	fL = base.B2i32(l == 0)
	if l == 0 {
		al = fL
		goto g
	}
	bw = l & 3
	if bw != 0 {
		al = bw
		goto g
	}
	bx = bw
	goto al
am:
	m.StepsLeft = b - 1
	Fn5606(m, c, l)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		n = H
		o = L
		p = c
		q = l
		r = bx
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 5
		goto a
	}
	goto an
ao:
	H = H + 1
	L = L + 4
	bm = l
	cL = al
	goto V
aq:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25185210)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		n = by
		o = bz
		p = c
		q = bA
		r = bB
		s = A
		t = bC
		u = bD
		v = F
		w = bE
		x = bF
		y = 6
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	c9 = 0
	fT = m.G1
	if fT == 2 {
		goto bO
	}
	aZ = aY
	bQ = c9
	bR = 1
bP:
	f1 = m.G1
	if f1 == 2 {
		goto bQ
	}
	bS = c9
bR:
	f8 = m.G1
	da = 0
	if base.B2i32(f8 == da)|base.B2i32(bS == da) != 0 {
		goto bS
	}
	bT = aZ
bT:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(bS == 1) != 0 {
		goto bU
	}
bV:
	gd = m.G1
	if gd == 0 {
		goto bW
	}
bX:
	gn = m.G1
	if gn == 1 {
		n = aY
		o = bG
		p = c
		q = bH
		r = bI
		s = bJ
		t = bK
		u = bL
		v = bM
		w = bN
		x = bO
		y = 7
		goto a
	}
	goto av
bO:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bP)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	aZ = fY
	bQ = fZ
	bR = f0
	goto bP
o:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = dd
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dc
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bR
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	goto bX
bQ:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bS = f7
	goto bR
bS:
	m.StepsLeft = b - 1
	f9 = Fn10800(m, aZ, bQ, bR)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		dc = aZ
		dd = 0
		goto o
	}
	bT = f9
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn5210(m, bT)
	a = m.M
	b = m.StepsLeft
	db = 1
	gc = m.G1
	if gc == db {
		dc = bT
		dd = db
		goto o
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	gr = *(*int32)(unsafe.Add(a, _consts[51]))
	a0 = gr
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5036(m, a0, 25185104, 0)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		n = a0
		o = bV
		p = c
		q = bW
		r = bX
		s = bY
		t = bZ
		u = b0
		v = b1
		w = b2
		x = b3
		y = 8
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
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
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gz = *(*int32)(unsafe.Add(a, _consts[78]))
	a2 = gz
	goto aH
aI:
	b4 = 0
	gB = m.G1
	if gB == 2 {
		goto bY
	}
	b5 = I
	a4 = a2
	df = b4
	dg = b4
bZ:
	gK = m.G1
	if gK == 2 {
		goto b0
	}
	dh = b4
b1:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	b7 = df
	b8 = dg
b3:
	gT = m.G1
	dj = 0
	if base.B2i32(gT == dj)|base.B2i32(dh == dj) != 0 {
		goto b4
	}
	dl = a4
b5:
	gW = m.G1
	if gW == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g6 = m.G1
	if g6 == 1 {
		n = a2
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
	b9 = dm
	goto aJ
bY:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(a3)))
	gH = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	b5 = gG
	a4 = gH
	df = gJ
	dg = gI
	goto bZ
b7:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = dk
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b5
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = b7
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 16
	dm = 0
	goto p
b0:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	dh = gQ
	goto b1
b2:
	gS = m.G0
	b6 = gS - 16
	m.G0 = b6
	di = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = di
	b7 = di
	b8 = b6
	goto b3
b4:
	dk = 0
	m.StepsLeft = b - 1
	gU = Fn10847(m, b7, b5, a4, dk)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto b7
	}
	dl = gU
	goto b5
b6:
	m.G0 = b8 + 16
	dm = dl
	goto p
aK:
	ax = b9
	goto aL
aM:
	if ax != 0 {
		a6 = 3169
		goto aN
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[78]))
	dx = ax
	bb = g9
	goto aS
aO:
	ca = 0
	hb = m.G1
	if hb == 2 {
		goto b8
	}
	cb = I
	a8 = 3169
	dn = ca
	do = ca
b9:
	hk = m.G1
	if hk == 2 {
		goto ca
	}
	dp = ca
cb:
	hr = m.G1
	if hr == 0 {
		goto cc
	}
	cd = dn
	ce = do
cd:
	ht = m.G1
	dr = 0
	if base.B2i32(ht == dr)|base.B2i32(dp == dr) != 0 {
		goto ce
	}
	dt = a8
cf:
	hw = m.G1
	if hw == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hG = m.G1
	if hG == 1 {
		n = ax
		o = S
		p = c
		q = a6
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
	ba = du
	goto aP
b8:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(a7)))
	hh = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	cb = hg
	a8 = hh
	dn = hj
	do = hi
	goto b9
ch:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = ds
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cb
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cd
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 16
	du = 0
	goto q
ca:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	dp = hq
	goto cb
cc:
	hs = m.G0
	cc = hs - 16
	m.G0 = cc
	dq = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = dq
	cd = dq
	ce = cc
	goto cd
ce:
	ds = 0
	m.StepsLeft = b - 1
	hu = Fn10847(m, cd, cb, a8, ds)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto ch
	}
	dt = hu
	goto cf
cg:
	m.G0 = ce + 16
	du = dt
	goto q
aQ:
	dv = base.B2i32(ba == 0)
	if ba == 0 {
		dO = dv
		dP = S
		dQ = c
		dR = a6
		dS = T
		dT = d
		dU = I
		dV = U
		dW = V
		dX = W
		dY = X
		dZ = Y
		goto aY
	}
	dw = dv
	goto aR
aT:
	hJ = m.G0
	dy = 16
	cf = hJ - dy
	m.G0 = cf
	m.StepsLeft = b - 1
	dz = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dz
	hK = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	m.StepsLeft = b - 1
	hL = Fn10781(m, hK)
	a = m.M
	b = m.StepsLeft
	m.G0 = cf + dy
	if hL != 0 {
		goto ci
	}
	dA = 4377
cj:
	bc = dA
	goto aU
ci:
	dA = 4376
	goto cj
aV:
	bd = 0
	hN = m.G1
	if hN == 2 {
		goto ck
	}
	cg = I
	be = bb
	ch = bd
	ay = bc
	ci = c
	dB = bd
cl:
	hY = m.G1
	if hY == 2 {
		goto cm
	}
	cj = bd
cn:
	h5 = m.G1
	if h5 == 0 {
		goto co
	}
	bf = cg
	cl = ch
	az = dB
cp:
	h7 = m.G1
	if bf != 0 {
		goto cq
	}
	dC = 1
cr:
	cm = 0
	h8 = m.G1
	if base.B2i32(h8 == cm)|base.B2i32(cj == cm) != 0 {
		goto cs
	}
	dD = cm
ct:
	if dD != 0 {
		goto cu
	}
	cn = cl
cv:
	ib = m.G1
	if ib == 0 {
		goto cw
	}
	co = bf
	cp = be
cx:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(cj == 1) != 0 {
		goto cy
	}
	dH = ay
cz:
	ig = m.G1
	if ig == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iq = m.G1
	if iq == 1 {
		n = bc
		o = S
		p = c
		q = bb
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
	dN = dM
	goto aW
ck:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 24
	hR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(ac)))
	hT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	cg = hS
	be = hT
	ch = hU
	ay = hV
	ci = hW
	dB = hX
	goto cl
s:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = dL
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dI
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = az
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 24
	dM = 0
	goto r
cm:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	cj = h4
	goto cn
co:
	h6 = m.G0
	ab = h6 - 32
	m.G0 = ab
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cg
	bf = base.B2i32(ay == ck)
	cl = ck
	az = ab
	goto cp
cq:
	dC = h7
	goto cr
cs:
	dD = dC
	goto ct
cu:
	dE = 0
	m.StepsLeft = b - 1
	h9 = Fn8050(m, ay, ci, dE, -1)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		dI = bf
		dJ = be
		dK = cl
		dL = dE
		goto s
	}
	cn = h9
	goto cv
cw:
	dF = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = dF
	co = az + 8
	cp = dF
	goto cx
cy:
	m.StepsLeft = b - 1
	id = Fn11041(m, 5019, co, cn, cp)
	a = m.M
	b = m.StepsLeft
	dG = 1
	ie = m.G1
	if ie == dG {
		dI = co
		dJ = cp
		dK = cn
		dL = dG
		goto s
	}
	dH = id
	goto cz
cA:
	m.G0 = az + 32
	dM = dH
	goto r
aX:
	m.StepsLeft = b
	return ae
aZ:
	it = *(*int32)(unsafe.Add(a, _consts[41]))
	cq = it
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5036(m, cq, 25271100, 0)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		n = cq
		o = dP
		p = dQ
		q = dR
		r = dS
		s = dU
		t = dV
		u = dW
		v = dX
		w = dY
		x = dZ
		y = 13
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9214(m *base.Module, l0 int32, l1 int32) int32 {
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
	cC = *(*int32)(unsafe.Add(a, _consts[79]))
	at = cC
	A = 2
	c = bv
	goto k
l:
	m.StepsLeft = b - 1
	cE = Fn7598(m, e, at)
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
	bz = base.B2i32(S == 27862220)
	if S == 27862220 {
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
	Fn5076(m, C, 27862220)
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
	if ax == 27862220 {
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
	Fn5076(m, av, 27862220)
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
	bL = base.B2i32(U == 27862220)
	if U == 27862220 {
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
	Fn5076(m, F, 27862220)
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
	Fn9189(m, d, 4381, K)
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
	bU = base.B2i32(Y == 27862220)
	if Y == 27862220 {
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
	Fn5076(m, G, 27862220)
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
	Fn9189(m, t, 4381, aB)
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
	if aD == 27862220 {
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
	Fn5076(m, aC, 27862220)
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
	Fn9189(m, N, 4381, aa)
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
	Fn5077(m, Q, 25185210)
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
	Fn5077(m, R, 25185210)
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
	Fn5077(m, aF, 25185210)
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
	Fn5077(m, aG, 25185210)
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
	Fn5077(m, br, 25185210)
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
func Fn9256(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ds, dt, du, dv, dw, y, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, i, j, b0, P, Q, b1, R, f, k, g, h, dI, dJ, dK int32
	var dL, dM, dN, dO, l, dP, dQ, a6, dR, aF, E, dS, b2, dT, dU, a7 int32
	var dV, aG, dW, dX, b3, b4, dY, b5, b6, b7, b8, a8, Y, Z, dZ, ae int32
	var d0, b9, a9, ba, bb, d1, ca, d2, d3, aH, cb, d4, cc, d5, bc, af int32
	var aI, d6, d7, d8, e, cd, aJ, F, G, d9, ea, ce, aK, eb, aL, aa int32
	var ec, cf, cg, ed, ch, ci, aM, bd, aN, ee, ag, cj, be, bf, bg, ef int32
	var eg, eh, ck, cl, ei, cm, cn, co, ej, bh, cp, cq, cr, cs, S, B int32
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
	f = A
	k = A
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
		bV = f
		bW = k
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
	S = f
	B = cl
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
	ap = S
	aq = B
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
	f = dE
	k = dD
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
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = t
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
	dR = *(*int32)(unsafe.Add(a, _consts[79]))
	aF = dR
	E = a6
	goto z
A:
	m.StepsLeft = b - 1
	dT = Fn7598(m, j, aF)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = i
		p = aF
		q = P
		r = Q
		s = R
		t = f
		u = k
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
		ax = f
		ay = k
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
		ax = f
		ay = k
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
		ax = f
		ay = k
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
	d0 = base.B2i32(ae == 27862220)
	if ae == 27862220 {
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
	Fn5076(m, Z, 27862220)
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
		t = f
		u = k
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
	Fn9189(m, j, 4398, af)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		o = af
		p = aH
		q = aI
		r = Y
		s = Z
		t = f
		u = k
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
		K = f
		L = k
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
		K = f
		L = k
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
		K = f
		L = k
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
		ap = f
		aq = k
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
		ap = f
		aq = k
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
		ap = f
		aq = k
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
	cj = base.B2i32(ag == 27862220)
	if ag == 27862220 {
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
	Fn5076(m, aM, 27862220)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = e
		p = aM
		q = aa
		r = bf
		s = aN
		t = f
		u = bg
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
	S = bh
	B = j + 12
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
	bV = S
	bW = B
	bX = T
	bY = U
	goto m
n:
	eo = *(*int32)(unsafe.Add(a, uint32(cv+H)))
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = base.B2i32(ep == 27862284)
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
	cz = *(*int32)(unsafe.Add(a, _consts[7]))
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
		ai = 28506244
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
	cw = 28507740
a6:
	ai = cw
	goto c
a4:
	ai = 28506240
	goto c
a3:
	ai = 28506236
	goto c
a5:
	cw = 28506172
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
		t = S
		u = B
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
	eR = *(*int32)(unsafe.Add(a, _consts[7]))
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
	eT = Fn9472(m, d)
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
	eX = Fn9527(m, V)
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
	fc = Fn9432(m, S, n)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = e
		p = W
		q = n
		r = C
		s = H
		t = S
		u = B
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
	Fn5606(m, e, n)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		o = e
		p = bt
		q = n
		r = C
		s = H
		t = S
		u = B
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
	Fn5077(m, e, 25185210)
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
	Fn5077(m, ab, 25185210)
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
	fr = *(*int32)(unsafe.Add(a, _consts[78]))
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
	cT = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cT
	bx = cT
	by = bw
	goto bD
bE:
	cV = 0
	m.StepsLeft = b - 1
	fM = Fn10847(m, bx, bv, aV, cV)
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
	f1 = *(*int32)(unsafe.Add(a, _consts[78]))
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
	c1 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c1
	bD = c1
	bE = bC
	goto bN
bO:
	c3 = 0
	m.StepsLeft = b - 1
	gm = Fn10847(m, bD, bB, aZ, c3)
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
	aD = 4399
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
	gY = Fn8050(m, aD, bI, c9, -1)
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
	da = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = da
	bO = aE + 8
	bP = da
	goto b5
b6:
	m.StepsLeft = b - 1
	g2 = Fn11041(m, 5019, bO, bN, bP)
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
	hh = *(*int32)(unsafe.Add(a, _consts[41]))
	bZ = hh
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5036(m, bZ, 25271100, 0)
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
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, dF, dG, dH, dI, dJ, c, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, O, by, aZ, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, d5, d6, d7, d8, d9, ea, eb, bR, ec, bS, bT, bU, bV, bW, a0 int32
	var bX, bY, bZ, ed, b0, b1, b2, o, b3, b4, b5, b6, b7, b8, b9, ca int32
	var a1, cb, V, cc, cd, ar, a2, a3, ce, cf, cg, ch, ci, ee, cj, ck int32
	var ef, cl, cm, cn, as, W, a4, co, at, cp, cq, a5, P, s, a6, a7 int32
	var a8, a9, ba, eg, cr, cs, X, ct, au, eh, cu, cv, cw, cx, cy, cz int32
	var t, h, i, cA, bb, j, p, av, aw, bc, ax, ay, az, ei, ej, aA int32
	var ek, aB, Y, el, cB, cC, em, cD, f, cE, cF, cG, q, k, l, n int32
	var cH, cI, r, en, eo, bd, aC, ep, cJ, be, aD, cK, eq, er, aE, aF int32
	var es, cL, et, eu, Q, ev, cM, ew, cN, ex, cO, cP, cQ, cR, aG, cS int32
	var ey, cT, bf, cU, aH, cV, aI, ez, cW, cX, Z, aa, eA, aJ, bg, bh int32
	var R, F, G, H, I, J, K, eB, eC, cY, eD, g, eE, bi, ab, eF int32
	var ac, S, eG, eH, eI, eJ, aK, cZ, eK, u, ad, aL, c0, eL, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, ae, af, ag, T, ah, ai, aj, ak, al int32
	var am, an, ao, eM, da, eN, eO, db, bj, dc, eP, dd, bk, bl, eQ, de int32
	var v, w, x, y, L, N, z, A, B, C, D, E, eR, eS, bm, aM int32
	var ap, bn, bo, bp, bq, br, bs, bt, bu, bv, eT, df, bw, eU, dg, eV int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, eW, eX, du int32
	var aN, aq, U, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, eY, bx, eZ int32
	var aY, e0, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, e1, e2, e3, e4 int32
	var e5, e6, d, e7, e8, e9 int32
	e = 0
	dF = m.G1
	if dF == 2 {
		goto h
	}
	O = l0
	by = l1
	aZ = l2
	bz = e
	bA = e
	bB = e
	bC = e
	bD = e
	bE = e
	bF = e
	bG = e
	bH = e
	bI = e
	bJ = e
	bK = e
	bL = e
	bM = e
	bN = e
	bO = e
	bP = e
	bQ = e
i:
	d5 = m.G1
	if d5 == 2 {
		goto j
	}
	bR = e
k:
	ec = m.G1
	if ec == 0 {
		goto l
	}
	bW = bz
	a0 = bC
	bX = bF
	bY = bK
	bZ = bL
m:
	ed = m.G1
	if ed == 0 {
		goto n
	}
	b0 = bH
	b1 = bM
	b2 = bN
o:
	o = O
	b3 = by
	b4 = aZ
	b5 = bW
	b6 = bA
	b7 = bB
	b8 = a0
	b9 = bD
	ca = bE
	a1 = bX
	cb = bG
	V = b0
	cc = bI
	cd = bJ
	ar = bY
	a2 = bZ
	a3 = b1
	ce = b2
	cf = bO
	cg = bP
	ch = bQ
	ci = bR
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = m.G1
	if ee == 0 {
		goto q
	}
	cl = b7
	cm = b8
	cn = cb
r:
	as = b3
	W = b4
	a4 = b5
	co = b6
	at = cl
	cp = cm
	cq = b9
	a5 = ca
	P = a1
	s = cn
	a6 = cc
	a7 = cd
	a8 = cf
	a9 = cg
	ba = ch
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = m.G1
	if eg == 0 {
		goto t
	}
	X = co
	ct = cp
	au = cq
u:
	eh = m.G1
	if eh == 0 {
		goto v
	}
	cz = a4
	t = a6
w:
	h = as
	i = W
	cA = cz
	bb = X
	j = at
	p = ct
	av = au
	aw = a5
	bc = a7
	ax = a8
	ay = a9
	az = ba
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto y
	}
	aA = cA
z:
	ek = m.G1
	if ek == 0 {
		goto A
	}
	f = aA
	cE = bb
	cF = av
	cG = bc
	q = ax
	k = ay
	l = az
B:
	n = cE
	cH = cF
	cI = aw
	r = cG
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = m.G1
	if en == 0 {
		goto D
	}
	bd = cH
	aC = cI
E:
	ep = m.G1
	if ep == 0 {
		goto F
	}
	aE = bd
	aF = aC
G:
	es = m.G1
	cL = 0
	if base.B2i32(es == cL)|base.B2i32(ci == cL) != 0 {
		goto H
	}
	Q = aE
I:
	ev = m.G1
	if ev == 0 {
		goto J
	}
	cQ = Q
	cR = aF
K:
	aG = cQ
	cS = cR
L:
	ey = m.G1
	if ey == 0 {
		goto M
	}
	aI = cS
N:
	ez = m.G1
	if aI != 0 {
		goto O
	}
	cW = 1
P:
	if cW == 0 {
		v = h
		w = i
		x = f
		y = n
		L = j
		N = p
		z = aG
		A = aI
		B = r
		C = q
		D = k
		E = l
		goto a
	}
	cX = j
	Z = aG
	aa = aI
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	bg = f
	bh = n
	R = cX
	F = Z
	G = aa
	H = r
	I = q
	J = k
	K = l
S:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(ci == 1) != 0 {
		goto T
	}
	g = bg
U:
	eE = m.G1
	if eE == 0 {
		goto V
	}
	c5 = h
	c6 = i
	c7 = bh
	c8 = R
	c9 = p
W:
	ae = c5
	af = c6
	ag = g
	T = c7
	ah = c8
	ai = c9
	aj = F
	ak = G
	al = H
	am = I
	an = J
	ao = K
b:
	eM = m.G1
	if eM == 0 {
		goto X
	}
	v = ae
	w = af
	x = ag
	y = T
	L = ah
	N = ai
	z = aj
	A = ak
	B = al
	C = am
	D = an
	E = ao
a:
	eR = m.G1
	if eR == 0 {
		goto Y
	}
	bm = v
	aM = w
	ap = x
	bn = y
	bo = L
	bp = z
	bq = A
	br = t
	bs = B
	bt = C
	bu = D
	bv = E
Z:
	eT = m.G1
	if eT == 0 {
		goto aa
	}
	dg = s
ab:
	eV = m.G1
	if eV == 0 {
		aY = aM
		goto e
	}
	dh = bm
	di = aM
	dj = ap
	dk = bn
	dl = bo
	dm = bp
	dn = bq
	do = dg
	dp = br
	dq = bs
	dr = bt
	ds = bu
	dt = bv
ac:
	eW = m.G1
	if eW == 0 {
		goto ad
	}
	du = dj
ae:
	aN = dh
	aq = di
	U = du
	aO = dk
	aP = dl
	aQ = dm
	aR = dn
	aS = do
	aT = dp
	aU = dq
	aV = dr
	aW = ds
	aX = dt
c:
	eY = m.G1
	if eY == 0 {
		goto af
	}
ag:
	aY = aq
e:
	e0 = m.G1
	if e0 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 84
	dJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = dK
	by = d4
	aZ = dL
	bz = dM
	bA = dN
	bB = dO
	bC = dP
	bD = dQ
	bE = dR
	bF = dS
	bG = dT
	bH = dU
	bI = dV
	bJ = dW
	bK = dX
	bL = dY
	bM = dZ
	bN = d0
	bO = d1
	bP = d2
	bQ = d3
	goto i
f:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = dE
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dy
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dA
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = dB
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dD
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 84
	m.StepsLeft = b
	return 0
j:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bR = eb
	goto k
l:
	bS = O + 16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = O + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = bT
	a0 = base.B2i32(uint32(bT) <= uint32(bV))
	bX = bV
	bY = bS
	bZ = bU
	goto m
n:
	if a0 != 0 {
		aY = aZ
		goto e
	}
	b0 = O + 20
	b1 = O + 3
	b2 = O + 8
	goto o
q:
	cj = 12
	ck = a1 * cj
	ef = *(*int32)(unsafe.Add(a, uint32(V)))
	cl = ef
	cm = ck
	cn = ck + cj
	goto r
t:
	cr = at + s
	cs = *(*int32)(unsafe.Add(a, uint32(cr-12)))
	X = cr
	ct = cs
	au = base.B2i32(cs == -1)
	goto u
v:
	if au != 0 {
		bm = as
		aM = W
		ap = a4
		bn = X
		bo = at
		bp = au
		bq = a5
		br = a6
		bs = a7
		bt = a8
		bu = a9
		bv = ba
		goto Z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X-8)))
	cv = 0
	cw = base.B2i32(W == cv)
	if cw == cv {
		goto ai
	}
	cy = cw
aj:
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	cz = cy
	t = cu
	goto w
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(X-4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	cy = cx
	goto aj
y:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aA = base.B2i32(4 < uint32(ej))
	goto z
A:
	if aA != 0 {
		bg = aA
		bh = bb
		R = j
		F = av
		G = aw
		H = bc
		I = ax
		J = ay
		K = az
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ar)))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)))
	el = base.B2i32(uint32(aB) <= uint32(Y))
	if uint32(aB) <= uint32(Y) {
		aN = h
		aq = i
		U = aB
		aO = el
		aP = j
		aQ = av
		aR = aw
		aS = s
		aT = t
		aU = Y
		aV = ax
		aW = ay
		aX = az
		goto c
	}
	cB = 12
	cC = o + cB
	em = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	f = aB
	cE = j + Y*cB
	cF = cD
	cG = Y
	q = cC
	k = em
	l = cD
	goto B
D:
	eo = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = 0
	aC = base.B2i32(p != eo)
	goto E
F:
	if aC != 0 {
		aG = bd
		cS = aC
		goto L
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	be = base.B2i32(t != cJ)
	if be != 0 {
		eq = *(*int32)(unsafe.Add(a, uint32(ce)))
		er = *(*int32)(unsafe.Add(a, uint32(eq)))
		aE = cJ
		aF = er
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	cK = base.B2i32(aD == j)
	if aD == j {
		cX = cK
		Z = aD
		aa = be
		goto Q
	}
	v = h
	w = i
	x = f
	y = n
	L = cK
	N = p
	z = aD
	A = be
	B = r
	C = q
	D = k
	E = l
	goto a
H:
	m.StepsLeft = b - 1
	et = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, t, aE)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		dv = f
		dw = n
		dx = j
		dy = aE
		dz = aF
		dA = r
		dB = q
		dC = k
		dD = l
		dE = 0
		goto f
	}
	Q = et
	goto I
J:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ew = base.B2i32(l != cM)
	if l != cM {
		v = h
		w = i
		x = f
		y = n
		L = j
		N = p
		z = Q
		A = ew
		B = r
		C = q
		D = k
		E = l
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ar)))
	ex = base.B2i32(cN != f)
	if cN != f {
		v = h
		w = i
		x = f
		y = n
		L = j
		N = p
		z = Q
		A = ex
		B = r
		C = q
		D = k
		E = l
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	cP = base.B2i32(k != cO)
	if k != cO {
		v = h
		w = i
		x = f
		y = n
		L = j
		N = p
		z = Q
		A = cP
		B = r
		C = q
		D = k
		E = l
		goto a
	}
	cQ = base.B2i32(Q == 0)
	cR = cP
	goto K
M:
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = base.B2i32(j != cT)
	if j != cT {
		goto g
	}
	if aG != 0 {
		goto g
	}
	cU = n + 12
	aH = r + 1
	cV = base.B2i32(aH == f)
	if aH == f {
		aN = h
		aq = i
		U = f
		aO = cU
		aP = j
		aQ = cV
		aR = bf
		aS = s
		aT = t
		aU = aH
		aV = q
		aW = k
		aX = l
		goto c
	}
	n = cU
	cH = cV
	cI = bf
	r = aH
	goto C
g:
	aI = bf
	goto N
O:
	cW = ez
	goto P
R:
	aJ = r + 2
	switch aJ {
	case 0:
		v = h
		w = i
		x = f
		y = n
		L = aJ
		N = p
		z = Z
		A = aa
		B = r
		C = q
		D = k
		E = l
		goto a
	case 1:
		aN = h
		aq = i
		U = f
		aO = n
		aP = aJ
		aQ = Z
		aR = aa
		aS = s
		aT = t
		aU = r
		aV = q
		aW = k
		aX = l
		goto c
	default:
		ae = h
		af = i
		ag = f
		T = n
		ah = aJ
		ai = p
		aj = Z
		ak = aa
		al = r
		am = q
		an = k
		ao = l
		goto b
	}
T:
	m.StepsLeft = b - 1
	eC = Fn9398(m, o, p, t)
	a = m.M
	b = m.StepsLeft
	cY = 1
	eD = m.G1
	if eD == cY {
		dv = bg
		dw = bh
		dx = R
		dy = F
		dz = G
		dA = H
		dB = I
		dC = J
		dD = K
		dE = cY
		goto f
	}
	g = eC
	goto U
V:
	bi = g + 2
	switch bi {
	case 0:
		v = h
		w = i
		x = g
		y = bi
		L = R
		N = p
		z = F
		A = G
		B = H
		C = I
		D = J
		E = K
		goto a
	case 1:
		dh = h
		di = i
		dj = g
		dk = bi
		dl = R
		dm = F
		dn = G
		do = s
		dp = t
		dq = H
		dr = I
		ds = J
		dt = K
		goto ac
	default:
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 5 <= uint32(ab) {
		goto ak
	}
	ac = 0
al:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	switch S {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ac+g<<2)))
	aK = eJ
d:
	if 5 <= uint32(ab) {
		goto ap
	}
	u = 0
	ad = ab
aq:
	aL = R + aK*12 - 24
	switch S {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	c4 = u + g<<2
	*(*int32)(unsafe.Add(a, uint32(c4))) = 1
	c5 = c4
	c6 = S
	c7 = aL
	c8 = u
	c9 = ad
	goto W
ak:
	eF = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ac = int32(int64(eF) + int64(int32(12)<<(uint(ab)%32)))
	goto al
ao:
	eI = *(*int32)(unsafe.Add(a, uint32(ac+g<<2)))
	aK = eI
	goto d
an:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(ac+g<<1))))
	aK = eH
	goto d
am:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(g+ac))))
	aK = eG
	goto d
ap:
	cZ = int32(12) << (uint(ab) % 32)
	eK = *(*int32)(unsafe.Add(a, uint32(o+20)))
	u = int32(int64(cZ) + int64(eK))
	ad = cZ
	goto aq
at:
	c3 = u + g<<2
	*(*int32)(unsafe.Add(a, uint32(c3))) = 1
	ae = c3
	af = S
	ag = g
	T = aL
	ah = u
	ai = ad
	aj = F
	ak = G
	al = H
	am = I
	an = J
	ao = K
	goto b
as:
	c1 = 1
	c2 = u + g<<(uint(c1)%32)
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(c1)
	ae = c2
	af = S
	ag = g
	T = aL
	ah = u
	ai = ad
	aj = F
	ak = G
	al = H
	am = I
	an = J
	ao = K
	goto b
ar:
	c0 = g + u
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(eL)
	ae = c0
	af = S
	ag = g
	T = aL
	ah = u
	ai = ad
	aj = F
	ak = G
	al = H
	am = I
	an = J
	ao = K
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	da = o + 12
	eN = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = eN - 1
	eO = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if eO != P {
		goto au
	}
	db = P + 1
	bj = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if uint32(db) < uint32(bj) {
		goto av
	}
	dc = db
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(o+20)))
	dd = P
	bk = s + eP
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = dd + 1
	if uint32(bj) <= uint32(bl) {
		goto ay
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if eQ == -1 {
		dd = bl
		bk = bk + 12
		goto ax
	}
	de = bl
az:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = de
	m.StepsLeft = b
	return 1
au:
	m.StepsLeft = b
	return 1
av:
	dc = bj
	goto aw
ay:
	de = dc
	goto az
Y:
	eS = *(*int32)(unsafe.Add(a, uint32(V)))
	h = v
	i = w
	cA = x
	bb = y
	j = eS
	p = N
	av = z
	aw = A
	bc = B
	ax = C
	ay = D
	az = E
	goto x
aa:
	df = s + 12
	bw = P + 1
	eU = base.B2i32(uint32(bw) < uint32(ap))
	if uint32(bw) < uint32(ap) {
		as = bm
		W = aM
		a4 = ap
		co = bn
		at = bo
		cp = eU
		cq = bp
		a5 = bq
		P = bw
		s = df
		a6 = br
		a7 = bs
		a8 = bt
		a9 = bu
		ba = bv
		goto s
	}
	dg = df
	goto ab
ad:
	eX = *(*int32)(unsafe.Add(a, uint32(ar)))
	du = eX
	goto ae
af:
	bx = *(*int32)(unsafe.Add(a, uint32(a2)))
	eZ = base.B2i32(uint32(bx) < uint32(U))
	if uint32(bx) < uint32(U) {
		b3 = aN
		b4 = aq
		b5 = U
		b6 = aO
		b7 = aP
		b8 = eZ
		b9 = aQ
		ca = aR
		a1 = bx
		cb = aS
		cc = aT
		cd = aU
		cf = aV
		cg = aW
		ch = aX
		goto p
	}
	goto ag
ah:
	if aY != 0 {
		goto aA
	}
aB:
	m.StepsLeft = b
	return 0
aA:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	goto aB
}
func Fn9490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = Fn4605(m, p, c, l)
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
	b7 = Fn4605(m, D, c, l)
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
func Fn9592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c8, c9, da, db, dc, k, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, g, f, ao, bD, bE, bF, bG, a3, bH, a4, a5, Z int32
	var aa, dq, dr, ds, dt, du, dv, dw, s, dx, dy, ap, dz, dA, dB, bI int32
	var bJ, a6, aq, n, v, i, dC, bK, a7, dD, bL, dE, dF, ar, dG, bM int32
	var bN, bO, dH, dI, a8, dJ, dK, bP, ab, a9, c, d, dL, dM, bQ, ba int32
	var j, dN, dO, bR, dP, bb, dQ, bc, dR, bS, bT, bd, bU, be, bV, as int32
	var ac, dS, bf, bW, dT, r, t, ad, K, dU, bX, dV, dW, bY, bZ, b0 int32
	var at, bg, b1, Q, dX, au, b2, av, aw, dY, dZ, d0, ax, d1, b3, d2 int32
	var b4, b5, L, d3, b6, b7, ae, bh, b8, d4, ay, b9, az, aA, d5, d6 int32
	var d7, aB, d8, ca, d9, aC, cb, cc, ea, N, af, ag, ah, aD, eb, ec int32
	var ed, aE, ee, aF, ai, u, cd, aG, aH, aj, aI, aJ, ef, aK, ak, eg int32
	var eh, ei, aL, ej, ek, aM, R, bi, e, o, S, aN, aO, el, em, en int32
	var bj, T, U, ce, bk, cf, cg, ch, ci, eo, cj, ck, cl, bl, V, cm int32
	var ep, aP, eq, er, es, cn, co, bm, bn, cp, cq, cr, cs, ct, cu, aQ int32
	var cv, bo, aR, O, al, aS, cw, aT, aU, cx, et, bp, cy, cz, cA, cB int32
	var p, eu, W, cC, cD, bq, cE, cF, cG, ev, cH, cI, br, cJ, cK, X int32
	var ew, aV, ex, ey, ez, cL, cM, bs, cN, bt, cO, cP, cQ, cR, cS, aW int32
	var cT, bu, aX, bv, Y, bw, cU, aY, aZ, cV, eA, cW, cX, cY, bx, am int32
	var eB, cZ, eC, c0, c1, eD, c2, a0, a1, eE, eF, eG, w, eH, by, eI int32
	var a2, eJ, eK, eL, an, eM, c3, bz, c4, bA, bB, bC, eN, c5, c6, P int32
	var x, eO, c7, h, eP, y, z, A, B, C, D, E, F, G, H, I int32
	var J, eQ, eR, eS, eT, eU, eV, l, eW, eX, eY int32
	q = 0
	c8 = m.G1
	if c8 == 2 {
		goto o
	}
	g = l0
	f = l1
	ao = l2
	bD = q
	bE = q
	bF = q
	bG = q
	a3 = q
	bH = q
	a4 = q
	a5 = q
	Z = q
	aa = q
p:
	dq = m.G1
	if dq == 2 {
		goto q
	}
	s = q
r:
	dx = m.G1
	if dx == 0 {
		goto s
	}
	a6 = bD
	aq = bE
	n = bF
	v = bG
	i = bH
t:
	dC = m.G1
	if aq != 0 {
		goto u
	}
	bK = 1
v:
	a7 = 0
	dD = m.G1
	if base.B2i32(dD == a7)|base.B2i32(s == a7) != 0 {
		goto w
	}
	bL = a7
x:
	if bL != 0 {
		goto y
	}
	ar = a6
z:
	dG = m.G1
	if dG == 0 {
		goto A
	}
	ab = ar
	a9 = aq
	c = a3
	d = a4
B:
	dL = m.G1
	if dL == 0 {
		goto C
	}
	ba = a9
	j = a5
D:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(s == 1) != 0 {
		goto E
	}
	bb = ab
F:
	dQ = m.G1
	if dQ != 0 {
		goto G
	}
	bc = base.B2i32(bb == 0)
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	as = bc
	ac = ba
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	r = as
	t = v
	ad = Z
	K = aa
L:
	dU = m.G1
	if dU == 0 {
		goto M
	}
	b0 = g
	at = ad
N:
	bg = b0
	b1 = f
	Q = ac
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto P
	}
	av = bg
	aw = b1
Q:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(s == 2) != 0 {
		goto R
	}
	ax = Q
S:
	d1 = m.G1
	if ax != 0 {
		goto T
	}
	b3 = 1
U:
	if b3 == 0 {
		bg = av
		b1 = aw
		Q = ax
		goto O
	}
	d2 = m.G1
	if d2 == 0 {
		h = r
		goto a
	}
	b4 = av
	b5 = aw
	L = ax
V:
	d3 = m.G1
	if d3 == 0 {
		goto W
	}
	b6 = b4
	b7 = b5
X:
	ae = b6
	bh = b7
	b8 = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	az = bh
	aA = b8
aa:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(s == 3) != 0 {
		goto ab
	}
	aB = ae
ac:
	d8 = m.G1
	if aB != 0 {
		goto ad
	}
	ca = 1
ae:
	if ca == 0 {
		ae = aB
		bh = az
		b8 = aA
		goto Y
	}
	d9 = m.G1
	if d9 == 0 {
		h = r
		goto a
	}
	aC = aB
	cb = az
	cc = aA
af:
	ea = m.G1
	if ea == 0 {
		goto ag
	}
	N = aC
	af = cb
	ag = L
	ah = cc
	aD = at
e:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(s == 4) != 0 {
		goto ah
	}
	aE = aD
ai:
	ee = m.G1
	if ee == 0 {
		goto aj
	}
	ai = N
	u = af
	cd = r
	aG = ag
	aH = t
	aj = ah
	aI = aE
	aJ = K
ak:
	ef = m.G1
	if ef == 0 {
		goto al
	}
	ak = cd
am:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(s == 5) != 0 {
		goto an
	}
	aL = ai
ao:
	ej = m.G1
	if ej == 0 {
		goto ap
	}
	aM = aL
	R = u
	bi = ak
	e = aG
	o = aH
	S = aj
	aN = aI
	aO = aJ
f:
	el = m.G1
	if el == 0 {
		goto aq
	}
	a0 = aM
	a1 = bi
ar:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(s == 6) != 0 {
		goto as
	}
	w = a0
at:
	eH = m.G1
	if eH == 0 {
		goto au
	}
	a2 = R
av:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(s == 7) != 0 {
		goto aw
	}
	an = a2
ax:
	eM = m.G1
	if eM == 0 {
		goto ay
	}
	bA = w
	bB = an
	bC = a1
g:
	eN = m.G1
	if eN == 0 {
		goto az
	}
	c5 = bA
	c6 = bC
aA:
	P = c5
	x = c6
c:
	eO = m.G1
	if eO == 0 {
		goto aB
	}
	c7 = x
aC:
	h = c7
a:
	eP = m.G1
	if eP == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 52
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	df = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	di = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+44))
	do = *(*int32)(unsafe.Add(a, uint32(k)+48))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = dd
	f = dp
	ao = de
	bD = df
	bE = dg
	bF = dh
	bG = di
	a3 = dj
	bH = dk
	a4 = dl
	a5 = dm
	Z = dn
	aa = do
	goto p
b:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = J
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = I
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 52
	m.StepsLeft = b
	return 0
q:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	s = dw
	goto r
s:
	dy = m.G0
	ap = dy - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f
	dz = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = 127
	bJ = int32(uint32(dB)>>22) & bI
	a6 = bJ
	aq = base.B2i32(bJ != bI)
	n = ap
	v = dA
	i = dz
	goto t
u:
	bK = dC
	goto v
w:
	bL = bK
	goto x
y:
	m.StepsLeft = b - 1
	dE = Fn4561(m, g)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		y = g
		z = f
		A = a6
		B = aq
		C = v
		D = a3
		E = i
		F = a4
		G = a5
		H = Z
		I = aa
		J = 0
		goto b
	}
	ar = dE
	goto z
A:
	bM = g + 16
	bN = 0
	if ar < bN {
		a8 = bN
		goto h
	}
	bO = ar & 16777215
	dH = *(*int32)(unsafe.Add(a, _consts[53]))
	if dH <= bO {
		a8 = 0
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[54])))
	a8 = dI
h:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dJ&32 != 0 {
		goto aE
	}
	bP = bM
aF:
	ab = 0
	a9 = base.B2i32(f == -2147483648)
	c = bP
	d = a8
	goto B
aE:
	dK = *(*int32)(unsafe.Add(a, uint32(bM)))
	bP = dK
	goto aF
C:
	if a9 != 0 {
		h = ab
		goto a
	}
	dM = base.B2i32(v < 0)
	if v < 0 {
		h = ab
		goto a
	}
	if i != 0 {
		goto aG
	}
	bQ = 0
aH:
	ba = dM
	j = bQ
	goto D
aG:
	bQ = v
	goto aH
E:
	m.StepsLeft = b - 1
	dO = Fn9564(m, g)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dP = m.G1
	if dP == bR {
		y = g
		z = f
		A = ab
		B = ba
		C = v
		D = c
		E = i
		F = d
		G = j
		H = Z
		I = aa
		J = bR
		goto b
	}
	bb = dO
	goto F
G:
	bc = bb
	goto H
I:
	if bc != 0 {
		as = base.B2i32(0 <= f)
		ac = c + i
		goto J
	}
	if i < f {
		goto aI
	}
	if f < 0 {
		goto aJ
	}
	bd = f
aK:
	bU = 0
	be = i - bd
	if be < bU {
		h = bU
		goto a
	}
	if uint32(j) < uint32(be) {
		goto aL
	}
	bV = be
aM:
	P = bd + c
	x = bV
	goto c
aI:
	h = 0
	goto a
aJ:
	bS = 0
	bT = f + i
	if bT < bS {
		h = bS
		goto a
	}
	bd = bT
	goto aK
aL:
	bV = j
	goto aM
K:
	if as != 0 {
		ai = g
		u = f
		cd = as
		aG = ac
		aH = v
		aj = i
		aI = Z
		aJ = aa
		goto ak
	}
	bf = 0 - f
	if uint32(j) < uint32(bf) {
		goto aN
	}
	bW = bf
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 0
	t = bW
	ad = bf
	K = base.B2i32(dT&3145728 != 2097152)
	goto L
aN:
	bW = j
	goto aO
M:
	if K != 0 {
		N = g
		af = f
		ag = ac
		ah = i
		aD = ad
		goto e
	}
	bX = 8
	dV = base.I32_div_s(i, bX)
	dW = *(*int32)(unsafe.Add(a, uint32(d+bX)))
	bY = base.I32_div_s(dV, dW)
	bZ = base.B2i32(bY <= ad)
	if bY <= ad {
		N = g
		af = f
		ag = ac
		ah = i
		aD = bZ
		goto e
	}
	b0 = 1 - f
	at = bZ
	goto N
P:
	au = bg - 1
	b2 = base.B2i32(au <= t)
	if au <= t {
		b4 = au
		b5 = b2
		L = Q
		goto V
	}
	av = au
	aw = b2
	goto Q
R:
	m.StepsLeft = b - 1
	dZ = Fn8911(m, d, c, Q, Q)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		y = av
		z = aw
		A = r
		B = Q
		C = t
		D = c
		E = i
		F = d
		G = j
		H = at
		I = K
		J = 2
		goto b
	}
	ax = dZ
	goto S
T:
	b3 = d1
	goto U
W:
	if L == 0 {
		h = r
		goto a
	}
	b6 = L
	b7 = t + 1
	goto X
Z:
	ay = bh - 1
	b9 = base.B2i32(ay <= 0)
	if ay <= 0 {
		aC = ae
		cb = ay
		cc = b9
		goto af
	}
	az = ay
	aA = b9
	goto aa
ab:
	m.StepsLeft = b - 1
	d6 = Fn8911(m, d, c, ae, L)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		y = ae
		z = az
		A = r
		B = L
		C = t
		D = c
		E = aA
		F = d
		G = j
		H = at
		I = K
		J = 3
		goto b
	}
	aB = d6
	goto ac
ad:
	ca = d8
	goto ae
ag:
	P = aC
	x = L - aC
	goto c
ah:
	m.StepsLeft = b - 1
	ec = Fn9563(m, N, d)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		y = N
		z = af
		A = r
		B = ag
		C = t
		D = c
		E = ah
		F = d
		G = j
		H = aD
		I = K
		J = 4
		goto b
	}
	aE = ec
	goto ai
aj:
	aF = af + aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aF
	if aF < 0 {
		h = r
		goto a
	}
	if j != 0 {
		aM = N
		R = aF
		bi = r
		e = ag
		o = t
		S = ah
		aN = aE
		aO = K
		goto f
	}
	bA = N
	bB = aF
	bC = r
	goto g
al:
	aK = 0
	if base.B2i32(u != aK)&base.B2i32(aj < u) != 0 {
		h = aK
		goto a
	}
	if j != 0 {
		aM = ai
		R = u
		bi = aK
		e = aG
		o = aH
		S = aj
		aN = aI
		aO = aJ
		goto f
	}
	ak = aK
	goto am
an:
	m.StepsLeft = b - 1
	eh = Fn9563(m, ai, d)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		y = ai
		z = u
		A = ak
		B = aG
		C = aH
		D = c
		E = aj
		F = d
		G = j
		H = aI
		I = aJ
		J = 5
		goto b
	}
	aL = eh
	goto ao
ap:
	ek = base.B2i32(u <= aL)
	if u <= aL {
		bA = ek
		bB = u
		bC = ak
		goto g
	}
	h = ak
	goto a
aq:
	em = *(*int32)(unsafe.Add(a, uint32(aM)))
	if em&3145728 != 2097152 {
		goto i
	}
	en = *(*int32)(unsafe.Add(a, _consts[80]))
	if en != d {
		goto i
	}
	bj = n + 4
	T = *(*int32)(unsafe.Add(a, uint32(bj)))
	if e-c < 9 {
		goto aP
	}
	if T < 9 {
		goto aQ
	}
	U = (c + 3) & -4
	if uint32(U) <= uint32(c) {
		bm = T
		goto j
	}
	ce = (U - c) & 3
	if ce == 0 {
		goto aR
	}
	bk = c
	cf = T
	cg = ce
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	ci = bk + ch
	eo = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	cj = cf - base.B2i32(-65 < eo)
	ck = cg - ch
	if ck != 0 {
		bk = ci
		cf = cj
		cg = ck
		goto aS
	}
	cl = ci
	bl = cj
aT:
	if 4294967292 < uint32(c-U) {
		bm = bl
		goto j
	}
	V = cl
	cm = bl
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aP = -65
	eq = int32(*(*int8)(unsafe.Add(a, uint32(V+1))))
	er = int32(*(*int8)(unsafe.Add(a, uint32(V+2))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(V+3))))
	cn = cm - base.B2i32(aP < ep) - base.B2i32(aP < eq) - base.B2i32(aP < er) - base.B2i32(aP < es)
	co = V + 4
	if co != U {
		V = co
		cm = cn
		goto aU
	}
	bm = cn
j:
	bn = U
	cp = bm
	cq = U
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bn)))
	cs = 7
	ct = (int32(uint32(cr)>>6) | int32(uint32(cr^-1)>>(uint(cs)%32))) & 16843009
	cu = int32(uint32(ct)>>8) + ct
	aQ = cp - (int32(uint32(cu)>>16)+cu)&cs
	cv = 4
	bo = cq + cv
	aR = bn + cv
	if uint32(e&-4) <= uint32(aR) {
		O = aR
		al = aQ
		aS = bo
		goto d
	}
	if 3 < aQ {
		bn = aR
		cp = aQ
		cq = bo
		goto aV
	}
	O = aR
	al = aQ
	aS = bo
d:
	if uint32(O) < uint32(e) {
		goto aW
	}
	cA = O
	cB = al
aX:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cB
	p = cA
aY:
	eu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 0 < eu {
		h = 0
		goto a
	}
	if o < 9 {
		goto k
	}
	if e-p < 9 {
		goto k
	}
	W = (p + 3) & -4
	if uint32(W) <= uint32(p) {
		bs = o
		goto l
	}
	cC = (W - p) & 3
	if cC == 0 {
		goto aZ
	}
	cD = o
	bq = p
	cE = cC
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = bq + cF
	ev = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	cH = cD - base.B2i32(-65 < ev)
	cI = cE - cF
	if cI != 0 {
		cD = cH
		bq = cG
		cE = cI
		goto a0
	}
	br = cH
	cJ = cG
a1:
	if 4294967292 < uint32(p-W) {
		bs = br
		goto l
	}
	cK = br
	X = cJ
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aV = -65
	ex = int32(*(*int8)(unsafe.Add(a, uint32(X+1))))
	ey = int32(*(*int8)(unsafe.Add(a, uint32(X+2))))
	ez = int32(*(*int8)(unsafe.Add(a, uint32(X+3))))
	cL = cK - base.B2i32(aV < ew) - base.B2i32(aV < ex) - base.B2i32(aV < ey) - base.B2i32(aV < ez)
	cM = X + 4
	if cM != W {
		cK = cL
		X = cM
		goto a2
	}
	bs = cL
l:
	cN = bs
	bt = W
	cO = W
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bt)))
	cQ = 7
	cR = (int32(uint32(cP)>>6) | int32(uint32(cP^-1)>>(uint(cQ)%32))) & 16843009
	cS = int32(uint32(cR)>>8) + cR
	aW = cN - (int32(uint32(cS)>>16)+cS)&cQ
	cT = 4
	bu = cO + cT
	aX = bt + cT
	if uint32(e&-4) <= uint32(aX) {
		bv = aW
		Y = aX
		bw = bu
		goto m
	}
	if 3 < aW {
		cN = aW
		bt = aX
		cO = bu
		goto a3
	}
	bv = aW
	Y = aX
	bw = bu
m:
	if uint32(e) <= uint32(Y) {
		bx = Y
		goto n
	}
	cU = e - bw
	aY = bv
	aZ = Y
	cV = cU
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if -64 <= eA {
		goto a5
	}
	cW = aY
a6:
	cX = 1
	cY = cV - cX
	if cY != 0 {
		aY = cW
		aZ = aZ + cX
		cV = cY
		goto a4
	}
	bx = Y + cU
n:
	P = p
	x = bx - p
	goto c
i:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	eB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cZ = base.B2i32(am != eB)
	if cZ == 0 {
		goto a7
	}
	a0 = n + 4
	a1 = cZ
	goto ar
aP:
	O = c
	al = T
	aS = c
	goto d
aQ:
	O = c
	al = T
	aS = c
	goto d
aR:
	cl = c
	bl = T
	goto aT
aW:
	cw = e - aS
	aT = O
	aU = al
	cx = cw
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if -64 <= et {
		goto a9
	}
	bp = aU
ba:
	cy = 1
	cz = cx - cy
	if cz != 0 {
		aT = aT + cy
		aU = bp
		cx = cz
		goto a8
	}
	cA = O + cw
	cB = bp
	goto aX
a9:
	if aU != 0 {
		bp = aU - 1
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	p = aT
	goto aY
k:
	bv = o
	Y = p
	bw = p
	goto m
aZ:
	br = o
	cJ = p
	goto a1
a5:
	if aY == 0 {
		bx = aZ
		goto n
	}
	cW = aY - 1
	goto a6
a7:
	eC = base.I32_div_s(S, am)
	if eC < R {
		goto bb
	}
	c0 = am * R
	c1 = S - c0
	eD = base.I32_div_s(c1, am)
	if eD < o {
		goto bc
	}
	c2 = am * o
bd:
	P = c0 + c
	x = c2
	goto c
bb:
	h = 0
	goto a
bc:
	c2 = c1
	goto bd
as:
	m.StepsLeft = b - 1
	eF = Fn9587(m, c, e, a0, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		y = a0
		z = R
		A = a1
		B = e
		C = o
		D = c
		E = S
		F = d
		G = j
		H = aN
		I = aO
		J = 6
		goto b
	}
	w = eF
	goto at
au:
	if w != e {
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
		a2 = n + 12
		goto av
	}
	by = 0
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eI <= by {
		P = w
		x = by
		goto c
	}
	h = by
	goto a
aw:
	m.StepsLeft = b - 1
	eK = Fn9587(m, w, e, a2, d)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		y = w
		z = a2
		A = a1
		B = e
		C = o
		D = c
		E = S
		F = d
		G = j
		H = aN
		I = aO
		J = 7
		goto b
	}
	an = eK
	goto ax
ay:
	if uint32(e) < uint32(an) {
		goto be
	}
	c3 = an
bf:
	if an != 0 {
		goto bg
	}
	bz = 0
bh:
	if bz != 0 {
		goto bi
	}
	c4 = e
bj:
	P = w
	x = c4 - w
	goto c
be:
	c3 = e
	goto bf
bg:
	bz = c3
	goto bh
bi:
	c4 = bz
	goto bj
az:
	c5 = bB + c
	c6 = 0
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(ao))) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = n + 8
	c7 = P
	goto aC
aD:
	m.G0 = n + 16
	m.StepsLeft = b
	return h
}
func Fn9836(m *base.Module, l0 int32, l1 int32) int32 {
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
	c0 = Fn4561(m, Z)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c3 <= bk {
		aM = 0
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[54])))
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
	di = Fn7622(m, H, 5, 25250441, 3377)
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
	dq = Fn4561(m, y)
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
	dt = *(*int32)(unsafe.Add(a, _consts[53]))
	if dt <= by {
		aS = 0
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[54])))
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
	dz = Fn9492(m, ai, ah, aj)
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
	dZ = Fn4561(m, al)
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
	d2 = *(*int32)(unsafe.Add(a, _consts[53]))
	if d2 <= bI {
		aW = 0
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[54])))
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
	ej = Fn4598(m, c, am)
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
	ev = Fn4561(m, f)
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
	ey = *(*int32)(unsafe.Add(a, _consts[53]))
	if ey <= b6 {
		a5 = 0
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[54])))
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
	eE = Fn9492(m, au, at, as)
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
	eN = Fn4561(m, c)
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
	eQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if eQ <= ce {
		a9 = 0
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[54])))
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
	eW = Fn9492(m, aE, aD, aC)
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
	e2 = Fn8909(m, I, z, aG, aF)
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
func Fn9939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bY, bZ, b0, b1, b2, r, b3, b4, b5, b6, b7, b8, b9, ca, b int32
	var e, d, t, aR, aS, aT, aU, cb, cc, cd, ce, cf, cg, ch, I, ci int32
	var cj, ck, cl, k, i, aV, p, l, cm, aW, R, S, J, cn, aX, co int32
	var cp, T, cq, aY, aZ, K, L, cr, av, cs, aw, a0, ct, a1, a2, ax int32
	var ay, cu, a3, a4, cv, a5, az, aA, U, cw, V, cx, a6, a7, cy, a8 int32
	var a9, aB, aC, cz, ba, cA, bb, bc, aD, aE, cB, bd, cC, be, bf, W int32
	var bg, cD, cE, bh, cF, bi, bj, bk, X, cG, bl, Y, cH, bm, bn, bo int32
	var bp, Z, aF, cI, aa, cJ, cK, bq, cL, aG, cM, br, aH, aI, aJ, aK int32
	var aL, cN, bs, A, B, u, v, w, cO, bt, bu, bv, bw, bx, cP, aM int32
	var cQ, by, bz, bA, bB, n, o, C, N, j, cR, bC, D, ab, cS, E int32
	var bD, bE, ac, F, cT, bF, bG, O, ad, cU, cV, cW, G, cX, cY, bH int32
	var bI, bJ, bK, ae, af, ag, ah, ai, cZ, aj, ak, P, al, q, bL, x int32
	var c0, H, aN, c1, c2, c3, aO, c4, am, bM, bN, aP, c5, bO, y, c6 int32
	var bP, an, aQ, c7, bQ, bR, bS, bT, bU, bV, f, g, h, bW, c8, bX int32
	var Q, c9, ao, ap, aq, ar, as, at, au, da, db, dc, dd, de, df, s int32
	var dg, dh, di int32
	_ = cQ
	z = 0
	bY = m.G1
	if bY == 2 {
		goto l
	}
	b = l0
	e = l1
	d = l2
	t = l3
	aR = z
	aS = z
	aT = z
	aU = z
m:
	cb = m.G1
	if cb == 2 {
		goto n
	}
	I = z
o:
	ci = m.G1
	if ci == 0 {
		goto p
	}
	k = aR
	i = aS
	aV = z
	p = aT
	l = aU
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	R = k
	S = i
	J = l
s:
	cn = m.G1
	aX = 0
	if base.B2i32(cn == aX)|base.B2i32(I == aX) != 0 {
		goto t
	}
	T = S
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	aZ = R
	K = T
	L = J
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	a2 = aZ
	ax = K
	ay = L
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	az = a2
	aA = ax
	U = ay
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	a9 = az
	aB = aA
	aC = U
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	bc = a9
	aD = aB
	aE = aC
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	bf = bc
	W = aD
	bg = aE
G:
	cD = m.G1
	if cD == 0 {
		goto H
	}
	bj = bf
	bk = W
	X = bg
I:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	bp = bj
	Z = bk
	aF = X
K:
	cI = m.G1
	if cI != 0 {
		goto L
	}
	aa = 0
M:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(I == 1) != 0 {
		goto N
	}
	aG = aF
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	aH = e
	aI = d
	aJ = aa
	aK = Z
	aL = aG
i:
	cN = m.G1
	if cN != 0 {
		goto Q
	}
	bs = 2
R:
	A = aH
	B = aI
	u = bs
	v = aK
	w = aL
b:
	cO = m.G1
	if cO == 0 {
		goto S
	}
	bt = A
	bu = B
	bv = u
	bw = v
	bx = w
T:
	cP = m.G1
	if cP == 0 {
		goto U
	}
	bA = bv
	bB = bx
V:
	n = bt
	o = bu
	C = bA
	N = bw
	j = bB
c:
	cR = m.G1
	if cR == 0 {
		goto W
	}
	D = C
	ab = N
X:
	cS = m.G1
	if cS == 0 {
		goto Y
	}
	ac = D
	F = ab
Z:
	cT = m.G1
	if cT == 0 {
		goto aa
	}
	O = n
	ad = ac
ab:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(I == 2) != 0 {
		goto ac
	}
	G = o
ad:
	cX = m.G1
	if cX == 0 {
		goto ae
	}
	bJ = b
	bK = F
af:
	ae = bJ
	af = O
	ag = G
	ah = ad
	ai = bK
f:
	cZ = m.G1
	if cZ == 0 {
		goto ag
	}
	aj = ae
	ak = af
	P = ag
	al = ah
	q = ai
g:
	bL = aj
	x = al
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	aN = bL
aj:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(I == 3) != 0 {
		goto ak
	}
	aO = aN
al:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
	bN = aO
	aP = x
an:
	c5 = m.G1
	if c5 == 0 {
		f = aP
		g = q
		h = j
		goto a
	}
	bO = bN
	y = aP
ao:
	c6 = m.G1
	if c6 == 0 {
		goto ap
	}
	bT = y
	bU = q
	bV = j
aq:
	f = bT
	g = bU
	h = bV
a:
	if f != p {
		goto ar
	}
	bW = h
as:
	c8 = m.G1
	if c8 != 0 {
		goto at
	}
	bX = bW
au:
	Q = bX
d:
	c9 = m.G1
	if c9 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 32
	b2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+28))
	b = b3
	e = b4
	d = b5
	t = b6
	aR = b7
	aS = b8
	aT = ca
	aU = b9
	goto m
e:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = au
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = p
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 32
	m.StepsLeft = c
	return 0
n:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	I = ch
	goto o
p:
	cj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cj != 1 {
		goto aw
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if e <= 0 {
		goto ax
	}
	if b == 0 {
		goto ay
	}
	if ck&1 != 0 {
		goto az
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = 1
	i = -1
	aV = cl
	p = b + e
	l = 14
	goto q
aw:
	m.StepsLeft = c
	return -1
ax:
	m.StepsLeft = c
	return -1
ay:
	m.StepsLeft = c
	return -1
az:
	m.StepsLeft = c
	return -1
r:
	switch aV {
	case 0:
		Q = i
		goto d
	default:
		bp = k
		Z = i
		aF = l
		goto K
	case 33:
		bj = k
		bk = i
		X = l
		goto I
	case 36:
	case 37, 38, 47, 94, 96, 124, 126:
		A = e
		B = d
		u = k
		v = i
		w = l
		goto b
	case 42:
		a9 = k
		aB = i
		aC = l
		goto C
	case 43, 45:
		bc = k
		aD = i
		aE = l
		goto E
	case 60:
		aZ = k
		K = i
		L = l
		goto w
	case 61:
		az = k
		aA = i
		U = l
		goto A
	case 62:
		a2 = k
		ax = i
		ay = l
		goto y
	case 64:
		bt = e
		bu = d
		bv = k
		bw = i
		bx = l
		goto T
	case 91:
		bf = k
		W = i
		bg = l
		goto G
	}
	aW = 1
	R = aW
	S = b + aW
	J = 6
	goto s
t:
	m.StepsLeft = c - 1
	co = Fn9941(m, S, p, d)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ao = b
		ap = e
		aq = d
		ar = R
		as = S
		at = J
		au = 0
		goto e
	}
	T = co
	goto u
v:
	aY = base.B2i32(T == 0)
	if T == 0 {
		n = e
		o = d
		C = R
		N = aY
		j = J
		goto c
	}
	f = b + e
	g = aY
	h = J
	goto a
x:
	av = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b+av))))
	aw = cs - 60
	switch aw {
	case 0:
		aH = aw
		aI = d
		aJ = av
		aK = K
		aL = L
		goto i
	case 1:
	default:
		A = aw
		B = d
		u = av
		v = K
		w = L
		goto b
	}
	a0 = 2
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b+a0))))
	if ct == 62 {
		goto aA
	}
	a1 = a0
aB:
	f = a1 + b
	g = K
	h = L
	goto a
aA:
	a1 = 3
	goto aB
z:
	a3 = 2
	a4 = 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b+a4))))
	if uint32((cv-61)&255) < uint32(a3) {
		goto aC
	}
	a5 = a4
aD:
	f = a5 + b
	g = ax
	h = ay
	goto a
aC:
	a5 = a3
	goto aD
B:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cx = base.B2i32(V == 126)
	if V == 126 {
		aH = cx
		aI = V
		aJ = az
		aK = aA
		aL = U
		goto i
	}
	a6 = -1
	if V != 61 {
		Q = a6
		goto d
	}
	a7 = 2
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b+a7))))
	if cy == 61 {
		goto aE
	}
	a8 = a7
aF:
	f = a8 + b
	g = a6
	h = U
	goto a
aE:
	a8 = 3
	goto aF
D:
	ba = 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b+ba))))
	if cA == 42 {
		goto aG
	}
	bb = ba
aH:
	f = bb + b
	g = aB
	h = aC
	goto a
aG:
	bb = 2
	goto aH
F:
	bd = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b+bd))))
	if cC == 64 {
		goto aI
	}
	be = bd
aJ:
	f = be + b
	g = aD
	h = aE
	goto a
aI:
	be = 2
	goto aJ
H:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if cE != 93 {
		goto aK
	}
	bh = 2
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b+bh))))
	if cF == 61 {
		goto aL
	}
	bi = bh
aM:
	f = bi + b
	g = W
	h = 14
	goto a
aK:
	n = e
	o = d
	C = 0
	N = W
	j = 14
	goto c
aL:
	bi = 3
	goto aM
J:
	bl = 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if Y == 61 {
		A = e
		B = d
		u = bl
		v = Y
		w = X
		goto b
	}
	cH = base.B2i32(Y == 126)
	if Y == 126 {
		A = e
		B = d
		u = bl
		v = cH
		w = X
		goto b
	}
	bm = 14
	bn = 1
	bo = base.B2i32(t&16384 == 0)
	if t&16384 == 0 {
		A = e
		B = d
		u = bn
		v = bo
		w = bm
		goto b
	}
	n = e
	o = d
	C = bn
	N = bo
	j = bm
	goto c
L:
	aa = bp
	goto M
N:
	m.StepsLeft = c - 1
	cK = Fn9942(m, b, e, d)
	a = m.M
	c = m.StepsLeft
	bq = 1
	cL = m.G1
	if cL == bq {
		ao = b
		ap = e
		aq = d
		ar = aa
		as = Z
		at = aF
		au = bq
		goto e
	}
	aG = cK
	goto O
P:
	if aG != 0 {
		goto aN
	}
	br = 0
aO:
	n = e
	o = d
	C = aa
	N = Z
	j = br
	goto c
aN:
	br = 10
	goto aO
Q:
	bs = aJ
	goto R
S:
	f = b + u
	g = v
	h = w
	goto a
U:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cQ = base.B2i32(aM == 64)
	if aM == 64 {
		goto aP
	}
	by = 2
aQ:
	if aM == 64 {
		goto aR
	}
	bz = 1
aS:
	bA = bz
	bB = by
	goto V
aP:
	by = 12
	goto aQ
aR:
	bz = 2
	goto aS
W:
	bC = b + C
	D = bC
	ab = base.B2i32(uint32(p) <= uint32(bC))
	goto X
Y:
	if ab == 0 {
		goto aT
	}
	bE = ab
aU:
	ac = base.B2i32(uint32(n) < 2)
	F = bE
	goto Z
aT:
	E = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if E == 95 {
		aj = b
		ak = n
		P = o
		al = D
		q = E
		goto g
	}
	if E < 0 {
		aj = b
		ak = n
		P = o
		al = D
		q = E
		goto g
	}
	bD = base.B2i32(uint32(E&-33-65) <= 25)
	if uint32(E&-33-65) <= 25 {
		aj = b
		ak = n
		P = o
		al = D
		q = bD
		goto g
	}
	bE = bD
	goto aU
aa:
	if ac != 0 {
		ae = b
		af = n
		ag = o
		ah = ac
		ai = F
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p-1))))
	bG = base.B2i32(bF != 61)
	if bF != 61 {
		ae = b
		af = n
		ag = o
		ah = bG
		ai = F
		goto f
	}
	O = n - 1
	ad = bG
	goto ab
ac:
	m.StepsLeft = c - 1
	cV = Fn9939(m, b, O, o, t)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ao = b
		ap = O
		aq = o
		ar = ad
		as = F
		at = j
		au = 2
		goto e
	}
	G = cV
	goto ad
ae:
	cY = base.B2i32(G == -1)
	if G == -1 {
		ae = cY
		af = O
		ag = G
		ah = ad
		ai = F
		goto f
	}
	bH = 8
	bI = int32(uint32(t)>>(uint(G)%32)) & 1
	if bI != 0 {
		Q = bH
		goto d
	}
	bJ = bI
	bK = bH
	goto af
ag:
	m.StepsLeft = c
	return -1
ai:
	H = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if H < 0 {
		goto h
	}
	if H == 95 {
		goto h
	}
	if uint32((H-48)&255) < 10 {
		goto h
	}
	if 25 < uint32((H&-33-65)&255) {
		bO = H
		y = x
		goto ao
	}
h:
	aN = H
	goto aj
ak:
	m.StepsLeft = c - 1
	c2 = Fn4604(m, x, p, P)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		ao = aN
		ap = ak
		aq = P
		ar = x
		as = q
		at = j
		au = 3
		goto e
	}
	aO = c2
	goto al
am:
	am = aO + x
	bM = base.B2i32(uint32(am) < uint32(p))
	if uint32(am) < uint32(p) {
		bL = bM
		x = am
		goto ah
	}
	bN = bM
	aP = am
	goto an
ap:
	bP = bO & 255
	switch bP - 61 {
	case 0:
		bQ = y
		bR = j
		goto j
	case 1:
		f = y
		g = q
		h = j
		goto a
	case 2:
		goto aV
	default:
	}
	if bP != 33 {
		f = y
		g = q
		h = j
		goto a
	}
aV:
	if 12 < uint32(j) {
		goto k
	}
	if int32(1)<<(uint(j)%32)&4164 == 0 {
		goto k
	}
	m.StepsLeft = c
	return -1
j:
	bS = -1
	if int32(uint32(t)>>(uint(bR)%32))&1 == 0 {
		Q = bS
		goto d
	}
	bT = bQ + 1
	bU = bS
	bV = 8
	goto aq
k:
	an = y + 1
	aQ = 14
	if uint32(y+2) < uint32(p) {
		goto aW
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if c7 != 61 {
		f = an
		g = q
		h = aQ
		goto a
	}
	bQ = an
	bR = aQ
	goto j
aW:
	f = an
	g = q
	h = aQ
	goto a
ar:
	bW = -1
	goto as
at:
	bX = g
	goto au
av:
	m.StepsLeft = c
	return Q
}
func Fn10993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, eY, eZ, e0, e1, e2, q, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, N, X, C, c3, Y, v, c4, w, x, y, z, A, ff int32
	var fg, fh, fi, fj, fk, fl, e, fm, fn, c5, al, D, fo, c6, c7, bS int32
	var fp, bT, c8, aK, Z, aL, fq, aa, fr, fs, c9, ft, fu, bU, da, fv int32
	var db, fw, fx, aM, aN, fy, bV, am, fz, bW, dc, fA, fB, bX, dd, fC int32
	var fD, bY, de, fE, fF, df, aO, bZ, b0, dg, fG, fH, O, b1, b2, fI int32
	var dh, aP, fJ, fK, fL, fM, fN, an, fO, fP, fQ, fR, fS, ao, ab, di int32
	var dj, b3, fT, fU, fV, fW, fX, fY, fZ, aQ, f0, f1, dk, f2, f3, b4 int32
	var I, f4, aR, f5, dl, f6, f7, aS, f8, f9, aT, ga, gb, dm, gc, b5 int32
	var gd, ge, gf, b6, b7, b8, gg, dn, gh, gi, gj, b9, ca, cb, cc, cd int32
	var gk, gl, gm, gn, gp, gq, ap, gr, gs, gt, gu, gv, gw, do, aq, ac int32
	var aU, gx, dp, dq, gy, ce, dr, gz, ad, gA, cf, aV, gB, ds, gC, dt int32
	var gD, cg, gE, du, P, ar, gF, dv, gG, gH, aW, gI, dw, gJ, gK, E int32
	var ae, dx, gL, dy, c, ch, aX, gM, dz, gN, gO, aY, gP, dA, dB, ci int32
	var cj, ck, cl, cm, r, cn, gQ, gR, aZ, gS, co, gT, gU, gV, gW, gX int32
	var cp, gY, gZ, g0, s, dC, dD, g1, g2, g3, g4, g5, g6, g7, as, g8 int32
	var g9, dE, cq, at, ha, hb, dF, dG, dH, a0, hc, dI, hd, he, cr, hf int32
	var af, dJ, hg, dK, hh, Q, au, hi, hj, dL, hk, a1, hl, cs, a2, hm int32
	var hn, ho, dM, ct, dN, hp, cu, dO, hq, hr, cv, hs, ht, hu, a3, a4 int32
	var a5, hv, hw, hx, hy, hz, hA, cw, hB, hC, hD, dP, hE, d, hF, dQ int32
	var J, cx, av, aw, K, F, hG, dR, hH, hI, a6, hJ, hK, a7, hL, dS int32
	var hM, hN, ax, hO, dT, dU, ag, dV, hP, a8, hQ, hR, R, cy, dW, dX int32
	var dY, dZ, a9, ba, bb, bc, hS, cz, hT, hU, hV, hW, hX, bd, hY, hZ int32
	var h0, h1, ah, be, cA, d0, h2, h3, h4, h5, h6, h7, h8, cB, h9, cC int32
	var ia, bf, bg, d1, ib, d2, ic, bh, cD, id, d3, ie, ig, cE, ih, ii int32
	var cF, ij, d4, ik, il, d5, d6, d7, im, in, io, ip, iq, ir, bi, is int32
	var it, iu, iv, iw, B, ay, d8, cG, ix, iy, bj, iz, cH, cI, d9, ea int32
	var cJ, ai, iA, cK, iB, iC, iD, iE, iF, eb, iG, iH, ec, ed, iI, iJ int32
	var iK, iL, iM, iN, iO, ee, iP, iQ, ef, iR, bk, bl, iS, iT, eg, bm int32
	var iU, eh, iV, iW, ei, cL, iX, iY, iZ, i0, i1, i2, i3, ej, i4, i5 int32
	var i6, ek, i7, G, i8, i9, el, ja, em, aj, bn, jb, bo, jc, jd, bp int32
	var az, aA, je, jf, jg, bq, jh, en, ji, eo, ep, ak, br, bs, bt, eq int32
	var jj, er, bu, bv, bw, bx, by, jk, cM, es, cN, L, S, T, U, V int32
	var jl, jm, jn, jo, jp, jq, jr, js, bz, jt, ju, jv, jw, jx, jy, jz int32
	var jA, et, eu, jB, jC, ev, jD, jE, jF, jG, jH, jI, ew, jJ, jK, jL int32
	var jM, jN, ex, jO, aB, jP, ey, jQ, jR, ez, jS, bA, eA, cO, bB, jT int32
	var jU, bC, bD, bE, bF, bG, bH, bI, bJ, jV, cP, jW, jX, jY, jZ, j0 int32
	var bK, j1, j2, j3, j4, W, bL, eB, cQ, j5, j6, j7, j8, j9, ka, kb int32
	var cR, kc, kd, bM, ke, eC, kf, kg, H, kh, cS, ki, kj, eD, kk, kl int32
	var eE, km, eF, eG, eH, kn, ko, kp, kq, kr, ks, bN, kt, ku, kv, cT int32
	var kw, eI, cU, cV, cW, cX, cY, cZ, c0, c1, bO, kx, bP, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, ky, kz, bQ, kA, kB, kC, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, kD, eS, kE, kF, kG, kH, kI, eT, kJ, kK, c2, bR int32
	var kL, kM, kN, kO, kP, kQ, kR, eU, kS, kT, eV, kU, eW, kV, kW, kX int32
	var kY, kZ, k0, k1, k2, eX, k3, k4, k5, k6, k7, f, g, h, i, j int32
	var k, l, n, o, p, k8, k9, la, lb, lc, ld, t, le, lf, lg int32
	_ = gh
	u = 0
	eY = m.G1
	if eY == 2 {
		goto C
	}
	N = l0
	X = l1
	C = l2
	c3 = u
	Y = u
	v = u
	c4 = u
	w = u
	x = u
	y = u
	z = u
	A = u
D:
	ff = m.G1
	if ff == 2 {
		goto E
	}
	e = u
F:
	fm = m.G1
	if fm == 0 {
		goto G
	}
	al = c3
	D = c4
H:
	fo = m.G1
	if fo == 0 {
		goto I
	}
	bS = al
J:
	fp = m.G1
	if fp == 0 {
		goto K
	}
	aK = N
	Z = bS
	aL = Y
L:
	fq = m.G1
	if fq == 0 {
		goto M
	}
	b1 = aK
	b2 = aL
N:
	fI = m.G1
	dh = 0
	if base.B2i32(fI == dh)|base.B2i32(e == dh) != 0 {
		goto O
	}
P:
	gv = m.G1
	if gv == 0 {
		goto Q
	}
	do = Z
R:
	aq = b1
	ac = do
	aU = b2
e:
	gx = m.G1
	if gx == 0 {
		goto S
	}
	c = aq
	ch = ac
	aX = aU
T:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	gO = m.G1
	if gO != 0 {
		goto W
	}
	aY = base.B2i32(c <= 0)
X:
	gP = m.G1
	if gP == 0 {
		goto Y
	}
	dA = z
Z:
	dB = aY
	ci = aX
	cj = v
	ck = w
	cl = x
	cm = y
	r = dA
	cn = A
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = m.G1
	if gQ == 0 {
		goto ab
	}
	aZ = dB
ac:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 2) != 0 {
		goto ad
	}
	d = cm
ae:
	hF = m.G1
	if hF != 0 {
		goto af
	}
	dQ = C
ag:
	J = dQ
	cx = ci
	av = cj
	aw = ck
	K = cl
	F = cn
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	a6 = cx
aj:
	hJ = m.G1
	if hJ == 0 {
		goto ak
	}
	a7 = a6
al:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(e == 4) != 0 {
		goto am
	}
	ax = a7
an:
	hO = m.G1
	if hO == 0 {
		goto ao
	}
	dU = av
ap:
	ag = ax
	dV = dU
aq:
	hP = m.G1
	if hP == 0 {
		goto ar
	}
	dX = J
	dY = dV
	dZ = aw
as:
	a9 = dX
	ba = ag
	bb = dY
	bc = dZ
n:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(e == 5) != 0 {
		goto at
	}
au:
	iw = m.G1
	if iw == 0 {
		goto av
	}
	B = a9
	ay = ba
	d8 = bb
	cG = bc
aw:
	ix = m.G1
	if ix == 0 {
		goto ax
	}
	bj = d8
ay:
	iz = m.G1
	if iz == 0 {
		goto az
	}
	cJ = bj
	ai = cG
aA:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(e == 6) != 0 {
		goto aB
	}
	G = K
aC:
	i8 = m.G1
	if i8 == 0 {
		goto aD
	}
	aj = cJ
	bn = F
aE:
	jb = m.G1
	if jb == 0 {
		goto aF
	}
	bp = ai
	az = G
	aA = bn
aG:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(e == 7) != 0 {
		goto aH
	}
	bq = bp
aI:
	jh = m.G1
	if jh == 0 {
		goto aJ
	}
	eo = aj
	ep = bq
aK:
	ak = eo
	br = ep
	bs = az
	bt = aA
f:
	if ak != 0 {
		goto aL
	}
	eq = B + 16
aM:
	jj = m.G1
	if jj != 0 {
		goto aN
	}
	er = eq
aO:
	bu = ak
	bv = br
	bw = bs
	bx = bt
	by = er
o:
	jk = m.G1
	if jk == 0 {
		goto aP
	}
	es = by
aQ:
	cN = es
	L = ay
	S = bu
	T = bv
	U = bw
	V = bx
aR:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(e == 8) != 0 {
		goto aS
	}
	aB = cN
aT:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(e == 9) != 0 {
		goto aU
	}
	ez = aB
aV:
	jS = m.G1
	if jS == 0 {
		goto aW
	}
	cO = ez
	bB = r
aX:
	jT = m.G1
	if jT == 0 {
		goto aY
	}
	bC = cO
	bD = L
	bE = S
	bF = T
	bG = U
	bH = d
	bI = bB
	bJ = V
p:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(e == 10) != 0 {
		goto aZ
	}
	eI = bC
a0:
	cU = c
	cV = bD
	cW = bE
	cX = bF
	cY = bG
	cZ = bH
	c0 = bI
	c1 = bJ
	bO = eI
q:
	kx = m.G1
	if kx == 0 {
		goto a1
	}
	bP = cU
	aC = bO
	aD = cV
	aE = cW
	aF = cX
	aG = cY
	aH = cZ
	aI = c0
	aJ = c1
g:
	ky = m.G1
	if ky == 0 {
		goto a2
	}
	bQ = bP
a3:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(e == 11) != 0 {
		goto a4
	}
a5:
	kC = m.G1
	if kC == 0 {
		goto a6
	}
	eJ = bQ
	eK = aC
	eL = aD
	eM = aE
	eN = aF
	eO = aG
	eP = aH
	eQ = aI
	eR = aJ
a7:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(e == 12) != 0 {
		goto a8
	}
a9:
	k7 = m.G1
	if k7 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 48
	e2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(q)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(q)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(q)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(q)+4))
	N = e3
	X = fe
	C = e4
	c3 = e5
	Y = e6
	v = e7
	c4 = e8
	w = e9
	x = fa
	y = fc
	z = fb
	A = fd
	goto D
a:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = p
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ld)))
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
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 48
	m.StepsLeft = b
	return 0
E:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	e = fl
	goto F
G:
	fn = m.G0
	c5 = fn - 16
	m.G0 = c5
	al = base.B2i32(C == 0)
	D = c5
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
	c6 = *(*int32)(unsafe.Add(a, uint32(C)))
	c7 = base.B2i32(c6&31 != 3)
	if c6&31 != 3 {
		bP = N
		aC = c7
		aD = Y
		aE = v
		aF = w
		aG = x
		aH = y
		aI = z
		aJ = A
		goto g
	}
	bS = c7
	goto J
K:
	if N != 0 {
		c = N
		ch = bS
		aX = Y
		goto T
	}
	bT = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bT
	c8 = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	aK = base.B2i32(c8 == -28)
	Z = bT
	aL = c8
	goto L
M:
	if aK != 0 {
		aq = aK
		ac = Z
		aU = aL
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aL+36)))
	fr = base.B2i32(aa == 0)
	if aa == 0 {
		aq = fr
		ac = Z
		aU = aa
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(fs+84))))
	ft = base.B2i32(c9&31 != 1)
	if c9&31 != 1 {
		aq = ft
		ac = Z
		aU = aa
		goto e
	}
	fu = m.G0
	bU = fu - 16
	m.G0 = bU
	m.StepsLeft = b - 1
	da = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = da
	fv = *(*int32)(unsafe.Add(a, uint32(da+8)))
	m.StepsLeft = b - 1
	db = Fn10805(m, fv)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		goto bb
	}
	aM = 0
bc:
	m.G0 = bU + 16
	aN = 0
	fy = m.G0
	bV = fy - 16
	if 174 < uint32(aM) {
		goto bd
	}
	am = aM
be:
	if am == 0 {
		O = aN
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(fz) <= uint32(am) {
		O = aN
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = bW
	dc = bW + 20
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bW+16))))
	if fA&1 == 0 {
		goto bf
	}
	bX = dc
bg:
	dd = int32(uint32(am) >> 9)
	fC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if uint32(fC) <= uint32(dd) {
		aO = aN
		goto r
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(fD+dd<<2)))
	if bY == 0 {
		aO = aN
		goto r
	}
	de = bY + 20
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bY+16))))
	if fE&1 == 0 {
		goto bh
	}
	df = de
bi:
	aO = df + am&511<<3 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bV + 12
	bZ = 0
	if aO == bZ {
		O = bZ
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if b0 == 0 {
		O = bZ
		goto c
	}
	dg = b0 + 16
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+1)))
	if fG&32 == 0 {
		O = dg
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(dg)))
	O = fH
c:
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	b1 = O
	b2 = aa
	goto N
bb:
	fw = *(*int32)(unsafe.Add(a, uint32(db+8)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+32)))
	aM = fx
	goto bc
bd:
	am = int32(uint32(aM) >> 4)
	goto be
bf:
	fB = *(*int32)(unsafe.Add(a, uint32(dc)))
	bX = fB
	goto bg
bh:
	fF = *(*int32)(unsafe.Add(a, uint32(de)))
	df = fF
	goto bi
O:
	aP = 0
	fJ = m.G1
	if fJ == 2 {
		goto bj
	}
	ao = 25187290
	ab = D
	di = aP
	dj = aP
	b3 = aP
bk:
	fT = m.G1
	if fT == 2 {
		goto bl
	}
	aQ = aP
bm:
	f0 = m.G1
	if f0 == 0 {
		goto bn
	}
	b4 = di
	I = dj
bo:
	f4 = m.G1
	if f4 == 0 {
		goto bp
	}
	aR = b4
bq:
	f5 = m.G1
	dl = 0
	if base.B2i32(f5 == dl)|base.B2i32(aQ == dl) != 0 {
		goto br
	}
	aS = aR
bs:
	f8 = m.G1
	if f8 == 0 {
		goto bt
	}
	aT = b3
bu:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aQ == 1) != 0 {
		goto bv
	}
	b5 = ab
bw:
	gd = m.G1
	if gd == 0 {
		goto bx
	}
	b6 = ao
	b7 = b5
	b8 = aS
by:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(aQ == 2) != 0 {
		goto bz
	}
s:
	gj = m.G1
	if gj == 0 {
		goto bA
	}
t:
	gu = m.G1
	if gu == 1 {
		f = b1
		g = Z
		h = b2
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
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 20
	fN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(an)))
	fP = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(an)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = fO
	ab = fS
	di = fP
	dj = fQ
	b3 = fR
	goto bk
h:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cd
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b9
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = cc
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 20
	goto t
bl:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	aQ = fZ
	goto bm
bn:
	f1 = m.G0
	dk = f1 - 16
	m.G0 = dk
	m.StepsLeft = b - 1
	f2 = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	b4 = base.B2i32(f3 == 2)
	I = dk
	goto bo
bp:
	if b4 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab
	aR = I + 8
	goto bq
br:
	m.StepsLeft = b - 1
	f6 = Fn11098(m, aR)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		b9 = ao
		ca = ab
		cb = aR
		cc = b3
		cd = 0
		goto h
	}
	aS = f6
	goto bs
bt:
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aT = f9
	goto bu
bv:
	m.StepsLeft = b - 1
	gb = Fn5044(m, 0, aS, aT, ao, ab)
	a = m.M
	b = m.StepsLeft
	dm = 1
	gc = m.G1
	if gc == dm {
		b9 = ao
		ca = ab
		cb = aS
		cc = aT
		cd = dm
		goto h
	}
	b5 = gb
	goto bw
bx:
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b5
	gf = *(*int32)(unsafe.Add(a, _consts[2]))
	b6 = ge
	b7 = gf
	b8 = I + 12
	goto by
bz:
	dn = 1
	m.StepsLeft = b - 1
	gh = Fn10953(m, b6, b7, dn, b8)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == dn {
		b9 = b6
		ca = b7
		cb = b8
		cc = aT
		cd = 2
		goto h
	}
	goto s
bA:
	m.G0 = I + 16
	goto t
Q:
	gw = *(*int32)(unsafe.Add(a, _consts[30]))
	do = gw
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	dp = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+16)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if gy&128 != 0 {
		goto bB
	}
	ad = dq
bC:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if gA&2 == 0 {
		goto bD
	}
	du = ad
bE:
	P = 0
	ar = *(*int32)(unsafe.Add(a, uint32(du-8)))
	if ar == P {
		E = P
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch int32(uint32(gF)>>12)&31 - 1 {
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
		eJ = aq
		eK = ae
		eL = ad
		eM = v
		eN = w
		eO = x
		eP = y
		eQ = z
		eR = A
		goto a7
	}
	dx = ae + 16
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	dy = gL&240 | 10
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(dy)
	cU = dy
	cV = ad
	cW = v
	cX = w
	cY = x
	cZ = y
	c0 = z
	c1 = A
	bO = 2
	goto q
bB:
	ce = dp + 44
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ce)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if gz&128 != 0 {
		ce = ce + 28
		goto bI
	}
	ad = dr
	goto bC
bD:
	cf = ad
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(cf-8)))
	if aV == 0 {
		goto j
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aV)))
	switch int32(uint32(gB)>>12)&31 - 1 {
	case 0:
		E = aV
		goto b
	default:
	case 5:
		goto bK
	}
j:
	gD = *(*int32)(unsafe.Add(a, uint32(cf-4)))
	cg = gD & -4
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if gE&2 == 0 {
		cf = cg
		goto bJ
	}
	du = cg
	goto bE
bK:
	ds = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if gC&15 != 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	if dt != 0 {
		E = dt
		goto b
	}
	goto j
bG:
	aW = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if aW == 0 {
		E = P
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch int32(uint32(gI)>>12)&31 - 1 {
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
	dv = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if gG&15 != 0 {
		E = P
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	ae = gH
	goto i
bL:
	E = aW
	goto b
bM:
	dw = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if gJ&15 != 0 {
		E = P
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(dw+12)))
	ae = gK
	goto i
U:
	m.StepsLeft = b - 1
	Fn11005(m, C, c, X, 2)
	a = m.M
	b = m.StepsLeft
	dz = 1
	gN = m.G1
	if gN == dz {
		f = c
		g = ch
		h = aX
		i = v
		j = w
		k = x
		l = y
		n = z
		o = A
		p = dz
		goto a
	}
	goto V
W:
	aY = ch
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
	dA = 0
	goto Z
ab:
	gR = *(*int32)(unsafe.Add(a, uint32(r<<2+X)))
	aZ = gR
	goto ac
ad:
	co = 0
	gT = m.G1
	if gT == 2 {
		goto bN
	}
	s = aZ
	dC = co
	dD = co
bO:
	g1 = m.G1
	if g1 == 2 {
		goto bP
	}
	as = co
bQ:
	g8 = m.G1
	if g8 == 0 {
		goto bR
	}
	cq = dC
	at = dD
bS:
	ha = m.G1
	if ha|cq == 0 {
		goto bT
	}
	a0 = cq
bU:
	hc = m.G1
	dI = 0
	if base.B2i32(hc == dI)|base.B2i32(as == dI) != 0 {
		goto bV
	}
	cr = s
bW:
	hf = m.G1
	if hf == 0 {
		ct = cr
		dN = a0
		goto bX
	}
	af = cr
	dJ = a0
bY:
	hg = m.G1
	if hg == 0 {
		goto bZ
	}
	Q = af
	au = dJ
k:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(as == 1) != 0 {
		goto b0
	}
	a1 = au
b1:
	hl = m.G1
	if base.B2i32(hl == 0)&base.B2i32(a1 == 2) != 0 {
		cu = Q
		dO = a1
		goto b2
	}
	cs = Q
	a2 = a1
b3:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(as == 2) != 0 {
		goto b4
	}
	dM = cs
b5:
	ct = dM
	dN = a2
bX:
	hp = m.G1
	if hp == 0 {
		goto b6
	}
	cu = ct
	dO = dN
b2:
	hq = m.G1
	if hq == 0 {
		goto b7
	}
	cv = cu
b8:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(as == 3) != 0 {
		goto b9
	}
ca:
	hu = m.G1
	if hu == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hE = m.G1
	if hE == 1 {
		f = c
		g = aZ
		h = ci
		i = cj
		j = ck
		k = cl
		l = cm
		n = r
		o = cn
		p = 2
		goto a
	}
	d = dP
	goto ae
bN:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(cp)))
	gZ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	s = gY
	dC = g0
	dD = gZ
	goto bO
d:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = a5
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = a3
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = at
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 12
	dP = 0
	goto u
bP:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	as = g7
	goto bQ
bR:
	g9 = m.G0
	dE = g9 - 16
	m.G0 = dE
	cq = base.B2i32(s&255 == 14)
	at = dE
	goto bS
bT:
	hb = base.B2i32(s == 0)
	if s == 0 {
		Q = s
		au = hb
		goto k
	}
	dF = s & 3
	if dF != 0 {
		Q = s
		au = dF
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	dH = base.B2i32(dG&31 != 20)
	if dG&31 != 20 {
		af = s
		dJ = dH
		goto bY
	}
	a0 = dH
	goto bU
bV:
	m.StepsLeft = b - 1
	hd = Fn9936(m, s)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		a3 = s
		a4 = a0
		a5 = 0
		goto d
	}
	cr = hd
	goto bW
bZ:
	dK = *(*int32)(unsafe.Add(a, uint32(af)))
	hh = base.B2i32(dK&31 != 5)
	if dK&31 != 5 {
		Q = af
		au = hh
		goto k
	}
	cs = af
	a2 = af
	goto b3
b0:
	m.StepsLeft = b - 1
	hj = Fn7625(m, Q, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	dL = 1
	hk = m.G1
	if hk == dL {
		a3 = Q
		a4 = au
		a5 = dL
		goto d
	}
	a1 = hj
	goto b1
b4:
	m.StepsLeft = b - 1
	hn = Fn9948(m, a2)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		a3 = cs
		a4 = a2
		a5 = 2
		goto d
	}
	dM = hn
	goto b5
b6:
	m.G0 = at + 16
	dP = ct
	goto u
b7:
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	hr = *(*int32)(unsafe.Add(a, _consts[76]))
	cv = hr
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5036(m, cv, 25250384, at)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		a3 = cv
		a4 = dO
		a5 = 3
		goto d
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dQ = aZ
	goto ag
ai:
	dR = 0
	m.StepsLeft = b - 1
	hH = Fn10897(m, J, d, dR, dR)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		f = c
		g = J
		h = cx
		i = av
		j = aw
		k = K
		l = d
		n = r
		o = F
		p = 3
		goto a
	}
	a6 = hH
	goto aj
ak:
	if a6 != 0 {
		ag = a6
		dV = av
		goto aq
	}
	hK = *(*int32)(unsafe.Add(a, _consts[27]))
	a7 = hK
	goto al
am:
	dS = 0
	m.StepsLeft = b - 1
	hM = Fn10897(m, a7, d, dS, dS)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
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
	ax = hM
	goto an
ao:
	dT = base.B2i32(ax == 0)
	if ax == 0 {
		a9 = J
		ba = ax
		bb = dT
		bc = aw
		goto n
	}
	dU = dT
	goto ap
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	hQ = base.B2i32(a8 == 0)
	if a8 == 0 {
		a9 = J
		ba = ag
		bb = a8
		bc = hQ
		goto n
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	R = hR & 15
	cy = base.B2i32(R == 5)
	if R == 5 {
		B = J
		ay = ag
		d8 = R
		cG = cy
		goto aw
	}
	dW = base.B2i32(R != 7)
	if R != 7 {
		cN = dW
		L = ag
		S = R
		T = cy
		U = K
		V = F
		goto aR
	}
	dX = dW
	dY = R
	dZ = cy
	goto as
at:
	cz = 0
	hT = m.G1
	if hT == 2 {
		goto cc
	}
	ah = C
	be = d
	cA = cz
	d0 = cz
cd:
	h2 = m.G1
	if h2 == 2 {
		goto ce
	}
	cB = cz
cf:
	h9 = m.G1
	if h9 == 0 {
		goto cg
	}
	bh = cA
	cD = d0
ch:
	id = m.G1
	d3 = 0
	if base.B2i32(id == d3)|base.B2i32(cB == d3) != 0 {
		goto ci
	}
	cE = bh
cj:
	ih = m.G1
	if ih == 0 {
		goto ck
	}
	cF = be
cl:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(cB == 1) != 0 {
		goto cm
	}
cn:
	il = m.G1
	if il == 0 {
		goto co
	}
cp:
	iv = m.G1
	if iv == 1 {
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
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(bd)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ah = hY
	be = h1
	cA = hZ
	d0 = h0
	goto cd
v:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = d7
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cD
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 16
	goto cp
ce:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	cB = h8
	goto cf
cg:
	cC = 0
	if ah == cC {
		bf = cC
		goto w
	}
	if ah&3 != 0 {
		bf = cC
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = base.B2i32(ia&31 == 3)
w:
	bg = cA << 2 & 12
	if bf != 0 {
		goto cq
	}
	d1 = bg + 27748660
cr:
	ib = *(*int32)(unsafe.Add(a, uint32(d1)))
	if bf != 0 {
		goto cs
	}
	d2 = bg + 27748628
ct:
	ic = *(*int32)(unsafe.Add(a, uint32(d2)))
	bh = ic
	cD = ib
	goto ch
cq:
	d1 = bg + 27748676
	goto cr
cs:
	d2 = bg + 27748644
	goto ct
ci:
	m.StepsLeft = b - 1
	ie = Fn9487(m, cD, bh)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		d5 = be
		d6 = bh
		d7 = 0
		goto v
	}
	cE = ie
	goto cj
ck:
	m.StepsLeft = b - 1
	ii = Fn5208(m, be)
	a = m.M
	b = m.StepsLeft
	cF = ii
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn5209(m, cE, ah, cF)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	ik = m.G1
	if ik == d4 {
		d5 = cF
		d6 = cE
		d7 = d4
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
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	bj = base.B2i32(iy&1 == 0)
	goto ay
az:
	if bj == 0 {
		goto cu
	}
	d9 = bj
	ea = cG
cv:
	bu = d9
	bv = ea
	bw = K
	bx = F
	by = B + 16
	goto o
cw:
	cJ = cI
	ai = cH
	goto aA
cu:
	cH = B + 96
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI != 0 {
		goto cw
	}
	d9 = cI
	ea = cH
	goto cv
aB:
	cK = 0
	iB = m.G1
	if iB == 2 {
		goto cx
	}
	ec = cK
	ed = cK
cy:
	iI = m.G1
	if iI == 2 {
		goto cz
	}
	ee = cK
cA:
	iP = m.G1
	if iP == 0 {
		goto cB
	}
	bk = ec
	bl = ed
cC:
	iS = m.G1
	if iS == 0 {
		goto cD
	}
	bm = bk
cE:
	iU = m.G1
	eh = 0
	if base.B2i32(iU == eh)|base.B2i32(ee == eh) != 0 {
		goto cF
	}
	ei = bm
cG:
	cL = ei
x:
	iX = m.G1
	if iX == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i7 = m.G1
	if i7 == 1 {
		f = c
		g = B
		h = ay
		i = cJ
		j = ai
		k = K
		l = d
		n = r
		o = F
		p = 6
		goto a
	}
	G = ek
	goto aC
cx:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 8
	iF = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(eb)))
	iH = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	ec = iG
	ed = iH
	goto cy
cI:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bm
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = bl
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 8
	ek = 0
	goto y
cz:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ee = iO
	goto cA
cB:
	iQ = m.G0
	ef = iQ - 16
	m.G0 = ef
	iR = *(*int32)(unsafe.Add(a, _consts[66]))
	bk = iR
	bl = ef
	goto cC
cD:
	if bk == 0 {
		goto cJ
	}
	iT = *(*int32)(unsafe.Add(a, _consts[67]))
	if iT == 0 {
		cL = bk
		goto x
	}
	m.StepsLeft = b - 1
	eg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = eg
	bm = eg
	goto cE
cJ:
	cL = 28490368
	goto x
cF:
	m.StepsLeft = b - 1
	iV = Fn11147(m, bm)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		goto cI
	}
	ei = iV
	goto cG
cH:
	m.G0 = bl + 16
	ek = cL
	goto y
aD:
	if G == 0 {
		goto z
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if i9 != 0 {
		goto z
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	if el == 0 {
		bu = el
		bv = ai
		bw = G
		bx = F
		by = B + 16
		goto o
	}
z:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	em = 0
	aj = em
	bn = base.B2i32(ja&1 == em)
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
	jc = base.B2i32(bo == 0)
	if bo == 0 {
		ak = aj
		br = bo
		bs = G
		bt = jc
		goto f
	}
	jd = *(*int32)(unsafe.Add(a, uint32(G)))
	bp = bo
	az = jd
	aA = D + 12
	goto aG
aH:
	m.StepsLeft = b - 1
	jf = Fn9383(m, bp, az, aA)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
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
	bq = jf
	goto aI
aJ:
	en = base.B2i32(bq == 0)
	if bq == 0 {
		ak = aj
		br = en
		bs = az
		bt = aA
		goto f
	}
	ji = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eo = ji
	ep = en
	goto aK
aL:
	eq = ak
	goto aM
aN:
	er = B
	goto aO
aP:
	cM = *(*int32)(unsafe.Add(a, uint32(by+4)))
	if cM != 0 {
		J = cM
		cx = ay
		av = bu
		aw = bv
		K = bw
		F = bx
		goto ah
	}
	es = cM
	goto aQ
aS:
	jm = m.G1
	if jm == 2 {
		goto cK
	}
	bz = C
cL:
	jt = m.G1
	ju = m.G1
	if ju == 2 {
		goto cM
	}
	et = 0
cN:
	if base.B2i32(jt == 0)|base.B2i32(et == 0) != 0 {
		goto cO
	}
	ev = bz
cP:
	jD = m.G1
	if jD == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jO = m.G1
	if jO == 1 {
		f = c
		g = cN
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
	aB = ex
	goto aT
cK:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	bz = js
	goto cL
cR:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = 0
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	ew = 4
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + ew
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = bz
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + ew
	ex = 0
	goto A
cM:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	et = jA
	goto cN
cO:
	eu = 1
	m.StepsLeft = b - 1
	jB = Fn4402(m, bz, eu, 10)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == eu {
		goto cR
	}
	ev = jB
	goto cP
cQ:
	ex = ev
	goto A
aU:
	ey = 1
	m.StepsLeft = b - 1
	jQ = Fn10946(m, aB, d, L, ey, aB)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == ey {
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
	ez = jQ
	goto aV
aW:
	bA = r + 1
	eA = base.B2i32(bA != c)
	if bA != c {
		dB = eA
		ci = L
		cj = S
		ck = T
		cl = U
		cm = d
		r = bA
		cn = V
		goto aa
	}
	cO = eA
	bB = bA
	goto aX
aY:
	if c != 1 {
		bC = cO
		bD = L
		bE = S
		bF = T
		bG = U
		bH = d
		bI = bB
		bJ = V
		goto p
	}
	jU = *(*int32)(unsafe.Add(a, uint32(X)))
	cU = c
	cV = L
	cW = S
	cX = T
	cY = U
	cZ = d
	c0 = bB
	c1 = V
	bO = jU
	goto q
aZ:
	cP = 0
	jW = m.G1
	if jW == 2 {
		goto cS
	}
	W = c
	bL = X
	eB = cP
	cQ = cP
cT:
	j5 = m.G1
	if j5 == 2 {
		goto cU
	}
	cR = cP
cV:
	kc = m.G1
	if kc == 0 {
		goto cW
	}
	bM = eB
cX:
	ke = m.G1
	eC = 0
	if base.B2i32(ke == eC)|base.B2i32(cR == eC) != 0 {
		goto cY
	}
	H = bM
cZ:
	kh = m.G1
	if kh != 0 {
		goto c0
	}
	cS = base.B2i32(W <= 0)
c1:
	ki = m.G1
	if ki == 0 {
		goto c2
	}
c3:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(cR == 1) != 0 {
		goto c4
	}
c5:
	kl = m.G1
	if kl == 0 {
		goto c6
	}
l:
	km = m.G1
	if km == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kw = m.G1
	if kw == 1 {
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
	eI = cT
	goto a0
cS:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 16
	j0 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	j2 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	W = j1
	bL = j4
	eB = j2
	cQ = j3
	goto cT
B:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = eH
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	ks = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = W
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = eG
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 16
	cT = 0
	goto m
cU:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	cR = kb
	goto cV
cW:
	kd = *(*int32)(unsafe.Add(a, _consts[52]))
	bM = kd
	goto cX
cY:
	m.StepsLeft = b - 1
	kf = Fn3964(m, bM, W)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		eF = bM
		eG = cQ
		eH = 0
		goto B
	}
	H = kf
	goto cZ
c0:
	cS = cQ
	goto c1
c2:
	if cS != 0 {
		goto l
	}
	if bL == 0 {
		goto l
	}
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn3968(m, H, 0, W, bL, H)
	a = m.M
	b = m.StepsLeft
	eD = 1
	kk = m.G1
	if kk == eD {
		eF = H
		eG = cS
		eH = eD
		goto B
	}
	goto c5
c6:
	eE = *(*int32)(unsafe.Add(a, uint32(H)))
	if eE&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(H+12))) = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eE&-4161537 | W<<15
	cT = H
	goto m
c7:
	cT = H
	goto m
a1:
	m.G0 = D + 16
	m.StepsLeft = b
	return bO
a2:
	kz = *(*int32)(unsafe.Add(a, _consts[76]))
	bQ = kz
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5036(m, bQ, 25198144, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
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
	eS = 0
	kE = m.G1
	if kE == 2 {
		goto c8
	}
	c2 = 25272373
	bR = eS
c9:
	kL = m.G1
	if kL == 2 {
		goto da
	}
	eU = eS
db:
	kS = m.G1
	if kS == 0 {
		goto dc
	}
dd:
	kU = m.G1
	eW = 0
	if base.B2i32(kU == eW)|base.B2i32(eU == eW) != 0 {
		goto de
	}
df:
	kW = m.G1
	if kW == 0 {
		goto dg
	}
dh:
	k6 = m.G1
	if k6 == 1 {
		f = eJ
		g = eK
		h = eL
		i = eM
		j = eN
		k = eO
		l = eP
		n = eQ
		o = eR
		p = 12
		goto a
	}
	goto a9
c8:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 8
	kI = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(kI)))
	kJ = *(*int32)(unsafe.Add(a, uint32(eT)))
	kK = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	c2 = kJ
	bR = kK
	goto c9
di:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = 0
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = c2
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = bR
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 8
	goto dh
da:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	eU = kR
	goto db
dc:
	kT = m.G0
	eV = kT - 16
	m.G0 = eV
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = bR
	goto dd
de:
	m.StepsLeft = b - 1
	Fn5064(m, c2, bR)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		goto di
	}
	goto df
dg:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bf, bg, bh, bi, bj, bk, bl, Z, bm, bn, aa, ab, z, ac, e int32
	var o, p, bo, ad, bp, ae, bq, br, af, u, bs, bt, A, B, bu, C int32
	var ag, ah, ai, aj, ak, al, am, bv, an, c, d, q, D, ao, E, ap int32
	var F, aq, g, bw, ar, as, at, au, h, i, av, bx, G, by, aw, bz int32
	var ax, bA, ay, H, az, I, aA, J, K, aB, bB, aC, aD, L, aE, r int32
	var bC, bD, bE, N, O, aF, P, aG, aH, j, aI, aJ, Q, aK, aL, R int32
	var aM, aN, aO, bF, aP, aQ, bG, bH, S, aR, bI, s, aS, bJ, aT, aU int32
	var k, aV, T, bK, bL, bM, bN, U, aW, aX, l, aY, aZ, V, a0, a1 int32
	var W, a2, a3, X, a4, a5, bO, a6, a7, bP, bQ, bR, bS, bT, bU, bV int32
	var a8, bW, bX, bY, bZ, b0, b1, b2, a9, b3, b4, ba, bb, Y, b5, bc int32
	var bd, b6, b7, b8, b9, ca, cb, cc, be, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co int32
	var f, n, v, cp, w, x, y int64
	t = 0
	bf = m.G1
	if bf == 2 {
		goto f
	}
	Z = t
g:
	bm = m.G1
	if bm == 0 {
		goto h
	}
i:
	bO = m.G1
	a6 = 0
	if base.B2i32(bO == a6)|base.B2i32(Z == a6) != 0 {
		goto j
	}
k:
	cj = m.G1
	if cj == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	m.StepsLeft = b
	return 0
f:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Z = bl
	goto g
h:
	bn = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aa = 8
	ab = *(*int32)(unsafe.Add(a, uint32(bn+aa)))
	z = *(*int32)(unsafe.Add(a, uint32(ab+aa)))
	ac = 16
	e = *(*int32)(unsafe.Add(a, uint32(z+ac)))
	f = *(*int64)(unsafe.Add(a, uint32(e+ac)))
	o = base.I32_wrap_i64(f)
	if o&1 == 0 {
		goto n
	}
	af = int32(uint32(o)>>1) & 127
	u = base.I32_wrap_i64(int64(uint64(f)>>48)) & 255
o:
	if u != af {
		goto p
	}
	A = t
q:
	B = l1 + 4
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ag = bu - C<<2
	if base.I32_wrap_i64(f&1) != 0 {
		goto r
	}
	ah = o
	ai = u
	aj = ag
	ak = C
	al = A
	am = B
s:
	bv = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	c = ai
	d = aj
	q = ak
	D = al
	ao = am
	E = bv
t:
	ap = 28
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aq = 2
	g = d + F<<(uint(aq)%32)
	bw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(l1-ap) <= uint32(g+bw<<(uint(aq)%32)+ap) {
		goto a
	}
	ar = 2
	as = d + E<<(uint(ar)%32) - c<<(uint(ar)%32)
	if c <= 0 {
		goto u
	}
	at = c & 3
	if 4 <= uint32(c) {
		goto v
	}
	az = 0
w:
	I = 2
	aA = az << (uint(I) % 32)
	J = d + (aA + E<<(uint(I)%32) - c<<(uint(I)%32))
	K = aA + D
	aB = at
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	aC = 4
	aD = aB - 1
	if aD != 0 {
		J = J + aC
		K = K + aC
		aB = aD
		goto x
	}
	L = c
b:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(as+L<<2))) = aE
	n = *(*int64)(unsafe.Add(a, uint32(e+16)))
	r = base.I32_wrap_i64(n)
	if r&aE == 0 {
		goto y
	}
	if n&512 != 0 {
		goto z
	}
	x = n
	S = 0
c:
	aR = base.I32_wrap_i64(x)
	if aR&1 == 0 {
		goto A
	}
	s = base.I32_wrap_i64(int64(uint64(x)>>40)) & 255
B:
	aS = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(z+aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = d - aU
	k = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	aV = 28
	T = k - aV
	bK = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	if uint32(T) <= uint32(g+bK<<2+aV) {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	U = F - s
	if U <= 0 {
		goto d
	}
	aW = U & 7
	aX = 0
	if uint32(s-F) <= 4294967288 {
		goto C
	}
	a0 = aX
D:
	a1 = 2
	W = d + (s<<(uint(a1)%32) + a0<<(uint(a1)%32))
	a2 = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	a3 = a2 - 1
	if a3 != 0 {
		W = W + 4
		a2 = a3
		goto E
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	X = 8
	a4 = g + X
	*(*int32)(unsafe.Add(a, uint32(a4))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(g+4))) = bL
	*(*int64)(unsafe.Add(a, uint32(k-X))) = 0
	a5 = 12
	*(*int32)(unsafe.Add(a, uint32(k-a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(k-20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(k-24))) = g + a5
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + S<<2
	*(*int32)(unsafe.Add(a, uint32(k-16))) = bM
	*(*int32)(unsafe.Add(a, uint32(l0+X))) = T
	m.StepsLeft = b
	return 10
r:
	an = 255
	c = u
	d = ag
	q = C
	D = A
	ao = B
	E = base.I32_wrap_i64(int64(uint64(f)>>56)) + int32(uint32(o)>>24) + base.I32_wrap_i64(int64(uint64(f)>>32))&an + int32(uint32(o)>>10)&1 + base.I32_wrap_i64(int64(uint64(f)>>48))&an
	goto t
F:
	bq = *(*int32)(unsafe.Add(a, uint32(p+28)))
	br = *(*int32)(unsafe.Add(a, uint32(p+24)))
	af = bq
	u = br
	goto o
n:
	p = base.I32_wrap_i64(f)
	if p != -24 {
		goto G
	}
H:
	ad = l1 + 4
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ah = p
	ai = t
	aj = bp - ae<<2
	ak = ae
	al = t
	am = ad
	goto s
G:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bo&48 != 0 {
		goto F
	}
	goto H
p:
	bs = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = bs + bt<<2
	goto q
a:
	goto i
u:
	L = 0
	goto b
v:
	au = 0
	h = as
	i = D
	av = au
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	G = 4
	by = *(*int32)(unsafe.Add(a, uint32(i+G)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = by
	aw = 8
	bz = *(*int32)(unsafe.Add(a, uint32(i+aw)))
	*(*int32)(unsafe.Add(a, uint32(h+aw))) = bz
	ax = 12
	bA = *(*int32)(unsafe.Add(a, uint32(i+ax)))
	*(*int32)(unsafe.Add(a, uint32(h+ax))) = bA
	ay = 16
	H = av - G
	if au-c&2147483644 != H {
		h = h + ay
		i = i + ay
		av = H
		goto I
	}
	if at == 0 {
		L = c
		goto b
	}
	az = 0 - H
	goto w
e:
	aF = q - O
	P = N - aF
	if 0 < P {
		goto J
	}
	w = n
K:
	aO = base.I32_wrap_i64(w)
	if aO&1 == 0 {
		goto L
	}
	aP = base.I32_wrap_i64(int64(uint64(w) >> 56))
M:
	aQ = 2
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32((aP^-1)<<(uint(aQ)%32)+bG+aF<<(uint(aQ)%32))))
	x = w
	S = bH
	goto c
z:
	N = base.I32_wrap_i64(int64(uint64(n) >> 56))
	O = int32(uint32(r) >> 24)
	goto e
N:
	bD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(r+8)))
	N = bD
	O = bE
	goto e
y:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bC&2 != 0 {
		goto N
	}
	x = n
	S = 0
	goto c
J:
	aG = P & 7
	aH = 0
	if uint32(q-(O+N)) <= 4294967288 {
		goto O
	}
	aK = aH
P:
	aL = 2
	R = d + (q<<(uint(aL)%32) + aK<<(uint(aL)%32))
	aM = aG
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
	aN = aM - 1
	if aN != 0 {
		R = R + 4
		aM = aN
		goto Q
	}
R:
	cp = *(*int64)(unsafe.Add(a, uint32(e+16)))
	w = cp
	goto K
O:
	j = d + q<<2
	aI = aH
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	*(*int64)(unsafe.Add(a, uint32(j+24))) = v
	*(*int64)(unsafe.Add(a, uint32(j+16))) = v
	aJ = 8
	*(*int64)(unsafe.Add(a, uint32(j+aJ))) = v
	Q = aI + aJ
	if P&2147483640 != Q {
		j = j + 32
		aI = Q
		goto S
	}
	if aG == 0 {
		goto R
	}
	aK = Q
	goto P
L:
	bF = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aP = bF
	goto M
A:
	bI = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	s = bI
	goto B
C:
	l = d + s<<2
	aY = aX
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = y
	*(*int64)(unsafe.Add(a, uint32(l+24))) = y
	*(*int64)(unsafe.Add(a, uint32(l+16))) = y
	aZ = 8
	*(*int64)(unsafe.Add(a, uint32(l+aZ))) = y
	V = aY + aZ
	if U&2147483640 != V {
		l = l + 32
		aY = V
		goto T
	}
	if aW == 0 {
		goto d
	}
	a0 = V
	goto D
j:
	a7 = 0
	bP = m.G1
	if bP == 2 {
		goto U
	}
	a8 = a7
V:
	bW = m.G1
	if bW == 2 {
		goto W
	}
	a9 = a7
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	Y = a8
Z:
	b5 = m.G1
	bc = 0
	if base.B2i32(b5 == bc)|base.B2i32(a9 == bc) != 0 {
		goto aa
	}
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
ad:
	ci = m.G1
	if ci == 1 {
		goto m
	}
	goto k
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	a8 = bV
	goto V
ae:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + be
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = Y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + be
	goto ad
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	a9 = b2
	goto X
Y:
	b4 = m.G0
	ba = b4 - 16
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	Y = bb
	goto Z
aa:
	bd = 1
	m.StepsLeft = b - 1
	Fn10792(m, Y, bd)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == bd {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12006(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cB, cC, cD, cE, cF, f, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, b, e, bw, bx, by, bz, bA, bB, bC, aK, aL, aM, cS int32
	var cT, cU, cV, cW, cX, cY, k, cZ, c0, bD, bE, bF, bG, c1, bH, c2 int32
	var C, D, ae, aN, l, P, G, c3, c4, bI, c5, af, ag, ah, ai, c6 int32
	var bJ, c7, c8, c9, da, db, aj, dc, dd, de, df, ak, aO, aP, aQ, dg int32
	var dh, di, dj, dk, dl, dm, dn, bK, bL, do, dp, bM, dq, dr, ds, dt int32
	var du, dv, dw, al, dx, dy, dz, bN, dA, aR, dB, bO, dC, dD, bP, bQ int32
	var bR, Q, aS, bS, g, R, S, n, dE, aT, dF, dG, bT, bU, dH, am int32
	var dI, dJ, dK, T, U, bV, dL, dM, aU, dN, an, bW, ao, aV, aW, aX int32
	var aY, dO, dP, bX, dQ, aZ, dR, ap, V, d, aq, H, dS, a0, dT, dU int32
	var bY, a1, W, a2, dV, dW, dX, bZ, ar, o, dY, b0, X, Y, I, b1 int32
	var a3, dZ, d0, as, d1, b2, d2, d3, d4, d5, d6, at, d7, d8, d9, ea int32
	var au, a4, a5, a6, eb, ec, ed, ee, ef, eg, eh, ei, b3, ej, ek, b4 int32
	var el, em, en, eo, ep, eq, er, av, es, et, eu, b5, ev, Z, ew, ex int32
	var aa, b6, ey, b7, b8, ez, eA, aw, b9, ca, cb, cc, a7, ax, ay, az int32
	var eB, eC, cd, eD, a8, eE, ce, cf, cg, a9, ba, eF, ch, eG, eH, E int32
	var eI, bb, aA, eJ, eK, aB, bc, aC, eL, eM, eN, eO, eP, eQ, bd, eR int32
	var eS, eT, be, J, bf, eU, eV, eW, eX, eY, eZ, e0, e1, ci, cj, e2 int32
	var e3, ck, e4, e5, e6, e7, e8, e9, fa, bg, fb, fc, fd, fe, ff, p int32
	var ab, K, cl, bh, bi, bj, bk, fg, fh, fi, aD, fj, fk, cm, fl, cn int32
	var fm, fn, aE, aF, fo, aG, fp, fq, fr, fs, ft, ac, fu, fv, fw, fx int32
	var fy, aH, bl, bm, bn, co, fz, fA, fB, fC, fD, fE, fF, cp, fG, cq int32
	var F, cr, fH, fI, bo, cs, ct, aI, fJ, cu, fK, fL, cv, L, fM, fN int32
	var fO, fP, fQ, fR, fS, fT, ad, fU, fV, fW, cw, fX, N, fY, bp, aJ int32
	var fZ, f0, bq, cx, br, f1, f2, f3, f4, f5, f6, bs, f7, f8, f9, bt int32
	var O, bu, ga, gb, gc, gd, ge, gf, gg, gh, cy, cz, gi, gj, cA, gk int32
	var gl, gm, gn, gp, gq, gr, bv, gs, gt, gu, gv, j, gw, q, r, s int32
	var t, u, v, w, x, y, z, A, B, gx, gy, gz, gA, gB, gC, h int32
	var gD, gE, gF int32
	var gG, gH int64
	i = 0
	cB = m.G1
	if cB == 2 {
		goto k
	}
	b = l0
	e = l1
	bw = i
	bx = i
	by = i
	bz = i
	bA = i
	bB = i
	bC = i
	aK = i
	aL = i
	aM = i
l:
	cS = m.G1
	if cS == 2 {
		goto m
	}
	k = i
n:
	cZ = m.G1
	if cZ == 0 {
		goto o
	}
	C = bw
	D = bx
	ae = by
	aN = bz
	l = bA
	P = bB
	G = bC
p:
	c3 = m.G1
	if c3 == 0 {
		goto q
	}
	af = aN
	ag = aK
	ah = aL
	ai = aM
r:
	c6 = m.G1
	bJ = 0
	if base.B2i32(c6 == bJ)|base.B2i32(k == bJ) != 0 {
		goto s
	}
	aR = af
t:
	dB = m.G1
	if dB == 0 {
		goto u
	}
	bP = C
	bQ = D
	bR = ag
v:
	Q = bP
	aS = bQ
	bS = ae
	g = aR
	R = bR
	S = ah
	n = ai
w:
	dE = m.G1
	if dE != 0 {
		goto x
	}
	aT = base.B2i32(aS-Q != 2)
y:
	dF = m.G1
	if dF == 0 {
		goto z
	}
	ao = Q
	aV = aT
	aW = bS
	aX = P
	aY = G
A:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	aZ = ao
C:
	dR = m.G1
	if dR == 0 {
		j = aZ
		goto a
	}
	ap = aZ
	V = aV
	d = aW
	aq = aX
	H = aY
c:
	dS = m.G1
	if dS == 0 {
		goto D
	}
	a1 = ap
	W = V
	a2 = aq
E:
	dV = m.G1
	if dV == 0 {
		goto F
	}
	ar = a1
	o = a2
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	b0 = ar
	X = H
	Y = R
I:
	I = b0
	b1 = W
	a3 = S
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	as = b1
L:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
	Z = as
N:
	ew = m.G1
	ex = m.G1
	if ex != 0 {
		goto O
	}
	aa = base.B2i32(Z == 0)
P:
	if aa != 0 {
		goto Q
	}
	b6 = 1
R:
	if b6 != 0 {
		goto S
	}
T:
	eA = m.G1
	if eA == 0 {
		goto U
	}
	ca = I
	cb = Z
V:
	cc = ca
	a7 = cb
	ax = X
	ay = Y
	az = aa
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
	a9 = cc
	ba = a7
Y:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(k == 4) != 0 {
		goto Z
	}
	E = a9
aa:
	eI = m.G1
	if eI == 0 {
		goto ab
	}
	aB = b
	bc = e
	aC = ba
ac:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(k == 5) != 0 {
		goto ad
	}
ae:
	ff = m.G1
	if ff == 0 {
		j = E
		goto a
	}
	p = aB
	ab = bc
	K = E
	cl = aC
	bh = o
	bi = ax
	bj = ay
	bk = az
af:
	fg = m.G1
	if fg == 0 {
		goto ag
	}
	aE = K
	aF = cl
ah:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(k == 6) != 0 {
		goto ai
	}
	N = aE
aj:
	fY = m.G1
	if fY == 0 {
		goto ak
	}
	bq = p
	cx = ab
	br = aF
al:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(k == 7) != 0 {
		goto am
	}
an:
	j = N
a:
	gw = m.G1
	if gw == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 48
	cF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = cG
	e = cR
	bw = cH
	bx = cI
	by = cJ
	bz = cK
	bA = cL
	bB = cM
	bC = cN
	aK = cO
	aL = cP
	aM = cQ
	goto l
b:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = B
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = A
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 48
	m.StepsLeft = c
	return 0
m:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	k = cY
	goto n
o:
	c0 = m.G0
	bD = c0 - 16
	m.G0 = bD
	bE = e + 4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = b + 32
	c1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = e + 8
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	C = bF
	D = c2
	ae = bH
	aN = base.B2i32(bF != c1)
	l = bD
	P = bE
	G = bG
	goto p
q:
	if aN != 0 {
		goto ap
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if c4 == D {
		bI = b + 40
		c5 = *(*int32)(unsafe.Add(a, uint32(bI)))
		Q = C
		aS = D
		bS = bI
		g = c5
		R = aK
		S = aL
		n = aM
		goto w
	}
ap:
	af = b + 4
	ag = b + 40
	ah = b + 364
	ai = D - C
	goto r
s:
	c7 = m.G1
	if c7 == 2 {
		goto aq
	}
	ak = af
	aO = ah
	aP = C
	aQ = ai
ar:
	dg = m.G1
	dh = m.G1
	if dh == 2 {
		goto as
	}
	bK = 0
at:
	if base.B2i32(dg == 0)|base.B2i32(bK == 0) != 0 {
		goto au
	}
	bM = ak
av:
	dq = m.G1
	if dq == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		q = b
		r = e
		s = C
		t = D
		u = ae
		v = af
		w = P
		x = G
		y = ag
		z = ah
		A = ai
		B = 0
		goto b
	}
	aR = bN
	goto t
aq:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	de = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	df = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = dc
	aO = dd
	aP = de
	aQ = df
	goto ar
ax:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bL
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aQ
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bN = 0
	goto e
as:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bK = dn
	goto at
au:
	bL = 0
	m.StepsLeft = c - 1
	do = Fn11619(m, ak, aO, aP, aQ, bL)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto ax
	}
	bM = do
	goto av
aw:
	bN = bM
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aR
	bO = b + 36
	*(*int32)(unsafe.Add(a, uint32(bO))) = D
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	dC = *(*int32)(unsafe.Add(a, uint32(ae)))
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	bP = dD
	bQ = dC
	bR = bO
	goto v
x:
	aT = aS
	goto y
z:
	if aT != 0 {
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dG != 95 {
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if bT == 48 {
		goto d
	}
	if base.B2i32(uint32((bT-48)&255) < 10) != 0 {
		bU = b + 288
		dH = *(*int32)(unsafe.Add(a, uint32(bU)))
		ap = bU
		V = 1
		d = dH
		aq = P
		H = G
		goto c
	}
d:
	am = 0
	dI = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(g) < uint32(dI) {
		goto ay
	}
	T = am
az:
	U = *(*int32)(unsafe.Add(a, uint32(b+288)))
	bV = *(*int32)(unsafe.Add(a, uint32(U+12)))
	dL = base.B2i32(uint32(T) < uint32(bV))
	if uint32(T) < uint32(bV) {
		ap = T
		V = am
		d = U
		aq = dL
		H = G
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+292)))
	dN = *(*int32)(unsafe.Add(a, uint32(aU+T*24+16)))
	an = dM - dN
	bW = base.B2i32(an == -1)
	if an == -1 {
		ap = an
		V = am
		d = U
		aq = bW
		H = aU
		goto c
	}
	ao = an
	aV = am
	aW = U
	aX = bW
	aY = aU
	goto A
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(b+304)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+g<<2)))
	T = dK
	goto az
B:
	m.StepsLeft = c - 1
	dP = Fn12140(m, b, e, g, ao, 0)
	a = m.M
	c = m.StepsLeft
	bX = 1
	dQ = m.G1
	if dQ == bX {
		q = b
		r = e
		s = ao
		t = aV
		u = aW
		v = g
		w = aX
		x = aY
		y = R
		z = S
		A = n
		B = bX
		goto b
	}
	aZ = dP
	goto C
D:
	a0 = 0
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d+30))))
	if dT != 0 {
		j = a0
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	bY = dU & 16
	if bY != 0 {
		j = a0
		goto a
	}
	a1 = a0
	W = base.B2i32(V == 0)
	a2 = bY
	goto E
F:
	if W != 0 {
		p = b
		ab = e
		K = a1
		cl = W
		bh = a2
		bi = H
		bj = R
		bk = S
		goto af
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+1))))
	bZ = (dX - 48) & 255
	ar = base.B2i32(bZ == 0)
	o = bZ
	goto G
H:
	if ar != 0 {
		cc = ar
		a7 = W
		ax = H
		ay = R
		az = S
		goto W
	}
	b0 = 1
	X = b + 364
	Y = b + 4
	goto I
K:
	d0 = *(*int32)(unsafe.Add(a, uint32(I&255<<2)+uint32(_consts[81])))
	as = d0
	goto L
M:
	b2 = 2
	d2 = m.G1
	if d2 == b2 {
		goto aA
	}
	au = Y
	a4 = X
	a5 = as
	a6 = b2
aB:
	eb = m.G1
	ec = m.G1
	if ec == 2 {
		goto aC
	}
	b3 = 0
aD:
	if base.B2i32(eb == 0)|base.B2i32(b3 == 0) != 0 {
		goto aE
	}
	b4 = au
aF:
	el = m.G1
	if el == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ev = m.G1
	if ev == 1 {
		q = b
		r = e
		s = I
		t = as
		u = d
		v = g
		w = o
		x = X
		y = Y
		z = a3
		A = n
		B = 2
		goto b
	}
	Z = b5
	goto N
aA:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(at)))
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = d7
	a4 = d8
	a5 = d9
	a6 = ea
	goto aB
aH:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a6
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 16
	b5 = 0
	goto f
aC:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	b3 = ei
	goto aD
aE:
	m.StepsLeft = c - 1
	ej = Fn11619(m, au, a4, a5, a6, 2)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aH
	}
	b4 = ej
	goto aF
aG:
	b5 = b4
	goto f
O:
	aa = a3
	goto P
Q:
	b6 = ew
	goto R
S:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 3) != 0 {
		goto aI
	}
aJ:
	goto T
aI:
	b7 = 0
	b8 = 1
	m.StepsLeft = c - 1
	Fn11928(m, b, Z, b7, b7, b8)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == b8 {
		q = b
		r = e
		s = I
		t = Z
		u = d
		v = g
		w = o
		x = X
		y = Y
		z = aa
		A = n
		B = 3
		goto b
	}
	goto aJ
U:
	aw = I + 1
	b9 = base.B2i32(uint32(aw&255) <= uint32(o))
	if uint32(aw&255) <= uint32(o) {
		I = aw
		b1 = b9
		a3 = aa
		goto J
	}
	ca = aw
	cb = b9
	goto V
X:
	eC = *(*int32)(unsafe.Add(a, uint32(b+196)))
	cd = base.B2i32(eC == 54)
	if cd == 0 {
		goto aK
	}
	cf = cd
	cg = a7
aL:
	a9 = cf
	ba = cg
	goto Y
aK:
	eD = *(*int32)(unsafe.Add(a, uint32(b+288)))
	a8 = eD + 28
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ce = eE | 64
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(ce)
	cf = a8
	cg = ce
	goto aL
Z:
	ch = 0
	m.StepsLeft = c - 1
	eG = Fn12140(m, b, e, g, ch, ch)
	a = m.M
	c = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		q = b
		r = e
		s = a9
		t = ba
		u = d
		v = g
		w = o
		x = ax
		y = ay
		z = az
		A = n
		B = 4
		goto b
	}
	E = eG
	goto aa
ab:
	bb = d + 16
	aA = *(*int32)(unsafe.Add(a, uint32(bb)))
	eJ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if !(uint32(aA) < uint32(eJ)) {
		aB = b + 16
		bc = aA
		aC = bb
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = aA + 1
	eK = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(eK+aA<<2))) = E
	j = E
	goto a
ad:
	eM = m.G1
	if eM == 2 {
		goto aM
	}
	be = aB
	J = aC
	bf = E
aN:
	eU = m.G1
	eV = m.G1
	if eV == 2 {
		goto aO
	}
	ci = 0
aP:
	if base.B2i32(eU == 0)|base.B2i32(ci == 0) != 0 {
		goto aQ
	}
aR:
	e3 = m.G1
	if e3 == 0 {
		goto aS
	}
g:
	fe = m.G1
	if fe == 1 {
		q = aB
		r = bc
		s = E
		t = aC
		u = d
		v = g
		w = o
		x = ax
		y = ay
		z = az
		A = n
		B = 5
		goto b
	}
	goto ae
aM:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(bd)))
	eS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = eR
	J = eS
	bf = eT
	goto aN
aT:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	goto g
aO:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ci = e1
	goto aP
aQ:
	cj = 1
	m.StepsLeft = c - 1
	Fn11668(m, be, J, cj)
	a = m.M
	c = m.StepsLeft
	e2 = m.G1
	if e2 == cj {
		goto aT
	}
	goto aR
aS:
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ck + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*int32)(unsafe.Add(a, uint32(e4+ck<<2))) = bf
	goto g
ag:
	fh = *(*int32)(unsafe.Add(a, uint32(p+472)))
	if uint32(fh) < 2 {
		j = K
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fi-aD != 2 {
		j = K
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if fj != 105 {
		j = K
		goto a
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aD+1))))
	if fk != 116 {
		j = K
		goto a
	}
	cm = p + 28
	fl = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fl + 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2
	fm = *(*int32)(unsafe.Add(a, uint32(p+172)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aD - fm
	fn = *(*int32)(unsafe.Add(a, uint32(p)))
	gG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = gG
	aE = cn
	aF = fn
	goto ah
ai:
	aG = 0
	fp = m.G1
	if fp == 2 {
		goto aU
	}
	aH = aF
	bl = aE
	bm = aG
	bn = l
	co = aG
aV:
	fz = m.G1
	if fz == 2 {
		goto aW
	}
	cp = aG
aX:
	fG = m.G1
	if fG == 0 {
		goto aY
	}
	F = co
	cr = aG
aZ:
	fH = m.G1
	if fH == 0 {
		goto a0
	}
a1:
	fJ = m.G1
	cu = 0
	if base.B2i32(fJ == cu)|base.B2i32(cp == cu) != 0 {
		goto a2
	}
	cv = F
a3:
	L = cv
a4:
	fM = m.G1
	if fM == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fX = m.G1
	if fX == 1 {
		q = p
		r = ab
		s = aE
		t = aF
		u = d
		v = g
		w = bh
		x = bi
		y = bj
		z = bk
		A = n
		B = 6
		goto b
	}
	N = cw
	goto aj
aU:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 20
	ft = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(ac)))
	fv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aH = fu
	bl = fy
	bm = fv
	bn = fw
	co = fx
	goto aV
a6:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = F
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 20
	cw = 0
	goto h
aW:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cp = fF
	goto aX
aY:
	cq = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = cq
	cr = base.B2i32(cq == 0)
	goto aZ
a0:
	if cr != 0 {
		goto i
	}
	fI = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(F+8)))
	cs = fI - bo
	ct = F + bo
	aI = (-12 - ct) & 3
	if uint32(cs) < uint32(aI) {
		goto i
	}
	if !(uint32(cs-aI) < 16) {
		*(*int32)(unsafe.Add(a, uint32(F+8))) = aI + bo + 16
		L = aI + (ct + 12)
		goto a4
	}
i:
	goto a1
a2:
	m.StepsLeft = c - 1
	fK = Fn11565(m, aH, 16, 4)
	a = m.M
	c = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto a6
	}
	cv = fK
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bl
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(bm)
	fN = 89
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(fN)
	gH = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = gH
	cw = L
	goto h
ak:
	bp = d + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if !(uint32(aJ) < uint32(fZ)) {
		bq = p + 16
		cx = aJ
		br = bp
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = aJ + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(f0+aJ<<2))) = N
	j = N
	goto a
am:
	f2 = m.G1
	if f2 == 2 {
		goto a7
	}
	bt = bq
	O = br
	bu = N
a8:
	ga = m.G1
	gb = m.G1
	if gb == 2 {
		goto a9
	}
	cy = 0
ba:
	if base.B2i32(ga == 0)|base.B2i32(cy == 0) != 0 {
		goto bb
	}
bc:
	gj = m.G1
	if gj == 0 {
		goto bd
	}
j:
	gv = m.G1
	if gv == 1 {
		q = bq
		r = cx
		s = N
		t = br
		u = d
		v = g
		w = bh
		x = bi
		y = bj
		z = bk
		A = n
		B = 7
		goto b
	}
	goto an
a7:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	bt = f7
	O = f8
	bu = f9
	goto a8
be:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bt
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	goto j
a9:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	cy = gh
	goto ba
bb:
	cz = 1
	m.StepsLeft = c - 1
	Fn11668(m, bt, O, cz)
	a = m.M
	c = m.StepsLeft
	gi = m.G1
	if gi == cz {
		goto be
	}
	goto bc
bd:
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cA + 1
	gk = *(*int32)(unsafe.Add(a, uint32(O+8)))
	*(*int32)(unsafe.Add(a, uint32(gk+cA<<2))) = bu
	goto j
ao:
	m.G0 = l + 16
	m.StepsLeft = c
	return j
}
func Fn12040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, aq, c, f, ae, bu, bv, aU, aV, aW, aX int32
	var ar, U, D, as, E, cZ, c0, c1, c2, c3, c4, c5, h, c6, c7, bw int32
	var d, at, c8, bx, c9, by, au, av, aw, aY, ax, da, bz, db, aZ, ay int32
	var N, a0, V, dc, bA, dd, de, df, dg, dh, bB, az, O, i, j, l int32
	var di, dj, dk, W, dl, dm, aA, dn, af, B, do, dp, dq, a1, bC, bD int32
	var bE, F, G, H, aB, aC, ag, X, dr, ds, dt, du, dv, dw, C, dx int32
	var bF, bG, a2, bH, aD, ah, ai, dy, bI, aE, dz, dA, bJ, dB, bK, bL int32
	var bM, aj, ak, al, Y, Z, I, J, K, dC, dD, aF, aG, aH, dE, dF int32
	var dG, bN, dH, bO, dI, a3, dJ, bP, bQ, dK, bR, dL, dM, bS, bT, aI int32
	var aJ, am, an, ao, ap, dN, aK, dO, dP, dQ, dR, dS, P, dT, dU, dV int32
	var dW, dX, dY, dZ, aL, a4, a5, a6, a7, a8, bU, d0, d1, d2, d3, d4 int32
	var d5, d6, bV, d7, bW, Q, bX, d8, d9, a9, bY, bZ, aM, ea, b0, eb int32
	var ec, b1, L, ed, ee, ef, eg, eh, ei, ej, ek, R, el, em, en, b2 int32
	var eo, aa, ep, aN, eq, b3, er, b4, es, b5, aO, aP, aQ, et, aR, eu int32
	var ev, ew, ex, ey, ab, ez, eA, eB, eC, eD, eE, aS, ba, bb, bc, bd int32
	var b6, eF, eG, eH, eI, eJ, eK, eL, b7, eM, b8, S, b9, eN, eO, be int32
	var ca, cb, aT, eP, cc, eQ, eR, cd, T, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, ac, e0, e1, e2, ce, e3, cf, cg, ch, bf, bg, ci, e4, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, e5, cj, e6, e7, e8, e9, fa int32
	var fb, fc, ck, fd, fe, ff, fg, fh, fi, fj, cl, fk, fl, bs, fm, cm int32
	var cn, fn, fo, fp, fq, fr, fs, ft, fu, co, fv, fw, fx, fy, fz, fA int32
	var fB, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, fC, cA, fD, fE int32
	var fF, fG, fH, fI, fJ, cB, fK, fL, fM, fN, fO, fP, fQ, cC, fR, fS int32
	var ad, bt, fT, cD, fU, fV, fW, fX, fY, fZ, f0, f1, cE, f2, f3, f4 int32
	var f5, f6, f7, f8, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, f9, ga, gb, gc, gd, ge, g, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq int64
	_, _ = fn, fU
	k = 0
	cF = m.G1
	if cF == 2 {
		goto g
	}
	aq = l0
	c = l1
	f = l2
	ae = l3
	bu = k
	bv = k
	aU = k
	aV = k
	aW = k
	aX = k
	ar = k
	U = k
	D = k
	as = k
	E = k
h:
	cZ = m.G1
	if cZ == 2 {
		goto i
	}
	h = k
j:
	c6 = m.G1
	if c6 == 0 {
		goto k
	}
	d = bu
	at = bv
l:
	c8 = m.G1
	if c8 == 0 {
		goto m
	}
	au = at
	av = aU
	aw = aV
	aY = aW
	ax = aX
n:
	da = m.G1
	bz = 0
	if base.B2i32(da == bz)|base.B2i32(h == bz) != 0 {
		goto o
	}
p:
	aZ = au
	ay = av
	N = aw
	a0 = aY
	V = ax
q:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	de = m.G1
	if de == 0 {
		goto t
	}
	az = ae
	O = aZ
	i = a0
	j = ar
	l = as
u:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	W = az
w:
	dl = m.G1
	if dl == 0 {
		goto x
	}
	aA = ay
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
	af = aA
	B = U
A:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	dq = m.G1
	if dq == 0 {
		goto D
	}
	bE = W
	F = N
	G = V
	H = E
E:
	aB = bE
	aC = O
	ag = af
	X = D
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = m.G1
	if dr == 0 {
		goto G
	}
H:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
	C = aC
L:
	dx = m.G1
	if dx == 0 {
		goto M
	}
	aD = aB
	ah = ag
	ai = X
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	aE = aD
P:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
R:
	bJ = aE
S:
	dB = m.G1
	if dB == 0 {
		goto T
	}
	bM = bJ
U:
	aj = bM
	ak = C
	al = ah
	Y = F
	Z = G
	I = B
	J = ai
	K = H
b:
	dC = m.G1
	if dC == 0 {
		goto V
	}
	aF = aj
	aG = ak
	aH = al
W:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
Y:
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	aI = aF
	aJ = aG
	am = aH
	an = Y
	ao = i
	ap = Z
aa:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 8) != 0 {
		goto ab
	}
	aa = aI
ac:
	ep = m.G1
	if ep != 0 {
		goto ad
	}
	aN = base.B2i32(f != 2)
ae:
	eq = m.G1
	if eq == 0 {
		goto af
	}
	aO = c
	aP = aN
	aQ = am
ag:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(h == 9) != 0 {
		goto ah
	}
	cf = aa
ai:
	cg = aO
	ch = aP
	bf = cf
	bg = aJ
	ci = aQ
aj:
	e4 = m.G1
	if e4 == 0 {
		goto ak
	}
	bh = cg
	bi = ch
	bj = bf
	bk = bg
	bl = ci
	bm = an
	bn = ao
	bo = ap
	bp = I
	bq = J
	br = K
al:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(h == 10) != 0 {
		goto am
	}
an:
	fB = m.G1
	if fB == 0 {
		goto ao
	}
	cp = bh
	cq = bi
	cr = bj
	cs = bk
	ct = bl
	cu = bm
	cv = bn
	cw = bo
	cx = bp
	cy = bq
	cz = br
ap:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(h == 11) != 0 {
		goto aq
	}
ar:
	f8 = m.G1
	if f8 == 0 {
		goto as
	}
	m.StepsLeft = b
	return
g:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 60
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
	cX = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = cK
	c = cY
	f = cL
	ae = cM
	bu = cN
	bv = cO
	aU = cP
	aV = cQ
	aW = cR
	aX = cS
	ar = cT
	U = cU
	D = cV
	as = cW
	E = cX
	goto h
a:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = A
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = z
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 60
	m.StepsLeft = b
	return
i:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	h = c5
	goto j
k:
	c7 = m.G0
	bw = c7 + -64
	m.G0 = bw
	d = bw
	at = base.B2i32(f == 2)
	goto l
m:
	if at != 0 {
		aZ = at
		ay = aU
		N = aV
		a0 = aW
		V = aX
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+200)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	by = *(*int32)(unsafe.Add(a, uint32(c+204)))
	au = by - bx
	av = c + 4
	aw = c + 276
	aY = by
	ax = bx - c9
	goto n
o:
	m.StepsLeft = b - 1
	Fn11631(m, av, aw, ax, au, 269)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		n = c
		o = f
		p = ae
		q = au
		r = av
		s = aw
		t = aY
		u = ax
		v = ar
		w = U
		x = D
		y = as
		z = E
		A = 0
		goto a
	}
	goto p
r:
	m.StepsLeft = b - 1
	Fn11936(m, c)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dd = m.G1
	if dd == bA {
		n = c
		o = f
		p = ae
		q = aZ
		r = ay
		s = N
		t = a0
		u = V
		v = ar
		w = U
		x = D
		y = as
		z = E
		A = bA
		goto a
	}
	goto s
t:
	df = *(*int32)(unsafe.Add(a, uint32(c+192)))
	dg = *(*int32)(unsafe.Add(a, uint32(c+188)))
	dh = *(*int32)(unsafe.Add(a, uint32(c+184)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	bB = ae + 1
	az = bB & 65535
	O = bB
	i = dg
	j = df
	l = dh
	goto u
v:
	m.StepsLeft = b - 1
	dj = Fn12125(m, c, az)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		n = c
		o = f
		p = az
		q = O
		r = ay
		s = N
		t = i
		u = V
		v = j
		w = U
		x = D
		y = l
		z = E
		A = 2
		goto a
	}
	W = dj
	goto w
x:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aA = base.B2i32(dm == 51)
	goto y
z:
	if aA != 0 {
		aj = W
		ak = O
		al = aA
		Y = N
		Z = V
		I = U
		J = D
		K = E
		goto b
	}
	af = d + 40
	B = c + 156
	goto A
B:
	m.StepsLeft = b - 1
	Fn11673(m, B, af, W)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		n = c
		o = f
		p = W
		q = O
		r = af
		s = N
		t = i
		u = V
		v = j
		w = B
		x = D
		y = l
		z = E
		A = 3
		goto a
	}
	goto C
D:
	a1 = c + 196
	bC = *(*int32)(unsafe.Add(a, uint32(a1)))
	bD = base.B2i32(bC != 3)
	if bC != 3 {
		aj = bD
		ak = O
		al = af
		Y = N
		Z = a1
		I = B
		J = D
		K = E
		goto b
	}
	bE = bD
	F = c + 44
	G = a1
	H = O & 65535
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(F))) = 4224
	goto H
I:
	m.StepsLeft = b - 1
	Fn11936(m, c)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		n = c
		o = f
		p = aB
		q = aC
		r = ag
		s = F
		t = i
		u = G
		v = j
		w = B
		x = X
		y = l
		z = H
		A = 4
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	dv = Fn12125(m, c, H)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		n = c
		o = f
		p = aB
		q = aC
		r = ag
		s = F
		t = i
		u = G
		v = j
		w = B
		x = X
		y = l
		z = H
		A = 5
		goto a
	}
	C = dv
	goto L
M:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	bG = base.B2i32(bF == 51)
	if bF == 51 {
		aj = bG
		ak = C
		al = ag
		Y = F
		Z = G
		I = B
		J = X
		K = H
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if a2 == -1 {
		bh = c
		bi = f
		bj = bG
		bk = C
		bl = a2
		bm = F
		bn = i
		bo = G
		bp = B
		bq = X
		br = H
		goto al
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aD = bH
	ah = a2
	ai = base.B2i32(bH&31 == 0)
	goto N
O:
	if ai != 0 {
		aE = d + 40
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aD + 4
	bI = ah + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bI
	bJ = bI
	goto S
Q:
	m.StepsLeft = b - 1
	Fn11673(m, B, aE, C)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		n = c
		o = f
		p = aE
		q = C
		r = ah
		s = F
		t = i
		u = G
		v = j
		w = B
		x = ai
		y = l
		z = H
		A = 6
		goto a
	}
	goto R
T:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	bL = base.B2i32(bK == 3)
	if bK == 3 {
		aB = bL
		aC = C
		ag = ah
		X = ai
		goto F
	}
	bM = bL
	goto U
V:
	if l != 105 {
		cp = c
		cq = f
		cr = aj
		cs = ak
		ct = al
		cu = Y
		cv = i
		cw = Z
		cx = I
		cy = J
		cz = K
		goto ap
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = c + 156
	aG = dD
	aH = d + 40
	goto W
X:
	m.StepsLeft = b - 1
	Fn11674(m, aF, aG, aH)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		n = c
		o = f
		p = aF
		q = aG
		r = aH
		s = Y
		t = i
		u = Z
		v = j
		w = I
		x = J
		y = l
		z = K
		A = 7
		goto a
	}
	goto Y
Z:
	bN = c + 28
	dH = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dH + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	dI = *(*int32)(unsafe.Add(a, uint32(c+172)))
	a3 = i - dI
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bP == 0 {
		goto at
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(dK+bP<<2-4)))
	dL = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bS = j - i
	bT = dL - a3 + dM
au:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a3
	gi = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gk
	aI = d + 32
	aJ = 0
	am = bO
	an = d + 24
	ao = d + 16
	ap = dJ
	goto aa
at:
	bQ = j - i
	bS = bQ
	bT = bQ
	goto au
ab:
	aK = 0
	dO = m.G1
	if dO == 2 {
		goto av
	}
	aL = ap
	a4 = am
	a5 = aK
	a6 = aI
	a7 = an
	a8 = ao
	bU = aK
aw:
	d0 = m.G1
	if d0 == 2 {
		goto ax
	}
	bV = aK
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	Q = bU
	bX = aK
aA:
	d8 = m.G1
	if d8 == 0 {
		goto aB
	}
aC:
	ea = m.G1
	b0 = 0
	if base.B2i32(ea == b0)|base.B2i32(bV == b0) != 0 {
		goto aD
	}
	b1 = Q
aE:
	L = b1
aF:
	ed = m.G1
	if ed == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eo = m.G1
	if eo == 1 {
		n = c
		o = f
		p = aI
		q = aJ
		r = am
		s = an
		t = ao
		u = ap
		v = j
		w = I
		x = J
		y = l
		z = K
		A = 8
		goto a
	}
	aa = b2
	goto ac
av:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 28
	dS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	dU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(P)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aL = dT
	a4 = dZ
	a5 = dU
	a6 = dV
	a7 = dW
	a8 = dX
	bU = dY
	goto aw
aH:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = Q
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	b2 = 0
	goto c
ax:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bV = d6
	goto ay
az:
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = bW
	bX = base.B2i32(bW == 0)
	goto aA
aB:
	if bX != 0 {
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bY = d9 - a9
	bZ = Q + a9
	aM = (-12 - bZ) & 3
	if uint32(bY) < uint32(aM) {
		goto d
	}
	if !(uint32(bY-aM) < 32) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = aM + a9 + 32
		L = aM + (bZ + 12)
		goto aF
	}
d:
	goto aC
aD:
	m.StepsLeft = b - 1
	eb = Fn11565(m, aL, 32, 4)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aH
	}
	b1 = eb
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a4
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(a5)
	ee = 146
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ee)
	gl = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = gn
	b2 = L
	goto c
ad:
	aN = f
	goto ae
af:
	if aN != 0 {
		b3 = c + 28
		er = *(*int32)(unsafe.Add(a, uint32(b3)))
		b4 = er + 1
		*(*int32)(unsafe.Add(a, uint32(b3))) = b4
		es = *(*int32)(unsafe.Add(a, uint32(c)))
		b5 = 8
		gp = *(*int64)(unsafe.Add(a, uint32(aa+b5)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = gp
		aO = es
		aP = d + b5
		aQ = b4
		goto ag
	}
	cg = c
	ch = aN
	bf = aa
	bg = 9
	ci = am
	goto aj
ah:
	aR = 0
	eu = m.G1
	if eu == 2 {
		goto aI
	}
	aS = aO
	ba = aQ
	bb = aR
	bc = aP
	bd = aa
	b6 = aR
aJ:
	eF = m.G1
	if eF == 2 {
		goto aK
	}
	b7 = aR
aL:
	eM = m.G1
	if eM == 0 {
		goto aM
	}
	S = b6
	b9 = aR
aN:
	eN = m.G1
	if eN == 0 {
		goto aO
	}
aP:
	eP = m.G1
	cc = 0
	if base.B2i32(eP == cc)|base.B2i32(b7 == cc) != 0 {
		goto aQ
	}
	cd = S
aR:
	T = cd
aS:
	eS = m.G1
	if eS == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e3 = m.G1
	if e3 == 1 {
		n = aO
		o = aP
		p = aa
		q = aJ
		r = aQ
		s = an
		t = ao
		u = ap
		v = j
		w = I
		x = J
		y = l
		z = K
		A = 9
		goto a
	}
	cf = ce
	goto ai
aI:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 24
	ey = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ab)))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aS = ez
	ba = eE
	bb = eA
	bc = eB
	bd = eC
	b6 = eD
	goto aJ
aU:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = S
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 24
	ce = 0
	goto e
aK:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	b7 = eL
	goto aL
aM:
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	S = b8
	b9 = base.B2i32(b8 == 0)
	goto aN
aO:
	if b9 != 0 {
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(S+4)))
	be = *(*int32)(unsafe.Add(a, uint32(S+8)))
	ca = eO - be
	cb = S + be
	aT = (-12 - cb) & 3
	if uint32(ca) < uint32(aT) {
		goto f
	}
	if !(uint32(ca-aT) < 20) {
		*(*int32)(unsafe.Add(a, uint32(S+8))) = aT + be + 20
		T = aT + (cb + 12)
		goto aS
	}
f:
	goto aP
aQ:
	m.StepsLeft = b - 1
	eQ = Fn11565(m, aS, 20, 4)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto aU
	}
	cd = eQ
	goto aR
aT:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ba
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(bb)
	eT = 51
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(eT)
	gq = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = gq
	ce = T
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aq))) = bf
	m.G0 = d - -64
	m.StepsLeft = b
	return
am:
	cj = 0
	e6 = m.G1
	if e6 == 2 {
		goto aV
	}
	ck = cj
aW:
	fd = m.G1
	if fd == 2 {
		goto aX
	}
	cl = cj
aY:
	fk = m.G1
	if fk == 0 {
		goto aZ
	}
	bs = ck
a0:
	fm = m.G1
	cm = 0
	if base.B2i32(fm == cm)|base.B2i32(cl == cm) != 0 {
		goto a1
	}
a2:
	fp = m.G1
	if fp == 0 {
		goto a3
	}
a4:
	fA = m.G1
	if fA == 1 {
		n = bh
		o = bi
		p = bj
		q = bk
		r = bl
		s = bm
		t = bn
		u = bo
		v = j
		w = bp
		x = bq
		y = l
		z = br
		A = 10
		goto a
	}
	goto an
aV:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	ck = fc
	goto aW
a5:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + co
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bs
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + co
	goto a4
aX:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cl = fj
	goto aY
aZ:
	fl = *(*int32)(unsafe.Add(a, _consts[82]))
	bs = fl
	goto a0
a1:
	cn = 1
	m.StepsLeft = b - 1
	fn = Fn12637(m, 25393209, 33, cn, bs)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cn {
		goto a5
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cA = 0
	fD = m.G1
	if fD == 2 {
		goto a6
	}
	cB = cA
a7:
	fK = m.G1
	if fK == 2 {
		goto a8
	}
	cC = cA
a9:
	fR = m.G1
	if fR == 0 {
		goto ba
	}
	bt = cB
bb:
	fT = m.G1
	cD = 0
	if base.B2i32(fT == cD)|base.B2i32(cC == cD) != 0 {
		goto bc
	}
bd:
	fW = m.G1
	if fW == 0 {
		goto be
	}
bf:
	f7 = m.G1
	if f7 == 1 {
		n = cp
		o = cq
		p = cr
		q = cs
		r = ct
		s = cu
		t = cv
		u = cw
		v = j
		w = cx
		x = cy
		y = l
		z = cz
		A = 11
		goto a
	}
	goto ar
a6:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cB = fJ
	goto a7
bg:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cE = 4
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + cE
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = bt
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + cE
	goto bf
a8:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cC = fQ
	goto a9
ba:
	fS = m.G0
	ad = fS - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 7020
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 25259731
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(ad))) = 25318787
	bt = ad
	goto bb
bc:
	m.StepsLeft = b - 1
	fU = Fn12631(m, 28475104, 25402088, bt)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bg
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cn, co, cp, cq, cr, p, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, c, t, u, bm, bn, v, w, x, y, z, cC, cD, cE, cF, cG int32
	var cH, cI, e, cJ, cK, bo, cL, d, q, cM, bp, O, cN, bq, br, cO int32
	var cP, aJ, cQ, aK, cR, bs, bt, bu, bv, aL, cS, bw, cT, cU, bx, by int32
	var cV, bz, bA, cW, bB, bC, bD, cX, bE, cY, bF, bG, cZ, P, Q, R int32
	var I, S, J, K, L, c0, bH, aM, c1, c2, c3, c4, c5, A, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, T, aN, aO, aP, aQ, aR, aS, aT, bI int32
	var df, dg, dh, di, dj, dk, dl, bJ, dm, bK, D, bL, dn, do, aU, bM int32
	var bN, U, dp, bO, dq, dr, bP, r, ds, dt, du, dv, dw, dx, dy, dz int32
	var B, dA, dB, dC, bQ, dD, F, dE, dF, dG, V, G, W, dH, bR, dI int32
	var dJ, dK, dL, dM, aV, dN, dO, dP, X, N, Y, dQ, dR, dS, dT, dU int32
	var dV, dW, bS, dX, dY, bT, dZ, bU, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, aW, d9, ea, eb, ec, ed, bV, ee, bW, bX, bY, ef, aX, aY, bZ int32
	var b0, b1, b2, b3, aZ, b4, eg, eh, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var ei, b5, Z, aa, ej, ek, el, a8, em, a9, ab, ac, ad, ae, af, ag int32
	var ah, en, eo, ep, ai, eq, er, es, ba, et, bb, aj, ak, al, am, an int32
	var ao, ap, eu, ev, ew, aq, ex, ey, ez, bc, eA, bd, ar, as, at, au int32
	var av, aw, ax, eB, eC, eD, ay, eE, eF, eG, be, eH, b6, b7, b8, b9 int32
	var ca, bf, bg, bh, eI, cb, cc, eJ, eK, az, aA, aB, aC, aD, eL, eM int32
	var eN, eO, eP, aE, eQ, aF, eR, eS, eT, eU, eV, bi, eW, eX, eY, aG int32
	var cd, ce, eZ, e0, e1, e2, e3, e4, e5, cf, e6, e7, H, cg, e8, ch int32
	var e9, aH, bj, aI, fa, ci, bk, fb, fc, cj, fd, fe, ff, fg, fh, fi int32
	var fj, bl, fk, fl, fm, ck, fn, cl, E, fo, f, g, h, i, j, k int32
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
	bm = C
	bn = C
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
	d = bm
	q = bn
m:
	cM = m.G1
	if cM == 0 {
		goto n
	}
	O = t
o:
	cN = m.G1
	bq = 0
	if base.B2i32(cN == bq)|base.B2i32(e == bq) != 0 {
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
	b6 = be
	b7 = ar
	b8 = as
	b9 = at
	ca = au
	bf = av
	bg = aw
	bh = ax
af:
	eI = m.G1
	if eI == 0 {
		goto ag
	}
	az = b6
	aA = b7
	aB = b8
	aC = b9
	aD = ca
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
	bm = cu
	bn = cv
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
	bo = cK - 80
	m.G0 = bo
	cL = *(*int32)(unsafe.Add(a, uint32(c+196)))
	d = bo
	q = cL - 6
	goto m
n:
	switch q {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 39, 63, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118:
		aK = t
		goto r
	default:
		b6 = t
		b7 = u
		b8 = q
		b9 = v
		ca = w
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
	bp = 0
aq:
	O = bp
	goto o
ap:
	bp = 4224
	goto aq
p:
	br = 0
	m.StepsLeft = b - 1
	cO = Fn12134(m, c, br, O)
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
		o = br
		goto a
	}
	aJ = cO
	goto q
s:
	bs = 0
	bt = base.B2i32(aK == bs)
	if bt == bs {
		goto ar
	}
	bv = bt
as:
	aL = bv
	goto t
ar:
	bu = c + 44
	*(*int32)(unsafe.Add(a, uint32(bu))) = 4224
	bv = bu
	goto as
u:
	m.StepsLeft = b - 1
	Fn11936(m, c)
	a = m.M
	b = m.StepsLeft
	bw = 1
	cT = m.G1
	if cT == bw {
		f = aL
		g = u
		h = q
		i = v
		j = w
		k = x
		l = y
		n = z
		o = bw
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 27887768
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bx
	by = c + 28
	cV = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = cV + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cm
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cm
	bA = c + 192
	cW = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = c + 188
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = cW - bC
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bD
	cX = base.B2i32(c == -184)
	if c == -184 {
		goto at
	}
	bE = bD
au:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bE
	cY = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bF = bC - cY
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bF
	if c == -184 {
		goto av
	}
	bG = bF
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bG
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
	P = bz
	Q = bA
	R = cZ
	I = d + 32
	S = bB
	J = d + 24
	K = d + 16
	L = d + 8
	goto x
at:
	bE = bx
	goto au
av:
	bG = 0
	goto aw
y:
	bH = 2
	aM = 0
	c1 = m.G1
	if c1 == bH {
		goto ax
	}
	T = R
	aN = P
	aO = bH
	aP = I
	aQ = J
	aR = K
	aS = L
	aT = d
	bI = aM
ay:
	df = m.G1
	if df == 2 {
		goto az
	}
	bJ = aM
aA:
	dm = m.G1
	if dm == 0 {
		goto aB
	}
	D = bI
	bL = aM
aC:
	dn = m.G1
	if dn == 0 {
		goto aD
	}
aE:
	dp = m.G1
	bO = 0
	if base.B2i32(dp == bO)|base.B2i32(bJ == bO) != 0 {
		goto aF
	}
	bP = D
aG:
	r = bP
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
	F = bQ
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
	bI = dd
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
	bQ = 0
	goto c
az:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bJ = dl
	goto aA
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	D = bK
	bL = base.B2i32(bK == 0)
	goto aC
aD:
	if bL != 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bM = do - aU
	bN = D + aU
	U = (-12 - bN) & 3
	if uint32(bM) < uint32(U) {
		goto d
	}
	if !(uint32(bM-U) < 48) {
		*(*int32)(unsafe.Add(a, uint32(D+8))) = U + aU + 48
		r = U + (bN + 12)
		goto aH
	}
d:
	goto aE
aF:
	m.StepsLeft = b - 1
	dq = Fn11565(m, T, 48, 4)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aJ
	}
	bP = dq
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
	bQ = r
	goto c
A:
	dF = *(*int32)(unsafe.Add(a, uint32(S)))
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	V = dG
	G = F + 40
	W = dF
	goto B
C:
	bR = 0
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
	bS = bR
aN:
	dX = m.G1
	dY = m.G1
	if dY != 0 {
		goto aO
	}
	bT = base.B2i32(uint32(N) <= uint32(Y))
aP:
	if base.B2i32(dX == 0)&bT == 0 {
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
	bS = dW
	goto aN
aO:
	bT = bR
	goto aP
aQ:
	dZ = m.G1
	bU = 0
	if base.B2i32(dZ == bU)|base.B2i32(bS == bU) != 0 {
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
	Fn12541(m, 25283088, 25298475, 10, 25183036)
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
	bV = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if bV != 0 {
		goto aX
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if bY == bX {
		goto aY
	}
	ef = *(*int32)(unsafe.Add(a, uint32(G)))
	aX = ef
	aY = bY - 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	b0 = 0
	if bZ < b0 {
		goto a0
	}
	b1 = 1
	if aY != 0 {
		aX = aX + b1
		aY = aY - b1
		goto aZ
	}
a0:
	b2 = base.B2i32(b0 <= bZ)
a1:
	if b2 != 0 {
		goto a2
	}
	b3 = bX
a3:
	aZ = b3
f:
	b4 = F + 2
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	eh = aZ | eg
	*(*uint16)(unsafe.Add(a, uint32(b4))) = uint16(eh)
	E = F
	goto b
aX:
	if bV == 27879584 {
		aZ = 4
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if ee == 27879596 {
		goto a4
	}
	bW = 0
a5:
	aZ = bW
	goto f
a4:
	bW = 8
	goto a5
aY:
	b2 = 1
	goto a1
a2:
	b3 = 16
	goto a3
G:
	if a0 != 0 {
		goto a6
	}
	b5 = 0
a7:
	Z = b5
	aa = (a1 + 1) & 65535
	goto H
a6:
	b5 = 4224
	goto a7
I:
	m.StepsLeft = b - 1
	ek = Fn12064(m, c, Z, aa)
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
	Fn11936(m, c)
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
	er = Fn12014(m, c, ai)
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
	Fn11936(m, c)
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
	ey = Fn12012(m, c, aq)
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
	Fn11936(m, c)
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
	eF = Fn12013(m, c, ay)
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
	cb = *(*int32)(unsafe.Add(a, uint32(c+200)))
	cc = c + 172
	eJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	eK = *(*int32)(unsafe.Add(a, uint32(c+204)))
	az = eK - cb
	aA = cc
	aB = c + 4
	aC = cb - eJ
	aD = c + 276
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn11631(m, aB, aD, aC, az, 0)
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
	cd = aF
	ce = aF
a9:
	eZ = m.G1
	if eZ == 2 {
		goto ba
	}
	cf = aF
bb:
	e6 = m.G1
	if e6 == 0 {
		goto bc
	}
	aH = aG
	bj = cd
	aI = ce
bd:
	fa = m.G1
	ci = 0
	if base.B2i32(fa == ci)|base.B2i32(cf == ci) != 0 {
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
	cd = eY
	ce = eX
	goto a9
bh:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bk
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aH
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bj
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
	cf = e5
	goto bb
bc:
	e7 = m.G0
	H = e7 - 16
	m.G0 = H
	cg = aG + 28
	e8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aE
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	fI = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = fI
	aH = e9
	bj = ch
	aI = H
	goto bd
be:
	bk = 0
	m.StepsLeft = b - 1
	fb = Fn11726(m, aH, bj, bk, aI, bk)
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
func Fn12695(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dV, l, F, G, H, dW, B, n, ag, aT, aa, dX, j, bF, aK, y int32
	var g, dY, I, aU, dZ, d0, ah, bG, bH, bI, bJ, bK, J, ai, aV, aj int32
	var bL, bM, bN, bO, r, bP, bQ, d1, d2, d3, d4, aW, aX, c, o, ak int32
	var d5, d6, d7, bR, d8, bS, bT, d9, ea, aL, al, K, aY, eb, ec, am int32
	var bU, bV, bW, bX, bY, L, an, aZ, ao, bZ, b0, s, b1, b2, ed, ee int32
	var ef, eg, a0, a1, C, a2, b3, b4, b5, eh, a3, b6, b7, ab, a4, b8 int32
	var b9, ca, ei, a5, N, ej, cb, cc, cd, ek, el, ce, cf, cg, ch, em int32
	var en, ap, aM, ci, cj, a6, eo, ck, cl, ep, cm, cn, co, aN, aq, ar int32
	var O, a7, eq, er, as, cp, cq, cr, cs, ct, P, at, a8, au, cu, cv int32
	var t, cw, cx, es, et, eu, ev, a9, ba, cy, cz, ew, bb, ac, cA, ex int32
	var k, cB, aO, z, h, ey, Q, bc, ez, eA, av, cC, cD, cE, cF, cG int32
	var R, aw, bd, ax, cH, cI, cJ, cK, u, cL, cM, eB, eC, eD, eE, be int32
	var bf, d, p, ay, eF, eG, eH, cN, eI, cO, cP, eJ, eK, aP, az, S int32
	var bg, eL, eM, aA, cQ, cR, cS, cT, cU, T, aB, bh, aC, cV, cW, v int32
	var cX, cY, eN, eO, eP, eQ, bi, bj, D, bk, cZ, c0, c1, eR, bl, c2 int32
	var c3, ad, bm, c4, c5, c6, eS, bn, U, eT, c7, c8, c9, bo, da, db int32
	var dc, bp, aQ, bq, br, i, aR, f, eU, A, eV, V, bs, eW, eX, aD int32
	var dd, de, df, dg, dh, W, aE, bt, aF, di, dj, dk, dl, w, dm, dn int32
	var eY, eZ, e0, e1, bu, bv, q, e, ae, e2, e3, e4, do, e5, dp, dq int32
	var e6, e7, aS, aG, X, bw, e8, e9, aH, dr, ds, dt, du, dv, Y, aI int32
	var bx, aJ, dw, dx, x, dy, dz, fa, fb, fc, fd, by, bz, E, bA, dA int32
	var dB, dC, fe, bB, dD, dE, af, bC, dF, dG, dH, ff, bD, Z, fg, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, fh, fi, dT, dU, bE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dZ, d2, d6, d9, eb, ee, eq, et, ez, eC, eG, eJ, eL, eO, eW, eZ
	_, _, _, _, _ = e3, e6, e8, fb, fh
	if l0 == 0 {
		goto D
	}
	if 4294967232 <= uint32(l1) {
		goto E
	}
	if uint32(l1) < 11 {
		goto F
	}
	l = (l1 + 19) & -16
G:
	F = l0 - 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = G & -8
	if G&3 == 0 {
		goto H
	}
	B = l0 - 8
	n = B + H
	if uint32(l) <= uint32(H) {
		goto I
	}
	ek = *(*int32)(unsafe.Add(a, _consts[83]))
	if ek == n {
		goto J
	}
	em = *(*int32)(unsafe.Add(a, _consts[84]))
	if em == n {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aN&2 != 0 {
		goto d
	}
	aq = aN&-8 + H
	if uint32(aq) < uint32(l) {
		goto d
	}
	ar = aq - l
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(aN) <= 255 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if O != n {
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cq != 0 {
		goto N
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cr == 0 {
		goto O
	}
	cs = cr
	ct = n + 16
P:
	at = cs
	au = ct
	P = at
	a8 = au
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cu != 0 {
		at = cu
		au = P + 20
		P = at
		a8 = au
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cv != 0 {
		at = cv
		au = P + 16
		P = at
		a8 = au
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	t = P
w:
	if as == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cx = cw << 2
	es = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[85])))
	if es == n {
		goto Q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if n == ev {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = t
S:
	if t == 0 {
		goto k
	}
T:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = as
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a9 != 0 {
		goto U
	}
V:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ba == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = t
k:
	if uint32(ar) <= 15 {
		goto W
	}
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&bb | 2
	ac = l + B
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ar | 3
	cA = B + aq
	ex = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = ex | bb
	k = ac + ar
	cB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cB&bb != 0 {
		d = ac
		p = ar
		goto a
	}
	if cB&2 == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = aO + ar
	h = ac - aO
	ey = *(*int32)(unsafe.Add(a, _consts[84]))
	if h != ey {
		goto X
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cK = 3
	if cJ&cK != cK {
		d = h
		p = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cJ & -2
	*(*int32)(unsafe.Add(a, _consts[86])) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z | 1
e:
	m.StepsLeft = b
	return l0
D:
	m.StepsLeft = b - 1
	dV = Fn12690(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return dV
E:
	*(*int32)(unsafe.Add(a, _consts[70])) = 48
	m.StepsLeft = b
	return 0
F:
	l = 16
	goto G
n:
	m.StepsLeft = b
	return bE
d:
	m.StepsLeft = b - 1
	bo = Fn12690(m, l1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto Y
	}
	da = *(*int32)(unsafe.Add(a, uint32(F)))
	if da&3 != 0 {
		goto Z
	}
	db = -8
aa:
	dc = db + da&-8
	if uint32(dc) < uint32(l1) {
		goto ab
	}
	bp = l1
ac:
	if bp != 0 {
		goto ad
	}
ae:
	if l0 == 0 {
		goto f
	}
	aQ = l0 - 8
	bq = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	br = bq & -8
	i = aQ + br
	if bq&1 != 0 {
		q = br
		e = aQ
		goto b
	}
	if bq&2 == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aQ - aR
	eU = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(f) < uint32(eU) {
		goto f
	}
	A = br + aR
	eV = *(*int32)(unsafe.Add(a, _consts[84]))
	if eV != f {
		goto af
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = 3
	if dk&dl != dl {
		q = A
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dk & -2
	*(*int32)(unsafe.Add(a, _consts[86])) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | 1
l:
	bE = bo
	goto n
H:
	if uint32(l) < 256 {
		goto d
	}
	if uint32(H) <= uint32(l) {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(H-l) <= uint32(dW<<1) {
		bE = l0
		goto n
	}
	goto d
I:
	ag = H - l
	if uint32(ag) < 16 {
		bE = l0
		goto n
	}
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&aT | 2
	aa = l + B
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ag | 3
	dX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dX | aT
	j = aa + ag
	bF = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bF&aT != 0 {
		c = aa
		o = ag
		goto c
	}
	if bF&2 == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = aK + ag
	g = aa - aK
	dY = *(*int32)(unsafe.Add(a, _consts[84]))
	if g != dY {
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = 3
	if bN&bO != bO {
		c = g
		o = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bN & -2
	*(*int32)(unsafe.Add(a, _consts[86])) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | 1
g:
	m.StepsLeft = b
	return l0
o:
	goto g
c:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak&2 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak & -2
	*(*int32)(unsafe.Add(a, uint32(c+o))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o | 1
	C = o
ai:
	if uint32(C) <= 255 {
		goto aj
	}
	if uint32(C) <= 16777215 {
		goto ak
	}
	ab = 31
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	a4 = ab << 2
	b8 = *(*int32)(unsafe.Add(a, _consts[89]))
	b9 = int32(1) << (uint(ab) % 32)
	if b8&b9 == 0 {
		goto am
	}
	if ab != 31 {
		goto an
	}
	ca = 0
ao:
	ei = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	a5 = C << (uint(ca) % 32)
	N = ei
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ej&-8 == C {
		goto aq
	}
	cb = N + int32(uint32(a5)>>29)&4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if cc != 0 {
		a5 = a5 << 1
		N = cc
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cb+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto g
p:
	if ah == 0 {
		c = g
		o = y
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = bP << 2
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[85])))
	if d1 == g {
		goto ar
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if g == d4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = r
at:
	if r == 0 {
		c = g
		o = y
		goto c
	}
au:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ah
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aW != 0 {
		goto av
	}
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aX == 0 {
		c = g
		o = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = r
	c = g
	o = y
	goto c
ax:
	r = 0
	goto p
ay:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = I
	c = g
	o = y
	goto c
ag:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aK) <= 255 {
		goto az
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if g != I {
		goto aA
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bH != 0 {
		goto aB
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bI == 0 {
		goto ax
	}
	bJ = bI
	bK = g + 16
aC:
	ai = bJ
	aj = bK
	J = ai
	aV = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if bL != 0 {
		ai = bL
		aj = J + 20
		J = ai
		aV = aj
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bM != 0 {
		ai = bM
		aj = J + 16
		J = ai
		aV = aj
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	r = J
	goto p
az:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I != aU {
		goto ay
	}
	dZ = 28747688
	d0 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = d0 & base.I32_rotl(int32(-2), int32(uint32(aK)>>3))
	c = g
	o = y
	goto c
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bG
	r = I
	goto p
aB:
	bJ = bH
	bK = g + 20
	goto aC
ar:
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[85]))) = r
	if r != 0 {
		goto au
	}
	d2 = 28747692
	d3 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = d3 & base.I32_rotl(int32(-2), bP)
	c = g
	o = y
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = r
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = r
	goto aw
h:
	*(*int32)(unsafe.Add(a, uint32(c+al))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al | 1
	if c != bT {
		C = al
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = al
	goto g
q:
	if am == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b2 = b1 << 2
	ed = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[85])))
	if ed == j {
		goto aD
	}
	eg = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if j == eg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = s
aF:
	if s == 0 {
		goto h
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if a0 != 0 {
		goto aH
	}
aI:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if a1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = s
	goto h
aJ:
	s = 0
	goto q
ah:
	d5 = *(*int32)(unsafe.Add(a, _consts[83]))
	if d5 == j {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, _consts[84]))
	if bT == j {
		goto aL
	}
	al = ak&-8 + o
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ak) <= 255 {
		goto aM
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if K != j {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bV != 0 {
		goto aO
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bW == 0 {
		goto aJ
	}
	bX = bW
	bY = j + 16
aP:
	an = bX
	ao = bY
	L = an
	aZ = ao
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bZ != 0 {
		an = bZ
		ao = L + 20
		L = an
		aZ = ao
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b0 != 0 {
		an = b0
		ao = L + 16
		L = an
		aZ = ao
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	s = L
	goto q
aK:
	*(*int32)(unsafe.Add(a, _consts[83])) = c
	d6 = 28747700
	d7 = *(*int32)(unsafe.Add(a, _consts[91]))
	bR = d7 + o
	*(*int32)(unsafe.Add(a, _consts[91])) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 1
	d8 = *(*int32)(unsafe.Add(a, _consts[84]))
	if c != d8 {
		goto o
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bS
	*(*int32)(unsafe.Add(a, _consts[84])) = bS
	goto g
aL:
	*(*int32)(unsafe.Add(a, _consts[84])) = c
	d9 = 28747696
	ea = *(*int32)(unsafe.Add(a, _consts[86]))
	aL = ea + o
	*(*int32)(unsafe.Add(a, _consts[86])) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL | 1
	*(*int32)(unsafe.Add(a, uint32(c+aL))) = aL
	goto g
aM:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aY != K {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = aY
		*(*int32)(unsafe.Add(a, uint32(aY)+12)) = K
		goto h
	}
	eb = 28747688
	ec = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ec & base.I32_rotl(int32(-2), int32(uint32(ak)>>3))
	goto h
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bU
	s = K
	goto q
aO:
	bX = bV
	bY = j + 20
	goto aP
aD:
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[85]))) = s
	if s != 0 {
		goto aG
	}
	ee = 28747692
	ef = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ef & base.I32_rotl(int32(-2), b1)
	goto h
aE:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = s
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = s
	goto aI
aj:
	a2 = C & 248
	b3 = a2 + 28747728
	b4 = *(*int32)(unsafe.Add(a, _consts[90]))
	b5 = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if b4&b5 == 0 {
		goto aQ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92])))
	a3 = eh
aR:
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	goto g
aQ:
	*(*int32)(unsafe.Add(a, _consts[90])) = int32(int64(b5) | int64(b4))
	a3 = b3
	goto aR
ak:
	b6 = base.I32_clz(int32(uint32(C) >> 8))
	b7 = 1
	ab = int32(uint32(C)>>(uint(38-b6)%32))&b7 | b6<<(uint(b7)%32) ^ 62
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85]))) = c
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(b9) | int64(b8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4 + 28747992
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto g
an:
	ca = 25 - int32(uint32(ab)>>1)
	goto ao
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	goto o
J:
	el = *(*int32)(unsafe.Add(a, _consts[91]))
	ce = el + H
	if uint32(ce) <= uint32(l) {
		goto d
	}
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&cf | 2
	cg = l + B
	*(*int32)(unsafe.Add(a, _consts[83])) = cg
	ch = ce - l
	*(*int32)(unsafe.Add(a, _consts[91])) = ch
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ch | cf
	m.StepsLeft = b
	return l0
K:
	en = *(*int32)(unsafe.Add(a, _consts[86]))
	ap = en + H
	if uint32(ap) < uint32(l) {
		goto d
	}
	aM = ap - l
	if 16 <= uint32(aM) {
		goto aS
	}
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G&ck | ap | 2
	cl = ap + B
	ep = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ep | ck
	cm = 0
	cn = cm
	co = cm
aT:
	*(*int32)(unsafe.Add(a, _consts[84])) = co
	*(*int32)(unsafe.Add(a, _consts[86])) = cn
	m.StepsLeft = b
	return l0
aS:
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&ci | 2
	cj = l + B
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aM | ci
	a6 = ap + B
	*(*int32)(unsafe.Add(a, uint32(a6))) = aM
	eo = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eo & -2
	cn = aM
	co = cj
	goto aT
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a7 != O {
		*(*int32)(unsafe.Add(a, uint32(O)+8)) = a7
		*(*int32)(unsafe.Add(a, uint32(a7)+12)) = O
		goto k
	}
	eq = 28747688
	er = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = er & base.I32_rotl(int32(-2), int32(uint32(aN)>>3))
	goto k
M:
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cp
	t = O
	goto w
O:
	t = 0
	goto w
N:
	cs = cq
	ct = n + 20
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[85]))) = t
	if t != 0 {
		goto T
	}
	et = 28747692
	eu = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = eu & base.I32_rotl(int32(-2), cw)
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = t
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = t
	goto V
W:
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G&cy | aq | 2
	cz = B + aq
	ew = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = ew | cy
	m.StepsLeft = b
	return l0
m:
	goto e
a:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ay&2 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay & -2
	*(*int32)(unsafe.Add(a, uint32(d+p))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 1
	D = p
aV:
	if uint32(D) <= 255 {
		goto aW
	}
	if uint32(D) <= 16777215 {
		goto aX
	}
	ad = 31
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bm = ad << 2
	c4 = *(*int32)(unsafe.Add(a, _consts[89]))
	c5 = int32(1) << (uint(ad) % 32)
	if c4&c5 == 0 {
		goto aZ
	}
	if ad != 31 {
		goto a0
	}
	c6 = 0
a1:
	eS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85])))
	bn = D << (uint(c6) % 32)
	U = eS
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if eT&-8 == D {
		goto a3
	}
	c7 = U + int32(uint32(bn)>>29)&4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	if c8 != 0 {
		bn = bn << 1
		U = c8
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c7+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto e
r:
	if av == 0 {
		d = h
		p = z
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cM = cL << 2
	eB = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[85])))
	if eB == h {
		goto a4
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if h == eE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = u
a6:
	if u == 0 {
		d = h
		p = z
		goto a
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = av
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if be != 0 {
		goto a8
	}
a9:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bf == 0 {
		d = h
		p = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = u
	d = h
	p = z
	goto a
ba:
	u = 0
	goto r
bb:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = Q
	d = h
	p = z
	goto a
X:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aO) <= 255 {
		goto bc
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if h != Q {
		goto bd
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cD != 0 {
		goto be
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cE == 0 {
		goto ba
	}
	cF = cE
	cG = h + 16
bf:
	aw = cF
	ax = cG
	R = aw
	bd = ax
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if cH != 0 {
		aw = cH
		ax = R + 20
		R = aw
		bd = ax
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cI != 0 {
		aw = cI
		ax = R + 16
		R = aw
		bd = ax
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	u = R
	goto r
bc:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Q != bc {
		goto bb
	}
	ez = 28747688
	eA = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = eA & base.I32_rotl(int32(-2), int32(uint32(aO)>>3))
	d = h
	p = z
	goto a
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cC
	u = Q
	goto r
be:
	cF = cD
	cG = h + 20
	goto bf
a4:
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[85]))) = u
	if u != 0 {
		goto a7
	}
	eC = 28747692
	eD = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = eD & base.I32_rotl(int32(-2), cL)
	d = h
	p = z
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = u
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = u
	goto a9
i:
	*(*int32)(unsafe.Add(a, uint32(d+az))) = az
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az | 1
	if d != cP {
		D = az
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = az
	goto e
s:
	if aA == 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cY = cX << 2
	eN = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[85])))
	if eN == k {
		goto bg
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if k == eQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = v
bi:
	if v == 0 {
		goto i
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aA
	bi = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bi != 0 {
		goto bk
	}
bl:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bj == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = v
	goto i
bm:
	v = 0
	goto s
aU:
	eF = *(*int32)(unsafe.Add(a, _consts[83]))
	if eF == k {
		goto bn
	}
	cP = *(*int32)(unsafe.Add(a, _consts[84]))
	if cP == k {
		goto bo
	}
	az = ay&-8 + p
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(ay) <= 255 {
		goto bp
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if S != k {
		goto bq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cR != 0 {
		goto br
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cS == 0 {
		goto bm
	}
	cT = cS
	cU = k + 16
bs:
	aB = cT
	aC = cU
	T = aB
	bh = aC
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cV != 0 {
		aB = cV
		aC = T + 20
		T = aB
		bh = aC
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cW != 0 {
		aB = cW
		aC = T + 16
		T = aB
		bh = aC
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	v = T
	goto s
bn:
	*(*int32)(unsafe.Add(a, _consts[83])) = d
	eG = 28747700
	eH = *(*int32)(unsafe.Add(a, _consts[91]))
	cN = eH + p
	*(*int32)(unsafe.Add(a, _consts[91])) = cN
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cN | 1
	eI = *(*int32)(unsafe.Add(a, _consts[84]))
	if d != eI {
		goto m
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = cO
	*(*int32)(unsafe.Add(a, _consts[84])) = cO
	goto e
bo:
	*(*int32)(unsafe.Add(a, _consts[84])) = d
	eJ = 28747696
	eK = *(*int32)(unsafe.Add(a, _consts[86]))
	aP = eK + p
	*(*int32)(unsafe.Add(a, _consts[86])) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP | 1
	*(*int32)(unsafe.Add(a, uint32(d+aP))) = aP
	goto e
bp:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bg != S {
		*(*int32)(unsafe.Add(a, uint32(S)+8)) = bg
		*(*int32)(unsafe.Add(a, uint32(bg)+12)) = S
		goto i
	}
	eL = 28747688
	eM = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = eM & base.I32_rotl(int32(-2), int32(uint32(ay)>>3))
	goto i
bq:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cQ
	v = S
	goto s
br:
	cT = cR
	cU = k + 20
	goto bs
bg:
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[85]))) = v
	if v != 0 {
		goto bj
	}
	eO = 28747692
	eP = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = eP & base.I32_rotl(int32(-2), cX)
	goto i
bh:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = v
	goto bi
bk:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = v
	goto bl
aW:
	bk = D & 248
	cZ = bk + 28747728
	c0 = *(*int32)(unsafe.Add(a, _consts[90]))
	c1 = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if c0&c1 == 0 {
		goto bt
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[92])))
	bl = eR
bu:
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[92]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	goto e
bt:
	*(*int32)(unsafe.Add(a, _consts[90])) = int32(int64(c1) | int64(c0))
	bl = cZ
	goto bu
aX:
	c2 = base.I32_clz(int32(uint32(D) >> 8))
	c3 = 1
	ad = int32(uint32(D)>>(uint(38-c2)%32))&c3 | c2<<(uint(c3)%32) ^ 62
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85]))) = d
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(c5) | int64(c4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bm + 28747992
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto e
a0:
	c6 = 25 - int32(uint32(ad)>>1)
	goto a1
a3:
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c9
	goto m
Y:
	m.StepsLeft = b
	return 0
Z:
	db = -4
	goto aa
ab:
	bp = dc
	goto ac
ad:
	base.MemoryCopy(m, bo, l0, bp)
	goto ae
f:
	goto l
b:
	if uint32(i) <= uint32(e) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ae&1 == 0 {
		goto f
	}
	if ae&2 == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ae & -2
	*(*int32)(unsafe.Add(a, uint32(q+e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q | 1
	E = q
bw:
	if uint32(E) <= 255 {
		goto bx
	}
	if uint32(E) <= 16777215 {
		goto by
	}
	af = 31
bz:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bC = af << 2
	dF = *(*int32)(unsafe.Add(a, _consts[89]))
	dG = int32(1) << (uint(af) % 32)
	if dF&dG == 0 {
		goto bA
	}
	if af != 31 {
		goto bB
	}
	dH = 0
bC:
	ff = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[85])))
	bD = E << (uint(dH) % 32)
	Z = ff
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if fg&-8 == E {
		goto bE
	}
	dI = Z + int32(uint32(bD)>>29)&4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	if dJ != 0 {
		bD = bD << 1
		Z = dJ
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dI+16))) = e
	dK = 24
	dL = Z
	dM = 8
bF:
	dO = dM
	dP = dK
	dQ = e
	dR = dL
	dS = e
bG:
	*(*int32)(unsafe.Add(a, uint32(dP+e))) = dR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(dO+e))) = dS
	fh = 28747720
	fi = *(*int32)(unsafe.Add(a, _consts[93]))
	dT = fi - 1
	if dT != 0 {
		goto bH
	}
	dU = -1
bI:
	*(*int32)(unsafe.Add(a, _consts[93])) = dU
	goto f
t:
	if aD == 0 {
		q = A
		e = f
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dn = dm << 2
	eY = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[85])))
	if eY == f {
		goto bJ
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if f == e1 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = w
bL:
	if w == 0 {
		q = A
		e = f
		goto b
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aD
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bu != 0 {
		goto bN
	}
bO:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bv == 0 {
		q = A
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = w
	q = A
	e = f
	goto b
bP:
	w = 0
	goto t
bQ:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = V
	q = A
	e = f
	goto b
af:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aR) <= 255 {
		goto bR
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if V != f {
		goto bS
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if de != 0 {
		goto bT
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if df == 0 {
		goto bP
	}
	dg = df
	dh = f + 16
bU:
	aE = dg
	aF = dh
	W = aE
	bt = aF
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if di != 0 {
		aE = di
		aF = W + 20
		W = aE
		bt = aF
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if dj != 0 {
		aE = dj
		aF = W + 16
		W = aE
		bt = aF
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	w = W
	goto t
bR:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if V != bs {
		goto bQ
	}
	eW = 28747688
	eX = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = eX & base.I32_rotl(int32(-2), int32(uint32(aR)>>3))
	q = A
	e = f
	goto b
bS:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dd
	w = V
	goto t
bT:
	dg = de
	dh = f + 20
	goto bU
bJ:
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[85]))) = w
	if w != 0 {
		goto bM
	}
	eZ = 28747692
	e0 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = e0 & base.I32_rotl(int32(-2), dm)
	q = A
	e = f
	goto b
bK:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = w
	goto bL
bN:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = w
	goto bO
j:
	*(*int32)(unsafe.Add(a, uint32(aG+e))) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG | 1
	if e != dq {
		E = aG
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = aG
	goto l
u:
	if aH == 0 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dz = dy << 2
	fa = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[85])))
	if fa == i {
		goto bV
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if i == fd {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = x
bX:
	if x == 0 {
		goto j
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aH
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if by != 0 {
		goto bZ
	}
b0:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bz == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = x
	goto j
b1:
	x = 0
	goto u
bv:
	e2 = *(*int32)(unsafe.Add(a, _consts[83]))
	if e2 == i {
		goto b2
	}
	dq = *(*int32)(unsafe.Add(a, _consts[84]))
	if dq == i {
		goto b3
	}
	aG = ae&-8 + q
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(ae) <= 255 {
		goto b4
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if X != i {
		goto b5
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ds != 0 {
		goto b6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dt == 0 {
		goto b1
	}
	du = dt
	dv = i + 16
b7:
	aI = du
	aJ = dv
	Y = aI
	bx = aJ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if dw != 0 {
		aI = dw
		aJ = Y + 20
		Y = aI
		bx = aJ
		goto C
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if dx != 0 {
		aI = dx
		aJ = Y + 16
		Y = aI
		bx = aJ
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	x = Y
	goto u
b2:
	*(*int32)(unsafe.Add(a, _consts[83])) = e
	e3 = 28747700
	e4 = *(*int32)(unsafe.Add(a, _consts[91]))
	do = e4 + q
	*(*int32)(unsafe.Add(a, _consts[91])) = do
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = do | 1
	e5 = *(*int32)(unsafe.Add(a, _consts[84]))
	if e != e5 {
		goto f
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = dp
	*(*int32)(unsafe.Add(a, _consts[84])) = dp
	goto l
b3:
	*(*int32)(unsafe.Add(a, _consts[84])) = e
	e6 = 28747696
	e7 = *(*int32)(unsafe.Add(a, _consts[86]))
	aS = e7 + q
	*(*int32)(unsafe.Add(a, _consts[86])) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS | 1
	*(*int32)(unsafe.Add(a, uint32(aS+e))) = aS
	goto l
b4:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bw != X {
		*(*int32)(unsafe.Add(a, uint32(X)+8)) = bw
		*(*int32)(unsafe.Add(a, uint32(bw)+12)) = X
		goto j
	}
	e8 = 28747688
	e9 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = e9 & base.I32_rotl(int32(-2), int32(uint32(ae)>>3))
	goto j
b5:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dr
	x = X
	goto u
b6:
	du = ds
	dv = i + 20
	goto b7
bV:
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[85]))) = x
	if x != 0 {
		goto bY
	}
	fb = 28747692
	fc = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = fc & base.I32_rotl(int32(-2), dy)
	goto j
bW:
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = x
	goto bX
bZ:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = x
	goto b0
bx:
	bA = E & 248
	dA = bA + 28747728
	dB = *(*int32)(unsafe.Add(a, _consts[90]))
	dC = int32(1) << (uint(int32(uint32(E)>>3)) % 32)
	if dB&dC == 0 {
		goto b8
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[92])))
	bB = fe
b9:
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[92]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bB
	goto l
b8:
	*(*int32)(unsafe.Add(a, _consts[90])) = int32(int64(dC) | int64(dB))
	bB = dA
	goto b9
by:
	dD = base.I32_clz(int32(uint32(E) >> 8))
	dE = 1
	af = int32(uint32(E)>>(uint(38-dD)%32))&dE | dD<<(uint(dE)%32) ^ 62
	goto bz
bE:
	dN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = e
	dO = 24
	dP = 8
	dQ = Z
	dR = dN
	dS = 0
	goto bG
bA:
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[85]))) = e
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(dF) | int64(dG))
	dK = 24
	dL = bC + 28747992
	dM = 8
	goto bF
bB:
	dH = 25 - int32(uint32(af)>>1)
	goto bC
bH:
	dU = dT
	goto bI
}
func Fn12696(m *base.Module, l0 int32, l1 int32) {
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
	ax = *(*int32)(unsafe.Add(a, _consts[84]))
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
	*(*int32)(unsafe.Add(a, _consts[86])) = i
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
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
	as = int32(1) << (uint(q) % 32)
	if ar&as == 0 {
		goto n
	}
	if q != 31 {
		goto o
	}
	at = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[85])))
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
	ay = 28747688
	az = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = az & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[85]))) = g
	if g != 0 {
		goto v
	}
	aB = 28747692
	aC = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aC & base.I32_rotl(int32(-2), Y)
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
	*(*int32)(unsafe.Add(a, _consts[86])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = ak << 2
	aM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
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
	aE = *(*int32)(unsafe.Add(a, _consts[83]))
	if aE == d {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, _consts[84]))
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
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	aF = 28747700
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	aa = aG + f
	*(*int32)(unsafe.Add(a, _consts[91])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa | 1
	aH = *(*int32)(unsafe.Add(a, _consts[84]))
	if b != aH {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = ab
	*(*int32)(unsafe.Add(a, _consts[84])) = ab
	m.StepsLeft = e
	return
M:
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	aI = 28747696
	aJ = *(*int32)(unsafe.Add(a, _consts[86]))
	A = aJ + f
	*(*int32)(unsafe.Add(a, _consts[86])) = A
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
	aK = 28747688
	aL = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aL & base.I32_rotl(int32(-2), int32(uint32(u)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85]))) = h
	if h != 0 {
		goto H
	}
	aN = 28747692
	aO = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aO & base.I32_rotl(int32(-2), ak)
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
	am = J + 28747728
	an = *(*int32)(unsafe.Add(a, _consts[90]))
	ao = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if an&ao == 0 {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	K = aQ
S:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	m.StepsLeft = e
	return
R:
	*(*int32)(unsafe.Add(a, _consts[90])) = int32(int64(ao) | int64(an))
	K = am
	goto S
l:
	ap = base.I32_clz(int32(uint32(j) >> 8))
	aq = 1
	q = int32(uint32(j)>>(uint(38-ap)%32))&aq | ap<<(uint(aq)%32) ^ 62
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85]))) = b
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(as) | int64(ar))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 28747992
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
