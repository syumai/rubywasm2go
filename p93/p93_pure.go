package p93

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p83"
	"math"
	"unsafe"
)

func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dh = Fn7644(m, c, aQ)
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
	dn = Fn7644(m, l, aT)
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
	ds = Fn7644(m, f, aW)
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
	dx = Fn7453(m, l)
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
	dC = Fn7453(m, f)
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
	Fn5144(m, h, 25187822)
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
	gk = Fn4279(m, h)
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
	gl = Fn7691(m, h)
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
	Fn5144(m, h, 25187822)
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
	ec = Fn7668(m, h, ci, 25187822, 3505)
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
	at = 25289363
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
	eL = Fn11024(m)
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
	eP = Fn11146(m, a3)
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
	eU = Fn5090(m, 0, a4, a5, at, S)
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
	e0 = Fn11001(m, br, bs, cs, bt)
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
	fi = Fn10882(m, c, 60, ct, j)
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
	bB = 28480424
bC:
	gn = *(*float64)(unsafe.Add(a, uint32(bB)))
	a9 = bB
	aw = f
	u = gn
	goto f
bB:
	bB = 28480416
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
	Fn490(m, c, float64(-1), N, ax)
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
	fv = Fn491(m, c, s, n, G, V, X, Y, W, Z, aa)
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
	fR = Fn10848(m, be, bN, bO)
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
	Fn5256(m, bQ)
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
func Fn594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, gP, gQ, gR, gS, gT, C, gU, gV, gW, gX, gY, gZ, g0, g1, v int32
	var D, ec, G, cU, W, ed, bs, g2, g3, g4, g5, g6, g7, g8, c, g9 int32
	var ee, ef, aO, X, ha, eg, cV, hb, hc, hd, he, hf, bt, hg, hh, hi int32
	var hj, w, o, eh, ei, hk, hl, hm, hn, ho, hp, hq, cW, hr, ej, Y int32
	var H, hs, ht, cX, cY, Z, hu, ek, el, cZ, em, hv, c0, hw, c1, c2 int32
	var hx, hy, bu, bv, c3, bw, hz, en, hA, hB, eo, aa, ab, I, ac, hC int32
	var ep, eq, er, es, hD, hE, c4, hF, et, hG, hH, eu, ev, ew, ex, ey int32
	var hI, hJ, hK, hL, hM, hN, bx, hO, hP, hQ, ez, hR, x, hS, eA, c5 int32
	var hT, hU, hV, hW, hX, by, hY, hZ, h0, h1, y, p, eB, eC, h2, h3 int32
	var h4, h5, h6, h7, h8, c6, h9, eD, ad, J, ia, ib, c7, c8, ae, ic int32
	var eE, eF, c9, eG, id, da, ie, db, dc, ig, ih, bz, bA, dd, bB, ii int32
	var eH, ij, ik, eI, af, ag, K, ah, il, eJ, eK, eL, eM, im, in, de int32
	var io, eN, ip, iq, eO, eP, eQ, eR, eS, ir, is, it, iu, iv, iw, bC int32
	var ix, iy, iz, eT, eU, iA, d, iB, df, iC, iD, iE, iF, iG, bD, iH int32
	var iI, iJ, iK, z, q, eV, eW, iL, iM, iN, iO, iP, iQ, iR, dg, iS int32
	var eX, ai, L, iT, iU, dh, di, aj, iV, eY, eZ, dj, e0, iW, dk, iX int32
	var dl, dm, iY, iZ, bE, bF, dn, bG, i0, e1, i1, i2, e2, ak, al, N int32
	var am, i3, e3, e4, e5, e6, i4, i5, do, i6, e7, i7, i8, e8, e9, fa int32
	var fb, fc, i9, ja, jb, jc, jd, je, bH, jf, jg, jh, fd, ji, t, jj int32
	var dp, jk, jl, jm, jn, jo, bI, jp, jq, jr, js, A, r, fe, ff, jt int32
	var ju, jv, jw, jx, jy, jz, dq, jA, fg, an, O, jB, jC, dr, ds, ao int32
	var jD, fh, fi, dt, fj, jE, du, jF, dv, dw, jG, jH, bJ, bK, dx, bL int32
	var jI, fk, jJ, jK, fl, ap, aq, P, ar, jL, fm, fn, fo, fp, jM, jN int32
	var dy, jO, fq, jP, jQ, fr, fs, ft, fu, fv, jR, jS, jT, jU, jV, jW int32
	var bM, jX, jY, jZ, fw, j0, n, j1, dz, j2, j3, j4, j5, j6, bN, j7 int32
	var j8, j9, ka, B, s, fx, fy, kb, kc, kd, ke, kf, kg, kh, dA, ki int32
	var fz, as, Q, kj, kk, dB, dC, at, kl, fA, fB, dD, fC, km, dE, kn int32
	var dF, dG, ko, kp, bO, bP, dH, bQ, kq, fD, kr, ks, fE, au, av, R int32
	var aw, kt, fF, fG, fH, fI, ku, kv, dI, kw, fJ, kx, ky, fK, fL, fM int32
	var fN, fO, kz, kA, kB, kC, kD, kE, bR, kF, kG, kH, fP, kI, l, kJ int32
	var kK, aP, kL, fQ, kM, kN, kO, dJ, kP, dK, kQ, kR, aQ, kS, aR, kT int32
	var kU, kV, kW, kX, ax, kY, kZ, k0, k1, k2, k3, dL, ay, bS, fR, bT int32
	var bU, k4, k5, k6, k7, k8, k9, la, aS, lb, lc, bV, bW, S, ld, fS int32
	var le, lf, fT, lg, lh, bX, li, fU, lj, lk, dM, fV, ll, lm, fW, fX int32
	var ln, bY, bZ, b0, lo, lp, lq, aT, lr, dN, ls, lt, b1, lu, lv, lw int32
	var b2, lx, fY, b3, b4, b5, b6, b7, ly, lz, lA, lB, lC, lD, az, lE int32
	var lF, lG, fZ, lH, aA, lI, lJ, lK, f0, lL, lM, aU, lN, f1, lO, lP int32
	var lQ, dO, lR, dP, lS, lT, aV, lU, aW, lV, lW, lX, lY, lZ, aB, l2 int32
	var l3, l4, l5, l6, l7, dQ, aC, b8, f2, b9, ca, l8, l9, ma, mb, mc int32
	var md, me, aX, mf, mg, cb, cc, T, mh, f3, mi, mj, f4, mk, ml, cd int32
	var mm, f5, mn, mo, dR, f6, mp, mq, f7, f8, mr, ce, cf, cg, ms, mt int32
	var mu, aY, mv, dS, mw, mx, ch, my, mz, mA, ci, mB, f9, cj, ck, cl int32
	var cm, cn, mC, mD, mE, mF, mG, mH, aD, mI, mJ, mK, ga, mL, u, mM int32
	var mN, mO, gb, mP, co, mQ, mR, aZ, mS, gc, mT, mU, mV, dT, mW, dU int32
	var mX, mY, a0, mZ, a1, m0, m1, m2, m3, m4, aE, m5, m6, m7, m8, m9 int32
	var na, dV, aF, cp, gd, cq, cr, nb, nc, nd, ne, nf, ng, nh, a2, ni int32
	var nj, cs, ct, U, nk, ge, nl, nm, gf, nn, no, cu, np, gg, nq, nr int32
	var dW, gh, ns, nt, gi, gj, nu, cv, cw, cx, nv, nw, nx, a3, ny, dX int32
	var nz, nA, cy, nB, nC, nD, cz, nE, gk, cA, cB, cC, cD, cE, nF, nG int32
	var nH, nI, nJ, nK, aG, nL, nM, nN, gl, nO, cF, nP, nQ, nR, gm, gn int32
	var a4, nS, cG, nT, nU, a5, nV, gp, nW, nX, nY, dY, nZ, dZ, n0, n1 int32
	var a6, n2, a7, n3, n4, n5, n6, n7, a8, n8, n9, oa, ob, oc, aH, d0 int32
	var gq, d1, d2, od, oe, of, og, oh, oi, oj, aI, ok, ol, gr, a9, om int32
	var gs, gt, on, oo, aJ, op, oq, ba, or, gu, os, ot, gv, ou, d3, ov int32
	var bb, ow, gw, bc, gx, ox, gy, oy, oz, oA, gz, cH, oB, oC, gA, oD int32
	var oE, cI, oF, oG, oH, gB, oI, bd, be, bf, bg, oJ, oK, oL, oM, oN int32
	var oO, bh, oP, oQ, oR, gC, oS, cJ, oT, oU, oV, gD, gE, bi, oW, d4 int32
	var oX, oY, bj, oZ, gF, o0, o1, o2, d5, o3, d6, o4, o5, cK, o6, o7 int32
	var o8, gG, o9, pa, bk, pb, gH, pc, pd, pe, d7, pf, d8, pg, ph, bl int32
	var aK, bm, pi, pj, pk, cL, pl, pm, pn, gI, gJ, po, bn, pp, pq, pr int32
	var ps, pt, aL, pu, pv, pw, px, py, pz, V, bo, cM, gK, gL, d9, pA int32
	var pB, pC, pD, pE, pF, pG, bp, pH, pI, gM, pJ, pK, ea, aM, pL, pM int32
	var cN, pN, gN, pO, pP, bq, pQ, pR, br, pS, pT, gO, pU, cO, pV, pW int32
	var pX, eb, pY, pZ, p0, cP, cQ, cR, cS, cT, p1, p2, p3, p4, p5, p6 int32
	var aN, p7, p8, p9, qa, qb, qc, qd, qe, e, f, g, h, i, j, k int32
	var qf, qg, qh, qi, qj, qk, E, ql, qm, qn int32
	_ = qc
	F = 0
	gP = m.G1
	if gP == 2 {
		goto F
	}
	v = l0
	D = l1
	ec = F
	G = F
	cU = F
	W = F
	ed = F
	bs = F
G:
	g2 = m.G1
	if g2 == 2 {
		goto H
	}
	c = F
I:
	g9 = m.G1
	if g9 == 0 {
		goto J
	}
	aO = ec
	X = ed
K:
	ha = m.G1
	eg = 0
	if base.B2i32(ha == eg)|base.B2i32(c == eg) != 0 {
		goto L
	}
	x = cU
M:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(c == 1) != 0 {
		goto N
	}
	d = bs
O:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(c == 2) != 0 {
		goto P
	}
	t = aO
Q:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(c == 3) != 0 {
		goto R
	}
	n = W
S:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(c == 4) != 0 {
		goto T
	}
	l = v
U:
	kJ = m.G1
	if kJ == 0 {
		goto V
	}
	aP = G
W:
	kL = m.G1
	if aP != 0 {
		goto X
	}
	fQ = 1
Y:
	if fQ != 0 {
		goto Z
	}
	dK = aP
aa:
	kQ = m.G1
	if kQ == 0 {
		goto ab
	}
	aQ = dK
ac:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(c == 6) != 0 {
		goto ad
	}
	aA = x
ae:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(c == 7) != 0 {
		goto af
	}
	f0 = aQ
ag:
	lL = m.G1
	if lL == 0 {
		goto ah
	}
	aU = f0
ai:
	lN = m.G1
	if aU != 0 {
		goto aj
	}
	f1 = 1
ak:
	if f1 != 0 {
		goto al
	}
	dP = aU
am:
	lS = m.G1
	if lS == 0 {
		goto an
	}
	aV = dP
ao:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(c == 9) != 0 {
		goto ap
	}
	u = aA
aq:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
	gb = aV
as:
	mP = m.G1
	if mP != 0 {
		goto at
	}
	co = base.B2i32(t == 2)
au:
	mQ = m.G1
	if mQ == 0 {
		goto av
	}
	aZ = co
aw:
	mS = m.G1
	if aZ != 0 {
		goto ax
	}
	gc = 1
ay:
	if gc != 0 {
		goto az
	}
	dU = aZ
aA:
	mX = m.G1
	if mX == 0 {
		goto aB
	}
	a0 = dU
aC:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(c == 12) != 0 {
		goto aD
	}
	cF = t
aE:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(c == 13) != 0 {
		goto aF
	}
	gm = cF
aG:
	gn = gm
	a4 = a0
aH:
	nS = m.G1
	if nS != 0 {
		goto aI
	}
	cG = base.B2i32(n == 2)
aJ:
	nT = m.G1
	if nT == 0 {
		goto aK
	}
	a5 = cG
aL:
	nV = m.G1
	if a5 != 0 {
		goto aM
	}
	gp = 1
aN:
	if gp != 0 {
		goto aO
	}
	dZ = a5
aP:
	n0 = m.G1
	if n0 == 0 {
		goto aQ
	}
	a6 = dZ
aR:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(c == 15) != 0 {
		goto aS
	}
	cJ = a4
aT:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(c == 16) != 0 {
		goto aU
	}
	gD = a6
aV:
	gE = gD
	bi = cJ
aW:
	oW = m.G1
	if oW != 0 {
		goto aX
	}
	d4 = base.B2i32(l == 2)
aY:
	oX = m.G1
	if oX == 0 {
		goto aZ
	}
	bj = d4
a0:
	oZ = m.G1
	if bj != 0 {
		goto a1
	}
	gF = 1
a2:
	if gF != 0 {
		goto a3
	}
	d6 = bj
a4:
	o4 = m.G1
	if o4 == 0 {
		goto a5
	}
	cK = d6
a6:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(c == 18) != 0 {
		goto a7
	}
	gG = cK
a8:
	o9 = m.G1
	if o9 == 0 {
		goto a9
	}
	bk = gG
ba:
	pb = m.G1
	if bk != 0 {
		goto bb
	}
	gH = 1
bc:
	if gH != 0 {
		goto bd
	}
	d8 = bk
be:
	pg = m.G1
	if pg == 0 {
		goto bf
	}
	bl = d8
	aK = bi
	bm = n
bg:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(c == 20) != 0 {
		goto bh
	}
	cL = l
bi:
	pl = m.G1
	pm = m.G1
	if pm != 0 {
		goto bj
	}
	pn = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gI = base.B2i32(pn == 0)
bk:
	if gI != 0 {
		goto bl
	}
	gJ = 1
bm:
	if gJ != 0 {
		goto bn
	}
bo:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(c == 22) != 0 {
		goto bp
	}
m:
	qe = m.G1
	if qe == 0 {
		goto bq
	}
br:
	m.StepsLeft = b
	return
F:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 32
	gT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(C)))
	gV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(C)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	g1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = gU
	D = g1
	ec = gV
	G = gW
	cU = gX
	W = gZ
	ed = gY
	bs = g0
	goto G
a:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = k
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = j
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 32
	m.StepsLeft = b
	return
H:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	c = g8
	goto I
J:
	ee = m.G0
	ef = ee - 16
	m.G0 = ef
	aO = ee
	X = ef
	goto K
L:
	cV = 0
	hb = m.G1
	if hb == 2 {
		goto bs
	}
	w = 1
	o = v
	eh = cV
	ei = cV
bt:
	hk = m.G1
	if hk == 2 {
		goto bu
	}
	cW = cV
bv:
	hr = m.G1
	if hr == 0 {
		goto bw
	}
	Y = eh
	H = ei
bx:
	hs = m.G1
	if hs == 0 {
		goto by
	}
	bu = w
	bv = o
	c3 = Y
	bw = H
bz:
	hz = m.G1
	en = 0
	if base.B2i32(hz == en)|base.B2i32(cW == en) != 0 {
		goto bA
	}
	eo = c3
bB:
	aa = bu
	ab = bv
	I = eo
	ac = bw
b:
	hC = m.G1
	if hC == 0 {
		goto bC
	}
	ep = aa
	eq = ab
	er = I
	es = ac
bD:
	hD = m.G1
	if hD == 0 {
		goto bE
	}
	c4 = ep
bF:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(cW == 1) != 0 {
		goto bG
	}
bH:
	hH = m.G1
	if hH == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hR = m.G1
	if hR == 1 {
		e = v
		f = aO
		g = G
		h = cU
		i = W
		j = bs
		k = 0
		goto a
	}
	x = ez
	goto M
bs:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(bt)))
	hh = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	w = hg
	o = hj
	eh = hh
	ei = hi
	goto bt
o:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = ey
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = eu
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = ex
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 16
	ez = 0
	goto n
bu:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	cW = hq
	goto bv
bw:
	ej = 2
	Y = ej
	H = base.B2i32(o == ej)
	goto bx
by:
	if H != 0 {
		aa = w
		ab = o
		I = Y
		ac = H
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ht == 0 {
		ep = w
		eq = o
		er = Y
		es = H
		goto bD
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if cX <= w {
		aa = w
		ab = o
		I = Y
		ac = H
		goto b
	}
	if w < 0 {
		goto bJ
	}
	Z = w
bK:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if hu&32 == 0 {
		goto bL
	}
	em = 2
	hv = *(*int32)(unsafe.Add(a, uint32(o+44)))
	c0 = *(*int32)(unsafe.Add(a, uint32(hv+Z<<(uint(em)%32))))
	if c0 == -1 {
		aa = Z
		ab = o
		I = em
		ac = c0
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(o+48)))
	c1 = c0
	c2 = hw
bM:
	hx = *(*int32)(unsafe.Add(a, uint32(o+12)))
	hy = *(*int32)(unsafe.Add(a, uint32(c2+Z<<2)))
	bu = hy - c1
	bv = hx
	c3 = c2
	bw = c1
	goto bz
bJ:
	cY = w + cX
	if cY <= 0 {
		aa = cY
		ab = o
		I = Y
		ac = H
		goto b
	}
	Z = cY
	goto bK
bL:
	ek = 2
	el = o + 36
	cZ = *(*int32)(unsafe.Add(a, uint32(el+Z<<(uint(ek)%32))))
	if cZ == -1 {
		aa = Z
		ab = o
		I = ek
		ac = cZ
		goto b
	}
	c1 = cZ
	c2 = el + cX<<2
	goto bM
bA:
	m.StepsLeft = b - 1
	hA = Fn9638(m, bv, bw, bu)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		eu = bu
		ev = bv
		ew = c3
		ex = bw
		ey = 0
		goto o
	}
	eo = hA
	goto bB
bC:
	ez = I
	goto n
bE:
	hE = *(*int32)(unsafe.Add(a, _consts[6]))
	c4 = hE
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5082(m, c4, 25300474, 0)
	a = m.M
	b = m.StepsLeft
	et = 1
	hG = m.G1
	if hG == et {
		eu = c4
		ev = eq
		ew = er
		ex = es
		ey = et
		goto o
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	eA = 2
	c5 = 0
	hT = m.G1
	if hT == eA {
		goto bN
	}
	y = eA
	p = v
	eB = c5
	eC = c5
bO:
	h2 = m.G1
	if h2 == 2 {
		goto bP
	}
	c6 = c5
bQ:
	h9 = m.G1
	if h9 == 0 {
		goto bR
	}
	ad = eB
	J = eC
bS:
	ia = m.G1
	if ia == 0 {
		goto bT
	}
	bz = y
	bA = p
	dd = ad
	bB = J
bU:
	ii = m.G1
	eH = 0
	if base.B2i32(ii == eH)|base.B2i32(c6 == eH) != 0 {
		goto bV
	}
	eI = dd
bW:
	af = bz
	ag = bA
	K = eI
	ah = bB
c:
	il = m.G1
	if il == 0 {
		goto bX
	}
	eJ = af
	eK = ag
	eL = K
	eM = ah
bY:
	im = m.G1
	if im == 0 {
		goto bZ
	}
	de = eJ
b0:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c6 == 1) != 0 {
		goto b1
	}
b2:
	iq = m.G1
	if iq == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eU = 1
	iA = m.G1
	if iA == eU {
		e = v
		f = aO
		g = G
		h = x
		i = W
		j = bs
		k = eU
		goto a
	}
	d = eT
	goto O
bN:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(by)))
	hZ = *(*int32)(unsafe.Add(a, uint32(by)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	y = hY
	p = h1
	eB = hZ
	eC = h0
	goto bO
q:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = eS
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = eO
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = eR
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	eT = 0
	goto p
bP:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	c6 = h8
	goto bQ
bR:
	eD = 2
	ad = eD
	J = base.B2i32(p == eD)
	goto bS
bT:
	if J != 0 {
		af = y
		ag = p
		K = ad
		ah = J
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if ib == 0 {
		eJ = y
		eK = p
		eL = ad
		eM = J
		goto bY
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if c7 <= y {
		af = y
		ag = p
		K = ad
		ah = J
		goto c
	}
	if y < 0 {
		goto b4
	}
	ae = y
b5:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ic&32 == 0 {
		goto b6
	}
	eG = 2
	id = *(*int32)(unsafe.Add(a, uint32(p+44)))
	da = *(*int32)(unsafe.Add(a, uint32(id+ae<<(uint(eG)%32))))
	if da == -1 {
		af = ae
		ag = p
		K = eG
		ah = da
		goto c
	}
	ie = *(*int32)(unsafe.Add(a, uint32(p+48)))
	db = da
	dc = ie
b7:
	ig = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ih = *(*int32)(unsafe.Add(a, uint32(dc+ae<<2)))
	bz = ih - db
	bA = ig
	dd = dc
	bB = db
	goto bU
b4:
	c8 = y + c7
	if c8 <= 0 {
		af = c8
		ag = p
		K = ad
		ah = J
		goto c
	}
	ae = c8
	goto b5
b6:
	eE = 2
	eF = p + 36
	c9 = *(*int32)(unsafe.Add(a, uint32(eF+ae<<(uint(eE)%32))))
	if c9 == -1 {
		af = ae
		ag = p
		K = eE
		ah = c9
		goto c
	}
	db = c9
	dc = eF + c7<<2
	goto b7
bV:
	m.StepsLeft = b - 1
	ij = Fn9638(m, bA, bB, bz)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		eO = bz
		eP = bA
		eQ = dd
		eR = bB
		eS = 0
		goto q
	}
	eI = ij
	goto bW
bX:
	eT = K
	goto p
bZ:
	in = *(*int32)(unsafe.Add(a, _consts[6]))
	de = in
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn5082(m, de, 25300474, 0)
	a = m.M
	b = m.StepsLeft
	eN = 1
	ip = m.G1
	if ip == eN {
		eO = de
		eP = eK
		eQ = eL
		eR = eM
		eS = eN
		goto q
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	df = 0
	iC = m.G1
	if iC == 2 {
		goto b8
	}
	z = 3
	q = v
	eV = df
	eW = df
b9:
	iL = m.G1
	if iL == 2 {
		goto ca
	}
	dg = df
cb:
	iS = m.G1
	if iS == 0 {
		goto cc
	}
	ai = eV
	L = eW
cd:
	iT = m.G1
	if iT == 0 {
		goto ce
	}
	bE = z
	bF = q
	dn = ai
	bG = L
cf:
	i0 = m.G1
	e1 = 0
	if base.B2i32(i0 == e1)|base.B2i32(dg == e1) != 0 {
		goto cg
	}
	e2 = dn
ch:
	ak = bE
	al = bF
	N = e2
	am = bG
d:
	i3 = m.G1
	if i3 == 0 {
		goto ci
	}
	e3 = ak
	e4 = al
	e5 = N
	e6 = am
cj:
	i4 = m.G1
	if i4 == 0 {
		goto ck
	}
	do = e3
cl:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(dg == 1) != 0 {
		goto cm
	}
cn:
	i8 = m.G1
	if i8 == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ji = m.G1
	if ji == 1 {
		e = v
		f = aO
		g = G
		h = x
		i = W
		j = d
		k = 2
		goto a
	}
	t = fd
	goto Q
b8:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 16
	iG = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(bD)))
	iI = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	z = iH
	q = iK
	eV = iI
	eW = iJ
	goto b9
s:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = fc
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = e8
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = fb
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 16
	fd = 0
	goto r
ca:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	dg = iR
	goto cb
cc:
	eX = 2
	ai = eX
	L = base.B2i32(q == eX)
	goto cd
ce:
	if L != 0 {
		ak = z
		al = q
		N = ai
		am = L
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if iU == 0 {
		e3 = z
		e4 = q
		e5 = ai
		e6 = L
		goto cj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if dh <= z {
		ak = z
		al = q
		N = ai
		am = L
		goto d
	}
	if z < 0 {
		goto cp
	}
	aj = z
cq:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if iV&32 == 0 {
		goto cr
	}
	e0 = 2
	iW = *(*int32)(unsafe.Add(a, uint32(q+44)))
	dk = *(*int32)(unsafe.Add(a, uint32(iW+aj<<(uint(e0)%32))))
	if dk == -1 {
		ak = aj
		al = q
		N = e0
		am = dk
		goto d
	}
	iX = *(*int32)(unsafe.Add(a, uint32(q+48)))
	dl = dk
	dm = iX
cs:
	iY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	iZ = *(*int32)(unsafe.Add(a, uint32(dm+aj<<2)))
	bE = iZ - dl
	bF = iY
	dn = dm
	bG = dl
	goto cf
cp:
	di = z + dh
	if di <= 0 {
		ak = di
		al = q
		N = ai
		am = L
		goto d
	}
	aj = di
	goto cq
cr:
	eY = 2
	eZ = q + 36
	dj = *(*int32)(unsafe.Add(a, uint32(eZ+aj<<(uint(eY)%32))))
	if dj == -1 {
		ak = aj
		al = q
		N = eY
		am = dj
		goto d
	}
	dl = dj
	dm = eZ + dh<<2
	goto cs
cg:
	m.StepsLeft = b - 1
	i1 = Fn9638(m, bF, bG, bE)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		e8 = bE
		e9 = bF
		fa = dn
		fb = bG
		fc = 0
		goto s
	}
	e2 = i1
	goto ch
ci:
	fd = N
	goto r
ck:
	i5 = *(*int32)(unsafe.Add(a, _consts[6]))
	do = i5
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn5082(m, do, 25300474, 0)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	i7 = m.G1
	if i7 == e7 {
		e8 = do
		e9 = e4
		fa = e5
		fb = e6
		fc = e7
		goto s
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dp = 0
	jk = m.G1
	if jk == 2 {
		goto ct
	}
	A = 4
	r = v
	fe = dp
	ff = dp
cu:
	jt = m.G1
	if jt == 2 {
		goto cv
	}
	dq = dp
cw:
	jA = m.G1
	if jA == 0 {
		goto cx
	}
	an = fe
	O = ff
cy:
	jB = m.G1
	if jB == 0 {
		goto cz
	}
	bJ = A
	bK = r
	dx = an
	bL = O
cA:
	jI = m.G1
	fk = 0
	if base.B2i32(jI == fk)|base.B2i32(dq == fk) != 0 {
		goto cB
	}
	fl = dx
cC:
	ap = bJ
	aq = bK
	P = fl
	ar = bL
e:
	jL = m.G1
	if jL == 0 {
		goto cD
	}
	fm = ap
	fn = aq
	fo = P
	fp = ar
cE:
	jM = m.G1
	if jM == 0 {
		goto cF
	}
	dy = fm
cG:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(dq == 1) != 0 {
		goto cH
	}
cI:
	jQ = m.G1
	if jQ == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j0 = m.G1
	if j0 == 1 {
		e = v
		f = t
		g = G
		h = x
		i = W
		j = d
		k = 3
		goto a
	}
	n = fw
	goto S
ct:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 16
	jo = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(bI)))
	jq = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	js = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	A = jp
	r = js
	fe = jq
	ff = jr
	goto cu
u:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = fv
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = fr
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = fu
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 16
	fw = 0
	goto t
cv:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	dq = jz
	goto cw
cx:
	fg = 2
	an = fg
	O = base.B2i32(r == fg)
	goto cy
cz:
	if O != 0 {
		ap = A
		aq = r
		P = an
		ar = O
		goto e
	}
	jC = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if jC == 0 {
		fm = A
		fn = r
		fo = an
		fp = O
		goto cE
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if dr <= A {
		ap = A
		aq = r
		P = an
		ar = O
		goto e
	}
	if A < 0 {
		goto cK
	}
	ao = A
cL:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if jD&32 == 0 {
		goto cM
	}
	fj = 2
	jE = *(*int32)(unsafe.Add(a, uint32(r+44)))
	du = *(*int32)(unsafe.Add(a, uint32(jE+ao<<(uint(fj)%32))))
	if du == -1 {
		ap = ao
		aq = r
		P = fj
		ar = du
		goto e
	}
	jF = *(*int32)(unsafe.Add(a, uint32(r+48)))
	dv = du
	dw = jF
cN:
	jG = *(*int32)(unsafe.Add(a, uint32(r+12)))
	jH = *(*int32)(unsafe.Add(a, uint32(dw+ao<<2)))
	bJ = jH - dv
	bK = jG
	dx = dw
	bL = dv
	goto cA
cK:
	ds = A + dr
	if ds <= 0 {
		ap = ds
		aq = r
		P = an
		ar = O
		goto e
	}
	ao = ds
	goto cL
cM:
	fh = 2
	fi = r + 36
	dt = *(*int32)(unsafe.Add(a, uint32(fi+ao<<(uint(fh)%32))))
	if dt == -1 {
		ap = ao
		aq = r
		P = fh
		ar = dt
		goto e
	}
	dv = dt
	dw = fi + dr<<2
	goto cN
cB:
	m.StepsLeft = b - 1
	jJ = Fn9638(m, bK, bL, bJ)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		fr = bJ
		fs = bK
		ft = dx
		fu = bL
		fv = 0
		goto u
	}
	fl = jJ
	goto cC
cD:
	fw = P
	goto t
cF:
	jN = *(*int32)(unsafe.Add(a, _consts[6]))
	dy = jN
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5082(m, dy, 25300474, 0)
	a = m.M
	b = m.StepsLeft
	fq = 1
	jP = m.G1
	if jP == fq {
		fr = dy
		fs = fn
		ft = fo
		fu = fp
		fv = fq
		goto u
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dz = 0
	j2 = m.G1
	if j2 == 2 {
		goto cO
	}
	B = 5
	s = v
	fx = dz
	fy = dz
cP:
	kb = m.G1
	if kb == 2 {
		goto cQ
	}
	dA = dz
cR:
	ki = m.G1
	if ki == 0 {
		goto cS
	}
	as = fx
	Q = fy
cT:
	kj = m.G1
	if kj == 0 {
		goto cU
	}
	bO = B
	bP = s
	dH = as
	bQ = Q
cV:
	kq = m.G1
	fD = 0
	if base.B2i32(kq == fD)|base.B2i32(dA == fD) != 0 {
		goto cW
	}
	fE = dH
cX:
	au = bO
	av = bP
	R = fE
	aw = bQ
f:
	kt = m.G1
	if kt == 0 {
		goto cY
	}
	fF = au
	fG = av
	fH = R
	fI = aw
cZ:
	ku = m.G1
	if ku == 0 {
		goto c0
	}
	dI = fF
c1:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(dA == 1) != 0 {
		goto c2
	}
c3:
	ky = m.G1
	if ky == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kI = m.G1
	if kI == 1 {
		e = v
		f = t
		g = G
		h = x
		i = n
		j = d
		k = 4
		goto a
	}
	l = fP
	goto U
cO:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 16
	j6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	j8 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	j9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	B = j7
	s = ka
	fx = j8
	fy = j9
	goto cP
w:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = fO
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = fK
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = fN
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 16
	fP = 0
	goto v
cQ:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	dA = kh
	goto cR
cS:
	fz = 2
	as = fz
	Q = base.B2i32(s == fz)
	goto cT
cU:
	if Q != 0 {
		au = B
		av = s
		R = as
		aw = Q
		goto f
	}
	kk = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if kk == 0 {
		fF = B
		fG = s
		fH = as
		fI = Q
		goto cZ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if dB <= B {
		au = B
		av = s
		R = as
		aw = Q
		goto f
	}
	if B < 0 {
		goto c5
	}
	at = B
c6:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if kl&32 == 0 {
		goto c7
	}
	fC = 2
	km = *(*int32)(unsafe.Add(a, uint32(s+44)))
	dE = *(*int32)(unsafe.Add(a, uint32(km+at<<(uint(fC)%32))))
	if dE == -1 {
		au = at
		av = s
		R = fC
		aw = dE
		goto f
	}
	kn = *(*int32)(unsafe.Add(a, uint32(s+48)))
	dF = dE
	dG = kn
c8:
	ko = *(*int32)(unsafe.Add(a, uint32(s+12)))
	kp = *(*int32)(unsafe.Add(a, uint32(dG+at<<2)))
	bO = kp - dF
	bP = ko
	dH = dG
	bQ = dF
	goto cV
c5:
	dC = B + dB
	if dC <= 0 {
		au = dC
		av = s
		R = as
		aw = Q
		goto f
	}
	at = dC
	goto c6
c7:
	fA = 2
	fB = s + 36
	dD = *(*int32)(unsafe.Add(a, uint32(fB+at<<(uint(fA)%32))))
	if dD == -1 {
		au = at
		av = s
		R = fA
		aw = dD
		goto f
	}
	dF = dD
	dG = fB + dB<<2
	goto c8
cW:
	m.StepsLeft = b - 1
	kr = Fn9638(m, bP, bQ, bO)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		fK = bO
		fL = bP
		fM = dH
		fN = bQ
		fO = 0
		goto w
	}
	fE = kr
	goto cX
cY:
	fP = R
	goto v
c0:
	kv = *(*int32)(unsafe.Add(a, _consts[6]))
	dI = kv
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn5082(m, dI, 25300474, 0)
	a = m.M
	b = m.StepsLeft
	fJ = 1
	kx = m.G1
	if kx == fJ {
		fK = dI
		fL = fG
		fM = fH
		fN = fI
		fO = fJ
		goto w
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	kK = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = kK
	goto W
X:
	fQ = kL
	goto Y
Z:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(c == 5) != 0 {
		goto c9
	}
	dJ = aP
da:
	kP = m.G1
	if kP == 0 {
		goto db
	}
dc:
	dK = dJ
	goto aa
c9:
	m.StepsLeft = b - 1
	kN = Fn9994(m, 25209438, 4)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		e = l
		f = t
		g = aP
		h = x
		i = n
		j = d
		k = 5
		goto a
	}
	dJ = kN
	goto da
db:
	*(*int32)(unsafe.Add(a, _consts[7])) = dJ
	goto dc
ab:
	m.StepsLeft = b - 1
	kR = Fn10002(m, dK)
	a = m.M
	b = m.StepsLeft
	aQ = kR
	goto ac
ad:
	aR = 0
	kT = m.G1
	if kT == 2 {
		goto dd
	}
	dL = x
	ay = 10
	bS = aR
	fR = aR
	bT = aR
	bU = aR
de:
	k4 = m.G1
	if k4 == 2 {
		goto df
	}
	aS = aR
dg:
	lb = m.G1
	if lb == 0 {
		goto dh
	}
	bW = dL
	S = fR
di:
	ld = m.G1
	fS = 0
	if base.B2i32(ld == fS)|base.B2i32(aS == fS) != 0 {
		goto dj
	}
	fT = bW
dk:
	lg = m.G1
	if lg == 0 {
		goto dl
	}
	bX = fT
dm:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(aS == 1) != 0 {
		goto dn
	}
do:
	lk = m.G1
	if lk == 0 {
		goto dp
	}
	bY = bX
	bZ = bT
	b0 = bU
dq:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(aS == 2) != 0 {
		goto dr
	}
	aT = bY
ds:
	lr = m.G1
	if lr != 0 {
		goto dt
	}
	dN = base.B2i32(bS == 0)
du:
	ls = m.G1
	if ls == 0 {
		goto dv
	}
	b1 = aT
dw:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(aS == 3) != 0 {
		goto dx
	}
dy:
	lw = m.G1
	if lw == 0 {
		goto dz
	}
	b2 = b1
x:
	lx = m.G1
	if lx == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lH = m.G1
	if lH == 1 {
		e = l
		f = t
		g = aQ
		h = x
		i = n
		j = d
		k = 6
		goto a
	}
	aA = fZ
	goto ae
dd:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 24
	kX = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(ax)))
	kZ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	k2 = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	k3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dL = kY
	ay = k3
	bS = kZ
	fR = k0
	bT = k1
	bU = k2
	goto de
h:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = b7
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(az))) = b3
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = b6
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 24
	fZ = 0
	goto y
df:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	aS = la
	goto dg
dh:
	lc = m.G0
	bV = lc - 16
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dL
	bW = bV + 12
	S = bV
	goto di
dj:
	m.StepsLeft = b - 1
	le = Fn9616(m, bW)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		b3 = bW
		b4 = ay
		b5 = bT
		b6 = bU
		b7 = 0
		goto h
	}
	fT = le
	goto dk
dl:
	lh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bX = lh
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn9621(m, bX)
	a = m.M
	b = m.StepsLeft
	fU = 1
	lj = m.G1
	if lj == fU {
		b3 = bX
		b4 = ay
		b5 = bT
		b6 = bU
		b7 = fU
		goto h
	}
	goto do
dp:
	dM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fV = dM + 16
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+1)))
	if ll&32 != 0 {
		goto dB
	}
	fW = fV
dC:
	if bS != 0 {
		goto dD
	}
	fX = S + 8
dE:
	ln = *(*int32)(unsafe.Add(a, uint32(dM+12)))
	bY = ln
	bZ = fW
	b0 = fX
	goto dq
dB:
	lm = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = lm
	goto dC
dD:
	fX = 0
	goto dE
dr:
	m.StepsLeft = b - 1
	lp = Fn4254(m, bZ, bY, b0, 0, ay, 7)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		b3 = bY
		b4 = ay
		b5 = bZ
		b6 = b0
		b7 = 2
		goto h
	}
	aT = lp
	goto ds
dt:
	dN = ay
	goto du
dv:
	if dN != 0 {
		b2 = aT
		goto x
	}
	if aT != 2 {
		b2 = aT
		goto x
	}
	lt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	b1 = lt
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn4261(m, b1)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		b3 = b1
		b4 = dN
		b5 = bZ
		b6 = b0
		b7 = 3
		goto h
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.G0 = S + 16
	if b2 == 2 {
		goto dF
	}
	fY = b2
dG:
	fZ = fY
	goto y
dF:
	fY = 1
	goto dG
af:
	m.StepsLeft = b - 1
	lJ = Fn6036(m, D, aQ, aA)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		e = l
		f = t
		g = aQ
		h = aA
		i = n
		j = d
		k = 7
		goto a
	}
	f0 = lJ
	goto ag
ah:
	lM = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = lM
	goto ai
aj:
	f1 = lN
	goto ak
al:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(c == 8) != 0 {
		goto dH
	}
	dO = aU
dI:
	lR = m.G1
	if lR == 0 {
		goto dJ
	}
dK:
	dP = dO
	goto am
dH:
	m.StepsLeft = b - 1
	lP = Fn9994(m, 25234575, 3)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		e = l
		f = t
		g = aU
		h = aA
		i = n
		j = d
		k = 8
		goto a
	}
	dO = lP
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, _consts[8])) = dO
	goto dK
an:
	m.StepsLeft = b - 1
	lT = Fn10002(m, dP)
	a = m.M
	b = m.StepsLeft
	aV = lT
	goto ao
ap:
	aW = 0
	lV = m.G1
	if lV == 2 {
		goto dL
	}
	dQ = d
	aC = 10
	b8 = aW
	f2 = aW
	b9 = aW
	ca = aW
dM:
	l8 = m.G1
	if l8 == 2 {
		goto dN
	}
	aX = aW
dO:
	mf = m.G1
	if mf == 0 {
		goto dP
	}
	cc = dQ
	T = f2
dQ:
	mh = m.G1
	f3 = 0
	if base.B2i32(mh == f3)|base.B2i32(aX == f3) != 0 {
		goto dR
	}
	f4 = cc
dS:
	mk = m.G1
	if mk == 0 {
		goto dT
	}
	cd = f4
dU:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(aX == 1) != 0 {
		goto dV
	}
dW:
	mo = m.G1
	if mo == 0 {
		goto dX
	}
	ce = cd
	cf = b9
	cg = ca
dY:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(aX == 2) != 0 {
		goto dZ
	}
	aY = ce
d0:
	mv = m.G1
	if mv != 0 {
		goto d1
	}
	dS = base.B2i32(b8 == 0)
d2:
	mw = m.G1
	if mw == 0 {
		goto d3
	}
	ch = aY
d4:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(aX == 3) != 0 {
		goto d5
	}
d6:
	mA = m.G1
	if mA == 0 {
		goto d7
	}
	ci = ch
z:
	mB = m.G1
	if mB == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mL = m.G1
	if mL == 1 {
		e = l
		f = t
		g = aV
		h = aA
		i = n
		j = d
		k = 9
		goto a
	}
	u = ga
	goto aq
dL:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 24
	lZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	l3 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	l6 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	l7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dQ = l2
	aC = l7
	b8 = l3
	f2 = l4
	b9 = l5
	ca = l6
	goto dM
i:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = cn
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cj
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = cm
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 24
	ga = 0
	goto A
dN:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	aX = me
	goto dO
dP:
	mg = m.G0
	cb = mg - 16
	m.G0 = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = dQ
	cc = cb + 12
	T = cb
	goto dQ
dR:
	m.StepsLeft = b - 1
	mi = Fn9616(m, cc)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		cj = cc
		ck = aC
		cl = b9
		cm = ca
		cn = 0
		goto i
	}
	f4 = mi
	goto dS
dT:
	ml = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cd = ml
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn9621(m, cd)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	mn = m.G1
	if mn == f5 {
		cj = cd
		ck = aC
		cl = b9
		cm = ca
		cn = f5
		goto i
	}
	goto dW
dX:
	dR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	f6 = dR + 16
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+1)))
	if mp&32 != 0 {
		goto d9
	}
	f7 = f6
ea:
	if b8 != 0 {
		goto eb
	}
	f8 = T + 8
ec:
	mr = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	ce = mr
	cf = f7
	cg = f8
	goto dY
d9:
	mq = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = mq
	goto ea
eb:
	f8 = 0
	goto ec
dZ:
	m.StepsLeft = b - 1
	mt = Fn4254(m, cf, ce, cg, 0, aC, 7)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		cj = ce
		ck = aC
		cl = cf
		cm = cg
		cn = 2
		goto i
	}
	aY = mt
	goto d0
d1:
	dS = aC
	goto d2
d3:
	if dS != 0 {
		ci = aY
		goto z
	}
	if aY != 2 {
		ci = aY
		goto z
	}
	mx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ch = mx
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn4261(m, ch)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		cj = ch
		ck = dS
		cl = cf
		cm = cg
		cn = 3
		goto i
	}
	goto d6
d7:
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	m.G0 = T + 16
	if ci == 2 {
		goto ed
	}
	f9 = ci
ee:
	ga = f9
	goto A
ed:
	f9 = 1
	goto ee
ar:
	m.StepsLeft = b - 1
	mN = Fn6036(m, D, aV, u)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = l
		f = t
		g = aV
		h = u
		i = n
		j = d
		k = 10
		goto a
	}
	gb = mN
	goto as
at:
	co = gb
	goto au
av:
	if co != 0 {
		gn = t
		a4 = co
		goto aH
	}
	mR = *(*int32)(unsafe.Add(a, _consts[9]))
	aZ = mR
	goto aw
ax:
	gc = mS
	goto ay
az:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(c == 11) != 0 {
		goto ef
	}
	dT = aZ
eg:
	mW = m.G1
	if mW == 0 {
		goto eh
	}
ei:
	dU = dT
	goto aA
ef:
	m.StepsLeft = b - 1
	mU = Fn9994(m, 25298752, 3)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		e = l
		f = t
		g = aZ
		h = u
		i = n
		j = d
		k = 11
		goto a
	}
	dT = mU
	goto eg
eh:
	*(*int32)(unsafe.Add(a, _consts[9])) = dT
	goto ei
aB:
	m.StepsLeft = b - 1
	mY = Fn10002(m, dU)
	a = m.M
	b = m.StepsLeft
	a0 = mY
	goto aC
aD:
	a1 = 0
	m0 = m.G1
	if m0 == 2 {
		goto ej
	}
	dV = t
	aF = 10
	cp = a1
	gd = a1
	cq = a1
	cr = a1
ek:
	nb = m.G1
	if nb == 2 {
		goto el
	}
	a2 = a1
em:
	ni = m.G1
	if ni == 0 {
		goto en
	}
	ct = dV
	U = gd
eo:
	nk = m.G1
	ge = 0
	if base.B2i32(nk == ge)|base.B2i32(a2 == ge) != 0 {
		goto ep
	}
	gf = ct
eq:
	nn = m.G1
	if nn == 0 {
		goto er
	}
	cu = gf
es:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(a2 == 1) != 0 {
		goto et
	}
eu:
	nr = m.G1
	if nr == 0 {
		goto ev
	}
	cv = cu
	cw = cq
	cx = cr
ew:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(a2 == 2) != 0 {
		goto ex
	}
	a3 = cv
ey:
	ny = m.G1
	if ny != 0 {
		goto ez
	}
	dX = base.B2i32(cp == 0)
eA:
	nz = m.G1
	if nz == 0 {
		goto eB
	}
	cy = a3
eC:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(a2 == 3) != 0 {
		goto eD
	}
eE:
	nD = m.G1
	if nD == 0 {
		goto eF
	}
	cz = cy
B:
	nE = m.G1
	if nE == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nO = m.G1
	if nO == 1 {
		e = l
		f = t
		g = a0
		h = u
		i = n
		j = d
		k = 12
		goto a
	}
	cF = gl
	goto aE
ej:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 24
	m4 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	m6 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	m9 = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	na = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dV = m5
	aF = na
	cp = m6
	gd = m7
	cq = m8
	cr = m9
	goto ek
j:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = cE
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cA
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = cD
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 24
	gl = 0
	goto C
el:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	a2 = nh
	goto em
en:
	nj = m.G0
	cs = nj - 16
	m.G0 = cs
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = dV
	ct = cs + 12
	U = cs
	goto eo
ep:
	m.StepsLeft = b - 1
	nl = Fn9616(m, ct)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		cA = ct
		cB = aF
		cC = cq
		cD = cr
		cE = 0
		goto j
	}
	gf = nl
	goto eq
er:
	no = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cu = no
	goto es
et:
	m.StepsLeft = b - 1
	Fn9621(m, cu)
	a = m.M
	b = m.StepsLeft
	gg = 1
	nq = m.G1
	if nq == gg {
		cA = cu
		cB = aF
		cC = cq
		cD = cr
		cE = gg
		goto j
	}
	goto eu
ev:
	dW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gh = dW + 16
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+1)))
	if ns&32 != 0 {
		goto eH
	}
	gi = gh
eI:
	if cp != 0 {
		goto eJ
	}
	gj = U + 8
eK:
	nu = *(*int32)(unsafe.Add(a, uint32(dW+12)))
	cv = nu
	cw = gi
	cx = gj
	goto ew
eH:
	nt = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = nt
	goto eI
eJ:
	gj = 0
	goto eK
ex:
	m.StepsLeft = b - 1
	nw = Fn4254(m, cw, cv, cx, 0, aF, 7)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		cA = cv
		cB = aF
		cC = cw
		cD = cx
		cE = 2
		goto j
	}
	a3 = nw
	goto ey
ez:
	dX = aF
	goto eA
eB:
	if dX != 0 {
		cz = a3
		goto B
	}
	if a3 != 2 {
		cz = a3
		goto B
	}
	nA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cy = nA
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn4261(m, cy)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		cA = cy
		cB = dX
		cC = cw
		cD = cx
		cE = 3
		goto j
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	m.G0 = U + 16
	if cz == 2 {
		goto eL
	}
	gk = cz
eM:
	gl = gk
	goto C
eL:
	gk = 1
	goto eM
aF:
	m.StepsLeft = b - 1
	nQ = Fn6036(m, D, a0, cF)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		e = l
		f = cF
		g = a0
		h = u
		i = n
		j = d
		k = 13
		goto a
	}
	gm = nQ
	goto aG
aI:
	cG = gn
	goto aJ
aK:
	if cG != 0 {
		gE = cG
		bi = a4
		goto aW
	}
	nU = *(*int32)(unsafe.Add(a, _consts[10]))
	a5 = nU
	goto aL
aM:
	gp = nV
	goto aN
aO:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(c == 14) != 0 {
		goto eN
	}
	dY = a5
eO:
	nZ = m.G1
	if nZ == 0 {
		goto eP
	}
eQ:
	dZ = dY
	goto aP
eN:
	m.StepsLeft = b - 1
	nX = Fn9994(m, 25230862, 12)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		e = l
		f = a5
		g = a4
		h = u
		i = n
		j = d
		k = 14
		goto a
	}
	dY = nX
	goto eO
eP:
	*(*int32)(unsafe.Add(a, _consts[10])) = dY
	goto eQ
aQ:
	m.StepsLeft = b - 1
	n1 = Fn10002(m, dZ)
	a = m.M
	b = m.StepsLeft
	a6 = n1
	goto aR
aS:
	a7 = 0
	n3 = m.G1
	if n3 == 2 {
		goto eR
	}
	aH = n
	d0 = a7
	gq = a7
	d1 = a7
	d2 = a7
eS:
	od = m.G1
	if od == 2 {
		goto eT
	}
	aI = a7
eU:
	ok = m.G1
	if ok == 0 {
		goto eV
	}
	a9 = gq
eW:
	om = m.G1
	gs = 0
	if base.B2i32(om == gs)|base.B2i32(aI == gs) != 0 {
		goto eX
	}
	aJ = d1
eY:
	op = m.G1
	if op == 0 {
		goto eZ
	}
	ba = d0
e0:
	or = m.G1
	if ba != 0 {
		goto e1
	}
	gu = 1
e2:
	if gu != 0 {
		goto e3
	}
	bb = ba
e4:
	ow = m.G1
	if ow != 0 {
		goto e5
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	bc = gw
	gx = base.B2i32(gw+1073741824 < 0)
e6:
	ox = m.G1
	if gx|ox == 0 {
		goto e7
	}
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(aI == 2) != 0 {
		goto e8
	}
	gz = bc
e9:
	cH = gz
fa:
	oB = m.G1
	if oB == 0 {
		goto fb
	}
fc:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(aI == 3) != 0 {
		goto fd
	}
	cI = cH
fe:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(aI == 4) != 0 {
		goto ff
	}
	gB = cI
fg:
	oI = m.G1
	if oI == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	oS = m.G1
	if oS == 1 {
		e = l
		f = a6
		g = a4
		h = u
		i = n
		j = d
		k = 15
		goto a
	}
	cJ = gC
	goto aT
eR:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 20
	n7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	oc = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aH = n8
	d0 = oc
	gq = n9
	d1 = oa
	d2 = ob
	goto eS
g:
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = bg
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 4
	oO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = d2
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 20
	gC = 0
	goto D
eT:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 4
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	aI = oj
	goto eU
eV:
	ol = m.G0
	gr = ol - 16
	m.G0 = gr
	a9 = gr
	goto eW
eX:
	gt = 0
	m.StepsLeft = b - 1
	on = Fn4262(m, aH, 10, gt)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		bd = aH
		be = d0
		bf = d1
		bg = gt
		goto g
	}
	aJ = on
	goto eY
eZ:
	oq = *(*int32)(unsafe.Add(a, _consts[11]))
	ba = oq
	goto e0
e1:
	gu = or
	goto e2
e3:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(aI == 1) != 0 {
		goto fi
	}
	d3 = ba
fj:
	ov = m.G1
	if ov == 0 {
		goto fk
	}
fl:
	bb = d3
	goto e4
fi:
	m.StepsLeft = b - 1
	ot = Fn9994(m, 25349431, 2)
	a = m.M
	b = m.StepsLeft
	gv = 1
	ou = m.G1
	if ou == gv {
		bd = aH
		be = ba
		bf = aJ
		bg = gv
		goto g
	}
	d3 = ot
	goto fj
fk:
	*(*int32)(unsafe.Add(a, _consts[11])) = d3
	goto fl
e5:
	bc = aH
	gx = d2
	goto e6
e7:
	gy = 1
	cH = bc<<(uint(gy)%32) | gy
	goto fa
e8:
	m.StepsLeft = b - 1
	oz = Fn4241(m, bc)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		bd = bc
		be = bb
		bf = aJ
		bg = 2
		goto g
	}
	gz = oz
	goto e9
fb:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cH
	goto fc
fd:
	gA = 1
	m.StepsLeft = b - 1
	oD = Fn10882(m, 21, bb, gA, a9)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == gA {
		bd = cH
		be = bb
		bf = aJ
		bg = 3
		goto g
	}
	cI = oD
	goto fe
ff:
	m.StepsLeft = b - 1
	oG = Fn8706(m, aJ, cI)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		bd = cI
		be = bb
		bf = aJ
		bg = 4
		goto g
	}
	gB = oG
	goto fg
fh:
	m.G0 = a9 + 16
	gC = gB
	goto D
aU:
	m.StepsLeft = b - 1
	oU = Fn6036(m, D, a6, cJ)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		e = l
		f = a6
		g = cJ
		h = u
		i = n
		j = d
		k = 16
		goto a
	}
	gD = oU
	goto aV
aX:
	d4 = gE
	goto aY
aZ:
	if d4 != 0 {
		goto m
	}
	oY = *(*int32)(unsafe.Add(a, _consts[12]))
	bj = oY
	goto a0
a1:
	gF = oZ
	goto a2
a3:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(c == 17) != 0 {
		goto fm
	}
	d5 = bj
fn:
	o3 = m.G1
	if o3 == 0 {
		goto fo
	}
fp:
	d6 = d5
	goto a4
fm:
	m.StepsLeft = b - 1
	o1 = Fn9994(m, 25266064, 4)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		e = l
		f = bj
		g = bi
		h = u
		i = n
		j = d
		k = 17
		goto a
	}
	d5 = o1
	goto fn
fo:
	*(*int32)(unsafe.Add(a, _consts[12])) = d5
	goto fp
a5:
	m.StepsLeft = b - 1
	o5 = Fn10002(m, d6)
	a = m.M
	b = m.StepsLeft
	cK = o5
	goto a6
a7:
	m.StepsLeft = b - 1
	o7 = Fn6036(m, D, cK, l)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		e = l
		f = cK
		g = bi
		h = u
		i = n
		j = d
		k = 18
		goto a
	}
	gG = o7
	goto a8
a9:
	pa = *(*int32)(unsafe.Add(a, _consts[13]))
	bk = pa
	goto ba
bb:
	gH = pb
	goto bc
bd:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(c == 19) != 0 {
		goto fq
	}
	d7 = bk
fr:
	pf = m.G1
	if pf == 0 {
		goto fs
	}
ft:
	d8 = d7
	goto be
fq:
	m.StepsLeft = b - 1
	pd = Fn9994(m, 25184559, 6)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		e = l
		f = bk
		g = bi
		h = u
		i = n
		j = d
		k = 19
		goto a
	}
	d7 = pd
	goto fr
fs:
	*(*int32)(unsafe.Add(a, _consts[13])) = d7
	goto ft
bf:
	m.StepsLeft = b - 1
	ph = Fn10002(m, d8)
	a = m.M
	b = m.StepsLeft
	bl = ph
	aK = X + 12
	bm = X + 8
	goto bg
bh:
	m.StepsLeft = b - 1
	pj = Fn562(m, l, aK, bm)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		e = l
		f = bl
		g = aK
		h = u
		i = bm
		j = d
		k = 20
		goto a
	}
	cL = pj
	goto bi
bj:
	gI = aK
	goto bk
bl:
	gJ = pl
	goto bm
bn:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(c == 21) != 0 {
		goto fu
	}
fv:
	goto bo
fu:
	bn = 0
	pp = m.G1
	if pp == 2 {
		goto fw
	}
	V = 1
	bo = 25233702
	cM = bn
	gK = bn
	gL = bn
	d9 = bn
fx:
	pA = m.G1
	if pA == 2 {
		goto fy
	}
	bp = bn
fz:
	pH = m.G1
	if pH == 0 {
		goto fA
	}
	ea = gK
	aM = gL
fB:
	pL = m.G1
	if pL == 0 {
		goto fC
	}
	cN = ea
fD:
	pN = m.G1
	gN = 0
	if base.B2i32(pN == gN)|base.B2i32(bp == gN) != 0 {
		goto fE
	}
	bq = cN
fF:
	pQ = m.G1
	if pQ == 0 {
		goto fG
	}
	br = d9
fH:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(bp == 1) != 0 {
		goto fI
	}
	cO = bo
fJ:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(bp == 2) != 0 {
		goto fK
	}
	eb = V
fL:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(bp == 3) != 0 {
		goto fM
	}
l:
	p0 = m.G1
	if p0 == 0 {
		goto fN
	}
E:
	qa = m.G1
	if qa == 1 {
		e = cL
		f = bl
		g = aK
		h = u
		i = bm
		j = d
		k = 21
		goto a
	}
	goto fv
fw:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 24
	pt = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(aL)))
	pv = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	px = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	py = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	pz = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	V = pu
	bo = pz
	cM = pv
	gK = pw
	gL = px
	d9 = py
	goto fx
k:
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = cT
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 4
	p6 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cP
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = cS
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 24
	goto E
fy:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	bp = pG
	goto fz
fA:
	pI = m.G0
	gM = pI - 16
	m.G0 = gM
	m.StepsLeft = b - 1
	pJ = Fn11024(m)
	a = m.M
	b = m.StepsLeft
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	ea = base.B2i32(pK == 2)
	aM = gM
	goto fB
fC:
	if ea != 0 {
		goto l
	}
	pM = *(*int32)(unsafe.Add(a, _consts[14]))
	if int32(uint32(pM)>>(uint(V)%32))&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = cM
	cN = aM + 12
	goto fD
fE:
	m.StepsLeft = b - 1
	pO = Fn11146(m, cN)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		cP = V
		cQ = bo
		cR = cN
		cS = d9
		cT = 0
		goto k
	}
	bq = pO
	goto fF
fG:
	pR = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	br = pR
	goto fH
fI:
	m.StepsLeft = b - 1
	pT = Fn5090(m, 0, bq, br, bo, cM)
	a = m.M
	b = m.StepsLeft
	gO = 1
	pU = m.G1
	if pU == gO {
		cP = V
		cQ = bo
		cR = bq
		cS = br
		cT = gO
		goto k
	}
	cO = pT
	goto fJ
