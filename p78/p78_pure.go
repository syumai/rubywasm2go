package p78

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p68"
	"math"
	"unsafe"
)

func Fn347(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, fn, fo, fp, fq, fr, A, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, w, ay, cS, cT, az, aA, B, C, D, I, x, E int32
	var J, fF, fG, fH, fI, fJ, fK, fL, e, fM, fN, bV, bp, d, fO, cU int32
	var cV, fP, cW, cX, bW, bq, N, fQ, aB, cY, bX, bY, bZ, fR, cZ, fS int32
	var fT, c0, U, fU, c1, c2, fV, c3, Q, b0, fW, fX, c4, fY, b1, fZ int32
	var aC, f0, f1, f2, f3, H, f4, f5, c5, c6, f6, c7, c8, b2, br, bs int32
	var f7, aD, c9, b3, b4, b5, f8, f9, ga, da, db, gb, dc, dd, gc, de int32
	var df, dg, bt, c, bu, Y, Z, gd, ge, gf, aE, K, gg, dh, gh, gi int32
	var gj, b6, gk, L, gl, gm, gn, O, gp, di, bv, an, gq, dj, gr, aa int32
	var gs, gt, gu, dk, dl, b7, dm, b8, dn, do, dp, dq, dr, ds, dt, b9 int32
	var gv, gw, du, dv, dw, gx, dx, gy, gz, dy, gA, dz, dA, ca, gB, bw int32
	var gC, gD, gE, gF, gG, bx, gH, gI, gJ, y, dB, dC, gK, gL, gM, gN int32
	var gO, gP, gQ, dD, gR, gS, dE, dF, by, dG, R, gT, gU, gV, cb, dH int32
	var dI, aF, dJ, dK, cc, dL, dM, gW, dN, dO, cd, gX, dP, gY, gZ, dQ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, bz, hc, hd, he int32
	var hf, ce, cf, ao, ap, hg, hh, dR, bA, bB, P, hi, dS, hj, ab, cg int32
	var hk, hl, hm, dT, dU, ch, dV, ci, dW, dX, dY, dZ, d0, d1, d2, cj int32
	var hn, ho, d3, d4, d5, hp, d6, hq, hr, d7, hs, d8, d9, ck, cl, ht int32
	var bC, hu, hv, hw, hx, hy, bD, hz, hA, hB, z, ea, eb, hC, hD, hE int32
	var hF, hG, hH, hI, ec, hJ, hK, ed, ee, bE, ef, S, hL, hM, hN, cm int32
	var eg, eh, aG, ei, ej, cn, ek, el, hO, em, en, co, hP, eo, hQ, hR int32
	var ep, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, bF, h4, h5 int32
	var h6, h7, h8, h9, eq, cp, T, cq, cr, ia, bG, aq, er, es, ib, ic int32
	var aH, et, eu, cs, ev, ew, ex, ey, ez, eA, bH, aI, bI, ct, eB, id int32
	var ie, aJ, eC, eD, cu, eE, eF, eG, eH, eI, cv, cw, eJ, cx, ar, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, ig, ih, ii, as, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, ij, ik, il, cy, V, ac, cz, ad, bJ, ae, a0, af, ag int32
	var ah, ai, im, cA, eK, cB, eL, in, a1, a2, at, io, eM, ip, iq, ir int32
	var cC, is, bK, it, a3, iu, eN, iv, iw, cD, ix, a4, a5, a6, a7, a8 int32
	var au, a9, ba, bb, bc, bd, be, iy, eO, iz, iA, iB, iC, iD, cE, iE int32
	var iF, iG, bL, cF, eP, iH, iI, iJ, iK, iL, iM, iN, eQ, iO, iP, cG int32
	var iQ, eR, iR, iS, eS, iT, iU, iV, iW, iX, iY, iZ, cH, i0, i1, i2 int32
	var eT, i3, eU, cI, aj, bf, v, bM, bg, cJ, bh, bN, bi, bj, bk, bl int32
	var i4, bO, i5, eV, i6, i7, bP, i8, i9, bQ, bR, ja, eW, jb, jc, jd int32
	var je, eX, eY, cK, jf, eZ, e0, e1, cL, jg, jh, ji, e2, jj, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, jk, jl, jm, jn int32
	var jo, jp, F, jq, jr, js int32
	var jt, W, ju, X, ak, jv, av, bS, e3, e4, e5, e6, e7, e8, cM, e9 float64
	var fa, cN, jw, cO, jx, fb, aw, jy, ax, bT, fc, fd, fe, ff, fg, fh float64
	var cP, fi, fj, cQ, jz, cR, jA, fk, al, bm, bn, am, bo, bU, u float64
	var fl, fm int64
	G = 0
	fn = m.G1
	if fn == 2 {
		goto o
	}
	w = l0
	ay = G
	cS = G
	cT = G
	az = G
	aA = G
	B = G
	C = G
	D = G
	I = G
	x = G
	E = G
	J = G
	W = float64(0)
p:
	fF = m.G1
	if fF == 2 {
		goto q
	}
	e = G
r:
	fM = m.G1
	if fM == 0 {
		goto s
	}
	bp = cS
	d = cT
t:
	fO = m.G1
	if fO == 0 {
		goto u
	}
	bW = ay
	bq = bp
	N = az
v:
	fQ = m.G1
	if fQ == 0 {
		goto w
	}
	bY = bW
	bZ = aA
x:
	fR = m.G1
	cZ = 0
	if base.B2i32(fR == cZ)|base.B2i32(e == cZ) != 0 {
		goto y
	}
z:
	fT = m.G1
	if fT == 0 {
		goto A
	}
	c0 = bY
	U = bZ
B:
	fU = m.G1
	if fU == 0 {
		goto C
	}
	Q = c0
	b0 = bq
D:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	b1 = b0
F:
	fZ = m.G1
	if fZ != 0 {
		goto G
	}
	aC = base.B2i32(b1 == 0)
H:
	f0 = m.G1
	if f0 == 0 {
		goto I
	}
	X = W
J:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	H = w
L:
	f4 = m.G1
	if f4 == 0 {
		goto M
	}
	b2 = Q
	br = aC
	bs = N
N:
	f7 = m.G1
	if f7 == 0 {
		goto O
	}
	b4 = b2
	b5 = U
P:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
R:
	ga = m.G1
	if ga == 0 {
		goto S
	}
	da = b4
	db = b5
T:
	gb = m.G1
	if gb == 0 {
		goto U
	}
	df = da
	dg = br
V:
	bt = H
	c = df
	bu = dg
	Y = bs
	Z = db
	ak = X
W:
	gd = m.G1
	if gd == 0 {
		goto X
	}
	aE = I
	K = J
Y:
	gg = m.G1
	if aE != 0 {
		goto Z
	}
	dh = 1
aa:
	if dh != 0 {
		goto ab
	}
	L = aE
ac:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 5) != 0 {
		goto ad
	}
	O = E
ae:
	gp = m.G1
	if gp == 0 {
		goto af
	}
	bv = bt
	an = bu
ag:
	gq = m.G1
	if gq == 0 {
		goto ah
	}
	aa = bv
ai:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	av = ak
ak:
	gu = m.G1
	if gu == 0 {
		goto al
	}
	ca = aa
	cN = av
am:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
ao:
	ce = ca
	cf = an
	ao = Y
	ap = Z
	aw = cN
e:
	hg = m.G1
	if hg == 0 {
		goto ap
	}
	bA = ce
	bB = cf
	P = x
aq:
	hi = m.G1
	if hi == 0 {
		goto ar
	}
	ab = bA
	cg = bB
as:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
	ax = aw
au:
	hm = m.G1
	if hm == 0 {
		goto av
	}
	ck = ab
	cl = cg
	cQ = ax
aw:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	h8 = m.G1
	if h8 == 0 {
		goto az
	}
	eq = cl
aA:
	cp = ck
	T = eq
	cq = ao
	cr = ap
	al = cQ
f:
	ia = m.G1
	if ia == 0 {
		goto aB
	}
	ar = cp
	aK = c
	aL = T
	aM = cq
	aN = cr
	aO = L
	aP = P
	aQ = O
	aR = K
	bm = al
b:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
aD:
	ii = m.G1
	if ii == 0 {
		goto aE
	}
	as = ar
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
	bn = bm
c:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	il = m.G1
	if il == 0 {
		goto aH
	}
	cy = as
	V = aS
	ac = aT
	cz = aU
	ad = aV
	bJ = B
	ae = C
	a0 = D
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	am = bn
g:
	im = m.G1
	if im == 0 {
		goto aI
	}
	a1 = cy
	a2 = cz
	at = bJ
aJ:
	io = m.G1
	if a1 != 0 {
		goto aK
	}
	eM = 1
aL:
	if eM != 0 {
		goto aM
	}
	bK = a1
aN:
	it = m.G1
	if it == 0 {
		goto aO
	}
	a3 = a0
aP:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
	cD = bK
aR:
	ix = m.G1
	if ix == 0 {
		cI = cD
		aj = V
		bf = ac
		v = d
		bM = a2
		bg = ad
		cJ = at
		bh = ae
		bN = a3
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bU = am
		goto aS
	}
	a4 = cD
	a5 = V
	a6 = ac
	a7 = a2
	a8 = ad
	au = at
	a9 = ae
	ba = a3
	bb = af
	bc = ag
	bd = ah
	be = ai
	bo = am
d:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
	eU = a4
aU:
	cI = eU
	aj = a5
	bf = a6
	v = d
	bM = a7
	bg = a8
	cJ = au
	bh = a9
	bN = ba
	bi = bb
	bj = bc
	bk = bd
	bl = be
	bU = bo
aS:
	i4 = m.G1
	if i4 == 0 {
		goto aV
	}
	bO = cI
aW:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(e == 15) != 0 {
		goto aX
	}
	bP = bM
aY:
	i8 = m.G1
	if i8 == 0 {
		goto aZ
	}
	bQ = bO
	bR = cJ
a0:
	ja = m.G1
	if bR != 0 {
		goto a1
	}
	eW = 1
a2:
	if eW != 0 {
		goto a3
	}
	cK = bQ
a4:
	jf = m.G1
	if jf == 0 {
		goto a5
	}
	cL = aj
a6:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 17) != 0 {
		goto a7
	}
	e2 = cL
a8:
	jj = m.G1
	if jj == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 60
	fr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(A)))
	ft = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	fx = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jt = *(*float64)(unsafe.Add(a, uint32(A)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(A)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(A)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(A)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(A)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(A)+52))
	fD = *(*int32)(unsafe.Add(a, uint32(A)+56))
	fE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	w = fs
	ay = ft
	cS = fE
	cT = fu
	az = fv
	aA = fw
	B = fx
	C = fy
	D = fz
	I = fA
	x = fB
	E = fD
	J = fC
	W = jt
	goto p
a:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = t
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(F)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = r
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 60
	m.StepsLeft = b
	return 0
q:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	e = fL
	goto r
s:
	fN = m.G0
	bV = fN - 80
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+64)) = w
	bp = base.B2i32(w == 0)
	d = bV
	goto t
u:
	if bp != 0 {
		ar = w
		aK = ay
		aL = bp
		aM = az
		aN = aA
		aO = I
		aP = x
		aQ = E
		aR = J
		bm = W
		goto b
	}
	cU = w & 3
	if cU != 0 {
		ar = w
		aK = ay
		aL = cU
		aM = az
		aN = aA
		aO = I
		aP = x
		aQ = E
		aR = J
		bm = W
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	fP = base.B2i32(cV&31 != 12)
	if cV&31 != 12 {
		ar = w
		aK = ay
		aL = fP
		aM = az
		aN = aA
		aO = I
		aP = x
		aQ = E
		aR = J
		bm = W
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cX = cW & -2
	bW = cX
	bq = cX
	N = cW
	goto v
w:
	aB = bW
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = base.B2i32(aB == 17201076)
	if aB == 17201076 {
		c0 = aB
		U = cY
		goto B
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if bX != 0 {
		aB = bX
		goto ba
	}
	bY = bX
	bZ = cY
	goto x
y:
	m.StepsLeft = b - 1
	Fn4019(m, bq, 17201076)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		f = w
		g = bY
		h = bq
		i = d
		j = N
		k = bZ
		l = B
		n = C
		o = D
		p = I
		q = x
		r = E
		s = J
		u = W
		t = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c1 = w + 20
	c2 = N & 1
	if c2 != 0 {
		goto bb
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = fV
bc:
	Q = c3
	b0 = c2
	goto D
bb:
	c3 = c1
	goto bc
E:
	m.StepsLeft = b - 1
	fX = Fn370(m, Q)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	fY = m.G1
	if fY == c4 {
		f = w
		g = Q
		h = b0
		i = d
		j = N
		k = U
		l = B
		n = C
		o = D
		p = I
		q = x
		r = E
		s = J
		u = W
		t = c4
		goto a
	}
	b1 = fX
	goto F
G:
	aC = b1
	goto H
I:
	if aC != 0 {
		bt = w
		c = Q
		bu = aC
		Y = N
		Z = U
		ak = W
		goto W
	}
	ju = *(*float64)(unsafe.Add(a, _consts[0]))
	X = ju
	goto J
K:
	m.StepsLeft = b - 1
	f2 = Fn372(m, w, X)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		f = w
		g = Q
		h = aC
		i = d
		j = N
		k = U
		l = B
		n = C
		o = D
		p = I
		q = x
		r = E
		s = J
		u = X
		t = 2
		goto a
	}
	H = f2
	goto L
M:
	f5 = base.B2i32(H == 0)
	if H == 0 {
		as = H
		aS = Q
		aT = f5
		aU = N
		aV = U
		aW = I
		aX = x
		aY = E
		aZ = J
		bn = X
		goto c
	}
	c5 = H & 3
	if c5 != 0 {
		as = H
		aS = Q
		aT = c5
		aU = N
		aV = U
		aW = I
		aX = x
		aY = E
		aZ = J
		bn = X
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(H)))
	f6 = base.B2i32(c6&31 != 12)
	if c6&31 != 12 {
		as = H
		aS = Q
		aT = f6
		aU = N
		aV = U
		aW = I
		aX = x
		aY = E
		aZ = J
		bn = X
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c8 = c7 & -2
	b2 = c8
	br = c8
	bs = c7
	goto N
O:
	aD = b2
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = base.B2i32(aD == 17201076)
	if aD == 17201076 {
		da = aD
		db = c9
		goto T
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	if b3 != 0 {
		aD = b3
		goto bd
	}
	b4 = b3
	b5 = c9
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4019(m, br, 17201076)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = H
		g = b4
		h = br
		i = d
		j = bs
		k = b5
		l = B
		n = C
		o = D
		p = I
		q = x
		r = E
		s = J
		u = X
		t = 3
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dc = H + 20
	dd = bs & 1
	if dd == 0 {
		goto be
	}
	de = dc
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = H
	df = de
	dg = dd
	goto V
be:
	gc = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = gc
	goto bf
X:
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	gf = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = gf
	K = ge
	goto Y
Z:
	dh = gg
	goto aa
ab:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 4) != 0 {
		goto bg
	}
	b6 = aE
bh:
	gk = m.G1
	if gk == 0 {
		goto bi
	}
bj:
	L = b6
	goto ac
bg:
	m.StepsLeft = b - 1
	gi = Fn7939(m, 16783770, 3)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		f = bt
		g = c
		h = bu
		i = d
		j = Y
		k = Z
		l = B
		n = C
		o = D
		p = aE
		q = x
		r = E
		s = K
		u = ak
		t = 4
		goto a
	}
	b6 = gi
	goto bh
bi:
	*(*int32)(unsafe.Add(a, _consts[2])) = b6
	goto bj
ad:
	m.StepsLeft = b - 1
	gm = Fn364(m, c)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		f = bt
		g = c
		h = bu
		i = d
		j = Y
		k = Z
		l = B
		n = C
		o = D
		p = L
		q = x
		r = E
		s = K
		u = ak
		t = 5
		goto a
	}
	O = gm
	goto ae
af:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = di
	an = di & 128
	goto ag
ah:
	if an != 0 {
		ca = bv
		cN = ak
		goto am
	}
	dj = bv & 4
	if dj != 0 {
		ce = dj
		cf = an
		ao = Y
		ap = Z
		aw = ak
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = gr
	goto ai
aj:
	m.StepsLeft = b - 1
	jv = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		f = aa
		g = c
		h = an
		i = d
		j = Y
		k = Z
		l = B
		n = C
		o = D
		p = L
		q = x
		r = O
		s = K
		u = ak
		t = 6
		goto a
	}
	av = jv
	goto ak
al:
	dk = d + 76
	dl = d + 72
	b7 = d + 68
	bS = base.F64_convert_i32_s(aa)
	if uint32(aa-538000001) < 3392967295 {
		goto h
	}
	if base.B2i32(base.F64_le(av, bS) == 0)&base.F64_ne(av, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	dm = aa << 2
	b8 = dm - 6884477
	if b8 < 0 {
		goto bk
	}
	dq = 146097
	dr = base.I32_div_u_s(b8, dq)
	ds = b8 - dr*dq
	dt = dr
bl:
	fl = base.I64_extend_i32_u(ds|3) * 2939745
	b9 = base.I32_wrap_i64(fl)
	gv = base.B2i32(3598247879 < uint32(b9))
	*(*int32)(unsafe.Add(a, uint32(dk))) = base.I32_wrap_i64(int64(uint64(fl)>>32)) + dt*100 + gv
	gw = base.I32_div_u_s(b9, int32(11758980))
	du = gw*2141 + 197913
	dv = int32(uint32(du) >> 16)
	if 3598247879 < uint32(b9) {
		goto bm
	}
	dw = dv
bn:
	*(*int32)(unsafe.Add(a, uint32(dl))) = dw
	gx = base.I32_div_u_s(du&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b7))) = gx + 1
bo:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+72))
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gA | 4
	dz = dy << 22
	dA = dz | gz<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dA
	ce = dA
	cf = dz
	ao = dy
	ap = b7
	aw = av
	goto e
h:
	if base.F64_gt(av, bS) != 0 {
		goto bp
	}
	e3 = base.F64_floor(base.F64_div(base.F64_add(bS, float64(-1.86721625e+06)), float64(36524.25)))
	e4 = base.F64_sub(base.F64_add(e3, base.F64_convert_i32_s(aa+1)), base.F64_floor(base.F64_mul(e3, float64(0.25))))
bq:
	e5 = base.F64_add(e4, float64(1524))
	e6 = float64(365.25)
	e7 = base.F64_floor(base.F64_div(base.F64_add(e5, float64(-122.1)), e6))
	e8 = base.F64_sub(e5, base.F64_floor(base.F64_mul(e7, e6)))
	cM = base.F64_floor(base.F64_div(e8, float64(30.6001)))
	dx = base.F64_le(cM, float64(13))
	if dx != 0 {
		goto br
	}
	e9 = float64(-4715)
bs:
	*(*int32)(unsafe.Add(a, uint32(dk))) = base.I32_trunc_sat_f64_s(base.F64_add(e7, e9))
	if dx != 0 {
		goto bt
	}
	fa = float64(-13)
bu:
	*(*int32)(unsafe.Add(a, uint32(dl))) = base.I32_trunc_sat_f64_s(base.F64_add(cM, fa))
	*(*int32)(unsafe.Add(a, uint32(b7))) = base.I32_trunc_sat_f64_s(base.F64_sub(e8, base.F64_floor(base.F64_mul(cM, float64(30.6001)))))
	goto bo
bk:
	dn = 6884476 - dm
	do = 146097
	dp = base.I32_div_u_s(dn, do)
	ds = dp*do - dn + 146096
	dt = dp ^ -1
	goto bl
bm:
	dw = dv - 12
	goto bn
bp:
	e4 = bS
	goto bq
br:
	e9 = float64(-4716)
	goto bs
bt:
	fa = float64(-1)
	goto bu
an:
	bw = 0
	gC = m.G1
	if gC == 2 {
		goto bv
	}
	y = c
	dB = bw
	dC = bw
	cO = float64(0)
bw:
	gK = m.G1
	if gK == 2 {
		goto bx
	}
	dD = bw
by:
	gR = m.G1
	if gR == 0 {
		goto bz
	}
	by = dB
	dG = bw
	R = dC
bA:
	gT = m.G1
	if gT == 0 {
		goto bB
	}
	cd = by
bC:
	gX = m.G1
	dP = 0
	if base.B2i32(gX == dP)|base.B2i32(dD == dP) != 0 {
		goto bD
	}
	fb = cO
bE:
	gZ = m.G1
	if gZ == 0 {
		goto bF
	}
i:
	g5 = m.G1
	if g5 == 0 {
		goto bG
	}
j:
	hf = m.G1
	if hf == 1 {
		f = ca
		g = c
		h = an
		i = d
		j = Y
		k = Z
		l = B
		n = C
		o = D
		p = L
		q = x
		r = O
		s = K
		u = cN
		t = 7
		goto a
	}
	goto ao
bv:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 20
	gG = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(bx)))
	gI = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	jw = *(*float64)(unsafe.Add(a, uint32(bx)+12))
	y = gH
	dB = gI
	dC = gJ
	cO = jw
	goto bw
bH:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = y
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(bz)+12)) = cO
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 20
	goto j
bx:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	dD = gQ
	goto by
bz:
	gS = m.G0
	dE = gS - 16
	m.G0 = dE
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	by = dF
	dG = dF & 4
	R = dE
	goto bA
bB:
	if dG != 0 {
		goto i
	}
	if by&2 != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = by | 2
	cb = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dH = 63
	dI = *(*int32)(unsafe.Add(a, uint32(y)+28))
	aF = cb&dH - dI + int32(uint32(cb)>>12)&31*3600 + int32(uint32(cb)>>6)&dH*60
	dJ = 86400
	if 86399 < uint32(aF) {
		goto bJ
	}
	dK = aF
bK:
	if aF < 0 {
		goto bL
	}
	cc = dK
bM:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cc
	dL = cc
	dM = dI
bN:
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dN = dL + dM
	if dN < 0 {
		goto bO
	}
	dO = base.B2i32(86399 < uint32(dN))
bP:
	cd = gW + dO
	goto bC
bI:
	gU = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gV = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dL = gV
	dM = gU
	goto bN
bJ:
	dK = aF - dJ
	goto bK
bL:
	cc = aF + dJ
	goto bM
bO:
	dO = -1
	goto bP
bD:
	m.StepsLeft = b - 1
	jx = Fn366(m, y)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto bH
	}
	fb = jx
	goto bE
bF:
	dQ = 4
	m.StepsLeft = b - 1
	Fn367(m, cd, fb, R+12, R+8, R+dQ)
	a = m.M
	b = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g1 | dQ
	g2 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = g2&131071 | g3<<22 | g4<<17
	goto i
bG:
	m.G0 = R + 16
	goto j
ap:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = dR
	bB = dR & 128
	P = hh
	goto aq
ar:
	if bB != 0 {
		ck = bA
		cl = bB
		cQ = aw
		goto aw
	}
	dS = bA & 4
	if dS != 0 {
		cp = dS
		T = P
		cq = ao
		cr = ap
		al = aw
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = hj
	cg = P
	goto as
at:
	m.StepsLeft = b - 1
	jy = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		f = ab
		g = c
		h = cg
		i = d
		j = ao
		k = ap
		l = B
		n = C
		o = D
		p = L
		q = P
		r = O
		s = K
		u = aw
		t = 8
		goto a
	}
	ax = jy
	goto au
av:
	dT = d + 76
	dU = d + 72
	ch = d + 68
	bT = base.F64_convert_i32_s(ab)
	if uint32(ab-538000001) < 3392967295 {
		goto k
	}
	if base.B2i32(base.F64_le(ax, bT) == 0)&base.F64_ne(ax, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto k
	}
	dV = ab << 2
	ci = dV - 6884477
	if ci < 0 {
		goto bQ
	}
	dZ = 146097
	d0 = base.I32_div_u_s(ci, dZ)
	d1 = ci - d0*dZ
	d2 = d0
bR:
	fm = base.I64_extend_i32_u(d1|3) * 2939745
	cj = base.I32_wrap_i64(fm)
	hn = base.B2i32(3598247879 < uint32(cj))
	*(*int32)(unsafe.Add(a, uint32(dT))) = base.I32_wrap_i64(int64(uint64(fm)>>32)) + d2*100 + hn
	ho = base.I32_div_u_s(cj, int32(11758980))
	d3 = ho*2141 + 197913
	d4 = int32(uint32(d3) >> 16)
	if 3598247879 < uint32(cj) {
		goto bS
	}
	d5 = d4
bT:
	*(*int32)(unsafe.Add(a, uint32(dU))) = d5
	hp = base.I32_div_u_s(d3&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(ch))) = hp + 1
bU:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(d)+68))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hs | 4
	d8 = hr << 17
	d9 = d8 | d7<<22
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d9
	cp = d8
	T = d9
	cq = d7
	cr = ch
	al = ax
	goto f
k:
	if base.F64_gt(ax, bT) != 0 {
		goto bV
	}
	fc = base.F64_floor(base.F64_div(base.F64_add(bT, float64(-1.86721625e+06)), float64(36524.25)))
	fd = base.F64_sub(base.F64_add(fc, base.F64_convert_i32_s(ab+1)), base.F64_floor(base.F64_mul(fc, float64(0.25))))
bW:
	fe = base.F64_add(fd, float64(1524))
	ff = float64(365.25)
	fg = base.F64_floor(base.F64_div(base.F64_add(fe, float64(-122.1)), ff))
	fh = base.F64_sub(fe, base.F64_floor(base.F64_mul(fg, ff)))
	cP = base.F64_floor(base.F64_div(fh, float64(30.6001)))
	d6 = base.F64_le(cP, float64(13))
	if d6 != 0 {
		goto bX
	}
	fi = float64(-4715)
bY:
	*(*int32)(unsafe.Add(a, uint32(dT))) = base.I32_trunc_sat_f64_s(base.F64_add(fg, fi))
	if d6 != 0 {
		goto bZ
	}
	fj = float64(-13)
b0:
	*(*int32)(unsafe.Add(a, uint32(dU))) = base.I32_trunc_sat_f64_s(base.F64_add(cP, fj))
	*(*int32)(unsafe.Add(a, uint32(ch))) = base.I32_trunc_sat_f64_s(base.F64_sub(fh, base.F64_floor(base.F64_mul(cP, float64(30.6001)))))
	goto bU
bQ:
	dW = 6884476 - dV
	dX = 146097
	dY = base.I32_div_u_s(dW, dX)
	d1 = dY*dX - dW + 146096
	d2 = dY ^ -1
	goto bR
bS:
	d5 = d4 - 12
	goto bT
bV:
	fd = bT
	goto bW
bX:
	fi = float64(-4716)
	goto bY
bZ:
	fj = float64(-1)
	goto b0
ax:
	bC = 0
	hu = m.G1
	if hu == 2 {
		goto b1
	}
	z = c
	ea = bC
	eb = bC
	cR = float64(0)
b2:
	hC = m.G1
	if hC == 2 {
		goto b3
	}
	ec = bC
b4:
	hJ = m.G1
	if hJ == 0 {
		goto b5
	}
	bE = ea
	ef = bC
	S = eb
b6:
	hL = m.G1
	if hL == 0 {
		goto b7
	}
	co = bE
b8:
	hP = m.G1
	eo = 0
	if base.B2i32(hP == eo)|base.B2i32(ec == eo) != 0 {
		goto b9
	}
	fk = cR
ca:
	hR = m.G1
	if hR == 0 {
		goto cb
	}
l:
	hX = m.G1
	if hX == 0 {
		goto cc
	}
m:
	h7 = m.G1
	if h7 == 1 {
		f = ck
		g = c
		h = cl
		i = d
		j = ao
		k = ap
		l = B
		n = C
		o = D
		p = L
		q = P
		r = O
		s = K
		u = cQ
		t = 9
		goto a
	}
	goto ay
b1:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 20
	hy = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(bD)))
	hA = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	jz = *(*float64)(unsafe.Add(a, uint32(bD)+12))
	z = hz
	ea = hA
	eb = hB
	cR = jz
	goto b2
cd:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = 0
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = z
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(bF)+12)) = cR
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 20
	goto m
b3:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ec = hI
	goto b4
b5:
	hK = m.G0
	ed = hK - 16
	m.G0 = ed
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = ee
	ef = ee & 4
	S = ed
	goto b6
b7:
	if ef != 0 {
		goto l
	}
	if bE&2 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bE | 2
	cm = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eg = 63
	eh = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aG = cm&eg - eh + int32(uint32(cm)>>12)&31*3600 + int32(uint32(cm)>>6)&eg*60
	ei = 86400
	if 86399 < uint32(aG) {
		goto cf
	}
	ej = aG
cg:
	if aG < 0 {
		goto ch
	}
	cn = ej
ci:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cn
	ek = cn
	el = eh
cj:
	hO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	em = ek + el
	if em < 0 {
		goto ck
	}
	en = base.B2i32(86399 < uint32(em))
cl:
	co = hO + en
	goto b8
ce:
	hM = *(*int32)(unsafe.Add(a, uint32(z)+28))
	hN = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ek = hN
	el = hM
	goto cj
cf:
	ej = aG - ei
	goto cg
ch:
	cn = aG + ei
	goto ci
ck:
	en = -1
	goto cl
b9:
	m.StepsLeft = b - 1
	jA = Fn366(m, z)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cd
	}
	fk = jA
	goto ca
cb:
	ep = 4
	m.StepsLeft = b - 1
	Fn367(m, co, fk, S+12, S+8, S+ep)
	a = m.M
	b = m.StepsLeft
	hS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = hT | ep
	hU = *(*int32)(unsafe.Add(a, uint32(z)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = hU&131071 | hV<<22 | hW<<17
	goto l
cc:
	m.G0 = S + 16
	goto m
az:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eq = h9
	goto aA
aB:
	bG = 1
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	er = base.B2i32(aq&128 == 0)
	if aq&128 == 0 {
		a4 = aq
		a5 = c
		a6 = T
		a7 = bG
		a8 = bG
		au = bG
		a9 = bG
		ba = er
		bb = L
		bc = P
		bd = O
		be = K
		bo = al
		goto d
	}
	if aq&8 != 0 {
		goto cm
	}
	es = aq | 8
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	ib = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = ib + ic
	et = 86400
	if 86399 < uint32(aH) {
		goto cn
	}
	eu = aH
co:
	if aH < 0 {
		goto cp
	}
	cs = eu
cq:
	ev = 3600
	ew = base.I32_div_s(cs, ev)
	ex = cs - ew*ev
	ey = 60
	ez = base.I32_div_s(base.I32_extend16_s(ex), ey)
	eA = T&66977792 | ew<<12 | base.I32_extend16_s(ex-ez*ey) | base.I32_extend16_s(ez)<<6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eA
	bH = es
	aI = eA
cr:
	bI = 1
	ct = int32(uint32(aI)>>11)&62 | bI
	if bH&8 != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH | 8
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = id + ie
	eC = 86400
	if 86399 < uint32(aJ) {
		goto ct
	}
	eD = aJ
cu:
	if aJ < 0 {
		goto cv
	}
	cu = eD
cw:
	eE = 3600
	eF = base.I32_div_s(cu, eE)
	eG = cu - eF*eE
	eH = 60
	eI = base.I32_div_s(base.I32_extend16_s(eG), eH)
	cv = eI * eH
	cw = aI&66977792 | eF<<12 | base.I32_extend16_s(eG-cv) | base.I32_extend16_s(eI)<<6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cw
	eJ = int32(uint32(cw)>>5)&126 | 1
	cx = bH & 128
	if cx != 0 {
		cy = cx
		V = c
		ac = T
		cz = bI
		ad = eJ
		bJ = cw
		ae = ct
		a0 = cv
		af = L
		ag = P
		ah = O
		ai = K
		am = al
		goto g
	}
	a4 = cx
	a5 = c
	a6 = T
	a7 = bI
	a8 = eJ
	au = 1
	a9 = ct
	ba = cv
	bb = L
	bc = P
	bd = O
	be = K
	bo = al
	goto d
cm:
	bH = aq
	aI = T
	goto cr
cn:
	eu = aH - et
	goto co
cp:
	cs = aH + et
	goto cq
cs:
	eB = int32(uint32(aI)>>5) & 126
	cy = eB
	V = c
	ac = T
	cz = bI
	ad = eB | 1
	bJ = aI
	ae = ct
	a0 = er
	af = L
	ag = P
	ah = O
	ai = K
	am = al
	goto g
ct:
	eD = aJ - eC
	goto cu
cv:
	cu = aJ + eC
	goto cw
aC:
	m.StepsLeft = b - 1
	Fn4020(m, ar, 16871513)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = ar
		g = aK
		h = aL
		i = d
		j = aM
		k = aN
		l = B
		n = C
		o = D
		p = aO
		q = aP
		r = aQ
		s = aR
		u = bm
		t = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn4020(m, as, 16871513)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		f = as
		g = aS
		h = aT
		i = d
		j = aU
		k = aV
		l = B
		n = C
		o = D
		p = aW
		q = aX
		r = aY
		s = aZ
		u = bn
		t = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cA = 1
	eK = bJ<<(uint(cA)%32)&126 | cA
	cB = *(*int32)(unsafe.Add(a, uint32(V)+32))
	eL = cB & cA
	if eL != 0 {
		a4 = eL
		a5 = V
		a6 = ac
		a7 = eK
		a8 = ad
		au = cB
		a9 = ae
		ba = a0
		bb = af
		bc = ag
		bd = ah
		be = ai
		bo = am
		goto d
	}
	in = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = in
	a2 = eK
	at = cB
	goto aJ
aK:
	eM = io
	goto aL
aM:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 12) != 0 {
		goto cx
	}
	cC = a1
cy:
	is = m.G1
	if is == 0 {
		goto cz
	}
cA:
	bK = cC
	goto aN
cx:
	m.StepsLeft = b - 1
	iq = Fn7939(m, 16835376, 3)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		f = a1
		g = V
		h = ac
		i = d
		j = a2
		k = ad
		l = at
		n = ae
		o = a0
		p = af
		q = ag
		r = ah
		s = ai
		u = am
		t = 12
		goto a
	}
	cC = iq
	goto cy
cz:
	*(*int32)(unsafe.Add(a, _consts[3])) = cC
	goto cA
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2000000001
	a3 = d + 48
	goto aP
aQ:
	eN = 1
	m.StepsLeft = b - 1
	iv = Fn8625(m, at, bK, eN, a3)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == eN {
		f = bK
		g = V
		h = ac
		i = d
		j = a2
		k = ad
		l = at
		n = ae
		o = a3
		p = af
		q = ag
		r = ah
		s = ai
		u = am
		t = 13
		goto a
	}
	cD = iv
	goto aR
aT:
	eO = 0
	iz = m.G1
	if iz == 2 {
		goto cB
	}
	bL = au
	cF = 2000000001
	eP = eO
cC:
	iH = m.G1
	if iH == 2 {
		goto cD
	}
	eQ = eO
cE:
	iO = m.G1
	if iO == 0 {
		goto cF
	}
	cG = eP
cG:
	iQ = m.G1
	eR = 0
	if base.B2i32(iQ == eR)|base.B2i32(eQ == eR) != 0 {
		goto cH
	}
	eS = bL
cI:
	iT = m.G1
	if iT == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i3 = m.G1
	if i3 == 1 {
		f = a4
		g = a5
		h = a6
		i = d
		j = a7
		k = a8
		l = au
		n = a9
		o = ba
		p = bb
		q = bc
		r = bd
		s = be
		u = bo
		t = 14
		goto a
	}
	eU = eT
	goto aU
cB:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(cE)))
	iF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	bL = iE
	cF = iF
	eP = iG
	goto cC
cK:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bL
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cG
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 12
	eT = 0
	goto n
cD:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	eQ = iN
	goto cE
cF:
	iP = *(*int32)(unsafe.Add(a, _consts[4]))
	cG = iP
	goto cG
cH:
	m.StepsLeft = b - 1
	iR = Fn6870(m, cG, bL, cF)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto cK
	}
	eS = iR
	goto cI
cJ:
	eT = eS
	goto n
aV:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = cI
	bO = v + 32
	goto aW
aX:
	eV = 1
	m.StepsLeft = b - 1
	i6 = Fn8625(m, bM, 43, eV, bO)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == eV {
		f = bO
		g = aj
		h = bf
		i = v
		j = bM
		k = bg
		l = cJ
		n = bh
		o = bN
		p = bi
		q = bj
		r = bk
		s = bl
		u = bU
		t = 15
		goto a
	}
	bP = i6
	goto aY
aZ:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bQ = 1
	bR = base.B2i32(i9&128 == 0)
	goto a0
a1:
	eW = ja
	goto a2
a3:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(e == 16) != 0 {
		goto cL
	}
cM:
	jd = m.G1
	if jd != 0 {
		goto cN
	}
	je = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	eX = 1
	eY = je<<(uint(eX)%32) | eX
cO:
	cK = eY
	goto a4
cL:
	m.StepsLeft = b - 1
	Fn371(m, aj)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		f = bQ
		g = aj
		h = bf
		i = v
		j = bP
		k = bg
		l = bR
		n = bh
		o = bN
		p = bi
		q = bj
		r = bk
		s = bl
		u = bU
		t = 16
		goto a
	}
	goto cM
cN:
	eY = bQ
	goto cO
a5:
	eZ = v + 24
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cK
	*(*int32)(unsafe.Add(a, uint32(v+20))) = bP
	e0 = 16
	*(*int32)(unsafe.Add(a, uint32(v+e0))) = bg
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = int32(uint32(bf)>>(uint(e0)%32))&62 | e1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = int32(uint32(bj)>>21)&30 | e1
	cL = eZ
	goto a6
a7:
	m.StepsLeft = b - 1
	jh = Fn8625(m, bl, bi, 7, v)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		f = cK
		g = cL
		h = bf
		i = v
		j = bP
		k = bg
		l = bR
		n = bh
		o = bN
		p = bi
		q = bj
		r = bk
		s = bl
		u = bU
		t = 17
		goto a
	}
	e2 = jh
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = v - -64
	m.G0 = v + 80
	m.StepsLeft = b
	return e2
}
func Fn473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, fh, fi, fj, fk, fl, F, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, O, aD, bg, dg, G, cq, dh, x, A, ad, y, fx, fy, fz int32
	var fA, fB, fC, fD, H, fE, fF, cr, I, c, fG, di, dj, dk, fH, fI int32
	var dl, fJ, bh, e, fK, bi, fL, bj, dm, bk, aZ, J, fM, dn, do, fN int32
	var dp, bl, bm, bn, fO, bo, fP, fQ, fR, fS, fT, cs, fU, fV, fW, a0 int32
	var dq, dr, fX, fY, fZ, f0, f1, f2, f3, a1, f4, f5, ds, dt, an, du int32
	var a2, f6, f7, f8, dv, f9, ga, ct, gb, bp, gc, a3, gd, ge, dw, gf int32
	var bq, gg, dx, gh, br, gi, gj, gk, cu, gl, cv, gm, gn, gp, bs, bt int32
	var bu, gq, gr, gs, gt, gu, gv, cw, gw, gx, gy, dy, dz, gz, aE, gA int32
	var gB, dA, cx, bv, aF, bw, cy, aG, gC, bx, aH, gD, dB, by, a4, a5 int32
	var gE, bz, gF, gG, gH, gI, dC, aI, gJ, bA, gK, gL, bB, cz, gM, gN int32
	var gO, dD, ae, a6, bC, aJ, af, gP, gQ, ao, dE, bD, gR, ap, cA, aK int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, gS, dQ, dR, dS, bE int32
	var aq, bF, a7, ar, as, gT, bG, dT, a8, dU, dV, gU, dW, dX, dY, C int32
	var d, B, P, u, K, f, gV, dZ, d0, d1, d2, d3, d4, bH, E, gW int32
	var bI, gX, gY, gZ, g0, g1, bJ, g2, g3, g4, g5, bK, cB, d5, d6, g6 int32
	var g7, g8, g9, ha, hb, hc, d7, hd, he, hf, cC, cD, hg, d8, hh, hi int32
	var d9, hj, hk, hl, hm, hn, ho, hp, bL, hq, hr, hs, ea, ht, a9, hu int32
	var eb, hv, hw, ec, hx, hy, v, h, hz, ed, hA, hB, hC, L, hD, hE int32
	var cE, ee, at, au, av, aL, hF, hG, ef, eg, eh, ei, ej, ek, bM, aw int32
	var bN, aM, ai, hH, hI, el, hJ, em, en, eo, ep, eq, hK, bO, bP, bQ int32
	var cF, er, bR, hL, hM, hN, ba, bS, bT, bU, bV, bW, bX, hO, es, hP int32
	var hQ, aN, j, bY, aO, aP, aQ, z, aR, w, hR, et, cG, cH, cI, bb int32
	var aj, cJ, bZ, b0, eu, ev, ew, cK, b1, cL, hS, cM, cN, cO, ak, ag int32
	var ax, ah, al, b2, ex, hT, hU, hV, ey, hW, hX, ez, eA, eB, eC, eD int32
	var hY, cP, cQ, cR, eE, eF, eG, bc, eH, cS, bd, b3, b4, cT, hZ, eI int32
	var b5, b6, b7, cU, b8, b9, eJ, cV, cW, cX, ay, ca, az, eK, eL, eM int32
	var cb, aA, cc, aS, am, h0, h1, eN, h2, eO, eP, eQ, eR, eS, h3, aB int32
	var be, aT, cY, cd, h4, h5, eT, ce, cf, aU, cg, h6, aV, h7, eU, eV int32
	var ch, cZ, c0, c1, ci, c2, c3, c4, h8, cj, h9, ia, ib, ic, id, aW int32
	var ie, ig, ih, ii, ij, ik, aC, ck, c5, cl, eW, eX, il, im, in, io int32
	var ip, iq, ir, eY, is, it, eZ, cm, D, iu, e0, e1, iv, e2, c6, c7 int32
	var c8, iw, e3, ix, iy, c9, iz, iA, iB, da, iC, iD, iE, iF, iG, iH int32
	var iI, aX, iJ, iK, iL, e4, iM, e5, k, l, n, o, p, q, i, r int32
	var g, s, t, iN, iO, iP, cn, iQ, co, iR, e6, cp, iS, db, aY, e7 int32
	var e8, e9, fa, dc, fb, fc, fd, dd, fe, ff, iT, bf, fg, de, df, iU int32
	var iV, iW, iX, iY, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var iZ, i0, i1, i2, i3, i4, N, i5, i6, i7 int32
	_ = iV
	ac = 0
	fh = m.G1
	if fh == 2 {
		goto x
	}
	O = l0
	aD = l1
	bg = l2
	dg = ac
	G = ac
	cq = ac
	dh = ac
	x = ac
	A = ac
	ad = ac
	y = ac
y:
	fx = m.G1
	if fx == 2 {
		goto z
	}
	H = ac
A:
	fE = m.G1
	if fE == 0 {
		goto B
	}
	I = dg
	c = dh
C:
	fG = m.G1
	di = 0
	if base.B2i32(fG == di)|base.B2i32(H == di) != 0 {
		goto D
	}
E:
	fI = m.G1
	if fI == 0 {
		goto F
	}
	bh = bg
	e = cq
G:
	fK = m.G1
	if fK == 0 {
		goto H
	}
	bi = bh
I:
	fL = m.G1
	if fL == 0 {
		goto J
	}
	bk = O
	aZ = aD
	J = bi
K:
	fM = m.G1
	if fM == 0 {
		goto L
	}
	bl = bk
	bm = aZ
	bn = ad
M:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(H == 1) != 0 {
		goto N
	}
	aE = bl
O:
	gA = m.G1
	if gA == 0 {
		goto P
	}
	by = aE
	a4 = bm
	a5 = bn
g:
	gE = m.G1
	if gE != 0 {
		goto Q
	}
	bz = base.B2i32(J&1 == 0)
R:
	gF = m.G1
	if bz|gF != 0 {
		goto S
	}
	aI = J >> 1
T:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	bB = bz
	cz = a5
V:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(H == 3) != 0 {
		goto W
	}
X:
	gO = m.G1
	if gO == 0 {
		goto Y
	}
	dD = bB
	ae = aI
	a6 = J
	bC = I
	aJ = G
	af = cz
Z:
	gP = m.G1
	if gP == 0 {
		goto aa
	}
	dK = dD
	dL = ae
	dM = a6
	dN = bC
	dO = aJ
	dP = af
ab:
	gS = m.G1
	if gS == 0 {
		goto ac
	}
	dR = dL
	dS = dP
ad:
	bE = dK
	aq = dR
	bF = dM
	a7 = dN
	ar = dO
	as = dS
h:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	dW = bE
	dX = bF
	dY = a7
af:
	C = dW
	d = aq
	B = dX
	P = dY
	u = ar
	K = A
	f = as
c:
	gV = m.G1
	if gV == 0 {
		goto ag
	}
	bH = C
	E = P
ah:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(H == 4) != 0 {
		goto ai
	}
	a9 = bH
aj:
	hu = m.G1
	if hu == 0 {
		goto ak
	}
	v = a9
	h = K
al:
	hz = m.G1
	if B != 0 {
		goto am
	}
	ed = 1
an:
	if ed != 0 {
		goto ao
	}
	bR = B
ap:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(H == 6) != 0 {
		goto aq
	}
ar:
	hN = m.G1
	if hN == 0 {
		k = v
		l = d
		n = bR
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	ba = v
	bS = d
	bT = bR
	bU = E
	bV = u
	bW = h
	bX = f
l:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(H == 7) != 0 {
		goto as
	}
at:
	hQ = m.G1
	if hQ == 0 {
		goto au
	}
	aN = ba
	j = bS
	bY = bT
	aO = bU
	aP = bV
	aQ = x
	z = bW
	aR = bX
	w = y
i:
	hR = m.G1
	if hR == 0 {
		goto av
	}
	ch = aN
	cZ = j
	c0 = bY
	c1 = aO
	ci = aP
	c2 = e
	c3 = aQ
	c4 = aR
aw:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(H == 8) != 0 {
		goto ax
	}
	e5 = ch
ay:
	k = e5
	l = cZ
	n = c0
	o = c1
	p = ci
	q = c2
	i = c
	r = c3
	g = z
	s = c4
	t = w
a:
	iN = m.G1
	if iN == 0 {
		goto az
	}
	de = k
	df = l
aA:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(H == 9) != 0 {
		goto aB
	}
aC:
	iX = m.G1
	if iX == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 44
	fl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(F)))
	fn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(F)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(F)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fv = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	O = fm
	aD = fw
	bg = fn
	dg = fo
	G = fp
	cq = fq
	dh = fr
	x = fs
	A = ft
	ad = fu
	y = fv
	goto y
b:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = ab
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = aa
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 44
	m.StepsLeft = b
	return 0
z:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	H = fD
	goto A
B:
	fF = m.G0
	cr = fF - 32
	m.G0 = cr
	I = cr + 24
	c = cr
	goto C
D:
	dj = 0
	dk = 1
	m.StepsLeft = b - 1
	Fn520(m, I, bg, dj, dk)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == dk {
		Q = O
		R = aD
		S = bg
		T = I
		U = G
		V = cq
		W = c
		X = x
		Y = A
		Z = ad
		aa = y
		ab = dj
		goto b
	}
	goto E
F:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dl
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fJ
	bh = base.B2i32(O < 0)
	e = dl
	goto G
H:
	if bh != 0 {
		ba = O
		bS = aD
		bT = bh
		bU = I
		bV = G
		bW = A
		bX = ad
		goto l
	}
	bi = base.B2i32(O == 0)
	goto I
J:
	if bi != 0 {
		dK = O
		dL = aD
		dM = bi
		dN = I
		dO = G
		dP = ad
		goto ab
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	dm = base.B2i32(O != 1)
	if O != 1 {
		ba = O
		bS = dm
		bT = bj
		bU = I
		bV = G
		bW = A
		bX = ad
		goto l
	}
	bk = base.B2i32(bj == 0)
	aZ = dm
	J = bj
	goto K
L:
	if bk != 0 {
		by = bk
		a4 = aZ
		a5 = ad
		goto g
	}
	dn = J & 3
	if dn != 0 {
		by = dn
		a4 = aZ
		a5 = ad
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	fN = base.B2i32(do&31 != 5)
	if do&31 != 5 {
		by = fN
		a4 = aZ
		a5 = ad
		goto g
	}
	dp = 0
	bl = c + 12
	bm = dp
	bn = dp
	goto M
N:
	bo = 0
	fP = m.G1
	if fP == 2 {
		goto aE
	}
	a0 = bl
	dq = bo
	dr = bo
aF:
	fX = m.G1
	if fX == 2 {
		goto aG
	}
	a1 = bo
aH:
	f4 = m.G1
	if f4 == 0 {
		goto aI
	}
	an = dq
	du = bo
	a2 = dr
aJ:
	f6 = m.G1
	if f6 == 0 {
		goto aK
	}
aL:
	f8 = m.G1
	dv = 0
	if base.B2i32(f8 == dv)|base.B2i32(a1 == dv) != 0 {
		goto aM
	}
	ct = an
aN:
	gb = m.G1
	if gb == 0 {
		goto aO
	}
aP:
	bp = ct
aQ:
	gc = m.G1
	if gc != 0 {
		goto aR
	}
	a3 = a2 + 12
aS:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a1 == 1) != 0 {
		goto aT
	}
	bq = bp
aU:
	gg = m.G1
	if gg == 0 {
		goto aV
	}
	br = bq
aW:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(a1 == 2) != 0 {
		goto aX
	}
aY:
	gk = m.G1
	if gk == 0 {
		goto aZ
	}
	cu = br
a0:
	gl = m.G1
	if gl == 0 {
		goto a1
	}
	cv = cu
a2:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(a1 == 3) != 0 {
		goto a3
	}
a4:
	gp = m.G1
	if gp == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dz = 1
	gz = m.G1
	if gz == dz {
		Q = bl
		R = bm
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = bn
		aa = y
		ab = dz
		goto b
	}
	aE = dy
	goto O
aE:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(cs)))
	fV = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	a0 = fU
	dq = fV
	dr = fW
	goto aF
d:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = bu
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bs
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = a2
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 12
	dy = 0
	goto m
aG:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	a1 = f3
	goto aH
aI:
	f5 = m.G0
	ds = f5 - 16
	m.G0 = ds
	dt = *(*int32)(unsafe.Add(a, uint32(a0)))
	an = dt
	du = base.B2i32(dt == 0)
	a2 = ds
	goto aJ
aK:
	if du != 0 {
		goto n
	}
	if an&3 != 0 {
		goto n
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if f7&31 == 5 {
		bp = an
		goto aQ
	}
n:
	goto aL
aM:
	m.StepsLeft = b - 1
	f9 = Fn6094(m, an, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		bs = a0
		bt = an
		bu = 0
		goto d
	}
	ct = f9
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct
	goto aP
aR:
	a3 = a0
	goto aS
aT:
	m.StepsLeft = b - 1
	ge = Fn7614(m, bp, a3)
	a = m.M
	b = m.StepsLeft
	dw = 1
	gf = m.G1
	if gf == dw {
		bs = a3
		bt = bp
		bu = dw
		goto d
	}
	bq = ge
	goto aU
aV:
	if bq != 0 {
		cu = bq
		goto a0
	}
	dx = *(*int32)(unsafe.Add(a, _consts[5]))
	gh = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if gh != 0 {
		cv = dx
		goto a2
	}
	br = dx
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3993(m, br, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bs = a3
		bt = br
		bu = 2
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = a2 + 16
	dy = cu
	goto m
a3:
	m.StepsLeft = b - 1
	Fn3993(m, cv, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		bs = a3
		bt = cv
		bu = 3
		goto d
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch gB - 32 {
	case 0:
		goto a6
	default:
		cx = aE
		bv = bn
	case 11:
		goto a7
	}
o:
	aF = cx
	bw = bm
	cy = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	gC = base.B2i32(aG == 0)
	if aG == 0 {
		bE = aF
		aq = bw
		bF = aG
		a7 = gC
		ar = cy
		as = bv
		goto h
	}
	bx = aF + 1
	if aG == 32 {
		aF = bx
		goto j
	}
	aH = base.I32_extend8_s(aG)
	gD = base.B2i32(4294967290 < uint32(aH-14))
	if 4294967290 < uint32(aH-14) {
		aF = bx
		cy = gD
		goto j
	}
	dB = base.B2i32(uint32(aH-58) < 4294967286)
	if uint32(aH-58) < 4294967286 {
		dD = bx
		ae = bw
		a6 = aG
		bC = aH
		aJ = dB
		af = bv
		goto Z
	}
	aF = bx
	bw = aH + bw*10 - 48
	cy = dB
	goto j
a7:
	cx = aE + 1
	bv = 2
	goto o
a6:
	dA = 1
	cx = aE + dA
	bv = dA
	goto o
Q:
	bz = by
	goto R
S:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(H == 2) != 0 {
		goto a8
	}
	dC = a4
a9:
	aI = dC
	goto T
a8:
	m.StepsLeft = b - 1
	gH = Fn5901(m, J)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		Q = bz
		R = a4
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = a5
		aa = y
		ab = 2
		goto b
	}
	dC = gH
	goto a9
U:
	bA = 0
	gK = base.B2i32(bA < aI)
	if bA < aI {
		bE = gK
		aq = aI
		bF = J
		a7 = I
		ar = G
		as = bA
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, _consts[5]))
	bB = gL
	cz = bA
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, bB, 16865375, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		Q = bB
		R = aI
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = cz
		aa = y
		ab = 3
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gQ = base.B2i32(a6&223 != 70)
	if a6&223 != 70 {
		bE = gQ
		aq = ae
		bF = a6
		a7 = bC
		ar = aJ
		as = af
		goto h
	}
	ao = 0
	if e == ao {
		goto ba
	}
	dE = 32
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch bD {
	case 0, 3:
		C = dE
		d = ae
		B = ao
		P = bD
		u = aJ
		K = A
		f = af
		goto c
	case 1, 2:
		goto bb
	default:
	}
	gR = base.B2i32(bD == 65533)
	if bD == 65533 {
		C = dE
		d = ae
		B = ao
		P = gR
		u = aJ
		K = A
		f = af
		goto c
	}
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = ap*9 + 11
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = 0
	dG = base.B2i32(dF <= aK)
	if dG == dF {
		goto bc
	}
	dI = base.B2i32(uint32(aK) <= uint32(ap))
	if uint32(aK) <= uint32(ap) {
		C = cA
		d = ae
		B = ao
		P = aK
		u = ap
		K = dI
		f = af
		goto c
	}
	dJ = (aK - ap) * 9
	C = dJ + cA
	d = ae
	B = ao
	P = dJ
	u = ap
	K = dI
	f = af
	goto c
ba:
	C = 24
	d = ae
	B = ao
	P = bC
	u = aJ
	K = A
	f = af
	goto c
bc:
	dH = aK * -9
	C = dH + cA
	d = ae
	B = ao
	P = dH
	u = ap
	K = dG
	f = af
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	dQ = 0
	dR = dQ
	dS = dQ
	goto ad
ae:
	bG = 1
	if e == 0 {
		goto bd
	}
	dT = 32
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch a8 {
	case 0, 3:
		C = dT
		d = aq
		B = bG
		P = a8
		u = ar
		K = A
		f = as
		goto c
	case 1, 2:
		dV = a8
		goto be
	default:
	}
	dU = base.B2i32(a8 == 65533)
	if a8 == 65533 {
		C = dT
		d = aq
		B = bG
		P = dU
		u = ar
		K = A
		f = as
		goto c
	}
	dV = dU
be:
	gU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = gU*9 + 25
	dX = bG
	dY = dV
	goto af
bd:
	C = 24
	d = aq
	B = bG
	P = a7
	u = ar
	K = A
	f = as
	goto c
ag:
	dZ = 0
	d0 = base.B2i32(d == dZ)
	if d0 == dZ {
		goto bf
	}
	d3 = C
	d4 = d0
bg:
	bH = d3
	E = d4
	goto ah
bf:
	d1 = 1
	d2 = base.I32_div_u_s(C+d-d1, d)
	d3 = d2 + C + d1
	d4 = d2
	goto bg
ai:
	bI = 0
	gX = m.G1
	if gX == 2 {
		goto bh
	}
	bK = bI
	cB = bH
	d5 = bI
	d6 = bI
bi:
	g6 = m.G1
	if g6 == 2 {
		goto bj
	}
	d7 = bI
bk:
	hd = m.G1
	if hd == 0 {
		goto bl
	}
	cC = d5
	cD = d6
bm:
	hg = m.G1
	d8 = 0
	if base.B2i32(hg == d8)|base.B2i32(d7 == d8) != 0 {
		goto bn
	}
	d9 = bK
bo:
	hj = m.G1
	if hj == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ht = m.G1
	if ht == 1 {
		Q = bH
		R = d
		S = B
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = K
		Z = f
		aa = y
		ab = 4
		goto b
	}
	a9 = ea
	goto aj
bh:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 16
	g1 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = g2
	cB = g3
	d5 = g5
	d6 = g4
	goto bi
bq:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = cC
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	ea = 0
	goto p
bj:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	d7 = hc
	goto bk
bl:
	he = *(*int32)(unsafe.Add(a, _consts[6]))
	hf = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = hf
	cD = he
	goto bm
bn:
	m.StepsLeft = b - 1
	hh = Fn7527(m, cC, bK, cB, cD)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto bq
	}
	d9 = hh
	goto bo
bp:
	ea = d9
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9
	eb = a9 + 16
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if hv&32 != 0 {
		goto br
	}
	ec = eb
bs:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	v = hy
	h = ec
	goto al
br:
	hw = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = hw
	goto bs
am:
	ed = hz
	goto an
ao:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(H == 5) != 0 {
		goto bt
	}
	L = B
bu:
	hD = m.G1
	if hD == 0 {
		goto bv
	}
	bR = L
	goto ap
bt:
	m.StepsLeft = b - 1
	hB = Fn525(m, e, h, v, f)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		Q = v
		R = d
		S = B
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = h
		Z = f
		aa = y
		ab = 5
		goto b
	}
	L = hB
	goto bu
bv:
	if L != 0 {
		k = v
		l = d
		n = L
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	hE = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	if hE < 0 {
		goto bw
	}
	switch f - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
		at = v
		au = h
	}
bz:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aL {
		goto bA
	}
	if at == 0 {
		k = at
		l = d
		n = L
		o = E
		p = au
		q = e
		i = c
		r = aL
		g = h
		s = f
		t = av
		goto a
	}
	hF = 48
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(hF)
	if at == 1 {
		k = at
		l = d
		n = L
		o = E
		p = au
		q = e
		i = c
		r = aL
		g = h
		s = f
		t = av
		goto a
	}
	hG = 46
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(hG)
	ef = 2
	eg = at - ef
	eh = au + ef
	if 0 <= aL {
		goto bB
	}
	ei = eg
	ej = d
	ek = eh
	bM = aL
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = ei
	bN = 9
	aM = ej
	ai = ek
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		k = aw
		l = d
		n = bN
		o = aM
		p = ai
		q = e
		i = c
		r = bM
		g = h
		s = f
		t = av
		goto a
	}
	if d == 0 {
		goto q
	}
	if aM != 0 {
		goto q
	}
	hH = 32
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hH)
	if aw == 1 {
		k = aw
		l = d
		n = bN
		o = aM
		p = ai
		q = e
		i = c
		r = bM
		g = h
		s = f
		t = av
		goto a
	}
	hI = 48
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(hI)
	el = 2
	ep = aw - el
	eq = ai + el
bE:
	hK = base.I32_rem_u_s(aM+1, d)
	bO = ep
	bP = hK
	bQ = eq
bF:
	cF = bN - 1
	if cF != 0 {
		aw = bO
		bN = cF
		aM = bP
		ai = bQ
		goto bD
	}
	er = bM + 1
	if er != 0 {
		ei = bO
		ej = bP
		ek = bQ
		bM = er
		goto bC
	}
	aN = bO
	j = d
	bY = cF
	aO = bP
	aP = bQ
	aQ = 0
	z = h
	aR = f
	w = av
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cE)
	ee = 1
	at = v - ee
	au = h + ee
	goto bz
bw:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 45
	goto k
by:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = h
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 43
	goto k
bx:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = h
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 32
	goto k
bA:
	aN = at
	j = d
	bY = L
	aO = d
	aP = au
	aQ = aL
	z = h
	aR = f
	w = av
	goto i
bB:
	aN = eg
	j = d
	bY = L
	aO = d
	aP = eh
	aQ = 0
	z = h
	aR = f
	w = av
	goto i
q:
	hJ = 48
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hJ)
	em = 1
	en = aw - em
	eo = ai + em
	if d == 0 {
		bO = en
		bP = aM
		bQ = eo
		goto bF
	}
	ep = en
	eq = eo
	goto bE
aq:
	m.StepsLeft = b - 1
	Fn526(m, e, h, v, d, f)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		Q = v
		R = d
		S = bR
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = h
		Z = f
		aa = y
		ab = 6
		goto b
	}
	goto ar
as:
	es = 1
	m.StepsLeft = b - 1
	Fn8601(m, ba, 0, es)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == es {
		Q = ba
		R = bS
		S = bT
		T = bU
		U = bV
		V = e
		W = c
		X = x
		Y = bW
		Z = bX
		aa = y
		ab = 7
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if w != 0 {
		goto bG
	}
	cV = aN
	cW = aO
	cX = aP
	ay = e
	ca = aQ
	az = aR
bH:
	if 0 < ca {
		goto bI
	}
	ce = cV
	cf = cW
	aU = cX
	cg = ca
bJ:
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(h6)
	aV = aU - 1
	h7 = base.B2i32(uint32(aV) <= uint32(z))
	if uint32(aV) <= uint32(z) {
		k = ce
		l = h7
		n = aV
		o = cf
		p = aU
		q = ay
		i = c
		r = cg
		g = z
		s = az
		t = w
		goto a
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	eV = base.B2i32(eU != 46)
	if eU != 46 {
		k = ce
		l = eV
		n = aV
		o = cf
		p = aU
		q = ay
		i = c
		r = cg
		g = z
		s = az
		t = w
		goto a
	}
	ch = ce
	cZ = eV
	c0 = aV
	c1 = cf
	ci = aU
	c2 = ay
	c3 = cg
	c4 = az
	goto aw
bG:
	et = 1
	cG = aN
	cH = aO
	cI = aP
	bb = 0
	aj = aQ
	cJ = aR
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+16+bb<<2)))
	b0 = 100000000
	if aj <= 0 {
		cN = b0
		cO = cH
		goto r
	}
	if bb != 0 {
		cN = b0
		cO = cH
		goto r
	}
	if 99999999 < uint32(bZ) {
		goto bL
	}
	eu = b0
	ev = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = ev + 1
	cK = base.I32_div_u_s(eu, int32(10))
	if uint32(bZ) < uint32(cK) {
		eu = cK
		ev = ew
		goto bM
	}
	b1 = cK
	cL = ew
bN:
	if j != 0 {
		goto bO
	}
	cM = cL
bP:
	if b1 == 0 {
		bc = cG
		eH = b1
		cS = cM
		bd = cI
		b3 = bZ
		b4 = cJ
		goto bQ
	}
	cN = b1
	cO = cM
r:
	ak = cG
	ag = cN
	ax = cO
	ah = cI
	al = bZ
	b2 = cJ
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 0
	if base.B2i32(al != ex)|(base.B2i32(uint32(bb) < uint32(w-et))|base.B2i32(0 < aj)) == ex {
		goto bS
	}
	if ak == 0 {
		k = ak
		l = j
		n = ag
		o = ax
		p = ah
		q = al
		i = c
		r = aj
		g = z
		s = b2
		t = w
		goto a
	}
	if j == 0 {
		goto s
	}
	if ax != 0 {
		goto s
	}
	hT = 32
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(hT)
	if ak == 1 {
		k = ak
		l = j
		n = ag
		o = ax
		p = ah
		q = al
		i = c
		r = aj
		g = z
		s = b2
		t = w
		goto a
	}
	hU = base.I32_div_u_s(al, ag)
	hV = hU + 48
	*(*uint8)(unsafe.Add(a, uint32(ah)+1)) = uint8(hV)
	ey = 2
	eC = ak - ey
	eD = ah + ey
bT:
	hY = base.I32_rem_u_s(ax+1, j)
	cP = eC
	cQ = hY
	cR = eD
bU:
	eE = base.I32_rem_u_s(al, ag)
	eF = base.B2i32(9 < uint32(ag))
	eG = base.I32_div_u_s(ag, int32(10))
	if 9 < uint32(ag) {
		ak = cP
		ag = eG
		ax = cQ
		ah = cR
		al = eE
		b2 = eF
		goto bR
	}
	bc = cP
	eH = eG
	cS = cQ
	bd = cR
	b3 = eE
	b4 = eF
bQ:
	cT = aj - 1
	if cT != 0 {
		b5 = bc
		b6 = cS
		b7 = bd
		cU = b3
		b8 = cT
		b9 = b4
		goto t
	}
	if bc == 0 {
		k = bc
		l = j
		n = eH
		o = cS
		p = bd
		q = b3
		i = c
		r = cT
		g = z
		s = b4
		t = w
		goto a
	}
	hZ = 46
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(hZ)
	eI = 1
	b5 = bc - eI
	b6 = j
	b7 = bd + eI
	cU = b3
	b8 = 0
	b9 = b4
t:
	eJ = bb + 1
	if w != eJ {
		cG = b5
		cH = b6
		cI = b7
		bb = eJ
		aj = b8
		cJ = b9
		goto bK
	}
	cV = b5
	cW = b6
	cX = b7
	ay = cU
	ca = b8
	az = b9
	goto bH
bL:
	b1 = b0
	cL = 0
	goto bN
bO:
	hS = base.I32_rem_u_s(aj*9-cL, j)
	cM = j<<(uint(et)%32) - hS
	goto bP
bS:
	b5 = ak
	b6 = ax
	b7 = ah
	cU = al
	b8 = aj - 1
	b9 = b2
	goto t
s:
	hW = base.I32_div_u_s(al, ag)
	hX = hW + 48
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(hX)
	ez = 1
	eA = ak - ez
	eB = ah + ez
	if j == 0 {
		cP = eA
		cQ = ax
		cR = eB
		goto bU
	}
	eC = eA
	eD = eB
	goto bT
bI:
	eK = cV
	eL = cW
	eM = cX
	cb = ca
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = eK
	cc = 9
	aS = eL
	am = eM
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		k = aA
		l = j
		n = cc
		o = aS
		p = am
		q = ay
		i = c
		r = cb
		g = z
		s = az
		t = w
		goto a
	}
	if j == 0 {
		goto u
	}
	if aS != 0 {
		goto u
	}
	h0 = 32
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(h0)
	if aA == 1 {
		k = aA
		l = j
		n = cc
		o = aS
		p = am
		q = ay
		i = c
		r = cb
		g = z
		s = az
		t = w
		goto a
	}
	h1 = 48
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(h1)
	eN = 2
	eR = aA - eN
	eS = am + eN
bX:
	h3 = base.I32_rem_u_s(aS+1, j)
	aB = eR
	be = h3
	aT = eS
bY:
	cY = cc - 1
	if cY != 0 {
		aA = aB
		cc = cY
		aS = be
		am = aT
		goto bW
	}
	cd = cb - 1
	if cd != 0 {
		eK = aB
		eL = be
		eM = aT
		cb = cd
		goto bV
	}
	h4 = base.B2i32(aB == 0)
	if aB == 0 {
		k = aB
		l = h4
		n = cY
		o = be
		p = aT
		q = ay
		i = c
		r = cd
		g = z
		s = az
		t = w
		goto a
	}
	h5 = 46
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(h5)
	eT = 1
	ce = aB - eT
	cf = be
	aU = aT + eT
	cg = cd
	goto bJ
u:
	h2 = 48
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(h2)
	eO = 1
	eP = aA - eO
	eQ = am + eO
	if j == 0 {
		aB = eP
		be = aS
		aT = eQ
		goto bY
	}
	eR = eP
	eS = eQ
	goto bX
ax:
	cj = 0
	h9 = m.G1
	if h9 == 2 {
		goto bZ
	}
	aC = ci
	ck = ch
	c5 = 16952676
	cl = cj
	eW = cj
	eX = cj
b0:
	il = m.G1
	if il == 2 {
		goto b1
	}
	eY = cj
b2:
	is = m.G1
	if is == 0 {
		goto b3
	}
	cm = eW
	D = eX
b4:
	iu = m.G1
	if iu == 0 {
		goto b5
	}
	c7 = ck
	c8 = cm
b6:
	iw = m.G1
	e3 = 0
	if base.B2i32(iw == e3)|base.B2i32(eY == e3) != 0 {
		goto b7
	}
	c9 = c8
b8:
	iz = m.G1
	if iz == 0 {
		goto b9
	}
ca:
	da = c9
v:
	iC = m.G1
	if iC == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iM = m.G1
	if iM == 1 {
		Q = ch
		R = cZ
		S = c0
		T = c1
		U = ci
		V = c2
		W = c
		X = c3
		Y = z
		Z = c4
		aa = w
		ab = 8
		goto b
	}
	e5 = e4
	goto ay
bZ:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 24
	id = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(aW)))
	ig = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	ik = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	aC = ie
	ck = ig
	c5 = ih
	cl = ii
	eW = ik
	eX = ij
	goto b0
cc:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aC
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = c8
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 24
	e4 = 0
	goto w
b1:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	eY = ir
	goto b2
b3:
	it = m.G0
	eZ = it - 32
	m.G0 = eZ
	cm = base.B2i32(aC == 0)
	D = eZ
	goto b4
b5:
	if cm == 0 {
		goto cd
	}
	e1 = cm
ce:
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aC
	iv = 520
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(iv)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 4155
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = e2
	if aC != 0 {
		goto cf
	}
	c6 = e2
cg:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = c6
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c6
	c7 = D + 4
	c8 = e1
	goto b6
cd:
	e0 = -1
	if ck <= 0 {
		da = e0
		goto v
	}
	e1 = e0
	goto ce
cf:
	c6 = ck - 1
	goto cg
b7:
	m.StepsLeft = b - 1
	ix = Fn7443(m, c7, c5, cl)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cc
	}
	c9 = ix
	goto b8
b9:
	if aC == 0 {
		da = c9
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iB = 0
	*(*uint8)(unsafe.Add(a, uint32(iA))) = uint8(iB)
	goto ca
cb:
	m.G0 = D + 32
	e4 = da
	goto w
az:
	iO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if g&3 == 0 {
		aY = g
		goto e
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if iP == 0 {
		goto ch
	}
	cn = g + 1
	if cn&3 == 0 {
		aY = cn
		goto e
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if iQ == 0 {
		bf = cn
		goto f
	}
	co = g + 2
	if co&3 == 0 {
		aY = co
		goto e
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if iR == 0 {
		bf = co
		goto f
	}
	e6 = 3
	cp = g + e6
	if cp&e6 == 0 {
		aY = cp
		goto e
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if iS == 0 {
		bf = cp
		goto f
	}
	db = g + 4
	if db&3 != 0 {
		bf = db
		goto f
	}
	aY = db
e:
	e7 = aY - 5
	e8 = aY - 4
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = 4
	fa = e7 + e9
	dc = e8 + e9
	fb = *(*int32)(unsafe.Add(a, uint32(dc)))
	fc = -2139062144
	if (16843008-fb|fb)&fc == fc {
		e7 = fa
		e8 = dc
		goto ci
	}
	fd = fa
	dd = dc
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = 1
	ff = fd + fe
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if iT != 0 {
		fd = ff
		dd = dd + fe
		goto cj
	}
	bf = ff
f:
	fg = bf - g
ck:
	de = iO
	df = fg
	goto aA
ch:
	fg = 0
	goto ck
aB:
	m.StepsLeft = b - 1
	iV = Fn7528(m, de, df)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		Q = de
		R = df
		S = n
		T = o
		U = p
		V = q
		W = i
		X = r
		Y = g
		Z = s
		aa = t
		ab = 9
		goto b
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 16
	iY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.G0 = i + 32
	m.StepsLeft = b
	return iY
}
func Fn1760(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ch, ci, cj, ck, cl, p, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var c, aZ, a0, a1, a2, a3, a4, a5, a6, cv, cw, cx, cy, cz, cA, cB int32
	var d, cC, cD, aA, aB, cE, cF, cG, cH, a7, cI, z, n, A, S, e int32
	var B, F, G, cJ, cK, T, cL, cM, U, cN, a8, cO, cP, aC, cQ, cR int32
	var cS, cT, cU, a9, ba, bb, cV, cW, V, cX, bc, cY, aD, cZ, aE, W int32
	var c0, bd, v, be, bf, c1, c2, c3, s, X, c4, c5, Y, c6, c7, c8 int32
	var aF, c9, da, db, dc, dd, bg, bh, bi, de, df, H, dg, dh, di, bj int32
	var bk, aG, aH, dj, bl, Z, dk, bm, I, bn, bo, dl, dm, J, K, dn int32
	var do, dp, aI, bp, bq, L, aa, dq, ab, dr, ds, ac, dt, du, ad, dv int32
	var dw, dx, aJ, dy, dz, br, dA, dB, bs, bt, bu, bv, aK, dC, dD, ae int32
	var dE, dF, bw, aL, dG, af, l, dH, bx, by, w, bz, dI, dJ, dK, t int32
	var ag, dL, dM, ah, dN, dO, dP, aM, dQ, dR, dS, dT, dU, bA, bB, bC int32
	var dV, dW, N, dX, dY, dZ, bD, aN, bE, aO, d0, ai, d1, bF, bG, O int32
	var bH, d2, bI, x, aj, d3, d4, d5, aP, ak, d6, d7, al, d8, aQ, bJ int32
	var P, bK, q, d9, am, ea, eb, an, ec, ed, ao, ee, ef, eg, aR, eh int32
	var ei, bL, ej, ek, bM, bN, bO, aS, bP, el, em, ap, en, eo, aT, bQ int32
	var ep, eq, aq, bR, bS, bT, y, er, es, et, ar, u, eu, ev, as, ew int32
	var ex, ey, aU, ez, eA, eB, eC, eD, bU, bV, bW, eE, eF, Q, eG, eH int32
	var eI, bX, bY, bZ, b0, eJ, eK, b1, b2, at, R, C, eL, eM, au, eN int32
	var eO, av, eP, eQ, eR, aV, eS, eT, eU, eV, eW, b3, b4, b5, eX, eY int32
	var aw, eZ, e0, b6, e1, aW, aX, e2, b7, b8, D, b9, e3, e4, e5, ax int32
	var E, e6, e7, ay, e8, e9, fa, aY, fb, fc, fd, fe, ff, ca, cb, cc int32
	var fg, fh, az, fi, fj, fk, fl, cd, ce, fm, fn, f, g, h, i, j int32
	var k, fo, fp, fq, fr, fs, ft, r, fu, fv, fw int32
	var cf, cg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, cT, da, dc, dz, dA, dR, dT, ei, ej, eA, eC, eT, eV, fc, fe
	o = 0
	ch = m.G1
	if ch == 2 {
		goto c
	}
	c = l0
	aZ = o
	a0 = o
	a1 = o
	a2 = o
	a3 = o
	a4 = o
	a5 = o
	a6 = o
d:
	cv = m.G1
	if cv == 2 {
		goto e
	}
	d = o
f:
	cC = m.G1
	if cC == 0 {
		goto g
	}
	z = aZ
	n = a0
	A = a1
	S = a2
	e = a3
	B = a4
	F = a5
	G = a6
h:
	cJ = m.G1
	if cJ == 0 {
		goto i
	}
	T = S
j:
	cL = m.G1
	if cL == 0 {
		goto k
	}
	U = T
l:
	cN = m.G1
	a8 = 0
	if base.B2i32(cN == a8)|base.B2i32(d == a8) != 0 {
		goto m
	}
	aC = U
n:
	cQ = m.G1
	if cQ == 0 {
		goto o
	}
	ba = aC
p:
	bb = ba
q:
	cV = m.G1
	if cV == 0 {
		goto r
	}
	V = bb
s:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	aD = V
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	W = A
x:
	c0 = m.G1
	if W != 0 {
		goto y
	}
	bd = 1
z:
	if bd != 0 {
		goto A
	}
	bk = z
	aG = W
	aH = aD
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	Z = bk
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	bm = Z
F:
	I = bm
	bn = aG
	bo = aH
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = m.G1
	if dl == 0 {
		goto H
	}
	J = bn
	K = bo
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	bp = I
M:
	bq = bp
	L = J
	aa = K
N:
	dq = m.G1
	if dq != 0 {
		goto O
	}
	ab = base.B2i32(F == 0)
P:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	ac = ab
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	ad = ac
T:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aJ = ad
V:
	dy = m.G1
	if dy == 0 {
		goto W
	}
	bt = aJ
	bu = L
X:
	bv = bt
	aK = bu
Y:
	dC = m.G1
	if dC == 0 {
		goto Z
	}
	ae = bv
aa:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
ac:
	bw = ae
	aL = aK
ad:
	dG = m.G1
	if dG == 0 {
		goto ae
	}
	af = bw
	l = aa
af:
	dH = m.G1
	if af != 0 {
		goto ag
	}
	bx = 1
ah:
	if bx != 0 {
		goto ai
	}
	aN = af
	bE = n
	aO = aL
aj:
	d0 = m.G1
	if d0 == 0 {
		goto ak
	}
	ai = bE
al:
	d1 = m.G1
	if d1 == 0 {
		goto am
	}
	bF = ai
an:
	bG = aN
	O = bF
	bH = aO
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	x = bG
	aj = bH
aq:
	d3 = m.G1
	if d3 == 0 {
		goto ar
	}
	ak = aj
as:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
au:
	al = ak
b:
	d8 = m.G1
	if d8 == 0 {
		goto av
	}
	bJ = O
aw:
	P = x
	bK = bJ
	q = al
ax:
	d9 = m.G1
	if d9 != 0 {
		goto ay
	}
	am = base.B2i32(G == 0)
az:
	ea = m.G1
	if ea == 0 {
		goto aA
	}
	an = am
aB:
	ec = m.G1
	if ec == 0 {
		goto aC
	}
	ao = an
aD:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 10) != 0 {
		goto aE
	}
	aR = ao
aF:
	eh = m.G1
	if eh == 0 {
		goto aG
	}
	bN = P
	bO = aR
aH:
	aS = bN
	bP = bO
aI:
	el = m.G1
	if el == 0 {
		goto aJ
	}
	ap = bP
aK:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	aT = aS
	bQ = ap
aN:
	ep = m.G1
	eq = m.G1
	if eq != 0 {
		goto aO
	}
	aq = base.B2i32(e == 0)
aP:
	if aq != 0 {
		goto aQ
	}
	bR = 1
aR:
	if bR != 0 {
		goto aS
	}
	bY = aT
	bZ = aq
	b0 = e
aT:
	eJ = m.G1
	if eJ == 0 {
		goto aU
	}
	at = bY
	R = bZ
	C = b0
aV:
	eL = m.G1
	if eL == 0 {
		goto aW
	}
	au = at
aX:
	eN = m.G1
	if eN == 0 {
		goto aY
	}
	av = au
aZ:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 14) != 0 {
		goto a0
	}
	aV = av
a1:
	eS = m.G1
	if eS == 0 {
		goto a2
	}
	b4 = aV
a3:
	b5 = b4
a4:
	eX = m.G1
	if eX == 0 {
		goto a5
	}
	aw = b5
a6:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 15) != 0 {
		goto a7
	}
a8:
	b6 = aw
a9:
	e1 = m.G1
	if e1 == 0 {
		goto ba
	}
	aX = b6
bb:
	e2 = m.G1
	if aX != 0 {
		goto bc
	}
	b7 = 1
bd:
	if b7 != 0 {
		goto be
	}
bf:
	fl = m.G1
	if fl == 0 {
		goto bg
	}
bh:
	m.StepsLeft = b
	return
c:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 36
	cl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	co = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = cm
	aZ = cu
	a0 = cn
	a1 = co
	a2 = cp
	a3 = cq
	a4 = cr
	a5 = cs
	a6 = ct
	goto d
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = k
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = G
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 36
	m.StepsLeft = b
	return
e:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d = cB
	goto f
g:
	cD = m.G0
	aA = cD - 576
	m.G0 = aA
	aB = 0
	base.MemoryFill(m, aA+8, aB, int32(568))
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cf
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cf
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aB
	cH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = cG
	n = cF
	A = a7
	S = base.B2i32(a7 == aB)
	e = cI
	B = aA
	F = cE
	G = cH
	goto h
i:
	if S != 0 {
		aD = S
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	T = base.B2i32(cK == 0)
	goto j
k:
	if T != 0 {
		bb = T
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, _consts[9]))
	U = cM
	goto l
m:
	m.StepsLeft = b - 1
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = z
		g = n
		h = A
		i = U
		j = e
		k = 0
		goto a
	}
	aC = cO
	goto n
o:
	cR = 18699368
	cS = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = cS - aC
	cT = 18699404
	cU = *(*int32)(unsafe.Add(a, _consts[11]))
	a9 = cU - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = a9
	ba = a9
	goto p
r:
	cW = *(*int32)(unsafe.Add(a, _consts[12]))
	V = cW
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cY = m.G1
	if cY == bc {
		f = z
		g = n
		h = A
		i = V
		j = e
		k = bc
		goto a
	}
	goto u
w:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE
	W = base.B2i32(z == aE)
	goto x
y:
	bd = c0
	goto z
A:
	v = z
	be = W
	bf = aD
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 == 0 {
		goto bj
	}
	s = be
	X = bf
bk:
	c4 = m.G1
	if c4 == 0 {
		goto bl
	}
	Y = X
bm:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 2) != 0 {
		goto bn
	}
	aF = Y
bo:
	c9 = m.G1
	if c9 == 0 {
		goto bp
	}
	bh = aF
bq:
	bi = bh
br:
	de = m.G1
	if de == 0 {
		goto bs
	}
	H = bi
bt:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 3) != 0 {
		goto bu
	}
bv:
	di = m.G1
	if di == 0 {
		goto bw
	}
	bj = v
bx:
	bk = bj
	aG = s
	aH = H
	goto B
bj:
	c2 = *(*int32)(unsafe.Add(a, _consts[8]))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	s = c3
	X = base.B2i32(c2 == 0)
	goto bk
bl:
	if X != 0 {
		bi = X
		goto br
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = c5
	goto bm
bn:
	m.StepsLeft = b - 1
	c7 = m.T0[Y].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = v
		g = n
		h = s
		i = Y
		j = e
		k = 2
		goto a
	}
	aF = c7
	goto bo
bp:
	da = 18699368
	db = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = db - aF
	dc = 18699404
	dd = *(*int32)(unsafe.Add(a, _consts[11]))
	bg = dd - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = bg
	bh = bg
	goto bq
bs:
	df = *(*int32)(unsafe.Add(a, _consts[12]))
	H = df
	goto bt
bu:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = v
		g = n
		h = s
		i = H
		j = e
		k = 3
		goto a
	}
	goto bv
bw:
	if s != 0 {
		v = s
		be = s
		bf = H
		goto bi
	}
	bj = s
	goto bx
C:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	Z = base.B2i32(n == bl)
	goto D
E:
	if Z != 0 {
		bq = Z
		L = aG
		aa = aH
		goto N
	}
	bm = n
	goto F
H:
	dm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = B + 8
	K = dm
	goto I
J:
	m.StepsLeft = b - 1
	Fn1659(m, J, K)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		f = I
		g = n
		h = J
		i = K
		j = e
		k = 4
		goto a
	}
	goto K
L:
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if aI != 0 {
		I = aI
		bn = J
		bo = K
		goto G
	}
	bp = aI
	goto M
O:
	ab = bq
	goto P
Q:
	if ab != 0 {
		bw = ab
		aL = L
		goto ad
	}
	ds = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = base.B2i32(ds == 0)
	goto R
S:
	if ac != 0 {
		bv = ac
		aK = L
		goto Y
	}
	du = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = du
	goto T
U:
	m.StepsLeft = b - 1
	dw = m.T0[ad].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		f = ad
		g = n
		h = L
		i = aa
		j = e
		k = 5
		goto a
	}
	aJ = dw
	goto V
W:
	dz = 18699368
	br = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = br - aJ
	dA = 18699404
	dB = *(*int32)(unsafe.Add(a, _consts[11]))
	bs = dB - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = bs
	bt = bs
	bu = br
	goto X
Z:
	dD = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = dD
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = ae
		g = n
		h = aK
		i = aa
		j = e
		k = 6
		goto a
	}
	goto ac
ae:
	af = base.B2i32(n == 0)
	l = c + 8
	goto af
ag:
	bx = dH
	goto ah
ai:
	by = af
	w = n
	bz = aL
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto bz
	}
	t = by
	ag = bz
bA:
	dL = m.G1
	if dL == 0 {
		goto bB
	}
	ah = ag
bC:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 7) != 0 {
		goto bD
	}
	aM = ah
bE:
	dQ = m.G1
	if dQ == 0 {
		goto bF
	}
	bB = aM
bG:
	bC = bB
bH:
	dV = m.G1
	if dV == 0 {
		goto bI
	}
	N = bC
bJ:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 8) != 0 {
		goto bK
	}
bL:
	dZ = m.G1
	if dZ == 0 {
		goto bM
	}
	bD = w
bN:
	aN = t
	bE = bD
	aO = N
	goto aj
bz:
	dJ = *(*int32)(unsafe.Add(a, _consts[8]))
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	t = dK
	ag = base.B2i32(dJ == 0)
	goto bA
bB:
	if ag != 0 {
		bC = ag
		goto bH
	}
	dM = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = dM
	goto bC
bD:
	m.StepsLeft = b - 1
	dO = m.T0[ah].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = t
		g = w
		h = ah
		i = l
		j = e
		k = 7
		goto a
	}
	aM = dO
	goto bE
bF:
	dR = 18699368
	dS = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = dS - aM
	dT = 18699404
	dU = *(*int32)(unsafe.Add(a, _consts[11]))
	bA = dU - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = bA
	bB = bA
	goto bG
bI:
	dW = *(*int32)(unsafe.Add(a, _consts[12]))
	N = dW
	goto bJ
bK:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = t
		g = w
		h = N
		i = l
		j = e
		k = 8
		goto a
	}
	goto bL
bM:
	if t != 0 {
		by = t
		w = t
		bz = N
		goto by
	}
	bD = t
	goto bN
ak:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(l))) = cg
	ai = base.B2i32(e == 0)
	goto al
am:
	if ai != 0 {
		P = aN
		bK = ai
		q = aO
		goto ax
	}
	bF = e
	goto an
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	x = bI
	aj = base.B2i32(bI == 0)
	goto aq
ar:
	if aj != 0 {
		al = aj
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+560))
	if d4 == 0 {
		goto bO
	}
bP:
	ak = B + 8
	goto as
bO:
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	aP = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aP
	if aP != 0 {
		al = aP
		goto b
	}
	goto bP
at:
	m.StepsLeft = b - 1
	Fn1660(m, ak, x)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = x
		g = O
		h = ak
		i = l
		j = e
		k = 9
		goto a
	}
	goto au
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aQ != 0 {
		bG = x
		O = aQ
		bH = al
		goto ao
	}
	bJ = aQ
	goto aw
ay:
	am = bK
	goto az
aA:
	if am != 0 {
		aT = P
		bQ = am
		goto aN
	}
	eb = *(*int32)(unsafe.Add(a, _consts[8]))
	an = base.B2i32(eb == 0)
	goto aB
aC:
	if an != 0 {
		aS = P
		bP = an
		goto aI
	}
	ed = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = ed
	goto aD
aE:
	m.StepsLeft = b - 1
	ef = m.T0[ao].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = P
		g = ao
		h = q
		i = l
		j = e
		k = 10
		goto a
	}
	aR = ef
	goto aF
aG:
	ei = 18699368
	bL = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = bL - aR
	ej = 18699404
	ek = *(*int32)(unsafe.Add(a, _consts[11]))
	bM = ek - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = bM
	bN = bL
	bO = bM
	goto aH
aJ:
	em = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = em
	goto aK
aL:
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = aS
		g = ap
		h = q
		i = l
		j = e
		k = 11
		goto a
	}
	goto aM
aO:
	aq = bQ
	goto aP
aQ:
	bR = ep
	goto aR
aS:
	bS = aT
	bT = aq
	y = e
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = m.G1
	if er == 0 {
		goto bR
	}
	ar = bS
	u = bT
bS:
	eu = m.G1
	if eu == 0 {
		goto bT
	}
	as = ar
bU:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 12) != 0 {
		goto bV
	}
	aU = as
bW:
	ez = m.G1
	if ez == 0 {
		goto bX
	}
	bV = aU
bY:
	bW = bV
bZ:
	eE = m.G1
	if eE == 0 {
		goto b0
	}
	Q = bW
b1:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 13) != 0 {
		goto b2
	}
b3:
	eI = m.G1
	if eI == 0 {
		goto b4
	}
	bX = y
b5:
	bY = Q
	bZ = u
	b0 = bX
	goto aT
bR:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	et = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = base.B2i32(et == 0)
	u = es
	goto bS
bT:
	if ar != 0 {
		bW = ar
		goto bZ
	}
	ev = *(*int32)(unsafe.Add(a, _consts[9]))
	as = ev
	goto bU
bV:
	m.StepsLeft = b - 1
	ex = m.T0[as].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = as
		g = u
		h = q
		i = l
		j = y
		k = 12
		goto a
	}
	aU = ex
	goto bW
bX:
	eA = 18699368
	eB = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = eB - aU
	eC = 18699404
	eD = *(*int32)(unsafe.Add(a, _consts[11]))
	bU = eD - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = bU
	bV = bU
	goto bY
b0:
	eF = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = eF
	goto b1
b2:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = Q
		g = u
		h = q
		i = l
		j = y
		k = 13
		goto a
	}
	goto b3
b4:
	if u != 0 {
		bS = Q
		bT = u
		y = u
		goto bQ
	}
	bX = u
	goto b5
aU:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	at = base.B2i32(b2 == b1)
	R = eK
	C = b2
	goto aV
aW:
	if at != 0 {
		b6 = at
		goto a9
	}
	eM = *(*int32)(unsafe.Add(a, _consts[8]))
	au = base.B2i32(eM == 0)
	goto aX
aY:
	if au != 0 {
		b5 = au
		goto a4
	}
	eO = *(*int32)(unsafe.Add(a, _consts[9]))
	av = eO
	goto aZ
a0:
	m.StepsLeft = b - 1
	eQ = m.T0[av].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = av
		g = R
		h = q
		i = l
		j = C
		k = 14
		goto a
	}
	aV = eQ
	goto a1
a2:
	eT = 18699368
	eU = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = eU - aV
	eV = 18699404
	eW = *(*int32)(unsafe.Add(a, _consts[11]))
	b3 = eW - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = b3
	b4 = b3
	goto a3
a5:
	eY = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = eY
	goto a6
a7:
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		f = aw
		g = R
		h = q
		i = l
		j = C
		k = 15
		goto a
	}
	goto a8
ba:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aW
	aX = base.B2i32(R == aW)
	goto bb
bc:
	b7 = e2
	goto bd
be:
	b8 = aX
	D = R
	b9 = C
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = m.G1
	if e3 == 0 {
		goto b7
	}
	ax = b8
	E = b9
b8:
	e6 = m.G1
	if e6 == 0 {
		goto b9
	}
	ay = ax
ca:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 16) != 0 {
		goto cb
	}
	aY = ay
cc:
	fb = m.G1
	if fb == 0 {
		goto cd
	}
	cb = aY
ce:
	cc = cb
cf:
	fg = m.G1
	if fg == 0 {
		goto cg
	}
	az = cc
ch:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 17) != 0 {
		goto ci
	}
cj:
	fk = m.G1
	if fk == 0 {
		goto ck
	}
cl:
	goto bf
b7:
	e4 = *(*int32)(unsafe.Add(a, uint32(D)))
	e5 = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = base.B2i32(e5 == 0)
	E = e4
	goto b8
b9:
	if ax != 0 {
		cc = ax
		goto cf
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = e7
	goto ca
cb:
	m.StepsLeft = b - 1
	e9 = m.T0[ay].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		f = ay
		g = D
		h = q
		i = l
		j = E
		k = 16
		goto a
	}
	aY = e9
	goto cc
cd:
	fc = 18699368
	fd = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = fd - aY
	fe = 18699404
	ff = *(*int32)(unsafe.Add(a, _consts[11]))
	ca = ff - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = ca
	cb = ca
	goto ce
cg:
	fh = *(*int32)(unsafe.Add(a, _consts[12]))
	az = fh
	goto ch
ci:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = az
		g = D
		h = q
		i = l
		j = E
		k = 17
		goto a
	}
	goto cj
ck:
	if E != 0 {
		b8 = az
		D = E
		b9 = E
		goto b6
	}
	goto cl
bg:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cd
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c)+78)))
	if ce&1 != 0 {
		goto cm
	}
cn:
	fn = ce & 65526
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(fn)
	m.G0 = B + 576
	goto bh
cm:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fm + 1
	goto cn
}
func Fn2068(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, fX, fY, fZ, f0, f1, f, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, c, d6, aY, co, az, aA, af, ag, aB, aZ int32
	var d7, cp, a0, Y, ah, gh, gi, gj, gk, gl, gm, gn, l, gp, gq, d8 int32
	var gr, gs, a1, k, gt, gu, gv, a2, a3, gw, d9, gx, gy, a4, gz, ea int32
	var eb, cq, a5, gA, a6, O, gB, gC, ec, gD, aC, gE, gF, ed, ee, cr int32
	var a7, a8, gG, gH, gI, d, gJ, cs, ef, eg, eh, ei, ej, gK, ct, cu int32
	var cv, aD, e, h, gL, ek, gM, gN, o, gO, aE, aF, cw, a9, gP, cx int32
	var cy, gQ, gR, el, em, ai, cz, ba, en, gS, eo, ep, gT, gU, gV, eq int32
	var bb, er, es, cA, cB, et, gW, cC, eu, cD, P, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, aG, g5, bc, ev, ew, aH, Q, bd, aj, Z, cE, cF, be int32
	var g6, ex, aI, ey, ez, eA, cG, cH, bf, aJ, bg, g7, eB, g8, g9, bh int32
	var bi, cI, bj, ha, hb, hc, eC, hd, eD, cJ, cK, cL, eE, he, bk, eF int32
	var eG, eH, cM, bl, bm, bn, bo, cN, bp, bq, hf, eI, br, cO, hg, eJ int32
	var cP, cQ, eK, cR, n, cS, eL, cT, eM, hh, hi, eN, cU, R, K, hj int32
	var hk, hl, p, hm, aK, aL, cV, bs, hn, cW, cX, ho, hp, eO, eP, ak int32
	var cY, bt, eQ, hq, eR, eS, hr, hs, ht, eT, bu, eU, eV, cZ, c0, eW int32
	var hu, c1, eX, c2, S, hv, hw, hx, hy, hz, hA, hB, hC, aM, hD, bv int32
	var eY, bw, T, bx, al, c3, aa, c4, by, hE, eZ, aN, e0, e1, e2, c5 int32
	var c6, bz, aO, bA, hF, e3, hG, hH, bB, bC, bD, c7, hI, hJ, hK, e4 int32
	var hL, e5, c8, c9, e6, da, hM, bE, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, hN, hO, fh, fi, db, dc, N, dd, de, df, dg, hP, bF, hQ int32
	var fj, aP, U, bG, am, ab, dh, di, hR, fk, aQ, fl, dj, dk, bH, bI int32
	var hS, fm, hT, hU, bJ, bK, dl, bL, hV, hW, hX, fn, hY, fo, dm, dn int32
	var do, dp, hZ, bM, fp, fq, fr, dq, an, ao, ap, aq, ar, as, h0, h1 int32
	var bN, h2, h3, bO, h4, h5, bP, h6, h7, h8, dr, h9, ia, fs, ib, ic int32
	var ft, fu, fv, fw, ds, id, ie, bQ, ig, ih, dt, du, ii, fx, dv, bR int32
	var L, bS, V, bT, bU, bV, bW, bX, ij, ik, bY, bZ, il, fy, im, in int32
	var b0, b1, b2, io, ip, iq, fz, dw, dx, dy, dz, ir, fA, dA, fB, fC int32
	var is, it, fD, fE, dB, b3, dC, dD, iu, iv, b4, iw, ix, b5, iy, iz int32
	var iA, dE, iB, iC, iD, iE, iF, fF, fG, fH, fI, iG, iH, dF, iI, iJ int32
	var aR, iK, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, iL, iM, iN, iO, iP, iQ, g, iR, iS, iT int32
	var b6, iU, iV, iW, iX, b7, b8, at, au, iY, aS, aT, fJ, fK, fL, j int64
	var dG, dH, fM, fN, aU, aV, ac, b9, dI, ca, fO, dJ, dK, dL, cb, cc int64
	var cd, ce, W, dM, dN, cf, F, dO, fP, dP, fQ, aW, ad, cg, dQ, ch int64
	var fR, dR, dS, dT, fS, fT, fU, dU, dV, dW, aX, ae, ci, dX, cj, fV int64
	var dY, dZ, d0, av, aw, ax, ay, X, ck, cl, iZ, d1, cm, cn, d2, i0 int64
	var d3, fW, i1, d4, d5, G, H, I, J int64
	_, _, _, _ = ia, ib, iC, iE
	i = 0
	b6 = 0
	fX = m.G1
	if fX == 2 {
		goto g
	}
	c = l0
	d6 = i
	aY = i
	co = i
	az = i
	aA = i
	af = i
	ag = i
	aB = i
	aZ = i
	d7 = i
	cp = i
	a0 = i
	Y = i
	ah = i
	b7 = b6
	b8 = b6
	at = b6
	au = b6
h:
	gh = m.G1
	if gh == 2 {
		goto i
	}
	l = i
j:
	gp = m.G1
	if gp == 0 {
		goto k
	}
	a1 = d6
	k = d7
l:
	gt = m.G1
	if gt == 0 {
		goto m
	}
	a2 = a1
	a3 = co
n:
	gw = m.G1
	d9 = 0
	if base.B2i32(gw == d9)|base.B2i32(l == d9) != 0 {
		goto o
	}
	a4 = aY
p:
	gz = m.G1
	if a4 != 0 {
		goto q
	}
	ea = 1
r:
	if ea == 0 {
		aR = a4
		goto b
	}
	eb = a2
	cq = a4
	a5 = a3
s:
	gA = m.G1
	if gA == 0 {
		goto t
	}
	a6 = eb
	O = cp
u:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	aC = cq
w:
	gE = m.G1
	if gE == 0 {
		goto x
	}
	cr = a6
	a7 = aZ
	a8 = a0
	aS = b7
	aT = b8
y:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	d = aB
A:
	gJ = m.G1
	if gJ == 0 {
		goto B
	}
	ct = cr
	cu = aC
	cv = az
	aD = aA
	e = a7
	h = a8
	j = aS
	dG = aT
C:
	gL = m.G1
	if gL == 0 {
		goto D
	}
	ev = ct
	ew = a5
	aH = cv
	fN = j
	aU = au
E:
	Q = ev
	bd = cu
	aj = ew
	Z = aD
	cE = af
	cF = ag
	be = ah
	aV = fN
	ac = dG
	b9 = at
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = m.G1
	if g6 == 0 {
		goto G
	}
	cG = bd
	cH = aj
	bf = cE
	aJ = cF
	bg = be
H:
	g7 = m.G1
	if g7 == 0 {
		goto I
	}
	bh = cG
	bi = cH
	cI = Z
	bj = bf
	dI = aV
	ca = b9
J:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
	eC = bh
L:
	hd = m.G1
	if hd == 0 {
		goto M
	}
	eD = bi
	fO = ac
N:
	cJ = eC
	cK = eD
	cL = cI
	eE = bj
	dJ = dI
	dK = fO
	dL = ca
O:
	he = m.G1
	if he == 0 {
		goto P
	}
	eG = Q
	eH = eE
Q:
	cM = eG
	bl = cJ
	bm = cK
	bn = aH
	bo = cL
	cN = eH
	bp = aJ
	bq = bg
	cb = dJ
	cc = dK
	cd = dL
	ce = aU
d:
	hf = m.G1
	if hf == 0 {
		goto R
	}
	br = cM
	cO = cN
S:
	hg = m.G1
	if hg == 0 {
		goto T
	}
	W = ce
U:
	eJ = br
	cP = bl
	cQ = bm
	eK = bn
	cR = bo
	n = cO
	cS = bp
	eL = O
	cT = Y
	eM = bq
	dM = cb
	dN = cc
	cf = cd
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = m.G1
	if hh == 0 {
		goto W
	}
	cU = eJ
	R = eK
	K = eM
X:
	hj = m.G1
	if hj == 0 {
		goto Y
	}
	eY = cU
	bw = eL
	fQ = cf
Z:
	T = eY
	bx = cP
	al = cQ
	c3 = R
	aa = cR
	c4 = cS
	by = cT
	aW = dM
	ad = dN
	cg = fQ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = m.G1
	if hE == 0 {
		goto ab
	}
	c5 = bx
	c6 = al
	bz = c3
	aO = c4
	bA = by
ac:
	hF = m.G1
	if hF == 0 {
		goto ad
	}
	bB = c5
	bC = c6
	bD = bz
	c7 = aa
	dQ = aW
	ch = cg
ae:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(l == 4) != 0 {
		goto af
	}
	e4 = bB
ag:
	hL = m.G1
	if hL == 0 {
		goto ah
	}
	e5 = bC
	fR = ad
ai:
	c8 = e4
	c9 = e5
	e6 = bD
	da = c7
	dR = dQ
	dS = fR
	dT = ch
aj:
	hM = m.G1
	if hM == 0 {
		goto ak
	}
	e8 = T
	e9 = e6
al:
	fa = e8
	fb = c8
	fc = c9
	fd = e9
	fe = da
	ff = aO
	fg = bA
	fS = dR
	fT = dS
	fU = dT
am:
	hN = m.G1
	if hN == 0 {
		goto an
	}
	fh = fd
ao:
	fi = fa
	db = fb
	dc = fc
	N = fh
	dd = fe
	de = ff
	df = bw
	dg = fg
	dU = fS
	dV = fT
	dW = fU
ap:
	hP = m.G1
	if hP != 0 {
		goto aq
	}
	bF = base.B2i32(N <= 0)
ar:
	hQ = m.G1
	if hQ == 0 {
		goto as
	}
	fj = bF
	aP = df
at:
	U = fj
	bG = db
	am = dc
	ab = dd
	dh = de
	di = dg
	aX = dU
	ae = dV
	ci = dW
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = m.G1
	if hR == 0 {
		goto av
	}
	dj = bG
	dk = am
	bH = dh
	bI = di
aw:
	hS = m.G1
	if hS == 0 {
		goto ax
	}
	bJ = dj
	bK = dk
	dl = ab
	bL = bI
	dX = aX
	cj = ci
ay:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(l == 5) != 0 {
		goto az
	}
	fn = bJ
aA:
	hY = m.G1
	if hY == 0 {
		goto aB
	}
	fo = bK
	fV = ae
aC:
	dm = fn
	dn = fo
	do = dl
	dp = bL
	dY = dX
	dZ = fV
	d0 = cj
aD:
	hZ = m.G1
	if hZ == 0 {
		goto aE
	}
	fq = U
	fr = bH
aF:
	dq = fq
	an = dm
	ao = dn
	ap = do
	aq = fr
	ar = aP
	as = dp
	av = dY
	aw = dZ
	ax = d0
e:
	h0 = m.G1
	if h0 == 0 {
		goto aG
	}
	bN = dq
aH:
	h2 = m.G1
	if h2 == 0 {
		goto aI
	}
	bO = bN
aJ:
	h4 = m.G1
	if h4 == 0 {
		goto aK
	}
	bP = bO
aL:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(l == 6) != 0 {
		goto aM
	}
	dr = bP
aN:
	h9 = m.G1
	if h9 == 0 {
		goto aO
	}
	fu = dr
	fv = N
aP:
	fw = fu
	ds = fv
aQ:
	id = m.G1
	if id == 0 {
		goto aR
	}
	bQ = fw
aS:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(l == 7) != 0 {
		goto aT
	}
aU:
	dt = bQ
	du = ds
aV:
	ii = m.G1
	if ii == 0 {
		goto aW
	}
	fx = n
aX:
	dv = dt
	bR = an
	L = ao
	bS = du
	V = ap
	bT = fx
	bU = aq
	bV = ar
	bW = as
	bX = K
	ay = av
	X = aw
	ck = ax
	cl = W
aY:
	ij = m.G1
	if ij == 0 {
		goto aZ
	}
a0:
	ik = m.G1
	if ik == 0 {
		goto a1
	}
	bY = dv
	bZ = bR
a2:
	il = m.G1
	if il == 0 {
		goto a3
	}
	b0 = bY
	b1 = bS
	b2 = V
	d1 = ay
	cm = ck
a4:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(l == 8) != 0 {
		goto a5
	}
	fz = bZ
a6:
	dw = b0
	dx = fz
	dy = b1
	dz = b2
	cn = d1
	d2 = cm
a7:
	ir = m.G1
	if ir == 0 {
		goto a8
	}
	fA = dw
	dA = dx
	fB = dy
	fC = dz
	d3 = cn
	fW = d2
a9:
	is = m.G1
	if is == 0 {
		goto ba
	}
	fD = c
bb:
	fE = fD
	dB = fA
	b3 = dA
	dC = fB
	dD = fC
	d4 = d3
	d5 = fW
bc:
	iu = m.G1
	if iu == 0 {
		goto bd
	}
	b4 = fE
be:
	iw = m.G1
	if iw == 0 {
		goto bf
	}
	b5 = b4
bg:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(l == 9) != 0 {
		goto bh
	}
	dE = L
bi:
	iB = m.G1
	if iB == 0 {
		goto bj
	}
	fG = b5
bk:
	fH = fG
	fI = dE
bl:
	iG = m.G1
	if iG == 0 {
		goto bm
	}
	dF = fH
bn:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(l == 10) != 0 {
		goto bo
	}
bp:
	aR = b3
b:
	iK = m.G1
	if iK == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 92
	f1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iU = *(*int64)(unsafe.Add(a, uint32(f)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	iV = *(*int64)(unsafe.Add(a, uint32(f)+32))
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ga = *(*int32)(unsafe.Add(a, uint32(f)+52))
	gb = *(*int32)(unsafe.Add(a, uint32(f)+56))
	iW = *(*int64)(unsafe.Add(a, uint32(f)+60))
	gc = *(*int32)(unsafe.Add(a, uint32(f)+68))
	gd = *(*int32)(unsafe.Add(a, uint32(f)+72))
	iX = *(*int64)(unsafe.Add(a, uint32(f)+76))
	ge = *(*int32)(unsafe.Add(a, uint32(f)+84))
	gf = *(*int32)(unsafe.Add(a, uint32(f)+88))
	gg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = f2
	d6 = f3
	aY = gg
	co = f4
	az = f5
	aA = f6
	af = f7
	ag = f8
	aB = ga
	aZ = f9
	d7 = gb
	cp = gc
	a0 = gd
	Y = ge
	ah = gf
	b7 = iU
	b8 = iV
	at = iW
	au = iX
	goto h
a:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = E
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = D
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 92
	m.StepsLeft = b
	return 0
i:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	l = gn
	goto j
k:
	gq = m.G0
	d8 = gq - 16
	m.G0 = d8
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(gr)
	gs = *(*int32)(unsafe.Add(a, uint32(c)+120))
	a1 = gs
	k = d8
	goto l
m:
	if a1 != 0 {
		eb = a1
		cq = aY
		a5 = co
		goto s
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+24))
	a2 = gv
	a3 = c + 120
	goto n
o:
	m.StepsLeft = b - 1
	gx = Fn2136(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		q = c
		r = a2
		s = aY
		t = a3
		u = az
		v = aA
		w = af
		x = ag
		y = aB
		z = aZ
		A = cp
		B = a0
		C = Y
		D = ah
		G = b7
		H = b8
		I = at
		J = au
		E = 0
		goto a
	}
	a4 = gx
	goto p
q:
	ea = gz
	goto r
t:
	a6 = c + 72
	O = c + 40
	goto u
v:
	m.StepsLeft = b - 1
	gC = Fn2073(m, a6, O)
	a = m.M
	b = m.StepsLeft
	ec = 1
	gD = m.G1
	if gD == ec {
		q = c
		r = a6
		s = cq
		t = a5
		u = az
		v = aA
		w = af
		x = ag
		y = aB
		z = aZ
		A = O
		B = a0
		C = Y
		D = ah
		G = b7
		H = b8
		I = at
		J = au
		E = ec
		goto a
	}
	aC = gC
	goto w
x:
	if aC != 0 {
		aR = aC
		goto b
	}
	iY = *(*int64)(unsafe.Add(a, uint32(c)+128))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	cr = ed
	a7 = ee
	a8 = gF
	aS = base.I64_extend_i32_s(ee)
	aT = iY
	goto y
z:
	m.StepsLeft = b - 1
	gH = Fn1669(m, aS)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		q = c
		r = cr
		s = aC
		t = a5
		u = az
		v = aA
		w = af
		x = ag
		y = aB
		z = a7
		A = O
		B = a8
		C = Y
		D = ah
		G = aS
		H = aT
		I = at
		J = au
		E = 2
		goto a
	}
	d = gH
	goto A
B:
	if d == 0 {
		goto br
	}
	fJ = base.I64_rem_s(aT, aS)
	ef = 0
	eg = a7
	eh = a8
	fK = aT - fJ
	ei = base.I32_wrap_i64(fJ)
bs:
	ej = 1
	gK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gK + ej
	fL = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ct = base.B2i32(127 < uint64(fL))
	cu = ef
	cv = ej
	aD = ei
	e = eg
	h = eh
	j = fL
	dG = fK
	goto C
br:
	cs = 0
	ef = 7
	eg = cs
	eh = cs
	fK = 0
	ei = cs
	goto bs
D:
	if ct == 0 {
		goto bt
	}
	if uint64(j) <= 16383 {
		goto bu
	}
	o = k + 6
	if uint64(j) <= 72057594037927935 {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(j)
	cD = base.I32_wrap_i64(j)
	P = 128
	gX = int32(uint32(cD)>>8) | P
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(gX)
	gY = int32(uint32(cD)>>15) | P
	*(*uint8)(unsafe.Add(a, uint32(o)+6)) = uint8(gY)
	gZ = int32(uint32(cD)>>22) | P
	*(*uint8)(unsafe.Add(a, uint32(o)+5)) = uint8(gZ)
	g0 = base.I32_wrap_i64(int64(uint64(j)>>29)) | P
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(g0)
	g1 = base.I32_wrap_i64(int64(uint64(j)>>36)) | P
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(g1)
	g2 = base.I32_wrap_i64(int64(uint64(j)>>43)) | P
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(g2)
	g3 = base.I32_wrap_i64(int64(uint64(j)>>50)) | P
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(g3)
	g4 = base.I32_wrap_i64(int64(uint64(j)>>57)) | P
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(g4)
	aG = 9
bw:
	g5 = base.B2i32(0 < aG)
	if 0 < aG {
		bc = aG
		goto c
	}
	cM = g5
	bl = cu
	bm = aD
	bn = aG
	bo = aD
	cN = af
	bp = ag
	bq = ah
	cb = 0
	cc = dG
	cd = at
	ce = au
	goto d
c:
	ev = bc
	ew = aD
	aH = bc
	fN = 0
	aU = base.I64_extend_i32_s(e)
	goto E
bt:
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(j)
	bc = cv
	goto c
bu:
	ek = base.I32_wrap_i64(j)
	gM = ek & 127
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(gM)
	gN = int32(uint32(ek)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(gN)
	bc = 2
	goto c
bv:
	gO = m.G0
	aE = gO - 16
	dH = j
	aF = 1
	cw = aE + 3
	a9 = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = base.I32_wrap_i64(dH) | 128
	*(*uint8)(unsafe.Add(a, uint32(a9+(aE+6)))) = uint8(gP)
	cx = 1
	cy = a9 + cx
	fM = int64(uint64(dH) >> 7)
	if fM != 0 {
		dH = fM
		aF = aF + cx
		cw = cw + cx
		a9 = cy
		goto bx
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+6)))
	gR = gQ & 127
	*(*uint8)(unsafe.Add(a, uint32(aE)+6)) = uint8(gR)
	el = aF & 3
	em = 0
	if 4 <= uint32(aF) {
		goto by
	}
	er = a9
	es = em
bz:
	cA = o + es
	cB = aE + 6 + er
	et = el
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(gW)
	cC = 1
	eu = et - cC
	if eu != 0 {
		cA = cA + cC
		cB = cB - cC
		et = eu
		goto bA
	}
bB:
	aG = cy
	goto bw
by:
	ai = cw
	cz = em
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = o + cz
	en = 3
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ai+en))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(gS)
	eo = 1
	ep = 2
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ep))))
	*(*uint8)(unsafe.Add(a, uint32(ba+eo))) = uint8(gT)
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(ai+eo))))
	*(*uint8)(unsafe.Add(a, uint32(ba+ep))) = uint8(gU)
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(ba+en))) = uint8(gV)
	eq = 4
	bb = cz + eq
	if aF&-4 != bb {
		ai = ai - eq
		cz = bb
		goto bC
	}
	if el == 0 {
		goto bB
	}
	er = bb ^ -1 + cy
	es = bb
	goto bz
G:
	if bd != 0 {
		cM = Q
		bl = bd
		bm = aj
		bn = aH
		bo = Z
		cN = cE
		bp = cF
		bq = be
		cb = aV
		cc = ac
		cd = b9
		ce = aU
		goto d
	}
	ex = e - aj
	if Q < ex {
		goto bD
	}
	aI = ex
bE:
	if aI != 0 {
		goto bF
	}
	ez = be
bG:
	eA = aj + aI
	cG = 0
	cH = eA
	bf = base.B2i32(e != eA)
	aJ = aI
	bg = ez
	goto H
bD:
	aI = Q
	goto bE
bF:
	ey = k + 6 + (aH - Q)
	base.MemoryCopy(m, aj+d, ey, aI)
	ez = ey
	goto bG
I:
	if bf != 0 {
		cJ = cG
		cK = cH
		cL = Z
		eE = bf
		dJ = aV
		dK = ac
		dL = b9
		goto O
	}
	eB = e - Z
	g8 = *(*int32)(unsafe.Add(a, uint32(h)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	bh = Z + d
	bi = eB
	cI = 0
	bj = g9
	dI = aV + base.I64_extend_i32_s(eB)
	ca = ac + base.I64_extend_i32_s(Z)
	goto J
K:
	m.StepsLeft = b - 1
	hb = m.T0[bj].(func(*base.Module, int32, int32, int32, int64) int32)(m, h, bh, bi, ca)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		q = c
		r = Q
		s = bh
		t = bi
		u = aH
		v = cI
		w = bj
		x = aJ
		y = d
		z = e
		A = O
		B = h
		C = Y
		D = bg
		G = dI
		H = ac
		I = ca
		J = aU
		E = 3
		goto a
	}
	eC = hb
	goto L
M:
	eD = 0
	fO = ac + aU
	goto N
P:
	bk = Q - aJ
	eF = base.B2i32(0 < bk)
	if 0 < bk {
		Q = bk
		bd = cJ
		aj = cK
		Z = cL
		cE = eF
		cF = aJ
		be = bg
		aV = dJ
		ac = dK
		b9 = dL
		goto F
	}
	eG = bk
	eH = eF
	goto Q
R:
	eI = *(*int32)(unsafe.Add(a, uint32(O)))
	br = base.B2i32(eI == 0)
	cO = eI
	goto S
T:
	if br != 0 {
		dv = br
		bR = bl
		L = bm
		bS = bn
		V = bo
		bT = cO
		bU = bp
		bV = O
		bW = Y
		bX = bq
		ay = cb
		X = cc
		ck = cd
		cl = ce
		goto aY
	}
	W = base.I64_extend_i32_s(e)
	goto U
W:
	hi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(n)))
	cU = base.B2i32(127 < uint32(eN))
	R = eN
	K = hi
	goto X
Y:
	if cU == 0 {
		goto bH
	}
	if uint32(R) <= 16383 {
		goto bI
	}
	p = k + 6
	F = base.I64_extend_i32_s(R)
	if uint64(F) <= 72057594037927935 {
		goto bJ
	}
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(F)
	c2 = base.I32_wrap_i64(F)
	S = 128
	hv = int32(uint32(c2)>>8) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(hv)
	hw = int32(uint32(c2)>>15) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(hw)
	hx = int32(uint32(c2)>>22) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+5)) = uint8(hx)
	hy = base.I32_wrap_i64(int64(uint64(F)>>29)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(hy)
	hz = base.I32_wrap_i64(int64(uint64(F)>>36)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(hz)
	hA = base.I32_wrap_i64(int64(uint64(F)>>43)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(hA)
	hB = base.I32_wrap_i64(int64(uint64(F)>>50)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(hB)
	hC = base.I32_wrap_i64(int64(uint64(F)>>57)) | S
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(hC)
	aM = 9
bK:
	hD = base.B2i32(aM <= 0)
	if aM <= 0 {
		fi = hD
		db = cP
		dc = cQ
		N = R
		dd = cR
		de = cS
		df = aM
		dg = cT
		dU = dM
		dV = dN
		dW = F
		goto ap
	}
	bv = aM
	dP = F
f:
	eY = bv
	bw = bv
	fQ = dP
	goto Z
bH:
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(R)
	bv = 1
	dP = cf
	goto f
bI:
	hk = R & 127
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(hk)
	hl = int32(uint32(R)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(hl)
	bv = 2
	dP = cf
	goto f
bJ:
	hm = m.G0
	aK = hm - 16
	dO = F
	aL = 1
	cV = aK + 3
	bs = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = base.I32_wrap_i64(dO) | 128
	*(*uint8)(unsafe.Add(a, uint32(bs+(aK+6)))) = uint8(hn)
	cW = 1
	cX = bs + cW
	fP = int64(uint64(dO) >> 7)
	if fP != 0 {
		dO = fP
		aL = aL + cW
		cV = cV + cW
		bs = cX
		goto bL
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+6)))
	hp = ho & 127
	*(*uint8)(unsafe.Add(a, uint32(aK)+6)) = uint8(hp)
	eO = aL & 3
	eP = 0
	if 4 <= uint32(aL) {
		goto bM
	}
	eU = bs
	eV = eP
bN:
	cZ = p + eV
	c0 = aK + 6 + eU
	eW = eO
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(hu)
	c1 = 1
	eX = eW - c1
	if eX != 0 {
		cZ = cZ + c1
		c0 = c0 - c1
		eW = eX
		goto bO
	}
bP:
	aM = cX
	goto bK
bM:
	ak = cV
	cY = eP
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = p + cY
	eQ = 3
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ak+eQ))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(hq)
	eR = 1
	eS = 2
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ak+eS))))
	*(*uint8)(unsafe.Add(a, uint32(bt+eR))) = uint8(hr)
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ak+eR))))
	*(*uint8)(unsafe.Add(a, uint32(bt+eS))) = uint8(hs)
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(bt+eQ))) = uint8(ht)
	eT = 4
	bu = cY + eT
	if aL&-4 != bu {
		ak = ak - eT
		cY = bu
		goto bQ
	}
	if eO == 0 {
		goto bP
	}
	eU = bu ^ -1 + cX
	eV = bu
	goto bN
ab:
	if bx != 0 {
		fa = T
		fb = bx
		fc = al
		fd = c3
		fe = aa
		ff = c4
		fg = by
		fS = aW
		fT = ad
		fU = cg
		goto am
	}
	eZ = e - al
	if T < eZ {
		goto bR
	}
	aN = eZ
bS:
	if aN != 0 {
		goto bT
	}
	e1 = by
bU:
	e2 = al + aN
	c5 = 0
	c6 = e2
	bz = base.B2i32(e != e2)
	aO = aN
	bA = e1
	goto ac
bR:
	aN = T
	goto bS
bT:
	e0 = bw - T
	base.MemoryCopy(m, al+d, e0+(k+6), aN)
	e1 = e0
	goto bU
ad:
	if bz != 0 {
		c8 = c5
		c9 = c6
		e6 = bz
		da = aa
		dR = aW
		dS = ad
		dT = cg
		goto aj
	}
	e3 = e - aa
	hG = *(*int32)(unsafe.Add(a, uint32(h)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	bB = aa + d
	bC = e3
	bD = hH
	c7 = 0
	dQ = aW + base.I64_extend_i32_s(e3)
	ch = ad + base.I64_extend_i32_s(aa)
	goto ae
af:
	m.StepsLeft = b - 1
	hJ = m.T0[bD].(func(*base.Module, int32, int32, int32, int64) int32)(m, h, bB, bC, ch)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		q = c
		r = T
		s = bB
		t = bC
		u = bD
		v = c7
		w = n
		x = aO
		y = d
		z = e
		A = bw
		B = h
		C = bA
		D = K
		G = dQ
		H = ad
		I = ch
		J = W
		E = 4
		goto a
	}
	e4 = hJ
	goto ag
ah:
	e5 = 0
	fR = ad + W
	goto ai
ak:
	bE = T - aO
	e7 = base.B2i32(0 < bE)
	if 0 < bE {
		T = bE
		bx = c8
		al = c9
		c3 = e7
		aa = da
		c4 = aO
		by = bA
		aW = dR
		ad = dS
		cg = dT
		goto aa
	}
	e8 = bE
	e9 = e7
	goto al
an:
	hO = *(*int32)(unsafe.Add(a, uint32(n)))
	fh = hO
	goto ao
aq:
	bF = fi
	goto ar
as:
	if bF != 0 {
		dq = bF
		an = db
		ao = dc
		ap = dd
		aq = de
		ar = df
		as = dg
		av = dU
		aw = dV
		ax = dW
		goto e
	}
	fj = N
	aP = n + 8
	goto at
av:
	if bG != 0 {
		dq = U
		an = bG
		ao = am
		ap = ab
		aq = dh
		ar = aP
		as = di
		av = aX
		aw = ae
		ax = ci
		goto e
	}
	fk = e - am
	if U < fk {
		goto bV
	}
	aQ = fk
bW:
	if aQ != 0 {
		goto bX
	}
bY:
	fl = am + aQ
	dj = 0
	dk = fl
	bH = aQ
	bI = base.B2i32(e != fl)
	goto aw
bV:
	aQ = U
	goto bW
bX:
	base.MemoryCopy(m, am+d, aP+(N-U), aQ)
	goto bY
ax:
	if bI != 0 {
		dm = dj
		dn = dk
		do = ab
		dp = bI
		dY = aX
		dZ = ae
		d0 = ci
		goto aD
	}
	fm = e - ab
	hT = *(*int32)(unsafe.Add(a, uint32(h)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	bJ = ab + d
	bK = fm
	dl = 0
	bL = hU
	dX = aX + base.I64_extend_i32_s(fm)
	cj = ae + base.I64_extend_i32_s(ab)
	goto ay
az:
	m.StepsLeft = b - 1
	hW = m.T0[bL].(func(*base.Module, int32, int32, int32, int64) int32)(m, h, bJ, bK, cj)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		q = c
		r = U
		s = bJ
		t = bK
		u = N
		v = dl
		w = n
		x = bH
		y = d
		z = e
		A = aP
		B = h
		C = bL
		D = K
		G = dX
		H = ae
		I = cj
		J = W
		E = 5
		goto a
	}
	fn = hW
	goto aA
aB:
	fo = 0
	fV = ae + W
	goto aC
aE:
	bM = U - bH
	fp = base.B2i32(0 < bM)
	if 0 < bM {
		U = bM
		bG = dm
		am = dn
		ab = do
		dh = fp
		di = dp
		aX = dY
		ae = dZ
		ci = d0
		goto au
	}
	fq = bM
	fr = fp
	goto aF
aG:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bN = h1
	goto aH
aI:
	if bN != 0 {
		dt = bN
		du = N
		goto aV
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = base.B2i32(h3 == 0)
	goto aJ
aK:
	if bO != 0 {
		fw = bO
		ds = N
		goto aQ
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[9]))
	bP = h5
	goto aL
aM:
	m.StepsLeft = b - 1
	h7 = m.T0[bP].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		q = c
		r = bP
		s = an
		t = ao
		u = N
		v = ap
		w = n
		x = aq
		y = d
		z = e
		A = ar
		B = h
		C = as
		D = K
		G = av
		H = aw
		I = ax
		J = W
		E = 6
		goto a
	}
	dr = h7
	goto aN
aO:
	ia = 18699368
	fs = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = fs - dr
	ib = 18699404
	ic = *(*int32)(unsafe.Add(a, _consts[11]))
	ft = ic - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = ft
	fu = ft
	fv = fs
	goto aP
aR:
	ie = *(*int32)(unsafe.Add(a, _consts[12]))
	bQ = ie
	goto aS
aT:
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		q = c
		r = bQ
		s = an
		t = ao
		u = ds
		v = ap
		w = n
		x = aq
		y = d
		z = e
		A = ar
		B = h
		C = as
		D = K
		G = av
		H = aw
		I = ax
		J = W
		E = 7
		goto a
	}
	goto aU
aW:
	if K != 0 {
		eJ = dt
		cP = an
		cQ = ao
		eK = du
		cR = ap
		n = K
		cS = aq
		eL = ar
		cT = as
		eM = K
		dM = av
		dN = aw
		cf = ax
		goto V
	}
	fx = K
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto a0
a1:
	if bR != 0 {
		fA = dv
		dA = bR
		fB = bS
		fC = V
		d3 = ay
		fW = ck
		goto a9
	}
	if d != 0 {
		bY = base.B2i32(L <= V)
		bZ = 0
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = X + base.I64_extend_i32_s(L)
	iZ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = iZ + ay
	aR = 0
	goto b
a3:
	if bY != 0 {
		dw = bY
		dx = bZ
		dy = bS
		dz = V
		cn = ay
		d2 = ck
		goto a7
	}
	fy = L - V
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	in = *(*int32)(unsafe.Add(a, uint32(im)+12))
	b0 = fy
	b1 = V + d
	b2 = in
	d1 = ay + base.I64_extend_i32_u(fy)
	cm = X + base.I64_extend_i32_s(V)
	goto a4
a5:
	m.StepsLeft = b - 1
	ip = m.T0[b2].(func(*base.Module, int32, int32, int32, int64) int32)(m, h, b1, b0, cm)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		q = c
		r = b0
		s = bZ
		t = L
		u = b1
		v = b2
		w = bT
		x = bU
		y = d
		z = e
		A = bV
		B = h
		C = bW
		D = bX
		G = d1
		H = X
		I = cm
		J = cl
		E = 8
		goto a
	}
	fz = ip
	goto a6
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = X + base.I64_extend_i32_s(L)
	i0 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = i0 + cn
	fE = c
	dB = dw
	b3 = dx
	dC = dy
	dD = dz
	d4 = cn
	d5 = d2
	goto bc
ba:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = X + base.I64_extend_i32_s(L)
	i1 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = i1 + d3
	it = base.B2i32(d == 0)
	if d == 0 {
		aR = dA
		goto b
	}
	fD = it
	goto bb
bd:
	iv = *(*int32)(unsafe.Add(a, _consts[8]))
	b4 = base.B2i32(iv == 0)
	goto be
bf:
	if b4 != 0 {
		fH = b4
		fI = L
		goto bl
	}
	ix = *(*int32)(unsafe.Add(a, _consts[9]))
	b5 = ix
	goto bg
bh:
	m.StepsLeft = b - 1
	iz = m.T0[b5].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		q = b5
		r = dB
		s = b3
		t = L
		u = dC
		v = dD
		w = bT
		x = bU
		y = d
		z = e
		A = bV
		B = h
		C = bW
		D = bX
		G = d4
		H = X
		I = d5
		J = cl
		E = 9
		goto a
	}
	dE = iz
	goto bi
bj:
	iC = 18699368
	iD = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = iD - dE
	iE = 18699404
	iF = *(*int32)(unsafe.Add(a, _consts[11]))
	fF = iF - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = fF
	fG = fF
	goto bk
bm:
	iH = *(*int32)(unsafe.Add(a, _consts[12]))
	dF = iH
	goto bn
bo:
	m.StepsLeft = b - 1
	m.T0[dF].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		q = dF
		r = dB
		s = b3
		t = fI
		u = dC
		v = dD
		w = bT
		x = bU
		y = d
		z = e
		A = bV
		B = h
		C = bW
		D = bX
		G = d4
		H = X
		I = d5
		J = cl
		E = 10
		goto a
	}
	goto bp
bq:
	m.G0 = k + 16
	m.StepsLeft = b
	return aR
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, du, dv, dw, dx, dy, g, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, C, ad, U, ae, af, b2, br, ar, b3, i, bs int32
	var as, bt, at, dN, dO, dP, dQ, dR, dS, dT, j, dU, dV, b4, dW, au int32
	var c, dX, b5, dY, b6, dZ, d0, aS, d1, b7, b8, d2, bu, d3, d4, bv int32
	var d5, b9, d6, ag, Y, aT, av, d, d7, d8, aU, d9, ea, aw, eb, ca int32
	var ec, ed, cb, ee, ef, cc, cd, bw, eg, bx, eh, ei, ce, cf, ej, cg int32
	var ek, el, aV, by, W, J, em, ch, ci, cj, aW, ck, cl, en, eo, bz int32
	var cm, k, aX, ah, A, D, E, F, ep, eq, ax, er, cn, es, et, eu int32
	var aY, ev, co, aZ, ew, ex, ey, a0, ez, cp, cq, cr, eA, cs, bA, H int32
	var eB, eC, a1, eD, eE, ay, eF, ct, eG, eH, eI, a2, eJ, cu, cv, eK int32
	var eL, a3, eM, eN, a4, eO, eP, eQ, ai, eR, eS, eT, az, eU, eV, eW int32
	var X, eX, eY, aj, eZ, e0, e1, bB, e2, e3, e4, bC, e5, e6, e7, aA int32
	var e8, cw, a5, a6, e9, fa, a7, fb, fc, fd, a8, fe, cx, a9, ba, bb int32
	var ff, cy, bD, bE, fg, cz, cA, cB, aB, cC, cD, cE, cF, cG, cH, fh int32
	var fi, fj, B, Z, G, O, K, P, I, Q, L, fk, fl, fm, cI, cJ int32
	var cK, cL, bF, fn, cM, fo, fp, fq, bc, fr, fs, ft, cN, fu, aC, fv int32
	var fw, fx, ak, al, aa, aD, am, aE, aF, an, aG, fy, fz, fA, cO, bG int32
	var cP, cQ, cR, cS, cT, bH, cU, fB, aH, bI, ab, bd, aI, be, bf, aJ int32
	var bg, fC, fD, bh, fE, fF, bi, fG, fH, fI, bJ, fJ, fK, fL, fM, fN int32
	var cV, cW, cX, fO, fP, bK, fQ, fR, bj, cY, cZ, c0, c1, c2, bL, bM int32
	var c3, fS, bN, fT, c4, c5, c6, c7, bO, bP, bQ, aK, aL, c8, c9, fU int32
	var da, fV, bk, bl, aM, aN, aO, aP, fW, fX, bR, fY, db, fZ, f0, dc int32
	var f1, dd, de, bS, bT, bU, bV, f2, df, dg, f3, dh, R, S, f4, l int32
	var n, o, p, q, r, s, t, u, v, w, f5, f6, f7, f8, f9, ga int32
	var h, gb, gc, gd int32
	var bW, ge, gf, gg, bX, aQ, ao, gh, e, gi, gj, bY, di, gk, dj, f int64
	var bm, ap, V, dk, aq, dl, dm, bn, ac, bo, bp, bZ, dn, T, aR, do int64
	var bq, dp, dq, dr, b0, ds, dt, b1, x, y, z int64
	_, _, _, _ = e3, e6, fK, fM
	N = 0
	bW = 0
	du = m.G1
	if du == 2 {
		goto m
	}
	C = l0
	ad = l1
	U = l2
	ae = l3
	af = l4
	b2 = N
	br = N
	ar = N
	b3 = N
	i = N
	bs = N
	as = N
	bt = N
	at = N
	bX = bW
	aQ = bW
	ao = bW
n:
	dN = m.G1
	if dN == 2 {
		goto o
	}
	j = N
p:
	dU = m.G1
	if dU == 0 {
		goto q
	}
	au = b2
	c = b3
r:
	dX = m.G1
	if au != 0 {
		goto s
	}
	b5 = 1
t:
	if b5 != 0 {
		goto u
	}
	b8 = au
v:
	d2 = m.G1
	if d2 == 0 {
		goto w
	}
	ag = ad
	Y = b8
	aT = br
	av = bs
	d = bt
	e = bX
x:
	d7 = m.G1
	if d7 == 0 {
		goto y
	}
	aU = aT
z:
	d9 = m.G1
	if d9 == 0 {
		goto A
	}
	aw = aU
B:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	bY = aQ
D:
	ed = m.G1
	if ed == 0 {
		bw = aw
		f = bY
		goto g
	}
	cb = aw
	di = bY
E:
	ee = m.G1
	if ee == 0 {
		goto F
	}
	cd = cb
	dj = di
G:
	bw = cd
	f = dj
g:
	eg = m.G1
	if eg == 0 {
		goto H
	}
	aV = C
	by = ag
	W = Y
	J = bw
I:
	em = m.G1
	if em == 0 {
		goto J
	}
	k = aV
	aX = by
	ah = W
	A = ar
	D = av
	E = as
	F = at
K:
	ep = m.G1
	if ep == 0 {
		goto L
	}
	ax = aX
	ap = ao
M:
	er = m.G1
	if ax != 0 {
		goto N
	}
	cn = 1
O:
	if cn != 0 {
		goto P
	}
	aZ = ax
Q:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
	a0 = ah
S:
	ez = m.G1
	if a0 != 0 {
		goto T
	}
	cp = 1
U:
	if cp == 0 {
		bA = aZ
		H = a0
		V = ap
		goto h
	}
	cq = aZ
	cr = a0
V:
	eA = m.G1
	if eA == 0 {
		goto W
	}
	cs = cr
X:
	bA = cq
	H = cs
	V = ap
h:
	eB = m.G1
	if eB == 0 {
		goto Y
	}
	a1 = bA
Z:
	eD = m.G1
	if eD == 0 {
		goto aa
	}
	ay = a1
ab:
	eF = m.G1
	if ay != 0 {
		goto ac
	}
	ct = 1
ad:
	if ct != 0 {
		goto ae
	}
	cv = ay
af:
	eK = m.G1
	if eK == 0 {
		goto ag
	}
	a3 = cv
ah:
	eM = m.G1
	if eM == 0 {
		goto ai
	}
	a4 = a3
aj:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(j == 5) != 0 {
		goto ak
	}
	ai = a4
al:
	eR = m.G1
	if eR == 0 {
		goto am
	}
	az = J
	ac = V
an:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(j == 6) != 0 {
		goto ao
	}
	X = ai
ap:
	eX = m.G1
	if eX == 0 {
		goto aq
	}
	aj = az
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(j == 7) != 0 {
		goto as
	}
	bB = i
at:
	e2 = m.G1
	if e2 == 0 {
		goto au
	}
	cw = X
	a5 = aj
	a6 = bB
	bo = ac
av:
	e9 = m.G1
	if e9 == 0 {
		goto aw
	}
	a7 = cw
ax:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(j == 8) != 0 {
		goto ay
	}
	a8 = a7
az:
	fe = m.G1
	if a8 != 0 {
		goto aA
	}
	cx = 1
aB:
	if cx == 0 {
		B = k
		Z = a8
		G = H
		O = a5
		K = A
		P = a6
		I = D
		Q = E
		L = F
		T = bo
		goto c
	}
	a9 = a8
	ba = a5
	bb = a6
	bp = bo
d:
	ff = m.G1
	if ff == 0 {
		goto aC
	}
aD:
	cy = a9
	bD = ba
	bE = bb
	bZ = bp
aE:
	fg = m.G1
	if fg == 0 {
		goto aF
	}
	cA = k
	cB = cy
	aB = H
	cC = bD
	cD = A
	cE = bE
	cF = D
	cG = E
	cH = F
	dn = bZ
aG:
	fh = m.G1
	if fh == 0 {
		goto aH
	}
	B = cA
	Z = cB
	G = aB
	O = cC
	K = cD
	P = cE
	I = cF
	Q = cG
	L = cH
	T = dn
c:
	fk = m.G1
	if fk == 0 {
		goto aI
	}
	bF = Z
aJ:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(j == 9) != 0 {
		goto aK
	}
aL:
	fp = m.G1
	if fp == 0 {
		goto aM
	}
	bc = bF
aN:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(j == 10) != 0 {
		goto aO
	}
aP:
	ft = m.G1
	if ft == 0 {
		goto aQ
	}
	aC = bc
aR:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(j == 11) != 0 {
		goto aS
	}
aT:
	fx = m.G1
	if fx == 0 {
		aH = B
		bI = aC
		ab = G
		bd = O
		aI = K
		be = P
		bf = I
		aJ = Q
		bg = L
		bq = T
		goto i
	}
	ak = B
	al = aC
	aa = G
	aD = O
	am = K
	aE = P
	aF = I
	an = Q
	aG = L
	aR = T
j:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(j == 12) != 0 {
		goto aU
	}
aV:
	fA = m.G1
	if fA == 0 {
		goto aW
	}
	cO = ak
	bG = al
	cP = aa
	cQ = aD
	cR = am
	cS = aE
	cT = aF
	bH = an
	cU = aG
	do = aR
aX:
	fB = m.G1
	if fB == 0 {
		goto aY
	}
aZ:
	aH = cO
	bI = bG
	ab = cP
	bd = cQ
	aI = cR
	be = cS
	bf = cT
	aJ = bH
	bg = cU
	bq = do
i:
	fC = m.G1
	if fC == 0 {
		goto a0
	}
	bh = bI
a1:
	fE = m.G1
	if fE == 0 {
		goto a2
	}
	bi = bh
a3:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(j == 13) != 0 {
		goto a4
	}
	bJ = bi
a5:
	fJ = m.G1
	if fJ == 0 {
		goto a6
	}
	cW = bJ
a7:
	cX = cW
a8:
	fO = m.G1
	if fO == 0 {
		goto a9
	}
	bK = cX
ba:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(j == 14) != 0 {
		goto bb
	}
bc:
	bj = aH
	cY = U
	cZ = ae
	c0 = af
	c1 = ab
	c2 = aI
	bL = c
	bM = aJ
	c3 = d
	dp = e
	dq = f
bd:
	fS = m.G1
	if fS == 0 {
		goto be
	}
	c4 = c1
	c5 = c2
bf:
	c6 = bj
	c7 = cY
	bO = cZ
	bP = c0
	bQ = c4
	aK = c5
	aL = bL
	c8 = bM
	c9 = c3
	dr = dp
	b0 = dq
bg:
	fU = m.G1
	if fU == 0 {
		goto bh
	}
	dd = c6
	de = bQ
bi:
	bS = dd
	bT = bP
	bU = de
	bV = aL
k:
	f2 = m.G1
	if f2 == 0 {
		goto bj
	}
bk:
	df = bU
	dg = bV
bl:
	f3 = m.G1
	if f3 != 0 {
		goto bm
	}
	dh = 0
bn:
	R = dh
	S = dg
b:
	f4 = m.G1
	if f4 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 80
	dy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ge = *(*int64)(unsafe.Add(a, uint32(g)+44))
	gf = *(*int64)(unsafe.Add(a, uint32(g)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+60))
	gg = *(*int64)(unsafe.Add(a, uint32(g)+64))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+72))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+76))
	dM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = dz
	ad = dM
	U = dA
	ae = dB
	af = dC
	b2 = dD
	br = dE
	ar = dF
	b3 = dG
	i = dI
	bs = dH
	as = dJ
	bt = dK
	at = dL
	bX = ge
	aQ = gf
	ao = gg
	goto n
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = w
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = t
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = v
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 80
	m.StepsLeft = b
	return 0
o:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	j = dT
	goto p
q:
	dV = m.G0
	b4 = dV - 16
	m.G0 = b4
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+60)))
	au = base.B2i32(dW&8 == 0)
	c = b4
	goto r
s:
	b5 = dX
	goto t
u:
	dY = m.G1
	b6 = 0
	if base.B2i32(dY == b6)|base.B2i32(j == b6) != 0 {
		goto bp
	}
	aS = au
bq:
	d1 = m.G1
	if aS != 0 {
		goto br
	}
	b7 = 1
bs:
	if b7 == 0 {
		R = aS
		S = c
		goto b
	}
	b8 = aS
	goto v
bp:
	m.StepsLeft = b - 1
	dZ = Fn2970(m, C)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		l = C
		n = ad
		o = au
		p = br
		q = ar
		r = i
		s = bs
		t = as
		u = bt
		v = at
		x = bX
		y = aQ
		z = ao
		w = 0
		goto a
	}
	aS = dZ
	goto bq
br:
	b7 = d1
	goto bs
w:
	bu = 25
	if ad < 0 {
		R = bu
		S = c
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(C)+112))
	if d3 <= ad {
		R = bu
		S = c
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(C)+116))
	bv = d4 + ad*12
	d5 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	gh = int64(*(*int32)(unsafe.Add(a, uint32(bv)+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+56))
	d6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	ag = d6
	Y = bu
	aT = base.B2i32(b9 == 0)
	av = b9
	d = d5
	e = gh
	goto x
y:
	if aT != 0 {
		d8 = *(*int32)(unsafe.Add(a, uint32(C)+24))
		aU = base.B2i32(d8 < 5)
		goto z
	}
	gi = *(*int64)(unsafe.Add(a, uint32(av)+8))
	bw = aT
	f = gi
	goto g
A:
	if aU != 0 {
		cb = aU
		di = aQ
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C)+48))
	aw = ea
	goto B
C:
	m.StepsLeft = b - 1
	gj = Fn1715(m, aw, 0)
	a = m.M
	b = m.StepsLeft
	ca = 1
	ec = m.G1
	if ec == ca {
		l = C
		n = ag
		o = Y
		p = aw
		q = ar
		r = i
		s = av
		t = as
		u = d
		v = at
		x = e
		y = aQ
		z = ao
		w = ca
		goto a
	}
	bY = gj
	goto D
F:
	ef = *(*int32)(unsafe.Add(a, uint32(C)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(cc)+24))
	cd = cc
	dj = gk
	goto G
H:
	if ag < 0 {
		R = Y
		S = c
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+52))
	eh = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if eh <= ag {
		R = Y
		S = c
		goto b
	}
	if U < 0 {
		R = Y
		S = c
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(ei+ag<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	ej = base.B2i32(cf <= U)
	if cf <= U {
		R = Y
		S = c
		goto b
	}
	cg = U*24 + ce
	ek = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+60))
	aV = el
	by = cg
	W = cg + 20
	J = ej
	goto I
J:
	if aV == 0 {
		goto bt
	}
	cj = aV
bu:
	aW = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if ck != 0 {
		c6 = cj
		c7 = U
		bO = ae
		bP = af
		bQ = W
		aK = ck
		aL = c
		c8 = aW
		c9 = d
		dr = e
		b0 = f
		goto bg
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W)+8))
	en = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cm = cl + 1
	k = eo
	aX = base.B2i32(cm == bz)
	ah = bz
	A = cm
	D = cl
	E = aW
	F = en
	goto K
bt:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	ci = base.B2i32(ch == 0)
	if ch == 0 {
		cA = ci
		cB = by
		aB = W
		cC = J
		cD = ar
		cE = i
		cF = av
		cG = as
		cH = at
		dn = ao
		goto aG
	}
	cj = ci
	goto bu
L:
	if aX != 0 {
		bA = aX
		H = ah
		V = ao
		goto h
	}
	bm = 64
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(bm) < uint64(base.I64_extend_i32_u(A)) {
		bm = bm << 1
		goto bv
	}
	eq = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = eq
	ap = bm
	goto M
N:
	cn = er
	goto O
P:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(j == 2) != 0 {
		goto bw
	}
	aY = ax
bx:
	ev = m.G1
	if aY != 0 {
		goto by
	}
	co = 1
bz:
	if co == 0 {
		cq = aY
		cr = ah
		goto V
	}
	aZ = aY
	goto Q
bw:
	m.StepsLeft = b - 1
	et = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		l = k
		n = ax
		o = ah
		p = J
		q = A
		r = i
		s = D
		t = E
		u = d
		v = F
		x = e
		y = f
		z = ap
		w = 2
		goto a
	}
	aY = et
	goto bx
by:
	co = ev
	goto bz
R:
	m.StepsLeft = b - 1
	ex = Fn1669(m, ap)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		l = k
		n = aZ
		o = ah
		p = J
		q = A
		r = i
		s = D
		t = E
		u = d
		v = F
		x = e
		y = f
		z = ap
		w = 3
		goto a
	}
	a0 = ex
	goto S
T:
	cp = ez
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 7
	cs = 0
	goto X
Y:
	eC = *(*int32)(unsafe.Add(a, uint32(k)+44))
	a1 = eC
	goto Z
aa:
	if a1 != 0 {
		cy = a1
		bD = J
		bE = i
		bZ = V
		goto aE
	}
	eE = *(*int32)(unsafe.Add(a, _consts[13]))
	ay = eE
	goto ab
ac:
	ct = eF
	goto ad
ae:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(j == 4) != 0 {
		goto bA
	}
	a2 = ay
bB:
	eJ = m.G1
	if a2 != 0 {
		goto bC
	}
	cu = 1
bD:
	if cu == 0 {
		a9 = a2
		ba = J
		bb = i
		bp = V
		goto d
	}
	cv = a2
	goto af
bA:
	m.StepsLeft = b - 1
	eH = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		l = k
		n = ay
		o = H
		p = J
		q = A
		r = i
		s = D
		t = E
		u = d
		v = F
		x = e
		y = f
		z = V
		w = 4
		goto a
	}
	a2 = eH
	goto bB
bC:
	cu = eJ
	goto bD
ag:
	eL = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = base.B2i32(eL == 0)
	goto ah
ai:
	if a3 != 0 {
		cw = a3
		a5 = J
		a6 = i
		bo = V
		goto av
	}
	eN = *(*int32)(unsafe.Add(a, _consts[14]))
	a4 = eN
	goto aj
ak:
	m.StepsLeft = b - 1
	eP = m.T0[a4].(func(*base.Module, int32) int32)(m, 136)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		l = k
		n = a4
		o = H
		p = J
		q = A
		r = i
		s = D
		t = E
		u = d
		v = F
		x = e
		y = f
		z = V
		w = 5
		goto a
	}
	ai = eP
	goto al
am:
	eS = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(eS) <= 135 {
		goto bE
	}
bF:
	dk = *(*int64)(unsafe.Add(a, _consts[16]))
	if dk <= 0 {
		bn = V
		goto e
	}
	aq = base.I64_extend_i32_s(ai)
	dl = int64(*(*uint32)(unsafe.Add(a, _consts[10])))
	if dk-aq <= dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	bn = aq
e:
	eT = *(*int32)(unsafe.Add(a, _consts[18]))
	az = eT
	ac = bn
	goto an
bE:
	*(*int32)(unsafe.Add(a, _consts[15])) = 136
	goto bF
bG:
	*(*int32)(unsafe.Add(a, _consts[17])) = 1
	dm = *(*int64)(unsafe.Add(a, _consts[19]))
	if dm == 0 {
		bn = aq
		goto e
	}
	if dl < dm-aq {
		bn = aq
		goto e
	}
	a9 = ai
	ba = J
	bb = i
	bp = aq
	goto d
ao:
	m.StepsLeft = b - 1
	eV = m.T0[az].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		l = k
		n = ai
		o = H
		p = az
		q = A
		r = i
		s = D
		t = E
		u = d
		v = F
		x = e
		y = f
		z = ac
		w = 6
		goto a
	}
	X = eV
	goto ap
aq:
	if X == 0 {
		a9 = X
		ba = az
		bb = i
		bp = ac
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = eY
	goto ar
as:
	m.StepsLeft = b - 1
	e0 = m.T0[aj].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		l = k
		n = X
		o = H
		p = aj
		q = A
		r = i
		s = D
		t = E
		u = d
		v = F
		x = e
		y = f
		z = ac
		w = 7
		goto a
	}
	bB = e0
	goto at
au:
	e3 = 18699368
	e4 = *(*int32)(unsafe.Add(a, _consts[10]))
	bC = bB + e4
	*(*int32)(unsafe.Add(a, _consts[10])) = bC
	e5 = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(e5) < uint32(bC) {
		goto bH
	}
bI:
	e6 = 18699404
	e7 = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = e7 + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = aA
	e8 = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(aA) <= uint32(e8) {
		B = k
		Z = X
		G = H
		O = aj
		K = A
		P = aA
		I = D
		Q = E
		L = F
		T = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aA
	B = k
	Z = X
	G = H
	O = aj
	K = A
	P = aA
	I = D
	Q = E
	L = F
	T = ac
	goto c
bH:
	*(*int32)(unsafe.Add(a, _consts[20])) = bC
	goto bI
aw:
	fa = *(*int32)(unsafe.Add(a, _consts[18]))
	a7 = fa
	goto ax
ay:
	m.StepsLeft = b - 1
	fc = m.T0[a7].(func(*base.Module, int32) int32)(m, 136)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		l = k
		n = a7
		o = H
		p = a5
		q = A
		r = a6
		s = D
		t = E
		u = d
		v = F
		x = e
		y = f
		z = bo
		w = 8
		goto a
	}
	a8 = fc
	goto az
aA:
	cx = fe
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 7
	goto aD
aF:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	ak = k
	al = cz
	aa = H
	aD = bD
	am = A
	aE = bE
	aF = D
	an = E
	aG = F
	aR = bZ
	goto j
aH:
	fi = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bS = fj
	bT = af
	bU = aB
	bV = c
	goto k
aI:
	base.MemoryFill(m, Z, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	fl = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if fl != 0 {
		ak = B
		al = Z
		aa = G
		aD = O
		am = K
		aE = P
		aF = I
		an = Q
		aG = L
		aR = T
		goto j
	}
	fm = 48
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(fm)
	cI = 0
	cJ = base.B2i32(I == cI)
	if cJ == cI {
		goto bJ
	}
	cL = cJ
bK:
	bF = cL
	goto aJ
bJ:
	cK = G + 1
	base.MemoryCopy(m, cK, L, I)
	cL = cK
	goto bK
aK:
	cM = 1
	m.StepsLeft = b - 1
	Fn2930(m, B, 0, G, K, cM, 1309, c)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cM {
		l = B
		n = bF
		o = G
		p = O
		q = K
		r = P
		s = I
		t = Q
		u = d
		v = L
		x = e
		y = f
		z = T
		w = 9
		goto a
	}
	goto aL
aM:
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = fq
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2931(m, B, bc)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		l = B
		n = bc
		o = G
		p = O
		q = K
		r = P
		s = I
		t = Q
		u = d
		v = L
		x = e
		y = f
		z = T
		w = 10
		goto a
	}
	goto aP
aQ:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	fu = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if fu == 0 {
		cO = B
		bG = cN
		cP = G
		cQ = O
		cR = K
		cS = P
		cT = I
		bH = Q
		cU = L
		do = T
		goto aX
	}
	aC = cN
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2876(m, aC)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		l = B
		n = aC
		o = G
		p = O
		q = K
		r = P
		s = I
		t = Q
		u = d
		v = L
		x = e
		y = f
		z = T
		w = 11
		goto a
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2876(m, al)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		l = ak
		n = al
		o = aa
		p = aD
		q = am
		r = aE
		s = aF
		t = an
		u = d
		v = aG
		x = e
		y = f
		z = aR
		w = 12
		goto a
	}
	goto aV
aW:
	if aa != 0 {
		aH = ak
		bI = al
		ab = aa
		bd = aD
		aI = am
		be = aE
		bf = aF
		aJ = an
		bg = aG
		bq = aR
		goto i
	}
	bj = ak
	cY = U
	cZ = ae
	c0 = af
	c1 = aa
	c2 = am
	bL = c
	bM = an
	c3 = d
	dp = e
	dq = f
	goto bd
aY:
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = bG
	goto aZ
a0:
	fD = *(*int32)(unsafe.Add(a, _consts[8]))
	bh = base.B2i32(fD == 0)
	goto a1
a2:
	if bh != 0 {
		cX = bh
		goto a8
	}
	fF = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = fF
	goto a3
a4:
	m.StepsLeft = b - 1
	fH = m.T0[bi].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		l = aH
		n = bi
		o = ab
		p = bd
		q = aI
		r = be
		s = bf
		t = aJ
		u = d
		v = bg
		x = e
		y = f
		z = bq
		w = 13
		goto a
	}
	bJ = fH
	goto a5
a6:
	fK = 18699368
	fL = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = fL - bJ
	fM = 18699404
	fN = *(*int32)(unsafe.Add(a, _consts[11]))
	cV = fN - 1
	*(*int32)(unsafe.Add(a, _consts[11])) = cV
	cW = cV
	goto a7
a9:
	fP = *(*int32)(unsafe.Add(a, _consts[12]))
	bK = fP
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		l = aH
		n = bK
		o = ab
		p = bd
		q = aI
		r = be
		s = bf
		t = aJ
		u = d
		v = bg
		x = e
		y = f
		z = bq
		w = 14
		goto a
	}
	goto bc
be:
	bN = *(*int32)(unsafe.Add(a, uint32(bj)+44))
	*(*int32)(unsafe.Add(a, uint32(bj)+44)) = 0
	if bN != 0 {
		R = bN
		S = bL
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bM)+24))
	c4 = bN
	c5 = fT
	goto bf
bh:
	da = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if da <= 0 {
		df = bQ
		dg = aL
		goto bl
	}
	ds = base.I64_extend_i32_s(c7+c9) + dr<<32
	fV = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	bk = 0
	bl = da
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(uint32(bk+bl) >> 1)
	aN = fV + aM*24
	dt = *(*int64)(unsafe.Add(a, uint32(aN)))
	if dt < b0 {
		goto bM
	}
	if b0 < dt {
		goto bN
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if b1 < ds {
		goto bO
	}
	if b1 <= ds {
		goto l
	}
	aO = bk
	aP = aM
f:
	if aO < aP {
		bk = aO
		bl = aP
		goto bL
	}
	R = 0
	S = aL
	goto b
l:
	fW = *(*int32)(unsafe.Add(a, uint32(c8)+52))
	if fW == 0 {
		goto bP
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dc + f1
	dd = f0
	de = dc
	goto bi
bM:
	aO = aM + 1
	aP = bl
	goto f
bN:
	aO = bk
	aP = aM
	goto f
bO:
	if b1 < 0 {
		goto l
	}
	aO = aM + 1
	aP = bl
	goto f
bP:
	fX = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(aK+fX<<2+56)))
	fY = *(*int32)(unsafe.Add(a, uint32(bR)+156))
	db = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(bR)+152))
	*(*int32)(unsafe.Add(a, uint32(bO))) = fZ + db
	bS = fY - db
	bT = bP
	bU = bR
	bV = aL
	goto k
bj:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS
	goto bk
bm:
	dh = df
	goto bn
bo:
	m.G0 = S + 16
	m.StepsLeft = b
	return R
}
func Fn3117(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, cd, ce, cf, cg, ch, w, ci, cj, ck, cl, cm, cn, co, b, be int32
	var r, ad, n, bf, e, cp, cq, cr, cs, ct, cu, cv, f, cw, cx, bg int32
	var C, D, cy, ae, Q, af, cz, bh, aK, cA, bi, cB, cC, bj, cD, cE int32
	var bk, ag, x, cF, E, cG, ah, ai, bl, aL, cH, cI, y, aj, aM, cJ int32
	var cK, cL, t, cM, cN, cO, bm, ak, cP, cQ, cR, cS, bn, bo, al, z int32
	var am, cT, cU, cV, p, cW, cX, bp, cY, bq, aN, cZ, br, bs, bt, R int32
	var S, c, c0, bu, c1, bv, bw, bx, c2, by, aO, bz, c3, c4, bA, u int32
	var an, ao, c5, bB, c6, c7, aP, aQ, T, ap, c8, bC, c9, da, db, dc int32
	var dd, bD, aq, ar, de, U, as, df, bE, dg, dh, at, bF, di, V, W int32
	var bG, bH, aR, bI, dj, aS, bJ, bK, dk, dl, dm, bL, bM, dn, do, aT int32
	var aU, aV, au, X, F, G, dp, av, dq, dr, ds, dt, bN, bO, aW, du int32
	var aw, ax, dv, dw, dx, ay, az, o, bP, bQ, bR, dy, dz, bS, H, aA int32
	var q, dA, bT, aX, bU, dB, aY, bV, bW, dC, dD, bX, dE, dF, aZ, a0 int32
	var aB, I, dG, bY, dH, dI, dJ, dK, aC, dL, dM, dN, bZ, b0, b1, aD int32
	var b2, J, dO, b3, s, aE, dP, b4, aF, dQ, a1, dR, b5, A, dS, b6 int32
	var dT, b7, dU, aG, aH, a2, b8, b9, ca, dV, a3, a4, dW, dX, cb, aI int32
	var aJ, dY, K, a5, cc, a6, a7, a8, dZ, d0, L, N, O, P, d1, d2 int32
	var a9, ba, bb, bc, bd, d3, Y, Z, aa, ab, ac, d4, d5, d6, g, h int32
	var i, j, k, l, d7, d8, d9, ea, eb, ec, B, ed, ee, ef int32
	v = 0
	cd = m.G1
	if cd == 2 {
		goto l
	}
	b = l0
	be = v
	r = v
	ad = v
	n = v
	bf = v
	e = v
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	f = v
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	C = be
	D = bf
q:
	cy = m.G1
	if cy == 0 {
		goto r
	}
	Q = C
	af = ad
s:
	cz = m.G1
	if Q != 0 {
		goto t
	}
	bh = 1
u:
	aK = 0
	cA = m.G1
	if base.B2i32(cA == aK)|base.B2i32(f == aK) != 0 {
		goto v
	}
	bi = aK
w:
	if bi != 0 {
		goto x
	}
y:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	ag = Q
	x = af
C:
	cF = m.G1
	if cF == 0 {
		goto D
	}
	y = ag
	aj = r
	aM = x
E:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	t = aM
G:
	cM = m.G1
	if cM == 0 {
		goto H
	}
	ak = aj
I:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	al = y
	z = ak
	am = t
g:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	p = am
N:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	bs = al
	bt = z
P:
	R = bs
	S = bt
	c = p
c:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	u = R
	an = S
	ao = n
R:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	c7 = m.G1
	if c7 == 0 {
		goto U
	}
	T = an
	ap = ao
V:
	c8 = m.G1
	if T != 0 {
		goto W
	}
	bC = 1
X:
	if bC != 0 {
		goto Y
	}
Z:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	dd = m.G1
	if dd == 0 {
		goto ac
	}
	aq = T
	ar = ap
ad:
	de = m.G1
	if de == 0 {
		goto ae
	}
	au = u
	X = aq
	F = ar
	G = e
af:
	dp = m.G1
	if dp == 0 {
		goto ag
	}
	av = au
ah:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
aj:
	ds = m.G1
	if ds == 0 {
		goto ak
	}
	bN = X
al:
	bO = av
	aW = bN
am:
	du = m.G1
	if du == 0 {
		goto an
	}
	aw = bO
	ax = aW
ao:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
aq:
	dx = m.G1
	if dx == 0 {
		goto ar
	}
	o = aw
	bP = ax
	bQ = F
	bR = G
as:
	dy = m.G1
	if dy == 0 {
		goto at
	}
	H = bP
	aA = bQ
	q = bR
au:
	dA = m.G1
	if dA == 0 {
		goto av
	}
	aB = H
	I = aA
aw:
	dG = m.G1
	if aB != 0 {
		goto ax
	}
	bY = 1
ay:
	if bY != 0 {
		goto az
	}
aA:
	dJ = m.G1
	if dJ == 0 {
		goto aB
	}
	aC = aB
aC:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	dN = m.G1
	if dN == 0 {
		goto aF
	}
	s = aC
	aE = I
aG:
	dP = m.G1
	if dP == 0 {
		goto aH
	}
	a3 = s
	a4 = aE
aI:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 12) != 0 {
		goto aJ
	}
aK:
	cb = o
	aI = a3
	aJ = a4
aL:
	dY = m.G1
	if dY == 0 {
		goto aM
	}
	cc = cb
aN:
	a6 = cc
	a7 = aI
	a8 = aJ
aO:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 13) != 0 {
		goto aP
	}
aQ:
	L = a6
	N = a7
	O = a8
	P = q
b:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
aS:
	a9 = L
	ba = N
	bb = c
	bc = O
	bd = P
h:
	d3 = m.G1
	if d3 == 0 {
		goto aT
	}
	Y = a9
	Z = ba
	aa = bb
	ab = bc
	ac = bd
d:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 14) != 0 {
		goto aU
	}
aV:
	d6 = m.G1
	if d6 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+24))
	co = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b = ci
	be = cj
	r = ck
	ad = co
	n = cl
	bf = cm
	e = cn
	goto m
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = l
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = k
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = d
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	f = cv
	goto o
p:
	cx = m.G0
	bg = cx - 16
	m.G0 = bg
	C = base.B2i32(b == 0)
	D = bg
	goto q
r:
	if C != 0 {
		Y = C
		Z = r
		aa = ad
		ab = n
		ac = e
		goto d
	}
	if b&3 != 0 {
		Y = C
		Z = r
		aa = ad
		ab = n
		ac = e
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae&2048 != 0 {
		Y = C
		Z = r
		aa = ae
		ab = n
		ac = e
		goto d
	}
	Q = base.B2i32(ae&16415 != 16389)
	af = ae
	goto s
t:
	bh = cz
	goto u
v:
	bi = bh
	goto w
x:
	m.StepsLeft = d - 1
	Fn7564(m, b)
	a = m.M
	d = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = Q
		h = r
		i = af
		j = n
		k = e
		l = 0
		goto a
	}
	goto y
z:
	m.StepsLeft = d - 1
	Fn3058(m, b)
	a = m.M
	d = m.StepsLeft
	bj = 1
	cD = m.G1
	if cD == bj {
		g = Q
		h = r
		i = af
		j = n
		k = e
		l = bj
		goto a
	}
	goto A
B:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = bk & 8192
	x = bk
	goto C
D:
	if ag == 0 {
		goto aX
	}
	if x&4128768 == 0 {
		a9 = ag
		ba = r
		bb = x
		bc = n
		bd = e
		goto h
	}
	ah = int32(uint32(x)>>15) & 127
aY:
	ai = ah << 2
	bl = 12
	if uint32(bl) < uint32(ai) {
		goto aZ
	}
	aL = bl
a0:
	cH = base.B2i32(base.B2i32(uint32(aL+12) < 513) == 0)
	if base.B2i32(uint32(aL+12) < 513) == 0 {
		al = ah
		z = cH
		am = ai
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, _consts[22]))
	y = ah
	aj = cI
	aM = ai
	goto E
aX:
	E = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if E <= 1 {
		a9 = E
		ba = r
		bb = x
		bc = n
		bd = e
		goto h
	}
	cG = base.B2i32(uint32(E) <= 127)
	if uint32(E) <= 127 {
		ah = E
		goto aY
	}
	al = E
	z = cG
	am = x
	goto g
aZ:
	aL = ai
	goto a0
F:
	m.StepsLeft = d - 1
	cK = Fn3063(m, aj, y)
	a = m.M
	d = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = y
		h = aj
		i = aM
		j = n
		k = e
		l = 2
		goto a
	}
	t = cK
	goto G
H:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cN&32 != 0 {
		goto a1
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bm = cO
a2:
	ak = bm
	goto I
a1:
	bm = b + 12
	goto a2
J:
	m.StepsLeft = d - 1
	Fn3067(m, t, 0, y, ak, t)
	a = m.M
	d = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = y
		h = ak
		i = t
		j = n
		k = e
		l = 3
		goto a
	}
	goto K
L:
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = cS & -4161537
	bo = bn | y<<15
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	R = bo
	S = bn
	c = t
	goto c
M:
	m.StepsLeft = d - 1
	cU = Fn3083(m, b)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = al
		h = z
		i = am
		j = n
		k = e
		l = 4
		goto a
	}
	p = cU
	goto N
O:
	cX = base.B2i32(p == 0)
	if p == 0 {
		R = cX
		S = z
		c = p
		goto c
	}
	bp = p & 3
	if bp != 0 {
		R = bp
		S = z
		c = p
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bq = cY & 8
	if bq != 0 {
		R = bq
		S = z
		c = p
		goto c
	}
	aN = p + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	br = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = br
	bs = aN
	bt = br
	goto P
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if bu&8192 != 0 {
		goto a3
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bv = c1
a4:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bw
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	bx = 8
	c2 = m.G0
	by = 16
	aO = c2 - by
	m.G0 = aO
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bz
	c3 = *(*int32)(unsafe.Add(a, uint32(bz+bx)))
	m.StepsLeft = d - 1
	c4 = Fn8588(m, c3)
	a = m.M
	d = m.StepsLeft
	m.G0 = aO + by
	if c4 != bw {
		goto a5
	}
	bA = 1641
a6:
	u = bv
	an = bA
	ao = D + bx
	goto R
a3:
	bv = int32(uint32(bu)>>15) & 127
	goto a4
a5:
	bA = 1640
	goto a6
S:
	bB = 1
	m.StepsLeft = d - 1
	Fn3115(m, c, u, bB, an, ao)
	a = m.M
	d = m.StepsLeft
	c6 = m.G1
	if c6 == bB {
		g = u
		h = an
		i = c
		j = ao
		k = e
		l = 5
		goto a
	}
	goto T
U:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = aP & 2048
	if aQ != 0 {
		Y = u
		Z = aP
		aa = c
		ab = aQ
		ac = e
		goto d
	}
	T = base.B2i32(aP&16415 != 16389)
	ap = aQ
	goto V
W:
	bC = c8
	goto X
Y:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 6) != 0 {
		goto a7
	}
a8:
	goto Z
a7:
	m.StepsLeft = d - 1
	Fn7564(m, b)
	a = m.M
	d = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = u
		h = T
		i = c
		j = ap
		k = e
		l = 6
		goto a
	}
	goto a8
aa:
	m.StepsLeft = d - 1
	Fn3058(m, b)
	a = m.M
	d = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		g = u
		h = T
		i = c
		j = ap
		k = e
		l = 7
		goto a
	}
	goto ab
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bD
	ar = base.B2i32(bD&8192 == 0)
	goto ad
ae:
	if ar != 0 {
		o = u
		bP = aq
		bQ = ar
		bR = e
		goto as
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U&4096 != 0 {
		goto a9
	}
	V = U
	W = aq
ba:
	bG = int32(uint32(W)>>15) & 127
	bH = 0
	aR = base.B2i32(V&8192 == bH)
	if aR == bH {
		goto bb
	}
	if V&16777216 != 0 {
		goto bc
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aT = W
	aU = aR
	aV = do
i:
	au = base.B2i32(bG <= aV)
	X = aT
	F = bG
	G = aU
	goto af
a9:
	as = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if as == 0 {
		at = U
		goto e
	}
	if as&3 != 0 {
		at = U
		goto e
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if df&8 != 0 {
		at = U
		goto e
	}
	bE = as + 16
	dg = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dg - 1
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	at = dh
e:
	bF = at&-12289 | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	V = bF
	W = di
	goto ba
bb:
	if V&31 == 26 {
		goto bd
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aS = dj
be:
	bJ = 66584576
	bK = base.B2i32(aS&bJ == bJ)
	if bK == 0 {
		goto bf
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(dk+16))))
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = dl - 12
	bM = dm
bg:
	aT = bM
	aU = bK
	aV = int32(uint32(bL) >> 2)
	goto i
bd:
	if V&131072 != 0 {
		goto bh
	}
	bI = 1610612736
bi:
	aS = bI
	goto be
bh:
	bI = 1879048193
	goto bi
bf:
	bL = int32(uint32(aS)>>17) & 508
	bM = W
	goto bg
bc:
	dn = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aT = W
	aU = aR
	aV = dn
	goto i
ag:
	if au != 0 {
		bO = au
		aW = X
		goto am
	}
	av = int32(uint32(X)>>15) & 127
	goto ah
ai:
	m.StepsLeft = d - 1
	Fn3076(m, b, av)
	a = m.M
	d = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		g = av
		h = X
		i = c
		j = F
		k = G
		l = 8
		goto a
	}
	goto aj
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = dt
	goto al
an:
	aw = int32(uint32(aW)>>15) & 127
	ax = c + 12
	goto ao
ap:
	m.StepsLeft = d - 1
	Fn3067(m, b, 0, aw, ax, b)
	a = m.M
	d = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = aw
		h = ax
		i = c
		j = F
		k = G
		l = 9
		goto a
	}
	goto aq
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = int32(uint32(ay)>>15) & 127
		L = ay
		N = az
		O = F
		P = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az&-4161537 | ay&4161536
	L = ay
	N = az
	O = F
	P = G
	goto b
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	H = bS
	aA = bS & 8192
	q = base.B2i32(dz < 2)
	goto au
av:
	if q != 0 {
		s = H
		aE = aA
		goto aG
	}
	bT = 0
	aX = base.B2i32(aA == bT)
	if aX == bT {
		goto bj
	}
	if H&16777216 != 0 {
		goto bk
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aZ = aX
	a0 = dF
j:
	aB = base.B2i32(o <= a0)
	I = aZ
	goto aw
bj:
	if H&31 == 26 {
		goto bl
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aY = dB
bm:
	bV = 66584576
	bW = base.B2i32(aY&bV == bV)
	if bW == 0 {
		goto bn
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC+16))))
	bX = dD - 12
bo:
	aZ = bW
	a0 = int32(uint32(bX) >> 2)
	goto j
bl:
	if H&131072 != 0 {
		goto bp
	}
	bU = 1610612736
bq:
	aY = bU
	goto bm
bp:
	bU = 1879048193
	goto bq
bn:
	bX = int32(uint32(aY)>>17) & 508
	goto bo
bk:
	dE = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aZ = aX
	a0 = dE
	goto j
ax:
	bY = dG
	goto ay
az:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 10) != 0 {
		goto br
	}
bs:
	goto aA
br:
	m.StepsLeft = d - 1
	Fn3076(m, b, o)
	a = m.M
	d = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		g = o
		h = aB
		i = c
		j = I
		k = q
		l = 10
		goto a
	}
	goto bs
aB:
	dK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = dK
	goto aC
aD:
	m.StepsLeft = d - 1
	Fn3067(m, b, 0, o, aC, b)
	a = m.M
	d = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = o
		h = aC
		i = c
		j = I
		k = q
		l = 11
		goto a
	}
	goto aE
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bZ&8192 != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
bu:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = 0
	aD = base.B2i32(c&3 == b1) & base.B2i32(c != b1)
	if aD != 0 {
		goto bv
	}
	J = b0
bw:
	if J&8192 != 0 {
		goto bx
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b3 = dO
by:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = b3
	if aD^1|int32(uint32(J&2048)>>11) == 0 {
		a6 = J
		a7 = aD
		a8 = I
		goto aO
	}
	L = J
	N = aD
	O = I
	P = q
	goto b
bt:
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ&-4161537 | o<<15
	goto bu
bv:
	b2 = b0 & -16777217
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	J = b2
	goto bw
bx:
	b3 = int32(uint32(J)>>15) & 127
	goto by
aH:
	if aE == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -4169729
	a2 = aE
k:
	b8 = 20
	b9 = *(*int32)(unsafe.Add(a, uint32(c+b8)))
	ca = 12
	*(*int32)(unsafe.Add(a, uint32(b+ca))) = o
	*(*int32)(unsafe.Add(a, uint32(b+b8))) = b9
	dV = *(*int32)(unsafe.Add(a, uint32(c+ca)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = dV
	a3 = b9
	a4 = a2
	goto aI
bA:
	if s&4096 != 0 {
		goto bB
	}
	m.StepsLeft = d - 1
	Fn4615(m, aF)
	a = m.M
	d = m.StepsLeft
	a2 = aF
	goto k
bz:
	b4 = 20
	aF = *(*int32)(unsafe.Add(a, uint32(b+b4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(c+b4)))
	if aF != dQ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -12289
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&8192 != 0 {
		goto bC
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b5 = dR
bD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b5
	cb = a1
	aI = s
	aJ = aF
	goto aL
bC:
	b5 = int32(uint32(a1)>>15) & 127
	goto bD
bB:
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if A == 0 {
		aG = s
		aH = A
		goto f
	}
	if A&3 != 0 {
		aG = s
		aH = A
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if dS&8 != 0 {
		aG = s
		aH = A
		goto f
	}
	b6 = A + 16
	dT = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = dT - 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	dU = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = dU
	aH = b7
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = aG & -4097
	a2 = aH
	goto k
aJ:
	m.StepsLeft = d - 1
	Fn4544(m, b)
	a = m.M
	d = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		g = o
		h = a3
		i = c
		j = a4
		k = q
		l = 12
		goto a
	}
	goto aK
aM:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = 0
	if base.B2i32(c&3 == a5)&base.B2i32(c != a5) == a5 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K&-4169729 | 8192
	if K&2048 != 0 {
		L = K
		N = aI
		O = aJ
		P = q
		goto b
	}
	cc = K
	goto aN
bE:
	*(*int32)(unsafe.Add(a, uint32(c))) = K & -4161537
	L = K
	N = aI
	O = aJ
	P = q
	goto b
aP:
	m.StepsLeft = d - 1
	Fn8431(m, c)
	a = m.M
	d = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		g = a6
		h = a7
		i = c
		j = a8
		k = q
		l = 13
		goto a
	}
	goto aQ
aR:
	d2 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = d2
	goto aS
aT:
	m.G0 = D + 16
	m.StepsLeft = d
	return b
aU:
	m.StepsLeft = d - 1
	Fn4103(m, b)
	a = m.M
	d = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = Y
		h = Z
		i = aa
		j = ab
		k = ac
		l = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f0, f1, f2, f3, f4, B, f5, f6, f7, f8, f9, ga, gb, t, cn int32
	var co, cp, cq, cr, e, gc, gd, ge, gf, gg, gh, gi, c, gj, d, aQ int32
	var cs, y, w, gk, d5, bm, bn, ar, bo, bp, gl, gm, d6, d7, gn, gp int32
	var d8, aR, ct, cu, C, ah, d9, cv, gq, J, ea, eb, D, K, L, N int32
	var cw, gr, bq, cx, cy, cz, cA, cB, gs, ec, ed, gt, gu, E, ai, aj int32
	var br, as, aS, gv, at, gw, ee, bs, f, gx, cC, F, gy, ef, eg, gz int32
	var bt, bu, gA, bv, gB, gC, au, gD, eh, gE, cD, ei, ej, ek, av, bw int32
	var aw, gF, gG, gH, x, gI, cE, gJ, gK, el, em, en, cF, gL, eo, gM int32
	var gN, cG, gO, ax, gP, ep, gQ, gR, gS, gT, gU, cH, gV, gW, u, eq int32
	var gX, gY, gZ, g0, g1, g2, g3, ay, g4, cI, g5, g6, er, es, cJ, g7 int32
	var et, g8, g9, eu, ha, hb, az, hc, hd, ev, he, hf, hg, hh, hi, hj int32
	var hk, hl, hm, ew, hn, ho, ex, hp, aT, aU, hq, hr, hs, ht, hu, hv int32
	var cK, hw, hx, hy, hz, hA, hB, bx, hC, hD, hE, hF, hG, by, hH, hI int32
	var hJ, ey, ez, eA, hK, hL, hM, hN, hO, hP, hQ, cL, hR, hS, cM, eB int32
	var hT, bz, bA, cN, hU, eC, hV, hW, O, hX, cO, hY, hZ, h0, eD, h1 int32
	var h2, eE, eF, eG, h3, h4, h5, h6, h7, h8, bB, h9, ia, ib, eH, ic int32
	var cP, id, v, aV, cQ, aA, aB, ie, eI, ig, ih, ak, ii, eJ, eK, eL int32
	var eM, eN, bC, aW, al, P, ij, ik, bD, eO, il, im, in, aX, io, cR int32
	var cS, ip, eP, eQ, eR, am, iq, eS, cT, bE, ir, is, it, z, iu, cU int32
	var eT, iv, iw, aC, cV, ix, cW, Q, eU, iy, cX, iz, cY, eV, bF, cZ int32
	var c0, iA, iB, R, S, G, T, iC, c1, c2, iD, iE, iF, c3, iG, bG int32
	var bH, c4, c5, c6, c7, c8, iH, eW, iI, iJ, iK, iL, iM, bI, iN, iO int32
	var iP, iQ, c9, da, db, eX, iR, iS, iT, iU, iV, iW, iX, dc, iY, iZ int32
	var aD, bJ, bK, an, i0, eY, i1, i2, i3, i4, dd, i5, de, i6, i7, eZ int32
	var i8, e0, e1, i9, ja, jb, jc, jd, je, bL, jf, jg, jh, e2, ji, df int32
	var jj, bM, bN, aY, bO, bP, bQ, bR, jk, e3, e4, e5, e6, e7, e8, e9 int32
	var jl, fa, dg, fb, fc, fd, fe, ff, fg, jm, bS, aZ, a0, a1, a2, a3 int32
	var a4, a5, jn, jo, bT, jp, jq, jr, bU, dh, bV, di, dj, dk, dl, dm int32
	var js, jt, fh, U, bW, a6, bX, bY, bZ, b0, b1, ju, fi, jv, jw, b2 int32
	var fj, dn, fk, jx, fl, fm, a7, aE, aF, aG, aH, aI, aJ, aK, jy, jz int32
	var jA, jB, a8, fn, jC, a9, jD, jE, jF, jG, jH, ba, jI, jJ, jK, jL int32
	var jM, bb, aL, fo, fp, do, jN, jO, jP, jQ, jR, jS, jT, b3, jU, jV int32
	var fq, jW, jX, dp, V, jY, b4, jZ, fr, j0, j1, b5, j2, j3, b6, j4 int32
	var j5, fs, j6, dq, j7, j8, j9, dr, ds, dt, ka, ft, kb, kc, kd, du int32
	var dv, dw, dx, dy, ke, kf, kg, kh, ki, kj, bc, kk, kl, km, kn, ko int32
	var fu, fv, dz, kp, kq, kr, ks, dA, kt, W, X, Y, Z, aa, ab, ac int32
	var ad, ku, kv, kw, kx, bd, fw, ky, be, kz, kA, kB, kC, kD, bf, kE int32
	var kF, kG, kH, kI, bg, aM, fx, fy, dB, kJ, kK, kL, kM, kN, kO, kP int32
	var b7, kQ, kR, fz, kS, kT, dC, ae, kU, b8, kV, fA, kW, kX, b9, kY int32
	var kZ, ca, k0, k1, fB, k2, dD, k3, k4, k5, dE, dF, dG, k6, fC, k7 int32
	var k8, k9, dH, dI, dJ, dK, dL, la, lb, lc, ld, le, lf, bh, lg, lh int32
	var li, lj, lk, fD, fE, dM, ll, lm, cb, ln, lo, lp, lq, lr, cc, ls int32
	var lt, lu, fF, fG, fH, lv, lw, lx, ly, lz, lA, lB, dN, lC, lD, dO int32
	var fI, lE, cd, ce, dP, lF, fJ, lG, lH, af, lI, dQ, lJ, lK, lL, fK int32
	var lM, lN, fL, fM, fN, lO, lP, lQ, lR, lS, lT, cf, lU, lV, lW, fO int32
	var lX, fP, lY, g, h, i, j, k, l, n, o, lZ, l2, l3, l4, l5 int32
	var l6, H, l7, l8, l9 int32
	var fQ, ma, mb, s, p, bi, mc, ao, md, me, dR, dS, mf, dT, dU, fR float64
	var mg, bj, aN, dV, cg, mh, dW, A, dX, ch, ci, fS, fT, fU, fV, bk float64
	var bl, dY, dZ, cj, ck, cl, ag, mi, aO, fW, fX, d0, mj, cm, ap, I float64
	var mk, aP, fY, fZ, d1, ml, d2, mm, d3, q, r float64
	var d4 int64
	_, _ = kb, k7
	aq = 0
	fQ = float64(0)
	f0 = m.G1
	if f0 == 2 {
		goto y
	}
	t = l0
	cn = l1
	co = aq
	cp = aq
	cq = aq
	cr = aq
	e = aq
	s = fQ
	p = fQ
z:
	gc = m.G1
	if gc == 2 {
		goto A
	}
	c = aq
B:
	gj = m.G1
	if gj == 0 {
		goto C
	}
	bq = t
	cx = cn
	cy = co
	cz = cp
	cA = cq
	cB = cr
D:
	gs = m.G1
	ec = 0
	if base.B2i32(gs == ec)|base.B2i32(c == ec) != 0 {
		goto E
	}
F:
	gu = m.G1
	if gu == 0 {
		goto G
	}
	E = bq
	ai = cx
	aj = cy
	br = cz
	as = cA
	aS = cB
i:
	gv = m.G1
	if gv != 0 {
		goto H
	}
	at = base.B2i32(ai&1 == 0)
I:
	gw = m.G1
	if gw == 0 {
		goto J
	}
	bs = ai
	f = aS
K:
	gx = m.G1
	if gx == 0 {
		goto L
	}
	cC = bs
	F = as
M:
	gy = m.G1
	if gy == 0 {
		goto N
	}
	bt = cC
	bu = at
O:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(c == 1) != 0 {
		goto P
	}
	au = aj
Q:
	gD = m.G1
	if gD == 0 {
		goto R
	}
	ej = bt
	ek = bu
S:
	av = ej
	bw = au
	aw = ek
T:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(c == 2) != 0 {
		goto U
	}
	x = bw
V:
	gI = m.G1
	if gI != 0 {
		goto W
	}
	cE = x & 1
X:
	gJ = m.G1
	if cE|gJ == 0 {
		goto Y
	}
	cF = cE
Z:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 3) != 0 {
		goto aa
	}
	cG = cF
ab:
	gO = m.G1
	if gO == 0 {
		goto ac
	}
	ax = cG
j:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	dV = s
ae:
	hA = m.G1
	if hA != 0 {
		goto af
	}
	cg = base.F64_div(float64(1), dV)
ag:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(c == 5) != 0 {
		goto ah
	}
	cP = ax
ai:
	id = m.G1
	if id == 0 {
		goto aj
	}
	v = cP
	aV = av
	cQ = x
	aA = aw
	aB = F
	A = cg
ak:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	ak = cQ
am:
	ii = m.G1
	if ii == 0 {
		goto an
	}
	eK = aV
	eL = aA
	eM = e
ao:
	eN = eK
	bC = ak
	aW = eL
	al = aB
	P = eM
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = m.G1
	ik = m.G1
	if ik != 0 {
		goto aq
	}
	bD = base.B2i32(aW == 0)
ar:
	if bD != 0 {
		goto as
	}
	eO = 1
at:
	if eO != 0 {
		goto au
	}
	cS = bC
av:
	ip = m.G1
	if ip == 0 {
		goto aw
	}
	eR = bD
	am = cS
ax:
	iq = m.G1
	if iq == 0 {
		goto ay
	}
	cT = eR
	bE = aW
az:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(c == 8) != 0 {
		goto aA
	}
	z = bE
aB:
	iu = m.G1
	if iu == 0 {
		goto aC
	}
	bF = cT
	cZ = am
	c0 = al
aD:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(c == 9) != 0 {
		goto aE
	}
aF:
	R = bF
	S = cZ
	G = z
	T = c0
d:
	iC = m.G1
	if iC == 0 {
		goto aG
	}
	c2 = P
aH:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(c == 10) != 0 {
		goto aI
	}
	c3 = v
aJ:
	iG = m.G1
	if iG == 0 {
		goto aK
	}
	bG = c3
	bH = R
	c4 = S
	c5 = G
	c6 = T
	c7 = f
	c8 = c2
	dX = A
aL:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(c == 11) != 0 {
		goto aM
	}
	df = bG
aN:
	jj = m.G1
	if jj == 0 {
		goto aO
	}
	bM = df
	bN = bH
	aY = c4
	bO = c5
	bP = c6
	bQ = c7
	bR = c8
	ch = dX
	ci = p
aP:
	jk = m.G1
	if jk == 0 {
		goto aQ
	}
	e3 = bM
	e4 = bN
	e5 = aY
	e6 = bO
	e7 = bP
	e8 = bQ
	e9 = bR
	fS = ch
	fT = ci
aR:
	jl = m.G1
	if jl != 0 {
		goto aS
	}
	fa = 3
aT:
	dg = fa
	fb = e4
	fc = e5
	fd = e6
	fe = e7
	ff = e8
	fg = e9
	fU = fS
	fV = fT
aU:
	jm = m.G1
	if jm == 0 {
		goto aV
	}
	bS = dg
	aZ = fb
	a0 = fc
	a1 = fd
	a2 = c
	a3 = fe
	a4 = ff
	a5 = fg
	bk = fU
	bl = fV
k:
	jn = m.G1
	if jn == 0 {
		goto aW
	}
	bT = bS
aX:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(a2 == 12) != 0 {
		goto aY
	}
aZ:
	jr = m.G1
	if jr == 0 {
		goto a0
	}
	bU = bT
	dh = aZ
	bV = a0
	di = a1
	dj = a2
	dk = a3
	dl = a4
	dm = a5
	dY = bk
	dZ = bl
a1:
	js = m.G1
	if js == 0 {
		goto a2
	}
	fh = bV
a3:
	U = bU
	bW = dh
	a6 = fh
	bX = di
	bY = dj
	bZ = dk
	b0 = dl
	b1 = dm
	cj = dY
	ck = dZ
a4:
	ju = m.G1
	if ju == 0 {
		goto a5
	}
a6:
	a7 = U
	aE = bW
	aF = a6
	aG = bX
	aH = bY
	aI = bZ
	aJ = b0
	aK = b1
	cl = cj
	ag = ck
n:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(aH == 13) != 0 {
		goto a7
	}
	aO = cl
a8:
	jA = m.G1
	jB = m.G1
	if jB != 0 {
		goto a9
	}
	a8 = base.F64_ne(base.F64_abs(aO), math.Float64frombits(uint64(0x7ff0000000000000)))
ba:
	if a8 != 0 {
		goto bb
	}
	fn = 1
bc:
	if fn != 0 {
		goto bd
	}
	dz = a8
	d0 = aO
be:
	kp = m.G1
	if kp == 0 {
		goto bf
	}
	cm = d0
bg:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(aH == 15) != 0 {
		goto bh
	}
	dA = dz
bi:
	kt = m.G1
	if kt == 0 {
		goto bj
	}
	W = dA
	X = aE
	Y = aF
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
	ap = cm
	I = ag
e:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(aa == 16) != 0 {
		goto bk
	}
	aP = ap
bl:
	kw = m.G1
	kx = m.G1
	if kx != 0 {
		goto bm
	}
	bd = base.F64_ne(base.F64_abs(aP), math.Float64frombits(uint64(0x7ff0000000000000)))
bn:
	if bd != 0 {
		goto bo
	}
	fw = 1
bp:
	if fw != 0 {
		goto bq
	}
	dM = bd
	d1 = aP
br:
	ll = m.G1
	if ll == 0 {
		goto bs
	}
	d2 = d1
bt:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(aa == 18) != 0 {
		goto bu
	}
	fP = dM
bv:
	lY = m.G1
	if lY == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 44
	f4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(B)))
	f6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ma = *(*float64)(unsafe.Add(a, uint32(B)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ga = *(*int32)(unsafe.Add(a, uint32(B)+32))
	mb = *(*float64)(unsafe.Add(a, uint32(B)+36))
	gb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = f5
	cn = gb
	co = f6
	cp = f7
	cq = f8
	cr = f9
	e = ga
	s = ma
	p = mb
	goto z
a:
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	*(*float64)(unsafe.Add(a, uint32(H)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(H)+36)) = r
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 44
	m.StepsLeft = b
	return 0
A:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	c = gi
	goto B
C:
	d = cn
	aQ = co
	cs = cp
	y = cq
	w = cr
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d - 1 {
	case 0:
		e3 = t
		e4 = d
		e5 = aQ
		e6 = cs
		e7 = y
		e8 = w
		e9 = e
		fS = s
		fT = p
		goto aR
	default:
	case 2:
		dg = t
		fb = d
		fc = aQ
		fd = cs
		fe = y
		ff = w
		fg = e
		fU = s
		fV = p
		goto aU
	}
	gk = base.B2i32(d == 0)
	if d == 0 {
		E = t
		ai = d
		aj = aQ
		br = gk
		as = y
		aS = w
		goto i
	}
	d5 = d & 3
	if d5 != 0 {
		E = t
		ai = d
		aj = aQ
		br = d5
		as = y
		aS = w
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = bm & 31
	if bn != 10 {
		goto by
	}
	if bm&16384 != 0 {
		goto bz
	}
	d7 = d + 12
	gn = *(*int32)(unsafe.Add(a, uint32(d7)))
	gp = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d8 = d7
	aR = gn
	ct = gp
bA:
	if aR == 0 {
		goto bB
	}
	cu = ct + aR<<2 - 4
	C = aR
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ah != 0 {
		goto bD
	}
	d9 = cu - 4
	cv = C - 1
	if cv != 0 {
		cu = d9
		C = cv
		goto bC
	}
	D = 1
	K = d9
	L = cv
	N = ah
b:
	cw = D & 1
	if cw != 0 {
		d = D
		aQ = K
		cs = cw
		y = L
		w = N
		goto bx
	}
	gr = *(*int32)(unsafe.Add(a, _consts[5]))
	bq = gr
	cx = D
	cy = K
	cz = cw
	cA = L
	cB = N
	goto D
by:
	ar = base.B2i32(bn != 4)
	if bn != 4 {
		E = t
		ai = d
		aj = bn
		br = ar
		as = y
		aS = w
		goto i
	}
	bi = *(*float64)(unsafe.Add(a, uint32(d+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if bo&8192 != 0 {
		W = t
		X = d
		Y = bo
		Z = ar
		aa = c
		ab = y
		ac = w
		ad = e
		ap = s
		I = bi
		goto e
	}
	if bo&16384 != 0 {
		bM = t
		bN = d
		aY = bo
		bO = ar
		bP = y
		bQ = w
		bR = e
		ch = s
		ci = bi
		goto aP
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bp == 0 {
		W = t
		X = d
		Y = bp
		Z = ar
		aa = c
		ab = y
		ac = w
		ad = e
		ap = s
		I = bi
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(t+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if gm == 0 {
		U = t
		bW = d
		a6 = bp
		bX = ar
		bY = c
		bZ = y
		b0 = w
		b1 = e
		cj = s
		ck = bi
		goto a4
	}
	a7 = t
	aE = d
	aF = bp
	aG = ar
	aH = c
	aI = y
	aJ = w
	aK = e
	cl = s
	ag = bi
	goto n
bz:
	d6 = int32(uint32(bm) >> 15)
	d8 = d6
	aR = d6 & 511
	ct = d + 12
	goto bA
bB:
	D = 1
	K = d8
	L = aR
	N = w
	goto b
bD:
	gq = base.B2i32(C != 1)
	if C != 1 {
		D = d
		K = gq
		L = C
		N = ah
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(ct)))
	if bm&8192 != 0 {
		goto bE
	}
	if 1073741824 < uint32(J) {
		D = d
		K = J
		L = C
		N = ah
		goto b
	}
	eb = 1
	D = eb - J<<(uint(eb)%32)
	K = J
	L = C
	N = ah
	goto b
bE:
	if 1073741823 < uint32(J) {
		D = d
		K = J
		L = C
		N = ah
		goto b
	}
	ea = 1
	D = J<<(uint(ea)%32) | ea
	K = J
	L = C
	N = ah
	goto b
E:
	ed = 0
	m.StepsLeft = b - 1
	Fn3993(m, bq, 16883319, ed)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		g = bq
		h = cx
		i = cy
		j = cz
		k = cA
		l = cB
		n = e
		q = s
		r = p
		o = ed
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	at = br
	goto I
J:
	if at != 0 {
		bG = E
		bH = ai
		c4 = aj
		c5 = at
		c6 = as
		c7 = aS
		c8 = e
		dX = s
		goto aL
	}
	ee = ai >> 1
	bs = base.B2i32(0 <= ee)
	f = ee
	goto K
L:
	if bs != 0 {
		v = E
		aV = bs
		cQ = aj
		aA = at
		aB = as
		A = s
		goto ak
	}
	cC = base.B2i32(uint32(f) < 3221225473)
	F = 0 - f
	goto M
N:
	if cC != 0 {
		gz = *(*int32)(unsafe.Add(a, _consts[24]))
		bt = 1
		bu = gz
		goto O
	}
	ef = 1
	eg = F << (uint(ef) % 32)
	av = eg
	bw = eg | ef
	aw = at
	goto T
P:
	bv = 1
	m.StepsLeft = b - 1
	gB = Fn3252(m, bu, bv, bv)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == bv {
		g = E
		h = bt
		i = aj
		j = bu
		k = F
		l = f
		n = e
		q = s
		r = p
		o = bv
		goto a
	}
	au = gB
	goto Q
R:
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	if eh&16384 != 0 {
		goto bF
	}
	gE = *(*int32)(unsafe.Add(a, uint32(au+16)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = F
	cD = bt
bG:
	ei = au + 12
	*(*int32)(unsafe.Add(a, uint32(ei))) = cD
	ej = cD
	ek = ei
	goto S
bF:
	*(*int32)(unsafe.Add(a, uint32(au))) = eh&-16744449 | 32768
	cD = 1073741824
	goto bG
U:
	m.StepsLeft = b - 1
	gG = Fn3329(m, E, bw)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = E
		h = av
		i = bw
		j = aw
		k = F
		l = f
		n = e
		q = s
		r = p
		o = 2
		goto a
	}
	x = gG
	goto V
W:
	cE = E
	goto X
Y:
	gK = base.B2i32(x == 0)
	if x == 0 {
		ax = gK
		goto j
	}
	el = x & 2
	if el != 0 {
		ax = el
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	en = base.B2i32(em&31 != 10)
	if em&31 != 10 {
		ax = en
		goto j
	}
	cF = en
	goto Z
aa:
	eo = 3
	m.StepsLeft = b - 1
	gM = Fn6902(m, eo, x)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		g = cF
		h = av
		i = x
		j = aw
		k = F
		l = f
		n = e
		q = s
		r = p
		o = eo
		goto a
	}
	cG = gM
	goto ab
ac:
	m.StepsLeft = b
	return cG
ad:
	ep = 0
	gQ = m.G1
	if gQ == 2 {
		goto bH
	}
	u = x
	eq = ep
	ao = float64(0)
bI:
	gX = m.G1
	if gX == 2 {
		goto bJ
	}
	ay = ep
bK:
	g4 = m.G1
	if g4 != 0 {
		goto bL
	}
	cI = base.B2i32(u == 0)
bM:
	g5 = m.G1
	if g5 == 0 {
		goto bN
	}
	cJ = cI
bO:
	g7 = m.G1
	et = 0
	if base.B2i32(g7 == et)|base.B2i32(ay == et) != 0 {
		goto bP
	}
bQ:
	g9 = m.G1
	if g9 == 0 {
		goto bR
	}
	eu = cJ
bS:
	ha = m.G1
	if ha == 0 {
		goto bT
	}
	az = eu
bU:
	hc = m.G1
	if hc == 0 {
		goto bV
	}
bW:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(ay == 1) != 0 {
		goto bX
	}
	dR = ao
bY:
	hf = m.G1
	if hf == 0 {
		goto bZ
	}
	dS = dR
b0:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(ay == 2) != 0 {
		goto b1
	}
	dT = dS
b2:
	hi = m.G1
	if hi == 0 {
		goto b3
	}
	dU = dT
b4:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(ay == 3) != 0 {
		goto b5
	}
b6:
	hl = m.G1
	if hl == 0 {
		goto b7
	}
	fR = dU
b8:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(ay == 4) != 0 {
		goto b9
	}
	ex = u
ca:
	hp = m.G1
	if hp == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hz = m.G1
	if hz == 1 {
		g = ax
		h = av
		i = x
		j = aw
		k = F
		l = f
		n = e
		q = s
		r = p
		o = 4
		goto a
	}
	dV = aN
	goto ae
bH:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 16
	gU = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(cH)))
	gW = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	mc = *(*float64)(unsafe.Add(a, uint32(cH)+8))
	u = gV
	eq = gW
	ao = mc
	goto bI
f:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = aU
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = u
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = aT
	*(*float64)(unsafe.Add(a, uint32(cK)+8)) = bj
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	aN = float64(0)
	goto c
bJ:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	ay = g3
	goto bK
bL:
	cI = eq
	goto bM
bN:
	if cI == 0 {
		goto cc
	}
cd:
	er = 0
	es = base.B2i32(u&1 == er)
	if es == er {
		goto ce
	}
	cJ = es
	goto bO
cc:
	g6 = base.B2i32(u&3 == 0)
	if u&3 == 0 {
		eu = g6
		goto bS
	}
	goto cd
ce:
	aN = base.F64_convert_i32_s(u >> 1)
	goto c
bP:
	m.StepsLeft = b - 1
	Fn4036(m, u, 16798879)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		aT = cJ
		bj = ao
		aU = 0
		goto f
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	hb = *(*int32)(unsafe.Add(a, uint32(u)))
	az = hb&31 - 4
	goto bU
bV:
	switch az {
	case 0:
		goto cf
	case 1:
		dU = ao
		goto b4
	default:
		fR = ao
		goto b8
	case 6:
	case 11:
		dS = ao
		goto b0
	}
	goto bW
cf:
	md = *(*float64)(unsafe.Add(a, uint32(u+12)))
	aN = md
	goto c
bX:
	m.StepsLeft = b - 1
	me = Fn3300(m, u)
	a = m.M
	b = m.StepsLeft
	ev = 1
	he = m.G1
	if he == ev {
		aT = az
		bj = ao
		aU = ev
		goto f
	}
	dR = me
	goto bY
bZ:
	aN = dR
	goto c
b1:
	m.StepsLeft = b - 1
	mf = Fn6115(m, u)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aT = az
		bj = dS
		aU = 2
		goto f
	}
	dT = mf
	goto b2
b3:
	aN = dT
	goto c
b5:
	m.StepsLeft = b - 1
	Fn4036(m, u, 16798879)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		aT = az
		bj = dU
		aU = 3
		goto f
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	ew = 4
	m.StepsLeft = b - 1
	hn = Fn6094(m, u, ew, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		aT = az
		bj = fR
		aU = ew
		goto f
	}
	ex = hn
	goto ca
cb:
	mg = *(*float64)(unsafe.Add(a, uint32(ex+12)))
	aN = mg
	goto c
af:
	cg = dV
	goto ag
ah:
	bx = 0
	hC = m.G1
	if hC == 2 {
		goto cg
	}
	dW = cg
	ey = bx
	ez = bx
	eA = bx
ch:
	hK = m.G1
	if hK == 2 {
		goto ci
	}
	cL = bx
cj:
	hR = m.G1
	if hR == 0 {
		goto ck
	}
	bz = ey
	bA = ez
	cN = eA
cl:
	hU = m.G1
	eC = 0
	if base.B2i32(hU == eC)|base.B2i32(cL == eC) != 0 {
		goto cm
	}
	O = bz
cn:
	hX = m.G1
	if hX == 0 {
		goto co
	}
	cO = bA
cp:
	hY = m.G1
	if hY == 0 {
		goto cq
	}
cr:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(cL == 1) != 0 {
		goto cs
	}
g:
	h2 = m.G1
	if h2 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ic = m.G1
	if ic == 1 {
		g = ax
		h = av
		i = x
		j = aw
		k = F
		l = f
		n = e
		q = cg
		r = p
		o = 5
		goto a
	}
	cP = eH
	goto ai
cg:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 20
	hG = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hG)))
	mh = *(*float64)(unsafe.Add(a, uint32(by)))
	hH = *(*int32)(unsafe.Add(a, uint32(by)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(by)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(by)+8))
	dW = mh
	ey = hJ
	ez = hH
	eA = hI
	goto ch
p:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = eG
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*float64)(unsafe.Add(a, uint32(bB))) = dW
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = cN
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 20
	eH = 0
	goto o
ci:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	cL = hQ
	goto cj
ck:
	hS = m.G0
	cM = hS - 16
	m.G0 = cM
	eB = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eB
	hT = *(*int32)(unsafe.Add(a, _consts[25]))
	bz = eB
	bA = hT
	cN = cM
	goto cl
cm:
	m.StepsLeft = b - 1
	hV = Fn4462(m, bz, bA, 4, 20)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		eE = bz
		eF = bA
		eG = 0
		goto p
	}
	O = hV
	goto cn
co:
	*(*float64)(unsafe.Add(a, uint32(O+12))) = dW
	cO = base.B2i32(O == 0)
	goto cp
cq:
	if cO != 0 {
		goto g
	}
	if O&3 != 0 {
		goto g
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if hZ&8 != 0 {
		goto g
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn8431(m, O)
	a = m.M
	b = m.StepsLeft
	eD = 1
	h1 = m.G1
	if h1 == eD {
		eE = O
		eF = cO
		eG = eD
		goto p
	}
	goto g
ct:
	m.G0 = cN + 16
	eH = O
	goto o
aj:
	m.StepsLeft = b
	return cP
al:
	eI = 1
	m.StepsLeft = b - 1
	ig = Fn3278(m, v, eI, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == eI {
		g = v
		h = aV
		i = cQ
		j = aA
		k = aB
		l = f
		n = e
		q = A
		r = p
		o = 6
		goto a
	}
	ak = ig
	goto am
an:
	if 2147483648 < uint32(ak) {
		bS = v
		aZ = aV
		a0 = ak
		a1 = aA
		a2 = c
		a3 = aB
		a4 = f
		a5 = e
		bk = A
		bl = p
		goto k
	}
	d4 = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(ak)
	if base.I32_wrap_i64(int64(uint64(d4)>>32)) != 0 {
		bS = v
		aZ = aV
		a0 = ak
		a1 = aA
		a2 = c
		a3 = aB
		a4 = f
		a5 = e
		bk = A
		bl = p
		goto k
	}
	eJ = base.B2i32(base.I32_wrap_i64(d4) < 0)
	if base.I32_wrap_i64(d4) < 0 {
		bS = v
		aZ = eJ
		a0 = ak
		a1 = aA
		a2 = c
		a3 = aB
		a4 = f
		a5 = e
		bk = A
		bl = p
		goto k
	}
	eK = eJ
	eL = 0
	eM = 1073741824
	goto ao
aq:
	bD = eN
	goto ar
as:
	eO = ij
	goto at
au:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(c == 7) != 0 {
		goto cu
	}
	aX = bC
cv:
	io = m.G1
	if io == 0 {
		goto cw
	}
	cS = aX
	goto av
cu:
	m.StepsLeft = b - 1
	im = Fn3317(m, aW)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		g = v
		h = bD
		i = bC
		j = aW
		k = al
		l = f
		n = P
		q = A
		r = p
		o = 7
		goto a
	}
	aX = im
	goto cv
cw:
	cR = f & P
	if cR != 0 {
		eR = cR
		am = aX
		goto ax
	}
	R = cR
	S = aX
	G = aX
	T = al
	goto d
aw:
	eP = f & P
	if eP != 0 {
		goto cx
	}
	eQ = 0
cy:
	R = eP
	S = cS
	G = eQ
	T = al
	goto d
cx:
	eQ = v
	goto cy
ay:
	eS = base.B2i32(am == 0)
	if am == 0 {
		R = eS
		S = am
		G = v
		T = al
		goto d
	}
	cT = eS
	bE = v
	goto az
aA:
	m.StepsLeft = b - 1
	is = Fn3316(m, am, bE)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		g = v
		h = cT
		i = am
		j = bE
		k = al
		l = f
		n = P
		q = A
		r = p
		o = 8
		goto a
	}
	z = is
	goto aB
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	eT = cU & 16384
	if eT != 0 {
		goto cz
	}
	iv = *(*int32)(unsafe.Add(a, uint32(z+12)))
	iw = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aC = iv
	cV = iw
cA:
	ix = base.B2i32(aC == 0)
	if aC == 0 {
		R = ix
		S = cV
		G = z
		T = aC
		goto d
	}
	cW = cV + aC<<2 - 4
	Q = aC
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 1 {
		goto cC
	}
	cX = Q
cD:
	if eT == 0 {
		goto cE
	}
	cY = int32(uint32(cU)>>15) & 511
cF:
	eV = base.B2i32(uint32(cY) <= uint32(Q))
	if uint32(cY) <= uint32(Q) {
		R = Q
		S = eV
		G = z
		T = cX
		goto d
	}
	bF = Q
	cZ = eV
	c0 = cX
	goto aD
cz:
	aC = int32(uint32(cU)>>15) & 511
	cV = z + 12
	goto cA
cC:
	eU = Q - 1
	iy = *(*int32)(unsafe.Add(a, uint32(cW)))
	if iy == 0 {
		cW = cW - 4
		Q = eU
		goto cB
	}
	cX = eU
	goto cD
cE:
	iz = *(*int32)(unsafe.Add(a, uint32(z+12)))
	cY = iz
	goto cF
aE:
	m.StepsLeft = b - 1
	Fn3260(m, z, bF)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		g = v
		h = bF
		i = cZ
		j = z
		k = c0
		l = f
		n = P
		q = A
		r = p
		o = 9
		goto a
	}
	goto aF
aG:
	c1 = int32(uint32(P) >> 1)
	if c1 != 0 {
		eN = R
		bC = S
		aW = G
		al = T
		P = c1
		goto ap
	}
	c2 = c1
	goto aH
aI:
	m.StepsLeft = b - 1
	iE = Fn3267(m, G)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		g = v
		h = R
		i = S
		j = G
		k = T
		l = f
		n = c2
		q = A
		r = p
		o = 10
		goto a
	}
	c3 = iE
	goto aJ
aK:
	m.StepsLeft = b
	return c3
aM:
	eW = 0
	iI = m.G1
	if iI == 2 {
		goto cG
	}
	c9 = bG
	da = bH
	db = 134
	eX = eW
cH:
	iR = m.G1
	if iR == 2 {
		goto cI
	}
	dc = eW
cJ:
	iY = m.G1
	if iY == 0 {
		goto cK
	}
	bJ = c9
	bK = da
	an = eX
cL:
	i0 = m.G1
	eY = 0
	if base.B2i32(i0 == eY)|base.B2i32(dc == eY) != 0 {
		goto cM
	}
cN:
	i2 = m.G1
	if i2 == 0 {
		goto cO
	}
	dd = bJ
cP:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(dc == 1) != 0 {
		goto cQ
	}
	eZ = bK
cR:
	i8 = m.G1
	if i8 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ji = m.G1
	if ji == 1 {
		g = bG
		h = bH
		i = c4
		j = c5
		k = c6
		l = c7
		n = c8
		q = dX
		r = p
		o = 11
		goto a
	}
	df = e2
	goto aN
cG:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(bI)))
	iO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	c9 = iN
	da = iO
	db = iP
	eX = iQ
	goto cH
r:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = e1
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = e0
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = an
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 16
	e2 = 0
	goto q
cI:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dc = iX
	goto cJ
cK:
	iZ = m.G0
	aD = iZ - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = c9
	bJ = aD + 12
	bK = aD + 8
	an = aD
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5883(m, bJ, bK)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		e0 = bJ
		e1 = 0
		goto r
	}
	goto cN
cO:
	i3 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dd = i4
	goto cP
cQ:
	de = 1
	m.StepsLeft = b - 1
	i6 = Fn8625(m, dd, db, de, an)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == de {
		e0 = dd
		e1 = de
		goto r
	}
	eZ = i6
	goto cR
cS:
	m.G0 = an + 16
	e2 = eZ
	goto q
aO:
	m.StepsLeft = b
	return df
aQ:
	if aY&16744448 != 0 {
		bU = bM
		dh = bN
		bV = aY
		di = bO
		dj = c
		dk = bP
		dl = bQ
		dm = bR
		dY = ch
		dZ = ci
		goto a1
	}
	W = bM
	X = bN
	Y = aY
	Z = bO
	aa = c
	ab = bP
	ac = bQ
	ad = bR
	ap = ch
	I = ci
	goto e
aS:
	fa = e3
	goto aT
aV:
	m.StepsLeft = b
	return dg
aW:
	jo = *(*int32)(unsafe.Add(a, _consts[5]))
	bT = jo
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3993(m, bT, 16883319, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		g = bT
		h = aZ
		i = a0
		j = a1
		k = a3
		l = a4
		n = a5
		q = bk
		r = bl
		o = 12
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	jt = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	if jt != 0 {
		a7 = bU
		aE = dh
		aF = bV
		aG = di
		aH = dj
		aI = dk
		aJ = dl
		aK = dm
		cl = dY
		ag = dZ
		goto n
	}
	fh = int32(uint32(bV)>>15) & 511
	goto a3
a5:
	if a6 == 1 {
		W = U
		X = bW
		Y = a6
		Z = bX
		aa = bY
		ab = bZ
		ac = b0
		ad = b1
		ap = cj
		I = ck
		goto e
	}
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if fi&16384 == 0 {
		goto cT
	}
	b2 = int32(uint32(fi)>>15) & 511
	fj = U + 12
cU:
	if b2 != 0 {
		goto cV
	}
cW:
	fm = 1
cX:
	if fm != 0 {
		W = U
		X = bW
		Y = a6
		Z = bX
		aa = bY
		ab = bZ
		ac = b0
		ad = b1
		ap = cj
		I = ck
		goto e
	}
	goto a6
cT:
	jv = *(*int32)(unsafe.Add(a, uint32(U+12)))
	jw = *(*int32)(unsafe.Add(a, uint32(U+16)))
	b2 = jv
	fj = jw
	goto cU
cV:
	dn = b2<<2 + fj - 4
	fk = b2
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(dn)))
	if jx != 0 {
		fm = 0
		goto cX
	}
	fl = fk - 1
	if fl != 0 {
		dn = dn - 4
		fk = fl
		goto cY
	}
	goto cW
a7:
	m.StepsLeft = b - 1
	mi = Fn3301(m, a7)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		g = a7
		h = aE
		i = aF
		j = aG
		k = aI
		l = aJ
		n = aK
		q = cl
		r = ag
		o = 13
		goto a
	}
	aO = mi
	goto a8
a9:
	a8 = a7
	goto ba
bb:
	fn = jA
	goto bc
bd:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(aH == 14) != 0 {
		goto cZ
	}
c0:
	ko = m.G1
	if ko != 0 {
		goto c1
	}
	fu = base.F64_lt(aO, float64(0))
	if fu != 0 {
		goto c2
	}
	fW = math.Float64frombits(uint64(0x7ff0000000000000))
c3:
	fv = fu
	fX = fW
c4:
	dz = fv
	d0 = fX
	goto be
cZ:
	a9 = 0
	jD = m.G1
	if jD == 2 {
		goto c5
	}
	bb = 16883574
	aL = a9
	fo = a9
	fp = a9
	do = a9
c6:
	jN = m.G1
	if jN == 2 {
		goto c7
	}
	b3 = a9
c8:
	jU = m.G1
	if jU == 0 {
		goto c9
	}
	dp = fo
	V = fp
da:
	jY = m.G1
	if jY == 0 {
		goto db
	}
	b4 = dp
dc:
	jZ = m.G1
	fr = 0
	if base.B2i32(jZ == fr)|base.B2i32(b3 == fr) != 0 {
		goto dd
	}
	b5 = b4
de:
	j2 = m.G1
	if j2 == 0 {
		goto df
	}
	b6 = do
dg:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(b3 == 1) != 0 {
		goto dh
	}
	dq = aL
di:
	j7 = m.G1
	if j7 == 0 {
		goto dj
	}
	dr = bb
	ds = dq
	dt = b5
dk:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(b3 == 2) != 0 {
		goto dl
	}
s:
	kd = m.G1
	if kd == 0 {
		goto dm
	}
t:
	kn = m.G1
	if kn == 1 {
		g = a8
		h = aE
		i = aF
		j = aG
		k = aI
		l = aJ
		n = aK
		q = aO
		r = ag
		o = 14
		goto a
	}
	goto c0
c5:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 20
	jH = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(ba)))
	jJ = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = jI
	aL = jM
	fo = jJ
	fp = jK
	do = jL
	goto c6
l:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = dy
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = du
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = dx
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 20
	goto t
c7:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	b3 = jT
	goto c8
c9:
	jV = m.G0
	fq = jV - 16
	m.G0 = fq
	m.StepsLeft = b - 1
	jW = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	dp = base.B2i32(jX&-3 == 0)
	V = fq
	goto da
db:
	if dp != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aL
	b4 = V + 8
	goto dc
dd:
	m.StepsLeft = b - 1
	j0 = Fn8830(m, b4)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		du = bb
		dv = aL
		dw = b4
		dx = do
		dy = 0
		goto l
	}
	b5 = j0
	goto de
df:
	j3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b6 = j3
	goto dg
dh:
	m.StepsLeft = b - 1
	j5 = Fn4000(m, 0, b5, b6, bb, aL)
	a = m.M
	b = m.StepsLeft
	fs = 1
	j6 = m.G1
	if j6 == fs {
		du = bb
		dv = aL
		dw = b5
		dx = b6
		dy = fs
		goto l
	}
	dq = j5
	goto di
dj:
	j8 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dq
	j9 = *(*int32)(unsafe.Add(a, _consts[27]))
	dr = j8
	ds = j9
	dt = V + 12
	goto dk
dl:
	ft = 1
	m.StepsLeft = b - 1
	kb = Fn8712(m, dr, ds, ft, dt)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == ft {
		du = dr
		dv = ds
		dw = dt
		dx = b6
		dy = 2
		goto l
	}
	goto s
dm:
	m.G0 = V + 16
	goto t
c1:
	fv = a8
	fX = aO
	goto c4
c2:
	fW = math.Float64frombits(uint64(0xfff0000000000000))
	goto c3
bf:
	m.StepsLeft = b - 1
	mj = Fn9790(m, base.F64_neg(d0), ag)
	a = m.M
	b = m.StepsLeft
	cm = mj
	goto bg
bh:
	m.StepsLeft = b - 1
	kr = Fn3490(m, cm, ag)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		g = dz
		h = aE
		i = aF
		j = aG
		k = aI
		l = aJ
		n = aK
		q = cm
		r = ag
		o = 15
		goto a
	}
	dA = kr
	goto bi
bj:
	m.StepsLeft = b
	return dA
bk:
	m.StepsLeft = b - 1
	mk = Fn3301(m, W)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		g = W
		h = X
		i = Y
		j = Z
		k = ab
		l = ac
		n = ad
		q = ap
		r = I
		o = 16
		goto a
	}
	aP = mk
	goto bl
bm:
	bd = W
	goto bn
bo:
	fw = kw
	goto bp
bq:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(aa == 17) != 0 {
		goto dn
	}
do:
	lk = m.G1
	if lk != 0 {
		goto dp
	}
	fD = base.F64_lt(aP, float64(0))
	if fD != 0 {
		goto dq
	}
	fY = math.Float64frombits(uint64(0x7ff0000000000000))
dr:
	fE = fD
	fZ = fY
ds:
	dM = fE
	d1 = fZ
	goto br
dn:
	be = 0
	kz = m.G1
	if kz == 2 {
		goto dt
	}
	bg = 16883574
	aM = be
	fx = be
	fy = be
	dB = be
du:
	kJ = m.G1
	if kJ == 2 {
		goto dv
	}
	b7 = be
dw:
	kQ = m.G1
	if kQ == 0 {
		goto dx
	}
	dC = fx
	ae = fy
dy:
	kU = m.G1
	if kU == 0 {
		goto dz
	}
	b8 = dC
dA:
	kV = m.G1
	fA = 0
	if base.B2i32(kV == fA)|base.B2i32(b7 == fA) != 0 {
		goto dB
	}
	b9 = b8
dC:
	kY = m.G1
	if kY == 0 {
		goto dD
	}
	ca = dB
dE:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(b7 == 1) != 0 {
		goto dF
	}
	dD = aM
dG:
	k3 = m.G1
	if k3 == 0 {
		goto dH
	}
	dE = bg
	dF = dD
	dG = b9
dI:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(b7 == 2) != 0 {
		goto dJ
	}
u:
	k9 = m.G1
	if k9 == 0 {
		goto dK
	}
v:
	lj = m.G1
	if lj == 1 {
		g = bd
		h = X
		i = Y
		j = Z
		k = ab
		l = ac
		n = ad
		q = aP
		r = I
		o = 17
		goto a
	}
	goto do
dt:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 20
	kD = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(bf)))
	kF = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = kE
	aM = kI
	fx = kF
	fy = kG
	dB = kH
	goto du
m:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = dL
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dH
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = dK
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 20
	goto v
dv:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	b7 = kP
	goto dw
dx:
	kR = m.G0
	fz = kR - 16
	m.G0 = fz
	m.StepsLeft = b - 1
	kS = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	dC = base.B2i32(kT&-3 == 0)
	ae = fz
	goto dy
dz:
	if dC != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aM
	b8 = ae + 8
	goto dA
dB:
	m.StepsLeft = b - 1
	kW = Fn8830(m, b8)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		dH = bg
		dI = aM
		dJ = b8
		dK = dB
		dL = 0
		goto m
	}
	b9 = kW
	goto dC
dD:
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ca = kZ
	goto dE
dF:
	m.StepsLeft = b - 1
	k1 = Fn4000(m, 0, b9, ca, bg, aM)
	a = m.M
	b = m.StepsLeft
	fB = 1
	k2 = m.G1
	if k2 == fB {
		dH = bg
		dI = aM
		dJ = b9
		dK = ca
		dL = fB
		goto m
	}
	dD = k1
	goto dG
dH:
	k4 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dD
	k5 = *(*int32)(unsafe.Add(a, _consts[27]))
	dE = k4
	dF = k5
	dG = ae + 12
	goto dI
dJ:
	fC = 1
	m.StepsLeft = b - 1
	k7 = Fn8712(m, dE, dF, fC, dG)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == fC {
		dH = dE
		dI = dF
		dJ = dG
		dK = ca
		dL = 2
		goto m
	}
	goto u
dK:
	m.G0 = ae + 16
	goto v
dp:
	fE = bd
	fZ = aP
	goto ds
dq:
	fY = math.Float64frombits(uint64(0xfff0000000000000))
	goto dr
bs:
	m.StepsLeft = b - 1
	ml = Fn9790(m, d1, I)
	a = m.M
	b = m.StepsLeft
	d2 = ml
	goto bt
bu:
	cb = 0
	ln = m.G1
	if ln == 2 {
		goto dL
	}
	d3 = d2
	fF = cb
	fG = cb
	fH = cb
dM:
	lv = m.G1
	if lv == 2 {
		goto dN
	}
	dN = cb
dO:
	lC = m.G1
	if lC == 0 {
		goto dP
	}
	cd = fF
	ce = fG
	dP = fH
dQ:
	lF = m.G1
	fJ = 0
	if base.B2i32(lF == fJ)|base.B2i32(dN == fJ) != 0 {
		goto dR
	}
	af = cd
dS:
	lI = m.G1
	if lI == 0 {
		goto dT
	}
	dQ = ce
dU:
	lJ = m.G1
	if lJ == 0 {
		goto dV
	}
dW:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(dN == 1) != 0 {
		goto dX
	}
h:
	lN = m.G1
	if lN == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lX = m.G1
	if lX == 1 {
		g = dM
		h = X
		i = Y
		j = Z
		k = ab
		l = ac
		n = ad
		q = d2
		r = I
		o = 18
		goto a
	}
	fP = fO
	goto bv
dL:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 20
	lr = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(lr)))
	mm = *(*float64)(unsafe.Add(a, uint32(cc)))
	ls = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	d3 = mm
	fF = lu
	fG = ls
	fH = lt
	goto dM
x:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = fN
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*float64)(unsafe.Add(a, uint32(cf))) = d3
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = fM
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = dP
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 20
	fO = 0
	goto w
dN:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	dN = lB
	goto dO
dP:
	lD = m.G0
	dO = lD - 16
	m.G0 = dO
	fI = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = fI
	lE = *(*int32)(unsafe.Add(a, _consts[25]))
	cd = fI
	ce = lE
	dP = dO
	goto dQ
dR:
	m.StepsLeft = b - 1
	lG = Fn4462(m, cd, ce, 4, 20)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		fL = cd
		fM = ce
		fN = 0
		goto x
	}
	af = lG
	goto dS
dT:
	*(*float64)(unsafe.Add(a, uint32(af+12))) = d3
	dQ = base.B2i32(af == 0)
	goto dU
dV:
	if dQ != 0 {
		goto h
	}
	if af&3 != 0 {
		goto h
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if lK&8 != 0 {
		goto h
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn8431(m, af)
	a = m.M
	b = m.StepsLeft
	fK = 1
	lM = m.G1
	if lM == fK {
		fL = af
		fM = dQ
		fN = fK
		goto x
	}
	goto h
dY:
	m.G0 = dP + 16
	fO = af
	goto w
bw:
	m.StepsLeft = b
	return fP
}
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, fx, fy, fz, fA, fB, I, fC, fD, fE, fF, fG, fH, fI, as, ah int32
	var r, dg, v, y, a5, fJ, fK, fL, fM, fN, fO, fP, d, fQ, a6, fR int32
	var fS, at, f, fT, dh, fU, di, fV, fW, bX, fX, dj, fY, dk, a7, au int32
	var fZ, dl, dm, dn, do, bY, t, c, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var X, f8, f9, ga, gb, gc, gd, ge, dp, gf, dq, gg, bZ, gh, dr, ds int32
	var gi, gj, gk, gl, gm, gn, gp, dt, gq, gr, gs, gt, gu, b0, du, gv int32
	var a8, gw, gx, dv, dw, gy, gz, dx, b1, gA, gB, b2, dy, gC, b3, dz int32
	var b4, b5, gD, gE, gF, gG, gH, gI, gJ, gK, Y, gL, gM, gN, gO, gP int32
	var gQ, gR, dA, gS, dB, gT, b6, gU, dC, dD, gV, gW, gX, gY, gZ, g0 int32
	var g1, dE, g2, g3, g4, g5, g6, b7, g7, e, g8, g9, a9, dF, ha, dG int32
	var hb, hc, hd, he, hf, dH, hg, hh, av, dI, hi, hj, hk, hl, hm, hn int32
	var ho, b8, hp, ba, hq, dJ, dK, dL, dM, dN, b9, bb, hr, dO, hs, ht int32
	var ca, hu, bc, dP, hv, hw, dQ, hx, dR, hy, dS, dT, dU, hz, hA, hB int32
	var hC, hD, hE, dV, hF, hG, hH, bd, hI, dW, G, hJ, Z, hK, be, w int32
	var hL, hM, hN, bf, hO, bg, hP, dX, dY, dZ, d0, d1, d2, aw, d3, bh int32
	var J, hQ, hR, d4, d5, d6, d7, hS, d8, d9, hT, ai, cb, aj, hU, ea int32
	var eb, hV, hW, bi, hX, hY, hZ, ax, h0, ec, cc, ed, ee, cd, h1, ef int32
	var eg, eh, ei, ej, ek, bj, el, bk, K, h2, h3, em, en, eo, ak, ce int32
	var al, h4, ep, eq, h5, h6, bl, h7, h8, h9, ay, ia, er, es, x, C int32
	var D, et, ib, am, L, ic, eu, ev, id, az, ew, ie, ig, bm, ih, ex int32
	var cf, bn, cg, ii, ey, ch, ez, eA, N, O, P, Q, R, ij, eB, ik int32
	var il, im, in, io, ip, iq, eC, ir, is, it, iu, iv, iw, ix, eD, iy int32
	var iz, ci, iA, eE, eF, iB, iC, iD, iE, iF, iG, iH, eG, iI, iJ, iK int32
	var iL, iM, iN, iO, aA, g, S, aa, bo, iP, aB, iQ, iR, iS, cj, iT int32
	var eH, ck, iU, iV, iW, cl, iX, eI, T, eJ, z, an, iY, iZ, eK, aC int32
	var i0, eL, i1, i2, i3, bp, i4, i5, i6, eM, aD, ab, i7, i8, i9, bq int32
	var ja, jb, jc, aE, jd, eN, eO, je, jf, br, jg, jh, ji, aF, jj, eP int32
	var eQ, cm, eR, bs, cn, jk, eS, co, eT, jl, eU, U, cp, H, cq, cr int32
	var cs, ao, ct, jm, jn, aG, eV, jo, jp, jq, bt, jr, js, jt, eW, bu int32
	var aH, ju, jv, jw, bv, jx, jy, jz, cu, jA, cv, eX, eY, eZ, ac, ad int32
	var A, jB, e0, cw, jC, jD, jE, jF, jG, jH, jI, jJ, ae, jK, jL, jM int32
	var jN, jO, jP, jQ, e1, jR, e2, jS, cx, jT, e3, e4, jU, jV, jW, jX int32
	var jY, jZ, j0, e5, j1, j2, j3, j4, j5, cy, j6, bw, j7, j8, j9, cz int32
	var cA, cB, ka, cC, kb, kc, kd, ke, kf, bx, kg, kh, ki, kj, ap, af int32
	var e6, e7, kk, kl, km, kn, ko, kp, kq, aI, kr, ks, e8, B, by, kt int32
	var e9, ku, fa, kv, kw, cD, kx, E, ky, aJ, kz, kA, kB, kC, fb, kD int32
	var cE, kE, aK, kF, bz, bA, kG, kH, kI, kJ, kK, bB, kL, fc, kM, kN int32
	var fd, cF, kO, bC, bD, bE, bF, kP, kQ, kR, kS, kT, kU, bG, kV, kW int32
	var kX, fe, kY, ff, aL, aM, aN, aO, aq, kZ, bH, cG, cH, cI, cJ, cK int32
	var cL, k0, fg, k1, k2, bI, aP, aQ, aR, aS, aT, aU, k3, k4, bJ, k5 int32
	var k6, k7, fh, cM, cN, cO, cP, cQ, cR, cS, k8, k9, bK, la, lb, lc int32
	var bL, bM, aV, aW, aX, bN, aY, bO, ld, le, bP, lf, lg, lh, bQ, aZ int32
	var a0, bR, bS, li, fi, cT, cU, cV, cW, cX, cY, fj, cZ, c0, fk, c1 int32
	var fl, fm, fn, c2, bT, bU, a1, c3, lj, fo, bV, c4, c5, c6, c7, c8 int32
	var fp, c9, lk, da, ll, fq, db, fr, fs, ft, h, i, j, k, l, n int32
	var o, p, lm, ln, lo, lp, lq, lr, V, ls, lt, lu int32
	var lv, u, fu, ag, fv, lw, dc, lx, F, W, s, a2, dd, a3, de, a4 int64
	var bW, fw, ly, df, lz, q int64
	ar = 0
	fx = m.G1
	if fx == 2 {
		goto v
	}
	as = l0
	ah = l1
	r = l2
	dg = ar
	v = ar
	y = ar
	a5 = ar
	u = 0
w:
	fJ = m.G1
	if fJ == 2 {
		goto x
	}
	d = ar
y:
	fQ = m.G1
	if fQ != 0 {
		goto z
	}
	a6 = base.B2i32(uint32(as-3) <= 4294967293)
A:
	fR = m.G1
	if fR == 0 {
		goto B
	}
	at = as
	f = a6
C:
	fT = m.G1
	if at != 0 {
		goto D
	}
	dh = 1
E:
	if dh != 0 {
		goto F
	}
	dj = at
G:
	fY = m.G1
	if fY == 0 {
		goto H
	}
	bY = dj
	t = ah
	c = a5
I:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	a8 = bY
K:
	gw = m.G1
	if gw == 0 {
		goto L
	}
	b5 = a8
M:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	e = y
O:
	g8 = m.G1
	g9 = m.G1
	if g9 != 0 {
		goto P
	}
	a9 = base.B2i32(e == 0)
Q:
	if a9 != 0 {
		goto R
	}
	dF = 1
S:
	if dF != 0 {
		goto T
	}
	G = t
U:
	hJ = m.G1
	if hJ != 0 {
		goto V
	}
	Z = base.B2i32(G&1 == 0)
W:
	hK = m.G1
	if hK == 0 {
		goto X
	}
	w = v
Y:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
	bf = Z
aa:
	hO = m.G1
	if hO != 0 {
		goto ab
	}
	bg = base.B2i32(32768 < w)
ac:
	hP = m.G1
	if hP == 0 {
		goto ad
	}
	d0 = bf
	d1 = bg
	d2 = r
ae:
	aw = d0
	d3 = d1
	bh = d2
	J = f
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = m.G1
	if hQ == 0 {
		goto ag
	}
	ai = aw
	cb = d3
	aj = bh
ah:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(d == 5) != 0 {
		goto ai
	}
	bi = cb
aj:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(d == 6) != 0 {
		goto ak
	}
	ax = J
al:
	h0 = m.G1
	if h0 == 0 {
		goto am
	}
	cc = ai
	ed = bi
	ee = aj
	cd = ax
an:
	h1 = m.G1
	if h1 == 0 {
		goto ao
	}
	ei = cc
	ej = ed
	ek = ee
	ag = u
ap:
	bj = ei
	el = ej
	bk = ek
	K = cd
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = m.G1
	if h2 == 0 {
		goto ar
	}
	ak = bj
	ce = el
	al = bk
as:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(d == 7) != 0 {
		goto at
	}
	bl = ce
au:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(d == 8) != 0 {
		goto av
	}
	ay = K
aw:
	ia = m.G1
	if ia == 0 {
		goto ax
	}
	es = ak
	x = bl
	C = al
	D = ay
	et = w
	F = ag
ay:
	ib = m.G1
	if ib == 0 {
		goto az
	}
	ez = es
	eA = et
aA:
	N = ez
	O = x
	P = C
	Q = D
	R = eA
	W = F
b:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(d == 9) != 0 {
		goto aB
	}
aC:
	iO = m.G1
	if iO == 0 {
		goto aD
	}
	aA = N
	g = O
	S = P
	aa = Q
	bo = R
	s = W
f:
	iP = m.G1
	if iP != 0 {
		goto aE
	}
	aB = 3
aF:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	cj = aA
aH:
	iT = m.G1
	if iT == 0 {
		goto aI
	}
	ck = cj
aJ:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 11) != 0 {
		goto aK
	}
	cl = ck
aL:
	iX = m.G1
	if iX == 0 {
		goto aM
	}
	eI = aB
aN:
	T = cl
	eJ = S
	z = aa
	an = eI
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = m.G1
	if iY == 0 {
		goto aP
	}
	aC = eJ
aQ:
	i0 = m.G1
	if aC != 0 {
		goto aR
	}
	eL = 1
aS:
	if eL != 0 {
		goto aT
	}
	aD = aC
	ab = an
aU:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(d == 14) != 0 {
		goto aV
	}
	bq = T
aW:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 15) != 0 {
		goto aX
	}
	aE = bq
aY:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(d == 16) != 0 {
		goto aZ
	}
	br = aD
a0:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 17) != 0 {
		goto a1
	}
	aF = z
a2:
	jj = m.G1
	if jj == 0 {
		goto a3
	}
	eQ = br
a4:
	cm = aE
	eR = eQ
	bs = aF
	cn = ab
a5:
	jk = m.G1
	if jk != 0 {
		goto a6
	}
	eS = bs >> 1
	co = eS
	eT = base.B2i32(eS == 0)
a7:
	jl = m.G1
	eU = 0
	if eT&base.B2i32(jl == eU) == eU {
		goto a8
	}
	eZ = cm
	ac = co
	ad = bs
	A = cn
a9:
	jB = m.G1
	if jB == 0 {
		goto ba
	}
	cw = eZ
bb:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(d == 22) != 0 {
		goto bc
	}
	bw = cw
bd:
	j7 = m.G1
	if j7 == 0 {
		goto be
	}
	cB = bw
bf:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(d == 23) != 0 {
		goto bg
	}
	ff = A
bh:
	aL = cB
	aM = g
	aN = ac
	aO = ad
	aq = ff
	a2 = s
c:
	kZ = m.G1
	if kZ == 0 {
		goto bi
	}
	bH = aL
	cG = aM
	cH = aN
	cI = aO
	cJ = aq
	cK = e
	cL = c
	dd = a2
bj:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(d == 24) != 0 {
		goto bk
	}
bl:
	k2 = m.G1
	if k2 == 0 {
		goto bm
	}
	bI = bH
	aP = cG
	aQ = cH
	aR = cI
	aS = cJ
	aT = cK
	aU = cL
	a3 = dd
g:
	k3 = m.G1
	if k3 == 0 {
		goto bn
	}
	bJ = bI
bo:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(d == 25) != 0 {
		goto bp
	}
bq:
	k7 = m.G1
	if k7 == 0 {
		goto br
	}
	fh = bJ
	cM = aP
	cN = aQ
	cO = aR
	cP = aS
	cQ = d
	cR = aT
	cS = aU
	de = a3
bs:
	k8 = m.G1
	if k8 == 0 {
		goto bt
	}
	bK = fh
bu:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(cQ == 26) != 0 {
		goto bv
	}
bw:
	lc = m.G1
	if lc == 0 {
		goto bx
	}
	bL = bK
	bM = cM
	aV = cN
	aW = cO
	aX = cP
	bN = cQ
	aY = cR
	bO = cS
	a4 = de
h:
	ld = m.G1
	if ld == 0 {
		goto by
	}
	bP = bL
bz:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(bN == 27) != 0 {
		goto bA
	}
bB:
	lh = m.G1
	if lh == 0 {
		goto bC
	}
	bQ = bP
	aZ = aV
	a0 = aW
	bR = aX
	bS = aY
	bW = a4
q:
	li = m.G1
	if li == 0 {
		goto bD
	}
	c2 = bQ
	bT = aZ
	bU = a0
	a1 = bR
	c3 = bS
r:
	lj = m.G1
	if lj == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 36
	fB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(I)))
	fD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lv = *(*int64)(unsafe.Add(a, uint32(I)+28))
	fI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	as = fC
	ah = fI
	r = fD
	dg = fE
	v = fF
	y = fH
	a5 = fG
	u = lv
	goto w
a:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = p
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(V)+28)) = q
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 36
	m.StepsLeft = b
	return 0
x:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	d = fP
	goto y
z:
	a6 = dg
	goto A
B:
	if a6 != 0 {
		bH = as
		cG = ah
		cH = r
		cI = a6
		cJ = v
		cK = y
		cL = a5
		dd = u
		goto bj
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ah)))
	at = base.B2i32(as != 1)
	f = fS
	goto C
D:
	dh = fT
	goto E
F:
	fU = m.G1
	di = 0
	if base.B2i32(fU == di)|base.B2i32(d == di) != 0 {
		goto bF
	}
	bX = at
bG:
	fX = m.G1
	if fX == 0 {
		goto bH
	}
	dj = bX
	goto G
bF:
	m.StepsLeft = b - 1
	fV = Fn5950(m, r, f)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		h = at
		i = ah
		j = r
		k = f
		l = v
		n = y
		o = a5
		q = u
		p = 0
		goto a
	}
	bX = fV
	goto bG
bH:
	m.StepsLeft = b
	return bX
H:
	dk = ah + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(dk)))
	au = f & 1
	if au == 0 {
		goto bI
	}
	do = dk
bJ:
	bY = do
	t = a7
	c = au
	goto I
bI:
	fZ = base.B2i32(f == 0)
	if f == 0 {
		bI = fZ
		aP = a7
		aQ = r
		aR = f
		aS = v
		aT = y
		aU = au
		a3 = u
		goto g
	}
	dl = f & 2
	if dl != 0 {
		bI = dl
		aP = a7
		aQ = r
		aR = f
		aS = v
		aT = y
		aU = au
		a3 = u
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	dn = base.B2i32(dm&31 != 10)
	if dm&31 != 10 {
		bI = dn
		aP = a7
		aQ = r
		aR = f
		aS = v
		aT = y
		aU = au
		a3 = u
		goto g
	}
	do = dn
	goto bJ
J:
	f1 = m.G1
	if f1 == 2 {
		goto bK
	}
	X = f
bL:
	f8 = m.G1
	if f8 == 2 {
		goto bM
	}
	dp = 0
bN:
	gf = m.G1
	if gf == 0 {
		goto bO
	}
	bZ = X
bP:
	gh = m.G1
	dr = 0
	if base.B2i32(gh == dr)|base.B2i32(dp == dr) != 0 {
		goto bQ
	}
bR:
	gj = m.G1
	if gj == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	du = 1
	gv = m.G1
	if gv == du {
		h = bY
		i = t
		j = r
		k = f
		l = v
		n = y
		o = c
		q = u
		p = du
		goto a
	}
	a8 = b0
	goto K
bK:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	X = f7
	goto bL
bT:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = ds
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	dt = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + dt
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = bZ
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + dt
	b0 = 0
	goto i
bM:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	dp = ge
	goto bN
bO:
	if X&1 != 0 {
		goto bU
	}
	if X == 0 {
		goto j
	}
	if X&2 != 0 {
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(X)))
	if dq&31 != 10 {
		goto j
	}
	b0 = base.B2i32(dq&8192 == 0)
	goto i
bU:
	b0 = int32(uint32(X) >> 31)
	goto i
j:
	gg = *(*int32)(unsafe.Add(a, _consts[28]))
	bZ = gg
	goto bP
bQ:
	ds = 0
	m.StepsLeft = b - 1
	Fn3993(m, bZ, 16829718, ds)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bT
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if a8 != 0 {
		fh = a8
		cM = t
		cN = r
		cO = f
		cP = v
		cQ = d
		cR = y
		cS = c
		de = u
		goto bs
	}
	if t&1 == 0 {
		goto bV
	}
bW:
	if r&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	gz = Fn3262(m, r)
	a = m.M
	b = m.StepsLeft
	dx = gz
bY:
	if dx != 0 {
		goto bZ
	}
	b1 = 0
b0:
	gA = base.B2i32(b1 == 0)
	if b1 == 0 {
		b4 = gA
		goto k
	}
	if f&1 != 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	gB = Fn3262(m, f)
	a = m.M
	b = m.StepsLeft
	b2 = gB
b2:
	if b2 != 0 {
		goto b3
	}
	dy = 0
b4:
	if b2 != 0 {
		b4 = dy
		goto k
	}
	if t&1 != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	gC = Fn3262(m, t)
	a = m.M
	b = m.StepsLeft
	b3 = gC
b6:
	if b3 != 0 {
		goto b7
	}
	dz = 0
b8:
	if b3 != 0 {
		b4 = dz
		goto k
	}
	m.StepsLeft = b
	return 1
bV:
	gx = base.B2i32(t == 0)
	if t == 0 {
		bL = gx
		bM = t
		aV = r
		aW = f
		aX = v
		bN = d
		aY = y
		bO = c
		a4 = u
		goto h
	}
	dv = t & 2
	if dv != 0 {
		bL = dv
		bM = t
		aV = r
		aW = f
		aX = v
		bN = d
		aY = y
		bO = c
		a4 = u
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	gy = base.B2i32(dw&31 != 10)
	if dw&31 != 10 {
		bL = gy
		bM = t
		aV = r
		aW = f
		aX = v
		bN = d
		aY = y
		bO = c
		a4 = u
		goto h
	}
	goto bW
k:
	b5 = b4
	goto M
bX:
	dx = base.B2i32(r == 1)
	goto bY
bZ:
	b1 = 6
	goto b0
b1:
	b2 = base.B2i32(f == 1)
	goto b2
b3:
	dy = 6
	goto b4
b5:
	b3 = base.B2i32(t == 1)
	goto b6
b7:
	dz = 6
	goto b8
N:
	gE = m.G1
	if gE == 2 {
		goto b9
	}
	Y = t
ca:
	gL = m.G1
	if gL == 2 {
		goto cb
	}
	dA = 0
cc:
	gS = m.G1
	if gS == 0 {
		goto cd
	}
	b6 = Y
ce:
	gU = m.G1
	dC = 0
	if base.B2i32(gU == dC)|base.B2i32(dA == dC) != 0 {
		goto cf
	}
cg:
	gW = m.G1
	if gW == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g7 = m.G1
	if g7 == 1 {
		h = b5
		i = t
		j = r
		k = f
		l = v
		n = y
		o = c
		q = u
		p = 2
		goto a
	}
	e = b7
	goto O
b9:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	Y = gK
	goto ca
ci:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = dD
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + dE
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = b6
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + dE
	b7 = 0
	goto l
cb:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	dA = gR
	goto cc
cd:
	if Y&1 != 0 {
		goto cj
	}
	if Y == 0 {
		goto m
	}
	if Y&2 != 0 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dB&31 != 10 {
		goto m
	}
	b7 = base.B2i32(dB&8192 == 0)
	goto l
cj:
	b7 = int32(uint32(Y) >> 31)
	goto l
m:
	gT = *(*int32)(unsafe.Add(a, _consts[28]))
	b6 = gT
	goto ce
cf:
	dD = 0
	m.StepsLeft = b - 1
	Fn3993(m, b6, 16829718, dD)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto ci
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	a9 = b5
	goto Q
R:
	dF = g8
	goto S
T:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 3) != 0 {
		goto ck
	}
	dW = t
cl:
	G = dW
	goto U
ck:
	dG = 0
	hb = m.G1
	if hb == 2 {
		goto cm
	}
	av = t
	dI = dG
cn:
	hi = m.G1
	if hi == 2 {
		goto co
	}
	b8 = dG
cp:
	hp = m.G1
	if hp != 0 {
		goto cq
	}
	ba = base.B2i32(av&1 == 0)
cr:
	hq = m.G1
	if hq == 0 {
		goto cs
	}
	b9 = av
	bb = ba
ct:
	hr = m.G1
	dO = 0
	if base.B2i32(hr == dO)|base.B2i32(b8 == dO) != 0 {
		goto cu
	}
	ca = b9
cv:
	hu = m.G1
	if hu == 0 {
		goto cw
	}
	bc = ca
	dP = bb
cx:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(b8 == 1) != 0 {
		goto cy
	}
	dR = bc
cz:
	hy = m.G1
	if hy == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hI = m.G1
	if hI == 1 {
		h = a9
		i = t
		j = r
		k = f
		l = v
		n = e
		o = c
		q = u
		p = 3
		goto a
	}
	dW = bd
	goto cl
cm:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 8
	hf = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(dH)))
	hh = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	av = hg
	dI = hh
	goto cn
s:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dU
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dS
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = dT
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 8
	bd = 0
	goto d
co:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	b8 = ho
	goto cp
cq:
	ba = dI
	goto cr
cs:
	if ba != 0 {
		bc = av
		dP = ba
		goto cx
	}
	dJ = 0
	dK = av >> 1
	dL = dJ - dK
	dM = base.B2i32(dK == -1073741824)
	if dM != dJ {
		b9 = dM
		bb = dL
		goto ct
	}
	dN = 1
	bd = dL<<(uint(dN)%32) | dN
	goto d
cu:
	m.StepsLeft = b - 1
	hs = Fn3269(m, bb)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		dS = b9
		dT = bb
		dU = 0
		goto s
	}
	ca = hs
	goto cv
cw:
	bd = ca
	goto d
cy:
	m.StepsLeft = b - 1
	hw = Fn3308(m, bc)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	hx = m.G1
	if hx == dQ {
		dS = bc
		dT = dP
		dU = dQ
		goto s
	}
	dR = hw
	goto cz
cA:
	bd = dR
	goto d
V:
	Z = a9
	goto W
X:
	if Z != 0 {
		es = Z
		x = G
		C = r
		D = f
		et = v
		F = u
		goto ay
	}
	be = G >> 1
	switch be {
	case 0:
		N = Z
		O = G
		P = r
		Q = f
		R = be
		W = u
		goto b
	case 1:
		aL = Z
		aM = G
		aN = r
		aO = f
		aq = be
		a2 = u
		goto c
	default:
	}
	w = be
	goto Y
Z:
	m.StepsLeft = b - 1
	hM = Fn5916(m, r, G)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		h = Z
		i = G
		j = r
		k = f
		l = w
		n = e
		o = c
		q = u
		p = 4
		goto a
	}
	bf = hM
	goto aa
ab:
	bg = G
	goto ac
ad:
	if bg != 0 {
		cc = bf
		ed = bg
		ee = r
		cd = f
		goto an
	}
	dX = bf >> 1
	dY = 0
	dZ = base.B2i32(c == dY)
	if dZ != dY {
		d0 = dX
		d1 = dZ
		d2 = 1
		goto ae
	}
	c2 = dX
	bT = 1
	bU = f
	a1 = w
	c3 = e
	goto r
ag:
	if J&1 != 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	hR = Fn3344(m, J)
	a = m.M
	b = m.StepsLeft
	d4 = hR
cC:
	d5 = 0
	d6 = base.B2i32(d4&-3 == d5)
	if d6 == d5 {
		goto cD
	}
	d8 = d6
	d9 = bh
cE:
	hT = base.I32_rem_s(aw*aw, w)
	ai = hT
	cb = d8
	aj = d9
	goto ah
cB:
	d4 = J << 30 >> 31 & 6
	goto cC
cD:
	d7 = aw * bh
	hS = base.I32_rem_s(d7, w)
	d8 = d7
	d9 = hS
	goto cE
ai:
	ea = 0
	eb = 1
	m.StepsLeft = b - 1
	hV = Fn3328(m, J, ea, ea, eb)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == eb {
		h = ai
		i = cb
		j = aj
		k = J
		l = w
		n = e
		o = c
		q = u
		p = 5
		goto a
	}
	bi = hV
	goto aj
ak:
	m.StepsLeft = b - 1
	hY = Fn3267(m, bi)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		h = ai
		i = bi
		j = aj
		k = J
		l = w
		n = e
		o = c
		q = u
		p = 6
		goto a
	}
	ax = hY
	goto al
am:
	ec = ax & 1
	if ec != 0 {
		c2 = ai
		bT = aj
		bU = ax
		a1 = w
		c3 = e
		goto r
	}
	aw = ai
	d3 = ec
	bh = aj
	J = ax
	goto af
ao:
	ef = cc >> 1
	fu = base.I64_extend_i32_u(w)
	eg = 0
	eh = base.B2i32(c == eg)
	if eh != eg {
		ei = ef
		ej = eh
		ek = 1
		ag = fu
		goto ap
	}
	bQ = ef
	aZ = 1
	a0 = cd
	bR = w
	bS = e
	bW = fu
	goto q
ar:
	if K&1 != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	h3 = Fn3344(m, K)
	a = m.M
	b = m.StepsLeft
	em = h3
cG:
	en = em & -3
	if en == 0 {
		goto cH
	}
	fv = base.I64_extend_i32_s(bj)
	lw = base.I64_rem_s(fv*base.I64_extend_i32_s(bk), ag)
	eo = base.I32_wrap_i64(lw)
	dc = fv
cI:
	lx = base.I64_rem_u_s(dc*dc, ag)
	ak = base.I32_wrap_i64(lx)
	ce = en
	al = eo
	goto as
cF:
	em = K << 30 >> 31 & 6
	goto cG
cH:
	eo = bk
	dc = base.I64_extend_i32_s(bj)
	goto cI
at:
	ep = 0
	eq = 1
	m.StepsLeft = b - 1
	h5 = Fn3328(m, K, ep, ep, eq)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == eq {
		h = ak
		i = ce
		j = al
		k = K
		l = w
		n = e
		o = c
		q = ag
		p = 7
		goto a
	}
	bl = h5
	goto au
av:
	m.StepsLeft = b - 1
	h8 = Fn3267(m, bl)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		h = ak
		i = bl
		j = al
		k = K
		l = w
		n = e
		o = c
		q = ag
		p = 8
		goto a
	}
	ay = h8
	goto aw
ax:
	er = ay & 1
	if er != 0 {
		bQ = ak
		aZ = al
		a0 = ay
		bR = w
		bS = e
		bW = ag
		goto q
	}
	bj = ak
	el = er
	bk = al
	K = ay
	goto aq
az:
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if am&16384 == 0 {
		goto cJ
	}
	az = am & 16744448
	if az == 0 {
		N = am
		O = x
		P = C
		Q = D
		R = az
		W = F
		goto b
	}
	ew = x + 12
	ie = *(*int32)(unsafe.Add(a, uint32(ew)))
	if ie != 0 {
		aA = am
		g = x
		S = C
		aa = D
		bo = az
		s = F
		goto f
	}
	ig = base.B2i32(az == 32768)
	if az == 32768 {
		N = am
		O = x
		P = C
		Q = D
		R = ig
		W = F
		goto b
	}
	bm = int32(uint32(am)>>15) & 511
	ih = base.B2i32(bm == 0)
	if bm == 0 {
		N = ih
		O = x
		P = C
		Q = D
		R = bm
		W = F
		goto b
	}
	ex = ew
	cf = bm
cK:
	bn = ex + cf<<2 - 4
	cg = cf
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ii != 0 {
		aA = bn
		g = x
		S = C
		aa = D
		bo = cg
		s = F
		goto f
	}
	ey = bn - 4
	ch = cg - 1
	if ch != 0 {
		bn = ey
		cg = ch
		goto cL
	}
	ez = ey
	eA = ch
	goto aA
cJ:
	L = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ic = base.B2i32(L == 0)
	if L == 0 {
		N = ic
		O = x
		P = C
		Q = D
		R = L
		W = F
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev != 0 {
		aA = ev
		g = x
		S = C
		aa = D
		bo = L
		s = F
		goto f
	}
	id = base.B2i32(L != 1)
	if L != 1 {
		ex = eu
		cf = L
		goto cK
	}
	N = id
	O = x
	P = C
	Q = D
	R = L
	W = F
	goto b
aB:
	eB = 0
	ik = m.G1
	if ik == 2 {
		goto cM
	}
	eC = eB
cN:
	ir = m.G1
	if ir == 2 {
		goto cO
	}
	eD = eB
cP:
	iy = m.G1
	if iy == 0 {
		goto cQ
	}
	ci = eC
cR:
	iA = m.G1
	eE = 0
	if base.B2i32(iA == eE)|base.B2i32(eD == eE) != 0 {
		goto cS
	}
cT:
	iC = m.G1
	if iC == 0 {
		goto cU
	}
cV:
	iN = m.G1
	if iN == 1 {
		h = N
		i = O
		j = P
		k = Q
		l = R
		n = e
		o = c
		q = W
		p = 9
		goto a
	}
	goto aC
cM:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	eC = iq
	goto cN
cW:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = eF
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	eG = 4
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + eG
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = ci
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + eG
	goto cV
cO:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	eD = ix
	goto cP
cQ:
	iz = *(*int32)(unsafe.Add(a, _consts[29]))
	ci = iz
	goto cR
cS:
	eF = 0
	m.StepsLeft = b - 1
	Fn3993(m, ci, 16951680, eF)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto cW
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aB = bo
	goto aF
aG:
	m.StepsLeft = b - 1
	iR = Fn3267(m, g)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		h = aA
		i = g
		j = S
		k = aa
		l = aB
		n = e
		o = c
		q = s
		p = 10
		goto a
	}
	cj = iR
	goto aH
aI:
	eH = base.B2i32(cj != 3)
	if eH != 0 {
		ck = eH
		goto aJ
	}
	m.StepsLeft = b
	return 1
aK:
	m.StepsLeft = b - 1
	iV = Fn5916(m, S, g)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		h = ck
		i = g
		j = S
		k = aa
		l = aB
		n = e
		o = c
		q = s
		p = 11
		goto a
	}
	cl = iV
	goto aL
aM:
	if c != 0 {
		cm = cl
		eR = S
		bs = aa
		cn = aB
		goto a5
	}
	eI = 3
	goto aN
aP:
	if z&1 != 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	iZ = Fn3344(m, z)
	a = m.M
	b = m.StepsLeft
	eK = iZ
cY:
	aC = base.B2i32(eK&-3 == 0)
	goto aQ
cX:
	eK = z << 30 >> 31 & 6
	goto cY
aR:
	eL = i0
	goto aS
aT:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 12) != 0 {
		goto cZ
	}
	bp = aC
c0:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 13) != 0 {
		goto c1
	}
	eM = an
c2:
	aD = bp
	ab = eM
	goto aU
cZ:
	m.StepsLeft = b - 1
	i2 = Fn5913(m, an, T)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		h = T
		i = g
		j = aC
		k = z
		l = an
		n = e
		o = c
		q = s
		p = 12
		goto a
	}
	bp = i2
	goto c0
c1:
	m.StepsLeft = b - 1
	i5 = Fn5916(m, bp, g)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		h = T
		i = g
		j = bp
		k = z
		l = an
		n = e
		o = c
		q = s
		p = 13
		goto a
	}
	eM = i5
	goto c2
aV:
	m.StepsLeft = b - 1
	i8 = Fn5913(m, T, T)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		h = T
		i = g
		j = aD
		k = z
		l = ab
		n = e
		o = c
		q = s
		p = 14
		goto a
	}
	bq = i8
	goto aW
aX:
	m.StepsLeft = b - 1
	jb = Fn5916(m, bq, g)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		h = bq
		i = g
		j = aD
		k = z
		l = ab
		n = e
		o = c
		q = s
		p = 15
		goto a
	}
	aE = jb
	goto aY
aZ:
	eN = 0
	eO = 1
	m.StepsLeft = b - 1
	je = Fn3328(m, z, eN, eN, eO)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == eO {
		h = aE
		i = g
		j = aD
		k = z
		l = ab
		n = e
		o = c
		q = s
		p = 16
		goto a
	}
	br = je
	goto a0
a1:
	m.StepsLeft = b - 1
	jh = Fn3267(m, br)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		h = aE
		i = g
		j = br
		k = z
		l = ab
		n = e
		o = c
		q = s
		p = 17
		goto a
	}
	aF = jh
	goto a2
a3:
	eP = base.B2i32(aF&1 == 0)
	if aF&1 == 0 {
		T = aE
		eJ = eP
		z = aF
		an = ab
		goto aO
	}
	eQ = eP
	goto a4
a6:
	co = eR
	eT = c
	goto a7
a8:
	cp = cm
	cq = co
	cs = bs
	ct = cn
	U = cp
	H = cq
	cr = cs
	ao = ct
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = m.G1
	jn = m.G1
	if jn != 0 {
		goto c4
	}
	aG = base.B2i32(cr&2 == 0)
c5:
	if aG != 0 {
		goto c6
	}
	eV = 1
c7:
	if eV != 0 {
		goto c8
	}
	bu = aG
	aH = ao
c9:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 20) != 0 {
		goto da
	}
	bv = U
db:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(d == 21) != 0 {
		goto dc
	}
	cu = bv
dd:
	jA = m.G1
	if jA == 0 {
		goto de
	}
	eX = H
	eY = bu
df:
	eZ = cu
	ac = eX
	ad = eY
	A = aH
	goto a9
c4:
	aG = cr
	goto c5
c6:
	eV = jm
	goto c7
c8:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(d == 18) != 0 {
		goto dg
	}
	bt = aG
dh:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 19) != 0 {
		goto di
	}
	eW = ao
dj:
	bu = bt
	aH = eW
	goto c9
dg:
	m.StepsLeft = b - 1
	jp = Fn5913(m, ao, U)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		h = U
		i = g
		j = H
		k = aG
		l = ao
		n = e
		o = c
		q = s
		p = 18
		goto a
	}
	bt = jp
	goto dh
di:
	m.StepsLeft = b - 1
	js = Fn5916(m, bt, g)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		h = U
		i = g
		j = H
		k = bt
		l = ao
		n = e
		o = c
		q = s
		p = 19
		goto a
	}
	eW = js
	goto dj
da:
	m.StepsLeft = b - 1
	jv = Fn5913(m, U, U)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		h = U
		i = g
		j = H
		k = bu
		l = aH
		n = e
		o = c
		q = s
		p = 20
		goto a
	}
	bv = jv
	goto db
dc:
	m.StepsLeft = b - 1
	jy = Fn5916(m, bv, g)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		h = bv
		i = g
		j = H
		k = bu
		l = aH
		n = e
		o = c
		q = s
		p = 21
		goto a
	}
	cu = jy
	goto dd
de:
	cv = H >> 1
	if cv != 0 {
		cp = cu
		cq = cv
		cs = H
		ct = aH
		U = cp
		H = cq
		cr = cs
		ao = ct
		goto c3
	}
	eX = cv
	eY = H
	goto df
ba:
	e0 = base.B2i32(e == 0)
	if e == 0 {
		aL = e0
		aM = g
		aN = ac
		aO = ad
		aq = A
		a2 = s
		goto c
	}
	cw = e0
	goto bb
bc:
	jD = m.G1
	if jD == 2 {
		goto dk
	}
	ae = A
dl:
	jK = m.G1
	if jK == 2 {
		goto dm
	}
	e1 = 0
dn:
	jR = m.G1
	if jR == 0 {
		goto do
	}
	cx = ae
dp:
	jT = m.G1
	e3 = 0
	if base.B2i32(jT == e3)|base.B2i32(e1 == e3) != 0 {
		goto dq
	}
dr:
	jV = m.G1
	if jV == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j6 = m.G1
	if j6 == 1 {
		h = cw
		i = g
		j = ac
		k = ad
		l = A
		n = e
		o = c
		q = s
		p = 22
		goto a
	}
	bw = cy
	goto bd
dk:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	ae = jJ
	goto dl
dt:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = e4
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	e5 = 4
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + e5
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = cx
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + e5
	cy = 0
	goto n
dm:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	e1 = jQ
	goto dn
do:
	if ae&1 != 0 {
		goto du
	}
	if ae == 0 {
		goto o
	}
	if ae&2 != 0 {
		goto o
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if e2&31 != 10 {
		goto o
	}
	cy = int32(uint32(e2&8192) >> 13)
	goto n
du:
	cy = base.B2i32(1 < ae)
	goto n
o:
	jS = *(*int32)(unsafe.Add(a, _consts[28]))
	cx = jS
	goto dp
dq:
	e4 = 0
	m.StepsLeft = b - 1
	Fn3993(m, cx, 16829718, e4)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto dt
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	j8 = base.B2i32(bw == 0)
	if bw == 0 {
		aL = j8
		aM = g
		aN = ac
		aO = ad
		aq = A
		a2 = s
		goto c
	}
	if A&1 != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	j9 = Fn3262(m, A)
	a = m.M
	b = m.StepsLeft
	cz = j9
dw:
	if cz != 0 {
		goto dx
	}
	cA = 0
dy:
	if cz != 0 {
		aL = cA
		aM = g
		aN = ac
		aO = ad
		aq = A
		a2 = s
		goto c
	}
	cB = cA
	goto bf
dv:
	cz = base.B2i32(A == 1)
	goto dw
dx:
	cA = 6
	goto dy
bg:
	cC = 0
	kb = m.G1
	if kb == 2 {
		goto dz
	}
	ap = A
	af = g
	e6 = cC
	e7 = cC
dA:
	kk = m.G1
	if kk == 2 {
		goto dB
	}
	aI = cC
dC:
	kr = m.G1
	if kr == 0 {
		goto dD
	}
	B = e6
	by = e7
dE:
	kt = m.G1
	if by != 0 {
		goto dF
	}
	e9 = 1
dG:
	if e9 != 0 {
		goto dH
	}
	E = ap
dI:
	ky = m.G1
	if ky != 0 {
		goto dJ
	}
	aJ = base.B2i32(E == 0)
dK:
	kz = m.G1
	if kz == 0 {
		goto dL
	}
dM:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(aI == 1) != 0 {
		goto dN
	}
	cE = E
dO:
	kE = m.G1
	if kE == 0 {
		cF = cE
		goto t
	}
	aK = cE
p:
	kF = m.G1
	if kF == 0 {
		goto dP
	}
	bz = aK
	bA = af
dQ:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(aI == 2) != 0 {
		goto dR
	}
dS:
	kI = m.G1
	if kI == 0 {
		goto dT
	}
	bB = bz
dU:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(aI == 3) != 0 {
		goto dV
	}
	fd = bB
dW:
	cF = fd
t:
	kO = m.G1
	if kO == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kY = m.G1
	if kY == 1 {
		h = cB
		i = g
		j = ac
		k = ad
		l = A
		n = e
		o = c
		q = s
		p = 23
		goto a
	}
	ff = fe
	goto bh
dz:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 16
	kf = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = *(*int32)(unsafe.Add(a, uint32(bx)))
	kh = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ap = kg
	af = kj
	e6 = kh
	e7 = ki
	goto dA
e:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = bF
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bE
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 16
	fe = 0
	goto u
dB:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	aI = kq
	goto dC
dD:
	ks = m.G0
	e8 = ks - 16
	m.G0 = e8
	B = e8
	by = base.B2i32(ap&1 == 0)
	goto dE
dF:
	e9 = kt
	goto dG
dH:
	ku = m.G1
	fa = 0
	if base.B2i32(ku == fa)|base.B2i32(aI == fa) != 0 {
		goto dY
	}
	cD = ap
dZ:
	kx = m.G1
	if kx == 0 {
		cF = cD
		goto t
	}
	E = cD
	goto dI
dY:
	m.StepsLeft = b - 1
	kv = Fn5919(m, ap, af)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		bC = ap
		bD = af
		bE = by
		bF = 0
		goto e
	}
	cD = kv
	goto dZ
dJ:
	aJ = by
	goto dK
dL:
	if aJ != 0 {
		aK = E
		goto p
	}
	if E&2 != 0 {
		aK = E
		goto p
	}
	kA = *(*int32)(unsafe.Add(a, uint32(E)))
	if kA&31 != 10 {
		aK = E
		goto p
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	kC = Fn3314(m, E, af)
	a = m.M
	b = m.StepsLeft
	fb = 1
	kD = m.G1
	if kD == fb {
		bC = E
		bD = af
		bE = aJ
		bF = fb
		goto e
	}
	cE = kC
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	bz = B + 12
	bA = B + 8
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn5883(m, bz, bA)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		bC = bz
		bD = bA
		bE = aJ
		bF = 2
		goto e
	}
	goto dS
dT:
	kJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bB = kK
	goto dU
dV:
	fc = 1
	m.StepsLeft = b - 1
	kM = Fn8625(m, bB, 45, fc, B)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == fc {
		bC = bB
		bD = bA
		bE = aJ
		bF = 3
		goto e
	}
	fd = kM
	goto dW
dX:
	m.G0 = B + 16
	fe = cF
	goto u
bi:
	m.StepsLeft = b
	return aq
bk:
	fg = 1
	m.StepsLeft = b - 1
	Fn8601(m, bH, fg, 2)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == fg {
		h = bH
		i = cG
		j = cH
		k = cI
		l = cJ
		n = cK
		o = cL
		q = dd
		p = 24
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	k4 = *(*int32)(unsafe.Add(a, _consts[28]))
	bJ = k4
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3993(m, bJ, 16829270, 0)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		h = bJ
		i = aP
		j = aQ
		k = aR
		l = aS
		n = aT
		o = aU
		q = a3
		p = 25
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	k9 = *(*int32)(unsafe.Add(a, _consts[30]))
	bK = k9
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3993(m, bK, 16901924, 0)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		h = bK
		i = cM
		j = cN
		k = cO
		l = cP
		n = cR
		o = cS
		q = de
		p = 26
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	le = *(*int32)(unsafe.Add(a, _consts[28]))
	bP = le
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn3993(m, bP, 16805251, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		h = bP
		i = bM
		j = aV
		k = aW
		l = aX
		n = aY
		o = bO
		q = a4
		p = 27
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	fi = a0 >> 1
	if fi != 0 {
		goto d0
	}
	c1 = aZ
d1:
	if c1 != 0 {
		goto d2
	}
	fl = 0
d3:
	if bS != 0 {
		goto d4
	}
	fm = 0
d5:
	fn = 1
	m.StepsLeft = b
	return (c1-fm)<<(uint(fn)%32) | fn
d0:
	cU = bQ
	cW = fi
	cY = aZ
	cZ = a0
	cT = cU
	cV = cW
	cX = cY
	fj = cZ
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fj&2 == 0 {
		goto d7
	}
	fw = base.I64_extend_i32_s(cT)
	ly = base.I64_rem_s(fw*base.I64_extend_i32_s(cX), bW)
	c0 = base.I32_wrap_i64(ly)
	df = fw
d8:
	lz = base.I64_rem_u_s(df*df, bW)
	fk = cV >> 1
	if fk != 0 {
		cU = base.I32_wrap_i64(lz)
		cW = fk
		cY = c0
		cZ = cV
		cT = cU
		cV = cW
		cX = cY
		fj = cZ
		goto d6
	}
	c1 = c0
	goto d1
d7:
	c0 = cX
	df = base.I64_extend_i32_s(cT)
	goto d8
d2:
	fl = bR
	goto d3
d4:
	fm = fl
	goto d5
bE:
	fo = bU >> 1
	if fo != 0 {
		goto d9
	}
	db = bT
ea:
	if db != 0 {
		goto eb
	}
	fr = 0
ec:
	if c3 != 0 {
		goto ed
	}
	fs = 0
ee:
	ft = 1
	m.StepsLeft = b
	return (db-fs)<<(uint(ft)%32) | ft
d9:
	c4 = c2
	c6 = fo
	c8 = bT
	c9 = bU
	bV = c4
	c5 = c6
	c7 = c8
	fp = c9
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fp&2 != 0 {
		goto eg
	}
	da = c7
eh:
	ll = base.I32_rem_s(bV*bV, a1)
	fq = c5 >> 1
	if fq != 0 {
		c4 = ll
		c6 = fq
		c8 = da
		c9 = c5
		bV = c4
		c5 = c6
		c7 = c8
		fp = c9
		goto ef
	}
	db = da
	goto ea
eg:
	lk = base.I32_rem_s(bV*c7, a1)
	da = lk
	goto eh
eb:
	fr = a1
	goto ec
ed:
	fs = fr
	goto ee
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, e3, e4, e5, e6, e7, B, e8, e9, fa, fb, fc, fd, fe, ff, aj int32
	var aA, s, cJ, K, C, cK, r, fg, fh, fi, fj, fk, fl, fm, g, fn int32
	var fo, cL, L, f, fp, fq, cM, q, aB, fr, cN, fs, aC, ft, cO, bW int32
	var fu, cP, cQ, fv, fw, cR, fx, bX, fy, cS, cT, Q, fz, cU, fA, bY int32
	var c, fB, cV, bZ, fC, b0, fD, fE, fF, fG, fH, cW, fI, fJ, cX, cY int32
	var fK, fL, fM, fN, fO, fP, fQ, cZ, fR, fS, c0, fT, aD, aE, fU, fV int32
	var c1, aF, fW, c2, fX, fY, c3, b1, fZ, f0, f1, f2, f3, f4, f5, c4 int32
	var f6, f7, f8, c5, c6, f9, u, ga, gb, gc, gd, c7, R, aG, ge, aH int32
	var gf, gg, aI, ak, al, gh, gi, gj, aJ, gk, c8, gl, c9, da, S, aK int32
	var aL, aM, gm, db, dc, dd, de, aN, D, v, aO, gn, gp, d, gq, b2 int32
	var gr, gs, gt, gu, gv, df, gw, gx, b3, b4, gy, gz, gA, gB, gC, gD int32
	var gE, b5, gF, dg, gG, gH, b6, gI, gJ, dh, gK, T, gL, di, dj, gM int32
	var gN, gO, gP, gQ, gR, dk, gS, gT, gU, dl, gV, b7, gW, aP, gX, gY int32
	var aQ, gZ, g0, b8, g1, dm, b9, g2, ca, g3, g4, g5, g6, g7, dn, g8 int32
	var g9, do, dp, ha, hb, hc, hd, he, hf, hg, dq, hh, hi, dr, hj, aR int32
	var aS, hk, hl, ds, aT, hm, dt, hn, ho, du, cb, hp, hq, hr, hs, ht int32
	var hu, hv, dv, hw, hx, hy, dw, hz, w, hA, hB, hC, hD, dx, U, aU int32
	var hE, aV, hF, hG, aW, am, an, hH, hI, hJ, aX, hK, dy, hL, dz, dA int32
	var V, aY, aZ, a0, hM, dB, dC, dD, dE, cc, N, x, a1, hN, dF, a2 int32
	var a3, hO, a4, hP, hQ, a5, hR, hS, a6, hT, cd, dG, ce, hU, cf, hV int32
	var hW, hX, hY, hZ, dH, h0, h1, dI, dJ, h2, h3, h4, h5, h6, h7, h8 int32
	var dK, h9, ia, dL, ib, a7, a8, ic, id, dM, a9, ie, dN, ig, ih, dO int32
	var cg, ii, ij, ik, il, im, in, io, dP, ip, iq, ir, dQ, is, y, it int32
	var iu, dR, iv, dS, W, ba, iw, ch, ix, bb, ao, ap, iy, iz, iA, bc int32
	var iB, dT, iC, dU, dV, X, bd, be, bf, dW, iD, dX, ci, cj, ck, cl int32
	var bg, iE, iF, dY, Y, bh, bi, bj, t, iG, iH, dZ, d0, d1, e, bk int32
	var Z, E, iI, aq, bl, aa, iJ, cm, iK, cn, d2, d3, co, ab, iL, cp int32
	var iM, iN, iO, iP, iQ, d4, iR, iS, d5, d6, iT, iU, iV, iW, iX, iY int32
	var iZ, d7, i0, i1, d8, i2, bm, bn, i3, i4, d9, bo, i5, ea, i6, i7 int32
	var eb, cq, i8, i9, ja, jb, jc, jd, je, ec, jf, jg, jh, ed, ji, z int32
	var jj, jk, jl, jm, ee, ac, bp, jn, bq, jo, jp, br, ar, as, jq, jr int32
	var js, bs, jt, ef, ju, eg, eh, ad, bt, bu, bv, jv, ei, ej, ek, el int32
	var cr, at, au, bw, jw, bx, jx, by, bz, jy, jz, cs, av, bA, ae, jA int32
	var jB, bB, jC, ct, cu, em, en, cv, af, jD, cw, jE, jF, jG, jH, jI int32
	var eo, jJ, jK, ep, eq, jL, jM, jN, jO, jP, jQ, jR, er, jS, jT, es int32
	var jU, bC, bD, jV, jW, et, bE, jX, eu, jY, jZ, ev, cx, j0, j1, j2 int32
	var j3, j4, j5, j6, ew, j7, j8, j9, ex, ka, A, kb, kc, ey, kd, ez int32
	var ag, bF, ke, bG, kf, kg, bH, aw, ax, kh, ki, kj, bI, kk, eA, kl int32
	var eB, eC, ah, bJ, bK, bL, eD, km, eE, cy, bM, bN, bO, bP, kn, cz int32
	var cA, eF, eG, ai, O, F, G, H, I, ko, kp, kq, bQ, kr, eH, ks int32
	var kt, ku, kv, kw, eI, kx, ky, bR, eJ, kz, kA, kB, kC, kD, kE, kF int32
	var eK, kG, kH, cB, kI, eL, kJ, kK, eM, kL, kM, kN, kO, kP, kQ, kR int32
	var eN, kS, kT, kU, eO, kV, ay, kW, kX, bS, kY, eP, kZ, k0, k1, k2 int32
	var k3, bT, k4, k5, k6, k7, cC, cD, bU, eQ, k8, k9, la, lb, lc, ld int32
	var le, eR, lf, lg, az, cE, cF, lh, eS, cG, li, lj, eT, lk, ll, lm int32
	var ln, lo, lp, lq, bV, lr, ls, lt, eU, lu, eV, lv, cH, lw, lx, cI int32
	var eW, eX, eY, eZ, e0, e1, ly, e2, lz, lA, h, i, j, k, l, n int32
	var o, p, lB, lC, lD, lE, lF, lG, J, lH, lI, lJ int32
	P = 0
	e3 = m.G1
	if e3 == 2 {
		goto I
	}
	aj = l0
	aA = l1
	s = l2
	cJ = P
	K = P
	C = P
	cK = P
	r = P
J:
	fg = m.G1
	if fg == 2 {
		goto K
	}
	g = P
L:
	fn = m.G1
	if fn == 0 {
		goto M
	}
	L = cJ
	f = cK
N:
	fp = m.G1
	if fp == 0 {
		goto O
	}
	q = aj
	aB = aA
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	aC = aB
R:
	ft = m.G1
	if aC != 0 {
		goto S
	}
	cO = 1
T:
	bW = 0
	fu = m.G1
	if base.B2i32(fu == bW)|base.B2i32(g == bW) != 0 {
		goto U
	}
	cP = bW
V:
	if cP != 0 {
		goto W
	}
	cR = aC
X:
	fx = m.G1
	if fx == 0 {
		goto Y
	}
	bX = cR
i:
	fy = m.G1
	if fy == 0 {
		goto Z
	}
	cT = bX
aa:
	Q = cT
c:
	fz = m.G1
	if fz == 0 {
		goto ab
	}
	bY = Q
	c = s
ac:
	fB = m.G1
	if fB == 0 {
		goto ad
	}
	bZ = bY
ae:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 1) != 0 {
		goto af
	}
	u = L
ag:
	ga = m.G1
	if ga == 0 {
		goto ah
	}
	R = bZ
	aG = K
ai:
	ge = m.G1
	if ge == 0 {
		goto aj
	}
	aI = u
	ak = aG
	al = C
ak:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 2) != 0 {
		goto al
	}
	aJ = aI
am:
	gk = m.G1
	if gk == 0 {
		goto an
	}
	c9 = R
	da = aJ
ao:
	S = c9
	aK = da
	aL = ak
	aM = al
d:
	gm = m.G1
	if gm != 0 {
		goto ap
	}
	db = c + 16
	if S != 0 {
		goto aq
	}
	dc = db
ar:
	dd = db
	de = dc
as:
	aN = dd
	D = aL
	v = aM
	aO = de
j:
	gn = m.G1
	if gn == 0 {
		goto at
	}
	d = aO
au:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(g == 3) != 0 {
		goto av
	}
	b7 = aN
aw:
	gW = m.G1
	if gW == 0 {
		goto ax
	}
	aP = b7
ay:
	gX = m.G1
	if gX == 0 {
		goto az
	}
	aQ = aP
aA:
	gZ = m.G1
	if gZ == 0 {
		goto aB
	}
	b8 = aQ
aC:
	g1 = m.G1
	if g1 == 0 {
		goto aD
	}
	b9 = b8
aE:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 4) != 0 {
		goto aF
	}
	w = D
aG:
	hA = m.G1
	if hA == 0 {
		goto aH
	}
	U = b9
	aU = v
aI:
	hE = m.G1
	if hE == 0 {
		goto aJ
	}
	aW = w
	am = aU
	an = r
aK:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(g == 5) != 0 {
		goto aL
	}
	aX = aW
aM:
	hK = m.G1
	if hK == 0 {
		goto aN
	}
	dz = U
	dA = aX
aO:
	V = dz
	aY = dA
	aZ = am
	a0 = an
e:
	hM = m.G1
	if hM != 0 {
		goto aP
	}
	dB = d + 16
	if V != 0 {
		goto aQ
	}
	dC = dB
aR:
	dD = dB
	dE = dC
aS:
	cc = dD
	N = aZ
	x = a0
	a1 = dE
k:
	hN = m.G1
	if hN == 0 {
		goto aT
	}
	a2 = a1
	a3 = cc
aU:
	hO = m.G1
	if hO == 0 {
		goto aV
	}
	a4 = a3
aW:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(g == 6) != 0 {
		goto aX
	}
aY:
	a5 = a4
aZ:
	hR = m.G1
	if hR == 0 {
		goto a0
	}
	a6 = a2
a1:
	hT = m.G1
	if hT == 0 {
		goto a2
	}
	ce = a6
a3:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(g == 7) != 0 {
		goto a4
	}
	y = a5
a5:
	it = m.G1
	if it == 0 {
		goto a6
	}
	W = ce
	ba = N
a7:
	iw = m.G1
	if iw == 0 {
		goto a8
	}
	bb = y
	ao = ba
	ap = x
a9:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(g == 8) != 0 {
		goto ba
	}
	bc = bb
bb:
	iB = m.G1
	if iB == 0 {
		goto bc
	}
	dU = W
	dV = bc
bd:
	X = dU
	bd = dV
	be = ao
	bf = ap
f:
	if X != 0 {
		goto be
	}
	dW = c + 16
bf:
	iD = m.G1
	if iD != 0 {
		goto bg
	}
	dX = dW
bh:
	ci = X
	cj = bd
	ck = be
	cl = bf
	bg = dX
l:
	iE = m.G1
	if iE == 0 {
		goto bi
	}
	dY = bg
bj:
	Y = dY
	bh = ci
	bi = cj
	bj = ck
	t = cl
bk:
	iG = m.G1
	if iG == 0 {
		goto bl
	}
	d0 = q
bm:
	d1 = d0
	e = Y
	bk = bh
	Z = bi
	E = bj
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = m.G1
	if iI == 0 {
		goto bo
	}
	bl = d1
	aa = bk
bp:
	iJ = m.G1
	if iJ == 0 {
		goto bq
	}
	cm = bl
br:
	iK = m.G1
	if iK == 0 {
		goto bs
	}
	co = cm
	ab = Z
bt:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(g == 9) != 0 {
		goto bu
	}
	z = aa
bv:
	jj = m.G1
	if jj == 0 {
		goto bw
	}
	ac = co
	bp = E
bx:
	jn = m.G1
	if jn == 0 {
		goto by
	}
	br = z
	ar = ab
	as = bp
bz:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(g == 10) != 0 {
		goto bA
	}
	bs = br
bB:
	jt = m.G1
	if jt == 0 {
		goto bC
	}
	eg = ac
	eh = bs
bD:
	ad = eg
	bt = eh
	bu = ar
	bv = as
g:
	jv = m.G1
	if jv != 0 {
		goto bE
	}
	ei = e + 16
	if ad != 0 {
		goto bF
	}
	ej = ei
bG:
	ek = ei
	el = ej
bH:
	cr = ek
	at = bu
	au = bv
	bw = el
m:
	jw = m.G1
	if jw == 0 {
		goto bI
	}
	by = bw
	bz = cr
bJ:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(g == 11) != 0 {
		goto bK
	}
bL:
	cs = by
	av = bz
	bA = at
	ae = au
n:
	jA = m.G1
	if jA == 0 {
		goto bM
	}
	bB = cs
bN:
	jC = m.G1
	if jC == 0 {
		goto bO
	}
	cv = bB
	af = bA
bP:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(g == 12) != 0 {
		goto bQ
	}
	A = av
bR:
	kb = m.G1
	if kb == 0 {
		goto bS
	}
	ag = cv
	bF = ae
bT:
	ke = m.G1
	if ke == 0 {
		goto bU
	}
	bH = A
	aw = af
	ax = bF
bV:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(g == 13) != 0 {
		goto bW
	}
	bI = bH
bX:
	kk = m.G1
	if kk == 0 {
		goto bY
	}
	eB = ag
	eC = bI
bZ:
	ah = eB
	bJ = eC
	bK = aw
	bL = ax
h:
	if ah != 0 {
		goto b0
	}
	eD = e + 16
b1:
	km = m.G1
	if km != 0 {
		goto b2
	}
	eE = eD
b3:
	cy = ah
	bM = bJ
	bN = bK
	bO = bL
	bP = eE
o:
	kn = m.G1
	if kn == 0 {
		goto b4
	}
	eF = cy
	eG = bP
b5:
	ai = eF
	O = eG
	F = bM
	G = bN
	H = bO
	I = t
b:
	ko = m.G1
	if ko == 0 {
		goto b6
	}
	bQ = ai
b7:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(g == 14) != 0 {
		goto b8
	}
	ay = O
b9:
	kW = m.G1
	if kW == 0 {
		goto ca
	}
	bS = bQ
cb:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(g == 15) != 0 {
		goto cc
	}
	eV = bS
cd:
	lv = m.G1
	if lv == 0 {
		goto ce
	}
	cI = eV
	eW = d
	eX = ay
	eY = F
	eZ = G
	e0 = H
	e1 = I
cf:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(g == 16) != 0 {
		goto cg
	}
ch:
	lA = m.G1
	if lA == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 32
	e7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(B)))
	e9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ff = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aj = e8
	aA = ff
	s = e9
	cJ = fa
	K = fb
	C = fc
	cK = fd
	r = fe
	goto J
a:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = p
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 32
	m.StepsLeft = b
	return 0
K:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	g = fm
	goto L
M:
	fo = m.G0
	cL = fo - 16
	m.G0 = cL
	L = base.B2i32(2 <= uint32(aj))
	f = cL
	goto N
O:
	if L != 0 {
		cI = aj
		eW = aA
		eX = s
		eY = L
		eZ = K
		e0 = C
		e1 = r
		goto cf
	}
	if aj != 0 {
		goto cj
	}
	cM = 1
ck:
	q = cM
	aB = base.B2i32(s == 0)
	goto P
cj:
	fq = *(*int32)(unsafe.Add(a, uint32(aA)))
	cM = base.B2i32(fq&-3 != 0)
	goto ck
Q:
	if aB != 0 {
		bX = aB
		goto i
	}
	cN = s & 3
	if cN != 0 {
		bX = cN
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = base.B2i32(fs&8223 != 8194)
	goto R
S:
	cO = ft
	goto T
U:
	cP = cO
	goto V
W:
	cQ = 1
	m.StepsLeft = b - 1
	fv = Fn3433(m, s, cQ, 10)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == cQ {
		h = q
		i = aC
		j = s
		k = L
		l = K
		n = C
		o = r
		p = 0
		goto a
	}
	cR = fv
	goto X
Y:
	Q = s + 4
	goto c
Z:
	switch s {
	case 0:
		Q = 18725124
		goto c
	default:
	case 2:
		goto cl
	case 6:
		goto cm
	}
	if s&1 != 0 {
		goto cn
	}
	cS = 18726620
co:
	cT = cS
	goto aa
cm:
	Q = 18725120
	goto c
cl:
	Q = 18725116
	goto c
cn:
	cS = 18725052
	goto co
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+2)))
	bY = base.B2i32(fA&1 == 0)
	c = cU
	goto ac
ad:
	if bY == 0 {
		goto cp
	}
cq:
	aN = L
	D = K
	v = C
	aO = c + 16
	goto j
cr:
	bZ = cV
	goto ae
cp:
	cV = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if cV != 0 {
		goto cr
	}
	goto cq
af:
	b0 = 0
	fD = m.G1
	if fD == 2 {
		goto cs
	}
	cX = b0
	cY = b0
ct:
	fK = m.G1
	if fK == 2 {
		goto cu
	}
	cZ = b0
cv:
	fR = m.G1
	if fR == 0 {
		goto cw
	}
	aD = cX
	aE = cY
cx:
	fU = m.G1
	if fU == 0 {
		goto cy
	}
	aF = aD
cz:
	fW = m.G1
	c2 = 0
	if base.B2i32(fW == c2)|base.B2i32(cZ == c2) != 0 {
		goto cA
	}
	c3 = aF
cB:
	b1 = c3
p:
	fZ = m.G1
	if fZ == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c6 = 1
	f9 = m.G1
	if f9 == c6 {
		h = q
		i = bZ
		j = c
		k = L
		l = K
		n = C
		o = r
		p = c6
		goto a
	}
	u = c5
	goto ag
cs:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(cW)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	cX = fI
	cY = fJ
	goto ct
cD:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aF
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = aE
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	c5 = 0
	goto q
cu:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cZ = fQ
	goto cv
cw:
	fS = m.G0
	c0 = fS - 16
	m.G0 = c0
	fT = *(*int32)(unsafe.Add(a, _consts[31]))
	aD = fT
	aE = c0
	goto cx
cy:
	if aD == 0 {
		goto cE
	}
	fV = *(*int32)(unsafe.Add(a, _consts[32]))
	if fV == 0 {
		b1 = aD
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c1
	aF = c1
	goto cz
cE:
	b1 = 18709248
	goto p
cA:
	m.StepsLeft = b - 1
	fX = Fn8865(m, aF)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto cD
	}
	c3 = fX
	goto cB
cC:
	m.G0 = aE + 16
	c5 = b1
	goto q
ah:
	if u == 0 {
		goto r
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(u+72))))
	if gb != 0 {
		goto r
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if gc == 0 {
		aN = u
		D = K
		v = C
		aO = c + 16
		goto j
	}
r:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c7 = 0
	R = c7
	aG = base.B2i32(gd&1 == c7)
	goto ai
aj:
	if aG != 0 {
		S = R
		aK = u
		aL = aG
		aM = C
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+96)))
	gf = base.B2i32(aH == 0)
	if aH == 0 {
		S = R
		aK = u
		aL = aH
		aM = gf
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = gg
	ak = aH
	al = f + 4
	goto ak
al:
	m.StepsLeft = b - 1
	gi = Fn7464(m, ak, aI, al)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		h = q
		i = R
		j = c
		k = aI
		l = ak
		n = al
		o = r
		p = 2
		goto a
	}
	aJ = gi
	goto am
an:
	c8 = base.B2i32(aJ == 0)
	if aJ == 0 {
		S = R
		aK = c8
		aL = ak
		aM = al
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = gl
	da = c8
	goto ao
ap:
	dd = aK
	de = S
	goto as
aq:
	dc = S
	goto ar
at:
	gp = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	d = gp
	goto au
av:
	b2 = 0
	gr = m.G1
	if gr == 2 {
		goto cF
	}
	b3 = b2
	b4 = b2
cG:
	gy = m.G1
	if gy == 2 {
		goto cH
	}
	b5 = b2
cI:
	gF = m.G1
	dg = 0
	if base.B2i32(gF == dg)|base.B2i32(b5 == dg) != 0 {
		goto cJ
	}
	b6 = b4
cK:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(b5 == 1) != 0 {
		goto cL
	}
	T = b3
cM:
	gL = m.G1
	if gL == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gV = m.G1
	if gV == 1 {
		h = q
		i = d
		j = c
		k = aN
		l = D
		n = v
		o = r
		p = 3
		goto a
	}
	b7 = dl
	goto aw
cF:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(df)))
	gx = *(*int32)(unsafe.Add(a, uint32(df)+4))
	b3 = gw
	b4 = gx
	goto cG
t:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = dj
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = b3
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = di
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 8
	dl = 0
	goto s
cH:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	b5 = gE
	goto cI
cJ:
	m.StepsLeft = b - 1
	gG = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		di = b4
		dj = 0
		goto t
	}
	b6 = gG
	goto cK
cL:
	m.StepsLeft = b - 1
	gJ = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	dh = 1
	gK = m.G1
	if gK == dh {
		di = b6
		dj = dh
		goto t
	}
	T = gJ
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = b6
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(T))) = 770
	dl = T
	goto s
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b7
	aP = base.B2i32(c == 0)
	goto ay
az:
	if aP != 0 {
		ai = q
		O = c
		F = aP
		G = D
		H = v
		I = r
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(gY&8223 != 8194)
	goto aA
aB:
	if aQ != 0 {
		Y = c
		bh = aQ
		bi = D
		bj = v
		t = r
		goto bk
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b8 = base.B2i32(g0&1 == 0)
	goto aC
aD:
	if b8 == 0 {
		goto cO
	}
cP:
	cc = D
	N = v
	x = r
	a1 = d + 16
	goto k
cQ:
	b9 = dm
	goto aE
cO:
	dm = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if dm != 0 {
		goto cQ
	}
	goto cP
aF:
	ca = 0
	g3 = m.G1
	if g3 == 2 {
		goto cR
	}
	do = ca
	dp = ca
cS:
	ha = m.G1
	if ha == 2 {
		goto cT
	}
	dq = ca
cU:
	hh = m.G1
	if hh == 0 {
		goto cV
	}
	aR = do
	aS = dp
cW:
	hk = m.G1
	if hk == 0 {
		goto cX
	}
	aT = aR
cY:
	hm = m.G1
	dt = 0
	if base.B2i32(hm == dt)|base.B2i32(dq == dt) != 0 {
		goto cZ
	}
	du = aT
c0:
	cb = du
u:
	hp = m.G1
	if hp == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hz = m.G1
	if hz == 1 {
		h = q
		i = d
		j = c
		k = b9
		l = D
		n = v
		o = r
		p = 4
		goto a
	}
	w = dw
	goto aG
cR:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 8
	g7 = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	do = g8
	dp = g9
	goto cS
c2:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aT
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = aS
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 8
	dw = 0
	goto v
cT:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	dq = hg
	goto cU
cV:
	hi = m.G0
	dr = hi - 16
	m.G0 = dr
	hj = *(*int32)(unsafe.Add(a, _consts[31]))
	aR = hj
	aS = dr
	goto cW
cX:
	if aR == 0 {
		goto c3
	}
	hl = *(*int32)(unsafe.Add(a, _consts[32]))
	if hl == 0 {
		cb = aR
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ds
	aT = ds
	goto cY
c3:
	cb = 18709248
	goto u
cZ:
	m.StepsLeft = b - 1
	hn = Fn8865(m, aT)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		goto c2
	}
	du = hn
	goto c0
c1:
	m.G0 = aS + 16
	dw = cb
	goto v
aH:
	if w == 0 {
		goto w
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if hB != 0 {
		goto w
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if hC == 0 {
		cc = w
		N = v
		x = r
		a1 = d + 16
		goto k
	}
w:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dx = 0
	U = dx
	aU = base.B2i32(hD&1 == dx)
	goto aI
aJ:
	if aU != 0 {
		V = U
		aY = w
		aZ = aU
		a0 = r
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+96)))
	hF = base.B2i32(aV == 0)
	if aV == 0 {
		V = U
		aY = w
		aZ = aV
		a0 = hF
		goto e
	}
	hG = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = hG
	am = aV
	an = f + 12
	goto aK
aL:
	m.StepsLeft = b - 1
	hI = Fn7464(m, am, aW, an)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		h = q
		i = d
		j = c
		k = U
		l = aW
		n = am
		o = an
		p = 5
		goto a
	}
	aX = hI
	goto aM
aN:
	dy = base.B2i32(aX == 0)
	if aX == 0 {
		V = U
		aY = dy
		aZ = am
		a0 = an
		goto e
	}
	hL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dz = hL
	dA = dy
	goto aO
aP:
	dD = aY
	dE = V
	goto aS
aQ:
	dC = V
	goto aR
aT:
	dF = *(*int32)(unsafe.Add(a, uint32(a1+16)))
	a2 = dF
	a3 = base.B2i32(dF == 0)
	goto aU
aV:
	if a3 != 0 {
		a5 = a3
		goto aZ
	}
	a4 = f + 4
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn7978(m, a2, 1829, a4)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		h = q
		i = d
		j = c
		k = a2
		l = a4
		n = N
		o = x
		p = 6
		goto a
	}
	goto aY
a0:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a6 = base.B2i32(hS&1 == 0)
	goto a1
a2:
	if a6 == 0 {
		goto c4
	}
	dG = a6
c5:
	ci = dG
	cj = a5
	ck = N
	cl = x
	bg = c + 16
	goto l
c6:
	ce = cd
	goto a3
c4:
	cd = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if cd != 0 {
		goto c6
	}
	dG = cd
	goto c5
a4:
	cf = 0
	hV = m.G1
	if hV == 2 {
		goto c7
	}
	dI = cf
	dJ = cf
c8:
	h2 = m.G1
	if h2 == 2 {
		goto c9
	}
	dK = cf
da:
	h9 = m.G1
	if h9 == 0 {
		goto db
	}
	a7 = dI
	a8 = dJ
dc:
	ic = m.G1
	if ic == 0 {
		goto dd
	}
	a9 = a7
de:
	ie = m.G1
	dN = 0
	if base.B2i32(ie == dN)|base.B2i32(dK == dN) != 0 {
		goto df
	}
	dO = a9
dg:
	cg = dO
x:
	ii = m.G1
	if ii == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	is = m.G1
	if is == 1 {
		h = q
		i = d
		j = c
		k = ce
		l = a5
		n = N
		o = x
		p = 7
		goto a
	}
	y = dQ
	goto a5
c7:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 8
	hZ = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(dH)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dI = h0
	dJ = h1
	goto c8
di:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a9
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = a8
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 8
	dQ = 0
	goto y
c9:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dK = h8
	goto da
db:
	ia = m.G0
	dL = ia - 16
	m.G0 = dL
	ib = *(*int32)(unsafe.Add(a, _consts[31]))
	a7 = ib
	a8 = dL
	goto dc
dd:
	if a7 == 0 {
		goto dj
	}
	id = *(*int32)(unsafe.Add(a, _consts[32]))
	if id == 0 {
		cg = a7
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = dM
	a9 = dM
	goto de
dj:
	cg = 18709248
	goto x
df:
	m.StepsLeft = b - 1
	ig = Fn8865(m, a9)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto di
	}
	dO = ig
	goto dg
dh:
	m.G0 = a8 + 16
	dQ = cg
	goto y
a6:
	if y == 0 {
		goto z
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if iu != 0 {
		goto z
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if dR == 0 {
		ci = dR
		cj = y
		ck = N
		cl = x
		bg = c + 16
		goto l
	}
z:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dS = 0
	W = dS
	ba = base.B2i32(iv&1 == dS)
	goto a7
a8:
	if ba != 0 {
		X = W
		bd = y
		be = ba
		bf = x
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ch == 0 {
		X = W
		bd = y
		be = ch
		bf = x
		goto f
	}
	ix = *(*int32)(unsafe.Add(a, uint32(y)))
	bb = ix
	ao = ch
	ap = f + 12
	goto a9
ba:
	m.StepsLeft = b - 1
	iz = Fn7464(m, ao, bb, ap)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		h = q
		i = d
		j = c
		k = W
		l = bb
		n = ao
		o = ap
		p = 8
		goto a
	}
	bc = iz
	goto bb
bc:
	dT = base.B2i32(bc == 0)
	if bc == 0 {
		X = W
		bd = dT
		be = ao
		bf = ap
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dU = iC
	dV = dT
	goto bd
be:
	dW = X
	goto bf
bg:
	dX = c
	goto bh
bi:
	iF = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	dY = iF
	goto bj
bl:
	iH = base.B2i32(q == 0)
	if q == 0 {
		ai = iH
		O = Y
		F = bh
		G = bi
		H = bj
		I = t
		goto b
	}
	dZ = base.B2i32(Y == 0)
	if Y == 0 {
		ai = dZ
		O = Y
		F = bh
		G = bi
		H = bj
		I = t
		goto b
	}
	d0 = dZ
	goto bm
bo:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&8223 != 8194 {
		goto dk
	}
dl:
	bl = aq
	aa = base.B2i32(d == e)
	goto bp
dk:
	if e&3 != 0 {
		ai = aq
		O = e
		F = bk
		G = Z
		H = E
		I = t
		goto b
	}
	if aq&31 != 28 {
		ai = aq
		O = e
		F = bk
		G = Z
		H = E
		I = t
		goto b
	}
	goto dl
bq:
	if aa != 0 {
		cs = bl
		av = aa
		bA = Z
		ae = E
		goto n
	}
	cm = base.B2i32(bl&65536 == 0)
	goto br
bs:
	if cm == 0 {
		goto dm
	}
	d3 = Z
dn:
	cr = aa
	at = d3
	au = E
	bw = e + 16
	goto m
do:
	co = d2
	ab = cn
	goto bt
dm:
	cn = e + 96
	d2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d2 != 0 {
		goto do
	}
	d3 = cn
	goto dn
bu:
	cp = 0
	iM = m.G1
	if iM == 2 {
		goto dp
	}
	d5 = cp
	d6 = cp
dq:
	iT = m.G1
	if iT == 2 {
		goto dr
	}
	d7 = cp
ds:
	i0 = m.G1
	if i0 == 0 {
		goto dt
	}
	bm = d5
	bn = d6
du:
	i3 = m.G1
	if i3 == 0 {
		goto dv
	}
	bo = bm
dw:
	i5 = m.G1
	ea = 0
	if base.B2i32(i5 == ea)|base.B2i32(d7 == ea) != 0 {
		goto dx
	}
	eb = bo
dy:
	cq = eb
A:
	i8 = m.G1
	if i8 == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ji = m.G1
	if ji == 1 {
		h = co
		i = d
		j = e
		k = aa
		l = ab
		n = E
		o = t
		p = 9
		goto a
	}
	z = ed
	goto bv
dp:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 8
	iQ = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(d4)))
	iS = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	d5 = iR
	d6 = iS
	goto dq
dA:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bo
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = bn
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	ed = 0
	goto B
dr:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	d7 = iZ
	goto ds
dt:
	i1 = m.G0
	d8 = i1 - 16
	m.G0 = d8
	i2 = *(*int32)(unsafe.Add(a, _consts[31]))
	bm = i2
	bn = d8
	goto du
dv:
	if bm == 0 {
		goto dB
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if i4 == 0 {
		cq = bm
		goto A
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = d9
	bo = d9
	goto dw
dB:
	cq = 18709248
	goto A
dx:
	m.StepsLeft = b - 1
	i6 = Fn8865(m, bo)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto dA
	}
	eb = i6
	goto dy
dz:
	m.G0 = bn + 16
	ed = cq
	goto B
bw:
	if z == 0 {
		goto C
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if jk != 0 {
		goto C
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if jl == 0 {
		cr = z
		at = ab
		au = E
		bw = e + 16
		goto m
	}
C:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ee = 0
	ac = ee
	bp = base.B2i32(jm&1 == ee)
	goto bx
by:
	if bp != 0 {
		ad = ac
		bt = z
		bu = ab
		bv = bp
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	jo = base.B2i32(bq == 0)
	if bq == 0 {
		ad = ac
		bt = z
		bu = bq
		bv = jo
		goto g
	}
	jp = *(*int32)(unsafe.Add(a, uint32(z)))
	br = jp
	ar = bq
	as = f + 12
	goto bz
bA:
	m.StepsLeft = b - 1
	jr = Fn7464(m, ar, br, as)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		h = ac
		i = d
		j = e
		k = br
		l = ar
		n = as
		o = t
		p = 10
		goto a
	}
	bs = jr
	goto bB
bC:
	ef = base.B2i32(bs == 0)
	if bs == 0 {
		ad = ac
		bt = ef
		bu = ar
		bv = as
		goto g
	}
	ju = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eg = ju
	eh = ef
	goto bD
bE:
	ek = bt
	el = ad
	goto bH
bF:
	ej = ad
	goto bG
bI:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	jx = base.B2i32(bx == 0)
	if bx == 0 {
		cs = bx
		av = jx
		bA = at
		ae = au
		goto n
	}
	by = bx
	bz = f + 4
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn7978(m, by, 1829, bz)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		h = by
		i = d
		j = e
		k = bz
		l = at
		n = au
		o = t
		p = 11
		goto a
	}
	goto bL
bM:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bB = base.B2i32(jB&1 == 0)
	goto bN
bO:
	if bB == 0 {
		goto dC
	}
	em = bB
	en = bA
dD:
	cy = em
	bM = av
	bN = en
	bO = ae
	bP = e + 16
	goto o
dE:
	cv = cu
	af = ct
	goto bP
dC:
	ct = e + 96
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu != 0 {
		goto dE
	}
	em = cu
	en = ct
	goto dD
bQ:
	cw = 0
	jE = m.G1
	if jE == 2 {
		goto dF
	}
	ep = cw
	eq = cw
dG:
	jL = m.G1
	if jL == 2 {
		goto dH
	}
	er = cw
dI:
	jS = m.G1
	if jS == 0 {
		goto dJ
	}
	bC = ep
	bD = eq
dK:
	jV = m.G1
	if jV == 0 {
		goto dL
	}
	bE = bC
dM:
	jX = m.G1
	eu = 0
	if base.B2i32(jX == eu)|base.B2i32(er == eu) != 0 {
		goto dN
	}
	ev = bE
dO:
	cx = ev
D:
	j0 = m.G1
	if j0 == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ka = m.G1
	if ka == 1 {
		h = cv
		i = d
		j = e
		k = av
		l = af
		n = ae
		o = t
		p = 12
		goto a
	}
	A = ex
	goto bR
dF:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 8
	jI = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(eo)))
	jK = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ep = jJ
	eq = jK
	goto dG
dQ:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = 0
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bE
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = bD
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 8
	ex = 0
	goto E
dH:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	er = jR
	goto dI
dJ:
	jT = m.G0
	es = jT - 16
	m.G0 = es
	jU = *(*int32)(unsafe.Add(a, _consts[31]))
	bC = jU
	bD = es
	goto dK
dL:
	if bC == 0 {
		goto dR
	}
	jW = *(*int32)(unsafe.Add(a, _consts[32]))
	if jW == 0 {
		cx = bC
		goto D
	}
	et = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = et
	bE = et
	goto dM
dR:
	cx = 18709248
	goto D
dN:
	m.StepsLeft = b - 1
	jY = Fn8865(m, bE)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		goto dQ
	}
	ev = jY
	goto dO
dP:
	m.G0 = bD + 16
	ex = cx
	goto E
bS:
	if A == 0 {
		goto F
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(A+72))))
	if kc != 0 {
		goto F
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(A+73))))
	if ey == 0 {
		cy = ey
		bM = A
		bN = af
		bO = ae
		bP = e + 16
		goto o
	}
F:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ez = 0
	ag = ez
	bF = base.B2i32(kd&1 == ez)
	goto bT
bU:
	if bF != 0 {
		ah = ag
		bJ = A
		bK = af
		bL = bF
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(af)))
	kf = base.B2i32(bG == 0)
	if bG == 0 {
		ah = ag
		bJ = A
		bK = bG
		bL = kf
		goto h
	}
	kg = *(*int32)(unsafe.Add(a, uint32(A)))
	bH = kg
	aw = bG
	ax = f + 12
	goto bV
bW:
	m.StepsLeft = b - 1
	ki = Fn7464(m, aw, bH, ax)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		h = ag
		i = d
		j = e
		k = bH
		l = aw
		n = ax
		o = t
		p = 13
		goto a
	}
	bI = ki
	goto bX
bY:
	eA = base.B2i32(bI == 0)
	if bI == 0 {
		ah = ag
		bJ = eA
		bK = aw
		bL = ax
		goto h
	}
	kl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eB = kl
	eC = eA
	goto bZ
b0:
	eD = ah
	goto b1
b2:
	eE = e
	goto b3
b4:
	cz = bP + 4
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA != 0 {
		d1 = cz
		e = cA
		bk = bM
		Z = bN
		E = bO
		goto bn
	}
	eF = cz
	eG = cA
	goto b5
b6:
	kp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(kp+12)))
	bQ = kq
	goto b7
b8:
	eH = 0
	ks = m.G1
	if ks == 2 {
		goto dS
	}
	bR = bQ
	eJ = eH
dT:
	kz = m.G1
	if kz == 2 {
		goto dU
	}
	eK = eH
dV:
	kG = m.G1
	if kG == 0 {
		goto dW
	}
	cB = eJ
dX:
	kI = m.G1
	eL = 0
	if base.B2i32(kI == eL)|base.B2i32(eK == eL) != 0 {
		goto dY
	}
	eM = bR
dZ:
	kL = m.G1
	if kL == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	kV = m.G1
	if kV == 1 {
		h = bQ
		i = d
		j = O
		k = F
		l = G
		n = H
		o = I
		p = 14
		goto a
	}
	ay = eO
	goto b9
dS:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 8
	kw = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(eI)))
	ky = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	bR = kx
	eJ = ky
	goto dT
d1:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = 0
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 4
	kR = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bR
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = cB
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 8
	eO = 0
	goto G
dU:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	eK = kF
	goto dV
dW:
	kH = *(*int32)(unsafe.Add(a, _consts[22]))
	cB = kH
	goto dX
dY:
	m.StepsLeft = b - 1
	kJ = Fn3063(m, cB, bR)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		goto d1
	}
	eM = kJ
	goto dZ
d0:
	eO = eM
	goto G
ca:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = kX
	goto cb
cc:
	eP = 0
	kZ = m.G1
	if kZ == 2 {
		goto d2
	}
	cC = bS
	cD = 1828
	bU = ay
	eQ = eP
d3:
	k8 = m.G1
	if k8 == 2 {
		goto d4
	}
	eR = eP
d5:
	lf = m.G1
	if lf == 0 {
		goto d6
	}
	cE = cD
	cF = eQ
d7:
	lh = m.G1
	eS = 0
	if base.B2i32(lh == eS)|base.B2i32(eR == eS) != 0 {
		goto d8
	}
	eT = bU
d9:
	lk = m.G1
	if lk == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lu = m.G1
	if lu == 1 {
		h = bS
		i = d
		j = ay
		k = F
		l = G
		n = H
		o = I
		p = 15
		goto a
	}
	eV = eU
	goto cd
d2:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 16
	k3 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	k5 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	cC = k4
	cD = k5
	bU = k6
	eQ = k7
	goto d3
eb:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = cG
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = cC
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = cF
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 16
	eU = 0
	goto H
d4:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	eR = le
	goto d5
d6:
	lg = m.G0
	az = lg - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cD
	cE = az + 8
	cF = az
	goto d7
d8:
	cG = 0
	m.StepsLeft = b - 1
	li = Fn7479(m, cC, 4158, cG, cE, cG)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		goto eb
	}
	eT = li
	goto d9
ea:
	m.G0 = cF + 16
	eU = eT
	goto H
ce:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(cH+20)))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if !(5 <= uint32(lx)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, lw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, cH)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 16
	m.StepsLeft = b
	return ay
cg:
	e2 = 1
	m.StepsLeft = b - 1
	Fn8601(m, cI, 0, e2)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == e2 {
		h = cI
		i = eW
		j = eX
		k = eY
		l = eZ
		n = e0
		o = e1
		p = 16
		goto a
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fF, fG, fH, fI, fJ, c, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, a4, a5, ci, db, dc, dd, de int32
	var df, dg, dh, a6, di, dj, dk, dl, dm, dn, do, f2, f3, f4, f5, f6 int32
	var f7, f8, dp, f9, ga, cj, ck, a7, aF, a8, gb, dq, gc, dr, ds, dt int32
	var du, dv, dw, w, x, dx, aG, dy, cl, cm, a9, dz, ba, ag, bb, dA int32
	var cn, aH, aI, bc, bd, aJ, gd, dB, ge, dC, ah, dD, r, dE, gf, J int32
	var co, gg, cp, cq, cr, be, dF, bf, gh, dG, dH, K, cs, gi, gj, dI int32
	var L, N, O, B, ct, dJ, cu, cv, cw, cx, ai, bg, gk, dK, dL, aK int32
	var aL, aM, y, aN, aO, gl, C, bh, P, f, Q, bi, R, bj, S, gm int32
	var k, aj, s, dM, dN, gn, dO, dP, cy, dQ, dR, cz, cA, ak, bk, gp int32
	var dS, gq, gr, bl, gs, bm, dT, aP, cB, gt, dU, dV, dW, dX, cC, cD int32
	var cE, cF, cG, gu, dY, dZ, d0, d1, aQ, al, i, D, d2, d3, cH, T int32
	var am, j, z, t, E, cI, an, ao, aR, ap, aS, gv, cJ, gw, l, aq int32
	var d4, d, F, gx, d5, gy, gz, d6, d7, d8, gA, d9, ea, eb, cK, ec int32
	var ed, bn, bo, aT, cL, ee, ef, cM, eg, eh, ei, ej, U, ek, bp, el int32
	var em, en, eo, ep, eq, gB, er, es, et, cN, p, aU, aV, aW, ar, aX int32
	var gC, G, bq, V, g, W, br, X, bs, Y, gD, n, as, Z, eu, ev int32
	var gE, ew, ex, cO, ey, ez, cP, cQ, at, bt, gF, gG, eA, gH, bu, gI int32
	var bv, eB, aY, eC, gJ, eD, eE, eF, eG, A, cR, cS, cT, gK, eH, eI int32
	var eJ, eK, u, aa, gL, o, q, cU, gM, cV, gN, eL, eM, bw, aZ, eN int32
	var cW, cX, eO, bx, a0, by, bz, eP, cY, au, bA, bB, cZ, gO, gP, gQ int32
	var bC, gR, eQ, eR, eS, eT, eU, eV, eW, eX, gS, eY, eZ, v, av, aw int32
	var H, ab, ac, I, ad, gT, bD, bE, c0, gU, c1, e0, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, gV, e1, e2, e3, ax, bN, a1, ae, a2, ay, az, aA int32
	var gW, e4, c2, aB, gX, gY, gZ, bO, g0, e5, e6, e7, e8, e9, fa, fb int32
	var c3, fc, fd, fe, c4, ff, fg, fh, fi, fj, fk, g1, fl, fm, fn, c5 int32
	var fo, fp, bP, fq, fr, fs, ft, bQ, fu, bR, fv, bS, c6, fw, fx, fy int32
	var bT, g2, c7, fz, fA, bU, a3, af, aC, g3, aD, c8, g4, bV, aE, bW int32
	var g5, bX, fB, bY, fC, fD, fE, c9, da, g6, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, g7, g8, g9 int32
	var ha, hb, hc, e, hd, he, hf int32
	h = 0
	fF = m.G1
	if fF == 2 {
		goto x
	}
	a4 = l0
	a5 = l1
	ci = l2
	db = l3
	dc = h
	dd = h
	de = h
	df = h
	dg = h
	dh = h
	a6 = h
	di = h
	dj = h
	dk = h
	dl = h
	dm = h
	dn = h
	do = h
y:
	f2 = m.G1
	if f2 == 2 {
		goto z
	}
	dp = h
A:
	f9 = m.G1
	if f9 == 0 {
		goto B
	}
	ck = dc
	a7 = dd
	aF = dl
	a8 = dm
C:
	gb = m.G1
	if gb == 0 {
		goto D
	}
	ds = ck
	dt = a6
	du = a8
	dv = dn
	dw = do
E:
	w = a4
	x = a5
	dx = ci
	aG = db
	dy = ds
	cl = a7
	cm = de
	a9 = df
	dz = dg
	ba = dh
	ag = dt
	bb = di
	dA = dj
	cn = dk
	aH = aF
	aI = du
	bc = dp
	bd = dv
	aJ = dw
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = m.G1
	if gd == 0 {
		goto G
	}
	cu = dx
	cv = dy
	cw = cl
	cx = a9
	ai = dz
	bg = dA
H:
	gk = m.G1
	if gk == 0 {
		goto I
	}
	dK = cv
	dL = cm
J:
	aK = cu
	aL = dK
	aM = cw
	y = dL
	aN = cx
	aO = cn
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = m.G1
	if gl != 0 {
		goto K
	}
	C = y
L:
	P = aK
	Q = aL
	R = aM
	S = aO
	bh = P
	f = Q
	bi = R
	bj = S
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto M
	}
	cz = bh
	cA = f
	ak = bi
	bk = bj
N:
	gp = m.G1
	dS = 0
	if base.B2i32(gp == dS)|base.B2i32(bc == dS) != 0 {
		goto O
	}
	bl = cz
P:
	gs = m.G1
	if gs == 0 {
		goto Q
	}
	bm = bl
	dT = cA
	aP = ak
	cB = bk
R:
	gt = m.G1
	if gt == 0 {
		goto S
	}
	dV = bm
	dW = dT
	dX = y
T:
	cC = dV
	cD = dW
	cE = aP
	cF = dX
	cG = cB
n:
	gu = m.G1
	if gu == 0 {
		goto U
	}
	dZ = C
	d0 = ba
	d1 = bb
V:
	aQ = w
	al = x
	i = cC
	D = aG
	d2 = cD
	d3 = cE
	cH = cF
	T = dZ
	am = ai
	j = d0
	z = ag
	t = d1
	E = bg
	cI = cG
	an = aH
	ao = aI
	aR = bc
	ap = bd
	aS = aJ
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = m.G1
	if gv != 0 {
		goto X
	}
	cJ = T
Y:
	gw = m.G1
	if gw == 0 {
		goto Z
	}
	eg = cJ
	eh = d3
	ei = cH
	ej = T
	U = t
	ek = cI
aa:
	bp = i
	el = eg
	em = eh
	en = ei
	eo = ej
	ep = j
	eq = ek
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = m.G1
	if gB == 0 {
		goto ac
	}
	es = el
	et = en
	cN = ep
	p = eq
ad:
	aU = bp
	aV = es
	aW = em
	ar = et
	aX = eo
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = m.G1
	if gC != 0 {
		goto ae
	}
	G = ar
af:
	V = aU
	W = aV
	X = aW
	Y = ar
	bq = V
	g = W
	br = X
	bs = Y
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto ag
	}
	cP = bq
	cQ = g
	at = br
	bt = bs
ah:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(aR == 1) != 0 {
		goto ai
	}
	bu = cP
aj:
	gI = m.G1
	if gI == 0 {
		goto ak
	}
	bv = bu
	eB = cQ
	aY = at
	eC = bt
al:
	gJ = m.G1
	if gJ == 0 {
		goto am
	}
	eE = bv
	eF = eB
	eG = eC
an:
	A = eE
	cR = eF
	cS = aY
	cT = eG
o:
	gK = m.G1
	if gK != 0 {
		goto ao
	}
	eH = 0
ap:
	eI = cR
	eJ = cS
	eK = cT
	u = eH
	aa = cN
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	if gL == 0 {
		goto ar
	}
	cY = eI
	au = eJ
	bA = eK
	bB = u
	cZ = aa
as:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(aR == 2) != 0 {
		goto at
	}
	bC = cY
au:
	gR = m.G1
	if gR == 0 {
		goto av
	}
	eQ = A
	eR = bC
	eS = au
	eT = bA
	eU = bB
	eV = cZ
	eW = U
	eX = p
aw:
	gS = m.G1
	if gS == 0 {
		goto ax
	}
	eY = eT
	eZ = eW
ay:
	v = eQ
	av = eR
	aw = eS
	H = eY
	ab = eU
	ac = eV
	I = eZ
	ad = eX
b:
	gT = m.G1
	if gT == 0 {
		goto az
	}
	bF = v
	bG = av
	bH = aw
	bI = H
	bJ = ab
	bK = ac
	bL = I
	bM = ad
h:
	gV = m.G1
	if gV == 0 {
		goto aA
	}
	e2 = bI
	e3 = bK
aB:
	ax = bF
	bN = bG
	a1 = bH
	ae = e2
	a2 = bJ
	ay = e3
	az = bL
	aA = bM
i:
	gW = m.G1
	if gW == 0 {
		goto aC
	}
	c2 = bN
	aB = a1
aD:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(aR == 3) != 0 {
		goto aE
	}
	bO = c2
aF:
	g0 = m.G1
	if g0 == 0 {
		goto aG
	}
	e5 = aQ
	e6 = al
	e7 = D
	e8 = bO
	e9 = aB
	fa = ae
	fb = a2
	c3 = am
	fc = ay
	fd = z
	fe = az
	c4 = E
	ff = aA
	fg = an
	fh = ao
	fi = aR
	fj = ap
	fk = aS
aH:
	g1 = m.G1
	if g1 != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(c4))) = 17179869184
	fl = 6
	fm = 1
	fn = c3
aJ:
	c5 = e6
	fo = e7
	fp = e8
	bP = fl
	fq = fa
	fr = fb
	fs = c3
	ft = fc
	bQ = fd
	fu = fe
	bR = c4
	fv = ff
	bS = fg
	c6 = fh
	fw = fi
	fx = fm
	fy = fk
	bT = fn
aK:
	g2 = m.G1
	if g2 == 0 {
		goto aL
	}
	fA = c6
aM:
	bU = bP
	a3 = bQ
	af = bS
	aC = fA
j:
	g3 = m.G1
	if g3 == 0 {
		goto aN
	}
	bV = a3
	aE = af
	bW = aC
k:
	g5 = m.G1
	if g5 == 0 {
		goto aO
	}
	fE = bV
aP:
	c9 = fE
	da = aE
p:
	g6 = m.G1
	if g6 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 72
	fJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(c)))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = fK
	a5 = f1
	ci = fL
	db = fM
	dc = fN
	dd = fO
	de = fP
	df = fQ
	dg = fR
	dh = fS
	a6 = fT
	di = fV
	dj = fU
	dk = fW
	dl = fX
	dm = fY
	dn = fZ
	do = f0
	goto y
e:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ch
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b5
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b7
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = b8
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b9
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cb
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ce
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cf
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cg
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 72
	m.StepsLeft = b
	return 0
z:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	dp = f8
	goto A
B:
	ga = m.G0
	cj = ga - 16
	m.G0 = cj
	ck = base.B2i32(uint32(a5) <= uint32(a4))
	a7 = 5
	aF = cj
	a8 = cj + 12
	goto C
D:
	if ck != 0 {
		bU = a7
		a3 = a6
		af = aF
		aC = a8
		goto j
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	gc = base.B2i32(dq == 0)
	if dq == 0 {
		bU = a7
		a3 = a6
		af = aF
		aC = a8
		goto j
	}
	dr = 0
	ds = gc
	dt = ci & 1
	du = aF + 12
	dv = dr
	dw = dr - a5
	goto E
G:
	dB = x - w
	if dB < 3 {
		goto q
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ge != 42 {
		goto q
	}
	dC = dB
	ah = 0
	dD = a9
	r = w
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	gf = base.B2i32(dE != 42)
	if dE != 42 {
		L = ah
		N = gf
		O = dD
		B = r
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	co = base.B2i32(J != 47)
	if J != 47 {
		goto aS
	}
	cp = 3
aT:
	cq = base.B2i32(J != 47) | ah
	cr = cp + r
	be = base.B2i32(uint32(cr) < uint32(x))
	if be == 0 {
		goto aU
	}
	dF = r + (cp + aJ)
	bf = cr
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if gh != 47 {
		K = bf
		goto r
	}
	dG = 1
	dH = dF + dG
	if dH != 0 {
		dF = dH
		bf = bf + dG
		goto aV
	}
	K = x
r:
	cs = x - K
	gi = base.B2i32(cs <= 2)
	if cs <= 2 {
		L = cq
		N = gi
		O = be
		B = K
		goto a
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	dI = base.B2i32(gj != 42)
	if dI == 0 {
		dC = cs
		ah = cq
		dD = be
		r = K
		goto aR
	}
	L = cq
	N = dI
	O = be
	B = K
a:
	m.StepsLeft = b - 1
	ct = Fn9848(m, 16)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		bV = ag
		aE = aH
		bW = aI
		goto k
	}
	dJ = L & 1
	*(*uint8)(unsafe.Add(a, uint32(ct+8))) = uint8(dJ)
	cu = base.B2i32(w != B)
	cv = dJ
	cw = N
	cx = O
	ai = B
	bg = ct
	goto H
q:
	L = 0
	N = cl
	O = a9
	B = w
	goto a
aS:
	if dC == 3 {
		L = ah
		N = J
		O = co
		B = r
		goto a
	}
	if J != 42 {
		L = ah
		N = J
		O = co
		B = r
		goto a
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	if gg != 47 {
		L = ah
		N = J
		O = co
		B = r
		goto a
	}
	cp = 4
	goto aT
aU:
	K = cr
	goto r
I:
	if cu != 0 {
		e5 = w
		e6 = x
		e7 = aG
		e8 = cv
		e9 = cw
		fa = cm
		fb = cx
		c3 = ai
		fc = ba
		fd = ag
		fe = bb
		c4 = bg
		ff = cn
		fg = aH
		fh = aI
		fi = bc
		fj = bd
		fk = aJ
		goto aH
	}
	dK = ai
	dL = 0
	goto J
K:
	C = aN
	goto L
M:
	k = f + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	s = aj - 91
	switch s {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2, 34:
		goto aY
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33:
		dR = aj
		goto s
	case 32:
		goto aZ
	default:
	}
	if aj != 0 {
		goto a0
	}
	cC = f
	cD = aj
	cE = f
	cF = y
	cG = s
	goto n
s:
	cz = k
	cA = dR
	ak = f
	bk = s
	goto N
a0:
	dQ = base.B2i32(aj == 47)
	if aj == 47 {
		bm = k
		dT = dQ
		aP = f
		cB = s
		goto R
	}
	dR = dQ
	goto s
aX:
	if ag != 0 {
		P = k
		Q = k
		R = f
		S = s
		bh = P
		f = Q
		bi = R
		bj = S
		goto f
	}
	dP = f + 2
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if cy != 0 {
		P = k
		Q = dP
		R = cy
		S = s
		bh = P
		f = Q
		bi = R
		bj = S
		goto f
	}
	cC = k
	cD = dP
	cE = cy
	cF = y
	cG = s
	goto n
aZ:
	aK = k
	aL = k
	aM = f
	y = 1
	aN = C
	aO = s
	goto c
aY:
	aK = k
	aL = k
	aM = f
	y = 0
	aN = C
	aO = s
	goto c
aW:
	dM = 1
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f+dM))))
	gn = base.B2i32(dN == 93)
	if dN == 93 {
		goto a1
	}
	dO = k
a2:
	aK = k
	aL = dO
	aM = gn
	y = dM
	aN = C
	aO = s
	goto c
a1:
	dO = f + 2
	goto a2
O:
	m.StepsLeft = b - 1
	gq = Fn3608(m, ak, x, aG)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		bZ = w
		b0 = x
		b1 = cz
		b2 = aG
		b3 = cA
		b4 = ak
		b5 = y
		b6 = C
		b7 = ai
		b8 = ba
		b9 = ag
		ca = bb
		cb = bg
		cc = bk
		cd = aH
		ce = aI
		cf = bd
		cg = aJ
		ch = 0
		goto e
	}
	bl = gq
	goto P
Q:
	P = bl
	Q = bl + ak
	R = ak
	S = bk
	bh = P
	f = Q
	bi = R
	bj = S
	goto f
S:
	dU = 1
	if C != 0 {
		aK = aP
		aL = bm
		aM = aP
		y = dU
		aN = C
		aO = cB
		goto c
	}
	dV = aP
	dW = bm
	dX = dU
	goto T
U:
	dY = 0
	dZ = ai
	d0 = dY
	d1 = dY
	goto V
X:
	cJ = d2
	goto Y
Z:
	l = cJ
	aq = cH
	d4 = cI
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(l) {
		bn = T
		bo = d4
		goto t
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = base.B2i32(d == 92)
	if F == 0 {
		goto a4
	}
	ea = 0
	eb = base.B2i32(z == ea)
	if eb == ea {
		goto a5
	}
	cK = 2
	ec = l + cK
	ed = base.B2i32(uint32(i) <= uint32(l+1))
	if uint32(i) <= uint32(l+1) {
		l = ec
		aq = cK
		d4 = ed
		goto a3
	}
	ax = i
	bN = ec
	a1 = l
	ae = cK
	a2 = T
	ay = j
	az = t
	aA = ed
	goto i
t:
	aT = base.B2i32(t != 0)
	if j != 0 {
		goto a6
	}
	cL = aT
a7:
	ee = 0
	ef = base.B2i32(j|ap == ee)
	if ef == ee {
		goto a8
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cM == 0 {
		goto a9
	}
	eg = cM
	eh = aT
	ei = aq
	ej = bn
	U = cL
	ek = bo
	goto aa
a4:
	if d <= 62 {
		goto ba
	}
	gy = base.B2i32(d == 63)
	if d == 63 {
		bF = i
		bG = d
		bH = l
		bI = aq
		bJ = gy
		bK = j
		bL = t
		bM = F
		goto h
	}
	gz = base.B2i32(d == 91)
	if d == 91 {
		bF = i
		bG = d
		bH = l
		bI = aq
		bJ = gz
		bK = j
		bL = t
		bM = F
		goto h
	}
	d6 = base.B2i32(d == 123)
	if d == 123 {
		eQ = i
		eR = d
		eS = l
		eT = aq
		eU = d6
		eV = j
		eW = t
		eX = F
		goto aw
	}
	d7 = d6
bb:
	d8 = 1
	gA = base.B2i32(uint32(base.I32_extend8_s(d&223)-91) < 4294967270)
	if uint32(base.I32_extend8_s(d&223)-91) < 4294967270 {
		goto bc
	}
	d9 = d8
bd:
	ax = i
	bN = gA
	a1 = l
	ae = d8
	a2 = d7
	ay = j
	az = d9
	aA = F
	goto i
ba:
	gx = base.B2i32(d == 0)
	if d == 0 {
		bn = gx
		bo = F
		goto t
	}
	d5 = base.B2i32(d != 42)
	if d != 42 {
		d7 = d5
		goto bb
	}
	bF = i
	bG = d
	bH = l
	bI = aq
	bJ = d5
	bK = j
	bL = t
	bM = F
	goto h
bc:
	d9 = t
	goto bd
a5:
	ax = i
	bN = eb
	a1 = T
	ae = 1
	a2 = T
	ay = j
	az = t
	aA = F
	goto i
a6:
	cL = 3
	goto a7
a8:
	v = i
	av = ef
	aw = aT
	H = base.B2i32(j != 0)
	ab = bn
	ac = j
	I = cL
	ad = bo
	goto b
a9:
	v = i
	av = cM
	aw = aT
	H = 0
	ab = bn
	ac = j
	I = aT
	ad = bo
	goto b
ac:
	er = bp + 1
	es = er
	et = 0
	cN = er
	p = bp
	goto ad
ae:
	G = aX
	goto af
ag:
	n = g + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Z = as - 91
	switch Z {
	case 0:
		goto be
	case 1:
		goto bf
	case 2, 34:
		goto bg
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33:
		ez = as
		goto u
	case 32:
		goto bh
	default:
	}
	if as != 0 {
		goto bi
	}
	A = g
	cR = as
	cS = g
	cT = Z
	goto o
u:
	cP = n
	cQ = ez
	at = g
	bt = Z
	goto ah
bi:
	ey = base.B2i32(as == 47)
	if as == 47 {
		bv = n
		eB = ey
		aY = g
		eC = Z
		goto al
	}
	ez = ey
	goto u
bf:
	if z != 0 {
		V = n
		W = n
		X = g
		Y = Z
		bq = V
		g = W
		br = X
		bs = Y
		goto g
	}
	ex = g + 2
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if cO != 0 {
		V = n
		W = ex
		X = cO
		Y = Z
		bq = V
		g = W
		br = X
		bs = Y
		goto g
	}
	A = n
	cR = ex
	cS = cO
	cT = Z
	goto o
bh:
	aU = n
	aV = n
	aW = g
	ar = 1
	aX = G
	goto d
bg:
	aU = n
	aV = n
	aW = g
	ar = 0
	aX = G
	goto d
be:
	eu = 1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(g+eu))))
	gE = base.B2i32(ev == 93)
	if ev == 93 {
		goto bj
	}
	ew = n
bk:
	aU = n
	aV = ew
	aW = gE
	ar = eu
	aX = G
	goto d
bj:
	ew = g + 2
	goto bk
ai:
	m.StepsLeft = b - 1
	gG = Fn3608(m, at, al, D)
	a = m.M
	b = m.StepsLeft
	eA = 1
	gH = m.G1
	if gH == eA {
		bZ = aQ
		b0 = al
		b1 = cP
		b2 = D
		b3 = cQ
		b4 = at
		b5 = bt
		b6 = G
		b7 = am
		b8 = cN
		b9 = z
		ca = U
		cb = E
		cc = p
		cd = an
		ce = ao
		cf = ap
		cg = aS
		ch = eA
		goto e
	}
	bu = gG
	goto aj
ak:
	V = bu
	W = bu + at
	X = at
	Y = bt
	bq = V
	g = W
	br = X
	bs = Y
	goto g
am:
	eD = 1
	if G != 0 {
		aU = aY
		aV = bv
		aW = aY
		ar = eD
		aX = G
		goto d
	}
	eE = aY
	eF = bv
	eG = eD
	goto an
ao:
	eH = G
	goto ap
ar:
	o = aa
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A) <= uint32(o) {
		bw = aa
		goto v
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q != 92 {
		goto bm
	}
	if z != 0 {
		goto bn
	}
	eM = 2
	if uint32(A) <= uint32(o+1) {
		o = o + eM
		goto bl
	}
	bx = o
	a0 = eM
	by = u
	bz = aa
l:
	eP = bx + a0
	cY = eP
	au = eP - 1
	bA = a0
	bB = by
	cZ = bz
	goto as
m:
	eO = 1
	bx = o
	a0 = eO
	by = eO
	bz = cX
	goto l
bo:
	v = p
	av = gN
	aw = o
	H = 0
	ab = u
	ac = cV
	I = U
	ad = p
	goto b
v:
	aZ = 0
	eN = base.B2i32(u == aZ)
	if eN == aZ {
		goto bp
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cW != 0 {
		bp = A
		el = cW
		em = o
		en = aZ
		eo = u
		ep = bw
		eq = p
		goto ab
	}
	v = p
	av = cW
	aw = o
	H = aZ
	ab = u
	ac = bw
	I = U
	ad = p
	goto b
bm:
	if q <= 62 {
		goto bq
	}
	gM = base.B2i32(q == 63)
	if q == 63 {
		cX = gM
		goto m
	}
	cV = base.B2i32(q == 91)
	if q == 91 {
		cX = cV
		goto m
	}
	gN = base.B2i32(q == 123)
	if q == 123 {
		goto bo
	}
	eL = cV
br:
	bx = o
	a0 = 1
	by = u
	bz = eL
	goto l
bq:
	cU = base.B2i32(q == 0)
	if q == 0 {
		bw = cU
		goto v
	}
	if q != 42 {
		eL = cU
		goto br
	}
	cX = cU
	goto m
bn:
	bx = aa
	a0 = 1
	by = u
	bz = aa
	goto l
bp:
	v = p
	av = eN
	aw = o
	H = aZ
	ab = u
	ac = bw
	I = U
	ad = p
	goto b
at:
	m.StepsLeft = b - 1
	gP = Fn3608(m, au, A, D)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		bZ = aQ
		b0 = al
		b1 = A
		b2 = D
		b3 = cY
		b4 = au
		b5 = bA
		b6 = bB
		b7 = am
		b8 = cZ
		b9 = z
		ca = U
		cb = E
		cc = p
		cd = an
		ce = ao
		cf = ap
		cg = aS
		ch = 2
		goto e
	}
	bC = gP
	goto au
av:
	eI = bC
	eJ = au
	eK = bA
	u = bB
	aa = bC + au
	goto aq
ax:
	eY = 1
	eZ = 2
	goto ay
az:
	bD = v - am
	m.StepsLeft = b - 1
	bE = Fn9848(m, bD+1)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto bs
	}
	if aQ == v {
		goto w
	}
	if bD == 0 {
		goto w
	}
	base.MemoryCopy(m, bE, am, bD)
w:
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if H != 0 {
		goto bt
	}
	c0 = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(E+4))) = c0
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(bD+bE))) = uint8(gU)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if c1 != 0 {
		goto bv
	}
	e0 = 5
bw:
	c5 = al
	fo = D
	fp = c1
	bP = e0
	fq = H
	fr = ab
	fs = c0
	ft = ac
	bQ = z
	fu = I
	bR = E
	fv = ad
	bS = an
	c6 = ao
	fw = aR
	fx = ap
	fy = aS
	bT = v + base.B2i32(c1 != 0)
	goto aK
bs:
	m.StepsLeft = b - 1
	Fn9849(m, E)
	a = m.M
	b = m.StepsLeft
	bV = z
	aE = an
	bW = ao
	goto k
bt:
	c0 = I
	goto bu
bv:
	e0 = 6
	goto bw
aA:
	e1 = 1
	e2 = e1
	e3 = e1
	goto aB
aC:
	e4 = a1 + ae
	c2 = e4
	aB = e4 - 1
	goto aD
aE:
	m.StepsLeft = b - 1
	gY = Fn3608(m, aB, ax, D)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		bZ = aQ
		b0 = al
		b1 = ax
		b2 = D
		b3 = c2
		b4 = aB
		b5 = ae
		b6 = a2
		b7 = am
		b8 = ay
		b9 = z
		ca = az
		cb = E
		cc = aA
		cd = an
		ce = ao
		cf = ap
		cg = aS
		ch = 3
		goto e
	}
	bO = gY
	goto aF
aG:
	i = ax
	d2 = bO
	d3 = aB
	cH = ae
	T = bO + aB
	j = ay
	t = az
	cI = aA
	goto W
aI:
	fl = e9
	fm = fj
	fn = e5
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(c6))) = bR
	c7 = bR + 12
	if uint32(c5) <= uint32(bT) {
		bU = bP
		a3 = bQ
		af = bS
		aC = c7
		goto j
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if fz != 0 {
		w = bT
		x = c5
		dx = fz
		aG = fo
		dy = fp
		cl = bP
		cm = fq
		a9 = fr
		dz = fs
		ba = ft
		ag = bQ
		bb = fu
		dA = bR
		cn = fv
		aH = bS
		aI = c7
		bc = fw
		bd = fx
		aJ = fy
		goto F
	}
	fA = c7
	goto aM
aN:
	m.StepsLeft = b - 1
	aD = Fn9848(m, 16)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		bV = a3
		aE = af
		bW = aC
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = c8
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = bU
	*(*uint8)(unsafe.Add(a, uint32(aD+8))) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = c8
	g4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	c9 = g4
	da = af
	goto p
aO:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	fB = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if fB == bX {
		c9 = bX
		da = aE
		goto p
	}
	bY = fB
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	fD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if fD != 0 {
		goto by
	}
bz:
	m.StepsLeft = b - 1
	Fn9849(m, bY)
	a = m.M
	b = m.StepsLeft
	if fC != 0 {
		bY = fC
		goto bx
	}
	fE = bX
	goto aP
by:
	m.StepsLeft = b - 1
	Fn9849(m, fD)
	a = m.M
	b = m.StepsLeft
	goto bz
aQ:
	m.G0 = da + 16
	m.StepsLeft = b
	return c9
}
func Fn4498(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, gz, gA, gB, gC, gD, d, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, f, eE, dz, eF, dA, eG, cH, dB, ax, ay, az, aA, aB, aC, dC int32
	var dD, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, g4, g5, g6, g7, g8 int32
	var g9, ha, aN, hb, eH, hc, eI, bD, bE, i, hd, aV, aW, eJ, bF, dE int32
	var dF, dG, eK, eL, eM, cI, he, dH, eN, dI, dJ, hf, cJ, eO, bG, dK int32
	var dL, dM, eP, eQ, eR, cK, hg, dN, eS, dO, dP, hh, cL, eT, bH, dQ int32
	var dR, dS, eU, eV, eW, cM, hi, dT, eX, dU, dV, hj, cN, eY, bI, dW int32
	var dX, dY, eZ, e0, e1, cO, hk, e2, e3, dZ, d0, hl, bJ, e4, bK, d1 int32
	var d2, d3, e5, e6, cP, hm, e7, d4, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, g, fo, fp, d5, bL, bM, bN, cQ int32
	var af, bO, t, j, d6, bP, bQ, o, p, k, d7, bR, q, bS, r, s int32
	var fq, bT, bU, hn, fr, fs, cR, aX, l, ho, cS, aY, bV, d8, d9, ft int32
	var hp, fu, fv, fw, fx, u, v, w, fy, ea, eb, cT, ec, aZ, h, x int32
	var a0, a1, bW, a2, a3, hq, hr, cU, hs, ht, hu, hv, hw, a4, bX, cV int32
	var bY, hx, a5, fz, ed, hy, fA, fB, fC, fD, fE, D, aO, aP, fF, fG int32
	var ee, fH, ef, fI, fJ, fK, hz, fL, fM, fN, fO, fP, aQ, a6, cW, eg int32
	var fQ, eh, ei, hA, fR, ej, cX, hB, fS, a7, ag, a8, fT, ek, cY, hC int32
	var cZ, hD, bZ, hE, el, hF, em, en, hG, hH, fU, b0, c0, b1, b2, hI int32
	var fV, hJ, hK, c1, hL, hM, fW, ah, c2, aR, aS, hN, eo, fX, ep, fY int32
	var c3, c4, hO, fZ, c5, f0, f1, eq, c6, c7, b3, c8, hP, f2, f3, c9 int32
	var f4, er, es, et, eu, hQ, ev, ai, a9, f5, aT, ba, y, z, A, B int32
	var C, hR, hS, da, n, hT, f6, hU, f7, hV, f8, f9, ga, aj, gb, b4 int32
	var gc, hW, ew, hX, gd, ge, gf, db, ex, dc, hY, dd, hZ, h0, gg, de int32
	var b5, b6, b7, h1, h2, gh, h3, df, h4, h5, gi, ey, b8, bb, b9, h6 int32
	var dg, gj, ez, eA, h7, dh, aU, di, E, ak, h8, gk, ca, dj, h9, ia int32
	var cb, ib, ic, id, dk, ie, gl, eB, cc, ig, eC, ih, dl, cd, ii, ij int32
	var ik, dm, il, gm, am, an, ao, ap, aq, ar, as, at, au, av, aw, im int32
	var gn, dn, in, gp, gq, gr, gs, gt, do, dp, dq, dr, ds, ce, dt, du int32
	var dv, dw, dx, io, cf, eD, gu, gv, F, al, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, ip, dy, gw, gx, gy, iq, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, ir, is, it, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, iu, iv, iw, ix, iy, iz, e, iA, iB, iC int32
	var iD, iE int64
	c = 0
	gz = m.G1
	if gz == 2 {
		goto h
	}
	f = l0
	eE = c
	dz = c
	eF = c
	dA = c
	eG = c
	cH = c
	dB = c
	ax = c
	ay = c
	az = c
	aA = c
	aB = c
	aC = c
	dC = c
	dD = c
	aD = c
	aE = c
	aF = c
	aG = c
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
i:
	g4 = m.G1
	if g4 == 2 {
		goto j
	}
	aN = c
k:
	hb = m.G1
	if hb == 0 {
		goto l
	}
	bD = eE
	bE = eF
	i = eG
m:
	hd = m.G1
	if hd == 0 {
		goto n
	}
	fa = bD
	fb = dz
	fc = bE
	fd = dA
	fe = cH
	ff = dB
	fg = ax
	fh = az
	fi = dC
	fj = dD
	fk = aD
	fl = aG
	fm = aI
	fn = aJ
o:
	g = f
	fo = fa
	fp = fb
	d5 = fc
	bL = fd
	bM = i
	bN = fe
	cQ = ff
	af = fg
	bO = ay
	t = aN
	j = fh
	d6 = aA
	bP = aB
	bQ = aC
	o = fi
	p = fj
	k = fk
	d7 = aE
	bR = aF
	q = fl
	bS = aH
	r = fm
	s = fn
	fq = aK
	bT = aL
	bU = aM
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = m.G1
	if hn == 0 {
		goto q
	}
	cR = fo
	aX = fp
	l = fq
r:
	ho = m.G1
	if ho == 0 {
		goto s
	}
	fu = cR
	fv = d5
	fw = cQ
	fx = bO
	u = d6
	v = d7
	w = bS
t:
	fy = fu
	ea = aX
	eb = fv
	cT = bL
	ec = bM
	aZ = bN
	h = fw
	x = fx
	a0 = bP
	a1 = bQ
	bW = bR
	a2 = bT
	a3 = bU
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if hq == 0 {
		goto v
	}
	cU = fy
w:
	hs = m.G1
	if hs == 0 {
		goto x
	}
	a4 = cU
	bX = ea
	cV = eb
	bY = ec
y:
	hx = m.G1
	if hx == 0 {
		goto z
	}
	fC = a4
	fD = cV
	fE = cT
	D = bW
	aO = a2
	aP = a3
A:
	fF = fC
	fG = bX
	ee = fD
	fH = fE
	ef = bY
	fI = aZ
	fJ = a0
	fK = a1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = m.G1
	if hz == 0 {
		goto C
	}
	fM = fF
	fN = fH
	fO = fJ
D:
	fP = fM
	aQ = fG
	a6 = ee
	cW = fN
	eg = ef
	fQ = fI
	eh = fO
	ei = fK
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = m.G1
	if hA == 0 {
		goto F
	}
	ej = fP
	cX = fQ
G:
	hB = m.G1
	if hB == 0 {
		goto H
	}
	fS = cW
I:
	a7 = ej
	ag = fS
	a8 = eg
	fT = cX
	ek = eh
	cY = ei
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = m.G1
	if hC != 0 {
		goto K
	}
	cZ = base.B2i32(a7&1 == 0)
L:
	hD = m.G1
	if hD == 0 {
		goto M
	}
	b0 = a8
	c0 = cZ
	b1 = ek
	b2 = cY
N:
	hI = m.G1
	fV = 0
	if base.B2i32(hI == fV)|base.B2i32(t == fV) != 0 {
		goto O
	}
	c1 = c0
P:
	hL = m.G1
	if hL == 0 {
		goto Q
	}
	fW = b0
R:
	ah = fW
	c2 = c1
	aR = b1
	aS = b2
e:
	hN = m.G1
	if hN == 0 {
		goto S
	}
	fY = a7
	c3 = ag
	c4 = c2
T:
	hO = m.G1
	if hO == 0 {
		goto U
	}
	f1 = fY
	eq = c3
	c6 = ah
	c7 = c4
	b3 = aR
	c8 = aS
V:
	hP = m.G1
	if hP == 0 {
		goto W
	}
	er = f1
	es = aQ
	et = a6
	eu = eq
X:
	hQ = m.G1
	if hQ == 0 {
		am = er
		an = es
		ao = et
		ap = eu
		aq = c6
		ar = c7
		as = b3
		at = c8
		au = D
		av = aO
		aw = aP
		goto b
	}
	ev = er
	ai = es
	a9 = et
	f5 = eu
	aT = c6
	ba = c7
	y = b3
	z = c8
	A = D
	B = aO
	C = aP
Y:
	hR = m.G1
	if hR == 0 {
		goto Z
	}
	da = ev
	n = f5
aa:
	hT = m.G1
	if hT == 0 {
		goto ab
	}
	f9 = da
ac:
	ga = f9
	aj = ai
	gb = a9
	b4 = aT
	gc = ba
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = m.G1
	if hW == 0 {
		goto ae
	}
	db = ga
	ex = gb
	dc = gc
af:
	hY = m.G1
	if hY == 0 {
		goto ag
	}
	de = db
	b5 = ex
	b6 = b4
	b7 = dc
ah:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(t == 1) != 0 {
		goto ai
	}
	df = de
aj:
	h4 = m.G1
	if h4 == 0 {
		goto ak
	}
	gi = b6
al:
	ey = df
	b8 = b5
	bb = gi
	b9 = b7
g:
	h6 = m.G1
	if h6 == 0 {
		goto am
	}
	ez = ey
	eA = aj
an:
	h7 = m.G1
	if h7 == 0 {
		am = ez
		an = eA
		ao = b8
		ap = n
		aq = bb
		ar = b9
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	dh = ez
	aU = eA
	di = b8
	E = bb
	ak = b9
f:
	h8 = m.G1
	if h8 == 0 {
		goto ao
	}
	ca = dh
	dj = di
ap:
	h9 = m.G1
	if h9 == 0 {
		goto aq
	}
	cb = dj
ar:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(t == 2) != 0 {
		goto as
	}
	dk = ca
at:
	ie = m.G1
	if dk != 0 {
		goto au
	}
	gl = 1
av:
	if gl == 0 {
		F = g
		al = dk
		G = aU
		H = cb
		I = n
		J = E
		K = ak
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	eB = dk
	cc = cb
aw:
	ig = m.G1
	if ig == 0 {
		goto ax
	}
	dl = eB
	cd = aU
ay:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(t == 3) != 0 {
		goto az
	}
	dm = dl
aA:
	il = m.G1
	if dm != 0 {
		goto aB
	}
	gm = 1
aC:
	if gm == 0 {
		F = g
		al = dm
		G = cd
		H = cc
		I = n
		J = E
		K = ak
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	am = dm
	an = cd
	ao = cc
	ap = n
	aq = E
	ar = ak
	as = y
	at = z
	au = A
	av = B
	aw = C
b:
	im = m.G1
	if im == 0 {
		goto aD
	}
	gq = an
	gr = ao
	gs = h
aE:
	gt = am
	do = gq
	dp = gr
	dq = ap
	dr = aq
	ds = ar
	ce = gs
	dt = as
	du = at
	dv = au
	dw = av
	dx = aw
aF:
	io = m.G1
	if io == 0 {
		goto aG
	}
	gu = gt
	gv = x
aH:
	F = g
	al = gu
	G = do
	H = dp
	I = dq
	J = dr
	K = ds
	L = ce
	N = gv
	O = t
	P = j
	Q = u
	R = dt
	S = du
	T = o
	U = p
	V = k
	W = v
	X = dv
	Y = q
	Z = w
	aa = r
	ab = s
	ac = l
	ad = dw
	ae = dx
a:
	ip = m.G1
	if ip == 0 {
		goto aI
	}
	gx = al
	gy = af
aJ:
	iq = m.G1
	if iq == 0 {
		goto aK
	}
	bc = F
	bd = gx
	be = G
	bf = H
	bg = I
	bh = J
	bi = K
	bj = L
	bk = gy
	bl = N
	bm = O
	bn = P
	bo = Q
	bp = R
	bq = S
	br = T
	bs = U
	bt = V
	bu = W
	bv = X
	bw = Y
	bx = Z
	by = aa
	bz = ab
	bA = ac
	bB = ad
	bC = ae
c:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(bm == 4) != 0 {
		goto aL
	}
aM:
	it = m.G1
	if it == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 104
	gD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	gR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gT = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gU = *(*int32)(unsafe.Add(a, uint32(d)+68))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+76))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+80))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+84))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = gE
	eE = g3
	dz = gG
	eF = gF
	dA = gH
	eG = gI
	cH = gK
	dB = gJ
	ax = gL
	ay = gO
	az = gM
	aA = gN
	aB = gP
	aC = gQ
	dC = gR
	dD = gS
	aD = gT
	aE = gV
	aF = gX
	aG = gU
	aH = gW
	aI = gY
	aJ = gZ
	aK = g0
	aL = g1
	aM = g2
	goto i
d:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = cG
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cq
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cr
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cp
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cs
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ct
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cv
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cw
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cz
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cA
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cy
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = cC
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cD
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = cF
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 104
	m.StepsLeft = b
	return 0
j:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	aN = ha
	goto k
l:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	hc = *(*int32)(unsafe.Add(a, uint32(eH+104)))
	m.StepsLeft = b - 1
	eI = Fn9848(m, hc<<2)
	a = m.M
	b = m.StepsLeft
	bD = base.B2i32(eI == 0)
	bE = eI
	i = eH
	goto m
n:
	if bD != 0 {
		bc = f
		bd = bD
		be = dz
		bf = bE
		bg = dA
		bh = i
		bi = cH
		bj = dB
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = dC
		bs = dD
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	aV = f + 40
	aW = f + 20
	eJ = 0
	bF = i + 80
	dE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dE != bF {
		goto aO
	}
	dH = bD
	eN = dE
	dI = eJ
	dJ = cH
aP:
	*(*int32)(unsafe.Add(a, uint32(aV))) = dI
	*(*int32)(unsafe.Add(a, uint32(aW))) = bE
	hf = *(*int32)(unsafe.Add(a, uint32(i+192)))
	m.StepsLeft = b - 1
	cJ = Fn9848(m, hf<<2)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		bc = f
		bd = dH
		be = eN
		bf = cJ
		bg = dI
		bh = i
		bi = dJ
		bj = bF
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eO = 0
	bG = i + 168
	dK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dK != bG {
		goto aQ
	}
	dN = dH
	eS = dK
	dO = eO
	dP = dJ
aR:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = dO
	*(*int32)(unsafe.Add(a, uint32(f+24))) = cJ
	hh = *(*int32)(unsafe.Add(a, uint32(i+280)))
	m.StepsLeft = b - 1
	cL = Fn9848(m, hh<<2)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		bc = f
		bd = dN
		be = eS
		bf = cL
		bg = dO
		bh = i
		bi = dP
		bj = bG
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eT = 0
	bH = i + 256
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dQ != bH {
		goto aS
	}
	dT = dN
	eX = dQ
	dU = eT
	dV = dP
aT:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = dU
	*(*int32)(unsafe.Add(a, uint32(f+28))) = cL
	hj = *(*int32)(unsafe.Add(a, uint32(i+368)))
	m.StepsLeft = b - 1
	cN = Fn9848(m, hj<<2)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		bc = f
		bd = dT
		be = eX
		bf = cN
		bg = dU
		bh = i
		bi = dV
		bj = bH
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eY = 0
	bI = i + 344
	dW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dW != bI {
		goto aU
	}
	e2 = dT
	e3 = dW
	dZ = eY
	d0 = dV
aV:
	*(*int32)(unsafe.Add(a, uint32(f+52))) = dZ
	*(*int32)(unsafe.Add(a, uint32(f+32))) = cN
	hl = *(*int32)(unsafe.Add(a, uint32(i+456)))
	m.StepsLeft = b - 1
	bJ = Fn9848(m, hl<<2)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		bc = f
		bd = e2
		be = e3
		bf = bJ
		bg = dZ
		bh = i
		bi = d0
		bj = bI
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	e4 = 0
	bK = i + 432
	d1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if d1 != bK {
		goto aW
	}
	e7 = d1
	d4 = e4
	e8 = d0
aX:
	*(*int32)(unsafe.Add(a, uint32(f+56))) = d4
	e9 = f + 36
	*(*int32)(unsafe.Add(a, uint32(e9))) = bJ
	fa = e9
	fb = e7
	fc = bJ
	fd = d4
	fe = e8
	ff = bK
	fg = 0
	fh = f + 8
	fi = aV
	fj = aW
	fk = i + 1340
	fl = f + 12
	fm = i + 24
	fn = f + 6
	goto o
aO:
	dF = bE
	dG = dE
	eK = eJ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG - 52
	eL = dF + 4
	eM = eK + 1
	cI = *(*int32)(unsafe.Add(a, uint32(dG)))
	he = base.B2i32(bF != cI)
	if bF != cI {
		dF = eL
		dG = cI
		eK = eM
		goto aY
	}
	dH = eL
	eN = cI
	dI = eM
	dJ = he
	goto aP
aQ:
	dL = cJ
	dM = dK
	eP = eO
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM - 52
	eQ = dL + 4
	eR = eP + 1
	cK = *(*int32)(unsafe.Add(a, uint32(dM)))
	hg = base.B2i32(bG != cK)
	if bG != cK {
		dL = eQ
		dM = cK
		eP = eR
		goto aZ
	}
	dN = eQ
	eS = cK
	dO = eR
	dP = hg
	goto aR
aS:
	dR = cL
	dS = dQ
	eU = eT
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS - 52
	eV = dR + 4
	eW = eU + 1
	cM = *(*int32)(unsafe.Add(a, uint32(dS)))
	hi = base.B2i32(bH != cM)
	if bH != cM {
		dR = eV
		dS = cM
		eU = eW
		goto a0
	}
	dT = eV
	eX = cM
	dU = eW
	dV = hi
	goto aT
aU:
	dX = cN
	dY = dW
	eZ = eY
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY - 52
	e0 = dX + 4
	e1 = eZ + 1
	cO = *(*int32)(unsafe.Add(a, uint32(dY)))
	hk = base.B2i32(bI != cO)
	if bI != cO {
		dX = e0
		dY = cO
		eZ = e1
		goto a1
	}
	e2 = e0
	e3 = cO
	dZ = e1
	d0 = hk
	goto aV
aW:
	d2 = bJ
	d3 = d1
	e5 = e4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3 - 52
	e6 = e5 + 1
	cP = *(*int32)(unsafe.Add(a, uint32(d3)))
	hm = base.B2i32(bK != cP)
	if bK != cP {
		d2 = d2 + 4
		d3 = cP
		e5 = e6
		goto a2
	}
	e7 = cP
	d4 = e6
	e8 = hm
	goto aX
q:
	fr = af << 2
	fs = *(*int32)(unsafe.Add(a, uint32(o+fr)))
	cR = base.B2i32(fs == 0)
	aX = fr
	l = fs
	goto r
s:
	if cR != 0 {
		F = g
		al = cR
		G = aX
		H = d5
		I = bL
		J = bM
		K = bN
		L = cQ
		N = bO
		O = t
		P = j
		Q = d6
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = d7
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	cS = r + af*88
	aY = cS + 56
	bV = *(*int32)(unsafe.Add(a, uint32(aY)))
	d8 = base.B2i32(bV == aY)
	if bV == aY {
		F = g
		al = bV
		G = aX
		H = d8
		I = bL
		J = bM
		K = bN
		L = cQ
		N = bO
		O = t
		P = j
		Q = cS
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = aY
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	d9 = bV - 52
	if d9 == 0 {
		F = g
		al = bV
		G = aX
		H = d8
		I = bL
		J = bM
		K = bN
		L = d9
		N = bO
		O = t
		P = j
		Q = cS
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = aY
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	ft = aX + p
	hp = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = ft
	fv = d8
	fw = d9
	fx = 0
	u = cS
	v = aY
	w = hp
	goto t
v:
	hr = *(*int32)(unsafe.Add(a, uint32(w+x<<2)))
	cU = base.B2i32(h != hr)
	goto w
x:
	if cU != 0 {
		gt = cU
		do = ea
		dp = eb
		dq = cT
		dr = ec
		ds = aZ
		ce = h
		dt = a0
		du = a1
		dv = bW
		dw = a2
		dx = a3
		goto aF
	}
	ht = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	hu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(h+18))))
	a4 = hw
	bX = hu
	cV = base.B2i32(hv != 1)
	bY = ht
	goto y
z:
	if cV != 0 {
		ev = a4
		ai = bX
		a9 = cV
		f5 = cT
		aT = bY
		ba = aZ
		y = a0
		z = a1
		A = bW
		B = a2
		C = a3
		goto Y
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+28))))
	fz = base.B2i32(a5&16 == 0)
	if a5&16 == 0 {
		am = a4
		an = bX
		ao = fz
		ap = a5
		aq = bY
		ar = aZ
		as = a0
		at = a1
		au = bW
		av = a2
		aw = a3
		goto b
	}
	ed = int32(uint32(a4+31) >> 5)
	if ed == 0 {
		am = a4
		an = bX
		ao = fz
		ap = a5
		aq = bY
		ar = aZ
		as = a0
		at = a1
		au = ed
		av = a2
		aw = a3
		goto b
	}
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	fA = 0
	fB = base.B2i32(hy != fA)
	fC = fB
	fD = fA
	fE = a5
	D = ed
	aO = a5 & fB
	aP = h + 1340
	goto A
C:
	fL = base.I32_extend16_s(ef)
	fM = fL
	fN = aP + ee<<2
	fO = fL << 5
	goto D
F:
	fR = *(*int32)(unsafe.Add(a, uint32(cW)))
	ej = fR
	cX = base.B2i32(fR == 0)
	goto G
H:
	if cX != 0 {
		f1 = ej
		eq = cW
		c6 = eg
		c7 = cX
		b3 = eh
		c8 = ei
		goto V
	}
	fS = aQ
	goto I
K:
	cZ = fT
	goto L
M:
	if cZ != 0 {
		ah = a8
		c2 = cZ
		aR = ek
		aS = cY
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	hE = base.B2i32(bZ == 0)
	if bZ == 0 {
		ah = a8
		c2 = hE
		aR = bZ
		aS = cY
		goto e
	}
	if aO != 0 {
		goto a3
	}
a4:
	hH = *(*int32)(unsafe.Add(a, uint32(g+16)))
	fU = base.I32_extend16_s(a8)
	b0 = fU
	c0 = fU + ag
	b1 = bZ
	b2 = hH
	goto N
a3:
	el = *(*int32)(unsafe.Add(a, uint32(ag&-65536)))
	iD = *(*int64)(unsafe.Add(a, uint32(el+8)))
	hF = *(*int32)(unsafe.Add(a, uint32(el+4)))
	em = base.I32_wrap_i64(int64(uint64(iD*base.I64_extend_i32_u(ag-hF)) >> 48))
	en = *(*int32)(unsafe.Add(a, uint32(el+int32(uint32(em)>>3)&8188+316)))
	hG = base.B2i32(int32(uint32(en)>>(uint(em)%32))&1 == 0)
	if int32(uint32(en)>>(uint(em)%32))&1 == 0 {
		ah = a8
		c2 = hG
		aR = bZ
		aS = en
		goto e
	}
	goto a4
O:
	m.StepsLeft = b - 1
	hJ = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, ag, c0, b0, b2)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		cg = g
		ch = a7
		ci = aQ
		cj = a6
		ck = ag
		cl = b0
		cm = c0
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = b1
		ct = b2
		cu = o
		cv = p
		cw = k
		cx = v
		cy = D
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = aO
		cF = aP
		cG = 0
		goto d
	}
	c1 = hJ
	goto P
Q:
	if c1 != 0 {
		F = g
		al = a7
		G = aQ
		H = a6
		I = ag
		J = b0
		K = c1
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = b1
		S = b2
		T = o
		U = p
		V = k
		W = v
		X = D
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = aO
		ae = aP
		goto a
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	fW = hM
	goto R
S:
	eo = base.I32_extend16_s(ah)
	fX = ag + eo
	ep = int32(uint32(a7) >> 1)
	if ep != 0 {
		a7 = ep
		ag = fX
		a8 = ah
		fT = eo
		ek = aR
		cY = aS
		goto J
	}
	fY = ep
	c3 = fX
	c4 = eo
	goto T
U:
	fZ = aQ + base.I32_extend16_s(ah)<<5
	c5 = a6 + 1
	f0 = base.B2i32(uint32(c5) < uint32(D))
	if uint32(c5) < uint32(D) {
		fF = f0
		fG = fZ
		ee = c5
		fH = c3
		ef = ah
		fI = c4
		fJ = aR
		fK = aS
		goto B
	}
	am = f0
	an = fZ
	ao = c5
	ap = c3
	aq = ah
	ar = c4
	as = aR
	at = aS
	au = D
	av = aO
	aw = aP
	goto b
W:
	f2 = aQ + b3
	f3 = eq + 4
	c9 = a6 + 1
	f4 = base.B2i32(uint32(c9) < uint32(D))
	if uint32(c9) < uint32(D) {
		fP = f4
		aQ = f2
		a6 = c9
		cW = f3
		eg = c6
		fQ = c7
		eh = b3
		ei = c8
		goto E
	}
	er = f4
	es = f2
	et = c9
	eu = f3
	goto X
Z:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	da = base.B2i32(hS != 1)
	n = ai + ev*aT
	goto aa
ab:
	if da != 0 {
		dh = da
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	hU = base.B2i32(f6 == 0)
	if f6 == 0 {
		dh = hU
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+28))))
	hV = base.B2i32(f7&1 == 0)
	if f7&1 == 0 {
		dh = hV
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f8 = base.B2i32(uint32(n) <= uint32(ai))
	if uint32(n) <= uint32(ai) {
		am = f8
		an = ai
		ao = a9
		ap = n
		aq = aT
		ar = ba
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	f9 = f8
	goto ac
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(aj&-65536)))
	iE = *(*int64)(unsafe.Add(a, uint32(ew+8)))
	hX = *(*int32)(unsafe.Add(a, uint32(ew+4)))
	gd = base.I32_wrap_i64(int64(uint64(iE*base.I64_extend_i32_u(aj-hX)) >> 48))
	ge = int32(uint32(gd)>>3) & 8188
	gf = *(*int32)(unsafe.Add(a, uint32(ew+ge+316)))
	db = base.B2i32(int32(uint32(gf)>>(uint(gd)%32))&1 == 0)
	ex = gf
	dc = ge
	goto af
ag:
	if db != 0 {
		ey = db
		b8 = ex
		bb = b4
		b9 = dc
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	hZ = base.B2i32(dd == 0)
	if dd == 0 {
		ey = dd
		b8 = hZ
		bb = b4
		b9 = dc
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gg = base.I32_extend16_s(b4)
	de = dd
	b5 = gg + aj
	b6 = gg
	b7 = h0
	goto ah
ai:
	m.StepsLeft = b - 1
	h2 = m.T0[de].(func(*base.Module, int32, int32, int32, int32) int32)(m, aj, b5, b6, b7)
	a = m.M
	b = m.StepsLeft
	gh = 1
	h3 = m.G1
	if h3 == gh {
		cg = g
		ch = de
		ci = aj
		cj = b5
		ck = n
		cl = b6
		cm = b7
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = gh
		goto d
	}
	df = h2
	goto aj
ak:
	if df != 0 {
		F = g
		al = df
		G = aj
		H = b5
		I = n
		J = b6
		K = b7
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	gi = h5
	goto al
am:
	dg = aj + base.I32_extend16_s(bb)
	gj = base.B2i32(uint32(dg) < uint32(n))
	if uint32(dg) < uint32(n) {
		ga = gj
		aj = dg
		gb = b8
		b4 = bb
		gc = b9
		goto ad
	}
	ez = gj
	eA = dg
	goto an
ao:
	gk = *(*int32)(unsafe.Add(a, uint32(j)))
	ca = gk
	dj = base.B2i32(gk == 0)
	goto ap
aq:
	if dj != 0 {
		eB = ca
		cc = dj
		goto aw
	}
	ia = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cb = ia
	goto ar
as:
	m.StepsLeft = b - 1
	ic = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, aU, n, E, cb)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		cg = g
		ch = ca
		ci = aU
		cj = cb
		ck = n
		cl = E
		cm = ak
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = 2
		goto d
	}
	dk = ic
	goto at
au:
	gl = ie
	goto av
ax:
	eC = *(*int32)(unsafe.Add(a, uint32(q)))
	if eC == 0 {
		am = eB
		an = eC
		ao = cc
		ap = n
		aq = E
		ar = ak
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dl = ih
	cd = eC
	goto ay
az:
	m.StepsLeft = b - 1
	ij = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, h, dl)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		cg = g
		ch = dl
		ci = cd
		cj = cc
		ck = n
		cl = E
		cm = ak
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = 3
		goto d
	}
	dm = ij
	goto aA
aB:
	gm = il
	goto aC
aD:
	gn = 52
	dn = *(*int32)(unsafe.Add(a, uint32(h+gn)))
	in = base.B2i32(dn == v)
	if dn == v {
		goto a5
	}
	gp = dn - gn
a6:
	gq = dn
	gr = in
	gs = gp
	goto aE
a5:
	gp = 0
	goto a6
aG:
	cf = x + 1
	eD = base.B2i32(uint32(l) <= uint32(cf))
	if uint32(l) <= uint32(cf) {
		F = g
		al = eD
		G = do
		H = dp
		I = dq
		J = dr
		K = ds
		L = ce
		N = cf
		O = t
		P = j
		Q = u
		R = dt
		S = du
		T = o
		U = p
		V = k
		W = v
		X = dv
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = dw
		ae = dx
		goto a
	}
	if ce != 0 {
		fy = eD
		ea = do
		eb = dp
		cT = dq
		ec = dr
		aZ = ds
		h = ce
		x = cf
		a0 = dt
		a1 = du
		bW = dv
		a2 = dw
		a3 = dx
		goto u
	}
	gu = eD
	gv = cf
	goto aH
aI:
	dy = af + 1
	gw = base.B2i32(dy != 5)
	if dy != 5 {
		g = F
		fo = gw
		fp = G
		d5 = H
		bL = I
		bM = J
		bN = K
		cQ = L
		af = dy
		bO = N
		t = O
		j = P
		d6 = Q
		bP = R
		bQ = S
		o = T
		p = U
		k = V
		d7 = W
		bR = X
		q = Y
		bS = Z
		r = aa
		s = ab
		fq = ac
		bT = ad
		bU = ae
		goto p
	}
	gx = gw
	gy = dy
	goto aJ
aK:
	m.StepsLeft = b
	return 2
aL:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		cg = bc
		ch = bd
		ci = be
		cj = bf
		ck = bg
		cl = bh
		cm = bi
		cn = bj
		co = bk
		cp = bl
		cq = bn
		cr = bo
		cs = bp
		ct = bq
		cu = br
		cv = bs
		cw = bt
		cx = bu
		cy = bv
		cz = bw
		cA = bx
		cB = by
		cC = bz
		cD = bA
		cE = bB
		cF = bC
		cG = 4
		goto d
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, eV, eW, eX, eY, eZ, aa, e0, e1, e2, e3, e4, cp, a3, ab, a4 int32
	var cq, e5, e6, e7, e8, e9, fa, fb, w, fc, fd, cr, cs, ct, a5, cu int32
	var A, ac, fe, ff, cv, fg, cw, fh, cx, fi, ad, x, a6, cy, cz, cA int32
	var B, W, a7, fj, fk, ae, cB, cC, fl, fm, g, fn, cD, ay, t, e int32
	var fo, I, a8, fp, fq, af, cE, cF, cG, cH, cI, J, ag, a9, ah, cJ int32
	var cK, cL, cM, o, cN, cO, fr, fs, ft, fu, ba, bb, c, k, ai, fv int32
	var fw, fx, cP, fy, cQ, cR, fz, fA, az, aj, K, bc, fB, fC, ak, cS int32
	var cT, cU, cV, cW, L, al, bd, am, cX, cY, p, cZ, c0, fD, fE, fF int32
	var fG, be, bf, y, bg, c1, c2, c3, fH, bh, c4, c5, X, bi, c6, c7 int32
	var c8, fI, bj, N, fJ, c9, da, db, v, bk, bl, bm, dc, bn, aA, dd int32
	var fK, h, de, aB, u, f, fL, O, bo, fM, fN, an, df, dg, dh, di int32
	var dj, P, ao, bp, ap, dk, dl, dm, dn, q, do, dp, fO, fP, fQ, fR int32
	var bq, br, d, l, aq, fS, fT, fU, dq, fV, dr, ds, fW, fX, aC, ar int32
	var Q, bs, fY, fZ, as, dt, du, dv, dw, dx, R, at, bt, au, dy, dz int32
	var r, dA, dB, f0, f1, f2, f3, bu, bv, z, bw, dC, dD, dE, f4, bx int32
	var dF, dG, Y, by, dH, dI, dJ, f5, bz, S, f6, dK, dL, dM, av, f7 int32
	var dN, j, f8, aD, bA, n, f9, ga, Z, T, aE, aF, bB, aw, gb, aG int32
	var bC, aH, aI, dO, dP, bD, aJ, gc, bE, U, bF, aK, V, gd, dQ, dR int32
	var bG, bH, dS, dT, aL, dU, bI, dV, dW, aM, bJ, ge, dX, dY, gf, dZ int32
	var gg, d0, gh, gi, d1, gj, d2, d3, aN, gk, aO, bK, gl, aP, bL, bM int32
	var bN, bO, gm, bP, gn, bQ, aQ, bR, d4, d5, d6, d7, gp, gq, gr, d8 int32
	var gs, gt, gu, bS, i, aR, gv, d9, ea, eb, ec, ed, C, aS, bT, gw int32
	var bU, gx, gy, ee, ef, gz, eg, bV, eh, ei, ej, ek, el, em, gA, aT int32
	var en, gB, eo, gC, ep, eq, gD, er, es, gE, et, eu, bW, ev, ew, bX int32
	var bY, gF, ex, gG, gH, bZ, b0, aU, gI, gJ, ey, gK, gL, b1, aV, b2 int32
	var aW, gM, gN, gO, gP, b3, aX, b4, b5, gQ, ez, gR, gS, gT, gU, gV int32
	var eA, gW, gX, b6, eB, gY, gZ, g0, g1, g2, g3, g4, eC, g5, g6, aY int32
	var g7, b7, b8, g8, eD, g9, ha, hb, hc, hd, he, hf, hg, eE, hh, hi int32
	var hj, hk, hl, aZ, b9, ca, cb, hm, eF, hn, ho, hp, hq, hr, eG, hs int32
	var ht, cc, eH, hu, hv, hw, hx, hy, hz, hA, eI, hB, hC, a0, hD, cd int32
	var ce, hE, eJ, hF, hG, hH, hI, hJ, hK, hL, hM, eK, hN, hO, hP, hQ int32
	var hR, cf, cg, ch, ci, hS, hT, hU, cj, ck, a1, cl, hV, eL, hW, hX int32
	var hY, hZ, h0, eM, h1, h2, cm, eN, h3, h4, h5, h6, h7, h8, h9, eO int32
	var ia, ib, a2, ic, cn, co, id, eP, ie, ig, ih, ii, ij, ik, il, im int32
	var eQ, in, io, ip, iq, ir, eR, eS, eT, eU, is, it, iu, D, E, F int32
	var G, H, iv, iw, ix, iy, iz, iA, ax, iB, iC, iD int32
	var iE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fs, fw, fz, fB, fE, fM, fP, fT, fW, fY, f1, f7, gn, gq
	s = 0
	eV = m.G1
	if eV == 2 {
		goto w
	}
	cp = s
	a3 = s
	ab = s
	a4 = s
	cq = s
x:
	e5 = m.G1
	if e5 == 2 {
		goto y
	}
	w = s
z:
	fc = m.G1
	if fc == 0 {
		goto A
	}
	a5 = cp
	cu = s
	A = cq
	ac = s
B:
	fe = m.G1
	if fe == 0 {
		goto C
	}
	bX = a5
	bY = a4
D:
	gF = m.G1
	ex = 0
	if base.B2i32(gF == ex)|base.B2i32(w == ex) != 0 {
		goto E
	}
F:
	gH = m.G1
	if gH == 0 {
		goto G
	}
	bZ = bX
	b0 = a3
	aU = bY
H:
	gI = m.G1
	if gI == 0 {
		goto I
	}
J:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(w == 1) != 0 {
		goto K
	}
L:
	gL = m.G1
	if gL == 0 {
		goto M
	}
	b1 = bZ
	aV = b0
	b2 = ab
	aW = aU
N:
	gM = m.G1
	if gM == 0 {
		goto O
	}
P:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(w == 2) != 0 {
		goto Q
	}
R:
	gP = m.G1
	if gP == 0 {
		goto S
	}
	b3 = b1
	aX = aV
	b4 = b2
	b5 = aW
T:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(w == 3) != 0 {
		goto U
	}
V:
	hl = m.G1
	if hl == 0 {
		goto W
	}
	aZ = b3
	b9 = aX
	ca = b4
	cb = b5
X:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(w == 4) != 0 {
		goto Y
	}
Z:
	hR = m.G1
	if hR == 0 {
		goto aa
	}
	cf = aZ
	cg = b9
	ch = ca
	ci = cb
ab:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(w == 5) != 0 {
		goto ac
	}
ad:
	hU = m.G1
	if hU == 0 {
		goto ae
	}
	cj = cf
	ck = cg
	a1 = ch
	cl = ci
af:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(w == 6) != 0 {
		goto ag
	}
ah:
	ir = m.G1
	if ir == 0 {
		goto ai
	}
	eR = cj
	eS = ck
	eT = a1
	eU = cl
aj:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(w == 7) != 0 {
		goto ak
	}
al:
	iu = m.G1
	if iu == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 20
	eZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cp = e0
	a3 = e1
	ab = e2
	a4 = e4
	cq = e3
	goto x
d:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = H
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = D
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = A
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 20
	m.StepsLeft = b
	return 0
y:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	w = fb
	goto z
A:
	fd = m.G0
	cr = fd - 16
	m.G0 = cr
	cs = l0 + 468
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a5 = base.B2i32(ct == 0)
	cu = cs
	A = cr
	ac = ct
	goto B
C:
	if a5 == 0 {
		goto an
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0+548)))
	if fi == 0 {
		bW = s
		goto o
	}
	m.StepsLeft = b - 1
	ad = Fn9848(m, 131100)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto ao
	}
	av = 0
ap:
	f7 = base.B2i32(av == 0)
	if av == 0 {
		dN = 48
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A+12))) = av
	dN = 0
aq:
	if av == 0 {
		ev = dN
		ew = a4
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)+12))
	f8 = base.B2i32(j == 0)
	if j == 0 {
		ev = f8
		ew = j
		goto p
	}
	aD = 1
	bA = base.I32_wrap_i64(base.I64_extend_i32_u(aD) * base.I64_extend_i32_u(int32(2624)))
	m.StepsLeft = b - 1
	n = Fn9848(m, bA)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto h
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	if f9&3 == 0 {
		goto h
	}
	if bA == 0 {
		goto h
	}
	base.MemoryFill(m, n, int32(0), bA)
h:
	ga = base.B2i32(n == 0)
	if n == 0 {
		bZ = ga
		b0 = aD
		aU = j
		goto H
	}
	Z = j + 4
	T = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	if T == 0 {
		bE = s
		U = aD
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE != 0 {
		goto ar
	}
	aI = s
	dO = aD
	dP = ab
as:
	bD = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if uint32(aE) < uint32(bD) {
		goto at
	}
	if bD == 0 {
		bE = aI
		U = 1
		goto q
	}
	aJ = bD << 1
	gc = base.B2i32(1073741824 <= uint32(aJ))
	if 1073741824 <= uint32(aJ) {
		b3 = gc
		aX = aJ
		b4 = dP
		b5 = j
		goto T
	}
	bE = aI
	U = aJ
q:
	bF = U << 2
	aK = bF + 8
	if uint32(aK) < uint32(bF) {
		aZ = bF
		b9 = U
		ca = aK
		cb = j
		goto X
	}
	m.StepsLeft = b - 1
	V = Fn9851(m, T, aK)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		cf = V
		cg = U
		ch = aK
		ci = j
		goto ab
	}
	if T != 0 {
		goto au
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	dR = dQ
av:
	*(*int32)(unsafe.Add(a, uint32(l0+524))) = V
	*(*int32)(unsafe.Add(a, uint32(V+4))) = U
	bG = V
	bH = bE
	dS = U
	dT = dR
aw:
	aL = dT - bH
	if 1073741824 <= uint32(aL) {
		cj = bG
		ck = dS
		a1 = aL
		cl = j
		goto af
	}
	dU = 2
	bI = bH << (uint(dU) % 32)
	dV = aL << (uint(dU) % 32)
	if dV != 0 {
		goto ax
	}
ay:
	aM = j + 65536
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	ge = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dX = 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ge + dX
	*(*int32)(unsafe.Add(a, uint32(bJ+bI+8))) = n
	dY = l0 + 536
	gf = *(*int32)(unsafe.Add(a, uint32(dY)))
	if uint32(Z) <= uint32(gf-dX) {
		goto az
	}
aA:
	dZ = l0 + 540
	gg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if uint32(gg) < uint32(aM) {
		goto aB
	}
aC:
	d0 = n + 28
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	gi = gh & 223
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(gi)
	*(*int32)(unsafe.Add(a, uint32(n+44))) = j
	*(*int32)(unsafe.Add(a, uint32(n+36))) = l0
	d1 = l0 + 528
	gj = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = gj + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[33]))
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
	gk = *(*int32)(unsafe.Add(a, _consts[35]))
	if aN == gk {
		goto aD
	}
	aP = aN
	bL = d3
aE:
	if aP != 0 {
		goto aF
	}
	bR = d2
aG:
	d4 = 2
	d5 = bR << (uint(d4) % 32)
	d6 = (aP - bR) << (uint(d4) % 32)
	if d6 != 0 {
		goto aH
	}
aI:
	gp = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(gp+d5))) = n
	gq = 18720640
	gr = *(*int32)(unsafe.Add(a, _consts[34]))
	d8 = 1
	*(*int32)(unsafe.Add(a, _consts[34])) = gr + d8
	gs = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(Z) <= uint32(gs-d8) {
		goto aJ
	}
aK:
	gt = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(gt) < uint32(aM) {
		goto aL
	}
aM:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(n+28))))
	bS = gu
	i = n
aN:
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(i+16))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(i+32))) = l1
	gv = base.I32_div_s(l1-l0-24, int32(11))
	iE = *(*int64)(unsafe.Add(a, uint32(gv)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = iE
	d9 = 4
	ea = *(*int32)(unsafe.Add(a, uint32(i+44)))
	eb = ea + d9
	ec = base.I32_rem_u_s(eb, aR)
	if ec != 0 {
		goto aO
	}
	ed = 0
aP:
	C = ed + eb
	*(*int32)(unsafe.Add(a, uint32(i+d9))) = C
	aS = base.I32_div_u_s(ea-C+65536, aR)
	*(*uint16)(unsafe.Add(a, uint32(i+18))) = uint16(aS)
	bT = 0
	base.MemoryFill(m, i+60, bT, int32(256))
	base.MemoryFill(m, i+2108, bT, int32(512))
	gw = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	bU = gw * aS
	if bS&32 == bT {
		goto aQ
	}
	ee = aS
	ef = bS
aR:
	gz = ef & 223
	*(*uint8)(unsafe.Add(a, uint32(i+28))) = uint8(gz)
	eg = 52
	bV = i + eg
	eh = 56
	*(*int32)(unsafe.Add(a, uint32(bV))) = l1 + eh
	ei = l1 + 60
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(i+eh))) = ej
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*uint16)(unsafe.Add(a, uint32(i+20))) = uint16(aS)
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ek
	el = 4
	*(*int32)(unsafe.Add(a, uint32(C+el))) = C + bU
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	*(*int32)(unsafe.Add(a, uint32(ej))) = bV
	em = l1 + eg
	gA = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = i
	*(*int32)(unsafe.Add(a, uint32(i+40))) = gA
	aT = 1
	en = l1 + el
	gB = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = gB + aT
	*(*int32)(unsafe.Add(a, uint32(ei))) = bV
	eo = l1 + 80
	gC = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = gC + aT
	ep = ee & 65535
	eq = l1 + 84
	gD = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + gD
	if ac != 0 {
		bW = aT
		goto o
	}
	er = l0 + 548
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(i+16))))
	et = es - ep*gE
	if uint32(et) <= uint32(es) {
		goto aS
	}
	eu = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(er))) = eu
	bW = aT
o:
	m.G0 = A + 16
	m.StepsLeft = b
	return bW
p:
	bX = ev
	bY = ew
	goto D
an:
	ff = *(*int32)(unsafe.Add(a, uint32(ac+40)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ff
	cv = l0 + 464
	fg = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = fg - 1
	cw = ac + 28
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = fh & -25
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(cx)
	bS = cx
	i = ac
	goto aN
ao:
	x = ad - 8
	if ad&65535 == 0 {
		goto aU
	}
	a6 = ad - 4
	cy = *(*int32)(unsafe.Add(a, uint32(a6)))
	cz = (ad+65535)&-65536 - 8
	if uint32(cz-x) <= 15 {
		goto aV
	}
	cA = 0
aW:
	B = cz + cA
	W = B - x
	a7 = cy&-8 - W
	if cy&3 == 0 {
		goto aX
	}
	fk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ae = 1
	cB = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a7 | fk&ae | cB
	cC = B + a7
	fl = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = fl | ae
	fm = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = W | fm&ae | cB
	g = x + W
	fn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fn | ae
	cD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cD&ae != 0 {
		c = x
		k = W
		goto a
	}
	if cD&2 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	t = ay + W
	e = x - ay
	fo = *(*int32)(unsafe.Add(a, _consts[39]))
	if e != fo {
		goto aY
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cM = 3
	if cL&cM != cM {
		c = e
		k = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cL & -2
	*(*int32)(unsafe.Add(a, _consts[40])) = t
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t | 1
e:
	v = B
r:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bk&3 == 0 {
		goto b
	}
	bl = bk & -8
	if uint32(bl) <= 65568 {
		goto b
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bk&bm | 65554
	dc = 65552
	bn = v + dc
	aA = bl - dc
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41]))) = aA | 3
	dd = v + bl
	fK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = fK | bm
	h = bn + aA
	de = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	if de&bm != 0 {
		d = bn
		l = aA
		goto c
	}
	if de&2 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	u = aB + aA
	f = bn - aB
	fL = *(*int32)(unsafe.Add(a, _consts[39]))
	if f != fL {
		goto aZ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = 3
	if dm&dn != dn {
		d = f
		l = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dm & -2
	*(*int32)(unsafe.Add(a, _consts[40])) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u | 1
b:
	av = v + 8
	goto ap
aU:
	v = x
	goto r
aV:
	cA = 65536
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a7
	fj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(B))) = fj + W
	v = B
	goto r
i:
	goto e
a:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai&2 == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	y = k
a1:
	if uint32(y) <= 255 {
		goto a2
	}
	if uint32(y) <= 16777215 {
		goto a3
	}
	X = 31
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bi = X << 2
	c6 = *(*int32)(unsafe.Add(a, _consts[43]))
	c7 = int32(1) << (uint(X) % 32)
	if c6&c7 == 0 {
		goto a5
	}
	if X != 31 {
		goto a6
	}
	c8 = 0
a7:
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44])))
	bj = y << (uint(c8) % 32)
	N = fI
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if fJ&-8 == y {
		goto a9
	}
	c9 = N + int32(uint32(bj)>>29)&4
	da = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if da != 0 {
		bj = bj << 1
		N = da
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c9+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto e
k:
	if af == 0 {
		c = e
		k = t
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cO = cN << 2
	fr = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[44])))
	if fr == e {
		goto ba
	}
	fu = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if e == fu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = o
bc:
	if o == 0 {
		c = e
		k = t
		goto a
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = af
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ba != 0 {
		goto be
	}
bf:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bb == 0 {
		c = e
		k = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = o
	c = e
	k = t
	goto a
bg:
	o = 0
	goto k
bh:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = I
	c = e
	k = t
	goto a
aY:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ay) <= 255 {
		goto bi
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != I {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cF != 0 {
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cG == 0 {
		goto bg
	}
	cH = cG
	cI = e + 16
bl:
	ag = cH
	ah = cI
	J = ag
	a9 = ah
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if cJ != 0 {
		ag = cJ
		ah = J + 20
		J = ag
		a9 = ah
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if cK != 0 {
		ag = cK
		ah = J + 16
		J = ag
		a9 = ah
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	o = J
	goto k
bi:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != a8 {
		goto bh
	}
	fp = 18892840
	fq = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = fq & base.I32_rotl(int32(-2), int32(uint32(ay)>>3))
	c = e
	k = t
	goto a
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cE
	o = I
	goto k
bk:
	cH = cF
	cI = e + 20
	goto bl
ba:
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[44]))) = o
	if o != 0 {
		goto bd
	}
	fs = 18892844
	ft = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = ft & base.I32_rotl(int32(-2), cN)
	c = e
	k = t
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = o
	goto bc
be:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = o
	goto bf
f:
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj | 1
	if c != cR {
		y = aj
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = aj
	goto e
l:
	if ak == 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c0 = cZ << 2
	fD = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[44])))
	if fD == g {
		goto bm
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if g == fG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = p
bo:
	if p == 0 {
		goto f
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ak
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if be != 0 {
		goto bq
	}
br:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bf == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = p
	goto f
bs:
	p = 0
	goto l
a0:
	fv = *(*int32)(unsafe.Add(a, _consts[46]))
	if fv == g {
		goto bt
	}
	cR = *(*int32)(unsafe.Add(a, _consts[39]))
	if cR == g {
		goto bu
	}
	aj = ai&-8 + k
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(ai) <= 255 {
		goto bv
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if K != g {
		goto bw
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cT != 0 {
		goto bx
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cU == 0 {
		goto bs
	}
	cV = cU
	cW = g + 16
by:
	al = cV
	am = cW
	L = al
	bd = am
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if cX != 0 {
		al = cX
		am = L + 20
		L = al
		bd = am
		goto t
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cY != 0 {
		al = cY
		am = L + 16
		L = al
		bd = am
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	p = L
	goto l
bt:
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	fw = 18892852
	fx = *(*int32)(unsafe.Add(a, _consts[47]))
	cP = fx + k
	*(*int32)(unsafe.Add(a, _consts[47])) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP | 1
	fy = *(*int32)(unsafe.Add(a, _consts[39]))
	if c != fy {
		goto i
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = cQ
	*(*int32)(unsafe.Add(a, _consts[39])) = cQ
	goto e
bu:
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	fz = 18892848
	fA = *(*int32)(unsafe.Add(a, _consts[40]))
	az = fA + k
	*(*int32)(unsafe.Add(a, _consts[40])) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az | 1
	*(*int32)(unsafe.Add(a, uint32(c+az))) = az
	goto e
bv:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bc != K {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = bc
		*(*int32)(unsafe.Add(a, uint32(bc)+12)) = K
		goto f
	}
	fB = 18892840
	fC = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = fC & base.I32_rotl(int32(-2), int32(uint32(ai)>>3))
	goto f
bw:
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cS
	p = K
	goto l
bx:
	cV = cT
	cW = g + 20
	goto by
bm:
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[44]))) = p
	if p != 0 {
		goto bp
	}
	fE = 18892844
	fF = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = fF & base.I32_rotl(int32(-2), cZ)
	goto f
bn:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = p
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = p
	goto br
a2:
	bg = y & 248
	c1 = bg + 18892880
	c2 = *(*int32)(unsafe.Add(a, _consts[45]))
	c3 = int32(1) << (uint(int32(uint32(y)>>3)) % 32)
	if c2&c3 == 0 {
		goto bz
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[48])))
	bh = fH
bA:
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	goto e
bz:
	*(*int32)(unsafe.Add(a, _consts[45])) = int32(int64(c3) | int64(c2))
	bh = c1
	goto bA
a3:
	c4 = base.I32_clz(int32(uint32(y) >> 8))
	c5 = 1
	X = int32(uint32(y)>>(uint(38-c4)%32))&c5 | c4<<(uint(c5)%32) ^ 62
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44]))) = c
	*(*int32)(unsafe.Add(a, _consts[43])) = int32(int64(c7) | int64(c6))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 18893144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto e
a6:
	c8 = 25 - int32(uint32(X)>>1)
	goto a7
a9:
	db = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = db
	goto i
j:
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq&2 == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aq & -2
	*(*int32)(unsafe.Add(a, uint32(d+l))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l | 1
	z = l
bC:
	if uint32(z) <= 255 {
		goto bD
	}
	if uint32(z) <= 16777215 {
		goto bE
	}
	Y = 31
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	by = Y << 2
	dH = *(*int32)(unsafe.Add(a, _consts[43]))
	dI = int32(1) << (uint(Y) % 32)
	if dH&dI == 0 {
		goto bG
	}
	if Y != 31 {
		goto bH
	}
	dJ = 0
bI:
	f5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	bz = z << (uint(dJ) % 32)
	S = f5
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if f6&-8 == z {
		goto bK
	}
	dK = S + int32(uint32(bz)>>29)&4
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	if dL != 0 {
		bz = bz << 1
		S = dL
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dK+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto b
m:
	if an == 0 {
		d = f
		l = u
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dp = do << 2
	fO = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[44])))
	if fO == f {
		goto bL
	}
	fR = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if f == fR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = q
bN:
	if q == 0 {
		d = f
		l = u
		goto c
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = an
	bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bq != 0 {
		goto bP
	}
bQ:
	br = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if br == 0 {
		d = f
		l = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(br)+24)) = q
	d = f
	l = u
	goto c
bR:
	q = 0
	goto m
bS:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = O
	d = f
	l = u
	goto c
aZ:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aB) <= 255 {
		goto bT
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != O {
		goto bU
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dg != 0 {
		goto bV
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dh == 0 {
		goto bR
	}
	di = dh
	dj = f + 16
bW:
	ao = di
	ap = dj
	P = ao
	bp = ap
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if dk != 0 {
		ao = dk
		ap = P + 20
		P = ao
		bp = ap
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if dl != 0 {
		ao = dl
		ap = P + 16
		P = ao
		bp = ap
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	q = P
	goto m
bT:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O != bo {
		goto bS
	}
	fM = 18892840
	fN = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = fN & base.I32_rotl(int32(-2), int32(uint32(aB)>>3))
	d = f
	l = u
	goto c
bU:
	df = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = df
	q = O
	goto m
bV:
	di = dg
	dj = f + 20
	goto bW
bL:
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[44]))) = q
	if q != 0 {
		goto bO
	}
	fP = 18892844
	fQ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = fQ & base.I32_rotl(int32(-2), do)
	d = f
	l = u
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = q
	goto bN
bP:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = q
	goto bQ
g:
	*(*int32)(unsafe.Add(a, uint32(d+ar))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar | 1
	if d != ds {
		z = ar
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = ar
	goto b
n:
	if as == 0 {
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dB = dA << 2
	f0 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[44])))
	if f0 == h {
		goto bX
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if h == f3 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = r
bZ:
	if r == 0 {
		goto g
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = as
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bu != 0 {
		goto b1
	}
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bv == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = r
	goto g
b3:
	r = 0
	goto n
bB:
	fS = *(*int32)(unsafe.Add(a, _consts[46]))
	if fS == h {
		goto b4
	}
	ds = *(*int32)(unsafe.Add(a, _consts[39]))
	if ds == h {
		goto b5
	}
	ar = aq&-8 + l
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aq) <= 255 {
		goto b6
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Q != h {
		goto b7
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if du != 0 {
		goto b8
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dv == 0 {
		goto b3
	}
	dw = dv
	dx = h + 16
b9:
	at = dw
	au = dx
	R = at
	bt = au
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if dy != 0 {
		at = dy
		au = R + 20
		R = at
		bt = au
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dz != 0 {
		at = dz
		au = R + 16
		R = at
		bt = au
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	r = R
	goto n
b4:
	*(*int32)(unsafe.Add(a, _consts[46])) = d
	fT = 18892852
	fU = *(*int32)(unsafe.Add(a, _consts[47]))
	dq = fU + l
	*(*int32)(unsafe.Add(a, _consts[47])) = dq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dq | 1
	fV = *(*int32)(unsafe.Add(a, _consts[39]))
	if d != fV {
		goto j
	}
	dr = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = dr
	*(*int32)(unsafe.Add(a, _consts[39])) = dr
	goto b
b5:
	*(*int32)(unsafe.Add(a, _consts[39])) = d
	fW = 18892848
	fX = *(*int32)(unsafe.Add(a, _consts[40]))
	aC = fX + l
	*(*int32)(unsafe.Add(a, _consts[40])) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC | 1
	*(*int32)(unsafe.Add(a, uint32(d+aC))) = aC
	goto b
b6:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bs != Q {
		*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
		*(*int32)(unsafe.Add(a, uint32(bs)+12)) = Q
		goto g
	}
	fY = 18892840
	fZ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = fZ & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
	goto g
b7:
	dt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dt
	r = Q
	goto n
b8:
	dw = du
	dx = h + 20
	goto b9
bX:
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[44]))) = r
	if r != 0 {
		goto b0
	}
	f1 = 18892844
	f2 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = f2 & base.I32_rotl(int32(-2), dA)
	goto g
bY:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = r
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = r
	goto b2
bD:
	bw = z & 248
	dC = bw + 18892880
	dD = *(*int32)(unsafe.Add(a, _consts[45]))
	dE = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if dD&dE == 0 {
		goto ca
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[48])))
	bx = f4
cb:
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[48]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	goto b
ca:
	*(*int32)(unsafe.Add(a, _consts[45])) = int32(int64(dE) | int64(dD))
	bx = dC
	goto cb
bE:
	dF = base.I32_clz(int32(uint32(z) >> 8))
	dG = 1
	Y = int32(uint32(z)>>(uint(38-dF)%32))&dG | dF<<(uint(dG)%32) ^ 62
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44]))) = d
	*(*int32)(unsafe.Add(a, _consts[43])) = int32(int64(dI) | int64(dH))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = by + 18893144
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto b
bH:
	dJ = 25 - int32(uint32(Y)>>1)
	goto bI
bK:
	dM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dM
	goto j
ar:
	aF = 0
	bB = aE
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(uint32(aF+bB) >> 1)
	gb = *(*int32)(unsafe.Add(a, uint32(T+8+aw<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(gb+4)))
	if uint32(aG) < uint32(Z) {
		goto cd
	}
	if uint32(aG) <= uint32(Z) {
		b1 = aF
		aV = aw
		b2 = aG
		aW = j
		goto N
	}
	bC = aF
	aH = aw
ce:
	if uint32(bC) < uint32(aH) {
		aF = bC
		bB = aH
		goto cc
	}
	aI = aH
	dO = aw
	dP = aG
	goto as
cd:
	bC = aw + 1
	aH = bB
	goto ce
at:
	bG = T
	bH = aI
	dS = dO
	dT = aE
	goto aw
au:
	gd = *(*int32)(unsafe.Add(a, uint32(V)))
	dR = gd
	goto av
ax:
	dW = bG + bI
	base.MemoryCopy(m, dW+12, dW+8, dV)
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(dY))) = Z
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aM
	goto aC
aD:
	if aN != 0 {
		goto cf
	}
	aO = 128
cg:
	m.StepsLeft = b - 1
	bK = Fn9851(m, d3, aO<<2)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		eR = aO
		eS = bI
		eT = aL
		eU = j
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = aO
	*(*int32)(unsafe.Add(a, _consts[33])) = bK
	gl = *(*int32)(unsafe.Add(a, _consts[34]))
	aP = gl
	bL = bK
	goto aE
cf:
	aO = aN << 1
	goto cg
aF:
	bM = aP
	bN = d2
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(uint32(bM+bN) >> 1)
	gm = *(*int32)(unsafe.Add(a, uint32(bL+bO<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(gm+44)))
	gn = base.B2i32(uint32(bP) < uint32(j))
	if uint32(bP) < uint32(j) {
		goto ci
	}
	bQ = bO
cj:
	if uint32(bP) < uint32(j) {
		goto ck
	}
	aQ = bN
cl:
	if uint32(aQ) < uint32(bQ) {
		bM = bQ
		bN = aQ
		goto ch
	}
	bR = aQ
	goto aG
ci:
	bQ = bM
	goto cj
ck:
	aQ = bO + 1
	goto cl
aH:
	d7 = d5 + bL
	base.MemoryCopy(m, d7+4, d7, d6)
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[36])) = Z
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[37])) = aM
	goto aM
aO:
	ed = aR - ec
	goto aP
aQ:
	if bU != 0 {
		goto cm
	}
cn:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(i+28))))
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(i+18))))
	ee = gy
	ef = gx
	goto aR
cm:
	base.MemoryFill(m, C, int32(0), bU)
	goto cn
aS:
	eu = et
	goto aT
E:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		D = bX
		E = a3
		F = ab
		G = bY
		H = 0
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn9849(m, aU)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	ey = 1
	gK = m.G1
	if gK == ey {
		D = bZ
		E = b0
		F = ab
		G = aU
		H = ey
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4013(m, 16784389, A)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		D = b1
		E = aV
		F = b2
		G = aW
		H = 2
		goto d
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ez = 0
	gR = m.G1
	if gR == 2 {
		goto co
	}
	b6 = aX
	eB = ez
cp:
	gY = m.G1
	if gY == 2 {
		goto cq
	}
	eC = ez
cr:
	g5 = m.G1
	if g5 == 0 {
		goto cs
	}
	b7 = b6
	b8 = eB
ct:
	g8 = m.G1
	eD = 0
	if base.B2i32(g8 == eD)|base.B2i32(eC == eD) != 0 {
		goto cu
	}
cv:
	ha = m.G1
	if ha == 0 {
		goto cw
	}
cx:
	hk = m.G1
	if hk == 1 {
		D = b3
		E = aX
		F = b4
		G = b5
		H = 3
		goto d
	}
	goto V
co:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 8
	gV = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(eA)))
	gX = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	b6 = gW
	eB = gX
	goto cp
cy:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b7
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = b8
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 8
	goto cx
cq:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	eC = g4
	goto cr
cs:
	g6 = m.G0
	aY = g6 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 4
	g7 = *(*int32)(unsafe.Add(a, _consts[5]))
	b7 = g7
	b8 = aY
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn3993(m, b7, 16959708, b8)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto cy
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	eF = 0
	hn = m.G1
	if hn == 2 {
		goto cz
	}
	cc = aZ
	eH = eF
cA:
	hu = m.G1
	if hu == 2 {
		goto cB
	}
	eI = eF
cC:
	hB = m.G1
	if hB == 0 {
		goto cD
	}
	cd = cc
	ce = eH
cE:
	hE = m.G1
	eJ = 0
	if base.B2i32(hE == eJ)|base.B2i32(eI == eJ) != 0 {
		goto cF
	}
cG:
	hG = m.G1
	if hG == 0 {
		goto cH
	}
cI:
	hQ = m.G1
	if hQ == 1 {
		D = aZ
		E = b9
		F = ca
		G = cb
		H = 4
		goto d
	}
	goto Z
cz:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 8
	hr = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(eG)))
	ht = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	cc = hs
	eH = ht
	goto cA
cJ:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cd
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = ce
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 8
	goto cI
cB:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	eI = hA
	goto cC
cD:
	hC = m.G0
	a0 = hC - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = cc
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 8
	hD = *(*int32)(unsafe.Add(a, _consts[5]))
	cd = hD
	ce = a0
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn3993(m, cd, 16959664, ce)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto cJ
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4013(m, 16901297, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		D = cf
		E = cg
		F = ch
		G = ci
		H = 5
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	eL = 0
	hW = m.G1
	if hW == 2 {
		goto cK
	}
	cm = 4
	eN = eL
cL:
	h3 = m.G1
	if h3 == 2 {
		goto cM
	}
	eO = eL
cN:
	ia = m.G1
	if ia == 0 {
		goto cO
	}
	cn = cm
	co = eN
cP:
	id = m.G1
	eP = 0
	if base.B2i32(id == eP)|base.B2i32(eO == eP) != 0 {
		goto cQ
	}
cR:
	ig = m.G1
	if ig == 0 {
		goto cS
	}
cT:
	iq = m.G1
	if iq == 1 {
		D = cj
		E = ck
		F = a1
		G = cl
		H = 6
		goto d
	}
	goto ah
cK:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 8
	h0 = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	h2 = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	cm = h1
	eN = h2
	goto cL
cU:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cn
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = co
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 8
	goto cT
cM:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	eO = h9
	goto cN
cO:
	ib = m.G0
	a2 = ib - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = cm
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a1
	ic = *(*int32)(unsafe.Add(a, _consts[5]))
	cn = ic
	co = a2
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn3993(m, cn, 16959708, co)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto cU
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn4013(m, 16901218, 0)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		D = eR
		E = eS
		F = eT
		G = eU
		H = 7
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4680(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, d3, d4, d5, d6, d7, u, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ab, b8, b9, aV, aW, aX, aY, aZ, a0, ca, a1, cb, ek int32
	var el, em, en, eo, ep, eq, B, er, es, cc, cd, ce, ay, a2, ao, a3 int32
	var et, f, cf, h, i, cg, x, ch, ci, z, G, j, eu, H, cj, a4 int32
	var ck, ev, I, ew, a5, ap, ac, cl, a6, a7, cm, cn, J, az, aA, aq int32
	var e, ex, co, cp, cq, a8, ad, ae, af, ey, cr, cs, ez, ct, aB, ar int32
	var eA, cu, eB, eC, a9, aC, eD, cv, ba, eE, cw, eF, eG, b, d, C int32
	var K, cx, as, eH, at, A, g, eI, eJ, cy, au, eK, eL, eM, eN, bb int32
	var cz, bc, eO, aD, cA, eP, eQ, cB, eR, cC, cD, cE, cF, L, D, k int32
	var v, eS, cG, av, eT, eU, cH, eV, eW, ag, aw, cI, eX, cJ, eY, cK int32
	var aE, cL, eZ, cM, e0, e1, cN, bd, cO, cP, be, E, e2, N, cQ, bf int32
	var aF, e3, e4, e5, cR, e6, cS, e7, e8, e9, cT, aG, cU, fa, fb, fc int32
	var cV, fd, cW, cX, fe, ah, cY, ff, fg, fh, aH, ai, bg, aI, fi, fj int32
	var fk, cZ, fl, c0, fm, fn, fo, c1, aJ, c2, fp, fq, fr, c3, fs, c4 int32
	var c5, ft, aj, c6, fu, fv, fw, bh, fx, ak, bi, aK, fy, fz, fA, c7 int32
	var fB, c8, fC, fD, fE, c9, aL, da, fF, fG, fH, db, fI, dc, dd, fJ int32
	var al, de, fK, fL, fM, fN, df, dg, dh, fO, bj, di, aM, fP, aN, dj int32
	var O, am, an, fQ, dk, ax, fR, fS, fT, fU, dl, fV, dm, dn, bk, fW int32
	var do, aO, dp, fX, fY, dq, fZ, dr, ds, f0, dt, f1, P, y, F, du int32
	var aP, f2, bl, f3, f4, f5, bm, bn, bo, bp, bq, br, f6, f7, f8, bs int32
	var bt, bu, bv, aQ, bw, bx, f9, l, n, s, o, p, q, r, ga, dv int32
	var by, dw, dx, bz, dy, dz, dA, dB, dC, dD, dE, dF, dG, gb, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, gc, bK, bL, bM, bN, aR, bO, bP int32
	var bQ, bR, bS, gd, dH, ge, gf, gg, gh, gi, dI, gj, gk, bT, dJ, gl int32
	var gm, gn, gp, gq, gr, gs, dK, gt, gu, aS, gv, bU, bV, gw, dL, gx int32
	var gy, gz, gA, gB, gC, gD, gE, dM, gF, gG, gH, gI, gJ, bW, aT, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, gK, dN, gL, gM, gN, gO, gP, dO, gQ int32
	var gR, b5, dP, gS, gT, gU, gV, gW, gX, gY, dQ, gZ, g0, aU, g1, b6 int32
	var b7, g2, dR, g3, g4, g5, g6, g7, g8, g9, ha, dS, hb, hc, hd, he int32
	var hf, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, hg, hh, hi, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, hj, hk, hl, hm, hn, ho, w int32
	var hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int64
	t = 0
	d3 = m.G1
	if d3 == 2 {
		goto t
	}
	ab = l0
	b8 = t
	b9 = t
	aV = t
	aW = t
	aX = t
	aY = t
	aZ = t
	a0 = t
	ca = t
	a1 = t
	cb = t
u:
	ek = m.G1
	if ek == 2 {
		goto v
	}
	B = t
w:
	er = m.G1
	if er == 0 {
		goto x
	}
	ay = b8
	a2 = b9
	ao = ca
	a3 = cb
y:
	et = m.G1
	if et == 0 {
		goto z
	}
	f = aZ
	cf = a0
	h = a1
A:
	i = ab
	cg = ay
	x = a2
	ch = aV
	ci = aW
	z = aX
	G = aY
	j = cf
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eu = m.G1
	if eu == 0 {
		goto C
	}
	J = cg
	az = x
	aA = ch
	aq = ci
	e = G
D:
	ex = m.G1
	if ex == 0 {
		goto E
	}
	a8 = az
	ad = aA
	ae = aq
	af = z
F:
	ey = m.G1
	if ey == 0 {
		goto G
	}
	aB = J
	ar = a8
H:
	eA = m.G1
	cu = 0
	if base.B2i32(eA == cu)|base.B2i32(B == cu) != 0 {
		goto I
	}
J:
	eC = m.G1
	if eC == 0 {
		l = i
		n = aB
		s = ar
		o = ad
		p = ae
		q = af
		r = e
		goto a
	}
	a9 = aB
	aC = ar
K:
	eD = m.G1
	if eD == 0 {
		goto L
	}
	ba = i
M:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(B == 1) != 0 {
		goto N
	}
O:
	eG = m.G1
	if eG == 0 {
		goto P
	}
	b = ba
	d = a9
	C = aC
	K = ad
	cx = ae
	as = af
Q:
	eH = m.G1
	if eH == 0 {
		goto R
	}
	bl = cx
S:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(B == 2) != 0 {
		goto T
	}
U:
	f5 = m.G1
	if f5 == 0 {
		goto V
	}
	bm = b
	bn = d
	bo = C
	bp = K
	bq = bl
	br = as
W:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(B == 3) != 0 {
		goto X
	}
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	bs = bm
	bt = bn
	bu = bo
	bv = bp
	aQ = bq
	bw = br
	bx = e
i:
	f9 = m.G1
	if f9 == 0 {
		goto aa
	}
ab:
	l = bs
	n = bt
	s = bu
	o = bv
	p = aQ
	q = bw
	r = bx
a:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	dw = s
	dx = j
ad:
	bz = l
	dy = n
	dz = dw
	dA = o
	dB = p
	dC = q
	dD = r
	dE = f
	dF = dx
	dG = h
ae:
	gb = m.G1
	if gb == 0 {
		goto af
	}
ag:
	bA = bz
	bB = dy
	bC = dz
	bD = dA
	bE = dB
	bF = dC
	bG = dD
	bH = dE
	bI = dF
	bJ = dG
j:
	gc = m.G1
	if gc == 0 {
		goto ah
	}
	bK = bA
	bL = bB
	bM = bC
	bN = bD
	aR = bE
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
ai:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(B == 4) != 0 {
		goto aj
	}
ak:
	gJ = m.G1
	if gJ == 0 {
		goto al
	}
	bW = bK
	aT = bL
	bX = bM
	bY = bN
	bZ = aR
	b0 = bO
	b1 = bP
	b2 = bQ
	b3 = bR
	b4 = bS
am:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(B == 5) != 0 {
		goto an
	}
ao:
	hf = m.G1
	if hf == 0 {
		goto ap
	}
	dT = bW
	dU = aT
	dV = bX
	dW = bY
	dX = bZ
	dY = b0
	dZ = b1
	d0 = b2
	d1 = b3
	d2 = b4
aq:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(B == 6) != 0 {
		goto ar
	}
as:
	hi = m.G1
	if hi == 0 {
		goto at
	}
	m.StepsLeft = c
	return
t:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 48
	d7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+40))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+44))
	ej = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ab = d8
	b8 = ej
	b9 = d9
	aV = ea
	aW = eb
	aX = ec
	aY = ed
	aZ = ee
	a0 = ef
	ca = eg
	a1 = eh
	cb = ei
	goto u
b:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = aa
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = a3
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 48
	m.StepsLeft = c
	return
v:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	B = eq
	goto w
x:
	es = m.G0
	cc = es - 16
	m.G0 = cc
	cd = ab + 1328
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ay = base.B2i32(ce == 0)
	a2 = ce
	ao = cc
	a3 = cd
	goto y
z:
	if ay != 0 {
		bz = ab
		dy = ay
		dz = a2
		dA = aV
		dB = aW
		dC = aX
		dD = aY
		dE = aZ
		dF = a0
		dG = a1
		goto ae
	}
	f = ab + 776
	cf = 0
	h = ab + 780
	goto A
C:
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(j) < uint32(H) {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+768))) = H
	a4 = H << 2
	ck = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ev = base.B2i32(uint32(ck) <= uint32(a4))
	if uint32(ck) <= uint32(a4) {
		bA = i
		bB = ev
		bC = x
		bD = H
		bE = a4
		bF = z
		bG = G
		bH = f
		bI = j
		bJ = h
		goto j
	}
	I = H << 1
	ew = base.B2i32(1073741824 <= uint32(I))
	if 1073741824 <= uint32(I) {
		bK = i
		bL = ew
		bM = x
		bN = H
		aR = I
		bO = z
		bP = G
		bQ = f
		bR = j
		bS = h
		goto ai
	}
	a5 = H << 3
	ap = a5 + 8
	if uint32(ap) < uint32(a5) {
		bW = i
		aT = a5
		bX = x
		bY = ap
		bZ = I
		b0 = z
		b1 = G
		b2 = f
		b3 = j
		b4 = h
		goto am
	}
	m.StepsLeft = c - 1
	ac = Fn9851(m, x, ap)
	a = m.M
	c = m.StepsLeft
	cl = base.B2i32(ac == 0)
	if ac == 0 {
		dT = i
		dU = cl
		dV = ac
		dW = ap
		dX = I
		dY = z
		dZ = G
		d0 = f
		d1 = j
		d2 = h
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i+1328))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = I
	bA = i
	bB = cl
	bC = ac
	bD = ap
	bE = I
	bF = z
	bG = G
	bH = f
	bI = j
	bJ = h
	goto j
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	cm = int32(uint32(a7&224) >> 5)
	cn = cm & 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cn)
	J = a6
	az = cn
	aA = a7
	aq = a7&31 - 12
	e = cm
	goto D
au:
	cj = x + j<<2 + 8
	if cj != 0 {
		goto aw
	}
	goto av
E:
	switch aq {
	case 0:
	default:
		bm = i
		bn = J
		bo = az
		bp = aA
		bq = aq
		br = z
		goto W
	case 14:
		b = i
		d = J
		C = az
		K = aA
		cx = aq
		as = z
		goto Q
	}
	co = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cp = co & -2
	cq = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	a8 = cp
	ad = co
	ae = cq
	af = base.B2i32(cq == 0)
	goto F
G:
	if af != 0 {
		a9 = J
		aC = a8
		goto K
	}
	cr = J + 20
	cs = ad & 1
	if cs != 0 {
		goto ax
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = ez
ay:
	aB = cs
	ar = ct
	goto H
ax:
	ct = cr
	goto ay
I:
	m.StepsLeft = c - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, ar, i)
	a = m.M
	c = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		Q = i
		R = aB
		S = ar
		T = ad
		U = ae
		V = af
		W = e
		X = f
		Y = j
		Z = h
		aa = 0
		goto b
	}
	goto J
L:
	cv = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = cv
	ba = cv
	goto M
N:
	m.StepsLeft = c - 1
	Fn4013(m, 16810344, ao)
	a = m.M
	c = m.StepsLeft
	cw = 1
	eF = m.G1
	if eF == cw {
		Q = ba
		R = a9
		S = aC
		T = ad
		U = ae
		V = af
		W = e
		X = f
		Y = j
		Z = h
		aa = cw
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	at = int32(uint32(K)>>12) & 31
	switch at {
	case 0:
		goto az
	default:
	case 7:
		goto aA
	case 11:
		goto aB
	case 14:
		goto aC
	}
	bl = at
	goto S
aC:
	df = d + 12
	dg = 0
	dh = base.B2i32(K&262144 == dg)
	if dh == dg {
		goto aD
	}
	bj = df
aE:
	di = d + 4
	aM = *(*int32)(unsafe.Add(a, uint32(di)))
	fP = base.B2i32(aM == 0)
	if aM == 0 {
		l = b
		n = fP
		s = bj
		o = dh
		p = at
		q = aM
		r = e
		goto a
	}
	aN = bj
	dj = 0
	O = aM
	am = e
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = *(*int32)(unsafe.Add(a, uint32(aN)))
	fQ = base.B2i32(an == 0)
	if an == 0 {
		P = fQ
		y = O
		F = am
		goto c
	}
	dk = an & 3
	if dk != 0 {
		P = dk
		y = O
		F = am
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(an&-65536)))
	fR = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fR == 0 {
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	if fS == b {
		goto k
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if fT&128 == 0 {
		P = ax
		y = O
		F = am
		goto c
	}
k:
	hC = *(*int64)(unsafe.Add(a, uint32(ax+8)))
	fU = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	dl = base.I32_wrap_i64(int64(uint64(hC*base.I64_extend_i32_u(an-fU)) >> 48))
	fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dl)>>3)&8188+ax+316)))
	dm = 0
	dn = base.B2i32(int32(uint32(fV)>>(uint(dl)%32))&1 == dm)
	if dn == dm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	P = dn
	y = O
	F = am
c:
	du = aN + 4
	aP = dj + 1
	f2 = base.B2i32(uint32(aP) < uint32(y))
	if uint32(aP) < uint32(y) {
		aN = du
		dj = aP
		O = y
		am = F
		goto aF
	}
	l = b
	n = f2
	s = du
	o = aP
	p = P
	q = y
	r = F
	goto a
az:
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ak == 0 {
		goto l
	}
	bi = 1
	if ak == 0 {
		al = bi
		goto d
	}
	if ak&3 != 0 {
		al = bi
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ak&-65536)))
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fy == 0 {
		goto m
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aK+36)))
	if fz == b {
		goto m
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if fA&128 == 0 {
		al = bi
		goto d
	}
m:
	c7 = 0
	hA = *(*int64)(unsafe.Add(a, uint32(aK+8)))
	fB = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	c8 = base.I32_wrap_i64(int64(uint64(hA*base.I64_extend_i32_u(ak-fB)) >> 48))
	fC = *(*int32)(unsafe.Add(a, uint32(aK+int32(uint32(c8)>>3)&8188+316)))
	if int32(uint32(fC)>>(uint(c8)%32))&1 == c7 {
		al = c7
		goto d
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b+776))))
	if fD != 1 {
		goto aH
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fE&32 != 0 {
		al = 1
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+780)))
	aL = *(*int32)(unsafe.Add(a, uint32(c9&-65536)))
	da = aL + 28
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	fG = fF | 2
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(fG)
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(b+776))) = uint8(fH)
	db = 1
	hB = *(*int64)(unsafe.Add(a, uint32(aL+8)))
	fI = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	dc = base.I32_wrap_i64(int64(uint64(hB*base.I64_extend_i32_u(c9-fI)) >> 48))
	dd = aL + int32(uint32(dc)>>3)&8188 + 1084
	fJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = int32(int64(fJ) | int64(db<<(uint(dc)%32)))
	al = db
d:
	de = al
aI:
	if de == 0 {
		goto aJ
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+3)))
	if fM&2 != 0 {
		goto aK
	}
l:
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fN & -513
aK:
	l = b
	n = d
	s = C
	o = K
	p = at
	q = as
	r = e
	goto a
aA:
	be = 0
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E == be {
		goto n
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(E+86))))
	if e2&32 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(E+108)))
	if N == d {
		aH = 0
		goto h
	}
	cQ = 0
	if N == cQ {
		aH = cQ
		goto h
	}
	bf = 1
	if N == 0 {
		ah = bf
		goto e
	}
	if N&3 != 0 {
		ah = bf
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N&-65536)))
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if e3 == 0 {
		goto o
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aF+36)))
	if e4 == b {
		goto o
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if e5&128 == 0 {
		ah = bf
		goto e
	}
o:
	cR = 0
	hw = *(*int64)(unsafe.Add(a, uint32(aF+8)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	cS = base.I32_wrap_i64(int64(uint64(hw*base.I64_extend_i32_u(N-e6)) >> 48))
	e7 = *(*int32)(unsafe.Add(a, uint32(aF+int32(uint32(cS)>>3)&8188+316)))
	if int32(uint32(e7)>>(uint(cS)%32))&1 == cR {
		ah = cR
		goto e
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+776))))
	if e8 != 1 {
		goto aL
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if e9&32 != 0 {
		ah = 1
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+780)))
	aG = *(*int32)(unsafe.Add(a, uint32(cT&-65536)))
	cU = aG + 28
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	fb = fa | 2
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(fb)
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(b+776))) = uint8(fc)
	cV = 1
	hx = *(*int64)(unsafe.Add(a, uint32(aG+8)))
	fd = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	cW = base.I32_wrap_i64(int64(uint64(hx*base.I64_extend_i32_u(cT-fd)) >> 48))
	cX = aG + int32(uint32(cW)>>3)&8188 + 1084
	fe = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = int32(int64(fe) | int64(cV<<(uint(cW)%32)))
	ah = cV
e:
	cY = ah
aM:
	if cY == 0 {
		goto aN
	}
	fg = *(*int32)(unsafe.Add(a, uint32(E+108)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+3)))
	aH = int32(uint32(fh&2) >> 1)
h:
	ai = *(*int32)(unsafe.Add(a, uint32(E+104)))
	if ai == 0 {
		bh = be
		goto p
	}
	bg = 1
	if ai == 0 {
		aj = bg
		goto f
	}
	if ai&3 != 0 {
		aj = bg
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ai&-65536)))
	fi = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fi == 0 {
		goto q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aI+36)))
	if fj == b {
		goto q
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if fk&128 == 0 {
		aj = bg
		goto f
	}
q:
	cZ = 0
	hy = *(*int64)(unsafe.Add(a, uint32(aI+8)))
	fl = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	c0 = base.I32_wrap_i64(int64(uint64(hy*base.I64_extend_i32_u(ai-fl)) >> 48))
	fm = *(*int32)(unsafe.Add(a, uint32(aI+int32(uint32(c0)>>3)&8188+316)))
	if int32(uint32(fm)>>(uint(c0)%32))&1 == cZ {
		aj = cZ
		goto f
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b+776))))
	if fn != 1 {
		goto aO
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if fo&32 != 0 {
		aj = 1
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b+780)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c1&-65536)))
	c2 = aJ + 28
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	fq = fp | 2
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(fq)
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(b+776))) = uint8(fr)
	c3 = 1
	hz = *(*int64)(unsafe.Add(a, uint32(aJ+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	c4 = base.I32_wrap_i64(int64(uint64(hz*base.I64_extend_i32_u(c1-fs)) >> 48))
	c5 = aJ + int32(uint32(c4)>>3)&8188 + 1084
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = int32(int64(ft) | int64(c3<<(uint(c4)%32)))
	aj = c3
f:
	c6 = aj
aP:
	if c6 == 0 {
		goto aQ
	}
	fv = *(*int32)(unsafe.Add(a, uint32(E+104)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+3)))
	bh = int32(uint32(fw&2) >> 1)
p:
	if bh|aH != 0 {
		goto aR
	}
n:
	fx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fx & -513
aR:
	l = b
	n = d
	s = C
	o = K
	p = at
	q = as
	r = e
	goto a
aB:
	A = d + 4
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	eI = base.B2i32(g == 10)
	if g == 10 {
		l = b
		n = d
		s = C
		o = g
		p = A
		q = eI
		r = e
		goto a
	}
	eJ = base.B2i32(g == 0)
	if g == 0 {
		L = g
		D = eJ
		k = e
		goto g
	}
	cy = g & 3
	if cy != 0 {
		L = g
		D = cy
		k = e
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	eK = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eK == 0 {
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(au+36)))
	if eL == b {
		goto r
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if eM&128 == 0 {
		L = g
		D = au
		k = e
		goto g
	}
r:
	hs = *(*int64)(unsafe.Add(a, uint32(au+8)))
	eN = *(*int32)(unsafe.Add(a, uint32(au+4)))
	bb = base.I32_wrap_i64(int64(uint64(hs*base.I64_extend_i32_u(g-eN)) >> 48))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>3)&8188+au+316)))
	bc = base.B2i32(int32(uint32(cz)>>(uint(bb)%32))&1 == 0)
	if int32(uint32(cz)>>(uint(bb)%32))&1 == 0 {
		bs = b
		bt = d
		bu = C
		bv = g
		aQ = A
		bw = bc
		bx = e
		goto i
	}
	if C == 0 {
		L = g
		D = bc
		k = e
		goto g
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eO&32 != 0 {
		L = g
		D = bc
		k = 1
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	cA = aD + 28
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	eQ = eP | 2
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(eQ)
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cB)
	ht = *(*int64)(unsafe.Add(a, uint32(aD+8)))
	eR = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	cC = base.I32_wrap_i64(int64(uint64(ht*base.I64_extend_i32_u(d-eR)) >> 48))
	cD = int32(uint32(cC)>>3)&8188 + aD + 1084
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = int32(int64(cE) | int64(int32(1)<<(uint(cC)%32)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF
	L = cF
	D = cE
	k = cB
g:
	v = *(*int32)(unsafe.Add(a, uint32(d+8)))
	eS = base.B2i32(v == 0)
	if v == 0 {
		l = b
		n = eS
		s = v
		o = L
		p = A
		q = D
		r = k
		goto a
	}
	cG = v & 3
	if cG != 0 {
		l = b
		n = cG
		s = v
		o = L
		p = A
		q = D
		r = k
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(v&-65536)))
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eT == 0 {
		goto s
	}
	eU = *(*int32)(unsafe.Add(a, uint32(av+36)))
	if eU == b {
		goto s
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	eV = base.B2i32(cH&128 == 0)
	if cH&128 == 0 {
		l = b
		n = av
		s = v
		o = eV
		p = A
		q = D
		r = k
		goto a
	}
s:
	hu = *(*int64)(unsafe.Add(a, uint32(av+8)))
	eW = *(*int32)(unsafe.Add(a, uint32(av+4)))
	ag = base.I32_wrap_i64(int64(uint64(hu*base.I64_extend_i32_u(v-eW)) >> 48))
	aw = int32(uint32(ag)>>3) & 8188
	cI = *(*int32)(unsafe.Add(a, uint32(aw+av+316)))
	eX = base.B2i32(int32(uint32(cI)>>(uint(ag)%32))&1 == 0)
	if int32(uint32(cI)>>(uint(ag)%32))&1 == 0 {
		bs = b
		bt = eX
		bu = v
		bv = ag
		aQ = A
		bw = aw
		bx = k
		goto i
	}
	cJ = base.B2i32(k&1 == 0)
	if k&1 == 0 {
		l = b
		n = cJ
		s = v
		o = ag
		p = A
		q = aw
		r = k
		goto a
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eY&32 != 0 {
		l = b
		n = cJ
		s = v
		o = ag
		p = A
		q = aw
		r = k
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(cK&-65536)))
	cL = aE + 28
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cM = eZ | 2
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cM)
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e0)
	hv = *(*int64)(unsafe.Add(a, uint32(aE+8)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	cN = base.I32_wrap_i64(int64(uint64(hv*base.I64_extend_i32_u(cK-e1)) >> 48))
	bd = aE + int32(uint32(cN)>>3)&8188 + 1084
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	cP = int32(int64(cO) | int64(int32(1)<<(uint(cN)%32)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cP
	l = b
	n = cP
	s = bd
	o = cO
	p = cM
	q = aw
	r = k
	goto a
aL:
	cY = 1
	goto aM
aN:
	ff = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(E+108))) = ff
	aH = 0
	goto h
aO:
	c6 = 1
	goto aP
aQ:
	fu = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(E+104))) = fu
	bh = be
	goto p
aH:
	de = 1
	goto aI
aJ:
	fK = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = fK
	goto l
aD:
	fO = *(*int32)(unsafe.Add(a, uint32(df)))
	bj = fO
	goto aE
aG:
	bk = am & 1
	if bk == 0 {
		goto aS
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fW&32 != 0 {
		goto aT
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(do&-65536)))
	dp = aO + 28
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	fY = fX | 2
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(fY)
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dq)
	hD = *(*int64)(unsafe.Add(a, uint32(aO+8)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	dr = base.I32_wrap_i64(int64(uint64(hD*base.I64_extend_i32_u(do-fZ)) >> 48))
	ds = int32(uint32(dr)>>3)&8188 + aO + 1084
	f0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = int32(int64(f0) | int64(int32(1)<<(uint(dr)%32)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	f1 = *(*int32)(unsafe.Add(a, uint32(di)))
	P = dt
	y = f1
	F = dq
	goto c
aS:
	P = bk
	y = O
	F = 0
	goto c
aT:
	P = bk
	y = O
	F = 1
	goto c
T:
	m.StepsLeft = c - 1
	Fn4013(m, 16875263, 0)
	a = m.M
	c = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		Q = b
		R = d
		S = C
		T = K
		U = bl
		V = as
		W = e
		X = f
		Y = j
		Z = h
		aa = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = c - 1
	Fn4013(m, 17005963, 0)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		Q = bm
		R = bn
		S = bo
		T = bp
		U = bq
		V = br
		W = e
		X = f
		Y = j
		Z = h
		aa = 3
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 10
	goto ab
ac:
	dv = j + 1
	by = *(*int32)(unsafe.Add(a, uint32(a3)))
	if by != 0 {
		i = l
		cg = n
		x = by
		ch = o
		ci = p
		z = q
		G = r
		j = dv
		goto B
	}
	dw = by
	dx = dv
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(bz+768))) = 0
	goto ag
ah:
	m.G0 = ao + 16
	m.StepsLeft = c
	return
aj:
	dH = 0
	ge = m.G1
	if ge == 2 {
		goto aU
	}
	bT = aR
	dJ = dH
aV:
	gl = m.G1
	if gl == 2 {
		goto aW
	}
	dK = dH
aX:
	gt = m.G1
	if gt == 0 {
		goto aY
	}
	bU = bT
	bV = dJ
aZ:
	gw = m.G1
	dL = 0
	if base.B2i32(gw == dL)|base.B2i32(dK == dL) != 0 {
		goto a0
	}
a1:
	gy = m.G1
	if gy == 0 {
		goto a2
	}
a3:
	gI = m.G1
	if gI == 1 {
		Q = bK
		R = bL
		S = bM
		T = bN
		U = aR
		V = bO
		W = bP
		X = bQ
		Y = bR
		Z = bS
		aa = 4
		goto b
	}
	goto ak
aU:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(dI)))
	gk = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	bT = gj
	dJ = gk
	goto aV
a4:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bU
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bV
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	goto a3
aW:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	dK = gs
	goto aX
aY:
	gu = m.G0
	aS = gu - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = bT
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 4
	gv = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = gv
	bV = aS
	goto aZ
a0:
	m.StepsLeft = c - 1
	Fn3993(m, bU, 16959708, bV)
	a = m.M
	c = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto a4
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dN = 0
	gL = m.G1
	if gL == 2 {
		goto a5
	}
	b5 = aT
	dP = dN
a6:
	gS = m.G1
	if gS == 2 {
		goto a7
	}
	dQ = dN
a8:
	gZ = m.G1
	if gZ == 0 {
		goto a9
	}
	b6 = b5
	b7 = dP
ba:
	g2 = m.G1
	dR = 0
	if base.B2i32(g2 == dR)|base.B2i32(dQ == dR) != 0 {
		goto bb
	}
bc:
	g4 = m.G1
	if g4 == 0 {
		goto bd
	}
be:
	he = m.G1
	if he == 1 {
		Q = bW
		R = aT
		S = bX
		T = bY
		U = bZ
		V = b0
		W = b1
		X = b2
		Y = b3
		Z = b4
		aa = 5
		goto b
	}
	goto ao
a5:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 8
	gP = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	gR = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	b5 = gQ
	dP = gR
	goto a6
bf:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = b6
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = b7
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	goto be
a7:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	dQ = gY
	goto a8
a9:
	g0 = m.G0
	aU = g0 - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = b5
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 8
	g1 = *(*int32)(unsafe.Add(a, _consts[5]))
	b6 = g1
	b7 = aU
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn3993(m, b6, 16959664, b7)
	a = m.M
	c = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto bf
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = c - 1
	Fn4013(m, 16901297, 0)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		Q = dT
		R = dU
		S = dV
		T = dW
		U = dX
		V = dY
		W = dZ
		X = d0
		Y = d1
		Z = d2
		aa = 6
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, gM, gN, gO, gP, gQ, K, gR, gS, gT, gU, gV, gW, gX, G, ac int32
	var p, dR, dS, x, dT, gY, gZ, g0, g1, g2, g3, g4, d, g5, g6, dU int32
	var bU, l, g7, bV, bW, g8, dV, bX, bY, bZ, g9, dW, dX, ha, hb, dY int32
	var dZ, d0, hc, b0, D, aE, hd, aF, he, hf, hg, d1, hh, d2, o, hi int32
	var aG, hj, d3, ad, c, hk, d4, hl, aH, hm, hn, ho, hp, hq, aI, hr int32
	var hs, ht, hu, aJ, b1, d5, d6, hv, hw, hx, hy, hz, hA, hB, d7, hC int32
	var hD, hE, b2, b3, hF, d8, hG, hH, d9, hI, hJ, hK, hL, hM, hN, hO int32
	var aK, hP, hQ, hR, ea, hS, aL, hT, eb, hU, ae, hV, b4, hW, hX, hY int32
	var hZ, h0, ec, h1, h2, aM, ed, h3, h4, h5, h6, h7, h8, h9, ee, ia int32
	var ef, L, eg, ib, ic, id, eh, ie, ig, b5, ih, ei, ii, ij, ik, il int32
	var im, in, io, ej, ip, iq, ir, ek, is, af, it, iu, iv, aN, iw, ix int32
	var I, aO, iy, aP, iz, iA, iB, iC, iD, b6, iE, iF, iG, y, el, em int32
	var iH, iI, iJ, iK, iL, iM, iN, en, iO, eo, aQ, b7, ep, iP, eq, er int32
	var b8, aR, iQ, es, b9, iR, et, iS, iT, ca, iU, iV, iW, iX, eu, ev int32
	var Q, cb, iY, ew, iZ, cc, ex, i0, i1, i2, i3, i4, i5, i6, i7, i8 int32
	var cd, i9, ja, jb, ag, jc, aS, jd, aT, ey, ez, aU, ce, je, jf, aV int32
	var R, n, jg, jh, eA, aW, eB, aX, q, ji, eC, jj, jk, jl, S, jm int32
	var eD, eE, cf, H, jn, jo, jp, eF, cg, E, jq, ch, eG, eH, aY, v int32
	var jr, js, jt, ju, jv, eI, ci, jw, aZ, jx, jy, jz, jA, jB, cj, jC int32
	var jD, jE, z, eJ, eK, jF, jG, jH, jI, jJ, jK, jL, eL, jM, eM, a0 int32
	var ck, eN, jN, eO, eP, cl, a1, jO, eQ, cm, jP, eR, jQ, jR, cn, jS int32
	var jT, jU, jV, eS, eT, T, co, jW, eU, jX, cp, eV, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, cq, j7, j8, j9, ah, ka, a2, kb, eW, cr, kc int32
	var kd, ke, cs, kf, t, u, kg, eX, kh, ki, ai, kj, eY, kk, a3, kl int32
	var km, kn, ko, kp, a4, kq, kr, ks, kt, a5, ct, eZ, e0, ku, kv, kw int32
	var kx, ky, kz, kA, e1, kB, kC, kD, cu, cv, kE, e2, kF, kG, e3, kH int32
	var kI, kJ, kK, kL, kM, kN, a6, kO, kP, kQ, e4, kR, a7, kS, a8, kT int32
	var a9, kU, cw, kV, kW, kX, kY, kZ, e5, k0, k1, ba, e6, k2, k3, k4 int32
	var k5, k6, k7, k8, e7, k9, e8, N, e9, la, lb, lc, fa, ld, le, cx int32
	var lf, fb, lg, lh, li, lj, lk, ll, lm, fc, ln, lo, lp, fd, lq, aj int32
	var lr, ls, lt, fe, bb, ff, bc, J, cy, lu, bd, lv, lw, lx, ly, lz int32
	var cz, lA, lB, lC, A, fg, fh, lD, lE, lF, lG, lH, lI, lJ, fi, lK int32
	var fj, be, cA, fk, lL, fl, fm, cB, bf, lM, fn, cC, lN, fo, lO, lP int32
	var cD, lQ, lR, lS, lT, fp, fq, U, cE, lU, fr, lV, cF, fs, lW, lX int32
	var lY, lZ, l3, l4, l5, l6, l7, cG, l8, l9, ma, ak, mb, al, mc, cH int32
	var md, bg, me, mf, mg, mh, ft, am, V, w, mi, bh, mj, mk, ml, mm int32
	var mn, bi, mo, mp, mq, mr, O, fu, fv, fw, ms, mt, mu, mv, mw, mx int32
	var my, bj, mz, cI, bk, an, cJ, mA, fx, fy, cK, bl, mB, fz, cL, mC int32
	var fA, mD, mE, cM, mF, mG, fB, mH, fC, fD, fE, bm, mI, mJ, ao, mK int32
	var mL, fF, mM, cN, mN, cO, mO, mP, cP, cQ, cR, cS, mQ, mR, mS, mT int32
	var mU, mV, bn, mW, mX, mY, mZ, m0, m1, fG, cT, fH, m2, m3, m4, cU int32
	var fI, m5, m6, cV, bo, cW, F, m7, cX, m8, m9, na, nb, nc, bp, nd int32
	var ne, nf, ng, s, cY, cZ, fJ, nh, ni, nj, nk, nl, nm, nn, ap, no int32
	var aq, np, nq, bq, br, fK, fL, nr, fM, ns, nt, nu, fN, W, nv, nw int32
	var nx, fO, ny, c0, nz, X, ar, nA, nB, nC, fP, fQ, nD, nE, c1, nF int32
	var nG, nH, bs, bt, bu, nI, nJ, nK, nL, nM, nN, bv, nO, nP, nQ, fR int32
	var nR, r, nS, nT, fS, nU, Y, B, nV, fT, nW, nX, nY, nZ, n0, fU int32
	var c2, n1, bw, n2, n3, n4, n5, n6, c3, n7, n8, n9, C, fV, fW, oa int32
	var ob, oc, od, oe, of, og, fX, oh, fY, bx, c4, fZ, oi, f0, f1, c5 int32
	var by, oj, f2, c6, ok, f3, ol, om, c7, on, oo, op, oq, f4, f5, Z int32
	var c8, or, f6, os, c9, f7, ot, ou, ov, ow, ox, oy, oz, oA, oB, da int32
	var oC, oD, oE, as, oF, bz, oG, f8, db, oH, oI, oJ, f9, at, oK, ga int32
	var gb, au, av, aw, ax, ay, oL, oM, dc, dd, de, df, dg, dh, oN, oO int32
	var bA, oP, oQ, oR, az, aA, aa, aB, aC, aD, oS, oT, oU, gc, di, dj int32
	var dk, dl, dm, oV, oW, bB, oX, oY, oZ, dn, bC, bD, bE, bF, bG, o0 int32
	var do, o1, o2, o3, o4, o5, gd, o6, o7, ge, gf, o8, o9, pa, pb, pc int32
	var pd, pe, gg, pf, pg, dp, gh, dq, dr, ph, gi, pi, pj, pk, pl, pm int32
	var pn, po, pp, gj, pq, pr, ps, pt, pu, pv, bH, pw, px, py, gk, ds int32
	var dt, du, dv, dw, pz, pA, bI, pB, pC, pD, gl, dx, dy, dz, dA, dB int32
	var pE, pF, bJ, pG, pH, pI, dC, bK, bL, bM, bN, bO, pJ, dD, pK, pL int32
	var pM, pN, pO, gm, pP, pQ, gn, gp, pR, pS, pT, pU, pV, pW, pX, gq int32
	var pY, pZ, dE, gr, dF, dG, p0, gs, p1, p2, p3, p4, p5, p6, p7, p8 int32
	var gt, p9, qa, qb, qc, qd, qe, bP, qf, qg, qh, gu, gv, bQ, dH, dI int32
	var dJ, qi, qj, qk, bR, bS, ql, qm, qn, qo, qp, qq, dK, qr, qs, qt int32
	var bT, dL, dM, qu, qv, qw, qx, qy, qz, qA, dN, qB, gw, qC, qD, dO int32
	var qE, gx, qF, qG, gy, gz, qH, qI, qJ, qK, qL, qM, dP, qN, qO, qP int32
	var qQ, qR, gA, gB, gC, gD, gE, gF, qS, gG, qT, qU, qV, qW, qX, qY int32
	var qZ, gH, q0, q1, q2, q3, q4, q5, q6, gI, q7, q8, dQ, q9, gJ, gK int32
	var ra, rb, rc, rd, re, rf, rg, gL, rh, ri, rj, rk, rl, rm, rn, e int32
	var f, g, h, i, j, k, ro, rp, rq, rr, rs, rt, P, ru, rv, rw int32
	ab = 0
	gM = m.G1
	if gM == 2 {
		goto C
	}
	G = l0
	ac = l1
	p = l2
	dR = ab
	dS = ab
	x = ab
	dT = ab
D:
	gY = m.G1
	if gY == 2 {
		goto E
	}
	d = ab
F:
	g5 = m.G1
	if g5 == 0 {
		goto G
	}
	bU = dR
	l = dS
H:
	g7 = m.G1
	if g7|bU == 0 {
		goto I
	}
	bX = ac
	bY = bU
	bZ = dT
J:
	g9 = m.G1
	dW = 0
	if base.B2i32(g9 == dW)|base.B2i32(d == dW) != 0 {
		goto K
	}
L:
	hb = m.G1
	if hb == 0 {
		goto M
	}
	dY = bX
	dZ = bY
	d0 = bZ
N:
	hc = m.G1
	if hc == 0 {
		goto O
	}
P:
	b0 = dY
	D = dZ
	aE = d0
Q:
	hd = m.G1
	if hd != 0 {
		goto R
	}
	aF = base.B2i32(D&1 == 0)
S:
	he = m.G1
	if aF|he != 0 {
		goto T
	}
	o = D >> 1
U:
	hi = m.G1
	if hi != 0 {
		goto V
	}
	aG = base.B2i32(o < 0)
W:
	hj = m.G1
	if hj == 0 {
		goto X
	}
	ad = aG
	c = aE
Y:
	hk = m.G1
	if ad != 0 {
		goto Z
	}
	d4 = 1
aa:
	if d4 != 0 {
		goto ab
	}
	eb = ad
ac:
	hU = m.G1
	if hU != 0 {
		goto ad
	}
	ae = l + 44
ae:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 3) != 0 {
		goto af
	}
	af = D
ag:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 4) != 0 {
		goto ah
	}
ai:
	iv = m.G1
	if iv == 0 {
		goto aj
	}
	I = ae
	aO = af
ak:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 5) != 0 {
		goto al
	}
	aS = x
am:
	jd = m.G1
	if jd == 0 {
		goto an
	}
	aU = aO
	ce = aS
ao:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(d == 6) != 0 {
		goto ap
	}
aq:
	aV = I
	R = aU
	n = ce
l:
	jg = m.G1
	if jg == 0 {
		goto ar
	}
	aX = aV
	q = R
as:
	ji = m.G1
	if aX != 0 {
		goto at
	}
	eC = 1
au:
	if eC != 0 {
		goto av
	}
aw:
	jl = m.G1
	if jl == 0 {
		goto ax
	}
	cf = aX
	H = p
ay:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
aA:
	jp = m.G1
	if jp == 0 {
		goto aB
	}
	E = cf
aC:
	jq = m.G1
	if jq == 0 {
		goto aD
	}
	aY = o
	v = H
aE:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 9) != 0 {
		goto aF
	}
aG:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	jv = m.G1
	if jv == 0 {
		goto aJ
	}
	ci = aY
aK:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
	a2 = ci
aM:
	kb = m.G1
	if kb == 0 {
		goto aN
	}
	cr = a2
aO:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(d == 12) != 0 {
		goto aP
	}
	cs = cr
aQ:
	kf = m.G1
	if kf == 0 {
		au = cs
		av = E
		aw = v
		ax = q
		ay = n
		goto f
	}
	t = cs
	u = v
aR:
	kg = m.G1
	if kg == 0 {
		goto aS
	}
	ai = E
aT:
	kj = m.G1
	if ai != 0 {
		goto aU
	}
	eY = 1
aV:
	if eY != 0 {
		goto aW
	}
	a8 = q
aX:
	kT = m.G1
	if kT != 0 {
		goto aY
	}
	a9 = l + 44
aZ:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(d == 14) != 0 {
		goto a0
	}
	aj = a9
a1:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
a3:
	lt = m.G1
	if lt == 0 {
		goto a4
	}
	bc = aj
	J = a8
	cy = n
a5:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(d == 16) != 0 {
		goto a6
	}
	al = cy
a7:
	mc = m.G1
	if mc == 0 {
		goto a8
	}
	bg = bc
a9:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 17) != 0 {
		goto ba
	}
bb:
	mg = m.G1
	if mg == 0 {
		goto bc
	}
	ft = J
bd:
	am = bg
	V = ft
	w = al
m:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(d == 18) != 0 {
		goto be
	}
bf:
	m0 = m.G1
	if m0 == 0 {
		goto bg
	}
	bo = t
	cW = am
	F = V
bh:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(d == 19) != 0 {
		goto bi
	}
	r = bo
bj:
	nS = m.G1
	if nS == 0 {
		goto bk
	}
	Y = cW
	B = u
bl:
	nV = m.G1
	if Y != 0 {
		goto bm
	}
	fT = 1
bn:
	if fT == 0 {
		at = Y
		goto n
	}
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(d == 20) != 0 {
		goto bo
	}
bp:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(d == 21) != 0 {
		goto bq
	}
br:
	n0 = m.G1
	if n0 == 0 {
		goto bs
	}
	c2 = Y
bt:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(d == 22) != 0 {
		goto bu
	}
	bz = c2
bv:
	oG = m.G1
	if oG == 0 {
		goto bw
	}
	db = bz
bx:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(d == 23) != 0 {
		goto by
	}
	f9 = db
bz:
	at = f9
n:
	oK = m.G1
	if oK == 0 {
		goto bA
	}
	gb = r
bB:
	au = gb
	av = at
	aw = B
	ax = F
	ay = w
f:
	oL = m.G1
	if oL == 0 {
		goto bC
	}
	dc = au
	dd = av
	de = aw
	df = ax
	dg = ay
	dh = c
bD:
	oN = m.G1
	if oN == 0 {
		goto bE
	}
	bA = dc
bF:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(d == 24) != 0 {
		goto bG
	}
bH:
	oR = m.G1
	if oR == 0 {
		goto bI
	}
	az = bA
	aA = dd
	aa = de
	aB = df
	aC = dg
	aD = dh
o:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(d == 25) != 0 {
		goto bJ
	}
bK:
	oU = m.G1
	if oU == 0 {
		goto bL
	}
	gc = az
	di = aA
	dj = aa
	dk = aB
	dl = aC
	dm = aD
bM:
	oV = m.G1
	if oV == 0 {
		goto bN
	}
	bB = gc
bO:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(d == 26) != 0 {
		goto bP
	}
bQ:
	oZ = m.G1
	if oZ == 0 {
		goto bR
	}
	dn = bB
	bC = di
	bD = dj
	bE = dk
	bF = dl
	bG = dm
bS:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(d == 27) != 0 {
		goto bT
	}
bU:
	pu = m.G1
	if pu == 0 {
		goto bV
	}
	bH = dn
bW:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(d == 28) != 0 {
		goto bX
	}
bY:
	py = m.G1
	if py == 0 {
		goto bZ
	}
	gk = bH
	ds = bC
	dt = bD
	du = bE
	dv = bF
	dw = bG
b0:
	pz = m.G1
	if pz == 0 {
		goto b1
	}
	bI = gk
b2:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(d == 29) != 0 {
		goto b3
	}
b4:
	pD = m.G1
	if pD == 0 {
		goto b5
	}
	gl = bI
	dx = ds
	dy = dt
	dz = du
	dA = dv
	dB = dw
b6:
	pE = m.G1
	if pE == 0 {
		goto b7
	}
	bJ = gl
b8:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(d == 30) != 0 {
		goto b9
	}
ca:
	pI = m.G1
	if pI == 0 {
		goto cb
	}
	dC = bJ
	bK = dx
	bL = dy
	bM = dz
	bN = dA
	bO = dB
cc:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(d == 31) != 0 {
		goto cd
	}
ce:
	qd = m.G1
	if qd == 0 {
		goto cf
	}
	bP = dC
cg:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(d == 32) != 0 {
		goto ch
	}
ci:
	qh = m.G1
	if qh == 0 {
		goto cj
	}
	gu = bP
	gv = bK
	bQ = bL
	dH = bM
	dI = bN
	dJ = bO
ck:
	qi = m.G1
	if qi == 0 {
		goto cl
	}
	bR = gu
	bS = gv
cm:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(d == 33) != 0 {
		goto cn
	}
co:
	qR = m.G1
	if qR == 0 {
		goto cp
	}
	gA = bR
	gB = bS
	gC = bQ
	gD = dH
	gE = dI
	gF = dJ
cq:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(d == 34) != 0 {
		goto cr
	}
cs:
	rn = m.G1
	if rn == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 28
	gQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(K)))
	gS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+24))
	gX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	G = gR
	ac = gX
	p = gS
	dR = gT
	dS = gU
	x = gV
	dT = gW
	goto D
a:
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = k
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs + 4
	rt = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = j
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + 28
	m.StepsLeft = b
	return 0
E:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	d = g4
	goto F
G:
	g6 = m.G0
	dU = g6 - 48
	m.G0 = dU
	bU = base.B2i32(G <= 0)
	l = dU
	goto H
I:
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	bW = base.B2i32(G == 1)
	if G == 1 {
		dY = ac
		dZ = bV
		d0 = bW
		goto N
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = g8
	dV = base.B2i32(G == 2)
	if G == 2 {
		b0 = dV
		D = bV
		aE = bW
		goto Q
	}
	bX = dV
	bY = bV
	bZ = bW
	goto J
K:
	dX = 1
	m.StepsLeft = b - 1
	Fn8601(m, G, dX, 2)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == dX {
		e = G
		f = bX
		g = p
		h = bY
		i = x
		j = bZ
		k = 0
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 2
	goto P
R:
	aF = G
	goto S
T:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(d == 1) != 0 {
		goto cu
	}
	d2 = aF
cv:
	o = d2
	goto U
cu:
	m.StepsLeft = b - 1
	hg = Fn5901(m, D)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	hh = m.G1
	if hh == d1 {
		e = aF
		f = b0
		g = p
		h = D
		i = x
		j = aE
		k = d1
		goto a
	}
	d2 = hg
	goto cv
V:
	aG = b0
	goto W
X:
	if aG != 0 {
		dc = o
		dd = aG
		de = p
		df = D
		dg = x
		dh = aE
		goto bD
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ad = base.B2i32(d3 != 2)
	c = d3
	goto Y
Z:
	d4 = hk
	goto aa
ab:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(d == 2) != 0 {
		goto cw
	}
	aL = ad
cx:
	hT = m.G1
	if hT == 0 {
		goto cy
	}
	eb = aL
	goto ac
cw:
	aH = 0
	hm = m.G1
	if hm == 2 {
		goto cz
	}
	aJ = aH
	b1 = o
	d5 = aH
	d6 = aH
cA:
	hv = m.G1
	if hv == 2 {
		goto cB
	}
	d7 = aH
cC:
	hC = m.G1
	if hC == 0 {
		goto cD
	}
	b2 = d5
	b3 = d6
cE:
	hF = m.G1
	d8 = 0
	if base.B2i32(hF == d8)|base.B2i32(d7 == d8) != 0 {
		goto cF
	}
	d9 = aJ
cG:
	hI = m.G1
	if hI == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hS = m.G1
	if hS == 1 {
		e = o
		f = ad
		g = p
		h = D
		i = x
		j = c
		k = 2
		goto a
	}
	aL = ea
	goto cx
cz:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 16
	hq = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(aI)))
	hs = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = hr
	b1 = hs
	d5 = hu
	d6 = ht
	goto cA
cI:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = b2
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 16
	ea = 0
	goto s
cB:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	d7 = hB
	goto cC
cD:
	hD = *(*int32)(unsafe.Add(a, _consts[51]))
	hE = *(*int32)(unsafe.Add(a, _consts[7]))
	b2 = hE
	b3 = hD
	goto cE
cF:
	m.StepsLeft = b - 1
	hG = Fn7527(m, b2, aJ, b1, b3)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cI
	}
	d9 = hG
	goto cG
cH:
	ea = d9
	goto s
cy:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = aL
	aV = aL
	R = D
	n = x
	goto l
ad:
	ae = eb
	goto ae
af:
	b4 = 0
	hW = m.G1
	if hW == 2 {
		goto cJ
	}
	aM = ae
	ed = b4
cK:
	h3 = m.G1
	if h3 == 2 {
		goto cL
	}
	ee = b4
cM:
	ia = m.G1
	if ia == 0 {
		goto cN
	}
	L = ed
	eg = b4
cO:
	ib = m.G1
	if ib == 0 {
		goto cP
	}
cQ:
	id = m.G1
	eh = 0
	if base.B2i32(id == eh)|base.B2i32(ee == eh) != 0 {
		goto cR
	}
	b5 = L
cS:
	ih = m.G1
	if ih == 0 {
		goto cT
	}
cU:
	ei = b5
cV:
	ii = m.G1
	if ii == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	is = m.G1
	if is == 1 {
		e = o
		f = ae
		g = p
		h = D
		i = x
		j = c
		k = 3
		goto a
	}
	af = ek
	goto ag
cJ:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 8
	h0 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(ec)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	aM = h1
	ed = h2
	goto cK
cX:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aM
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = L
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 8
	ek = 0
	goto t
cL:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ee = h9
	goto cM
cN:
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	L = ef
	eg = base.B2i32(ef == 0)
	goto cO
cP:
	if eg != 0 {
		goto u
	}
	if L&3 != 0 {
		goto u
	}
	ic = *(*int32)(unsafe.Add(a, uint32(L)))
	if ic&31 == 5 {
		ei = L
		goto cV
	}
u:
	goto cQ
cR:
	m.StepsLeft = b - 1
	ie = Fn6094(m, L, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cX
	}
	b5 = ie
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(aM))) = b5
	goto cU
cW:
	ek = ei
	goto t
ah:
	m.StepsLeft = b - 1
	Fn7564(m, af)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		e = o
		f = ae
		g = p
		h = af
		i = x
		j = c
		k = 4
		goto a
	}
	goto ai
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(af+12)))
	iw = base.B2i32(o <= aN)
	if o <= aN {
		aV = iw
		R = aN
		n = x
		goto l
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l)+44))
	I = ix
	aO = aN
	goto ak
al:
	aP = 0
	iz = m.G1
	if iz == 2 {
		goto cY
	}
	y = I
	el = aP
	em = aP
cZ:
	iH = m.G1
	if iH == 2 {
		goto c0
	}
	en = aP
c1:
	iO = m.G1
	if iO == 0 {
		goto c2
	}
	aQ = el
	b7 = em
	ep = aP
c3:
	iP = m.G1
	if iP == 0 {
		goto c4
	}
	b8 = aQ
	aR = b7
c5:
	iQ = m.G1
	if aR != 0 {
		goto c6
	}
	es = 1
c7:
	b9 = 0
	iR = m.G1
	if base.B2i32(iR == b9)|base.B2i32(en == b9) != 0 {
		goto c8
	}
	et = b9
c9:
	if et != 0 {
		goto da
	}
	ca = b8
db:
	iU = m.G1
	if iU == 0 {
		goto dc
	}
	eu = ca
	ev = aR
dd:
	Q = eu
	cb = ev
de:
	iY = m.G1
	if iY == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	jc = m.G1
	if jc == 1 {
		e = o
		f = I
		g = p
		h = aO
		i = x
		j = c
		k = 5
		goto a
	}
	aS = ag
	goto am
cY:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(b6)))
	iF = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	y = iE
	el = iF
	em = iG
	goto cZ
dg:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = y
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = aR
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 12
	ag = 0
	goto b
c0:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	en = iN
	goto c1
c2:
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	aQ = eo
	b7 = -17
	ep = base.B2i32(uint32(eo&532676608) < 12582912)
	goto c3
c4:
	if ep != 0 {
		Q = aQ
		cb = b7
		goto de
	}
	eq = 127
	er = int32(uint32(aQ)>>22) & eq
	b8 = er
	aR = base.B2i32(er != eq)
	goto c5
c6:
	es = iQ
	goto c7
c8:
	et = es
	goto c9
da:
	m.StepsLeft = b - 1
	iS = Fn3568(m, y)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto dg
	}
	ca = iS
	goto db
dc:
	m.StepsLeft = b - 1
	iV = Fn3575(m, ca)
	a = m.M
	b = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	iX = *(*int32)(unsafe.Add(a, uint32(y)))
	eu = iX
	ev = -16 - iW
	goto dd
df:
	if Q&8192 == 0 {
		goto dh
	}
	if Q&1073745920 != 0 {
		goto di
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(y+20)))
	ag = i2
	goto b
dh:
	if y == 0 {
		goto g
	}
	if y&3 != 0 {
		goto g
	}
	if Q&31 != 26 {
		goto g
	}
	if Q&118810 == 53274 {
		goto g
	}
	if Q&131072 != 0 {
		goto dj
	}
	ew = 1610612736
dk:
	cc = ew
dl:
	ex = 66584576
	if cc&ex != ex {
		goto dm
	}
	m.StepsLeft = b - 1
	i0 = Fn4458(m, y)
	a = m.M
	b = m.StepsLeft
	ag = i0 + cb
	goto b
g:
	iZ = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cc = iZ
	goto dl
dj:
	ew = 1879048193
	goto dk
dm:
	ag = cb + (int32(uint32(cc)>>17)&508 + 12)
	goto b
di:
	i1 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ag = i1
	goto b
an:
	aT = o - aO
	ey = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ez = base.B2i32(uint32(aT) <= uint32(aS-ey))
	if uint32(aT) <= uint32(aS-ey) {
		aV = I
		R = aT
		n = ez
		goto l
	}
	aU = aT
	ce = ez
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7609(m, I, aU)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		e = o
		f = I
		g = p
		h = aU
		i = ce
		j = c
		k = 6
		goto a
	}
	goto aq
ar:
	jh = base.B2i32(p == 0)
	if p == 0 {
		az = o
		aA = jh
		aa = p
		aB = R
		aC = n
		aD = c
		goto o
	}
	eA = p & 3
	if eA != 0 {
		az = o
		aA = eA
		aa = p
		aB = R
		aC = n
		aD = c
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	eB = aW & 2048
	if eB != 0 {
		az = o
		aA = eB
		aa = p
		aB = aW
		aC = n
		aD = c
		goto o
	}
	aX = base.B2i32(aW&16415 != 16389)
	q = aW
	goto as
at:
	eC = ji
	goto au
av:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(d == 7) != 0 {
		goto dn
	}
do:
	goto aw
dn:
	m.StepsLeft = b - 1
	Fn7564(m, p)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		e = o
		f = aX
		g = p
		h = q
		i = n
		j = c
		k = 7
		goto a
	}
	goto do
ax:
	S = *(*int32)(unsafe.Add(a, uint32(p+12)))
	jm = base.B2i32(S == 0)
	if S == 0 {
		gc = o
		di = jm
		dj = S
		dk = q
		dl = n
		dm = c
		goto bM
	}
	eD = *(*int32)(unsafe.Add(a, uint32(S+8)))
	eE = base.B2i32(eD < 0)
	if eD < 0 {
		dn = o
		bC = eE
		bD = S
		bE = q
		bF = n
		bG = c
		goto bS
	}
	cf = eE
	H = S
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5016(m, H)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		e = o
		f = cf
		g = H
		h = q
		i = n
		j = c
		k = 8
		goto a
	}
	goto aA
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(H+96)))
	if eF != 0 {
		gk = o
		ds = eF
		dt = H
		du = q
		dv = n
		dw = c
		goto b0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H+56)))
	if cg != 0 {
		gl = o
		dx = cg
		dy = H
		dz = q
		dA = n
		dB = c
		goto b6
	}
	E = cg
	goto aC
aD:
	if o != 0 {
		t = o
		u = H
		goto aR
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	eH = base.B2i32(eG == 0)
	if eG == 0 {
		au = eH
		av = E
		aw = ch
		ax = q
		ay = n
		goto f
	}
	aY = eH
	v = ch
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn7564(m, v)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		e = aY
		f = E
		g = v
		h = q
		i = n
		j = c
		k = 9
		goto a
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn7561(m, v, 0)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		e = aY
		f = E
		g = v
		h = q
		i = n
		j = c
		k = 10
		goto a
	}
	goto aI
aJ:
	eI = base.B2i32(c != 2)
	if c != 2 {
		au = eI
		av = E
		aw = v
		ax = q
		ay = n
		goto f
	}
	ci = eI
	goto aK
aL:
	aZ = 0
	jx = m.G1
	if jx == 2 {
		goto dp
	}
	z = v
	eJ = aZ
	eK = aZ
dq:
	jF = m.G1
	if jF == 2 {
		goto dr
	}
	eL = aZ
ds:
	jM = m.G1
	if jM == 0 {
		goto dt
	}
	a0 = eJ
	ck = eK
	eN = aZ
du:
	jN = m.G1
	if jN == 0 {
		goto dv
	}
	cl = a0
	a1 = ck
dw:
	jO = m.G1
	if a1 != 0 {
		goto dx
	}
	eQ = 1
dy:
	cm = 0
	jP = m.G1
	if base.B2i32(jP == cm)|base.B2i32(eL == cm) != 0 {
		goto dz
	}
	eR = cm
dA:
	if eR != 0 {
		goto dB
	}
	cn = cl
dC:
	jS = m.G1
	if jS == 0 {
		goto dD
	}
	eS = cn
	eT = a1
dE:
	T = eS
	co = eT
dF:
	jW = m.G1
	if jW == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ka = m.G1
	if ka == 1 {
		e = ci
		f = E
		g = v
		h = q
		i = n
		j = c
		k = 11
		goto a
	}
	a2 = ah
	goto aM
dp:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 12
	jB = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(cj)))
	jD = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	z = jC
	eJ = jD
	eK = jE
	goto dq
dH:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = 0
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = z
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = a1
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 12
	ah = 0
	goto c
dr:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	eL = jL
	goto ds
dt:
	eM = *(*int32)(unsafe.Add(a, uint32(z)))
	a0 = eM
	ck = -17
	eN = base.B2i32(uint32(eM&532676608) < 12582912)
	goto du
dv:
	if eN != 0 {
		T = a0
		co = ck
		goto dF
	}
	eO = 127
	eP = int32(uint32(a0)>>22) & eO
	cl = eP
	a1 = base.B2i32(eP != eO)
	goto dw
dx:
	eQ = jO
	goto dy
dz:
	eR = eQ
	goto dA
dB:
	m.StepsLeft = b - 1
	jQ = Fn3568(m, z)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto dH
	}
	cn = jQ
	goto dC
dD:
	m.StepsLeft = b - 1
	jT = Fn3575(m, cn)
	a = m.M
	b = m.StepsLeft
	jU = *(*int32)(unsafe.Add(a, uint32(jT+12)))
	jV = *(*int32)(unsafe.Add(a, uint32(z)))
	eS = jV
	eT = -16 - jU
	goto dE
dG:
	if T&8192 == 0 {
		goto dI
	}
	if T&1073745920 != 0 {
		goto dJ
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(z+20)))
	ah = j0
	goto c
dI:
	if z == 0 {
		goto h
	}
	if z&3 != 0 {
		goto h
	}
	if T&31 != 26 {
		goto h
	}
	if T&118810 == 53274 {
		goto h
	}
	if T&131072 != 0 {
		goto dK
	}
	eU = 1610612736
dL:
	cp = eU
dM:
	eV = 66584576
	if cp&eV != eV {
		goto dN
	}
	m.StepsLeft = b - 1
	jY = Fn4458(m, z)
	a = m.M
	b = m.StepsLeft
	ah = jY + co
	goto c
h:
	jX = *(*int32)(unsafe.Add(a, uint32(z+8)))
	cp = jX
	goto dM
dK:
	eU = 1879048193
	goto dL
dN:
	ah = co + (int32(uint32(cp)>>17)&508 + 12)
	goto c
dJ:
	jZ = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ah = jZ
	goto c
aN:
	eW = base.B2i32(uint32(a2) < 4097)
	if uint32(a2) < 4097 {
		au = eW
		av = E
		aw = v
		ax = q
		ay = n
		goto f
	}
	cr = eW
	goto aO
aP:
	m.StepsLeft = b - 1
	kd = Fn7528(m, v, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		e = cr
		f = E
		g = v
		h = q
		i = n
		j = c
		k = 12
		goto a
	}
	cs = kd
	goto aQ
aS:
	eX = *(*int32)(unsafe.Add(a, uint32(u+8)))
	kh = base.B2i32(eX < 0)
	if eX < 0 {
		dC = t
		bK = kh
		bL = u
		bM = q
		bN = n
		bO = c
		goto cc
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ai = base.B2i32(ki != 2)
	goto aT
aU:
	eY = kj
	goto aV
aW:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 13) != 0 {
		goto dO
	}
	a7 = q
dP:
	kS = m.G1
	if kS == 0 {
		goto dQ
	}
	a8 = a7
	goto aX
dO:
	a3 = 0
	kl = m.G1
	if kl == 2 {
		goto dR
	}
	a5 = a3
	ct = t
	eZ = a3
	e0 = a3
dS:
	ku = m.G1
	if ku == 2 {
		goto dT
	}
	e1 = a3
dU:
	kB = m.G1
	if kB == 0 {
		goto dV
	}
	cu = eZ
	cv = e0
dW:
	kE = m.G1
	e2 = 0
	if base.B2i32(kE == e2)|base.B2i32(e1 == e2) != 0 {
		goto dX
	}
	e3 = a5
dY:
	kH = m.G1
	if kH == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kR = m.G1
	if kR == 1 {
		e = t
		f = ai
		g = u
		h = q
		i = n
		j = c
		k = 13
		goto a
	}
	a7 = e4
	goto dP
dR:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 16
	kp = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(a4)))
	kr = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = kq
	ct = kr
	eZ = kt
	e0 = ks
	goto dS
d0:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cu
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 16
	e4 = 0
	goto v
dT:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 4
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	e1 = kA
	goto dU
dV:
	kC = *(*int32)(unsafe.Add(a, _consts[51]))
	kD = *(*int32)(unsafe.Add(a, _consts[7]))
	cu = kD
	cv = kC
	goto dW
dX:
	m.StepsLeft = b - 1
	kF = Fn7527(m, cu, a5, ct, cv)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		goto d0
	}
	e3 = kF
	goto dY
dZ:
	e4 = e3
	goto v
dQ:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = a7
	am = ai
	V = a7
	w = n
	goto m
aY:
	a9 = ai
	goto aZ
a0:
	cw = 0
	kV = m.G1
	if kV == 2 {
		goto d1
	}
	ba = a9
	e6 = cw
d2:
	k2 = m.G1
	if k2 == 2 {
		goto d3
	}
	e7 = cw
d4:
	k9 = m.G1
	if k9 == 0 {
		goto d5
	}
	N = e6
	e9 = cw
d6:
	la = m.G1
	if la == 0 {
		goto d7
	}
d8:
	lc = m.G1
	fa = 0
	if base.B2i32(lc == fa)|base.B2i32(e7 == fa) != 0 {
		goto d9
	}
	cx = N
ea:
	lf = m.G1
	if lf == 0 {
		goto eb
	}
ec:
	fb = cx
ed:
	lg = m.G1
	if lg == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lq = m.G1
	if lq == 1 {
		e = t
		f = a9
		g = u
		h = a8
		i = n
		j = c
		k = 14
		goto a
	}
	aj = fd
	goto a1
d1:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 8
	kZ = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(e5)))
	k1 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	ba = k0
	e6 = k1
	goto d2
ef:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = 0
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = ba
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = N
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 8
	fd = 0
	goto w
d3:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	e7 = k8
	goto d4
d5:
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	N = e8
	e9 = base.B2i32(e8 == 0)
	goto d6
d7:
	if e9 != 0 {
		goto x
	}
	if N&3 != 0 {
		goto x
	}
	lb = *(*int32)(unsafe.Add(a, uint32(N)))
	if lb&31 == 5 {
		fb = N
		goto ed
	}
x:
	goto d8
d9:
	m.StepsLeft = b - 1
	ld = Fn6094(m, N, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		goto ef
	}
	cx = ld
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cx
	goto ec
ee:
	fd = fb
	goto w
a2:
	m.StepsLeft = b - 1
	Fn7564(m, aj)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		e = t
		f = aj
		g = u
		h = a8
		i = n
		j = c
		k = 15
		goto a
	}
	goto a3
a4:
	fe = *(*int32)(unsafe.Add(a, uint32(l)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	ff = base.B2i32(t <= bb)
	if t <= bb {
		am = bb
		V = fe
		w = ff
		goto m
	}
	bc = bb
	J = fe
	cy = ff
	goto a5
a6:
	bd = 0
	lv = m.G1
	if lv == 2 {
		goto eg
	}
	A = J
	fg = bd
	fh = bd
eh:
	lD = m.G1
	if lD == 2 {
		goto ei
	}
	fi = bd
ej:
	lK = m.G1
	if lK == 0 {
		goto ek
	}
	be = fg
	cA = fh
	fk = bd
el:
	lL = m.G1
	if lL == 0 {
		goto em
	}
	cB = be
	bf = cA
en:
	lM = m.G1
	if bf != 0 {
		goto eo
	}
	fn = 1
ep:
	cC = 0
	lN = m.G1
	if base.B2i32(lN == cC)|base.B2i32(fi == cC) != 0 {
		goto eq
	}
	fo = cC
er:
	if fo != 0 {
		goto es
	}
	cD = cB
et:
	lQ = m.G1
	if lQ == 0 {
		goto eu
	}
	fp = cD
	fq = bf
ev:
	U = fp
	cE = fq
ew:
	lU = m.G1
	if lU == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	mb = m.G1
	if mb == 1 {
		e = t
		f = bc
		g = u
		h = J
		i = cy
		j = c
		k = 16
		goto a
	}
	al = ak
	goto a7
eg:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 12
	lz = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(cz)))
	lB = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	A = lA
	fg = lB
	fh = lC
	goto eh
ey:
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 4
	l7 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = A
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bf
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 12
	ak = 0
	goto d
ei:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	fi = lJ
	goto ej
ek:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	be = fj
	cA = -17
	fk = base.B2i32(uint32(fj&532676608) < 12582912)
	goto el
em:
	if fk != 0 {
		U = be
		cE = cA
		goto ew
	}
	fl = 127
	fm = int32(uint32(be)>>22) & fl
	cB = fm
	bf = base.B2i32(fm != fl)
	goto en
eo:
	fn = lM
	goto ep
eq:
	fo = fn
	goto er
es:
	m.StepsLeft = b - 1
	lO = Fn3568(m, A)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		goto ey
	}
	cD = lO
	goto et
eu:
	m.StepsLeft = b - 1
	lR = Fn3575(m, cD)
	a = m.M
	b = m.StepsLeft
	lS = *(*int32)(unsafe.Add(a, uint32(lR+12)))
	lT = *(*int32)(unsafe.Add(a, uint32(A)))
	fp = lT
	fq = -16 - lS
	goto ev
ex:
	if U&8192 == 0 {
		goto ez
	}
	if U&1073745920 != 0 {
		goto eA
	}
	lY = *(*int32)(unsafe.Add(a, uint32(A+20)))
	ak = lY
	goto d
ez:
	if A == 0 {
		goto i
	}
	if A&3 != 0 {
		goto i
	}
	if U&31 != 26 {
		goto i
	}
	if U&118810 == 53274 {
		goto i
	}
	if U&131072 != 0 {
		goto eB
	}
	fr = 1610612736
eC:
	cF = fr
eD:
	fs = 66584576
	if cF&fs != fs {
		goto eE
	}
	m.StepsLeft = b - 1
	lW = Fn4458(m, A)
	a = m.M
	b = m.StepsLeft
	ak = lW + cE
	goto d
i:
	lV = *(*int32)(unsafe.Add(a, uint32(A+8)))
	cF = lV
	goto eD
eB:
	fr = 1879048193
	goto eC
eE:
	ak = cE + (int32(uint32(cF)>>17)&508 + 12)
	goto d
eA:
	lX = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ak = lX
	goto d
a8:
	cH = t - bc
	md = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if uint32(cH) <= uint32(al-md) {
		am = cH
		V = J
		w = al
		goto m
	}
	bg = cH
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn7609(m, J, bg)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		e = t
		f = bg
		g = u
		h = J
		i = al
		j = c
		k = 17
		goto a
	}
	goto bb
bc:
	mh = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ft = mh
	goto bd
be:
	bh = 0
	mj = m.G1
	if mj == 2 {
		goto eF
	}
	O = V
	fu = bh
	fv = bh
	fw = bh
eG:
	ms = m.G1
	if ms == 2 {
		goto eH
	}
	bj = bh
eI:
	mz = m.G1
	if mz == 0 {
		goto eJ
	}
	bk = fu
	an = fv
	cJ = fw
eK:
	mA = m.G1
	if mA == 0 {
		goto eL
	}
	cK = bk
	bl = cJ
eM:
	mB = m.G1
	if bl != 0 {
		goto eN
	}
	fz = 1
eO:
	cL = 0
	mC = m.G1
	if base.B2i32(mC == cL)|base.B2i32(bj == cL) != 0 {
		goto eP
	}
	fA = cL
eQ:
	if fA != 0 {
		goto eR
	}
	cM = cK
eS:
	mF = m.G1
	if mF == 0 {
		goto eT
	}
	fC = cM
	fD = bl
eU:
	fE = fC
	bm = fD
eV:
	mI = m.G1
	if mI == 0 {
		goto eW
	}
	ao = fE
eX:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(bj == 1) != 0 {
		goto eY
	}
	cN = an
eZ:
	mN = m.G1
	if mN != 0 {
		goto e0
	}
	cO = cN - ao
e1:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(bj == 2) != 0 {
		goto e2
	}
p:
	mZ = m.G1
	if mZ == 1 {
		e = t
		f = am
		g = u
		h = V
		i = w
		j = c
		k = 18
		goto a
	}
	goto bf
eF:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 16
	mn = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(bi)))
	mp = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	O = mo
	fu = mr
	fv = mp
	fw = mq
	goto eG
q:
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = cS
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 4
	mV = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = O
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cR
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 16
	goto p
eH:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	bj = my
	goto eI
eJ:
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if cI&8192 != 0 {
		goto p
	}
	bk = cI
	an = base.B2i32(uint32(cI&532676608) < 12582912)
	cJ = 1
	goto eK
eL:
	if an != 0 {
		fE = bk
		bm = cJ
		goto eV
	}
	fx = 127
	fy = int32(uint32(bk)>>22) & fx
	cK = fy
	bl = base.B2i32(fy != fx)
	goto eM
eN:
	fz = mB
	goto eO
eP:
	fA = fz
	goto eQ
eR:
	m.StepsLeft = b - 1
	mD = Fn3568(m, O)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		cP = cK
		cQ = an
		cR = bl
		cS = 0
		goto q
	}
	cM = mD
	goto eS
eT:
	m.StepsLeft = b - 1
	mG = Fn3575(m, cM)
	a = m.M
	b = m.StepsLeft
	fB = mG + 12
	mH = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = fB
	fD = mH
	goto eU
eW:
	mJ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ao = mJ
	goto eX
eY:
	m.StepsLeft = b - 1
	mL = Fn7523(m, O)
	a = m.M
	b = m.StepsLeft
	fF = 1
	mM = m.G1
	if mM == fF {
		cP = ao
		cQ = an
		cR = bm
		cS = fF
		goto q
	}
	cN = mL
	goto eZ
e0:
	cO = cN
	goto e1
e2:
	m.StepsLeft = b - 1
	Fn7521(m, O, ao, cO, bm)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		cP = ao
		cQ = cO
		cR = bm
		cS = 2
		goto q
	}
	goto p
bg:
	m1 = m.G0
	fG = 16
	cT = m1 - fG
	m.G0 = cT
	fH = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = fH
	m2 = *(*int32)(unsafe.Add(a, uint32(fH+28)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2+8)))
	m.G0 = cT + fG
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = m3
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	m4 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = m4
	cU = *(*int32)(unsafe.Add(a, uint32(l)+44))
	fI = cU + 16
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+1)))
	if m5&32 != 0 {
		goto e3
	}
	cV = fI
e4:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cV
	bo = l + 16
	cW = cV
	F = cU
	goto bh
e3:
	m6 = *(*int32)(unsafe.Add(a, uint32(fI)))
	cV = m6
	goto e4
bi:
	cX = 0
	m8 = m.G1
	if m8 == 2 {
		goto e5
	}
	s = F
	cY = 3001
	cZ = bo
	fJ = cX
e6:
	nh = m.G1
	if nh == 2 {
		goto e7
	}
	ap = cX
e8:
	no = m.G1
	if no != 0 {
		goto e9
	}
	aq = base.B2i32(s == 0)
fa:
	np = m.G1
	nq = m.G1
	if nq != 0 {
		goto fb
	}
	if aq != 0 {
		X = s
		ar = aq
		goto r
	}
	if s&3 != 0 {
		X = s
		ar = aq
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if bq&2048 != 0 {
		X = s
		ar = bq
		goto r
	}
	br = bq
	fK = base.B2i32(bq&16415 != 16389)
fc:
	if fK != 0 {
		goto fd
	}
	fL = 1
fe:
	if fL != 0 {
		goto ff
	}
	W = br
fg:
	nv = m.G1
	if nv == 0 {
		goto fh
	}
fi:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(ap == 1) != 0 {
		goto fj
	}
	c0 = s
fk:
	nz = m.G1
	if nz == 0 {
		goto fl
	}
	X = c0
	ar = W
r:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(ap == 2) != 0 {
		goto fm
	}
fn:
	nC = m.G1
	if nC == 0 {
		goto fo
	}
	fP = X
	fQ = ar
fp:
	nD = m.G1
	if nD == 0 {
		goto fq
	}
	c1 = fP
fr:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(ap == 3) != 0 {
		goto fs
	}
ft:
	nH = m.G1
	if nH == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	nR = m.G1
	if nR == 1 {
		e = bo
		f = cW
		g = u
		h = F
		i = w
		j = c
		k = 19
		goto a
	}
	r = fR
	goto bj
e5:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 16
	nc = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(bp)))
	ne = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	s = nd
	cY = ne
	cZ = nf
	fJ = ng
	goto e6
j:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = bu
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bs
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bt
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 16
	fR = 0
	goto y
e7:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	ap = nn
	goto e8
e9:
	aq = fJ
	goto fa
fb:
	br = aq
	fK = cX
	goto fc
fd:
	fL = np
	goto fe
ff:
	nr = m.G1
	fM = 0
	if base.B2i32(nr == fM)|base.B2i32(ap == fM) != 0 {
		goto fv
	}
fw:
	nt = m.G1
	if nt != 0 {
		goto fx
	}
	nu = *(*int32)(unsafe.Add(a, uint32(s)))
	fN = nu
fy:
	W = fN
	goto fg
fv:
	m.StepsLeft = b - 1
	Fn7564(m, s)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		bs = s
		bt = br
		bu = 0
		goto j
	}
	goto fw
fx:
	fN = br
	goto fy
fh:
	if W&524288 != 0 {
		fP = s
		fQ = W
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W | 524288
	goto fi
fj:
	m.StepsLeft = b - 1
	nx = Fn4150(m, cY, cZ, 3003, s)
	a = m.M
	b = m.StepsLeft
	fO = 1
	ny = m.G1
	if ny == fO {
		bs = s
		bt = W
		bu = fO
		goto j
	}
	c0 = nx
	goto fk
fl:
	fR = c0
	goto y
fm:
	m.StepsLeft = b - 1
	Fn4103(m, X)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		bs = X
		bt = ar
		bu = 2
		goto j
	}
	goto fn
fo:
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	nE = *(*int32)(unsafe.Add(a, _consts[52]))
	c1 = nE
	goto fr
fs:
	m.StepsLeft = b - 1
	Fn3993(m, c1, 16860669, 0)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		bs = c1
		bt = fQ
		bu = 3
		goto j
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	nT = base.B2i32(r < 0)
	if r < 0 {
		gu = r
		gv = nT
		bQ = u
		dH = F
		dI = w
		dJ = c
		goto ck
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l)+44))
	nU = *(*int32)(unsafe.Add(a, uint32(fS+12)))
	Y = base.B2i32(nU == r)
	B = fS
	goto bl
bm:
	fT = nV
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn7564(m, B)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		e = r
		f = Y
		g = B
		h = F
		i = w
		j = c
		k = 20
		goto a
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn7561(m, B, r)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		e = r
		f = Y
		g = B
		h = F
		i = w
		j = c
		k = 21
		goto a
	}
	goto br
bs:
	fU = base.B2i32(c != 2)
	if c != 2 {
		at = fU
		goto n
	}
	c2 = fU
	goto bt
bu:
	bw = 0
	n2 = m.G1
	if n2 == 2 {
		goto fz
	}
	C = B
	fV = bw
	fW = bw
fA:
	oa = m.G1
	if oa == 2 {
		goto fB
	}
	fX = bw
fC:
	oh = m.G1
	if oh == 0 {
		goto fD
	}
	bx = fV
	c4 = fW
	fZ = bw
fE:
	oi = m.G1
	if oi == 0 {
		goto fF
	}
	c5 = bx
	by = c4
fG:
	oj = m.G1
	if by != 0 {
		goto fH
	}
	f2 = 1
fI:
	c6 = 0
	ok = m.G1
	if base.B2i32(ok == c6)|base.B2i32(fX == c6) != 0 {
		goto fJ
	}
	f3 = c6
fK:
	if f3 != 0 {
		goto fL
	}
	c7 = c5
fM:
	on = m.G1
	if on == 0 {
		goto fN
	}
	f4 = c7
	f5 = by
fO:
	Z = f4
	c8 = f5
fP:
	or = m.G1
	if or == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	oF = m.G1
	if oF == 1 {
		e = r
		f = c2
		g = B
		h = F
		i = w
		j = c
		k = 22
		goto a
	}
	bz = as
	goto bv
fz:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 12
	n6 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	n8 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	C = n7
	fV = n8
	fW = n9
	goto fA
fR:
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = 0
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 4
	oB = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(da))) = C
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = by
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 12
	as = 0
	goto e
fB:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 4
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	fX = og
	goto fC
fD:
	fY = *(*int32)(unsafe.Add(a, uint32(C)))
	bx = fY
	c4 = -17
	fZ = base.B2i32(uint32(fY&532676608) < 12582912)
	goto fE
fF:
	if fZ != 0 {
		Z = bx
		c8 = c4
		goto fP
	}
	f0 = 127
	f1 = int32(uint32(bx)>>22) & f0
	c5 = f1
	by = base.B2i32(f1 != f0)
	goto fG
fH:
	f2 = oj
	goto fI
fJ:
	f3 = f2
	goto fK
fL:
	m.StepsLeft = b - 1
	ol = Fn3568(m, C)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		goto fR
	}
	c7 = ol
	goto fM
fN:
	m.StepsLeft = b - 1
	oo = Fn3575(m, c7)
	a = m.M
	b = m.StepsLeft
	op = *(*int32)(unsafe.Add(a, uint32(oo+12)))
	oq = *(*int32)(unsafe.Add(a, uint32(C)))
	f4 = oq
	f5 = -16 - op
	goto fO
fQ:
	if Z&8192 == 0 {
		goto fS
	}
	if Z&1073745920 != 0 {
		goto fT
	}
	ov = *(*int32)(unsafe.Add(a, uint32(C+20)))
	as = ov
	goto e
fS:
	if C == 0 {
		goto k
	}
	if C&3 != 0 {
		goto k
	}
	if Z&31 != 26 {
		goto k
	}
	if Z&118810 == 53274 {
		goto k
	}
	if Z&131072 != 0 {
		goto fU
	}
	f6 = 1610612736
fV:
	c9 = f6
fW:
	f7 = 66584576
	if c9&f7 != f7 {
		goto fX
	}
	m.StepsLeft = b - 1
	ot = Fn4458(m, C)
	a = m.M
	b = m.StepsLeft
	as = ot + c8
	goto e
k:
	os = *(*int32)(unsafe.Add(a, uint32(C+8)))
	c9 = os
	goto fW
fU:
	f6 = 1879048193
	goto fV
fX:
	as = c8 + (int32(uint32(c9)>>17)&508 + 12)
	goto e
fT:
	ou = *(*int32)(unsafe.Add(a, uint32(C+12)))
	as = ou
	goto e
bw:
	f8 = base.B2i32(uint32(bz-r) < 4097)
	if uint32(bz-r) < 4097 {
		at = f8
		goto n
	}
	db = f8
	goto bx
by:
	m.StepsLeft = b - 1
	oI = Fn7528(m, B, r)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		e = r
		f = db
		g = B
		h = F
		i = w
		j = c
		k = 23
		goto a
	}
	f9 = oI
	goto bz
bA:
	ga = base.B2i32(r == 0)
	if r == 0 {
		gA = ga
		gB = at
		gC = B
		gD = F
		gE = w
		gF = c
		goto cq
	}
	gb = ga
	goto bB
bC:
	oM = *(*int32)(unsafe.Add(a, uint32(l)+44))
	m.G0 = l + 48
	m.StepsLeft = b
	return oM
bE:
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	oO = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = oO
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3993(m, bA, 16845749, l)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		e = bA
		f = dd
		g = de
		h = df
		i = dg
		j = dh
		k = 24
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	Fn4103(m, aa)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		e = az
		f = aA
		g = aa
		h = aB
		i = aC
		j = aD
		k = 25
		goto a
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	oW = *(*int32)(unsafe.Add(a, _consts[53]))
	bB = oW
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn3993(m, bB, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		e = bB
		f = di
		g = dj
		h = dk
		i = dl
		j = dm
		k = 26
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	do = 0
	o1 = m.G1
	if o1 == 2 {
		goto fY
	}
	ge = do
	gf = do
fZ:
	o8 = m.G1
	if o8 == 2 {
		goto f0
	}
	gg = do
f1:
	pf = m.G1
	if pf == 0 {
		goto f2
	}
	dq = ge
	dr = gf
f3:
	ph = m.G1
	gi = 0
	if base.B2i32(ph == gi)|base.B2i32(gg == gi) != 0 {
		goto f4
	}
f5:
	pj = m.G1
	if pj == 0 {
		goto f6
	}
z:
	pt = m.G1
	if pt == 1 {
		e = dn
		f = bC
		g = bD
		h = bE
		i = bF
		j = bG
		k = 27
		goto a
	}
	goto bU
fY:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 8
	o5 = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(o5)))
	o6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	o7 = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = o7
	gf = o6
	goto fZ
f7:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = 0
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 4
	pp = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = dr
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = dq
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 8
	goto z
f0:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 4
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	gg = pe
	goto f1
f2:
	pg = m.G0
	dp = pg - 16
	m.G0 = dp
	gh = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = gh
	dq = gh
	dr = dp
	goto f3
f4:
	m.StepsLeft = b - 1
	Fn8087(m, dq)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		goto f7
	}
	goto f5
f6:
	m.G0 = dr + 16
	goto z
bV:
	pv = *(*int32)(unsafe.Add(a, _consts[53]))
	bH = pv
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn3993(m, bH, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		e = bH
		f = bC
		g = bD
		h = bE
		i = bF
		j = bG
		k = 28
		goto a
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	pA = *(*int32)(unsafe.Add(a, _consts[53]))
	bI = pA
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3993(m, bI, 16923413, 0)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		e = bI
		f = ds
		g = dt
		h = du
		i = dv
		j = dw
		k = 29
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	pF = *(*int32)(unsafe.Add(a, _consts[53]))
	bJ = pF
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn3993(m, bJ, 16923389, 0)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		e = bJ
		f = dx
		g = dy
		h = dz
		i = dA
		j = dB
		k = 30
		goto a
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	dD = 0
	pK = m.G1
	if pK == 2 {
		goto f8
	}
	gn = dD
	gp = dD
f9:
	pR = m.G1
	if pR == 2 {
		goto ga
	}
	gq = dD
gb:
	pY = m.G1
	if pY == 0 {
		goto gc
	}
	dF = gn
	dG = gp
gd:
	p0 = m.G1
	gs = 0
	if base.B2i32(p0 == gs)|base.B2i32(gq == gs) != 0 {
		goto ge
	}
gf:
	p2 = m.G1
	if p2 == 0 {
		goto gg
	}
A:
	qc = m.G1
	if qc == 1 {
		e = dC
		f = bK
		g = bL
		h = bM
		i = bN
		j = bO
		k = 31
		goto a
	}
	goto ce
f8:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 8
	pO = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(gm)))
	pQ = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	gn = pQ
	gp = pP
	goto f9
gh:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = 0
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = dG
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = dF
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 8
	goto A
ga:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 4
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	gq = pX
	goto gb
gc:
	pZ = m.G0
	dE = pZ - 16
	m.G0 = dE
	gr = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = gr
	dF = gr
	dG = dE
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn8087(m, dF)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		goto gh
	}
	goto gf
gg:
	m.G0 = dG + 16
	goto A
cf:
	qe = *(*int32)(unsafe.Add(a, _consts[53]))
	bP = qe
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn3993(m, bP, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		e = bP
		f = bK
		g = bL
		h = bM
		i = bN
		j = bO
		k = 32
		goto a
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	qj = *(*int32)(unsafe.Add(a, uint32(bQ+24)))
	qk = *(*int32)(unsafe.Add(a, _consts[54]))
	bR = qk
	bS = qj
	goto cm
cn:
	qm = m.G1
	if qm == 2 {
		goto gi
	}
	bT = 16903469
	dL = bR
	dM = bS
gj:
	qu = m.G1
	if qu == 2 {
		goto gk
	}
	dN = 0
gl:
	qB = m.G1
	gw = 0
	if base.B2i32(qB == gw)|base.B2i32(dN == gw) != 0 {
		goto gm
	}
	dO = bT
gn:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(dN == 1) != 0 {
		goto gp
	}
gq:
	qG = m.G1
	if qG == 0 {
		goto gr
	}
gs:
	qQ = m.G1
	if qQ == 1 {
		e = bR
		f = bS
		g = bQ
		h = dH
		i = dI
		j = dJ
		k = 33
		goto a
	}
	goto co
gi:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 12
	qq = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(dK)))
	qs = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	bT = qr
	dL = qs
	dM = qt
	goto gj
B:
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = gz
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 4
	qM = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = gy
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = dM
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 12
	goto gs
gk:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	dN = qA
	goto gl
gm:
	m.StepsLeft = b - 1
	qC = Fn4099(m, bT, dL, dM)
	a = m.M
	b = m.StepsLeft
	qD = m.G1
	if qD == 1 {
		gy = bT
		gz = 0
		goto B
	}
	dO = qC
	goto gn
gp:
	m.StepsLeft = b - 1
	Fn4122(m, dO)
	a = m.M
	b = m.StepsLeft
	gx = 1
	qF = m.G1
	if qF == gx {
		gy = dO
		gz = gx
		goto B
	}
	goto gq
gr:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	gG = 0
	qT = m.G1
	if qT == 2 {
		goto gt
	}
	gH = gG
gu:
	q0 = m.G1
	if q0 == 2 {
		goto gv
	}
	gI = gG
gw:
	q7 = m.G1
	if q7 == 0 {
		goto gx
	}
	dQ = gH
gy:
	q9 = m.G1
	gJ = 0
	if base.B2i32(q9 == gJ)|base.B2i32(gI == gJ) != 0 {
		goto gz
	}
gA:
	rb = m.G1
	if rb == 0 {
		goto gB
	}
gC:
	rm = m.G1
	if rm == 1 {
		e = gA
		f = gB
		g = gC
		h = gD
		i = gE
		j = gF
		k = 34
		goto a
	}
	goto cs
gt:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 4
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	gH = qZ
	goto gu
gD:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = gK
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	gL = 4
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + gL
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = dQ
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + gL
	goto gC
gv:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 4
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	gI = q6
	goto gw
gx:
	q8 = *(*int32)(unsafe.Add(a, _consts[55]))
	dQ = q8
	goto gy
gz:
	gK = 0
	m.StepsLeft = b - 1
	Fn3993(m, dQ, 16902570, gK)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		goto gD
	}
	goto gA
gB:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, gh, gi, gj, gk, gl, aa, gm, gn, gp, gq, gr, gs, gt, al, ae int32
	var e, d7, d8, bH, bI, gu, gv, gw, gx, gy, gz, gA, f, gB, gC, d9 int32
	var aH, d, gD, ea, gE, aw, aI, g, gF, eb, gG, ec, gH, ed, gI, ee int32
	var aJ, aK, h, i, gJ, gK, ef, gL, eg, gM, gN, gO, n, o, gP, gQ int32
	var gR, gS, gT, gU, U, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, p int32
	var aL, eh, af, ag, ei, aM, j, k, S, g5, g6, g7, g8, g9, ha, hb int32
	var s, hc, ej, ek, c, ah, hd, el, he, hf, hg, hh, hi, hj, hk, aN int32
	var hl, hm, hn, ho, hp, hq, hr, hs, em, ht, hu, en, hv, hw, hx, hy int32
	var hz, hA, eo, hB, hC, hD, hE, hF, ep, hG, aO, hH, eq, hI, hJ, hK int32
	var hL, hM, er, hN, hO, aP, es, hP, hQ, hR, hS, hT, hU, hV, et, hW int32
	var hX, aQ, hY, hZ, aR, h0, eu, ev, h1, h2, ew, h3, ex, ey, h4, h5 int32
	var h6, h7, h8, h9, ez, ia, ib, ic, eA, eB, id, r, ie, am, ig, ih int32
	var eC, eD, bJ, an, aS, ii, ax, eE, bK, bL, bM, ij, ik, il, eF, eG int32
	var im, bN, in, eH, X, aT, t, io, ip, iq, ay, ir, ao, eI, eJ, bO int32
	var R, is, it, bP, eK, eL, iu, iv, bQ, ai, Q, iw, eM, ix, iy, iz int32
	var az, iA, iB, eN, eO, bR, aU, aj, iC, aV, bS, bT, iD, iE, iF, eP int32
	var iG, iH, eQ, aW, ak, iI, iJ, iK, aX, iL, iM, eR, eS, eT, eU, V int32
	var Y, iN, aY, iO, iP, iQ, aZ, iR, iS, iT, a0, iU, iV, iW, ab, iX int32
	var eV, bU, iY, eW, iZ, i0, i1, i2, i3, i4, i5, ac, i6, i7, i8, i9 int32
	var ja, jb, jc, bV, jd, bW, je, jf, eX, eY, eZ, bX, jg, e0, jh, ji int32
	var jj, e1, jk, jl, e2, jm, jn, jo, jp, jq, e3, jr, js, jt, ju, jv int32
	var e4, jw, bY, jx, jy, ap, jz, e5, jA, jB, jC, jD, jE, jF, jG, a1 int32
	var jH, jI, jJ, jK, jL, jM, jN, a2, jO, e6, jP, e7, jQ, jR, a3, jS int32
	var e8, e9, jT, jU, bZ, jV, fa, jW, jX, jY, b0, jZ, j0, j1, b1, b2 int32
	var j2, j3, j4, j5, j6, fb, j7, j8, j9, ka, kb, kc, kd, ke, a4, kf int32
	var kg, kh, ki, kj, a5, kk, kl, km, kn, a6, b3, fc, b4, ko, kp, kq int32
	var kr, ks, kt, ku, a7, kv, kw, a8, kx, fd, b5, aq, ar, as, ky, Z int32
	var kz, fe, ff, a9, aA, ba, b6, kA, bb, b7, b8, kB, fg, kC, kD, b9 int32
	var kE, fh, kF, bc, kG, ca, fi, fj, cb, fk, fl, fm, kH, fn, cc, cd int32
	var ce, kI, kJ, bd, kK, fo, kL, kM, aB, be, bf, bg, kN, kO, kP, cf int32
	var cg, ch, ci, cj, kQ, kR, kS, kT, kU, kV, bh, kW, kX, kY, fp, kZ int32
	var ck, k0, cl, cm, fq, bi, bj, k1, cn, k2, k3, k4, k5, k6, at, k7 int32
	var k8, k9, la, lb, lc, co, cp, cq, bk, fr, fs, ld, le, lf, lg, lh int32
	var li, lj, ft, lk, ll, cr, fu, cs, ct, lm, fv, ln, lo, fw, lp, lq int32
	var lr, ls, lt, lu, lv, au, lw, lx, ly, fx, lz, fy, cu, bl, cv, cw int32
	var cx, lA, av, aC, aD, aE, aF, aG, lB, lC, lD, fz, cy, cz, cA, cB int32
	var cC, lE, lF, bm, lG, lH, lI, cD, bn, bo, bp, bq, br, lJ, lK, bs int32
	var lL, lM, lN, cE, cF, cG, bt, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, lO, lP, lQ, cW, cX, cY, fA, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, lR, lS, bu, lT int32
	var lU, lV, de, df, dg, fB, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, lW, lX, bv, lY, lZ, l3, dw, dx, dy, fC, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, l4, l5 int32
	var bw, l6, l7, l8, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, l9, ma, dO, mb, mc, md, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var me, mf, mg, mh, mi, mj, W, mk, ml, mm, dP, fW, dQ, dR, dS, dT int32
	var fX, dU, fY, mn, fZ, dV, f0, f1, dW, f2, f3, f4, mo, dX, f5, f6 int32
	var f7, f8, f9, ga, gb, mp, mq, mr, bx, by, bz, bA, bB, bC, bD, bE int32
	var ms, mt, mu, mv, mw, mx, ad, my, mz, mA int32
	var mB, bF, mC, gc, l, mD, q, dY, dZ, d0, d1, d2, d3, d4, d5, gd int64
	var ge, O, P, d6, gf, gg, bG int64
	T = 0
	gh = m.G1
	if gh == 2 {
		goto r
	}
	al = l0
	ae = l1
	e = l2
	d7 = T
	d8 = T
	bH = T
	bI = T
	bF = 0
s:
	gu = m.G1
	if gu == 2 {
		goto t
	}
	f = T
u:
	gB = m.G1
	if gB == 0 {
		goto v
	}
	aH = d7
	d = d8
w:
	gD = m.G1
	if gD == 0 {
		goto x
	}
	aw = aH
	aI = bH
	g = bI
y:
	gF = m.G1
	if gF|aI == 0 {
		goto z
	}
	gG = m.G1
	ec = 0
	if base.B2i32(gG == ec)|base.B2i32(f == ec) != 0 {
		goto A
	}
	gc = bF
B:
	ed = aw
	l = gc
C:
	gI = m.G1
	if gI == 0 {
		goto D
	}
	aJ = al
	aK = ae
	h = ed
	i = aI
E:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	eg = aJ
G:
	gM = m.G1
	if gM == 0 {
		goto H
	}
	n = eg
	o = aK
I:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	fZ = n
	dV = o
	f0 = e
	f1 = h
	dW = d
	f2 = i
	f3 = f
	f4 = g
	gf = l
K:
	mo = m.G1
	if mo == 0 {
		goto L
	}
	dX = fZ
	f5 = dV
	f6 = f0
	f7 = f1
	f8 = dW
	f9 = f2
	ga = f3
	gb = f4
	gg = gf
M:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(ga == 3) != 0 {
		goto N
	}
O:
	mr = m.G1
	if mr == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 36
	gl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aa)))
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	mB = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	gt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	al = gm
	ae = gt
	e = gn
	d7 = gp
	d8 = gq
	bH = gr
	bI = gs
	bF = mB
	goto s
b:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = bE
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bC
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = bG
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = bD
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 36
	m.StepsLeft = b
	return 0
t:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	f = gA
	goto u
v:
	gC = m.G0
	d9 = gC - 16
	m.G0 = d9
	aH = base.B2i32(uint32(al-5) <= 4294967292)
	d = d9
	goto w
x:
	if aH != 0 {
		dX = al
		f5 = ae
		f6 = e
		f7 = aH
		f8 = d
		f9 = bH
		ga = f
		gb = bI
		gg = bF
		goto M
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	gE = *(*int32)(unsafe.Add(a, uint32(ae)))
	aw = ea
	aI = base.B2i32(ea&1 == 0)
	g = gE
	goto y
z:
	eb = aw >> 1
	ed = eb
	l = base.I64_extend_i32_s(eb)
	goto C
A:
	m.StepsLeft = b - 1
	mC = Fn5928(m, aw)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		bx = al
		by = ae
		bz = e
		bA = aw
		bB = d
		bC = aI
		bD = g
		bG = bF
		bE = 0
		goto b
	}
	gc = mC
	goto B
D:
	ee = 8
	aJ = al - 2
	aK = ae + ee
	h = d + 12
	i = d + ee
	goto E
F:
	m.StepsLeft = b - 1
	gK = Fn5395(m, e, aJ, aK, h, i)
	a = m.M
	b = m.StepsLeft
	ef = 1
	gL = m.G1
	if gL == ef {
		bx = aJ
		by = aK
		bz = e
		bA = h
		bB = d
		bC = i
		bD = g
		bG = l
		bE = ef
		goto b
	}
	eg = gK
	goto G
H:
	gN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = gO
	o = gN
	goto I
J:
	gQ = m.G1
	if gQ == 2 {
		goto Q
	}
	p = e
	aL = g
	eh = T
	af = T
	ag = T
	ei = T
	aM = T
	j = n
	k = o
	S = T
	q = l
R:
	g5 = m.G1
	if g5 == 2 {
		goto S
	}
	s = T
T:
	hc = m.G1
	if hc == 0 {
		goto U
	}
	c = eh
	ah = ei
V:
	hd = m.G1
	el = 0
	if base.B2i32(hd == el)|base.B2i32(s == el) != 0 {
		goto W
	}
	aO = aL
X:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(s == 1) != 0 {
		goto Y
	}
	r = aM
Z:
	ie = m.G1
	if ie != 0 {
		goto aa
	}
	am = base.B2i32(p == 0)
ab:
	ig = m.G1
	if ig == 0 {
		goto ac
	}
	bJ = am
	an = ag
	aS = ah
ad:
	ii = m.G1
	if ii == 0 {
		goto ae
	}
	bL = bJ
	bM = af
af:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(s == 2) != 0 {
		goto ag
	}
ah:
	il = m.G1
	if il == 0 {
		goto ai
	}
	eF = bL
	eG = bM
aj:
	im = m.G1
	if im == 0 {
		goto ak
	}
	X = eF
	aT = eG
	t = aS
al:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(s == 3) != 0 {
		goto am
	}
	ay = aT
an:
	ir = m.G1
	if ir == 0 {
		goto ao
	}
	bO = ay
	R = an
ap:
	is = m.G1
	if is == 0 {
		goto aq
	}
	ai = bO
	Q = S
ar:
	iw = m.G1
	eM = 0
	if Q&base.B2i32(iw == eM) == eM {
		goto as
	}
	eU = p
	V = X
	Y = ai
at:
	iN = m.G1
	if iN == 0 {
		goto au
	}
	aY = eU
av:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(s == 7) != 0 {
		goto aw
	}
	aZ = aY
ax:
	iR = m.G1
	if iR == 0 {
		goto ay
	}
	a0 = aZ
az:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(s == 8) != 0 {
		goto aA
	}
	ab = R
aB:
	iX = m.G1
	if iX == 0 {
		goto aC
	}
	bU = a0
aD:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(s == 9) != 0 {
		goto aE
	}
	bY = bU
aF:
	jx = m.G1
	if jx == 0 {
		goto aG
	}
	ap = bY
aH:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(s == 10) != 0 {
		goto aI
	}
aJ:
	kd = m.G1
	if kd == 0 {
		goto aK
	}
aL:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(s == 11) != 0 {
		goto aM
	}
	ck = ap
aN:
	k0 = m.G1
	if k0 == 0 {
		goto aO
	}
	bi = ck
	bj = V
aP:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(s == 12) != 0 {
		goto aQ
	}
	fy = bj
aR:
	cu = bi
	bl = fy
	cv = Y
	cw = ab
	cx = Q
h:
	lA = m.G1
	if lA == 0 {
		goto aS
	}
	av = cu
	aC = bl
	aD = cv
	aE = cw
	aF = t
	aG = cx
c:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(s == 13) != 0 {
		goto aT
	}
aU:
	lD = m.G1
	if lD == 0 {
		goto aV
	}
	fz = av
	cy = aC
	cz = aD
	cA = aE
	cB = aF
	cC = aG
aW:
	lE = m.G1
	if lE == 0 {
		goto aX
	}
	bm = fz
aY:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(s == 14) != 0 {
		goto aZ
	}
a0:
	lI = m.G1
	if lI == 0 {
		goto a1
	}
	cD = bm
	bn = cy
	bo = cz
	bp = cA
	bq = cB
	br = cC
i:
	lJ = m.G1
	if lJ == 0 {
		goto a2
	}
	bs = cD
a3:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(s == 15) != 0 {
		goto a4
	}
a5:
	lN = m.G1
	if lN == 0 {
		goto a6
	}
	cE = n
	cF = o
	cG = e
	bt = bs
	cH = bn
	cI = c
	cJ = s
	cK = bo
	cL = h
	cM = bp
	cN = bq
	cO = d
	cP = r
	cQ = j
	cR = k
	cS = i
	cT = f
	cU = br
	cV = g
	dY = q
	dZ = l
a7:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(cJ == 16) != 0 {
		goto a8
	}
a9:
	lQ = m.G1
	if lQ == 0 {
		goto ba
	}
	cW = cE
	cX = cF
	cY = cG
	fA = bt
	cZ = cH
	c0 = cI
	c1 = cJ
	c2 = cK
	c3 = cL
	c4 = cM
	c5 = cN
	c6 = cO
	c7 = cP
	c8 = cQ
	c9 = cR
	da = cS
	db = cT
	dc = cU
	dd = cV
	d0 = dY
	d1 = dZ
bb:
	lR = m.G1
	if lR == 0 {
		goto bc
	}
	bu = fA
bd:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(c1 == 17) != 0 {
		goto be
	}
bf:
	lV = m.G1
	if lV == 0 {
		goto bg
	}
	de = cW
	df = cX
	dg = cY
	fB = bu
	dh = cZ
	di = c0
	dj = c1
	dk = c2
	dl = c3
	dm = c4
	dn = c5
	do = c6
	dp = c7
	dq = c8
	dr = c9
	ds = da
	dt = db
	du = dc
	dv = dd
	d2 = d0
	d3 = d1
bh:
	lW = m.G1
	if lW == 0 {
		goto bi
	}
	bv = fB
bj:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(dj == 18) != 0 {
		goto bk
	}
bl:
	l3 = m.G1
	if l3 == 0 {
		goto bm
	}
	dw = de
	dx = df
	dy = dg
	fC = bv
	dz = dh
	dA = di
	dB = dj
	dC = dk
	dD = dl
	dE = dm
	dF = dn
	dG = do
	dH = dp
	dI = dq
	dJ = dr
	dK = ds
	dL = dt
	dM = du
	dN = dv
	d4 = d2
	d5 = d3
bn:
	l4 = m.G1
	if l4 == 0 {
		goto bo
	}
	bw = fC
bp:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(dB == 19) != 0 {
		goto bq
	}
br:
	l8 = m.G1
	if l8 == 0 {
		goto bs
	}
	fD = dw
	fE = dx
	fF = dy
	fG = bw
	fH = dz
	fI = dA
	fJ = dB
	fK = dC
	fL = dD
	fM = dE
	fN = dF
	fO = dG
	fP = dH
	fQ = dI
	fR = dJ
	fS = dK
	fT = dL
	fU = dM
	fV = dN
	gd = d4
	ge = d5
bt:
	l9 = m.G1
	if l9 == 0 {
		goto bu
	}
	dO = fG
bv:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(fJ == 20) != 0 {
		goto bw
	}
bx:
	md = m.G1
	if md == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	mn = m.G1
	if mn == 1 {
		bx = dP
		by = fW
		bz = dQ
		bA = dR
		bB = dS
		bC = dT
		bD = dU
		bG = d6
		bE = 2
		goto b
	}
	fZ = dP
	dV = fY
	f0 = dQ
	f1 = dR
	dW = dS
	f2 = dT
	f3 = fX
	f4 = dU
	gf = d6
	goto K
Q:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 48
	gU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(U)))
	mD = *(*int64)(unsafe.Add(a, uint32(U)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(U)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(U)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(U)+28))
	g0 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(U)+36))
	g2 = *(*int32)(unsafe.Add(a, uint32(U)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(U)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	p = gV
	aL = g4
	eh = gY
	af = gZ
	ag = g0
	ei = g1
	aM = g2
	j = gW
	k = gX
	S = g3
	q = mD
	goto R
a:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = N
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = K
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 48
	dP = u
	fW = v
	dQ = w
	dR = B
	dS = E
	dT = I
	fX = J
	dU = L
	d6 = P
	fY = 0
	goto j
S:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	s = hb
	goto T
U:
	ej = m.G0
	ek = ej - 48
	m.G0 = ek
	c = ek
	ah = ej
	goto V
W:
	he = m.G1
	if he == 2 {
		goto bz
	}
	aN = aL
bA:
	hl = m.G1
	hm = m.G1
	if hm == 2 {
		goto bB
	}
	em = 0
bC:
	if base.B2i32(hl == 0)|base.B2i32(em == 0) != 0 {
		goto bD
	}
	en = aN
bE:
	hv = m.G1
	if hv == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hG = m.G1
	if hG == 1 {
		u = n
		v = o
		w = e
		x = p
		y = aL
		z = c
		A = af
		B = h
		C = ag
		D = ah
		E = d
		F = aM
		G = j
		H = k
		I = i
		J = f
		K = S
		L = g
		O = q
		P = l
		N = 0
		goto a
	}
	aO = ep
	goto X
bz:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	aN = hk
	goto bA
bG:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	eo = 4
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + eo
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = aN
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + eo
	ep = 0
	goto k
bB:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	em = hs
	goto bC
bD:
	m.StepsLeft = b - 1
	ht = Fn6094(m, aN, 11, 16923455, 3441)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto bG
	}
	en = ht
	goto bE
bF:
	ep = en
	goto k
Y:
	eq = 0
	hI = m.G1
	if hI == 2 {
		goto bH
	}
	aP = aO
	es = eq
bI:
	hP = m.G1
	if hP == 2 {
		goto bJ
	}
	et = eq
bK:
	hW = m.G1
	if hW == 0 {
		goto bL
	}
	aQ = es
bM:
	hY = m.G1
	if hY == 0 {
		goto bN
	}
	aR = aP
bO:
	h0 = m.G1
	eu = 0
	if base.B2i32(h0 == eu)|base.B2i32(et == eu) != 0 {
		goto bP
	}
bQ:
	h2 = m.G1
	if h2 == 0 {
		goto bR
	}
	ew = aR
bS:
	h3 = m.G1
	if h3 == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eB = 1
	id = m.G1
	if id == eB {
		u = n
		v = o
		w = e
		x = p
		y = aO
		z = c
		A = af
		B = h
		C = ag
		D = ah
		E = d
		F = aM
		G = j
		H = k
		I = i
		J = f
		K = S
		L = g
		O = q
		P = l
		N = eB
		goto a
	}
	r = eA
	goto Z
bH:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 8
	hM = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(er)))
	hO = *(*int32)(unsafe.Add(a, uint32(er)+4))
	aP = hN
	es = hO
	goto bI
bU:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = ev
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = aR
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = aQ
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	eA = 0
	goto l
bJ:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	et = hV
	goto bK
bL:
	hX = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	aQ = hX
	goto bM
bN:
	if aQ != 0 {
		ew = aP
		goto bS
	}
	hZ = *(*int32)(unsafe.Add(a, _consts[53]))
	aR = hZ
	goto bO
bP:
	ev = 0
	m.StepsLeft = b - 1
	Fn3993(m, aR, 16848498, ev)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto bU
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	ex = *(*int32)(unsafe.Add(a, uint32(aQ - -64)))
	if ex != 0 {
		goto bV
	}
	ey = ew
bW:
	eA = ey
	goto l
bV:
	ey = ex
	goto bW
aa:
	am = aO
	goto ab
ac:
	if am != 0 {
		av = p
		aC = am
		aD = af
		aE = ag
		aF = ah
		aG = S
		goto c
	}
	if p&3 != 0 {
		av = p
		aC = am
		aD = af
		aE = ag
		aF = ah
		aG = S
		goto c
	}
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if ih&31 != 12 {
		av = p
		aC = am
		aD = af
		aE = ag
		aF = ah
		aG = S
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(p+16)))
	eD = eC & -2
	bJ = eD
	an = eC
	aS = eD
	goto ad
ae:
	ax = bJ
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = base.B2i32(ax == 17969552)
	if ax == 17969552 {
		eF = ax
		eG = eE
		goto aj
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if bK != 0 {
		ax = bK
		goto bX
	}
	bL = bK
	bM = eE
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4019(m, aS, 17969552)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		u = n
		v = o
		w = e
		x = p
		y = bL
		z = c
		A = bM
		B = h
		C = an
		D = aS
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = S
		L = g
		O = q
		P = l
		N = 2
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bN = p + 20
	if an&1 != 0 {
		goto bY
	}
	in = *(*int32)(unsafe.Add(a, uint32(bN)))
	eH = in
bZ:
	X = eH
	aT = c + 32
	t = bN
	goto al
bY:
	eH = bN
	goto bZ
am:
	m.StepsLeft = b - 1
	ip = Fn5324(m, X, c, aT)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		u = n
		v = o
		w = e
		x = p
		y = X
		z = c
		A = aT
		B = h
		C = an
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = S
		L = g
		O = q
		P = l
		N = 3
		goto a
	}
	ay = ip
	goto an
ao:
	if ay == 0 {
		fz = p
		cy = X
		cz = ay
		cA = an
		cB = t
		cC = S
		goto aW
	}
	ao = j + k
	if uint32(ao) < uint32(j) {
		cD = p
		bn = X
		bo = ay
		bp = ao
		bq = t
		br = S
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(X+4)))
	eJ = base.B2i32(uint32(eI) < uint32(ao))
	if uint32(eI) < uint32(ao) {
		cD = p
		bn = X
		bo = eJ
		bp = ao
		bq = t
		br = S
		goto i
	}
	bO = eJ
	R = ao
	goto ap
aq:
	if k == 0 {
		goto b0
	}
	it = m.G0
	bP = it - 16
	m.G0 = bP
	eK = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(eK+28)))
	iu = *(*int32)(unsafe.Add(a, uint32(eL+248)))
	if iu == 0 {
		goto b1
	}
	bQ = 2
b2:
	m.G0 = bP + 16
	ai = bQ
	Q = base.B2i32(bQ == 2)
	goto ar
b0:
	cu = p
	bl = 1
	cv = bO
	cw = R
	cx = S
	goto h
b1:
	iv = *(*int32)(unsafe.Add(a, uint32(eL+244)))
	bQ = iv
	goto b2
as:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(s == 4) != 0 {
		goto b3
	}
	az = X
b4:
	iA = m.G1
	if iA == 0 {
		goto b5
	}
	bR = p
	aU = az
	aj = ai
b6:
	iC = m.G1
	if iC == 0 {
		goto b7
	}
	bT = bR
b8:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(s == 5) != 0 {
		goto b9
	}
ca:
	iF = m.G1
	if iF == 0 {
		goto cb
	}
	eP = bT
cc:
	iG = m.G1
	if iG == 0 {
		goto cd
	}
	aW = eP
	ak = aU
ce:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(s == 6) != 0 {
		goto cf
	}
	aX = aW
cg:
	iL = m.G1
	if iL == 0 {
		goto ch
	}
	eT = aX
ci:
	eU = eT
	V = ak
	Y = aj
	goto at
b3:
	m.StepsLeft = b - 1
	iy = Fn7291(m, ai, r, q, p, j, k)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		u = n
		v = o
		w = e
		x = p
		y = X
		z = c
		A = ai
		B = h
		C = R
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 4
		goto a
	}
	az = iy
	goto b4
b5:
	if az != 10 {
		cu = p
		bl = az
		cv = ai
		cw = R
		cx = Q
		goto h
	}
	iB = *(*int32)(unsafe.Add(a, uint32(p)))
	if iB&31 != 12 {
		cE = n
		cF = o
		cG = e
		bt = p
		cH = az
		cI = c
		cJ = s
		cK = ai
		cL = h
		cM = R
		cN = t
		cO = d
		cP = r
		cQ = j
		cR = k
		cS = i
		cT = f
		cU = Q
		cV = g
		dY = q
		dZ = l
		goto a7
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p+16)))
	eO = eN & -2
	bR = eO
	aU = eN
	aj = eO
	goto b6
b7:
	aV = bR
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == 17969552 {
		eP = aV
		goto cc
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aV+52)))
	if bS != 0 {
		aV = bS
		goto cj
	}
	bT = bS
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4019(m, aj, 17969552)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		u = n
		v = o
		w = e
		x = bT
		y = aU
		z = c
		A = aj
		B = h
		C = R
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 5
		goto a
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if aU&1 != 0 {
		goto ck
	}
	iH = *(*int32)(unsafe.Add(a, uint32(t)))
	eQ = iH
cl:
	aW = c + 32
	ak = eQ
	goto ce
ck:
	eQ = t
	goto cl
cf:
	m.StepsLeft = b - 1
	iJ = Fn5324(m, ak, c, aW)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		u = n
		v = o
		w = e
		x = aW
		y = ak
		z = c
		A = aj
		B = h
		C = R
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 6
		goto a
	}
	aX = iJ
	goto cg
ch:
	iM = base.B2i32(aX == 0)
	if aX == 0 {
		cW = n
		cX = o
		cY = e
		fA = iM
		cZ = ak
		c0 = c
		c1 = s
		c2 = aj
		c3 = h
		c4 = R
		c5 = t
		c6 = d
		c7 = r
		c8 = j
		c9 = k
		da = i
		db = f
		dc = Q
		dd = g
		d0 = q
		d1 = l
		goto bb
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	eS = base.B2i32(uint32(eR) < uint32(R))
	if uint32(eR) < uint32(R) {
		de = n
		df = o
		dg = e
		fB = eS
		dh = ak
		di = c
		dj = s
		dk = aj
		dl = h
		dm = R
		dn = t
		do = d
		dp = r
		dq = j
		dr = k
		ds = i
		dt = f
		du = Q
		dv = g
		d2 = q
		d3 = l
		goto bh
	}
	eT = eS
	goto ci
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aY = c + 28
	goto av
aw:
	m.StepsLeft = b - 1
	iP = Fn5324(m, V, c, aY)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		u = n
		v = o
		w = e
		x = aY
		y = V
		z = c
		A = Y
		B = h
		C = R
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 7
		goto a
	}
	aZ = iP
	goto ax
ay:
	iS = base.B2i32(aZ == 0)
	if aZ == 0 {
		dw = n
		dx = o
		dy = e
		fC = iS
		dz = V
		dA = c
		dB = s
		dC = Y
		dD = h
		dE = R
		dF = t
		dG = d
		dH = r
		dI = j
		dJ = k
		dK = i
		dL = f
		dM = Q
		dN = g
		d4 = q
		d5 = l
		goto bn
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = iT
	goto az
aA:
	m.StepsLeft = b - 1
	iV = Fn5038(m, r)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		u = n
		v = o
		w = e
		x = a0
		y = V
		z = c
		A = Y
		B = h
		C = R
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 8
		goto a
	}
	ab = iV
	goto aB
aC:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	eV = a0 + j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	bU = eV
	goto aD
aE:
	eW = 0
	iZ = m.G1
	if iZ == 2 {
		goto cm
	}
	ac = r
cn:
	i6 = m.G1
	if i6 == 2 {
		goto co
	}
	bV = eW
cp:
	jd = m.G1
	if jd != 0 {
		goto cq
	}
	bW = base.B2i32(ac == 0)
cr:
	je = m.G1
	jf = m.G1
	if jf != 0 {
		goto cs
	}
	if bW != 0 {
		goto d
	}
	if ac&3 != 0 {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eX&2048 != 0 {
		goto d
	}
	eY = base.B2i32(eX&16415 != 16389)
ct:
	if eY != 0 {
		goto cu
	}
	eZ = 1
cv:
	bX = 0
	jg = m.G1
	if base.B2i32(jg == bX)|base.B2i32(bV == bX) != 0 {
		goto cw
	}
	e0 = bX
cx:
	if e0 != 0 {
		goto cy
	}
cz:
	ji = m.G1
	if ji == 0 {
		goto cA
	}
d:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(bV == 1) != 0 {
		goto cB
	}
cC:
	jl = m.G1
	if jl == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jw = m.G1
	if jw == 1 {
		u = n
		v = o
		w = e
		x = bU
		y = V
		z = c
		A = Y
		B = h
		C = ab
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 9
		goto a
	}
	bY = e4
	goto aF
cm:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	ac = i5
	goto cn
n:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = e2
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	e3 = 4
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + e3
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ac
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + e3
	e4 = 0
	goto m
co:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	bV = jc
	goto cp
cq:
	bW = eW
	goto cr
cs:
	eY = bW
	goto ct
cu:
	eZ = je
	goto cv
cw:
	e0 = eZ
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn7564(m, ac)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		e2 = 0
		goto n
	}
	goto cz
cA:
	e4 = ac
	goto m
cB:
	m.StepsLeft = b - 1
	Fn4103(m, ac)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	jk = m.G1
	if jk == e1 {
		e2 = e1
		goto n
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	jy = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	ap = jy
	goto aH
aI:
	e5 = 0
	jA = m.G1
	if jA == 2 {
		goto cE
	}
	a1 = ap
cF:
	jH = m.G1
	if jH == 2 {
		goto cG
	}
	a2 = e5
cH:
	jO = m.G1
	if jO != 0 {
		goto cI
	}
	e6 = base.B2i32(a1 == 0)
cJ:
	jP = m.G1
	if jP == 0 {
		goto cK
	}
	a3 = a1
cL:
	jS = m.G1
	e8 = 0
	if base.B2i32(jS == e8)|base.B2i32(a2 == e8) != 0 {
		goto cM
	}
cN:
	jU = m.G1
	if jU == 0 {
		goto cO
	}
	bZ = a3
cP:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(a2 == 1) != 0 {
		goto cQ
	}
cR:
	jX = m.G1
	if jX == 0 {
		goto cS
	}
	b0 = bZ
cT:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(a2 == 2) != 0 {
		goto cU
	}
cV:
	j1 = m.G1
	if j1 == 0 {
		goto cW
	}
o:
	kc = m.G1
	if kc == 1 {
		u = n
		v = o
		w = e
		x = ap
		y = V
		z = c
		A = Y
		B = h
		C = ab
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 10
		goto a
	}
	goto aJ
cE:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	a1 = jG
	goto cF
e:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = b2
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	fb = 4
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + fb
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = b1
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + fb
	goto o
cG:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 4
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	a2 = jN
	goto cH
cI:
	e6 = e5
	goto cJ
cK:
	if e6 != 0 {
		jR = *(*int32)(unsafe.Add(a, _consts[53]))
		a3 = jR
		goto cL
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	jQ = base.B2i32(e7 < 0)
	if e7 < 0 {
		bZ = jQ
		goto cP
	}
	goto o
cM:
	e9 = 0
	m.StepsLeft = b - 1
	Fn3993(m, a3, 16848498, e9)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		b1 = a3
		b2 = e9
		goto e
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	fa = 1
	jW = m.G1
	if jW == fa {
		b1 = bZ
		b2 = fa
		goto e
	}
	goto cR
cS:
	jY = *(*int32)(unsafe.Add(a, _consts[53]))
	b0 = jY
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn3993(m, b0, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		b1 = b0
		b2 = 2
		goto e
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3041
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c
	goto aL
aM:
	a4 = 0
	kf = m.G1
	if kf == 2 {
		goto cX
	}
	a6 = V
	b3 = a4
	fc = a4
	b4 = a4
cY:
	ko = m.G1
	if ko == 2 {
		goto cZ
	}
	a7 = a4
c0:
	kv = m.G1
	if kv == 0 {
		goto c1
	}
	a8 = fc
c2:
	kx = m.G1
	if a8 != 0 {
		goto c3
	}
	fd = 1
c4:
	if fd != 0 {
		goto c5
	}
	cb = a6
	fk = b3
	fl = a8
	fm = b4
c6:
	kH = m.G1
	if kH == 0 {
		goto c7
	}
	fn = cb
	cc = fk
	cd = fl
	ce = fm
c8:
	kI = m.G1
	if kI == 0 {
		goto c9
	}
	bd = fn
da:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(a7 == 1) != 0 {
		goto db
	}
dc:
	kM = m.G1
	if kM == 0 {
		goto dd
	}
	aB = bd
	be = cc
	bf = cd
	bg = ce
f:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(a7 == 2) != 0 {
		goto de
	}
df:
	kP = m.G1
	if kP == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kZ = m.G1
	if kZ == 1 {
		u = n
		v = o
		w = e
		x = ap
		y = V
		z = c
		A = Y
		B = h
		C = ab
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 11
		goto a
	}
	ck = fp
	goto aN
cX:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 16
	kj = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(a5)))
	kl = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	km = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = kk
	b3 = kn
	fc = kl
	b4 = km
	goto cY
g:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = cj
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cf
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cg
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 16
	fp = 0
	goto p
cZ:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	a7 = ku
	goto c0
c1:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(a6+9))))
	a8 = base.B2i32(kw&2 == 0)
	goto c2
c3:
	fd = kx
	goto c4
c5:
	b5 = a6
	aq = b3
	ar = a8
	as = b4
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = m.G1
	if ky == 0 {
		goto di
	}
	a9 = b5
	aA = aq
	ba = ar
	b6 = as
dj:
	kA = m.G1
	if kA == 0 {
		goto dk
	}
	b8 = b6
dl:
	kB = m.G1
	fg = 0
	if base.B2i32(kB == fg)|base.B2i32(a7 == fg) != 0 {
		goto dm
	}
dn:
	kD = m.G1
	if kD == 0 {
		goto do
	}
	b9 = b8
dp:
	kE = m.G1
	if kE == 0 {
		goto dq
	}
	fi = a9
	fj = ba
dr:
	cb = fi
	fk = aA
	fl = fj
	fm = b9
	goto c6
di:
	Z = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	if Z == 2 {
		fn = Z
		cc = aq
		cd = ar
		ce = as
		goto c8
	}
	if Z == 0 {
		aB = Z
		be = aq
		bf = ar
		bg = as
		goto f
	}
	if Z&3 != 0 {
		aB = Z
		be = aq
		bf = ar
		bg = as
		goto f
	}
	kz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if kz&31 != 12 {
		aB = Z
		be = aq
		bf = ar
		bg = as
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	ff = fe & -2
	a9 = Z
	aA = fe
	ba = ff
	b6 = ff
	goto dj
dk:
	bb = b6
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb == 17969552 {
		b9 = bb
		goto dp
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(bb+52)))
	if b7 != 0 {
		bb = b7
		goto ds
	}
	b8 = b7
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn4019(m, ba, 17969552)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		cf = a9
		cg = aA
		ch = ba
		ci = b8
		cj = 0
		goto g
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	fh = a9 + 20
	if aA&1 == 0 {
		goto dt
	}
	bc = fh
du:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(bc+9))))
	ca = kG & 2
	if ca != 0 {
		b5 = bc
		aq = aA
		ar = ca
		as = b9
		goto dh
	}
	fi = bc
	fj = ca
	goto dr
dt:
	kF = *(*int32)(unsafe.Add(a, uint32(fh)))
	bc = kF
	goto du
c7:
	fp = cb
	goto p
c9:
	kJ = *(*int32)(unsafe.Add(a, _consts[56]))
	bd = kJ
	goto da
db:
	m.StepsLeft = b - 1
	Fn3993(m, bd, 16986430, 0)
	a = m.M
	b = m.StepsLeft
	fo = 1
	kL = m.G1
	if kL == fo {
		cf = bd
		cg = cc
		ch = cd
		ci = ce
		cj = fo
		goto g
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	Fn4020(m, aB, 16829911)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		cf = aB
		cg = be
		ch = bf
		ci = bg
		cj = 2
		goto g
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	cl = ck + 16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm == -1 {
		fD = n
		fE = o
		fF = e
		fG = cl
		fH = cm
		fI = c
		fJ = s
		fK = Y
		fL = h
		fM = ab
		fN = t
		fO = d
		fP = r
		fQ = j
		fR = k
		fS = i
		fT = f
		fU = Q
		fV = g
		gd = q
		ge = l
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm + 1
	fq = c + 32
	bi = fq
	bj = fq
	goto aP
aQ:
	cn = 0
	k2 = m.G1
	if k2 == 2 {
		goto dv
	}
	co = 3037
	cp = bi
	cq = 3038
	bk = bj
	fr = cn
	fs = cn
dw:
	ld = m.G1
	if ld == 2 {
		goto dx
	}
	ft = cn
dy:
	lk = m.G1
	if lk == 0 {
		goto dz
	}
	cs = fr
	ct = fs
dA:
	lm = m.G1
	fv = 0
	if base.B2i32(lm == fv)|base.B2i32(ft == fv) != 0 {
		goto dB
	}
	fw = bk
dC:
	lp = m.G1
	if lp == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lz = m.G1
	if lz == 1 {
		u = n
		v = o
		w = e
		x = bi
		y = bj
		z = c
		A = Y
		B = h
		C = ab
		D = t
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = Q
		L = g
		O = q
		P = l
		N = 12
		goto a
	}
	fy = fx
	goto aR
dv:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 24
	k6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(at)))
	k8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	la = *(*int32)(unsafe.Add(a, uint32(at)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(at)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(at)+20))
	co = k7
	cp = k8
	cq = k9
	bk = la
	fr = lc
	fs = lb
	goto dw
dE:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = 0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = cs
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 24
	fx = 0
	goto q
dx:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	ft = lj
	goto dy
dz:
	ll = m.G0
	cr = ll - 16
	m.G0 = cr
	fu = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = fu
	cs = fu
	ct = cr
	goto dA
dB:
	m.StepsLeft = b - 1
	ln = Fn4149(m, cs, co, cp, cq, bk)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		goto dE
	}
	fw = ln
	goto dC
dD:
	m.G0 = ct + 16
	fx = fw
	goto q
aS:
	m.G0 = c + 48
	dP = n
	fW = o
	dQ = e
	dR = h
	dS = d
	dT = i
	fX = f
	dU = g
	d6 = l
	fY = bl
	goto j
aT:
	m.StepsLeft = b - 1
	Fn4020(m, av, 16829911)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		u = n
		v = o
		w = e
		x = av
		y = aC
		z = c
		A = aD
		B = h
		C = aE
		D = aF
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = aG
		L = g
		O = q
		P = l
		N = 13
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	lF = *(*int32)(unsafe.Add(a, _consts[56]))
	bm = lF
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3993(m, bm, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		u = n
		v = o
		w = e
		x = bm
		y = cy
		z = c
		A = cz
		B = h
		C = cA
		D = cB
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = cC
		L = g
		O = q
		P = l
		N = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	lK = *(*int32)(unsafe.Add(a, _consts[5]))
	bs = lK
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3993(m, bs, 16985702, 0)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		u = n
		v = o
		w = e
		x = bs
		y = bn
		z = c
		A = bo
		B = h
		C = bp
		D = bq
		E = d
		F = r
		G = j
		H = k
		I = i
		J = f
		K = br
		L = g
		O = q
		P = l
		N = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	Fn4020(m, bt, 16829911)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		u = cE
		v = cF
		w = cG
		x = bt
		y = cH
		z = cI
		A = cK
		B = cL
		C = cM
		D = cN
		E = cO
		F = cP
		G = cQ
		H = cR
		I = cS
		J = cT
		K = cU
		L = cV
		O = dY
		P = dZ
		N = 16
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	lS = *(*int32)(unsafe.Add(a, _consts[56]))
	bu = lS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3993(m, bu, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		u = cW
		v = cX
		w = cY
		x = bu
		y = cZ
		z = c0
		A = c2
		B = c3
		C = c4
		D = c5
		E = c6
		F = c7
		G = c8
		H = c9
		I = da
		J = db
		K = dc
		L = dd
		O = d0
		P = d1
		N = 17
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	lX = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = lX
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3993(m, bv, 16985702, 0)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		u = de
		v = df
		w = dg
		x = bv
		y = dh
		z = di
		A = dk
		B = dl
		C = dm
		D = dn
		E = do
		F = dp
		G = dq
		H = dr
		I = ds
		J = dt
		K = du
		L = dv
		O = d2
		P = d3
		N = 18
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	l5 = *(*int32)(unsafe.Add(a, _consts[56]))
	bw = l5
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn3993(m, bw, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		u = dw
		v = dx
		w = dy
		x = bw
		y = dz
		z = dA
		A = dC
		B = dD
		C = dE
		D = dF
		E = dG
		F = dH
		G = dI
		H = dJ
		I = dK
		J = dL
		K = dM
		L = dN
		O = d4
		P = d5
		N = 19
		goto a
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	ma = *(*int32)(unsafe.Add(a, _consts[57]))
	dO = ma
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3993(m, dO, 16985338, 0)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		u = fD
		v = fE
		w = fF
		x = dO
		y = fH
		z = fI
		A = fK
		B = fL
		C = fM
		D = fN
		E = fO
		F = fP
		G = fQ
		H = fR
		I = fS
		J = fT
		K = fU
		L = fV
		O = gd
		P = ge
		N = 20
		goto a
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = dW + 16
	m.StepsLeft = b
	return dV
N:
	m.StepsLeft = b - 1
	Fn8601(m, dX, 2, 4)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		bx = dX
		by = f5
		bz = f6
		bA = f7
		bB = f8
		bC = f9
		bD = gb
		bG = gg
		bE = 3
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cG, cH, cI, cJ, cK, w, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, d, V, c, G, ad, R, S, bs, bt, bu int32
	var bv, aB, H, I, bw, c0, c1, c2, c3, c4, c5, c6, h, c7, c8, bx int32
	var aC, c9, da, by, bz, db, aD, bA, aE, ae, aF, g, af, dc, bB, dd int32
	var de, J, df, dg, bC, aG, bD, dh, bE, bF, ag, bG, W, di, dj, X int32
	var ah, z, dk, bH, dl, dm, dn, do, dp, aH, ai, aI, dq, dr, ds, f int32
	var dt, aJ, du, bI, bJ, bK, bL, aK, dv, dw, dx, dy, aL, aj, aM, K int32
	var aN, i, dz, dA, dB, e, dC, dD, bM, bN, bO, aO, dE, bP, aP, L int32
	var aQ, dF, bQ, dG, dH, dI, dJ, dK, aR, dL, dM, dN, aS, aT, aU, dO int32
	var dP, dQ, dR, dS, dT, dU, bR, dV, ak, dW, bS, dX, dY, bT, dZ, d0 int32
	var d1, d2, d3, d4, d5, aV, d6, d7, d8, bU, d9, N, ea, bV, aW, eb int32
	var bW, ec, ed, ee, ef, eg, aX, eh, ei, ej, al, aY, bX, ek, el, em int32
	var en, eo, ep, eq, bY, er, es, aZ, et, bZ, b0, eu, ev, b1, ew, ex int32
	var ey, ez, eA, eB, eC, a0, eD, eE, eF, b2, eG, am, eH, b3, eI, eJ int32
	var an, ao, eK, eL, eM, A, eN, eO, eP, b4, eQ, T, b5, eR, b6, eS int32
	var a1, eT, eU, ap, B, C, eV, eW, eX, O, eY, eZ, b7, e0, e1, a2 int32
	var e2, a3, b8, b9, ca, a4, aq, e3, a5, cb, a6, F, a7, e4, e5, e6 int32
	var y, e7, a8, cc, e8, a9, e9, fa, cd, fb, fc, ba, fd, fe, bb, ce int32
	var ff, cf, cg, fg, bc, ch, fh, bd, ar, be, fi, fj, fk, fl, fm, fn int32
	var fo, fp, as, fq, fr, fs, ft, fu, fv, fw, fx, ci, cj, fy, fz, ck int32
	var fA, fB, fC, fD, fE, fF, cl, fG, fH, fI, fJ, fK, cm, fL, D, fM int32
	var fN, bf, bg, fO, fP, Y, Z, fQ, fR, fS, at, U, fT, cn, fU, bh int32
	var bi, fV, fW, au, fX, co, bj, fY, fZ, f0, cp, f1, f2, cq, f3, f4 int32
	var av, aw, aa, f5, cr, f6, f7, P, f8, cs, ct, bk, f9, bl, ga, gb int32
	var ax, ay, bm, bn, gc, cu, gd, ge, Q, gf, az, cv, ab, gg, gh, bo int32
	var bp, aA, cw, gi, cx, gj, gk, ac, gl, cy, cz, cA, bq, gm, br, cB int32
	var cC, j, k, l, n, o, p, q, r, s, t, u, v, gn, gp, gq int32
	var gr, gs, gt, x, gu, gv, gw int32
	var cD, cE, cF int64
	E = 0
	cG = m.G1
	if cG == 2 {
		goto j
	}
	d = l0
	V = l1
	c = l2
	G = l3
	ad = l4
	R = l5
	S = l6
	bs = E
	bt = E
	bu = E
	bv = E
	aB = E
	H = E
	I = E
	bw = E
k:
	c0 = m.G1
	if c0 == 2 {
		goto l
	}
	h = E
m:
	c7 = m.G1
	if c7 == 0 {
		goto n
	}
	aE = bs
	ae = bt
	aF = bu
	g = bv
	af = bw
o:
	dc = m.G1
	bB = 0
	if base.B2i32(dc == bB)|base.B2i32(h == bB) != 0 {
		goto p
	}
	J = aE
q:
	df = m.G1
	if df == 0 {
		goto r
	}
	ag = ae
	bG = aF
	W = aB
s:
	di = m.G1
	if di == 0 {
		goto t
	}
	X = ad
	ah = J
	z = bG
u:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	dm = m.G1
	if dm == 0 {
		goto x
	}
	ai = V
	aI = ah
y:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	f = aI
A:
	dt = m.G1
	if dt == 0 {
		goto B
	}
	aj = ai
	aM = X
	K = R
	aN = S
	i = ag
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	e = aM
E:
	dC = m.G1
	if dC == 0 {
		goto F
	}
	aP = aj
	L = aN
	aQ = W
G:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	N = aP
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	aW = aQ
K:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	am = H
M:
	eH = m.G1
	if eH == 0 {
		goto N
	}
	an = aW
	ao = I
O:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
	A = am
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	ap = K
	B = an
	C = ao
S:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 7) != 0 {
		goto T
	}
	O = ap
U:
	eY = m.G1
	if eY == 0 {
		goto V
	}
	a6 = N
	F = L
	a7 = z
W:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 8) != 0 {
		goto X
	}
	y = a7
Y:
	e7 = m.G1
	if e7 == 0 {
		goto Z
	}
	bb = a6
	ce = f
aa:
	ff = m.G1
	if ff == 0 {
		goto ab
	}
	ar = bb
	be = ce
ac:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 9) != 0 {
		goto ad
	}
	D = be
ae:
	fM = m.G1
	if fM == 0 {
		goto af
	}
	bg = ar
ag:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 10) != 0 {
		goto ah
	}
ai:
	Y = bg
	Z = D
b:
	fQ = m.G1
	if fQ == 0 {
		goto aj
	}
	at = Y
	U = Z
ak:
	fT = m.G1
	if fT == 0 {
		goto al
	}
	bi = at
am:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(h == 11) != 0 {
		goto an
	}
ao:
	au = bi
d:
	fX = m.G1
	if fX == 0 {
		goto ap
	}
	bj = au
aq:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 12) != 0 {
		goto ar
	}
	cp = bj
as:
	f1 = m.G1
	if f1 == 0 {
		goto at
	}
	av = cp
	aw = e
	aa = O
au:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 13) != 0 {
		goto av
	}
	P = U
aw:
	f8 = m.G1
	if f8 == 0 {
		goto ax
	}
	ax = av
	ay = aw
	bm = i
	bn = y
ay:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(h == 14) != 0 {
		goto az
	}
	Q = ay
aA:
	gf = m.G1
	if gf == 0 {
		goto aB
	}
	bo = ax
	bp = c
	aA = P
	cw = bm
aC:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 15) != 0 {
		goto aD
	}
	ac = d
aE:
	gl = m.G1
	if gl == 0 {
		goto aF
	}
c:
	gm = m.G1
	if gm == 0 {
		goto aG
	}
aH:
	m.StepsLeft = b
	return
j:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 60
	cK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+56))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = cL
	V = cZ
	c = cM
	G = cN
	ad = cO
	R = cP
	S = cQ
	bs = cR
	bt = cS
	bu = cT
	bv = cU
	aB = cV
	H = cX
	I = cW
	bw = cY
	goto k
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = v
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = af
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 60
	m.StepsLeft = b
	return
l:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	h = c6
	goto m
n:
	c8 = m.G0
	bx = c8 - 32
	m.G0 = bx
	aC = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	by = base.B2i32(da&16 == aC)
	if by == aC {
		goto aI
	}
	aD = aC
	bA = by
aJ:
	aE = aD
	ae = aD + 44
	aF = bA
	g = bx
	af = c9
	goto o
aI:
	bz = d + 8
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	aD = db
	bA = bz
	goto aJ
p:
	m.StepsLeft = b - 1
	dd = Fn5418(m, ae, 36)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = V
		k = c
		l = ad
		n = R
		o = S
		p = aE
		q = ae
		r = aF
		s = aB
		t = H
		u = I
		v = 0
		goto a
	}
	J = dd
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	dg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bC = dg + 68
	aG = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aG + 1
	bD = J + 32
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	bE = dh & 192
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	cD = 4294967295
	*(*int64)(unsafe.Add(a, uint32(J+24))) = cD
	*(*int64)(unsafe.Add(a, uint32(J+16))) = cD
	bF = J + 12
	*(*int32)(unsafe.Add(a, uint32(bF))) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	ag = aG
	bG = bF
	W = bE
	goto s
t:
	if ad != 0 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	X = g + 20
	ah = 0
	z = dj
	goto u
v:
	m.StepsLeft = b - 1
	Fn5605(m, d, V, c, G, R, S, X, 0)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dl = m.G1
	if dl == bH {
		j = V
		k = c
		l = X
		n = R
		o = S
		p = ah
		q = ag
		r = z
		s = W
		t = H
		u = I
		v = bH
		goto a
	}
	goto w
x:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if dn == 0 {
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if do&16 != 0 {
		goto aK
	}
	aH = ah
aL:
	ai = aH + 44
	aI = aH
	goto y
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aH = dp
	goto aL
z:
	m.StepsLeft = b - 1
	dr = Fn5418(m, ai, 36)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		j = ai
		k = c
		l = X
		n = R
		o = S
		p = aI
		q = ag
		r = z
		s = W
		t = H
		u = I
		v = 2
		goto a
	}
	f = dr
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	aJ = d + 8
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bI = du + 68
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK
	cE = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = cE
	bL = 16
	*(*int64)(unsafe.Add(a, uint32(f+bL))) = cE
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bJ
	aK = f + 32
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dw = dv & 192
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dx&bL != 0 {
		goto aM
	}
	aL = 0
aN:
	aj = aL + 44
	aM = aL
	K = aJ
	aN = bK
	i = aK
	goto C
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = dy
	goto aN
D:
	m.StepsLeft = b - 1
	dA = Fn5418(m, aj, 36)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = aj
		k = c
		l = aM
		n = K
		o = aN
		p = f
		q = i
		r = z
		s = W
		t = H
		u = I
		v = 3
		goto a
	}
	e = dA
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	bM = dD + 68
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO
	cF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = cF
	*(*int64)(unsafe.Add(a, uint32(e+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bN
	aO = e + 32
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bP = dE & 192
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bP)
	aP = bP
	L = aO
	aQ = bO
	goto G
H:
	bQ = 0
	dG = m.G1
	if dG == 2 {
		goto aO
	}
	aS = 4
	aT = bQ
	aU = 16
aP:
	dO = m.G1
	if dO == 2 {
		goto aQ
	}
	bR = bQ
aR:
	dV = m.G1
	if dV == 0 {
		goto aS
	}
	ak = aS
aT:
	dW = m.G1
	bS = 0
	if base.B2i32(dW == bS)|base.B2i32(bR == bS) != 0 {
		goto aU
	}
	bT = ak
aV:
	dZ = m.G1
	if dZ == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d9 = m.G1
	if d9 == 1 {
		j = aP
		k = c
		l = e
		n = K
		o = L
		p = f
		q = i
		r = z
		s = aQ
		t = H
		u = I
		v = 4
		goto a
	}
	N = bU
	goto I
aO:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	dM = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = dL
	aT = dM
	aU = dN
	goto aP
aX:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ak
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	bU = 0
	goto e
aQ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bR = dU
	goto aR
aS:
	ak = aS<<12 | 0 | 26
	goto aT
aU:
	m.StepsLeft = b - 1
	dX = Fn4463(m, aT, ak, aU)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aX
	}
	bT = dX
	goto aV
aW:
	bU = bT
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = 0
	bV = N + 8
	*(*int32)(unsafe.Add(a, uint32(bV))) = 3122
	aW = bV
	goto K
L:
	bW = 0
	ec = m.G1
	if ec == 2 {
		goto aY
	}
	al = 16987648
	aY = 17
	bX = bW
aZ:
	ek = m.G1
	if ek == 2 {
		goto a0
	}
	bY = bW
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
	aZ = bX
a3:
	et = m.G1
	bZ = 0
	if base.B2i32(et == bZ)|base.B2i32(bY == bZ) != 0 {
		goto a4
	}
	b1 = al
a5:
	ew = m.G1
	if ew == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eG = m.G1
	if eG == 1 {
		j = N
		k = c
		l = e
		n = K
		o = L
		p = f
		q = i
		r = z
		s = aW
		t = H
		u = I
		v = 5
		goto a
	}
	am = b2
	goto M
aY:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)))
	ei = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	al = eh
	aY = ei
	bX = ej
	goto aZ
a7:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = b0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = al
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	b2 = 0
	goto f
a0:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bY = eq
	goto a1
a2:
	es = *(*int32)(unsafe.Add(a, _consts[7]))
	aZ = es
	goto a3
a4:
	b0 = 0
	m.StepsLeft = b - 1
	eu = Fn7552(m, aZ, al, aY, b0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto a7
	}
	b1 = eu
	goto a5
a6:
	b2 = b1
	goto f
N:
	b3 = d + 4
	eI = *(*int32)(unsafe.Add(a, uint32(b3)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+32)))
	an = b3
	ao = eJ
	goto O
P:
	m.StepsLeft = b - 1
	eL = Fn7636(m, am, ao)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = N
		k = c
		l = e
		n = K
		o = L
		p = f
		q = i
		r = z
		s = an
		t = am
		u = ao
		v = 6
		goto a
	}
	A = eL
	goto Q
R:
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b4+84))))
	if eQ&64 != 0 {
		a1 = 2
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if T == 0 {
		goto h
	}
	if T&3 != 0 {
		goto h
	}
	if b5&31 == 5 {
		a1 = T
		goto g
	}
h:
	if b5&8192 != 0 {
		goto a8
	}
	eR = *(*int32)(unsafe.Add(a, uint32(T+20)))
	b6 = eR
a9:
	eS = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	a1 = eS
g:
	eT = *(*int32)(unsafe.Add(a, uint32(K)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+100)))
	ap = eU
	B = eP
	C = a1
	goto S
a8:
	b6 = T + 12
	goto a9
T:
	m.StepsLeft = b - 1
	eW = Fn5665(m, N, A, B, C, 0, d, 4, ap)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		j = N
		k = c
		l = e
		n = ap
		o = L
		p = f
		q = i
		r = z
		s = B
		t = A
		u = C
		v = 7
		goto a
	}
	O = eW
	goto U
V:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b7 = 249
	e0 = eZ&b7 | 2
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a2 = 4
	e2 = e1&b7 | a2
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(e2)
	a3 = 8
	*(*int32)(unsafe.Add(a, uint32(f+a3))) = z
	b8 = z + a2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(f+a2))) = b9
	*(*int32)(unsafe.Add(a, uint32(b9+a3))) = f
	*(*int32)(unsafe.Add(a, uint32(b8))) = f
	ca = G + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = e
	if a4 == z {
		goto ba
	}
	aq = a4
bb:
	*(*int32)(unsafe.Add(a, uint32(e+a3))) = aq
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = e
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = e3 | a5
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f | a5
	cb = e | a5
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	a6 = cb
	F = a4
	a7 = aq
	goto W
ba:
	aq = f
	goto bb
X:
	m.StepsLeft = b - 1
	e5 = Fn3065(m, 5, g)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		j = a6
		k = c
		l = e
		n = O
		o = F
		p = f
		q = i
		r = a7
		s = B
		t = A
		u = C
		v = 8
		goto a
	}
	y = e5
	goto Y
Z:
	a8 = 28
	cc = f + a8
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = e8 + a9
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fa = e9 | 8
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fa)
	cd = e + a8
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = fb + a9
	fc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ba = fc + a8
	fd = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = fd + a9
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bb = fe & 16
	ce = ba
	goto aa
ab:
	if bb == 0 {
		goto bc
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	fh = base.B2i32(ch != 2)
	if ch != 2 {
		Y = fh
		Z = bc
		goto b
	}
	bd = bc
bd:
	ar = bd + 4
	be = bd
	goto ac
bc:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, 4))
	fg = base.B2i32(cg == 2)
	if cg == 2 {
		bd = cf
		goto bd
	}
	Y = fg
	Z = cf
	goto b
ad:
	fj = m.G1
	if fj == 2 {
		goto be
	}
	as = 3
bf:
	fq = m.G1
	fr = m.G1
	if fr == 2 {
		goto bg
	}
	ci = 0
bh:
	if base.B2i32(fq == 0)|base.B2i32(ci == 0) != 0 {
		goto bi
	}
	ck = as
bj:
	fA = m.G1
	if fA == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fL = m.G1
	if fL == 1 {
		j = ar
		k = c
		l = e
		n = O
		o = F
		p = be
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 9
		goto a
	}
	D = cm
	goto ae
be:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	as = fp
	goto bf
bl:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = cj
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cl
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = as
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + cl
	cm = 0
	goto i
bg:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	ci = fx
	goto bh
bi:
	cj = 0
	m.StepsLeft = b - 1
	fy = Fn3063(m, cj, as)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bl
	}
	ck = fy
	goto bj
bk:
	cm = ck
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	fN = base.B2i32(D == 0)
	if D == 0 {
		Y = fN
		Z = D
		goto b
	}
	bf = D & 3
	if bf != 0 {
		Y = bf
		Z = D
		goto b
	}
	bg = bf
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4467(m, d, D)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		j = bg
		k = c
		l = e
		n = O
		o = F
		p = D
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 10
		goto a
	}
	goto ai
aj:
	fR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+4)))
	at = base.B2i32(y == 0)
	U = fS
	goto ak
al:
	if at != 0 {
		au = at
		goto d
	}
	cn = y & 3
	if cn != 0 {
		au = cn
		goto d
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bh = fU & 8
	if bh != 0 {
		au = bh
		goto d
	}
	bi = bh
	goto am
an:
	m.StepsLeft = b - 1
	Fn8431(m, y)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		j = bi
		k = c
		l = e
		n = O
		o = F
		p = U
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 11
		goto a
	}
	goto ao
ap:
	co = y + 4
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	bj = co
	goto aq
ar:
	m.StepsLeft = b - 1
	fZ = Fn3077(m, U, y)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		j = bj
		k = c
		l = e
		n = O
		o = F
		p = U
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 12
		goto a
	}
	cp = fZ
	goto as
at:
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if f2 == 0 {
		goto c
	}
	cq = c + 4
	f3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	av = f4
	aw = cq
	aa = f3
	goto au
av:
	cr = 0
	m.StepsLeft = b - 1
	f6 = Fn5414(m, d, av, aa, 14, cr, cr)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		j = av
		k = c
		l = aw
		n = aa
		o = F
		p = U
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 13
		goto a
	}
	P = f6
	goto aw
ax:
	cs = 4
	ct = P + cs
	bk = af + cs
	f9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = f9
	*(*int32)(unsafe.Add(a, uint32(bk))) = P
	*(*int32)(unsafe.Add(a, uint32(P+8))) = af
	bl = *(*int32)(unsafe.Add(a, uint32(ct)))
	if bl != 0 {
		goto bm
	}
bn:
	ga = *(*int32)(unsafe.Add(a, uint32(aw)))
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = gb
	ay = ga
	bm = bl
	bn = bk
	goto ay
bm:
	*(*int32)(unsafe.Add(a, uint32(bl+8))) = P
	goto bn
az:
	cu = 0
	m.StepsLeft = b - 1
	gd = Fn5414(m, d, ax, ay, 57, cu, cu)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = ax
		k = c
		l = ay
		n = aa
		o = F
		p = P
		q = bm
		r = bn
		s = B
		t = A
		u = C
		v = 14
		goto a
	}
	Q = gd
	goto aA
aB:
	az = G + 12
	cv = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = cv
	*(*int32)(unsafe.Add(a, uint32(az))) = Q
	*(*int32)(unsafe.Add(a, uint32(cv+4))) = Q
	ab = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ab != 0 {
		goto bo
	}
bp:
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	gh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bo = gg
	bp = gh
	aA = az
	cw = ab
	goto aC
bo:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(az))) = ab
	goto bp
aD:
	cx = 0
	m.StepsLeft = b - 1
	gj = Fn5414(m, d, bo, bp, 9, cx, cx)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		j = bo
		k = bp
		l = Q
		n = aa
		o = F
		p = aA
		q = cw
		r = bn
		s = B
		t = A
		u = C
		v = 15
		goto a
	}
	ac = gj
	goto aE
aF:
	cy = 8
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(ac+cy))) = cz
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(cz+cA))) = ac
	bq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bq
	*(*int32)(unsafe.Add(a, uint32(bq+cy))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac+cA))) = bq
	goto c
aG:
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cB = G + 12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(br+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(cB))) = br
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = br
	m.G0 = g + 32
	goto aH
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cn, co, cp, cq, cr, r, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, f, u, N, ax, ay, bi, bj, bk, bl, bm, bn, cD, cE, cF int32
	var cG, cH, cI, cJ, g, cK, cL, U, x, bo, s, V, az, v, bp, cM int32
	var W, aA, cN, bq, X, Y, O, aB, br, bs, bt, bu, Z, aC, aD, aE int32
	var cO, aF, aa, cP, bv, ab, aG, ac, ad, cQ, ae, aH, bw, cR, bx, P int32
	var Q, cS, cT, cU, aI, af, ag, aJ, h, aK, i, e, cV, by, cW, cX int32
	var d, cY, cZ, bz, bA, bB, aL, c0, bC, aM, aN, aO, c1, bD, c2, bE int32
	var c3, C, c4, bF, aP, bG, ah, aQ, c, c5, bH, c6, c7, R, c8, bI int32
	var bJ, aR, c9, ai, aS, aT, da, bK, db, dc, y, dd, bL, bM, bN, aU int32
	var aj, de, bO, df, dg, dh, di, dj, aV, dk, dl, dm, ak, z, bP, dn int32
	var do, dp, dq, dr, ds, dt, al, du, dv, aW, q, dw, bQ, aX, dx, bR int32
	var dy, dz, am, dA, dB, dC, an, dD, dE, bS, dF, aY, dG, ao, aZ, dH int32
	var dI, dJ, bT, dK, a0, a1, a2, dL, dM, dN, dO, dP, dQ, a3, dR, dS int32
	var dT, bU, dU, a4, dV, ap, dW, bV, dX, dY, D, dZ, bW, bX, aq, a5 int32
	var d0, bY, d1, d2, E, d3, bZ, b0, ar, a6, d4, b1, d5, d6, F, d7 int32
	var b2, b3, b4, a7, a8, d8, b5, b6, d9, ea, G, eb, b7, b8, S, as int32
	var ec, b9, ed, ee, H, ef, ca, at, eg, cb, eh, ei, I, ej, a9, au int32
	var A, ek, cc, el, em, J, en, ba, bb, eo, cd, ep, eq, K, er, bc int32
	var bd, es, ce, et, eu, B, ev, cf, be, cg, av, ew, ch, ex, ey, L int32
	var ez, bf, bg, eA, ci, eB, eC, T, eD, bh, cj, eE, ck, eF, eG, aw int32
	var eH, cl, j, k, l, n, o, p, eI, eJ, eK, eL, eM, eN, t, eO int32
	var eP, eQ int32
	var cm int64
	_ = cQ
	w = 0
	cn = m.G1
	if cn == 2 {
		goto g
	}
	f = l0
	u = l1
	N = l2
	ax = l3
	ay = l4
	bi = w
	bj = w
	bk = w
	bl = w
	bm = w
	bn = w
h:
	cD = m.G1
	if cD == 2 {
		goto i
	}
	g = w
j:
	cK = m.G1
	if cK == 0 {
		goto k
	}
	af = u
	ag = bi
	aJ = bj
	h = bk
	aK = bl
	i = bm
	e = bn
l:
	cV = m.G1
	by = 0
	if base.B2i32(cV == by)|base.B2i32(g == by) != 0 {
		goto m
	}
	d = aK
n:
	cY = m.G1
	if cY == 0 {
		goto o
	}
	aM = af
	aN = N
	aO = aJ
p:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	C = ag
r:
	c4 = m.G1
	if c4 == 0 {
		goto s
	}
	ah = aM
	aQ = aN
	c = aO
t:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	R = C
v:
	c8 = m.G1
	if c8 == 0 {
		goto w
	}
	ai = ah
	aS = aQ
	aT = R
x:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	y = aT
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	aU = ai
	aj = aS
B:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	a4 = aU
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	ap = a4
F:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 5) != 0 {
		goto G
	}
	D = y
H:
	dZ = m.G1
	if dZ == 0 {
		goto I
	}
	aq = ap
	a5 = aj
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
	E = D
L:
	d3 = m.G1
	if d3 == 0 {
		goto M
	}
	ar = aq
	a6 = a5
N:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 7) != 0 {
		goto O
	}
	F = E
P:
	d7 = m.G1
	if d7 == 0 {
		goto Q
	}
	a7 = ar
	a8 = a6
R:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 8) != 0 {
		goto S
	}
	G = F
T:
	eb = m.G1
	if eb == 0 {
		goto U
	}
	S = a7
	as = a8
V:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 9) != 0 {
		goto W
	}
	H = G
X:
	ef = m.G1
	if ef == 0 {
		goto Y
	}
	at = as
Z:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 10) != 0 {
		goto aa
	}
	I = H
ab:
	ej = m.G1
	if ej == 0 {
		goto ac
	}
	au = S
	A = at
ad:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(g == 11) != 0 {
		goto ae
	}
	J = I
af:
	en = m.G1
	if en == 0 {
		goto ag
	}
	bb = au
ah:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 12) != 0 {
		goto ai
	}
	K = J
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	bd = bb
al:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 13) != 0 {
		goto am
	}
	B = K
an:
	ev = m.G1
	if ev == 0 {
		goto ao
	}
	av = bd
ap:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 14) != 0 {
		goto aq
	}
	L = d
ar:
	ez = m.G1
	if ez == 0 {
		goto as
	}
	bg = B
at:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 15) != 0 {
		goto au
	}
	T = L
av:
	eD = m.G1
	if eD == 0 {
		goto aw
	}
	cj = bg
ax:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 16) != 0 {
		goto ay
	}
	aw = h
az:
	eH = m.G1
	if eH == 0 {
		goto aA
	}
aB:
	m.StepsLeft = b
	return
g:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 44
	cr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = cs
	u = cC
	N = ct
	ax = cu
	ay = cv
	bi = cw
	bj = cx
	bk = cy
	bl = cA
	bm = cz
	bn = cB
	goto h
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = p
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = e
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 44
	m.StepsLeft = b
	return
i:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	g = cJ
	goto j
k:
	cL = m.G0
	U = cL - 144
	m.G0 = U
	x = *(*int32)(unsafe.Add(a, uint32(u - -64)))
	bo = 8
	s = *(*int32)(unsafe.Add(a, uint32(N+bo)))
	V = *(*int32)(unsafe.Add(a, uint32(u+60)))
	az = *(*int32)(unsafe.Add(a, uint32(V+bo)))
	v = *(*int32)(unsafe.Add(a, uint32(u+112)))
	bp = az + v<<2
	cM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(cM) <= uint32(s) {
		goto aC
	}
	bu = v - 8
	if uint32(v) < uint32(bu) {
		goto aD
	}
	Z = bu
aE:
	aC = v
	aD = bp - 4
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aC) <= uint32(Z) {
		aF = Z
		goto c
	}
	aE = aC - 1
	cO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(s) < uint32(cO) {
		aC = aE
		aD = aD - 4
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(u+112))) = aE
	P = Z
	Q = x + aE
b:
	cS = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cT&16 != 0 {
		goto aG
	}
	aI = 0
aH:
	af = aI + 44
	ag = P
	aJ = aI
	h = Q
	aK = s
	i = cS
	e = U
	goto l
c:
	aa = U + 136
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	bv = *(*int32)(unsafe.Add(a, uint32(V+8)))
	ab = 0
	aG = cP - 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(uint32(aG-ab)>>1) + ab
	ad = *(*int32)(unsafe.Add(a, uint32(bv+ac<<2)))
	if s == ad {
		goto aJ
	}
	cQ = base.B2i32(uint32(ad) < uint32(s))
	if uint32(ad) < uint32(s) {
		goto aK
	}
	ae = ab
aL:
	if uint32(ad) < uint32(s) {
		goto aM
	}
	aH = ac - 1
aN:
	if uint32(ae) <= uint32(aH) {
		ab = ae
		aG = aH
		goto aI
	}
	bw = ae - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + x
	cR = *(*int32)(unsafe.Add(a, uint32(bv+bw<<2)))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = s - cR
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(U)+136))
	*(*int32)(unsafe.Add(a, uint32(u+112))) = bx - x
	P = aF
	Q = bx
	goto b
aC:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	aA = v + 1
	if uint32(aA) < uint32(W) {
		goto aP
	}
aQ:
	P = W
	Q = x + v
	goto b
aR:
	bq = v + 9
	if uint32(bq) < uint32(W) {
		goto aS
	}
	X = W
aT:
	if uint32(X) <= uint32(aA) {
		aF = X
		goto c
	}
	Y = X - 1
	O = v
	aB = az + v<<2 + 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(s) < uint32(br) {
		goto aV
	}
	if s == br {
		goto aW
	}
	bt = O + 1
	if Y != bt {
		O = bt
		aB = aB + 4
		goto aU
	}
	aF = Y
	goto c
aP:
	cN = *(*int32)(unsafe.Add(a, uint32(aA<<2+az)))
	if uint32(cN) <= uint32(s) {
		goto aR
	}
	goto aQ
aS:
	X = bq
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(u+112))) = O
	P = Y
	Q = x + O
	goto b
aW:
	bs = O + 1
	*(*int32)(unsafe.Add(a, uint32(u+112))) = bs
	P = Y
	Q = x + bs
	goto b
aD:
	Z = 0
	goto aE
aJ:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = x + ac
	goto aO
aK:
	ae = ac + 1
	goto aL
aM:
	aH = aG
	goto aN
aG:
	cU = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aI = cU
	goto aH
m:
	m.StepsLeft = b - 1
	cW = Fn5418(m, af, 36)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = af
		k = N
		l = ag
		n = aJ
		o = aK
		p = 0
		goto a
	}
	d = cW
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bz = cZ + 68
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB
	cm = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = cm
	*(*int64)(unsafe.Add(a, uint32(d+16))) = cm
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bA
	aL = d + 32
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bC = c0 & 192
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bC)
	aM = bC
	aN = bB
	aO = aL
	goto p
q:
	bD = 0
	m.StepsLeft = b - 1
	c2 = Fn5414(m, f, h, i, 18, bD, bD)
	a = m.M
	b = m.StepsLeft
	bE = 1
	c3 = m.G1
	if c3 == bE {
		j = aM
		k = aN
		l = ag
		n = aO
		o = d
		p = bE
		goto a
	}
	C = c2
	goto r
s:
	bF = C + 8
	aP = ax + 12
	bG = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	*(*int32)(unsafe.Add(a, uint32(aP))) = C
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = d
	ah = e + 128
	aQ = bF
	c = aP
	goto t
u:
	bH = 1
	m.StepsLeft = b - 1
	c6 = Fn5417(m, f, h, i, 21, bH, ah)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bH {
		j = ah
		k = aQ
		l = C
		n = c
		o = d
		p = 2
		goto a
	}
	R = c6
	goto v
w:
	bI = R + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = R
	aR = d + 28
	c9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 3
	ai = e + 112
	aS = bI
	aT = aR
	goto x
y:
	bK = 1
	m.StepsLeft = b - 1
	db = Fn5417(m, f, h, i, 16, bK, ai)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bK {
		j = ai
		k = aS
		l = aT
		n = c
		o = d
		p = 3
		goto a
	}
	y = db
	goto z
A:
	bL = y + 8
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	bN = bM + 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = y
	aU = bN
	aj = bL
	goto B
C:
	bO = 0
	df = m.G1
	if df == 2 {
		goto aX
	}
	ak = 16866605
	z = 30
	bP = bO
aY:
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	al = bO
a0:
	du = m.G1
	if du == 0 {
		goto a1
	}
	q = bP
a2:
	dw = m.G1
	if dw == 0 {
		goto a3
	}
	aX = ak
a4:
	dx = m.G1
	bR = 0
	if base.B2i32(dx == bR)|base.B2i32(al == bR) != 0 {
		goto a5
	}
a6:
	dz = m.G1
	if dz == 0 {
		goto a7
	}
	am = aX
e:
	dA = m.G1
	if dA == 0 {
		goto a8
	}
	an = am
a9:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(al == 1) != 0 {
		goto ba
	}
	aY = an
bb:
	dG = m.G1
	if dG == 0 {
		goto bc
	}
	ao = aY
	aZ = z
bd:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(al == 2) != 0 {
		goto be
	}
	bT = ao
bf:
	dK = m.G1
	if dK == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dU = m.G1
	if dU == 1 {
		j = aU
		k = aj
		l = y
		n = c
		o = d
		p = 4
		goto a
	}
	a4 = bU
	goto D
aX:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aV)))
	dl = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ak = dk
	z = dm
	bP = dl
	goto aY
d:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = a2
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = q
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bU = 0
	goto f
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	al = dt
	goto a0
a1:
	dv = m.G0
	aW = dv - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = 1610612736
	q = aW
	goto a2
a3:
	if ak != 0 {
		am = ak
		goto e
	}
	bQ = 17013876
	if z == 0 {
		am = bQ
		goto e
	}
	aX = bQ
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		a0 = aX
		a1 = z
		a2 = 0
		goto d
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = z
	dB = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dB
	dC = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+30)) = uint16(dC)
	an = q + 4
	goto a9
ba:
	m.StepsLeft = b - 1
	dE = Fn7529(m, an)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dF = m.G1
	if dF == bS {
		a0 = an
		a1 = z
		a2 = bS
		goto d
	}
	aY = dE
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aY
	ao = q + 4
	aZ = q + 30
	goto bd
be:
	m.StepsLeft = b - 1
	dI = Fn7513(m, 18726576, ao, aZ)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		a0 = ao
		a1 = aZ
		a2 = 2
		goto d
	}
	bT = dI
	goto bf
bg:
	m.G0 = q + 32
	bU = bT
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = a4
	ap = e + 96
	goto F
G:
	bV = 1
	m.StepsLeft = b - 1
	dX = Fn5417(m, f, h, i, 7, bV, ap)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bV {
		j = ap
		k = aj
		l = y
		n = c
		o = d
		p = 5
		goto a
	}
	D = dX
	goto H
I:
	bW = D + 8
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(bX+4))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 7
	aq = e + 80
	a5 = bW
	goto J
K:
	bY = 1
	m.StepsLeft = b - 1
	d1 = Fn5417(m, f, h, i, 59, bY, aq)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bY {
		j = aq
		k = a5
		l = D
		n = c
		o = d
		p = 6
		goto a
	}
	E = d1
	goto L
M:
	bZ = E + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(b0+4))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 11
	ar = e - -64
	a6 = bZ
	goto N
O:
	b1 = 1
	m.StepsLeft = b - 1
	d5 = Fn5417(m, f, h, i, 59, b1, ar)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == b1 {
		j = ar
		k = a6
		l = E
		n = c
		o = d
		p = 7
		goto a
	}
	F = d5
	goto P
Q:
	b2 = F + 8
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	b4 = b3 + 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = F
	a7 = b4
	a8 = b2
	goto R
S:
	b5 = 0
	b6 = 1
	m.StepsLeft = b - 1
	d9 = Fn5455(m, f, h, i, 173, 7, b5, b6, b5)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == b6 {
		j = a7
		k = a8
		l = F
		n = c
		o = d
		p = 8
		goto a
	}
	G = d9
	goto T
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = b7
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = G
	b8 = ay << 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = b8 + 5
	S = b8
	as = e + 48
	goto V
W:
	b9 = 1
	m.StepsLeft = b - 1
	ed = Fn5417(m, f, h, i, 60, b9, as)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == b9 {
		j = S
		k = as
		l = G
		n = c
		o = d
		p = 9
		goto a
	}
	H = ed
	goto X
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = ca
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	at = e + 32
	goto Z
aa:
	cb = 1
	m.StepsLeft = b - 1
	eh = Fn5417(m, f, h, i, 7, cb, at)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == cb {
		j = S
		k = at
		l = H
		n = c
		o = d
		p = 10
		goto a
	}
	I = eh
	goto ab
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S + 9
	au = e + 16
	A = a9
	goto ad
ae:
	cc = 1
	m.StepsLeft = b - 1
	el = Fn5417(m, f, h, i, 60, cc, au)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == cc {
		j = au
		k = A
		l = I
		n = c
		o = d
		p = 11
		goto a
	}
	J = el
	goto af
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = ba
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = J
	bb = ba
	goto ah
ai:
	cd = 0
	m.StepsLeft = b - 1
	ep = Fn5414(m, f, h, i, 9, cd, cd)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = bb
		k = A
		l = J
		n = c
		o = d
		p = 12
		goto a
	}
	K = ep
	goto aj
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = K
	bd = bc
	goto al
am:
	ce = 0
	m.StepsLeft = b - 1
	et = Fn5414(m, f, h, i, 9, ce, ce)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		j = bd
		k = A
		l = K
		n = c
		o = d
		p = 13
		goto a
	}
	B = et
	goto an
ao:
	cf = 8
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B+cf))) = be
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(be+cg))) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d+cf))) = B
	*(*int32)(unsafe.Add(a, uint32(B+cg))) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	av = be
	goto ap
aq:
	ch = 1
	m.StepsLeft = b - 1
	ex = Fn5417(m, f, h, i, 60, ch, e)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == ch {
		j = av
		k = A
		l = B
		n = c
		o = d
		p = 14
		goto a
	}
	L = ex
	goto ar
as:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bf
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = L
	bg = bf
	goto at
au:
	ci = 0
	m.StepsLeft = b - 1
	eB = Fn5414(m, f, h, i, 9, ci, ci)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		j = av
		k = A
		l = bg
		n = c
		o = L
		p = 15
		goto a
	}
	T = eB
	goto av
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = bh
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = T
	cj = bh
	goto ax
ay:
	ck = 0
	m.StepsLeft = b - 1
	eF = Fn5414(m, f, h, i, 9, ck, ck)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		j = av
		k = A
		l = cj
		n = c
		o = T
		p = 16
		goto a
	}
	aw = eF
	goto az
aA:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = cl
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	*(*int32)(unsafe.Add(a, uint32(cl+4))) = aw
	m.G0 = e + 144
	goto aB
}
func Fn5666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, a1, a2, a3, a4, a5, U, a6, a7, a8, c, d, ar, a9, ba, bb int32
	var bc, bd, be, bf, e, bg, k, bh, bi, bj, n, bk, as, bl, at, bm int32
	var bn, V, bo, o, bp, bq, au, H, br, bs, av, bt, W, bu, bv, bw int32
	var aw, bx, p, by, ax, bz, bA, bB, X, bC, q, bD, bE, ay, I, bF int32
	var bG, bH, Y, bI, bJ, bK, az, bL, r, bM, aA, bN, bO, bP, Z, bQ int32
	var s, bR, bS, aB, J, bT, bU, bV, aa, bW, bX, bY, aC, bZ, t, b0 int32
	var aD, b1, b2, b3, ab, b4, u, b5, b6, aE, K, b7, b8, b9, ac, ca int32
	var cb, cc, aF, cd, v, ce, aG, cf, cg, ch, ad, ci, w, cj, ck, aH int32
	var L, cl, cm, cn, ae, co, cp, cq, aI, cr, x, cs, aJ, ct, cu, cv int32
	var af, cw, y, cx, cy, aK, N, cz, cA, cB, ag, cC, cD, cE, aL, cF int32
	var z, cG, aM, cH, cI, cJ, ah, cK, A, cL, cM, aN, O, cN, cO, cP int32
	var ai, cQ, cR, cS, aO, cT, B, cU, aP, cV, cW, cX, aj, cY, C, cZ int32
	var c0, aQ, P, c1, c2, c3, ak, c4, c5, c6, aR, c7, D, c8, aS, c9 int32
	var aT, da, db, al, dc, E, dd, de, aU, Q, df, dg, dh, am, di, dj int32
	var dk, aV, dl, F, dm, aW, dn, do, dp, an, dq, G, dr, ds, aX, l int32
	var dt, du, dv, j, dw, aY, dx, dy, dz, dA, aZ, ao, dB, R, S, dC int32
	var dD, T, dE, dF, dG, a0, dH, f, g, h, i, dI, dJ, dK, dL, dM int32
	var dN, ap, dO, dP, dQ int32
	var dR, dS int64
	aq = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	c = l0
	d = l1
	ar = aq
n:
	a9 = m.G1
	if a9 == 2 {
		goto o
	}
	e = aq
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	k = ar
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	n = k
t:
	bk = m.G1
	if n != 0 {
		goto u
	}
	as = 1
v:
	if as != 0 {
		goto w
	}
	o = n
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	H = o
z:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	W = H
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	p = W
D:
	by = m.G1
	if p != 0 {
		goto E
	}
	ax = 1
F:
	if ax != 0 {
		goto G
	}
	q = p
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	I = q
J:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	Y = I
L:
	bI = m.G1
	if bI == 0 {
		goto M
	}
	r = Y
N:
	bM = m.G1
	if r != 0 {
		goto O
	}
	aA = 1
P:
	if aA != 0 {
		goto Q
	}
	s = r
R:
	bR = m.G1
	if bR == 0 {
		goto S
	}
	J = s
T:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	aa = J
V:
	bW = m.G1
	if bW == 0 {
		goto W
	}
	t = aa
X:
	b0 = m.G1
	if t != 0 {
		goto Y
	}
	aD = 1
Z:
	if aD != 0 {
		goto aa
	}
	u = t
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	K = u
ad:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
	ac = K
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	v = ac
ah:
	ce = m.G1
	if v != 0 {
		goto ai
	}
	aG = 1
aj:
	if aG != 0 {
		goto ak
	}
	w = v
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	L = w
an:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
	ae = L
ap:
	co = m.G1
	if co == 0 {
		goto aq
	}
	x = ae
ar:
	cs = m.G1
	if x != 0 {
		goto as
	}
	aJ = 1
at:
	if aJ != 0 {
		goto au
	}
	y = x
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	N = y
ax:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 11) != 0 {
		goto ay
	}
	ag = N
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
	z = ag
aB:
	cG = m.G1
	if z != 0 {
		goto aC
	}
	aM = 1
aD:
	if aM != 0 {
		goto aE
	}
	A = z
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	O = A
aH:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 13) != 0 {
		goto aI
	}
	ai = O
aJ:
	cQ = m.G1
	if cQ == 0 {
		goto aK
	}
	B = ai
aL:
	cU = m.G1
	if B != 0 {
		goto aM
	}
	aP = 1
aN:
	if aP != 0 {
		goto aO
	}
	C = B
aP:
	cZ = m.G1
	if cZ == 0 {
		goto aQ
	}
	P = C
aR:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 15) != 0 {
		goto aS
	}
	ak = P
aT:
	c4 = m.G1
	if c4 == 0 {
		goto aU
	}
	D = ak
aV:
	c8 = m.G1
	if D != 0 {
		goto aW
	}
	aS = 1
aX:
	if aS != 0 {
		goto aY
	}
	E = D
aZ:
	dd = m.G1
	if dd == 0 {
		goto a0
	}
	Q = E
a1:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 17) != 0 {
		goto a2
	}
	am = Q
a3:
	di = m.G1
	if di == 0 {
		goto a4
	}
	F = am
a5:
	dm = m.G1
	if F != 0 {
		goto a6
	}
	aW = 1
a7:
	if aW != 0 {
		goto a8
	}
	G = F
a9:
	dr = m.G1
	if dr == 0 {
		goto ba
	}
	l = G
bb:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 19) != 0 {
		goto bc
	}
	j = d
bd:
	dw = m.G1
	if dw != 0 {
		goto be
	}
	if j == 2 {
		goto c
	}
	aY = base.B2i32(j&1 == 0)
bf:
	dx = m.G1
	if aY|dx != 0 {
		goto bg
	}
	ao = j >> 1
bh:
	dB = m.G1
	if dB == 0 {
		goto bi
	}
	R = ao
	S = l
b:
	dC = m.G1
	if dC == 0 {
		goto bj
	}
	T = c
bk:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 21) != 0 {
		goto bl
	}
bm:
	dG = m.G1
	if dG == 0 {
		goto bn
	}
	a0 = T
bo:
	dH = m.G1
	if dH == 0 {
		goto bp
	}
c:
	m.StepsLeft = b
	return
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c = a6
	d = a8
	ar = a7
	goto n
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = f
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = h
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	m.StepsLeft = b
	return
o:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	e = bf
	goto p
q:
	switch d {
	case 0:
		goto bq
	default:
	case 2:
		goto br
	case 6:
		a0 = c
		goto bo
	}
	k = base.B2i32(d == 0)
	goto r
bq:
	*(*int64)(unsafe.Add(a, uint32(c))) = 192
	m.StepsLeft = b
	return
br:
	dR = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c))) = dR
	m.StepsLeft = b
	return
s:
	if k != 0 {
		R = d
		S = k
		goto b
	}
	if d&3 != 0 {
		R = d
		S = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if bi&31 != 8 {
		R = d
		S = k
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c))) = dS
	bj = *(*int32)(unsafe.Add(a, _consts[59]))
	n = bj
	goto t
u:
	as = bk
	goto v
w:
	bl = m.G1
	at = 0
	if base.B2i32(bl == at)|base.B2i32(e == at) != 0 {
		goto bs
	}
	V = n
bt:
	bo = m.G1
	if bo == 0 {
		goto bu
	}
bv:
	o = V
	goto x
bs:
	m.StepsLeft = b - 1
	bm = Fn7939(m, 16883199, 18)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = c
		g = d
		h = n
		i = 0
		goto a
	}
	V = bm
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[59])) = V
	goto bv
y:
	if o&1 != 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	bq = Fn7945(m, o)
	a = m.M
	b = m.StepsLeft
	au = bq
bx:
	H = au
	goto z
bw:
	au = o<<8 | 14
	goto bx
A:
	m.StepsLeft = b - 1
	bs = Fn4760(m, d, H)
	a = m.M
	b = m.StepsLeft
	av = 1
	bt = m.G1
	if bt == av {
		f = c
		g = d
		h = H
		i = av
		goto a
	}
	W = bs
	goto B
C:
	switch W {
	case 0:
		goto by
	default:
	case 6:
		goto bz
	}
bA:
	bx = *(*int32)(unsafe.Add(a, _consts[60]))
	p = bx
	goto D
d:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aw)
	goto bA
by:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aw = bw & -2
	goto d
bz:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aw = bv | 1
	goto d
E:
	ax = by
	goto F
G:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto bB
	}
	X = p
bC:
	bC = m.G1
	if bC == 0 {
		goto bD
	}
bE:
	q = X
	goto H
bB:
	m.StepsLeft = b - 1
	bA = Fn7939(m, 16841144, 21)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		f = c
		g = d
		h = p
		i = 2
		goto a
	}
	X = bA
	goto bC
bD:
	*(*int32)(unsafe.Add(a, _consts[60])) = X
	goto bE
I:
	if q&1 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	bE = Fn7945(m, q)
	a = m.M
	b = m.StepsLeft
	ay = bE
bG:
	I = ay
	goto J
bF:
	ay = q<<8 | 14
	goto bG
K:
	m.StepsLeft = b - 1
	bG = Fn4760(m, d, I)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		f = c
		g = d
		h = I
		i = 3
		goto a
	}
	Y = bG
	goto L
M:
	switch Y {
	case 0:
		goto bH
	default:
	case 6:
		goto bI
	}
bJ:
	bL = *(*int32)(unsafe.Add(a, _consts[61]))
	r = bL
	goto N
e:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(az)
	goto bJ
bH:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	az = bK & -3
	goto e
bI:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	az = bJ | 2
	goto e
O:
	aA = bM
	goto P
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto bK
	}
	Z = r
bL:
	bQ = m.G1
	if bQ == 0 {
		goto bM
	}
bN:
	s = Z
	goto R
bK:
	m.StepsLeft = b - 1
	bO = Fn7939(m, 16841122, 21)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = c
		g = d
		h = r
		i = 4
		goto a
	}
	Z = bO
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[61])) = Z
	goto bN
S:
	if s&1 != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	bS = Fn7945(m, s)
	a = m.M
	b = m.StepsLeft
	aB = bS
bP:
	J = aB
	goto T
bO:
	aB = s<<8 | 14
	goto bP
U:
	m.StepsLeft = b - 1
	bU = Fn4760(m, d, J)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = c
		g = d
		h = J
		i = 5
		goto a
	}
	aa = bU
	goto V
W:
	switch aa {
	case 0:
		goto bQ
	default:
	case 6:
		goto bR
	}
bS:
	bZ = *(*int32)(unsafe.Add(a, _consts[62]))
	t = bZ
	goto X
f:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aC)
	goto bS
bQ:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aC = bY & -5
	goto f
bR:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aC = bX | 4
	goto f
Y:
	aD = b0
	goto Z
aa:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 6) != 0 {
		goto bT
	}
	ab = t
bU:
	b4 = m.G1
	if b4 == 0 {
		goto bV
	}
bW:
	u = ab
	goto ab
bT:
	m.StepsLeft = b - 1
	b2 = Fn7939(m, 16840161, 23)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = c
		g = d
		h = t
		i = 6
		goto a
	}
	ab = b2
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[62])) = ab
	goto bW
ac:
	if u&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	b6 = Fn7945(m, u)
	a = m.M
	b = m.StepsLeft
	aE = b6
bY:
	K = aE
	goto ad
bX:
	aE = u<<8 | 14
	goto bY
ae:
	m.StepsLeft = b - 1
	b8 = Fn4760(m, d, K)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		f = c
		g = d
		h = K
		i = 7
		goto a
	}
	ac = b8
	goto af
ag:
	switch ac {
	case 0:
		goto bZ
	default:
	case 6:
		goto b0
	}
b1:
	cd = *(*int32)(unsafe.Add(a, _consts[63]))
	v = cd
	goto ah
g:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aF)
	goto b1
bZ:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aF = cc & -9
	goto g
b0:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aF = cb | 8
	goto g
ai:
	aG = ce
	goto aj
ak:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 8) != 0 {
		goto b2
	}
	ad = v
b3:
	ci = m.G1
	if ci == 0 {
		goto b4
	}
b5:
	w = ad
	goto al
b2:
	m.StepsLeft = b - 1
	cg = Fn7939(m, 16842471, 20)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = c
		g = d
		h = v
		i = 8
		goto a
	}
	ad = cg
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[63])) = ad
	goto b5
am:
	if w&1 != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	ck = Fn7945(m, w)
	a = m.M
	b = m.StepsLeft
	aH = ck
b7:
	L = aH
	goto an
b6:
	aH = w<<8 | 14
	goto b7
ao:
	m.StepsLeft = b - 1
	cm = Fn4760(m, d, L)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		f = c
		g = d
		h = L
		i = 9
		goto a
	}
	ae = cm
	goto ap
aq:
	switch ae {
	case 0:
		goto b8
	default:
	case 6:
		goto b9
	}
ca:
	cr = *(*int32)(unsafe.Add(a, _consts[64]))
	x = cr
	goto ar
h:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aI)
	goto ca
b8:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aI = cq & -17
	goto h
b9:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aI = cp | 16
	goto h
as:
	aJ = cs
	goto at
au:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 10) != 0 {
		goto cb
	}
	af = x
cc:
	cw = m.G1
	if cw == 0 {
		goto cd
	}
ce:
	y = af
	goto av
cb:
	m.StepsLeft = b - 1
	cu = Fn7939(m, 16842446, 24)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = d
		h = x
		i = 10
		goto a
	}
	af = cu
	goto cc
cd:
	*(*int32)(unsafe.Add(a, _consts[64])) = af
	goto ce
aw:
	if y&1 != 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	cy = Fn7945(m, y)
	a = m.M
	b = m.StepsLeft
	aK = cy
cg:
	N = aK
	goto ax
cf:
	aK = y<<8 | 14
	goto cg
ay:
	m.StepsLeft = b - 1
	cA = Fn4760(m, d, N)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = c
		g = d
		h = N
		i = 11
		goto a
	}
	ag = cA
	goto az
aA:
	switch ag {
	case 0:
		goto ch
	default:
	case 6:
		goto ci
	}
cj:
	cF = *(*int32)(unsafe.Add(a, _consts[65]))
	z = cF
	goto aB
i:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aL)
	goto cj
ch:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aL = cE & -33
	goto i
ci:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aL = cD | 32
	goto i
aC:
	aM = cG
	goto aD
aE:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 12) != 0 {
		goto ck
	}
	ah = z
cl:
	cK = m.G1
	if cK == 0 {
		goto cm
	}
cn:
	A = ah
	goto aF
ck:
	m.StepsLeft = b - 1
	cI = Fn7939(m, 16851171, 21)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = d
		h = z
		i = 12
		goto a
	}
	ah = cI
	goto cl
cm:
	*(*int32)(unsafe.Add(a, _consts[65])) = ah
	goto cn
aG:
	if A&1 != 0 {
		goto co
	}
	m.StepsLeft = b - 1
	cM = Fn7945(m, A)
	a = m.M
	b = m.StepsLeft
	aN = cM
cp:
	O = aN
	goto aH
co:
	aN = A<<8 | 14
	goto cp
aI:
	m.StepsLeft = b - 1
	cO = Fn4760(m, d, O)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = c
		g = d
		h = O
		i = 13
		goto a
	}
	ai = cO
	goto aJ
aK:
	switch ai {
	case 0:
		goto cq
	default:
	case 6:
		goto cr
	}
cs:
	cT = *(*int32)(unsafe.Add(a, _consts[66]))
	B = cT
	goto aL
j:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aO)
	goto cs
cq:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aO = cS & -193
	goto j
cr:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aO = cR&-193 | 64
	goto j
aM:
	aP = cU
	goto aN
aO:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 14) != 0 {
		goto ct
	}
	aj = B
cu:
	cY = m.G1
	if cY == 0 {
		goto cv
	}
cw:
	C = aj
	goto aP
ct:
	m.StepsLeft = b - 1
	cW = Fn7939(m, 16851105, 27)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = c
		g = d
		h = B
		i = 14
		goto a
	}
	aj = cW
	goto cu
cv:
	*(*int32)(unsafe.Add(a, _consts[66])) = aj
	goto cw
aQ:
	if C&1 != 0 {
		goto cx
	}
	m.StepsLeft = b - 1
	c0 = Fn7945(m, C)
	a = m.M
	b = m.StepsLeft
	aQ = c0
cy:
	P = aQ
	goto aR
cx:
	aQ = C<<8 | 14
	goto cy
aS:
	m.StepsLeft = b - 1
	c2 = Fn4760(m, d, P)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = d
		h = P
		i = 15
		goto a
	}
	ak = c2
	goto aT
aU:
	switch ak {
	case 0:
		goto cz
	default:
	case 6:
		goto cA
	}
cB:
	c7 = *(*int32)(unsafe.Add(a, _consts[67]))
	D = c7
	goto aV
k:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aR)
	goto cB
cz:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aR = c6 & -257
	goto k
cA:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aR = c5 | 256
	goto k
aW:
	aS = c8
	goto aX
aY:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 16) != 0 {
		goto cC
	}
	al = D
cD:
	dc = m.G1
	if dc == 0 {
		goto cE
	}
cF:
	E = al
	goto aZ
cC:
	aT = 16
	m.StepsLeft = b - 1
	da = Fn7939(m, 16901351, aT)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = c
		g = d
		h = D
		i = aT
		goto a
	}
	al = da
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[67])) = al
	goto cF
a0:
	if E&1 != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	de = Fn7945(m, E)
	a = m.M
	b = m.StepsLeft
	aU = de
cH:
	Q = aU
	goto a1
cG:
	aU = E<<8 | 14
	goto cH
a2:
	m.StepsLeft = b - 1
	dg = Fn4760(m, d, Q)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = c
		g = d
		h = Q
		i = 17
		goto a
	}
	am = dg
	goto a3
a4:
	switch am {
	case 0:
		goto cI
	default:
	case 6:
		goto cJ
	}
cK:
	dl = *(*int32)(unsafe.Add(a, _consts[68]))
	F = dl
	goto a5
l:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aV)
	goto cK
cI:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aV = dk & -513
	goto l
cJ:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aV = dj | 512
	goto l
a6:
	aW = dm
	goto a7
a8:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 18) != 0 {
		goto cL
	}
	an = F
cM:
	dq = m.G1
	if dq == 0 {
		goto cN
	}
cO:
	G = an
	goto a9
cL:
	m.StepsLeft = b - 1
	do = Fn7939(m, 16850520, 11)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = c
		g = d
		h = F
		i = 18
		goto a
	}
	an = do
	goto cM
cN:
	*(*int32)(unsafe.Add(a, _consts[68])) = an
	goto cO
ba:
	if G&1 != 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	ds = Fn7945(m, G)
	a = m.M
	b = m.StepsLeft
	aX = ds
cQ:
	l = aX
	goto bb
cP:
	aX = G<<8 | 14
	goto cQ
bc:
	m.StepsLeft = b - 1
	du = Fn4760(m, d, l)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = c
		g = d
		h = l
		i = 19
		goto a
	}
	j = du
	goto bd
be:
	aY = l
	goto bf
bg:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 20) != 0 {
		goto cR
	}
	aZ = j
cS:
	ao = aZ
	goto bh
cR:
	m.StepsLeft = b - 1
	dz = Fn5901(m, j)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		f = c
		g = j
		h = l
		i = 20
		goto a
	}
	aZ = dz
	goto cS
bi:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ao
	m.StepsLeft = b
	return
bj:
	dD = *(*int32)(unsafe.Add(a, _consts[28]))
	T = dD
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16849995, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = T
		g = R
		h = S
		i = 21
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	*(*int64)(unsafe.Add(a, uint32(a0))) = 4294967297
	goto c
}
func Fn6027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ea, eb, ec, ed, ee, E, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, K, L, cp, aL, bw, cq, q, r, z, s, t, u, er int32
	var es, et, eu, ev, ew, ex, c, ey, ez, cr, aM, O, eA, cs, ct, cu int32
	var bx, eB, cv, eC, eD, eE, eF, eG, eH, eI, aN, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, cw, eR, eS, cx, eT, eU, eV, eW, eX, eY, cy, eZ, e0 int32
	var e1, e2, e3, cz, e4, cA, A, aO, e5, cB, by, W, e6, bz, aP, e7 int32
	var cC, cD, e8, cE, aQ, aR, e9, aS, fa, fb, cF, fc, bA, fd, v, an int32
	var fe, aT, ff, aU, fg, cG, fh, fi, bB, fj, B, cH, fk, aV, ac, fl int32
	var cI, cJ, cK, bC, fm, fn, fo, cL, aW, P, fp, bD, fq, cM, cN, aX int32
	var fr, cO, cP, cQ, bE, bF, fs, ft, fu, cR, ao, C, fv, cS, fw, ap int32
	var cT, fx, fy, fz, bG, fA, I, fB, fC, cU, cV, cW, bH, fD, fE, fF int32
	var fG, fH, fI, cX, fJ, fK, aY, bI, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var cY, fT, fU, cZ, fV, fW, fX, fY, fZ, f0, f1, c0, f2, f3, f4, c1 int32
	var f5, c2, c3, x, f6, c4, f7, c5, c6, c7, bJ, f8, f9, ga, gb, gc int32
	var gd, c8, ge, gf, aZ, bK, gg, gh, gi, gj, gk, gl, gm, gn, c9, gp int32
	var gq, da, gr, gs, gt, gu, gv, gw, gx, db, gy, gz, gA, dc, gB, a0 int32
	var gC, dd, de, Q, R, gD, ad, gE, gF, gG, gH, gI, aq, gJ, gK, gL int32
	var gM, gN, df, dg, dh, bL, a1, gO, gP, gQ, gR, gS, gT, gU, a2, gV int32
	var gW, di, gX, gY, ar, a3, a4, gZ, dj, g0, dk, g1, g2, bM, g3, a5 int32
	var g4, dl, a6, g5, g6, dm, g7, as, g8, dn, do, bN, bO, g9, ha, hb int32
	var dp, hc, dq, hd, bP, bQ, bR, bS, he, hf, hg, hh, hi, hj, at, hk int32
	var hl, hm, dr, hn, ae, au, a7, a8, ho, hp, hq, S, hr, hs, ht, bT int32
	var hu, a9, bU, hv, hw, hx, ds, hy, hz, hA, dt, av, bV, bW, du, dv int32
	var dw, bX, ba, bY, hB, hC, bb, bc, hD, hE, hF, dx, bZ, b0, b1, b2 int32
	var hG, hH, bd, hI, hJ, hK, F, Y, aw, T, U, hL, af, hM, hN, hO int32
	var hP, hQ, ax, hR, hS, hT, hU, hV, dy, dz, dA, b3, be, hW, hX, hY int32
	var hZ, h0, h1, h2, bf, h3, h4, dB, h5, h6, ay, bg, bh, h7, dC, h8 int32
	var dD, h9, ia, b4, ib, bi, ic, dE, bj, id, ie, dF, ig, az, ih, dG int32
	var dH, b5, b6, ii, ij, ik, dI, il, dJ, im, b7, b8, b9, ca, in, io int32
	var ip, iq, ir, is, aA, it, iu, iv, dK, iw, y, ix, iy, iz, cb, iA int32
	var iB, bk, dL, Z, cc, iC, iD, iE, bl, iF, iG, iH, aB, iI, iJ, iK int32
	var bm, iL, dM, dN, cd, ce, iM, iN, dO, iO, iP, w, iQ, J, N, aC int32
	var aD, ag, bn, aE, aF, ah, iR, dP, dQ, dR, iS, cf, iT, cg, ch, iU int32
	var iV, iW, D, iX, dS, dT, ci, bo, iY, iZ, aG, i0, cj, dU, dV, dW int32
	var i1, X, bp, V, ck, i2, i3, i4, aH, i5, i6, i7, cl, i8, dX, dY int32
	var ai, aa, bq, aj, i9, br, ja, jb, bs, jc, jd, je, jf, dZ, d0, d1 int32
	var d2, ab, ak, d3, aI, cm, d4, jg, jh, d5, ji, d6, jj, bt, cn, jk int32
	var jl, jm, aJ, jn, jo, jp, co, jq, jr, bu, al, am, js, jt, ju, jv int32
	var jw, d7, d8, bv, d9, aK, jx, d, e, f, g, h, i, j, k, l int32
	var n, o, p, jy, jz, jA, jB, jC, jD, G, jE, jF, jG int32
	H = 0
	ea = m.G1
	if ea == 2 {
		goto r
	}
	K = l0
	L = l1
	cp = H
	aL = H
	bw = H
	cq = H
	q = H
	r = H
	z = H
	s = H
	t = H
	u = H
s:
	er = m.G1
	if er == 2 {
		goto t
	}
	c = H
u:
	ey = m.G1
	if ey == 0 {
		goto v
	}
	aM = cp
	O = cq
w:
	eA = m.G1
	if eA == 0 {
		goto x
	}
	bx = aM
y:
	eB = m.G1
	cv = 0
	if base.B2i32(eB == cv)|base.B2i32(c == cv) != 0 {
		goto z
	}
	cA = L
A:
	A = cA
	aO = bx
f:
	e5 = m.G1
	if e5 == 0 {
		goto B
	}
	by = aO
	W = bw
C:
	e6 = m.G1
	if e6 == 0 {
		goto D
	}
	aQ = by
	aR = aL
E:
	e9 = m.G1
	if e9 == 0 {
		goto F
	}
	aS = A
G:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	bA = aR
I:
	fd = m.G1
	if fd == 0 {
		aK = bA
		goto c
	}
	v = aS
	an = bA
J:
	fe = m.G1
	if fe != 0 {
		goto K
	}
	aT = base.B2i32(an == 0)
L:
	ff = m.G1
	if ff == 0 {
		goto M
	}
	aU = K
N:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(c == 2) != 0 {
		goto O
	}
	bB = an
P:
	fj = m.G1
	if fj == 0 {
		aK = bB
		goto c
	}
	B = aU
	cH = bB
Q:
	fk = m.G1
	if fk == 0 {
		goto R
	}
	aV = aT
	ac = cH
S:
	fl = m.G1
	if fl == 0 {
		goto T
	}
	bC = aV
U:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(c == 3) != 0 {
		goto V
	}
	cL = ac
W:
	aW = bC
	P = cL
g:
	fp = m.G1
	if fp != 0 {
		goto X
	}
	bD = base.B2i32(W == 0)
Y:
	fq = m.G1
	if fq == 0 {
		goto Z
	}
	bE = bD
	bF = W
aa:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 4) != 0 {
		goto ab
	}
	cR = bF
ac:
	ao = bE
	C = cR
d:
	fv = m.G1
	cS = 1
	fw = m.G1
	if fw != 0 {
		goto ad
	}
	ap = base.B2i32(P&cS == 0)
ae:
	if ap != 0 {
		goto af
	}
	cT = cS
ag:
	if cT != 0 {
		goto ah
	}
	I = P
ai:
	fB = m.G1
	if fB == 0 {
		goto aj
	}
	bH = ap
ak:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	c2 = I
am:
	c3 = bH
	x = c2
an:
	f6 = m.G1
	if f6 == 0 {
		goto ao
	}
	bJ = c3
ap:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(c == 7) != 0 {
		goto aq
	}
	a0 = bJ
ar:
	gC = m.G1
	if gC == 0 {
		goto as
	}
	de = a0
at:
	Q = de
	R = x
b:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
	ae = R
av:
	au = B
	a7 = Q
	a8 = C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(c == 9) != 0 {
		goto aw
	}
	S = au
ax:
	hr = m.G1
	if hr == 0 {
		goto ay
	}
	a9 = a7
	bU = a8
az:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(c == 10) != 0 {
		goto aA
	}
	ds = a9
aB:
	hy = m.G1
	if hy == 0 {
		goto aC
	}
	dv = S
	dw = v
	bX = ds
	ba = ae
	bY = bU
aD:
	hB = m.G1
	if hB == 0 {
		goto aE
	}
	bb = dv
	bc = dw
aF:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(c == 11) != 0 {
		goto aG
	}
aH:
	hF = m.G1
	if hF == 0 {
		goto aI
	}
	dx = bb
	bZ = bc
	b0 = bX
	b1 = ba
	b2 = bY
aJ:
	hG = m.G1
	if hG == 0 {
		goto aK
	}
	bd = dx
aL:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(c == 12) != 0 {
		goto aM
	}
aN:
	hK = m.G1
	if hK == 0 {
		goto aO
	}
	F = bd
	Y = bZ
	aw = b0
	T = b1
	U = b2
k:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(c == 13) != 0 {
		goto aP
	}
	y = z
aQ:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(c == 14) != 0 {
		goto aR
	}
	cb = aw
aS:
	iA = m.G1
	iB = m.G1
	if iB != 0 {
		goto aT
	}
	bk = base.B2i32(cb != 6)
aU:
	if bk != 0 {
		goto aV
	}
	dL = 1
aW:
	if dL != 0 {
		goto aX
	}
	cd = Y
	ce = bk
aY:
	iM = m.G1
	if iM == 0 {
		goto aZ
	}
a0:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(c == 18) != 0 {
		goto a1
	}
	w = T
a2:
	iQ = m.G1
	if iQ == 0 {
		goto a3
	}
	J = ce
	N = u
a4:
	aC = F
	aD = cd
	ag = U
	bn = q
	aE = r
	aF = s
	ah = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = m.G1
	if iR == 0 {
		goto a5
	}
	cg = aC
	ch = aD
a6:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(c == 19) != 0 {
		goto a7
	}
	D = ah
a8:
	iX = m.G1
	if iX == 0 {
		goto a9
	}
	X = cg
	bp = ch
	V = ag
	ck = bn
ba:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(c == 20) != 0 {
		goto bb
	}
	aH = bp
bc:
	i5 = m.G1
	if i5 == 0 {
		goto bd
	}
	ai = aH
	aa = ck
	bq = aE
	aj = aF
be:
	i9 = m.G1
	if i9 == 0 {
		goto bf
	}
	br = bq
bg:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(c == 21) != 0 {
		goto bh
	}
bi:
	bs = br
bj:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(c == 22) != 0 {
		goto bk
	}
bl:
	je = m.G1
	if je == 0 {
		goto bm
	}
	d0 = X
	d1 = ai
	d2 = aa
bn:
	ab = d0
	ak = d1
	d3 = V
	aI = d2
	cm = bs
	d4 = aj
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = m.G1
	if jg == 0 {
		goto bp
	}
	bt = d3
	cn = d4
bq:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(c == 23) != 0 {
		goto br
	}
	aJ = bt
bs:
	jn = m.G1
	if jn == 0 {
		goto bt
	}
	bu = aJ
	al = cm
	am = cn
bu:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(c == 24) != 0 {
		goto bv
	}
bw:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(c == 25) != 0 {
		goto bx
	}
by:
	jw = m.G1
	if jw == 0 {
		goto bz
	}
	aK = w
c:
	jx = m.G1
	if jx == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 48
	ee = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	eg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+24))
	el = *(*int32)(unsafe.Add(a, uint32(E)+28))
	em = *(*int32)(unsafe.Add(a, uint32(E)+32))
	en = *(*int32)(unsafe.Add(a, uint32(E)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+44))
	eq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	K = ef
	L = eq
	cp = eg
	aL = eh
	bw = ei
	cq = ej
	q = ek
	r = el
	z = em
	s = en
	t = ep
	u = eo
	goto s
a:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = p
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = n
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 48
	m.StepsLeft = b
	return 0
t:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	c = ex
	goto u
v:
	ez = m.G0
	cr = ez - 48
	m.G0 = cr
	aM = base.B2i32(L == 0)
	O = cr
	goto w
x:
	if aM != 0 {
		A = L
		aO = aM
		goto f
	}
	cs = L & 3
	if cs != 0 {
		A = L
		aO = cs
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = base.B2i32(ct&31 != 10)
	if ct&31 != 10 {
		A = L
		aO = cu
		goto f
	}
	bx = cu
	goto y
z:
	eC = m.G1
	if eC == 2 {
		goto bB
	}
	aN = L
bC:
	eJ = m.G1
	eK = m.G1
	if eK == 2 {
		goto bD
	}
	cw = 0
bE:
	if base.B2i32(eJ == 0)|base.B2i32(cw == 0) != 0 {
		goto bF
	}
	cx = aN
bG:
	eT = m.G1
	if eT == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e4 = m.G1
	if e4 == 1 {
		d = K
		e = L
		f = bx
		g = aL
		h = bw
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 0
		goto a
	}
	cA = cz
	goto A
bB:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aN = eI
	goto bC
bI:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + cy
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aN
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + cy
	cz = 0
	goto l
bD:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cw = eQ
	goto bE
bF:
	m.StepsLeft = b - 1
	eR = Fn3267(m, aN)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bI
	}
	cx = eR
	goto bG
bH:
	cz = cx
	goto l
B:
	cB = A & 1
	by = base.B2i32(cB == 0)
	W = cB
	goto C
D:
	if by == 0 {
		goto bJ
	}
	cC = aL
bK:
	if A == 0 {
		goto m
	}
	if A&3 != 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	e8 = base.B2i32(cD&8223 == 10)
	if cD&8223 == 10 {
		dx = K
		bZ = A
		b0 = e8
		b1 = cC
		b2 = W
		goto aJ
	}
m:
	cE = K & 1
	aQ = base.B2i32(cE&A == 0)
	aR = cE
	goto E
bJ:
	bz = 1
	aP = A >> (uint(bz) % 32)
	e7 = base.B2i32(aP <= bz)
	if aP <= bz {
		dv = K
		dw = A
		bX = e7
		ba = aP
		bY = W
		goto aD
	}
	cC = aP
	goto bK
F:
	if aQ != 0 {
		v = A
		an = aR
		goto J
	}
	aS = A >> 1
	goto G
H:
	m.StepsLeft = b - 1
	fb = Fn6028(m, K, aS)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fc = m.G1
	if fc == cF {
		d = K
		e = aS
		f = aQ
		g = aR
		h = W
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = cF
		goto a
	}
	bA = fb
	goto I
K:
	aT = aQ
	goto L
M:
	if aT != 0 {
		B = K
		cH = an
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = K
	aU = O + 16
	goto N
O:
	cG = 1
	m.StepsLeft = b - 1
	fh = Fn3065(m, cG, aU)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cG {
		d = aU
		e = v
		f = aT
		g = an
		h = W
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 2
		goto a
	}
	bB = fh
	goto P
R:
	aV = base.B2i32(B == 0)
	ac = 2
	goto S
T:
	if aV != 0 {
		aW = aV
		P = ac
		goto g
	}
	cI = B & 2
	if cI != 0 {
		aW = cI
		P = ac
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	cK = base.B2i32(cJ&31 != 10)
	if cJ&31 != 10 {
		aW = cK
		P = ac
		goto g
	}
	bC = cK
	goto U
V:
	m.StepsLeft = b - 1
	fn = Fn3342(m, B)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		d = B
		e = v
		f = bC
		g = ac
		h = W
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 3
		goto a
	}
	cL = fn
	goto W
X:
	bD = aW
	goto Y
Z:
	if bD == 0 {
		goto bL
	}
	aX = 2
	fr = base.B2i32(v == 0)
	if v == 0 {
		ao = fr
		C = aX
		goto d
	}
	cO = v & 2
	if cO != 0 {
		ao = cO
		C = aX
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	cQ = base.B2i32(cP&31 != 10)
	if cP&31 != 10 {
		ao = cQ
		C = aX
		goto d
	}
	bE = cQ
	bF = aX
	goto aa
bL:
	cM = 1
	cN = base.I32_clz(v>>(uint(cM)%32)^v>>31) << (uint(cM) % 32)
	ao = cN
	C = 65 - cN
	goto d
ab:
	m.StepsLeft = b - 1
	ft = Fn3342(m, v)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		d = B
		e = v
		f = bE
		g = P
		h = bF
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 4
		goto a
	}
	cR = ft
	goto ac
ad:
	ap = ao
	goto ae
af:
	cT = fv
	goto ag
ah:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 5) != 0 {
		goto bM
	}
	bG = P
bN:
	fA = m.G1
	if fA == 0 {
		c3 = ap
		x = bG
		goto an
	}
	I = bG
	goto ai
bM:
	m.StepsLeft = b - 1
	fy = Fn5912(m, P, C, 47)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = B
		e = v
		f = ap
		g = P
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 5
		goto a
	}
	bG = fy
	goto bN
aj:
	fC = base.B2i32(I == 0)
	if I == 0 {
		Q = fC
		R = I
		goto b
	}
	cU = I & 2
	if cU != 0 {
		Q = cU
		R = I
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	cW = base.B2i32(cV&31 != 10)
	if cV&31 != 10 {
		Q = cW
		R = I
		goto b
	}
	bH = cW
	goto ak
al:
	fE = m.G1
	if fE == 2 {
		goto bO
	}
	aY = I
	bI = C
bP:
	fL = m.G1
	fM = m.G1
	if fM == 2 {
		goto bQ
	}
	cY = 0
bR:
	if base.B2i32(fL == 0)|base.B2i32(cY == 0) != 0 {
		goto bS
	}
	cZ = aY
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f5 = m.G1
	if f5 == 1 {
		d = B
		e = v
		f = bH
		g = I
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 6
		goto a
	}
	c2 = c1
	goto am
bO:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 8
	fI = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	fK = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aY = fJ
	bI = fK
	goto bP
bV:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aY
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bI
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	c1 = 0
	goto n
bQ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cY = fS
	goto bR
bS:
	m.StepsLeft = b - 1
	fT = Fn3319(m, aY, bI, 47)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bV
	}
	cZ = fT
	goto bT
bU:
	c1 = cZ
	goto n
ao:
	if x&1 != 0 {
		goto bW
	}
	f7 = base.B2i32(x == 0)
	if x == 0 {
		Q = f7
		R = x
		goto b
	}
	c5 = x & 2
	if c5 != 0 {
		Q = c5
		R = x
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	c7 = base.B2i32(c6&31 != 10)
	if c6&31 != 10 {
		Q = c7
		R = x
		goto b
	}
	bJ = c7
	goto ap
bW:
	c4 = base.B2i32(x < 100)
	if x < 100 {
		Q = c4
		R = x
		goto b
	}
	F = B
	Y = v
	aw = c4
	T = x
	U = C
	goto k
aq:
	f9 = m.G1
	if f9 == 2 {
		goto bX
	}
	aZ = x
	bK = 101
bY:
	gg = m.G1
	gh = m.G1
	if gh == 2 {
		goto bZ
	}
	c9 = 0
b0:
	if base.B2i32(gg == 0)|base.B2i32(c9 == 0) != 0 {
		goto b1
	}
	da = aZ
b2:
	gr = m.G1
	if gr == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gB = m.G1
	if gB == 1 {
		d = B
		e = v
		f = bJ
		g = x
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 7
		goto a
	}
	a0 = dc
	goto ar
bX:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(c8)))
	gf = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aZ = ge
	bK = gf
	goto bY
b4:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aZ
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = bK
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 8
	dc = 0
	goto o
bZ:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	c9 = gn
	goto b0
b1:
	m.StepsLeft = b - 1
	gp = Fn3306(m, aZ, bK, 2)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto b4
	}
	da = gp
	goto b2
b3:
	dc = da
	goto o
as:
	dd = base.B2i32(a0 == 0)
	if a0 == 0 {
		F = B
		Y = v
		aw = dd
		T = x
		U = C
		goto k
	}
	de = dd
	goto at
au:
	ad = 0
	gE = m.G1
	if gE == 2 {
		goto b5
	}
	df = ad
	dg = ad
	dh = ad
	bL = ad
	a1 = ad
b6:
	gO = m.G1
	if gO == 2 {
		goto b7
	}
	a2 = ad
b8:
	gV = m.G1
	if gV == 0 {
		goto b9
	}
	ar = df
	a3 = dg
	a4 = dh
ca:
	gZ = m.G1
	if a3 != 0 {
		goto cb
	}
	dj = 1
cc:
	if dj != 0 {
		goto cd
	}
	a5 = ar
ce:
	g4 = m.G1
	if g4 == 0 {
		goto cf
	}
	a6 = a3
cg:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(a2 == 1) != 0 {
		goto ch
	}
	as = a5
ci:
	g8 = m.G1
	if g8 == 0 {
		goto cj
	}
	bN = a6
	bO = a1
ck:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(a2 == 2) != 0 {
		goto cl
	}
	dp = bL
cm:
	hc = m.G1
	if hc == 0 {
		goto cn
	}
co:
	dq = as
cp:
	hd = m.G1
	if hd == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hn = m.G1
	if hn == 1 {
		d = B
		e = v
		f = Q
		g = R
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 8
		goto a
	}
	ae = dr
	goto av
b5:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 20
	gI = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	gK = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	df = gJ
	dg = gK
	dh = gL
	bL = gN
	a1 = gM
	goto b6
h:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bS
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bP
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bL
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 20
	dr = 0
	goto p
b7:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	a2 = gU
	goto b8
b9:
	gW = m.G0
	di = gW - 16
	m.G0 = di
	gX = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	gY = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	ar = gX
	a3 = base.B2i32(gY == 0)
	a4 = di
	goto ca
cb:
	dj = gZ
	goto cc
cd:
	g0 = m.G1
	dk = 0
	if base.B2i32(g0 == dk)|base.B2i32(a2 == dk) != 0 {
		goto cr
	}
	bM = ar
cs:
	g3 = m.G1
	if g3 == 0 {
		dq = bM
		goto cp
	}
	a5 = bM
	goto ce
cr:
	m.StepsLeft = b - 1
	g1 = Fn4463(m, ar, 8199, 24)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		bP = ar
		bQ = a3
		bR = a1
		bS = 0
		goto h
	}
	bM = g1
	goto cs
cf:
	dl = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dl
	a6 = dl
	goto cg
ch:
	m.StepsLeft = b - 1
	g6 = Fn4462(m, a6, a5, 7, 24)
	a = m.M
	b = m.StepsLeft
	dm = 1
	g7 = m.G1
	if g7 == dm {
		bP = a5
		bQ = a6
		bR = a1
		bS = dm
		goto h
	}
	as = g6
	goto ci
cj:
	dn = as + 20
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = as + 12
	*(*int64)(unsafe.Add(a, uint32(do))) = 0
	bN = dn
	bO = do
	goto ck
cl:
	m.StepsLeft = b - 1
	ha = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		bP = as
		bQ = bN
		bR = bO
		bS = 2
		goto h
	}
	dp = ha
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = dp
	goto co
cq:
	m.G0 = a4 + 16
	dr = dq
	goto p
aw:
	m.StepsLeft = b - 1
	hp = Fn5948(m, au, v)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		d = au
		e = v
		f = a7
		g = ae
		h = a8
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 9
		goto a
	}
	S = hp
	goto ax
ay:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if hs&32 != 0 {
		goto ct
	}
	ht = *(*int32)(unsafe.Add(a, uint32(S+20)))
	bT = ht
cu:
	hu = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	a9 = hu
	bU = bT
	goto az
ct:
	bT = S + 12
	goto cu
aA:
	m.StepsLeft = b - 1
	hw = Fn3077(m, ae, a9)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		d = S
		e = v
		f = a9
		g = ae
		h = bU
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 10
		goto a
	}
	ds = hw
	goto aB
aC:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if hz&32 != 0 {
		goto cv
	}
	hA = *(*int32)(unsafe.Add(a, uint32(S+20)))
	dt = hA
cw:
	av = *(*int32)(unsafe.Add(a, uint32(dt)))
	bV = 1
	bW = av & bV
	du = base.B2i32(bV < av)
	if bV < av {
		au = av
		a7 = du
		a8 = bW
		goto j
	}
	if bW != 0 {
		aK = ae
		goto c
	}
	au = av
	a7 = du
	a8 = bW
	goto j
cv:
	dt = S + 12
	goto cw
aE:
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = ba
	hC = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = hC
	bc = O + 32
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3993(m, bb, 16894088, bc)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		d = bb
		e = bc
		f = bX
		g = ba
		h = bY
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	hH = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = hH
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3993(m, bd, 16782511, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		d = bd
		e = bZ
		f = b0
		g = b1
		h = b2
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	af = 0
	hM = m.G1
	if hM == 2 {
		goto cx
	}
	dy = af
	dz = af
	dA = af
	b3 = af
	be = af
cy:
	hW = m.G1
	if hW == 2 {
		goto cz
	}
	bf = af
cA:
	h3 = m.G1
	if h3 == 0 {
		goto cB
	}
	ay = dy
	bg = dz
	bh = dA
cC:
	h7 = m.G1
	if bg != 0 {
		goto cD
	}
	dC = 1
cE:
	if dC != 0 {
		goto cF
	}
	bi = ay
cG:
	ic = m.G1
	if ic == 0 {
		goto cH
	}
	bj = bg
cI:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bf == 1) != 0 {
		goto cJ
	}
	az = bi
cK:
	ih = m.G1
	if ih == 0 {
		goto cL
	}
	b5 = bj
	b6 = be
cM:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(bf == 2) != 0 {
		goto cN
	}
	dI = b3
cO:
	il = m.G1
	if il == 0 {
		goto cP
	}
cQ:
	dJ = az
cR:
	im = m.G1
	if im == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iw = m.G1
	if iw == 1 {
		d = F
		e = Y
		f = aw
		g = T
		h = U
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 13
		goto a
	}
	y = dK
	goto aQ
cx:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 20
	hQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(ax)))
	hS = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	dy = hR
	dz = hS
	dA = hT
	b3 = hV
	be = hU
	goto cy
i:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = ca
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = b3
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 20
	dK = 0
	goto q
cz:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	bf = h2
	goto cA
cB:
	h4 = m.G0
	dB = h4 - 16
	m.G0 = dB
	h5 = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	h6 = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	ay = h5
	bg = base.B2i32(h6 == 0)
	bh = dB
	goto cC
cD:
	dC = h7
	goto cE
cF:
	h8 = m.G1
	dD = 0
	if base.B2i32(h8 == dD)|base.B2i32(bf == dD) != 0 {
		goto cT
	}
	b4 = ay
cU:
	ib = m.G1
	if ib == 0 {
		dJ = b4
		goto cR
	}
	bi = b4
	goto cG
cT:
	m.StepsLeft = b - 1
	h9 = Fn4463(m, ay, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		b7 = ay
		b8 = bg
		b9 = be
		ca = 0
		goto i
	}
	b4 = h9
	goto cU
cH:
	dE = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dE
	bj = dE
	goto cI
cJ:
	m.StepsLeft = b - 1
	ie = Fn4462(m, bj, bi, 7, 24)
	a = m.M
	b = m.StepsLeft
	dF = 1
	ig = m.G1
	if ig == dF {
		b7 = bi
		b8 = bj
		b9 = be
		ca = dF
		goto i
	}
	az = ie
	goto cK
cL:
	dG = az + 20
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = az + 12
	*(*int64)(unsafe.Add(a, uint32(dH))) = 0
	b5 = dG
	b6 = dH
	goto cM
cN:
	m.StepsLeft = b - 1
	ij = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		b7 = az
		b8 = b5
		b9 = b6
		ca = 2
		goto i
	}
	dI = ij
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = dI
	goto cQ
cS:
	m.G0 = bh + 16
	dK = dJ
	goto q
aR:
	m.StepsLeft = b - 1
	iy = Fn6001(m, Y, F)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		d = F
		e = Y
		f = aw
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 14
		goto a
	}
	cb = iy
	goto aS
aT:
	bk = cb
	goto aU
aV:
	dL = iA
	goto aW
aX:
	Z = Y
	cc = bk
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(c == 15) != 0 {
		goto cW
	}
	bl = cc
cX:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(c == 16) != 0 {
		goto cY
	}
	aB = Z
cZ:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(c == 17) != 0 {
		goto c0
	}
	bm = bl
c1:
	iL = m.G1
	if iL == 0 {
		goto c2
	}
	dN = bm
c3:
	cd = aB
	ce = dN
	goto aY
cW:
	m.StepsLeft = b - 1
	iD = Fn3077(m, y, Z)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		d = F
		e = Z
		f = cc
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 15
		goto a
	}
	bl = iD
	goto cX
cY:
	m.StepsLeft = b - 1
	iG = Fn5913(m, Z, Z)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		d = F
		e = Z
		f = bl
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 16
		goto a
	}
	aB = iG
	goto cZ
c0:
	m.StepsLeft = b - 1
	iJ = Fn6001(m, aB, F)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		d = F
		e = aB
		f = bl
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 17
		goto a
	}
	bm = iJ
	goto c1
c2:
	dM = base.B2i32(bm == 6)
	if bm == 6 {
		Z = aB
		cc = dM
		goto cV
	}
	dN = dM
	goto c3
aZ:
	*(*int32)(unsafe.Add(a, uint32(O))) = F
	goto a0
a1:
	dO = 1
	m.StepsLeft = b - 1
	iO = Fn3065(m, dO, O)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == dO {
		d = F
		e = cd
		f = ce
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 18
		goto a
	}
	w = iO
	goto a2
a3:
	J = w + 12
	N = w + 20
	goto a4
a5:
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	dQ = 0
	dR = base.B2i32(dP&8192 == dQ)
	if dR == dQ {
		goto c4
	}
	iS = *(*int32)(unsafe.Add(a, uint32(y+12)))
	cf = iS
c5:
	iT = base.B2i32(cf == 0)
	if cf == 0 {
		aK = w
		goto c
	}
	cg = iT
	ch = dR
	goto a6
c4:
	cf = int32(uint32(dP)>>15) & 127
	goto c5
a7:
	m.StepsLeft = b - 1
	iV = Fn3080(m, y)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		d = cg
		e = ch
		f = J
		g = w
		h = ag
		i = bn
		j = aE
		k = y
		l = aF
		n = ah
		o = N
		p = 19
		goto a
	}
	D = iV
	goto a8
a9:
	dS = *(*int32)(unsafe.Add(a, uint32(w)))
	dT = dS & 8192
	if dT == 0 {
		goto c6
	}
	aG = int32(uint32(dS)>>15) & 127
	i0 = base.B2i32(aG == 0)
	if aG == 0 {
		aC = i0
		aD = dT
		ag = aG
		ah = D
		goto e
	}
	cj = aG - 1
	dU = aG
	dV = J
c7:
	dW = cj << 2
	i1 = *(*int32)(unsafe.Add(a, uint32(dV+dW)))
	X = cj
	bp = i1
	V = dU
	ck = dW
	goto ba
c6:
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	bo = ci - 1
	iY = base.B2i32(bo < 0)
	if bo < 0 {
		aC = bo
		aD = iY
		ag = ci
		ah = D
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(N)))
	cj = bo
	dU = ci
	dV = iZ
	goto c7
bb:
	m.StepsLeft = b - 1
	i3 = Fn5948(m, bp, D)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		d = X
		e = bp
		f = J
		g = w
		h = V
		i = ck
		j = aE
		k = y
		l = aF
		n = D
		o = N
		p = 20
		goto a
	}
	aH = i3
	goto bc
bd:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if i6&32 != 0 {
		goto c8
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aH+20)))
	cl = i7
c9:
	i8 = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(cl)))
	dY = 1
	ai = dX
	aa = X << (uint(dY) % 32)
	bq = base.B2i32(dX == dY)
	aj = i8
	goto be
c8:
	cl = aH + 12
	goto c9
bf:
	if bq != 0 {
		bs = bq
		goto bj
	}
	br = aa | 1
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn3075(m, w, br, ai)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		d = X
		e = ai
		f = J
		g = w
		h = V
		i = aa
		j = br
		k = y
		l = aj
		n = D
		o = N
		p = 21
		goto a
	}
	goto bi
bk:
	m.StepsLeft = b - 1
	Fn3075(m, w, aa, aj)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		d = X
		e = ai
		f = J
		g = w
		h = V
		i = aa
		j = bs
		k = y
		l = aj
		n = D
		o = N
		p = 22
		goto a
	}
	goto bl
bm:
	jf = base.B2i32(X == 0)
	if X == 0 {
		aC = jf
		aD = ai
		ag = V
		bn = aa
		aE = bs
		aF = aj
		ah = D
		goto e
	}
	dZ = 1
	d0 = V<<(uint(dZ)%32) - 4
	d1 = V<<2 - 8
	d2 = V - dZ
	goto bn
bp:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	d5 = jh & 32
	if d5 != 0 {
		goto da
	}
	ji = *(*int32)(unsafe.Add(a, uint32(N)))
	d6 = ji
db:
	jj = *(*int32)(unsafe.Add(a, uint32(d6+ak)))
	bt = jj
	cn = d5
	goto bq
da:
	d6 = J
	goto db
br:
	m.StepsLeft = b - 1
	jl = Fn5948(m, bt, D)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		d = ab
		e = ak
		f = J
		g = w
		h = bt
		i = aI
		j = cm
		k = y
		l = cn
		n = D
		o = N
		p = 23
		goto a
	}
	aJ = jl
	goto bs
bt:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if jo&32 != 0 {
		goto dc
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	co = jp
dd:
	jq = *(*int32)(unsafe.Add(a, uint32(co+4)))
	jr = *(*int32)(unsafe.Add(a, uint32(co)))
	bu = jr
	al = ab + 1
	am = jq
	goto bu
dc:
	co = aJ + 12
	goto dd
bv:
	m.StepsLeft = b - 1
	Fn3075(m, w, al, bu)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		d = ab
		e = ak
		f = J
		g = w
		h = bu
		i = aI
		j = al
		k = y
		l = am
		n = D
		o = N
		p = 24
		goto a
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn3075(m, w, ab, am)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		d = ab
		e = ak
		f = J
		g = w
		h = bu
		i = aI
		j = al
		k = y
		l = am
		n = D
		o = N
		p = 25
		goto a
	}
	goto by
bz:
	d7 = ak - 4
	d8 = ab - 2
	bv = aI - 1
	d9 = base.B2i32(bv <= 0)
	if bv <= 0 {
		aC = d8
		aD = d7
		ag = d9
		bn = bv
		aE = al
		aF = am
		ah = D
		goto e
	}
	ab = d8
	ak = d7
	d3 = d9
	aI = bv
	cm = al
	d4 = am
	goto bo
bA:
	m.G0 = O + 48
	m.StepsLeft = b
	return aK
}
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cP, eZ, e0, e1, e2, e3, o, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, a8, bN, bO, bP, cQ, bQ, bR, bS, bT, bU, bV, bW int32
	var fg, fh, fi, fj, fk, fl, fm, J, fn, a9, fo, bX, bY, cR, cS, cT int32
	var cU, cV, cW, aF, e, f, N, cX, h, p, F, i, q, G, fp, fq int32
	var cY, fr, at, j, fs, cZ, aG, O, ft, fu, ba, fv, c0, c1, fw, fx int32
	var fy, fz, fA, bZ, fB, fC, fD, aH, b0, c2, fE, fF, fG, fH, fI, fJ int32
	var fK, c3, fL, aI, fM, c4, c5, fN, fO, bb, fP, c6, fQ, fR, bc, fS int32
	var fT, fU, fV, fW, fX, b1, fY, fZ, f0, b2, f1, c7, f2, c8, aJ, P int32
	var f3, f4, f5, aK, f6, f7, c9, f8, b3, f9, da, Q, db, au, av, ga int32
	var dc, aL, R, gb, gc, bd, gd, dd, ge, gf, gg, gh, gi, b4, gj, gk int32
	var gl, aM, b5, de, gm, gn, gp, gq, gr, gs, gt, df, gu, aN, gv, dg int32
	var dh, gw, gx, be, gy, di, gz, gA, bf, gB, gC, gD, gE, gF, gG, b6 int32
	var gH, gI, gJ, b7, gK, dj, gL, dk, aO, S, gM, gN, gO, aP, gP, dl int32
	var gQ, gR, gS, gT, gU, dm, gV, gW, aw, ax, gX, gY, gZ, g0, g1, g2 int32
	var g3, dn, g4, g5, do, g6, dp, g7, g8, dq, aQ, g9, dr, ha, hb, ds int32
	var bg, b8, dt, du, hc, bh, hd, he, hf, hg, hh, hi, dv, hj, hk, hl int32
	var dw, hm, b9, hn, dx, T, dy, aR, aS, aT, aU, ho, dz, aV, ay, hp int32
	var hq, bi, hr, dA, hs, ht, hu, hv, hw, ca, hx, hy, hz, aW, cb, dB int32
	var hA, hB, hC, hD, hE, hF, hG, dC, hH, aX, hI, dD, dE, hJ, hK, bj int32
	var hL, dF, hM, hN, bk, hO, hP, hQ, hR, hS, hT, cc, hU, hV, hW, cd int32
	var hX, dG, hY, dH, bl, az, hZ, h0, h1, bm, h2, h3, h4, h5, h6, h7 int32
	var dI, h8, h9, bn, ce, ia, ib, ic, id, ie, ig, ih, ii, dJ, dK, ij int32
	var ik, il, im, in, cf, io, ip, iq, aA, cg, dL, ir, is, it, iu, iv int32
	var iw, ix, dM, iy, iz, bo, bp, ch, iA, dN, dO, iB, iC, ci, iD, iE int32
	var iF, dP, iG, dQ, iH, iI, iJ, iK, iL, iM, cj, iN, iO, iP, dR, iQ int32
	var dS, iR, iS, iT, iU, iV, iW, iX, dT, iY, iZ, i0, dU, i1, dV, ck int32
	var bq, br, bs, bt, bu, bv, bw, bx, i2, cl, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, cm, d4, d5, d6, d7, d8, d9, ea, eb, i3, U, K, H, V int32
	var L, W, X, Y, Z, aa, ab, i4, i5, by, i6, ec, i7, i8, i9, ja int32
	var jb, k, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, ed int32
	var c, ee, ef, d, eg, ac, ad, r, eh, cn, aY, aZ, jp, jq, jr, js int32
	var jt, ju, jv, v, jw, jx, co, cp, ei, ej, a0, jy, cq, aB, s, a1 int32
	var w, cr, jz, ek, el, jA, jB, t, jC, em, jD, en, jE, jF, jG, eo int32
	var a2, bz, ep, bA, cs, jH, jI, jJ, l, jK, bB, jL, ct, jM, bC, cu int32
	var jN, cv, eq, jO, jP, jQ, jR, jS, bD, jT, jU, jV, jW, aC, bE, er int32
	var es, jX, jY, jZ, j0, j1, j2, j3, cw, j4, j5, bF, j6, bG, bH, j7 int32
	var et, j8, j9, ae, ka, kb, kc, kd, cx, cy, ke, kf, eu, kg, ev, cz int32
	var kh, ew, ex, ey, ez, ki, kj, kk, kl, km, kn, bI, ko, kp, kq, eA int32
	var kr, a3, ks, a4, kt, eB, I, ku, kv, kw, a5, kx, a6, ky, kz, kA int32
	var cA, aD, af, kB, kC, eC, eD, cB, cC, eE, eF, eG, a7, eH, bJ, kD int32
	var eI, kE, kF, kG, kH, eJ, cD, bK, cE, cF, kI, cG, cH, cI, cJ, kJ int32
	var kK, kL, eK, eL, eM, eN, kM, cK, kN, eO, eP, eQ, kO, cL, kP, kQ int32
	var kR, kS, kT, eR, kU, kV, ag, aE, kW, kX, kY, kZ, k0, k1, k2, bL int32
	var k3, k4, eS, k5, bM, k6, eT, k7, k8, cM, k9, eU, la, lb, eV, lc int32
	var ld, le, lf, lg, lh, li, lj, cN, cO, lk, ll, lm, ln, lo, lp, eW int32
	var lq, lr, ls, lt, lu, x, y, z, A, B, C, D, E, lv, lw, lx int32
	var ly, lz, lA, n, lB, lC, lD, eX, lE, eY, lF, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, lG, lH, lI, lJ, lK, lL, u, lM, lN int32
	var lO int32
	g = 0
	cP = 2
	eZ = m.G1
	if eZ == cP {
		goto z
	}
	a8 = l0
	bN = l1
	bO = l2
	bP = g
	cQ = g
	bQ = g
	bR = g
	bS = g
	bT = g
	bU = g
	bV = g
	bW = cP
A:
	fg = m.G1
	if fg == 2 {
		goto B
	}
	J = g
C:
	fn = m.G1
	if fn != 0 {
		goto D
	}
	a9 = base.B2i32(a8 <= 0)
E:
	fo = m.G1
	if fo == 0 {
		goto F
	}
	cR = bQ
	cS = bR
	cT = bS
	cU = bT
	cV = bU
	cW = bV
G:
	aF = a8
	e = bN
	f = bO
	N = bP
	cX = a9
	h = cR
	p = cS
	F = cT
	i = cU
	q = cV
	G = cW
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = m.G1
	if fp == 0 {
		goto I
	}
	at = aF
	j = cX
J:
	fs = m.G1
	if fs == 0 {
		goto K
	}
	aG = at
	O = N
L:
	ft = m.G1
	if ft == 0 {
		goto M
	}
	ba = F
N:
	fv = m.G1
	c0 = 0
	if base.B2i32(fv == c0)|base.B2i32(J == c0) != 0 {
		goto O
	}
	c7 = G
P:
	f2 = m.G1
	if f2 != 0 {
		goto Q
	}
	c8 = aG
R:
	aJ = c8
	P = c7
S:
	f3 = m.G1
	if f3 == 0 {
		goto T
	}
	aK = aG
U:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(J == 1) != 0 {
		goto V
	}
	b3 = f
W:
	f9 = m.G1
	if f9 == 0 {
		ck = aK
		bq = b3
		br = O
		bs = h
		bt = p
		bu = aJ
		bv = i
		bw = q
		bx = P
		goto o
	}
	da = aK
	Q = b3
	db = O
	au = aJ
	av = P
X:
	ga = m.G1
	if ga == 0 {
		goto Y
	}
	aL = da
	R = db
Z:
	gb = m.G1
	if gb == 0 {
		goto aa
	}
	bd = p
ab:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(J == 2) != 0 {
		goto ac
	}
	dj = q
ad:
	gL = m.G1
	if gL != 0 {
		goto ae
	}
	dk = aL
af:
	aO = dk
	S = dj
ag:
	gM = m.G1
	if gM == 0 {
		goto ah
	}
	aP = aL
ai:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(J == 3) != 0 {
		goto aj
	}
	b9 = Q
ak:
	hn = m.G1
	if hn == 0 {
		ck = aP
		bq = b9
		br = R
		bs = h
		bt = aO
		bu = au
		bv = i
		bw = S
		bx = av
		goto o
	}
	dx = aP
	T = b9
	dy = R
	aR = aO
	aS = au
	aT = S
	aU = av
al:
	ho = m.G1
	if ho == 0 {
		goto am
	}
	aV = dx
	ay = dy
an:
	hp = m.G1
	if hp == 0 {
		goto ao
	}
	bi = h
ap:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(J == 4) != 0 {
		goto aq
	}
	dG = i
ar:
	hY = m.G1
	if hY != 0 {
		goto as
	}
	dH = aV
at:
	bl = dH
	az = dG
au:
	hZ = m.G1
	if hZ == 0 {
		goto av
	}
	bm = aV
aw:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(J == 5) != 0 {
		goto ax
	}
	dV = T
ay:
	ck = bm
	bq = dV
	br = ay
	bs = bl
	bt = aR
	bu = aS
	bv = az
	bw = aT
	bx = aU
o:
	i2 = m.G1
	if i2 == 0 {
		goto az
	}
	dZ = ck
	d0 = e
	d1 = j
aA:
	d2 = dZ
	d3 = d0
	cm = bq
	d4 = br
	d5 = d1
	d6 = bs
	d7 = bt
	d8 = bu
	d9 = bv
	ea = bw
	eb = bx
aB:
	i3 = m.G1
	if i3 == 0 {
		goto aC
	}
	U = d2
	K = d3
	H = cm
	V = d4
	L = d5
	W = d6
	X = d7
	Y = d8
	Z = d9
	aa = ea
	ab = eb
c:
	i4 = m.G1
	if i4 == 0 {
		goto aD
	}
	by = U
aE:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(J == 6) != 0 {
		goto aF
	}
	eY = by
aG:
	lF = m.G1
	if lF == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 48
	e3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(o)))
	e5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fa = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fb = *(*int32)(unsafe.Add(a, uint32(o)+32))
	fc = *(*int32)(unsafe.Add(a, uint32(o)+36))
	fd = *(*int32)(unsafe.Add(a, uint32(o)+40))
	fe = *(*int32)(unsafe.Add(a, uint32(o)+44))
	ff = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = e4
	bN = ff
	bO = e5
	bP = e7
	cQ = e8
	bQ = e9
	bR = fa
	bS = fb
	bT = fc
	bU = fd
	bV = fe
	bW = e6
	goto A
b:
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = as
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 4
	lL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = ar
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 48
	m.StepsLeft = b
	return 0
B:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	J = fm
	goto C
D:
	a9 = cQ
	goto E
F:
	if a9 != 0 {
		d2 = a8
		d3 = bN
		cm = bO
		d4 = bP
		d5 = a9
		d6 = bQ
		d7 = bR
		d8 = bS
		d9 = bT
		ea = bU
		eb = bV
		goto aB
	}
	bX = 2
	bY = 0
	cR = bX
	cS = bX
	cT = bX
	cU = bY
	cV = bY
	cW = bY
	goto G
I:
	if f == 2 {
		goto aI
	}
	fq = base.B2i32(f == 0)
	if f == 0 {
		U = fq
		K = e
		H = f
		V = N
		L = aF
		W = h
		X = p
		Y = F
		Z = i
		aa = q
		ab = G
		goto c
	}
	cY = f & 3
	if cY != 0 {
		U = cY
		K = e
		H = f
		V = N
		L = aF
		W = h
		X = p
		Y = F
		Z = i
		aa = q
		ab = G
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f)))
	at = fr&31 - 7
	j = aF
	goto J
aI:
	m.StepsLeft = b
	return bW
K:
	switch at {
	case 0:
		da = at
		Q = f
		db = N
		au = F
		av = G
		goto X
	case 1:
	case 2:
		dx = at
		T = f
		dy = N
		aR = p
		aS = F
		aT = q
		aU = G
		goto al
	default:
		U = at
		K = e
		H = f
		V = N
		L = j
		W = h
		X = p
		Y = F
		Z = i
		aa = q
		ab = G
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aG = cZ
	O = base.B2i32(F == cZ)
	goto L
M:
	if O != 0 {
		aJ = F
		P = G
		goto S
	}
	fu = *(*int32)(unsafe.Add(a, _consts[69]))
	ba = fu
	goto N
O:
	c1 = 0
	fw = m.G1
	if fw == 2 {
		goto aJ
	}
	aH = aG
	b0 = ba
	c2 = c1
aK:
	fE = m.G1
	if fE == 2 {
		goto aL
	}
	c3 = c1
aM:
	fL = m.G1
	if fL == 0 {
		goto aN
	}
	aI = c2
aO:
	fM = m.G1
	c4 = 0
	if base.B2i32(fM == c4)|base.B2i32(c3 == c4) != 0 {
		goto aP
	}
	bb = aH
aQ:
	fP = m.G1
	if fP == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f1 = m.G1
	if f1 == 1 {
		ah = aG
		ai = e
		aj = f
		ak = O
		al = j
		am = h
		an = p
		ao = ba
		ap = i
		aq = q
		ar = G
		as = 0
		goto b
	}
	c7 = b2
	goto P
aJ:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fC = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	aH = fB
	b0 = fC
	c2 = fD
	goto aK
aS:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = c5
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aH
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = aI
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	b2 = 0
	goto g
aL:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	c3 = fK
	goto aM
aN:
	if aH != 0 {
		aI = 0
		goto aO
	}
	b2 = 1
	goto g
aP:
	c5 = 0
	m.StepsLeft = b - 1
	fN = Fn8618(m, aH, b0, c5)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto aS
	}
	bb = fN
	goto aQ
aR:
	if bb == 0 {
		bc = aI
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if c6 == 0 {
		bc = aI
		goto h
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if fQ&15 == 7 {
		bc = aI
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = int32(uint32(fR)>>20) & 1
h:
	b2 = bc
	goto g
Q:
	c8 = ba
	goto R
T:
	f4 = base.B2i32(P == 0)
	if P == 0 {
		U = f4
		K = e
		H = f
		V = O
		L = j
		W = h
		X = p
		Y = aJ
		Z = i
		aa = q
		ab = P
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = f5
	goto U
V:
	m.StepsLeft = b - 1
	f7 = Fn4760(m, f, aK)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	f8 = m.G1
	if f8 == c9 {
		ah = aK
		ai = e
		aj = f
		ak = O
		al = j
		am = h
		an = p
		ao = aJ
		ap = i
		aq = q
		ar = P
		as = c9
		goto b
	}
	b3 = f7
	goto W
Y:
	dc = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aL = dc
	R = base.B2i32(p == dc)
	goto Z
aa:
	if R != 0 {
		aO = p
		S = q
		goto ag
	}
	gc = *(*int32)(unsafe.Add(a, _consts[69]))
	bd = gc
	goto ab
ac:
	dd = 0
	ge = m.G1
	if ge == 2 {
		goto aT
	}
	aM = aL
	b5 = bd
	de = dd
aU:
	gm = m.G1
	if gm == 2 {
		goto aV
	}
	df = dd
aW:
	gu = m.G1
	if gu == 0 {
		goto aX
	}
	aN = de
aY:
	gv = m.G1
	dg = 0
	if base.B2i32(gv == dg)|base.B2i32(df == dg) != 0 {
		goto aZ
	}
	be = aM
a0:
	gy = m.G1
	if gy == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gK = m.G1
	if gK == 1 {
		ah = aL
		ai = e
		aj = Q
		ak = R
		al = j
		am = h
		an = bd
		ao = au
		ap = i
		aq = q
		ar = av
		as = 2
		goto b
	}
	dj = b7
	goto ad
aT:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 12
	gi = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(b4)))
	gk = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	aM = gj
	b5 = gk
	de = gl
	goto aU
a2:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = dh
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aM
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = aN
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 12
	b7 = 0
	goto i
aV:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	df = gt
	goto aW
aX:
	if aM != 0 {
		aN = 0
		goto aY
	}
	b7 = 1
	goto i
aZ:
	dh = 0
	m.StepsLeft = b - 1
	gw = Fn8618(m, aM, b5, dh)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto a2
	}
	be = gw
	goto a0
a1:
	if be == 0 {
		bf = aN
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if di == 0 {
		bf = aN
		goto j
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if gz&15 == 7 {
		bf = aN
		goto j
	}
	gA = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = int32(uint32(gA)>>20) & 1
j:
	b7 = bf
	goto i
ae:
	dk = bd
	goto af
ah:
	gN = base.B2i32(S == 0)
	if S == 0 {
		U = gN
		K = e
		H = Q
		V = R
		L = j
		W = h
		X = aO
		Y = au
		Z = i
		aa = S
		ab = av
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = gO
	goto ai
aj:
	dl = 0
	gQ = m.G1
	if gQ == 2 {
		goto a3
	}
	aw = Q
	ax = aP
a4:
	gX = m.G1
	if gX == 2 {
		goto a5
	}
	dn = dl
a6:
	g4 = m.G1
	g5 = m.G1
	if g5 != 0 {
		goto a7
	}
	do = base.B2i32(ax&1 == 0)
a8:
	if g4|do != 0 {
		goto a9
	}
	aQ = ax >> 1
ba:
	g9 = m.G1
	if g9 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hm = m.G1
	if hm == 1 {
		ah = aP
		ai = e
		aj = Q
		ak = R
		al = j
		am = h
		an = aO
		ao = au
		ap = i
		aq = S
		ar = av
		as = 3
		goto b
	}
	b9 = dw
	goto ak
a3:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 8
	gU = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(dm)))
	gW = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	aw = gV
	ax = gW
	goto a4
bc:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aw
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = ax
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 8
	dw = 0
	goto p
a5:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	dn = g3
	goto a6
a7:
	do = dl
	goto a8
a9:
	g6 = m.G1
	dp = 0
	if base.B2i32(g6 == dp)|base.B2i32(dn == dp) != 0 {
		goto bd
	}
	dq = ax
be:
	aQ = dq
	goto ba
bd:
	m.StepsLeft = b - 1
	g7 = Fn5901(m, ax)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bc
	}
	dq = g7
	goto be
bb:
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dr&8192 != 0 {
		goto bf
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	hb = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	ds = ha
	bg = hb
bg:
	b8 = 2
	if bg == 0 {
		bh = b8
		goto k
	}
	if aQ < 0 {
		goto bh
	}
	if bg <= aQ {
		bh = b8
		goto k
	}
	du = aQ
bi:
	hc = *(*int32)(unsafe.Add(a, uint32(ds+du<<2)))
	bh = hc
k:
	dw = bh
	goto p
bf:
	ds = aw + 12
	bg = int32(uint32(dr)>>15) & 127
	goto bg
bh:
	dt = bg + aQ
	if 0 <= dt {
		du = dt
		goto bi
	}
	bh = b8
	goto k
am:
	dz = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aV = dz
	ay = base.B2i32(h == dz)
	goto an
ao:
	if ay != 0 {
		bl = h
		az = i
		goto au
	}
	hq = *(*int32)(unsafe.Add(a, _consts[69]))
	bi = hq
	goto ap
aq:
	dA = 0
	hs = m.G1
	if hs == 2 {
		goto bj
	}
	aW = aV
	cb = bi
	dB = dA
bk:
	hA = m.G1
	if hA == 2 {
		goto bl
	}
	dC = dA
bm:
	hH = m.G1
	if hH == 0 {
		goto bn
	}
	aX = dB
bo:
	hI = m.G1
	dD = 0
	if base.B2i32(hI == dD)|base.B2i32(dC == dD) != 0 {
		goto bp
	}
	bj = aW
bq:
	hL = m.G1
	if hL == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hX = m.G1
	if hX == 1 {
		ah = aV
		ai = e
		aj = T
		ak = ay
		al = j
		am = bi
		an = aR
		ao = aS
		ap = i
		aq = aT
		ar = aU
		as = 4
		goto b
	}
	dG = cd
	goto ar
bj:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 12
	hw = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(ca)))
	hy = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aW = hx
	cb = hy
	dB = hz
	goto bk
bs:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = dE
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aW
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = aX
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 12
	cd = 0
	goto l
bl:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	dC = hG
	goto bm
bn:
	if aW != 0 {
		aX = 0
		goto bo
	}
	cd = 1
	goto l
bp:
	dE = 0
	m.StepsLeft = b - 1
	hJ = Fn8618(m, aW, cb, dE)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto bs
	}
	bj = hJ
	goto bq
br:
	if bj == 0 {
		bk = aX
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if dF == 0 {
		bk = aX
		goto m
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if hM&15 == 7 {
		bk = aX
		goto m
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = int32(uint32(hN)>>20) & 1
m:
	cd = bk
	goto l
as:
	dH = bi
	goto at
av:
	h0 = base.B2i32(az == 0)
	if az == 0 {
		U = h0
		K = e
		H = T
		V = ay
		L = j
		W = bl
		X = aR
		Y = aS
		Z = az
		aa = aT
		ab = aU
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = h1
	goto aw
ax:
	h3 = m.G1
	if h3 == 2 {
		goto bt
	}
	bn = T
	ce = bm
bu:
	ia = m.G1
	ib = m.G1
	if ib == 2 {
		goto bv
	}
	dJ = 0
bw:
	if base.B2i32(ia == 0)|base.B2i32(dJ == 0) != 0 {
		goto bx
	}
	dS = bn
by:
	iR = m.G1
	if iR == 0 {
		dU = dS
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i1 = m.G1
	if i1 == 1 {
		ah = bm
		ai = e
		aj = T
		ak = ay
		al = j
		am = bl
		an = aR
		ao = aS
		ap = az
		aq = aT
		ar = aU
		as = 5
		goto b
	}
	dV = dU
	goto ay
bt:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 8
	h7 = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dI)))
	h9 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	bn = h8
	ce = h9
	goto bu
bz:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = 0
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bn
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = ce
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 8
	dU = 0
	goto q
bv:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	dJ = ii
	goto bw
bx:
	dK = 0
	ij = m.G1
	if ij == 2 {
		goto bA
	}
	aA = bn
	cg = ce
	dL = dK
bB:
	ir = m.G1
	if ir == 2 {
		goto bC
	}
	dM = dK
bD:
	iy = m.G1
	if iy == 0 {
		goto bE
	}
	bp = cg
	ch = dL
bF:
	iA = m.G1
	dN = 0
	if base.B2i32(iA == dN)|base.B2i32(dM == dN) != 0 {
		goto bG
	}
	ci = bp
bH:
	iD = m.G1
	if iD == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iQ = m.G1
	if iQ == 1 {
		goto bz
	}
	dS = dR
	goto by
bA:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 12
	in = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(cf)))
	ip = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	aA = io
	cg = ip
	dL = iq
	goto bB
bJ:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dO
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aA
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ch
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 12
	dR = 0
	goto r
bC:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	dM = ix
	goto bD
bE:
	iz = m.G0
	bo = iz - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cg
	bp = bo + 12
	ch = bo
	goto bF
bG:
	dO = 0
	m.StepsLeft = b - 1
	iB = Fn7892(m, aA, bp, dO)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto bJ
	}
	ci = iB
	goto bH
bI:
	if ci < 0 {
		goto bK
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+1)))
	if iE&4064 != 0 {
		goto bL
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	dP = iF
bM:
	iG = *(*int32)(unsafe.Add(a, uint32(dP+ci<<2)))
	dQ = iG
bN:
	m.G0 = ch + 16
	dR = dQ
	goto r
bK:
	dQ = 2
	goto bN
bL:
	dP = aA + 16
	goto bM
az:
	cl = 1
	dW = j - cl
	dX = e + 4
	dY = base.B2i32(cl < j)
	if cl < j {
		aF = dW
		e = dX
		f = bq
		N = br
		cX = dY
		h = bs
		p = bt
		F = bu
		i = bv
		q = bw
		G = bx
		goto H
	}
	dZ = dW
	d0 = dX
	d1 = dY
	goto aA
aC:
	m.StepsLeft = b
	return cm
aD:
	i5 = *(*int32)(unsafe.Add(a, _consts[69]))
	by = i5
	goto aE
aF:
	ec = 0
	i7 = m.G1
	if i7 == 2 {
		goto bO
	}
	ed = ec
	c = H
	ee = ec
	ef = g
	d = by
	eg = g
	ac = L
	ad = K
	r = g
	eh = g
	cn = g
	aY = H
	aZ = 3404
bP:
	jp = m.G1
	if jp == 2 {
		goto bQ
	}
	v = g
bR:
	jw = m.G1
	if jw == 0 {
		goto bS
	}
	aB = ed
	s = ee
	a1 = ef
	w = eg
	cr = eh
bT:
	jz = m.G1
	ek = 0
	if base.B2i32(jz == ek)|base.B2i32(v == ek) != 0 {
		goto bU
	}
	t = cn
bV:
	jC = m.G1
	if t != 0 {
		goto bW
	}
	em = 1
bX:
	if em != 0 {
		goto bY
	}
bZ:
	jG = m.G1
	if jG == 0 {
		goto b0
	}
	bA = aB
	cs = a1
b1:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(v == 2) != 0 {
		goto b2
	}
	l = bA
b3:
	jK = m.G1
	if jK != 0 {
		goto b4
	}
	bB = base.B2i32(l == 0)
b5:
	jL = m.G1
	if jL == 0 {
		goto b6
	}
	cu = bB
b7:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(v == 3) != 0 {
		goto b8
	}
	a3 = cu
b9:
	ks = m.G1
	if ks == 0 {
		goto ca
	}
	eB = a3
cb:
	I = eB
d:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(v == 4) != 0 {
		goto cc
	}
	a5 = s
cd:
	kx = m.G1
	if kx != 0 {
		goto ce
	}
	a6 = base.B2i32(a5 != 10)
cf:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(v == 5) != 0 {
		goto cg
	}
ch:
	kA = m.G1
	if kA == 0 {
		cD = l
		bK = a5
		cE = I
		cF = a6
		goto s
	}
	cA = a5
	aD = I
	af = a6
t:
	kB = m.G1
	if kB == 0 {
		goto ci
	}
	bJ = cA
cj:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(v == 6) != 0 {
		goto ck
	}
cl:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(v == 7) != 0 {
		goto cm
	}
	eJ = bJ
cn:
	cD = l
	bK = eJ
	cE = aD
	cF = af
s:
	kI = m.G1
	if kI == 0 {
		goto co
	}
	cG = cD
	cH = bK
	cI = cE
	cJ = cF
cp:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(v == 8) != 0 {
		goto cq
	}
cr:
	kL = m.G1
	if kL == 0 {
		goto cs
	}
	eK = cG
	eL = cH
	eM = cI
	eN = cJ
ct:
	kM = m.G1
	if kM == 0 {
		goto cu
	}
	eP = c
	eQ = d
cv:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(v == 9) != 0 {
		goto cw
	}
cx:
	lu = m.G1
	if lu == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lE = m.G1
	if lE == 1 {
		ah = by
		ai = K
		aj = H
		ak = V
		al = L
		am = W
		an = X
		ao = Y
		ap = Z
		aq = aa
		ar = ab
		as = 6
		goto b
	}
	eY = eX
	goto aG
bO:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 52
	jb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(k)))
	jd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	je = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ji = *(*int32)(unsafe.Add(a, uint32(k)+32))
	jj = *(*int32)(unsafe.Add(a, uint32(k)+36))
	jk = *(*int32)(unsafe.Add(a, uint32(k)+40))
	jl = *(*int32)(unsafe.Add(a, uint32(k)+44))
	jm = *(*int32)(unsafe.Add(a, uint32(k)+48))
	jn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ed = ji
	c = jc
	ee = jo
	ef = jj
	d = jn
	eg = jk
	ac = jd
	ad = je
	r = jh
	eh = jl
	cn = jm
	aY = jg
	aZ = jf
	goto bP
a:
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = E
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 4
	lA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = cr
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = D
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 52
	eX = 0
	goto u
bQ:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	v = jv
	goto bR
bS:
	jx = m.G0
	co = jx - 16
	m.G0 = co
	cp = 0
	ei = base.B2i32(c == cp) | base.B2i32(c&3 != cp)
	if ei == cp {
		goto cz
	}
	switch c {
	case 0:
		a0 = 18725124
		goto e
	default:
	case 2:
		goto cA
	case 6:
		goto cB
	}
	if c&1 != 0 {
		goto cC
	}
	ej = 18726620
cD:
	a0 = ej
e:
	jy = *(*int32)(unsafe.Add(a, uint32(a0)))
	cq = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = cq
	aB = ei
	s = jy
	a1 = cq
	w = cq
	cr = co
	goto bT
cz:
	a0 = c + 4
	goto e
cB:
	a0 = 18725120
	goto e
cA:
	a0 = 18725116
	goto e
cC:
	ej = 18725052
	goto cD
bU:
	el = 1
	m.StepsLeft = b - 1
	jA = Fn8732(m, w, s, c, d, el)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == el {
		x = aB
		y = c
		z = s
		A = a1
		B = d
		C = r
		D = cn
		E = 0
		goto a
	}
	t = jA
	goto bV
bW:
	em = jC
	goto bX
bY:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(v == 1) != 0 {
		goto cE
	}
cF:
	jF = m.G1
	if jF == 0 {
		goto cG
	}
	goto bZ
cE:
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, c, d, ac, ad, aY)
	a = m.M
	b = m.StepsLeft
	en = 1
	jE = m.G1
	if jE == en {
		x = aB
		y = c
		z = s
		A = a1
		B = d
		C = r
		D = t
		E = en
		goto a
	}
	goto cF
cG:
	cD = aB
	bK = 10
	cE = a1
	cF = r
	goto s
b0:
	if aB == 0 {
		goto cH
	}
	switch c {
	case 0:
		a2 = 18725124
		goto f
	default:
	case 2:
		goto cI
	case 6:
		goto cJ
	}
	if c&1 != 0 {
		goto cK
	}
	eo = 18726620
cL:
	a2 = eo
f:
	bz = *(*int32)(unsafe.Add(a, uint32(a2)))
	ep = base.B2i32(bz == 0)
	if bz == 0 {
		cG = bz
		cH = s
		cI = ep
		cJ = r
		goto cp
	}
	bA = bz
	cs = ep
	goto b1
cH:
	a2 = c + 4
	goto f
cJ:
	a2 = 18725120
	goto f
cI:
	a2 = 18725116
	goto f
cK:
	eo = 18725052
	goto cL
b2:
	m.StepsLeft = b - 1
	jI = Fn8618(m, bA, d, 0)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		x = bA
		y = c
		z = s
		A = cs
		B = d
		C = r
		D = t
		E = 2
		goto a
	}
	l = jI
	goto b3
b4:
	bB = cs
	goto b5
b6:
	if bB != 0 {
		I = bB
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if ct == 0 {
		I = ct
		goto d
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	bC = jM&15 - 7
	switch bC {
	case 0:
		I = bC
		goto d
	default:
		cA = s
		aD = bC
		af = r
		goto t
	case 4:
	}
	cu = bC
	goto b7
b8:
	cv = 0
	eq = 2
	jO = m.G1
	if jO == eq {
		goto cM
	}
	aC = l
	bE = eq
	er = cv
	es = cv
cN:
	jX = m.G1
	if jX == 2 {
		goto cO
	}
	cw = cv
cP:
	j4 = m.G1
	if j4 == 0 {
		goto cQ
	}
	bG = er
	bH = es
cR:
	j7 = m.G1
	et = 0
	if base.B2i32(j7 == et)|base.B2i32(cw == et) != 0 {
		goto cS
	}
	ae = bE
cT:
	ka = m.G1
	if ka == 0 {
		goto cU
	}
	cx = aC
	cy = bH
cV:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(cw == 1) != 0 {
		goto cW
	}
	ev = ae
cX:
	cz = ev
v:
	kh = m.G1
	if kh == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kr = m.G1
	if kr == 1 {
		x = l
		y = c
		z = s
		A = cu
		B = d
		C = r
		D = t
		E = 3
		goto a
	}
	a3 = eA
	goto b9
cM:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 16
	jS = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(bD)))
	jU = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aC = jW
	bE = jT
	er = jU
	es = jV
	goto cN
x:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = ez
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ex
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = ey
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 16
	eA = 0
	goto w
cO:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	cw = j3
	goto cP
cQ:
	j5 = m.G0
	bF = j5 - 16
	m.G0 = bF
	j6 = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = j6
	bG = bF
	bH = bF + 12
	goto cR
cS:
	m.StepsLeft = b - 1
	j8 = Fn8716(m, bE, aC, bH)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		ew = aC
		ex = bE
		ey = bH
		ez = 0
		goto x
	}
	ae = j8
	goto cT
cU:
	if ae == 0 {
		goto cZ
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if kb != 0 {
		cz = ae
		goto v
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	cx = kd
	cy = kc
	goto cV
cZ:
	cz = 0
	goto v
cW:
	m.StepsLeft = b - 1
	kf = Fn8629(m, ae, cx, cy)
	a = m.M
	b = m.StepsLeft
	eu = 1
	kg = m.G1
	if kg == eu {
		ew = cx
		ex = ae
		ey = cy
		ez = eu
		goto x
	}
	ev = kf
	goto cX
cY:
	m.G0 = bG + 16
	eA = cz
	goto w
ca:
	if a3 == 0 {
		I = a3
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if a4 == 0 {
		I = a4
		goto d
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if kt&15 != 7 {
		cA = s
		aD = a4
		af = r
		goto t
	}
	eB = a4
	goto cb
cc:
	m.StepsLeft = b - 1
	kv = Fn8760(m, w, s, c, d, ac, ad, t, 10, r)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		x = l
		y = c
		z = s
		A = I
		B = d
		C = r
		D = t
		E = 4
		goto a
	}
	a5 = kv
	goto cd
ce:
	a6 = r
	goto cf
cg:
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, a6, c, d, ac, ad, aY)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		x = l
		y = c
		z = a5
		A = I
		B = d
		C = a6
		D = t
		E = 5
		goto a
	}
	goto ch
ci:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(w+84))))
	eC = kC & 2
	if eC == 0 {
		goto c0
	}
	eH = eC
c1:
	bJ = eH
	goto cj
c0:
	eD = w + 104
	m.StepsLeft = b - 1
	Fn8091(m, eD)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(eD)))
	cC = *(*int32)(unsafe.Add(a, uint32(w+100)))
	if uint32(cB) < uint32(cC) {
		goto c2
	}
	eE = (cB-cC)>>2 + 1
c3:
	eF = *(*int32)(unsafe.Add(a, uint32(w+108)))
	eG = int32(uint32(eF) >> 2)
	if eG == 0 {
		goto c4
	}
	if uint32(eF) < 8196 {
		goto c5
	}
	a7 = base.B2i32(uint32(eG-2048) < uint32(eE))
y:
	if a7 != 0 {
		eK = l
		eL = a7
		eM = aD
		eN = af
		goto ct
	}
	eH = a7
	goto c1
c2:
	eE = (cC - cB) >> 2
	goto c3
c4:
	a7 = 0
	goto y
c5:
	a7 = 1
	goto y
ck:
	eI = 1
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, eI, c, d, ac, ad, aY)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == eI {
		x = l
		y = c
		z = bJ
		A = aD
		B = d
		C = af
		D = t
		E = 6
		goto a
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	kG = Fn8643(m, w, c, d, ac, ad, l, af)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		x = l
		y = c
		z = bJ
		A = aD
		B = d
		C = af
		D = t
		E = 7
		goto a
	}
	eJ = kG
	goto cn
co:
	m.G0 = cr + 16
	eX = bK
	goto u
cq:
	m.StepsLeft = b - 1
	Fn8761(m, c, d)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		x = cG
		y = c
		z = cH
		A = cI
		B = d
		C = cJ
		D = t
		E = 8
		goto a
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	cK = w + 84
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	eO = kN | 2
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(eO)
	eP = cK
	eQ = eO
	goto cv
cw:
	cL = 0
	kP = m.G1
	if kP == 2 {
		goto c6
	}
	ag = w
	aE = cL
c7:
	kW = m.G1
	if kW == 2 {
		goto c8
	}
	bL = cL
c9:
	k3 = m.G1
	if k3 == 0 {
		goto da
	}
	eS = cL
db:
	k5 = m.G1
	if k5 == 0 {
		goto dc
	}
	bM = aE
dd:
	k6 = m.G1
	eT = 0
	if base.B2i32(k6 == eT)|base.B2i32(bL == eT) != 0 {
		goto de
	}
df:
	k8 = m.G1
	if k8 == 0 {
		goto dg
	}
	cM = bM
dh:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(bL == 1) != 0 {
		goto di
	}
dj:
	lb = m.G1
	if lb == 0 {
		goto dk
	}
	eV = cM
dl:
	lc = m.G1
	if lc == 0 {
		goto dm
	}
dn:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(bL == 2) != 0 {
		goto do
	}
dp:
	lj = m.G1
	if lj == 0 {
		goto dq
	}
dr:
	lt = m.G1
	if lt == 1 {
		x = eK
		y = eP
		z = eL
		A = eM
		B = eQ
		C = eN
		D = t
		E = 9
		goto a
	}
	goto cx
c6:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 8
	kT = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(eR)))
	kV = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	ag = kU
	aE = kV
	goto c7
n:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = cO
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = ag
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = cN
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 8
	goto dr
c8:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	bL = k2
	goto c9
da:
	m.StepsLeft = b - 1
	k4 = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	eS = k4
	goto db
dc:
	if eS != 0 {
		cM = aE
		goto dh
	}
	if 2 <= uint32(aE) {
		eV = aE
		goto dl
	}
	bM = aE ^ 1
	goto dd
de:
	m.StepsLeft = b - 1
	Fn8597(m, ag, bM)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		cN = bM
		cO = 0
		goto n
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	m.StepsLeft = b - 1
	Fn4013(m, 16939024, 0)
	a = m.M
	b = m.StepsLeft
	eU = 1
	la = m.G1
	if la == eU {
		cN = cM
		cO = eU
		goto n
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	ld = 2
	*(*uint8)(unsafe.Add(a, uint32(ag+84))) = uint8(ld)
	le = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	lf = *(*int32)(unsafe.Add(a, uint32(le+16)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf+216)))
	*(*int32)(unsafe.Add(a, uint32(ag+76))) = lg
	goto dn
do:
	m.StepsLeft = b - 1
	Fn4142(m, ag, 6)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		cN = eV
		cO = 2
		goto n
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b
	return eY
}
func Fn6602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, gr, gs, gt, gu, gv, A, gw, gx, gy, gz, gA, Q, R, dh, B int32
	var di, gB, gC, gD, gE, gF, gG, gH, d, gI, gJ, dj, c, al, gK, dk int32
	var gL, dl, dm, l, bk, e, gM, gN, dn, do, gO, bl, dp, dq, gP, dr int32
	var bm, ds, gQ, bn, dt, du, gR, bo, gS, dv, am, C, gT, dw, bp, gU int32
	var gV, gW, gX, gY, an, gZ, g0, g1, g2, bq, S, dx, dy, g3, g4, g5 int32
	var g6, g7, g8, g9, dz, ha, hb, br, hc, ao, bs, ap, hd, dA, he, hf int32
	var bt, hg, dB, dC, hh, hi, hj, hk, hl, hm, aq, hn, ho, hp, dD, hq int32
	var ar, hr, dE, dF, dG, dH, hs, bu, dI, dJ, ht, dK, D, T, hu, as int32
	var hv, bv, hw, hx, hy, hz, hA, bw, hB, hC, hD, U, dL, dM, hE, hF int32
	var hG, hH, hI, hJ, hK, dN, hL, hM, dO, bx, E, hN, by, hO, dP, dQ int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, bz, h0, h1, h2, dR int32
	var dS, h3, at, h4, h5, dT, F, h6, bA, dU, dV, h7, dW, G, V, h8 int32
	var dX, h9, au, ia, ib, ic, id, ie, bB, ig, ih, ii, av, dY, dZ, ij int32
	var ik, il, im, in, io, ip, d0, iq, ir, aw, bC, ax, is, d1, d2, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, bD, iC, iD, iE, iF, iG, d3, iH int32
	var bE, d4, d5, iI, d6, H, W, iJ, ay, iK, d7, iL, iM, iN, iO, iP int32
	var bF, iQ, iR, t, d8, iS, iT, iU, iV, iW, iX, iY, bG, iZ, i0, d9 int32
	var I, i1, ea, i2, i3, bH, i4, bI, i5, i6, i7, eb, ec, i8, i9, ja int32
	var jb, jc, jd, bJ, je, jf, jg, jh, ji, jj, az, ed, p, aA, jk, bK int32
	var ee, ef, jl, eg, X, Y, jm, aB, jn, jo, jp, jq, jr, js, eh, jt int32
	var o, ju, jv, jw, jx, jy, jz, jA, ei, jB, ej, jC, jD, ek, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, el, jP, jQ, jR, aC, jS, aD int32
	var jT, bL, em, en, eo, aE, jU, bM, ep, eq, jV, er, Z, aa, jW, aF int32
	var jX, es, jY, jZ, j0, j1, j2, bN, j3, j4, u, et, j5, j6, j7, j8 int32
	var j9, ka, kb, bO, kc, kd, eu, J, ke, ev, kf, kg, bP, kh, bQ, ki int32
	var kj, kk, ew, ex, kl, km, kn, ko, kp, kq, bR, kr, ks, kt, ku, kv int32
	var kw, ey, ez, aG, eA, q, ab, kx, bS, eB, bT, ky, bU, eC, kz, bV int32
	var aH, aI, kA, bW, kB, kC, kD, kE, kF, eD, kG, kH, eE, eF, kI, kJ int32
	var kK, kL, kM, kN, kO, eG, kP, kQ, aJ, bX, aK, kR, eH, eI, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, eJ, k1, k2, k3, k4, k5, eK, eL, v int32
	var w, x, k6, aL, aM, aN, k7, k8, k9, bY, la, K, ac, ad, lb, lc int32
	var ld, bZ, aO, aP, le, aQ, lf, aR, lg, lh, li, lj, lk, ae, ll, lm int32
	var ln, lo, lp, b0, aS, eM, b1, eN, lq, lr, ls, lt, lu, lv, lw, b2 int32
	var lx, eO, b3, b4, b5, ly, eP, lz, lA, L, lB, eQ, lC, lD, eR, b6 int32
	var lE, eS, lF, lG, eT, eU, eV, lH, lI, lJ, lK, lL, lM, af, lN, lO int32
	var lP, eW, lQ, aT, lR, lS, lT, lU, lV, lW, eX, lX, lY, aU, b7, lZ int32
	var l3, l4, l5, l6, l7, l8, b8, l9, eY, ma, mb, b9, mc, eZ, md, me int32
	var e0, e1, mf, mg, mh, mi, mj, mk, e2, ml, mm, mn, mo, mp, aV, ca int32
	var cb, cc, mq, e3, mr, ms, e4, cd, ce, cf, mt, mu, aW, mv, mw, mx int32
	var my, mz, mA, e5, mB, mC, aX, cg, mD, mE, mF, mG, mH, mI, mJ, ch int32
	var mK, e6, mL, mM, ci, mN, e7, mO, mP, e8, e9, mQ, mR, mS, mT, mU int32
	var mV, fa, mW, mX, mY, mZ, m0, fb, cj, ck, cl, m1, m2, aY, m3, m4 int32
	var m5, m6, m7, m8, fc, m9, na, aZ, cm, nb, nc, nd, ne, nf, ng, nh int32
	var cn, ni, fd, nj, nk, co, nl, fe, nm, nn, ff, fg, no, np, nq, nr int32
	var ns, nt, fh, nu, nv, nw, nx, ny, fi, cp, cq, cr, nz, nA, a0, nB int32
	var nC, nD, nE, nF, nG, fj, nH, nI, a1, cs, nJ, nK, nL, nM, nN, nO int32
	var nP, ct, nQ, fk, nR, nS, cu, nT, fl, nU, nV, fm, fn, nW, nX, nY int32
	var nZ, n0, n1, fo, n2, n3, n4, n5, n6, fp, cv, cw, cx, n7, n8, a2 int32
	var n9, oa, ob, oc, od, oe, fq, of, og, a3, cy, oh, oi, oj, ok, ol int32
	var om, on, cz, oo, fr, op, oq, cA, or, fs, os, ot, ft, fu, ou, ov int32
	var ow, ox, oy, oz, fv, oA, oB, oC, oD, oE, fw, cB, cC, cD, oF, oG int32
	var a4, oH, oI, oJ, oK, oL, oM, fx, oN, oO, a5, cE, oP, oQ, oR, oS int32
	var oT, oU, oV, cF, oW, fy, oX, oY, cG, oZ, fz, o0, o1, fA, fB, o2 int32
	var o3, o4, o5, o6, o7, fC, o8, o9, pa, pb, pc, fD, cH, cI, cJ, pd int32
	var pe, a6, pf, pg, ph, pi, pj, pk, fE, pl, pm, a7, cK, pn, po, pp int32
	var pq, pr, ps, pt, cL, pu, fF, pv, pw, cM, px, fG, py, pz, fH, fI int32
	var pA, pB, pC, pD, pE, pF, fJ, pG, pH, pI, pJ, pK, a8, fK, cN, cO int32
	var pL, pM, a9, pN, ba, pO, pP, pQ, pR, pS, ag, pT, pU, pV, pW, pX int32
	var cP, bb, fL, cQ, fM, pY, pZ, p0, p1, p2, p3, p4, cR, p5, fN, cS int32
	var cT, cU, p6, fO, p7, p8, N, p9, fP, qa, qb, fQ, cV, qc, fR, qd int32
	var qe, fS, fT, fU, qf, qg, qh, qi, qj, qk, ah, ql, qm, qn, fV, qo int32
	var cW, qp, qq, qr, qs, qt, qu, fW, qv, qw, bc, cX, qx, qy, qz, qA int32
	var qB, qC, qD, cY, qE, fX, qF, qG, cZ, qH, fY, qI, qJ, fZ, f0, qK int32
	var qL, qM, qN, qO, qP, f1, qQ, qR, qS, qT, qU, f, g, h, i, j int32
	var qV, qW, qX, qY, qZ, q0, O, q1, q2, q3 int32
	var q4, n, f2, f3, f4, q5, q6, f5, f6, f7, q7, q8, f8, f9, y, bd int64
	var q9, c0, ra, c1, be, rb, ga, gb, r, gc, gd, rc, P, rd, c2, re int64
	var c3, ge, gf, gg, bf, rf, rg, c4, rh, ri, rj, c5, rk, c6, bg, rl int64
	var gh, gi, ai, gj, aj, gk, gl, gm, gn, c7, bh, rm, rn, gp, z, c8 int64
	var gq, ro, s, ak, bi, c9, da, db, dc, dd, de, df, dg, k int64
	_, _, _, _, _ = hP, it, i5, ki, kS
	bj = 0
	gr = m.G1
	if gr == 2 {
		goto B
	}
	Q = l0
	R = l1
	dh = l2
	B = bj
	di = bj
	n = 0
C:
	gB = m.G1
	if gB == 2 {
		goto D
	}
	d = bj
E:
	gI = m.G1
	if gI == 0 {
		goto F
	}
	c = dh
	al = di
G:
	gK = m.G1
	if gK == 0 {
		goto H
	}
	l = Q
	bk = R
	e = al
I:
	gM = m.G1
	if gM == 0 {
		goto J
	}
	bm = bk
	ds = B
K:
	gQ = m.G1
	if gQ == 0 {
		goto L
	}
	am = bm
	C = ds
M:
	gT = m.G1
	dw = 0
	if base.B2i32(gT == dw)|base.B2i32(d == dw) != 0 {
		goto N
	}
	ar = am
O:
	hr = m.G1
	if hr == 0 {
		goto P
	}
	dG = ar
	dH = C
Q:
	hs = m.G1
	if hs == 0 {
		goto R
	}
	D = dG
	T = dH
S:
	hu = m.G1
	if hu == 0 {
		goto T
	}
	as = l
U:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(d == 1) != 0 {
		goto V
	}
	at = as
W:
	h4 = m.G1
	if h4 == 0 {
		goto X
	}
	F = at
Y:
	h6 = m.G1
	if h6 == 0 {
		goto Z
	}
	G = D
	V = T
aa:
	h8 = m.G1
	if G != 0 {
		goto ab
	}
	dX = 1
ac:
	if dX != 0 {
		goto ad
	}
	bd = n
ae:
	iH = m.G1
	if iH == 0 {
		goto af
	}
	H = G
	W = V
ag:
	iJ = m.G1
	if iJ == 0 {
		goto ah
	}
	ay = F
ai:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(d == 3) != 0 {
		goto aj
	}
	r = bd
ak:
	ji = m.G1
	if ji == 0 {
		goto al
	}
	aA = ay
	P = r
am:
	jk = m.G1
	if jk == 0 {
		goto an
	}
	X = H
	Y = W
ao:
	jm = m.G1
	if jm == 0 {
		goto ap
	}
	aB = aA
aq:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 4) != 0 {
		goto ar
	}
	aD = aB
as:
	jT = m.G1
	if jT == 0 {
		goto at
	}
	aE = aD
au:
	jU = m.G1
	if jU == 0 {
		goto av
	}
	Z = X
	aa = Y
aw:
	jW = m.G1
	if jW == 0 {
		goto ax
	}
	aF = aE
ay:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(d == 5) != 0 {
		goto az
	}
	ai = P
aA:
	kv = m.G1
	if kv == 0 {
		goto aB
	}
	ab = aF
	bh = ai
aC:
	kx = m.G1
	if kx == 0 {
		goto aD
	}
	bV = ab
	aH = Z
	aI = aa
aE:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(d == 6) != 0 {
		goto aF
	}
	z = bh
aG:
	k5 = m.G1
	if k5 == 0 {
		goto aH
	}
	eL = bV
aI:
	v = eL
	w = aH
	x = aI
	s = z
b:
	k6 = m.G1
	if k6 == 0 {
		goto aJ
	}
	aL = v
	aM = w
	aN = x
aK:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(d == 7) != 0 {
		goto aL
	}
	bY = aL
aM:
	la = m.G1
	if la == 0 {
		goto aN
	}
	K = bY
	ac = aM
	ad = aN
	ak = s
f:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
aP:
	ld = m.G1
	if ld == 0 {
		goto aQ
	}
	bZ = K
	aO = ac
	aP = ad
	bi = ak
aR:
	le = m.G1
	if le == 0 {
		goto aS
	}
	aQ = bZ
aT:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(d == 9) != 0 {
		goto aU
	}
	aT = aQ
aV:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(d == 10) != 0 {
		goto aW
	}
aX:
	mp = m.G1
	if mp == 0 {
		goto aY
	}
	aV = aT
	ca = aO
	cb = aP
	cc = e
	c9 = bi
aZ:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(d == 11) != 0 {
		goto a0
	}
a1:
	ms = m.G1
	if ms == 0 {
		goto a2
	}
	e4 = aV
	cd = ca
	ce = cb
	cf = cc
	da = c9
a3:
	mt = m.G1
	if mt == 0 {
		goto a4
	}
	aW = e4
a5:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(d == 12) != 0 {
		goto a6
	}
a7:
	m0 = m.G1
	if m0 == 0 {
		goto a8
	}
	fb = aW
	cj = cd
	ck = ce
	cl = cf
	db = da
a9:
	m1 = m.G1
	if m1 == 0 {
		goto ba
	}
	aY = fb
bb:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(d == 13) != 0 {
		goto bc
	}
bd:
	ny = m.G1
	if ny == 0 {
		goto be
	}
	fi = aY
	cp = cj
	cq = ck
	cr = cl
	dc = db
bf:
	nz = m.G1
	if nz == 0 {
		goto bg
	}
	a0 = fi
bh:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(d == 14) != 0 {
		goto bi
	}
bj:
	n6 = m.G1
	if n6 == 0 {
		goto bk
	}
	fp = a0
	cv = cp
	cw = cq
	cx = cr
	dd = dc
bl:
	n7 = m.G1
	if n7 == 0 {
		goto bm
	}
	a2 = fp
bn:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(d == 15) != 0 {
		goto bo
	}
bp:
	oE = m.G1
	if oE == 0 {
		goto bq
	}
	fw = a2
	cB = cv
	cC = cw
	cD = cx
	de = dd
br:
	oF = m.G1
	if oF == 0 {
		goto bs
	}
	a4 = fw
bt:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(d == 16) != 0 {
		goto bu
	}
bv:
	pc = m.G1
	if pc == 0 {
		goto bw
	}
	fD = a4
	cH = cB
	cI = cC
	cJ = cD
	df = de
bx:
	pd = m.G1
	if pd == 0 {
		goto by
	}
	a6 = fD
bz:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(d == 17) != 0 {
		goto bA
	}
bB:
	pK = m.G1
	if pK == 0 {
		goto bC
	}
	a8 = a6
	fK = cH
	cN = cI
	cO = cJ
	dg = df
bD:
	pL = m.G1
	if pL == 0 {
		goto bE
	}
	a9 = fK
bF:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(d == 18) != 0 {
		goto bG
	}
	cW = a8
bH:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(d == 19) != 0 {
		goto bI
	}
bJ:
	qU = m.G1
	if qU == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 28
	gv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(A)))
	gx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	q4 = *(*int64)(unsafe.Add(a, uint32(A)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Q = gw
	R = gA
	dh = gx
	B = gy
	di = gz
	n = q4
	goto C
a:
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = j
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + 4
	q0 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = i
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 + 28
	m.StepsLeft = b
	return 0
D:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	d = gH
	goto E
F:
	gJ = m.G0
	dj = gJ - 112
	m.G0 = dj
	c = dj
	al = base.B2i32(uint32(Q-3) <= 4294967293)
	goto G
H:
	if al != 0 {
		aV = Q
		ca = R
		cb = B
		cc = al
		c9 = n
		goto aZ
	}
	dk = 2
	if Q == dk {
		goto bL
	}
	dl = dk
bM:
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	l = dm
	bk = base.B2i32(dm&255 == 14)
	e = dl
	goto I
bL:
	gL = *(*int32)(unsafe.Add(a, uint32(R+4)))
	dl = gL
	goto bM
J:
	if bk == 0 {
		goto bN
	}
bO:
	bl = *(*int32)(unsafe.Add(a, _consts[70]))
	dp = 0
	dq = base.B2i32(bl&1 == dp)
	if dq == dp {
		goto bP
	}
	m.StepsLeft = b - 1
	gP = Fn7945(m, bl)
	a = m.M
	b = m.StepsLeft
	dr = gP
bQ:
	bm = base.B2i32(dr != l)
	ds = dq
	goto K
bN:
	gN = base.B2i32(l == 0)
	if l == 0 {
		K = l
		ac = gN
		ad = B
		ak = n
		goto f
	}
	dn = l & 3
	if dn != 0 {
		K = l
		ac = dn
		ad = B
		ak = n
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	gO = base.B2i32(do&31 != 20)
	if do&31 != 20 {
		K = l
		ac = gO
		ad = B
		ak = n
		goto f
	}
	goto bO
bP:
	dr = bl<<8 | 14
	goto bQ
L:
	if bm != 0 {
		goto bR
	}
	dv = 18664804
bS:
	am = dv
	C = c + 32
	goto M
bR:
	bn = *(*int32)(unsafe.Add(a, _consts[71]))
	dt = 0
	du = base.B2i32(bn&1 == dt)
	if du == dt {
		goto bT
	}
	m.StepsLeft = b - 1
	gR = Fn7945(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = gR
bU:
	gS = base.B2i32(bo != l)
	if bo != l {
		dG = gS
		dH = du
		goto Q
	}
	dv = 18664800
	goto bS
bT:
	bo = bn<<8 | 14
	goto bU
N:
	bp = 0
	gU = m.G1
	if gU == 2 {
		goto bV
	}
	bq = am
	S = C
	dx = bp
	dy = bp
bW:
	g3 = m.G1
	if g3 == 2 {
		goto bX
	}
	dz = bp
bY:
	ha = m.G1
	if ha == 0 {
		goto bZ
	}
	ao = bq
	bs = dx
	ap = dy
b0:
	hd = m.G1
	dA = 0
	if base.B2i32(hd == dA)|base.B2i32(dz == dA) != 0 {
		goto b1
	}
	bt = ao
b2:
	hg = m.G1
	if hg == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hq = m.G1
	if hq == 1 {
		f = l
		g = am
		h = C
		i = e
		k = n
		j = 0
		goto a
	}
	ar = dD
	goto O
bV:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 16
	gY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(an)))
	g0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bq = gZ
	S = g0
	dx = g2
	dy = g1
	goto bW
b4:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = 0
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bs
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 16
	dD = 0
	goto g
bX:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	dz = g9
	goto bY
bZ:
	hb = m.G0
	br = hb - 16
	m.G0 = br
	hc = *(*int32)(unsafe.Add(a, uint32(bq)))
	ao = hc
	bs = br + 8
	ap = br
	goto b0
b1:
	m.StepsLeft = b - 1
	he = Fn9710(m, ao, 1, bs)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		goto b4
	}
	bt = he
	goto b2
b3:
	if bt != 0 {
		goto b5
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dB
	f2 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	f3 = 1000000000
	f4 = base.I64_div_u_s(f2, f3)
	*(*int64)(unsafe.Add(a, uint32(S))) = f4
	q5 = f2 - f4*f3
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(q5)
	dC = dB
b6:
	m.G0 = ap + 16
	dD = dC
	goto g
b5:
	*(*int32)(unsafe.Add(a, _consts[54])) = bt
	dC = -1
	goto b6
P:
	dE = base.B2i32(ar == -1)
	if ar == -1 {
		a8 = l
		fK = dE
		cN = C
		cO = e
		dg = n
		goto bD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dF
	q6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = q6
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1000000000
	v = dF
	w = dE
	x = C
	s = n
	goto b
R:
	bu = *(*int32)(unsafe.Add(a, _consts[72]))
	dI = 0
	dJ = base.B2i32(bu&1 == dI)
	if dJ == dI {
		goto b7
	}
	m.StepsLeft = b - 1
	ht = Fn7945(m, bu)
	a = m.M
	b = m.StepsLeft
	dK = ht
b8:
	D = base.B2i32(dK != l)
	T = dJ
	goto S
b7:
	dK = bu<<8 | 14
	goto b8
T:
	if D != 0 {
		F = l
		goto Y
	}
	as = c + 48
	goto U
V:
	bv = 0
	hw = m.G1
	if hw == 2 {
		goto b9
	}
	U = as
	dL = bv
	dM = bv
ca:
	hE = m.G1
	if hE == 2 {
		goto cb
	}
	dN = bv
cc:
	hL = m.G1
	if hL == 0 {
		goto cd
	}
	bx = dL
	E = dM
ce:
	hN = m.G1
	if hN == 0 {
		goto cf
	}
	by = bx
cg:
	hO = m.G1
	dP = 0
	if base.B2i32(hO == dP)|base.B2i32(dN == dP) != 0 {
		goto ch
	}
ci:
	hR = m.G1
	if hR == 0 {
		goto cj
	}
h:
	hT = m.G1
	if hT == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dS = 1
	h3 = m.G1
	if h3 == dS {
		f = as
		g = D
		h = T
		i = e
		k = n
		j = dS
		goto a
	}
	at = dR
	goto W
b9:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 12
	hA = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(bw)))
	hC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	U = hB
	dL = hD
	dM = hC
	goto ca
cl:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dQ
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = U
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = by
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	dR = 0
	goto i
cb:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	dN = hK
	goto cc
cd:
	hM = m.G0
	dO = hM - 16
	m.G0 = dO
	bx = base.B2i32(U == 0)
	E = dO
	goto ce
cf:
	if bx != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	by = E + 8
	goto cg
ch:
	dQ = 0
	m.StepsLeft = b - 1
	hP = Fn9710(m, dQ, 1000, by)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cl
	}
	goto ci
cj:
	f5 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	f6 = 1000000000
	f7 = base.I64_div_u_s(f5, f6)
	*(*int64)(unsafe.Add(a, uint32(U))) = f7
	hS = base.I32_div_u_s(base.I32_wrap_i64(f5-f7*f6), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = base.I64_extend_i32_u(hS)
	goto h
ck:
	m.G0 = E + 16
	dR = 0
	goto i
X:
	if at != 0 {
		e4 = at
		cd = D
		ce = T
		cf = e
		da = n
		goto a3
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = q7
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1000000000
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dT = h5 * 1000
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dT
	v = dT
	w = D
	x = T
	s = n
	goto b
Z:
	bA = *(*int32)(unsafe.Add(a, _consts[73]))
	dU = 0
	dV = base.B2i32(bA&1 == dU)
	if dV == dU {
		goto cm
	}
	m.StepsLeft = b - 1
	h7 = Fn7945(m, bA)
	a = m.M
	b = m.StepsLeft
	dW = h7
cn:
	G = base.B2i32(dW != F)
	V = dV
	goto aa
cm:
	dW = bA<<8 | 14
	goto cn
ab:
	dX = h8
	goto ac
ad:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(d == 2) != 0 {
		goto co
	}
	y = n
cp:
	iG = m.G1
	if iG == 0 {
		goto cq
	}
	bd = y
	goto ae
co:
	au = 0
	ia = m.G1
	if ia == 2 {
		goto cr
	}
	av = au
	dY = au
	dZ = au
cs:
	ij = m.G1
	if ij == 2 {
		goto ct
	}
	d0 = au
cu:
	iq = m.G1
	if iq == 0 {
		goto cv
	}
	bC = dY
	ax = dZ
cw:
	is = m.G1
	d1 = 0
	if base.B2i32(is == d1)|base.B2i32(d0 == d1) != 0 {
		goto cx
	}
cy:
	iv = m.G1
	if iv == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iF = m.G1
	if iF == 1 {
		f = F
		g = G
		h = V
		i = e
		k = n
		j = 2
		goto a
	}
	y = f9
	goto cp
cr:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 12
	ie = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	ih = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	av = ig
	dY = ii
	dZ = ih
	goto cs
cA:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = d2
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = av
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bC
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	f9 = 0
	goto j
ct:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	d0 = ip
	goto cu
cv:
	ir = m.G0
	aw = ir - 16
	m.G0 = aw
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 0
	bC = aw + 8
	ax = aw
	goto cw
cx:
	d2 = 0
	m.StepsLeft = b - 1
	it = Fn9710(m, d2, 1000000000, bC)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto cA
	}
	goto cy
cz:
	q8 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	f8 = base.I64_div_u_s(q8, int64(1000000000))
	if av != 0 {
		goto cB
	}
cC:
	m.G0 = ax + 16
	f9 = f8
	goto j
cB:
	*(*int64)(unsafe.Add(a, uint32(av))) = f8
	goto cC
cq:
	d3 = base.B2i32(y == -1)
	if y == -1 {
		fb = d3
		cj = G
		ck = V
		cl = e
		db = y
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1000000000
	v = d3
	w = G
	x = V
	s = y
	goto b
af:
	bE = *(*int32)(unsafe.Add(a, _consts[74]))
	d4 = 0
	d5 = base.B2i32(bE&1 == d4)
	if d5 == d4 {
		goto cD
	}
	m.StepsLeft = b - 1
	iI = Fn7945(m, bE)
	a = m.M
	b = m.StepsLeft
	d6 = iI
cE:
	H = base.B2i32(d6 != F)
	W = d5
	goto ag
cD:
	d6 = bE<<8 | 14
	goto cE
ah:
	if H != 0 {
		aA = F
		P = bd
		goto am
	}
	ay = c + 48
	goto ai
aj:
	d7 = 0
	iL = m.G1
	if iL == 2 {
		goto cF
	}
	t = ay
	d8 = d7
	c0 = 0
cG:
	iS = m.G1
	if iS == 2 {
		goto cH
	}
	bG = d7
cI:
	iZ = m.G1
	if iZ == 0 {
		goto cJ
	}
	I = d8
cK:
	i1 = m.G1
	ea = 0
	if base.B2i32(i1 == ea)|base.B2i32(bG == ea) != 0 {
		goto cL
	}
	c1 = c0
cM:
	i3 = m.G1
	if i3 == 0 {
		goto cN
	}
	bH = t
cO:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(bG == 1) != 0 {
		goto cP
	}
cQ:
	i7 = m.G1
	if i7 == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jh = m.G1
	if jh == 1 {
		f = ay
		g = H
		h = W
		i = e
		k = bd
		j = 3
		goto a
	}
	r = gb
	goto ak
cF:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 16
	iP = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	iR = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	q9 = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	t = iQ
	d8 = iR
	c0 = q9
	goto cG
l:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = ec
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eb
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = I
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = ga
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 16
	gb = 0
	goto k
cH:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	bG = iY
	goto cI
cJ:
	i0 = m.G0
	d9 = i0 - 16
	m.G0 = d9
	I = d9
	goto cK
cL:
	m.StepsLeft = b - 1
	ra = Fn9674(m)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		eb = t
		ga = c0
		ec = 0
		goto l
	}
	c1 = ra
	goto cM
cN:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(t))) = c1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = be
	bH = I + 8
	goto cO
cP:
	bI = 1
	m.StepsLeft = b - 1
	i5 = Fn9710(m, bI, 0, bH)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == bI {
		eb = bH
		ga = c1
		ec = bI
		goto l
	}
	goto cQ
cR:
	rb = *(*int64)(unsafe.Add(a, uint32(I)+8))
	m.G0 = I + 16
	gb = rb
	goto k
al:
	jj = base.B2i32(r == -1)
	if r == -1 {
		fi = jj
		cp = H
		cq = W
		cr = e
		dc = r
		goto bf
	}
	gc = 1000000000
	gd = base.I64_div_u_s(r, gc)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gd
	rc = r - gd*gc
	*(*uint32)(unsafe.Add(a, uint32(c)+104)) = uint32(rc)
	az = int32(*(*int16)(unsafe.Add(a, _consts[75])))
	if az != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
	p = -1
c:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_s(p)
	v = p
	w = H
	x = W
	s = r
	goto b
cS:
	if -2 < az {
		goto cT
	}
	switch az&255 - 1 {
	case 0:
		ed = 200809
		goto cU
	case 1:
		goto cV
	default:
	case 3:
		goto cW
	case 5, 6:
		goto cX
	case 9:
		goto cY
	case 10:
		goto cZ
	}
cT:
	ed = az
cU:
	p = ed
	goto c
cY:
	p = 0
	goto c
cX:
	p = 1
	goto c
cZ:
	p = 2147483647
	goto c
cW:
	p = 65536
	goto c
cV:
	p = 131072
	goto c
an:
	bK = *(*int32)(unsafe.Add(a, _consts[76]))
	ee = 0
	ef = base.B2i32(bK&1 == ee)
	if ef == ee {
		goto c0
	}
	m.StepsLeft = b - 1
	jl = Fn7945(m, bK)
	a = m.M
	b = m.StepsLeft
	eg = jl
c1:
	X = base.B2i32(eg != aA)
	Y = ef
	goto ao
c0:
	eg = bK<<8 | 14
	goto c1
ap:
	if X != 0 {
		aE = aA
		goto au
	}
	aB = c + 48
	goto aq
ar:
	jo = m.G1
	if jo == 2 {
		goto c2
	}
	o = aB
	c2 = 0
c3:
	ju = m.G1
	if ju == 2 {
		goto c4
	}
	ei = 0
c5:
	jB = m.G1
	if jB != 0 {
		goto c6
	}
	ej = 0
c7:
	jC = m.G1
	if jC == 0 {
		goto c8
	}
c9:
	jD = m.G1
	ek = 0
	if base.B2i32(jD == ek)|base.B2i32(ei == ek) != 0 {
		goto da
	}
	c3 = c2
db:
	jF = m.G1
	if jF == 0 {
		goto dc
	}
dd:
	jH = m.G1
	if jH == 0 {
		goto de
	}
df:
	jI = m.G1
	if jI == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jS = m.G1
	if jS == 1 {
		f = aB
		g = X
		h = Y
		i = e
		k = P
		j = 4
		goto a
	}
	aD = aC
	goto as
c2:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 12
	js = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(eh)))
	rd = *(*int64)(unsafe.Add(a, uint32(eh)+4))
	o = jt
	c2 = rd
	goto c3
dh:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(el))) = o
	*(*int64)(unsafe.Add(a, uint32(el)+4)) = c2
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 12
	aC = 0
	goto e
c4:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	ei = jA
	goto c5
c6:
	ej = 1
	goto c7
c8:
	switch ej {
	case 0:
	case 1:
		goto dd
	default:
		goto df
	}
	goto c9
da:
	m.StepsLeft = b - 1
	re = Fn9674(m)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		goto dh
	}
	c3 = re
	goto db
dc:
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ge
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ge
	gf = 1000000000
	gg = base.I64_div_u_s(c3, gf)
	*(*int64)(unsafe.Add(a, uint32(o))) = gg
	jG = base.I32_div_u_s(base.I32_wrap_i64(c3-gg*gf), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(jG)
	aC = 0
	goto e
de:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(o))) = bf
	aC = 0
	goto e
dg:
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
	aC = -1
	goto e
at:
	if aD != 0 {
		fp = aD
		cv = X
		cw = Y
		cx = e
		dd = P
		goto bl
	}
	rf = *(*int64)(unsafe.Add(a, uint32(c)+64))
	rg = *(*int64)(unsafe.Add(a, uint32(c)+48))
	c4 = rf + rg
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = c4
	rh = *(*int64)(unsafe.Add(a, uint32(c)+72))
	ri = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bL = base.I32_wrap_i64(rh + ri)
	em = base.B2i32(bL < 1000000)
	if em == 0 {
		goto di
	}
	en = bL
dj:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1000000000
	eo = en * 1000
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eo
	v = eo
	w = em
	x = Y
	s = c4
	goto b
di:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = c4 + 1
	en = bL - 1000000
	goto dj
av:
	bM = *(*int32)(unsafe.Add(a, _consts[77]))
	ep = 0
	eq = base.B2i32(bM&1 == ep)
	if eq == ep {
		goto dk
	}
	m.StepsLeft = b - 1
	jV = Fn7945(m, bM)
	a = m.M
	b = m.StepsLeft
	er = jV
dl:
	Z = base.B2i32(er != aE)
	aa = eq
	goto aw
dk:
	er = bM<<8 | 14
	goto dl
ax:
	if Z != 0 {
		ab = aE
		bh = P
		goto aC
	}
	aF = c + 48
	goto ay
az:
	es = 0
	jY = m.G1
	if jY == 2 {
		goto dm
	}
	u = aF
	et = es
	c5 = 0
dn:
	j5 = m.G1
	if j5 == 2 {
		goto do
	}
	bO = es
dp:
	kc = m.G1
	if kc == 0 {
		goto dq
	}
	J = et
dr:
	ke = m.G1
	ev = 0
	if base.B2i32(ke == ev)|base.B2i32(bO == ev) != 0 {
		goto ds
	}
	c6 = c5
dt:
	kg = m.G1
	if kg == 0 {
		goto du
	}
	bP = u
dv:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(bO == 1) != 0 {
		goto dw
	}
dx:
	kk = m.G1
	if kk == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ku = m.G1
	if ku == 1 {
		f = aF
		g = Z
		h = aa
		i = e
		k = P
		j = 5
		goto a
	}
	ai = gi
	goto aA
dm:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 16
	j2 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	j4 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	rj = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	u = j3
	et = j4
	c5 = rj
	goto dn
n:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ex
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ew
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = J
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = gh
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 16
	gi = 0
	goto m
do:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	bO = kb
	goto dp
dq:
	kd = m.G0
	eu = kd - 16
	m.G0 = eu
	J = eu
	goto dr
ds:
	m.StepsLeft = b - 1
	rk = Fn9674(m)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		ew = u
		gh = c5
		ex = 0
		goto n
	}
	c6 = rk
	goto dt
du:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(u))) = c6
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bg
	bP = J + 8
	goto dv
dw:
	bQ = 1
	m.StepsLeft = b - 1
	ki = Fn9710(m, bQ, 0, bP)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == bQ {
		ew = bP
		gh = c6
		ex = bQ
		goto n
	}
	goto dx
dy:
	rl = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + 16
	gi = rl
	goto m
aB:
	kw = base.B2i32(ai == -1)
	if ai == -1 {
		fw = kw
		cB = Z
		cC = aa
		cD = e
		de = ai
		goto br
	}
	gj = *(*int64)(unsafe.Add(a, uint32(c)+56))
	aj = 1000000000
	gk = base.I64_div_u_s(gj, aj)
	gl = *(*int64)(unsafe.Add(a, uint32(c)+48))
	gm = base.I64_div_u_s(gl, aj)
	gn = gk + gm
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gn
	c7 = gj - gk*aj + (gl - gm*aj)
	ey = base.I32_wrap_i64(c7)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ey
	ez = base.B2i32(uint64(c7) < uint64(aj))
	if ez == 0 {
		goto dz
	}
dA:
	aG = int32(*(*int16)(unsafe.Add(a, _consts[75])))
	if aG != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
	q = -1
d:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_s(q)
	v = q
	w = ez
	x = aa
	s = c7
	goto b
dz:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gn + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ey - 1000000000
	goto dA
dB:
	if -2 < aG {
		goto dC
	}
	switch aG&255 - 1 {
	case 0:
		eA = 200809
		goto dD
	case 1:
		goto dE
	default:
	case 3:
		goto dF
	case 5, 6:
		goto dG
	case 9:
		goto dH
	case 10:
		goto dI
	}
dC:
	eA = aG
dD:
	q = eA
	goto d
dH:
	q = 0
	goto d
dG:
	q = 1
	goto d
dI:
	q = 2147483647
	goto d
dF:
	q = 65536
	goto d
dE:
	q = 131072
	goto d
aD:
	bS = *(*int32)(unsafe.Add(a, _consts[78]))
	eB = 0
	bT = base.B2i32(bS&1 == eB)
	if bT == eB {
		goto dJ
	}
	m.StepsLeft = b - 1
	ky = Fn7945(m, bS)
	a = m.M
	b = m.StepsLeft
	bU = ky
dK:
	eC = base.B2i32(bU != ab)
	if bU != ab {
		bZ = ab
		aO = eC
		aP = bT
		bi = bh
		goto aR
	}
	kz = 18890484
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	bV = kz
	aH = eC
	aI = bT
	goto aE
dJ:
	bU = bS<<8 | 14
	goto dK
aF:
	bW = 0
	kB = m.G1
	if kB == 2 {
		goto dL
	}
	eE = bW
	eF = bW
dM:
	kI = m.G1
	if kI == 2 {
		goto dN
	}
	eG = bW
dO:
	kP = m.G1
	if kP == 0 {
		goto dP
	}
	bX = eE
	aK = eF
dQ:
	kR = m.G1
	eH = 0
	if base.B2i32(kR == eH)|base.B2i32(eG == eH) != 0 {
		goto dR
	}
dS:
	kU = m.G1
	if kU == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k4 = m.G1
	if k4 == 1 {
		f = bV
		g = aH
		h = aI
		i = e
		k = bh
		j = 6
		goto a
	}
	z = gp
	goto aG
dL:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 8
	kF = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(kF)))
	kG = *(*int32)(unsafe.Add(a, uint32(eD)))
	kH = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = kH
	eF = kG
	goto dM
dU:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = 0
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aK
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = bX
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 8
	gp = 0
	goto o
dN:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	eG = kO
	goto dO
dP:
	kQ = m.G0
	aJ = kQ - 16
	m.G0 = aJ
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 0
	bX = aJ + 8
	aK = aJ
	goto dQ
dR:
	eI = 1
	m.StepsLeft = b - 1
	kS = Fn9710(m, eI, 0, bX)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == eI {
		goto dU
	}
	goto dS
dT:
	rm = *(*int64)(unsafe.Add(a, _consts[79]))
	rn = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	m.G0 = aK + 16
	gp = rn - rm
	goto o
aH:
	eK = base.B2i32(z == -1)
	if z == -1 {
		fD = eK
		cH = aH
		cI = aI
		cJ = e
		df = z
		goto bx
	}
	c8 = 1000000000
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = c8
	gq = base.I64_div_u_s(z, c8)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gq
	ro = z - gq*c8
	*(*uint32)(unsafe.Add(a, uint32(c)+104)) = uint32(ro)
	eL = eK
	goto aI
aJ:
	aL = c + 96
	aM = c + 48
	aN = c + 80
	goto aK
aL:
	m.StepsLeft = b - 1
	k8 = Fn6610(m, aL, aM, aN, e)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		f = aL
		g = aM
		h = aN
		i = e
		k = s
		j = 7
		goto a
	}
	bY = k8
	goto aM
aN:
	m.G0 = c + 112
	m.StepsLeft = b
	return bY
aO:
	m.StepsLeft = b - 1
	Fn3996(m, K, 20)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		f = K
		g = ac
		h = ad
		i = e
		k = ak
		j = 8
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bZ
	aQ = c + 16
	goto aT
aU:
	aR = 0
	lg = m.G1
	if lg == 2 {
		goto dV
	}
	b0 = 16975872
	aS = aQ
	eM = aR
	b1 = aR
	eN = aR
dW:
	lq = m.G1
	if lq == 2 {
		goto dX
	}
	b2 = aR
dY:
	lx = m.G1
	if lx == 0 {
		goto dZ
	}
	b4 = eM
	b5 = eN
d0:
	ly = m.G1
	eP = 0
	if base.B2i32(ly == eP)|base.B2i32(b2 == eP) != 0 {
		goto d1
	}
	L = b4
d2:
	lB = m.G1
	if lB == 0 {
		goto d3
	}
	b6 = b1
d4:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(b2 == 1) != 0 {
		goto d5
	}
d6:
	lG = m.G1
	if lG == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lQ = m.G1
	if lQ == 1 {
		f = aQ
		g = aO
		h = aP
		i = e
		k = bi
		j = 9
		goto a
	}
	aT = eW
	goto aV
dV:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 20
	lk = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = *(*int32)(unsafe.Add(a, uint32(ae)))
	lm = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	b0 = ll
	aS = lp
	eM = lm
	b1 = ln
	eN = lo
	goto dW
q:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = eV
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = eU
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = b5
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 20
	eW = 0
	goto p
dX:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	b2 = lw
	goto dY
dZ:
	eO = m.G0
	b3 = eO - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = aS
	b4 = eO
	b5 = b3
	goto d0
d1:
	m.StepsLeft = b - 1
	lz = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		eT = b4
		eU = b1
		eV = 0
		goto q
	}
	L = lz
	goto d2
d3:
	eQ = L + 16
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if lC&32 != 0 {
		goto d8
	}
	eR = eQ
d9:
	b6 = eR
	goto d4
d8:
	lD = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = lD
	goto d9
d5:
	m.StepsLeft = b - 1
	Fn7445(m, L, b6, b0, aS)
	a = m.M
	b = m.StepsLeft
	eS = 1
	lF = m.G1
	if lF == eS {
		eT = L
		eU = b6
		eV = eS
		goto q
	}
	goto d6
d7:
	m.G0 = b5 + 16
	eW = L
	goto p
aW:
	lS = m.G1
	if lS == 2 {
		goto ea
	}
	aU = 28
	b7 = aT
eb:
	lZ = m.G1
	if lZ == 2 {
		goto ec
	}
	b8 = 0
ed:
	l9 = m.G1
	eY = 0
	if base.B2i32(l9 == eY)|base.B2i32(b8 == eY) != 0 {
		goto ee
	}
	b9 = aU
ef:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(b8 == 1) != 0 {
		goto eg
	}
eh:
	me = m.G1
	if me == 0 {
		goto ei
	}
ej:
	mo = m.G1
	if mo == 1 {
		f = aT
		g = aO
		h = aP
		i = e
		k = bi
		j = 10
		goto a
	}
	goto aX
ea:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 8
	lW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(eX)))
	lY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	aU = lX
	b7 = lY
	goto eb
r:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = e1
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e0
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = b7
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 8
	goto ej
ec:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	b8 = l8
	goto ed
ee:
	m.StepsLeft = b - 1
	ma = Fn4094(m, aU, b7)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		e0 = aU
		e1 = 0
		goto r
	}
	b9 = ma
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn4122(m, b9)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	md = m.G1
	if md == eZ {
		e0 = b9
		e1 = eZ
		goto r
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	e3 = 1
	m.StepsLeft = b - 1
	Fn8601(m, aV, e3, 2)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == e3 {
		f = aV
		g = ca
		h = cb
		i = cc
		k = c9
		j = 11
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	mu = *(*int32)(unsafe.Add(a, _consts[54]))
	aW = mu
	goto a5
a6:
	mw = m.G1
	if mw == 2 {
		goto ek
	}
	aX = aW
	cg = 16781503
el:
	mD = m.G1
	if mD == 2 {
		goto em
	}
	ch = 0
en:
	mK = m.G1
	e6 = 0
	if base.B2i32(mK == e6)|base.B2i32(ch == e6) != 0 {
		goto eo
	}
	ci = aX
ep:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(ch == 1) != 0 {
		goto eq
	}
er:
	mP = m.G1
	if mP == 0 {
		goto es
	}
et:
	mZ = m.G1
	if mZ == 1 {
		f = aW
		g = cd
		h = ce
		i = cf
		k = da
		j = 12
		goto a
	}
	goto a7
ek:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 8
	mA = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(e5)))
	mC = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	aX = mB
	cg = mC
	goto el
s:
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = e9
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 4
	mV = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = e8
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = cg
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 8
	goto et
em:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	ch = mJ
	goto en
eo:
	m.StepsLeft = b - 1
	mL = Fn4092(m, aX, cg)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		e8 = aX
		e9 = 0
		goto s
	}
	ci = mL
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn4122(m, ci)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	mO = m.G1
	if mO == e7 {
		e8 = ci
		e9 = e7
		goto s
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m2 = *(*int32)(unsafe.Add(a, _consts[54]))
	aY = m2
	goto bb
bc:
	m4 = m.G1
	if m4 == 2 {
		goto eu
	}
	aZ = aY
	cm = 16877298
ev:
	nb = m.G1
	if nb == 2 {
		goto ew
	}
	cn = 0
ex:
	ni = m.G1
	fd = 0
	if base.B2i32(ni == fd)|base.B2i32(cn == fd) != 0 {
		goto ey
	}
	co = aZ
ez:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(cn == 1) != 0 {
		goto eA
	}
eB:
	nn = m.G1
	if nn == 0 {
		goto eC
	}
eD:
	nx = m.G1
	if nx == 1 {
		f = aY
		g = cj
		h = ck
		i = cl
		k = db
		j = 13
		goto a
	}
	goto bd
eu:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 8
	m8 = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(fc)))
	na = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	aZ = m9
	cm = na
	goto ev
t:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = fg
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = ff
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = cm
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 8
	goto eD
ew:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	cn = nh
	goto ex
ey:
	m.StepsLeft = b - 1
	nj = Fn4092(m, aZ, cm)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		ff = aZ
		fg = 0
		goto t
	}
	co = nj
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn4122(m, co)
	a = m.M
	b = m.StepsLeft
	fe = 1
	nm = m.G1
	if nm == fe {
		ff = co
		fg = fe
		goto t
	}
	goto eB
eC:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	nA = *(*int32)(unsafe.Add(a, _consts[54]))
	a0 = nA
	goto bh
bi:
	nC = m.G1
	if nC == 2 {
		goto eE
	}
	a1 = a0
	cs = 16809183
eF:
	nJ = m.G1
	if nJ == 2 {
		goto eG
	}
	ct = 0
eH:
	nQ = m.G1
	fk = 0
	if base.B2i32(nQ == fk)|base.B2i32(ct == fk) != 0 {
		goto eI
	}
	cu = a1
eJ:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(ct == 1) != 0 {
		goto eK
	}
eL:
	nV = m.G1
	if nV == 0 {
		goto eM
	}
eN:
	n5 = m.G1
	if n5 == 1 {
		f = a0
		g = cp
		h = cq
		i = cr
		k = dc
		j = 14
		goto a
	}
	goto bj
eE:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 8
	nG = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(fj)))
	nI = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	a1 = nH
	cs = nI
	goto eF
u:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = fn
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fm
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = cs
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 8
	goto eN
eG:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	ct = nP
	goto eH
eI:
	m.StepsLeft = b - 1
	nR = Fn4092(m, a1, cs)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		fm = a1
		fn = 0
		goto u
	}
	cu = nR
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn4122(m, cu)
	a = m.M
	b = m.StepsLeft
	fl = 1
	nU = m.G1
	if nU == fl {
		fm = cu
		fn = fl
		goto u
	}
	goto eL
eM:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	n8 = *(*int32)(unsafe.Add(a, _consts[54]))
	a2 = n8
	goto bn
bo:
	oa = m.G1
	if oa == 2 {
		goto eO
	}
	a3 = a2
	cy = 16884649
eP:
	oh = m.G1
	if oh == 2 {
		goto eQ
	}
	cz = 0
eR:
	oo = m.G1
	fr = 0
	if base.B2i32(oo == fr)|base.B2i32(cz == fr) != 0 {
		goto eS
	}
	cA = a3
eT:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(cz == 1) != 0 {
		goto eU
	}
eV:
	ot = m.G1
	if ot == 0 {
		goto eW
	}
eX:
	oD = m.G1
	if oD == 1 {
		f = a2
		g = cv
		h = cw
		i = cx
		k = dd
		j = 15
		goto a
	}
	goto bp
eO:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 8
	oe = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(oe)))
	of = *(*int32)(unsafe.Add(a, uint32(fq)))
	og = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	a3 = of
	cy = og
	goto eP
v:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = fu
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = ft
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = cy
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 8
	goto eX
eQ:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	cz = on
	goto eR
eS:
	m.StepsLeft = b - 1
	op = Fn4092(m, a3, cy)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		ft = a3
		fu = 0
		goto v
	}
	cA = op
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn4122(m, cA)
	a = m.M
	b = m.StepsLeft
	fs = 1
	os = m.G1
	if os == fs {
		ft = cA
		fu = fs
		goto v
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	oG = *(*int32)(unsafe.Add(a, _consts[54]))
	a4 = oG
	goto bt
bu:
	oI = m.G1
	if oI == 2 {
		goto eY
	}
	a5 = a4
	cE = 16809183
eZ:
	oP = m.G1
	if oP == 2 {
		goto e0
	}
	cF = 0
e1:
	oW = m.G1
	fy = 0
	if base.B2i32(oW == fy)|base.B2i32(cF == fy) != 0 {
		goto e2
	}
	cG = a5
e3:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(cF == 1) != 0 {
		goto e4
	}
e5:
	o1 = m.G1
	if o1 == 0 {
		goto e6
	}
e7:
	pb = m.G1
	if pb == 1 {
		f = a4
		g = cB
		h = cC
		i = cD
		k = de
		j = 16
		goto a
	}
	goto bv
eY:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 8
	oM = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(fx)))
	oO = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	a5 = oN
	cE = oO
	goto eZ
w:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = fB
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fA
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = cE
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 8
	goto e7
e0:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	cF = oV
	goto e1
e2:
	m.StepsLeft = b - 1
	oX = Fn4092(m, a5, cE)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		fA = a5
		fB = 0
		goto w
	}
	cG = oX
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn4122(m, cG)
	a = m.M
	b = m.StepsLeft
	fz = 1
	o0 = m.G1
	if o0 == fz {
		fA = cG
		fB = fz
		goto w
	}
	goto e5
e6:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	pe = *(*int32)(unsafe.Add(a, _consts[54]))
	a6 = pe
	goto bz
bA:
	pg = m.G1
	if pg == 2 {
		goto e8
	}
	a7 = a6
	cK = 16852997
e9:
	pn = m.G1
	if pn == 2 {
		goto fa
	}
	cL = 0
fb:
	pu = m.G1
	fF = 0
	if base.B2i32(pu == fF)|base.B2i32(cL == fF) != 0 {
		goto fc
	}
	cM = a7
fd:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(cL == 1) != 0 {
		goto fe
	}
ff:
	pz = m.G1
	if pz == 0 {
		goto fg
	}
fh:
	pJ = m.G1
	if pJ == 1 {
		f = a6
		g = cH
		h = cI
		i = cJ
		k = df
		j = 17
		goto a
	}
	goto bB
e8:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 8
	pk = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(pk)))
	pl = *(*int32)(unsafe.Add(a, uint32(fE)))
	pm = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	a7 = pl
	cK = pm
	goto e9
x:
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = fI
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 4
	pF = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fH
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = cK
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 8
	goto fh
fa:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 4
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	cL = pt
	goto fb
fc:
	m.StepsLeft = b - 1
	pv = Fn4092(m, a7, cK)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		fH = a7
		fI = 0
		goto x
	}
	cM = pv
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn4122(m, cM)
	a = m.M
	b = m.StepsLeft
	fG = 1
	py = m.G1
	if py == fG {
		fH = cM
		fI = fG
		goto x
	}
	goto ff
fg:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	pM = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	a9 = pM
	goto bF
bG:
	ba = 0
	pO = m.G1
	if pO == 2 {
		goto fi
	}
	cP = 16975872
	bb = c
	fL = ba
	cQ = ba
	fM = ba
fj:
	pY = m.G1
	if pY == 2 {
		goto fk
	}
	cR = ba
fl:
	p5 = m.G1
	if p5 == 0 {
		goto fm
	}
	cT = fL
	cU = fM
fn:
	p6 = m.G1
	fO = 0
	if base.B2i32(p6 == fO)|base.B2i32(cR == fO) != 0 {
		goto fo
	}
	N = cT
fp:
	p9 = m.G1
	if p9 == 0 {
		goto fq
	}
	cV = cQ
fr:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(cR == 1) != 0 {
		goto fs
	}
ft:
	qe = m.G1
	if qe == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	qo = m.G1
	if qo == 1 {
		f = a8
		g = a9
		h = cN
		i = cO
		k = dg
		j = 18
		goto a
	}
	cW = fV
	goto bH
fi:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 20
	pS = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(pS)))
	pT = *(*int32)(unsafe.Add(a, uint32(ag)))
	pU = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	pW = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	pX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cP = pT
	bb = pX
	fL = pU
	cQ = pV
	fM = pW
	goto fj
z:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = fU
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = fS
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = fT
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cU
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 20
	fV = 0
	goto y
fk:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 4
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	cR = p4
	goto fl
fm:
	fN = m.G0
	cS = fN - 16
	m.G0 = cS
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = bb
	cT = fN
	cU = cS
	goto fn
fo:
	m.StepsLeft = b - 1
	p7 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		fS = cT
		fT = cQ
		fU = 0
		goto z
	}
	N = p7
	goto fp
fq:
	fP = N + 16
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if qa&32 != 0 {
		goto fv
	}
	fQ = fP
fw:
	cV = fQ
	goto fr
fv:
	qb = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = qb
	goto fw
fs:
	m.StepsLeft = b - 1
	Fn7445(m, N, cV, cP, bb)
	a = m.M
	b = m.StepsLeft
	fR = 1
	qd = m.G1
	if qd == fR {
		fS = N
		fT = cV
		fU = fR
		goto z
	}
	goto ft
fu:
	m.G0 = cU + 16
	fV = N
	goto y
bI:
	qq = m.G1
	if qq == 2 {
		goto fx
	}
	bc = a9
	cX = cW
fy:
	qx = m.G1
	if qx == 2 {
		goto fz
	}
	cY = 0
fA:
	qE = m.G1
	fX = 0
	if base.B2i32(qE == fX)|base.B2i32(cY == fX) != 0 {
		goto fB
	}
	cZ = bc
fC:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(cY == 1) != 0 {
		goto fD
	}
fE:
	qJ = m.G1
	if qJ == 0 {
		goto fF
	}
fG:
	qT = m.G1
	if qT == 1 {
		f = cW
		g = a9
		h = cN
		i = cO
		k = dg
		j = 19
		goto a
	}
	goto bJ
fx:
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt - 8
	qu = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(qu)))
	qv = *(*int32)(unsafe.Add(a, uint32(fW)))
	qw = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	bc = qv
	cX = qw
	goto fy
A:
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = f0
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 4
	qP = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = fZ
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = cX
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 8
	goto fG
fz:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 4
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	cY = qD
	goto fA
fB:
	m.StepsLeft = b - 1
	qF = Fn4094(m, bc, cX)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		fZ = bc
		f0 = 0
		goto A
	}
	cZ = qF
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn4122(m, cZ)
	a = m.M
	b = m.StepsLeft
	fY = 1
	qI = m.G1
	if qI == fY {
		fZ = cZ
		f0 = fY
		goto A
	}
	goto fE
fF:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, gX, gY, gZ, g0, g1, g, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, al, am, aF, aW, aX, aY, d1, d2, bW, aZ int32
	var bX, bY, a0, a1, a2, hh, hi, hj, hk, hl, hm, hn, a3, ho, hp, d3 int32
	var hq, bZ, hr, d4, d5, d6, d7, hs, b0, ht, i, a4, hu, d8, d9, ea int32
	var a5, hv, b1, b2, eb, ec, b3, a6, b4, b5, b6, hw, ed, ee, ef, eg int32
	var L, U, V, ac, ad, eh, N, ei, d, ae, af, R, W, X, Y, ej int32
	var hx, ek, hy, el, em, hz, b7, hA, b8, a7, ag, hB, a8, hC, en, aG int32
	var hD, hE, hF, hG, hH, a9, hI, hJ, hK, hL, ba, eo, ep, eq, hM, hN int32
	var hO, hP, hQ, hR, hS, er, hT, hU, b9, es, et, eu, ev, ew, hV, bb int32
	var hW, ex, bc, ey, bd, hX, ez, hY, eA, eB, eC, eD, eE, hZ, ca, cb int32
	var h0, eF, h1, h2, h3, h4, h5, h6, h7, h8, be, h9, ia, ib, ic, eG int32
	var id, ie, eH, ig, eI, eJ, bf, ih, eK, ii, eL, eM, bg, cc, eN, ij int32
	var cd, ik, il, im, in, io, ip, ce, iq, ir, is, it, iu, ah, eO, cf int32
	var bh, bi, iv, iw, eP, ix, cg, iy, an, ch, iz, bj, iA, iB, iC, iD int32
	var iE, eQ, iF, iG, eR, eS, iH, iI, iJ, iK, iL, iM, iN, eT, iO, eU int32
	var eV, eW, aH, bk, iP, ci, bl, cj, eX, eY, iQ, iR, iS, iT, iU, eZ int32
	var iV, iW, iX, iY, e0, iZ, i0, e1, i1, i2, e2, ck, i3, i4, i5, i6 int32
	var i7, i8, i9, e3, ja, jb, jc, e4, jd, cl, e5, je, e6, O, k, j int32
	var e, c, cm, f, E, P, F, G, H, I, l, Z, jf, jg, bm, jh int32
	var ji, cn, jj, e7, jk, ao, jl, e8, jm, e9, fa, co, cp, bn, bo, bp int32
	var jn, jo, jp, cq, jq, fb, fc, fd, jr, fe, ff, bq, fg, fh, cr, cs int32
	var fi, fj, fk, fl, fm, ap, js, jt, br, ju, jv, bs, aq, fn, ar, fo int32
	var jw, fp, fq, ai, bt, aI, bu, aJ, aa, jx, bv, jy, fr, jz, jA, jB int32
	var jC, jD, bw, jE, jF, jG, jH, ct, cu, aK, fs, jI, jJ, jK, jL, jM int32
	var jN, jO, ft, jP, jQ, cv, cw, jR, fu, jS, jT, fv, jU, jV, jW, jX int32
	var jY, jZ, j0, bx, j1, j2, j3, fw, j4, fx, j5, fy, fz, as, j6, by int32
	var j7, bz, bA, fA, fB, fC, fD, aL, bB, fE, j8, j9, ka, kb, cx, fF int32
	var bC, bD, bE, kc, fG, kd, ke, kf, kg, kh, bF, ki, kj, kk, kl, cy int32
	var cz, aM, fH, km, kn, ko, kp, kq, kr, ks, fI, kt, ku, cA, cB, kv int32
	var fJ, kw, kx, fK, ky, kz, kA, kB, kC, kD, kE, bG, kF, kG, kH, fL int32
	var kI, cC, kJ, fM, cD, fN, fO, fP, cE, cF, cG, fQ, cH, cI, kK, kL int32
	var fR, fS, cJ, bH, aN, cK, bI, S, bJ, kM, kN, bK, kO, fT, bL, bM int32
	var kP, cL, kQ, kR, kS, kT, kU, at, kV, kW, kX, kY, kZ, k0, cM, cN int32
	var cO, bN, fU, fV, k1, k2, k3, k4, k5, k6, k7, fW, k8, k9, cP, fX int32
	var cQ, cR, la, fY, lb, lc, fZ, ld, le, lf, lg, lh, li, lj, au, lk int32
	var ll, lm, f0, ln, f1, f2, cS, lo, lp, f3, lq, cT, cU, lr, aO, ls int32
	var lt, lu, lv, lw, aP, lx, ly, lz, lA, lB, T, bO, f4, f5, f6, lC int32
	var lD, lE, lF, lG, lH, lI, f7, lJ, cV, f8, lK, lL, lM, f9, ga, gb int32
	var gc, cW, bP, cX, cY, gd, lN, cZ, lO, lP, bQ, lQ, ge, lR, lS, gf int32
	var lT, lU, lV, lW, lX, lY, lZ, l5, l6, aQ, l7, l8, l9, gg, ma, gh int32
	var av, aw, ax, ay, aj, az, aA, aB, mb, aC, aD, aE, aR, gi, gj, ak int32
	var ab, mc, gk, gl, c0, c1, bR, md, me, mf, bS, mg, bT, c2, gm, gn int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var mh, mi, mj, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, mk, ml, mm, dz, dA, dB, dC, dD, bU, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, mn, dO, mo, mp, mq, mr, ms, gp, mt, mu int32
	var aS, gq, mv, mw, mx, my, mz, mA, mB, dP, mC, mD, gr, aT, gs, mE int32
	var mF, gt, mG, mH, mI, mJ, dQ, mK, gu, mL, mM, gv, gw, mN, mO, mP int32
	var mQ, mR, mS, gx, mT, mU, mV, mW, mX, gy, gz, gA, gB, gC, dR, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, mY, dS, mZ, m0, m1, m2, m3 int32
	var gN, m4, m5, aU, gO, m6, m7, m8, m9, na, nb, nc, dT, nd, ne, gP int32
	var aV, gQ, nf, ng, gR, nh, ni, nj, nk, dU, nl, gS, nm, nn, gT, gU int32
	var no, np, nq, nr, ns, nt, gV, nu, nv, nw, nx, ny, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, nz, nA, nB, nC int32
	var nD, nE, h, nF, nG, nH int32
	var nI, bV, dV, dW, nJ, Q, nK, nL, J, dX, dY, dZ, d0, gW, D int64
	K = 0
	gX = m.G1
	if gX == 2 {
		goto v
	}
	al = l0
	am = l1
	aF = l2
	aW = l3
	aX = l4
	aY = K
	d1 = K
	d2 = K
	bW = K
	aZ = K
	bX = K
	bY = K
	a0 = K
	a1 = K
	a2 = K
	bV = 0
w:
	hh = m.G1
	if hh == 2 {
		goto x
	}
	a3 = K
y:
	ho = m.G1
	if ho == 0 {
		goto z
	}
	i = d1
	a4 = d2
A:
	hu = m.G1
	if hu == 0 {
		goto B
	}
	b3 = aY
	a6 = a4
	b4 = bW
	b5 = bX
	b6 = bY
C:
	hw = m.G1
	if hw == 0 {
		goto D
	}
	ed = a6
	ee = aZ
	ef = a0
	eg = a1
E:
	L = al
	U = am
	V = aF
	ac = aW
	ad = aX
	eh = b3
	N = i
	ei = ed
	d = b4
	ae = a3
	af = ee
	R = b5
	W = b6
	X = ef
	Y = eg
	ej = a2
	dW = bV
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = m.G1
	if hx == 0 {
		goto G
	}
	b8 = eh
	a7 = ei
	ag = ej
H:
	hB = m.G1
	if hB == 0 {
		goto I
	}
	a8 = a7
J:
	hC = m.G1
	en = 0
	if base.B2i32(hC == en)|base.B2i32(ae == en) != 0 {
		goto K
	}
L:
	eG = a8
M:
	id = m.G1
	if id == 0 {
		goto N
	}
	Q = dW
O:
	ie = m.G1
	if ie == 0 {
		goto P
	}
	bh = b8
	bi = eG
Q:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(ae == 1) != 0 {
		goto R
	}
	cg = bi
S:
	iy = m.G1
	if iy == 0 {
		O = U
		k = V
		j = ac
		e = ad
		c = N
		cm = cg
		f = d
		E = ae
		P = af
		F = R
		G = W
		H = X
		I = Y
		l = ag
		J = Q
		Z = 1
		goto d
	}
	an = bh
	ch = cg
T:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(ae == 2) != 0 {
		goto U
	}
	cl = ch
V:
	if cl != 0 {
		goto W
	}
	e5 = 3
X:
	je = m.G1
	if je != 0 {
		goto Y
	}
	e6 = e5
Z:
	O = U
	k = V
	j = ac
	e = ad
	c = N
	cm = cl
	f = d
	E = ae
	P = af
	F = R
	G = W
	H = X
	I = Y
	l = ag
	J = Q
	Z = e6
d:
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	ao = cm
ab:
	jl = m.G1
	if ao != 0 {
		goto ac
	}
	e8 = 1
ad:
	if e8 != 0 {
		goto ae
	}
	aC = L
	aD = O
	aE = k
	aR = j
	gi = Z
	gj = ao
	ak = f
	ab = P
af:
	mc = m.G1
	if mc == 0 {
		goto ag
	}
	c1 = gi
	bR = gj
ah:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(E == 8) != 0 {
		goto ai
	}
	bS = bR
aj:
	mg = m.G1
	if mg == 0 {
		goto ak
	}
	gm = c1
	gn = ak
al:
	c3 = aC
	c4 = aD
	c5 = aE
	c6 = aR
	c7 = e
	c8 = gm
	c9 = c
	da = bS
	db = gn
	dc = E
	dd = ab
	de = F
	df = G
	dg = H
	dh = I
	di = l
	dY = J
am:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(dc == 9) != 0 {
		goto an
	}
ao:
	mj = m.G1
	if mj == 0 {
		goto ap
	}
	dj = c3
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
	dp = c9
	dq = da
	dr = db
	ds = dc
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = di
	dZ = dY
aq:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(ds == 10) != 0 {
		goto ar
	}
as:
	mm = m.G1
	if mm == 0 {
		goto at
	}
	dz = dj
	dA = dk
	dB = dl
	dC = dm
	dD = dn
	bU = do
	dE = dp
	dF = dq
	dG = dr
	dH = ds
	dI = dt
	dJ = du
	dK = dv
	dL = dw
	dM = dx
	dN = dy
	d0 = dZ
au:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(dH == 11) != 0 {
		goto av
	}
aw:
	mX = m.G1
	if mX == 0 {
		goto ax
	}
	gy = dz
	gz = dA
	gA = dB
	gB = dC
	gC = dD
	dR = bU
	gD = dE
	gE = dF
	gF = dG
	gG = dH
	gH = dI
	gI = dJ
	gJ = dK
	gK = dL
	gL = dM
	gM = dN
	gW = d0
ay:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(gG == 12) != 0 {
		goto az
	}
aA:
	ny = m.G1
	if ny == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 68
	g1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	g8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ha = *(*int32)(unsafe.Add(a, uint32(g)+36))
	nI = *(*int64)(unsafe.Add(a, uint32(g)+40))
	hb = *(*int32)(unsafe.Add(a, uint32(g)+48))
	hc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	hd = *(*int32)(unsafe.Add(a, uint32(g)+56))
	he = *(*int32)(unsafe.Add(a, uint32(g)+60))
	hf = *(*int32)(unsafe.Add(a, uint32(g)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = g2
	am = hg
	aF = g3
	aW = g4
	aX = g5
	aY = g6
	d1 = g7
	d2 = g8
	bW = g9
	aZ = ha
	bX = hb
	bY = hc
	a0 = hd
	a1 = he
	a2 = hf
	bV = nI
	goto w
a:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = C
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = B
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 68
	m.StepsLeft = b
	return 0
x:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	a3 = hn
	goto y
z:
	hp = m.G0
	d3 = hp - 80
	m.G0 = d3
	hq = m.G0
	bZ = hq - 16
	m.G0 = bZ
	hr = *(*int32)(unsafe.Add(a, _consts[80]))
	d4 = *(*int32)(unsafe.Add(a, _consts[81]))
	if d4 != 0 {
		b0 = d4
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = d5
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(d5+28)))
	if d7 == d6 {
		b0 = d6
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	b0 = hs
e:
	ht = *(*int32)(unsafe.Add(a, uint32(hr+44)))
	m.G0 = bZ + 16
	i = d3
	a4 = base.B2i32(ht == b0)
	goto A
B:
	if a4 != 0 {
		dj = al
		dk = am
		dl = aF
		dm = aW
		dn = aX
		do = aY
		dp = i
		dq = a4
		dr = bW
		ds = a3
		dt = aZ
		du = bX
		dv = bY
		dw = a0
		dx = a1
		dy = a2
		dZ = bV
		goto aq
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[81]))
	if d8 != 0 {
		b1 = aY
		b2 = d8
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d9
	ea = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(d9+28)))
	if a5 == ea {
		b1 = a5
		b2 = ea
		goto f
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	b1 = a5
	b2 = hv
f:
	eb = 1
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dV
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = dV
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = dV
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 2
	m.StepsLeft = b - 1
	ec = Fn9850(m, eb, 64)
	a = m.M
	b = m.StepsLeft
	b3 = b1
	a6 = base.B2i32(ec == 0)
	b4 = ec
	b5 = b2
	b6 = eb
	goto C
D:
	if a6 != 0 {
		c3 = al
		c4 = am
		c5 = aF
		c6 = aW
		c7 = aX
		c8 = b3
		c9 = i
		da = a6
		db = b4
		dc = a3
		dd = aZ
		de = b5
		df = b6
		dg = a0
		dh = a1
		di = a2
		dY = bV
		goto am
	}
	ed = i + 24
	ee = i + 40
	ef = al + 80
	eg = am + 8
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 10
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(d+60))) = ek
	hy = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = hy
	el = 4
	em = d + el
	hz = 18691312
	*(*int32)(unsafe.Add(a, uint32(em))) = hz
	b7 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	*(*int32)(unsafe.Add(a, uint32(b7+el))) = d
	*(*int32)(unsafe.Add(a, uint32(d+24))) = V
	*(*int32)(unsafe.Add(a, uint32(d+20))) = U
	*(*int32)(unsafe.Add(a, uint32(d+16))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = ek
	hA = *(*int32)(unsafe.Add(a, _consts[81]))
	b8 = b7
	a7 = hA
	ag = em
	goto H
I:
	if a7 != 0 {
		eG = a7
		goto M
	}
	a8 = N + 68
	goto J
K:
	aG = 0
	hD = m.G1
	if hD == 2 {
		goto aC
	}
	ba = a8
	eo = aG
	ep = aG
	eq = aG
aD:
	hM = m.G1
	if hM == 2 {
		goto aE
	}
	er = aG
aF:
	hT = m.G1
	if hT == 0 {
		goto aG
	}
	ex = aG
	bc = eo
	ey = ep
	bd = eq
aH:
	hX = m.G1
	if hX == 0 {
		goto aI
	}
	cb = ey
aJ:
	h0 = m.G1
	eF = 0
	if base.B2i32(h0 == eF)|base.B2i32(er == eF) != 0 {
		goto aK
	}
g:
	h2 = m.G1
	if h2 == 0 {
		goto aL
	}
h:
	ic = m.G1
	if ic == 1 {
		n = L
		o = U
		p = V
		q = ac
		r = ad
		s = b8
		t = N
		u = a8
		v = d
		w = af
		x = R
		y = W
		z = X
		A = Y
		B = ag
		D = dW
		C = 0
		goto a
	}
	goto L
aC:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(a9)))
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = hI
	eo = hL
	ep = hJ
	eq = hK
	goto aD
aM:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = 0
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ba
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = bc
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 16
	goto h
aE:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	er = hS
	goto aF
aG:
	hU = m.G0
	b9 = hU - 16
	m.G0 = b9
	es = *(*int32)(unsafe.Add(a, _consts[80]))
	et = *(*int32)(unsafe.Add(a, _consts[81]))
	if et != 0 {
		bb = et
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = eu
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(eu+28)))
	if ew == ev {
		bb = ev
		goto i
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bb = hV
i:
	hW = *(*int32)(unsafe.Add(a, uint32(es+44)))
	ex = base.B2i32(bb != hW)
	bc = b9
	ey = bb
	bd = es
	goto aH
aI:
	if ex == 0 {
		goto aN
	}
	eB = *(*int32)(unsafe.Add(a, _consts[81]))
	if eB != 0 {
		ca = eB
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eC
	eD = 0
	eE = *(*int32)(unsafe.Add(a, uint32(eC+28)))
	if eE == eD {
		ca = eD
		goto j
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(eE+12)))
	ca = hZ
j:
	cb = ca
	goto aJ
aN:
	ez = bd + 48
	hY = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = hY + 1
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	*(*int32)(unsafe.Add(a, uint32(ba))) = eA
	goto g
aK:
	m.StepsLeft = b - 1
	Fn9086(m, cb, bd, ba)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto aM
	}
	goto g
aL:
	m.G0 = bc + 16
	goto h
N:
	nJ = *(*int64)(unsafe.Add(a, uint32(X)))
	Q = nJ
	goto O
P:
	if W == 0 {
		goto aO
	}
	ih = *(*int32)(unsafe.Add(a, uint32(L)))
	if ih&8223 != 8194 {
		goto k
	}
	eK = *(*int32)(unsafe.Add(a, _consts[80]))
	if Q == 0 {
		goto aP
	}
	eL = eK + 8
	eM = eL
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(eM)))
	if bg == eL {
		goto aR
	}
	nL = *(*int64)(unsafe.Add(a, uint32(bg-260)))
	if nL != Q {
		eM = bg
		goto aQ
	}
	cc = bg - 268
aS:
	if cc != 0 {
		ah = cc
		goto c
	}
aR:
	eN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eN == 0 {
		goto k
	}
	ij = m.G0
	cd = ij - 16
	m.G0 = cd
	ik = *(*int32)(unsafe.Add(a, _consts[81]))
	if ik == 0 {
		goto aT
	}
aU:
	im = *(*int32)(unsafe.Add(a, uint32(eN&-65536)))
	in = *(*int32)(unsafe.Add(a, uint32(im+36)))
	io = *(*int32)(unsafe.Add(a, uint32(in+1404)))
	m.G0 = cd + 16
	ah = io
c:
	eO = 0
	cf = base.B2i32(ah != R)
	if cf == eO {
		O = U
		k = V
		j = ac
		e = ad
		c = N
		cm = cf
		f = d
		E = ae
		P = af
		F = R
		G = W
		H = X
		I = Y
		l = ag
		J = Q
		Z = eO
		goto d
	}
	if ah != 0 {
		an = ah
		ch = cf
		goto T
	}
aV:
	bh = N + 24
	bi = N + 20
	goto Q
aO:
	eH = *(*int32)(unsafe.Add(a, _consts[80]))
	if Q == 0 {
		goto aW
	}
	eI = eH + 8
	eJ = eI
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if bf == eI {
		goto aV
	}
	nK = *(*int64)(unsafe.Add(a, uint32(bf-260)))
	if nK != Q {
		eJ = bf
		goto aX
	}
	ah = bf - 268
	goto c
aW:
	ig = *(*int32)(unsafe.Add(a, uint32(eH+32)))
	ah = ig
	goto c
k:
	ip = m.G0
	ce = ip - 16
	m.G0 = ce
	iq = *(*int32)(unsafe.Add(a, _consts[81]))
	if iq == 0 {
		goto aY
	}
aZ:
	is = *(*int32)(unsafe.Add(a, uint32(L&-65536)))
	it = *(*int32)(unsafe.Add(a, uint32(is+36)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+1404)))
	m.G0 = ce + 16
	ah = iu
	goto c
aP:
	ii = *(*int32)(unsafe.Add(a, uint32(eK+32)))
	cc = ii
	goto aS
aT:
	il = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = il
	goto aU
aY:
	ir = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ir
	goto aZ
R:
	m.StepsLeft = b - 1
	iw = Fn4148(m, 3710, bh, bi)
	a = m.M
	b = m.StepsLeft
	eP = 1
	ix = m.G1
	if ix == eP {
		n = L
		o = U
		p = V
		q = ac
		r = ad
		s = bh
		t = N
		u = bi
		v = d
		w = af
		x = R
		y = W
		z = X
		A = Y
		B = ag
		D = Q
		C = eP
		goto a
	}
	cg = iw
	goto S
U:
	bj = 0
	iA = m.G1
	if iA == 2 {
		goto a0
	}
	eR = bj
	eS = bj
a1:
	iH = m.G1
	if iH == 2 {
		goto a2
	}
	eT = bj
a3:
	iO = m.G1
	if iO == 0 {
		goto a4
	}
	eW = bj
	aH = eR
	bk = eS
a5:
	iP = m.G1
	if iP == 0 {
		goto a6
	}
a7:
	i0 = m.G1
	e1 = 0
	if base.B2i32(i0 == e1)|base.B2i32(eT == e1) != 0 {
		goto a8
	}
a9:
	i2 = m.G1
	if i2 != 0 {
		goto ba
	}
	e2 = 1
bb:
	ck = e2
l:
	i3 = m.G1
	if i3 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jd = m.G1
	if jd == 1 {
		n = L
		o = U
		p = V
		q = ac
		r = ad
		s = an
		t = N
		u = ch
		v = d
		w = af
		x = R
		y = W
		z = X
		A = Y
		B = ag
		D = Q
		C = 2
		goto a
	}
	cl = e4
	goto V
a0:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 8
	iE = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(eQ)))
	iG = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = iF
	eS = iG
	goto a1
bd:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = aH
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = bk
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 8
	e4 = 0
	goto m
a2:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	eT = iN
	goto a3
a4:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, uint32(an+232)))
	eW = base.B2i32(eV == eU)
	aH = eU
	bk = eV
	goto a5
a6:
	if eW != 0 {
		ck = aH
		goto l
	}
	ci = an + 248
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ci)))
	if bl == 1 {
		ck = aH
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bl
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == bl {
		goto bf
	}
	eX = cj
bg:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eX
	if bl != cj {
		goto be
	}
	eY = *(*int32)(unsafe.Add(a, _consts[23]))
	if eY != 0 {
		goto bh
	}
bi:
	iT = *(*int32)(unsafe.Add(a, _consts[83]))
	iU = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Fn9140(m, iT, iU)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, _consts[23]))
	if eZ != 0 {
		goto bj
	}
bk:
	iY = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	e0 = iY + 16
	iZ = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = iZ | 4
	goto a7
bf:
	eX = d
	goto bg
bh:
	iQ = *(*int32)(unsafe.Add(a, uint32(eY+28)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+12)))
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(iR+320))) = uint8(iS)
	goto bi
bj:
	iV = *(*int32)(unsafe.Add(a, uint32(eZ+28)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(iW+320))) = uint8(iX)
	goto bk
a8:
	m.StepsLeft = b - 1
	Fn8082(m, bk)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto bd
	}
	goto a9
ba:
	e2 = aH
	goto bb
bc:
	e4 = ck
	goto m
W:
	e5 = 2
	goto X
Y:
	e6 = an
	goto Z
aa:
	jg = *(*int32)(unsafe.Add(a, _consts[81]))
	if jg == 0 {
		goto bl
	}
bm:
	ao = base.B2i32(Z == 3)
	goto ab
bl:
	bm = *(*int32)(unsafe.Add(a, _consts[80]))
	jh = *(*int32)(unsafe.Add(a, uint32(bm+184)))
	ji = *(*int32)(unsafe.Add(a, uint32(bm+44)))
	if jh == ji {
	}
	cn = bm + 48
	jj = *(*int32)(unsafe.Add(a, uint32(cn)))
	e7 = jj - 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = e7
	*(*int32)(unsafe.Add(a, uint32(c+68))) = e7
	jk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if jk == 0 {
		goto bn
	}
bo:
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(bm+44))) = 0
	goto bo
ac:
	e8 = jl
	goto ad
ae:
	jm = m.G1
	if jm == 0 {
		goto bp
	}
	bn = L
	bo = Z
	bp = ao
bq:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(E == 3) != 0 {
		goto br
	}
	cq = bn
bs:
	jq = m.G1
	if jq == 0 {
		fl = cq
		fm = bo
		ap = bp
		goto bt
	}
	fb = cq
	fc = bo
	fd = bp
bu:
	jr = m.G1
	if jr == 0 {
		goto bv
	}
	fi = fb
	fj = fc
	fk = fd
bw:
	fl = fi
	fm = fj
	ap = fk
bt:
	js = m.G1
	if js == 0 {
		goto bx
	}
	ai = fl
	bt = O
	aI = fm
	bu = ap
	aJ = f
	aa = P
by:
	jx = m.G1
	if jx == 0 {
		goto bz
	}
	bv = bt
bA:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(E == 4) != 0 {
		goto bB
	}
	fx = bv
bC:
	j5 = m.G1
	if j5 != 0 {
		goto bD
	}
	fy = ai - 4
bE:
	fz = fx
	as = fy
bF:
	j6 = m.G1
	if j6 != 0 {
		goto bG
	}
	by = base.B2i32(ai <= as)
bH:
	j7 = m.G1
	if j7 == 0 {
		goto bI
	}
	bz = by
	bA = k
	fA = aI
	fB = as
bJ:
	fC = ai
	fD = j
	aL = fA
	bB = fB
	fE = aJ
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = m.G1
	if j8 == 0 {
		goto bL
	}
	bC = fC
	bD = fD
	bE = fE
bM:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(E == 5) != 0 {
		goto bN
	}
	cC = bC
bO:
	kJ = m.G1
	if kJ == 0 {
		goto bP
	}
	fN = aL
	fO = bB
bQ:
	fP = cC
	cE = bz
	cF = bA
	cG = bD
	fQ = fN
	cH = fO
	cI = bE
bR:
	kK = m.G1
	if kK == 0 {
		goto bS
	}
	fS = fP
	cJ = cE
	bH = cF
	aN = cG
	cK = fQ
	bI = cH
	S = cI
	bJ = aa
bT:
	kM = m.G1
	if kM == 0 {
		goto bU
	}
	bK = fS
bV:
	kO = m.G1
	if kO == 0 {
		goto bW
	}
	bL = bK
	bM = cJ
bX:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(E == 6) != 0 {
		goto bY
	}
	f1 = bL
bZ:
	f2 = f1
	cS = bM
b0:
	lo = m.G1
	if lo == 0 {
		goto b1
	}
	cT = f2
	cU = cK
b2:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(E == 7) != 0 {
		goto b3
	}
	gh = cT
b4:
	av = gh
	aw = cS
	ax = bH
	ay = aN
	aj = cU
	az = bI
	aA = S
	aB = bJ
b:
	mb = m.G1
	if mb == 0 {
		goto b5
	}
	aC = av
	aD = aw
	aE = ax
	aR = ay
	gi = aj
	gj = az
	ak = aA
	ab = aB
	goto af
bp:
	switch Z - 1 {
	case 0:
		fb = L
		fc = Z
		fd = ao
		goto bu
	case 1:
		fS = L
		cJ = O
		bH = k
		aN = j
		cK = Z
		bI = ao
		S = f
		bJ = P
		goto bT
	default:
	}
	e9 = 4
	fa = *(*int32)(unsafe.Add(a, uint32(f+e9)))
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = co
	*(*int32)(unsafe.Add(a, uint32(co+e9))) = fa
	cp = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cp != 0 {
		goto b6
	}
b7:
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
	bn = c + 24
	bo = cp
	bp = co
	goto bq
b6:
	m.StepsLeft = b - 1
	Fn9849(m, cp)
	a = m.M
	b = m.StepsLeft
	goto b7
br:
	m.StepsLeft = b - 1
	jo = Fn6645(m, bn)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		n = bn
		o = O
		p = k
		q = j
		r = e
		s = bo
		t = c
		u = bp
		v = f
		w = P
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 3
		goto a
	}
	cq = jo
	goto bs
bv:
	fe = 4
	ff = *(*int32)(unsafe.Add(a, uint32(f+fe)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bq
	*(*int32)(unsafe.Add(a, uint32(bq+fe))) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f+48)))
	fh = 0
	cr = base.B2i32(fg == fh)
	if cr == fh {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cs != 0 {
		dz = cr
		dA = O
		dB = k
		dC = j
		dD = e
		bU = cs
		dE = c
		dF = bq
		dG = f
		dH = E
		dI = P
		dJ = F
		dK = G
		dL = H
		dM = I
		dN = l
		d0 = J
		goto au
	}
	fi = cr
	fj = cs
	fk = bq
	goto bw
b8:
	m.StepsLeft = b - 1
	Fn9849(m, fg)
	a = m.M
	b = m.StepsLeft
	goto b9
bx:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(j))) = jt
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ju = base.B2i32(e == 0)
	if e == 0 {
		av = ju
		aw = O
		ax = k
		ay = j
		aj = br
		az = ap
		aA = f
		aB = P
		goto b
	}
	jv = base.B2i32(br != 2)
	if br != 2 {
		av = jv
		aw = O
		ax = k
		ay = j
		aj = br
		az = ap
		aA = f
		aB = P
		goto b
	}
	bs = 2
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fn = base.B2i32(aq == bs)
	if aq == bs {
		av = fn
		aw = O
		ax = k
		ay = j
		aj = bs
		az = ap
		aA = aq
		aB = P
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ar
	if ar == 0 {
		goto ca
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fo&8192 != 0 {
		goto cb
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	fp = jw
cc:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ai = fp
	bt = base.B2i32(fq < 19)
	aI = fq
	bu = 0
	aJ = aq
	aa = ar
	goto by
ca:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	av = fn
	aw = O
	ax = k
	ay = j
	aj = bs
	az = ap
	aA = aq
	aB = ar
	goto b
cb:
	fp = int32(uint32(fo)>>15) & 127
	goto cc
bz:
	if bt != 0 {
		fz = bt
		as = bu
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI - 13
	bv = c + 16
	goto bA
bB:
	fr = 0
	jz = m.G1
	if jz == 2 {
		goto cd
	}
	ct = aJ
	cu = 16957695
	aK = bv
	fs = fr
ce:
	jI = m.G1
	if jI == 2 {
		goto cf
	}
	ft = fr
cg:
	jP = m.G1
	if jP == 0 {
		goto ch
	}
	cw = fs
ci:
	jR = m.G1
	fu = 0
	if base.B2i32(jR == fu)|base.B2i32(ft == fu) != 0 {
		goto cj
	}
	fv = aK
ck:
	jU = m.G1
	if jU == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j4 = m.G1
	if j4 == 1 {
		n = ai
		o = bv
		p = k
		q = j
		r = e
		s = aI
		t = c
		u = bu
		v = aJ
		w = aa
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 4
		goto a
	}
	fx = fw
	goto bC
cd:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 16
	jD = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(bw)))
	jF = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ct = jE
	cu = jF
	aK = jG
	fs = jH
	goto ce
cm:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ct
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cw
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 16
	fw = 0
	goto n
cf:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	ft = jO
	goto cg
ch:
	jQ = m.G0
	cv = jQ - 16
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = aK
	cw = cv
	goto ci
cj:
	m.StepsLeft = b - 1
	jS = Fn7440(m, ct, cu, aK)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		goto cm
	}
	fv = jS
	goto ck
cl:
	m.G0 = cw + 16
	fw = fv
	goto n
bD:
	fy = bu
	goto bE
bG:
	by = fz
	goto bH
bI:
	if by != 0 {
		fP = ai
		cE = by
		cF = k
		cG = j
		fQ = aI
		cH = as
		cI = aJ
		goto bR
	}
	bz = aa + 12
	bA = aa + 20
	fA = as << 2
	fB = ai - as
	goto bJ
bL:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if ka&32 == 0 {
		goto cn
	}
	cx = bz
co:
	fF = *(*int32)(unsafe.Add(a, uint32(aL+cx)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fF
	bC = j9
	bD = fF
	bE = cx
	goto bM
cn:
	kb = *(*int32)(unsafe.Add(a, uint32(bA)))
	cx = kb
	goto co
bN:
	fG = 0
	kd = m.G1
	if kd == 2 {
		goto cp
	}
	cy = bC
	cz = 16997743
	aM = c
	fH = fG
cq:
	km = m.G1
	if km == 2 {
		goto cr
	}
	fI = fG
cs:
	kt = m.G1
	if kt == 0 {
		goto ct
	}
	cB = fH
cu:
	kv = m.G1
	fJ = 0
	if base.B2i32(kv == fJ)|base.B2i32(fI == fJ) != 0 {
		goto cv
	}
	fK = aM
cw:
	ky = m.G1
	if ky == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kI = m.G1
	if kI == 1 {
		n = bC
		o = bz
		p = bA
		q = bD
		r = e
		s = aL
		t = c
		u = bB
		v = bE
		w = aa
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 5
		goto a
	}
	cC = fL
	goto bO
cp:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 16
	kh = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(bF)))
	kj = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	cy = ki
	cz = kj
	aM = kk
	fH = kl
	goto cq
cy:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = cy
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cB
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 16
	fL = 0
	goto o
cr:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	fI = ks
	goto cs
ct:
	ku = m.G0
	cA = ku - 16
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = aM
	cB = cA
	goto cu
cv:
	m.StepsLeft = b - 1
	kw = Fn7440(m, cy, cz, aM)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto cy
	}
	fK = kw
	goto cw
cx:
	m.G0 = cB + 16
	fL = fK
	goto o
bP:
	fM = aL + 4
	cD = bB - 1
	if cD != 0 {
		fC = cC
		fD = bD
		aL = fM
		bB = cD
		fE = bE
		goto bK
	}
	fN = fM
	fO = cD
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 68
	kL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = fR
	av = fR
	aw = cE
	ax = cF
	ay = cG
	aj = kL
	az = cH
	aA = cI
	aB = aa
	goto b
bU:
	kN = *(*int32)(unsafe.Add(a, uint32(S+60)))
	bK = base.B2i32(kN == 1)
	goto bV
bW:
	if bK != 0 {
		f2 = bK
		cS = cJ
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	fT = c + 68
	bL = fT
	bM = fT
	goto bX
bY:
	cL = 0
	kQ = m.G1
	if kQ == 2 {
		goto cz
	}
	cM = 3741
	cN = bM
	cO = 3742
	bN = bL
	fU = cL
	fV = cL
cA:
	k1 = m.G1
	if k1 == 2 {
		goto cB
	}
	fW = cL
cC:
	k8 = m.G1
	if k8 == 0 {
		goto cD
	}
	cQ = fU
	cR = fV
cE:
	la = m.G1
	fY = 0
	if base.B2i32(la == fY)|base.B2i32(fW == fY) != 0 {
		goto cF
	}
	fZ = bN
cG:
	ld = m.G1
	if ld == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ln = m.G1
	if ln == 1 {
		n = bL
		o = bM
		p = bH
		q = aN
		r = e
		s = cK
		t = c
		u = bI
		v = S
		w = bJ
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 6
		goto a
	}
	f1 = f0
	goto bZ
cz:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 24
	kU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(at)))
	kW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(at)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	cM = kV
	cN = kW
	cO = kX
	bN = kY
	fU = k0
	fV = kZ
	goto cA
cI:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(au))) = cM
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = cQ
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 24
	f0 = 0
	goto p
cB:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fW = k7
	goto cC
cD:
	k9 = m.G0
	cP = k9 - 16
	m.G0 = cP
	fX = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fX
	cQ = fX
	cR = cP
	goto cE
cF:
	m.StepsLeft = b - 1
	lb = Fn4149(m, cQ, cM, cN, cO, bN)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto cI
	}
	fZ = lb
	goto cG
cH:
	m.G0 = cR + 16
	f0 = fZ
	goto p
b1:
	lp = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = lp
	f3 = S + 28
	lq = *(*int32)(unsafe.Add(a, uint32(f3)))
	cT = f3
	cU = lq
	goto b2
b3:
	aO = 0
	ls = m.G1
	if ls == 2 {
		goto cJ
	}
	T = S
	bO = e
	f4 = aO
	f5 = aO
	f6 = aO
cK:
	lC = m.G1
	if lC == 2 {
		goto cL
	}
	f7 = aO
cM:
	lJ = m.G1
	if lJ == 0 {
		goto cN
	}
	cW = T
	bP = f4
	cX = f5
	cY = f6
	gd = aO
cO:
	lN = m.G1
	if lN == 0 {
		goto cP
	}
	cZ = cW
cQ:
	lO = m.G1
	if lO == 0 {
		goto cR
	}
	bQ = cZ
cS:
	lQ = m.G1
	ge = 0
	if base.B2i32(lQ == ge)|base.B2i32(f7 == ge) != 0 {
		goto cT
	}
	gf = bQ
cU:
	lT = m.G1
	if lT == 0 {
		goto cV
	}
q:
	lU = m.G1
	if lU == 0 {
		goto cW
	}
r:
	lV = m.G1
	if lV == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ma = m.G1
	if ma == 1 {
		n = cT
		o = cS
		p = bH
		q = aN
		r = e
		s = cU
		t = c
		u = bI
		v = S
		w = bJ
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 7
		goto a
	}
	gh = gg
	goto b4
cJ:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 20
	lw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(aP)))
	ly = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	lB = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	T = lx
	bO = lB
	f4 = ly
	f5 = lz
	f6 = lA
	goto cK
cY:
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = 0
	lY = m.G2
	lZ = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l5 + 4
	l6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = cY
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 20
	gg = 0
	goto s
cL:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	f7 = lI
	goto cM
cN:
	cV = T + 48
	f8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	lK = *(*int32)(unsafe.Add(a, uint32(T+56)))
	lL = *(*int32)(unsafe.Add(a, uint32(T+52)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(T+44))))
	f9 = 4
	ga = *(*int32)(unsafe.Add(a, uint32(T+f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	*(*int32)(unsafe.Add(a, uint32(gb+f9))) = ga
	gc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if gc != 0 {
		goto cZ
	}
c0:
	m.StepsLeft = b - 1
	Fn9849(m, T)
	a = m.M
	b = m.StepsLeft
	cW = base.B2i32(f8 == 0)
	bP = f8
	cX = lL
	cY = lM
	gd = lK
	goto cO
cZ:
	m.StepsLeft = b - 1
	Fn9849(m, gc)
	a = m.M
	b = m.StepsLeft
	goto c0
cP:
	if cW != 0 {
		goto r
	}
	cZ = base.B2i32(bO == 0)
	goto cQ
cR:
	if cZ != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	lP = Fn3575(m, gd)
	a = m.M
	b = m.StepsLeft
	bQ = lP
	goto cS
cT:
	m.StepsLeft = b - 1
	lR = Fn7546(m, bP, cX, bQ)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		goto cY
	}
	gf = lR
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(bO))) = gf
	goto q
cW:
	m.StepsLeft = b - 1
	Fn9849(m, bP)
	a = m.M
	b = m.StepsLeft
	goto r
cX:
	gg = cY & 1
	goto s
b5:
	m.G0 = c + 80
	m.StepsLeft = b
	return aj
ag:
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	gl = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	*(*int32)(unsafe.Add(a, uint32(gl+4))) = gk
	c0 = *(*int32)(unsafe.Add(a, uint32(ak+48)))
	if c0 != 0 {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	Fn9849(m, ak)
	a = m.M
	b = m.StepsLeft
	c1 = c0
	bR = c + 20
	goto ah
c1:
	m.StepsLeft = b - 1
	Fn9849(m, c0)
	a = m.M
	b = m.StepsLeft
	goto c2
ai:
	m.StepsLeft = b - 1
	me = Fn4148(m, 3743, 2, bR)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		n = aC
		o = aD
		p = aE
		q = aR
		r = e
		s = c1
		t = c
		u = bR
		v = ak
		w = ab
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 8
		goto a
	}
	bS = me
	goto aj
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bT != 0 {
		gy = aC
		gz = aD
		gA = aE
		gB = aR
		gC = e
		dR = bT
		gD = c
		gE = bS
		gF = ak
		gG = E
		gH = ab
		gI = F
		gJ = G
		gK = H
		gL = I
		gM = l
		gW = J
		goto ay
	}
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = dX
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = dX
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	m.StepsLeft = b - 1
	c2 = Fn9850(m, 1, 64)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		L = aC
		U = aD
		V = aE
		ac = aR
		ad = e
		eh = bT
		N = c
		ei = bS
		d = c2
		ae = E
		af = ab
		R = F
		W = G
		X = H
		Y = I
		ej = l
		dW = J
		goto F
	}
	gm = bT
	gn = c2
	goto al
an:
	m.StepsLeft = b - 1
	Fn4013(m, 16778769, 0)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		n = c3
		o = c4
		p = c5
		q = c6
		r = c7
		s = c8
		t = c9
		u = da
		v = db
		w = dd
		x = de
		y = df
		z = dg
		A = dh
		B = di
		D = dY
		C = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn4013(m, 16893881, 0)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		n = dj
		o = dk
		p = dl
		q = dm
		r = dn
		s = do
		t = dp
		u = dq
		v = dr
		w = dt
		x = du
		y = dv
		z = dw
		A = dx
		B = dy
		D = dZ
		C = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dO = 0
	mo = m.G1
	if mo == 2 {
		goto c3
	}
	aS = bU
	gq = dO
c4:
	mv = m.G1
	if mv == 2 {
		goto c5
	}
	dP = dO
c6:
	mC = m.G1
	if mC == 0 {
		goto c7
	}
	aT = gq
	gs = dO
c8:
	mE = m.G1
	if mE == 0 {
		goto c9
	}
da:
	mF = m.G1
	gt = 0
	if base.B2i32(mF == gt)|base.B2i32(dP == gt) != 0 {
		goto db
	}
dc:
	mH = m.G1
	if mH == 0 {
		goto dd
	}
de:
	mI = m.G1
	if mI == 0 {
		goto df
	}
	dQ = aT
dg:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(dP == 1) != 0 {
		goto dh
	}
di:
	mM = m.G1
	if mM == 0 {
		goto dj
	}
dk:
	mW = m.G1
	if mW == 1 {
		n = dz
		o = dA
		p = dB
		q = dC
		r = dD
		s = bU
		t = dE
		u = dF
		v = dG
		w = dI
		x = dJ
		y = dK
		z = dL
		A = dM
		B = dN
		D = d0
		C = 11
		goto a
	}
	goto aw
c3:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 8
	ms = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(gp)))
	mu = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	aS = mt
	gq = mu
	goto c4
t:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = gw
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = aS
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = gv
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 8
	goto dk
c5:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	dP = mB
	goto c6
c7:
	mD = m.G0
	gr = mD - 16
	m.G0 = gr
	aT = gr
	gs = base.B2i32(4294967287 < uint32(aS-9))
	goto c8
c9:
	if gs != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	goto da
db:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, aT)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		gv = aT
		gw = 0
		goto t
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.StepsLeft = b - 1
	mJ = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	dQ = mJ
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn4142(m, dQ, aS)
	a = m.M
	b = m.StepsLeft
	gu = 1
	mL = m.G1
	if mL == gu {
		gv = dQ
		gw = gu
		goto t
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dS = 0
	mZ = m.G1
	if mZ == 2 {
		goto dl
	}
	aU = dR
	gO = dS
dm:
	m6 = m.G1
	if m6 == 2 {
		goto dn
	}
	dT = dS
do:
	nd = m.G1
	if nd == 0 {
		goto dp
	}
	aV = gO
	gQ = dS
dq:
	nf = m.G1
	if nf == 0 {
		goto dr
	}
ds:
	ng = m.G1
	gR = 0
	if base.B2i32(ng == gR)|base.B2i32(dT == gR) != 0 {
		goto dt
	}
du:
	ni = m.G1
	if ni == 0 {
		goto dv
	}
dw:
	nj = m.G1
	if nj == 0 {
		goto dx
	}
	dU = aV
dy:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(dT == 1) != 0 {
		goto dz
	}
dA:
	nn = m.G1
	if nn == 0 {
		goto dB
	}
dC:
	nx = m.G1
	if nx == 1 {
		n = gy
		o = gz
		p = gA
		q = gB
		r = gC
		s = dR
		t = gD
		u = gE
		v = gF
		w = gH
		x = gI
		y = gJ
		z = gK
		A = gL
		B = gM
		D = gW
		C = 12
		goto a
	}
	goto aA
dl:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 8
	m3 = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(gN)))
	m5 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	aU = m4
	gO = m5
	goto dm
u:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = gU
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = aU
	*(*int32)(unsafe.Add(a, uint32(gV)+4)) = gT
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 8
	goto dC
dn:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	dT = nc
	goto do
dp:
	ne = m.G0
	gP = ne - 16
	m.G0 = gP
	aV = gP
	gQ = base.B2i32(4294967287 < uint32(aU-9))
	goto dq
dr:
	if gQ != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, aV)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		gT = aV
		gU = 0
		goto u
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.StepsLeft = b - 1
	nk = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	dU = nk
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn4142(m, dU, aU)
	a = m.M
	b = m.StepsLeft
	gS = 1
	nm = m.G1
	if nm == gS {
		gT = dU
		gU = gS
		goto u
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fN, fO, fP, fQ, fR, c, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var aL, bR, bS, br, bT, dk, dl, cF, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, gh, gi, gj, gk, gl, gm, gn int32
	var al, gp, gq, dD, dE, dF, dG, dH, gr, cG, dI, J, am, a8, gs, dJ int32
	var gt, gu, dK, y, dL, an, o, ao, dM, cH, cI, cJ, cK, dN, cL, aM int32
	var a9, ba, Z, bb, bc, K, gv, dO, gw, aa, cM, gx, dP, dQ, gy, dR int32
	var gz, gA, aN, bU, aO, r, bs, bV, gB, dS, dT, gC, gD, bd, gE, bW int32
	var gF, gG, gH, bX, bY, gI, cN, gJ, gK, dU, gL, dV, dW, dX, dY, ab int32
	var cO, bZ, gM, dZ, d0, cP, gN, d1, d2, d3, d4, ac, B, ad, L, N int32
	var O, P, C, D, ae, E, F, gO, gP, gQ, gR, b0, g, f, gS, d5 int32
	var d6, cQ, cR, d7, d8, d9, gT, ea, eb, ec, af, z, h, ed, p, s int32
	var q, ee, t, i, ef, gU, gV, cS, b1, gW, eg, b2, eh, gX, ei, gY int32
	var gZ, b3, b4, g0, g1, g2, bt, g3, ej, g4, ek, g5, el, em, en, eo int32
	var ep, bu, eq, g6, er, b5, es, b6, et, cT, cU, eu, cV, g7, b7, be int32
	var Q, aP, g8, ev, cW, b8, cX, b9, ca, cb, cc, cd, ce, cf, g9, ha int32
	var hb, bf, hc, ew, ex, hd, ey, ez, bv, bg, ap, aQ, bh, aR, bi, bj int32
	var bk, bl, he, cg, hf, eA, cY, ch, hg, eB, eC, hh, hi, eD, hj, cZ int32
	var c0, c1, hk, eE, eF, j, c2, bw, eG, eH, bm, ci, R, cj, ck, G int32
	var cl, cm, hl, bx, c3, eI, hm, eJ, eK, A, aq, ag, ah, S, ai, T int32
	var U, V, W, X, hn, cn, ho, eL, by, co, hp, eM, eN, eO, hq, eP int32
	var H, eQ, eR, eS, k, l, u, w, v, I, eT, x, eU, hr, hs, c4 int32
	var cp, ht, eV, c5, eW, eX, hu, hv, cq, cr, hw, hx, hy, bz, hz, eY int32
	var hA, eZ, hB, e0, e1, e2, e3, e4, bA, e5, hC, e6, cs, e7, ct, e8 int32
	var c6, c7, c8, c9, hD, cu, cv, cw, bB, hE, e9, bn, fa, bC, bD, hF int32
	var cx, fb, da, bE, db, ar, as, at, au, av, aw, hG, bF, hH, hI, hJ int32
	var n, hK, cy, fc, hL, fd, dc, dd, hM, bG, bo, hN, hO, hP, hQ, cz int32
	var fe, ff, bH, aj, cA, fg, hR, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var bI, Y, bp, bJ, bq, bK, bL, bM, bN, bO, bP, bQ, hS, fq, cB, de int32
	var hT, hU, df, fr, dg, hV, fs, ft, cC, dh, fu, cD, fv, hW, di, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, ax, ay, az int32
	var ak, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, hX, dj, fK, hY int32
	var fL, hZ, fM, cE, h0, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, h1, h2, h3, h4, h5, h6, d, h7, h8, h9 int32
	e = 0
	fN = m.G1
	if fN == 2 {
		goto m
	}
	aL = l0
	bR = l1
	bS = l2
	br = l3
	bT = l4
	dk = e
	dl = e
	cF = e
	dm = e
	dn = e
	do = e
	dp = e
	dq = e
	dr = e
	ds = e
	dt = e
	du = e
	dv = e
	dw = e
	dx = e
	dy = e
	dz = e
	dA = e
	dB = e
	dC = e
n:
	gh = m.G1
	if gh == 2 {
		goto o
	}
	al = e
p:
	gp = m.G1
	if gp == 0 {
		goto q
	}
	cG = dk
	dI = dr
	J = dv
	am = dx
	a8 = dz
r:
	gs = m.G1
	if gs == 0 {
		goto s
	}
	dK = cG
	y = du
	dL = dw
	an = dy
t:
	o = aL
	ao = dK
	dM = dl
	cH = cF
	cI = dm
	cJ = dn
	cK = do
	dN = dp
	cL = dq
	aM = dI
	a9 = ds
	ba = dt
	Z = dL
	bb = dA
	bc = dB
	K = dC
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = m.G1
	if gv == 0 {
		goto v
	}
	aa = dM
	cM = dN
w:
	gx = m.G1
	if gx == 0 {
		goto x
	}
	aN = cH
	bU = cI
	aO = cJ
	r = cK
	bs = cM
	bV = cL
y:
	gB = m.G1
	dS = 0
	if base.B2i32(gB == dS)|base.B2i32(al == dS) != 0 {
		goto z
	}
	bd = bU
A:
	gE = m.G1
	if gE != 0 {
		goto B
	}
	bW = base.B2i32(bS == 0)
C:
	gF = m.G1
	if gF == 0 {
		goto D
	}
	bX = bd
	bY = bW
E:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(al == 1) != 0 {
		goto F
	}
	dU = bX
G:
	gL = m.G1
	if gL == 0 {
		goto H
	}
	dX = aO
	dY = bY
I:
	ab = dU
	cO = dX
	bZ = dY
i:
	gM = m.G1
	if gM == 0 {
		goto J
	}
	d0 = cO
	cP = bs
K:
	gN = m.G1
	if gN|cP == 0 {
		goto L
	}
	d3 = d0
	d4 = cP
M:
	ac = ao
	B = aa
	ad = aN
	L = d3
	N = d4
	O = bZ
	P = aM
	C = a9
	D = ba
	ae = Z
	E = bb
	F = bc
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = m.G1
	if gO == 0 {
		goto N
	}
	b0 = ac
	g = ad
	f = ae
O:
	gS = m.G1
	if gS == 0 {
		goto P
	}
	eb = b0
	ec = B
	af = L
	z = N
	h = O
	ed = P
	p = D
	s = E
	q = F
Q:
	ee = eb
	t = ec
	i = ed
	ef = C
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = m.G1
	if gU == 0 {
		goto S
	}
	cS = ee
	b1 = ef
T:
	gW = m.G1
	if gW == 0 {
		goto U
	}
	b3 = cS
	b4 = b1
V:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(al == 2) != 0 {
		goto W
	}
	bt = b3
X:
	g3 = m.G1
	if g3 == 0 {
		goto Y
	}
	eo = bt
	ep = b4
Z:
	bu = eo
	eq = ep
aa:
	g6 = m.G1
	if g6 == 0 {
		goto ab
	}
	cT = bu
	cU = t
	eu = i
	cV = eq
ac:
	g7 = m.G1
	if g7 == 0 {
		goto ad
	}
	b7 = cT
	be = cU
	Q = eu
	aP = cV
j:
	g8 = m.G1
	if g8 == 0 {
		goto ae
	}
	cW = b7
	b8 = be
	cX = af
	b9 = z
	ca = h
	cb = Q
	cc = aP
	cd = p
	ce = s
	cf = q
af:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(al == 3) != 0 {
		goto ag
	}
	bf = cX
ah:
	hc = m.G1
	if hc == 0 {
		goto ai
	}
	ex = cW
aj:
	hd = m.G1
	if hd == 0 {
		goto ak
	}
	ey = b9
	ez = cb
al:
	bv = ex
	bg = b8
	ap = bf
	aQ = ey
	bh = ca
	aR = ez
	bi = cc
	bj = cd
	bk = ce
	bl = cf
e:
	he = m.G1
	if he != 0 {
		goto am
	}
	cg = base.B2i32(bT == 0)
an:
	hf = m.G1
	if hf == 0 {
		goto ao
	}
	cY = cg
	ch = g
ap:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(al == 4) != 0 {
		goto aq
	}
	eD = o
ar:
	hj = m.G1
	if hj == 0 {
		cE = ch
		goto g
	}
	cZ = eD
	c0 = cY
	c1 = ch
k:
	hk = m.G1
	if hk == 0 {
		goto as
	}
	eE = c0
	eF = bg
at:
	j = cZ
	c2 = eE
	bw = eF
	eG = c1
	eH = ap
	bm = aQ
	ci = bh
	R = aR
	cj = bi
	ck = bj
	G = f
	cl = bk
	cm = bl
au:
	hl = m.G1
	if hl == 0 {
		goto av
	}
	eJ = c2
	eK = eG
	A = eH
aw:
	aq = eJ
	ag = bw
	ah = eK
	S = ab
	ai = ci
	T = cj
	U = ck
	V = cl
	W = cm
	X = K
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = m.G1
	if hn != 0 {
		goto ax
	}
	cn = base.B2i32(bm == 0)
ay:
	ho = m.G1
	if ho == 0 {
		goto az
	}
	H = cn
	eQ = ag
	eR = ah
	eS = S
	k = ai
	l = T
	u = V
	w = W
	v = X
aA:
	I = eQ
	eT = eR
	x = eS
	eU = U
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = m.G1
	if hr == 0 {
		goto aC
	}
	c4 = eT
	cp = eU
aD:
	ht = m.G1
	if ht == 0 {
		goto aE
	}
	cq = c4
	cr = cp
aF:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(al == 5) != 0 {
		goto aG
	}
	bz = cq
aH:
	hz = m.G1
	if hz == 0 {
		goto aI
	}
	e3 = bz
	e4 = cr
aJ:
	bA = e3
	e5 = e4
aK:
	hC = m.G1
	if hC == 0 {
		goto aL
	}
	c6 = I
	c7 = bA
	c8 = x
	c9 = e5
aM:
	hD = m.G1
	if hD == 0 {
		goto aN
	}
	cu = c6
	cv = c7
	cw = c8
	bB = c9
l:
	hE = m.G1
	if bB != 0 {
		goto aO
	}
	e9 = 1
aP:
	if e9 == 0 {
		aq = H
		ag = cu
		ah = cv
		S = cw
		ai = k
		T = l
		U = bB
		V = u
		W = w
		X = v
		goto b
	}
	bn = cu
	fa = cv
	bC = cw
	bD = bB
aQ:
	hF = m.G1
	if hF == 0 {
		goto aR
	}
	fb = H
	da = bn
	bE = fa
	db = bC
	ar = k
	as = l
	at = bD
	au = u
	av = w
	aw = v
aS:
	hG = m.G1
	if hG != 0 {
		goto aT
	}
	bF = 0
aU:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(al == 6) != 0 {
		goto aV
	}
	n = db
aW:
	hK = m.G1
	if hK == 0 {
		goto aX
	}
	fc = da
aY:
	hL = m.G1
	if hL == 0 {
		goto aZ
	}
	fl = bF
	fm = fc
	fn = bE
	fo = A
	fp = r
a0:
	bI = fl
	Y = fm
	bp = fn
	bJ = n
	bq = fo
	bK = fp
	bL = ar
	bM = as
	bN = at
	bO = au
	bP = av
	bQ = aw
f:
	hS = m.G1
	if hS == 0 {
		goto a1
	}
	fE = bI
	fF = Y
	fG = bp
	fH = bJ
	fI = bq
	fJ = bK
a2:
	ax = j
	ay = fE
	az = fF
	ak = fG
	aA = fH
	aB = fI
	aC = fJ
	aD = bL
	aE = R
	aF = bM
	aG = bN
	aH = G
	aI = bO
	aJ = bP
	aK = bQ
c:
	hX = m.G1
	if hX == 0 {
		goto a3
	}
a4:
	fL = ak
a5:
	hZ = m.G1
	if hZ != 0 {
		goto a6
	}
	fM = 0
a7:
	cE = fM
g:
	h0 = m.G1
	if h0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 100
	fR = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+96))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = fS
	bR = gg
	bS = fT
	br = fU
	bT = fV
	dk = fW
	dl = fX
	cF = fY
	dm = fZ
	dn = f0
	do = f1
	dp = f2
	dq = f3
	dr = f4
	ds = f5
	dt = f6
	du = f7
	dv = f8
	dw = f9
	dx = ga
	dy = gb
	dz = gc
	dA = gd
	dB = ge
	dC = gf
	goto n
d:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = a7
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = a6
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 100
	m.StepsLeft = b
	return 0
o:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	al = gn
	goto p
q:
	gq = m.G0
	dD = 16
	dE = gq - dD
	m.G0 = dE
	dF = aL + 4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = aL + dD
	gr = *(*int32)(unsafe.Add(a, uint32(dH)))
	cG = base.B2i32(uint32(gr) <= uint32(dG))
	dI = dG
	J = dE
	am = dH
	a8 = dF
	goto r
s:
	if cG != 0 {
		fL = cF
		goto a5
	}
	dJ = aL + 20
	gt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	dK = base.B2i32(uint32(gu) < 5)
	y = dJ
	dL = gt
	an = aL + 3
	goto t
v:
	dO = Z + aM*12
	gw = *(*int32)(unsafe.Add(a, uint32(dO)))
	aa = dO
	cM = base.B2i32(gw == -1)
	goto w
x:
	if cM != 0 {
		ax = o
		ay = ao
		az = aa
		ak = cH
		aA = cI
		aB = cJ
		aC = cK
		aD = cL
		aE = aM
		aF = a9
		aG = ba
		aH = Z
		aI = bb
		aJ = bc
		aK = K
		goto c
	}
	dP = aa + 4
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = dQ
	gy = *(*int32)(unsafe.Add(a, uint32(aa)))
	dR = aa + 8
	gz = *(*int32)(unsafe.Add(a, uint32(dR)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	aN = dR
	bU = dQ
	aO = dP
	r = gy
	bs = gA
	bV = gz
	goto y
z:
	dT = 0
	m.StepsLeft = b - 1
	gC = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, bV, br, dT)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		aS = o
		aT = ao
		aU = aa
		aV = aN
		aW = bU
		aX = aO
		aY = bs
		aZ = bV
		a0 = aM
		a1 = a9
		a2 = ba
		a3 = Z
		a4 = bb
		a5 = bc
		a6 = K
		a7 = dT
		goto d
	}
	bd = gC
	goto A
B:
	bW = bV
	goto C
D:
	if bW != 0 {
		ab = bd
		cO = aO
		bZ = bW
		goto i
	}
	gG = base.B2i32(bd != 4)
	if bd != 4 {
		ab = bd
		cO = aO
		bZ = gG
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gH
	bX = J + 12
	bY = J + 8
	goto E
F:
	cN = 1
	m.StepsLeft = b - 1
	gJ = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, bX, bY, br, cN)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == cN {
		aS = o
		aT = ao
		aU = aa
		aV = aN
		aW = bX
		aX = aO
		aY = bs
		aZ = bY
		a0 = aM
		a1 = a9
		a2 = ba
		a3 = Z
		a4 = bb
		a5 = bc
		a6 = K
		a7 = cN
		goto d
	}
	dU = gJ
	goto G
H:
	dV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(aO))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW
	dX = dW
	dY = dV
	goto I
J:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	d0 = dZ
	cP = base.B2i32(dZ != bs&255)
	goto K
L:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	d2 = base.B2i32(Z == d1)
	if Z == d1 {
		j = o
		c2 = ao
		bw = aa
		eG = aN
		eH = d2
		bm = ao
		ci = bZ
		R = aM
		cj = a9
		ck = ba
		G = Z
		cl = bb
		cm = bc
		goto au
	}
	d3 = d2
	d4 = ao
	goto M
N:
	gP = *(*int32)(unsafe.Add(a, uint32(y)))
	gQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	b0 = base.B2i32(4 < uint32(gR))
	g = gQ
	f = gP
	goto O
P:
	if b0 != 0 {
		cW = b0
		b8 = B
		cX = L
		b9 = N
		ca = O
		cb = P
		cc = C
		cd = D
		ce = E
		cf = F
		goto af
	}
	d5 = -1
	d6 = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	d7 = base.B2i32(uint32(cQ) < uint32(cR))
	if d7 != 0 {
		d8 = 12
		d9 = o + d8
		gT = *(*int32)(unsafe.Add(a, uint32(d9)))
		ea = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
		eb = ea
		ec = f + cQ*d8
		af = d5
		z = d6
		h = cR
		ed = cQ
		p = ea
		s = d9
		q = gT
		goto Q
	}
	bv = d7
	bg = B
	ap = d5
	aQ = d6
	bh = cR
	aR = -1
	bi = C
	bj = D
	bk = E
	bl = F
	goto e
S:
	gV = *(*int32)(unsafe.Add(a, uint32(t)))
	cS = 0
	b1 = base.B2i32(r != gV)
	goto T
U:
	if b1 != 0 {
		bu = cS
		eq = b1
		goto aa
	}
	eg = *(*int32)(unsafe.Add(a, uint32(t+4)))
	b2 = base.B2i32(g != eg)
	if b2 != 0 {
		gY = *(*int32)(unsafe.Add(a, uint32(o+8)))
		gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
		b3 = eg
		b4 = gZ
		goto V
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	gX = base.B2i32(f != eh)
	if f != eh {
		ac = gX
		B = t
		ad = g
		L = af
		N = z
		O = h
		P = i
		C = b2
		D = p
		ae = f
		E = s
		F = q
		goto a
	}
	ei = base.B2i32(i == -2)
	if i == -2 {
		ac = ei
		B = t
		ad = g
		L = i
		N = z
		O = h
		P = i
		C = b2
		D = p
		ae = f
		E = s
		F = q
		goto a
	}
	bv = ei
	bg = t
	ap = i
	aQ = z
	bh = h
	aR = i
	bi = b2
	bj = p
	bk = s
	bl = q
	goto e
W:
	m.StepsLeft = b - 1
	g1 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, g, b3)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		aS = o
		aT = b3
		aU = t
		aV = g
		aW = ab
		aX = af
		aY = z
		aZ = h
		a0 = i
		a1 = b4
		a2 = p
		a3 = f
		a4 = s
		a5 = q
		a6 = K
		a7 = 2
		goto d
	}
	bt = g1
	goto X
Y:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	g4 = base.B2i32(p != ej)
	if p != ej {
		ac = bt
		B = t
		ad = g
		L = af
		N = z
		O = h
		P = i
		C = g4
		D = p
		ae = f
		E = s
		F = q
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(am)))
	g5 = base.B2i32(h != ek)
	if h != ek {
		ac = bt
		B = t
		ad = g
		L = af
		N = z
		O = h
		P = i
		C = g5
		D = p
		ae = f
		E = s
		F = q
		goto a
	}
	el = base.B2i32(bt == 0)
	em = *(*int32)(unsafe.Add(a, uint32(s)))
	en = base.B2i32(q != em)
	if q != em {
		ac = el
		B = t
		ad = g
		L = af
		N = z
		O = h
		P = i
		C = en
		D = p
		ae = f
		E = s
		F = q
		goto a
	}
	eo = el
	ep = en
	goto Z
ab:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	b5 = base.B2i32(f != er)
	if f != er {
		b7 = bu
		be = t
		Q = i
		aP = b5
		goto j
	}
	if bu != 0 {
		b7 = bu
		be = t
		Q = i
		aP = b5
		goto j
	}
	es = t + 12
	b6 = i + 1
	et = base.B2i32(h != b6)
	if h != b6 {
		ee = et
		t = es
		i = b6
		ef = b5
		goto R
	}
	cT = et
	cU = es
	eu = b6
	cV = b5
	goto ac
ad:
	bv = cT
	bg = cU
	ap = af
	aQ = 1
	bh = h
	aR = -1
	bi = cV
	bj = p
	bk = s
	bl = q
	goto e
ae:
	if aP != 0 {
		ac = b7
		B = be
		ad = g
		L = af
		N = z
		O = h
		P = Q
		C = aP
		D = p
		ae = f
		E = s
		F = q
		goto a
	}
	ev = base.B2i32(Q == -2)
	if Q == -2 {
		ac = ev
		B = be
		ad = g
		L = Q
		N = z
		O = h
		P = Q
		C = aP
		D = p
		ae = f
		E = s
		F = q
		goto a
	}
	bv = ev
	bg = be
	ap = Q
	aQ = z
	bh = h
	aR = Q
	bi = aP
	bj = p
	bk = s
	bl = q
	goto e
ag:
	m.StepsLeft = b - 1
	ha = Fn7465(m, o, r, g)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		aS = o
		aT = cW
		aU = b8
		aV = g
		aW = ab
		aX = cX
		aY = b9
		aZ = ca
		a0 = cb
		a1 = cc
		a2 = cd
		a3 = f
		a4 = ce
		a5 = cf
		a6 = K
		a7 = 3
		goto d
	}
	bf = ha
	goto ah
ai:
	ew = base.B2i32(bf == -2)
	if bf == -2 {
		ac = ew
		B = b8
		ad = g
		L = bf
		N = b9
		O = ca
		P = cb
		C = cc
		D = cd
		ae = f
		E = ce
		F = cf
		goto a
	}
	ex = ew
	goto aj
ak:
	ey = 0
	ez = bf - 2
	goto al
am:
	cg = bv
	goto an
ao:
	if cg != 0 {
		cZ = o
		c0 = cg
		c1 = g
		goto k
	}
	eA = base.B2i32(ap != -1)
	if ap != -1 {
		cZ = o
		c0 = eA
		c1 = g
		goto k
	}
	cY = eA
	ch = 1
	goto ap
aq:
	eB = 0
	eC = 1
	m.StepsLeft = b - 1
	hh = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, eB, eB, br, eC)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == eC {
		aS = o
		aT = cY
		aU = bg
		aV = ch
		aW = ab
		aX = ap
		aY = aQ
		aZ = bh
		a0 = aR
		a1 = bi
		a2 = bj
		a3 = f
		a4 = bk
		a5 = bl
		a6 = K
		a7 = 4
		goto d
	}
	eD = hh
	goto ar
as:
	eE = aQ
	eF = f + aR*12
	goto at
av:
	bx = 0
	c3 = ab - 1
	switch c3 {
	case 0:
		cE = bx
		goto g
	case 1:
	case 2:
		goto a9
	default:
		ax = j
		ay = c2
		az = bw
		ak = bx
		aA = ab
		aB = c3
		aC = r
		aD = ci
		aE = R
		aF = cj
		aG = ck
		aH = G
		aI = cl
		aJ = cm
		aK = K
		goto c
	}
	eI = bw + 4
	hm = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = eI
	eK = bx
	A = hm
	goto aw
a9:
	if bT != 0 {
		ax = j
		ay = bm
		az = bw
		ak = bx
		aA = ab
		aB = c3
		aC = r
		aD = ci
		aE = R
		aF = cj
		aG = ck
		aH = G
		aI = cl
		aJ = cm
		aK = K
		goto c
	}
	cE = bx
	goto g
ax:
	cn = aq
	goto ay
az:
	if cn != 0 {
		fb = cn
		da = ag
		bE = ah
		db = S
		ar = ai
		as = T
		at = U
		au = V
		av = W
		aw = X
		goto aS
	}
	eL = 1
	by = *(*int32)(unsafe.Add(a, uint32(a8)))
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	hp = base.B2i32(uint32(co) <= uint32(by))
	if uint32(co) <= uint32(by) {
		ax = j
		ay = eL
		az = by
		ak = hp
		aA = S
		aB = A
		aC = r
		aD = co
		aE = R
		aF = T
		aG = U
		aH = G
		aI = V
		aJ = W
		aK = X
		goto c
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	eN = 12
	eO = j + eN
	hq = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(y)))
	H = eL
	eQ = by
	eR = eM
	eS = eP + by*eN
	k = co
	l = eP
	u = eM
	w = eO
	v = hq
	goto aA
aC:
	hs = *(*int32)(unsafe.Add(a, uint32(x)))
	c4 = 0
	cp = base.B2i32(r != hs)
	goto aD
aE:
	if cp != 0 {
		bA = c4
		e5 = cp
		goto aK
	}
	eV = *(*int32)(unsafe.Add(a, uint32(x+4)))
	c5 = base.B2i32(eV != A)
	if c5 != 0 {
		hu = *(*int32)(unsafe.Add(a, uint32(j+8)))
		hv = *(*int32)(unsafe.Add(a, uint32(hu)))
		cq = eV
		cr = hv
		goto aF
	}
	eW = *(*int32)(unsafe.Add(a, uint32(y)))
	eX = base.B2i32(l != eW)
	if l != eW {
		aq = H
		ag = I
		ah = eX
		S = x
		ai = k
		T = l
		U = c5
		V = u
		W = w
		X = v
		goto b
	}
	bn = I
	fa = eX
	bC = x
	bD = c5
	goto aQ
aG:
	m.StepsLeft = b - 1
	hx = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, A, cq)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		aS = j
		aT = H
		aU = I
		aV = cq
		aW = x
		aX = A
		aY = bm
		aZ = k
		a0 = R
		a1 = l
		a2 = cr
		a3 = G
		a4 = u
		a5 = w
		a6 = v
		a7 = 5
		goto d
	}
	bz = hx
	goto aH
aI:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	hA = base.B2i32(u != eY)
	if u != eY {
		aq = H
		ag = I
		ah = bz
		S = x
		ai = k
		T = l
		U = hA
		V = u
		W = w
		X = v
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(am)))
	hB = base.B2i32(k != eZ)
	if k != eZ {
		aq = H
		ag = I
		ah = bz
		S = x
		ai = k
		T = l
		U = hB
		V = u
		W = w
		X = v
		goto b
	}
	e0 = base.B2i32(bz == 0)
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	e2 = base.B2i32(v != e1)
	if v != e1 {
		aq = H
		ag = I
		ah = e0
		S = x
		ai = k
		T = l
		U = e2
		V = u
		W = w
		X = v
		goto b
	}
	e3 = e0
	e4 = e2
	goto aJ
aL:
	e6 = *(*int32)(unsafe.Add(a, uint32(y)))
	cs = base.B2i32(e6 != l)
	if e6 != l {
		cu = I
		cv = bA
		cw = x
		bB = cs
		goto l
	}
	if bA != 0 {
		cu = I
		cv = bA
		cw = x
		bB = cs
		goto l
	}
	e7 = x + 12
	ct = I + 1
	e8 = base.B2i32(k != ct)
	if k != ct {
		I = ct
		eT = e8
		x = e7
		eU = cs
		goto aB
	}
	c6 = ct
	c7 = e8
	c8 = e7
	c9 = cs
	goto aM
aN:
	ax = j
	ay = 1
	az = c6
	ak = c7
	aA = c8
	aB = A
	aC = r
	aD = k
	aE = R
	aF = l
	aG = c9
	aH = G
	aI = u
	aJ = w
	aK = v
	goto c
aO:
	e9 = hE
	goto aP
aR:
	cx = bn + 2
	switch cx {
	case 0:
		aq = H
		ag = bn
		ah = cx
		S = bC
		ai = k
		T = l
		U = bD
		V = u
		W = w
		X = v
		goto b
	case 1:
		ax = j
		ay = H
		az = bn
		ak = cx
		aA = bC
		aB = A
		aC = r
		aD = k
		aE = R
		aF = l
		aG = bD
		aH = G
		aI = u
		aJ = w
		aK = v
		goto c
	default:
		bI = H
		Y = bn
		bp = cx
		bJ = bC
		bq = A
		bK = r
		bL = k
		bM = l
		bN = bD
		bO = u
		bP = w
		bQ = v
		goto f
	}
aT:
	bF = fb
	goto aU
aV:
	m.StepsLeft = b - 1
	hI = Fn7476(m, j, r, A)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		aS = j
		aT = bF
		aU = da
		aV = bE
		aW = db
		aX = A
		aY = bm
		aZ = ar
		a0 = R
		a1 = as
		a2 = at
		a3 = G
		a4 = au
		a5 = av
		a6 = aw
		a7 = 6
		goto d
	}
	n = hI
	goto aW
aX:
	cy = n + 2
	switch cy {
	case 0:
		aq = bF
		ag = cy
		ah = bE
		S = n
		ai = ar
		T = as
		U = at
		V = au
		W = av
		X = aw
		goto b
	case 1:
		ax = j
		ay = bF
		az = cy
		ak = bE
		aA = n
		aB = A
		aC = r
		aD = ar
		aE = R
		aF = as
		aG = at
		aH = G
		aI = au
		aJ = av
		aK = aw
		goto c
	default:
	}
	fc = cy
	goto aY
aZ:
	fd = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	dd = base.B2i32(uint32(dc) < 5)
	if dd == fd {
		goto ba
	}
	bG = fd
bb:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	switch bo {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	default:
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(n<<2+bG)))
	cz = hQ
h:
	fe = 0
	if dd == fe {
		goto bf
	}
	bH = dd
	aj = fe
bg:
	cA = cz - 2
	switch bo {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	}
	fk = aj + n<<2
	*(*int32)(unsafe.Add(a, uint32(fk))) = 1
	fl = fk
	fm = cA
	fn = bH
	fo = bo
	fp = aj
	goto a0
ba:
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = int32(int64(hM) + int64(int32(12)<<(uint(dc)%32)))
	goto bb
be:
	hP = *(*int32)(unsafe.Add(a, uint32(n<<2+bG)))
	cz = hP
	goto h
bd:
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+bG))))
	cz = hO
	goto h
bc:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bG+n))))
	cz = hN
	goto h
bf:
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	bH = ff
	aj = int32(int64(ff) + int64(int32(12)<<(uint(dc)%32)))
	goto bg
bj:
	fj = aj + n<<2
	*(*int32)(unsafe.Add(a, uint32(fj))) = 1
	bI = fj
	Y = cA
	bp = bH
	bJ = n
	bq = bo
	bK = aj
	bL = ar
	bM = as
	bN = at
	bO = au
	bP = av
	bQ = aw
	goto f
bi:
	fh = 1
	fi = aj + n<<(uint(fh)%32)
	*(*uint16)(unsafe.Add(a, uint32(fi))) = uint16(fh)
	bI = fi
	Y = cA
	bp = bH
	bJ = n
	bq = bo
	bK = aj
	bL = ar
	bM = as
	bN = at
	bO = au
	bP = av
	bQ = aw
	goto f
bh:
	fg = n + aj
	hR = 1
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(hR)
	bI = fg
	Y = cA
	bp = bH
	bJ = n
	bq = bo
	bK = aj
	bL = ar
	bM = as
	bN = at
	bO = au
	bP = av
	bQ = aw
	goto f
a1:
	fq = 12
	cB = Y * fq
	*(*int32)(unsafe.Add(a, uint32(G+cB))) = -1
	de = j + fq
	hT = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = hT - 1
	hU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hU == Y {
		goto bk
	}
	fz = Y
	fA = bp
	fB = cB
	fC = bq
	fD = de
bl:
	fE = bm
	fF = fz
	fG = fA
	fH = fB
	fI = fC
	fJ = fD
	goto a2
bk:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	fr = Y + 1
	if uint32(fr) < uint32(df) {
		goto bm
	}
	dg = fr
bn:
	hV = *(*int32)(unsafe.Add(a, uint32(y)))
	fs = Y
	ft = cB
	cC = cB + hV + 12
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = fs + 1
	fu = base.B2i32(uint32(dh) < uint32(df))
	if fu == 0 {
		goto bp
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	fv = cC + 12
	hW = base.B2i32(cD == -1)
	if cD == -1 {
		fs = dh
		ft = cD
		cC = fv
		goto bo
	}
	di = dh
	fw = cD
	fx = hW
	fy = fv
bq:
	*(*int32)(unsafe.Add(a, uint32(a8))) = di
	fz = di
	fA = dg
	fB = fw
	fC = fx
	fD = fy
	goto bl
bm:
	dg = df
	goto bn
bp:
	di = dg
	fw = ft
	fx = fu
	fy = cC
	goto bq
a3:
	dj = aE + 1
	fK = *(*int32)(unsafe.Add(a, uint32(am)))
	hY = base.B2i32(uint32(dj) < uint32(fK))
	if uint32(dj) < uint32(fK) {
		o = ax
		ao = ay
		dM = az
		cH = ak
		cI = aA
		cJ = aB
		cK = aC
		dN = hY
		cL = aD
		aM = dj
		a9 = aF
		ba = aG
		Z = aH
		bb = aI
		bc = aJ
		K = aK
		goto u
	}
	goto a4
a6:
	fM = fL
	goto a7
a8:
	m.G0 = J + 16
	m.StepsLeft = b
	return cE
}
func Fn7786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, fR, fS, fT, fU, fV, h, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, c, aV, i, dF, aW, aX, I int32
	var dG, cw, aY, dH, J, aZ, Y, a0, K, L, N, ge, gf, gg, gh, gi int32
	var gj, gk, o, gl, dI, bn, cx, cy, j, a1, gm, dJ, gn, gp, bo, gq int32
	var bp, gr, dK, dL, dM, aa, dN, ab, dO, aC, a2, bq, a3, a4, gs, cz int32
	var ag, br, gt, dP, dQ, dR, cA, cB, gu, gv, dS, gw, cC, gx, ac, bs int32
	var gy, gz, gA, ah, gB, gC, gD, gE, dT, a5, gF, aD, aE, aF, aG, gG int32
	var gH, gI, dU, bt, dV, cD, cE, cF, gJ, dW, dX, cG, cH, cI, cJ, cK int32
	var cL, cM, gK, gL, dY, dZ, bu, bv, gM, d0, gN, gO, gP, d1, bw, gQ int32
	var d2, d3, gR, gS, cN, d4, bx, by, bz, bA, Z, bB, f, bC, bD, gT int32
	var a6, gU, gV, gW, gX, gY, a7, gZ, g0, g1, g2, g3, Q, d5, d6, cO int32
	var cP, g4, g5, g6, g7, g8, g9, ha, bE, hb, d7, bF, bG, hc, d8, hd int32
	var d9, he, hf, ad, hg, bH, cQ, bI, bJ, hh, ea, eb, bK, bL, hi, ec int32
	var hj, hk, ed, hl, ee, cR, hm, hn, ef, ho, eg, eh, cS, cT, hp, hq int32
	var hr, hs, ei, ai, ht, ej, cU, cV, cW, cX, cY, hu, hv, hw, hx, hy int32
	var hz, a8, hA, hB, hC, hD, hE, cZ, hF, ek, hG, c0, c1, p, c2, O int32
	var T, hH, bM, hI, hJ, el, hK, hL, em, c3, bN, aH, d, P, hM, hN int32
	var en, hO, hP, eo, ep, U, V, R, g, e, eq, c4, c5, aj, W, hQ int32
	var c6, hR, aI, ak, hS, er, hT, c7, es, et, eu, ev, bO, a9, c8, hU int32
	var hV, hW, X, hX, ba, hY, bP, bQ, hZ, h0, h1, bR, al, k, h2, ew int32
	var ex, h3, ey, h4, h5, h6, h7, h8, ez, h9, ia, bS, eA, ib, ic, id int32
	var ie, ig, ih, ii, eB, ij, ik, bT, il, eC, c9, im, in, aJ, io, eD int32
	var ip, eE, iq, ir, is, it, iu, iv, eF, iw, ix, iy, eG, iz, eH, eI int32
	var q, iA, bU, iB, ae, iC, da, iD, iE, iF, iG, iH, bV, iI, iJ, iK int32
	var iL, db, bW, eJ, eK, iM, iN, iO, iP, iQ, iR, iS, eL, iT, iU, dc int32
	var dd, bX, iV, eM, iW, iX, eN, iY, iZ, eO, i0, i1, i2, i3, i4, i5 int32
	var bY, i6, i7, i8, eP, i9, bZ, ja, jb, eQ, de, jc, df, jd, je, jf int32
	var jg, jh, b0, ji, jj, jk, jl, dg, b1, eR, eS, jm, jn, jo, jp, jq int32
	var jr, js, eT, jt, ju, dh, di, b2, jv, eU, jw, jx, eV, jy, jz, eW int32
	var jA, jB, jC, jD, jE, jF, b3, jG, jH, jI, eX, jJ, b4, jK, eY, eZ int32
	var e0, jL, e1, e2, b5, dj, jM, dk, jN, jO, jP, jQ, jR, b6, jS, jT int32
	var jU, jV, dl, b7, e3, e4, jW, jX, jY, jZ, j0, j1, j2, e5, j3, j4 int32
	var dm, dn, b8, j5, e6, j6, j7, e7, j8, j9, e8, ka, kb, kc, kd, ke int32
	var kf, b9, kg, kh, ki, e9, kj, ca, kk, fa, fb, am, bb, aK, aL, kl int32
	var do, km, fc, cb, cc, cd, ce, kn, cf, ko, kp, cg, kq, kr, ks, fd int32
	var fe, kt, ku, ff, fg, bc, bd, be, bf, bg, bh, kv, kw, fh, aM, aN int32
	var ch, aO, an, aP, aQ, kx, ci, fi, dp, dq, ky, fj, bi, fk, dr, ds int32
	var fl, dt, du, dv, dw, kz, fm, dx, fn, bj, ao, bk, fo, dy, kA, aR int32
	var aS, dz, kB, aT, bl, fp, cj, fq, fr, fs, ft, fu, fv, fw, af, dA int32
	var aU, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, kC, fx, fy, fz, fA int32
	var fB, fC, fD, fE, ap, aq, S, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, kD, fF, cu, dB, kE, kF, kG, fG, fH, cv, fI, fJ, kH, kI int32
	var kJ, fK, dC, kK, fL, fM, kL, kM, dD, dE, kN, kO, kP, fN, kQ, kR int32
	var fO, kS, fP, fQ, bm, kT, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, kU, kV, kW, kX, kY, kZ, l, k0, k1 int32
	var k2 int32
	n = 0
	fR = m.G1
	if fR == 2 {
		goto z
	}
	c = l0
	aV = l1
	i = l2
	dF = n
	aW = n
	aX = n
	I = n
	dG = n
	cw = n
	aY = n
	dH = n
	J = n
	aZ = n
	Y = n
	a0 = n
	K = n
	L = n
	N = n
A:
	ge = m.G1
	if ge == 2 {
		goto B
	}
	o = n
C:
	gl = m.G1
	if gl == 0 {
		goto D
	}
	cy = dF
	j = dG
	a1 = dH
E:
	gm = m.G1
	dJ = 0
	if base.B2i32(gm == dJ)|base.B2i32(o == dJ) != 0 {
		goto F
	}
	bo = cw
G:
	gq = m.G1
	if gq != 0 {
		goto H
	}
	bp = base.B2i32(c == 0)
I:
	gr = m.G1
	if gr == 0 {
		goto J
	}
	dL = bp
	dM = aW
K:
	aa = aV
	dN = dL
	ab = dM
	dO = aX
	aC = bo
	a2 = aY
	bq = a1
	a3 = aZ
	a4 = a0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto M
	}
	ag = dN
	br = dO
N:
	gt = m.G1
	if gt == 0 {
		goto O
	}
	cB = br
P:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
	cC = ag
R:
	gx = m.G1
	if gx == 0 {
		goto S
	}
T:
	ac = cC
	bs = cB
U:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(o == 2) != 0 {
		goto V
	}
	ah = bq
W:
	gB = m.G1
	if gB|aC != 0 {
		goto X
	}
	a5 = 0
Y:
	gF = m.G1
	if gF == 0 {
		goto Z
	}
	aD = bs
	aE = a2
	aF = a3
	aG = a4
aa:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(o == 4) != 0 {
		goto ab
	}
ac:
	gI = m.G1
	if gI == 0 {
		goto ad
	}
	cD = aa
	cE = ac
	cF = ab
ae:
	gJ = m.G1
	if gJ == 0 {
		bx = cD
		by = cE
		bz = cF
		bA = aD
		Z = a5
		bB = aE
		f = ah
		bC = aF
		bD = aG
		goto j
	}
	dW = cD
	dX = cE
	cG = cF
	cH = aD
	cI = a5
	cJ = aE
	cK = ah
	cL = aF
	cM = aG
af:
	gK = m.G1
	if gK == 0 {
		goto ag
	}
	bu = dW
	bv = dX
ah:
	gM = m.G1
	if bu != 0 {
		goto ai
	}
	d0 = 1
aj:
	if d0 != 0 {
		goto ak
	}
	bw = bv
al:
	gQ = m.G1
	if gQ == 0 {
		goto am
	}
	d4 = cK
an:
	bx = bu
	by = bw
	bz = cG
	bA = cH
	Z = cI
	bB = cJ
	f = d4
	bC = cL
	bD = cM
j:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(o == 6) != 0 {
		goto ao
	}
ap:
	hE = m.G1
	if hE == 0 {
		goto aq
	}
	c1 = bx
	p = by
	c2 = bz
	O = bC
	T = bD
ar:
	hH = m.G1
	if hH == 0 {
		goto as
	}
	c3 = c1
	bN = c2
	aH = bA
	d = bB
	P = Y
at:
	hM = m.G1
	if hM == 0 {
		goto au
	}
	eo = c3
	ep = bN
	U = L
	V = N
av:
	R = eo
	g = p
	e = ep
	eq = aH
	c4 = I
	c5 = Z
	aj = J
	W = K
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = m.G1
	if hQ != 0 {
		goto ax
	}
	c6 = base.B2i32(P == 0)
ay:
	hR = m.G1
	if hR == 0 {
		goto az
	}
	bO = c6
	a9 = c4
	c8 = c5
aA:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(o == 7) != 0 {
		goto aB
	}
	X = c8
aC:
	hX = m.G1
	if hX != 0 {
		goto aD
	}
	ba = base.B2i32(e != X)
aE:
	hY = m.G1
	if hY == 0 {
		goto aF
	}
	bP = ba
	bQ = a9
aG:
	hZ = m.G1
	if hZ == 0 {
		goto aH
	}
	bR = bP
	al = bQ
	k = aj
aI:
	h2 = m.G1
	if h2|bR == 0 {
		goto aJ
	}
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(o == 8) != 0 {
		goto aK
	}
	eH = W
aL:
	eI = bR
	q = eH
aM:
	iA = m.G1
	if iA != 0 {
		goto aN
	}
	bU = base.B2i32(al == 0)
aO:
	iB = m.G1
	if iB == 0 {
		goto aP
	}
	ae = bU
aQ:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(o == 9) != 0 {
		goto aR
	}
	bZ = al
aS:
	ja = m.G1
	if ja == 0 {
		goto aT
	}
	de = bZ
aU:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(o == 10) != 0 {
		goto aV
	}
	b4 = de
aW:
	jK = m.G1
	if jK == 0 {
		goto aX
	}
	eZ = ae
	e0 = b4
aY:
	jL = m.G1
	if jL == 0 {
		goto aZ
	}
	b5 = eZ
	dj = e0
a0:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(o == 11) != 0 {
		goto a1
	}
	ca = dj
a2:
	kk = m.G1
	if kk == 0 {
		goto a3
	}
	fb = ca
a4:
	am = b5
	bb = fb
	aK = k
	aL = q
d:
	kl = m.G1
	if kl == 0 {
		goto a5
	}
	fc = bb
a6:
	cb = am
	cc = fc
	cd = aK
	ce = aL
k:
	kn = m.G1
	if kn != 0 {
		goto a7
	}
	cf = base.B2i32(R == g)
a8:
	ko = m.G1
	if ko == 0 {
		goto a9
	}
	cg = cf
ba:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(o == 12) != 0 {
		goto bb
	}
	fd = cg
bc:
	fe = fd
bd:
	kt = m.G1
	if kt == 0 {
		goto be
	}
	ff = g
	fg = fe
bf:
	bc = ff
	bd = fg
	be = cb
	bf = cc
	bg = cd
	bh = ce
e:
	kv = m.G1
	if kv == 0 {
		goto bg
	}
	fh = X
bh:
	aM = bc
	aN = bd
	ch = be
	aO = bf
	an = fh
	aP = bg
	aQ = bh
h:
	kx = m.G1
	if kx == 0 {
		goto bi
	}
	dp = R
	dq = ch
bj:
	ky = m.G1
	if ky == 0 {
		ap = c
		aq = dp
		S = aM
		ar = aN
		as = dq
		at = aO
		au = an
		av = d
		aw = f
		ax = aP
		ay = P
		az = aQ
		aA = U
		aB = V
		goto b
	}
	fj = dp
	bi = aM
	fk = aN
	dr = dq
	ds = aO
	fl = an
	dt = aP
	du = aQ
	dv = U
	dw = V
bk:
	kz = m.G1
	if kz == 0 {
		goto bl
	}
	fq = fj
	fr = bi
	fs = fk
	ft = fl
	fu = d
	fv = f
	fw = P
bm:
	af = fq
	dA = fr
	aU = fs
	ck = dr
	cl = ds
	cm = ft
	cn = fu
	co = fv
	cp = dt
	cq = fw
	cr = du
	cs = dv
	ct = dw
bn:
	kC = m.G1
	if kC == 0 {
		goto bo
	}
	fD = c
	fE = dA
bp:
	ap = fD
	aq = af
	S = fE
	ar = aU
	as = ck
	at = cl
	au = cm
	av = cn
	aw = co
	ax = cp
	ay = cq
	az = cr
	aA = cs
	aB = ct
b:
	kD = m.G1
	if kD == 0 {
		goto bq
	}
	cu = ap
	dB = aq
br:
	kE = m.G1
	kF = m.G1
	if kF != 0 {
		goto bs
	}
	if cu == 0 {
		goto bt
	}
	fG = 127
	fH = int32(uint32(dB)>>22) & fG
	cv = fH
	fI = base.B2i32(fH != fG)
bu:
	if fI != 0 {
		goto bv
	}
	fJ = 1
bw:
	if fJ != 0 {
		goto bx
	}
	dC = cv
by:
	kK = m.G1
	if kK == 0 {
		goto bz
	}
f:
	kO = m.G1
	if kO == 0 {
		goto bA
	}
	fQ = O
bB:
	bm = fQ
g:
	kT = m.G1
	if kT == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 72
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(h)))
	fX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ga = *(*int32)(unsafe.Add(a, uint32(h)+60))
	gb = *(*int32)(unsafe.Add(a, uint32(h)+64))
	gc = *(*int32)(unsafe.Add(a, uint32(h)+68))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = fW
	aV = gd
	i = fX
	dF = fY
	aW = fZ
	aX = f0
	I = f2
	dG = f1
	cw = f3
	aY = f4
	dH = f5
	J = f6
	aZ = f7
	Y = f8
	a0 = f9
	K = ga
	L = gb
	N = gc
	goto A
a:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = H
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = G
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 72
	m.StepsLeft = b
	return 0
B:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	o = gk
	goto C
D:
	dI = m.G0
	bn = dI - 288
	m.G0 = bn
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cx
	cy = dI
	j = bn
	a1 = cx
	goto E
F:
	m.StepsLeft = b - 1
	gn = Fn7602(m, i)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		r = c
		s = aV
		t = cy
		u = aW
		v = aX
		w = I
		x = cw
		y = aY
		z = a1
		A = J
		B = aZ
		C = Y
		D = a0
		E = K
		F = L
		G = N
		H = 0
		goto a
	}
	bo = gn
	goto G
H:
	bp = cy
	goto I
J:
	if bp != 0 {
		dW = aV
		dX = bp
		cG = aW
		cH = aX
		cI = bo
		cJ = aY
		cK = a1
		cL = aZ
		cM = a0
		goto af
	}
	dK = base.B2i32(c <= 0)
	if c <= 0 {
		bx = aV
		by = dK
		bz = aW
		bA = aX
		Z = bo
		bB = aY
		f = a1
		bC = aZ
		bD = a0
		goto j
	}
	dL = dK
	dM = 0
	goto K
M:
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cz
	ag = cz
	br = base.B2i32(cz == 0)
	goto N
O:
	if br != 0 {
		cA = br
		goto l
	}
	dP = ag & 3
	if dP != 0 {
		cA = dP
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	dR = base.B2i32(dQ&31 == 5)
	if dQ&31 == 5 {
		ac = ag
		bs = dR
		goto U
	}
	cA = dR
l:
	cB = cA
	goto P
Q:
	m.StepsLeft = b - 1
	gv = Fn6094(m, ag, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dS = 1
	gw = m.G1
	if gw == dS {
		r = c
		s = aa
		t = ag
		u = ab
		v = cB
		w = I
		x = aC
		y = a2
		z = bq
		A = J
		B = a3
		C = Y
		D = a4
		E = K
		F = L
		G = N
		H = dS
		goto a
	}
	cC = gv
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cC
	goto T
V:
	m.StepsLeft = b - 1
	gz = Fn3602(m, i, ac)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		r = c
		s = aa
		t = ac
		u = ab
		v = bs
		w = I
		x = aC
		y = a2
		z = bq
		A = J
		B = a3
		C = Y
		D = a4
		E = K
		F = L
		G = N
		H = 2
		goto a
	}
	ah = gz
	goto W
X:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(o == 3) != 0 {
		goto bD
	}
	dT = aC
bE:
	a5 = dT
	goto Y
bD:
	m.StepsLeft = b - 1
	gD = Fn7602(m, ac)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		r = c
		s = aa
		t = ac
		u = ab
		v = bs
		w = I
		x = aC
		y = a2
		z = ah
		A = J
		B = a3
		C = Y
		D = a4
		E = K
		F = L
		G = N
		H = 3
		goto a
	}
	dT = gD
	goto bE
Z:
	aD = j + 16
	aE = j + 12
	aF = j + 8
	aG = base.B2i32(ab == 0)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn7844(m, ac, aD, aG, aE, aF, ah)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		r = c
		s = aa
		t = ac
		u = ab
		v = aD
		w = I
		x = a5
		y = aE
		z = ah
		A = J
		B = aF
		C = Y
		D = aG
		E = K
		F = L
		G = N
		H = 4
		goto a
	}
	goto ac
ad:
	dU = aa + 4
	bt = ab + 1
	dV = base.B2i32(bt != c)
	if bt != c {
		aa = dU
		dN = dV
		ab = bt
		dO = aD
		aC = a5
		a2 = aE
		bq = ah
		a3 = aF
		a4 = aG
		goto L
	}
	cD = dU
	cE = dV
	cF = bt
	goto ae
ag:
	gL = *(*int32)(unsafe.Add(a, uint32(i)))
	dY = 127
	dZ = int32(uint32(gL)>>22) & dY
	bu = base.B2i32(dZ != dY)
	bv = dZ
	goto ah
ai:
	d0 = gM
	goto aj
ak:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(o == 5) != 0 {
		goto bF
	}
	d1 = bv
bG:
	bw = d1
	goto al
bF:
	m.StepsLeft = b - 1
	gO = Fn3568(m, i)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		r = c
		s = bu
		t = bv
		u = cG
		v = cH
		w = I
		x = cI
		y = cJ
		z = cK
		A = J
		B = cL
		C = Y
		D = cM
		E = K
		F = L
		G = N
		H = 5
		goto a
	}
	d1 = gO
	goto bG
am:
	d2 = 0
	if bw < d2 {
		cN = d2
		goto m
	}
	d3 = bw & 16777215
	gR = *(*int32)(unsafe.Add(a, _consts[84]))
	if gR <= d3 {
		cN = 0
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d3<<4)+uint32(_consts[85])))
	cN = gS
m:
	d4 = cN
	goto an
ao:
	a6 = 0
	gU = m.G1
	if gU == 2 {
		goto bH
	}
	Q = i
	d5 = a6
	d6 = a6
	cO = a6
	cP = a6
bI:
	g4 = m.G1
	if g4 == 2 {
		goto bJ
	}
	bE = a6
bK:
	hb = m.G1
	if hb == 0 {
		goto bL
	}
	bF = d5
	bG = d6
bM:
	hc = m.G1
	if bG != 0 {
		goto bN
	}
	d8 = 1
bO:
	if d8 == 0 {
		ai = bF
		goto c
	}
	hd = m.G1
	d9 = 0
	if base.B2i32(hd == d9)|base.B2i32(bE == d9) != 0 {
		goto bP
	}
bQ:
	hf = m.G1
	if hf == 0 {
		goto bR
	}
	bH = bF
	cQ = bG
	bI = cO
	bJ = cP
bS:
	hh = m.G1
	if hh == 0 {
		goto bT
	}
	bK = bH
	bL = cQ
bU:
	hi = m.G1
	if bL != 0 {
		goto bV
	}
	ec = 1
bW:
	if ec != 0 {
		goto bX
	}
	cR = bK
bY:
	hm = m.G1
	if hm == 0 {
		goto bZ
	}
	eg = cR
	eh = bL
b0:
	cS = eg
	cT = eh
b1:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(bE == 2) != 0 {
		goto b2
	}
b3:
	hr = m.G1
	if hr == 0 {
		goto b4
	}
	ei = cS
b5:
	ai = ei
c:
	ht = m.G1
	ej = 3145728
	if base.B2i32(ht == 0)&base.B2i32(ai&ej == ej) != 0 {
		goto b6
	}
n:
	hD = m.G1
	if hD == 1 {
		r = c
		s = bx
		t = by
		u = bz
		v = bA
		w = I
		x = Z
		y = bB
		z = f
		A = J
		B = bC
		C = Y
		D = bD
		E = K
		F = L
		G = N
		H = 6
		goto a
	}
	goto ap
bH:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 20
	gY = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	g0 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Q = gZ
	d5 = g3
	d6 = g0
	cO = g2
	cP = g1
	goto bI
i:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = cY
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = cW
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 20
	goto n
bJ:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	bE = ha
	goto bK
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bF = d7
	bG = base.B2i32(d7&1074288640 == 0)
	goto bM
bN:
	d8 = hc
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn7531(m, Q)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		cU = bF
		cV = bG
		cW = cO
		cX = cP
		cY = 0
		goto i
	}
	goto bQ
bR:
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ad&8192 == 0 {
		ai = ad
		goto c
	}
	if Q == 0 {
		ai = ad
		goto c
	}
	if Q&3 != 0 {
		ai = ad
		goto c
	}
	if ad&1073745920 == 0 {
		ai = ad
		goto c
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bH = ad
	cQ = 1
	bI = base.B2i32(uint32(ad&532676608) < 12582912)
	bJ = hg
	goto bS
bT:
	if bI != 0 {
		cS = bH
		cT = cQ
		goto b1
	}
	ea = 127
	eb = int32(uint32(bH)>>22) & ea
	bK = eb
	bL = base.B2i32(eb != ea)
	goto bU
bV:
	ec = hi
	goto bW
bX:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bE == 1) != 0 {
		goto b7
	}
	ee = bK
b8:
	cR = ee
	goto bY
b7:
	m.StepsLeft = b - 1
	hk = Fn3568(m, Q)
	a = m.M
	b = m.StepsLeft
	ed = 1
	hl = m.G1
	if hl == ed {
		cU = bK
		cV = bL
		cW = bI
		cX = bJ
		cY = ed
		goto i
	}
	ee = hk
	goto b8
bZ:
	m.StepsLeft = b - 1
	hn = Fn3575(m, cR)
	a = m.M
	b = m.StepsLeft
	ef = hn + 12
	ho = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = ef
	eh = ho
	goto b0
b2:
	m.StepsLeft = b - 1
	Fn7521(m, Q, bJ, 0, cT)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		cU = cS
		cV = cT
		cW = bI
		cX = bJ
		cY = 2
		goto i
	}
	goto b3
b4:
	hs = *(*int32)(unsafe.Add(a, uint32(Q)))
	ei = hs
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai & -3145729
	goto n
aq:
	cZ = i + 16
	hF = *(*int32)(unsafe.Add(a, uint32(i)))
	ek = hF & 8192
	if ek != 0 {
		goto b9
	}
	c0 = cZ
ca:
	c1 = ek
	p = c0
	c2 = base.B2i32(c0 == 0)
	O = 2
	T = cZ
	goto ar
b9:
	hG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = hG
	goto ca
as:
	if c2 != 0 {
		bm = O
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	hI = base.B2i32(bM == 0)
	if bM == 0 {
		bm = O
		goto g
	}
	if c1 != 0 {
		goto cb
	}
	el = T
cc:
	hK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if hK == 1 {
		goto cd
	}
	em = 0
ce:
	c3 = base.B2i32(Z == 0)
	bN = bM
	aH = hI
	d = bM + el
	P = em
	goto at
cb:
	hJ = *(*int32)(unsafe.Add(a, uint32(T)))
	el = hJ
	goto cc
cd:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	em = base.B2i32(hL&1 == 0)
	goto ce
au:
	if c3 == 0 {
		goto cf
	}
	hP = base.B2i32(uint32(d) <= uint32(p))
	if uint32(d) <= uint32(p) {
		ap = c
		aq = hP
		S = p
		ar = bN
		as = aH
		at = I
		au = Z
		av = d
		aw = f
		ax = J
		ay = P
		az = K
		aA = L
		aB = N
		goto b
	}
	eo = p
	ep = -1
	U = base.B2i32(c <= 0)
	V = f + 28
	goto av
cf:
	hN = base.B2i32(uint32(d) <= uint32(p))
	if uint32(d) <= uint32(p) {
		ap = c
		aq = hN
		S = p
		ar = bN
		as = aH
		at = I
		au = Z
		av = d
		aw = f
		ax = J
		ay = P
		az = K
		aA = L
		aB = N
		goto b
	}
	en = -1
	hO = base.B2i32(d != p+1)
	if d != p+1 {
		fj = hO
		bi = p
		fk = en
		dr = aH
		ds = I
		fl = Z
		dt = J
		du = K
		dv = L
		dw = N
		goto bk
	}
	af = p
	dA = p
	aU = en
	ck = aH
	cl = I
	cm = Z
	cn = d
	co = f
	cp = J
	cq = P
	cr = K
	cs = L
	ct = N
	goto bn
ax:
	c6 = eq
	goto ay
az:
	if c6 != 0 {
		eu = c4
		ev = c5
		goto o
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ak = base.I32_extend8_s(aI)
	hS = base.B2i32(ak < 0)
	if ak < 0 {
		eu = ak
		ev = hS
		goto o
	}
	if e == aI {
		goto cg
	}
	es = aj
ch:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ak)
	et = 1
	aM = g + et
	aN = aI
	ch = aI
	aO = ak
	an = et
	aP = es
	aQ = W
	goto h
o:
	bO = j + 4
	a9 = eu
	c8 = ev
	goto aA
cg:
	er = 1
	hT = base.B2i32(c <= 0)
	if c <= 0 {
		aM = g
		aN = e
		ch = aI
		aO = ak
		an = er
		aP = hT
		aQ = W
		goto h
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+e))))
	if c7 != 0 {
		aM = g
		aN = e
		ch = aI
		aO = ak
		an = er
		aP = c7
		aQ = W
		goto h
	}
	es = c7
	goto ch
aB:
	m.StepsLeft = b - 1
	hV = Fn3611(m, R, d, bO, f)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		r = c
		s = R
		t = g
		u = e
		v = bO
		w = a9
		x = c8
		y = d
		z = f
		A = aj
		B = O
		C = P
		D = T
		E = W
		F = U
		G = V
		H = 7
		goto a
	}
	X = hV
	goto aC
aD:
	ba = bO
	goto aE
aF:
	if ba != 0 {
		cb = ba
		cc = a9
		cd = aj
		ce = W
		goto k
	}
	if U != 0 {
		bc = g
		bd = e
		be = ba
		bf = a9
		bg = aj
		bh = W
		goto e
	}
	bP = e
	bQ = base.B2i32(uint32(e) < 256)
	goto aG
aH:
	if bQ != 0 {
		am = bP
		bb = bQ
		aK = aj
		aL = W
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bR = base.B2i32(1073741823 < uint32(bP))
	al = h1
	k = h0
	goto aI
aJ:
	ew = 1
	ex = e << (uint(ew) % 32)
	eI = ex
	q = ex | ew
	goto aM
aK:
	ey = 0
	h4 = m.G1
	if h4 == 2 {
		goto ci
	}
	bS = e
	eA = ey
cj:
	ib = m.G1
	if ib == 2 {
		goto ck
	}
	eB = ey
cl:
	ij = m.G1
	if ij == 0 {
		goto cm
	}
	bT = eA
cn:
	il = m.G1
	eC = 0
	if base.B2i32(il == eC)|base.B2i32(eB == eC) != 0 {
		goto co
	}
	aJ = bT
cp:
	io = m.G1
	if io == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iz = m.G1
	if iz == 1 {
		r = c
		s = R
		t = g
		u = e
		v = bR
		w = al
		x = X
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = W
		F = U
		G = V
		H = 8
		goto a
	}
	eH = eG
	goto aL
ci:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 8
	h8 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(ez)))
	ia = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bS = h9
	eA = ia
	goto cj
cr:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bS
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = bT
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	eG = 0
	goto p
ck:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	eB = ii
	goto cl
cm:
	ik = *(*int32)(unsafe.Add(a, _consts[24]))
	bT = ik
	goto cn
co:
	c9 = 1
	m.StepsLeft = b - 1
	im = Fn3252(m, bT, c9, c9)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == c9 {
		goto cr
	}
	aJ = im
	goto cp
cq:
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eD&16384 != 0 {
		goto cs
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = bS
	eE = 1
ct:
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = eE
	eG = aJ
	goto p
cs:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD&-16744449 | 32768
	eE = bS
	goto ct
aN:
	bU = eI
	goto aO
aP:
	if bU != 0 {
		eZ = bU
		e0 = al
		goto aY
	}
	ae = 256
	goto aQ
aR:
	da = 0
	iD = m.G1
	if iD == 2 {
		goto cu
	}
	db = al
	bW = q
	eJ = da
	eK = da
cv:
	iM = m.G1
	if iM == 2 {
		goto cw
	}
	eL = da
cx:
	iT = m.G1
	if iT == 0 {
		goto cy
	}
	dd = eJ
	bX = eK
cz:
	iV = m.G1
	eM = 0
	if base.B2i32(iV == eM)|base.B2i32(eL == eM) != 0 {
		goto cA
	}
	eN = bW
cB:
	iY = m.G1
	if iY == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i9 = m.G1
	if i9 == 1 {
		r = c
		s = R
		t = g
		u = e
		v = ae
		w = al
		x = X
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = U
		G = V
		H = 9
		goto a
	}
	bZ = eP
	goto aS
cu:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 16
	iH = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(bV)))
	iJ = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	db = iI
	bW = iJ
	eJ = iL
	eK = iK
	goto cv
cD:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = 0
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = db
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = dd
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 16
	eP = 0
	goto q
cw:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	eL = iS
	goto cx
cy:
	iU = m.G0
	dc = iU - 16
	m.G0 = dc
	dd = dc + 12
	bX = dc
	goto cz
cA:
	m.StepsLeft = b - 1
	iW = Fn4759(m, db, bW, dd)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		goto cD
	}
	eN = iW
	goto cB
cC:
	iZ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	m.G0 = bX + 16
	if eN != 0 {
		goto cE
	}
	eO = 2
cF:
	eP = eO
	goto q
cE:
	eO = iZ
	goto cF
aT:
	jb = base.B2i32(bZ == 2)
	if bZ == 2 {
		am = ae
		bb = jb
		aK = k
		aL = q
		goto d
	}
	eQ = base.B2i32(k == 0)
	if k == 0 {
		bc = g
		bd = e
		be = ae
		bf = eQ
		bg = k
		bh = q
		goto e
	}
	de = eQ
	goto aU
aV:
	df = 0
	jd = m.G1
	if jd == 2 {
		goto cG
	}
	dg = k
	b1 = q
	eR = df
	eS = df
cH:
	jm = m.G1
	if jm == 2 {
		goto cI
	}
	eT = df
cJ:
	jt = m.G1
	if jt == 0 {
		goto cK
	}
	di = eR
	b2 = eS
cL:
	jv = m.G1
	eU = 0
	if base.B2i32(jv == eU)|base.B2i32(eT == eU) != 0 {
		goto cM
	}
	eV = b1
cN:
	jy = m.G1
	if jy == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jJ = m.G1
	if jJ == 1 {
		r = c
		s = R
		t = g
		u = e
		v = ae
		w = de
		x = X
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = U
		G = V
		H = 10
		goto a
	}
	b4 = eX
	goto aW
cG:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 16
	jh = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(b0)))
	jj = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	dg = ji
	b1 = jj
	eR = jl
	eS = jk
	goto cH
cP:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = 0
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dg
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = di
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 16
	eX = 0
	goto r
cI:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	eT = js
	goto cJ
cK:
	ju = m.G0
	dh = ju - 16
	m.G0 = dh
	di = dh + 12
	b2 = dh
	goto cL
cM:
	m.StepsLeft = b - 1
	jw = Fn4759(m, dg, b1, di)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		goto cP
	}
	eV = jw
	goto cN
cO:
	jz = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	m.G0 = b2 + 16
	if eV != 0 {
		goto cQ
	}
	eW = 2
cR:
	eX = eW
	goto r
cQ:
	eW = jz
	goto cR
aX:
	eY = base.B2i32(b4 != 2)
	if b4 != 2 {
		am = ae
		bb = eY
		aK = k
		aL = q
		goto d
	}
	bc = g
	bd = e
	be = ae
	bf = eY
	bg = k
	bh = q
	goto e
aZ:
	e1 = 256
	e2 = base.B2i32(k == 0)
	if k == 0 {
		am = e1
		bb = e2
		aK = k
		aL = q
		goto d
	}
	b5 = e1
	dj = e2
	goto a0
a1:
	dk = 0
	jN = m.G1
	if jN == 2 {
		goto cS
	}
	dl = k
	b7 = q
	e3 = dk
	e4 = dk
cT:
	jW = m.G1
	if jW == 2 {
		goto cU
	}
	e5 = dk
cV:
	j3 = m.G1
	if j3 == 0 {
		goto cW
	}
	dn = e3
	b8 = e4
cX:
	j5 = m.G1
	e6 = 0
	if base.B2i32(j5 == e6)|base.B2i32(e5 == e6) != 0 {
		goto cY
	}
	e7 = b7
cZ:
	j8 = m.G1
	if j8 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kj = m.G1
	if kj == 1 {
		r = c
		s = R
		t = g
		u = e
		v = b5
		w = dj
		x = X
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = U
		G = V
		H = 11
		goto a
	}
	ca = e9
	goto a2
cS:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 16
	jR = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(b6)))
	jT = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	dl = jS
	b7 = jT
	e3 = jV
	e4 = jU
	goto cT
c1:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = 0
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = dl
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = dn
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	e9 = 0
	goto s
cU:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	e5 = j2
	goto cV
cW:
	j4 = m.G0
	dm = j4 - 16
	m.G0 = dm
	dn = dm + 12
	b8 = dm
	goto cX
cY:
	m.StepsLeft = b - 1
	j6 = Fn4759(m, dl, b7, dn)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto c1
	}
	e7 = j6
	goto cZ
c0:
	j9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	m.G0 = b8 + 16
	if e7 != 0 {
		goto c2
	}
	e8 = 2
c3:
	e9 = e8
	goto s
c2:
	e8 = j9
	goto c3
a3:
	fa = base.B2i32(ca != 2)
	if ca != 2 {
		cb = b5
		cc = fa
		cd = k
		ce = q
		goto k
	}
	fb = fa
	goto a4
a5:
	do = j + 16
	km = int32(*(*uint8)(unsafe.Add(a, uint32(do+am))))
	if km != 0 {
		bc = g
		bd = e
		be = am
		bf = do
		bg = aK
		bh = aL
		goto e
	}
	fc = do
	goto a6
a7:
	cf = e
	goto a8
a9:
	if cf != 0 {
		fe = cf
		goto bd
	}
	kp = *(*int32)(unsafe.Add(a, uint32(V)))
	cg = kp
	goto ba
bb:
	m.StepsLeft = b - 1
	kr = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, X, g, f)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		r = c
		s = R
		t = g
		u = cg
		v = cb
		w = cc
		x = X
		y = d
		z = f
		A = cd
		B = O
		C = P
		D = T
		E = ce
		F = U
		G = V
		H = 12
		goto a
	}
	fd = kr
	goto bc
be:
	ku = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ff = ku + g
	fg = X
	goto bf
bg:
	kw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fh = kw
	goto bh
bi:
	ci = R + an
	fi = base.B2i32(uint32(ci) < uint32(d))
	if uint32(ci) < uint32(d) {
		R = ci
		g = aM
		e = aN
		eq = fi
		c4 = aO
		c5 = an
		aj = aP
		W = aQ
		goto aw
	}
	dp = ci
	dq = fi
	goto bj
bl:
	fm = d - bi
	dx = fm & 1
	fn = base.B2i32(c <= 0)
	bj = bi
	ao = bi
	bk = -1
	fo = fm & -2
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bk != dy {
		goto t
	}
	if c <= 0 {
		goto c5
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(bk+(j+16)))))
	if kA == 0 {
		goto t
	}
	aR = bj
	aS = bk
u:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if dz != aS {
		goto v
	}
	if c <= 0 {
		goto c6
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+aS))))
	if kB == 0 {
		goto v
	}
	aT = aR
	bl = aS
w:
	fp = 2
	cj = fo - fp
	if cj != 0 {
		bj = aT
		ao = ao + fp
		bk = bl
		fo = cj
		goto c4
	}
	if dx == 0 {
		goto c7
	}
	fq = aT
	fr = ao + 2
	fs = bl
	ft = cj
	fu = fn
	fv = ao
	fw = dx
	goto bm
t:
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(dy)
	aR = bj + 1
	aS = dy
	goto u
c5:
	aR = bj
	aS = bk
	goto u
v:
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(dz)
	aT = aR + 1
	bl = dz
	goto w
c6:
	aT = aR
	bl = aS
	goto w
c7:
	ap = c
	aq = aT
	S = aT
	ar = bl
	as = dr
	at = ds
	au = cj
	av = fn
	aw = ao
	ax = dt
	ay = dx
	az = du
	aA = dv
	aB = dw
	goto b
bo:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if aU != fx {
		fC = c
		goto x
	}
	fy = 0
	fz = base.B2i32(fy < c)
	if fz == fy {
		goto c8
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aU+(j+16)))))
	fB = base.B2i32(fA == 0)
	if fA == 0 {
		fC = fB
		goto x
	}
	ap = fB
	aq = af
	S = af
	ar = aU
	as = ck
	at = cl
	au = cm
	av = cn
	aw = co
	ax = cp
	ay = cq
	az = cr
	aA = cs
	aB = ct
	goto b
x:
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(fx)
	fD = fC
	fE = af + 1
	goto bp
c8:
	ap = fz
	aq = af
	S = af
	ar = aU
	as = ck
	at = cl
	au = cm
	av = cn
	aw = co
	ax = cp
	ay = cq
	az = cr
	aA = cs
	aB = ct
	goto b
bq:
	fF = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = base.B2i32(12582911 < uint32(fF&532676608))
	dB = fF
	goto br
bs:
	cv = dB
	fI = cu
	goto bu
bt:
	kG = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(kG)
	goto f
bv:
	fJ = kE
	goto bw
bx:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(o == 13) != 0 {
		goto c9
	}
	fK = cv
da:
	dC = fK
	goto by
c9:
	m.StepsLeft = b - 1
	kI = Fn3568(m, i)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		r = cu
		s = cv
		t = S
		u = ar
		v = as
		w = at
		x = au
		y = av
		z = aw
		A = ax
		B = O
		C = ay
		D = T
		E = az
		F = aA
		G = aB
		H = 13
		goto a
	}
	fK = kI
	goto da
bz:
	fL = 0
	if dC < fL {
		dD = fL
		goto y
	}
	fM = dC & 16777215
	kL = *(*int32)(unsafe.Add(a, _consts[84]))
	if kL <= fM {
		dD = 0
		goto y
	}
	kM = *(*int32)(unsafe.Add(a, uint32(fM<<4)+uint32(_consts[85])))
	dD = kM
y:
	dE = *(*int32)(unsafe.Add(a, uint32(dD+12)))
	kN = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(kN)
	if dE < 2 {
		goto f
	}
	if dE == 0 {
		goto f
	}
	base.MemoryFill(m, S, int32(0), dE)
	goto f
bA:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if kP&32 == 0 {
		goto db
	}
	kR = *(*int32)(unsafe.Add(a, uint32(i+16)))
	fO = S - kR
	kS = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if fO == kS {
		bm = O
		goto g
	}
	fP = fO
dc:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = fP
	fQ = i
	goto bB
db:
	fN = S - T
	kQ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if fN != kQ {
		fP = fN
		goto dc
	}
	bm = O
	goto g
bC:
	m.G0 = j + 288
	m.StepsLeft = b
	return bm
}
func Fn7793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, eH, eI, eJ, eK, eL, D, eM, eN, eO, eP, eQ, eR, eS, eT, C int32
	var r, c, aR, cM, cN, X, E, eU, eV, eW, eX, eY, eZ, e0, e, e1 int32
	var e2, bI, d, au, e3, cO, e4, cP, av, e5, e6, e7, e8, e9, aw, fa int32
	var fb, fc, fd, fe, y, cQ, cR, bJ, bK, ff, fg, fh, fi, fj, fk, fl int32
	var aS, fm, cS, aT, aU, fn, cT, fo, cU, fp, fq, F, fr, aV, bL, aW int32
	var aX, fs, cV, cW, aY, aZ, ft, cX, fu, fv, cY, fw, cZ, bM, fx, fy int32
	var c0, fz, c1, c2, bN, bO, fA, fB, fC, fD, c3, N, fE, c4, bP, bQ int32
	var bR, bS, bT, fF, fG, fH, fI, fJ, fK, ax, fL, fM, fN, fO, fP, bU int32
	var c5, O, ay, fQ, fR, Y, P, fS, bV, fT, fU, fV, fW, fX, a0, fY int32
	var fZ, f0, f1, a1, bW, bX, bY, f2, f3, f4, f5, f6, f7, f8, f9, c6 int32
	var c7, c8, ga, gb, c9, gc, gd, ge, gf, gg, gh, gi, a2, gj, gk, gl int32
	var da, db, gm, a3, gn, gp, Z, gq, Q, gr, gs, gt, gu, dc, gv, gw int32
	var bZ, gx, dd, gy, b0, gz, gA, de, aa, gB, gC, df, gD, gE, dg, dh int32
	var b1, gF, gG, a4, gH, a5, G, s, gI, gJ, a6, gK, gL, gM, gN, gO int32
	var gP, di, gQ, gR, a7, b2, gS, gT, gU, gV, gW, gX, gY, gZ, dj, g0 int32
	var g1, dk, g2, g3, g4, g5, g6, g7, g8, dl, g9, ha, hb, dm, hc, ab int32
	var hd, he, a8, dn, b3, ac, hf, do, dp, dq, az, hg, b4, hh, hi, dr int32
	var hj, ds, dt, du, hk, H, dv, hl, a9, ba, b5, aA, dw, bb, I, p int32
	var b6, f, hm, bc, J, hn, bd, ho, hp, hq, hr, dx, aB, hs, be, dy int32
	var dz, dA, aC, ht, bf, hu, bg, ad, ae, hv, hw, hx, R, hy, hz, dB int32
	var hA, dC, hB, dD, dE, hC, b7, b8, af, o, ag, hD, dF, dG, b9, hE int32
	var dH, hF, hG, bh, hH, dI, dJ, hI, bi, aD, hJ, hK, hL, ca, hM, bj int32
	var cb, aE, hN, B, z, hO, hP, hQ, S, hR, hS, hT, ah, hU, hV, hW int32
	var hX, hY, aF, hZ, bk, ai, h0, h1, h2, T, h3, h4, dK, h5, dL, h6 int32
	var dM, dN, h7, cc, bl, cd, ce, cf, cg, h8, h9, ia, ch, ib, ci, aG int32
	var aj, aH, bm, ic, bn, id, ie, ig, aI, ih, dO, dP, ii, ij, dQ, dR int32
	var dS, cj, ck, cl, cm, bo, ik, cn, co, bp, cp, cq, ak, il, dT, im int32
	var dU, in, dV, io, dW, dX, al, bq, br, am, aJ, ip, dY, iq, ir, is int32
	var dZ, an, it, d0, d1, iu, iv, cr, aK, iw, ix, iy, bs, iz, iA, iB int32
	var iC, d2, bt, ao, ap, aq, U, ar, iD, d3, cs, iE, aL, iF, iG, iH int32
	var iI, iJ, aM, iK, iL, iM, iN, iO, A, d4, d5, ct, cu, iP, iQ, iR int32
	var iS, iT, iU, iV, bu, iW, d6, bv, bw, iX, d7, iY, d8, iZ, i0, K int32
	var i1, bx, cv, by, bz, i2, d9, ea, bA, bB, i3, eb, i4, i5, ec, i6 int32
	var ed, cw, i7, i8, ee, i9, ef, eg, cx, cy, ja, jb, jc, jd, eh, V int32
	var je, ei, cz, cA, cB, cC, cD, jf, jg, jh, ji, jj, jk, aN, jl, jm int32
	var jn, jo, jp, jq, bC, jr, js, bD, jt, ju, jv, cE, jw, aO, jx, ej int32
	var jy, jz, cF, aP, ek, el, em, en, cG, cH, eo, jA, ep, eq, bE, aQ int32
	var as, cI, cJ, jB, jC, jD, er, es, bF, et, eu, jE, jF, jG, ev, bG int32
	var jH, ew, ex, jI, jJ, cK, at, jK, ey, bH, jL, jM, ez, eA, t, u int32
	var v, w, q, x, jN, cL, eB, eC, eD, eE, eF, jO, eG, jP, jQ, g int32
	var h, i, j, k, l, n, jR, jS, jT, jU, jV, jW, L, jX, jY, jZ int32
	W = 0
	eH = m.G1
	if eH == 2 {
		goto x
	}
	C = l0
	r = l1
	c = l2
	aR = W
	cM = W
	cN = W
	X = W
	E = W
y:
	eU = m.G1
	if eU == 2 {
		goto z
	}
	e = W
A:
	e1 = m.G1
	if e1 == 0 {
		goto B
	}
	d = cM
	au = cN
C:
	e3 = m.G1
	if au != 0 {
		goto D
	}
	cO = 1
E:
	if cO != 0 {
		goto F
	}
	cL = C
	eB = r
	eC = aR
	eD = au
	eE = X
	eF = E
G:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 19) != 0 {
		goto H
	}
I:
	jQ = m.G1
	if jQ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 32
	eL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+24))
	eS = *(*int32)(unsafe.Add(a, uint32(D)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	C = eM
	r = eT
	c = eN
	aR = eO
	cM = eP
	cN = eQ
	X = eR
	E = eS
	goto y
a:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = n
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = l
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 32
	m.StepsLeft = b
	return 0
z:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e = e0
	goto A
B:
	e2 = m.G0
	bI = e2 - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = 1
	d = bI
	au = base.B2i32(uint32(C-3) <= 4294967293)
	goto C
D:
	cO = e3
	goto E
F:
	e4 = m.G1
	cP = 0
	if base.B2i32(e4 == cP)|base.B2i32(e == cP) != 0 {
		goto K
	}
L:
	fP = m.G1
	if fP == 0 {
		goto M
	}
	O = aR
	ay = au
N:
	fQ = m.G1
	if fQ == 0 {
		goto O
	}
	Y = ay
	P = X
P:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	a3 = O
R:
	gn = m.G1
	if gn == 0 {
		goto S
	}
	a5 = C
	G = a3
	s = E
T:
	gI = m.G1
	if gI == 0 {
		goto U
	}
	a6 = a5
V:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 2) != 0 {
		goto W
	}
	ab = Y
X:
	hd = m.G1
	if hd == 0 {
		goto Y
	}
	b3 = a6
	ac = ab
j:
	hf = m.G1
	if hf == 0 {
		goto Z
	}
	dp = b3
aa:
	dq = dp
	az = ac
ab:
	hg = m.G1
	if hg == 0 {
		goto ac
	}
	bb = dq
	I = G
	p = az
	b6 = P
	f = s
k:
	hm = m.G1
	if hm == 0 {
		goto ad
	}
	bc = bb
	J = b6
ae:
	hn = m.G1
	if hn == 0 {
		goto af
	}
	bd = bc
ag:
	ho = m.G1
	if ho|bd != 0 {
		goto ah
	}
	aB = I >> 1
ai:
	hs = m.G1
	if hs == 0 {
		goto aj
	}
	dA = bd
	aC = aB
ak:
	ht = m.G1
	if ht != 0 {
		goto al
	}
	bf = base.B2i32(J == 0)
am:
	hu = m.G1
	if hu == 0 {
		goto an
	}
	bg = bf
	ad = r
	ae = J
ao:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(e == 4) != 0 {
		goto ap
	}
	R = aC
aq:
	hy = m.G1
	if hy == 0 {
		goto ar
	}
	b8 = bg
	af = ad
	o = R
	ag = ae
as:
	hD = m.G1
	if hD == 0 {
		goto at
	}
	b9 = b8
au:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 5) != 0 {
		goto av
	}
	bh = b9
aw:
	hH = m.G1
	if hH == 0 {
		goto ax
	}
	bi = bh
	aD = af
ay:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 6) != 0 {
		goto az
	}
	ca = ag
aA:
	hM = m.G1
	if hM == 0 {
		bt = bi
		ao = aD
		ap = o
		aq = p
		U = ca
		ar = f
		goto aB
	}
	bj = bi
	cb = aD
	aE = ca
l:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	B = cb
	z = p
aD:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 7) != 0 {
		goto aE
	}
	S = bj
aF:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(e == 8) != 0 {
		goto aG
	}
	ah = aE
aH:
	hU = m.G1
	if hU == 0 {
		goto aI
	}
aJ:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(e == 9) != 0 {
		goto aK
	}
	aF = o
aL:
	hZ = m.G1
	if hZ == 0 {
		goto aM
	}
	bk = S
	ai = ah
aN:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
	T = aF
aP:
	h3 = m.G1
	if h3 == 0 {
		goto aQ
	}
	bl = bk
	cd = B
	ce = T
	cf = z
	cg = ai
aR:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 11) != 0 {
		goto aS
	}
	ch = bl
aT:
	ib = m.G1
	if ib == 0 {
		goto aU
	}
aV:
	ci = ch
	aG = cd
	aj = ce
	aH = cf
	bm = cg
m:
	ic = m.G1
	if ic != 0 {
		goto aW
	}
	bn = d + 8
aX:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 12) != 0 {
		goto aY
	}
	aI = bn
aZ:
	ih = m.G1
	if ih != 0 {
		goto a0
	}
	if aI == 0 {
		goto a1
	}
	dO = c + 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ii = base.B2i32(dP&32 == 0)
	if dP&32 == 0 {
		goto a2
	}
	ij = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = ij
a3:
	dR = ii
	dS = aI - dQ
a4:
	cj = aI
	ck = dR
	cl = aH
	cm = bm
	bo = dS
n:
	ik = m.G1
	if ik == 0 {
		goto a5
	}
a6:
	cn = cj
	co = ck
	bp = bo
	cp = cl
	cq = cm
	ak = f
o:
	il = m.G1
	if il == 0 {
		goto a7
	}
	al = cn
	bq = co
	br = bp
	am = cp
	aJ = cq
a8:
	ip = m.G1
	if bq != 0 {
		goto a9
	}
	dY = 1
ba:
	if dY != 0 {
		goto bb
	}
	an = br
bc:
	it = m.G1
	if it == 0 {
		goto bd
	}
	aK = bq
be:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 14) != 0 {
		goto bf
	}
	bs = aJ
bg:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(e == 15) != 0 {
		goto bh
	}
bi:
	iB = m.G1
	if iB == 0 {
		goto bj
	}
	d2 = al
bk:
	bt = d2
	ao = aK
	ap = an
	aq = am
	U = bs
	ar = ak
aB:
	iD = m.G1
	if iD == 0 {
		goto bl
	}
	cs = bt
bm:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 16) != 0 {
		goto bn
	}
bo:
	jp = m.G1
	if jp == 0 {
		goto bp
	}
	bC = cs
bq:
	jr = m.G1
	if jr == 0 {
		goto br
	}
	bD = bC
bs:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(e == 17) != 0 {
		goto bt
	}
	cE = bD
bu:
	jw = m.G1
	if jw == 0 {
		t = cE
		u = ao
		v = ap
		w = aq
		q = U
		x = ar
		goto b
	}
	aO = cE
bv:
	jx = m.G1
	if jx == 0 {
		goto bw
	}
	bE = aO
	aQ = ao
	as = ap
	cI = aq
	cJ = ar
bx:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto by
	}
	if aQ == 0 {
		goto bz
	}
	er = 127
	es = int32(uint32(bE)>>22) & er
	bF = es
	et = base.B2i32(es != er)
bA:
	if et != 0 {
		goto bB
	}
	eu = 1
bC:
	if eu != 0 {
		goto bD
	}
	bG = bF
bE:
	jH = m.G1
	if jH == 0 {
		goto bF
	}
	ey = bG
bG:
	bH = ey
e:
	jL = m.G1
	if jL == 0 {
		goto bH
	}
	eA = bH
bI:
	t = eA
	u = aQ
	v = as
	w = cI
	q = U
	x = cJ
b:
	jN = m.G1
	if jN == 0 {
		goto bJ
	}
	cL = t
	eB = u
	eC = v
	eD = w
	eE = q
	eF = x
	goto G
K:
	av = 0
	e5 = m.G1
	if e5 == 2 {
		goto bK
	}
	y = c
	cQ = av
	cR = av
	bJ = av
	bK = av
bL:
	ff = m.G1
	if ff == 2 {
		goto bM
	}
	aS = av
bN:
	fm = m.G1
	if fm == 0 {
		goto bO
	}
	aT = cQ
	aU = cR
bP:
	fn = m.G1
	if aU != 0 {
		goto bQ
	}
	cT = 1
bR:
	if cT == 0 {
		N = aT
		goto c
	}
	fo = m.G1
	cU = 0
	if base.B2i32(fo == cU)|base.B2i32(aS == cU) != 0 {
		goto bS
	}
bT:
	fq = m.G1
	if fq == 0 {
		goto bU
	}
	aV = aT
	bL = aU
	aW = bJ
	aX = bK
bV:
	fs = m.G1
	if fs == 0 {
		goto bW
	}
	aY = aV
	aZ = bL
bX:
	ft = m.G1
	if aZ != 0 {
		goto bY
	}
	cX = 1
bZ:
	if cX != 0 {
		goto b0
	}
	bM = aY
b1:
	fx = m.G1
	if fx == 0 {
		goto b2
	}
	c1 = bM
	c2 = aZ
b3:
	bN = c1
	bO = c2
b4:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(aS == 2) != 0 {
		goto b5
	}
b6:
	fC = m.G1
	if fC == 0 {
		goto b7
	}
	c3 = bN
b8:
	N = c3
c:
	fE = m.G1
	c4 = 3145728
	if base.B2i32(fE == 0)&base.B2i32(N&c4 == c4) != 0 {
		goto b9
	}
p:
	fO = m.G1
	if fO == 1 {
		g = C
		h = r
		i = aR
		j = au
		k = X
		l = E
		n = 0
		goto a
	}
	goto L
bK:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 20
	e9 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	fb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	y = fa
	cQ = fe
	cR = fb
	bJ = fd
	bK = fc
	goto bL
f:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bT
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bR
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 20
	goto p
bM:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aS = fl
	goto bN
bO:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = cS
	aU = base.B2i32(cS&1074288640 == 0)
	goto bP
bQ:
	cT = fn
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn7531(m, y)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		bP = aT
		bQ = aU
		bR = bJ
		bS = bK
		bT = 0
		goto f
	}
	goto bT
bU:
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if F&8192 == 0 {
		N = F
		goto c
	}
	if y == 0 {
		N = F
		goto c
	}
	if y&3 != 0 {
		N = F
		goto c
	}
	if F&1073745920 == 0 {
		N = F
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aV = F
	bL = 1
	aW = base.B2i32(uint32(F&532676608) < 12582912)
	aX = fr
	goto bV
bW:
	if aW != 0 {
		bN = aV
		bO = bL
		goto b4
	}
	cV = 127
	cW = int32(uint32(aV)>>22) & cV
	aY = cW
	aZ = base.B2i32(cW != cV)
	goto bX
bY:
	cX = ft
	goto bZ
b0:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aS == 1) != 0 {
		goto ca
	}
	cZ = aY
cb:
	bM = cZ
	goto b1
ca:
	m.StepsLeft = b - 1
	fv = Fn3568(m, y)
	a = m.M
	b = m.StepsLeft
	cY = 1
	fw = m.G1
	if fw == cY {
		bP = aY
		bQ = aZ
		bR = aW
		bS = aX
		bT = cY
		goto f
	}
	cZ = fv
	goto cb
b2:
	m.StepsLeft = b - 1
	fy = Fn3575(m, bM)
	a = m.M
	b = m.StepsLeft
	c0 = fy + 12
	fz = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = c0
	c2 = fz
	goto b3
b5:
	m.StepsLeft = b - 1
	Fn7521(m, y, aX, 0, bO)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bP = bN
		bQ = bO
		bR = aW
		bS = aX
		bT = 2
		goto f
	}
	goto b6
b7:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = fD
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(y))) = N & -3145729
	goto p
M:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	c5 = 0
	O = bU
	ay = base.B2i32(bU == c5) | base.B2i32(bU&3 != c5)
	goto N
O:
	if ay != 0 {
		bb = C
		I = O
		p = ay
		b6 = X
		f = E
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if fR&31 != 6 {
		bb = C
		I = O
		p = ay
		b6 = X
		f = E
		goto k
	}
	Y = 0
	P = 2
	goto P
Q:
	bV = 0
	fT = m.G1
	if fT == 2 {
		goto cc
	}
	a1 = O
	bW = c
	bX = bV
	bY = bV
cd:
	f2 = m.G1
	f3 = m.G1
	if f3 == 2 {
		goto ce
	}
	c6 = bV
cf:
	if base.B2i32(f2 == 0)|base.B2i32(c6 == 0) != 0 {
		goto cg
	}
	c9 = a1
ch:
	gc = m.G1
	if gc == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	db = 1
	gm = m.G1
	if gm == db {
		g = C
		h = r
		i = O
		j = Y
		k = P
		l = E
		n = db
		goto a
	}
	a3 = da
	goto R
cc:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 16
	fX = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = fY
	bW = fZ
	bX = f0
	bY = f1
	goto cd
cj:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = c8
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bY
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 16
	da = 0
	goto q
ce:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	c6 = f9
	goto cf
cg:
	c7 = 1
	c8 = 0
	m.StepsLeft = b - 1
	ga = Fn6956(m, a1, bW, bX, bY, c7, c8)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == c7 {
		goto cj
	}
	c9 = ga
	goto ch
ci:
	da = c9
	goto q
S:
	if a3 < 0 {
		t = C
		u = r
		v = a3
		w = Y
		q = P
		x = E
		goto b
	}
	gp = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(gp-16)+12)) = Z
	gq = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	Q = gq
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gr != 0 {
		goto cl
	}
cm:
	gt = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu&2147418113 == 1717960705 {
		goto cn
	}
	dc = Q + 28
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	gw = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(dc) < uint32(gv+gw<<2) {
		Q = dc
		goto ck
	}
g:
	dg = Z + 68
co:
	dh = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if b1 == 0 {
		a4 = dh
		goto r
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if gF&126976 != 8192 {
		a4 = dh
		goto r
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	a4 = gG
r:
	gH = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	a5 = base.B2i32(uint32(C) < 2)
	G = gH
	s = a4
	goto T
s:
	dg = aa - 8
	goto co
h:
	gB = *(*int32)(unsafe.Add(a, uint32(Z - -64)))
	if gB == aa {
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aa)))
	df = 5
	if gC&df != df {
		goto s
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+1)))
	if gE&1 == 0 {
		goto s
	}
	goto g
cn:
	gA = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	de = *(*int32)(unsafe.Add(a, uint32(gA+4)))
	if de == 0 {
		goto g
	}
	aa = de
	goto h
cp:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if gx&2 != 0 {
		aa = bZ
		goto h
	}
	dd = bZ
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dd-4)))
	b0 = gy & -4
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if gz&2 == 0 {
		dd = b0
		goto cq
	}
	aa = b0
	goto h
cl:
	gs = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if gs != 0 {
		goto cp
	}
	goto cm
U:
	if a5 != 0 {
		b3 = a5
		ac = Y
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a6 = gJ
	goto V
W:
	gL = m.G1
	if gL == 2 {
		goto cr
	}
	a7 = s
	b2 = a6
cs:
	gS = m.G1
	gT = m.G1
	if gT == 2 {
		goto ct
	}
	dj = 0
cu:
	if base.B2i32(gS == 0)|base.B2i32(dj == 0) != 0 {
		goto cv
	}
	dk = a7
cw:
	g2 = m.G1
	if g2 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hc = m.G1
	if hc == 1 {
		g = a6
		h = r
		i = G
		j = Y
		k = P
		l = s
		n = 2
		goto a
	}
	ab = dm
	goto X
cr:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 8
	gP = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(di)))
	gR = *(*int32)(unsafe.Add(a, uint32(di)+4))
	a7 = gQ
	b2 = gR
	goto cs
cy:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = 0
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = a7
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = b2
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 8
	dm = 0
	goto t
ct:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dj = gZ
	goto cu
cv:
	m.StepsLeft = b - 1
	g0 = Fn6944(m, a7, b2)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto cy
	}
	dk = g0
	goto cw
cx:
	dm = dk
	goto t
Y:
	he = base.B2i32(0 <= ab)
	if 0 <= ab {
		b3 = he
		ac = ab
		goto j
	}
	a8 = G + ab
	dn = base.B2i32(0 < a8)
	if 0 < a8 {
		dq = dn
		az = a8
		goto ab
	}
	t = dn
	u = r
	v = G
	w = a8
	q = P
	x = s
	goto b
Z:
	do = base.B2i32(G <= ac)
	if G <= ac {
		t = do
		u = r
		v = G
		w = ac
		q = P
		x = s
		goto b
	}
	dp = do
	goto aa
ac:
	b4 = 2
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hh&32 != 0 {
		goto cz
	}
	ds = s + 36
	dt = 2
	du = *(*int32)(unsafe.Add(a, uint32(ds+az<<(uint(dt)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = du
	hk = *(*int32)(unsafe.Add(a, uint32(s+28)))
	H = du
	dv = hk<<(uint(dt)%32) + ds
cA:
	hl = *(*int32)(unsafe.Add(a, uint32(dv+az<<2)))
	a9 = hl - H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b5 = base.B2i32(ba < H)
	if ba < H {
		t = a9
		u = ba
		v = H
		w = b5
		q = b4
		x = s
		goto b
	}
	aA = ba - H
	dw = base.B2i32(a9 <= aA)
	if a9 <= aA {
		cn = dw
		co = aA
		bp = H
		cp = b5
		cq = b4
		ak = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	cn = dw
	co = aA
	bp = H
	cp = b5
	cq = b4
	ak = s
	goto o
cz:
	hi = *(*int32)(unsafe.Add(a, uint32(s+44)))
	dr = *(*int32)(unsafe.Add(a, uint32(hi+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	hj = *(*int32)(unsafe.Add(a, uint32(s+48)))
	H = dr
	dv = hj
	goto cA
ad:
	bc = base.B2i32(bb != 2)
	J = I & 1
	goto ae
af:
	if bc != 0 {
		dA = bc
		aC = I
		goto ak
	}
	bd = base.B2i32(J == 0)
	goto ag
ah:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 3) != 0 {
		goto cB
	}
	dx = I
cC:
	aB = dx
	goto ai
cB:
	m.StepsLeft = b - 1
	hq = Fn5901(m, I)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		g = bd
		h = r
		i = I
		j = p
		k = J
		l = f
		n = 3
		goto a
	}
	dx = hq
	goto cC
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	dy = base.B2i32(be&1 == 0)
	if be&1 == 0 {
		bl = be
		cd = dy
		ce = aB
		cf = p
		cg = J
		goto aR
	}
	dz = be >> 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dz
	ci = dz
	aG = dy
	aj = aB
	aH = p
	bm = J
	goto m
al:
	bf = dA
	goto am
an:
	if bf != 0 {
		b8 = bf
		af = r
		o = aC
		ag = J
		goto as
	}
	bg = d + 8
	ad = aC >> 1
	ae = 2
	goto ao
ap:
	m.StepsLeft = b - 1
	hw = Fn7623(m, c, ad, bg)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		g = bg
		h = ad
		i = aC
		j = p
		k = ae
		l = f
		n = 4
		goto a
	}
	R = hw
	goto aq
ar:
	hz = base.B2i32(R == 0)
	if R == 0 {
		t = hz
		u = ad
		v = R
		w = p
		q = ae
		x = f
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hA = base.B2i32(dB == 0)
	if dB == 0 {
		t = hA
		u = ad
		v = R
		w = p
		q = ae
		x = f
		goto b
	}
	dC = c + 16
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dD = 0
	dE = base.B2i32(hB&32 == dD)
	if dE == dD {
		goto cD
	}
	b7 = dC
cE:
	cj = b7
	ck = dE
	cl = p
	cm = ae
	bo = R - b7
	goto n
cD:
	hC = *(*int32)(unsafe.Add(a, uint32(dC)))
	b7 = hC
	goto cE
at:
	if p != 0 {
		bj = b8
		cb = af
		aE = ag
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	dG = base.B2i32(dF&31 != 5)
	if dF&31 != 5 {
		bj = dG
		cb = af
		aE = ag
		goto l
	}
	b9 = dG
	goto au
av:
	dH = 0
	m.StepsLeft = b - 1
	hF = Fn7658(m, c, o, dH, dH)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		g = b9
		h = af
		i = o
		j = p
		k = ag
		l = f
		n = 5
		goto a
	}
	bh = hF
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	dI = base.B2i32(bh != -1)
	if dI != 0 {
		dJ = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = dJ
		hI = *(*int32)(unsafe.Add(a, _consts[7]))
		bi = dJ
		aD = hI
		goto ay
	}
	t = dI
	u = af
	v = o
	w = p
	q = 2
	x = f
	goto b
az:
	m.StepsLeft = b - 1
	hK = Fn7557(m, aD, o)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		g = bi
		h = aD
		i = o
		j = p
		k = ag
		l = f
		n = 6
		goto a
	}
	ca = hK
	goto aA
aC:
	B = d + 8
	z = d + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	hP = Fn7601(m, c, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		g = bj
		h = B
		i = o
		j = z
		k = aE
		l = f
		n = 7
		goto a
	}
	S = hP
	goto aF
aG:
	m.StepsLeft = b - 1
	hS = Fn6819(m, o, z, B, S, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		g = S
		h = B
		i = o
		j = z
		k = aE
		l = f
		n = 8
		goto a
	}
	ah = hS
	goto aH
aI:
	switch ah {
	case 0:
		goto aJ
	default:
	case 2:
		t = S
		u = B
		v = o
		w = z
		q = ah
		x = f
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = S
	aG = B
	aj = hV
	aH = z
	bm = ah
	goto m
aK:
	m.StepsLeft = b - 1
	hX = Fn5901(m, o)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		g = S
		h = B
		i = o
		j = z
		k = ah
		l = f
		n = 9
		goto a
	}
	aF = hX
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	bk = d + 8
	ai = 2
	goto aN
aO:
	m.StepsLeft = b - 1
	h1 = Fn7623(m, c, aF, bk)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		g = bk
		h = B
		i = aF
		j = z
		k = ai
		l = f
		n = 10
		goto a
	}
	T = h1
	goto aP
aQ:
	h4 = base.B2i32(T == 0)
	if T == 0 {
		t = h4
		u = B
		v = T
		w = z
		q = ai
		x = f
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h5 = base.B2i32(dK == 0)
	if dK == 0 {
		t = h5
		u = B
		v = T
		w = z
		q = ai
		x = f
		goto b
	}
	dL = c + 16
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dM = 0
	dN = base.B2i32(h6&32 == dM)
	if dN == dM {
		goto cF
	}
	cc = dL
cG:
	cj = cc
	ck = dN
	cl = z
	cm = ai
	bo = T - cc
	goto n
cF:
	h7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	cc = h7
	goto cG
aS:
	m.StepsLeft = b - 1
	h9 = Fn5901(m, bl)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = bl
		h = cd
		i = ce
		j = cf
		k = cg
		l = f
		n = 11
		goto a
	}
	ch = h9
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ch
	goto aV
aW:
	bn = ci
	goto aX
aY:
	m.StepsLeft = b - 1
	ie = Fn7623(m, c, aj, bn)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		g = bn
		h = aG
		i = aj
		j = aH
		k = bm
		l = f
		n = 12
		goto a
	}
	aI = ie
	goto aZ
a0:
	dR = aG
	dS = aj
	goto a4
a1:
	t = aI
	u = aG
	v = aj
	w = aH
	q = 2
	x = f
	goto b
a2:
	dQ = dO
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	goto a6
a7:
	dT = c + 16
	im = *(*int32)(unsafe.Add(a, _consts[7]))
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU&8192 != 0 {
		goto cH
	}
	dV = dT
cI:
	io = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dW = 127
	dX = int32(uint32(dU)>>22) & dW
	al = dV + bp
	bq = base.B2i32(dX != dW)
	br = dX
	am = io
	aJ = im
	goto a8
cH:
	in = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = in
	goto cI
a9:
	dY = ip
	goto ba
bb:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 13) != 0 {
		goto cJ
	}
	dZ = br
cK:
	an = dZ
	goto bc
cJ:
	m.StepsLeft = b - 1
	ir = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		g = al
		h = bq
		i = br
		j = am
		k = aJ
		l = ak
		n = 13
		goto a
	}
	dZ = ir
	goto cK
bd:
	d0 = 0
	if an < d0 {
		cr = d0
		goto u
	}
	d1 = an & 16777215
	iu = *(*int32)(unsafe.Add(a, _consts[84]))
	if iu <= d1 {
		cr = 0
		goto u
	}
	iv = *(*int32)(unsafe.Add(a, uint32(d1<<4)+uint32(_consts[85])))
	cr = iv
u:
	aK = cr
	goto be
bf:
	m.StepsLeft = b - 1
	ix = Fn7527(m, aJ, al, am, aK)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		g = al
		h = aK
		i = an
		j = am
		k = aJ
		l = ak
		n = 14
		goto a
	}
	bs = ix
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn7608(m, bs, c)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		g = al
		h = aK
		i = an
		j = am
		k = bs
		l = ak
		n = 15
		goto a
	}
	goto bi
bj:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d2 = iC
	goto bk
bl:
	d3 = base.B2i32(bt <= 0)
	if bt <= 0 {
		t = d3
		u = ao
		v = ap
		w = aq
		q = U
		x = ar
		goto b
	}
	cs = d3
	goto bm
bn:
	aL = 0
	iF = m.G1
	if iF == 2 {
		goto cL
	}
	A = c
	d4 = aL
	d5 = aL
	ct = aL
	cu = aL
cM:
	iP = m.G1
	if iP == 2 {
		goto cN
	}
	bu = aL
cO:
	iW = m.G1
	if iW == 0 {
		goto cP
	}
	bv = d4
	bw = d5
cQ:
	iX = m.G1
	if bw != 0 {
		goto cR
	}
	d7 = 1
cS:
	if d7 == 0 {
		V = bv
		goto d
	}
	iY = m.G1
	d8 = 0
	if base.B2i32(iY == d8)|base.B2i32(bu == d8) != 0 {
		goto cT
	}
cU:
	i0 = m.G1
	if i0 == 0 {
		goto cV
	}
	bx = bv
	cv = bw
	by = ct
	bz = cu
cW:
	i2 = m.G1
	if i2 == 0 {
		goto cX
	}
	bA = bx
	bB = cv
cY:
	i3 = m.G1
	if bB != 0 {
		goto cZ
	}
	eb = 1
c0:
	if eb != 0 {
		goto c1
	}
	cw = bA
c2:
	i7 = m.G1
	if i7 == 0 {
		goto c3
	}
	ef = cw
	eg = bB
c4:
	cx = ef
	cy = eg
c5:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(bu == 2) != 0 {
		goto c6
	}
c7:
	jc = m.G1
	if jc == 0 {
		goto c8
	}
	eh = cx
c9:
	V = eh
d:
	je = m.G1
	ei = 3145728
	if base.B2i32(je == 0)&base.B2i32(V&ei == ei) != 0 {
		goto da
	}
v:
	jo = m.G1
	if jo == 1 {
		g = cs
		h = ao
		i = ap
		j = aq
		k = U
		l = ar
		n = 16
		goto a
	}
	goto bo
cL:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 20
	iJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(aM)))
	iL = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	A = iK
	d4 = iO
	d5 = iL
	ct = iN
	cu = iM
	goto cM
i:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = cD
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = A
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = cB
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 20
	goto v
cN:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	bu = iV
	goto cO
cP:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	bv = d6
	bw = base.B2i32(d6&1074288640 == 0)
	goto cQ
cR:
	d7 = iX
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn7531(m, A)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		cz = bv
		cA = bw
		cB = ct
		cC = cu
		cD = 0
		goto i
	}
	goto cU
cV:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K&8192 == 0 {
		V = K
		goto d
	}
	if A == 0 {
		V = K
		goto d
	}
	if A&3 != 0 {
		V = K
		goto d
	}
	if K&1073745920 == 0 {
		V = K
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	bx = K
	cv = 1
	by = base.B2i32(uint32(K&532676608) < 12582912)
	bz = i1
	goto cW
cX:
	if by != 0 {
		cx = bx
		cy = cv
		goto c5
	}
	d9 = 127
	ea = int32(uint32(bx)>>22) & d9
	bA = ea
	bB = base.B2i32(ea != d9)
	goto cY
cZ:
	eb = i3
	goto c0
c1:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(bu == 1) != 0 {
		goto db
	}
	ed = bA
dc:
	cw = ed
	goto c2
db:
	m.StepsLeft = b - 1
	i5 = Fn3568(m, A)
	a = m.M
	b = m.StepsLeft
	ec = 1
	i6 = m.G1
	if i6 == ec {
		cz = bA
		cA = bB
		cB = by
		cC = bz
		cD = ec
		goto i
	}
	ed = i5
	goto dc
c3:
	m.StepsLeft = b - 1
	i8 = Fn3575(m, cw)
	a = m.M
	b = m.StepsLeft
	ee = i8 + 12
	i9 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = ee
	eg = i9
	goto c4
c6:
	m.StepsLeft = b - 1
	Fn7521(m, A, bz, 0, cy)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		cz = cx
		cA = cy
		cB = by
		cC = bz
		cD = 2
		goto i
	}
	goto c7
c8:
	jd = *(*int32)(unsafe.Add(a, uint32(A)))
	eh = jd
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(A))) = V & -3145729
	goto v
bp:
	jq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = jq
	goto bq
br:
	if bC != 0 {
		aO = bC
		goto bv
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bD = js
	goto bs
bt:
	m.StepsLeft = b - 1
	ju = Fn7651(m, c, bD)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = bD
		h = ao
		i = ap
		j = aq
		k = U
		l = ar
		n = 17
		goto a
	}
	cE = ju
	goto bu
bw:
	ej = c + 16
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jy&32 != 0 {
		goto dd
	}
	cF = ej
de:
	aP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	el = ek + aO
	if aP < el {
		goto df
	}
	en = el
	cG = ek
dg:
	cH = aP - en
	if cH != 0 {
		goto dh
	}
di:
	jA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = aP - jA
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = eq
	aQ = base.B2i32(12582911 < uint32(eq&532676608))
	as = cF + ep
	cI = cH
	cJ = cG
	goto bx
dd:
	jz = *(*int32)(unsafe.Add(a, uint32(ej)))
	cF = jz
	goto de
df:
	em = aP - aO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = em
	en = aP
	cG = em
	goto dg
dh:
	eo = aO + cF
	base.MemoryCopy(m, eo, cG+eo, cH)
	goto di
by:
	bF = bE
	et = aQ
	goto bA
bz:
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(jD)
	bH = bE
	goto e
bB:
	eu = jB
	goto bC
bD:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 18) != 0 {
		goto dj
	}
	ev = bF
dk:
	bG = ev
	goto bE
dj:
	m.StepsLeft = b - 1
	jF = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		g = bF
		h = aQ
		i = as
		j = cI
		k = U
		l = cJ
		n = 18
		goto a
	}
	ev = jF
	goto dk
bF:
	ew = 0
	if bG < ew {
		cK = ew
		goto w
	}
	ex = bG & 16777215
	jI = *(*int32)(unsafe.Add(a, _consts[84]))
	if jI <= ex {
		cK = 0
		goto w
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ex<<4)+uint32(_consts[85])))
	cK = jJ
w:
	at = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	jK = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(jK)
	if at < 2 {
		bH = at
		goto e
	}
	if at == 0 {
		bH = at
		goto e
	}
	base.MemoryFill(m, as, int32(0), at)
	ey = at
	goto bG
bH:
	jM = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = jM & -3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	eA = ez
	goto bI
bJ:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
H:
	eG = 1
	m.StepsLeft = b - 1
	Fn8601(m, cL, eG, 2)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == eG {
		g = cL
		h = eB
		i = eC
		j = eD
		k = eE
		l = eF
		n = 19
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8191(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ef, eg, eh, ei, ej, aY, ek, el, em, R, cc, cd, en, eo, ep int32
	var eq, er, es, et, aZ, eu, a0, ev, ew, a1, ex, a2, a3, ey, ce, ez int32
	var eA, eB, eC, eD, p, eE, eF, eG, eH, eI, eJ, eK, eL, cf, cg, ch int32
	var ci, cj, ck, q, a4, eM, eN, eO, eP, eQ, eR, eS, e, eT, cl, cm int32
	var cn, a5, a6, a7, H, w, r, c, eU, co, eV, I, J, K, eW, eX int32
	var a8, L, cp, eY, cq, eZ, cr, cs, s, x, S, al, ct, e0, e1, cu int32
	var a9, e2, e3, e4, e5, e6, ba, e7, e8, e9, T, cv, cw, fa, fb, fc int32
	var fd, fe, ff, fg, cx, fh, cy, fi, am, an, fj, cz, bb, fk, fl, y int32
	var fm, bc, cA, fn, cB, cC, fo, fp, fq, fr, fs, ft, bd, fu, fv, fw int32
	var cD, fx, cE, N, fy, cF, U, ao, cG, fz, fA, be, fB, fC, fD, fE int32
	var fF, bf, fG, fH, fI, V, cH, cI, fJ, fK, fL, fM, fN, fO, fP, cJ int32
	var fQ, cK, fR, ap, aq, fS, cL, bg, fT, fU, z, fV, bh, cM, fW, cN int32
	var cO, fX, fY, fZ, f0, f1, f2, bi, f3, f4, f5, cP, cQ, f6, cR, W int32
	var f7, cS, X, ar, cT, f8, f9, bj, ga, gb, gc, gd, ge, bk, gf, gg int32
	var gh, Y, cU, cV, gi, gj, gk, gl, gm, gn, gp, cW, gq, cX, gr, as int32
	var at, gs, cY, bl, gt, gu, A, gv, bm, cZ, gw, c0, c1, gx, gy, gz int32
	var gA, gB, gC, bn, gD, gE, gF, c2, gG, c3, au, gH, av, gI, c4, c5 int32
	var c6, bo, bp, bq, aw, Z, gJ, gK, ax, ay, gL, gM, gN, aa, gO, gP int32
	var O, c7, gQ, c8, gR, c9, da, db, t, u, ab, az, dc, gS, gT, br int32
	var gU, gV, gW, gX, gY, bs, gZ, g0, g1, ac, dd, de, g2, g3, g4, g5 int32
	var g6, g7, g8, df, g9, dg, ha, aA, aB, hb, dh, bt, hc, hd, B, he int32
	var bu, di, hf, dj, dk, hg, hh, hi, hj, hk, hl, bv, hm, hn, ho, dl int32
	var hp, dm, C, hq, dn, ad, aC, do, hr, hs, bw, ht, hu, hv, hw, hx int32
	var bx, hy, hz, hA, ae, dp, dq, hB, hC, hD, hE, hF, hG, hH, dr, hI int32
	var ds, hJ, aD, aE, hK, dt, by, hL, hM, D, hN, bz, du, hO, dv, dw int32
	var hP, hQ, hR, hS, hT, hU, bA, hV, hW, hX, dx, hY, dy, P, hZ, dz int32
	var af, aF, dA, h0, h1, bB, h2, h3, h4, h5, h6, bC, h7, h8, h9, ag int32
	var dB, dC, ia, ib, ic, id, ie, ig, ih, dD, ii, dE, ij, aG, aH, ik int32
	var dF, bD, il, im, E, in, bE, dG, io, dH, dI, ip, iq, ir, is, it int32
	var iu, bF, iv, iw, ix, dJ, iy, dK, ah, iz, bG, dL, dM, dN, dO, ai int32
	var bH, iA, bI, iB, iC, iD, iE, iF, bJ, iG, iH, iI, aj, dP, dQ, iJ int32
	var iK, iL, iM, iN, iO, iP, dR, iQ, dS, iR, aI, aJ, iS, dT, bK, iT int32
	var iU, F, iV, bL, dU, iW, dV, dW, iX, iY, iZ, i0, i1, i2, bM, i3 int32
	var i4, i5, dX, i6, bN, i7, bO, aK, bP, bQ, bR, bS, i8, i9, bT, aL int32
	var bU, bV, bW, bX, ja, bY, dY, dZ, jb, aM, bZ, b0, b1, b2, b3, b4 int32
	var jc, b5, jd, je, jf, jg, jh, b6, ji, jj, jk, ak, d0, d1, jl, jm int32
	var jn, jo, jp, jq, jr, d2, js, d3, jt, aN, aO, ju, d4, b7, jv, jw int32
	var G, jx, b8, d5, jy, d6, d7, jz, jA, jB, jC, jD, jE, b9, jF, jG int32
	var jH, d8, jI, d9, aP, f, aQ, aR, aS, aT, aU, jJ, jK, ea, aV, jL int32
	var aW, eb, aX, jM, g, h, i, j, k, l, n, o, jN, jO, jP, jQ int32
	var jR, jS, v, jT, jU, jV, Q, jW, ca, jX, jY, jZ, ec, j0, ed, ee int32
	var j1, j2, j3, j4, j5, j6, cb, j7, j8, j9 int32
	_ = jZ
	d = 0
	ef = m.G1
	if ef == 2 {
		goto s
	}
	R = l0
	cc = d
	cd = d
t:
	en = m.G1
	if en == 2 {
		goto u
	}
	aZ = d
v:
	eu = m.G1
	if eu == 0 {
		goto w
	}
	a2 = cc
	a3 = cd
x:
	ey = m.G1
	ce = 0
	if base.B2i32(ey == ce)|base.B2i32(aZ == ce) != 0 {
		goto y
	}
	ca = a2
z:
	jX = m.G1
	if base.B2i32(jX == 0)&base.B2i32(R != ca) != 0 {
		goto b
	}
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(aZ == 1) != 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return
s:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 12
	ej = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(aY)))
	el = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	em = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	R = ek
	cc = em
	cd = el
	goto t
g:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = ee
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = R
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = ed
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 12
	m.StepsLeft = b
	return
u:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aZ = et
	goto v
w:
	a0 = *(*int32)(unsafe.Add(a, _consts[80]))
	ev = *(*int32)(unsafe.Add(a, uint32(a0+560)))
	if ev&-3 == 0 {
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(a0+572))))
	if ew&4 == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+568)))
	ex = base.B2i32(a1&-3 == 0)
	if a1&-3 == 0 {
		goto b
	}
	a2 = ex
	a3 = a1
	goto x
y:
	ez = m.G1
	if ez == 2 {
		goto B
	}
	cf = d
	cg = d
	ch = d
	ci = d
	cj = d
	ck = d
	q = d
	a4 = R
C:
	eM = m.G1
	if eM == 2 {
		goto D
	}
	e = d
E:
	eT = m.G1
	if eT == 0 {
		goto F
	}
	cn = cf
G:
	a5 = cn
	a6 = cg
	a7 = ch
	H = ci
	w = cj
	r = ck
	c = a4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto H
	}
	I = a5
	J = a6
	K = a7
I:
	eW = m.G1
	if eW == 0 {
		goto J
	}
	s = I
	x = J
	S = K
	al = H
K:
	ct = 1
	e0 = m.G1
	if e0|al == 0 {
		N = S<<(uint(ct)%32) | ct
		goto L
	}
	e1 = m.G1
	cu = 0
	if base.B2i32(e1 == cu)|base.B2i32(e == cu) != 0 {
		goto M
	}
	cE = S
N:
	N = cE
L:
	fy = m.G1
	if fy == 0 {
		goto O
	}
	U = al
	ao = w
P:
	cG = 1
	fz = m.G1
	if fz|ao == 0 {
		W = U<<(uint(cG)%32) | cG
		goto Q
	}
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
	cR = U
S:
	W = cR
Q:
	f7 = m.G1
	if f7 == 0 {
		goto T
	}
	X = ao
	ar = r
U:
	cT = 1
	f8 = m.G1
	if f8|ar == 0 {
		au = X<<(uint(cT)%32) | cT
		goto V
	}
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 2) != 0 {
		goto W
	}
	c3 = X
X:
	au = c3
V:
	gH = m.G1
	if gH == 0 {
		goto Y
	}
	c6 = s
	bo = x
	bp = N
	bq = W
	aw = au
	Z = ar
Z:
	gJ = m.G1
	if gJ == 0 {
		goto aa
	}
	ax = c6
	ay = bo
ab:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 3) != 0 {
		goto ac
	}
	aa = bp
ad:
	gO = m.G1
	if gO == 0 {
		goto ae
	}
	t = ax
	u = ay
	ab = aa
	az = bq
af:
	dc = 1
	gS = m.G1
	if gS|az == 0 {
		C = ab<<(uint(dc)%32) | dc
		goto ag
	}
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
	dm = ab
ai:
	C = dm
ag:
	hq = m.G1
	if hq == 0 {
		goto aj
	}
	ad = az
	aC = aw
ak:
	do = 1
	hr = m.G1
	if hr|aC == 0 {
		P = ad<<(uint(do)%32) | do
		goto al
	}
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	dy = ad
an:
	P = dy
al:
	hZ = m.G1
	if hZ == 0 {
		goto ao
	}
	af = aC
	aF = Z
ap:
	dA = 1
	h0 = m.G1
	if h0|aF == 0 {
		ah = af<<(uint(dA)%32) | dA
		goto aq
	}
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 6) != 0 {
		goto ar
	}
	dK = af
as:
	ah = dK
aq:
	iz = m.G1
	if iz == 0 {
		goto at
	}
	ai = t
	bH = aF
au:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(e == 7) != 0 {
		goto av
	}
	bN = bH
aw:
	i7 = m.G1
	if i7 == 0 {
		aP = ai
		f = u
		aQ = C
		aR = P
		aS = ah
		aT = bN
		aU = c
		goto d
	}
	bO = ai
	aK = u
	bP = C
	bQ = P
	bR = ah
	bS = bN
ax:
	i8 = m.G1
	if i8 == 0 {
		goto ay
	}
	bT = bO
	aL = aK
	bU = bP
	bV = bQ
	bW = bR
	bX = bS
az:
	ja = m.G1
	if ja == 0 {
		goto aA
	}
	dY = c
aB:
	dZ = 0
	jb = m.G1
	if jb == dZ {
		Q = dZ
		goto c
	}
	aM = bT
	bZ = aL
	b0 = bU
	b1 = bV
	b2 = bW
	b3 = bX
	b4 = dY
aC:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(e == 8) != 0 {
		goto aD
	}
	d9 = b3
aE:
	aP = aM
	f = bZ
	aQ = b0
	aR = b1
	aS = b2
	aT = d9
	aU = b4
d:
	jJ = m.G1
	if jJ == 0 {
		goto aF
	}
	eb = aP
aG:
	aX = eb
e:
	jM = m.G1
	if jM == 0 {
		Q = aX
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	jW = m.G1
	if jW == 1 {
		ed = a2
		ee = 0
		goto g
	}
	ca = Q
	goto z
B:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 32
	eD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(p)))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cf = eF
	cg = eG
	ch = eH
	ci = eI
	cj = eJ
	ck = eL
	q = eK
	a4 = eE
	goto C
a:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = o
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = l
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 32
	Q = 0
	goto c
D:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	e = eS
	goto E
F:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	if cm == cl {
		Q = cl
		goto c
	}
	cn = cm
	goto G
H:
	co = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	I = 0
	J = co
	K = eV & 15
	goto I
J:
	switch K {
	case 0:
	default:
		aX = I
		goto e
	case 4:
		c6 = I
		bo = J
		bp = K
		bq = H
		aw = w
		Z = r
		goto Z
	case 6:
		bO = I
		aK = J
		bP = K
		bQ = H
		bR = w
		bS = r
		goto ax
	case 11:
		bT = I
		aL = J
		bU = K
		bV = H
		bW = w
		bX = r
		goto az
	}
	eX = *(*int32)(unsafe.Add(a, uint32(J+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(eX+4)))
	L = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if L == 0 {
		goto i
	}
	if L&3 != 0 {
		goto i
	}
	if cp&31 == 5 {
		cr = L
		goto aH
	}
i:
	if cp&8192 != 0 {
		goto aI
	}
	eY = *(*int32)(unsafe.Add(a, uint32(L+20)))
	cq = eY
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = eZ
aH:
	cs = *(*int32)(unsafe.Add(a, uint32(a8+44)))
	s = a8
	x = cr
	S = cs
	al = base.B2i32(cs+1073741824 < 0)
	goto K
aI:
	cq = L + 12
	goto aJ
M:
	a9 = 0
	e2 = m.G1
	if e2 == 2 {
		goto aK
	}
	T = S
	cv = a9
	cw = a9
aL:
	fa = m.G1
	if fa == 2 {
		goto aM
	}
	cx = a9
aN:
	fh = m.G1
	if fh == 0 {
		goto aO
	}
	am = cv
	an = cw
aP:
	fj = m.G1
	cz = 0
	if base.B2i32(fj == cz)|base.B2i32(cx == cz) != 0 {
		goto aQ
	}
	y = am
aR:
	fm = m.G1
	if fm == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fx = m.G1
	if fx == 1 {
		g = s
		h = x
		i = S
		j = al
		k = w
		l = r
		n = c
		o = 0
		goto a
	}
	cE = cD
	goto N
aK:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 12
	e6 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	T = e7
	cv = e8
	cw = e9
	goto aL
aT:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = T
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = an
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 12
	cD = 0
	goto j
aM:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	cx = fg
	goto aN
aO:
	cy = T >> 31
	fi = *(*int32)(unsafe.Add(a, _consts[24]))
	am = fi
	an = cy ^ T - cy
	goto aP
aQ:
	bb = 1
	m.StepsLeft = b - 1
	fk = Fn3252(m, am, bb, bb)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == bb {
		goto aT
	}
	y = fk
	goto aR
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if bc&16384 != 0 {
		goto aU
	}
	fn = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = an
	cB = bc
	cC = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cC
	if T < 0 {
		goto aW
	}
aX:
	cD = y
	goto j
aU:
	cA = bc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	cB = cA
	cC = an
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(y))) = cB & -8193
	goto aX
O:
	cF = *(*int32)(unsafe.Add(a, uint32(s+48)))
	U = cF
	ao = base.B2i32(cF+1073741824 < 0)
	goto P
R:
	be = 0
	fB = m.G1
	if fB == 2 {
		goto aY
	}
	V = U
	cH = be
	cI = be
aZ:
	fJ = m.G1
	if fJ == 2 {
		goto a0
	}
	cJ = be
a1:
	fQ = m.G1
	if fQ == 0 {
		goto a2
	}
	ap = cH
	aq = cI
a3:
	fS = m.G1
	cL = 0
	if base.B2i32(fS == cL)|base.B2i32(cJ == cL) != 0 {
		goto a4
	}
	z = ap
a5:
	fV = m.G1
	if fV == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cQ = 1
	f6 = m.G1
	if f6 == cQ {
		g = s
		h = x
		i = N
		j = U
		k = ao
		l = r
		n = c
		o = cQ
		goto a
	}
	cR = cP
	goto S
aY:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 12
	fF = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(bf)))
	fH = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	V = fG
	cH = fH
	cI = fI
	goto aZ
a7:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = V
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aq
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 12
	cP = 0
	goto k
a0:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cJ = fP
	goto a1
a2:
	cK = V >> 31
	fR = *(*int32)(unsafe.Add(a, _consts[24]))
	ap = fR
	aq = cK ^ V - cK
	goto a3
a4:
	bg = 1
	m.StepsLeft = b - 1
	fT = Fn3252(m, ap, bg, bg)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == bg {
		goto a7
	}
	z = fT
	goto a5
a6:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if bh&16384 != 0 {
		goto a8
	}
	fW = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = aq
	cN = bh
	cO = 1
a9:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = cO
	if V < 0 {
		goto ba
	}
bb:
	cP = z
	goto k
a8:
	cM = bh&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(z))) = cM
	cN = cM
	cO = aq
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(z))) = cN & -8193
	goto bb
T:
	cS = *(*int32)(unsafe.Add(a, uint32(s+52)))
	X = cS
	ar = base.B2i32(cS+1073741824 < 0)
	goto U
W:
	bj = 0
	ga = m.G1
	if ga == 2 {
		goto bc
	}
	Y = X
	cU = bj
	cV = bj
bd:
	gi = m.G1
	if gi == 2 {
		goto be
	}
	cW = bj
bf:
	gq = m.G1
	if gq == 0 {
		goto bg
	}
	as = cU
	at = cV
bh:
	gs = m.G1
	cY = 0
	if base.B2i32(gs == cY)|base.B2i32(cW == cY) != 0 {
		goto bi
	}
	A = as
bj:
	gv = m.G1
	if gv == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gG = m.G1
	if gG == 1 {
		g = s
		h = x
		i = N
		j = W
		k = X
		l = ar
		n = c
		o = 2
		goto a
	}
	c3 = c2
	goto X
bc:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 12
	ge = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(bk)))
	gg = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	Y = gf
	cU = gg
	cV = gh
	goto bd
bl:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Y
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = at
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	c2 = 0
	goto l
be:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cW = gp
	goto bf
bg:
	cX = Y >> 31
	gr = *(*int32)(unsafe.Add(a, _consts[24]))
	as = gr
	at = cX ^ Y - cX
	goto bh
bi:
	bl = 1
	m.StepsLeft = b - 1
	gt = Fn3252(m, as, bl, bl)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == bl {
		goto bl
	}
	A = gt
	goto bj
bk:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if bm&16384 != 0 {
		goto bm
	}
	gw = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = at
	c0 = bm
	c1 = 1
bn:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = c1
	if Y < 0 {
		goto bo
	}
bp:
	c2 = A
	goto l
bm:
	cZ = bm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	c0 = cZ
	c1 = at
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(A))) = c0 & -8193
	goto bp
Y:
	av = *(*int32)(unsafe.Add(a, uint32(s+56)))
	gI = base.B2i32(av+1073741824 < 0)
	if av+1073741824 < 0 {
		aM = av
		bZ = x
		b0 = N
		b1 = W
		b2 = au
		b3 = gI
		b4 = c
		goto aC
	}
	c4 = 1
	c5 = av << (uint(c4) % 32)
	aP = c5
	f = x
	aQ = N
	aR = W
	aS = au
	aT = c5 | c4
	aU = c
	goto d
aa:
	gK = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	ax = 0
	ay = gK
	goto ab
ac:
	m.StepsLeft = b - 1
	gM = Fn6429(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		g = ax
		h = ay
		i = bp
		j = bq
		k = aw
		l = Z
		n = c
		o = 3
		goto a
	}
	aa = gM
	goto ad
ae:
	if aa == 0 {
		aX = ax
		goto e
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	O = *(*int32)(unsafe.Add(a, uint32(gP+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if O == 0 {
		goto m
	}
	if O&3 != 0 {
		goto m
	}
	if c7&31 == 5 {
		c9 = O
		goto bq
	}
m:
	if c7&8192 != 0 {
		goto br
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(O+20)))
	c8 = gQ
bs:
	gR = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = gR
bq:
	da = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	db = *(*int32)(unsafe.Add(a, uint32(da+44)))
	t = da
	u = c9
	ab = db
	az = base.B2i32(db+1073741824 < 0)
	goto af
br:
	c8 = O + 12
	goto bs
ah:
	br = 0
	gU = m.G1
	if gU == 2 {
		goto bt
	}
	ac = ab
	dd = br
	de = br
bu:
	g2 = m.G1
	if g2 == 2 {
		goto bv
	}
	df = br
bw:
	g9 = m.G1
	if g9 == 0 {
		goto bx
	}
	aA = dd
	aB = de
by:
	hb = m.G1
	dh = 0
	if base.B2i32(hb == dh)|base.B2i32(df == dh) != 0 {
		goto bz
	}
	B = aA
bA:
	he = m.G1
	if he == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hp = m.G1
	if hp == 1 {
		g = t
		h = u
		i = ab
		j = az
		k = aw
		l = Z
		n = c
		o = 4
		goto a
	}
	dm = dl
	goto ai
bt:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 12
	gY = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	ac = gZ
	dd = g0
	de = g1
	goto bu
bC:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ac
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aB
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 12
	dl = 0
	goto n
bv:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	df = g8
	goto bw
bx:
	dg = ac >> 31
	ha = *(*int32)(unsafe.Add(a, _consts[24]))
	aA = ha
	aB = dg ^ ac - dg
	goto by
bz:
	bt = 1
	m.StepsLeft = b - 1
	hc = Fn3252(m, aA, bt, bt)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == bt {
		goto bC
	}
	B = hc
	goto bA
bB:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if bu&16384 != 0 {
		goto bD
	}
	hf = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = aB
	dj = bu
	dk = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = dk
	if ac < 0 {
		goto bF
	}
bG:
	dl = B
	goto n
bD:
	di = bu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	dj = di
	dk = aB
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(B))) = dj & -8193
	goto bG
aj:
	dn = *(*int32)(unsafe.Add(a, uint32(t+48)))
	ad = dn
	aC = base.B2i32(dn+1073741824 < 0)
	goto ak
am:
	bw = 0
	ht = m.G1
	if ht == 2 {
		goto bH
	}
	ae = ad
	dp = bw
	dq = bw
bI:
	hB = m.G1
	if hB == 2 {
		goto bJ
	}
	dr = bw
bK:
	hI = m.G1
	if hI == 0 {
		goto bL
	}
	aD = dp
	aE = dq
bM:
	hK = m.G1
	dt = 0
	if base.B2i32(hK == dt)|base.B2i32(dr == dt) != 0 {
		goto bN
	}
	D = aD
bO:
	hN = m.G1
	if hN == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hY = m.G1
	if hY == 1 {
		g = t
		h = u
		i = C
		j = ad
		k = aC
		l = Z
		n = c
		o = 5
		goto a
	}
	dy = dx
	goto an
bH:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 12
	hx = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(bx)))
	hz = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ae = hy
	dp = hz
	dq = hA
	goto bI
bQ:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ae
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = aE
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 12
	dx = 0
	goto o
bJ:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	dr = hH
	goto bK
bL:
	ds = ae >> 31
	hJ = *(*int32)(unsafe.Add(a, _consts[24]))
	aD = hJ
	aE = ds ^ ae - ds
	goto bM
bN:
	by = 1
	m.StepsLeft = b - 1
	hL = Fn3252(m, aD, by, by)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == by {
		goto bQ
	}
	D = hL
	goto bO
bP:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if bz&16384 != 0 {
		goto bR
	}
	hO = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = aE
	dv = bz
	dw = 1
bS:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = dw
	if ae < 0 {
		goto bT
	}
bU:
	dx = D
	goto o
bR:
	du = bz&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = du
	dv = du
	dw = aE
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(D))) = dv & -8193
	goto bU
ao:
	dz = *(*int32)(unsafe.Add(a, uint32(t+52)))
	af = dz
	aF = base.B2i32(dz+1073741824 < 0)
	goto ap
ar:
	bB = 0
	h2 = m.G1
	if h2 == 2 {
		goto bV
	}
	ag = af
	dB = bB
	dC = bB
bW:
	ia = m.G1
	if ia == 2 {
		goto bX
	}
	dD = bB
bY:
	ii = m.G1
	if ii == 0 {
		goto bZ
	}
	aG = dB
	aH = dC
b0:
	ik = m.G1
	dF = 0
	if base.B2i32(ik == dF)|base.B2i32(dD == dF) != 0 {
		goto b1
	}
	E = aG
b2:
	in = m.G1
	if in == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iy = m.G1
	if iy == 1 {
		g = t
		h = u
		i = C
		j = P
		k = af
		l = aF
		n = c
		o = 6
		goto a
	}
	dK = dJ
	goto as
bV:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 12
	h6 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ag = h7
	dB = h8
	dC = h9
	goto bW
b4:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = 0
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ag
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = aH
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 12
	dJ = 0
	goto p
bX:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	dD = ih
	goto bY
bZ:
	dE = ag >> 31
	ij = *(*int32)(unsafe.Add(a, _consts[24]))
	aG = ij
	aH = dE ^ ag - dE
	goto b0
b1:
	bD = 1
	m.StepsLeft = b - 1
	il = Fn3252(m, aG, bD, bD)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == bD {
		goto b4
	}
	E = il
	goto b2
b3:
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if bE&16384 != 0 {
		goto b5
	}
	io = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(io))) = aH
	dH = bE
	dI = 1
b6:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = dI
	if ag < 0 {
		goto b7
	}
b8:
	dJ = E
	goto p
b5:
	dG = bE&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = dG
	dH = dG
	dI = aH
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(E))) = dH & -8193
	goto b8
at:
	bG = *(*int32)(unsafe.Add(a, uint32(t+56)))
	dL = 0
	dM = base.B2i32(bG+1073741824 < dL)
	if dM != dL {
		ai = bG
		bH = dM
		goto au
	}
	dN = 1
	dO = bG << (uint(dN) % 32)
	aP = dO
	f = u
	aQ = C
	aR = P
	aS = ah
	aT = dO | dN
	aU = c
	goto d
av:
	bI = 0
	iB = m.G1
	if iB == 2 {
		goto b9
	}
	aj = ai
	dP = bI
	dQ = bI
ca:
	iJ = m.G1
	if iJ == 2 {
		goto cb
	}
	dR = bI
cc:
	iQ = m.G1
	if iQ == 0 {
		goto cd
	}
	aI = dP
	aJ = dQ
ce:
	iS = m.G1
	dT = 0
	if base.B2i32(iS == dT)|base.B2i32(dR == dT) != 0 {
		goto cf
	}
	F = aI
cg:
	iV = m.G1
	if iV == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i6 = m.G1
	if i6 == 1 {
		g = ai
		h = u
		i = C
		j = P
		k = ah
		l = bH
		n = c
		o = 7
		goto a
	}
	bN = dX
	goto aw
b9:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 12
	iF = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	iH = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aj = iG
	dP = iH
	dQ = iI
	goto ca
ci:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = 0
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aj
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aJ
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 12
	dX = 0
	goto q
cb:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	dR = iP
	goto cc
cd:
	dS = aj >> 31
	iR = *(*int32)(unsafe.Add(a, _consts[24]))
	aI = iR
	aJ = dS ^ aj - dS
	goto ce
cf:
	bK = 1
	m.StepsLeft = b - 1
	iT = Fn3252(m, aI, bK, bK)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == bK {
		goto ci
	}
	F = iT
	goto cg
ch:
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if bL&16384 != 0 {
		goto cj
	}
	iW = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = aJ
	dV = bL
	dW = 1
ck:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = dW
	if aj < 0 {
		goto cl
	}
cm:
	dX = F
	goto q
cj:
	dU = bL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	dV = dU
	dW = aJ
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(F))) = dV & -8193
	goto cm
ay:
	i9 = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	a5 = bO
	a6 = aK
	a7 = bP
	H = bQ
	w = bR
	r = bS
	c = i9
	goto h
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	if bY != 0 {
		a5 = bT
		a6 = aL
		a7 = bU
		H = bV
		w = bW
		r = bX
		c = bY
		goto h
	}
	dY = bY
	goto aB
aD:
	b5 = 0
	jd = m.G1
	if jd == 2 {
		goto cn
	}
	ak = aM
	d0 = b5
	d1 = b5
co:
	jl = m.G1
	if jl == 2 {
		goto cp
	}
	d2 = b5
cq:
	js = m.G1
	if js == 0 {
		goto cr
	}
	aN = d0
	aO = d1
cs:
	ju = m.G1
	d4 = 0
	if base.B2i32(ju == d4)|base.B2i32(d2 == d4) != 0 {
		goto ct
	}
	G = aN
cu:
	jx = m.G1
	if jx == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jI = m.G1
	if jI == 1 {
		g = aM
		h = bZ
		i = b0
		j = b1
		k = b2
		l = b3
		n = b4
		o = 8
		goto a
	}
	d9 = d8
	goto aE
cn:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 12
	jh = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(b6)))
	jj = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ak = ji
	d0 = jj
	d1 = jk
	goto co
cw:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = 0
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ak
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = aO
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 12
	d8 = 0
	goto r
cp:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	d2 = jr
	goto cq
cr:
	d3 = ak >> 31
	jt = *(*int32)(unsafe.Add(a, _consts[24]))
	aN = jt
	aO = d3 ^ ak - d3
	goto cs
ct:
	b7 = 1
	m.StepsLeft = b - 1
	jv = Fn3252(m, aN, b7, b7)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == b7 {
		goto cw
	}
	G = jv
	goto cu
cv:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b8&16384 != 0 {
		goto cx
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = aO
	d6 = b8
	d7 = 1
cy:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = d7
	if ak < 0 {
		goto cz
	}
cA:
	d8 = G
	goto r
cx:
	d5 = b8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = d5
	d6 = d5
	d7 = aO
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(G))) = d6 & -8193
	goto cA
aF:
	if f == 0 {
		aW = f
		goto f
	}
	if f&3 != 0 {
		aW = f
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(f)))
	if jK&31 != 7 {
		aW = f
		goto f
	}
	ea = 0
	m.StepsLeft = b - 1
	aV = Fn3087(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if aV == ea {
		Q = ea
		goto c
	}
	if aV&3 != 0 {
		Q = 0
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if jL&31 != 5 {
		aX = 0
		goto e
	}
	aW = aV
f:
	if q != 0 {
		goto cB
	}
cC:
	eb = aU
	goto aG
cB:
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	*(*int32)(unsafe.Add(a, uint32(q+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(q+12))) = aS
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aR
	*(*int32)(unsafe.Add(a, uint32(q+4))) = aQ
	goto cC
A:
	m.StepsLeft = b - 1
	jZ = Fn4775(m, a3, R, 6)
	a = m.M
	b = m.StepsLeft
	ec = 1
	j0 = m.G1
	if j0 == ec {
		ed = ca
		ee = ec
		goto g
	}
	goto b
	goto b
}
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cq, cr, cs, ct, cu, n, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, b, e, K, f, bc, bd, be, L, bf, N, cF, cG, cH, cI, cJ int32
	var cK, cL, q, cM, bg, av, bh, cN, cO, bi, aw, bj, cP, bk, O, E int32
	var X, ax, cQ, F, cR, bl, cS, bm, cT, cU, cV, cW, cX, G, cY, cZ int32
	var c0, c1, c2, c3, c4, Y, h, r, bn, bo, bp, bq, c5, c6, c7, c8 int32
	var c9, da, db, Z, dc, br, ay, dd, az, bs, de, bt, df, bu, bv, bw int32
	var bx, aa, ab, aA, aB, aC, aD, dg, by, aE, dh, di, dj, dk, dl, P int32
	var dm, dn, do, dp, dq, dr, aF, ac, ad, ae, bz, bA, ds, dt, du, dv int32
	var dw, dx, dy, aG, dz, dA, aH, H, aI, dB, bB, dC, dD, bC, dE, bD int32
	var bE, aJ, af, aK, dF, aL, dG, dH, T, dI, bF, bG, bH, bI, dJ, dK int32
	var dL, dM, dN, dO, Q, dP, dQ, dR, bJ, dS, t, dT, bK, dU, dV, aM int32
	var dW, dX, dY, dZ, ag, bL, d0, aN, aO, aP, d1, d2, d3, d4, d5, d6 int32
	var I, d7, d8, d9, ea, eb, bM, ec, ed, bN, bO, g, ee, bP, ef, eg int32
	var ah, aQ, eh, aR, ei, ej, ek, el, em, aS, en, eo, ep, l, bQ, bR int32
	var eq, er, es, et, eu, ev, ew, bS, ex, ey, bT, aT, R, ez, eA, aU int32
	var eB, aV, bU, eC, eD, aW, bV, bW, eE, eF, aX, bX, eG, eH, bY, ai int32
	var bZ, aY, eI, b0, eJ, eK, aZ, eL, U, eM, b1, a0, eN, eO, eP, eQ int32
	var eR, eS, eT, a1, eU, eV, eW, b2, b3, eX, b4, aj, b5, b6, eY, V int32
	var eZ, e0, e1, b7, e2, ak, e3, a2, a3, e4, e5, a4, e6, al, b8, e7 int32
	var b9, am, ca, e8, cb, u, v, cc, e9, cd, ce, cf, cg, fa, ch, ci int32
	var cj, fb, S, an, ao, j, fc, ck, a5, fd, fe, ff, d, fg, a6, cl int32
	var cm, W, ap, fh, aq, fi, fj, fk, o, fl, ar, fm, a7, a8, fn, fo int32
	var a9, fp, cn, as, ba, J, fq, bb, fr, fs, ft, fu, at, co, fv, k int32
	var fw, au, cp, fx, s, fy, w, x, y, z, A, B, C, D, fz, fA int32
	var fB, fC, fD, fE, p, fF, fG, fH int32
	var fI, fJ, fK int64
	i = 0
	cq = m.G1
	if cq == 2 {
		goto C
	}
	b = l0
	e = l1
	K = l2
	f = l3
	bc = i
	bd = i
	be = i
	L = i
	bf = i
	N = i
D:
	cF = m.G1
	if cF == 2 {
		goto E
	}
	q = i
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	O = bc
	E = bd
	X = be
	ax = bf
H:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	F = X
J:
	cR = m.G1
	if F != 0 {
		goto K
	}
	bl = 1
L:
	if bl != 0 {
		goto M
	}
	g = O
N:
	ee = m.G1
	if ee == 0 {
		goto O
	}
	ah = K
	aQ = E
P:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 1) != 0 {
		goto Q
	}
	b4 = ah
R:
	aj = b4
	b5 = aQ
S:
	if g != 0 {
		goto T
	}
	b6 = 0
U:
	eY = m.G1
	if eY != 0 {
		goto V
	}
	V = b6
W:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(q == 2) != 0 {
		goto X
	}
	b7 = aj
Y:
	e2 = m.G1
	if e2 != 0 {
		goto Z
	}
	ak = base.B2i32(f == 0)
aa:
	e3 = m.G1
	if e3 == 0 {
		goto ab
	}
	a3 = ak
ac:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(q == 3) != 0 {
		goto ad
	}
ae:
	a4 = a3
s:
	e6 = m.G1
	if e6 == 0 {
		goto af
	}
	cb = a4
	u = g
	v = V
	cc = F
ag:
	e9 = m.G1
	if e9 == 0 {
		goto ah
	}
	S = cb
	an = cc
	ao = L
	j = N
ai:
	fc = m.G1
	if fc == 0 {
		goto aj
	}
	a5 = b
ak:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(q == 4) != 0 {
		goto al
	}
am:
	ff = m.G1
	if ff == 0 {
		s = j
		goto a
	}
	d = a5
an:
	fg = m.G1
	if fg == 0 {
		goto ao
	}
	W = an
	ap = ao
ap:
	fh = m.G1
	if fh == 0 {
		goto aq
	}
	aq = S
ar:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(q == 5) != 0 {
		goto as
	}
	o = u
at:
	fl = m.G1
	if fl == 0 {
		goto au
	}
	ar = aq
av:
	fm = m.G1
	if fm == 0 {
		goto aw
	}
	a8 = ar
ax:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 6) != 0 {
		goto ay
	}
az:
	a9 = a8
t:
	fp = m.G1
	if fp == 0 {
		goto aA
	}
	ba = a9
	J = o
aB:
	fq = m.G1
	if fq == 0 {
		goto aC
	}
	bb = ba
aD:
	fr = m.G1
	if fr == 0 {
		goto aE
	}
aF:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(q == 7) != 0 {
		goto aG
	}
j:
	fu = m.G1
	if fu == 0 {
		goto aH
	}
aI:
	k = J
c:
	fw = m.G1
	if fw == 0 {
		goto aJ
	}
aK:
	s = j
a:
	fy = m.G1
	if fy == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 40
	cu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(n)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = cv
	e = cE
	K = cw
	f = cx
	bc = cy
	bd = cz
	be = cA
	L = cB
	bf = cC
	N = cD
	goto D
b:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = D
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = C
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 40
	m.StepsLeft = c
	return 0
E:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	q = cL
	goto F
G:
	bg = 0
	av = base.B2i32(b == bg) | base.B2i32(b&3 != bg)
	if av != 0 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh&31 != 26 {
		goto u
	}
	if bh&127002 != 53274 {
		goto aM
	}
u:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if cN&96 == 0 {
		bi = b
		goto aN
	}
aM:
	cO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bi = cO
aN:
	if av != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw&31 != 26 {
		goto k
	}
	if aw&127002 == 53274 {
		goto k
	}
	if aw&131072 != 0 {
		goto aO
	}
	bj = 1610612736
aP:
	bk = bj
aQ:
	O = bi
	E = bk
	X = base.B2i32(e&67108864 == 0)
	ax = av
	goto H
k:
	cP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bk = cP
	goto aQ
aO:
	bj = 1879048193
	goto aP
I:
	if X != 0 {
		cb = K
		u = O
		v = E
		cc = X
		goto ag
	}
	F = E & 67108864
	goto J
K:
	bl = cR
	goto L
M:
	cS = m.G1
	bm = 0
	if base.B2i32(cS == bm)|base.B2i32(q == bm) != 0 {
		goto aR
	}
aS:
	eb = m.G1
	if eb != 0 {
		goto aT
	}
	if b == 0 {
		goto l
	}
	if b&3 != 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	if bM&31 != 26 {
		goto l
	}
	if bM&127002 != 53274 {
		goto aU
	}
l:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if ec&96 == 0 {
		bN = b
		goto aV
	}
aU:
	ed = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bN = ed
aV:
	bO = bN
aW:
	g = bO
	goto N
aR:
	cT = m.G1
	if cT == 2 {
		goto aX
	}
	Y = E
	h = b
	r = O
	bn = i
	bo = i
	bp = i
	bq = i
aY:
	c5 = m.G1
	if c5 == 2 {
		goto aZ
	}
	Z = i
a0:
	dc = m.G1
	if dc == 0 {
		goto a1
	}
	ab = Y
	aA = bn
	aB = bo
	aC = bp
	aD = bq
a2:
	dg = m.G1
	by = 0
	if base.B2i32(dg == by)|base.B2i32(Z == by) != 0 {
		goto a3
	}
	t = ab
a4:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(Z == 1) != 0 {
		goto a5
	}
a6:
	dV = m.G1
	if dV == 0 {
		goto a7
	}
	aM = r
a8:
	dW = m.G1
	if dW == 0 {
		goto a9
	}
ba:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(Z == 2) != 0 {
		goto bb
	}
m:
	dZ = m.G1
	if dZ == 0 {
		goto bc
	}
d:
	ea = m.G1
	if ea == 1 {
		w = b
		x = K
		y = O
		z = E
		A = F
		B = L
		C = N
		D = 0
		goto b
	}
	goto aS
aX:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 28
	cX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Y = c4
	h = cY
	r = c3
	bn = cZ
	bo = c0
	bp = c1
	bq = c2
	goto aY
n:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aP
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	goto d
aZ:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	Z = db
	goto a0
a1:
	br = Y & 268435456
	if br != 0 {
		goto bd
	}
	ay = 67108864
be:
	if r != 0 {
		goto bf
	}
	bu = 1
bg:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if bw&256 == bv {
		aa = bv
		goto o
	}
	bx = 1
	if h == 0 {
		aa = bx
		goto o
	}
	if h&3 != 0 {
		aa = bx
		goto o
	}
	aa = base.B2i32(bw&30 != 2)
o:
	ab = aa
	aA = bu
	aB = ay
	aC = br
	aD = Y&1677197312 | ay
	goto a2
bd:
	ay = 335544321
	goto be
bf:
	dd = *(*int32)(unsafe.Add(a, _consts[86]))
	if r&3 != 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az&31 != 26 {
		goto p
	}
	if az&127002 == 53274 {
		goto p
	}
	if az&131072 != 0 {
		goto bh
	}
	bs = 1610612736
bi:
	bt = bs
bj:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(dd+bt&524287*20+16))))
	bu = df + 1
	goto bg
p:
	de = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bt = de
	goto bj
bh:
	bs = 1879048193
	goto bi
a3:
	aE = 0
	dh = m.G1
	if dh == 2 {
		goto bk
	}
	aF = h
	ac = aD
	ad = aA
	ae = ab
	bz = aE
	bA = aE
bl:
	ds = m.G1
	if ds == 2 {
		goto bm
	}
	aG = aE
bn:
	dz = m.G1
	if dz == 0 {
		goto bo
	}
	H = bz
	aI = bA
bp:
	dB = m.G1
	bB = 0
	if base.B2i32(dB == bB)|base.B2i32(aG == bB) != 0 {
		goto bq
	}
	bC = ad
br:
	dE = m.G1
	if dE == 0 {
		goto bs
	}
	aJ = ac
	af = bC
	aK = ae
bt:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(aG == 1) != 0 {
		goto bu
	}
	T = af
bv:
	dI = m.G1
	if dI == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dS = m.G1
	if dS == 1 {
		aN = ab
		aO = r
		aP = 0
		goto n
	}
	t = bJ
	goto a4
bk:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+8))
	do = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aF = dm
	ac = dr
	ad = dn
	ae = do
	bz = dp
	bA = dq
	goto bl
w:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bI
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aI
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 24
	bJ = 0
	goto v
bm:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aG = dy
	goto bn
bo:
	dA = m.G0
	aH = dA - 32
	m.G0 = aH
	H = aH
	aI = aH + 4
	goto bp
bq:
	m.StepsLeft = c - 1
	dC = Fn7451(m, aI, ad)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bF = ac
		bG = ad
		bH = ae
		bI = 0
		goto w
	}
	bC = dC
	goto br
bs:
	bD = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = bD
	if ae != 0 {
		goto bx
	}
	bE = 53274
by:
	aJ = ac & -1610612737
	af = bD
	aK = bE
	goto bt
bx:
	bE = 53530
	goto by
bu:
	aL = 1
	m.StepsLeft = c - 1
	dG = Fn4459(m, af, aF, aK, aJ, aL, 36)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == aL {
		bF = aJ
		bG = af
		bH = aK
		bI = aL
		goto w
	}
	T = dG
	goto bv
bw:
	fI = *(*int64)(unsafe.Add(a, uint32(H)+20))
	*(*int64)(unsafe.Add(a, uint32(T+28))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(T+20))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(H)+4))
	*(*int64)(unsafe.Add(a, uint32(T+12))) = fK
	m.G0 = H + 32
	bJ = T
	goto v
a5:
	m.StepsLeft = c - 1
	Fn8493(m, r, 4668, t, 0)
	a = m.M
	c = m.StepsLeft
	bK = 1
	dU = m.G1
	if dU == bK {
		aN = t
		aO = r
		aP = bK
		goto n
	}
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = t
	aM = base.B2i32(t == 0)
	goto a8
a9:
	if aM != 0 {
		goto m
	}
	if t&3 != 0 {
		goto m
	}
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn4467(m, h, t)
	a = m.M
	c = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aN = t
		aO = aM
		aP = 2
		goto n
	}
	goto m
bc:
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag&31 != 26 {
		goto e
	}
	if ag&127002 == 53274 {
		goto e
	}
	if aC != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag & -131078
	goto d
e:
	bL = h + 8
	d0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aB | d0&66584576 | 1073741824
	goto d
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = ag | 131072
	goto d
aT:
	bO = O
	goto aW
O:
	if K != 0 {
		aj = K
		b5 = E
		goto S
	}
	bP = e & 524287 * 20
	ef = *(*int32)(unsafe.Add(a, _consts[86]))
	eg = *(*int32)(unsafe.Add(a, uint32(bP+ef+4)))
	ah = eg
	aQ = bP
	goto P
Q:
	aR = 0
	ei = m.G1
	if ei == 2 {
		goto bA
	}
	l = ah
	bQ = aR
	bR = aR
bB:
	eq = m.G1
	if eq == 2 {
		goto bC
	}
	bS = aR
bD:
	ex = m.G1
	if ex == 0 {
		goto bE
	}
	aT = bQ
	R = bR
bF:
	ez = m.G1
	if ez == 0 {
		goto bG
	}
	aU = aT
bH:
	eB = m.G1
	if eB == 0 {
		goto bI
	}
	aY = aU
bJ:
	eI = m.G1
	b0 = 0
	if base.B2i32(eI == b0)|base.B2i32(bS == b0) != 0 {
		goto bK
	}
	aZ = l
bL:
	eL = m.G1
	if eL == 0 {
		a0 = aZ
		goto x
	}
	U = aZ
q:
	eM = m.G1
	if eM != 0 {
		goto bM
	}
	b1 = U<<4 | 15
bN:
	a0 = b1
x:
	eN = m.G1
	if eN == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b3 = 1
	eX = m.G1
	if eX == b3 {
		w = b
		x = ah
		y = g
		z = aQ
		A = F
		B = L
		C = N
		D = b3
		goto b
	}
	b4 = b2
	goto R
bA:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aS)))
	eo = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	l = en
	bQ = ep
	bR = eo
	goto bB
bP:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = R
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 12
	b2 = 0
	goto y
bC:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bS = ew
	goto bD
bE:
	ey = m.G0
	bT = ey - 16
	m.G0 = bT
	aT = base.B2i32(uint32(l) < 175)
	R = bT
	goto bF
bG:
	if aT != 0 {
		a0 = l
		goto x
	}
	eA = *(*int32)(unsafe.Add(a, _consts[87]))
	aU = base.B2i32(uint32(eA) <= uint32(l))
	goto bH
bI:
	if aU != 0 {
		U = l
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aV
	bU = aV + 20
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aV+16))))
	if eC&1 == 0 {
		goto bQ
	}
	aW = bU
bR:
	bV = 0
	bW = int32(uint32(l) >> 9)
	eE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(eE) <= uint32(bW) {
		ai = bV
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(eF+bW<<2)))
	if aX == 0 {
		ai = bV
		goto z
	}
	bX = aX + 20
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if eG&1 != 0 {
		goto bS
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eH
bT:
	ai = bY + l&511<<3 + 8
z:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	if ai == 0 {
		U = l
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bZ == 0 {
		U = l
		goto q
	}
	aY = bZ
	goto bJ
bQ:
	eD = *(*int32)(unsafe.Add(a, uint32(bU)))
	aW = eD
	goto bR
bS:
	bY = bX
	goto bT
bK:
	m.StepsLeft = c - 1
	eJ = Fn7932(m, aY)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bP
	}
	aZ = eJ
	goto bL
bM:
	b1 = U
	goto bN
bO:
	m.G0 = R + 16
	b2 = a0
	goto y
T:
	b6 = g + 12
	goto U
V:
	V = b5
	goto W
X:
	m.StepsLeft = c - 1
	e0 = Fn7467(m, V, aj, f)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		w = b
		x = aj
		y = g
		z = V
		A = F
		B = L
		C = N
		D = 2
		goto b
	}
	b7 = e0
	goto Y
Z:
	ak = b7
	goto aa
ab:
	if ak != 0 {
		a4 = ak
		goto s
	}
	a2 = f & 3
	if a2 != 0 {
		a4 = a2
		goto s
	}
	a3 = a2
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn4467(m, g, f)
	a = m.M
	c = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		w = b
		x = a3
		y = g
		z = V
		A = F
		B = L
		C = N
		D = 3
		goto b
	}
	goto ae
af:
	if b == 0 {
		goto f
	}
	if b&3 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al&31 != 26 {
		goto f
	}
	if al&127002 == 53274 {
		goto f
	}
	if e&268435456 != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al & -131078
A:
	b9 = 255
	if b == g {
		s = b9
		goto a
	}
	if g == 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am&31 != 26 {
		goto g
	}
	if am&127002 == 53274 {
		goto g
	}
	if e&268435456 != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am & -131078
B:
	s = b9
	goto a
f:
	b8 = b + 8
	e7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = e7&1677197312 | e&-1677197313
	goto A
bU:
	*(*int32)(unsafe.Add(a, uint32(b))) = al | 131072
	goto A
g:
	ca = g + 8
	e8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = e8&1677197312 | e&-1677197313
	goto B
bV:
	*(*int32)(unsafe.Add(a, uint32(g))) = am | 131072
	goto B
ah:
	cd = *(*int32)(unsafe.Add(a, _consts[86]))
	ce = 524287
	cf = 20
	cg = 16
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cd+e&ce*cf+cg))))
	ch = fa - 1
	ci = ch & 255
	cj = v&ce*cf + cd
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cj+cg))))
	S = ci
	an = cj
	ao = base.B2i32(uint32(fb) <= uint32(ci))
	j = ch
	goto ai
aj:
	if ao != 0 {
		d = b
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u+S<<2+12))) = f
	if f == 0 {
		s = j
		goto a
	}
	ck = f & 3
	if ck != 0 {
		s = j
		goto a
	}
	a5 = ck
	goto ak
al:
	m.StepsLeft = c - 1
	Fn4467(m, u, f)
	a = m.M
	c = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		w = a5
		x = S
		y = u
		z = v
		A = an
		B = ao
		C = j
		D = 4
		goto b
	}
	goto am
ao:
	a6 = int32(uint32(v)>>19) & 127
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(an+17))))
	if uint32(cl) < uint32(a6) {
		goto bW
	}
	cm = cl
bX:
	W = base.B2i32(uint32(S) < uint32(cm))
	ap = a6
	goto ap
bW:
	cm = a6
	goto bX
aq:
	if W != 0 {
		ba = S
		J = u
		goto aB
	}
	aq = d + 12
	goto ar
as:
	m.StepsLeft = c - 1
	fj = Fn8506(m, d, u, v, e, f)
	a = m.M
	c = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		w = d
		x = aq
		y = u
		z = v
		A = W
		B = ap
		C = j
		D = 5
		goto b
	}
	o = fj
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(aq))) = o
	ar = base.B2i32(o == 0)
	goto av
aw:
	if ar != 0 {
		a9 = ar
		goto t
	}
	a7 = o & 3
	if a7 != 0 {
		a9 = a7
		goto t
	}
	a8 = a7
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn4467(m, d, o)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		w = d
		x = a8
		y = o
		z = v
		A = W
		B = ap
		C = j
		D = 6
		goto b
	}
	goto az
aA:
	cn = e&-1677721601 | 1073741824
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&31 != 26 {
		goto h
	}
	if as&127002 == 53274 {
		goto h
	}
	if cn&268435456 != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as & -131078
	k = o
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cn
	k = o
	goto c
bY:
	*(*int32)(unsafe.Add(a, uint32(d))) = as | 131072
	k = o
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(J+ba<<2+12))) = f
	bb = base.B2i32(f == 0)
	goto aD
aE:
	if bb != 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn4467(m, J, f)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		w = d
		x = bb
		y = J
		z = v
		A = W
		B = ap
		C = j
		D = 7
		goto b
	}
	goto j
aH:
	if ax != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at&31 != 26 {
		goto r
	}
	if at&127002 == 53274 {
		goto r
	}
	if e&268435456 != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at & -131078
	k = J
	goto c
r:
	co = d + 8
	fv = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = fv&1677197312 | e&-1744306177
	goto aI
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = at | 131072
	k = J
	goto c
aJ:
	if d == k {
		s = j
		goto a
	}
	if k == 0 {
		goto i
	}
	if k&3 != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if au&31 != 26 {
		goto i
	}
	if au&127002 == 53274 {
		goto i
	}
	if e&268435456 != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au & -131078
	s = j
	goto a
i:
	cp = k + 8
	fx = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = e&-1744306177 | fx&1677197312
	goto aK
b0:
	*(*int32)(unsafe.Add(a, uint32(k))) = au | 131072
	s = j
	goto a
aL:
	m.StepsLeft = c
	return s & 255
}
func Fn9113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, jG, jH, jI, jJ, jK, E, jL, jM, jN, jO, jP, jQ, jR, fm, w int32
	var av, aw, fn, ax, p, jS, jT, jU, jV, jW, jX, jY, f, jZ, j0, fo int32
	var S, e, j1, j2, fp, fq, cL, bi, q, j3, ay, fr, cM, cN, cO, j4 int32
	var fs, j5, j6, ft, r, j7, fu, j8, fv, fw, fx, cP, s, bj, j9, fy int32
	var y, T, ka, bk, kb, cQ, fz, fA, cR, az, kc, kd, fB, ke, cS, kf int32
	var fC, aA, cT, kg, bl, kh, ki, kj, kk, kl, aB, km, kn, ko, kp, kq int32
	var cU, bm, fD, cV, fE, kr, ks, kt, ku, kv, kw, kx, cW, ky, fF, cX int32
	var cY, cZ, kz, fG, kA, kB, U, kC, fH, kD, kE, fI, c0, kF, fJ, kG int32
	var kH, fK, fL, fM, kI, kJ, kK, kL, kM, kN, aC, kO, kP, kQ, fN, kR int32
	var c1, kS, fO, c, fP, kT, kU, V, fQ, kV, fR, fS, bn, c2, kW, c3 int32
	var c4, kX, kY, c5, kZ, fT, bo, k0, c6, k1, aD, k2, k3, k4, k5, fU int32
	var bp, bq, k6, k7, fV, fW, c7, br, fX, W, k8, fY, c8, fZ, bs, f0 int32
	var f1, f2, c9, da, db, z, k9, la, lb, A, lc, f3, dc, bt, ld, le int32
	var f4, f5, f6, lf, lg, f7, bu, lh, li, f8, dd, X, bv, bw, lj, f9 int32
	var lk, Y, ga, ll, gb, lm, gc, F, G, ln, gd, lo, lp, lq, lr, ls int32
	var lt, lu, lv, de, lw, lx, ly, lz, lA, lB, lC, ge, lD, lE, df, gf int32
	var bx, lF, gg, lG, lH, gh, lI, lJ, lK, lL, lM, lN, gi, lO, lP, lQ int32
	var lR, lS, dg, lT, dh, lU, by, lV, bz, lW, lX, lY, lZ, l2, di, l3 int32
	var l4, l5, aE, gj, gk, l6, l7, l8, l9, ma, mb, mc, dj, md, me, mf int32
	var bA, dk, mg, bB, mh, mi, mj, Z, aa, aF, gl, mk, ml, mm, gm, aG int32
	var gn, mn, bC, mo, gp, mp, mq, dl, mr, gq, dm, ms, mt, gr, mu, gs int32
	var aH, mv, mw, gt, dn, mx, my, gu, bD, mz, gv, gw, gx, mA, mB, mC int32
	var mD, mE, mF, do, mG, mH, mI, gy, mJ, dp, mK, gz, gA, gB, mL, gC int32
	var bE, dq, dr, mM, gD, mN, gE, gF, bF, aI, aJ, mO, bG, mP, mQ, mR int32
	var mS, mT, ds, mU, mV, mW, t, gG, dt, mX, mY, mZ, m0, m1, m2, m3 int32
	var bH, m4, m5, du, m6, gH, m7, m8, m9, na, gI, ab, dv, bI, nb, gJ int32
	var nc, gK, H, nd, gL, ne, gM, nf, ng, dw, nh, bJ, ni, nj, gN, nk int32
	var dx, nl, gO, gP, nm, gQ, bK, dy, nn, gR, gS, gT, aK, gU, no, gV int32
	var gW, gX, dz, np, nq, nr, gY, ns, dA, dB, dC, dD, nt, nu, nv, nw int32
	var nx, ny, dE, nz, nA, nB, dF, nC, bL, nD, aL, nE, bM, nF, nG, nH int32
	var nI, nJ, aM, nK, nL, nM, nN, nO, dG, bN, gZ, dH, g0, nP, nQ, nR int32
	var nS, nT, nU, nV, dI, nW, g1, dJ, dK, dL, nX, g2, nY, nZ, ac, n0 int32
	var g3, n1, n2, g4, dM, n3, g5, n4, n5, g6, g7, g8, n6, n7, n8, n9 int32
	var oa, ob, aN, oc, od, oe, g9, of, dN, og, bO, d, bP, bQ, bR, ad int32
	var oh, oi, oj, B, ok, ol, aO, ha, om, hb, hc, bS, dO, on, dP, dQ int32
	var oo, op, dR, oq, hd, bT, or, dS, os, aP, ot, ou, ov, ow, he, bU int32
	var bV, ox, oy, hf, hg, dT, hh, bW, oz, dU, hi, dV, C, bX, dW, oA int32
	var oB, hj, hk, hl, oC, oD, hm, bY, oE, oF, hn, dX, ae, bZ, b0, oG int32
	var ho, oH, af, hp, oI, hq, oJ, hr, I, J, oK, hs, oL, oM, oN, oO int32
	var oP, oQ, oR, oS, dY, oT, oU, oV, oW, oX, oY, oZ, ht, o0, o1, dZ int32
	var hu, b1, o2, hv, o3, o4, hw, o5, o6, o7, o8, o9, pa, hx, pb, pc int32
	var pd, pe, pf, d0, pg, d1, ph, b2, pi, b3, pj, pk, pl, pm, pn, d2 int32
	var po, pp, pq, aQ, hy, hz, pr, ps, pt, pu, pv, pw, px, d3, py, pz int32
	var pA, b4, d4, pB, b5, pC, pD, pE, ag, ah, aR, hA, pF, pG, pH, hB int32
	var aS, hC, pI, b6, pJ, hD, pK, pL, d5, pM, hE, d6, pN, pO, hF, pP int32
	var hG, aT, pQ, pR, hH, d7, pS, pT, hI, b7, pU, hJ, hK, hL, pV, pW int32
	var pX, pY, pZ, p0, d8, p1, p2, p3, hM, p4, d9, p5, hN, hO, hP, p6 int32
	var hQ, b8, ea, eb, p7, hR, p8, hS, hT, b9, aU, aV, p9, ca, qa, qb int32
	var qc, qd, qe, ec, qf, qg, qh, u, hU, ed, qi, qj, qk, ql, qm, qn int32
	var qo, cb, qp, qq, ee, qr, hV, qs, qt, qu, qv, hW, ai, ef, cc, qw int32
	var hX, qx, hY, K, qy, hZ, qz, h0, qA, qB, eg, qC, cd, qD, qE, h1 int32
	var qF, eh, qG, h2, h3, qH, h4, ce, ei, qI, h5, h6, h7, aW, h8, qJ int32
	var h9, ia, ib, ej, qK, qL, qM, ic, qN, ek, el, em, en, qO, qP, qQ int32
	var qR, qS, qT, eo, qU, qV, qW, ep, qX, cf, qY, aX, qZ, cg, q0, q1 int32
	var q2, q3, q4, aY, q5, q6, q7, q8, q9, eq, ch, id, er, ie, ra, rb int32
	var rc, rd, re, rf, rg, es, rh, ig, et, eu, ev, ri, ih, rj, rk, aj int32
	var rl, ii, rm, rn, ij, ew, ro, ik, rp, rq, il, im, in, rr, rs, rt int32
	var ru, rv, rw, aZ, rx, ry, rz, io, rA, ex, rB, ak, o, al, L, am int32
	var x, rC, rD, rE, D, rF, ip, ey, ci, rG, rH, iq, ir, is, rI, rJ int32
	var it, cj, rK, rL, iu, ez, an, ck, cl, rM, iv, rN, ao, iw, rO, ix int32
	var rP, iy, N, O, rQ, iz, rR, rS, rT, rU, rV, rW, rX, rY, eA, rZ int32
	var r0, r1, r2, r3, r4, r5, iA, r6, r7, eB, iB, cm, r8, iC, r9, sa int32
	var iD, sb, sc, sd, se, sf, sg, iE, sh, si, sj, sk, sl, eC, sm, eD int32
	var sn, cn, so, co, sp, sq, sr, ss, st, eE, su, sv, sw, a0, iF, iG int32
	var sx, sy, sz, sA, sB, sC, sD, eF, sE, sF, sG, cp, eG, sH, cq, sI int32
	var sJ, sK, ap, aq, a1, iH, sL, sM, sN, iI, a2, iJ, sO, cr, sP, iK int32
	var sQ, sR, eH, sS, iL, eI, sT, sU, iM, sV, iN, a3, sW, sX, iO, eJ int32
	var sY, sZ, iP, cs, s0, iQ, iR, iS, s1, s2, s3, s4, s5, s6, eK, s7 int32
	var s8, s9, iT, ta, eL, tb, iU, iV, iW, tc, iX, ct, eM, eN, td, te int32
	var iY, cu, a4, a5, tf, cv, tg, th, ti, tj, tk, eO, tl, tm, tn, v int32
	var iZ, eP, to, tp, tq, tr, ts, tt, tu, cw, tv, tw, eQ, tx, i0, ty int32
	var tz, tA, tB, i1, ar, eR, cx, tC, i2, tD, i3, P, tE, i4, tF, i5 int32
	var tG, tH, eS, tI, cy, tJ, tK, i6, tL, eT, tM, i7, i8, tN, i9, cz int32
	var eU, tO, ja, jb, jc, a6, jd, tP, je, jf, jg, eV, tQ, tR, tS, jh int32
	var tT, eW, eX, eY, eZ, tU, tV, tW, tX, tY, tZ, e0, t0, t1, t2, e1 int32
	var t3, cA, t4, a7, t5, cB, t6, t7, t8, t9, ua, a8, ub, uc, ud, ue int32
	var uf, e2, cC, ji, e3, jj, ug, uh, ui, uj, uk, ul, um, e4, un, jk int32
	var e5, e6, e7, uo, jl, up, uq, as, ur, jm, us, ut, jn, e8, uu, jo int32
	var uv, uw, jp, jq, jr, ux, uy, uz, uA, uB, uC, a9, uD, uE, uF, js int32
	var uG, e9, uH, cD, fa, fb, fc, fd, fe, uI, uJ, jt, uK, cE, uL, uM int32
	var uN, uO, uP, ba, uQ, uR, uS, uT, uU, ff, cF, ju, fg, jv, uV, uW int32
	var uX, uY, uZ, u0, u1, fh, u2, jw, fi, fj, fk, u3, jx, u4, u5, at int32
	var u6, jy, u7, u8, jz, fl, u9, jA, va, vb, jB, jC, jD, vc, vd, ve int32
	var vf, vg, vh, bb, vi, vj, vk, jE, vl, jF, bc, au, bd, be, bf, bg int32
	var vm, cG, bh, cH, cI, cJ, cK, vn, vo, vp, g, h, i, j, k, l int32
	var n, vq, vr, vs, vt, vu, vv, Q, vw, vx, vy int32
	R = 0
	jG = m.G1
	if jG == 2 {
		goto ac
	}
	fm = l0
	w = l1
	av = R
	aw = R
	fn = R
	ax = R
	p = R
ad:
	jS = m.G1
	if jS == 2 {
		goto ae
	}
	f = R
af:
	jZ = m.G1
	if jZ == 0 {
		goto ag
	}
	S = fm
	e = fn
ah:
	j1 = m.G1
	if j1 == 0 {
		goto ai
	}
	cL = S
	bi = av
	q = ax
aj:
	j3 = m.G1
	if j3 == 0 {
		goto ak
	}
	cN = cL
	cO = aw
al:
	j4 = m.G1
	fs = 0
	if base.B2i32(j4 == fs)|base.B2i32(f == fs) != 0 {
		goto am
	}
an:
	j6 = m.G1
	if j6 == 0 {
		goto ao
	}
	ft = cN
	r = cO
ap:
	j7 = m.G1
	if j7 == 0 {
		goto aq
	}
	cP = ft
	s = w
	bj = bi
ar:
	j9 = m.G1
	if j9 == 0 {
		goto as
	}
	y = cP
	T = bj
at:
	ka = m.G1
	if ka == 0 {
		goto au
	}
	cR = y
	az = T
av:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(f == 1) != 0 {
		goto aw
	}
	cS = cR
ax:
	kf = m.G1
	if kf == 0 {
		goto ay
	}
	aA = cS
	cT = s
az:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(f == 2) != 0 {
		goto aA
	}
	c1 = cT
aB:
	kS = m.G1
	if kS == 0 {
		bc = aA
		au = c1
		bd = az
		be = r
		bf = q
		bg = p
		goto d
	}
	fO = aA
	c = c1
	fP = az
aC:
	kT = m.G1
	if kT == 0 {
		goto aD
	}
	c9 = fO
	da = fP
	db = r
	z = q
aE:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
	A = da
aG:
	lc = m.G1
	if lc == 0 {
		goto aH
	}
	dc = c9
	bt = db
aI:
	ld = m.G1
	if ld == 0 {
		goto aJ
	}
	X = dc
	bv = bt
	bw = p
aK:
	lj = m.G1
	if lj == 0 {
		goto aL
	}
	F = bv
	G = bw
aM:
	ln = m.G1
	if F != 0 {
		goto aN
	}
	gd = 1
aO:
	if gd != 0 {
		goto aP
	}
	by = X
aQ:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(f == 5) != 0 {
		goto aR
	}
	dp = by
aS:
	mK = m.G1
	if mK == 0 {
		bE = dp
		dq = F
		dr = G
		goto u
	}
	gz = dp
	gA = F
	gB = G
aT:
	mL = m.G1
	if mL == 0 {
		goto aU
	}
	gC = gz
aV:
	bE = gC
	dq = gA
	dr = gB
u:
	mM = m.G1
	if mM == 0 {
		goto aW
	}
	gE = bE
	gF = dq
aX:
	bF = gE
	aI = gF
	aJ = dr
aY:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(f == 6) != 0 {
		goto aZ
	}
	bL = c
a0:
	nD = m.G1
	if nD == 0 {
		goto a1
	}
	aL = bF
a2:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(f == 7) != 0 {
		goto a3
	}
	dN = bL
a4:
	og = m.G1
	if og == 0 {
		bc = aL
		au = dN
		bd = A
		be = aI
		bf = z
		bg = aJ
		goto d
	}
	bO = aL
	d = dN
	bP = A
	bQ = aI
	bR = z
	ad = aJ
v:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(f == 8) != 0 {
		goto a5
	}
	B = bR
a6:
	ok = m.G1
	if ok == 0 {
		goto a7
	}
	dV = bO
	C = bP
	bX = bQ
	dW = ad
a8:
	oA = m.G1
	if oA == 0 {
		goto a9
	}
	ae = dV
	bZ = bX
	b0 = dW
ba:
	oG = m.G1
	if oG == 0 {
		goto bb
	}
	I = bZ
	J = b0
bc:
	oK = m.G1
	if I != 0 {
		goto bd
	}
	hs = 1
be:
	if hs != 0 {
		goto bf
	}
	b2 = ae
bg:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(f == 10) != 0 {
		goto bh
	}
	d9 = b2
bi:
	p5 = m.G1
	if p5 == 0 {
		b8 = d9
		ea = I
		eb = J
		goto w
	}
	hN = d9
	hO = I
	hP = J
bj:
	p6 = m.G1
	if p6 == 0 {
		goto bk
	}
	hQ = hN
bl:
	b8 = hQ
	ea = hO
	eb = hP
w:
	p7 = m.G1
	if p7 == 0 {
		goto bm
	}
	hS = b8
	hT = ea
bn:
	b9 = hS
	aU = hT
	aV = eb
bo:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(f == 11) != 0 {
		goto bp
	}
	cf = d
bq:
	qY = m.G1
	if qY == 0 {
		goto br
	}
	aX = b9
bs:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(f == 12) != 0 {
		goto bt
	}
	ex = cf
bu:
	rB = m.G1
	if rB == 0 {
		bc = aX
		au = ex
		bd = C
		be = aU
		bf = B
		bg = aV
		goto d
	}
	ak = aX
	o = ex
	al = C
	L = aU
	am = B
	x = aV
e:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(f == 13) != 0 {
		goto bv
	}
	D = am
bw:
	rF = m.G1
	if rF == 0 {
		goto bx
	}
	ey = ak
	ci = al
by:
	rG = m.G1
	if rG == 0 {
		goto bz
	}
	an = ey
	ck = ci
	cl = L
bA:
	rM = m.G1
	if rM == 0 {
		goto bB
	}
	N = ck
	O = cl
bC:
	rQ = m.G1
	if N != 0 {
		goto bD
	}
	iz = 1
bE:
	if iz != 0 {
		goto bF
	}
	cn = an
bG:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(f == 15) != 0 {
		goto bH
	}
	eL = cn
bI:
	tb = m.G1
	if tb == 0 {
		ct = eL
		eM = N
		eN = O
		goto x
	}
	iU = eL
	iV = N
	iW = O
bJ:
	tc = m.G1
	if tc == 0 {
		goto bK
	}
	iX = iU
bL:
	ct = iX
	eM = iV
	eN = iW
x:
	td = m.G1
	if td == 0 {
		goto bM
	}
	iY = ct
bN:
	cu = iY
	a4 = eM
	a5 = eN
bO:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(f == 16) != 0 {
		goto bP
	}
	cA = o
bQ:
	t4 = m.G1
	if t4 == 0 {
		goto bR
	}
	a7 = cu
bS:
	t5 = m.G1
	if base.B2i32(t5 == 0)|base.B2i32(f == 17) != 0 {
		goto bT
	}
	e9 = cA
bU:
	uH = m.G1
	if uH == 0 {
		bc = a7
		au = e9
		bd = a4
		be = a5
		bf = D
		bg = x
		goto d
	}
	cD = a7
	fa = e9
	fb = a4
	fc = a5
	fd = D
	fe = x
bV:
	uI = m.G1
	if uI == 0 {
		goto bW
	}
bX:
	uK = m.G1
	if base.B2i32(uK == 0)|base.B2i32(f == 18) != 0 {
		goto bY
	}
	jF = fa
bZ:
	bc = cD
	au = jF
	bd = fb
	be = fc
	bf = fd
	bg = fe
d:
	vm = m.G1
	if vm == 0 {
		goto b0
	}
	cG = bc
	bh = au
	cH = bd
	cI = be
	cJ = bf
	cK = bg
f:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(f == 19) != 0 {
		goto b1
	}
b2:
	vp = m.G1
	if vp == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 28
	jK = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(E)))
	jM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	jP = *(*int32)(unsafe.Add(a, uint32(E)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(E)+24))
	jR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fm = jL
	w = jR
	av = jM
	aw = jN
	fn = jO
	ax = jP
	p = jQ
	goto ad
a:
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = n
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu + 4
	vv = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = l
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy + 28
	m.StepsLeft = b
	return 0
ae:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	f = jY
	goto af
ag:
	j0 = m.G0
	fo = j0 - 80
	m.G0 = fo
	S = base.B2i32(w == 0)
	e = fo
	goto ah
ai:
	if S != 0 {
		cG = S
		bh = w
		cH = av
		cI = aw
		cJ = ax
		cK = p
		goto f
	}
	if w&3 != 0 {
		cG = S
		bh = w
		cH = av
		cI = aw
		cJ = ax
		cK = p
		goto f
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if j2&31 != 12 {
		cG = S
		bh = w
		cH = av
		cI = aw
		cJ = ax
		cK = p
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(w+16)))
	fq = fp & -2
	cL = fq
	bi = fq
	q = fp
	goto aj
ak:
	ay = cL
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = base.B2i32(ay == 18091472)
	if ay == 18091472 {
		ft = ay
		r = fr
		goto ap
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if cM != 0 {
		ay = cM
		goto b4
	}
	cN = cM
	cO = fr
	goto al
am:
	m.StepsLeft = b - 1
	Fn4019(m, bi, 18091472)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		g = cN
		h = w
		i = bi
		j = cO
		k = q
		l = p
		n = 0
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	fu = w + 20
	if q&1 == 0 {
		goto b5
	}
	fv = fu
b6:
	fw = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(fw+72)))
	cP = fv
	s = fx
	bj = base.B2i32(fx == 0)
	goto ar
b5:
	j8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = j8
	goto b6
as:
	if bj != 0 {
		cD = cP
		fa = s
		fb = bj
		fc = r
		fd = q
		fe = p
		goto bV
	}
	fy = *(*int32)(unsafe.Add(a, uint32(s)))
	y = fy
	T = base.B2i32(63 < fy)
	goto at
au:
	if T == 0 {
		goto b7
	}
	kb = base.B2i32(y == 64)
	if y == 64 {
		bO = y
		d = s
		bP = kb
		bQ = r
		bR = q
		ad = p
		goto v
	}
	cQ = base.B2i32(y == 131072)
	if cQ == 0 {
		goto b8
	}
	fA = y
b9:
	cR = fA
	az = cQ
	goto av
b7:
	bk = y - 1
	switch bk {
	case 0:
		fO = bk
		c = s
		fP = T
		goto aC
	default:
		ak = bk
		o = s
		al = T
		L = r
		am = q
		x = p
		goto e
	case 7, 15, 31:
		bO = bk
		d = s
		bP = T
		bQ = r
		bR = q
		ad = p
		goto v
	}
b8:
	fz = base.B2i32(y != 262144)
	if y != 262144 {
		ak = fz
		o = s
		al = cQ
		L = r
		am = q
		x = p
		goto e
	}
	fA = fz
	goto b9
aw:
	m.StepsLeft = b - 1
	kd = Fn9103(m, s)
	a = m.M
	b = m.StepsLeft
	fB = 1
	ke = m.G1
	if ke == fB {
		g = cR
		h = s
		i = az
		j = r
		k = q
		l = p
		n = fB
		goto a
	}
	cS = kd
	goto ax
ay:
	fC = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = fC
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cS
	aA = e - -64
	cT = fC
	goto az
aA:
	bl = 0
	kh = m.G1
	if kh == 2 {
		goto ca
	}
	cU = 16941987
	bm = aA
	fD = bl
	cV = bl
	fE = bl
cb:
	kr = m.G1
	if kr == 2 {
		goto cc
	}
	cW = bl
cd:
	ky = m.G1
	if ky == 0 {
		goto ce
	}
	cY = fD
	cZ = fE
cf:
	kz = m.G1
	fG = 0
	if base.B2i32(kz == fG)|base.B2i32(cW == fG) != 0 {
		goto cg
	}
	U = cY
ch:
	kC = m.G1
	if kC == 0 {
		goto ci
	}
	c0 = cV
cj:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(cW == 1) != 0 {
		goto ck
	}
cl:
	kH = m.G1
	if kH == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kR = m.G1
	if kR == 1 {
		g = aA
		h = cT
		i = az
		j = r
		k = q
		l = p
		n = 2
		goto a
	}
	c1 = fN
	goto aB
ca:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 20
	kl = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = *(*int32)(unsafe.Add(a, uint32(aB)))
	kn = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	kp = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cU = km
	bm = kq
	fD = kn
	cV = ko
	fE = kp
	goto cb
z:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = fM
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cU
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cZ
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 20
	fN = 0
	goto y
cc:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	cW = kx
	goto cd
ce:
	fF = m.G0
	cX = fF - 16
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = bm
	cY = fF
	cZ = cX
	goto cf
cg:
	m.StepsLeft = b - 1
	kA = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		fK = cY
		fL = cV
		fM = 0
		goto z
	}
	U = kA
	goto ch
ci:
	fH = U + 16
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if kD&32 != 0 {
		goto cn
	}
	fI = fH
co:
	c0 = fI
	goto cj
cn:
	kE = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = kE
	goto co
ck:
	m.StepsLeft = b - 1
	Fn7445(m, U, c0, cU, bm)
	a = m.M
	b = m.StepsLeft
	fJ = 1
	kG = m.G1
	if kG == fJ {
		fK = U
		fL = c0
		fM = fJ
		goto z
	}
	goto cl
cm:
	m.G0 = cZ + 16
	fN = U
	goto y
aD:
	kU = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if kU == 0 {
		goto cp
	}
	br = r
	fX = q
cq:
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k8 = base.B2i32(W == 0)
	if W == 0 {
		ak = W
		o = c
		al = k8
		L = br
		am = fX
		x = p
		goto e
	}
	fY = 0
	c8 = base.B2i32(W&1 == fY)
	if c8 == fY {
		goto cr
	}
	m.StepsLeft = b - 1
	bs = Fn7945(m, W)
	a = m.M
	b = m.StepsLeft
	f0 = base.B2i32(bs == 2)
	if bs == 2 {
		ak = f0
		o = c
		al = c8
		L = br
		am = bs
		x = p
		goto e
	}
	f1 = f0
	f2 = bs
cs:
	c9 = f1
	da = c8
	db = br
	z = f2
	goto aE
cp:
	V = c + 24
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if fQ != 0 {
		bp = fQ
		bq = r
		goto A
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fR = 16
	fS = c + fR
	bn = c + 20
	c2 = *(*int32)(unsafe.Add(a, uint32(kV+fR)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if kW&2 == 0 {
		goto ct
	}
	fT = c2
cu:
	bo = *(*int32)(unsafe.Add(a, uint32(fT-8)))
	if bo == 0 {
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	switch int32(uint32(k0)>>12)&31 - 2 {
	case 0:
		goto cv
	default:
	case 4:
		aD = bo
		goto g
	}
b:
	fU = *(*int32)(unsafe.Add(a, uint32(V)))
	if fU != 0 {
		bp = fU
		bq = bn
		goto A
	}
	fV = bn
	fW = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(V))) = fW
	c7 = fV
B:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	br = c7
	fX = V
	goto cq
A:
	if bp&3 != 0 {
		c7 = bq
		goto B
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if k6&31 != 28 {
		c7 = bq
		goto B
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	fV = bq
	fW = k7
	goto cw
g:
	if fS != 0 {
		goto cx
	}
cy:
	if bn != 0 {
		goto cz
	}
cA:
	if V == 0 {
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k5
	goto b
ct:
	c3 = c2
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3-8)))
	if c4 != 0 {
		goto cC
	}
cD:
	kY = *(*int32)(unsafe.Add(a, uint32(c3-4)))
	c5 = kY & -4
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if kZ&2 == 0 {
		c3 = c5
		goto cB
	}
	fT = c5
	goto cu
cC:
	kX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if kX&126976 == 24576 {
		aD = c4
		goto g
	}
	goto cD
cv:
	c6 = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if c6 == 0 {
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if k1&126976 != 24576 {
		goto b
	}
	aD = c6
	goto g
cx:
	k2 = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2+32)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = k3
	goto cy
cz:
	k4 = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = k4
	goto cA
cr:
	fZ = W << 8
	f1 = fZ
	f2 = fZ | 14
	goto cs
aF:
	m.StepsLeft = b - 1
	la = Fn9103(m, c)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		g = c9
		h = c
		i = da
		j = db
		k = z
		l = p
		n = 3
		goto a
	}
	A = la
	goto aG
aH:
	f3 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	dc = f3
	bt = base.B2i32(f3 != 10)
	goto aI
aJ:
	if bt != 0 {
		bF = dc
		aI = bt
		aJ = p
		goto aY
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)))
	f4 = 4
	f5 = *(*int32)(unsafe.Add(a, uint32(c+f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	lf = *(*int32)(unsafe.Add(a, uint32(f5)))
	lg = *(*int32)(unsafe.Add(a, uint32(f5+f4)))
	f7 = lf + lg<<2
	if uint32(f6) < uint32(f7) {
		goto cE
	}
cF:
	dd = 0
cG:
	X = dd
	bv = le
	bw = base.B2i32(dd == 0)
	goto aK
cE:
	bu = f6
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	if li&128 == 0 {
		goto cI
	}
	f8 = bu + 28
	if uint32(f8) < uint32(f7) {
		bu = f8
		goto cH
	}
	goto cF
cI:
	dd = bu
	goto cG
aL:
	if bw != 0 {
		gz = X
		gA = bv
		gB = bw
		goto aT
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	lk = *(*int32)(unsafe.Add(a, uint32(f9+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(lk+28)))
	ga = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Y == 0 {
		goto C
	}
	if Y&3 != 0 {
		goto C
	}
	if ga&31 == 5 {
		gc = Y
		goto cJ
	}
C:
	if ga&8192 != 0 {
		goto cK
	}
	ll = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	gb = ll
cL:
	lm = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = lm
cJ:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = gc
	F = base.B2i32(bv&266 == 0)
	G = f9
	goto aM
cK:
	gb = Y + 12
	goto cL
aN:
	gd = ln
	goto aO
aP:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(f == 4) != 0 {
		goto cM
	}
	dh = X
cN:
	lU = m.G1
	if lU == 0 {
		goto cO
	}
	by = dh
	goto aQ
cM:
	lp = m.G1
	if lp == 2 {
		goto cP
	}
	de = G
cQ:
	lw = m.G1
	if lw == 2 {
		goto cR
	}
	ge = 0
cS:
	lD = m.G1
	if lD == 0 {
		goto cT
	}
	bx = de
cU:
	lF = m.G1
	gg = 0
	if base.B2i32(lF == gg)|base.B2i32(ge == gg) != 0 {
		goto cV
	}
	gh = bx
cW:
	lI = m.G1
	if lI == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	lT = m.G1
	if lT == 1 {
		g = X
		h = c
		i = A
		j = F
		k = z
		l = G
		n = 4
		goto a
	}
	dh = dg
	goto cN
cP:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	de = lv
	goto cQ
cY:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = 0
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	gi = 4
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + gi
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = bx
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + gi
	dg = 0
	goto h
cR:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	ge = lC
	goto cS
cT:
	lE = *(*int32)(unsafe.Add(a, uint32(de+4)))
	df = *(*int32)(unsafe.Add(a, uint32(lE+36)))
	if !(0 <= df+1073741824) {
		bx = df
		goto cU
	}
	gf = 1
	dg = df<<(uint(gf)%32) | gf
	goto h
cV:
	m.StepsLeft = b - 1
	lG = Fn3269(m, bx)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto cY
	}
	gh = lG
	goto cW
cX:
	dg = gh
	goto h
cO:
	bE = dh >> 1
	dq = F
	dr = G
	goto u
aR:
	bz = 0
	lW = m.G1
	if lW == 2 {
		goto cZ
	}
	aE = by
	gj = bz
	gk = bz
c0:
	l6 = m.G1
	if l6 == 2 {
		goto c1
	}
	dj = bz
c2:
	md = m.G1
	if md == 0 {
		goto c3
	}
	bA = gj
	dk = gk
c4:
	mg = m.G1
	if mg == 0 {
		goto c5
	}
	Z = aE
	aa = bA
	aF = dk
	gl = bz
c6:
	mk = m.G1
	if mk == 0 {
		goto c7
	}
	aG = aa
	gn = gl
c8:
	mn = m.G1
	if mn == 0 {
		goto c9
	}
	bC = Z
da:
	mo = m.G1
	gp = 0
	if base.B2i32(mo == gp)|base.B2i32(dj == gp) != 0 {
		goto db
	}
	dl = aG
dc:
	mr = m.G1
	if mr == 0 {
		aH = dl
		goto D
	}
	gq = bC
	dm = dl
dd:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(dj == 1) != 0 {
		goto de
	}
	gs = dm
df:
	aH = gs
D:
	mv = m.G1
	if mv == 0 {
		goto dg
	}
	gt = aH
dh:
	dn = gt
di:
	mx = m.G1
	if mx == 0 {
		goto dj
	}
	gu = dn
dk:
	bD = gu
i:
	mz = m.G1
	if mz == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	mJ = m.G1
	if mJ == 1 {
		g = by
		h = c
		i = A
		j = F
		k = z
		l = G
		n = 5
		goto a
	}
	dp = gy
	goto aS
cZ:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 12
	l2 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = *(*int32)(unsafe.Add(a, uint32(di)))
	l4 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	aE = l3
	gj = l4
	gk = l5
	goto c0
F:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = gx
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(do))) = gv
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = aF
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 12
	gy = 0
	goto E
c1:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	dj = mc
	goto c2
c3:
	me = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	bA = 0
	dk = mf & 128
	goto c4
c5:
	if dk != 0 {
		bD = bA
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	mh = base.B2i32(bB == 0)
	if bB == 0 {
		bD = bA
		goto i
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	mj = *(*int32)(unsafe.Add(a, uint32(aE)))
	Z = mj
	aa = mi
	aF = bB
	gl = mh
	goto c6
c7:
	if Z != 0 {
		gm = *(*int32)(unsafe.Add(a, uint32(aa)))
		aG = gm
		gn = base.B2i32(gm == Z)
		goto c8
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(aa+84))))
	if ml&31 == 0 {
		dn = aa
		goto di
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aa+36)))
	aH = mm
	goto D
c9:
	if gn != 0 {
		gq = Z
		dm = aG
		goto dd
	}
	bC = (Z - aG) >> 2
	goto da
db:
	m.StepsLeft = b - 1
	mp = Fn5675(m, aF, bC)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		gv = bC
		gw = aG
		gx = 0
		goto F
	}
	dl = mp
	goto dc
de:
	m.StepsLeft = b - 1
	mt = Fn5674(m, aF, 0)
	a = m.M
	b = m.StepsLeft
	gr = 1
	mu = m.G1
	if mu == gr {
		gv = gq
		gw = dm
		gx = gr
		goto F
	}
	gs = mt
	goto df
dg:
	if aH != 0 {
		bD = aH
		goto i
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	gt = mw
	goto dh
dj:
	my = *(*int32)(unsafe.Add(a, uint32(dn+36)))
	gu = my
	goto dk
dl:
	gy = bD
	goto E
aU:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 2
	gC = 0
	goto aV
aW:
	gD = c + 36
	*(*int32)(unsafe.Add(a, uint32(gD))) = bE
	mN = *(*int32)(unsafe.Add(a, uint32(c+40)))
	gE = mN
	gF = gD
	goto aX
aZ:
	bG = 0
	mP = m.G1
	if mP == 2 {
		goto dm
	}
	t = c
	gG = bG
	dt = bG
dn:
	mX = m.G1
	if mX == 2 {
		goto do
	}
	bH = bG
dp:
	m4 = m.G1
	if m4 == 0 {
		goto dq
	}
	du = gG
dr:
	m6 = m.G1
	if m6 == 0 {
		goto ds
	}
	ab = du
	dv = bG
	bI = dt
dt:
	nb = m.G1
	if nb == 0 {
		goto du
	}
	gK = dv
	H = bI
dv:
	nd = m.G1
	if gK != 0 {
		goto dw
	}
	gL = 1
dx:
	if gL != 0 {
		goto dy
	}
	bJ = ab
dz:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(bH == 1) != 0 {
		goto dA
	}
	dx = bJ
dB:
	nl = m.G1
	if nl == 0 {
		bK = dx
		dy = H
		goto G
	}
	gO = dx
	gP = H
dC:
	nm = m.G1
	if nm == 0 {
		goto dD
	}
	gQ = gO
dE:
	bK = gQ
	dy = gP
G:
	nn = m.G1
	if nn == 0 {
		goto dF
	}
	gS = t
dG:
	gT = gS
	aK = bK
	gU = dy
dH:
	no = m.G1
	if no == 0 {
		goto dI
	}
	dz = gT
dJ:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(bH == 2) != 0 {
		goto dK
	}
	gY = dz
dL:
	ns = m.G1
	if ns == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	nC = m.G1
	if nC == 1 {
		g = bF
		h = c
		i = A
		j = aI
		k = z
		l = aJ
		n = 6
		goto a
	}
	bL = dF
	goto a0
dm:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 12
	mT = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(ds)))
	mV = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	t = mU
	gG = mV
	dt = mW
	goto dn
k:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = dD
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dA
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = dC
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 12
	dF = 0
	goto j
do:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 4
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	bH = m3
	goto dp
dq:
	m5 = *(*int32)(unsafe.Add(a, uint32(t+40)))
	du = base.B2i32(m5 == 10)
	goto dr
ds:
	if du != 0 {
		m8 = *(*int32)(unsafe.Add(a, uint32(t)))
		m9 = *(*int32)(unsafe.Add(a, uint32(t+4)))
		na = *(*int32)(unsafe.Add(a, uint32(t+8)))
		m.StepsLeft = b - 1
		gI = Fn8690(m, m9, na)
		a = m.M
		b = m.StepsLeft
		ab = gI
		dv = m8
		bI = base.B2i32(gI == 0)
		goto dt
	}
	gH = t + 36
	m7 = *(*int32)(unsafe.Add(a, uint32(gH)))
	gT = gH
	aK = m7
	gU = dt
	goto dH
du:
	if bI != 0 {
		gO = ab
		gP = bI
		goto dC
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	nc = Fn5667(m, gJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t+40))) = nc
	gK = base.B2i32(dv&266 == 0)
	H = gJ
	goto dv
dw:
	gL = nd
	goto dx
dy:
	ne = m.G1
	gM = 0
	if base.B2i32(ne == gM)|base.B2i32(bH == gM) != 0 {
		goto dN
	}
	dw = ab
dO:
	nh = m.G1
	if nh == 0 {
		goto dP
	}
	bJ = dw
	goto dz
dN:
	m.StepsLeft = b - 1
	nf = Fn5671(m, H)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		dA = t
		dB = ab
		dC = H
		dD = 0
		goto k
	}
	dw = nf
	goto dO
dP:
	bK = dw >> 1
	dy = H
	goto G
dA:
	m.StepsLeft = b - 1
	nj = Fn9045(m, bJ)
	a = m.M
	b = m.StepsLeft
	gN = 1
	nk = m.G1
	if nk == gN {
		dA = t
		dB = bJ
		dC = H
		dD = gN
		goto k
	}
	dx = nj
	goto dB
dD:
	*(*int32)(unsafe.Add(a, uint32(t+40))) = 2
	gQ = 0
	goto dE
dF:
	gR = t + 36
	*(*int32)(unsafe.Add(a, uint32(gR))) = bK
	gS = gR
	goto dG
dI:
	gV = 0
	gW = base.B2i32(aK+1073741824 < gV)
	if gW != gV {
		dz = gW
		goto dJ
	}
	gX = 1
	dF = aK<<(uint(gX)%32) | gX
	goto j
dK:
	m.StepsLeft = b - 1
	nq = Fn3269(m, aK)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		dA = dz
		dB = aK
		dC = gU
		dD = 2
		goto k
	}
	gY = nq
	goto dL
dM:
	dF = gY
	goto j
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bL >> 1
	aL = e + 32
	goto a2
a3:
	bM = 0
	nF = m.G1
	if nF == 2 {
		goto dQ
	}
	dG = 16941775
	bN = aL
	gZ = bM
	dH = bM
	g0 = bM
dR:
	nP = m.G1
	if nP == 2 {
		goto dS
	}
	dI = bM
dT:
	nW = m.G1
	if nW == 0 {
		goto dU
	}
	dK = gZ
	dL = g0
dV:
	nX = m.G1
	g2 = 0
	if base.B2i32(nX == g2)|base.B2i32(dI == g2) != 0 {
		goto dW
	}
	ac = dK
dX:
	n0 = m.G1
	if n0 == 0 {
		goto dY
	}
	dM = dH
dZ:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(dI == 1) != 0 {
		goto d0
	}
d1:
	n5 = m.G1
	if n5 == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	of = m.G1
	if of == 1 {
		g = aL
		h = bL
		i = A
		j = aI
		k = z
		l = aJ
		n = 7
		goto a
	}
	dN = g9
	goto a4
dQ:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 20
	nJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(aM)))
	nL = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dG = nK
	bN = nO
	gZ = nL
	dH = nM
	g0 = nN
	goto dR
I:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = g8
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = g6
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = g7
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = dL
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 20
	g9 = 0
	goto H
dS:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	dI = nV
	goto dT
dU:
	g1 = m.G0
	dJ = g1 - 16
	m.G0 = dJ
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bN
	dK = g1
	dL = dJ
	goto dV
dW:
	m.StepsLeft = b - 1
	nY = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		g6 = dK
		g7 = dH
		g8 = 0
		goto I
	}
	ac = nY
	goto dX
dY:
	g3 = ac + 16
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if n1&32 != 0 {
		goto d3
	}
	g4 = g3
d4:
	dM = g4
	goto dZ
d3:
	n2 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = n2
	goto d4
d0:
	m.StepsLeft = b - 1
	Fn7445(m, ac, dM, dG, bN)
	a = m.M
	b = m.StepsLeft
	g5 = 1
	n4 = m.G1
	if n4 == g5 {
		g6 = ac
		g7 = dM
		g8 = g5
		goto I
	}
	goto d1
d2:
	m.G0 = dL + 16
	g9 = ac
	goto H
a5:
	m.StepsLeft = b - 1
	oi = Fn9103(m, d)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		g = bO
		h = d
		i = bP
		j = bQ
		k = bR
		l = ad
		n = 8
		goto a
	}
	B = oi
	goto a6
a7:
	ol = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if ol == 0 {
		goto d5
	}
	hh = ad
d6:
	bW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bW == 0 {
		dU = 2
		goto J
	}
	if bW&1 != 0 {
		dU = bW<<8 | 14
		goto J
	}
	m.StepsLeft = b - 1
	oz = Fn7945(m, bW)
	a = m.M
	b = m.StepsLeft
	dU = oz
J:
	hi = *(*int32)(unsafe.Add(a, uint32(d+40)))
	dV = hi
	C = dU
	bX = base.B2i32(hi != 10)
	dW = hh
	goto a8
d5:
	aO = d + 24
	ha = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ha != 0 {
		bU = ha
		bV = ad
		goto K
	}
	om = *(*int32)(unsafe.Add(a, uint32(d+8)))
	hb = 16
	hc = d + hb
	bS = d + 20
	dO = *(*int32)(unsafe.Add(a, uint32(om+hb)))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if on&2 == 0 {
		goto d7
	}
	hd = dO
d8:
	bT = *(*int32)(unsafe.Add(a, uint32(hd-8)))
	if bT == 0 {
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(bT)))
	switch int32(uint32(or)>>12)&31 - 2 {
	case 0:
		goto d9
	default:
	case 4:
		aP = bT
		goto l
	}
c:
	he = *(*int32)(unsafe.Add(a, uint32(aO)))
	if he != 0 {
		bU = he
		bV = bS
		goto K
	}
	hf = bS
	hg = 2
ea:
	*(*int32)(unsafe.Add(a, uint32(aO))) = hg
	dT = hf
L:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 1
	hh = dT
	goto d6
K:
	if bU&3 != 0 {
		dT = bV
		goto L
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ox&31 != 28 {
		dT = bV
		goto L
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	hf = bV
	hg = oy
	goto ea
l:
	if hc != 0 {
		goto eb
	}
ec:
	if bS != 0 {
		goto ed
	}
ee:
	if aO == 0 {
		goto c
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ow
	goto c
d7:
	dP = dO
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP-8)))
	if dQ != 0 {
		goto eg
	}
eh:
	op = *(*int32)(unsafe.Add(a, uint32(dP-4)))
	dR = op & -4
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if oq&2 == 0 {
		dP = dR
		goto ef
	}
	hd = dR
	goto d8
eg:
	oo = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if oo&126976 == 24576 {
		aP = dQ
		goto l
	}
	goto eh
d9:
	dS = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if dS == 0 {
		goto c
	}
	os = *(*int32)(unsafe.Add(a, uint32(dS)))
	if os&126976 != 24576 {
		goto c
	}
	aP = dS
	goto l
eb:
	ot = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot+32)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = ou
	goto ec
ed:
	ov = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ov
	goto ee
a9:
	if bX != 0 {
		b9 = dV
		aU = bX
		aV = dW
		goto bo
	}
	oB = *(*int32)(unsafe.Add(a, uint32(d)))
	hj = 4
	hk = *(*int32)(unsafe.Add(a, uint32(d+hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	oC = *(*int32)(unsafe.Add(a, uint32(hk)))
	oD = *(*int32)(unsafe.Add(a, uint32(hk+hj)))
	hm = oC + oD<<2
	if uint32(hl) < uint32(hm) {
		goto ei
	}
ej:
	dX = 0
ek:
	ae = dX
	bZ = oB
	b0 = base.B2i32(dX == 0)
	goto ba
ei:
	bY = hl
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bY+16)))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(oE))))
	if oF&128 == 0 {
		goto em
	}
	hn = bY + 28
	if uint32(hn) < uint32(hm) {
		bY = hn
		goto el
	}
	goto ej
em:
	dX = bY
	goto ek
bb:
	if b0 != 0 {
		hN = ae
		hO = bZ
		hP = b0
		goto bj
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	oH = *(*int32)(unsafe.Add(a, uint32(ho+4)))
	af = *(*int32)(unsafe.Add(a, uint32(oH+28)))
	hp = *(*int32)(unsafe.Add(a, uint32(af)))
	if af == 0 {
		goto M
	}
	if af&3 != 0 {
		goto M
	}
	if hp&31 == 5 {
		hr = af
		goto en
	}
M:
	if hp&8192 != 0 {
		goto eo
	}
	oI = *(*int32)(unsafe.Add(a, uint32(af+20)))
	hq = oI
ep:
	oJ = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = oJ
en:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = hr
	I = base.B2i32(bZ&266 == 0)
	J = ho
	goto bc
eo:
	hq = af + 12
	goto ep
bd:
	hs = oK
	goto be
bf:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(f == 9) != 0 {
		goto eq
	}
	d1 = ae
er:
	ph = m.G1
	if ph == 0 {
		goto es
	}
	b2 = d1
	goto bg
eq:
	oM = m.G1
	if oM == 2 {
		goto et
	}
	dY = J
eu:
	oT = m.G1
	if oT == 2 {
		goto ev
	}
	ht = 0
ew:
	o0 = m.G1
	if o0 == 0 {
		goto ex
	}
	b1 = dY
ey:
	o2 = m.G1
	hv = 0
	if base.B2i32(o2 == hv)|base.B2i32(ht == hv) != 0 {
		goto ez
	}
	hw = b1
eA:
	o5 = m.G1
	if o5 == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	pg = m.G1
	if pg == 1 {
		g = ae
		h = d
		i = C
		j = I
		k = B
		l = J
		n = 9
		goto a
	}
	d1 = d0
	goto er
et:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 4
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	dY = oS
	goto eu
eC:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = 0
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	hx = 4
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + hx
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = b1
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + hx
	d0 = 0
	goto m
ev:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 4
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	ht = oZ
	goto ew
ex:
	o1 = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(o1+36)))
	if !(0 <= dZ+1073741824) {
		b1 = dZ
		goto ey
	}
	hu = 1
	d0 = dZ<<(uint(hu)%32) | hu
	goto m
ez:
	m.StepsLeft = b - 1
	o3 = Fn3269(m, b1)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		goto eC
	}
	hw = o3
	goto eA
eB:
	d0 = hw
	goto m
es:
	b8 = d1 >> 1
	ea = I
	eb = J
	goto w
bh:
	b3 = 0
	pj = m.G1
	if pj == 2 {
		goto eD
	}
	aQ = b2
	hy = b3
	hz = b3
eE:
	pr = m.G1
	if pr == 2 {
		goto eF
	}
	d3 = b3
eG:
	py = m.G1
	if py == 0 {
		goto eH
	}
	b4 = hy
	d4 = hz
eI:
	pB = m.G1
	if pB == 0 {
		goto eJ
	}
	ag = aQ
	ah = b4
	aR = d4
	hA = b3
eK:
	pF = m.G1
	if pF == 0 {
		goto eL
	}
	aS = ah
	hC = hA
eM:
	pI = m.G1
	if pI == 0 {
		goto eN
	}
	b6 = ag
eO:
	pJ = m.G1
	hD = 0
	if base.B2i32(pJ == hD)|base.B2i32(d3 == hD) != 0 {
		goto eP
	}
	d5 = aS
eQ:
	pM = m.G1
	if pM == 0 {
		aT = d5
		goto N
	}
	hE = b6
	d6 = d5
eR:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(d3 == 1) != 0 {
		goto eS
	}
	hG = d6
eT:
	aT = hG
N:
	pQ = m.G1
	if pQ == 0 {
		goto eU
	}
	hH = aT
eV:
	d7 = hH
eW:
	pS = m.G1
	if pS == 0 {
		goto eX
	}
	hI = d7
eY:
	b7 = hI
n:
	pU = m.G1
	if pU == 0 {
		goto eZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	p4 = m.G1
	if p4 == 1 {
		g = b2
		h = d
		i = C
		j = I
		k = B
		l = J
		n = 10
		goto a
	}
	d9 = hM
	goto bi
eD:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 12
	pn = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(d2)))
	pp = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	aQ = po
	hy = pp
	hz = pq
	goto eE
P:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = hL
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = hJ
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = hK
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = aR
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 12
	hM = 0
	goto O
eF:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	d3 = px
	goto eG
eH:
	pz = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(pz))))
	b4 = 0
	d4 = pA & 128
	goto eI
eJ:
	if d4 != 0 {
		b7 = b4
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	pC = base.B2i32(b5 == 0)
	if b5 == 0 {
		b7 = b4
		goto n
	}
	pD = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	pE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ag = pE
	ah = pD
	aR = b5
	hA = pC
	goto eK
eL:
	if ag != 0 {
		hB = *(*int32)(unsafe.Add(a, uint32(ah)))
		aS = hB
		hC = base.B2i32(hB == ag)
		goto eM
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(ah+84))))
	if pG&31 == 0 {
		d7 = ah
		goto eW
	}
	pH = *(*int32)(unsafe.Add(a, uint32(ah+36)))
	aT = pH
	goto N
eN:
	if hC != 0 {
		hE = ag
		d6 = aS
		goto eR
	}
	b6 = (ag - aS) >> 2
	goto eO
eP:
	m.StepsLeft = b - 1
	pK = Fn5675(m, aR, b6)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		hJ = b6
		hK = aS
		hL = 0
		goto P
	}
	d5 = pK
	goto eQ
eS:
	m.StepsLeft = b - 1
	pO = Fn5674(m, aR, 0)
	a = m.M
	b = m.StepsLeft
	hF = 1
	pP = m.G1
	if pP == hF {
		hJ = hE
		hK = d6
		hL = hF
		goto P
	}
	hG = pO
	goto eT
eU:
	if aT != 0 {
		b7 = aT
		goto n
	}
	pR = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	hH = pR
	goto eV
eX:
	pT = *(*int32)(unsafe.Add(a, uint32(d7+36)))
	hI = pT
	goto eY
eZ:
	hM = b7
	goto O
bk:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = 2
	hQ = 0
	goto bl
bm:
	hR = d + 36
	*(*int32)(unsafe.Add(a, uint32(hR))) = b8
	p8 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	hS = p8
	hT = hR
	goto bn
bp:
	ca = 0
	qa = m.G1
	if qa == 2 {
		goto e0
	}
	u = d
	hU = ca
	ed = ca
e1:
	qi = m.G1
	if qi == 2 {
		goto e2
	}
	cb = ca
e3:
	qp = m.G1
	if qp == 0 {
		goto e4
	}
	ee = hU
e5:
	qr = m.G1
	if qr == 0 {
		goto e6
	}
	ai = ee
	ef = ca
	cc = ed
e7:
	qw = m.G1
	if qw == 0 {
		goto e8
	}
	hY = ef
	K = cc
e9:
	qy = m.G1
	if hY != 0 {
		goto fa
	}
	hZ = 1
fb:
	if hZ != 0 {
		goto fc
	}
	cd = ai
fd:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(cb == 1) != 0 {
		goto fe
	}
	eh = cd
ff:
	qG = m.G1
	if qG == 0 {
		ce = eh
		ei = K
		goto Q
	}
	h2 = eh
	h3 = K
fg:
	qH = m.G1
	if qH == 0 {
		goto fh
	}
	h4 = h2
fi:
	ce = h4
	ei = h3
Q:
	qI = m.G1
	if qI == 0 {
		goto fj
	}
	h6 = u
fk:
	h7 = h6
	aW = ce
	h8 = ei
fl:
	qJ = m.G1
	if qJ == 0 {
		goto fm
	}
	ej = h7
fn:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(cb == 2) != 0 {
		goto fo
	}
	ic = ej
fp:
	qN = m.G1
	if qN == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	qX = m.G1
	if qX == 1 {
		g = b9
		h = d
		i = C
		j = aU
		k = B
		l = aV
		n = 11
		goto a
	}
	cf = ep
	goto bq
e0:
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd - 12
	qe = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(qe)))
	qf = *(*int32)(unsafe.Add(a, uint32(ec)))
	qg = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	u = qf
	hU = qg
	ed = qh
	goto e1
p:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = en
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ek
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = em
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 12
	ep = 0
	goto o
e2:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	cb = qo
	goto e3
e4:
	qq = *(*int32)(unsafe.Add(a, uint32(u+40)))
	ee = base.B2i32(qq == 10)
	goto e5
e6:
	if ee != 0 {
		qt = *(*int32)(unsafe.Add(a, uint32(u)))
		qu = *(*int32)(unsafe.Add(a, uint32(u+4)))
		qv = *(*int32)(unsafe.Add(a, uint32(u+8)))
		m.StepsLeft = b - 1
		hW = Fn8690(m, qu, qv)
		a = m.M
		b = m.StepsLeft
		ai = hW
		ef = qt
		cc = base.B2i32(hW == 0)
		goto e7
	}
	hV = u + 36
	qs = *(*int32)(unsafe.Add(a, uint32(hV)))
	h7 = hV
	aW = qs
	h8 = ed
	goto fl
e8:
	if cc != 0 {
		h2 = ai
		h3 = cc
		goto fg
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	m.StepsLeft = b - 1
	qx = Fn5667(m, hX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u+40))) = qx
	hY = base.B2i32(ef&266 == 0)
	K = hX
	goto e9
fa:
	hZ = qy
	goto fb
fc:
	qz = m.G1
	h0 = 0
	if base.B2i32(qz == h0)|base.B2i32(cb == h0) != 0 {
		goto fr
	}
	eg = ai
fs:
	qC = m.G1
	if qC == 0 {
		goto ft
	}
	cd = eg
	goto fd
fr:
	m.StepsLeft = b - 1
	qA = Fn5671(m, K)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		ek = u
		el = ai
		em = K
		en = 0
		goto p
	}
	eg = qA
	goto fs
ft:
	ce = eg >> 1
	ei = K
	goto Q
fe:
	m.StepsLeft = b - 1
	qE = Fn9045(m, cd)
	a = m.M
	b = m.StepsLeft
	h1 = 1
	qF = m.G1
	if qF == h1 {
		ek = u
		el = cd
		em = K
		en = h1
		goto p
	}
	eh = qE
	goto ff
fh:
	*(*int32)(unsafe.Add(a, uint32(u+40))) = 2
	h4 = 0
	goto fi
fj:
	h5 = u + 36
	*(*int32)(unsafe.Add(a, uint32(h5))) = ce
	h6 = h5
	goto fk
fm:
	h9 = 0
	ia = base.B2i32(aW+1073741824 < h9)
	if ia != h9 {
		ej = ia
		goto fn
	}
	ib = 1
	ep = aW<<(uint(ib)%32) | ib
	goto o
fo:
	m.StepsLeft = b - 1
	qL = Fn3269(m, aW)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		ek = ej
		el = aW
		em = h8
		en = 2
		goto p
	}
	ic = qL
	goto fp
fq:
	ep = ic
	goto o
br:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = b9
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cf >> 1
	aX = e + 48
	goto bs
bt:
	cg = 0
	q0 = m.G1
	if q0 == 2 {
		goto fu
	}
	eq = 16941435
	ch = aX
	id = cg
	er = cg
	ie = cg
fv:
	ra = m.G1
	if ra == 2 {
		goto fw
	}
	es = cg
fx:
	rh = m.G1
	if rh == 0 {
		goto fy
	}
	eu = id
	ev = ie
fz:
	ri = m.G1
	ih = 0
	if base.B2i32(ri == ih)|base.B2i32(es == ih) != 0 {
		goto fA
	}
	aj = eu
fB:
	rl = m.G1
	if rl == 0 {
		goto fC
	}
	ew = er
fD:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(es == 1) != 0 {
		goto fE
	}
fF:
	rq = m.G1
	if rq == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	rA = m.G1
	if rA == 1 {
		g = aX
		h = cf
		i = C
		j = aU
		k = B
		l = aV
		n = 12
		goto a
	}
	ex = io
	goto bu
fu:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 20
	q4 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	q6 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	q7 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	q8 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	q9 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eq = q5
	ch = q9
	id = q6
	er = q7
	ie = q8
	goto fv
S:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = in
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eq
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = im
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = ev
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 20
	io = 0
	goto R
fw:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 4
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	es = rg
	goto fx
fy:
	ig = m.G0
	et = ig - 16
	m.G0 = et
	*(*int32)(unsafe.Add(a, uint32(et)+12)) = ch
	eu = ig
	ev = et
	goto fz
fA:
	m.StepsLeft = b - 1
	rj = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		il = eu
		im = er
		in = 0
		goto S
	}
	aj = rj
	goto fB
fC:
	ii = aj + 16
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if rm&32 != 0 {
		goto fH
	}
	ij = ii
fI:
	ew = ij
	goto fD
fH:
	rn = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = rn
	goto fI
fE:
	m.StepsLeft = b - 1
	Fn7445(m, aj, ew, eq, ch)
	a = m.M
	b = m.StepsLeft
	ik = 1
	rp = m.G1
	if rp == ik {
		il = aj
		im = ew
		in = ik
		goto S
	}
	goto fF
fG:
	m.G0 = ev + 16
	io = aj
	goto R
bv:
	m.StepsLeft = b - 1
	rD = Fn9103(m, o)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		g = ak
		h = o
		i = al
		j = L
		k = am
		l = x
		n = 13
		goto a
	}
	D = rD
	goto bw
bx:
	ip = *(*int32)(unsafe.Add(a, uint32(o+40)))
	ey = ip
	ci = base.B2i32(ip != 10)
	goto by
bz:
	if ci != 0 {
		cu = ey
		a4 = ci
		a5 = L
		goto bO
	}
	rH = *(*int32)(unsafe.Add(a, uint32(o)))
	iq = 4
	ir = *(*int32)(unsafe.Add(a, uint32(o+iq)))
	is = *(*int32)(unsafe.Add(a, uint32(o+8)))
	rI = *(*int32)(unsafe.Add(a, uint32(ir)))
	rJ = *(*int32)(unsafe.Add(a, uint32(ir+iq)))
	it = rI + rJ<<2
	if uint32(is) < uint32(it) {
		goto fJ
	}
fK:
	ez = 0
fL:
	an = ez
	ck = rH
	cl = base.B2i32(ez == 0)
	goto bA
fJ:
	cj = is
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rK = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(rK))))
	if rL&128 == 0 {
		goto fN
	}
	iu = cj + 28
	if uint32(iu) < uint32(it) {
		cj = iu
		goto fM
	}
	goto fK
fN:
	ez = cj
	goto fL
bB:
	if cl != 0 {
		iU = an
		iV = ck
		iW = cl
		goto bJ
	}
	iv = *(*int32)(unsafe.Add(a, uint32(an+8)))
	rN = *(*int32)(unsafe.Add(a, uint32(iv+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(rN+28)))
	iw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ao == 0 {
		goto T
	}
	if ao&3 != 0 {
		goto T
	}
	if iw&31 == 5 {
		iy = ao
		goto fO
	}
T:
	if iw&8192 != 0 {
		goto fP
	}
	rO = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	ix = rO
fQ:
	rP = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = rP
fO:
	*(*int32)(unsafe.Add(a, uint32(o+40))) = iy
	N = base.B2i32(ck&266 == 0)
	O = iv
	goto bC
fP:
	ix = ao + 12
	goto fQ
bD:
	iz = rQ
	goto bE
bF:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(f == 14) != 0 {
		goto fR
	}
	eD = an
fS:
	sn = m.G1
	if sn == 0 {
		goto fT
	}
	cn = eD
	goto bG
fR:
	rS = m.G1
	if rS == 2 {
		goto fU
	}
	eA = O
fV:
	rZ = m.G1
	if rZ == 2 {
		goto fW
	}
	iA = 0
fX:
	r6 = m.G1
	if r6 == 0 {
		goto fY
	}
	cm = eA
fZ:
	r8 = m.G1
	iC = 0
	if base.B2i32(r8 == iC)|base.B2i32(iA == iC) != 0 {
		goto f0
	}
	iD = cm
f1:
	sb = m.G1
	if sb == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	sm = m.G1
	if sm == 1 {
		g = an
		h = o
		i = N
		j = O
		k = D
		l = x
		n = 14
		goto a
	}
	eD = eC
	goto fS
fU:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 4
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	eA = rY
	goto fV
f3:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = 0
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	iE = 4
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + iE
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = cm
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + iE
	eC = 0
	goto q
fW:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	iA = r5
	goto fX
fY:
	r7 = *(*int32)(unsafe.Add(a, uint32(eA+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(r7+36)))
	if !(0 <= eB+1073741824) {
		cm = eB
		goto fZ
	}
	iB = 1
	eC = eB<<(uint(iB)%32) | iB
	goto q
f0:
	m.StepsLeft = b - 1
	r9 = Fn3269(m, cm)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == 1 {
		goto f3
	}
	iD = r9
	goto f1
f2:
	eC = iD
	goto q
fT:
	ct = eD >> 1
	eM = N
	eN = O
	goto x
bH:
	co = 0
	sp = m.G1
	if sp == 2 {
		goto f4
	}
	a0 = cn
	iF = co
	iG = co
f5:
	sx = m.G1
	if sx == 2 {
		goto f6
	}
	eF = co
f7:
	sE = m.G1
	if sE == 0 {
		goto f8
	}
	cp = iF
	eG = iG
f9:
	sH = m.G1
	if sH == 0 {
		goto ga
	}
	ap = a0
	aq = cp
	a1 = eG
	iH = co
gb:
	sL = m.G1
	if sL == 0 {
		goto gc
	}
	a2 = aq
	iJ = iH
gd:
	sO = m.G1
	if sO == 0 {
		goto ge
	}
	cr = ap
gf:
	sP = m.G1
	iK = 0
	if base.B2i32(sP == iK)|base.B2i32(eF == iK) != 0 {
		goto gg
	}
	eH = a2
gh:
	sS = m.G1
	if sS == 0 {
		a3 = eH
		goto U
	}
	iL = cr
	eI = eH
gi:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(eF == 1) != 0 {
		goto gj
	}
	iN = eI
gk:
	a3 = iN
U:
	sW = m.G1
	if sW == 0 {
		goto gl
	}
	iO = a3
gm:
	eJ = iO
gn:
	sY = m.G1
	if sY == 0 {
		goto gp
	}
	iP = eJ
gq:
	cs = iP
r:
	s0 = m.G1
	if s0 == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ta = m.G1
	if ta == 1 {
		g = cn
		h = o
		i = N
		j = O
		k = D
		l = x
		n = 15
		goto a
	}
	eL = iT
	goto bI
f4:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 12
	st = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(st)))
	su = *(*int32)(unsafe.Add(a, uint32(eE)))
	sv = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	a0 = su
	iF = sv
	iG = sw
	goto f5
W:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = iS
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = iQ
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = iR
	*(*int32)(unsafe.Add(a, uint32(eK)+8)) = a1
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 12
	iT = 0
	goto V
f6:
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA - 4
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	eF = sD
	goto f7
f8:
	sF = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(sF))))
	cp = 0
	eG = sG & 128
	goto f9
ga:
	if eG != 0 {
		cs = cp
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	sI = base.B2i32(cq == 0)
	if cq == 0 {
		cs = cp
		goto r
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	sK = *(*int32)(unsafe.Add(a, uint32(a0)))
	ap = sK
	aq = sJ
	a1 = cq
	iH = sI
	goto gb
gc:
	if ap != 0 {
		iI = *(*int32)(unsafe.Add(a, uint32(aq)))
		a2 = iI
		iJ = base.B2i32(iI == ap)
		goto gd
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(aq+84))))
	if sM&31 == 0 {
		eJ = aq
		goto gn
	}
	sN = *(*int32)(unsafe.Add(a, uint32(aq+36)))
	a3 = sN
	goto U
ge:
	if iJ != 0 {
		iL = ap
		eI = a2
		goto gi
	}
	cr = (ap - a2) >> 2
	goto gf
gg:
	m.StepsLeft = b - 1
	sQ = Fn5675(m, a1, cr)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == 1 {
		iQ = cr
		iR = a2
		iS = 0
		goto W
	}
	eH = sQ
	goto gh
gj:
	m.StepsLeft = b - 1
	sU = Fn5674(m, a1, 0)
	a = m.M
	b = m.StepsLeft
	iM = 1
	sV = m.G1
	if sV == iM {
		iQ = iL
		iR = eI
		iS = iM
		goto W
	}
	iN = sU
	goto gk
gl:
	if a3 != 0 {
		cs = a3
		goto r
	}
	sX = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	iO = sX
	goto gm
gp:
	sZ = *(*int32)(unsafe.Add(a, uint32(eJ+36)))
	iP = sZ
	goto gq
gr:
	iT = cs
	goto V
bK:
	*(*int32)(unsafe.Add(a, uint32(o+40))) = 2
	iX = 0
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(o+36))) = ct
	te = *(*int32)(unsafe.Add(a, uint32(o+40)))
	iY = te
	goto bN
bP:
	cv = 0
	tg = m.G1
	if tg == 2 {
		goto gs
	}
	v = o
	iZ = cv
	eP = cv
gt:
	to = m.G1
	if to == 2 {
		goto gu
	}
	cw = cv
gv:
	tv = m.G1
	if tv == 0 {
		goto gw
	}
	eQ = iZ
gx:
	tx = m.G1
	if tx == 0 {
		goto gy
	}
	ar = eQ
	eR = cv
	cx = eP
gz:
	tC = m.G1
	if tC == 0 {
		goto gA
	}
	i3 = eR
	P = cx
gB:
	tE = m.G1
	if i3 != 0 {
		goto gC
	}
	i4 = 1
gD:
	if i4 != 0 {
		goto gE
	}
	cy = ar
gF:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(cw == 1) != 0 {
		goto gG
	}
	eT = cy
gH:
	tM = m.G1
	if tM == 0 {
		cz = eT
		eU = P
		goto X
	}
	i7 = eT
	i8 = P
gI:
	tN = m.G1
	if tN == 0 {
		goto gJ
	}
	i9 = i7
gK:
	cz = i9
	eU = i8
X:
	tO = m.G1
	if tO == 0 {
		goto gL
	}
	jb = v
gM:
	jc = jb
	a6 = cz
	jd = eU
gN:
	tP = m.G1
	if tP == 0 {
		goto gO
	}
	eV = jc
gP:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(cw == 2) != 0 {
		goto gQ
	}
	jh = eV
gR:
	tT = m.G1
	if tT == 0 {
		goto gS
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t3 = m.G1
	if t3 == 1 {
		g = cu
		h = o
		i = a4
		j = a5
		k = D
		l = x
		n = 16
		goto a
	}
	cA = e1
	goto bQ
gs:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(eO)))
	tm = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	tn = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	v = tl
	iZ = tm
	eP = tn
	goto gt
t:
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = eZ
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY + 4
	tZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = eW
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(e0)+8)) = eY
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + 12
	e1 = 0
	goto s
gu:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	cw = tu
	goto gv
gw:
	tw = *(*int32)(unsafe.Add(a, uint32(v+40)))
	eQ = base.B2i32(tw == 10)
	goto gx
gy:
	if eQ != 0 {
		tz = *(*int32)(unsafe.Add(a, uint32(v)))
		tA = *(*int32)(unsafe.Add(a, uint32(v+4)))
		tB = *(*int32)(unsafe.Add(a, uint32(v+8)))
		m.StepsLeft = b - 1
		i1 = Fn8690(m, tA, tB)
		a = m.M
		b = m.StepsLeft
		ar = i1
		eR = tz
		cx = base.B2i32(i1 == 0)
		goto gz
	}
	i0 = v + 36
	ty = *(*int32)(unsafe.Add(a, uint32(i0)))
	jc = i0
	a6 = ty
	jd = eP
	goto gN
gA:
	if cx != 0 {
		i7 = ar
		i8 = cx
		goto gI
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	tD = Fn5667(m, i2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v+40))) = tD
	i3 = base.B2i32(eR&266 == 0)
	P = i2
	goto gB
gC:
	i4 = tE
	goto gD
gE:
	tF = m.G1
	i5 = 0
	if base.B2i32(tF == i5)|base.B2i32(cw == i5) != 0 {
		goto gT
	}
	eS = ar
gU:
	tI = m.G1
	if tI == 0 {
		goto gV
	}
	cy = eS
	goto gF
gT:
	m.StepsLeft = b - 1
	tG = Fn5671(m, P)
	a = m.M
	b = m.StepsLeft
	tH = m.G1
	if tH == 1 {
		eW = v
		eX = ar
		eY = P
		eZ = 0
		goto t
	}
	eS = tG
	goto gU
gV:
	cz = eS >> 1
	eU = P
	goto X
gG:
	m.StepsLeft = b - 1
	tK = Fn9045(m, cy)
	a = m.M
	b = m.StepsLeft
	i6 = 1
	tL = m.G1
	if tL == i6 {
		eW = v
		eX = cy
		eY = P
		eZ = i6
		goto t
	}
	eT = tK
	goto gH
gJ:
	*(*int32)(unsafe.Add(a, uint32(v+40))) = 2
	i9 = 0
	goto gK
gL:
	ja = v + 36
	*(*int32)(unsafe.Add(a, uint32(ja))) = cz
	jb = ja
	goto gM
gO:
	je = 0
	jf = base.B2i32(a6+1073741824 < je)
	if jf != je {
		eV = jf
		goto gP
	}
	jg = 1
	e1 = a6<<(uint(jg)%32) | jg
	goto s
gQ:
	m.StepsLeft = b - 1
	tR = Fn3269(m, a6)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		eW = eV
		eX = a6
		eY = jd
		eZ = 2
		goto t
	}
	jh = tR
	goto gR
gS:
	e1 = jh
	goto s
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cA >> 1
	a7 = e + 16
	goto bS
bT:
	cB = 0
	t6 = m.G1
	if t6 == 2 {
		goto gW
	}
	e2 = 16941469
	cC = a7
	ji = cB
	e3 = cB
	jj = cB
gX:
	ug = m.G1
	if ug == 2 {
		goto gY
	}
	e4 = cB
gZ:
	un = m.G1
	if un == 0 {
		goto g0
	}
	e6 = ji
	e7 = jj
g1:
	uo = m.G1
	jl = 0
	if base.B2i32(uo == jl)|base.B2i32(e4 == jl) != 0 {
		goto g2
	}
	as = e6
g3:
	ur = m.G1
	if ur == 0 {
		goto g4
	}
	e8 = e3
g5:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(e4 == 1) != 0 {
		goto g6
	}
g7:
	uw = m.G1
	if uw == 0 {
		goto g8
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	uG = m.G1
	if uG == 1 {
		g = a7
		h = cA
		i = a4
		j = a5
		k = D
		l = x
		n = 17
		goto a
	}
	e9 = js
	goto bU
gW:
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 - 20
	ua = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ua)))
	ub = *(*int32)(unsafe.Add(a, uint32(a8)))
	uc = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ud = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ue = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	uf = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	e2 = ub
	cC = uf
	ji = uc
	e3 = ud
	jj = ue
	goto gX
Z:
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = jr
	uz = m.G2
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uB + 4
	uC = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = e2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = jp
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = jq
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = e7
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF + 20
	js = 0
	goto Y
gY:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 4
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	e4 = um
	goto gZ
g0:
	jk = m.G0
	e5 = jk - 16
	m.G0 = e5
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = cC
	e6 = jk
	e7 = e5
	goto g1
g2:
	m.StepsLeft = b - 1
	up = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	uq = m.G1
	if uq == 1 {
		jp = e6
		jq = e3
		jr = 0
		goto Z
	}
	as = up
	goto g3
g4:
	jm = as + 16
	us = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if us&32 != 0 {
		goto g9
	}
	jn = jm
ha:
	e8 = jn
	goto g5
g9:
	ut = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = ut
	goto ha
g6:
	m.StepsLeft = b - 1
	Fn7445(m, as, e8, e2, cC)
	a = m.M
	b = m.StepsLeft
	jo = 1
	uv = m.G1
	if uv == jo {
		jp = as
		jq = e8
		jr = jo
		goto Z
	}
	goto g7
g8:
	m.G0 = e7 + 16
	js = as
	goto Y
bW:
	uJ = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if uJ != 0 {
		goto hb
	}
	jt = 16901342
hc:
	*(*int32)(unsafe.Add(a, uint32(e))) = jt
	goto bX
hb:
	jt = 16901360
	goto hc
bY:
	cE = 0
	uL = m.G1
	if uL == 2 {
		goto hd
	}
	ff = 16940983
	cF = e
	ju = cE
	fg = cE
	jv = cE
he:
	uV = m.G1
	if uV == 2 {
		goto hf
	}
	fh = cE
hg:
	u2 = m.G1
	if u2 == 0 {
		goto hh
	}
	fj = ju
	fk = jv
hi:
	u3 = m.G1
	jx = 0
	if base.B2i32(u3 == jx)|base.B2i32(fh == jx) != 0 {
		goto hj
	}
	at = fj
hk:
	u6 = m.G1
	if u6 == 0 {
		goto hl
	}
	fl = fg
hm:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(fh == 1) != 0 {
		goto hn
	}
ho:
	vb = m.G1
	if vb == 0 {
		goto hp
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	vl = m.G1
	if vl == 1 {
		g = cD
		h = fa
		i = fb
		j = fc
		k = fd
		l = fe
		n = 18
		goto a
	}
	jF = jE
	goto bZ
hd:
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO - 20
	uP = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(uP)))
	uQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	uR = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	uS = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	uT = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	uU = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ff = uQ
	cF = uU
	ju = uR
	fg = uS
	jv = uT
	goto he
ab:
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = jD
	ve = m.G2
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = vg + 4
	vh = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ff
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = jB
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = jC
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = fk
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk + 20
	jE = 0
	goto aa
hf:
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY - 4
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	fh = u1
	goto hg
hh:
	jw = m.G0
	fi = jw - 16
	m.G0 = fi
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = cF
	fj = jw
	fk = fi
	goto hi
hj:
	m.StepsLeft = b - 1
	u4 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		jB = fj
		jC = fg
		jD = 0
		goto ab
	}
	at = u4
	goto hk
hl:
	jy = at + 16
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if u7&32 != 0 {
		goto hq
	}
	jz = jy
hr:
	fl = jz
	goto hm
hq:
	u8 = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = u8
	goto hr
hn:
	m.StepsLeft = b - 1
	Fn7445(m, at, fl, ff, cF)
	a = m.M
	b = m.StepsLeft
	jA = 1
	va = m.G1
	if va == jA {
		jB = at
		jC = fl
		jD = jA
		goto ab
	}
	goto ho
hp:
	m.G0 = fk + 16
	jE = at
	goto aa
b0:
	m.G0 = e + 80
	m.StepsLeft = b
	return au
b1:
	m.StepsLeft = b - 1
	Fn4020(m, bh, 16789107)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		g = cG
		h = bh
		i = cH
		j = cI
		k = cJ
		l = cK
		n = 19
		goto a
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g5, g6, g7, g8, g9, B, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, hm, g, cE, eP, cF, cG, cH, eQ, eR, J, C, y, z int32
	var A, hn, ho, hp, hq, hr, hs, ht, i, hu, hv, eS, eT, hw, bt, aT int32
	var e, hx, cI, hy, hz, ah, cJ, cK, cL, cM, bu, cN, eU, cO, cP, hA int32
	var aw, cQ, eV, hB, hC, bv, aU, eW, eX, O, hD, aV, cR, bw, cS, eY int32
	var cT, cU, hE, P, cV, eZ, bx, hF, cW, e0, hG, cX, by, e1, e2, cY int32
	var cZ, hH, hI, hJ, ai, c0, c1, c2, c3, bz, c4, e3, c5, c6, hK, ax int32
	var c7, e4, hL, hM, bA, aW, e5, e6, aj, hN, bB, c8, bC, c9, e7, da int32
	var db, hO, ak, dc, hP, hQ, dd, bD, e8, e9, fa, fb, fc, fd, de, G int32
	var ay, bE, df, al, hR, fe, aX, aY, aZ, a0, hS, ff, hT, hU, dg, dh int32
	var a1, a2, hV, hW, hX, a3, a4, hY, fg, hZ, h0, c, bF, fh, fi, di int32
	var dj, d, h1, fj, dk, bG, h2, dl, h3, h4, am, dm, dn, do, dp, bH int32
	var dq, fk, dr, ds, h5, az, dt, fl, h6, h7, bI, a5, fm, fn, Q, h8 int32
	var a6, du, bJ, dv, fo, dw, dx, h9, R, dy, fp, bK, ia, dz, fq, ib int32
	var dA, bL, fr, fs, dB, dC, ic, id, ie, an, dD, dE, dF, dG, bM, dH int32
	var ft, dI, dJ, ig, aA, dK, fu, ih, ii, bN, a7, fv, fw, ao, ij, bO int32
	var dL, bP, dM, fx, dN, dO, ik, ap, dP, il, im, dQ, bQ, fy, fz, fA int32
	var fB, fC, fD, bR, S, bS, dR, dS, in, fE, a8, a9, ba, bb, io, ip int32
	var iq, fF, dT, bT, bU, ir, is, it, bV, bW, iu, iv, dU, fG, dV, dW int32
	var iw, fH, dX, ix, fI, h, aB, fJ, bc, aC, iy, aD, dY, iz, iA, bX int32
	var fK, iB, iC, fL, iD, bd, bY, bZ, b0, iE, iF, iG, aq, iH, fM, iI int32
	var b1, b2, b3, iJ, iK, iL, K, iM, iN, iO, fN, dZ, fO, iP, iQ, fP int32
	var fQ, fR, fS, aE, aF, aG, f, iR, iS, iT, fT, be, H, b4, iU, iV int32
	var bf, iW, iX, iY, d0, iZ, ar, d1, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var fU, i8, fV, fW, i9, ja, fX, jb, jc, fY, jd, je, fZ, f0, jf, jg int32
	var jh, d2, ji, f1, jj, jk, jl, jm, jn, jo, jp, bg, jq, f2, b5, f3 int32
	var jr, d3, js, f4, f5, d4, f6, f7, d5, T, d6, b6, D, jt, as, at int32
	var L, bh, f8, f9, ju, bi, d7, jv, jw, I, b7, bj, jx, jy, bk, jz int32
	var jA, jB, d8, jC, au, d9, jD, jE, jF, jG, jH, jI, jJ, jK, ga, jL int32
	var gb, gc, jM, jN, gd, jO, jP, ge, jQ, jR, gf, gg, jS, jT, jU, ea int32
	var jV, gh, jW, jX, jY, jZ, j0, j1, j2, bl, j3, gi, b8, gj, j4, j5 int32
	var gk, gl, bm, b9, gm, gn, gp, gq, ca, cb, cc, cd, ce, cf, j6, cg int32
	var ch, ci, cj, ck, cl, j7, gr, gs, cm, eb, aH, aI, aJ, aK, aL, j8 int32
	var j9, ka, gt, bn, kb, kc, ec, ed, kd, gu, ee, ef, eg, eh, ei, cn int32
	var ej, ke, gv, co, ek, bo, cp, cq, cr, cs, kf, kg, kh, aM, gw, gx int32
	var ct, aN, aO, bp, ki, gy, kj, gz, kk, U, aP, V, kl, km, bq, kn int32
	var gA, gB, av, aQ, cu, cv, cw, ko, kp, aR, br, bs, aS, gC, gD, el int32
	var em, en, eo, ep, eq, er, es, kq, kr, ks, gE, gF, gG, gH, gI, gJ int32
	var cx, kt, gK, gL, ku, kv, gM, gN, gO, gP, gQ, cy, cz, et, gR, eu int32
	var ev, ew, kw, gS, gT, ex, kx, cA, ey, ez, cB, ky, kz, kA, cC, cD int32
	var kB, kC, gU, gV, kD, eA, kE, gW, gX, gY, W, X, Y, N, Z, aa int32
	var ab, ac, ad, ae, af, ag, kF, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, kG, gZ, kH, kI, kJ, kK, kL, kM, kN, g0, kO, kP int32
	var kQ, kR, kS, kT, kU, g1, kV, kW, eO, kX, g2, g3, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, g4, k6, k7, k8, k9, la, lb, lc, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, ld, le, lf, lg, lh, li int32
	var E, lj, lk, ll int32
	var lm, ln int64
	_, _, _, _, _, _, _, _, _ = hA, hE, hK, hO, h5, h9, ig, ik, kY
	F = 0
	g5 = m.G1
	if g5 == 2 {
		goto A
	}
	g = l0
	cE = l1
	eP = F
	cF = F
	cG = F
	cH = F
	eQ = F
	eR = F
	J = F
	C = F
	y = F
	z = F
	A = F
B:
	hn = m.G1
	if hn == 2 {
		goto C
	}
	i = F
D:
	hu = m.G1
	if hu == 0 {
		goto E
	}
	bt = eP
	aT = eQ
	e = eR
F:
	hx = m.G1
	if hx == 0 {
		goto G
	}
	de = cE
	G = bt
	ay = cF
	bE = cG
	df = cH
	al = aT
H:
	hR = m.G1
	if hR == 0 {
		goto I
	}
	aX = g
	aY = de
	aZ = bE
	a0 = df
J:
	hS = m.G1
	ff = 0
	if base.B2i32(hS == ff)|base.B2i32(i == ff) != 0 {
		goto K
	}
L:
	hU = m.G1
	if hU == 0 {
		W = aX
		X = aY
		Y = G
		N = ay
		Z = aZ
		aa = a0
		ab = al
		ac = J
		ad = C
		ae = y
		af = z
		ag = A
		goto b
	}
	dg = aX
	dh = aY
	a1 = aZ
	a2 = a0
M:
	hV = m.G1
	if hV == 0 {
		goto N
	}
	a3 = dg
	a4 = dh
O:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
Q:
	h0 = m.G1
	if h0 == 0 {
		W = a3
		X = a4
		Y = G
		N = ay
		Z = a1
		aa = a2
		ab = al
		ac = J
		ad = C
		ae = y
		af = z
		ag = A
		goto b
	}
	c = a3
	bF = a4
	fh = G
	fi = ay
	di = a1
	dj = a2
	d = al
R:
	h1 = m.G1
	if h1 == 0 {
		goto S
	}
	dk = fh
	bG = fi
T:
	h2 = m.G1
	if h2 == 0 {
		goto U
	}
	bR = bF
	S = dk
	bS = bG
	dR = di
	dS = dj
V:
	in = m.G1
	if in == 0 {
		goto W
	}
	a8 = bR
	a9 = bS
	ba = dR
	bb = dS
X:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(i == 2) != 0 {
		goto Y
	}
Z:
	iq = m.G1
	if iq == 0 {
		dU = a8
		fG = a9
		dV = ba
		dW = bb
		goto aa
	}
	fF = a8
	dT = a9
	bT = ba
	bU = bb
ab:
	ir = m.G1
	if ir == 0 {
		goto ac
	}
	bV = fF
	bW = dT
ad:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(i == 3) != 0 {
		goto ae
	}
af:
	dU = bV
	fG = bW
	dV = bT
	dW = bU
aa:
	iw = m.G1
	if iw == 0 {
		goto ag
	}
	h = dU
	aB = S
	fJ = fG
	bc = dV
	aC = dW
ah:
	iy = m.G1
	if iy == 0 {
		goto ai
	}
	aD = fJ
	dY = J
aj:
	iz = m.G1
	if iz == 0 {
		goto ak
	}
	bd = aB
	bY = aD
	bZ = bc
	b0 = dY
al:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(i == 4) != 0 {
		goto am
	}
	aq = bY
an:
	iH = m.G1
	if iH == 0 {
		goto ao
	}
	b1 = bd
	b2 = bZ
	b3 = b0
ap:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(i == 5) != 0 {
		goto aq
	}
	K = b1
ar:
	iM = m.G1
	if iM == 0 {
		goto as
	}
	fR = aq
	fS = b3
at:
	aE = K
	aF = fR
	aG = b2
	f = fS
c:
	iR = m.G1
	if iR == 0 {
		goto au
	}
	be = aE
	H = aF
	b4 = aG
av:
	iU = m.G1
	if iU == 0 {
		goto aw
	}
	bf = b4
ax:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(i == 6) != 0 {
		goto ay
	}
	d0 = be
az:
	iZ = m.G1
	if iZ == 0 {
		b5 = d0
		f3 = bf
		goto aA
	}
	ar = d0
	d1 = bf
aB:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(i == 7) != 0 {
		goto aC
	}
	f2 = ar
aD:
	b5 = f2
	f3 = d1
aA:
	jr = m.G1
	if jr == 0 {
		goto aE
	}
	d5 = b5
	T = H
	d6 = f3
	b6 = aC
	D = C
aF:
	jt = m.G1
	if jt == 0 {
		goto aG
	}
	as = y
	at = A
aH:
	L = d5
	bh = d6
	f8 = b6
	f9 = z
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = m.G1
	if ju == 0 {
		goto aJ
	}
	I = bh
	b7 = f8
	bj = f9
aK:
	jx = m.G1
	if jx == 0 {
		goto aL
	}
	bk = b7
aM:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(i == 8) != 0 {
		goto aN
	}
	d8 = L
aO:
	jC = m.G1
	if jC == 0 {
		b8 = d8
		gj = bk
		goto aP
	}
	au = d8
	d9 = bk
aQ:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(i == 9) != 0 {
		goto aR
	}
	gi = au
aS:
	b8 = gi
	gj = d9
aP:
	j4 = m.G1
	if j4 == 0 {
		goto aT
	}
	gn = b8
	gp = I
	gq = gj
aU:
	ca = gn
	cb = gp
	cc = gq
	cd = as
	ce = bj
	cf = at
aV:
	j6 = m.G1
	if j6 == 0 {
		goto aW
	}
	cg = ca
	ch = cb
	ci = cc
	cj = cd
	ck = ce
	cl = cf
i:
	j7 = m.G1
	if j7 == 0 {
		goto aX
	}
	gs = T
aY:
	cm = cg
	eb = gs
	aH = ch
	aI = ci
	aJ = cj
	aK = ck
	aL = cl
aZ:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(i == 10) != 0 {
		goto a0
	}
a1:
	ka = m.G1
	if ka == 0 {
		goto a2
	}
	ee = cm
	ef = eb
	eg = aH
	eh = aI
	ei = aJ
	cn = aK
	ej = aL
a3:
	ke = m.G1
	if cn != 0 {
		goto a4
	}
	gv = 1
a5:
	if gv == 0 {
		aM = ee
		gw = ef
		gx = eg
		ct = eh
		aN = ei
		aO = cn
		bp = ej
		goto a6
	}
	co = ee
	ek = ef
	bo = eg
	cp = eh
	cq = ei
	cr = cn
	cs = ej
a7:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(i == 11) != 0 {
		goto a8
	}
a9:
	kh = m.G1
	if kh == 0 {
		goto ba
	}
	aM = co
	gw = ek
	gx = bo
	ct = cp
	aN = cq
	aO = cr
	bp = cs
a6:
	ki = m.G1
	if ki == 0 {
		goto bb
	}
	U = h
	aP = gw
	V = gx
bc:
	kl = m.G1
	if kl == 0 {
		goto bd
	}
	av = aP
	aQ = V
	cu = ct
	cv = D
	cw = bp
be:
	ko = m.G1
	if ko == 0 {
		goto bf
	}
	ep = cu
	eq = f
	er = aN
	es = aO
bg:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(i == 12) != 0 {
		goto bh
	}
	gE = ep
bi:
	gF = av
	gG = aQ
	gH = eq
	gI = er
	gJ = es
	cx = gE
bj:
	kt = m.G1
	if kt == 0 {
		goto bk
	}
	gO = gF
	gP = gG
bl:
	gQ = gO
	cy = gP
	cz = cx
	et = gH
	gR = cv
	eu = gI
	ev = gJ
	ew = cw
bm:
	kw = m.G1
	if kw == 0 {
		goto bn
	}
	cA = aM
	ey = gQ
	ez = cy
	cB = gR
bo:
	ky = m.G1
	if ky == 0 {
		goto bp
	}
	cC = cA
	cD = ez
bq:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(i == 13) != 0 {
		goto br
	}
bs:
	gU = cC
	gV = cD
bt:
	kD = m.G1
	if kD == 0 {
		goto bu
	}
	gX = c
	gY = gU
bv:
	W = gX
	X = U
	Y = gY
	N = ey
	Z = gV
	aa = cz
	ab = d
	ac = et
	ad = cB
	ae = eu
	af = ev
	ag = ew
b:
	kF = m.G1
	if kF == 0 {
		goto bw
	}
	eB = W
	eC = X
	eD = Y
	eE = N
	eF = Z
	eG = aa
	eH = ab
	eI = e
	eJ = ac
	eK = ad
	eL = ae
	eM = af
	eN = ag
j:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(i == 14) != 0 {
		goto bx
	}
by:
	lc = m.G1
	if lc == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 52
	g9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(B)))
	hb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	he = *(*int32)(unsafe.Add(a, uint32(B)+20))
	hf = *(*int32)(unsafe.Add(a, uint32(B)+24))
	hg = *(*int32)(unsafe.Add(a, uint32(B)+28))
	hh = *(*int32)(unsafe.Add(a, uint32(B)+32))
	hi = *(*int32)(unsafe.Add(a, uint32(B)+36))
	hj = *(*int32)(unsafe.Add(a, uint32(B)+40))
	hk = *(*int32)(unsafe.Add(a, uint32(B)+44))
	hl = *(*int32)(unsafe.Add(a, uint32(B)+48))
	hm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = ha
	cE = hm
	eP = hb
	cF = hc
	cG = hd
	cH = he
	eQ = hf
	eR = hg
	J = hh
	C = hi
	y = hj
	z = hk
	A = hl
	goto B
a:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = x
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = w
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 52
	m.StepsLeft = b
	return 0
C:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	i = ht
	goto D
E:
	hv = m.G0
	eS = hv - 32
	m.G0 = eS
	eT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	hw = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bt = base.B2i32(uint32(eT) < uint32(hw))
	aT = eT
	e = eS
	goto F
G:
	if bt != 0 {
		c = g
		bF = cE
		fh = bt
		fi = cF
		di = cG
		dj = cH
		d = aT
		goto R
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cI == 0 {
		goto bA
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ah = aT - hz
	cJ = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if cJ == 0 {
		O = ah
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	if cM == cL {
		bv = cL
		aU = ah
		goto l
	}
	bu = cL
	cN = cM
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 1
	cO = int32(uint32(cN-bu)>>(uint(eU)%32)) + bu
	cP = *(*int32)(unsafe.Add(a, uint32(cK+cO<<3)))
	hA = base.B2i32(uint32(ah) < uint32(cP))
	if uint32(ah) < uint32(cP) {
		goto bC
	}
	aw = cO + eU
bD:
	if uint32(ah) < uint32(cP) {
		goto bE
	}
	cQ = cN
bF:
	if uint32(aw) < uint32(cQ) {
		bu = aw
		cN = cQ
		goto bB
	}
	if aw == 0 {
		goto bG
	}
	eV = cK + aw<<3
	hB = *(*int32)(unsafe.Add(a, uint32(eV-8)))
	hC = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	bv = aw
	aU = ah - hB + hC
l:
	if uint32(cM) <= uint32(bv) {
		O = aU
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cK+bv<<3+4)))
	if uint32(aU) < uint32(eW) {
		goto bH
	}
	eX = eW
bI:
	O = eX
k:
	hD = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	cR = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	if cR == 0 {
		goto m
	}
	bw = 0
	cS = cR
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	cT = int32(uint32(cS-bw)>>(uint(eY)%32)) + bw
	cU = *(*int32)(unsafe.Add(a, uint32(aV+cT<<3)))
	hE = base.B2i32(uint32(O) < uint32(cU))
	if uint32(O) < uint32(cU) {
		goto bK
	}
	P = cT + eY
bL:
	if uint32(O) < uint32(cU) {
		goto bM
	}
	cV = cS
bN:
	if uint32(P) < uint32(cV) {
		bw = P
		cS = cV
		goto bJ
	}
	if P == 0 {
		bx = P
		goto bO
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aV+P<<3-8)))
	if eZ != O {
		cW = P
		e0 = eZ
		goto bP
	}
	bx = P - 1
bO:
	if bx == 0 {
		goto m
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aV+bx<<3-8)))
	cW = bx
	e0 = hF
bP:
	hG = *(*int32)(unsafe.Add(a, uint32(aV+cW<<3-4)))
	cX = cW
	by = hG + (O - e0)
bQ:
	if uint32(cR) <= uint32(cX) {
		cY = by
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aV+cX<<3+4)))
	if uint32(by) < uint32(e1) {
		goto bR
	}
	e2 = e1
bS:
	cY = e2
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cZ == 0 {
		goto bT
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ai = aT - hJ
	c0 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if c0 == 0 {
		aj = ai
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	if c3 == c2 {
		bA = c2
		aW = ai
		goto p
	}
	bz = c2
	c4 = c3
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	c5 = int32(uint32(c4-bz)>>(uint(e3)%32)) + bz
	c6 = *(*int32)(unsafe.Add(a, uint32(c1+c5<<3)))
	hK = base.B2i32(uint32(ai) < uint32(c6))
	if uint32(ai) < uint32(c6) {
		goto bV
	}
	ax = c5 + e3
bW:
	if uint32(ai) < uint32(c6) {
		goto bX
	}
	c7 = c4
bY:
	if uint32(ax) < uint32(c7) {
		bz = ax
		c4 = c7
		goto bU
	}
	if ax == 0 {
		goto bZ
	}
	e4 = c1 + ax<<3
	hL = *(*int32)(unsafe.Add(a, uint32(e4-8)))
	hM = *(*int32)(unsafe.Add(a, uint32(e4-4)))
	bA = ax
	aW = ai - hL + hM
p:
	if uint32(c3) <= uint32(bA) {
		aj = aW
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c1+bA<<3+4)))
	if uint32(aW) < uint32(e5) {
		goto b0
	}
	e6 = e5
b1:
	aj = e6
o:
	hN = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c8 = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	if c8 == 0 {
		goto q
	}
	bC = 0
	c9 = c8
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 1
	da = int32(uint32(c9-bC)>>(uint(e7)%32)) + bC
	db = *(*int32)(unsafe.Add(a, uint32(bB+da<<3)))
	hO = base.B2i32(uint32(aj) < uint32(db))
	if uint32(aj) < uint32(db) {
		goto b3
	}
	ak = da + e7
b4:
	if uint32(aj) < uint32(db) {
		goto b5
	}
	dc = c9
b6:
	if uint32(ak) < uint32(dc) {
		bC = ak
		c9 = dc
		goto b2
	}
	if ak == 0 {
		goto q
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bB+ak<<3-8)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bB+ak<<3-4)))
	dd = ak
	bD = hQ + (aj - hP)
b7:
	if uint32(c8) <= uint32(dd) {
		fa = bD
		goto b8
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bB+dd<<3+4)))
	if uint32(bD) < uint32(e8) {
		goto b9
	}
	e9 = e8
ca:
	fa = e9
b8:
	fb = fa
cb:
	fc = g + 62
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	de = fd
	G = cY
	ay = 0
	bE = fb
	df = fc
	al = base.B2i32(fd != 8)
	goto H
bA:
	hy = *(*int32)(unsafe.Add(a, uint32(g+32)))
	cY = hy
	goto n
bC:
	aw = bu
	goto bD
bE:
	cQ = cO
	goto bF
bG:
	bv = 0
	aU = ah
	goto l
bH:
	eX = aU
	goto bI
m:
	cX = 0
	by = O + hD
	goto bQ
bK:
	P = bw
	goto bL
bM:
	cV = cT
	goto bN
bR:
	e2 = by
	goto bS
bT:
	hH = *(*int32)(unsafe.Add(a, uint32(g+32)))
	hI = *(*int32)(unsafe.Add(a, uint32(g+36)))
	fb = hI + hH
	goto cb
bV:
	ax = bz
	goto bW
bX:
	c7 = c5
	goto bY
bZ:
	bA = 0
	aW = ai
	goto p
b0:
	e6 = aW
	goto b1
q:
	dd = 0
	bD = aj + hN
	goto b7
b3:
	ak = bC
	goto b4
b5:
	dc = da
	goto b6
b9:
	e9 = bD
	goto ca
I:
	if al != 0 {
		dg = g
		dh = de
		a1 = bE
		a2 = df
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16777635
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	lm = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lm
	aX = fe + 276
	aY = fe + 4
	aZ = bE - G
	a0 = e + 16
	goto J
K:
	m.StepsLeft = b - 1
	Fn9231(m, aY, aX, G, aZ, 253, a0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		j = aX
		k = aY
		l = G
		n = ay
		o = aZ
		p = a0
		q = al
		r = e
		s = J
		t = C
		u = y
		v = z
		w = A
		x = 0
		goto a
	}
	goto L
N:
	hW = dh + 1
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(hW)
	hX = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	a3 = hX
	a4 = a1 - G
	goto O
P:
	m.StepsLeft = b - 1
	Fn9548(m, a3, G, a4, 16777635, 19)
	a = m.M
	b = m.StepsLeft
	fg = 1
	hZ = m.G1
	if hZ == fg {
		j = a3
		k = a4
		l = G
		n = ay
		o = a1
		p = a2
		q = al
		r = e
		s = J
		t = C
		u = y
		v = z
		w = A
		x = fg
		goto a
	}
	goto Q
S:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dk = fj
	bG = base.B2i32(fj != bF)
	goto T
U:
	if bG != 0 {
		h = bF
		aB = dk
		fJ = bG
		bc = di
		aC = dj
		goto ah
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if dl == 0 {
		goto cc
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	am = d - h4
	dm = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if dm == 0 {
		Q = am
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = 0
	dp = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	if dp == do {
		bI = do
		a5 = am
		goto s
	}
	bH = do
	dq = dp
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = 1
	dr = int32(uint32(dq-bH)>>(uint(fk)%32)) + bH
	ds = *(*int32)(unsafe.Add(a, uint32(dn+dr<<3)))
	h5 = base.B2i32(uint32(am) < uint32(ds))
	if uint32(am) < uint32(ds) {
		goto ce
	}
	az = dr + fk
cf:
	if uint32(am) < uint32(ds) {
		goto cg
	}
	dt = dq
ch:
	if uint32(az) < uint32(dt) {
		bH = az
		dq = dt
		goto cd
	}
	if az == 0 {
		goto ci
	}
	fl = dn + az<<3
	h6 = *(*int32)(unsafe.Add(a, uint32(fl-8)))
	h7 = *(*int32)(unsafe.Add(a, uint32(fl-4)))
	bI = az
	a5 = am - h6 + h7
s:
	if uint32(dp) <= uint32(bI) {
		Q = a5
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(dn+bI<<3+4)))
	if uint32(a5) < uint32(fm) {
		goto cj
	}
	fn = fm
ck:
	Q = fn
r:
	h8 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(dl)))
	du = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	if du == 0 {
		goto t
	}
	bJ = 0
	dv = du
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 1
	dw = int32(uint32(dv-bJ)>>(uint(fo)%32)) + bJ
	dx = *(*int32)(unsafe.Add(a, uint32(a6+dw<<3)))
	h9 = base.B2i32(uint32(Q) < uint32(dx))
	if uint32(Q) < uint32(dx) {
		goto cm
	}
	R = dw + fo
cn:
	if uint32(Q) < uint32(dx) {
		goto co
	}
	dy = dv
cp:
	if uint32(R) < uint32(dy) {
		bJ = R
		dv = dy
		goto cl
	}
	if R == 0 {
		bK = R
		goto cq
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a6+R<<3-8)))
	if fp != Q {
		dz = R
		fq = fp
		goto cr
	}
	bK = R - 1
cq:
	if bK == 0 {
		goto t
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a6+bK<<3-8)))
	dz = bK
	fq = ia
cr:
	ib = *(*int32)(unsafe.Add(a, uint32(a6+dz<<3-4)))
	dA = dz
	bL = ib + (Q - fq)
cs:
	if uint32(du) <= uint32(dA) {
		dB = bL
		goto u
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a6+dA<<3+4)))
	if uint32(bL) < uint32(fr) {
		goto ct
	}
	fs = fr
cu:
	dB = fs
u:
	dC = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if dC == 0 {
		goto cv
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c+8)))
	an = d - ie
	dD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if dD == 0 {
		ao = an
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = 0
	dG = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	if dG == dF {
		bN = dF
		a7 = an
		goto w
	}
	bM = dF
	dH = dG
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 1
	dI = int32(uint32(dH-bM)>>(uint(ft)%32)) + bM
	dJ = *(*int32)(unsafe.Add(a, uint32(dE+dI<<3)))
	ig = base.B2i32(uint32(an) < uint32(dJ))
	if uint32(an) < uint32(dJ) {
		goto cx
	}
	aA = dI + ft
cy:
	if uint32(an) < uint32(dJ) {
		goto cz
	}
	dK = dH
cA:
	if uint32(aA) < uint32(dK) {
		bM = aA
		dH = dK
		goto cw
	}
	if aA == 0 {
		goto cB
	}
	fu = dE + aA<<3
	ih = *(*int32)(unsafe.Add(a, uint32(fu-8)))
	ii = *(*int32)(unsafe.Add(a, uint32(fu-4)))
	bN = aA
	a7 = an - ih + ii
w:
	if uint32(dG) <= uint32(bN) {
		ao = a7
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(dE+bN<<3+4)))
	if uint32(a7) < uint32(fv) {
		goto cC
	}
	fw = fv
cD:
	ao = fw
v:
	ij = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(dC)))
	dL = *(*int32)(unsafe.Add(a, uint32(dC+4)))
	if dL == 0 {
		goto x
	}
	bP = 0
	dM = dL
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 1
	dN = int32(uint32(dM-bP)>>(uint(fx)%32)) + bP
	dO = *(*int32)(unsafe.Add(a, uint32(bO+dN<<3)))
	ik = base.B2i32(uint32(ao) < uint32(dO))
	if uint32(ao) < uint32(dO) {
		goto cF
	}
	ap = dN + fx
cG:
	if uint32(ao) < uint32(dO) {
		goto cH
	}
	dP = dM
cI:
	if uint32(ap) < uint32(dP) {
		bP = ap
		dM = dP
		goto cE
	}
	if ap == 0 {
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(bO+ap<<3-8)))
	im = *(*int32)(unsafe.Add(a, uint32(bO+ap<<3-4)))
	dQ = ap
	bQ = im + (ao - il)
cJ:
	if uint32(dL) <= uint32(dQ) {
		fA = bQ
		goto cK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bO+dQ<<3+4)))
	if uint32(bQ) < uint32(fy) {
		goto cL
	}
	fz = fy
cM:
	fA = fz
cK:
	fB = fA
cN:
	fC = c + 62
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	bR = base.B2i32(fD != 8)
	S = dB
	bS = fB
	dR = fC
	dS = fD
	goto V
cc:
	h3 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	dB = h3
	goto u
ce:
	az = bH
	goto cf
cg:
	dt = dr
	goto ch
ci:
	bI = 0
	a5 = am
	goto s
cj:
	fn = a5
	goto ck
t:
	dA = 0
	bL = Q + h8
	goto cs
cm:
	R = bJ
	goto cn
co:
	dy = dw
	goto cp
ct:
	fs = bL
	goto cu
cv:
	ic = *(*int32)(unsafe.Add(a, uint32(c+32)))
	id = *(*int32)(unsafe.Add(a, uint32(c+36)))
	fB = id + ic
	goto cN
cx:
	aA = bM
	goto cy
cz:
	dK = dI
	goto cA
cB:
	bN = 0
	a7 = an
	goto w
cC:
	fw = a7
	goto cD
x:
	dQ = 0
	bQ = ao + ij
	goto cJ
cF:
	ap = bP
	goto cG
cH:
	dP = dN
	goto cI
cL:
	fz = bQ
	goto cM
W:
	if bR != 0 {
		fF = bR
		dT = bS
		bT = dR
		bU = dS
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16777635
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	ln = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ln
	a8 = fE + 4
	a9 = bS - S
	ba = fE + 276
	bb = e + 8
	goto X
Y:
	m.StepsLeft = b - 1
	Fn9231(m, a8, ba, S, a9, 253, bb)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		j = c
		k = a8
		l = S
		n = a9
		o = ba
		p = bb
		q = d
		r = e
		s = J
		t = C
		u = y
		v = z
		w = A
		x = 2
		goto a
	}
	goto Z
ac:
	is = bU + 1
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(is)
	it = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bV = it
	bW = dT - S
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn9548(m, bV, S, bW, 16777635, 19)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		j = c
		k = bV
		l = S
		n = bW
		o = bT
		p = bU
		q = d
		r = e
		s = J
		t = C
		u = y
		v = z
		w = A
		x = 3
		goto a
	}
	goto af
ag:
	fH = 1
	dX = c + 12
	ix = *(*int32)(unsafe.Add(a, uint32(dX)))
	fI = ix + fH
	*(*int32)(unsafe.Add(a, uint32(dX))) = fI
	W = fI
	X = dU
	Y = dX
	N = fH
	Z = dV
	aa = dW
	ab = d
	ac = J
	ad = C
	ae = y
	af = z
	ag = A
	goto b
ai:
	aD = base.B2i32(aB == 45)
	dY = 1
	goto aj
ak:
	if aD != 0 {
		aE = aB
		aF = aD
		aG = bc
		f = dY
		goto c
	}
	iA = base.B2i32(uint32((aB-48)&255) < 10)
	if uint32((aB-48)&255) < 10 {
		aE = iA
		aF = aD
		aG = bc
		f = 1
		goto c
	}
	bX = 0
	fK = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	iB = base.B2i32(bX <= fK)
	if bX <= fK {
		aE = iB
		aF = aD
		aG = bc
		f = bX
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fL = c + 40
	iD = *(*int32)(unsafe.Add(a, uint32(fL)))
	bd = fL
	bY = iD
	bZ = iC - d
	b0 = bX
	goto al
am:
	m.StepsLeft = b - 1
	iF = Fn9237(m, bY, d, bZ)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		j = c
		k = h
		l = bd
		n = bY
		o = bZ
		p = aC
		q = d
		r = e
		s = b0
		t = C
		u = y
		v = z
		w = A
		x = 4
		goto a
	}
	aq = iF
	goto an
ao:
	fM = base.B2i32(aq == 0)
	if aq == 0 {
		aE = bd
		aF = aq
		aG = fM
		f = b0
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bd)))
	b1 = iI
	b2 = fM
	b3 = 0
	goto ap
aq:
	m.StepsLeft = b - 1
	iK = Fn9236(m, b1, d, aq)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = c
		k = h
		l = b1
		n = aq
		o = b2
		p = aC
		q = d
		r = e
		s = b3
		t = C
		u = y
		v = z
		w = A
		x = 5
		goto a
	}
	K = iK
	goto ar
as:
	iN = base.B2i32(K < 0)
	if K < 0 {
		aE = K
		aF = iN
		aG = b2
		f = b3
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c)))
	fN = *(*int32)(unsafe.Add(a, uint32(iO+472)))
	if uint32(K) <= 130047 {
		goto cO
	}
	fQ = 0
cP:
	fR = fN
	fS = fQ
	goto at
cO:
	dZ = 3
	fO = 8
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(fO)%32)))+uint32(_consts[89]))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(dZ)%32))&31|iP<<5)+uint32(_consts[90]))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K&7|iQ<<(uint(dZ)%32))+uint32(_consts[91]))))
	fQ = base.B2i32(uint32(int32(uint32(fP&240)>>4)) <= uint32(fN)) & int32(uint32(fP&fO)>>(uint(dZ)%32))
	goto cP
au:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	iT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	be = fT
	H = iT - fT
	b4 = base.B2i32(iS != 1)
	goto av
aw:
	if b4 != 0 {
		ar = be
		d1 = b4
		goto aB
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bf = iV
	goto ax
ay:
	m.StepsLeft = b - 1
	iX = Fn9237(m, bf, be, H)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		j = c
		k = h
		l = be
		n = H
		o = bf
		p = aC
		q = d
		r = e
		s = f
		t = C
		u = y
		v = z
		w = A
		x = 6
		goto a
	}
	d0 = iX
	goto az
aC:
	i1 = m.G1
	if i1 == 2 {
		goto cQ
	}
	fU = 0
cR:
	i8 = m.G1
	fV = 0
	if base.B2i32(i8 == fV)&base.B2i32(fV <= H) != 0 {
		goto cS
	}
	ji = m.G1
	f1 = 0
	if base.B2i32(ji == f1)|base.B2i32(fU == f1) != 0 {
		goto cT
	}
cU:
	jk = m.G1
	if jk == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jq = m.G1
	if jq == 1 {
		j = c
		k = h
		l = ar
		n = H
		o = d1
		p = aC
		q = d
		r = e
		s = f
		t = C
		u = y
		v = z
		w = A
		x = 7
		goto a
	}
	f2 = bg
	goto aD
cW:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	bg = 0
	goto d
cQ:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	fU = i7
	goto cR
cS:
	fW = 0
	if H == fW {
		d2 = fW
		goto y
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+uint32(_consts[92]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+uint32(_consts[93]))))
	if fX == 0 {
		goto cX
	}
	if H == 1 {
		goto f
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+uint32(_consts[92]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(jc+fX<<4)+uint32(_consts[93]))))
	if fY == 0 {
		goto cY
	}
	if H == 2 {
		goto f
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+uint32(_consts[92]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(je+fY<<4)+uint32(_consts[93]))))
	if fZ == 0 {
		goto cZ
	}
	if H == 3 {
		goto f
	}
	f0 = 4
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+uint32(_consts[92]))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg+fZ<<(uint(f0)%32))+uint32(_consts[93]))))
	if jh == 0 {
		d2 = f0
		goto y
	}
f:
	d2 = 0
y:
	bg = d2
	goto d
cX:
	bg = 1
	goto d
cY:
	bg = 2
	goto d
cZ:
	bg = 3
	goto d
cT:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto cW
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	d3 = c + 12
	js = *(*int32)(unsafe.Add(a, uint32(d3)))
	f4 = 1
	if uint32(b5) <= uint32(f4) {
		goto c0
	}
	f5 = b5
c1:
	d4 = js + f5
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	f6 = c + 16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	d5 = d4
	T = d3
	d6 = f7
	b6 = base.B2i32(uint32(f7) <= uint32(d4))
	D = f6
	goto aF
c0:
	f5 = f4
	goto c1
aG:
	if b6 != 0 {
		ca = d5
		cb = d6
		cc = b6
		cd = y
		ce = z
		cf = A
		goto aV
	}
	as = c + 40
	at = c + 61
	goto aH
aJ:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	d7 = base.B2i32(bi == h)
	if bi == h {
		cg = L
		ch = bh
		ci = bi
		cj = as
		ck = d7
		cl = at
		goto i
	}
	jv = base.B2i32(bi == 41)
	if bi == 41 {
		cg = L
		ch = bh
		ci = jv
		cj = as
		ck = d7
		cl = at
		goto i
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	I = bh - L
	b7 = base.B2i32(jw != 1)
	bj = d7
	goto aK
aL:
	if b7 != 0 {
		au = L
		d9 = b7
		goto aQ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(as)))
	bk = jy
	goto aM
aN:
	m.StepsLeft = b - 1
	jA = Fn9237(m, bk, L, I)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		j = c
		k = h
		l = L
		n = T
		o = I
		p = bk
		q = d
		r = e
		s = f
		t = D
		u = as
		v = bj
		w = at
		x = 8
		goto a
	}
	d8 = jA
	goto aO
aR:
	jE = m.G1
	if jE == 2 {
		goto c2
	}
	ga = 0
c3:
	jL = m.G1
	gb = 0
	if base.B2i32(jL == gb)&base.B2i32(gb <= I) != 0 {
		goto c4
	}
	jV = m.G1
	gh = 0
	if base.B2i32(jV == gh)|base.B2i32(ga == gh) != 0 {
		goto c5
	}
c6:
	jX = m.G1
	if jX == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j3 = m.G1
	if j3 == 1 {
		j = c
		k = h
		l = au
		n = T
		o = I
		p = d9
		q = d
		r = e
		s = f
		t = D
		u = as
		v = bj
		w = at
		x = 9
		goto a
	}
	gi = bl
	goto aS
c8:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	bl = 0
	goto e
c2:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	ga = jK
	goto c3
c4:
	gc = 0
	if I == gc {
		ea = gc
		goto z
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+uint32(_consts[92]))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+uint32(_consts[93]))))
	if gd == 0 {
		goto c9
	}
	if I == 1 {
		goto g
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+uint32(_consts[92]))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(jP+gd<<4)+uint32(_consts[93]))))
	if ge == 0 {
		goto da
	}
	if I == 2 {
		goto g
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+uint32(_consts[92]))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(jR+ge<<4)+uint32(_consts[93]))))
	if gf == 0 {
		goto db
	}
	if I == 3 {
		goto g
	}
	gg = 4
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[92]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(jT+gf<<(uint(gg)%32))+uint32(_consts[93]))))
	if jU == 0 {
		ea = gg
		goto z
	}
g:
	ea = 0
z:
	bl = ea
	goto e
c9:
	bl = 1
	goto e
da:
	bl = 2
	goto e
db:
	bl = 3
	goto e
c5:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto c8
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	j5 = *(*int32)(unsafe.Add(a, uint32(T)))
	gk = 1
	if uint32(b8) <= uint32(gk) {
		goto dc
	}
	gl = b8
dd:
	bm = j5 + gl
	*(*int32)(unsafe.Add(a, uint32(T))) = bm
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	gm = base.B2i32(uint32(bm) < uint32(b9))
	if uint32(bm) < uint32(b9) {
		L = bm
		bh = b9
		f8 = gm
		f9 = bj
		goto aI
	}
	gn = bm
	gp = b9
	gq = gm
	goto aU
dc:
	gl = gk
	goto dd
aW:
	if f != 0 {
		cm = ca
		eb = T
		aH = cb
		aI = cc
		aJ = cd
		aK = ce
		aL = cf
		goto aZ
	}
	co = ca
	ek = T
	bo = cb
	cp = cc
	cq = cd
	cr = ce
	cs = cf
	goto a7
aX:
	gr = base.B2i32(f == 0)
	if f == 0 {
		ee = cg
		ef = gr
		eg = ch
		eh = ci
		ei = cj
		cn = ck
		ej = cl
		goto a3
	}
	gs = gr
	goto aY
a0:
	m.StepsLeft = b - 1
	Fn9549(m, c, d, cm, 18106892)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		j = c
		k = h
		l = cm
		n = eb
		o = aH
		p = aI
		q = d
		r = e
		s = f
		t = D
		u = aJ
		v = aK
		w = aL
		x = 10
		goto a
	}
	goto a1
a2:
	gt = 0
	bn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	kb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(kb) <= uint32(bn) {
		W = c
		X = h
		Y = bn
		N = gt
		Z = aH
		aa = aI
		ab = d
		ac = f
		ad = D
		ae = aJ
		af = aK
		ag = aL
		goto b
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if kc != h {
		W = c
		X = h
		Y = bn
		N = gt
		Z = aH
		aa = aI
		ab = d
		ac = f
		ad = D
		ae = aJ
		af = aK
		ag = aL
		goto b
	}
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bn + ec
	ed = c - -64
	kd = *(*int32)(unsafe.Add(a, uint32(ed)))
	gu = kd + ec
	*(*int32)(unsafe.Add(a, uint32(ed))) = gu
	W = gu
	X = h
	Y = ed
	N = ec
	Z = aH
	aa = aI
	ab = d
	ac = f
	ad = D
	ae = aJ
	af = aK
	ag = aL
	goto b
a4:
	gv = ke
	goto a5
a8:
	m.StepsLeft = b - 1
	Fn9549(m, c, d, bo, 18106892)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		j = c
		k = h
		l = co
		n = ek
		o = bo
		p = cp
		q = d
		r = e
		s = f
		t = D
		u = cq
		v = cr
		w = cs
		x = 11
		goto a
	}
	goto a9
ba:
	W = c
	X = h
	Y = co
	N = 0
	Z = bo
	aa = cp
	ab = d
	ac = f
	ad = D
	ae = cq
	af = cr
	ag = cs
	goto b
bb:
	gy = c - -64
	kj = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = kj + 1
	gz = *(*int32)(unsafe.Add(a, uint32(c+72)))
	kk = *(*int32)(unsafe.Add(a, uint32(c+76)))
	U = c + 68
	aP = base.B2i32(gz == kk)
	V = gz
	goto bc
bd:
	if aP == 0 {
		goto de
	}
	if V < 0 {
		eB = c
		eC = U
		eD = aM
		eE = aP
		eF = V
		eG = ct
		eH = d
		eI = e
		eJ = f
		eK = D
		eL = aN
		eM = aO
		eN = bp
		goto j
	}
	if V != 0 {
		goto df
	}
	bq = 4
dg:
	if 536870912 <= uint32(bq) {
		eB = c
		eC = U
		eD = aM
		eE = aP
		eF = V
		eG = ct
		eH = d
		eI = e
		eJ = f
		eK = bq
		eL = aN
		eM = aO
		eN = bp
		goto j
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)))
	gA = kn + 16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	av = gB
	aQ = bq << 3
	cu = base.B2i32(gB == 0)
	cv = bq
	cw = gA
	goto be
de:
	km = *(*int32)(unsafe.Add(a, uint32(U)))
	gQ = aP
	cy = V
	cz = km
	et = f
	gR = D
	eu = aN
	ev = aO
	ew = bp
	goto bm
df:
	bq = V << 1
	goto dg
bf:
	if cu != 0 {
		el = cu
		em = f
		en = aN
		eo = aO
		goto h
	}
	kp = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(av+8)))
	br = kp - aR
	bs = av + aR
	aS = (-12 - bs) & 3
	if uint32(br) < uint32(aS) {
		el = aS
		em = bs
		en = br
		eo = aR
		goto h
	}
	if uint32(br-aS) < uint32(aQ) {
		el = aS
		em = bs
		en = br
		eo = aR
		goto h
	}
	gC = aS + (aQ + aR)
	*(*int32)(unsafe.Add(a, uint32(av+8))) = gC
	gD = bs + 12
	gF = gD
	gG = gC
	gH = bs
	gI = br
	gJ = aR
	cx = aS + gD
	goto bj
h:
	ep = el
	eq = em
	er = en
	es = eo
	goto bg
bh:
	m.StepsLeft = b - 1
	kr = Fn9182(m, cw, aQ, 4)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		j = c
		k = U
		l = aM
		n = av
		o = aQ
		p = ep
		q = d
		r = e
		s = eq
		t = cv
		u = er
		v = es
		w = cw
		x = 12
		goto a
	}
	gE = kr
	goto bi
bk:
	gK = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if gK != 0 {
		goto dh
	}
	gM = 0
di:
	*(*int32)(unsafe.Add(a, uint32(c+76))) = cv
	gN = c + 68
	*(*int32)(unsafe.Add(a, uint32(gN))) = cx
	gO = gN
	gP = gM
	goto bl
dh:
	gL = gK << 3
	if gL != 0 {
		goto dj
	}
dk:
	kv = *(*int32)(unsafe.Add(a, uint32(c+72)))
	gM = kv
	goto di
dj:
	ku = *(*int32)(unsafe.Add(a, uint32(c+68)))
	base.MemoryCopy(m, cx, ku, gL)
	goto dk
bn:
	gS = 1
	gT = c + 72
	*(*int32)(unsafe.Add(a, uint32(gT))) = cy + gS
	ex = cz + cy<<3
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = aM - d
	*(*int32)(unsafe.Add(a, uint32(ex))) = d
	kx = *(*int32)(unsafe.Add(a, uint32(c+80)))
	cA = base.B2i32(kx == 0)
	ey = gS
	ez = ex
	cB = gT
	goto bo
bp:
	if cA != 0 {
		gU = cA
		gV = ez
		goto bt
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cB)))
	kA = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = kA + 16
	cD = kz - 1
	goto bq
br:
	m.StepsLeft = b - 1
	Fn9571(m, cC, U, cD)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		j = c
		k = U
		l = cC
		n = ey
		o = cD
		p = cz
		q = d
		r = e
		s = et
		t = cB
		u = eu
		v = ev
		w = ew
		x = 13
		goto a
	}
	goto bs
bu:
	eA = c + 12
	kE = *(*int32)(unsafe.Add(a, uint32(eA)))
	gW = kE + 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = gW
	gX = gW
	gY = eA
	goto bv
bw:
	m.G0 = e + 32
	m.StepsLeft = b
	return N
bx:
	gZ = 0
	kH = m.G1
	if kH == 2 {
		goto dl
	}
	g0 = gZ
dm:
	kO = m.G1
	if kO == 2 {
		goto dn
	}
	g1 = gZ
do:
	kV = m.G1
	if kV == 0 {
		goto dp
	}
	eO = g0
dq:
	kX = m.G1
	g2 = 0
	if base.B2i32(kX == g2)|base.B2i32(g1 == g2) != 0 {
		goto dr
	}
ds:
	k0 = m.G1
	if k0 == 0 {
		goto dt
	}
du:
	lb = m.G1
	if lb == 1 {
		j = eB
		k = eC
		l = eD
		n = eE
		o = eF
		p = eG
		q = eH
		r = eI
		s = eJ
		t = eK
		u = eL
		v = eM
		w = eN
		x = 14
		goto a
	}
	goto by
dl:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	g0 = kN
	goto dm
dv:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	g4 = 4
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + g4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = eO
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + g4
	goto du
dn:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	g1 = kU
	goto do
dp:
	kW = *(*int32)(unsafe.Add(a, _consts[94]))
	eO = kW
	goto dq
dr:
	g3 = 1
	m.StepsLeft = b - 1
	kY = Fn9814(m, 17003065, 33, g3, eO)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == g3 {
		goto dv
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
}