fK:
	m.StepsLeft = b - 1
	pW = Fn5096(m, V)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		cP = V
		cQ = cO
		cR = bq
		cS = br
		cT = 2
		goto k
	}
	eb = pW
	goto fL
fM:
	m.StepsLeft = b - 1
	Fn5095(m, cO, eb)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		cP = eb
		cQ = cO
		cR = bq
		cS = br
		cT = 3
		goto k
	}
	goto l
fN:
	m.G0 = aM + 16
	goto E
bp:
	m.StepsLeft = b - 1
	qc = Fn6036(m, D, bl, cL)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		e = cL
		f = bl
		g = aK
		h = u
		i = bm
		j = d
		k = 22
		goto a
	}
	goto m
bq:
	m.G0 = X + 16
	goto br
}
func Fn1860(m *base.Module, l0 int32, l1 int32) int32 {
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
	dM = base.B2i32(ar == 27709720)
	if ar == 27709720 {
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
	Fn5122(m, L, 27709720)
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
	gL = Fn7668(m, O, 5, 25250751, 3377)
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
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = -4294967295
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
	hN = Fn9524(m, bl, aa)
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
	Fn9562(m, bm, aa)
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
	hW = Fn9638(m, bo, ab, cx)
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
	iv = Fn5801(m, cF)
	a = m.M
	b = m.StepsLeft
	iw = *(*int32)(unsafe.Add(a, _consts[16]))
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
	eS = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = eS
	bu = eS
	goto cx
cy:
	m.StepsLeft = b - 1
	iz = Fn5647(m, bu, bt, 5, aE)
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
	eW = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = eW
	bv = eW
	goto cD
cE:
	m.StepsLeft = b - 1
	iE = Fn5647(m, bv, bt, 8197, 24)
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
	iI = Fn5849(m, bw, ac, bw, bw)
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
	iZ = Fn9566(m, ae, j, t)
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
	i5 = Fn9524(m, R, 0)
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
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = -4294967295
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
	jJ = Fn5801(m, da)
	a = m.M
	b = m.StepsLeft
	jK = *(*int32)(unsafe.Add(a, _consts[16]))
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
	fH = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = fH
	bP = fH
	goto dv
dw:
	m.StepsLeft = b - 1
	jN = Fn5647(m, bP, bO, 5, aQ)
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
	fL = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = fL
	bQ = fL
	goto dB
dC:
	m.StepsLeft = b - 1
	jS = Fn5647(m, bQ, bO, 8197, 24)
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
	jW = Fn5849(m, bR, aj, bR, bR)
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
	kd = Fn9566(m, al, x, T)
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
	kh = Fn9566(m, aV, x, aU)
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
	Fn1915(m, bT, bU)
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
	kq = Fn9566(m, bW, bX, bV)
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
	Fn5123(m, am, 25238310)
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
	kx = *(*int32)(unsafe.Add(a, _consts[17]))
	bY = kx
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5082(m, bY, 25169620, 0)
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
	kC = *(*int32)(unsafe.Add(a, _consts[18]))
	bZ = kC
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5082(m, bZ, 25191741, 0)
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
	Fn1915(m, dF, dG)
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
func Fn2806(m *base.Module, l0 int32, l1 int32) int32 {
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
	dV = Fn2302(m, L, z)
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
	dZ = Fn2286(m, z)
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
		aM = 1476
		goto c
	}
	bV = 0
	aK = base.B2i32(aJ&2 == bV)
	if aK == bV {
		aL = aK
		aM = 1477
		goto c
	}
	if aJ&4 != 0 {
		goto am
	}
	bW = 1479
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
	bW = 1478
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
func Fn3190(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, d, B, bk, bl, bm, bn, bo, aH, aI, aJ, bp int32
	var aK, aL, aM, cY, cZ, c0, c1, c2, c3, c4, i, c5, c6, bq, br, c7 int32
	var bs, aN, aO, aP, G, c8, c9, aQ, bt, aR, da, db, bu, bv, dc, U int32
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
	bu = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	U = bu
	Q = bv
	V = base.B2i32(bv < dc)
	W = aP + bu - 1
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
	df = Fn2517(m, H, 76, by, U, W)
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
	Fn2346(m, d, 25179641, 0)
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
	dx = Fn3209(m, ak, aW, aW)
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
	dD = Fn2549(m, d, am)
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
	dL = Fn3080(m, H, 119, ap, bV, bV, A, -9)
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
	ar = 25361218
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
	eg = Fn2364(m, at, ar, Z)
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
	em = Fn3080(m, a3, 192, au, a4, 0, a2, -7)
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
	eN = Fn3209(m, ax, n, S)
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
	eV = Fn2549(m, d, az)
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
	fa = Fn3080(m, H, 119, aC, af, 0, h, -9)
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
	aD = 25361165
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
	fF = Fn2364(m, aF, aD, ah)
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
	fL = Fn3080(m, bh, 192, aG, bi, 0, bg, -7)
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
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3099(m, R, c, y)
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
	S = 28485144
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1526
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
	cV = Fn2501(m, af, u)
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
	Fn3298(m, k, c, d, ar)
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
	Fn2346(m, k, 25372341, h)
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
func Fn3297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b1 = Fn3318(m, aX, q, ac, L)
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
	aY = Fn3214(m, q)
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1521
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	af = g + 4
	goto x
y:
	m.StepsLeft = c - 1
	ca = Fn2501(m, af, q)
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
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1457
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1458
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	ce = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(ce)
	ag = g + 4
	goto E
F:
	m.StepsLeft = c - 1
	cg = Fn2501(m, ag, q)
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
	cr = Fn2517(m, b, 20, Q, P, h)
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
	cC = Fn2517(m, b, 95, H, R, h)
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
	cK = Fn2517(m, b, 9, aA, aA, aA)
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
	Fn3082(m, d, q, h)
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
	bm = 28485144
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
	c4 = Fn2517(m, b, 95, X, Y, h)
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
func Fn3408(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bM = Fn2502(m, c)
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
	bU = Fn2517(m, b, 72, aG, f, aG)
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
	b3 = Fn3080(m, b, 118, aR, l, aR, 25404565, -1)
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
	b9 = Fn2517(m, b, 58, l, n, e)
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
	ck = Fn2517(m, b, 13, e, A, 0)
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
	cq = *(*int32)(unsafe.Add(a, uint32(D<<(uint(a9)%32))+uint32(_consts[19])))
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
	ct = Fn2517(m, b, K, f, J, e)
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
	cF = Fn2517(m, b, 71, bk, 2, 0)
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
	cP = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(bl-4))) = cP
	cQ = 255
	*(*uint8)(unsafe.Add(a, uint32(bl-19))) = uint8(cQ)
	goto aK
}
func Fn3559(m *base.Module, l0 int32, l1 int32) int32 {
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
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[21]))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[21]))))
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
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cj&255)+uint32(_consts[21]))))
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
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[21]))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[21]))))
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
	cG = 25311999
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
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[21]))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[21]))))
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
	cE = 25306244
aO:
	cF = cD
	cG = cE
	goto aE
aN:
	cE = 25306236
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
	Fn2274(m, g, h)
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
	ej = *(*int32)(unsafe.Add(a, _consts[22]))
	bj = base.B2i32(ej == 0)
	goto Q
R:
	if bj != 0 {
		cR = bj
		bQ = g
		goto X
	}
	el = *(*int32)(unsafe.Add(a, _consts[23]))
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
	eq = 28484728
	er = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = er - bP
	es = 28484764
	et = *(*int32)(unsafe.Add(a, _consts[25]))
	cP = et - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = cP
	cQ = cP
	goto W
Y:
	ev = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bR = 25262182
aS:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	bm = ez
	bn = bR
	goto ad
aR:
	bR = 25314917
	goto aS
ae:
	cS = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	bS = bm
	bT = 25202241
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
	eU = Fn2364(m, bS, bT, ab)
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
	Fn3374(m, I, J)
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
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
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
	aq = 0
	at = z
	X = z
	a4 = z
	a5 = z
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
	I = aq
	L = X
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
	U = I
	aG = E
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
	aq = e6
	at = cf
	X = cg
	a4 = ch
	a5 = ci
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
	cz = Fn3713(m, K, J, D)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = c
		i = J
		j = au
		k = av
		p = aq
		l = K
		n = X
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
		U = aq
		aG = X
		goto e
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+136))
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	u = cG
	I = bZ
	L = base.B2i32(bZ <= 0)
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
	Fn2343(m, u, e)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cJ = m.G1
	if cJ == bj {
		h = c
		i = e
		j = u
		k = t
		p = I
		l = d
		n = L
		o = bj
		goto a
	}
	goto aU
F:
	m.StepsLeft = b - 1
	cL = Fn2344(m, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		h = c
		i = e
		j = u
		k = t
		p = I
		l = d
		n = L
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
		U = I
		aG = E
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
		p = I
		l = d
		n = E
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
	Fn2354(m, q, 7)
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
	e8 = Fn2335(m, F, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		h = c
		i = F
		j = N
		k = t
		p = U
		l = d
		n = G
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
	dB = Fn2476(m, F, bA, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bA {
		h = c
		i = F
		j = af
		k = t
		p = B
		l = d
		n = G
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
	dH = Fn2334(m, ag)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = c
		i = ag
		j = aH
		k = t
		p = B
		l = d
		n = G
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
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int64)(unsafe.Add(a, uint32(f)+136))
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
	Fn2343(m, v, f)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = c
		i = f
		j = O
		k = v
		p = C
		l = d
		n = y
		o = 7
		goto a
	}
	goto bg
aj:
	m.StepsLeft = b - 1
	dS = Fn2344(m, f)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = c
		i = f
		j = O
		k = v
		p = C
		l = d
		n = y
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
		p = C
		l = d
		n = y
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
	Fn2354(m, r, 7)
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
	fb = Fn2335(m, S, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = S
		i = R
		j = P
		k = Q
		p = V
		l = d
		n = y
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
	Fn3705(m, d, 25203669, x)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		h = aV
		i = ao
		j = P
		k = Q
		p = W
		l = d
		n = y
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
	eR = Fn2357(m, ap)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = ap
		i = aW
		j = aX
		k = T
		p = a2
		l = d
		n = y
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
	Fn3705(m, d, 25208805, aZ)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		h = aZ
		i = aW
		j = aX
		k = T
		p = a2
		l = d
		n = y
		o = 13
		goto a
	}
	goto aP
aQ:
	m.G0 = x + 32
	m.StepsLeft = b
	return H
}
func Fn3887(m *base.Module, l0 int32) int32 {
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
	cD = *(*int32)(unsafe.Add(a, _consts[27]))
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
	cG = Fn2280(m)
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
	cL = Fn2286(m, W)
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
	cU = Fn3898(m, c, z, aj, ak)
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
	cX = Fn3819(m, an, am, h, by)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	c9 = Fn2280(m)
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
	de = Fn2289(m, u, a3)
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
	bV = Fn3819(m, di, aT, aU, n+16)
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
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[28]))))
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[29]))))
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
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[30]))))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(az)+uint32(_consts[29]))))
	if uint32(c0+bz) <= uint32(c) {
		n = c
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[31]))))
	if bA&(c^bz)&1 != 0 {
		n = c
		goto i
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bA&254)+uint32(_consts[32]))))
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
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[33]))))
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
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[33]))))
	if uint32(int32(uint32(bD)>>3)+bD&7) < uint32(n) {
		N = n
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[34]))))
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
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[34]))))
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
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[28]))))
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
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[29]))))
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
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[30]))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+uint32(_consts[29]))))
	if uint32(di+b6) <= uint32(d) {
		o = d
		goto l
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[31]))))
	if b7&(d^b6)&1 != 0 {
		o = d
		goto l
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b7&254)+uint32(_consts[32]))))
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
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[33]))))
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
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[33]))))
	if uint32(int32(uint32(ca)>>3)+ca&7) < uint32(o) {
		V = o
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[34]))))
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
	dl = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[34]))))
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
func Fn4430(m *base.Module) {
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
	e4 = *(*int32)(unsafe.Add(a, _consts[35]))
	aV = e4
	goto L
M:
	bP = 0
	m.StepsLeft = b - 1
	e6 = Fn4414(m, 2, aV, bP, bP)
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
	fp = Fn5821(m, 16)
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
	fu = Fn5660(m, bW, aX)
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
	Fn4413(m, c)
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
	aw = 25187399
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
	f2 = Fn12725(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f3 = Fn4659(m)
	a = m.M
	b = m.StepsLeft
	b0 = f2
	b1 = f3
	goto bC
bD:
	dk = 0
	m.StepsLeft = b - 1
	f5 = Fn9993(m, aw, b0, b1, dk)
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
	dn = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn10742(m, a0, w, a1)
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
	gG = *(*int32)(unsafe.Add(a, _consts[37]))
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
	gJ = Fn10002(m, w)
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
	gL = Fn10966(m, a0, 2929, b6, b5)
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
	dB = *(*int32)(unsafe.Add(a, _consts[38]))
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
	b8 = Fn12744(m, hd, b7<<2)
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
	dC = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn5112(m, 25167408, dG)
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
	hp = 28510548
	*(*int32)(unsafe.Add(a, _consts[40])) = c
	*(*int32)(unsafe.Add(a, uint32(c+68))) = 2130
	dH = *(*int32)(unsafe.Add(a, _consts[40]))
	hq = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = hq | 131072
	hr = *(*int32)(unsafe.Add(a, _consts[40]))
	dI = hr + 94
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	dJ = hs | 16
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(dJ)
	ht = *(*int32)(unsafe.Add(a, _consts[40]))
	a5 = ht
	ca = dJ
	goto ad
ae:
	a6 = 0
	hv = m.G1
	if hv == 2 {
		goto cg
	}
	x = 25187404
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
	hN = *(*int32)(unsafe.Add(a, _consts[35]))
	a8 = hN
	goto cl
cm:
	cc = 0
	m.StepsLeft = b - 1
	hP = Fn4414(m, 2, a8, cc, cc)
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
	hT = Fn10031(m, 0)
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
	hX = Fn4412(m, i, O, dN)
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
	h1 = Fn9995(m, x)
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
	dR = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn10783(m, ba, a9, i)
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
	Fn11119(m, i)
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
	il = 28510556
	*(*int32)(unsafe.Add(a, _consts[36])) = bb
	dU = bb + 94
	im = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	dV = im | 16
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(dV)
	in = *(*int32)(unsafe.Add(a, _consts[36]))
	W = in
	ce = dV
	goto ah
ai:
	dW = 0
	ip = m.G1
	if ip == 2 {
		goto cK
	}
	bc = 25187404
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
	dY = 25404565
	if A == 0 {
		be = dY
		goto y
	}
	ch = dY
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5118(m, 25299301, 755, 25209483, 25342748)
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
	iL = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = iL
	iM = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(iM)
	bf = j + 4
	goto cW
cX:
	m.StepsLeft = b - 1
	iO = Fn9525(m, bf)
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
	iS = Fn9499(m, 28512048, bg, cj)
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
	Fn10611(m, W, W, q)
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
	i8 = *(*int32)(unsafe.Add(a, _consts[36]))
	bh = i8
	goto an
ao:
	bi = 0
	ja = m.G1
	if ja == 2 {
		goto c4
	}
	B = 25269234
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
	js = *(*int32)(unsafe.Add(a, _consts[35]))
	bk = js
	goto c9
da:
	cp = 0
	m.StepsLeft = b - 1
	ju = Fn4414(m, 2, bk, cp, cp)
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
	jy = Fn10031(m, 0)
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
	jC = Fn4412(m, k, X, d6)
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
	jG = Fn9995(m, B)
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
	ea = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn10783(m, bm, bl, k)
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
	Fn11119(m, k)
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
	*(*int32)(unsafe.Add(a, _consts[41])) = aG
	goto ar
as:
	bn = 0
	j0 = m.G1
	if j0 == 2 {
		goto dy
	}
	E = 25193086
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
	ki = *(*int32)(unsafe.Add(a, _consts[35]))
	bp = ki
	goto dD
dE:
	cs = 0
	m.StepsLeft = b - 1
	kk = Fn4414(m, 2, bp, cs, cs)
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
	ko = Fn10031(m, 0)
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
	ks = Fn4412(m, l, af, eg)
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
	kw = Fn9995(m, E)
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
	ek = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn10783(m, br, bq, l)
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
	Fn11119(m, l)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = cu
	kP = *(*int32)(unsafe.Add(a, _consts[41]))
	bs = kP
	goto av
aw:
	bt = 0
	kR = m.G1
	if kR == 2 {
		goto d2
	}
	H = 25181955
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
	k9 = *(*int32)(unsafe.Add(a, _consts[35]))
	bv = k9
	goto d7
d8:
	cw = 0
	m.StepsLeft = b - 1
	lb = Fn4414(m, 2, bv, cw, cw)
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
	lf = Fn10031(m, 0)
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
	lj = Fn4412(m, n, an, eq)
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
	ln = Fn9995(m, H)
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
	eu = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn10783(m, bx, bw, n)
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
	Fn11119(m, n)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = cy
	lG = *(*int32)(unsafe.Add(a, _consts[36]))
	aN = lG
	goto az
aA:
	m.StepsLeft = b - 1
	lI = Fn9994(m, 25187399, 11)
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
	lL = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn10742(m, bA, K, bB)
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
	l8 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	mb = Fn10002(m, K)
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
	md = Fn10966(m, bA, 2929, cC, cB)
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
	bD = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn5652(m, r, r)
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
	mv = *(*int32)(unsafe.Add(a, _consts[35]))
	eF = mv
	goto aN
aO:
	eG = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn5652(m, bF, s)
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
	eH = *(*int32)(unsafe.Add(a, _consts[36]))
	cJ = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn5652(m, bH, L)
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
	mF = *(*int32)(unsafe.Add(a, _consts[35]))
	eI = mF
	goto a1
a2:
	eJ = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn5652(m, bJ, t)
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
	eK = *(*int32)(unsafe.Add(a, _consts[40]))
	cQ = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn5652(m, bL, aQ)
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
	eL = *(*int32)(unsafe.Add(a, _consts[42]))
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
	mT = Fn4432(m, bN)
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
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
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
	bS = Fn4521(m, P, Q)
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
	bY = Fn4521(m, S, R)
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
		B = 28510580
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
	aW = 28512092
a5:
	A = aV
	B = aW
	goto d
a3:
	A = c
	B = 28510576
	goto d
a2:
	A = c
	B = 28510572
	goto d
a4:
	aW = 28510508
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
	b4 = Fn4515(m, r, k, q)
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
	ca = Fn4515(m, r, k, q)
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
	ch = Fn4515(m, r, k, q)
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
	co = Fn4521(m, U, q)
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
	cr = Fn4515(m, r, E, V)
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
	cx = Fn7644(m, e, X)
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
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	cX = *(*int32)(unsafe.Add(a, _consts[16]))
	if ba == cX {
		aB = x
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, _consts[44]))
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
	c0 = Fn10880(m, w, bc)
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
	dg = *(*int32)(unsafe.Add(a, _consts[45]))
	ae = dg
	goto ar
as:
	bh = 0
	m.StepsLeft = b - 1
	di = Fn10882(m, e, ae, bh, bh)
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
	Fn7432(m, ai, aj, bm)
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
	dK = Fn10882(m, aI, aG, aJ, v)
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
		H = 28510580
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
	br = 28512092
bL:
	H = br
	goto e
bJ:
	H = 28510576
	goto e
bI:
	H = 28510572
	goto e
bK:
	br = 28510508
	goto bL
aB:
	m.StepsLeft = b - 1
	d2 = Fn4521(m, I, e)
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
	d8 = Fn4515(m, s, o, J)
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
	ee = Fn4515(m, s, o, K)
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
	el = Fn4515(m, s, o, L)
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
	es = Fn4521(m, ao, an)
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
	ev = Fn4515(m, s, ap, aq)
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
func Fn4696(m *base.Module) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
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
	ai = Fn9417(m, 27867968, h)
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
	*(*int32)(unsafe.Add(a, _consts[46])) = k
	goto X
m:
	ay = *(*int32)(unsafe.Add(a, _consts[47]))
	i = ay
	goto n
o:
	m.StepsLeft = b - 1
	aA = Fn4616(m, 28498988, 0, i, 27894064)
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
	aD = *(*int32)(unsafe.Add(a, _consts[48]))
	j = aD
	goto r
s:
	x = 1
	m.StepsLeft = b - 1
	aF = Fn4616(m, 28498988, x, j, 28363488)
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
	aI = *(*int32)(unsafe.Add(a, _consts[49]))
	f = aI
	goto v
w:
	m.StepsLeft = b - 1
	aK = Fn4616(m, 28498988, 2, f, 27894140)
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
	aN = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[55])) = aP
	goto z
A:
	m.StepsLeft = b - 1
	aR = Fn4616(m, 28498988, 3, 25325866, 0)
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
	aU = Fn4616(m, 28498988, 4, 25321360, 0)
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
	aX = Fn4616(m, 28498988, 5, 25325883, 0)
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
	a0 = Fn4616(m, 28498988, 6, 25321377, 0)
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
	a3 = Fn4616(m, 28498988, 7, 25337757, 0)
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
	a6 = Fn4616(m, 28498988, 8, 25339815, 0)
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
	a9 = Fn4616(m, 28498988, 9, 25328330, 0)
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
	bc = Fn4616(m, 28498988, 10, 25313254, 0)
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
	bf = Fn4616(m, 28498988, 11, 25317699, 0)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = 12
	goto T
}
func Fn4847(m *base.Module, l0 int32, l1 int32) {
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
	c4 = Fn11081(m, aa)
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
	Fn4848(m, G, c)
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
	dx = Fn10915(m, ah, aS, aT, aU, bF)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[57]))
	al = d8
	am = bQ ^ S - bQ
	goto bn
bo:
	a3 = 1
	m.StepsLeft = b - 1
	ea = Fn4220(m, al, a3, a3)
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
	er = Fn4294(m, an, ao)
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
	ev = Fn4294(m, ap, aq)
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
	eB = Fn8667(m, at, T)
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
	eW = Fn7471(m, ax, ba)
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
	fc = Fn8667(m, w, v)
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
	Fn5144(m, e, 25187822)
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
	hs = Fn4279(m, e)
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
	ht = Fn7691(m, e)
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
	Fn5144(m, e, 25187822)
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
	fO = Fn7668(m, e, cn, 25187822, 3505)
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
	Fn4848(m, D, f)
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
	gn = Fn7471(m, aC, bk)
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
	gF = Fn8667(m, O, x)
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
	g1 = Fn10915(m, aH, bm, bn, bo, cB)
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
func Fn5045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dP = Fn5043(m, aw, g)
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
	dU = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bV = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bV
	a6 = bV
	a7 = a5
	goto aL
aM:
	bX = 0
	m.StepsLeft = b - 1
	ef = Fn10895(m, a6, a4, aB, bX)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b5
	bc = b5
	bd = bb
	goto aV
aW:
	b7 = 0
	m.StepsLeft = b - 1
	eO = Fn10895(m, bc, ba, aE, b7)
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
	fk = Fn5648(m, ce, 20506, 16)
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
	an = 2496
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
	fW = Fn8096(m, an, bm, cj, -1)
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
	ck = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = ck
	bs = ao + 8
	bt = ck
	goto bl
bm:
	m.StepsLeft = b - 1
	f0 = Fn11089(m, 5054, bs, br, bt)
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
	gz = Fn7671(m, S, 7, 25170098, 3361)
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
	gY = *(*int32)(unsafe.Add(a, _consts[59]))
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
	hf = Fn10690(m, aR, bx, 2)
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
	hN = Fn4015(m, aT, aU)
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
	Fn5652(m, j, ab)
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
	h7 = Fn5041(m, j, P, V, aa, ay)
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
	Fn5652(m, ah, ai)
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
func Fn5712(m *base.Module, l0 int32, l1 int32) {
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
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
	dB = Fn5834(m, R, 256, b)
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
	dG = Fn5834(m, G, 256, S)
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
	aq = 25353916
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
	Fn5110(m, aq, U)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = c - 1
	Fn5113(m)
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
	o = Fn12744(m, z, b2)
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
	Fn5755(m, Y, f)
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
	eN = *(*int32)(unsafe.Add(a, _consts[61]))
	aJ = eN
	aK = aa
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn5082(m, aJ, 25350337, aK)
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
	fj = *(*int32)(unsafe.Add(a, _consts[61]))
	aQ = fj
	aR = ac
	goto a1
a2:
	m.StepsLeft = c - 1
	Fn5082(m, aQ, 25350293, aR)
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
	aS = 25291603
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
	Fn5110(m, aS, ad)
	a = m.M
	c = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bh
	}
	goto be
bf:
	m.StepsLeft = c - 1
	Fn5113(m)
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
func Fn5918(m *base.Module, l0 int32) {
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
	aB = *(*int32)(unsafe.Add(a, _consts[38]))
	if aB != 0 {
		goto K
	}
	bT = m.G0
	v = bT - 16
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	aC = *(*int32)(unsafe.Add(a, _consts[38]))
	if aC != 0 {
		K = aC
		goto h
	}
	m.StepsLeft = b - 1
	aD = Fn11141(m)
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
	aG = *(*int32)(unsafe.Add(a, _consts[38]))
	if aG != 0 {
		L = aG
		goto i
	}
	m.StepsLeft = b - 1
	aH = Fn11141(m)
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
	Fn10081(m, w+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w+44))) = L
	goto M
t:
	m.StepsLeft = b - 1
	Fn5930(m, c)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[38]))
	if b2 != 0 {
		O = j
		P = x
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn10100(m, h, aO)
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
	Fn10082(m, h+40)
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
	Fn5931(m, c, B)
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
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ae = 25287296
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
	Fn5110(m, ae, E)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ax
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5113(m)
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
	ai = 25287296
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
	Fn5110(m, ai, L)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aL
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5113(m)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	W = Fn12744(m, dv, V<<3)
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
	X = *(*int32)(unsafe.Add(a, _consts[39]))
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
	ba = *(*int32)(unsafe.Add(a, _consts[63]))
	dC = base.B2i32(ba == 0)
	if ba == 0 {
		aw = Y
		bk = dC
		bl = aq
		goto ab
	}
	goto aQ
aR:
	dE = *(*int32)(unsafe.Add(a, _consts[37]))
	bb = dE + 616
	dF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dF != 0 {
		bc = bb
		goto aU
	}
	goto aS
aT:
	dG = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn5110(m, av, Z)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto bb
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5113(m)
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
	en = Fn9434(m, az, aA, aB)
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
	bs = *(*int32)(unsafe.Add(a, _consts[38]))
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
	es = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	aD = *(*int32)(unsafe.Add(a, _consts[39]))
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
	er = *(*int32)(unsafe.Add(a, _consts[63]))
	if er == 0 {
		goto bm
	}
	goto bf
bg:
	et = *(*int32)(unsafe.Add(a, _consts[37]))
	bu = et + 616
	eu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if eu != 0 {
		bv = bu
		goto bj
	}
	goto bh
bi:
	ev = *(*int32)(unsafe.Add(a, _consts[37]))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+32)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+328)))
	bw = ex
	goto bk
al:
	m.G0 = e + 32
	m.StepsLeft = b
	return i
}
func Fn6006(m *base.Module, l0 int32) int32 {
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
	bp = 27753920
ap:
	bq = V
	br = j + 4
	W = bp
	goto o
ao:
	bp = 27753808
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
	dj = *(*int32)(unsafe.Add(a, _consts[64]))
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
	dl = Fn5980(m, q, 2918)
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
	dv = Fn9415(m, D, W, ag)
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
	dA = Fn9415(m, ai, W, aj)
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
	Fn9439(m, an, G, ao, am)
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
	dP = *(*int32)(unsafe.Add(a, _consts[65]))
	aw = dP
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5082(m, aw, 25231608, 0)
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
func Fn6131(m *base.Module, l0 int32) int32 {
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
	b2 = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = b2
	es = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	m.StepsLeft = b - 1
	et = Fn10829(m, es)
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
	b3 = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b3
	ew = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	m.StepsLeft = b - 1
	b4 = Fn10853(m, ew)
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
	ez = Fn10002(m, ah)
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
	bf = 3076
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
	eU = Fn5293(m)
	a = m.M
	b = m.StepsLeft
	bg = eU
	goto ba
bb:
	m.StepsLeft = b - 1
	eW = Fn4916(m, ak, bc, bd, be, bf, bg)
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
	fu = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	fv = Fn5801(m, 24)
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
	fy = Fn5648(m, Z, 8199, 24)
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
	cm = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cm
	ar = cm
	goto bq
br:
	m.StepsLeft = b - 1
	fD = Fn5647(m, ar, aq, 7, 24)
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
	fH = Fn5745(m, 0, 4)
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
	gc = Fn4661(m)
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
	gf = *(*int32)(unsafe.Add(a, _consts[56]))
	if gf <= cx {
		bv = 0
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cx<<4)+uint32(_consts[50])))
	bv = gg
i:
	cz = bv
	goto h
H:
	gt = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cE = *(*int32)(unsafe.Add(a, _consts[37]))
	cF = *(*int32)(unsafe.Add(a, _consts[38]))
	if cF != 0 {
		aw = cF
		goto l
	}
	m.StepsLeft = b - 1
	cG = Fn11141(m)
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
	cN = *(*int32)(unsafe.Add(a, _consts[38]))
	if cN != 0 {
		bx = cN
		goto m
	}
	m.StepsLeft = b - 1
	cO = Fn11141(m)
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
	Fn11485(m, by, ay, bz, bz, av)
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
	cT = *(*int32)(unsafe.Add(a, _consts[67]))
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
	cZ = Fn12717(m, x, cY)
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
	ht = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	hu = Fn4625(m)
	a = m.M
	b = m.StepsLeft
	bE = ht
	bF = hu
	goto b6
b7:
	m.StepsLeft = b - 1
	hw = Fn9521(m, bE, aF, bD, bF)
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
	hK = Fn4030(m, c, aH)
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
	h5 = *(*int32)(unsafe.Add(a, _consts[61]))
	aN = h5
	goto cg
ch:
	c7 = 0
	m.StepsLeft = b - 1
	Fn5082(m, aN, 25235345, c7)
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
	ia = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	ib = Fn12725(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ic = Fn4625(m)
	a = m.M
	b = m.StepsLeft
	bK = ib
	bL = ic
	bM = ia
	goto cm
cn:
	m.StepsLeft = b - 1
	ie = Fn9521(m, bM, ad, bK, bL)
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
	it = Fn4030(m, c, aP)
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
	ix = *(*int32)(unsafe.Add(a, _consts[38]))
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
	B = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn10100(m, B, dp)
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
	Fn10082(m, B+40)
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
	iI = Fn8110(m)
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
	iR = Fn11083(m, 2, v)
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
	ji = Fn4012(m, 2, a1)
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
	jw = Fn11081(m, a2)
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
	jC = Fn6071(m, a5, T)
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
	Fn5652(m, c, U)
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
func Fn6290(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bC, bD, bE, bF, bG, bH, bI, c, bJ, bK, ay, K, bL, bM, az, bN int32
	var bO, aA, bP, bQ, bR, bS, aB, bT, bU, bV, bW, bX, bY, bZ, L, b0 int32
	var b1, b2, b3, b4, b5, b6, j, b7, aC, aD, b8, b9, o, ca, cb, cc int32
	var aE, cd, p, ce, cf, cg, ch, q, ci, cj, ck, cl, N, cm, cn, r int32
	var s, co, cp, cq, cr, cs, aF, ct, cu, cv, cw, cx, cy, cz, aG, cA int32
	var cB, cC, cD, cE, cF, cG, O, cH, cI, cJ, cK, cL, cM, cN, t, cO int32
	var aH, cP, cQ, u, cR, cS, cT, aI, cU, P, cV, cW, cX, Q, R, cY int32
	var cZ, c0, c1, c2, aJ, c3, c4, c5, c6, c7, c8, c9, S, da, db, dc int32
	var dd, de, aK, df, dg, aL, aM, dh, di, dj, dk, dl, dm, dn, k, do int32
	var dp, aN, dq, dr, g, v, ds, aO, dt, du, h, dv, dw, dx, aP, dy int32
	var dz, dA, dB, w, dC, dD, dE, T, dF, dG, x, y, z, dH, dI, dJ int32
	var dK, dL, dM, aQ, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, aR, d4, d5, d6, d7, d8, d9, ea, eb, aS, aT int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, U, em, en, eo, ep, eq int32
	var aU, er, es, V, aV, et, eu, ev, ew, ex, ey, ez, W, eA, eB, X int32
	var eC, aW, eD, eE, Y, eF, Z, eG, aX, aY, eH, eI, eJ, eK, eL, eM int32
	var aZ, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, a0, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, a1, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var a2, fg, fh, fi, fj, fk, fl, fm, a3, fn, fo, fp, fq, fr, fs, ft int32
	var a4, fu, e, fv, fw, fx, fy, fz, fA, fB, aa, ab, fC, a5, fD, fE int32
	var a6, fF, fG, fH, fI, fJ, fK, a7, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, a8, f0, f1, f2, f3, f4, f5, f6, ac int32
	var f7, f8, f9, ga, gb, gc, gd, l, ge, a9, gf, gg, n, gh, gi, gj int32
	var ba, gk, i, gl, gm, gn, gp, gq, gr, bb, gs, A, B, gt, gu, gv int32
	var gw, gx, bc, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var bd, gL, gM, gN, gO, gP, gQ, gR, ad, gS, gT, gU, gV, gW, gX, gY int32
	var C, gZ, be, g0, g1, D, g2, g3, g4, bf, g5, ae, g6, g7, g8, af int32
	var ag, g9, ha, hb, hc, hd, bg, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var ah, hn, ho, hp, hq, hr, bh, hs, ht, ai, bi, hu, hv, hw, hx, hy int32
	var hz, hA, aj, hB, hC, ak, hD, bj, hE, hF, al, hG, hH, bk, hI, bl int32
	var bm, hJ, hK, hL, hM, hN, hO, bn, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, bo, h2, h3, h4, h5, h6, h7, h8, h9, bp, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int32
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, bq, iJ, iK, iL, iM, iN, iO, iP, am, iQ, iR, iS, iT, iU, iV int32
	var iW, E, iX, iY, br, iZ, i0, F, i1, i2, i3, bs, i4, an, i5, i6 int32
	var i7, ao, ap, i8, i9, ja, jb, jc, bt, jd, je, jf, jg, jh, ji, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, bu, js, jt, ju, jv, jw, jx, jy int32
	var jz, bv, jA, jB, jC, jD, jE, jF, jG, jH, aq, jI, jJ, jK, jL, jM int32
	var bw, jN, jO, bx, ar, jP, jQ, jR, jS, jT, jU, jV, G, jW, jX, H int32
	var jY, by, jZ, j0, f, j1, I, j2, bz, j3, as, at, j4, bA, j5, J int32
	var j6, j7, au, j8, j9, av, aw, ax, ka, kb, kc, kd, ke, kf, bB, kg int32
	var kh, ki, kj, kk, kl, km, d, kn, ko, kp, kq, kr int32
	_, _, _ = cj, ck, hH
	bC = m.G1
	if bC == 2 {
		goto z
	}
	c = 0
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
C:
	bM = m.G1
	az = 0
	if base.B2i32(bM == az)|base.B2i32(c == az) != 0 {
		goto D
	}
E:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(c == 1) != 0 {
		goto F
	}
G:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(c == 2) != 0 {
		goto H
	}
I:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(c == 3) != 0 {
		goto J
	}
K:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(c == 4) != 0 {
		goto L
	}
M:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
O:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 6) != 0 {
		goto P
	}
Q:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(c == 7) != 0 {
		goto R
	}
S:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 8) != 0 {
		goto T
	}
U:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(c == 9) != 0 {
		goto V
	}
W:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(c == 10) != 0 {
		goto X
	}
Y:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(c == 11) != 0 {
		goto Z
	}
aa:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(c == 12) != 0 {
		goto ab
	}
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(c == 13) != 0 {
		goto ad
	}
ae:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(c == 14) != 0 {
		goto af
	}
ag:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 15) != 0 {
		goto ah
	}
ai:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(c == 16) != 0 {
		goto aj
	}
ak:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 17) != 0 {
		goto al
	}
am:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(c == 18) != 0 {
		goto an
	}
ao:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 19) != 0 {
		goto ap
	}
aq:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(c == 20) != 0 {
		goto ar
	}
as:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(c == 21) != 0 {
		goto at
	}
au:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 22) != 0 {
		goto av
	}
aw:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(c == 23) != 0 {
		goto ax
	}
ay:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 24) != 0 {
		goto az
	}
aA:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(c == 25) != 0 {
		goto aB
	}
aC:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 26) != 0 {
		goto aD
	}
aE:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(c == 27) != 0 {
		goto aF
	}
aG:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(c == 28) != 0 {
		goto aH
	}
aI:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(c == 29) != 0 {
		goto aJ
	}
aK:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(c == 30) != 0 {
		goto aL
	}
aM:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(c == 31) != 0 {
		goto aN
	}
aO:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(c == 32) != 0 {
		goto aP
	}
aQ:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(c == 33) != 0 {
		goto aR
	}
aS:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(c == 34) != 0 {
		goto aT
	}
aU:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(c == 35) != 0 {
		goto aV
	}
aW:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(c == 36) != 0 {
		goto aX
	}
aY:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(c == 37) != 0 {
		goto aZ
	}
a0:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(c == 38) != 0 {
		goto a1
	}
a2:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(c == 39) != 0 {
		goto a3
	}
a4:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c == 40) != 0 {
		goto a5
	}
a6:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(c == 41) != 0 {
		goto a7
	}
a8:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 42) != 0 {
		goto a9
	}
ba:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(c == 43) != 0 {
		goto bb
	}
bc:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(c == 44) != 0 {
		goto bd
	}
be:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(c == 45) != 0 {
		goto bf
	}
bg:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(c == 46) != 0 {
		goto bh
	}
bi:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(c == 47) != 0 {
		goto bj
	}
bk:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 48) != 0 {
		goto bl
	}
bm:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(c == 49) != 0 {
		goto bn
	}
bo:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(c == 50) != 0 {
		goto bp
	}
bq:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(c == 51) != 0 {
		goto br
	}
bs:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(c == 52) != 0 {
		goto bt
	}
bu:
	jn = m.G1
	if jn != 0 {
	}
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(c == 53) != 0 {
		goto bv
	}
bw:
	jq = m.G1
	if jq != 0 {
	}
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(c == 54) != 0 {
		goto bx
	}
by:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(c == 55) != 0 {
		goto bz
	}
bA:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(c == 56) != 0 {
		goto bB
	}
bC:
	km = m.G1
	if km != 0 {
	}
bD:
	m.StepsLeft = b
	return
a:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = d
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	m.StepsLeft = b
	return
z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	c = bI
	goto A
B:
	bK = m.G0
	ay = 16
	K = bK - ay
	m.G0 = K
	m.StepsLeft = b - 1
	bL = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bL
	m.G0 = K + ay
	goto C
D:
	m.StepsLeft = b - 1
	Fn8561(m)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		d = 0
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn4696(m)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bP = m.G1
	if bP == aA {
		d = aA
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn9975(m)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		d = 2
		goto a
	}
	goto I
J:
	aB = 0
	bT = m.G1
	if bT == 2 {
		goto bE
	}
	L = aB
bF:
	b0 = m.G1
	if b0 == 2 {
		goto bG
	}
	j = aB
bH:
	b7 = m.G1
	aC = 0
	if base.B2i32(b7 == aC)|base.B2i32(j == aC) != 0 {
		goto bI
	}
	o = L
bJ:
	ca = m.G1
	if ca == 0 {
		goto bK
	}
bL:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 1) != 0 {
		goto bM
	}
	p = o
bN:
	ce = m.G1
	if ce == 0 {
		goto bO
	}
bP:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 2) != 0 {
		goto bQ
	}
	q = p
bR:
	ci = m.G1
	if ci == 0 {
		goto bS
	}
	N = q
bT:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 3) != 0 {
		goto bU
	}
j:
	cy = m.G1
	if cy == 1 {
		d = 3
		goto a
	}
	goto K
bE:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	L = bZ
	goto bF
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = s
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aF
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = r
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aF
	goto j
bG:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	j = b6
	goto bH
bI:
	aD = 0
	m.StepsLeft = b - 1
	b8 = Fn10031(m, aD)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		r = L
		s = aD
		goto b
	}
	o = b8
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, _consts[68])) = o
	goto bL
bM:
	m.StepsLeft = b - 1
	cc = Fn9420(m)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cd = m.G1
	if cd == aE {
		r = o
		s = aE
		goto b
	}
	p = cc
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[69])) = p
	goto bP
bQ:
	m.StepsLeft = b - 1
	cg = Fn6058(m)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		r = p
		s = 2
		goto b
	}
	q = cg
	goto bR
bS:
	cj = 28512588
	*(*int32)(unsafe.Add(a, _consts[70])) = q
	m.StepsLeft = b - 1
	ck = Fn7616(m, q)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, _consts[70]))
	N = cl
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn11119(m, N)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = N
		s = 3
		goto b
	}
	goto j
L:
	aG = 0
	cA = m.G1
	if cA == 2 {
		goto bV
	}
	O = aG
bW:
	cH = m.G1
	if cH == 2 {
		goto bX
	}
	t = aG
bY:
	cO = m.G1
	aH = 0
	if base.B2i32(cO == aH)|base.B2i32(t == aH) != 0 {
		goto bZ
	}
	u = O
b0:
	cR = m.G1
	if cR == 0 {
		goto b1
	}
b2:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(t == 1) != 0 {
		goto b3
	}
	P = u
b4:
	cV = m.G1
	if cV == 0 {
		goto b5
	}
b6:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(t == 2) != 0 {
		goto b7
	}
k:
	c8 = m.G1
	if c8 == 1 {
		d = 4
		goto a
	}
	goto M
bV:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	O = cG
	goto bW
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = R
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + aJ
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Q
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + aJ
	goto k
bX:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	t = cN
	goto bY
bZ:
	m.StepsLeft = b - 1
	cP = Fn9994(m, 25252521, 3)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		Q = O
		R = 0
		goto e
	}
	u = cP
	goto b0
b1:
	*(*int32)(unsafe.Add(a, _consts[71])) = u
	goto b2
b3:
	m.StepsLeft = b - 1
	cT = Fn9994(m, 25186242, 29)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cU = m.G1
	if cU == aI {
		Q = u
		R = aI
		goto e
	}
	P = cT
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[72])) = P
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn7699(m)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		Q = P
		R = 2
		goto e
	}
	goto k
N:
	S = 0
	da = m.G1
	if da == 2 {
		goto b8
	}
	aL = S
	aM = S
b9:
	dh = m.G1
	if dh == 2 {
		goto ca
	}
	k = S
cb:
	do = m.G1
	if do == 0 {
		goto cc
	}
	g = aL
	v = aM
cd:
	ds = m.G1
	aO = 0
	if base.B2i32(ds == aO)|base.B2i32(k == aO) != 0 {
		goto ce
	}
	h = v
cf:
	dv = m.G1
	if dv == 0 {
		goto cg
	}
ch:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(k == 1) != 0 {
		goto ci
	}
cj:
	dz = m.G1
	if dz == 0 {
		goto ck
	}
	w = g
cl:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 2) != 0 {
		goto cm
	}
	T = w
cn:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 3) != 0 {
		goto co
	}
l:
	dQ = m.G1
	if dQ == 1 {
		d = 5
		goto a
	}
	goto O
b8:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aK)))
	dg = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = df
	aM = dg
	goto b9
c:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = z
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = x
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = y
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	goto l
ca:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	k = dn
	goto cb
cc:
	dp = *(*int32)(unsafe.Add(a, _consts[37]))
	aN = dp + 228
	m.StepsLeft = b - 1
	dq = Fn4345(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN))) = dq
	dr = *(*int32)(unsafe.Add(a, _consts[36]))
	g = aN
	v = dr
	goto cd
ce:
	m.StepsLeft = b - 1
	dt = Fn7637(m, v)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		x = g
		y = v
		z = 0
		goto c
	}
	h = dt
	goto cf
cg:
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(dw+8))) = h
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn4492(m, h, 25200317, 5098, 0)
	a = m.M
	b = m.StepsLeft
	aP = 1
	dy = m.G1
	if dy == aP {
		x = g
		y = h
		z = aP
		goto c
	}
	goto cj
ck:
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+8)))
	w = dB
	goto cl
cm:
	m.StepsLeft = b - 1
	dD = Fn4483(m, w)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		x = w
		y = h
		z = 2
		goto c
	}
	T = dD
	goto cn
co:
	m.StepsLeft = b - 1
	Fn4495(m, T, 25186328, 25200317)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		x = T
		y = h
		z = 3
		goto c
	}
	goto l
P:
	m.StepsLeft = b - 1
	Fn4672(m)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = 6
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4505(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		d = 7
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4705(m)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		d = 8
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn9716(m)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		d = 9
		goto a
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5152(m)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		d = 10
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5315(m)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		d = 11
		goto a
	}
	goto aa
ab:
	aR = 0
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto cp
	}
	aS = aR
cq:
	if base.B2i32(d4 == aR)|base.B2i32(aS == 0) != 0 {
		goto cr
	}
m:
	ei = m.G1
	if ei == 1 {
		d = 12
		goto a
	}
	goto ac
cs:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aT
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	goto m
cp:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aS = eb
	goto cq
cr:
	aT = 0
	m.StepsLeft = b - 1
	Fn4494(m, 25182977, 2594, aT)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto cs
	}
	goto m
ad:
	m.StepsLeft = b - 1
	Fn7523(m)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		d = 13
		goto a
	}
	goto ae
af:
	U = 0
	em = m.G1
	if em == 2 {
		goto ct
	}
	V = U
	aV = U
cu:
	et = m.G1
	if et == 2 {
		goto cv
	}
	W = U
cw:
	eA = m.G1
	if eA == 0 {
		goto cx
	}
	X = aV
cy:
	eC = m.G1
	aW = 0
	if base.B2i32(eC == aW)|base.B2i32(W == aW) != 0 {
		goto cz
	}
	Y = V
cA:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(W == 1) != 0 {
		goto cB
	}
n:
	eQ = m.G1
	if eQ == 1 {
		d = 14
		goto a
	}
	goto ag
ct:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(aU)))
	es = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	V = es
	aV = er
	goto cu
o:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aY
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = X
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	goto n
cv:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	W = ez
	goto cw
cx:
	eB = *(*int32)(unsafe.Add(a, _consts[57]))
	X = eB
	goto cy
cz:
	m.StepsLeft = b - 1
	eD = Fn9994(m, 25279023, 6)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		aX = V
		aY = 0
		goto o
	}
	Y = eD
	goto cA
cB:
	Z = 1
	m.StepsLeft = b - 1
	Fn4484(m, X, Y, 2091, Z)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == Z {
		aX = Y
		aY = Z
		goto o
	}
	goto n
ah:
	m.StepsLeft = b - 1
	Fn5230(m)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		d = 15
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4094(m)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		d = 16
		goto a
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn6075(m)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		d = 17
		goto a
	}
	goto am
an:
	a0 = 0
	eY = m.G1
	eZ = m.G1
	if eZ == 2 {
		goto cC
	}
	a1 = a0
cD:
	if base.B2i32(eY == a0)|base.B2i32(a1 == 0) != 0 {
		goto cE
	}
p:
	fc = m.G1
	if fc == 1 {
		d = 18
		goto a
	}
	goto ao
cF:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	goto p
cC:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	a1 = e5
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn9945(m)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto cF
	}
	goto p
ap:
	m.StepsLeft = b - 1
	Fn8829(m)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		d = 19
		goto a
	}
	goto aq
ar:
	a2 = 0
	fg = m.G1
	if fg == 2 {
		goto cG
	}
	a3 = a2
cH:
	fn = m.G1
	if fn == 2 {
		goto cI
	}
	a4 = a2
cJ:
	fu = m.G1
	if fu == 0 {
		goto cK
	}
	ab = a3
cL:
	fC = m.G1
	a5 = 0
	if base.B2i32(fC == a5)|base.B2i32(a4 == a5) != 0 {
		goto cM
	}
	a6 = ab
cN:
	fF = m.G1
	if fF == 0 {
		goto cO
	}
q:
	fQ = m.G1
	if fQ == 1 {
		d = 20
		goto a
	}
	goto as
cG:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	a3 = fm
	goto cH
cP:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + a7
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ab
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + a7
	goto q
cI:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	a4 = ft
	goto cJ
cK:
	base.MemoryFill(m, int32(28510592), int32(255), int32(256))
	e = 3
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))))
	fw = e - 3
	*(*uint8)(unsafe.Add(a, uint32(fv)+uint32(_consts[74]))) = uint8(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))))
	fy = e - 2
	*(*uint8)(unsafe.Add(a, uint32(fx)+uint32(_consts[74]))) = uint8(fy)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	fA = e - 1
	*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[74]))) = uint8(fA)
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[74]))) = uint8(e)
	aa = e + 4
	if aa != 67 {
		e = aa
		goto cQ
	}
	ab = aa
	goto cL
cM:
	m.StepsLeft = b - 1
	fD = Fn10005(m)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto cP
	}
	a6 = fD
	goto cN
cO:
	*(*int32)(unsafe.Add(a, _consts[78])) = a6
	goto q
at:
	m.StepsLeft = b - 1
	Fn10540(m)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = 21
		goto a
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn7303(m)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		d = 22
		goto a
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn8605(m)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		d = 23
		goto a
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn6411(m)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		d = 24
		goto a
	}
	goto aA
aB:
	a8 = 0
	f0 = m.G1
	if f0 == 2 {
		goto cR
	}
	ac = a8
cS:
	f7 = m.G1
	if f7 == 2 {
		goto cT
	}
	l = a8
cU:
	ge = m.G1
	a9 = 0
	if base.B2i32(ge == a9)|base.B2i32(l == a9) != 0 {
		goto cV
	}
	n = ac
cW:
	gh = m.G1
	if gh == 0 {
		goto cX
	}
cY:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(l == 1) != 0 {
		goto cZ
	}
	i = n
c0:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(l == 2) != 0 {
		goto c1
	}
c2:
	gn = m.G1
	if gn == 0 {
		goto c3
	}
c4:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(l == 3) != 0 {
		goto c5
	}
	bb = i
c6:
	gs = m.G1
	if gs == 0 {
		goto c7
	}
r:
	gD = m.G1
	if gD == 1 {
		d = 25
		goto a
	}
	goto aC
cR:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	ac = f6
	goto cS
d:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = B
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + bc
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = A
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + bc
	goto r
cT:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	l = gd
	goto cU
cV:
	m.StepsLeft = b - 1
	gf = Fn6060(m)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		A = ac
		B = 0
		goto d
	}
	n = gf
	goto cW
cX:
	*(*int32)(unsafe.Add(a, _consts[79])) = n
	goto cY
cZ:
	m.StepsLeft = b - 1
	gj = Fn5655(m, 0, n, 27761720)
	a = m.M
	b = m.StepsLeft
	ba = 1
	gk = m.G1
	if gk == ba {
		A = n
		B = ba
		goto d
	}
	i = gj
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn11119(m, i)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		A = i
		B = 2
		goto d
	}
	goto c2
c3:
	*(*int32)(unsafe.Add(a, _consts[80])) = i
	goto c4
c5:
	m.StepsLeft = b - 1
	gq = Fn9994(m, 25302874, 15)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		A = i
		B = 3
		goto d
	}
	bb = gq
	goto c6
c7:
	*(*int32)(unsafe.Add(a, _consts[81])) = bb
	goto r
aD:
	m.StepsLeft = b - 1
	Fn6672(m)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		d = 26
		goto a
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5360(m)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		d = 27
		goto a
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn10392(m)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		d = 28
		goto a
	}
	goto aI
aJ:
	bd = 0
	gL = m.G1
	if gL == 2 {
		goto c8
	}
	ad = bd
c9:
	gS = m.G1
	if gS == 2 {
		goto da
	}
	C = bd
db:
	gZ = m.G1
	be = 0
	if base.B2i32(gZ == be)|base.B2i32(C == be) != 0 {
		goto dc
	}
	D = ad
dd:
	g2 = m.G1
	if g2 == 0 {
		goto de
	}
df:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(C == 1) != 0 {
		goto dg
	}
	ae = D
dh:
	g6 = m.G1
	if g6 == 0 {
		goto di
	}
dj:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(C == 2) != 0 {
		goto dk
	}
s:
	hj = m.G1
	if hj == 1 {
		d = 29
		goto a
	}
	goto aK
c8:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	ad = gR
	goto c9
f:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = ag
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + bg
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = af
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + bg
	goto s
da:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	C = gY
	goto db
dc:
	m.StepsLeft = b - 1
	g0 = Fn9995(m, 25283546)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		af = ad
		ag = 0
		goto f
	}
	D = g0
	goto dd
de:
	*(*int32)(unsafe.Add(a, _consts[82])) = D
	goto df
dg:
	m.StepsLeft = b - 1
	g4 = Fn9995(m, 25197768)
	a = m.M
	b = m.StepsLeft
	bf = 1
	g5 = m.G1
	if g5 == bf {
		af = D
		ag = bf
		goto f
	}
	ae = g4
	goto dh
di:
	*(*int32)(unsafe.Add(a, _consts[83])) = ae
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn8563(m)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		af = ae
		ag = 2
		goto f
	}
	goto s
aL:
	m.StepsLeft = b - 1
	Fn7277(m)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		d = 30
		goto a
	}
	goto aM
aN:
	ah = 0
	hn = m.G1
	if hn == 2 {
		goto dl
	}
	ai = ah
	bi = ah
dm:
	hu = m.G1
	if hu == 2 {
		goto dn
	}
	aj = ah
do:
	hB = m.G1
	if hB == 0 {
		goto dp
	}
	ak = bi
dq:
	hD = m.G1
	bj = 0
	if base.B2i32(hD == bj)|base.B2i32(aj == bj) != 0 {
		goto dr
	}
	al = ai
ds:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(aj == 1) != 0 {
		goto dt
	}
t:
	hS = m.G1
	if hS == 1 {
		d = 31
		goto a
	}
	goto aO
dl:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 8
	hr = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(bh)))
	ht = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ai = ht
	bi = hs
	goto dm
u:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = bm
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	goto t
dn:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	aj = hA
	goto do
dp:
	hC = *(*int32)(unsafe.Add(a, _consts[36]))
	ak = hC
	goto dq
dr:
	m.StepsLeft = b - 1
	hE = Fn9994(m, 25169726, 4)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		bl = ai
		bm = 0
		goto u
	}
	al = hE
	goto ds
dt:
	m.StepsLeft = b - 1
	hH = Fn4442(m, ak, al)
	a = m.M
	b = m.StepsLeft
	bk = 1
	hI = m.G1
	if hI == bk {
		bl = al
		bm = bk
		goto u
	}
	goto t
aP:
	m.StepsLeft = b - 1
	Fn4365(m)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		d = 32
		goto a
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn8150(m)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		d = 33
		goto a
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn11031(m)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		d = 34
		goto a
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn8211(m)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		d = 35
		goto a
	}
	goto aW
aX:
	bo = 0
	h2 = m.G1
	h3 = m.G1
	if h3 == 2 {
		goto du
	}
	bp = bo
dv:
	if base.B2i32(h2 == bo)|base.B2i32(bp == 0) != 0 {
		goto dw
	}
v:
	ih = m.G1
	if ih == 1 {
		d = 36
		goto a
	}
	goto aY
dx:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	goto v
du:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	bp = h9
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn7380(m)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		goto dx
	}
	goto v
aZ:
	m.StepsLeft = b - 1
	Fn5881(m)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		d = 37
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn11569(m)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		d = 38
		goto a
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5030(m)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		d = 39
		goto a
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn8386(m)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		d = 40
		goto a
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn11221(m)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		d = 41
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn7200(m)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		d = 42
		goto a
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn10261(m)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		d = 43
		goto a
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn9382(m)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		d = 44
		goto a
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn4888(m)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		d = 45
		goto a
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn9185(m)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		d = 46
		goto a
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn8342(m)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		d = 47
		goto a
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn8725(m)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		d = 48
		goto a
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4553(m)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		d = 49
		goto a
	}
	goto bo
bp:
	bq = 0
	iJ = m.G1
	if iJ == 2 {
		goto dy
	}
	am = bq
dz:
	iQ = m.G1
	if iQ == 2 {
		goto dA
	}
	E = bq
dB:
	iX = m.G1
	if iX == 0 {
		goto dC
	}
dD:
	iY = m.G1
	br = 0
	if base.B2i32(iY == br)|base.B2i32(E == br) != 0 {
		goto dE
	}
	F = am
dF:
	i1 = m.G1
	if i1 == 0 {
		goto dG
	}
dH:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(E == 1) != 0 {
		goto dI
	}
	an = F
dJ:
	i5 = m.G1
	if i5 == 0 {
		goto dK
	}
dL:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(E == 2) != 0 {
		goto dM
	}
w:
	ji = m.G1
	if ji == 1 {
		d = 50
		goto a
	}
	goto bq
dy:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	am = iP
	goto dz
g:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = ap
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + bt
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = ao
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + bt
	goto w
dA:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	E = iW
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn7267(m, 1)
	a = m.M
	b = m.StepsLeft
	goto dD
dE:
	m.StepsLeft = b - 1
	iZ = Fn9995(m, 25246704)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		ao = am
		ap = 0
		goto g
	}
	F = iZ
	goto dF
dG:
	*(*int32)(unsafe.Add(a, _consts[84])) = F
	goto dH
dI:
	m.StepsLeft = b - 1
	i3 = Fn9995(m, 25299827)
	a = m.M
	b = m.StepsLeft
	bs = 1
	i4 = m.G1
	if i4 == bs {
		ao = F
		ap = bs
		goto g
	}
	an = i3
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, _consts[85])) = an
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn7784(m)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		ao = an
		ap = 2
		goto g
	}
	goto w
br:
	m.StepsLeft = b - 1
	Fn10820(m)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		d = 51
		goto a
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn11553(m)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		d = 52
		goto a
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn6275(m)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		d = 53
		goto a
	}
	goto bw
bx:
	bu = 0
	js = m.G1
	jt = m.G1
	if jt == 2 {
		goto dN
	}
	bv = bu
dO:
	if base.B2i32(js == bu)|base.B2i32(bv == 0) != 0 {
		goto dP
	}
x:
	jG = m.G1
	if jG == 1 {
		d = 54
		goto a
	}
	goto by
dQ:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = 0
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	goto x
dN:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	bv = jz
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn7274(m, 25225087, 5348)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		goto dQ
	}
	goto x
bz:
	aq = 0
	jI = m.G1
	if jI == 2 {
		goto dR
	}
	bx = aq
	ar = aq
dS:
	jP = m.G1
	if jP == 2 {
		goto dT
	}
	G = aq
dU:
	jW = m.G1
	if jW == 0 {
		goto dV
	}
	H = bx
dW:
	jY = m.G1
	by = 0
	if base.B2i32(jY == by)|base.B2i32(G == by) != 0 {
		goto dX
	}
	f = H
dY:
	j1 = m.G1
	if j1 != 0 {
		goto dZ
	}
	I = base.B2i32(f == 0)
d0:
	j2 = m.G1
	if j2 == 0 {
		goto d1
	}
	at = I
d2:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(G == 1) != 0 {
		goto d3
	}
d4:
	J = at
h:
	j6 = m.G1
	if j6 == 0 {
		goto d5
	}
	au = J
d6:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(G == 2) != 0 {
		goto d7
	}
y:
	kj = m.G1
	if kj == 1 {
		d = 55
		goto a
	}
	goto bA
dR:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 8
	jM = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(bw)))
	jO = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	bx = jN
	ar = jO
	goto dS
i:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = ax
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = av
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aw
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 8
	goto y
dT:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	G = jV
	goto dU
dV:
	m.StepsLeft = b - 1
	jX = Fn12725(m, 27930456)
	a = m.M
	b = m.StepsLeft
	H = jX
	goto dW
dX:
	m.StepsLeft = b - 1
	jZ = Fn9554(m, 27930456, H)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		av = H
		aw = ar
		ax = 0
		goto i
	}
	f = jZ
	goto dY
dZ:
	I = ar
	goto d0
d1:
	if I != 0 {
		J = I
		goto h
	}
	bz = f & 3
	if bz != 0 {
		J = bz
		goto h
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	as = j3 & 8
	if as != 0 {
		J = as
		goto h
	}
	at = as
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	bA = 1
	j5 = m.G1
	if j5 == bA {
		av = f
		aw = at
		ax = bA
		goto i
	}
	goto d4
d5:
	j7 = *(*int32)(unsafe.Add(a, _consts[86]))
	au = j7
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn10784(m, au, 25314684, f)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		av = f
		aw = au
		ax = 2
		goto i
	}
	goto y
bB:
	m.StepsLeft = b - 1
	Fn9253(m)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		d = 56
		goto a
	}
	goto bC
	goto bD
}
func Fn6473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cV, cW, cX, cY, cZ, s, c0, c1, c2, c3, c4, c5, c6, c, Q int32
	var bR, bS, bT, aG, aH, c7, c8, c9, da, db, dc, dd, f, de, df, bU int32
	var bV, R, t, u, dg, bW, bX, bY, o, S, d, e, dh, di, bZ, aI int32
	var aJ, F, aK, dj, b0, aL, dk, b1, dl, dm, A, dn, T, b2, q, aM int32
	var v, do, aN, dp, dq, w, dr, G, ds, b3, dt, du, U, dv, b4, V int32
	var B, p, dw, dx, b5, aO, aP, H, aQ, dy, b6, dz, dA, dB, C, dC int32
	var W, b7, r, aR, D, dD, b8, dE, dF, x, dG, I, dH, b9, X, dI int32
	var dJ, dK, Y, dL, ca, cb, cc, dM, cd, aS, aT, aU, aV, aW, dN, dO int32
	var Z, dP, dQ, dR, aa, J, ab, ac, ad, ae, dS, dT, dU, ce, aX, aY int32
	var aZ, a0, a1, dV, dW, af, dX, dY, dZ, a2, ag, ah, ai, aj, ak, d0 int32
	var a3, d1, d2, d3, d4, d5, cf, d6, d7, cg, ch, d8, d9, ea, eb, ec int32
	var ed, ee, ci, ef, eg, a4, cj, a5, a6, eh, ck, ei, ej, ek, el, em int32
	var en, eo, ep, cl, eq, er, es, et, eu, ev, al, ew, ex, ey, cm, cn int32
	var a7, am, a8, a9, ez, eA, eB, an, ao, eC, eD, eE, eF, eG, eH, ba int32
	var eI, eJ, eK, ap, bb, bc, eL, eM, eN, eO, eP, eQ, eR, bd, eS, co int32
	var eT, eU, be, eV, cp, eW, eX, cq, cr, eY, eZ, e0, e1, e2, e3, bf int32
	var e4, e5, e6, e7, e8, cs, ct, bg, aq, bh, bi, e9, fa, fb, ar, as int32
	var fc, fd, fe, ff, fg, fh, bj, fi, fj, fk, at, bk, bl, fl, fm, fn int32
	var fo, fp, fq, fr, bm, fs, cu, ft, fu, bn, fv, cv, fw, fx, cw, cx int32
	var fy, fz, fA, fB, fC, fD, bo, fE, fF, fG, fH, fI, E, K, L, N int32
	var O, P, fJ, fK, fL, cy, bp, bq, br, bs, bt, fM, fN, au, fO, fP int32
	var fQ, bu, av, aw, ax, ay, az, fR, bv, fS, fT, fU, fV, fW, cz, fX int32
	var fY, cA, cB, fZ, f0, f1, f2, f3, f4, f5, cC, f6, f7, bw, cD, bx int32
	var by, f8, cE, f9, ga, gb, gc, gd, ge, gf, gg, cF, gh, gi, gj, gk int32
	var gl, gm, aA, gn, gp, gq, cG, cH, aB, bz, bA, bB, gr, gs, gt, aC int32
	var aD, gu, gv, gw, gx, gy, gz, bC, gA, gB, gC, aE, bD, bE, gD, gE int32
	var gF, gG, gH, gI, gJ, bF, gK, cI, gL, gM, bG, gN, cJ, gO, gP, cK int32
	var cL, gQ, gR, gS, gT, gU, gV, bH, gW, gX, gY, gZ, g0, cM, cN, bI int32
	var cO, cP, cQ, g1, g2, g3, bJ, bK, g4, g5, g6, g7, g8, g9, bL, ha int32
	var hb, hc, aF, bM, bN, hd, he, hf, hg, hh, hi, hj, bO, hk, cR, hl int32
	var hm, bP, hn, cS, ho, hp, cT, cU, hq, hr, hs, ht, hu, hv, bQ, hw int32
	var hx, hy, hz, hA, g, h, i, j, k, l, n, hB, hC, hD, hE, hF int32
	var hG, y, hH, hI, hJ int32
	z = 0
	cV = m.G1
	if cV == 2 {
		goto k
	}
	c = l0
	Q = l1
	bR = z
	bS = z
	bT = z
	aG = z
	aH = z
l:
	c7 = m.G1
	if c7 == 2 {
		goto m
	}
	f = z
n:
	de = m.G1
	if de == 0 {
		goto o
	}
	R = bR
	t = bS
	u = bT
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	o = Q
	S = R
	d = aG
	e = aH
r:
	dh = m.G1
	if dh == 0 {
		goto s
	}
	F = S
	aK = t
t:
	dj = m.G1
	if F != 0 {
		goto u
	}
	b0 = 1
v:
	aL = 0
	dk = m.G1
	if base.B2i32(dk == aL)|base.B2i32(f == aL) != 0 {
		goto w
	}
	b1 = aL
x:
	if b1 != 0 {
		goto y
	}
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	q = o
	aM = F
	v = aK
B:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	w = aM
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
	G = w
F:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	U = q
H:
	dv = m.G1
	if U != 0 {
		goto I
	}
	b4 = 1
J:
	if b4 == 0 {
		cs = c
		ct = U
		bg = G
		aq = v
		bh = d
		bi = e
		goto K
	}
	V = U
	B = G
	p = v
b:
	dw = m.G1
	if dw == 0 {
		goto L
	}
	H = V
	aQ = B
M:
	dy = m.G1
	if H != 0 {
		goto N
	}
	b6 = 1
O:
	if b6 != 0 {
		goto P
	}
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	r = c
	aR = H
	D = aQ
S:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	x = aR
U:
	dG = m.G1
	if dG == 0 {
		goto V
	}
	I = p
W:
	dH = m.G1
	if dH == 0 {
		goto X
	}
	X = x
Y:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	Y = r
aa:
	dL = m.G1
	if Y != 0 {
		goto ab
	}
	ca = 1
ac:
	if ca == 0 {
		cM = Y
		cN = X
		bI = D
		cO = I
		cP = d
		cQ = e
		goto ad
	}
	cb = Y
	cc = X
ae:
	dM = m.G1
	if dM == 0 {
		goto af
	}
	cd = cb
	aS = cc
	aT = D
	aU = I
	aV = d
	aW = e
ag:
	dN = m.G1
	if dN == 0 {
		goto ah
	}
	Z = cd
ai:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
ak:
	dR = m.G1
	if dR == 0 {
		goto al
	}
	aa = Z
	J = aS
	ab = aT
	ac = aU
	ad = aV
	ae = aW
d:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
an:
	dU = m.G1
	if dU == 0 {
		goto ao
	}
	ce = aa
	aX = J
	aY = ab
	aZ = ac
	a0 = ad
	a1 = ae
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	af = ce
ar:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	dZ = m.G1
	if dZ == 0 {
		goto au
	}
	a2 = af
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
av:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
ax:
	eu = m.G1
	if eu == 0 {
		goto ay
	}
	al = a2
az:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
aB:
	ey = m.G1
	if ey == 0 {
		goto aC
	}
	cm = al
	cn = ag
	a7 = ah
	am = ai
	a8 = aj
	a9 = ak
aD:
	ez = m.G1
	if ez == 0 {
		goto aE
	}
	an = cm
	ao = cn
aF:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 11) != 0 {
		goto aG
	}
aH:
	e8 = m.G1
	if e8 == 0 {
		goto aI
	}
	cs = an
	ct = ao
	bg = a7
	aq = am
	bh = a8
	bi = a9
K:
	e9 = m.G1
	if e9 == 0 {
		goto aJ
	}
	ar = cs
	as = ct
aK:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 12) != 0 {
		goto aL
	}
aM:
	fI = m.G1
	if fI == 0 {
		goto aN
	}
	E = ar
	K = as
	L = bg
	N = aq
	O = bh
	P = bi
c:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 13) != 0 {
		goto aO
	}
aP:
	fL = m.G1
	if fL == 0 {
		goto aQ
	}
	cy = E
	bp = K
	bq = L
	br = N
	bs = O
	bt = P
aR:
	fM = m.G1
	if fM == 0 {
		goto aS
	}
	au = cy
aT:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 14) != 0 {
		goto aU
	}
aV:
	fQ = m.G1
	if fQ == 0 {
		goto aW
	}
	bu = au
	av = bp
	aw = bq
	ax = br
	ay = bs
	az = bt
aX:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 15) != 0 {
		goto aY
	}
aZ:
	gl = m.G1
	if gl == 0 {
		goto a0
	}
	aA = bu
a1:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 16) != 0 {
		goto a2
	}
a3:
	gq = m.G1
	if gq == 0 {
		goto a4
	}
	cG = aA
	cH = av
	aB = aw
	bz = ax
	bA = ay
	bB = az
a5:
	gr = m.G1
	if gr == 0 {
		goto a6
	}
	aC = cG
	aD = cH
a7:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 17) != 0 {
		goto a8
	}
a9:
	g0 = m.G1
	if g0 == 0 {
		goto ba
	}
	cM = aC
	cN = aD
	bI = aB
	cO = bz
	cP = bA
	cQ = bB
ad:
	g1 = m.G1
	if g1 == 0 {
		goto bb
	}
	bJ = cM
	bK = cN
bc:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 18) != 0 {
		goto bd
	}
be:
	hA = m.G1
	if hA == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = c0
	Q = c6
	bR = c1
	bS = c2
	bT = c3
	aG = c4
	aH = c5
	goto l
a:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = n
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = l
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 28
	m.StepsLeft = b
	return 0
m:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	f = dd
	goto n
o:
	df = m.G0
	bU = df - 32
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = bV
	t = base.B2i32(bV == 0)
	u = bU
	goto p
q:
	if t != 0 {
		cd = c
		aS = Q
		aT = R
		aU = t
		aV = aG
		aW = aH
		goto ag
	}
	bW = Q & -3
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(R - -64)))
	o = bY
	S = base.B2i32(bY == bX)
	d = bW
	e = base.B2i32(bW != bX)
	goto r
s:
	if S != 0 {
		V = o
		B = S
		p = t
		goto b
	}
	di = base.B2i32(c == o)
	if c == o {
		V = o
		B = di
		p = t
		goto b
	}
	bZ = o & 3
	if bZ != 0 {
		aa = c
		J = o
		ab = bZ
		ac = t
		ad = d
		ae = e
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = aI & 2048
	if aJ != 0 {
		aa = c
		J = o
		ab = aI
		ac = aJ
		ad = d
		ae = e
		goto d
	}
	F = base.B2i32(aI&16415 != 16389)
	aK = aJ
	goto t
u:
	b0 = dj
	goto v
w:
	b1 = b0
	goto x
y:
	m.StepsLeft = b - 1
	Fn9565(m, o)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = c
		h = o
		i = F
		j = aK
		k = d
		l = e
		n = 0
		goto a
	}
	goto z
A:
	A = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dn = base.B2i32(A == 0)
	if A == 0 {
		ce = c
		aX = dn
		aY = F
		aZ = A
		a0 = d
		a1 = e
		goto ap
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+8)))
	b2 = base.B2i32(T < 0)
	if T < 0 {
		a2 = c
		ag = T
		ah = b2
		ai = A
		aj = d
		ak = e
		goto av
	}
	q = T
	aM = b2
	v = A
	goto B
C:
	aN = 1
	m.StepsLeft = b - 1
	dp = Fn12464(m, q, aN, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == aN {
		g = c
		h = q
		i = aM
		j = v
		k = d
		l = e
		n = aN
		goto a
	}
	w = dp
	goto D
E:
	if w == -1 {
		cm = c
		cn = q
		a7 = w
		am = v
		a8 = d
		a9 = e
		goto aD
	}
	if w&1 == base.B2i32(d != 0) {
		V = q
		B = w
		p = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e | w&-2
	G = u + 16
	goto F
G:
	b3 = 2
	m.StepsLeft = b - 1
	dt = Fn12464(m, q, b3, G)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = q
		i = G
		j = v
		k = d
		l = e
		n = b3
		goto a
	}
	U = dt
	goto H
I:
	b4 = dv
	goto J
L:
	dx = base.B2i32(c == 0)
	if c == 0 {
		E = c
		K = dx
		L = B
		N = p
		O = d
		P = e
		goto c
	}
	b5 = c & 3
	if b5 != 0 {
		E = c
		K = b5
		L = B
		N = p
		O = d
		P = e
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = aO & 2048
	if aP != 0 {
		E = c
		K = aO
		L = aP
		N = p
		O = d
		P = e
		goto c
	}
	H = base.B2i32(aO&16415 != 16389)
	aQ = aP
	goto M
N:
	b6 = dy
	goto O
P:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 3) != 0 {
		goto bg
	}
bh:
	goto Q
bg:
	m.StepsLeft = b - 1
	Fn9565(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = c
		h = H
		i = aQ
		j = p
		k = d
		l = e
		n = 3
		goto a
	}
	goto bh
R:
	C = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dC = base.B2i32(C == 0)
	if C == 0 {
		cy = dC
		bp = H
		bq = C
		br = p
		bs = d
		bt = e
		goto aR
	}
	W = *(*int32)(unsafe.Add(a, uint32(C+8)))
	b7 = base.B2i32(W < 0)
	if W < 0 {
		bu = W
		av = b7
		aw = C
		ax = p
		ay = d
		az = e
		goto aX
	}
	r = W
	aR = b7
	D = C
	goto S
T:
	b8 = 1
	m.StepsLeft = b - 1
	dE = Fn12464(m, r, b8, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == b8 {
		g = r
		h = aR
		i = D
		j = p
		k = d
		l = e
		n = 4
		goto a
	}
	x = dE
	goto U
V:
	if x == -1 {
		cG = r
		cH = x
		aB = D
		bz = p
		bA = d
		bB = e
		goto a5
	}
	I = base.B2i32(x&1 == base.B2i32(d != 0))
	goto W
X:
	if I != 0 {
		cb = r
		cc = x
		goto ae
	}
	b9 = e | x&-2
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	X = b9
	goto Y
Z:
	m.StepsLeft = b - 1
	dJ = Fn12464(m, r, 2, u)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = r
		h = X
		i = D
		j = I
		k = d
		l = e
		n = 5
		goto a
	}
	Y = dJ
	goto aa
ab:
	ca = dL
	goto ac
af:
	m.G0 = u + 32
	m.StepsLeft = b
	return 2
ah:
	dO = *(*int32)(unsafe.Add(a, _consts[87]))
	Z = dO
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5082(m, Z, 25238427, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = Z
		h = aS
		i = aT
		j = aU
		k = aV
		l = aW
		n = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn5226(m, J)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = aa
		h = J
		i = ab
		j = ac
		k = ad
		l = ae
		n = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dW = *(*int32)(unsafe.Add(a, _consts[87]))
	af = dW
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5082(m, af, 25238427, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = af
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		n = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	a3 = 0
	d1 = m.G1
	if d1 == 2 {
		goto bi
	}
	cg = a3
	ch = a3
bj:
	d8 = m.G1
	if d8 == 2 {
		goto bk
	}
	ci = a3
bl:
	ef = m.G1
	if ef == 0 {
		goto bm
	}
	a5 = cg
	a6 = ch
bn:
	eh = m.G1
	ck = 0
	if base.B2i32(eh == ck)|base.B2i32(ci == ck) != 0 {
		goto bo
	}
bp:
	ej = m.G1
	if ej == 0 {
		goto bq
	}
e:
	et = m.G1
	if et == 1 {
		g = a2
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 9
		goto a
	}
	goto ax
bi:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = d7
	ch = d6
	goto bj
br:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = a6
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = a5
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto e
bk:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ci = ee
	goto bl
bm:
	eg = m.G0
	a4 = eg - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	cj = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cj
	a5 = cj
	a6 = a4
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn10193(m, a5)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto br
	}
	goto bp
bq:
	m.G0 = a6 + 16
	goto e
ay:
	ev = *(*int32)(unsafe.Add(a, _consts[87]))
	al = ev
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5082(m, al, 27754544, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = al
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	eA = *(*int32)(unsafe.Add(a, _consts[88]))
	eB = *(*int32)(unsafe.Add(a, uint32(am+24)))
	an = eA
	ao = eB
	goto aF
aG:
	eD = m.G1
	if eD == 2 {
		goto bs
	}
	ap = 25298668
	bb = an
	bc = ao
bt:
	eL = m.G1
	if eL == 2 {
		goto bu
	}
	bd = 0
bv:
	eS = m.G1
	co = 0
	if base.B2i32(eS == co)|base.B2i32(bd == co) != 0 {
		goto bw
	}
	be = ap
bx:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(bd == 1) != 0 {
		goto by
	}
bz:
	eX = m.G1
	if eX == 0 {
		goto bA
	}
bB:
	e7 = m.G1
	if e7 == 1 {
		g = an
		h = ao
		i = a7
		j = am
		k = a8
		l = a9
		n = 11
		goto a
	}
	goto aH
bs:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ba)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ap = eI
	bb = eJ
	bc = eK
	goto bt
f:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cr
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cq
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	goto bB
bu:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bd = eR
	goto bv
bw:
	m.StepsLeft = b - 1
	eT = Fn5218(m, ap, bb, bc)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		cq = ap
		cr = 0
		goto f
	}
	be = eT
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5256(m, be)
	a = m.M
	b = m.StepsLeft
	cp = 1
	eW = m.G1
	if eW == cp {
		cq = be
		cr = cp
		goto f
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	fa = *(*int32)(unsafe.Add(a, _consts[88]))
	fb = *(*int32)(unsafe.Add(a, uint32(aq+24)))
	ar = fa
	as = fb
	goto aK
aL:
	fd = m.G1
	if fd == 2 {
		goto bC
	}
	at = 25298668
	bk = ar
	bl = as
bD:
	fl = m.G1
	if fl == 2 {
		goto bE
	}
	bm = 0
bF:
	fs = m.G1
	cu = 0
	if base.B2i32(fs == cu)|base.B2i32(bm == cu) != 0 {
		goto bG
	}
	bn = at
bH:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(bm == 1) != 0 {
		goto bI
	}
bJ:
	fx = m.G1
	if fx == 0 {
		goto bK
	}
bL:
	fH = m.G1
	if fH == 1 {
		g = ar
		h = as
		i = bg
		j = aq
		k = bh
		l = bi
		n = 12
		goto a
	}
	goto aM
bC:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bj)))
	fj = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	at = fi
	bk = fj
	bl = fk
	goto bD
g:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cx
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cw
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bl
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	goto bL
bE:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bm = fr
	goto bF
bG:
	m.StepsLeft = b - 1
	ft = Fn5218(m, at, bk, bl)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cw = at
		cx = 0
		goto g
	}
	bn = ft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5256(m, bn)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fw = m.G1
	if fw == cv {
		cw = bn
		cx = cv
		goto g
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn5226(m, E)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = E
		h = K
		i = L
		j = N
		k = O
		l = P
		n = 13
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fN = *(*int32)(unsafe.Add(a, _consts[87]))
	au = fN
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5082(m, au, 25238427, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		g = au
		h = bp
		i = bq
		j = br
		k = bs
		l = bt
		n = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bv = 0
	fS = m.G1
	if fS == 2 {
		goto bM
	}
	cA = bv
	cB = bv
bN:
	fZ = m.G1
	if fZ == 2 {
		goto bO
	}
	cC = bv
bP:
	f6 = m.G1
	if f6 == 0 {
		goto bQ
	}
	bx = cA
	by = cB
bR:
	f8 = m.G1
	cE = 0
	if base.B2i32(f8 == cE)|base.B2i32(cC == cE) != 0 {
		goto bS
	}
bT:
	ga = m.G1
	if ga == 0 {
		goto bU
	}
h:
	gk = m.G1
	if gk == 1 {
		g = bu
		h = av
		i = aw
		j = ax
		k = ay
		l = az
		n = 15
		goto a
	}
	goto aZ
bM:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 8
	fW = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(cz)))
	fY = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = fY
	cB = fX
	goto bN
bV:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = by
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bx
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	goto h
bO:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cC = f5
	goto bP
bQ:
	f7 = m.G0
	bw = f7 - 16
	m.G0 = bw
	m.StepsLeft = b - 1
	cD = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cD
	bx = cD
	by = bw
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn10193(m, bx)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto bV
	}
	goto bT
bU:
	m.G0 = by + 16
	goto h
a0:
	gm = *(*int32)(unsafe.Add(a, _consts[87]))
	aA = gm
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5082(m, aA, 27754544, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = aA
		h = av
		i = aw
		j = ax
		k = ay
		l = az
		n = 16
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	gs = *(*int32)(unsafe.Add(a, _consts[88]))
	gt = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	aC = gs
	aD = gt
	goto a7
a8:
	gv = m.G1
	if gv == 2 {
		goto bW
	}
	aE = 25298668
	bD = aC
	bE = aD
bX:
	gD = m.G1
	if gD == 2 {
		goto bY
	}
	bF = 0
bZ:
	gK = m.G1
	cI = 0
	if base.B2i32(gK == cI)|base.B2i32(bF == cI) != 0 {
		goto b0
	}
	bG = aE
b1:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(bF == 1) != 0 {
		goto b2
	}
b3:
	gP = m.G1
	if gP == 0 {
		goto b4
	}
b5:
	gZ = m.G1
	if gZ == 1 {
		g = aC
		h = aD
		i = aB
		j = bz
		k = bA
		l = bB
		n = 17
		goto a
	}
	goto a9
bW:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bC)))
	gB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aE = gA
	bD = gB
	bE = gC
	goto bX
i:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = cL
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = cK
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bE
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 12
	goto b5
bY:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bF = gJ
	goto bZ
b0:
	m.StepsLeft = b - 1
	gL = Fn5218(m, aE, bD, bE)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		cK = aE
		cL = 0
		goto i
	}
	bG = gL
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5256(m, bG)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gO = m.G1
	if gO == cJ {
		cK = bG
		cL = cJ
		goto i
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	g2 = *(*int32)(unsafe.Add(a, _consts[88]))
	g3 = *(*int32)(unsafe.Add(a, uint32(bI+24)))
	bJ = g2
	bK = g3
	goto bc
bd:
	g5 = m.G1
	if g5 == 2 {
		goto b6
	}
	aF = 25298668
	bM = bJ
	bN = bK
b7:
	hd = m.G1
	if hd == 2 {
		goto b8
	}
	bO = 0
b9:
	hk = m.G1
	cR = 0
	if base.B2i32(hk == cR)|base.B2i32(bO == cR) != 0 {
		goto ca
	}
	bP = aF
cb:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(bO == 1) != 0 {
		goto cc
	}
cd:
	hp = m.G1
	if hp == 0 {
		goto ce
	}
cf:
	hz = m.G1
	if hz == 1 {
		g = bJ
		h = bK
		i = bI
		j = cO
		k = cP
		l = cQ
		n = 18
		goto a
	}
	goto be
b6:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 12
	g9 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(bL)))
	hb = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	aF = ha
	bM = hb
	bN = hc
	goto b7
j:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = cU
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cT
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bN
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	goto cf
b8:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	bO = hj
	goto b9
ca:
	m.StepsLeft = b - 1
	hl = Fn5218(m, aF, bM, bN)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		cT = aF
		cU = 0
		goto j
	}
	bP = hl
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5256(m, bP)
	a = m.M
	b = m.StepsLeft
	cS = 1
	ho = m.G1
	if ho == cS {
		cT = bP
		cU = cS
		goto j
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6587(m *base.Module, l0 int32) int32 {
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
	cG = Fn6344(m, d)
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
	cO = Fn6344(m, d)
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
	cS = Fn6344(m, d)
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
	cZ = Fn6344(m, d)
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
	c5 = Fn6344(m, d)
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
	c9 = Fn6344(m, d)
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
	de = Fn6344(m, d)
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
	dl = Fn6344(m, d)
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
	dp = Fn6344(m, d)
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
	du = Fn6344(m, d)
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
	Fn6346(m, ai, g, d)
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
	Fn6346(m, ak, L, d)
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
	dH = *(*int32)(unsafe.Add(a, _consts[56]))
	if dH <= bL {
		a0 = 0
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bL<<4)+uint32(_consts[50])))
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
	d2 = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	a2 = Fn4040(m, d2, a1)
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
	Fn5112(m, 25184063, T)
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
	eC = *(*int32)(unsafe.Add(a, _consts[90]))
	am = eC
	goto bn
bo:
	if am != 0 {
		ao = am
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[91]))
	if !(0 <= a7) {
		a9 = a7
		an = 0
		goto bp
	}
	b1 = a7 & 16777215
	eE = *(*int32)(unsafe.Add(a, _consts[56]))
	if b1 < eE {
		goto bw
	}
	a8 = 0
bx:
	*(*int32)(unsafe.Add(a, _consts[90])) = a8
	bb = a8
	goto f
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(b1<<4)+uint32(_consts[50])))
	a8 = eF
	goto bx
bq:
	m.StepsLeft = b - 1
	eH = Fn4661(m)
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
	eK = *(*int32)(unsafe.Add(a, _consts[56]))
	if eK <= b3 {
		ao = 0
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b3<<4)+uint32(_consts[50])))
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
	fg = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	bd = Fn4040(m, fg, bc)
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
	Fn5112(m, 25184063, X)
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
	Fn6407(m, d, U, bg, 2)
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
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bq = Fn10002(m, T)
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
	Fn6827(m, d, B, c, ax, w)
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
	bw = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bw
	L = g - -64
	goto m
n:
	V = 1
	m.StepsLeft = b - 1
	by = Fn6782(m, d, q, r, 7, V, L)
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
	bC = Fn6779(m, d, q, r, 18, aC, aC)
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
	bG = Fn6782(m, d, q, r, 7, aE, N)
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
	bK = Fn6782(m, d, q, r, 37, aG, O)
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
	bR = Fn7069(m, P, w)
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
	Fn7070(m, d, u, I, G, c, w, aI)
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
	Fn6827(m, d, u, c, 0, w)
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
	bZ = Fn6846(m, d, q, r, U, 3, aJ, 9, aJ)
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
	b3 = Fn6779(m, d, q, r, 57, aK, aK)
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
	b8 = Fn6782(m, d, q, r, 59, aN, Q)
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
	cc = Fn6779(m, d, q, r, 57, aO, aO)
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
	ch = Fn6782(m, d, q, r, 38, aS, g)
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
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bU = Fn10002(m, ad)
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
	bY = Fn6783(m, T, 36)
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
	Fn6853(m, e, x, D, w, d, f)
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
	b8 = Fn6779(m, e, y, w, 18, aQ, aQ)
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
	cc = Fn6782(m, e, y, w, 15, aS, U)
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
	ch = Fn6779(m, e, y, w, 9, aV, aV)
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
	cm = Fn6782(m, e, y, w, 15, aZ, V)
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
	cw = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(cw) <= uint32(X) {
		at = L
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[93]))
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
	Fn7070(m, e, B, R, N, d, f, bb)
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
	Fn6827(m, e, B, d, 0, f)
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
	cL = Fn6779(m, e, y, w, 18, bd, bd)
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
	cQ = Fn6782(m, e, y, w, 16, bh, aa)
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
	cU = Fn6782(m, e, y, w, 38, bj, l)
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
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aG = 25283891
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
	dg = Fn7155(m, H)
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
	di = Fn5081(m, aL, aM, ac, -1, bx, aG, I)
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
	Fn5652(m, H, v)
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
	Fn5314(m, v)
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
	dK = Fn7076(m, J, 0, ah, ai, d, e, z, c)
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
	dT = Fn10953(m, 0, L, w, x)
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
	Fn5652(m, d, y)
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
	d3 = Fn6782(m, d, am, al, 80, bP, h)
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
	bU = *(*int32)(unsafe.Add(a, _consts[37]))
	eb = *(*int32)(unsafe.Add(a, _consts[14]))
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
	ew = Fn9499(m, 28476920, aq, bX)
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
	Fn5112(m, 25237038, 0)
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
	Fn5112(m, 25237038, 0)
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
	eJ = Fn9984(m, U)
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
	eX = Fn9480(m, P, au)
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
	e4 = Fn6779(m, d, aw, ax, 9, b2, b2)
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
	fd = *(*int32)(unsafe.Add(a, _consts[94]))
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
	fg = Fn9994(m, 25283899, 5)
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
	*(*int32)(unsafe.Add(a, _consts[94])) = bf
	goto bB
aA:
	m.StepsLeft = b - 1
	Fn6795(m, d, E, aD)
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
func Fn6950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	fO = Fn7411(m, bD)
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
	Fn5112(m, 25207380, ac)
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
	gw = Fn7411(m, bG)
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
	Fn5112(m, 25207380, ag)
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
	ha = Fn7410(m, f)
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
	Fn5112(m, 25297416, ah)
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
	bK = 25207380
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
	Fn5110(m, bK, aV)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto b6
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5113(m)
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
	ij = Fn7410(m, f)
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
	Fn5112(m, 25297416, ai)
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
	bR = 25207380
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
	Fn5110(m, bR, a2)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto cv
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5113(m)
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
	jw = Fn7411(m, bY)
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
	Fn5112(m, 25207380, ap)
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
	kb = Fn9163(m, I)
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
	kf = Fn7411(m, bf)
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
	Fn5112(m, 25207380, ar)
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
	km = Fn9169(m, bh)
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
	kp = Fn8365(m, bi)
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
	k0 = Fn7411(m, ax)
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
	Fn5112(m, 25207380, aw)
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
	lL = Fn10953(m, W, Y, aB, X)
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
	Fn5652(m, bo, Z)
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
	l9 = Fn6782(m, e, bt, az, bs, 2, J)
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
	Fn5652(m, e, w)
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
	mj = Fn6779(m, e, bw, bx, 9, eM, eM)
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
	mE = Fn7410(m, aH)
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
	Fn5112(m, 25297416, aI)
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
	ct = 25207380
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
	Fn5110(m, ct, bz)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		goto eq
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn5113(m)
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
func Fn7496(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, cU, cV, cW, cX, cY, F, cZ, c0, c1, c2, c3, c4, e, c, bq int32
	var br, bs, L, c5, c6, c7, c8, c9, da, db, j, dc, dd, bt, n, f int32
	var de, df, bu, bv, dg, aJ, aK, x, dh, ap, di, bw, bx, dj, dk, dl int32
	var dm, dn, aL, do, dp, dq, aq, N, by, dr, ds, dt, du, dv, dw, dx int32
	var bz, dy, dz, bA, O, dA, bB, dB, dC, A, dD, bC, bD, dE, dF, aM int32
	var bE, ar, aN, ad, aO, bF, bG, dG, aP, dH, bH, aQ, dI, dJ, dK, dL int32
	var dM, dN, aR, dO, dP, dQ, bI, dR, P, dS, dT, bJ, bK, bL, as, dU int32
	var at, dV, bM, dW, dX, dY, dZ, d0, aS, d1, d2, d3, au, Q, bN, d4 int32
	var d5, d6, d7, d8, d9, ea, bO, eb, ec, bP, R, ed, bQ, ee, ef, B int32
	var eg, bR, bS, eh, ei, aT, bT, av, aU, ae, aV, bU, bV, ej, aW, ek int32
	var bW, aX, el, em, en, eo, ep, eq, aY, er, es, et, bX, bY, eu, S int32
	var ev, ew, bZ, b0, b1, af, ex, ey, ez, eA, eB, eC, b2, eD, eE, aw int32
	var ax, eF, eG, eH, eI, eJ, eK, eL, aZ, eM, b3, eN, eO, a0, eP, eQ int32
	var b4, eR, b5, eS, b6, b7, eT, eU, eV, eW, eX, eY, b8, eZ, e0, e1 int32
	var b9, e2, h, e3, ag, e4, ca, e5, e6, e7, a1, e8, z, e9, T, fa int32
	var fb, fc, fd, fe, ff, fg, fh, cb, fi, fj, ay, a2, fk, fl, fm, fn int32
	var fo, fp, fq, fr, cc, fs, ft, cd, fu, fv, fw, fx, fy, fz, fA, ce int32
	var fB, fC, fD, cf, fE, a3, fF, U, fG, fH, fI, cg, C, D, fJ, fK int32
	var ah, ch, fL, fM, fN, a4, fO, E, fP, V, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, ci, fY, fZ, az, a5, f0, f1, f2, f3, f4, f5, f6, f7, cj int32
	var f8, f9, ck, ga, gb, gc, gd, ge, gf, gg, cl, gh, gi, gj, cm, gk int32
	var a6, gl, ai, gm, gn, gp, cn, g, d, y, k, l, gq, aA, gr, co int32
	var cp, cq, aj, gs, gt, W, gu, aB, gv, a7, gw, gx, gy, gz, gA, a8 int32
	var gB, gC, gD, ak, cr, cs, gE, gF, gG, gH, gI, gJ, gK, ct, gL, cu int32
	var gM, aC, aD, gN, cv, a9, gO, gP, G, gQ, ba, cw, gR, cx, cy, gS int32
	var gT, gU, gV, gW, gX, bb, gY, gZ, g0, cz, g1, aE, g2, g3, g4, bc int32
	var g5, cA, al, H, g6, aF, X, g7, cB, g8, g9, ha, hb, aG, hc, cC int32
	var hd, he, aH, hf, cD, hg, hh, hi, hj, hk, bd, hl, hm, o, cE, hn int32
	var ho, hp, hq, hr, hs, ht, Y, hu, be, hv, hw, cF, cG, bf, hx, cH int32
	var hy, hz, cI, hA, hB, Z, hC, hD, cJ, hE, hF, hG, hH, hI, hJ, hK int32
	var hL, hM, cK, hN, hO, cL, hP, am, an, hQ, hR, hS, hT, hU, hV, bg int32
	var hW, hX, hY, hZ, h0, aa, bh, cM, h1, h2, h3, h4, h5, p, q, r int32
	var s, t, u, h6, h7, h8, h9, ia, ib, I, ic, id, ie int32
	var ig, i, cN, cO, ih, bi, cP, cQ, bj, J, ii, K, ij, ik, bk, bl float64
	var il, bm, bn, cR, im, ao, ab, bo, cS, aI, bp, in, cT, w, v float64
	ac = 0
	cU = m.G1
	if cU == 2 {
		goto u
	}
	e = l0
	c = l1
	bq = ac
	i = float64(0)
	br = ac
	bs = ac
	L = ac
v:
	c5 = m.G1
	if c5 == 2 {
		goto w
	}
	j = ac
x:
	dc = m.G1
	if dc == 0 {
		goto y
	}
	n = br
	f = bs
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	aK = bq
	x = L
B:
	dh = m.G1
	if dh == 0 {
		goto C
	}
	ap = aK
D:
	di = m.G1
	bw = 0
	if base.B2i32(di == bw)|base.B2i32(j == bw) != 0 {
		goto E
	}
	P = ap
F:
	dS = m.G1
	if dS == 0 {
		goto G
	}
	bL = P
H:
	as = bL
i:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	at = as
J:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 1) != 0 {
		goto K
	}
	S = at
L:
	ev = m.G1
	if ev == 0 {
		goto M
	}
	b1 = S
N:
	af = b1
f:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	h = af
P:
	e3 = m.G1
	if e3 == 0 {
		goto Q
	}
	ag = x
R:
	e4 = m.G1
	if ag != 0 {
		goto S
	}
	ca = 1
T:
	if ca != 0 {
		goto U
	}
	z = e
V:
	e9 = m.G1
	if e9 != 0 {
		goto W
	}
	T = base.B2i32(z == 0)
X:
	fa = m.G1
	if fa == 0 {
		goto Y
	}
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 4) != 0 {
		goto aa
	}
	a3 = z
ab:
	fF = m.G1
	if fF == 0 {
		C = a3
		D = T
		goto j
	}
	U = a3
g:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
	cg = U
ad:
	C = cg
	D = T
j:
	fJ = m.G1
	fK = m.G1
	if fK != 0 {
		goto ae
	}
	ah = base.B2i32(f == 0)
af:
	if ah != 0 {
		goto ag
	}
	ch = 1
ah:
	if ch != 0 {
		goto ai
	}
	E = c
aj:
	fP = m.G1
	if fP != 0 {
		goto ak
	}
	V = E & 2
al:
	fQ = m.G1
	if fQ == 0 {
		goto am
	}
an:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(j == 7) != 0 {
		goto ao
	}
	a6 = E
ap:
	gl = m.G1
	if gl == 0 {
		g = C
		d = a6
		y = h
		k = V
		l = D
		goto c
	}
	ai = a6
k:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(j == 8) != 0 {
		goto aq
	}
	cn = ai
ar:
	g = C
	d = cn
	y = h
	k = V
	l = D
c:
	gq = m.G1
	if gq != 0 {
		goto as
	}
	aA = base.B2i32(g&1 == 0)
at:
	gr = m.G1
	if gr == 0 {
		goto au
	}
	aj = aA
av:
	gs = m.G1
	if gs == 0 {
		goto aw
	}
	W = aj
ax:
	gu = m.G1
	if gu == 0 {
		goto ay
	}
	aB = g
az:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(j == 9) != 0 {
		goto aA
	}
	aE = aB
aB:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(j == 10) != 0 {
		goto aC
	}
	bi = i
aD:
	g4 = m.G1
	if g4 == 0 {
		w = bi
		goto b
	}
	bc = aE
	cP = bi
aE:
	g5 = m.G1
	if g5 == 0 {
		goto aF
	}
	al = bc
	H = W
	J = cP
h:
	g6 = m.G1
	if g6 == 0 {
		goto aG
	}
	aF = al
	X = d
aH:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(j == 11) != 0 {
		goto aI
	}
aJ:
	g9 = m.G1
	if g9 == 0 {
		goto aK
	}
	aG = aF
aL:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(j == 12) != 0 {
		goto aM
	}
	aH = aG
aN:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(j == 13) != 0 {
		goto aO
	}
	bo = J
aP:
	h0 = m.G1
	if h0 == 0 {
		w = bo
		goto b
	}
	aa = aH
	bh = X
	cM = H
	cS = bo
aQ:
	h1 = m.G1
	if h1 == 0 {
		goto aR
	}
	bp = cS
aS:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(j == 14) != 0 {
		goto aT
	}
	cT = bp
aU:
	w = cT
b:
	h5 = m.G1
	if h5 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 32
	cY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ig = *(*float64)(unsafe.Add(a, uint32(F)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = cZ
	c = c4
	bq = c0
	i = ig
	br = c1
	bs = c2
	L = c3
	goto v
a:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = u
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(I)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = t
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 32
	m.StepsLeft = b
	return float64(0)
w:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	j = db
	goto x
y:
	dd = m.G0
	bt = dd - 16
	m.G0 = bt
	n = bt
	f = c & 1
	goto z
A:
	if f == 0 {
		goto aW
	}
aX:
	aJ = base.B2i32(c != 1)
	if aJ == 0 {
		goto aY
	}
	aK = aJ
	x = e & 1
	goto B
aW:
	df = base.B2i32(c == 0)
	if c == 0 {
		g = e
		d = c
		y = df
		k = f
		l = L
		goto c
	}
	bu = c & 2
	if bu != 0 {
		g = e
		d = c
		y = bu
		k = f
		l = L
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = base.B2i32(bv&31 != 10)
	if bv&31 != 10 {
		g = e
		d = c
		y = dg
		k = f
		l = L
		goto c
	}
	goto aX
aY:
	g = e
	d = 1
	y = aJ
	k = f
	l = L
	goto c
C:
	if x != 0 {
		as = aK
		goto i
	}
	ap = n + 12
	goto D
E:
	bx = 0
	dj = m.G1
	if dj == 2 {
		goto aZ
	}
	aq = e
	N = ap
	by = bx
a0:
	dr = m.G1
	if dr == 2 {
		goto a1
	}
	bz = bx
a2:
	dy = m.G1
	if dy == 0 {
		goto a3
	}
	O = by
a4:
	dA = m.G1
	bB = 0
	if base.B2i32(dA == bB)|base.B2i32(bz == bB) != 0 {
		goto a5
	}
	A = aq
a6:
	dD = m.G1
	if dD == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dR = m.G1
	if dR == 1 {
		p = e
		q = c
		r = ap
		v = i
		s = f
		t = x
		u = 0
		goto a
	}
	P = bI
	goto F
aZ:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aL)))
	dp = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aq = do
	N = dq
	by = dp
	goto a0
a8:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aq
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = O
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	bI = 0
	goto l
a1:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bz = dx
	goto a2
a3:
	dz = m.G0
	bA = dz - 16
	m.G0 = bA
	O = bA
	goto a4
a5:
	m.StepsLeft = b - 1
	dB = Fn7673(m, aq)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto a8
	}
	A = dB
	goto a6
a7:
	if A&1 != 0 {
		goto a9
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if bD&16384 == 0 {
		goto ba
	}
	aM = A + 12
	bE = int32(uint32(bD)>>15) & 511
bb:
	ar = aM
	aN = bE<<2 + aM
bc:
	ad = aN
	aO = ar - aN
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= uint32(ar) {
		goto be
	}
	bF = 4
	bG = ad - bF
	dG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dG == 0 {
		ad = bG
		aO = aO + bF
		goto bd
	}
be:
	if ad == ar {
		goto bf
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	bH = base.I32_clz(dH)
	if N != 0 {
		goto bg
	}
bh:
	aQ = 0 - (aO + int32(uint32(bH)>>3))
m:
	m.G0 = O + 16
	bI = aQ
	goto l
a9:
	bC = A >> 31
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = A>>1 ^ bC - bC
	ar = O + 12
	aN = O + 16
	goto bc
ba:
	dE = *(*int32)(unsafe.Add(a, uint32(A+16)))
	dF = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aM = dE
	bE = dF
	goto bb
bf:
	aP = 0
	if N == aP {
		aQ = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	aQ = aP
	goto m
bg:
	*(*int32)(unsafe.Add(a, uint32(N))) = bH & 7
	goto bh
G:
	if uint32(P) <= 6 {
		as = P
		goto i
	}
	dT = base.B2i32(P != 7)
	if P != 7 {
		af = dT
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bK = base.B2i32(uint32(bJ) < 3)
	if uint32(bJ) < 3 {
		af = bK
		goto f
	}
	bL = bK
	goto H
I:
	if f != 0 {
		g = e
		d = c
		y = as
		k = f
		l = x
		goto c
	}
	at = n + 12
	goto J
K:
	bM = 0
	dW = m.G1
	if dW == 2 {
		goto bi
	}
	au = c
	Q = at
	bN = bM
bj:
	d4 = m.G1
	if d4 == 2 {
		goto bk
	}
	bO = bM
bl:
	eb = m.G1
	if eb == 0 {
		goto bm
	}
	R = bN
bn:
	ed = m.G1
	bQ = 0
	if base.B2i32(ed == bQ)|base.B2i32(bO == bQ) != 0 {
		goto bo
	}
	B = au
bp:
	eg = m.G1
	if eg == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bY = 1
	eu = m.G1
	if eu == bY {
		p = e
		q = c
		r = at
		v = i
		s = f
		t = x
		u = bY
		goto a
	}
	S = bX
	goto L
bi:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	au = d1
	Q = d3
	bN = d2
	goto bj
br:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = au
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = R
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	bX = 0
	goto n
bk:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bO = ea
	goto bl
bm:
	ec = m.G0
	bP = ec - 16
	m.G0 = bP
	R = bP
	goto bn
bo:
	m.StepsLeft = b - 1
	ee = Fn7673(m, au)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto br
	}
	B = ee
	goto bp
bq:
	if B&1 != 0 {
		goto bs
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if bS&16384 == 0 {
		goto bt
	}
	aT = B + 12
	bT = int32(uint32(bS)>>15) & 511
bu:
	av = aT
	aU = bT<<2 + aT
bv:
	ae = aU
	aV = av - aU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= uint32(av) {
		goto bx
	}
	bU = 4
	bV = ae - bU
	ej = *(*int32)(unsafe.Add(a, uint32(bV)))
	if ej == 0 {
		ae = bV
		aV = aV + bU
		goto bw
	}
bx:
	if ae == av {
		goto by
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	bW = base.I32_clz(ek)
	if Q != 0 {
		goto bz
	}
bA:
	aX = 0 - (aV + int32(uint32(bW)>>3))
o:
	m.G0 = R + 16
	bX = aX
	goto n
bs:
	bR = B >> 31
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = B>>1 ^ bR - bR
	av = R + 12
	aU = R + 16
	goto bv
bt:
	eh = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ei = *(*int32)(unsafe.Add(a, uint32(B+12)))
	aT = eh
	bT = ei
	goto bu
by:
	aW = 0
	if Q == aW {
		aX = aW
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	aX = aW
	goto o
bz:
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW & 7
	goto bA
M:
	if uint32(S) <= 6 {
		g = e
		d = c
		y = S
		k = f
		l = x
		goto c
	}
	ew = base.B2i32(S != 7)
	if S != 7 {
		af = ew
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b0 = base.B2i32(2 < uint32(bZ))
	if 2 < uint32(bZ) {
		g = e
		d = c
		y = b0
		k = f
		l = x
		goto c
	}
	b1 = b0
	goto N
O:
	ey = m.G1
	if ey == 2 {
		goto bB
	}
	aw = e
	ax = c
bC:
	eF = m.G1
	if eF == 2 {
		goto bD
	}
	aZ = 0
bE:
	eM = m.G1
	b3 = 0
	if base.B2i32(eM == b3)|base.B2i32(aZ == b3) != 0 {
		goto bF
	}
	a0 = ax
bG:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aZ == 1) != 0 {
		goto bH
	}
	b5 = aw
bI:
	eS = m.G1
	if eS == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e2 = m.G1
	if e2 == 1 {
		p = e
		q = c
		r = af
		v = i
		s = f
		t = x
		u = 2
		goto a
	}
	h = b9
	goto P
bB:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(b2)))
	eE = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aw = eD
	ax = eE
	goto bC
q:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = b7
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aw
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 8
	b9 = 0
	goto p
bD:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aZ = eL
	goto bE
bF:
	m.StepsLeft = b - 1
	eN = Fn8700(m, ax)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		b6 = ax
		b7 = 0
		goto q
	}
	a0 = eN
	goto bG
bH:
	m.StepsLeft = b - 1
	eQ = Fn8663(m, aw, a0)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	eR = m.G1
	if eR == b4 {
		b6 = a0
		b7 = b4
		goto q
	}
	b5 = eQ
	goto bI
bJ:
	b9 = b5
	goto p
Q:
	switch h - 1 {
	case 0, 2:
		g = e
		d = c
		y = h
		k = f
		l = x
		goto c
	default:
	}
	ag = base.B2i32(x == 0)
	goto R
S:
	ca = e4
	goto T
U:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(j == 3) != 0 {
		goto bK
	}
	a1 = e
bL:
	e8 = m.G1
	if e8 == 0 {
		C = a1
		D = ag
		goto j
	}
	z = a1
	goto V
bK:
	m.StepsLeft = b - 1
	e6 = Fn7464(m, e, h, 3697)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		p = e
		q = c
		r = h
		v = i
		s = f
		t = ag
		u = 3
		goto a
	}
	a1 = e6
	goto bL
W:
	T = ag
	goto X
Y:
	if T != 0 {
		U = z
		goto g
	}
	if z&2 != 0 {
		U = z
		goto g
	}
	fb = *(*int32)(unsafe.Add(a, uint32(z)))
	if fb&31 != 10 {
		U = z
		goto g
	}
	goto Z
aa:
	fd = m.G1
	if fd == 2 {
		goto bM
	}
	ay = z
	a2 = h
bN:
	fk = m.G1
	fl = m.G1
	if fl == 2 {
		goto bO
	}
	cc = 0
bP:
	if base.B2i32(fk == 0)|base.B2i32(cc == 0) != 0 {
		goto bQ
	}
	cd = ay
bR:
	fu = m.G1
	if fu == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fE = m.G1
	if fE == 1 {
		p = z
		q = c
		r = h
		v = i
		s = f
		t = T
		u = 4
		goto a
	}
	a3 = cf
	goto ab
bM:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 8
	fh = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(cb)))
	fj = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ay = fi
	a2 = fj
	goto bN
bT:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = a2
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 8
	cf = 0
	goto r
bO:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cc = fr
	goto bP
bQ:
	m.StepsLeft = b - 1
	fs = Fn4304(m, ay, a2, 3697)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bT
	}
	cd = fs
	goto bR
bS:
	cf = cd
	goto r
ac:
	m.StepsLeft = b - 1
	fH = Fn7497(m, U, h)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		p = U
		q = c
		r = h
		v = i
		s = f
		t = T
		u = 5
		goto a
	}
	cg = fH
	goto ad
ae:
	ah = f
	goto af
ag:
	ch = fJ
	goto ah
ai:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 6) != 0 {
		goto bU
	}
	a4 = c
bV:
	fO = m.G1
	if fO == 0 {
		g = C
		d = a4
		y = h
		k = ah
		l = D
		goto c
	}
	E = a4
	goto aj
bU:
	m.StepsLeft = b - 1
	fM = Fn7464(m, c, h, 3697)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		p = C
		q = c
		r = h
		v = i
		s = ah
		t = D
		u = 6
		goto a
	}
	a4 = fM
	goto bV
ak:
	V = ah
	goto al
am:
	if V != 0 {
		ai = E
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(E)))
	if fR&31 != 10 {
		ai = E
		goto k
	}
	goto an
ao:
	fT = m.G1
	if fT == 2 {
		goto bW
	}
	az = E
	a5 = h
bX:
	f0 = m.G1
	f1 = m.G1
	if f1 == 2 {
		goto bY
	}
	cj = 0
bZ:
	if base.B2i32(f0 == 0)|base.B2i32(cj == 0) != 0 {
		goto b0
	}
	ck = az
b1:
	ga = m.G1
	if ga == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gk = m.G1
	if gk == 1 {
		p = C
		q = E
		r = h
		v = i
		s = V
		t = D
		u = 7
		goto a
	}
	a6 = cm
	goto ap
bW:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 8
	fX = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ci)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	az = fY
	a5 = fZ
	goto bX
b3:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = az
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = a5
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	cm = 0
	goto s
bY:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cj = f7
	goto bZ
b0:
	m.StepsLeft = b - 1
	f8 = Fn4304(m, az, a5, 3697)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto b3
	}
	ck = f8
	goto b1
b2:
	cm = ck
	goto s
aq:
	m.StepsLeft = b - 1
	gn = Fn7497(m, ai, h)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		p = C
		q = ai
		r = h
		v = i
		s = V
		t = D
		u = 8
		goto a
	}
	cn = gn
	goto ar
as:
	aA = y
	goto at
au:
	if aA != 0 {
		aa = g
		bh = d
		cM = aA
		cS = i
		goto aQ
	}
	if d&1 == 0 {
		aj = base.B2i32(d == 0)
		goto av
	}
	co = 1
	cp = d >> (uint(co) % 32)
	cN = base.F64_convert_i32_s(cp)
	cq = g >> (uint(co) % 32)
	cO = base.F64_convert_i32_s(cq)
	if cp != 0 {
		goto b4
	}
	if cq == 0 {
		goto b5
	}
	w = base.F64_mul(base.F64_mul(base.F64_copysign(float64(1), cN), cO), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto b
b4:
	w = base.F64_div(cO, cN)
	goto b
b5:
	w = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
aw:
	if aj != 0 {
		al = g
		H = aj
		J = i
		goto h
	}
	if d&2 != 0 {
		al = g
		H = aj
		J = i
		goto h
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	W = gt&31 - 4
	goto ax
ay:
	switch W {
	case 0:
		bc = g
		cP = i
		goto aE
	default:
		al = g
		H = W
		J = i
		goto h
	case 6:
	}
	aB = g >> 1
	goto az
aA:
	a7 = 0
	gw = m.G1
	if gw == 2 {
		goto b6
	}
	ak = aB
	cr = a7
	cs = a7
b7:
	gE = m.G1
	if gE == 2 {
		goto b8
	}
	ct = a7
b9:
	gL = m.G1
	if gL == 0 {
		goto ca
	}
	aC = cr
	aD = cs
cb:
	gN = m.G1
	cv = 0
	if base.B2i32(gN == cv)|base.B2i32(ct == cv) != 0 {
		goto cc
	}
	G = aC
cd:
	gQ = m.G1
	if gQ == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g1 = m.G1
	if g1 == 1 {
		p = aB
		q = d
		r = W
		v = i
		s = k
		t = l
		u = 9
		goto a
	}
	aE = cz
	goto aB
b6:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 12
	gA = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(a8)))
	gC = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ak = gB
	cr = gC
	cs = gD
	goto b7
cf:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ak
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aD
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 12
	cz = 0
	goto t
b8:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ct = gK
	goto b9
ca:
	cu = ak >> 31
	gM = *(*int32)(unsafe.Add(a, _consts[57]))
	aC = gM
	aD = cu ^ ak - cu
	goto cb
cc:
	a9 = 1
	m.StepsLeft = b - 1
	gO = Fn4220(m, aC, a9, a9)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == a9 {
		goto cf
	}
	G = gO
	goto cd
ce:
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if ba&16384 != 0 {
		goto cg
	}
	gR = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = aD
	cx = ba
	cy = 1
ch:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cy
	if ak < 0 {
		goto ci
	}
cj:
	cz = G
	goto t
cg:
	cw = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	cx = cw
	cy = aD
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(G))) = cx & -8193
	goto cj
aC:
	m.StepsLeft = b - 1
	ih = Fn4311(m, aE, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		p = aE
		q = d
		r = W
		v = i
		s = k
		t = l
		u = 10
		goto a
	}
	bi = ih
	goto aD
aF:
	cA = bc >> 1
	cQ = base.F64_convert_i32_s(cA)
	bj = *(*float64)(unsafe.Add(a, uint32(d+12)))
	if base.F64_ne(bj, float64(0)) != 0 {
		goto ck
	}
	if cA == 0 {
		goto cl
	}
	w = base.F64_mul(base.F64_mul(base.F64_copysign(float64(1), bj), cQ), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto b
ck:
	w = base.F64_div(cQ, bj)
	goto b
cl:
	w = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	aF = n + 12
	X = n + 8
	goto aH
aI:
	cB = 1
	m.StepsLeft = b - 1
	Fn7432(m, aF, X, cB)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == cB {
		p = aF
		q = X
		r = H
		v = J
		s = k
		t = l
		u = 11
		goto a
	}
	goto aJ
aK:
	ha = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = hb
	goto aL
aM:
	cC = 1
	m.StepsLeft = b - 1
	hd = Fn10882(m, aG, 3729, cC, n)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == cC {
		p = aG
		q = X
		r = H
		v = J
		s = k
		t = l
		u = 12
		goto a
	}
	aH = hd
	goto aN
aO:
	cD = 0
	hg = m.G1
	if hg == 2 {
		goto cm
	}
	o = aH
	cE = cD
	K = float64(0)
cn:
	hn = m.G1
	if hn == 2 {
		goto co
	}
	Y = cD
cp:
	hu = m.G1
	if hu != 0 {
		goto cq
	}
	be = base.B2i32(o == 0)
cr:
	hv = m.G1
	if hv == 0 {
		goto cs
	}
	bf = be
ct:
	hx = m.G1
	cH = 0
	if base.B2i32(hx == cH)|base.B2i32(Y == cH) != 0 {
		goto cu
	}
cv:
	hz = m.G1
	if hz == 0 {
		goto cw
	}
	cI = bf
cx:
	hA = m.G1
	if hA == 0 {
		goto cy
	}
	Z = cI
cz:
	hC = m.G1
	if hC == 0 {
		goto cA
	}
cB:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(Y == 1) != 0 {
		goto cC
	}
	bk = K
cD:
	hF = m.G1
	if hF == 0 {
		goto cE
	}
	bl = bk
cF:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(Y == 2) != 0 {
		goto cG
	}
	bm = bl
cH:
	hI = m.G1
	if hI == 0 {
		goto cI
	}
	bn = bm
cJ:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(Y == 3) != 0 {
		goto cK
	}
cL:
	hL = m.G1
	if hL == 0 {
		goto cM
	}
	cR = bn
cN:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(Y == 4) != 0 {
		goto cO
	}
	cL = o
cP:
	hP = m.G1
	if hP == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hZ = m.G1
	if hZ == 1 {
		p = aH
		q = X
		r = H
		v = J
		s = k
		t = l
		u = 13
		goto a
	}
	bo = ab
	goto aP
cm:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 16
	hk = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(bd)))
	ii = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	o = hl
	cE = hm
	K = ii
	goto cn
e:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = an
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = o
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = am
	*(*float64)(unsafe.Add(a, uint32(bg)+8)) = ao
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 16
	ab = float64(0)
	goto d
co:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	Y = ht
	goto cp
cq:
	be = cE
	goto cr
cs:
	if be == 0 {
		goto cR
	}
cS:
	cF = 0
	cG = base.B2i32(o&1 == cF)
	if cG == cF {
		goto cT
	}
	bf = cG
	goto ct
cR:
	hw = base.B2i32(o&3 == 0)
	if o&3 == 0 {
		cI = hw
		goto cx
	}
	goto cS
cT:
	ab = base.F64_convert_i32_s(o >> 1)
	goto d
cu:
	m.StepsLeft = b - 1
	Fn5144(m, o, 25187822)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		am = bf
		ao = K
		an = 0
		goto e
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	hB = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = hB&31 - 4
	goto cz
cA:
	switch Z {
	case 0:
		goto cU
	case 1:
		bn = K
		goto cJ
	default:
		cR = K
		goto cN
	case 6:
	case 11:
		bl = K
		goto cF
	}
	goto cB
cU:
	ij = *(*float64)(unsafe.Add(a, uint32(o+12)))
	ab = ij
	goto d
cC:
	m.StepsLeft = b - 1
	ik = Fn4279(m, o)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	hE = m.G1
	if hE == cJ {
		am = Z
		ao = K
		an = cJ
		goto e
	}
	bk = ik
	goto cD
cE:
	ab = bk
	goto d
cG:
	m.StepsLeft = b - 1
	il = Fn7691(m, o)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		am = Z
		ao = bl
		an = 2
		goto e
	}
	bm = il
	goto cH
cI:
	ab = bm
	goto d
cK:
	m.StepsLeft = b - 1
	Fn5144(m, o, 25187822)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		am = Z
		ao = bn
		an = 3
		goto e
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	cK = 4
	m.StepsLeft = b - 1
	hN = Fn7668(m, o, cK, 25187822, 3505)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		am = Z
		ao = cR
		an = cK
		goto e
	}
	cL = hN
	goto cP
cQ:
	im = *(*float64)(unsafe.Add(a, uint32(cL+12)))
	ab = im
	goto d
aR:
	aI = math.Float64frombits(uint64(0x7ff8000000000000))
	if aa == 0 {
		w = aI
		goto b
	}
	if aa&2 != 0 {
		w = aI
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if h2&31 != 10 {
		w = aI
		goto b
	}
	bp = aI
	goto aS
aT:
	m.StepsLeft = b - 1
	in = Fn4311(m, aa, bh)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		p = aa
		q = bh
		r = cM
		v = bp
		s = k
		t = l
		u = 14
		goto a
	}
	cT = in
	goto aU
aV:
	m.G0 = n + 16
	m.StepsLeft = b
	return w
}
func Fn8131(m *base.Module, l0 int32, l1 int32) int32 {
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
	dP = *(*int32)(unsafe.Add(a, _consts[95]))
	am = dP
	goto d
bd:
	dO = *(*int32)(unsafe.Add(a, _consts[96]))
	am = dO
	goto d
be:
	dN = *(*int32)(unsafe.Add(a, _consts[97]))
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
	dT = Fn10017(m, aF)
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
	eg = *(*int32)(unsafe.Add(a, _consts[98]))
	aH = eg
	aI = cj
	goto bn
bo:
	if aH == 0 {
		goto bu
	}
	ei = *(*int32)(unsafe.Add(a, _consts[99]))
	if ei == 0 {
		bv = aH
		goto m
	}
	m.StepsLeft = b - 1
	ck = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ck
	aJ = ck
	goto bp
bu:
	bv = 28494704
	goto m
bq:
	m.StepsLeft = b - 1
	ek = Fn11195(m, aJ)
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
	eF = Fn9431(m, aM, an, ao)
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
	eN = *(*int32)(unsafe.Add(a, _consts[95]))
	cy = eN
	goto by
bv:
	eM = *(*int32)(unsafe.Add(a, _consts[96]))
	aU = eM
	goto p
bw:
	eL = *(*int32)(unsafe.Add(a, _consts[97]))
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
	eP = *(*int32)(unsafe.Add(a, _consts[100]))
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
	fa = Fn9499(m, 28476920, aY, cC)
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
	Fn5112(m, 25237038, 0)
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
	Fn5112(m, 25237038, 0)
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
	fQ = Fn10873(m, ar, bK, cK)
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
	f7 = Fn10882(m, i, 158, 2, f)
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
	gb = Fn9984(m, z)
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
	ge = Fn8128(m, l, i, av, n)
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
	bP = 3854
	bQ = a5
	bR = 3855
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
	gF = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(a7))) = gF
	a8 = a7
	goto ca
cb:
	m.StepsLeft = b - 1
	gH = Fn5295(m, bP, bQ, bR, a6, a8)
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
	gZ = *(*int32)(unsafe.Add(a, _consts[40]))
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
	hn = *(*int32)(unsafe.Add(a, _consts[98]))
	bc = hn
	bd = c4
	goto cp
cq:
	if bc == 0 {
		goto cw
	}
	hp = *(*int32)(unsafe.Add(a, _consts[99]))
	if hp == 0 {
		bY = bc
		goto v
	}
	m.StepsLeft = b - 1
	c5 = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = c5
	be = c5
	goto cr
cw:
	bY = 28494704
	goto v
cs:
	m.StepsLeft = b - 1
	hr = Fn11195(m, be)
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
	hM = Fn9431(m, bh, az, aA)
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
	hU = Fn10002(m, g)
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
	bo = 25368500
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
	ie = Fn9537(m, bo)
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
	Fn8125(m, b5, b2, b3)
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
func Fn8345(m *base.Module, l0 int32) int32 {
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
	cV = Fn8259(m, ah)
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
	bB = base.B2i32(W == 27860108)
	if W == 27860108 {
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
	Fn5122(m, ai, 27860108)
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
	da = Fn8268(m, c, aj, l, n)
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
	dI = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	dJ = Fn4625(m)
	a = m.M
	b = m.StepsLeft
	a8 = dI
	a9 = dJ
	goto av
aw:
	m.StepsLeft = b - 1
	dL = Fn9521(m, a8, ap, a7, a9)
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
	*(*int32)(unsafe.Add(a, _consts[88])) = 58
	ec = *(*int32)(unsafe.Add(a, _consts[102]))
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
	av = 27860044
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
	cg = Fn11141(m)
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
	eB = Fn5659(m, bo, bl, bm, av)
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
	eS = Fn7648(m, s)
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
	cp = *(*int32)(unsafe.Add(a, _consts[39]))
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
	eY = Fn8268(m, aE, 0, l, n)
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
	Fn5123(m, ag, 25248697)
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
func Fn8444(m *base.Module, l0 int32, l1 int32) int32 {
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
	d9 = Fn5821(m, 48)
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
	ec = Fn5821(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 27867952
	*(*int64)(unsafe.Add(a, uint32(H))) = 770
	bT = H
	goto h
x:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	P = *(*int32)(unsafe.Add(a, _consts[39]))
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
	eu = Fn5821(m, 98328)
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
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103]))) = 0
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
	eP = Fn12406(m, af)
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
	Fn8445(m, f, ag)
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
	e8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if e8 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn12741(m, ah)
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
	Fn5846(m, fd, int32(int64(b9)+int64(int32(12)<<(uint(aX)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5846(m, aj, 24)
	a = m.M
	b = m.StepsLeft
	aY = aj
	goto K
a8:
	b7 = *(*int32)(unsafe.Add(a, _consts[38]))
	if b7 == 0 {
		goto bb
	}
	R = b7
bc:
	if R == 0 {
		ai = R
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, _consts[63]))
	if fa != 0 {
		ai = R
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R+328)))
	m.StepsLeft = b - 1
	Fn5746(m, fb, ah)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	fc = Fn5628(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, fc, ah)
	a = m.M
	b = m.StepsLeft
	goto e
bb:
	m.StepsLeft = b - 1
	aV = Fn11141(m)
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
	fe = *(*int32)(unsafe.Add(a, uint32(aX<<3)+uint32(_consts[104])))
	b9 = fe << 2
	goto ba
L:
	ca = 1
	m.StepsLeft = b - 1
	fg = Fn5660(m, ca, 36)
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
	fm = Fn5745(m, C, 56)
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
	fq = Fn5745(m, C, 4)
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
	fw = Fn5745(m, w, 4)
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
	fP = Fn5821(m, 48)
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
	fS = Fn5821(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 27867952
	*(*int64)(unsafe.Add(a, uint32(L))) = 770
	ck = L
	goto k
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	U = *(*int32)(unsafe.Add(a, _consts[39]))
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
	f9 = Fn5821(m, 98328)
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
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103]))) = 0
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
	gv = Fn12406(m, ao)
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
	Fn11492(m, X, bf, bg)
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
	hp = Fn8435(m, at, as)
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
	hw = *(*int32)(unsafe.Add(a, _consts[37]))
	if hw != 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn12741(m, F)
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
	Fn5846(m, hB, int32(int64(cW)+int64(int32(12)<<(uint(br)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5846(m, bq, 24)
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
	cU = *(*int32)(unsafe.Add(a, _consts[38]))
	if cU == 0 {
		goto b3
	}
	Y = cU
b4:
	if Y == 0 {
		aw = Y
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, _consts[63]))
	if hy != 0 {
		aw = Y
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	m.StepsLeft = b - 1
	Fn5746(m, hz, F)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	hA = Fn5628(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, hA, F)
	a = m.M
	b = m.StepsLeft
	goto f
b3:
	m.StepsLeft = b - 1
	bo = Fn11141(m)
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
	hC = *(*int32)(unsafe.Add(a, uint32(br<<3)+uint32(_consts[104])))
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
	Fn11492(m, ac, bv, bw)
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
	ii = *(*int32)(unsafe.Add(a, _consts[37]))
	if ii != 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn12741(m, B)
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
	Fn5846(m, in, int32(int64(df)+int64(int32(12)<<(uint(bB)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5846(m, G, 24)
	a = m.M
	b = m.StepsLeft
	goto aF
cl:
	dd = *(*int32)(unsafe.Add(a, _consts[38]))
	if dd == 0 {
		goto co
	}
	ad = dd
cp:
	if ad == 0 {
		aD = ad
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, _consts[63]))
	if ik != 0 {
		aD = ad
		goto d
	}
	il = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	m.StepsLeft = b - 1
	Fn5746(m, il, B)
	a = m.M
	b = m.StepsLeft
	goto g
d:
	m.StepsLeft = b - 1
	im = Fn5628(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, im, B)
	a = m.M
	b = m.StepsLeft
	goto g
co:
	m.StepsLeft = b - 1
	bz = Fn11141(m)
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
	io = *(*int32)(unsafe.Add(a, uint32(bB<<3)+uint32(_consts[104])))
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
	Fn12407(m, bD, dj)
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
	Fn12407(m, bH, dv)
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
func Fn9262(m *base.Module, l0 int32, l1 int32) int32 {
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
	cC = *(*int32)(unsafe.Add(a, _consts[105]))
	at = cC
	A = 2
	c = bv
	goto k
l:
	m.StepsLeft = b - 1
	cE = Fn7644(m, e, at)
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
	bz = base.B2i32(S == 27866396)
	if S == 27866396 {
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
	Fn5122(m, C, 27866396)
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
	if ax == 27866396 {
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
	Fn5122(m, av, 27866396)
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
	bL = base.B2i32(U == 27866396)
	if U == 27866396 {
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
	Fn5122(m, F, 27866396)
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
	Fn9237(m, d, 4416, K)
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
	bU = base.B2i32(Y == 27866396)
	if Y == 27866396 {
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
	Fn5122(m, G, 27866396)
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
	Fn9237(m, t, 4416, aB)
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
	if aD == 27866396 {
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
	Fn5122(m, aC, 27866396)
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
	Fn9237(m, N, 4416, aa)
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
	Fn5123(m, Q, 25185331)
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
	Fn5123(m, R, 25185331)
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
	Fn5123(m, aF, 25185331)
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
	Fn5123(m, aG, 25185331)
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
	Fn5123(m, br, 25185331)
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
func Fn9447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	eC = Fn9446(m, o, p, t)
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
func Fn9538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = Fn4651(m, p, c, l)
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
	b7 = Fn4651(m, D, c, l)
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
func Fn9640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dE = Fn4607(m, g)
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
	dH = *(*int32)(unsafe.Add(a, _consts[56]))
	if dH <= bO {
		a8 = 0
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[50])))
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
	dO = Fn9612(m, g)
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
	dZ = Fn8959(m, d, c, Q, Q)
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
	d6 = Fn8959(m, d, c, ae, L)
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
	ec = Fn9611(m, N, d)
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
	eh = Fn9611(m, ai, d)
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
	en = *(*int32)(unsafe.Add(a, _consts[53]))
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
	eF = Fn9635(m, c, e, a0, d)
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
	eK = Fn9635(m, w, e, a2, d)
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
func Fn9987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	co = Fn9989(m, S, p, d)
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
	cK = Fn9990(m, b, e, d)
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
	cV = Fn9987(m, b, O, o, t)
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
	c2 = Fn4650(m, x, p, P)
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
func Fn10603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, er, es, et, eu, ev, A, ew, ex, ey, ez, eA, eB, eC, d, x int32
	var b7, ad, b8, O, B, eD, eE, eF, eG, eH, eI, eJ, e, eK, b9, aY int32
	var aZ, c, eL, ca, a0, eM, eN, eO, eP, eQ, a1, eR, eS, eT, P, cb int32
	var cc, eU, eV, eW, eX, eY, eZ, e0, a2, e1, e2, a3, e3, e4, e5, e6 int32
	var ae, a4, e7, cd, e8, e9, a5, fa, fb, ce, fc, fd, cf, cg, fe, ff int32
	var fg, fh, fi, fj, a6, fk, fl, fm, fn, fo, fp, af, fq, a7, ch, a8 int32
	var fr, a9, fs, ft, fu, fv, fw, ci, fx, fy, cj, ck, fz, fA, fB, fC int32
	var fD, fE, fF, cl, fG, fH, cm, fI, ag, ah, fJ, fK, cn, ai, fL, co int32
	var fM, fN, cp, ba, fO, fP, fQ, fR, fS, fT, fU, cq, fV, fW, fX, cr int32
	var cs, fY, v, fZ, f0, ct, f1, cu, H, aj, f2, ak, f3, f4, al, Q int32
	var R, f5, f6, f7, am, f8, cv, f9, cw, cx, an, I, ao, ap, ga, cy int32
	var cz, cA, cB, bb, q, p, r, gb, gc, J, gd, aq, ge, gf, ar, gg int32
	var cC, gh, S, gi, gj, gk, gl, gm, as, gn, gp, gq, gr, at, cD, cE int32
	var cF, gs, gt, gu, gv, gw, gx, gy, cG, gz, gA, bc, cH, cI, cJ, cK int32
	var cL, gB, au, gC, cM, av, cN, aw, gD, cO, gE, cP, cQ, cR, cS, cT int32
	var gF, bd, be, gG, cU, bf, gH, gI, gJ, gK, gL, gM, gN, gO, ax, gP int32
	var gQ, gR, gS, gT, cV, ay, K, gU, cW, gV, gW, gX, gY, gZ, T, g0 int32
	var g1, g2, g3, g4, az, bg, aA, bh, bi, g5, g6, g7, g8, g9, ha, hb int32
	var bj, hc, cX, hd, he, bk, hf, hg, bl, hh, hi, cY, hj, cZ, hk, c0 int32
	var c1, c2, hl, hm, hn, ho, hp, hq, U, hr, hs, ht, c3, hu, aB, hv int32
	var hw, c4, bm, hx, aC, hy, bn, hz, hA, hB, hC, hD, c5, hE, hF, aD int32
	var c6, hG, hH, hI, hJ, hK, hL, hM, c7, hN, c8, C, c9, hO, hP, hQ int32
	var da, hR, hS, bo, hT, db, hU, hV, hW, hX, hY, hZ, h0, dc, h1, h2 int32
	var h3, dd, h4, bp, h5, V, bq, de, df, h6, h7, dg, y, aE, L, br int32
	var h8, dh, h9, ia, ib, ic, id, di, ie, ig, aF, dj, ih, bs, ii, ij int32
	var ik, il, im, in, io, ip, dk, iq, ir, bt, is, dl, it, iu, bu, iv int32
	var iw, ix, iy, iz, iA, dm, iB, iC, iD, dn, iE, s, iF, do, aG, o int32
	var iG, dp, dq, dr, t, bv, bw, iH, bx, iI, iJ, ds, u, aH, by, iK int32
	var dt, bz, N, bA, aI, aJ, W, iL, iM, iN, aK, iO, du, dv, aL, D int32
	var w, iP, iQ, aM, iR, dw, iS, iT, iU, iV, iW, dx, iX, iY, E, dy int32
	var iZ, i0, i1, i2, i3, i4, i5, dz, i6, i7, bB, i8, i9, bC, ja, dA int32
	var dB, jb, jc, dC, dD, jd, je, jf, jg, jh, ji, jj, dE, jk, jl, jm int32
	var dF, jn, X, jo, jp, jq, jr, js, jt, ju, jv, jw, aN, jx, jy, jz int32
	var jA, jB, jC, jD, jE, dG, jF, jG, jH, jI, jJ, jK, jL, dH, jM, jN int32
	var jO, jP, jQ, dI, jR, dJ, jS, jT, aO, jU, dK, jV, Y, jW, jX, jY int32
	var jZ, j0, aP, j1, j2, j3, j4, aQ, dL, dM, dN, j5, j6, j7, j8, j9 int32
	var ka, kb, dO, kc, kd, bD, dP, dQ, dR, dS, dT, ke, aR, kf, dU, aS int32
	var dV, aT, kg, dW, kh, dX, dY, dZ, d0, d1, ki, bE, bF, kj, d2, bG int32
	var kk, kl, km, kn, ko, kp, kq, kr, aU, ks, kt, ku, kv, kw, kx, d3 int32
	var Z, aa, ky, d4, kz, kA, kB, kC, kD, ab, kE, kF, kG, kH, kI, bH int32
	var bI, aV, bJ, bK, kJ, kK, kL, kM, kN, kO, kP, bL, kQ, d5, kR, kS int32
	var bM, kT, kU, bN, kV, kW, d6, kX, kY, d7, d8, d9, kZ, k0, k1, k2 int32
	var k3, k4, ac, k5, k6, k7, k8, k9, la, ea, eb, ec, ed, ee, lb, z int32
	var lc, ef, ld, le, bO, lf, eg, lg, bP, bQ, bR, bS, bT, lh, bU, bV int32
	var bW, bX, bY, li, lj, aW, lk, ll, lm, eh, bZ, b0, b1, b2, b3, b4 int32
	var b5, ln, lo, aX, lp, lq, lr, ei, ej, ek, el, em, en, eo, ep, ls int32
	var lt, b6, lu, lv, lw, f, g, h, i, j, k, l, n, lx, ly, lz int32
	var lA, lB, lC, F, lD, lE, lF int32
	var eq int64
	_ = kW
	G = 0
	er = m.G1
	if er == 2 {
		goto H
	}
	d = l0
	x = l1
	b7 = G
	ad = G
	b8 = G
	O = G
	B = G
I:
	eD = m.G1
	if eD == 2 {
		goto J
	}
	e = G
K:
	eK = m.G1
	if eK == 0 {
		goto L
	}
	aZ = b7
	c = b8
M:
	eL = m.G1
	ca = 0
	if base.B2i32(eL == ca)|base.B2i32(e == ca) != 0 {
		goto N
	}
O:
	fo = m.G1
	if fo == 0 {
		goto P
	}
	af = aZ
Q:
	fq = m.G1
	if fq == 0 {
		goto R
	}
	a8 = af
S:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	v = a8
U:
	fZ = m.G1
	if fZ == 0 {
		goto V
	}
	H = ad
	aj = O
W:
	f2 = m.G1
	if f2 == 0 {
		goto X
	}
	al = v
	Q = aj
	R = B
Y:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
	am = al
aa:
	f8 = m.G1
	if f8 == 0 {
		goto ab
	}
	cw = am
	cx = H
ac:
	an = cw
	I = cx
	ao = Q
	ap = R
b:
	ga = m.G1
	if ga != 0 {
		goto ad
	}
	cy = d + 16
	if I != 0 {
		goto ae
	}
	cz = cy
af:
	cA = cy
	cB = cz
ag:
	bb = cA
	q = ao
	p = ap
	r = cB
d:
	gb = m.G1
	if gb == 0 {
		goto ah
	}
	J = bb
ai:
	gd = m.G1
	if gd == 0 {
		goto aj
	}
	aq = x
ak:
	ge = m.G1
	if ge == 0 {
		goto al
	}
	ar = aq
am:
	gg = m.G1
	if ar != 0 {
		goto an
	}
	cC = 1
ao:
	if cC != 0 {
		goto ap
	}
aq:
	gT = m.G1
	if gT == 0 {
		goto ar
	}
	ay = ar
	K = J
as:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 4) != 0 {
		goto at
	}
	aB = ay
au:
	hv = m.G1
	if hv == 0 {
		goto av
	}
	c4 = aB
	bm = K
aw:
	hx = m.G1
	if hx != 0 {
		goto ax
	}
	aC = c + 4
ay:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(e == 5) != 0 {
		goto az
	}
	bp = aC
aA:
	h5 = m.G1
	if h5 == 0 {
		goto aB
	}
	y = bp
	aE = bm
	L = r
	br = q
aC:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 6) != 0 {
		goto aD
	}
	s = p
aE:
	iF = m.G1
	if iF == 0 {
		goto aF
	}
	aG = aE
	o = br
aG:
	iG = m.G1
	if iG == 0 {
		goto aH
	}
	dr = aG
aI:
	t = y
	bv = dr
	bw = L
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = m.G1
	if iH == 0 {
		goto aK
	}
	aI = t
	aJ = bv
	W = bw
aL:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(e == 7) != 0 {
		goto aM
	}
	aK = aJ
aN:
	iO = m.G1
	if iO == 0 {
		goto aO
	}
	dv = aK
aP:
	aL = aI
	D = dv
	w = W
c:
	iP = m.G1
	if iP == 0 {
		goto aQ
	}
	aM = aL
aR:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(e == 8) != 0 {
		goto aS
	}
	X = aM
aT:
	jo = m.G1
	if jo == 0 {
		goto aU
	}
aV:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(e == 9) != 0 {
		goto aW
	}
	dJ = X
aX:
	jS = m.G1
	if jS == 0 {
		goto aY
	}
	aO = dJ
aZ:
	jU = m.G1
	if aO != 0 {
		goto a0
	}
	dK = 1
a1:
	if dK != 0 {
		goto a2
	}
a3:
	kw = m.G1
	if kw == 0 {
		goto a4
	}
	Z = aO
	aa = D
a5:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(e == 11) != 0 {
		goto a6
	}
a7:
	k9 = m.G1
	if k9 == 0 {
		goto a8
	}
a9:
	ea = Z
	eb = aa
	ec = w
	ed = o
	ee = s
ba:
	lb = m.G1
	if lb == 0 {
		goto bb
	}
bc:
	bP = ea
	bQ = eb
	bR = ec
	bS = ed
	bT = ee
e:
	lh = m.G1
	if lh == 0 {
		goto bd
	}
	bU = bP
	bV = bQ
	bW = bR
	bX = bS
	bY = bT
be:
	li = m.G1
	if li == 0 {
		goto bf
	}
	aW = d
bg:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 12) != 0 {
		goto bh
	}
bi:
	lm = m.G1
	if lm == 0 {
		goto bj
	}
	eh = aW
	bZ = bU
	b0 = bV
	b1 = bW
	b2 = c
	b3 = e
	b4 = bX
	b5 = bY
bk:
	ln = m.G1
	if ln == 0 {
		goto bl
	}
	aX = eh
bm:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(b3 == 13) != 0 {
		goto bn
	}
bo:
	lr = m.G1
	if lr == 0 {
		goto bp
	}
	ei = aX
	ej = bZ
	ek = b0
	el = b1
	em = b2
	en = b3
	eo = b4
	ep = b5
bq:
	ls = m.G1
	if ls == 0 {
		goto br
	}
	b6 = ei
bs:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(en == 14) != 0 {
		goto bt
	}
bu:
	lw = m.G1
	if lw == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 28
	ev = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(A)))
	ex = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(A)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(A)+24))
	eC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = ew
	x = eC
	b7 = ex
	ad = ez
	b8 = ey
	O = eA
	B = eB
	goto I
a:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = n
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 28
	m.StepsLeft = b
	return 0
J:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	e = eJ
	goto K
L:
	b9 = m.G0
	aY = b9 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = x
	aZ = b9
	c = aY
	goto M
N:
	a0 = 0
	eM = m.G1
	if eM == 2 {
		goto bw
	}
	P = d
	cb = a0
	cc = a0
bx:
	eU = m.G1
	if eU == 2 {
		goto by
	}
	a2 = a0
bz:
	e1 = m.G1
	if e1 == 0 {
		goto bA
	}
	ae = cb
	a4 = cc
bB:
	e7 = m.G1
	cd = 0
	if base.B2i32(e7 == cd)|base.B2i32(a2 == cd) != 0 {
		goto bC
	}
	a5 = P
bD:
	fa = m.G1
	if fa == 0 {
		goto bE
	}
bF:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(a2 == 1) != 0 {
		goto bG
	}
bH:
	fd = m.G1
	if fd == 0 {
		goto bI
	}
f:
	fn = m.G1
	if fn == 1 {
		f = d
		g = x
		h = aZ
		i = ad
		j = c
		k = O
		l = B
		n = 0
		goto a
	}
	goto O
bw:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(a1)))
	eS = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	P = eR
	cb = eT
	cc = eS
	goto bx
g:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cg
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a4
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	goto f
by:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	a2 = e0
	goto bz
bA:
	e2 = m.G0
	a3 = e2 - 16
	m.G0 = a3
	eq = *(*int64)(unsafe.Add(a, uint32(P+80)))
	if eq == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	e5 = Fn4407(m, eq)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		goto h
	}
i:
	m.G0 = a3 + 16
	goto f
h:
	e6 = *(*int32)(unsafe.Add(a, _consts[106]))
	ae = a3
	a4 = e6
	goto bB
bJ:
	e3 = *(*int32)(unsafe.Add(a, _consts[38]))
	if e3 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	e4 = Fn8377(m)
	a = m.M
	b = m.StepsLeft
	if e4 != 0 {
		goto i
	}
	goto h
bC:
	m.StepsLeft = b - 1
	e8 = Fn4410(m, P)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		cf = P
		cg = 0
		goto g
	}
	a5 = e8
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5082(m, a4, 25210003, ae)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fc = m.G1
	if fc == ce {
		cf = a5
		cg = ce
		goto g
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	af = base.B2i32(fp&1 == 0)
	goto Q
R:
	if af == 0 {
		goto bK
	}
	ch = af
bL:
	bb = ch
	q = O
	p = B
	r = d + 16
	goto d
bM:
	a8 = a7
	goto S
bK:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a7 != 0 {
		goto bM
	}
	ch = a7
	goto bL
T:
	a9 = 0
	fs = m.G1
	if fs == 2 {
		goto bN
	}
	cj = a9
	ck = a9
bO:
	fz = m.G1
	if fz == 2 {
		goto bP
	}
	cl = a9
bQ:
	fG = m.G1
	if fG == 0 {
		goto bR
	}
	ag = cj
	ah = ck
bS:
	fJ = m.G1
	if fJ == 0 {
		goto bT
	}
	ai = ag
bU:
	fL = m.G1
	co = 0
	if base.B2i32(fL == co)|base.B2i32(cl == co) != 0 {
		goto bV
	}
	cp = ai
bW:
	ba = cp
j:
	fO = m.G1
	if fO == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cs = 1
	fY = m.G1
	if fY == cs {
		f = d
		g = x
		h = a8
		i = ad
		j = c
		k = O
		l = B
		n = cs
		goto a
	}
	v = cr
	goto U
bN:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 8
	fw = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ci)))
	fy = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	cj = fx
	ck = fy
	goto bO
bY:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ai
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = ah
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	cr = 0
	goto k
bP:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cl = fF
	goto bQ
bR:
	fH = m.G0
	cm = fH - 16
	m.G0 = cm
	fI = *(*int32)(unsafe.Add(a, _consts[98]))
	ag = fI
	ah = cm
	goto bS
bT:
	if ag == 0 {
		goto bZ
	}
	fK = *(*int32)(unsafe.Add(a, _consts[99]))
	if fK == 0 {
		ba = ag
		goto j
	}
	m.StepsLeft = b - 1
	cn = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cn
	ai = cn
	goto bU
bZ:
	ba = 28494704
	goto j
bV:
	m.StepsLeft = b - 1
	fM = Fn11195(m, ai)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bY
	}
	cp = fM
	goto bW
bX:
	m.G0 = ah + 16
	cr = ba
	goto k
V:
	if v == 0 {
		goto l
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+72))))
	if f0 != 0 {
		goto l
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(v+73))))
	if ct == 0 {
		bb = v
		q = ct
		p = B
		r = d + 16
		goto d
	}
l:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cu = 0
	H = cu
	aj = base.B2i32(f1&1 == cu)
	goto W
X:
	if aj != 0 {
		an = v
		I = H
		ao = aj
		ap = B
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+96)))
	f3 = base.B2i32(ak == 0)
	if ak == 0 {
		an = v
		I = H
		ao = ak
		ap = f3
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	al = f4
	Q = ak
	R = c + 8
	goto Y
Z:
	m.StepsLeft = b - 1
	f6 = Fn9431(m, Q, al, R)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		f = d
		g = x
		h = al
		i = H
		j = c
		k = Q
		l = R
		n = 2
		goto a
	}
	am = f6
	goto aa
ab:
	cv = base.B2i32(am == 0)
	if am == 0 {
		an = cv
		I = H
		ao = Q
		ap = R
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = cv
	cx = f9
	goto ac
ad:
	cA = an
	cB = I
	goto ag
ae:
	cz = I
	goto af
ah:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(r+78))))
	J = gc & 1
	goto ai
aj:
	if J != 0 {
		bU = x
		bV = J
		bW = r
		bX = q
		bY = p
		goto be
	}
	aq = base.B2i32(x != 2)
	goto ak
al:
	if aq != 0 {
		c4 = aq
		bm = J
		goto aw
	}
	gf = *(*int32)(unsafe.Add(a, _consts[38]))
	ar = gf
	goto am
an:
	cC = gg
	goto ao
ap:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 3) != 0 {
		goto b0
	}
b1:
	goto aq
b0:
	S = 0
	gi = m.G1
	if gi == 2 {
		goto b2
	}
	at = c
	cD = S
	cE = S
	cF = S
b3:
	gs = m.G1
	if gs == 2 {
		goto b4
	}
	cG = S
b5:
	gz = m.G1
	if gz == 0 {
		goto b6
	}
	cM = S
	av = cD
	cN = cE
	aw = cF
b7:
	gD = m.G1
	if gD == 0 {
		goto b8
	}
	be = cN
b9:
	gG = m.G1
	cU = 0
	if base.B2i32(gG == cU)|base.B2i32(cG == cU) != 0 {
		goto ca
	}
m:
	gI = m.G1
	if gI == 0 {
		goto cb
	}
n:
	gS = m.G1
	if gS == 1 {
		f = d
		g = ar
		h = J
		i = r
		j = c
		k = q
		l = p
		n = 3
		goto a
	}
	goto b1
b2:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 16
	gm = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(as)))
	gp = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = gn
	cD = gr
	cE = gp
	cF = gq
	goto b3
cc:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = bf
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = av
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 16
	goto n
b4:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cG = gy
	goto b5
b6:
	gA = m.G0
	bc = gA - 16
	m.G0 = bc
	cH = *(*int32)(unsafe.Add(a, _consts[37]))
	cI = *(*int32)(unsafe.Add(a, _consts[38]))
	if cI != 0 {
		au = cI
		goto o
	}
	m.StepsLeft = b - 1
	cJ = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cJ
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	if cL == cK {
		au = cK
		goto o
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	au = gB
o:
	gC = *(*int32)(unsafe.Add(a, uint32(cH+44)))
	cM = base.B2i32(au != gC)
	av = bc
	cN = au
	aw = cH
	goto b7
b8:
	if cM == 0 {
		goto cd
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[38]))
	if cQ != 0 {
		bd = cQ
		goto p
	}
	m.StepsLeft = b - 1
	cR = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cR
	cS = 0
	cT = *(*int32)(unsafe.Add(a, uint32(cR+28)))
	if cT == cS {
		bd = cS
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	bd = gF
p:
	be = bd
	goto b9
cd:
	cO = aw + 48
	gE = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = gE + 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	*(*int32)(unsafe.Add(a, uint32(at))) = cP
	goto m
ca:
	bf = 0
	m.StepsLeft = b - 1
	Fn11485(m, be, aw, bf, bf, at)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto cc
	}
	goto m
cb:
	m.G0 = av + 16
	goto n
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cV = c + 8
	ay = cV
	K = cV
	goto as
at:
	cW = 0
	gV = m.G1
	if gV == 2 {
		goto ce
	}
	az = 4954
	bg = d
	aA = ay
	bh = K
	bi = cW
cf:
	g5 = m.G1
	if g5 == 2 {
		goto cg
	}
	bj = cW
ch:
	hc = m.G1
	cX = 0
	if base.B2i32(hc == cX)|base.B2i32(bj == cX) != 0 {
		goto ci
	}
	bk = aA
cj:
	hf = m.G1
	if hf == 0 {
		goto ck
	}
	bl = bi
cl:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(bj == 1) != 0 {
		goto cm
	}
	cZ = az
cn:
	hk = m.G1
	if hk == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hu = m.G1
	if hu == 1 {
		f = d
		g = ay
		h = K
		i = r
		j = c
		k = q
		l = p
		n = 4
		goto a
	}
	aB = c3
	goto au
ce:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 20
	gZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(T)))
	g1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	az = g0
	bg = g4
	aA = g1
	bh = g2
	bi = g3
	goto cf
r:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = c2
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(U))) = az
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = c1
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 20
	c3 = 0
	goto q
cg:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bj = hb
	goto ch
ci:
	m.StepsLeft = b - 1
	hd = Fn5697(m, aA)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		c0 = aA
		c1 = bi
		c2 = 0
		goto r
	}
	bk = hd
	goto cj
ck:
	m.StepsLeft = b - 1
	hg = Fn5303(m)
	a = m.M
	b = m.StepsLeft
	bl = hg
	goto cl
cm:
	m.StepsLeft = b - 1
	hi = Fn10254(m, az, bg, bk, bh, 0, bl)
	a = m.M
	b = m.StepsLeft
	cY = 1
	hj = m.G1
	if hj == cY {
		c0 = bk
		c1 = bl
		c2 = cY
		goto r
	}
	cZ = hi
	goto cn
co:
	c3 = cZ
	goto q
av:
	hw = *(*int32)(unsafe.Add(a, _consts[38]))
	if hw == 0 {
		ea = aB
		eb = K
		ec = r
		ed = q
		ee = p
		goto ba
	}
	bP = aB
	bQ = K
	bR = r
	bS = q
	bT = p
	goto e
ax:
	aC = c4
	goto ay
az:
	bn = 0
	hz = m.G1
	if hz == 2 {
		goto cp
	}
	aD = aC
	c6 = bn
cq:
	hG = m.G1
	if hG == 2 {
		goto cr
	}
	c7 = bn
cs:
	hN = m.G1
	if hN == 0 {
		goto ct
	}
	C = c6
	c9 = bn
cu:
	hO = m.G1
	if hO == 0 {
		goto cv
	}
cw:
	hQ = m.G1
	da = 0
	if base.B2i32(hQ == da)|base.B2i32(c7 == da) != 0 {
		goto cx
	}
	bo = C
cy:
	hT = m.G1
	if hT == 0 {
		goto cz
	}
cA:
	db = bo
cB:
	hU = m.G1
	if hU == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h4 = m.G1
	if h4 == 1 {
		f = d
		g = aC
		h = bm
		i = r
		j = c
		k = q
		l = p
		n = 5
		goto a
	}
	bp = dd
	goto aA
cp:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 8
	hD = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(c5)))
	hF = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aD = hE
	c6 = hF
	goto cq
cD:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = 0
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = C
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 8
	dd = 0
	goto s
cr:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	c7 = hM
	goto cs
ct:
	c8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	C = c8
	c9 = base.B2i32(c8 == 0)
	goto cu
cv:
	if c9 != 0 {
		goto t
	}
	if C&3 != 0 {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(C)))
	if hP&31 == 5 {
		db = C
		goto cB
	}
t:
	goto cw
cx:
	m.StepsLeft = b - 1
	hR = Fn7668(m, C, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cD
	}
	bo = hR
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo
	goto cA
cC:
	dd = db
	goto s
aB:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if bq == 0 {
		eh = d
		bZ = bp
		b0 = bq
		b1 = V
		b2 = c
		b3 = e
		b4 = q
		b5 = p
		goto bk
	}
	de = V + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	h6 = base.B2i32(df&32 == 0)
	if df&32 == 0 {
		goto cE
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = h7
cF:
	y = dg
	aE = bq
	L = V
	br = h6
	goto aC
cE:
	dg = de
	goto cF
aD:
	dh = 0
	h9 = m.G1
	if h9 == 2 {
		goto cG
	}
	aF = L
	dj = dh
cH:
	ih = m.G1
	if ih != 0 {
		goto cI
	}
	bs = 0
cJ:
	ii = m.G1
	ij = m.G1
	if ij == 2 {
		goto cK
	}
	dk = dh
cL:
	if base.B2i32(ii == 0)|base.B2i32(dk == 0) != 0 {
		goto cM
	}
	bt = aF
cN:
	is = m.G1
	if is == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iE = m.G1
	if iE == 1 {
		f = d
		g = y
		h = aE
		i = L
		j = c
		k = br
		l = p
		n = 6
		goto a
	}
	s = dn
	goto aE
cP:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aF
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bs
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	dn = 0
	goto u
cG:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 8
	id = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(di)))
	ig = *(*int32)(unsafe.Add(a, uint32(di)+4))
	aF = ie
	dj = ig
	goto cH
cI:
	bs = dj
	goto cJ
cK:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	dk = ip
	goto cL
cM:
	m.StepsLeft = b - 1
	iq = Fn4607(m, aF)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		goto cP
	}
	bt = iq
	goto cN
cO:
	if bt < 0 {
		bu = bs
		goto v
	}
	dl = bt & 16777215
	it = *(*int32)(unsafe.Add(a, _consts[56]))
	if it <= dl {
		bu = 0
		goto v
	}
	iu = *(*int32)(unsafe.Add(a, uint32(dl<<4)+uint32(_consts[50])))
	bu = iu
v:
	dn = bu
	goto u
aF:
	do = y + aE
	aG = base.B2i32(uint32(do) <= uint32(y))
	o = do
	goto aG
aH:
	if aG != 0 {
		aL = y
		D = aG
		w = L
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	dq = base.B2i32(dp == 0)
	if dp == 0 {
		aL = y
		D = dq
		w = L
		goto c
	}
	dr = dq
	goto aI
aK:
	if uint32(o) <= uint32(t) {
		ei = d
		ej = t
		ek = bv
		el = bw
		em = c
		en = e
		eo = o
		ep = s
		goto bq
	}
	bx = t + 2
	if uint32(o) < uint32(bx) {
		u = t
		goto w
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if iI != 58 {
		u = t
		goto w
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if iJ == 58 {
		goto cQ
	}
	ds = t
cR:
	u = ds
w:
	if uint32(o) <= uint32(u) {
		N = u
		bA = bx
		goto x
	}
	aH = u
	by = o - u
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if iK == 58 {
		N = aH
		bA = by
		goto x
	}
	dt = 1
	bz = by - dt
	if bz != 0 {
		aH = aH + dt
		by = bz
		goto cS
	}
	N = o
	bA = bz
x:
	if N == u {
		aL = N
		D = u
		w = bA
		goto c
	}
	aI = N
	aJ = u
	W = N - u
	goto aL
cQ:
	ds = bx
	goto cR
aM:
	m.StepsLeft = b - 1
	iM = Fn9987(m, aJ, W, s, 0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		f = d
		g = aI
		h = aJ
		i = W
		j = c
		k = o
		l = s
		n = 7
		goto a
	}
	aK = iM
	goto aN
aO:
	du = base.B2i32(aK == 10)
	if aK == 10 {
		t = aI
		bv = du
		bw = W
		goto aJ
	}
	dv = du
	goto aP
aQ:
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = iQ
	goto aR
aS:
	dw = 0
	iS = m.G1
	if iS == 2 {
		goto cT
	}
	E = aM
	dy = dw
cU:
	iZ = m.G1
	if iZ == 2 {
		goto cV
	}
	dz = dw
cW:
	i6 = m.G1
	if i6 == 0 {
		goto cX
	}
	bB = dy
cY:
	i8 = m.G1
	if i8 == 0 {
		goto cZ
	}
	bC = bB
c0:
	ja = m.G1
	dA = 0
	if base.B2i32(ja == dA)|base.B2i32(dz == dA) != 0 {
		goto c1
	}
	dC = E
c2:
	dD = dC
c3:
	jd = m.G1
	if jd == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jn = m.G1
	if jn == 1 {
		f = d
		g = aM
		h = D
		i = w
		j = c
		k = o
		l = s
		n = 8
		goto a
	}
	X = dF
	goto aT
cT:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 8
	iW = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(dx)))
	iY = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	E = iX
	dy = iY
	goto cU
c5:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = E
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = bC
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 8
	dF = 0
	goto y
cV:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	dz = i5
	goto cW
cX:
	i7 = *(*int32)(unsafe.Add(a, uint32(E)))
	bB = base.B2i32(i7&18432 == 2048)
	goto cY
cZ:
	if bB != 0 {
		dD = E
		goto c3
	}
	m.StepsLeft = b - 1
	i9 = Fn7625(m, E)
	a = m.M
	b = m.StepsLeft
	bC = i9
	goto c0
c1:
	dB = 1
	m.StepsLeft = b - 1
	jb = Fn9528(m, bC, E, dB)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == dB {
		goto c5
	}
	dC = jb
	goto c2
c4:
	dF = dD
	goto y
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	goto aV
aW:
	jq = m.G1
	if jq == 2 {
		goto c6
	}
	aN = X
c7:
	jx = m.G1
	jy = m.G1
	if jy == 2 {
		goto c8
	}
	dG = 0
c9:
	if base.B2i32(jx == 0)|base.B2i32(dG == 0) != 0 {
		goto da
	}
db:
	jG = m.G1
	if jG == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jR = m.G1
	if jR == 1 {
		f = d
		g = X
		h = D
		i = w
		j = c
		k = o
		l = s
		n = 9
		goto a
	}
	dJ = dI
	goto aX
c6:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	aN = jw
	goto c7
dd:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = 0
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + dH
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = aN
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + dH
	dI = 0
	goto z
c8:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	dG = jE
	goto c9
da:
	m.StepsLeft = b - 1
	Fn8364(m, aN)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		goto dd
	}
	goto db
dc:
	dI = aN
	goto z
aY:
	jT = *(*int32)(unsafe.Add(a, _consts[38]))
	aO = jT
	goto aZ
a0:
	dK = jU
	goto a1
a2:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(e == 10) != 0 {
		goto de
	}
df:
	goto a3
de:
	Y = 0
	jW = m.G1
	if jW == 2 {
		goto dg
	}
	aQ = c
	dL = Y
	dM = Y
	dN = Y
dh:
	j5 = m.G1
	if j5 == 2 {
		goto di
	}
	dO = Y
dj:
	kc = m.G1
	if kc == 0 {
		goto dk
	}
	dU = Y
	aS = dL
	dV = dM
	aT = dN
dl:
	kg = m.G1
	if kg == 0 {
		goto dm
	}
	bF = dV
dn:
	kj = m.G1
	d2 = 0
	if base.B2i32(kj == d2)|base.B2i32(dO == d2) != 0 {
		goto do
	}
A:
	kl = m.G1
	if kl == 0 {
		goto dp
	}
B:
	kv = m.G1
	if kv == 1 {
		f = d
		g = aO
		h = D
		i = w
		j = c
		k = o
		l = s
		n = 10
		goto a
	}
	goto df
dg:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 16
	j0 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	j2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = j1
	dL = j4
	dM = j2
	dN = j3
	goto dh
dq:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = bG
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aS
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 16
	goto B
di:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	dO = kb
	goto dj
dk:
	kd = m.G0
	bD = kd - 16
	m.G0 = bD
	dP = *(*int32)(unsafe.Add(a, _consts[37]))
	dQ = *(*int32)(unsafe.Add(a, _consts[38]))
	if dQ != 0 {
		aR = dQ
		goto C
	}
	m.StepsLeft = b - 1
	dR = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dR
	dS = 0
	dT = *(*int32)(unsafe.Add(a, uint32(dR+28)))
	if dT == dS {
		aR = dS
		goto C
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dT+12)))
	aR = ke
C:
	kf = *(*int32)(unsafe.Add(a, uint32(dP+44)))
	dU = base.B2i32(aR != kf)
	aS = bD
	dV = aR
	aT = dP
	goto dl
dm:
	if dU == 0 {
		goto dr
	}
	dY = *(*int32)(unsafe.Add(a, _consts[38]))
	if dY != 0 {
		bE = dY
		goto D
	}
	m.StepsLeft = b - 1
	dZ = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dZ
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ+28)))
	if d1 == d0 {
		bE = d0
		goto D
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d1+12)))
	bE = ki
D:
	bF = bE
	goto dn
dr:
	dW = aT + 48
	kh = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = kh + 1
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dX
	goto A
do:
	bG = 0
	m.StepsLeft = b - 1
	Fn11485(m, bF, aT, bG, bG, aQ)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		goto dq
	}
	goto A
dp:
	m.G0 = aS + 16
	goto B
a4:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kx
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d3 = c + 8
	Z = d3
	aa = d3
	goto a5
a6:
	d4 = 0
	kz = m.G1
	if kz == 2 {
		goto ds
	}
	bH = 4954
	bI = d
	aV = Z
	bJ = aa
	bK = d4
dt:
	kJ = m.G1
	if kJ == 2 {
		goto du
	}
	bL = d4
dv:
	kQ = m.G1
	d5 = 0
	if base.B2i32(kQ == d5)|base.B2i32(bL == d5) != 0 {
		goto dw
	}
	bM = aV
dx:
	kT = m.G1
	if kT == 0 {
		goto dy
	}
	bN = bK
dz:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(bL == 1) != 0 {
		goto dA
	}
dB:
	kY = m.G1
	if kY == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	k8 = m.G1
	if k8 == 1 {
		f = d
		g = Z
		h = aa
		i = w
		j = c
		k = o
		l = s
		n = 11
		goto a
	}
	goto a7
ds:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 20
	kD = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(ab)))
	kF = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bH = kE
	bI = kI
	aV = kF
	bJ = kG
	bK = kH
	goto dt
F:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = d9
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bH
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d8
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 20
	goto E
du:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	bL = kP
	goto dv
dw:
	m.StepsLeft = b - 1
	kR = Fn5697(m, aV)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		d7 = aV
		d8 = bK
		d9 = 0
		goto F
	}
	bM = kR
	goto dx
dy:
	m.StepsLeft = b - 1
	kU = Fn5303(m)
	a = m.M
	b = m.StepsLeft
	bN = kU
	goto dz
dA:
	m.StepsLeft = b - 1
	kW = Fn10254(m, bH, bI, bM, bJ, 0, bN)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	kX = m.G1
	if kX == d6 {
		d7 = bM
		d8 = bN
		d9 = d6
		goto F
	}
	goto dB
a8:
	la = *(*int32)(unsafe.Add(a, _consts[38]))
	if la != 0 {
		bP = Z
		bQ = aa
		bR = w
		bS = o
		bT = s
		goto e
	}
	goto a9
bb:
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	lc = *(*int32)(unsafe.Add(a, uint32(z+184)))
	ef = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if lc != ef {
		goto G
	}
	ld = *(*int32)(unsafe.Add(a, uint32(z+188)))
	le = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if ld != le {
		goto G
	}
	m.StepsLeft = b - 1
	Fn10100(m, z, ef)
	a = m.M
	b = m.StepsLeft
G:
	bO = z + 48
	lf = *(*int32)(unsafe.Add(a, uint32(bO)))
	eg = lf - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eg
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	lg = *(*int32)(unsafe.Add(a, uint32(bO)))
	if lg == 0 {
		goto dC
	}
dD:
	goto bc
dC:
	*(*int32)(unsafe.Add(a, uint32(z+44))) = 0
	m.StepsLeft = b - 1
	Fn10082(m, z+40)
	a = m.M
	b = m.StepsLeft
	goto dD
bd:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
bf:
	lj = *(*int32)(unsafe.Add(a, _consts[65]))
	aW = lj
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5082(m, aW, 25267852, 0)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		f = aW
		g = bU
		h = bV
		i = bW
		j = c
		k = bX
		l = bY
		n = 12
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	lo = *(*int32)(unsafe.Add(a, _consts[61]))
	aX = lo
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5082(m, aX, 25268054, 0)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		f = aX
		g = bZ
		h = b0
		i = b1
		j = b2
		k = b4
		l = b5
		n = 13
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	lt = *(*int32)(unsafe.Add(a, _consts[61]))
	b6 = lt
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5082(m, b6, 25232470, 0)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		f = b6
		g = ej
		h = ek
		i = el
		j = em
		k = eo
		l = ep
		n = 14
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, _consts[39]))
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
	da = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = da
	fv = *(*int32)(unsafe.Add(a, uint32(da+8)))
	m.StepsLeft = b - 1
	db = Fn10853(m, fv)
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
	fz = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(fz) <= uint32(am) {
		O = aN
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, _consts[93]))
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
	ao = 25187411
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
	f2 = Fn11024(m)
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
	f6 = Fn11146(m, aR)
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
	gb = Fn5090(m, 0, aS, aT, ao, ab)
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
	gh = Fn11001(m, b6, b7, dn, b8)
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
	gw = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn11053(m, C, c, X, 2)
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
	hd = Fn9984(m, s)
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
	hj = Fn7671(m, Q, 5, 25250751, 3377)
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
	hn = Fn9996(m, a2)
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
	hr = *(*int32)(unsafe.Add(a, _consts[6]))
	cv = hr
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5082(m, cv, 25250694, at)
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
	hH = Fn10945(m, J, d, dR, dR)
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
	hK = *(*int32)(unsafe.Add(a, _consts[36]))
	a7 = hK
	goto al
am:
	dS = 0
	m.StepsLeft = b - 1
	hM = Fn10945(m, a7, d, dS, dS)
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
	d1 = bg + 27752836
cr:
	ib = *(*int32)(unsafe.Add(a, uint32(d1)))
	if bf != 0 {
		goto cs
	}
	d2 = bg + 27752804
ct:
	ic = *(*int32)(unsafe.Add(a, uint32(d2)))
	bh = ic
	cD = ib
	goto ch
cq:
	d1 = bg + 27752852
	goto cr
cs:
	d2 = bg + 27752820
	goto ct
ci:
	m.StepsLeft = b - 1
	ie = Fn9535(m, cD, bh)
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
	ii = Fn5254(m, be)
	a = m.M
	b = m.StepsLeft
	cF = ii
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn5255(m, cE, ah, cF)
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
	iR = *(*int32)(unsafe.Add(a, _consts[98]))
	bk = iR
	bl = ef
	goto cC
cD:
	if bk == 0 {
		goto cJ
	}
	iT = *(*int32)(unsafe.Add(a, _consts[99]))
	if iT == 0 {
		cL = bk
		goto x
	}
	m.StepsLeft = b - 1
	eg = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = eg
	bm = eg
	goto cE
cJ:
	cL = 28494704
	goto x
cF:
	m.StepsLeft = b - 1
	iV = Fn11195(m, bm)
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
	jf = Fn9431(m, bp, az, aA)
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
	jB = Fn4448(m, bz, eu, 10)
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
	jQ = Fn10994(m, aB, d, L, ey, aB)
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
	kd = *(*int32)(unsafe.Add(a, _consts[66]))
	bM = kd
	goto cX
cY:
	m.StepsLeft = b - 1
	kf = Fn4010(m, bM, W)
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
	Fn4014(m, H, 0, W, bL, H)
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
	kz = *(*int32)(unsafe.Add(a, _consts[6]))
	bQ = kz
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5082(m, bQ, 25198355, 0)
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
	c2 = 25272699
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
	Fn5110(m, c2, bR)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		goto di
	}
	goto df
dg:
	m.StepsLeft = b - 1
	Fn5113(m)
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
func Fn11295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	Y = bb
	goto Z
aa:
	bd = 1
	m.StepsLeft = b - 1
	Fn10840(m, Y, bd)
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
func Fn12054(m *base.Module, l0 int32, l1 int32) int32 {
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
	do = Fn11667(m, ak, aO, aP, aQ, bL)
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
	dP = Fn12188(m, b, e, g, ao, 0)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(I&255<<2)+uint32(_consts[107])))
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
	ej = Fn11667(m, au, a4, a5, a6, 2)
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
	Fn11976(m, b, Z, b7, b7, b8)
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
	eG = Fn12188(m, b, e, g, ch, ch)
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
	Fn11716(m, be, J, cj)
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
	fK = Fn11613(m, aH, 16, 4)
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
	Fn11716(m, bt, O, cz)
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
func Fn12162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cO = Fn12182(m, c, br, O)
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
	Fn11984(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 27891944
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
	dq = Fn11613(m, T, 48, 4)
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
	Fn12587(m, 25283444, 25298905, 10, 25183140)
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
	if bV == 27883760 {
		aZ = 4
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if ee == 27883772 {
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
	ek = Fn12112(m, c, Z, aa)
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
	Fn11984(m, c)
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
	er = Fn12062(m, c, ai)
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
	Fn11984(m, c)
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
	ey = Fn12060(m, c, aq)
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
	Fn11984(m, c)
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
	eF = Fn12061(m, c, ay)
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
	Fn11679(m, aB, aD, aC, az, 0)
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
	fb = Fn11774(m, aH, bj, bk, aI, bk)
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
func Fn12745(m *base.Module, l0 int32, l1 int32) {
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
	ax = *(*int32)(unsafe.Add(a, _consts[108]))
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
	*(*int32)(unsafe.Add(a, _consts[109])) = i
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
	ar = *(*int32)(unsafe.Add(a, _consts[110]))
	as = int32(1) << (uint(q) % 32)
	if ar&as == 0 {
		goto n
	}
	if q != 31 {
		goto o
	}
	at = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[111])))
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
	ay = 28752040
	az = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = az & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[111]))) = g
	if g != 0 {
		goto v
	}
	aB = 28752044
	aC = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aC & base.I32_rotl(int32(-2), Y)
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
	*(*int32)(unsafe.Add(a, _consts[109])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = ak << 2
	aM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[111])))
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
	aE = *(*int32)(unsafe.Add(a, _consts[113]))
	if aE == d {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, _consts[108]))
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
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	aF = 28752052
	aG = *(*int32)(unsafe.Add(a, _consts[114]))
	aa = aG + f
	*(*int32)(unsafe.Add(a, _consts[114])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa | 1
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	if b != aH {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = ab
	*(*int32)(unsafe.Add(a, _consts[108])) = ab
	m.StepsLeft = e
	return
M:
	*(*int32)(unsafe.Add(a, _consts[108])) = b
	aI = 28752048
	aJ = *(*int32)(unsafe.Add(a, _consts[109]))
	A = aJ + f
	*(*int32)(unsafe.Add(a, _consts[109])) = A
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
	aK = 28752040
	aL = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = aL & base.I32_rotl(int32(-2), int32(uint32(u)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[111]))) = h
	if h != 0 {
		goto H
	}
	aN = 28752044
	aO = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = aO & base.I32_rotl(int32(-2), ak)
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
	am = J + 28752080
	an = *(*int32)(unsafe.Add(a, _consts[112]))
	ao = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if an&ao == 0 {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[115])))
	K = aQ
S:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[115]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	m.StepsLeft = e
	return
R:
	*(*int32)(unsafe.Add(a, _consts[112])) = int32(int64(ao) | int64(an))
	K = am
	goto S
l:
	ap = base.I32_clz(int32(uint32(j) >> 8))
	aq = 1
	q = int32(uint32(j)>>(uint(38-ap)%32))&aq | ap<<(uint(aq)%32) ^ 62
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111]))) = b
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(as) | int64(ar))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 28752344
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
